package p22

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p21"
	"unsafe"
)

func Fn167(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ae, i, af, c, ag, C, j, d, ah, f, ai, D, q, aj, E int32
	var F, ak, al, am, an, e, g, r, k, s, G, H, I, ao, ap, J int32
	var K, t, u, L, N, O, P, aq, ar, v, as, Q, R, S, l, T int32
	var U, at, au, w, av, n, x, V, W, X, aw, ax, h, Y, Z, y int32
	var o, z, ay, az, aA, A, B, aa, aB, aC, aD, ab, aE, aF, ac, ad int32
	var aG int32
	_, _, _ = ag, aj, ak
	p = l2
	ae = l3
	i = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = base.B2i32(l1 < i)
	if l1 < i {
		goto f
	}
	C = 2
g:
	if l1 < i {
		goto h
	}
	j = l1
i:
	m.StepsLeft = b - 1
	d = Fn161(m, l0, C, j, c+12, c+11, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 9999 {
		goto j
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if ai != 0 {
		goto k
	}
	D = 8581403
l:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aj = base.B2i32(q == 73)
	if q == 73 {
		goto m
	}
	E = 8581403
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if q == 73 {
		goto o
	}
	F = 8527406
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	m.StepsLeft = b - 1
	ak = Fn7182(m, l4, j+1, 8426928, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
a:
	ac = d + -4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(1) << (uint(ad) % 32)
	m.StepsLeft = b - 1
	Fn150(m, ac)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != aG {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
q:
	m.G0 = c + 16
	m.StepsLeft = b
	return l4
f:
	C = i
	goto g
h:
	j = 17
	goto i
b:
	m.StepsLeft = b
	return 0
j:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if am != 1 {
		e = l4
		goto r
	}
	an = 45
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(an)
	e = l4 + 1
r:
	if f < 0 {
		goto s
	}
	if uint32(j) < uint32(f) {
		goto t
	}
	g = e
	r = f
	k = d
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r == 0 {
		goto v
	}
	G = s & 255
	if G != 0 {
		goto w
	}
	H = 48
x:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(H)
	g = g + 1
	r = r + -1
	k = k + base.B2i32(G != 0)
	goto u
k:
	D = 8558088
	goto l
m:
	E = D
	goto n
o:
	F = 8530353
	goto p
c:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ae)
	if Y&1 != 0 {
		goto y
	}
	Z = 43
z:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(Z)
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y < 10 {
		goto A
	}
	o = h + 2
	z = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) < 10 {
		goto C
	}
	ay = base.I32_div_u_s(z, int32(10))
	o = o + 1
	z = ay
	goto B
D:
	ax = 48
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ax)
	h = e + 3
	Y = int32(uint32(f) >> 31)
	goto c
v:
	if s&255 == 0 {
		X = g
		goto d
	}
	if k != d {
		w = g
		goto E
	}
	au = 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(au)
	w = g + 1
E:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(p)
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = w + 1
	x = d + av
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V == 0 {
		X = n
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
	W = 1
	n = n + W
	x = x + W
	goto F
G:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(p)
	ar = 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ar)
	v = e + 2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(as)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + R
	S = v + R
	if Q < -1 {
		v = S
		goto H
	}
	l = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S + l
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	if U == 0 {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	l = l + 1
	goto I
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ap)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if J == 0 {
		goto D
	}
	K = 2
	t = e + K
	u = d + K
	L = J
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(L)
	N = 1
	O = t + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if P != 0 {
		t = O
		u = u + N
		L = P
		goto K
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	h = O
	Y = aq
	goto c
t:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + -1
	goto e
s:
	if 4294967292 < uint32(f) {
		goto G
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I - f
	goto e
w:
	H = s
	goto x
J:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(at)
	goto a
d:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aw)
	goto a
y:
	Z = 45
	goto z
A:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aE)
	aF = y + 48
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(aF)
	goto a
C:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = o
	B = aA
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto a
	}
	aa = 10
	aB = base.I32_rem_s(B, aa)
	aC = aB + 48
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = base.I32_div_s(aD, aa)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	A = A + -1
	B = ab
	goto L
}
func Fn640(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var aS, V, f, A, aT, W, X, aU, Y, B, aV, aW, aX, aY, aZ, Z int64
	var g, C, a0, aa, ab, a1, ac, D, a2, a3, a4, a5, a6, ad, h, E int64
	var a7, ae, af, a8, ag, F, a9, ba, bb, bc, bd, ah, i, G, be, ai int64
	var aj, bf, ak, H, bg, bh, bi, bj, al, q, I, bk, am, an, bl, ao int64
	var J, bm, bn, bo, bp, ap, bq, r, s, br, aq, bs, bt, K, ar, j int64
	var bu, bv, bw, as, L, at, au, av, aw, ax, bx, ay, t, by, az, u int64
	var aA, aB, aC, v, N, bz, aD, aE, bA, aF, O, bB, bC, bD, bE, k int64
	var bF, bG, bH, w, l, P, bI, bJ, bK, aG, n, Q, aH, aI, aJ, x int64
	var R, bL, aK, aL, bM, aM, S, bN, bO, bP, bQ int64
	var o, y, p, d, e, z, b, aN, T, aO, bR, aP, aQ, U, aR int32
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aS == -9999999 {
		goto d
	}
	V = 0
	f = 1000000
	o = l0 + 48
	y = l0 + 40
	A = *(*int64)(unsafe.Add(a, uint32(o)))
	if V <= A {
		B = A
		goto j
	}
	aT = *(*int64)(unsafe.Add(a, uint32(y)))
	W = -1
	X = base.I64_div_s(V+(A^W), f)
	*(*int64)(unsafe.Add(a, uint32(y))) = aT + (X ^ W)
	aU = *(*int64)(unsafe.Add(a, uint32(o)))
	Y = (X+1)*f + aU
	*(*int64)(unsafe.Add(a, uint32(o))) = Y
	B = Y
j:
	if B < f {
		goto d
	}
	aV = *(*int64)(unsafe.Add(a, uint32(y)))
	aW = base.I64_div_u_s(B, f)
	*(*int64)(unsafe.Add(a, uint32(y))) = aV + aW
	aX = *(*int64)(unsafe.Add(a, uint32(o)))
	aY = base.I64_rem_s(aX, f)
	*(*int64)(unsafe.Add(a, uint32(o))) = aY
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if aZ == -9999999 {
		goto a
	}
	Z = 0
	g = 60
	p = l0 + 40
	d = l0 + 32
	C = *(*int64)(unsafe.Add(a, uint32(p)))
	if Z <= C {
		D = C
		goto k
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(d)))
	aa = -1
	ab = base.I64_div_s(Z+(C^aa), g)
	*(*int64)(unsafe.Add(a, uint32(d))) = a0 + (ab ^ aa)
	a1 = *(*int64)(unsafe.Add(a, uint32(p)))
	ac = (ab+1)*g + a1
	*(*int64)(unsafe.Add(a, uint32(p))) = ac
	D = ac
k:
	if D < g {
		goto l
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	a3 = base.I64_div_u_s(D, g)
	*(*int64)(unsafe.Add(a, uint32(d))) = a2 + a3
	a4 = *(*int64)(unsafe.Add(a, uint32(p)))
	a5 = base.I64_rem_s(a4, g)
	*(*int64)(unsafe.Add(a, uint32(p))) = a5
l:
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if a6 == -9999999 {
		goto a
	}
	ad = 0
	h = 60
	e = l0 + 24
	E = *(*int64)(unsafe.Add(a, uint32(d)))
	if ad <= E {
		F = E
		goto m
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(e)))
	ae = -1
	af = base.I64_div_s(ad+(E^ae), h)
	*(*int64)(unsafe.Add(a, uint32(e))) = a7 + (af ^ ae)
	a8 = *(*int64)(unsafe.Add(a, uint32(d)))
	ag = (af+1)*h + a8
	*(*int64)(unsafe.Add(a, uint32(d))) = ag
	F = ag
m:
	if F < h {
		goto n
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(e)))
	ba = base.I64_div_u_s(F, h)
	*(*int64)(unsafe.Add(a, uint32(e))) = a9 + ba
	bb = *(*int64)(unsafe.Add(a, uint32(d)))
	bc = base.I64_rem_s(bb, h)
	*(*int64)(unsafe.Add(a, uint32(d))) = bc
n:
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if bd == -9999999 {
		goto a
	}
	ah = 0
	i = 24
	z = l0 + 16
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	if ah <= G {
		H = G
		goto o
	}
	be = *(*int64)(unsafe.Add(a, uint32(z)))
	ai = -1
	aj = base.I64_div_s(ah+(G^ai), i)
	*(*int64)(unsafe.Add(a, uint32(z))) = be + (aj ^ ai)
	bf = *(*int64)(unsafe.Add(a, uint32(e)))
	ak = (aj+1)*i + bf
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	H = ak
o:
	if H < i {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(z)))
	bh = base.I64_div_u_s(H, i)
	*(*int64)(unsafe.Add(a, uint32(z))) = bg + bh
	bi = *(*int64)(unsafe.Add(a, uint32(e)))
	bj = base.I64_rem_s(bi, i)
	*(*int64)(unsafe.Add(a, uint32(e))) = bj
a:
	al = 1
	q = 12
	b = l0 + 8
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	if al <= I {
		J = I
		goto p
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	am = -1
	an = base.I64_div_s(al+(I^am), q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk + (an ^ am)
	bl = *(*int64)(unsafe.Add(a, uint32(b)))
	ao = (an+1)*q + bl
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	J = ao
p:
	if J < 13 {
		goto q
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	bn = base.I64_div_u_s(J, q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm + bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	bp = base.I64_rem_s(bo, q)
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
q:
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	if ap != 1970 {
		t = ap
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	if bq != 1 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if r == 1 {
		goto e
	}
	if r < -719498 {
		t = 1970
		goto b
	}
	s = r*10000 + 7194684780
	br = base.I64_div_s(s, int64(-14609700))
	aq = r + 719467
	bs = base.I64_div_s(s, int64(365242500))
	bt = base.I64_div_s(s, int64(-1460970000))
	K = base.I64_div_s(s, int64(3652425))
	ar = br + aq + bs + bt + K*-365
	if -1 < ar {
		as = K
		L = ar
		goto r
	}
	j = K + -1
	bu = base.I64_div_s(j, int64(-4))
	bv = base.I64_div_s(j, int64(100))
	bw = base.I64_div_s(j, int64(-400))
	as = j
	L = bu + aq + j*-365 + bv + bw
r:
	at = base.I64_div_s(L*100+52, int64(3060))
	au = at + 2
	av = 12
	aw = base.I64_div_s(au, av)
	ax = aw + as
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	bx = base.I64_div_s(at*306+5, int64(-10))
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L + bx + ay
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au - aw*av + ay
	t = ax
b:
	by = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	az = t
	u = by
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 18446744073709259422 < uint64(u+-146097) {
		goto t
	}
	aA = 146097
	aB = base.I64_div_s(u, aA)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u - aB*aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = az + aB*400
t:
	aC = 1
	v = 12
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	if aC <= N {
		O = N
		goto u
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l0)))
	aD = -1
	aE = base.I64_div_s(aC+(N^aD), v)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz + (aE ^ aD)
	bA = *(*int64)(unsafe.Add(a, uint32(b)))
	aF = (aE+1)*v + bA
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	O = aF
u:
	if O < 13 {
		goto v
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l0)))
	bC = base.I64_div_u_s(O, v)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB + bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	bE = base.I64_rem_s(bD, v)
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
v:
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	if k&3 == 0 {
		goto w
	}
	T = 9004384
f:
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aO = 1
	w = bH
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 1 <= w {
		goto g
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	if l < 1 {
		goto g
	}
	bR = base.B2i32(l == 1)
	if l == 1 {
		goto y
	}
	aP = base.I32_wrap_i64(l) + -1
z:
	P = k - base.I64_extend_i32_u(bR)
	if P&3 != 0 {
		goto A
	}
	bI = base.I64_rem_s(P, int64(400))
	aQ = 9004320
	bJ = base.I64_rem_s(P, int64(100))
	if bJ != 0 {
		U = aQ
		goto h
	}
	if bI == 0 {
		U = aQ
		goto h
	}
A:
	U = 9004384
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l + -1
	bK = int64(*(*int32)(unsafe.Add(a, uint32(U+aP<<2))))
	aG = w + bK
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aG
	aO = 0
	w = aG
	goto x
e:
	t = 1970
	goto b
i:
	aJ = 1
	x = 12
	R = *(*int64)(unsafe.Add(a, uint32(b)))
	if aJ <= R {
		S = R
		goto B
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l0)))
	aK = -1
	aL = base.I64_div_s(aJ+(R^aK), x)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL + (aL ^ aK)
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	aM = (aL+1)*x + bM
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	S = aM
B:
	if S < 13 {
		goto C
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l0)))
	bO = base.I64_div_u_s(S, x)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN + bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)))
	bQ = base.I64_rem_s(bP, x)
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
C:
	m.StepsLeft = c
	return
w:
	bF = base.I64_rem_s(k, int64(100))
	if bF != 0 {
		T = 9004320
		goto f
	}
	bG = base.I64_rem_s(k, int64(400))
	if bG == 0 {
		goto D
	}
	aN = 9004384
E:
	T = aN
	goto f
D:
	aN = 9004320
	goto E
g:
	aR = aO
	n = w
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n < 1 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	if 12 < Q {
		goto c
	}
	aH = int64(*(*int32)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(Q)<<2))))
	if n <= aH {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q + 1
	aI = n - aH
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aR = 0
	n = aI
	goto F
y:
	aP = 12
	goto z
c:
	if aR&1 == 0 {
		az = k
		u = n
		goto s
	}
	goto i
	goto i
}
func Fn895(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, F, d, f, G, g, H, I, o, p, q, J, K, r, L, s int32
	var t, u, N, O, v, w, x, y, h, P, z, Q, e, R, A, S int32
	var c, T, U, B, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, C, i, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, D, j, aI int32
	var aJ, aK, aL, aM, aN int32
	var aO, aP, E, aQ, aR, aS, aT, aU, k, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, l, a4, a5, a6, a7, a8 int64
	_, _, _, _, _, _, _, _, _ = ap, as, av, ay, aB, aE, aG, aI, aL
	n = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(n)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f) < 3 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3420(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	x = 1
	y = n
	h = 0
l:
	m.StepsLeft = b - 1
	Fn3421(m, x, h, 0, h, y)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	A = Fn873(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn643(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	Fn608(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn5201(m, 9)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if W != 1 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8515058, 6, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8456137, 6, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8435535, 7, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8394424, 7, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8450925, 6, af+-1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8445637, 7, ah+-1900)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(c)))
	aS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aU = Fn596(m, aR, aS, aT, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8394316, 7, base.I32_wrap_i64(aU))
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)))
	aV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if k&3 != 0 {
		goto n
	}
	aX = base.I64_rem_s(k, int64(400))
	C = 8643424
	aY = base.I64_rem_s(k, int64(100))
	if aY != 0 {
		i = C
		goto e
	}
	if aX == 0 {
		i = C
		goto e
	}
n:
	i = 8643488
e:
	aZ = int64(*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(aV)<<2))))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8394308, 7, base.I32_wrap_i64(aW+aZ+-1))
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8400738, 8, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn644(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
g:
	z = 0
	Q = m.G0
	e = Q - 16
	m.G0 = e
	m.StepsLeft = b - 1
	R = Fn6931(m, e, z)
	a = m.M
	b = m.StepsLeft
	if R == z {
		goto o
	}
	m.StepsLeft = b - 1
	aO = Fn6935(m, 0)
	a = m.M
	b = m.StepsLeft
	E = aO
p:
	m.G0 = e + 16
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(E)
	goto d
b:
	if r == 0 {
		goto d
	}
	goto g
k:
	if f == 0 {
		goto g
	}
	g = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch H + -1 {
	case 0:
		o = 0
		p = 1
		goto h
	default:
	case 3:
		goto q
	}
	q = 1
	m.StepsLeft = b - 1
	J = Fn3446(m, g, d+12, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		v = g
		w = q
		goto r
	}
	r = 0
s:
	if f != 2 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch L + -2 {
	case 0:
		goto t
	case 1:
		s = 1
		goto i
	default:
	}
	t = 2
	u = l0 + 64
	m.StepsLeft = b - 1
	N = Fn3443(m, u, d+11, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	v = u
	w = t
r:
	x = 9
	y = v
	h = w
	goto l
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	r = p
	goto s
q:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	o = I
	p = 0
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(s)
	goto b
t:
	s = 0
	goto i
o:
	aP = *(*int64)(unsafe.Add(a, uint32(e)))
	E = aP
	goto p
m:
	m.StepsLeft = b - 1
	Fn5205(m, B)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	ap = Fn3490(m, l1, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	as = Fn3490(m, l1, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	av = Fn3490(m, l1, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ay = Fn3490(m, l1, ax)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aB = Fn3490(m, l1, aA+-1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aE = Fn3490(m, l1, aD+-1900)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(c)))
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	a3 = Fn596(m, a0, a1, a2, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn3490(m, l1, base.I32_wrap_i64(a3))
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if l&3 != 0 {
		goto u
	}
	a6 = base.I64_rem_s(l, int64(400))
	D = 8643424
	a7 = base.I64_rem_s(l, int64(100))
	if a7 != 0 {
		j = D
		goto j
	}
	if a6 == 0 {
		j = D
		goto j
	}
u:
	j = 8643488
j:
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(a4)<<2))))
	m.StepsLeft = b - 1
	aI = Fn3490(m, l1, base.I32_wrap_i64(a5+a8+-1))
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	aL = Fn3490(m, l1, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ao, c, F, ap, p, G, H, aq, ar, q, r, I, J, as, at int32
	var K, L, s, au, g, av, t, N, aw, ax, O, ay, az, aA, aB, aC int32
	var k, P, aD, aE, aF, Q, h, R, aG, u, aH, aI, S, T, aJ, aK int32
	var aL, aM, aN, U, e, aO, v, aP, w, V, aQ, x, y, W, aR, z int32
	var f, l, A, aS, i, aT, aU, aV, B, C, X, Y, Z, aa, ab, ac int32
	var aW, aX, aY, ad, ae, aZ, a0, a1, d, a2, j, af, ag, a3, D, a4 int32
	var a5, ah, a6, a7, n int32
	var ai, a8, aj, ak, al, am, an, a9, ba, o, bb, bc int64
	_, _, _ = aA, aT, a5
	E = 0
	ao = m.G0
	c = ao - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == E {
		goto k
	}
	m.StepsLeft = b - 1
	Fn644(m, F)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	if l3 == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	p = 8581403
n:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if G != 0 {
		H = G
		goto o
	}
	H = 9004296
o:
	m.StepsLeft = b - 1
	aq = Fn804(m, l3, p, l2, c+28, H, 178)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = aq
	L = l2
	s = p
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	m.StepsLeft = b - 1
	Fn898(m, c+28)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l5&1 == 0 {
		k = g
		goto f
	}
	if g == 0 {
		k = g
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if av == 0 {
		P = g
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	if N != 0 {
		goto r
	}
	O = 32
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(O)
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aA = Fn3405(m, az, ay, 8434820, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = aC
f:
	if k == 0 {
		goto g
	}
	P = k
q:
	aD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aD == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn644(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	n = Q
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
l:
	if l2 != 0 {
		goto t
	}
	q = 8396100
u:
	if l2 != 0 {
		goto v
	}
	r = 3
w:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if I != 0 {
		J = I
		goto x
	}
	J = 9004296
x:
	m.StepsLeft = b - 1
	as = Fn786(m, q, r, c+28, J, 178)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = as
	L = r
	s = q
	goto p
m:
	p = l1
	goto n
t:
	q = l1
	goto u
v:
	r = l2
	goto w
g:
	if l4 == 0 {
		goto y
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	R = h + -20
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	switch aG + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	u = 0
	m.StepsLeft = b - 1
	Fn5351(m, u, 8436403, u)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	n = u
	goto c
r:
	O = N
	goto s
b:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
	A = c + 32
	aS = m.G0
	i = aS - 16
	m.G0 = i
	if A == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	aT = Fn6949(m, 0, 1000, i+8)
	a = m.M
	b = m.StepsLeft
	al = *(*int64)(unsafe.Add(a, uint32(i)+8))
	am = 1000000000
	an = base.I64_div_u_s(al, am)
	*(*int64)(unsafe.Add(a, uint32(A))) = an
	aU = base.I32_div_u_s(base.I32_wrap_i64(al-an*am), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(aU)
C:
	m.G0 = i + 16
	a9 = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	ba = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn608(m, f, ba)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = a9
	if l3 != 0 {
		goto d
	}
	if L != 3 {
		goto d
	}
	B = s
	C = 8396100
	X = 3
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Y != Z {
		goto E
	}
	aa = 1
	ab = X + -1
	if ab != 0 {
		B = B + aa
		C = C + aa
		X = ab
		goto D
	}
	ac = 0
F:
	if ac != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn644(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
G:
	n = 1
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aK
	*(*uint32)(unsafe.Add(a, uint32(e)+56)) = uint32(ai)
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aM
	f = e
	l = v
	goto b
h:
	*(*uint32)(unsafe.Add(a, uint32(z)+56)) = uint32(aj)
	f = z
	l = 0
	goto b
z:
	a8 = *(*int64)(unsafe.Add(a, uint32(h+-16)))
	m.StepsLeft = b - 1
	W = Fn643(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+216)) = 1
	z = W
	aj = a8
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = y
	f = x
	l = y
	goto b
e:
	m.StepsLeft = b - 1
	V = Fn643(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+216)) = 3
	x = V
	y = w
	goto i
B:
	aP = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	w = aP
	goto e
A:
	aK = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	ai = *(*int64)(unsafe.Add(a, uint32(h+-16)))
	aL = *(*int32)(unsafe.Add(a, uint32(h+-8)))
	m.StepsLeft = b - 1
	aM = Fn5425(m, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	e = Fn643(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = U
	v = 0
	switch U + -1 {
	case 0:
		z = e
		aj = ai
		goto h
	case 1:
		goto H
	case 2:
		x = e
		y = v
		goto i
	default:
		f = e
		l = v
		goto b
	}
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(aI)+64))
	if S != 0 {
		w = S
		goto e
	}
	m.StepsLeft = b - 1
	T = Fn873(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if T != 0 {
		w = T
		goto e
	}
	n = 0
	goto c
d:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 2
	if l5&ad != 0 {
		goto I
	}
	ae = ad
J:
	m.StepsLeft = b - 1
	Fn810(m, aY, f, ae)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn642(m, a0, l)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	o = *(*int64)(unsafe.Add(a, uint32(d)+176))
	af = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+216))
	switch a3 + -1 {
	case 0, 1:
		goto K
	case 2:
		goto L
	default:
	}
	m.StepsLeft = b - 1
	Fn606(m, d, o)
	a = m.M
	b = m.StepsLeft
j:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ag
	m.G0 = j + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+196)) = 0
	m.StepsLeft = b - 1
	Fn644(m, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto G
E:
	ac = Y - Z
	goto F
I:
	ae = 3
	goto J
L:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	a5 = Fn635(m, o, a4, j+12, D, D)
	a = m.M
	b = m.StepsLeft
	bb = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bc = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
	m.StepsLeft = b - 1
	Fn606(m, d, bb+bc)
	a = m.M
	b = m.StepsLeft
	goto j
K:
	m.StepsLeft = b - 1
	Fn606(m, d, o+base.I64_extend_i32_s(ag)+base.I64_extend_i32_s(af*3600))
	a = m.M
	b = m.StepsLeft
	goto j
}
func Fn1111(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ad, c, k, B, C, ae, D, s, af, E, ag, ah, t, F, G int32
	var u, ai, aj, H, ak, al, v, I, J, am, an, ao, ap, d, K, aq int32
	var L, l, w, N, O, ar, as, at, P, Q, n, o, p, q, au, av int32
	var e, aw, R, r, S, T, U, V, W, f, g, h, i, x, ax, ay int32
	var az, X, aA, aB, Y, aC, y, Z, aD, aE, aa, z, ab, aF, aG, ac int32
	var j float64
	A = 0
	ad = m.G0
	c = ad - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = -5
	if uint32(B) < uint32(k+B) {
		goto k
	}
	C = 1
	m.StepsLeft = b - 1
	Fn3420(m, C, 4)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = 0
	n = C
	o = A
	p = D
	q = D
b:
	m.StepsLeft = b - 1
	Fn3421(m, n, o, 0, p, q)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ax != 4 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	X = Fn1110(m, ay, az, i, g, h, f)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	aB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aB&64 != 0 {
		goto m
	}
	Y = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	goto c
f:
	if r != 0 {
		goto o
	}
	T = 1
p:
	if l != 0 {
		goto q
	}
	U = 1
r:
	if r != 0 {
		goto s
	}
	V = 8558091
t:
	if l != 0 {
		goto u
	}
	W = 8558067
v:
	f = T
	g = U
	h = V
	i = W
	goto d
g:
	r = 0
	S = R
	goto f
e:
	if e != 0 {
		goto w
	}
	R = 0
	goto g
x:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	e = av
	goto e
k:
	s = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af&254 != 4 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
z:
	t = 1
	F = 8558091
	G = 8558067
	if k != t {
		goto A
	}
	f = 1
	g = t
	h = F
	i = G
	goto d
a:
	m.StepsLeft = b
	return
y:
	E = 1
	m.StepsLeft = b - 1
	ag = Fn3450(m, s, c+8, E)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto z
	}
	n = 9
	o = E
	p = 22
	q = s
	goto b
A:
	u = l0 + 64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai != 4 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
C:
	if uint32(k) < 3 {
		f = 1
		g = t
		h = F
		i = G
		goto d
	}
	v = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 6 {
		goto D
	}
	if I == 1 {
		d = 0
		goto h
	}
	J = 3
	m.StepsLeft = b - 1
	am = Fn3453(m, v, c+12, J)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		P = J
		Q = v
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = ao
h:
	if d != 0 {
		goto E
	}
	K = 0
	L = K
	l = K
F:
	if k != 4 {
		R = 0
		goto g
	}
	w = l0 + 96
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if N == 6 {
		goto x
	}
	if N == 1 {
		e = 0
		goto e
	}
	O = 4
	m.StepsLeft = b - 1
	ar = Fn3453(m, w, c+12, O)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		P = O
		Q = w
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = at
	goto e
B:
	H = 2
	m.StepsLeft = b - 1
	ak = Fn3446(m, u, c+4, H)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto C
	}
	n = 9
	o = H
	p = 0
	q = u
	goto b
i:
	n = 9
	o = P
	p = 5
	q = Q
	goto b
D:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	d = ap
	goto h
E:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = aq
	l = d + 16
	goto F
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = e + 16
	S = aw
	goto f
o:
	T = S
	goto p
q:
	U = L
	goto r
s:
	V = r
	goto t
u:
	W = l
	goto v
l:
	j = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_ge(base.F64_abs(j), float64(4.503599627370496e+15)) != 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = aC
j:
	m.StepsLeft = b - 1
	ab = Fn1109(m, j, z, i, g, h, f)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	aG = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aG&64 != 0 {
		goto H
	}
	ac = 262
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
	goto c
m:
	Y = 6
	goto n
G:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.F64_gt(j, float64(2.147483647e+09)) != 0 {
		z = y
		goto j
	}
	if base.F64_lt(j, float64(-2.147483648e+09)) != 0 {
		z = y
		goto j
	}
	m.StepsLeft = b - 1
	Z = Fn1110(m, base.I32_trunc_sat_f64_s(j), y, i, g, h, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aE&64 != 0 {
		goto J
	}
	aa = 262
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	goto c
J:
	aa = 6
	goto K
H:
	ac = 6
	goto I
}
func Fn1268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, al, am, w, d, o, H, an, ao, ap, k, e, I, J, K, aq int32
	var f, L, x, ar, N, O, y, P, p, q, as, Q, at, au, R, z int32
	var S, A, h, T, av, aw, ax, ay, az, aA, aB, U, aC, V, aD, W int32
	var X, r, aE, aF, g, Y, aG, aH, aI, aJ, B, aK, c, s, C, t int32
	var aL, aM, aN, aO, aP, aQ, u, aR, Z, aS, aT, i, aU, aV, aa, aW int32
	var aX, D, aY, aZ, a0, ab, a1, v, l, a2, a3, a4, a5, a6, a7, ac int32
	var a8, E, a9, ba, bb, ad, bc, bd, be, bf, ae, bg, bh, af, bi, ag int32
	var j, bj, n, ah, bk, F, bl, ai, bm, aj, ak int32
	var bn int64
	G = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = al
	d = am
	o = G
	H = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		ag = 1
		goto j
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if an&4 == 0 {
		goto s
	}
	k = o
	e = H
	I = o + 1
	J = d + 16
t:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if K == 0 {
		goto c
	}
	if K != 10 {
		f = d
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aq + 8
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e == 0 {
		goto v
	}
	if L&255 != 7 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x+(ar|N)<<2)))
	if O == -1 {
		goto k
	}
	y = x + O
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P == e {
		A = y
		goto l
	}
	p = y
	q = P
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if as != N {
		goto f
	}
	if q == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Q != at {
		goto f
	}
	m.StepsLeft = b - 1
	au = Fn7207(m, q+16, e+16, Q)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		A = p
		goto l
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if R == -1 {
		goto k
	}
	z = x + R
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S != e {
		p = z
		q = S
		goto w
	}
	A = z
l:
	h = A
x:
	if h == 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch T + -7 {
	case 0:
		c = h
		s = 0
		C = h
		t = T
		goto g
	default:
	case 3:
		goto y
	}
e:
	m.StepsLeft = b - 1
	ax = Fn5226(m, l0, e, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = ax
z:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if bj == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bk != 10 {
		goto m
	}
	if ah != 1 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if ai&65280 == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = bm
	ak = F
A:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
c:
	w = w + -1
	d = J
	o = I
	H = e
	goto r
j:
	m.StepsLeft = b
	return ag
s:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = ap
	e = ao
	I = o
	J = d + 24
	goto t
g:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if aM&32 != 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if aO&32 != 0 {
		goto n
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aP != 10 {
		goto B
	}
	if s == 0 {
		v = t
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ != u {
		i = u
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aR&1 == 0 {
		i = u
		goto h
	}
n:
	Z = 0
	m.StepsLeft = b - 1
	Fn5351(m, Z, 8502164, Z)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
o:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	c = B
	s = 1
	C = aK + 8
	t = 10
	goto g
v:
	if L&255 != 7 {
		goto i
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if az&4 == 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aA) <= uint32(k) {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = aB + k<<4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aC != 0 {
		g = U
		goto q
	}
p:
	g = 0
q:
	if g == 0 {
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch Y + -7 {
	case 0:
		c = g
		s = 0
		C = g
		t = Y
		goto g
	default:
	case 3:
		goto D
	}
i:
	m.StepsLeft = b - 1
	aI = Fn5242(m, l0, k, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = aI
	goto z
k:
	h = 0
	goto x
y:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	if aw == 7 {
		B = h
		goto o
	}
	goto e
a:
	m.StepsLeft = b
	return 0
C:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = V + (aD|k)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == -1 {
		goto p
	}
	r = V + X
	aE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aE != k {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aF == 0 {
		g = r
		goto q
	}
F:
	W = r + 12
	goto E
D:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if aH == 7 {
		B = g
		goto o
	}
	goto i
b:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a7 == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a8 | 32
G:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a9 == 0 {
		ad = E
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ba | 32
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = bb
H:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bd = Fn1268(m, bc, ad)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bf == 0 {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bg & -33
I:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bh == 0 {
		goto J
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bi & -33
J:
	if bd != 0 {
		goto c
	}
	ag = 0
	goto j
d:
	if v&255 != 7 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(a2) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	a3 = Fn5221(m, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if a5&64 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 + -1
	goto b
h:
	bn = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(c))) = bn
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v = aX
	goto d
B:
	if s == 0 {
		v = t
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aT
	goto h
K:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&255 != 7 {
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aZ = Fn5221(m, aY)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	goto b
L:
	if D&65280 == 0 {
		v = D
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1 + 1
	goto b
m:
	aj = ah
	ak = n
	goto A
}
func Fn1457(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, ct, d, a1, cu, a2, aE, cv, cw, a3, cx, cy, aF, cz, cA, a4 int32
	var cB, cC, aG, cD, a5, a6, cE, cF, cG, am, cH, cI, aH, an, a7, aI int32
	var cJ, aJ, c, ao, B, g, a8, a9, ba, e, aK, bb, f, cK, O, bc int32
	var bd, P, cL, Q, be, bf, R, cM, S, bg, bh, bi, T, cN, bj, t int32
	var h, i, cO, ap, aL, cP, bk, bl, bm, aM, aN, aq, C, D, ar, bn int32
	var cQ, bo, u, bp, q, bq, cR, U, br, bs, V, cS, W, bt, bu, X int32
	var cT, Y, bv, bw, bx, Z, cU, by, v, j, k, cV, as, aO, cW, bz int32
	var bA, bB, aP, aQ, at, E, F, au, bC, cX, bD, bE, G, bF, bG, aR int32
	var aS, bH, bI, cY, bJ, cZ, w, r, s, bK, av, bL, c0, c1, c2, c3 int32
	var aw, x, bM, c4, aa, bN, bO, ab, c5, ac, bP, bQ, ad, c6, ae, bR int32
	var bS, af, c7, bT, y, l, n, c8, ax, aT, c9, bU, bV, bW, aU, aV int32
	var ay, H, I, az, bX, da, bY, bZ, J, aA, z, b0, db, ag, b1, b2 int32
	var ah, dc, ai, b3, b4, aj, dd, ak, b5, b6, al, de, b7, A, o, p int32
	var df, aB, aW, dg, b8, b9, ca, aX, aY, aC, K, L, aD, cb, dh, cc int32
	var cd, N, ce, cf, cg, aZ, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var di, cr, cs int32
	a0 = 0
	ct = m.G0
	d = ct - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a1&-2 == 2 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto e
	}
	a2 = 0
	cn = 1
	co = a0
	cp = a2
	cq = a2
D:
	m.StepsLeft = b - 1
	Fn3421(m, cn, co, 0, cp, cq)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto e
	}
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return
C:
	aE = l0 + 48
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cv != 6 {
		goto E
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cw
F:
	aF = l0 + 64
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cz != 6 {
		goto G
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cA
H:
	if a1 == 2 {
		goto p
	}
	aG = l0 + 80
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if cD != 4 {
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	am = a5
J:
	if -1 < am {
		an = am
		goto K
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aH = cI + am
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	if aH < 0 {
		goto L
	}
	an = aH
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if uint32(an) <= uint32(aI) {
		goto M
	}
L:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8560744, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ == 0 {
		goto k
	}
e:
	m.StepsLeft = b
	return
q:
	cn = 9
	co = ck
	cp = cl
	cq = cm
	goto D
r:
	ck = ci
	cl = 4
	cm = cj
	goto q
E:
	a3 = 1
	m.StepsLeft = b - 1
	cx = Fn3453(m, aE, d+12, a3)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto e
	}
	if cx == 0 {
		ci = a3
		cj = aE
		goto r
	}
	goto F
G:
	a4 = 2
	m.StepsLeft = b - 1
	cB = Fn3453(m, aF, d+8, a4)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto e
	}
	if cB == 0 {
		ci = a4
		cj = aF
		goto r
	}
	goto H
p:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = cG
	goto J
I:
	a6 = 3
	m.StepsLeft = b - 1
	cE = Fn3446(m, aG, d+4, a6)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto e
	}
	if cE != 0 {
		goto p
	}
	ck = a6
	cl = 0
	cm = aG
	goto q
M:
	aJ = a7 + 16
	c = aJ + an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if B == 0 {
		ch = c
		goto s
	}
	g = aI - an
	if uint32(g) < uint32(B) {
		goto j
	}
	a8 = ao + 16
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[3]))))
	e = base.I32_extend8_s(ba)
	aK = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[4]))))
	f = base.I32_extend8_s(bb)
	if c&3 == aK {
		goto t
	}
	if g == 0 {
		goto t
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cK != f&255 {
		goto N
	}
	C = c
	D = g
f:
	ar = C
	bn = D
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cQ != f&255 {
		goto P
	}
	u = ar
Q:
	if bb == ba {
		G = aK
		goto R
	}
	if u != 0 {
		goto S
	}
	bp = g
T:
	if B == 1 {
		goto U
	}
	q = g
V:
	bq = 0
	if c&3 == bq {
		goto u
	}
	if q == 0 {
		goto u
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cR != e&255 {
		goto W
	}
	E = c
	F = q
g:
	au = E
	bC = F
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cX != e&255 {
		goto Y
	}
	bE = au
Z:
	G = bE
R:
	if uint32(u) < uint32(G) {
		goto aa
	}
	bF = G
ab:
	if u != 0 {
		goto ac
	}
	bG = G
ad:
	if G != 0 {
		goto ae
	}
	aR = u
af:
	if B == 1 {
		aZ = aR
		goto v
	}
	aS = aJ + aI - B
	bH = B + -1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(a8+bH))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[4]))))
	bJ = 255
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[3]))))
	w = aR
	r = G
	s = u
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto j
	}
	if uint32(aS) < uint32(w) {
		goto j
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(w+bH))))
	if cY&bJ == bK {
		goto ah
	}
	if cZ&bJ != bK {
		goto ai
	}
ah:
	av = 17
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = ao + av
	if uint32(ao+B+15) <= uint32(bL) {
		aZ = w
		goto v
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[4]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+av+-16))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[4]))))
	if c1 == c3 {
		av = av + 1
		goto aj
	}
