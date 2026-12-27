package p47

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p41"
	"math"
	"unsafe"
)

func Fn1238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, e, q, g, aJ, z, aK, aL, V, aM, aN, h, A, aO, aP int32
	var W, aQ, aR, B, X, aS, Y, aT, Z, C, D, aU, aa, aV, r, E int32
	var aW, ab, aX, v, F, aY, ac, aZ, i, j, k, w, x, ad, ae, af int32
	var ag, ah, a0, ai, aj, ak, a1, a2, a3, a4, a5, al, a6, f, a7, a8 int32
	var s, a9, ba, bb, am, an, ao, bc, G, ap, bd, be, bf, bg, bh, aq int32
	var ar, as, at, bi, bj, H, I, J, K, bk int32
	var c, L, bl, au, av, N, bm, aw, t, O, bn, ax, y, P, bo, ay float64
	var l, n, o, az, aA, aB, bp, Q, aC, aD, aE, bq, R, br, bs, S float64
	var aF, bt, u, aG, p float64
	var aH, aI, bu, bv, T, bw, bx int64
	U = 0
	c = float64(0)
	d = m.G0
	e = d + -64
	m.G0 = e
	q = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-7) <= 4294967289 {
		goto o
	}
	z = l0 + 48
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aK == 4 {
		goto p
	}
	V = 1
	m.StepsLeft = b - 1
	aM = Fn697(m, z, d+-44, V)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		ad = z
		ae = V
		goto f
	}
q:
	h = 1
	if g == h {
		goto g
	}
	A = l0 - -64
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aO == 4 {
		goto r
	}
	W = 2
	m.StepsLeft = b - 1
	aQ = Fn697(m, A, d+-48, W)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		ad = A
		ae = W
		goto f
	}
s:
	if uint32(g) < 3 {
		goto g
	}
	B = l0 + 80
	X = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aS - X {
	case 0:
		Z = X
		av = c
		goto h
	default:
	case 4:
		goto t
	}
	Y = 3
	m.StepsLeft = b - 1
	L = Fn700(m, B, Y)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if base.F64_eq(L, L) != 0 {
		au = L
		goto i
	}
	w = B
	x = Y
d:
	H = 21
	I = w
	J = x
	K = 9
j:
	m.StepsLeft = b - 1
	Fn673(m, K, J, 0, H, I)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn672(m, 1, 6)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		H = 0
		I = U
		J = U
		K = q
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	if ai != 0 {
		goto u
	}
	R = aD
v:
	if aj == 0 {
		S = aC
		goto l
	}
	if l2 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bs = Fn323(m, 8610158, 19)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	S = bs
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 3 <= uint32(a4) {
		goto x
	}
	aH = 9223372036854775807
	aI = 9218868437227405311
	if base.B2i32(uint64(base.I64_reinterpret_f64(Q)&aH) <= uint64(aI))&base.B2i32(uint64(base.I64_reinterpret_f64(R)&aH) <= uint64(aI)) == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	al = Fn1106(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn977(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = al
	if ak != 0 {
		goto z
	}
	aF = aE
A:
	bw = int64(*(*int32)(unsafe.Add(a, uint32(e)+20)))
	m.StepsLeft = b - 1
	Fn959(m, f, bw)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bf = Fn1064(m, f, R, Q, base.F64_sub(float64(90), S), 1, d+-8, d+-16, d+-24, d+-32, d+-40)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn978(m, f)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bf != 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aq == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	as = d + -8
E:
	bt = *(*float64)(unsafe.Add(a, uint32(as)))
	u = base.F64_add(aF, bt)
	if base.F64_gt(u, float64(24))|base.F64_lt(u, float64(0)) != 0 {
		goto F
	}
	p = u
G:
	if base.F64_le(p, float64(24))&base.F64_ge(p, float64(0)) == 0 {
		goto H
	}
	switch aq - 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		goto b
	}
m:
	m.StepsLeft = b - 1
	bp = Fn323(m, 8683684, 21)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ai = af
	aj = ag
	ak = ah
	Q = bp
	aC = az
	aD = aA
	aE = aB
	goto k
g:
	af = q
	ag = 1
	ah = h
	az = c
	aA = c
	aB = c
	goto m
f:
	H = 0
	I = ad
	J = ae
	K = 9
	goto j
p:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aL
	goto q
r:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aP
	goto s
h:
	if g == 3 {
		goto K
	}
	C = l0 + 96
	D = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aU - D {
	case 0:
		r = q
		t = c
		goto L
	default:
	case 4:
		goto M
	}
	aa = 4
	m.StepsLeft = b - 1
	N = Fn700(m, C, aa)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if base.F64_ne(N, N) != 0 {
		w = C
		x = aa
		goto d
	}
	aw = N
N:
	r = 0
	t = aw
L:
	if uint32(g) < 5 {
		i = r
		j = D
		k = h
		l = c
		n = t
		o = c
		goto c
	}
	E = l0 + 112
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aW - 1 {
	case 0:
		v = D
		y = c
		goto O
	default:
	case 4:
		goto P
	}
	ab = 5
	m.StepsLeft = b - 1
	O = Fn700(m, E, ab)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if base.F64_ne(O, O) != 0 {
		w = E
		x = ab
		goto d
	}
	ax = O
Q:
	v = 0
	y = ax
O:
	if g != 6 {
		i = r
		j = v
		k = h
		l = y
		n = t
		o = c
		goto c
	}
	F = l0 + 128
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch aY - 1 {
	case 0:
		i = r
		j = v
		k = h
		l = y
		n = t
		o = c
		goto c
	default:
	case 4:
		goto R
	}
	ac = 6
	m.StepsLeft = b - 1
	P = Fn700(m, F, ac)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if base.F64_ne(P, P) != 0 {
		w = F
		x = ac
		goto d
	}
	ay = P
S:
	i = r
	j = v
	k = 0
	l = y
	n = t
	o = ay
c:
	if Z == 0 {
		ai = i
		aj = j
		ak = k
		Q = av
		aC = l
		aD = n
		aE = o
		goto k
	}
	af = i
	ag = j
	ah = k
	az = l
	aA = n
	aB = o
	goto m
i:
	Z = 0
	av = au
	goto h
t:
	bl = *(*float64)(unsafe.Add(a, uint32(B)))
	au = bl
	goto i
K:
	i = q
	j = 1
	k = h
	l = c
	n = c
	o = c
	goto c
M:
	bm = *(*float64)(unsafe.Add(a, uint32(C)))
	aw = bm
	goto N
P:
	bn = *(*float64)(unsafe.Add(a, uint32(E)))
	ax = bn
	goto Q
R:
	bo = *(*float64)(unsafe.Add(a, uint32(F)))
	ay = bo
	goto S
u:
	m.StepsLeft = b - 1
	bq = Fn323(m, 8683706, 22)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	R = bq
	goto v
w:
	m.StepsLeft = b - 1
	br = Fn323(m, 8610139, 18)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	S = br
	goto l
x:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8818515, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	a8 = m.G0
	s = a8 - 16
	m.G0 = s
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+216))
	switch a9 - 1 {
	case 0, 1:
		goto T
	case 2:
		goto U
	default:
		T = 0
	}
n:
	m.G0 = s + 16
	aF = base.F64_div(base.F64_convert_i64_s(T), float64(3600))
	goto A
U:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = am
	bu = *(*int64)(unsafe.Add(a, uint32(f)+176))
	an = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ao = s + 12
	bc = m.G0
	G = bc - 16
	m.G0 = G
	if an == am {
		goto e
	}
	m.StepsLeft = b - 1
	ap = Fn952(m, an, bu, G+8)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto e
	}
	if ao != 0 {
		goto V
	}
e:
	m.G0 = G + 16
	bv = int64(*(*int32)(unsafe.Add(a, uint32(s)+12)))
	T = bv
	goto n
T:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+68))
	T = base.I64_extend_i32_s(ba + bb*3600)
	goto n
V:
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bd
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if l2 != 0 {
		goto W
	}
	ar = d + -24
X:
	bx = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(bx)
	goto b
W:
	ar = d + -32
	goto X
D:
	as = d + -16
	goto E
F:
	aG = float64(24)
	p = base.F64_sub(u, base.F64_mul(base.F64_floor(base.F64_div(u, aG)), aG))
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = p
	goto b
I:
	at = base.I32_trunc_sat_f64_s(p)
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(p, base.F64_convert_i32_s(at)), float64(60)))
	m.StepsLeft = b - 1
	bi = Fn4452(m, 0, 8753184, e)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = bi
	goto b
}
func Fn1637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ag, H, bB, bC, ax, bD, q, i, bE, cP, d, I, J, j, ay, eO int32
	var cQ, az, bF, aA, eP, cR, aB, bG, aC, eQ, bH, aD, bI, aE, eR, cS int32
	var cT, r, s, ah, cU, eS, aF, bJ, eT, cV, cW, cX, cY, bK, cZ, bL int32
	var K, L, aG, c0, eU, c1, c2, c3, c4, c5, eV, f, N, k, aH, eW int32
	var c6, aI, bM, aJ, eX, c7, aK, bN, aL, eY, bO, aM, bP, aN, eZ, c8 int32
	var c9, t, u, ai, da, e0, aO, bQ, e1, db, dc, dd, de, bR, df, bS int32
	var O, P, aP, dg, e2, dh, di, Q, e3, bT, bU, bV, dj, dk, dl, bW int32
	var dm, bX, e4, aj, aQ, aR, bY, e5, dn, do, v, ak, e6, e7, e8, e9 int32
	var dp, aS, dq, bZ, dr, aT, fa, fb, ds, b0, fc, dt, aU, fd, w, du int32
	var c, R, S, l, aV, fe, dv, aW, b1, aX, ff, dw, aY, b2, aZ, fg int32
	var b3, a0, b4, a1, fh, dx, dy, x, y, al, dz, fi, a2, b5, fj, dA int32
	var dB, dC, dD, b6, dE, b7, T, U, a3, dF, fk, dG, dH, dI, dJ, dK int32
	var fl, g, V, n, a4, fm, dL, a5, b8, a6, fn, dM, a7, b9, a8, fo int32
	var ca, a9, cb, ba, fp, dN, dO, z, A, am, dP, fq, bb, cc, fr, dQ int32
	var dR, dS, dT, cd, dU, ce, W, X, bc, dV, fs, dW, dX, Y, ft, cf int32
	var cg, ch, dY, dZ, d0, ci, d1, cj, fu, an, bd, be, ck, fv, d2, d3 int32
	var B, ao, fw, fx, fy, fz, d4, bf, cl, cm, d5, fA, cn, d6, fB, co int32
	var cp, cq, d7, d8, d9, cr, ea, cs, fC, ap, fD, eb, fE, fF, fG, fH int32
	var aq, e, Z, o, bg, fI, ec, bh, ct, bi, fJ, ed, bj, cu, bk, fK int32
	var cv, bl, cw, bm, fL, ee, ef, C, D, ar, eg, fM, bn, cx, fN, eh int32
	var ei, ej, ek, cy, el, cz, aa, ab, bo, em, fO, en, eo, ep, eq, er int32
	var fP, h, ac, p, bp, fQ, es, bq, cA, br, fR, et, bs, cB, bt, fS int32
	var cC, bu, cD, bv, fT, eu, ev, E, F, as, ew, fU, bw, cE, fV, ex int32
	var ey, ez, eA, cF, eB, cG, ad, ae, bx, eC, fW, eD, eE, af, fX, cH int32
	var cI, cJ, eF, eG, eH, cK, eI, cL, fY, at, by, bz, cM, fZ, eJ, eK int32
	var G, au, f0, f1, f2, f3, eL, bA, cN, av, aw, f4, eM, f5, cO, f6 int32
	var f7, f8, eN int32
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(l2) < uint32(ag) {
		goto O
	}
	if uint32(ag) < uint32(l2) {
		goto g
	}
	co = 0
	if ag == co {
		cs = co
		goto x
	}
	cp = l0 + 16
	cq = l1
	d7 = ag
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if d8 == d9 {
		goto Q
	}
	cs = d8 - d9
x:
	if cs != 0 {
		goto g
	}
	fC = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fC + 1
	if 2 <= uint32(l4) {
		goto R
	}
	if l4 == 0 {
		goto S
	}
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	fH = *(*int32)(unsafe.Add(b, uint32(fG<<2)+uint32(_consts[0])))
	eN = fH
T:
	m.StepsLeft = a
	return eN
y:
	m.StepsLeft = a
	return l0
g:
	f7 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f7&64 != 0 {
		goto y
	}
	f8 = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = f8 + 1
	goto y
U:
	aq = 0
	e = q
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		bA = e
		goto r
	case 1:
		goto W
	default:
	}
	eq = i - e
	if uint32(eq) < uint32(l2) {
		goto h
	}
	er = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == er)&base.B2i32(1023 < uint32(eq)) == er {
		goto X
	}
	fY = m.G0
	at = fY - 1024
	m.G0 = at
	if uint32(i-e) <= uint32(l2-1) {
		goto s
	}
	by = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if by == 1024 {
		goto Z
	}
	*(*int32)(unsafe.Add(b, uint32(by+at))) = l2 + 1
	by = by + 4
	goto Y
O:
	H = l2 - 2
	bB = 1
	bC = l1 + bB
	ax = l2 - bB
	bD = l1 + ax
	q = l0 + 16
	i = ag + q
	bE = i - l2
	cP = bE + bB
	if l2 == l4 {
		goto U
	}
	d = q
	I = 0
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		aS = d
		goto t
	case 1:
		goto ab
	default:
	}
	c4 = i - d
	if uint32(c4) < uint32(l2) {
		goto i
	}
	c5 = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == c5)&base.B2i32(1023 < uint32(c4)) == c5 {
		goto ac
	}
	e4 = m.G0
	aj = e4 - 1024
	m.G0 = aj
	if uint32(i-d) <= uint32(l2-1) {
		goto u
	}
	aQ = 0
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aQ == 1024 {
		goto ae
	}
	*(*int32)(unsafe.Add(b, uint32(aQ+aj))) = l2 + 1
	aQ = aQ + 4
	goto ad
af:
	if I == 0 {
		goto g
	}
	bZ = l4 - l2
	if uint32(l2) < uint32(l4) {
		goto ag
	}
	fb = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ds = fb + bZ*I
	m.StepsLeft = a - 1
	b0 = Fn4984(m, ds&-8+24)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(b0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(b0))) = 94489280513
	dt = ds
	aU = b0
ah:
	*(*int32)(unsafe.Add(b, uint32(aU)+12)) = dt
	fd = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	w = q + fd
	du = w + (0 - l2)
	c = q
	R = aU + 16
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		bf = c
		goto v
	case 1:
		goto aj
	default:
	}
	dJ = w - c
	if uint32(dJ) < uint32(l2) {
		goto k
	}
	dK = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == dK)&base.B2i32(1023 < uint32(dJ)) == dK {
		goto ak
	}
	fu = m.G0
	an = fu - 1024
	m.G0 = an
	if uint32(w-c) <= uint32(l2-1) {
		goto w
	}
	bd = 0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bd == 1024 {
		goto am
	}
	*(*int32)(unsafe.Add(b, uint32(bd+an))) = l2 + 1
	bd = bd + 4
	goto al
i:
	goto af
z:
	d = l2 + dq
	I = I + 1
	goto aa
t:
	if aS == 0 {
		goto i
	}
	dq = aS
	goto z
ab:
	J = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	j = i - d
	ay = 0
	if base.B2i32(d&3 == ay)|base.B2i32(j == ay) == ay {
		goto an
	}
	r = d
	s = j
	ah = base.B2i32(j != ay)
l:
	if ah == 0 {
		goto A
	}
	cU = J & 255
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if base.B2i32(cU == eS)|base.B2i32(uint32(s) < 4) == 0 {
		goto ao
	}
	cZ = r
	bL = s
ap:
	if bL == 0 {
		goto A
	}
	K = cZ
	L = bL
a:
	aG = K
	c0 = L
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if J&255 == eU {
		goto ar
	}
	c1 = 1
	c2 = c0 - c1
	if c2 != 0 {
		aG = aG + c1
		c0 = c2
		goto aq
	}
A:
	c3 = 0
as:
	aS = c3
	goto t
an:
	eO = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if eO == J&255 {
		goto at
	}
	cQ = 1
	az = j - cQ
	bF = 0
	aA = d + cQ
	if base.B2i32(aA&3 == bF)|base.B2i32(az == bF) != 0 {
		r = aA
		s = az
		ah = base.B2i32(az != bF)
		goto l
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if eP == J&255 {
		K = aA
		L = az
		goto a
	}
	cR = 2
	aB = j - cR
	bG = 0
	aC = d + cR
	if base.B2i32(aC&3 == bG)|base.B2i32(aB == bG) != 0 {
		r = aC
		s = aB
		ah = base.B2i32(aB != bG)
		goto l
	}
	eQ = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if eQ == J&255 {
		K = aC
		L = aB
		goto a
	}
	bH = 3
	aD = j - bH
	bI = 0
	aE = d + bH
	if base.B2i32(aE&bH == bI)|base.B2i32(aD == bI) != 0 {
		r = aE
		s = aD
		ah = base.B2i32(aD != bI)
		goto l
	}
	eR = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if eR == J&255 {
		K = aE
		L = aD
		goto a
	}
	cS = 4
	cT = j - cS
	r = d + cS
	s = cT
	ah = base.B2i32(cT != 0)
	goto l
at:
	K = d
	L = j
	goto a
ao:
	aF = r
	bJ = s
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eT = *(*int32)(unsafe.Add(b, uint32(aF)))
	cV = eT ^ cU*16843009
	cW = -2139062144
	if (16843008-cV|cV)&cW != cW {
		K = aF
		L = bJ
		goto a
	}
	cX = 4
	cY = aF + cX
	bK = bJ - cX
	if 3 < uint32(bK) {
		aF = cY
		bJ = bK
		goto au
	}
	cZ = cY
	bL = bK
	goto ap
ar:
	c3 = aG
	goto as
ac:
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	f = d
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(f) {
		goto i
	}
	N = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	k = cP - f
	aH = 0
	if base.B2i32(f&3 == aH)|base.B2i32(k == aH) == aH {
		goto aw
	}
	t = f
	u = k
	ai = base.B2i32(k != aH)
m:
	if ai == 0 {
		goto B
	}
	da = N & 255
	e0 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if base.B2i32(da == e0)|base.B2i32(uint32(u) < 4) == 0 {
		goto ax
	}
	df = t
	bS = u
ay:
	if bS == 0 {
		goto B
	}
	O = df
	P = bS
b:
	aP = O
	dg = P
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if N&255 == e2 {
		goto aA
	}
	dh = 1
	di = dg - dh
	if di != 0 {
		aP = aP + dh
		dg = di
		goto az
	}
B:
	Q = 0
aB:
	if Q == 0 {
		goto i
	}
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(Q+ax))))
	if e3 == eV {
		goto aC
	}
aD:
	f = Q + 1
	goto av
aw:
	eW = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if eW == N&255 {
		goto aE
	}
	c6 = 1
	aI = k - c6
	bM = 0
	aJ = f + c6
	if base.B2i32(aJ&3 == bM)|base.B2i32(aI == bM) != 0 {
		t = aJ
		u = aI
		ai = base.B2i32(aI != bM)
		goto m
	}
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if eX == N&255 {
		O = aJ
		P = aI
		goto b
	}
	c7 = 2
	aK = k - c7
	bN = 0
	aL = f + c7
	if base.B2i32(aL&3 == bN)|base.B2i32(aK == bN) != 0 {
		t = aL
		u = aK
		ai = base.B2i32(aK != bN)
		goto m
	}
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if eY == N&255 {
		O = aL
		P = aK
		goto b
	}
	bO = 3
	aM = k - bO
	bP = 0
	aN = f + bO
	if base.B2i32(aN&bO == bP)|base.B2i32(aM == bP) != 0 {
		t = aN
		u = aM
		ai = base.B2i32(aM != bP)
		goto m
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if eZ == N&255 {
		O = aN
		P = aM
		goto b
	}
	c8 = 4
	c9 = k - c8
	t = f + c8
	u = c9
	ai = base.B2i32(c9 != 0)
	goto m
aE:
	O = f
	P = k
	goto b
ax:
	aO = t
	bQ = u
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e1 = *(*int32)(unsafe.Add(b, uint32(aO)))
	db = e1 ^ da*16843009
	dc = -2139062144
	if (16843008-db|db)&dc != dc {
		O = aO
		P = bQ
		goto b
	}
	dd = 4
	de = aO + dd
	bR = bQ - dd
	if 3 < uint32(bR) {
		aO = de
		bQ = bR
		goto aF
	}
	df = de
	bS = bR
	goto ay
aA:
	Q = aP
	goto aB
aC:
	bT = 0
	if H == bT {
		bX = bT
		goto C
	}
	bU = bC
	bV = Q + 1
	dj = H
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(bU))))
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(bV))))
	if dk == dl {
		goto aH
	}
	bX = dk - dl
C:
	if bX == 0 {
		dq = Q
		goto z
	}
	goto aD
aH:
	bW = 1
	dm = dj - bW
	if dm != 0 {
		bU = bU + bW
		bV = bV + bW
		dj = dm
		goto aG
	}
	bX = bT
	goto C
aI:
	aS = dp
	goto t
D:
	m.G0 = aj + 1024
	goto aI
u:
	dp = 0
	goto D
ae:
	aR = l2
	bY = l1
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aR != 0 {
		goto aK
	}
	do = i - l2
	v = d
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(do) < uint32(v) {
		goto u
	}
	ak = 0
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == ak {
		dp = v
		goto D
	}
	e6 = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ak))))
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(v+ak))))
	if e6 == e7 {
		ak = ak + 1
		goto aM
	}
	if v == do {
		goto u
	}
	e8 = int32(*(*uint8)(unsafe.Add(b, uint32(v+l2))))
	e9 = *(*int32)(unsafe.Add(b, uint32(aj+e8<<2)))
	v = v + e9
	goto aL
aK:
	e5 = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	*(*int32)(unsafe.Add(b, uint32(aj+e5<<2))) = aR
	dn = 1
	aR = aR - dn
	bY = bY + dn
	goto aJ
ag:
	dr = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	aT = Fn4998(m, I, bZ, dr&-8+24)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto j
	}
	if aT == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(b, uint32(aT)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(aT))) = 94489280513
	dt = dr + bZ*I
	aU = aT
	goto ah
j:
	m.StepsLeft = a
	return 0
aN:
	m.StepsLeft = a
	return 0
aO:
	if uint32(c) < uint32(w) {
		goto aP
	}
	d6 = R
aQ:
	fB = 0
	*(*uint8)(unsafe.Add(b, uint32(d6))) = uint8(fB)
	m.StepsLeft = a
	return aU
k:
	goto aO
E:
	cm = cl - c
	if cm != 0 {
		goto aR
	}
aS:
	d5 = cm + R
	if l4 != 0 {
		goto aT
	}
aU:
	fA = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fA + 1
	c = l2 + cl
	R = d5 + l4
	goto ai
v:
	if bf == 0 {
		goto k
	}
	cl = bf
	goto E
aj:
	S = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	l = w - c
	aV = 0
	if base.B2i32(c&3 == aV)|base.B2i32(l == aV) == aV {
		goto aV
	}
	x = c
	y = l
	al = base.B2i32(l != aV)
n:
	if al == 0 {
		goto F
	}
	dz = S & 255
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if base.B2i32(dz == fi)|base.B2i32(uint32(y) < 4) == 0 {
		goto aW
	}
	dE = x
	b7 = y
aX:
	if b7 == 0 {
		goto F
	}
	T = dE
	U = b7
c:
	a3 = T
	dF = U
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if S&255 == fk {
		goto aZ
	}
	dG = 1
	dH = dF - dG
	if dH != 0 {
		a3 = a3 + dG
		dF = dH
		goto aY
	}
F:
	dI = 0
a0:
	bf = dI
	goto v
aV:
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if fe == S&255 {
		goto a1
	}
	dv = 1
	aW = l - dv
	b1 = 0
	aX = c + dv
	if base.B2i32(aX&3 == b1)|base.B2i32(aW == b1) != 0 {
		x = aX
		y = aW
		al = base.B2i32(aW != b1)
		goto n
	}
	ff = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if ff == S&255 {
		T = aX
		U = aW
		goto c
	}
	dw = 2
	aY = l - dw
	b2 = 0
	aZ = c + dw
	if base.B2i32(aZ&3 == b2)|base.B2i32(aY == b2) != 0 {
		x = aZ
		y = aY
		al = base.B2i32(aY != b2)
		goto n
	}
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if fg == S&255 {
		T = aZ
		U = aY
		goto c
	}
	b3 = 3
	a0 = l - b3
	b4 = 0
	a1 = c + b3
	if base.B2i32(a1&b3 == b4)|base.B2i32(a0 == b4) != 0 {
		x = a1
		y = a0
		al = base.B2i32(a0 != b4)
		goto n
	}
	fh = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	if fh == S&255 {
		T = a1
		U = a0
		goto c
	}
	dx = 4
	dy = l - dx
	x = c + dx
	y = dy
	al = base.B2i32(dy != 0)
	goto n
a1:
	T = c
	U = l
	goto c
aW:
	a2 = x
	b5 = y
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fj = *(*int32)(unsafe.Add(b, uint32(a2)))
	dA = fj ^ dz*16843009
	dB = -2139062144
	if (16843008-dA|dA)&dB != dB {
		T = a2
		U = b5
		goto c
	}
	dC = 4
	dD = a2 + dC
	b6 = b5 - dC
	if 3 < uint32(b6) {
		a2 = dD
		b5 = b6
		goto a2
	}
	dE = dD
	b7 = b6
	goto aX
aZ:
	dI = a3
	goto a0
ak:
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	g = c
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(du) < uint32(g) {
		goto k
	}
	V = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	n = du + 1 - g
	a4 = 0
	if base.B2i32(g&3 == a4)|base.B2i32(n == a4) == a4 {
		goto a4
	}
	z = g
	A = n
	am = base.B2i32(n != a4)
o:
	if am == 0 {
		goto G
	}
	dP = V & 255
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if base.B2i32(dP == fq)|base.B2i32(uint32(A) < 4) == 0 {
		goto a5
	}
	dU = z
	ce = A
a6:
	if ce == 0 {
		goto G
	}
	W = dU
	X = ce
d:
	bc = W
	dV = X
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fs = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if V&255 == fs {
		goto a8
	}
	dW = 1
	dX = dV - dW
	if dX != 0 {
		bc = bc + dW
		dV = dX
		goto a7
	}
G:
	Y = 0
a9:
	if Y == 0 {
		goto k
	}
	ft = int32(*(*uint8)(unsafe.Add(b, uint32(Y+ax))))
	if ft == fl {
		goto ba
	}
bb:
	g = Y + 1
	goto a3
a4:
	fm = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if fm == V&255 {
		goto bc
	}
	dL = 1
	a5 = n - dL
	b8 = 0
	a6 = g + dL
	if base.B2i32(a6&3 == b8)|base.B2i32(a5 == b8) != 0 {
		z = a6
		A = a5
		am = base.B2i32(a5 != b8)
		goto o
	}
	fn = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if fn == V&255 {
		W = a6
		X = a5
		goto d
	}
	dM = 2
	a7 = n - dM
	b9 = 0
	a8 = g + dM
	if base.B2i32(a8&3 == b9)|base.B2i32(a7 == b9) != 0 {
		z = a8
		A = a7
		am = base.B2i32(a7 != b9)
		goto o
	}
	fo = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if fo == V&255 {
		W = a8
		X = a7
		goto d
	}
	ca = 3
	a9 = n - ca
	cb = 0
	ba = g + ca
	if base.B2i32(ba&ca == cb)|base.B2i32(a9 == cb) != 0 {
		z = ba
		A = a9
		am = base.B2i32(a9 != cb)
		goto o
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	if fp == V&255 {
		W = ba
		X = a9
		goto d
	}
	dN = 4
	dO = n - dN
	z = g + dN
	A = dO
	am = base.B2i32(dO != 0)
	goto o
bc:
	W = g
	X = n
	goto d
a5:
	bb = z
	cc = A
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fr = *(*int32)(unsafe.Add(b, uint32(bb)))
	dQ = fr ^ dP*16843009
	dR = -2139062144
	if (16843008-dQ|dQ)&dR != dR {
		W = bb
		X = cc
		goto d
	}
	dS = 4
	dT = bb + dS
	cd = cc - dS
	if 3 < uint32(cd) {
		bb = dT
		cc = cd
		goto bd
	}
	dU = dT
	ce = cd
	goto a6
a8:
	Y = bc
	goto a9
ba:
	cf = 0
	if H == cf {
		cj = cf
		goto H
	}
	cg = bC
	ch = Y + 1
	dY = H
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(cg))))
	d0 = int32(*(*uint8)(unsafe.Add(b, uint32(ch))))
	if dZ == d0 {
		goto bf
	}
	cj = dZ - d0
H:
	if cj == 0 {
		cl = Y
		goto E
	}
	goto bb
bf:
	ci = 1
	d1 = dY - ci
	if d1 != 0 {
		cg = cg + ci
		ch = ch + ci
		dY = d1
		goto be
	}
	cj = cf
	goto H
bg:
	bf = d4
	goto v
I:
	m.G0 = an + 1024
	goto bg
w:
	d4 = 0
	goto I
am:
	be = l2
	ck = l1
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if be != 0 {
		goto bi
	}
	d3 = w - l2
	B = c
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d3) < uint32(B) {
		goto w
	}
	ao = 0
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == ao {
		d4 = B
		goto I
	}
	fw = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ao))))
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(B+ao))))
	if fw == fx {
		ao = ao + 1
		goto bk
	}
	if B == d3 {
		goto w
	}
	fy = int32(*(*uint8)(unsafe.Add(b, uint32(B+l2))))
	fz = *(*int32)(unsafe.Add(b, uint32(an+fy<<2)))
	B = B + fz
	goto bj
bi:
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(ck))))
	*(*int32)(unsafe.Add(b, uint32(an+fv<<2))) = be
	d2 = 1
	be = be - d2
	ck = ck + d2
	goto bh
aR:
	base.MemoryCopy(m, R, c, cm)
	goto aS
aT:
	base.MemoryCopy(m, d5, l3, l4)
	goto aU
aP:
	cn = w - c
	if cn != 0 {
		goto bl
	}
bm:
	d6 = cn + R
	goto aQ
bl:
	base.MemoryCopy(m, R, c, cn)
	goto bm
Q:
	cr = 1
	ea = d7 - cr
	if ea != 0 {
		cp = cp + cr
		cq = cq + cr
		d7 = ea
		goto P
	}
	cs = co
	goto x
R:
	m.StepsLeft = a - 1
	ap = Fn4987(m, l4, 1, 24)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(ap)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(ap)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(ap))) = 94489280513
	eb = ap + 16
	if l4 != 0 {
		goto bn
	}
bo:
	fE = 0
	*(*uint8)(unsafe.Add(b, uint32(eb+l4))) = uint8(fE)
	m.StepsLeft = a
	return ap
bn:
	base.MemoryCopy(m, eb, l3, l4)
	goto bo
S:
	fF = *(*int32)(unsafe.Add(b, _consts[1]))
	m.StepsLeft = a
	return fF
bp:
	if aq != 0 {
		eN = aq
		goto T
	}
	goto g
h:
	goto bp
J:
	if aq == 0 {
		goto bq
	}
	cO = aq
br:
	if l2 != 0 {
		goto bs
	}
bt:
	f6 = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = f6 + 1
	aq = cO
	e = l2 + cN
	goto V
r:
	if bA == 0 {
		goto h
	}
	cN = bA
	goto J
W:
	Z = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	o = i - e
	bg = 0
	if base.B2i32(e&3 == bg)|base.B2i32(o == bg) == bg {
		goto bu
	}
	C = e
	D = o
	ar = base.B2i32(o != bg)
p:
	if ar == 0 {
		goto K
	}
	eg = Z & 255
	fM = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if base.B2i32(eg == fM)|base.B2i32(uint32(D) < 4) == 0 {
		goto bv
	}
	el = C
	cz = D
bw:
	if cz == 0 {
		goto K
	}
	aa = el
	ab = cz
e:
	bo = aa
	em = ab
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fO = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	if Z&255 == fO {
		goto by
	}
	en = 1
	eo = em - en
	if eo != 0 {
		bo = bo + en
		em = eo
		goto bx
	}
K:
	ep = 0
bz:
	bA = ep
	goto r
bu:
	fI = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if fI == Z&255 {
		goto bA
	}
	ec = 1
	bh = o - ec
	ct = 0
	bi = e + ec
	if base.B2i32(bi&3 == ct)|base.B2i32(bh == ct) != 0 {
		C = bi
		D = bh
		ar = base.B2i32(bh != ct)
		goto p
	}
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if fJ == Z&255 {
		aa = bi
		ab = bh
		goto e
	}
	ed = 2
	bj = o - ed
	cu = 0
	bk = e + ed
	if base.B2i32(bk&3 == cu)|base.B2i32(bj == cu) != 0 {
		C = bk
		D = bj
		ar = base.B2i32(bj != cu)
		goto p
	}
	fK = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if fK == Z&255 {
		aa = bk
		ab = bj
		goto e
	}
	cv = 3
	bl = o - cv
	cw = 0
	bm = e + cv
	if base.B2i32(bm&cv == cw)|base.B2i32(bl == cw) != 0 {
		C = bm
		D = bl
		ar = base.B2i32(bl != cw)
		goto p
	}
	fL = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if fL == Z&255 {
		aa = bm
		ab = bl
		goto e
	}
	ee = 4
	ef = o - ee
	C = e + ee
	D = ef
	ar = base.B2i32(ef != 0)
	goto p
bA:
	aa = e
	ab = o
	goto e
bv:
	bn = C
	cx = D
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fN = *(*int32)(unsafe.Add(b, uint32(bn)))
	eh = fN ^ eg*16843009
	ei = -2139062144
	if (16843008-eh|eh)&ei != ei {
		aa = bn
		ab = cx
		goto e
	}
	ej = 4
	ek = bn + ej
	cy = cx - ej
	if 3 < uint32(cy) {
		bn = ek
		cx = cy
		goto bB
	}
	el = ek
	cz = cy
	goto bw
by:
	ep = bo
	goto bz
X:
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	h = e
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(h) {
		goto h
	}
	ac = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	p = cP - h
	bp = 0
	if base.B2i32(h&3 == bp)|base.B2i32(p == bp) == bp {
		goto bD
	}
	E = h
	F = p
	as = base.B2i32(p != bp)
q:
	if as == 0 {
		goto L
	}
	ew = ac & 255
	fU = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if base.B2i32(ew == fU)|base.B2i32(uint32(F) < 4) == 0 {
		goto bE
	}
	eB = E
	cG = F
bF:
	if cG == 0 {
		goto L
	}
	ad = eB
	ae = cG
f:
	bx = ad
	eC = ae
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	if ac&255 == fW {
		goto bH
	}
	eD = 1
	eE = eC - eD
	if eE != 0 {
		bx = bx + eD
		eC = eE
		goto bG
	}
L:
	af = 0
bI:
	if af == 0 {
		goto h
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(af+ax))))
	if fX == fP {
		goto bJ
	}
bK:
	h = af + 1
	goto bC
bD:
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if fQ == ac&255 {
		goto bL
	}
	es = 1
	bq = p - es
	cA = 0
	br = h + es
	if base.B2i32(br&3 == cA)|base.B2i32(bq == cA) != 0 {
		E = br
		F = bq
		as = base.B2i32(bq != cA)
		goto q
	}
	fR = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	if fR == ac&255 {
		ad = br
		ae = bq
		goto f
	}
	et = 2
	bs = p - et
	cB = 0
	bt = h + et
	if base.B2i32(bt&3 == cB)|base.B2i32(bs == cB) != 0 {
		E = bt
		F = bs
		as = base.B2i32(bs != cB)
		goto q
	}
	fS = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if fS == ac&255 {
		ad = bt
		ae = bs
		goto f
	}
	cC = 3
	bu = p - cC
	cD = 0
	bv = h + cC
	if base.B2i32(bv&cC == cD)|base.B2i32(bu == cD) != 0 {
		E = bv
		F = bu
		as = base.B2i32(bu != cD)
		goto q
	}
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	if fT == ac&255 {
		ad = bv
		ae = bu
		goto f
	}
	eu = 4
	ev = p - eu
	E = h + eu
	F = ev
	as = base.B2i32(ev != 0)
	goto q
bL:
	ad = h
	ae = p
	goto f
bE:
	bw = E
	cE = F
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fV = *(*int32)(unsafe.Add(b, uint32(bw)))
	ex = fV ^ ew*16843009
	ey = -2139062144
	if (16843008-ex|ex)&ey != ey {
		ad = bw
		ae = cE
		goto f
	}
	ez = 4
	eA = bw + ez
	cF = cE - ez
	if 3 < uint32(cF) {
		bw = eA
		cE = cF
		goto bM
	}
	eB = eA
	cG = cF
	goto bF
bH:
	af = bx
	goto bI
bJ:
	cH = 0
	if H == cH {
		cL = cH
		goto M
	}
	cI = bC
	cJ = af + 1
	eF = H
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	if eG == eH {
		goto bO
	}
	cL = eG - eH
M:
	if cL == 0 {
		cN = af
		goto J
	}
	goto bK
bO:
	cK = 1
	eI = eF - cK
	if eI != 0 {
		cI = cI + cK
		cJ = cJ + cK
		eF = eI
		goto bN
	}
	cL = cH
	goto M
bP:
	bA = eL
	goto r
N:
	m.G0 = at + 1024
	goto bP
s:
	eL = 0
	goto N
Z:
	bz = l2
	cM = l1
bQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bz != 0 {
		goto bR
	}
	eK = i - l2
	G = e
bS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(eK) < uint32(G) {
		goto s
	}
	au = 0
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == au {
		eL = G
		goto N
	}
	f0 = int32(*(*uint8)(unsafe.Add(b, uint32(l1+au))))
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(G+au))))
	if f0 == f1 {
		au = au + 1
		goto bT
	}
	if G == eK {
		goto s
	}
	f2 = int32(*(*uint8)(unsafe.Add(b, uint32(G+l2))))
	f3 = *(*int32)(unsafe.Add(b, uint32(at+f2<<2)))
	G = G + f3
	goto bS
bR:
	fZ = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	*(*int32)(unsafe.Add(b, uint32(at+fZ<<2))) = bz
	eJ = 1
	bz = bz - eJ
	cM = cM + eJ
	goto bQ
bq:
	av = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	aw = Fn4984(m, av&-8+24)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(aw)+12)) = av
	*(*int32)(unsafe.Add(b, uint32(aw)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(aw))) = 94489280513
	eM = aw + 16
	if av != 0 {
		goto bU
	}
bV:
	f5 = 0
	*(*uint8)(unsafe.Add(b, uint32(eM+av))) = uint8(f5)
	cO = aw
	goto br
bU:
	base.MemoryCopy(m, eM, q, av)
	goto bV
bs:
	base.MemoryCopy(m, cO+(cN-q)+16, l3, l2)
	goto bt
}
func Fn1875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aq, n, d, e, ar, r, s, F, G, as, at, au, av, aw, ax int32
	var H, I, t, k, u, y, ay, az, aA, g, J, K, L, aB, aC, N int32
	var aD, O, aE, P, aF, aG, aH, aI, aJ, aK, z, aL, o, aM, Q, aN int32
	var aO, R, aP, aQ, aR, aS, S, aT, aU, T, U, aV, aW, aX, v, w int32
	var aY, aZ, V, p, a0, W, A, X, a1, Y, a2, a3, Z, aa, ab, ac int32
	var a4, a5, ad, a6, a7, f, a8, ae, a9, ba, B, q, l, C, h, af int32
	var i, x, bb, bc, bd, j, ag, ah, ai, be, bf, bg, bh, D, aj, ak int32
	var al, am, an, bi, bj, ao, ap, bk, c int32
	E = 0
	aq = m.G0
	n = aq - 16
	m.G0 = n
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if e == E {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == 1 {
		goto h
	}
	T = 0
	if base.B2i32(uint32(l2) <= uint32(e))&base.B2i32(T < l2) == T {
		goto i
	}
	m.StepsLeft = b - 1
	aW = Fn4513(m, l2)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = aW
	v = e + 31
	w = int32(uint32(v)>>3) & 536870908
	if 262176 <= uint32(v) {
		goto j
	}
	V = n - (w+15)&1073741808
	m.G0 = V
	p = V
k:
	if w != 0 {
		goto l
	}
m:
	a0 = base.B2i32(uint32(int32(uint32(e)>>1)) < uint32(l2))
	if uint32(int32(uint32(e)>>1)) < uint32(l2) {
		goto n
	}
	W = l2
o:
	A = W
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = -1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	Y = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, r, 0, e-1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a3 != 0 {
		goto s
	}
	Z = p + int32(uint32(Y)>>3)&536870908
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = int32(1) << (uint(Y) % 32)
	if aa&ab == 0 {
		goto t
	}
	ac = X + 1
	if uint32(ac) < 50 {
		X = ac
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 50
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	Fn4475(m, a4, 8462219, n)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
s:
	ad = 0
	if 262176 <= uint32(v) {
		ap = ad
		goto c
	}
	c = ad
a:
	m.G0 = n + 16
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		c = 0
		goto a
	}
b:
	m.StepsLeft = b
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(F-int32(uint32(F)>>1)) <= uint32(e) {
		goto d
	}
	G = 0
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, r, G, e-1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	if av != 0 {
		c = G
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = 0
	I = H
	t = H
	k = ax
	u = E
	y = aw
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ay&4 != 0 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	g = az
	J = aA
	K = t
	L = k + 24
w:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aB != 0 {
		goto x
	}
	O = u
y:
	I = g
	t = K
	k = L
	u = O
	y = y - 1
	goto u
d:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aE&4 == 0 {
		goto e
	}
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 0
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	R = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, r, Q, aN-1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	if aQ != 0 {
		c = Q
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+R<<4)+8)))
	if aS == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = R
	c = 1
	goto a
v:
	g = I
	J = t
	K = t + 1
	L = k + 16
	goto w
x:
	if u != at {
		O = u + 1
		goto y
	}
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l3))) = J
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aC&64 == 0 {
		N = 1
		aD = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = aD + N
		*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 262
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	c = 1
	goto a
A:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = aU
	c = 1
	goto a
B:
	S = 1
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + S
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 262
	c = S
	goto a
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 0
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, r, P, aF-1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	if aJ != 0 {
		c = P
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = aK + aH*24
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aL == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if o == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aM&64 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	c = 1
	goto a
i:
	U = 0
	m.StepsLeft = b - 1
	Fn680(m, 2, 8898359, U)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	c = U
	goto a
j:
	m.StepsLeft = b - 1
	aY = Fn4984(m, w)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	p = aY
	goto k
l:
	base.MemoryFill(m, p, int32(0), w)
	goto m
n:
	W = e - l2
	goto o
c:
	m.StepsLeft = b - 1
	Fn4936(m, p)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	c = ap
	goto a
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn4519(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = 0
	q = B
	l = ba
	C = a9
	h = ae
	af = B
	i = a8 + ae<<4
	x = B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	bj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bj + (h - bi)
	ao = 1
	if uint32(v) < 262176 {
		c = ao
		goto a
	}
	ap = ao
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(Z))) = int32(int64(ab) | int64(aa))
	A = A - 1
	goto p
D:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bb&4 != 0 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	j = bc
	ag = x
	ah = bd
	ai = l + 24
F:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if be != 0 {
		goto G
	}
	al = q
	am = h
	an = i
H:
	q = al
	l = ai
	C = C - 1
	h = am
	af = j
	i = an
	x = ag
	goto C
E:
	j = af
	ag = x + 1
	ah = x
	ai = l + 16
	goto F
G:
	bf = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(q)>>3)&536870908)))
	if int32(uint32(bf)>>(uint(q)%32))&1 != a0 {
		goto I
	}
	aj = h
	ak = i
J:
	al = q + 1
	am = aj
	an = ak
	goto H
I:
	if j != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	D = 4
f:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	aj = h + 1
	ak = i + 16
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bg&64 != 0 {
		D = 6
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bh + 1
	D = 262
	goto f
}
func Fn2252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, j, Z, C, aa, ab, D, l, ac, ad, c, v, E, ae, af int32
	var ag, F, d, ah, ai, aj, G, ak, H, al, am, an, ao, I, ap, aq int32
	var ar, J, as, at, au, av, aw, ax, K, ay, az, aA, L, aB, aC, aD int32
	var aE, aF, aG, aH, aI, w, k, x, e, N, aJ, q, g, O, h, r int32
	var aK, s, aL, P, t, aM, aN, f, aO, aP, aQ, aR, aS, aT, aU, Q int32
	var aV, aW, R, aX, aY, aZ, n, a0, a1, S, o, a2, y, a3, a4, T int32
	var U, i, p, a5, V, W, z, a6, a7, a8, a9, u, ba, bb, bc, bd int32
	var A, be, bf, bg, bh, bi, B, bj int32
	if uint32(l2) <= uint32(l1) {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Y == 47 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bc)+72)) = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bd - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto l
	default:
		B = l1
	}
h:
	m.StepsLeft = b
	return B
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = 1
	m.StepsLeft = b
	return l2
d:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn2251(m, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
k:
	j = l1 + 1
	if uint32(l2) <= uint32(j) {
		goto m
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch ab - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto n
	default:
	case 58:
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = Q
	i = j
c:
	p = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(p) {
		goto q
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a5 != 47 {
		goto r
	}
	V = 0
	W = p + 1
	m.StepsLeft = b - 1
	z = Fn2246(m, l0, W, l2)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if z == 0 {
		u = V
		goto g
	}
	m.StepsLeft = b - 1
	a7 = Fn2247(m, l0, W, z)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		p = z
		goto p
	}
	m.StepsLeft = b - 1
	Fn2251(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	u = V
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2219(m, ba, 9631088)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b
	return u
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = C
	i = l2
	goto c
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = D
	if uint32(l2) <= uint32(l) {
		T = l2
		goto t
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a1 != 58 {
		goto u
	}
	S = l + 1
	o = S
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(l2) {
		goto w
	}
	y = l2
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a3)+40)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a4)+44)) = y
	T = y
t:
	U = T
y:
	i = U
	goto c
e:
	if n == 0 {
		goto d
	}
	i = n
	goto c
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = R
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aX)+40)) = R
	m.StepsLeft = b - 1
	aY = Fn2259(m, l0, d+1, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = aY
	goto e
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = j
	c = j
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch v - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto B
	default:
	}
	if v != 64 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = c + 1
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = K
	m.StepsLeft = b - 1
	ay = Fn2260(m, l0, K, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = ay
	goto e
o:
	D = l1 + 2
	m.StepsLeft = b - 1
	l = Fn2256(m, l0, D, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l != 0 {
		goto s
	}
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	if c == j {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = c
	aE = 9631088
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, aE, 4)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = aG
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if k != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn2251(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
B:
	m.StepsLeft = b - 1
	E = Fn2257(m, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	c = E
	goto A
C:
	if v != 58 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = c + 1
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = F
	d = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto G
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aj - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto z
	default:
	case 4:
		goto H
	case 15, 16, 17, 18, 19, 20, 21, 22, 23, 24:
		goto I
	case 31:
		goto J
	}
	m.StepsLeft = b - 1
	au = Fn2258(m, l0, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto f
	}
	i = d
	goto c
J:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = I
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = I
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = d + 1
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = J
	m.StepsLeft = b - 1
	as = Fn2260(m, l0, J, l2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = as
	goto e
H:
	G = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = G
	m.StepsLeft = b - 1
	H = Fn2244(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H == 0 {
		B = G
		goto h
	}
	m.StepsLeft = b - 1
	am = Fn2259(m, l0, H, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = am
	goto e
G:
	m.StepsLeft = b - 1
	ah = Fn2258(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		i = l2
		goto c
	}
	goto f
I:
	d = d + 1
	goto F
D:
	m.StepsLeft = b - 1
	Fn2253(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
E:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = *(*int32)(unsafe.Add(a, uint32(w)+20))
	N = 0
	aJ = m.G0
	q = aJ - 16
	m.G0 = q
	g = 1
	if base.B2i32(k == N)|base.B2i32(x == N)|base.B2i32(uint32(e) <= uint32(x)) != 0 {
		f = g
		goto b
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(O)
	h = q + 12
	m.StepsLeft = b - 1
	r = Fn2241(m, h, x, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(r == O)|base.B2i32(uint32(e) <= uint32(r)) != 0 {
		f = g
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aK != 46 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2238(m, h, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn2241(m, h, r+1, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(s == 0)|base.B2i32(uint32(e) <= uint32(s)) != 0 {
		f = g
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aL != 46 {
		f = g
		goto b
	}
	P = 1
	m.StepsLeft = b - 1
	Fn2238(m, h, k+P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn2241(m, h, s+P, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(t == 0)|base.B2i32(uint32(e) <= uint32(t)) != 0 {
		f = g
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aM != 46 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2238(m, h, k+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aN = Fn2241(m, h, t+1, e)
	a = m.M
	b = m.StepsLeft
	if aN != e {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2238(m, h, k+3)
	a = m.M
	b = m.StepsLeft
	f = 0
b:
	m.G0 = q + 16
	if f == 0 {
		i = c
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, 9631088, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = 0
	i = c
	goto c
u:
	U = l
	goto y
K:
	o = o + 1
	goto v
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((a2-48)&255) <= 9 {
		goto K
	}
	y = o
	goto x
q:
	u = l2
	goto g
r:
	u = p
	goto g
l:
	m.StepsLeft = b - 1
	A = Fn2250(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bf = Fn2247(m, l0, l1, A)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bh = Fn2248(m, l0, A, l2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	B = bh
	goto h
}
func Fn2354(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.StepsLeft
	b := m.M
	var X, i, n, Y, w, x, Z, y, aa, z, A, aR, ab, aS, B, ac int64
	var C, ad, ae, D, E, af, f, ag, o, ah, ai, aj, ak, al, F, G int64
	var H, am, I, an, ao, ap, aq, J, ar, as, at, p, q, r, au, av int64
	var aw, ax int64
	var aT, d, s, g, K, L, N, aU, t, h, ay, az, aV, aA, j, O int32
	var k, P, Q, aW, R, aX, aB, aC, aD, S, T, aY, U, aZ, a0, u int32
	var aE, a1, aF, aG, a2, aH, aI, V, aJ, aK, c, W, aL, aM, aN, aO int32
	var aP, l, aQ, v int32
	var e float64
	X = 0
	aT = m.G0
	d = aT - 32
	m.G0 = d
	s = l1 + l2
	g = 0
	K = s<<2 + 9632700
	L = s<<3 + 9632728
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = l0 + g
	if uint32(l0+l1) <= uint32(N) {
		goto f
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if aU != 48 {
		t = N
		goto b
	}
	g = g + 1
	K = K - 4
	L = L - 8
	goto e
g:
	h = l1 - g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = t + h
	az = ay - 1
	if uint32(t) < uint32(az) {
		goto i
	}
j:
	if h == 0 {
		e = float64(0)
		goto a
	}
	aA = s - g
	if 309 < aA {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	if aA < -323 {
		e = float64(0)
		goto a
	}
	j = t
	i = X
	O = h
	k = g - s
	P = K
	Q = L
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(ay) <= uint32(j))|base.B2i32(1844674407370955160 < uint64(i)) == 0 {
		goto l
	}
	if O != 0 {
		goto m
	}
	n = i
	Y = 0
n:
	aB = 0 - k
	if n == 0 {
		goto o
	}
	w = n
	x = X
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w < 0 {
		y = x
		goto c
	}
	Z = 1
	w = w << (uint(Z) % 64)
	x = x + Z
	goto p
b:
	goto g
f:
	t = l0
	goto b
i:
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if aV == 48 {
		h = h - 1
		goto h
	}
	goto j
a:
	m.G0 = d + 32
	m.StepsLeft = a
	return e
l:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	R = 1
	j = j + R
	i = i*10 + base.I64_extend_i32_u(aW-48)&255
	O = O - R
	k = k + R
	P = P - 4
	Q = Q - 8
	goto k
m:
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	n = i + base.I64_extend_i32_u(base.B2i32(52 < uint32(aX)))
	Y = 4
	goto n
c:
	if aB < -348 {
		e = float64(0)
		goto a
	}
	aa = y & 4294967295
	z = Y << (uint(aa) % 64)
	A = n << (uint(aa) % 64)
	aC = base.I32_wrap_i64(y)
	aD = 8
	S = d + aD
	T = 0
	*(*int32)(unsafe.Add(b, uint32(S)+12)) = T
	aY = base.I32_div_s(aB+348, aD)
	U = aY << 4
	aZ = int32(*(*int16)(unsafe.Add(b, uint32(U)+uint32(_consts[7]))))
	*(*int32)(unsafe.Add(b, uint32(S)+8)) = aZ
	aR = *(*int64)(unsafe.Add(b, uint32(U)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(S))) = aR
	a0 = int32(*(*int16)(unsafe.Add(b, uint32(U)+uint32(_consts[9]))))
	*(*int32)(unsafe.Add(b, uint32(d+28))) = a0
	ab = *(*int64)(unsafe.Add(b, uint32(d)+8))
	u = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if k == T-u {
		goto q
	}
	aE = 0 - (u + k)
	if uint32(aE) <= 7 {
		goto r
	}
	aF = T
	B = 0
s:
	if 19-h < aE {
		goto t
	}
	ac = z
u:
	C = 32
	ad = B * (A & 4294967295)
	ae = 2147483648
	D = B*int64(uint64(A)>>(uint(C)%64)) + int64(uint64(ad)>>(uint(C)%64)) + int64(uint64(ad&ae+ae)>>(uint(C)%64))
	E = ac
	aG = aF - aC - -64
v:
	a2 = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if E == 0 {
		goto w
	}
	af = 9
x:
	f = 32
	ag = int64(uint64(D) >> (uint(f) % 64))
	o = 4294967295
	ah = ab & o
	ai = ag * ah
	aj = int64(uint64(ab) >> (uint(f) % 64))
	ak = D & o
	al = ak * aj
	F = int64(uint64(ai)>>(uint(f)%64)) + ag*aj + int64(uint64(al)>>(uint(f)%64)) + int64(uint64(ai&o+int64(uint64(ak*ah)>>(uint(f)%64))+al&o+2147483648)>>(uint(f)%64))
	if F == 0 {
		goto y
	}
	G = F
	H = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G < 0 {
		I = H
		goto d
	}
	am = 1
	G = G << (uint(am) % 64)
	H = H + am
	goto z
o:
	y = 64
	goto c
q:
	D = A
	E = z
	aG = 0 - aC
	goto v
r:
	aS = *(*int64)(unsafe.Add(b, uint32(Q-u<<3)))
	a1 = *(*int32)(unsafe.Add(b, uint32(P-u<<2)))
	aF = a1
	B = aS
	goto s
t:
	ac = z + 4
	goto u
w:
	af = 8
	goto x
d:
	an = I & 4294967295
	ao = (af + E) << (uint(an) % 64)
	ap = F << (uint(an) % 64)
	aH = aG + a2
	aI = base.I32_wrap_i64(I)
	V = aH - aI
	aJ = V + 1202
	if uint32(aJ) <= uint32(V+128) {
		goto A
	}
	aK = 0
B:
	if -1086 < V - -64 {
		goto C
	}
	c = aK
D:
	if 3 < uint32(c) {
		goto E
	}
	aq = base.I64_extend_i32_u(4 - c)
	J = int64(uint64(ap) >> (uint(aq) % 64))
	ar = ao>>(uint(aq)%64) + 9
	W = 60
F:
	aL = 4
	if uint32(aL) <= uint32(c) {
		goto G
	}
	aM = c
H:
	aN = 4
	if uint32(c) <= uint32(aN) {
		goto I
	}
	aO = c
J:
	aP = 1
	as = base.I64_extend_i32_u(W)
	at = -1
	l = aH + aM + aO - aI - c<<(uint(aP)%32) + 1198
	p = int64(uint64(J)>>(uint(as)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(W-aP))%64)+ar) <= uint64(J&(at<<(uint(as)%64)^at)<<3)))
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9007199254740992 <= uint64(p) {
		goto L
	}
	aQ = l - 1074
	if 971 < aQ {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	if aQ < -1074 {
		e = float64(0)
		goto a
	}
	v = l
	q = p
	r = base.I64_extend_i32_u(l+1) << 52
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = q & 4503599627370496
	if base.B2i32(v-1074 < -1073)|base.B2i32(au != 0) == 0 {
		goto N
	}
	av = 0
	if au == av {
		goto O
	}
	aw = r
P:
	if v != 0 {
		goto Q
	}
	ax = aw
R:
	e = base.F64_reinterpret_i64(q&4503599627370495 | ax)
	goto a
y:
	I = 64
	goto d
A:
	aK = aJ
	goto B
C:
	c = 53
	goto D
E:
	J = ap
	ar = ao
	W = 64 - c
	goto F
G:
	aM = aL
	goto H
I:
	aO = aN
	goto J
L:
	l = l + 1
	p = int64(uint64(p) >> 1)
	goto K
N:
	v = v - 1
	q = q << 1
	r = r - 4503599627370496
	goto M
O:
	aw = av
	goto P
Q:
	ax = r
	goto R
}
func Fn2466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, v, w, aq, k, x, ar, y, z, A, B, as, at, au, l, av int32
	var aw, h, n, ax, ay, az, o, p, q, r, i, d, j, g, C, c int32
	var aA, aB, e, D, aC, E, F, aD, G, H, I, aE, aF, aG, J, aH int32
	var K, L, N, O, aI, s, aJ, P, aK, Q, R, S, T, U, V, aL int32
	var W, aM, X, Y, Z, aa, aN, aO, aP, ab, ac, ad, aQ, ae, af, ag int32
	var ah, aR, aS, aT, ai, t, aj, aU, ak, al, am, an, aV, aW, aX, ao int32
	var aY, ap, u int32
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if v != 0 {
		goto j
	}
k:
	o = f
	p = f
	q = f
	r = 0
g:
	i = r
	d = o
	j = p
	g = v
	C = q
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch i {
	case 0:
		goto e
	case 1:
		goto l
	default:
	}
	T = 255
	U = 161
	V = g&T - U
	if base.B2i32(uint32(V) <= 93)&base.B2i32(uint32(U) < uint32((j+1)&T)) == 0 {
		goto m
	}
	ab = V*94 + j&255
	ac = ab - 161
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	if C == 0 {
		ai = 12508128
		goto h
	}
	if uint32(ab) < 7372 {
		ai = 12479280
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aQ) < uint32(ae+af) {
		goto n
	}
	ah = ae << 2
	if ah != 0 {
		goto o
	}
p:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS + aT
c:
	i = 0
	goto d
f:
	m.StepsLeft = b
	return u
i:
	ap = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	u = ap
	goto f
a:
	m.StepsLeft = b
	return 15
q:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(l) {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aw) <= uint32(av) {
		goto a
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + h
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if ay != h {
		goto r
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(az)
	o = f
	p = n
	q = h
	r = 2
	goto g
j:
	w = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aq != w {
		goto q
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(k)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == k {
		u = w
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ar) < uint32(y+z) {
		goto s
	}
	B = y << 2
	if B != 0 {
		goto t
	}
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at + au
	goto k
s:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(A)
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, as+z<<2, x, B)
	goto u
r:
	o = n
	p = n
	q = h
	r = 1
	goto g
v:
	m.StepsLeft = b
	return 1
b:
	goto v
l:
	K = 255
	L = g & K
	N = d + 95
	if base.B2i32(L != 142)|base.B2i32(62 < uint32(N&K)) == 0 {
		goto w
	}
	if base.B2i32(L == 143)&base.B2i32(uint32(N&255) <= 93) != 0 {
		goto x
	}
	Q = g
	R = 0
	S = d
y:
	i = 2
	j = S
	g = Q
	C = R
	goto d
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(c) {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aB) <= uint32(aA) {
		u = 15
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= e {
		goto A
	}
	E = 255
	if base.B2i32(161 < uint32((e+1)&E))|base.B2i32(253 < uint32((e+112)&E)) == 0 {
		goto B
	}
	if uint32(l2) <= uint32(c+1) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = 1
	d = aH
	g = e
	goto d
z:
	m.StepsLeft = b
	return 0
A:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aC+D<<2))) = e
	goto e
B:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aD) < uint32(G+H) {
		goto D
	}
	I = G << 2
	if I != 0 {
		goto E
	}
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF + aG
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 15
E:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aE+H<<2, F, I)
	goto F
C:
	J = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(e)
	m.StepsLeft = b
	return J
w:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aI+O<<2))) = d&255 + 65216
	goto c
x:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(l2) <= uint32(s)) {
		P = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = s + P
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
		Q = d
		R = P
		S = aK
		goto y
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	goto i
m:
	if 0 <= base.I32_extend8_s(j) {
		goto G
	}
H:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aM) < uint32(X+Y) {
		goto I
	}
	aa = X << 2
	if aa != 0 {
		goto J
	}
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO + aP
	goto c
G:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL - 1
	goto H
I:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	goto a
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aN+Y<<2, W, aa)
	goto K
h:
	t = *(*int32)(unsafe.Add(a, uint32(ai+ac<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	if t == 2097151 {
		goto L
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aY+ao<<2))) = t
	goto c
n:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ag)
	goto a
o:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aR+af<<2, ad, ah)
	goto p
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aU) < uint32(ak+al) {
		goto M
	}
	an = ak << 2
	if an != 0 {
		goto N
	}
O:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW + aX
	goto c
M:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(am)
	goto a
N:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aV+al<<2, aj, an)
	goto O
}
func Fn3129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, k, bd, be, r, l, bf, af, i, ag, bg, bh, bi, bj, bk, s int32
	var bl, bm, bn, bo, ah, n, bp, ai, aj, ak, bq, al, br, am, an, ao int32
	var ap, h, K, aq, L, o, N, ar, O, t, bs, bt, as, bu, at, bv int32
	var c, p, u, P, bw, v, au, bx, by, bz, av, aw, ax, ay, w, x int32
	var Q, R, az, bA, bB, bC, bD, bE, S, d, aA, aB, T, aC, y, aD int32
	var aE, bF, bG, bH, bI, z, U, bJ, bK, bL, bM, aF, aG, aH, aI, V int32
	var aJ, A, aK, aL, bN, bO, e, aM, aN, W, aO, B, aP, aQ, bP, bQ int32
	var bR, bS, f, aR, aS, X, aT, C, aU, aV, bT, bU, g, aW, aX, Y int32
	var aY, D, aZ, a0, bV, bW, bX, bY, E, Z, F, aa, bZ, b0, b1, b2 int32
	var ab, ac, a1, a2, a3, b3, G, a4, b4, b5, b6, b7, b8, H, a5, a6 int32
	var a7, a8, b9, ca, a9, cb, cc, ad, cd, q, ba, ae, I, J, ce, cf int32
	var cg, ch, j int32
	var bb int64
	bc = m.G0
	k = bc - 16
	m.G0 = k
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if be != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	F = E - Z
	if F < l1 {
		goto v
	}
w:
	j = 0
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return j
e:
	j = -1
	goto b
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ba == 0 {
		j = q
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if ae == 0 {
		j = q
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(ae)))
	if I == 0 {
		j = q
		goto b
	}
	J = 0
	ce = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(I)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	m.T0[cg].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, ae, 8, J, J, J, ce, cf, J)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	j = q
	goto b
g:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if (cd^bd)&8 == 0 {
		j = ad
		goto b
	}
	q = ad
	goto f
x:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cc + a9
	ad = 0
	goto g
h:
	ad = -1
	goto g
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if aa == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(bZ) <= uint32(b0-E) {
		goto i
	}
	if Z < E {
		goto y
	}
	ab = F
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ab
	ac = ab
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a2 = a1 - ac
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(a3) <= uint32(a2) {
		goto B
	}
	G = a1 + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if b4&1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	b7 = Fn4999(m, a4, G)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	H = b7
D:
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = H
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	a6 = a5
	a7 = G - a5
	a8 = H
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m.StepsLeft = b - 1
	a9 = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, l0, a6+a8, a7)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if 0 <= a9 {
		goto x
	}
	goto h
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(k))) = bb
	m.StepsLeft = b - 1
	l = Fn4996(m, r)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	if uint32(l1) < uint32(r) {
		goto F
	}
	af = r
G:
	i = k + 8
	ag = k
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bg&8 != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if af <= bh-bi {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	m.StepsLeft = b - 1
	s = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, r)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if s < 0 {
		goto I
	}
	if s == 0 {
		goto j
	}
	ah = 0
	m.StepsLeft = b - 1
	n = Fn1380(m, l0, l, s, ah, ah)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if n != ai {
		goto J
	}
K:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	al = 2
	an = int32(uint32(bq)>>(uint(al)%32)) & al
L:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ap = 2048
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ao | ap
	K = i
	L = l0 + 8
	N = ag
	O = 0
	h = K
	aq = L
	o = N
	ar = O
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	if t == 0 {
		at = ar
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.StepsLeft = b - 1
	as = m.T0[bt].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, t, h, o, 0, an)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if as != 2 {
		at = as
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	K = o
	L = t + 24
	N = h
	O = 2
	h = K
	aq = L
	o = N
	ar = O
	goto M
a:
	m.StepsLeft = b
	return 0
F:
	af = l1
	goto G
N:
	m.StepsLeft = b - 1
	Fn4936(m, l)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	q = -1
	goto f
O:
	m.StepsLeft = b - 1
	Fn4936(m, l)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto w
c:
	goto O
j:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if br&8 != 0 {
		goto P
	}
	am = 1
Q:
	an = am
	goto L
I:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bm != bn {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4936(m, l)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aj != 0 {
		goto R
	}
	ak = i
S:
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	goto K
R:
	ak = aj
	goto S
P:
	am = 2
	goto Q
T:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bv&-2049 | ao&ap
	switch at {
	case 0:
		goto U
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
d:
	if 0 < s {
		i = h
		ag = o
		goto H
	}
	goto c
k:
	goto T
U:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	bS = bR | 520
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(bS)
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f != 0 {
		goto W
	}
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if g == 0 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW != 0 {
		goto Y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aY == 0 {
		D = Y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = Y
	D = Y
n:
	if D == 0 {
		goto Z
	}
	a0 = D
aa:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bV
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	Fn1383(m, g)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto X
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM != 0 {
		goto ac
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aO == 0 {
		B = W
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = W
	B = W
o:
	if B == 0 {
		goto ad
	}
	aQ = B
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bP
af:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn1383(m, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if P == 0 {
		w = p
		x = u
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bw) <= uint32(u-p) {
		w = p
		x = u
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if v < p {
		goto ag
	}
	av = v
	aw = p
	ax = u
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	ay = aw - av
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ay
	w = ay
	x = ax
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(x-w) < uint32(Q) {
		goto ai
	}
	z = Q
	U = w
aj:
	if z != 0 {
		goto ak
	}
	aF = U
	aG = 0
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aG + aF
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH != 0 {
		goto am
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ == 0 {
		A = V
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = V
	A = V
q:
	if A == 0 {
		goto an
	}
	aL = A
ao:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bN
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Fn1383(m, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto m
ag:
	au = p - v
	if au != 0 {
		goto aq
	}
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	av = bz
	aw = by
	ax = bx
	goto ah
aq:
	base.MemoryCopy(m, P, v+P, au)
	goto ar
ai:
	R = Q + x
	az = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bA&1 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	bD = Fn4999(m, az, R)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	S = bD
at:
	if S == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = S
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = bI
	U = bH
	goto aj
as:
	m.StepsLeft = b - 1
	bB = Fn4991(m, az, R)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	S = bB
	goto at
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto au
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aC == 0 {
		y = T
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = T
	y = T
s:
	if y == 0 {
		goto av
	}
	aE = y
aw:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bF
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn1383(m, d)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto r
au:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	y = aB
	goto s
av:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aD == 0 {
		goto ax
	}
	aE = aD
	goto aw
ak:
	if z != 0 {
		goto ay
	}
az:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = bL
	aG = bM
	goto al
ay:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, bJ+U, bK, z)
	goto az
am:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	A = aI
	goto q
an:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK == 0 {
		goto ap
	}
	aL = aK
	goto ao
ac:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	B = aN
	goto o
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP == 0 {
		goto af
	}
	aQ = aP
	goto ae
W:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aR != 0 {
		goto aA
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aT == 0 {
		C = X
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = X
	C = X
t:
	if C == 0 {
		goto aB
	}
	aV = C
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bT
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn1383(m, f)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto V
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	C = aS
	goto t
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aU == 0 {
		goto aD
	}
	aV = aU
	goto aC
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	D = aX
	goto n
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aZ == 0 {
		goto ab
	}
	a0 = aZ
	goto aa
i:
	ac = E
	goto A
y:
	if F != 0 {
		goto aE
	}
aF:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ab = b1 - b2
	goto z
aE:
	base.MemoryCopy(m, aa, aa+Z, F)
	goto aF
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a6 = ac
	a7 = a2
	a8 = b3
	goto E
C:
	m.StepsLeft = b - 1
	b5 = Fn4991(m, a4, G)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	H = b5
	goto D
}
func Fn3496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, f, aD, x, aE, aF, p, U, V, aG, aH, c, aI, W, aJ, X int32
	var e, Y, aK, aL, r, aM, s, aN, aO, j, aP, y, aQ, aR, d, z int32
	var aS, aT, aU, aV, k, Z, aW, aX, aa, ab, aY, A, B, ac, aZ, ad int32
	var C, ae, t, u, a0, af, a1, a2, ag, D, ah, E, F, ai, a3, a4 int32
	var a5, aj, ak, a6, a7, G, al, a8, l, a9, ba, bb, bc, H, bd, be int32
	var I, am, bf, J, bg, an, bh, bi, bj, ao, K, L, bk, bl, bm, g int32
	var bn, bo, N, bp, bq, br, bs, bt, ap, bu, O, bv, h, bw, bx, v int32
	var P, by, aq, bz, q, bA, Q, bB, bC, R, ar, bD, n, bE, bF, bG int32
	var bH, as, bI, bJ, bK, bL, bM, bN, i, bO, at, au, av, aw, bP, S int32
	var ax, bQ, w, bR, ay, bS, o, bT, az, bU, bV, bW, bX, T, bY, aA int32
	var bZ, aB, b0, b1, b2 int32
	var b3 int64
	_, _ = aU, ba
	aC = m.G0
	f = aC - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aE == 12 {
		goto r
	}
	p = x
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	V = l0 + U
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aG == 0 {
		goto t
	}
	c = V
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch aI - 8 {
	case 0:
		X = p
		goto e
	default:
	case 2:
		goto v
	}
w:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3493(m, p, bi, l1, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
x:
	i = 13434128
f:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	at = 0
	if base.B2i32(bO == at)|base.B2i32(i == at) != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if au&65280 == 0 {
		w = i
		goto g
	}
	if au&255 == 10 {
		goto y
	}
	S = i
z:
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bQ + 1
	w = S
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = l0 + bR
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(ay))) = b3
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	az = bT - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az == 0 {
		goto A
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bV&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4635(m, o)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
d:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = l0 + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if bY == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	Fn4651(m, b0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return b2 + 56
r:
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	p = aF
	goto s
t:
	m.StepsLeft = b - 1
	Fn3275(m, U, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		c = 13434128
		goto u
	}
a:
	m.StepsLeft = b
	return 0
c:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bG == 10 {
		goto B
	}
	as = c
C:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, bF, as, bI+bJ)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	i = bM
	goto f
i:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bn == 0 {
		h = g
		goto j
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bo == 10 {
		goto D
	}
	O = g
E:
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bv
	h = O
j:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bw == 10 {
		goto F
	}
	v = c
G:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	by = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if aq&65280 == 0 {
		q = h
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bz + 1
	q = h
k:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bA == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + bC
	ar = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	if ar&65280 == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD + 1
	goto b
l:
	L = ao + e
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bk == 0 {
		n = e
		goto c
	}
	if K == 0 {
		g = L
		goto i
	}
	m.StepsLeft = b - 1
	bl = Fn3494(m, K, L, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	i = bl
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aK + aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if Y != aM {
		n = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 16 <= s {
		goto H
	}
	if s < 0 {
		goto I
	}
	if s&4 == 0 {
		n = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if bg&33554431 != 0 {
		goto J
	}
	an = 0
K:
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = bh
	K = an
	goto l
v:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if aJ != 8 {
		goto w
	}
	X = W + 8
	goto e
H:
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = s
	K = aN
	goto l
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aP) {
		goto L
	}
	d = e
	z = Y
M:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+204))
	if aS != 0 {
		goto m
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aT&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn4388(m, d)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto N
	}
O:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)+204))
	if a3 != 0 {
		n = d
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if a4&128 == 0 {
		n = d
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a5 == 10 {
		goto P
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a7 == 0 {
		l = c
		goto n
	}
	G = c
Q:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + 1
	l = G
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	ba = Fn4544(m, a9, j, l)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bc == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + be
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if am&65280 == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bf + 1
	goto b
L:
	m.StepsLeft = b - 1
	y = Fn4383(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if y == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	d = y
	z = aR
	goto M
N:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(Z) {
		goto R
	}
	A = k
S:
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B+(ac|aZ)<<2)))
	if ad == -1 {
		goto o
	}
	C = ad + B
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae == j {
		E = C
		goto p
	}
	t = C
	u = ae
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(a0 != ac) != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if af != a1 {
		goto q
	}
	m.StepsLeft = b - 1
	a2 = Fn17657(m, u+16, j+16, af)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		E = t
		goto p
	}
q:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ag == -1 {
		goto o
	}
	D = ag + B
	ah = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ah != j {
		t = D
		u = ah
		goto T
	}
	E = D
p:
	F = E
U:
	if F != 0 {
		g = F
		goto i
	}
	goto O
R:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aW&64 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z - 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = aX
W:
	m.StepsLeft = b - 1
	ab = Fn4538(m, aa)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	A = ab
	goto S
V:
	aa = k
	goto W
o:
	F = 0
	goto U
P:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = aj + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if a6 != 0 {
		G = ak
		goto Q
	}
	l = ak
	goto n
J:
	an = J
	goto K
D:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if bp != 0 {
		goto X
	}
	ap = N + 8
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if bu == 0 {
		h = ap
		goto j
	}
	O = ap
	goto E
X:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	m.StepsLeft = b - 1
	bs = Fn3278(m, g, c, 8, int32(uint32(br)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = bs
	goto k
F:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	v = bx + 8
	goto G
B:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bH + 8
	goto C
y:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = av + 8
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av)+17)))
	if bP == 0 {
		w = aw
		goto g
	}
	S = aw
	goto z
A:
	m.StepsLeft = b - 1
	Fn4651(m, o)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, k, al, l, am, an, c, d, p, ao, x, ap, y, aq, ar, z int32
	var r, as, A, at, B, au, av, C, D, aw, E, ax, F, h, ay, az int32
	var G, aA, H, I, aB, J, aC, aD, K, L, i, aE, N, s, aF, O int32
	var aG, P, aH, aI, Q, aJ, aK, aL, R, q, aM, aN, n, aO, aP, aQ int32
	var aR, e, aS, o, aT, aU, aV, aW, f, S, aX, T, aY, U, aZ, a0 int32
	var V, W, a1, X, a2, Y, a3, a4, Z, aa, j, a5, ab, t, a6, ac int32
	var a7, a8, a9, ad, ba, bb, ae, bc, bd, be, af, u, bf, bg, v, bh int32
	var ag, bi, ah, bj, bk, bl, w, bm, ai, bn, aj, bo, bp, bq, g int32
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if am != 6 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if an != 6 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = D & aw & 512
	if D&64 != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax != 1 {
		goto f
	}
	F = p + r
	m.StepsLeft = b - 1
	h = Fn4989(m, d, 1, F, 24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = az & -513
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = aA + 1
	if H != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G | E
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + aB
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&64 != 0 {
		g = l1
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	K = aD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K == 0 {
		q = c
		goto d
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aN == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	aQ = Fn4677(m, l)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = aQ
g:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aS == 6 {
		goto s
	}
	m.StepsLeft = b - 1
	aV = Fn4677(m, k)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = aV
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W == 0 {
		goto u
	}
	aa = S + W
	m.StepsLeft = b - 1
	j = Fn4984(m, aa&-8+24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	ab = j + 16
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto v
	}
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = a6 + 1
	if ac != 0 {
		goto x
	}
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + a9
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a7&a8&512 | 22
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ba&64 != 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = bb - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
i:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bd&64 != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	af = be - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto c
	}
	u = f
j:
	m.StepsLeft = b - 1
	Fn4936(m, u)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
c:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bh == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bi - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4651(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
k:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if bm == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bn - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4651(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
l:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bq
	goto b
d:
	m.StepsLeft = b - 1
	Fn4936(m, q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = l1
	goto b
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + ao
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap&64 != 0 {
		goto z
	}
	y = 262
A:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = y
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aq&64 != 0 {
		g = l1
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		q = d
		goto d
	}
	g = l1
	goto b
z:
	y = 6
	goto A
o:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + as
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at&64 != 0 {
		goto B
	}
	B = 262
C:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		g = l1
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	C = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		q = c
		goto d
	}
	g = l1
	goto b
B:
	B = 6
	goto C
f:
	L = p + r
	m.StepsLeft = b - 1
	i = Fn4984(m, L&-8+24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	N = i + 16
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto D
	}
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aF + 1
	if O != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E | 22
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aG
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 262
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aH&64 != 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
m:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aK&64 != 0 {
		g = l1
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aL - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		g = l1
		goto b
	}
	q = c
	goto d
a:
	m.StepsLeft = b
	return 0
p:
	I = 16
	base.MemoryCopy(m, h+p+I, c+I, H)
	goto q
D:
	base.MemoryCopy(m, N, d+16, s)
	goto E
F:
	base.MemoryCopy(m, N+s, c+16, O)
	goto G
r:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aO&64 != 0 {
		e = n
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
	e = n
	goto g
s:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aT&64 != 0 {
		f = o
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aU + 1
	f = o
	goto h
t:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aX
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aY&64 != 0 {
		goto H
	}
	U = 262
I:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = U
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	V = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		u = e
		goto j
	}
	goto c
H:
	U = 6
	goto I
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = l0 + a1
	*(*int32)(unsafe.Add(a, uint32(X))) = e
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a2&64 != 0 {
		goto J
	}
	Y = 262
K:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = Y
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a3&64 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z == 0 {
		u = f
		goto j
	}
	goto c
J:
	Y = 6
	goto K
v:
	base.MemoryCopy(m, ab, e+16, t)
	goto w
x:
	base.MemoryCopy(m, ab+t, f+16, ac)
	goto y
}
func Fn4014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, l, ao, p, C, D, ap, c, q, E, aq, d, F, G, ar, f int32
	var as, at, H, i, I, au, J, av, h, aw, K, ax, ay, az, aA, r int32
	var aB, aC, aD, aE, s, aF, L, aG, N, aH, aI, t, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, u, aS, O, aT, P, aU, aV, Q, aW, g, aX int32
	var aY, R, j, S, aZ, T, a0, v, k, U, a1, a2, a3, V, a4, a5 int32
	var a6, a7, n, a8, a9, W, ba, bb, bc, bd, w, be, X, bf, Y, bg int32
	var bh, bi, Z, bj, bk, bl, bm, bn, x, bo, aa, bp, ab, bq, br, bs int32
	var bt, bu, bv, y, bw, ac, bx, ad, by, bz, bA, ae, bB, af, ag, bC int32
	var ah, z, bD, bE, bF, bG, ai, o, bH, bI, aj, bJ, bK, A, bL, ak int32
	var bM, al, bN, bO, bP, am, bQ, B, bR, bS, bT, e int32
	var bU, bV, bW, bX int64
	_ = aM
	an = m.G0
	l = an - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ao
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C == 12 {
		goto o
	}
	c = p
	q = C
p:
	if q&255 == 10 {
		goto q
	}
	d = c
	F = q
r:
	switch F&255 - 7 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if af == 10 {
		goto u
	}
	ah = d
	z = af
v:
	switch z {
	case 0:
		ai = 8596925
		goto e
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	bG = Fn668(m, z)
	a = m.M
	b = m.StepsLeft
	o = bG
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn4469(m, 2, 8578568, l)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bI)+8)) = aj
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bJ)+12)) = -1
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bL == aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	bM = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bM - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4651(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
f:
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	if bP != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bQ != 1 {
		e = am
		goto b
	}
	B = am
g:
	m.StepsLeft = b - 1
	bR = Fn3298(m, l0, B)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = bR
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return e
o:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	c = D
	q = ap
	goto p
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bT
	goto b
t:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+256))
	if aK == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bt = Fn3751(m, d, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bw == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4651(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
h:
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	if bA != 0 {
		goto c
	}
	if bt != 0 {
		goto A
	}
	e = l1 + 28
	goto b
s:
	if c != d {
		goto B
	}
	m.StepsLeft = b - 1
	f = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	bU = *(*int64)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	H = f
	i = f + 8
	I = 2
C:
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	bV = *(*int64)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(J))) = bV
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aw) < 2 {
		goto D
	}
	m.StepsLeft = b - 1
	K = Fn4538(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		r = K
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az - 1
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aA
i:
	m.StepsLeft = b - 1
	aB = Fn4534(m, r, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+12)) = aB
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aF == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4651(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
j:
	e = l1 + 28
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	d = E + 8
	F = aq
	goto r
B:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	H = G
	i = d
	I = ar + 1
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	r = h
	goto i
z:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(aL) < 1073741824 {
		goto k
	}
	m.StepsLeft = b - 1
	aM = Fn4383(m, t)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	if aO == 0 {
		goto k
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP&6 != 0 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aS == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aT - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4651(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
k:
	if c != d {
		goto G
	}
	m.StepsLeft = b - 1
	g = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	bW = *(*int64)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	R = g
	j = g + 8
	S = 2
H:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(T))) = bX
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if k == 0 {
		n = v
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(U) < 2 {
		n = v
		goto l
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a1&64 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	V = a3
J:
	m.StepsLeft = b - 1
	a4 = Fn4538(m, V)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = a4
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	n = a7
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	m.StepsLeft = b - 1
	W = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if bb == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bk = Fn4534(m, W, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+12)) = bk
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if bo == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bp - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4651(m, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
m:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bs + 28
	goto b
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 0
	goto F
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = Q
	j = d
	S = aW + 1
	goto H
I:
	V = k
	goto J
K:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+12)) = -1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if be == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bf - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4651(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
n:
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	if bi != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bj == 1 {
		B = Z
		goto g
	}
	e = Z
	goto b
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bB == 1 {
		B = ae
		goto g
	}
	e = ae
	goto b
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	ah = ag + 8
	z = bC
	goto v
e:
	o = ai
	goto d
x:
	ai = 8638543
	goto e
w:
	o = 8651226
	goto d
y:
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	o = bF + 16
	goto d
}
func Fn5375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, a6, c, j, a7, g, F, a8, am, an, u, a9, ba, v, bb, ao int32
	var ap, w, bc, bd, aq, G, ar, n, H, be, as, bf, f, k, bg, bh int32
	var I, J, K, at, bi, au, o, x, bj, bk, L, N, O, av, bl, aw int32
	var p, ax, h, bm, y, ay, P, Q, R, bn, az, aA, S, aB, T, U int32
	var V, W, aC, bo, aD, q, X, bp, z, aE, Y, Z, aa, bq, aF, aG int32
	var ab, aH, ac, br, ad, ae, af, aI, bs, aJ, r, aK, l, bt, bu, aL int32
	var ag, aM, s, ah, bv, bw, aN, aO, A, bx, by, aP, aQ, bz, bA, aR int32
	var aS, B, bB, bC, d, i, bD, aT, t, bE, aU, ai, bF, bG, aj, bH int32
	var bI, bJ, bK, bL, bM, bN, aV, bO, bP, bQ, aW, bR, bS, bT, bU, C int32
	var aX, ak, bV, aY, bW, bX, aZ, a0, a1, a2, bY, bZ, a3, b0, b1, b2 int32
	var a4, b3, b4, b5, b6, b7, D, a5, b8, b9, ca, E, e int32
	_, _, _, _, _, _, _ = a9, bc, bt, bx, bB, bW, b8
	al = 0
	a6 = m.G0
	c = a6 - 96
	m.G0 = c
	if l0 == al {
		e = al
		goto c
	}
	j = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a7 <= 0 {
		d = j
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == 0 {
		d = j
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == 0 {
		d = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+36))
	switch a8 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		d = j
	case 3:
		goto y
	case 4:
		goto z
	}
b:
	m.StepsLeft = b - 1
	i = Fn5376(m, l0, l1, l2, c+92)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aT < t {
		goto A
	}
	if t <= 0 {
		goto B
	}
	if 178956970 < uint32(t) {
		goto C
	}
	aU = 1
	ai = int32(uint32(t+aU)>>(uint(aU)%32)) + t
D:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bG = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	aj = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, bF, ai*12)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aj != 0 {
		goto E
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bI&2 == 0 {
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6019(m, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = d
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return e
g:
	d = 1
	goto b
z:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aP == 0 {
		d = j
		goto b
	}
	m.StepsLeft = b - 1
	aQ = Fn5056(m, aP, l3, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aQ == -5 {
		goto G
	}
	if 0 <= aQ {
		d = j
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS
	m.StepsLeft = b - 1
	bB = Fn5336(m, l0, aR, 504, 2, aS, l3, B, B, 8957371, c+32)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = B
	goto b
y:
	v = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if v != 0 {
		goto H
	}
	aL = c + 92
	ag = 0
	if base.B2i32(l3 == ag)|base.B2i32(aL == ag) != 0 {
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aM == 58 {
		goto n
	}
	s = ag
	ah = aM
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto p
	}
	if ah != 58 {
		goto J
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l3+s+1))))
	if bw == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = s
h:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	bx = Fn5336(m, l0, aN, 515, 2, l3, aO, A, A, 8960788, c+48)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	d = A
	goto b
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	u = 0
	m.StepsLeft = b - 1
	a9 = Fn5336(m, l0, am, 528, 2, an, u, u, u, 8950127, c+16)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = u
	goto b
w:
	d = 0
	goto b
a:
	m.StepsLeft = b
	return 0
H:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if bb == 1 {
		goto K
	}
	aq = c + 92
	G = 0
	if base.B2i32(l3 == G)|base.B2i32(aq == G) != 0 {
		goto o
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ar == 58 {
		goto o
	}
	n = G
	H = ar
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto q
	}
	if H != 58 {
		goto M
	}
	as = l3 + n + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bf == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	f = as
N:
	if f == 0 {
		goto O
	}
	h = v
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	switch bm - 2 {
	case 0:
		goto Q
	default:
	case 2:
		goto R
	}
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l
	m.StepsLeft = b - 1
	bt = Fn5336(m, l0, l, 519, 2, l, l, l, l, 8966147, c+80)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto h
K:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	w = 0
	m.StepsLeft = b - 1
	bc = Fn5336(m, l0, ao, 529, 2, ap, w, w, w, 8953404, c - -64)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = w
	goto b
o:
	f = 0
	goto N
q:
	goto o
M:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n+(l3+1)))))
	n = n + 1
	H = be
	goto L
O:
	k = v
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	switch bg - 2 {
	case 0:
		goto T
	default:
		goto e
	case 2:
		goto U
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ax != 0 {
		k = ax
		goto S
	}
	goto h
U:
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if x == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	switch bj - 1 {
	case 0:
		goto f
	case 1:
		goto V
	default:
		goto e
	}
T:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bh != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if I == l3 {
		goto W
	}
	if I == 0 {
		goto X
	}
	if l3 == 0 {
		goto Y
	}
	J = I
	K = l3
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if at != bi {
		goto aa
	}
	au = 1
	if at != 0 {
		J = J + au
		K = K + au
		goto Z
	}
	o = 1
i:
	if o == 0 {
		goto f
	}
	goto g
W:
	o = 1
	goto i
X:
	o = 0
	goto i
Y:
	o = 0
	goto i
aa:
	o = 0
	goto i
V:
	bk = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bk != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if L == l3 {
		goto ab
	}
	if L == 0 {
		goto ac
	}
	if l3 == 0 {
		goto ad
	}
	N = L
	O = l3
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if av != bl {
		goto af
	}
	aw = 1
	if av != 0 {
		N = N + aw
		O = O + aw
		goto ae
	}
	p = 1
j:
	if p != 0 {
		goto g
	}
	goto f
ab:
	p = 1
	goto j
ac:
	p = 0
	goto j
ad:
	p = 0
	goto j
af:
	p = 0
	goto j
d:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aK != 0 {
		h = aK
		goto P
	}
	goto h
R:
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	switch bp - 1 {
	case 0:
		goto d
	case 1:
		goto ag
	default:
		goto e
	}
Q:
	y = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if y == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if base.B2i32(y == l3)|base.B2i32(ay <= 0) != 0 {
		goto r
	}
	if y == 0 {
		goto ah
	}
	if l3 == 0 {
		goto ai
	}
	P = y
	Q = l3
	R = ay - 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aA = bn - az
	if aA != 0 {
		aB = aA
		goto ak
	}
	if R == 0 {
		goto r
	}
	S = 1
	if az != 0 {
		P = P + S
		Q = Q + S
		R = R - S
		goto aj
	}
r:
	aB = 0
ak:
	T = aB
s:
	if T != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U == f {
		goto al
	}
	if U == 0 {
		goto am
	}
	if f == 0 {
		goto an
	}
	V = U
	W = f
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aC != bo {
		goto ap
	}
	aD = 1
	if aC != 0 {
		V = V + aD
		W = W + aD
		goto ao
	}
	q = 1
k:
	if q == 0 {
		goto d
	}
	goto g
ah:
	T = -1
	goto s
ai:
	T = 1
	goto s
al:
	q = 1
	goto k
am:
	q = 0
	goto k
an:
	q = 0
	goto k
ap:
	q = 0
	goto k
ag:
	z = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if z == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if base.B2i32(z == l3)|base.B2i32(aE <= 0) != 0 {
		goto t
	}
	if z == 0 {
		goto aq
	}
	if l3 == 0 {
		goto ar
	}
	Y = z
	Z = l3
	aa = aE - 1
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aG = bq - aF
	if aG != 0 {
		aH = aG
		goto at
	}
	if aa == 0 {
		goto t
	}
	ab = 1
	if aF != 0 {
		Y = Y + ab
		Z = Z + ab
		aa = aa - ab
		goto as
	}
t:
	aH = 0
at:
	ac = aH
u:
	if ac != 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if ad == f {
		goto au
	}
	if ad == 0 {
		goto av
	}
	if f == 0 {
		goto aw
	}
	ae = ad
	af = f
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aI != bs {
		goto ay
	}
	aJ = 1
	if aI != 0 {
		ae = ae + aJ
		af = af + aJ
		goto ax
	}
	r = 1
l:
	if r != 0 {
		goto g
	}
	goto d
aq:
	ac = -1
	goto u
ar:
	ac = 1
	goto u
au:
	r = 1
	goto l
av:
	r = 0
	goto l
aw:
	r = 0
	goto l
ay:
	r = 0
	goto l
n:
	goto h
p:
	goto n
J:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(s+(l3+1)))))
	s = s + 1
	ah = bv
	goto I
G:
	m.StepsLeft = b - 1
	Fn5333(m, l0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = 0
	goto c
v:
	ak = aX + C*12
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ak
	if i == 0 {
		E = C
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if bV != 4 {
		E = C
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if aY == 0 {
		goto az
	}
	a0 = aY
aA:
	a1 = 0
	m.StepsLeft = b - 1
	a2 = Fn5054(m, a0, a1, a1)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(bZ+a3*12)+8)) = a2
	if a2 != 0 {
		E = a3
		goto m
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if b0&2 != 0 {
		goto aB
	}
	a4 = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5490(m, a4, b3, b4, 23, a4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	e = d
	goto c
A:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = aT
	aX = bE
	goto v
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aj
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	C = bU
	aX = aj
	goto v
F:
	aW = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5490(m, aW, bR, bS, 23, aW)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = d
	goto c
C:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bL&2 != 0 {
		goto aC
	}
	aV = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5490(m, aV, bO, bP, 23, aV)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = d
	goto c
B:
	ai = 10
	goto D
aC:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6019(m, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = d
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = E + 1
	e = d
	goto c
aD:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b6+b7*12)+8)) = D
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	m.StepsLeft = b - 1
	b8 = Fn5336(m, l0, i, 1, 2, a5, D, D, D, 8955630, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = ca
	goto m
az:
	m.StepsLeft = b - 1
	bW = Fn5332(m, l0, i)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if aZ == 0 {
		goto aD
	}
	a0 = aZ
	goto aA
aB:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6019(m, b1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = d
	goto c
}
func Fn5697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a4, X, Y, Z, aa, ab, ac, ad, a5, e, a6, ae, j, o, af int32
	var y, a7, z, a8, a9, ba, bb, bc, bd, be, bf, ag, ah, ai, f, aj int32
	var bg, c, bh, bi, bj, ak, A, B, d, C, al, am, D, r, bk, E int32
	var an, ao, g, F, p, G, bl, ap, H, bm, bn, bo, I, aq, ar, as int32
	var at, bp, au, bq, av, aw, ax, J, br, s, bs, K, ay, az, h, L int32
	var q, N, bt, aA, O, bu, bv, bw, P, aB, aC, aD, aE, bx, aF, by int32
	var aG, aH, aI, aJ, Q, R, aK, k, t, S, bz, bA, bB, bC, aL, l int32
	var u, bD, bE, bF, aM, aN, bG, bH, bI, aO, bJ, bK, aP, bL, bM, bN int32
	var aQ, bO, bP, bQ, bR, bS, T, bT, bU, aR, aS, i, aT, aU, v, aV int32
	var bV, bW, U, w, bX, aW, aX, aY, bY, aZ, bZ, b0, b1, V, x, a0 int32
	var W, a1, b2, b3, b4, a2, b5, b6, a3, b7, b8 int32
	n = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a4 != 0 {
		goto e
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		goto o
	}
	ad = X
p:
	a5 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	e = m.T0[a5].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if e == 0 {
		aW = n
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ae != 0 {
		goto q
	}
	f = n
	aj = 1
r:
	bg = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	c = m.T0[bg].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if c == 0 {
		U = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	bi = Fn5106(m, f)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bi
	if f == 0 {
		goto s
	}
	ak = 1
	A = n
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+A<<2)))
	d = A + 1
	if uint32(d) < uint32(f) {
		goto u
	}
v:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if R == Q {
		v = Q
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if aK == 0 {
		v = Q
		goto h
	}
	k = ak
	t = aK
	S = R
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	switch bz - 3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		i = -1
	}
d:
	aT = S + 4
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != 0 {
		k = i
		t = aU
		S = aT
		goto w
	}
	v = i
h:
	if d != f {
		ak = v
		A = d
		goto t
	}
	aV = v
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if aj == 0 {
		goto A
	}
B:
	switch aV - 1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
e:
	m.StepsLeft = b
	return
o:
	Z = X
	aa = Y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = Z + 4
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if ac != 0 {
		Z = ab
		aa = ac
		goto E
	}
	ad = ab
	goto p
i:
	if V != 0 {
		goto F
	}
G:
	b7 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto e
f:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aY == aX {
		goto H
	}
	aZ = aX
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bZ + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5490(m, aY, aZ, b0, 18, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	V = aW
	goto i
a:
	m.StepsLeft = b
	return
g:
	if l1 != 0 {
		aW = U
		goto f
	}
	w = 0
	m.StepsLeft = b - 1
	Fn5490(m, w, w, w, 18, w)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	V = U
	goto i
q:
	j = ae
	o = e
	af = n
	y = n
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	z = m.T0[a7].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	if z == 0 {
		U = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	ba = Fn5708(m, l1, j, 2)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	m.StepsLeft = b - 1
	bd = Fn5708(m, l1, j, 1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bd
	ag = y + 1
	ah = af + base.B2i32(a9 == 3)
	ai = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ai != 0 {
		j = ai
		o = o + 4
		af = ah
		y = ag
		goto J
	}
	f = ag
	aj = base.B2i32(ah == 0)
	goto r
s:
	aV = 1
	goto z
u:
	C = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = e + C<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if D == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if r == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if bk == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		goto c
	}
	an = r + 4
	ao = 0
	g = D
	F = E
	p = an
	G = base.B2i32(base.B2i32(E == ao) == ao)
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bn = Fn5709(m, bm, F)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = p + 4
	if I == 0 {
		av = g
		aw = I
		ax = aq
		goto k
	}
	ar = g
	as = I
	at = aq
N:
	g = ar
	F = as
	p = at
	G = 1
	goto j
b:
	aJ = C + 1
	if aJ != f {
		C = aJ
		goto K
	}
	goto v
c:
	J = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if J == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	s = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if s == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if bs == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K == 0 {
		goto b
	}
	ay = s + 4
	az = 0
	h = J
	L = K
	q = ay
	N = base.B2i32(base.B2i32(K == az) == az)
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bv = Fn5709(m, bu, L)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto P
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = q + 4
	if P == 0 {
		aG = h
		aH = P
		aI = aB
		goto m
	}
	aC = h
	aD = P
	aE = aB
Q:
	h = aC
	L = aD
	q = aE
	N = 1
	goto l
k:
	g = av
	F = aw
	p = ax
	G = 0
	goto j
M:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = 0
	m.StepsLeft = b - 1
	Fn5693(m, l1, bp, 1021, 8962192, au, au)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
L:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bl == 0 {
		goto c
	}
	ap = g + 4
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == 0 {
		av = ap
		aw = H
		ax = p
		goto k
	}
	ar = ap
	as = H
	at = an
	goto N
m:
	h = aG
	L = aH
	q = aI
	N = 0
	goto l
P:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = 0
	m.StepsLeft = b - 1
	Fn5693(m, l1, bx, 1001, 8962233, aF, aF)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
O:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bt == 0 {
		goto b
	}
	aA = h + 4
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if O == 0 {
		aG = aA
		aH = O
		aI = q
		goto m
	}
	aC = aA
	aD = O
	aE = ay
	goto Q
y:
	l = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u != 0 {
		goto R
	}
	if l == 0 {
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bO == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bR = Fn5116(m, aQ, 8397331, l, d)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	T = bR
n:
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+40))
	if bU != 0 {
		goto U
	}
	aR = k
V:
	if T != 0 {
		goto W
	}
	aS = aR
X:
	i = aS
	goto d
x:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bB = Fn5116(m, bA, 8419448, 0, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto Y
	}
	aL = k
Z:
	i = aL
	goto d
Y:
	aL = -1
	goto Z
R:
	if l == 0 {
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bG == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	bJ = Fn5116(m, aN, u, l, d)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto ac
	}
	aP = k
ad:
	i = aP
	goto d
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bE = Fn5116(m, bD, u, 0, d)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto ae
	}
	aM = k
af:
	i = aM
	goto d
ae:
	aM = -1
	goto af
ab:
	m.StepsLeft = b - 1
	bH = Fn5116(m, aN, u, 0, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto ag
	}
	aO = k
ah:
	i = aO
	goto d
ag:
	aO = -1
	goto ah
ac:
	aP = -1
	goto ad
S:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bM = Fn5116(m, bL, 8397331, 0, d)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	T = bM
	goto n
T:
	m.StepsLeft = b - 1
	bP = Fn5116(m, aQ, 8397331, 0, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	T = bP
	goto n
U:
	aR = 2
	goto V
W:
	aS = -1
	goto X
A:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	bW = bV | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(bW)
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	m.StepsLeft = b
	return
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	m.StepsLeft = b
	return
H:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = bY
	goto I
F:
	x = e
	a0 = V
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if W != 0 {
		goto aj
	}
ak:
	a3 = a0 - 1
	if a3 != 0 {
		x = x + 4
		a0 = a3
		goto ai
	}
	goto G
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if a1 != 0 {
		goto al
	}
	a2 = W
am:
	b5 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[b5].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ak
al:
	b2 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32))(m, a1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = b4
	goto am
}
func Fn5818(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, ao, e, c, E, ap, f, F, aq, ar, g, G, as, at, H, au int32
	var av, aw, h, I, ax, ay, i, J, az, aA, K, aB, aC, aD, aE, aF int32
	var j, L, aG, aH, k, N, aI, aJ, O, aK, P, aL, aM, aN, l, Q int32
	var aO, aP, n, R, aQ, aR, aS, aT, o, S, aU, aV, p, T, aW, aX int32
	var aY, aZ, q, U, a0, a1, r, V, a2, a3, s, W, a4, a5, a6, a7 int32
	var a8, a9, t, X, ba, bb, u, Y, bc, bd, be, bf, v, Z, bg, bh int32
	var w, aa, bi, bj, ab, x, ac, bk, bl, ad, bm, bn, bo, bp, y, ae int32
	var bq, br, z, af, bs, bt, A, ag, bu, bv, ah, bw, bx, ai, d, aj int32
	var ak, by, bz, bA, bB, bC, B, al, bD, bE, C, am, bF, bG, bH, bI int32
	var bJ, bK, an, bL int32
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if D != 0 {
		goto n
	}
o:
	m.StepsLeft = a
	return
n:
	if 0 < D {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto o
p:
	ao = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(ao+e<<2)))
	if c == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	switch E - 2 {
	case 0, 19:
		goto s
	case 1, 7, 8, 9, 10, 11, 17, 18:
		goto b
	case 2, 3:
		goto t
	case 4, 5, 6:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 20, 21, 22:
		goto A
	case 23:
		goto B
	case 24:
		goto C
	default:
	}
	switch E - 2000 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
b:
	an = e + 1
	bL = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if an < bL {
		e = an
		goto r
	}
	goto q
D:
	bJ = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bJ].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
z:
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if B == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(b, uint32(B)))
	bD = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bD].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if al == 0 {
		goto c
	}
	C = al
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = *(*int32)(unsafe.Add(b, uint32(C)))
	bF = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bF].(func(*base.Module, int32))(m, C)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if am != 0 {
		C = am
		goto F
	}
c:
	bH = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bH].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
A:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if y == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(y)))
	bq = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bq].(func(*base.Module, int32))(m, y)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	z = ae
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(z)))
	bs = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bs].(func(*base.Module, int32))(m, z)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if af != 0 {
		z = af
		goto G
	}
d:
	A = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if A != 0 {
		goto H
	}
I:
	ai = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if ai != 0 {
		goto J
	}
K:
	bB = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bB].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
s:
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if v == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(b, uint32(v)))
	bg = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bg].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if Z == 0 {
		goto e
	}
	w = Z
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(w)))
	bi = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bi].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aa != 0 {
		w = aa
		goto L
	}
e:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if ab != 0 {
		goto M
	}
N:
	ad = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if ad != 0 {
		goto O
	}
P:
	bo = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bo].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
y:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(b, uint32(t)))
	ba = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[ba].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
	u = X
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(u)))
	bc = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bc].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if Y != 0 {
		u = Y
		goto Q
	}
f:
	be = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[be].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
x:
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if q == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(b, uint32(q)))
	a0 = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[a0].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if U == 0 {
		goto g
	}
	r = U
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(r)))
	a2 = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[a2].(func(*base.Module, int32))(m, r)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if V != 0 {
		r = V
		goto R
	}
g:
	s = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if s != 0 {
		goto S
	}
T:
	a8 = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[a8].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
u:
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(b, uint32(o)))
	aU = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aU].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if S == 0 {
		goto h
	}
	p = S
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(p)))
	aW = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aW].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if T != 0 {
		p = T
		goto U
	}
h:
	aY = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aY].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
B:
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l)))
	aO = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aO].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if Q == 0 {
		goto i
	}
	n = Q
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(n)))
	aQ = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aQ].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if R != 0 {
		n = R
		goto V
	}
i:
	aS = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aS].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
v:
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if j == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(b, uint32(j)))
	aG = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aG].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if L == 0 {
		goto j
	}
	k = L
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(k)))
	aI = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aI].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if N != 0 {
		k = N
		goto W
	}
j:
	O = *(*int32)(unsafe.Add(b, uint32(c)+84))
	if O != 0 {
		goto X
	}
Y:
	P = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if P != 0 {
		goto Z
	}
aa:
	aM = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aM].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	aE = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aE].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
C:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(h)))
	ax = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[ax].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	i = I
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(i)))
	az = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[az].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if J != 0 {
		i = J
		goto ab
	}
k:
	K = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if K != 0 {
		goto ac
	}
ad:
	aC = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aC].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
w:
	f = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if f == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	aq = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[aq].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if F == 0 {
		goto l
	}
	g = F
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	as = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[as].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if G != 0 {
		g = G
		goto ae
	}
l:
	H = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if H != 0 {
		goto af
	}
ag:
	av = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[av].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = a - 1
	Fn5814(m, c)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
af:
	m.StepsLeft = a - 1
	Fn5993(m, H)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto ag
ac:
	m.StepsLeft = a - 1
	Fn5993(m, K)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto ad
X:
	m.StepsLeft = a - 1
	Fn5081(m, O)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = a - 1
	Fn5993(m, P)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto aa
S:
	W = *(*int32)(unsafe.Add(b, uint32(s)))
	if W != 0 {
		goto ah
	}
ai:
	a6 = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[a6].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto T
ah:
	a4 = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[a4].(func(*base.Module, int32))(m, W)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto ai
M:
	x = ab
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(x)))
	bk = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bk].(func(*base.Module, int32))(m, x)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ac != 0 {
		x = ac
		goto aj
	}
	goto N
O:
	bm = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bm].(func(*base.Module, int32))(m, ad)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto P
H:
	ag = *(*int32)(unsafe.Add(b, uint32(A)+16))
	if ag != 0 {
		goto ak
	}
	ah = A
al:
	bw = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bw].(func(*base.Module, int32))(m, ah)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto I
ak:
	m.StepsLeft = a - 1
	Fn5655(m, ag)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, uint32(c)+24))
	ah = bv
	goto al
J:
	d = ai
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d)))
	ak = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if ak != 0 {
		goto an
	}
m:
	bz = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	m.T0[bz].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aj != 0 {
		d = aj
		goto am
	}
	goto K
an:
	m.StepsLeft = a - 1
	Fn5655(m, ak)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn5896(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ax, w, ay, f, x, az, y, j, z, aA, aB, A, aC, B, k int32
	var C, aD, D, aE, aF, aG, aH, aI, E, aJ, aK, F, aL, aM, G, aN int32
	var H, l, I, aO, J, K, aP, aQ, aR, L, aS, aT, N, aU, aV, O int32
	var g, P, Q, aW, aX, R, aY, aZ, a0, S, n, T, a1, c, a2, U int32
	var a3, a4, V, a5, a6, a7, W, a8, a9, X, ba, Y, bb, bc, bd, Z int32
	var o, aa, be, ab, bf, ac, bg, p, ad, bh, bi, bj, bk, bl, bm, ae int32
	var bn, bo, af, q, ag, d, ah, ai, aj, ak, r, al, am, bp, an, bq int32
	var br, bs, s, ao, bt, ap, bu, bv, h, bw, bx, aq, t, ar, as, by int32
	var at, bz, bA, bB, bC, bD, au, u, bE, i, av, bF, bG, bH, bI, aw int32
	var bJ, bK, bL int32
	var e int64
	v = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ax == v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5815(m, w)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
c:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if x != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if y != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if A != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if G != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if O != 0 {
		goto p
	}
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if S != 0 {
		goto r
	}
s:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bc == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bd <= 0 {
		goto b
	}
	Z = 0
	o = Z
	aa = Z
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ab = *(*int32)(unsafe.Add(a, uint32(be+o)))
	if ab == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5823(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ac = aa + 1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ac < bg {
		o = o + 4
		aa = ac
		goto t
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if ad != 0 {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn5507(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bl = Fn5505(m)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bl
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ae != 0 {
		goto w
	}
x:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if af != 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn5993(m, x)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto i
j:
	j = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if z != 0 {
		j = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	goto k
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 0 < aC {
		goto B
	}
	F = A
C:
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto m
B:
	B = 0
	k = B
	C = B
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	D = *(*int32)(unsafe.Add(a, uint32(aD+k)))
	aE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	E = C + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if E < aJ {
		k = k + 4
		C = E
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	F = aK
	goto C
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 0 < aN {
		goto E
	}
	N = G
F:
	aU = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = 0
	goto o
E:
	H = 0
	l = H
	I = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	J = *(*int32)(unsafe.Add(a, uint32(aO+l)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 0 {
		goto H
	}
I:
	aQ = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	L = I + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if L < aS {
		l = l + 4
		I = L
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	N = aT
	goto F
H:
	m.StepsLeft = b - 1
	Fn5993(m, K)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto I
p:
	g = O
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q != 0 {
		goto K
	}
L:
	R = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if R != 0 {
		goto M
	}
N:
	aZ = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if P != 0 {
		g = P
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto q
K:
	aW = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn5656(m, R)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto N
r:
	if 0 < S {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	goto s
O:
	n = 0
	T = v
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	c = *(*int32)(unsafe.Add(a, uint32(a1+n)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if a2&1 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != 0 {
		goto R
	}
S:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if V == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
d:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if a7&2 == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if W == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	Y = T + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if Y < bb {
		n = n + 4
		T = Y
		goto Q
	}
	goto P
R:
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn5993(m, X)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto U
u:
	bh = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto v
w:
	bn = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto x
y:
	q = af
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = q
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ai != 0 {
		goto X
	}
Y:
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if h != 0 {
		goto Z
	}
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aw != 0 {
		goto ab
	}
f:
	bK = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if ah != 0 {
		d = ah
		goto W
	}
	if ag != 0 {
		q = ag
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto z
X:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 < aj {
		goto ac
	}
	ap = ai
ad:
	bu = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[bu].(func(*base.Module, int32))(m, ap)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto Y
ac:
	ak = 0
	r = ak
	al = ak
	am = aj
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(bp+r)))
	if an != 0 {
		goto af
	}
	s = am
ag:
	ao = al + 1
	if ao < s {
		r = r + 4
		al = ao
		am = s
		goto ae
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ap = bt
	goto ad
af:
	bq = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[bq].(func(*base.Module, int32))(m, an)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	s = bs
	goto ag
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bw != 24 {
		i = h
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bx <= 0 {
		i = h
		goto g
	}
	aq = 0
	t = aq
	ar = h
	as = aq
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(by+t)))
	bz = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bA = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32))(m, bz)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, at)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	au = as + 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if au < bE {
		t = t + 4
		ar = u
		as = au
		goto ah
	}
	i = u
g:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if av != 0 {
		goto ai
	}
aj:
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto aa
ai:
	bF = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32))(m, av)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto aj
ab:
	m.StepsLeft = b - 1
	Fn5108(m, aw, 2981)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aF, e, aG, aH, j, aI, S, t, aJ, aK, T, aL, aM, aN, aO int32
	var U, aP, aQ, u, k, v, aR, aS, aT, V, w, aU, aV, aW, aX, aY int32
	var W, x, f, d, X, Y, G, Z, l, aa, n, ab, y, ac, aZ, ad int32
	var a0, z, A, a1, ae, B, af, ag, H, a2, ah, ai, a3, a4, a5, aj int32
	var I, a6, a7, a8, a9, ak, ba, h, J, bb, g, bc, al, K, bd, C int32
	var L, be, N, am, bf, an, ao, bg, ap, aq, O, ar, bh, as, bi, o int32
	var at, bj, au, bk, bl, bm, D, av, aw, bn, ax, ay, P, az, bo, p int32
	var E, aA, bp, q, i, Q, bq, F, R, br, bs, aB, bt, bu, aC, bv int32
	var bw, r, aD, bx, by, aE, bz, bA, c int32
	var bB int64
	_ = a1
	s = 0
	aF = m.G0
	e = aF - 32
	m.G0 = e
	if l1 == s {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if aG != aH {
		goto f
	}
	c = s
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if j <= aI {
		goto m
	}
n:
	if l1 != 0 {
		goto o
	}
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == 2147483647 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+v*20)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aS == aT {
		goto q
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if aV&32 == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+v<<3)+4))
	if aW != aY {
		goto c
	}
	c = 0
	goto a
g:
	m.StepsLeft = b - 1
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	c = -1
	goto a
d:
	m.StepsLeft = b - 1
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	goto g
m:
	if j <= 0 {
		goto r
	}
	if 89478485 < uint32(j) {
		goto d
	}
	S = 1
	t = int32(uint32(j+S)>>(uint(S)%32)) + j
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aK = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	T = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, aJ, t<<3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if T == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = T
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	U = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, aN, t*20)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if U == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = t
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U
	goto n
r:
	t = 16
	goto s
b:
	m.StepsLeft = b
	return 0
e:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	F = bq + i<<3
	if l1 == 0 {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	aC = bu + i*20
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = aC
	aD = bw
u:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Q
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = by
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = i + aE
	c = aE
	goto a
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = x & (d - 1)
	G = X + Y<<3
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if Z != 0 {
		goto w
	}
	ag = G
	H = s
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = 1
	if uint32(int32(uint32(d)>>(uint(ah)%32))) < uint32(a2+ah) {
		goto y
	}
	if H != 0 {
		goto z
	}
	ai = ag
A:
	p = f
	E = ai
i:
	*(*int32)(unsafe.Add(a, uint32(E))) = x
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aA
	bp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bp + 1
	q = p
	i = aA
	Q = 2147483647
	goto e
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u != 0 {
		goto v
	}
	goto p
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = W
	q = k
	i = W
	Q = v
	goto e
q:
	if l3 != 0 {
		goto B
	}
	V = 8480841
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	w = 0
	m.StepsLeft = b - 1
	Fn6021(m, l0, 1, 42, 3, V, w, w, w, 8966815, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	c = w
	goto a
B:
	c = 0
	goto a
h:
	if d != 0 {
		goto C
	}
	h = 16
D:
	J = h << 3
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	g = m.T0[bb].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if g == 0 {
		goto g
	}
	if J != 0 {
		goto E
	}
F:
	al = h - 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bd != 0 {
		goto G
	}
	au = K
H:
	bk = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bl = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, bk)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	av = al & x
	aw = g + av<<3
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bn == 0 {
		p = D
		E = aw
		goto i
	}
	ax = av
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = ax + 1
	if ay != h {
		goto J
	}
	P = 0
K:
	az = g + P<<3
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if bo != 0 {
		ax = P
		goto I
	}
	p = D
	E = az
	goto i
y:
	if 0 <= d {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	c = -1
	goto a
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+y*20)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a4 == a5 {
		goto M
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if a7&32 == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if a8 != a9 {
		goto j
	}
	c = 0
	goto a
w:
	l = G
	aa = Y
	n = s
	ab = Z
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if y == 2147483647 {
		goto O
	}
	if ab != x {
		z = n
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ad = aZ + y<<3
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a0 == u {
		goto L
	}
	z = n
k:
	A = aa + 1
	a1 = base.B2i32(A == d)
	if A == d {
		goto P
	}
	ae = A
Q:
	if A == d {
		goto R
	}
	B = l + 8
S:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if af != 0 {
		l = B
		aa = ae
		n = z
		ab = af
		goto N
	}
	ag = B
	H = z
	goto x
O:
	if n != 0 {
		goto T
	}
	ac = l
U:
	z = ac
	goto k
T:
	ac = n
	goto U
P:
	ae = 0
	goto Q
R:
	B = X
	goto S
z:
	ai = H
	goto A
M:
	if l3 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	aj = 8480841
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aj
	I = 0
	m.StepsLeft = b - 1
	Fn6021(m, l0, 1, 42, 3, aj, u, I, I, 8966758, e+16)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	c = I
	goto a
V:
	c = 0
	goto a
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ak
	q = f
	i = ak
	Q = y
	goto e
C:
	h = d << 1
	goto D
E:
	base.MemoryFill(m, g, int32(0), J)
	goto F
G:
	C = K
	L = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)+12))
	N = be + L<<3
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if am == 0 {
		o = C
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bf == 2147483647 {
		o = C
		goto l
	}
	an = am & al
	ao = g + an<<3
	bg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bg != 0 {
		goto X
	}
	as = ao
Y:
	bB = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(as))) = bB
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	o = bi
l:
	at = L + 1
	bj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(at) < uint32(bj) {
		C = o
		L = at
		goto W
	}
	au = o
	goto H
X:
	ap = an
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = ap + 1
	if aq != h {
		goto aa
	}
	O = 0
ab:
	ar = g + O<<3
	bh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bh != 0 {
		ap = O
		goto Z
	}
	as = ar
	goto Y
aa:
	O = aq
	goto ab
J:
	P = ay
	goto K
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	br = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = bs + i*20
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	r = aB
	aD = R
	goto u
}
func Fn6145(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, cs, aD, bo, ct, bp, aE, W, bq, X, cu, cv, aF, Y, cw, e int32
	var f, c, Z, cx, aa, aG, ab, cy, ac, aH, ad, cz, br, ae, aI, af int32
	var cA, bs, k, l, A, cB, ag, aJ, cC, bt, bu, bv, bw, aK, bx, aL int32
	var s, t, ah, by, cD, bz, bA, aM, ai, cE, aj, aN, ak, cF, al, aO int32
	var am, cG, bB, an, aP, ao, cH, bC, n, o, B, cI, ap, aQ, cJ, bD int32
	var bE, bF, bG, aR, bH, aS, u, v, aq, bI, cK, bJ, bK, bL, bM, bN int32
	var aT, C, aU, D, aV, bO, cL, cM, aW, bP, bQ, bR, aX, aY, cN, cO int32
	var cP, aZ, p, a0, a1, bS, bT, g, d, a2, bU, a3, bV, E, ar, as int32
	var cQ, cR, bW, a4, at, bX, bY, F, bZ, b0, b1, a5, a6, au, av, cS int32
	var b2, b3, a7, a8, aw, b4, b5, G, b6, b7, b8, a9, ax, H, ba, b9 int32
	var w, I, cT, J, ca, x, cU, cV, cb, bb, K, ay, cW, cc, q, cX int32
	var cd, bc, L, h, bd, N, ce, cf, az, cY, cg, cZ, c0, ch, ci, O int32
	var c1, y, c2, aA, P, j, c3, be, c4, cj, z, ck, bf, cl, c5, Q int32
	var bg, r, cm, cn, bh, R, bi, S, bj, co, c6, c7, bk, cp, cq, cr int32
	var bl, bm, c8, c9, da, aB, bn, db, aC, T, dc, U, V int32
	i = 0
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cs != 7 {
		V = i
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	bo = *(*int32)(unsafe.Add(b, uint32(aD)+8))
	ct = *(*int32)(unsafe.Add(b, uint32(aD)+16))
	bp = *(*int32)(unsafe.Add(b, uint32(aD)+20))
	aE = bp
	W = ct + bp*(bo<<1&8^24)
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aE == 0 {
		V = i
		goto a
	}
	if bo&4 != 0 {
		goto E
	}
	X = W - 24
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(W-16))))
	if cu != 12 {
		goto F
	}
	cv = *(*int32)(unsafe.Add(b, uint32(X)))
	aF = X
	Y = cv
o:
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+8)))
	if cw != 6 {
		goto h
	}
	e = *(*int32)(unsafe.Add(b, uint32(Y)))
	f = e + 16
	c = *(*int32)(unsafe.Add(b, uint32(e)+12))
	Z = 0
	if base.B2i32(f&3 == Z)|base.B2i32(c == Z) == Z {
		goto G
	}
	k = f
	l = c
	A = base.B2i32(c != Z)
e:
	if A == 0 {
		goto p
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(58 == cB)|base.B2i32(uint32(l) < 4) == 0 {
		goto H
	}
	bx = k
	aL = l
I:
	if aL == 0 {
		goto p
	}
	s = bx
	t = aL
b:
	ah = s
	by = t
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if 58 == cD {
		goto K
	}
	bz = 1
	bA = by - bz
	if bA != 0 {
		ah = ah + bz
		by = bA
		goto J
	}
p:
	aM = 0
L:
	if aM == 0 {
		V = i
		goto a
	}
	ai = 0
	if base.B2i32(f&3 == ai)|base.B2i32(c == ai) == ai {
		goto M
	}
	n = f
	o = c
	B = base.B2i32(c != ai)
f:
	if B == 0 {
		goto q
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(32 == cI)|base.B2i32(uint32(o) < 4) == 0 {
		goto N
	}
	bH = n
	aS = o
O:
	if aS == 0 {
		goto q
	}
	u = bH
	v = aS
c:
	aq = u
	bI = v
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if 32 == cK {
		goto Q
	}
	bJ = 1
	bK = bI - bJ
	if bK != 0 {
		aq = aq + bJ
		bI = bK
		goto P
	}
q:
	bL = 0
R:
	if uint32(bL) < uint32(aM) {
		V = i
		goto a
	}
	if uint32(c) < 13 {
		goto h
	}
	bM = 8848108
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bN != 0 {
		goto S
	}
	bR = bM
T:
	aX = bR
	aY = 0
r:
	m.StepsLeft = a - 1
	cN = Fn17569(m, aY)
	b = m.M
	a = m.StepsLeft
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	m.StepsLeft = a - 1
	cP = Fn17569(m, cO)
	b = m.M
	a = m.StepsLeft
	if cN-cP != 0 {
		goto h
	}
	aZ = c + f
	p = e + 29
	a0 = e + 30
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aZ) <= uint32(p) {
		goto s
	}
	a1 = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	switch a1 - 10 {
	case 0, 3:
		bS = 1
		goto V
	default:
	}
	bS = base.B2i32(a1 == 9) | base.B2i32(a1 == 32)
V:
	if bS == 0 {
		goto s
	}
	bT = 1
	p = p + bT
	a0 = a0 + bT
	goto U
a:
	m.StepsLeft = a
	return V
h:
	aE = aE - 1
	W = aF
	goto D
E:
	bq = W - 16
	aF = bq
	Y = bq
	goto o
F:
	aF = X
	Y = X
	goto o
G:
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if cx == 58 {
		goto W
	}
	aa = c - 1
	aG = 0
	ab = e + 17
	if base.B2i32(ab&3 == aG)|base.B2i32(aa == aG) != 0 {
		k = ab
		l = aa
		A = base.B2i32(aa != aG)
		goto e
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cy == 58 {
		s = ab
		t = aa
		goto b
	}
	ac = c - 2
	aH = 0
	ad = e + 18
	if base.B2i32(ad&3 == aH)|base.B2i32(ac == aH) != 0 {
		k = ad
		l = ac
		A = base.B2i32(ac != aH)
		goto e
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cz == 58 {
		s = ad
		t = ac
		goto b
	}
	br = 3
	ae = c - br
	aI = 0
	af = e + 19
	if base.B2i32(af&br == aI)|base.B2i32(ae == aI) != 0 {
		k = af
		l = ae
		A = base.B2i32(ae != aI)
		goto e
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if cA == 58 {
		s = af
		t = ae
		goto b
	}
	bs = c - 4
	k = e + 20
	l = bs
	A = base.B2i32(bs != 0)
	goto e
W:
	s = f
	t = c
	goto b
H:
	ag = k
	aJ = l
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cC = *(*int32)(unsafe.Add(b, uint32(ag)))
	bt = cC ^ 976894522
	bu = -2139062144
	if (16843008-bt|bt)&bu != bu {
		s = ag
		t = aJ
		goto b
	}
	bv = 4
	bw = ag + bv
	aK = aJ - bv
	if 3 < uint32(aK) {
		ag = bw
		aJ = aK
		goto X
	}
	bx = bw
	aL = aK
	goto I
K:
	aM = ah
	goto L
M:
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if cE == 32 {
		goto Y
	}
	aj = c - 1
	aN = 0
	ak = e + 17
	if base.B2i32(ak&3 == aN)|base.B2i32(aj == aN) != 0 {
		n = ak
		o = aj
		B = base.B2i32(aj != aN)
		goto f
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if cF == 32 {
		u = ak
		v = aj
		goto c
	}
	al = c - 2
	aO = 0
	am = e + 18
	if base.B2i32(am&3 == aO)|base.B2i32(al == aO) != 0 {
		n = am
		o = al
		B = base.B2i32(al != aO)
		goto f
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if cG == 32 {
		u = am
		v = al
		goto c
	}
	bB = 3
	an = c - bB
	aP = 0
	ao = e + 19
	if base.B2i32(ao&bB == aP)|base.B2i32(an == aP) != 0 {
		n = ao
		o = an
		B = base.B2i32(an != aP)
		goto f
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if cH == 32 {
		u = ao
		v = an
		goto c
	}
	bC = c - 4
	n = e + 20
	o = bC
	B = base.B2i32(bC != 0)
	goto f
Y:
	u = f
	v = c
	goto c
N:
	ap = n
	aQ = o
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(ap)))
	bD = cJ ^ 538976288
	bE = -2139062144
	if (16843008-bD|bD)&bE != bE {
		u = ap
		v = aQ
		goto c
	}
	bF = 4
	bG = ap + bF
	aR = aQ - bF
	if 3 < uint32(aR) {
		ap = bG
		aQ = aR
		goto Z
	}
	bH = bG
	aS = aR
	goto O
Q:
	bL = aq
	goto R
S:
	aT = e + 17
	C = bM
	aU = 12
	D = bN
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bO = 0
	if base.B2i32(aV == bO)|base.B2i32(aU == bO) != 0 {
		aX = C
		aY = D
		goto r
	}
	if D != aV {
		goto ab
	}
ac:
	aW = 1
	bP = C + aW
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if bQ != 0 {
		aT = aT + aW
		C = bP
		aU = aU - aW
		D = bQ
		goto aa
	}
	bR = bP
	goto T
ab:
	m.StepsLeft = a - 1
	cL = Fn17569(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cM = Fn17569(m, aV)
	b = m.M
	a = m.StepsLeft
	if cL != cM {
		aX = C
		aY = D
		goto r
	}
	goto ac
ad:
	g = aZ
	d = aZ
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(p) {
		goto af
	}
	a2 = 1
	bU = d - a2
	a3 = int32(*(*int8)(unsafe.Add(b, uint32(bU))))
	switch a3 - 10 {
	case 0, 3:
		bV = a2
		goto ag
	default:
	}
	bV = base.B2i32(a3 == 9) | base.B2i32(a3 == 32)
ag:
	if bV != 0 {
		g = g - a2
		d = bU
		goto ae
	}
af:
	E = 0
	ar = a0
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = E + p
	cQ = base.B2i32(uint32(d) <= uint32(as))
	if uint32(d) <= uint32(as) {
		goto t
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if cR == 47 {
		goto t
	}
	bW = 1
	E = E + bW
	ar = ar + bW
	goto ah
s:
	goto ad
ai:
	if E == 0 {
		goto aj
	}
	a4 = p
	at = E
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = 0
	bY = base.B2i32(at != bX)
	if at == bX {
		a5 = bY
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	bZ = F - 33
	if int32(1)<<(uint(bZ)%32)&13949 != 0 {
		goto al
	}
	b0 = 0
am:
	if b0|base.B2i32(uint32(F-94) < 3) != 0 {
		goto j
	}
	switch F - 124 {
	case 0, 2:
		goto j
	default:
	}
	if uint32((F-48)&255) < 10 {
		goto j
	}
	if 25 < uint32((F&223-65)&255) {
		a5 = bY
		goto i
	}
j:
	b1 = 1
	a4 = a4 + b1
	at = at - b1
	goto ak
t:
	goto ai
d:
	V = U
	goto a
an:
	if a5|cQ != 0 {
		U = i
		goto d
	}
	a6 = as + 1
	au = ar
	av = a6
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(av) {
		goto u
	}
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if cS == 59 {
		goto u
	}
	b2 = 1
	au = au + b2
	av = av + b2
	goto ao
i:
	goto an
aj:
	a5 = 1
	goto i
al:
	b0 = base.B2i32(uint32(bZ) <= 13)
	goto am
ap:
	if uint32(g) < uint32(au) {
		goto aq
	}
	b3 = au
ar:
	a7 = b3 - ar
	if a7 == 0 {
		goto as
	}
	a8 = a6
	aw = a7
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b4 = 0
	b5 = base.B2i32(aw != b4)
	if aw == b4 {
		a9 = b5
		goto k
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	b6 = G - 33
	if int32(1)<<(uint(b6)%32)&13949 != 0 {
		goto au
	}
	b7 = 0
av:
	if b7|base.B2i32(uint32(G-94) < 3) != 0 {
		goto l
	}
	switch G - 124 {
	case 0, 2:
		goto l
	default:
	}
	if uint32((G-48)&255) < 10 {
		goto l
	}
	if 25 < uint32((G&223-65)&255) {
		a9 = b5
		goto k
	}
l:
	b8 = 1
	a8 = a8 + b8
	aw = aw - b8
	goto at
u:
	goto ap
aq:
	b3 = g
	goto ar
aw:
	if a9 != 0 {
		U = i
		goto d
	}
	ax = a7 + a6
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(ax) {
		U = i
		goto d
	}
	H = ax + 1
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(H) {
		goto ay
	}
	ba = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	switch ba - 10 {
	case 0, 3:
		b9 = 1
		goto az
	default:
	}
	b9 = base.B2i32(ba == 9) | base.B2i32(ba == 32)
az:
	if b9 == 0 {
		w = H
		goto w
	}
	H = H + 1
	goto ax
k:
	goto aw
as:
	a9 = 1
	goto k
au:
	b7 = base.B2i32(uint32(b6) <= 13)
	goto av
aA:
	I = w
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(I) {
		goto aC
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	switch cT - 59 {
	case 0, 2:
		J = I
		goto x
	default:
	}
	I = I + 1
	goto aB
w:
	goto aA
ay:
	w = g
	goto w
aD:
	ca = J - w
	x = w + ca
	if uint32(d) <= uint32(x) {
		U = i
		goto d
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if cU == 59 {
		ax = x
		goto v
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(x)+1)))
	if cV != 34 {
		goto aE
	}
	m.StepsLeft = a - 1
	q = Fn4984(m, (J^-1+g)&-8+24)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(q))) = 94489280513
	cd = q + 16
	bc = x
	L = 0
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = h + bc
	N = bd + 2
	if uint32(d) <= uint32(N) {
		goto y
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if base.B2i32(ce == 34)|base.B2i32(ce == 92) != 0 {
		goto y
	}
	h = h + 1
	goto aG
x:
	goto aD
aC:
	J = g
	goto x
g:
	*(*int32)(unsafe.Add(b, uint32(T))) = 0
	m.StepsLeft = a - 1
	Fn4936(m, T)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto m
	}
	ax = aC
	goto v
aH:
	db = 0
	*(*uint8)(unsafe.Add(b, uint32(be))) = uint8(db)
	aC = aA
	T = j
	goto g
n:
	if ca != 7 {
		aC = Q
		T = r
		goto g
	}
	cm = 8448059
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if cn != 0 {
		goto aI
	}
	cr = cm
aJ:
	bl = cr
	bm = 0
z:
	m.StepsLeft = a - 1
	c8 = Fn17569(m, bm)
	b = m.M
	a = m.StepsLeft
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	m.StepsLeft = a - 1
	da = Fn17569(m, c9)
	b = m.M
	a = m.StepsLeft
	if c8-da != 0 {
		aC = Q
		T = r
		goto g
	}
	aB = 0
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aB == bg {
		goto aL
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(aB+r+16))))
	if base.B2i32(bn != 9)&(base.B2i32(bn == 127)|base.B2i32(uint32(bn) < 32)) != 0 {
		aC = Q
		T = r
		goto g
	}
	aB = aB + 1
	goto aK
A:
	P = aA - bb
	m.StepsLeft = a - 1
	j = Fn4984(m, P&-8+24)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = P
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(j))) = 94489280513
	be = j + 16
	if P != 0 {
		goto aM
	}
aN:
	c4 = 0
	*(*uint8)(unsafe.Add(b, uint32(P+be))) = uint8(c4)
	if uint32(g) < uint32(ay) {
		goto aO
	}
	cj = ay
aP:
	z = cj - J - 2
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == -1 {
		goto aH
	}
	ck = z + j
	bf = int32(*(*int8)(unsafe.Add(b, uint32(ck+16))))
	switch bf - 10 {
	case 0, 3:
		cl = 1
		goto aR
	default:
	}
	cl = base.B2i32(bf == 9) | base.B2i32(bf == 32)
aR:
	if cl != 0 {
		goto aS
	}
	c5 = 0
	*(*uint8)(unsafe.Add(b, uint32(ck+17))) = uint8(c5)
	Q = aA
	bg = z + 1
	r = j
	goto n
aE:
	cb = 1
	bb = x + cb
	K = bb
	ay = J + cb
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(K) {
		goto aU
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if cW == 59 {
		aA = K
		goto A
	}
	cc = 1
	K = K + cc
	ay = ay + cc
	goto aT
aU:
	aA = g
	goto A
m:
	m.StepsLeft = a
	return 0
B:
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = O
	c1 = 0
	*(*uint8)(unsafe.Add(b, uint32(O+cd))) = uint8(c1)
	y = ci
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= uint32(y) {
		Q = y
		bg = O
		r = q
		goto n
	}
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if c2 == 59 {
		Q = y
		bg = O
		r = q
		goto n
	}
	y = y + 1
	goto aV
aW:
	ci = ch
	O = h + L
	goto B
aX:
	cf = L + cd
	if h != 0 {
		goto aY
	}
aZ:
	if uint32(d) <= uint32(N) {
		goto a0
	}
	az = bd + 3
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if cY != 92 {
		ch = az
		goto C
	}
	if uint32(d) <= uint32(az) {
		goto a1
	}
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	*(*uint8)(unsafe.Add(b, uint32(h+cf))) = uint8(c0)
	bc = N
	L = h + L + 1
	goto aF
y:
	goto aX
aY:
	base.MemoryCopy(m, cf, bc+2, h)
	goto aZ
C:
	goto aW
a0:
	ch = bd + 2
	goto C
a1:
	cg = h + L
	cZ = 92
	*(*uint8)(unsafe.Add(b, uint32(q+cg+16))) = uint8(cZ)
	ci = az
	O = cg + 1
	goto B
aM:
	base.MemoryCopy(m, be, bb, P)
	goto aN
aO:
	cj = g
	goto aP
aS:
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = z
	z = z - 1
	goto aQ
aI:
	bh = w + 1
	R = cm
	bi = 6
	S = cn
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	co = 0
	if base.B2i32(bj == co)|base.B2i32(bi == co) != 0 {
		bl = R
		bm = S
		goto z
	}
	if S != bj {
		goto a3
	}
a4:
	bk = 1
	cp = R + bk
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	if cq != 0 {
		bh = bh + bk
		R = cp
		bi = bi - bk
		S = cq
		goto a2
	}
	cr = cp
	goto aJ
a3:
	m.StepsLeft = a - 1
	c6 = Fn17569(m, S)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c7 = Fn17569(m, bj)
	b = m.M
	a = m.StepsLeft
	if c6 != c7 {
		bl = R
		bm = S
		goto z
	}
	goto a4
aL:
	U = r
	goto d
}
func Fn6430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, d6, d7, d8, bI, d9, ea, eb, ec, ed, ee, bJ, ef, F, eg, eh int32
	var ei, s, G, ej, d, ek, e, el, em, en, av, t, aw, bK, bL, ax int32
	var bM, ay, az, bN, aA, aB, bO, aC, aD, bP, bQ, bR, bS, aE, u, bT int32
	var bU, v, bV, bW, bX, bY, bZ, b0, aF, b1, b2, b3, eo, ep, eq, c int32
	var H, aG, er, es, b4, et, aH, eu, b5, b6, h, w, ev, ew, b7, ex int32
	var ey, x, ez, eA, b8, b9, ca, cb, g, aI, cc, cd, ce, cf, aJ, y int32
	var cg, I, J, i, ch, ci, j, k, cj, K, ck, cl, cm, cn, co, L int32
	var aK, aL, aM, N, cp, aN, aO, cq, O, cr, P, Q, aP, cs, ct, cu int32
	var cv, aQ, f, aR, l, n, o, cw, aS, cx, cy, cz, cA, cB, cC, aT int32
	var aU, cD, aV, cE, aW, cF, aX, cG, aY, cH, aZ, a0, cI, cJ, cK, R int32
	var S, T, U, z, V, cL, cM, cN, a1, cO, cP, cQ, a2, cR, W, X int32
	var Y, a3, cS, cT, cU, cV, a4, cW, cX, cY, cZ, c0, a5, c1, a6, a7 int32
	var Z, aa, A, c2, ab, c3, ac, ad, eB, a8, eC, c4, eD, c5, eE, a9 int32
	var c6, c7, ba, bb, c8, eF, c9, da, db, p, q, r, dc, B, bc, bd int32
	var be, dd, de, df, ae, bf, bg, bh, bi, C, dg, af, bj, dh, di, D int32
	var ag, ah, ai, aj, bk, bl, dj, dk, eG, dl, dm, dn, eH, eI, bm, do int32
	var eJ, dp, bn, eK, ak, bo, al, bp, dq, bq, dr, eL, eM, br, bs, ds int32
	var bt, eN, eO, bu, eP, eQ, dt, du, am, eR, an, bv, eS, dv, bw, dw int32
	var ao, eT, ap, bx, eU, dx, by, dy int32
	var eV, bz, eW, bA, dz, dA, dB, dC, aq, dD, eX, dE, eY, ar, dF, eZ int64
	var dG, e0, dH, bB, dI, E, dJ, e1, dK, bC, dL, e2, dM, e3, as, dN int64
	var e4, dO, e5, dP, dQ, bD, dR, dS, e6, e7, dT, e8, e9, at, dU, fa int64
	var fb, dV, fc, fd, dW, bE, dX, dY, fe, ff, dZ, bF, d0, fg, fh, d1 int64
	var fi, fj, au, d2, fk, fl, d3, fm, fn, d4, d5, bG int64
	bH = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d6 == bH {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l3)))
	eb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(ea+eb<<2-4)))
	if ec == 0 {
		goto n
	}
	F = 0
	m.StepsLeft = b - 1
	Fn6402(m, l4)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if l0 == 0 {
		goto o
	}
	s = l0
p:
	m.StepsLeft = b - 1
	G = Fn6404(m, l4)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6404(m, l4)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6404(m, l4)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	em = Fn6471(m, e, l3)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t<<2-4)))
	bK = 0
	bL = 16
	ax = int32(uint32(aw) >> (uint(bL) % 32))
	if ax != 0 {
		goto q
	}
	bM = bK
r:
	if ax != 0 {
		goto s
	}
	ay = aw
t:
	az = int32(uint32(ay) >> 8)
	if az != 0 {
		goto u
	}
	bN = 0
v:
	if az != 0 {
		goto w
	}
	aA = ay
x:
	aB = int32(uint32(aA) >> 4)
	if aB != 0 {
		goto y
	}
	bO = 0
z:
	if aB != 0 {
		goto A
	}
	aC = aA
B:
	aD = int32(uint32(aC) >> 2)
	if aD != 0 {
		goto C
	}
	bP = 0
D:
	if aD != 0 {
		goto E
	}
	bQ = aC
F:
	bR = base.B2i32(aw != bK) | bM | bN | bO | bP + base.B2i32(1 < uint32(bQ))
	bS = 32
	aE = base.I32_rem_s(bR, bS)
	u = bS - bR
	if t <= 0 {
		goto d
	}
	if t != 1 {
		goto G
	}
	b1 = F
	b2 = F
H:
	b3 = av + b1<<2
	eo = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = int32(int64(eo<<(uint(u)%32)) | int64(b2))
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	ep = Fn6427(m, d, l2, u)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c < H {
		goto I
	}
	aG = c + 1
	m.StepsLeft = b - 1
	er = Fn6472(m, d, aG)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		goto b
	}
	b4 = (c-H)<<2 + 4
	if b4 != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	aH = aG
L:
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = eu + c<<2
	if c != 1 {
		goto M
	}
	bz = 0
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(b5-4)))
	w = aH - c
	m.StepsLeft = b - 1
	ev = Fn6472(m, s, w)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b7 ^ ex
	ey = *(*int32)(unsafe.Add(a, uint32(s)))
	x = c + 1
	m.StepsLeft = b - 1
	ez = Fn6472(m, G, x)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		goto b
	}
	if 0 < w {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b7
	dn = 1
	if l1 == 0 {
		bm = dn
		goto e
	}
	m.StepsLeft = b - 1
	eH = Fn6429(m, l1, d, u)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH != 0 {
		bm = dn
		goto e
	}
b:
	bm = 0
e:
	if l4 != 0 {
		goto Q
	}
f:
	if bm == 0 {
		goto R
	}
	if l0 != 0 {
		goto S
	}
T:
	if l1 != 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return 1
m:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8415102)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bI = 0
	m.StepsLeft = b - 1
	Fn11704(m, 3, 103, bI, bI)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8415102)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bJ = 0
	m.StepsLeft = b - 1
	Fn11704(m, 3, 107, bJ, bJ)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	eh = Fn6404(m, l4)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	s = eh
	goto p
q:
	bM = bL
	goto r
s:
	ay = ax
	goto t
u:
	bN = 8
	goto v
w:
	aA = az
	goto x
y:
	bO = 4
	goto z
A:
	aC = aB
	goto B
C:
	bP = 2
	goto D
E:
	bQ = aD
	goto F
G:
	bT = 0 - aE
	bU = int32(uint32(bT)>>8) | bT
	v = av
	bV = F
	bW = F
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = int32(int64(bW) | int64(bX<<(uint(u)%32)))
	bY = v + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = int32(int64(int32(uint32(bX)>>(uint(aE)%32))&bU) | int64(bZ<<(uint(u)%32)))
	b0 = int32(uint32(bZ)>>(uint(aE)%32)) & bU
	aF = bV + 2
	if t&2147483646 != aF {
		v = v + 8
		bV = aF
		bW = b0
		goto W
	}
	if t&1 == 0 {
		goto d
	}
	b1 = aF
	b2 = b0
	goto H
I:
	aH = H
	goto L
J:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, et+H<<2, int32(0), b4)
	goto K
M:
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(b5-8))))
	bz = eV
	goto N
O:
	b8 = 2
	b9 = 4
	ca = w << (uint(b8) % 32)
	cb = c & 3
	g = b6 + aH<<(uint(b8)%32) - b9
	aI = b6 + ca
	cc = ca + ey
	cd = bH
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = g - 4
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if cf == h {
		i = -1
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if g == aI {
		goto Y
	}
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(g-8))))
	bA = eW
Z:
	m.StepsLeft = b - 1
	y = Fn6408(m, cf, aJ, h)
	a = m.M
	b = m.StepsLeft
	dz = bz * base.I64_extend_i32_u(y)
	if uint64(dz) <= uint64(base.I64_extend_i32_u(aJ-y*h)<<32|bA) {
		i = y
		goto c
	}
	cg = 1
	I = aJ + h*(cg-y)
	J = y - cg
	dA = dz
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) < uint32(h) {
		i = J
		goto c
	}
	dB = dA - bz
	if uint64(base.I64_extend_i32_u(I)<<32|bA) < uint64(dB) {
		I = I + h
		J = J - 1
		dA = dB
		goto aa
	}
	i = J
c:
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	dC = 0
	if c <= 0 {
		goto ab
	}
	if 4 <= uint32(c) {
		goto ac
	}
	aK = ch
	aL = ci
	aM = c
	dI = dC
ad:
	E = base.I64_extend_i32_u(i)
	N = 0
	dJ = dI
	cp = aM
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(aL+N))))
	dK = e1*E + dJ
	*(*uint32)(unsafe.Add(a, uint32(aK+N))) = uint32(dK)
	aN = N + 4
	bC = int64(uint64(dK) >> 32)
	aO = cp - 1
	if aO != 0 {
		N = aN
		dJ = bC
		cp = aO
		goto ae
	}
	if uint32(aM) < 4 {
		bD = bC
		goto g
	}
	cq = 0
	O = cq
	cr = cq
	dL = bC
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O + (aK + aN)
	Q = O + (aL + aN)
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	dM = e2*E + dL
	*(*uint32)(unsafe.Add(a, uint32(P))) = uint32(dM)
	aP = 4
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+aP))))
	as = 32
	dN = e3*E + int64(uint64(dM)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(P+aP))) = uint32(dN)
	cs = 8
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+cs))))
	dO = e4*E + int64(uint64(dN)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(P+cs))) = uint32(dO)
	ct = 12
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+ct))))
	dP = e5*E + int64(uint64(dO)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(P+ct))) = uint32(dP)
	dQ = int64(uint64(dP) >> (uint(as) % 64))
	cu = cr + aP
	if aO != cu {
		O = O + 16
		cr = cu
		dL = dQ
		goto af
	}
	bD = dQ
g:
	cv = base.I32_wrap_i64(bD)
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(aQ+c<<2))) = cv
	f = aI - 4
	aR = 0
	if x <= aR {
		goto ah
	}
	if 4 <= uint32(x) {
		goto ai
	}
	S = f
	T = f
	U = aQ
	z = x
	V = aR
aj:
	if z&1 != 0 {
		goto ak
	}
	cO = S
	cP = T
	cQ = U
	a2 = V
	cR = z
al:
	if z == 1 {
		a6 = a2
		goto h
	}
	W = cO
	X = cP
	Y = cQ
	a3 = a2
	cS = cR
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	cU = cT - a3
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cU - cV
	a4 = 4
	cW = *(*int32)(unsafe.Add(a, uint32(X+a4)))
	cX = base.B2i32(uint32(cU) < uint32(cV)) + base.B2i32(uint32(cT) < uint32(a3))
	cY = cW - cX
	cZ = *(*int32)(unsafe.Add(a, uint32(Y+a4)))
	*(*int32)(unsafe.Add(a, uint32(W+a4))) = cY - cZ
	c0 = base.B2i32(uint32(cY) < uint32(cZ)) + base.B2i32(uint32(cW) < uint32(cX))
	a5 = 8
	c1 = cS - 2
	if c1 != 0 {
		W = W + a5
		X = X + a5
		Y = Y + a5
		a3 = c0
		cS = c1
		goto am
	}
	a6 = c0
h:
	a7 = a6
an:
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if c <= 0 {
		goto i
	}
	aa = 0
	A = aa - a7
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(uint32(c) < uint32(b9)) == aa {
		goto ao
	}
	c6 = aa
ap:
	c7 = c6 << 2
	ba = c2 + c7
	bb = c7 + Z
	c8 = cb
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = eF & A
	c9 = 4
	da = c8 - 1
	if da != 0 {
		ba = ba + c9
		bb = bb + c9
		c8 = da
		goto aq
	}
i:
	dR = 0
	db = 0
	if c <= db {
		goto ar
	}
	if 4 <= uint32(c) {
		goto as
	}
	bf = f
	bg = f
	bh = Z
	bi = c
	dX = dR
at:
	dY = dX
	C = db
	dg = bi
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(bh+C))))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(bg+C))))
	dZ = fe + (dY + ff)
	*(*uint32)(unsafe.Add(a, uint32(bf+C))) = uint32(dZ)
	bF = int64(uint64(dZ) >> 32)
	af = C + 4
	bj = dg - 1
	if bj != 0 {
		dY = bF
		C = af
		dg = bj
		goto au
	}
	if uint32(bi) < 4 {
		bG = bF
		goto j
	}
	dh = 0
	di = dh
	d0 = bF
	D = dh
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = D + (bf + af)
	ah = D + (bh + af)
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	ai = D + (bg + af)
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	d1 = fg + (d0 + fh)
	*(*uint32)(unsafe.Add(a, uint32(ag))) = uint32(d1)
	aj = 4
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(ah+aj))))
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(ai+aj))))
	au = 32
	d2 = fi + (fj + int64(uint64(d1)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+aj))) = uint32(d2)
	bk = 8
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bk))))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(ai+bk))))
	d3 = fk + (fl + int64(uint64(d2)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+bk))) = uint32(d3)
	bl = 12
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bl))))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(ai+bl))))
	d4 = fm + (fn + int64(uint64(d3)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+bl))) = uint32(d4)
	d5 = int64(uint64(d4) >> (uint(au) % 64))
	dj = di + aj
	if bj != dj {
		di = dj
		d0 = d5
		D = D + 16
		goto av
	}
	bG = d5
j:
	dk = base.I32_wrap_i64(bG)
aw:
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dk + eG
	dl = cc - 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = i - a7
	dm = cd + 1
	if dm != w {
		g = ce
		aI = f
		cc = dl
		cd = dm
		goto X
	}
	goto P
Y:
	bA = 0
	goto Z
ab:
	cv = 0
	goto ag
ac:
	aq = base.I64_extend_i32_u(i)
	j = ch
	k = ci
	cj = c
	dD = dC
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	dE = eX*aq + dD
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(dE)
	K = 4
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(k+K))))
	ar = 32
	dF = eY*aq + int64(uint64(dE)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+K))) = uint32(dF)
	ck = 8
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(k+ck))))
	dG = eZ*aq + int64(uint64(dF)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+ck))) = uint32(dG)
	cl = 12
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(k+cl))))
	dH = e0*aq + int64(uint64(dG)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+cl))) = uint32(dH)
	bB = int64(uint64(dH) >> (uint(ar) % 64))
	cm = 16
	cn = j + cm
	co = k + cm
	L = cj - K
	if uint32(K) <= uint32(L) {
		j = cn
		k = co
		cj = L
		dD = bB
		goto ax
	}
	if L == 0 {
		bD = bB
		goto g
	}
	aK = cn
	aL = co
	aM = L
	dI = bB
	goto ad
ah:
	a7 = 0
	goto an
ai:
	l = f
	n = f
	o = aQ
	cw = x
	aS = aR
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	cy = cx - aS
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cy - cz
	cA = 4
	cB = *(*int32)(unsafe.Add(a, uint32(n+cA)))
	if uint32(cx) < uint32(aS) {
		goto az
	}
	cC = 0
aA:
	aT = cB + (cC - base.B2i32(uint32(cy) < uint32(cz)))
	aU = 4
	cD = *(*int32)(unsafe.Add(a, uint32(o+aU)))
	*(*int32)(unsafe.Add(a, uint32(l+cA))) = aT - cD
	aV = 8
	cE = *(*int32)(unsafe.Add(a, uint32(n+aV)))
	aW = cE - base.B2i32(uint32(aT) < uint32(cD)) - base.B2i32(uint32(cB) < uint32(aT))
	cF = *(*int32)(unsafe.Add(a, uint32(o+aV)))
	*(*int32)(unsafe.Add(a, uint32(l+aV))) = aW - cF
	aX = 12
	cG = *(*int32)(unsafe.Add(a, uint32(n+aX)))
	aY = cG - base.B2i32(uint32(aW) < uint32(cF)) - base.B2i32(uint32(cE) < uint32(aW))
	cH = *(*int32)(unsafe.Add(a, uint32(o+aX)))
	*(*int32)(unsafe.Add(a, uint32(l+aX))) = aY - cH
	aZ = base.B2i32(uint32(cG) < uint32(aY)) + base.B2i32(uint32(aY) < uint32(cH))
	a0 = 16
	cI = l + a0
	cJ = o + a0
	cK = n + a0
	R = cw - aU
	if uint32(aU) <= uint32(R) {
		l = cI
		n = cK
		o = cJ
		cw = R
		aS = aZ
		goto ay
	}
	if R == 0 {
		a6 = aZ
		goto h
	}
	S = cI
	T = cK
	U = cJ
	z = R
	V = aZ
	goto aj
az:
	cC = -1
	goto aA
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(T)))
	cM = cL - V
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cM - cN
	a1 = 4
	cO = S + a1
	cP = T + a1
	cQ = U + a1
	a2 = base.B2i32(uint32(cM) < uint32(cN)) + base.B2i32(uint32(cL) < uint32(V))
	cR = z - 1
	goto al
ao:
	ab = 0
	c3 = aa
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + Z
	ad = ab + c2
	eB = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB & A
	a8 = 4
	eC = *(*int32)(unsafe.Add(a, uint32(ad+a8)))
	*(*int32)(unsafe.Add(a, uint32(ac+a8))) = eC & A
	c4 = 8
	eD = *(*int32)(unsafe.Add(a, uint32(ad+c4)))
	*(*int32)(unsafe.Add(a, uint32(ac+c4))) = eD & A
	c5 = 12
	eE = *(*int32)(unsafe.Add(a, uint32(ad+c5)))
	*(*int32)(unsafe.Add(a, uint32(ac+c5))) = eE & A
	a9 = c3 + a8
	if c&2147483644 != a9 {
		ab = ab + 16
		c3 = a9
		goto aB
	}
	if cb == 0 {
		goto i
	}
	c6 = a9
	goto ap
ar:
	dk = 0
	goto aw
as:
	p = f
	q = f
	r = Z
	dc = c
	dS = dR
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	dT = e6 + (dS + e7)
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(dT)
	B = 4
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(r+B))))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(q+B))))
	at = 32
	dU = e8 + e9 + int64(uint64(dT)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+B))) = uint32(dU)
	bc = 8
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(r+bc))))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(q+bc))))
	dV = fa + fb + int64(uint64(dU)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+bc))) = uint32(dV)
	bd = 12
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(r+bd))))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(q+bd))))
	dW = fc + fd + int64(uint64(dV)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+bd))) = uint32(dW)
	bE = int64(uint64(dW) >> (uint(at) % 64))
	be = 16
	dd = p + be
	de = r + be
	df = q + be
	ae = dc - B
	if uint32(B) <= uint32(ae) {
		p = dd
		q = df
		r = de
		dc = ae
		dS = bE
		goto aC
	}
	if ae == 0 {
		bG = bE
		goto j
	}
	bf = dd
	bg = df
	bh = de
	bi = ae
	dX = bE
	goto at
Q:
	do = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if do != 0 {
		goto aD
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	dp = eJ - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = dp
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(eK+dp<<2)))
	if uint32(bn) <= uint32(ak) {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	al = bn - ak
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bo - al
	bp = 1
	dq = (bo - bp) & 15
	if al&bp == 0 {
		br = al
		bs = dq
		goto l
	}
	bq = 1
	dr = al - bq
	if bo&15 != bq {
		br = dr
		bs = dq - bq
		goto l
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eM
	br = dr
	bs = 15
l:
	if bn == ak+bp {
		goto k
	}
	ds = br
	bt = bs
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bt == 0 {
		goto aF
	}
	bu = bt - 1
aG:
	if bu != 0 {
		goto aH
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eQ
	dt = 15
aI:
	du = ds - 2
	if du != 0 {
		ds = du
		bt = dt
		goto aE
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = ak
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = do - 1
	goto f
aF:
	eN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eO
	bu = 15
	goto aG
aH:
	dt = bu - 1
	goto aI
R:
	m.StepsLeft = b
	return 0
S:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < am {
		goto aJ
	}
	dw = am
aK:
	if dw == 0 {
		goto aL
	}
aM:
	goto T
aJ:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = am
	bv = eR + am<<2 - 4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if eS != 0 {
		bw = an
		goto aO
	}
	dv = 1
	if dv < an {
		an = an - dv
		bv = bv - 4
		goto aN
	}
	bw = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw
	dw = bw
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto aM
U:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ao {
		goto aP
	}
	dy = ao
aQ:
	if dy == 0 {
		goto aR
	}
aS:
	goto V
aP:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = ao
	bx = eT + ao<<2 - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eU != 0 {
		by = ap
		goto aU
	}
	dx = 1
	if dx < ap {
		ap = ap - dx
		bx = bx - 4
		goto aT
	}
	by = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = by
	dy = by
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto aS
}
func Fn6898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, y, cm, fx, fy, fz, cn, fA, fB, co, cp, fC, fD, cq, fE, fF int32
	var fG, fH, fI, cr, fJ, N, cs, aw, O, q, fK, fL, z, ax, ay, az int32
	var fM, ct, fN, aA, P, cu, cv, cw, aB, cx, cy, aC, aD, cz, cA, aE int32
	var aF, cB, aG, aH, cC, aI, aJ, cD, cE, cF, cG, cH, cI, cJ, cK, fO int32
	var aK, cL, cM, aL, cN, aM, aN, cO, aO, aP, cP, aQ, aR, cQ, cR, aS int32
	var A, aT, cS, fP, aU, fQ, d, cT, fR, n, fS, h, fT, cU, fU, fV int32
	var r, aV, cV, cW, fW, f, Q, R, fX, fY, s, t, i, aW, aX, cX int32
	var cY, B, C, cZ, c0, aY, c1, c2, aZ, c3, c4, c5, c6, c7, a0, fZ int32
	var c8, c9, a1, da, a2, db, dc, dd, de, df, S, dg, f0, T, dh, di int32
	var a3, a4, U, dj, dk, f1, V, dl, dm, f2, W, dn, do, dp, dq, D int32
	var dr, f3, X, ds, a5, a6, Y, dt, du, f4, Z, dv, dw, f5, aa, dx int32
	var dy, dz, E, a7, f6, f7, dA, f8, f9, ga, gb, gc, u, a8, dB, dC int32
	var gd, g, ab, ac, ge, gf, v, w, j, a9, ba, dD, dE, F, G, dF int32
	var dG, bb, dH, dI, bc, dJ, dK, dL, dM, dN, bd, gg, dO, dP, be, dQ int32
	var bf, dR, dS, dT, dU, dV, ad, dW, gh, ae, dX, dY, bg, bh, af, dZ int32
	var d0, gi, ag, d1, d2, gj, ah, d3, d4, d5, d6, H, d7, gk, ai, d8 int32
	var bi, bj, aj, d9, ea, gl, ak, eb, ec, gm, al, ed, ee, ef, I, bk int32
	var gn, gp, eg, gq, gr, gs, gt, eh, gu, gv, ei, gw, gx, gy, o, ej int32
	var gz, ek, bl, gA, am, bm, an, bn, el, bo, em, gB, gC, bp, bq, en int32
	var br, gD, gE, bs, gF, gG, eo, ep, gH, gI, gJ, eq, gK, J, gL, gM int32
	var er, gN, ao, es, ap, aq, x, gO, gP, bt, gQ, K, bu, et, bv, gR int32
	var c, eu, gS, l, gT, p, gU, ar, gV, ev, gW, gX, bw, bx, by, gY int32
	var ew, gZ, bz, as, ex, ey, ez, bA, eA, eB, bB, bC, eC, eD, bD, bE int32
	var eE, bF, bG, eF, bH, bI, eG, eH, eI, eJ, eK, eL, eM, eN, g0, bJ int32
	var eO, eP, bK, eQ, bL, bM, eR, bN, bO, eS, bP, bQ, eT, eU, bR, g1 int32
	var g2, eV, g3, g4, g5, g6, g7, bS, bT, bU, g8, eW, g9, bV, at, eX int32
	var eY, eZ, bW, e0, e1, bX, bY, e2, e3, bZ, b0, e4, b1, b2, e5, b3 int32
	var b4, e6, e7, e8, e9, fa, fb, fc, fd, ha, b5, fe, ff, b6, fg, b7 int32
	var b8, fh, b9, ca, fi, cb, cc, fj, fk, cd, hb, hc, fl, hd, he, hf int32
	var hg, fm, hh, hi, hj, hk, hl, hm, hn, ho, fn, hp, hq, fo, hr, hs int32
	var ht, k, fp, hu, fq, ce, hv, au, cf, av, cg, fr, ch, fs, hw, hx int32
	var ci, cj, ft, ck, hy, hz, cl, hA, hB, fu, fv, hC, hD, hE, fw, hF int32
	var L, hG, hH int32
	e = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+80))
	if cm != 0 {
		goto k
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if fx&1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432819)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cn = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 786689, cn, cn)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fB == y {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432819)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 101, cq, cq)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
l:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if fF&1 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	hG = m.T0[cm].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	m.StepsLeft = b
	return hG
E:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if co == 0 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(cp == 0)|base.B2i32(co == cp) != 0 {
		goto l
	}
	goto F
G:
	fG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if fG == 406 {
		goto H
	}
	if l3 == 0 {
		goto I
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	es = 4
	if base.B2i32(uint32(ao) < uint32(es))|base.B2i32(ao&252 == es) == 0 {
		goto d
	}
	ap = ao & 1
	aq = 0
	x = ao & 254
	if base.B2i32(ap == aq)|base.B2i32(base.B2i32(x == aq)|base.B2i32(x == 4) == aq) == aq {
		goto d
	}
	if x == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	bt = Fn8030(m, l0)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	K = base.I32_div_s(bt+7, int32(8))
	bu = 1
	if x == 2 {
		goto K
	}
	et = K<<(uint(bu)%32) | bu
L:
	if et != l3 {
		goto d
	}
	if l4 != 0 {
		c = l4
		eu = e
		goto m
	}
	m.StepsLeft = b - 1
	bv = Fn6398(m)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if bv != 0 {
		c = bv
		eu = bv
		goto m
	}
	L = 0
e:
	m.StepsLeft = b
	return L
H:
	if l3 == 0 {
		goto M
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	cs = 4
	if base.B2i32(uint32(N) < uint32(cs))|base.B2i32(N&252 == cs) == 0 {
		goto f
	}
	aw = N & 1
	O = 0
	q = N & 254
	if base.B2i32(aw == O)|base.B2i32(base.B2i32(q == O)|base.B2i32(q == 4) == O) == O {
		goto f
	}
	if q == 0 {
		goto N
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(z)+4))
	az = ay - 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if fM&4 != 0 {
		goto O
	}
	if ay == 0 {
		goto P
	}
	fO = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = *(*int32)(unsafe.Add(a, uint32(fO+az<<2)))
	cL = 0
	cM = 16
	aL = int32(uint32(aK) >> (uint(cM) % 32))
	if aL != 0 {
		goto Q
	}
	cN = cL
R:
	if aL != 0 {
		goto S
	}
	aM = aK
T:
	aN = int32(uint32(aM) >> 8)
	if aN != 0 {
		goto U
	}
	cO = 0
V:
	if aN != 0 {
		goto W
	}
	aO = aM
X:
	aP = int32(uint32(aO) >> 4)
	if aP != 0 {
		goto Y
	}
	cP = 0
Z:
	if aP != 0 {
		goto aa
	}
	aQ = aO
ab:
	aR = int32(uint32(aQ) >> 2)
	if aR != 0 {
		goto ac
	}
	cQ = 0
ad:
	if aR != 0 {
		goto ae
	}
	cR = aQ
af:
	aS = az<<5 | base.B2i32(aK != cL) | cN | cO | cP | cQ + base.B2i32(1 < uint32(cR))
n:
	A = base.I32_div_s(aS+7, int32(8))
	aT = 1
	if q == 2 {
		goto ag
	}
	cS = A<<(uint(aT)%32) | aT
ah:
	if l3 != cS {
		goto f
	}
	if l4 != 0 {
		d = l4
		cT = 0
		goto o
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	aU = Fn6397(m, fP)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if aU != 0 {
		d = aU
		cT = aU
		goto o
	}
	J = 0
g:
	m.StepsLeft = b
	return J
M:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432760)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cr = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 100, cr, cr)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	J = 0
	goto g
f:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432760)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	eq = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 102, eq, eq)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	J = 0
	goto g
N:
	if l3 != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	fK = Fn8033(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	J = fK
	goto g
O:
	ct = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 0 < ct {
		goto ai
	}
	cJ = ax
aj:
	if ay != 0 {
		goto ak
	}
	cK = 0
al:
	aS = cK
	goto n
ai:
	fN = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = fN
	P = az
	cu = ax
	cv = ct
	cw = ax
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != 0 {
		goto an
	}
	aB = -1
ao:
	cx = 0
	cy = 16
	aC = *(*int32)(unsafe.Add(a, uint32(aA)))
	aD = int32(uint32(aC) >> (uint(cy) % 32))
	if aD != 0 {
		goto ap
	}
	cz = cx
aq:
	cA = 0
	if aD != 0 {
		goto ar
	}
	aE = aC
as:
	aF = int32(uint32(aE) >> 8)
	if aF != 0 {
		goto at
	}
	cB = cA
au:
	if aF != 0 {
		goto av
	}
	aG = aE
aw:
	aH = int32(uint32(aG) >> 4)
	if aH != 0 {
		goto ax
	}
	cC = 0
ay:
	if aH != 0 {
		goto az
	}
	aI = aG
aA:
	aJ = int32(uint32(aI) >> 2)
	if aJ != 0 {
		goto aB
	}
	cD = 0
aC:
	if aJ != 0 {
		goto aD
	}
	cE = aI
aE:
	if P != 0 {
		goto aF
	}
	cF = cz | base.B2i32(aC != cA) | cB | cC | cD + base.B2i32(1 < uint32(cE))
aG:
	cG = (aB^-1)&32 + cu + cF
	cH = 1
	cI = cv - cH
	if cI != 0 {
		aA = aA + 4
		P = P - cH
		cu = cG
		cv = cI
		cw = aB
		goto am
	}
	cJ = cG
	goto aj
an:
	aB = cw
	goto ao
ap:
	cz = cy
	goto aq
ar:
	aE = aD
	goto as
at:
	cB = 8
	goto au
av:
	aG = aF
	goto aw
ax:
	cC = 4
	goto ay
az:
	aI = aH
	goto aA
aB:
	cD = 2
	goto aC
aD:
	cE = aJ
	goto aE
aF:
	cF = cx
	goto aG
ak:
	cK = cJ
	goto al
P:
	aS = 0
	goto n
Q:
	cN = cM
	goto R
S:
	aM = aL
	goto T
U:
	cO = 8
	goto V
W:
	aO = aN
	goto X
Y:
	cP = 4
	goto Z
aa:
	aQ = aP
	goto ab
ac:
	cQ = 2
	goto ad
ae:
	cR = aR
	goto af
ag:
	cS = A + aT
	goto ah
o:
	m.StepsLeft = b - 1
	Fn6402(m, d)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn6404(m, d)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn6404(m, d)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if h == 0 {
		o = e
		goto c
	}
	cU = l2 + 1
	m.StepsLeft = b - 1
	fU = Fn6476(m, cU, A, n)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU == 0 {
		o = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aV = 0
	if r != 0 {
		goto aH
	}
	cV = aV
aI:
	if cV == 0 {
		goto aJ
	}
	fW = m.G0
	f = fW - 16
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if fX&4 == 0 {
		goto aK
	}
aL:
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s < t {
		goto aM
	}
	i = t
aN:
	if i <= 0 {
		S = aV
		goto aO
	}
	aW = R
	aX = Q
	cX = i
	cY = aV
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(aW)))
	C = *(*int32)(unsafe.Add(a, uint32(aX)))
	cZ = B ^ C
	c0 = 31
	aY = (B - C ^ C | cZ ^ B) >> (uint(c0) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	c1 = -1
	c2 = aY ^ c1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c2
	aZ = (C ^ (B ^ (C - B) | cZ)) >> (uint(c0) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aZ
	c3 = aZ ^ c1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c3
	c4 = 1
	c5 = c3&(aY|cY&c2) | aZ&c4
	c6 = 4
	c7 = cX - c4
	if c7 != 0 {
		aW = aW + c6
		aX = aX + c6
		cX = c7
		cY = c5
		goto aP
	}
	S = c5
aO:
	if s <= t {
		D = S
		goto p
	}
	dg = s - i
	if dg&1 != 0 {
		goto aQ
	}
	a3 = S
	a4 = i
aR:
	if dg == 1 {
		D = a3
		goto p
	}
	U = R + a4<<2
	dj = s - a4
	dk = a3
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if f1 != 0 {
		goto aT
	}
	V = -1
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	dl = -1
	dm = V ^ dl
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dm
	f2 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if f2 != 0 {
		goto aV
	}
	W = dl
aW:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	dn = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dn
	do = 1
	dp = dn&do | W&(dm&do|dk&V)
	dq = dj - 2
	if dq != 0 {
		U = U + 8
		dj = dq
		dk = dp
		goto aS
	}
	D = dp
p:
	if t <= s {
		E = D
		goto h
	}
	dr = t - i
	if dr&1 != 0 {
		goto aX
	}
	a5 = i
	a6 = D
aY:
	if dr == 1 {
		E = a6
		goto h
	}
	Y = Q + a5<<2
	dt = t - a5
	du = a6
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if f4 != 0 {
		goto a0
	}
	Z = -1
a1:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	dv = -1
	dw = Z ^ dv
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dw
	f5 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if f5 != 0 {
		goto a2
	}
	aa = dv
a3:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	dx = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dx
	dy = dx | aa&(dw|du&Z)
	dz = dt - 2
	if dz != 0 {
		Y = Y + 8
		dt = dz
		du = dy
		goto aZ
	}
	E = dy
h:
	a7 = E
q:
	if 0 <= a7 {
		goto a4
	}
	if q == 2 {
		goto a5
	}
	m.StepsLeft = b - 1
	gb = Fn6476(m, cU+A, A, h)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if gb == 0 {
		o = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = 0
	if u != 0 {
		goto a6
	}
	dB = a8
a7:
	if dB == 0 {
		goto a8
	}
	gd = m.G0
	g = gd - 16
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ge&4 == 0 {
		goto a9
	}
ba:
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v < w {
		goto bb
	}
	j = w
bc:
	if j <= 0 {
		ad = a8
		goto bd
	}
	a9 = ac
	ba = ab
	dD = j
	dE = a8
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	dF = F ^ G
	dG = 31
	bb = (F - G ^ G | dF ^ F) >> (uint(dG) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bb
	dH = -1
	dI = bb ^ dH
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dI
	bc = (G ^ (F ^ (G - F) | dF)) >> (uint(dG) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bc
	dJ = bc ^ dH
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dJ
	dK = 1
	dL = dJ&(bb|dE&dI) | bc&dK
	dM = 4
	dN = dD - dK
	if dN != 0 {
		a9 = a9 + dM
		ba = ba + dM
		dD = dN
		dE = dL
		goto be
	}
	ad = dL
bd:
	if v <= w {
		H = ad
		goto r
	}
	dW = v - j
	if dW&1 != 0 {
		goto bf
	}
	bg = ad
	bh = j
bg:
	if dW == 1 {
		H = bg
		goto r
	}
	af = ac + bh<<2
	dZ = v - bh
	d0 = bg
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(af)))
	if gi != 0 {
		goto bi
	}
	ag = -1
bj:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	d1 = -1
	d2 = ag ^ d1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d2
	gj = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if gj != 0 {
		goto bk
	}
	ah = d1
bl:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ah
	d3 = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d3
	d4 = 1
	d5 = d3&d4 | ah&(d2&d4|d0&ag)
	d6 = dZ - 2
	if d6 != 0 {
		af = af + 8
		dZ = d6
		d0 = d5
		goto bh
	}
	H = d5
r:
	if w <= v {
		I = H
		goto i
	}
	d7 = w - j
	if d7&1 != 0 {
		goto bm
	}
	bi = j
	bj = H
bn:
	if d7 == 1 {
		I = bj
		goto i
	}
	aj = ab + bi<<2
	d9 = w - bi
	ea = bj
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if gl != 0 {
		goto bp
	}
	ak = -1
bq:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	eb = -1
	ec = ak ^ eb
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ec
	gm = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if gm != 0 {
		goto br
	}
	al = eb
bs:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	ed = al ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ed
	ee = ed | al&(ec|ea&ak)
	ef = d9 - 2
	if ef != 0 {
		aj = aj + 8
		d9 = ef
		ea = ee
		goto bo
	}
	I = ee
i:
	bk = I
s:
	if 0 <= bk {
		goto bt
	}
	if q != 6 {
		goto t
	}
	gr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gr <= 0 {
		goto bu
	}
	gs = *(*int32)(unsafe.Add(a, uint32(h)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	eh = gt & 1
bv:
	if eh == aw {
		goto t
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432760)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	ei = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 102, ei, ei)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	o = e
c:
	if d != 0 {
		goto bw
	}
u:
	m.StepsLeft = b - 1
	Fn6401(m, cT)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	J = o
	goto g
aH:
	cV = n
	goto aI
aJ:
	cW = 0
	a7 = base.B2i32(r == cW) - base.B2i32(n == cW)
	goto q
bx:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c8 = a0 - fZ
	if c8 != 0 {
		E = c8
		goto h
	}
	c9 = a0<<2 - 4
	a1 = c9 + Q
	da = a0 + 1
	a2 = R + c9
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = da - 1
	if db <= 0 {
		goto bz
	}
	dc = *(*int32)(unsafe.Add(a, uint32(a1)))
	dd = *(*int32)(unsafe.Add(a, uint32(a2)))
	de = 4
	if dd == dc {
		a1 = a1 - de
		da = db
		a2 = a2 - de
		goto by
	}
	if uint32(dc) < uint32(dd) {
		goto bA
	}
	df = -1
bB:
	E = df
	goto h
aK:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if fY&4 == 0 {
		goto bx
	}
	goto aL
aM:
	i = s
	goto aN
bz:
	a7 = 0
	goto q
bA:
	df = 1
	goto bB
aQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(R+i<<2)))
	if f0 != 0 {
		goto bC
	}
	T = -1
bD:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	dh = T ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dh
	di = 1
	a3 = dh&di | T&S
	a4 = i + di
	goto aR
bC:
	T = 0
	goto bD
aT:
	V = 0
	goto aU
aV:
	W = 0
	goto aW
aX:
	f3 = *(*int32)(unsafe.Add(a, uint32(Q+i<<2)))
	if f3 != 0 {
		goto bE
	}
	X = -1
bF:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	ds = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ds
	a5 = i + 1
	a6 = ds | X&D
	goto aY
bE:
	X = 0
	goto bF
a0:
	Z = 0
	goto a1
a2:
	aa = 0
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432760)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	dA = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 102, dA, dA)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	o = e
	goto c
v:
	o = 1
	goto c
a5:
	m.StepsLeft = b - 1
	f9 = Fn6896(m, l0, l1, n, aw, d)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if f9 != 0 {
		goto v
	}
	o = e
	goto c
a6:
	dB = h
	goto a7
a8:
	dC = 0
	bk = base.B2i32(u == dC) - base.B2i32(h == dC)
	goto s
bG:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dO = bd - gg
	if dO != 0 {
		I = dO
		goto i
	}
	dP = bd<<2 - 4
	be = dP + ab
	dQ = bd + 1
	bf = ac + dP
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = dQ - 1
	if dR <= 0 {
		goto bI
	}
	dS = *(*int32)(unsafe.Add(a, uint32(be)))
	dT = *(*int32)(unsafe.Add(a, uint32(bf)))
	dU = 4
	if dT == dS {
		be = be - dU
		dQ = dR
		bf = bf - dU
		goto bH
	}
	if uint32(dS) < uint32(dT) {
		goto bJ
	}
	dV = -1
bK:
	I = dV
	goto i
a9:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if gf&4 == 0 {
		goto bG
	}
	goto ba
bb:
	j = v
	goto bc
bI:
	bk = 0
	goto s
bJ:
	dV = 1
	goto bK
bf:
	gh = *(*int32)(unsafe.Add(a, uint32(ac+j<<2)))
	if gh != 0 {
		goto bL
	}
	ae = -1
bM:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	dX = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dX
	dY = 1
	bg = dX&dY | ae&ad
	bh = j + dY
	goto bg
bL:
	ae = 0
	goto bM
bi:
	ag = 0
	goto bj
bk:
	ah = 0
	goto bl
bm:
	gk = *(*int32)(unsafe.Add(a, uint32(ab+j<<2)))
	if gk != 0 {
		goto bN
	}
	ai = -1
bO:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ai
	d8 = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d8
	bi = j + 1
	bj = d8 | ai&H
	goto bn
bN:
	ai = 0
	goto bO
bp:
	ak = 0
	goto bq
br:
	al = 0
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432760)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	eg = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 102, eg, eg)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	o = e
	goto c
t:
	m.StepsLeft = b - 1
	gx = Fn8034(m, l0, l1, n, h, d)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx != 0 {
		goto v
	}
	o = e
	goto c
bu:
	eh = 0
	goto bv
bw:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ej != 0 {
		goto bP
	}
	gz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ek = gz - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ek
	bl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(gA+ek<<2)))
	if uint32(bl) <= uint32(am) {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = bl - am
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm - an
	bn = 1
	el = (bm - bn) & 15
	if an&bn == 0 {
		bp = an
		bq = el
		goto x
	}
	bo = 1
	em = an - bo
	if bm&15 != bo {
		bp = em
		bq = el - bo
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gC
	bp = em
	bq = 15
x:
	if bl == am+bn {
		goto w
	}
	en = bp
	br = bq
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br == 0 {
		goto bR
	}
	bs = br - 1
bS:
	if bs != 0 {
		goto bT
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gG
	eo = 15
bU:
	ep = en - 2
	if ep != 0 {
		en = ep
		br = eo
		goto bQ
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = am
	goto u
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ej - 1
	goto u
bR:
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gE
	bs = 15
	goto bS
bT:
	eo = bs - 1
	goto bU
I:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432789)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	er = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 100, er, er)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	L = 0
	goto e
d:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432789)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	fw = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 102, fw, fw)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	L = 0
	goto e
J:
	if l3 != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	gO = Fn8033(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	L = gO
	goto e
K:
	et = K + bu
	goto L
m:
	m.StepsLeft = b - 1
	Fn6402(m, c)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if ar == 0 {
		k = e
		goto b
	}
	ev = l2 + 1
	m.StepsLeft = b - 1
	gW = Fn6476(m, ev, K, l)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if gW == 0 {
		k = e
		goto b
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	by = bx - 1
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if gY&4 != 0 {
		goto bV
	}
	if bx == 0 {
		goto bW
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g0+by<<2)))
	eO = 0
	eP = 16
	bK = int32(uint32(bJ) >> (uint(eP) % 32))
	if bK != 0 {
		goto bX
	}
	eQ = eO
bY:
	if bK != 0 {
		goto bZ
	}
	bL = bJ
b0:
	bM = int32(uint32(bL) >> 8)
	if bM != 0 {
		goto b1
	}
	eR = 0
b2:
	if bM != 0 {
		goto b3
	}
	bN = bL
b4:
	bO = int32(uint32(bN) >> 4)
	if bO != 0 {
		goto b5
	}
	eS = 0
b6:
	if bO != 0 {
		goto b7
	}
	bP = bN
b8:
	bQ = int32(uint32(bP) >> 2)
	if bQ != 0 {
		goto b9
	}
	eT = 0
ca:
	if bQ != 0 {
		goto cb
	}
	eU = bP
cc:
	bR = by<<5 | base.B2i32(bJ != eO) | eQ | eR | eS | eT + base.B2i32(1 < uint32(eU))
y:
	if bt < bR {
		goto cd
	}
	if x == 2 {
		goto ce
	}
	m.StepsLeft = b - 1
	g6 = Fn6476(m, ev+K, K, p)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if g6 == 0 {
		k = e
		goto b
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = bT - 1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if g8&4 != 0 {
		goto cf
	}
	if bT == 0 {
		goto cg
	}
	ha = *(*int32)(unsafe.Add(a, uint32(p)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ha+bU<<2)))
	fe = 0
	ff = 16
	b6 = int32(uint32(b5) >> (uint(ff) % 32))
	if b6 != 0 {
		goto ch
	}
	fg = fe
ci:
	if b6 != 0 {
		goto cj
	}
	b7 = b5
ck:
	b8 = int32(uint32(b7) >> 8)
	if b8 != 0 {
		goto cl
	}
	fh = 0
cm:
	if b8 != 0 {
		goto cn
	}
	b9 = b7
co:
	ca = int32(uint32(b9) >> 4)
	if ca != 0 {
		goto cp
	}
	fi = 0
cq:
	if ca != 0 {
		goto cr
	}
	cb = b9
cs:
	cc = int32(uint32(cb) >> 2)
	if cc != 0 {
		goto ct
	}
	fj = 0
cu:
	if cc != 0 {
		goto cv
	}
	fk = cb
cw:
	cd = bU<<5 | base.B2i32(b5 != fe) | fg | fh | fi | fj + base.B2i32(1 < uint32(fk))
z:
	if bt < cd {
		goto cx
	}
	if x != 6 {
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if he == 0 {
		goto cy
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+136))
	m.StepsLeft = b - 1
	hk = m.T0[hj].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, ar, p, l, c)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == 0 {
		k = e
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if hm <= 0 {
		goto cz
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ar)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	fn = ho & 1
cA:
	if fn == ap {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432789)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	fo = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 102, fo, fo)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	k = e
b:
	if c != 0 {
		goto cB
	}
A:
	m.StepsLeft = b - 1
	Fn6401(m, eu)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	L = k
	goto e
bV:
	ew = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < ew {
		goto cC
	}
	eM = bw
cD:
	if bx != 0 {
		goto cE
	}
	eN = 0
cF:
	bR = eN
	goto y
cC:
	gZ = *(*int32)(unsafe.Add(a, uint32(l)))
	bz = gZ
	as = by
	ex = bw
	ey = ew
	ez = bw
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != 0 {
		goto cH
	}
	bA = -1
cI:
	eA = 0
	eB = 16
	bB = *(*int32)(unsafe.Add(a, uint32(bz)))
	bC = int32(uint32(bB) >> (uint(eB) % 32))
	if bC != 0 {
		goto cJ
	}
	eC = eA
cK:
	eD = 0
	if bC != 0 {
		goto cL
	}
	bD = bB
cM:
	bE = int32(uint32(bD) >> 8)
	if bE != 0 {
		goto cN
	}
	eE = eD
cO:
	if bE != 0 {
		goto cP
	}
	bF = bD
cQ:
	bG = int32(uint32(bF) >> 4)
	if bG != 0 {
		goto cR
	}
	eF = 0
cS:
	if bG != 0 {
		goto cT
	}
	bH = bF
cU:
	bI = int32(uint32(bH) >> 2)
	if bI != 0 {
		goto cV
	}
	eG = 0
cW:
	if bI != 0 {
		goto cX
	}
	eH = bH
cY:
	if as != 0 {
		goto cZ
	}
	eI = eC | base.B2i32(bB != eD) | eE | eF | eG + base.B2i32(1 < uint32(eH))
c0:
	eJ = (bA^-1)&32 + ex + eI
	eK = 1
	eL = ey - eK
	if eL != 0 {
		bz = bz + 4
		as = as - eK
		ex = eJ
		ey = eL
		ez = bA
		goto cG
	}
	eM = eJ
	goto cD
cH:
	bA = ez
	goto cI
cJ:
	eC = eB
	goto cK
cL:
	bD = bC
	goto cM
cN:
	eE = 8
	goto cO
cP:
	bF = bE
	goto cQ
cR:
	eF = 4
	goto cS
cT:
	bH = bG
	goto cU
cV:
	eG = 2
	goto cW
cX:
	eH = bI
	goto cY
cZ:
	eI = eA
	goto c0
cE:
	eN = eM
	goto cF
bW:
	bR = 0
	goto y
bX:
	eQ = eP
	goto bY
bZ:
	bL = bK
	goto b0
b1:
	eR = 8
	goto b2
b3:
	bN = bM
	goto b4
b5:
	eS = 4
	goto b6
b7:
	bP = bO
	goto b8
b9:
	eT = 2
	goto ca
cb:
	eU = bQ
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432789)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	eV = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 102, eV, eV)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	k = e
	goto b
B:
	k = 1
	goto b
ce:
	m.StepsLeft = b - 1
	g4 = Fn6896(m, l0, l1, l, ap, c)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if g4 != 0 {
		goto B
	}
	k = e
	goto b
cf:
	eW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < eW {
		goto c1
	}
	fc = bS
c2:
	if bT != 0 {
		goto c3
	}
	fd = 0
c4:
	cd = fd
	goto z
c1:
	g9 = *(*int32)(unsafe.Add(a, uint32(p)))
	bV = g9
	at = bU
	eX = bS
	eY = eW
	eZ = bS
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at != 0 {
		goto c6
	}
	bW = -1
c7:
	e0 = 0
	e1 = 16
	bX = *(*int32)(unsafe.Add(a, uint32(bV)))
	bY = int32(uint32(bX) >> (uint(e1) % 32))
	if bY != 0 {
		goto c8
	}
	e2 = e0
c9:
	e3 = 0
	if bY != 0 {
		goto da
	}
	bZ = bX
db:
	b0 = int32(uint32(bZ) >> 8)
	if b0 != 0 {
		goto dc
	}
	e4 = e3
dd:
	if b0 != 0 {
		goto de
	}
	b1 = bZ
df:
	b2 = int32(uint32(b1) >> 4)
	if b2 != 0 {
		goto dg
	}
	e5 = 0
dh:
	if b2 != 0 {
		goto di
	}
	b3 = b1
dj:
	b4 = int32(uint32(b3) >> 2)
	if b4 != 0 {
		goto dk
	}
	e6 = 0
dl:
	if b4 != 0 {
		goto dm
	}
	e7 = b3
dn:
	if at != 0 {
		goto do
	}
	e8 = e2 | base.B2i32(bX != e3) | e4 | e5 | e6 + base.B2i32(1 < uint32(e7))
dp:
	e9 = (bW^-1)&32 + eX + e8
	fa = 1
	fb = eY - fa
	if fb != 0 {
		bV = bV + 4
		at = at - fa
		eX = e9
		eY = fb
		eZ = bW
		goto c5
	}
	fc = e9
	goto c2
c6:
	bW = eZ
	goto c7
c8:
	e2 = e1
	goto c9
da:
	bZ = bY
	goto db
dc:
	e4 = 8
	goto dd
de:
	b1 = b0
	goto df
dg:
	e5 = 4
	goto dh
di:
	b3 = b2
	goto dj
dk:
	e6 = 2
	goto dl
dm:
	e7 = b4
	goto dn
do:
	e8 = e0
	goto dp
c3:
	fd = fc
	goto c4
cg:
	cd = 0
	goto z
ch:
	fg = ff
	goto ci
cj:
	b7 = b6
	goto ck
cl:
	fh = 8
	goto cm
cn:
	b9 = b8
	goto co
cp:
	fi = 4
	goto cq
cr:
	cb = ca
	goto cs
ct:
	fj = 2
	goto cu
cv:
	fk = cc
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432789)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	fl = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 102, fl, fl)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	k = e
	goto b
j:
	m.StepsLeft = b - 1
	hs = Fn8034(m, l0, l1, l, p, c)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == 0 {
		k = e
		goto b
	}
	goto B
cy:
	if ap == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432789)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	fm = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 102, fm, fm)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	k = e
	goto b
cz:
	fn = 0
	goto cA
cB:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fp != 0 {
		goto dq
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fq = hu - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fq
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(hv+fq<<2)))
	if uint32(ce) <= uint32(au) {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = ce - au
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf - av
	cg = 1
	fr = (cf - cg) & 15
	if av&cg == 0 {
		ci = av
		cj = fr
		goto D
	}
	ch = 1
	fs = av - ch
	if cf&15 != ch {
		ci = fs
		cj = fr - ch
		goto D
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hx
	ci = fs
	cj = 15
D:
	if ce == au+cg {
		goto C
	}
	ft = ci
	ck = cj
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck == 0 {
		goto ds
	}
	cl = ck - 1
dt:
	if cl != 0 {
		goto du
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hB
	fu = 15
dv:
	fv = ft - 2
	if fv != 0 {
		ft = fv
		ck = fu
		goto dr
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au
	goto A
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fp - 1
	goto A
ds:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hz
	cl = 15
	goto dt
du:
	fu = cl - 1
	goto dv
}
func Fn7211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, ds, dt, E, du, F, bc, bd, be, bf, bg, l, bh, bi, bj int32
	var bk, n, d, dv, bl, dw, dx, bm, dy, dz, o, bn, bo, f, bp, bq int32
	var p, br, bs, bt, bu, bv, q, bw, j, r, bx, G, by, dA, dB, H int32
	var dC, bz, bA, bB, bC, dD, dE, I, J, K, dF, bD, dG, L, s, bE int32
	var bF, bG, N, bH, bI, O, P, bJ, bK, Q, R, bL, S, T, bM, U int32
	var V, bN, bO, bP, bQ, bR, bS, bT, bU, dH, W, bV, bW, X, bX, Y int32
	var Z, bY, aa, ab, bZ, ac, ad, b0, b1, ae, b2, b3, dI, dJ, dK, b4 int32
	var af, dL, b5, dM, dN, ag, b6, dO, dP, ah, b7, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, ai, aj, ak, d0, b8, d1, al, t, b9, ca, cb int32
	var am, cc, cd, an, ao, ce, cf, ap, aq, cg, ar, as, ch, at, au, ci int32
	var cj, ck, cl, cm, cn, co, cp, d2, av, cq, cr, aw, cs, ax, ay, ct int32
	var az, aA, cu, aB, aC, cv, cw, aD, cx, d3, d4, aE, d5, d6, u, cy int32
	var cz, g, cA, cB, v, cC, cD, cE, cF, cG, w, cH, k, x, cI, aF int32
	var cJ, d7, d8, aG, d9, cK, cL, ea, eb, aH, cM, cN, ec, ed, cO, ee int32
	var cP, aI, ef, y, aJ, z, aK, cQ, aL, cR, eg, eh, aM, aN, cS, aO int32
	var ei, ej, aP, ek, el, cT, cU, em, en, cV, eo, cW, aQ, ep, A, aR int32
	var B, aS, cX, aT, cY, eq, er, aU, aV, cZ, aW, es, et, aX, eu, ev int32
	var c0, c1, c2, ew, c3, ex, ey, ez, eA, eB, aY, aZ, c4, eC, eD, eE int32
	var c5, h, eF, eG, eH, eI, eJ, c6, eK, eL, eM, eN, eO, c7, c8, c int32
	var eP, c9, eQ, da, a0, eR, C, a1, D, a2, db, a3, dc, eS, eT, a4 int32
	var a5, dd, a6, eU, eV, a7, eW, eX, de, df, dg, eY, eZ, dh, e0 int32
	var di, a8, dj, e1, e2, dk, e3, a9, dl, e4, e5, dm, dn, ba, do, e6 int64
	var e7, dp, e8, bb, dq, e9, fa, dr int64
	e = 0
	if base.B2i32(base.B2i32(l1 == 3)|base.B2i32(5 < uint32(l1))|(base.B2i32(l2 == e)|l3) == e)|base.B2i32(l1 <= 1) == e {
		goto F
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8873350)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	dh = 0
	m.StepsLeft = b - 1
	Fn11704(m, 3, 118, dh, dh)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
F:
	m.StepsLeft = b - 1
	i = Fn11707(m, 4096, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if i != 0 {
		goto G
	}
	dg = e
H:
	m.StepsLeft = b
	return dg
a:
	m.StepsLeft = b
	return 0
G:
	m.StepsLeft = b - 1
	Fn6402(m, l6)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn6404(m, l6)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if E == 0 {
		c = e
		goto b
	}
	if 2048 < l1 {
		goto I
	}
	F = 64
J:
	if l2 != 0 {
		goto K
	}
	bc = 3
L:
	if l2 != 0 {
		goto M
	}
	bd = 1
N:
	if uint32(l1) < 513 {
		goto O
	}
	be = 128
P:
	if uint32(l1) < 4097 {
		goto Q
	}
	bf = 2048
R:
	if uint32(l1) < 2049 {
		goto S
	}
	bg = bf
T:
	if uint32(l1) < 1025 {
		goto U
	}
	l = bg
V:
	bh = 1
	bi = l - bh
	bj = l << (uint(bh) % 32)
	bk = base.B2i32(uint32(l1) < 32)
	n = e
	d = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn6402(m, l6)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+uint32(_consts[14]))))
	m.StepsLeft = b - 1
	af = Fn6404(m, l6)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if af == 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < b5 {
		goto X
	}
	if b5 != 1 {
		goto Y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l3)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	ag = dN
g:
	if uint32(b4) < uint32(ag) {
		goto Z
	}
	b7 = b4
aa:
	m.StepsLeft = b - 1
	dQ = Fn6875(m, l0, l1, l6)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ == 0 {
		goto c
	}
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dS = Fn6430(m, 0, af, l0, l3, l6)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dU = Fn6434(m, l0, l0, af)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		goto c
	}
	if l4 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	dY = Fn6431(m, l0, l0, l4)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto c
	}
ad:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = aj - 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if d0&4 != 0 {
		goto ae
	}
	if aj == 0 {
		goto af
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(d2+ak<<2)))
	cq = 0
	cr = 16
	aw = int32(uint32(av) >> (uint(cr) % 32))
	if aw != 0 {
		goto ag
	}
	cs = cq
ah:
	if aw != 0 {
		goto ai
	}
	ax = av
aj:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto ak
	}
	ct = 0
al:
	if ay != 0 {
		goto am
	}
	az = ax
an:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto ao
	}
	cu = 0
ap:
	if aA != 0 {
		goto aq
	}
	aB = az
ar:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto as
	}
	cv = 0
at:
	if aC != 0 {
		goto au
	}
	cw = aB
av:
	aD = ak<<5 | base.B2i32(av != cq) | cs | ct | cu | cv + base.B2i32(1 < uint32(cw))
h:
	if l1 <= aD {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	d5 = Fn6431(m, l0, l0, l3)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		goto c
	}
ay:
	u = 2
	cy = 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[15]))))
	dn = 0
	if cz == 0 {
		goto aA
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g <= 0 {
		goto aB
	}
	ba = base.I64_extend_i32_u(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto aC
	}
	cG = g
	dq = dn
aD:
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(cA+cG<<2-4))))
	fa = base.I64_rem_u_s(e9|dq<<32, ba)
	dr = fa
aE:
	w = base.I32_wrap_i64(dr)
i:
	if w == -1 {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(u+i))) = uint16(w)
	cH = cy + 1
	if l != cH {
		u = u + 2
		cy = cH
		goto az
	}
	k = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 2
	cI = bi
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[15]))))
	if bk&base.B2i32(0 <= k) != 0 {
		goto aH
	}
aI:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(x+i))))
	cK = base.I32_rem_u_s(k+d9, aF)
	if l2 != 0 {
		goto aJ
	}
	if cK != 0 {
		goto j
	}
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < cL {
		goto aL
	}
	if cL != 1 {
		goto aM
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l3)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aH = eb
k:
	cM = aH + k
	if uint32(b7^-1) < uint32(cM) {
		goto aN
	}
	k = cM
	goto aF
b:
	m.StepsLeft = b - 1
	Fn11710(m, i, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if l6 != 0 {
		goto aO
	}
l:
	dg = c
	goto H
I:
	F = 128
	goto J
K:
	bc = 5
	goto L
M:
	bd = 3
	goto N
O:
	be = 64
	goto P
Q:
	bf = 1024
	goto R
S:
	bg = 384
	goto T
U:
	l = be
	goto V
aP:
	c = c7
	goto b
m:
	if l5 == 0 {
		goto d
	}
	c2 = 0
	ew = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch ew - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
		c = c2
		goto b
	}
W:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+uint32(_consts[14]))))
	bl = 1
	m.StepsLeft = b - 1
	dw = Fn6877(m, l0, l1, bl, bl, l6)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		c = n
		goto b
	}
	bm = n
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	dy = Fn6486(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != 0 {
		goto n
	}
	c = bm
	goto b
aT:
	c = b2
	goto b
n:
	o = 2
	bn = 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
	di = 0
	if bo == 0 {
		goto aV
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= 0 {
		goto aW
	}
	a8 = base.I64_extend_i32_u(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 1 {
		goto aX
	}
	bv = f
	dl = di
aY:
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(bp+bv<<2-4))))
	e5 = base.I64_rem_u_s(e4|dl<<32, a8)
	dm = e5
aZ:
	q = base.I32_wrap_i64(dm)
o:
	if q == -1 {
		goto a0
	}
	*(*uint16)(unsafe.Add(a, uint32(o+i))) = uint16(q)
	bw = bn + 1
	if l != bw {
		o = o + 2
		bn = bw
		goto aU
	}
	j = 0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 2
	bx = bi
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[15]))))
	if bk&base.B2i32(0 <= j) != 0 {
		goto a3
	}
a4:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(r+i))))
	bz = base.I32_rem_u_s(j+dC, G)
	if l2 != 0 {
		goto a5
	}
	if bz != 0 {
		goto p
	}
	bA = 2
a6:
	bB = bA + j
	if uint32(bB) <= uint32(dv^-1) {
		j = bB
		goto a1
	}
a7:
	b2 = 0
	b3 = 1
	m.StepsLeft = b - 1
	dI = Fn6877(m, l0, l1, b3, b3, l6)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		bm = b2
		goto aS
	}
	goto aT
aV:
	q = -1
	goto o
aW:
	q = 0
	goto o
aX:
	bq = f & 2147483646
	p = f<<2 + bp - 8
	br = f
	dj = di
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(p+4))))
	dk = 32
	e3 = base.I64_rem_u_s(e2|dj<<(uint(dk)%64), a8)
	a9 = base.I64_rem_u_s(e1|e3<<(uint(dk)%64), a8)
	bs = 2
	bt = br - bs
	bu = bq - bs
	if bu != 0 {
		bq = bu
		p = p - 8
		br = bt
		dj = a9
		goto a8
	}
	if f&1 == 0 {
		dm = a9
		goto aZ
	}
	bv = bt
	dl = a9
	goto aY
a0:
	c = 0
	goto b
a9:
	m.StepsLeft = b - 1
	dD = Fn6447(m, l0, j)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		goto ba
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = J - 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dF&4 != 0 {
		goto bb
	}
	if J == 0 {
		goto bc
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(dH+K<<2)))
	bV = 0
	bW = 16
	X = int32(uint32(W) >> (uint(bW) % 32))
	if X != 0 {
		goto bd
	}
	bX = bV
be:
	if X != 0 {
		goto bf
	}
	Y = W
bg:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto bh
	}
	bY = 0
bi:
	if Z != 0 {
		goto bj
	}
	aa = Y
bk:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto bl
	}
	bZ = 0
bm:
	if ab != 0 {
		goto bn
	}
	ac = aa
bo:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto bp
	}
	b0 = 0
bq:
	if ad != 0 {
		goto br
	}
	b1 = ac
bs:
	ae = K<<5 | base.B2i32(W != bV) | bX | bY | bZ | b0 + base.B2i32(1 < uint32(b1))
q:
	if ae == l1 {
		goto m
	}
	goto a7
r:
	goto a9
a3:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < by {
		goto bt
	}
	if by != 1 {
		goto bu
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	H = dB
s:
	if uint32(H+j) < uint32(G*G) {
		goto r
	}
	goto a4
bt:
	H = -1
	goto s
bu:
	H = 0
	goto s
p:
	bC = bx - 1
	if bC != 0 {
		r = r + 2
		bx = bC
		goto a2
	}
	goto r
a5:
	if 2 <= uint32(bz) {
		goto p
	}
	bA = 4
	goto a6
ba:
	c = 0
	goto b
bb:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < bD {
		goto bv
	}
	bT = I
bw:
	if J != 0 {
		goto bx
	}
	bU = 0
by:
	ae = bU
	goto q
bv:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = dG
	s = K
	bE = I
	bF = bD
	bG = I
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto bA
	}
	N = -1
bB:
	bH = 0
	bI = 16
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	P = int32(uint32(O) >> (uint(bI) % 32))
	if P != 0 {
		goto bC
	}
	bJ = bH
bD:
	bK = 0
	if P != 0 {
		goto bE
	}
	Q = O
bF:
	R = int32(uint32(Q) >> 8)
	if R != 0 {
		goto bG
	}
	bL = bK
bH:
	if R != 0 {
		goto bI
	}
	S = Q
bJ:
	T = int32(uint32(S) >> 4)
	if T != 0 {
		goto bK
	}
	bM = 0
bL:
	if T != 0 {
		goto bM
	}
	U = S
bN:
	V = int32(uint32(U) >> 2)
	if V != 0 {
		goto bO
	}
	bN = 0
bP:
	if V != 0 {
		goto bQ
	}
	bO = U
bR:
	if s != 0 {
		goto bS
	}
	bP = bJ | base.B2i32(O != bK) | bL | bM | bN + base.B2i32(1 < uint32(bO))
bT:
	bQ = (N^-1)&32 + bE + bP
	bR = 1
	bS = bF - bR
	if bS != 0 {
		L = L + 4
		s = s - bR
		bE = bQ
		bF = bS
		bG = N
		goto bz
	}
	bT = bQ
	goto bw
bA:
	N = bG
	goto bB
bC:
	bJ = bI
	goto bD
bE:
	Q = P
	goto bF
bG:
	bL = 8
	goto bH
bI:
	S = R
	goto bJ
bK:
	bM = 4
	goto bL
bM:
	U = T
	goto bN
bO:
	bN = 2
	goto bP
bQ:
	bO = V
	goto bR
bS:
	bP = bH
	goto bT
bx:
	bU = bT
	goto by
bc:
	ae = 0
	goto q
bd:
	bX = bW
	goto be
bf:
	Y = X
	goto bg
bh:
	bY = 8
	goto bi
bj:
	aa = Z
	goto bk
bl:
	bZ = 4
	goto bm
bn:
	ac = ab
	goto bo
bp:
	b0 = 2
	goto bq
br:
	b1 = ad
	goto bs
c:
	if l6 != 0 {
		goto bU
	}
t:
	c = 0
	goto b
X:
	ag = -1
	goto g
Y:
	ag = 0
	goto g
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < b6 {
		goto bV
	}
	if b6 != 1 {
		goto bW
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ah = dP
u:
	b7 = ah
	goto aa
bV:
	ah = -1
	goto u
bW:
	ah = 0
	goto u
ac:
	m.StepsLeft = b - 1
	dW = Fn6447(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 0 {
		goto ad
	}
	goto c
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < b8 {
		goto bX
	}
	co = ai
bY:
	if aj != 0 {
		goto bZ
	}
	cp = 0
b0:
	aD = cp
	goto h
bX:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = d1
	t = ak
	b9 = ai
	ca = b8
	cb = ai
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto b2
	}
	am = -1
b3:
	cc = 0
	cd = 16
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = int32(uint32(an) >> (uint(cd) % 32))
	if ao != 0 {
		goto b4
	}
	ce = cc
b5:
	cf = 0
	if ao != 0 {
		goto b6
	}
	ap = an
b7:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto b8
	}
	cg = cf
b9:
	if aq != 0 {
		goto ca
	}
	ar = ap
cb:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto cc
	}
	ch = 0
cd:
	if as != 0 {
		goto ce
	}
	at = ar
cf:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto cg
	}
	ci = 0
ch:
	if au != 0 {
		goto ci
	}
	cj = at
cj:
	if t != 0 {
		goto ck
	}
	ck = ce | base.B2i32(an != cf) | cg | ch | ci + base.B2i32(1 < uint32(cj))
cl:
	cl = (am^-1)&32 + b9 + ck
	cm = 1
	cn = ca - cm
	if cn != 0 {
		al = al + 4
		t = t - cm
		b9 = cl
		ca = cn
		cb = am
		goto b1
	}
	co = cl
	goto bY
b2:
	am = cb
	goto b3
b4:
	ce = cd
	goto b5
b6:
	ap = ao
	goto b7
b8:
	cg = 8
	goto b9
ca:
	ar = aq
	goto cb
cc:
	ch = 4
	goto cd
ce:
	at = as
	goto cf
cg:
	ci = 2
	goto ch
ci:
	cj = au
	goto cj
ck:
	ck = cc
	goto cl
bZ:
	cp = co
	goto b0
af:
	aD = 0
	goto h
ag:
	cs = cr
	goto ah
ai:
	ax = aw
	goto aj
ak:
	ct = 8
	goto al
am:
	az = ay
	goto an
ao:
	cu = 4
	goto ap
aq:
	aB = aA
	goto ar
as:
	cv = 2
	goto at
au:
	cw = aC
	goto av
aw:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < cx {
		goto cm
	}
	if cx != 1 {
		goto cn
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aE = d4
v:
	if uint32(bc) <= uint32(aE) {
		goto ay
	}
	goto ax
cm:
	aE = -1
	goto v
cn:
	aE = 0
	goto v
aA:
	w = -1
	goto i
aB:
	w = 0
	goto i
aC:
	cB = g & 2147483646
	v = g<<2 + cA - 8
	cC = g
	do = dn
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(v+4))))
	dp = 32
	e8 = base.I64_rem_u_s(e7|do<<(uint(dp)%64), ba)
	bb = base.I64_rem_u_s(e6|e8<<(uint(dp)%64), ba)
	cD = 2
	cE = cC - cD
	cF = cB - cD
	if cF != 0 {
		cB = cF
		v = v - 8
		cC = cE
		do = bb
		goto co
	}
	if g&1 == 0 {
		dr = bb
		goto aE
	}
	cG = cE
	dq = bb
	goto aD
aN:
	m.StepsLeft = b - 1
	em = Fn6875(m, l0, l1, l6)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		goto ab
	}
	goto c
cp:
	m.StepsLeft = b - 1
	ec = Fn6447(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if l6 != 0 {
		goto cq
	}
w:
	if ec != 0 {
		goto m
	}
	c = 0
	goto b
x:
	goto cp
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < cJ {
		goto cr
	}
	if cJ != 1 {
		goto cs
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aG = d8
y:
	if uint32(aG+k) < uint32(aF*aF) {
		goto x
	}
	goto aI
cr:
	aG = -1
	goto y
cs:
	aG = 0
	goto y
j:
	cN = cI - 1
	if cN != 0 {
		x = x + 2
		cI = cN
		goto aG
	}
	goto x
aJ:
	if uint32(cK) < 2 {
		goto aK
	}
	goto j
aL:
	aH = -1
	goto k
aM:
	aH = 0
	goto k
cq:
	cO = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if cO != 0 {
		goto ct
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cP = ee - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = cP
	aI = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	y = *(*int32)(unsafe.Add(a, uint32(ef+cP<<2)))
	if uint32(aI) <= uint32(y) {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	z = aI - y
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = aJ - z
	aK = 1
	cQ = (aJ - aK) & 15
	if z&aK == 0 {
		aM = z
		aN = cQ
		goto A
	}
	aL = 1
	cR = z - aL
	if aJ&15 != aL {
		aM = cR
		aN = cQ - aL
		goto A
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eh
	aM = cR
	aN = 15
A:
	if aI == y+aK {
		goto z
	}
	cS = aM
	aO = aN
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		goto cv
	}
	aP = aO - 1
cw:
	if aP != 0 {
		goto cx
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = el
	cT = 15
cy:
	cU = cS - 2
	if cU != 0 {
		cS = cU
		aO = cT
		goto cu
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = y
	goto w
ct:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = cO - 1
	goto w
cv:
	ei = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ej
	aP = 15
	goto cw
cx:
	cT = aP - 1
	goto cy
bU:
	cV = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if cV != 0 {
		goto cz
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cW = eo - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = cW
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	A = *(*int32)(unsafe.Add(a, uint32(ep+cW<<2)))
	if uint32(aQ) <= uint32(A) {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	B = aQ - A
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = aR - B
	aS = 1
	cX = (aR - aS) & 15
	if B&aS == 0 {
		aU = B
		aV = cX
		goto C
	}
	aT = 1
	cY = B - aT
	if aR&15 != aT {
		aU = cY
		aV = cX - aT
		goto C
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = er
	aU = cY
	aV = 15
C:
	if aQ == A+aS {
		goto B
	}
	cZ = aU
	aW = aV
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == 0 {
		goto cB
	}
	aX = aW - 1
cC:
	if aX != 0 {
		goto cD
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ev
	c0 = 15
cE:
	c1 = cZ - 2
	if c1 != 0 {
		cZ = c1
		aW = c0
		goto cA
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = A
	goto t
cz:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = cV - 1
	goto t
cB:
	es = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = et
	aX = 15
	goto cC
cD:
	c0 = aX - 1
	goto cE
d:
	aY = d + 1
	if l2 == 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	eD = Fn6425(m, E, l0)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto cG
	}
	c5 = F
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	m.StepsLeft = b - 1
	eF = Fn7212(m, l0, 1, l6, h, l5)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	switch eF + 1 {
	case 0:
		c = h
		goto b
	case 1:
		n = h
		d = aY
		goto f
	default:
	}
	m.StepsLeft = b - 1
	eH = Fn7212(m, E, 1, l6, 0, l5)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	switch eH + 1 {
	case 0:
		c = h
		goto b
	case 1:
		n = h
		d = aY
		goto f
	default:
	}
	if l5 == 0 {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch eJ - 1 {
	case 0:
		goto cI
	case 1:
		goto cJ
	default:
		c = h
		goto b
	}
aR:
	ez = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	eA = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, 0, d, l5)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		c = c2
		goto b
	}
	goto d
aQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c3 == 0 {
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	m.T0[c3].(func(*base.Module, int32, int32, int32))(m, 0, d, ex)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto d
cF:
	aZ = 0
	m.StepsLeft = b - 1
	c4 = Fn7212(m, l0, F, l6, aZ, l5)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if c4 == 0 {
		n = aZ
		d = aY
		goto f
	}
	if c4 == -1 {
		c = aZ
		goto b
	}
	c = 1
	goto b
cG:
	c = 0
	goto b
e:
	c7 = 1
	c8 = c5 - c7
	if c8 != 0 {
		c5 = c8
		goto cH
	}
	goto aP
cJ:
	eM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, 2, d, l5)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		c = h
		goto b
	}
	goto e
cI:
	c6 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c6 == 0 {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32, int32, int32))(m, 2, d, eK)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto e
aO:
	c9 = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if c9 != 0 {
		goto cK
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	da = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = da
	a0 = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	C = *(*int32)(unsafe.Add(a, uint32(eR+da<<2)))
	if uint32(a0) <= uint32(C) {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	D = a0 - C
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = a1 - D
	a2 = 1
	db = (a1 - a2) & 15
	if D&a2 == 0 {
		a4 = D
		a5 = db
		goto E
	}
	a3 = 1
	dc = D - a3
	if a1&15 != a3 {
		a4 = dc
		a5 = db - a3
		goto E
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eT
	a4 = dc
	a5 = 15
E:
	if a0 == C+a2 {
		goto D
	}
	dd = a4
	a6 = a5
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == 0 {
		goto cM
	}
	a7 = a6 - 1
cN:
	if a7 != 0 {
		goto cO
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eX
	de = 15
cP:
	df = dd - 2
	if df != 0 {
		dd = df
		a6 = de
		goto cL
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = C
	goto l
cK:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = c9 - 1
	goto l
cM:
	eU = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eV
	a7 = 15
	goto cN
cO:
	de = a7 - 1
	goto cP
}
func Fn7609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bh, k, ak, bi, bj, e, c, t, al, am, bk, l, bl, G, an, ao int32
	var H, u, I, J, ap, aq, K, ar, as, at, au, av, aw, bm, bn, bo int32
	var ax, ay, v, L, f, az, aA, g, aB, h, aC, w, bp, aD, bq, aE int32
	var br, aF, bs, x, N, aG, aH, y, aI, aJ, bt, O, aK, aL, j, P int32
	var Q, aM, aN, aO, R, S, z, aP, A, B, T, n, o, U, C, D int32
	var aQ, aR, p, E, bu, q, aS, V, aT, aU, bv, W, r, bw, X, Y int32
	var aV, aW, aX, Z, aY, aa, ab, aZ, ac, a0, a1, bx, a2, a3, a4, i int32
	var a5, a6, ad, a7, a8, d, by, bz, a9, ba, bA, bB, bC, ae, af, bD int32
	var bE, bF, bG, s, bb, bc, bH, bI, ag, bd, F, bJ, bK, be, bL, bM int32
	var bf, ah, bg, bN, ai, aj int32
	bh = m.G0
	k = bh - 2096
	m.G0 = k
	ak = -1
	if l1 == 0 {
		ai = k
		aj = ak
		goto d
	}
	m.StepsLeft = a - 1
	bi = Fn6662(m, k+20, l1, l2)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		ai = k
		aj = ak
		goto d
	}
	e = l0
	c = k
	t = 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 46
	m.StepsLeft = a - 1
	am = Fn17662(m, e, al)
	b = m.M
	a = m.StepsLeft
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bk == al {
		goto j
	}
	l = 0
k:
	if l != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	bl = Fn17670(m, e)
	b = m.M
	a = m.StepsLeft
	G = bl
m:
	an = 8897203
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ao == 0 {
		goto n
	}
	H = e + 1
	u = an
	I = 3
	J = ao
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = 0
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if base.B2i32(I == ap)|(base.B2i32(J != aq)|base.B2i32(aq == ap)) != 0 {
		at = u
		au = J
		goto p
	}
	K = 1
	ar = u + K
	as = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if as != 0 {
		H = H + K
		u = ar
		I = I - K
		J = as
		goto o
	}
	at = ar
	au = 0
p:
	av = at
	aw = au
q:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if aw-bm != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 512
	ay = 4
	v = e + ay
	L = c + 48
	f = 0
	az = c + 16
	aA = *(*int32)(unsafe.Add(b, uint32(az)))
	g = G - ay
	if g == f {
		goto e
	}
	aB = g & 3
	if 4 <= uint32(g) {
		goto s
	}
	aG = f
	aH = f
t:
	y = aG
	aI = aH
	aJ = aB
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(y+v))))
	if bt == 45 {
		goto v
	}
	O = aI
w:
	aK = 1
	aL = aJ - aK
	if aL != 0 {
		y = y + aK
		aI = O
		aJ = aL
		goto u
	}
	j = O
x:
	if j == 0 {
		goto e
	}
	if uint32(aA) < uint32(j) {
		i = f
		goto b
	}
	P = 0
	Q = L
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*int8)(unsafe.Add(b, uint32(P+v))))
	if aM < 0 {
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(Q))) = aM
	aN = P + 1
	if j != aN {
		P = aN
		Q = Q + 4
		goto y
	}
	R = j
	S = j + 1
z:
	if uint32(S) < uint32(g) {
		goto A
	}
	a4 = R
B:
	*(*int32)(unsafe.Add(b, uint32(az))) = a4
	i = 1
b:
	a5 = i
C:
	if a5 == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if a6 == 0 {
		F = t
		goto g
	}
	ad = L
	a7 = a6
	a8 = t
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(ad)))
	if uint32(d) <= 127 {
		goto E
	}
	if uint32(d) <= 2047 {
		goto F
	}
	if uint32(d) <= 65535 {
		goto G
	}
	if 1114111 < uint32(d) {
		goto f
	}
	ae = 63
	af = 128
	bD = d&ae | af
	*(*uint8)(unsafe.Add(b, uint32(c)+13)) = uint8(bD)
	bE = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(bE)
	bF = int32(uint32(d)>>6)&ae | af
	*(*uint8)(unsafe.Add(b, uint32(c)+12)) = uint8(bF)
	bG = int32(uint32(d)>>12)&ae | af
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(bG)
	s = 4
c:
	bb = c + 10
	bc = 0
	*(*uint8)(unsafe.Add(b, uint32(s+bb))) = uint8(bc)
	m.StepsLeft = a - 1
	bH = Fn6669(m, c+20, bb, s)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto H
	}
	ag = bc
I:
	bd = a7 - 1
	if bd != 0 {
		ad = ad + 4
		a7 = bd
		a8 = ag
		goto D
	}
	F = ag
g:
	if l != 0 {
		goto J
	}
	m.StepsLeft = a - 1
	bL = Fn6668(m, c+20, 0, 1)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto K
	}
	bf = 0
L:
	ah = c
	bg = bf
M:
	m.StepsLeft = a - 1
	Fn6671(m, ah+20)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ai = ah
	aj = bg
d:
	m.G0 = ai + 2096
	m.StepsLeft = a
	return aj
a:
	m.StepsLeft = a
	return 0
f:
	ah = c
	bg = -1
	goto M
j:
	l = am
	goto k
l:
	G = l - e
	goto m
n:
	av = an
	aw = 0
	goto q
r:
	m.StepsLeft = a - 1
	bn = Fn6669(m, c+20, e, G)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto N
	}
	ax = 0
O:
	F = ax
	goto g
N:
	ax = t
	goto O
P:
	a5 = 0
	goto C
e:
	aO = 0
	R = aO
	S = aO
	goto z
s:
	h = f
	aC = f
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = h + v
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bp == 45 {
		goto R
	}
	aD = aC
S:
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(w+1))))
	if bq == 45 {
		goto T
	}
	aE = aD
U:
	br = int32(*(*uint8)(unsafe.Add(b, uint32(w+2))))
	if br == 45 {
		goto V
	}
	aF = aE
W:
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(w+3))))
	if bs == 45 {
		goto X
	}
	x = aF
Y:
	N = h + 4
	if N != g&-4 {
		h = N
		aC = x
		goto Q
	}
	if aB == 0 {
		j = x
		goto x
	}
	aG = N
	aH = x
	goto t
R:
	aD = h
	goto S
T:
	aE = h + 1
	goto U
V:
	aF = h + 2
	goto W
X:
	x = h + 3
	goto Y
v:
	O = y
	goto w
A:
	z = R
	aP = S
	A = 0
	B = 72
	T = 128
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 1
	o = 36
	U = A
	C = aP
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C+v))))
	aQ = D - 65
	if uint32(aQ&255) <= 25 {
		p = aQ
		goto h
	}
	aR = D - 97
	if uint32(aR&255) <= 25 {
		p = aR
		goto h
	}
	if uint32((D-58)&255) < 246 {
		goto P
	}
	p = D - 22
h:
	E = 0
	bu = base.I32_div_u_s(U^-1, n)
	if uint32(bu) < uint32(p) {
		i = E
		goto b
	}
	q = n*p + U
	if uint32(B+26) <= uint32(o) {
		goto ab
	}
	aS = o + (0 - B)
ac:
	if uint32(o) <= uint32(B) {
		goto ad
	}
	V = aS
ae:
	if uint32(V) <= uint32(p) {
		goto af
	}
	bv = base.I32_div_u_s(q, int32(700))
	if A != 0 {
		goto ag
	}
	W = bv
ah:
	r = z + 1
	bw = base.I32_div_u_s(W, r)
	X = W + bw
	if uint32(X) < 456 {
		goto ai
	}
	Y = X
	aV = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = aV + 36
	aX = base.I32_div_u_s(Y, int32(35))
	if 15959 < uint32(Y) {
		Y = aX
		aV = aW
		goto aj
	}
	Z = aX
	aY = aW
ak:
	aa = base.I32_div_u_s(q, r)
	if base.B2i32(uint32(T^-1) < uint32(aa))|base.B2i32(uint32(aA) <= uint32(z)) != 0 {
		i = E
		goto b
	}
	ab = q - r*aa
	aZ = 2
	ac = L + ab<<(uint(aZ)%32)
	a0 = (z - ab) << (uint(aZ) % 32)
	if a0 != 0 {
		goto al
	}
am:
	a1 = aa + T
	*(*int32)(unsafe.Add(b, uint32(ac))) = a1
	bx = base.I32_div_u_s(Z*36&65532, (Z+38)&65535)
	a2 = 1
	a3 = C + a2
	if uint32(a3) < uint32(g) {
		z = r
		aP = a3
		A = ab + a2
		B = aY + bx
		T = a1
		goto Z
	}
	a4 = r
	goto B
ab:
	aS = 26
	goto ac
ad:
	V = 1
	goto ae
af:
	aT = 36 - V
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aT)*base.I64_extend_i32_u(n))>>32)) != 0 {
		i = E
		goto b
	}
	aU = C + 1
	if uint32(aU) < uint32(g) {
		n = n * aT
		o = o + 36
		U = q
		C = aU
		goto aa
	}
	i = E
	goto b
ag:
	W = int32(uint32(q-A) >> 1)
	goto ah
ai:
	Z = X
	aY = 0
	goto ak
al:
	base.MemoryCopy(m, ac+4, ac, a0)
	goto am
E:
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(d)
	s = 1
	goto c
F:
	by = d&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(by)
	bz = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(bz)
	s = 2
	goto c
G:
	a9 = 63
	ba = 128
	bA = d&a9 | ba
	*(*uint8)(unsafe.Add(b, uint32(c)+12)) = uint8(bA)
	bB = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(bB)
	bC = int32(uint32(d)>>6)&a9 | ba
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(bC)
	s = 3
	goto c
H:
	ag = a8
	goto I
J:
	m.StepsLeft = a - 1
	bJ = Fn6668(m, c+20, 46, 1)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto an
	}
	be = 0
ao:
	e = l + 1
	t = be
	goto i
an:
	be = F
	goto ao
K:
	bf = F
	goto L
}
func Fn7657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, F, c, G, s, t, d, l, n, i, H, I, o, J, K, L int32
	var e, N, u, j, O, P, p, Q, R, S, f, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, k, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, h, aW, aX, v, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, q, be, bf, bg, bh, bi, bj, bk int32
	var w, bl, x, bm, bn, bo, bp, y, bq, z, br, bs, bt, bu, bv, bw int32
	var bx, by, A, bz, B, C, bA, D int32
	var E int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, O, U, X, Z, ac, ae, ag, aj, am, ap, ar, at, av, az, aC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aH, aJ, aM, aP, aR, aU, a2, a5, a8, ba, bh, br, bv, bx
	r = 0
	F = m.G0
	c = F - 288
	m.G0 = c
	if l1 == r {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = G
h:
	if 0 < s {
		goto i
	}
j:
	m.G0 = c + 288
	m.StepsLeft = b
	return 1
g:
	s = -1
	goto h
i:
	t = l3 + 12
	d = l3 + 8
	l = l3 + 6
	n = l3 + 4
	i = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 8986334
	m.StepsLeft = b - 1
	H = Fn6312(m, l2, 8977258, c+256)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	if base.B2i32(l1 == o)|base.B2i32(i < o) != 0 {
		e = o
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J <= i {
		e = 0
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+i<<2)))
	e = L
e:
	if e == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	u = N
m:
	if 0 < u {
		goto n
	}
o:
	C = i + 1
	if l1 == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = bA
q:
	if C < D {
		i = C
		goto k
	}
	goto j
a:
	m.StepsLeft = b
	return 0
l:
	u = -1
	goto m
n:
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = l3 + 2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 8986334
	m.StepsLeft = b - 1
	O = Fn6312(m, l2, 8977246, c+240)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = 0
	if base.B2i32(e == p)|base.B2i32(j < p) != 0 {
		f = p
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q <= j {
		f = 0
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+j<<2)))
	f = S
f:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	switch T {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
v:
	A = j + 1
	if e == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	B = bz
x:
	if A < B {
		j = A
		goto r
	}
	goto o
b:
	m.StepsLeft = b - 1
	bx = Fn6300(m, l2, 8986308)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 8986334
	m.StepsLeft = b - 1
	ae = Fn6312(m, l2, 8977142, c+224)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 8986334
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l
	m.StepsLeft = b - 1
	ag = Fn6312(m, l2, 8501794, c+208)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn6300(m, l2, 8977678)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if al != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 8986334
	m.StepsLeft = b - 1
	at = Fn6312(m, l2, 8970176, c+176)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 8986334
	m.StepsLeft = b - 1
	av = Fn6312(m, l2, 8944170, c+160)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn7516(m, l2, k+4)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	az = Fn6300(m, l2, 8986308)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aB != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 8986334
	m.StepsLeft = b - 1
	aJ = Fn6312(m, l2, 8970201, c+128)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aL != 0 {
		goto B
	}
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8986334
	m.StepsLeft = b - 1
	aU = Fn6312(m, l2, 8977639, c+96)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 0
	if h == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aZ = Fn6599(m, c+280, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(c)+280))
	if uint64(E) <= 2 {
		goto E
	}
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a4 != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8986334
	m.StepsLeft = b - 1
	bc = Fn6312(m, l2, 8944107, c+48)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		goto b
	}
	q = h + 20
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	bf = Fn6515(m, l2, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bh = Fn6300(m, l2, 8986308)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8986334
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	bj = Fn6312(m, l2, 8944367, c+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj <= 0 {
		goto b
	}
	w = h + 28
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	x = Fn6538(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bn = Fn7533(m, x, c+272, c+276)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	y = Fn8798(m, 0, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if z == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	br = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, q, w, t, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8986334
	m.StepsLeft = b - 1
	Z = Fn6312(m, l2, 8943958, c+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	ac = Fn7452(m, l2, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8986334
	m.StepsLeft = b - 1
	U = Fn6312(m, l2, 8944507, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	X = Fn7452(m, l2, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 8986334
	m.StepsLeft = b - 1
	am = Fn6312(m, l2, 8977436, c+192)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	ap = Fn8468(m, l2, ao, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn6300(m, l2, 8986308)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 8986334
	m.StepsLeft = b - 1
	aC = Fn6312(m, l2, 8944789, c+144)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	aF = Fn7517(m, l2, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aH = Fn6300(m, l2, 8986308)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8986334
	m.StepsLeft = b - 1
	aM = Fn6312(m, l2, 8944507, c+112)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	aP = Fn7452(m, l2, aO)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn6300(m, l2, 8986308)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8801745)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11704(m, 13, 786690, v, v)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8986334
	a1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)<<2)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	a2 = Fn6312(m, l2, a1, c+80)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8986334
	m.StepsLeft = b - 1
	a5 = Fn6312(m, l2, 8943826, c - -64)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	a8 = Fn6515(m, l2, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ba = Fn6300(m, l2, 8986308)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto H
d:
	m.StepsLeft = b - 1
	bt = Fn6296(m, l2, 8986308, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	bv = Fn7652(m, l2, w, t)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
w:
	B = -1
	goto x
p:
	D = -1
	goto q
}
func Fn7973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bi, g, y, P, bj, h, bk, i, aj, z, A, ak, n, B, al int32
	var o, am, an, ao, ap, aq, Q, R, ar, as, at, au, av, C, D, r int32
	var e, S, T, E, s, bl, U, aw, ax, ay, t, V, az, j, F, aA int32
	var aB, bm, W, aC, bn, bo, bp, aD, aE, X, aF, G, Y, aG, bq, aH int32
	var br, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, Z, bs, k, H, p, I int32
	var aR, q, aS, aT, aU, aV, aW, aa, ab, aX, aY, aZ, a0, a1, J, K int32
	var u, f, x, a2, a3, bt, a4, bu, bv, bw, a5, ac, a6, a7, ad, bx int32
	var a8, ae, a9, ba, v, l, by, bz, bb, bc, bA, c, L, af, bB, ag int32
	var bC, bD, w, ah, bE, N, bF, bd, d, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, O, bO, bP, bQ, bR, be, bS, bf, bT, bg int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, bh, b2, b3 int64
	ai = 0
	bi = m.G0
	g = bi - 16
	m.G0 = g
	if l0 == ai {
		goto k
	}
	P = 0
	bj = m.G0
	h = bj - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	if l1 == -1 {
		goto l
	}
	i = l1
m:
	aj = g + 12
	z = g + 8
	if 0 < i {
		goto n
	}
	a7 = 2
	m.StepsLeft = b - 1
	ad = Fn11706(m, a7, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ad == 0 {
		l = P
		goto d
	}
	a8 = ad
	ae = ad
	a9 = a7
o:
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(ba)
	if z == ba {
		v = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	v = ae
g:
	if aj == 0 {
		l = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = v
	l = v
d:
	m.G0 = h + 16
	if l == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = by
	bc = bz
q:
	bA = m.G0
	c = bA - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = l4
	L = 0
	if l6 <= L {
		O = L
		goto h
	}
	m.StepsLeft = b - 1
	af = Fn6988(m, l9, 8814400, l10)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if af == 0 {
		O = L
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn6984(m, af)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6726(m, af)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ag == 0 {
		O = L
		goto h
	}
	w = c + 32
	m.StepsLeft = b - 1
	ah = Fn8544(m, l8)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	N = 0
	if base.B2i32(ah == N)|N == N {
		goto r
	}
	bd = N
s:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(w))) = 8426038
	d = c + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8470027
	bG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bG
	bU = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8443497
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bH
	bW = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bX
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 156
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8716104
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bI
	bY = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bZ
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 152
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8527807
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bJ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	bK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bK
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = b3
	m.StepsLeft = b - 1
	bL = Fn6986(m, ag, l7, l6, w)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6985(m, ag)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	O = base.B2i32(bL != 0)
h:
	m.G0 = c + 160
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn11712(m, bO, bP, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bg = O
t:
	m.G0 = g + 16
	m.StepsLeft = b
	return bg
p:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	be = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, be, 8411217)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bf = 0
	m.StepsLeft = b - 1
	Fn11704(m, 35, 524323, bf, bf)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bg = be
	goto t
k:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	bb = y
	bc = y
	goto q
l:
	m.StepsLeft = b - 1
	bk = Fn17670(m, l0)
	a = m.M
	b = m.StepsLeft
	i = bk
	goto m
n:
	A = P
	ak = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = A + l0
	B = i - A
	if B <= 0 {
		goto v
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = al & 255
	if 0 <= al {
		C = o
		D = 1
		goto i
	}
	if o&224 == 192 {
		goto w
	}
	if o&240 == 224 {
		goto x
	}
	if o&248 != 240 {
		goto y
	}
	if uint32(B) < 4 {
		goto z
	}
	R = -3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ar&192 != 128 {
		r = R
		goto e
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if -65 < as {
		r = R
		goto e
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	if -65 < at {
		r = R
		goto e
	}
	au = ar<<12&258048 | o<<18&1835008
	if uint32(au-1114112) < 4293918720 {
		goto A
	}
	av = 63
	C = at&av | as&av<<6 | au
	D = 4
i:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = C
	r = D
e:
	e = r
b:
	if e < 0 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1114111 < uint32(aL) {
		goto C
	}
	if 65535 < uint32(aL) {
		goto D
	}
	aM = 2
E:
	aN = aM + ak
	aO = A + e
	if aO < i {
		A = aO
		ak = aN
		goto u
	}
	aP = 0
	aQ = aN + 2
	m.StepsLeft = b - 1
	Z = Fn11706(m, aQ, 8986334, aP)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if Z == 0 {
		l = aP
		goto d
	}
	k = Z
	H = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = H + l0
	I = i - H
	if I <= 0 {
		goto G
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = aR & 255
	if 0 <= aR {
		J = q
		K = 1
		goto j
	}
	if q&224 == 192 {
		goto H
	}
	if q&240 == 224 {
		goto I
	}
	if q&248 != 240 {
		goto J
	}
	if uint32(I) < 4 {
		goto K
	}
	ab = -3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aX&192 != 128 {
		u = ab
		goto f
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	if -65 < aY {
		u = ab
		goto f
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	if -65 < aZ {
		u = ab
		goto f
	}
	a0 = aX<<12&258048 | q<<18&1835008
	if uint32(a0-1114112) < 4293918720 {
		goto L
	}
	a1 = 63
	J = aZ&a1 | aY&a1<<6 | a0
	K = 4
j:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = J
	u = K
f:
	f = u
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 65536 <= uint32(x) {
		goto M
	}
	bv = int32(uint32(x) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = bw
	ac = k + 2
N:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(a5)
	a6 = H + f
	if a6 < i {
		k = ac
		H = a6
		goto F
	}
	a8 = ac
	ae = Z
	a9 = aQ
	goto o
v:
	e = 0
	goto b
w:
	if B == 1 {
		goto O
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if am&192 != 128 {
		goto P
	}
	an = o << 6 & 1984
	if uint32(an) < 128 {
		goto Q
	}
	C = am&63 | an
	D = 2
	goto i
O:
	e = -1
	goto b
P:
	e = -3
	goto b
Q:
	e = -4
	goto b
x:
	if uint32(B) < 3 {
		goto R
	}
	ao = -3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ap&192 != 128 {
		r = ao
		goto e
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if -65 < aq {
		r = ao
		goto e
	}
	Q = ap<<6&4032 | o<<12&61440
	if uint32(Q) < 2048 {
		goto S
	}
	if Q&63488 != 55296 {
		goto T
	}
	e = -2
	goto b
R:
	e = -1
	goto b
S:
	e = -4
	goto b
T:
	C = Q | aq&63
	D = 3
	goto i
y:
	e = -2
	goto b
z:
	e = -1
	goto b
A:
	e = -4
	goto b
B:
	S = 0
	if 1073741823 < uint32(i) {
		l = S
		goto d
	}
	T = i << 1
	E = T + 2
	if E < T {
		l = S
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn11706(m, E, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if s == 0 {
		l = S
		goto d
	}
	U = 1
	aw = int32(uint32(T-U)>>(uint(U)%32)) + U
	ax = aw & 3
	ay = 0
	if 4 <= uint32(i) {
		goto U
	}
	X = ay
V:
	aF = 1
	G = X + s
	Y = l0 + int32(uint32(X)>>(uint(aF)%32))
	aG = ax << (uint(aF) % 32)
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bq)
	aH = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(G+aH))) = uint8(br)
	aI = 2
	aJ = aG - aI
	if aJ != 0 {
		G = G + aI
		Y = Y + aH
		aG = aJ
		goto W
	}
X:
	aK = 0
	*(*uint16)(unsafe.Add(a, uint32(s+E-2))) = uint16(aK)
	if z == aK {
		v = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E
	v = s
	goto g
a:
	m.StepsLeft = b
	return 0
U:
	t = l0
	V = ay
	az = aw & -4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = V + s
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(F)
	aA = 2
	*(*uint8)(unsafe.Add(a, uint32(j+aA))) = uint8(F)
	aB = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(j+aB))) = uint8(bm)
	W = 4
	*(*uint8)(unsafe.Add(a, uint32(j+W))) = uint8(F)
	aC = 3
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(t+aB))))
	*(*uint8)(unsafe.Add(a, uint32(j+aC))) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(j+6))) = uint8(F)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t+aA))))
	*(*uint8)(unsafe.Add(a, uint32(j+5))) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(t+aC))))
	*(*uint8)(unsafe.Add(a, uint32(j+7))) = uint8(bp)
	aD = V + 8
	aE = az - W
	if aE != 0 {
		t = t + W
		V = aD
		az = aE
		goto Y
	}
	if ax == 0 {
		goto X
	}
	X = aD
	goto V
C:
	l = 0
	goto d
D:
	aM = 4
	goto E
G:
	f = 0
	goto c
H:
	if I == 1 {
		goto Z
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aS&192 != 128 {
		goto aa
	}
	aT = q << 6 & 1984
	if uint32(aT) < 128 {
		goto ab
	}
	J = aS&63 | aT
	K = 2
	goto j
Z:
	f = -1
	goto c
aa:
	f = -3
	goto c
ab:
	f = -4
	goto c
I:
	if uint32(I) < 3 {
		goto ac
	}
	aU = -3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aV&192 != 128 {
		u = aU
		goto f
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	if -65 < aW {
		u = aU
		goto f
	}
	aa = aV<<6&4032 | q<<12&61440
	if uint32(aa) < 2048 {
		goto ad
	}
	if aa&63488 != 55296 {
		goto ae
	}
	f = -2
	goto c
ac:
	f = -1
	goto c
ad:
	f = -4
	goto c
ae:
	J = aa | aW&63
	K = 3
	goto j
J:
	f = -2
	goto c
K:
	f = -1
	goto c
L:
	f = -4
	goto c
M:
	a2 = x - 65536
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a2
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(x)
	a3 = 8
	bt = int32(uint32(x)>>(uint(a3)%32))&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bt)
	a4 = int32(uint32(a2) >> 10)
	bu = int32(uint32(a4+55296) >> (uint(a3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bu)
	a5 = a4
	ac = k + 4
	goto N
r:
	m.StepsLeft = b - 1
	bF = Fn17670(m, ah)
	a = m.M
	b = m.StepsLeft
	bd = bF
	goto s
}
func Fn8774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aq, p, o, ar, as, S, at, au, av, T, aw, G, ax, U, ay int32
	var V, W, H, t, O, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, y, u, X, I, d, aP, Y, aQ, w, aR, aS int32
	var J, aT, aU, aV, aW, aX, aY, Z, r, aZ, K, a0, a1, a2, a3, a4 int32
	var aa, e, a5, f, a6, g, a7, L, a8, a9, ab, ac, ad, P, q, ba int32
	var Q, bb, ae, s, bc, bd, be, bf, bg, bh, N, bi, bj, bk, bl, bm int32
	var bn, bo, af, z, R, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, ag, ah, ai, bD, bE, bF, bG, bH, bI, aj, bJ, bK, x int32
	var h, i, j, k, l, n, bL, bM, ak, bN, A, B, C, D, E, F int32
	var bO, bP, bQ, bR, bS, bT, v, bU, al, bV, am, bW, an, ao, bX, bY int32
	var bZ, b0, ap int32
	c = 0
	aq = m.G0
	p = aq - 48
	m.G0 = p
	*(*int32)(unsafe.Add(b, uint32(p)+44)) = c
	*(*int32)(unsafe.Add(b, uint32(p)+40)) = c
	if l1 != 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8432575)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 786690, S, S)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	ap = c
n:
	m.G0 = p + 48
	m.StepsLeft = a
	return ap
o:
	if l3 == 2 {
		V = c
		goto i
	}
	au = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if au != 0 {
		goto p
	}
	G = c
q:
	if l3 != 0 {
		V = G
		goto i
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if ax == 0 {
		H = G
		t = c
		O = 8405035
		goto h
	}
	m.StepsLeft = a - 1
	U = Fn8104(m, l1, p+44)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if U != 0 {
		H = G
		t = U
		O = 8405035
		goto h
	}
	v = 0
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, al, 8432575)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524304, am, am)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	an = al
	ao = v
r:
	bX = *(*int32)(unsafe.Add(b, uint32(p)+44))
	m.StepsLeft = a - 1
	Fn11712(m, bX, ao, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(p)+40))
	m.StepsLeft = a - 1
	Fn11710(m, bZ, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ap = an
	goto n
l:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if o != 0 {
		goto o
	}
	goto m
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	az = Fn6303(m, l0, l2, 128)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		v = t
		goto d
	}
	m.StepsLeft = a - 1
	aB = Fn8024(m, o)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(p)+36)) = aB
	*(*int32)(unsafe.Add(b, uint32(p)+32)) = O
	m.StepsLeft = a - 1
	aD = Fn6312(m, l0, 8980980, p+32)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD <= 0 {
		v = t
		goto d
	}
	if t != 0 {
		goto s
	}
t:
	if H != 0 {
		goto u
	}
v:
	y = m.G0
	u = y + -64
	m.G0 = u
	X = 0
	*(*int32)(unsafe.Add(b, uint32(u)+60)) = X
	if o == X {
		goto w
	}
	I = 524291
	m.StepsLeft = a - 1
	d = Fn6398(m)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if d != 0 {
		goto x
	}
	Y = I
y:
	h = Y
	i = c
	j = 0
	k = c
	l = c
	n = c
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8432530)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, h, ak, ak)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	A = 0
	B = i
	C = j
	D = k
	E = l
	F = n
f:
	m.StepsLeft = a - 1
	Fn6468(m, B)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, D)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, E)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(b, uint32(u)+60))
	m.StepsLeft = a - 1
	Fn11712(m, bR, F, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6401(m, C)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.G0 = u - -64
	if A != 0 {
		an = 1
		ao = t
		goto r
	}
	v = t
	goto d
i:
	if l3 == 1 {
		goto z
	}
	W = 8473946
A:
	H = V
	t = c
	O = W
	goto h
p:
	av = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	m.StepsLeft = a - 1
	T = Fn8100(m, l1, av, p+40)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if T == 0 {
		v = c
		goto d
	}
	G = T
	goto q
z:
	W = 8405050
	goto A
s:
	*(*int32)(unsafe.Add(b, uint32(p)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(p)+20)) = 8986334
	m.StepsLeft = a - 1
	aF = Fn6312(m, l0, 8977090, p+16)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF <= 0 {
		v = t
		goto d
	}
	aH = *(*int32)(unsafe.Add(b, uint32(p)+44))
	m.StepsLeft = a - 1
	aI = Fn7151(m, l0, aH, t, l2+4)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		v = t
		goto d
	}
	goto t
u:
	*(*int32)(unsafe.Add(b, uint32(p))) = l2
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = 8986334
	m.StepsLeft = a - 1
	aK = Fn6312(m, l0, 8977921, p)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK <= 0 {
		v = t
		goto d
	}
	aM = *(*int32)(unsafe.Add(b, uint32(p)+40))
	m.StepsLeft = a - 1
	aN = Fn7151(m, l0, aM, H, l2+4)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		v = t
		goto d
	}
	goto v
x:
	aQ = *(*int32)(unsafe.Add(b, uint32(o)+20))
	if aQ != 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(o)))
	aa = *(*int32)(unsafe.Add(b, uint32(a4)+4))
	m.StepsLeft = a - 1
	e = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if e == 0 {
		x = I
		goto e
	}
	m.StepsLeft = a - 1
	f = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if f == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	g = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if g == 0 {
		goto D
	}
	L = 524304
	m.StepsLeft = a - 1
	a8 = Fn8029(m, o, e, f, g, d)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		h = L
		i = e
		j = d
		k = f
		l = g
		n = c
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if ab == 0 {
		h = L
		i = e
		j = d
		k = f
		l = g
		n = c
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(o)+12))
	ad = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if ad == 0 {
		h = L
		i = e
		j = d
		k = f
		l = g
		n = c
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(o)+28))
	m.StepsLeft = a - 1
	q = Fn6899(m, o, ab, P, y+-4, d)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if q == 0 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(b, uint32(o)+32))
	if Q != 0 {
		goto F
	}
	ae = 0
G:
	s = 524320
	m.StepsLeft = a - 1
	bc = Fn6303(m, l0, l2, 128)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		h = s
		i = e
		j = d
		k = f
		l = g
		n = q
		goto b
	}
	m.StepsLeft = a - 1
	be = Fn6530(m, aa)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(u)+16)) = be
	m.StepsLeft = a - 1
	bg = Fn6312(m, l0, 8958096, y+-48)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg <= 0 {
		h = s
		i = e
		j = d
		k = f
		l = g
		n = q
		goto b
	}
	if aa == 407 {
		goto H
	}
	m.StepsLeft = a - 1
	bx = Fn7152(m, l0, 8848209, e, l2)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		h = s
		i = e
		j = d
		k = f
		l = g
		n = q
		goto b
	}
I:
	m.StepsLeft = a - 1
	bz = Fn7152(m, l0, 8945590, f, l2)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		h = s
		i = e
		j = d
		k = f
		l = g
		n = q
		goto b
	}
	m.StepsLeft = a - 1
	bB = Fn7152(m, l0, 8945584, g, l2)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		h = s
		i = e
		j = d
		k = f
		l = g
		n = q
		goto b
	}
	ag = *(*int32)(unsafe.Add(b, uint32(u)+60))
	if ag != 0 {
		goto J
	}
K:
	m.StepsLeft = a - 1
	bF = Fn7152(m, l0, 8943877, ad, l2)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		h = s
		i = e
		j = d
		k = f
		l = g
		n = q
		goto b
	}
	if ac != 0 {
		goto L
	}
j:
	aj = 1
	if Q == 0 {
		A = aj
		B = e
		C = d
		D = f
		E = g
		F = q
		goto f
	}
	m.StepsLeft = a - 1
	bJ = Fn8768(m, l0, 8848258, Q, ae, l2)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		A = aj
		B = e
		C = d
		D = f
		E = g
		F = q
		goto f
	}
	h = s
	i = e
	j = d
	k = f
	l = g
	n = q
	goto b
w:
	Y = 786690
	goto y
e:
	h = x
	i = 0
	j = d
	k = c
	l = c
	n = c
	goto b
B:
	w = 524320
	m.StepsLeft = a - 1
	aR = Fn6303(m, l0, l2, 128)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		x = w
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if J == 0 {
		x = w
		goto e
	}
	m.StepsLeft = a - 1
	aT = Fn6530(m, J)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(u)+48)) = aT
	m.StepsLeft = a - 1
	aV = Fn6312(m, l0, 8512391, y+-16)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV <= 0 {
		x = w
		goto e
	}
	m.StepsLeft = a - 1
	aX = Fn6312(m, l0, 8986308, 0)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX <= 0 {
		x = w
		goto e
	}
	Z = 0
	switch J - 713 {
	case 0:
		goto M
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		K = Z
		goto k
	case 2:
		goto N
	case 3:
		goto O
	case 8:
		goto P
	case 10:
		r = 12974160
		goto c
	case 13:
		goto Q
	case 14:
		goto R
	case 16:
		goto S
	case 17:
		goto T
	case 18:
		goto U
	case 19:
		goto V
	case 20:
		goto W
	case 21:
		goto X
	default:
	}
	switch J - 409 {
	case 0:
		goto Y
	default:
		K = Z
	case 6:
		goto Z
	}
k:
	if K == 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	a0 = Fn6303(m, l0, l2, 128)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		x = w
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(u)+32)) = K
	m.StepsLeft = a - 1
	a2 = Fn6312(m, l0, 8958306, y+-32)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 <= 0 {
		h = w
		i = c
		j = d
		k = c
		l = c
		n = c
		goto b
	}
	A = 1
	B = c
	C = d
	D = c
	E = c
	F = c
	goto f
c:
	aZ = *(*int32)(unsafe.Add(b, uint32(r)))
	K = aZ
	goto k
O:
	r = 12974272
	goto c
N:
	r = 12974264
	goto c
Z:
	r = 12974256
	goto c
M:
	r = 12974248
	goto c
Y:
	r = 12974240
	goto c
W:
	r = 12974232
	goto c
U:
	r = 12974224
	goto c
S:
	r = 12974216
	goto c
Q:
	r = 12974208
	goto c
P:
	r = 12974200
	goto c
X:
	r = 12974192
	goto c
V:
	r = 12974184
	goto c
T:
	r = 12974176
	goto c
R:
	r = 12974168
	goto c
aa:
	A = 1
	B = c
	C = d
	D = c
	E = c
	F = c
	goto f
C:
	h = I
	i = e
	j = d
	k = 0
	l = c
	n = c
	goto b
D:
	h = I
	i = e
	j = d
	k = f
	l = 0
	n = c
	goto b
E:
	h = L
	i = e
	j = d
	k = f
	l = g
	n = 0
	goto b
F:
	bb = *(*int32)(unsafe.Add(b, uint32(o)+36))
	ae = bb
	goto G
H:
	N = 0
	bi = *(*int32)(unsafe.Add(b, uint32(o)))
	bj = *(*int32)(unsafe.Add(b, uint32(bi)+4))
	if bj != 407 {
		z = N
		goto g
	}
	bk = *(*int32)(unsafe.Add(b, uint32(o)+44))
	if bk == 0 {
		z = N
		goto g
	}
	bl = *(*int32)(unsafe.Add(b, uint32(o)+48))
	if bl == 0 {
		z = N
		goto g
	}
	bm = *(*int32)(unsafe.Add(b, uint32(o)+52))
	if bm == 0 {
		goto ab
	}
	bn = *(*int32)(unsafe.Add(b, uint32(o)+56))
	if bn == 0 {
		z = N
		goto g
	}
	bo = *(*int32)(unsafe.Add(b, uint32(o)+60))
	if bo != 0 {
		goto ac
	}
	af = 683
ad:
	z = af
g:
	R = z
ae:
	if R == 0 {
		h = s
		i = e
		j = d
		k = f
		l = g
		n = q
		goto b
	}
	m.StepsLeft = a - 1
	bp = Fn6303(m, l0, l2, 128)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		h = s
		i = e
		j = d
		k = f
		l = g
		n = q
		goto b
	}
	m.StepsLeft = a - 1
	br = Fn6530(m, R)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(u))) = br
	m.StepsLeft = a - 1
	bt = Fn6312(m, l0, 8958080, u)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt <= 0 {
		h = s
		i = e
		j = d
		k = f
		l = g
		n = q
		goto b
	}
	m.StepsLeft = a - 1
	bv = Fn7152(m, l0, 8847951, e, l2)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto I
	}
	h = s
	i = e
	j = d
	k = f
	l = g
	n = q
	goto b
ab:
	R = 682
	goto ae
ac:
	af = 0
	goto ad
J:
	if P == 4 {
		goto af
	}
	ah = 8848490
ag:
	if P == 2 {
		goto ah
	}
	ai = ah
ai:
	m.StepsLeft = a - 1
	bD = Fn8768(m, l0, ai, ag, q, l2)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		h = s
		i = e
		j = d
		k = f
		l = g
		n = q
		goto b
	}
	goto K
af:
	ah = 8848510
	goto ag
ah:
	ai = 8848536
	goto ai
L:
	m.StepsLeft = a - 1
	bH = Fn7152(m, l0, 8943715, ac, l2)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		h = s
		i = e
		j = d
		k = f
		l = g
		n = q
		goto b
	}
	goto j
	goto j
}
func Fn8891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var N, O, d, k, l, n, P, t, Q, u, R, v, w, x, S, e int32
	var aw, j, y, ax, ay, T, az, aA, z, aB, U, aC, V, W, X, o int32
	var Y, Z, aa, ab, p, g, ac, ad, ae, af, A, f, aD, B, aE, aF int32
	var aG, aH, C, D, E, F, aI, ag, ah, ai, q, aj, ak, al, am, an int32
	var r, h, ao, ap, aq, ar, G, c, aJ, H, aK, aL, aM, aN, I, J int32
	var K, i, aO, aP, L, aQ, aR, aS, as, aT, at, aU, au, av, s int32
	N = 0
	if base.B2i32(l0 == N)|base.B2i32(l2 == N) != 0 {
		s = -1
		goto a
	}
	if base.B2i32(l1 == 128)|base.B2i32(l1 == 256)|base.B2i32(l1 == 192) == 0 {
		goto d
	}
	if l1 == 128 {
		goto e
	}
	if l1 == 192 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 14
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 16711935
	k = 8
	l = 24
	n = base.I32_rotr(O&d, k) | base.I32_rotr(O, l)&d
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = base.I32_rotr(P&d, k) | base.I32_rotr(P, l)&d
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = t
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = base.I32_rotr(Q&d, k) | base.I32_rotr(Q, l)&d
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = u
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = base.I32_rotr(R&d, k) | base.I32_rotr(R, l)&d
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = v
	if l1 == 128 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = 16711935
	Y = 8
	Z = 24
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = base.I32_rotr(X&o, Y) | base.I32_rotr(X, Z)&o
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = base.I32_rotr(aa&o, Y) | base.I32_rotr(aa, Z)&o
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ab
	if l1 == 192 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = 16711935
	aj = 8
	ak = 24
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = base.I32_rotr(ai&q, aj) | base.I32_rotr(ai, ak)&q
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	am = base.I32_rotr(al&q, aj) | base.I32_rotr(al, ak)&q
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = am
	an = 0
	if l1 != 256 {
		s = an
		goto a
	}
	r = -192
	h = am
	ao = t
	ap = u
	aq = n
	ar = v
	G = 10818448
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = r + l2
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 1020
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>22)&H)+uint32(_consts[20]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&H)+uint32(_consts[17]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&H)+uint32(_consts[18]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h&255<<2)+uint32(_consts[19]))))
	I = aJ ^ (aK ^ (aL<<24 ^ aq ^ aM<<16 ^ aN<<8))
	*(*int32)(unsafe.Add(a, uint32(c+224))) = I
	J = ao ^ I
	*(*int32)(unsafe.Add(a, uint32(c+228))) = J
	K = J ^ ap
	*(*int32)(unsafe.Add(a, uint32(c+232))) = K
	i = K ^ ar
	*(*int32)(unsafe.Add(a, uint32(c+236))) = i
	if r == 0 {
		s = an
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[20]))))
	aP = *(*int32)(unsafe.Add(a, uint32(c+208)))
	L = 1020
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&L)+uint32(_consts[17]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&L)+uint32(_consts[18]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&L)+uint32(_consts[19]))))
	as = aO ^ (aP ^ aQ<<24 ^ aR<<16 ^ aS<<8)
	*(*int32)(unsafe.Add(a, uint32(c+240))) = as
	aT = *(*int32)(unsafe.Add(a, uint32(c+212)))
	at = aT ^ as
	*(*int32)(unsafe.Add(a, uint32(c+244))) = at
	aU = *(*int32)(unsafe.Add(a, uint32(c+216)))
	au = aU ^ at
	*(*int32)(unsafe.Add(a, uint32(c+248))) = au
	av = h ^ au
	*(*int32)(unsafe.Add(a, uint32(c+252))) = av
	r = r + 32
	h = av
	ao = J
	ap = K
	aq = I
	ar = i
	G = G + 4
	goto i
a:
	m.StepsLeft = b
	return s
d:
	m.StepsLeft = b
	return -2
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 10
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 12
	goto b
c:
	s = 0
	goto a
g:
	w = 10818448
	x = -160
	S = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l2 + x
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	j = *(*int32)(unsafe.Add(a, uint32(e+172)))
	y = 1020
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&y)+uint32(_consts[17]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&y)+uint32(_consts[18]))))
	T = 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[19]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&y)+uint32(_consts[20]))))
	z = aw ^ (ax<<24 ^ S ^ ay<<(uint(T)%32) ^ az<<8 ^ aA)
	*(*int32)(unsafe.Add(a, uint32(e+176))) = z
	aB = *(*int32)(unsafe.Add(a, uint32(e+164)))
	U = aB ^ z
	*(*int32)(unsafe.Add(a, uint32(e+180))) = U
	aC = *(*int32)(unsafe.Add(a, uint32(e+168)))
	V = aC ^ U
	*(*int32)(unsafe.Add(a, uint32(e+184))) = V
	*(*int32)(unsafe.Add(a, uint32(e+188))) = j ^ V
	W = x + T
	if W != 0 {
		w = w + 4
		x = W
		S = z
		goto j
	}
	goto c
h:
	p = -168
	g = ab
	ac = t
	ad = u
	ae = n
	af = v
	A = 10818448
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = p + l2
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	B = 1020
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>22)&B)+uint32(_consts[20]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>14)&B)+uint32(_consts[17]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&B)+uint32(_consts[18]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g&255<<2)+uint32(_consts[19]))))
	C = aD ^ (aE ^ (aF<<24 ^ ae ^ aG<<16 ^ aH<<8))
	*(*int32)(unsafe.Add(a, uint32(f+192))) = C
	D = ac ^ C
	*(*int32)(unsafe.Add(a, uint32(f+196))) = D
	E = D ^ ad
	*(*int32)(unsafe.Add(a, uint32(f+200))) = E
	F = E ^ af
	*(*int32)(unsafe.Add(a, uint32(f+204))) = F
	if p == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+184)))
	ag = aI ^ F
	*(*int32)(unsafe.Add(a, uint32(f+208))) = ag
	ah = g ^ ag
	*(*int32)(unsafe.Add(a, uint32(f+212))) = ah
	p = p + 24
	g = ah
	ac = D
	ad = E
	ae = C
	af = F
	A = A + 4
	goto k
}
func Fn8917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, ap, l, r, aq, ar, as, at, g, G, H, au, av, aw int32
	var ax, I, w, ay, n, h, az, aA, aB, aC, J, K, aD, aE, aF, aG int32
	var L, x, aH, aI, aJ, aK, N, O, P, Q, R, aL, aM, aN, aO, S int32
	var s, aP, T, o, U, aQ, aR, aS, aT, V, W, e, y, aU, aV, aW int32
	var aX, X, Y, Z, aa, ab, aY, aZ, a0, a1, ac, z, i, c, d, a2 int32
	var a3, a4, a5, ad, ae, A, a6, a7, a8, a9, t, B, C, ba, bb, bc int32
	var bd, af, u, ag, p, ah, ai, be, aj, bf, bg, ak, bh, bi, bj, D int32
	var v, bk, bl, bm, bn, bo, bp, bq, q, br, bs, bt, bu, al, bv, bw int32
	var am, bx, by, f, bz, bA, an, j int32
	var bB, bC, bD, ao, bE, bF, bG, bH, bI int64
	k = 0
	if base.B2i32(uint32(l5) < 16)|base.B2i32(uint32(l3) < uint32(l5)) != 0 {
		j = k
		goto c
	}
	if l1 != 0 {
		goto h
	}
	an = l5
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	j = 1
c:
	m.StepsLeft = b
	return j
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if E&16 != 0 {
		j = k
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if E&2 != 0 {
		goto j
	}
	switch F {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		j = k
		goto c
	}
b:
	if f == 0 {
		j = k
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	bA = bz | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(bA)
	an = f
	goto i
j:
	switch F {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
	default:
		j = k
		goto c
	}
	aP = m.G0
	T = 16
	o = aP - T
	m.G0 = o
	if l5 == T {
		goto p
	}
	W = l5 & 15
	if W != 0 {
		goto q
	}
	e = 16
r:
	y = l5 - e
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, y)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		z = 0
		goto f
	}
	X = 16 - e
	if X != 0 {
		goto s
	}
t:
	Y = 0
	Z = base.B2i32(e == Y)
	if Z == Y {
		goto u
	}
v:
	aa = l1 + y
	ab = aa - 16
	if Z == 0 {
		goto w
	}
x:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ab, o, 16)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto y
	}
	ac = 0
z:
	z = ac
f:
	m.G0 = o + 16
	f = z
	goto b
o:
	ay = m.G0
	n = ay - 16
	m.G0 = n
	h = l5 & 15
	if h == 0 {
		goto A
	}
	if l5 == 16 {
		goto B
	}
	x = l5 & -16
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, x)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		s = 0
		goto e
	}
	N = 16 - h
	if N != 0 {
		goto C
	}
D:
	O = 0
	P = base.B2i32(h == O)
	if P == O {
		goto E
	}
F:
	Q = l1 + x
	R = Q - 16
	if P == 0 {
		goto G
	}
H:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, R, n, 16)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto I
	}
	S = 0
J:
	s = S
e:
	m.G0 = n + 16
	f = s
	goto b
n:
	ap = m.G0
	l = ap - 16
	m.G0 = l
	r = l5 & -16
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto K
	}
	g = l5 & 15
	if g == 0 {
		w = r
		goto g
	}
	G = 16 - g
	if G != 0 {
		goto L
	}
M:
	if g != 0 {
		goto N
	}
O:
	H = 16
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1+r+g-H, l, H)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto P
	}
	I = 0
Q:
	w = I
g:
	m.G0 = l + 16
	f = w
	goto b
a:
	m.StepsLeft = b
	return 0
K:
	w = 0
	goto g
L:
	base.MemoryFill(m, g+l, int32(0), G)
	goto M
N:
	base.MemoryCopy(m, l, r+l4, g)
	goto O
P:
	I = l5
	goto Q
A:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto R
	}
	J = 0
S:
	s = J
	goto e
R:
	J = l5
	goto S
B:
	K = 16
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, K)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto T
	}
	L = 0
U:
	s = L
	goto e
T:
	L = K
	goto U
C:
	base.MemoryFill(m, h+n, int32(0), N)
	goto D
E:
	base.MemoryCopy(m, n, l4+x, h)
	goto F
G:
	base.MemoryCopy(m, Q, R, h)
	goto H
I:
	S = l5
	goto J
p:
	U = 16
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, U)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto V
	}
	V = 0
W:
	z = V
	goto f
V:
	V = U
	goto W
q:
	e = W
	goto r
s:
	base.MemoryFill(m, e+o, int32(0), X)
	goto t
u:
	base.MemoryCopy(m, o, l4+y, e)
	goto v
w:
	base.MemoryCopy(m, aa, ab, e)
	goto x
y:
	ac = l5
	goto z
m:
	m.StepsLeft = b - 1
	bx = Fn8918(m, l0, l4, l1, l5)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	f = bx
	goto b
l:
	if l5&15 == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bv = Fn8918(m, l0, l4, l1, l5)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = bv
Y:
	f = am
	goto b
k:
	i = m.G0
	c = i + -64
	m.G0 = c
	d = l5 & 15
	if d == 0 {
		goto Z
	}
	ae = d | 16
	if ae != l5 {
		goto aa
	}
	t = l1
	B = l4
ab:
	C = B + d
	bB = *(*int64)(unsafe.Add(a, uint32(C)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(C)))
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bE
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, C, 16)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto ac
	}
	if d != 0 {
		goto ad
	}
ae:
	af = 16 - d
	if af != 0 {
		goto af
	}
ag:
	u = l0 + 32
	ag = 0
	if d != 1 {
		goto ah
	}
	v = ag
ai:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+-32+v))))
	bm = bk ^ bl
	*(*uint8)(unsafe.Add(a, uint32(t+16+v))) = uint8(bm)
aj:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(u))) = bG
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, t, i+-32, 16)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto ak
	}
	bH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = bI
	q = l5
d:
	m.G0 = c - -64
	f = q
	goto b
Z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto al
	}
	ad = 0
am:
	q = ad
	goto d
al:
	ad = l5
	goto am
aa:
	A = l5 - ae
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, A)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		t = l1 + A
		B = l4 + A
		goto ab
	}
	q = 0
	goto d
ac:
	q = 0
	goto d
ad:
	base.MemoryCopy(m, i+-32, B, d)
	goto ae
af:
	base.MemoryCopy(m, i+-32+d, c+d, af)
	goto ag
ah:
	p = ag
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = t + p
	ai = c + p
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = i + -32 + p
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bg = be ^ bf
	*(*uint8)(unsafe.Add(a, uint32(ah+16))) = uint8(bg)
	ak = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ai+ak))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ak))))
	bj = bh ^ bi
	*(*uint8)(unsafe.Add(a, uint32(ah+17))) = uint8(bj)
	D = p + 2
	if l5&14 != D {
		p = D
		goto an
	}
	if l5&1 == 0 {
		goto aj
	}
	v = D
	goto ai
ak:
	q = 0
	goto d
X:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto ao
	}
	al = 0
ap:
	am = al
	goto Y
ao:
	al = l5
	goto ap
}
func Fn9049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	a := m.M
	var ao, b, Q, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, N, c, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, R, d, aV, q, S, T, aW, U, V, o, W int32
	var X, aX, aY, Y, Z, aa, ab, ac, ad, ae, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var g, r, s, t, u, v, w, x, h, i, y, z, A, B, C, D int64
	var E, j, bf, bg, O, P, bh, af, n, bi, p, bj, f, bk, ag, bl int64
	var bm, ah, bn, ai, bo, aj, bp, ak, bq, al, br, am, bs, an, bt, bu int64
	var bv, bw, bx, by, bz, bA, k, F, G, H, I, J, K, L, l int64
	ao = m.G0
	b = ao - 32
	m.G0 = b
	Q = l1 & 7
	if Q != 0 {
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
		*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
		*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
		*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(ar)
		as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
		*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(as)
		at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
		*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(at)
		au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(au)
		av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
		*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
		*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aw)
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
		*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
		*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ay)
		az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
		*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(az)
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(aA)
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aB)
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(aC)
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(aD)
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aE)
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		r = 56
		s = 65280
		t = 40
		u = 16711680
		v = 24
		w = 4278190080
		x = 8
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g<<(uint(r)%64) | g&s<<(uint(t)%64) | (g&u<<(uint(v)%64) | g&w<<(uint(x)%64)) | (int64(uint64(g)>>(uint(x)%64))&w | int64(uint64(g)>>(uint(v)%64))&u | (int64(uint64(g)>>(uint(t)%64))&s | int64(uint64(g)>>(uint(r)%64))))
		h = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = h<<(uint(r)%64) | h&s<<(uint(t)%64) | (h&u<<(uint(v)%64) | h&w<<(uint(x)%64)) | (int64(uint64(h)>>(uint(x)%64))&w | int64(uint64(h)>>(uint(v)%64))&u | (int64(uint64(h)>>(uint(t)%64))&s | int64(uint64(h)>>(uint(r)%64))))
	}
	if l3 != 0 {
		N = 0
		for {
			e--
			if e < 0 {
				e = base.StepsOut(m, e)
			}
			c = l2 + N
			if l2&7 != 0 {
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aF)
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
				*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aG)
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
				*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aH)
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
				*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aI)
				aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aJ)
				aK = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aK)
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aL)
				aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aM)
				aN = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
				*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aN)
				aO = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
				*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aO)
				aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
				*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aP)
				aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
				*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aQ)
				aR = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aR)
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aS)
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aT)
				aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aU)
			} else {
				i = *(*int64)(unsafe.Add(a, uint32(c)))
				y = 56
				z = 65280
				A = 40
				B = 16711680
				C = 24
				D = 4278190080
				E = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = i<<(uint(y)%64) | i&z<<(uint(A)%64) | (i&B<<(uint(C)%64) | i&D<<(uint(E)%64)) | (int64(uint64(i)>>(uint(E)%64))&D | int64(uint64(i)>>(uint(C)%64))&B | (int64(uint64(i)>>(uint(A)%64))&z | int64(uint64(i)>>(uint(y)%64))))
				j = *(*int64)(unsafe.Add(a, uint32(c+8)))
				*(*int64)(unsafe.Add(a, uint32(b))) = j<<(uint(y)%64) | j&z<<(uint(A)%64) | (j&B<<(uint(C)%64) | j&D<<(uint(E)%64)) | (int64(uint64(j)>>(uint(E)%64))&D | int64(uint64(j)>>(uint(C)%64))&B | (int64(uint64(j)>>(uint(A)%64))&z | int64(uint64(j)>>(uint(y)%64))))
			}
			R = 16
			d = b + R
			aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
			q = b
			S = R
			T = aV
			for {
				e--
				if e < 0 {
					e = base.StepsOut(m, e)
				}
				aW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
				U = aW ^ T&255
				V = l0 + U&15<<4
				bf = *(*int64)(unsafe.Add(a, uint32(V)+8))
				bg = *(*int64)(unsafe.Add(a, uint32(V)))
				O = bg
				P = bf
				o = 14
				W = U
				for {
					e--
					if e < 0 {
						e = base.StepsOut(m, e)
					}
					X = l0 + W&-16
					bh = *(*int64)(unsafe.Add(a, uint32(X)))
					af = 4
					n = bh ^ int64(uint64(O)>>(uint(af)%64))
					bi = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&15<<2)+uint32(_consts[21]))))
					p = n ^ bi<<32
					bj = *(*int64)(unsafe.Add(a, uint32(X)+8))
					f = bj ^ (O<<60 | int64(uint64(P)>>(uint(af)%64)))
					if o != -1 {
						aX = int32(*(*uint8)(unsafe.Add(a, uint32(q+o))))
						aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
						Y = aX ^ aY
						Z = 15
						aa = l0 + Y&Z<<4
						bk = *(*int64)(unsafe.Add(a, uint32(aa)+8))
						ag = 4
						bl = *(*int64)(unsafe.Add(a, uint32(aa)))
						bm = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&Z<<2)+uint32(_consts[21]))))
						O = bl ^ int64(uint64(p)>>(uint(ag)%64)) ^ bm<<32
						P = bk ^ (n<<60 | int64(uint64(f)>>(uint(ag)%64)))
						o = o - 1
						W = Y
						continue
					}
					break
					break
				}
				*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(n)
				ab = base.I32_wrap_i64(f)
				*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ab)
				ah = 8
				bn = int64(uint64(f) >> (uint(ah) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(bn)
				ai = 16
				bo = int64(uint64(f) >> (uint(ai) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(bo)
				aj = 24
				bp = int64(uint64(f) >> (uint(aj) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bp)
				ak = 32
				bq = int64(uint64(f) >> (uint(ak) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bq)
				al = 40
				br = int64(uint64(f) >> (uint(al) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(br)
				am = 48
				bs = int64(uint64(f) >> (uint(am) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(bs)
				an = 56
				bt = int64(uint64(f) >> (uint(an) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bt)
				bu = int64(uint64(n) >> (uint(ah) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(bu)
				bv = int64(uint64(n) >> (uint(ai) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(bv)
				bw = int64(uint64(n) >> (uint(aj) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bw)
				bx = int64(uint64(p) >> (uint(ak) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bx)
				by = int64(uint64(p) >> (uint(al) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(by)
				bz = int64(uint64(p) >> (uint(am) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bz)
				bA = int64(uint64(p) >> (uint(an) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bA)
				ac = 16
				ad = S - ac
				if ad != 0 {
					q = q + ac
					S = ad
					T = ab
					continue
				}
				break
				break
			}
			ae = N + 16
			if uint32(ae) < uint32(l3) {
				N = ae
				continue
			}
			break
			break
		}
	} else {
	}
	if Q != 0 {
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aZ)
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(a0)
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(a1)
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(a2)
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(a3)
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(a4)
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(a5)
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(a6)
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(a7)
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a8)
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(a9)
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(ba)
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bb)
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(bc)
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(bd)
		be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(be)
	} else {
		k = *(*int64)(unsafe.Add(a, uint32(b)+24))
		F = 56
		G = 65280
		H = 40
		I = 16711680
		J = 24
		K = 4278190080
		L = 8
		*(*int64)(unsafe.Add(a, uint32(l1))) = k<<(uint(F)%64) | k&G<<(uint(H)%64) | (k&I<<(uint(J)%64) | k&K<<(uint(L)%64)) | (int64(uint64(k)>>(uint(L)%64))&K | int64(uint64(k)>>(uint(J)%64))&I | (int64(uint64(k)>>(uint(H)%64))&G | int64(uint64(k)>>(uint(F)%64))))
		l = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l<<(uint(F)%64) | l&G<<(uint(H)%64) | (l&I<<(uint(J)%64) | l&K<<(uint(L)%64)) | (int64(uint64(l)>>(uint(L)%64))&K | int64(uint64(l)>>(uint(J)%64))&I | (int64(uint64(l)>>(uint(H)%64))&G | int64(uint64(l)>>(uint(F)%64))))
	}
	m.G0 = b + 32
	m.StepsLeft = e
	return
}
func Fn9646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, aN, aO, aP, aQ, aR, R, aS, aT, aU, aV, S, aW, s, aX, z int32
	var F, t, G, o, aY, e, aZ, h, a0, T, H, U, A, g, a1, V int32
	var c, a2, W, f, a3, X, a4, r, B, d, a5, Y, u, Z, a6, a7 int32
	var aa, a8, a9, C, ab, ac, I, ba, bb, v, ad, w, ae, bc, bd, af int32
	var be, bf, D, ag, ah, bg, bh, p, bi, bj, ai, aj, ak, al, am, J int32
	var x, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, K, an, y int32
	var ao, bw, bx, ap, by, bz, L, N, bA, bB, O, P, E, aq, ar, Q int32
	var as, at, au, bC, bD, av, bE, bF, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, bG, bH, bI, aG, bJ, bK, aH, bL, bM, aI, bN, i, j, k int32
	var l, n, bO, bP, bQ, bR, bS, aJ int32
	var aK, aL, aM int64
	q = 0
	m.StepsLeft = a - 1
	aN = Fn9647(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto g
	}
	aJ = q
h:
	m.StepsLeft = a
	return aJ
a:
	m.StepsLeft = a
	return 0
g:
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aP == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if aT == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	aK = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	F = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	o = Fn8399(m)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	e = Fn8545(m, s)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn8546(m, s)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	T = 0
	if base.B2i32(h <= T)|base.B2i32(e <= T) != 0 {
		aH = 218
		goto c
	}
	H = e + z - 1
	U = base.I32_rem_u_s(H, e)
	A = H - U
	m.StepsLeft = a - 1
	g = Fn11706(m, e, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = a - 1
	c = Fn11706(m, h, 8986334, V)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = a - 1
	f = Fn11706(m, e+1, 8986334, W)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if t != 0 {
		goto l
	}
	r = q
m:
	B = r + A
	m.StepsLeft = a - 1
	d = Fn11706(m, B, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if base.B2i32(g == V)|base.B2i32(c == W)|(base.B2i32(f == 0)|base.B2i32(d == 0)) != 0 {
		i = c
		j = d
		k = f
		l = q
		n = g
		goto b
	}
	if e != 0 {
		goto n
	}
o:
	if H == U {
		v = d
		goto d
	}
	Y = 0
	if A != 1 {
		goto p
	}
	ac = Y
	I = d
q:
	ba = base.I32_rem_u_s(ac, z)
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(F+ba))))
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(bb)
	v = I + 1
d:
	if r == 0 {
		goto e
	}
	ad = 0
	if r != 1 {
		goto r
	}
	ag = ad
	ah = v
s:
	bg = base.I32_rem_u_s(ag, t)
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(G+bg))))
	*(*uint8)(unsafe.Add(b, uint32(ah))) = uint8(bh)
e:
	p = 0
	m.StepsLeft = a - 1
	bi = Fn8406(m, o, s, p)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	ai = 2
	aj = 1
	ak = e & aj
	al = e & 2147483646
	am = e - aj
	J = l1
	x = l2
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bk = Fn8407(m, o, g, e)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	bm = Fn8407(m, o, d, B)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	bo = Fn8409(m, o, c, 0)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	if uint64(aK) < 2 {
		goto f
	}
	aL = aK - 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bq = Fn8406(m, o, s, 0)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	bs = Fn8407(m, o, c, h)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	bu = Fn8409(m, o, c, 0)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto v
	}
	i = c
	j = d
	k = f
	l = p
	n = g
b:
	m.StepsLeft = a - 1
	Fn11710(m, i, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, k, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, n, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, j, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8400(m, o)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aJ = l
	goto h
i:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637537)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 130, R, R)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637537)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 131, S, S)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637435)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aI = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, aH, aI, aI)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	i = q
	j = q
	k = q
	l = q
	n = q
	goto b
k:
	aH = 524294
	goto c
l:
	X = e + t - 1
	a4 = base.I32_rem_u_s(X, e)
	r = X - a4
	goto m
n:
	base.MemoryFill(m, g, aX, e)
	goto o
p:
	u = Y
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = u + d
	a6 = base.I32_rem_u_s(u, z)
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(F+a6))))
	*(*uint8)(unsafe.Add(b, uint32(Z))) = uint8(a7)
	aa = 1
	a8 = base.I32_rem_u_s(u+aa, z)
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(F+a8))))
	*(*uint8)(unsafe.Add(b, uint32(Z+aa))) = uint8(a9)
	C = u + 2
	if A&-2 != C {
		u = C
		goto w
	}
	ab = C + d
	if A&1 == 0 {
		v = ab
		goto d
	}
	ac = C
	I = ab
	goto q
r:
	w = ad
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = w + v
	bc = base.I32_rem_u_s(w, t)
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(G+bc))))
	*(*uint8)(unsafe.Add(b, uint32(ae))) = uint8(bd)
	af = 1
	be = base.I32_rem_u_s(w+af, t)
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(G+be))))
	*(*uint8)(unsafe.Add(b, uint32(ae+af))) = uint8(bf)
	D = w + 2
	if r&-2 != D {
		w = D
		goto x
	}
	if r&1 == 0 {
		goto e
	}
	ag = D
	ah = D + v
	goto s
y:
	i = c
	j = d
	k = f
	l = p
	n = g
	goto b
f:
	if uint32(x) < uint32(h) {
		goto z
	}
	K = h
A:
	if K != 0 {
		goto B
	}
C:
	if uint32(x) <= uint32(h) {
		goto D
	}
	an = 0
	if am != 0 {
		goto E
	}
	N = an
F:
	bA = base.I32_rem_u_s(N, h)
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(c+bA))))
	*(*uint8)(unsafe.Add(b, uint32(N+f))) = uint8(bB)
G:
	if B != 0 {
		goto H
	}
I:
	m.StepsLeft = a - 1
	bJ = Fn8406(m, o, s, 0)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		J = J + h
		x = x - h
		goto t
	}
	goto y
v:
	aM = aL - 1
	if aM == 0 {
		goto f
	}
	aL = aM
	goto u
z:
	K = x
	goto A
B:
	base.MemoryCopy(m, J, c, K)
	goto C
D:
	i = c
	j = d
	k = f
	l = 1
	n = g
	goto b
E:
	y = an
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = y + f
	bw = base.I32_rem_u_s(y, h)
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(c+bw))))
	*(*uint8)(unsafe.Add(b, uint32(ao))) = uint8(bx)
	ap = 1
	by = base.I32_rem_u_s(y+ap, h)
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(c+by))))
	*(*uint8)(unsafe.Add(b, uint32(ao+ap))) = uint8(bz)
	L = y + 2
	if al != L {
		y = L
		goto J
	}
	if ak == 0 {
		goto G
	}
	N = L
	goto F
H:
	O = d - ai
	P = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am == 0 {
		goto L
	}
	E = e
	aq = 1
	ar = al
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = E + O
	as = 1
	at = Q + as
	au = E + (f - ai)
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(au+as))))
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	av = bC + (aq + bD)
	*(*uint8)(unsafe.Add(b, uint32(at))) = uint8(av)
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	aw = 8
	ax = bE + (bF + int32(uint32(av&65280)>>(uint(aw)%32)))
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(ax)
	ay = int32(uint32(ax) >> (uint(aw) % 32))
	az = 2
	aA = E - az
	aB = ar - az
	if aB != 0 {
		E = aA
		aq = ay
		ar = aB
		goto M
	}
	if ak == 0 {
		goto N
	}
	aC = aA
	aD = ay
O:
	aE = aC - 1
	aF = aE + (P + d)
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(aE+f))))
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	bI = bG + (aD + bH)
	*(*uint8)(unsafe.Add(b, uint32(aF))) = uint8(bI)
N:
	aG = e + P
	if uint32(aG) < uint32(B) {
		O = O + e
		P = aG
		goto K
	}
	goto I
L:
	aC = e
	aD = 1
	goto O
}
func Fn10553(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, u, ad, bb, bc, p, bd, be, bf, o, v, bg, l, q, ae, af int32
	var bh, bi, ag, bj, d, bk, bl, bm, ah, bn, bo, e, bp, bq, br, ai int32
	var bs, aj, bt, n, bu, ak, bv, al, bw, am, bx, an, by, ao, bz, w int32
	var bA, bB, bC, ap, bD, bE, bF, bG, bH, aq, bI, bJ, bK, ar, bL, bM int32
	var bN, bO, bP, bQ, as, bR, bS, bT, bU, bV, bW, at, bX, bY, bZ, b0 int32
	var b1, au, b2, b3, b4, b5, b6, av, b7, x, y, z, b8, aw, b9, A int32
	var r, ax, ay, az, B, aA, aB, C, D, aC, aD, E, F, aE, G, H int32
	var aF, I, J, aG, aH, aI, aJ, aK, aL, aM, aN, ca, K, aO, aP, L int32
	var aQ, N, O, aR, P, Q, aS, R, S, aT, aU, T, f, g, cb, cc int32
	var aV, cd, ce, cf, aW, cg, ch, ci, cj, ck, cl, aX, cm, cn, co, aY int32
	var cp, cq, cr, cs, ct, aZ, cu, cv, cw, a0, cx, cy, cz, cA, cB, cC int32
	var a1, cD, U, h, c, i, j, cE, a2, cF, a3, V, cG, s, W, t int32
	var X, a4, Y, a5, cH, cI, Z, aa, a6, ab, cJ, cK, ac, cL, cM, a7 int32
	var a8, cN, cO, cP, cQ, cR, cS, a9, cT, ba int32
	k = 0
	u = 1
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if ad&u != 0 {
		goto k
	}
	ba = u
l:
	m.StepsLeft = a
	return ba
k:
	bb = ad & 254
	*(*uint8)(unsafe.Add(b, uint32(l0)+12)) = uint8(bb)
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	p = Fn11707(m, bc, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	bf = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bg = m.G0
	l = bg - 16
	m.G0 = l
	q = *(*int32)(unsafe.Add(b, uint32(v)+12))
	ae = *(*int32)(unsafe.Add(b, uint32(v)+16))
	af = 0
	*(*uint8)(unsafe.Add(b, uint32(l)+15)) = uint8(af)
	if ae == af {
		goto m
	}
	m.StepsLeft = a - 1
	d = Fn8399(m)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(b, uint32(v)+48))
	m.StepsLeft = a - 1
	e = Fn6397(m, bo)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if e == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn6402(m, e)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn6404(m, e)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn6404(m, e)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn6404(m, e)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn6404(m, e)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn6404(m, e)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn6404(m, e)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn6404(m, e)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if w == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	bE = Fn8405(m, d, be)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto q
	}
	if 8191 <= uint32(o) {
		goto r
	}
	bM = int32(uint32(o) >> 5)
	*(*uint8)(unsafe.Add(b, uint32(l)+15)) = uint8(bM)
	m.StepsLeft = a - 1
	bN = Fn8407(m, d, l+15, 1)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto s
	}
	bS = o << 3
	*(*uint8)(unsafe.Add(b, uint32(l)+15)) = uint8(bS)
	m.StepsLeft = a - 1
	bT = Fn8407(m, d, l+15, 1)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto t
	}
	if o == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	bY = Fn8407(m, d, bf, o)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8425514)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 524294, au, au)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
c:
	m.StepsLeft = a - 1
	Fn11710(m, h, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if c != 0 {
		goto u
	}
f:
	m.StepsLeft = a - 1
	Fn6401(m, c)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8400(m, i)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.G0 = l + 16
	if j == 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(b, uint32(l0)+328))
	cQ = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	cR = Fn8407(m, cP, p, cQ)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != 0 {
		a9 = u
		goto v
	}
d:
	a9 = 0
v:
	m.StepsLeft = a - 1
	Fn11710(m, p, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT == 0 {
		ba = a9
		goto l
	}
a:
	m.StepsLeft = a
	return 0
g:
	U = 0
	h = U
	c = U
	i = U
	j = k
	goto c
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8425514)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 786690, ag, ag)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto g
n:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8425514)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 524294, ah, ah)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto g
o:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8425514)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 524291, ai, ai)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aj = 0
	h = aj
	c = aj
	i = d
	j = k
	goto c
p:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8425514)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ap = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 524291, ap, ap)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
q:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8425514)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aq = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 524294, aq, aq)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
r:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8425514)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 111, ar, ar)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
s:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8425514)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 524294, as, as)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
t:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8425514)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 524294, at, at)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
e:
	m.StepsLeft = a - 1
	b3 = Fn8029(m, q, n, ak, al, e)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto w
	}
	x = 0
	y = *(*int32)(unsafe.Add(b, uint32(n)+4))
	z = y - 1
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(n)+16)))
	if b8&4 != 0 {
		goto x
	}
	if y == 0 {
		goto y
	}
	ca = *(*int32)(unsafe.Add(b, uint32(n)))
	K = *(*int32)(unsafe.Add(b, uint32(ca+z<<2)))
	aO = 0
	aP = 16
	L = int32(uint32(K) >> (uint(aP) % 32))
	if L != 0 {
		goto z
	}
	aQ = aO
A:
	if L != 0 {
		goto B
	}
	N = K
C:
	O = int32(uint32(N) >> 8)
	if O != 0 {
		goto D
	}
	aR = 0
E:
	if O != 0 {
		goto F
	}
	P = N
G:
	Q = int32(uint32(P) >> 4)
	if Q != 0 {
		goto H
	}
	aS = 0
I:
	if Q != 0 {
		goto J
	}
	R = P
K:
	S = int32(uint32(R) >> 2)
	if S != 0 {
		goto L
	}
	aT = 0
M:
	if S != 0 {
		goto N
	}
	aU = R
O:
	T = z<<5 | base.B2i32(K != aO) | aQ | aR | aS | aT + base.B2i32(1 < uint32(aU))
h:
	f = base.I32_div_s(T+7, int32(8))
	m.StepsLeft = a - 1
	g = Fn11707(m, f, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if g == 0 {
		goto P
	}
	if f < 0 {
		goto Q
	}
	m.StepsLeft = a - 1
	cc = Fn6479(m, ak, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	aV = cc
R:
	if aV < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cd = Fn8407(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto b
	}
	if f < 0 {
		goto S
	}
	m.StepsLeft = a - 1
	cf = Fn6479(m, al, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	aW = cf
T:
	if aW < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cg = Fn8407(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto b
	}
	ci = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	cj = Fn8036(m, q, ci, am, an, e)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto b
	}
	if f < 0 {
		goto U
	}
	m.StepsLeft = a - 1
	cl = Fn6479(m, am, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	aX = cl
V:
	if aX < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cm = Fn8407(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto b
	}
	if f < 0 {
		goto W
	}
	m.StepsLeft = a - 1
	co = Fn6479(m, an, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	aY = co
X:
	if aY < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cp = Fn8407(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cr = Fn8036(m, q, ae, ao, w, e)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto b
	}
	if f < 0 {
		goto Y
	}
	m.StepsLeft = a - 1
	ct = Fn6479(m, ao, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	aZ = ct
Z:
	if aZ < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cu = Fn8407(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto b
	}
	if f < 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	cw = Fn6479(m, w, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	a0 = cw
ab:
	if a0 < 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cx = Fn8407(m, d, g, f)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	cz = Fn8408(m, d, p, 0)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto b
	}
	h = g
	c = e
	i = d
	j = 1
	goto c
w:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8425514)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	av = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 524304, av, av)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	h = 0
	c = e
	i = d
	j = k
	goto c
x:
	aw = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if 0 < aw {
		goto ac
	}
	aM = x
ad:
	if y != 0 {
		goto ae
	}
	aN = 0
af:
	T = aN
	goto h
ac:
	b9 = *(*int32)(unsafe.Add(b, uint32(n)))
	A = b9
	r = z
	ax = x
	ay = aw
	az = x
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 0 {
		goto ah
	}
	B = -1
ai:
	aA = 0
	aB = 16
	C = *(*int32)(unsafe.Add(b, uint32(A)))
	D = int32(uint32(C) >> (uint(aB) % 32))
	if D != 0 {
		goto aj
	}
	aC = aA
ak:
	aD = 0
	if D != 0 {
		goto al
	}
	E = C
am:
	F = int32(uint32(E) >> 8)
	if F != 0 {
		goto an
	}
	aE = aD
ao:
	if F != 0 {
		goto ap
	}
	G = E
aq:
	H = int32(uint32(G) >> 4)
	if H != 0 {
		goto ar
	}
	aF = 0
as:
	if H != 0 {
		goto at
	}
	I = G
au:
	J = int32(uint32(I) >> 2)
	if J != 0 {
		goto av
	}
	aG = 0
aw:
	if J != 0 {
		goto ax
	}
	aH = I
ay:
	if r != 0 {
		goto az
	}
	aI = aC | base.B2i32(C != aD) | aE | aF | aG + base.B2i32(1 < uint32(aH))
aA:
	aJ = (B^-1)&32 + ax + aI
	aK = 1
	aL = ay - aK
	if aL != 0 {
		A = A + 4
		r = r - aK
		ax = aJ
		ay = aL
		az = B
		goto ag
	}
	aM = aJ
	goto ad
ah:
	B = az
	goto ai
aj:
	aC = aB
	goto ak
al:
	E = D
	goto am
an:
	aE = 8
	goto ao
ap:
	G = F
	goto aq
ar:
	aF = 4
	goto as
at:
	I = H
	goto au
av:
	aG = 2
	goto aw
ax:
	aH = J
	goto ay
az:
	aI = aA
	goto aA
ae:
	aN = aM
	goto af
y:
	T = 0
	goto h
z:
	aQ = aP
	goto A
B:
	N = L
	goto C
D:
	aR = 8
	goto E
F:
	P = O
	goto G
H:
	aS = 4
	goto I
J:
	R = Q
	goto K
L:
	aT = 2
	goto M
N:
	aU = S
	goto O
P:
	h = 0
	c = e
	i = d
	j = k
	goto c
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8425514)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a1 = 0
	m.StepsLeft = a - 1
	Fn11704(m, 53, 786691, a1, a1)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	h = g
	c = e
	i = d
	j = k
	goto c
Q:
	aV = -1
	goto R
S:
	aW = -1
	goto T
U:
	aX = -1
	goto V
W:
	aY = -1
	goto X
Y:
	aZ = -1
	goto Z
aa:
	a0 = -1
	goto ab
u:
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if a2 != 0 {
		goto aB
	}
	cF = *(*int32)(unsafe.Add(b, uint32(c)+24))
	a3 = cF - 1
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = a3
	V = *(*int32)(unsafe.Add(b, uint32(c)+32))
	cG = *(*int32)(unsafe.Add(b, uint32(c)+20))
	s = *(*int32)(unsafe.Add(b, uint32(cG+a3<<2)))
	if uint32(V) <= uint32(s) {
		goto i
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = V - s
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = W - t
	X = 1
	a4 = (W - X) & 15
	if t&X == 0 {
		Z = t
		aa = a4
		goto j
	}
	Y = 1
	a5 = t - Y
	if W&15 != Y {
		Z = a5
		aa = a4 - Y
		goto j
	}
	cH = *(*int32)(unsafe.Add(b, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(b, uint32(cH)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = cI
	Z = a5
	aa = 15
j:
	if V == s+X {
		goto i
	}
	a6 = Z
	ab = aa
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ab == 0 {
		goto aD
	}
	ac = ab - 1
aE:
	if ac != 0 {
		goto aF
	}
	cL = *(*int32)(unsafe.Add(b, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(b, uint32(cL)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = cM
	a7 = 15
aG:
	a8 = a6 - 2
	if a8 != 0 {
		a6 = a8
		ab = a7
		goto aC
	}
i:
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = s
	goto f
aB:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = a2 - 1
	goto f
aD:
	cJ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(b, uint32(cJ)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = cK
	ac = 15
	goto aE
aF:
	a7 = ac - 1
	goto aG
}
func Fn10629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, ay, h, az, aA, aB, d, i, aC, aD, B, aE, aF, aG, C, aH int32
	var aI, aJ, D, aK, c, aL, aM, aN, aO, aP, aQ, aR, E, aS, aT, F int32
	var aU, r, aV, aW, aX, aY, G, aZ, H, a0, a1, a2, a3, a4, s, a5 int32
	var a6, I, a7, a8, a9, t, ba, f, bb, bc, J, bd, be, bf, bg, bh int32
	var K, bi, L, N, O, P, bj, bk, Q, l, R, n, bl, S, bm, T int32
	var bn, U, bo, V, u, W, X, Y, v, Z, aa, bp, ab, ac, ad, ae int32
	var af, w, ag, ah, x, ai, aj, ak, bq, al, am, an, ao, ap, j, o int32
	var k, aq, br, ar, bs, as, bt, y, bu, bv, bw, at, au, z, av, bx int32
	var by, bz, aw, ax, bA, bB, A, bC, p, q, e int32
	g = 0
	ay = m.G0
	h = ay - 16
	m.G0 = h
	az = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(b, uint32(az)+20))
	m.StepsLeft = a - 1
	aB = Fn6465(m, aA)
	b = m.M
	a = m.StepsLeft
	d = base.I32_div_s(aB+7, int32(8))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i == 7 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l3) < uint32(d) {
		goto g
	}
	if i != 4 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	c = Fn11706(m, d, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if c == 0 {
		e = g
		goto b
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	aN = Fn7822(m, l5, l4, c, aM, 3)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != d {
		goto j
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if aT == 4 {
		goto k
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if s == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	ba = m.G0
	f = ba + -64
	m.G0 = f
	if base.B2i32(58 < uint32(d))&base.B2i32(48 <= uint32(l3)) == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	be = Fn8487(m, a9, f, 48, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto n
	}
	L = d - 51
	N = 3
	O = L & N
	P = 0
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	Q = P - base.B2i32(bj == P)&base.B2i32(bk == 2)
	if uint32(N) <= uint32(d-52) {
		goto o
	}
	X = Q
	Y = 2
p:
	v = Y + c
	Z = X
	aa = O
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bp != 0 {
		goto r
	}
	ab = -256
s:
	ac = ab & Z
	ad = 1
	ae = aa - ad
	if ae != 0 {
		v = v + ad
		Z = ac
		aa = ae
		goto q
	}
	af = ac
t:
	w = d + c
	ag = w - 48
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	x = 255
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(w-47))))
	aj = base.B2i32(ah == int32(uint32(s)>>8)&x) & base.B2i32(ai == s&x)
	ak = 0
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(w-49))))
	if bq != 0 {
		goto u
	}
	al = x
v:
	am = 0
	an = 255
	if am < t {
		goto w
	}
	ao = aj
x:
	if ao != 0 {
		goto y
	}
	ap = am
z:
	j = ap & af
	o = j ^ -1
	k = ak
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = k + ag
	br = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	ar = f + k
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = j
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = o
	as = l1 + k
	bt = bs&o | br&j
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bt)
	y = 1
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(ar+y))))
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(aq+y))))
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = j
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = o
	bw = bu&o | bv&j
	*(*uint8)(unsafe.Add(b, uint32(as+y))) = uint8(bw)
	at = 48
	au = k + 2
	if au != at {
		k = au
		goto A
	}
	z = at
c:
	m.G0 = f - -64
	av = z
B:
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	A = av
C:
	bC = *(*int32)(unsafe.Add(b, uint32(l2)))
	p = A >> 31
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = p
	q = p ^ -1
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(b, uint32(l2))) = q&A | bC&p
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = q
	e = q & 1
b:
	m.G0 = h + 16
	m.StepsLeft = a
	return e
h:
	by = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if bz != 0 {
		goto D
	}
	aw = 8
E:
	if i == 1 {
		goto F
	}
	ax = i
G:
	m.StepsLeft = a - 1
	bA = Fn7822(m, l5, l4, l1, by, ax)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	A = bA
	goto C
e:
	if l1 == 0 {
		goto H
	}
	if 47 < uint32(l3) {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430286)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 142, B, B)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = g
	goto b
H:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 48
	e = 1
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	if d != 0 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = d
		e = 1
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430286)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 158, C, C)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = g
	goto b
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430286)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 142, D, D)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = g
	goto b
j:
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430286)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 162, E, E)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = g
	goto b
k:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if F != 0 {
		H = F
		goto d
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	r = Fn8417(m, aU, 8886394, 0)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = r
	if r != 0 {
		H = r
		goto d
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430286)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 786691, G, G)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = g
	goto b
d:
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	a1 = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	a2 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	a3 = Fn8613(m, l1, l3, c, d, d, a0, a1, H, a2)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	av = a3
	goto B
l:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8430286)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	I = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 161, I, I)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e = g
	goto b
m:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8793035)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 159, J, J)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = -1
	goto c
n:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8793035)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11704(m, 4, 786691, K, K)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = -1
	goto c
o:
	l = 0
	R = Q
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l + c
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(n+5))))
	if bl != 0 {
		goto J
	}
	S = -256
K:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(n+2))))
	if bm != 0 {
		goto L
	}
	T = -256
M:
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(n+3))))
	if bn != 0 {
		goto N
	}
	U = -256
O:
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(n+4))))
	if bo != 0 {
		goto P
	}
	V = -256
Q:
	u = S & (T & R & U & V)
	W = l + 4
	if L&-4 != W {
		l = W
		R = u
		goto I
	}
	if O == 0 {
		af = u
		goto t
	}
	X = u
	Y = l + 6
	goto p
J:
	S = -1
	goto K
L:
	T = -1
	goto M
N:
	U = -1
	goto O
P:
	V = -1
	goto Q
r:
	ab = -1
	goto s
u:
	al = ak
	goto v
w:
	ao = aj | base.B2i32(ah == int32(uint32(t)>>8)&an)&base.B2i32(ai == t&an)
	goto x
y:
	ap = al
	goto z
D:
	aw = i
	goto E
F:
	ax = aw
	goto G
}
func Fn11623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, y, W, z, X, Y, A, Z, B, C, aa, D, ab, k, ac, ad int32
	var E, ae, l, af, ag, ah, ai, aj, ak, al, n, am, an, ao, ap, aq int32
	var f, F, g, ar, as, at, e, G, H, au, o, I, av, p, J, aw int32
	var q, K, ax, r, L, ay, s, N, az, t, O, aA, u, P, aB, aC int32
	var h, aD, aE, aF, aG, aH, aI, aJ, aK, v, Q, aL, aM, i, aN, w int32
	var aO, j, R, aP, S, aQ, x, aR, T, aS, d, U, V int32
	var aT, aU int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	switch l1 {
	case 0:
		goto g
	default:
		d = -1
	case 8:
		goto h
	case 9:
		goto i
	case 16:
		goto j
	case 17:
		goto k
	case 18:
		goto l
	case 19:
		goto m
	case 22:
		goto n
	case 24:
		goto o
	case 37:
		goto p
	}
a:
	m.StepsLeft = c
	return d
e:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = V
	m.StepsLeft = c
	return V
b:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = U
	m.StepsLeft = c
	return U
c:
	d = 1
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if R != 0 {
		goto q
	}
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+720))
	if aP == l0+32 {
		goto s
	}
	S = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = c - 1
	x = Fn11706(m, aQ, 8986334, S)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+720)) = x
	if x == 0 {
		d = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if T == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+720))
	base.MemoryCopy(m, x, aS, T)
	goto c
n:
	v = 0
	if l2 != 13 {
		d = v
		goto a
	}
	Q = l0 + 48
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+5))
	*(*int64)(unsafe.Add(a, uint32(Q)+5)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 13
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48)+11)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48)+12)))
	i = aL<<8 | aM
	if uint32(i) < 8 {
		d = v
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aN != 0 {
		goto t
	}
	if uint32(i) < 24 {
		d = v
		goto a
	}
	w = i - 24
u:
	aO = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0+48)+11)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(l0+48)+12)) = uint8(w)
	m.StepsLeft = c
	return 16
o:
	h = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if aD == h {
		d = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aE == 0 {
		d = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF != 0 {
		d = h
		goto a
	}
	if l2 != 0 {
		goto v
	}
w:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+720))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = c - 1
	Fn9040(m, b+288, aI, aJ)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	goto b
m:
	n = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if am == n {
		d = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if an == 0 {
		d = n
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+720))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = c - 1
	Fn9040(m, b+288, ao, ap)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if l2 < f {
		goto x
	}
	F = f
y:
	if l2 <= 0 {
		goto z
	}
	g = F
A:
	if g != 0 {
		goto B
	}
C:
	as = *(*int32)(unsafe.Add(a, uint32(b)+720))
	at = *(*int32)(unsafe.Add(a, uint32(b)+724))
	e = as + at
	G = 1
	H = e - G
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	o = au + G
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(o)
	if o&255 == o {
		goto b
	}
	I = e - 2
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	p = av + 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(p)
	if p&255 == p {
		goto b
	}
	J = e - 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	q = aw + 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(q)
	if q&255 == q {
		goto b
	}
	K = e - 4
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	r = ax + 1
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(r)
	if r&255 == r {
		goto b
	}
	L = e - 5
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	s = ay + 1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(s)
	if s&255 == s {
		goto b
	}
	N = e - 6
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	t = az + 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(t)
	if t&255 == t {
		goto b
	}
	O = e - 7
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	u = aA + 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(u)
	if u&255 == u {
		goto b
	}
	P = e - 8
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aC = aB + 1
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aC)
	goto b
l:
	if l2 == -1 {
		goto D
	}
	l = 0
	if l2 < 4 {
		d = l
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if af-l2 < 8 {
		d = l
		goto a
	}
	if l2 != 0 {
		goto E
	}
F:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ah == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+720))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = c - 1
	ak = Fn8494(m, ai+l2, aj-l2)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	if 0 < ak {
		goto e
	}
	d = l
	goto a
j:
	k = 0
	if uint32(l2-17) < 4294967280 {
		d = k
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ac == 0 {
		d = k
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ad < 0 {
		d = k
		goto a
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, l3, l0+48, l2)
	goto c
k:
	D = 0
	if uint32(l2-17) < 4294967280 {
		d = D
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ab != 0 {
		d = D
		goto a
	}
	if l2 != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = l2
	goto c
i:
	if l2 <= 0 {
		goto I
	}
	if uint32(l2) < 17 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if l2 <= Y {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+720))
	if A != l0+32 {
		goto J
	}
K:
	B = 0
	m.StepsLeft = c - 1
	C = Fn11706(m, l2, 8986334, B)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = C
	if C == 0 {
		d = B
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = l2
	goto c
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+724))
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto L
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = W
M:
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = z
	goto c
L:
	z = 0
	goto M
I:
	m.StepsLeft = c
	return 0
J:
	m.StepsLeft = c - 1
	Fn11710(m, A, 8986334, 0)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		goto K
	}
d:
	m.StepsLeft = c
	return 0
G:
	base.MemoryCopy(m, l0+48, l3, l2)
	goto H
D:
	E = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if E == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+720))
	base.MemoryCopy(m, ae, l3, E)
	goto e
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+720))
	base.MemoryCopy(m, ag, l3, l2)
	goto F
x:
	F = l2
	goto y
z:
	g = f
	goto A
B:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+720))
	base.MemoryCopy(m, l3, ar+f-g, g)
	goto C
v:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+720))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+724))
	base.MemoryCopy(m, aG+aH-l2, l3, l2)
	goto w
t:
	w = i - 8
	goto u
q:
	if R == b {
		*(*int32)(unsafe.Add(a, uint32(j)+664)) = j
		goto r
	}
	m.StepsLeft = c
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(j)+720)) = l3 + 32
	goto c
}
func Fn12127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, c, d, C, D, E, l, u, F, G, ay, az, aA, aB, aC, H int32
	var I, v, J, K, w, aD, aE, aF, L, N, g, x, O, P, n, aG int32
	var Q, R, e, h, aH, S, aI, aJ, aK, aL, o, aM, T, y, U, aN int32
	var aO, aP, aQ, aR, V, W, z, X, Y, Z, aS, aT, aU, aV, aW, aa int32
	var ab, p, ac, ad, aX, aY, aZ, a0, ae, af, ag, ah, A, ai, a1, a2 int32
	var aj, ak, q, al, am, r, a3, an, ao, f, i, a4, ap, a5, a6, a7 int32
	var a8, s, a9, aq, B, ba, bb, bc, ar, as, at, au, bd, be, bf, j int32
	var k, bg, av, bh, bi, bj, bk, aw, t int32
	_, _, _, _, _, _ = aP, aS, aU, ba, bd, bi
	ax = m.G0
	c = ax - 16
	m.G0 = c
	d = l7 & 512
	C = l7 & 256
	if l3 != 0 {
		goto i
	}
	if C != 0 {
		goto j
	}
	aj = 0
	if aj < l5 {
		goto k
	}
	ak = aj
l:
	q = l2
	al = ak + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = al - 1
	if am != 0 {
		goto n
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ar = l4 - l5
	if uint32(ar) <= uint32(l4) {
		goto o
	}
	as = 0
p:
	at = as + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = at - 1
	if au == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bd = Fn4557(m, l0, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[22]))
	if bf == 0 {
		at = au
		goto q
	}
c:
	t = -1
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
b:
	if l6 != 0 {
		goto r
	}
s:
	bk = *(*int32)(unsafe.Add(a, _consts[22]))
	if bk != 0 {
		goto t
	}
	aw = 0
u:
	t = aw
	goto d
i:
	if C != 0 {
		goto v
	}
	L = 0
	if L < l5 {
		goto w
	}
	N = L
x:
	g = l2
	x = l3
	O = N + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O - 1
	if P != 0 {
		goto z
	}
	if d == 0 {
		goto b
	}
	V = l4 - l5
	if uint32(V) <= uint32(l4) {
		goto A
	}
	W = 0
B:
	z = l3 + l5<<2
	X = W + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = X - 1
	if Y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	aU = Fn4557(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	if aW == 0 {
		z = z + 4
		X = Y
		goto C
	}
	goto c
v:
	D = 0
	if D < l5 {
		goto F
	}
	E = D
G:
	l = l2
	u = l3
	F = E + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F - 1
	if G != 0 {
		goto I
	}
	if d == 0 {
		goto b
	}
	H = l4 - l5
	if uint32(H) <= uint32(l4) {
		goto J
	}
	I = 0
K:
	v = l3 + l5<<2
	J = I + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J - 1
	if K == 0 {
		goto b
	}
	w = -1
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn12126(m, l0, 0, w, w, aD, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[22]))
	if aF == 0 {
		v = v + 4
		J = K
		goto L
	}
	t = w
	goto d
F:
	E = l5
	goto G
I:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn12126(m, l0, l1, ay, az, aA, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[22]))
	if aC == 0 {
		l = l + 8
		u = u + 4
		F = G
		goto H
	}
	goto c
a:
	m.StepsLeft = b
	return 0
J:
	I = H
	goto K
w:
	N = l5
	goto x
z:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == -1 {
		goto M
	}
	Q = l1 + n
	R = *(*int32)(unsafe.Add(a, uint32(g+4)))
	e = R - n
	if 2 <= uint32(e) {
		goto N
	}
	if n == R {
		goto O
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aL = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[0])))
	o = aL
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aM&64 != 0 {
		goto P
	}
	T = 262
Q:
	y = T
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	aP = Fn4557(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[22]))
	if aR == 0 {
		g = g + 8
		x = x + 4
		O = P
		goto y
	}
	goto c
M:
	if d != 0 {
		y = 1
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	y = 6
	goto f
N:
	m.StepsLeft = b - 1
	h = Fn4987(m, e, 1, 24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	S = h + 16
	if e != 0 {
		goto T
	}
U:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(e+S))) = uint8(aI)
	o = h
	goto e
T:
	base.MemoryCopy(m, S, Q, e)
	goto U
O:
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	o = aJ
	goto e
P:
	T = 6
	goto Q
R:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12130(m, l0, U, c, base.B2i32(aN == -1))
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto S
A:
	W = V
	goto B
D:
	m.StepsLeft = b - 1
	aS = Fn4541(m, l0, Z, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto E
j:
	aa = 0
	if aa < l5 {
		goto V
	}
	ab = aa
W:
	p = l2
	ac = ab + 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = ac - 1
	if ad != 0 {
		goto Y
	}
	if d == 0 {
		goto b
	}
	ae = l4 - l5
	if uint32(ae) <= uint32(l4) {
		goto Z
	}
	af = 0
aa:
	ag = af + 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = ag - 1
	if ah == 0 {
		goto b
	}
	A = -1
	ai = 0
	m.StepsLeft = b - 1
	Fn12126(m, l0, ai, A, A, ai, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a2 == 0 {
		ag = ah
		goto ab
	}
	t = A
	goto d
V:
	ab = l5
	goto W
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	m.StepsLeft = b - 1
	Fn12126(m, l0, l1, aX, aY, 0, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a0 == 0 {
		p = p + 8
		ac = ad
		goto X
	}
	goto c
Z:
	af = ae
	goto aa
k:
	ak = l5
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto ac
	}
	an = l1 + r
	ao = *(*int32)(unsafe.Add(a, uint32(q+4)))
	f = ao - r
	if 2 <= uint32(f) {
		goto ad
	}
	if r == ao {
		goto ae
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[0])))
	s = a8
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if a9&64 != 0 {
		goto af
	}
	aq = 262
ag:
	B = aq
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	m.StepsLeft = b - 1
	ba = Fn4557(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[22]))
	if bc == 0 {
		q = q + 8
		al = am
		goto m
	}
	goto c
ac:
	if d != 0 {
		B = 1
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	B = 6
	goto h
ad:
	m.StepsLeft = b - 1
	i = Fn4987(m, f, 1, 24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ap = i + 16
	if f != 0 {
		goto ah
	}
ai:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ap))) = uint8(a5)
	s = i
	goto g
ah:
	base.MemoryCopy(m, ap, an, f)
	goto ai
ae:
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	s = a6
	goto g
af:
	aq = 6
	goto ag
o:
	as = ar
	goto p
r:
	m.StepsLeft = b - 1
	j = Fn17670(m, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4984(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	av = k + 16
	if j != 0 {
		goto aj
	}
ak:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(j+av))) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	bi = Fn4549(m, l0, 8808538, 4, c)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto s
aj:
	base.MemoryCopy(m, av, l6, j)
	goto ak
t:
	aw = -1
	goto u
}
func Fn12180(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, di, as, dj, K, L, dk, at, au, dl, dm, y, dn, do, s, av int32
	var dp, aw, f, ax, ay, az, z, aA, aB, aC, aD, aE, aF, aG, j, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var dq, aY, aZ, a0, a1, A, a2, a3, a4, a5, a6, a7, a8, k, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, B, bp int32
	var g, C, c, bq, dr, h, ds, dt, du, br, l, n, dv, N, O, bs int32
	var bt, bu, P, bv, bw, bx, by, bz, Q, e, dw, bA, dx, bB, dy, bC int32
	var dz, bD, dA, bE, dB, bF, dC, bG, dD, bH, dE, bI, dF, bJ, dG, bK int32
	var dH, bL, dI, bM, dJ, bN, dK, bO, dL, R, bP, bQ, bR, D, E, bS int32
	var S, o, bT, bU, bV, bW, d, bX, bY, bZ, dM, b0, dN, b1, dO, b2 int32
	var dP, b3, dQ, b4, dR, b5, dS, b6, dT, b7, dU, b8, dV, b9, dW, ca int32
	var dX, cb, dY, cc, dZ, cd, d0, ce, cf, d1, F, T, cg, ch, G, U int32
	var t, V, W, ci, cj, ck, X, cl, cm, cn, Y, co, cp, d2, Z, cq int32
	var cr, cs, ct, aa, ab, cu, p, cv, cw, d3, cx, d4, cy, d5, cz, d6 int32
	var ac, cA, cB, cC, u, ad, cD, d7, cE, cF, ae, cG, cH, cI, af, cJ int32
	var cK, d8, ag, cL, cM, cN, cO, ah, ai, cP, q, cQ, cR, d9, cS, ea int32
	var cT, eb, cU, ec, aj, cV, cW, cX, ak, al, cY, ed, ee, cZ, c0, c1 int32
	var am, ef, eg, eh, ei, ej, c2, v, an, c3, ek, c4, c5, c6, c7, el int32
	var c8, c9, da, w, ao, em, en, H, eo, ep, ap, db, eq, aq, er, es int32
	var ar, r, et, eu, x, dc, dd, I, ev, de, df, dg, J, ew, ex, dh int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	as = di
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	L = dj - (as + K)
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(i-262+dk) <= uint32(K) {
		goto k
	}
	B = L
	bp = K
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if C == 0 {
		goto b
	}
	if uint32(C) < uint32(B) {
		goto m
	}
	c = B
n:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if B != 0 {
		goto o
	}
	c2 = bq
p:
	v = c2 + c
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = v
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if uint32(an+v) < 3 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c4 = ek - an
	c5 = c3 + c4
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c5+1))))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c9 = c7 & int32(int64(el)^int64(c6<<(uint(c8)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c9
	da = c9
	w = c4
	ao = an
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	H = 1
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(w+(c3+2)))))
	ap = int32(int64(ep)^int64(da<<(uint(c8)%32))) & c7
	db = eo + ap<<(uint(H)%32)
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	*(*uint16)(unsafe.Add(a, uint32(em+en&w<<(uint(H)%32)))) = uint16(eq)
	aq = ao - H
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ap
	*(*uint16)(unsafe.Add(a, uint32(db))) = uint16(w)
	if 2 < uint32(v+aq) {
		da = ap
		w = w + H
		ao = aq
		goto q
	}
c:
	if 261 < uint32(v) {
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es != 0 {
		as = v
		goto j
	}
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if uint32(ar) <= uint32(r) {
		goto d
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = et + eu
	if uint32(r) < uint32(x) {
		goto r
	}
	de = x + 258
	if uint32(de) <= uint32(r) {
		goto d
	}
	df = de - r
	dg = ar - r
	if uint32(df) < uint32(dg) {
		goto s
	}
	J = dg
t:
	if J != 0 {
		goto u
	}
v:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	dh = ex + J
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24]))) = dh
d:
	m.StepsLeft = b
	return
k:
	at = i - L
	if at != 0 {
		goto x
	}
y:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = dl - i
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	y = dm - i
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dn - i
	do = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if uint32(y) < uint32(do) {
		goto z
	}
A:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	av = 1
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aw = dp + s<<(uint(av)%32)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ax = s & 3
	if ax != 0 {
		goto B
	}
	aE = s
	aF = aw
C:
	if 3 <= uint32(s-av) {
		goto D
	}
E:
	aX = 1
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aY = dq + f<<(uint(aX)%32)
	aZ = f & 3
	if aZ == 0 {
		goto F
	}
	a0 = aZ
	a1 = aY
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = a1 - 2
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	a3 = a2 - f
	if uint32(a3) <= uint32(a2) {
		goto H
	}
	a4 = 0
I:
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(a4)
	a5 = a0 - 1
	if a5 != 0 {
		a0 = a5
		a1 = A
		goto G
	}
	a6 = f & -4
	a7 = A
J:
	if 3 <= uint32(f-aX) {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = 1
	B = L + i
	bp = y
	goto l
x:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, au, au+i, at)
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))) = y
	goto A
B:
	ay = ax
	az = aw
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = az - 2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aB = aA - f
	if uint32(aB) <= uint32(aA) {
		goto N
	}
	aC = 0
O:
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aC)
	aD = ay - 1
	if aD != 0 {
		ay = aD
		az = z
		goto M
	}
	aE = s & -4
	aF = z
	goto C
N:
	aC = aB
	goto O
D:
	aG = aE
	j = aF - 8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aI = aH - f
	if uint32(aI) <= uint32(aH) {
		goto Q
	}
	aJ = 0
R:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aJ)
	aK = j + 6
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aM = aL - f
	if uint32(aM) <= uint32(aL) {
		goto S
	}
	aN = 0
T:
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(aN)
	aO = j + 4
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	aQ = aP - f
	if uint32(aQ) <= uint32(aP) {
		goto U
	}
	aR = 0
V:
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(aR)
	aS = j + 2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	aU = aT - f
	if uint32(aU) <= uint32(aT) {
		goto W
	}
	aV = 0
X:
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(aV)
	aW = aG - 4
	if aW != 0 {
		aG = aW
		j = j - 8
		goto P
	}
	goto E
Q:
	aJ = aI
	goto R
S:
	aN = aM
	goto T
U:
	aR = aQ
	goto V
W:
	aV = aU
	goto X
F:
	a6 = f
	a7 = aY
	goto J
H:
	a4 = a3
	goto I
K:
	a8 = a6
	k = a7 - 8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	ba = a9 - f
	if uint32(ba) <= uint32(a9) {
		goto Z
	}
	bb = 0
aa:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bb)
	bc = k + 6
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	be = bd - f
	if uint32(be) <= uint32(bd) {
		goto ab
	}
	bf = 0
ac:
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(bf)
	bg = k + 4
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	bi = bh - f
	if uint32(bi) <= uint32(bh) {
		goto ad
	}
	bj = 0
ae:
	*(*uint16)(unsafe.Add(a, uint32(bg))) = uint16(bj)
	bk = k + 2
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	bm = bl - f
	if uint32(bm) <= uint32(bl) {
		goto af
	}
	bn = 0
ag:
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(bn)
	bo = a8 - 4
	if bo != 0 {
		a8 = bo
		k = k - 8
		goto Y
	}
	goto L
Z:
	bb = ba
	goto aa
ab:
	bf = be
	goto ac
ad:
	bj = bi
	goto ae
af:
	bn = bm
	goto ag
m:
	c = C
	goto n
o:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = dr + bp + bq
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C - c
	if c != 0 {
		goto ah
	}
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(g)+28))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+24))
	switch du - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
e:
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eh + c
	ei = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ei + c
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	c2 = ej
	goto p
ah:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, h, ds, c)
	goto ai
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	eg = Fn2092(m, ef, h, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eg
	goto e
aj:
	br = *(*int32)(unsafe.Add(a, uint32(g)+48))
	l = br & 65535
	n = int32(uint32(br) >> 16)
	if c == 1 {
		goto al
	}
	if h != 0 {
		goto am
	}
	c1 = 1
an:
	am = c1
f:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = am
	goto e
al:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	N = l + dv
	if 65520 < uint32(N) {
		goto ao
	}
	O = N
ap:
	bs = O + n
	bt = bs << 16
	if 65520 < uint32(bs) {
		goto aq
	}
	bu = bt
ar:
	am = bu | O
	goto f
ao:
	O = N - 65521
	goto ap
aq:
	bu = bt + 983040
	goto ar
am:
	if 16 <= uint32(c) {
		goto as
	}
	if c == 0 {
		u = l
		ad = n
		goto g
	}
	cj = c & 3
	if cj == 0 {
		goto at
	}
	ck = c
	X = h
	cl = l
	cm = n
	cn = cj
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	co = X + Y
	cp = ck - Y
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Z = cl + d2
	cq = Z + cm
	cr = cn - Y
	if cr != 0 {
		ck = cp
		X = co
		cl = Z
		cm = cq
		cn = cr
		goto au
	}
	cs = cp
	ct = co
	aa = Z
	ab = cq
av:
	if uint32(c) < 4 {
		u = aa
		ad = ab
		goto g
	}
	cu = cs
	p = ct
	cv = aa
	cw = ab
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cx = cv + d3
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	cy = cx + d4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	cz = cy + d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	ac = cz + d6
	cA = ac + (cz + (cy + (cx + cw)))
	cB = 4
	cC = cu - cB
	if cC != 0 {
		cu = cC
		p = p + cB
		cv = ac
		cw = cA
		goto aw
	}
	u = ac
	ad = cA
g:
	cD = 65521
	d7 = base.I32_rem_u_s(ad, cD)
	if 65520 < uint32(u) {
		goto ax
	}
	cE = u
ay:
	am = d7<<16 | cE
	goto f
h:
	c1 = c0<<16 | cZ
	goto an
a:
	cY = 65521
	ed = base.I32_rem_u_s(al, cY)
	ee = base.I32_rem_u_s(ak, cY)
	cZ = ee
	c0 = ed
	goto h
i:
	if uint32(t) < 4 {
		ak = ah
		al = ai
		goto a
	}
	cP = cN
	q = cO
	cQ = ah
	cR = ai
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cS = cQ + d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	cT = cS + ea
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	cU = cT + eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	aj = cU + ec
	cV = aj + (cU + (cT + (cS + cR)))
	cW = 4
	cX = cP - cW
	if cX != 0 {
		cP = cX
		q = q + cW
		cQ = aj
		cR = cV
		goto az
	}
	ak = aj
	al = cV
	goto a
aA:
	cF = t
	ae = U
	cG = V
	cH = W
	cI = ci
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	cJ = ae + af
	cK = cF - af
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ag = cG + d8
	cL = ag + cH
	cM = cI - af
	if cM != 0 {
		cF = cK
		ae = cJ
		cG = ag
		cH = cL
		cI = cM
		goto aB
	}
	cN = cK
	cO = cJ
	ah = ag
	ai = cL
	goto i
as:
	if 5552 <= uint32(c) {
		goto aC
	}
	bT = h
	bU = c
	bV = l
	bW = n
aD:
	d = bT
	bX = bU
	bY = bV
	bZ = bW
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b0 = bY + dM
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	b1 = b0 + dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	b2 = b1 + dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	b3 = b2 + dP
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	b4 = b3 + dQ
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	b5 = b4 + dR
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	b6 = b5 + dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	b7 = b6 + dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	b8 = b7 + dU
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	b9 = b8 + dV
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	ca = b9 + dW
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	cb = ca + dX
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	cc = cb + dY
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	cd = cc + dZ
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	ce = cd + d0
	cf = 15
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+cf))))
	F = ce + d1
	T = b0 + bZ + b1 + b2 + b3 + b4 + b5 + b6 + b7 + b8 + b9 + ca + cb + cc + cd + ce + F
	cg = 16
	ch = d + cg
	G = bX - cg
	if uint32(cf) < uint32(G) {
		d = ch
		bX = G
		bY = F
		bZ = T
		goto aE
	}
	if G == 0 {
		ak = F
		al = T
		goto a
	}
	U = ch
	t = G
	V = F
	W = T
aF:
	ci = t & 3
	if ci != 0 {
		goto aA
	}
	cN = t
	cO = U
	ah = V
	ai = W
	goto i
aC:
	P = h
	bv = c
	bw = l
	bx = n
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = bw
	bz = bx
	Q = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = P + Q
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bA = by + dw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	bB = bA + dx
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bC = bB + dy
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bD = bC + dz
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	bE = bD + dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	bF = bE + dB
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	bG = bF + dC
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	bH = bG + dD
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	bI = bH + dE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	bJ = bI + dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	bK = bJ + dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	bL = bK + dH
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	bM = bL + dI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	bN = bM + dJ
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	bO = bN + dK
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	R = bO + dL
	bP = bA + bz + bB + bC + bD + bE + bF + bG + bH + bI + bJ + bK + bL + bM + bN + bO + R
	bQ = Q + 16
	if bQ != 5552 {
		by = R
		bz = bP
		Q = bQ
		goto aH
	}
	bR = 65521
	D = base.I32_rem_u_s(bP, bR)
	E = base.I32_rem_u_s(R, bR)
	bS = 5552
	S = P + bS
	o = bv - bS
	if 5551 < uint32(o) {
		P = S
		bv = o
		bw = E
		bx = D
		goto aG
	}
	if o == 0 {
		cZ = E
		c0 = D
		goto h
	}
	if uint32(o) < 16 {
		U = S
		t = o
		V = E
		W = D
		goto aF
	}
	bT = S
	bU = o
	bV = E
	bW = D
	goto aD
at:
	cs = c
	ct = h
	aa = l
	ab = n
	goto av
ax:
	cE = u - cD
	goto ay
r:
	dc = 258
	dd = ar - x
	if uint32(dc) <= uint32(dd) {
		goto aI
	}
	I = dd
aJ:
	if I != 0 {
		goto aK
	}
aL:
	dh = x + I
	goto w
aI:
	I = dc
	goto aJ
aK:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, ev+x, int32(0), I)
	goto aL
s:
	J = df
	goto t
u:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, ew+r, int32(0), J)
	goto v
}
func Fn13271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aE, e, aF, aG, aH, t, aI, I, u, aJ, aK, aL, aM, v, aN int32
	var aO, J, aP, K, aQ, aR, aS, aT, aU, g, aV, aW, w, aX, aY, aZ int32
	var a0, a1, a2, a3, L, N, p, a4, a5, O, a6, x, P, a7, f, c int32
	var a8, a9, Q, ba, R, S, bb, bc, d, y, T, U, V, W, z, bd int32
	var X, be, bf, l, bg, Y, bh, Z, i, aa, ab, bi, ac, A, bj, ad int32
	var q, B, bk, C, ae, af, ag, bl, ah, ai, j, aj, ak, bm, al, D int32
	var bn, am, r, bo, E, an, ao, bp, ap, F, bq, h, aq, br, bs, bt int32
	var bu, ar, as, bv, bw, bx, by, at, au, bz, av, bA, bB, aw, bC, ax int32
	var n, bD, ay, o, bE, az, G, aA, H, aB, aC, bF, bG, bH, aD int32
	var k int64
	_, _, _, _, _, _ = aV, aX, aZ, a1, a3, bv
	s = 0
	aE = m.G0
	e = aE - 4192
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = s
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 4184
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 4188
	m.StepsLeft = b - 1
	aG = Fn710(m, aF, 8514062, e+16)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if t == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = I - 16
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aJ == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if l2 == 1 {
		goto q
	}
	m.StepsLeft = b - 1
	aT = Fn5690(m, v, t)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = aT
r:
	aV = 13436128
	aW = *(*int32)(unsafe.Add(a, _consts[28]))
	w = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = w
	aX = 13436116
	aY = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = w
	aZ = 13436132
	a0 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = w
	a1 = 13436136
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
	a3 = 13436124
	L = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	if g != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	p = Fn5692(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5691(m, g)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aW
	*(*int32)(unsafe.Add(a, _consts[29])) = aY
	*(*int32)(unsafe.Add(a, _consts[30])) = a0
	*(*int32)(unsafe.Add(a, _consts[31])) = a2
	*(*int32)(unsafe.Add(a, _consts[32])) = L
	if L == 0 {
		goto u
	}
v:
	if p == 0 {
		goto w
	}
	x = 0
	if u == x {
		f = x
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P == 0 {
		f = x
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	f = a7
j:
	m.StepsLeft = b - 1
	c = Fn5730(m, p)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if c == 0 {
		goto x
	}
	if c != 0 {
		goto y
	}
z:
	S = e + 32
	m.StepsLeft = b - 1
	Fn13265(m, S, f)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = m.G0
	d = bc + -64
	m.G0 = d
	y = 0
	if base.B2i32(c == y)|base.B2i32(f == y) == y {
		goto A
	}
	aC = -1
B:
	m.G0 = d - -64
	m.StepsLeft = b - 1
	Fn13266(m, S)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5674(m, p)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5731(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aC != 0 {
		goto C
	}
	aD = 3
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
b:
	m.G0 = e + 4192
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
p:
	aK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8788935, e)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	aN = Fn17670(m, v)
	a = m.M
	b = m.StepsLeft
	if aN != t {
		goto E
	}
	m.StepsLeft = b - 1
	J = Fn13250(m, v, e+80)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if J == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aR = Fn5689(m, J)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = aR
	goto r
E:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8489665, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
F:
	K = 0
	m.StepsLeft = b - 1
	Fn17415(m, K, 2, 8698698, K)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = 3024
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[33])) = 1
	goto v
w:
	O = 0
	m.StepsLeft = b - 1
	Fn17415(m, O, 2, 8811985, O)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	m.StepsLeft = b - 1
	Fn5674(m, p)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = b - 1
	Fn4475(m, Q, 8418961, Q)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
y:
	R = 3024
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	T = -1
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if U == 0 {
		n = T
		goto c
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if W == V {
		goto G
	}
	m.StepsLeft = b - 1
	X = Fn5718(m, c, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	bf = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.StepsLeft = b - 1
	l = Fn5725(m, c, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if Y == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if bh == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z != 0 {
		goto H
	}
I:
	q = 0
g:
	if q == 0 {
		h = l
		goto d
	}
	if l != -1 {
		goto l
	}
	h = l
d:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aq != 0 {
		goto J
	}
K:
	if h != 0 {
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bu != 1 {
		goto M
	}
N:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = k
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 1
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as == ar {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = by
	au = c
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	m.StepsLeft = b - 1
	av = Fn5382(m, d, f)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = base.B2i32(av != 1)
	if av != 1 {
		goto Q
	}
	aw = h
R:
	if h|bB != 0 {
		n = aw
		goto c
	}
M:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bC != 0 {
		goto S
	}
	ax = 0
T:
	n = ax
c:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch bD - 1 {
	case 0:
		goto U
	default:
	case 8, 12:
		goto m
	}
h:
	if n == -1 {
		goto V
	}
	aB = n
W:
	aC = aB
	goto B
G:
	z = 0
	m.StepsLeft = b - 1
	Fn5712(m, c, 34, z, z, z)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	n = T
	goto c
l:
	F = 0
	m.StepsLeft = b - 1
	Fn5712(m, c, 35, F, F, F)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	h = -1
	goto d
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if B == 0 {
		h = l
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 0 < bk {
		goto X
	}
	ap = 1
Y:
	if base.B2i32(ap == 0)|base.B2i32(l == -1) != 0 {
		h = l
		goto d
	}
	goto l
H:
	i = Z
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 20 < uint32(aa) {
		q = i
		goto g
	}
	ab = int32(1) << (uint(aa) % 32)
	if ab&1573248 != 0 {
		goto e
	}
	if ab&24 == 0 {
		q = i
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bi&4 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ac == 0 {
		goto e
	}
	A = ac
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch bj {
	case 0:
		goto e
	default:
		q = i
		goto g
	case 9, 10, 13, 32:
		goto ab
	}
ac:
	goto I
e:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ad != 0 {
		i = ad
		goto Z
	}
	goto ac
ab:
	A = A + 1
	goto aa
X:
	C = 0
	ae = B
	af = -1
	ag = s
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(bl+C)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ai != 0 {
		goto ae
	}
af:
	r = 0
i:
	m.StepsLeft = b - 1
	Fn5721(m, c, ah)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if r != 0 {
		goto ag
	}
	E = 0
ah:
	an = ag + 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if an < bp {
		C = C + 4
		ae = ao
		af = E
		ag = an
		goto ad
	}
	ap = base.B2i32(E == -1)
	goto Y
ae:
	j = ai
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 20 < uint32(aj) {
		r = j
		goto i
	}
	ak = int32(1) << (uint(aj) % 32)
	if ak&1573248 != 0 {
		goto f
	}
	if ak&24 == 0 {
		r = j
		goto i
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bm&4 != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if al == 0 {
		goto f
	}
	D = al
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch bn {
	case 0:
		goto f
	default:
		r = j
		goto i
	case 9, 10, 13, 32:
		goto ak
	}
al:
	goto af
f:
	am = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if am != 0 {
		j = am
		goto ai
	}
	goto al
ak:
	D = D + 1
	goto aj
ag:
	E = af
	goto ah
J:
	m.StepsLeft = b - 1
	Fn5721(m, c, aq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	goto K
L:
	m.StepsLeft = b - 1
	Fn5715(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bt == 1 {
		goto N
	}
	n = h
	goto c
O:
	bv = 13436152
	bw = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[34]))
	at = bx
	au = 13436156
	goto P
Q:
	aw = -1
	goto R
S:
	ax = -1
	goto T
m:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ay == 0 {
		goto h
	}
	o = ay
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bE == 1 {
		goto am
	}
an:
	G = o
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if aA != 0 {
		o = aA
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if H == 0 {
		goto h
	}
	if H != f {
		G = H
		goto ao
	}
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 0
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if az != 0 {
		o = az
		goto n
	}
	goto an
V:
	aB = 1
	goto W
C:
	aD = 2
	goto D
}
func Fn13325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ax, c, l, ay, az, N, aA, aB, aC, O, d, P, aD, n, Q int32
	var aE, R, aF, S, T, U, aG, aH, aI, V, W, o, aJ, X, x, y int32
	var aK, Y, aL, p, z, aM, aN, aO, aP, aQ, aR, aS, q, aT, A, aU int32
	var B, Z, aa, aV, aW, r, aX, aY, e, aZ, a0, a1, a2, a3, ab, a4 int32
	var ac, C, ad, s, ae, D, a5, a6, a7, f, t, E, af, u, ag, a8 int32
	var a9, i, ba, bb, bc, F, ah, ai, bd, G, be, bf, v, H, bg, aj int32
	var ak, al, bh, bi, bj, am, an, bk, I, bl, bm, w, J, bn, ao, ap int32
	var aq, bo, ar, bp, bq, br, bs, bt, bu, as, j, k, bv, at, bw, bx int32
	var au, g, h, av, by, bz, bA, bB, K, bC int32
	var aw int64
	var bD float64
	_, _ = bp, bz
	L = 0
	ax = m.G0
	c = ax - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = L
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l-24))))
	*(*uint8)(unsafe.Add(a, uint32(c)+115)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 115
	if l3 != 0 {
		goto o
	}
	N = 13448976
p:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 116
	m.StepsLeft = b - 1
	aB = Fn710(m, az, 8765197, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		goto b
	}
	O = l - 16
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	if d == 0 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if S != 0 {
		goto s
	}
t:
	if n == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W == 0 {
		goto g
	}
	o = W
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aJ == 1 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if X != 0 {
		o = X
		goto u
	}
g:
	x = 0
w:
	if x != 0 {
		y = x
		goto h
	}
	p = 0
	z = L
x:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	aN = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if z == 0 {
		goto i
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+115)))
	if aP&1 == 0 {
		goto i
	}
	if l3 != 0 {
		goto y
	}
	q = c + 80
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(aT)
	m.StepsLeft = b - 1
	A = Fn5470(m, p)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	if A != 0 {
		goto z
	}
j:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aW
	aw = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aw
i:
	r = l - 28
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aX + 1
	aY = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	e = Fn5616(m, aY, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+115)))
	if a1&z != 0 {
		goto A
	}
B:
	if e == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 != 0 {
		goto D
	}
	if ac == 1 {
		goto k
	}
	g = 10621884
	h = 0
c:
	if l3 != 0 {
		goto E
	}
	av = 13449368
F:
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	bz = Fn719(m, l1, by)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(bB-16)))
	*(*uint8)(unsafe.Add(a, uint32(K)+42)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = 11027776
d:
	m.StepsLeft = b - 1
	Fn5529(m, e)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
o:
	N = 13449024
	goto p
a:
	m.StepsLeft = b
	return
q:
	P = 0
	m.StepsLeft = b - 1
	Fn4475(m, P, 8418996, P)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
r:
	if l3 != 0 {
		goto G
	}
	R = 0
	m.StepsLeft = b - 1
	Fn17415(m, R, 2, 8527426, R)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	Q = 0
	m.StepsLeft = b - 1
	Fn4475(m, Q, 8527426, Q)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
h:
	aK = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if n == aK {
		p = y
		z = 1
		goto x
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn4475(m, Y, 8437886, Y)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
s:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T-16)))
	if U == 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		y = V
		goto h
	}
	goto t
H:
	aG = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8788935, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
v:
	x = o
	goto w
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	m.StepsLeft = b - 1
	Fn12391(m, c+80, aR+8, p, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto j
z:
	B = A
	Z = -1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = Z + 1
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if aV != 0 {
		B = B + 4
		Z = aa
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa
	goto j
A:
	m.StepsLeft = b - 1
	Fn12392(m, c+96)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto B
C:
	if l3 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a3 != 0 {
		goto b
	}
	ab = 0
	m.StepsLeft = b - 1
	Fn4475(m, ab, 8570967, ab)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
J:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bx != 0 {
		goto K
	}
	au = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	goto d
M:
	bD = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = bD
	goto d
N:
	as = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	j = Fn17670(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4984(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	at = k + 16
	if j != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(j+at))) = uint8(bw)
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
k:
	C = 0
	ad = 10621884
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s == C {
		g = ad
		h = C
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == 0 {
		g = ad
		h = C
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn4513(m, ae)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = D
	m.StepsLeft = b - 1
	a6 = Fn4520(m, D)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn4652(m, c+80)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5529(m, e)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, l1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
D:
	switch ac - 1 {
	case 0:
		goto k
	case 1:
		goto J
	case 2:
		goto M
	case 3:
		goto N
	default:
		goto Q
	}
R:
	f = l - 40
	t = D
	E = 0
	af = -1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 1
	ag = af + u
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a8 <= ag {
		g = t
		h = u
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	i = *(*int32)(unsafe.Add(a, uint32(a9+E)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ba == 18 {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+32))
	an = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if an != 0 {
		goto V
	}
W:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if I == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	w = bm
	J = bl << 4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if bn != 0 {
		goto Y
	}
Z:
	ap = 16
	w = w + ap
	J = J - ap
	goto X
l:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	bp = Fn4556(m, ar, c - -64)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, _consts[22]))
	if br == 0 {
		t = ar
		E = E + 4
		af = ag
		goto T
	}
	goto S
U:
	if l3 != 0 {
		goto aa
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ai != 0 {
		goto ab
	}
ac:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if G == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+16))
	v = bf
	H = be << 4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if bg != 0 {
		goto ae
	}
af:
	ak = 16
	v = v + ak
	H = H - ak
	goto ad
aa:
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	if bb != 0 {
		g = t
		h = u
		goto c
	}
	m.StepsLeft = b - 1
	Fn12407(m, 9, 8896475, 1)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = t
	h = u
	goto c
ag:
	m.StepsLeft = b - 1
	Fn13446(m, F, c+48, al)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn13505(m, F, i, c - -64, bi-16)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto l
m:
	goto ag
f:
	al = f + 24
	goto m
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bd == ah {
		goto f
	}
	goto ac
ae:
	m.StepsLeft = b - 1
	aj = Fn13338(m, v, ah)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		al = aj
		goto m
	}
	goto af
ah:
	m.StepsLeft = b - 1
	Fn13446(m, i, c - -64, aq)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto l
n:
	goto ah
e:
	aq = f + 24
	goto n
V:
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if bk == am {
		goto e
	}
	goto W
Y:
	m.StepsLeft = b - 1
	ao = Fn13338(m, w, am)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		aq = ao
		goto n
	}
	goto Z
O:
	base.MemoryCopy(m, at, as, j)
	goto P
K:
	au = 3
	goto L
E:
	av = 13449416
	goto F
}
func Fn13750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, ab, ac, g, t, ad, ae, af, u, ag, ah, v, ai, w, aj int32
	var ak, al, x, am, an, ao, y, ap, h, aq, ar, as, at, au, av, i int32
	var aw, ax, ay, az, z, A, aA, B, j, C, aB, aC, aD, D, aE, aF int32
	var E, aG, aH, aI, F, aJ, aK, aL, aM, aN, k, aO, aP, d, G, aQ int32
	var aR, aS, aT, aU, aV, H, aW, aX, I, aY, aZ, l, a0, a1, a2, a3 int32
	var a4, a5, J, K, n, a6, a7, o, L, a8, a9, ba, N, bb, bc, O int32
	var bd, P, be, bf, bg, p, Q, bh, bi, R, bj, q, bk, bl, bm, bn int32
	var r, bo, bp, S, bq, br, e, T, bs, U, s, V, bt, bu, bv, W int32
	var bw, bx, X, by, bz, Y, bA, Z, aa int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) == c {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if f == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&ab&16384 == 0 {
		goto b
	}
	if l3 == -1 {
		goto g
	}
	w = l3 * 28
	aj = *(*int32)(unsafe.Add(a, uint32(f+w)+4))
	m.StepsLeft = b - 1
	Fn13639(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(al+w)+4)) = 0
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&x&8192 != 0 {
		goto h
	}
	h = x
i:
	if l2&h&256 != 0 {
		goto j
	}
	i = h
k:
	if l2&i&128 != 0 {
		goto l
	}
	F = i
m:
	if F&l2&16 != 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if k == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&aO&32 == 0 {
		goto c
	}
	if l3 == -1 {
		goto p
	}
	l = l3 << 4
	a0 = *(*int32)(unsafe.Add(a, uint32(k+l)))
	m.StepsLeft = b - 1
	Fn13639(m, l0, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+l)+8))
	m.StepsLeft = b - 1
	Fn13639(m, l0, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	J = a5 + l
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(J))) = K
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	if n == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&a6&512 == 0 {
		goto d
	}
	if l3 == -1 {
		goto q
	}
	P = l3 * 20
	be = *(*int32)(unsafe.Add(a, uint32(n+P)+8))
	m.StepsLeft = b - 1
	Fn13639(m, l0, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	*(*int32)(unsafe.Add(a, uint32(bg+P)+8)) = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&p&32768 != 0 {
		goto r
	}
	q = p
s:
	if l2&q&8 != 0 {
		goto t
	}
	r = q
u:
	if l2&r&4096 != 0 {
		goto v
	}
	e = r
w:
	if l2&e&64 != 0 {
		goto x
	}
	Z = e
y:
	if l3 == -1 {
		goto z
	}
	aa = l2 & -16929
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = Z & (aa ^ -1)
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if 0 < ac {
		goto B
	}
	v = f
C:
	m.StepsLeft = b - 1
	Fn13639(m, l0, v)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	goto b
B:
	g = 4
	t = c
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+g)))
	m.StepsLeft = b - 1
	Fn13639(m, l0, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = t + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if u < ag {
		g = g + 28
		t = u
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	v = ah
	goto C
a:
	m.StepsLeft = b
	return
h:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am & -17
	an = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	m.StepsLeft = b - 1
	Fn13639(m, l0, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = y
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	h = ap
	goto i
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	m.StepsLeft = b - 1
	Fn13639(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	m.StepsLeft = b - 1
	Fn13639(m, l0, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au & -16385
	av = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	i = av
	goto k
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	m.StepsLeft = b - 1
	Fn13639(m, l0, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	m.StepsLeft = b - 1
	Fn13639(m, l0, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+188)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if A != 0 {
		goto E
	}
F:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aH & -1025
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	F = aI
	goto m
E:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+197)))
	if aA != 0 {
		goto G
	}
	E = A
H:
	m.StepsLeft = b - 1
	Fn13639(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+192)) = 0
	goto F
G:
	B = 0
	j = B
	C = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+j)))
	m.StepsLeft = b - 1
	Fn13639(m, l0, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	D = C + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+197)))
	if uint32(D) < uint32(aE) {
		j = j + 4
		C = D
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	E = aF
	goto H
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	m.StepsLeft = b - 1
	Fn13639(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.StepsLeft = b - 1
	Fn13639(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+44)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN & -4097
	goto o
p:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if 0 < aP {
		goto J
	}
	I = k
K:
	m.StepsLeft = b - 1
	Fn13639(m, l0, I)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+212)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ & -8193
	goto c
J:
	d = 8
	G = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+d-8)))
	m.StepsLeft = b - 1
	Fn13639(m, l0, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+d)))
	m.StepsLeft = b - 1
	Fn13639(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	H = G + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if H < aW {
		d = d + 16
		G = H
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	I = aX
	goto K
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if 0 < a7 {
		goto M
	}
	O = n
N:
	m.StepsLeft = b - 1
	Fn13639(m, l0, O)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+204)) = 0
	goto d
M:
	o = 8
	L = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+o)))
	m.StepsLeft = b - 1
	Fn13639(m, l0, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	N = L + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if N < bb {
		o = o + 20
		L = N
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	O = bc
	goto N
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if Q != 0 {
		goto P
	}
	R = p
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bj & -65537
	q = R
	goto s
P:
	m.StepsLeft = b - 1
	Fn13639(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+168)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	R = bi
	goto Q
t:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.StepsLeft = b - 1
	Fn13639(m, l0, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+172)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bm & -65
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	r = bn
	goto u
v:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Fn13639(m, l0, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = S
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(S)
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bq & -9
	br = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	e = br
	goto w
x:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if T != 0 {
		goto R
	}
	Y = e
S:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bA & -32769
	Z = Y
	goto y
R:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bs != 0 {
		goto T
	}
	X = T
U:
	m.StepsLeft = b - 1
	Fn13639(m, l0, X)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+232)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	Y = bz
	goto S
T:
	U = 0
	s = U
	V = U
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+s)))
	m.StepsLeft = b - 1
	Fn13639(m, l0, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	W = V + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(W) < uint32(bw) {
		s = s + 4
		V = W
		goto V
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	X = bx
	goto U
z:
	aa = l2
	goto A
}
func Fn13859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aK, c, aL, aM, aN, aO, aP, aQ, aR, d, aS, aT, aU, N, O int32
	var aV, aW, P, Q, R, S, x, y, n, T, U, z, aX, V, A, B int32
	var aY, W, X, aZ, a0, a1, Y, Z, g, j, o, aa, p, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, C, ao, ap, a2, a3, aq int32
	var k, ar, D, as, at, E, l, F, G, q, H, I, a4, au, a5, av int32
	var a6, a7, aw, a8, ax, a9, ba, bb, bc, bd, be, bf, ay, az, aA, h int32
	var J, aB, i, K, e, aC, bg, bh, bi, aD, bj, aE, aF, aG, bk, r int32
	var s, aH, bl, bm, aI, bn, bo, bp, bq, br, bs, bt, aJ, t, u, bu int32
	var bv, bw, bx, v, w, by, L int32
	f = 0
	aK = m.G0
	c = aK - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if base.B2i32(l3 <= f)|base.B2i32(l4 <= f) != 0 {
		L = f
		goto g
	}
	m.StepsLeft = a - 1
	aL = Fn13857(m, l0, c+44, c+40, c+28, c+20, c+16, c+36, c+32, c+12)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if uint32(aN-3) <= 1 {
		goto l
	}
	m.StepsLeft = a - 1
	aQ = Fn13571(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = aQ
m:
	if d == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	aT = Fn13850(m, l0, d, base.B2i32(aS == 2))
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+32))
	O = *(*int32)(unsafe.Add(b, uint32(c)+36))
	aV = *(*int32)(unsafe.Add(b, uint32(c)+16))
	switch aV - 2 {
	case 0, 2:
		goto n
	default:
	}
	aW = *(*int32)(unsafe.Add(b, uint32(c)+12))
	Y = N
	Z = O
	g = f
	j = f
	o = aW
	aa = f
o:
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	ab = base.I32_div_s(l2, p)
	ac = 0
	if ac < ab {
		goto p
	}
	ad = ac
q:
	ae = l2 + l4
	af = base.I32_div_s(ae, p)
	ag = Y - 1
	if af < ag {
		goto r
	}
	ah = ag
s:
	ai = l1 + l3
	aj = base.I32_div_s(ai, p)
	ak = Z - 1
	if aj < ak {
		goto t
	}
	al = ak
u:
	am = base.I32_div_s(l1, p)
	an = 0
	if an < am {
		goto v
	}
	C = an
w:
	ao = 2
	ap = 0
	m.StepsLeft = a - 1
	a2 = Fn13637(m, l0)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aq = 0
	k = ad
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k <= ah {
		goto y
	}
	if g != 0 {
		goto z
	}
A:
	if j == 0 {
		v = d
		w = o
		goto h
	}
	m.StepsLeft = a - 1
	Fn4936(m, j)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	v = d
	w = o
h:
	if w == 0 {
		L = v
		goto g
	}
	m.StepsLeft = a - 1
	Fn4936(m, w)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	L = v
g:
	m.G0 = c + 48
	m.StepsLeft = a
	return L
b:
	bx = *(*int32)(unsafe.Add(b, uint32(c)+12))
	v = 0
	w = bx
	goto h
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	aO = Fn13572(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = aO
	goto m
e:
	m.StepsLeft = a - 1
	Fn13573(m, d)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if t != 0 {
		goto B
	}
i:
	if u == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4936(m, u)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
j:
	t = aJ
	u = 0
	goto e
d:
	aJ = 0
	goto j
n:
	P = N * O
	Q = 0
	if Q < P {
		goto C
	}
	R = Q
D:
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	x = R
	y = S + 4
	n = f
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != 0 {
		goto F
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+28))
	aX = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[35])))
	if aX != 0 {
		goto G
	}
	V = z
H:
	A = V * z
	if A <= 0 {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn4997(m, A, 1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	W = 1
	m.StepsLeft = a - 1
	X = Fn4997(m, n+W, W)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if X == 0 {
		aJ = B
		goto j
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+32))
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	Y = a0
	Z = a1
	g = B
	j = X
	o = S
	aa = A
	goto o
C:
	R = P
	goto D
F:
	T = *(*int32)(unsafe.Add(b, uint32(y)))
	if n < T {
		goto I
	}
	U = n
J:
	x = x - 1
	y = y + 8
	n = U
	goto E
I:
	U = T
	goto J
G:
	V = z << 2
	goto H
p:
	ad = ab
	goto q
r:
	ah = af
	goto s
t:
	al = aj
	goto u
v:
	C = am
	goto w
y:
	ar = *(*int32)(unsafe.Add(b, uint32(c)+28))
	D = ar * k
	as = D + ar
	at = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if as < at {
		goto K
	}
	E = at
L:
	l = C
	F = aq
	G = C << (uint(ao) % 32)
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l <= al {
		goto N
	}
	aq = F
	k = k + 1
	goto x
K:
	E = as
	goto L
k:
	az = q + H
	if az < I {
		goto O
	}
	aA = I
P:
	h = D
	J = ay
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h < E {
		goto R
	}
	l = l + 1
	F = J
	G = G + 4
	goto M
S:
	be = *(*int32)(unsafe.Add(b, _consts[36]))
	*(*int32)(unsafe.Add(b, uint32(c))) = be
	m.StepsLeft = a - 1
	Fn13569(m, 2, 8756407, c)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	t = g
	u = j
	goto e
N:
	q = *(*int32)(unsafe.Add(b, uint32(c)+28))
	H = q * l
	I = *(*int32)(unsafe.Add(b, uint32(c)+44))
	a4 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	switch a4 - 2 {
	case 0, 2:
		goto T
	default:
	}
	au = q*k*I + H*(E-D)
	a5 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[35])))
	if a5 != 0 {
		goto U
	}
	av = au
V:
	m.StepsLeft = a - 1
	a6 = Fn13636(m, l0, av+a2)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto S
	}
	ay = F
	goto k
T:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aa
	aw = 3
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	ax = o + l<<(uint(aw)%32) + a8*k<<(uint(aw)%32)
	a9 = *(*int32)(unsafe.Add(b, uint32(ax)))
	ba = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	m.StepsLeft = a - 1
	bb = Fn13858(m, a9, j, ba, g, c+8, l0)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		ay = 0
		goto k
	}
	m.StepsLeft = a - 1
	Fn13568(m, 8603864, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	t = g
	u = j
	goto e
U:
	av = au << 2
	goto V
O:
	aA = az
	goto P
W:
	h = h + 1
	J = e
	goto Q
R:
	aB = h - l2
	i = H
	K = ap - l1<<(uint(ao)%32) + q*G
	e = J
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aA <= i {
		goto W
	}
	aC = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[35])))
	bg = *(*int32)(unsafe.Add(b, uint32(c)+16))
	switch bg - 2 {
	case 0, 2:
		goto Y
	default:
	}
	if aC != 0 {
		goto Z
	}
	m.StepsLeft = a - 1
	aD = Fn13628(m, l0)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aD != -1 {
		goto aa
	}
	aE = 0
ab:
	r = aE
	s = e
f:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = r
	aH = s
ac:
	if base.B2i32(i < l1)|base.B2i32(ai <= i)|(base.B2i32(i < 0)|base.B2i32(h < l2)) != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if base.B2i32(bl <= i)|base.B2i32(ae <= h)|base.B2i32(h < 0) != 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if bm <= h {
		goto c
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[35])))
	if bn != 0 {
		goto ad
	}
	bq = *(*int32)(unsafe.Add(b, uint32(d)))
	br = *(*int32)(unsafe.Add(b, uint32(bq+aB<<2)))
	*(*uint8)(unsafe.Add(b, uint32(br+(ap-l1)+i))) = uint8(aI)
c:
	i = i + 1
	K = K + 4
	e = aH
	goto X
Y:
	if aC != 0 {
		goto ae
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(e+g))))
	r = bk
	s = e + 1
	goto f
Z:
	m.StepsLeft = a - 1
	bh = Fn13632(m, c+24, l0)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		aH = e
		goto ac
	}
	r = 0
	s = e
	goto f
aa:
	aE = aD
	goto ab
ae:
	aF = *(*int32)(unsafe.Add(b, uint32(e+g)))
	aG = 16711935
	r = base.I32_rotr(aF&aG, int32(8)) | base.I32_rotr(aF, int32(24))&aG
	s = e + 4
	goto f
ad:
	bo = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[37])))
	bp = *(*int32)(unsafe.Add(b, uint32(bo+aB<<2)))
	*(*int32)(unsafe.Add(b, uint32(bp+K))) = aI
	goto c
z:
	m.StepsLeft = a - 1
	Fn4936(m, g)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = a - 1
	Fn4936(m, t)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn14291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, ba, bb, O, P, w, n, o, Q, R, S, T, U, V, x, bc int32
	var bd, W, X, be, d, i, Y, y, e, p, j, z, Z, aa, bf, bg int32
	var ab, bh, ac, bi, k, bj, bk, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var bl, am, an, bm, ao, A, ap, aq, ar, as, at, au, av, aw, ax, B int32
	var C, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, D, E, aO, g, f, b, F, l, bn, aP, aQ, aR, bo, G, H int32
	var h, I, aS, aT, aU, q, aV, aW, J, aX, aY, bp, K, L, r, s int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, bq, t, u, v, br, a9 int32
	_ = bk
	N = 0
	ba = base.I32_div_u_s(l1<<2+8, int32(3))
	bb = base.I32_div_u_s(l1+44, int32(45))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O != 0 {
		goto h
	}
	P = 21
i:
	w = ba + bb<<1 + P + 4
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(n-o) < uint32(w) {
		goto j
	}
	d = o
	i = O
	Y = n
k:
	y = int32(uint32(i) >> 16)
	e = int32(uint32(i)>>8) & 255
	p = int32(uint32(i)>>1) & 127
	if i == 0 {
		goto l
	}
	ac = 0
	if base.B2i32(l3 == ac)|(l1|p|e) == ac {
		goto m
	}
	k = 2
	bj = base.I32_div_u_s(p<<(uint(k)%32), int32(3))
	bk = base.B2i32(e == k)
	if e == k {
		goto n
	}
	ad = -2
o:
	if e != 0 {
		goto p
	}
	ae = 0
q:
	af = 1
	if e == k {
		goto r
	}
	ag = 2
s:
	if e != 0 {
		goto t
	}
	ah = 0
u:
	ai = l1 + p + ah
	if 45 <= uint32(ai) {
		goto v
	}
	aj = ai + 32
w:
	*(*uint8)(unsafe.Add(a, uint32(d-bj+ae-af))) = uint8(aj)
	if e == 0 {
		au = d
		goto b
	}
	if e == k {
		goto x
	}
	am = 0
	if l1 == am {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = l0 + 4
	A = bm
	ap = l1 - 1
z:
	aq = A & 63
	if aq != 0 {
		goto A
	}
	ar = 96
B:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ar)
	as = int32(uint32(A)>>6)&3 | y<<2
	if as != 0 {
		goto C
	}
	at = 96
D:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(at)
	aG = ao
	aH = ap
	aI = am
	aJ = 0
	aK = d + 2
E:
	aL = aG
	aM = aH
	aN = aK
	D = aI
	E = aJ
	aO = 1
F:
	g = aL
	f = aM
	b = aN
	F = aO
	l = p
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F != 0 {
		goto G
	}
	if f != 0 {
		goto H
	}
	a8 = 0
	if base.B2i32(l3 == a8)|base.B2i32(l == a8) != 0 {
		t = b
		u = D
		v = E
		goto a
	}
	bq = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bq)
	t = b + 1
	u = D
	v = E
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = br&a9 | (v<<16&16711680 | (u<<8 | l<<(uint(a9)%32)))
	m.StepsLeft = c
	return
d:
	az = C & 63
	if az != 0 {
		goto I
	}
	aA = 96
J:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aA)
	aB = int32(uint32(C)>>6)&3 | B<<2&60
	if aB != 0 {
		goto K
	}
	aC = 96
L:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aC)
	aD = 4
	aE = int32(uint32(B)>>(uint(aD)%32))&15 | y<<(uint(aD)%32)
	if aE != 0 {
		goto M
	}
	aF = 96
N:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aF)
	aG = ax
	aH = ay
	aI = ak
	aJ = 0
	aK = d + 3
	goto E
e:
	ax = av
	B = aw
	C = N
	ay = 0
	goto d
b:
	aL = l0
	aM = l1
	aN = au
	D = e
	E = y
	aO = 0
	goto F
O:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	m.StepsLeft = c
	return
h:
	P = N
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	R = 1
	S = n - Q - 16
	T = int32(uint32(S) >> (uint(R) % 32))
	if uint32(w) < uint32(T) {
		goto P
	}
	U = w
Q:
	V = U + S
	m.StepsLeft = c - 1
	x = Fn5001(m, Q, R, V, 17)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto R
	}
	if x == 0 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	W = 16
	X = x + W
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = X + (o - bd) - W
	i = be
	Y = X + V
	goto k
P:
	U = T
	goto Q
R:
	m.StepsLeft = c
	return
l:
	j = 0
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = d + j
	if j != 20 {
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))))
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bh)
		j = j + 1
		goto S
	}
	Z = 45
	if uint32(Z) <= uint32(l1) {
		goto T
	}
	aa = l1
U:
	bf = aa + 32
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bg | ab
	au = z + ab
	goto b
T:
	aa = Z
	goto U
m:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi - 1
	m.StepsLeft = c
	return
n:
	ad = -1
	goto o
p:
	ae = ad
	goto q
r:
	ag = af
	goto s
t:
	ah = ag
	goto u
v:
	aj = 77
	goto w
x:
	ak = 0
	if l1 == ak {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 1 {
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = l0 + 8
	B = al
	C = bl
	ay = l1 - 2
	goto d
V:
	av = l0
	aw = 0
	goto e
W:
	av = l0 + 4
	aw = al
	goto e
y:
	an = 0
	ao = l0
	A = an
	ap = an
	goto z
A:
	ar = aq + 32
	goto B
C:
	at = as + 32
	goto D
I:
	aA = az + 32
	goto J
K:
	aC = aB + 32
	goto L
M:
	aF = aE + 32
	goto N
G:
	if uint32(l) < 42 {
		goto X
	}
	bn = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bn)
	aP = 0
	if l3 != 0 {
		goto Y
	}
Z:
	aQ = 45
	if uint32(aQ) <= uint32(f) {
		goto aa
	}
	aR = f
ab:
	bo = aR + 32
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bo)
	G = b + 2
	H = aP
f:
	b = G
	F = 0
	l = H
	goto c
X:
	G = b
	H = l + 3
	goto f
ac:
	G = b + 1
	H = aP
	goto f
Y:
	if f == 0 {
		goto ac
	}
	goto Z
aa:
	aR = aQ
	goto ab
H:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 1 {
		goto ad
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if f == 2 {
		goto ae
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = g + 12
	L = f - 3
	r = bp
	s = q
g:
	aZ = r & 63
	if aZ != 0 {
		goto af
	}
	a0 = 96
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(a0)
	a1 = int32(uint32(h)>>2) & 63
	if a1 != 0 {
		goto ah
	}
	a2 = 96
ai:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a2)
	a3 = int32(uint32(r)>>6)&3 | s<<2&60
	if a3 != 0 {
		goto aj
	}
	a4 = 96
ak:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a4)
	a5 = 4
	a6 = int32(uint32(s)>>(uint(a5)%32))&15 | h<<(uint(a5)%32)&48
	if a6 != 0 {
		goto al
	}
	a7 = 96
am:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a7)
	g = K
	f = L
	b = b + 4
	F = 1
	goto c
ad:
	I = 0
	if l3 != 0 {
		K = g + 4
		L = I
		r = I
		s = I
		goto g
	}
	aS = 2
	aT = int32(uint32(h)>>(uint(aS)%32)) & 63
	if aT != 0 {
		goto an
	}
	aU = 96
ao:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aU)
	t = b + 1
	u = aS
	v = h & 3
	goto a
an:
	aU = aT + 32
	goto ao
ae:
	if l3 != 0 {
		goto ap
	}
	aV = int32(uint32(h)>>2) & 63
	if aV != 0 {
		goto aq
	}
	aW = 96
ar:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aW)
	J = 4
	aX = int32(uint32(q)>>(uint(J)%32))&15 | h<<(uint(J)%32)&48
	if aX != 0 {
		goto as
	}
	aY = 96
at:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aY)
	t = b + 2
	u = J
	v = q & 15
	goto a
ap:
	K = g + 8
	L = 0
	r = 0
	s = q
	goto g
aq:
	aW = aV + 32
	goto ar
as:
	aY = aX + 32
	goto at
af:
	a0 = aZ + 32
	goto ag
ah:
	a2 = a1 + 32
	goto ai
aj:
	a4 = a3 + 32
	goto ak
al:
	a7 = a6 + 32
	goto am
}
func Fn14337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, e, A, B, C, D, E, F, l, f, G int32
	var H, I, J, K, n, o, L, N, p, q, d, r, s, t, u, O int32
	var v, w, x, P, y, z, c int32
	b = 0
	g = 92
	if base.B2i32(base.B2i32(l4&1 == b)|(base.B2i32(l0 == g)|base.B2i32(l0 == 39)|(base.B2i32(l0 == 34)|base.B2i32(uint32(g) < uint32(l0-33)))) == b)|(base.B2i32(base.B2i32(l4&2 == b)|base.B2i32(25 < uint32(l0&-33-65)) == b)|base.B2i32(base.B2i32(l4&4 == b)|base.B2i32(9 < uint32(l0-48)) == b)) == b {
		goto j
	}
	return l0 + 65248
k:
	return l0 - 65248
j:
	h = 0
	if base.B2i32(l4&8 == h)|base.B2i32(l0 != 32) == h {
		goto l
	}
	if l4&48 == 0 {
		goto b
	}
	i = l0 - 65377
	j = base.B2i32(62 < uint32(i))
	k = 65552
	if j|base.B2i32(l4&k != k) == 0 {
		goto m
	}
	l = 65568
	if j|base.B2i32(l4&l != l) == 0 {
		goto n
	}
	n = base.B2i32(62 < uint32(i))
	o = 0
	if n|base.B2i32(l4&16 == o) == o {
		goto o
	}
	if n|base.B2i32(l4&32 == 0) != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[39]))))
	return N | 12288
l:
	return 12288
b:
	if l4&64 == 0 {
		goto c
	}
	if l0 != 34 {
		goto p
	}
	return 8221
m:
	e = l0 - 65376
	if 62 < uint32(l1-65377) {
		goto d
	}
	if l1 == 65438 {
		goto q
	}
	if base.B2i32(l1 != 65439)|base.B2i32(4 < uint32(l0-65418)) == 0 {
		D = 1
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(D)
		E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
		return E + 12290
	}
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	return F | 12288
q:
	if base.B2i32(4 < uint32(l0-65418))&base.B2i32(15 <= uint32(l0-65398)) == 0 {
		goto r
	}
	if e != 19 {
		goto d
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	return 12532
r:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	return B + 12289
n:
	f = l0 - 65376
	if 62 < uint32(l1-65377) {
		goto e
	}
	if l1 == 65438 {
		goto s
	}
	if base.B2i32(l1 != 65439)|base.B2i32(4 < uint32(l0-65418)) == 0 {
		I = 1
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(I)
		J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
		return J + 12290
	}
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	return K | 12288
s:
	if base.B2i32(4 < uint32(l0-65418))&base.B2i32(15 <= uint32(l0-65398)) != 0 {
		goto e
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	return H + 12289
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))))
	return L | 12288
a:
	return c
t:
	c = 34
	goto a
f:
	return 126
g:
	return 65507
c:
	if l4&3840 == 0 {
		goto h
	}
	q = l4 & 256
	d = 0
	if base.B2i32(base.B2i32(q == d)|(base.B2i32(l0 == 65340)|base.B2i32(l0 == 65287)|(base.B2i32(l0 == 65282)|base.B2i32(92 < uint32(l0-65281)))) == d)|(base.B2i32(base.B2i32(l4&512 == d)|base.B2i32(25 < uint32(l0-65345))&base.B2i32(26 <= uint32(l0-65313)) == d)|base.B2i32(base.B2i32(l4&1024 == d)|base.B2i32(9 < uint32(l0-65296)) == d)) != 0 {
		goto k
	}
	r = 0
	if base.B2i32(l4&2048 == r)|base.B2i32(l0 != 12288) == r {
		goto u
	}
	if base.B2i32(q == 0)|base.B2i32(l0 != 8722) != 0 {
		goto h
	}
	return 45
p:
	if l0 == 8254 {
		goto g
	}
	p = 65509
	if l0 == 92 {
		c = p
		goto a
	}
	if l0 == 126 {
		goto g
	}
	if l0 == 165 {
		c = p
		goto a
	}
	if l0 != 39 {
		goto c
	}
	return 8217
h:
	if l4&12288 == 0 {
		goto v
	}
	s = 0
	if base.B2i32(l4&4096 == s)|base.B2i32(83 < uint32(l0-12449)) == s {
		goto w
	}
	v = 0
	if base.B2i32(l4&8192 == v)|base.B2i32(82 < uint32(l0-12353)) == v {
		goto x
	}
	switch l0 - 12289 {
	case 0:
		c = 65380
		goto a
	case 1:
		goto y
	default:
	}
	switch l0 - 12300 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	switch l0 - 12443 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	switch l0 - 12539 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
v:
	if l4&32896 == 0 {
		goto i
	}
	y = 0
	if base.B2i32(l4&128 == y)|base.B2i32(1 < uint32(l0-12445))&base.B2i32(83 <= uint32(l0-12353)) == y {
		goto F
	}
	if base.B2i32(l4&32768 == 0)|base.B2i32(1 < uint32(l0-12541))&base.B2i32(83 <= uint32(l0-12449)) != 0 {
		goto i
	}
	return l0 - 96
u:
	return 32
w:
	t = l0 << 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[43]))))
	if u != 0 {
		goto G
	}
H:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[44]))))
	return O | 65280
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u | 65280
	goto H
x:
	w = l0 << 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[45]))))
	if x != 0 {
		goto I
	}
J:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[46]))))
	return P | 65280
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x | 65280
	goto J
D:
	return 65381
E:
	return 65392
C:
	return 65439
B:
	return 65438
A:
	return 65379
z:
	return 65378
y:
	return 65377
i:
	if l4&16384 == 0 {
		goto K
	}
	z = 92
	switch l0 - 65507 {
	case 0:
		goto f
	case 1:
		goto L
	case 2:
		c = z
		goto a
	default:
	}
	if l0 == 8254 {
		goto f
	}
	if l0 == 65340 {
		c = z
		goto a
	}
L:
	switch l0&-2 - 8216 {
	case 0:
		c = 39
		goto a
	default:
	case 4:
		goto t
	}
K:
	return l0
F:
	return l0 + 96
}
func Fn14404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var y, c, z, A, B, C, k, f, a, l, D, h, o, E, F, G int32
	var p, q, r, H, e, g, i, I, J, K, L, N, O, P, s, Q int32
	var R, t, S, T, U, u, V, v, W, X, w, Y, Z, aa, ab, j int32
	var ac, ad, n, ae, af, ag, x, ah, ai, aj int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = z
	A = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = A
	m.StepsLeft = d - 1
	B = Fn14281(m, l2, c+12, c+8, l1)
	b = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto c
	}
	k = l0
	f = l1 + 1
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if f != 1 {
		goto g
	}
	if l3 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ae == 0 {
		goto d
	}
	m.StepsLeft = d - 1
	af = Fn14281(m, l2, c+12, c+8, 2)
	b = m.M
	d = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ah = 32126
	*(*uint16)(unsafe.Add(b, uint32(x))) = uint16(ah)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x + 2
d:
	ai = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = ai
	aj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = aj
c:
	m.G0 = c + 16
	m.StepsLeft = d
	return
b:
	m.StepsLeft = d
	return
g:
	a = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(a) <= 1105 {
		goto h
	}
	if uint32(a+-8192) <= 1602 {
		goto i
	}
	if uint32(a-12288) <= 981 {
		goto j
	}
	if uint32(a-19968) <= 20903 {
		goto k
	}
	if 254 < uint32(a-65280) {
		goto l
	}
	p = a & 255
	if p == 4 {
		goto m
	}
	if p == 94 {
		goto n
	}
	if uint32(a-65281) <= 92 {
		goto o
	}
	if a&65534 != 65504 {
		goto p
	}
	H = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[47]))))
	e = H
a:
	g = e & -32897
	i = 0
	if base.B2i32(base.B2i32(g == i)&base.B2i32(a != i) == i)&base.B2i32(8352 < uint32(g-128)) == i {
		goto q
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if uint32(g) <= 127 {
		goto r
	}
	if s != 1 {
		goto s
	}
	m.StepsLeft = d - 1
	Z = Fn14281(m, l2, c+12, c+8, f)
	b = m.M
	d = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = ab
t:
	ac = e & 127
	*(*uint8)(unsafe.Add(b, uint32(j)+1)) = uint8(ac)
	ad = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(ad)
	n = j + 2
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
u:
	k = k + 4
	f = f - 1
	goto f
h:
	l = 0
	if a&2046 == 714 {
		e = l
		goto a
	}
	switch a - 324 {
	case 0, 4:
		e = l
		goto a
	case 1, 2, 3:
		goto v
	default:
	}
	if base.B2i32(a == 183)|base.B2i32(a == 593)|(base.B2i32(a == 609)|base.B2i32(a == 729)) != 0 {
		e = l
		goto a
	}
v:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[48]))))
	e = D
	goto a
i:
	if a == 8213 {
		goto w
	}
	h = 0
	if base.B2i32(a == 8481)|base.B2i32(a == 8457)|(base.B2i32(a == 8453)|base.B2i32(a&10223 == 8229))|(base.B2i32(a == 8214)|base.B2i32(a == 8211)|(base.B2i32(a&10235 == 8208)|base.B2i32(uint32(a-8560) < 10))) != 0 {
		e = h
		goto a
	}
	o = a & 10238
	if base.B2i32(o == 8806)|base.B2i32(uint32(a-8598) < 4) != 0 {
		e = h
		goto a
	}
	switch a - 8735 {
	case 0, 4:
		e = h
		goto a
	case 1, 2, 3:
		goto x
	default:
	}
	if base.B2i32(a == 8725)|base.B2i32(a == 8786)|base.B2i32(a == 8853) != 0 {
		e = h
		goto a
	}
x:
	if base.B2i32(a == 8895)|base.B2i32(uint32(a-9552) < 36)|(base.B2i32(a == 9737)|base.B2i32(uint32(a-9601) < 15))|(base.B2i32(o == 9660)|base.B2i32(uint32(a-9698) < 4)|base.B2i32(uint32(a-9619) < 3)) != 0 {
		e = h
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[49]))))
	e = E
	goto a
w:
	e = 41386
	goto a
j:
	if a == 12539 {
		goto y
	}
	if base.B2i32(a == 12963)|base.B2i32(13055 < uint32(a))|(base.B2i32(a == 12849)|base.B2i32(a == 12306))|(base.B2i32(a&13310 == 12294)|base.B2i32(uint32(a-12312) < 41)|(base.B2i32(uint32(a-12443) < 4)|base.B2i32(uint32(a-12540) < 3))) != 0 {
		e = 0
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[50]))))
	e = F
	goto a
y:
	e = 41380
	goto a
k:
	G = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[51]))))
	e = G
	goto a
l:
	e = 0
	goto a
m:
	e = 41447
	goto a
n:
	e = 41387
	goto a
o:
	e = a - 23392
	goto a
p:
	if a == 65507 {
		goto z
	}
	q = 0
A:
	if a == 65509 {
		goto B
	}
	r = q
C:
	e = r
	goto a
z:
	q = 41982
	goto A
B:
	r = 41892
	goto C
q:
	I = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = I
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = J
	m.StepsLeft = d - 1
	Fn14528(m, a, 9273, l2)
	b = m.M
	d = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = L
	N = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = N
	m.StepsLeft = d - 1
	O = Fn14281(m, l2, c+12, c+8, f-2)
	b = m.M
	d = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto u
	}
	goto c
r:
	if s != 0 {
		goto D
	}
E:
	if g == 126 {
		goto F
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(g)
	n = v + 1
	goto e
D:
	m.StepsLeft = d - 1
	Q = Fn14281(m, l2, c+12, c+8, f+1)
	b = m.M
	d = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	S = 32126
	*(*uint16)(unsafe.Add(b, uint32(t))) = uint16(S)
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t + 2
	goto E
F:
	m.StepsLeft = d - 1
	T = Fn14281(m, l2, c+12, c+8, f)
	b = m.M
	d = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	V = 32382
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(V)
	n = u + 2
	goto e
s:
	m.StepsLeft = d - 1
	W = Fn14281(m, l2, c+12, c+8, f+2)
	b = m.M
	d = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	Y = 31614
	*(*uint16)(unsafe.Add(b, uint32(w))) = uint16(Y)
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 1
	j = w + 2
	goto t
}
func Fn14466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, U, V, W, X, o, Y, p, Z, aa, ab, ac, q, ad, ae int32
	var af, ag, c, r, s, ah, ai, t, aj, ak, al, u, am, i, v, f int32
	var j, w, x, an, ao, ap, aq, y, ar, as, at, au, z, A, B, av int32
	var aw, C, ax, ay, az, aA, k, D, g, l, E, F, aB, aC, aD, aE int32
	var G, aF, aG, aH, aI, H, I, J, aJ, aK, K, aL, aM, aN, L, e int32
	var N, O, aO, aP, aQ, aR, P, aS, aT, aU, aV, Q, R, S, aW, aX int32
	var T, aY, aZ, d int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h != 0 {
		goto f
	}
	if l0 == 38 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-32) <= 94 {
		goto h
	}
	t = -1
	m.StepsLeft = b - 1
	aj = m.T0[s].(func(*base.Module, int32, int32) int32)(m, t, r)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if 0 <= aj {
		goto a
	}
	d = t
c:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return -1
a:
	d = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = c | L&65535
	N = e & -1024
	if N != 56320 {
		goto j
	}
	O = L & 268369920
	if O != 0 {
		goto k
	}
	P = -1
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, P, aS)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if 0 <= aU {
		goto a
	}
	d = P
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 9
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aN | c<<6
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 8
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = k & 65535
	g = D | int32(uint32(c)>>4)
	l = c << 12 & 61440
	E = k & 64512
	if E != 56320 {
		goto n
	}
	F = k & 268369920
	if F != 0 {
		goto o
	}
	G = -1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, G, aF)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if 0 <= aH {
		goto a
	}
	d = G
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 7
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aA | c<<2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 6
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = az | c<<8
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 5
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = i & 65535
	f = v | int32(uint32(c)>>2)
	j = c << 14 & 49152
	w = i & 64512
	if w != 56320 {
		goto s
	}
	x = i & 268369920
	if x != 0 {
		goto t
	}
	y = -1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, y, ar)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if 0 <= at {
		goto a
	}
	d = y
	goto c
u:
	u = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = u
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = am | c<<(uint(u)%32)
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = al | c<<10
	goto a
f:
	n = l0 - 65
	if uint32(n) < 26 {
		c = n
		goto e
	}
	if uint32(l0-97) <= 25 {
		goto w
	}
	if uint32(l0-48) <= 9 {
		goto x
	}
	switch l0 - 43 {
	case 0:
		c = 62
		goto e
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	q = -1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, q, ad)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if 0 <= af {
		goto a
	}
	d = q
	goto c
e:
	switch h - 3 {
	case 0:
		goto u
	case 1:
		goto r
	case 2:
		goto q
	case 3:
		goto p
	case 4:
		goto m
	case 5:
		goto l
	case 6:
		goto i
	default:
		goto v
	}
w:
	c = l0 - 71
	goto e
x:
	c = l0 + 4
	goto e
y:
	c = 63
	goto e
z:
	if h == 1 {
		goto A
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Y == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	p = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, p, Z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if 0 <= ab {
		goto a
	}
	d = p
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, 38, U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if 0 <= W {
		goto a
	}
	goto d
b:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto a
h:
	m.StepsLeft = b - 1
	ah = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah < 0 {
		goto d
	}
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = 0
	if base.B2i32(base.B2i32(f == 38)|base.B2i32(uint32(v) < 32) == B)&base.B2i32(uint32(f) < 127) == B {
		goto C
	}
	C = -1
	m.StepsLeft = b - 1
	ax = m.T0[A].(func(*base.Module, int32, int32) int32)(m, C, z)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if 0 <= ax {
		goto a
	}
	d = C
	goto c
s:
	if w != 55296 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f<<16&67043328 | j + 4194304
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f&1023|int32(uint32(x)>>6), an)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap < 0 {
		goto d
	}
	goto a
C:
	m.StepsLeft = b - 1
	av = m.T0[A].(func(*base.Module, int32, int32) int32)(m, f, z)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av < 0 {
		goto d
	}
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = 0
	if base.B2i32(base.B2i32(g == 38)|base.B2i32(uint32(D) < 32) == J)&base.B2i32(uint32(g) < 127) == J {
		goto E
	}
	K = -1
	m.StepsLeft = b - 1
	aL = m.T0[I].(func(*base.Module, int32, int32) int32)(m, K, H)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if 0 <= aL {
		goto a
	}
	d = K
	goto c
n:
	if E != 55296 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = g<<16&67043328 | l + 4194304
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, g&1023|int32(uint32(F)>>6), aB)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD < 0 {
		goto d
	}
	goto a
E:
	m.StepsLeft = b - 1
	aJ = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ < 0 {
		goto d
	}
	goto a
F:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(e != 38)&base.B2i32(4294967200 < uint32(e-127)) == Q {
		goto G
	}
	T = -1
	m.StepsLeft = b - 1
	aY = m.T0[S].(func(*base.Module, int32, int32) int32)(m, T, R)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY < 0 {
		d = T
		goto c
	}
	goto a
j:
	if N != 55296 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = e<<16&67043328 + 4194304
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, e&1023|int32(uint32(O)>>6), aO)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ < 0 {
		goto d
	}
	goto a
G:
	m.StepsLeft = b - 1
	aW = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW < 0 {
		goto d
	}
	goto a
	goto a
}
func Fn14653(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aK, f, aL, T, w, aM, H, aN, aO, U, V, aP, g, I, aQ int32
	var aR, W, aS, aT, J, aU, aV, X, Y, aW, q, K, aX, aY, Z, aZ int32
	var a0, L, aa, ab, ac, a1, a2, c, r, s, a3, ad, a4, ae, af, a5 int32
	var a6, a7, a8, a9, ba, t, bb, bc, bd, x, y, be, ag, u, v, N int32
	var O, ah, P, d, bf, e, bg, j, ai, k, aj, ak, al, Q, R, l int32
	var bh, bi, bj, am, bk, bl, bm, an, bn, h, z, bo, ao, ap, n, aq int32
	var ar, A, S, as, bp, at, au, bq, i, B, br, av, aw, o, ax, ay int32
	var C, az, aA, bs, bt, bu, bv, aB, bw, bx, by, aC, bz, bA, bB, aD int32
	var bC, bD, bE, aE, bF, aF, bG, aG, aH, aI, aJ, D, E, F, G, bH int32
	p = 0
	aK = m.G0
	f = aK - 16
	m.G0 = f
	aL = *(*int32)(unsafe.Add(a, _consts[52]))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-6) <= 4294967291 {
		goto n
	}
	H = l0 + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 6 {
		goto o
	}
	U = 1
	m.StepsLeft = b - 1
	V = Fn690(m, H, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if V == 0 {
		aI = H
		aJ = U
		goto h
	}
	g = V
p:
	I = l0 - -64
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aQ == 4 {
		goto q
	}
	W = 2
	m.StepsLeft = b - 1
	aS = Fn697(m, I, f+12, W)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		aG = I
		aH = W
		goto i
	}
r:
	if w == 2 {
		c = aL
		r = p
		goto c
	}
	J = l0 + 80
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aU == 6 {
		goto s
	}
	X = 3
	m.StepsLeft = b - 1
	Y = Fn690(m, J, X)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if Y == 0 {
		aI = J
		aJ = X
		goto h
	}
	q = Y
t:
	if uint32(w) < 4 {
		c = q
		r = p
		goto c
	}
	K = l0 + 96
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aX == 4 {
		goto u
	}
	Z = 4
	m.StepsLeft = b - 1
	aZ = Fn697(m, K, f+8, Z)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		aG = K
		aH = Z
		goto i
	}
v:
	if w != 5 {
		c = q
		r = p
		goto c
	}
	L = l0 + 112
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aa != 6 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	c = q
	r = a2
c:
	m.StepsLeft = b - 1
	s = Fn14581(m, r, 5)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ad = Fn14584(m, g, s)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = 0
	if base.B2i32(af <= ae)&base.B2i32(uint32(ad) < uint32(ae)) == af {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 3 <= uint32(a9) {
		goto z
	}
	m.StepsLeft = b - 1
	t = Fn14584(m, c, s)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if t == 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = bd - ad
	y = 0
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	switch be {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		u = y
		v = y
	}
g:
	N = base.I32_div_u_s(u, t)
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = base.I32_div_u_s(int32(-1), O)
	P = base.I32_div_u_s(v, t)
	if base.B2i32(uint32(ah) < uint32(N))|base.B2i32(uint32(ah) < uint32(P)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn14597(m, c, 0, u-t*N, s)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn14597(m, c, 0, v-t*P, s)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	j = O * N
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(-25-ai) < uint32(j) {
		goto e
	}
	k = O * P
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(-25-aj) < uint32(k) {
		goto e
	}
	ak = ai + j
	al = k + aj
	if uint32(-25-al) < uint32(ak) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = ak + al
	if uint32(-25-R) < uint32(Q) {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn4998(m, 1, Q, R&-8+24)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if l == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R + Q
	h = l + 16
	if j != 0 {
		goto F
	}
	ao = h
G:
	S = ao
H:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as != 0 {
		goto I
	}
J:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = S + bp
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if au != 0 {
		goto K
	}
L:
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = at + bq
	if k != 0 {
		goto M
	}
	av = i
N:
	az = av
O:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aA != 0 {
		goto P
	}
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(h+bs))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bu&64 != 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = bv - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
j:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bx&64 != 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = by - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn673(m, F, E, 0, G, D)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn672(m, 2, 5)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		D = p
		E = p
		F = T
		G = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
h:
	D = aI
	E = aJ
	F = 9
	G = 4
	goto f
o:
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	g = aO
	goto p
i:
	D = aG
	E = aH
	F = 9
	G = 0
	goto f
q:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aR
	goto r
s:
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	q = aV
	goto t
u:
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aY
	goto v
w:
	if aa == 1 {
		c = q
		r = p
		goto c
	}
	ab = 5
	m.StepsLeft = b - 1
	ac = Fn690(m, L, ab)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ac != 0 {
		c = q
		r = ac
		goto c
	}
	D = L
	E = ab
	F = 9
	G = 5
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a5&64 == 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
y:
	m.StepsLeft = b - 1
	Fn685(m, 3)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn680(m, 4, 8810100, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn685(m, 3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
D:
	ag = int32(uint32(x) >> 1)
	u = ag
	v = x - ag
	goto g
B:
	u = x
	v = y
	goto g
C:
	u = y
	v = x
	goto g
d:
	aF = 0
	m.StepsLeft = b - 1
	Fn4475(m, aF, 8413304, aF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
e:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bA&64 != 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = bB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
l:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bD&64 != 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = bE - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
E:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bi&64 != 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	am = bj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
m:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bl&64 != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	an = bm - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
R:
	if z != 0 {
		goto S
	}
T:
	ap = h + j
	n = h + z
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ap) <= uint32(n) {
		goto V
	}
	aq = n - h
	ar = ap - n
	if aq < ar {
		goto W
	}
	A = ar
X:
	if A != 0 {
		goto Y
	}
Z:
	n = n + A
	goto U
F:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 1 {
		goto R
	}
	if j != 0 {
		goto aa
	}
ab:
	ao = h + j
	goto G
aa:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	base.MemoryFill(m, h, bo, j)
	goto ab
S:
	base.MemoryCopy(m, h, c+16, z)
	goto T
V:
	S = n
	goto H
W:
	A = aq
	goto X
Y:
	base.MemoryCopy(m, n, h, A)
	goto Z
I:
	base.MemoryCopy(m, S, d+16, as)
	goto J
K:
	base.MemoryCopy(m, at, g+16, au)
	goto L
ac:
	if B != 0 {
		goto ad
	}
ae:
	aw = i + k
	o = i + B
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aw) <= uint32(o) {
		goto ag
	}
	ax = o - i
	ay = aw - o
	if ax < ay {
		goto ah
	}
	C = ay
ai:
	if C != 0 {
		goto aj
	}
ak:
	o = o + C
	goto af
M:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != 1 {
		goto ac
	}
	if k != 0 {
		goto al
	}
am:
	av = i + k
	goto N
al:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	base.MemoryFill(m, i, br, k)
	goto am
ad:
	base.MemoryCopy(m, i, c+16, B)
	goto ae
ag:
	az = o
	goto O
ah:
	C = ax
	goto ai
aj:
	base.MemoryCopy(m, o, i, C)
	goto ak
P:
	base.MemoryCopy(m, az, e+16, aA)
	goto Q
}
func Fn15310(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aK, c, e, X, Y, Z, aL, aM, aN, aO, aP, aQ, w, aa, ab int32
	var aR, ac, ad, aS, aT, x, d, aU, aV, ae, af, k, ag, aW, aX, aY int32
	var aZ, a0, ah, h, ai, aj, y, a1, a2, a3, a4, a5, a6, z, a7, A int32
	var B, a8, ak, C, a9, ba, bb, bc, bd, D, al, p, E, F, G, am int32
	var an, be, bf, bg, bh, bi, bj, bk, bl, bm, f, q, H, I, ao, l int32
	var J, K, bn, bo, ap, bp, aq, L, N, bq, br, r, s, bs, ar, t int32
	var as, bt, bu, bv, at, au, O, bw, bx, by, bz, bA, bB, P, bC, av int32
	var bD, u, Q, aw, R, ax, ay, S, T, U, v, az, V, W, aA, bE int32
	var bF, bG, aB, i, bH, aC, bI, aD, bJ, aE, n, bK, aF, bL, bM, bN int32
	var bO, bP, bQ, aG, g, aH, bR, bS, bT, bU, bV, bW, aI, o int32
	var aJ int64
	j = 0
	aK = m.G0
	c = aK - 112
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == j {
		o = j
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == 0 {
		o = j
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+48))
	if Y == 0 {
		o = j
		goto b
	}
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if Z == 0 {
		o = j
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aM&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aP = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	w = aP
i:
	aa = e + l1<<2 + 52
	*(*int32)(unsafe.Add(a, uint32(aa))) = w
	ab = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ac = aR & ab
	if ac != 0 {
		goto j
	}
	ad = 10016
k:
	m.StepsLeft = b - 1
	Fn4509(m, w, 8, ad, ac)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.MemoryFill(m, c+4, int32(0), int32(92))
	aT = *(*int32)(unsafe.Add(a, _consts[53]))
	x = aT << 2
	d = Z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU == 0 {
		o = ab
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aV
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	k = Fn17670(m, af)
	a = m.M
	b = m.StepsLeft
	ag = k&-8 + 24
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aW&ae != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aZ = Fn4984(m, ag)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ah = 22
	h = aZ
n:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	aj = h + 16
	if k != 0 {
		goto o
	}
p:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+k))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	a1 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1
	if x == y {
		z = ai
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a2&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	a5 = Fn4992(m, x, 1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	z = a5
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	a7 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = base.B2i32(a7 != -1)
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	if aJ == 0 {
		goto r
	}
	A = base.I32_wrap_i64(aJ) | 524288
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A | 2048
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
e:
	f = c + 4
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(q)
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(q)
	H = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if H == q {
		goto c
	}
	I = 12
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(I) <= uint32(ao) {
		goto u
	}
	l = ao
v:
	J = H + 8
	K = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != l<<1 {
		goto x
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bp&64 == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H+l*20)+8))
	if aq&100663296 == 0 {
		goto c
	}
	L = l<<1 + 2
	N = I - l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(int64(bq) | int64(int32(uint32(aq)>>19)&192<<(uint(L)%32)))
	L = L + 2
	N = N - 1
	goto y
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	aN = Fn4934(m, 44)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = aN
	goto i
j:
	ad = 10015
	goto k
m:
	m.StepsLeft = b - 1
	aX = Fn4934(m, ag)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ah = 150
	h = aX
	goto n
o:
	base.MemoryCopy(m, aj, af, k)
	goto p
q:
	m.StepsLeft = b - 1
	a3 = Fn5014(m, x, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	z = a3
	goto d
r:
	A = 524289
	goto s
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A&16384 != 0 {
		goto z
	}
	ak = 1
A:
	C = a8 + ak
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a9&1 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bc = Fn4987(m, C, 20, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	D = bc
C:
	al = 0
	p = al
	E = al
	F = D
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == C {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	m.StepsLeft = b - 1
	Fn750(m, F, bk+E, base.B2i32(p == 0), bl&1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	p = p + 1
	E = E + 16
	F = F + 20
	goto D
z:
	ak = 2
	goto A
B:
	m.StepsLeft = b - 1
	ba = Fn4988(m, C, 20, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	D = ba
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D + 20
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	if am == -1 {
		goto F
	}
	an = am
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B)+11)))
	if be&6 != 0 {
		goto H
	}
I:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bh<<4)+11)))
	if bi&8 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G - 1
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj | 16384
	goto e
F:
	an = G
	goto G
H:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf | 4096
	goto I
J:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	r = Fn17670(m, br)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn4984(m, r+1)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = ar + t
	if uint32(as) < uint32(ar+r) {
		goto L
	}
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(s+r))) = uint8(bv)
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 13
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = au
	m.StepsLeft = b - 1
	O = Fn4548(m, at, s, r, c+96)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if O != 0 {
		goto M
	}
	av = au
N:
	m.StepsLeft = b - 1
	Fn4936(m, s)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	u = 12114240
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if Q == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if base.B2i32(R == 0)|base.B2i32(R != ax) != 0 {
		V = R
		W = ax
		goto g
	}
	ay = 1
	S = Q + ay
	T = aw + ay
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if v == 0 {
		V = v
		W = U
		goto g
	}
	az = 1
	if v == U {
		S = S + az
		T = T + az
		goto P
	}
	V = v
	W = U
g:
	if V-W != 0 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if aA == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, _consts[56]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+336))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aB = 0
	m.StepsLeft = b - 1
	i = Fn250(m, av+32, bF, 2, bG&1, aB, aB)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[56]))
	bI = *(*int32)(unsafe.Add(a, uint32(aC)+340))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bI
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+376))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = aD
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bJ&64 != 0 {
		goto R
	}
	aE = 262
S:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	m.StepsLeft = b - 1
	n = Fn4450(m, c+96, 0, 8751438, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aF = n&-8 + 24
	bL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bM&1 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bP = Fn4984(m, aF)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aG = 22
	g = bP
U:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	aH = g + 16
	if n != 0 {
		goto V
	}
W:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+n))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	Fn4936(m, bS)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[56]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bW&64 != 0 {
		goto X
	}
	aI = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = aI
f:
	d = d + 32
	goto l
c:
	goto J
u:
	l = I
	goto v
x:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = K + 2
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(int64(bn) | int64(int32(uint32(bo)>>19)&192<<(uint(ap)%32)))
	J = J + 20
	K = ap
	goto w
L:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(s+t))) = uint8(bu)
	t = t + 1
	goto K
M:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if bx&128 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	bA = Fn4966(m)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	P = bA
aa:
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	base.MemoryCopy(m, P, c+4, int32(92))
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	av = bC
	goto N
Z:
	m.StepsLeft = b - 1
	by = Fn4934(m, 92)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	P = by
	goto aa
Q:
	u = u + 8
	goto O
R:
	aE = 6
	goto S
T:
	m.StepsLeft = b - 1
	bN = Fn4934(m, aF)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aG = 150
	g = bN
	goto U
V:
	base.MemoryCopy(m, aH, bL, n)
	goto W
X:
	aI = 6
	goto Y
}
func Fn15666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bA, c, D, am, an, bB, E, F, bC, bD, bE, bF, ao, G, ap int32
	var bG, bH, bI, aq, bJ, bK, bL, bM, ar, as, bN, H, I, at, bO, bP int32
	var bQ, J, au, av, K, L, aw, n, N, ax, bR, bS, bT, r, ay, bU int32
	var O, e, bV, az, aA, bW, aB, P, aC, bX, Q, bY, aD, aE, aF, aG int32
	var aH, aI, o, aJ, R, S, aK, aL, T, bZ, aM, s, t, U, V, aN int32
	var b0, g, aO, W, aP, b1, X, b2, aQ, aR, aS, aT, aU, aV, p, aW int32
	var Y, Z, aX, y, aY, aa, aZ, b3, q, a0, a1, ab, b4, a2, b5, d int32
	var f, a3, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, a4, cg, a5, ch int32
	var ci, cj, ck, a6, a7, a8, cl, ac, cm, cn, ad, ae, co, cp, a9, cq int32
	var cr, ba, cs, u, ct, bb, bc, i, h, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, bd, cE, z, A, be, bf, af, bg, bh, cF, cG, j, cH int32
	var bi, ag, B, v, bj, w, bk, ah, bl, bm, bn, bo, bp, cI, k, bq int64
	var C, br, ai, bs, bt, bu, bv, bw, cJ, l, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, aj int64
	var bx, ak, al, by, bz int64
	_, _ = cy, cA
	x = 0
	bi = 0
	bA = m.G0
	c = bA - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if D == x {
		j = x
		goto c
	}
	am = 64
	if uint32(am) <= uint32(D) {
		goto o
	}
	an = D
p:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = bB
	ag = bi
	B = bi
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*int16)(unsafe.Add(a, uint32(E))))
	if F != -2 {
		goto r
	}
s:
	v = int64(1)<<(uint(ag)%64) | B
j:
	bj = ag + 1
	if base.I64_extend_i32_u(an) != bj {
		E = E + 2
		ag = bj
		B = v
		goto q
	}
	if v == 0 {
		j = x
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bF != 0 {
		j = x
		goto c
	}
	ao = 0
	G = ao
	ap = ao
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bI = bH & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bI)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if aq != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	bL = Fn15681(m, l0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	H = bL
	I = ar
	at = base.B2i32(ar == 0)
w:
	if at != 0 {
		goto x
	}
y:
	if H == 101 {
		goto z
	}
	J = H
	au = 20
	av = I
A:
	if av&255 != 0 {
		j = J
		goto c
	}
	K = J
	L = au
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if K != 0 {
		z = K
		A = aw
		goto g
	}
	n = aw
	N = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	bf = n
	af = 0
E:
	bg = 0
	if l4|base.B2i32(L < bg)|(af|base.B2i32(bf == bg)) != 0 {
		j = af
		goto c
	}
	m.StepsLeft = b - 1
	bh = Fn15463(m, l0, c+44)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cG == 0 {
		K = bh
		L = -1
		goto B
	}
	j = bh
c:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cH
	m.G0 = c + 96
	m.StepsLeft = b
	return j
o:
	an = am
	goto p
r:
	if F < 0 {
		v = B
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+F*12)+10)))
	if bE&32 == 0 {
		v = B
		goto j
	}
	goto s
F:
	as = 1
	bN = aq - as
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(bN)
	H = 0
	I = ap
	at = as
	goto w
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+8)))
	if bK != 0 {
		goto F
	}
	goto v
a:
	m.StepsLeft = b
	return 0
x:
	if uint32(G) < 9 {
		G = G + 1
		ap = I
		goto t
	}
	goto y
z:
	m.StepsLeft = b - 1
	bO = Fn15463(m, l0, c+44)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	J = bO
	au = -1
	av = bQ
	goto A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	if z != 101 {
		goto G
	}
	be = 0
H:
	bf = A
	af = be
	goto E
I:
	z = bd
	A = h
	goto g
d:
	cu = *(*int32)(unsafe.Add(a, _consts[58]))
	if cu != 0 {
		goto J
	}
K:
	cC = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[cC].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if i|base.B2i32(h == 0) != 0 {
		z = i
		A = h
		goto g
	}
	m.StepsLeft = b - 1
	bd = Fn15462(m, l0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if bd == 0 {
		n = h
		N = N + 1
		goto C
	}
	goto I
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bq = int64(*(*uint16)(unsafe.Add(a, uint32(bZ)+8)))
	if bq == 0 {
		goto L
	}
	s = aL
	t = T
	U = 20
	V = 0
	C = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(s) {
		goto N
	}
	g = s + e
	aO = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= aO {
		goto O
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	aP = W & 255
	if 0 <= W {
		goto P
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= X {
		goto Q
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	br = base.I64_extend_i32_u(aQ) & 255
	if 0 <= aQ {
		l = br
		p = g
		goto e
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	ai = 255
	bs = base.I64_extend_i32_u(aR)&ai ^ (base.I64_extend_i32_u(W)&ai<<14 ^ base.I64_extend_i32_u(X)&ai<<7 ^ br<<21) ^ 270548992
	if 0 <= aR {
		l = bs
		p = g + 3
		goto e
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	bt = base.I64_extend_i32_u(aS)&255 ^ bs<<7 ^ 16384
	if 0 <= aS {
		l = bt
		p = g + 4
		goto e
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	bu = base.I64_extend_i32_u(aT)&255 ^ bt<<7 ^ 16384
	if 0 <= aT {
		l = bu
		p = g + 5
		goto e
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	bv = base.I64_extend_i32_u(aU)&255 ^ bu<<7 ^ 16384
	if 0 <= aU {
		l = bv
		p = g + 6
		goto e
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	bw = base.I64_extend_i32_u(aV)&255 ^ bv<<7 ^ 16384
	if 0 <= aV {
		l = bw
		p = g + 7
		goto e
	}
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	l = cJ | bw<<8 ^ 32768
	p = g + 8
e:
	if 4294967296 <= uint64(l) {
		goto R
	}
	aW = base.I32_wrap_i64(l)
S:
	Y = aW
	Z = p - g + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = Y
	aX = Z&255 + s
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(y) < 128 {
		aa = y
		aZ = aX
		goto m
	}
	aY = 1
	q = y
	a0 = aX
	a1 = aY
	ab = int32(uint32(y-12) >> (uint(aY) % 32))
T:
	b4 = base.B2i32(uint32(ab+t) <= uint32(r))
	if b4 == 0 {
		goto U
	}
	d = t + e
	f = c + 56
	switch q {
	case 0, 11:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8, 9:
		goto ad
	case 10:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32(q-12) >> (uint(ac) % 32))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(q&ac<<(uint(ac)%32))+uint32(_consts[60]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cm)
b:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = cn + V
	if base.B2i32(int64(uint64(v)>>(uint(C)%64))&1 == 0)|base.B2i32(63 < uint64(C)) != 0 {
		goto h
	}
	ae = 0
	if l4 == ae {
		u = ae
		goto i
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if co&8 == 0 {
		goto h
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if cp&8 == 0 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(ad)))
	al = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if uint64(al) < uint64(ak) {
		goto af
	}
	by = al - ak
ag:
	if uint64(by) < 3 {
		u = ae
		goto i
	}
h:
	a9 = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+U)))
	m.StepsLeft = b - 1
	ba = Fn15658(m, c+56, ad, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if ba != 0 {
		i = a9
		h = ba
		goto d
	}
	u = a9
i:
	if a1 != 0 {
		goto ah
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[61]))))
	bb = ct
ai:
	bc = 0
	bz = C + 1
	if uint64(bq) <= uint64(bz) {
		i = u
		h = bc
		goto d
	}
	if uint32(ab+t) <= uint32(r) {
		s = a0
		t = bb + t
		U = U + 4
		V = V + 40
		C = bz
		goto M
	}
	i = u
	h = bc
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	j = 7
	goto c
D:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = w
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bS
	m.StepsLeft = b - 1
	Fn15464(m, l0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r < 0 {
		goto ak
	}
	O = r + 5
	m.StepsLeft = b - 1
	e = Fn15333(m, base.I64_extend_i32_u(O))
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if e == 0 {
		goto aj
	}
	if O != 0 {
		goto al
	}
am:
	az = 0
	m.StepsLeft = b - 1
	aA = Fn15508(m, l0, az, r, e, az)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aA != 0 {
		i = aA
		h = n
		goto d
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= aB {
		goto an
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aC = P & 255
	if 0 <= P {
		goto ao
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= Q {
		goto ap
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bk = base.I64_extend_i32_u(aD) & 255
	if 0 <= aD {
		k = bk
		o = e
		goto f
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	ah = 255
	bl = base.I64_extend_i32_u(aE)&ah ^ (base.I64_extend_i32_u(P)&ah<<14 ^ base.I64_extend_i32_u(Q)&ah<<7 ^ bk<<21) ^ 270548992
	if 0 <= aE {
		k = bl
		o = e + 3
		goto f
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	bm = base.I64_extend_i32_u(aF)&255 ^ bl<<7 ^ 16384
	if 0 <= aF {
		k = bm
		o = e + 4
		goto f
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	bn = base.I64_extend_i32_u(aG)&255 ^ bm<<7 ^ 16384
	if 0 <= aG {
		k = bn
		o = e + 5
		goto f
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	bo = base.I64_extend_i32_u(aH)&255 ^ bn<<7 ^ 16384
	if 0 <= aH {
		k = bo
		o = e + 6
		goto f
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	bp = base.I64_extend_i32_u(aI)&255 ^ bo<<7 ^ 16384
	if 0 <= aI {
		k = bp
		o = e + 7
		goto f
	}
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	k = cI | bp<<8 ^ 32768
	o = e + 8
f:
	if 4294967296 <= uint64(k) {
		goto aq
	}
	aJ = base.I32_wrap_i64(k)
ar:
	R = aJ
	S = o - e + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = R
	aK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(aK) <= 98307 {
		aL = S & 255
		T = aK
		goto k
	}
	i = 11
	h = n
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8555764
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 94520
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8862238
	ay = 11
	m.StepsLeft = b - 1
	Fn15322(m, ay, 8774127, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	j = ay
	goto c
al:
	base.MemoryFill(m, e, int32(0), O)
	goto am
an:
	aL = 1
	T = aB
	goto k
ao:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = bX&127<<7 | aC
	S = 2
	goto n
ap:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = Q&255 | (aC<<7&16256 | bY&127<<14)
	S = 3
	goto n
aq:
	aJ = -1
	goto ar
L:
	aM = 0
	i = aM
	h = aM
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 94551
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8555764
	aN = 11
	m.StepsLeft = b - 1
	Fn15322(m, aN, 8774127, c+32)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	i = aN
	h = 0
	goto d
m:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[61]))))
	q = aa
	a0 = aZ
	a1 = 0
	ab = b3
	goto T
O:
	aa = aO
	aZ = s + 1
	goto m
P:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = b1&127<<7 | aP
	Z = 2
	goto l
Q:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = X&255 | (aP<<7&16256 | b2&127<<14)
	Z = 3
	goto l
R:
	aW = -1
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 94557
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8555764
	a2 = 11
	m.StepsLeft = b - 1
	Fn15322(m, a2, 8774127, c+16)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	u = a2
	goto i
ad:
	cl = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(q - 8)
	goto b
ac:
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aj = cX + (cY<<48 | cZ<<56 | c0<<40 | c1<<32 | c2<<24 | c3<<16 | c4<<8)
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	a6 = 8
	if aj&4503599627370495 != 0 {
		goto as
	}
	a7 = a6
at:
	bx = 9218868437227405312
	if aj&bx != bx {
		goto au
	}
	a8 = a7
av:
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(a8)
	goto b
ab:
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	ck = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(f))) = cP + (cV<<48 | cW<<56 | cU<<40 | cT<<32 | cS<<24 | cR<<16 | cQ<<8)
	goto b
aa:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cj = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(f))) = cL | (cN<<16 | cO<<24 | cM<<8) | base.I64_extend_i32_u(ch|ci<<8)<<32
	goto b
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cg)
	a5 = 16711935
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(base.I32_rotr(a4, int32(24))&a5 | base.I32_rotr(a4&a5, int32(8)))
	goto b
Y:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cf = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cf)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(cc | (cd<<8 | ce<<16))
	goto b
X:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cb = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cb)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(b9 | ca<<8)
	goto b
W:
	cK = int64(*(*int8)(unsafe.Add(a, uint32(d))))
	b8 = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b8)
	*(*int64)(unsafe.Add(a, uint32(f))) = cK
	goto b
V:
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b7)
	goto b
ae:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a3
	b6 = 1025
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	goto b
as:
	a7 = 1
	goto at
au:
	a8 = a6
	goto av
af:
	by = ak - al
	goto ag
ah:
	bb = int32(uint32(q-12) >> 1)
	goto ai
J:
	cv = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = 13453036
	cz = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = cz - cw
	cA = 13453072
	cB = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cB - 1
	goto K
G:
	be = z
	goto H
}
func Fn15679(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b7, d, b8, b9, ca, cb, bd, cc, be, bf, cd, ce, cf, bg, e, cg int32
	var ao, ap, f, i, v, bh, ch, bi, ci, cj, g, ck, w, x, aq, R int32
	var cl, ar, as, cm, cn, bj, bk, p, at, S, bl, co, bm, bn, cp, cq int32
	var cr, bo, T, bp, bq, au, av, br, cs, aw, bs, ax, k, ct, cu, cv int32
	var cw, cx, cy, cz, cA, ay, U, y, z, az, q, bt, A, bu, bv, cB int32
	var cC, cD, cE, aA, aB, aC, bw, V, W, X, bx, aD, aE, aF, n, by int32
	var o, cF, cG, h, cH, B, C, aG, Y, cI, aH, aI, cJ, cK, bz, bA int32
	var r, aJ, Z, bB, cL, bC, bD, cM, cN, cO, bE, aa, bF, bG, aK, aL int32
	var bH, cP, aM, bI, aN, l, cQ, cR, cS, cT, cU, cV, cW, cX, aO, ab int32
	var D, E, aP, s, bJ, F, bK, bL, cY, cZ, c0, c1, aQ, aR, aS, bM int32
	var bN, bO, bP, c2, aT, aU, ac, aV, G, H, aW, t, bQ, I, bR, bS int32
	var c3, c4, c5, c6, aX, aY, aZ, bT, ad, ae, af, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, u, ag, J, bU, bV, di, dj, dk, dl, bW int32
	var bX, dm, dn, do, dp, dq, dr, ds, dt, du, dv, K int32
	var bY, bZ, b0, a0, c, a1, b1, ah, L, a2, a3, ai, aj, b2, a4, a5 int64
	var j, a6, b3, ak, N, a7, a8, b4, b5, a9, ba, al, O, bb, bc, am int64
	var an, P, Q, dw, b6, dx, dy int64
	_, _, _, _ = dc, de, dq, ds
	b7 = m.G0
	d = b7 - 16
	m.G0 = d
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b9 == 0 {
		goto g
	}
h:
	be = l0 + 40
	m.StepsLeft = b - 1
	bf = Fn15684(m, l0+72, be)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if bf != 0 {
		K = bf
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	bZ = base.I64_extend_i32_s(bg)
	m.StepsLeft = b - 1
	e = Fn15333(m, bZ)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	b0 = base.I64_rem_s(bY, bZ)
	ap = 0
	f = bg
	i = ce
	a0 = bY - b0
	v = base.I32_wrap_i64(b0)
j:
	bh = 1
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = ch + bh
	c = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(c) <= 127 {
		goto k
	}
	if uint64(c) <= 16383 {
		goto l
	}
	g = d + 6
	if uint64(c) <= 72057594037927935 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(c)
	ax = base.I32_wrap_i64(c)
	k = 128
	ct = int32(uint32(ax)>>8) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(ct)
	cu = int32(uint32(ax)>>15) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(cu)
	cv = int32(uint32(ax)>>22) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(cv)
	cw = base.I32_wrap_i64(int64(uint64(c)>>29)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(cw)
	cx = base.I32_wrap_i64(int64(uint64(c)>>36)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(cx)
	cy = base.I32_wrap_i64(int64(uint64(c)>>43)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cy)
	cz = base.I32_wrap_i64(int64(uint64(c)>>50)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cz)
	cA = base.I32_wrap_i64(int64(uint64(c)>>57)) | k
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cA)
	ay = 9
n:
	if 0 < ay {
		U = ay
		goto c
	}
	V = v
	W = ap
	X = v
	ai = 0
	aj = a0
d:
	bx = *(*int32)(unsafe.Add(a, uint32(be)))
	if bx != 0 {
		goto o
	}
	u = V
	ag = W
	J = X
	P = ai
	Q = aj
p:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bU
	if ag == bU {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = Q + base.I64_extend_i32_s(u)
	dy = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = dy + P
	if e == 0 {
		K = ag
		goto b
	}
	bX = ag
r:
	dm = *(*int32)(unsafe.Add(a, _consts[58]))
	if dm != 0 {
		goto s
	}
t:
	du = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[du].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	K = bX
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return K
g:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	m.StepsLeft = b - 1
	bd = Fn15756(m, cb, l0+120)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if bd != 0 {
		K = bd
		goto b
	}
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	ao = 0
	ap = 7
	f = ao
	i = ao
	a0 = 0
	v = ao
	goto j
c:
	y = v
	z = U
	az = ap
	q = v
	ah = 0
	L = a0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != 0 {
		V = y
		W = az
		X = q
		ai = ah
		aj = L
		goto d
	}
	bt = f - y
	if z < bt {
		goto v
	}
	A = bt
w:
	if A != 0 {
		goto x
	}
y:
	bu = y + A
	if f == bu {
		goto z
	}
	aA = bu
	aB = 0
	aC = q
	a2 = ah
	a3 = L
A:
	bw = z - A
	if 0 < bw {
		y = aA
		z = bw
		az = aB
		q = aC
		ah = a2
		L = a3
		goto u
	}
	V = aA
	W = aB
	X = aC
	ai = a2
	aj = a3
	goto d
k:
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(c)
	U = bh
	goto c
l:
	bi = base.I32_wrap_i64(c)
	ci = bi & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ci)
	cj = int32(uint32(bi)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(cj)
	U = 2
	goto c
m:
	ck = m.G0
	w = ck - 16
	a1 = c
	x = 1
	aq = w + 3
	R = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = base.I32_wrap_i64(a1) | 128
	*(*uint8)(unsafe.Add(a, uint32(R+(w+6)))) = uint8(cl)
	ar = 1
	as = R + ar
	b1 = int64(uint64(a1) >> 7)
	if b1 != 0 {
		a1 = b1
		x = x + ar
		aq = aq + ar
		R = as
		goto B
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	cn = cm & 127
	*(*uint8)(unsafe.Add(a, uint32(w)+6)) = uint8(cn)
	bj = x & 3
	bk = 0
	if 4 <= uint32(x) {
		goto C
	}
	bp = R
	bq = bk
D:
	au = g + bq
	av = w + 6 + bp
	br = bj
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(cs)
	aw = 1
	bs = br - aw
	if bs != 0 {
		au = au + aw
		av = av - aw
		br = bs
		goto E
	}
F:
	ay = as
	goto n
C:
	p = aq
	at = bk
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = g + at
	bl = 3
	co = int32(*(*uint8)(unsafe.Add(a, uint32(p+bl))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(co)
	bm = 1
	bn = 2
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(p+bn))))
	*(*uint8)(unsafe.Add(a, uint32(S+bm))) = uint8(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(p+bm))))
	*(*uint8)(unsafe.Add(a, uint32(S+bn))) = uint8(cq)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(S+bl))) = uint8(cr)
	bo = 4
	T = at + bo
	if x&-4 != T {
		p = p - bo
		at = T
		goto G
	}
	if bj == 0 {
		goto F
	}
	bp = T ^ -1 + as
	bq = T
	goto D
v:
	A = z
	goto w
x:
	base.MemoryCopy(m, y+e, d+6+(U-z), A)
	goto y
z:
	bv = f - q
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32, int64) int32)(m, i, q+e, bv, L+base.I64_extend_i32_s(q))
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aA = 0
	aB = cD
	aC = 0
	a2 = ah + base.I64_extend_i32_s(bv)
	a3 = L + base.I64_extend_i32_s(f)
	goto A
o:
	b2 = base.I64_extend_i32_s(f)
	aD = V
	aE = W
	aF = X
	n = bx
	a4 = ai
	a5 = aj
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(o) <= 127 {
		goto I
	}
	if uint32(o) <= 16383 {
		goto J
	}
	h = d + 6
	j = base.I64_extend_i32_s(o)
	if uint64(j) <= 72057594037927935 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(j)
	aN = base.I32_wrap_i64(j)
	l = 128
	cQ = int32(uint32(aN)>>8) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(cQ)
	cR = int32(uint32(aN)>>15) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(cR)
	cS = int32(uint32(aN)>>22) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(cS)
	cT = base.I32_wrap_i64(int64(uint64(j)>>29)) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(cT)
	cU = base.I32_wrap_i64(int64(uint64(j)>>36)) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(cU)
	cV = base.I32_wrap_i64(int64(uint64(j)>>43)) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(cV)
	cW = base.I32_wrap_i64(int64(uint64(j)>>50)) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(cW)
	cX = base.I32_wrap_i64(int64(uint64(j)>>57)) | l
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cX)
	aO = 9
L:
	if aO <= 0 {
		aT = aD
		aU = aE
		ac = o
		aV = aF
		a9 = a4
		ba = a5
		goto M
	}
	ab = aO
e:
	D = aD
	E = ab
	aP = aE
	s = aF
	ak = a4
	N = a5
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		goto O
	}
	bN = D
	bO = aP
	bP = s
	b4 = ak
	b5 = N
P:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = bN
	aU = bO
	ac = c2
	aV = bP
	a9 = b4
	ba = b5
M:
	if ac <= 0 {
		ad = aT
		ae = aU
		af = aV
		am = a9
		an = ba
		goto f
	}
	G = aT
	H = ac
	aW = aU
	t = aV
	al = a9
	O = ba
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW != 0 {
		ad = G
		ae = aW
		af = t
		am = al
		an = O
		goto f
	}
	bQ = f - G
	if H < bQ {
		goto R
	}
	I = bQ
S:
	if I != 0 {
		goto T
	}
U:
	bR = G + I
	if f == bR {
		goto V
	}
	aX = bR
	aY = 0
	aZ = t
	bb = al
	bc = O
W:
	bT = H - I
	if 0 < bT {
		G = aX
		H = bT
		aW = aY
		t = aZ
		al = bb
		O = bc
		goto Q
	}
	ad = aX
	ae = aY
	af = aZ
	am = bb
	an = bc
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c7 == 0 {
		goto X
	}
Y:
	if by != 0 {
		aD = ad
		aE = ae
		aF = af
		n = by
		a4 = am
		a5 = an
		goto H
	}
	u = ad
	ag = ae
	J = af
	P = am
	Q = an
	goto p
I:
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(o)
	ab = 1
	goto e
J:
	cF = o & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(cF)
	cG = int32(uint32(o)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(cG)
	ab = 2
	goto e
K:
	cH = m.G0
	B = cH - 16
	a6 = j
	C = 1
	aG = B + 3
	Y = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = base.I32_wrap_i64(a6) | 128
	*(*uint8)(unsafe.Add(a, uint32(Y+(B+6)))) = uint8(cI)
	aH = 1
	aI = Y + aH
	b3 = int64(uint64(a6) >> 7)
	if b3 != 0 {
		a6 = b3
		C = C + aH
		aG = aG + aH
		Y = aI
		goto Z
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	cK = cJ & 127
	*(*uint8)(unsafe.Add(a, uint32(B)+6)) = uint8(cK)
	bz = C & 3
	bA = 0
	if 4 <= uint32(C) {
		goto aa
	}
	bF = Y
	bG = bA
ab:
	aK = h + bG
	aL = B + 6 + bF
	bH = bz
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(cP)
	aM = 1
	bI = bH - aM
	if bI != 0 {
		aK = aK + aM
		aL = aL - aM
		bH = bI
		goto ac
	}
ad:
	aO = aI
	goto L
aa:
	r = aG
	aJ = bA
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = h + aJ
	bB = 3
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(r+bB))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cL)
	bC = 1
	bD = 2
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r+bD))))
	*(*uint8)(unsafe.Add(a, uint32(Z+bC))) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(r+bC))))
	*(*uint8)(unsafe.Add(a, uint32(Z+bD))) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(Z+bB))) = uint8(cO)
	bE = 4
	aa = aJ + bE
	if C&-4 != aa {
		r = r - bE
		aJ = aa
		goto ae
	}
	if bz == 0 {
		goto ad
	}
	bF = aa ^ -1 + aI
	bG = aa
	goto ab
O:
	bJ = f - D
	if E < bJ {
		goto af
	}
	F = bJ
ag:
	if F != 0 {
		goto ah
	}
ai:
	bK = D + F
	if f == bK {
		goto aj
	}
	aQ = bK
	aR = 0
	aS = s
	a7 = ak
	a8 = N
ak:
	bM = E - F
	if 0 < bM {
		D = aQ
		E = bM
		aP = aR
		s = aS
		ak = a7
		N = a8
		goto N
	}
	bN = aQ
	bO = aR
	bP = aS
	b4 = a7
	b5 = a8
	goto P
af:
	F = E
	goto ag
ah:
	base.MemoryCopy(m, D+e, d+6+(ab-E), F)
	goto ai
aj:
	bL = f - s
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	m.StepsLeft = b - 1
	c0 = m.T0[cZ].(func(*base.Module, int32, int32, int32, int64) int32)(m, i, s+e, bL, N+base.I64_extend_i32_s(s))
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aQ = 0
	aR = c0
	aS = 0
	a7 = ak + base.I64_extend_i32_s(bL)
	a8 = N + b2
	goto ak
R:
	I = H
	goto S
T:
	base.MemoryCopy(m, G+e, n+8+(ac-H), I)
	goto U
V:
	bS = f - t
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	m.StepsLeft = b - 1
	c5 = m.T0[c4].(func(*base.Module, int32, int32, int32, int64) int32)(m, i, t+e, bS, O+base.I64_extend_i32_s(t))
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aX = 0
	aY = c5
	aZ = 0
	bb = al + base.I64_extend_i32_s(bS)
	bc = O + b2
	goto W
X:
	c8 = *(*int32)(unsafe.Add(a, _consts[58]))
	if c8 != 0 {
		goto al
	}
am:
	dg = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[dg].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto Y
al:
	c9 = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = 13453036
	dd = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = dd - da
	de = 13453072
	df = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = df - 1
	goto am
q:
	if e == 0 {
		goto an
	}
	if J < u {
		goto ao
	}
	bW = 0
	b6 = P
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = Q + base.I64_extend_i32_s(u)
	dx = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = dx + b6
	bX = bW
	goto r
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = Q + base.I64_extend_i32_s(u)
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = dw + P
	K = 0
	goto b
ao:
	bV = u - J
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32, int32, int32, int64) int32)(m, i, J+e, bV, Q+base.I64_extend_i32_s(J))
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bW = dk
	b6 = P + base.I64_extend_i32_u(bV)
	goto ap
s:
	dn = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = 13453036
	dr = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = dr - do
	ds = 13453072
	dt = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = dt - 1
	goto t
}
func Fn16260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Q, aF, R, aG, y, aH, g, aI, aJ, i, q, S, r, z, s, T int64
	var aK, U, aL, t, n, u, V, W, aM, X, aN int64
	var aO, c, Y, aP, aQ, aR, aS, b, Z, A, aT, aU, h, B, aV, aW int32
	var aa, o, aX, aY, aZ, a0, a1, f, j, a2, a3, ab, p, a4, a5, a6 int32
	var a7, a8, d, v, w, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var k, l, an, ao, ap, aq, ar, as, at, au, av, a9, ba, bb, aw, ax int32
	var ay, az, aA int32
	var C, aB, D, E, F, bc, bd, be, bf, bg, G, H, bh, bi, bj, bk float64
	var bl, I, J, bm, bn, bo, bp, bq, K, aC, br, bs, bt, bu, bv, L float64
	var aD, bw, bx, by, bz, bA, N, aE, bB, bC, bD, bE, bF, bG, bH, bI float64
	var bJ, x, O, P, bK, bL, bM, bN, bO float64
	_, _ = a0, a7
	Q = 0
	aO = m.G0
	c = aO - 32
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(Y)+16)))
	if 0 <= aP {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	b = aS
m:
	Z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = int64(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	R = int64(1) << (uint(aF) % 64)
	if base.B2i32(R&1125899907104772 == 0) == Z {
		goto n
	}
	y = R
o:
	if base.B2i32(b == Z)|base.B2i32(y&6148914691236517205 == 0) != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH - 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aU == 0 {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if base.B2i32(y&1347440720 == 0) == 0 {
		goto r
	}
	if j&8 != 0 {
		goto s
	}
	if j&36 != 0 {
		goto t
	}
	if j&18 == 0 {
		x = float64(0)
		goto b
	}
	m.StepsLeft = e - 1
	bJ = Fn15339(m, f)
	a = m.M
	e = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	x = bJ
b:
	O = base.F64_neg(x)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(P, O)
	aw = c + 16
	ax = c + 24
	ay = base.F64_gt(base.F64_abs(P), base.F64_abs(O))
	if ay != 0 {
		goto u
	}
	az = ax
v:
	bK = *(*float64)(unsafe.Add(a, uint32(az)))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ay != 0 {
		goto w
	}
	aA = aw
x:
	bM = *(*float64)(unsafe.Add(a, uint32(aA)))
	bN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bL, base.F64_add(bM, base.F64_sub(bK, bN)))
	bO = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bO
a:
	m.G0 = c + 32
	m.StepsLeft = e
	return
l:
	m.StepsLeft = e - 1
	aQ = Fn15468(m, l0, 40)
	a = m.M
	e = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		b = aQ
		goto m
	}
f:
	m.StepsLeft = e
	return
n:
	m.StepsLeft = e - 1
	Fn15478(m, A, 0)
	a = m.M
	e = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	aG = int64(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	y = int64(1) << (uint(aG) % 64)
	goto o
p:
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if B&36 != 0 {
		goto y
	}
	if B&8 != 0 {
		goto z
	}
	if B&18 == 0 {
		q = Q
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aV == 0 {
		q = Q
		goto c
	}
	aW = m.G0
	aa = 16
	o = aW - aa
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = e - 1
	a0 = Fn15480(m, aX, o+8, aY, aZ)
	a = m.M
	e = m.StepsLeft
	aJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + aa
	i = aJ
g:
	if i != int64(-9223372036854775807-1) {
		goto A
	}
B:
	if !(0 <= g) {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g & 9223372036854775807
		goto a
	}
h:
	a1 = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(a1)
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(s-4503599627370496) <= 18437736874454810624 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(s)
	aB = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aB
	goto q
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g - z
	goto a
i:
	if 0 <= g {
		z = r
		goto d
	}
	if 1-r < -9223372036854775807-g {
		goto h
	}
	z = r
	goto d
c:
	S = 0
	if base.B2i32(g <= S)|base.B2i32(uint64(S-q) <= uint64(g^9223372036854775807)) != 0 {
		z = q
		goto d
	}
	goto h
A:
	if 0 < i {
		r = i
		goto i
	}
	q = i
	goto c
y:
	aI = *(*int64)(unsafe.Add(a, uint32(h)))
	i = aI
	goto g
z:
	C = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(C, float64(-9.223372036854775e+18)) != 0 {
		goto B
	}
	if base.F64_gt(C, float64(9.223372036854775e+18)) != 0 {
		r = 9223372036854775807
		goto i
	}
	i = base.I64_trunc_sat_f64_s(C)
	goto g
C:
	T = base.I64_rem_s(s, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(s - T)
	aB = base.F64_convert_i64_s(T)
	goto D
r:
	if j&36 != 0 {
		goto E
	}
	if j&8 != 0 {
		goto F
	}
	U = 0
	if j&18 == 0 {
		n = U
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a2 == 0 {
		n = U
		goto e
	}
	a3 = m.G0
	ab = 16
	p = a3 - ab
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m.StepsLeft = e - 1
	a7 = Fn15480(m, a4, p+8, a5, a6)
	a = m.M
	e = m.StepsLeft
	aL = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + ab
	t = aL
j:
	if t == int64(-9223372036854775807-1) {
		goto k
	}
	n = t
e:
	u = 0 - n
	a8 = m.G0
	d = a8 - 32
	if uint64(u-4503599627370496) <= 18437736874454810624 {
		goto G
	}
	I = base.F64_convert_i64_s(u)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = I
	J = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = J
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(J, I)
	ai = d + 16
	aj = d + 24
	ak = base.F64_gt(base.F64_abs(J), base.F64_abs(I))
	if ak != 0 {
		goto H
	}
	al = aj
I:
	bm = *(*float64)(unsafe.Add(a, uint32(al)))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ak != 0 {
		goto J
	}
	am = ai
K:
	bo = *(*float64)(unsafe.Add(a, uint32(am)))
	bp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bn, base.F64_add(bo, base.F64_sub(bm, bp)))
	bq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bq
L:
	W = n
M:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if a9 == 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	X = aM - W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	bG = *(*float64)(unsafe.Add(a, uint32(b)))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_lt(base.F64_abs(base.F64_mul(base.F64_sub(base.F64_add(bG, bH), base.F64_convert_i64_s(X)), float64(5.421010862427522e-20))), float64(0.5)) == 0 {
		goto a
	}
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ba)
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4890909195324358640
	K = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = K
	aC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(K, aC)
	k = c + 16
	l = c + 24
	an = base.F64_gt(base.F64_abs(K), base.F64_abs(aC))
	if an != 0 {
		goto N
	}
	ao = l
O:
	br = *(*float64)(unsafe.Add(a, uint32(ao)))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if an != 0 {
		goto P
	}
	ap = k
Q:
	bt = *(*float64)(unsafe.Add(a, uint32(ap)))
	bu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bs, base.F64_add(bt, base.F64_sub(br, bu)))
	bv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4670232263827390464
	L = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = L
	aD = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(L, aD)
	aq = base.F64_gt(base.F64_abs(L), base.F64_abs(aD))
	if aq != 0 {
		goto R
	}
	ar = l
S:
	bw = *(*float64)(unsafe.Add(a, uint32(ar)))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aq != 0 {
		goto T
	}
	as = k
U:
	by = *(*float64)(unsafe.Add(a, uint32(as)))
	bz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bx, base.F64_add(by, base.F64_sub(bw, bz)))
	bA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = N
	aE = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(N, aE)
	at = base.F64_gt(base.F64_abs(N), base.F64_abs(aE))
	if at != 0 {
		goto V
	}
	au = l
W:
	bB = *(*float64)(unsafe.Add(a, uint32(au)))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if at != 0 {
		goto X
	}
	av = k
Y:
	bD = *(*float64)(unsafe.Add(a, uint32(av)))
	bE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bC, base.F64_add(bD, base.F64_sub(bB, bE)))
	bF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bF
	W = int64(-9223372036854775807 - 1)
	goto M
E:
	aK = *(*int64)(unsafe.Add(a, uint32(f)))
	t = aK
	goto j
F:
	D = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(D, float64(-9.223372036854775e+18)) != 0 {
		goto k
	}
	if base.F64_gt(D, float64(9.223372036854775e+18)) != 0 {
		n = 9223372036854775807
		goto e
	}
	t = base.I64_trunc_sat_f64_s(D)
	goto j
G:
	V = base.I64_rem_s(u, int64(16384))
	E = base.F64_convert_i64_s(u - V)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = E
	F = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = F
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(F, E)
	v = d + 16
	w = d + 24
	ac = base.F64_gt(base.F64_abs(F), base.F64_abs(E))
	if ac != 0 {
		goto Z
	}
	ad = w
aa:
	bc = *(*float64)(unsafe.Add(a, uint32(ad)))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ac != 0 {
		goto ab
	}
	ae = v
ac:
	be = *(*float64)(unsafe.Add(a, uint32(ae)))
	bf = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bd, base.F64_add(be, base.F64_sub(bc, bf)))
	bg = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bg
	G = base.F64_convert_i64_s(V)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = G
	H = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(H, G)
	af = base.F64_gt(base.F64_abs(H), base.F64_abs(G))
	if af != 0 {
		goto ad
	}
	ag = w
ae:
	bh = *(*float64)(unsafe.Add(a, uint32(ag)))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if af != 0 {
		goto af
	}
	ah = v
ag:
	bj = *(*float64)(unsafe.Add(a, uint32(ah)))
	bk = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bi, base.F64_add(bj, base.F64_sub(bh, bk)))
	bl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bl
	goto L
Z:
	ad = v
	goto aa
ab:
	ae = w
	goto ac
ad:
	ag = v
	goto ae
af:
	ah = w
	goto ag
H:
	al = ai
	goto I
J:
	am = aj
	goto K
N:
	ao = k
	goto O
P:
	ap = l
	goto Q
R:
	ar = k
	goto S
T:
	as = l
	goto U
V:
	au = k
	goto W
X:
	av = l
	goto Y
s:
	bI = *(*float64)(unsafe.Add(a, uint32(f)))
	x = bI
	goto b
t:
	aN = *(*int64)(unsafe.Add(a, uint32(f)))
	x = base.F64_convert_i64_s(aN)
	goto b
u:
	az = aw
	goto v
w:
	aA = ax
	goto x
}
func Fn16266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aj, F, ak, al, am, an, c, G, ao, ap, aq, H, ar, I, J int32
	var K, x, as, at, L, d, N, O, au, av, aw, ax, ay, h, n, r int32
	var az, aA, P, aB, aC, aD, e, y, Q, R, aE, aF, aG, s, z, aH int32
	var t, aI, aJ, aK, aL, k, aM, A, S, T, U, f, B, V, i, W int32
	var C, X, D, Y, Z, u, aN, aO, aa, aP, aQ, aR, o, ab, aS, aT int32
	var aU, aV, ac, aW, aX, aY, aZ, p, v, ad, a0, l, ae, af, a1, a2 int32
	var a3, a4, a5, j, q, w, a6, a7, ag, a8, a9, ba, g, ah, ai, bb int32
	var bc, bd int32
	var be, bf, bg int64
	E = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	be = int64(*(*uint16)(unsafe.Add(a, uint32(aj)+16)))
	if int64(1)<<(uint(be)%64)&-6148914691236517206 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(F)+16)))
	if 0 <= ak {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = an
t:
	if c == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	if l1 == 1 {
		goto u
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if G != 0 {
		goto v
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if u&2 == 0 {
		goto i
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if aN != 1 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = aO
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0 + 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	af = 514
	if ae&af != af {
		goto j
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	if a1 != 1 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	j = l
	q = a2
k:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if w&2 == 0 {
		goto l
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	if a6 != 1 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	g = a7
e:
	if q == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = ah + g
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bb) <= uint32(ai) {
		goto w
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	if g == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, bd+ah, q, g)
c:
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	al = Fn15468(m, l0, 36)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		c = al
		goto t
	}
a:
	m.StepsLeft = b
	return
u:
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
		goto b
	}
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	if uint64(bf) <= uint64(bg+1) {
		goto x
	}
	I = 1
y:
	J = I + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K + x
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = 44
	*(*uint8)(unsafe.Add(a, uint32(K+as))) = uint8(at)
	L = J - x
	if uint32(x) < uint32(L) {
		J = L
		goto z
	}
	goto b
x:
	m.StepsLeft = b - 1
	H = Fn15341(m, c, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if H <= 0 {
		goto b
	}
	I = H
	goto y
f:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 0 < ad {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	goto b
g:
	aX = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15343(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
m:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, _consts[65]))
	if aT == 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	ac = Fn15335(m, z, base.I64_extend_i32_u(aS<<2))
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ac != 0 {
		p = ac
		v = ab
		goto f
	}
	goto g
v:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	O = 514
	if N&O != O {
		goto n
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if au != 1 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = d
	n = av
o:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if r&2 == 0 {
		goto p
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if az != 1 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = aA
h:
	y = 0
	if n == y {
		s = y
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q + e
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aE) <= uint32(R) {
		goto E
	}
	if e == 0 {
		s = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	if e == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, aG+Q, n, e)
r:
	s = e
q:
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aH == s {
		goto F
	}
	t = c + 32
	if z != 0 {
		ab = t
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, _consts[65]))
	if aJ == 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	k = Fn15333(m, base.I64_extend_i32_u(aI<<2+4))
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A < 2 {
		p = k
		v = t
		goto f
	}
	S = A - 1
	T = 7
	U = S & T
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(T) <= uint32(A-2) {
		goto I
	}
	X = E
J:
	D = k + X<<2
	Y = U
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	Z = Y - 1
	if Z != 0 {
		D = D + 4
		Y = Z
		goto K
	}
	p = k
	v = t
	goto f
n:
	if N&1 != 0 {
		h = d
		n = 0
		goto o
	}
	m.StepsLeft = b - 1
	aw = Fn15340(m, d, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = ay
	n = aw
	goto o
p:
	if r&16 != 0 {
		goto L
	}
	if r&1 != 0 {
		e = 0
		goto h
	}
	m.StepsLeft = b - 1
	aC = Fn15446(m, h, 1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
	goto h
L:
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if r&1024 == 0 {
		e = P
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	e = aB + P
	goto h
E:
	m.StepsLeft = b - 1
	Fn15337(m, c, n, e)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto r
F:
	if z == 0 {
		goto b
	}
	ab = c + 32
	goto m
G:
	m.StepsLeft = b - 1
	aK = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto g
	}
	goto H
I:
	B = 0
	V = E
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = k + B
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i+28))) = f
	*(*int32)(unsafe.Add(a, uint32(i+24))) = f
	*(*int32)(unsafe.Add(a, uint32(i+20))) = f
	*(*int32)(unsafe.Add(a, uint32(i+16))) = f
	*(*int32)(unsafe.Add(a, uint32(i+12))) = f
	W = 8
	*(*int32)(unsafe.Add(a, uint32(i+W))) = f
	*(*int32)(unsafe.Add(a, uint32(i+4))) = f
	C = V + W
	if S&-8 != C {
		B = B + 32
		V = C
		goto M
	}
	if U == 0 {
		p = k
		v = t
		goto f
	}
	X = C
	goto J
i:
	if u&16 != 0 {
		goto N
	}
	if u&1 != 0 {
		o = 0
		goto d
	}
	m.StepsLeft = b - 1
	aQ = Fn15446(m, d, 1)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	o = aQ
	goto d
N:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u&1024 == 0 {
		o = aa
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	o = aP + aa
	goto d
C:
	m.StepsLeft = b - 1
	aU = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto g
	}
	goto D
A:
	*(*int32)(unsafe.Add(a, uint32(p+ad<<2-4))) = s
	goto B
j:
	if ae&1 != 0 {
		j = l
		q = 0
		goto k
	}
	m.StepsLeft = b - 1
	a3 = Fn15340(m, l, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = a5
	q = a3
	goto k
l:
	if w&16 != 0 {
		goto O
	}
	if w&1 != 0 {
		g = 0
		goto e
	}
	m.StepsLeft = b - 1
	a9 = Fn15446(m, j, 1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	g = a9
	goto e
O:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if w&1024 == 0 {
		g = ag
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	g = a8 + ag
	goto e
w:
	m.StepsLeft = b - 1
	Fn15337(m, c, q, g)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn16384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, al, am, e, an int64
	var c, r, v, ao, ap, w, aq, ar, as, at, au, D, E, f, F, av int32
	var G, H, aw, d, x, ax, ay, I, l, az, aA, aB, aC, J, K, L int32
	var aD, aE, aF, N, aG, O, aH, aI, aJ, aK, n, aL, o, aM, P, aN int32
	var Q, g, R, aO, S, T, aP, k, y, aQ, U, V, W, aR, aS, aT int32
	var X, h, Y, aU, aV, aW, Z, aa, aX, ab, aY, aZ, ac, ad, ae, a0 int32
	var a1, a2, af, z, a3, i, a4, p, a5, ag, a6, a7, a8, a9, s, ba int32
	var ah, bb, A, bc, bd, be, bf, j, bg, q, bh, ai, bi, bj, bk, bl int32
	var t, bm, aj, ak int32
	var B, bn, bo, u float64
	_ = aC
	C = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != 0 {
		goto n
	}
	ak = 0
o:
	m.StepsLeft = b
	return ak
n:
	v = 0
	if r == v {
		w = v
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+120))
	if ao == 0 {
		w = v
		goto e
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(r)+144)))
	w = ap
e:
	if w <= l1 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	at = Fn15473(m, as, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	switch at - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 3:
		goto s
	case 4:
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	A = Fn15394(m, bb, l1)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if A == 0 {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	j = Fn15472(m, bf, l1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if 2 <= uint32(j) {
		goto v
	}
	if j == 0 {
		goto w
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bl = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[0])))
	t = bl
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	bm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bm&64 != 0 {
		goto x
	}
	aj = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aj
c:
	ak = 1
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn16391(m, aq, l0, 8761555, 301)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
s:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	aV = Fn15443(m, 12120032)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = aV
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	i = Fn15472(m, a3, l1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 2 <= uint32(i) {
		goto B
	}
	if i == 0 {
		goto C
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[0])))
	s = a9
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	ba = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ba&64 != 0 {
		goto D
	}
	ah = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ah
	goto c
r:
	Q = 12120032
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		k = Q
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+120))
	if R == 0 {
		goto i
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+144)))
	if uint32(aO) <= uint32(l1) {
		goto i
	}
	k = R + l1*40
h:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if y&8 != 0 {
		goto F
	}
	if y&36 != 0 {
		goto G
	}
	if y&18 == 0 {
		u = float64(0)
		goto d
	}
	m.StepsLeft = b - 1
	bo = Fn15339(m, k)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	u = bo
d:
	if g != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l2))) = u
	goto c
q:
	E = 12120032
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		d = E
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if F == 0 {
		goto k
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	if uint32(av) <= uint32(l1) {
		goto k
	}
	d = F + l1*40
j:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if x&36 != 0 {
		goto J
	}
	if x&8 != 0 {
		goto K
	}
	if x&18 == 0 {
		e = C
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax == 0 {
		e = C
		goto b
	}
	ay = m.G0
	I = 16
	l = ay - I
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	m.StepsLeft = b - 1
	aC = Fn15480(m, az, l+8, aA, aB)
	a = m.M
	b = m.StepsLeft
	am = *(*int64)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + I
	e = am
b:
	if f != 0 {
		goto L
	}
M:
	if uint64(e-2147483648) <= 18446744069414584319 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(e)
	goto c
t:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = D
	m.StepsLeft = b
	return D
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = 25
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = H
	m.StepsLeft = b - 1
	Fn15392(m, G, H)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = E
	goto j
J:
	al = *(*int64)(unsafe.Add(a, uint32(d)))
	e = al
	goto b
K:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(B, float64(-9.223372036854775e+18)) != 0 {
		goto O
	}
	if base.F64_gt(B, float64(9.223372036854775e+18)) != 0 {
		goto P
	}
	e = base.I64_trunc_sat_f64_s(B)
	goto b
O:
	e = int64(-9223372036854775807 - 1)
	goto b
P:
	e = 9223372036854775807
	goto b
L:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if K == 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	aE = Fn15383(m, J, K)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = aE
S:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = N
	goto M
Q:
	L = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+83)))
	if aD == L {
		N = L
		goto S
	}
	goto R
N:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	O = Fn15394(m, aG, l1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if O == 0 {
		goto T
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	n = Fn15472(m, aK, l1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn4984(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	P = o + 16
	if n != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(n+P))) = uint8(aN)
	goto c
T:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn16391(m, aI, l0, 8761555, 315)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
U:
	base.MemoryCopy(m, P, O, n)
	goto V
i:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = 25
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = T
	m.StepsLeft = b - 1
	Fn15392(m, S, T)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	k = Q
	goto h
F:
	bn = *(*float64)(unsafe.Add(a, uint32(k)))
	u = bn
	goto d
G:
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	u = base.F64_convert_i64_s(an)
	goto d
H:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if V == 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	aS = Fn15383(m, U, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	X = aS
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = X
	goto I
W:
	W = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(U)+83)))
	if aR == W {
		X = W
		goto Y
	}
	goto X
l:
	m.StepsLeft = b - 1
	aY = Fn15443(m, ab)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if ad == 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	a1 = Fn15383(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	af = a1
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = af
	z = aY
	goto A
m:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = 25
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = aa
	m.StepsLeft = b - 1
	Fn15392(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = 12120032
	goto l
z:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if Y == 0 {
		goto m
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(h)+144)))
	if uint32(aU) <= uint32(l1) {
		goto m
	}
	ab = Y + l1*40
	goto l
Z:
	ae = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+83)))
	if a0 == ae {
		af = ae
		goto ab
	}
	goto aa
B:
	m.StepsLeft = b - 1
	p = Fn4987(m, i, 1, 24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	ag = p + 16
	if i != 0 {
		goto ac
	}
ad:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ag))) = uint8(a6)
	s = p
	goto g
ac:
	base.MemoryCopy(m, ag, z, i)
	goto ad
C:
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	s = a7
	goto g
D:
	ah = 6
	goto E
u:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn16391(m, bd, l0, 8761555, 340)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	q = Fn4987(m, j, 1, 24)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	ai = q + 16
	if j != 0 {
		goto ae
	}
af:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ai))) = uint8(bi)
	t = q
	goto f
ae:
	base.MemoryCopy(m, ai, A, j)
	goto af
w:
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	t = bj
	goto f
x:
	aj = 6
	goto y
}
func Fn16463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bc, c, bd, be, at, au, bf, X, K, w, bg, j, Y, L, av int32
	var x, Z, aw, ax, ay, y, bh, az, bi, z, N, p, bj, k, aa, aA int32
	var aB, bk, ab, O, aC, A, ac, aD, aE, f, bl, bm, ad, ae, bn, af int32
	var bo, bp, bq, br, ag, g, bs, bt, bu, bv, bw, h, bx, by, bz, aF int32
	var bA, bB, aG, bC, l, bD, bE, bF, aH, aI, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, aJ, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var B, q, b1, aK, b2, b3, b4, P, Q, r, b5, n, ah, aL, aM, b6 int32
	var ai, R, aN, C, aj, aO, aP, s, b7, D, ak, S, aQ, aR, aS, aT int32
	var aU, aV, aW, E, T, U, b8, b9, ca, cb, cc, o, cd, ce, cf, al int32
	var F, i, cg, t, am, aX, ch, an, aY, aZ, G, ci, ao, H, cj, a0 int32
	var ap, e, d, I, a1, a2, aq, ck, a3, V, a4, cl, cm, a5, a6, a7 int32
	var a8, a9, cn, co, cp, cq, W, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, u, cJ, cK, v, J, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, ba int32
	var ar, bb, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	_, _, _, _, _, _, _, _, _, _ = bd, bq, bt, bA, bN, bV, ci, cl, co, cR
	as = 0
	bc = m.G0
	c = bc - 1376
	m.G0 = c
	m.StepsLeft = b - 1
	bd = Fn3144(m, l1, as, as)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	at = l0 + 200
	au = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if au != 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	switch X - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
	if uint32(X-16) < 3 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 3
m:
	z = c + 80
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(z))) = -4942790177982912921
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = c + 352
	m.StepsLeft = b - 1
	p = Fn3131(m, l1, N, 1024)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if p != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn17801(m, c+288, c+80, 32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(bm)
	cU = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cX
	v = f
	J = 32
c:
	m.StepsLeft = b - 1
	cL = Fn16462(m, v+16, J, at)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = cL
	ba = v
r:
	m.G0 = c + 1376
	m.StepsLeft = b
	return ba
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4936(m, au)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	goto j
b:
	ba = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn8196(m, g)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8400(m, h)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4936(m, l)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cQ + 16
	m.StepsLeft = b - 1
	cR = Fn4450(m, l2, 0, 8927722, c+32)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
k:
	al = c + 80
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = c + 352
	m.StepsLeft = b - 1
	i = Fn3131(m, l1, F, 1024)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if i != 0 {
		goto u
	}
	e = c + 288
	d = c + 80
	I = c + 104
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = 63
	aq = a1 & a2
	ck = 128
	*(*uint8)(unsafe.Add(a, uint32(I+aq))) = uint8(ck)
	a3 = aq + 1
	V = aq ^ a2
	if 7 < uint32(V) {
		goto v
	}
	if V != 0 {
		goto w
	}
x:
	a4 = 64
	m.StepsLeft = b - 1
	cl = Fn3180(m, d, I, a4)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = 0
	a6 = a4
	a7 = cm
y:
	a8 = a6 - 8
	if a8 != 0 {
		goto z
	}
A:
	a9 = a7 << 3
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a9
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cn
	m.StepsLeft = b - 1
	co = Fn3180(m, d, I, 64)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = 8
	cr = int32(uint32(cq) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cr)
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cs)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = int32(uint32(cv) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(cw)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cB = int32(uint32(cA) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(cB)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cG = int32(uint32(cF) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(cG)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cI)
	m.StepsLeft = b - 1
	Fn17655(m, d, 152)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+32)) = uint8(cK)
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = c1
	v = u
	J = 16
	goto c
l:
	P = c + 80
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(P))) = -1167088121787636991
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = c + 352
	m.StepsLeft = b - 1
	r = Fn3131(m, l1, Q, 1024)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if r != 0 {
		goto C
	}
	s = c + 80
	b7 = m.G0
	D = b7 - 16
	m.G0 = D
	ak = *(*int32)(unsafe.Add(a, uint32(s)+20))
	S = 16711935
	aQ = 8
	aR = 24
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = base.I32_rotr(ak&S, aQ) | base.I32_rotr(ak, aR)&S
	aS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = base.I32_rotr(aS&S, aQ) | base.I32_rotr(aS, aR)&S
	aT = 56
	aU = int32(uint32(ak)>>3) & 63
	if uint32(aU) < uint32(aT) {
		goto D
	}
	aV = 120
E:
	m.StepsLeft = b - 1
	Fn1533(m, s, 9609488, aV-aU)
	a = m.M
	b = m.StepsLeft
	aW = 8
	m.StepsLeft = b - 1
	Fn1533(m, s, D+aW, aW)
	a = m.M
	b = m.StepsLeft
	E = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 20 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn17655(m, s, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + 16
	m.StepsLeft = b - 1
	o = Fn4961(m)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(ce)
	cY = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cZ
	cf = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cf
	v = o
	J = 20
	goto c
o:
	switch X - 17 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	ad = 13007652
e:
	ae = *(*int32)(unsafe.Add(a, _consts[66]))
	if ae != 0 {
		goto J
	}
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 16
	m.StepsLeft = b - 1
	bq = Fn4450(m, l2, 0, 8653686, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn17802(m, c+80, 7640891576956012808, -4942790177534073029, 4354685564936845355, -6534734903238641935, 5840696475078001361, -7276294671716946913, 2270897969802886507, 6620516959819538809)
	a = m.M
	b = m.StepsLeft
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = c + 352
	m.StepsLeft = b - 1
	w = Fn3131(m, l1, K, 1024)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if w != 0 {
		goto M
	}
	ay = c + 288
	m.StepsLeft = b - 1
	Fn17803(m, ay, c+80, 64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn4966(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	az = 64
	base.MemoryCopy(m, y+16, ay, az)
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+80)) = uint8(bi)
	v = y
	J = az
	goto c
M:
	j = c + 80
	ar = *(*int64)(unsafe.Add(a, uint32(j)+64))
	bb = ar + base.I64_extend_i32_u(w)<<3
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = bb
	Y = int32(uint32(base.I32_wrap_i64(ar))>>3) & 127
	if uint64(bb) < uint64(ar) {
		goto N
	}
O:
	L = 128 - Y
	if uint32(w) < uint32(L) {
		goto P
	}
	av = c + 160
	if L != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn14051(m, j, av)
	a = m.M
	b = m.StepsLeft
	x = L
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(x+127) {
		goto T
	}
	m.StepsLeft = b - 1
	Fn14051(m, j, K+x)
	a = m.M
	b = m.StepsLeft
	x = x + 128
	goto S
N:
	cT = *(*int64)(unsafe.Add(a, uint32(j)+72))
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = cT + 1
	goto O
f:
	ax = w - Z
	if ax != 0 {
		goto U
	}
V:
	goto L
P:
	Z = 0
	aw = Y
	goto f
Q:
	base.MemoryCopy(m, Y+av, K, L)
	goto R
T:
	Z = x
	aw = 0
	goto f
U:
	base.MemoryCopy(m, j+aw+80, K+Z, ax)
	goto V
q:
	k = c + 80
	aa = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aA = 3
	aB = aa + p<<(uint(aA)%32)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aB
	bk = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bk + base.B2i32(uint32(aB) < uint32(aa)) + int32(uint32(p)>>29)
	ab = int32(uint32(aa)>>(uint(aA)%32)) & 63
	O = 64 - ab
	if uint32(p) < uint32(O) {
		goto W
	}
	aC = c + 120
	if O != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn14045(m, k, aC)
	a = m.M
	b = m.StepsLeft
	A = O
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(A+63) {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn14045(m, k, N+A)
	a = m.M
	b = m.StepsLeft
	A = A - -64
	goto Z
g:
	aE = p - ac
	if aE != 0 {
		goto ab
	}
ac:
	goto p
W:
	ac = 0
	aD = ab
	goto g
X:
	base.MemoryCopy(m, ab+aC, N, O)
	goto Y
aa:
	ac = A
	aD = 0
	goto g
ab:
	base.MemoryCopy(m, k+aD+40, N+ac, aE)
	goto ac
H:
	ad = 13007916
	goto e
I:
	ad = 13008444
	goto e
ad:
	ag = 0
	m.StepsLeft = b - 1
	g = Fn10770(m, af, ag, 8986334, ag, ag, 135)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn6285(m, af)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if g == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	h = Fn8399(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if h == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	aG = Fn8218(m, g)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aG
	m.StepsLeft = b - 1
	l = Fn4984(m, aG+1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bE = Fn8405(m, h, ad)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto s
	}
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = c + 352
	m.StepsLeft = b - 1
	aI = Fn3131(m, l1, aH, 1024)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aI == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	bH = Fn8407(m, h, aH, aI)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn8196(m, g)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8400(m, h)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4936(m, l)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bM + 16
	m.StepsLeft = b - 1
	bN = Fn4450(m, l2, 0, 8927775, c - -64)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
J:
	bn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	af = Fn7071(m, ae+16, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if af != 0 {
		goto ad
	}
	goto K
ae:
	m.StepsLeft = b - 1
	bv = Fn4993(m, 8402679)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bv
	goto b
af:
	m.StepsLeft = b - 1
	Fn8196(m, g)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz + aF
	m.StepsLeft = b - 1
	bA = Fn4450(m, l2, 0, 8927722, c+aF)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
ah:
	aJ = 0
	m.StepsLeft = b - 1
	bP = Fn7782(m, h, l, c+80, g, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l+bX))) = uint8(bY)
	m.StepsLeft = b - 1
	Fn8196(m, g)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8400(m, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	q = Fn4984(m, B&-8+24)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aK = q + 16
	if B != 0 {
		goto aj
	}
ak:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aK))) = uint8(b2)
	m.StepsLeft = b - 1
	Fn4936(m, l)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	v = q
	J = b4
	goto c
ai:
	m.StepsLeft = b - 1
	Fn8196(m, g)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8400(m, h)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4936(m, l)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bU + 16
	m.StepsLeft = b - 1
	bV = Fn4450(m, l2, 0, 8653748, c+48)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
aj:
	base.MemoryCopy(m, aK, l, B)
	goto ak
C:
	n = c + 80
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aL = 3
	aM = ah + r<<(uint(aL)%32)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aM
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = b6 + base.B2i32(uint32(aM) < uint32(ah)) + int32(uint32(r)>>29)
	ai = int32(uint32(ah)>>(uint(aL)%32)) & 63
	R = 64 - ai
	if uint32(r) < uint32(R) {
		goto al
	}
	aN = c + 108
	if R != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn1536(m, n, aN)
	a = m.M
	b = m.StepsLeft
	C = R
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(C+63) {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1536(m, n, Q+C)
	a = m.M
	b = m.StepsLeft
	C = C - -64
	goto ao
h:
	aP = r - aj
	if aP != 0 {
		goto aq
	}
ar:
	goto B
al:
	aj = 0
	aO = ai
	goto h
am:
	base.MemoryCopy(m, ai+aN, Q, R)
	goto an
ap:
	aj = C
	aO = 0
	goto h
aq:
	base.MemoryCopy(m, n+aO+28, Q+aj, aP)
	goto ar
D:
	aV = aT
	goto E
G:
	T = c + 288 + E
	U = s + E
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(b8)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	cb = int32(uint32(ca) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*uint8)(unsafe.Add(a, uint32(T+3))) = uint8(cc)
	E = E + 4
	goto F
u:
	t = c + 80
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	aX = (am + i) & 536870911
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	ch = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ch + base.B2i32(uint32(aX) < uint32(am)) + int32(uint32(i)>>29)
	an = am & 63
	if an != 0 {
		goto as
	}
	ao = F
	H = i
at:
	if uint32(H) < 64 {
		goto au
	}
	m.StepsLeft = b - 1
	cj = Fn3180(m, t, ao, H&-64)
	a = m.M
	b = m.StepsLeft
	a0 = cj
	ap = H & 63
av:
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, c+104, a0, ap)
d:
	goto t
as:
	aY = c + 104
	aZ = aY + an
	G = 64 - an
	if uint32(i) < uint32(G) {
		goto aw
	}
	if G != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	ci = Fn3180(m, t, aY, 64)
	a = m.M
	b = m.StepsLeft
	ao = F + G
	H = i - G
	goto at
aw:
	if i == 0 {
		goto d
	}
	base.MemoryCopy(m, aZ, F, i)
	goto d
ax:
	base.MemoryCopy(m, aZ, F, G)
	goto ay
au:
	a0 = ao
	ap = H
	goto av
v:
	a5 = a3
	a6 = V
	a7 = a1
	goto y
w:
	base.MemoryFill(m, a3+I, int32(0), V)
	goto x
z:
	base.MemoryFill(m, a5+I, int32(0), a8)
	goto A
}
func Fn16898(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bc, h, ab, ac, bd, A, ad, ae, af, be, bf, B, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, bg, bh, d, C, f, aq, bi, bj, ar int32
	var bk, k, D, bl, bm, bn, bo, s, l, bp, as, at, E, F, au, av int32
	var bq, br, aw, t, ax, u, ay, bs, n, bt, bu, az, bv, aA, bw, G int32
	var aB, e, aC, g, H, i, aD, bx, by, I, J, bz, aE, K, aF, v int32
	var w, bA, aG, bB, bC, aH, L, aI, N, aJ, bD, bE, bF, bG, aK, O int32
	var x, aL, bH, bI, P, Q, aM, bJ, aN, bK, o, bL, aO, bM, aP, aQ int32
	var bN, aR, bO, bP, R, bQ, bR, aS, bS, S, bT, bU, aT, bV, aU, aV int32
	var bW, bX, aW, aX, bY, bZ, b0, c, b1, b2, b3, p, b4, b5, b6, b7 int32
	var aY, b8, aZ, b9, ca, a0, cb, cc, q, a1, cd, ce, T, U, cf, a2 int32
	var cg, ch, ci, a3, cj, ck, cl, cm, a4, cn, V, j, a5, co, cp, W int32
	var X, cq, a6, Y, a7, y, z, cr, a8, cs, ct, a9, Z, ba, aa, bb int32
	var cu int64
	_, _, _, _ = bn, bx, bZ, co
	r = 0
	bc = m.G0
	h = bc - 32
	m.G0 = h
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ab-3) <= 4294967293 {
		goto v
	}
	A = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad != 6 {
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	B = bf
j:
	ag = 0
	if ab == 1 {
		d = ag
		goto g
	}
	ah = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai == 8 {
		goto x
	}
	if ai == 1 {
		d = ag
		goto g
	}
	aj = ah
	ak = 2
	al = 19
y:
	am = 9
	an = al
	ao = aj
	ap = ak
z:
	m.StepsLeft = b - 1
	Fn673(m, am, ap, 0, an, ao)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
a:
	m.G0 = h + 32
	m.StepsLeft = b
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if f == 0 {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	D = 0
	if base.B2i32(k == D)|base.B2i32(d == D) == D {
		goto B
	}
	e = k
C:
	if d != 0 {
		goto D
	}
	aC = C - 12
E:
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	if e == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	bE = Fn16899(m, h+12, B)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE == -1 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = bG & 7
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = 0
	if aK&1|base.B2i32(O == x) != 0 {
		goto k
	}
	if base.B2i32(x == 0)|base.B2i32(3 < uint32(aK)) != 0 {
		P = aL
		goto l
	}
	m.StepsLeft = b - 1
	bH = Fn4723(m, x, O)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bI = Fn4723(m, O, x)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		P = aL
		goto l
	}
k:
	P = 1
l:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P == 0 {
		goto G
	}
	if Q&512 != 0 {
		goto H
	}
	if d == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aN != 0 {
		goto I
	}
J:
	o = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = o + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if bM != 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aQ = 0
	bN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if base.B2i32(aP&4 == aQ)|base.B2i32(uint32(bN) < 1073741824) == aQ {
		goto L
	}
	if aP&1 == 0 {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
x:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	d = bh
	goto g
v:
	ac = 1
	m.StepsLeft = b - 1
	Fn672(m, ac, 2)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd == 0 {
		am = ac
		an = r
		ao = r
		ap = r
		goto z
	}
b:
	m.StepsLeft = b
	return
w:
	ae = 1
	if ad == ae {
		B = r
		goto j
	}
	m.StepsLeft = b - 1
	af = Fn690(m, A, 1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if af != 0 {
		B = af
		goto j
	}
	aj = A
	ak = ae
	al = 5
	goto y
A:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	if aq != 0 {
		goto M
	}
N:
	ar = 0
	m.StepsLeft = b - 1
	Fn4475(m, ar, 8454132, ar)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto a
M:
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bj = *(*int32)(unsafe.Add(a, _consts[67]))
	if bi == bj {
		goto a
	}
	goto N
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
O:
	if c == 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cm) < 1073741824 {
		goto c
	}
	m.StepsLeft = b - 1
	a4 = Fn4383(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	if a4 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if V == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a5 == 0 {
		goto P
	}
	W = a5
Q:
	X = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(V)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(X+(cq|W)<<2)))
	if a6 == -1 {
		goto n
	}
	Y = a6 + X
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if a7 == j {
		aa = Y
		goto o
	}
	y = Y
	z = a7
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if base.B2i32(z == 0)|base.B2i32(cr != W) != 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a8 != cs {
		goto p
	}
	m.StepsLeft = b - 1
	ct = Fn17657(m, z+16, j+16, a8)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		aa = y
		goto o
	}
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if a9 == -1 {
		goto n
	}
	Z = a9 + X
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if ba != j {
		y = Z
		z = ba
		goto R
	}
	aa = Z
o:
	bb = aa
S:
	if bb == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if b1 == 0 {
		goto O
	}
	if c == 0 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+212))
	if b2 == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	p = Fn4401(m, c, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if b5&8 != 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b7 | 8
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aY
	b8 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if b8&64 != 0 {
		goto T
	}
	aZ = 262
U:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aZ
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+212))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = 0
	m.StepsLeft = b - 1
	Fn3210(m, b9, c, ca, l1, 1, h+16, a0, a0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cc != 10 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a1 == 1 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 - 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(T)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	if a2&65280 == 0 {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cg + 1
h:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ch & -9
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = ci - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 == 0 {
		goto W
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ck&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4635(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto a
X:
	bY = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	bZ = Fn507(m, bY, 8576471, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	goto a
B:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bl&16 != 0 {
		goto Y
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if s != l {
		goto Z
	}
	n = k
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(C-12)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bu == az {
		G = n
		goto q
	}
	if n != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	aA = Fn4508(m, az+88, bt)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto ad
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	G = bw
q:
	aB = G
ae:
	e = aB
	goto C
Y:
	bm = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	bn = Fn507(m, bm, 8496160, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto a
Z:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bp&1 != 0 {
		goto af
	}
	aw = s
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ax = base.B2i32(t == l)
	if t == l {
		u = ax
		goto i
	}
	if t != 0 {
		aw = t
		goto ag
	}
	u = ax
i:
	ay = u
ah:
	if ay == 0 {
		goto X
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	n = bs
	goto aa
af:
	as = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if as == 0 {
		goto ai
	}
	at = as + 1
	E = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = at - 1
	au = 0
	av = base.B2i32(F != au)
	if F == au {
		u = av
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)+288))
	br = *(*int32)(unsafe.Add(a, uint32(bq+E)))
	if br != l {
		at = F
		E = E + 4
		goto aj
	}
	u = av
	goto i
ai:
	ay = 0
	goto ah
ab:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bv&4 != 0 {
		G = n
		goto q
	}
	goto ac
ad:
	aB = 0
	goto ae
D:
	aC = d + 16
	goto E
F:
	if d != 0 {
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if bD != 0 {
		goto f
	}
	goto c
ak:
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if H == 0 {
		c = d
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aD == 0 {
		goto al
	}
	I = aD
am:
	J = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(J+(bz|I)<<2)))
	if aE == -1 {
		goto r
	}
	K = aE + J
	aF = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aF == i {
		N = K
		goto s
	}
	v = K
	w = aF
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(bA != I) != 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aG != bB {
		goto t
	}
	m.StepsLeft = b - 1
	bC = Fn17657(m, w+16, i+16, aG)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		N = v
		goto s
	}
t:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aH == -1 {
		goto r
	}
	L = aH + J
	aI = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aI != i {
		v = L
		w = aI
		goto an
	}
	N = L
s:
	aJ = N
ao:
	if aJ == 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
al:
	m.StepsLeft = b - 1
	bx = Fn4490(m, i)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = by
	goto am
r:
	aJ = 0
	goto ao
G:
	if Q&16 == 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
H:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aM == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bJ != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
m:
	if Q&16 == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bP == 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if R&1 != 0 {
		goto ap
	}
	aS = R
aq:
	if aS != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4435(m, g)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if S&1 != 0 {
		goto ar
	}
	aT = S
as:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = aT + bV<<4
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if aV == 12 {
		goto at
	}
	aW = aV
au:
	if aW&255 != 0 {
		goto av
	}
	aX = 2
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aX
	goto a
I:
	bK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bK != 0 {
		goto m
	}
	goto J
L:
	m.StepsLeft = b - 1
	aR = Fn4383(m, o)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if aR != 0 {
		o = aR
		goto K
	}
	goto a
ap:
	bQ = *(*int32)(unsafe.Add(a, _consts[68]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+R)))
	aS = bR
	goto aq
ar:
	bT = *(*int32)(unsafe.Add(a, _consts[68]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+S)))
	aT = bU
	goto as
at:
	bW = *(*int32)(unsafe.Add(a, uint32(aU)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+8)))
	aW = bX
	goto au
av:
	aX = 3
	goto aw
T:
	aZ = 6
	goto U
V:
	cu = *(*int64)(unsafe.Add(a, uint32(q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(l1))) = cu
	m.StepsLeft = b - 1
	Fn4980(m, q)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	goto h
W:
	m.StepsLeft = b - 1
	Fn4374(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	goto a
P:
	m.StepsLeft = b - 1
	co = Fn4490(m, j)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = cp
	goto Q
n:
	bb = 0
	goto S
}
func Fn17098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, c, i, aP, aQ, w, P, aR, aS, Q, aT, e, R, x, S, aU int32
	var T, U, V, aV, y, aW, W, X, aX, aY, Y, aZ, g, z, a0, A int32
	var B, C, Z, a1, aa, l, D, a2, q, ab, a3, ac, a4, ad, a5, r int32
	var a6, a7, a8, E, a9, ba, ae, af, ag, ah, ai, aj, bb, bc, bd, be int32
	var bf, bg, bh, bi, ak, al, F, bj, am, f, bk, an, bl, bm, bn, G int32
	var bo, bp, ao, bq, br, s, bs, n, ap, H, bt, bu, bv, bw, bx, by int32
	var bz, j, h, aq, ar, d, bA, bB, bC, as, bD, at, I, bE, au, av int32
	var aw, ax, bF, bG, bH, J, bI, bJ, ay, bK, bL, bM, az, K, bN, t int32
	var aA, bO, aB, bP, aC, bQ, u, v, aD, aE, aF, aG, bR, k, o, bS int32
	var aH, bT, aI, L, bU, aJ, aK, bV, bW, N, bX, bY, aL, bZ, b0, p int32
	var b1, O, b2, b3, b4, b5, b6, aM, b7, b8, b9, ca, cb, aN, cc, cd int32
	var ce int32
	_, _, _ = bq, bK, b7
	aO = m.G0
	c = aO - 32
	m.G0 = c
	i = l0 - 72
	if l1 != 0 {
		goto t
	}
	w = l0 + -64
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if P != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Q = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	e = Q
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R != 0 {
		goto v
	}
w:
	S = 0
	m.StepsLeft = b - 1
	Fn4475(m, S, 8716327, S)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
t:
	m.StepsLeft = b - 1
	aP = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		e = aP
		goto m
	}
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn4571(m, P)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	e = aS
	goto m
x:
	T = l0 - 44
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if base.B2i32(l1 == 0)&base.B2i32(U == 2) != 0 {
		goto f
	}
	if U == 1 {
		goto y
	}
	y = x
z:
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aW == 17 {
		goto f
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	X = l0 - 56
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if aX != 0 {
		goto A
	}
	Y = W
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+44))
	g = aZ
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto f
	}
	if Y != 0 {
		goto D
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if D == 0 {
		goto F
	}
	if q == 0 {
		goto G
	}
H:
	if a2 != 0 {
		goto I
	}
	ac = 8
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(q+ac)))
	if D != 0 {
		goto K
	}
	ad = 0
L:
	m.StepsLeft = b - 1
	a5 = Fn5031(m, a4, ad)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		r = 1
		goto i
	}
G:
	r = 0
i:
	if r == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	E = Fn17101(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	ba = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ba&64 != 0 {
		goto M
	}
	ae = 262
N:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if af == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	ag = Fn17670(m, af)
	a = m.M
	b = m.StepsLeft
	ah = 0
	if ah < ag {
		goto P
	}
	ai = ah
Q:
	aj = ai
R:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bb == 0 {
		goto S
	}
T:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn729(m, c, bf, aj, c+16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
	if bh != 0 {
		goto b
	}
n:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	g = bi
	goto C
v:
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	if x != 0 {
		goto x
	}
	goto w
b:
	m.StepsLeft = b - 1
	Fn4571(m, e)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
f:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak != 0 {
		goto U
	}
V:
	F = 0
	m.StepsLeft = b - 1
	Fn4475(m, F, 8716327, F)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	am = F
W:
	m.StepsLeft = b - 1
	f = Fn17099(m, i, am)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if an == 3 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bl == 2 {
		goto X
	}
	s = 0
	switch an {
	case 0:
		goto Y
	default:
	case 2:
		j = f
		h = s
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n != 0 {
		goto Z
	}
aa:
	ap = 0
	j = ap
	h = ap
d:
	aq = l0 - 48
	ar = l0 - 52
	d = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bA != 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bB != 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bC != 0 {
		goto j
	}
	if d == 0 {
		goto p
	}
	as = 1
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(as) < uint32(bD-3) {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if at == 0 {
		au = as
		goto ab
	}
	I = at
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch bE {
	case 0:
		goto ad
	default:
	case 9, 10, 13, 32:
		goto ae
	}
p:
	au = 0
ab:
	av = au
af:
	if av == 0 {
		goto ag
	}
j:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw == 3 {
		goto e
	}
	az = aw
ah:
	if az == 1 {
		goto ai
	}
aj:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		goto e
	}
	if v == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	aD = Fn17670(m, v)
	a = m.M
	b = m.StepsLeft
	aE = 0
	if aE < aD {
		goto al
	}
	aF = aE
am:
	aG = aF
an:
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o == 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bS != 3 {
		goto k
	}
	if o == 0 {
		goto q
	}
	aH = 1
	bT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(aH) < uint32(bT-3) {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if aI == 0 {
		aJ = aH
		goto ao
	}
	L = aI
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch bU {
	case 0:
		goto aq
	default:
	case 9, 10, 13, 32:
		goto ar
	}
q:
	aJ = 0
ao:
	aK = aJ
as:
	if aK != 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	N = Fn17101(m, bV, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if bY&64 != 0 {
		goto at
	}
	aL = 262
au:
	aM = aL
av:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	if h != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn17102(m, e, v, aG, c+16)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
r:
	ca = *(*int32)(unsafe.Add(a, _consts[22]))
	if ca != 0 {
		goto b
	}
e:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cb == 17 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		d = aN
		goto o
	}
	m.StepsLeft = b - 1
	cc = Fn17105(m, i, aN, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = cc
	goto o
y:
	m.StepsLeft = b - 1
	V = Fn17099(m, i, x)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if V == 0 {
		goto f
	}
	y = V
	goto z
A:
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	Y = base.B2i32(aY == 3)
	goto B
D:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	A = a0 + 16
	if z == A {
		goto ax
	}
	if z == 0 {
		goto ay
	}
	if A == 0 {
		goto az
	}
	B = z
	C = A
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Z != a1 {
		goto aB
	}
	aa = 1
	if Z != 0 {
		B = B + aa
		C = C + aa
		goto aA
	}
	l = 1
g:
	if l == 0 {
		goto n
	}
	goto E
ax:
	l = 1
	goto g
ay:
	l = 0
	goto g
az:
	l = 0
	goto g
aB:
	l = 0
	goto g
F:
	ab = 1
	if q == 0 {
		r = ab
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if a3 != 0 {
		goto H
	}
	r = ab
	goto i
I:
	ac = 12
	goto J
K:
	ad = D + 16
	goto L
M:
	ae = 6
	goto N
O:
	aj = 0
	goto R
P:
	ai = ag
	goto Q
S:
	m.StepsLeft = b - 1
	bc = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	m.StepsLeft = b - 1
	Fn17102(m, e, 8490596, 11, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto T
U:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 0 {
		am = al
		goto W
	}
	goto V
Z:
	H = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if H == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bt == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bu != 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bv != 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bw == bx {
		j = n
		h = s
		goto d
	}
	m.StepsLeft = b - 1
	by = Fn17103(m, i, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	j = by
	h = 1
	goto d
X:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	G = Fn17101(m, bm, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	bp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bp&64 != 0 {
		goto aC
	}
	ao = 262
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	m.StepsLeft = b - 1
	bq = Fn4556(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto aa
aC:
	ao = 6
	goto aD
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = bs
	h = s
	goto d
h:
	j = n
	h = s
	goto d
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax != 3 {
		az = ax
		goto ah
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bG == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	J = Fn17101(m, bH, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bJ&64 != 0 {
		goto aE
	}
	ay = 262
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	m.StepsLeft = b - 1
	bK = Fn4556(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[22]))
	if bM == 0 {
		goto e
	}
	goto b
ad:
	av = 1
	goto af
ae:
	I = I + 1
	goto ac
aE:
	ay = 6
	goto aF
ai:
	K = *(*int32)(unsafe.Add(a, uint32(ar)))
	bN = *(*int32)(unsafe.Add(a, uint32(aq)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if K == 0 {
		goto aG
	}
	if t == 0 {
		goto aH
	}
aI:
	if bN != 0 {
		goto aJ
	}
	aB = 8
aK:
	bP = *(*int32)(unsafe.Add(a, uint32(t+aB)))
	if K != 0 {
		goto aL
	}
	aC = 0
aM:
	m.StepsLeft = b - 1
	bQ = Fn5031(m, bP, aC)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		u = 1
		goto l
	}
aH:
	u = 0
l:
	if u == 0 {
		goto e
	}
	goto aj
aG:
	aA = 1
	if t == 0 {
		u = aA
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bO != 0 {
		goto aI
	}
	u = aA
	goto l
aJ:
	aB = 12
	goto aK
aL:
	aC = K + 16
	goto aM
ak:
	aG = 0
	goto an
al:
	aF = aD
	goto am
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	m.StepsLeft = b - 1
	p = Fn17104(m, bZ, b0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = O
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = b2 + 1
	if k == 0 {
		goto s
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if b3 == 0 {
		goto s
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if b4&64 == 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bR
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = k
s:
	m.StepsLeft = b - 1
	Fn6189(m, p, d, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p + 72
	aM = 776
	goto av
aq:
	aK = 1
	goto as
ar:
	L = L + 1
	goto ap
at:
	aL = 6
	goto au
aN:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b5 + 1
	goto aO
aw:
	m.StepsLeft = b - 1
	b7 = Fn4556(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn17395(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ae, c, af, ag, ah, A, ai, aj, ak, al, d, B, am, an, C int32
	var ao, ap, aq, D, ar, r, j, s, q, t, as, w, x, u, E, F int32
	var at, G, au, H, av, I, aw, J, ax, ay, g, h, az, aA, K, aB int32
	var aC, v, aD, k, aE, aF, f, aG, y, aH, aI, l, aJ, aK, aL, n int32
	var aM, aN, aO, o, aP, aQ, aR, L, aS, aT, N, O, aU, aV, P, aW int32
	var aX, Q, aY, R, aZ, S, a0, T, a1, U, a2, a3, V, W, a4, a5 int32
	var X, a6, a7, Y, a8, z, a9, Z, ba, bb, aa, bc, e, ab, bd, i int32
	var ac, ad int32
	_, _, _, _, _ = az, aE, aJ, aM, aP
	p = 0
	ae = m.G0
	c = ae - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+99)) = uint8(p)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ah = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c+36))) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c+40))) = c + 99
	*(*int32)(unsafe.Add(a, uint32(c+44))) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c+56))) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c+60))) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 116
	if ag == 8 {
		goto f
	}
	A = p
g:
	m.StepsLeft = b - 1
	ai = Fn711(m, af, A, 8937030, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+80))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = *(*int32)(unsafe.Add(a, uint32(al-8)))
	if d == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+124))
	C = 0
	m.StepsLeft = b - 1
	ao = Fn17891(m, an, C, C)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+124))
	j = -1
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	t = 0
	as = base.B2i32(s|q == t)
	w = *(*int32)(unsafe.Add(a, uint32(c)+120))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+99)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if u != 0 {
		goto j
	}
	E = t
k:
	if as&base.B2i32(w == t)|E != 0 {
		i = j
		goto c
	}
	if s|q == t {
		goto l
	}
	m.StepsLeft = b - 1
	J = Fn17351(m, d, x, r)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if J == -1 {
		i = j
		goto c
	}
	ay = m.G0
	g = ay - 80
	m.G0 = g
	if d == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	v = aC
o:
	if v == 0 {
		goto p
	}
	f = -1
	if v == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	y = aG
r:
	if y == 0 {
		e = f
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	switch aH - 13 {
	case 0:
		goto e
	default:
	case 2:
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 8985202
	n = 0
	m.StepsLeft = b - 1
	aM = Fn5500(m, n, n, n, aL, n, 25, 1, 3, n, n, n, n, n, 8514042, g+32)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = f
b:
	m.G0 = g + 80
	if e < 0 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	ab = Fn17333(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ab == -1 {
		i = j
		goto c
	}
	i = e + J + ab
c:
	ac = i
t:
	if ac == -1 {
		goto u
	}
	ad = 3
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
d:
	m.G0 = c + 128
	m.StepsLeft = b
	return
f:
	A = l0 + 16
	goto g
a:
	m.StepsLeft = b
	return
h:
	B = 0
	m.StepsLeft = b - 1
	Fn4475(m, B, 8453912, B)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
i:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8669760
	aq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	if ap == 8 {
		goto w
	}
	D = 2
x:
	m.StepsLeft = b - 1
	Fn680(m, D, 8581858, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
w:
	D = 1
	goto x
j:
	E = x
	goto k
l:
	F = 0
	if base.B2i32(r == F)|base.B2i32(w == F) != 0 {
		i = j
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 0 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn17351(m, d, x, r)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if G == -1 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn17336(m, d, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if H == -1 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn17333(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if I == -1 {
		i = j
		goto c
	}
	ac = G + H + I
	goto t
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8985478
	h = 0
	m.StepsLeft = b - 1
	az = Fn5500(m, h, h, h, h, h, 25, 1, 3, h, h, h, h, h, 8514042, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = -1
	goto b
n:
	v = 0
	goto o
p:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8985202
	k = 0
	m.StepsLeft = b - 1
	aE = Fn5500(m, k, k, k, aD, k, 25, 1, 3, k, k, k, k, k, 8514042, g+16)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = -1
	goto b
q:
	y = 0
	goto r
e:
	if s != 0 {
		goto y
	}
	R = 0
	if q == R {
		z = R
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	S = Fn5297(m, aZ, 8804880)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if S < 0 {
		e = f
		goto b
	}
	T = S
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	U = Fn5297(m, a1, 8945671)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if U < 0 {
		e = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	V = d + 28
	m.StepsLeft = b - 1
	W = Fn5266(m, a3, 1, V)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if W < 0 {
		e = f
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	X = Fn5297(m, a5, q)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if X < 0 {
		e = f
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Y = Fn5266(m, a7, 1, V)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if Y < 0 {
		e = f
		goto b
	}
	z = T + U + W + X + Y
z:
	if u == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Z = Fn5297(m, a9, 8942919)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if Z < 0 {
		e = f
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aa = Fn5297(m, bb, u)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if aa < 0 {
		e = f
		goto b
	}
	e = z + Z + aa
	goto b
s:
	if u == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 8984888
	l = 0
	m.StepsLeft = b - 1
	aJ = Fn5500(m, l, l, l, aI, l, 25, 1, 3, l, l, l, l, l, 8514042, g - -64)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = f
	goto b
y:
	if q == 0 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	L = Fn5297(m, aR, 8942910)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if L < 0 {
		e = f
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	N = d + 28
	m.StepsLeft = b - 1
	O = Fn5266(m, aT, 1, N)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if O < 0 {
		e = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	P = Fn5297(m, aV, s)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if P < 0 {
		e = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Q = Fn5266(m, aX, 1, N)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if Q < 0 {
		e = f
		goto b
	}
	T = L + O + P + Q
	goto A
C:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 8985550
	o = 0
	m.StepsLeft = b - 1
	aP = Fn5500(m, o, o, o, aO, o, 25, 1, 3, o, o, o, o, o, 8514042, g+48)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = f
	goto b
B:
	e = z
	goto b
u:
	ad = 2
	goto v
}
func Fn17452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, aS, i, d, c5, j, k, aT, aU, aV, l, aW, aX, c6, c7, c8 int32
	var c9, aY, n, o, aZ, a0, a1, p, a2, a3, a4, q, r, a5, a6, a7 int32
	var s, a8, a9, t, u, ba, bb, bc, v, bd, be, bf, w, x, bg, bh int32
	var bi, y, bj, bk, bl, z, A, bm, bn, bo, B, bp, bq, C, D, br int32
	var bs, bt, E, bu, bv, F, G, bw, bx, by, H, bz, bA, bB, I, J int32
	var bC, bD, bE, K, bF, bG, L, N, e, f, h, O, da, P, db, bH int32
	var Q, R, S, bI, bJ, bK, T, bL, U, dc, V, W, bM, bN, bO, X int32
	var bP, bQ, Y, Z, bR, bS, bT, aa, bU, bV, ab, ac, bW, bX, bY, ad int32
	var bZ, b0, ae, af, b1, b2, b3, ag, b4, b5, ah, ai, b6, b7, b8, aj int32
	var b9, ca, ak, al, cb, cc, cd, am, ce, cf, an, ao, cg, ch, ci, ap int32
	var cj, ck, aq, ar, cl, cm, cn, as, co, cp, at, au, cq, cr, cs, av int32
	var ct, cu, aw, ax, cv, cw, cx, ay, cy, cz, az, aA, cA, cB, cC, aB int32
	var cD, cE, aC, aD, cF, cG, cH, aE, cI, cJ, aF, aG, cK, cL, cM, aH int32
	var cN, cO, aI, aJ, cP, cQ, cR, aK, cS, cT, aL, aM, cU, cV, cW, aN int32
	var cX, cY, cZ, aO, aP, c0, c1, c2, aQ, c3, c4, c, aR int32
	var dd, de, df, dg, dh, di, dj, dk, dl int64
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g == 8 {
		goto w
	}
	d = 0
	switch g - 3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		e = d
		f = d
		h = d
	case 3:
		goto z
	case 4:
		goto A
	case 7:
		goto B
	case 9:
		goto C
	}
b:
	O = 8
	da = *(*int32)(unsafe.Add(b, _consts[56]))
	P = *(*int32)(unsafe.Add(b, uint32(da)+140))
	if l1 == P {
		c = O
		goto a
	}
	db = *(*int32)(unsafe.Add(b, uint32(P)+12))
	if db == g {
		goto D
	}
E:
	if g == 8 {
		goto F
	}
G:
	if h != 0 {
		goto H
	}
I:
	if e != 0 {
		goto J
	}
K:
	if f != 0 {
		goto L
	}
M:
	if e != 0 {
		goto N
	}
O:
	if f != 0 {
		goto P
	}
Q:
	if e != 0 {
		goto R
	}
S:
	if f != 0 {
		goto T
	}
U:
	if e != 0 {
		goto V
	}
W:
	if f != 0 {
		goto X
	}
Y:
	if e != 0 {
		goto Z
	}
aa:
	if f != 0 {
		goto ab
	}
ac:
	if e != 0 {
		goto ad
	}
ae:
	if f != 0 {
		goto af
	}
ag:
	if e != 0 {
		goto ah
	}
ai:
	if f != 0 {
		goto aj
	}
ak:
	if e != 0 {
		goto al
	}
am:
	cZ = -1
	if f == 0 {
		aR = cZ
		goto d
	}
	aO = l1 + 16
	aP = 8853602
	c0 = 6
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if c1 == c2 {
		goto ao
	}
	c4 = c1 - c2
ap:
	if c4 != 0 {
		aR = cZ
		goto d
	}
aq:
	c = 184
a:
	*(*int32)(unsafe.Add(b, _consts[70])) = c
	aR = 0
d:
	m.StepsLeft = a
	return aR
e:
	c = 72
	goto a
f:
	c = 24
	goto a
g:
	c = 88
	goto a
h:
	c = 64
	goto a
i:
	c = 128
	goto a
j:
	c = 136
	goto a
k:
	c = 144
	goto a
l:
	c = 152
	goto a
m:
	c = 160
	goto a
n:
	c = 168
	goto a
o:
	c = 176
	goto a
p:
	c = 40
	goto a
c:
	e = N
	f = 0
	h = L
	goto b
ar:
	I = aY
	J = 8811848
	bC = 10
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bD == bE {
		goto at
	}
	bG = bD - bE
au:
	if bG == 0 {
		goto p
	}
	L = d
	N = 1
	goto c
q:
	c = 56
	goto a
av:
	dj = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dj == 6005344831030120268 {
		goto q
	}
	bB = 0
	L = bB
	N = bB
	goto c
r:
	c = 16
	goto a
aw:
	di = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if di != 5496996620749197132 {
		goto av
	}
	goto r
s:
	c = 48
	goto a
ax:
	F = bf
	G = 8796466
	bw = 7
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	by = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bx == by {
		goto az
	}
	bA = bx - by
aA:
	if bA != 0 {
		e = d
		f = d
		h = d
		goto b
	}
	goto s
t:
	c = 0
	goto a
aB:
	dh = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dh != 5643649473072025420 {
		goto aw
	}
	goto t
x:
	bl = l1 + 16
	z = bl
	A = 8542696
	bm = 3
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bn == bo {
		goto aD
	}
	bq = bn - bo
aE:
	if bq == 0 {
		goto g
	}
	C = bl
	D = 8515750
	br = 3
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bs == bt {
		goto aG
	}
	bv = bs - bt
aH:
	if bv == 0 {
		goto s
	}
	e = d
	f = d
	h = d
	goto b
A:
	bf = l1 + 16
	w = bf
	x = 8800053
	bg = 7
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bh == bi {
		goto aJ
	}
	bk = bh - bi
aK:
	if bk != 0 {
		goto ax
	}
	goto g
z:
	a4 = l1 + 16
	q = a4
	r = 8554931
	a5 = 6
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if a6 == a7 {
		goto aM
	}
	a9 = a6 - a7
aN:
	if a9 == 0 {
		goto f
	}
	t = a4
	u = 8617795
	ba = 6
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if bb == bc {
		goto aP
	}
	be = bb - bc
aQ:
	if be == 0 {
		goto p
	}
	e = d
	f = 1
	h = d
	goto b
B:
	aY = l1 + 16
	n = aY
	o = 8802575
	aZ = 10
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if a0 == a1 {
		goto aS
	}
	a3 = a0 - a1
aT:
	if a3 != 0 {
		goto ar
	}
	goto f
aU:
	c6 = *(*int32)(unsafe.Add(b, uint32(l1+16)))
	if c6 == 1852797539 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c7 == 1852990827 {
		goto t
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c8 == 1818845549 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c9 == 1937204590 {
		goto q
	}
	L = 1
	N = 0
	goto c
u:
	c = 80
	goto a
w:
	aS = 32
	dd = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dd == 5211884408034250572 {
		c = aS
		goto a
	}
	i = l1 + 16
	de = *(*int64)(unsafe.Add(b, uint32(i)))
	if de == 8751735916204352883 {
		c = aS
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(i)))
	if df == 8532476796144481633 {
		goto u
	}
	dg = *(*int64)(unsafe.Add(b, uint32(i)))
	if dg != 5642819307433316172 {
		goto aB
	}
	goto e
C:
	j = l1 + 16
	k = 8779961
	aT = 12
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if aU == aV {
		goto aW
	}
	aX = aU - aV
aX:
	if aX != 0 {
		e = d
		f = d
		h = d
		goto b
	}
	goto u
y:
	c5 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c5 != 1752462689 {
		goto aU
	}
	c = 32
	goto a
aW:
	l = 1
	aW = aT - l
	if aW != 0 {
		j = j + l
		k = k + l
		aT = aW
		goto aV
	}
	aX = 0
	goto aX
aS:
	p = 1
	a2 = aZ - p
	if a2 != 0 {
		n = n + p
		o = o + p
		aZ = a2
		goto aR
	}
	a3 = 0
	goto aT
aM:
	s = 1
	a8 = a5 - s
	if a8 != 0 {
		q = q + s
		r = r + s
		a5 = a8
		goto aL
	}
	a9 = 0
	goto aN
aP:
	v = 1
	bd = ba - v
	if bd != 0 {
		t = t + v
		u = u + v
		ba = bd
		goto aO
	}
	be = 0
	goto aQ
aJ:
	y = 1
	bj = bg - y
	if bj != 0 {
		w = w + y
		x = x + y
		bg = bj
		goto aI
	}
	bk = 0
	goto aK
aD:
	B = 1
	bp = bm - B
	if bp != 0 {
		z = z + B
		A = A + B
		bm = bp
		goto aC
	}
	bq = 0
	goto aE
aG:
	E = 1
	bu = br - E
	if bu != 0 {
		C = C + E
		D = D + E
		br = bu
		goto aF
	}
	bv = 0
	goto aH
az:
	H = 1
	bz = bw - H
	if bz != 0 {
		F = F + H
		G = G + H
		bw = bz
		goto ay
	}
	bA = 0
	goto aA
at:
	K = 1
	bF = bC - K
	if bF != 0 {
		I = I + K
		J = J + K
		bC = bF
		goto as
	}
	bG = 0
	goto au
D:
	bH = 16
	Q = 0
	if g == Q {
		U = Q
		goto v
	}
	R = l1 + bH
	S = P + bH
	bI = g
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bJ == bK {
		goto aZ
	}
	U = bJ - bK
v:
	if U == 0 {
		c = O
		goto a
	}
	goto E
aZ:
	T = 1
	bL = bI - T
	if bL != 0 {
		R = R + T
		S = S + T
		bI = bL
		goto aY
	}
	U = Q
	goto v
F:
	dk = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dk == 5928236110638960460 {
		c = O
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(l1+16)))
	if dl == 5783560171632938828 {
		goto h
	}
	goto G
H:
	dc = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if dc == 1885566325 {
		goto h
	}
	goto I
J:
	V = l1 + 16
	W = 8887175
	bM = 10
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bN == bO {
		goto a1
	}
	bQ = bN - bO
a2:
	if bQ == 0 {
		goto i
	}
	goto K
a1:
	X = 1
	bP = bM - X
	if bP != 0 {
		V = V + X
		W = W + X
		bM = bP
		goto a0
	}
	bQ = 0
	goto a2
L:
	Y = l1 + 16
	Z = 8887027
	bR = 6
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bS == bT {
		goto a4
	}
	bV = bS - bT
a5:
	if bV == 0 {
		goto i
	}
	goto M
a4:
	aa = 1
	bU = bR - aa
	if bU != 0 {
		Y = Y + aa
		Z = Z + aa
		bR = bU
		goto a3
	}
	bV = 0
	goto a5
N:
	ab = l1 + 16
	ac = 8883579
	bW = 10
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bX == bY {
		goto a7
	}
	b0 = bX - bY
a8:
	if b0 == 0 {
		goto j
	}
	goto O
a7:
	ad = 1
	bZ = bW - ad
	if bZ != 0 {
		ab = ab + ad
		ac = ac + ad
		bW = bZ
		goto a6
	}
	b0 = 0
	goto a8
P:
	ae = l1 + 16
	af = 8882895
	b1 = 6
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if b2 == b3 {
		goto ba
	}
	b5 = b2 - b3
bb:
	if b5 == 0 {
		goto j
	}
	goto Q
ba:
	ag = 1
	b4 = b1 - ag
	if b4 != 0 {
		ae = ae + ag
		af = af + ag
		b1 = b4
		goto a9
	}
	b5 = 0
	goto bb
R:
	ah = l1 + 16
	ai = 8874525
	b6 = 10
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if b7 == b8 {
		goto bd
	}
	ca = b7 - b8
be:
	if ca == 0 {
		goto k
	}
	goto S
bd:
	aj = 1
	b9 = b6 - aj
	if b9 != 0 {
		ah = ah + aj
		ai = ai + aj
		b6 = b9
		goto bc
	}
	ca = 0
	goto be
T:
	ak = l1 + 16
	al = 8873994
	cb = 6
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if cc == cd {
		goto bg
	}
	cf = cc - cd
bh:
	if cf == 0 {
		goto k
	}
	goto U
bg:
	am = 1
	ce = cb - am
	if ce != 0 {
		ak = ak + am
		al = al + am
		cb = ce
		goto bf
	}
	cf = 0
	goto bh
V:
	an = l1 + 16
	ao = 8871414
	cg = 10
bi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if ch == ci {
		goto bj
	}
	ck = ch - ci
bk:
	if ck == 0 {
		goto l
	}
	goto W
bj:
	ap = 1
	cj = cg - ap
	if cj != 0 {
		an = an + ap
		ao = ao + ap
		cg = cj
		goto bi
	}
	ck = 0
	goto bk
X:
	aq = l1 + 16
	ar = 8869722
	cl = 6
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if cm == cn {
		goto bm
	}
	cp = cm - cn
bn:
	if cp == 0 {
		goto l
	}
	goto Y
bm:
	as = 1
	co = cl - as
	if co != 0 {
		aq = aq + as
		ar = ar + as
		cl = co
		goto bl
	}
	cp = 0
	goto bn
Z:
	at = l1 + 16
	au = 8864108
	cq = 10
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if cr == cs {
		goto bp
	}
	cu = cr - cs
bq:
	if cu == 0 {
		goto m
	}
	goto aa
bp:
	av = 1
	ct = cq - av
	if ct != 0 {
		at = at + av
		au = au + av
		cq = ct
		goto bo
	}
	cu = 0
	goto bq
ab:
	aw = l1 + 16
	ax = 8863997
	cv = 6
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if cw == cx {
		goto bs
	}
	cz = cw - cx
bt:
	if cz == 0 {
		goto m
	}
	goto ac
bs:
	ay = 1
	cy = cv - ay
	if cy != 0 {
		aw = aw + ay
		ax = ax + ay
		cv = cy
		goto br
	}
	cz = 0
	goto bt
ad:
	az = l1 + 16
	aA = 8862008
	cA = 10
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if cB == cC {
		goto bv
	}
	cE = cB - cC
bw:
	if cE == 0 {
		goto n
	}
	goto ae
bv:
	aB = 1
	cD = cA - aB
	if cD != 0 {
		az = az + aB
		aA = aA + aB
		cA = cD
		goto bu
	}
	cE = 0
	goto bw
af:
	aC = l1 + 16
	aD = 8861912
	cF = 6
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if cG == cH {
		goto by
	}
	cJ = cG - cH
bz:
	if cJ == 0 {
		goto n
	}
	goto ag
by:
	aE = 1
	cI = cF - aE
	if cI != 0 {
		aC = aC + aE
		aD = aD + aE
		cF = cI
		goto bx
	}
	cJ = 0
	goto bz
ah:
	aF = l1 + 16
	aG = 8855134
	cK = 10
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if cL == cM {
		goto bB
	}
	cO = cL - cM
bC:
	if cO == 0 {
		goto o
	}
	goto ai
bB:
	aH = 1
	cN = cK - aH
	if cN != 0 {
		aF = aF + aH
		aG = aG + aH
		cK = cN
		goto bA
	}
	cO = 0
	goto bC
aj:
	aI = l1 + 16
	aJ = 8855061
	cP = 6
bD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if cQ == cR {
		goto bE
	}
	cT = cQ - cR
bF:
	if cT == 0 {
		goto o
	}
	goto ak
bE:
	aK = 1
	cS = cP - aK
	if cS != 0 {
		aI = aI + aK
		aJ = aJ + aK
		cP = cS
		goto bD
	}
	cT = 0
	goto bF
al:
	aL = l1 + 16
	aM = 8853649
	cU = 10
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if cV == cW {
		goto bH
	}
	cY = cV - cW
bI:
	if cY == 0 {
		goto aq
	}
	goto am
bH:
	aN = 1
	cX = cU - aN
	if cX != 0 {
		aL = aL + aN
		aM = aM + aN
		cU = cX
		goto bG
	}
	cY = 0
	goto bI
ao:
	aQ = 1
	c3 = c0 - aQ
	if c3 != 0 {
		aO = aO + aQ
		aP = aP + aQ
		c0 = c3
		goto an
	}
	c4 = 0
	goto ap
}
func Fn17485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bk, c, L, e, bl, f, bm, g, o, d, q, r, Z, aa, ab int32
	var ac, s, ad, ae, af, t, N, u, ag, ah, ai, aj, j, v, ak, w int32
	var x, al, am, an, y, ao, ap, z, O, A, aq, ar, as, k, B, at int32
	var C, D, au, av, aw, E, ax, ay, F, P, G, az, aA, aB, l, Q int32
	var aC, aD, aE, bn, h, R, aF, bo, H, bp, aG, aH, aI, bq, aJ, aK int32
	var aL, I, br, S, T, aM, aN, aO, aP, n, U, aQ, bs, aR, bt, aS int32
	var bu, aT, bv, aU, bw, bx, V, aV int32
	var p, aW, J, aX, aY, W, aZ, a0, a1, K, a2, a3, a4, a5, a6, a7 int64
	var by, a8, a9, ba, bz, bA, X, bb, Y, bc, bd, be, bf, bg, bh, bi int64
	var bj int64
	i = 0
	bk = m.G0
	c = bk - 4128
	m.G0 = c
	if l0 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	L = c + 28
	if l3 != 0 {
		goto i
	}
	e = L
j:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 != 0 {
		goto k
	}
	f = L
l:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 != 0 {
		goto m
	}
	g = L
n:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	d = c - ((bl+(bm+o))<<3+15)&-16
	m.G0 = d
	if o == 0 {
		j = i
		goto a
	}
	if o != 1 {
		goto o
	}
	u = i
	ag = i
p:
	ah = *(*int32)(unsafe.Add(a, uint32(g+4+ag<<2)))
	if l0 <= ah {
		j = u
		goto a
	}
	ai = d + u<<3
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	j = u + aj
a:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == 0 {
		k = j
		goto b
	}
	ak = 0
	if v != 1 {
		goto q
	}
	A = j
	aq = ak
r:
	ar = *(*int32)(unsafe.Add(a, uint32(f+4+aq<<2)))
	if l0 <= ar {
		k = A
		goto b
	}
	as = d + A<<3
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	k = A + 1
b:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 0 {
		l = k
		goto c
	}
	at = 0
	if B != 1 {
		goto s
	}
	G = k
	az = at
t:
	aA = *(*int32)(unsafe.Add(a, uint32(e+4+az<<2)))
	if l0 <= aA {
		l = G
		goto c
	}
	aB = d + G<<3
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	l = G + 1
c:
	Q = -1
	if l4 == 0 {
		I = Q
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 999999999 < uint32(aC) {
		goto u
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	if p < 0 {
		I = 0
		goto d
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aE = c + 24
	bn = m.G0
	h = bn - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	if p|int64(-9223372036854775807-1) == 0 {
		goto e
	}
	if uint64(p) < 2 {
		goto f
	}
	R = 16
	aF = h + R
	bo = m.G0
	H = bo - R
	m.G0 = H
	bp = m.G0
	aG = bp - R
	m.G0 = aG
	aW = 3087900671
	J = 3671234140
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(J) {
		goto w
	}
	W = J
x:
	aZ = -4 - W*-1266874889709551616
	a0 = 4000000000
	a1 = base.I64_div_u_s(aZ, a0)
	K = a1
	a2 = aZ - a1*a0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(K) {
		goto z
	}
	a5 = K
A:
	a6 = a5 + W<<32
	*(*int64)(unsafe.Add(a, uint32(H))) = a6
	a7 = 9223372036
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = a7
	aH = 16
	m.G0 = aG + aH
	*(*int64)(unsafe.Add(a, uint32(aF))) = a6
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = a7
	m.G0 = H + aH
	by = *(*int64)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	a9 = 0
	if a8 == a9 {
		goto B
	}
	aI = base.B2i32(uint64(a8) < uint64(a9))
C:
	if aI != 0 {
		goto e
	}
f:
	ba = 0
	m.StepsLeft = b - 1
	Fn17700(m, h, 1000000000, ba, p, ba)
	a = m.M
	b = m.StepsLeft
	bz = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bA
	m.G0 = h + 48
	bq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = 0
	bb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Y = X - bb&1
	if bq|base.B2i32(Y^bb != X)|base.B2i32(Y < X) != 0 {
		I = 2147483647
		goto d
	}
	aJ = 2147483647
	bc = 2147483647
	bd = *(*int64)(unsafe.Add(a, uint32(c)))
	be = bd + base.I64_extend_i32_u(aC)
	bf = base.I64_div_u_s(be, int64(1000000))
	if uint64(bc) <= uint64(bf) {
		goto D
	}
	bg = bf
E:
	bh = 0
	bi = base.I64_extend_i32_u(base.B2i32(uint64(be) < uint64(bd))) + Y
	bj = bh - bi&1
	if bj < bh {
		goto F
	}
	aK = base.I32_wrap_i64(bg)
G:
	if bi^bj != 0 {
		goto H
	}
	aL = aK
I:
	I = aL
d:
	m.StepsLeft = b - 1
	br = Fn17482(m, d, l, I)
	a = m.M
	b = m.StepsLeft
	if br < 0 {
		V = Q
		goto g
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if l != 0 {
		goto J
	}
	aU = 0
K:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	V = aU + (bw + bx)
g:
	aV = V
L:
	m.G0 = c + 4128
	m.StepsLeft = b
	return aV
h:
	*(*int32)(unsafe.Add(a, _consts[36])) = 28
	aV = -1
	goto L
i:
	e = l3
	goto j
k:
	f = l2
	goto l
m:
	g = l1
	goto n
o:
	q = i
	r = g + 8
	Z = i
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r-4)))
	if aa < l0 {
		goto N
	}
	s = q
O:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad < l0 {
		goto P
	}
	t = s
Q:
	N = Z + 2
	if o&-2 != N {
		q = t
		r = r + 8
		Z = N
		goto M
	}
	if o&1 == 0 {
		j = t
		goto a
	}
	u = t
	ag = N
	goto p
N:
	ab = d + q<<3
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	s = q + ac
	goto O
P:
	ae = d + s<<3
	af = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	t = s + af
	goto Q
q:
	w = j
	x = f + 8
	al = ak
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(x-4)))
	if am < l0 {
		goto S
	}
	y = w
T:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if ao < l0 {
		goto U
	}
	z = y
V:
	O = al + 2
	if v&-2 != O {
		w = z
		x = x + 8
		al = O
		goto R
	}
	if v&1 == 0 {
		k = z
		goto b
	}
	A = z
	aq = O
	goto r
S:
	an = d + w<<3
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	y = w + 1
	goto T
U:
	ap = d + y<<3
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	z = y + 1
	goto V
s:
	C = k
	D = e + 8
	au = at
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(D-4)))
	if av < l0 {
		goto X
	}
	E = C
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if ax < l0 {
		goto Z
	}
	F = E
aa:
	P = au + 2
	if B&-2 != P {
		C = F
		D = D + 8
		au = P
		goto W
	}
	if B&1 == 0 {
		l = F
		goto c
	}
	G = F
	az = P
	goto t
X:
	aw = d + C<<3
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	E = C + 1
	goto Y
Z:
	ay = d + E<<3
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	F = E + 1
	goto aa
u:
	*(*int32)(unsafe.Add(a, _consts[36])) = 28
	V = Q
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	goto f
w:
	aX = J - 1
	aY = aW + 4000000000
	if uint64(aY) < 4294967296 {
		aW = aY
		J = aX
		goto v
	}
	W = aX
	goto x
z:
	a3 = K - 1
	a4 = a2 + 4000000000
	if uint64(a4) < 4294967296 {
		K = a3
		a2 = a4
		goto y
	}
	a5 = a3
	goto A
B:
	aI = base.B2i32(uint64(by) < uint64(p))
	goto C
D:
	bg = bc
	goto E
F:
	aK = aJ
	goto G
H:
	aL = aJ
	goto I
J:
	T = c + 32
	if l3 != 0 {
		goto ab
	}
	aM = T
ac:
	if l2 != 0 {
		goto ad
	}
	aN = T
ae:
	if l1 != 0 {
		goto af
	}
	aO = T
ag:
	aP = l
	n = d
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(n+6))))
	if U&1 != 0 {
		goto ai
	}
aj:
	if U&2 != 0 {
		goto ak
	}
al:
	if U&512 != 0 {
		goto am
	}
an:
	aT = aP - 1
	if aT != 0 {
		aP = aT
		n = n + 8
		goto ah
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = bv
	goto K
ab:
	aM = l3 + 4
	goto ac
ad:
	aN = l2 + 4
	goto ae
af:
	aO = l1 + 4
	goto ag
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aO+aQ<<2))) = bs
	goto aj
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aN+aR<<2))) = bt
	goto al
am:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aM+aS<<2))) = bu
	goto an
}
func Fn17687(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aj, ak, h, i, al, am, an, ao, ap, aq, l, D, n, H, ar, as int64
	var at, au, I, J, a7, a8, av, K, o, p, aw, ax, ay, L, N, a9 int64
	var ba, O, az, P, aA, q, r, aB, Q, R, aC, S, T, bb, bc, bd int64
	var be, w, j, U, E, V, u, k, aD, aE, aF, W, X, bf, bg, Y int64
	var F, Z, e, f, aG, aH, aa, ab, aI, ac, ad, bh, bi, bj, bk, ae int64
	var af, aJ, x, aK, ag, aL, aM, aN, aO, c, d int64
	var bl, b, aP, aQ, aR, aS, aT, bm, y, aU, aV, aW, aX, bn, aY, z int32
	var s, aZ, bo, a0, A, ah, t, a1, B, a2, a3, bp, v, g, a4, a5 int32
	var G, C, a6, ai int32
	_, _, _, _ = bm, bn, bo, bp
	aj = 0
	bl = m.G0
	b = bl - 112
	m.G0 = b
	ak = 9223372036854775807
	h = l4 & ak
	aP = base.B2i32(l1 == aj)
	i = l2 & ak
	if i == aj {
		goto l
	}
	aQ = base.B2i32(uint64(i-9223090561878065152) < 9223653511831486464)
m:
	if aQ == 0 {
		goto n
	}
o:
	an = 9223090561878065152
	if i == an {
		goto p
	}
	aS = base.B2i32(uint64(i) < uint64(an))
q:
	if aS == 0 {
		goto r
	}
	ao = 9223090561878065152
	if h == ao {
		goto s
	}
	aT = base.B2i32(uint64(h) < uint64(ao))
t:
	if aT == 0 {
		goto u
	}
	if l1|(i^9223090561878065152) == 0 {
		goto v
	}
	if l3|(h^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|i == 0 {
		goto w
	}
	if base.B2i32(l3|h == 0) == 0 {
		goto c
	}
	c = l1
	d = l2
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 112
	return
c:
	if h == i {
		goto x
	}
	y = base.B2i32(uint64(i) < uint64(h))
y:
	if y != 0 {
		goto z
	}
	l = l1
A:
	if y != 0 {
		goto B
	}
	D = l2
C:
	n = D & 281474976710655
	if y != 0 {
		goto D
	}
	H = l4
E:
	ar = 48
	aU = 32767
	aV = base.I32_wrap_i64(int64(uint64(H)>>(uint(ar)%64))) & aU
	aW = base.I32_wrap_i64(int64(uint64(D)>>(uint(ar)%64))) & aU
	if aW == 0 {
		goto F
	}
	s = aW
	av = n
	K = l
G:
	if y != 0 {
		goto H
	}
	o = l3
I:
	p = H & 281474976710655
	if aV != 0 {
		goto J
	}
	aZ = b + 80
	bo = base.B2i32(p == 0)
	if p == 0 {
		goto K
	}
	aw = p
L:
	if p == 0 {
		goto M
	}
	ax = 0
N:
	a0 = base.I32_wrap_i64(base.I64_clz(aw) + ax)
	A = a0 - 15
	if A&64 != 0 {
		goto O
	}
	if A == 0 {
		L = o
		N = p
		goto d
	}
	ay = base.I64_extend_i32_u(A)
	L = o << (uint(ay) % 64)
	N = p<<(uint(ay)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-A))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = L
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = a9
	ah = 16 - a0
	az = ba
P:
	P = 3
	aA = 61
	q = az<<(uint(P)%64) | int64(uint64(O)>>(uint(aA)%64)) | 2251799813685248
	r = O << (uint(P) % 64)
	if s == ah {
		w = q
		j = r
		goto e
	}
	t = s - ah
	if 127 < uint32(t) {
		goto Q
	}
	a1 = b - -64
	B = 128 - t
	if B&64 != 0 {
		goto R
	}
	if B == 0 {
		Q = r
		R = q
		goto f
	}
	aB = base.I64_extend_i32_u(B)
	Q = r << (uint(aB) % 64)
	R = q<<(uint(aB)%64) | int64(uint64(r)>>(uint(base.I64_extend_i32_u(64-B))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(a1))) = Q
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = R
	a2 = b + 48
	if t&64 != 0 {
		goto S
	}
	if t == 0 {
		S = r
		T = q
		goto g
	}
	aC = base.I64_extend_i32_u(t)
	S = q<<(uint(base.I64_extend_i32_u(64-t))%64) | int64(uint64(r)>>(uint(aC)%64))
	T = int64(uint64(q) >> (uint(aC) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(a2))) = S
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	w = bb
	j = bc | base.I64_extend_i32_u(base.B2i32(bd|be != 0))
e:
	U = av<<(uint(P)%64) | int64(uint64(K)>>(uint(aA)%64)) | 2251799813685248
	E = K << 3
	if l2^l4 < 0 {
		goto T
	}
	Y = j + E
	F = base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(j))) + (w + U)
	if F&4503599627370496 == 0 {
		e = Y
		f = F
		g = s
		goto b
	}
	Z = 1
	e = j&Z | (F<<63 | int64(uint64(Y)>>(uint(Z)%64)))
	f = int64(uint64(F) >> (uint(Z) % 64))
	g = s + 1
b:
	aG = D & int64(-9223372036854775807-1)
	if 32767 <= g {
		goto U
	}
	a4 = 0
	if a4 < g {
		goto V
	}
	a5 = b + 16
	G = g + 127
	if G&64 != 0 {
		goto W
	}
	if G == 0 {
		aa = e
		ab = f
		goto h
	}
	aH = base.I64_extend_i32_u(G)
	aa = e << (uint(aH) % 64)
	ab = f<<(uint(aH)%64) | int64(uint64(e)>>(uint(base.I64_extend_i32_u(64-G))%64))
h:
	*(*int64)(unsafe.Add(a, uint32(a5))) = aa
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = ab
	C = 1 - g
	if C&64 != 0 {
		goto X
	}
	if C == 0 {
		ac = e
		ad = f
		goto i
	}
	aI = base.I64_extend_i32_u(C)
	ac = f<<(uint(base.I64_extend_i32_u(64-C))%64) | int64(uint64(e)>>(uint(aI)%64))
	ad = int64(uint64(f) >> (uint(aI) % 64))
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ae = bh | base.I64_extend_i32_u(base.B2i32(bi|bj != 0))
	af = bk
	a6 = a4
Y:
	aJ = 3
	x = af<<61 | int64(uint64(ae)>>(uint(aJ)%64))
	aK = int64(uint64(af)>>(uint(aJ)%64))&281474976710655 | base.I64_extend_i32_u(a6)<<48 | aG
	ai = base.I32_wrap_i64(ae) & 7
	if ai != 4 {
		goto Z
	}
	aM = x + x&1
	aN = aM
	aO = aK + base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(x)))
aa:
	c = aN
	d = aO
	goto a
l:
	aQ = aP
	goto m
n:
	al = h - 9223090561878065152
	am = -9223090561878065152
	if al == am {
		goto ab
	}
	aR = base.B2i32(uint64(am) < uint64(al))
ac:
	if aR != 0 {
		goto c
	}
	goto o
ab:
	aR = base.B2i32(l3 != 0)
	goto ac
p:
	aS = aP
	goto q
r:
	c = l1
	d = l2 | 140737488355328
	goto a
s:
	aT = base.B2i32(l3 == 0)
	goto t
u:
	c = l3
	d = l4 | 140737488355328
	goto a
v:
	bm = base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0)
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto ad
	}
	ap = l2
ae:
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto af
	}
	aq = l1
ag:
	c = aq
	d = ap
	goto a
ad:
	ap = 9223231299366420480
	goto ae
af:
	aq = 0
	goto ag
w:
	if l3|h != 0 {
		c = l3
		d = l4
		goto a
	}
	c = l1 & l3
	d = l2 & l4
	goto a
x:
	y = base.B2i32(uint64(l1) < uint64(l3))
	goto y
z:
	l = l3
	goto A
B:
	D = l4
	goto C
D:
	H = l2
	goto E
F:
	aX = b + 96
	bn = base.B2i32(n == 0)
	if n == 0 {
		goto ah
	}
	as = n
ai:
	if n == 0 {
		goto aj
	}
	at = 0
ak:
	aY = base.I32_wrap_i64(base.I64_clz(as) + at)
	z = aY - 15
	if z&64 != 0 {
		goto al
	}
	if z == 0 {
		I = l
		J = n
		goto j
	}
	au = base.I64_extend_i32_u(z)
	I = l << (uint(au) % 64)
	J = n<<(uint(au)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(64-z))%64))
j:
	*(*int64)(unsafe.Add(a, uint32(aX))) = I
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = J
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	s = 16 - aY
	av = a7
	K = a8
	goto G
ah:
	as = l
	goto ai
aj:
	at = 64
	goto ak
al:
	I = 0
	J = l << (uint(base.I64_extend_i32_u(z+-64)) % 64)
	goto j
H:
	o = l1
	goto I
J:
	O = o
	ah = aV
	az = p
	goto P
K:
	aw = o
	goto L
M:
	ax = 64
	goto N
O:
	L = 0
	N = o << (uint(base.I64_extend_i32_u(A+-64)) % 64)
	goto d
Q:
	w = 0
	j = 1
	goto e
R:
	Q = 0
	R = r << (uint(base.I64_extend_i32_u(B+-64)) % 64)
	goto f
S:
	S = int64(uint64(q) >> (uint(base.I64_extend_i32_u(t+-64)) % 64))
	T = 0
	goto g
T:
	V = 0
	if j^E|(w^U) == V {
		c = V
		d = V
		goto a
	}
	u = E - j
	k = U - w - base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(j)))
	if 2251799813685247 < uint64(k) {
		e = u
		f = k
		g = s
		goto b
	}
	a3 = b + 32
	bp = base.B2i32(k == 0)
	if k == 0 {
		goto am
	}
	aD = k
an:
	if k == 0 {
		goto ao
	}
	aE = 0
ap:
	v = base.I32_wrap_i64(base.I64_clz(aD)|aE) - 12
	if v&64 != 0 {
		goto aq
	}
	if v == 0 {
		W = u
		X = k
		goto k
	}
	aF = base.I64_extend_i32_u(v)
	W = u << (uint(aF) % 64)
	X = k<<(uint(aF)%64) | int64(uint64(u)>>(uint(base.I64_extend_i32_u(64-v))%64))
k:
	*(*int64)(unsafe.Add(a, uint32(a3))) = W
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = bg
	f = bf
	g = s - v
	goto b
am:
	aD = u
	goto an
ao:
	aE = 64
	goto ap
aq:
	W = 0
	X = u << (uint(base.I64_extend_i32_u(v+-64)) % 64)
	goto k
U:
	c = 0
	d = aG | 9223090561878065152
	goto a
V:
	ae = e
	af = f
	a6 = g
	goto Y
W:
	aa = 0
	ab = e << (uint(base.I64_extend_i32_u(g+63)) % 64)
	goto h
X:
	ac = int64(uint64(f) >> (uint(base.I64_extend_i32_u(C+-64)) % 64))
	ad = 0
	goto i
ar:
	if ai == 0 {
		c = ag
		d = aL
		goto a
	}
	aN = ag
	aO = aL
	goto aa
Z:
	ag = x + base.I64_extend_i32_u(base.B2i32(4 < uint32(ai)))
	aL = aK + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(x)))
	goto ar
}
