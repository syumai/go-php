package p67

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p61"
	"math"
	"unsafe"
)

func Fn300(m *base.Module, l0 int32, l1 int32) float64 {
	e := m.M
	var c, f, d int32
	var a, b float64
	c = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	a = base.F64_reinterpret_i64(base.I64_extend_i32_u(c&2146435072-54525952) << 32)
	f = *(*int32)(unsafe.Add(e, uint32(l1)+36))
	if f == 0 {
		b = a
	} else {
		d = int32(uint32(c)>>20) & 2047
		if 106 < uint32(d) {
			b = a
		} else {
			b = base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-d<<20)<<32))
		}
	}
	return b
}
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ap, c, l, aq, G, H, ar, I, J, n, K, L, as, at, au int32
	var k, N, av, o, O, P, Q, R, aw, S, T, U, h, p, ax, ay int32
	var az, V, aA, aB, aC, e, W, X, aD, Y, Z, aa, ab, ac, q, r int32
	var f, aE, ad, s, aF, ae, aG, t, aH, aI, af, u, aJ, ag, aK, ah int32
	var aL, d, aM, g, ai, v, w, x, y, aN, aO, aj, ak, z, aP, aQ int32
	var i, A, aR, al, aS, aT, aU, aV, B, am, j, C, an, ao, aW, D int32
	var aX, aY, aZ, a0, E int64
	F = 0
	ap = m.G0
	c = ap - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if l&256 != 0 {
		goto i
	}
	P = F
j:
	if l&4194304 != 0 {
		goto k
	}
	S = l3
	T = l3 + 8
l:
	U = int32(uint32(l)>>18) & 2
	h = S
	p = P
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if ax&8 != 0 {
		goto n
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a0
	V = c + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(V)+7)))
	if aA&1 != 0 {
		goto o
	}
	e = 0
p:
	if e == 0 {
		C = p
		goto q
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	if base.I32_wrap_i64(int64(uint64(E)>>32))&4194304 != 0 {
		goto r
	}
	Y = c + 40
	Z = c + 48
s:
	aa = e + 16
	ab = 0
	ac = ab
	q = Y
	r = ab
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(aE)+264))
	s = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s != aF {
		goto b
	}
	ae = 16
	m.StepsLeft = b - 1
	aG = Fn4701(m, f+ae, s, ad+ae, s)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if aH&2 != 0 {
		ah = t
		goto d
	}
	d = t
c:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aM == g {
		goto u
	}
v:
	if r == 0 {
		goto w
	}
	i = r
x:
	m.StepsLeft = b - 1
	A = Fn351(m, l0, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	al = 0
	if base.B2i32(A == al)|base.B2i32(i == al) != 0 {
		B = 1
		goto e
	}
	m.StepsLeft = b - 1
	aS = Fn352(m, A, i)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		B = ac
		goto e
	}
	m.StepsLeft = b - 1
	Fn391(m, A, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn391(m, i, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
y:
	j = 2
f:
	if U^j == 2 {
		D = j
		goto g
	}
	C = base.B2i32(j == -1) | p
q:
	an = h + 8
	if uint32(an) < uint32(T) {
		h = an
		p = C
		goto m
	}
	if C&1 != 0 {
		goto z
	}
	ao = U
A:
	D = ao
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return D
B:
	m.StepsLeft = b - 1
	Fn391(m, N, k)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	D = 2
	goto g
i:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aq&64 != 0 {
		goto C
	}
	I = l1
	J = l1 + 8
D:
	n = I
	K = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aX
	L = c + 32
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L)+7)))
	if as&1 != 0 {
		goto F
	}
	k = 0
G:
	if k != 0 {
		goto H
	}
	o = K
I:
	O = n + 8
	if uint32(O) < uint32(J) {
		n = O
		K = o
		goto E
	}
	P = o
	goto j
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = G + 4
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	I = H
	J = H + ar<<3
	goto D
F:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	au = Fn350(m, l0, at)
	a = m.M
	b = m.StepsLeft
	k = au
	goto G
H:
	m.StepsLeft = b - 1
	N = Fn351(m, l0, k)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if N != 0 {
		goto B
	}
	o = 1
	goto I
a:
	m.StepsLeft = b
	return 0
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = Q + 4
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = R
	T = R + aw<<3
	goto l
n:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ
	m.StepsLeft = b - 1
	ay = Fn353(m, l0, c+24, l2, c+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	j = ay
	goto f
o:
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	aC = Fn350(m, l2, aB)
	a = m.M
	b = m.StepsLeft
	e = aC
	goto p
r:
	W = base.I32_wrap_i64(E)
	X = W + 4
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = X
	Z = X + aD<<3
	goto s
J:
	j = 0 - B&1
	goto f
e:
	am = q + 8
	if uint32(am) < uint32(Z) {
		ac = B
		q = am
		r = i
		goto t
	}
	goto J
d:
	aL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d = aL
	goto c
b:
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(aI)+260))
	u = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u != aJ {
		d = f
		goto c
	}
	ag = 16
	m.StepsLeft = b - 1
	aK = Fn4701(m, f+ag, u, af+ag, u)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		d = f
		goto c
	}
	ah = l0
	goto d
u:
	ai = d + 16
	if ai == aa {
		goto K
	}
	v = ai
	w = aa
	x = g
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto M
	}
	y = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[1]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[1]))))
	if aj == ak {
		v = v + y
		w = w + y
		x = x - y
		goto L
	}
	z = aj - ak
h:
	if z == 0 {
		goto y
	}
	goto v
K:
	z = 0
	goto h
M:
	z = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto h
w:
	m.StepsLeft = b - 1
	aP = Fn351(m, l2, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	i = aP
	goto x
z:
	ao = -1
	goto A
}
func Fn973(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var aU, S, f, x, aV, T, U, aW, V, y, aX, aY, aZ, a0, a1, W int64
	var g, z, a2, X, Y, a3, Z, A, a4, a5, a6, a7, a8, aa, h, B int64
	var a9, ab, ac, ba, ad, C, bb, bc, bd, be, bf, ae, i, D, bg, af int64
	var ag, bh, ah, E, bi, bj, bk, bl, ai, q, F, bm, aj, ak, bn, al int64
	var G, bo, bp, bq, br, am, bs, bt, an, H, ao, ap, j, bu, bv, aq int64
	var bw, I, ar, bx, by, as, at, au, av, aw, ax, bz, ay, az, bA, bB int64
	var r, aA, aB, aC, aD, s, J, bC, aE, aF, bD, aG, K, bE, bF, bG int64
	var bH, k, bI, bJ, bK, t, l, L, N, bL, aH, bM, bN, aI, n, O int64
	var aJ, aK, aL, u, P, bO, aM, aN, bP, aO, Q, bQ, bR, bS, bT int64
	var o, v, p, d, e, w, b, aP, R, aQ, bU, aR, aS, aT int32
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aU != -9999999 {
		goto f
	}
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if a1 == -9999999 {
		goto a
	}
	W = 0
	g = 60
	p = l0 + 40
	d = l0 + 32
	z = *(*int64)(unsafe.Add(a, uint32(p)))
	if z < W {
		goto h
	}
	A = z
i:
	if g <= A {
		goto j
	}
k:
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if a8 == -9999999 {
		goto a
	}
	aa = 0
	h = 60
	e = l0 + 24
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	if B < aa {
		goto l
	}
	C = B
m:
	if h <= C {
		goto n
	}
o:
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if bf == -9999999 {
		goto a
	}
	ae = 0
	i = 24
	w = l0 + 16
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	if D < ae {
		goto p
	}
	E = D
q:
	if i <= E {
		goto r
	}
a:
	ai = 1
	q = 12
	b = l0 + 8
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	if F < ai {
		goto s
	}
	G = F
t:
	if 13 <= G {
		goto u
	}
v:
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	if am != 1970 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)))
	if bs != 1 {
		goto c
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	an = bt - 1
	H = an + 719468
	if H < 0 {
		goto w
	}
	ao = H
x:
	ap = base.I64_div_s(ao, int64(146097))
	j = ap*-146097 + H
	bu = base.I64_div_u_s(j, int64(36524))
	bv = base.I64_div_u_s(j, int64(146096))
	aq = 1460
	bw = base.I64_div_u_s(j, aq)
	I = bu + j - (bv + bw)
	ar = base.I64_div_u_s(I, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar + ap*400
	bx = base.I64_div_u_s(I, aq)
	by = base.I64_div_u_s(I, int64(36500))
	as = j - bx + by + ar*-365
	at = 5
	au = 2
	av = as*at + au
	aw = 153
	ax = base.I64_div_u_s(av, aw)
	bz = base.I64_div_u_s(ax*aw+au, at)
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = as - bz + 1
	if uint64(av) < 1530 {
		goto y
	}
	ay = -9
z:
	az = ay + ax
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA + base.I64_extend_i32_u(base.B2i32(az < 3))
	m.StepsLeft = c
	return
f:
	S = 0
	f = 1000000
	o = l0 + 48
	v = l0 + 40
	x = *(*int64)(unsafe.Add(a, uint32(o)))
	if x < S {
		goto A
	}
	y = x
B:
	if f <= y {
		goto C
	}
D:
	goto g
A:
	aV = *(*int64)(unsafe.Add(a, uint32(v)))
	T = -1
	U = base.I64_div_s(S+(x^T), f)
	*(*int64)(unsafe.Add(a, uint32(v))) = aV + (U ^ T)
	aW = *(*int64)(unsafe.Add(a, uint32(o)))
	V = aW + (U+1)*f
	*(*int64)(unsafe.Add(a, uint32(o))) = V
	y = V
	goto B
C:
	aX = *(*int64)(unsafe.Add(a, uint32(v)))
	aY = base.I64_div_u_s(y, f)
	*(*int64)(unsafe.Add(a, uint32(v))) = aX + aY
	aZ = *(*int64)(unsafe.Add(a, uint32(o)))
	a0 = base.I64_rem_s(aZ, f)
	*(*int64)(unsafe.Add(a, uint32(o))) = a0
	goto D
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	X = -1
	Y = base.I64_div_s(W+(z^X), g)
	*(*int64)(unsafe.Add(a, uint32(d))) = a2 + (Y ^ X)
	a3 = *(*int64)(unsafe.Add(a, uint32(p)))
	Z = a3 + (Y+1)*g
	*(*int64)(unsafe.Add(a, uint32(p))) = Z
	A = Z
	goto i
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)))
	a5 = base.I64_div_u_s(A, g)
	*(*int64)(unsafe.Add(a, uint32(d))) = a4 + a5
	a6 = *(*int64)(unsafe.Add(a, uint32(p)))
	a7 = base.I64_rem_s(a6, g)
	*(*int64)(unsafe.Add(a, uint32(p))) = a7
	goto k
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(e)))
	ab = -1
	ac = base.I64_div_s(aa+(B^ab), h)
	*(*int64)(unsafe.Add(a, uint32(e))) = a9 + (ac ^ ab)
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	ad = ba + (ac+1)*h
	*(*int64)(unsafe.Add(a, uint32(d))) = ad
	C = ad
	goto m
n:
	bb = *(*int64)(unsafe.Add(a, uint32(e)))
	bc = base.I64_div_u_s(C, h)
	*(*int64)(unsafe.Add(a, uint32(e))) = bb + bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)))
	be = base.I64_rem_s(bd, h)
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	goto o
p:
	bg = *(*int64)(unsafe.Add(a, uint32(w)))
	af = -1
	ag = base.I64_div_s(ae+(D^af), i)
	*(*int64)(unsafe.Add(a, uint32(w))) = bg + (ag ^ af)
	bh = *(*int64)(unsafe.Add(a, uint32(e)))
	ah = bh + (ag+1)*i
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	E = ah
	goto q
r:
	bi = *(*int64)(unsafe.Add(a, uint32(w)))
	bj = base.I64_div_u_s(E, i)
	*(*int64)(unsafe.Add(a, uint32(w))) = bi + bj
	bk = *(*int64)(unsafe.Add(a, uint32(e)))
	bl = base.I64_rem_s(bk, i)
	*(*int64)(unsafe.Add(a, uint32(e))) = bl
	goto a
s:
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	aj = -1
	ak = base.I64_div_s(ai+(F^aj), q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm + (ak ^ aj)
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	al = bn + (ak+1)*q
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	G = al
	goto t
u:
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	bp = base.I64_div_u_s(G, q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo + bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	br = base.I64_rem_s(bq, q)
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	goto v
c:
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	r = bB
	aA = am
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(r-146097) <= 18446744073709259422 {
		goto F
	}
G:
	aD = 1
	s = 12
	J = *(*int64)(unsafe.Add(a, uint32(b)))
	if J < aD {
		goto H
	}
	K = J
I:
	if 13 <= K {
		goto J
	}
K:
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(k&3 == 0) == 0 {
		R = 9417296
		goto d
	}
	bI = base.I64_rem_s(k, int64(100))
	if base.B2i32(bI == 0) == 0 {
		R = 9417232
		goto d
	}
	bJ = base.I64_rem_s(k, int64(400))
	if bJ == 0 {
		goto L
	}
	aP = 9417296
M:
	R = aP
d:
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	t = bK
	aQ = 1
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 < t {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	if l <= 0 {
		goto e
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l - L
	bU = base.B2i32(l == L)
	if l == L {
		goto O
	}
	aR = base.I32_wrap_i64(l) - 1
P:
	N = k - base.I64_extend_i32_u(bU)
	if N&3 == 0 {
		goto Q
	}
R:
	aS = 9417296
S:
	bN = int64(*(*int32)(unsafe.Add(a, uint32(aR<<2+aS))))
	aI = t + bN
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	t = aI
	aQ = 0
	goto N
w:
	ao = an + 573372
	goto x
y:
	ay = 3
	goto z
T:
	aL = 1
	u = 12
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	if P < aL {
		goto U
	}
	Q = P
V:
	if 13 <= Q {
		goto W
	}
X:
	m.StepsLeft = c
	return
F:
	aB = 146097
	aC = base.I64_div_s(r, aB)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r - aC*aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA + aC*400
	goto G
H:
	bC = *(*int64)(unsafe.Add(a, uint32(l0)))
	aE = -1
	aF = base.I64_div_s(aD+(J^aE), s)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC + (aF ^ aE)
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	aG = bD + (aF+1)*s
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	K = aG
	goto I
J:
	bE = *(*int64)(unsafe.Add(a, uint32(l0)))
	bF = base.I64_div_u_s(K, s)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE + bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)))
	bH = base.I64_rem_s(bG, s)
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	goto K
L:
	aP = 9417232
	goto M
Y:
	n = t
	aT = aQ
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n <= 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	if 12 < O {
		goto b
	}
	aJ = int64(*(*int32)(unsafe.Add(a, uint32(R+base.I32_wrap_i64(O)<<2))))
	if n <= aJ {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O + 1
	aK = n - aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aK
	n = aK
	aT = 0
	goto Z
e:
	goto Y
O:
	aR = 12
	goto P
Q:
	bL = base.I64_rem_s(N, int64(400))
	aH = 0
	bM = base.I64_rem_s(N, int64(100))
	if base.B2i32(bL == aH)|base.B2i32(bM != aH) != 0 {
		aS = 9417232
		goto S
	}
	goto R
aa:
	if aT == 0 {
		r = n
		aA = k
		goto E
	}
	goto T
b:
	goto aa
U:
	bO = *(*int64)(unsafe.Add(a, uint32(l0)))
	aM = -1
	aN = base.I64_div_s(aL+(P^aM), u)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO + (aN ^ aM)
	bP = *(*int64)(unsafe.Add(a, uint32(b)))
	aO = bP + (aN+1)*u
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Q = aO
	goto V
W:
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	bR = base.I64_div_u_s(Q, u)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ + bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)))
	bT = base.I64_rem_s(bS, u)
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	goto X
}
func Fn1032(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, K, g, L, N, k, l, O, n, h, P, Q, o, p, R int32
	var q, i, r, s, t, S, T, d, u, e, U, V, W, X, v, c int32
	var Y, Z, w, aa, x, ab, ac, y, ad, ae, z, af, ag, ah, A, ai int32
	var B, C, D, E, F, G, H, I, J, aj int32
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto k
	}
	g = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto l
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn690(m, g, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		B = g
		C = k
		goto d
	}
	n = l
m:
	h = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto n
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn690(m, h, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if p == 0 {
		B = h
		C = o
		goto d
	}
	q = p
o:
	if j == 2 {
		d = f
		goto b
	}
	i = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r != 6 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	d = T
b:
	u = 16
	m.StepsLeft = b - 1
	e = Fn1030(m, n+u, q+u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch V - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
e:
	m.StepsLeft = b - 1
	Fn680(m, 3, 8518842, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn673(m, J, I, 0, H, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		G = f
		H = f
		I = f
		J = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	G = D
	H = F
	I = E
	J = 9
	goto f
d:
	D = B
	E = C
	F = 4
	goto g
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	n = N
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	q = Q
	goto o
p:
	if r == 1 {
		d = f
		goto b
	}
	s = 3
	m.StepsLeft = b - 1
	t = Fn690(m, i, s)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto b
	}
	D = i
	E = s
	F = 5
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
t:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if af == 15649 {
		goto h
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag == 15932 {
		goto h
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ah != 25966 {
		goto e
	}
h:
	if e != 0 {
		goto u
	}
	A = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	m.StepsLeft = b
	return
c:
	if e != 0 {
		goto w
	}
	z = 3
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b
	return
y:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ab != 15678 {
		goto z
	}
A:
	if e == -1 {
		goto B
	}
	y = 3
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b
	return
i:
	if e == 1 {
		goto D
	}
	x = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	m.StepsLeft = b
	return
F:
	c = d + 16
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Y != 15676 {
		goto G
	}
H:
	if e == 1 {
		goto I
	}
	w = 3
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	m.StepsLeft = b
	return
j:
	if e == -1 {
		goto K
	}
	v = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	m.StepsLeft = b
	return
s:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if X != 29804 {
		goto F
	}
	goto j
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	switch W - 60 {
	case 0:
		goto j
	case 1:
		goto c
	case 2:
		goto i
	default:
		goto e
	}
K:
	v = 3
	goto L
M:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aa != 29799 {
		goto y
	}
	goto i
G:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Z != 25964 {
		goto M
	}
	goto H
I:
	w = 2
	goto J
D:
	x = 3
	goto E
N:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ad == 15677 {
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ae != 29029 {
		goto t
	}
	goto c
z:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ac != 25959 {
		goto N
	}
	goto A
B:
	y = 2
	goto C
w:
	z = 2
	goto x
u:
	A = 3
	goto v
}
func Fn1422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, E, b, d, F, g, s, k, t, G, l, H, u, I, n, o int32
	var v, e, h, w, J, p, K, x, q, L, y, N, f, z, O, P int32
	var i, A, Q, R, B, S, T, C, j int32
	var D int64
	r = 0
	E = m.G0
	b = E - 4112
	m.G0 = b
	m.StepsLeft = c - 1
	d = Fn17670(m, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if uint32(d-4095) <= 4294963201 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F != 47 {
		goto g
	}
	o = 1
	v = d + o
	if v == 0 {
		e = d
		h = o
		goto a
	}
	base.MemoryCopy(m, b+16, l1, v)
	e = d
	h = o
a:
	if l2 == 2 {
		p = 0
		goto c
	}
	w = 0
	if e == w {
		p = w
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+15))))
	p = base.B2i32(J == 47)
c:
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if K != 0 {
		goto h
	}
	D = -1
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	x = 0
	m.StepsLeft = c - 1
	q = Fn1423(m, b+16, h, e, b+12, b, l2, x, x)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if q == -1 {
		goto j
	}
	y = 0
	if h|base.B2i32(q != y) == y {
		goto k
	}
	f = q
l:
	if base.B2i32(f == 0)|(p^1) != 0 {
		i = f
		goto e
	}
	z = b + 16 + f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z-1))))
	if O == 47 {
		i = f
		goto e
	}
	if 4094 < uint32(f) {
		j = -1
		goto b
	}
	P = 47
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(P)
	i = f + 1
e:
	A = b + 16
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	B = Fn4985(m, R, i+1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = T + 1
	if C != 0 {
		goto m
	}
n:
	j = 0
b:
	m.G0 = b + 4112
	m.StepsLeft = c
	return j
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	j = 1
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto o
	}
	k = 1
	t = d + g
	if uint32(t+k) <= 4094 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 37
	j = k
	goto b
o:
	s = d + 1
	if s != 0 {
		goto q
	}
r:
	e = d
	h = r
	goto a
q:
	base.MemoryCopy(m, b+16, l1, s)
	goto r
p:
	if g != 0 {
		goto s
	}
t:
	l = b + 16 + g
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	if H == 47 {
		goto u
	}
	I = 47
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(I)
	n = d + 1
	if n != 0 {
		goto v
	}
w:
	e = n + g
	h = k
	goto a
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, b+16, G, g)
	goto t
u:
	u = d + 1
	if u != 0 {
		goto x
	}
y:
	e = t
	h = k
	goto a
x:
	base.MemoryCopy(m, l, l1, u)
	goto y
v:
	base.MemoryCopy(m, l+1, l1, n)
	goto w
h:
	D = 0
	goto i
d:
	m.StepsLeft = c
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 44
	j = 1
	goto b
k:
	N = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(N)
	f = 1
	goto l
m:
	base.MemoryCopy(m, B, A, C)
	goto n
}
func Fn1594(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e, p, K, q, L, r, j, N, O, s, t, P, u, v, w int32
	var x, Q, d, R, S, k, y, g, T, l, U, f, V, W, c, X int32
	var z, Y, Z, n, A, B, h, C, D, E, aa, ab, ac, ad, F, G int32
	var H, i, ae, I, af, o, ag, ah int32
	J = m.G0
	e = J - 32
	m.G0 = e
	p = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != p {
		goto h
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto i
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn690(m, j, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto c
	}
	u = s
	v = j
	w = 9
	x = 4
j:
	m.StepsLeft = b - 1
	Fn673(m, w, u, 0, x, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
c:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R == 0 {
		goto k
	}
	k = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = k
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = base.B2i32(uint32(k+y) <= uint32(g))
	if uint32(k+y) <= uint32(g) {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(uint32((l-123)&255) < 181)|base.B2i32(uint32(l-58) < 7) != 0 {
		goto d
	}
	if 5 < uint32(l-91) {
		g = g + 1
		goto l
	}
d:
	if T == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if V != 48 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	m.StepsLeft = b - 1
	Fn680(m, 1, 8680693, e+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	q = 1
	m.StepsLeft = b - 1
	Fn672(m, q, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 0
		u = r
		v = 0
		w = p
		x = r
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	d = O
	goto c
k:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8474539, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	c = Fn4984(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	z = c + 16
	if f != 0 {
		goto n
	}
o:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = Z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = c + n
	B = A + 15
	h = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if h == 48 {
		goto q
	}
	if base.B2i32(h != 97)&base.B2i32(h != 65) != 0 {
		goto r
	}
	C = h + 25
s:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	D = n - 1
	if D != 0 {
		n = D
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != 1 {
		G = E
		goto f
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	Fn680(m, 1, 8680693, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
n:
	base.MemoryCopy(m, z, d+16, f)
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
f:
	H = G - 1
	m.StepsLeft = b - 1
	i = Fn4984(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	I = i + 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = af - 1
	if o != 0 {
		goto t
	}
u:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(I+o))) = uint8(ag)
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
r:
	ac = h - 1
	*(*uint8)(unsafe.Add(a, uint32(A+15))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ad != 48 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(F) <= 1 {
		goto g
	}
	G = F
	goto f
q:
	C = 57
	goto s
t:
	base.MemoryCopy(m, I, c+17, o)
	goto u
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, c, D, bk, ac, bl, bm, bn, aB, bo, E, aC, bp, bq, F, h int32
	var G, br, ad, bs, bt, bu, aD, bv, aE, bw, bx, ae, w, aF, x, g int32
	var e, d, p, H, by, I, af, J, bz, K, ag, L, bA, aG, N, ah int32
	var O, bB, aH, j, k, y, aI, bC, P, ai, bD, aJ, aK, aL, aM, aj int32
	var aN, ak, q, r, Q, aO, bE, aP, aQ, aR, al, aS, aT, aU, aV, bF int32
	var f, s, i, R, bG, aW, S, am, T, bH, aX, U, an, V, bI, ao int32
	var W, ap, X, bJ, aY, aZ, l, n, z, a0, bK, Y, aq, bL, a1, a2 int32
	var a3, a4, ar, a5, as, t, u, Z, a6, bM, a7, a8, v, bN, at, au int32
	var av, a9, ba, bb, aw, bc, ax, bO, A, aa, ab, ay, bP, bd, be, o int32
	var B, bQ, bR, bS, bT, bf, C, bg, az, bh, bi, bU, aA, bV int32
	bj = m.G0
	c = bj - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bk == 6 {
		F = l1
		h = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	if ac&65280 != 0 {
		goto p
	}
	aB = ac
q:
	if aB&255 == 6 {
		goto r
	}
	E = c + 16
	m.StepsLeft = b - 1
	aC = Fn703(m, E, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aC != 0 {
		F = E
		h = aC
		goto g
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 4, E)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	bh = E
	bi = l2
s:
	m.StepsLeft = b - 1
	Fn4652(m, bh)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = bi
t:
	if aA == c {
		goto u
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if br == 6 {
		ae = l2
		w = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	if ad&65280 != 0 {
		goto v
	}
	aD = ad
w:
	if aD&255 == 6 {
		goto x
	}
	m.StepsLeft = b - 1
	aE = Fn703(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aE != 0 {
		ae = c
		w = aE
		goto h
	}
	m.StepsLeft = b - 1
	Fn678(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	az = c
y:
	if F != c+16 {
		aA = az
		goto t
	}
	bh = F
	bi = az
	goto s
p:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bm + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aB = bn
	goto q
r:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = c + 16
	h = bo
	goto g
a:
	m.StepsLeft = b
	return
h:
	aF = 16
	x = w + aF
	g = h + aF
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = *(*int32)(unsafe.Add(a, uint32(w)+12))
	switch d {
	case 0:
		C = g
		goto b
	case 1:
		goto z
	default:
	}
	if uint32(e) < uint32(d) {
		goto i
	}
	al = g + e
	if base.B2i32(1023 < uint32(e))&base.B2i32(9 <= uint32(d)) == 0 {
		goto A
	}
	bO = m.G0
	A = bO - 1024
	m.G0 = A
	if uint32(al-g) <= uint32(d-1) {
		goto j
	}
	aa = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 1024 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa+A))) = d + 1
	aa = aa + 4
	goto B
v:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bt + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aD = bu
	goto w
x:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = c
	w = bv
	goto h
b:
	if C != 0 {
		goto D
	}
	bg = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	az = ae
	goto y
z:
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	H = 0
	if base.B2i32(g&3 == H)|base.B2i32(e == H) == H {
		goto F
	}
	j = g
	k = e
	y = base.B2i32(e != H)
e:
	if y == 0 {
		goto l
	}
	aI = p & 255
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aI == bC)|base.B2i32(uint32(k) < 4) == 0 {
		goto G
	}
	aN = j
	ak = k
H:
	if ak == 0 {
		goto l
	}
	q = aN
	r = ak
c:
	Q = q
	aO = r
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if p&255 == bE {
		goto J
	}
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		Q = Q + aP
		aO = aQ
		goto I
	}
l:
	aR = 0
K:
	C = aR
	goto b
F:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if by == p&255 {
		goto L
	}
	I = e - 1
	af = 0
	J = h + 17
	if base.B2i32(J&3 == af)|base.B2i32(I == af) != 0 {
		j = J
		k = I
		y = base.B2i32(I != af)
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bz == p&255 {
		q = J
		r = I
		goto c
	}
	K = e - 2
	ag = 0
	L = h + 18
	if base.B2i32(L&3 == ag)|base.B2i32(K == ag) != 0 {
		j = L
		k = K
		y = base.B2i32(K != ag)
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bA == p&255 {
		q = L
		r = K
		goto c
	}
	aG = 3
	N = e - aG
	ah = 0
	O = h + 19
	if base.B2i32(O&aG == ah)|base.B2i32(N == ah) != 0 {
		j = O
		k = N
		y = base.B2i32(N != ah)
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bB == p&255 {
		q = O
		r = N
		goto c
	}
	aH = e - 4
	j = h + 20
	k = aH
	y = base.B2i32(aH != 0)
	goto e
L:
	q = g
	r = e
	goto c
G:
	P = j
	ai = k
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = bD ^ aI*16843009
	aK = -2139062144
	if (16843008-aJ|aJ)&aK != aK {
		q = P
		r = ai
		goto c
	}
	aL = 4
	aM = P + aL
	aj = ai - aL
	if 3 < uint32(aj) {
		P = aM
		ai = aj
		goto M
	}
	aN = aM
	ak = aj
	goto H
J:
	aR = Q
	goto K
i:
	C = 0
	goto b
A:
	aS = d - 2
	aT = al - d
	aU = 1
	aV = d - aU
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(x+aV))))
	f = g
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aT) < uint32(f) {
		goto i
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	i = aT + aU - f
	R = 0
	if base.B2i32(f&3 == R)|base.B2i32(i == R) == R {
		goto O
	}
	l = f
	n = i
	z = base.B2i32(i != R)
f:
	if z == 0 {
		goto m
	}
	a0 = s & 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a0 == bK)|base.B2i32(uint32(n) < 4) == 0 {
		goto P
	}
	a5 = l
	as = n
Q:
	if as == 0 {
		goto m
	}
	t = a5
	u = as
d:
	Z = t
	a6 = u
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if s&255 == bM {
		goto S
	}
	a7 = 1
	a8 = a6 - a7
	if a8 != 0 {
		Z = Z + a7
		a6 = a8
		goto R
	}
m:
	v = 0
T:
	if v == 0 {
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(v+aV))))
	if bN == bF {
		goto U
	}
V:
	f = v + 1
	goto N
O:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bG == s&255 {
		goto W
	}
	aW = 1
	S = i - aW
	am = 0
	T = f + aW
	if base.B2i32(T&3 == am)|base.B2i32(S == am) != 0 {
		l = T
		n = S
		z = base.B2i32(S != am)
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bH == s&255 {
		t = T
		u = S
		goto d
	}
	aX = 2
	U = i - aX
	an = 0
	V = f + aX
	if base.B2i32(V&3 == an)|base.B2i32(U == an) != 0 {
		l = V
		n = U
		z = base.B2i32(U != an)
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bI == s&255 {
		t = V
		u = U
		goto d
	}
	ao = 3
	W = i - ao
	ap = 0
	X = f + ao
	if base.B2i32(X&ao == ap)|base.B2i32(W == ap) != 0 {
		l = X
		n = W
		z = base.B2i32(W != ap)
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bJ == s&255 {
		t = X
		u = W
		goto d
	}
	aY = 4
	aZ = i - aY
	l = f + aY
	n = aZ
	z = base.B2i32(aZ != 0)
	goto f
W:
	t = f
	u = i
	goto d
P:
	Y = l
	aq = n
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	a1 = bL ^ a0*16843009
	a2 = -2139062144
	if (16843008-a1|a1)&a2 != a2 {
		t = Y
		u = aq
		goto d
	}
	a3 = 4
	a4 = Y + a3
	ar = aq - a3
	if 3 < uint32(ar) {
		Y = a4
		aq = ar
		goto X
	}
	a5 = a4
	as = ar
	goto Q
S:
	v = Z
	goto T
U:
	at = 0
	if aS == at {
		ax = at
		goto n
	}
	au = w + 17
	av = v + 1
	a9 = aS
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if ba == bb {
		goto Z
	}
	ax = ba - bb
n:
	if ax == 0 {
		C = v
		goto b
	}
	goto V
Z:
	aw = 1
	bc = a9 - aw
	if bc != 0 {
		au = au + aw
		av = av + aw
		a9 = bc
		goto Y
	}
	ax = at
	goto n
aa:
	C = bf
	goto b
o:
	m.G0 = A + 1024
	goto aa
j:
	bf = 0
	goto o
C:
	ab = d
	ay = x
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 0 {
		goto ac
	}
	be = al - d
	o = g
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(be) < uint32(o) {
		goto j
	}
	B = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == B {
		bf = o
		goto o
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+B))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	if bQ == bR {
		B = B + 1
		goto ae
	}
	if o == be {
		goto j
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	bT = *(*int32)(unsafe.Add(a, uint32(A+bS<<2)))
	o = o + bT
	goto ad
ac:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(A+bP<<2))) = ab
	bd = 1
	ab = ab - bd
	ay = ay + bd
	goto ab
D:
	bg = 3
	goto E
u:
	m.StepsLeft = b - 1
	Fn4652(m, aA)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, at, bb, d, W, e, t, bc, au, u, X, v, bd, av, w, Y int32
	var x, be, Z, y, aa, z, bf, aw, ax, g, h, q, ay, bg, A, ab int32
	var bh, az, aA, aB, aC, ac, aD, ad, l, n, B, aE, bi, aF, aG, ae int32
	var aH, aI, bj, aJ, C, af, bk, bl, i, aK, bm, bn, bo, aL, aM, D int32
	var bp, bq, aN, ag, br, E, aO, aP, aQ, ah, bs, F, G, r, aR, bt int32
	var ai, c, H, aS, f, I, bu, aT, J, aj, K, bv, aU, L, ak, N int32
	var bw, al, O, am, P, bx, aV, aW, j, k, s, aX, by, Q, an, bz int32
	var aY, aZ, a0, a1, ao, a2, ap, o, p, R, a3, bA, a4, a5, S, aq int32
	var a6, a7, a8, a9, ba, T, U, ar, as, bB int32
	V = 0
	if l4 != 0 {
		goto l
	}
	aI = l0 + 16
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(l1&255)+uint32(_consts[1]))))
	C = aI
	af = V
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aI+bj) <= uint32(C) {
		i = af
		aK = aJ
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(bk)+uint32(_consts[1]))))
	C = C + 1
	af = af + base.B2i32(bl == aJ)
	goto m
e:
	if i == 0 {
		goto n
	}
	if l5 != 0 {
		goto o
	}
p:
	if l3 != 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aN = bq - i
	m.StepsLeft = a - 1
	ag = Fn4984(m, aN&-8+24)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(ag)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(ag))) = 94489280513
	E = ag
	aO = aN
r:
	*(*int32)(unsafe.Add(b, uint32(E)+12)) = aO
	aP = 16
	aQ = E + aP
	ah = l0 + aP
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	F = ah + bs
	if l4 == 0 {
		goto s
	}
	c = ah
	H = aQ
	aS = i
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = F - c
	I = 0
	if base.B2i32(c&3 == I)|base.B2i32(f == I) == I {
		goto u
	}
	j = c
	k = f
	s = base.B2i32(f != I)
c:
	if s == 0 {
		goto g
	}
	aX = l1 & 255
	by = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(aX == by)|base.B2i32(uint32(k) < 4) == 0 {
		goto v
	}
	a2 = j
	ap = k
w:
	if ap == 0 {
		goto g
	}
	o = a2
	p = ap
a:
	R = o
	a3 = p
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if l1&255 == bA {
		goto y
	}
	a4 = 1
	a5 = a3 - a4
	if a5 != 0 {
		R = R + a4
		a3 = a5
		goto x
	}
g:
	S = 0
z:
	if S != 0 {
		goto A
	}
	T = c
	U = H
B:
	if uint32(F) <= uint32(T) {
		as = U
		goto h
	}
	ar = F - T
	if ar != 0 {
		goto C
	}
D:
	as = ar + U
h:
	bB = 0
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bB)
	m.StepsLeft = a
	return E
l:
	at = l0 + 16
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = at
	W = V
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = at + bb - d
	t = 0
	if base.B2i32(d&3 == t)|base.B2i32(e == t) == t {
		goto F
	}
	g = d
	h = e
	q = base.B2i32(e != t)
d:
	if q == 0 {
		goto i
	}
	ay = l1 & 255
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(ay == bg)|base.B2i32(uint32(h) < 4) == 0 {
		goto G
	}
	aD = g
	ad = h
H:
	if ad == 0 {
		goto i
	}
	l = aD
	n = ad
b:
	B = l
	aE = n
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if l1&255 == bi {
		goto J
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		B = B + aF
		aE = aG
		goto I
	}
i:
	ae = 0
K:
	if ae == 0 {
		i = W
		aK = V
		goto e
	}
	aH = 1
	d = ae + aH
	W = W + aH
	goto E
F:
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bc == l1&255 {
		goto L
	}
	au = 1
	u = e - au
	X = 0
	v = d + au
	if base.B2i32(v&3 == X)|base.B2i32(u == X) != 0 {
		g = v
		h = u
		q = base.B2i32(u != X)
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bd == l1&255 {
		l = v
		n = u
		goto b
	}
	av = 2
	w = e - av
	Y = 0
	x = d + av
	if base.B2i32(x&3 == Y)|base.B2i32(w == Y) != 0 {
		g = x
		h = w
		q = base.B2i32(w != Y)
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if be == l1&255 {
		l = x
		n = w
		goto b
	}
	Z = 3
	y = e - Z
	aa = 0
	z = d + Z
	if base.B2i32(z&Z == aa)|base.B2i32(y == aa) != 0 {
		g = z
		h = y
		q = base.B2i32(y != aa)
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bf == l1&255 {
		l = z
		n = y
		goto b
	}
	aw = 4
	ax = e - aw
	g = d + aw
	h = ax
	q = base.B2i32(ax != 0)
	goto d
L:
	l = d
	n = e
	goto b
G:
	A = g
	ab = h
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = *(*int32)(unsafe.Add(b, uint32(A)))
	az = bh ^ ay*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		l = A
		n = ab
		goto b
	}
	aB = 4
	aC = A + aB
	ac = ab - aB
	if 3 < uint32(ac) {
		A = aC
		ab = ac
		goto M
	}
	aD = aC
	ad = ac
	goto H
J:
	ae = B
	goto K
j:
	m.StepsLeft = a
	return l0
n:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if bm&64 != 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = bn + 1
	goto j
o:
	bo = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = bo + i
	goto p
q:
	aL = l3 - 1
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	D = Fn4998(m, i, aL, aM&-8+24)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	if D == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(D))) = 94489280513
	E = D
	aO = aM + aL*i
	goto r
f:
	m.StepsLeft = a
	return 0
N:
	m.StepsLeft = a
	return 0
s:
	G = ah
	r = aQ
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(F) <= uint32(G) {
		as = r
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[1]))))
	if bt == aK {
		goto P
	}
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(aR)
	ai = 1
k:
	G = G + 1
	r = r + ai
	goto O
P:
	if l3 == 0 {
		ai = l3
		goto k
	}
	base.MemoryCopy(m, r, l2, l3)
	ai = l3
	goto k
u:
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bu == l1&255 {
		goto Q
	}
	aT = 1
	J = f - aT
	aj = 0
	K = c + aT
	if base.B2i32(K&3 == aj)|base.B2i32(J == aj) != 0 {
		j = K
		k = J
		s = base.B2i32(J != aj)
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bv == l1&255 {
		o = K
		p = J
		goto a
	}
	aU = 2
	L = f - aU
	ak = 0
	N = c + aU
	if base.B2i32(N&3 == ak)|base.B2i32(L == ak) != 0 {
		j = N
		k = L
		s = base.B2i32(L != ak)
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bw == l1&255 {
		o = N
		p = L
		goto a
	}
	al = 3
	O = f - al
	am = 0
	P = c + al
	if base.B2i32(P&al == am)|base.B2i32(O == am) != 0 {
		j = P
		k = O
		s = base.B2i32(O != am)
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bx == l1&255 {
		o = P
		p = O
		goto a
	}
	aV = 4
	aW = f - aV
	j = c + aV
	k = aW
	s = base.B2i32(aW != 0)
	goto c
Q:
	o = c
	p = f
	goto a
v:
	Q = j
	an = k
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = *(*int32)(unsafe.Add(b, uint32(Q)))
	aY = bz ^ aX*16843009
	aZ = -2139062144
	if (16843008-aY|aY)&aZ != aZ {
		o = Q
		p = an
		goto a
	}
	a0 = 4
	a1 = Q + a0
	ao = an - a0
	if 3 < uint32(ao) {
		Q = a1
		an = ao
		goto R
	}
	a2 = a1
	ap = ao
	goto w
y:
	S = R
	goto z
A:
	aq = S - c
	if aq != 0 {
		goto S
	}
T:
	a6 = H + aq
	if l3 != 0 {
		goto U
	}
V:
	a7 = 1
	a8 = S + a7
	a9 = l3 + a6
	ba = aS - a7
	if ba != 0 {
		c = a8
		H = a9
		aS = ba
		goto t
	}
	T = a8
	U = a9
	goto B
S:
	base.MemoryCopy(m, H, c, aq)
	goto T
U:
	base.MemoryCopy(m, a6, l2, l3)
	goto V
C:
	base.MemoryCopy(m, U, T, ar)
	goto D
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, b, g, N, r, O, P, Q, w, R, h, x, S, T, i, j int32
	var k, U, s, V, W, X, y, Y, l, z, Z, aa, d, n, o, ab int32
	var t, ac, ad, ae, A, af, B, ag, ah, p, q, ai, aj, C, D, E int32
	var F, G, ak, al, H, e, f, I, J, K, am, u, v, an, ao int32
	L = m.G0
	b = L - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N == 6 {
		i = l1
		j = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	if r&65280 != 0 {
		goto g
	}
	w = r
h:
	if w&255 == 6 {
		goto i
	}
	h = b + 32
	m.StepsLeft = c - 1
	x = Fn703(m, h, 1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x != 0 {
		i = h
		j = x
		goto b
	}
	m.StepsLeft = c - 1
	Fn678(m, 1, 4, h)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	I = h
	J = l2
	K = l3
j:
	m.StepsLeft = c - 1
	Fn4652(m, I)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = J
	v = K
k:
	if b+16 == u {
		goto l
	}
m:
	if v == b {
		goto n
	}
f:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U == 6 {
		d = l2
		n = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	if s&65280 != 0 {
		goto o
	}
	y = s
p:
	if y&255 == 6 {
		goto q
	}
	l = b + 16
	m.StepsLeft = c - 1
	z = Fn703(m, l, 2)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z != 0 {
		d = l
		n = z
		goto c
	}
	m.StepsLeft = c - 1
	Fn678(m, 2, 4, l)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = l
	f = l3
d:
	if i != b+32 {
		u = e
		v = f
		goto k
	}
	I = i
	J = e
	K = f
	goto j
g:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	w = Q
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = b + 32
	j = R
	goto b
a:
	m.StepsLeft = c
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if ab == 6 {
		p = l3
		q = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if t&65280 != 0 {
		goto r
	}
	A = t
s:
	if A&255 == 6 {
		goto t
	}
	m.StepsLeft = c - 1
	B = Fn703(m, b, 3)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if B != 0 {
		p = b
		q = B
		goto e
	}
	m.StepsLeft = c - 1
	Fn678(m, 3, 4, b)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = d
	f = b
	goto d
o:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	y = X
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = b + 16
	n = Y
	goto c
e:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ai == 0 {
		goto u
	}
	C = 16
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(D) < uint32(E) {
		goto v
	}
	F = E
w:
	m.StepsLeft = c - 1
	G = Fn1634(m, j, n+C, q+C, F)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if al&64 != 0 {
		goto x
	}
	H = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	e = d
	f = p
	goto d
r:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	A = ae
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	p = b
	q = af
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	e = d
	f = p
	goto d
v:
	F = D
	goto w
x:
	H = 6
	goto y
l:
	m.StepsLeft = c - 1
	Fn4652(m, u)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = c - 1
	Fn4652(m, v)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, j, d, u, q, v, n, k, b, f, w, x, o, y, z, A int32
	var B, C, D, E, r, p, F, G, H, e, I, g, J, K, i, L int32
	var N, h, O, s, P, Q, l int32
	t = m.G0
	j = t - 256
	m.G0 = j
	m.StepsLeft = c - 1
	d = Fn4987(m, 4, l1, 24)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	q = l1 << 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	m.StepsLeft = c - 1
	Fn1572(m, l2, l3, j)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = d + 16
	k = l0
	b = n
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k) < uint32(l0+l1) {
		goto f
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	g = b - n
	if uint32(q) <= uint32(g) {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	i = Fn4989(m, d, 1, g, 24)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N & -513
	l = i
c:
	m.G0 = j + 256
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c
	return 0
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+f))))
	if w != 0 {
		goto h
	}
	o = b
i:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(f)
	e = o + 1
a:
	k = k + 1
	b = e
	goto e
j:
	switch f - 7 {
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
	}
	r = 7
	p = 48
	F = f&r | p
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(F)
	G = int32(uint32(f)>>6) | p
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(G)
	H = int32(uint32(f)>>3)&r | p
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(H)
	e = b + 4
	goto a
h:
	x = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	if uint32((f-127)&255) <= 160 {
		goto j
	}
	o = b + 1
	goto i
p:
	E = 102
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(E)
	e = b + 2
	goto a
l:
	D = 98
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(D)
	e = b + 2
	goto a
o:
	C = 118
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(C)
	e = b + 2
	goto a
k:
	B = 97
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(B)
	e = b + 2
	goto a
q:
	A = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
	e = b + 2
	goto a
m:
	z = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(z)
	e = b + 2
	goto a
n:
	y = 110
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	e = b + 2
	goto a
g:
	l = d
	goto c
d:
	m.StepsLeft = c - 1
	h = Fn4984(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	s = g + 1
	if s != 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		l = h
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q - 1
	l = h
	goto c
r:
	base.MemoryCopy(m, h+16, n, s)
	goto s
}
func Fn1831(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, S, c, A, T, B, U, o, V, C, D, E, F, W, X, Y int32
	var Z, aa, p, ab, ac, G, q, e, j, ad, ae, af, d, r, H, I int32
	var s, J, ag, t, K, ah, ai, u, aj, ak, al, am, an, ao, v, L int32
	var h, w, x, ap, k, N, i, aq, y, z, O, P, f, l, ar, as int32
	var Q, g, at, au, av, aw, ax, R, ay int32
	_, _, _ = al, au, aw
	n = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	A = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != A {
		goto g
	}
	o = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 7 {
		goto h
	}
	C = o
	D = 1
	E = 9
	F = 6
i:
	m.StepsLeft = b - 1
	Fn673(m, E, D, 0, F, C)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	m.StepsLeft = b - 1
	Z = Fn4513(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = 0
	q = ab
	e = ac
	j = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto j
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ad&4 != 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = ae
	r = af
	H = j
	I = e + 24
m:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s == 0 {
		goto c
	}
	if s == 10 {
		goto n
	}
	t = e
	K = s
o:
	switch K&255 - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	R = 0
	m.StepsLeft = b - 1
	Fn17415(m, R, 2, 8733635, R)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	G = d
	q = q - 1
	e = I
	j = H
	goto k
g:
	B = 1
	m.StepsLeft = b - 1
	Fn672(m, B, B)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		C = n
		D = n
		E = A
		F = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
l:
	d = G
	r = j
	H = j + 1
	I = e + 16
	goto m
q:
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	v = 4
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < w {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if w <= 47 {
		goto s
	}
t:
	k = h + 16
	N = c + 28
	i = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = base.B2i32(aq == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(k+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		g = i
		goto b
	}
	O = x - y
	P = 10
	if base.B2i32(P < O)|base.B2i32(O == P)&base.B2i32(51 <= z) != 0 {
		g = i
		goto b
	}
	f = z - 48
	l = y + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	if x == l {
		goto v
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	Q = (as - 48) & 255
	if 9 < uint32(Q) {
		g = i
		goto b
	}
	f = f*10 + Q
	l = l + 1
	goto u
p:
	if d != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	u = 4
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	al = Fn4558(m, aj, ak, c+8)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
n:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	t = J + 8
	K = ag
	goto o
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&64 != 0 {
		u = 6
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	u = 262
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if an&64 != 0 {
		v = 6
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	v = 262
	goto e
d:
	m.StepsLeft = b - 1
	aw = Fn4542(m, L, h, c+8)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
s:
	if w != 45 {
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((ap-58)&255) < 246 {
		goto d
	}
	goto t
x:
	if g == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	au = Fn4558(m, L, at, c+8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
b:
	goto x
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ar == 45 {
		goto y
	}
	if f < 0 {
		g = i
		goto b
	}
z:
	g = 1
	goto b
y:
	if f-1 < 0 {
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - f
	goto z
}
func Fn1877(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, n, H, o, I, p, q, J, r, s, t, u, K, e, L int32
	var v, N, O, P, d, h, w, x, Q, i, j, y, z, R, S, T int32
	var U, V, A, B, W, C, f, X, Y, Z, aa, k, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, D, E, ao, F, g, ap, aq int32
	var ar, as, l, at int32
	_, _, _ = ac, ak, am
	G = m.G0
	c = G - 48
	m.G0 = c
	n = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != n {
		goto h
	}
	q = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 7 {
		goto i
	}
	r = 1
	s = 9
	t = q
	u = 6
j:
	m.StepsLeft = b - 1
	Fn673(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if L == v {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = O
	h = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto c
	}
	w = d + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch x - 4 {
	case 0:
		goto l
	case 1, 2, 3:
		goto d
	case 4:
		goto m
	default:
	}
	if x == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	ae = Fn4678(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn505(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch ah - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D == 10 {
		goto p
	}
	F = d
	g = D
q:
	if g == 0 {
		goto r
	}
	if g == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	as = Fn668(m, g)
	a = m.M
	b = m.StepsLeft
	l = as
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 8559855
	m.StepsLeft = b - 1
	Fn17415(m, 0, 2, 8507950, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	d = d + (N<<1&8 ^ 24)
	h = h - 1
	goto k
h:
	o = 1
	m.StepsLeft = b - 1
	Fn672(m, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		p = 0
		r = p
		s = n
		t = 0
		u = p
		goto j
	}
a:
	m.StepsLeft = b
	return
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, z, c+32, 19)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto t
	}
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 10 {
		goto v
	}
	C = d
	f = A
w:
	if f == 0 {
		goto x
	}
	if f == 8 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn668(m, f)
	a = m.M
	b = m.StepsLeft
	k = aa
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8559855
	m.StepsLeft = b - 1
	Fn17415(m, 0, 2, 8507950, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q != 4 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = j + i
	if base.B2i32(i < 0) == base.B2i32(y < j) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_convert_i32_s(j), base.F64_convert_i32_s(i))
	goto b
z:
	m.StepsLeft = b - 1
	ac = Fn4678(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if V&254 == 4 {
		goto z
	}
	goto u
v:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	f = W
	goto w
x:
	k = 8596925
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k = Z + 16
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	am = Fn4678(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	m.StepsLeft = b - 1
	ak = Fn4678(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	g = ao
	goto q
r:
	l = 8596925
	goto f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	l = ar + 16
	goto f
}
func Fn1878(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, k, H, l, I, n, o, J, p, q, r, s, K, e, L int32
	var N, O, P, d, h, t, u, Q, v, w, x, y, R, S, T, U int32
	var V, z, A, W, B, f, X, Y, Z, aa, i, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, C, D, ao, E, g, ap, aq, ar int32
	var as, j, at int32
	var F int64
	_, _, _ = ac, ak, am
	G = m.G0
	c = G - 48
	m.G0 = c
	k = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != k {
		goto h
	}
	o = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 7 {
		goto i
	}
	p = 6
	q = o
	r = 9
	s = 1
j:
	m.StepsLeft = b - 1
	Fn673(m, r, s, 0, p, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = O
	h = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto c
	}
	t = d + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch u - 4 {
	case 0:
		goto l
	case 1, 2, 3:
		goto d
	case 4:
		goto m
	default:
	}
	if u == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	ae = Fn4683(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn505(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch ah - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 10 {
		goto p
	}
	E = d
	g = C
q:
	if g == 0 {
		goto r
	}
	if g == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	as = Fn668(m, g)
	a = m.M
	b = m.StepsLeft
	j = as
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 8568766
	m.StepsLeft = b - 1
	Fn17415(m, 0, 2, 8507950, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	d = d + (N<<1&8 ^ 24)
	h = h - 1
	goto k
h:
	l = 1
	m.StepsLeft = b - 1
	Fn672(m, l, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		n = 0
		p = n
		q = 0
		r = k
		s = n
		goto j
	}
a:
	m.StepsLeft = b
	return
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, y, c+32, 19)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto t
	}
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 10 {
		goto v
	}
	B = d
	f = z
w:
	if f == 0 {
		goto x
	}
	if f == 8 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn668(m, f)
	a = m.M
	b = m.StepsLeft
	i = aa
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8568766
	m.StepsLeft = b - 1
	Fn17415(m, 0, 2, 8507950, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q != 4 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	F = base.I64_extend_i32_s(v) * base.I64_extend_i32_s(w)
	x = base.I32_wrap_i64(F)
	if base.I32_wrap_i64(int64(uint64(F)>>32)) == x>>31 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i32_s(v), base.F64_convert_i32_s(w))
	goto b
z:
	m.StepsLeft = b - 1
	ac = Fn4683(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if V&254 == 4 {
		goto z
	}
	goto u
v:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	f = W
	goto w
x:
	i = 8596925
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i = Z + 16
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	am = Fn4683(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	m.StepsLeft = b - 1
	ak = Fn4683(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	g = ao
	goto q
r:
	j = 8596925
	goto f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	j = ar + 16
	goto f
}
func Fn1888(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, l, aa, a8, ab, a9, ac, ba, ad, ae, af, ag, bb, j, c, bc int32
	var bd, be, bf, n, bg, bh, bi, ah, bj, ai, bk, aj, ak, o, bl, bm int32
	var C, al, D, bn, bo, bp, am, bq, an, br, ao, ap, p, bs, bt, E int32
	var aq, F, bu, bv, bw, ar, bx, as, by, at, au, q, bz, bA, G, av int32
	var bB, bC, f, bD, bE, bF, bG, aw, bH, ax, bI, ay, az, r, bJ, bK int32
	var H, aA, bL, g, aB, bM, bN, I, J, bO, aC, K, aD, s, t, bP int32
	var aE, bQ, bR, aF, L, aG, N, aH, aI, u, bS, bT, bU, aJ, bV, aK int32
	var bW, aL, aM, v, bX, bY, O, aN, e, P, Q, bZ, w, aO, k, b0 int32
	var R, S, aP, aQ, h, x, b1, b2, aR, i, y, b3, b4, b5, aS, b6 int32
	var aT, b7, aU, aV, z, b8, b9, T, aW, ca, cb, U, V, cc, aX, W int32
	var aY, A, B, cd, aZ, ce, cf, a0, X, a1, Y, a2, a3, a4 int32
	var d, a5, Z, a6 float64
	_, _ = bM, ca
	a7 = m.G0
	l = a7 - 16
	m.G0 = l
	aa = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a8 != aa {
		goto y
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ba == 7 {
		goto z
	}
	ad = 6
	ae = aa
	af = l0 - -64
	ag = 9
A:
	m.StepsLeft = b - 1
	Fn673(m, ag, ae, 0, ad, af)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return
z:
	j = l0 + 48
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bc - 1 {
	case 0:
		goto B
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
	default:
	case 8:
		goto H
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8659365, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	goto a
y:
	ab = 2
	m.StepsLeft = b - 1
	Fn672(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 == 0 {
		ac = 0
		ad = ac
		ae = ac
		af = 0
		ag = 1
		goto A
	}
b:
	m.StepsLeft = b
	return
G:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	P = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < P {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P <= 47 {
		goto I
	}
J:
	w = e + 16
	aO = l + 12
	k = 0
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	R = base.B2i32(b0 == 45)
	S = int32(*(*int8)(unsafe.Add(a, uint32(w+R))))
	if base.B2i32(S == 48)&base.B2i32(2 <= uint32(Q)) != 0 {
		i = k
		goto c
	}
	aP = Q - R
	aQ = 10
	if base.B2i32(aQ < aP)|base.B2i32(aP == aQ)&base.B2i32(51 <= S) != 0 {
		i = k
		goto c
	}
	h = S - 48
	x = R + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = h
	if Q == x {
		goto L
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+x))))
	aR = (b2 - 48) & 255
	if 9 < uint32(aR) {
		i = k
		goto c
	}
	h = h*10 + aR
	x = x + 1
	goto K
E:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bS&4 != 0 {
		goto M
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = aK + (bW|u)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == -1 {
		goto e
	}
	v = aM + aK
	bX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if u == bX {
		goto O
	}
P:
	aL = v + 12
	goto N
B:
	m.StepsLeft = b - 1
	Fn4469(m, 8192, 8748423, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aB == 0 {
		goto Q
	}
	I = aB
R:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(J+(bO|I)<<2)))
	if aC == -1 {
		goto q
	}
	K = aC + J
	aD = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aD == g {
		N = K
		goto r
	}
	s = K
	t = aD
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(bP != I) != 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aE != bQ {
		goto s
	}
	m.StepsLeft = b - 1
	bR = Fn17657(m, t+16, g+16, aE)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		N = s
		goto r
	}
s:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aF == -1 {
		goto q
	}
	L = aF + J
	aG = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aG != g {
		s = L
		t = aG
		goto S
	}
	N = L
r:
	aH = N
T:
	if aH != 0 {
		goto U
	}
	aI = 2
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aI
	goto a
F:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto W
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto X
	}
	f = base.I32_trunc_sat_f64_s(d)
t:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(f)) == 0 {
		goto Y
	}
Z:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bE&4 != 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = ax + (bI|f)<<2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == -1 {
		goto f
	}
	r = az + ax
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if f == bJ {
		goto ac
	}
ad:
	ay = r + 12
	goto ab
C:
	F = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bu&4 != 0 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = as + (by|F)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == -1 {
		goto g
	}
	q = au + as
	bz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if F == bz {
		goto ag
	}
ah:
	at = q + 12
	goto af
D:
	D = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bn&4 != 0 {
		goto ai
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = an + (br|D)<<2
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		goto h
	}
	p = ap + an
	bs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if D == bs {
		goto ak
	}
al:
	ao = p + 12
	goto aj
H:
	m.StepsLeft = b - 1
	Fn3266(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	n = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bg&4 != 0 {
		goto am
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = ai + (bk|n)<<2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == -1 {
		goto i
	}
	o = ak + ai
	bl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if n == bl {
		goto ao
	}
ap:
	aj = o + 12
	goto an
aq:
	if C != 0 {
		goto ar
	}
	al = 2
as:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	goto a
j:
	goto aq
i:
	C = 0
	goto j
am:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bh) <= uint32(n) {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = bi + n<<4
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if bj != 0 {
		C = ah
		goto j
	}
	goto i
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bm == 0 {
		C = o
		goto j
	}
	goto ap
ar:
	al = 3
	goto as
at:
	if E != 0 {
		goto au
	}
	aq = 2
av:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	goto a
k:
	goto at
h:
	E = 0
	goto k
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bo) <= uint32(D) {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = bp + 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if bq != 0 {
		E = am
		goto k
	}
	goto h
ak:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bt == 0 {
		E = p
		goto k
	}
	goto al
au:
	aq = 3
	goto av
aw:
	if G != 0 {
		goto ax
	}
	av = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	goto a
l:
	goto aw
g:
	G = 0
	goto l
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bv) <= uint32(F) {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = bw + 0
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if bx != 0 {
		G = ar
		goto l
	}
	goto g
ag:
	bA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bA == 0 {
		G = q
		goto l
	}
	goto ah
ax:
	av = 3
	goto ay
W:
	m.StepsLeft = b - 1
	Fn4661(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	f = 0
	goto t
X:
	m.StepsLeft = b - 1
	Fn4661(m, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	a5 = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), a5)), d)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto az
	}
	a6 = Z
aA:
	f = base.I32_trunc_sat_f64_u(a6)
	goto t
az:
	a6 = base.F64_add(base.F64_ceil(Z), a5)
	goto aA
Y:
	m.StepsLeft = b - 1
	Fn4662(m, d)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto Z
aB:
	if H != 0 {
		goto aC
	}
	aA = 2
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	goto a
m:
	goto aB
f:
	H = 0
	goto m
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bF) <= uint32(f) {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = bG + f<<4
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if bH != 0 {
		H = aw
		goto m
	}
	goto f
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bK == 0 {
		H = r
		goto m
	}
	goto ad
aC:
	aA = 3
	goto aD
Q:
	m.StepsLeft = b - 1
	bM = Fn4490(m, g)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = bN
	goto R
q:
	aH = 0
	goto T
U:
	aI = 3
	goto V
aE:
	if O != 0 {
		goto aF
	}
	aN = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	goto a
n:
	goto aE
e:
	O = 0
	goto n
M:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bT) <= uint32(u) {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = bU + u<<4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if bV != 0 {
		O = aJ
		goto n
	}
	goto e
O:
	bY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bY == 0 {
		O = v
		goto n
	}
	goto P
aF:
	aN = 3
	goto aG
u:
	if a3 != 0 {
		goto aH
	}
	a4 = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	goto a
d:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aW == 0 {
		goto aJ
	}
	U = aW
aK:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(V+(cc|U)<<2)))
	if aX == -1 {
		goto v
	}
	W = aX + V
	aY = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aY == e {
		Y = W
		goto w
	}
	A = W
	B = aY
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if base.B2i32(B == 0)|base.B2i32(cd != U) != 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aZ != ce {
		goto x
	}
	m.StepsLeft = b - 1
	cf = Fn17657(m, B+16, e+16, aZ)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		Y = A
		goto w
	}
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a0 == -1 {
		goto v
	}
	X = a0 + V
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a1 != e {
		A = X
		B = a1
		goto aL
	}
	Y = X
w:
	a2 = Y
aM:
	a3 = a2
	goto u
I:
	if P != 45 {
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((bZ-58)&255) < 246 {
		goto d
	}
	goto J
aN:
	if i == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b3&4 != 0 {
		goto aO
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = aT + (b7|y)<<2
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == -1 {
		goto o
	}
	z = aV + aT
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if y == b8 {
		goto aQ
	}
aR:
	aU = z + 12
	goto aP
c:
	goto aN
L:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b1 == 45 {
		goto aS
	}
	if h < 0 {
		i = k
		goto c
	}
aT:
	i = 1
	goto c
aS:
	if h-1 < 0 {
		i = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0 - h
	goto aT
aU:
	a3 = T
	goto u
p:
	goto aU
o:
	T = 0
	goto p
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b4) <= uint32(y) {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = b5 + y<<4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if b6 != 0 {
		T = aS
		goto p
	}
	goto o
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if b9 == 0 {
		T = z
		goto p
	}
	goto aR
aJ:
	m.StepsLeft = b - 1
	ca = Fn4490(m, e)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = cb
	goto aK
v:
	a2 = 0
	goto aM
aH:
	a4 = 3
	goto aI
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, S, k, T, U, V, o, E, p, q, u, F, W, X, v, d int32
	var g, w, Y, Z, G, x, y, H, I, c, f, e, z, J, A, B int32
	var K, L, r, N, O, C, D, P, Q, R, aa, ab, h, i, j, l int32
	var n, ac, ad, s int32
	t = 0
	S = m.G0
	k = S + -8192
	m.G0 = k
	T = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if T != 123 {
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if U != 125 {
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if V == 0 {
		goto e
	}
d:
	o = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	if 123 == E {
		p = o
		goto i
	}
	if E != 0 {
		o = o + 2
		goto h
	}
	p = 0
i:
	if p == 0 {
		goto e
	}
	q = t
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = q + k
	F = l0 + q
	if p != F {
		goto k
	}
	X = 0
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(X)
	v = p + 2
	d = v
	g = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch w - 123 {
	case 0:
		goto m
	case 1:
		l = d
		n = g
		goto b
	case 2:
		goto n
	default:
	}
	if w != 91 {
		goto o
	}
	G = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = G + 2
	y = int32(*(*uint16)(unsafe.Add(b, uint32(x))))
	if y != 0 {
		goto q
	}
	H = 0
r:
	if H != 0 {
		G = x
		goto p
	}
	if y != 0 {
		goto s
	}
	I = d
t:
	l = I
	n = g
b:
	d = l + 2
	g = n
	goto l
c:
	m.G0 = k - -8192
	m.StepsLeft = a
	return s
e:
	m.StepsLeft = a - 1
	ac = Fn2124(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	s = ac
	goto c
k:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(W)
	q = q + 2
	goto j
n:
	if g == 0 {
		goto u
	}
	l = d
	n = g - 1
	goto b
m:
	l = d
	n = g + 1
	goto b
o:
	if w != 0 {
		l = d
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	Y = Fn2124(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		s = Y
		goto c
	}
f:
	m.StepsLeft = a
	return 0
q:
	H = base.B2i32(y != 93)
	goto r
s:
	I = x
	goto t
u:
	c = v
	f = v
	e = t
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(c) {
		goto w
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	switch z - 123 {
	case 0:
		goto x
	case 1:
		h = c
		i = f
		j = e
		goto a
	case 2:
		goto y
	default:
	}
	if z == 44 {
		goto z
	}
	if z != 91 {
		h = c
		i = f
		j = e
		goto a
	}
	J = c
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = J + 2
	B = int32(*(*uint16)(unsafe.Add(b, uint32(A))))
	if B != 0 {
		goto B
	}
	K = 0
C:
	if K != 0 {
		J = A
		goto A
	}
	if B != 0 {
		goto D
	}
	L = c
E:
	h = L
	i = f
	j = e
a:
	c = h + 2
	f = i
	e = j
	goto v
w:
	s = 0
	goto c
g:
	r = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = r + u
	O = r + f
	if uint32(c) <= uint32(O) {
		goto G
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(O))))
	*(*uint16)(unsafe.Add(b, uint32(N))) = uint16(ab)
	r = r + 2
	goto F
z:
	if e != 0 {
		h = c
		i = f
		j = e
		goto a
	}
	goto g
y:
	if e == 0 {
		goto g
	}
	h = c
	i = f
	j = e - 1
	goto a
x:
	h = c
	i = f
	j = e + 1
	goto a
B:
	K = base.B2i32(B != 93)
	goto C
D:
	L = A
	goto E
H:
	h = c
	i = c + 2
	j = e
	goto a
G:
	C = N
	D = d + 2
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	*(*uint16)(unsafe.Add(b, uint32(C))) = uint16(P)
	Q = 2
	if P != 0 {
		C = C + Q
		D = D + Q
		goto I
	}
	m.StepsLeft = a - 1
	R = Fn2123(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	switch R + 3 {
	case 0, 3:
	default:
		s = R
		goto c
	}
J:
	goto H
	goto J
}
func Fn2359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, v, w, x, y, c, k, e, f, z, A, l, B, C, D int32
	var E, F, G, H, I, J, g, n, o, d, p, K, L, N, h, q int32
	var O, P, Q, R, S, T, i, r, s, U, V, t, W, X int32
	var Y, Z, aa, ab, ac, ad int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u - 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ad
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2351(m, S, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = l1
j:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if r != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = i
	m.StepsLeft = b
	return k
f:
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2351(m, x, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return w
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return k
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto m
	}
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aa
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2351(m, I, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = l1
o:
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g
	m.StepsLeft = b
	return k
m:
	if f != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2351(m, C, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return k
r:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l1 == z {
		goto s
	}
	l = f
t:
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if B != l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = A
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2351(m, F, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = H
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	goto q
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2351(m, W, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	goto c
u:
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = h
	if h == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = V
	goto e
h:
	d = c
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p != 0 {
		d = p
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if d != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	if h != 0 {
		t = l1
		goto e
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2351(m, P, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = R
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	goto l
}
func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, af, d, r, L, ag, k, ah, l, s, t, N, ai, u, aj, O int32
	var P, Q, ak, v, R, al, am, f, an, ao, g, ap, n, o, w, aq int32
	var S, x, y, z, T, U, V, A, W, B, p, q, C, ar, X, D int32
	var E, F, Y, Z, aa, G, ab, H, I, J, ac, as, at, i, h, au int32
	var av, aw, ax, ay, ad, az, aA, aB, aC, aD, ae, aE, aF, aG, e, aH int32
	var aI, K, aJ, aK, aL, aM, aN, aO, j int32
	_, _ = aJ, aN
	c = 0
	af = m.G0
	d = af - 608
	m.G0 = d
	if l4 == c {
		k = c
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn3169(m, l4, 8542696, 8470310)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		k = c
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(r)+8)))
	if L == 1 {
		k = c
		goto d
	}
	if L != 6 {
		l = c
		goto j
	}
	ag = *(*int32)(unsafe.Add(b, uint32(r)))
	k = ag
d:
	m.StepsLeft = a - 1
	ah = Fn2674(m, k)
	b = m.M
	a = m.StepsLeft
	l = ah
j:
	if l == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	am = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn2676(m, l, l1, am)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f == 0 {
		j = c
		goto c
	}
	m.StepsLeft = a - 1
	ao = Fn17670(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn2676(m, l, l2, ao)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if g == 0 {
		e = c
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	if n == 0 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	if o == 0 {
		e = c
		goto b
	}
	if n != o {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if p == 0 {
		e = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if q == 0 {
		e = c
		goto b
	}
	if p != q {
		goto n
	}
o:
	I = *(*int32)(unsafe.Add(b, uint32(f)+16))
	J = *(*int32)(unsafe.Add(b, uint32(g)+16))
	ac = 0
	if base.B2i32(base.B2i32(I == J)|base.B2i32(I*J == ac) == ac)&base.B2i32(I+J != 21) != 0 {
		e = c
		goto b
	}
	as = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if as == 0 {
		e = c
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if at == 0 {
		e = c
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	h = Fn2778(m, l0, l1, i, l4, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if h == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(b, uint32(f)+20))
	*(*int32)(unsafe.Add(b, uint32(d)+80)) = ax
	m.StepsLeft = a - 1
	Fn3143(m, h, 8986036, d+80)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ad = d + 96
	m.StepsLeft = a - 1
	az = Fn2779(m, h, ad)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if uint32(az-400) <= 4294967195 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(b, uint32(g)+20))
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = aC
	m.StepsLeft = a - 1
	Fn3143(m, h, 8986058, d - -64)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ae = d + 96
	m.StepsLeft = a - 1
	aE = Fn2779(m, h, ae)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 4294967195 < uint32(aE-300) {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = ae
	m.StepsLeft = a - 1
	Fn3062(m, l0, l4, l3, 2, 1, 25, 8511009, d+48)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
s:
	e = h
b:
	m.StepsLeft = a - 1
	Fn2677(m, f)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if g != 0 {
		goto t
	}
e:
	K = 0
	if e == K {
		j = K
		goto c
	}
	m.StepsLeft = a - 1
	aJ = Fn3125(m, e, 3)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	j = K
c:
	m.G0 = d + 608
	m.StepsLeft = a
	return j
k:
	s = 0
	t = *(*int32)(unsafe.Add(b, _consts[5]))
	if t == s {
		v = s
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(t)+12))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if ai == 1 {
		Q = N
		goto g
	}
	m.StepsLeft = a - 1
	u = Fn3194(m, t)
	b = m.M
	a = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	switch aj - 1 {
	case 0:
		Q = u
		goto g
	case 1:
		goto u
	default:
		v = s
	}
f:
	R = v
v:
	*(*int32)(unsafe.Add(b, uint32(d))) = R
	m.StepsLeft = a - 1
	Fn4479(m, 8555994, d)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = c
	goto c
g:
	ak = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	v = ak + 16
	goto f
u:
	O = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if O != 0 {
		goto w
	}
	P = 8576197
x:
	R = P
	goto v
w:
	P = O + 16
	goto x
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a - 1
	Fn2677(m, f)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2677(m, g)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn3125(m, h, 3)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = 1
	goto c
l:
	w = *(*int32)(unsafe.Add(b, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if w != aq {
		e = c
		goto b
	}
	S = 16
	x = 0
	if w == x {
		B = x
		goto h
	}
	y = n + S
	z = o + S
	T = w
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if U == V {
		goto z
	}
	B = U - V
h:
	if B != 0 {
		e = c
		goto b
	}
	goto m
z:
	A = 1
	W = T - A
	if W != 0 {
		y = y + A
		z = z + A
		T = W
		goto y
	}
	B = x
	goto h
n:
	C = *(*int32)(unsafe.Add(b, uint32(p)+12))
	ar = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if C != ar {
		e = c
		goto b
	}
	X = 16
	D = 0
	if C == D {
		H = D
		goto i
	}
	E = p + X
	F = q + X
	Y = C
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if Z == aa {
		goto B
	}
	H = Z - aa
i:
	if H != 0 {
		e = c
		goto b
	}
	goto o
B:
	G = 1
	ab = Y - G
	if ab != 0 {
		E = E + G
		F = F + G
		Y = ab
		goto A
	}
	H = D
	goto i
p:
	av = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = av
	m.StepsLeft = a - 1
	Fn3062(m, l0, l4, l3, 2, 1, 66, 8788081, d+16)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = c
	goto b
q:
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = ad
	m.StepsLeft = a - 1
	Fn3062(m, l0, l4, l3, 2, 1, 25, 8511009, d+32)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = a - 1
	Fn2677(m, g)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2809(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, p, i, q, g, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, j, c, G, k, d, e, H, l, I, J, K int32
	var L, N, n, O, P, h, Q, R, S, T, U, V int32
	o = m.G0
	f = o - 16
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 1 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch s - 1 {
	case 0:
		goto d
	case 1, 2:
		goto e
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
	default:
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	i = 1
	m.StepsLeft = b - 1
	Fn672(m, i, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = b - 1
	Fn673(m, 1, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	n = Fn4580(m, 13338388, N)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	h = P
m:
	if h != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+192))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	goto a
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if G&4 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
i:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto a
h:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+120))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	goto a
g:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+220))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto a
f:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+216))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto a
e:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto a
d:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+248))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto a
o:
	k = c + 16
	m.StepsLeft = b - 1
	d = Fn17670(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4984(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(I)
	goto a
q:
	base.MemoryCopy(m, l, k, d)
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
l:
	h = 0
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	m.StepsLeft = b - 1
	Q = Fn4452(m, 0, 8901489, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	goto a
}
func Fn2811(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, p, q, r, F, s, k, G, t, u, H, I, v, w, x int32
	var y, J, K, e, l, z, L, N, O, A, h, f, c, n, i, B int32
	var o, j, P, Q, R, S, g, T, U, C, D, V, W, X, Y, Z int32
	E = m.G0
	d = E - 16
	m.G0 = d
	p = 10
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto e
	}
	if q == 1 {
		e = p
		goto d
	}
	k = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto f
	}
	u = 2
	m.StepsLeft = b - 1
	H = Fn697(m, k, d+12, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
	v = 9
	w = k
	x = u
h:
	y = 0
	m.StepsLeft = b - 1
	Fn673(m, v, x, y, y, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	l = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if base.B2i32(z == 6)&base.B2i32(e != 10) == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if e&-3 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = 0
	n = -2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+16))))
	if base.B2i32(i != 32)&base.B2i32(4 < uint32((i-9)&255))|base.B2i32(c == f) == 0 {
		goto k
	}
	if uint32(f-c) < 3 {
		goto c
	}
	o = base.B2i32((i-43)&253 == 0)
	j = h + o + c
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if P != 48 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j+17))))
	if Q|32 != 98 {
		goto c
	}
	if i != 45 {
		goto l
	}
	m.StepsLeft = b - 1
	g = Fn4984(m, c^-1+f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	C = f - o - c - 2
	if C != 0 {
		goto m
	}
n:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f+n))) = uint8(D)
	m.StepsLeft = b - 1
	V = Fn17654(m, g, D, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	m.StepsLeft = b - 1
	Fn4936(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = K
	goto d
e:
	r = 1
	m.StepsLeft = b - 1
	Fn672(m, r, 2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		s = 0
		v = r
		w = s
		x = s
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	e = t
	goto d
i:
	if z == 4 {
		goto o
	}
	m.StepsLeft = b - 1
	N = Fn4665(m, l, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = N
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	A = L
	goto p
c:
	m.StepsLeft = b - 1
	Y = Fn17654(m, h+16, 0, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto b
k:
	B = 1
	c = c + B
	n = n - B
	goto j
l:
	m.StepsLeft = b - 1
	R = Fn17654(m, j+18, 0, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto b
m:
	base.MemoryCopy(m, g+o, j+18, C)
	goto n
}
func Fn2870(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, V, c, n, W, X, Y, o, p, g, q, r, h, s, F, d int32
	var Z, i, aa, ab, G, ac, t, H, u, v, w, I, e, x, f, y int32
	var J, z, j, A, ad, K, L, k, N, O, l, P, Q, R, S, ae int32
	var af, T, U, B, C, ag, ah, ai, aj, D int32
	E = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	m.StepsLeft = b - 1
	X = Fn710(m, W, 8597128, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	F = base.B2i32(g == s) & base.B2i32(h == s) & base.B2i32(uint32(r) < uint32(p))
	if F != 0 {
		goto f
	}
	d = o
g:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	i = Fn4998(m, Z+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	G = Fn4998(m, ab+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4936(m, i)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
d:
	D = p * g
	goto c
e:
	D = r * h
	goto c
f:
	d = q
	goto g
h:
	if F != 0 {
		goto i
	}
	t = q
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = -1
	v = i
	w = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	u = u + 1
	v = v + 4
	w = w + g
	goto k
i:
	t = o
	goto j
l:
	I = 16
	x = i
	y = G
	z = H
	A = E
	e = x
	f = y
	J = z
	j = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(j) < uint32(ad) {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+J<<2)))
	m.StepsLeft = b - 1
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4936(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = ag
	goto c
n:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = K + h
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	k = 0
	N = K
	O = L
	l = 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if !(uint32(k) < uint32(P)) {
		x = f
		y = e
		z = P
		A = j + 1
		e = x
		f = y
		J = z
		j = A
		goto m
	}
	Q = O + g
	R = *(*int32)(unsafe.Add(a, uint32(e+l)))
	S = R + h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+(t+I)))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+(d+I)))))
	if ae != af {
		goto p
	}
	T = 0
q:
	U = T + N
	if S < U {
		goto r
	}
	B = U
s:
	if Q < B {
		goto t
	}
	C = B
u:
	*(*int32)(unsafe.Add(a, uint32(f+l))) = C
	k = k + 1
	N = R
	O = C
	l = l + 4
	goto o
p:
	T = s
	goto q
r:
	B = S
	goto s
t:
	C = Q
	goto u
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, K, L, d, o, p, N, O, f, P, q, Q, r, s, R int32
	var i, S, T, j, U, V, W, X, Y, Z, t, c, aa, ab, u, ac int32
	var ad, v, ae, af, ag, w, ah, ai, x, e, y, z, A, aj, k, B int32
	var ak, g, al, C, D, E, am, l, an, F, ao, G, ap, aq, ar, n int32
	var as, H, at, I, au, av, aw int32
	var ax int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 12 {
		goto i
	}
	d = h
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + o
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if N == 0 {
		goto k
	}
	f = p
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch P - 8 {
	case 0:
		r = d
		goto d
	default:
	case 2:
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3493(m, d, l0+X, l1, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto b
	}
	e = 13434128
o:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&65280 == 0 {
		g = e
		goto e
	}
	if y&255 == 10 {
		goto p
	}
	k = e
q:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
	g = k
e:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+C))) = ax
	D = al
	E = C
r:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = D
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if an == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4651(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if as == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4651(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
i:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	d = L
	goto j
k:
	m.StepsLeft = b - 1
	Fn3275(m, o, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		f = 13434128
		goto l
	}
a:
	m.StepsLeft = b
	return 0
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 10 {
		goto s
	}
	u = f
t:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	v = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, u, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ag - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	x = 0
	if base.B2i32(ai == x)|base.B2i32(v == x) != 0 {
		goto b
	}
	e = v
	goto o
d:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if S == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	j = Fn4674(m, i)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		t = j
		c = j
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = 0
	E = W
	goto r
m:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if Q != 8 {
		goto n
	}
	r = q + 8
	goto d
u:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	t = T
	c = 0
	goto h
s:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	u = ab + 8
	goto t
p:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = z + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aj == 0 {
		g = A
		goto e
	}
	k = A
	goto q
}
func Fn3502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, h, P, Q, d, n, o, R, S, f, T, p, U, q, r, s int32
	var t, u, V, W, i, v, X, w, x, Y, Z, y, aa, ab, j, ac int32
	var ad, ae, z, c, af, ag, A, ah, ai, B, aj, ak, al, C, am, an int32
	var D, e, E, F, G, ao, k, H, ap, g, aq, I, J, K, ar, l int32
	var as, L, at, N, au, av, aw int32
	var ax int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if P == 12 {
		goto h
	}
	d = h
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + n
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if R == 0 {
		goto j
	}
	f = o
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch T - 8 {
	case 0:
		q = d
		goto d
	default:
	case 2:
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3275(m, w, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 13434128
o:
	m.StepsLeft = b - 1
	Fn3493(m, d, y, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto b
	}
	e = 13434128
p:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E&65280 == 0 {
		g = e
		goto e
	}
	if E&255 == 10 {
		goto q
	}
	k = e
r:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	g = k
e:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+I))) = ax
	J = I
	K = aq
s:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = K
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if as == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	N = at - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4651(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
h:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Q
	goto i
j:
	m.StepsLeft = b - 1
	Fn3275(m, n, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		f = 13434128
		goto k
	}
a:
	m.StepsLeft = b
	return 0
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if af == 10 {
		goto t
	}
	A = f
u:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	m.StepsLeft = b - 1
	B = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, z, A, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	D = 0
	if base.B2i32(an == D)|base.B2i32(B == D) != 0 {
		goto b
	}
	e = B
	goto p
v:
	m.StepsLeft = b - 1
	j = Fn4674(m, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if j != 0 {
		z = j
		c = j
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad&6 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = ae
	K = 0
	goto s
d:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3275(m, s, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	i = 13434128
	v = W
x:
	if v&255 != 6 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	z = X
	c = 0
	goto g
l:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if U != 8 {
		goto m
	}
	q = p + 8
	goto d
w:
	i = t
	v = u
	goto x
n:
	y = x
	goto o
t:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	A = ag + 8
	goto u
q:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = F + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if ao == 0 {
		g = G
		goto e
	}
	k = G
	goto r
}
func Fn3519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, e, L, l, N, n, o, p, q, r, O, P, g, s, Q int32
	var t, u, R, S, v, T, U, h, V, W, i, X, w, Y, x, Z int32
	var aa, ab, ac, y, c, ad, ae, z, af, ag, ah, A, ai, aj, B, d int32
	var C, D, E, ak, j, F, al, f, am, G, an, ao, k, ap, H, aq int32
	var I, ar, as, at int32
	var au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch L - 8 {
	case 0:
		n = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3275(m, t, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 13434128
l:
	m.StepsLeft = b - 1
	Fn3493(m, e, v, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto e
	}
	d = 13434128
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C&65280 == 0 {
		f = d
		goto f
	}
	if C&255 == 10 {
		goto n
	}
	j = d
o:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	f = j
f:
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + am
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(G))) = au
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ap == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aq - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4651(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at + 56
g:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	m.StepsLeft = b - 1
	z = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, y, l0+J, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	B = 0
	if base.B2i32(aj == B)|base.B2i32(z == B) != 0 {
		goto e
	}
	d = z
	goto m
p:
	m.StepsLeft = b - 1
	h = Fn4674(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		y = h
		c = h
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if X == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Y - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4651(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if r != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3275(m, p, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	g = 13434128
	s = P
r:
	if s&255 != 6 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Q
	c = 0
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if N != 8 {
		goto j
	}
	n = l + 8
	goto d
q:
	g = q
	s = r
	goto r
a:
	m.StepsLeft = b
	return 0
k:
	v = u
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ak == 0 {
		f = E
		goto f
	}
	j = E
	goto o
}
func Fn3551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, g, r, i, s, D, E, c, t, u, F, v, j, w, G int32
	var H, k, I, J, h, K, x, l, y, L, N, O, P, Q, R, d int32
	var n, S, T, U, V, W, X, e, Y, o, Z, aa, p, z, ab, ac int32
	var ad, ae, q, af, A, ag, B, ah, ai, aj int32
	_ = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if i&6 != 0 {
		goto j
	}
	if i != 8 {
		goto k
	}
	s = l0 + g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if D != 0 {
		c = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn3275(m, g, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 13434128
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch t - 8 {
	case 0:
		v = f
		goto g
	case 1:
		goto d
	case 2:
		goto l
	default:
	}
	if t != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3493(m, f, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ad&6 == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if af == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ag - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4651(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aj + 56
j:
	c = l0 + g
	goto c
k:
	if i != 1 {
		c = 0
		goto c
	}
	c = g
	goto c
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3545(m, j, w, k, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + aa
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if z&65280 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if n == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if S&33554431 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3544(m, n, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = d
	goto f
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = G + H
	I = *(*int32)(unsafe.Add(a, uint32(j)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	h = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, w, 2, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x == 15 {
		goto n
	}
	if x != 10 {
		d = h
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	y = l + 8
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L == 0 {
		d = y
		goto h
	}
	m.StepsLeft = b - 1
	Fn3525(m, l, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = y
	goto f
l:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if F != 8 {
		goto d
	}
	v = u + 8
	goto g
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = d
	goto f
}
func Fn3769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, d, ak, I, al, n, am, J, K, an, L, ao, N, e, h, ap int32
	var aq, f, u, v, ar, o, O, l, as, w, x, P, Q, i, p, at int32
	var au, R, j, av, aw, ax, ay, az, c, S, aA, aB, y, z, aC, T int32
	var A, U, q, r, aD, V, aE, aF, W, B, X, C, D, aG, k, aH int32
	var aI, aJ, Y, aK, Z, aL, aa, ab, s, aM, aN, E, aO, F, aP, g int32
	var ac, ad, ae, aQ, G, af, aR, t, aS, ag, aT, aU, H, aV, ah, aW int32
	var ai, aX, aY, aZ int32
	var a0 int64
	_ = aA
	aj = m.G0
	d = aj - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch am - 7 {
	case 0:
		N = n
		goto g
	default:
		L = n
	case 3:
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn3765(m, L, I, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aV == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aW - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn4651(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aZ + 28
g:
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	h = I
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch ap - 4 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	m.StepsLeft = b - 1
	aw = Fn3270(m, e, h, d, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	switch aw - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
i:
	g = 13434128
d:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ac&65280 == 0 {
		t = g
		goto j
	}
	if ac&255 == 10 {
		goto x
	}
	G = g
y:
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
	t = G
j:
	a0 = *(*int64)(unsafe.Add(a, uint32(t)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = l0 + aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(ag))) = a0
	goto q
o:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = J + 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if an == 7 {
		N = K
		goto g
	}
	L = K
	goto p
b:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aH&4 != 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = Z + (aL|k)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == -1 {
		goto B
	}
	s = ab + Z
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if k == aM {
		goto C
	}
D:
	aa = s + 12
	goto A
c:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == 0 {
		goto E
	}
	y = S
F:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z+(aC|y)<<2)))
	if T == -1 {
		goto k
	}
	A = T + z
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U == c {
		C = A
		goto l
	}
	q = A
	r = U
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aD != y) != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V != aE {
		goto m
	}
	m.StepsLeft = b - 1
	aF = Fn17657(m, r+16, c+16, V)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		C = q
		goto l
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W == -1 {
		goto k
	}
	B = W + z
	X = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if X != c {
		q = B
		r = X
		goto G
	}
	C = B
l:
	D = C
H:
	if D != 0 {
		g = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3261(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto i
u:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	h = av + 8
	goto r
t:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u <= 47 {
		goto I
	}
J:
	o = f + 16
	O = d + 12
	l = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(as == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(o+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		j = l
		goto a
	}
	P = v - w
	Q = 10
	if base.B2i32(Q < P)|base.B2i32(P == Q)&base.B2i32(51 <= x) != 0 {
		j = l
		goto a
	}
	i = x - 48
	p = w + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	if v == p {
		goto L
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	R = (au - 48) & 255
	if 9 < uint32(R) {
		j = l
		goto a
	}
	i = i*10 + R
	p = p + 1
	goto K
s:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	goto e
I:
	if u != 45 {
		c = f
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ar-58)&255) < 246 {
		c = f
		goto c
	}
	goto J
M:
	if j != 0 {
		goto e
	}
	c = f
	goto c
a:
	goto M
L:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 45 {
		goto N
	}
	if i < 0 {
		j = l
		goto a
	}
O:
	j = 1
	goto a
N:
	if i-1 < 0 {
		j = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - i
	goto O
v:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az
	goto e
w:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	c = ay
	goto c
E:
	m.StepsLeft = b - 1
	aA = Fn4490(m, c)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aB
	goto F
k:
	D = 0
	goto H
f:
	m.StepsLeft = b - 1
	Fn3259(m, F)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto i
z:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aI) <= uint32(k) {
		F = k
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = aJ + k<<4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aK == 0 {
		F = k
		goto f
	}
	g = Y
	goto d
P:
	if E != 0 {
		g = E
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aO
	goto f
n:
	goto P
B:
	E = 0
	goto n
C:
	aN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aN == 0 {
		E = s
		goto n
	}
	goto D
x:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = ad + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+17)))
	if aQ == 0 {
		t = ae
		goto j
	}
	G = ae
	goto y
}
func Fn3775(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, F, G, H, I, p, J, h, K, L, i, N, O, q, d int32
	var r, P, Q, R, c, S, T, U, s, V, W, t, u, v, X, j int32
	var w, Y, f, Z, x, aa, ab, e, y, ac, ad, k, l, ae, z, af int32
	var ag, n, ah, A, ai, B, aj, ak, al, o, am, C, an, D, ao, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if F != 8 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	i = Fn4674(m, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if i != 0 {
		q = i
		d = i
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ah == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ai - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4651(m, aj)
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
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	D = an - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4651(m, ao)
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
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn666(m, g, l0+G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	r = 0
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	c = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, q, r, r, l0+P)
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
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+W != c {
		goto j
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ab != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if z&65280 == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	q = L
	d = 0
	goto d
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		f = c
		goto g
	}
	if t&255 == 10 {
		goto l
	}
	j = c
m:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	f = j
g:
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(x))) = ar
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if X == 0 {
		f = v
		goto g
	}
	j = v
	goto m
k:
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn4980(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3781(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, f, o, p, q, r, s, t, u, K, L, N, O, v, w, P int32
	var h, Q, R, i, S, T, x, d, y, U, V, W, c, X, Y, Z int32
	var z, aa, ab, A, B, C, ac, j, D, ad, g, ae, E, af, ag, e int32
	var F, ah, ai, k, l, aj, G, ak, al, n, am, H, an, I, ao, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + J
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch o - 8 {
	case 0:
		v = f
		goto d
	default:
		t = f
		u = o
	case 2:
		goto h
	}
i:
	if u == 0 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn666(m, t, l0+L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 1
a:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if am == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	I = an - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4651(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 28
d:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Q == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	i = Fn4674(m, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if i != 0 {
		x = i
		d = i
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 8
	r = p + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if s == q {
		v = r
		goto d
	}
	t = r
	u = s
	goto i
j:
	m.StepsLeft = b - 1
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto k
	}
b:
	m.StepsLeft = b
	return 0
f:
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(w)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	c = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, x, y, y, l0+U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	z = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ab != c {
		goto m
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if G&65280 == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	goto a
l:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	x = R
	d = 0
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 == 0 {
		g = c
		goto g
	}
	if A&255 == 10 {
		goto o
	}
	j = c
p:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
	g = j
g:
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(E))) = ar
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if ac == 0 {
		g = C
		goto g
	}
	j = C
	goto p
n:
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn4980(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, z, d, Q, R, S, f, T, o, g, U, e, A, B, V int32
	var p, W, X, Y, Z, aa, q, ab, r, ac, C, ad, ae, af, ag, h int32
	var D, ah, ai, E, F, aj, s, j, t, G, ak, H, u, I, k, l int32
	var al, J, am, an, K, v, L, w, x, N, ao, ap, y, aq, ar, as int32
	var i, at, au, n, av, aw, ax, ay, az, O, aA int32
	var aB int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + P
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = R + S
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == T {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	m.StepsLeft = b - 1
	y = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, N, 2, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if y == 0 {
		goto j
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if az != 15 {
		O = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA + 28
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= o {
		goto k
	}
	if 0 < o {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(D) {
		goto l
	}
	s = h
m:
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t+(G|ak)<<2)))
	if H == -1 {
		goto e
	}
	u = H + t
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == j {
		w = u
		goto f
	}
	k = u
	l = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(al != G) != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J != am {
		goto g
	}
	m.StepsLeft = b - 1
	an = Fn17657(m, l+16, j+16, J)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		w = k
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto e
	}
	v = K + t
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L != j {
		k = v
		l = L
		goto n
	}
	w = v
f:
	x = w
o:
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto a
k:
	g = o + d
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if U == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&7296 == 0 {
		goto a
	}
	if A&128 == 0 {
		goto p
	}
q:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab == 8 {
		goto r
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ae&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3241(m, e, 8400380)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
p:
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	if B == 0 {
		goto u
	}
	p = B
v:
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if p == W {
		goto w
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if X&8 == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	m.StepsLeft = b - 1
	aa = Fn4397(m, Z, p)
	a = m.M
	b = m.StepsLeft
	q = aa
h:
	if q != 0 {
		goto a
	}
	goto q
u:
	m.StepsLeft = b - 1
	V = Fn3204(m)
	a = m.M
	b = m.StepsLeft
	p = V
	goto v
w:
	q = 1
	goto h
x:
	q = 0
	goto h
r:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if C&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
	goto a
s:
	m.StepsLeft = b - 1
	Fn3239(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto t
	}
b:
	m.StepsLeft = b
	return 0
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D - 1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = ai
z:
	m.StepsLeft = b - 1
	F = Fn4538(m, E)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	s = F
	goto m
y:
	E = h
	goto z
e:
	x = 0
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	i = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, N, 2, f, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if c == i {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	if ay == 0 {
		O = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if au != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if av != 1 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(i))) = aB
	m.StepsLeft = b - 1
	Fn4980(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, n, F, o, p, q, r, s, G, H, h, t, I, J int32
	var K, L, N, i, O, P, u, d, Q, R, S, c, T, U, V, v int32
	var W, X, w, x, y, Y, j, z, Z, f, aa, A, ab, ac, e, B int32
	var ad, ae, k, l, af, C, ag, ah int32
	var ai, aj int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch E - 8 {
	case 0:
		o = g
		goto d
	default:
	case 2:
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J)+8)))
	if K == 0 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ah + 28
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(p)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, u, 3, 0, l0+Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+X != c {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	C = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if C&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	goto a
m:
	m.StepsLeft = b - 1
	i = Fn4674(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if i != 0 {
		u = i
		d = i
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 0
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3275(m, q, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	h = 13434128
	t = H
o:
	if t&255 != 6 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	u = I
	d = 0
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if F != 8 {
		goto h
	}
	o = n + 8
	goto d
n:
	h = r
	t = s
	goto o
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w&65280 == 0 {
		f = c
		goto f
	}
	if w&255 == 10 {
		goto p
	}
	j = c
q:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
	f = j
f:
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(A))) = ai
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if Y == 0 {
		f = y
		goto f
	}
	j = y
	goto q
l:
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn4980(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, u, v, T, U, k, V, W, X, d, Y, l, w, x, Z int32
	var n, y, z, aa, ab, ac, ad, c, ae, af, ag, ah, o, ai, aj, A int32
	var ak, al, am, B, C, f, an, D, E, p, q, F, G, ao, ap, H int32
	var g, I, h, J, aq, r, i, j, ar, K, as, at, L, N, O, s int32
	var au, t, av, aw, e, P, ax, ay, az, aA, Q, aB, aC int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(R+S)))
	if u == 0 {
		goto j
	}
	d = u
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + Y
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch w - 6 {
	case 0:
		n = l
		goto e
	case 1, 2, 3:
		goto c
	case 4:
		goto l
	default:
	}
	if w == 0 {
		goto m
	}
c:
	Q = 0
	m.StepsLeft = b - 1
	Fn4475(m, Q, 8624045, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	k = Fn3224(m, T, U, 512)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(W+X))) = k
	d = k
	goto k
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	if aA != 0 {
		goto b
	}
	goto c
f:
	if c == 0 {
		goto n
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto o
	}
	A = o
p:
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3287(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&16 != 0 {
		r = d
		i = 0
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if am != 8 {
		goto i
	}
	B = 776
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if d == f {
		goto q
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if an&1 != 0 {
		goto r
	}
	H = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(g == d)
	if g == d {
		h = I
		goto d
	}
	if g != 0 {
		H = g
		goto s
	}
	h = I
d:
	J = h
t:
	if J == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = aq
	i = B
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = j + ar + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as != 1 {
		goto u
	}
	O = K
v:
	s = O << 4
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(au-t) < uint32(s) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = t + s
	e = t
	P = i
x:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
y:
	m.StepsLeft = b - 1
	ac = Fn4434(m, d, y, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
	goto f
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if z == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if Z != 6 {
		goto c
	}
	n = x + 8
	goto e
n:
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3262(m, d, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+o)))
	A = aj
	goto p
i:
	m.StepsLeft = b - 1
	Fn3263(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
q:
	r = C
	i = B
	goto h
r:
	D = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if D == 0 {
		goto z
	}
	E = D + 1
	p = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = E - 1
	F = 0
	G = base.B2i32(q != F)
	if q == F {
		h = G
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+288))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+p)))
	if ap != d {
		E = q
		p = p + 4
		goto A
	}
	h = G
	goto d
z:
	J = 0
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(j) {
		goto B
	}
	N = j
C:
	O = at + K - N
	goto v
B:
	N = L
	goto C
w:
	m.StepsLeft = b - 1
	av = Fn3230(m, s)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = av
	P = i | 262144
	goto x
}
func Fn3966(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, S, T, l, u, v, U, n, w, x, V, W, X, Y, c int32
	var Z, aa, ab, ac, o, ad, ae, y, af, ag, ah, z, A, h, ai, B int32
	var C, p, q, D, E, aj, ak, F, i, G, j, H, al, am, r, an int32
	var I, J, ao, ap, g, f, k, aq, K, ar, as, L, N, O, s, at int32
	var t, au, av, e, P, aw, ax, ay, Q, az, aA int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn3221(m, 0, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + T
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch u - 6 {
	case 0:
		n = l
		goto f
	case 1, 2, 3:
		goto d
	case 4:
		goto i
	default:
	}
	if u == 0 {
		goto j
	}
d:
	Q = 0
	m.StepsLeft = b - 1
	Fn4475(m, Q, 8624045, Q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	if ay != 0 {
		goto b
	}
	goto d
g:
	if c == 0 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 2 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto l
	}
	y = o
m:
	if y != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3287(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&16 == 0 {
		goto n
	}
	r = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(an&15-I) {
		g = d
		f = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ao != 8 {
		g = J
		f = r
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)+16))
	g = ap
	f = r
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = k + aq + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar != 1 {
		goto o
	}
	O = K
p:
	s = O << 4
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(at-t) < uint32(s) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = t + s
	e = t
	P = f
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
s:
	m.StepsLeft = b - 1
	X = Fn4434(m, d, w, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
	goto g
f:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if x == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if U != 6 {
		goto d
	}
	n = v + 8
	goto f
k:
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3262(m, d, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+o)))
	y = ae
	goto m
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ah != 8 {
		goto t
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if d == h {
		goto u
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ai&1 != 0 {
		goto v
	}
	F = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(i == d)
	if i == d {
		j = G
		goto e
	}
	if i != 0 {
		F = i
		goto w
	}
	j = G
e:
	H = j
x:
	if H != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = al
		f = z
		goto c
	}
t:
	m.StepsLeft = b - 1
	Fn3263(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
u:
	g = A
	f = z
	goto c
v:
	B = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if B == 0 {
		goto y
	}
	C = B + 1
	p = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C - 1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		j = E
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+p)))
	if ak != d {
		C = q
		p = p + 4
		goto z
	}
	j = E
	goto e
y:
	H = 0
	goto x
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(k) {
		goto A
	}
	N = k
B:
	O = as + K - N
	goto p
A:
	N = L
	goto B
q:
	m.StepsLeft = b - 1
	au = Fn3230(m, s)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	P = f | 262144
	goto r
}
func Fn4122(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, w, x, y, z, A, n, d, g, B, C, e, D, E, F, G int32
	var f, o, h, i, H, p, I, J, K, q, L, r, N, O, s, j int32
	var k, P, l, Q, R, t, u, S, T, U, v int32
	var V, W int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if w&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4652(m, b+56)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4652(m, b+72)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&16 != 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
	f = d
	o = g
h:
	if o&255 == 10 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if K == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if l&65280 != 0 {
		goto j
	}
	t = l
k:
	if t&255 != 4 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u <= S {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	x = Fn4106(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = c
		return x
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	s = O
	goto d
f:
	if g == 10 {
		goto n
	}
	if g == 0 {
		goto o
	}
p:
	m.StepsLeft = c - 1
	e = Fn4960(m)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	s = e
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto p
g:
	m.StepsLeft = c - 1
	Fn3275(m, n, l0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	f = 13434128
	o = G
	goto h
i:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if p&65280 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	t = R
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	goto m
}
func Fn4162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, h, l, n, A, B, C, o, D, p, E, F, G, f, q, r int32
	var i, s, H, I, c, J, K, L, t, u, j, N, O, P, Q, R int32
	var S, T, U, V, W, X, d, e, Y, Z, v, aa, w, x, ab, ac int32
	var ad, g int32
	var k, ae, y float64
	z = m.G0
	h = z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = l & -2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A != 1 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch B {
	case 0:
		goto h
	case 1:
		goto g
	default:
	}
f:
	m.StepsLeft = b - 1
	E = Fn3273(m, h+12, n, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = E
	q = G
i:
	r = 1
	if q&r == 0 {
		goto j
	}
	if f == 0 {
		e = r
		goto b
	}
	c = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch J - 3 {
	case 0:
		goto c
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
	case 7:
		goto r
	default:
	}
s:
	d = 0
a:
	e = d ^ 1
b:
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	if Y != 0 {
		goto t
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v != 18 {
		goto u
	}
	if e != 0 {
		g = l1 + 56
		goto d
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if ab != 1 {
		g = x
		goto d
	}
	m.StepsLeft = b - 1
	ac = Fn3298(m, l0, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	g = ac
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(D+n+4)))
	if p != 0 {
		f = p
		q = l
		goto i
	}
	goto f
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 1
	if uint32(o) < uint32(C&15-o) {
		goto f
	}
	goto g
e:
	m.StepsLeft = b
	return 0
j:
	i = 0
	if f == i {
		e = i
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(s) < 2 {
		e = i
		goto b
	}
	if s != 10 {
		e = 1
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	e = base.B2i32(I != 1)
	goto b
w:
	d = 1
	goto a
c:
	goto w
r:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	c = X + 8
	goto k
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = base.B2i32(W != 0)
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if S == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn4692(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	d = T
	goto a
o:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	d = base.B2i32(P != 0)
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 1 < uint32(u) {
		goto c
	}
	j = 0
	if u == j {
		d = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if N == 48 {
		d = j
		goto a
	}
	goto c
m:
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(k, k) != 0 {
		goto x
	}
	y = k
y:
	if base.F64_ne(y, float64(0)) != 0 {
		goto c
	}
	goto s
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(K != 0)
	goto a
x:
	m.StepsLeft = b - 1
	Fn4668(m, 18)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	y = ae
	goto y
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Z
	goto d
z:
	if e == 0 {
		g = l1 + 56
		goto d
	}
	goto v
u:
	if v == 34 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto A
	}
	w = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = w
	g = l1 + 28
	goto d
A:
	w = 3
	goto B
}
func Fn4499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, i, c, h, d, y, S, T, U, V, W, X, Y, Z, e, z int32
	var g, aa, j, A, ab, B, k, ac, l, C, ad, D, n, ae, o, E int32
	var af, F, G, ag, p, H, I, ah, J, K, q, ai, r, aj, s, t int32
	var u, L, N, O, v, P, w, f, ak, Q, al, R int32
	x = 0
	i = x
	c = 5381
	h = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	y = l1 + h
	if 8 <= uint32(y) {
		goto j
	}
	g = l0 - h
	switch y - 1 {
	case 0:
		goto k
	case 1:
		o = g
		E = c
		goto a
	case 2:
		goto l
	case 3:
		l = g
		C = c
		goto b
	case 4:
		goto m
	case 5:
		j = g
		A = c
		goto c
	case 6:
		goto n
	default:
		p = c
	}
o:
	H = p | -2147483648
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	J = I + (p|ah)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != -1 {
		goto q
	}
	m.StepsLeft = b - 1
	f = Fn4988(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto r
	}
	if f == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	Q = f + 16
	if l1 != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+Q))) = uint8(al)
	R = f
v:
	m.StepsLeft = b
	return R
j:
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	z = 8
	i = i + z
	c = S + (T+(U+(V+(W+(X+(Y+(Z+c*e)*e)*e)*e)*e)*e)*e)*e
	h = h - z
	goto i
d:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	p = ag + F*33
	goto o
a:
	af = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	F = af + E*33
	G = o + 1
	goto d
e:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	E = ae + D*33
	goto a
b:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	D = ad + C*33
	n = l + 1
	goto e
f:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	C = ac + B*33
	goto b
c:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = ab + A*33
	k = j + 1
	goto f
n:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	j = l0 - h + 1
	A = aa + c*33
	goto c
k:
	F = c
	G = g
	goto d
l:
	D = c
	n = g
	goto e
m:
	B = c
	k = g
	goto f
q:
	q = K + I
	ai = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ai != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aj != l1 {
		goto g
	}
	s = 0
	if l1 == s {
		w = s
		goto h
	}
	t = r + 16
	u = l0
	L = l1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto x
	}
	w = N - O
h:
	if w == 0 {
		R = r
		goto v
	}
g:
	J = q + 12
	goto p
x:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto w
	}
	w = s
	goto h
r:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b
	return 0
t:
	base.MemoryCopy(m, Q, l0, l1)
	goto u
}
func Fn4555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, A, B, c, C, D, E, F, G, e, H, I, J, K, L int32
	var N, O, g, P, Q, l, R, S, T, U, V, W, n, o, p, f int32
	var X, q, Y, Z, aa, r, s, ab, t, u, v, w, h, i, x, y int32
	var z, ac, d, ad, ae, af int32
	_, _, _, _, _ = A, D, F, R, V
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j&4 != 0 {
		goto g
	}
	if j&8 != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(T) < uint32(U) {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4545(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n * 24
	f = o + p
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = (X | l1) << 2
	Y = *(*int32)(unsafe.Add(a, uint32(o+q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(Z+q))) = p
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aa <= l1 {
		goto i
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	d = f
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	m.StepsLeft = b
	return d
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = l1 << 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(v) {
		goto d
	}
	w = v << 4
	h = u - w
	i = t + w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	x = 16
	h = h - x
	i = i + x
	goto l
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(k) {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(C) <= uint32(int32(uint32(c)>>1)) {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn4516(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
m:
	m.StepsLeft = b - 1
	A = Fn4523(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	if uint32(c) <= uint32(k) {
		goto n
	}
o:
	m.StepsLeft = b - 1
	F = Fn4523(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto o
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto p
	}
	m.StepsLeft = b - 1
	R = Fn4522(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&128 != 0 {
		goto q
	}
	if e == 8 {
		goto r
	}
	m.StepsLeft = b - 1
	N = Fn4984(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
f:
	P = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = g - Q<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l-8))) = -1
	goto c
q:
	m.StepsLeft = b - 1
	I = Fn4934(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
	goto f
r:
	m.StepsLeft = b - 1
	K = Fn4969(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto f
i:
	r = l1 + 1
	if r < l1 {
		goto s
	}
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	goto j
s:
	s = 2147483647
	goto t
d:
	y = 1
	z = l1 + y
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac + y
	d = t + u
	goto k
}
func Fn4564(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, T, f, v, U, w, h, x, V, y, i, z, j, c, d, W int32
	var k, X, l, n, o, A, B, C, p, D, q, E, Y, F, Z, G int32
	var aa, ab, ac, ad, H, I, J, ae, e, r, af, ag, K, L, ah, ai int32
	var aj, s, g, ak, N, O, P, Q, al, am, R, an, ao, S, t int32
	var ap int64
	u = 0
	T = m.G0
	f = T - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == u {
		goto g
	}
	h = v
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = x + (V|h)<<2
	i = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = -1
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if j == z {
		t = z
		goto b
	}
	c = x + j
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l1 != d {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	F = Y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto c
	}
	if E&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aa+(ab|ac)<<2))) = G
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad - H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = I - H
	ae = base.I32_div_u_s(j, int32(24))
	if J != ae {
		goto d
	}
	e = J
	r = I*24 - 40
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if ag == 0 {
		e = e - 1
		r = r - 24
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(K) < uint32(e) {
		goto q
	}
	L = e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ah == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = *(*int32)(unsafe.Add(a, _consts[17]))
	s = ai * 12
	g = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == ak {
		goto t
	}
u:
	Q = 12
	s = s - Q
	g = g + Q
	goto s
g:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	w = Fn4491(m, l1+16, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	h = w
	goto h
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return t
v:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	t = S
	goto b
a:
	y = c + 12
	i = c
	goto i
j:
	if d == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W != h {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != X {
		goto a
	}
	l = 0
	if k == l {
		q = l
		goto f
	}
	n = d + 16
	o = l1 + 16
	A = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto x
	}
	q = B - C
f:
	if q != 0 {
		goto a
	}
	goto k
x:
	p = 1
	D = A - p
	if D != 0 {
		n = n + p
		o = o + p
		A = D
		goto w
	}
	q = l
	goto f
l:
	m.StepsLeft = b - 1
	Fn17682(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	goto n
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if al == 0 {
		goto v
	}
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	t = R
	goto b
q:
	L = K
	goto r
t:
	N = g + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(O) < uint32(e) {
		goto y
	}
	P = e
z:
	*(*int32)(unsafe.Add(a, uint32(N))) = P
	goto u
y:
	P = O
	goto z
}
func Fn4789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, y, h, g, n, z, o, i, A, B, d, C, D, E, j int32
	var p, k, F, G, e, H, I, q, r, J, K, L, N, O, P, l int32
	var Q, R, S, T, U, V, W, X, s, Y, Z, aa, ab, t, ac, ad int32
	var ae, af, c int32
	var ag, ah, u, ai, aj, v, ak, al, w float64
	f = 0
	if base.B2i32(l0 != 53)&base.B2i32(l0 != 8) == f {
		goto g
	}
	if base.B2i32(int32(1)<<(uint(l0)%32)&7934 == 0)|base.B2i32(12 < uint32(l0)) != 0 {
		c = f
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h != 7 {
		goto h
	}
	if l0 != 1 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z != 7 {
		goto c
	}
	c = f
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 7 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b
	return base.B2i32(y == 7)
e:
	if j == 6 {
		goto i
	}
j:
	q = l0 & 14
	if base.B2i32(q != 6)&base.B2i32(2 < uint32(n)) == 0 {
		goto k
	}
l:
	switch l0 - 4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if l0 != 12 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ac == 5 {
		goto p
	}
	m.StepsLeft = b - 1
	aj = Fn4676(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	v = aj
q:
	if base.F64_ne(v, float64(0)) != 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ae == 5 {
		goto r
	}
	m.StepsLeft = b - 1
	al = Fn4676(m, l2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	w = al
s:
	if base.F64_lt(w, float64(0)) != 0 {
		goto c
	}
d:
	c = 0
	goto a
f:
	o = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < A {
		c = o
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = 0
	m.StepsLeft = b - 1
	C = Fn4658(m, i+16, B, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		c = o
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	j = E
	goto e
t:
	if h != 6 {
		j = g
		goto e
	}
	goto f
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g == 7 {
		goto c
	}
	n = l0 - 9
	if 2 < uint32(n) {
		goto t
	}
	if h != 6 {
		j = g
		goto e
	}
	if g != 6 {
		goto f
	}
	c = f
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	p = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < F {
		c = p
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = 0
	m.StepsLeft = b - 1
	H = Fn4658(m, k+16, G, e, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		c = p
		goto a
	}
	goto j
k:
	r = 1
	m.StepsLeft = b - 1
	J = Fn4788(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = r
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn4788(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = r
		goto a
	}
	goto l
n:
	l = 1
	m.StepsLeft = b - 1
	Q = Fn4788(m, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		c = l
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn4788(m, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		c = l
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn4665(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	s = W
v:
	if s != 0 {
		goto d
	}
	c = l
	goto a
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 5 {
		goto w
	}
	m.StepsLeft = b - 1
	ah = Fn4676(m, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = ah
x:
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	goto d
w:
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = ag
	goto x
u:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = V
	goto v
o:
	if q != 6 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Y == 4 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn4665(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	t = aa
z:
	if t < 0 {
		goto c
	}
	goto d
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = Z
	goto z
p:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = ai
	goto q
r:
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = ak
	goto s
}
func Fn4801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, V, W, X, s, Y, aT, aU, aV, g, t, Z, aW, aa, aX, aY int32
	var aZ, j, ab, ac, a0, ad, a1, ae, h, u, af, f, a2, ag, ah, ai int32
	var v, w, x, y, a3, a4, aj, ak, z, a5, A, B, a6, al, a7, a8 int32
	var C, am, an, ao, ap, a9, ba, D, E, bb, aq, F, ar, k, l, bc int32
	var as, bd, be, at, G, au, H, I, av, bf, bg, aw, bh, ax, ay, bi int32
	var bj, J, K, bk, az, L, aA, n, o, bl, aB, bm, bn, aC, N, aD int32
	var O, P, aE, bo, d, e, bp, Q, R, bq, aF, i, S, br, bs, aG int32
	var bt, aH, T, bu, aI, aJ, aK, aL, p, bv, aM, q, bw, bx, aN, aO int32
	var aP, aQ, aR, by, c, U, bz, aS int32
	_, _ = a9, bi
	r = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+260))
	s = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if V == s {
		goto r
	}
	g = V
	t = W
s:
	Z = *(*int32)(unsafe.Add(a, uint32(t)+264))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aW == g {
		goto t
	}
	j = g
	ab = t
u:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if a0 != j {
		goto v
	}
	ad = 16
	m.StepsLeft = b - 1
	a1 = Fn4701(m, l1+ad, j, ac+ad, j)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto w
	}
	ae = 3
x:
	h = ae
b:
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	if u != 0 {
		goto y
	}
	if h != 0 {
		c = r
		goto a
	}
d:
	av = 0
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if bf&64 != 0 {
		c = av
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	aw = Fn4507(m, bg, l1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	if aw == 0 {
		c = av
		goto a
	}
	ax = aw + 132
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto z
	}
	J = ay
A:
	K = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = *(*int32)(unsafe.Add(a, uint32(K+(bk|J)<<2)))
	if az == -1 {
		goto e
	}
	L = az + K
	aA = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aA == l2 {
		O = L
		goto f
	}
	n = L
	o = aA
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(bl != J) != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aB != bm {
		goto g
	}
	m.StepsLeft = b - 1
	bn = Fn17657(m, o+16, l2+16, aB)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		O = n
		goto f
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aC == -1 {
		goto e
	}
	N = aC + K
	aD = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aD != l2 {
		n = N
		o = aD
		goto B
	}
	O = N
f:
	P = O
C:
	if P == 0 {
		goto h
	}
	aE = P
D:
	bo = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = bo
E:
	e = 0
	if d == e {
		c = e
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[19]))
	if bp&256 != 0 {
		c = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q&2048 != 0 {
		c = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if bq&2 != 0 {
		c = e
		goto a
	}
	if Q&1 != 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
	if Q&4 == 0 {
		goto F
	}
	if R != aF {
		c = e
		goto a
	}
i:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(aH) <= 6 {
		goto G
	}
	if aH != 7 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = m.G0
	aM = 16
	q = bv - aM
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 50
	m.StepsLeft = b - 1
	bw = Fn4872(m, p, q+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + aM
	if bw == 0 {
		c = e
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	aO = 1
	if aN&65280 == 0 {
		c = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aP&15 != 8 {
		goto H
	}
	aQ = 0
I:
	if aQ != 0 {
		aR = aO
		goto j
	}
	U = p
J:
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz + aS
	m.StepsLeft = b
	return aS
r:
	Y = 16
	m.StepsLeft = b - 1
	aT = Fn4701(m, l1+Y, s, X+Y, s)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[0]))
		aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = aV
		t = aU
		goto s
	}
	h = 1
	goto b
t:
	aa = 16
	m.StepsLeft = b - 1
	aX = Fn4701(m, l1+aa, g, Z+aa, g)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[0]))
		aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		j = aZ
		ab = aY
		goto u
	}
	h = 2
	goto b
v:
	h = 0
	goto b
w:
	ae = 0
	goto x
a:
	m.StepsLeft = b
	return c
h:
	d = 0
	goto E
y:
	switch h {
	case 0:
		goto K
	case 1:
		goto L
	default:
		c = r
		goto a
	}
k:
	ao = an + 132
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto M
	}
	D = ap
N:
	E = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(E+(bb|D)<<2)))
	if aq == -1 {
		goto l
	}
	F = aq + E
	ar = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ar == l2 {
		H = F
		goto m
	}
	k = F
	l = ar
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bc != D) != 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if as != bd {
		goto n
	}
	m.StepsLeft = b - 1
	be = Fn17657(m, l+16, l2+16, as)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		H = k
		goto m
	}
n:
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if at == -1 {
		goto l
	}
	G = at + E
	au = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if au != l2 {
		k = G
		l = au
		goto O
	}
	H = G
m:
	I = H
P:
	if I != 0 {
		aE = I
		goto D
	}
	goto h
L:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	if B == A {
		C = A
		goto o
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if a6&64 != 0 {
		C = A
		goto o
	}
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	if al == 0 {
		goto Q
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	C = base.B2i32(a8&2 == 0)
o:
	am = C
R:
	if am == 0 {
		c = r
		goto a
	}
	an = u
	goto k
K:
	af = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int32)(unsafe.Add(a, uint32(af)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != a2 {
		goto d
	}
	ag = 16
	ah = l1 + ag
	ai = af + ag
	if ah == ai {
		goto S
	}
	v = ah
	w = ai
	x = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto U
	}
	y = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[1]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[1]))))
	if aj == ak {
		v = v + y
		w = w + y
		x = x - y
		goto T
	}
	z = aj - ak
p:
	if z != 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[18]))
	an = a5
	goto k
S:
	z = 0
	goto p
U:
	z = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto p
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	am = base.B2i32(a7 != 0)
	goto R
M:
	m.StepsLeft = b - 1
	a9 = Fn4490(m, l2)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = ba
	goto N
l:
	I = 0
	goto P
c:
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b - 1
	bi = Fn4490(m, l2)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = bj
	goto A
e:
	P = 0
	goto C
F:
	i = R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == aF {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if S == 0 {
		c = e
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if br&2 != 0 {
		i = S
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	aG = Fn4507(m, bs, S)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	if aG != 0 {
		i = aG
		goto q
	}
	c = e
	goto a
j:
	m.StepsLeft = b - 1
	Fn4656(m, l0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	c = aR
	goto a
G:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	aJ = 1
	if aI&65280 == 0 {
		c = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aK&15 != 8 {
		goto V
	}
	aL = 0
W:
	if aL != 0 {
		aR = aJ
		goto j
	}
	U = T
	goto J
V:
	aL = aK & 128
	goto W
H:
	aQ = aP & 128
	goto I
}
func Fn4952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, d, i, q, j, r, s, K, k, t, u, e, l, L, v int32
	var N, w, x, O, P, Q, R, S, T, f, y, n, z, U, o, V int32
	var A, g, W, B, C, D, h, E, X, F, Y, G, Z, H, I, J int32
	var aa, ab int32
	p = 8
	if uint32(l2) <= uint32(p) {
		goto e
	}
	c = l2
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l2) <= 3072 {
		goto g
	}
	if uint32(l2) <= 2093056 {
		goto h
	}
	m.StepsLeft = b - 1
	S = Fn4948(m, l0, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
d:
	y = 0
	if f == y {
		J = y
		goto i
	}
	n = f
j:
	if l3 != 0 {
		goto k
	}
l:
	z = l1 & 2097151
	if z == 0 {
		goto m
	}
	o = l1 & -2097152
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if V != l0 {
		goto b
	}
	A = int32(uint32(z) >> 12)
	g = *(*int32)(unsafe.Add(a, uint32(o|A<<2)+432))
	if g < 0 {
		goto n
	}
	if l1&4095|base.B2i32(uint32(g) <= 1073741823) != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = g & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y - G<<12
	m.StepsLeft = b - 1
	Fn4950(m, l0, o, A, G)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(H) < uint32(d) {
		goto o
	}
	I = H
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	J = n
i:
	m.StepsLeft = b
	return J
e:
	c = p
	goto f
b:
	m.StepsLeft = b - 1
	Fn4933(m, 8722785)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn4933(m, 8904535)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = c - 1
	if uint32(l2) <= 64 {
		goto r
	}
	q = base.I32_clz(i)
	j = int32(uint32(i)>>(uint(29-q)%32)) - q<<2 + 104
s:
	r = j << 2
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = s + K
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	if uint32(k) < uint32(d) {
		goto t
	}
	t = k
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = l0 + r + 20
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	O = Fn4946(m, l0, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
	goto d
r:
	j = int32(uint32(i) >> 3)
	goto s
t:
	t = d
	goto u
v:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	n = e
	goto j
w:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = e + s - 4
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = L ^ (N ^ v)
	x = 16711935
	if l != base.I32_rotr(w&x, int32(8))|base.I32_rotr(w, int32(24))&x {
		goto b
	}
	goto x
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Q = Fn4947(m, l0, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
	goto d
k:
	base.MemoryCopy(m, n, l1, l3)
	goto l
m:
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4949(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = g << 2 & 124
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W - C
	D = l0 + B
	h = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if l1 == h {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	E = l1 + C - 4
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = 16711935
	*(*int32)(unsafe.Add(a, uint32(E))) = X ^ (E ^ (base.I32_rotr(h, int32(24))&F | base.I32_rotr(h&F, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(D+20))) = l1
	goto c
o:
	I = d
	goto p
}
func Fn5249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ad, d, ae, b, e, af, ag, p, w, ah, ai, x, i, j, q int32
	var C, D, y, aj, ak, al, r, E, F, G, k, am, H, z, A, an int32
	var ao, ap, s, t, aq, ar, as, at, au, av, I, J, aw, B, K, L int32
	var h, l, u, ax, ay, N, O, az, aA, v, P, f, Q, R, S, aB int32
	var aC, T, U, V, W, X, aD, Y, aE, aF, aG, Z, aa, n, aH, aI int32
	var ab, ac, aJ, aK, o int32
	g = 0
	ad = m.G0
	d = ad - 16
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == g {
		p = g
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if af&3 != 0 {
		p = g
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = ag
e:
	if p|l2 == 0 {
		o = g
		goto a
	}
	w = 0
	if e == w {
		x = w
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if ah&3 != 0 {
		x = w
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ai
f:
	i = ae
	j = p
	q = x
	C = g
	D = g
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = 0
	if b == y {
		r = y
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aj&3 != 0 {
		r = y
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = ak - al
g:
	E = base.B2i32(uint32(j) < 1073741824)
	if uint32(j) < 1073741824 {
		goto p
	}
	F = 1073741823
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	G = 1073741823
	if uint32(G) <= uint32(r) {
		goto r
	}
	k = r
s:
	am = base.B2i32(uint32(k) < uint32(i))
	if uint32(k) < uint32(i) {
		goto t
	}
	H = i
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
	if b == A {
		s = A
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if an&3 != 0 {
		s = A
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = ao + ap
h:
	t = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if aq&2 != 0 {
		goto v
	}
	if t == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(z)+12))
	I = base.B2i32(l2 != 0) & E
	m.StepsLeft = c - 1
	J = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, av, s, d+12, q, d+8, I)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = 0
	if I&base.B2i32(J == K) == K {
		h = J
		l = B
		goto k
	}
	if B != au {
		goto w
	}
	L = 0
x:
	h = L
	l = B
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ax&7 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ay-N) < uint32(u) {
		goto b
	}
	O = u + N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(aA+O))) = uint8(az)
b:
	v = h >> 31 & h
	switch v + 4 {
	case 0:
		T = v
		goto l
	case 1, 4:
		goto y
	case 2:
		goto z
	default:
		U = v
		V = 1
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = V
	o = U
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return o
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 81
	o = v
	goto a
i:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if b == n {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aH&7 != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aI-ab) < uint32(n) {
		goto c
	}
	ac = n + ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(aK+ac))) = uint8(aJ)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	o = -1
	goto a
B:
	X = 0
	if base.B2i32(e == X)|base.B2i32(f == X) != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aD&3 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(Y) < uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y - f
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + f
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF - f
d:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = f + aG
	if uint32(Z) < uint32(f) {
		goto C
	}
	aa = Z
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	o = 0
	goto a
p:
	F = j
	goto q
r:
	k = G
	goto s
t:
	H = k
	goto u
v:
	if t == 0 {
		goto i
	}
	m.StepsLeft = c - 1
	ar = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, d+12, q, d+8)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(d)+8))
		h = ar
		l = at
		goto k
	}
j:
	m.StepsLeft = c
	return 0
w:
	L = -2
	goto x
m:
	goto B
n:
	if W == 0 {
		i = i - u
		j = j - l
		q = l + q
		C = f
		D = P
		goto o
	}
	goto m
l:
	U = T
	V = 2
	goto A
y:
	P = u + D
	f = l + C
	if base.B2i32(am == 0)&base.B2i32(uint32(j) <= 1073741823) != 0 {
		goto m
	}
	Q = 0
	R = base.B2i32(h == -3)&base.B2i32(uint32(i) <= uint32(k)) | E&base.B2i32(Q <= h)
	if R != 0 {
		goto E
	}
	S = Q
F:
	if R|base.B2i32(h != -3) != 0 {
		W = S
		goto n
	}
	m.StepsLeft = c - 1
	aB = Fn5134(m, b, 4096)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto j
	}
	if 0 <= aB {
		W = 0
		goto n
	}
	T = -4
	goto l
E:
	S = 3
	goto F
C:
	aa = -1
	goto D
}
func Fn5310(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, h, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, e, I, J, c, i, j, K, L, N, O, P, Q, R, k, S int32
	var T, U, V, W, X, Y, d, f, l, Z, aa, ab, ac, ad, n, o int32
	var ae, af, ag, ah, ai, p, aj, ak, al, g, am, an, ao, q, r, ap int32
	var aq, ar, as, at int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s, u, w, z, B, E, G, I, K, N, Q, U, X, ab, af, aj
	_, _, _ = am, aq, as
	m.StepsLeft = a - 1
	s = Fn5266(m, l0, 10, 8941830)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if h != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn5297(m, l0, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn5266(m, l0, 1, 8945671)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	switch D - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2, 3:
		goto l
	default:
	}
b:
	m.StepsLeft = a - 1
	as = Fn5266(m, l0, 2, 8976932)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	u = Fn5297(m, l0, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn5266(m, l0, 1, 8848558)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
l:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	I = Fn5266(m, l0, 1, 8918561)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	switch i - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2, 3:
		goto p
	default:
	}
d:
	d = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == e {
		g = d
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if 1 < uint32(l-3) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(b, uint32(f)))
	if Z == l {
		goto r
	}
s:
	m.StepsLeft = a - 1
	ab = Fn5266(m, l0, 1, 8918408)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(b, uint32(d)+4))
	n = 2
	o = ad - n
	if uint32(o) <= uint32(n) {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if d != ah {
		d = f
		goto q
	}
	ai = *(*int32)(unsafe.Add(b, uint32(f)))
	switch ai - 3 {
	case 0:
		p = 8945272
		goto g
	case 1:
		goto v
	default:
	}
w:
	al = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = al
e:
	if g != e {
		c = g
		goto m
	}
	m.StepsLeft = a - 1
	am = Fn5266(m, l0, 1, 8918408)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(b, uint32(e)+4))
	q = 2
	r = ao - q
	if uint32(q) < uint32(r) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(r<<2)+uint32(_consts[23])))
	m.StepsLeft = a - 1
	aq = Fn5266(m, l0, 1, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	G = Fn5266(m, l0, 3, 8775546)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	E = Fn5266(m, l0, 5, 8775021)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	X = Fn5266(m, l0, 7, 8827035)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
p:
	if c == e {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if k == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(k)))
	if S == i {
		goto x
	}
y:
	m.StepsLeft = a - 1
	U = Fn5266(m, l0, 1, 8918561)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = W
	goto e
o:
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if j != 0 {
		goto z
	}
A:
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Q = Fn5297(m, l0, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
z:
	m.StepsLeft = a - 1
	K = Fn5297(m, l0, j)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn5266(m, l0, 1, 8848558)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto A
x:
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if T == 1 {
		goto c
	}
	goto y
r:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if aa == 1 {
		goto f
	}
	goto s
t:
	ae = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[23])))
	m.StepsLeft = a - 1
	af = Fn5266(m, l0, 1, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
g:
	m.StepsLeft = a - 1
	aj = Fn5266(m, l0, 3, p)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
v:
	p = 8938727
	goto g
}
func Fn5564(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, l, F, p, q, r, G, s, t, e, i, H, I, u int32
	var J, o, v, w, x, y, f, K, L, z, j, g, N, O, A, P int32
	var c, Q, n, R, S, T, k, U int32
	var B, C float64
	var h int64
	D = m.G0
	d = D - 48
	m.G0 = d
	if l0 == 0 {
		goto c
	}
	if l1 != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto g
	}
	p = 1
	q = l - p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != p {
		goto h
	}
	s = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = r + q<<2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	if e == i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	switch I - 1 {
	case 0, 8:
		goto k
	case 1:
		k = e
		goto d
	case 2:
		goto l
	case 3:
		goto m
	default:
		f = i
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, K, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(z)+200))
	if j == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	N = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = O - 1
	k = g
d:
	m.StepsLeft = b - 1
	Fn5531(m, l0, k)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8463814
	m.StepsLeft = b - 1
	Fn5527(m, l0, 12, 8958794, d+32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8522838
	m.StepsLeft = b - 1
	Fn5527(m, l0, 23, 8958794, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(r+l<<2-8)))
	s = G
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8710092
	m.StepsLeft = b - 1
	Fn5527(m, l0, 10, 8958794, d+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
l:
	B = *(*float64)(unsafe.Add(a, uint32(e)+16))
	C = float64(0)
	f = base.F64_gt(B, C) | base.F64_lt(B, C)
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == 0 {
		f = i
		goto b
	}
	if o == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	v = Fn17670(m, o)
	a = m.M
	b = m.StepsLeft
	w = 0
	if w < v {
		goto o
	}
	x = w
p:
	y = x
q:
	f = base.B2i32(y != 0)
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u == 0 {
		f = i
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	f = base.B2i32(J != 0)
	goto b
n:
	y = 0
	goto q
o:
	x = v
	goto p
e:
	A = 0
	P = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	c = m.T0[P].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		k = A
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+132))
	S = *(*int32)(unsafe.Add(a, uint32(n)+128))
	m.StepsLeft = b - 1
	Fn5490(m, R, 0, S, 12, n+136)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = A
	goto d
r:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	k = c
	goto d
}
func Fn5589(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, l, G, H, g, n, o, p, I, q, r, c, s, J int32
	var i, K, L, t, u, N, O, h, v, w, x, P, y, z, e, A int32
	var Q, j, R, S, T, U, V, W, X, B, Y, f, C, Z, aa, ab int32
	var ac, k, ad, ae, D, af int32
	E = m.G0
	d = E - 32
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if l1 <= 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5586(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		goto i
	}
	n = 1
	o = g - n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != n {
		goto j
	}
	q = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	r = p + o<<2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if c == s {
		i = 0
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J == 4 {
		goto l
	}
	i = c
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, K, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8463814
	m.StepsLeft = b - 1
	Fn5527(m, l0, 12, 8958794, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	t = l1 + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if N == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5586(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto n
	}
	v = 1
	w = h - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != v {
		goto o
	}
	y = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	z = x + w<<2
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if e == A {
		j = 0
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q == 4 {
		goto q
	}
	j = e
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, R, j)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, T, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8662416
	m.StepsLeft = b - 1
	Fn5527(m, l0, 11, 8958794, d+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	i = 0
	goto d
j:
	I = *(*int32)(unsafe.Add(a, uint32(p+g<<2-8)))
	q = I
	goto k
r:
	m.StepsLeft = b - 1
	Fn5531(m, l0, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	B = Fn5042(m, W, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		k = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	C = 0
	if f == C {
		k = C
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+132))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+128))
	m.StepsLeft = b - 1
	Fn5490(m, Z, 0, aa, 12, f+136)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = ac
g:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	m.StepsLeft = b - 1
	Fn5532(m, k, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = t - 1
	if 2 < uint32(D) {
		t = D
		goto m
	}
	goto r
n:
	j = 0
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(x+h<<2-8)))
	y = P
	goto p
}
func Fn5590(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, k, d, W, t, X, w, Y, x, Z, aa, y, ab, ac, l, z int32
	var A, B, C, D, u, ad, E, F, n, G, f, o, H, ae, af, ag int32
	var e, I, J, K, ah, L, N, g, O, ai, p, q, aj, ak, al, am int32
	var an, r, h, P, v, Q, R, S, ao, c, T, i, U, ap, V, j int32
	var aq, ar, as, at, au, av, aw int32
	s = 0
	k = m.G0
	d = k + -64
	m.G0 = d
	if l0 == s {
		goto b
	}
	if l1 != 2 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t <= 1 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if Y == 4 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5586(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab == 4 {
		goto n
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8662416
	m.StepsLeft = b - 1
	Fn5527(m, l0, 11, 8958794, k+-48)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8463814
	m.StepsLeft = b - 1
	Fn5527(m, l0, 12, 8958794, k+-16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8522838
	m.StepsLeft = b - 1
	Fn5527(m, l0, 23, 8958794, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
o:
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	h = *(*int32)(unsafe.Add(a, uint32(f)+24))
	P = 0
	if base.B2i32(r == P)|base.B2i32(h == P) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	v = Fn17670(m, h)
	a = m.M
	b = m.StepsLeft
	if v <= 0 {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q == 0 {
		goto e
	}
	R = 0
	if R < v {
		goto q
	}
	S = R
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c = r
	T = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T&255 != ao {
		goto g
	}
	if c == h {
		goto t
	}
	i = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	if U != ap {
		goto g
	}
	if i == S-1 {
		goto v
	}
	if U != 0 {
		i = i + 1
		goto u
	}
	j = c
c:
	m.StepsLeft = b - 1
	aq = Fn5591(m, l0, base.B2i32(j != 0))
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5531(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, at, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, av, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, aj, p)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, al, q)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8662416
	m.StepsLeft = b - 1
	Fn5527(m, l0, 11, 8958794, k+-32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	G = F + n<<2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == o {
		e = n
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae == 4 {
		e = n
		goto i
	}
	m.StepsLeft = b - 1
	Fn5586(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = ag
i:
	if e <= 0 {
		p = o
		q = f
		goto d
	}
	I = 1
	J = e - I
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != I {
		goto w
	}
	L = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	N = K + J<<2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if g == O {
		p = o
		q = f
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai == 4 {
		goto o
	}
	p = g
	q = f
	goto d
j:
	ad = *(*int32)(unsafe.Add(a, uint32(u+C<<2-8)))
	E = ad
	F = u
	n = D
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto y
	}
	z = 1
	A = l - z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == z {
		E = s
		F = B
		n = 0
		goto h
	}
	C = l
	D = A
	u = B
	goto j
m:
	x = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = t
	D = x
	u = Z
	goto j
y:
	p = 0
	q = s
	goto d
w:
	ah = *(*int32)(unsafe.Add(a, uint32(K+e<<2-8)))
	L = ah
	goto x
e:
	j = 0
	goto c
p:
	j = r
	goto c
q:
	S = v
	goto r
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if V != 0 {
		c = c + 1
		T = V
		goto s
	}
	goto e
t:
	j = c
	goto c
v:
	j = c
	goto c
}
func Fn5592(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, c, Y, o, Z, y, aa, z, ab, ac, A, ad, ae, h, B int32
	var C, D, E, F, p, af, G, H, i, I, d, j, J, ag, ah, ai int32
	var e, K, L, N, aj, O, P, f, Q, ak, k, l, al, am, an, ao int32
	var ap, R, S, T, U, q, r, s, t, u, v, aq, V, W, w, X int32
	var x, ar, as, at, au, av, aw, ax int32
	n = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	if l0 == n {
		goto b
	}
	if l1 != 2 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 1 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if aa == 4 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5586(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if ad == 4 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8662416
	m.StepsLeft = b - 1
	Fn5527(m, l0, 11, 8958794, g+-48)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8463814
	m.StepsLeft = b - 1
	Fn5527(m, l0, 12, 8958794, g+-16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8522838
	m.StepsLeft = b - 1
	Fn5527(m, l0, 23, 8958794, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if R == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	S = Fn17670(m, R)
	a = m.M
	b = m.StepsLeft
	T = 0
	if T < S {
		goto p
	}
	U = T
q:
	q = U
r:
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if base.B2i32(r == s)|base.B2i32(q <= 0) != 0 {
		goto e
	}
	if r == 0 {
		goto s
	}
	if s == 0 {
		goto t
	}
	t = r
	u = s
	v = q - 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = aq - V
	if W != 0 {
		X = W
		goto v
	}
	if v == 0 {
		goto e
	}
	w = 1
	if V != 0 {
		t = t + w
		u = u + w
		v = v - w
		goto u
	}
e:
	X = 0
v:
	x = X
f:
	m.StepsLeft = b - 1
	ar = Fn5591(m, l0, base.B2i32(x == 0))
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5531(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, au, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, aw, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, al, k)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, an, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8662416
	m.StepsLeft = b - 1
	Fn5527(m, l0, 11, 8958794, g+-32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	I = H + i<<2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == j {
		e = i
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag == 4 {
		e = i
		goto h
	}
	m.StepsLeft = b - 1
	Fn5586(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = ai
h:
	if e <= 0 {
		k = j
		l = d
		goto c
	}
	K = 1
	L = e - K
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != K {
		goto w
	}
	O = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	P = N + L<<2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if f == Q {
		k = j
		l = d
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == 4 {
		goto n
	}
	k = f
	l = d
	goto c
i:
	af = *(*int32)(unsafe.Add(a, uint32(p+E<<2-8)))
	G = af
	H = p
	i = F
	goto g
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto y
	}
	B = 1
	C = h - B
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == B {
		G = n
		H = D
		i = 0
		goto g
	}
	E = h
	F = C
	p = D
	goto i
l:
	z = o - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = o
	F = z
	p = ab
	goto i
y:
	k = 0
	l = n
	goto c
w:
	aj = *(*int32)(unsafe.Add(a, uint32(N+e<<2-8)))
	O = aj
	goto x
o:
	q = 0
	goto r
p:
	U = S
	goto q
s:
	x = -1
	goto f
t:
	x = 1
	goto f
}
func Fn5654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, x, c, s, y, e, t, z, A, l, B, d, n, f, C, g int32
	var D, E, o, F, G, H, u, I, q, J, i, K, L, N, O, P int32
	var Q, R, S, h, T, U, p, V, j, W, X, Y, Z, aa, ab, v int32
	var w, ac, ad, r int32
	k = 0
	x = m.G0
	c = x - 80
	m.G0 = c
	if l3 == k {
		d = k
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn5476(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if s != 0 {
		d = s
		n = k
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l2
	t = 1
	m.StepsLeft = a - 1
	z = Fn5500(m, e, e, e, e, l0, 20, 1650, 2, e, l2, l3, e, e, 8981814, c - -64)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= z {
		d = e
		n = t
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn5490(m, l, l, l, 20, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = e
	n = t
b:
	m.StepsLeft = a - 1
	f = Fn5476(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	if n == 0 {
		goto i
	}
d:
	if d != 0 {
		goto j
	}
k:
	u = 0
	if f != 0 {
		v = f
		w = u
		goto e
	}
	r = u
f:
	m.G0 = c + 80
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return 0
e:
	ac = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = w
	goto f
i:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	q = Fn5463(m, I, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5176(m, f, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	h = 0
	m.StepsLeft = a - 1
	T = Fn5500(m, h, h, h, h, l0, 20, 1651, 2, h, l2, l4, f, h, 8958322, c+16)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		j = h
		goto c
	}
	p = 0
	m.StepsLeft = a - 1
	Fn5490(m, p, p, p, 20, p)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = h
c:
	if d != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[Y].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		goto o
	}
g:
	if i == 0 {
		r = j
		goto f
	}
	v = i
	w = j
	goto e
h:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	D = Fn5500(m, g, g, g, g, l0, 20, 1650, 2, g, l2, l4, g, g, 8981814, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 <= D {
		goto d
	}
	o = 0
	m.StepsLeft = a - 1
	Fn5490(m, o, o, o, 20, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
j:
	G = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
l:
	L = *(*int32)(unsafe.Add(b, _consts[26]))
	if 2 <= L {
		goto p
	}
q:
	m.StepsLeft = a - 1
	R = Fn5641(m, l1, d, f, i, l5, l6)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = R
	goto c
p:
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l2
	m.StepsLeft = a - 1
	Fn5639(m, 8982221, c+32)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l2
	m.StepsLeft = a - 1
	Fn5639(m, 8982269, c+48)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn5641(m, l1, d, f, i, l5, l6)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
	goto c
m:
	W = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	aa = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5731(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, T, U, V, W, X, d, s, h, i, t, u, Y, j, v, Z int32
	var aa, ab, ac, w, ad, k, l, x, n, ae, af, ag, ah, ai, y, z int32
	var A, o, B, C, aj, p, ak, al, am, an, ao, ap, q, D, aq, E int32
	var ar, as, F, at, au, c, e, G, H, I, J, av, K, L, aw, f int32
	var N, O, P, Q, R, ax, S, ay, r, az, aA, aB, aC int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if y != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if F != 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if c != 0 {
		goto m
	}
n:
	aB = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
e:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < s {
		goto o
	}
	n = d
p:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
o:
	h = 0
	i = d
	t = s
	u = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = *(*int32)(unsafe.Add(a, uint32(Y+h)))
	if j != 0 {
		goto r
	}
	k = i
	l = t
s:
	x = u + 1
	if x < l {
		h = h + 4
		i = k
		t = l
		u = x
		goto q
	}
	n = k
	goto p
r:
	v = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if v != 0 {
		goto t
	}
u:
	ab = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	k = w
	l = ad
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto u
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 0 < z {
		goto v
	}
	E = y
w:
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto j
v:
	A = 0
	o = A
	B = z
	C = A
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	p = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	if p != 0 {
		goto y
	}
	q = B
z:
	D = C + 1
	if D < q {
		o = o + 4
		B = q
		C = D
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	E = aq
	goto w
y:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = ap
	goto z
k:
	at = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto l
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e <= 0 {
		r = c
		goto b
	}
	G = 1
	H = e - G
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H
	I = c + H<<2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if e != G {
		goto A
	}
	K = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = K
	if J == 0 {
		r = c
		goto b
	}
	L = J
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5055(m, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f <= 0 {
		goto D
	}
	N = 1
	O = f - N
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Q = P + O<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	if f != N {
		goto E
	}
	S = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = S
	if R != 0 {
		L = R
		goto C
	}
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = ay
b:
	az = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto n
A:
	av = *(*int32)(unsafe.Add(a, uint32(c+e<<2-8)))
	K = av
	goto B
E:
	ax = *(*int32)(unsafe.Add(a, uint32(P+f<<2-8)))
	S = ax
	goto F
}
func Fn5839(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, A, d, B, C, o, D, c, E, F, G, H, I, J, p, g int32
	var K, q, L, j, N, r, h, O, P, Q, R, S, T, k, s, t int32
	var U, V, u, W, v, X, f, Y, w, Z, aa, e, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, l, x, an, ao, y, ap, aq, i int32
	var z int32
	n = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	m.StepsLeft = b - 1
	B = Fn5984(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	if base.B2i32(l0 == n)|base.B2i32(B < o) == o {
		goto f
	}
	z = n
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return z
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	c = m.T0[D].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	p = 0
	base.MemoryFill(m, c, p, int32(84))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	if g == p {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto j
	}
	r = q
k:
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	h = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	S = Fn5841(m, l0, h, O, P, Q, R, h, h, h, d+8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	switch S + 1 {
	case 0:
		goto b
	case 1:
		goto l
	default:
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if al == 0 {
		i = c
		goto d
	}
m:
	m.StepsLeft = b - 1
	Fn5815(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x == l {
		i = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn5822(m, x)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	i = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	z = i
	goto g
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn5826(m, l0, 8650322, 8731855)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = 0
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5490(m, G, H, I, 16, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = b - 1
	Fn5815(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	j = Fn5840(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 1
	r = j
	goto k
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ac = Fn5842(m, l0, c, k)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ae != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	af = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.StepsLeft = b - 1
	aj = Fn5843(m, l0, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s != 0 {
		goto q
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 1757, e, e, 8698569, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
q:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	m.StepsLeft = b - 1
	Fn5838(m, d+12, l0, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	u = Fn5042(m, V, 8919650)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	m.StepsLeft = b - 1
	v = Fn5042(m, u, 8980603)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	f = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, 1757, f, f, v, s, f, f, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
n:
	m.StepsLeft = b - 1
	Fn5822(m, y)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto o
}
func Fn6061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aI, j, n, aa, k, aJ, p, ab, ac, ad, y, aK, aL, ae, aM int32
	var aN, aO, af, ag, d, aP, c, z, ah, ai, A, aj, ak, B, al, am int32
	var C, an, ao, D, ap, E, F, aq, ar, G, as, at, e, h, f, o int32
	var aQ, H, q, r, I, au, J, av, aw, K, s, L, t, ax, ay, az int32
	var N, O, u, aA, P, aB, aC, Q, g, i, aR, aD, aE, v, aS, R int32
	var S, aT, T, aU, aV, aF, aW, aX, aY, U, aZ, V, aG, w, a0, a1 int32
	var W, a2, a3, a4, a5, a6, X, Y, aH, x, a7, l int32
	Z = 0
	aI = m.G0
	j = aI - 32
	m.G0 = j
	n = -1
	if base.B2i32(l0 == Z)|base.B2i32(l1 == Z) != 0 {
		l = n
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k <= aa {
		goto h
	}
	af = aa
i:
	ag = 0
	if af != 0 {
		V = ag
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		V = ag
		goto e
	}
	aP = m.G0
	c = aP - 1024
	m.G0 = c
	if d != 0 {
		goto j
	}
	U = 0
k:
	m.G0 = c + 1024
	if U != 0 {
		V = U
		goto e
	}
	m.StepsLeft = b - 1
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	l = n
c:
	m.G0 = j + 32
	m.StepsLeft = b
	return l
l:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8745091
	x = 0
	m.StepsLeft = b - 1
	Fn6021(m, l0, 1, 114, 3, x, x, x, x, 8514042, j+16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	l = n
	goto c
h:
	if k <= 0 {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if aJ&8 != 0 {
		goto n
	}
	p = 20
o:
	if uint32(p) <= uint32(k) {
		goto l
	}
	ab = 1
	ac = int32(uint32(k+ab) >> (uint(ab) % 32))
	if uint32(p-ac) < uint32(k) {
		goto p
	}
	ad = ac + k
q:
	y = ad
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aL = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	ae = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, aK, y<<2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ae == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ae
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = aO
	goto i
m:
	y = 5
	goto r
n:
	p = 40
	goto o
p:
	ad = p
	goto q
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = n
	goto c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if aG == 2147483647 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(a1+W<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if W == 0 {
		goto u
	}
	X = aG
	Y = W
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = X
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = X + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Y + aH
	l = Y
	goto c
j:
	z = 1023
	if (c^d)&3 != 0 {
		goto w
	}
	if d&3 == 0 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	if ah == 0 {
		goto y
	}
	ai = 1
	A = c + ai
	aj = 1022
	ak = 0
	B = d + ai
	if base.B2i32(B&3 == ak)|0 == ak {
		goto z
	}
	e = aj
	h = B
	f = A
	o = 1
d:
	if o == 0 {
		Q = f
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aQ == 0 {
		goto A
	}
	if uint32(e) < 4 {
		s = e
		L = h
		t = f
		goto g
	}
	H = e
	q = h
	r = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	au = -2139062144
	if (16843008-I|I)&au != au {
		ax = H
		ay = q
		az = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	J = 4
	av = r + J
	aw = q + J
	K = H - J
	if 3 < uint32(K) {
		H = K
		q = aw
		r = av
		goto B
	}
	s = K
	L = aw
	t = av
g:
	if s == 0 {
		Q = t
		goto f
	}
	ax = s
	ay = L
	az = t
C:
	N = ax
	O = ay
	u = az
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aA)
	if aA == 0 {
		goto E
	}
	P = 1
	aB = u + P
	aC = N - P
	if aC != 0 {
		N = aC
		O = O + P
		u = aB
		goto D
	}
	Q = aB
f:
	g = 0
	i = Q
b:
	if g != 0 {
		goto F
	}
G:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1023)) = uint8(aR)
	m.StepsLeft = b - 1
	aD = Fn17670(m, c)
	a = m.M
	b = m.StepsLeft
	aE = c + aD
	if aD != 0 {
		goto H
	}
	S = aE
I:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aT != 47 {
		aF = 8897105
		goto J
	}
	T = S
K:
	if T == c {
		goto L
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aV)
M:
	aF = c
J:
	aW = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = aX
	goto k
w:
	s = z
	L = d
	t = c
	goto g
x:
	e = z
	h = d
	f = c
	o = 1
	goto d
y:
	g = z
	i = c
	goto b
z:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(al)
	if al == 0 {
		g = aj
		i = A
		goto b
	}
	am = 2
	C = c + am
	an = 1021
	ao = 0
	D = d + am
	if base.B2i32(D&3 == ao)|0 != ao {
		e = an
		h = D
		f = C
		o = 1
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ap)
	if ap == 0 {
		g = an
		i = C
		goto b
	}
	E = 3
	F = c + E
	aq = 1020
	ar = 0
	G = d + E
	if base.B2i32(G&E == ar)|0 != ar {
		e = aq
		h = G
		f = F
		o = 1
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(as)
	if as == 0 {
		g = aq
		i = F
		goto b
	}
	at = 4
	e = 1019
	h = d + at
	f = c + at
	o = 1
	goto d
A:
	g = e
	i = f
	goto b
E:
	g = N
	i = u
	goto b
F:
	base.MemoryFill(m, i, int32(0), g)
	goto G
H:
	v = aE
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aS == 47 {
		T = v
		goto K
	}
	R = v - 1
	if uint32(c) < uint32(R) {
		v = R
		goto N
	}
	S = R
	goto I
L:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aU)
	goto M
t:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8949163
	w = 0
	m.StepsLeft = b - 1
	Fn6021(m, l0, 1, 114, 3, w, w, w, w, 8514042, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	l = n
	goto c
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	a3 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = V
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	X = a6
	Y = a5
	goto v
}
func Fn6092(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, h, ab, c, u, v, ac, e, n, ad, ae, i, af, o, w, x int32
	var y, z, ag, ah, ai, A, B, p, C, aj, ak, D, q, E, F, al int32
	var G, H, I, am, j, J, K, L, an, N, O, ao, P, ap, aq, d int32
	var k, ar, as, Q, r, R, S, T, s, U, g, V, at, W, au, av int32
	var X, t, Y, Z, l, aw, ax, f, ay, az, aA, aB, aC int32
	_ = aB
	aa = m.G0
	h = aa - 16
	m.G0 = h
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u & -9
	if u&2 == 0 {
		goto c
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j <= 0 {
		goto g
	}
	J = 1
	K = j - J
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j != J {
		goto h
	}
	N = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	O = L + K<<2
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = ao
j:
	m.StepsLeft = b - 1
	Fn6038(m, P)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if k != 0 {
		goto k
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k != 0 {
		goto m
	}
	r = l0 + 468
n:
	R = -1
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = S + aq
	if uint32(T) < uint32(S) {
		goto o
	}
	s = T
p:
	U = s + 20
	if uint32(U) < uint32(s) {
		goto q
	}
	g = U
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	V = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(V == 0)|base.B2i32(uint32(g) < 1000001) != 0 {
		f = d
		goto b
	}
	if g != -1 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8978978
	l = 0
	m.StepsLeft = b - 1
	Fn6021(m, l0, 1, 114, 3, l, l, l, l, 8514042, h)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = ax
b:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if ay&64 != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 249 < az-aA {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn6026(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ac
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = ad - ae
	if uint32(i) < 81 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	o = Fn5133(m, af, i-80)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto u
	}
	z = i
v:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	Fn5145(m, ag, e, z)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	ah = Fn6026(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto c
	}
	A = -1
	B = *(*int32)(unsafe.Add(a, uint32(c)+76))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(a, uint32(p)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = C + (aj - ak)
	if uint32(D) < uint32(C) {
		goto w
	}
	q = D
x:
	E = B + q
	if uint32(E) < uint32(B) {
		goto y
	}
	F = E
z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
	al = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if al == 5 {
		goto A
	}
B:
	am = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am | 2
	goto f
u:
	w = *(*int32)(unsafe.Add(a, uint32(e)+36))
	x = w + o
	if uint32(x) < uint32(w) {
		goto C
	}
	y = x
D:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	z = i - o
	goto v
C:
	y = -1
	goto D
a:
	m.StepsLeft = b
	return
w:
	q = A
	goto x
y:
	F = A
	goto z
A:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	H = q + G
	if uint32(H) < uint32(G) {
		goto E
	}
	I = H
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = I
	goto B
E:
	I = -1
	goto F
g:
	P = 0
	goto j
h:
	an = *(*int32)(unsafe.Add(a, uint32(L+j<<2-8)))
	N = an
	goto i
k:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	if ar&2 != 0 {
		f = d
		goto b
	}
	goto l
m:
	r = k + 76
	goto n
o:
	s = R
	goto p
q:
	g = R
	goto r
s:
	at = base.I32_div_u_s(g, V)
	W = -1
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = Q + (au - av)
	if uint32(X) < uint32(Q) {
		goto G
	}
	t = X
H:
	Y = t + as
	if uint32(Y) < uint32(t) {
		goto I
	}
	Z = Y
J:
	if uint32(at) <= uint32(Z) {
		f = d
		goto b
	}
	goto t
G:
	t = W
	goto H
I:
	Z = W
	goto J
}
func Fn6097(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, i, g, h, p, w, x, y, z, A, B, e, d int32
	var C, D, E, F, G, H, I, J, q, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad, ae, af, ag int32
	var s, ah, ai, aj, ak, al, j, am, an, ao, t, k, u, l, ap, aq int32
	var ar, v, as, at, au int32
	_, _, _, _, _ = z, N, P, W, aq
	n = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = o
	i = o
	g = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h == 32 {
		goto c
	}
	if 2 <= uint32((h-9)&255) {
		goto i
	}
	if h != 10 {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w + p
j:
	t = g + 1
	if t < g {
		goto k
	}
	k = t
l:
	u = 1
	l = f + u
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ap != 0 {
		f = l
		i = i + u
		g = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	m.StepsLeft = b - 1
	aq = Fn6026(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = k
	goto g
m:
	m.StepsLeft = b - 1
	Fn6024(m, l0, 34, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	goto m
c:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao + 1
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if g < 5 {
		e = c
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if x&64 != 0 {
		e = c
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < y-i {
		e = c
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn6026(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != 101 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if D != 110 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if E != 99 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if F != 111 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G != 100 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if H != 105 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if I != 110 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if J != 103 {
		goto b
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + q
	K = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K + q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L == 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	P = Fn6065(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T != 61 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn6029(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn6065(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	switch aa - 34 {
	case 0:
		goto r
	default:
	case 5:
		goto s
	}
	m.StepsLeft = b - 1
	Fn6024(m, l0, 33, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	if h != 13 {
		goto n
	}
	goto c
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	N = Fn6026(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn6024(m, l0, 75, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn6029(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6037(m, l0, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn6029(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn6099(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak == 39 {
		j = s
		goto f
	}
	v = s
	goto e
r:
	m.StepsLeft = b - 1
	Fn6029(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn6099(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 34 {
		j = r
		goto f
	}
	v = r
	goto e
k:
	k = 2147483647
	goto l
}
func Fn6207(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, t, P, e, h, u, v, w, Q, i, R, j, S, x, y int32
	var T, z, k, l, A, B, c, n, U, V, W, X, o, C, D, E int32
	var Y, Z, aa, ab, f, ac, F, ad, ae, af, G, ag, p, H, d, q int32
	var ah, I, ai, aj, ak, al, am, an, ao, ap, J, K, r, aq, s, g int32
	var ar, L, as, at int32
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = base.I32_div_u_s(O<<8, t)
	if uint32(P) < uint32(N) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(v) <= uint32(u) {
		goto f
	}
	x = t
	y = u
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 2
	k = T + h<<(uint(z)%32)
	l = k + v<<(uint(z)%32)
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x + 1
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == A {
		goto c
	}
	c = B
	n = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = base.I32_rem_u_s(U, e)
	if h == V {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	o = n
j:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C != 0 {
		c = C
		n = o
		goto h
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aa = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = aa
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = base.I32_rem_u_s(f, ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(F) < uint32(ad) {
		goto m
	}
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = ag + G<<2
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if H == 0 {
		s = p
		goto d
	}
	d = H
	q = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah != f {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I != 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, am, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
e:
	J = d + 4
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != 0 {
		d = K
		q = J
		goto o
	}
	s = J
d:
	m.StepsLeft = b - 1
	g = Fn11706(m, 12, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if g != 0 {
		L = 0
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		*(*int32)(unsafe.Add(a, uint32(g))) = l1
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(s))) = g
		as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = as + 1
		m.StepsLeft = b
		return L
	}
q:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = at + 1
	m.StepsLeft = b
	return 0
f:
	w = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn11709(m, Q, e<<3, 8986334, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = e << 2
	if j != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = S
	y = w
	goto g
a:
	m.StepsLeft = b
	return 0
r:
	base.MemoryFill(m, i+j, int32(0), j)
	goto s
i:
	o = c + 4
	goto j
k:
	m.StepsLeft = b - 1
	Y = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l1, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = base.I32_rem_u_s(f, ae)
	G = af
	goto n
b:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		s = q
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l1
	m.StepsLeft = b
	return aq
p:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ak = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, ai, l1, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn6274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, H, I, q, r, J, K, s, L, t, k, d, N, u, O int32
	var P, v, Q, w, x, y, z, A, e, l, B, C, R, S, f, D int32
	var T, U, h, n, g, E, F, V, W, i, o, X, Y, G, Z, p int32
	var aa int32
	c = l2
	j = 0
	if l1 == j {
		goto d
	}
	if c != 0 {
		goto e
	}
	q = 0
f:
	if base.B2i32(0 <= l1)|c != 0 {
		goto g
	}
	r = 1
h:
	if r != 0 {
		goto i
	}
	t = 1
	if c != 0 {
		goto j
	}
	k = l1<<(uint(t)%32) | t
k:
	m.StepsLeft = a - 1
	d = Fn11706(m, k, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
m:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	H = Fn11707(m, 1, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.StepsLeft = a
		return H
	}
a:
	m.StepsLeft = a
	return 0
e:
	q = base.B2i32(1431655766 <= uint32(l1))
	goto f
g:
	r = q
	goto h
i:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8545080)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 113, s, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	k = l1 * 3
	goto k
l:
	if c != 0 {
		goto n
	}
	u = 2147483647
o:
	if uint32(u) < uint32(l1) {
		goto p
	}
	w = 1
	x = l1 * 3
	if uint32(x) <= uint32(w) {
		goto q
	}
	y = x
r:
	z = 1
	if c != 0 {
		goto s
	}
	A = l1<<(uint(z)%32) | z
t:
	if d != 0 {
		goto u
	}
v:
	p = 1
c:
	if p != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn11710(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
n:
	u = 1431655765
	goto o
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8545085)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 113, v, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 0
	goto c
q:
	y = w
	goto r
s:
	A = y
	goto t
x:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8545085)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 116, G, G)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = 0
	goto c
u:
	if uint32(k) < uint32(A) {
		goto x
	}
	if l1 == 0 {
		i = d
		goto b
	}
	if l1 != 1 {
		goto y
	}
	g = d
	E = j
z:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0+E))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(F&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(g)+1)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(F)>>4))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(W)
	if c == 0 {
		goto A
	}
	*(*uint8)(unsafe.Add(b, uint32(g)+2)) = uint8(c)
	i = g + 3
b:
	o = 0
	*(*uint8)(unsafe.Add(b, uint32(i-base.B2i32(l1 != o)&base.B2i32(c != o)))) = uint8(o)
	goto v
y:
	e = d
	l = j
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = l0 + l
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(C&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(C)>>4))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(S)
	if c != 0 {
		goto C
	}
	f = e + 2
D:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(B+1))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(D&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(f)+1)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(D)>>4))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(U)
	if c != 0 {
		goto E
	}
	h = f + 2
F:
	n = l + 2
	if l1&-2 != n {
		e = h
		l = n
		goto B
	}
	if l1&1 == 0 {
		i = h
		goto b
	}
	g = h
	E = n
	goto z
C:
	*(*uint8)(unsafe.Add(b, uint32(e)+2)) = uint8(c)
	f = e + 3
	goto D
E:
	*(*uint8)(unsafe.Add(b, uint32(f)+2)) = uint8(c)
	h = f + 3
	goto F
A:
	i = g + 2
	goto b
w:
	m.StepsLeft = a
	return d
}
func Fn6380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	b := m.M
	var f, w, x, g, U, V, y, z, e, A, n, W, B, C, D, o int32
	var p, X, q, E, F, h, i, j, k, Y, G, Z, aa, H, ab, I int32
	var c, ac, J, r, K, L, d, N, ad, O, s, t, P, u, Q, R int32
	var v, l, S, T int32
	f = l2
	if l1 != 0 {
		w = 32
	} else {
		w = 0
	}
	x = l4&192 | w
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l3 <= 30 {
		U = x | l3&31
		*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(U)
		c = g + 1
	} else {
		V = x | 31
		*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(V)
		y = -1
		z = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = y + 1
			A = int32(uint32(z) >> 7)
			if A != 0 {
				y = e
				z = A
				continue
			}
			break
			break
		}
		n = e + g
		W = l3 & 127
		*(*uint8)(unsafe.Add(b, uint32(n+1))) = uint8(W)
		if e == 0 {
		} else {
			B = e & 3
			if B != 0 {
				C = 0
				D = l3
				o = C
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					p = int32(uint32(D) >> 7)
					X = p | 128
					*(*uint8)(unsafe.Add(b, uint32(o+n))) = uint8(X)
					q = o - 1
					if C-B != q {
						D = p
						o = q
						continue
					}
					break
					break
				}
				E = p
				F = e + q
			} else {
				E = l3
				F = e
			}
			if uint32(e) < 4 {
			} else {
				h = E
				i = F - 3
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					j = i + g
					k = 128
					Y = int32(uint32(h)>>14) | k
					*(*uint8)(unsafe.Add(b, uint32(j+2))) = uint8(Y)
					G = 3
					Z = int32(uint32(h)>>7) | k
					*(*uint8)(unsafe.Add(b, uint32(j+G))) = uint8(Z)
					aa = int32(uint32(h)>>21) | k
					*(*uint8)(unsafe.Add(b, uint32(j+1))) = uint8(aa)
					H = int32(uint32(h) >> 28)
					ab = H | k
					*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(ab)
					I = 4
					if I < i+G {
						h = H
						i = i - I
						continue
					}
					break
					break
				}
			}
		}
		c = n + 2
	}
	if l1 == 2 {
		ac = 128
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ac)
		*(*int32)(unsafe.Add(b, uint32(l0))) = c + 1
		m.StepsLeft = a
		return
	}
	if 128 <= f {
		J = 0
		r = 1
		K = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			L = 1
			d = J + L
			N = int32(uint32(K) >> 8)
			if N != 0 {
				J = d
				r = r + L
				K = N
				continue
			}
			break
			break
		}
		ad = d | 128
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ad)
		if d&3 != 0 {
			O = 0
			s = f
			t = O
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				*(*uint8)(unsafe.Add(b, uint32(t+(d+c)))) = uint8(s)
				P = int32(uint32(s) >> 8)
				u = t - 1
				if O-r&3 != u {
					s = P
					t = u
					continue
				}
				break
				break
			}
			Q = P
			R = d + u
		} else {
			Q = f
			R = d
		}
		if 3 <= uint32(d-1) {
			v = Q
			l = R - 3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				S = 16711935
				*(*int32)(unsafe.Add(b, uint32(l+c))) = base.I32_rotr(v, int32(24))&S | base.I32_rotr(v&S, int32(8))
				T = 4
				if T < l+3 {
					v = 0
					l = l - T
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(l0))) = d + c + 1
		m.StepsLeft = a
		return
	}
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(l0))) = c + 1
	m.StepsLeft = a
	return
}
func Fn6590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ag, ah, r, ai, i, j, s, t, aj, u, v, w, x, y, z, d int32
	var e, ak, al, am, A, an, k, B, C, D, E, l, F, ao, G, H int32
	var I, J, ap, n, c, K, L, N, O, o, p, P, Q, aq, R, S int32
	var T, U, V, W, f, X, g, Y, Z, ar, aa, ab, as, ac, ad, q int32
	var ae, h, at, au, af, av int32
	if l3 == 0 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	j = i & -128
	if l1 != 0 {
		goto f
	}
g:
	s = 1
	if l3 == s {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if u == 0 {
		goto c
	}
	if u != 255 {
		n = 0
		goto d
	}
	v = l3 - 1
	w = 3
	x = v & w
	y = 0
	if uint32(w) <= uint32(l3-2) {
		goto i
	}
	C = y
	D = 1
j:
	E = C
	l = D + l2
	F = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	G = E | ao
	H = 1
	I = F - H
	if I != 0 {
		E = G
		l = l + H
		F = I
		goto k
	}
	J = G
l:
	if J != 0 {
		goto c
	}
	n = 0
d:
	c = n + l3
	if l0 == 0 {
		h = c
		goto b
	}
	K = l0 + c
	L = l2 + l3
	N = 7
	O = int32(uint32(i&128) >> (uint(N) % 32))
	o = base.I32_extend8_s(i) >> (uint(N) % 32)
	if c&1 != 0 {
		goto m
	}
	S = L
	T = K
	U = O
	V = c
n:
	if c == 1 {
		h = c
		goto b
	}
	W = 2
	f = S - W
	X = V
	g = T - W
	Y = U
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = 1
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(f+Z))))
	aa = 255
	ab = Y + (ar^o)&aa
	*(*uint8)(unsafe.Add(b, uint32(g+Z))) = uint8(ab)
	as = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	ac = 8
	ad = (as^o)&aa + int32(uint32(ab)>>(uint(ac)%32))
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(ad)
	q = 2
	ae = X - q
	if ae != 0 {
		f = f - q
		X = ae
		g = g - q
		Y = int32(uint32(ad) >> (uint(ac) % 32))
		goto o
	}
	h = c
b:
	m.StepsLeft = a
	return h
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8630466)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 222, r, r)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	goto g
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8630466)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 221, af, af)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	if l0 == 0 {
		h = s
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if j == 0 {
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
		m.StepsLeft = a
		return 1
	}
	aj = 0 - t
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(aj)
	m.StepsLeft = a
	return 1
c:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if j == ap&128 {
		goto p
	}
	n = -1
	goto d
i:
	z = y
	d = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = l2 + d
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(e+1))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(e+2))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(e+3))))
	A = 4
	an = int32(*(*uint8)(unsafe.Add(b, uint32(e+A))))
	k = z | ak | al | am | an
	B = d + A
	if v&-4 != B {
		z = k
		d = B
		goto q
	}
	if x == 0 {
		J = k
		goto l
	}
	C = k
	D = d + 5
	goto j
m:
	p = 1
	P = K - p
	Q = L - p
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	R = O + (aq ^ o&255)
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(R)
	S = Q
	T = P
	U = int32(uint32(R) >> 8)
	V = c - p
	goto n
}
func Fn6602(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ai, e, l, v, h, w, c, x, n, y, z, A, B, f, C, o int32
	var aj, ak, al, am, p, D, E, F, G, H, q, I, an, J, K, L int32
	var N, r, d, g, s, O, P, Q, ao, R, S, ap, T, U, V, W int32
	var X, Y, Z, i, aa, j, ab, aq, ac, ad, ar, ae, af, t, ag, k int32
	var u, ah int64
	ai = m.G0
	e = ai - 16
	u = l1
	l = 7
	v = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = base.I32_wrap_i64(u)
	*(*uint8)(unsafe.Add(b, uint32(e+8+l))) = uint8(h)
	w = 1
	c = v + w
	ah = int64(uint64(u) >> 8)
	if ah != 0 {
		u = ah
		l = l - w
		v = c
		goto d
	}
	if c != 0 {
		goto e
	}
	if l0 == 0 {
		k = 1
		goto a
	}
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(ao)
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return k
c:
	if c == 1 {
		k = s
		goto a
	}
	Y = 2
	Z = U
	i = X - Y
	aa = V
	j = W - Y
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = 1
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(i+ab))))
	ac = 255
	ad = aa + (aq^d)&ac
	*(*uint8)(unsafe.Add(b, uint32(j+ab))) = uint8(ad)
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ae = 8
	af = (ar^d)&ac + int32(uint32(ad)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(af)
	t = 2
	ag = Z - t
	if ag != 0 {
		Z = ag
		i = i - t
		aa = int32(uint32(af) >> (uint(ae) % 32))
		j = j - t
		goto f
	}
	k = s
	goto a
g:
	R = c - 1
	S = Q + R
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	T = P + (ap ^ d&255)
	*(*uint8)(unsafe.Add(b, uint32(S))) = uint8(T)
	U = R
	V = int32(uint32(T) >> 8)
	W = S
	X = e + 15
	goto c
e:
	if l2 == 0 {
		goto h
	}
	n = 255
	if 128 < uint32(h&n) {
		goto i
	}
	if h&255 != 128 {
		goto j
	}
	if 2 <= uint32(c) {
		goto k
	}
	r = 0
l:
	d = 0 - r
	g = r
b:
	s = g + c
	if l0 == 0 {
		k = s
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(d)
	O = 1
	P = d & O
	Q = l0 + g
	if c&O != 0 {
		goto g
	}
	U = c
	V = P
	W = Q + c
	X = e + 16
	goto c
h:
	x = 0
	d = x
	g = base.B2i32(base.I32_extend8_s(h) < x)
	goto b
i:
	d = n
	g = 1
	goto b
j:
	d = n
	g = 0
	goto b
k:
	y = c - 1
	z = 3
	A = y & z
	B = 0
	if uint32(z) <= uint32(c-2) {
		goto m
	}
	F = B
	G = 1
n:
	H = A
	q = G + e - c + 16
	I = F
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	J = I | an
	K = 1
	L = H - K
	if L != 0 {
		H = L
		q = q + K
		I = J
		goto o
	}
	N = J
p:
	r = base.B2i32(N != 0)
	goto l
m:
	f = e - c + 20
	C = B
	o = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(f-2))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(f-3))))
	p = aj | (ak | (al | (C | am)))
	D = 4
	E = o + D
	if y&-4 != E {
		f = f + D
		C = p
		o = E
		goto q
	}
	if A == 0 {
		N = p
		goto p
	}
	F = p
	G = o + 5
	goto n
}
func Fn6633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, e, r, s, h, t, u, v, w, x, y, z, A, B, g int32
	var C, D, i, E, F, G, j, H, I, k, J, d, K, L, l, N int32
	var O, P, Q, n, R, S, T, U, V, W, X, Y, o, Z, p, f int32
	q = m.G0
	c = q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if l6 <= 0 {
		goto f
	}
	if l10 == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l10))))
	if w != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn6379(m, c, c+4, c+12, c+8, l6)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = g
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l10))) = uint8(D)
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l10)+8)) = i
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l10)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l10)+12)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	j = G - e
	*(*int32)(unsafe.Add(a, uint32(l10)+20)) = j
	if g&129|base.B2i32(i+j <= l6) != 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8583631)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11704(m, 13, 155, k, k)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l10))) = uint8(p)
	f = p
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
d:
	if l10 != 0 {
		goto i
	}
	f = 0
	goto c
f:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8583631)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11704(m, 13, 224, h, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
b:
	if d&128 != 0 {
		goto j
	}
	if l7 < 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == l7 {
		goto k
	}
l:
	if l9 == 0 {
		goto m
	}
	f = -1
	goto c
g:
	m.StepsLeft = b - 1
	u = Fn6379(m, c, c+4, c+12, c+8, l6)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(l10)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l10)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l10)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l10)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = e + A
	B = *(*int32)(unsafe.Add(a, uint32(l10)+4))
	d = B
	goto b
j:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8583631)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11704(m, 13, 102, l, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8583631)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11704(m, 13, 168, o, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
e:
	n = d & 1
	if n != 0 {
		goto n
	}
o:
	if l3 != 0 {
		goto p
	}
q:
	if l4 != 0 {
		goto r
	}
s:
	if l0 != 0 {
		goto t
	}
u:
	if l2 != 0 {
		goto v
	}
w:
	if l1 != 0 {
		goto x
	}
y:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = W
	f = 1
	goto c
z:
	if l10 == 0 {
		goto e
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l10))) = uint8(Q)
	goto e
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l8 == P {
		goto z
	}
	goto l
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l6 + e - R
	goto o
p:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(n)
	goto q
r:
	S = d & 32
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(S)
	goto s
t:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto u
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(U)
	goto w
x:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto y
}
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, p, ar, as, G, at, au, av, H, aw, I, J, K, h, c int32
	var q, ax, L, ay, N, az, O, aA, aB, P, aC, aD, Q, j, R, S int32
	var T, U, V, w, x, W, X, Y, Z, aa, r, s, l, g, t, n int32
	var ab, y, ac, z, ad, e, d, k, A, aE, ae, aF, aG, B, aH, af int32
	var ag, ah, aI, aJ, aK, C, aL, ai, D, E, aM, aN, aO, aP, u, i int32
	var F, aj, ak, aQ, al, aR, am, an, ao, aS, ap, aT, v, o int32
	aq = m.G0
	f = aq - 16
	m.G0 = f
	p = l2 & 7
	switch p - 2 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
j:
	if l1 == 0 {
		o = 0
		goto f
	}
	if base.B2i32(p == 3)|base.B2i32(4 < uint32(p)) != 0 {
		o = -1
		goto f
	}
	I = l0 + l1
	J = 1
	K = l3 & J
	h = l1
	c = l0
	q = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch p - J {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
	if h <= 0 {
		goto s
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = Q & 255
	if 0 <= Q {
		r = j
		s = 1
		goto g
	}
	if j&224 == 192 {
		goto t
	}
	if j&240 == 224 {
		goto u
	}
	if j&248 != 240 {
		goto v
	}
	if uint32(h) < 4 {
		goto w
	}
	x = -3
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if W&192 != 128 {
		l = x
		goto d
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < X {
		l = x
		goto d
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if -65 < Y {
		l = x
		goto d
	}
	Z = W<<12&258048 | j<<18&1835008
	if uint32(Z-1114112) < 4293918720 {
		goto x
	}
	aa = 63
	r = Y&aa | X&aa<<6 | Z
	s = 4
g:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = r
	l = s
d:
	g = l
a:
	if g < 0 {
		goto e
	}
	t = h - g
	n = c + g
h:
	if l0 == c {
		goto y
	}
	ab = 0
z:
	if K != 0 {
		goto A
	}
	y = 0
B:
	if n == I {
		goto C
	}
	ac = y
D:
	if K != 0 {
		goto E
	}
	z = y
F:
	if l2&8 != 0 {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	ap = Fn6822(m, aS, l3|z, l4, l5)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if ap < 0 {
		goto e
	}
	v = ap + q
k:
	if n != I {
		h = t
		c = n
		q = v
		goto o
	}
	o = v
f:
	m.G0 = f + 16
	m.StepsLeft = b
	return o
e:
	o = -1
	goto f
m:
	if l1&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8630475)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	H = 0
	m.StepsLeft = b - 1
	Fn11704(m, 13, 129, H, H)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto e
n:
	if l1&3 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8630475)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11704(m, 13, 133, G, G)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		o = -1
		goto f
	}
b:
	m.StepsLeft = b
	return 0
p:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	t = h
	n = c + 1
	goto h
q:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = aB << 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P | aC
	t = h
	n = c + 2
	goto h
r:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	L = ax << 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	N = ay<<16 | L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = az<<8 | N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O | aA
	t = h
	n = c + 4
	goto h
s:
	g = 0
	goto a
t:
	if h == 1 {
		goto H
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if R&192 != 128 {
		goto I
	}
	S = j << 6 & 1984
	if uint32(S) < 128 {
		goto J
	}
	r = R&63 | S
	s = 2
	goto g
H:
	g = -1
	goto a
I:
	g = -3
	goto a
J:
	g = -4
	goto a
u:
	if uint32(h) < 3 {
		goto K
	}
	T = -3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if U&192 != 128 {
		l = T
		goto d
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < V {
		l = T
		goto d
	}
	w = U<<6&4032 | j<<12&61440
	if uint32(w) < 2048 {
		goto L
	}
	if w&63488 != 55296 {
		goto M
	}
	g = -2
	goto a
K:
	g = -1
	goto a
L:
	g = -4
	goto a
M:
	r = w | V&63
	s = 3
	goto g
v:
	g = -2
	goto a
w:
	g = -1
	goto a
x:
	g = -4
	goto a
y:
	ab = 32
	goto z
A:
	y = ab
	goto B
C:
	ac = 64
	goto D
E:
	z = ac
	goto F
G:
	ad = 6
	e = f + ad
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e != 0 {
		goto N
	}
	if 128 <= uint32(d) {
		k = 4
		goto l
	}
	i = 1
c:
	if i < 0 {
		goto e
	}
	if i == 0 {
		v = q
		goto k
	}
	F = e
	aj = q
	ak = i
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	m.StepsLeft = b - 1
	al = Fn6822(m, aQ, l3|z, l4, l5)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if al < 0 {
		goto e
	}
	am = 1
	an = aj + al
	ao = ak - am
	if ao != 0 {
		F = F + am
		aj = an
		ak = ao
		goto O
	}
	v = an
	goto k
l:
	if uint32(d) <= 2047 {
		goto P
	}
	if uint32(d) <= 65535 {
		goto Q
	}
	if 1114111 < uint32(d) {
		goto R
	}
	C = 4
	aL = base.B2i32(uint32(k) < uint32(C))
	if uint32(k) < uint32(C) {
		goto S
	}
	ai = C
T:
	if base.B2i32(e == 0)|aL != 0 {
		u = ai
		goto i
	}
	D = 63
	E = 128
	aM = d&D | E
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aM)
	aN = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aN)
	aO = int32(uint32(d)>>6)&D | E
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aO)
	aP = int32(uint32(d)>>12)&D | E
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aP)
	u = 4
i:
	i = u
	goto c
N:
	if 127 < uint32(d) {
		k = ad
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	i = 1
	goto c
P:
	A = 2
	aE = base.B2i32(uint32(k) < uint32(A))
	if uint32(k) < uint32(A) {
		goto U
	}
	ae = A
V:
	if base.B2i32(e == 0)|aE != 0 {
		u = ae
		goto i
	}
	aF = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aF)
	aG = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aG)
	i = 2
	goto c
U:
	ae = -1
	goto V
Q:
	if d&63488 == 55296 {
		goto W
	}
	B = 3
	aH = base.B2i32(uint32(k) < uint32(B))
	if uint32(k) < uint32(B) {
		goto X
	}
	af = B
Y:
	if base.B2i32(e == 0)|aH != 0 {
		u = af
		goto i
	}
	ag = 63
	ah = 128
	aI = d&ag | ah
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aI)
	aJ = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aJ)
	aK = int32(uint32(d)>>6)&ag | ah
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aK)
	i = 3
	goto c
W:
	i = -2
	goto c
X:
	af = -1
	goto Y
R:
	i = -2
	goto c
S:
	ai = -1
	goto T
}
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, c, i, l, J, K, t, L, u, v, n, w, N, O, o int32
	var f, P, Q, R, S, T, U, V, W, X, e, Y, Z, aa, ab, ac int32
	var x, ad, ae, y, af, z, g, p, q, ag, ah, ai, d, aj, A, h int32
	var r, ak, al, am, j, an, ao, ap, aq, ar, B, as, C, D, E, at int32
	var F, au, av, aw, ax, ay, az, aA, aB, aC, G, aD, H, aE, s int32
	_ = aq
	k = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	l = c + 8
	if l == k {
		goto h
	}
	u = 1048576
	if u <= l2 {
		goto i
	}
	v = l2
j:
	n = 0
	m.StepsLeft = b - 1
	w = Fn6628(m, l, c+12, v, 12972440, l4, l5, l6, l7, n, n, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if w <= 0 {
		goto k
	}
l:
	o = w
m:
	if o <= 0 {
		s = o
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	W = Fn6831(m, c+4, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aa = Fn6616(m, Y, Z-i)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = ac - i
	if x != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	z = af
s:
	if 0 < z {
		goto t
	}
u:
	m.StepsLeft = b - 1
	au = Fn6834(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6234(m, aw, 3202)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	s = 1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
h:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8554150)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11704(m, 13, 786690, t, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		o = 0
		goto m
	}
a:
	m.StepsLeft = b
	return 0
i:
	v = u
	goto j
k:
	m.StepsLeft = b - 1
	Fn6613(m, l, 12972440)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
n:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn6615(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn6234(m, R, 3201)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn11710(m, T, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, f, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto o
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6234(m, aA, 3203)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, G, 8609304)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = b - 1
	Fn11704(m, 13, 524554, H, H)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = G
	goto c
b:
	m.StepsLeft = b - 1
	Fn6609(m, e, 12972376)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
d:
	if e == 0 {
		goto e
	}
	goto b
p:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryCopy(m, ae, i, x)
	goto q
r:
	z = -1
	goto s
t:
	g = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = 0
	if base.B2i32(p == q)|base.B2i32(g < q) != 0 {
		d = q
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag <= g {
		d = 0
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+g<<2)))
	d = ai
f:
	if d == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aj
x:
	if 0 < A {
		goto y
	}
z:
	D = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	F = at
B:
	if D < F {
		g = D
		goto v
	}
	goto u
w:
	A = -1
	goto x
y:
	h = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(h < r) != 0 {
		j = r
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak <= h {
		j = 0
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+h<<2)))
	j = am
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	ao = Fn6231(m, an, j)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aq = Fn6237(m, d, h, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = h + 1
	if d == 0 {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	C = as
E:
	if B < C {
		h = B
		goto C
	}
	goto z
D:
	C = -1
	goto E
A:
	F = -1
	goto B
}
func Fn6876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, e, C, g, o, p, i, q, d, c, D, E, F, G, H, r int32
	var s, t, f, I, J, k, K, L, N, u, v, O, P, l, Q, w int32
	var R, S, T, U, j, V, x, y, W, X, Y, Z, h, aa, ab, z int32
	var ac, A, ad, n int32
	B = m.G0
	e = B - 16
	m.G0 = e
	if l5 == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(b, uint32(l5)+48))
	g = C
j:
	if l2 == 0 {
		goto k
	}
	p = 0
	if base.B2i32(l2 == 1)&base.B2i32(p < l3)|base.B2i32(l2 < p) != 0 {
		goto f
	}
	i = 0
	q = l2 + 7
	d = int32(uint32(q) >> 3)
	m.StepsLeft = a - 1
	c = Fn11706(m, d, 8986334, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		h = i
		goto b
	}
	if l0 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	O = Fn8492(m, g, c, d, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		h = i
		goto b
	}
c:
	l = q & 7
	if l3 < 0 {
		goto m
	}
	if l3 != 0 {
		goto n
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = int32(int64(U) | int64(int32(1)<<(uint(l)%32)))
d:
	V = j & int32(int64(int32(510)<<(uint(l)%32))^int64(int32(-1)))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(V)
	if l4 != 0 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Y = Fn6476(m, c, d, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = base.B2i32(Y != 0)
b:
	m.StepsLeft = a - 1
	Fn11712(m, c, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = h
g:
	m.G0 = e + 16
	m.StepsLeft = a
	return n
i:
	g = 0
	goto j
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, z, 8710085)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11704(m, 3, 118, A, A)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = z
	goto g
k:
	if base.B2i32(l3 != -1)|l4 != 0 {
		goto f
	}
	o = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = o
	n = 1
	goto g
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	E = Fn8487(m, g, c, d, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		h = i
		goto b
	}
	if l0 != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	G = Fn8492(m, g, e+15, 1, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	if uint32(r) < 42 {
		goto q
	}
	if 83 < uint32(r) {
		goto r
	}
	s = 255
s:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(s)
r:
	if d == 1 {
		goto c
	}
	t = d - 1
	f = c
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn8492(m, g, e+15, 1, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		goto h
	}
	k = int32(*(*int8)(unsafe.Add(b, uint32(e)+15)))
	if k < 0 {
		goto u
	}
	if uint32(k) <= 41 {
		goto v
	}
	if 83 < uint32(k) {
		goto e
	}
	N = 255
	*(*uint8)(unsafe.Add(b, uint32(f+1))) = uint8(N)
e:
	u = 1
	v = t - u
	if v != 0 {
		t = v
		f = f + u
		goto t
	}
	goto c
h:
	h = 0
	goto b
q:
	s = 0
	goto s
u:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	*(*uint8)(unsafe.Add(b, uint32(f+1))) = uint8(K)
	goto e
v:
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(f+1))) = uint8(L)
	goto e
m:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = Q
	goto d
n:
	w = 1
	if l2&7 != w {
		T = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		j = int32(int64(T) | int64(int32(3)<<(uint(l-1)%32)))
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	S = R | 128
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(S)
	j = w
	goto d
o:
	x = 1
	y = c + d - x
	W = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	X = W | x
	*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(X)
	goto p
}
func Fn6887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, c, P, Q, i, j, k, z, f, l, n, A, R, o, S, p int32
	var B, C, D, T, E, g, h, q, r, s, t, F, u, e, v, w int32
	var d, x, G, H, U, V, W, X, y, I, J, K, Y, L, N int32
	O = m.G0
	c = O - 16
	m.G0 = c
	m.StepsLeft = a - 1
	P = Fn6472(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		m.StepsLeft = a
		return 0
	}
	if P != 0 {
		i = int32(1) << (uint(l4) % 32)
		if uint32(l4) <= 3 {
			if l1 <= 0 {
			} else {
				j = l2
				k = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					z = 0
					f = j
					l = l3
					n = z
					A = z
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						R = *(*int32)(unsafe.Add(b, uint32(f)))
						if l != 0 {
							o = 0
						} else {
							o = -1
						}
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
						S = *(*int32)(unsafe.Add(b, uint32(f+4)))
						if n|1 == l3 {
							p = -1
						} else {
							p = 0
						}
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
						B = S&p | (R&o | A)
						C = 2
						D = n + C
						if D != i {
							f = f + 8
							l = l - C
							n = D
							A = B
							continue
						}
						break
						break
					}
					T = *(*int32)(unsafe.Add(b, uint32(l0)))
					*(*int32)(unsafe.Add(b, uint32(T+k<<2))) = B
					E = k + 1
					if E != l1 {
						j = j + i<<2
						k = E
						continue
					}
					break
					break
				}
			}
		} else {
			if l1 <= 0 {
			} else {
				g = l4 - 2
				h = l3 >> (uint(g) % 32)
				if h != 0 {
					q = 0
				} else {
					q = -1
				}
				if h == 3 {
					r = -1
				} else {
					r = 0
				}
				if h == 2 {
					s = -1
				} else {
					s = 0
				}
				if h == 1 {
					t = -1
				} else {
					t = 0
				}
				F = 1
				u = F << (uint(g) % 32)
				e = 2
				v = l2
				w = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					d = v
					x = l3 & (u - F)
					G = 0
					H = u
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						U = *(*int32)(unsafe.Add(b, uint32(d)))
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = q
						V = *(*int32)(unsafe.Add(b, uint32(d+u<<(uint(e)%32))))
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = t
						W = *(*int32)(unsafe.Add(b, uint32(d+e<<(uint(g)%32)<<(uint(e)%32))))
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
						X = *(*int32)(unsafe.Add(b, uint32(d+int32(3)<<(uint(g)%32)<<(uint(e)%32))))
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
						if x != 0 {
							y = 0
						} else {
							y = -1
						}
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = y
						I = y&(X&r|(W&s|(V&t|U&q))) | G
						J = 1
						K = H - J
						if K != 0 {
							d = d + 4
							x = x - J
							G = I
							H = K
							continue
						}
						break
						break
					}
					Y = *(*int32)(unsafe.Add(b, uint32(l0)))
					*(*int32)(unsafe.Add(b, uint32(Y+w<<2))) = I
					L = w + 1
					if L != l1 {
						v = v + i<<(uint(e)%32)
						w = L
						continue
					}
					break
					break
				}
			}
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
		N = 1
	} else {
		N = 0
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return N
}
func Fn6891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bS, f, bT, bU, bV, k, bW, bX, bY, s, bZ, b0, af, b1, ag int32
	var ah, J, t, K, ai, b2, g, aj, h, i, b3, b4, ak, al, u, L int32
	var am, p, b5, o, an, b6, c, v, ao, w, ap, N, aq, l, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, O, b7, aE, aF, aG int32
	var aH, x, b8, aI, aJ, aK, b9, d, y, aL, z, aM, P, aN, n, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, Q, ca, a1, a2 int32
	var a3, a4, A, cb, a5, a6, j, a7, q, a8, cc, e, B, a9, C, ba int32
	var R, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, S int32
	var cd, bp, bq, br, bs, D, ce, bt, bu, bv, bw, bx, cf, by, bz, cg int32
	var bA, r, ch, bB, ci, bC, bD, cj, bE, ck, bF, bG, cl, T, bH, E int32
	var cm, F, U, cn, bI, V, bJ, co, cp, W, bK, cq, bL, X, cr, G int32
	var Y, H, Z, bM, aa, bN, cs, ct, ab, ac, bO, ad, cu, cv, ae, cw int32
	var cx, bP, bQ, bR int32
	_, _, _ = b8, cb, ce
	I = 0
	bS = m.G0
	f = bS - 32
	m.G0 = f
	if l1 == l2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6402(m, l4)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn6404(m, l4)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if k == 0 {
		W = I
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = bX + bY + 4
	m.StepsLeft = b - 1
	bZ = Fn6472(m, k, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		W = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	if s <= 0 {
		goto c
	}
	af = s << 2
	if af == 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryFill(m, b1, int32(0), af)
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 < ag {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 < E {
		goto j
	}
	bJ = E
k:
	if bJ == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	co = Fn6890(m, l0, k, l3)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	W = co
b:
	if l4 != 0 {
		goto n
	}
d:
	bR = W
o:
	m.G0 = f + 32
	m.StepsLeft = b
	return bR
g:
	m.StepsLeft = b - 1
	bT = Fn6892(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU == 0 {
		bR = bT
		goto o
	}
a:
	m.StepsLeft = b
	return 0
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = ag
	t = 0
	K = I
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = t | 1
	if J != ai {
		goto q
	}
	g = 0
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < aj {
		goto s
	}
	T = J
t:
	bH = t + 2
	if bH < T {
		J = T
		t = bH
		K = K + 8
		goto p
	}
	goto i
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(ah+ai<<2)))
	g = b2
	goto r
s:
	h = *(*int32)(unsafe.Add(a, uint32(ah+t<<2)))
	i = g ^ h
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = 0
	al = aj
	u = ak
	L = ak
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = u + b4
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	if al != L+1 {
		goto v
	}
	o = 0
w:
	an = 0
	b6 = m.G0
	c = b6 - 32
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	v = o & 1073741823
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	ao = 2
	w = o << (uint(ao) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v ^ w
	ap = 1
	N = v << (uint(ap) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w ^ N
	aq = v ^ N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aq ^ w
	l = 28
	ar = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>4)&l)))
	as = int32(uint32(g) >> (uint(ap) % 32))
	at = *(*int32)(unsafe.Add(a, uint32(c+as&l)))
	au = 7
	av = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>(uint(au)%32))&l)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>10)&l)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>13)&l)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>16)&l)))
	az = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>19)&l)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>22)&l)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>25)&l)))
	aC = int32(uint32(ar)>>26) ^ int32(uint32(at)>>29) ^ int32(uint32(av)>>23) ^ int32(uint32(aw)>>20) ^ int32(uint32(ax)>>17) ^ int32(uint32(ay)>>14) ^ int32(uint32(az)>>11) ^ int32(uint32(aA)>>8) ^ int32(uint32(aB)>>5)
	aD = 12
	O = *(*int32)(unsafe.Add(a, uint32(c|int32(uint32(g)>>(uint(l)%32))&aD)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+g&au<<(uint(ao)%32))))
	aE = b7 ^ at<<3 ^ ar<<6 ^ av<<9 ^ aw<<(uint(aD)%32) ^ ax<<15 ^ ay<<18 ^ az<<21 ^ aA<<24 ^ aB<<27
	if o&1073741824 == an {
		goto x
	}
	aF = g ^ O
	aG = int32(uint32(aF)>>2) ^ aC
	aH = aF<<30 ^ aE
y:
	x = 0
	b8 = base.B2i32(x <= o)
	if x <= o {
		goto z
	}
	aI = as
A:
	*(*int32)(unsafe.Add(a, uint32(f|12))) = aG ^ aI
	if x <= o {
		goto B
	}
	aJ = g << 31
C:
	*(*int32)(unsafe.Add(a, uint32(f|8))) = aH ^ aJ
	aK = 0
	b9 = m.G0
	d = b9 - 32
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	y = p & 1073741823
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	aL = 2
	z = p << (uint(aL) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y ^ z
	aM = 1
	P = y << (uint(aM) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z ^ P
	aN = y ^ P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aN ^ z
	n = 28
	aO = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>4)&n)))
	aP = int32(uint32(h) >> (uint(aM) % 32))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+aP&n)))
	aR = 7
	aS = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>(uint(aR)%32))&n)))
	aT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>10)&n)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>13)&n)))
	aV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>16)&n)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>19)&n)))
	aX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>22)&n)))
	aY = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>25)&n)))
	aZ = int32(uint32(aO)>>26) ^ int32(uint32(aQ)>>29) ^ int32(uint32(aS)>>23) ^ int32(uint32(aT)>>20) ^ int32(uint32(aU)>>17) ^ int32(uint32(aV)>>14) ^ int32(uint32(aW)>>11) ^ int32(uint32(aX)>>8) ^ int32(uint32(aY)>>5)
	a0 = 12
	Q = *(*int32)(unsafe.Add(a, uint32(d|int32(uint32(h)>>(uint(n)%32))&a0)))
	ca = *(*int32)(unsafe.Add(a, uint32(d+h&aR<<(uint(aL)%32))))
	a1 = ca ^ aQ<<3 ^ aO<<6 ^ aS<<9 ^ aT<<(uint(a0)%32) ^ aU<<15 ^ aV<<18 ^ aW<<21 ^ aX<<24 ^ aY<<27
	if p&1073741824 == aK {
		goto D
	}
	a2 = h ^ Q
	a3 = int32(uint32(a2)>>2) ^ aZ
	a4 = a2<<30 ^ a1
E:
	A = 0
	cb = base.B2i32(A <= p)
	if A <= p {
		goto F
	}
	a5 = aP
G:
	*(*int32)(unsafe.Add(a, uint32(f|4))) = a3 ^ a5
	if A <= p {
		goto H
	}
	a6 = h << 31
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = a4 ^ a6
	j = 28
	a7 = 24
	q = o ^ p
	a8 = 0
	cc = m.G0
	e = cc - 32
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	B = q & 1073741823
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	a9 = 2
	C = q << (uint(a9) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B ^ C
	ba = 1
	R = B << (uint(ba) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C ^ R
	bb = B ^ R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bb ^ C
	bc = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>4)&j)))
	bd = int32(uint32(i) >> (uint(ba) % 32))
	be = *(*int32)(unsafe.Add(a, uint32(e+bd&j)))
	bf = 7
	bg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>(uint(bf)%32))&j)))
	bh = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>10)&j)))
	bi = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>13)&j)))
	bj = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>16)&j)))
	bk = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>19)&j)))
	bl = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>22)&j)))
	bm = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>25)&j)))
	bn = int32(uint32(bc)>>26) ^ int32(uint32(be)>>29) ^ int32(uint32(bg)>>23) ^ int32(uint32(bh)>>20) ^ int32(uint32(bi)>>17) ^ int32(uint32(bj)>>14) ^ int32(uint32(bk)>>11) ^ int32(uint32(bl)>>8) ^ int32(uint32(bm)>>5)
	bo = 12
	S = *(*int32)(unsafe.Add(a, uint32(e|int32(uint32(i)>>(uint(j)%32))&bo)))
	cd = *(*int32)(unsafe.Add(a, uint32(e+i&bf<<(uint(a9)%32))))
	bp = cd ^ be<<3 ^ bc<<6 ^ bg<<9 ^ bh<<(uint(bo)%32) ^ bi<<15 ^ bj<<18 ^ bk<<21 ^ bl<<(uint(a7)%32) ^ bm<<27
	if q&1073741824 == a8 {
		goto J
	}
	bq = i ^ S
	br = int32(uint32(bq)>>2) ^ bn
	bs = bq<<30 ^ bp
K:
	D = 0
	ce = base.B2i32(D <= q)
	if D <= q {
		goto L
	}
	bt = bd
M:
	*(*int32)(unsafe.Add(a, uint32(f+j))) = br ^ bt
	if D <= q {
		goto N
	}
	bu = i << 31
O:
	*(*int32)(unsafe.Add(a, uint32(f+a7))) = bs ^ bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+28))
	by = bv ^ (bw ^ (bx ^ cf))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bA = bv ^ (bw ^ (bz ^ cg))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bA
	r = u + (b3 + K)
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bz ^ ch
	bB = r + 4
	ci = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ci ^ bA
	bC = 8
	bD = r + bC
	cj = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = cj ^ by
	bE = r + 12
	ck = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bx ^ ck
	bF = L + 2
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bF < bG {
		al = bG
		u = u + bC
		L = bF
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = cl
	goto t
v:
	b5 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	o = b5
	goto w
x:
	aG = aC ^ int32(uint32(O)>>2)
	aH = aE ^ O<<30
	goto y
z:
	aI = x
	goto A
B:
	aJ = 0
	goto C
D:
	a3 = aZ ^ int32(uint32(Q)>>2)
	a4 = a1 ^ Q<<30
	goto E
F:
	a5 = A
	goto G
H:
	a6 = 0
	goto I
J:
	br = bn ^ int32(uint32(S)>>2)
	bs = bp ^ S<<30
	goto K
L:
	bt = D
	goto M
N:
	bu = 0
	goto O
j:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E
	U = cm + E<<2 - 4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(U)))
	if cn != 0 {
		V = F
		goto Q
	}
	bI = 1
	if bI < F {
		F = F - bI
		U = U - 4
		goto P
	}
	V = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = V
	bJ = V
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto m
n:
	bK = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if bK != 0 {
		goto R
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	bL = cq - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = bL
	X = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	G = *(*int32)(unsafe.Add(a, uint32(cr+bL<<2)))
	if uint32(X) <= uint32(G) {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	H = X - G
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = Y - H
	Z = 1
	bM = (Y - Z) & 15
	if H&Z == 0 {
		ab = H
		ac = bM
		goto f
	}
	aa = 1
	bN = H - aa
	if Y&15 != aa {
		ab = bN
		ac = bM - aa
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ct
	ab = bN
	ac = 15
f:
	if X == G+Z {
		goto e
	}
	bO = ab
	ad = ac
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 0 {
		goto T
	}
	ae = ad - 1
U:
	if ae != 0 {
		goto V
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cx
	bP = 15
W:
	bQ = bO - 2
	if bQ != 0 {
		bO = bQ
		ad = bP
		goto S
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = G
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = bK - 1
	goto d
T:
	cu = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cv
	ae = 15
	goto U
V:
	bP = ae - 1
	goto W
}
func Fn7051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, G, c, H, o, I, J, p, K, k, L, d, N, O, P, q int32
	var Q, r, f, R, S, T, s, U, t, V, W, X, Y, u, Z, v int32
	var aa, ab, ac, w, ad, ae, af, ag, x, ah, ai, aj, ak, al, am, l int32
	var an, ao, ap, aq, y, ar, as, at, au, av, z, aw, A, ax, ay, B int32
	var az, aA, C, aB, D, aC, E, aD, aE, aF, aG, aH, aI, aJ, F, aK int32
	var aL, n, aM, g, h, i, j, aN, aO, aP int32
	_, _, _ = ai, as, ax
	e = 0
	G = m.G0
	c = G - 80
	m.G0 = c
	if l0 == e {
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = H
h:
	if o == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	k = Fn8541(m, l0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 65 <= uint32(k) {
		goto j
	}
	m.StepsLeft = a - 1
	d = Fn6626(m, 12976712, l3)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410711)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 114, q, q)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = k
l:
	g = 0
	h = r
	i = e
	j = e
b:
	m.StepsLeft = a - 1
	Fn6378(m, c+16, h)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7044(m, g)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8395(m, j)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = a
	return i
c:
	g = d
	h = f
	i = e
	j = 0
	goto b
j:
	m.StepsLeft = a - 1
	Fn6608(m, 8898237)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = a - 1
	f = Fn8541(m, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f < 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if t == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	V = Fn6595(m, t)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == f {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410711)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 123, u, u)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
g:
	o = 0
	goto h
i:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410711)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 131, p, p)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		r = 0
		goto l
	}
a:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410711)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 130, s, s)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = d
	h = k
	i = e
	j = e
	goto b
d:
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if v != 0 {
		goto n
	}
	w = 163
o:
	m.StepsLeft = a - 1
	ad = Fn7982(m, w, c+12)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	ai = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	al = Fn6530(m, ak)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn8417(m, l7, al, l8)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l != 0 {
		A = l
		goto e
	}
	ao = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	ap = Fn6530(m, ao)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn7988(m, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if y != 0 {
		A = y
		goto e
	}
	m.StepsLeft = a - 1
	as = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410711)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 125, z, z)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
n:
	aa = *(*int32)(unsafe.Add(b, uint32(v)))
	m.StepsLeft = a - 1
	ab = Fn6538(m, aa)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = ab
	goto o
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410711)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 125, x, x)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	ax = Fn6281(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	az = *(*int32)(unsafe.Add(b, uint32(B)))
	if az != 4 {
		goto q
	}
	E = *(*int32)(unsafe.Add(b, uint32(B)+4))
	aD = *(*int32)(unsafe.Add(b, uint32(E)+8))
	aE = *(*int32)(unsafe.Add(b, uint32(E)))
	aF = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	aG = Fn6595(m, aF)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aI = Fn7047(m, l1, l2, aD, aE, aG, A, f, c+16, l7, l8)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto r
	}
	F = 0
	m.StepsLeft = a - 1
	aK = Fn8507(m, l0, F, c+16, F, l6)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = aK
f:
	g = d
	h = f
	i = n
	j = l
	goto b
q:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, C, 8410711)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 126, D, D)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = C
	goto f
r:
	n = 0
	goto f
}
func Fn7164(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, A, B, o, C, i, D, E, e, F, G, p, H, j, I int32
	var J, k, f, K, L, q, N, l, O, P, g, Q, R, r, S, n int32
	var T, U, V, W, s, t, u, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var v, ag, ah, w, ai, aj, ak, al, x, y, z int32
	var am, c, an int64
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == h {
		i = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A&2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B&1 != 0 {
		goto d
	}
	i = d
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6466(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		j = h
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F&2 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G&1 != 0 {
		goto f
	}
	j = e
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn6466(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == k {
		l = k
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if K&2 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if L&1 != 0 {
		goto h
	}
	l = f
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn6466(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		n = k
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Q&2 == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if R&1 != 0 {
		goto j
	}
	n = g
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn6466(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	am = *(*int64)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = am
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11710(m, V, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	u = Fn6268(m, t, s)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if u != 0 {
		goto k
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6468(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn6468(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn6468(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn6468(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11710(m, ag, 8986334, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	w = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	x = v
	y = 3
	z = 40
m:
	*(*int32)(unsafe.Add(a, uint32(z+l0))) = y
	m.StepsLeft = b
	return x
k:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = an
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	x = 1
	y = al
	z = 52
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto k
d:
	m.StepsLeft = b - 1
	o = Fn6470(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	i = o
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	p = Fn6470(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	j = p
	goto e
h:
	m.StepsLeft = b - 1
	q = Fn6470(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	l = q
	goto g
j:
	m.StepsLeft = b - 1
	r = Fn6470(m, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if r != 0 {
		n = r
		goto i
	}
	goto b
	goto b
}
func Fn7369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, X, p, Y, B, C, Z, D, q, E, aa, F, G, r, s int32
	var ab, ac, ad, ae, af, k, H, t, I, ag, J, K, f, ah, L, N int32
	var O, ai, u, g, v, w, aj, ak, al, d, am, an, P, ao, ap, aq int32
	var Q, ar, as, at, h, au, av, R, S, aw, ax, ay, az, aA, l, x int32
	var T, aB, aC, y, i, j, aD, n, e, aE, aF, aG, aH, aI, U, aJ int32
	var z, aK, aL, A, aM, V, aN, aO, aP, aQ, o int32
	_ = ax
	W = m.G0
	c = W - 16
	m.G0 = c
	if l0 == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = X
l:
	if l0 == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = Y
n:
	m.StepsLeft = b - 1
	C = Fn7352(m, p)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto c
	}
	q = l1
	E = D
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aa = Fn17663(m, 8657827, E)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto p
	}
	F = q + 20
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		q = F
		E = G
		goto o
	}
c:
	r = 0
q:
	if r != 0 {
		goto r
	}
s:
	k = 0
	if base.B2i32(l1 == k)|0 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto d
	}
	t = l1
	I = H
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ag = Fn17663(m, 8700649, I)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto u
	}
	J = t + 20
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		t = J
		I = K
		goto t
	}
d:
	f = 0
v:
	if f == 0 {
		o = k
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ah != 5 {
		o = k
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if O == 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	u = ai
x:
	if 0 < u {
		goto y
	}
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	h = Fn8226(m, ar, as, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if C == av {
		l = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R != 0 {
		goto A
	}
	S = 135
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	aw = *(*int32)(unsafe.Add(a, uint32(p)+56))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, B, N, L, 3213, c+4)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = h
	j = az
C:
	if j == 0 {
		goto D
	}
	n = 0
	if base.B2i32(i == n)|base.B2i32(j == n) != 0 {
		z = n
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn8192(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if e == 0 {
		z = n
		goto g
	}
	m.StepsLeft = b - 1
	aF = Fn8188(m, e, i)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8401019)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 786691, U, U)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = e
g:
	m.StepsLeft = b - 1
	Fn8196(m, z)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	A = 0
F:
	if A != 0 {
		V = A
		goto G
	}
	m.StepsLeft = b - 1
	Fn8230(m, i, j)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
H:
	V = 0
G:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(aN))) = V
	m.StepsLeft = b - 1
	Fn8224(m, i)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
e:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	o = base.B2i32(aQ != 0)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
k:
	p = 0
	goto l
m:
	B = 0
	goto n
a:
	m.StepsLeft = b
	return 0
p:
	r = q
	goto q
r:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	m.StepsLeft = b - 1
	ab = Fn6692(m, r, c+4, s)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		o = s
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	Fn11710(m, ad, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = af
	goto s
u:
	f = t
	goto v
f:
	x = 0
	if l == x {
		y = x
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if T == 0 {
		y = x
		goto h
	}
	m.StepsLeft = b - 1
	aB = m.T0[T].(func(*base.Module, int32, int32) int32)(m, N, L)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	y = aB
h:
	i = l
	j = y
	goto C
I:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA + 1
	if d == 0 {
		goto e
	}
	l = d
	goto f
w:
	u = -1
	goto x
y:
	g = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = 0
	if base.B2i32(v == w)|base.B2i32(g < w) != 0 {
		d = w
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if aj <= g {
		d = 0
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak+g<<2)))
	d = al
i:
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if C != am {
		goto j
	}
	if d != 0 {
		goto K
	}
	P = 0
L:
	if P == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	ap = Fn8227(m, d, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto I
	}
j:
	Q = g + 1
	if u != Q {
		g = Q
		goto J
	}
	goto z
K:
	an = *(*int32)(unsafe.Add(a, uint32(d)+84))
	P = base.B2i32(an != 0)
	goto L
A:
	S = R
	goto B
D:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(aD)+52)) = 1
	goto H
E:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = j
	m.StepsLeft = b - 1
	Fn6841(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = e
	goto F
}
func Fn7624(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, C, aa, aI, o, ab, aJ, k, D, E, aK, aL, aM, h, aN int32
	var p, aO, ac, aP, aQ, ad, ae, F, af, G, H, aR, aS, aT, I, ag int32
	var aU, aV, aW, c, q, ah, aX, J, e, r, aY, ai, s, K, t, aZ int32
	var aj, u, L, v, a0, N, w, O, x, a1, ak, al, f, g, l, am int32
	var a2, y, P, a3, an, ao, ap, aq, Q, ar, R, i, j, z, as, a4 int32
	var at, au, av, n, a5, aw, ax, a6, a7, S, ay, az, T, U, a8, a9 int32
	var ba, V, aA, aB, bb, bc, bd, W, be, aC, bf, bg, aD, aE, aF, X int32
	var Y, bh, bi, bj, Z, aG, aH, bk, bl, bm, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if C == 0 {
		goto d
	}
	aa = d + 52
	if C == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	o = aI
o:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ab != 0 {
		goto p
	}
q:
	if 0 < o {
		goto r
	}
	if o == 0 {
		goto d
	}
s:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = F
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af == F {
		goto t
	}
	ag = af
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 62
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ag
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		A = F
		goto e
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ah = -2
	if c == 0 {
		S = ah
		goto g
	}
	if q == 0 {
		goto v
	}
	J = 1
	if q == J {
		goto w
	}
	e = q - J
x:
	r = 0
	if base.B2i32(c&3 == r)|base.B2i32(e == r) == r {
		goto y
	}
	f = c
	g = e
	l = base.B2i32(e != r)
c:
	if l == 0 {
		goto h
	}
	am = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(am == a2)|base.B2i32(uint32(g) < 4) == am {
		goto z
	}
	ar = f
	R = g
A:
	if R == 0 {
		goto h
	}
	i = ar
	j = R
b:
	z = i
	as = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 0 == a4 {
		goto C
	}
	at = 1
	au = as - at
	if au != 0 {
		z = z + at
		as = au
		goto B
	}
h:
	av = 0
D:
	if av != 0 {
		S = ah
		goto g
	}
	n = q
E:
	if 2 <= uint32(n) {
		goto F
	}
	aw = n
G:
	ax = 0
	m.StepsLeft = b - 1
	a6 = Fn8457(m, B, c, aw, ax, 1, ax)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = a6
g:
	if 0 < S {
		goto f
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if az == ay {
		goto H
	}
	aA = az
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 63
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aA
	aB = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, aB, l0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		A = aB
		goto e
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if W == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if W == 0 {
		aD = -2
		goto J
	}
	aC = 0
	m.StepsLeft = b - 1
	bf = Fn8457(m, B, W, be, aC, 7, aC)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aD = bf
J:
	if 0 < aD {
		goto i
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aF == aE {
		goto K
	}
	aG = aF
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aG
	aH = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, aH, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		A = aH
		goto e
	}
i:
	A = 1
e:
	m.StepsLeft = b
	return A
n:
	o = -1
	goto o
p:
	m.StepsLeft = b - 1
	Fn11710(m, ab, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		*(*int32)(unsafe.Add(a, uint32(aa))) = 0
		goto q
	}
a:
	m.StepsLeft = b
	return 0
r:
	k = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+44))
	E = 0
	if base.B2i32(D == E)|base.B2i32(k < E) != 0 {
		h = E
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK <= k {
		h = 0
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+k<<2)))
	h = aM
j:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if h != 0 {
		goto N
	}
	ad = -2
O:
	if 0 < ad {
		goto d
	}
	ae = k + 1
	if ae != o {
		k = ae
		goto M
	}
	goto s
N:
	m.StepsLeft = b - 1
	p = Fn17670(m, h)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(p) {
		goto P
	}
	ac = p
Q:
	m.StepsLeft = b - 1
	aP = Fn8457(m, B, h, ac, aN, 2, aa)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ad = aP
	goto O
P:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h+p-1))))
	ac = p - base.B2i32(aO == 0)
	goto Q
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = 0
	if base.B2i32(G == H)|0 != 0 {
		I = H
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if aR <= H {
		I = 0
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+0)))
	I = aT
k:
	ag = I
	goto u
v:
	m.StepsLeft = b - 1
	aX = Fn17670(m, c)
	a = m.M
	b = m.StepsLeft
	n = aX
	goto E
w:
	e = J
	goto x
y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY == 0 {
		goto R
	}
	ai = 1
	s = e - ai
	K = 0
	t = c + ai
	if base.B2i32(t&3 == K)|base.B2i32(s == K) != 0 {
		f = t
		g = s
		l = base.B2i32(s != K)
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aZ == 0 {
		i = t
		j = s
		goto b
	}
	aj = 2
	u = e - aj
	L = 0
	v = c + aj
	if base.B2i32(v&3 == L)|base.B2i32(u == L) != 0 {
		f = v
		g = u
		l = base.B2i32(u != L)
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a0 == 0 {
		i = v
		j = u
		goto b
	}
	N = 3
	w = e - N
	O = 0
	x = c + N
	if base.B2i32(x&N == O)|base.B2i32(w == O) != 0 {
		f = x
		g = w
		l = base.B2i32(w != O)
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a1 == 0 {
		i = x
		j = w
		goto b
	}
	ak = 4
	al = e - ak
	f = c + ak
	g = al
	l = base.B2i32(al != 0)
	goto c
R:
	i = c
	j = e
	goto b
z:
	y = f
	P = g
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	an = a3 ^ 0
	ao = -2139062144
	if (16843008-an|an)&ao != ao {
		i = y
		j = P
		goto b
	}
	ap = 4
	aq = y + ap
	Q = P - ap
	if 3 < uint32(Q) {
		y = aq
		P = Q
		goto S
	}
	ar = aq
	R = Q
	goto A
C:
	av = z
	goto D
F:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+c-1))))
	aw = n - base.B2i32(a5 == 0)
	goto G
H:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	U = 0
	if base.B2i32(T == U)|0 != 0 {
		V = U
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a8 <= U {
		V = 0
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+0)))
	V = ba
l:
	aA = V
	goto I
K:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Y = 0
	if base.B2i32(X == Y)|0 != 0 {
		Z = Y
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	if bh <= Y {
		Z = 0
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+0)))
	Z = bj
m:
	aG = Z
	goto L
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, F, c, G, q, r, s, h, H, I, k, J, K, L, f, t int32
	var N, u, e, i, O, P, l, n, Q, R, S, j, T, U, V, W int32
	var X, Y, Z, aa, g, v, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, w, o, am, an, ao, ap, aq, ar, x, as, at, y, z, A, au int32
	var B, av, aw, ax, ay, az, aA, aB, C, D, aC, E, d int32
	p = 0
	F = m.G0
	c = F - 80
	m.G0 = c
	if l1 == p {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = G
g:
	if q <= 0 {
		d = 1
		goto b
	}
	r = l3 + 8
	s = l3 + 4
	h = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 8986334
	m.StepsLeft = a - 1
	H = Fn6312(m, l2, 8977401, c - -64)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto i
	}
	k = 0
	if base.B2i32(l1 == k)|base.B2i32(h < k) != 0 {
		f = k
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	if J <= h {
		f = 0
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(b, uint32(K+h<<2)))
	f = L
d:
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	if t == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(b, uint32(t)))
	u = N
k:
	if 0 < u {
		goto l
	}
m:
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8986334
	m.StepsLeft = a - 1
	av = Fn6312(m, l2, 8943986, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	ay = Fn7452(m, l2, ax)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		goto o
	}
	m.StepsLeft = a - 1
	aA = Fn6300(m, l2, 8986308)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		d = 0
		goto b
	}
	C = 1
	D = h + C
	if l1 == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l1)))
	E = aC
q:
	if D < E {
		h = D
		goto h
	}
	d = C
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return d
f:
	q = -1
	goto g
a:
	m.StepsLeft = a
	return 0
i:
	d = 0
	goto b
j:
	u = -1
	goto k
l:
	e = 0
	i = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8986334
	m.StepsLeft = a - 1
	O = Fn6312(m, l2, 8977347, c+48)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	n = 0
	if base.B2i32(l == n)|base.B2i32(i < n) != 0 {
		j = n
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l)))
	if Q <= i {
		j = 0
		goto e
	}
	R = *(*int32)(unsafe.Add(b, uint32(l)+4))
	S = *(*int32)(unsafe.Add(b, uint32(R+i<<2)))
	j = S
e:
	T = *(*int32)(unsafe.Add(b, uint32(j)))
	switch T {
	case 0:
		goto s
	case 1:
		goto t
	default:
		d = e
		goto b
	}
u:
	goto m
c:
	z = i + 1
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	if A == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(b, uint32(A)))
	B = au
w:
	if z < B {
		i = z
		goto r
	}
	goto u
t:
	g = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	v = Fn7440(m, g)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn6538(m, v)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8986334
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = r
	m.StepsLeft = a - 1
	ae = Fn6312(m, l2, 8943498, c+32)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	ag = Fn6515(m, l2, v)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn6300(m, l2, 8986308)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai <= 0 {
		d = e
		goto b
	}
	if g == 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	al = Fn6235(m, ak)
	b = m.M
	a = m.StepsLeft
	w = al
y:
	if w <= 0 {
		goto c
	}
	o = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	am = Fn7441(m, g, o)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn6853(m, l2, ac, am, l3+12)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	aq = Fn6300(m, l2, 8986308)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < aq {
		goto A
	}
	d = e
	goto b
s:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8986334
	m.StepsLeft = a - 1
	U = Fn6312(m, l2, 8944474, c+16)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		d = e
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	X = Fn6515(m, l2, W)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Z = Fn6300(m, l2, 8986308)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		d = e
		goto b
	}
	goto c
x:
	w = 0
	goto y
A:
	x = o + 1
	if g == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	at = Fn6235(m, as)
	b = m.M
	a = m.StepsLeft
	y = at
C:
	if y <= x {
		goto c
	}
	o = x
	goto z
B:
	y = 0
	goto C
v:
	B = -1
	goto w
n:
	d = 0
	goto b
o:
	d = 0
	goto b
p:
	E = -1
	goto q
}
func Fn7979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, c, x, U, y, V, W, n, X, o, p, Y, Z, aa, f, z int32
	var ab, A, d, B, C, q, D, E, ac, ad, ae, af, F, ag, ah, e int32
	var G, ai, r, g, H, aj, h, ak, al, am, an, s, ao, ap, aq, I int32
	var ar, as, at, au, J, av, aw, ax, ay, K, az, aA, i, t, L, aB int32
	var aC, aD, aE, u, aF, aG, aH, N, aI, aJ, aK, aL, O, aM, P, aN int32
	var Q, aO, aP, v, w, aQ, aR, aS, aT, R, S, j, k, l, aU, aV int32
	_, _, _, _, _, _, _ = ad, ak, as, az, aB, aJ, aO
	T = m.G0
	c = T - 96
	m.G0 = c
	m.StepsLeft = a - 1
	x = Fn6538(m, l0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
j:
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn6514(m, c+16, 80, l0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, F, 8410295)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 16
	m.StepsLeft = a - 1
	Fn11704(m, 6, 121, 8502977, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	R = F
m:
	S = 0
	j = R
	k = S
	l = S
b:
	m.StepsLeft = a - 1
	Fn8499(m, j)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8395(m, k)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.G0 = c + 96
	m.StepsLeft = a
	return l
c:
	G = *(*int32)(unsafe.Add(b, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(b, uint32(e)+16))
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	g = *(*int32)(unsafe.Add(b, uint32(e)+8))
	H = 0
	if l1 == H {
		h = H
		goto d
	}
	if l2 != -1 {
		h = l2
		goto d
	}
	m.StepsLeft = a - 1
	aj = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	h = aj
d:
	if g != -1 {
		goto n
	}
	i = 0
	t = 0
o:
	if r == -1 {
		goto p
	}
	m.StepsLeft = a - 1
	aB = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn6530(m, r)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn8417(m, l6, aD, l7)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if u != 0 {
		Q = u
		goto e
	}
	m.StepsLeft = a - 1
	aG = Fn6530(m, r)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn7988(m, aG)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if N != 0 {
		Q = N
		goto e
	}
	m.StepsLeft = a - 1
	aJ = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, O, 8410295)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = a - 1
	Fn11704(m, 6, 161, P, P)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		j = i
		k = O
		l = 0
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	y = *(*int32)(unsafe.Add(b, _consts[30]))
	if y != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	z = Fn6540(m, c+16, 12997856, 34, 24, 3784)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto c
	}
	goto j
q:
	m.StepsLeft = a - 1
	Fn6238(m, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	n = Fn6228(m, W, c+16)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[30]))
	p = 0
	if base.B2i32(o == p)|base.B2i32(n < p) != 0 {
		f = p
		goto f
	}
	Y = *(*int32)(unsafe.Add(b, uint32(o)))
	if Y <= n {
		f = 0
		goto f
	}
	Z = *(*int32)(unsafe.Add(b, uint32(o)+4))
	aa = *(*int32)(unsafe.Add(b, uint32(Z+n<<2)))
	f = aa
f:
	if f != 0 {
		e = f
		goto c
	}
	goto r
k:
	A = c + 16
	d = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A + d
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[31]))))
	if C == 0 {
		goto t
	}
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(C)
	q = d + 1
	if 79 != q {
		d = q
		goto s
	}
	D = A + q
	E = d + 8807105
u:
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(ac)
	m.StepsLeft = a - 1
	ad = Fn17670(m, E)
	b = m.M
	a = m.StepsLeft
	goto l
t:
	D = B
	E = 8807104 + d
	goto u
n:
	m.StepsLeft = a - 1
	ak = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn6530(m, g)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn8524(m, l6, am, l7)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if s != 0 {
		K = s
		goto g
	}
	m.StepsLeft = a - 1
	ap = Fn6530(m, g)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn7985(m, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if I != 0 {
		K = I
		goto g
	}
	m.StepsLeft = a - 1
	as = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, J, 8410295)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aw = Fn6530(m, g)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11704(m, 6, 160, aw, 0)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = J
	goto m
g:
	m.StepsLeft = a - 1
	az = Fn6281(m)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = s
	t = K
	goto o
h:
	if G != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	aS = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, h, l3, t, v, l5)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	j = i
	k = w
	l = aS
	goto b
p:
	L = 0
	v = L
	w = L
	goto h
e:
	m.StepsLeft = a - 1
	aO = Fn6281(m)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	v = Q
	w = u
	goto h
v:
	m.StepsLeft = a - 1
	aQ = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, h, l3, t, v, l5, l6, l7)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = i
	k = w
	l = aQ
	goto b
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, L, x, N, O, y, j, P, p, Q, z, c, A, R, S int32
	var T, U, V, W, X, Y, B, Z, C, q, aa, k, ab, D, r, ac int32
	var ad, ae, af, E, g, ag, ah, ai, aj, ak, al, am, f, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var F, aG, G, s, aH, l, aI, H, t, aJ, aK, aL, aM, I, h, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, e, J, u, n int32
	var o, v, w, a0, i int32
	d = 0
	if l0 == d {
		i = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)+144))
	if N == 0 {
		i = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+148))
	if O == 0 {
		i = d
		goto c
	}
n:
	if l2 != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	j = Fn8376(m, l1, l0, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		u = d
		n = d
		o = 0
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	m.StepsLeft = b - 1
	Fn8375(m, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	if p == z {
		u = d
		n = d
		o = z
		goto d
	}
	c = p
	A = p
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aX = Fn6842(m, l0, c, 135)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = aX
b:
	J = e
s:
	u = c
	n = J
	o = A
d:
	if l2 == 0 {
		w = o
		goto e
	}
	if n != 0 {
		goto t
	}
	v = 0
u:
	if v == 0 {
		w = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = 0
e:
	m.StepsLeft = b - 1
	Fn8224(m, w)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	i = n
c:
	m.StepsLeft = b
	return i
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if L != 0 {
		goto n
	}
	i = d
	goto c
o:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if y != 0 {
		c = y
		A = d
		goto q
	}
	goto p
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	Fn8230(m, c, f)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = d
	goto b
f:
	J = f
	goto s
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)+144))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if U == W {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aj = Fn6530(m, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn8227(m, c, aj)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn8229(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+148))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, ao, l1, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if base.B2i32(av == 1) == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+144))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ay == aA {
		goto g
	}
	m.StepsLeft = b - 1
	aB = Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn8230(m, c, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8224(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = d
	goto b
w:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(Y == 1) == 0 {
		e = d
		goto b
	}
	B = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	C = Fn6235(m, Z)
	a = m.M
	b = m.StepsLeft
	if B < C {
		goto y
	}
z:
	g = 0
h:
	if g == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if ag != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
		e = ah
		goto b
	}
A:
	goto x
y:
	q = B
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	k = Fn6236(m, aa, q)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = 135
	if ab&D != D {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == r {
		g = k
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ac != ad {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ae == af {
		g = k
		goto h
	}
i:
	E = q + 1
	if C != E {
		q = E
		goto B
	}
	goto z
g:
	m.StepsLeft = b - 1
	Fn8224(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	G = Fn6235(m, aG)
	a = m.M
	b = m.StepsLeft
	if F < G {
		goto C
	}
D:
	h = 0
j:
	if h == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn8230(m, c, f)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = aO
	goto b
k:
	m.StepsLeft = b - 1
	aQ = Fn6844(m, l0, c, f, 135)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+144))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aV
	goto f
C:
	s = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	l = Fn6236(m, aH, s)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = 135
	if aI&H != H {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == t {
		h = l
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aJ != aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aL == aM {
		h = l
		goto j
	}
l:
	I = s + 1
	if G != I {
		s = I
		goto F
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn8230(m, c, f)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = d
	goto b
t:
	v = u
	goto u
}
func Fn8410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, e, I, i, J, j, K, L, N, O, k, P, l, Q, R int32
	var S, n, T, o, U, f, h, V, p, g, q, r, W, s, X, Y int32
	var t, u, Z, aa, ab, v, ac, w, ad, ae, af, ag, ah, x, ai, aj int32
	var y, z, A, ak, al, am, an, ao, ap, aq, ar, B, C, as, at, au int32
	var av, D, aw, ax, ay, az, E, aA, F, aB, d int32
	var G, aC, aD int64
	_ = as
	H = m.G0
	c = H - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if L != 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = 1
	z = int32(uint32(aj)>>(uint(y)%32)) & y
h:
	A = 0
	if base.B2i32(z == A)|base.B2i32(l2 < A) != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, l2, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if C != 0 {
		goto i
	}
	D = B
j:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+44))
	m.StepsLeft = b - 1
	Fn6378(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = aq
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, i, 8813691)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 218, j, j)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		d = i
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if N == 0 {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if R&8 != 0 {
		goto l
	}
	f = c + 32
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8583726
	h = c + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	G = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(h))) = G
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = V
	aC = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aD
	p = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(q != 256)&base.B2i32(q != 128) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if r == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	s = *(*int32)(unsafe.Add(a, uint32(W)+136))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	X = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = X
m:
	if v < 0 {
		x = p
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = ac
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+76))
	af = *(*int32)(unsafe.Add(a, uint32(w)+84))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, l1, c+76, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = ag
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai | 2048
	d = x
	goto b
k:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, k, 8813691)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 188, l, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = k
	goto b
l:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, n, 8813691)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 188, o, o)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = n
	goto b
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if u == 0 {
		w = t
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aa = m.T0[u].(func(*base.Module, int32, int32) int32)(m, Z, c+32)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = aa
	goto m
d:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, E, 8813691)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 178, F, F)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = E
	goto b
g:
	z = 0
	goto h
i:
	m.StepsLeft = b - 1
	as = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au | 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = av
	goto j
}
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, L, c, N, O, P, Q, R, S, k, p, l, q, e, T, n int32
	var i, r, s, t, g, U, V, W, X, Y, u, Z, aa, v, ab, w int32
	var ac, x, ad, ae, af, y, ag, z, ah, A, B, o, j, f, C, ai int32
	var D, aj, E, ak, al, am, an, ao, F, ap, G, aq, ar, as, H, at int32
	var I, J, au, av, aw, K, d int32
	h = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+780)))
	if N&1 == h {
		d = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	switch O {
	case 0, 3:
		d = h
		goto b
	case 1:
		goto d
	default:
	}
e:
	if l5 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	if l1 != 0 {
		goto g
	}
	k = 4289
h:
	if l1 != 0 {
		goto i
	}
	p = 828
j:
	l = l0 + p
	if l1 != 0 {
		goto k
	}
	q = 792
l:
	e = l0 + q
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T == 0 {
		goto m
	}
	n = c + 12
	i = c + 8
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 16 - s
	if uint32(r) < uint32(t) {
		goto n
	}
	g = t
o:
	if g != 0 {
		goto p
	}
q:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V - g
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W + g
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X + g
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	u = Y & -16
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z != 16 {
		o = l1
		j = 0
		f = u
		goto c
	}
	if uint32(l3) <= 15 {
		goto r
	}
	x = 16
	m.StepsLeft = b - 1
	ad = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, l1, x)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if l1 != 0 {
		goto t
	}
	B = A
u:
	o = B
	j = x
	f = u
c:
	if f != 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = at
	J = j
w:
	if I != 0 {
		goto x
	}
	K = 1
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	d = K
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	m.StepsLeft = b - 1
	R = Fn8985(m, l0+624, l0+32, P, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 1 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 2
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = 1
	goto b
g:
	k = 4288
	goto h
i:
	p = 812
	goto j
k:
	q = 788
	goto l
m:
	o = l1
	j = 0
	f = l5 & -16
	goto c
n:
	g = r
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, l+s, U, g)
	goto q
r:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, v, 8601306)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 106, w, w)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = v
	goto b
s:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, y, 8601306)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 102, z, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = y
	goto b
t:
	B = l1 + 16
	goto u
v:
	C = j + f
	if uint32(l3) < uint32(C) {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	am = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, al, o, f)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar + f
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = as - f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	I = H
	J = C
	goto w
z:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, D, 8601306)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 106, E, E)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = D
	goto b
A:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, F, 8601306)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 102, G, G)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = F
	goto b
x:
	m.StepsLeft = b - 1
	au = Fn8857(m, l, e, 16, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
		K = base.B2i32(aw == 0)
		goto y
	}
	d = 0
	goto b
}
func Fn9663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, K, L, l, N, O, u, P, e, Q, R, v, S, f, T, U int32
	var w, V, W, X, x, Y, n, o, y, z, p, Z, aa, c, ab, ac int32
	var ad, A, B, g, d, ae, h, af, ag, C, D, ah, ai, aj, E, F int32
	var ak, al, am, G, H, an, ao, ap, q, r, i, s, I, aq, ar, as int32
	var t, J, at, au, av, j, aw int32
	k = 0
	m.StepsLeft = a - 1
	K = Fn9664(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		j = k
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if y != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	au = Fn9665(m, l, e, o, n, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = au
b:
	m.StepsLeft = a
	return j
h:
	m.StepsLeft = a - 1
	Fn11712(m, c, l2, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637268)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 129, u, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637268)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 132, v, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637268)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 140, w, w)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637268)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 105, x, x)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	z = 1
	p = int32(uint32(o+z) >> (uint(z) % 32))
	m.StepsLeft = a - 1
	Z = Fn9665(m, l, e, p, n, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11706(m, l2, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if c == 0 {
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	ac = Fn9665(m, y, e+o-p, p, n, f, c, l2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto h
	}
	A = l2 & 3
	B = 0
	if 4 <= uint32(l2) {
		goto i
	}
	r = B
j:
	i = l1 + r
	s = r + c
	I = A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	as = aq ^ ar
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(as)
	t = 1
	J = I - t
	if J != 0 {
		i = i + t
		s = s + t
		I = J
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn11712(m, c, l2, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
i:
	g = B
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = l1 + g
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	h = g + c
	af = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ag)
	C = 1
	D = d + C
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(h+C))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(aj)
	E = 2
	F = d + E
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(h+E))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(am)
	G = 3
	H = d + G
	an = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(h+G))))
	ap = an ^ ao
	*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(ap)
	q = g + 4
	if l2&-4 != q {
		g = q
		goto m
	}
	if A == 0 {
		goto l
	}
	r = q
	goto j
}
func Fn9857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aL, K, l, L, aM, N, O, f, aN, n, g, o, aO, p, aP int32
	var P, Q, aQ, R, h, q, aR, r, aS, S, T, aT, U, i, s, aU int32
	var t, aV, V, W, aW, X, u, Y, aX, aY, Z, aZ, aa, v, ab, a0 int32
	var ac, ad, w, a1, a2, ae, x, af, a3, ag, ah, y, a4, a5, ai, z int32
	var aj, a6, ak, al, A, a7, a8, am, B, an, a9, ao, ap, e, ba, aq int32
	var C, bb, bc, bd, ar, as, be, D, at, E, au, bf, av, aw, F, bg int32
	var bh, ax, G, ay, bi, az, aA, H, bj, bk, aB, I, aC, bl, aD, aE int32
	var j, bm, bn, bo, bp, aF, bq, aG, J, aH, br, aI, aJ, k, bs, bt int32
	var bu, bv, aK, bw, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aL == 0 {
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	if K == 0 {
		goto d
	}
	l = l1
	L = K
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aM = Fn17663(m, 8662809, L)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		goto q
	}
	N = l + 20
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != 0 {
		l = N
		L = O
		goto p
	}
d:
	f = 0
r:
	if f != 0 {
		goto s
	}
t:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aa == 0 {
		goto e
	}
	v = l1
	ab = aa
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a0 = Fn17663(m, 8409583, ab)
	b = m.M
	a = m.StepsLeft
	if a0 == 0 {
		goto v
	}
	ac = v + 20
	ad = *(*int32)(unsafe.Add(b, uint32(ac)))
	if ad != 0 {
		v = ac
		ab = ad
		goto u
	}
e:
	w = 0
w:
	if w != 0 {
		goto x
	}
y:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ae == 0 {
		goto f
	}
	x = l1
	af = ae
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a3 = Fn17663(m, 8526935, af)
	b = m.M
	a = m.StepsLeft
	if a3 == 0 {
		goto A
	}
	ag = x + 20
	ah = *(*int32)(unsafe.Add(b, uint32(ag)))
	if ah != 0 {
		x = ag
		af = ah
		goto z
	}
f:
	y = 0
B:
	if y != 0 {
		goto C
	}
D:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ai == 0 {
		goto g
	}
	z = l1
	aj = ai
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a6 = Fn17663(m, 8409576, aj)
	b = m.M
	a = m.StepsLeft
	if a6 == 0 {
		goto F
	}
	ak = z + 20
	al = *(*int32)(unsafe.Add(b, uint32(ak)))
	if al != 0 {
		z = ak
		aj = al
		goto E
	}
g:
	A = 0
G:
	if A != 0 {
		goto H
	}
I:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(b, uint32(l1)))
	if am == 0 {
		goto h
	}
	B = l1
	an = am
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a9 = Fn17663(m, 8743739, an)
	b = m.M
	a = m.StepsLeft
	if a9 == 0 {
		goto K
	}
	ao = B + 20
	ap = *(*int32)(unsafe.Add(b, uint32(ao)))
	if ap != 0 {
		B = ao
		an = ap
		goto J
	}
h:
	e = 0
L:
	if e != 0 {
		goto M
	}
N:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)))
	if at == 0 {
		goto i
	}
	E = l1
	au = at
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bf = Fn17663(m, 8466653, au)
	b = m.M
	a = m.StepsLeft
	if bf == 0 {
		goto P
	}
	av = E + 20
	aw = *(*int32)(unsafe.Add(b, uint32(av)))
	if aw != 0 {
		E = av
		au = aw
		goto O
	}
i:
	F = 0
Q:
	if F != 0 {
		goto R
	}
S:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ax == 0 {
		goto j
	}
	G = l1
	ay = ax
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bi = Fn17663(m, 8466647, ay)
	b = m.M
	a = m.StepsLeft
	if bi == 0 {
		goto U
	}
	az = G + 20
	aA = *(*int32)(unsafe.Add(b, uint32(az)))
	if aA != 0 {
		G = az
		ay = aA
		goto T
	}
j:
	H = 0
V:
	if H != 0 {
		goto W
	}
X:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aB == 0 {
		goto k
	}
	I = l1
	aC = aB
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bl = Fn17663(m, 8426038, aC)
	b = m.M
	a = m.StepsLeft
	if bl == 0 {
		goto Z
	}
	aD = I + 20
	aE = *(*int32)(unsafe.Add(b, uint32(aD)))
	if aE != 0 {
		I = aD
		aC = aE
		goto Y
	}
k:
	j = 0
aa:
	if j != 0 {
		goto ab
	}
ac:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aG == 0 {
		goto l
	}
	J = l1
	aH = aG
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	br = Fn17663(m, 8496297, aH)
	b = m.M
	a = m.StepsLeft
	if br == 0 {
		goto ae
	}
	aI = J + 20
	aJ = *(*int32)(unsafe.Add(b, uint32(aI)))
	if aJ != 0 {
		J = aI
		aH = aJ
		goto ad
	}
l:
	k = 0
af:
	if k == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if bs != 4 {
		d = c
		goto b
	}
	bt = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn11710(m, bt, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	aK = Fn6265(m, bv)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = aK
	if aK == 0 {
		d = c
		goto b
	}
c:
	d = 1
b:
	m.StepsLeft = a
	return d
q:
	f = l
	goto r
s:
	aN = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if aN != 4 {
		goto m
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)+8))
	g = 8443218
	o = n
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	p = Fn6252(m, aO)
	b = m.M
	a = m.StepsLeft
	aP = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	P = Fn6252(m, aP)
	b = m.M
	a = m.StepsLeft
	if p != P {
		R = P
		goto ah
	}
	Q = 1
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if aQ != 0 {
		g = g + Q
		o = o + Q
		goto ag
	}
	R = p
ah:
	if p-R == 0 {
		u = 13060144
		goto n
	}
	h = 8864067
	q = n
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	r = Fn6252(m, aR)
	b = m.M
	a = m.StepsLeft
	aS = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	S = Fn6252(m, aS)
	b = m.M
	a = m.StepsLeft
	if r != S {
		U = S
		goto aj
	}
	T = 1
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if aT != 0 {
		h = h + T
		q = q + T
		goto ai
	}
	U = r
aj:
	if r-U == 0 {
		u = 13060152
		goto n
	}
	i = 8874218
	s = n
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	t = Fn6252(m, aU)
	b = m.M
	a = m.StepsLeft
	aV = int32(*(*int8)(unsafe.Add(b, uint32(s))))
	m.StepsLeft = a - 1
	V = Fn6252(m, aV)
	b = m.M
	a = m.StepsLeft
	if t != V {
		X = V
		goto al
	}
	W = 1
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aW != 0 {
		i = i + W
		s = s + W
		goto ak
	}
	X = t
al:
	if t-X != 0 {
		goto m
	}
	u = 13060160
n:
	Y = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if Y != -1 {
		goto am
	}
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483525)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, Z, Z)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
am:
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = Y
	goto t
a:
	m.StepsLeft = a
	return 0
v:
	w = v
	goto w
x:
	m.StepsLeft = a - 1
	a1 = Fn6674(m, w, l0+28)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		d = c
		goto b
	}
	goto y
A:
	y = x
	goto B
C:
	m.StepsLeft = a - 1
	a4 = Fn6674(m, y, l0+36)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		d = c
		goto b
	}
	goto D
F:
	A = z
	goto G
H:
	m.StepsLeft = a - 1
	a7 = Fn6674(m, A, l0+40)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		d = c
		goto b
	}
	goto I
K:
	e = B
	goto L
M:
	ba = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if ba != 5 {
		d = c
		goto b
	}
	aq = *(*int32)(unsafe.Add(b, uint32(e)+8))
	C = *(*int32)(unsafe.Add(b, uint32(e)+12))
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11712(m, bb, bc, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = 0
	ar = 0
	if base.B2i32(aq == ar)|base.B2i32(C == ar) != 0 {
		D = 1
		goto o
	}
	m.StepsLeft = a - 1
	as = Fn6268(m, aq, C)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = as
	if as == 0 {
		D = 0
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = C
	D = 1
o:
	if D == 0 {
		d = c
		goto b
	}
	goto N
P:
	F = E
	goto Q
R:
	m.StepsLeft = a - 1
	bg = Fn6679(m, F, l0+12)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		d = c
		goto b
	}
	goto S
U:
	H = G
	goto V
W:
	m.StepsLeft = a - 1
	bj = Fn6679(m, H, l0+16)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		d = c
		goto b
	}
	goto X
Z:
	j = I
	goto aa
ab:
	bm = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if bm != 4 {
		d = c
		goto b
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn11710(m, bn, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	aF = Fn6265(m, bp)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = aF
	if aF == 0 {
		d = c
		goto b
	}
	goto ac
ae:
	k = J
	goto af
}
func Fn10675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aY, l, c, aZ, h, ab, ac, ad, ae, af, g, i, a0, a1, j int32
	var y, a2, z, A, ag, a3, ah, ai, aj, B, C, a4, D, ak, E, F int32
	var al, a5, G, d, a6, a7, a8, f, H, a9, ba, I, J, am, bb, an int32
	var ao, ap, K, L, bc, N, aq, o, e, bd, be, bf, ar, p, as, bg int32
	var bh, bi, bj, at, O, bk, au, P, av, bl, bm, bn, aw, q, ax, bo int32
	var bp, bq, br, ay, Q, bs, az, R, aA, bt, bu, bv, aB, r, aC, bw int32
	var bx, by, bz, aD, S, bA, aE, T, aF, bB, bC, bD, aG, s, aH, bE int32
	var bF, bG, bH, aI, U, bI, aJ, V, aK, bJ, bK, bL, aL, t, aM, bM int32
	var bN, bO, bP, aN, W, bQ, aO, X, aP, bR, bS, bT, aQ, u, aR, bU int32
	var bV, bW, bX, aS, Y, bY, aT, Z, aU, aV, bZ, b0, b1, b2, k, aW int32
	var n, aX, b3, aa int32
	var v, w int64
	_, _ = a0, a7
	x = 0
	aY = m.G0
	l = aY - 16
	m.G0 = l
	m.StepsLeft = b - 1
	c = Fn11707(m, 56, 8986334, x)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if c == 0 {
		aa = x
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1 + 240
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1 + 192
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1 + 144
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 48
	if l3 != 0 {
		goto o
	}
p:
	aa = c
e:
	m.G0 = l + 16
	m.StepsLeft = b
	return aa
a:
	m.StepsLeft = b
	return 0
o:
	ab = c + 40
	ac = c + 32
	ad = c + 24
	ae = c + 16
	af = c + 8
	g = l3
	i = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 8897252
	a1 = m.G0
	j = a1 - 32
	v = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	y = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if y == 0 {
		goto r
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if a2 != 0 {
		goto s
	}
	F = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = F + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+F))))
	if a5 == y {
		F = al
		goto t
	}
	G = al - 1
f:
	d = G + g
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a6 != 0 {
		goto u
	}
	if i != 0 {
		aX = i
		goto g
	}
	aV = 0
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, aV)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8535047)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 245, 8740722, l)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aa = aV
	goto e
v:
	m.StepsLeft = b - 1
	Fn17651(m, c, 6, 8, 5891)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+aX<<3))) = 0
	goto p
g:
	goto v
c:
	if n < 6 {
		g = d + e
		i = n
		goto q
	}
	aX = n
	goto g
b:
	aW = i + 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aW
	n = aW
	goto c
r:
	G = 0
	goto f
s:
	z = 8897253
	A = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = j + int32(uint32(A)>>3)&28
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = int32(int64(a3) | int64(ah<<(uint(A)%32)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ai != 0 {
		z = z + ah
		A = ai
		goto w
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj == 0 {
		E = g
		goto h
	}
	B = g
	C = aj
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(C)>>3)&28)))
	if int32(uint32(a4)>>(uint(C)%32))&1 == 0 {
		E = B
		goto h
	}
	D = B + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ak != 0 {
		B = D
		C = ak
		goto x
	}
	E = D
h:
	G = E - g
	goto f
u:
	a7 = 8897252
	a8 = m.G0
	f = a8 - 32
	m.G0 = f
	H = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if H != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	ba = Fn17662(m, d, base.I32_extend8_s(H))
	a = m.M
	b = m.StepsLeft
	o = ba
d:
	m.G0 = f + 32
	e = o - d
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bd <= 0 {
		goto A
	}
B:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bl <= 0 {
		goto C
	}
D:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bt <= 0 {
		goto E
	}
F:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bB <= 0 {
		goto G
	}
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bJ <= 0 {
		goto I
	}
J:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 < bR {
		n = i
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aQ = 0
	if e == aQ {
		goto K
	}
	u = aQ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = bT + u
	bU = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	m.StepsLeft = b - 1
	bV = Fn6252(m, bU)
	a = m.M
	b = m.StepsLeft
	bW = int32(*(*int8)(unsafe.Add(a, uint32(d+u))))
	m.StepsLeft = b - 1
	bX = Fn6252(m, bW)
	a = m.M
	b = m.StepsLeft
	aS = bV - bX
	if aS != 0 {
		Z = aS
		goto i
	}
	Y = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if bY == Y {
		Z = Y
		goto i
	}
	aT = u + 1
	if uint32(aT) < uint32(e) {
		u = aT
		goto L
	}
	Z = Y
i:
	aU = Z
M:
	if aU == 0 {
		k = ab
		goto b
	}
	n = i
	goto c
N:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	I = 8897253
	J = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = f + int32(uint32(J)>>3)&28
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = int32(int64(bb) | int64(an<<(uint(J)%32)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ao != 0 {
		I = I + an
		J = ao
		goto O
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap == 0 {
		o = d
		goto d
	}
	K = d
	L = ap
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(L)>>3)&28)))
	if int32(uint32(bc)>>(uint(L)%32))&1 != 0 {
		o = K
		goto d
	}
	N = K + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aq != 0 {
		K = N
		L = aq
		goto P
	}
	o = N
	goto d
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if a9 != 0 {
		goto N
	}
	goto z
A:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ar = 0
	if e == ar {
		goto Q
	}
	p = ar
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = bf + p
	bg = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	m.StepsLeft = b - 1
	bh = Fn6252(m, bg)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*int8)(unsafe.Add(a, uint32(d+p))))
	m.StepsLeft = b - 1
	bj = Fn6252(m, bi)
	a = m.M
	b = m.StepsLeft
	at = bh - bj
	if at != 0 {
		P = at
		goto j
	}
	O = 0
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bk == O {
		P = O
		goto j
	}
	au = p + 1
	if uint32(au) < uint32(e) {
		p = au
		goto R
	}
	P = O
j:
	av = P
S:
	if av == 0 {
		k = c
		goto b
	}
	goto B
Q:
	av = 0
	goto S
C:
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aw = 0
	if e == aw {
		goto T
	}
	q = aw
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = bn + q
	bo = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	m.StepsLeft = b - 1
	bp = Fn6252(m, bo)
	a = m.M
	b = m.StepsLeft
	bq = int32(*(*int8)(unsafe.Add(a, uint32(d+q))))
	m.StepsLeft = b - 1
	br = Fn6252(m, bq)
	a = m.M
	b = m.StepsLeft
	ay = bp - br
	if ay != 0 {
		R = ay
		goto k
	}
	Q = 0
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bs == Q {
		R = Q
		goto k
	}
	az = q + 1
	if uint32(az) < uint32(e) {
		q = az
		goto U
	}
	R = Q
k:
	aA = R
V:
	if aA == 0 {
		k = af
		goto b
	}
	goto D
T:
	aA = 0
	goto V
E:
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	aB = 0
	if e == aB {
		goto W
	}
	r = aB
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = bv + r
	bw = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	bx = Fn6252(m, bw)
	a = m.M
	b = m.StepsLeft
	by = int32(*(*int8)(unsafe.Add(a, uint32(d+r))))
	m.StepsLeft = b - 1
	bz = Fn6252(m, by)
	a = m.M
	b = m.StepsLeft
	aD = bx - bz
	if aD != 0 {
		T = aD
		goto l
	}
	S = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bA == S {
		T = S
		goto l
	}
	aE = r + 1
	if uint32(aE) < uint32(e) {
		r = aE
		goto X
	}
	T = S
l:
	aF = T
Y:
	if aF == 0 {
		k = ae
		goto b
	}
	goto F
W:
	aF = 0
	goto Y
G:
	bC = *(*int32)(unsafe.Add(a, uint32(ad)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aG = 0
	if e == aG {
		goto Z
	}
	s = aG
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = bD + s
	bE = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	m.StepsLeft = b - 1
	bF = Fn6252(m, bE)
	a = m.M
	b = m.StepsLeft
	bG = int32(*(*int8)(unsafe.Add(a, uint32(d+s))))
	m.StepsLeft = b - 1
	bH = Fn6252(m, bG)
	a = m.M
	b = m.StepsLeft
	aI = bF - bH
	if aI != 0 {
		V = aI
		goto m
	}
	U = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bI == U {
		V = U
		goto m
	}
	aJ = s + 1
	if uint32(aJ) < uint32(e) {
		s = aJ
		goto aa
	}
	V = U
m:
	aK = V
ab:
	if aK == 0 {
		k = ad
		goto b
	}
	goto H
Z:
	aK = 0
	goto ab
I:
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aL = 0
	if e == aL {
		goto ac
	}
	t = aL
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = bL + t
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	m.StepsLeft = b - 1
	bN = Fn6252(m, bM)
	a = m.M
	b = m.StepsLeft
	bO = int32(*(*int8)(unsafe.Add(a, uint32(d+t))))
	m.StepsLeft = b - 1
	bP = Fn6252(m, bO)
	a = m.M
	b = m.StepsLeft
	aN = bN - bP
	if aN != 0 {
		X = aN
		goto n
	}
	W = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bQ == W {
		X = W
		goto n
	}
	aO = t + 1
	if uint32(aO) < uint32(e) {
		t = aO
		goto ad
	}
	X = W
n:
	aP = X
ae:
	if aP == 0 {
		k = ac
		goto b
	}
	goto J
ac:
	aP = 0
	goto ae
K:
	aU = 0
	goto M
}
func Fn11074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, C, c, l, D, r, p, d, E, i, k, F, G, s, t, q int32
	var j, H, I, J, K, u, L, N, O, v, P, w, Q, R, n, S int32
	var o, x, y, T, U, V, z, W, X, Y, Z, aa, ab, ac, e, f int32
	var h, ad, ae, af, ag, ah, ai, aj, ak, A, al, B int32
	_, _ = J, ab
	g = 0
	C = m.G0
	c = C - 1088
	m.G0 = c
	m.StepsLeft = a - 1
	l = Fn11068(m, g, l1, g)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l < 0 {
		goto c
	}
	if l2 != 0 {
		goto f
	}
	r = 24
g:
	p = l + r
	m.StepsLeft = a - 1
	d = Fn11706(m, p, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+1084)) = d
	if d == 0 {
		goto c
	}
	i = -1
	m.StepsLeft = a - 1
	k = Fn8500(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		e = i
		f = g
		h = g
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(d))) = 2964713758
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = l
	if l2 != 0 {
		goto h
	}
	s = 0
i:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = base.B2i32(l2 != 0)
	if G == 6 {
		goto j
	}
	t = 2
k:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = t
	q = d + 24
	*(*int32)(unsafe.Add(b, uint32(c)+1084)) = q
	if l2 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	ab = Fn11068(m, c+1084, l1, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = p
	f = d
	h = g
b:
	m.StepsLeft = a - 1
	Fn8501(m, k)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8499(m, h)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
d:
	if e < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	ag = Fn6296(m, l0, f, e)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, f, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ag == e {
		B = e
		goto n
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410523)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 118, A, A)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	B = -1
n:
	m.G0 = c + 1088
	m.StepsLeft = a
	return B
a:
	m.StepsLeft = a
	return 0
f:
	r = 40
	goto g
h:
	s = 16
	goto i
j:
	t = 1
	goto k
l:
	j = 0
	m.StepsLeft = a - 1
	H = Fn8492(m, l4, q, 16, j)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		e = i
		f = j
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+1084)) = d + 40
	m.StepsLeft = a - 1
	J = Fn11068(m, c+1084, l1, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn7147(m, c+48, 1024, 1, l3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u <= 0 {
		goto o
	}
	w = 16
	m.StepsLeft = a - 1
	Q = Fn11072(m, c+w, q, w, c+48, u, l4, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		e = i
		f = j
		h = g
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn8524(m, l4, 8864207, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if n == 0 {
		e = i
		f = j
		h = g
		goto b
	}
	if l2 == 1 {
		goto p
	}
q:
	o = d + 48
	*(*int32)(unsafe.Add(b, uint32(c)+1084)) = o
	x = 0
	y = c + 16
	m.StepsLeft = a - 1
	T = Fn8515(m, k, n, x, y, x)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn6378(m, y, 20)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = c + 12
	m.StepsLeft = a - 1
	W = Fn8509(m, k, o, z, o, l-8)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Z = Fn8513(m, k, o+Y, z)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto r
	}
e:
	e = i
	f = j
	h = n
	goto b
o:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8808421)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 104, v, v)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = i
	f = j
	h = g
	goto b
p:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+21)) = 0
	goto q
r:
	e = p
	f = d
	h = n
	goto b
m:
	m.StepsLeft = a - 1
	Fn11710(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11255(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var Z, ac, aA, aB, cJ, cK, cL, aC, aD, aE, aF, cM, b, aG, k, aH int32
	var at, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, n, f, q, ad, d, g, ae int32
	var r, af, s, ag, t, dH, dI, dJ, dK, dL, dM, dN, dO, ah, ai, aj int32
	var ak, aI, aa, aJ, au, aK, dP, aL, dQ, aM, dR, dS, av, aN, dT, dU int32
	var dV, dW, aO, aP, aw, aQ, aR, p, u, v, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, dX, c, a1, l, a2, ax, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, o, h, w, al, e, i, am, x, an, y, ao, z, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, ap, aq, ar, as, a3, ab, a4, ay, a5, e0, a6 int32
	var e1, a7, e2, e3, az, a8, e4, e5, e6, e7, a9, ba, e8 int32
	var bb, bc, bd, be, bf, bg, bh, bi, e9, bj, bk, bl, bm, bn, bo, bp int64
	var bq, fa, br, fb, bs, fc, bt, fd, bu, fe, bv, ff, bw, fg, bx, fh int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, I, J, K, L, N, O, P int64
	var Q, A, fi, B, fj, C, fk, D, fl, fm, fn, fo, fp, bH, fq, fr int64
	var fs, ft, fu, fv, fw, fx, bI, fy, fz, fA, fB, fC, fD, fE, fF, bJ int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, bK, fO, fP, fQ, fR, fS, fT, fU int64
	var fV, bL, fW, fX, fY, fZ, f0, f1, f2, f3, bM, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, bN, gc, gd, ge, gf, gg, gh, gi, gj, bO, gk, gl, gm int64
	var gn, gp, gq, gr, gs, bP, gt, gu, gv, gw, gx, gy, gz, gA, bQ, gB int64
	var gC, gD, gE, gF, gG, gH, gI, bR, gJ, gK, gL, gM, gN, gO, gP, gQ int64
	var bS, gR, gS, gT, gU, gV, gW, gX, gY, bT, gZ, g0, g1, g2, g3, g4 int64
	var g5, g6, bU, g7, g8, g9, ha, hb, hc, hd, he, hf, bV, hg, hh, hi int64
	var hj, hk, hl, hm, hn, bW, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, hD, bX, bY, bZ, b0, b1, b2, b3, b4, hE, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, hF, cd, hG, ce, hH, cf, hI, cg, hJ int64
	var ch, hK, ci, hL, cj, hM, ck, cl, cm, cn, co, cp, cq, cr, cs, R int64
	var S, T, U, V, W, X, Y, E, hN, F, hO, G, hP, H, hQ, hR int64
	var hS, hT, hU, ct, hV, hW, hX, hY, hZ, h0, h1, h2, cu, h3, h4, h5 int64
	var h6, h7, h8, h9, ia, cv, ib, ic, id, ie, ig, ih, ii, ij, cw, ik int64
	var il, im, in, io, ip, iq, ir, cx, is, it, iu, iv, iw, ix, iy, iz int64
	var cy, iA, iB, iC, iD, iE, iF, iG, iH, cz, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, cA, iQ, iR, iS, iT, iU, iV, iW, iX, cB, iY, iZ, i0, i1 int64
	var i2, i3, i4, i5, cC, i6, i7, i8, i9, ja, jb, jc, jd, cD, je, jf int64
	var jg, jh, ji, jj, jk, jl, cE, jm, jn, jo, jp, jq, jr, js, jt, cF int64
	var ju, jv, jw, jx, jy, jz, jA, jB, cG, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, cH, jL, jM, jN, jO, jP, jQ, jR, jS, cI, jT, jU, jV, jW int64
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int64
	var kd, ke, kf, kg int64
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	ac = int32(uint32(Z) >> 3)
	aA = Z & 7
	if aA != 0 {
		goto c
	}
	cL = 128
	*(*uint8)(unsafe.Add(a, uint32(l1+ac)+64)) = uint8(cL)
d:
	aC = ac + 1
	if 256 <= uint32(Z) {
		goto e
	}
	if 247 < uint32(Z) {
		goto a
	}
	aw = aC
f:
	aQ = 32 - aw
	if aQ == 0 {
		goto a
	}
	base.MemoryFill(m, l1+aw - -64, int32(0), aQ)
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	p = 16711935
	u = 8
	v = 24
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = base.I32_rotr(aR&p, u) | base.I32_rotr(aR, v)&p
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = base.I32_rotr(aS&p, u) | base.I32_rotr(aS, v)&p
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = base.I32_rotr(aT&p, u) | base.I32_rotr(aT, v)&p
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = base.I32_rotr(aU&p, u) | base.I32_rotr(aU, v)&p
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = base.I32_rotr(aV&p, u) | base.I32_rotr(aV, v)&p
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = base.I32_rotr(aW&p, u) | base.I32_rotr(aW, v)&p
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = base.I32_rotr(aX&p, u) | base.I32_rotr(aX, v)&p
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = base.I32_rotr(aY&p, u) | base.I32_rotr(aY, v)&p
	aZ = -64
	a0 = l1 - aZ
	dX = m.G0
	c = dX + aZ
	a1 = a0 & 7
	l = a0
	a2 = 1
g:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if a1 != 0 {
		goto h
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	hF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cc ^ hF
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hG = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cd ^ hG
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	hH = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ce ^ hH
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	hI = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cf ^ hI
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	hJ = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cg ^ hJ
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	hK = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ch ^ hK
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	hL = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ci ^ hL
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	hM = *(*int64)(unsafe.Add(a, uint32(l)+56))
	ck = cc
	cl = cd
	cm = ce
	cn = cf
	co = cg
	cp = ch
	cq = ci
	cr = cj
	cs = cj ^ hM
i:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cs
	ax = 16384
	R = ck
	S = cl
	T = cm
	U = cn
	V = co
	W = cp
	X = cq
	Y = cr
j:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	E = 29
	o = 2040
	h = 3
	hN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[34])))
	F = 37
	hO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[35])))
	G = 45
	hP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	H = 53
	w = 56
	hQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[37])))
	al = base.I32_wrap_i64(U)
	e = 6
	i = 16320
	hR = *(*int64)(unsafe.Add(a, uint32(al<<(uint(e)%32)&i)+uint32(_consts[37])))
	am = base.I32_wrap_i64(T)
	x = 2
	hS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(x)%32))&i)+uint32(_consts[38])))
	an = base.I32_wrap_i64(S)
	y = 10
	hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(y)%32))&i)+uint32(_consts[39])))
	ao = base.I32_wrap_i64(R)
	z = 18
	hU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(z)%32))&i)+uint32(_consts[40])))
	ct = hN ^ (hO ^ (hP ^ (hQ ^ (hR ^ (hS ^ (hT ^ hU))))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	hV = *(*int64)(unsafe.Add(a, uint32(eS<<(uint(e)%32))+uint32(_consts[34])))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	hW = *(*int64)(unsafe.Add(a, uint32(eT<<(uint(e)%32))+uint32(_consts[35])))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	hX = *(*int64)(unsafe.Add(a, uint32(eU<<(uint(e)%32))+uint32(_consts[36])))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	hY = *(*int64)(unsafe.Add(a, uint32(eV<<(uint(e)%32))+uint32(_consts[41])))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	hZ = *(*int64)(unsafe.Add(a, uint32(eW<<(uint(e)%32))+uint32(_consts[37])))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	h0 = *(*int64)(unsafe.Add(a, uint32(eX<<(uint(e)%32))+uint32(_consts[38])))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	h1 = *(*int64)(unsafe.Add(a, uint32(eY<<(uint(e)%32))+uint32(_consts[40])))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	h2 = *(*int64)(unsafe.Add(a, uint32(eZ<<(uint(e)%32))+uint32(_consts[39])))
	cu = ct ^ (hV ^ (hW ^ (hX ^ (hY ^ (hZ ^ (h0 ^ (h1 ^ h2)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cu
	ap = base.I32_wrap_i64(Y)
	h3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(z)%32))&i)+uint32(_consts[40])))
	h4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[34])))
	h5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[35])))
	h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[37])))
	h8 = *(*int64)(unsafe.Add(a, uint32(am<<(uint(e)%32)&i)+uint32(_consts[37])))
	h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(x)%32))&i)+uint32(_consts[38])))
	ia = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(y)%32))&i)+uint32(_consts[39])))
	cv = h3 ^ (h4 ^ (h5 ^ (h6 ^ (h7 ^ (h8 ^ (h9 ^ ia))))))
	ib = *(*int64)(unsafe.Add(a, uint32(eK<<(uint(e)%32))+uint32(_consts[40])))
	ic = *(*int64)(unsafe.Add(a, uint32(eL<<(uint(e)%32))+uint32(_consts[34])))
	id = *(*int64)(unsafe.Add(a, uint32(eM<<(uint(e)%32))+uint32(_consts[35])))
	ie = *(*int64)(unsafe.Add(a, uint32(eN<<(uint(e)%32))+uint32(_consts[36])))
	ig = *(*int64)(unsafe.Add(a, uint32(eO<<(uint(e)%32))+uint32(_consts[41])))
	ih = *(*int64)(unsafe.Add(a, uint32(eP<<(uint(e)%32))+uint32(_consts[37])))
	ii = *(*int64)(unsafe.Add(a, uint32(eQ<<(uint(e)%32))+uint32(_consts[39])))
	ij = *(*int64)(unsafe.Add(a, uint32(eR<<(uint(e)%32))+uint32(_consts[38])))
	cw = cv ^ (ib ^ (ic ^ (id ^ (ie ^ (ig ^ (ih ^ (ii ^ ij)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cw
	ik = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(y)%32))&i)+uint32(_consts[39])))
	aq = base.I32_wrap_i64(X)
	il = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(z)%32))&i)+uint32(_consts[40])))
	im = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[34])))
	in = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[35])))
	io = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	ip = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[37])))
	iq = *(*int64)(unsafe.Add(a, uint32(an<<(uint(e)%32)&i)+uint32(_consts[37])))
	ir = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(x)%32))&i)+uint32(_consts[38])))
	cx = ik ^ (il ^ (im ^ (in ^ (io ^ (ip ^ (iq ^ ir))))))
	is = *(*int64)(unsafe.Add(a, uint32(eC<<(uint(e)%32))+uint32(_consts[39])))
	it = *(*int64)(unsafe.Add(a, uint32(eD<<(uint(e)%32))+uint32(_consts[40])))
	iu = *(*int64)(unsafe.Add(a, uint32(eE<<(uint(e)%32))+uint32(_consts[34])))
	iv = *(*int64)(unsafe.Add(a, uint32(eF<<(uint(e)%32))+uint32(_consts[35])))
	iw = *(*int64)(unsafe.Add(a, uint32(eG<<(uint(e)%32))+uint32(_consts[36])))
	ix = *(*int64)(unsafe.Add(a, uint32(eH<<(uint(e)%32))+uint32(_consts[41])))
	iy = *(*int64)(unsafe.Add(a, uint32(eI<<(uint(e)%32))+uint32(_consts[38])))
	iz = *(*int64)(unsafe.Add(a, uint32(eJ<<(uint(e)%32))+uint32(_consts[37])))
	cy = cx ^ (is ^ (it ^ (iu ^ (iv ^ (iw ^ (ix ^ (iy ^ iz)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cy
	iA = *(*int64)(unsafe.Add(a, uint32(ap<<(uint(e)%32)&i)+uint32(_consts[37])))
	iB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(x)%32))&i)+uint32(_consts[38])))
	ar = base.I32_wrap_i64(W)
	iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(y)%32))&i)+uint32(_consts[39])))
	as = base.I32_wrap_i64(V)
	iD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(z)%32))&i)+uint32(_consts[40])))
	iE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[34])))
	iF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[35])))
	iG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	iH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[37])))
	cz = iA ^ (iB ^ (iC ^ (iD ^ (iE ^ (iF ^ (iG ^ iH))))))
	iI = *(*int64)(unsafe.Add(a, uint32(eu<<(uint(e)%32))+uint32(_consts[37])))
	iJ = *(*int64)(unsafe.Add(a, uint32(ev<<(uint(e)%32))+uint32(_consts[38])))
	iK = *(*int64)(unsafe.Add(a, uint32(ew<<(uint(e)%32))+uint32(_consts[39])))
	iL = *(*int64)(unsafe.Add(a, uint32(ex<<(uint(e)%32))+uint32(_consts[40])))
	iM = *(*int64)(unsafe.Add(a, uint32(ey<<(uint(e)%32))+uint32(_consts[34])))
	iN = *(*int64)(unsafe.Add(a, uint32(ez<<(uint(e)%32))+uint32(_consts[35])))
	iO = *(*int64)(unsafe.Add(a, uint32(eA<<(uint(e)%32))+uint32(_consts[41])))
	iP = *(*int64)(unsafe.Add(a, uint32(eB<<(uint(e)%32))+uint32(_consts[36])))
	cA = cz ^ (iI ^ (iJ ^ (iK ^ (iL ^ (iM ^ (iN ^ (iO ^ iP)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cA
	iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[37])))
	iR = *(*int64)(unsafe.Add(a, uint32(aq<<(uint(e)%32)&i)+uint32(_consts[37])))
	iS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(x)%32))&i)+uint32(_consts[38])))
	iT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(y)%32))&i)+uint32(_consts[39])))
	iU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(z)%32))&i)+uint32(_consts[40])))
	iV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[34])))
	iW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[35])))
	iX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	cB = iQ ^ (iR ^ (iS ^ (iT ^ (iU ^ (iV ^ (iW ^ iX))))))
	iY = *(*int64)(unsafe.Add(a, uint32(em<<(uint(e)%32))+uint32(_consts[41])))
	iZ = *(*int64)(unsafe.Add(a, uint32(en<<(uint(e)%32))+uint32(_consts[37])))
	i0 = *(*int64)(unsafe.Add(a, uint32(eo<<(uint(e)%32))+uint32(_consts[38])))
	i1 = *(*int64)(unsafe.Add(a, uint32(ep<<(uint(e)%32))+uint32(_consts[39])))
	i2 = *(*int64)(unsafe.Add(a, uint32(eq<<(uint(e)%32))+uint32(_consts[40])))
	i3 = *(*int64)(unsafe.Add(a, uint32(er<<(uint(e)%32))+uint32(_consts[34])))
	i4 = *(*int64)(unsafe.Add(a, uint32(es<<(uint(e)%32))+uint32(_consts[36])))
	i5 = *(*int64)(unsafe.Add(a, uint32(et<<(uint(e)%32))+uint32(_consts[35])))
	cC = cB ^ (iY ^ (iZ ^ (i0 ^ (i1 ^ (i2 ^ (i3 ^ (i4 ^ i5)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cC
	i6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	i7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[37])))
	i8 = *(*int64)(unsafe.Add(a, uint32(ar<<(uint(e)%32)&i)+uint32(_consts[37])))
	i9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(x)%32))&i)+uint32(_consts[38])))
	ja = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(y)%32))&i)+uint32(_consts[39])))
	jb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(z)%32))&i)+uint32(_consts[40])))
	jc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[34])))
	jd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[35])))
	cD = i6 ^ (i7 ^ (i8 ^ (i9 ^ (ja ^ (jb ^ (jc ^ jd))))))
	je = *(*int64)(unsafe.Add(a, uint32(ee<<(uint(e)%32))+uint32(_consts[36])))
	jf = *(*int64)(unsafe.Add(a, uint32(ef<<(uint(e)%32))+uint32(_consts[41])))
	jg = *(*int64)(unsafe.Add(a, uint32(eg<<(uint(e)%32))+uint32(_consts[37])))
	jh = *(*int64)(unsafe.Add(a, uint32(eh<<(uint(e)%32))+uint32(_consts[38])))
	ji = *(*int64)(unsafe.Add(a, uint32(ei<<(uint(e)%32))+uint32(_consts[39])))
	jj = *(*int64)(unsafe.Add(a, uint32(ej<<(uint(e)%32))+uint32(_consts[40])))
	jk = *(*int64)(unsafe.Add(a, uint32(ek<<(uint(e)%32))+uint32(_consts[35])))
	jl = *(*int64)(unsafe.Add(a, uint32(el<<(uint(e)%32))+uint32(_consts[34])))
	cE = cD ^ (je ^ (jf ^ (jg ^ (jh ^ (ji ^ (jj ^ (jk ^ jl)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cE
	jm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[35])))
	jn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	jo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[37])))
	jp = *(*int64)(unsafe.Add(a, uint32(as<<(uint(e)%32)&i)+uint32(_consts[37])))
	jq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(x)%32))&i)+uint32(_consts[38])))
	jr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(y)%32))&i)+uint32(_consts[39])))
	js = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(z)%32))&i)+uint32(_consts[40])))
	jt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[34])))
	cF = jm ^ (jn ^ (jo ^ (jp ^ (jq ^ (jr ^ (js ^ jt))))))
	ju = *(*int64)(unsafe.Add(a, uint32(d6<<(uint(e)%32))+uint32(_consts[35])))
	jv = *(*int64)(unsafe.Add(a, uint32(d7<<(uint(e)%32))+uint32(_consts[36])))
	jw = *(*int64)(unsafe.Add(a, uint32(d8<<(uint(e)%32))+uint32(_consts[41])))
	jx = *(*int64)(unsafe.Add(a, uint32(d9<<(uint(e)%32))+uint32(_consts[37])))
	jy = *(*int64)(unsafe.Add(a, uint32(ea<<(uint(e)%32))+uint32(_consts[38])))
	jz = *(*int64)(unsafe.Add(a, uint32(eb<<(uint(e)%32))+uint32(_consts[39])))
	jA = *(*int64)(unsafe.Add(a, uint32(ec<<(uint(e)%32))+uint32(_consts[34])))
	jB = *(*int64)(unsafe.Add(a, uint32(ed<<(uint(e)%32))+uint32(_consts[40])))
	cG = cF ^ (ju ^ (jv ^ (jw ^ (jx ^ (jy ^ (jz ^ (jA ^ jB)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cG
	jC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(x)%32))&i)+uint32(_consts[38])))
	jD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(y)%32))&i)+uint32(_consts[39])))
	jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(z)%32))&i)+uint32(_consts[40])))
	jF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[34])))
	jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[35])))
	jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	jI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[37])))
	jJ = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[37])))
	jK = *(*int64)(unsafe.Add(a, uint32(ao<<(uint(e)%32)&i)+uint32(_consts[37])))
	cH = jC ^ (jD ^ (jE ^ (jF ^ (jG ^ (jH ^ (jI ^ (jJ ^ jK)))))))
	jL = *(*int64)(unsafe.Add(a, uint32(dY<<(uint(e)%32))+uint32(_consts[38])))
	jM = *(*int64)(unsafe.Add(a, uint32(dZ<<(uint(e)%32))+uint32(_consts[39])))
	jN = *(*int64)(unsafe.Add(a, uint32(d0<<(uint(e)%32))+uint32(_consts[40])))
	jO = *(*int64)(unsafe.Add(a, uint32(d1<<(uint(e)%32))+uint32(_consts[34])))
	jP = *(*int64)(unsafe.Add(a, uint32(d2<<(uint(e)%32))+uint32(_consts[35])))
	jQ = *(*int64)(unsafe.Add(a, uint32(d3<<(uint(e)%32))+uint32(_consts[36])))
	jR = *(*int64)(unsafe.Add(a, uint32(d4<<(uint(e)%32))+uint32(_consts[37])))
	jS = *(*int64)(unsafe.Add(a, uint32(d5<<(uint(e)%32))+uint32(_consts[41])))
	cI = cH ^ (jL ^ (jM ^ (jN ^ (jO ^ (jP ^ (jQ ^ (jR ^ jS)))))))
	*(*int64)(unsafe.Add(a, uint32(c))) = cI
	a3 = ax + 8
	if a3 != 16464 {
		ax = a3
		R = cH
		S = cx
		T = cv
		U = ct
		V = cF
		W = cD
		X = cB
		Y = cz
		goto j
	}
	if a1 != 0 {
		goto k
	}
	jT = *(*int64)(unsafe.Add(a, uint32(l)))
	jU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = jT ^ jU ^ cI
	jV = *(*int64)(unsafe.Add(a, uint32(l)+8))
	jW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = jV ^ jW ^ cy
	jX = *(*int64)(unsafe.Add(a, uint32(l)+16))
	jY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = jX ^ jY ^ cw
	jZ = *(*int64)(unsafe.Add(a, uint32(l)+24))
	j0 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = jZ ^ j0 ^ cu
	j1 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	j2 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = j1 ^ j2 ^ cG
	j3 = *(*int64)(unsafe.Add(a, uint32(l)+40))
	j4 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = j3 ^ j4 ^ cE
	j5 = *(*int64)(unsafe.Add(a, uint32(l)+48))
	j6 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = j5 ^ j6 ^ cC
	j7 = *(*int64)(unsafe.Add(a, uint32(l)+56))
	j8 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = j7 ^ j8 ^ cA
l:
	ba = a2 - 1
	if ba != 0 {
		l = l - -64
		a2 = ba
		goto g
	}
	if l0 == 0 {
		goto m
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kg
	m.StepsLeft = j - 1
	Fn6378(m, l1, 168)
	a = m.M
	j = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto n
	}
	m.StepsLeft = j
	return 1
c:
	aB = l1 + ac
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+64)))
	cK = cJ | int32(base.Ui32(int32(128))>>(uint(aA)%32))
	*(*uint8)(unsafe.Add(a, uint32(aB)+64)) = uint8(cK)
	goto d
e:
	if 503 < uint32(Z) {
		goto b
	}
	aD = 63 - ac
	if aD == 0 {
		goto b
	}
	base.MemoryFill(m, l1+aC - -64, int32(0), aD)
b:
	aE = -64
	aF = l1 - aE
	cM = m.G0
	b = cM + aE
	aG = aF & 7
	k = aF
	aH = 1
o:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if aG != 0 {
		goto p
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	fa = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq ^ fa
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br ^ fb
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	fc = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs ^ fc
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	fd = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt ^ fd
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	fe = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu ^ fe
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ff = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv ^ ff
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	fg = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw ^ fg
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	fh = *(*int64)(unsafe.Add(a, uint32(k)+56))
	by = bq
	bz = br
	bA = bs
	bB = bt
	bC = bu
	bD = bv
	bE = bw
	bF = bx
	bG = bx ^ fh
q:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	at = 16384
	I = by
	J = bz
	K = bA
	L = bB
	N = bC
	O = bD
	P = bE
	Q = bF
r:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	A = 29
	n = 2040
	f = 3
	fi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[34])))
	B = 37
	fj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[35])))
	C = 45
	fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	D = 53
	q = 56
	fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[37])))
	ad = base.I32_wrap_i64(L)
	d = 6
	g = 16320
	fm = *(*int64)(unsafe.Add(a, uint32(ad<<(uint(d)%32)&g)+uint32(_consts[37])))
	ae = base.I32_wrap_i64(K)
	r = 2
	fn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(r)%32))&g)+uint32(_consts[38])))
	af = base.I32_wrap_i64(J)
	s = 10
	fo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(s)%32))&g)+uint32(_consts[39])))
	ag = base.I32_wrap_i64(I)
	t = 18
	fp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(t)%32))&g)+uint32(_consts[40])))
	bH = fi ^ (fj ^ (fk ^ (fl ^ (fm ^ (fn ^ (fo ^ fp))))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	fq = *(*int64)(unsafe.Add(a, uint32(dH<<(uint(d)%32))+uint32(_consts[34])))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	fr = *(*int64)(unsafe.Add(a, uint32(dI<<(uint(d)%32))+uint32(_consts[35])))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	fs = *(*int64)(unsafe.Add(a, uint32(dJ<<(uint(d)%32))+uint32(_consts[36])))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	ft = *(*int64)(unsafe.Add(a, uint32(dK<<(uint(d)%32))+uint32(_consts[41])))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	fu = *(*int64)(unsafe.Add(a, uint32(dL<<(uint(d)%32))+uint32(_consts[37])))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	fv = *(*int64)(unsafe.Add(a, uint32(dM<<(uint(d)%32))+uint32(_consts[38])))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	fw = *(*int64)(unsafe.Add(a, uint32(dN<<(uint(d)%32))+uint32(_consts[40])))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	fx = *(*int64)(unsafe.Add(a, uint32(dO<<(uint(d)%32))+uint32(_consts[39])))
	bI = bH ^ (fq ^ (fr ^ (fs ^ (ft ^ (fu ^ (fv ^ (fw ^ fx)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	ah = base.I32_wrap_i64(Q)
	fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(t)%32))&g)+uint32(_consts[40])))
	fz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[34])))
	fA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[35])))
	fB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	fC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[37])))
	fD = *(*int64)(unsafe.Add(a, uint32(ae<<(uint(d)%32)&g)+uint32(_consts[37])))
	fE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(r)%32))&g)+uint32(_consts[38])))
	fF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(s)%32))&g)+uint32(_consts[39])))
	bJ = fy ^ (fz ^ (fA ^ (fB ^ (fC ^ (fD ^ (fE ^ fF))))))
	fG = *(*int64)(unsafe.Add(a, uint32(dz<<(uint(d)%32))+uint32(_consts[40])))
	fH = *(*int64)(unsafe.Add(a, uint32(dA<<(uint(d)%32))+uint32(_consts[34])))
	fI = *(*int64)(unsafe.Add(a, uint32(dB<<(uint(d)%32))+uint32(_consts[35])))
	fJ = *(*int64)(unsafe.Add(a, uint32(dC<<(uint(d)%32))+uint32(_consts[36])))
	fK = *(*int64)(unsafe.Add(a, uint32(dD<<(uint(d)%32))+uint32(_consts[41])))
	fL = *(*int64)(unsafe.Add(a, uint32(dE<<(uint(d)%32))+uint32(_consts[37])))
	fM = *(*int64)(unsafe.Add(a, uint32(dF<<(uint(d)%32))+uint32(_consts[39])))
	fN = *(*int64)(unsafe.Add(a, uint32(dG<<(uint(d)%32))+uint32(_consts[38])))
	bK = bJ ^ (fG ^ (fH ^ (fI ^ (fJ ^ (fK ^ (fL ^ (fM ^ fN)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(s)%32))&g)+uint32(_consts[39])))
	ai = base.I32_wrap_i64(P)
	fP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(t)%32))&g)+uint32(_consts[40])))
	fQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[34])))
	fR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[35])))
	fS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	fT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[37])))
	fU = *(*int64)(unsafe.Add(a, uint32(af<<(uint(d)%32)&g)+uint32(_consts[37])))
	fV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(r)%32))&g)+uint32(_consts[38])))
	bL = fO ^ (fP ^ (fQ ^ (fR ^ (fS ^ (fT ^ (fU ^ fV))))))
	fW = *(*int64)(unsafe.Add(a, uint32(dr<<(uint(d)%32))+uint32(_consts[39])))
	fX = *(*int64)(unsafe.Add(a, uint32(ds<<(uint(d)%32))+uint32(_consts[40])))
	fY = *(*int64)(unsafe.Add(a, uint32(dt<<(uint(d)%32))+uint32(_consts[34])))
	fZ = *(*int64)(unsafe.Add(a, uint32(du<<(uint(d)%32))+uint32(_consts[35])))
	f0 = *(*int64)(unsafe.Add(a, uint32(dv<<(uint(d)%32))+uint32(_consts[36])))
	f1 = *(*int64)(unsafe.Add(a, uint32(dw<<(uint(d)%32))+uint32(_consts[41])))
	f2 = *(*int64)(unsafe.Add(a, uint32(dx<<(uint(d)%32))+uint32(_consts[38])))
	f3 = *(*int64)(unsafe.Add(a, uint32(dy<<(uint(d)%32))+uint32(_consts[37])))
	bM = bL ^ (fW ^ (fX ^ (fY ^ (fZ ^ (f0 ^ (f1 ^ (f2 ^ f3)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	f4 = *(*int64)(unsafe.Add(a, uint32(ah<<(uint(d)%32)&g)+uint32(_consts[37])))
	f5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(r)%32))&g)+uint32(_consts[38])))
	aj = base.I32_wrap_i64(O)
	f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(s)%32))&g)+uint32(_consts[39])))
	ak = base.I32_wrap_i64(N)
	f7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(t)%32))&g)+uint32(_consts[40])))
	f8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[34])))
	f9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[35])))
	ga = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	gb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[37])))
	bN = f4 ^ (f5 ^ (f6 ^ (f7 ^ (f8 ^ (f9 ^ (ga ^ gb))))))
	gc = *(*int64)(unsafe.Add(a, uint32(dj<<(uint(d)%32))+uint32(_consts[37])))
	gd = *(*int64)(unsafe.Add(a, uint32(dk<<(uint(d)%32))+uint32(_consts[38])))
	ge = *(*int64)(unsafe.Add(a, uint32(dl<<(uint(d)%32))+uint32(_consts[39])))
	gf = *(*int64)(unsafe.Add(a, uint32(dm<<(uint(d)%32))+uint32(_consts[40])))
	gg = *(*int64)(unsafe.Add(a, uint32(dn<<(uint(d)%32))+uint32(_consts[34])))
	gh = *(*int64)(unsafe.Add(a, uint32(do<<(uint(d)%32))+uint32(_consts[35])))
	gi = *(*int64)(unsafe.Add(a, uint32(dp<<(uint(d)%32))+uint32(_consts[41])))
	gj = *(*int64)(unsafe.Add(a, uint32(dq<<(uint(d)%32))+uint32(_consts[36])))
	bO = bN ^ (gc ^ (gd ^ (ge ^ (gf ^ (gg ^ (gh ^ (gi ^ gj)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	gk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[37])))
	gl = *(*int64)(unsafe.Add(a, uint32(ai<<(uint(d)%32)&g)+uint32(_consts[37])))
	gm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(r)%32))&g)+uint32(_consts[38])))
	gn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(s)%32))&g)+uint32(_consts[39])))
	gp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(t)%32))&g)+uint32(_consts[40])))
	gq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[34])))
	gr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[35])))
	gs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	bP = gk ^ (gl ^ (gm ^ (gn ^ (gp ^ (gq ^ (gr ^ gs))))))
	gt = *(*int64)(unsafe.Add(a, uint32(db<<(uint(d)%32))+uint32(_consts[41])))
	gu = *(*int64)(unsafe.Add(a, uint32(dc<<(uint(d)%32))+uint32(_consts[37])))
	gv = *(*int64)(unsafe.Add(a, uint32(dd<<(uint(d)%32))+uint32(_consts[38])))
	gw = *(*int64)(unsafe.Add(a, uint32(de<<(uint(d)%32))+uint32(_consts[39])))
	gx = *(*int64)(unsafe.Add(a, uint32(df<<(uint(d)%32))+uint32(_consts[40])))
	gy = *(*int64)(unsafe.Add(a, uint32(dg<<(uint(d)%32))+uint32(_consts[34])))
	gz = *(*int64)(unsafe.Add(a, uint32(dh<<(uint(d)%32))+uint32(_consts[36])))
	gA = *(*int64)(unsafe.Add(a, uint32(di<<(uint(d)%32))+uint32(_consts[35])))
	bQ = bP ^ (gt ^ (gu ^ (gv ^ (gw ^ (gx ^ (gy ^ (gz ^ gA)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	gB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	gC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[37])))
	gD = *(*int64)(unsafe.Add(a, uint32(aj<<(uint(d)%32)&g)+uint32(_consts[37])))
	gE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(r)%32))&g)+uint32(_consts[38])))
	gF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(s)%32))&g)+uint32(_consts[39])))
	gG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(t)%32))&g)+uint32(_consts[40])))
	gH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[34])))
	gI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[35])))
	bR = gB ^ (gC ^ (gD ^ (gE ^ (gF ^ (gG ^ (gH ^ gI))))))
	gJ = *(*int64)(unsafe.Add(a, uint32(c3<<(uint(d)%32))+uint32(_consts[36])))
	gK = *(*int64)(unsafe.Add(a, uint32(c4<<(uint(d)%32))+uint32(_consts[41])))
	gL = *(*int64)(unsafe.Add(a, uint32(c5<<(uint(d)%32))+uint32(_consts[37])))
	gM = *(*int64)(unsafe.Add(a, uint32(c6<<(uint(d)%32))+uint32(_consts[38])))
	gN = *(*int64)(unsafe.Add(a, uint32(c7<<(uint(d)%32))+uint32(_consts[39])))
	gO = *(*int64)(unsafe.Add(a, uint32(c8<<(uint(d)%32))+uint32(_consts[40])))
	gP = *(*int64)(unsafe.Add(a, uint32(c9<<(uint(d)%32))+uint32(_consts[35])))
	gQ = *(*int64)(unsafe.Add(a, uint32(da<<(uint(d)%32))+uint32(_consts[34])))
	bS = bR ^ (gJ ^ (gK ^ (gL ^ (gM ^ (gN ^ (gO ^ (gP ^ gQ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	gR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[35])))
	gS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	gT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[37])))
	gU = *(*int64)(unsafe.Add(a, uint32(ak<<(uint(d)%32)&g)+uint32(_consts[37])))
	gV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(r)%32))&g)+uint32(_consts[38])))
	gW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(s)%32))&g)+uint32(_consts[39])))
	gX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(t)%32))&g)+uint32(_consts[40])))
	gY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[34])))
	bT = gR ^ (gS ^ (gT ^ (gU ^ (gV ^ (gW ^ (gX ^ gY))))))
	gZ = *(*int64)(unsafe.Add(a, uint32(cV<<(uint(d)%32))+uint32(_consts[35])))
	g0 = *(*int64)(unsafe.Add(a, uint32(cW<<(uint(d)%32))+uint32(_consts[36])))
	g1 = *(*int64)(unsafe.Add(a, uint32(cX<<(uint(d)%32))+uint32(_consts[41])))
	g2 = *(*int64)(unsafe.Add(a, uint32(cY<<(uint(d)%32))+uint32(_consts[37])))
	g3 = *(*int64)(unsafe.Add(a, uint32(cZ<<(uint(d)%32))+uint32(_consts[38])))
	g4 = *(*int64)(unsafe.Add(a, uint32(c0<<(uint(d)%32))+uint32(_consts[39])))
	g5 = *(*int64)(unsafe.Add(a, uint32(c1<<(uint(d)%32))+uint32(_consts[34])))
	g6 = *(*int64)(unsafe.Add(a, uint32(c2<<(uint(d)%32))+uint32(_consts[40])))
	bU = bT ^ (gZ ^ (g0 ^ (g1 ^ (g2 ^ (g3 ^ (g4 ^ (g5 ^ g6)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(r)%32))&g)+uint32(_consts[38])))
	g8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(s)%32))&g)+uint32(_consts[39])))
	g9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(t)%32))&g)+uint32(_consts[40])))
	ha = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[34])))
	hb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[35])))
	hc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	hd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[37])))
	he = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[37])))
	hf = *(*int64)(unsafe.Add(a, uint32(ag<<(uint(d)%32)&g)+uint32(_consts[37])))
	bV = g7 ^ (g8 ^ (g9 ^ (ha ^ (hb ^ (hc ^ (hd ^ (he ^ hf)))))))
	hg = *(*int64)(unsafe.Add(a, uint32(cN<<(uint(d)%32))+uint32(_consts[38])))
	hh = *(*int64)(unsafe.Add(a, uint32(cO<<(uint(d)%32))+uint32(_consts[39])))
	hi = *(*int64)(unsafe.Add(a, uint32(cP<<(uint(d)%32))+uint32(_consts[40])))
	hj = *(*int64)(unsafe.Add(a, uint32(cQ<<(uint(d)%32))+uint32(_consts[34])))
	hk = *(*int64)(unsafe.Add(a, uint32(cR<<(uint(d)%32))+uint32(_consts[35])))
	hl = *(*int64)(unsafe.Add(a, uint32(cS<<(uint(d)%32))+uint32(_consts[36])))
	hm = *(*int64)(unsafe.Add(a, uint32(cT<<(uint(d)%32))+uint32(_consts[37])))
	hn = *(*int64)(unsafe.Add(a, uint32(cU<<(uint(d)%32))+uint32(_consts[41])))
	bW = bV ^ (hg ^ (hh ^ (hi ^ (hj ^ (hk ^ (hl ^ (hm ^ hn)))))))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	aI = at + 8
	if aI != 16464 {
		at = aI
		I = bV
		J = bL
		K = bJ
		L = bH
		N = bT
		O = bR
		P = bP
		Q = bN
		goto r
	}
	if aG != 0 {
		goto s
	}
	ho = *(*int64)(unsafe.Add(a, uint32(k)))
	hp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ho ^ hp ^ bW
	hq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	hr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = hq ^ hr ^ bM
	hs = *(*int64)(unsafe.Add(a, uint32(k)+16))
	ht = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = hs ^ ht ^ bK
	hu = *(*int64)(unsafe.Add(a, uint32(k)+24))
	hv = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = hu ^ hv ^ bI
	hw = *(*int64)(unsafe.Add(a, uint32(k)+32))
	hx = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = hw ^ hx ^ bU
	hy = *(*int64)(unsafe.Add(a, uint32(k)+40))
	hz = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = hy ^ hz ^ bS
	hA = *(*int64)(unsafe.Add(a, uint32(k)+48))
	hB = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = hA ^ hB ^ bQ
	hC = *(*int64)(unsafe.Add(a, uint32(k)+56))
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = hC ^ hD ^ bO
t:
	aP = aH - 1
	if aP != 0 {
		k = k - -64
		aH = aP
		goto o
	}
	aw = 0
	goto f
p:
	bb = *(*int64)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi ^ e9
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj ^ bh
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk ^ bg
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl ^ bf
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm ^ be
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn ^ bd
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo ^ bc
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	by = bi
	bz = bj
	bA = bk
	bB = bl
	bC = bm
	bD = bn
	bE = bo
	bF = bp
	bG = bp ^ bb
	goto q
s:
	aa = -64
u:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	aJ = l1 + aa
	au = -64
	aK = aJ - au
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = k + aa
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aL-au))))
	aM = b + aa
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aM-au))))
	dS = dP ^ (dQ ^ dR)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(dS)
	av = 65
	aN = aJ + av
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aL+av))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aM+av))))
	dW = dT ^ (dU ^ dV)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dW)
	aO = aa + 2
	if aO != 0 {
		aa = aO
		goto u
	}
	goto t
h:
	bX = *(*int64)(unsafe.Add(a, uint32(l)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	hE = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b4 ^ hE
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b5 ^ b3
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b6 ^ b2
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b7 ^ b1
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b8 ^ b0
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b9 ^ bZ
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ca ^ bY
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	ck = b4
	cl = b5
	cm = b6
	cn = b7
	co = b8
	cp = b9
	cq = ca
	cr = cb
	cs = cb ^ bX
	goto i
k:
	ab = -64
v:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a4 = l1 + ab
	ay = -64
	a5 = a4 - ay
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = l + ab
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(a6-ay))))
	a7 = c + ab
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(a7-ay))))
	e3 = e0 ^ (e1 ^ e2)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(e3)
	az = 65
	a8 = a4 + az
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+az))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+az))))
	e7 = e4 ^ (e5 ^ e6)
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(e7)
	a9 = ab + 2
	if a9 != 0 {
		ab = a9
		goto v
	}
	goto l
m:
	m.StepsLeft = j
	return 0
n:
	m.StepsLeft = j
	return 0
}
func Fn11636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, s, aN, q, dH, dI, dJ, x, G, H, y, V, dK, aO, dL, z int32
	var A, r, f, aP, dM, I, W, X, t, aQ, J, dN, u, dO, d, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, dP, K, L, B, N, Y int32
	var Z, aa, ab, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, g, bg, bh, h, bi, bj, bk, bl, bm, bn, bo, i, bp, bq, j int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, ac, ad, ae, bJ, bK, bL, bM, bN, bO, bP, bQ, af, ag, ah int32
	var bR, bS, bT, bU, bV, bW, bX, ai, aj, ak, bY, bZ, b0, b1, b2, b3 int32
	var al, am, an, b4, b5, b6, b7, v, b8, C, b9, ca, dQ, cb, dR, dS int32
	var ao, dT, dU, dV, ap, O, dW, dX, dY, cc, P, cd, dZ, ce, cf, aq int32
	var ar, as, at, d0, e, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var d1, Q, R, D, S, au, av, aw, ax, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, k, cF, cG, l, cH, cI, cJ, cK, cL int32
	var cM, cN, n, cO, cP, o, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, ay, az, aA, c8, c9, da, db, dc int32
	var dd, de, df, aB, aC, aD, dg, dh, di, dj, dk, dl, dm, aE, aF, aG int32
	var dn, do, dp, dq, dr, ds, aH, aI, aJ, dt, du, dv, dw, w, dx, E int32
	var dy, dz, d2, dA, d3, d4, aK, d5, d6, d7, aL, T, d8, d9, ea, dB int32
	var dC, F, dD, dE, eb, dF, ec, ed, dG, ee, ef, eg, aM, U, eh, ei int32
	var ej int32
	var p int64
	_ = dN
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		z = l1
		A = l2
		r = l3
		goto a
	}
	aN = 0
	if base.B2i32(l3 == aN)|base.B2i32(63 < uint32(s)) == aN {
		goto c
	}
	G = l1
	H = l2
	y = l3
	V = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	if y == 0 {
		goto b
	}
	if V != 64 {
		z = G
		A = H
		r = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = dK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if aO != 0 {
		z = G
		A = H
		r = y
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dL + 1
	z = G
	A = H
	r = y
a:
	f = b + 32
	aP = r & -64
	if aP != 0 {
		goto e
	}
	aq = z
	ar = A
f:
	as = r & 63
	if as == 0 {
		goto b
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	at = b + 48
	d0 = m.G0
	e = d0 + -64
	cg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = at
	R = at
	D = 64
	S = d1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = cq
	av = cp
	aw = co
	ax = cn
	cr = S
	cs = cm
	ct = ci
	cu = 1634760805
	cv = 857760878
	cw = 2036477234
	cx = ck
	cy = cg
	cz = cj
	cA = cl
	cB = ch
	cC = 1797285236
	cD = 22
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cE = ax + cC
	k = 16
	cF = base.I32_rotl(cy^cE, k)
	cG = cz + cF
	l = 12
	cH = base.I32_rotl(ax^cG, l)
	cI = cH + cE
	cJ = au + cu
	cK = base.I32_rotl(cr^cJ, k)
	cL = cs + cK
	cM = base.I32_rotl(au^cL, l)
	cN = cM + cJ
	n = 8
	cO = base.I32_rotl(cN^cK, n)
	cP = cO + cL
	o = 7
	cQ = base.I32_rotl(cP^cM, o)
	cR = cI + cQ
	cS = aw + cw
	cT = base.I32_rotl(cB^cS, k)
	cU = cx + cT
	cV = base.I32_rotl(aw^cU, l)
	cW = cV + cS
	cX = base.I32_rotl(cW^cT, n)
	cY = base.I32_rotl(cR^cX, k)
	cZ = av + cv
	c0 = base.I32_rotl(ct^cZ, k)
	c1 = cA + c0
	c2 = base.I32_rotl(av^c1, l)
	c3 = c2 + cZ
	c4 = base.I32_rotl(c3^c0, n)
	c5 = c4 + c1
	c6 = cY + c5
	c7 = base.I32_rotl(c6^cQ, l)
	ay = c7 + cR
	az = base.I32_rotl(ay^cY, n)
	aA = az + c6
	c8 = base.I32_rotl(aA^c7, o)
	c9 = base.I32_rotl(cF^cI, n)
	da = c9 + cG
	db = base.I32_rotl(da^cH, o)
	dc = cW + db
	dd = base.I32_rotl(c4^dc, k)
	de = cP + dd
	df = base.I32_rotl(de^db, l)
	aB = df + dc
	aC = base.I32_rotl(aB^dd, n)
	aD = aC + de
	dg = base.I32_rotl(aD^df, o)
	dh = cU + cX
	di = base.I32_rotl(dh^cV, o)
	dj = c3 + di
	dk = base.I32_rotl(cO^dj, k)
	dl = da + dk
	dm = base.I32_rotl(dl^di, l)
	aE = dm + dj
	aF = base.I32_rotl(aE^dk, n)
	aG = aF + dl
	dn = base.I32_rotl(aG^dm, o)
	do = base.I32_rotl(c2^c5, o)
	dp = do + cN
	dq = base.I32_rotl(c9^dp, k)
	dr = dh + dq
	ds = base.I32_rotl(dr^do, l)
	aH = ds + dp
	aI = base.I32_rotl(aH^dq, n)
	aJ = aI + dr
	dt = base.I32_rotl(aJ^ds, o)
	du = 2
	dv = cD - du
	if uint32(du) < uint32(dv) {
		au = c8
		av = dt
		aw = dn
		ax = dg
		cr = aF
		cs = aD
		ct = aC
		cu = aH
		cv = aE
		cw = aB
		cx = aJ
		cy = aI
		cz = aG
		cA = aA
		cB = az
		cC = ay
		cD = dv
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aI + cg
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = az + ch
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aC + ci
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aF + S
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aG + cj
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aJ + ck
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA + cl
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD + cm
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dg + cn
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dn + co
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dt + cp
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c8 + cq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay + 1797285236
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 2036477234
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aE + 857760878
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1634760805
	dw = 64
	if uint32(dw) <= uint32(D) {
		goto i
	}
	w = D
j:
	dx = 0
	if D != 1 {
		goto k
	}
	T = dx
l:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(T+e))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(R+T))))
	ea = d8 ^ d9
	*(*uint8)(unsafe.Add(a, uint32(Q+T))) = uint8(ea)
m:
	dB = D - w
	if dB != 0 {
		Q = Q + w
		R = R + w
		D = dB
		S = S + 1
		goto g
	}
	dC = 0
	if as != 1 {
		goto n
	}
	U = dC
o:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(U+at))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(U+ar))))
	ej = eh ^ ei
	*(*uint8)(unsafe.Add(a, uint32(U+aq))) = uint8(ej)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
b:
	m.StepsLeft = c
	return 1
c:
	q = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(q+(b+s+48)))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(q+l2))))
	dJ = dH ^ dI
	*(*uint8)(unsafe.Add(a, uint32(q+l1))) = uint8(dJ)
	x = q + 1
	if q == l3-1 {
		goto r
	}
	if uint32(q+s) < 63 {
		q = x
		goto q
	}
r:
	G = l1 + x
	H = l2 + x
	y = l3 - x
	V = x + s
	goto d
e:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = aP
	W = z
	X = A
	t = dM
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = 6
	J = t + int32(uint32(I)>>(uint(aQ)%32))
	dN = base.B2i32(uint32(J) < uint32(t))
	if uint32(J) < uint32(t) {
		goto t
	}
	u = I
u:
	if u != 0 {
		goto v
	}
w:
	if uint32(J) < uint32(t) {
		goto x
	}
	P = J
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	cd = I - u
	if P == 0 {
		goto z
	}
A:
	ce = W + u
	cf = X + u
	if cd != 0 {
		I = cd
		W = ce
		X = cf
		t = P
		goto s
	}
	aq = ce
	ar = cf
	goto f
t:
	u = 0 - t<<(uint(aQ)%32)
	goto u
v:
	dO = m.G0
	d = dO + -64
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	K = W
	L = X
	B = u
	N = dP
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = a1
	Z = a0
	aa = aZ
	ab = aY
	a2 = N
	a3 = aX
	a4 = aT
	a5 = 1634760805
	a6 = 857760878
	a7 = 2036477234
	a8 = aV
	a9 = aR
	ba = aU
	bb = aW
	bc = aS
	bd = 1797285236
	be = 22
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = ab + bd
	g = 16
	bg = base.I32_rotl(a9^bf, g)
	bh = ba + bg
	h = 12
	bi = base.I32_rotl(ab^bh, h)
	bj = bi + bf
	bk = Y + a5
	bl = base.I32_rotl(a2^bk, g)
	bm = a3 + bl
	bn = base.I32_rotl(Y^bm, h)
	bo = bn + bk
	i = 8
	bp = base.I32_rotl(bo^bl, i)
	bq = bp + bm
	j = 7
	br = base.I32_rotl(bq^bn, j)
	bs = bj + br
	bt = aa + a7
	bu = base.I32_rotl(bc^bt, g)
	bv = a8 + bu
	bw = base.I32_rotl(aa^bv, h)
	bx = bw + bt
	by = base.I32_rotl(bx^bu, i)
	bz = base.I32_rotl(bs^by, g)
	bA = Z + a6
	bB = base.I32_rotl(a4^bA, g)
	bC = bb + bB
	bD = base.I32_rotl(Z^bC, h)
	bE = bD + bA
	bF = base.I32_rotl(bE^bB, i)
	bG = bF + bC
	bH = bz + bG
	bI = base.I32_rotl(bH^br, h)
	ac = bI + bs
	ad = base.I32_rotl(ac^bz, i)
	ae = ad + bH
	bJ = base.I32_rotl(ae^bI, j)
	bK = base.I32_rotl(bg^bj, i)
	bL = bK + bh
	bM = base.I32_rotl(bL^bi, j)
	bN = bx + bM
	bO = base.I32_rotl(bF^bN, g)
	bP = bq + bO
	bQ = base.I32_rotl(bP^bM, h)
	af = bQ + bN
	ag = base.I32_rotl(af^bO, i)
	ah = ag + bP
	bR = base.I32_rotl(ah^bQ, j)
	bS = bv + by
	bT = base.I32_rotl(bS^bw, j)
	bU = bE + bT
	bV = base.I32_rotl(bp^bU, g)
	bW = bL + bV
	bX = base.I32_rotl(bW^bT, h)
	ai = bX + bU
	aj = base.I32_rotl(ai^bV, i)
	ak = aj + bW
	bY = base.I32_rotl(ak^bX, j)
	bZ = base.I32_rotl(bD^bG, j)
	b0 = bZ + bo
	b1 = base.I32_rotl(bK^b0, g)
	b2 = bS + b1
	b3 = base.I32_rotl(b2^bZ, h)
	al = b3 + b0
	am = base.I32_rotl(al^b1, i)
	an = am + b2
	b4 = base.I32_rotl(an^b3, j)
	b5 = 2
	b6 = be - b5
	if uint32(b5) < uint32(b6) {
		Y = bJ
		Z = b4
		aa = bY
		ab = bR
		a2 = aj
		a3 = ah
		a4 = ag
		a5 = al
		a6 = ai
		a7 = af
		a8 = an
		a9 = am
		ba = ak
		bb = ae
		bc = ad
		bd = ac
		be = b6
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = am + aR
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad + aS
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ag + aT
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aj + N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ak + aU
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = an + aV
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ae + aW
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ah + aX
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bR + aY
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bY + aZ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b4 + a0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bJ + a1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac + 1797285236
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af + 2036477234
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai + 857760878
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1634760805
	b7 = 64
	if uint32(b7) <= uint32(B) {
		goto D
	}
	v = B
E:
	b8 = 0
	if B != 1 {
		goto F
	}
	O = b8
G:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(O+d))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	dY = dW ^ dX
	*(*uint8)(unsafe.Add(a, uint32(K+O))) = uint8(dY)
H:
	cc = B - v
	if cc != 0 {
		K = K + v
		L = L + v
		B = cc
		N = N + 1
		goto B
	}
	goto w
D:
	v = b7
	goto E
F:
	C = b8
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b9 = K + C
	ca = C + d
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	cb = L + C
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	dS = dQ ^ dR
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(dS)
	ao = 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ca+ao))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cb+ao))))
	dV = dT ^ dU
	*(*uint8)(unsafe.Add(a, uint32(b9+ao))) = uint8(dV)
	ap = C + 2
	if v&126 != ap {
		C = ap
		goto I
	}
	if v&1 == 0 {
		goto H
	}
	O = ap
	goto G
x:
	P = 0
	goto y
z:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ + 1
	goto A
i:
	w = dw
	goto j
k:
	E = dx
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dy = Q + E
	dz = E + e
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	dA = R + E
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	d4 = d2 ^ d3
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(d4)
	aK = 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(dz+aK))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(dA+aK))))
	d7 = d5 ^ d6
	*(*uint8)(unsafe.Add(a, uint32(dy+aK))) = uint8(d7)
	aL = E + 2
	if w&126 != aL {
		E = aL
		goto J
	}
	if w&1 == 0 {
		goto m
	}
	T = aL
	goto l
n:
	F = dC
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dD = F + aq
	dE = F + b
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(dE+48))))
	dF = F + ar
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	ed = eb ^ ec
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(ed)
	dG = 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(dE+49))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(dF+dG))))
	eg = ee ^ ef
	*(*uint8)(unsafe.Add(a, uint32(dD+dG))) = uint8(eg)
	aM = F + 2
	if r&62 != aM {
		F = aM
		goto K
	}
	if r&1 == 0 {
		goto p
	}
	U = aM
	goto o
}
func Fn11742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, y, d, z, A, j, B, c, C, D, E, F, G, k, H, l int32
	var I, J, K, n, L, N, O, P, Q, o, R, S, T, U, V, W int32
	var X, Y, p, Z, aa, q, ab, r, ac, s, ad, ae, af, ag, h, t int32
	var ah, u, ai, aj, ak, al, am, an, i, ao, v, ap, aq, ar, w, as int32
	var at, au, av, aw, x, ax, ay, az, aA, aB, e, f, aC, aD, aE, aF int32
	_, _, _, _, _, _ = N, R, ad, ai, ak, aE
	g = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	if l1 == g {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn6284(m, 12971968)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8411063)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524320, k, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = g
	f = c
b:
	aC = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn7772(m, aC)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aE = Fn6285(m, f)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8411063)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 786690, j, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		e = g
		f = g
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	l = Fn7775(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	if l == 0 {
		goto g
	}
	switch l2 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8411063)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 100, w, w)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = g
	f = c
	goto b
d:
	m.StepsLeft = a - 1
	D = Fn6299(m, c, 108, 3, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < D {
		goto f
	}
	goto e
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8411063)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524301, n, n)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = g
	f = c
	goto b
i:
	m.StepsLeft = a - 1
	at = Fn7796(m, 12993512, c, d+12)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	aA = Fn7590(m, ay, az)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = aA
	f = c
	goto b
h:
	m.StepsLeft = a - 1
	N = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn11738(m, c, d+12)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto k
	}
	h = g
l:
	m.StepsLeft = a - 1
	t = Fn11696(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if t < 0 {
		goto m
	}
	u = 8388607
n:
	if base.B2i32(h == 0)|base.B2i32(u&t != 108) == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	ak = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8411063)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if h == 0 {
		goto p
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524297, v, v)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = 0
	f = c
	goto b
k:
	o = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn6283(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	V = Fn7590(m, T, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn7772(m, X)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn7775(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = p
	if p == 0 {
		goto s
	}
	s = o + 1
	m.StepsLeft = a - 1
	ad = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn11738(m, c, d+12)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		o = s
		goto q
	}
	h = s
	goto l
r:
	e = 0
	f = c
	goto b
s:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, q, 8411063)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524301, r, r)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = q
	f = c
	goto b
m:
	u = 2147483647
	goto n
o:
	m.StepsLeft = a - 1
	ai = Fn6281(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = h
	f = c
	goto b
p:
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 135, i, i)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = i
	f = c
	goto b
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8411063)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 135, x, x)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = g
	f = c
	goto b
}
func Fn11954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, A, e, d, B, C, D, q, E, F, G, r, H, I int32
	var J, s, K, L, t, N, O, i, u, c, P, Q, R, v, S, T int32
	var U, V, W, X, Y, f, Z, aa, ab, ac, ad, w, ae, af, ag, x int32
	var ah, ai, aj, ak, g, al, am, an, ao, ap, aq, ar, as, at, au, y int32
	var av, aw, ax, j, k, ay, az, z, aA, aB, aC, aD, l, h, aE, aF int32
	var aG, aH, aI, aJ int32
	_, _, _ = V, aa, af
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o == n {
		goto g
	}
h:
	if l2 != 0 {
		goto i
	}
	e = 149
j:
	if e == -1 {
		goto k
	}
	u = 0
	m.StepsLeft = a - 1
	c = Fn7950(m, u, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	T = Fn7941(m, c, 26)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		j = n
		k = 120
		goto b
	}
	m.StepsLeft = a - 1
	V = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn6530(m, e)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn8524(m, 0, X, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	ac = Fn6530(m, e)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn7985(m, ac)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn6281(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if w == 0 {
		goto n
	}
	x = w
o:
	m.StepsLeft = a - 1
	ah = Fn7046(m, x, l3, -1, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
p:
	if g == 0 {
		j = f
		k = 524301
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+20))
	am = *(*int32)(unsafe.Add(b, uint32(al)+4))
	an = *(*int32)(unsafe.Add(b, uint32(am)+4))
	m.StepsLeft = a - 1
	Fn7994(m, an)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	*(*int32)(unsafe.Add(b, uint32(aq)+4)) = g
	ar = *(*int32)(unsafe.Add(b, uint32(c)+20))
	as = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	at = *(*int32)(unsafe.Add(b, uint32(as)+8))
	m.StepsLeft = a - 1
	Fn6388(m, at)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn10766(m, g, 12997292, l4, -1, l1, 0)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(b, uint32(aw)+4))
	*(*int32)(unsafe.Add(b, uint32(ax)+8)) = y
	if y != 0 {
		goto q
	}
	j = f
	k = 103
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8411153)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, k, z, z)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7951(m, c)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8499(m, j)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = 0
c:
	h = l
r:
	if h == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	aF = Fn6231(m, aE, h)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto d
	}
	m.StepsLeft = a
	return 1
e:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	p = Fn6223(m, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	if p == 0 {
		goto e
	}
	goto h
a:
	m.StepsLeft = a
	return 0
d:
	if o == 0 {
		goto s
	}
t:
	m.StepsLeft = a - 1
	Fn7951(m, h)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
i:
	e = l2
	goto j
k:
	m.StepsLeft = a - 1
	d = Fn6557(m, 12995392)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	F = Fn6528(m, 21)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = F
	m.StepsLeft = a - 1
	r = Fn6390(m, 4)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = r
	if r != 0 {
		goto v
	}
	s = 524301
w:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8766906)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, s, t, t)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7951(m, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
f:
	h = i
	goto r
u:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8766906)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 524301, q, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	goto f
v:
	m.StepsLeft = a - 1
	I = Fn6619(m, l1, 12997292, d+20)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		i = d
		goto f
	}
	s = 100
	goto w
l:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8411153)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 524301, v, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = 0
	goto c
q:
	m.StepsLeft = a - 1
	Fn8499(m, f)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = c
	goto c
n:
	m.StepsLeft = a - 1
	aj = Fn7041(m, e, l3, 0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
	goto p
m:
	m.StepsLeft = a - 1
	aa = Fn6281(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = f
	goto o
s:
	aH = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6219(m, aH)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto t
}
func Fn12080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var I, g, h, b, s, J, t, u, K, L, N, v, O, P, n, Q int32
	var R, S, i, w, T, x, U, y, V, z, W, A, c, e, X, Y int32
	var Z, f, B, o, C, p, j, q, aa, r, k, l, ab, ac, ad, D int32
	var E, ae, af, F, ag, ah, ai, G, H, aj, ak int32
	I = m.G0
	g = I - 16
	m.G0 = g
	h = l0 + 20
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = h + int32(uint32(b)>>3)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = 1
	u = b & 7
	K = int32(int64(J) | int64(t<<(uint(u)%32)))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(K)
	if base.B2i32(l3 == 0)|base.B2i32(uint32(b) < 192) != 0 {
		c = b
		e = l1 + t
		goto a
	}
	if b&32 == 0 {
		goto c
	}
	if b&16 == 0 {
		goto d
	}
	if b&8 == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	i = 63
	w = S & i
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	x = T & i
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	y = U & i
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	z = V & i
	if b&4 == 0 {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	A = 6
	c = W&63 | (b<<30&1073741824 | z<<24 | y<<18 | x<<12 | w<<(uint(A)%32))
	e = l1 + A
a:
	if l2 == 0 {
		goto b
	}
	if l3|l4 != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ai+c)+256)))
	H = h + int32(uint32(G)>>3)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ak = int32(int64(aj) | int64(int32(1)<<(uint(G&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ak)
b:
	m.G0 = g + 16
	m.StepsLeft = d
	return e
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = b<<6&1984 | L&63
	e = l1 + 2
	goto a
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	v = 63
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = N&v | (b<<12&61440 | O&v<<6)
	e = l1 + 3
	goto a
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	n = 63
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	c = P&n | (Q&n<<12 | u<<18 | R&n<<6)
	e = l1 + 4
	goto a
f:
	c = b<<24&50331648 | z<<18 | y<<12 | x<<6 | w
	e = l1 + 5
	goto a
g:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&33554430)+uint32(_consts[42]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<8+10930336+c&127<<1))))
	Z = *(*int32)(unsafe.Add(a, uint32(Y*12)+uint32(_consts[43])))
	f = Z + c
	if l3 != 0 {
		goto h
	}
	if 255 < uint32(f) {
		goto b
	}
	F = h + int32(uint32(f)>>3)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ah = int32(int64(ag) | int64(int32(1)<<(uint(f&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ah)
	goto b
h:
	B = g + 10
	o = 0
	C = *(*int32)(unsafe.Add(a, _consts[44]))
	if o < C {
		goto i
	}
	p = o
j:
	j = o
	q = 10886048
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if j != p {
		goto l
	}
	r = p
m:
	k = f
	l = r
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if 0 < l {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[45])))
	ad = ac | k
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ad)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	E = h + int32(uint32(D)>>3)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(int64(ae) | int64(int32(1)<<(uint(D&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(af)
	goto b
i:
	p = C
	goto j
p:
	j = j + 1
	q = q + 4
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if aa < f {
		goto p
	}
	r = j
	goto m
o:
	ab = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(B+l))) = uint8(ab)
	k = int32(uint32(k) >> 6)
	l = l - 1
	goto n
}
func Fn12216(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, x, y, z, A, j, B, C, D, E, F, G, H, k, c int32
	var l, n, I, d, J, K, L, N, O, P, f, o, Q, R, S, T int32
	var U, V, W, g, X, Y, p, Z, aa, ab, ac, ad, q, r, s, t int32
	var u, ae, af, ag, ah, e, v, ai, aj, h, ak, al, am, an, ao, ap int32
	var aq, ar, as int32
	_, _, _, _, _ = B, K, ag, ap, ar
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i&1 != 0 {
		goto e
	}
	j = i
f:
	if j&2 != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto h
	}
	g = 23
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = g
	m.StepsLeft = b - 1
	X = Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = X
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Z | 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r&q != 0 {
		goto j
	}
	s = 2
k:
	t = r & 8
	if t != 0 {
		goto l
	}
	u = s
m:
	m.StepsLeft = b - 1
	ae = Fn12181(m, l0, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	switch ae {
	case 0:
		goto n
	case 1:
		goto d
	default:
	}
	m.StepsLeft = b - 1
	ar = Fn12178(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return -1
c:
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, _consts[46]))
	x = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	y = Fn12177(m, l0, w, 8, x, 9, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = A
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	B = Fn12178(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D&8 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[46]))
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	G = Fn12177(m, l0, E, 8, F, 9, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k
	m.StepsLeft = b
	return k
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(n) < uint32(c) {
		goto o
	}
	f = c
	o = l
p:
	if f != 0 {
		goto q
	}
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = S - T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = U + V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(W), float64(1.015))) + 23
	goto i
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	d = Fn4985(m, l, I+(c+n))
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
		N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = N + O
		P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = P
		o = d
		goto p
	}
	m.StepsLeft = b - 1
	K = Fn12178(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, o+Q, R, f)
	goto r
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto s
	}
	h = p
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = h
	al = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = al + (ak - h)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = am - an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ao&8 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ap = Fn12178(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
n:
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ag = Fn12178(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	s = 3
	goto k
l:
	u = q
	goto m
s:
	if e != 0 {
		goto u
	}
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = aj
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	base.MemoryCopy(m, v, v+ai-e, e)
	goto v
}
func Fn12321(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, j, H, e, I, J, k, l, K, n, f, L, N, o int32
	var p, O, q, r, g, P, s, Q, R, t, S, u, T, h, v, i int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai int32
	var aj, ak, al, am, an, x, y, z, A, B, C, D, E, F, ao int32
	_ = ag
	d = 0
	G = m.G0
	c = G - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto g
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn690(m, e, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		x = e
		y = k
		goto d
	}
	n = l
i:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn690(m, f, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		x = f
		y = o
		goto d
	}
	q = p
k:
	r = 13447540
	if j == 2 {
		h = r
		goto c
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	Q = Fn697(m, g, c+284, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto n
	}
	z = g
	A = s
	B = 1
o:
	C = B
	D = z
	E = A
	F = 9
p:
	m.StepsLeft = b - 1
	Fn673(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = d
		E = d
		F = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	z = x
	A = y
	B = 4
	goto o
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	n = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	q = N
	goto k
c:
	*(*int32)(unsafe.Add(a, _consts[48])) = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c+272))) = i
	m.StepsLeft = b - 1
	V = Fn12317(m, c+280, n)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn12317(m, c+276, q)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ad = Fn12284(m, ab, ac, c+272, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	aj = Fn12277(m, ai, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
b:
	m.StepsLeft = b - 1
	Fn12262(m, c+280)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12262(m, c+276)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12262(m, c+272)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[48])) = 0
	goto e
f:
	if 0 <= u {
		h = c + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn680(m, 3, 8756079, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = S
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = r
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8736285, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8736285, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	af = *(*int32)(unsafe.Add(a, _consts[50]))
	w = 0
	m.StepsLeft = b - 1
	ag = Fn528(m, af, w, 8547466, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12322(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, j, H, e, I, J, k, l, K, n, f, L, N, o int32
	var p, O, q, r, g, P, s, Q, R, t, S, u, T, h, v, i int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai int32
	var aj, ak, al, am, an, x, y, z, A, B, C, D, E, F, ao int32
	_ = ag
	d = 0
	G = m.G0
	c = G - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto g
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn690(m, e, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		x = e
		y = k
		goto d
	}
	n = l
i:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn690(m, f, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		x = f
		y = o
		goto d
	}
	q = p
k:
	r = 13447540
	if j == 2 {
		h = r
		goto c
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	Q = Fn697(m, g, c+284, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto n
	}
	z = g
	A = s
	B = 1
o:
	C = B
	D = z
	E = A
	F = 9
p:
	m.StepsLeft = b - 1
	Fn673(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = d
		E = d
		F = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	z = x
	A = y
	B = 4
	goto o
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	n = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	q = N
	goto k
c:
	*(*int32)(unsafe.Add(a, _consts[48])) = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c+272))) = i
	m.StepsLeft = b - 1
	V = Fn12317(m, c+280, n)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn12317(m, c+276, q)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ad = Fn12287(m, ab, ac, c+272, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	aj = Fn12277(m, ai, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
b:
	m.StepsLeft = b - 1
	Fn12262(m, c+280)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12262(m, c+276)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12262(m, c+272)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[48])) = 0
	goto e
f:
	if 0 <= u {
		h = c + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn680(m, 3, 8756079, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = S
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = r
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8736285, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8736285, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	af = *(*int32)(unsafe.Add(a, _consts[50]))
	w = 0
	m.StepsLeft = b - 1
	ag = Fn528(m, af, w, 8547451, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, o, p, f, q, r, s, g, t, u, v, h, w, x int32
	var d, y, z, A, B, C, i, D, E, F, j, G, H, e, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, k, ae int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto e
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto f
	}
	if c != 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if l != 1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn12590(m, n, o, 14)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = q | 4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if r&16 == 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if t&1 != 0 {
		goto i
	}
	h = g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto k
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
b:
	m.StepsLeft = b
	return l2
c:
	m.StepsLeft = b
	return l1 + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8164
	goto c
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12590(m, ac, l1, 27)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = ae | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8155
	m.StepsLeft = b
	return l1
e:
	switch c - 32 {
	case 0:
		goto f
	case 1:
		goto d
	case 2:
		goto l
	default:
	}
	if c == 39 {
		goto m
	}
	if c != 62 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8138
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if B&16 == 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if D&1 != 0 {
		goto p
	}
	j = i
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto r
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = K
	goto c
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn12705(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	Fn12706(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = v
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12590(m, U, l1, 33)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if W&16 == 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	aa = Fn12592(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8161
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12590(m, L, l1, 33)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if O&16 == 0 {
		goto v
	}
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	S = Fn12592(m, Q, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8160
	goto c
n:
	m.StepsLeft = b - 1
	Fn12705(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn12706(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = F
	goto q
r:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
v:
	m.StepsLeft = b - 1
	Fn12705(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	goto b
s:
	m.StepsLeft = b - 1
	Fn12705(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	goto b
}
func Fn12650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, g, F, G, H, h, I, i, J, K, L, N, j, O, k, P int32
	var Q, R, S, T, U, V, l, W, n, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, o, ag, ah, ai, p, aj, ak, f, al, am, an, d int32
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn12604(m, l0, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto j
	}
	g = c
k:
	d = g
b:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return c + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
e:
	c = c + 1
	goto h
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = c
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ae&16 == 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+44)))
	if ag&1 != 0 {
		goto o
	}
	p = o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto q
	}
	base.MemoryFill(m, f, int32(0), int32(48))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = an
	goto c
r:
	m.StepsLeft = b - 1
	T = Fn12604(m, l0, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		d = l2
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	n = Fn12528(m, V, l, W-l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8175
	goto c
f:
	m.StepsLeft = b - 1
	K = Fn12604(m, l0, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		d = l2
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	k = Fn12528(m, N, j, O-j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8180
	goto c
g:
	if e == 62 {
		goto s
	}
	if e == 47 {
		goto r
	}
	if e != 32 {
		goto e
	}
	goto f
i:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 13 < uint32(e) {
		goto g
	}
	if e != 0 {
		goto t
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if q == 1 {
		goto u
	}
	m.StepsLeft = b - 1
	x = Fn12604(m, l0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	z = Fn12603(m, l0, 10548880, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = l2
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12590(m, B, c, 45)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
t:
	if int32(1)<<(uint(e)%32)&13824 == 0 {
		goto g
	}
	goto f
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	Fn12590(m, t, v, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return l2
	}
a:
	m.StepsLeft = b
	return 0
j:
	g = l2
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8138
	m.StepsLeft = b - 1
	F = Fn12604(m, l0, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = l2
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	i = Fn12528(m, H, h, I-h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn12705(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn12706(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = ai
	goto p
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if am != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn13377(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, B, C, D, E, n, o, p, F, G, H, i, q, r, s int32
	var I, J, K, t, L, N, u, O, P, j, k, Q, d, e, R, S int32
	var T, g, U, V, f, W, v, w, x, y, X, Y, l, Z, h, aa int32
	var z int32
	_ = O
	A = m.G0
	b = A - 96
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	C = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	m.StepsLeft = c - 1
	D = Fn710(m, B, 8938333, b+32)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = n - 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == 0 {
		u = i
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if L == i {
		u = t
		goto d
	}
	m.StepsLeft = c - 1
	Fn12408(m, 4, 1)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	m.StepsLeft = c - 1
	Fn4475(m, 0, 8788935, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8382
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 80
	m.StepsLeft = c - 1
	O = Fn13372(m, b+48, o, i, u)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	h = Z
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&64 != 0 {
		goto j
	}
	z = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(r)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	m.StepsLeft = c - 1
	Fn4475(m, 0, 8788935, b+16)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	k = 0
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(j+Q)+16)) = uint8(k)
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if d == k {
		h = k
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(R) <= uint32(e) {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 1 {
		goto e
	}
	m.StepsLeft = c - 1
	g = Fn4989(m, d, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V & -513
	l = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	h = l
	goto c
l:
	h = d
	goto c
e:
	m.StepsLeft = c - 1
	f = Fn4984(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(v) {
		goto m
	}
	w = v
n:
	x = w + 1
	if x != 0 {
		goto o
	}
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		l = f
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y - 1
	l = f
	goto f
m:
	w = e
	goto n
o:
	y = 16
	base.MemoryCopy(m, f+y, d+y, x)
	goto p
j:
	z = 6
	goto k
}
func Fn13549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, e, f, j, v, w, x, y, g, k, z, A, B, l, C int32
	var D, E, n, F, G, H, I, J, K, L, c, N, O, P, Q, R int32
	var S, T, o, U, p, V, q, W, r, X, Y, Z, aa, s, ab, h int32
	var i, ac, t, ad int32
	var ae, af, ag, ah int64
	_, _, _ = J, S, Y
	u = m.G0
	d = u - 32
	m.G0 = d
	e = d + 20
	f = -264
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = f + 12
	if j == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	if v != l1 {
		f = j
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(e))) = ae
f:
	y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if y == 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch D - 6 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn4670(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
i:
	if l2&268435456 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Y = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
c:
	if l3 == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aa != 7 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l2&134217728 != 0 {
		goto m
	}
	if s != 2 {
		goto a
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	h = Fn4506(m, ab, 8443218, 7)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if t&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	af = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	goto f
g:
	g = -264
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = g + 12
	if k == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	if z != 516 {
		g = k
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(e))) = ag
q:
	goto h
p:
	B = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	ah = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	goto q
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(E)+16))
	F = *(*int32)(unsafe.Add(a, uint32(n)+224))
	if F != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4652(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if l2&268435456 != 0 {
		goto r
	}
	if l2&134217728 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
b:
	m.StepsLeft = b
	return
r:
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	J = Fn528(m, I, 0, 8706644, d+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	P = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == -1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	r = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto c
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	R = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	S = Fn528(m, R, 0, 8924064, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	p = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	if o&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
x:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
m:
	if s == 1 {
		goto n
	}
	goto a
	goto a
}
func Fn13686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, s, ae, i, t, af, ag, u, f, v, d, w, x, ah, g, ai int32
	var aj, j, y, z, k, A, ak, B, C, D, E, F, G, H, I, h int32
	var J, K, L, al, N, am, O, P, e, l, n, Q, o, R, S, p int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, an, q, r, ao, ap, c int32
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	s = Fn13685(m, l0, l1, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if s != 0 {
		c = s
		goto a
	}
	i = 1024
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = i
	t = l2 + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = t
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = i
	f = l0 + 288
	v = ag
	d = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = v
	if u == 0 {
		goto d
	}
	z = f
	k = d
e:
	m.StepsLeft = b - 1
	A = Fn12181(m, l0+232, 4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if A == C {
		u = D
		f = z
		v = B
		d = k
		goto c
	}
	E = D
	F = A
	G = B
	H = k
f:
	I = E
	h = F
	J = H
	K = base.B2i32(G == 0)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	L = J - I
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = L
	if 2147483647 <= uint32(L+l3) {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if al == 0 {
		goto i
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = P
	if base.B2i32(h == 1)&K == P {
		c = h
		goto a
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 16384 < uint32(l) {
		c = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if n&15 != 8 {
		c = e
		goto a
	}
	Q = n & 240
	if 112 < uint32(Q) {
		c = e
		goto a
	}
	o = int32(uint32(n) >> 4)
	R = int32(128) << (uint(o) % 32)
	if uint32(R) < uint32(l) {
		c = e
		goto a
	}
	S = o << 12
	p = o - 1
	T = Q + 8
	U = S ^ -2048
	V = S | 2048
	W = R
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = T - 16
	Y = 4096
	Z = U + Y
	aa = V - Y
	if p == 0 {
		goto l
	}
	ab = 1
	ac = int32(uint32(W) >> (uint(ab) % 32))
	if uint32(l) <= uint32(ac) {
		p = p - ab
		T = X
		U = Z
		V = aa
		W = ac
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(X)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	q = an & 224
	r = 31
	ao = base.I32_div_u_s(q+aa, r)
	ap = q | (q - ao*r - Z) ^ r
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(ap)
	c = e
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
d:
	w = 0
	if l3+d < w {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == 0 {
		goto n
	}
	j = x
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = j + 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = y
	z = j
	k = y + d
	goto e
m:
	E = w
	F = -4
	G = 0
	H = d
	goto f
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	m.StepsLeft = b - 1
	g = Fn13642(m, l0, ah+4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		j = g
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	I = aj
	h = -4
	J = d
	K = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8619642
	m.StepsLeft = b
	return -4
i:
	N = h + 7
	if uint32(N) <= 9 {
		goto p
	}
	O = 8696835
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = O
	goto j
p:
	am = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[58])))
	O = am
	goto q
}
func Fn13840(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, O, w, d, c, P, x, Q, y, R, z, A, S, B, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, C, ad, D, p, ae, i, q, af int32
	var ag, ah, r, j, f, ai, aj, E, F, G, H, ak, al, s, I, am int32
	var an, g, ao, ap, t, aq, k, ar, as, l, n, u, at, h, o, v int32
	var au, av, aw, J, ax, K, L, ay, N int32
	e = 0
	O = m.G0
	w = 16
	d = O - w
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn4996(m, w)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	H = -1
g:
	s = H
d:
	if s == 0 {
		goto h
	}
	N = e
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return N
c:
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = -1
	goto d
b:
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		s = -1
		goto d
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	x = Fn13628(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = x
	if x != 0 {
		goto c
	}
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn13628(m, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if y < 0 {
		z = -1
		goto k
	}
	if y&128 != 0 {
		goto j
	}
	z = 0
k:
	if z != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	A = Fn13836(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = A
	if A == -1 {
		goto c
	}
	m.StepsLeft = a - 1
	B = Fn13836(m, l0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = B
	if B == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	V = Fn13564(m, 4, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Z = Fn13564(m, X<<2, Y)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	C = Fn4996(m, ab*ac<<2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = C
	if C == 0 {
		goto b
	}
	D = e
	p = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if !(p < ae) {
		*(*int32)(unsafe.Add(b, uint32(d+12))) = c
		H = 0
		goto g
	}
	i = 0
	q = D
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i < af {
		goto n
	}
	D = q
	p = p + 1
	goto l
o:
	i = i + 8
	q = f
	goto m
n:
	m.StepsLeft = a - 1
	ag = Fn13628(m, l0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = i
	j = 7
	f = q
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == -1 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r < ai {
		goto q
	}
	F = f
r:
	G = 1
	r = r + G
	j = j - G
	f = F
	goto p
q:
	aj = *(*int32)(unsafe.Add(b, uint32(c)+12))
	E = 1
	*(*int32)(unsafe.Add(b, uint32(aj+f<<2))) = int32(uint32(ag)>>(uint(j)%32)) & E
	F = f + E
	goto r
h:
	I = *(*int32)(unsafe.Add(b, uint32(d)+12))
	am = *(*int32)(unsafe.Add(b, uint32(I)+4))
	an = *(*int32)(unsafe.Add(b, uint32(I)+8))
	m.StepsLeft = a - 1
	g = Fn13571(m, am, an)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	t = 255
	m.StepsLeft = a - 1
	aq = Fn13580(m, g, t, t, t, 0)
	b = m.M
	a = m.StepsLeft
	k = 0
	m.StepsLeft = a - 1
	ar = Fn13580(m, g, k, k, k, k)
	b = m.M
	a = m.StepsLeft
	as = *(*int32)(unsafe.Add(b, uint32(d)+12))
	l = as
	n = e
	u = e
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if at <= n {
		K = l
		L = g
		goto e
	}
	h = 0
	o = l
	v = u << 2
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if h < au {
		goto v
	}
	l = o
	n = n + 1
	u = h + u
	goto t
e:
	m.StepsLeft = a - 1
	Fn13838(m, K)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = L
	goto i
s:
	ap = *(*int32)(unsafe.Add(b, uint32(d)+12))
	K = ap
	L = 0
	goto e
v:
	av = *(*int32)(unsafe.Add(b, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(b, uint32(av+v)))
	if aw == 1 {
		goto w
	}
	J = ar
x:
	m.StepsLeft = a - 1
	Fn13585(m, g, h, n, J)
	b = m.M
	a = m.StepsLeft
	ax = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = h + 1
	o = ax
	v = v + 4
	goto u
w:
	J = aq
	goto x
}
func Fn13928(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aJ, ab, aK, L, e, aL, aM, q, aN, ac, ad, N, O, ae, af int32
	var aO, aP, ag, r, ah, s, ai, aj, P, ak, aQ, d, t, aR, Q, u int32
	var aS, al, am, R, S, an, ao, aT, aU, ap, v, aq, w, ar, aV, aW int32
	var T, as, aX, at, au, av, x, y, z, A, B, aY, U, aZ, aw, c int32
	var k, a0, a1, f, C, a2, a3, V, D, a4, a5, a6, a7, E, F, G int32
	var H, ax, a8, l, ay, az, aA, aB, g, h, i, n, o, a9, ba, bb int32
	var aC, bc, aD, bd, aE, be, aF, W, X, p, aG, I, J, K, Y, Z int32
	var aH, bf, aa, bg, aI, bh int32
	j = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aJ != 2 {
		goto j
	}
	L = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL == 8 {
		goto k
	}
	P = e
l:
	ak = 1
	if P == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = ak
	au = L
	av = aQ + 16
n:
	x = 0
	y = at
	z = au
	A = av
	B = 3
b:
	m.StepsLeft = b - 1
	Fn673(m, B, y, A, x, z)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto h
	}
	m.StepsLeft = b
	return
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = 40
	c = *(*int32)(unsafe.Add(a, uint32(aZ-aw)))
	k = *(*int32)(unsafe.Add(a, uint32(U-aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = k
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if a0 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	if a1 != 0 {
		goto d
	}
	f = 0
	C = 5156
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a2 <= f {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	if a3 != 0 {
		goto p
	}
	D = k + C
	a4 = *(*int32)(unsafe.Add(a, uint32(D+1044)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D-3092)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D-4116)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D-5140)))
	E = a4
	F = a5
	G = a6
	H = a7
q:
	ax = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if a8 == ax {
		goto r
	}
	Y = G<<8 + H<<16 + F + E<<24
i:
	*(*int32)(unsafe.Add(a, uint32(C+c))) = Y
	f = f + 1
	C = C + 4
	goto o
j:
	ab = 2
	m.StepsLeft = b - 1
	Fn672(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		x = j
		y = j
		z = j
		A = j
		B = 1
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	t = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR == 8 {
		goto s
	}
	T = d
t:
	as = 2
	if T == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = as
	au = t
	av = aX + 16
	goto n
k:
	if e == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if q == e {
		d = e
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aN&1 != 0 {
		goto w
	}
	ag = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(r == e)
	if r == e {
		s = ah
		goto f
	}
	if r != 0 {
		ag = r
		goto x
	}
	s = ah
f:
	ai = s
y:
	aj = *(*int32)(unsafe.Add(a, _consts[59]))
	if ai != 0 {
		d = aj
		goto e
	}
	P = aj
	goto l
v:
	d = 0
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ac == 0 {
		goto z
	}
	ad = ac + 1
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ad - 1
	ae = 0
	af = base.B2i32(O != ae)
	if O == ae {
		s = af
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+N)))
	if aP != e {
		ad = O
		N = N + 4
		goto A
	}
	s = af
	goto f
z:
	ai = 0
	goto y
m:
	x = 18
	y = ak
	z = L
	A = j
	B = 9
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		U = Q
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if u == d {
		U = Q
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aS&1 != 0 {
		goto B
	}
	ap = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(v == d)
	if v == d {
		w = aq
		goto g
	}
	if v != 0 {
		ap = v
		goto C
	}
	w = aq
g:
	ar = w
D:
	if ar != 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	T = aW
	goto t
B:
	al = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if al == 0 {
		goto F
	}
	am = al + 1
	R = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = am - 1
	an = 0
	ao = base.B2i32(S != an)
	if S == an {
		w = ao
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+R)))
	if aU != d {
		am = S
		R = R + 4
		goto G
	}
	w = ao
	goto g
F:
	ar = 0
	goto D
E:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	U = aV
	goto c
u:
	x = 18
	y = as
	z = t
	A = 0
	B = 9
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = Z - 16
	m.StepsLeft = b - 1
	Fn4652(m, aH)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(Z-8))) = aI
	*(*int32)(unsafe.Add(a, uint32(Z-12))) = bg
	*(*int32)(unsafe.Add(a, uint32(aH))) = aa
	if aI&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
p:
	V = 255
	E = int32(uint32(f) >> 24)
	F = f & V
	G = int32(uint32(f)>>8) & V
	H = int32(uint32(f)>>16) & V
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = 0
	if ay < l {
		goto J
	}
	az = ay
K:
	aA = -1
	aB = c + 6200
	g = aB
	h = ax
	i = aA
	n = aA
	o = 260100
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != az {
		goto M
	}
	if i == -1 {
		goto N
	}
	X = i
O:
	p = X << 2
	*(*int32)(unsafe.Add(a, uint32(c+1040+p))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(c+16)))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(c+2064)))) = F
	*(*int32)(unsafe.Add(a, uint32(p+aB))) = E
	*(*int32)(unsafe.Add(a, uint32(p+(c+3088)))) = 0
	aG = X
P:
	Y = aG
	goto i
J:
	az = l
	goto K
a:
	g = g + 4
	h = h + 1
	i = I
	n = J
	o = K
	goto L
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if a9 != 0 {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if h == ba {
		I = i
		J = n
		K = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aC = bb - G
	bc = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aD = bc - H
	bd = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aE = bd - F
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = be - E
	W = aC*aC + aD*aD + aE*aE + aF*aF
	if o <= W {
		I = i
		J = n
		K = o
		goto a
	}
	if W != 0 {
		I = i
		J = h
		K = W
		goto a
	}
	Y = h
	goto i
Q:
	I = h
	J = n
	K = o
	goto a
N:
	if l == 256 {
		aG = n
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
	X = l
	goto O
H:
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
	goto I
}
func Fn13929(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aK, ab, aL, L, e, aM, aN, q, aO, ac, ad, N, O, ae, af int32
	var aP, aQ, ag, r, ah, s, ai, aj, P, ak, aR, d, t, aS, Q, u int32
	var aT, al, am, R, S, an, ao, aU, aV, ap, v, aq, w, ar, aW, aX int32
	var T, as, aY, at, au, av, x, y, z, A, B, aZ, U, a0, aw, c int32
	var k, a1, a2, f, C, a3, a4, V, D, ax, a5, a6, a7, a8, E, F int32
	var G, H, ay, a9, l, az, aA, aB, aC, g, h, i, n, o, ba, bb int32
	var bc, aD, bd, aE, be, aF, bf, aG, W, X, p, aH, I, J, K, Y int32
	var Z, aI, bg, aa, bh, aJ, bi int32
	j = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 2 {
		goto j
	}
	L = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aM == 8 {
		goto k
	}
	P = e
l:
	ak = 1
	if P == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = ak
	au = L
	av = aR + 16
n:
	x = 0
	y = at
	z = au
	A = av
	B = 3
b:
	m.StepsLeft = b - 1
	Fn673(m, B, y, A, x, z)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto h
	}
	m.StepsLeft = b
	return
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = 40
	c = *(*int32)(unsafe.Add(a, uint32(a0-aw)))
	k = *(*int32)(unsafe.Add(a, uint32(U-aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if a1 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	if a2 != 0 {
		goto d
	}
	f = 0
	C = 4132
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a3 <= f {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	if a4 != 0 {
		goto p
	}
	D = k + C
	ax = 2068
	a5 = *(*int32)(unsafe.Add(a, uint32(D+ax)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D-ax)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D-3092)))
	a8 = *(*int32)(unsafe.Add(a, uint32(D-4116)))
	E = a5
	F = a6
	G = a7
	H = a8
q:
	ay = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if a9 == ay {
		goto r
	}
	Y = G<<8 + H<<16 + F + E<<24
i:
	*(*int32)(unsafe.Add(a, uint32(C+c))) = Y
	f = f + 1
	C = C + 4
	goto o
j:
	ab = 2
	m.StepsLeft = b - 1
	Fn672(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		x = j
		y = j
		z = j
		A = j
		B = 1
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	t = l0 - -64
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aS == 8 {
		goto s
	}
	T = d
t:
	as = 2
	if T == 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = as
	au = t
	av = aY + 16
	goto n
k:
	if e == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if q == e {
		d = e
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aO&1 != 0 {
		goto w
	}
	ag = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(r == e)
	if r == e {
		s = ah
		goto f
	}
	if r != 0 {
		ag = r
		goto x
	}
	s = ah
f:
	ai = s
y:
	aj = *(*int32)(unsafe.Add(a, _consts[59]))
	if ai != 0 {
		d = aj
		goto e
	}
	P = aj
	goto l
v:
	d = 0
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ac == 0 {
		goto z
	}
	ad = ac + 1
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ad - 1
	ae = 0
	af = base.B2i32(O != ae)
	if O == ae {
		s = af
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+N)))
	if aQ != e {
		ad = O
		N = N + 4
		goto A
	}
	s = af
	goto f
z:
	ai = 0
	goto y
m:
	x = 18
	y = ak
	z = L
	A = j
	B = 9
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		U = Q
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if u == d {
		U = Q
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aT&1 != 0 {
		goto B
	}
	ap = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(v == d)
	if v == d {
		w = aq
		goto g
	}
	if v != 0 {
		ap = v
		goto C
	}
	w = aq
g:
	ar = w
D:
	if ar != 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, _consts[59]))
	T = aX
	goto t
B:
	al = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if al == 0 {
		goto F
	}
	am = al + 1
	R = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = am - 1
	an = 0
	ao = base.B2i32(S != an)
	if S == an {
		w = ao
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+R)))
	if aV != d {
		am = S
		R = R + 4
		goto G
	}
	w = ao
	goto g
F:
	ar = 0
	goto D
E:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	U = aW
	goto c
u:
	x = 18
	y = as
	z = t
	A = 0
	B = 9
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aI = Z - 32
	m.StepsLeft = b - 1
	Fn4652(m, aI)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(Z-24))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z-28))) = bh
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	if aJ&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
p:
	V = 255
	E = int32(uint32(f) >> 24)
	F = f & V
	G = int32(uint32(f)>>8) & V
	H = int32(uint32(f)>>16) & V
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = 0
	if az < l {
		goto J
	}
	aA = az
K:
	aB = -1
	aC = c + 6200
	g = aC
	h = ay
	i = aB
	n = aB
	o = 260100
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != aA {
		goto M
	}
	if i == -1 {
		goto N
	}
	X = i
O:
	p = X << 2
	*(*int32)(unsafe.Add(a, uint32(c+1040+p))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(c+16)))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(c+2064)))) = F
	*(*int32)(unsafe.Add(a, uint32(p+aC))) = E
	*(*int32)(unsafe.Add(a, uint32(p+(c+3088)))) = 0
	aH = X
P:
	Y = aH
	goto i
J:
	aA = l
	goto K
a:
	g = g + 4
	h = h + 1
	i = I
	n = J
	o = K
	goto L
M:
	ba = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if ba != 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if h == bb {
		I = i
		J = n
		K = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aD = bc - G
	bd = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aE = bd - H
	be = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aF = be - F
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = bf - E
	W = aD*aD + aE*aE + aF*aF + aG*aG
	if o <= W {
		I = i
		J = n
		K = o
		goto a
	}
	if W != 0 {
		I = i
		J = h
		K = W
		goto a
	}
	Y = h
	goto i
Q:
	I = h
	J = n
	K = o
	goto a
N:
	if l == 256 {
		aH = n
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
	X = l
	goto O
H:
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi + 1
	goto I
}
func Fn13976(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ah, c, ai, J, aj, p, j, ak, al, q, am, K, L, w, x int32
	var N, O, an, ao, P, r, Q, s, R, ap, y, S, z, aq, ar, T int32
	var as, at, au, A, av, aw, U, ax, ay, B, V, az, aA, aB, aC, C int32
	var aD, aE, W, aF, aG, D, aH, X, Y, aI, aJ, e, f, g, h, i int32
	var aK, aL, E, aM, t, k, l, n, o, F, aN, Z, aa, G, ab, ac int32
	var H, aO, ad, ae, I, af, ag, u, v int32
	d = 0
	ah = m.G0
	c = ah - 32
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != 6 {
		goto k
	}
	p = l0 + 48
	j = *(*int32)(unsafe.Add(a, _consts[59]))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 8 {
		goto l
	}
	y = j
m:
	S = 1
	if y != 0 {
		goto n
	}
	e = 18
	f = p
	g = S
	h = d
	i = 9
a:
	m.StepsLeft = b - 1
	Fn673(m, i, g, h, e, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	t = *(*int32)(unsafe.Add(a, uint32(aM-40)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(k != n)|base.B2i32(l != o) == 0 {
		goto p
	}
	if o < l {
		goto q
	}
	F = o
r:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Z = aN - 1
	if F < Z {
		goto s
	}
	aa = Z
t:
	if l < o {
		goto u
	}
	G = o
v:
	ab = 0
	if ab < G {
		goto w
	}
	ac = ab
x:
	if n < k {
		goto y
	}
	H = n
z:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ad = aO - 1
	if H < ad {
		goto A
	}
	ae = ad
B:
	if k < n {
		goto C
	}
	I = n
D:
	af = 0
	if af < I {
		goto E
	}
	ag = af
F:
	u = ac
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa < u {
		goto f
	}
	v = ag
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v <= ae {
		goto I
	}
	u = u + 1
	goto G
J:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = aL
	goto e
k:
	J = 6
	m.StepsLeft = b - 1
	Fn672(m, J, J)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		e = 0
		f = d
		g = d
		h = d
		i = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	A = l0 + 80
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if av == 4 {
		goto K
	}
	U = 3
	m.StepsLeft = b - 1
	ax = Fn697(m, A, c+24, U)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != 0 {
		goto h
	}
	e = 0
	f = A
	g = U
	h = d
	i = 9
	goto a
n:
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = 0
	f = p
	g = S
	h = au + 16
	i = 3
	goto a
c:
	z = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 4 {
		goto L
	}
	T = 2
	m.StepsLeft = b - 1
	as = Fn697(m, z, c+28, T)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto g
	}
	e = 0
	f = z
	g = T
	h = d
	i = 9
	goto a
l:
	if j == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if q == j {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if am&1 != 0 {
		goto M
	}
	P = q
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(r == j)
	if r == j {
		s = Q
		goto d
	}
	if r != 0 {
		P = r
		goto N
	}
	s = Q
d:
	R = s
O:
	if R != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[59]))
	y = ap
	goto m
M:
	K = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if K == 0 {
		goto P
	}
	L = K + 1
	w = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = L - 1
	N = 0
	O = base.B2i32(x != N)
	if x == N {
		s = O
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+288))
	ao = *(*int32)(unsafe.Add(a, uint32(an+w)))
	if ao != j {
		L = x
		w = w + 4
		goto Q
	}
	s = O
	goto d
P:
	R = 0
	goto O
L:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	goto g
h:
	B = l0 + 96
	V = 4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if az == V {
		goto R
	}
	m.StepsLeft = b - 1
	aB = Fn697(m, B, c+20, 4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB != 0 {
		goto i
	}
	e = 0
	f = B
	g = V
	h = d
	i = 9
	goto a
K:
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	goto h
i:
	C = l0 + 112
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aD == 4 {
		goto S
	}
	W = 5
	m.StepsLeft = b - 1
	aF = Fn697(m, C, c+16, W)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto j
	}
	e = 0
	f = C
	g = W
	h = d
	i = 9
	goto a
R:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	goto i
j:
	D = l0 + 128
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aH == 4 {
		goto T
	}
	Y = 6
	m.StepsLeft = b - 1
	aI = Fn697(m, D, c+12, Y)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto J
	}
	e = 0
	f = D
	g = Y
	h = d
	i = 9
	goto a
S:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	goto j
T:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	E = X
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto o
f:
	goto U
p:
	m.StepsLeft = b - 1
	Fn13585(m, t, k, l, E)
	a = m.M
	b = m.StepsLeft
	goto f
q:
	F = l
	goto r
s:
	aa = F
	goto t
u:
	G = l
	goto v
w:
	ac = G
	goto x
y:
	H = k
	goto z
A:
	ae = H
	goto B
C:
	I = k
	goto D
E:
	ag = I
	goto F
I:
	m.StepsLeft = b - 1
	Fn13585(m, t, v, u, E)
	a = m.M
	b = m.StepsLeft
	v = v + 1
	goto H
}
func Fn14028(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ag, d, ah, G, ai, q, H, I, aj, r, ak, s, t, u, v int32
	var al, am, an, ao, ap, aq, J, c, l, j, ar, as, at, K, au, L int32
	var av, N, O, n, aw, ax, e, P, Q, ay, w, x, az, k, aA, aB int32
	var aC, R, aD, S, aE, T, U, o, aF, aG, f, V, W, aH, y, z int32
	var aI, g, h, i, X, aJ, aK, p, A, aL, aM, aN, aO int32
	var aP, aQ, Y, aR, aS, Z, aT, aU, aa, ab, ac, ad, B, C, D, ae float64
	var E, af, aV float64
	F = 0
	ag = m.G0
	d = ag - 176
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != 2 {
		goto h
	}
	q = l0 + 48
	H = 9
	I = 6
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj != 7 {
		s = I
		t = H
		u = q
		v = 1
		goto g
	}
	r = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 7 {
		goto i
	}
	s = I
	t = H
	u = r
	v = 2
g:
	m.StepsLeft = b - 1
	Fn673(m, t, v, 0, s, u)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = d + 176
	m.StepsLeft = b
	return
i:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != 6 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq == 6 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn680(m, 2, 8464829, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
h:
	G = 2
	m.StepsLeft = b - 1
	Fn672(m, G, G)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		s = F
		t = 1
		u = F
		v = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8464829, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	Fn679(m, 2, 8609450, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	Fn679(m, 1, 8609450, d+16)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
k:
	J = 0
	c = J
	l = J
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 6 {
		goto o
	}
	g = d + 32
	h = d + 128
	i = d + 80
	aT = *(*float64)(unsafe.Add(a, uint32(i)+32))
	aU = *(*float64)(unsafe.Add(a, uint32(i)+40))
	aa = *(*float64)(unsafe.Add(a, uint32(h)+32))
	ab = *(*float64)(unsafe.Add(a, uint32(h)+40))
	ac = *(*float64)(unsafe.Add(a, uint32(h)))
	ad = *(*float64)(unsafe.Add(a, uint32(h)+8))
	B = *(*float64)(unsafe.Add(a, uint32(i)))
	C = *(*float64)(unsafe.Add(a, uint32(i)+16))
	D = *(*float64)(unsafe.Add(a, uint32(i)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(h)+16))
	E = *(*float64)(unsafe.Add(a, uint32(i)+24))
	af = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_add(base.F64_mul(D, ae), base.F64_mul(E, af))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_add(base.F64_mul(B, ae), base.F64_mul(C, af))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(base.F64_mul(ac, D), base.F64_mul(ad, E))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_add(base.F64_mul(ac, B), base.F64_mul(ad, C))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_add(aU, base.F64_add(base.F64_mul(D, aa), base.F64_mul(E, ab)))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_add(aT, base.F64_add(base.F64_mul(B, aa), base.F64_mul(C, ab)))
	m.StepsLeft = b - 1
	X = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	m.StepsLeft = b - 1
	Fn4519(m, X)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	p = 0
	A = d + 32
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 6 {
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn732(m, l1, p, aV)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	p = p + 1
	A = A + 8
	goto p
o:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ar&4 != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = L + (av|c)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto c
	}
	n = O + L
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if c == aw {
		goto s
	}
t:
	N = n + 12
	goto r
u:
	if e != 0 {
		goto v
	}
w:
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aA&4 != 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = S + (aE|c)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto d
	}
	o = U + S
	aF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if c == aF {
		goto z
	}
A:
	T = o + 12
	goto y
e:
	goto u
c:
	e = 0
	goto e
q:
	as = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(as) <= uint32(c) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+16))
	K = at + c<<4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if au != 0 {
		e = K
		goto e
	}
	goto c
s:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ax == 0 {
		e = n
		goto e
	}
	goto t
v:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P == 10 {
		goto B
	}
	w = e
	x = P
C:
	if 2 < uint32((x-4)&255) {
		goto m
	}
	if x == 5 {
		goto D
	}
	m.StepsLeft = b - 1
	aQ = Fn4676(m, w)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Y = aQ
E:
	*(*float64)(unsafe.Add(a, uint32(d+128+l))) = Y
	goto w
B:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	w = Q + 8
	x = ay
	goto C
D:
	aP = *(*float64)(unsafe.Add(a, uint32(w)))
	Y = aP
	goto E
F:
	if f != 0 {
		goto G
	}
H:
	c = c + 1
	l = l + 8
	goto n
f:
	goto F
d:
	f = 0
	goto f
x:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(aB) <= uint32(c) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	R = aC + c<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aD != 0 {
		f = R
		goto f
	}
	goto d
z:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aG == 0 {
		f = o
		goto f
	}
	goto A
G:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V == 10 {
		goto I
	}
	y = f
	z = V
J:
	if 2 < uint32((z-4)&255) {
		goto l
	}
	if z == 5 {
		goto K
	}
	m.StepsLeft = b - 1
	aS = Fn4676(m, y)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Z = aS
L:
	*(*float64)(unsafe.Add(a, uint32(d+80+l))) = Z
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	y = W + 8
	z = aH
	goto J
K:
	aR = *(*float64)(unsafe.Add(a, uint32(y)))
	Z = aR
	goto L
}
func Fn14151(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, n, s, t, u, v, o, w, x, y, z, A, p, B, e, C int64
	var D, E, F, G, H, I, b, f, g, h, i, j, k, l, c int64
	var N, J, d, O, K, q, L int32
	r = 0
	N = m.G0
	J = 16
	d = N - J
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	K = l1 + J
	t = *(*int64)(unsafe.Add(a, uint32(K)+8))
	q = base.I32_wrap_i64(t) & 15
	if q != 0 {
		L = q << 3
		u = *(*int64)(unsafe.Add(a, uint32(K)))
		if 9 <= uint32(q) {
			v = int64(uint64(t) >> (uint(base.I64_extend_i32_u(128-L)) % 64))
			o = u
			w = n ^ (int64(uint64(v*5545529020109919103)>>31)|v*5659660229084708864)*-8663945395140668459
		} else {
			o = int64(uint64(u) >> (uint(base.I64_extend_i32_u(64-L)) % 64))
			w = n
		}
		x = w
		y = (o*-8601547726154366976|int64(uint64(o*-8663945395140668459)>>33))*5545529020109919103 ^ s
	} else {
		x = n
		y = s
	}
	z = base.I64_extend_i32_u(O)
	A = z ^ x
	p = y ^ z + A
	B = p + A
	e = 33
	C = -49064778989728563
	D = (int64(uint64(B)>>(uint(e)%64)) ^ B) * C
	E = -4265267296055464877
	F = (int64(uint64(D)>>(uint(e)%64)) ^ D) * E
	G = int64(uint64(F)>>(uint(e)%64)) ^ F
	H = (int64(uint64(p)>>(uint(e)%64)) ^ p) * C
	I = (int64(uint64(H)>>(uint(e)%64)) ^ H) * E
	b = G + (int64(uint64(I)>>(uint(e)%64)) ^ I)
	*(*int64)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b + G
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = b<<(uint(f)%64) | b&g<<(uint(h)%64) | (b&i<<(uint(j)%64) | b&k<<(uint(l)%64)) | (int64(uint64(b)>>(uint(l)%64))&k | int64(uint64(b)>>(uint(j)%64))&i | (int64(uint64(b)>>(uint(h)%64))&g | int64(uint64(b)>>(uint(f)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c<<(uint(f)%64) | c&g<<(uint(h)%64) | (c&i<<(uint(j)%64) | c&k<<(uint(l)%64)) | (int64(uint64(c)>>(uint(l)%64))&k | int64(uint64(c)>>(uint(j)%64))&i | (int64(uint64(c)>>(uint(h)%64))&g | int64(uint64(c)>>(uint(f)%64))))
	m.G0 = d + 16
	return
}
func Fn14167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, d, h, x, y, e, i, z, n, A, B, C, D, E, F int32
	var f, G, H, o, I, J, g, K, L, p, N, c, j, q, O, r int32
	var P, Q, s, R, k, t, u, S, v, T, U, V, W, X int32
	var Y int64
	_, _, _ = C, U, W
	l = 0
	w = m.G0
	d = w - 48
	m.G0 = d
	base.MemoryFill(m, l0, l, int32(576))
	if l1 == l {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4506(m, l1, 8743739, 4)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = l
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 10 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	e = y + 8
f:
	m.StepsLeft = b - 1
	i = Fn4506(m, l1, 8449889, 6)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if E == 10 {
		goto j
	}
	f = i
k:
	if e != 0 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H != 6 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if K&64 != 0 {
		c = g
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	c = g
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= 135 {
		goto o
	}
	if 257 <= uint32(j) {
		goto p
	}
	k = j
q:
	t = l0 + 576
	if k != 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&64 != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto d
	}
	if u&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	U = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, k)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	W = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
h:
	e = h
	goto f
i:
	if e == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 4 {
		goto u
	}
v:
	Y = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	C = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
u:
	n = 0
	m.StepsLeft = b - 1
	Fn17415(m, n, 8192, 8731882, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B != 4 {
		goto c
	}
	goto v
a:
	m.StepsLeft = b
	return
j:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	f = F + 8
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l4
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8563192, d+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	p = Fn4674(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	c = p
	goto g
m:
	o = 0
	m.StepsLeft = b - 1
	Fn17415(m, o, 8192, 8486558, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J != 6 {
		goto w
	}
	goto n
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto e
	}
	if q&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 136
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8730596, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
p:
	s = 256
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	m.StepsLeft = b - 1
	Fn17415(m, 0, 2, 8743772, d+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = s
	goto q
r:
	base.MemoryCopy(m, t, c+16, k)
	goto s
t:
	m.StepsLeft = b - 1
	Fn17682(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn14356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	b := m.M
	var l, D, f, c, a, e, d, n, h, o, E, p, q, r, s, F int32
	var t, u, v, w, i, x, j, y, z, A, B, k, G, C int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = l + D
	c = l2
	a = l
a:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if base.B2i32(uint32(f) <= uint32(a))|base.B2i32(uint32(l2+l3<<2) <= uint32(c)) == 0 {
		goto g
	}
	i = a
	x = c
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f - i
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	m.StepsLeft = g
	return (x - l2) >> 2
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	c = c + 4
	a = e
	goto a
d:
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	c = c + 4
	a = e
	goto a
i:
	if base.I32_extend8_s(d) < 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l4)))
	C = G
	goto d
j:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if 93 < uint32((j-33)&255) {
		k = -1
		goto e
	}
	if uint32(d) <= 70 {
		goto k
	}
	if base.B2i32(d == 73)|base.B2i32(125 < uint32(d)) != 0 {
		goto b
	}
	y = 11565472
	z = 188
	A = -13414
l:
	B = int32(*(*uint16)(unsafe.Add(b, uint32(A+(y+d*z+j<<1)))))
	if B != 0 {
		k = B
		goto e
	}
b:
	k = -1
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	c = c + 4
	a = a + 2
	goto a
g:
	e = a + 1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d - 14 {
	case 0:
		goto m
	case 1:
		t = e
		goto n
	default:
	}
	if d != 27 {
		goto o
	}
	if f-e <= 2 {
		goto p
	}
	q = a + 4
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if base.B2i32(r != 36)|base.B2i32(s != 41) != 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if F != 67 {
		goto f
	}
	t = q
n:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	a = t
	goto a
o:
	if 93 < uint32((d-33)&255) {
		goto i
	}
	w = *(*int32)(unsafe.Add(b, uint32(l4)))
	if w != 1 {
		C = w
		goto d
	}
	if e != f {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	i = f
	x = c + 4
	goto h
m:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	a = e
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	if r == 36 {
		goto q
	}
	u = a + 2
r:
	if s == 41 {
		goto s
	}
	v = u
t:
	c = c + 4
	a = v
	goto a
p:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	n = c + 4
	if uint32(f) <= uint32(e) {
		c = n
		a = e
		goto a
	}
	h = a + 2
	if uint32(h) < uint32(f) {
		goto u
	}
	o = h
v:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if E == 36 {
		goto w
	}
	p = h
x:
	c = n
	a = p
	goto a
u:
	o = a + 3
	goto v
w:
	p = o
	goto x
q:
	u = a + 3
	goto r
s:
	v = q
	goto t
k:
	if base.B2i32(d != 34)|base.B2i32(uint32(j) < 102) != 0 {
		y = 11538864
		z = 380
		A = -254
		goto l
	}
	goto b
	goto b
}
func Fn14386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	l := m.StepsLeft
	d := m.M
	var u, C, e, c, n, v, i, r, j, f, D, g, w, k, h, o int32
	var s, x, y, z, p, A, q, t, B, a, b int32
	u = *(*int32)(unsafe.Add(d, uint32(l0)))
	C = *(*int32)(unsafe.Add(d, uint32(l1)))
	e = u + C
	c = u
	n = 0
g:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if uint32(e) <= uint32(c) {
		goto d
	}
	v = l2 + n
	if uint32(l2+l3<<2) <= uint32(v) {
		goto d
	}
	i = c + 1
	r = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	j = base.I32_extend8_s(r)
	if 0 <= j {
		goto h
	}
	if 6 <= uint32((j+95)&255) {
		goto i
	}
	if uint32(e) <= uint32(i) {
		a = -1
		b = i
		goto a
	}
j:
	o = c + 2
	s = -1
	x = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	if 93 < uint32((x+95)&255) {
		a = s
		b = o
		goto a
	}
	y = r*94 + x
	if 23985 < uint32(y) {
		a = s
		b = o
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(d, uint32(y<<1)+uint32(_consts[64]))))
	if z == 0 {
		a = s
		b = o
		goto a
	}
	a = z
	b = o
a:
	*(*int32)(unsafe.Add(d, uint32(v))) = a
	c = b
	n = n + 4
	goto g
e:
	p = c + 4
	A = int32(*(*uint8)(unsafe.Add(d, uint32(c)+3)))
	if uint32((A+1)&255) < 162 {
		a = f
		b = p
		goto a
	}
	q = h*94 + A - 15134
	if g|base.B2i32(8852 <= uint32(q)) == 0 {
		t = 11741392
		goto f
	}
	if base.B2i32(g != 1)|base.B2i32(7811 <= uint32(q)) == 0 {
		t = 11758784
		goto f
	}
	if base.B2i32(g != 13)|base.B2i32(6750 < uint32(q)) != 0 {
		a = f
		b = p
		goto a
	}
	t = 11774096
f:
	B = int32(*(*uint16)(unsafe.Add(d, uint32(t+q<<1-322))))
	if B == 0 {
		a = f
		b = p
		goto a
	}
	a = B
	b = p
	goto a
b:
	if uint32(e) <= uint32(k) {
		a = f
		b = k
		goto a
	}
	goto e
d:
	*(*int32)(unsafe.Add(d, uint32(l1))) = e - c
	*(*int32)(unsafe.Add(d, uint32(l0))) = c
	m.StepsLeft = l
	return n >> 2
h:
	a = r
	b = i
	goto a
c:
	if base.B2i32(g != 13)|base.B2i32(231 < uint32(h))|base.B2i32(uint32(e) <= uint32(k)) != 0 {
		a = f
		b = k
		goto a
	}
	goto e
k:
	if g != 1 {
		goto c
	}
	if uint32(h) < 243 {
		goto b
	}
	goto c
i:
	if base.B2i32(base.B2i32(j == -61)|base.B2i32(59 < uint32((j+62)&255)) == 0)&base.B2i32(uint32(i) < uint32(e)) != 0 {
		goto j
	}
	f = -1
	if base.B2i32(j != -114)|base.B2i32(uint32(e) <= uint32(i)) != 0 {
		a = f
		b = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	g = D - 161
	w = c + 2
	if base.B2i32(13 < uint32(g))|base.B2i32(int32(1)<<(uint(g)%32)&8195 == 0)|base.B2i32(uint32(e) <= uint32(w)) != 0 {
		a = f
		b = w
		goto a
	}
	k = c + 3
	h = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	if uint32(h) < 161 {
		a = f
		b = k
		goto a
	}
	if g != 0 {
		goto k
	}
	if uint32(h) < 167 {
		goto b
	}
	if base.B2i32(h == 195)|base.B2i32(60 <= uint32((h+62)&255)) != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn14403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var o, z, e, b, c, j, g, k, h, p, A, B, C, l, q, r int32
	var s, t, u, v, n, i, w, x, d, D, y int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = o + z
	b = o
	c = l2
a:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(l2+l3<<2) <= uint32(c))|base.B2i32(uint32(e) <= uint32(b)) == 0 {
		goto g
	}
	k = b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - k
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = f
	return (c - l2) >> 2
d:
	b = h
	c = c + 4
	goto a
i:
	l = base.I32_extend8_s(g)
	q = 255
	r = (l - 33) & q
	if base.B2i32(8 < uint32(r))&base.B2i32(71 < uint32((l-48)&q))|base.B2i32(uint32(e) <= uint32(j)) == 0 {
		goto j
	}
	if l < 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = D
k:
	if y != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
l:
	b = j
	c = c + 4
	goto a
m:
	h = b + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch p - 123 {
	case 0:
		goto n
	case 1:
		goto c
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
	if p == 10 {
		b = h
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto d
g:
	j = b + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 126 {
		goto i
	}
	if j != e {
		goto m
	}
	k = e
	goto h
p:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 126
	goto d
n:
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	b = h
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	b = h
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto l
j:
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s != 1 {
		y = s
		goto k
	}
	t = -1
	if 93 < uint32(r) {
		d = t
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 93 < uint32((u-33)&255) {
		d = t
		goto b
	}
	v = 192
	n = g*v + u
	i = n - v
	switch n - 6378 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if i == 6180 {
		d = 12539
		goto b
	}
r:
	if base.B2i32(i&32736 == 7200)|base.B2i32(uint32(i-6368) < 11) != 0 {
		goto f
	}
	w = n - 128
	if base.B2i32(w == 6499)|base.B2i32(uint32(i-7547) < 10) != 0 {
		goto f
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[65]))))
	if x != 0 {
		d = x
		goto b
	}
f:
	d = -1
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	b = b + 2
	c = c + 4
	goto a
s:
	d = 8741
	goto b
q:
	d = 8213
	goto b
}
func Fn14427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, u, v, k, w, x, d, l, n, o, p, y int32
	var z, A, B, q, C, D, E, F, r, G, H, I, J, s, K, L int32
	var N, O, t, P, Q, R, S, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	switch l0 - 14 {
	case 0:
		goto l
	case 1:
		e = 0
		goto c
	default:
	}
	if l0 == 27 {
		goto m
	}
	g = c & 16
	h = 0
	if base.B2i32(g == h)|base.B2i32(93 < uint32(l0-33)) == h {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(127 < uint32(l0))|g == 0 {
		goto o
	}
	k = -1
	m.StepsLeft = b - 1
	w = m.T0[j].(func(*base.Module, int32, int32) int32)(m, k, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 0 <= w {
		goto a
	}
	f = k
d:
	m.StepsLeft = b
	return f
e:
	m.StepsLeft = b
	return -1
a:
	f = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
	goto a
l:
	e = 16
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	if l0 == 67 {
		goto a
	}
	t = -1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, t, P)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if 0 <= R {
		goto a
	}
	f = t
	goto d
j:
	if l0 == 41 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	s = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, s, K)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if 0 <= N {
		goto a
	}
	f = s
	goto d
i:
	if l0 == 36 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	r = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, r, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if 0 <= I {
		goto a
	}
	f = r
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 16
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(d-33) <= 37 {
		goto r
	}
	if base.B2i32(d == 73)|base.B2i32(93 < uint32(l0-33))|base.B2i32(56 <= uint32(d-71)) != 0 {
		goto f
	}
	l = l0 + d*94 - 6674
	if 5202 < uint32(l) {
		goto g
	}
	n = l<<1 + 11565406
s:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if o != 0 {
		p = o
		goto t
	}
g:
	p = -1
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, p, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A < 0 {
		goto e
	}
	goto a
m:
	e = c + 2
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	e = 17
	goto c
o:
	m.StepsLeft = b - 1
	u = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if 0 <= u {
		goto a
	}
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	q = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, q, C)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if 0 <= E {
		goto a
	}
	f = q
	goto d
r:
	if 94 <= uint32(l0-33) {
		goto f
	}
	if base.B2i32(d == 34)&base.B2i32(102 <= uint32(l0)) != 0 {
		goto g
	}
	n = d*380 + l0<<1 + 11538610
	goto s
q:
	e = c + 1
	goto c
p:
	e = c + 1
	goto c
}
func Fn14430(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, t, u, i, v, w, x, y, j, k, h, f, l, n int32
	var e, z, A, B, C, o, D, E, F, G, p, H, I, J, K, L int32
	var q, N, O, P, Q, d, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if l0 == 126 {
		d = c + 2
		goto a
	}
	if c == 16 {
		goto m
	}
	if base.B2i32(127 < uint32(l0))|c != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if 0 <= t {
		goto c
	}
h:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return g
c:
	g = 0
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	goto c
l:
	p = 0
	if base.B2i32(l0 != 125)|base.B2i32(c != 18) == p {
		d = p
		goto a
	}
	switch l0 - 123 {
	case 0:
		goto n
	case 1, 2:
		goto f
	case 3:
		goto o
	default:
	}
	if l0 == 10 {
		goto p
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c - 2
	q = -1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, q, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 <= P {
		goto c
	}
	g = q
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	if 93 < uint32(l0-33) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if 93 < uint32(j-33) {
		goto i
	}
	k = 192
	h = l0 + j*k
	f = h - k
	switch h - 6378 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if f == 6180 {
		e = 12539
		goto e
	}
r:
	if base.B2i32(f&32736 == 7200)|base.B2i32(uint32(f-6368) < 11) != 0 {
		goto j
	}
	l = h - 128
	if base.B2i32(l == 6499)|base.B2i32(uint32(f-7547) < 10) != 0 {
		goto j
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[65]))))
	if n != 0 {
		e = n
		goto e
	}
j:
	e = -1
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B < 0 {
		goto h
	}
	goto c
g:
	i = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, i, v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 0 <= x {
		goto c
	}
	g = i
	goto d
m:
	if base.B2i32(71 < uint32(l0-48))&base.B2i32(9 <= uint32(l0-33)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = 17
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	o = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, o, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if 0 <= F {
		goto c
	}
	g = o
	goto d
s:
	e = 8741
	goto e
q:
	e = 8213
	goto e
p:
	d = c - 2
	goto a
o:
	if c != 2 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, 126, H)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J < 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = L - 2
	goto a
n:
	if c != 2 {
		goto f
	}
	d = 16
	goto a
}
func Fn14621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, w, x, S, j, T, U, y, z, V, e, k, A, B, C, W int32
	var l, n, o, p, X, Y, h, i, Z, d, aa, D, ab, c, ac, q int32
	var ad, r, s, t, E, F, G, u, H, v, ae, af, I, ag, ah, ai int32
	var J, aj, ak, al, am, K, f, an, L, ao, ap, N, aq, ar, as, O int32
	var at, au, av, P, aw, ax, ay, Q, az, aA, R int32
	g = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto l
	}
	j = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto m
	}
	y = 1
	m.StepsLeft = b - 1
	z = Fn690(m, j, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto c
	}
	l = 9
	n = j
	o = y
	p = 4
d:
	m.StepsLeft = b - 1
	Fn673(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	i = Fn14581(m, h, 2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
p:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	h = Y
	goto b
l:
	x = 1
	m.StepsLeft = b - 1
	Fn672(m, x, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		l = x
		n = g
		o = g
		p = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	if w == 1 {
		h = g
		goto b
	}
	k = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 6 {
		goto p
	}
	if A == 1 {
		h = g
		goto b
	}
	B = 2
	m.StepsLeft = b - 1
	C = Fn690(m, k, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if C != 0 {
		h = C
		goto b
	}
	l = 9
	n = k
	o = B
	p = 5
	goto d
m:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	e = U
	goto c
n:
	m.StepsLeft = b - 1
	d = Fn14597(m, e, 0, 1, i)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = d + 16
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	c = Fn14617(m, l2, D, ab, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if d != c {
		goto q
	}
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	I = af - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 != 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ak&64 == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if am&64 != 0 {
		goto u
	}
	K = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	f = Fn14597(m, e, 1, -1, i)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = 16
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	N = Fn4503(m, c+L, ao, f+L, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ar&64 != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	O = as - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
h:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	P = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
i:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ax&64 != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = ay - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4936(m, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	aA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aA&64 != 0 {
		goto w
	}
	R = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto o
q:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != ad {
		goto g
	}
	r = 0
	if q == r {
		v = r
		goto k
	}
	s = D
	t = c + 16
	E = q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if F == G {
		goto z
	}
	v = F - G
k:
	if v != 0 {
		goto g
	}
	goto r
z:
	u = 1
	H = E - u
	if H != 0 {
		s = s + u
		t = t + u
		E = H
		goto y
	}
	v = r
	goto k
s:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
	goto t
u:
	K = 6
	goto v
w:
	R = 6
	goto x
}
func Fn15233(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, T, c, g, U, k, V, W, D, X, Y, l, Z, aa, E, ab int32
	var ac, n, ad, ae, F, af, ag, o, p, G, H, I, J, ah, f, q int32
	var ai, aj, ak, al, d, am, an, ao, ap, aq, ar, h, K, L, as, at int32
	var au, av, aw, ax, N, ay, O, az, aA, r, P, s, t, u, i, Q int32
	var v, w, aB, aC, aD, aE, aF, aG, x, R, y, z, A, j, S, B int32
	var C, aH, aI int32
	e = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(g) {
		goto i
	}
	if g == 0 {
		goto c
	}
	k = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 4 {
		goto j
	}
	D = 1
	m.StepsLeft = b - 1
	X = Fn697(m, k, c+12, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		o = k
		p = D
		goto d
	}
k:
	if g == 1 {
		goto c
	}
	l = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 4 {
		goto l
	}
	E = 2
	m.StepsLeft = b - 1
	ab = Fn697(m, l, c+8, E)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		o = l
		p = E
		goto d
	}
m:
	if g != 3 {
		goto c
	}
	n = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto n
	}
	F = 3
	m.StepsLeft = b - 1
	af = Fn697(m, n, c+4, F)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	o = n
	p = F
d:
	G = o
	H = p
	I = 9
o:
	J = 0
	m.StepsLeft = b - 1
	Fn673(m, I, H, J, J, G)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = f - 24
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai == 0 {
		goto p
	}
	d = f - 80
	am = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(f-52)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aq = Fn15234(m, ao, ap, 1, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	h = f - 88
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K&15 == 12 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	aF = Fn15236(m, h, l1, K, aD, aE, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if base.B2i32(x == 0)|base.B2i32(x != R) != 0 {
		B = x
		C = R
		goto e
	}
	y = d + 1
	z = 8889517
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if j == 0 {
		B = j
		C = A
		goto e
	}
	S = 1
	if j == A {
		y = y + S
		z = z + S
		goto r
	}
	B = j
	C = A
e:
	if B-C != 0 {
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	m.StepsLeft = b - 1
	Fn672(m, 0, 3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		G = e
		H = e
		I = 1
		goto o
	}
a:
	m.StepsLeft = b
	return
j:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	goto c
p:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8716299, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	L = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	av = Fn15235(m, h, at, au, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ax == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ay - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4651(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if base.B2i32(r == 0)|base.B2i32(r != P) != 0 {
		v = r
		w = P
		goto h
	}
	s = d + 1
	t = 8889517
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if i == 0 {
		v = i
		w = u
		goto h
	}
	Q = 1
	if i == u {
		s = s + Q
		t = t + Q
		goto t
	}
	v = i
	w = u
h:
	if v-w != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn15286(m, aB, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto v
s:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn15286(m, aH, h)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn15374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, K, c, w, x, f, L, y, N, O, q, g, z, h, r, A int32
	var i, P, Q, R, B, s, j, S, T, U, C, k, t, u, D, l int32
	var V, W, X, E, n, F, Y, d, o, Z, aa, G, H, ab, v, ac int32
	var p, ad, ae, I, J int32
	e = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	if l0 == e {
		goto f
	}
	w = 8715095
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	switch x - 109 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8:
		f = w
		goto b
	case 9:
		goto h
	default:
	}
	if x != 186 {
		f = w
		goto b
	}
g:
	f = 8735838
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn15322(m, 21, 8527048, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 152486
	*(*int32)(unsafe.Add(a, uint32(c))) = 8649326
	y = 21
	m.StepsLeft = b - 1
	Fn15322(m, y, 8774127, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	J = y
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return J
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+91)))
	if O == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	F = Fn15512(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
o:
	v = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if ac == v {
		I = v
		goto p
	}
	p = v
c:
	m.StepsLeft = b - 1
	ad = Fn15383(m, l0, p)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	I = ad
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 0
	J = I
	goto j
h:
	if l1 != 0 {
		goto k
	}
	goto i
f:
	f = 8807104
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	q = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		n = q
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 1 {
		goto q
	}
	u = q
	D = e
r:
	l = *(*int32)(unsafe.Add(a, uint32(z+D<<4)+4))
	if l == 0 {
		n = u
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if X != 0 {
		goto s
	}
	E = u
t:
	n = E
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(n)
	goto m
q:
	h = z + 20
	r = q
	A = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if i != 0 {
		goto v
	}
	s = r
w:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j != 0 {
		goto x
	}
	k = s
y:
	t = A + 2
	if g&2147483646 != t {
		h = h + 32
		r = k
		A = t
		goto u
	}
	if g&1 == 0 {
		n = k
		goto d
	}
	u = k
	D = t
	goto r
v:
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R != 0 {
		goto z
	}
	B = r
A:
	s = B
	goto w
z:
	B = 0
	goto A
x:
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if U != 0 {
		goto B
	}
	C = s
C:
	k = C
	goto y
B:
	C = 0
	goto C
s:
	E = 0
	goto t
n:
	d = F
	o = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if Z != 0 {
		p = d
		goto c
	}
	if base.B2i32(d != 513)|base.B2i32(25 <= o) == 0 {
		goto E
	}
	if d != 17 {
		p = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn15513(m, l0, -1, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o == 0 {
		G = 1
		goto e
	}
	p = 17
	goto c
e:
	m.StepsLeft = b - 1
	H = Fn15512(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if H != 0 {
		d = H
		o = G
		goto D
	}
	goto o
E:
	G = o + 1
	goto e
}
func Fn15600(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, N, l, h, O, e, n, P, Q, o, R, p int64
	var S, c, q, T, U, r, V, s, i, W, X, t, Y, u, v, w int32
	var Z, aa, x, ab, y, z, A, ac, ad, B, ae, C, D, af, ag, E int32
	var ah, ai, F, aj, G, H, g, I, J, f, ak, al, K, L, d int32
	j = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	k = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if k == j {
		goto c
	}
	l = 1
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	O = base.I64_div_s(k-l, h)
	e = (O + l) * h
	n = h
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = e
	if l2 < e+n {
		d = 101
		goto a
	}
	if l1 == 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	m.StepsLeft = b - 1
	r = m.T0[U].(func(*base.Module, int32, int32, int32, int64) int32)(m, q, c+4, 8, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if r != 0 {
		d = r
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+4))
	if Q != -2926318169871755815 {
		d = 101
		goto a
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = c + 12
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	m.StepsLeft = b - 1
	t = m.T0[X].(func(*base.Module, int32, int32, int32, int64) int32)(m, s, i, 4, e+8)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if t != 0 {
		d = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = 16711935
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.I32_rotr(u&v, int32(8)) | base.I32_rotr(u, int32(24))&v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	x = m.T0[aa].(func(*base.Module, int32, int32, int32, int64) int32)(m, w, i, 4, e+12)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if x != 0 {
		d = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = base.I32_rotr(y&z, int32(8)) | base.I32_rotr(y, int32(24))&z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	m.StepsLeft = b - 1
	B = m.T0[ad].(func(*base.Module, int32, int32, int32, int64) int32)(m, A, i, 4, e+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if B != 0 {
		d = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = 16711935
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_rotr(C&D, int32(8)) | base.I32_rotr(C, int32(24))&D
	o = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if base.B2i32(o == 0) == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	E = Fn15603(m, ag, e+20, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if E != 0 {
		d = E
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	F = Fn15603(m, ai, e+24, c+12)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if F != 0 {
		d = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G == 0 {
		goto i
	}
	g = G
j:
	I = 101
	if uint32(g-65537) < 4294902271 {
		d = I
		goto a
	}
	J = 131071
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if (g+J)&g|base.B2i32(uint32(f-65537) < 4294901791)|(f+J)&f != 0 {
		d = I
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn15546(m, l0, c+12, -1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = f
	R = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	K = f
	L = ak
	p = R
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = p + base.I64_extend_i32_u(K)
	d = L
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	e = j
	n = N
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if e == P {
		goto g
	}
	goto f
b:
	m.StepsLeft = b
	return 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	K = af
	L = 0
	p = o
	goto k
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	g = H
	goto j
}
func Fn15785(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, r, s, t, u, g, v, w, h, x, y, z, A, B, C, D int32
	var k, E, F, G, e, H, I, J, K, L, i, N, O, P, j, Q int32
	var R, S, T, U, V, f, d, l, W, X, Y, Z int32
	var n, o, p, q int64
	_ = O
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	if C != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = c - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, 240)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
d:
	if f != 0 {
		d = f
		goto b
	}
c:
	m.StepsLeft = c
	return 7
b:
	l = 0
	base.MemoryFill(m, d, l, int32(240))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = d + 74
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(Z)
	m.StepsLeft = c
	return l
e:
	m.StepsLeft = c - 1
	U = Fn15498(m, b, 240)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = U
	goto d
g:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+316)))
	if uint32(r) <= 239 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if h != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z + 1
	m.StepsLeft = c - 1
	A = Fn15498(m, b, 240)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if s == 0 {
		goto l
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if u == 0 {
		goto e
	}
	goto c
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = t + 1
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = w + 1
	d = g
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = y + 1
	d = h
	goto b
a:
	m.StepsLeft = c
	return 0
h:
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = c - 1
	k = m.T0[D].(func(*base.Module, int32) int32)(m, 240)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(F) <= 239 {
		goto m
	}
n:
	n = *(*int64)(unsafe.Add(a, _consts[72]))
	if n <= 0 {
		goto f
	}
	o = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	p = base.I64_extend_i32_s(k)
	if n-p <= o {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
f:
	G = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = c - 1
	e = m.T0[G].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	J = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[73]))
	i = J + L
	*(*int32)(unsafe.Add(a, _consts[73])) = i
	N = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(N) < uint32(i) {
		goto p
	}
q:
	O = 13453072
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	j = P + 1
	*(*int32)(unsafe.Add(a, _consts[77])) = j
	Q = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(j) <= uint32(Q) {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = j
	d = e
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[71])) = 240
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
	q = *(*int64)(unsafe.Add(a, _consts[79]))
	if base.B2i32(q == 0)|base.B2i32(o < q-p) != 0 {
		goto f
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, _consts[76])) = i
	goto q
}
func Fn15920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, L, N, p, v, q, w, x, O, y, f, P, z, A, g, B int32
	var e, r, s, c, Q, h, R, C, i, S, T, U, V, j, D, E int32
	var t, F, W, k, X, G, Y, l, Z, H, u, I, aa, n, ab, J int32
	var d, K, ac int32
	_ = T
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = *(*int32)(unsafe.Add(b, uint32(o)+40))
	if L != 0 {
		goto g
	}
	N = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+6)))
	if N&1056 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if p == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(p)))
	if v <= 0 {
		goto d
	}
	q = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = p + 8 + q<<4
	x = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if x == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(w)+9)))
	if O&3 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(o)+300))
	if y == 0 {
		goto b
	}
	f = y
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(f)))
	if x == P {
		goto k
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if z != 0 {
		f = z
		goto j
	}
b:
	A = q + 1
	if A != v {
		q = A
		goto i
	}
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if g == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	if B <= 0 {
		goto e
	}
	e = B
	r = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = g + 8 + r*48
	c = *(*int32)(unsafe.Add(b, uint32(o)+300))
	if c == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(b, uint32(s)))
	h = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(h)))
	if Q == R {
		goto n
	}
	C = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if C != 0 {
		h = C
		goto m
	}
f:
	i = *(*int32)(unsafe.Add(b, uint32(s)+40))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(s)+14)))
	if S&8 == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j <= 0 {
		d = e
		goto a
	}
	D = i + 4
	E = 0
	if j != 1 {
		goto p
	}
	I = E
q:
	if c == 0 {
		d = e
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(D+I<<2)))
	n = c
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = *(*int32)(unsafe.Add(b, uint32(n)))
	if aa != ab {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0
	d = e
a:
	K = r + 1
	if K < d {
		e = d
		r = K
		goto l
	}
e:
	m.StepsLeft = a - 1
	Fn16123(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto t
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 2
h:
	m.StepsLeft = a
	return 1
k:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	goto b
n:
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	goto f
o:
	if i == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn15485(m, l0, i)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(b, uint32(g)))
		d = V
		goto a
	}
t:
	m.StepsLeft = a
	return 0
p:
	t = E
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	F = D + t<<2
	W = *(*int32)(unsafe.Add(b, uint32(F)))
	k = c
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = *(*int32)(unsafe.Add(b, uint32(k)))
	if W == X {
		goto w
	}
	G = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if G != 0 {
		k = G
		goto v
	}
x:
	if c == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, uint32(F)+4))
	l = c
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l)))
	if Y != Z {
		goto z
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 0
c:
	u = t + 2
	if u != j&2147483646 {
		t = u
		goto u
	}
	if j&1 == 0 {
		d = e
		goto a
	}
	I = u
	goto q
w:
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	goto x
z:
	H = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if H != 0 {
		l = H
		goto y
	}
	goto c
s:
	J = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if J != 0 {
		n = J
		goto r
	}
	d = e
	goto a
}
func Fn16007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, D, u, l, v, E, w, n, x, F, c, d, G, h, i, H int32
	var I, J, K, L, N, O, P, Q, R, y, o, j, f, p, S, T int32
	var k, U, z, q, V, W, X, Y, e, r, Z, A, aa, ab, s, B int32
	var C, t, ac int32
	_ = W
	g = l2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if D == 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if v == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+16))
	w = -1
	n = E + 12
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + 1
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if v != F {
		w = x
		n = n + 16
		goto h
	}
	c = x
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l4 < 0 {
		goto j
	}
	h = l4
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	i = h + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if H&128 != 0 {
		goto c
	}
	if l5 != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn15897(m, l0, h, c, l1, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l7))) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto n
	}
	o = l3
	j = 0
	f = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = j + i
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f)+55)))
	if S&3 != 2 {
		k = o
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if T&128 == 0 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = p
	k = 0
d:
	if l5 != 0 {
		goto p
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(f)+44))
	q = *(*int32)(unsafe.Add(a, uint32(d)+108))
	V = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if V <= q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = q + 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+104))
	e = Y + q*20
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(r)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(r)
s:
	m.StepsLeft = b - 1
	Fn16005(m, l0, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if A <= 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ab = k & 255
	*(*uint16)(unsafe.Add(a, uint32(aa+A*20-18))) = uint16(ab)
e:
	s = j + 1
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if B != 0 {
		o = k
		j = s
		f = B
		goto o
	}
	C = s
	t = s + i
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ac < t {
		goto u
	}
v:
	m.StepsLeft = b
	return C
f:
	u = -999
	*(*int32)(unsafe.Add(a, uint32(l7))) = u
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	m.StepsLeft = b
	return 0
g:
	c = -32768
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = G
	goto k
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l)+91)))
	if K|base.B2i32(c == 1) != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L+c<<4)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn16065(m, l0, c, P, base.B2i32(g == 114), Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if I == 0 {
		goto c
	}
	goto m
a:
	m.StepsLeft = b
	return 0
n:
	C = 0
	t = i
	goto t
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+(l5+1)))))
	if U == 0 {
		goto e
	}
	goto q
r:
	m.StepsLeft = b - 1
	W = Fn15499(m, d, g, p, z, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	goto v
}
func Fn16011(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, d, q, A, f, B, C, g, r, D, s, t, E, h, u, j int32
	var v, F, G, H, I, i, J, K, L, N, O, w, P, Q, R, l int32
	var S, b, k, x, T, U, V, W, y, n, X, o, Y, z int32
	var e int64
	_ = G
	p = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if p == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = l0 + 132
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = p
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(A)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if r == 0 {
		goto e
	}
	t = r - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(t)
	E = *(*int32)(unsafe.Add(a, uint32(q+t&255<<2)))
	h = E
f:
	u = g + 2
	j = *(*int32)(unsafe.Add(a, uint32(d)+108))
	v = j + 7
	F = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if F <= j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = j + 1
	I = *(*int32)(unsafe.Add(a, uint32(d)+104))
	i = I + j*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i))) = 56
h:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(B<<4+C)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+72))
	m.StepsLeft = c - 1
	Fn15897(m, l0, 0, J, L, 114)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+112))
	w = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if O < w+5 {
		goto i
	}
	l = w
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)+104))
	b = S + l*20
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+29)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 52
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+61)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 420906795008
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+89)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+81)) = e
	x = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + x
	T = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	U = 129
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(U)
	V = 123
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = W + 5
	y = 1
	n = g + y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g - y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	X = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(X)
	if h == k {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(o) {
		goto c
	}
	Y = o + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(q+o<<2))) = h
c:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		f = z
		goto d
	}
a:
	m.StepsLeft = c
	return
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
	h = s
	goto f
g:
	m.StepsLeft = c - 1
	G = Fn15499(m, d, 56, u, v, g)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto h
	}
b:
	m.StepsLeft = c
	return
i:
	m.StepsLeft = c - 1
	P = Fn15488(m, d)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+108))
	l = R
	goto j
}
func Fn16062(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aa, h, w, i, x, y, z, A, j, B, ab, ac, C, D, E int32
	var F, G, H, I, d, ad, ae, k, l, n, J, af, ag, K, L, o int32
	var p, q, ah, ai, N, aj, e, ak, O, r, c, al, am, s, t, P int32
	var f, u, Q, R, an, S, g, T, ao, ap, U, V, W, X, Y, aq int32
	var ar, as, at, au, av, Z int32
	v = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	h = *(*int32)(unsafe.Add(a, uint32(aa)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w != 0 {
		goto f
	}
	j = v
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if B != 0 {
		goto h
	}
	D = l0 + 400
	E = l0 + 404
i:
	F = 13453428
	G = *(*int32)(unsafe.Add(a, uint32(D)))
	if G == 0 {
		o = F
		goto c
	}
	H = E
	I = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j != ad {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = h
	l = ae
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if n == J {
		goto l
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[80]))))
	if af != ag {
		goto d
	}
m:
	K = 1
	k = k + K
	l = l + K
	goto k
f:
	i = h + 1
	x = w
	y = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = (y + x&223) * -1640531535
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A != 0 {
		i = i + 1
		x = A
		y = z
		goto n
	}
	j = z
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ac = base.I32_rem_u_s(j, ab)
	C = B + ac<<3
	D = C
	E = C + 4
	goto i
c:
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if ah < 3 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+92))
	if ai == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N != 0 {
		goto o
	}
	e = 0
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	O = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if O == 0 {
		goto b
	}
	r = O
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if am&16 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		goto r
	}
	if s != 0 {
		goto s
	}
	W = 0
t:
	X = W
u:
	if X != 0 {
		goto a
	}
e:
	Y = t + e
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aq != 95 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32) int32)(m, Y+1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto v
	}
	if at == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av | 4096
a:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if Z != 0 {
		r = Z
		goto q
	}
b:
	m.StepsLeft = b
	return
w:
	o = F
	goto c
d:
	L = I - 1
	if L != 0 {
		H = d
		I = L
		goto j
	}
	goto w
l:
	if n != 0 {
		goto m
	}
	o = d
	goto c
o:
	m.StepsLeft = b - 1
	aj = Fn17670(m, N)
	a = m.M
	b = m.StepsLeft
	e = aj & 1073741823
	goto p
r:
	if s == 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	P = e + 1
	f = s
	u = t
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Q != 0 {
		goto y
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[80]))))
	U = 0
	V = ap
z:
	X = U - V
	goto u
y:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[80]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[80]))))
	if R != S {
		U = R
		V = S
		goto z
	}
	g = 1
	T = P - g
	if uint32(g) < uint32(T) {
		P = T
		f = f + g
		u = u + g
		goto x
	}
	goto e
s:
	W = -1
	goto t
v:
	m.StepsLeft = b
	return
}
func Fn16082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, c, q, L, N, O, P, Q, R, S, r, T, U, V, g int32
	var W, s, t, X, u, v, Y, Z, j, aa, ab, ac, ad, k, ae, h int32
	var w, x, i, y, af, ag, z, l, A, n, ah, ai, e, o, aj, ak int32
	var B, f, al, C, D, E, F, G, H, p, am, I, an, ao, d int32
	m.StepsLeft = b - 1
	J = Fn16079(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		goto d
	}
	c = l1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if q == 43 {
		goto k
	}
	r = q
l:
	if r&255 == 52 {
		goto m
	}
n:
	g = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = W - 158
	if s != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == 0 {
		goto f
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return d
d:
	d = 1
	goto a
b:
	m.StepsLeft = b
	return 0
k:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	N = Fn16082(m, l0, c, L, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	Q = Fn16082(m, l0, c, P, l3)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	r = S
	goto l
m:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	U = Fn16089(m, l0, c, T, l3, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto d
	}
	goto n
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	switch ae - 2 {
	case 0:
		goto e
	case 1:
		goto p
	default:
		d = g
		goto a
	}
o:
	if s != 14 {
		d = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if X|32 != 105 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+80)))
	m.StepsLeft = b - 1
	j = Fn15530(m, v, t, Y, Z, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if j == 0 {
		d = g
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if ab&64 == 0 {
		d = g
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ac != 5 {
		d = g
		goto a
	}
	goto f
e:
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	an = Fn16079(m, l0, I, l2, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 0 {
		c = I
		goto j
	}
	goto d
p:
	h = *(*int32)(unsafe.Add(a, uint32(k)+40))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w == 122 {
		goto e
	}
	if w == 171 {
		goto q
	}
r:
	e = h
	o = 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aj&8 != 0 {
		H = e
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ak - 173 {
	case 0:
		goto t
	case 1:
		E = e
		goto h
	default:
		d = 0
		goto a
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x&532480 == 0 {
		n = h
		goto i
	}
	i = h
	y = x
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y&524288 != 0 {
		goto v
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag != 114 {
		n = i
		goto i
	}
	z = i + 12
w:
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if A&532480 != 0 {
		i = l
		y = A
		goto u
	}
	n = l
i:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if ai != 0 {
		goto e
	}
	goto r
v:
	af = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = af + 8
	goto w
x:
	p = 0
	am = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(am != p)&base.B2i32(o != p) != 0 {
		d = p
		goto a
	}
	goto e
g:
	goto x
h:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if G != 0 {
		e = G
		o = F - o
		goto s
	}
	d = F
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == 0 {
		goto c
	}
	f = B
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if al&8 != 0 {
		H = f
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C != 173 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != 0 {
		f = D
		goto y
	}
	goto c
z:
	if C == 174 {
		E = f
		goto h
	}
	goto c
	goto c
}
func Fn16130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, w, x, y, l, S, z, e, T, f, U, V, A, W, B, X int32
	var Y, g, C, Z, c, aa, ab, h, D, E, F, n, G, H, I, J int32
	var o, ac, p, d, K, ad, ae, L, N, q int32
	var O, r, s, P, i, t, Q, u, R, v, j int64
	k = l2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x <= w {
		goto e
	}
	g = w
f:
	C = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k&2 == 0 {
		goto g
	}
h:
	c = Z + g*48
	if l1 == 0 {
		goto i
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ab&8 == 0 {
		p = 1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = base.I64_extend_i32_s(h)
	if 8 <= uint32(h) {
		goto j
	}
	if uint32(h) < 2 {
		p = 65266
		goto a
	}
	I = 40
	u = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = u << 1
	J = I - 10
	if uint64(u) < 4 {
		I = J
		u = R
		goto k
	}
	o = J
	v = R
b:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&7<<1)+uint32(_consts[81]))))
	p = o + ac - 280
a:
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(p)
	d = l1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&532480 == 0 {
		q = d
		goto c
	}
	if K&524288 != 0 {
		goto m
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae != 114 {
		q = d
		goto c
	}
	L = d + 12
n:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		d = N
		goto l
	}
o:
	q = 0
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return g
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(S)))
	O = base.I64_extend_i32_u(x * 96)
	m.StepsLeft = b - 1
	e = Fn15347(m, z, O|16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if e == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	A = e + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = W * 48
	if B != 0 {
		goto q
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X << 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Y
	goto f
d:
	m.StepsLeft = b
	return 0
p:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	if base.B2i32(l1 == f)|base.B2i32(k&1 == f) == f {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn15328(m, z, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	goto t
q:
	base.MemoryCopy(m, A, y, B)
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	goto h
i:
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(aa)
	goto o
j:
	D = 40
	if 256 <= uint32(h) {
		goto u
	}
	n = D
	i = r
v:
	if uint64(i) < 16 {
		o = n
		v = i
		goto b
	}
	G = n
	t = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int64(uint64(t) >> 1)
	H = G + 10
	if 31 < uint64(t) {
		G = H
		t = Q
		goto w
	}
	o = H
	v = Q
	goto b
u:
	E = D
	s = r
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int64(uint64(s) >> 4)
	F = E + 40
	if 4095 < uint64(s) {
		E = F
		s = P
		goto x
	}
	n = F
	i = P
	goto v
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = ad + 8
	goto n
}
func Fn16280(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, l, n, o, p, g, q, r, i, s, h, t, u, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, j, d, k, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _ = n, I, K, aa, ac
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if q == 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn15324(m, c, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if h != 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	m.StepsLeft = b - 1
	Fn15323(m, c, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(x) <= uint32(e) {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(y) <= uint32(e) {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(e) < uint32(A) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if j != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn15402(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+151)))
	if l != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn15325(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
q:
	m.StepsLeft = b - 1
	n = Fn15382(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
k:
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	i = r - 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	if i != 0 {
		goto c
	}
	goto l
m:
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = t
	m.StepsLeft = b - 1
	Fn15670(m, c, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
e:
	E = *(*int32)(unsafe.Add(a, _consts[68]))
	if E != 0 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if C == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn15327(m, c, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	goto b
s:
	F = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 13453036
	J = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = J - G
	K = 13453072
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = L - 1
	goto t
o:
	d = j
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(P) <= uint32(d) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(Q) <= uint32(d) {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(S) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
d:
	if k != 0 {
		d = k
		goto u
	}
	goto p
g:
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	if W != 0 {
		goto w
	}
x:
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
h:
	U = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if U == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn15327(m, c, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto d
w:
	X = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 13453036
	ab = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = ab - Y
	ac = 13453072
	ad = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = ad - 1
	goto x
}
func Fn16322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Z, b, c, aa, ab, ac, ad, ae, r, af, s, t, ag, u, k, v int32
	var w, x, y, z, ah, ai, aj, ak, al, l, am, A, B, an, C, ao int32
	var D, E, d, F, ap, f, aq, G, H, ar, as, I, J, at, au, av int32
	var aw, ax, n, K, i, L, ay, az, aA, aB, aC, aD, aE, aF, aG, N int32
	var O, aH, aI, aJ, aK, aL, h, j, P, aM, o, aN, aO, aP, aQ, aR int32
	var aS, aT, Q, aU, R, S, T, p, U, aV, V, aW, aX, aY, aZ, a0 int32
	var q, a1 int32
	var W, g, X, a2, a3 int64
	var Y float64
	Z = m.G0
	b = Z - 80
	m.G0 = b
	c = b + 32
	m.StepsLeft = e - 1
	aa = Fn16317(m, l0, l1, l2, c)
	a = m.M
	e = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ac != 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ad == 0 {
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	if 464269060800000 <= uint64(W) {
		goto e
	}
	X = base.I64_div_u_s(W+43200000, int64(86400000))
	r = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(X), float64(32044.75)), float64(36524.25)))
	af = base.I32_div_s(r+48, int32(-4))
	s = base.I32_wrap_i64(X) + r + af + 1498
	t = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(s), float64(-122.1)), float64(365.25)))
	ag = base.I32_div_u_s(t&32767*36525, int32(100))
	u = s - ag
	k = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(u), float64(30.6001)))
	if k < 14 {
		goto f
	}
	v = -13
g:
	w = v + k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(k), float64(30.6001)))
	if 2 < w {
		goto h
	}
	x = -4715
i:
	y = x + t
	z = 8
j:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(c+z))) = y
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if ai == 0 {
		goto k
	}
l:
	C = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(C)
	ao = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ao)
	D = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 10
	F = base.I32_div_s(E, d)
	ap = base.I32_rem_s(F, d)
	f = 48
	aq = ap + f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aq)
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	H = base.I32_div_s(G, d)
	ar = base.I32_rem_s(H, d)
	as = ar + f
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(as)
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J = base.I32_div_s(I, d)
	at = base.I32_rem_s(J, d)
	au = at + f
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(au)
	av = E - F*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(av)
	aw = G - H*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aw)
	ax = I - J*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ax)
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = n >> 31
	i = n ^ K - K
	L = base.I32_div_u_s(i, d)
	ay = base.I32_rem_u_s(L, d)
	az = ay | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(az)
	aA = base.I32_div_u_s(i, int32(100))
	aB = base.I32_rem_u_s(aA, d)
	aC = aB | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aC)
	aD = base.I32_div_u_s(i, int32(1000))
	aE = base.I32_rem_u_s(aD, d)
	aF = aE | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aF)
	aG = i - L*d | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aG)
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(D)
	O = base.I32_div_s(N, d)
	aH = N - O*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aH)
	aI = base.I32_rem_s(O, d)
	aJ = aI + f
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aJ)
	Y = *(*float64)(unsafe.Add(a, uint32(b)+64))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if aK&4 != 0 {
		goto m
	}
	Q = base.I32_trunc_sat_f64_s(Y)
	aU = base.I32_div_s(Q, int32(10))
	R = 0
	S = aU
	T = Q
	p = 20
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(R)
	U = 10
	aV = base.I32_rem_s(T, U)
	V = 48
	aW = aV + V
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aW)
	aX = base.I32_rem_s(S, U)
	aY = aX + V
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aY)
	if n < 0 {
		goto o
	}
	q = 1
	m.StepsLeft = e - 1
	Fn15451(m, l0, b|q, p-q, q, -1)
	a = m.M
	e = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = e
	return
a:
	m.StepsLeft = e
	return
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294969296
	y = 1
	z = 16
	goto j
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ae)
	goto c
f:
	v = -1
	goto g
h:
	x = -4716
	goto i
k:
	m.StepsLeft = e - 1
	Fn16318(m, c)
	a = m.M
	e = m.StepsLeft
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	al = ak & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(al)
	a2 = *(*int64)(unsafe.Add(a, uint32(c)))
	a3 = base.I64_rem_s(a2+43200000, int64(86400000))
	l = base.I32_wrap_i64(a3)
	am = base.I32_div_s(l, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	A = 60000
	B = base.I32_div_s(l, A)
	an = base.I32_rem_s(base.I32_extend16_s(B), int32(60))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_div(base.F64_convert_i32_s(l-B*A), float64(1000))
	goto l
m:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aL)
	h = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(Y, float64(1000)), float64(0.5)))
	j = 10
	P = base.I32_div_s(h, j)
	aM = base.I32_rem_s(P, j)
	o = 48
	aN = aM + o
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(aN)
	aO = base.I32_div_s(h, int32(100))
	aP = base.I32_rem_s(aO, j)
	aQ = aP + o
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(aQ)
	aR = h - P*j + o
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aR)
	aS = base.I32_div_s(h, int32(1000))
	aT = base.I32_div_s(h, int32(10000))
	R = 46
	S = aT
	T = aS
	p = 24
	goto n
o:
	aZ = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aZ)
	m.StepsLeft = e - 1
	Fn15451(m, l0, b, p, 1, -1)
	a = m.M
	e = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, p, c, g, H, I, h, J, K, L, q, r, N, s, t, O int32
	var P, Q, R, S, T, i, j, u, f, v, k, U, e, V, w, W int32
	var l, X, Y, d, x, y, Z, n, aa, z, o, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, A, B, ak, al, am, C, an, D, ao, ap, E, F int32
	var aq, ar int32
	_ = al
	G = m.G0
	p = 16
	c = G - p
	m.G0 = c
	g = l1 + p
	*(*int32)(unsafe.Add(b, _consts[83])) = g
	if l5 != 1 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H == 0 {
		goto b
	}
	I = 58
	*(*uint16)(unsafe.Add(b, uint32(c)+10)) = uint16(I)
	m.StepsLeft = a - 1
	h = Fn4993(m, g)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(b, _consts[84])) = uint8(K)
	m.StepsLeft = a - 1
	Fn89(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(b, _consts[85])) = q
	r = 13340920
	m.StepsLeft = a - 1
	N = Fn4506(m, r, 8873310, 3)
	b = m.M
	a = m.StepsLeft
	s = 0
	*(*uint8)(unsafe.Add(b, _consts[86])) = uint8(base.B2i32(N != s))
	t = 4
	m.StepsLeft = a - 1
	O = Fn4506(m, r, 8763861, t)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, _consts[87])) = uint8(base.B2i32(O != s))
	m.StepsLeft = a - 1
	Fn4509(m, 13454036, t, 10565, q)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4509(m, 13453992, 4, 0, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4509(m, 13453716, 4, 10565, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4509(m, 13453764, 4, 0, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 257
	*(*uint16)(unsafe.Add(b, _consts[88])) = uint16(T)
	i = h
	j = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = c + 10
	f = c + 12
	if i != 0 {
		k = i
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	if v != 0 {
		k = v
		goto d
	}
	d = 0
c:
	if d != 0 {
		goto f
	}
	D = 0
	*(*uint8)(unsafe.Add(b, _consts[84])) = uint8(D)
	*(*uint8)(unsafe.Add(b, _consts[89])) = uint8(D)
	m.StepsLeft = a - 1
	Fn4568(m, 13454036)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4568(m, 13453992)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 44
	base.MemoryCopy(m, int32(13454036), int32(13453716), E)
	base.MemoryCopy(m, int32(13453992), int32(13453764), E)
	F = 8
	*(*int32)(unsafe.Add(b, _consts[90])) = F
	*(*int32)(unsafe.Add(b, _consts[91])) = F
	m.StepsLeft = a - 1
	Fn4572(m, 13434544)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.MemoryFill(m, int32(13434544), int32(0), int32(44))
	m.StepsLeft = a - 1
	Fn4936(m, h)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	U = Fn17677(m, k, u)
	b = m.M
	a = m.StepsLeft
	e = U + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if V == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	W = Fn17665(m, e, u)
	b = m.M
	a = m.StepsLeft
	l = W + e
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if X != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	d = e
	goto c
g:
	w = 0
	*(*int32)(unsafe.Add(b, uint32(f))) = w
	d = w
	goto c
h:
	Y = 0
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(Y)
	*(*int32)(unsafe.Add(b, uint32(f))) = l + 1
	d = e
	goto c
f:
	x = 58
	m.StepsLeft = a - 1
	y = Fn17662(m, d, x)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if Z == x {
		goto i
	}
	n = 0
j:
	if n != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aa = Fn17670(m, d)
	b = m.M
	a = m.StepsLeft
	z = aa
l:
	o = 0
	m.StepsLeft = a - 1
	ab = Fn16607(m, d, z, o, o, c+4, o)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(B)+232)) = j
	ak = *(*int32)(unsafe.Add(b, uint32(B)+180))
	m.StepsLeft = a - 1
	al = Fn3125(m, ak, 3)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	an = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(an)+180)) = C
	i = C
	j = j + 1
	goto e
i:
	n = y
	goto j
k:
	z = n - d
	goto l
m:
	ad = 0
	*(*uint16)(unsafe.Add(b, _consts[88])) = uint16(ad)
	m.StepsLeft = a - 1
	Fn4936(m, h)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4568(m, 13453716)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[91])) = 8
	m.StepsLeft = a - 1
	Fn4568(m, 13453764)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[90])) = 8
	m.StepsLeft = a - 1
	Fn4568(m, 13454036)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4568(m, 13453992)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4572(m, 13434544)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = 0
	base.MemoryFill(m, int32(13434544), A, int32(44))
	*(*uint8)(unsafe.Add(b, _consts[84])) = uint8(A)
	goto b
}
func Fn16630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, z, o, k, A, p, q, r, B, d, s, c, C, e, D int32
	var E, F, G, H, I, J, t, K, L, N, O, u, P, l, Q, v int32
	var R, S, f, T, w, U, V, x, n, W, X, Y, Z, aa, ab, y int32
	var ac, ad, ae, af, j, g int32
	h = -1
	if 49 < uint32(l2) {
		goto d
	}
	switch l3 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if base.B2i32(uint32(r-46) < 2)|base.B2i32(r == 0) != 0 {
		g = h
		goto c
	}
f:
	B = m.G0
	d = B - 144
	m.G0 = d
	s = l1 - l0 + l2
	m.StepsLeft = a - 1
	c = Fn4994(m, l0, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn1426(m, c, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
m:
	t = 0
	m.StepsLeft = a - 1
	K = Fn3162(m, c, t, d, t)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto n
	}
	if l4 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	P = Fn17670(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn17658(m, c, 47, P+1)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto o
	}
p:
	v = 0
	m.StepsLeft = a - 1
	R = Fn3162(m, c, v, d, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)+24))
	y = 1
	j = int32(uint32(ab)>>14)&y - y
e:
	m.G0 = d + 144
	g = j
c:
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a
	return -1
j:
	m.StepsLeft = a - 1
	k = Fn17678(m, l1, 8539637)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k-1))))
	if A == 47 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(k)+5)))
	if base.B2i32(uint32(p-46) < 2)|base.B2i32(p == 0) != 0 {
		g = h
		goto c
	}
g:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32(q-46) < 2 {
		goto d
	}
	if q != 0 {
		goto f
	}
	g = h
	goto c
k:
	m.StepsLeft = a - 1
	i = Fn17678(m, l1, 8539637)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto d
	}
	if l1 != i {
		goto r
	}
s:
	if uint32(l1+l2-i) < 5 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i)+5)))
	if base.B2i32(uint32(o-46) < 2)|base.B2i32(o == 0) != 0 {
		goto f
	}
	g = h
	goto c
r:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i-1))))
	if z == 47 {
		g = h
		goto c
	}
	goto s
h:
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = 0
	goto e
i:
	m.StepsLeft = a - 1
	Fn4936(m, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	E = Fn17670(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	F = Fn4506(m, 13453716, e, E)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(b, _consts[88])))
	if G == 1 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	Fn4936(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
t:
	m.StepsLeft = a - 1
	H = Fn17670(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	I = Fn4506(m, 13454036, e, H)
	b = m.M
	a = m.StepsLeft
	if I != 0 {
		goto i
	}
	goto u
n:
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(d)+25)))
	if O&64 != 0 {
		j = -1
		goto e
	}
	if l4 == 1 {
		goto v
	}
	u = 0
w:
	j = u
	goto e
v:
	u = -1
	goto w
b:
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = -1
	goto e
o:
	Q = 0
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(Q)
	goto p
x:
	m.StepsLeft = a - 1
	Fn4936(m, f)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
q:
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn1426(m, c, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn17678(m, f, c)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto y
	}
z:
	m.StepsLeft = a - 1
	V = Fn17670(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn17658(m, f, 47, V+1)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto x
	}
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(n)
	m.StepsLeft = a - 1
	W = Fn3162(m, f, n, d, n)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4936(m, f)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+25)))
	if Z&64 == 0 {
		goto b
	}
	goto h
y:
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(s+w))) = uint8(U)
	goto z
}
func Fn17078(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, F, ag, ah, h, ai, aj, ak, al, G, am, an, ao, ap int32
	var aq, ar, as, i, at, j, au, av, aw, ax, ay, az, e, d, v, w int32
	var aA, l, k, aB, x, y, H, I, f, n, aC, aD, J, g, o, aE int32
	var aF, aG, K, aH, L, aI, N, O, p, aJ, aK, z, P, aL, aM, A int32
	var B, aN, Q, C, R, q, r, aO, S, aP, aQ, T, D, U, E, V int32
	var s, t, aR, aS, W, aT, u, aU, aV, X, aW, Y, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4 int32
	var a5, Z, a6, a7 float64
	var aa, ab, ac, ad, a8, a9 int64
	_, _, _, _ = ai, aL, a0, a2
	ae = m.G0
	c = ae - 16
	m.G0 = c
	if l1 == 0 {
		goto n
	}
o:
	an = 1
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(an)
	m.StepsLeft = b - 1
	ao = Fn17029(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != -1 {
		goto p
	}
q:
	ar = 0
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(ar)
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	F = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F < ag {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, _consts[93]))
	if base.F64_gt(a5, float64(0)) != 0 {
		goto r
	}
	G = F
s:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G + am
	goto o
r:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	ah = m.G0
	h = ah - 16
	m.G0 = h
	if c != 0 {
		goto t
	}
u:
	m.G0 = h + 16
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	Z = base.F64_add(base.F64_div(base.F64_convert_i64_s(a8), float64(1e+06)), base.F64_convert_i64_s(a9))
	a6 = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	if base.F64_lt(Z, a6) != 0 {
		goto d
	}
	a7 = *(*float64)(unsafe.Add(a, _consts[93]))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_add(Z, a7)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	G = al
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	ai = Fn17498(m, 0, 1000, h+8)
	a = m.M
	b = m.StepsLeft
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ac = 1000000000
	ad = base.I64_div_u_s(ab, ac)
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	aj = base.I32_div_u_s(base.I32_wrap_i64(ab-ad*ac), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(aj)
	goto u
v:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if as != 10 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[95]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if at != 7 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(au) < 2 {
		goto i
	}
	m.StepsLeft = b - 1
	av = Fn4538(m, j)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ax&64 != 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ay - 1
i:
	az = *(*int32)(unsafe.Add(a, _consts[95]))
	e = *(*int32)(unsafe.Add(a, uint32(az)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v <= 47 {
		goto w
	}
x:
	l = d + 16
	k = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = base.B2i32(aB == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(l+x))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		g = k
		goto a
	}
	H = w - x
	I = 10
	if base.B2i32(I < H)|base.B2i32(H == I)&base.B2i32(51 <= y) != 0 {
		g = k
		goto a
	}
	f = y - 48
	n = x + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if w == n {
		goto z
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	J = (aD - 48) & 255
	if 9 < uint32(J) {
		g = k
		goto a
	}
	f = f*10 + J
	n = n + 1
	goto y
b:
	m.StepsLeft = b
	return
p:
	aq = *(*int32)(unsafe.Add(a, _consts[96]))
	if aq == 2 {
		goto v
	}
	goto q
e:
	m.StepsLeft = b - 1
	a2 = Fn17034(m, 1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(a4)
	goto d
j:
	t = 0
	if s == t {
		u = t
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aR != 7 {
		u = t
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	W = Fn4506(m, aS, 8746078, 13)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		u = t
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	u = base.B2i32(aT == 3)
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aV = aU | u
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aV)
	X = l0 + 48
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aW != 0 {
		goto A
	}
B:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	a0 = Fn4542(m, aY, aZ, X)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto e
c:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		goto C
	}
	A = P
D:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B+(aN|A)<<2)))
	if Q == -1 {
		goto k
	}
	C = Q + B
	R = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if R == d {
		E = C
		goto l
	}
	q = C
	r = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aO != A) != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != aP {
		goto m
	}
	m.StepsLeft = b - 1
	aQ = Fn17657(m, r+16, d+16, S)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		E = q
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if T == -1 {
		goto k
	}
	D = T + B
	U = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if U != d {
		q = D
		r = U
		goto E
	}
	E = D
l:
	V = E
F:
	s = V
	goto j
w:
	if v != 45 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aA-58)&255) < 246 {
		goto c
	}
	goto x
G:
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aE&4 != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = L + (aI|o)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto g
	}
	p = O + L
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aJ {
		goto J
	}
K:
	N = p + 12
	goto I
a:
	goto G
z:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aC == 45 {
		goto L
	}
	if f < 0 {
		g = k
		goto a
	}
M:
	g = 1
	goto a
L:
	if f-1 < 0 {
		g = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - f
	goto M
N:
	s = z
	goto j
h:
	goto N
g:
	z = 0
	goto h
H:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aF) <= uint32(o) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = aG + o<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aH != 0 {
		z = K
		goto h
	}
	goto g
J:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aK == 0 {
		z = p
		goto h
	}
	goto K
C:
	m.StepsLeft = b - 1
	aL = Fn4490(m, d)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = aM
	goto D
k:
	V = 0
	goto F
A:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
	goto B
}
func Fn17120(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, c, D, E, F, G, H, p, i, q, r, j, I, s, J int32
	var t, K, g, L, u, N, v, w, x, k, O, y, P, h, Q, R int32
	var l, S, f, T, n, U, V, W, X, z, Y, Z, aa, ab, ac, A int32
	var ad, ae, B, af, o, ag, ah, ai, C, aj, ak int32
	_ = W
	e = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-48))) = d + -12
	*(*int32)(unsafe.Add(a, uint32(d+-44))) = d + -24
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -20
	m.StepsLeft = b - 1
	E = Fn710(m, D, 8937002, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if G == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = p - 72
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q != 0 {
		goto h
	}
i:
	j = 0
	m.StepsLeft = b - 1
	Fn4475(m, j, 8716327, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = j
j:
	J = *(*int32)(unsafe.Add(a, uint32(p-44)))
	if J == 3 {
		goto k
	}
	m.StepsLeft = b - 1
	g = Fn17099(m, i, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if k == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = O + 1
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	h = Fn5389(m, P, d+-28)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if h != 0 {
		goto m
	}
	l = R
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	f = Fn5432(m, g, 0, l, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if U == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	z = Fn5472(m, g, n)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if z != 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	ab = Fn5395(m, f, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = ab
q:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
d:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ad|ae == 0 {
		o = e
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if B == 0 {
		o = e
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = af
e:
	m.StepsLeft = b - 1
	Fn17108(m, i, f, l1, 0, l, o, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h != 0 {
		goto r
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		s = r
		goto j
	}
	goto i
k:
	t = 0
	m.StepsLeft = b - 1
	Fn17415(m, t, 2, 8490702, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
l:
	u = 0
	m.StepsLeft = b - 1
	Fn17415(m, u, 2, 8683431, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
m:
	l = h
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	W = Fn5395(m, f, n, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
p:
	A = z
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn17594(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, i, j int64
	var b, l, e, n, o, p, f, g, x, y, z, A, B, C, D, E float64
	var F, G, q, r, H, I, s, J, K, L, c, t, k, N, O, P float64
	var Q, R, S, u float64
	var v, w, h int32
	d = base.I64_reinterpret_f64(l0)
	if uint64(d-4606619468846596096) <= 854320534781951 {
		goto a
	}
	v = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if uint32(v-32752) <= 4294934559 {
		goto b
	}
	i = d
c:
	j = i - 4604367669032910848
	r = base.F64_convert_i64_s(j >> 52)
	H = *(*float64)(unsafe.Add(a, _consts[108]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[113]))
	O = *(*float64)(unsafe.Add(a, _consts[114]))
	P = *(*float64)(unsafe.Add(a, _consts[115]))
	Q = *(*float64)(unsafe.Add(a, _consts[116]))
	R = *(*float64)(unsafe.Add(a, _consts[117]))
	S = *(*float64)(unsafe.Add(a, _consts[118]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
d:
	return u
a:
	b = base.F64_add(l0, float64(-1))
	l = base.F64_mul(b, float64(1.34217728e+08))
	e = base.F64_sub(base.F64_add(b, l), l)
	n = *(*float64)(unsafe.Add(a, _consts[97]))
	o = base.F64_mul(base.F64_mul(e, e), n)
	p = base.F64_add(b, o)
	f = base.F64_mul(b, b)
	g = base.F64_mul(b, f)
	x = *(*float64)(unsafe.Add(a, _consts[98]))
	y = *(*float64)(unsafe.Add(a, _consts[99]))
	z = *(*float64)(unsafe.Add(a, _consts[100]))
	A = *(*float64)(unsafe.Add(a, _consts[101]))
	B = *(*float64)(unsafe.Add(a, _consts[102]))
	C = *(*float64)(unsafe.Add(a, _consts[103]))
	D = *(*float64)(unsafe.Add(a, _consts[104]))
	E = *(*float64)(unsafe.Add(a, _consts[105]))
	F = *(*float64)(unsafe.Add(a, _consts[106]))
	G = *(*float64)(unsafe.Add(a, _consts[107]))
	return base.F64_add(p, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, x), base.F64_add(base.F64_mul(f, y), base.F64_add(base.F64_mul(b, z), A)))), base.F64_add(base.F64_mul(f, B), base.F64_add(base.F64_mul(b, C), D)))), base.F64_add(base.F64_mul(f, E), base.F64_add(base.F64_mul(b, F), G)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(b, e), n), base.F64_add(b, e)), base.F64_add(o, base.F64_sub(b, p)))))
b:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto e
	}
	if d == 9218868437227405312 {
		u = l0
		goto d
	}
	w = 32752
	if base.B2i32(v&w != w)&base.B2i32(0 <= d) == 0 {
		goto f
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - 234187180623265792
	goto c
e:
	return math.Float64frombits(uint64(0xfff0000000000000))
f:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
}
func Fn17741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, a9, ba, aA, bb, f, bc, J, bd, c, aB, be, bf, aC, bg, K int32
	var L, aD, N, O, bh, bi, bj, bk, bl, d, P, q, v, Q, bm, bn int32
	var aE, bo, aF, g, bp, R, aG, l, bq, aH, S, T, U, aI, V, i int32
	var w, aJ, aK, W, X, aL, aM, aN, br, Y, aO, Z, aP, bs, aa, ab int32
	var ac, aQ, ad, j, x, aR, aS, ae, af, aT, aU, aV, bt, bu, n, y int32
	var ag, bv, z, bw, h, A, B, ah, aW, bx, by, r, e, o, bz, bA int32
	var bB, bC, bD, p, bE, ai, aX, aj, bF, C, aY, ak, al, am, aZ, an int32
	var k, D, a0, a1, ao, ap, a2, a3, a4, bG, E, aq, bH, bI, a5, bJ int32
	var a6, bK, bL, a7, a8, F, G, s, t, u, bM, bN, H, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, ar, as, at, au, av, aw, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ax, ay, az, ca, cb, cc int64
	var cd int64
	_ = bO
	I = 0
	if l3 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	f = Fn8842(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if f == 0 {
		goto q
	}
	J = 0
	bd = m.G0
	c = bd - 112
	m.G0 = c
	if l2 != 0 {
		goto r
	}
	aB = J
s:
	if aB == 0 {
		goto t
	}
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if l4&K == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if bh != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if bi != 0 {
		goto f
	}
	r = K
	e = 0
	o = J
c:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if bz != 0 {
		goto v
	}
	if r == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	a6 = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, a6, 8419062)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	m.StepsLeft = b - 1
	Fn11704(m, 57, 128, 8677542, c)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	F = a6
	G = e
d:
	s = F
	t = G
	u = 0
b:
	m.StepsLeft = b - 1
	Fn11710(m, s, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, t, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	H = u
e:
	m.G0 = c + 112
	m.StepsLeft = b - 1
	bO = Fn6285(m, f)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b
	return H
p:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, l5)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 524550, aA, aA)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b
	return 0
r:
	aB = f
	goto s
t:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8419062)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn11704(m, 59, 786690, aC, aC)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	H = I
	goto e
g:
	a8 = 0
	F = a8
	G = a8
	goto d
h:
	F = 0
	G = a7
	goto d
u:
	r = K
	e = 0
	o = J
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	m.StepsLeft = b - 1
	bj = Fn6312(m, f, 8977013, c+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj <= 0 {
		H = I
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if bl != 0 {
		goto x
	}
y:
	aE = 1
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if bo == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	g = Fn11706(m, O, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if g == 0 {
		H = I
		goto e
	}
	R = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if aG == R {
		ah = R
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if O != bq {
		ah = R
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if 0 < aH {
		goto A
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	n = bu
	y = g + bt
	ag = l
j:
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	z = y + bv
	bY = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(z))) = b1
	bw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = y + bw
	A = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	b2 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(h))) = b5
	B = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	b6 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = b9
	ah = 1
i:
	if ah == 0 {
		a7 = g
		goto h
	}
	aW = 0
	m.StepsLeft = b - 1
	bx = Fn7178(m, f, 8847996, g, O)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		F = aW
		G = g
		goto d
	}
	r = aW
	e = g
	o = aE
	goto c
x:
	d = c + 48
	P = 0
	if l2 == P {
		Q = P
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if q == 0 {
		Q = P
		goto k
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bT
	v = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	bU = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bX
	Q = 1
k:
	if Q == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	bm = Fn7178(m, f, 8848252, d, 64)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto g
	}
	goto y
z:
	aF = 0
	r = aF
	e = aF
	o = aE
	goto c
A:
	S = aG
	T = aH
	U = g
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 0
	V = aI
	i = aI
	w = U
	ar = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = i + 12
	as = int64(*(*uint16)(unsafe.Add(a, uint32(V+S))))
	if i <= 51 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = as<<(uint(base.I64_extend_i32_u(i))%64) | ar
	aK = w + 8
	if aJ == 64 {
		goto E
	}
	W = aK
	at = int64(uint64(as) >> (uint(base.I64_extend_i32_u(64-i)) % 64))
	X = i - 52
l:
	aL = 2
	aM = V + aL
	if uint32(aM-aL) < 510 {
		V = aM
		i = X
		w = W
		ar = at
		goto C
	}
	aN = 1
	if aN < T {
		S = S + 512
		T = T - aN
		U = U + 384
		goto B
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)+24))
	Y = g + br
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if aP <= 0 {
		n = aO
		y = Y
		ag = Z
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aa = bs
	ab = aP
	ac = Y
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 0
	ad = aQ
	j = aQ
	x = ac
	au = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = j + 12
	av = int64(*(*uint16)(unsafe.Add(a, uint32(ad+aa))))
	if j <= 51 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = av<<(uint(base.I64_extend_i32_u(j))%64) | au
	aS = x + 8
	if aR == 64 {
		goto I
	}
	ae = aS
	aw = int64(uint64(av) >> (uint(base.I64_extend_i32_u(64-j)) % 64))
	af = j - 52
m:
	aT = 2
	aU = ad + aT
	if uint32(aU-aT) < 510 {
		ad = aU
		j = af
		x = ae
		au = aw
		goto G
	}
	aV = 1
	if aV < ab {
		aa = aa + 512
		ab = ab - aV
		ac = ac + 384
		goto F
	}
	n = aO
	y = Y
	ag = Z
	goto j
D:
	W = w
	at = as<<(uint(base.I64_extend_i32_u(i))%64) | ar
	X = aJ
	goto l
E:
	W = aK
	at = 0
	X = 0
	goto l
H:
	ae = x
	aw = av<<(uint(base.I64_extend_i32_u(j))%64) | au
	af = aR
	goto m
I:
	ae = aS
	aw = 0
	af = 0
	goto m
v:
	if r != 0 {
		goto J
	}
K:
	bC = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	m.StepsLeft = b - 1
	p = Fn11706(m, bD, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if p == 0 {
		goto L
	}
	ai = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if aX == ai {
		aq = ai
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if aD != bF {
		aq = ai
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if 0 < aY {
		goto M
	}
N:
	bG = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	E = p + bG
	ca = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cd
	aq = 1
n:
	if aq == 0 {
		s = p
		t = e
		u = o
		goto b
	}
	m.StepsLeft = b - 1
	bH = Fn7178(m, f, 8847992, p, aD)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto O
	}
	a5 = o
P:
	s = p
	t = e
	u = a5
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	m.StepsLeft = b - 1
	bA = Fn6312(m, f, 8977033, c+16)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA <= 0 {
		a7 = e
		goto h
	}
	goto K
L:
	s = 0
	t = e
	u = o
	goto b
M:
	ak = aX
	al = aY
	am = p
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 0
	an = aZ
	k = aZ
	ax = 0
	D = am
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = k + 12
	ay = int64(*(*uint16)(unsafe.Add(a, uint32(an+ak))))
	if k <= 51 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = ay<<(uint(base.I64_extend_i32_u(k))%64) | ax
	a1 = D + 8
	if a0 == 64 {
		goto T
	}
	az = int64(uint64(ay) >> (uint(base.I64_extend_i32_u(64-k)) % 64))
	ao = a1
	ap = k - 52
o:
	a2 = 2
	a3 = an + a2
	if uint32(a3-a2) < 510 {
		an = a3
		k = ap
		ax = az
		D = ao
		goto R
	}
	a4 = 1
	if a4 < al {
		ak = ak + 512
		al = al - a4
		am = am + 384
		goto Q
	}
	goto N
S:
	az = ay<<(uint(base.I64_extend_i32_u(k))%64) | ax
	ao = D
	ap = a0
	goto o
T:
	az = 0
	ao = a1
	ap = 0
	goto o
O:
	a5 = 1
	goto P
w:
	s = 0
	t = e
	u = 1
	goto b
}