ai:
	if s != w {
		J = s
		goto ak
	}
	aw = s + 1
	x = aS - s
	bM = 0
	if aw&3 == bM {
		goto w
	}
	if x == 0 {
		goto w
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if c4 != f&255 {
		goto al
	}
	H = aw
	I = x
h:
	az = H
	bX = I
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if da != f&255 {
		goto an
	}
	bZ = az
ao:
	J = bZ
ak:
	if r != w {
		N = r
		goto ap
	}
	aA = r + 1
	z = aS - r
	b0 = 0
	if aA&3 == b0 {
		goto x
	}
	if z == 0 {
		goto x
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if db != e&255 {
		goto aq
	}
	K = aA
	L = z
i:
	aD = K
	cb = L
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if dh != e&255 {
		goto as
	}
	cd = aD
at:
	N = cd
ap:
	if uint32(J) < uint32(N) {
		goto au
	}
	ce = N
av:
	if J != 0 {
		goto aw
	}
	cf = N
ax:
	if N != 0 {
		goto ay
	}
	cg = J
az:
	w = cg
	r = N
	s = J
	goto ag
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ch - aJ
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto k
l:
	u = 0
	goto Q
a:
	if t == 0 {
		goto l
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cO == f&255 {
		aN = h
		aq = i
		goto y
	}
	if uint32(i) < 4 {
		aN = h
		aq = i
		goto y
	}
	ap = h
	aL = i
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	bk = cP ^ f&255*16843009
	bl = -2139062144
	if (16843008-bk|bk)&bl != bl {
		C = ap
		D = aL
		goto f
	}
	bm = ap + 4
	aM = aL + -4
	if 3 < uint32(aM) {
		ap = bm
		aL = aM
		goto aA
	}
	aN = bm
	aq = aM
y:
	if aq == 0 {
		goto l
	}
	C = aN
	D = aq
	goto f
t:
	t = base.B2i32(g != aK)
	h = c
	i = g
	goto a
N:
	O = g + -1
	bc = 0
	bd = base.B2i32(O != bc)
	P = c + 1
	if P&3 == bc {
		t = bd
		h = P
		i = O
		goto a
	}
	if O == 0 {
		t = bd
		h = P
		i = O
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cL == f&255 {
		C = P
		D = O
		goto f
	}
	Q = g + -2
	be = 0
	bf = base.B2i32(Q != be)
	R = c + 2
	if R&3 == be {
		t = bf
		h = R
		i = Q
		goto a
	}
	if Q == 0 {
		t = bf
		h = R
		i = Q
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cM == f&255 {
		C = R
		D = Q
		goto f
	}
	S = g + -3
	bg = 0
	bh = base.B2i32(S != bg)
	bi = 3
	T = c + bi
	if T&bi == bg {
		t = bh
		h = T
		i = S
		goto a
	}
	if S == 0 {
		t = bh
		h = T
		i = S
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cN == f&255 {
		C = T
		D = S
		goto f
	}
	bj = g + -4
	t = base.B2i32(bj != 0)
	h = c + 4
	i = bj
	goto a
P:
	bo = bn + -1
	if bo != 0 {
		ar = ar + 1
		bn = bo
		goto O
	}
	goto l
S:
	bp = u - c
	goto T
U:
	q = bp
	goto V
m:
	bE = 0
	goto Z
b:
	if v == 0 {
		goto m
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cV == e&255 {
		aQ = j
		at = k
		goto z
	}
	if uint32(k) < 4 {
		aQ = j
		at = k
		goto z
	}
	as = j
	aO = k
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	bz = cW ^ e&255*16843009
	bA = -2139062144
	if (16843008-bz|bz)&bA != bA {
		E = as
		F = aO
		goto g
	}
	bB = as + 4
	aP = aO + -4
	if 3 < uint32(aP) {
		as = bB
		aO = aP
		goto aB
	}
	aQ = bB
	at = aP
z:
	if at == 0 {
		goto m
	}
	E = aQ
	F = at
	goto g
u:
	v = base.B2i32(q != bq)
	j = c
	k = q
	goto b
W:
	U = q + -1
	br = 0
	bs = base.B2i32(U != br)
	V = c + 1
	if V&3 == br {
		v = bs
		j = V
		k = U
		goto b
	}
	if U == 0 {
		v = bs
		j = V
		k = U
		goto b
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cS == e&255 {
		E = V
		F = U
		goto g
	}
	W = q + -2
	bt = 0
	bu = base.B2i32(W != bt)
	X = c + 2
	if X&3 == bt {
		v = bu
		j = X
		k = W
		goto b
	}
	if W == 0 {
		v = bu
		j = X
		k = W
		goto b
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cT == e&255 {
		E = X
		F = W
		goto g
	}
	Y = q + -3
	bv = 0
	bw = base.B2i32(Y != bv)
	bx = 3
	Z = c + bx
	if Z&bx == bv {
		v = bw
		j = Z
		k = Y
		goto b
	}
	if Y == 0 {
		v = bw
		j = Z
		k = Y
		goto b
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cU == e&255 {
		E = Z
		F = Y
		goto g
	}
	by = q + -4
	v = base.B2i32(by != 0)
	j = c + 4
	k = by
	goto b
Y:
	bD = bC + -1
	if bD != 0 {
		au = au + 1
		bC = bD
		goto X
	}
	goto m
aa:
	bF = u
	goto ab
ac:
	bG = bF
	goto ad
ae:
	aR = bG
	goto af
v:
	if aZ != 0 {
		ch = aZ
		goto s
	}
	goto j
n:
	bZ = 0
	goto ao
c:
	if y == 0 {
		goto n
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if c8 == f&255 {
		aV = l
		ay = n
		goto A
	}
	if uint32(n) < 4 {
		aV = l
		ay = n
		goto A
	}
	ax = l
	aT = n
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	bU = c9 ^ f&255*16843009
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		H = ax
		I = aT
		goto h
	}
	bW = ax + 4
	aU = aT + -4
	if 3 < uint32(aU) {
		ax = bW
		aT = aU
		goto aC
	}
	aV = bW
	ay = aU
A:
	if ay == 0 {
		goto n
	}
	H = aV
	I = ay
	goto h
w:
	y = base.B2i32(x != bM)
	l = aw
	n = x
	goto c
al:
	aa = x + -1
	bN = 0
	bO = base.B2i32(aa != bN)
	ab = s + 2
	if ab&3 == bN {
		y = bO
		l = ab
		n = aa
		goto c
	}
	if aa == 0 {
		y = bO
		l = ab
		n = aa
		goto c
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c5 == f&255 {
		H = ab
		I = aa
		goto h
	}
	ac = x + -2
	bP = 0
	bQ = base.B2i32(ac != bP)
	cr = 3
	ad = s + cr
	if ad&cr == bP {
		y = bQ
		l = ad
		n = ac
		goto c
	}
	if ac == 0 {
		y = bQ
		l = ad
		n = ac
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c6 == f&255 {
		H = ad
		I = ac
		goto h
	}
	ae = x + -3
	bR = 0
	bS = base.B2i32(ae != bR)
	af = s + 4
	if af&3 == bR {
		y = bS
		l = af
		n = ae
		goto c
	}
	if ae == 0 {
		y = bS
		l = af
		n = ae
		goto c
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if c7 == f&255 {
		H = af
		I = ae
		goto h
	}
	bT = x + -4
	y = base.B2i32(bT != 0)
	l = s + 5
	n = bT
	goto c
an:
	bY = bX + -1
	if bY != 0 {
		az = az + 1
		bX = bY
		goto am
	}
	goto n
o:
	cd = 0
	goto at
d:
	if A == 0 {
		goto o
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if df == e&255 {
		aY = o
		aC = p
		goto B
	}
	if uint32(p) < 4 {
		aY = o
		aC = p
		goto B
	}
	aB = o
	aW = p
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aB)))
	b8 = dg ^ e&255*16843009
	b9 = -2139062144
	if (16843008-b8|b8)&b9 != b9 {
		K = aB
		L = aW
		goto i
	}
	ca = aB + 4
	aX = aW + -4
	if 3 < uint32(aX) {
		aB = ca
		aW = aX
		goto aD
	}
	aY = ca
	aC = aX
B:
	if aC == 0 {
		goto o
	}
	K = aY
	L = aC
	goto i
x:
	A = base.B2i32(z != b0)
	o = aA
	p = z
	goto d
aq:
	ag = z + -1
	b1 = 0
	b2 = base.B2i32(ag != b1)
	ah = r + 2
	if ah&3 == b1 {
		A = b2
		o = ah
		p = ag
		goto d
	}
	if ag == 0 {
		A = b2
		o = ah
		p = ag
		goto d
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if dc == e&255 {
		K = ah
		L = ag
		goto i
	}
	ai = z + -2
	b3 = 0
	b4 = base.B2i32(ai != b3)
	cs = 3
	aj = r + cs
	if aj&cs == b3 {
		A = b4
		o = aj
		p = ai
		goto d
	}
	if ai == 0 {
		A = b4
		o = aj
		p = ai
		goto d
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dd == e&255 {
		K = aj
		L = ai
		goto i
	}
	ak = z + -3
	b5 = 0
	b6 = base.B2i32(ak != b5)
	al = r + 4
	if al&3 == b5 {
		A = b6
		o = al
		p = ak
		goto d
	}
	if ak == 0 {
		A = b6
		o = al
		p = ak
		goto d
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if de == e&255 {
		K = al
		L = ak
		goto i
	}
	b7 = z + -4
	A = base.B2i32(b7 != 0)
	o = r + 5
	p = b7
	goto d
as:
	cc = cb + -1
	if cc != 0 {
		aD = aD + 1
		cb = cc
		goto ar
	}
	goto o
au:
	ce = J
	goto av
aw:
	cf = ce
	goto ax
ay:
	cg = cf
	goto az
}
func Fn1461(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, d, l, z, A, Z, n, o, aa, ab, B, ac, ad, C, D, p int32
	var ae, af, E, ag, ah, q, ai, F, G, aj, ak, H, I, al, c, i int32
	var f, am, J, K, r, s, t, u, an, L, e, j, ao, N, O, v int32
	var P, w, ap, Q, x, R, g, aq, S, T, h, k, U, y, V, W int32
	var ar, as, X int32
	Y = m.G0
	d = Y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 76
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = -4
	if uint32(z) < uint32(l+z) {
		goto f
	}
	A = 1
	m.StepsLeft = b - 1
	Fn3420(m, A, 3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = 0
	r = A
	s = n
	t = n
	u = n
c:
	m.StepsLeft = b - 1
	Fn3421(m, r, s, 0, u, t)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(f) <= uint32(e) {
		goto h
	}
	m.StepsLeft = b - 1
	j = Fn5419(m, e, 1, c&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	N = e + c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	v = j + 16
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if w == O {
		goto i
	}
	base.MemoryCopy(m, v, P+16, w)
i:
	if c == 0 {
		goto j
	}
	base.MemoryCopy(m, v+w, i, c)
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(v+N))) = uint8(ap)
	goto b
f:
	o = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 6 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
l:
	C = 8581307
	D = 2
	if l == 1 {
		c = D
		i = C
		goto d
	}
	p = l0 + 64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae != 4 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
n:
	if l != 3 {
		c = D
		i = C
		goto d
	}
	q = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai != 6 {
		goto o
	}
	H = q
p:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	al = *(*int32)(unsafe.Add(a, uint32(I)+12))
	c = al
	i = I + 16
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < f {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	r = 9
	s = J
	t = K
	u = 4
	goto c
k:
	B = 1
	m.StepsLeft = b - 1
	ac = Fn3453(m, o, d+8, B)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		J = B
		K = o
		goto e
	}
	goto l
m:
	E = 2
	m.StepsLeft = b - 1
	ag = Fn3446(m, p, d+4, E)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto n
	}
	r = 9
	s = E
	t = p
	u = 0
	goto c
o:
	F = d + 12
	G = 3
	m.StepsLeft = b - 1
	aj = Fn3453(m, q, F, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		J = G
		K = q
		goto e
	}
	H = F
	goto p
h:
	Q = base.I32_div_u_s(e, f)
	x = Q * f
	R = Q + base.B2i32(e != x)
	m.StepsLeft = b - 1
	g = Fn5419(m, R, c, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R*c + e
	S = 16
	T = L + S
	h = g + S
	k = T
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T+e-f+1) <= uint32(k) {
		goto r
	}
	if f == 0 {
		goto s
	}
	base.MemoryCopy(m, h, k, f)
s:
	U = h + f
	if c == 0 {
		goto t
	}
	base.MemoryCopy(m, U, i, c)
t:
	h = U + c
	k = k + f
	goto q
r:
	if e == x {
		W = h
		goto u
	}
	y = e - x
	if y == 0 {
		goto v
	}
	base.MemoryCopy(m, h, k, y)
v:
	V = h + y
	if c == 0 {
		goto w
	}
	base.MemoryCopy(m, V, i, c)
w:
	W = V + c
u:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if as&64 != 0 {
		goto x
	}
	X = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	goto b
x:
	X = 6
	goto y
}
func Fn1504(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, x, i, O, y, j, P, Q, z, R, S, T, p, q, r int32
	var A, U, B, k, V, W, C, l, D, d, f, n, s, X, Y, Z int32
	var aa, E, g, F, G, t, ab, ac, ad, h, u, H, ae, af, v, ag int32
	var e, I, w, ah, ai, aj, J, ak, al, am, K, an, ao, ap, aq, ar int32
	var as, at, au, av, o, aw, ax, L, ay int32
	N = m.G0
	c = N - 16
	m.G0 = c
	x = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x) < uint32(i) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, -1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = 0
	p = x
	q = y
	r = y
f:
	A = 0
	m.StepsLeft = b - 1
	Fn3421(m, p, r, A, A, q)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
l:
	B = i + -1
	k = B << 2
	if uint32(k) < 32769 {
		goto m
	}
	m.StepsLeft = b - 1
	V = Fn5415(m, k)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = V
n:
	D = l0 + 64
	d = D
	f = 1
	n = l
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != f {
		goto p
	}
	g = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == B {
		goto r
	}
	F = D + g<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if G == 1 {
		goto s
	}
	if G != 7 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+20))
	h = ac
	u = ad
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if H == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H != 6 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	I = af
w:
	m.StepsLeft = b - 1
	w = Fn1505(m, ae, I)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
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
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	if al != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	am = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if am&64 != 0 {
		goto x
	}
	K = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
b:
	if uint32(k) < 32769 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto g
k:
	j = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P != 4 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
A:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if T&8 == 0 {
		goto l
	}
	p = 11
	q = j
	r = i
	goto f
a:
	m.StepsLeft = b
	return
z:
	z = 1
	m.StepsLeft = b - 1
	R = Fn3446(m, j, c+12, z)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto A
	}
	p = 9
	q = j
	r = z
	goto f
m:
	C = c - (k+15)&-16
	m.G0 = C
	l = C
	goto n
p:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if s == 7 {
		goto e
	}
	if s == 6 {
		goto B
	}
	if s == 1 {
		E = 0
		goto i
	}
	m.StepsLeft = b - 1
	X = Fn3453(m, d, n, f+1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3429(m, f+1, 26, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
e:
	d = d + 16
	f = f + 1
	n = n + 4
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	goto e
B:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aa
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ax&64 != 0 {
		goto D
	}
	L = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto b
h:
	g = g + 1
	goto q
j:
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	if aw != 0 {
		goto b
	}
	if o != 0 {
		goto C
	}
	goto h
t:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l+g<<2)))
	m.StepsLeft = b - 1
	au = Fn1505(m, as, at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = au
	goto j
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aq = Fn1505(m, ao, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	o = aq
	goto j
c:
	h = h + (ab<<1&8 ^ 24)
	u = u + -1
	goto u
F:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	if an != 0 {
		goto b
	}
	goto c
v:
	m.StepsLeft = b - 1
	v = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if v == 0 {
		goto F
	}
	e = v
	I = v
	goto w
x:
	K = 6
	goto y
D:
	L = 6
	goto E
}
func Fn1515(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, c, A, o, ab, p, q, ac, ad, B, ae, af, r, ag, ah, C int32
	var ai, aj, s, ak, D, E, al, am, F, G, t, u, v, an, ao, H int32
	var ap, aq, I, J, g, h, i, w, x, ar, as, at, au, av, j, e int32
	var aw, y, ax, K, l, n, z, d, ay, az, L, N, O, k, P, f int32
	var aA, aB, Q, aC, R, S, T, U, V, W, X, Y, Z, aD int32
	aa = m.G0
	c = aa - 16
	m.G0 = c
	A = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(o+-5) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 0
	W = p
	X = A
	Y = p
	Z = p
i:
	m.StepsLeft = b - 1
	Fn3421(m, X, Y, 0, W, Z)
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
h:
	q = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac != 6 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
k:
	r = l0 + 64
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag != 4 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
m:
	if o != 2 {
		goto n
	}
	g = 1
	h = 8570557
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w < 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(x) < uint32(w) {
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ar&64 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
a:
	m.StepsLeft = b
	return
e:
	W = T
	X = 9
	Y = U
	Z = V
	goto i
f:
	T = 4
	U = R
	V = S
	goto e
j:
	B = 1
	m.StepsLeft = b - 1
	ae = Fn3453(m, q, c+8, B)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		R = B
		S = q
		goto f
	}
	goto k
g:
	T = 0
	U = I
	V = J
	goto e
l:
	C = 2
	m.StepsLeft = b - 1
	ai = Fn3446(m, r, c+4, C)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		I = C
		J = r
		goto g
	}
	goto m
n:
	s = l0 + 80
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ak != 6 {
		goto r
	}
	F = s
s:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	t = G + 16
	u = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if o != 4 {
		g = u
		h = t
		goto c
	}
	v = l0 + 96
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if an != 4 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	g = u
	h = t
	goto c
r:
	D = c + 12
	E = 3
	m.StepsLeft = b - 1
	al = Fn3453(m, s, D, E)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		R = E
		S = s
		goto f
	}
	F = D
	goto s
t:
	H = 4
	m.StepsLeft = b - 1
	ap = Fn3446(m, v, c, H)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		g = u
		h = t
		goto c
	}
	I = H
	J = v
	goto g
p:
	if g != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3436(m, 3)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
q:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(au) < 3 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3433(m, 4, 8529277, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
v:
	j = w - x
	m.StepsLeft = b - 1
	e = Fn5419(m, 1, x, j&-8+24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	y = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ax {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
		l = y
		n = y
	}
d:
	z = e + 16
	d = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == d {
		goto A
	}
	ay = base.I32_rem_u_s(d, g)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h+ay))))
	L = d + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*uint8)(unsafe.Add(a, uint32(z+d))) = uint8(az)
	d = L
	goto z
y:
	K = int32(uint32(j) >> 1)
	l = j - K
	n = K
	goto d
w:
	l = 0
	n = j
	goto d
x:
	l = j
	n = 0
	goto d
A:
	N = z + d
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if k == 0 {
		goto B
	}
	base.MemoryCopy(m, N, O+16, k)
B:
	P = k + d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	f = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != f {
		aA = base.I32_rem_u_s(f, g)
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(h+aA))))
		Q = 1
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = P + f + Q
		*(*uint8)(unsafe.Add(a, uint32(N+k+f))) = uint8(aB)
		f = f + Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(z+k+d+f))) = uint8(aC)
	goto b
}
func Fn1520(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, U, c, p, A, B, V, C, q, W, X, D, Y, Z, r, aa int32
	var ab, E, ac, ad, s, F, G, ae, af, ag, t, u, v, H, I, J int32
	var K, ah, ai, g, aj, L, N, d, ak, O, al, am, an, ao, P, ap int32
	var Q, aq, ar, h, j, as, w, R, at, au, k, x, av, aw, S, T int32
	var y, e, f, i, l, n, ax, ay, az, aA, aB, aC, o, aD int32
	_ = az
	z = 0
	U = m.G0
	c = U - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = -4
	if uint32(A) < uint32(p+A) {
		goto m
	}
	B = 1
	m.StepsLeft = b - 1
	Fn3420(m, B, 3)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = 0
	H = C
	I = z
	J = B
	K = C
n:
	m.StepsLeft = b - 1
	Fn3421(m, J, I, 0, H, K)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = c + 288
	m.StepsLeft = b
	return
j:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch ak {
	case 0:
		goto o
	case 1, 2:
		goto p
	default:
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8478445, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
d:
	L = 0
	N = L
	d = L
	goto j
e:
	if g == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = aj
	d = g + 16
	goto j
q:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	g = ai
	goto e
m:
	q = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W != 6 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = X
s:
	if p == 1 {
		goto d
	}
	r = l0 + 64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa != 4 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
u:
	if p != 3 {
		goto d
	}
	s = l0 + 80
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if F == 6 {
		goto q
	}
	if F == 1 {
		g = 0
		goto e
	}
	G = 3
	m.StepsLeft = b - 1
	ae = Fn3453(m, s, c+16, G)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = ag
	goto e
a:
	m.StepsLeft = b
	return
f:
	H = t
	I = u
	J = 9
	K = v
	goto n
r:
	D = 1
	m.StepsLeft = b - 1
	Y = Fn3453(m, q, c+284, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto s
	}
	t = 4
	u = D
	v = q
	goto f
t:
	E = 2
	m.StepsLeft = b - 1
	ac = Fn3446(m, r, c+12, E)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto u
	}
	t = 0
	u = E
	v = r
	goto f
v:
	t = 5
	u = G
	v = s
	goto f
k:
	if d == 0 {
		h = Q
		goto w
	}
	m.StepsLeft = b - 1
	Fn1415(m, d, N, c+16)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+284))
	h = ar
w:
	j = h + 16
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	w = j + as
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if R == 45 {
		goto x
	}
	if R != 39 {
		k = j
		goto g
	}
	if d == 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	if at&255 == 0 {
		goto c
	}
	k = j
g:
	x = w + -1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if av != 45 {
		y = w
		goto y
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	if aw&255 != 0 {
		goto z
	}
	S = x
A:
	if d != 0 {
		goto B
	}
	T = x
C:
	y = T
y:
	e = k
	f = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) <= uint32(e) {
		goto E
	}
	i = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = e + i
	if uint32(y) <= uint32(l) {
		goto l
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32(n|32+-97) < 26 {
		goto h
	}
	if d == 0 {
		goto G
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+n))))
	if ax != 0 {
		goto h
	}
G:
	if n == 45 {
		goto h
	}
	if n != 39 {
		goto l
	}
h:
	i = i + 1
	goto F
p:
	m.StepsLeft = b - 1
	an = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	P = *(*int32)(unsafe.Add(a, uint32(c)+284))
	ap = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ap == 0 {
		goto b
	}
	Q = P
	goto k
o:
	O = *(*int32)(unsafe.Add(a, uint32(c)+284))
	al = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if al != 0 {
		Q = O
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
c:
	k = h + 17
	goto g
x:
	if d == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	if au&255 != 0 {
		k = j
		goto g
	}
	goto c
z:
	S = w
	goto A
B:
	T = S
	goto C
E:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
l:
	if uint32(l) <= uint32(e) {
		o = f
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch ay + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	o = f + 1
i:
	e = l + 1
	f = o
	goto D
I:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.StepsLeft = b - 1
	Fn3489(m, l1, e-aB+-16, e, i)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = f
	goto i
H:
	m.StepsLeft = b - 1
	az = Fn3494(m, l1, e, i)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = f
	goto i
}
func Fn1610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aG, B, Y, s, Z, C, aa, D, aH, E, ab, d, i, t, F, j int32
	var G, u, H, b, I, v, J, g, K, e, L, f, N, h, O, ac int32
	var l, ad, q, ae, aI, aJ, aK, P, af, ag, o, aL, w, ah, ai, Q int32
	var aM, R, aj, S, ak, aN, n, p, r, aO, x, al, am, y, z, T int32
	var an, ao, aP, ap, U, aq, ar, aQ, V, as, at, au, W, av, aw, A int32
	var ax, ay, az, aR, aA, aB, X, k, aC, aD, aE, aF int32
	_ = aR
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l2
	Y = l3
	s = l4
	Z = aG
	C = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa == 0 {
		goto r
	}
	m.StepsLeft = c - 1
	D = Fn715(m, aa)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(D)+16))
	i = E
	F = B
	G = Y
	H = s
	I = Z
	J = ab + C
	K = D
	L = E + ab
	N = 0
	O = E
	d = i
	t = F
	j = G
	u = H
	b = I
	v = J
	g = K
	e = L
	f = N
	h = O
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(d) {
		k = f
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch ac {
	case 0:
		goto t
	case 1:
		goto c
	case 2:
		ag = d
		goto d
	case 3:
		w = d
		goto e
	case 4:
		Q = d
		goto f
	case 5:
		goto u
	case 6:
		y = d
		z = f
		T = h
		goto g
	case 7:
		U = d
		aq = f
		ar = h
		goto h
	case 8:
		goto v
	case 9:
		goto w
	default:
		goto b
	}
r:
	if s == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C
x:
	m.StepsLeft = c
	return 2
s:
	m.StepsLeft = c
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	i = aF
	d = i
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aC == g {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aD != 0 {
		goto z
	}
	aE = j
A:
	*(*int32)(unsafe.Add(a, uint32(aE))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
y:
	B = t
	Y = j
	s = u
	Z = b
	C = v
	goto q
w:
	X = e - d
	if d == h {
		goto j
	}
	if X == 0 {
		goto j
	}
	base.MemoryCopy(m, h, d, X)
j:
	k = X + f
	goto a
k:
	aR = base.B2i32(A&255 == 10)
	if A&255 == 10 {
		goto B
	}
	aA = 9
C:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aA
	if A&255 == 10 {
		goto D
	}
	aB = V
E:
	i = aB
	F = as
	G = at
	H = au
	I = W
	J = av
	K = aw
	L = ax
	N = ay
	O = az
	d = i
	t = F
	j = G
	u = H
	b = I
	v = J
	g = K
	e = L
	f = N
	h = O
	goto b
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = U
	as = t
	at = j
	au = u
	W = b
	av = v
	aw = g
	A = aQ
	ax = e
	ay = aq
	az = ar
	goto k
F:
	if n == h {
		ap = p
		goto G
	}
	if r == 0 {
		goto H
	}
	base.MemoryCopy(m, h, n, r)
H:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = aP
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = ap - r
	k = r + f
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6
	k = al
	goto a
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if an != 13 {
		V = y
		as = t
		at = j
		au = u
		W = b
		av = v
		aw = g
		A = an
		ax = e
		ay = z
		az = T
		goto k
	}
	ao = y + 1
	if ao != e {
		U = ao
		aq = z
		ar = T
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7
	k = z
	goto a
l:
	r = e - n
	if uint32(r) < uint32(p) {
		goto F
	}
	if n == h {
		x = p
		goto J
	}
	if p == 0 {
		goto K
	}
	base.MemoryCopy(m, h, n, p)
K:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	x = aO
J:
	al = x + f
	am = n + x
	if am == e {
		goto I
	}
	y = am
	z = al
	T = h + x
	goto g
u:
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	n = d
	p = aN
	goto l
m:
	if aj&255 != 10 {
		aF = R
		goto i
	}
	S = R + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8
	i = S
	d = i
	goto b
f:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = Q
	aj = aM
	goto m
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ah != 13 {
		R = w
		aj = ah
		goto m
	}
	ai = w + 1
	if ai != e {
		Q = ai
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	k = f
	goto a
d:
	o = ag
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(o) {
		goto n
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch aL + -10 {
	case 0, 3:
		goto n
	default:
	}
	o = o + 1
	goto M
o:
	if l == e {
		k = f
		goto a
	}
	ag = l
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	goto o
v:
	i = e
	d = i
	goto b
c:
	l = d
	ad = base.B2i32(ac == 0)
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(l) {
		goto o
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ae = (q + -48) & 255
	if 9 < uint32(ae) {
		goto P
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	P = aI<<4 | ae
p:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	l = l + af
	ad = 0
	goto O
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto c
Q:
	if ad&1 == 0 {
		goto N
	}
	aF = l
	goto i
P:
	if !(5 < uint32((q+-65)&255)) {
		aJ = *(*int32)(unsafe.Add(a, uint32(b)))
		P = q + aJ<<4 + -55
		goto p
	}
	if 5 < uint32((q+-97)&255) {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	P = q + aK<<4 + -87
	goto p
n:
	if o == e {
		k = f
		goto a
	}
	w = o
	goto e
L:
	if S != e {
		n = S
		p = ak
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	k = f
	goto a
B:
	aA = 0
	goto C
D:
	aB = V + 1
	goto E
z:
	aE = aD
	goto A
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	a := m.M
	var r, s, e, t, ag, u, v, ah, w, x, ai, y, z, A, aj, B int32
	var ak, C, al, D, am, E, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var F, G, ax, H, f, j, g, h, k, l, n, b, o, p, q, I int32
	var J, K, L, ay, N, O, P, Q, az, i, aA, R, aB, aC, aD, S int32
	var aE, aF, aG, aH, T, U, d, V, aI, W, X, aJ, Y, Z, aK, aa int32
	var ab, aL, ac, aM, ad, aN, ae, aO, af, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX int32
	_ = aw
	r = l4 >> 31
	s = 14
	e = 1020
	t = int32(uint32(l0)>>(uint(s)%32)) & e
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	u = 22
	v = int32(uint32(l0)>>(uint(u)%32)) & e
	ah = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	w = 6
	x = int32(uint32(l0)>>(uint(w)%32)) & e
	ai = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	y = 255
	z = 2
	A = l0 & y << (uint(z) % 32)
	aj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	B = int32(uint32(l1)>>(uint(u)%32)) & e
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11])))
	C = int32(uint32(l1)>>(uint(s)%32)) & e
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[12])))
	D = int32(uint32(l1)>>(uint(w)%32)) & e
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	E = l1 & y << (uint(z) % 32)
	an = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	aq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	aw = base.B2i32(0 < l4)
	if 0 < l4 {
		F = 76
	} else {
		F = 204
	}
	if 0 < l4 {
		G = 12
	} else {
		G = 140
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	H = l5
	f = ag | ah | ai | aj | ak | al | am | an
	j = l4 ^ r - r
	g = ao | ap | aq | ar | as | at | au | av
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if j == 0 {
			break
		}
		k = 0
		n = H
		o = f
		q = g
		h = k
		l = n
		b = o
		p = q
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if h != 64 {
				I = 16515072
				J = 258048
				K = 4032
				L = base.I32_rotl(b, int32(23))&I | int32(uint32(b)>>11)&J | int32(uint32(b)>>13)&K | int32(uint32(b)>>15)&63
				ay = *(*int32)(unsafe.Add(a, uint32(l5+G+h)))
				N = b<<5&J | int32(uint32(b)>>31) | b<<7&I | b<<3&K | b<<1&62
				O = (L ^ N) & ax
				P = L ^ ay ^ O
				Q = 4095
				az = int32(*(*uint8)(unsafe.Add(a, uint32(P&Q)+uint32(_consts[23]))))
				i = 2
				aA = *(*int32)(unsafe.Add(a, uint32(az<<(uint(i)%32))+uint32(_consts[24])))
				R = 12
				aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(R)%32)))+uint32(_consts[25]))))
				aC = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(i)%32))+uint32(_consts[26])))
				aD = *(*int32)(unsafe.Add(a, uint32(l5+F+h)))
				S = N ^ aD ^ O
				aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(R)%32)))+uint32(_consts[27]))))
				aF = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(i)%32))+uint32(_consts[28])))
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(S&Q)+uint32(_consts[29]))))
				aH = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(i)%32))+uint32(_consts[30])))
				T = aA | aC | aF | aH ^ p
				k = h + 4
				n = T
				o = T
				q = b
				h = k
				l = n
				b = o
				p = q
				continue
			}
			break
			break
		}
		H = l
		f = p
		j = j + -1
		g = l
		continue
		break
	}
	U = 14
	d = 1020
	V = int32(uint32(g)>>(uint(U)%32)) & d
	aI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[31])))
	W = 22
	X = int32(uint32(g)>>(uint(W)%32)) & d
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
	Y = 6
	Z = int32(uint32(g)>>(uint(Y)%32)) & d
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[33])))
	aa = 2
	ab = g << (uint(aa) % 32) & d
	aL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
	ac = int32(uint32(f)>>(uint(W)%32)) & d
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	ad = int32(uint32(f)>>(uint(U)%32)) & d
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[36])))
	ae = int32(uint32(f)>>(uint(Y)%32)) & d
	aO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[37])))
	af = f << (uint(aa) % 32) & d
	aP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI | aJ | aK | aL | aM | aN | aO | aP
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[39])))
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[41])))
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[43])))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[44])))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[45])))
	aX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ | aR | aS | aT | aU | aV | aW | aX
	m.StepsLeft = c
	return
}
func Fn1711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, h, g, ad, ae, af, d, ag, i, j, k, ah, ai, aj, ak int32
	var c, al, l, n, o, A, B, C, am, D, an, ao, p, E, F, G int32
	var H, I, J, q, K, ap, aq, r, e, ar, as, s, t, u, L, N int32
	var O, P, Q, R, S, T, U, V, at, au, av, v, W, X, Y, Z int32
	var f, w, x, aw, ax, aa, ay, az, aA, aB int32
	var ab, ac int64
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = y + z
	if 2147483646 < uint32(y) {
		goto a
	}
	if 2147483646 < uint32(z) {
		goto a
	}
	g = h + 2
	if 1073741823 <= uint32(g) {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(ab)>>32)) == 0 {
		goto h
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = 48
	d = ae
i:
	if d == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ag != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto c
	}
	j = i
	k = i<<2 + d + -4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	j = j + -1
	k = k + -4
	goto j
b:
	m.StepsLeft = b
	return -1
a:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = h - X
	if uint32(h) < uint32(Y) {
		goto k
	}
	Z = Y
l:
	f = X << 2
	w = Z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 0 {
		goto n
	}
	if x != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(x+f)))
		m.StepsLeft = b - 1
		Fn7239(m, aw)
		a = m.M
		b = m.StepsLeft
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ax&64 == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aa == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(aa+f)))
	if ay != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		aA = *(*int32)(unsafe.Add(a, uint32(az+f)))
		m.StepsLeft = b - 1
		Fn7239(m, aA)
		a = m.M
		b = m.StepsLeft
	}
f:
	f = f + 4
	w = w + -1
	goto m
h:
	m.StepsLeft = b - 1
	af = Fn7241(m, ad, base.I32_wrap_i64(ab))
	a = m.M
	b = m.StepsLeft
	d = af
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ah&64 == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(ac)>>32)) == 0 {
		goto o
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = 48
	c = aj
p:
	if c == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if al != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
	n = l
	o = l<<2 + c + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	n = n + -1
	o = o + -4
	goto q
e:
	if v != 0 {
		goto r
	}
	W = -1
s:
	m.StepsLeft = b
	return W
g:
	q = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = q + 2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0+q))))
	if ap != 0 {
		q = K
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = K >> 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + r
	m.StepsLeft = b - 1
	e = Fn7236(m, r)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = as
	T = ar
v:
	U = 2
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d+S<<(uint(U)%32)+T<<(uint(U)%32)))) = V
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if at&32 == V {
		v = e
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(au+g<<2) < 65537 {
		v = e
		goto e
	}
	av = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = av
	goto b
o:
	m.StepsLeft = b - 1
	ak = Fn7241(m, ai, base.I32_wrap_i64(ac))
	a = m.M
	b = m.StepsLeft
	c = ak
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c
	if l3 != 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = 2
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c+A<<(uint(B)%32)+C<<(uint(B)%32)))) = 0
	H = A
	I = C
x:
	J = 2
	*(*int32)(unsafe.Add(a, uint32(c+H<<(uint(J)%32)+I<<(uint(J)%32)+4))) = 0
	goto g
w:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = am + 144
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if an&32 == 0 {
		goto y
	}
	if !(uint32(D) < 65536) {
		ao = 0
		*(*int32)(unsafe.Add(a, _consts[47])) = ao
		goto b
	}
y:
	m.StepsLeft = b - 1
	p = Fn7236(m, 144)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = 2
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c+E<<(uint(F)%32)+G<<(uint(F)%32)))) = p
	if p == 0 {
		v = 0
		goto e
	}
	base.MemoryCopy(m, p, l3, int32(144))
	H = E
	I = G
	goto x
u:
	s = l0
	t = e
	u = r
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		N = 1
		goto A
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(L)
	if L != 0 {
		s = s + 2
		t = t + 1
		u = u + -1
		goto z
	}
	N = 0
A:
	if N != 0 {
		m.StepsLeft = b - 1
		Fn7239(m, e)
		a = m.M
		b = m.StepsLeft
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = 2
	*(*int32)(unsafe.Add(a, uint32(d+Q<<(uint(R)%32)+O<<(uint(R)%32)))) = e
	S = Q
	T = P
	goto v
r:
	W = 0
	goto s
k:
	Z = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn7239(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	Fn7239(m, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto b
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, R, S, T, U, g, c, v, V, w, x, k, l, y, z int32
	var W, X, A, B, C, D, p, n, q, Y, Z, aa, ab, ac, ad, E int32
	var ae, af, ag, r, F, s, ah, ai, aj, ak, al, am, e, an, ao, G int32
	var ap, aq, ar, as, at, au, H, av, aw, ax, t, I, ay, az, aA, h int32
	var aB, aC, J, aD, aE, aF, aG, K, aH, aI, aJ, j, aK, aL, L, N int32
	var aM, aN, aO, aP, aQ, O, aR, u, o, aS, i, aT, P, aU, aV, aW int32
	var aX, aY, d, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	_ = aZ
	if l4 != 0 {
		goto p
	}
	c = 10433448
q:
	if l0 != 0 {
		goto r
	}
	m.StepsLeft = b
	return 2
p:
	f = 0
	if l4 == f {
		g = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Q == 0 {
		g = f
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if R == 0 {
		g = f
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if S == 0 {
		g = f
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if T == 0 {
		g = f
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	g = base.B2i32(U != 0)
c:
	if g == 1 {
		c = l4
		goto q
	}
	m.StepsLeft = b
	return 10
r:
	if l0 == 0 {
		goto s
	}
	base.MemoryFill(m, l0, int32(0), int32(84))
s:
	v = 2
	if l1 == 0 {
		d = v
		goto a
	}
	if l2 == 0 {
		d = v
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V != 0 {
		goto t
	}
	d = 5
a:
	m.StepsLeft = b - 1
	aZ = Fn1891(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	m.StepsLeft = b
	return d
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3&1 == 0 {
		goto g
	}
	if w == 0 {
		goto g
	}
	if l2 == 0 {
		goto u
	}
	if l1 != 0 {
		goto v
	}
u:
	x = 0
	n = base.B2i32(l2 != x) - base.B2i32(l1 != x)
d:
	if n != 0 {
		goto h
	}
w:
	if l1 != 0 {
		goto x
	}
	F = 0
y:
	if F == 0 {
		goto z
	}
	s = 3
	m.StepsLeft = b - 1
	ah = Fn1848(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		d = s
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn1847(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj == 0 {
		d = s
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn1844(m, l0, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		d = s
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a3
A:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
B:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = a9
	m.StepsLeft = b
	return 0
h:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	q = 3
	m.StepsLeft = b - 1
	Y = Fn1848(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		d = q
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn1847(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		d = q
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn1844(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		d = q
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a2
	goto B
g:
	if w == 0 {
		goto w
	}
	goto h
v:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		goto C
	}
	if k != 0 {
		goto D
	}
C:
	y = 0
	n = base.B2i32(l != y) - base.B2i32(k != y)
	goto d
D:
	z = 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = X - l
	B = k - W + A
	if 0 < B {
		p = z
		goto e
	}
	if 0 <= B {
		goto E
	}
	n = -1
	goto d
e:
	n = p
	goto d
E:
	m.StepsLeft = b - 1
	C = Fn7223(m, l, k, A)
	a = m.M
	b = m.StepsLeft
	if 0 < C {
		p = z
		goto e
	}
	if C != 0 {
		goto F
	}
	D = 0
G:
	p = D
	goto e
F:
	D = -1
	goto G
b:
	m.StepsLeft = b
	return 0
z:
	e = 3
	m.StepsLeft = b - 1
	an = Fn1848(m, l0, l2, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		d = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ap != 0 {
		goto H
	}
	if G != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aq = Fn1847(m, l0, l2, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq == 0 {
		d = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if as == 0 {
		goto I
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a4
j:
	m.StepsLeft = b - 1
	Fn1853(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto A
x:
	E = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ae != 0 {
		r = E
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if af != 0 {
		r = E
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = base.B2i32(ag != 0)
k:
	F = r
	goto y
l:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a7
	goto j
J:
	m.StepsLeft = b - 1
	aF = Fn1847(m, l0, l2, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF == 0 {
		d = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if K == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aH == 0 {
		goto K
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	L = K
	N = aI
L:
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	O = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if O == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	u = O
	o = aR
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	i = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, 16)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if i != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o
	d = e
	goto a
i:
	m.StepsLeft = b - 1
	at = Fn1847(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		d = e
		goto a
	}
	if l0 != 0 {
		goto O
	}
	I = 0
P:
	if I == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ay == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if az != 0 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	h = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, 16)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if h == 0 {
		d = e
		goto a
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	J = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
m:
	m.StepsLeft = b - 1
	aD = Fn1844(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		d = e
		goto a
	}
	goto l
H:
	if G == 0 {
		goto J
	}
	goto i
I:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a5
	goto j
O:
	H = 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av != 0 {
		t = H
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aw != 0 {
		t = H
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = base.B2i32(ax != 0)
n:
	I = t
	goto P
f:
	m.StepsLeft = b - 1
	aU = Fn1844(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	aW = Fn1849(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW == 0 {
		d = e
		goto a
	}
	goto l
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	j = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, 16)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if j == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	L = aL
	N = j
	goto L
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	goto f
N:
	a6 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(i))) = a6
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	P = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if P != 0 {
		u = P
		o = i
		goto M
	}
	goto o
	goto o
}
func Fn2607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, an, e, s, ao, D, E, ap, t, aq, ar, as, at, au, F, G int32
	var H, I, u, h, av, J, K, aw, ax, L, ay, N, v, az, O, P int32
	var aA, aB, k, l, n, o, aC, aD, p, w, x, y, i, Q, R, aE int32
	var S, T, U, aF, V, W, z, X, Y, aG, Z, aa, ab, aH, ac, ad int32
	var ae, aI, af, ag, q, A, ah, ai, aJ, c, aK, f, aL, aM, aN, aO int32
	var aj, aP, ak, r, aQ, aR, d, aS, g, aT, aU, aV, aW, al, aX, am int32
	var j, aY, B, aZ, a0, a1 int32
	_, _ = aN, aV
	C = 0
	an = m.G0
	e = an - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if 4294967292 < uint32(s+-5) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = 0
	k = 1
	l = C
	n = D
	o = D
c:
	m.StepsLeft = b - 1
	Fn3421(m, k, o, 0, l, n)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	ah = ay + 16
	ai = 0
	if A&1 == ai {
		r = ai
		goto e
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+56)))
	m.StepsLeft = b - 1
	c = Fn720(m, ah, q, aJ&1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
g:
	i = h + 58
	Q = 114
	m.StepsLeft = b - 1
	R = Fn7212(m, i, Q)
	a = m.M
	b = m.StepsLeft
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aE == Q {
		goto m
	}
	S = 0
n:
	if S != 0 {
		goto o
	}
	T = 43
	m.StepsLeft = b - 1
	U = Fn7212(m, i, T)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aF == T {
		goto p
	}
	V = 0
q:
	if V == 0 {
		z = y
		goto r
	}
o:
	W = y | 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	z = W
r:
	X = 119
	m.StepsLeft = b - 1
	Y = Fn7212(m, i, X)
	a = m.M
	b = m.StepsLeft
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aG == X {
		goto s
	}
	Z = 0
t:
	if Z != 0 {
		goto h
	}
	aa = 43
	m.StepsLeft = b - 1
	ab = Fn7212(m, i, aa)
	a = m.M
	b = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aH == aa {
		goto u
	}
	ac = 0
v:
	if ac != 0 {
		goto h
	}
	ad = 97
	m.StepsLeft = b - 1
	ae = Fn7212(m, i, ad)
	a = m.M
	b = m.StepsLeft
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aI == ad {
		goto w
	}
	af = 0
x:
	if af == 0 {
		q = x
		A = z
		goto d
	}
h:
	ag = z | 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	q = x
	A = ag
	goto d
i:
	if s == 4 {
		goto y
	}
	w = 0
z:
	if p&3 != 0 {
		q = w
		A = p
		goto d
	}
	x = w
	y = p
	goto g
A:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = aD
	goto i
k:
	E = l1 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if ap != 9 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ar = *(*int32)(unsafe.Add(a, _consts[49]))
	if aq == ar {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	if as == at {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
B:
	F = 1
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	if G != 0 {
		goto C
	}
	H = 9
D:
	if G != 0 {
		goto E
	}
	I = 14
F:
	k = H
	l = I
	n = E
	o = F
	goto c
a:
	m.StepsLeft = b
	return
j:
	u = l1 + 64
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if av != 6 {
		goto G
	}
	L = u
H:
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if s != 2 {
		goto I
	}
	N = 0
	x = N
	y = N
	goto g
C:
	H = F
	goto D
E:
	I = 0
	goto F
G:
	J = e + 12
	K = 2
	m.StepsLeft = b - 1
	aw = Fn3453(m, u, J, K)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		L = J
		goto H
	}
	k = 9
	l = 4
	n = u
	o = K
	goto c
I:
	v = l1 + 80
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if az == 4 {
		O = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
		p = O
		goto i
	}
	P = 3
	m.StepsLeft = b - 1
	aA = Fn3446(m, v, e+8, P)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto A
	}
	k = 9
	l = 0
	n = v
	o = P
	goto c
y:
	w = l1 + 96
	goto z
m:
	S = R
	goto n
p:
	V = U
	goto q
s:
	Z = Y
	goto t
u:
	ac = ab
	goto v
w:
	af = ae
	goto x
e:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aQ&2 == 0 {
		goto J
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(h)+56)))
	m.StepsLeft = b - 1
	d = Fn720(m, ah, q, aR&1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if d != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
l:
	f = h + 8
	if l0 == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	aL = Fn724(m, f, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		r = c
		goto e
	}
	m.StepsLeft = b - 1
	aN = Fn727(m, c, 1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
L:
	aj = 0
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aP
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = c
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	r = c
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
f:
	aY = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	B = Fn4845(m, j, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = B
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1
	goto b
J:
	if r == 0 {
		goto O
	}
	j = r
	goto f
K:
	g = h + 20
	if l0 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	aT = Fn724(m, g, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		j = d
		goto f
	}
	m.StepsLeft = b - 1
	aV = Fn727(m, d, 1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
P:
	al = 0
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = d
R:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
	j = d
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	goto R
}
func Fn2623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, ad, k, s, c, f, g, y, p, ae, h, t, z, e, i int32
	var u, af, A, B, ag, C, D, ah, E, F, ai, G, H, aj, I, J int32
	var ak, K, L, al, v, am, j, N, O, an, P, Q, ao, R, ap, S int32
	var T, aq, U, ar, as, V, W, at, X, Y, w, q, Z, au, r, av int32
	var aw, l, ax, ay, n, az, aA, o, aB, aa, ab, aC, aD int32
	var ac float64
	x = int32(uint32(l1) >> 1)
	m.StepsLeft = b - 1
	d = Fn5419(m, x, 3, 64)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x*3 + 46
	k = l0 + l1
	s = d + 16
	c = l0
	f = s
	g = 45
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(c+3) {
		goto f
	}
	y = c + g
	if uint32(y) <= uint32(k) {
		h = g
		t = y
		goto c
	}
	p = k - c
	ae = base.I32_rem_u_s(p, int32(3))
	if ae != 0 {
		goto g
	}
	h = p
	t = k
c:
	if h != 0 {
		goto h
	}
	z = 96
i:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
	e = c
	i = f + 2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = i + -1
	if uint32(t) <= uint32(e) {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	A = int32(uint32(af) >> 2)
	if A != 0 {
		goto l
	}
	B = 96
m:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(B)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	C = 4
	D = e + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = ag<<(uint(C)%32)&48 | int32(uint32(ah)>>(uint(C)%32))
	if E != 0 {
		goto n
	}
	F = 96
o:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(F)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	G = 2
	H = e + G
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = ai<<(uint(G)%32)&60 | int32(uint32(aj)>>6)
	if I != 0 {
		goto p
	}
	J = 96
q:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(J)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	K = ak & 63
	if K != 0 {
		goto r
	}
	L = 96
s:
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(L)
	e = e + 3
	i = i + 4
	goto j
a:
	m.StepsLeft = b
	return 0
f:
	if uint32(k) <= uint32(c) {
		q = f
		Z = g
		goto t
	}
	v = k - c
	if g != 45 {
		j = f
		N = g
		goto u
	}
	am = v&63 + 32
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(am)
	j = f + 1
	N = 0
u:
	O = 96
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = int32(uint32(an) >> 2)
	if P != 0 {
		goto v
	}
	Q = O
w:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Q)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	S = ao<<(uint(R)%32)&48 | int32(uint32(ap)>>(uint(R)%32))
	if S != 0 {
		goto x
	}
	T = 96
y:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(T)
	if 1 < v {
		goto z
	}
	aq = 96
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(aq)
	w = O
d:
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(w)
	q = j + 4
	Z = N
t:
	if 44 < uint32(Z) {
		r = q
		goto A
	}
	au = 10
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(au)
	r = q + 1
A:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(av)
	aw = 2656
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aw)
	l = r + 2 - s
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ax&64 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn5417(m, d, l&-8+24)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aA & -513
	m.StepsLeft = b
	return n
g:
	ac = float64(3)
	h = p
	t = c + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_floor(base.F64_div(base.F64_convert_i32_u(p), ac)), ac))
	goto c
h:
	z = h&63 + 32
	goto i
k:
	if h != 45 {
		c = e
		f = u
		g = h
		goto b
	}
	al = 10
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(al)
	c = e
	f = i
	g = h
	goto b
l:
	B = A + 32
	goto m
n:
	F = E + 32
	goto o
p:
	J = I + 32
	goto q
r:
	L = K + 32
	goto s
v:
	Q = P + 32
	goto w
x:
	T = S + 32
	goto y
z:
	U = 96
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	V = ar<<2&60 | int32(uint32(as)>>6)
	if V != 0 {
		goto B
	}
	W = U
C:
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(W)
	if v == 2 {
		w = U
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	X = at & 63
	if X != 0 {
		goto D
	}
	Y = 96
E:
	w = Y
	goto d
B:
	W = V + 32
	goto C
D:
	Y = X + 32
	goto E
e:
	m.StepsLeft = b - 1
	o = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ab = l + 1
	if ab == aa {
		goto F
	}
	base.MemoryCopy(m, o+16, s, ab)
F:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aC&64 != 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + -1
G:
	m.StepsLeft = b
	return o
}
func Fn2672(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, f, au, y, av, l, n, aw, ax, z, ay, az, A, B, C, D int32
	var aA, aB, aC, aD, aE, E, aF, F, aG, G, e, o, H, h, aH, aI int32
	var aJ, aK, i, aL, I, J, aM, K, j, k, L, N, aN, aO, O, aP int32
	var p, c, d, aQ, aR, q, r, P, Q, R, S, T, U, s, t, V int32
	var W, X, Y, Z, aa, u, v, ab, ac, ad, ae, af, ag, w, x, ah int32
	var ai, aj, ak, al, am, aS, aT, aU, aV, an, aW, ao, aX, aY, aZ, a0 int32
	var ap, a1, g, a2, a3, a4, aq, a5, ar, a6, a7, a8, a9, as, ba int32
	at = m.G0
	f = at - 16
	m.G0 = f
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if au == 2 {
		goto j
	}
	y = 2
	m.StepsLeft = b - 1
	Fn3420(m, y, y)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = 0
	A = l
	B = 1
	C = l
	D = l
k:
	m.StepsLeft = b - 1
	Fn3421(m, B, D, 0, A, C)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
g:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if uint32(aB) <= 6 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3432(m, 2, 8463753, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
j:
	n = l0 + 48
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aw != 6 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	goto g
a:
	m.StepsLeft = b
	return
m:
	z = 1
	m.StepsLeft = b - 1
	ay = Fn3453(m, n, f+12, z)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto g
	}
	A = 4
	B = 9
	C = n
	D = z
	goto k
l:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	E = Fn5198(m, aE, aD)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto n
	}
	e = 0
o:
	if e != 0 {
		goto p
	}
	L = 2
q:
	N = l0 + 64
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aN != 6 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	p = aO
	c = 0
s:
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if aQ == 0 {
		g = d
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch aR + -9 {
	case 0:
		goto t
	default:
		g = d
	case 6:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	}
c:
	m.StepsLeft = b - 1
	a2 = Fn179(m, g, p, 1, 16, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != -1 {
		goto x
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a4 == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5416(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
x:
	if c == 0 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a8&64 != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	as = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
p:
	o = 6
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H&64 != 0 {
		K = o
		goto y
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch h {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if H&128 != 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
	K = 262
y:
	j = K
	k = e
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	L = j
	goto q
n:
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	if F != 0 {
		goto C
	}
	G = aG
D:
	e = G
	goto o
C:
	G = F
	goto D
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[54])))
	j = o
	k = aJ
	goto e
z:
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	j = o
	k = aH
	goto e
B:
	m.StepsLeft = b - 1
	i = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	I = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	J = i + 16
	if h == I {
		goto E
	}
	base.MemoryCopy(m, J, e+16, h)
E:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(J+h))) = uint8(aM)
	j = 262
	k = i
	goto e
r:
	m.StepsLeft = b - 1
	O = Fn5123(m, N)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	p = O
	c = O
	goto s
d:
	m.StepsLeft = b - 1
	aS = Fn2813(m, p+16)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = aU
	goto c
u:
	w = d + 16
	x = 8469482
	ah = 15
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ai != aj {
		goto H
	}
	ak = 1
	al = ah + -1
	if al != 0 {
		w = w + ak
		x = x + ak
		ah = al
		goto G
	}
	am = 0
I:
	if am != 0 {
		g = d
		goto c
	}
	goto d
w:
	u = d + 16
	v = 8390713
	ab = 18
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ac != ad {
		goto K
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		u = u + ae
		v = v + ae
		ab = af
		goto J
	}
	ag = 0
L:
	if ag != 0 {
		g = d
		goto c
	}
	goto d
v:
	s = d + 16
	t = 8469464
	V = 17
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if W != X {
		goto N
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		s = s + Y
		t = t + Y
		V = Z
		goto M
	}
	aa = 0
O:
	if aa == 0 {
		goto d
	}
	g = d
	goto c
t:
	q = d + 16
	r = 8485676
	P = 9
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q != R {
		goto Q
	}
	S = 1
	T = P + -1
	if T != 0 {
		q = q + S
		r = r + S
		P = T
		goto P
	}
	U = 0
R:
	if U == 0 {
		goto d
	}
	g = d
	goto c
Q:
	U = Q - R
	goto R
N:
	aa = W - X
	goto O
K:
	ag = ac - ad
	goto L
H:
	am = ai - aj
	goto I
F:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aV == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = aW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5416(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
i:
	if c == 0 {
		goto f
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ&64 != 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2798(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, O, c, P, Q, R, S, o, T, g, h, U, V, u, W, X int32
	var Y, Z, aa, ab, ac, i, v, ad, ae, af, ag, ah, w, ai, x, aj int32
	var ak, al, y, z, am, an, d, ao, j, ap, k, aq, A, l, ar, p int32
	var e, B, C, D, E, q, F, G, H, r, I, J, as, f, K, at int32
	var L, au, av, N, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, n, aP, s int32
	var aQ, aR, aS int64
	_ = ab
	t = 0
	O = m.G0
	c = O - 320
	m.G0 = c
	P = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if P != 0 {
		s = t
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if Q&1 != 0 {
		s = t
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if R == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[58]))
	if S == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	o = Fn2784(m, 0, c+296)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + 14
	m.StepsLeft = b - 1
	h = Fn5415(m, g+15)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(h))) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(h)+6)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	u = g + 1
	if u == V {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, _consts[59]))
	base.MemoryCopy(m, h+14, W, u)
j:
	m.StepsLeft = b - 1
	Fn2796(m, 1, c+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	Z = 0
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(Z)
f:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aa == 0 {
		goto l
	}
	ab = 376
	ac = *(*int32)(unsafe.Add(a, _consts[62]))
	i = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = i
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = ac
	aS = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = i
	v = 11249112
	m.StepsLeft = b - 1
	ad = Fn3457(m, c+280, i, c+16, v, i, c+316)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 296
	m.StepsLeft = b - 1
	af = Fn4816(m, c+16, v)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+296)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if x == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	Fn5095(m, c+280)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
l:
	al = 1
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(al)
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	if y == 0 {
		goto i
	}
	z = -1
	m.StepsLeft = b - 1
	am = m.T0[y].(func(*base.Module, int32) int32)(m, 11248812)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	switch am + -1 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
		n = z
	}
d:
	m.StepsLeft = b - 1
	Fn2790(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	s = n
e:
	m.G0 = c + 320
	m.StepsLeft = b
	return s
g:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return 0
h:
	w = 0
	m.StepsLeft = b - 1
	Fn6840(m, w, 2, 8467480, w)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto m
p:
	aO = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(aO)
	n = z
	goto d
i:
	d = *(*int32)(unsafe.Add(a, _consts[64]))
	if d == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = d
	if d&3 == 0 {
		e = d
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ao != 0 {
		goto r
	}
	K = d - d
s:
	N = K
t:
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = N
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[65]))
	ay = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32))(m, c+296, ax)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[66]))
	aB = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	Fn138(m, 11248812, aA, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if aD == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn2785(m, c+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[65]))
	aG = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32, int32))(m, c+16, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn5416(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
u:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[65]))
	aM = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32, int32))(m, aK, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	n = aw
	goto d
o:
	n = 0
	goto d
q:
	at = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	L = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = L
	m.StepsLeft = b - 1
	au = Fn534(m, L, 255, 8519950, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = au
	goto t
c:
	K = f - d
	goto s
b:
	B = e + -5
	C = e + -4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	q = C + D
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = q
		goto v
	}
	H = E
	r = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if as != 0 {
		H = J
		r = r + I
		goto w
	}
	f = J
	goto c
r:
	j = d + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ap == 0 {
		f = j
		goto c
	}
	k = d + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aq == 0 {
		f = k
		goto c
	}
	A = 3
	l = d + A
	if l&A == 0 {
		e = l
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ar == 0 {
		f = l
		goto c
	}
	p = d + 4
	if p&3 != 0 {
		f = p
		goto c
	}
	e = p
	goto b
}
func Fn2843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bq, c, ar, as, C, W, at, au, br, X, bs, av, Y, bt, s int32
	var Z, aw, aa, ax, D, ay, ab, az, E, aA, aB, ac, aC, F, aD, f int32
	var d, g, t, bu, G, H, ad, ae, aE, aF, aG, aH, af, u, v, w int32
	var i, j, k, I, J, aI, aJ, aK, aL, aM, aN, K, L, bv, bw, bx int32
	var by, ag, bz, bA, bB, bC, bD, l, bE, N, bF, O, bG, P, bH, ah int32
	var n, aO, aP, aQ, aR, ai, aS, aT, aU, aj, aV, aW, bI, x, o, y int32
	var bJ, aX, aY, bK, bL, bM, bN, bO, ak, aZ, a0, bP, bQ, z, a1, a2 int32
	var bR, bS, bT, bU, al, bV, am, bW, bX, a3, p, bY, Q, bZ, R, b0 int32
	var S, b1, an, q, a4, a5, a6, a7, ao, a8, a9, ba, ap, bb, bc, b2 int32
	var A, r, B, b3, bd, be, b4, bf, b5, bg, e, b6, bh, b7, b8, bi int32
	var bj, b9, bk, bl, ca, T, cb, cc, bm, cd, ce, cf, cg, ch, ci, U int32
	var bn, cj, bo, aq, bp, ck, h int32
	_, _, _ = bw, bz, cf
	V = 0
	bq = m.G0
	c = bq - 4160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	ar = -1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch as + -114 {
	case 0:
		W = V
		at = 1
		goto m
	case 1, 2, 3, 4:
		Y = ar
		goto n
	case 5:
		goto s
	case 6:
		goto t
	default:
	}
	switch as + -97 {
	case 0:
		goto u
	default:
		Y = ar
	case 2:
		goto v
	}
n:
	if Y != -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn2919(m, 11157616, l3, 8460127, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	h = V
b:
	m.G0 = c + 4160
	m.StepsLeft = b
	return h
w:
	if l3&16384 == 0 {
		goto x
	}
	s = c + 64
	Z = 4095
	if (l0^s)&3 == 0 {
		goto y
	}
	u = s
	v = l0
	w = Z
j:
	if w == 0 {
		K = u
		L = v
		goto k
	}
	i = u
	j = v
	k = w
c:
	I = i
	J = j
	aI = k
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aJ)
	if aJ == 0 {
		K = I
		L = J
		goto k
	}
	aK = 1
	aL = I + aK
	aM = J + aK
	aN = aI + -1
	if aN != 0 {
		I = aL
		J = aM
		aI = aN
		goto z
	}
	K = aL
	L = aM
k:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bv)
	m.StepsLeft = b - 1
	bw = Fn7221(m, L)
	a = m.M
	b = m.StepsLeft
A:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l3&2048 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 64
	m.StepsLeft = b - 1
	bz = Fn5312(m, c+52, 0, 8426976, c+32)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	bC = Fn2918(m, bB, c+56)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	switch bC {
	case 0:
		goto C
	case 1:
		goto l
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 438
	bO = m.G0
	ak = bO - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	aZ = Fn7001(m, c+64, ak+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	a0 = -1
	if aZ != a0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 44
	z = a0
E:
	m.G0 = ak + 16
	if z == -1 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a2 = l3 & 128
	if a2 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	bR = Fn2827(m, z, l1, a1)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	al = bR
G:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if bV != 1 {
		a3 = al
		goto H
	}
	am = 0
	m.StepsLeft = b - 1
	Fn2447(m, am, am, am)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a3 = bX
H:
	if a3 == 0 {
		goto I
	}
	if l2 == 0 {
		goto J
	}
	p = c + 64
	if p&3 == 0 {
		q = p
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bY != 0 {
		goto K
	}
	r = p - p
L:
	m.StepsLeft = b - 1
	B = Fn5415(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	be = B + 16
	if r == bd {
		goto M
	}
	base.MemoryCopy(m, be, c+64, r)
M:
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(be+r))) = uint8(b4)
J:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bf == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn5416(m, bf)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a2 == 0 {
		U = bg
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b6&4 == 0 {
		goto O
	}
	bl = 0
P:
	if bl != 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ca&61440 == 32768 {
		goto q
	}
	if l2 == 0 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if cb&64 != 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	bm = cc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bm
	if bm != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5416(m, T)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	cf = Fn2924(m, ce, 3)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
R:
	h = 0
	goto b
m:
	if at != 0 {
		goto S
	}
	au = W | 268435456
T:
	m.StepsLeft = b - 1
	br = Fn7211(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto U
	}
	X = au
V:
	m.StepsLeft = b - 1
	bs = Fn7211(m, l1, 110)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto W
	}
	av = X
X:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = av
	Y = 0
	goto n
i:
	W = C
	at = 0
	goto m
v:
	C = 4096
	goto i
t:
	C = 20480
	goto i
u:
	C = 4097
	goto i
s:
	C = 36864
	goto i
S:
	au = 67108864
	goto T
U:
	X = W | 335544320
	goto V
W:
	av = X | 4
	goto X
a:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b - 1
	bx = Fn2809(m, l0, c+64)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto R
	}
	goto A
y:
	if l0&3 == 0 {
		goto Y
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aw)
	if aw != 0 {
		goto Z
	}
	i = s
	j = l0
	k = Z
	goto c
e:
	if t == 0 {
		K = f
		L = d
		goto k
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bu == 0 {
		u = f
		v = d
		w = g
		goto j
	}
	if uint32(g) < 4 {
		u = f
		v = d
		w = g
		goto j
	}
	G = f
	H = d
	ad = g
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = -2139062144
	if (16843008-ae|ae)&aE != aE {
		i = G
		j = H
		k = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	aF = 4
	aG = G + aF
	aH = H + aF
	af = ad + -4
	if 3 < uint32(af) {
		G = aG
		H = aH
		ad = af
		goto aa
	}
	u = aG
	v = aH
	w = af
	goto j
Y:
	f = s
	d = l0
	g = Z
	t = 1
	goto e
Z:
	aa = c + 65
	ax = 4094
	D = l0 + 1
	if D&3 == 0 {
		f = aa
		d = D
		g = ax
		t = 1
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ay)
	if ay == 0 {
		i = aa
		j = D
		k = ax
		goto c
	}
	ab = c + 66
	az = 4093
	E = l0 + 2
	if E&3 == 0 {
		f = ab
		d = E
		g = az
		t = 1
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aA)
	if aA == 0 {
		i = ab
		j = E
		k = az
		goto c
	}
	aB = 3
	ac = c + 67
	aC = 4092
	F = l0 + aB
	if F&aB == 0 {
		f = ac
		d = F
		g = aC
		t = 1
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aD)
	if aD == 0 {
		i = ac
		j = F
		k = aC
		goto c
	}
	f = c + 68
	d = l0 + 4
	g = 4091
	t = 1
	goto e
l:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn5416(m, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = bN
	goto b
C:
	if l2 == 0 {
		goto l
	}
	l = c + 64
	if l&3 == 0 {
		n = l
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bE != 0 {
		goto ab
	}
	o = l - l
ac:
	m.StepsLeft = b - 1
	y = Fn5415(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	aY = y + 16
	if o == aX {
		goto ad
	}
	base.MemoryCopy(m, aY, c+64, o)
ad:
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+o))) = uint8(bK)
	goto l
g:
	o = x - l
	goto ac
f:
	aO = n + -5
	aP = n + -4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 4
	aR = aO + aQ
	ai = aP + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = ai
		goto ae
	}
	aU = aR
	aj = ai
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 1
	aW = aU + aV
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bI != 0 {
		aU = aW
		aj = aj + aV
		goto af
	}
	x = aW
	goto g
ab:
	N = c + 65
	if N&3 == 0 {
		n = N
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bF == 0 {
		x = N
		goto g
	}
	O = c + 66
	if O&3 == 0 {
		n = O
		goto f
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bG == 0 {
		x = O
		goto g
	}
	P = c + 67
	if P&3 == 0 {
		n = P
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bH == 0 {
		x = P
		goto g
	}
	ah = c + 68
	if ah&3 != 0 {
		x = ah
		goto g
	}
	n = ah
	goto f
o:
	aq = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bp == aq {
		h = aq
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, bp)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	h = aq
	goto b
D:
	bP = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	bQ = Fn6984(m, aZ, bP, ag)
	a = m.M
	b = m.StepsLeft
	z = bQ
	goto E
F:
	m.StepsLeft = b - 1
	bT = Fn2829(m, z, l1, a1, base.B2i32(ag&1 == 0))
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	al = bT
	goto G
I:
	m.StepsLeft = b - 1
	Fn7026(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn6950(m, z)
	a = m.M
	b = m.StepsLeft
	if bo != 0 {
		goto ag
	}
ah:
	goto o
h:
	r = A - p
	goto L
d:
	a4 = q + -5
	a5 = q + -4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 4
	a7 = a4 + a6
	ao = a5 + a6
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a9 = -2139062144
	if (16843008-a8|a8)&a9 == a9 {
		a4 = a7
		a5 = ao
		goto ai
	}
	ba = a7
	ap = ao
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 1
	bc = ba + bb
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if b2 != 0 {
		ba = bc
		ap = ap + bb
		goto aj
	}
	A = bc
	goto h
K:
	Q = c + 65
	if Q&3 == 0 {
		q = Q
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bZ == 0 {
		A = Q
		goto h
	}
	R = c + 66
	if R&3 == 0 {
		q = R
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if b0 == 0 {
		A = R
		goto h
	}
	S = c + 67
	if S&3 == 0 {
		q = S
		goto d
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if b1 == 0 {
		A = S
		goto h
	}
	an = c + 68
	if an&3 != 0 {
		A = an
		goto h
	}
	q = an
	goto d
p:
	if l3&32768 == 0 {
		h = U
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = cj | 8
	h = U
	goto b
q:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ch | 16
	ci = *(*int32)(unsafe.Add(a, uint32(c)+56))
	U = ci
	goto p
O:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if bh == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	b7 = Fn7160(m, bh)
	a = m.M
	b = m.StepsLeft
	bi = b7
al:
	m.StepsLeft = b - 1
	bj = Fn6930(m, bi, e+32)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bj != 0 {
		goto am
	}
	bk = 4
an:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b9&-5 | bk
	bl = bj
	goto P
ak:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = b8
	goto al
am:
	bk = 0
	goto an
ag:
	*(*int32)(unsafe.Add(a, _consts[47])) = bo
	goto ah
}
func Fn2873(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, N, c, u, v, w, O, x, y, P, l, Q, R, S, T, U int32
	var z, A, B, C, D, n, V, E, W, X, o, p, q, r, Y, F int32
	var s, Z, g, h, aa, G, H, ab, ac, I, ad, j, ae, d, af, J int32
	var ag, ah, ai, aj, e, ak, al, am, i, an, ao, f, ap, K, L, aq int32
	var ar, k int32
	t = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = -3
	if uint32(v) < uint32(u+v) {
		goto i
	}
	w = 1
	m.StepsLeft = b - 1
	Fn3420(m, w, 2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = 0
	o = w
	p = t
	q = x
	r = x
d:
	m.StepsLeft = b - 1
	Fn3421(m, o, p, 0, r, q)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	if 0 < j {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
k:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ad
	goto e
l:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	j = I
	goto e
f:
	F = 0
	m.StepsLeft = b - 1
	s = Fn2939(m, D, F, F, c+8)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if s != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto f
i:
	y = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P != 9 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = *(*int32)(unsafe.Add(a, _consts[49]))
	if Q == R {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	if S == T {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
o:
	z = 1
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if A != 0 {
		goto p
	}
	B = 9
q:
	if A != 0 {
		goto r
	}
	C = 14
s:
	o = B
	p = z
	q = y
	r = C
	goto d
a:
	m.StepsLeft = b
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if u == 1 {
		goto f
	}
	n = l0 + 64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch V + -1 {
	case 0:
		goto n
	default:
	case 3:
		goto l
	}
	E = 2
	m.StepsLeft = b - 1
	W = Fn3446(m, n, c+12, E)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto k
	}
	o = 9
	p = E
	q = n
	r = 1
	goto d
p:
	B = z
	goto q
r:
	C = 0
	goto s
m:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	h = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	G = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	H = h + 16
	if g == G {
		goto t
	}
	base.MemoryCopy(m, H, s, g)
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(H+g))) = uint8(ab)
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	d = Fn5415(m, j&2147483640+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	J = d + 16
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ah = Fn2939(m, D, J, ag, c+8)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(int32(uint32(ak)>>1)) <= uint32(e) {
		goto v
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&64 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	i = Fn5417(m, d, e&2147483640+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ao & -513
	k = i
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	k = d
	goto c
h:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	L = e + 1
	if L == K {
		goto w
	}
	base.MemoryCopy(m, f+16, J, L)
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aq&64 != 0 {
		k = f
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + -1
	k = f
	goto c
}
func Fn3028(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, b, r, s, K, j, k, L, t, u, v, N, O, w, e, l int32
	var f, P, Q, x, y, g, R, S, T, n, z, U, V, W, d, X int32
	var o, h, Y, Z, aa, ab, ac, ad, ae, af, A, ag, B, ah, ai, aj int32
	var ak, al, am, an, ao, C, i, D, ap, aq, p, q, E, ar, as, at int32
	var F, G, H, I, au int32
	var av, aw int64
	_, _ = U, ah
	J = m.G0
	b = J - 112
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto f
	}
	s = 1
	m.StepsLeft = c - 1
	Fn3420(m, s, -1)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	F = s
	G = j
	H = j
	I = j
g:
	m.StepsLeft = c - 1
	Fn3421(m, F, I, 0, G, H)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
f:
	k = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto h
	}
	F = 9
	G = 18
	H = k
	I = 1
	goto g
a:
	m.StepsLeft = c
	return
h:
	t = r + -1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	u = 0
	if t != 0 {
		goto i
	}
	v = u
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if N&8 == 0 {
		w = u
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = O
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = c - 1
	P = Fn3029(m, e, k, f)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 776
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	y = 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = e + y
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 96
	if R&1 == x {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+216))
	m.StepsLeft = c - 1
	Fn3030(m, b+8, g, f, S, k)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + z
	m.StepsLeft = c - 1
	U = Fn4816(m, b+z, b+28)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = W + -1
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if C == 0 {
		goto b
	}
	if C != 10 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D != 1 {
		goto n
	}
	av = *(*int64)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	m.StepsLeft = c - 1
	Fn5410(m, i)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at
	aw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aw
	goto b
i:
	v = l0 + 64
	goto j
l:
	m.StepsLeft = c - 1
	d = Fn5401(m)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = 0
	base.MemoryFill(m, d+8, o, int32(40))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = 73014444033
	h = d + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Y == 1 {
		goto o
	}
	base.MemoryCopy(m, h, g, int32(152))
p:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = f
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Z != 1 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = aa
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ab == 1 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if ac != f {
		goto r
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	if ad&4 == 0 {
		goto d
	}
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ae | 67108864
	af = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = c - 1
	A = Fn5415(m, af)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if B == 0 {
		goto d
	}
	base.MemoryFill(m, A, int32(0), B)
d:
	m.StepsLeft = c - 1
	ah = Fn4816(m, b+48, b+28)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aj == 1 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+7)))
	if al&4 == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = c - 1
	Fn5416(m, am)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	m.StepsLeft = c - 1
	Fn5413(m, d)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto m
o:
	base.MemoryCopy(m, h, g, int32(88))
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(i))) = D + -1
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	if E&65280 == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	goto c
}
func Fn3035(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, aa, B, ab, i, ac, p, ad, C, j, f, ae, D, E, q int32
	var r, F, G, af, ag, H, k, I, l, J, ah, n, ai, K, aj, s int32
	var ak, al, d, t, g, am, an, u, ao, v, w, ap, L, x, y, z int32
	var N, O, P, Q, R, A, aq, S, ar, o, as, at, au, av, aw, T int32
	var ax, e, U, V, ay, az, aA, h, W, aB, X, aC, Y, aD, aE, aF int32
	var aG int32
	Z = m.G0
	c = Z - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa == 1 {
		goto j
	}
	B = 1
	m.StepsLeft = b - 1
	Fn3420(m, B, B)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = b - 1
	Fn3421(m, 1, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return
j:
	p = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad != 8 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	j = *(*int32)(unsafe.Add(a, uint32(C)+16))
	f = *(*int32)(unsafe.Add(a, _consts[70]))
	if j == f {
		n = C
		goto k
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ae&1 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+268))
	if D != 0 {
		goto m
	}
	J = 0
n:
	if J == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	n = ah
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if K&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	goto a
b:
	m.StepsLeft = b
	return
g:
	s = 0
	m.StepsLeft = b - 1
	ak = Fn3537(m, p, s, s, s, c+124, c+12)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+124))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&262144 == 0 {
		e = d
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if g == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	an = *(*int32)(unsafe.Add(a, _consts[70]))
	if am != an {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, _consts[71]))
	v = *(*int32)(unsafe.Add(a, uint32(ao)+96))
	if u == v {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != ap {
		goto d
	}
	L = 16
	x = 0
	if w == x {
		A = x
		goto h
	}
	y = u + L
	z = v + L
	N = w
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if O != P {
		goto q
	}
	Q = 1
	R = N + -1
	if R != 0 {
		y = y + Q
		z = z + Q
		N = R
		goto p
	}
	A = x
h:
	if A != 0 {
		goto d
	}
o:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if d != 11253396 {
		goto r
	}
	S = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = S
	*(*int32)(unsafe.Add(a, _consts[73])) = S
	goto a
e:
	J = l
	goto n
l:
	H = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(k == f)
	if k == f {
		l = I
		goto e
	}
	if k != 0 {
		H = k
		goto s
	}
	l = I
	goto e
m:
	E = D + 1
	q = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = E + -1
	F = 0
	G = base.B2i32(r != F)
	if r == F {
		l = G
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+284))
	ag = *(*int32)(unsafe.Add(a, uint32(af+q)))
	if ag != f {
		E = r
		q = q + 4
		goto t
	}
	l = G
	goto e
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	m.StepsLeft = b - 1
	Fn5353(m, 8434371, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn5416(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
f:
	U = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if U != 0 {
		goto v
	}
	V = 0
w:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+132))
	m.StepsLeft = b - 1
	Fn3037(m, l1, e, ay, az, V)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if e != c+16 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if W&64 != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	X = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto a
	}
	if W&128 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o == 0 {
		goto c
	}
	if t&16 == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+216))
	if as != 0 {
		goto i
	}
	goto c
q:
	A = O - P
	goto h
r:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
i:
	base.MemoryFill(m, c+16, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1454
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t & 2064
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aw
	if d != 11253396 {
		goto z
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = T
	*(*int32)(unsafe.Add(a, _consts[73])) = T
	e = c + 16
	goto f
y:
	at = *(*int32)(unsafe.Add(a, uint32(o)+212))
	if at == 0 {
		goto c
	}
	goto i
z:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	e = c + 16
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = U
	V = c + 104
	goto w
x:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
u:
	m.StepsLeft = b - 1
	Fn5353(m, 8489487, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, b, p, e, f, q, r, F, G, h, s, t, H, I, u, J int32
	var v, K, L, N, O, i, j, w, k, d, P, Q, x, y, R, S int32
	var T, U, z, V, W, X, Y, Z, aa, ab, ac, ad, ae, l, af, ag int32
	var A, B, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var n, g, o, av, aw, ax int32
	var ay, az, aA, aB, C, aC, aD, D int64
	_, _ = ac, ar
	E = m.G0
	b = E - 144
	m.G0 = b
	p = 24
	e = l1 + p
	f = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if (q^r)&262143 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if F != G {
		goto e
	}
	d = 2
c:
	if l3&base.B2i32(d == 0) != 0 {
		goto f
	}
	if l4&base.B2i32(d == -1) != 0 {
		goto f
	}
	if d != 2 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if P&64 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if R != 0 {
		goto b
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(x)+28))
	C = *(*int64)(unsafe.Add(a, uint32(S)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	m.StepsLeft = c - 1
	z = Fn3056(m, T, b+80, U, b+72)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l3&base.B2i32(z == 0) != 0 {
		goto g
	}
	if l4&base.B2i32(z == -1) != 0 {
		goto g
	}
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return d
e:
	h = 0
	s = 33554431
	if base.B2i32(r&s != h) == base.B2i32(q&s == h) {
		d = h
		goto c
	}
	t = 2
	if l2 == t {
		v = t
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ay = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	m.StepsLeft = c - 1
	u = Fn3056(m, I, b+112, H, b+104)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l2 == 1 {
		i = u
		j = 2
		goto j
	}
	v = u
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	m.StepsLeft = c - 1
	N = Fn3056(m, L, b+96, K, b+88)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = v
	j = N
j:
	w = 2
	if i != w {
		goto k
	}
	if j == 2 {
		d = w
		goto c
	}
k:
	k = 0
	d = k - base.B2i32(i != k)&base.B2i32(j != k)
	goto c
a:
	m.StepsLeft = c
	return 0
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	D = *(*int64)(unsafe.Add(a, uint32(ak)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	m.StepsLeft = c - 1
	am = Fn4900(m, b+64, al)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	ar = Fn4906(m, aq, b+140, b+136, 0)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if n&2 == 0 {
		goto l
	}
	g = 8406502
d:
	o = 16
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw + o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am + o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + o
	m.StepsLeft = c - 1
	Fn5345(m, 64, 8560381, b+32)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	m.StepsLeft = c - 1
	X = Fn4900(m, b+24, W)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	ac = Fn4906(m, ab, b+128, b+120, 0)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	l = 16
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(b+l))) = ag + l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + l
	if l2 == 1 {
		goto m
	}
	A = 8569654
n:
	if l2 != 0 {
		goto o
	}
	B = 8581403
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 16
	m.StepsLeft = c - 1
	Fn5345(m, 64, 8560335, b)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	A = 8569668
	goto n
o:
	B = A
	goto p
l:
	if n&1 != 0 {
		g = 8495726
		goto d
	}
	if n&268435456 != 0 {
		g = 8461071
		goto d
	}
	g = 8415985
	goto d
}
func Fn3142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, g, h, l, n, o, C, i, p, D, e, E, F, G, H int32
	var j, I, J, K, q, L, r, N, O, P, Q, s, d, t, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, u, v, ad, ae, af, w int32
	var ag, ah, ai, aj, ak, al, am, x, an, ao, ap, y, aq, ar, as, at int32
	var au, av, aw, z, ax, f int32
	var k, ay, A float64
	B = m.G0
	c = B - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+244))
	if h == 0 {
		goto k
	}
	if l1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	j = g
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
	if l2 != 3 {
		x = j
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn4818(m, J, l0, j, l3, 1, c+16, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if q == 0 {
		goto n
	}
	s = q
	d = l3
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch s&255 + -3 {
	case 0:
		goto b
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
	case 7:
		goto v
	default:
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = af + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	if w != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, l3)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = 11252440
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
f:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4818(m, an, l0, x, l3, 1, c+16, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if au != 0 {
		f = l3
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	if av != 0 {
		f = 0
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 16
	z = 0
	m.StepsLeft = b - 1
	Fn5351(m, z, 8393689, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = z
	goto d
b:
	m.StepsLeft = b - 1
	Fn5095(m, l3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = am
	goto f
q:
	k = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(k, k) != 0 {
		A = k
		goto y
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(d)))
	A = ay
y:
	if base.F64_ne(A, float64(0)) != 0 {
		goto b
	}
	goto c
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if 1 < uint32(v) {
		goto b
	}
	if v == 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if ad == 48 {
		goto c
	}
	goto b
t:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if aa == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	ab = Fn5141(m, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	goto b
u:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X == 0 {
		goto c
	}
	goto b
h:
	f = 0
	goto d
k:
	m.StepsLeft = b - 1
	Fn3143(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l&65280 == 0 {
		e = l1
		goto i
	}
	if l&255 != 10 {
		i = l1
		goto z
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = n + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if C == 0 {
		e = o
		goto i
	}
	i = o
z:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
	e = i
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = H
	goto m
a:
	m.StepsLeft = b
	return 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = L + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
A:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
p:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U == 0 {
		goto c
	}
	goto b
s:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if T != 0 {
		goto b
	}
	goto c
v:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	s = R
	d = t + 8
	goto o
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ah&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ar&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, q, j, r, s, t, F, k, u, G, h, H, I, J, K int32
	var v, L, N, O, d, P, Q, R, w, x, l, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, f, aj, ak int32
	var al, y, z, n, am, an, ao, ap, aq, ar, as, at, au, av, aw, g int32
	var ax, i, ay, A, az, aA, aB, aC, B int32
	var o, aD, C, p, aE, D float64
	E = m.G0
	c = E - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(q)+244))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r&65280 == 0 {
		h = l1
		goto h
	}
	if r&255 != 10 {
		k = l1
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = s + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if F == 0 {
		h = t
		goto h
	}
	k = t
j:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
	h = k
h:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4818(m, L, l0, N, c+16, v, c, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = c + 16
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch P + -3 {
	case 0:
		goto d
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
	e = 0
b:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l2 == 0 {
		i = e
		goto f
	}
	if e == 0 {
		i = e
		goto f
	}
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	if af != 0 {
		i = e
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4818(m, ag, l0, ah, c+16, 1, c, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = c + 16
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch aj + -3 {
	case 0:
		goto e
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	default:
	}
B:
	g = 0
c:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = g
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	if A != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	B = i
D:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
d:
	e = 1
	goto b
i:
	m.StepsLeft = b - 1
	Fn3143(m, q)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		B = 0
		goto D
	}
a:
	m.StepsLeft = b
	return 0
r:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	d = ac + 8
	goto k
q:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e = base.B2i32(ab != 0)
	goto b
p:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if X == 50 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn5141(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Y
	goto b
o:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	e = base.B2i32(U != 0)
	goto b
n:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 1 < uint32(x) {
		goto d
	}
	l = 0
	if x == l {
		e = l
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if S == 48 {
		e = l
		goto b
	}
	goto d
m:
	o = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(o, o) != 0 {
		C = o
		goto E
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(d)))
	C = aD
E:
	if base.F64_ne(C, float64(0)) != 0 {
		goto d
	}
	goto s
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	e = base.B2i32(Q != 0)
	goto b
e:
	g = 1
	goto c
A:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aw + 8
	goto t
z:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	g = base.B2i32(av != 0)
	goto c
y:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if ar == 50 {
		goto e
	}
	m.StepsLeft = b - 1
	as = Fn5141(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = as
	goto c
x:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+24))
	g = base.B2i32(ao != 0)
	goto c
w:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if 1 < uint32(z) {
		goto e
	}
	n = 0
	if z == n {
		g = n
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if am == 48 {
		g = n
		goto c
	}
	goto e
v:
	p = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_eq(p, p) != 0 {
		D = p
		goto F
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(f)))
	D = aE
F:
	if base.F64_ne(D, float64(0)) != 0 {
		goto e
	}
	goto B
u:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	g = base.B2i32(ak != 0)
	goto c
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aA&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3312(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, g, aa, ab, c, ac, y, ad, ae, af, e, ag, ah, ai, z, aj int32
	var A, ak, f, B, al, am, k, an, d, ao, p, C, l, q, n, D int32
	var r, E, F, ap, s, h, G, aq, ar, H, as, at, I, J, au, K int32
	var av, L, N, O, t, P, Q, i, o, u, v, w, R, S, aw, x int32
	var j, T, ax, ay, U, az, aA, V, W, X, Y, aB, aC, aD int32
	Z = m.G0
	g = Z - 16
	m.G0 = g
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ac&1 == 0 {
		goto c
	}
	y = 0
	m.StepsLeft = b - 1
	Fn5351(m, y, 8484675, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	ae = *(*int32)(unsafe.Add(a, _consts[74]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+27)))
	if af&2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391962, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z&64 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	A = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	if z&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	B = Fn5201(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(am)+20))
	m.StepsLeft = b - 1
	Fn5205(m, B)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = ao + p<<4
	if uint32(k) < uint32(f) {
		goto h
	}
	L = 0
	N = p
	O = C
	t = c + 48
i:
	P = f - L
	if uint32(f) < uint32(P) {
		goto j
	}
	Q = P
k:
	i = 0
	o = 0 - N
	u = Q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto m
	}
	v = O + i
	w = *(*int32)(unsafe.Add(a, uint32(t+i+8)))
	if w != 0 {
		goto n
	}
	V = 1
o:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = V
	W = -1
	i = i + 16
	o = o + W
	u = u + W
	goto l
f:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto a
h:
	l = 0
	q = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = C + l
	if q == 0 {
		goto q
	}
	D = c + l
	r = *(*int32)(unsafe.Add(a, uint32(D+56)))
	if r != 0 {
		goto r
	}
	I = 1
s:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = I
	l = l + 16
	q = q + -1
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(J)+56))
	K = 4
	av = *(*int32)(unsafe.Add(a, uint32(J)+44))
	L = k
	N = k + p
	O = n
	t = c + au<<(uint(K)%32) + av<<(uint(K)%32) + 48
	goto i
r:
	E = D + 48
	if r&255 != 10 {
		s = r
		h = E
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)+16))
	s = ap
	h = F + 8
t:
	if s&65280 == 0 {
		H = s
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = ar
u:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	*(*int32)(unsafe.Add(a, uint32(n+4))) = as
	I = H
	goto s
j:
	Q = 0
	goto k
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = X
	Y = X - o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Y
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aC - aB - o
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = f
	goto a
n:
	R = t + i
	if w&255 != 10 {
		x = w
		j = R
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aw = *(*int32)(unsafe.Add(a, uint32(S)+16))
	x = aw
	j = S + 8
v:
	if x&65280 == 0 {
		U = x
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = ay
w:
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	*(*int32)(unsafe.Add(a, uint32(v+4))) = az
	V = U
	goto o
}
func Fn3367(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, c, Z, aa, ab, ac, ad, ae, af, C, ag, ah, h, ai, aj int32
	var ak, l, u, e, al, D, am, an, E, F, ao, ap, n, v, aq, f int32
	var ar, as, w, x, i, at, au, av, d, aw, o, ax, p, ay, G, q int32
	var az, y, g, H, I, J, K, z, L, N, O, A, P, Q, aA, j int32
	var R, aB, r, aC, S, T, aD, aE, aF, aG, aH, aI, aJ, aK, U, aL int32
	var aM, s, B, aN, k, aO, t, aP, V, W, aQ, aR, aS, aT, aU, aV int32
	_, _ = aH, aU
	X = 0
	Y = m.G0
	c = Y - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(X)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 31
	m.StepsLeft = b - 1
	aa = Fn3462(m, Z, 8515538, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	ac = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	if ae != 1 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	C = Fn5424(m, af+2, 16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	h = Fn5415(m, ah<<2+8)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 8466028
	aj = *(*int32)(unsafe.Add(a, _consts[76]))
	ak = *(*int32)(unsafe.Add(a, _consts[77]))
	l = ak
	u = aj * 24
	e = 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto k
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if al == 0 {
		E = e
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(D)+84))
	an = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(h+am<<2))) = an
	E = e + 1
l:
	l = l + 24
	u = u + -24
	e = E
	goto j
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	U = *(*int32)(unsafe.Add(a, _consts[78]))
	aL = *(*int32)(unsafe.Add(a, uint32(U)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+16))
	s = aM
	B = aL * 24
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if aN == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aO == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	if V&65280 == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if W&128 == 0 {
		goto n
	}
	if W&15 != 8 {
		goto o
	}
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	aU = Fn5228(m, aS, aT, c+8)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
g:
	s = s + 24
	B = B + -24
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(h+e<<2))) = 8442011
	F = *(*int32)(unsafe.Add(a, _consts[78]))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(F)+16))
	n = ap
	v = ao * 24
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto q
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if aq == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ar == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = int32(uint32(as) >> 8)
	if w == 8388607 {
		x = e
		goto r
	}
	if uint32(e) < uint32(w) {
		goto f
	}
	x = w
r:
	i = C + x<<4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if at != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	au = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	d = *(*int32)(unsafe.Add(a, uint32(h+x<<2)))
	if d&3 == 0 {
		g = d
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aw != 0 {
		goto t
	}
	R = d - d
u:
	m.StepsLeft = b - 1
	Fn3484(m, l1, d, R, i)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
s:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if S&65280 == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if T&128 == 0 {
		goto v
	}
	if T&15 != 8 {
		goto w
	}
v:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
h:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	aH = Fn5228(m, aF, aG, c+8)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
f:
	n = n + 24
	v = v + -24
	goto p
q:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, C)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
c:
	R = j - d
	goto u
b:
	H = g + -5
	I = g + -4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	K = H + J
	z = I + J
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = z
		goto x
	}
	O = K
	A = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = O + P
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aA != 0 {
		O = Q
		A = A + P
		goto y
	}
	j = Q
	goto c
t:
	o = d + 1
	if o&3 == 0 {
		g = o
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ax == 0 {
		j = o
		goto c
	}
	p = d + 2
	if p&3 == 0 {
		g = p
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ay == 0 {
		j = p
		goto c
	}
	G = 3
	q = d + G
	if q&G == 0 {
		g = q
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az == 0 {
		j = q
		goto c
	}
	y = d + 4
	if y&3 != 0 {
		j = y
		goto c
	}
	g = y
	goto b
w:
	m.StepsLeft = b - 1
	Fn5099(m, c+8)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto h
o:
	m.StepsLeft = b - 1
	Fn5099(m, c+8)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, g, h, l, n, o, p, q, r, s, t, u, i, v, w int32
	var j, c int32
	var d, e float64
	k = m.G0
	f = k - 16
	m.G0 = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch g + -5 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if 2 < uint32(g) {
		goto g
	}
	i = 1
	if g != i {
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3442(m, 8403215, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v == 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	c = i
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
d:
	c = 1
	goto b
a:
	c = 0
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn5176(m, o, l1, f+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	switch p {
	case 0:
		goto a
	default:
	case 4:
		goto i
	}
	e = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(e, e) != 0 {
		goto a
	}
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(e, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	if base.F64_eq(e, base.F64_trunc(e)) != 0 {
		goto j
	}
	if l2 == -1 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5107(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
k:
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if t != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(e)
i:
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	if u == 0 {
		goto d
	}
	goto a
e:
	h = 0
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(d, d) != 0 {
		c = h
		goto b
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		c = h
		goto b
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		c = h
		goto b
	}
	if base.F64_eq(d, base.F64_trunc(d)) != 0 {
		goto l
	}
	if l2 == -1 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5105(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
m:
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	if n != 0 {
		c = h
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(d)
	goto d
c:
	m.StepsLeft = b
	return 0
g:
	if g != 3 {
		goto a
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	c = j
	goto b
}
func Fn3464(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, E, s, F, G, t, e, ad, d, ae, H, af, ag, ah, ai, aj int32
	var i, u, ak, c, g, I, j, al, k, J, v, K, L, w, f, am int32
	var x, n, an, N, ao, ap, O, aq, P, Q, ar, as, o, R, at, au int32
	var y, z, av, S, A, T, p, q, aw, U, ax, ay, V, B, W, C int32
	var D, az, aA, aB, X, aC, aD, Y, r, Z, aE, aa, l, aF, aG, aH int32
	var aI, aJ, aK, aL, ab, aM, aN, ac, aO, aP, aQ int32
	_ = at
	h = *(*int32)(unsafe.Add(a, _consts[79]))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(E-s) < 48 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 48
	d = s
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	H = 0
	m.StepsLeft = b - 1
	Fn5199(m, d, ae, H, H)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b - 1
	Fn5212(m, d, ag, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	i = aj
	u = ai * 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto l
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if ak == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(i+20)))
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	j = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if j != l0 {
		goto n
	}
	if I&255 == 11 {
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if al&8 != 0 {
		goto d
	}
	n = g
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if an == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
p:
	r = n
b:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z + 1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = Z * 24
	l = aE + aa
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aF&64 != 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG & -17
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aH&64 != 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ == 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.StepsLeft = b - 1
		aL = Fn5286(m, c+16, aK)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ab
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = (ab | aN) << 2
	aO = *(*int32)(unsafe.Add(a, uint32(aM+ac)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aP+ac))) = aa
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aQ + 1
m:
	i = i + 24
	u = u + -24
	goto k
i:
	F = E - h
	G = 64
	if uint32(G) < uint32(F) {
		goto s
	}
	t = G
t:
	m.StepsLeft = b - 1
	e = Fn5415(m, t)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[79])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + t
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 64
	d = e + 16
	goto j
s:
	t = F
	goto t
a:
	m.StepsLeft = b
	return 0
l:
	aA = *(*int32)(unsafe.Add(a, _consts[80]))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	X = *(*int32)(unsafe.Add(a, uint32(aA+aB)))
	if X != 0 {
		Y = X
		goto u
	}
	m.StepsLeft = b - 1
	aC = Fn3465(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Y = aC
u:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = d
	m.StepsLeft = b
	return d
n:
	if I&255 != 11 {
		r = g
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if ap&1 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if O == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[80]))
	P = *(*int32)(unsafe.Add(a, uint32(aq+O)))
	if P == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q != 0 {
		o = Q
		goto f
	}
v:
	m.StepsLeft = b - 1
	ar = Fn3464(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = ar
f:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != 0 {
		y = R
		goto w
	}
	m.StepsLeft = b - 1
	at = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = au
w:
	z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z+(av|y)<<2)))
	if S == -1 {
		goto g
	}
	A = z + S
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if T == c {
		C = A
		goto h
	}
	p = A
	q = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aw != y {
		goto c
	}
	if q == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != ax {
		goto c
	}
	m.StepsLeft = b - 1
	ay = Fn7207(m, q+16, c+16, U)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		C = p
		goto h
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if V == -1 {
		goto g
	}
	B = z + V
	W = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if W != c {
		p = B
		q = W
		goto x
	}
	C = B
h:
	D = C
y:
	if D != 0 {
		goto z
	}
	r = 0
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[79]))
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(J-v) < 40 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 40
	x = v
B:
	base.MemoryCopy(m, x, g, int32(40))
	n = x
	goto o
A:
	K = J - k
	L = 56
	if uint32(L) < uint32(K) {
		goto C
	}
	w = L
D:
	m.StepsLeft = b - 1
	f = Fn5415(m, w)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[79])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + w
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 56
	x = f + 16
	goto B
C:
	w = K
	goto D
e:
	o = j + 128
	goto f
z:
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	r = az
	goto b
g:
	D = 0
	goto y
}
func Fn3474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, i, x, p, X, y, Y, Z, aa, z, A, ab, B, ac, C int32
	var ad, ae, D, E, F, q, af, f, g, G, ag, r, H, I, ah, J int32
	var ai, K, L, j, N, k, O, P, aj, ak, d, al, am, Q, an, ao int32
	var ap, s, aq, ar, R, t, h, u, as, S, l, v, at, au, n, w int32
	var av, aw, o, ax, T, U, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var V, e int32
	var aI, aJ int64
	W = m.G0
	c = W - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&268435539 == 0 {
		goto i
	}
	if i&1 == 0 {
		goto j
	}
	p = 8433487
f:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X + y
	m.StepsLeft = b - 1
	Fn5351(m, 0, p, c+y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
k:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	e = -1
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
i:
	if i&4096 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Z = Fn3467(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	if z != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	A = Fn3221(m, l1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if B == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if ac&2 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if C == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[80]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+C)))
	D = ae
n:
	E = A + 32
	F = B << 4
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if af == 1 {
		goto o
	}
	f = q
	g = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	ag = *(*int32)(unsafe.Add(a, uint32(f+G)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	H = 8
	I = *(*int32)(unsafe.Add(a, uint32(f+H)))
	*(*int32)(unsafe.Add(a, uint32(g+H))) = I
	*(*int32)(unsafe.Add(a, uint32(g+G))) = ag
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if I&65280 == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
q:
	J = 12
	ai = *(*int32)(unsafe.Add(a, uint32(f+J)))
	*(*int32)(unsafe.Add(a, uint32(g+J))) = ai
	K = 16
	L = f + K
	if L != q+F {
		f = L
		g = g + K
		goto p
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(al)+64))
	m.StepsLeft = b - 1
	Q = m.T0[am].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if Q != 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	if ao == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = -1
	goto b
j:
	if i&2 != 0 {
		p = 8429149
		goto f
	}
	if i&268435456 != 0 {
		goto t
	}
	x = 8429411
u:
	p = x
	goto f
t:
	x = 8431507
	goto u
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	aj = m.T0[z].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	goto c
g:
	D = l1 + 28
	goto n
o:
	j = q
	N = F
	k = E
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aJ
	O = 16
	P = N + -16
	if P != 0 {
		j = j + O
		N = P
		k = k + O
		goto v
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn4818(m, Q, d, l1, c+32, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aE != 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF | 256
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = -1
	goto b
s:
	s = 0
	if l4 == s {
		e = s
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if aq == 0 {
		e = s
		goto b
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	R = 32
	t = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l4+R)))
	if uint32(h) < uint32(t) {
		goto x
	}
	u = h
y:
	as = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	S = as & 4
	if S == 0 {
		goto z
	}
	l = h
	v = h<<4 | 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == l {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+v))))
	if au != 0 {
		o = l
		goto h
	}
	l = l + 1
	v = v + 16
	goto A
e:
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8428849, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB | 256
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = -1
	goto b
x:
	u = t
	goto y
d:
	goto e
h:
	if uint32(t) <= uint32(o) {
		goto d
	}
	if S == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, 0)) = o
C:
	goto e
z:
	n = h
	w = h*24 + 8
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == n {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+w))))
	if aw != 0 {
		o = n
		goto h
	}
	n = n + 1
	w = w + 24
	goto D
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	T = ax + o*24
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if U != 0 {
		*(*int32)(unsafe.Add(a, uint32(c+R))) = U
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, 0)) = ay
	goto C
w:
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn3507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aP, e, R, h, f, aQ, aR, t, aS, u, aT, S, v, aU, F int32
	var k, T, U, V, W, G, X, Y, Z, H, aa, ab, aV, p, q, d int32
	var aW, ac, ad, ae, w, af, aX, aY, aZ, a0, ag, a1, a2, I, J, a3 int32
	var ah, K, ai, x, y, a4, aj, a5, a6, ak, L, al, N, am, a7, an int32
	var z, a8, a9, ao, ba, bb, bc, ap, bd, be, g, bf, A, bg, B, bh int32
	var aq, C, bi, O, l, ar, as, at, au, P, av, aw, ax, Q, ay, az int32
	var bj, r, s, aA, bk, bl, bm, bn, i, aB, n, aC, aD, D, aE, bo int32
	var bp, bq, br, bs, c, bt, aF, bu, bv, bw, aG, bx, aH, by, o, aI int32
	var aJ, bz, bA, bB, bC, aK, bD, aL, bE, aM, bF, bG, aN, bH, aO, bI int32
	var j int32
	_, _, _ = a0, a1, bB
	E = l1
	aP = m.G0
	e = aP - 64
	m.G0 = e
	if l0 == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto k
	}
	h = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto k
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	if aQ != 2 {
		goto l
	}
	if f&3 == 0 {
		k = f
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aR != 0 {
		goto q
	}
	q = f - f
r:
	m.StepsLeft = b - 1
	d = Fn5415(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ad = d + 16
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	w = ac
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = ae + w
	if uint32(ae+q) <= uint32(af) {
		goto t
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(ad+w))) = uint8(aY)
	w = w + 1
	goto s
b:
	m.G0 = e + 64
	m.StepsLeft = b
	return j
j:
	j = 0
	goto b
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g&3 == 0 {
		l = g
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bf != 0 {
		goto u
	}
	s = g - g
v:
	aA = s&-8 + 24
	if E != 1 {
		goto w
	}
	m.StepsLeft = b - 1
	bk = Fn5420(m, aA)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	i = bk
	aB = 150
x:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	n = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	aC = i + 16
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = n
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = aD + D
	if uint32(aD+s) <= uint32(aE) {
		goto z
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(aC+D))) = uint8(bp)
	D = D + 1
	goto y
l:
	h = h + 16
	goto p
e:
	q = p - f
	goto r
c:
	T = k + -5
	U = k + -4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	G = U + V
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = G
		goto A
	}
	Z = W
	H = G
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aV != 0 {
		Z = ab
		H = H + aa
		goto B
	}
	p = ab
	goto e
q:
	t = f + 1
	if t&3 == 0 {
		k = t
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aS == 0 {
		p = t
		goto e
	}
	u = f + 2
	if u&3 == 0 {
		k = u
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aT == 0 {
		p = u
		goto e
	}
	S = 3
	v = f + S
	if v&S == 0 {
		k = v
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aU == 0 {
		p = v
		goto e
	}
	F = f + 4
	if F&3 != 0 {
		p = F
		goto e
	}
	k = F
	goto c
a:
	m.StepsLeft = b
	return 0
C:
	a0 = 11250896
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag != 0 {
		I = ag
		goto D
	}
	m.StepsLeft = b - 1
	a1 = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = a2
D:
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	a3 = *(*int32)(unsafe.Add(a, _consts[81]))
	ah = *(*int32)(unsafe.Add(a, uint32(J+(a3|I)<<2)))
	if ah == -1 {
		goto m
	}
	K = J + ah
	ai = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ai == d {
		N = K
		goto n
	}
	x = K
	y = ai
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if a4 != I {
		goto h
	}
	if y == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj != a5 {
		goto h
	}
	m.StepsLeft = b - 1
	a6 = Fn7207(m, y+16, d+16, aj)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		N = x
		goto n
	}
h:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ak == -1 {
		goto m
	}
	L = J + ak
	al = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if al != d {
		x = L
		y = al
		goto E
	}
	N = L
n:
	am = N
F:
	if am != 0 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	an = 11249468
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	if z != 0 {
		goto I
	}
	ao = 0
J:
	if ao == 0 {
		goto K
	}
G:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bc
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bb
	ap = 32
	m.StepsLeft = b - 1
	Fn5342(m, ap, 8508948, e+ap)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto j
t:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+q))) = uint8(aZ)
	goto C
K:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto l
m:
	am = 0
	goto F
L:
	ao = z + 8
	goto J
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m.StepsLeft = b - 1
	a9 = Fn7213(m, a8, a7)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		an = z
		goto H
	}
	goto L
f:
	s = r - g
	goto v
d:
	ar = l + -5
	as = l + -4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 4
	au = ar + at
	P = as + at
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = -2139062144
	if (16843008-av|av)&aw == aw {
		ar = au
		as = P
		goto M
	}
	ax = au
	Q = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 1
	az = ax + ay
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bj != 0 {
		ax = az
		Q = Q + ay
		goto N
	}
	r = az
	goto f
u:
	A = g + 1
	if A&3 == 0 {
		l = A
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bg == 0 {
		r = A
		goto f
	}
	B = g + 2
	if B&3 == 0 {
		l = B
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bh == 0 {
		r = B
		goto f
	}
	aq = 3
	C = g + aq
	if C&aq == 0 {
		l = C
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bi == 0 {
		r = C
		goto f
	}
	O = g + 4
	if O&3 != 0 {
		r = O
		goto f
	}
	l = O
	goto d
w:
	m.StepsLeft = b - 1
	bm = Fn5415(m, aA)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	i = bm
	aB = 22
	goto x
O:
	br = *(*int32)(unsafe.Add(a, _consts[75]))
	bs = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	c = m.T0[bs].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	m.StepsLeft = b - 1
	aF = Fn5225(m, 11250896, c, e+48)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if aF != 0 {
		goto P
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	m.StepsLeft = b - 1
	Fn5342(m, 32, 8509022, e)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aG&64 != 0 {
		j = n
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = n
		goto b
	}
	if aG&128 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	j = n
	goto b
z:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+s))) = uint8(bq)
	goto O
P:
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, _consts[83])) = o
	*(*uint8)(unsafe.Add(a, uint32(o)+76)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = br
	aI = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aI == 0 {
		goto o
	}
	aJ = 0
	m.StepsLeft = b - 1
	bz = Fn3508(m, aJ, aI, aJ, E)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != -1 {
		goto o
	}
	m.StepsLeft = b - 1
	bB = Fn5247(m, 11250896, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK&64 != 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto i
	}
	if aK&128 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
i:
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = aM
	bF = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bF
	m.StepsLeft = b - 1
	Fn5342(m, 32, 8509291, e+16)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	j = aM
	goto b
Q:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	j = n
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aN&64 != 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto g
	}
	if aN&128 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
g:
	j = o
	goto b
R:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto i
S:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3570(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, d, c, aI, q, aJ, r, aK, P, s, aL, z, h, Q, R, S int32
	var T, A, U, V, W, B, X, Y, aM, n, e, aN, aO, C, D, Z int32
	var aa, ab, ac, ad, ae, aP, i, aQ, f, af, E, F, ag, o, aR, ah int32
	var ai, aS, aT, aj, G, aU, ak, aV, t, al, aW, am, u, aX, H, I int32
	var an, v, j, aY, ao, ap, aZ, aq, g, a0, a1, w, a2, x, a3, ar int32
	var y, a4, J, k, as, at, au, av, K, aw, ax, ay, L, az, aA, a5 int32
	var p, aB, l, a6, a7, N, a8, aC, a9, aD, ba, bb, bc, bd, be, aE int32
	var bf, bg, bh, bi, bj, O, aF, bk, aG int32
	_, _ = bb, be
	aH = m.G0
	d = aH - 80
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto k
	}
	if c&3 == 0 {
		h = c
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI != 0 {
		goto o
	}
	e = c - c
p:
	switch e + -4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if 1 < uint32(e) {
		goto j
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = aP
l:
	al = base.I32_extend8_s(t)
	if 57 < al {
		goto b
	}
	if 47 < al {
		goto s
	}
	if t&255 != 45 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((aW+-58)&255) < 246 {
		goto b
	}
s:
	am = d + 4
	u = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	H = base.B2i32(aX == 45)
	I = int32(*(*int8)(unsafe.Add(a, uint32(c+H))))
	if uint32(e) < 2 {
		goto t
	}
	if I == 48 {
		g = u
		goto c
	}
t:
	an = e - H
	if 10 < an {
		g = u
		goto c
	}
	if I < 51 {
		goto u
	}
	if an == 10 {
		g = u
		goto c
	}
u:
	v = H + 1
	j = I + -48
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = j
	if e != v {
		goto w
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY != 45 {
		goto x
	}
	ao = 0
	if j+-1 < ao {
		g = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0 - j
y:
	g = 1
c:
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
d:
	aG = 0
z:
	m.G0 = d + 80
	m.StepsLeft = b
	return aG
k:
	aG = -1
	goto z
b:
	if c&3 == 0 {
		k = c
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a1 != 0 {
		goto A
	}
	aB = c - c
B:
	m.StepsLeft = b - 1
	l = Fn5301(m, 8569488, 6, c, aB, 8550229, 1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	N = Fn493(m, l, d+76, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aC&64 != 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto i
	}
	if aC&128 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
i:
	if N == 0 {
		goto k
	}
	bb = 288
	bc = *(*int32)(unsafe.Add(a, _consts[84]))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, _consts[84])) = bd
	be = 96
	aE = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aE | 320
	m.StepsLeft = b - 1
	Fn4872(m, d+8)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, l0, N+12, 1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = aE
	*(*int32)(unsafe.Add(a, _consts[84])) = bc
	m.StepsLeft = b - 1
	Fn4873(m, d+8)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn447(m, N)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+76))
	O = bj
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	Fn5416(m, O)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if aF != 0 {
		O = aF
		goto D
	}
	goto d
j:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 39 {
		goto E
	}
	if i != 34 {
		goto m
	}
E:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+e+-1))))
	if aQ != i {
		goto m
	}
	f = e + -2
	if f == 0 {
		goto F
	}
	af = c + 1
	E = f
	F = af
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto H
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ag == 92 {
		goto b
	}
	if ag != i {
		E = E + -1
		F = F + 1
		goto G
	}
	goto b
r:
	C = c
	D = 8481809
	Z = 5
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aa != ab {
		goto J
	}
	ac = 1
	ad = Z + -1
	if ad != 0 {
		C = C + ac
		D = D + ac
		Z = ad
		goto I
	}
	ae = 0
K:
	if ae != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto d
q:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN != 1819047278 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
g:
	e = n - c
	goto p
e:
	Q = h + -5
	R = h + -4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 4
	T = Q + S
	A = R + S
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = A
		goto M
	}
	W = T
	B = A
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 1
	Y = W + X
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aM != 0 {
		W = Y
		B = B + X
		goto N
	}
	n = Y
	goto g
o:
	q = c + 1
	if q&3 == 0 {
		h = q
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aJ == 0 {
		n = q
		goto g
	}
	r = c + 2
	if r&3 == 0 {
		h = r
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aK == 0 {
		n = r
		goto g
	}
	P = 3
	s = c + P
	if s&P == 0 {
		h = s
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aL == 0 {
		n = s
		goto g
	}
	z = c + 4
	if z&3 != 0 {
		n = z
		goto g
	}
	h = z
	goto e
L:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO != 1702195828 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto d
J:
	ae = aa - ab
	goto K
m:
	if e != 2 {
		t = i
		goto l
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aV != 23899 {
		t = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	aU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aU&64 != 0 {
		goto O
	}
	ak = 262
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	goto d
F:
	aT = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	if aj == aT {
		goto b
	}
	G = aj
	goto n
H:
	m.StepsLeft = b - 1
	o = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ai = o + 16
	if f == ah {
		goto Q
	}
	base.MemoryCopy(m, ai, af, f)
Q:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+f))) = uint8(aS)
	G = o
	goto n
a:
	m.StepsLeft = b
	return 0
O:
	ak = 6
	goto P
w:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	aq = (aZ + -48) & 255
	if 9 < uint32(aq) {
		g = u
		goto c
	}
	v = v + 1
	j = j*10 + aq
	goto v
x:
	ap = 0
	if j < ap {
		g = ap
		goto c
	}
	goto y
h:
	aB = p - c
	goto B
f:
	as = k + -5
	at = k + -4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 4
	av = as + au
	K = at + au
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = -2139062144
	if (16843008-aw|aw)&ax == ax {
		as = av
		at = K
		goto R
	}
	ay = av
	L = K
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	aA = ay + az
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a5 != 0 {
		ay = aA
		L = L + az
		goto S
	}
	p = aA
	goto h
A:
	w = c + 1
	if w&3 == 0 {
		k = w
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a2 == 0 {
		p = w
		goto h
	}
	x = c + 2
	if x&3 == 0 {
		k = x
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a3 == 0 {
		p = x
		goto h
	}
	ar = 3
	y = c + ar
	if y&ar == 0 {
		k = y
		goto f
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a4 == 0 {
		p = y
		goto h
	}
	J = c + 4
	if J&3 != 0 {
		p = J
		goto h
	}
	k = J
	goto f
C:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn3706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, k, S, l, T, U, c, d, h, V, q, W, r, X, Y, s int32
	var i, Z, t, aa, u, ab, ac, v, w, ad, x, ae, y, f, af, z int32
	var ag, A, ah, B, C, ai, D, aj, ak, E, F, g, al, G, H, n int32
	var am, I, an, J, ao, ap, K, aq, ar, as, L, j, at, au, av, aw int32
	var ax, o, ay, N, az, O, aA, aB, aC, p, aD, P, aE, Q, aF, aG int32
	var aH, e, aI int32
	_ = av
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T != 6 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if U != 6 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + V
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W&64 != 0 {
		goto j
	}
	r = 262
k:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		e = l1
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	s = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s == 0 {
		j = d
		goto c
	}
	e = l1
a:
	m.StepsLeft = b
	return e + 28
l:
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8454345, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	av = Fn5149(m, l0+au, l, k)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ay == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	O = az + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aD == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aH
	goto a
c:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	e = l1
	goto a
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + Z
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa&64 != 0 {
		goto n
	}
	u = 262
o:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 != 0 {
		e = l1
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	v = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		j = c
		goto c
	}
	e = l1
	goto a
j:
	r = 6
	goto k
m:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = w & ad & 512
	if w&64 != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae != 1 {
		goto g
	}
	if uint32(-25-i) < uint32(h) {
		goto l
	}
	y = i + h
	m.StepsLeft = b - 1
	f = Fn5417(m, d, y&-8+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = ag & -513
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = ah + 1
	if B == z {
		goto p
	}
	C = 16
	base.MemoryCopy(m, f+h+C, c+C, B)
p:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A | x
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + ai
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aj&64 != 0 {
		e = l1
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		j = c
		goto c
	}
	e = l1
	goto a
n:
	u = 6
	goto o
g:
	F = i + h
	m.StepsLeft = b - 1
	g = Fn5415(m, F&-8+24)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	G = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	H = g + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == G {
		goto q
	}
	base.MemoryCopy(m, H, d+16, n)
q:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = am + 1
	if I == 0 {
		goto r
	}
	base.MemoryCopy(m, H+n, c+16, I)
r:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x | 22
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + an
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 262
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ao&64 != 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	K = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
h:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ar&64 != 0 {
		e = l1
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	L = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l1
		goto a
	}
	j = c
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn3858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, N, l, o, x, y, z, c, q, h, O, A, B, P, C int32
	var Q, R, S, D, T, U, V, W, E, X, Y, Z, aa, ab, i, ac int32
	var ad, ae, af, ag, F, ah, ai, d, j, aj, G, ak, al, am, an, r int32
	var ao, e, ap, p, aq, ar, s, as, at, au, av, aw, H, ax, t, ay int32
	var f, u, az, I, aA, n, aB, v, aC, aD, w, J, aE, k, aF, K int32
	var aG, aH, aI, aJ, aK, aL int32
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + N
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if o != 7 {
		goto k
	}
	d = l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(aj) {
		goto l
	}
	r = j
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3840(m, r, ao, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aq == 0 {
		f = e
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ar != 10 {
		t = e
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if as == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	av = Fn3635(m, e, p, 1, int32(uint32(au)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = av
i:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aD
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if J&65280 == 0 {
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
	K = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aL + 56
d:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
	goto b
k:
	if o != 10 {
		c = l
		q = o
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto c
	}
	c = y
	q = z
o:
	switch q + -6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if 2 < uint32(q) {
		goto r
	}
	if o != 10 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if X == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn3623(m, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, U, V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = O + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if P == A {
		goto s
	}
	C = 0
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, h, B+C, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	D = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
s:
	C = 16
	goto t
a:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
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
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	F = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
l:
	m.StepsLeft = b - 1
	G = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if al&64 != 0 {
		r = G
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am + -1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	r = an
	goto g
e:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if I&65280 == 0 {
		n = f
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	n = f
	goto i
h:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	f = t
	goto e
m:
	H = s + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if ax == 0 {
		f = H
		goto e
	}
	t = H
	goto h
n:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aH&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3867(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, i, t, u, v, c, k, e, K, L, N, O, l, P, w int32
	var Q, x, R, S, T, y, U, V, W, n, X, z, Y, A, Z, aa int32
	var ab, ac, B, ad, ae, af, ag, o, ah, C, ai, D, aj, ak, al, am int32
	var f, an, ao, ap, aq, ar, E, as, at, d, g, au, F, av, aw, ax int32
	var ay, p, az, j, aA, aB, aC, q, aD, aE, r, G, aF, aG, s, aH int32
	var H, aI, I, aJ, aK, aL, aM, aN int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + J
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if i != 7 {
		goto k
	}
	d = h
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(au) {
		goto l
	}
	p = g
e:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	j = Fn5240(m, p, l0+az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if j != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aH == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aN + 56
k:
	if i != 10 {
		c = h
		k = i
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		d = u
		goto c
	}
	c = u
	k = v
n:
	switch k + -6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if 2 < uint32(k) {
		goto q
	}
	if i != 10 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if ad == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn3623(m, B)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ah == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ai + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if al&6 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+am)+8)) = 0
	goto b
o:
	m.StepsLeft = b - 1
	Fn3850(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if X == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Y + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto b
p:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, e, 0, l0+L, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if P == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Q + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
j:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	y = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto f
d:
	m.StepsLeft = b - 1
	f = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ao != 2 {
		d = c
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto f
l:
	m.StepsLeft = b - 1
	F = Fn5221(m, g)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aw&64 != 0 {
		p = F
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + -1
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	p = ay
	goto e
m:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aE
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if G&65280 == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aF + 1
	goto b
}
func Fn3869(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, i, l, s, t, u, d, n, f, J, v, o, w, K, L, N int32
	var O, x, P, Q, R, S, T, g, U, V, W, X, Y, y, Z, aa int32
	var ab, p, ac, ad, z, ae, c, j, af, ag, ah, ai, aj, A, B, ak int32
	var e, al, am, an, C, ao, D, ap, aq, E, ar, k, as, at, F, au int32
	var h, av, aw, ax, G, ay, az, q, aA, aB, r, H, aC, aD, aE, aF int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + I
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if l != 7 {
		goto i
	}
	c = i
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(af) < 2 {
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ai&64 != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + -1
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = l0 + A
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ak != 0 {
		k = B
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		C = A
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = an
j:
	m.StepsLeft = b - 1
	Fn3627(m, C, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = 11252440
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ap&64 != 0 {
		k = D
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		k = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 1
b:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aF + 56
i:
	if l != 10 {
		d = i
		n = l
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 7 {
		c = t
		goto c
	}
	d = t
	n = u
k:
	switch n + -6 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	if 2 < uint32(n) {
		goto n
	}
	if l != 10 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if P == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn3623(m, x)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn3837(m, f, 0, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	z = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	Fn3627(m, v, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 11252440
	goto g
l:
	m.StepsLeft = b - 1
	Fn3850(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	goto b
m:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if w == 0 {
		goto o
	}
	if w != 10 {
		p = o
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K + 8
	goto g
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	g = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if V != 2 {
		c = d
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		c = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, g)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if as != 10 {
		F = k
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	F = at + 8
p:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	h = Fn5240(m, au, F)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if h != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
q:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if ax == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ay + 1
r:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aB
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if H&65280 == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
	goto b
}
func Fn3923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, o, y, z, S, i, p, A, B, C, d, q, T, D, U, E int32
	var V, c, W, X, Y, Z, aa, F, ab, ac, ad, g, e, ae, G, af int32
	var ag, ah, ai, h, aj, j, ak, k, r, H, al, am, f, an, s, I int32
	var ao, ap, l, aq, ar, as, at, n, au, t, av, aw, u, J, ax, ay int32
	var az, v, aA, K, aB, L, aC, aD, aE, aF, w, aG, N, aH, O, aI int32
	var aJ, aK, aL, aM, x, aN, P, aO, Q, aP, aQ, aR int32
	_ = as
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + R
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y != 12 {
		i = o
		p = y
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	i = z
	p = S
k:
	switch p&255 + -7 {
	case 0:
		g = i
		goto g
	default:
		d = i
		q = p
	case 3:
		goto l
	}
m:
	if q&255 != 8 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if U == 1 {
		goto o
	}
	E = 0
p:
	m.StepsLeft = b - 1
	Fn3924(m, T, D+E, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aN == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
h:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aR + 56
e:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aE&6 == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aG == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn5094(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 1
	goto b
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3926(m, h, aj, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 == 0 {
		goto q
	}
	f = l0 + k
d:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if an != 10 {
		l = j
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	I = s + 8
	ao = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if ao == 0 {
		l = I
		goto i
	}
	m.StepsLeft = b - 1
	Fn3917(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = I
r:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + aw
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if J&65280 == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
j:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ay&6 == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aA == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(ae) {
		goto s
	}
	h = e
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		g = B
		goto g
	}
	d = B
	q = C
	goto m
n:
	if 2 < uint32(q&255) {
		goto t
	}
	m.StepsLeft = b - 1
	c = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if X != 2 {
		h = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	F = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
o:
	E = 16
	goto p
a:
	m.StepsLeft = b
	return 0
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3925(m, d, ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
s:
	m.StepsLeft = b - 1
	G = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		h = G
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + -1
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ai
	goto c
q:
	if r == 8 {
		goto u
	}
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
u:
	H = l0 + k
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if al != 0 {
		f = H
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 11252440
	goto d
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[86])))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = l
	goto r
}
func Fn3930(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, o, y, z, T, i, p, A, B, C, d, q, U, V, W, c int32
	var X, Y, Z, aa, ab, D, ac, E, F, ad, ae, G, af, g, e, ag int32
	var H, ah, ai, aj, ak, h, al, j, am, k, r, I, an, ao, f, ap int32
	var s, J, aq, ar, l, as, at, au, av, n, aw, t, ax, ay, u, K int32
	var az, aA, aB, v, aC, L, aD, N, aE, aF, aG, aH, w, aI, O, aJ int32
	var P, aK, aL, aM, aN, aO, x, aP, Q, aQ, R, aR, aS, aT int32
	_ = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + S
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y != 12 {
		i = o
		p = y
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	i = z
	p = T
k:
	switch p&255 + -7 {
	case 0:
		g = i
		goto g
	default:
		d = i
		q = p
	case 3:
		goto l
	}
m:
	if q&255 != 8 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3924(m, U, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aP == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aT + 56
e:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aG&6 == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aI == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn5094(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = 1
	goto b
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3928(m, h, l0+al, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 == 0 {
		goto o
	}
	f = l0 + k
d:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ap != 10 {
		l = j
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	J = s + 8
	aq = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aq == 0 {
		l = J
		goto i
	}
	m.StepsLeft = b - 1
	Fn3917(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = J
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aw == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ay
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if K&65280 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
j:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aA&6 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aC == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(ag) {
		goto q
	}
	h = e
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		g = B
		goto g
	}
	d = B
	q = C
	goto m
n:
	if 2 < uint32(q&255) {
		goto r
	}
	m.StepsLeft = b - 1
	c = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if Y != 2 {
		h = c
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + E
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ad != 0 {
		G = F
		goto s
	}
	m.StepsLeft = b - 1
	Fn3627(m, E, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = 11252440
s:
	m.StepsLeft = b - 1
	Fn3925(m, d, G, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
q:
	m.StepsLeft = b - 1
	H = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		h = H
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + -1
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ak
	goto c
o:
	if r == 8 {
		goto t
	}
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
t:
	I = l0 + k
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if an != 0 {
		f = I
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = 11252440
	goto d
i:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[86])))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = l
	goto p
}
func Fn3932(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, i, w, x, y, z, d, o, N, O, P, Q, R, c, S, T int32
	var U, V, W, A, X, Y, Z, g, e, aa, B, ab, ac, ad, ae, h int32
	var af, j, ag, k, p, C, ah, ai, f, aj, q, D, ak, al, l, am int32
	var an, ao, ap, n, aq, r, ar, as, s, E, at, au, av, t, aw, F int32
	var ax, G, ay, az, aA, aB, u, aC, H, aD, I, aE, aF, aG, aH, aI int32
	var v, aJ, J, aK, K, aL, aM, aN int32
	_ = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + L
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch w + -7 {
	case 0:
		g = i
		goto g
	default:
		d = i
		o = w
	case 3:
		goto k
	}
l:
	if o != 8 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3924(m, N, l0+O, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aJ == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
h:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aN + 56
e:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aA&6 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aC == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
f:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aG == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = 1
	goto b
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3928(m, h, l0+af, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 == 0 {
		goto n
	}
	f = l0 + k
d:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aj != 10 {
		l = j
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	D = q + 8
	ak = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ak == 0 {
		l = D
		goto i
	}
	m.StepsLeft = b - 1
	Fn3917(m, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = D
o:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + as
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if E&65280 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
j:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if au&6 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aw == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ax + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(aa) {
		goto p
	}
	h = e
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		g = y
		goto g
	}
	d = y
	o = z
	goto l
m:
	if 2 < uint32(o) {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
r:
	m.StepsLeft = b - 1
	c = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if T != 2 {
		h = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	A = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3925(m, d, l0+Y, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
p:
	m.StepsLeft = b - 1
	B = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		h = B
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + -1
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ae
	goto c
n:
	if p == 8 {
		goto s
	}
	if p != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
s:
	C = l0 + k
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ah != 0 {
		f = C
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = 11252440
	goto d
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[86])))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = l
	goto o
}
func Fn3934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, i, v, w, x, y, d, o, N, O, P, Q, R, c, S, T int32
	var U, V, W, z, X, A, B, Y, Z, C, aa, g, e, ab, D, ac int32
	var ad, ae, af, h, ag, j, ah, k, p, E, ai, aj, f, ak, q, F int32
	var al, am, l, an, ao, ap, aq, n, ar, r, as, at, s, G, au, av int32
	var aw, t, ax, H, ay, I, az, aA, aB, aC, u, aD, J, aE, K, aF int32
	var aG, aH, aI, aJ int32
	_ = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + L
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch v + -7 {
	case 0:
		g = i
		goto g
	default:
		d = i
		o = v
	case 3:
		goto j
	}
k:
	if o != 8 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3924(m, N, l0+O, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aJ + 56
e:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aB&6 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aD == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aI)+8)) = 1
	goto b
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3928(m, h, l0+ag, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 == 0 {
		goto m
	}
	f = l0 + k
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ak != 10 {
		l = j
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	F = q + 8
	al = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if al == 0 {
		l = F
		goto h
	}
	m.StepsLeft = b - 1
	Fn3917(m, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = F
n:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + at
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if G&65280 == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if av&6 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ax == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ay + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(ab) {
		goto o
	}
	h = e
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = w + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if y == 7 {
		g = x
		goto g
	}
	d = x
	o = y
	goto k
l:
	if 2 < uint32(o) {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	c = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if T != 2 {
		h = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	z = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + A
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if Y != 0 {
		C = B
		goto r
	}
	m.StepsLeft = b - 1
	Fn3627(m, A, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 11252440
r:
	m.StepsLeft = b - 1
	Fn3925(m, d, C, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
o:
	m.StepsLeft = b - 1
	D = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ad&64 != 0 {
		h = D
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + -1
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	h = af
	goto c
m:
	if p == 8 {
		goto s
	}
	if p != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
s:
	E = l0 + k
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ai != 0 {
		f = E
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 11252440
	goto d
h:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[86])))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = l
	goto n
}
func Fn3938(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, N, l, O, P, g, Q, i, n, x, R, S, c, j, T int32
	var y, U, z, o, V, W, p, X, Y, Z, aa, e, q, ab, ac, k int32
	var ad, A, r, B, ae, af, ag, ah, f, C, ai, aj, ak, al, am, h int32
	var an, s, ao, ap, t, D, aq, ar, as, at, E, au, av, aw, u, ax int32
	var F, ay, G, az, aA, aB, v, aC, H, aD, I, aE, aF, aG, w, aH int32
	var J, aI, K, aJ, aK, aL int32
	_ = al
	L = m.G0
	d = L - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if O != 12 {
		g = l
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	g = P
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if n&6 == 0 {
		goto m
	}
	c = l0 + i
d:
	j = l0 + Q
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch T + -8 {
	case 0:
		z = g
		goto f
	default:
	case 2:
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn3875(m, g, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if av&6 == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ax == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ay + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aC == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aH == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn5094(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
h:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aL + 56
m:
	if n == 8 {
		goto p
	}
	if n != 1 {
		c = 0
		goto d
	}
	c = i
	goto d
p:
	x = l0 + i
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if R != 0 {
		c = x
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, i, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		c = 11252440
		goto d
	}
a:
	m.StepsLeft = b
	return 0
i:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	m.StepsLeft = b - 1
	k = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, q, 2, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if k == 0 {
		goto q
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if A == 15 {
		goto r
	}
	if A != 10 {
		f = k
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	B = r + 8
	ae = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ae == 0 {
		f = B
		goto j
	}
	m.StepsLeft = b - 1
	Fn3917(m, r, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = B
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + ap
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if D&65280 == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
c:
	if e == 0 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if as&64 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	E = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if V != 6 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	e = 0
	q = W
	goto i
n:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if U != 8 {
		goto o
	}
	z = y + 8
	goto f
s:
	m.StepsLeft = b - 1
	p = Fn5118(m, j)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if p != 0 {
		e = p
		q = p
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y&6 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
q:
	m.StepsLeft = b - 1
	Fn3937(m, o, q, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3936(m, C, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = f
	goto k
r:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 1
	goto c
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[86])))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = f
	goto k
}
func Fn3939(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, d, L, l, N, O, g, w, x, P, Q, h, j, n, y, R int32
	var S, c, T, z, U, A, o, V, W, p, X, Y, Z, aa, e, q int32
	var ab, ac, k, ad, B, r, C, ae, af, ag, ah, f, D, ai, aj, ak int32
	var al, am, i, an, s, ao, ap, t, E, aq, ar, as, at, F, au, av int32
	var aw, u, ax, G, ay, H, az, aA, aB, v, aC, I, aD, J, aE, aF int32
	var aG int32
	_ = al
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if N != 12 {
		g = l
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	g = O
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if P != 0 {
		h = x
		goto l
	}
	m.StepsLeft = b - 1
	Fn3627(m, w, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = 11252440
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if n&6 == 0 {
		goto m
	}
	c = l0 + j
d:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch T + -8 {
	case 0:
		A = g
		goto f
	default:
	case 2:
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn3875(m, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if av&6 == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ax == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ay + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aC == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aG + 56
a:
	m.StepsLeft = b
	return 0
m:
	if n == 8 {
		goto p
	}
	if n != 1 {
		c = 0
		goto d
	}
	c = j
	goto d
p:
	y = l0 + j
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if R != 0 {
		c = y
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = 11252440
	goto d
h:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	m.StepsLeft = b - 1
	k = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, q, 2, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if k == 0 {
		goto q
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if B == 15 {
		goto r
	}
	if B != 10 {
		f = k
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	C = r + 8
	ae = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ae == 0 {
		f = C
		goto i
	}
	m.StepsLeft = b - 1
	Fn3917(m, r, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = C
j:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + ap
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if E&65280 == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
c:
	if e == 0 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if as&64 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	F = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if V != 6 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	q = W
	goto h
n:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if U != 8 {
		goto o
	}
	A = z + 8
	goto f
s:
	m.StepsLeft = b - 1
	p = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if p != 0 {
		e = p
		q = p
		goto h
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y&6 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
q:
	m.StepsLeft = b - 1
	Fn3937(m, o, q, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3936(m, D, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = f
	goto j
r:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 1
	goto c
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[86])))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	i = f
	goto j
}
func Fn3946(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, v, K, L, N, O, w, j, g, P, Q, R, S, T, U int32
	var V, W, X, x, Y, Z, d, h, aa, y, ab, l, ac, ad, ae, af int32
	var ag, n, ah, ai, aj, ak, al, o, am, z, an, A, ao, ap, k, p int32
	var B, aq, ar, e, as, q, C, at, au, f, av, aw, ax, ay, az, aA int32
	var i, aB, r, aC, aD, s, D, aE, aF, aG, t, aH, E, aI, F, aJ int32
	var aK, aL, aM, aN, aO, aP, u, aQ, G, aR, H, aS, aT, aU, I int32
	_, _ = U, az
	J = m.G0
	c = J - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if K != 1 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch L {
	case 0:
		goto n
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = b - 1
	x = Fn3625(m, c+20, v, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = Z
	h = x
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aa&28 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[87]))
	if y != 0 {
		l = y
		goto o
	}
	m.StepsLeft = b - 1
	ab = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	l = ab
o:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ac != l {
		goto p
	}
	n = 1
j:
	if n != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3589(m, d, 8392362)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ak&6 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if am == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	A = an + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = aU
r:
	m.G0 = c + 32
	m.StepsLeft = b
	return I
g:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM&6 == 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = 0
s:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aO&6 == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aQ == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = O + v
	j = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if j == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(w+8)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if P != 0 {
		d = g
		h = j
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if Q&33554431 == 0 {
		d = g
		h = j
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	U = Fn4906(m, T, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 16
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8453426, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(N&15+-1) {
		goto d
	}
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 == 0 {
		goto t
	}
	e = l0 + k
c:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if as != 10 {
		f = h
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	C = q + 8
	at = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if at == 0 {
		f = C
		goto k
	}
	m.StepsLeft = b - 1
	Fn3917(m, q, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = C
l:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + aD
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if D&65280 == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
m:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aF&6 == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aH == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = aL + 56
	goto r
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ad&8 == 0 {
		n = 0
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	m.StepsLeft = b - 1
	ag = Fn3122(m, af, l)
	a = m.M
	b = m.StepsLeft
	n = ag
	goto j
t:
	if p == 8 {
		goto u
	}
	if p != 1 {
		e = 0
		goto c
	}
	e = k
	goto c
u:
	B = l0 + k
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aq != 0 {
		e = B
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = 11252440
	goto c
k:
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if av&33554431 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3936(m, d, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = f
	goto l
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[86])))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, f, f, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = f
	goto l
}
func Fn3979(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, t, R, S, T, U, u, v, w, x, V, W, X, j int32
	var Y, y, Z, z, aa, ab, ac, ad, A, f, e, ae, B, af, k, ag int32
	var ah, ai, aj, ak, l, al, am, an, n, ao, C, ap, D, aq, ar, as int32
	var at, au, av, aw, E, ax, i, ay, az, o, aA, aB, p, h, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, g, aL, q, aM, aN, r, F, aO, d int32
	var aP, G, aQ, H, aR, I, aS, J, K, aT, aU, aV, s, aW, L, aX int32
	var N, aY, aZ, a0, O int32
	P = m.G0
	c = P - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = Q & -2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if R != 1 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch S {
	case 0:
		goto p
	case 1:
		goto k
	default:
	}
c:
	w = c + 12
	m.StepsLeft = b - 1
	x = Fn3625(m, w, t, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x != 0 {
		A = w
		f = x
		goto l
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if W&6 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Z + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac&6 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 0
e:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = au
q:
	m.G0 = c + 16
	m.StepsLeft = b
	return O
m:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	E = c + 4
	if av != 8 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	i = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ay != 0 {
		p = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	h = i
s:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aC != 4 {
		goto g
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aD&1 == 0 {
		goto g
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aE == 10 {
		goto g
	}
	m.StepsLeft = b - 1
	aF = Fn3948(m, f, h, c+8, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		g = f
		goto h
	}
	g = 11252440
h:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aN
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if F&65280 == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	G = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aU&6 == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	s = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aW == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = a0 + 56
	goto q
l:
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ae&28 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, _consts[87]))
	if B != 0 {
		k = B
		goto u
	}
	m.StepsLeft = b - 1
	af = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	k = af
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ag != k {
		goto v
	}
	l = 1
o:
	if l != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if am&6 == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ao == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ap + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto e
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = U + t
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if v == 0 {
		goto c
	}
	A = u + 8
	f = v
	goto l
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(T&15+-1) {
		goto c
	}
	goto k
a:
	m.StepsLeft = b
	return 0
v:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ah&8 == 0 {
		l = 0
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	m.StepsLeft = b - 1
	ak = Fn3122(m, aj, k)
	a = m.M
	b = m.StepsLeft
	l = ak
	goto o
f:
	h = p
	goto s
r:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	o = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aA != 12 {
		p = o
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	p = aB
	goto f
g:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aH&33554431 == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aI = Fn3981(m, e, f, h, c+8, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = aI
	goto h
w:
	m.StepsLeft = b - 1
	Fn3949(m, f, h, c+8)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = f
	goto h
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != 26 {
		J = H
		K = d
		goto x
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if aR&2 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = aS
	K = I
x:
	if J&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, K)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, j, O, e, d, q, P, r, Q, R, s, S, T, t, U int32
	var V, W, u, g, X, v, w, n, Y, x, Z, y, aa, ab, z, ac int32
	var f, ad, k, ae, af, ag, ah, c, A, ai, aj, ak, B, al, C, am int32
	var an, D, ao, E, h, ap, F, G, o, aq, H, ar, as, at, I, au int32
	var av, J, aw, ax, p, ay, K, az, L, aA, aB, aC, i int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if O != 6 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + P
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		s = 6
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
	s = 262
j:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		i = l1
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	t = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto d
	}
	i = l1
b:
	m.StepsLeft = b
	return i + 28
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ad != 6 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ae&64 != 0 {
		c = k
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	c = k
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A != 0 {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if al&64 != 0 {
		goto n
	}
	C = 262
o:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = C
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	D = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		goto f
	}
c:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ay == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	L = az + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = aC
	goto b
d:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = l1
	goto b
i:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = W + q
	m.StepsLeft = b - 1
	g = Fn5415(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	w = g + 16
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == v {
		goto p
	}
	base.MemoryCopy(m, w, e+16, n)
p:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = Y + 1
	if x == 0 {
		goto q
	}
	base.MemoryCopy(m, w+n, d+16, x)
q:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V&U&512 | 22
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + Z
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 262
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aa&64 != 0 {
		i = l1
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		i = l1
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	ag = Fn5123(m, j)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = ag
	goto e
f:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
l:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = ao + A
	m.StepsLeft = b - 1
	h = Fn5415(m, E&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	F = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	G = h + 16
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == F {
		goto r
	}
	base.MemoryCopy(m, G, f+16, o)
r:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = aq + 1
	if H == 0 {
		goto s
	}
	base.MemoryCopy(m, G+o, c+16, H)
s:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + at
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = as&ar&512 | 22
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	J = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto c
	}
	goto f
n:
	C = 6
	goto o
}
func Fn4156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, g, S, T, U, f, y, G, z, H, V, h, i, W, I, X int32
	var A, Y, Z, J, p, d, aa, K, ab, j, ac, ad, k, l, ae, af int32
	var ag, q, r, s, t, c, u, ah, e, ai, aj, ak, B, al, am, an int32
	var ao, ap, L, aq, n, ar, as, v, o, C, at, N, au, av, O, aw int32
	var ax, ay, w, az, aA, x, D, aB, P, aC, aD, E, aE, aF, F, Q int32
	var aG, aH int32
	_ = ao
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if S == 7 {
		goto h
	}
	m.StepsLeft = b - 1
	T = Fn4157(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = b
	return T
h:
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if uint32(G) < uint32(f) {
		goto i
	}
	z = G
j:
	H = *(*int32)(unsafe.Add(a, uint32(y)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if V&4 == 0 {
		goto k
	}
	h = f
	i = H + f<<4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != h {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = l1 + W
	X = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if X != 1 {
		F = I
		goto d
	}
	Q = I
n:
	m.StepsLeft = b - 1
	aG = Fn3659(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		m.StepsLeft = b
		return aG
	}
b:
	m.StepsLeft = b
	return 0
i:
	z = f
	goto j
d:
	m.StepsLeft = b
	return F
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ai != 8 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aj == 0 {
		w = e
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ak != 10 {
		n = e
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if al == 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	ao = Fn3636(m, e, c, 8, int32(uint32(an)>>31))
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
a:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aD + 28
c:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	c = s
	u = t
	goto e
k:
	p = f
	d = H + f*24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != p {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = l1 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ab == 1 {
		Q = K
		goto n
	}
	F = K
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		c = i
		u = A
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + Z
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	q = J
	r = 4
	s = i
	t = A
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if A != 0 {
		goto s
	}
	h = h + 1
	i = i + 16
	goto l
t:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		c = d
		u = j
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + ad
	l = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if l != 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	q = k
	r = 4
	s = d
	t = j
	goto c
r:
	j = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if j != 0 {
		goto t
	}
	p = p + 1
	d = d + 24
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if af&64 != 0 {
		q = k
		r = 6
		s = d
		t = j
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	q = k
	r = 262
	s = d
	t = j
	goto c
o:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if u&65280 == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aF + 1
v:
	F = l1 + 28
	goto d
f:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if az != 10 {
		x = c
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aA + 8
w:
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	if P&65280 == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
	goto a
g:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar != 10 {
		v = c
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	v = as + 8
x:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	at = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	if N&65280 == 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = au + 1
y:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	O = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5094(m, o)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
p:
	L = B + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if aq == 0 {
		w = L
		goto f
	}
	n = L
	goto g
z:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ax&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, o)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4220(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, q, G, H, ae, l, I, af, ag, ah, c, r, J, ai, K, d int32
	var aj, f, ak, s, g, al, e, L, N, am, t, an, ao, ap, aq, ar int32
	var u, as, v, at, O, au, av, aw, ax, h, P, ay, az, Q, R, aA int32
	var w, j, x, aB, S, T, y, U, n, o, aC, V, aD, aE, W, z int32
	var X, A, B, Y, aF, aG, C, aH, aI, aJ, i, aK, aL, p, aM, aN int32
	var aO, aP, aQ, Z, aR, aS, aa, aT, D, aU, ab, aV, k, aW, E, F int32
	var aX, ac, aY, aZ, a0 int32
	var a1 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ad
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if G != 12 {
		l = q
		I = G
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	l = H
	I = ae
l:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + ah
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch I&255 + -8 {
	case 0:
		K = l
		goto e
	default:
	case 2:
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn3875(m, l, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if aT == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	if ab != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aW != 12 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if ac&65280 == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
g:
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a0 + 28
e:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ag + af
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj != ak {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s < 16 {
		goto p
	}
	g = d + s
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if al == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L&7296 == 0 {
		goto a
	}
	if L&128 != 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, _consts[87]))
	if N != 0 {
		t = N
		goto r
	}
	m.StepsLeft = b - 1
	am = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	t = am
r:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if an != t {
		goto s
	}
	u = 1
h:
	if u != 0 {
		goto a
	}
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if as != 8 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if O&65280 == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	goto a
m:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ai != 8 {
		goto n
	}
	K = J + 8
	goto e
c:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+36))
	m.StepsLeft = b - 1
	C = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, Y, 2, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if C != 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	i = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, Y, 2, f, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if i != c {
		goto v
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aL != 10 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if aM != 1 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(i))) = a1
	m.StepsLeft = b - 1
	Fn5410(m, p)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
p:
	if 0 < s {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(P) < 2 {
		w = h
		goto w
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		Q = h
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + -1
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = az
x:
	m.StepsLeft = b - 1
	R = Fn5221(m, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	w = R
w:
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(x+(aB|S)<<2)))
	if T == -1 {
		goto i
	}
	y = x + T
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U == j {
		A = y
		goto j
	}
	n = y
	o = U
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aC != S {
		goto d
	}
	if o == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != aD {
		goto d
	}
	m.StepsLeft = b - 1
	aE = Fn7207(m, o+16, j+16, V)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		A = n
		goto j
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W == -1 {
		goto i
	}
	z = x + W
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X != j {
		n = z
		o = X
		goto y
	}
	A = z
j:
	B = A
z:
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto a
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ao&8 == 0 {
		u = 0
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	ar = Fn3122(m, aq, t)
	a = m.M
	b = m.StepsLeft
	u = ar
	goto h
t:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&128 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3586(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
A:
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return 0
i:
	B = 0
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto a
u:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aQ != 15 {
		Z = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
v:
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	if aP == 0 {
		Z = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
}
func Fn4300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, p, F, G, ae, q, H, af, ag, ah, c, I, J, ai, K, d int32
	var aj, f, ak, r, g, al, e, L, N, am, s, an, ao, ap, aq, ar int32
	var t, as, u, at, O, au, av, aw, ax, h, P, ay, az, Q, R, aA int32
	var v, j, w, aB, S, T, x, U, l, n, aC, V, aD, aE, W, y int32
	var X, z, A, Y, aF, aG, B, aH, aI, aJ, i, aK, aL, o, aM, aN int32
	var aO, aP, aQ, Z, aR, aa, aS, C, aT, ab, aU, k, aV, D, E, aW int32
	var ac, aX, aY, aZ int32
	var a0 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ad
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if F != 12 {
		q = p
		H = F
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	q = G
	H = ae
l:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + ah
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch H&255 + -8 {
	case 0:
		K = q
		goto e
	default:
	case 2:
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if aS == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(aa)))
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	if ab != 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aV != 12 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if ac&65280 == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
g:
	m.StepsLeft = b - 1
	Fn5094(m, C)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aZ + 28
e:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ag + af
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj != ak {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r < 16 {
		goto p
	}
	g = d + r
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if al == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L&7296 == 0 {
		goto a
	}
	if L&128 != 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, _consts[87]))
	if N != 0 {
		s = N
		goto r
	}
	m.StepsLeft = b - 1
	am = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	s = am
r:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if an != s {
		goto s
	}
	t = 1
h:
	if t != 0 {
		goto a
	}
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if as != 8 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if O&65280 == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	goto a
m:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ai != 8 {
		goto n
	}
	K = J + 8
	goto e
c:
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+36))
	m.StepsLeft = b - 1
	B = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, Y, 5, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if B != 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	i = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, Y, 5, f, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if i != c {
		goto v
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aL != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if aM != 1 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(i))) = a0
	m.StepsLeft = b - 1
	Fn5410(m, o)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
p:
	if 0 < r {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(P) < 2 {
		v = h
		goto w
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		Q = h
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + -1
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = az
x:
	m.StepsLeft = b - 1
	R = Fn5221(m, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	v = R
w:
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(w+(aB|S)<<2)))
	if T == -1 {
		goto i
	}
	x = w + T
	U = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if U == j {
		z = x
		goto j
	}
	l = x
	n = U
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aC != S {
		goto d
	}
	if n == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != aD {
		goto d
	}
	m.StepsLeft = b - 1
	aE = Fn7207(m, n+16, j+16, V)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		z = l
		goto j
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W == -1 {
		goto i
	}
	y = w + W
	X = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if X != j {
		l = y
		n = X
		goto y
	}
	z = y
j:
	A = z
z:
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ao&8 == 0 {
		t = 0
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	ar = Fn3122(m, aq, s)
	a = m.M
	b = m.StepsLeft
	t = ar
	goto h
t:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&128 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3586(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
A:
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return 0
i:
	A = 0
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto a
u:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aQ != 15 {
		Z = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
v:
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	if aP == 0 {
		Z = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
}
func Fn4344(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, t, c, o, F, u, G, l, i, v, H, I, J, f, p int32
	var K, L, N, w, O, n, P, Q, q, R, S, r, d, T, U, V int32
	var W, j, X, Y, Z, x, aa, ab, h, ac, ad, y, ae, af, s, ag int32
	var z, ah, A, ai, aj, g, k, ak, al, am, an, B, ao, ap, aq, ar int32
	var C, as, D, at, au, av, aw int32
	var ax, ay, az, aA int64
	E = m.G0
	e = E - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto i
	}
	c = e + 16
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if o&3 != 0 {
		goto k
	}
	if o != 4 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if F != 2 {
		goto g
	}
k:
	u = 0
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494224, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 == 0 {
		goto l
	}
	f = l0 + l
	p = i
h:
	if p&255 != 4 {
		g = f
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K != 10 {
		g = f
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ax
b:
	ap = *(*int32)(unsafe.Add(a, _consts[89]))
	if l0 != ap {
		goto m
	}
	m.StepsLeft = b - 1
	Fn389(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
m:
	if c != e+16 {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if ar&255 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	D = as + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn5094(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	av = Fn4061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.G0 = e + 32
	m.StepsLeft = b
	return av
i:
	c = t
	goto j
c:
	m.StepsLeft = b - 1
	k = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 111669149697
	aA = *(*int64)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if am != 1 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if an == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 1
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	w = e + 12
	if o != 8 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	n = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if P != 0 {
		r = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	d = n
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if T != 4 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if U != 1 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V == 10 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494224, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
		ay = *(*int64)(unsafe.Add(a, uint32(d)))
		Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = Y
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = ay
		*(*int32)(unsafe.Add(a, uint32(c))) = j
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	if i == 8 {
		goto p
	}
	if i != 1 {
		f = u
		p = i
		goto h
	}
	g = l
	goto c
p:
	v = l0 + l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if H != 0 {
		g = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn4129(m, l, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	f = 11252440
	p = J
	goto h
e:
	d = r
	goto o
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	q = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if R != 12 {
		r = q
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	r = S
	goto e
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Z != 10 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ab
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ag == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	h = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149698
	az = *(*int64)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	y = h
	goto r
}
func Fn4352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, d, Q, k, R, h, S, w, T, U, V, o, W, x, X, y int32
	var Y, Z, i, aa, z, ab, ac, A, c, ad, ae, B, af, l, ag, p int32
	var ah, ai, aj, e, ak, al, am, an, ao, ap, C, aq, q, ar, as, at int32
	var D, au, j, av, aw, E, ax, ay, r, az, aA, F, aB, f, s, aC int32
	var aD, G, aE, aF, aG, H, t, n, aH, I, aI, aJ, J, K, L, u int32
	var aK, v, aL, aM, g, N, aN, aO, O int32
	P = m.G0
	d = P - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch R + -8 {
	case 0:
		goto g
	default:
		w = k
	case 2:
		goto h
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4349(m, w, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if W == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	y = X + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = aO
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return O
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = ad + ae
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if af != l {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B+4)))
	f = ag
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aC&16 != 0 {
		goto l
	}
	H = s
	t = 2097928
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+44))
	I = n + aH + 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aI == 1 {
		L = I
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	J = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(J) < uint32(n) {
		goto o
	}
	K = n
p:
	L = aJ + I - K
n:
	u = L << 4
	aK = *(*int32)(unsafe.Add(a, _consts[90]))
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(u) <= uint32(aK-v) {
		goto q
	}
	m.StepsLeft = b - 1
	aL = Fn3574(m, u)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = aL
	N = t | 262144
r:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	O = l1 + 28
	goto j
g:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	c = A
	goto c
s:
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	z = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5410(m, h)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = i
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if S == 8 {
		goto s
	}
	w = h + 8
	goto i
a:
	m.StepsLeft = b
	return 0
t:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
	c = i
	goto c
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+60))
	m.StepsLeft = b - 1
	e = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, d+12, ah, p+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if e != 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	if al != 0 {
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn3612(m, am, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
v:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
u:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if ar&12 != 0 {
		j = q
		goto e
	}
	if q != c {
		j = q
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = as + at
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = au
e:
	if j == c {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ay != 2 {
		f = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if r&1 == 0 {
		F = r
		goto w
	}
	az = *(*int32)(unsafe.Add(a, _consts[80]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+r)))
	F = aA
w:
	if F != 0 {
		f = e
		goto d
	}
	m.StepsLeft = b - 1
	Fn3646(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = e
	goto d
l:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	G = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	if G != 0 {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn3232(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	if aG != 0 {
		goto b
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	H = l
	t = 0
	goto m
o:
	K = J
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[91])) = v + u
	g = v
	N = t
	goto r
}
func Fn4385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, af, k, ag, B, C, ah, s, ai, D, E, aj, ak, al, am, an int32
	var F, d, ao, j, t, ap, G, H, u, I, l, n, aq, J, ar, as int32
	var K, v, L, w, N, o, at, au, av, O, aw, P, ax, Q, R, p int32
	var ay, az, x, aA, aB, aC, f, S, aD, y, T, aE, aF, h, U, aG int32
	var V, W, aH, X, aI, c, aJ, aK, aL, Y, Z, z, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, e, i, aX, aY, aa, aZ, ab, ac, a0 int32
	var ad, a1, q, r, a2, a3 int32
	var A, a4, ae float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch ag + -7 {
	case 0:
		F = k
		goto i
	default:
		s = k
	case 3:
		goto o
	}
p:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ai == 1 {
		goto q
	}
	D = 0
r:
	E = g + D
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aj&1 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ak = Fn4378(m, s, E, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	i = ak
f:
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	if aX == 0 {
		goto t
	}
u:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aY
d:
	m.StepsLeft = b - 1
	a2 = Fn3659(m, l0, r)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	m.StepsLeft = b
	return a2
e:
	m.StepsLeft = b
	return q
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa == 18 {
		goto v
	}
	if aa == 34 {
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto x
	}
	ab = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = ab
	m.StepsLeft = b
	return l1 + 28
i:
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch ao + -4 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	m.StepsLeft = b - 1
	aA = Fn4377(m, d, g, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	if aC != 0 {
		goto u
	}
	f = aA
j:
	S = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aD&S != 0 {
		goto B
	}
	y = 0
	if f == y {
		h = y
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(T) < 2 {
		h = y
		goto g
	}
	if T != 10 {
		h = 1
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	h = base.B2i32(aF != 1)
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 18 {
		goto C
	}
	if U == 34 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto E
	}
	V = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l0+aG)+8)) = V
	m.StepsLeft = b
	return l1 + 28
o:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = B + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if ah == 7 {
		F = C
		goto i
	}
	s = C
	goto p
q:
	D = 16
	goto r
s:
	m.StepsLeft = b - 1
	am = Fn4379(m, s, E, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		i = am
		goto f
	}
b:
	m.StepsLeft = b
	return 0
z:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if at&4 == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(au) <= uint32(o) {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = av + o<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aw != 0 {
		x = O
		goto l
	}
k:
	x = 0
l:
	f = x
	goto j
A:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(t+(ap|G)<<2)))
	if H == -1 {
		goto m
	}
	u = t + H
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == j {
		w = u
		goto n
	}
	l = u
	n = I
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aq != G {
		goto h
	}
	if n == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J != ar {
		goto h
	}
	m.StepsLeft = b - 1
	as = Fn7207(m, n+16, j+16, J)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		w = l
		goto n
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if K == -1 {
		goto m
	}
	v = t + K
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L != j {
		l = v
		n = L
		goto H
	}
	w = v
n:
	N = w
I:
	f = N
	goto j
m:
	N = 0
	goto I
G:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = P + (ax|o)<<2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto k
	}
	p = P + R
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ay != o {
		goto K
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if az == 0 {
		x = p
		goto l
	}
K:
	Q = p + 12
	goto J
B:
	if f == 0 {
		i = S
		goto f
	}
	c = f
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aJ + -3 {
	case 0:
		goto c
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	default:
	}
T:
	e = 0
a:
	i = e ^ 1
	goto f
D:
	if h != 0 {
		goto U
	}
	m.StepsLeft = b
	return l1 + 56
C:
	if h == 0 {
		goto V
	}
	m.StepsLeft = b
	return l1 + 56
E:
	V = 3
	goto F
V:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aH != 1 {
		q = W
		goto e
	}
	r = W
	goto d
U:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aI == 1 {
		r = X
		goto d
	}
	q = X
	goto e
c:
	e = 1
	goto a
S:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aW + 8
	goto L
R:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	e = base.B2i32(aV != 0)
	goto a
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if aR == 50 {
		goto c
	}
	m.StepsLeft = b - 1
	aS = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	e = aS
	goto a
P:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	e = base.B2i32(aO != 0)
	goto a
O:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if 1 < uint32(Z) {
		goto c
	}
	z = 0
	if Z == z {
		e = z
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if aM == 48 {
		e = z
		goto a
	}
	goto c
N:
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(A, A) != 0 {
		ae = A
		goto W
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(c)))
	ae = a4
W:
	if base.F64_ne(ae, float64(0)) != 0 {
		goto c
	}
	goto T
M:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(aK != 0)
	goto a
w:
	if i != 0 {
		goto X
	}
	m.StepsLeft = b
	return l1 + 56
v:
	if i == 0 {
		goto Y
	}
	m.StepsLeft = b
	return l1 + 56
x:
	ab = 3
	goto y
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if a0 == 1 {
		r = ac
		goto d
	}
	q = ac
	goto e
X:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if a1 == 1 {
		r = ad
		goto d
	}
	q = ad
	goto e
}
func Fn4400(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, O, c, P, Q, R, u, d, v, w, S, k, x, y, l, T int32
	var U, n, f, V, o, W, z, X, A, Y, Z, aa, i, ab, B, ac int32
	var ad, ae, g, af, C, ag, ah, ai, D, p, aj, ak, E, al, am, q int32
	var j, an, F, ao, G, H, I, r, ap, s, aq, ar, as, at, au, av int32
	var aw, ax, ay, t, az, J, aA, K, aB, aC, e, L, aD, aE, N int32
	h = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Q = Fn3537(m, l0+P, h, h, h, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&4194304 == 0 {
		goto h
	}
	w = d + -48
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != 0 {
		goto i
	}
	x = 37748736
j:
	if k != 0 {
		goto k
	}
	y = u
l:
	n = y
	f = x | v&8388608
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if W == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	A = X + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	if aa == 0 {
		goto m
	}
	if f&4194304 == 0 {
		goto n
	}
	i = d + -48
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	B = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3232(m, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = aE
p:
	m.G0 = c + 32
	m.StepsLeft = b
	return N
e:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	N = l1 + 28
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[91])) = s + r
	e = s
	L = f
	goto e
g:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 16
	m.StepsLeft = b - 1
	Fn5353(m, 8435159, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5416(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if az == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l != 0 {
		goto r
	}
	n = u
	f = 33554432
	goto c
i:
	x = 37749512
	goto j
k:
	y = k
	goto l
r:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = U
	f = 35652360
	goto c
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D != 2 {
		q = D
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if p&1 == 0 {
		E = p
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, _consts[80]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+p)))
	E = ak
s:
	if E != 0 {
		q = 2
		goto f
	}
	m.StepsLeft = b - 1
	Fn3646(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = am
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	F = j + an + 3
	if q&255 == 1 {
		I = F
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+56))
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(G) < uint32(j) {
		goto u
	}
	H = j
v:
	I = ao + F - H
t:
	r = I << 4
	ap = *(*int32)(unsafe.Add(a, _consts[90]))
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(r) <= uint32(ap-s) {
		goto q
	}
	m.StepsLeft = b - 1
	aq = Fn3574(m, r)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = aq
	L = f | 262144
	goto e
n:
	if f&2097152 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	C = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3232(m, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	ad = *(*int32)(unsafe.Add(a, uint32(d+-44)))
	if ad&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, i)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
w:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ah&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
u:
	H = G
	goto v
}
func Fn4524(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, F, G, H, I, J, K, f, q, L, N, O, d, r, P, Q int32
	var i, R, s, S, t, T, U, e, V, W, u, X, j, Y, v, Z int32
	var w, aa, ab, g, k, ac, x, ad, ae, l, af, y, ag, z, ah, ai int32
	var aj, n, ak, al, h, o, am, A, an, ao, p, ap, B, aq, C, ar int32
	var as, at, D, au, av, aw, E int32
	var ax, ay int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if F&2 == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	G = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c
	return G
h:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + K
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+5)))
	if N&16 == 0 {
		goto i
	}
	if q&255 != 12 {
		d = f
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	d = O
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if P != 1 {
		goto k
	}
	if r&255 == 10 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if s&65280 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
d:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c - 1
	Fn5094(m, aa)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ak != 10 {
		h = n
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	h = al + 8
l:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	if A&65280 == 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ap == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = c - 1
	Fn5094(m, ar)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if at != 4 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D <= au {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
f:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 1
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
i:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if q&255 != 10 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	if x&65280 == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad + 1
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if af == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ag + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	Fn5094(m, ah)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	goto d
r:
	m.StepsLeft = c - 1
	e = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	ax = *(*int64)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	u = e
	goto g
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	u = U
	goto g
k:
	if r&255 != 10 {
		goto r
	}
	goto c
p:
	ay = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto o
}
func Fn4526(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, H, I, J, K, L, N, f, q, O, P, Q, d, r, R, S int32
	var i, T, s, U, t, V, W, e, X, Y, u, Z, j, aa, v, ab int32
	var w, ac, ad, g, k, ae, x, af, ag, l, ah, y, ai, z, aj, ak int32
	var A, B, C, al, am, D, n, an, h, o, ao, p, ap, aq, E, F int32
	var ar, as, at, G int32
	var au, av int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if H&2 == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	I = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = c
	return I
g:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + N
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+5)))
	if P&16 == 0 {
		goto h
	}
	if q&255 != 12 {
		d = f
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	d = Q
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if R != 1 {
		goto j
	}
	if r&255 == 10 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if s&65280 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aa == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c - 1
	Fn5094(m, ac)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + A
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if C != 0 {
		D = C
		n = B
		goto k
	}
	m.StepsLeft = c - 1
	Fn3627(m, A, l0)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	D = am
	n = 11252440
k:
	if D&255 != 10 {
		h = n
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	h = an + 8
l:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	if p&65280 == 0 {
		E = p
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	E = aq
m:
	if E&255 != 4 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F <= ar {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 1
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
h:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if q&255 != 10 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	if x&65280 == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ah == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	Fn5094(m, aj)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	goto d
r:
	m.StepsLeft = c - 1
	e = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	au = *(*int64)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	u = e
	goto f
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	u = W
	goto f
j:
	if r&255 != 10 {
		goto r
	}
	goto c
p:
	av = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto o
}
func Fn4647(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, e, ag, ah, j, E, ai, aj, ak, F, G, al, c, H, am, an int32
	var r, s, ao, I, t, J, k, l, ap, K, aq, ar, L, u, N, v int32
	var w, as, O, at, au, av, x, aw, ax, y, ay, az, aA, P, d, n int32
	var aB, Q, aC, aD, R, S, T, aE, z, aF, A, aG, aH, f, U, aI int32
	var o, V, aJ, aK, W, aL, X, Y, B, aM, aN, Z, g, aO, h, aP int32
	var aa, aQ, aR, ab, ac, ad, aS, C, aT, i, D, aU, p, q, aV, aW int32
	var ae int32
	_ = am
	af = m.G0
	e = af - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	j = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if j != 0 {
		goto h
	}
	E = 0
	m.StepsLeft = b - 1
	Fn5351(m, E, 8403653, E)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = aW
i:
	m.G0 = e + 32
	m.StepsLeft = b
	return ae
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = j + 84
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(al)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != 0 {
		r = H
		goto j
	}
	m.StepsLeft = b - 1
	am = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = an
j:
	s = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(s+(ao|r)<<2)))
	if I == -1 {
		goto d
	}
	t = s + I
	J = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if J == c {
		v = t
		goto e
	}
	k = t
	l = J
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ap != r {
		goto c
	}
	if l == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K != aq {
		goto c
	}
	m.StepsLeft = b - 1
	ar = Fn7207(m, l+16, c+16, K)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		v = k
		goto e
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L == -1 {
		goto d
	}
	u = s + L
	N = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if N != c {
		k = u
		l = N
		goto k
	}
	v = u
e:
	w = v
l:
	if w != 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + O
	*(*int32)(unsafe.Add(a, uint32(e))) = as + O
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8428355, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au&6 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
m:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if aw&4 == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c + y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ax + y
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8428316, e+y)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az&6 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	goto b
d:
	w = 0
	goto l
n:
	P = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if P == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(P+F<<2)))
	if d == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Q = n + aB + 3
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aC == 1 {
		T = Q
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+56))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(R) < uint32(n) {
		goto p
	}
	S = n
q:
	T = aD + Q - S
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = T << 4
	aF = *(*int32)(unsafe.Add(a, _consts[90]))
	A = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(z) <= uint32(aF-A) {
		goto r
	}
	m.StepsLeft = b - 1
	aG = Fn3574(m, z)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = aG
	U = 262920
s:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aI != 2 {
		q = f
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	V = o & 1
	if V == 0 {
		W = o
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+o)))
	W = aK
t:
	if W != 0 {
		Y = V
		B = o
		goto u
	}
	m.StepsLeft = b - 1
	Fn3646(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Y = X & 1
	B = X
u:
	if Y == 0 {
		Z = B
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, _consts[80]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+B)))
	Z = aN
v:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Z
	q = f
g:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	ae = l1 + 28
	goto i
f:
	m.StepsLeft = b - 1
	g = Fn3153(m, x, F, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aa = h + aP + 3
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aQ == 1 {
		ad = aa
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(ab) < uint32(h) {
		goto x
	}
	ac = h
y:
	ad = aR + aa - ac
w:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = ad << 4
	aT = *(*int32)(unsafe.Add(a, _consts[90]))
	i = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(C) <= uint32(aT-i) {
		goto z
	}
	m.StepsLeft = b - 1
	D = Fn3574(m, C)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 262920
	p = D
A:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	q = p
	goto g
p:
	S = R
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[91])) = A + z
	f = A
	U = 776
	goto s
x:
	ac = ab
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[91])) = i + C
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 776
	p = i
	goto A
}
func Fn5125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, d, p, q, B, e, g, r, h, i, j, k, s int32
	var C, D, E, F, t, G, H, I, J, u, K, L, N, O, P, Q int32
	var R, S, T, U, V, v, W, X, Y, w, l, n, o, x, Z, aa int32
	var ab, ac, f int32
	var ad, ae, af, ag, ah, ai, aj, ak float64
	var al, am int64
	y = m.G0
	c = y - 32
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z != 10 {
		d = l1
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = A + 8
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p != 10 {
		e = l2
		g = p
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	e = q + 8
	g = B
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	h = (r<<4 | g) & 255
	switch h + -68 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	switch h + -84 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if h == 119 {
		goto m
	}
	if r&255 != 8 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	t = *(*int32)(unsafe.Add(a, uint32(F)+92))
	if t == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	G = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, d, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto d
	}
a:
	f = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
k:
	ag = *(*float64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ag, base.F64_convert_i32_s(D))
	goto a
j:
	af = *(*float64)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(af, base.F64_convert_i32_s(C))
	goto a
l:
	ad = *(*float64)(unsafe.Add(a, uint32(e)))
	ae = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ae, ad)
	goto a
i:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	s = k + j
	if base.B2i32(j < i) != base.B2i32(s < k) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(k), base.F64_convert_i32_s(j))
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	f = i
	goto c
m:
	m.StepsLeft = b - 1
	Fn5126(m, l0, d, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N&254 != 4 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R&254 != 4 {
		goto p
	}
	am = *(*int64)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(c))) = am
q:
	if l0 != d {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
r:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	w = X<<4&240 | Y
	switch w + -68 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	switch w + -84 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	m.StepsLeft = b - 1
	Fn5126(m, l0, c+16, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
e:
	if g&255 != 8 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	u = *(*int32)(unsafe.Add(a, uint32(J)+92))
	if u == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	K = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, d, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto a
	}
	goto d
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn5128(m, 8558109, d, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	v = -1
	if l0 == d {
		f = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = v
	goto c
n:
	m.StepsLeft = b - 1
	P = Fn5127(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == -1 {
		goto f
	}
	goto o
p:
	m.StepsLeft = b - 1
	T = Fn5127(m, e, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != -1 {
		goto q
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	ak = *(*float64)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ak, base.F64_convert_i32_s(aa))
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	aj = *(*float64)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aj, base.F64_convert_i32_s(Z))
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	ah = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ai = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ah, ai)
	goto a
s:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = o + n
	if base.B2i32(n < l) != base.B2i32(x < o) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(o), base.F64_convert_i32_s(n))
		f = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	f = l
	goto c
}
func Fn5130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b, C, D, d, q, r, E, e, g, s, t, h, i, j, u int32
	var F, G, H, I, v, J, K, L, N, w, O, P, Q, R, S, T int32
	var U, V, W, X, Y, x, Z, aa, ab, y, k, l, n, z, ac, ad int32
	var A, o, p, f int32
	var ae, af, ag, ah, ai, aj, ak, al float64
	var am, an int64
	B = m.G0
	b = B - 32
	m.G0 = b
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C != 10 {
		d = l1
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = D + 8
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if q != 10 {
		e = l2
		g = q
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	e = r + 8
	g = E
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	t = (s<<4 | g) & 255
	switch t + -68 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	switch t + -84 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if s&255 != 8 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	v = *(*int32)(unsafe.Add(a, uint32(I)+92))
	if v == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	J = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, d, e)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
c:
	f = 0
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return f
m:
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(ah, base.F64_convert_i32_s(G))
	goto c
l:
	ag = *(*float64)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(F), ag)
	goto c
n:
	ae = *(*float64)(unsafe.Add(a, uint32(e)))
	af = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(af, ae)
	goto c
k:
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	u = j - i
	if base.B2i32(h < i) != base.B2i32(u < j) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(j), base.F64_convert_i32_s(i))
		f = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	f = h
	goto d
b:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Q&254 != 4 {
		goto o
	}
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if U&254 != 4 {
		goto q
	}
	an = *(*int64)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = an
r:
	if l0 != d {
		goto s
	}
	m.StepsLeft = c - 1
	Fn5095(m, l0)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	y = aa<<4&240 | ab
	switch y + -68 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	switch y + -84 {
	default:
	case 1:
		goto v
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(al, base.F64_convert_i32_s(ad))
f:
	A = 0
w:
	o = 5
	p = A
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	f = p
	goto d
e:
	if g&255 != 8 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	w = *(*int32)(unsafe.Add(a, uint32(N)+92))
	if w == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	O = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, d, e)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	goto b
a:
	m.StepsLeft = c
	return 0
h:
	m.StepsLeft = c - 1
	Fn5128(m, 8558088, d, e)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = -1
	if l0 != d {
		o = 0
		p = x
		goto g
	}
	f = x
	goto d
o:
	m.StepsLeft = c - 1
	S = Fn5127(m, d, b+16)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto h
	}
	goto p
q:
	m.StepsLeft = c - 1
	W = Fn5127(m, e, b)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != -1 {
		goto r
	}
	goto h
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(ac), ak)
	goto f
v:
	ai = *(*float64)(unsafe.Add(a, uint32(b)+16))
	aj = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(ai, aj)
	goto f
t:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = n - l
	if base.B2i32(k < l) != base.B2i32(z < n) {
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(n), base.F64_convert_i32_s(l))
		A = k
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	o = 4
	p = k
	goto g
}
func Fn5132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b, C, D, d, j, k, E, e, f, l, n, o, p, q, r int32
	var F, G, H, I, s, J, K, L, N, t, O, P, Q, R, S, T int32
	var U, V, W, X, Y, u, Z, aa, ab, v, w, x, y, ac, ad, g int32
	var h, i int32
	var z, ae, af, A int64
	var ag, ah, ai, aj, ak, al, am, an float64
	B = m.G0
	b = B - 32
	m.G0 = b
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C != 10 {
		d = l1
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = D + 8
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j != 10 {
		e = l2
		f = j
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	e = k + 8
	f = E
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	n = (l<<4 | f) & 255
	switch n + -68 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	switch n + -84 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if l&255 != 8 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	s = *(*int32)(unsafe.Add(a, uint32(I)+92))
	if s == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	J = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, d, e)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto c
	}
b:
	i = 0
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return i
m:
	aj = *(*float64)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aj, base.F64_convert_i32_s(G))
	goto b
l:
	ai = *(*float64)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(ai, base.F64_convert_i32_s(F))
	goto b
n:
	ag = *(*float64)(unsafe.Add(a, uint32(e)))
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(ah, ag)
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	z = base.I64_extend_i32_s(o) * base.I64_extend_i32_s(p)
	q = base.I32_wrap_i64(z)
	if base.I32_wrap_i64(int64(uint64(z)>>32)) == q>>31 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(o), base.F64_convert_i32_s(p))
	r = 5
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	r = 4
	goto p
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Q&254 != 4 {
		goto q
	}
	ae = *(*int64)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if U&254 != 4 {
		goto s
	}
	af = *(*int64)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = af
t:
	if l0 != d {
		goto u
	}
	m.StepsLeft = c - 1
	Fn5095(m, l0)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	v = aa<<4&240 | ab
	switch v + -68 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	switch v + -84 {
	default:
	case 1:
		goto x
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(an, base.F64_convert_i32_s(ad))
d:
	g = 0
	h = 5
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	i = g
	goto f
e:
	if f&255 != 8 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	t = *(*int32)(unsafe.Add(a, uint32(N)+92))
	if t == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	O = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, d, e)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto c
a:
	m.StepsLeft = c
	return 0
h:
	m.StepsLeft = c - 1
	Fn5128(m, 8558153, d, e)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = -1
	if l0 != d {
		g = u
		h = 0
		goto g
	}
	i = u
	goto f
q:
	m.StepsLeft = c - 1
	S = Fn5127(m, d, b+16)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto h
	}
	goto r
s:
	m.StepsLeft = c - 1
	W = Fn5127(m, e, b)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != -1 {
		goto t
	}
	goto h
w:
	am = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(am, base.F64_convert_i32_s(ac))
	goto d
x:
	ak = *(*float64)(unsafe.Add(a, uint32(b)+16))
	al = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(ak, al)
	goto d
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	A = base.I64_extend_i32_s(w) * base.I64_extend_i32_s(x)
	y = base.I32_wrap_i64(A)
	if base.I32_wrap_i64(int64(uint64(A)>>32)) != y>>31 {
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(w), base.F64_convert_i32_s(x))
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	g = 0
	h = 4
	goto g
}
func Fn5145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, o, G, H, I, J, c, K, L, d, p, N, q, k, r int32
	var i, O, P, Q, s, R, t, S, T, U, V, W, u, X, Y, Z int32
	var aa, ab, ac, v, ad, w, x, ae, af, y, ag, ah, ai, aj, ak, al int32
	var z, am, A, an, l, j, n, h, ao, f, B, ap, aq, ar, as, at int32
	var C, au, D, av, E, aw, ax, e int32
	F = m.G0
	g = F - 16
	m.G0 = g
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 4 {
		goto l
	}
	if o != 10 {
		c = l1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = G + 8
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if K != 10 {
		d = l2
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = L + 8
m:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p + -4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if p != 8 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	u = *(*int32)(unsafe.Add(a, uint32(W)+92))
	if u == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	X = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, l0, c, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = 0
		goto b
	}
c:
	m.StepsLeft = b - 1
	Z = Fn5103(m, c, g+15)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if ab != 1 {
		w = Z
		goto i
	}
	m.StepsLeft = b - 1
	Fn5128(m, 8564927, c, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = -1
	if l0 == c {
		e = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = v
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	h = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	f = 16
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if uint32(ap) <= uint32(f+-16) {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+f))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(B+f))))
	at = ar & as
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(at)
	f = f + 1
	goto p
e:
	e = 0
	goto b
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if H != 4 {
		c = l1
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = I & J
	goto e
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 4 {
		goto r
	}
	if x != 8 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	y = *(*int32)(unsafe.Add(a, uint32(af)+92))
	if y == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ag = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, l0, c, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		e = 0
		goto b
	}
j:
	m.StepsLeft = b - 1
	ai = Fn5103(m, d, g+14)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if ak != 1 {
		A = ai
		goto k
	}
	m.StepsLeft = b - 1
	Fn5128(m, 8564927, c, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = -1
	if l0 == c {
		e = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = z
	goto b
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ad
	goto i
o:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N != 6 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if !(uint32(i) <= uint32(k)) {
		l = d
		j = k
		n = c
		goto d
	}
	if k != 1 {
		l = c
		j = i
		n = d
		goto d
	}
	if i != 1 {
		l = c
		j = i
		n = d
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if l0 != c {
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if Q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	t = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5416(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(O&P&255<<2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	goto e
a:
	m.StepsLeft = b
	return 0
k:
	if c != l0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = A & w
	goto e
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	A = am
	goto k
q:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(C)
	if l0 != c {
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if au == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	E = av + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5416(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	e = C
	goto b
}
func Fn5146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, o, G, H, I, J, c, K, L, d, p, N, q, k, r int32
	var i, O, P, Q, s, R, t, S, T, U, V, W, u, X, Y, Z int32
	var aa, ab, ac, v, ad, w, x, ae, af, y, ag, ah, ai, aj, ak, al int32
	var z, am, A, an, l, j, n, h, ao, f, B, ap, aq, ar, as, at int32
	var C, au, D, av, E, aw, ax, e int32
	F = m.G0
	g = F - 16
	m.G0 = g
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 4 {
		goto l
	}
	if o != 10 {
		c = l1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = G + 8
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if K != 10 {
		d = l2
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = L + 8
m:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p + -4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if p != 8 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	u = *(*int32)(unsafe.Add(a, uint32(W)+92))
	if u == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	X = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, l0, c, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = 0
		goto b
	}
c:
	m.StepsLeft = b - 1
	Z = Fn5103(m, c, g+15)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if ab != 1 {
		w = Z
		goto i
	}
	m.StepsLeft = b - 1
	Fn5128(m, 8518901, c, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = -1
	if l0 == c {
		e = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = v
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	h = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	f = 16
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if uint32(ap) <= uint32(f+-16) {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+f))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(B+f))))
	at = ar ^ as
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(at)
	f = f + 1
	goto p
e:
	e = 0
	goto b
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if H != 4 {
		c = l1
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = I ^ J
	goto e
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 4 {
		goto r
	}
	if x != 8 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	y = *(*int32)(unsafe.Add(a, uint32(af)+92))
	if y == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ag = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, l0, c, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		e = 0
		goto b
	}
j:
	m.StepsLeft = b - 1
	ai = Fn5103(m, d, g+14)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if ak != 1 {
		A = ai
		goto k
	}
	m.StepsLeft = b - 1
	Fn5128(m, 8518901, c, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = -1
	if l0 == c {
		e = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = z
	goto b
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ad
	goto i
o:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N != 6 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if !(uint32(i) <= uint32(k)) {
		l = d
		j = k
		n = c
		goto d
	}
	if k != 1 {
		l = c
		j = i
		n = d
		goto d
	}
	if i != 1 {
		l = c
		j = i
		n = d
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if l0 != c {
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if Q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	t = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5416(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32((O^P)&255<<2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	goto e
a:
	m.StepsLeft = b
	return 0
k:
	if c != l0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = A ^ w
	goto e
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	A = am
	goto k
q:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(C)
	if l0 != c {
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if au == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	E = av + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5416(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	e = C
	goto b
}
func Fn5251(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, Q, s, R, i, t, S, T, U, u, o, v, V, W, w int32
	var X, x, d, Y, y, j, z, Z, aa, ab, A, p, B, ac, ad, C int32
	var h, D, ae, af, ag, e, E, ah, F, ai, G, H, q, f, I, aj int32
	var J, ak, K, k, al, am, g, L, an, N, ao, O, ap, aq, ar, r int32
	var l, as, at, au, P, av, aw int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto j
	}
	if n&4 == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if Q == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c == R {
		goto l
	}
	i = s
	t = c << 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i+8))))
	if S == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[T].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
n:
	u = t + -16
	if u != 0 {
		i = i + 16
		t = u
		goto m
	}
h:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+10)))
	if X != 0 {
		goto i
	}
f:
	at = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	P = at + au<<2
	av = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if av&128 == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn7239(m, P)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a
	return
i:
	aq = *(*int32)(unsafe.Add(b, _consts[93]))
	ar = *(*int32)(unsafe.Add(b, _consts[94]))
	r = aq * 12
	l = ar
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(b, uint32(l)))
	if as != l0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = -1
q:
	r = r + -12
	l = l + 12
	goto p
b:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+10)))
	if ap == 0 {
		goto f
	}
	goto i
r:
	k = d
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(k+20)))
	if g == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if L&64 != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(b, uint32(g)))
	N = an + -1
	*(*int32)(unsafe.Add(b, uint32(g))) = N
	if N != 0 {
		goto d
	}
	if L&128 == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn7239(m, g)
	b = m.M
	a = m.StepsLeft
d:
	O = k + 24
	if O != d+c*24 {
		k = O
		goto s
	}
	goto b
j:
	if n&8 == 0 {
		goto f
	}
	goto g
k:
	x = n & 16
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if Y == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if x == 0 {
		goto v
	}
	if c == y {
		goto w
	}
	j = d
	z = c * 24
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(j+8))))
	if Z == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
y:
	A = z + -24
	if A != 0 {
		j = j + 24
		z = A
		goto x
	}
	goto b
l:
	o = s
	v = c << 4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[V].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = v + -16
	if w != 0 {
		o = o + 16
		v = w
		goto z
	}
	goto h
a:
	m.StepsLeft = a
	return
u:
	if x != 0 {
		goto b
	}
	H = c * 24
	q = d + 20
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(q)))
	if f == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if I&64 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(b, uint32(f)))
	J = aj + -1
	*(*int32)(unsafe.Add(b, uint32(f))) = J
	if J != 0 {
		goto e
	}
	if I&128 == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	Fn7239(m, f)
	b = m.M
	a = m.StepsLeft
e:
	K = H + -24
	if K != 0 {
		H = K
		q = q + 24
		goto A
	}
	goto b
v:
	if c == y {
		goto r
	}
	h = d
	D = c * 24
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if ae == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[af].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(h+20)))
	if e == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if E&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(b, uint32(e)))
	F = ah + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = F
	if F != 0 {
		goto c
	}
	if E&128 == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
c:
	G = D + -24
	if G != 0 {
		h = h + 24
		D = G
		goto C
	}
	goto b
w:
	p = d
	B = c * 24
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = B + -24
	if C != 0 {
		p = p + 24
		B = C
		goto E
	}
	goto b
D:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
B:
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
t:
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
o:
	m.StepsLeft = a - 1
	Fn5416(m, P)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5253(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, s, t, ac, ad, ae, q, u, af, ag, ah, g, ai, aj, l, v int32
	var n, w, ak, c, al, x, am, y, an, z, ao, A, B, ap, C, o int32
	var D, aq, d, ar, E, as, F, at, G, au, H, I, av, J, aw, h int32
	var K, ax, ay, e, az, L, aA, N, aB, O, aC, P, Q, aD, i, aE int32
	var aF, R, aG, S, aH, j, T, aI, f, aJ, U, aK, V, aL, W, aM int32
	var X, Y, aN, k, aO, aP, Z, aQ, aa, aR, aS, aT, aU, aV, aW, r int32
	var p, aX, aY int32
	_ = ad
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < 1024 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s & 1023
	t = int32(uint32(s)>>10) & 1048575
	ac = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(ac) < 524288 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5076(m, l0, t)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 17
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ai == 80 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5251(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
k:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aU == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[93]))
	aW = *(*int32)(unsafe.Add(a, _consts[94]))
	r = aV * 12
	p = aW
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if aX != l0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
p:
	r = r + -12
	p = p + 12
	goto o
l:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[96]))
	q = 2
	u = ae + t<<(uint(q)%32)
	af = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(u))) = af<<(uint(q)%32) | 1
	ag = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = ag + -1
	ah = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[97])) = (u - ah) >> (uint(q) % 32)
	goto j
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5416(m, aR+aS<<2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto k
q:
	j = l
	T = g * 24
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if aI == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	U = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if k == 0 {
		goto i
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aO&64 != 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
i:
	aa = T + -24
	if aa != 0 {
		j = j + 24
		T = aa
		goto r
	}
	goto b
m:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aH&8 != 0 {
		goto k
	}
	goto b
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v&4 == 0 {
		goto t
	}
	n = l
	w = g << 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if ak == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	x = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	C = w + -16
	if C != 0 {
		n = n + 16
		w = C
		goto u
	}
	goto b
a:
	m.StepsLeft = b
	return
t:
	if v&16 == 0 {
		goto w
	}
	o = l
	D = g * 24
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if aq == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	E = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	J = D + -24
	if J != 0 {
		o = o + 24
		D = J
		goto x
	}
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 26 {
		A = c
		B = y
		goto z
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if an&2 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = z
	B = ao
z:
	if B&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, A)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
w:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == aw {
		goto q
	}
	h = l
	K = g * 24
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ax == 0 {
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if ay == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	L = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if i == 0 {
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aE&64 != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	R = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	S = K + -24
	if S != 0 {
		h = h + 24
		K = S
		goto A
	}
	goto b
y:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 26 {
		H = d
		I = F
		goto C
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if at&2 == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = G
	I = au
C:
	if I&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, H)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
B:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if N != 26 {
		P = e
		Q = N
		goto D
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if aB&2 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = O
	Q = aC
D:
	if Q&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5072(m, P)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
s:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if V != 26 {
		X = f
		Y = V
		goto E
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if aL&2 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = W
	Y = aM
E:
	if Y&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, X)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = b - 1
	Fn5411(m, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b
	return
	goto h
}
func Fn5459(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, W, X, Y, Z, i, h, j, d, e, s, t, k, u, v, w int32
	var c, g, l, x, aa, ab, y, z, ac, ad, A, B, ae, af, f, n int32
	var C, D, o, p, q, E, F, G, H, ag, ah, I, ai, aj, J, ak int32
	var K, al, L, N, O, am, an, r, ao, P, Q, ap, aq, R, ar, as int32
	var S, T, U int32
	if l0 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, 1088, V)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	i = X
g:
	if i == 0 {
		goto a
	}
	h = 0
	j = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 256 {
		goto i
	}
	d = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = j + d
	if d == 256 {
		goto k
	}
	if 25 < uint32(d+-97) {
		goto l
	}
	if uint32(d+-97) < 26 {
		goto m
	}
	s = d
n:
	k = s
o:
	if k < 256 {
		goto p
	}
	u = d
q:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(u)
	d = d + 1
	goto j
e:
	m.StepsLeft = a - 1
	Z = Fn7236(m, 1088)
	b = m.M
	a = m.StepsLeft
	i = Z
	goto g
f:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return i
i:
	if uint32(h+-65) < 26 {
		goto r
	}
	S = h
s:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(S)
	T = 1
	h = h + T
	j = j + T
	goto h
k:
	v = 0
	base.MemoryFill(m, e, v, int32(320))
	w = e + 171
	c = v
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 256 {
		goto u
	}
	g = int32(uint32(c) >> 3)
	if 10 <= uint32(c+-48) {
		goto v
	}
	l = 64
b:
	x = e + (l + g)
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ab = int32(int64(aa) | int64(int32(1)<<(uint(c&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(ab)
w:
	y = c + 0
	if base.B2i32(uint32(c+-48) < 10)|base.B2i32(uint32(y|32+-97) < 26) == 0 {
		goto x
	}
	z = e + g + 160
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	ad = int32(int64(ac) | int64(int32(1)<<(uint(c&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(ad)
x:
	A = c + -9
	if 23 < uint32(A) {
		goto c
	}
	if int32(1)<<(uint(A)%32)&8388639 == 0 {
		goto c
	}
	B = e + g
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	af = int32(int64(ae) | int64(int32(1)<<(uint(c&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(af)
d:
	if base.B2i32(uint32(c+-48) < 10)|base.B2i32(uint32(y|32+-97) < 6) == 0 {
		goto y
	}
	I = e + g + 32
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aj = int32(int64(ai) | int64(int32(1)<<(uint(c&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(aj)
y:
	if 93 < uint32(c+-33) {
		goto z
	}
	J = e + g + 192
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	K = int32(1) << (uint(c&7) % 32)
	al = int32(int64(ak) | int64(K))
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(al)
	L = K
	N = g
A:
	O = e + N + 224
	am = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	an = am | L
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(an)
B:
	U = 0
	r = c + U
	if 93 < uint32(c+-33) {
		P = U
		goto C
	}
	m.StepsLeft = a - 1
	ao = Fn7074(m, r)
	b = m.M
	a = m.StepsLeft
	P = base.B2i32(ao == 0)
C:
	if P == 0 {
		goto D
	}
	Q = e + g + 256
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	aq = int32(int64(ap) | int64(int32(1)<<(uint(c&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(aq)
D:
	if base.B2i32(uint32(r) < 32)|base.B2i32(r == 127) == 0 {
		goto E
	}
	R = e + g + 288
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	as = int32(int64(ar) | int64(int32(1)<<(uint(c&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(as)
E:
	c = c + 1
	goto t
l:
	if uint32(d+-65) < 26 {
		goto F
	}
	t = d
G:
	k = t
	goto o
m:
	s = d & 95
	goto n
F:
	t = d | 32
	goto G
p:
	u = k
	goto q
c:
	if c != 95 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	ah = ag | 128
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ah)
	goto d
u:
	f = 0
	n = 320
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 576 {
		goto a
	}
	C = 32
	D = base.B2i32(f == C) | base.B2i32(uint32(f+-9) < 5)
	if uint32(f|C+-97) < 26 {
		goto I
	}
	o = D
J:
	if uint32(f+-97) < 26 {
		goto K
	}
	p = o
L:
	if uint32(f+-48) < 10 {
		goto M
	}
	q = p
N:
	E = q + 16
	if base.B2i32(uint32(f+-48) < 10)|base.B2i32(uint32(f|32+-97) < 26) != 0 {
		goto O
	}
	F = q
P:
	if f == 95 {
		goto Q
	}
	G = F
R:
	*(*uint8)(unsafe.Add(b, uint32(e+f+320))) = uint8(G)
	H = 1
	f = f + H
	n = n + H
	goto H
v:
	if !(26 <= uint32(c+-65)) {
		l = 96
		goto b
	}
	if 25 < uint32(c+-97) {
		goto w
	}
	l = 128
	goto b
I:
	o = D | 2
	goto J
K:
	p = o | 4
	goto L
M:
	q = p | 8
	goto N
O:
	F = E
	goto P
Q:
	G = E
	goto R
z:
	if 94 < uint32(c+-32) {
		goto B
	}
	L = 1
	N = 4
	goto A
r:
	S = h | 32
	goto s
}
func Fn5479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var r, b, t, i, d, u, f, v, j, e, s, k, y, z, l, A int32
	var B, C, n, D, w, E, F, G, o, H, x, g, h, p, q int32
	r = l1
	b = l0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if r == 0 {
		m.StepsLeft = c
		return 0
	}
	t = -1
	i = r + t
	d = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if t < d {
		p = i
		q = b
		goto a
	}
	if 4294967231 < uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	m.StepsLeft = c
	return -22
a:
	r = p
	b = q + 1
	goto f
g:
	if !(uint32(d) < 4294967294) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
		m.StepsLeft = c
		return -23
	}
	u = d & 255
	f = int32(*(*uint8)(unsafe.Add(a, uint32(u&63)+uint32(_consts[99]))))
	if uint32(f) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	v = f + (i ^ -1)
	if uint32(v&255) < 5 {
		goto i
	}
h:
	j = b + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if e&192 == 128 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + (l0 ^ -1)
	m.StepsLeft = c
	return -8
c:
	p = s
	q = j
	goto a
d:
	p = s
	q = k
	goto a
e:
	p = s
	q = l
	goto a
i:
	m.StepsLeft = c
	return -3 - v&255
j:
	s = i - f
	switch f + -1 {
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
	default:
	}
	if uint32(f) < 4 {
		goto c
	}
	g = -14
	h = j
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h - (f + l0)
	m.StepsLeft = c
	return g
o:
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if E < -64 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 2 - l0 + -2
	m.StepsLeft = c
	return -9
n:
	B = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if B < -64 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 2 - l0 + -2
	m.StepsLeft = c
	return -9
m:
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if z < -64 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	m.StepsLeft = c
	return -9
l:
	k = b + 2
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if y < -64 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k - l0 + -2
	m.StepsLeft = c
	return -9
k:
	if u&62 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + (l0 ^ -1)
	m.StepsLeft = c
	return -17
s:
	if d != -32 {
		goto t
	}
	if e&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = k - l0 + -2
		m.StepsLeft = c
		return -18
	}
t:
	if d != -19 {
		goto d
	}
	if uint32(e) < 160 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k - l0 + -2
	m.StepsLeft = c
	return -16
r:
	l = b + 3
	A = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if !(A < -64) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = l - l0 + -3
		m.StepsLeft = c
		return -10
	}
	if d != -16 {
		goto u
	}
	if e&48 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = l - l0 + -3
		m.StepsLeft = c
		return -19
	}
u:
	if 4294967284 < uint32(d) {
		goto v
	}
	if d != -12 {
		goto e
	}
	if uint32(e) < 144 {
		goto e
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l - l0 + -3
	m.StepsLeft = c
	return -15
q:
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if !(C < -64) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b + 3 - l0 + -3
		m.StepsLeft = c
		return -10
	}
	n = b + 4
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if !(D < -64) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = n - l0 + -4
		m.StepsLeft = c
		return -11
	}
	w = -13
	if d != -8 {
		g = w
		h = n
		goto b
	}
	if e&56 != 0 {
		g = w
		h = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n - l0 + -4
	m.StepsLeft = c
	return -20
p:
	F = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if !(F < -64) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b + 3 - l0 + -3
		m.StepsLeft = c
		return -10
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if !(G < -64) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b + 4 - l0 + -4
		m.StepsLeft = c
		return -11
	}
	o = b + 5
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	if !(H < -64) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = o - l0 + -5
		m.StepsLeft = c
		return -12
	}
	x = -14
	if d != -4 {
		g = x
		h = o
		goto b
	}
	if e&60 != 0 {
		g = x
		h = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o - l0 + -5
	m.StepsLeft = c
	return -21
}
func Fn5504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var a5, c, h, a6, i, f, a7, a8, ae, af, j, k, d, u, g, e int32
	var ag, ah, v, ai, aj, ak, al, w, am, an, a9, x, y, z, A, ao int32
	var ap, aq, ar, as, B, C, D, E, at, au, av, aw, ax, ay, F, G int32
	var H, I, az, aA, aB, aC, aD, J, K, L, N, aE, aF, aG, aH, aI int32
	var aJ, O, P, Q, R, aK, aL, aM, aN, aO, S, T, U, V, aP, aQ int32
	var aR, aS, aT, l, aU, aV, W, aW, ba, bb, o, aX, bc, p, X, bd int32
	var be, q, r, Y, Z, bf, aa, ab, ac, ad, aY, aZ, a0, a1, n, bg int32
	var a2, bh, bi, a3, a4, s, t int32
	_ = bi
	a5 = m.G0
	c = a5 - 64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(a6) <= uint32(h) {
		s = h
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = h + 1
	if i != 123 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(a7) <= uint32(f) {
		o = f
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a8 != 94 {
		ae = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	ae = h + 2
l:
	af = 0
	j = af
	k = ae
	d = af
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 49 {
		o = k
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(u) <= uint32(k) {
		o = k
		goto b
	}
	g = k
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch e {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto p
	case 9, 10, 11, 12, 13:
		goto c
	default:
	}
	if e == 32 {
		goto c
	}
	if e == 45 {
		goto c
	}
	if e == 95 {
		goto c
	}
	if e == 125 {
		goto q
	}
p:
	ag = c + j
	if uint32(e+-65) < 26 {
		goto r
	}
	ah = e
s:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ah)
	if d != 0 {
		goto t
	}
	v = ag
u:
	if e == 61 {
		goto v
	}
	ai = d
w:
	if e == 58 {
		goto x
	}
	aj = ai
y:
	ak = 1
	j = j + ak
	k = g + ak
	d = aj
	goto m
d:
	m.G0 = c + 64
	m.StepsLeft = b
	return t
f:
	t = 0
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 146
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto f
g:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[100]))
	q = bd
	r = be
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(q) {
		goto i
	}
	Y = int32(uint32(r+q) >> 1)
	Z = Y * 6
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[101]))))
	aa = c
	ab = 10182160 + bf
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if (ac|ad)&255 != 0 {
		goto B
	}
	n = 0
C:
	if n != 0 {
		goto D
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[102]))))
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(bg)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[103]))))
	if (X^-1)&base.B2i32(p != 255) != 0 {
		goto E
	}
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(a2)
	t = 1
	goto d
F:
	if uint32(i+-65) < 26 {
		goto G
	}
	aX = i
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aX)
	p = 255
	X = 1
	goto g
b:
	s = o
	goto a
k:
	ba = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+i))))
	if bb&2 != 0 {
		goto F
	}
	o = f
	goto b
o:
	s = g + 1
	goto a
c:
	aW = g + 1
	if aW != u {
		g = aW
		goto n
	}
	s = u
	goto a
q:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + al
	w = c + j
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(am)
	an = 255
	if d == am {
		p = an
		X = al
		goto g
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a9)
	x = c
	y = 8415445
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if (z|A)&255 != 0 {
		goto J
	}
	as = 0
K:
	if as == 0 {
		goto j
	}
	B = c
	C = 8515186
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if (D|E)&255 != 0 {
		goto M
	}
	ax = 0
N:
	if ax == 0 {
		goto j
	}
	ay = 4
	F = c
	G = 8402079
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if (H|I)&255 != 0 {
		goto P
	}
	aD = 0
Q:
	if aD == 0 {
		l = ay
		goto e
	}
	J = c
	K = 8513809
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if (L|N)&255 != 0 {
		goto S
	}
	aI = 0
T:
	if aI == 0 {
		l = ay
		goto e
	}
	aJ = 5
	O = c
	P = 8419783
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if (Q|R)&255 != 0 {
		goto V
	}
	aO = 0
W:
	if aO == 0 {
		l = aJ
		goto e
	}
	S = c
	T = 8394919
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if (U|V)&255 != 0 {
		goto Y
	}
	aT = 0
Z:
	if aT == 0 {
		l = aJ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 147
	goto f
r:
	ah = e | 32
	goto s
t:
	v = d
	goto u
v:
	ai = v
	goto w
x:
	aj = v
	goto y
h:
	p = W
	X = 0
	goto g
j:
	aV = w - d
	if aV == 0 {
		goto aa
	}
	base.MemoryCopy(m, c|4, d+1, aV)
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1768188258
	W = an
	goto h
ab:
	aq = 255
	if uint32(A&aq) < uint32(z&aq) {
		goto ac
	}
	ar = -1
ad:
	as = ar
	goto K
J:
	ao = 1
	ap = 255
	if z&ap == A&ap {
		x = x + ao
		y = y + ao
		goto I
	}
	goto ab
ac:
	ar = 1
	goto ad
ae:
	av = 255
	if uint32(E&av) < uint32(D&av) {
		goto af
	}
	aw = -1
ag:
	ax = aw
	goto N
M:
	at = 1
	au = 255
	if D&au == E&au {
		B = B + at
		C = C + at
		goto L
	}
	goto ae
af:
	aw = 1
	goto ag
e:
	aU = w - d
	if aU == 0 {
		W = l
		goto h
	}
	base.MemoryCopy(m, c, d+1, aU)
	W = l
	goto h
ah:
	aB = 255
	if uint32(I&aB) < uint32(H&aB) {
		goto ai
	}
	aC = -1
aj:
	aD = aC
	goto Q
P:
	az = 1
	aA = 255
	if H&aA == I&aA {
		F = F + az
		G = G + az
		goto O
	}
	goto ah
ai:
	aC = 1
	goto aj
ak:
	aG = 255
	if uint32(N&aG) < uint32(L&aG) {
		goto al
	}
	aH = -1
am:
	aI = aH
	goto T
S:
	aE = 1
	aF = 255
	if L&aF == N&aF {
		J = J + aE
		K = K + aE
		goto R
	}
	goto ak
al:
	aH = 1
	goto am
an:
	aM = 255
	if uint32(R&aM) < uint32(Q&aM) {
		goto ao
	}
	aN = -1
ap:
	aO = aN
	goto W
V:
	aK = 1
	aL = 255
	if Q&aL == R&aL {
		O = O + aK
		P = P + aK
		goto U
	}
	goto an
ao:
	aN = 1
	goto ap
aq:
	aR = 255
	if uint32(V&aR) < uint32(U&aR) {
		goto ar
	}
	aS = -1
as:
	aT = aS
	goto Z
Y:
	aP = 1
	aQ = 255
	if U&aQ == V&aQ {
		S = S + aP
		T = T + aP
		goto X
	}
	goto aq
ar:
	aS = 1
	goto as
G:
	aX = i | 32
	goto H
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 147
	goto f
D:
	bi = base.B2i32(0 < n)
	if 0 < n {
		goto at
	}
	a3 = q
au:
	if 0 < n {
		goto av
	}
	a4 = Y
aw:
	q = a3
	r = a4
	goto z
ax:
	a0 = 255
	if uint32(ad&a0) < uint32(ac&a0) {
		goto ay
	}
	a1 = -1
az:
	n = a1
	goto C
B:
	aY = 1
	aZ = 255
	if ac&aZ == ad&aZ {
		aa = aa + aY
		ab = ab + aY
		goto A
	}
	goto ax
ay:
	a1 = 1
	goto az
E:
	switch a2 + -4 {
	case 0:
		goto aA
	case 1:
	default:
		goto i
	}
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(p)
	t = 1
	goto d
aA:
	bh = 4
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(bh)
	t = 1
	goto d
at:
	a3 = Y + 1
	goto au
av:
	a4 = r
	goto aw
}
func Fn5895(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, O, b, l, s, t, P, n, Q, R, u, S, T, o, U, V int32
	var v, W, X, w, x, y, z, A, B, Y, Z, aa, ab, ac, C, D int32
	var g, ad, ae, E, af, F, h, ag, ah, G, ai, aj, j, ak, al, am int32
	var H, an, ao, p, ap, aq, ar, d, e, as, at, i, au, av, f, aw int32
	var I, J, K, L, ax, ay, q, az, k, aA, N int32
	_, _ = ab, an
	r = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = 512
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = -4
	if uint32(s) < uint32(l+s) {
		goto k
	}
	t = 1
	m.StepsLeft = c - 1
	Fn3420(m, t, 3)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = t
	z = r
	A = 0
l:
	B = 0
	m.StepsLeft = c - 1
	Fn3421(m, y, z, B, B, A)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	ab = Fn5864(m, b+8, l0+48, aa, b+16)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C&4194816 == 4194304 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[104])) = D
	if C&512 != 0 {
		goto d
	}
	if D == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ad&64 != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	E = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn5416(m, g)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	if l == 1 {
		goto b
	}
	n = l0 + 64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q != 4 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
o:
	if l != 3 {
		goto b
	}
	o = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U != 4 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	goto b
a:
	m.StepsLeft = c
	return
f:
	y = 9
	z = w
	A = x
	goto l
n:
	u = 2
	m.StepsLeft = c - 1
	S = Fn3446(m, n, b+4, u)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		w = u
		x = n
		goto f
	}
	goto o
p:
	v = 3
	m.StepsLeft = c - 1
	W = Fn3446(m, o, b, v)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	w = v
	x = o
	goto f
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(p+ap)+16)) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(ar) {
		goto r
	}
	k = d
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aA&64 != 0 {
		goto s
	}
	N = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	goto c
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		j = F
		goto u
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ag&64 != 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	G = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn5416(m, h)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = aj
u:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[105]))
	if 11 < uint32(j) {
		H = 8439109
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[106])))
	H = am
v:
	m.StepsLeft = c - 1
	an = Fn3385(m, al, H, j)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
q:
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	k = az
	goto g
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 1 {
		goto i
	}
	m.StepsLeft = c - 1
	i = Fn5417(m, d, e&-8+24)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	av = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = av & -513
	q = i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	k = q
	goto g
i:
	m.StepsLeft = c - 1
	f = Fn5415(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(I) {
		goto w
	}
	J = I
x:
	K = J + 1
	if K == 0 {
		goto y
	}
	L = 16
	base.MemoryCopy(m, f+L, d+L, K)
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ax&64 != 0 {
		q = f
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + -1
	q = f
	goto j
w:
	J = e
	goto x
s:
	N = 6
	goto t
}
func Fn5909(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c, F, al, G, am, j, i, f, H, an, g, I, k, ao, J int32
	var K, u, v, L, N, ap, aq, O, l, P, n, Q, ar, R, S, w int32
	var as, at, au, o, av, aw, p, ax, ay, az, T, aA, x, y, z, A int32
	var B, aB, aC, C, U, V, d, W, X, aD, D, Y, Z, q, aa, aE int32
	var aF, aG, ab, aH, aI, h, aJ, r, aK, ac, aL, ad, aM, e, s, E int32
	var ae, af, ag, aN, aO, aP, aQ, ah, t, aR, aS, ai, aT, aj, aU, aV int32
	var aW, aX, aY int32
	_ = aX
	ak = m.G0
	c = ak - 16
	m.G0 = c
	F = 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al == F {
		goto j
	}
	G = 1
	m.StepsLeft = b - 1
	Fn3420(m, G, G)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = 0
	x = j
	y = F
	z = j
	A = j
	B = j
d:
	m.StepsLeft = b - 1
	Fn3421(m, y, B, x, z, A)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
k:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 16
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	aX = Fn3405(m, aW, aV, 8399480, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
f:
	af = i + -32
	ag = i + -16
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aN == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5095(m, af)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn5095(m, aP+32)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = t
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if aR&64 != 0 {
		ai = 6
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aS + 1
	ai = 262
m:
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(i+-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = E
	if ae != 0 {
		aj = 0
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = s
	aj = 776
n:
	*(*int32)(unsafe.Add(a, uint32(i+-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+-24))) = aj
	goto e
b:
	if e == 0 {
		goto k
	}
	s = 0
	E = e
	ae = 1
	goto f
o:
	m.StepsLeft = b - 1
	h = Fn5184(m, o, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn3643(m, h)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ac&64 != 0 {
		e = r
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		e = r
		goto b
	}
	if ac&128 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
	e = r
	goto b
g:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(X)+12))
	D = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	Y = d + 16
	Z = X + 17
	q = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = Z + q
	if uint32(Z+D) <= uint32(aa) {
		goto r
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(Y+q))) = uint8(aF)
	q = q + 1
	goto q
s:
	V = c - (p+15)&-16
	m.G0 = V
	d = V
	goto g
h:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	s = C
	E = C + 48
	ae = U
	goto f
i:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	C = aC
	goto h
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 8 {
		R = H
		goto t
	}
	an = 0
	g = *(*int32)(unsafe.Add(a, _consts[70]))
	if g == an {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if k == g {
		C = I
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ao&1 == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+268))
	if J != 0 {
		goto v
	}
	Q = 0
w:
	if Q != 0 {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	R = ar
t:
	if R&255 != 6 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	o = S
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if av != 92 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = (aw + 23) & -8
	if uint32(p) < 32769 {
		goto s
	}
	m.StepsLeft = b - 1
	ax = Fn5415(m, p)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		d = ax
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	Q = n
	goto w
u:
	O = k
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(l == g)
	if l == g {
		n = P
		goto c
	}
	if l != 0 {
		O = l
		goto z
	}
	n = P
	goto c
v:
	K = J + 1
	u = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = K + -1
	L = 0
	N = base.B2i32(v != L)
	if v == L {
		n = N
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+284))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+u)))
	if aq != g {
		K = v
		u = u + 4
		goto A
	}
	n = N
	goto c
B:
	az = 0
	T = *(*int32)(unsafe.Add(a, _consts[70]))
	if T != 0 {
		goto C
	}
	x = az
	y = 9
	z = 32
	A = f
	B = w
	goto d
x:
	w = 1
	m.StepsLeft = b - 1
	as = Fn3453(m, f, c+12, w)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = au
	goto y
C:
	aA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	x = aA + 16
	y = 5
	z = 0
	A = f
	B = w
	goto d
D:
	m.StepsLeft = b - 1
	ab = Fn3643(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if uint32(p) < 32769 {
		e = ab
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = ab
	goto b
r:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+D))) = uint8(aG)
	goto D
p:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = r
	goto b
}
func Fn6114(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, ar, R, as, t, i, at, au, S, av, aw, ax, T, U, f int32
	var u, ay, az, V, aA, aB, v, w, x, y, aC, z, aD, aE, W, aF int32
	var aG, aH, aI, aJ, aK, g, X, d, Y, aL, aM, A, B, aN, Z, C int32
	var aa, j, k, aO, ab, aP, aQ, ac, D, ad, E, l, n, aR, aS, aT int32
	var aU, ae, aV, e, af, aW, aX, F, G, aY, ag, H, ah, o, p, aZ int32
	var ai, a0, a1, aj, I, ak, J, al, a2, a3, K, a4, a5, a6, a7, q int32
	var L, a8, r, a9, ba, am, N, bb, O, bc, P, bd, Q, be, an, ao int32
	var ap, bf, h, bg, s, bh, bi int32
	_, _, _, _ = aJ, aL, aW, a6
	aq = m.G0
	c = aq - 32
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar == 2 {
		goto p
	}
	R = 2
	m.StepsLeft = b - 1
	Fn3420(m, R, R)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	t = 0
	v = 1
	w = t
	x = t
	y = t
f:
	m.StepsLeft = b - 1
	Fn3421(m, v, w, 0, y, x)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = aD
r:
	X = g + 84
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y != 0 {
		A = Y
		goto s
	}
	m.StepsLeft = b - 1
	aL = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = aM
s:
	B = *(*int32)(unsafe.Add(a, uint32(X)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(B+(aN|A)<<2)))
	if Z == -1 {
		goto h
	}
	C = B + Z
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa == d {
		E = C
		goto i
	}
	j = C
	k = aa
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aO != A {
		goto c
	}
	if k == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab != aP {
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn7207(m, k+16, d+16, ab)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		E = j
		goto i
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ac == -1 {
		goto h
	}
	D = B + ac
	ad = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ad != d {
		j = D
		k = ad
		goto t
	}
	E = D
i:
	l = E
u:
	if l == 0 {
		goto v
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aR&4 == 0 {
		q = n
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aS != g {
		goto d
	}
	q = n
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn5095(m, L+32)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = r
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if a9&64 != 0 {
		am = 6
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ba + 1
	am = 262
w:
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = am
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)+20))
	O = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = O
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if bc&64 == 0 {
		Q = O
		goto k
	}
y:
	an = 6
z:
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = an
	ao = z + -16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn6115(m, ap)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
A:
	m.StepsLeft = b - 1
	h = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bh&64 != 0 {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bi + 1
B:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z+-8))) = 6
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(z+-12))) = g
	goto b
p:
	i = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch at + -6 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
	S = 1
	m.StepsLeft = b - 1
	av = Fn3453(m, i, c+28, S)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto E
	}
	v = 9
	w = S
	x = i
	y = 32
	goto f
a:
	m.StepsLeft = b
	return
l:
	u = l0 + 64
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ay != 6 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
	f = U
	goto l
D:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	T = 0
	U = ax
	goto m
C:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	T = au
	U = 0
	goto m
E:
	f = 0
	goto l
F:
	V = 2
	m.StepsLeft = b - 1
	aA = Fn3453(m, u, c+24, V)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto g
	}
	v = 9
	w = V
	x = u
	y = 4
	goto f
q:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	W = Fn4823(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if W != 0 {
		g = W
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 16
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	aJ = Fn3405(m, aI, aH, 8399538, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a3 + K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2 + K
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	a6 = Fn3405(m, a5, a4, 8399179, c+K)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
v:
	if f == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	m.StepsLeft = b - 1
	ae = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if af != 0 {
		F = af
		goto G
	}
	m.StepsLeft = b - 1
	aW = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = aX
G:
	G = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(G+(aY|F)<<2)))
	if ag == -1 {
		goto n
	}
	H = G + ag
	ah = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ah == e {
		J = H
		goto o
	}
	o = H
	p = ah
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aZ != F {
		goto e
	}
	if p == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ai != a0 {
		goto e
	}
	m.StepsLeft = b - 1
	a1 = Fn7207(m, p+16, e+16, ai)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		J = o
		goto o
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aj == -1 {
		goto n
	}
	I = G + aj
	ak = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ak != e {
		o = I
		p = ak
		goto H
	}
	J = I
o:
	al = J
I:
	if al != 0 {
		q = 0
		goto j
	}
	goto d
h:
	l = 0
	goto u
n:
	al = 0
	goto I
k:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = be + 1
	an = 262
	goto z
x:
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = P
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if bd&64 != 0 {
		goto y
	}
	Q = P
	goto k
}
func Fn6255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, R, g, S, T, z, U, A, V, W, p, X, B, Y int32
	var Z, aa, ab, i, j, q, ac, ad, ae, k, h, af, C, D, r, s int32
	var E, F, ag, ah, G, l, H, n, I, J, ai, aj, d, t, ak, al int32
	var u, am, an, K, L, ao, ap, aq, ar, as, at, au, v, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, N, aJ, e, aK, f int32
	var aL, w, x, O, aM, aN, aO, aP, o, y, aQ, aR int32
	var aS, aT, aU int64
	_, _ = ax, aF
	P = m.G0
	c = P - 64
	m.G0 = c
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Q != 7 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = R
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aS
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S != 1 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if z&65280 == 0 {
		e = l3
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	e = l3
a:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aK&-50331649 | e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f == -1 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, _consts[94]))
	w = aL + f*12
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 4294967293 < uint32(x+-1) {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x)+10)))
	if O == 255 {
		goto f
	}
	aM = O + -1
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(aM)
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aN == f {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5219(m, f)
	a = m.M
	b = m.StepsLeft
k:
	aO = *(*int32)(unsafe.Add(a, _consts[93]))
	if f != aO+-1 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, _consts[94]))
	o = f
	y = f*12 + aP + -12
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if aQ != 0 {
		goto h
	}
	o = o + -1
	y = y + -12
	goto l
c:
	m.G0 = c + 64
	m.StepsLeft = b
	return
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	h = *(*int32)(unsafe.Add(a, _consts[108]))
	if k == h {
		goto m
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if af&1 == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+268))
	if C != 0 {
		goto o
	}
	I = 0
p:
	if I == 0 {
		J = 8409763
		goto q
	}
m:
	J = 8437677
q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	m.StepsLeft = b - 1
	Fn6840(m, 0, 8192, 8414356, c+32)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	if aj != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t != 11255712 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ak
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aT
	if l4 == 0 {
		u = l3
		goto s
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d+-40))))
	u = al
s:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != d {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = u | 16777216
	goto a
j:
	m.StepsLeft = b - 1
	A = Fn5221(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if W != 1 {
		e = l3
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if X == 0 {
		i = p
		j = A
		q = 775
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + -1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = ab
	j = aa
	q = Z
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if q&65280 == 0 {
		e = l3
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	e = l3
	goto a
b:
	m.StepsLeft = b
	return
d:
	I = n
	goto p
n:
	G = k
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(l == h)
	if l == h {
		n = H
		goto d
	}
	if l != 0 {
		G = l
		goto v
	}
	n = H
	goto d
o:
	D = C + 1
	r = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = D + -1
	E = 0
	F = base.B2i32(s != E)
	if s == E {
		n = F
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+284))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+r)))
	if ah != h {
		D = s
		r = r + 4
		goto w
	}
	n = F
	goto d
r:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+56))
	if ap != 86 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)+100))
	if aq == 0 {
		goto y
	}
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	v = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au + v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as + v
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	ax = Fn3405(m, aw, av, 8431565, c+v)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto c
t:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	L = u | 33554432
	if K&65280 == 0 {
		e = L
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	e = L
	goto a
y:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+19)))
	if aA&16 == 0 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 16
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	aF = Fn3405(m, aE, aD, 8431620, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto c
z:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aU
	if N&65280 == 0 {
		e = l3
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
	e = l3
	goto a
e:
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = -1
	goto e
g:
	goto A
h:
	*(*int32)(unsafe.Add(a, _consts[93])) = o
	goto g
}
func Fn6273(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, d, x, y, z, A, B, o, C, e, D, E, F, G, j int32
	var H, I, J, K, L, k, p, N, g, l, q, O, P, Q, r, s int32
	var f, R, S, T, U, V, t, W, X, Y, Z, h, aa, ab, ac, ad int32
	var ae, af, u, ag, v, i, ah, ai, n, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB int64
	_ = az
	w = m.G0
	b = w - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	m.StepsLeft = c - 1
	y = Fn3462(m, x, 8435482, b+16)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+-36))))
	if B == 0 {
		goto e
	}
	o = 0
	m.StepsLeft = c - 1
	Fn5351(m, o, 8502040, o)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	m.StepsLeft = c - 1
	D = Fn1527(m)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F != 120 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if G != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2
	m.StepsLeft = c - 1
	j = Fn1537(m, b+32)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	J = Fn1539(m, j, b+36, e+I, b+32)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if L != 4 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = k + -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if N != 59 {
		goto b
	}
	g = d + -64
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if l&16777216 == 0 {
		goto f
	}
	q = d + -40
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O&-16842752 | l&16842751
	m.StepsLeft = c - 1
	Fn5095(m, g)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+-56))) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i = Q
g:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ah != 109 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ai != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2
	m.StepsLeft = c - 1
	n = Fn1537(m, b+32)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	al = Fn1539(m, n, b+36, e+ak, b+32)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if an != 7 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = c - 1
	Fn3471(m, d, ao)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn1528(m, aq)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
b:
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn1528(m, as)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = av - aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = c - 1
	az = Fn3405(m, ay, ax, 8422151, b)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = r + -67
	if 30 < uint32(s) {
		goto h
	}
	if int32(1)<<(uint(s)%32)&1073745921 != 0 {
		goto i
	}
h:
	if r != 114 {
		goto b
	}
i:
	m.StepsLeft = c - 1
	f = Fn1537(m, b+32)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	T = Fn1539(m, f, b+36, e+S, b+32)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if 1 < uint32((V+-7)&255) {
		goto b
	}
	t = d + -40
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = W&-16842752 | l&65535
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if X != 7 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn5095(m, g)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(d+-60))) = aB
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aa) < 2 {
		goto d
	}
	m.StepsLeft = c - 1
	ab = Fn5221(m, h)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+-56))) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ad&64 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + -1
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ag != 59 {
		goto b
	}
	v = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	i = v
	goto g
j:
	m.StepsLeft = c - 1
	Fn6255(m, l0+16, g, f, 0, 1)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6339(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var au, b, J, d, av, K, aw, L, ax, n, o, ay, az, N, aA, aB int32
	var e, aC, aD, O, P, f, p, Q, q, aE, r, aF, R, aG, s, S int32
	var T, U, V, g, t, W, u, aH, v, aI, X, aJ, w, Y, Z, aa int32
	var h, aK, aL, ab, i, x, ac, y, aM, z, aN, ad, aO, A, ae, af int32
	var ag, ah, j, B, ai, C, aP, D, aQ, aj, aR, E, ak, al, am, k int32
	var aS, aT, an, l, F, ao, G, aU, H, aV, ap, aW, aq, I, ar, as int32
	var at, aX, aY int32
	_ = aC
	au = m.G0
	b = au - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.StepsLeft = c - 1
	Fn5447(m, b+24, d)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = 16
	base.MemoryCopy(m, K+aw+L, J+L, d)
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = d
	n = 0
	o = 24
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = az + o
	aA = *(*int32)(unsafe.Add(a, uint32(N+-16)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	e = 0
	m.StepsLeft = c - 1
	aC = Fn349(m, aA, aB, e, 8398182, 7, b+8, e, e, e)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ay <= n {
		goto f
	}
	switch O {
	case 0:
		goto g
	default:
	case 3:
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(V)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		v = g
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = W + g
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(u) < uint32(aH) {
		w = u
		Y = t
		Z = W
		goto j
	}
	v = u
i:
	m.StepsLeft = c - 1
	Fn5447(m, b+24, v)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = v
	Y = X
	Z = aJ
j:
	if g == 0 {
		h = w
		goto b
	}
	aa = 16
	base.MemoryCopy(m, Y+Z+aa, V+aa, g)
	h = w
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = h
	m.StepsLeft = c - 1
	Fn5095(m, b+8)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
g:
	n = n + 1
	o = o + 40
	goto e
a:
	m.StepsLeft = c
	return 0
f:
	switch O {
	case 0:
		goto k
	default:
	case 3:
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == 0 {
		D = j
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = ai + j
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(C) < uint32(aP) {
		E = C
		ak = B
		al = ai
		goto n
	}
	D = C
m:
	m.StepsLeft = c - 1
	Fn5447(m, b+24, D)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	E = D
	ak = aj
	al = aR
n:
	if j == 0 {
		k = E
		goto c
	}
	am = 16
	base.MemoryCopy(m, ak+al+am, ah+am, j)
	k = E
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = k
	m.StepsLeft = c - 1
	Fn5095(m, b+8)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = *(*int32)(unsafe.Add(a, uint32(an)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F == 0 {
		H = l
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = ao + l
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(G) < uint32(aU) {
		aq = F
		I = G
		ar = ao
		goto p
	}
	H = G
o:
	m.StepsLeft = c - 1
	Fn5447(m, b+24, H)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = ap
	I = H
	ar = aW
p:
	if l == 0 {
		goto q
	}
	as = 16
	base.MemoryCopy(m, aq+ar+as, an+as, l)
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(at+I)+16)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = I
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.G0 = b + 32
	m.StepsLeft = c
	return aY
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p == 0 {
		r = f
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = Q + f
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(q) < uint32(aE) {
		s = q
		S = p
		T = Q
		goto s
	}
	r = q
r:
	m.StepsLeft = c - 1
	Fn5447(m, b+24, r)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	s = r
	S = R
	T = aG
s:
	if f == 0 {
		h = s
		goto b
	}
	U = 16
	base.MemoryCopy(m, S+T+U, P+U, f)
	h = s
	goto b
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		z = i
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = ac + i
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(y) < uint32(aM) {
		A = y
		ae = x
		af = ac
		goto u
	}
	z = y
t:
	m.StepsLeft = c - 1
	Fn5447(m, b+24, z)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = z
	ae = ad
	af = aO
u:
	if i == 0 {
		k = A
		goto c
	}
	ag = 16
	base.MemoryCopy(m, ae+af+ag, ab+ag, i)
	k = A
	goto c
}
func Fn6484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, h, aF, aG, aH, n, S, aI, T, aJ, t, aK, aL, aM, U, aN int32
	var aO, aP, V, W, aQ, u, aR, X, aS, v, aT, Y, aU, aV, aW, aX int32
	var aY, aZ, o, Z, a0, aa, a1, ab, a2, g, ac, ad, i, a3, p, a4 int32
	var ae, af, a5, a6, a7, A, a8, c, a9, w, ba, x, bb, ag, y, bc int32
	var B, j, ah, ai, aj, ak, C, al, am, an, D, ao, ap, bd, q, k int32
	var r, be, E, aq, F, bf, bg, bh, bi, bj, ar, G, H, e, d, s int32
	var as, f, bk, bl, bm, bn, bo, bp, bq, br, l, bs, at, I, bt, au int32
	var J, bu, av, K, bv, aw, L, bw, ax, N, bx, ay, az, by, O, aA int32
	var bz, aB, aC, z, bA, P, bB, bC, Q, bD, aD, R int32
	_, _ = aL, aY
	aE = m.G0
	h = aE - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn2453(m, aF, 13, h+16)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aH != 3 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if S&64 != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	T = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto d
	}
	if S&128 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7239(m, n)
	a = m.M
	b = m.StepsLeft
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = t
	aK = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	aL = Fn3405(m, aK, t, 8424568, t)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	R = -1
g:
	m.G0 = h + 32
	m.StepsLeft = b
	return R
a:
	m.StepsLeft = b
	return 0
r:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if U == 0 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	aO = Fn4848(m, U, 8398149, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	u = aO
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = 16
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	v = Fn2969(m, aR+X, aS+X, l1|8, 0, u)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aU == 0 {
		goto u
	}
	if v != 0 {
		goto v
	}
u:
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	if aV != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 16
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	aY = Fn3405(m, aX, aW, 8564228, h)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
w:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if Z&64 != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto e
	}
	if Z&128 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7239(m, o)
	a = m.M
	b = m.StepsLeft
e:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ab
	R = -1
	goto g
s:
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
t:
	V = *(*int32)(unsafe.Add(a, _consts[114]))
	if V != 0 {
		u = V
		goto h
	}
	m.StepsLeft = b - 1
	W = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = W
	u = W
	goto h
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+76))
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = a2 | 128
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(ac) < 2 {
		goto i
	}
	ad = g + 16
	i = ac + -1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+i))))
	if a3 != 47 {
		goto i
	}
	m.StepsLeft = b - 1
	p = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	af = p + 16
	if i == ae {
		goto y
	}
	base.MemoryCopy(m, af, ad, i)
y:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(af+i))) = uint8(a5)
	A = p
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	if c&3 == 0 {
		j = c
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a9 != 0 {
		goto z
	}
	k = c - c
A:
	m.StepsLeft = b - 1
	r = Fn5415(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	E = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aq = r + 16
	if k == E {
		goto B
	}
	base.MemoryCopy(m, aq, c, k)
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+k))) = uint8(F)
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+80))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 92
	bi = 8748
	*(*uint16)(unsafe.Add(a, uint32(l0)+108)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 265
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bg
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	ar = bj + 40
	G = 8485213
	H = 14
	e = 5381
	d = F
	s = F
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = H + s
	if uint32(as) < 8 {
		goto D
	}
	f = 33
	bk = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[116]))))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[117]))))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[119]))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[120]))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[121]))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[123]))))
	e = (((((((e*f+bk)*f+bl)*f+bm)*f+bn)*f+bo)*f+bp)*f+bq)*f + br
	d = d + 8
	s = s + -8
	goto C
x:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto e
i:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a6&64 != 0 {
		A = g
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 + 1
	A = g
	goto j
c:
	k = q - c
	goto A
b:
	ah = j + -5
	ai = j + -4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 4
	ak = ah + aj
	C = ai + aj
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	am = -2139062144
	if (16843008-al|al)&am == am {
		ah = ak
		ai = C
		goto E
	}
	an = ak
	D = C
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	ap = an + ao
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bd != 0 {
		an = ap
		D = D + ao
		goto F
	}
	q = ap
	goto c
z:
	w = c + 1
	if w&3 == 0 {
		j = w
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ba == 0 {
		q = w
		goto c
	}
	x = c + 2
	if x&3 == 0 {
		j = x
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bb == 0 {
		q = x
		goto c
	}
	ag = 3
	y = c + ag
	if y&ag == 0 {
		j = y
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bc == 0 {
		q = y
		goto c
	}
	B = c + 4
	if B&3 != 0 {
		q = B
		goto c
	}
	j = B
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aD
	R = 0
	goto g
G:
	if Q == 0 {
		aD = E
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	aD = bD
	goto k
D:
	l = G - s
	switch as {
	default:
		O = e
	case 1:
		goto H
	case 2:
		ax = e
		N = l
		goto l
	case 3:
		goto I
	case 4:
		av = e
		K = l
		goto m
	case 5:
		goto J
	case 6:
		at = e
		I = l
		goto n
	case 7:
		goto K
	}
L:
	aA = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	aB = aA + (bz|O)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != -1 {
		goto N
	}
	Q = 0
O:
	goto G
o:
	by = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	O = ay*33 + by
	goto L
l:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ay = ax*33 + bx
	az = N + 1
	goto o
p:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ax = aw*33 + bw
	N = L + 1
	goto l
m:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aw = av*33 + bv
	L = K + 1
	goto p
q:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	av = au*33 + bu
	K = J + 1
	goto m
n:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	au = at*33 + bt
	J = I + 1
	goto q
K:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[116]))))
	at = e*33 + bs
	I = G - s + 1
	goto n
H:
	ay = e
	az = l
	goto o
I:
	aw = e
	L = l
	goto p
J:
	au = e
	J = l
	goto q
N:
	z = aA + aC
	bA = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bA != O|-2147483648 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if P == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bB != H {
		goto f
	}
	m.StepsLeft = b - 1
	bC = Fn7207(m, P+16, G, H)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		Q = z
		goto O
	}
f:
	aB = z + 12
	goto M
}
func Fn6610(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b, r, C, D, E, F, d, G, H, I, J, k, K, L, N int32
	var O, P, Q, s, h, l, i, R, n, S, o, T, U, V, t, W int32
	var X, Y, Z, aa, ab, ac, ad, u, v, w, ae, x, y, af, f, ag int32
	var ah, ai, aj, ak, z, al, am, A, an, ao, ap, g, aq, j, p, ar int32
	var as, at, au, e, av, aw, ax, q, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	_ = aO
	B = m.G0
	b = B - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 76
	m.StepsLeft = c - 1
	D = Fn3462(m, C, 8435482, b+16)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	m.StepsLeft = c - 1
	G = Fn1527(m)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if I != 120 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if J != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d + 2
	m.StepsLeft = c - 1
	k = Fn1537(m, b+64)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c - 1
	N = Fn1539(m, k, b+68, d+L, b+64)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P != 4 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q + -1
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s < 0 {
		goto b
	}
	h = r + -64
	l = s
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l < 1 {
		goto h
	}
	m.StepsLeft = c - 1
	i = Fn1537(m, b+64)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if S != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if o == 67 {
		goto e
	}
	if o == 114 {
		goto e
	}
	if o != 79 {
		goto b
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c - 1
	U = Fn1539(m, i, b+68, d+T, b+64)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if W != 44 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t + 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c - 1
	Y = Fn1539(m, b+40, b+68, d+X, b+64)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto d
	}
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aa != 8 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	ac = Fn6587(m, b+56, h, ab)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto d
	}
	u = b + 56
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	w = Fn5198(m, h, v)
	a = m.M
	c = m.StepsLeft
	if w != 0 {
		y = w
		goto f
	}
k:
	f = 0
l:
	m.StepsLeft = c - 1
	Fn6589(m, b+56)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ah == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1536(m, b+64, f+8)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	m.StepsLeft = c - 1
	Fn1536(m, b+64, b+24)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
m:
	z = b + 40
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if am != 0 {
		goto o
	}
	A = 0
p:
	m.StepsLeft = c - 1
	an = Fn6585(m, h, al, A)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+64)))
	g = ap + 28
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g == 0 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	j = g + 8
	p = 0
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aq <= p {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if ar != z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 8
u:
	j = j + 4
	p = p + 1
	goto s
c:
	m.G0 = b + 80
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	Fn1528(m, aH)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK - aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = c - 1
	aO = Fn3405(m, aN, aM, 8422118, b)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e + 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aw != 109 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e + 2
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if ax != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e + 3
	m.StepsLeft = c - 1
	q = Fn1537(m, b+64)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c - 1
	aA = Fn1539(m, q, b+68, d+az, b+64)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aC != 7 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = c - 1
	Fn3471(m, r, aD)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	Fn1528(m, aF)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
v:
	m.StepsLeft = c - 1
	Fn5095(m, b+40)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
d:
	goto v
f:
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	f = af
	goto l
j:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	x = Fn5264(m, h, ae)
	a = m.M
	c = m.StepsLeft
	if x == 0 {
		goto k
	}
	y = x
	goto f
o:
	A = z
	goto p
r:
	m.StepsLeft = c - 1
	Fn5095(m, b+40)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = l + -1
	goto g
t:
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g = as
	goto q
}
func Fn6697(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, X, Y, Z, aa, x, ab, g, n, ac, ad, ae, y, h, o int32
	var e, p, af, ag, q, z, A, B, C, ah, ai, aj, D, ak, al, r int32
	var am, an, ao, d, i, s, ap, aq, E, F, G, ar, H, I, J, as int32
	var t, K, at, j, L, au, av, aw, u, ax, ay, az, aA, f, v, k int32
	var N, aB, O, P, Q, aC, w, R, aD, l, S, aE, T, aF, aG, aH int32
	var aI, U, aJ, V, aK, aL, aM int32
	var aN, aO, aP int64
	_, _, _ = ai, aG, aL
	W = m.G0
	c = W - 32
	m.G0 = c
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 15
	m.StepsLeft = b - 1
	Z = Fn3462(m, Y, 8515532, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if n < 1 {
		goto d
	}
	if x&1 == 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac&4 == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+20))
	D = ad
j:
	m.StepsLeft = b - 1
	Fn6689(m, c+16, D)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+20))
	an = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = an
	i = 0
	s = am
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ap&4 == 0 {
		goto l
	}
	E = i
	F = i + 1
	G = d + 16
m:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ar == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H&65280 == 0 {
		j = d
		goto e
	}
	if H&255 != 10 {
		t = d
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = I + 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if as == 0 {
		j = J
		goto e
	}
	t = J
o:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
	j = t
e:
	aN = *(*int64)(unsafe.Add(a, uint32(j)))
	L = ao + E<<4
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(L))) = aN
n:
	d = G
	i = F
	s = s + -1
	goto k
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
p:
	V = 0
	aK = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	aL = Fn3405(m, aK, V, 8502138, V)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
c:
	aF = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	aG = Fn3473(m, l1, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = aI + -16
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aJ
	aP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(U))) = aP
	goto b
d:
	if n < 1 {
		goto f
	}
	if x&1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6689(m, c+16, n)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+16))
	az = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = ay
	v = az
	k = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto c
	}
	N = f + 8
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aB == 0 {
		T = k
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O&65280 == 0 {
		l = f
		goto g
	}
	if O&255 != 10 {
		w = f
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = P + 8
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if aC == 0 {
		l = Q
		goto g
	}
	w = Q
s:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
	l = w
g:
	aO = *(*int64)(unsafe.Add(a, uint32(l)))
	S = aA + k<<4
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(S))) = aO
	T = k + 1
r:
	f = f + (ax<<1&8 ^ 24)
	v = v + -1
	k = T
	goto q
i:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = y + 16
	o = ae * 24
	e = 0
	p = y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto u
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if af == 0 {
		A = e
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ag != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q < 0 {
		goto h
	}
	if uint32(e) < uint32(q) {
		goto w
	}
	z = e
x:
	A = z
v:
	B = 24
	h = h + B
	o = o + -24
	e = A
	p = p + B
	goto t
u:
	if 2147483647 <= uint32(e) {
		goto p
	}
	D = e + 1
	goto j
y:
	C = 0
	ah = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	ai = Fn3405(m, ah, C, 8411252, C)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
h:
	goto y
w:
	z = q
	goto x
l:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = aq
	F = i
	G = d + 24
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	goto c
}
func Fn6851(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ac, c, w, o, x, ad, ae, af, y, z, d, A, ag, B, C int32
	var ah, ai, j, aj, ak, al, D, E, am, F, an, ao, ap, G, aq, ar int32
	var e, as, at, k, au, l, av, H, n, aw, p, f, I, J, K, L int32
	var q, N, O, P, r, Q, R, ax, h, g, i, ay, S, T, U, az int32
	var aA, aB, aC, s, V, W, aD, aE, aF, aG, aH, aI, aJ, aK, aL, X int32
	var Y, t, Z, aa, aM, u, aN, aO, aP, ab, aQ int32
	var aR int64
	_, _, _, _, _, _, _ = ae, ah, aq, az, aD, aG, aI
	v = 0
	ac = m.G0
	c = ac - 208
	m.G0 = c
	w = -1
	o = v
	x = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 1 {
		d = o
		A = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = o
	m.StepsLeft = b - 1
	Fn5297(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 256
	af = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = c + 32
	y = c + 32
	z = c + 12
	if z == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	d = af
	A = 0
j:
	if A == 0 {
		goto l
	}
	ab = -1
m:
	*(*int32)(unsafe.Add(a, _consts[125])) = d
	aQ = 1
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(aQ)
	m.G0 = c + 208
	m.StepsLeft = b
	return ab
n:
	aP = 1
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(aP)
	ab = 0
	goto m
a:
	aL = int32(m.ExcTag)
	aR = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aL == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	m.StepsLeft = b
	return 0
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ag = 1
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(ag)
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[129])) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	C = 11248408
	base.MemoryFill(m, C, B, int32(36))
	m.StepsLeft = b - 1
	Fn91(m, C, 4)
	a = m.M
	b = m.StepsLeft
	ah = 32
	ai = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = ai | 1048576
	j = 0
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(j)
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(j)
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(j)
	*(*uint16)(unsafe.Add(a, _consts[133])) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	m.StepsLeft = b - 1
	Fn5332(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	m.StepsLeft = b - 1
	Fn2787(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	al = *(*int32)(unsafe.Add(a, _consts[134]))
	D = *(*int32)(unsafe.Add(a, _consts[135]))
	if D == -1 {
		goto q
	}
	E = D
r:
	am = 0
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(am)
	*(*int32)(unsafe.Add(a, _consts[134])) = E
	F = *(*int32)(unsafe.Add(a, _consts[53]))
	if F == 0 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if an == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 0
e:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if ao != 1 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if ap&255 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	G = 1
	m.StepsLeft = b - 1
	aq = Fn2793(m, 8555281, 23, G, G)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	e = *(*int32)(unsafe.Add(a, _consts[139]))
	if e == 0 {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if as == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	if e&3 == 0 {
		f = e
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if at != 0 {
		goto s
	}
	g = e - e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	m.StepsLeft = b - 1
	i = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	S = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	T = i + 16
	if g == S {
		goto u
	}
	base.MemoryCopy(m, T, e, g)
u:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(T+g))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	m.StepsLeft = b - 1
	az = Fn2747(m, c+16, U, 112)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	m.StepsLeft = b - 1
	aI = Fn301(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	m.StepsLeft = b - 1
	Fn3522(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto n
q:
	E = al
	goto r
g:
	aC = 0
	s = *(*int32)(unsafe.Add(a, _consts[140]))
	if s == aC {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	V = 0
	if 1 < s {
		goto w
	}
	W = V
x:
	m.StepsLeft = b - 1
	aD = Fn2747(m, V, W, 112)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
c:
	g = h - e
	goto t
b:
	I = f + -5
	J = f + -4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	L = I + K
	q = J + K
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = q
		goto y
	}
	P = L
	r = q
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P + Q
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ax != 0 {
		P = R
		r = r + Q
		goto z
	}
	h = R
	goto c
s:
	k = e + 1
	if k&3 == 0 {
		f = k
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if au == 0 {
		h = k
		goto c
	}
	l = e + 2
	if l&3 == 0 {
		f = l
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if av == 0 {
		h = l
		goto c
	}
	H = 3
	n = e + H
	if n&H == 0 {
		f = n
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aw == 0 {
		h = n
		goto c
	}
	p = e + 4
	if p&3 != 0 {
		h = p
		goto c
	}
	f = p
	goto b
v:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if aF != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	aG = 32
	aH = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aH&-2 | 1
	goto d
w:
	W = s
	goto x
o:
	X = int32(aR)
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(X+4)))
	t = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = c + 12
	aa = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aa == 0 {
		goto h
	}
	if Z == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if aM == Z {
		goto A
	}
	u = 0
B:
	if u != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(c)+204))
		w = u
		o = aN
		x = Y
		goto i
	}
	m.StepsLeft = b - 1
	Fn6904(m, t, Y)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	u = aa
	goto B
}
func Fn7051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, c, aK, d, aL, X, aM, aN, Y, aO, aP, Z, aQ, aR, aa, aS int32
	var aT, ab, ac, aU, aV, ad, ae, aW, aX, aY, af, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, k, a7, a8, e, z, a9, A, B, ag, ba, ah, ai, aj int32
	var C, D, bb, E, ak, F, p, bc, q, al, G, am, an, l, f, H int32
	var n, bd, be, g, I, bf, J, K, ao, bg, ap, aq, ar, L, N, bh int32
	var O, as, P, r, bi, h, bj, at, au, Q, R, av, aw, s, S, ax int32
	var T, bk, ay, i, bl, t, bm, u, bn, v, bo, U, j, az, aA, aB int32
	var aC, V, aD, aE, aF, W, aG, aH, bp, o, aI, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, w int32
	var bz, bA, x, y int64
	_, _, _, _, _, _ = aZ, a4, a7, bd, bj, bq
	aJ = m.G0
	c = aJ - 208
	m.G0 = c
	switch l0 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = 5
	w = br
c:
	m.G0 = c + 208
	m.StepsLeft = b
	return w
e:
	by = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = 51
	w = by
	goto c
k:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	m.StepsLeft = b - 1
	bw = Fn7182(m, l2, l3, 8512745, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto f
	}
	if uint32(bw) < uint32(l3) {
		w = l2
		goto c
	}
	goto e
l:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	d = 8
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	X = aK<<(uint(d)%32) | aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	Y = aM<<(uint(d)%32) | aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	Z = aO<<(uint(d)%32) | aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aa = aQ<<(uint(d)%32) | aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	ab = aS<<(uint(d)%32) | aT
	ac = l1 + d
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	ad = aU<<(uint(d)%32) | aV
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	if bz|(bA^4294901760) == 0 {
		goto m
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*int32)(unsafe.Add(a, uint32(c+84))) = X
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ad
	af = 8
	*(*int32)(unsafe.Add(a, uint32(c+88))) = aY | ae<<(uint(af)%32)
	*(*int32)(unsafe.Add(a, uint32(c+92))) = aW | aX<<(uint(af)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ab
	m.StepsLeft = b - 1
	aZ = Fn7182(m, c+96, 100, 8395090, c+64)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto f
	}
n:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if a6 == 0 {
		goto d
	}
	k = c + 96
	a7 = 8554953
	a8 = m.G0
	e = a8 - 32
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	z = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if z != 0 {
		goto o
	}
	q = 0
g:
	al = 2
	if al < q {
		goto p
	}
	G = al
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+97)))
	if am != 0 {
		goto r
	}
	s = G
	S = 0
	ax = 2
s:
	if s < 4 {
		goto d
	}
	T = c + 96 + S
	bk = 14906
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(bk)
	ay = ax - (s + S)
	if ay == 0 {
		goto d
	}
	base.MemoryCopy(m, T+2, T+s, ay)
d:
	i = c + 96
	if i&3 == 0 {
		j = i
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bl != 0 {
		goto t
	}
	aI = i - i
u:
	if uint32(l3) <= uint32(aI) {
		goto e
	}
	m.StepsLeft = b - 1
	bq = Fn7214(m, l2, c+96)
	a = m.M
	b = m.StepsLeft
	w = l2
	goto c
m:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = a3
	*(*int32)(unsafe.Add(a, uint32(c+48))) = a2
	*(*int32)(unsafe.Add(a, uint32(c+44))) = a1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+36))) = X
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	m.StepsLeft = b - 1
	a4 = Fn7182(m, c+96, 100, 8512727, c+16)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 == 0 {
		goto n
	}
f:
	m.StepsLeft = b
	return 0
o:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if a9 == 0 {
		goto v
	}
	A = 8554954
	B = z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = e + int32(uint32(B)>>3)&28
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = int32(int64(ba) | int64(ah<<(uint(B)%32)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ai != 0 {
		A = A + ah
		B = ai
		goto w
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aj == 0 {
		F = k
		goto h
	}
	C = k
	D = aj
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(D)>>3)&28)))
	if int32(uint32(bb)>>(uint(D)%32))&1 == 0 {
		F = C
		goto h
	}
	E = C + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ak != 0 {
		C = E
		D = ak
		goto x
	}
	F = E
h:
	q = F - k
	goto g
v:
	p = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(k+p))))
	if bc == z {
		p = p + 1
		goto y
	}
	q = p + 0
	goto g
p:
	G = q
	goto q
r:
	an = am
	l = 2
	f = G
	H = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an&255 != 58 {
		Q = f
		R = H
		goto A
	}
	n = c + 96 + l + -1
	bd = 8554953
	be = m.G0
	g = be - 32
	y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = y
	I = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if I != 0 {
		goto B
	}
	h = 0
i:
	bj = base.B2i32(f < h)
	if f < h {
		goto C
	}
	at = f
D:
	if f < h {
		goto E
	}
	au = H
F:
	Q = at
	R = au
A:
	av = l + 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+96+l))))
	if aw != 0 {
		an = aw
		l = av
		f = Q
		H = R
		goto z
	}
	s = Q
	S = R
	ax = av
	goto s
B:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if bf == 0 {
		goto G
	}
	J = 8554954
	K = I
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = g + int32(uint32(K)>>3)&28
	bg = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = int32(int64(bg) | int64(ap<<(uint(K)%32)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aq != 0 {
		J = J + ap
		K = aq
		goto H
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ar == 0 {
		P = n
		goto j
	}
	L = n
	N = ar
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(N)>>3)&28)))
	if int32(uint32(bh)>>(uint(N)%32))&1 == 0 {
		P = L
		goto j
	}
	O = L + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if as != 0 {
		L = O
		N = as
		goto I
	}
	P = O
j:
	h = P - n
	goto i
G:
	r = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(n+r))))
	if bi == I {
		r = r + 1
		goto J
	}
	h = r + 0
	goto i
C:
	at = h
	goto D
E:
	au = l + -1
	goto F
b:
	aI = o - i
	goto u
a:
	az = j + -5
	aA = j + -4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 4
	aC = az + aB
	V = aA + aB
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	aE = -2139062144
	if (16843008-aD|aD)&aE == aE {
		az = aC
		aA = V
		goto K
	}
	aF = aC
	W = V
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 1
	aH = aF + aG
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bp != 0 {
		aF = aH
		W = W + aG
		goto L
	}
	o = aH
	goto b
t:
	t = c + 97
	if t&3 == 0 {
		j = t
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bm == 0 {
		o = t
		goto b
	}
	u = c + 98
	if u&3 == 0 {
		j = u
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bn == 0 {
		o = u
		goto b
	}
	v = c + 99
	if v&3 == 0 {
		j = v
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bo == 0 {
		o = v
		goto b
	}
	U = c + 100
	if U&3 != 0 {
		o = U
		goto b
	}
	j = U
	goto a
}
func Fn7119(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, t, Q, R, S, T, U, V, W, aQ, aR, u, d, e, v, X int64
	var w, Y, x, Z, y, aa, ab, aS, aT, ac, aU, z, ad, ae, aV, i int64
	var af, ag, ah, ai, aj, j, A, B, C, ak, aW, aX, al, D, am, o int64
	var E, F, an, ao, aY, aZ, G, p, H, ap, aq, ar, I, J, K, a0 int64
	var a1, g, h int64
	var a2, b, as, at, au, av, k, aw, ax, ay, az, L, aA, aB, aC, aD int32
	var aE, N, l, aF, aG, aH, aI, aJ, O, n, aK, q, r, aL, aM, P int32
	var aN, aO, s, aP int32
	f = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	t = l4 & 9223372036854775807
	Q = 9223090561878065152
	if t == Q {
		goto k
	}
	as = base.B2i32(uint64(Q) < uint64(t))
l:
	if as != 0 {
		av = 1
		goto g
	}
	if base.B2i32(f|l3|(0|t) == 0) == 0 {
		goto m
	}
	k = 0
b:
	if k == 0 {
		goto h
	}
	R = l4 & 9223372036854775807
	S = 9223090561878065152
	if R == S {
		goto n
	}
	aw = base.B2i32(uint64(S) < uint64(R))
o:
	T = l4 & 9223372036854775807
	U = 9223090561878065152
	if T == U {
		goto p
	}
	ax = base.B2i32(uint64(U) < uint64(T))
q:
	if aw|ax != 0 {
		goto h
	}
	ay = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	az = 32767
	L = ay & az
	if L != az {
		goto r
	}
h:
	m.StepsLeft = a - 1
	Fn7256(m, b+16, l1, l2, l3, l4)
	c = m.M
	a = m.StepsLeft
	V = *(*int64)(unsafe.Add(c, uint32(b)+16))
	W = *(*int64)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn7249(m, b, V, W, V, W)
	c = m.M
	a = m.StepsLeft
	aQ = *(*int64)(unsafe.Add(c, uint32(b)+8))
	aR = *(*int64)(unsafe.Add(c, uint32(b)))
	g = aQ
	h = aR
a:
	*(*int64)(unsafe.Add(c, uint32(l0))) = h
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = g
	m.G0 = b + 128
	m.StepsLeft = a
	return
r:
	u = 9223372036854775807
	d = l2 & u
	e = l4 & u
	aA = 1
	v = d & u
	X = 9223090561878065152
	if v == X {
		goto s
	}
	aB = base.B2i32(uint64(X) < uint64(v))
t:
	if aB != 0 {
		N = aA
		goto e
	}
	w = e & 9223372036854775807
	Y = 9223090561878065152
	if w == Y {
		goto u
	}
	aC = base.B2i32(uint64(Y) < uint64(w))
v:
	if aC != 0 {
		N = aA
		goto e
	}
	if base.B2i32(l3|l1|(w|v) == 0) == 0 {
		goto w
	}
	l = 0
c:
	if 0 < l {
		goto x
	}
	aF = 1
	x = d & 9223372036854775807
	Z = 9223090561878065152
	if x == Z {
		goto y
	}
	aG = base.B2i32(uint64(Z) < uint64(x))
z:
	if aG != 0 {
		O = aF
		goto f
	}
	y = e & 9223372036854775807
	aa = 9223090561878065152
	if y == aa {
		goto A
	}
	aH = base.B2i32(uint64(aa) < uint64(y))
B:
	if aH != 0 {
		O = aF
		goto f
	}
	if base.B2i32(l3|l1|(y|x) == 0) == 0 {
		goto C
	}
	n = 0
d:
	if n == 0 {
		goto D
	}
	g = l2
	h = l1
	goto a
g:
	k = av
	goto b
k:
	as = base.B2i32(l3 != f)
	goto l
m:
	if f&l4 < 0 {
		goto E
	}
	if l4 == f {
		goto F
	}
	at = base.B2i32(l4 < f)
G:
	if at == 0 {
		goto H
	}
	k = -1
	goto b
E:
	if l4 == f {
		goto I
	}
	au = base.B2i32(f < l4)
J:
	if au == 0 {
		goto K
	}
	k = -1
	goto b
H:
	k = base.B2i32(l3^f|(l4^f) != 0)
	goto b
F:
	at = base.B2i32(uint64(l3) < uint64(f))
	goto G
K:
	av = base.B2i32(l3^f|(l4^f) != 0)
	goto g
I:
	au = base.B2i32(uint64(f) < uint64(l3))
	goto J
n:
	aw = base.B2i32(l3 != 0)
	goto o
p:
	ax = base.B2i32(l3 != 0)
	goto q
x:
	aK = base.I32_wrap_i64(int64(uint64(l4)>>48)) & 32767
	if L == 0 {
		goto L
	}
	z = l1
	q = L
	ad = d
M:
	if aK != 0 {
		i = l3
		af = e
		r = aK
		goto N
	}
	m.StepsLeft = a - 1
	Fn7256(m, b+80, l3, e, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ae = *(*int64)(unsafe.Add(c, uint32(b)+88))
	aV = *(*int64)(unsafe.Add(c, uint32(b)+80))
	i = aV
	af = ae
	r = base.I32_wrap_i64(int64(uint64(ae)>>48)) + -120
N:
	ag = 281474976710655
	ah = 281474976710656
	ai = af&ag | ah
	aj = ad&ag | ah
	if q <= r {
		o = z
		P = q
		E = aj
		goto i
	}
	j = z
	aL = q
	A = aj
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A - ai - base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(i)))
	if B < 0 {
		goto P
	}
	C = j - i
	if B|C != 0 {
		goto Q
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn7256(m, b+32, l1, l2, ak, ak)
	c = m.M
	a = m.StepsLeft
	aW = *(*int64)(unsafe.Add(c, uint32(b)+40))
	aX = *(*int64)(unsafe.Add(c, uint32(b)+32))
	g = aW
	h = aX
	goto a
e:
	l = N
	goto c
s:
	aB = base.B2i32(l1 != 0)
	goto t
u:
	aC = base.B2i32(l3 != 0)
	goto v
w:
	if e&d < 0 {
		goto R
	}
	if d == e {
		goto S
	}
	aD = base.B2i32(d < e)
T:
	if aD == 0 {
		goto U
	}
	l = -1
	goto c
R:
	if d == e {
		goto V
	}
	aE = base.B2i32(e < d)
W:
	if aE == 0 {
		goto X
	}
	l = -1
	goto c
U:
	l = base.B2i32(l1^l3|(d^e) != 0)
	goto c
S:
	aD = base.B2i32(uint64(l1) < uint64(l3))
	goto T
X:
	N = base.B2i32(l1^l3|(d^e) != 0)
	goto e
V:
	aE = base.B2i32(uint64(l3) < uint64(l1))
	goto W
D:
	ab = 0
	m.StepsLeft = a - 1
	Fn7256(m, b+112, l1, l2, ab, ab)
	c = m.M
	a = m.StepsLeft
	aS = *(*int64)(unsafe.Add(c, uint32(b)+120))
	aT = *(*int64)(unsafe.Add(c, uint32(b)+112))
	g = aS
	h = aT
	goto a
f:
	n = O
	goto d
y:
	aG = base.B2i32(l1 != 0)
	goto z
A:
	aH = base.B2i32(l3 != 0)
	goto B
C:
	if e&d < 0 {
		goto Y
	}
	if d == e {
		goto Z
	}
	aI = base.B2i32(d < e)
aa:
	if aI == 0 {
		goto ab
	}
	n = -1
	goto d
Y:
	if d == e {
		goto ac
	}
	aJ = base.B2i32(e < d)
ad:
	if aJ == 0 {
		goto ae
	}
	n = -1
	goto d
ab:
	n = base.B2i32(l1^l3|(d^e) != 0)
	goto d
Z:
	aI = base.B2i32(uint64(l1) < uint64(l3))
	goto aa
ae:
	O = base.B2i32(l1^l3|(d^e) != 0)
	goto f
ac:
	aJ = base.B2i32(uint64(l3) < uint64(l1))
	goto ad
L:
	m.StepsLeft = a - 1
	Fn7256(m, b+96, l1, d, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ac = *(*int64)(unsafe.Add(c, uint32(b)+104))
	aU = *(*int64)(unsafe.Add(c, uint32(b)+96))
	z = aU
	q = base.I32_wrap_i64(int64(uint64(ac)>>48)) + -120
	ad = ac
	goto M
i:
	F = E - ai - base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(i)))
	if 0 <= F {
		goto af
	}
	G = o
	p = E
ag:
	if 281474976710655 < uint64(p) {
		J = G
		s = P
		K = p
		goto ah
	}
	H = G
	aN = P
	ap = p
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = aN + -1
	aq = 1
	ar = H << (uint(aq) % 64)
	I = int64(uint64(H)>>63) | ap<<(uint(aq)%64)
	if uint64(I) < 281474976710656 {
		H = ar
		aN = aO
		ap = I
		goto ai
	}
	J = ar
	s = aO
	K = I
ah:
	aP = ay & 32768
	if 0 < s {
		goto aj
	}
	m.StepsLeft = a - 1
	Fn7256(m, b+64, J, K&281474976710655|base.I64_extend_i32_u(s+120|aP)<<48, 0, 4577627546245398528)
	c = m.M
	a = m.StepsLeft
	a0 = *(*int64)(unsafe.Add(c, uint32(b)+72))
	a1 = *(*int64)(unsafe.Add(c, uint32(b)+64))
	g = a0
	h = a1
	goto a
ak:
	o = am
	P = r
	E = D
	goto i
j:
	am = al << 1
	aM = aL + -1
	if r < aM {
		j = am
		aL = aM
		A = D
		goto O
	}
	goto ak
P:
	al = j
	D = A<<1 | int64(uint64(j)>>63)
	goto j
Q:
	al = C
	D = B<<1 | int64(uint64(C)>>63)
	goto j
af:
	an = o - i
	if F|an != 0 {
		G = an
		p = F
		goto ag
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn7256(m, b+48, l1, l2, ao, ao)
	c = m.M
	a = m.StepsLeft
	aY = *(*int64)(unsafe.Add(c, uint32(b)+56))
	aZ = *(*int64)(unsafe.Add(c, uint32(b)+48))
	g = aY
	h = aZ
	goto a
aj:
	g = K&281474976710655 | base.I64_extend_i32_u(s|aP)<<48
	h = J
	goto a
}
func Fn7265(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
	a := m.StepsLeft
	b := m.M
	var aP, c, V, W, X, d, Y, t, Z int32
	var aa, g, u, p, ab, e, ac, ad, ae, af, ag, ah, v, h, ai, aj int64
	var w, x, ak, y, i, al, am, z, an, j, A, q, ao, f, ap, aq int64
	var ar, as, at, au, B, k, av, aw, C, D, ax, E, l, ay, az, F int64
	var aA, aB, aC, G, aD, aE, H, I, aQ, aR, r, J, K, L, n, N int64
	var o, O, aF, P, aG, aH, Q, aI, aJ, aK, R, aL, aM, aN, aO, S int64
	var s, T, U int64
	aP = m.G0
	c = aP - 16
	m.G0 = c
	if l4 == l2 {
		goto d
	}
	V = base.B2i32(uint64(l4) <= uint64(l2))
e:
	if V != 0 {
		goto f
	}
	if l5 != 0 {
		goto g
	}
	s = 0
a:
	T = s
	U = 0
b:
	*(*int64)(unsafe.Add(b, uint32(l0))) = T
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = U
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	aa = 0
	if l4 != aa {
		goto h
	}
	if uint64(l3) <= uint64(l2) {
		goto i
	}
	g = base.I64_clz(l3)
	u = l2<<(uint(g)%64) | int64(uint64(int64(uint64(l1)>>1))>>(uint(g^-1)%64))
	p = l3 << (uint(g) % 64)
	ab = 32
	e = int64(uint64(p) >> (uint(ab) % 64))
	ac = base.I64_div_u_s(u, e)
	ad = l1 << (uint(g) % 64)
	ae = 4294967295
	af = ad & ae
	ag = int64(uint64(ad) >> (uint(ab) % 64))
	ah = p & ae
	v = u - ac*e
	h = ac
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 4294967295 < uint64(h) {
		goto k
	}
	if uint64(h*ah) <= uint64(v<<32|ag) {
		w = h
		goto l
	}
k:
	ai = h + -1
	aj = v + e
	if uint64(aj) < 4294967296 {
		v = aj
		h = ai
		goto j
	}
	w = ai
l:
	x = ag | u<<32 - w*p
	ak = base.I64_div_u_s(x, e)
	y = x - ak*e
	i = ak
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 4294967295 < uint64(i) {
		goto n
	}
	if uint64(i*ah) <= uint64(y<<32|af) {
		z = i
		goto o
	}
n:
	al = i + -1
	am = y + e
	if uint64(am) < 4294967296 {
		y = am
		i = al
		goto m
	}
	z = al
o:
	aA = int64(uint64(x<<32|af-z*p) >> (uint(g) % 64))
	aB = z
	aC = w
	G = 0
p:
	aD = aB + aC<<32
	if l5 == 0 {
		T = aD
		U = G
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l5))) = aA
	T = aD
	U = G
	goto b
d:
	V = base.B2i32(uint64(l3) <= uint64(l1))
	goto e
g:
	*(*int64)(unsafe.Add(b, uint32(l5))) = l1
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = l2
	s = 0
	goto a
h:
	W = base.I32_wrap_i64(base.I64_clz(l4))
	X = base.I32_wrap_i64(base.I64_clz(l2))
	d = W - X
	if d < 0 {
		aN = l1
		aO = l2
		S = aa
		goto q
	}
	if d&64 == 0 {
		goto r
	}
	H = 0
	I = l3 << (uint(base.I64_extend_i32_u(d+-64)) % 64)
c:
	*(*int64)(unsafe.Add(b, uint32(c))) = H
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = I
	aQ = *(*int64)(unsafe.Add(b, uint32(c)))
	aR = *(*int64)(unsafe.Add(b, uint32(c)+8))
	J = l1
	L = l2
	N = aR
	O = aQ
	P = 0
	t = W ^ -1 + X
	r = J
	K = L
	n = N
	o = O
	aF = P
	Y = t
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = -1
	aH = n + (K ^ aG) + base.I64_extend_i32_u(base.B2i32(uint64(o+(r^aG)) < uint64(o)))
	Q = 63
	aI = aH >> (uint(Q) % 64)
	aJ = aI & o
	aK = K - aI&n - base.I64_extend_i32_u(base.B2i32(uint64(r) < uint64(aJ)))
	R = 1
	aL = aF<<(uint(R)%64) | int64(uint64(aH)>>(uint(Q)%64))
	aM = r - aJ
	Z = Y + 1
	if Z != 0 {
		J = aM
		L = aK
		N = int64(uint64(n) >> (uint(R) % 64))
		O = int64(uint64(o)>>(uint(R)%64)) | n<<(uint(Q)%64)
		P = aL
		t = Z
		r = J
		K = L
		n = N
		o = O
		aF = P
		Y = t
		goto s
	}
	aN = aM
	aO = aK
	S = aL
q:
	if l5 == 0 {
		s = S
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = aO
	*(*int64)(unsafe.Add(b, uint32(l5))) = aN
	s = S
	goto a
i:
	an = base.I64_div_u_s(l2, l3)
	j = base.I64_clz(l3)
	A = (l2-an*l3)<<(uint(j)%64) | int64(uint64(int64(uint64(l1)>>1))>>(uint(j^-1)%64))
	q = l3 << (uint(j) % 64)
	ao = 32
	f = int64(uint64(q) >> (uint(ao) % 64))
	ap = base.I64_div_u_s(A, f)
	aq = l1 << (uint(j) % 64)
	ar = 4294967295
	as = aq & ar
	at = int64(uint64(aq) >> (uint(ao) % 64))
	au = q & ar
	B = A - ap*f
	k = ap
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 4294967295 < uint64(k) {
		goto u
	}
	if uint64(k*au) <= uint64(B<<32|at) {
		C = k
		goto v
	}
u:
	av = k + -1
	aw = B + f
	if uint64(aw) < 4294967296 {
		B = aw
		k = av
		goto t
	}
	C = av
v:
	D = A<<32 | at - C*q
	ax = base.I64_div_u_s(D, f)
	E = D - ax*f
	l = ax
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 4294967295 < uint64(l) {
		goto x
	}
	if uint64(l*au) <= uint64(E<<32|as) {
		F = l
		goto y
	}
x:
	ay = l + -1
	az = E + f
	if uint64(az) < 4294967296 {
		E = az
		l = ay
		goto w
	}
	F = ay
y:
	aA = int64(uint64(D<<32|as-F*q) >> (uint(j) % 64))
	aB = F
	aC = C
	G = an
	goto p
r:
	if d == 0 {
		H = l3
		I = l4
		goto c
	}
	aE = base.I64_extend_i32_u(d)
	H = l3 << (uint(aE) % 64)
	I = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(64-d))%64)) | l4<<(uint(aE)%64)
	goto c
}
