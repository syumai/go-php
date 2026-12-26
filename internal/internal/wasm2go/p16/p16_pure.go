package p16

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p15"
	"unsafe"
)

func Fn306(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bC, c, S, an, ao, bD, ap, aq, ar, bE, as, bF, at, bG, au, bH int32
	var bI, av, bJ, aw, bK, bL, h, d, bM, E, bN, F, bO, ax, G, bP int32
	var T, i, ay, az, aA, aB, U, aC, aD, aE, V, aF, aG, bQ, p, j int32
	var q, bR, aH, aI, aJ, bS, r, bT, bU, bV, bW, bX, aK, bY, e, bZ int32
	var H, b0, I, b1, aL, J, b2, W, k, aM, aN, aO, aP, X, aQ, aR int32
	var aS, Y, aT, aU, b3, s, l, t, b4, aV, aW, aX, b5, u, b6, b7 int32
	var b8, b9, ca, aY, cb, f, cc, K, cd, L, ce, aZ, N, cf, Z, n int32
	var a0, a1, a2, a3, aa, a4, a5, a6, ab, a7, a8, cg, v, o, w, ch int32
	var a9, ba, bb, ci, x, cj, ck, cl, cm, cn, bc, co, cp, bd, cq, y int32
	var cr, cs, ct, cu, cv, be, cw, ac, cx, cy, z, cz, cA, cB, cC, cD int32
	var bf, cE, cF, cG, cH, A, ad, cI, bg, bh, ae, bi, O, P, cJ, bj int32
	var cK, cL, bk, af, bl, ag, B, cM, bm, cN, bn, cO, cP, C, ah, cQ int32
	var bo, bp, ai, bq, Q, R, cR, br, cS, cT, bs, aj, bt, ak, D, cU int32
	var bu, cV, al, bv, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, bw, dc, bx, dd, de, by, df, dg, dh, di, dj, dk int32
	var bz, dl int32
	var dm, g, bA, am, bB float64
	_, _, _, _, _, _, _, _, _, _ = bU, b7, ck, cs, cA, cG, cO, c0, c5, dj
	bC = m.G0
	c = bC - 16
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if S == 0 {
		goto n
	}
	an = 83
	m.StepsLeft = b - 1
	ao = Fn7212(m, S, an)
	a = m.M
	b = m.StepsLeft
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bD == an {
		goto x
	}
	ap = 0
y:
	if ap != 0 {
		goto z
	}
	aq = 115
	m.StepsLeft = b - 1
	ar = Fn7212(m, S, aq)
	a = m.M
	b = m.StepsLeft
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bE == aq {
		goto A
	}
	as = 0
B:
	if as == 0 {
		goto n
	}
z:
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if bF == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	bG = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn5094(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	av = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 775
	*(*int32)(unsafe.Add(a, _consts[2])) = av
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	if aw == 0 {
		h = av
		goto C
	}
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, 11257280)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	h = bL
C:
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	if d == 0 {
		goto i
	}
	if d&3 == 0 {
		i = d
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bM != 0 {
		goto D
	}
	j = d - d
E:
	m.StepsLeft = b - 1
	q = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aI = q + 16
	if j == aH {
		goto F
	}
	base.MemoryCopy(m, aI, d, j)
F:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+j))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	r = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, 8525103, 13, aJ)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bU = Fn5227(m, h, r, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bW&64 != 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = bX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
i:
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e == 0 {
		goto j
	}
	if e&3 == 0 {
		k = e
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bZ != 0 {
		goto G
	}
	l = e - e
H:
	m.StepsLeft = b - 1
	t = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aW = t + 16
	if l == aV {
		goto I
	}
	base.MemoryCopy(m, aW, e, l)
I:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+l))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	u = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, 8519978, 11, aX)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b7 = Fn5227(m, h, u, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if b9&64 != 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	aY = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, u)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
j:
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	if f == 0 {
		goto k
	}
	if f&3 == 0 {
		n = f
		goto e
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cc != 0 {
		goto J
	}
	o = f - f
K:
	m.StepsLeft = b - 1
	w = Fn5415(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	ba = w + 16
	if o == a9 {
		goto L
	}
	base.MemoryCopy(m, ba, f, o)
L:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+o))) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	ci = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	x = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, 8520422, 15, bb)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ck = Fn5227(m, h, x, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cm&64 != 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	bc = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	dm = Fn2807(m)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = dm
	bd = 0
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	y = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, 8522031, 18, bd)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cs = Fn5227(m, h, y, c)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if cu&64 != 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	be = cv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
p:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ac = bd
		goto q
	}
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto M
	}
	if base.F64_lt(g, float64(-2.147483648e+09)) == 0 {
		goto N
	}
M:
	bA = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bA)), g)
	if base.F64_lt(am, float64(0)) != 0 {
		goto O
	}
	bB = am
P:
	ac = base.I32_trunc_sat_f64_u(bB)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	z = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, 8531678, 12, cx)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cA = Fn5227(m, h, z, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if cC&64 != 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	bf = cD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5416(m, z)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
r:
	cF = *(*int32)(unsafe.Add(a, _consts[9]))
	if cF == 0 {
		goto Q
	}
	cG = 11252608
	cH = *(*int32)(unsafe.Add(a, _consts[10]))
	A = *(*int32)(unsafe.Add(a, uint32(cH)+200))
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	cI = *(*int32)(unsafe.Add(a, _consts[12]))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(ad+(cI|bg)<<2)))
	if bh == -1 {
		goto s
	}
	ae = ad + bh
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if bi == A {
		ag = ae
		goto t
	}
	O = ae
	P = bi
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if cJ != bg {
		goto l
	}
	if P == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bj != cK {
		goto l
	}
	m.StepsLeft = b - 1
	cL = Fn7207(m, P+16, A+16, bj)
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		ag = O
		goto t
	}
l:
	bk = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bk == -1 {
		goto s
	}
	af = ad + bk
	bl = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if bl != A {
		O = af
		P = bl
		goto R
	}
	ag = af
t:
	B = ag
S:
	if B == 0 {
		goto b
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if cM != 12 {
		bn = B
		goto T
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+8)))
	if cN == 0 {
		goto b
	}
	bn = bm
T:
	cO = 11252608
	cP = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, uint32(cP)+196))
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	cQ = *(*int32)(unsafe.Add(a, _consts[12]))
	bo = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ah+(cQ|bo)<<2)))
	if bp == -1 {
		goto u
	}
	ai = ah + bp
	bq = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if bq == C {
		ak = ai
		goto v
	}
	Q = ai
	R = bq
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if cR != bo {
		goto m
	}
	if R == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if br != cS {
		goto m
	}
	m.StepsLeft = b - 1
	cT = Fn7207(m, R+16, C+16, br)
	a = m.M
	b = m.StepsLeft
	if cT == 0 {
		ak = Q
		goto v
	}
m:
	bs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bs == -1 {
		goto u
	}
	aj = ah + bs
	bt = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if bt != C {
		Q = aj
		R = bt
		goto U
	}
	ak = aj
v:
	D = ak
V:
	if D == 0 {
		goto b
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if cU != 12 {
		al = D
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+8)))
	if cV == 0 {
		goto b
	}
	al = bu
W:
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	cW = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cW + 1
	cX = *(*int32)(unsafe.Add(a, _consts[2]))
	cY = *(*int32)(unsafe.Add(a, _consts[10]))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+196))
	m.StepsLeft = b - 1
	c0 = Fn5226(m, cX, cZ, al)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[2]))
	c3 = *(*int32)(unsafe.Add(a, _consts[10]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+200))
	m.StepsLeft = b - 1
	c5 = Fn5226(m, c2, c4, bn)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
b:
	dh = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn310(m, dh)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dj = Fn5226(m, 11252608, l0, 11257280)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	dl = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = dl + 1
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
n:
	db = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if db == 0 {
		goto w
	}
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	dc = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = dc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	if bx != 0 {
		goto w
	}
	dd = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn5094(m, dd)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
w:
	m.StepsLeft = b - 1
	by = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 775
	*(*int32)(unsafe.Add(a, _consts[2])) = by
	m.StepsLeft = b - 1
	Fn5206(m, by)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto b
x:
	ap = ao
	goto y
A:
	as = ar
	goto B
a:
	m.StepsLeft = b
	return 0
f:
	j = p - d
	goto E
c:
	ay = i + -5
	az = i + -4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 4
	aB = ay + aA
	U = az + aA
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	aD = -2139062144
	if (16843008-aC|aC)&aD == aD {
		ay = aB
		az = U
		goto X
	}
	aE = aB
	V = U
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 1
	aG = aE + aF
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bQ != 0 {
		aE = aG
		V = V + aF
		goto Y
	}
	p = aG
	goto f
D:
	E = d + 1
	if E&3 == 0 {
		i = E
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bN == 0 {
		p = E
		goto f
	}
	F = d + 2
	if F&3 == 0 {
		i = F
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bO == 0 {
		p = F
		goto f
	}
	ax = 3
	G = d + ax
	if G&ax == 0 {
		i = G
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bP == 0 {
		p = G
		goto f
	}
	T = d + 4
	if T&3 != 0 {
		p = T
		goto f
	}
	i = T
	goto c
g:
	l = s - e
	goto H
d:
	aM = k + -5
	aN = k + -4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 4
	aP = aM + aO
	X = aN + aO
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	aR = -2139062144
	if (16843008-aQ|aQ)&aR == aR {
		aM = aP
		aN = X
		goto Z
	}
	aS = aP
	Y = X
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = 1
	aU = aS + aT
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if b3 != 0 {
		aS = aU
		Y = Y + aT
		goto aa
	}
	s = aU
	goto g
G:
	H = e + 1
	if H&3 == 0 {
		k = H
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if b0 == 0 {
		s = H
		goto g
	}
	I = e + 2
	if I&3 == 0 {
		k = I
		goto d
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if b1 == 0 {
		s = I
		goto g
	}
	aL = 3
	J = e + aL
	if J&aL == 0 {
		k = J
		goto d
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b2 == 0 {
		s = J
		goto g
	}
	W = e + 4
	if W&3 != 0 {
		s = W
		goto g
	}
	k = W
	goto d
h:
	o = v - f
	goto K
e:
	a0 = n + -5
	a1 = n + -4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 4
	a3 = a0 + a2
	aa = a1 + a2
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a5 = -2139062144
	if (16843008-a4|a4)&a5 == a5 {
		a0 = a3
		a1 = aa
		goto ab
	}
	a6 = a3
	ab = aa
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 1
	a8 = a6 + a7
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cg != 0 {
		a6 = a8
		ab = ab + a7
		goto ac
	}
	v = a8
	goto h
J:
	K = f + 1
	if K&3 == 0 {
		n = K
		goto e
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cd == 0 {
		v = K
		goto h
	}
	L = f + 2
	if L&3 == 0 {
		n = L
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ce == 0 {
		v = L
		goto h
	}
	aZ = 3
	N = f + aZ
	if N&aZ == 0 {
		n = N
		goto e
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cf == 0 {
		v = N
		goto h
	}
	Z = f + 4
	if Z&3 != 0 {
		v = Z
		goto h
	}
	n = Z
	goto e
N:
	ac = base.I32_trunc_sat_f64_s(g)
	goto q
O:
	bB = base.F64_add(base.F64_ceil(am), bA)
	goto P
Q:
	c7 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if c7 != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8475970, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Fn300(m, c9, 11257280)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
s:
	B = 0
	goto S
u:
	D = 0
	goto V
}
func Fn343(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, c, bf, ap, bg, T, n, U, o, V, bh, aq, G, W, bi, bj int32
	var H, X, bk, bl, I, ar, Y, e, as, at, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, au, bv, bw, bx, Z, av, aw, by, ax, i, aa, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, p, bJ, bK, ay, bL, bM, k, az int32
	var bN, aA, bO, w, bP, d, aB, l, x, aC, ab, ac, bQ, aD, bR, aE int32
	var bS, bT, bU, J, aF, bV, aG, bW, q, aH, y, bX, K, ad, bY, bZ int32
	var L, ae, b0, b1, aI, af, aJ, b2, b3, b4, f, b5, aK, b6, b7, b8 int32
	var b9, ca, z, cb, cc, ag, cd, aL, ce, A, cf, cg, ch, ah, ci, cj int32
	var ck, g, cl, N, cm, O, cn, aM, P, co, ai, r, aN, aO, aP, aQ int32
	var aj, aR, aS, aT, ak, aU, aV, cp, B, s, C, cq, aW, aX, cr, j int32
	var cs, D, ct, cu, aY, cv, aZ, cw, a0, cx, a1, al, cy, t, cz, cA int32
	var cB, h, cC, Q, cD, R, cE, a2, S, cF, am, u, a3, a4, a5, a6 int32
	var an, a7, a8, a9, ao, ba, bb, cG, E, v, F, cH, bc, bd, cI, cJ int32
	var cK, cL, cM, cN int32
	var cO, cP, cQ int64
	_, _, _, _ = bt, bF, cj, cA
	be = m.G0
	c = be - 32
	m.G0 = c
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if bf != 0 {
		goto g
	}
	ap = l0 + 128
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if bg != 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	U = *(*int32)(unsafe.Add(a, uint32(n)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if uint32(o) < uint32(U) {
		goto A
	}
	V = o
B:
	bh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aq = bh & 4
	if aq == 0 {
		goto C
	}
	G = o
	W = o<<4 | 8
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == G {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+W))))
	if bj != 0 {
		I = G
		goto o
	}
	G = G + 1
	W = W + 16
	goto D
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cL != 0 {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, _consts[15]))
	if cM != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn346(m, l0)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto y
E:
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 262
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 6
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if cz != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	cA = Fn4906(m, t, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h&3 == 0 {
		u = h
		goto c
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cC != 0 {
		goto G
	}
	v = h - h
H:
	m.StepsLeft = b - 1
	F = Fn5415(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = v
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	bd = F + 16
	if v == bc {
		goto I
	}
	base.MemoryCopy(m, bd, h, v)
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = F
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+v))) = uint8(cI)
	goto b
q:
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cy + 1
	goto h
l:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if ci != 0 {
		j = ah
		goto J
	}
	m.StepsLeft = b - 1
	cj = Fn4906(m, ah, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g&3 == 0 {
		r = g
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cl != 0 {
		goto K
	}
	s = g - g
L:
	m.StepsLeft = b - 1
	C = Fn5415(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = s
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	aX = C + 16
	if s == aW {
		goto M
	}
	base.MemoryCopy(m, aX, g, s)
M:
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+s))) = uint8(cr)
	j = C
J:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	D = Fn3563(m, cs, T, j, 1, ap)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j == cu {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aY&64 != 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = cv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto i
	}
	if aY&128 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn7239(m, j)
	a = m.M
	b = m.StepsLeft
i:
	if D == 11252440 {
		goto b
	}
	if D == ap {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cx
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = a0
	if a1&65280 == 0 {
		goto h
	}
	al = a0
	goto q
z:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if bO != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(bP)+24))
	aB = *(*int32)(unsafe.Add(a, _consts[16]))
	l = aB + w*12
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x == d {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aC == w {
		J = x
		goto s
	}
	ab = aC
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == w {
		goto P
	}
	ac = aB + ab*12
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bQ != d {
		goto Q
	}
	if 4294967293 < uint32(x+-1) {
		goto t
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+10)))
	if aD == 255 {
		goto t
	}
	bR = aD + -1
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(bR)
t:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aE == 255 {
		goto R
	}
	bS = aE + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bS)
R:
	cP = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cP
	m.StepsLeft = b - 1
	Fn5219(m, w)
	a = m.M
	b = m.StepsLeft
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aJ) < uint32(b2) {
		goto S
	}
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(b3)
	goto b
T:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = T + bx
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if av != 12 {
		ax = av
		i = Z
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	ax = by
	i = aw
U:
	aa = ax & 255
	if aa == 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bz != 0 {
		goto V
	}
	if aa != 10 {
		k = i
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	k = bA + 8
j:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = az
	if aA&65280 == 0 {
		goto h
	}
	al = az
	goto q
m:
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if as == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		goto W
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bm&2 != 0 {
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bn != 0 {
		goto u
	}
	goto l
A:
	V = U
	goto B
k:
	Y = 0
	goto m
o:
	if uint32(U) <= uint32(I) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aq == 0 {
		goto X
	}
	Y = ar + I<<4
	goto m
C:
	H = o
	X = o*24 + 8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == H {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+X))))
	if bl != 0 {
		I = H
		goto o
	}
	H = H + 1
	X = X + 24
	goto Y
X:
	Y = ar + I*24
	goto m
u:
	bq = *(*int32)(unsafe.Add(a, uint32(T)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	bt = Fn4906(m, bs, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	au = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br + au
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bv
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8428099, c+au)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
W:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bo != 1 {
		goto l
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(at)+5)))
	if bp&16 != 0 {
		goto l
	}
	goto u
a:
	m.StepsLeft = b
	return
V:
	if aa == 10 {
		k = i
		goto j
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bB&128 == 0 {
		goto Z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	bF = Fn4906(m, bE, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bD + 16
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bH
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427917, c)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
Z:
	m.StepsLeft = b - 1
	p = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 111669149697
	cO = *(*int64)(unsafe.Add(a, uint32(i)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	bL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bL&33554431 == ay {
		k = i
		goto j
	}
	m.StepsLeft = b - 1
	Fn3630(m, p+24, e)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	k = i
	goto j
S:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = b4 + aJ*24
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if b5 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aK == 0 {
		goto aa
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	b7 = Fn3124(m, b6, aK, 1)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto b
	}
aa:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if b9 != 1 {
		goto v
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ca == 10 {
		goto v
	}
	m.StepsLeft = b - 1
	z = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = 111669149697
	cQ = *(*int64)(unsafe.Add(a, uint32(f)))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cc
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = z
v:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cd
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ag
	if aL&65280 == 0 {
		goto ab
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce + 1
ab:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if A == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = A
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cf&64 != 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cg + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 262
	goto b
s:
	if 4294967293 < uint32(J+-1) {
		goto w
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+10)))
	if aF == 255 {
		goto w
	}
	bV = aF + -1
	*(*uint8)(unsafe.Add(a, uint32(J)+10)) = uint8(bV)
w:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aG == 255 {
		goto ad
	}
	bW = aG + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bW)
ad:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aH) < uint32(q) {
		goto ae
	}
	y = aH
af:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bX&4 == 0 {
		goto ag
	}
	K = q
	ad = q<<4 | 8
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == K {
		af = y
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+ad))))
	if bZ != 0 {
		aI = K
		goto x
	}
	K = K + 1
	ad = ad + 16
	goto ah
P:
	m.StepsLeft = b - 1
	Fn5219(m, w)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	J = bU
	goto s
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ab = bT
	goto O
ae:
	y = q
	goto af
n:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = af
	goto r
x:
	af = aI
	goto n
ag:
	L = q
	ae = q*24 + 8
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == L {
		af = y
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+ae))))
	if b1 != 0 {
		aI = L
		goto x
	}
	L = L + 1
	ae = ae + 24
	goto ai
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = ch
	goto b
e:
	s = B - g
	goto L
d:
	aN = r + -5
	aO = r + -4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 4
	aQ = aN + aP
	aj = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = aj
		goto aj
	}
	aT = aQ
	ak = aj
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 1
	aV = aT + aU
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cp != 0 {
		aT = aV
		ak = ak + aU
		goto ak
	}
	B = aV
	goto e
K:
	N = g + 1
	if N&3 == 0 {
		r = N
		goto d
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cm == 0 {
		B = N
		goto e
	}
	O = g + 2
	if O&3 == 0 {
		r = O
		goto d
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cn == 0 {
		B = O
		goto e
	}
	aM = 3
	P = g + aM
	if P&aM == 0 {
		r = P
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if co == 0 {
		B = P
		goto e
	}
	ai = g + 4
	if ai&3 != 0 {
		B = ai
		goto e
	}
	r = ai
	goto d
N:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto i
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = t
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cJ&64 == 0 {
		goto E
	}
	goto p
f:
	v = E - h
	goto H
c:
	a3 = u + -5
	a4 = u + -4
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 4
	a6 = a3 + a5
	an = a4 + a5
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	a8 = -2139062144
	if (16843008-a7|a7)&a8 == a8 {
		a3 = a6
		a4 = an
		goto al
	}
	a9 = a6
	ao = an
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 1
	bb = a9 + ba
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if cG != 0 {
		a9 = bb
		ao = ao + ba
		goto am
	}
	E = bb
	goto f
G:
	Q = h + 1
	if Q&3 == 0 {
		u = Q
		goto c
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cD == 0 {
		E = Q
		goto f
	}
	R = h + 2
	if R&3 == 0 {
		u = R
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cE == 0 {
		E = R
		goto f
	}
	a2 = 3
	S = h + a2
	if S&a2 == 0 {
		u = S
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cF == 0 {
		E = S
		goto f
	}
	am = h + 4
	if am&3 != 0 {
		E = am
		goto f
	}
	u = am
	goto c
}
func Fn993(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, P, b, Q, R, S, v, T, U, V, h, W, X, Y, e, w int32
	var Z, x, i, j, f, y, g, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, z, aC, aD, aE, aF, aG, A, aH, aI, aJ, B, aK, aL int32
	var aM, aN, aO, aP, d, k, C, l, aQ, n, aR, D, aS, E, o, F int32
	var aT, p, aU, q, aV, aW, G, r, s, H, I, J, K, aX, aY, aZ int32
	var t, a0, L, a1, u, a2, N int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	O = 0
	P = m.G0
	b = P - 352
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 300
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 292
	if R == 8 {
		goto g
	}
	v = O
h:
	m.StepsLeft = c - 1
	T = Fn3463(m, Q, v, 8426456, b+272)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+300))
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+-8))))
	if W != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = c - 1
	Fn908(m, X)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	m.G0 = b + 352
	m.StepsLeft = c
	return
g:
	v = l0 + 16
	goto h
a:
	m.StepsLeft = c
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 0
	if w == 0 {
		goto j
	}
	x = 0
	i = w
	j = Z
	f = x
	y = x
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i == 0 {
		goto l
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if y == 0 {
		goto m
	}
	switch g + -97 {
	case 0:
		goto n
	case 1, 2, 4, 6, 9, 10, 11, 13, 14, 15, 16:
		goto c
	case 3:
		goto o
	case 5:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 12:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	default:
	}
	switch g + -68 {
	case 0:
		goto v
	case 1, 3, 6, 7, 8, 10, 11, 12, 13:
		goto c
	case 2:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 9:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	default:
	}
	if g == 37 {
		goto C
	}
	if g == 121 {
		goto D
	}
	if g != 89 {
		goto c
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(a3)
	m.StepsLeft = c - 1
	aa = Fn534(m, b+304, 33, 8512577, b)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if k == 0 {
		n = d
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = C + d
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(l) < uint32(aQ) {
		E = k
		o = l
		F = C
		goto F
	}
	n = l
E:
	m.StepsLeft = c - 1
	Fn5447(m, b+344, n)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+344))
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = D
	o = n
	F = aS
F:
	if d == 0 {
		s = o
		goto e
	}
	base.MemoryCopy(m, E+F+16, b+304, d)
	s = o
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = s
	I = H
	J = 0
G:
	i = i + -1
	j = j + 1
	f = I
	y = J
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a2&64 != 0 {
		goto H
	}
	N = 262
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	goto d
j:
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
	u = a1
	goto f
l:
	K = 0
	if f == K {
		t = K
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aX)+16)) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	t = aZ
J:
	a0 = *(*int32)(unsafe.Add(a, _consts[18]))
	if t != 0 {
		goto K
	}
	L = a0
L:
	u = L
	goto f
m:
	if g == 37 {
		I = f
		J = 1
		goto G
	}
	if f != 0 {
		goto M
	}
	q = 1
N:
	m.StepsLeft = c - 1
	Fn5447(m, b+344, q)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+344))
	G = aW
	r = q
O:
	*(*uint8)(unsafe.Add(a, uint32(G+r+15))) = uint8(g)
	s = r
	goto e
c:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+306)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+305)) = uint8(g)
	aP = 37
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(aP)
	d = 2
	goto b
C:
	m.StepsLeft = c - 1
	aM = Fn534(m, b+304, 33, 8564929, 0)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aM
	goto b
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aJ != 0 {
		goto P
	}
	B = 43
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = B
	m.StepsLeft = c - 1
	aK = Fn534(m, b+304, 33, 8515519, b+256)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = aK
	goto b
t:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aG != 0 {
		goto R
	}
	A = 8581403
S:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = A
	m.StepsLeft = c - 1
	aH = Fn534(m, b+304, 33, 8435481, b+240)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = aH
	goto b
n:
	z = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if z == -9999999 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = z
	m.StepsLeft = c - 1
	aC = Fn534(m, b+304, 33, 8513758, b+224)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
	goto b
p:
	bg = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(bg)
	m.StepsLeft = c - 1
	aA = Fn534(m, b+304, 33, 8513758, b+208)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	goto b
w:
	bf = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(bf)
	m.StepsLeft = c - 1
	ay = Fn534(m, b+304, 33, 8512433, b+192)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ay
	goto b
u:
	be = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(be)
	m.StepsLeft = c - 1
	aw = Fn534(m, b+304, 33, 8513758, b+176)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = aw
	goto b
B:
	bd = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*uint32)(unsafe.Add(a, uint32(b)+160)) = uint32(bd)
	m.StepsLeft = c - 1
	au = Fn534(m, b+304, 33, 8512577, b+160)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = au
	goto b
r:
	bc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+144)) = uint32(bc)
	m.StepsLeft = c - 1
	as = Fn534(m, b+304, 33, 8513758, b+144)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	goto b
y:
	bb = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(bb)
	m.StepsLeft = c - 1
	aq = Fn534(m, b+304, 33, 8512577, b+128)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
	goto b
q:
	ba = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(ba)
	m.StepsLeft = c - 1
	ao = Fn534(m, b+304, 33, 8513758, b+112)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = ao
	goto b
x:
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(a9)
	m.StepsLeft = c - 1
	am = Fn534(m, b+304, 33, 8512577, b+96)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = am
	goto b
o:
	a8 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(a8)
	m.StepsLeft = c - 1
	ak = Fn534(m, b+304, 33, 8513758, b+80)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
	goto b
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(a7)
	m.StepsLeft = c - 1
	ai = Fn534(m, b+304, 33, 8512577, b+64)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = ai
	goto b
s:
	a6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(a6)
	m.StepsLeft = c - 1
	ag = Fn534(m, b+304, 33, 8513758, b+48)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = ag
	goto b
z:
	a5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(a5)
	m.StepsLeft = c - 1
	ae = Fn534(m, b+304, 33, 8512577, b+32)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
	goto b
D:
	a4 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(a4)
	m.StepsLeft = c - 1
	ac = Fn534(m, b+304, 33, 8513758, b+16)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
	goto b
T:
	m.StepsLeft = c - 1
	aE = Fn534(m, b+304, 33, 8560587, 0)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aE
	goto b
R:
	A = 8558088
	goto S
P:
	B = 45
	goto Q
M:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = aT + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(p) < uint32(aU) {
		G = f
		r = p
		goto O
	}
	q = p
	goto N
K:
	L = t
	goto L
H:
	N = 6
	goto I
}
func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, H, e, I, ar, q, r, as, at, J, au, av, s, K, t int32
	var aw, ax, L, ay, az, N, u, aA, O, P, aB, aC, Q, v, aD, R int32
	var S, aE, aF, g, T, w, aG, U, V, aH, aI, j, W, X, x, aJ int32
	var Y, Z, aK, aL, k, l, n, y, z, A, aM, aa, ab, ac, aN, aO int32
	var aP, aQ, aR, ad, aS, d, aT, aU, h, aV, aW, aX, B, aY, aZ, a0 int32
	var a1, a2, a3, ae, af, ag, ah, a4, a5, o, p, ai, aj, C, D, E int32
	var F, a6 int32
	var a7, ak, a8, al, a9, am, ba, an, bb, bc, bd, be, ao, bf, bg, bh float64
	var bi, bj, i, ap, f float64
	var bk, bl, bm, bn, G, bo, bp int64
	_ = aZ
	aq = m.G0
	c = aq - 96
	m.G0 = c
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = -7
	if uint32(I) < uint32(e+I) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3420(m, 1, 6)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = 0
	C = q
	D = H
	E = q
	F = q
d:
	m.StepsLeft = b - 1
	Fn3421(m, D, E, 0, C, F)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
m:
	r = l0 + 48
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as != 4 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = at
o:
	s = 1
	if e != s {
		goto p
	}
	K = 1
	y = K
	z = s
	A = K
e:
	m.StepsLeft = b - 1
	bb = Fn183(m, 8491557, 21, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bb
	aa = y
	ab = z
	ac = A
q:
	if aa == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bc = Fn183(m, 8491579, 22, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = bc
r:
	if ac == 0 {
		goto s
	}
	if l2 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bd = Fn183(m, 8469140, 18, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ao = bd
u:
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ao
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(aQ) < 3 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8531988, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	C = 0
	D = 9
	E = ai
	F = aj
	goto d
n:
	J = 1
	m.StepsLeft = b - 1
	au = Fn3446(m, r, c+20, J)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		ai = J
		aj = r
		goto f
	}
	goto o
c:
	C = 21
	D = 9
	E = o
	F = p
	goto d
p:
	t = l0 + 64
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw != 4 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
x:
	N = 1
	if uint32(e) < 3 {
		y = N
		z = s
		A = N
		goto e
	}
	u = l0 + 80
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aA + -1 {
	case 0:
		ak = float64(0)
		O = 1
		goto g
	default:
	case 4:
		goto y
	}
	P = 3
	m.StepsLeft = b - 1
	aB = Fn3449(m, u, c+88, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		o = P
		p = u
		goto c
	}
	Q = 0
z:
	if e != 3 {
		goto A
	}
	T = 1
B:
	W = T
	X = 1
C:
	k = W
	l = 1
	n = X
h:
	if Q == 0 {
		aa = k
		ab = l
		ac = n
		goto q
	}
	y = k
	z = l
	A = n
	goto e
w:
	L = 2
	m.StepsLeft = b - 1
	ay = Fn3446(m, t, c+16, L)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		ai = L
		aj = t
		goto f
	}
	goto x
g:
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = ak
	Q = O
	goto z
y:
	a7 = *(*float64)(unsafe.Add(a, uint32(u)))
	ak = a7
	O = 0
	goto g
D:
	x = l0 + 128
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch aJ + -1 {
	case 0:
		Y = 1
		an = float64(0)
		goto i
	default:
	case 4:
		goto E
	}
	Z = 6
	m.StepsLeft = b - 1
	aK = Fn3449(m, x, c+64, Z)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		o = Z
		p = x
		goto c
	}
	k = g
	l = 0
	n = j
	goto h
F:
	w = l0 + 112
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aG + -1 {
	case 0:
		U = 1
		am = float64(0)
		goto j
	default:
	case 4:
		goto G
	}
	V = 5
	m.StepsLeft = b - 1
	aH = Fn3449(m, w, c+72, V)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		o = V
		p = w
		goto c
	}
	j = 0
H:
	if e == 6 {
		goto D
	}
	W = g
	X = j
	goto C
A:
	v = l0 + 96
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aD + -1 {
	case 0:
		R = 1
		al = float64(0)
		goto k
	default:
	case 4:
		goto I
	}
	S = 4
	m.StepsLeft = b - 1
	aE = Fn3449(m, v, c+80, S)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		o = S
		p = v
		goto c
	}
	g = 0
J:
	if 5 <= uint32(e) {
		goto F
	}
	T = g
	goto B
k:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = al
	g = R
	goto J
I:
	a8 = *(*float64)(unsafe.Add(a, uint32(v)))
	R = 0
	al = a8
	goto k
j:
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = am
	j = U
	goto H
G:
	a9 = *(*float64)(unsafe.Add(a, uint32(w)))
	U = 0
	am = a9
	goto j
i:
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = an
	k = g
	l = Y
	n = j
	goto h
E:
	ba = *(*float64)(unsafe.Add(a, uint32(x)))
	Y = 0
	an = ba
	goto i
t:
	m.StepsLeft = b - 1
	be = Fn183(m, 8469159, 19, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ao = be
	goto u
v:
	bk = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if 9218868437227405311 < bk&9223372036854775807 {
		goto K
	}
	bl = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if bl&9223372036854775807 < 9218868437227405312 {
		goto L
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
L:
	bf = *(*float64)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	ad = Fn873(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn643(m)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ad
	if ab == 0 {
		goto M
	}
	aU = m.G0
	h = aU - 16
	m.G0 = h
	aV = *(*int32)(unsafe.Add(a, uint32(d)+216))
	switch aV + -1 {
	case 0, 1:
		goto N
	case 2:
		goto O
	default:
		G = 0
	}
l:
	m.G0 = h + 16
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_div(base.F64_convert_i64_s(G), float64(3600))
M:
	bo = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	m.StepsLeft = b - 1
	Fn608(m, d, bo)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(c)+80))
	bh = *(*float64)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	a1 = Fn827(m, d, bg, bh, base.F64_sub(float64(90), bf), 1, c+56, c+48, c+40, c+32, c+24)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn644(m, d)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a1 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
O:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	bm = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	aZ = Fn635(m, bm, aY, h+12, B, B)
	a = m.M
	b = m.StepsLeft
	bn = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	G = bn
	goto l
N:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+56))
	G = base.I64_extend_i32_s(aW*3600 + aX)
	goto l
P:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if l2 != 0 {
		goto R
	}
	af = c + 40
S:
	bp = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(bp)
	goto b
Q:
	if l2 != 0 {
		goto T
	}
	ag = c + 56
U:
	bi = *(*float64)(unsafe.Add(a, uint32(ag)))
	bj = *(*float64)(unsafe.Add(a, uint32(c)+64))
	i = base.F64_add(bi, bj)
	if base.F64_gt(i, float64(24)) != 0 {
		goto V
	}
	if base.F64_lt(i, float64(0)) == 0 {
		f = i
		goto W
	}
V:
	ap = float64(24)
	f = base.F64_sub(i, base.F64_mul(base.F64_floor(base.F64_div(i, ap)), ap))
W:
	if base.F64_le(f, float64(24)) == 0 {
		goto X
	}
	if base.F64_ge(f, float64(0)) != 0 {
		goto Y
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
R:
	af = c + 32
	goto S
T:
	ag = c + 48
	goto U
Y:
	switch ae + -1 {
	case 0:
		goto Z
	case 1:
	default:
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = f
	goto b
Z:
	ah = base.I32_trunc_sat_f64_s(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(f, base.F64_convert_i32_s(ah)), float64(60)))
	m.StepsLeft = b - 1
	a4 = Fn5314(m, 0, 8512572, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4
	goto b
}
func Fn1011(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, c, aC, C, aD, p, q, aE, aF, D, aG, aH, r, aI, E, aJ int32
	var aK, s, aL, F, aM, aN, G, H, I, J, K, L, N, O, P, aO int32
	var aP, aQ, Q, aR, e, aS, aT, d, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, f, R, S, T, a3, g, U, V, W, a4, h, X, Y, Z, a5 int32
	var a6, a7, a8, a9, ba, bb, i, aa, ab, ac, bc, j, ad, ae, af, bd int32
	var be, bf, bg, bh, bi, bj, k, ag, ah, ai, bk, l, aj, ak, al, bl int32
	var bm, bn, bo, bp, bq, br, n, am, an, ao, bs, o, ap, aq, ar, bt int32
	var bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF float64
	var bG, bH, bI, t, bJ, as, u, bK, at, v, bL, au, w, bM, av, x int64
	var bN, aw, y, bO, ax, z, bP, ay, A, bQ, az, B, bR, aA int64
	aB = m.G0
	c = aB - 64
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aC == 3 {
		goto s
	}
	C = 3
	m.StepsLeft = b - 1
	Fn3420(m, C, C)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = 0
	L = 1
	N = p
	O = p
	P = p
t:
	m.StepsLeft = b - 1
	Fn3421(m, L, O, 0, N, P)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
c:
	bG = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if bG&9223372036854775807 < 9218868437227405312 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8480497, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
s:
	q = l0 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aE != 4 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aF
w:
	r = l0 + 64
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aI != 5 {
		goto x
	}
	bw = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bw
y:
	s = l0 + 80
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aL != 5 {
		goto z
	}
	bx = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bx
	goto c
a:
	m.StepsLeft = b
	return
d:
	L = 9
	N = I
	O = J
	P = K
	goto t
v:
	D = 1
	m.StepsLeft = b - 1
	aG = Fn3446(m, q, c+60, D)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto w
	}
	I = 0
	J = D
	K = q
	goto d
e:
	I = 20
	J = G
	K = H
	goto d
x:
	E = 2
	m.StepsLeft = b - 1
	aJ = Fn3449(m, r, c+48, E)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		G = E
		H = r
		goto e
	}
	goto y
z:
	F = 3
	m.StepsLeft = b - 1
	aM = Fn3449(m, s, c+40, F)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto c
	}
	G = F
	H = s
	goto e
u:
	bH = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if bH&9223372036854775807 < 9218868437227405312 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8480497, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
A:
	m.StepsLeft = b - 1
	Q = Fn873(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn643(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = Q
	bI = int64(*(*int32)(unsafe.Add(a, uint32(c)+60)))
	m.StepsLeft = b - 1
	Fn608(m, e, bI)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn643(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV
	by = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bz = *(*float64)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	aX = Fn827(m, e, by, bz, float64(-0.5833333333333334), 1, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	switch aX + 1 {
	case 0:
		goto B
	default:
	case 2:
		goto C
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = t
	f = c + 12
	if 18446744069414584319 < uint64(t+-2147483648) {
		goto D
	}
	R = 0
	if f == R {
		S = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	T = 0
E:
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8481820, 7, T)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = u
	g = c + 12
	if 18446744069414584319 < uint64(u+-2147483648) {
		goto F
	}
	U = 0
	if g == U {
		V = U
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	W = 0
G:
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8407102, 6, W)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
h:
	v = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = v
	h = c + 12
	if 18446744069414584319 < uint64(v+-2147483648) {
		goto H
	}
	X = 0
	if h == X {
		Y = X
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	Z = 0
I:
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8405935, 7, Z)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bB = *(*float64)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	a6 = Fn827(m, e, bA, bB, float64(-6), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	switch a6 + 1 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	w = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = w
	i = c + 12
	if 18446744069414584319 < uint64(w+-2147483648) {
		goto L
	}
	aa = 0
	if i == aa {
		ab = aa
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ac = 0
M:
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8456297, 20, ac)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = x
	j = c + 12
	if 18446744069414584319 < uint64(x+-2147483648) {
		goto N
	}
	ad = 0
	if j == ad {
		ae = ad
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	af = 0
O:
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8498271, 18, af)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
l:
	bC = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bD = *(*float64)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	be = Fn827(m, e, bC, bD, float64(-12), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	switch be + 1 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = y
	k = c + 12
	if 18446744069414584319 < uint64(y+-2147483648) {
		goto R
	}
	ag = 0
	if k == ag {
		ah = ag
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	ai = 0
S:
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8456318, 23, ai)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = z
	l = c + 12
	if 18446744069414584319 < uint64(z+-2147483648) {
		goto T
	}
	aj = 0
	if l == aj {
		ak = aj
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	al = 0
U:
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8498290, 21, al)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
o:
	bE = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bF = *(*float64)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	bm = Fn827(m, e, bE, bF, float64(-18), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	switch bm + 1 {
	case 0:
		goto V
	default:
	case 2:
		goto W
	}
	A = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = A
	n = c + 12
	if 18446744069414584319 < uint64(A+-2147483648) {
		goto X
	}
	am = 0
	if n == am {
		an = am
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	ao = 0
Y:
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8456342, 27, ao)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = B
	o = c + 12
	if 18446744069414584319 < uint64(B+-2147483648) {
		goto Z
	}
	ap = 0
	if o == ap {
		aq = ap
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ar = 0
aa:
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8498312, 25, ar)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
r:
	m.StepsLeft = b - 1
	Fn644(m, e)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn644(m, d)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8481820, 7, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8407102, 6, 1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto h
B:
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8481820, 7, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8407102, 6, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto h
f:
	T = S
	goto E
D:
	if f == 0 {
		as = t
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+176))
	as = bJ
ab:
	S = base.I32_wrap_i64(as)
	goto f
g:
	W = V
	goto G
F:
	if g == 0 {
		at = u
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bK = *(*int64)(unsafe.Add(a, uint32(d)+176))
	at = bK
ac:
	V = base.I32_wrap_i64(at)
	goto g
i:
	Z = Y
	goto I
H:
	if h == 0 {
		au = v
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bL = *(*int64)(unsafe.Add(a, uint32(d)+176))
	au = bL
ad:
	Y = base.I32_wrap_i64(au)
	goto i
K:
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8456297, 20, 1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8498271, 18, 1)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto l
J:
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8456297, 20, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8498271, 18, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto l
j:
	ac = ab
	goto M
L:
	if i == 0 {
		av = w
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	bM = *(*int64)(unsafe.Add(a, uint32(d)+176))
	av = bM
ae:
	ab = base.I32_wrap_i64(av)
	goto j
k:
	af = ae
	goto O
N:
	if j == 0 {
		aw = x
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	bN = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aw = bN
af:
	ae = base.I32_wrap_i64(aw)
	goto k
Q:
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8456318, 23, 1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8498290, 21, 1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto o
P:
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8456318, 23, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8498290, 21, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto o
m:
	ai = ah
	goto S
R:
	if k == 0 {
		ax = y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	bO = *(*int64)(unsafe.Add(a, uint32(d)+176))
	ax = bO
ag:
	ah = base.I32_wrap_i64(ax)
	goto m
n:
	al = ak
	goto U
T:
	if l == 0 {
		ay = z
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bP = *(*int64)(unsafe.Add(a, uint32(d)+176))
	ay = bP
ah:
	ak = base.I32_wrap_i64(ay)
	goto n
W:
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8456342, 27, 1)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8498312, 25, 1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto r
V:
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8456342, 27, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8498312, 25, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto r
p:
	ao = an
	goto Y
X:
	if n == 0 {
		az = A
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+176))
	az = bQ
ai:
	an = base.I32_wrap_i64(az)
	goto p
q:
	ar = aq
	goto aa
Z:
	if o == 0 {
		aA = B
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	bR = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aA = bR
aj:
	aq = base.I32_wrap_i64(aA)
	goto q
}
func Fn1059(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, q, n, G, H, aw, I, A, ax, J, K, ay, az, aA, L, h int32
	var aB, aC, r, aD, aE, N, aF, i, d, aG, O, aH, aI, aJ, aK, P int32
	var aL, aM, aN, Q, aO, aP, aQ, s, aR, aS, R, aT, j, e, aU, S int32
	var aV, aW, aX, aY, aZ, T, a0, a1, a2, U, a3, a4, a5, t, a6, a7 int32
	var V, a8, k, f, a9, W, ba, bb, bc, bd, X, be, bf, bg, Y, bh int32
	var bi, bj, bk, Z, bl, B, bm, bn, c, bo, x, bp, y, bq, aa, z int32
	var br, C, o, ab, ac, ad, ae, D, af, ag, ah, E, ai, aj, bs, u int32
	var p, v, bt, ak, al, bu, bv, bw, bx, by, am, bz, F, bA, bB, bC int32
	var w, bD, bE, an, bF, l, g, bG, ao, bH, bI, bJ, bK, ap, bL, bM int32
	var bN, aq, bO, bP, ar, as, at, au, bQ int32
	var bR, bS, bT, bU, bV, bW, bX int64
	_, _, _, _ = aH, aW, ba, bH
	av = m.G0
	q = av - 16
	m.G0 = q
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = -3
	if uint32(G) < uint32(n+G) {
		goto r
	}
	H = 1
	m.StepsLeft = b - 1
	Fn3420(m, H, 2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 0
	ar = H
	as = I
	at = I
s:
	au = 0
	m.StepsLeft = b - 1
	Fn3421(m, ar, as, au, au, at)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
b:
	m.G0 = q + 16
	m.StepsLeft = b
	return
r:
	A = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax != 4 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = J
	L = J
u:
	h = l0 + 64
	switch L + -1 {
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
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8405181, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
t:
	K = 1
	m.StepsLeft = b - 1
	ay = Fn3446(m, A, q+12, K)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		ar = 9
		as = K
		at = A
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	L = aA
	goto u
z:
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if n != 2 {
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bC != 6 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bD&64 != 0 {
		l = w
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	l = w
j:
	m.StepsLeft = b - 1
	g = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ao)
	bW = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bX
	m.StepsLeft = b - 1
	bH = Fn179(m, g, l, 1, 64, ao)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bJ&64 != 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
k:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bM&64 != 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = bB
	goto b
w:
	bi = 0
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if bj == bi {
		goto B
	}
	bk = 0
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	bl = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bl
	B = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if Z&65280 == bk {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bm + 1
f:
	if n != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, 11165576)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bw != 1 {
		goto C
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = bx
	goto b
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if n != 2 {
		goto g
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a5 != 6 {
		goto D
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a6&64 != 0 {
		k = t
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a7 + 1
	k = t
l:
	m.StepsLeft = b - 1
	f = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+30)) = uint8(W)
	bU = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(f)+22)) = bV
	m.StepsLeft = b - 1
	ba = Fn179(m, f, k, 1, 64, W)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bc&64 != 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	X = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
m:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bf&64 != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4
	goto b
x:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if n != 2 {
		goto h
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aQ != 6 {
		goto E
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aR&64 != 0 {
		j = s
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aS + 1
	j = s
n:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(S)
	bT = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bT
	aV = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = aV
	m.StepsLeft = b - 1
	aW = Fn179(m, e, j, 1, 64, S)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aY&64 != 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	T = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
o:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if a1&64 != 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	U = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	goto b
v:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if n != 2 {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aC != 6 {
		goto F
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aD&64 != 0 {
		i = r
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	i = r
p:
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(O)
	bR = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(d)+21)) = bS
	m.StepsLeft = b - 1
	aH = Fn179(m, d, i, 1, 64, O)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aJ&64 != 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	P = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aM&64 != 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	goto b
F:
	m.StepsLeft = b - 1
	N = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	i = N
	goto p
E:
	m.StepsLeft = b - 1
	R = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	j = R
	goto n
D:
	m.StepsLeft = b - 1
	V = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	k = V
	goto l
B:
	bn = 0
	c = *(*int32)(unsafe.Add(a, _consts[34]))
	if c == bn {
		goto G
	}
	if c&3 == 0 {
		o = c
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bo != 0 {
		goto H
	}
	p = c - c
I:
	m.StepsLeft = b - 1
	v = Fn5415(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	al = v + 16
	if p == ak {
		goto J
	}
	base.MemoryCopy(m, al, c, p)
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(al+p))) = uint8(bu)
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto f
d:
	p = u - c
	goto I
c:
	ab = o + -5
	ac = o + -4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 4
	ae = ab + ad
	D = ac + ad
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = D
		goto K
	}
	ah = ae
	E = D
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = ah + ai
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bs != 0 {
		ah = aj
		E = E + ai
		goto L
	}
	u = aj
	goto d
H:
	x = c + 1
	if x&3 == 0 {
		o = x
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bp == 0 {
		u = x
		goto d
	}
	y = c + 2
	if y&3 == 0 {
		o = y
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bq == 0 {
		u = y
		goto d
	}
	aa = 3
	z = c + aa
	if z&aa == 0 {
		o = z
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if br == 0 {
		u = z
		goto d
	}
	C = c + 4
	if C&3 != 0 {
		u = C
		goto d
	}
	o = C
	goto c
C:
	by = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, _consts[22])) = am
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, _consts[23])) = bz
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, _consts[24])) = F
	if am&65280 == by {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bA + 1
	goto b
A:
	m.StepsLeft = b - 1
	an = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if an == 0 {
		goto b
	}
	l = an
	goto j
}
func Fn1245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, t, V, W, X, e, A, u, Y, aQ, aR, aS, Z, i, aa, ab int32
	var B, ac, aT, ad, ae, aU, af, aV, aW, aX, aY, o, C, D, ag, f int32
	var E, v, ah, aZ, a0, a1, ai, j, aj, ak, a2, a3, a4, a5, a6, al int32
	var g, F, w, am, a7, a8, a9, an, ao, ap, k, aq, ba, bb, p, q int32
	var bc, bd, G, be, ar, H, I, J, as, at, au, av, aw, K, bf, bg int32
	var bh, bi, ax, c, L, ay, x, bj, bk, bl, az, aA, l, aB, y, bm int32
	var bn, r, s, bo, bp, N, bq, aC, O, P, Q, aD, aE, aF, aG, aH int32
	var R, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, aI, h, S, z int32
	var aJ, bC, bD, bE, aK, n, aL, aM, T, aN, bF, aO, aP, bG, bH, bI int32
	var bJ, d int32
	var bK, bL, bM, bN float64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l3 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = *(*int32)(unsafe.Add(a, uint32(t)+20))
	W = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if U == 4 {
		goto s
	}
	X = 0
	e = W
	A = V
	u = X
	Y = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aQ&4 == 0 {
		goto u
	}
	Z = u
	i = Y
	aa = u + 1
	ab = e + 16
v:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B == 0 {
		goto j
	}
	if B != 10 {
		ad = e
		ae = B
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	ad = ac + 8
	ae = aT
w:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	af = ae & 255
	if aU != af {
		goto j
	}
	if uint32(af) < 4 {
		goto x
	}
	m.StepsLeft = b - 1
	aV = Fn5164(m, l1, ad)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	if aV == 0 {
		goto j
	}
x:
	if l4 == 0 {
		goto f
	}
	if i == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aX&64 != 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aY + 1
i:
	d = 262
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	m.StepsLeft = b
	return
e:
	d = 2
	goto a
f:
	d = 3
	goto a
g:
	d = 6
	goto a
s:
	aI = 0
	h = W
	S = V
	z = aI
	aJ = aI
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bC&4 == 0 {
		goto A
	}
	aK = z
	n = aJ
	aL = z + 1
	aM = h + 16
B:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T == 0 {
		goto k
	}
	if T != 10 {
		aO = h
		aP = T
		goto C
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	aO = aN + 8
	aP = bF
C:
	if aP&255 != 4 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aO)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bG != bH {
		goto k
	}
	if l4 == 0 {
		goto f
	}
	if n == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bI&64 == 0 {
		goto E
	}
	goto g
r:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	switch U + -4 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	}
	ax = 0
	c = D
	L = C
	ay = ax
	x = ax
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bj&4 == 0 {
		goto I
	}
	az = c + 16
	aA = x
	l = ay
	aB = x + 1
J:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y == 0 {
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bm + -4 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
l:
	m.StepsLeft = b - 1
	bt = Fn5157(m, l1, c)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	if bt == 0 {
		goto c
	}
b:
	c = az
	L = L + -1
	ay = l
	x = aB
	goto H
u:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = aS
	i = aR
	aa = u
	ab = e + 24
	goto v
j:
	e = ab
	A = A + -1
	u = aa
	Y = i
	goto t
d:
	m.StepsLeft = b
	return
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	d = 4
	goto a
o:
	if l4 == 0 {
		goto f
	}
	if j == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bA&64 != 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bB + 1
	goto i
G:
	al = 0
	g = D
	F = C
	w = al
	am = al
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if a7&4 == 0 {
		goto P
	}
	an = g + 16
	ao = w
	ap = w + 1
	k = am
Q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 6 {
		goto R
	}
	if aq == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ba = Fn5157(m, l1, g)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto d
	}
	if ba != 0 {
		goto h
	}
m:
	if l4 == 0 {
		goto f
	}
	if k == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bh&64 != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bi + 1
	goto i
F:
	ag = 0
	f = D
	E = C
	v = ag
	ah = ag
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aZ&4 == 0 {
		goto U
	}
	ai = v
	j = ah
	aj = v + 1
	ak = f + 16
V:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch a2 {
	case 0:
		goto n
	default:
	case 4:
		goto W
	}
	m.StepsLeft = b - 1
	a3 = Fn5157(m, l1, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	if a3 != 0 {
		goto n
	}
	goto o
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = a1
	j = a0
	aj = v
	ak = f + 24
	goto V
n:
	f = ak
	E = E + -1
	v = aj
	ah = j
	goto T
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 == a6 {
		goto o
	}
	goto n
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	an = g + 24
	ao = a9
	ap = w
	k = a8
	goto Q
h:
	g = an
	F = F + -1
	w = ap
	am = k
	goto O
R:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == q {
		goto m
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if 57 < bc {
		goto X
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if bd < 58 {
		goto Y
	}
X:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	be = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if G != be {
		goto h
	}
	ar = 16
	H = 0
	if G == H {
		K = H
		goto p
	}
	I = p + ar
	J = q + ar
	as = G
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if at != au {
		goto aa
	}
	av = 1
	aw = as + -1
	if aw != 0 {
		I = I + av
		J = J + av
		as = aw
		goto Z
	}
	K = H
p:
	if K == 0 {
		goto m
	}
	goto h
Y:
	m.StepsLeft = b - 1
	bf = Fn5190(m, p, q)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto d
	}
	if bf == 0 {
		goto h
	}
	goto m
aa:
	K = at - au
	goto p
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	d = 4
	goto a
ab:
	if l4 == 0 {
		goto f
	}
	if l == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if by&64 != 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bz + 1
	goto i
I:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = c + 24
	aA = bl
	l = bk
	aB = x
	goto J
c:
	goto ab
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw == bx {
		goto c
	}
	goto b
ae:
	bN = *(*float64)(unsafe.Add(a, uint32(c)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(bN, base.F64_convert_i32_s(bv)) != 0 {
		goto b
	}
	goto c
M:
	if y != 6 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == s {
		goto c
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(r)+16)))
	if 57 < bo {
		goto af
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	if bp < 58 {
		goto ag
	}
af:
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if N != bq {
		goto b
	}
	aC = 16
	O = 0
	if N == O {
		R = O
		goto q
	}
	P = r + aC
	Q = s + aC
	aD = N
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aE != aF {
		goto ai
	}
	aG = 1
	aH = aD + -1
	if aH != 0 {
		P = P + aG
		Q = Q + aG
		aD = aH
		goto ah
	}
	R = O
q:
	if R == 0 {
		goto c
	}
	goto b
L:
	switch y + -4 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		goto l
	}
K:
	switch y + -4 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		goto l
	}
aj:
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(bM, base.F64_convert_i32_s(bn)) != 0 {
		goto c
	}
	goto b
ak:
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	bL = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(bK, bL) != 0 {
		goto c
	}
	goto b
ag:
	m.StepsLeft = b - 1
	br = Fn5190(m, r, s)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto d
	}
	if br != 0 {
		goto c
	}
	goto b
ai:
	R = aE - aF
	goto q
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	d = 4
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	d = 4
	goto a
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ + 1
	goto i
A:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aK = bE
	n = bD
	aL = z
	aM = h + 24
	goto B
k:
	h = aM
	S = S + -1
	z = aL
	aJ = n
	goto z
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK
	d = 4
	goto a
}
func Fn1265(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aL, c, L, aM, ab, y, z, aN, N, aO, aP, ac, aQ, aR, aS int32
	var aT, O, aU, aV, ad, ae, af, aW, aX, ag, aY, ah, ai, aj, aZ, a0 int32
	var o, p, q, r, a1, a2, ak, P, k, A, al, am, Q, B, C, R int32
	var S, an, a3, D, d, h, T, s, a4, ao, U, E, F, a5, ap, aq int32
	var V, G, H, a6, ar, W, e, I, a7, a8, as, a9, ba, bb, at, bc int32
	var bd, be, bf, bg, bh, f, bi, t, au, bj, X, bk, av, bl, aw, ax int32
	var ay, u, az, bm, bn, g, bo, aA, i, v, j, bp, aB, aC, bq, l int32
	var Y, br, bs, bt, aD, aE, aF, w, J, Z, bu, bv, bw, n, bx, by int32
	var x, aG, bz, aa, bA, aH, bB, aI, aJ, aK, bC, bD int32
	var bE int64
	K = 0
	aL = m.G0
	c = aL - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(L+-5) {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ab = 0
	o = ab
	p = K
	q = 1
	r = ab
c:
	m.StepsLeft = b - 1
	Fn3421(m, q, p, 0, o, r)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A <= k {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	k = P
	goto e
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	if ag == 0 {
		k = ak
		goto e
	}
	P = ak
	goto f
u:
	y = l0 + 48
	z = 9
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 7 {
		goto w
	}
	o = 6
	p = 1
	q = z
	r = y
	goto c
a:
	m.StepsLeft = b
	return
w:
	N = l0 + 64
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aO != 4 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP
y:
	if L != 2 {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	P = aT
	goto f
x:
	ac = 2
	m.StepsLeft = b - 1
	aQ = Fn3446(m, N, c+12, ac)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto y
	}
	o = 0
	p = ac
	q = z
	r = N
	goto c
z:
	O = l0 + 80
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aU + -1 {
	case 0:
		ad = 0
		ae = 1
		goto g
	default:
	case 3:
		goto A
	}
	af = 3
	m.StepsLeft = b - 1
	aW = Fn3446(m, O, c+8, af)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto B
	}
	o = 1
	p = af
	q = z
	r = O
	goto c
h:
	if L != 4 {
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aY + -2 {
	case 0:
		goto C
	case 1:
		ah = 1
		goto i
	default:
	}
	ai = 4
	aj = l0 + 96
	m.StepsLeft = b - 1
	aZ = Fn3443(m, aj, c+7, ai)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto d
	}
	o = 2
	p = ai
	q = z
	r = aj
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = ae
	goto h
A:
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	ad = aV
	ae = 0
	goto g
B:
	ag = 0
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ah)
	goto d
C:
	ah = 0
	goto i
v:
	if -1 < A {
		B = A
		goto D
	}
	al = A + k
	am = 0
	if am < al {
		goto E
	}
	Q = am
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	B = Q
D:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if -1 < C {
		goto G
	}
	R = k - B + C
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	S = R
I:
	if 0 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
E:
	Q = al
	goto F
G:
	if uint32(B+C) <= uint32(k) {
		S = C
		goto I
	}
	R = k - B
	goto H
J:
	m.StepsLeft = b - 1
	an = Fn5201(m, S)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	D = *(*int32)(unsafe.Add(a, uint32(y)))
	d = *(*int32)(unsafe.Add(a, uint32(D)+16))
	h = *(*int32)(unsafe.Add(a, uint32(D)+20))
	T = *(*int32)(unsafe.Add(a, uint32(D)+24))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if a4&4 == 0 {
		goto K
	}
	if h != T {
		goto L
	}
	u = d + s<<4
j:
	az = d + h<<4
	if base.B2i32(s == 0)&base.B2i32(h == T) != 0 {
		goto M
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bm&1 != 0 {
		goto N
	}
M:
	m.StepsLeft = b - 1
	Fn5205(m, an)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	i = u
	v = bo + aA<<4
	j = aA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == az {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bp) <= uint32(j) {
		goto k
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if aB == 0 {
		aE = v
		aF = j
		goto P
	}
	if aB != 10 {
		l = i
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	bq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bq != 1 {
		l = i
		goto l
	}
	l = aC + 8
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if br == 0 {
		aD = Y
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs + 1
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = bt
Q:
	bE = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	aE = v + 16
	aF = j + 1
P:
	i = i + 16
	v = aE
	j = aF
	goto O
K:
	if h != T {
		goto R
	}
	W = d + s*24
m:
	e = W
	I = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == d+h*24 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if a7 == 0 {
		ay = I
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 <= I {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if as == 0 {
		goto U
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ba = Fn5228(m, a9, as, e)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = ba
n:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bi == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bj != 10 {
		goto p
	}
	if au != 1 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	av = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if av&65280 == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(X)))
	aw = bl
	ax = X
V:
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
o:
	ay = I + 1
T:
	e = e + 24
	I = ay
	goto S
L:
	ao = h << 4
	U = ao
	E = d
	F = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		u = d + ao
		goto j
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if a5 == 0 {
		ap = F
		goto q
	}
	if F < s {
		goto X
	}
	u = E
	goto j
q:
	U = U + -16
	E = E + 16
	F = ap
	goto W
X:
	ap = F + 1
	goto q
R:
	aq = h * 24
	V = aq
	G = d
	H = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		W = d + aq
		goto m
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if a6 == 0 {
		ar = H
		goto r
	}
	if H < s {
		goto Z
	}
	W = G
	goto m
r:
	V = V + -24
	G = G + 24
	H = ar
	goto Y
Z:
	ar = H + 1
	goto r
U:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bc != 1 {
		goto aa
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	be = Fn5239(m, at, bd, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = be
	goto n
aa:
	m.StepsLeft = b - 1
	bg = Fn5241(m, at, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	f = bg
	goto n
p:
	aw = au
	ax = t
	goto V
k:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	bD = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j - bC + bD
	goto b
N:
	w = u
	J = 0
	Z = (u - d) >> 4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == az {
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if bu == 0 {
		aK = J
		goto ac
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv <= J {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	n = Fn5239(m, bw, Z, w)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if by == 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bz != 10 {
		goto t
	}
	if aG != 1 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aH&65280 == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	aI = bB
	aJ = aa
ad:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
s:
	aK = J + 1
ac:
	w = w + 16
	J = aK
	Z = Z + 1
	goto ab
t:
	aI = aG
	aJ = x
	goto ad
}
func Fn1273(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aK, c, z, W, X, aL, Y, A, Z, aM, B, aN, aa, ab, ac int32
	var aO, aP, C, D, E, F, aQ, d, f, q, aR, ad, aS, aT, aU, ae int32
	var af, aV, ag, G, e, ah, r, aW, aX, aY, ai, i, aj, ak, s, aZ int32
	var a0, a1, a2, o, p, a3, a4, H, a5, al, I, J, K, am, an, ao int32
	var ap, aq, L, a6, a7, a8, a9, ba, bb, bc, N, bd, be, bf, ar, bg int32
	var bh, g, bi, O, as, at, bj, bk, bl, t, u, P, bm, bn, au, l int32
	var av, n, v, w, Q, bo, bp, bq, j, aw, ax, ay, br, bs, bt, R int32
	var az, aA, x, bu, bv, aB, S, h, aC, y, bw, bx, by, aD, k, aE int32
	var aF, T, aG, bz, aH, aI, bA, aJ, bB, bC, bD, bE, U, bF, bG, bH int32
	var bI, bJ, bK, bL float64
	_, _ = be, bG
	V = 0
	aK = m.G0
	c = aK - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(V)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = -4
	if uint32(W) < uint32(z+W) {
		goto p
	}
	X = 1
	m.StepsLeft = b - 1
	Fn3420(m, X, 3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Y = 0
	C = Y
	D = V
	E = X
	F = Y
h:
	m.StepsLeft = b - 1
	Fn3421(m, E, D, 0, C, F)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if q != 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if ad&65280 == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
	goto d
p:
	A = l0 + 48
	Z = 9
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aM == 7 {
		goto r
	}
	C = 6
	D = 1
	E = Z
	F = A
	goto h
a:
	m.StepsLeft = b
	return
r:
	if z == 1 {
		d = 0
		goto e
	}
	B = l0 + 64
	if z != 3 {
		d = B
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aN + -2 {
	case 0:
		goto s
	case 1:
		aa = 1
		goto i
	default:
	}
	ab = 3
	ac = l0 + 80
	m.StepsLeft = b - 1
	aO = Fn3443(m, ac, c+15, ab)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		d = B
		goto e
	}
	C = 2
	D = ab
	E = Z
	F = ac
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aa)
	d = B
	goto e
s:
	aa = 0
	goto i
q:
	if d == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aT = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	ae = *(*int32)(unsafe.Add(a, uint32(f)+20))
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if aV != 0 {
		goto u
	}
	ag = 0
	G = ae
	e = af
	ah = ag
	r = ag
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aW&4 == 0 {
		goto w
	}
	ai = e + 16
	i = ah
	aj = r + 1
	ak = r
x:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s == 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aZ + -4 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
f:
	m.StepsLeft = b - 1
	a8 = Fn5157(m, d, e)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto c
	}
b:
	G = G + -1
	e = ai
	ah = i
	r = aj
	goto v
u:
	aB = 0
	S = ae
	h = af
	aC = aB
	y = aB
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bw&4 == 0 {
		goto C
	}
	aD = h + 16
	k = aC
	aE = y + 1
	aF = y
D:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T == 0 {
		goto g
	}
	if T != 10 {
		aH = h
		aI = T
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	aH = aG + 8
	aI = bz
E:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aJ = aI & 255
	if bA != aJ {
		goto g
	}
	if uint32(aJ) < 4 {
		goto F
	}
	m.StepsLeft = b - 1
	bB = Fn5164(m, d, aH)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto g
	}
F:
	if k == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bD&64 != 0 {
		U = 6
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bE + 1
	U = 262
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bG = Fn5241(m, bF, c+16)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
g:
	S = S + -1
	h = aD
	aC = k
	y = aE
	goto B
t:
	m.StepsLeft = b - 1
	ar = Fn5201(m, q)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	m.StepsLeft = b - 1
	Fn5205(m, ar)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	O = *(*int32)(unsafe.Add(a, uint32(g)+20))
	as = 4
	at = bi + O<<(uint(as)%32)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bj&as == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bk != bl {
		goto k
	}
	t = at
	u = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == u {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	*(*int32)(unsafe.Add(a, uint32(t+8))) = 4
	t = t + 16
	u = u + 1
	goto H
w:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = e + 24
	i = aX
	aj = r
	ak = aY
	goto x
c:
	if i == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bb&64 != 0 {
		N = 6
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
	N = 262
l:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	be = Fn5241(m, bd, c+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
K:
	bL = *(*float64)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(bL, base.F64_convert_i32_s(ba)) != 0 {
		goto b
	}
	goto c
A:
	if s != 6 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == p {
		goto c
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(o)+16)))
	if 57 < a3 {
		goto L
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if a4 < 58 {
		goto M
	}
L:
	H = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if H != a5 {
		goto b
	}
	al = 16
	I = 0
	if H == I {
		L = I
		goto m
	}
	J = o + al
	K = p + al
	am = H
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if an != ao {
		goto O
	}
	ap = 1
	aq = am + -1
	if aq != 0 {
		J = J + ap
		K = K + ap
		am = aq
		goto N
	}
	L = I
m:
	if L == 0 {
		goto c
	}
	goto b
z:
	switch s + -4 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
		goto f
	}
y:
	switch s + -4 {
	case 0:
	case 1:
		goto K
	default:
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a0 == a1 {
		goto c
	}
	goto b
P:
	bK = *(*float64)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(bK, base.F64_convert_i32_s(a2)) != 0 {
		goto c
	}
	goto b
Q:
	bI = *(*float64)(unsafe.Add(a, uint32(d)))
	bJ = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(bI, bJ) != 0 {
		goto c
	}
	goto b
M:
	m.StepsLeft = b - 1
	a6 = Fn5190(m, o, p)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto c
	}
	goto b
O:
	L = an - ao
	goto m
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	N = 4
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	bv = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x - bu + bv
	goto d
I:
	x = q + O
	goto n
k:
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(P)+16))
	au = 0
	l = at
	av = au
	n = bn
	v = O
	w = au
	Q = bm
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		x = v
		goto n
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if bo&4 == 0 {
		goto S
	}
	j = av
	aw = w + 1
	ax = n + 16
	ay = w
T:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if br == 0 {
		az = l
		aA = v
		goto U
	}
	if j == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bs&64 != 0 {
		R = 6
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bt + 1
	R = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	az = l + 16
	aA = v + 1
U:
	l = az
	av = j
	n = ax
	v = aA
	w = aw
	Q = Q + -1
	goto R
S:
	bp = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	j = bp
	aw = w
	ax = n + 24
	ay = bq
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	R = 4
	goto o
C:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	by = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = h + 24
	k = bx
	aE = y
	aF = by
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	U = 4
	goto j
}
func Fn1498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aE, e, aF, aG, aH, aI, R, aJ, S, T, aK, aL, aM, U, l int32
	var c, F, G, u, H, d, V, W, aN, aO, X, aP, aQ, Y, aR, aS int32
	var k, v, I, y, aT, z, J, aU, Z, aV, A, K, aW, aa, aX, B int32
	var C, ab, aY, aZ, ac, a0, ad, L, a1, ae, f, n, i, j, af, D int32
	var a2, a3, w, a4, a5, a6, a7, ag, a8, a9, ba, bb, bc, o, E, bd int32
	var be, N, bf, bg, ah, bh, bi, ai, bj, bk, bl, aj, bm, ak, al, am int32
	var bn, O, P, g, h, bo, bp, an, bq, br, bs, ao, bt, bu, ap, bv int32
	var bw, aq, bx, by, bz, bA, ar, bB, bC, bD, bE, bF, as, bG, p, q int32
	var r, s, t, at, bH, bI, au, bJ, bK, av, aw, bL, ax, bM, bN, ay int32
	var x, bO, az, bP, aA, bQ, bR, aB, bS, bT, aC, bU, bV, bW, bX, aD int32
	Q = 0
	aE = m.G0
	e = aE - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aF != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aG
	aD = Q
p:
	m.G0 = e + 16
	m.StepsLeft = b
	return aD
o:
	if l1 == 0 {
		goto q
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aH&64 != 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aI + 1
r:
	R = 0
	if l3 != 0 {
		S = R
		T = R
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	S = aJ
	T = l2 + 16
s:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	U = 0
	l = U
	c = l4
	F = S
	G = T
	u = aL
	H = aM
	d = U
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto u
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if V == 6 {
		goto v
	}
	if V == 0 {
		p = l
		q = c
		r = F
		s = G
		t = d
		goto c
	}
	m.StepsLeft = b - 1
	W = Fn5123(m, u)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	k = W
	v = W
w:
	if l3 != 0 {
		goto x
	}
	f = 0
	n = l
	i = F
	j = G
e:
	af = *(*int32)(unsafe.Add(a, uint32(v)+12))
	switch af {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if l6 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	a8 = Fn1479(m, c, v+16, af, j, i, e+12)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	O = a8
	P = d
i:
	g = P
	h = O
d:
	if k == 0 {
		goto f
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bo&64 != 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	an = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
f:
	if f == 0 {
		goto g
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if br&64 != 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
g:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = bu & 64
	if c != h {
		goto B
	}
	if ap != 0 {
		goto C
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + -1
C:
	p = n
	q = c
	r = i
	s = j
	t = g
c:
	l = p
	c = q
	F = r
	G = s
	u = u + (aK<<1&8 ^ 24)
	H = H + -1
	d = t
	goto t
b:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = bX
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch at {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if l6 == 0 {
		goto F
	}
	aw = 16
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	ax = Fn1479(m, l4, l0+aw, at, l2+aw, bL, e+12)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ax
	bN = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bN&64 != 0 {
		goto G
	}
	ay = 262
H:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ay
	goto b
v:
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	k = 0
	v = aS
	goto w
u:
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aO&64 != 0 {
		goto I
	}
	X = 262
J:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = X
	if d == 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aP&64 != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
I:
	X = 6
	goto J
x:
	I = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(I) < uint32(l) {
		goto K
	}
	y = I
L:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aT&4 == 0 {
		goto M
	}
	z = l
	J = l << 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == z {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	Z = aU + J
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Z+8))))
	if aV != 0 {
		B = Z
		C = z
		goto k
	}
	z = z + 1
	J = J + 16
	goto N
K:
	y = l
	goto L
j:
	ae = 0
	f = ae
	n = y
	i = ae
	j = 8581403
	goto e
k:
	if uint32(C) < uint32(I) {
		goto O
	}
	ab = 0
	f = ab
	n = C
	i = ab
	j = 8581403
	goto e
M:
	A = l
	K = l * 24
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == A {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aa = aW + K
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aa+8))))
	if aX != 0 {
		B = aa
		C = A
		goto k
	}
	A = A + 1
	K = K + 24
	goto P
O:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aY != 6 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = 0
	L = aZ
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	f = ad
	n = C + 1
	i = a1
	j = L + 16
	goto e
Q:
	m.StepsLeft = b - 1
	ac = Fn5123(m, B)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ad = ac
	L = ac
	goto R
l:
	m.StepsLeft = b - 1
	Fn5416(m, am)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	g = ak
	h = al
	goto d
y:
	if k == 0 {
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bh&64 != 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
h:
	if f == 0 {
		p = n
		q = c
		r = i
		s = j
		t = d
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bk&64 != 0 {
		p = n
		q = c
		r = i
		s = j
		t = d
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		p = n
		q = c
		r = i
		s = j
		t = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	p = n
	q = c
	r = i
	s = j
	t = d
	goto c
z:
	D = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(v)+16)))
	m.StepsLeft = b - 1
	w = Fn1478(m, c, a3, j, i, l6, e+12)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if d == 0 {
		g = D
		h = w
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a5 == a2 {
		O = w
		P = d
		goto i
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a6&64 != 0 {
		g = D
		h = w
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		g = D
		h = w
		goto d
	}
	ak = D
	al = w
	am = d
	goto l
A:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d != 0 {
		o = d
		goto S
	}
	m.StepsLeft = b - 1
	bb = Fn5184(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = bb
S:
	m.StepsLeft = b - 1
	E = Fn1526(m, c, o+16, v, j, i, e+12)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if be == ba {
		O = E
		P = o
		goto i
	}
	N = 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bf&64 != 0 {
		g = N
		h = E
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah == 0 {
		ak = N
		al = E
		am = o
		goto l
	}
	g = N
	h = E
	goto d
B:
	if ap != 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
m:
	by = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if by != 0 {
		p = n
		q = h
		r = i
		s = j
		t = g
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bz&64 != 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bD
	if g == bC {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bE&64 != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	as = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if bV&64 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	goto b
E:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	au = Fn1478(m, l4, bH, l2+16, bI, l6, e+12)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = au
	bK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bK&64 != 0 {
		goto U
	}
	av = 262
V:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = av
	goto b
U:
	av = 6
	goto V
F:
	m.StepsLeft = b - 1
	x = Fn5184(m, l4, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	az = 16
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	aA = Fn1526(m, l4, x+az, l0, l2+az, bP, e+12)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aA
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bR&64 != 0 {
		goto W
	}
	aB = 262
X:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aB
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bS&64 != 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
G:
	ay = 6
	goto H
W:
	aB = 6
	goto X
T:
	bW = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bW + 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 262
	goto b
}
func Fn1500(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, aO, g, Y, Z, aa, aP, ab, I, aQ, ac, ad, aR, aS, ae, C int32
	var h, J, aT, aU, af, aV, aW, ag, ah, ai, aj, ak, al, am, aX, aY int32
	var f, aZ, an, a0, ao, a1, ap, aq, D, K, L, ar, N, j, E, F int32
	var as, at, O, au, s, G, P, Q, a2, av, k, aw, t, ax, a3, ay int32
	var l, R, az, u, aA, a4, aB, aC, v, H, n, c, S, aD, aE, aF int32
	var aG, w, a5, aH, aI, o, x, p, i, aJ, T, a6, U, y, a7, z int32
	var d, A, a8, aK, e, V, aL, a9, q, ba, B, W, bb, r, aM, aN int32
	var bc, bd int32
	X = 0
	aO = m.G0
	g = aO - 16
	m.G0 = g
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = X
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	Z = -3
	if uint32(Z) < uint32(Y+Z) {
		goto p
	}
	aa = 1
	m.StepsLeft = a - 1
	Fn3420(m, aa, 2)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	ab = 0
	aj = aa
	ak = X
	al = ab
	am = ab
q:
	m.StepsLeft = a - 1
	Fn3421(m, aj, am, 0, ak, al)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
h:
	m.G0 = g + 16
	m.StepsLeft = a
	return
e:
	if h != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	aY = *(*int32)(unsafe.Add(b, _consts[18]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = aY
	goto h
p:
	I = l0 + 48
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aQ != 6 {
		goto s
	}
	ae = I
t:
	C = *(*int32)(unsafe.Add(b, uint32(ae)))
	h = *(*int32)(unsafe.Add(b, uint32(C)+12))
	if Y == 1 {
		goto e
	}
	J = l0 + 64
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aT != 4 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(b, uint32(J)))
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = aU
	goto e
b:
	m.StepsLeft = a
	return
i:
	aj = 9
	ak = ag
	al = ah
	am = ai
	goto q
s:
	ac = g + 12
	ad = 1
	m.StepsLeft = a - 1
	aR = Fn3453(m, I, ac, ad)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		ae = ac
		goto t
	}
	ag = 4
	ah = I
	ai = ad
	goto i
u:
	af = 2
	m.StepsLeft = a - 1
	aV = Fn3446(m, J, g+8, af)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV != 0 {
		goto e
	}
	ag = 0
	ah = J
	ai = af
	goto i
r:
	m.StepsLeft = a - 1
	f = Fn5415(m, h+1)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	an = f + h
	a0 = 0
	*(*uint8)(unsafe.Add(b, uint32(an))) = uint8(a0)
	ao = C + 16
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if uint32((a1+32)&255) < 27 {
		goto v
	}
	ap = 1
w:
	aq = -1
	D = h + aq
	K = 0
	L = an + aq
	ar = ap
	N = C + 16
	j = 0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ar == 2 {
		goto y
	}
	E = K
	F = N + 1
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = 1
	at = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if at == 10 {
		goto j
	}
	if 228 < uint32((at+5)&255) {
		goto j
	}
	if uint32(E) < uint32(D) {
		E = E + as
		F = F + as
		goto z
	}
j:
	O = E + 0
	if uint32(j) < uint32(O) {
		goto A
	}
	au = O
B:
	s = O
	G = F + -1
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*int8)(unsafe.Add(b, uint32(G))))
	Q = P & 255
	if Q == 9 {
		goto k
	}
	if Q == 32 {
		goto k
	}
	if 93 < uint32(P+-33) {
		av = 0
		goto D
	}
	m.StepsLeft = a - 1
	a2 = Fn7074(m, P)
	b = m.M
	a = m.StepsLeft
	av = base.B2i32(a2 == 0)
D:
	if av == 0 {
		k = s
		goto l
	}
	switch Q + -45 {
	case 0, 2:
		k = s
		goto l
	default:
	}
k:
	if uint32(j) < uint32(s) {
		goto E
	}
	k = au
l:
	aw = 1
	t = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = L + t
	if uint32(k+t+1) < uint32(j+aw) {
		goto G
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(ao+k+t))))
	*(*uint8)(unsafe.Add(b, uint32(ax))) = uint8(a3)
	t = t + -1
	goto F
v:
	ap = 2
	goto w
H:
	m.StepsLeft = a - 1
	w = Fn5415(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(w))) = 94489280513
	aH = h
	aI = w + 16
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)+8))
	x = aH + -1
	p = 0
	i = x
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto K
	}
	if o < 1 {
		e = i
		goto c
	}
	if o <= p {
		z = p
		d = i
		goto d
	}
	if i == 0 {
		z = p
		d = i
		goto d
	}
L:
	aJ = p + 1
	T = i + -1
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(T+f))))
	switch a6 + -10 {
	case 0, 3:
		goto M
	default:
		p = aJ
		i = T
		goto J
	}
m:
	if uint32(S) < uint32(D) {
		K = S
		L = aD
		ar = aE
		N = aF
		j = aG
		goto x
	}
	goto H
y:
	l = K
	R = N
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = R + 1
	u = int32(*(*int8)(unsafe.Add(b, uint32(az))))
	if uint32((u+32)&255) < 27 {
		goto f
	}
	aA = u & 255
	if aA == 9 {
		goto f
	}
	if aA == 32 {
		goto f
	}
	if 93 < uint32(u+-33) {
		aB = 0
		goto O
	}
	m.StepsLeft = a - 1
	a4 = Fn7074(m, u)
	b = m.M
	a = m.StepsLeft
	aB = base.B2i32(a4 == 0)
O:
	if base.B2i32(u != 10)&base.B2i32(aB == 0) != 0 {
		goto n
	}
	if uint32(l) < uint32(D) {
		goto o
	}
n:
	aC = l + 1
	v = L
	H = j + 16
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(H+-15) <= uint32(aC) {
		goto Q
	}
	S = l
	aD = v
	aE = 1
	aF = R
	aG = aC
	goto m
A:
	au = j
	goto B
E:
	ay = -1
	s = s + ay
	G = G + ay
	goto C
G:
	S = k
	aD = ax
	aE = 2
	aF = G
	aG = k + aw
	goto m
o:
	l = l + 1
	R = az
	goto N
f:
	if uint32(D) <= uint32(l) {
		goto n
	}
	goto o
Q:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(C+H))))
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(n)
	switch n + -91 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
	switch n + -40 {
	case 0:
		c = 41
		goto a
	case 1:
		goto U
	default:
	}
	switch n + -60 {
	case 0:
		goto V
	case 1:
		goto g
	case 2:
		goto W
	default:
	}
	switch n + -123 {
	case 0:
		goto X
	case 1:
		goto g
	case 2:
		goto Y
	default:
	}
	if n != 47 {
		goto g
	}
	c = 92
a:
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(c)
g:
	v = v + -1
	H = H + 1
	goto P
S:
	c = 47
	goto a
W:
	c = 60
	goto a
V:
	c = 62
	goto a
Y:
	c = 123
	goto a
X:
	c = 125
	goto a
T:
	c = 91
	goto a
R:
	c = 93
	goto a
U:
	c = 40
	goto a
Z:
	bc = 0
	*(*uint8)(unsafe.Add(b, uint32(W+r))) = uint8(bc)
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = w
	goto h
c:
	V = f + e
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if aL == 32 {
		goto aa
	}
	if aL != 9 {
		goto ab
	}
aa:
	a9 = 10
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(a9)
ab:
	q = e
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(x) < uint32(q) {
		goto ad
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(f+q))))
	switch ba + -10 {
	case 0, 3:
		goto ae
	default:
	}
ad:
	B = 0
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = aI + B
	if uint32(x) < uint32(q+B) {
		goto ag
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(f+q+B))))
	*(*uint8)(unsafe.Add(b, uint32(W))) = uint8(bb)
	B = B + 1
	goto af
d:
	if o < 0 {
		e = d
		goto c
	}
	if z != o {
		e = d
		goto c
	}
	A = 0
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == A {
		e = d
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(f+d+A))))
	aK = a8 + -9
	if 23 < uint32(aK) {
		goto ai
	}
	if int32(1)<<(uint(aK)%32)&8388627 != 0 {
		goto aj
	}
ai:
	A = A + 1
	goto ah
M:
	U = aJ
	y = T
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y != 0 {
		goto al
	}
	z = x
	d = 0
	goto d
K:
	if i != 0 {
		goto L
	}
	z = p
	d = 0
	goto d
al:
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(f+y+-1))))
	switch a7 + -10 {
	case 0, 3:
	default:
		z = U
		d = y
		goto d
	}
	U = U + 1
	y = y + -1
	goto ak
aj:
	e = d + A
	goto c
ae:
	q = q + 1
	goto ac
ag:
	r = 0
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = W + r
	if uint32(x) < uint32(e+r) {
		goto an
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(V+r))))
	switch aN + -10 {
	case 0, 3:
		goto ao
	default:
	}
an:
	if e != 0 {
		aH = e
		aI = aM
		goto I
	}
	goto Z
ao:
	*(*uint8)(unsafe.Add(b, uint32(aM))) = uint8(aN)
	r = r + 1
	goto am
}
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, c, p, bt, bu, bv, bw, F, N, O, h, e, u, am, l, bx int32
	var by, bz, bA, bB, bC, bD, bE, r, bF, an, P, bG, ao, Q, bH, ap int32
	var R, bI, aq, S, bJ, ar, T, bK, as, at, bL, U, au, bM, av, aw int32
	var G, bN, V, bO, bP, v, ax, ay, bQ, az, k, aA, aB, bR, aC, aD int32
	var aE, bS, bT, bU, bV, aF, H, bW, bX, bY, i, bZ, aG, b0, b1, b2 int32
	var aH, aI, b3, b4, W, b5, b6, b7, w, X, Y, aJ, b8, aK, s, aL int32
	var aM, b9, aN, aO, aP, ca, cb, cc, cd, aQ, I, ce, Z, cf, cg, x int32
	var f, aR, y, aS, aT, ch, ci, cj, ck, aU, cl, z, cm, cn, co, cp int32
	var cq, aV, cr, cs, ct, aW, cu, q, aa, ab, aX, j, g, A, aY, n int32
	var cv, cw, cx, cy, cz, cA, cB, cC, t, cD, aZ, ac, cE, a0, ad, cF int32
	var a1, ae, cG, a2, af, cH, a3, ag, cI, a4, a5, cJ, ah, a6, cK, a7 int32
	var a8, J, cL, ai, cM, cN, B, a9, ba, cO, bb, C, bc, bd, cP, be int32
	var bf, bg, cQ, cR, cS, cT, bh, K, cU, bi, cV, o, cW, cX, cY, D int32
	var bj, cZ, c0, c1, c2, c3, c4, c5, bk, c6, c7, c8, aj, c9, bl, da int32
	var db, L, bm, dc, bn, dd, bo, bp, de, d, df, dg, dh, di, dj, dk int32
	var dl, dm, E, bq, dn, do, ak, al, dp, br, dq int32
	var dr int64
	_ = cn
	bs = m.G0
	c = bs - 112
	m.G0 = c
	if l2 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
d:
	m.G0 = c + 112
	m.StepsLeft = b
	return
G:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l1
	m.StepsLeft = b - 1
	p = Fn1527(m)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	bu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if l3 != 0 {
		goto H
	}
	o = 0
I:
	cW = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(cW) < 2 {
		D = l0
		goto J
	}
	m.StepsLeft = b - 1
	cX = Fn1537(m, c+104)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	D = cX
J:
	bj = l1 + l2
	m.StepsLeft = b - 1
	cZ = Fn1539(m, D, c+108, bj, c+104)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		goto K
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c1 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 - l1
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8422151, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
L:
	c4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1 < uint32(c4) {
		goto M
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = o
b:
	if d == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5251(m, d)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5411(m, d)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
k:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = bu
	di = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(di)+24)) = bv
	dj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(dj)+20)) = bw
	dk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn1528(m, dk)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dm != 10 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if bq != 1 {
		goto N
	}
	dr = *(*int64)(unsafe.Add(a, uint32(E)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dn
	*(*int64)(unsafe.Add(a, uint32(l0))) = dr
	m.StepsLeft = b - 1
	Fn5410(m, E)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
H:
	F = 0
	N = 8422728
	O = 15
	h = 5381
	e = F
	u = F
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = O + u
	if uint32(am) < 8 {
		goto P
	}
	l = 33
	bx = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	by = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	bA = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))))
	bE = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))))
	h = (((((((h*l+bx)*l+by)*l+bz)*l+bA)*l+bB)*l+bC)*l+bD)*l + bE
	e = e + 8
	u = u + -8
	goto O
e:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	aa = 8468992
	ab = 9
	aX = 0
	j = 5381
	g = aX
	A = aX
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = ab + A
	if uint32(aY) < 8 {
		goto R
	}
	n = 33
	cv = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	cz = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))))
	j = (((((((j*n+cv)*n+cw)*n+cx)*n+cy)*n+cz)*n+cA)*n+cB)*n + cC
	g = g + 8
	A = A + -8
	goto Q
S:
	if v == 0 {
		q = F
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if ax != 10 {
		az = ax
		k = v
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	az = bQ
	k = ay + 8
T:
	switch az&255 + -2 {
	case 0, 1:
		goto U
	default:
	case 5:
		goto l
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aA != 10 {
		aC = k
		aD = aA
		goto V
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	aC = aB + 8
	aD = bR
V:
	aE = aD & 255
	switch aE {
	case 0:
		aF = 8464064
		goto m
	default:
	case 2:
		goto W
	case 3:
		goto X
	case 8:
		goto Y
	}
	m.StepsLeft = b - 1
	bV = Fn3416(m, aE)
	a = m.M
	b = m.StepsLeft
	H = bV
f:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l4
	m.StepsLeft = b - 1
	Fn5353(m, 8458268, c+64)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto k
P:
	r = N - u
	switch am {
	default:
		U = h
	case 1:
		goto Z
	case 2:
		ar = h
		T = r
		goto n
	case 3:
		goto aa
	case 4:
		ap = h
		R = r
		goto o
	case 5:
		goto ab
	case 6:
		an = h
		P = r
		goto p
	case 7:
		goto ac
	}
ad:
	au = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	av = au + (bM|U)<<2
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != -1 {
		goto af
	}
	v = 0
ag:
	goto S
q:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	U = as*33 + bL
	goto ad
n:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	as = ar*33 + bK
	at = T + 1
	goto q
r:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	ar = aq*33 + bJ
	T = S + 1
	goto n
o:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aq = ap*33 + bI
	S = R + 1
	goto r
s:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	ap = ao*33 + bH
	R = Q + 1
	goto o
p:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	ao = an*33 + bG
	Q = P + 1
	goto s
ac:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	an = h*33 + bF
	P = N - u + 1
	goto p
Z:
	as = h
	at = r
	goto q
aa:
	aq = h
	S = r
	goto r
ab:
	ao = h
	Q = r
	goto s
af:
	G = au + aw
	bN = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bN != U|-2147483648 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if V == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bO != O {
		goto g
	}
	m.StepsLeft = b - 1
	bP = Fn7207(m, V+16, N, O)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		v = G
		goto ag
	}
g:
	av = G + 12
	goto ae
l:
	m.StepsLeft = b - 1
	i = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aG = 0
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if b0 != 7 {
		aH = aG
		goto ah
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+24))
	aH = b2
ah:
	aI = 0
	m.StepsLeft = b - 1
	Fn5199(m, i, aH, aI, aI)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if i == 0 {
		q = aG
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if b4 != 7 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	w = b6
	X = b7
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto t
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if Y == 0 {
		goto c
	}
	if Y != 10 {
		aK = Y
		s = w
		goto aj
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	aK = b8
	s = aJ + 8
aj:
	switch aK&255 + -6 {
	case 0:
		goto ak
	default:
	case 2:
		goto al
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aL != 10 {
		aN = s
		aO = aL
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	aN = aM + 8
	aO = b9
am:
	aP = aO & 255
	switch aP {
	case 0:
		aQ = 8464064
		goto u
	default:
	case 2:
		goto an
	case 3:
		goto ao
	case 8:
		goto ap
	}
	m.StepsLeft = b - 1
	cd = Fn3416(m, aP)
	a = m.M
	b = m.StepsLeft
	I = cd
h:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l4
	m.StepsLeft = b - 1
	Fn5353(m, 8457885, c+80)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = i
	goto b
U:
	m.StepsLeft = b - 1
	bX = Fn5140(m, k)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		q = F
		goto e
	}
	goto l
m:
	H = aF
	goto f
X:
	aF = 8477836
	goto m
W:
	H = 8481809
	goto f
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	H = bU + 16
	goto f
t:
	q = i
	goto e
c:
	w = w + (b5<<1&8 ^ 24)
	X = X + -1
	goto ai
v:
	aR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR == y {
		goto ar
	}
	aS = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x+16+y))))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>3)&28)+uint32(_consts[52])))
	if int32(uint32(ch)>>(uint(aT)%32))&aS != 0 {
		y = y + aS
		goto aq
	}
ar:
	if uint32(aR) <= uint32(y) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = x + 16
	m.StepsLeft = b - 1
	Fn5355(m, 8459556, c+96)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if f == 0 {
		d = i
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cj&64 != 0 {
		d = i
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		d = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = i
	goto b
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	x = cg
	f = 0
	goto v
al:
	m.StepsLeft = b - 1
	Z = Fn5118(m, s)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if Z != 0 {
		x = Z
		f = Z
		goto v
	}
	d = i
	goto b
u:
	I = aQ
	goto h
ao:
	aQ = 8477836
	goto u
an:
	I = 8481809
	goto h
ap:
	ca = *(*int32)(unsafe.Add(a, uint32(aN)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	I = cc + 16
	goto h
as:
	m.StepsLeft = b - 1
	z = Fn5184(m, x, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cn = Fn5237(m, i, z)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if cp&64 != 0 {
		goto w
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	aV = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn5416(m, z)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
w:
	if f == 0 {
		goto c
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cs&64 != 0 {
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto c
x:
	o = q
	goto I
at:
	if B == 0 {
		goto x
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if a9 != 10 {
		bb = a9
		C = B
		goto au
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	bb = cO
	C = ba + 8
au:
	if bb&255 == 4 {
		goto av
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bc != 10 {
		be = C
		bf = bc
		goto aw
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+16)))
	be = bd + 8
	bf = cP
aw:
	bg = bf & 255
	switch bg {
	case 0:
		bh = 8464064
		goto y
	default:
	case 2:
		goto ax
	case 3:
		goto ay
	case 8:
		goto az
	}
	m.StepsLeft = b - 1
	cT = Fn3416(m, bg)
	a = m.M
	b = m.StepsLeft
	K = cT
i:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	m.StepsLeft = b - 1
	Fn5353(m, 8457508, c+48)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	d = q
	goto b
R:
	t = aa - A
	switch aY {
	default:
		ah = j
	case 1:
		goto aA
	case 2:
		a3 = j
		ag = t
		goto z
	case 3:
		goto aB
	case 4:
		a1 = j
		ae = t
		goto A
	case 5:
		goto aC
	case 6:
		aZ = j
		ac = t
		goto B
	case 7:
		goto aD
	}
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	a7 = a6 + (cK|ah)<<2
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 != -1 {
		goto aG
	}
	B = 0
aH:
	goto at
C:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	ah = a4*33 + cJ
	goto aE
z:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	a4 = a3*33 + cI
	a5 = ag + 1
	goto C
D:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	a3 = a2*33 + cH
	ag = af + 1
	goto z
A:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	a2 = a1*33 + cG
	af = ae + 1
	goto D
E:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	a1 = a0*33 + cF
	ae = ad + 1
	goto A
B:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	a0 = aZ*33 + cE
	ad = ac + 1
	goto E
aD:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))))
	aZ = j*33 + cD
	ac = aa - A + 1
	goto B
aA:
	a4 = j
	a5 = t
	goto C
aB:
	a2 = j
	af = t
	goto D
aC:
	a0 = j
	ad = t
	goto E
aG:
	J = a6 + a8
	cL = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if cL != ah|-2147483648 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ai == 0 {
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if cM != ab {
		goto j
	}
	m.StepsLeft = b - 1
	cN = Fn7207(m, ai+16, aa, ab)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		B = J
		goto aH
	}
j:
	a7 = J + 12
	goto aF
av:
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if -1 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	m.StepsLeft = b - 1
	Fn5355(m, 8555396, c+32)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	d = q
	goto b
y:
	K = bh
	goto i
ay:
	bh = 8477836
	goto y
ax:
	K = 8481809
	goto i
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(be)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	K = cS + 16
	goto i
aI:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	goto x
K:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(bj) <= uint32(bk) {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c6 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk - l1
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8422183, c+16)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
F:
	c8 = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(c8) < 2 {
		goto aJ
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	if bl&65280 == 0 {
		d = o
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = da + 1
	d = o
	goto b
aJ:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if db == 0 {
		d = o
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bm != 26 {
		bo = bm
		bp = L
		goto aK
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if dc&2 == 0 {
		d = o
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = dd
	bp = bn
aK:
	if bo&-1008 != 0 {
		d = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, bp)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	d = o
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(E))) = bq + -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	if br&65280 == 0 {
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dq + 1
	goto d
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var ae, aN, j, k, f, g, aO, af, Z, ag, aP, E, z, q, aQ, aR int32
	var aS, aT, ah, aU, ai, aj, F, aV, aW, G, A, l, aX, ak, aY, aZ int32
	var aa, a0, a1, a2, a3, a4, al, u, v, w, a5, h, r, b, c, d int32
	var a6, am, H, a7, a8, n, B, I, ab, a9, ba, bb, an, bc, ao, bd int32
	var be, bf, bg, bh, bi, ap, J, bj, bk, o, C, K, bl, aq, bm, bn int32
	var ar, bo, as, bp, bq, br, bs, bt, bu, at, au, av, aw, ax, ay, L int32
	var N, O, P, Q, x, s, i, t, y, R, az, aA, bv, aB, aC, S int32
	var bw, bx, p, D, T, by, ac, bz, bA, ad, aD, bB, aE, bC, bD, aF int32
	var bE, aG, bF, bG, bH, aH, U, V, W, X, Y, aI, aJ, aK, aL, aM int32
	var bI int32
	ae = 0
	aN = m.G0
	j = aN - 16
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	if l1 == ae {
		goto l
	}
	if l2 != 0 {
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch aO {
	case 0:
		u = k
		v = f
		w = g
		goto a
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	u = k
	v = f
	w = g
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = e
	return a5
b:
	m.StepsLeft = e
	return 2
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch a6 + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		L = r
		N = d
		O = b
		P = c
		Q = h
	}
d:
	x = L
	s = N
	i = O
	t = P
	y = Q
r:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if 2 < uint32(x) {
		goto s
	}
	R = 0
t:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	az = i + R
	if x == R {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(l0+33+aA))) = uint8(bv)
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aA + aB
	R = R + aB
	goto t
o:
	if 3 < uint32(k) {
		G = k
		A = f
		l = g
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj == 0 {
		G = k
		A = f
		l = g
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f) < uint32(F) {
		goto b
	}
	if F == 0 {
		goto v
	}
	base.MemoryCopy(m, g, aj, F)
v:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = aW
	A = f - aV
	l = g + F
e:
	if 3 < uint32(A) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 2
	u = G
	v = A
	w = l
	goto a
n:
	if 3 < uint32(k) {
		E = k
		z = f
		q = g
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if af == 0 {
		E = k
		z = f
		q = g
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f) < uint32(Z) {
		goto b
	}
	if Z == 0 {
		goto x
	}
	base.MemoryCopy(m, g, af, Z)
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = aP
	z = f - ag
	q = g + ag
f:
	if !(3 < uint32(z)) {
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = 2
		u = E
		v = z
		w = q
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aQ)>>2))+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	aT = 15677
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aT)
	ah = 4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aS<<(uint(ah)%32)&240)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = -4
	u = E + ai
	v = z + ai
	w = q + ah
	goto a
w:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	ak = 2
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(ak)%32)))+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	aa = 4
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32((aZ<<(uint(aa)%32)|int32(uint32(a0)>>(uint(aa)%32))&15)&255)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	a3 = 61
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a2<<(uint(ak)%32)&252)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	al = -4
	u = G + al
	v = A + al
	w = l + aa
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI
	*(*int32)(unsafe.Add(a, uint32(l3))) = aJ
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aL
	bI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = e
	return bI
c:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 2
	aI = U
	aJ = V
	aK = X
	aL = Y
	aM = W
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ay = -4
	L = r + aw
	N = at + 4
	O = b + ax
	P = au + ay
	Q = av + ay
	goto d
q:
	if r != 0 {
		goto y
	}
	L = 0
	N = d
	O = b
	P = c
	Q = h
	goto d
p:
	if uint32(r) < 2 {
		L = r
		N = d
		O = b
		P = c
		Q = h
		goto d
	}
	if 3 < uint32(h) {
		n = d
		B = c
		I = h
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am == 0 {
		n = d
		B = c
		I = h
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(c) < uint32(H) {
		goto b
	}
	if H == 0 {
		goto z
	}
	base.MemoryCopy(m, d, am, H)
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = d + H
	B = c - a7
	I = a8
i:
	if uint32(B) < 4 {
		U = r
		V = n
		W = b
		X = B
		Y = I
		goto c
	}
	ab = 2
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(ab)%32)))+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	an = 4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ao = 255
	bd = int32(*(*uint8)(unsafe.Add(a, uint32((bb<<(uint(an)%32)|int32(uint32(bc)>>(uint(an)%32))&15)&ao)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(bd)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32((be<<(uint(ab)%32)|int32(uint32(bf)>>6)&3)&ao)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(bi)
	at = n
	au = B
	av = I
	aw = -2
	ax = ab
	goto h
y:
	if 3 < uint32(h) {
		o = d
		C = c
		K = h
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == 0 {
		o = d
		C = c
		K = h
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(c) < uint32(J) {
		goto b
	}
	if J == 0 {
		goto A
	}
	base.MemoryCopy(m, d, ap, J)
A:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = d + J
	C = c - bj
	K = bk
j:
	if uint32(C) < 4 {
		U = r
		V = o
		W = b
		X = C
		Y = K
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	aq = 2
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aq)%32)))+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	ar = 4
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	as = 255
	bp = int32(*(*uint8)(unsafe.Add(a, uint32((bn<<(uint(ar)%32)|int32(uint32(bo)>>(uint(ar)%32))&15)&as)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32((bq<<(uint(aq)%32)|int32(uint32(br)>>6)&3)&as)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(bu)
	at = o
	au = C
	av = K
	aw = -1
	ax = 1
	goto h
u:
	aI = 0
	aJ = s
	aK = t
	aL = y
	aM = az
	goto g
s:
	if 3 < uint32(y) {
		p = s
		D = t
		T = y
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC == 0 {
		p = s
		D = t
		T = y
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(t) < uint32(S) {
		U = x
		V = s
		W = i
		X = t
		Y = y
		goto c
	}
	if S == 0 {
		goto B
	}
	base.MemoryCopy(m, s, aC, S)
B:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = s + S
	D = t - bw
	T = bx
k:
	if uint32(D) < 4 {
		U = x
		V = p
		W = i
		X = D
		Y = T
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ac = 2
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(ac)%32)))+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ad = 4
	aD = i + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aE = 255
	bC = int32(*(*uint8)(unsafe.Add(a, uint32((bA<<(uint(ad)%32)|int32(uint32(bB)>>(uint(ad)%32))&15)&aE)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = i + ac
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = 3
	bF = int32(*(*uint8)(unsafe.Add(a, uint32((bD<<(uint(ac)%32)|int32(uint32(bE)>>6)&aG)&aE)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bF)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(bH)
	aH = -4
	x = x + -3
	s = p + ad
	i = i + aG
	t = D + aH
	y = T + aH
	goto r
}
func Fn1630(m *base.Module) {
	a := m.StepsLeft
	b := m.M
	var aN, c, x, J, af, K, f, ag, ah, aO, L, y, N, z, O, aP int32
	var o, aQ, aR, e, ai, aS, aj, g, p, q, P, Q, R, S, A, r int32
	var B, d, C, ak, al, am, an, D, E, F, h, G, aT, ao, ap, aU int32
	var aq, aV, ar, T, U, as, at, aW, au, aX, av, V, W, X, Y, i int32
	var s, H, aw, ax, ay, az, j, k, aY, Z, aA, aZ, aB, a0, aC, t int32
	var aD, aE, aF, aG, l, n, a1, aa, aH, a2, aI, a3, aJ, ab, a4, a5 int32
	var a6, u, a7, ac, I, v, ad, aK, ae, w, a8, a9, ba, aL, aM int32
	aN = m.G0
	c = aN - 800
	m.G0 = c
	x = 0
	J = c + 32
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if x != 8 {
			af = 0
			K = af
			f = af
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if f == 64 {
					break
				}
				ag = 16
				ah = 1
				aO = int32(*(*uint8)(unsafe.Add(b, uint32(x<<6+9198400+f&32+K&ag+int32(uint32(f)>>(uint(ah)%32))&15))))
				*(*uint8)(unsafe.Add(b, uint32(J+f))) = uint8(aO)
				K = K + ag
				f = f + ah
				continue
				break
			}
			x = x + 1
			J = J + 64
			continue
		}
		break
		break
	}
	L = c + 96
	y = 0
	N = 11176960
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if y != 4 {
			z = 0
			O = N
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if z == 64 {
					break
				}
				aP = int32(*(*uint8)(unsafe.Add(b, uint32(c+32+y<<7+z))))
				o = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if o == 64 {
						break
					}
					aQ = int32(*(*uint8)(unsafe.Add(b, uint32(L+o))))
					aR = aP<<4 | aQ
					*(*uint8)(unsafe.Add(b, uint32(O+o))) = uint8(aR)
					o = o + 1
					continue
					break
				}
				z = z + 1
				O = O + 64
				continue
				break
			}
			L = L + 128
			y = y + 1
			N = N + 4096
			continue
		}
		break
		break
	}
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e == 64 {
			break
		}
		ai = 255
		*(*uint8)(unsafe.Add(b, uint32(c+736+e))) = uint8(ai)
		aS = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[54]))))
		aj = aS + -1
		*(*uint8)(unsafe.Add(b, uint32(c+544+e))) = uint8(aj)
		*(*uint8)(unsafe.Add(b, uint32(c+608+aj&ai))) = uint8(e)
		e = e + 1
		continue
		break
	}
	g = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if g != 56 {
			a5 = 255
			*(*uint8)(unsafe.Add(b, uint32(c+672+g))) = uint8(a5)
			a6 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[55]))))
			*(*uint8)(unsafe.Add(b, uint32(c+736+a6+-1))) = uint8(g)
			g = g + 1
			continue
		}
		break
		break
	}
	p = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if p != 48 {
			a4 = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[56]))))
			*(*uint8)(unsafe.Add(b, uint32(c+672+a4+-1))) = uint8(p)
			p = p + 1
			continue
		}
		break
		break
	}
	q = 0
	P = c + 544
	Q = c + 608
	R = c + 736
	S = c + 672
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if q != 8 {
			A = q << 10
			r = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if r != 256 {
					d = 0
					C = r << 2
					ak = A + 11201536 + C
					*(*int32)(unsafe.Add(b, uint32(ak))) = d
					al = A + 11193344 + C
					*(*int32)(unsafe.Add(b, uint32(al))) = d
					am = A + 11209728 + C
					*(*int32)(unsafe.Add(b, uint32(am))) = d
					an = A + 11217920 + C
					*(*int32)(unsafe.Add(b, uint32(an))) = d
					D = d
					E = d
					F = d
					h = d
					G = d
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if h == 8 {
							break
						}
						aT = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[57]))))
						if r&aT == 0 {
							V = D
							W = E
							X = F
							Y = G
						} else {
							ao = int32(*(*uint8)(unsafe.Add(b, uint32(Q+h))))
							ap = ao << 2
							if 31 < uint32(ao) {
								aV = *(*int32)(unsafe.Add(b, uint32(ap)+uint32(_consts[58])))
								ar = F | aV
								*(*int32)(unsafe.Add(b, uint32(ak))) = ar
								T = E
								U = ar
							} else {
								aU = *(*int32)(unsafe.Add(b, uint32(ap)+uint32(_consts[59])))
								aq = E | aU
								*(*int32)(unsafe.Add(b, uint32(al))) = aq
								T = aq
								U = F
							}
							as = int32(*(*uint8)(unsafe.Add(b, uint32(P+h))))
							at = as << 2
							if 31 < uint32(as) {
								aX = *(*int32)(unsafe.Add(b, uint32(at)+uint32(_consts[58])))
								av = G | aX
								*(*int32)(unsafe.Add(b, uint32(an))) = av
								V = D
								W = T
								X = U
								Y = av
							} else {
								aW = *(*int32)(unsafe.Add(b, uint32(at)+uint32(_consts[59])))
								au = D | aW
								*(*int32)(unsafe.Add(b, uint32(am))) = au
								V = au
								W = T
								X = U
								Y = G
							}
						}
						D = V
						E = W
						F = X
						h = h + 1
						G = Y
						continue
						break
					}
					r = r + 1
					continue
				}
				break
				break
			}
			B = q << 9
			i = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if i == 128 {
					break
				}
				s = 0
				H = i << 2
				aw = B + 11230208 + H
				*(*int32)(unsafe.Add(b, uint32(aw))) = s
				ax = B + 11226112 + H
				*(*int32)(unsafe.Add(b, uint32(ax))) = s
				ay = s
				az = s
				j = s
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					k = j + 1
					if k == 8 {
						break
					}
					aY = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[60]))))
					if i&aY == 0 {
						j = k
						continue
					}
					Z = int32(*(*uint8)(unsafe.Add(b, uint32(R+k+-1))))
					if Z == 255 {
						j = k
						continue
					}
					aA = Z << 2
					if 27 < uint32(Z) {
						a0 = *(*int32)(unsafe.Add(b, uint32(aA)+uint32(_consts[61])))
						aC = ay | a0
						*(*int32)(unsafe.Add(b, uint32(aw))) = aC
						ay = aC
						j = k
						continue
					}
					aZ = *(*int32)(unsafe.Add(b, uint32(aA)+uint32(_consts[62])))
					aB = az | aZ
					*(*int32)(unsafe.Add(b, uint32(ax))) = aB
					az = aB
					j = k
					continue
					break
				}
				t = 0
				aD = B + 11238400 + H
				*(*int32)(unsafe.Add(b, uint32(aD))) = t
				aE = B + 11234304 + H
				*(*int32)(unsafe.Add(b, uint32(aE))) = t
				aF = t
				aG = t
				l = t
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					n = l + 1
					if n == 8 {
						break
					}
					a1 = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[60]))))
					if i&a1 == 0 {
						l = n
						continue
					}
					aa = int32(*(*uint8)(unsafe.Add(b, uint32(S+n+-1))))
					if aa == 255 {
						l = n
						continue
					}
					aH = aa << 2
					if 23 < uint32(aa) {
						a3 = *(*int32)(unsafe.Add(b, uint32(aH)+uint32(_consts[63])))
						aJ = aF | a3
						*(*int32)(unsafe.Add(b, uint32(aD))) = aJ
						aF = aJ
						l = n
						continue
					}
					a2 = *(*int32)(unsafe.Add(b, uint32(aH)+uint32(_consts[64])))
					aI = aG | a2
					*(*int32)(unsafe.Add(b, uint32(aE))) = aI
					aG = aI
					l = n
					continue
					break
				}
				i = i + 1
				continue
				break
			}
			ab = 8
			q = q + 1
			P = P + ab
			Q = Q + ab
			R = R + ab
			S = S + 7
			continue
		}
		break
		break
	}
	u = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if u == 32 {
			break
		}
		a7 = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[65]))))
		*(*uint8)(unsafe.Add(b, uint32(c+a7+-1))) = uint8(u)
		u = u + 1
		continue
		break
	}
	ac = c
	I = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if I == 4 {
			break
		}
		v = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if v == 256 {
				break
			}
			ad = 0
			aK = I<<10 + 11242496 + v<<2
			*(*int32)(unsafe.Add(b, uint32(aK))) = ad
			ae = ad
			w = ad
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if w == 8 {
					break
				}
				a8 = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[57]))))
				if v&a8 == 0 {
					aM = ae
				} else {
					a9 = int32(*(*uint8)(unsafe.Add(b, uint32(ac+w))))
					ba = *(*int32)(unsafe.Add(b, uint32(a9<<2)+uint32(_consts[59])))
					aL = ae | ba
					*(*int32)(unsafe.Add(b, uint32(aK))) = aL
					aM = aL
				}
				ae = aM
				w = w + 1
				continue
				break
			}
			v = v + 1
			continue
			break
		}
		ac = ac + 8
		I = I + 1
		continue
		break
	}
	m.G0 = c + 800
	m.StepsLeft = a
	return
}
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aO, c, aP, d, i, F, aa, o, j, G, H, ab, ac, ad, aQ, ae int32
	var aR, af, aS, I, J, K, ag, ah, aT, aU, aV, aW, aX, L, ai, aj int32
	var aY, aZ, ak, al, am, a0, a1, an, N, O, P, ao, ap, a2, a3, a4 int32
	var a5, Q, aq, ar, a6, a7, a8, as, at, a9, ba, bb, R, S, x, au int32
	var bc, av, bd, aw, y, be, ax, T, U, V, W, ay, az, bf, bg, bh int32
	var bi, bj, bk, aA, z, X, bl, bm, aB, bn, bo, bp, Y, p, aC, aD int32
	var A, aE, bq, q, r, e, s, k, l, g, B, C, t, aF, br, aG int32
	var h, bs, bt, bu, u, n, Z, D, aH, bv, bw, bx, aI, aJ, v, E int32
	var by, aK, bz, aL, aM, bA, bB, bC, aN, bD, w, bE, bF, bG, bH, bI int32
	var f int32
	_ = bI
	aO = m.G0
	c = aO - 4240
	m.G0 = c
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(l3))))
	d = l1
	i = l3
	F = aP
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F&65535 == 0 {
		goto q
	}
	aa = 0
	o = F
	j = aa
	G = aa
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = d + j
	ab = o & 65535
	if ab == 0 {
		goto j
	}
	if ab == 47 {
		goto j
	}
	if uint32(l2) < uint32(H+2) {
		goto g
	}
	*(*uint16)(unsafe.Add(b, uint32(H))) = uint16(o)
	if -1 < base.I32_extend16_s(o) {
		goto s
	}
	ac = 1
t:
	ad = 2
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(i+j+ad))))
	o = aQ
	j = j + ad
	G = ac
	goto r
a:
	m.G0 = c + 4240
	m.StepsLeft = a
	return f
e:
	f = 0
	goto a
g:
	f = 1
	goto a
u:
	if uint32(l2) < uint32(d) {
		f = 1
		goto a
	}
	aw = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(aw)
	*(*int32)(unsafe.Add(b, _consts[66])) = aw
	m.StepsLeft = a - 1
	y = Fn1716(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if y != 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l4)+24))
	if ax == 0 {
		goto e
	}
	T = -2
	U = l0
	V = c + 144
	W = 4096
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W == 0 {
		az = 1
		goto x
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(ay)
	if ay != 0 {
		U = U + 2
		V = V + 1
		W = W + -1
		goto w
	}
	az = 0
x:
	if az != 0 {
		f = T
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	bg = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c+144, bf)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		f = T
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if bi&4 == 0 {
		goto e
	}
	f = T
	goto a
j:
	if G != 0 {
		goto u
	}
	R = i + j
	S = o
	x = H
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if S&65535 == 47 {
		goto z
	}
	d = x
	i = R
	F = S
	goto p
q:
	ae = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(ae)
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+13)))
	if aR&32 == ae {
		goto k
	}
	af = *(*int32)(unsafe.Add(b, uint32(l5)+4))
	*(*int32)(unsafe.Add(b, uint32(l5)+4)) = af + 1
	if uint32(af) < 2048 {
		goto k
	}
	aS = 0
	*(*int32)(unsafe.Add(b, _consts[66])) = aS
	*(*int32)(unsafe.Add(b, uint32(d))) = 47
	f = -1
	goto a
s:
	ac = G
	goto t
k:
	I = l0
	J = c + 144
	K = 4096
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == 0 {
		ah = 1
		goto B
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(ag)
	if ag != 0 {
		I = I + 2
		J = J + 1
		K = K + -1
		goto A
	}
	ah = 0
B:
	if ah != 0 {
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if aT&64 == 0 {
		goto C
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l4)+40))
	m.StepsLeft = a - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c+144, c)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	al = aV
D:
	if al != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	if am&8 == 0 {
		goto c
	}
	a0 = int32(*(*uint16)(unsafe.Add(b, uint32(d+-2))))
	if a0 == 47 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	an = a1 & 61440
	if an == 16384 {
		goto E
	}
	if an != 40960 {
		goto c
	}
	N = l0
	O = c + 144
	P = 4096
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P == 0 {
		ap = 1
		goto G
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(ao)
	if ao != 0 {
		N = N + 2
		O = O + 1
		P = P + -1
		goto F
	}
	ap = 0
G:
	if ap != 0 {
		goto c
	}
	if am&64 == 0 {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(l4)+44))
	m.StepsLeft = a - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c+144, c)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	at = a3
I:
	if at != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if a9&61440 != 16384 {
		goto c
	}
E:
	if uint32(l2) < uint32(d+2) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 47
c:
	ba = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	*(*int32)(unsafe.Add(b, uint32(l4)+4)) = ba + 1
	m.StepsLeft = a - 1
	bb = Fn1711(m, l0, l4, l5, c)
	b = m.M
	a = m.StepsLeft
	f = bb
	goto a
C:
	aX = m.G0
	L = aX - 16
	m.G0 = L
	m.StepsLeft = a - 1
	ai = Fn7001(m, c+144, L+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	aj = -1
	if ai != aj {
		goto J
	}
	*(*int32)(unsafe.Add(b, _consts[66])) = 44
	ak = aj
K:
	m.G0 = L + 16
	al = ak
	goto D
b:
	m.StepsLeft = a
	return 0
J:
	aY = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	aZ = Fn6992(m, ai, aY, c, 1)
	b = m.M
	a = m.StepsLeft
	ak = aZ
	goto K
H:
	a5 = m.G0
	Q = a5 - 16
	m.G0 = Q
	m.StepsLeft = a - 1
	aq = Fn7001(m, c+144, Q+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	ar = -1
	if aq != ar {
		goto L
	}
	*(*int32)(unsafe.Add(b, _consts[66])) = 44
	as = ar
M:
	m.G0 = Q + 16
	at = as
	goto I
L:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	a8 = Fn6992(m, aq, a7, c, a6)
	b = m.M
	a = m.StepsLeft
	as = a8
	goto M
z:
	au = x + 2
	if uint32(l2) < uint32(au) {
		goto g
	}
	bc = 47
	*(*uint16)(unsafe.Add(b, uint32(x))) = uint16(bc)
	av = R + 2
	bd = int32(*(*uint16)(unsafe.Add(b, uint32(av))))
	R = av
	S = bd
	x = au
	goto y
v:
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if bj&64 == 0 {
		aA = 466
		goto N
	}
	bk = *(*int32)(unsafe.Add(b, uint32(l4)+32))
	aA = bk
N:
	z = i + j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	X = m.T0[aA].(func(*base.Module, int32) int32)(m, y)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if X != 0 {
		goto O
	}
	w = 0
i:
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+12)))
	if bE&64 == 0 {
		goto P
	}
	bF = *(*int32)(unsafe.Add(b, uint32(l4)+28))
	m.StepsLeft = a - 1
	m.T0[bF].(func(*base.Module, int32))(m, y)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	f = w
	goto a
Q:
	w = aN
	goto i
O:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+13)))
	if bm&32 == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	*(*int32)(unsafe.Add(b, uint32(l5)+8)) = aB + 1
	if !(uint32(aB) < 16384) {
		bn = 0
		*(*int32)(unsafe.Add(b, _consts[66])) = bn
		*(*int32)(unsafe.Add(b, uint32(d))) = 47
		w = -1
		goto i
	}
R:
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(X)+9)))
	if bo != 46 {
		goto S
	}
	bp = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if bp != 46 {
		goto h
	}
S:
	Y = X + 9
	p = d
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(p) {
		A = p
		goto U
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(aC)
	aD = p + 2
	if aC != 0 {
		Y = Y + 1
		p = aD
		goto T
	}
	A = aD
U:
	if uint32(l2) <= uint32(A) {
		goto V
	}
	aE = 0
	q = i
	r = aE
	e = d
	s = aE
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = q
	l = r
	g = s
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(z) <= uint32(k) {
		goto X
	}
	B = k + 2
	C = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	if C == 32810 {
		goto Y
	}
	if C == 32831 {
		goto Z
	}
	if C != 32859 {
		goto aa
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if t == 0 {
		goto d
	}
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(k)+2)))
	br = base.B2i32(aF == 32801)
	if aF == 32801 {
		goto ab
	}
	aG = B
ac:
	u = aG
	n = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = u + 2
	D = int32(*(*uint16)(unsafe.Add(b, uint32(u))))
	if D == 32826 {
		goto ad
	}
	if D == 32861 {
		goto ae
	}
	v = Z
	E = n
af:
	by = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	if by == 32813 {
		goto ag
	}
	if D == t {
		goto ah
	}
	aK = E
ai:
	u = v
	n = aK
	goto l
V:
	bq = 0
	*(*uint16)(unsafe.Add(b, uint32(A))) = uint16(bq)
	w = 1
	goto i
m:
	m.StepsLeft = a - 1
	aN = Fn1710(m, l0, A+-2, l2, z, l4, l5)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if aN == 0 {
		goto h
	}
	goto Q
aj:
	bC = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(bC)
	goto h
n:
	goto aj
d:
	if g != 0 {
		q = l
		r = l
		e = g
		s = g
		goto f
	}
	goto n
X:
	bB = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bB == 0 {
		goto m
	}
	goto d
aa:
	bA = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bA == C {
		q = B
		r = l
		e = e + 2
		s = g
		goto f
	}
	goto d
Z:
	bu = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bu != 0 {
		q = B
		r = l
		e = e + 2
		s = g
		goto f
	}
	goto d
Y:
	h = B
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(z) <= uint32(h) {
		goto o
	}
	bs = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	if bs != 32810 {
		goto o
	}
	h = h + 2
	goto ak
ab:
	aG = k + 4
	goto ac
o:
	if z == h {
		goto m
	}
	bt = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if bt == 0 {
		goto n
	}
	k = h
	l = h + -2
	g = e + 2
	goto W
ae:
	if n == br {
		goto d
	}
	q = Z
	r = l
	e = e + 2
	s = g
	goto f
ad:
	aH = int32(*(*uint16)(unsafe.Add(b, uint32(Z))))
	if 11 < uint32(aH) {
		aJ = n
		goto al
	}
	bv = *(*int32)(unsafe.Add(b, uint32(aH<<3)+uint32(_consts[68])))
	m.StepsLeft = a - 1
	bw = m.T0[bv].(func(*base.Module, int32) int32)(m, t)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if bw != 0 {
		goto am
	}
	aI = n
an:
	aJ = aI
al:
	v = u + 4
	E = aJ
	goto af
am:
	aI = 1
	goto an
ag:
	if uint32(t) < uint32(D) {
		aM = E
		goto ao
	}
	bz = int32(*(*uint16)(unsafe.Add(b, uint32(v)+2)))
	if uint32(bz) < uint32(t) {
		goto ap
	}
	aL = 1
aq:
	aM = aL
ao:
	u = v + 4
	n = aM
	goto l
ah:
	aK = 1
	goto ai
ap:
	aL = E
	goto aq
P:
	m.StepsLeft = a - 1
	bH = Fn6921(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bI = Fn6946(m, bH)
	b = m.M
	a = m.StepsLeft
	f = w
	goto a
}
func Fn1762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, f, h, Z, q, aa, ab, ac, ad, ae, af, z, ag, j, ah int32
	var ai, aj, ak, A, B, al, am, an, r, C, D, ao, E, F, G, ap int32
	var aq, ar, as, H, k, I, at, au, l, J, n, i, av, aw, ax, ay int32
	var az, aA, aB, aC, K, aD, s, aE, aF, aG, aH, t, aI, e, aJ, aK int32
	var aL, u, aM, aN, aO, L, N, aP, aQ, aR, aS, aT, aU, O, aV, o int32
	var aW, aX, aY, aZ, P, Q, a0, a1, a2, v, R, S, a3, T, U, V int32
	var a4, a5, a6, a7, W, p, a8, a9, w, ba, bb, x, g, bc, bd, be int32
	var bf, bg, bh, bi, bj, X, bk, y, bl, bm, bn, bo, bp, bq, br, bs int32
	var d int32
	var bt, bu, bv, bw, bx, by, bz int64
	Y = m.G0
	c = Y - 160
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 + -1 {
	case 0, 1, 2, 3:
		goto m
	default:
		d = -2
	case 5:
		goto n
	case 9:
		goto o
	case 11:
		goto p
	}
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 1
	w = 4
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	if l1 != w {
		goto q
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*uint32)(unsafe.Add(a, uint32(c)+128)) = uint32(bx)
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = ba
f:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = x
r:
	m.StepsLeft = b - 1
	g = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+33)) = uint8(bd)
	by = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bz
	be = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	bg = Fn4820(m, bf, g, c+96, 3, c+112)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bi&64 != 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	X = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
g:
	y = -1
	if bg != y {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bn + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8568484, c+80)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = y
	goto b
o:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(aK)
	bv = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(e)+23)) = bw
	if l2 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = e
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = 0
	m.StepsLeft = b - 1
	aM = Fn3537(m, c+112, aL, 2, u, u, u)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+112)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = aM + -1
	goto b
n:
	l = l2 & 4
	J = l2 & -5
	switch J + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if J != 8 {
		n = l
		goto c
	}
	n = l | 3
c:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = n
	m.StepsLeft = b - 1
	i = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+27)) = uint8(aw)
	bu = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bu
	ax = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(i)+23)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	az = Fn4820(m, ay, i, c+112, 1, c+96)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aB&64 != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	K = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
	s = -1
	if az != s {
		goto w
	}
	if l2 != 0 {
		goto x
	}
	d = 0
	goto b
p:
	m.StepsLeft = b - 1
	h = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+26)) = uint8(q)
	bt = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bt
	aa = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	ac = Fn4820(m, ab, h, c+112, q, q)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ae&64 != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	z = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	j = -1
	if ac != j {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8530292, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		d = j
		goto b
	}
a:
	m.StepsLeft = b
	return 0
y:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch A {
	case 0:
		d = j
		goto b
	default:
	case 2, 3:
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	r = c + 112
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if C != 10 {
		E = r
		F = C
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	F = ao
A:
	G = F & 255
	switch G {
	case 0:
		H = 8464064
		goto j
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 8:
		goto D
	}
	m.StepsLeft = b - 1
	as = Fn3416(m, G)
	a = m.M
	b = m.StepsLeft
	k = as
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	I = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an + I
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8458336, c+I)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+112)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = j
	goto b
z:
	if A == 3 {
		goto E
	}
	B = 0
F:
	d = B
	goto b
E:
	B = -1
	goto F
j:
	k = H
	goto d
C:
	H = 8477836
	goto j
B:
	k = 8481809
	goto d
D:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	k = ar + 16
	goto d
v:
	n = l | 2
	goto c
u:
	n = l | 1
	goto c
w:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if t == 0 {
		d = s
		goto b
	}
	if t&254 != 2 {
		goto G
	}
	d = base.B2i32(t == 2)
	goto b
x:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8568593, c+32)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = s
	goto b
G:
	m.StepsLeft = b - 1
	Fn5095(m, c+112)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = -2
	goto b
t:
	L = -1
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = L
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = N
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	aR = Fn4820(m, aQ, e, c+112, 1, c+96)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aT&64 != 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	O = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
k:
	o = -1
	if aR != o {
		goto I
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aY + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8568666, c+48)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = o
	goto b
I:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch P {
	case 0:
		d = o
		goto b
	default:
	case 2, 3:
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	v = c + 112
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if R != 10 {
		T = v
		U = R
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	T = S + 8
	U = a3
K:
	V = U & 255
	switch V {
	case 0:
		W = 8464064
		goto l
	default:
	case 2:
		goto L
	case 3:
		goto M
	case 8:
		goto N
	}
	m.StepsLeft = b - 1
	a7 = Fn3416(m, V)
	a = m.M
	b = m.StepsLeft
	p = a7
e:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a2 + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8458388, c+64)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+112)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	d = o
	goto b
J:
	if P != 3 {
		goto O
	}
	Q = 0
P:
	d = Q
	goto b
O:
	Q = -1
	goto P
l:
	p = W
	goto e
M:
	W = 8477836
	goto l
L:
	p = 8481809
	goto e
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	p = a6 + 16
	goto e
q:
	if l1&-2 != 2 {
		goto r
	}
	if l3 == 0 {
		x = 1024
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = bb
	goto f
s:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if bp == 0 {
		d = y
		goto b
	}
	m.StepsLeft = b - 1
	bq = Fn5140(m, c+96)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+96)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = bq + -1
	goto b
}
func Fn1784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, c, d, aw, C, D, ax, E, ay, az, F, k, aA, l, G, H int32
	var I, J, aB, aC, K, aD, aE, aF, n, aG, aH, L, aI, aJ, aK, N int32
	var aL, aM, aN, aO, f, g, t, O, P, Q, R, aP, aQ, S, aR, aS int32
	var aT, u, aU, aV, T, e, aW, aX, U, aY, aZ, a0, a1, V, a2, a3 int32
	var a4, W, v, a5, a6, a7, i, X, Y, a8, a9, ba, bb, bc, Z, bd int32
	var be, w, bf, x, aa, ab, ac, ad, bg, bh, ae, bi, bj, bk, o, af int32
	var bl, bm, bn, ag, j, bo, bp, ah, bq, br, bs, bt, ai, bu, aj, p int32
	var y, ak, al, am, an, ao, bv, bw, ap, bx, by, bz, z, bA, bB, q int32
	var bC, A, aq, ar, bD, as, bE, h, bF, bG, B, bH, r, bI, at, bJ int32
	var au, bK, bL, s int32
	var bM, bN, bO, bP int64
	av = m.G0
	c = av - 288
	m.G0 = c
	if l1 != 7 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch aw {
	case 0:
		goto m
	case 1, 4:
		goto n
	default:
	case 3:
		goto o
	}
l:
	m.StepsLeft = b - 1
	bK = Fn1783(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	s = bK
f:
	m.G0 = c + 288
	m.StepsLeft = b
	return s
o:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = y
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ak == y {
		q = y
		goto g
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if am == al {
		q = al
		goto g
	}
	an = 8407716
	ao = 8394296
	bv = *(*int32)(unsafe.Add(a, uint32(am)+8))
	m.StepsLeft = b - 1
	bw = Fn7221(m, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ap = Fn5196(m, bv, an, bw)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto p
	}
	z = 0
q:
	if z == 0 {
		q = 0
		goto g
	}
	m.StepsLeft = b - 1
	bA = Fn5140(m, z)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	q = bA
g:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aq = 31
	ar = 0 - A&1
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	as = Fn1801(m, bC, A<<30>>(uint(aq)%32)&(l3+56), ar&(l3+48), ar&(l3+52), bD, A<<29>>(uint(aq)%32)&(l3+60), l3+68, q)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if as == -1 {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	B = Fn2922(m, bG, h, 0, 8558101)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = B
	if B == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(B)+92)) = r
	if r == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bI + 1
h:
	at = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if bJ != 0 {
		goto r
	}
	au = -1
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = au
	s = at
	goto f
m:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 9205760 {
		goto t
	}
	if X != 9205796 {
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, _consts[66])) = 52
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	Y = -1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if a8&4 == 0 {
		p = Y
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	bb = Fn1803(m, ba, c+16, 256)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bb
	if a9 == 9205760 {
		goto v
	}
	Z = 8462045
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	m.StepsLeft = b - 1
	bd = Fn5314(m, 0, 8429217, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = bd
	p = Y
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = p
	s = 0
	goto f
n:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 9205760 {
		goto x
	}
	if D != 9205796 {
		goto y
	}
x:
	*(*int32)(unsafe.Add(a, _consts[66])) = 52
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if ax&4 == 0 {
		goto z
	}
	E = 0
	m.StepsLeft = b - 1
	ay = Fn5314(m, E, 8407694, E)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = ay
z:
	i = -1
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = i
	s = 0
	goto f
j:
	if v < 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a6 != 4 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 == 26 {
		i = 1
		goto c
	}
k:
	i = v
	goto c
y:
	F = -1
	m.StepsLeft = b - 1
	k = Fn1786(m, l3, c+16)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if k == 0 {
		i = F
		goto c
	}
	l = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if G == l {
		f = l
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if H == 0 {
		f = l
		goto d
	}
	I = 8407716
	J = 8448298
	aB = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.StepsLeft = b - 1
	aC = Fn7221(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn5196(m, aB, I, aC)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto A
	}
	n = 0
B:
	if n == 0 {
		f = l
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aG == 6 {
		goto C
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if aH&4 == 0 {
		goto D
	}
	L = 0
	m.StepsLeft = b - 1
	aI = Fn5314(m, L, 8557294, L)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = aI
D:
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		i = F
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 9205796 {
		e = g
		goto b
	}
	if t == 9205724 {
		e = g
		goto b
	}
	if t == 9205760 {
		e = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if O == 0 {
		e = g
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if P == 0 {
		e = g
		goto b
	}
	Q = 8407716
	R = 8394296
	aP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	m.StepsLeft = b - 1
	aQ = Fn7221(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	S = Fn5196(m, aP, Q, aQ)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto E
	}
	u = 0
F:
	if u == 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	aU = Fn5140(m, u)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto G
	}
	T = 1
H:
	e = T
b:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aX == 9205724 {
		goto I
	}
	U = 6
J:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+284)))
	m.StepsLeft = b - 1
	V = Fn1802(m, k, aW, U, base.B2i32(aY == 4), aZ, a0<<29>>31&(l3+60), c+12, f, a1, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+68)) = a3
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	W = -1
	if V == W {
		goto K
	}
	v = 0
L:
	if f == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
A:
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	aE = Fn7221(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aF = Fn5196(m, aD, J, aE)
	a = m.M
	b = m.StepsLeft
	n = aF
	goto B
C:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	m.StepsLeft = b - 1
	aN = Fn1787(m, N+16, aL, c+284, int32(uint32(aM)>>2)&1, l3+60)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = aN
	goto d
E:
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	aS = Fn7221(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aT = Fn5196(m, aR, R, aS)
	a = m.M
	b = m.StepsLeft
	u = aT
	goto F
G:
	T = 33
	goto H
I:
	U = 5
	goto J
K:
	v = W
	goto L
u:
	m.StepsLeft = b - 1
	w = Fn1786(m, l3, c+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if w != 0 {
		goto M
	}
	p = -1
	goto i
v:
	Z = 8581403
	goto w
M:
	x = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aa == 0 {
		j = x
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ab == 0 {
		j = x
		goto e
	}
	ac = 8407716
	ad = 8391696
	bg = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	m.StepsLeft = b - 1
	bh = Fn7221(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ae = Fn5196(m, bg, ac, bh)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto N
	}
	o = 0
O:
	if o == 0 {
		j = x
		goto e
	}
	af = 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bl == af {
		j = af
		goto e
	}
	m.StepsLeft = b - 1
	bm = Fn5140(m, o)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto P
	}
	ag = 9
Q:
	j = ag
e:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bp == 9205724 {
		goto R
	}
	ah = 6
S:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	m.StepsLeft = b - 1
	br = Fn1796(m, w, bo, ah, j, bq<<29>>31&(l3+60), c+284)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ai = -1
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == ai {
		goto T
	}
	aj = 0
U:
	p = aj
	goto i
N:
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	bj = Fn7221(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bk = Fn5196(m, bi, ad, bj)
	a = m.M
	b = m.StepsLeft
	o = bk
	goto O
P:
	ag = 25
	goto Q
R:
	ah = 5
	goto S
T:
	aj = ai
	goto U
p:
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	by = Fn7221(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bz = Fn5196(m, bx, ao, by)
	a = m.M
	b = m.StepsLeft
	z = bz
	goto q
r:
	au = at
	goto s
}
func Fn1892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aK, c, p, ae, af, ag, C, ah, e, h, i, d, g, D, ai int32
	var j, s, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aj, aU, aV, aW, aX int32
	var y, k, aY, aZ, t, a0, a1, a2, a3, a4, a5, a6, a7, a8, ak, a9 int32
	var ba, bb, bc, z, al, q, E, F, am, G, bd, an, ao, be, bf, bg int32
	var bh, H, bi, ap, bj, bk, bl, bm, l, bn, bo, u, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, aq, by, bz, bA, bB, A, n, v, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, ar, bL, bM, bN, bO, B, I, J, bP, bQ int32
	var bR, bS, K, L, bT, as, at, bU, au, bV, bW, bX, av, aw, N, O int32
	var bY, P, Q, R, S, T, U, ax, ay, r, f, w, o, V, W, bZ int32
	var az, b0, b1, b2, b3, X, Y, b4, aA, aB, b5, aC, b6, b7, b8, Z int32
	var b9, aD, ca, cb, cc, cd, ce, aa, cf, cg, ab, ac, ch, aE, aF, ci int32
	var aG, cj, ck, cl, cm, aH, aI, aJ, cn, co, ad int32
	x = 0
	aK = m.G0
	c = aK - 32
	m.G0 = c
	p = l1
	ae = x
	af = x
	ag = x
	C = x
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(p) {
		goto e
	}
	if ag&1 != 0 {
		goto v
	}
	ah = 0
	e = p
	h = ae
	i = af
	d = ah
	g = C
	D = ah
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ai + -46 {
	case 0:
		goto x
	default:
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto y
	case 12:
		goto z
	case 19, 20, 21, 22, 23, 24:
		goto A
	case 47:
		goto B
	case 51, 52, 53, 54, 55, 56:
		goto C
	}
c:
	m.StepsLeft = b - 1
	Fn1889(m, l0, e, l3)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
b:
	ad = 0
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return ad
d:
	m.StepsLeft = b - 1
	Fn1889(m, l0, o, l3)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	Fn1889(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
v:
	ay = 0
	r = 1
	f = ay
	w = ay
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = p + w
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch V + -46 {
	case 0:
		goto E
	case 1:
		goto d
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	}
	if V != 93 {
		goto d
	}
	if r != 3 {
		goto d
	}
	if f&-5 == 0 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if f < 2 {
		goto m
	}
	if Z != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1889(m, l0, p-f+w, l3)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
j:
	ax = P + 1
	if uint32(ax) < uint32(l2) {
		e = ax
		h = Q
		i = R
		d = S
		g = T
		D = U
		goto w
	}
	goto e
k:
	bY = ai + O
	*(*uint8)(unsafe.Add(a, uint32(c+28+d))) = uint8(bY)
	P = e
	Q = h
	R = i
	S = d + 1
	T = g
	U = N
	goto j
n:
	K = c + 28
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	switch d + -1 {
	case 0:
		au = L
		goto G
	case 1:
		goto H
	default:
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	as = 2
	at = bT*10 + L*100
I:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(K+as))))
	au = at + bU
G:
	bV = au & 255
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+28))
	*(*uint8)(unsafe.Add(a, uint32(bX)+12)) = uint8(bV)
	av = 1
	aw = e + av
	if uint32(aw) < uint32(l2) {
		p = aw
		ae = h
		af = i
		ag = av
		C = g
		goto u
	}
	goto e
B:
	if h != 0 {
		goto J
	}
	if i != 7 {
		goto c
	}
	if d <= 0 {
		goto c
	}
	l = c + 28
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	u = bo + 14
	switch d + -1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	default:
	}
O:
	I = g
o:
	J = I << 1
	if J == 0 {
		goto P
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	base.MemoryCopy(m, bQ-J+16, c+14, J)
P:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = e
	ad = e + 1
	goto l
x:
	if 6 < i+h {
		goto c
	}
	if base.B2i32(h == 0)&base.B2i32(i < 6) != 0 {
		goto c
	}
	if D != 0 {
		goto c
	}
	if d&-5 == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if d < 2 {
		goto p
	}
	if H != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1889(m, l0, e-d, l3)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
z:
	if d < 1 {
		q = i
		E = d
		F = g
		goto Q
	}
	if h == 0 {
		goto R
	}
	j = c + 28
	s = c + 14 + g<<1
	switch d + -1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	default:
	}
W:
	al = g + 1
X:
	q = i + 1
	E = 0
	F = al
Q:
	if 8-h <= q {
		goto c
	}
	if l2-e <= 1 {
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if am != 58 {
		goto Y
	}
	G = e + 1
	if h == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1889(m, l0, G, l3)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
y:
	if d == 4 {
		goto c
	}
	N = D
	O = 208
	goto k
A:
	if d == 4 {
		goto c
	}
	N = 1
	O = 201
	goto k
C:
	if d == 4 {
		goto c
	}
	N = 1
	O = 169
	goto k
R:
	k = c + 28
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	t = aZ + i<<1
	switch d + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	default:
	}
ae:
	al = g
	goto X
f:
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(y)
	goto W
V:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aj = 4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aV = aT<<(uint(aj)%32) + aU
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	y = aW<<(uint(aj)%32) + aX
	goto f
U:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	y = aR<<4 + aS
	goto f
T:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	y = aO<<4 + aP
	goto f
S:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = aM
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(z)
	goto ae
ad:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ak = 4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	ba = a8<<(uint(ak)%32) + a9
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	z = bb<<(uint(ak)%32) + bc
	goto g
ac:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	z = a6<<4 + a7
	goto g
ab:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	z = a3<<4 + a4
	goto g
aa:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	z = a1
	goto g
Y:
	if q == 0 {
		goto c
	}
	if am == 93 {
		goto c
	}
	P = e
	Q = h
	R = q
	S = E
	T = F
	U = 0
	goto j
Z:
	an = q << 1
	ao = 16 - an
	if ao == 0 {
		goto af
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+28))
	base.MemoryFill(m, bf+an, int32(0), ao)
af:
	if l2-G <= 1 {
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bg == 58 {
		goto ag
	}
	P = G
	Q = 1
	R = q
	S = E
	T = F
	U = 0
	goto j
a:
	m.StepsLeft = b
	return 0
ag:
	m.StepsLeft = b - 1
	Fn1889(m, l0, e+2, l3)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
p:
	if d != 3 {
		goto n
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	if uint32(ap*10+H*100+bj) < 256 {
		goto n
	}
	if uint32(H) < 3 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1889(m, l0, e+-3, l3)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
ah:
	if uint32(ap) < 6 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1889(m, l0, e+-2, l3)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
ai:
	m.StepsLeft = b - 1
	Fn1889(m, l0, e+-1, l3)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
J:
	if d < 1 {
		I = g
		goto o
	}
	if 7 <= i {
		goto c
	}
	n = c + 28
	v = c + 14 + g<<1
	switch d + -1 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	default:
	}
an:
	I = g + 1
	goto o
h:
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(A)
	goto O
N:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aq = 4
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bz = bx<<(uint(aq)%32) + by
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	A = bA<<(uint(aq)%32) + bB
	goto h
M:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	A = bv<<4 + bw
	goto h
L:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	A = bs<<4 + bt
	goto h
K:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	A = bq
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(B)
	goto an
am:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ar = 4
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	bM = bK<<(uint(ar)%32) + bL
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	B = bN<<(uint(ar)%32) + bO
	goto i
al:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	B = bI<<4 + bJ
	goto i
ak:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	B = bF<<4 + bG
	goto i
aj:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = bD
	goto i
H:
	as = 1
	at = L * 10
	goto I
q:
	aJ = w + 1
	if l2-p != aJ {
		r = aH
		f = aI
		w = aJ
		goto D
	}
	goto e
ao:
	cm = V + -48
	*(*uint8)(unsafe.Add(a, uint32(c+28+f))) = uint8(cm)
	aH = r
	aI = f + 1
	goto q
E:
	if r == 4 {
		goto d
	}
	if f&-5 == 0 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if f < 2 {
		goto r
	}
	if W != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1889(m, l0, p-f+w, l3)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
F:
	if f != 4 {
		goto ao
	}
	goto d
r:
	if f != 3 {
		goto s
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	if uint32(az*10+W*100+b0) < 256 {
		goto s
	}
	if uint32(W) < 3 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1889(m, l0, o+-3, l3)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
s:
	X = c + 28
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch f + -1 {
	case 0:
		aC = Y
		goto aq
	case 1:
		goto ar
	default:
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	aA = 2
	aB = b4*10 + Y*100
as:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(X+aA))))
	aC = aB + b5
aq:
	b6 = aC & 255
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+28))
	*(*uint8)(unsafe.Add(a, uint32(b8+r+12))) = uint8(b6)
	aH = r + 1
	aI = 0
	goto q
ap:
	if uint32(az) < 6 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1889(m, l0, o+-2, l3)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
at:
	m.StepsLeft = b - 1
	Fn1889(m, l0, o+-1, l3)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
ar:
	aA = 1
	aB = Y * 10
	goto as
m:
	if f != 3 {
		goto t
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	if uint32(aD*10+Z*100+ca) < 256 {
		goto t
	}
	if uint32(Z) < 3 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1889(m, l0, o+-3, l3)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
t:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+20)) = o
	aa = C << 1
	if aa == 0 {
		goto av
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+28))
	base.MemoryCopy(m, cg-aa+12, c+14, aa)
av:
	ab = c + 28
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	switch f + -1 {
	case 0:
		aG = ac
		goto aw
	case 1:
		goto ax
	default:
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	aE = 2
	aF = ch*10 + ac*100
ay:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ab+aE))))
	aG = aF + ci
aw:
	cj = aG & 255
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+28))
	*(*uint8)(unsafe.Add(a, uint32(cl)+15)) = uint8(cj)
	ad = o + 1
	goto l
au:
	if uint32(aD) < 6 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1889(m, l0, o+-2, l3)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
az:
	m.StepsLeft = b - 1
	Fn1889(m, l0, o+-1, l3)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
ax:
	aE = 1
	aF = ac * 10
	goto ay
}
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, v, as, j, w, x, y, at, z, A, au, av, aw, ax, k int32
	var ay, az, B, aA, aB, C, aC, D, aD, E, F, aE, aF, G, H, I int32
	var J, l, e, f, K, c, aG, L, N, g, d, aH, aI, n, o, O int32
	var aJ, P, Q, R, aK, S, aL, aM, aN, T, U, p, aO, V, aP, W int32
	var X, aQ, q, aR, Y, aS, Z, aa, aT, r, aU, ab, aV, ac, ad, aW int32
	var s, aX, ae, aY, af, ag, aZ, ah, ai, aj, a0, ak, al, a1, a2, a3 int32
	var t, a4, am, an, ao, a5, ap, aq, a6, a7, a8, ar, a9, u int32
	_ = aG
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == h {
		goto c
	}
	v = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if as != v {
		goto k
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == j {
		u = v
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(x+y) <= uint32(at) {
		goto l
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
a:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return u
g:
	J = i
	l = H
	e = I
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch l {
	case 0:
		goto m
	default:
	}
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) < uint32(l2) {
		goto n
	}
	m.StepsLeft = b
	return 0
c:
	H = 1
	I = h
	goto g
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ax == 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(k+2) <= uint32(ay) {
		goto p
	}
	goto a
l:
	A = x << 2
	if A == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, au+y<<2, w, A)
q:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av + aw
	goto c
p:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + D
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 2
	*(*int32)(unsafe.Add(a, uint32(aD+k<<(uint(E)%32)))) = i
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + D
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(aE+F<<(uint(E)%32)))) = aF
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G
	goto c
o:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(az) < uint32(l2)) {
		B = 14
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B
		u = B
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aB) <= uint32(aA) {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = C
	I = aC
	goto g
e:
	m.StepsLeft = b
	return 1
b:
	l = 1
	goto h
r:
	J = o
	l = 0
	e = T
	goto h
f:
	t = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	if t != 2097151 {
		goto s
	}
	if c < 0 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4 + -1
t:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(an+ao) <= uint32(a5) {
		goto u
	}
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ap
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ap)
	goto a
j:
	if c < 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ai+aj) <= uint32(a0) {
		goto w
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ak
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ak)
	goto a
x:
	if g != 0 {
		goto f
	}
	goto j
y:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(s+2) <= uint32(aX) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 234
	goto a
A:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r+2) <= uint32(aU) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 234
	goto a
C:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q+2) <= uint32(aR) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 202
	goto a
E:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(p+2) <= uint32(aO) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 202
	goto a
G:
	switch g + -1164 {
	case 0:
		goto A
	case 1:
		goto f
	case 2:
		goto y
	default:
		goto x
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	K = f + -64
	c = base.I32_extend8_s(f)
	if uint32((f+95)&255) < 94 {
		goto H
	}
	if 62 < uint32(K) {
		goto j
	}
H:
	aG = base.B2i32(uint32(c) < 127)
	if uint32(c) < 127 {
		goto I
	}
	L = -20351
J:
	if uint32(c) < 127 {
		goto K
	}
	N = f
L:
	g = J&255*157 + L + N
	switch g + -1133 {
	case 0:
		goto E
	case 1:
		goto f
	case 2:
		goto C
	default:
		goto G
	}
I:
	L = -20253
	goto J
K:
	N = K
	goto L
M:
	T = d + 1
	if uint32(T) < uint32(l2) {
		goto r
	}
	U = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	m.StepsLeft = b
	return U
n:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aI) <= uint32(aH) {
		u = 15
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = base.I32_extend8_s(n)
	if !(o < 0) {
		O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + 1
		aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(aJ+O<<2))) = n
		goto i
	}
	if 129 < uint32((o+1)&255) {
		goto M
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(Q+R) <= uint32(aK)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		m.StepsLeft = b
		return 15
	}
	S = Q << 2
	if S == 0 {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aL+R<<2, P, S)
N:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aM + aN
	goto i
F:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + V
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = 2
	*(*int32)(unsafe.Add(a, uint32(aP+p<<(uint(W)%32)))) = 202
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X + V
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ+X<<(uint(W)%32)))) = 772
	goto b
D:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + Y
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = 2
	*(*int32)(unsafe.Add(a, uint32(aS+q<<(uint(Z)%32)))) = 202
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + Y
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aT+aa<<(uint(Z)%32)))) = 780
	goto b
B:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + ab
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = 2
	*(*int32)(unsafe.Add(a, uint32(aV+r<<(uint(ac)%32)))) = 234
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad + ab
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aW+ad<<(uint(ac)%32)))) = 772
	goto b
z:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + ae
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = 2
	*(*int32)(unsafe.Add(a, uint32(aY+s<<(uint(af)%32)))) = 234
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag + ae
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ+ag<<(uint(af)%32)))) = 780
	goto b
w:
	al = ai << 2
	if al == 0 {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a1+aj<<2, ah, al)
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2 + a3
	goto b
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a9+ar<<2))) = t
	goto b
u:
	aq = an << 2
	if aq == 0 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a6+ao<<2, am, aq)
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7 + a8
	goto b
}
func Fn2489(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, cd, c, al, ce, aP, am, cf, aQ, cg, ch, ci, d, cj, aR, n int32
	var ck, I, cl, J, cm, K, cn, an, o, aS, aT, aU, aV, ao, aW, aX int32
	var aY, ap, aZ, a0, co, x, a1, L, aq, cp, a2, cq, cr, cs, e, ct int32
	var a3, p, cu, N, cv, O, cw, P, cx, ar, q, a4, a5, a6, a7, as int32
	var a8, a9, ba, at, bb, bc, cy, y, bd, Q, au, cz, be, cA, cB, cC int32
	var f, cD, r, cE, R, cF, S, cG, T, cH, av, s, bf, bg, bh, bi int32
	var aw, bj, bk, bl, ax, bm, bn, cI, z, bo, U, cJ, cK, cL, bp, bq int32
	var ay, cM, cN, az, V, cO, br, bs, cP, cQ, cR, g, bt, cS, t, cT int32
	var W, cU, X, cV, Y, cW, aA, u, bu, bv, bw, bx, aB, by, bz, bA int32
	var aC, bB, bC, cX, A, bD, i, j, k, l, cY, bE, bF, cZ, c0, c1 int32
	var h, c2, v, c3, Z, c4, aa, c5, ab, c6, aD, w, bG, bH, bI, bJ int32
	var aE, bK, bL, bM, aF, bN, bO, c7, B, bP, c8, bQ, c9, da, aG, C int32
	var db, ac, bR, dc, bS, dd, D, aH, ad, de, bT, bU, ae, bV, df, aI int32
	var af, aJ, E, dg, ag, bW, dh, bX, di, F, aK, ah, dj, bY, bZ, ai int32
	var b0, dk, aL, aj, b1, dl, b2, dm, dn, aM, b3, b4, b5, do, aN, b6 int32
	var aO, dp, b7, b8, b9, dq, dr, ca, G, ds, dt, cb, du, H, dv, dw int32
	var cc, dx, dy, dz int32
	ak = 0
	cd = m.G0
	c = cd - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(al+-6) {
		goto F
	}
	m.StepsLeft = b - 1
	Fn3420(m, 3, 5)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aP = 0
	i = ak
	j = aP
	k = 1
	l = aP
b:
	m.StepsLeft = b - 1
	Fn3421(m, k, i, 0, j, l)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	aG = d + 16
	if L == 0 {
		af = aG
		goto x
	}
	m.StepsLeft = b - 1
	C = Fn5426(m, aG, L)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ac = L
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto o
	}
	bR = C + ac + -1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	bS = dc + -9
	if 23 < uint32(bS) {
		goto o
	}
	if int32(1)<<(uint(bS)%32)&8388639 == 0 {
		goto o
	}
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(dd)
	ac = ac + -1
	goto G
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	v = h + 16
	if v&3 == 0 {
		w = v
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if c3 != 0 {
		goto H
	}
	bP = v - v
I:
	if c2 == bP {
		goto J
	}
	m.StepsLeft = b - 1
	Fn3433(m, 4, 8422045, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto m
p:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bF != 0 {
		h = bF
		goto y
	}
	if az == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	cZ = Fn2486(m, az)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cZ
	c1 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c1 != 0 {
		goto m
	}
	goto n
K:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bE == 0 {
		goto n
	}
	h = bE
	goto y
F:
	am = l0 + 48
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cf != 6 {
		goto L
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aQ
	d = aQ
M:
	if d != 0 {
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, 12))
	L = cj
O:
	aq = l0 + 64
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cp != 6 {
		goto P
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	e = a2
Q:
	if e != 0 {
		goto R
	}
	ct = *(*int32)(unsafe.Add(a, 12))
	Q = ct
S:
	au = l0 + 80
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if cz != 6 {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	f = be
U:
	if f == 0 {
		goto z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = f + 16
	if r&3 == 0 {
		s = r
		goto d
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cE != 0 {
		goto V
	}
	bo = r - r
W:
	if cD == bo {
		goto z
	}
X:
	i = 3
	j = 16
	k = 9
	l = au
	goto b
a:
	m.StepsLeft = b
	return
A:
	i = 1
	j = 16
	k = 9
	l = am
	goto b
L:
	m.StepsLeft = b - 1
	cg = Fn3453(m, am, c+12, 1)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = ci
	goto M
N:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = d + 16
	if n&3 == 0 {
		o = n
		goto e
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ck != 0 {
		goto Y
	}
	a1 = n - n
Z:
	if aR == a1 {
		L = aR
		goto O
	}
	goto A
f:
	a1 = x - n
	goto Z
e:
	aS = o + -5
	aT = o + -4
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 4
	aV = aS + aU
	ao = aT + aU
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	aX = -2139062144
	if (16843008-aW|aW)&aX == aX {
		aS = aV
		aT = ao
		goto aa
	}
	aY = aV
	ap = ao
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 1
	a0 = aY + aZ
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if co != 0 {
		aY = a0
		ap = ap + aZ
		goto ab
	}
	x = a0
	goto f
Y:
	I = d + 17
	if I&3 == 0 {
		o = I
		goto e
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cl == 0 {
		x = I
		goto f
	}
	J = d + 18
	if J&3 == 0 {
		o = J
		goto e
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cm == 0 {
		x = J
		goto f
	}
	K = d + 19
	if K&3 == 0 {
		o = K
		goto e
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cn == 0 {
		x = K
		goto f
	}
	an = d + 20
	if an&3 != 0 {
		x = an
		goto f
	}
	o = an
	goto e
B:
	i = 2
	j = 16
	k = 9
	l = aq
	goto b
P:
	m.StepsLeft = b - 1
	cq = Fn3453(m, aq, c+12, 2)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto B
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = cs
	goto Q
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = e + 16
	if p&3 == 0 {
		q = p
		goto g
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if cu != 0 {
		goto ac
	}
	bd = p - p
ad:
	if a3 == bd {
		Q = a3
		goto S
	}
	goto B
h:
	bd = y - p
	goto ad
g:
	a4 = q + -5
	a5 = q + -4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 4
	a7 = a4 + a6
	as = a5 + a6
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	a9 = -2139062144
	if (16843008-a8|a8)&a9 == a9 {
		a4 = a7
		a5 = as
		goto ae
	}
	ba = a7
	at = as
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 1
	bc = ba + bb
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cy != 0 {
		ba = bc
		at = at + bb
		goto af
	}
	y = bc
	goto h
ac:
	N = e + 17
	if N&3 == 0 {
		q = N
		goto g
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cv == 0 {
		y = N
		goto h
	}
	O = e + 18
	if O&3 == 0 {
		q = O
		goto g
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cw == 0 {
		y = O
		goto h
	}
	P = e + 19
	if P&3 == 0 {
		q = P
		goto g
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cx == 0 {
		y = P
		goto h
	}
	ar = e + 20
	if ar&3 != 0 {
		y = ar
		goto h
	}
	q = ar
	goto g
z:
	if al == 3 {
		goto K
	}
	U = l0 + 96
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch cJ + -6 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	ay = 4
	m.StepsLeft = b - 1
	cM = Fn3453(m, U, c+ay, ay)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto ai
	}
	i = ay
	j = 26
	k = 9
	l = U
	goto b
T:
	m.StepsLeft = b - 1
	cA = Fn3453(m, au, c+12, 3)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto X
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = cC
	goto U
i:
	bo = z - r
	goto W
d:
	bf = s + -5
	bg = s + -4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 4
	bi = bf + bh
	aw = bg + bh
	bj = *(*int32)(unsafe.Add(a, uint32(aw)))
	bk = -2139062144
	if (16843008-bj|bj)&bk == bk {
		bf = bi
		bg = aw
		goto aj
	}
	bl = bi
	ax = aw
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 1
	bn = bl + bm
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cI != 0 {
		bl = bn
		ax = ax + bm
		goto ak
	}
	z = bn
	goto i
V:
	R = f + 17
	if R&3 == 0 {
		s = R
		goto d
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cF == 0 {
		z = R
		goto i
	}
	S = f + 18
	if S&3 == 0 {
		s = S
		goto d
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cG == 0 {
		z = S
		goto i
	}
	T = f + 19
	if T&3 == 0 {
		s = T
		goto d
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cH == 0 {
		z = T
		goto i
	}
	av = f + 20
	if av&3 != 0 {
		z = av
		goto i
	}
	s = av
	goto d
C:
	if al != 5 {
		goto p
	}
	V = l0 + 112
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if cO != 6 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br
	g = br
am:
	if g == 0 {
		goto p
	}
	bt = 16
	cS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t = g + bt
	if t&3 == 0 {
		u = t
		goto j
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cT != 0 {
		goto an
	}
	bD = t - t
ao:
	if cS == bD {
		goto p
	}
	i = 5
	j = bt
	k = 9
	l = V
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bp
	az = bq
	goto C
ah:
	cL = *(*int32)(unsafe.Add(a, uint32(U)))
	bp = 0
	bq = cL
	goto D
ag:
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	bp = cK
	bq = 0
	goto D
ai:
	az = 0
	goto C
al:
	bs = 5
	m.StepsLeft = b - 1
	cP = Fn3453(m, V, c+8, bs)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		i = bs
		j = 16
		k = 9
		l = V
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = cR
	goto am
k:
	bD = A - t
	goto ao
j:
	bu = u + -5
	bv = u + -4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 4
	bx = bu + bw
	aB = bv + bw
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	bz = -2139062144
	if (16843008-by|by)&bz == bz {
		bu = bx
		bv = aB
		goto ap
	}
	bA = bx
	aC = aB
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 1
	bC = bA + bB
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cX != 0 {
		bA = bC
		aC = aC + bB
		goto aq
	}
	A = bC
	goto k
an:
	W = g + 17
	if W&3 == 0 {
		u = W
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cU == 0 {
		A = W
		goto k
	}
	X = g + 18
	if X&3 == 0 {
		u = X
		goto j
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cV == 0 {
		A = X
		goto k
	}
	Y = g + 19
	if Y&3 == 0 {
		u = Y
		goto j
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cW == 0 {
		A = Y
		goto k
	}
	aA = g + 20
	if aA&3 != 0 {
		A = aA
		goto k
	}
	u = aA
	goto j
J:
	bQ = 0
	m.StepsLeft = b - 1
	c9 = Fn1414(m, h, bQ, bQ, 2)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c9
	goto n
l:
	bP = B - v
	goto I
c:
	bG = w + -5
	bH = w + -4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 4
	bJ = bG + bI
	aE = bH + bI
	bK = *(*int32)(unsafe.Add(a, uint32(aE)))
	bL = -2139062144
	if (16843008-bK|bK)&bL == bL {
		bG = bJ
		bH = aE
		goto ar
	}
	bM = bJ
	aF = aE
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 1
	bO = bM + bN
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if c7 != 0 {
		bM = bO
		aF = aF + bN
		goto as
	}
	B = bO
	goto l
H:
	Z = h + 17
	if Z&3 == 0 {
		w = Z
		goto c
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if c4 == 0 {
		B = Z
		goto l
	}
	aa = h + 18
	if aa&3 == 0 {
		w = aa
		goto c
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if c5 == 0 {
		B = aa
		goto l
	}
	ab = h + 19
	if ab&3 == 0 {
		w = ab
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c6 == 0 {
		B = ab
		goto l
	}
	aD = h + 20
	if aD&3 != 0 {
		B = aD
		goto l
	}
	w = aD
	goto c
x:
	aJ = e + 16
	if Q == 0 {
		aj = aJ
		goto E
	}
	m.StepsLeft = b - 1
	E = Fn5426(m, aJ, Q)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ag = Q
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto q
	}
	bW = E + ag + -1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = dh + -9
	if 23 < uint32(bX) {
		goto q
	}
	if int32(1)<<(uint(bX)%32)&8388639 == 0 {
		goto q
	}
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(di)
	ag = ag + -1
	goto at
o:
	D = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = C + D
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if ad == 0 {
		af = C
		goto x
	}
	if base.B2i32(uint32(ad) < 32)|base.B2i32(ad == 127) == 0 {
		aI = D
		goto r
	}
	if ad != 13 {
		goto s
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aH+1))))
	if de != 10 {
		goto s
	}
	bT = D + 2
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(C+bT))))
	if bU == 32 {
		goto av
	}
	if bU != 9 {
		goto s
	}
av:
	ae = bT
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(C+ae+1))))
	if bV == 32 {
		goto ax
	}
	if bV != 9 {
		goto ay
	}
ax:
	ae = ae + 1
	goto aw
r:
	D = aI + 1
	goto au
ay:
	aI = ae
	goto r
s:
	df = 32
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(df)
	aI = D
	goto r
E:
	b1 = 0
	dl = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	b2 = Fn5196(m, dl, 8416707, 27)
	a = m.M
	b = m.StepsLeft
	if b2 == b1 {
		goto az
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b2)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+20))
	aM = dn
aA:
	if aM != 0 {
		b4 = aM
		goto aB
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b3 == 0 {
		aN = b1
		goto aC
	}
	b4 = b3
aB:
	m.StepsLeft = b - 1
	b5 = Fn1744(m, b4)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	aN = b5
aC:
	b6 = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aO == b6 {
		b8 = b6
		goto aD
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if dp != 0 {
		goto aE
	}
	b7 = 0
aF:
	b8 = b7
aD:
	if aN != 0 {
		goto aG
	}
	b9 = 0
aH:
	m.StepsLeft = b - 1
	dq = Fn2490(m, af, aj, f+16, b8, b9)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != 0 {
		goto aI
	}
	ca = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ca
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G == 0 {
		goto t
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if ds&64 != 0 {
		goto t
	}
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	cb = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cb
	if cb != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5416(m, G)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == 0 {
		goto u
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if dv&64 != 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	cc = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5416(m, H)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
u:
	if af == aG {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn5416(m, af)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
aK:
	if aj == aJ {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, aj)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto m
q:
	F = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = E + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ah == 0 {
		aj = E
		goto E
	}
	if base.B2i32(uint32(ah) < 32)|base.B2i32(ah == 127) == 0 {
		aL = F
		goto v
	}
	if ah != 13 {
		goto w
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aK+1))))
	if dj != 10 {
		goto w
	}
	bY = F + 2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(E+bY))))
	if bZ == 32 {
		goto aM
	}
	if bZ != 9 {
		goto w
	}
aM:
	ai = bY
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(E+ai+1))))
	if b0 == 32 {
		goto aO
	}
	if b0 != 9 {
		goto aP
	}
aO:
	ai = ai + 1
	goto aN
v:
	F = aL + 1
	goto aL
aP:
	aL = ai
	goto v
w:
	dk = 32
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(dk)
	aL = F
	goto v
az:
	aM = 0
	goto aA
aE:
	b7 = aO + 16
	goto aF
aG:
	b9 = aN + 16
	goto aH
aI:
	ca = 3
	goto aJ
}
func Fn2579(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, av, c, e, I, J, aw, K, x, ax, ay, L, az, aA, y, u int32
	var z, A, aB, N, O, aC, aD, P, B, C, aE, aF, Q, aG, aH, R int32
	var S, T, U, f, g, h, i, aI, j, V, aJ, D, E, W, X, Y int32
	var Z, aK, F, aa, k, l, aL, aM, aN, aO, ab, ac, aP, v, aQ, aR int32
	var ad, aS, aT, ae, G, n, aU, aV, aW, aX, o, aY, aZ, a0, a1, a2 int32
	var af, ag, a3, ah, a4, p, a5, a6, q, a7, ai, aj, ak, a8, a9, ba int32
	var al, bb, am, bc, r, bd, be, bf, bg, bh, bi, d, s, bj, bk, bl int32
	var bm, an, bn, ao, bo, bp, ap, bq, t, br, bs, aq, bt, bu, bv, bw int32
	var bx, ar, H float64
	var by, as, at, au int64
	_, _, _, _, _ = aS, aV, aZ, bf, bk
	w = 0
	av = m.G0
	c = av - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = -7
	if uint32(I) < uint32(e+I) {
		goto s
	}
	J = 1
	m.StepsLeft = b - 1
	Fn3420(m, J, 6)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = 0
	f = w
	g = J
	h = K
	i = K
c:
	m.StepsLeft = b - 1
	Fn3421(m, g, i, 0, f, h)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
j:
	if F == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	aM = Fn4848(m, F, 8398149, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	v = aM
f:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if aQ&1 == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ad = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR + ad
	m.StepsLeft = b - 1
	aS = Fn5312(m, c+44, 0, 8426996, c+ad)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
u:
	ae = 0
	H = *(*float64)(unsafe.Add(a, uint32(c)+64))
	if base.F64_lt(H, float64(0)) != 0 {
		G = ae
		goto k
	}
	if base.F64_ge(H, float64(1.844674407370955e+13)) != 0 {
		G = ae
		goto k
	}
	as = base.I64_trunc_sat_f64_u(base.F64_mul(H, float64(1e+06)))
	at = 1000000
	au = base.I64_div_u_s(as, at)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = as - au*at
	G = c + 48
k:
	if l == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aU == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aV = Fn3545(m, n, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	if k == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aY == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aZ = Fn3547(m, o)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
m:
	af = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ag = 16
	a3 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	p = Fn698(m, af+ag, a3, 8, int32(uint32(ah)>>1)&2|ah<<3&ag, a4, G, v, c+32, c+40)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if p != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	q = Fn1488(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ai = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = q + ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aj != 0 {
		goto x
	}
	ak = 8439109
y:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8559859, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a9&64 != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	al = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if am == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5416(m, am)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
z:
	if p != 0 {
		goto A
	}
	if l == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if bd == 0 {
		goto B
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	bf = Fn3545(m, r, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == 0 {
		goto o
	}
	if d == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if bj == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	bk = Fn3548(m, s, d)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 2
	goto e
p:
	aK = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_s(aK)
	F = W
	aa = X
	k = Y
	l = Z
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	W = y
	X = l1 + 8
	Y = D
	Z = E
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	V = l1 + 8
	if P != 0 {
		W = j
		X = V
		Y = z
		Z = u
		goto p
	}
	by = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if by&9223372036854775807 < 9218868437227405312 {
		F = j
		aa = V
		k = z
		l = u
		goto j
	}
	m.StepsLeft = b - 1
	Fn3433(m, 4, 8479137, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
s:
	x = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax != 6 {
		goto D
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ay
E:
	y = 0
	if e == 1 {
		D = y
		E = y
		goto h
	}
	u = l0 + 64
	if 3 <= uint32(e) {
		goto F
	}
	D = 0
	E = u
	goto h
a:
	m.StepsLeft = b
	return
D:
	L = 1
	m.StepsLeft = b - 1
	az = Fn3453(m, x, c+76, L)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto E
	}
	f = 4
	g = 9
	h = x
	i = L
	goto c
F:
	z = l0 + 80
	if e == 3 {
		D = z
		E = u
		goto h
	}
	A = l0 + 96
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aB + -1 {
	case 0:
		ar = float64(0)
		N = 1
		goto q
	default:
	case 4:
		goto G
	}
	O = 4
	m.StepsLeft = b - 1
	aC = Fn3449(m, A, c+64, O)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto H
	}
	f = 21
	g = 9
	h = A
	i = O
	goto c
r:
	B = 0
	if uint32(e) < 5 {
		j = B
		goto d
	}
	C = l0 + 112
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aE != 4 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aF
J:
	R = 6
	if e != R {
		j = B
		goto d
	}
	S = l0 + 128
	T = 9
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if U != T {
		goto K
	}
	j = S
	goto d
q:
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = ar
	P = N
	goto r
G:
	bx = *(*float64)(unsafe.Add(a, uint32(A)))
	ar = bx
	N = 0
	goto q
H:
	P = 0
	goto r
I:
	Q = 5
	m.StepsLeft = b - 1
	aG = Fn3446(m, C, c+36, Q)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto J
	}
	f = 0
	g = 9
	h = C
	i = Q
	goto c
K:
	if U == 1 {
		j = B
		goto d
	}
	f = 15
	g = T
	h = S
	i = R
	goto c
t:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if aO&16 != 0 {
		v = 0
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[82]))
	if ab != 0 {
		v = ab
		goto f
	}
	m.StepsLeft = b - 1
	ac = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = ac
	v = ac
	goto f
v:
	m.StepsLeft = b - 1
	Fn5096(m, n+8)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	goto l
w:
	m.StepsLeft = b - 1
	Fn5096(m, o+8)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 6
	a2 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a2
	goto m
x:
	ak = aj + ai
	goto y
A:
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if t == 0 {
		goto i
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if br&64 != 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, t)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
i:
	bu = *(*int32)(unsafe.Add(a, uint32(p)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = bu
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(p)+56)))
	bw = bv | 16
	*(*uint16)(unsafe.Add(a, uint32(p)+56)) = uint16(bw)
	goto e
B:
	m.StepsLeft = b - 1
	Fn5096(m, r+8)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 4
	bi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bi
	goto n
o:
	if d == 0 {
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bo&64 != 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = b - 1
	Fn5096(m, s+8)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = an
	bn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bn&64 != 0 {
		goto L
	}
	ao = 262
M:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ao
	goto b
L:
	ao = 6
	goto M
}
func Fn2590(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aL, c, T, aM, U, V, aN, aO, r, W, p, X, d, Y, aP int32
	var aQ, s, Z, aa, e, ab, aR, aS, t, ac, ad, f, E, aT, aU, ae int32
	var af, ag, aV, aW, F, ah, G, ai, aX, aY, aj, ak, al, am, aZ, a0 int32
	var j, k, l, n, a1, H, u, a2, a3, a4, I, a5, a6, a7, J, a8 int32
	var a9, ba, an, bb, K, bc, v, bd, ao, be, bf, ap, aq, w, bg, bh int32
	var x, bi, L, bj, bk, N, O, y, ar, g, h, bl, bm, bn, as, z int32
	var at, au, av, bo, A, bp, bq, P, br, bs, bt, bu, bv, bw, bx, i int32
	var by, q, aw, bz, Q, bA, ax, bB, ay, az, B, bC, bD, R, aA, aB int32
	var aC, aD, bE, o, aE, bF, aF, bG, C, bH, S, aG, aH, aI, aJ, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var aK, bS int64
	_ = bH
	D = 0
	aL = m.G0
	c = aL - 12352
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967293 < uint32(T+-6) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3420(m, 4, 5)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = 0
	j = D
	k = 1
	l = U
	n = U
c:
	m.StepsLeft = b - 1
	Fn3421(m, k, j, 0, l, n)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	m.G0 = c + 12352
	m.StepsLeft = b
	return
d:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	if d == u {
		I = ah
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a3 = Fn2591(m, a2, c+8236, c+32)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	I = a3
p:
	if e == 0 {
		J = I
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	a6 = Fn2591(m, a5, c+4136, c+32)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	J = a6 + I
q:
	if f == 0 {
		an = J
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	a9 = Fn2591(m, a8, c+36, c+32)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	an = a9 + J
r:
	if an != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8504606, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
o:
	V = l0 + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN != 10 {
		r = V
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	r = aO + 8
t:
	W = 7
	p = 9
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if X != W {
		goto u
	}
	d = r
v:
	Y = l0 + 64
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aP != 10 {
		s = Y
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	s = aQ + 8
w:
	Z = 7
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aa != Z {
		goto x
	}
	e = s
y:
	ab = l0 + 80
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aR != 10 {
		t = ab
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	t = aS + 8
z:
	ac = 7
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ad != ac {
		goto A
	}
	f = t
B:
	E = l0 + 96
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aT + -1 {
	case 0:
		ae = 0
		af = 1
		goto f
	default:
	case 3:
		goto C
	}
	ag = 4
	m.StepsLeft = b - 1
	aV = Fn3446(m, E, c+28, ag)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto D
	}
	j = ag
	k = p
	l = 1
	n = E
	goto c
a:
	m.StepsLeft = b
	return
u:
	if X != 1 {
		j = 1
		k = p
		l = W
		n = r
		goto c
	}
	d = 0
	goto v
x:
	if aa != 1 {
		j = 2
		k = p
		l = Z
		n = s
		goto c
	}
	e = 0
	goto y
A:
	if ad != 1 {
		j = 3
		k = p
		l = ac
		n = t
		goto c
	}
	f = 0
	goto B
g:
	ah = 0
	if T == 4 {
		H = ah
		goto d
	}
	G = l0 + 112
	ai = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aX + -1 {
	case 0:
		aj = ai
		ak = ai
		goto h
	default:
	case 3:
		goto E
	}
	al = 1
	am = 5
	m.StepsLeft = b - 1
	aZ = Fn3446(m, G, c+24, am)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		H = al
		goto d
	}
	j = am
	k = p
	l = al
	n = G
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	F = af
	goto g
C:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	ae = aU
	af = 0
	goto f
D:
	F = 0
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	H = ak
	goto d
E:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = aY
	ak = 1
	goto h
s:
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if K < 1024 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1807(m, K)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if F&H != 1 {
		goto i
	}
	if v == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3433(m, 5, 8463857, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
i:
	if F != 0 {
		w = 0
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if -1 < ao {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3433(m, 4, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
j:
	if d == 0 {
		R = K
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	m.StepsLeft = b - 1
	x = Fn5201(m, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+16))
	N = 0
	O = bj
	y = N
	ar = N
	g = bk
	h = N
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto I
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bl&4 == 0 {
		goto J
	}
	as = y + 1
	z = ar
	at = g + 16
	au = y
K:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av == 0 {
		B = h
		goto e
	}
	if av != 10 {
		A = g
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	A = bo + 8
L:
	bp = *(*int32)(unsafe.Add(a, _consts[85]))
	bq = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	P = Fn4849(m, A, 8462775, bp, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if P == 0 {
		B = h
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(P)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+108))
	if bs <= bt {
		B = h
		goto e
	}
	if z != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bu = Fn5242(m, x, au, A)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	i = bu
N:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if by == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bz != 10 {
		goto m
	}
	if aw != 1 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if ax&65280 == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	ay = bB
	az = Q
O:
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
l:
	B = h + 1
e:
	O = O + -1
	y = as
	ar = z
	g = at
	h = B
	goto H
G:
	if -1 < v {
		goto P
	}
	m.StepsLeft = b - 1
	Fn3433(m, 5, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
P:
	ap = 1000000
	aq = base.I32_div_u_s(v, ap)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = base.I64_extend_i32_u(ao + aq)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = base.I64_extend_i32_u(v - aq*ap)
	w = c + 12336
	goto j
Q:
	if d == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn2592(m, d, c+8236)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
R:
	if e == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn2592(m, e, c+4136)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
S:
	if f == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn2592(m, f, c+36)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	goto b
U:
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if e == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn5095(m, e)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(e))) = 10170688
V:
	if f == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn5095(m, f)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(f))) = 10170688
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto b
k:
	aA = R + 1
	aB = c + 8236
	aC = c + 4136
	aD = c + 36
	bE = m.G0
	o = bE - 16
	m.G0 = o
	if w == 0 {
		goto X
	}
	aK = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if uint64(aK) < 1000000 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 28
	C = -1
n:
	m.G0 = o + 16
	if C != -1 {
		goto Q
	}
	bH = 0
	S = *(*int32)(unsafe.Add(a, _consts[66]))
	aG = *(*int32)(unsafe.Add(a, _consts[89]))
	if aG != 0 {
		aI = aG
		goto Z
	}
	aH = 28034768
	*(*int32)(unsafe.Add(a, _consts[89])) = aH
	aI = aH
Z:
	if 76 < uint32(S) {
		goto aa
	}
	aJ = S
ab:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[90]))))
	bJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	bK = Fn7088(m, bI+10414028, bJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8561230, c)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	if 0 < h {
		goto U
	}
	m.StepsLeft = b - 1
	Fn5253(m, x)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = bD
	goto k
J:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = y
	z = bm
	at = g + 24
	au = bn
	goto K
M:
	m.StepsLeft = b - 1
	bw = Fn5226(m, x, z, A)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	i = bw
	goto N
m:
	ay = aw
	az = q
	goto O
X:
	aF = 0
	m.StepsLeft = b - 1
	bG = Fn6928(m, aA, aB, aC, aD, aF, aF)
	a = m.M
	b = m.StepsLeft
	C = bG
	goto n
Y:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aE
	bS = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bS
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = base.I32_wrap_i64(aK) * 1000
	m.StepsLeft = b - 1
	bF = Fn6928(m, aA, aB, aC, aD, o, aE)
	a = m.M
	b = m.StepsLeft
	C = bF
	goto n
aa:
	aJ = 0
	goto ab
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ae, bL, c, bM, H, bN, I, bO, ay, J, bP, af, h, az, aA, aB int32
	var aC, ag, aD, aE, aF, ah, aG, aH, bQ, u, aI, K, ai, L, aJ, bR int32
	var bS, bT, bU, bV, aK, bW, aL, bX, bY, bZ, f, b0, d, aM, g, aj int32
	var aN, aO, aP, aQ, b1, v, aR, N, w, b2, b3, b4, b5, i, j, aS int32
	var aT, b6, x, y, aU, b7, b8, O, b9, P, ca, aV, Q, cb, ak, k int32
	var aW, aX, aY, aZ, al, a0, a1, a2, am, a3, a4, cc, z, l, a5, cd int32
	var A, a6, R, ce, cf, a7, a8, cg, ch, a9, ci, cj, n, ck, S, cl int32
	var T, cm, U, cn, an, o, ba, bb, bc, bd, ao, be, bf, bg, ap, bh int32
	var bi, co, B, p, C, cp, bj, bk, cq, cr, V, cs, bl, bm, aq, ar int32
	var ct, cu, bn, D, q, bo, W, as, bp, bq, br, bs, bt, bu, cv, at int32
	var bv, X, au, Y, bw, Z, cw, cx, bx, aa, cy, cz, E, cA, cB, cC int32
	var by, bz, cD, cE, r, cF, ab, cG, ac, cH, ad, cI, av, s, bA, bB int32
	var bC, bD, aw, bE, bF, bG, ax, bH, bI, cJ, F, t, G, cK, bJ, bK int32
	var cL, cM, cN, e int32
	_ = b0
	ae = 0
	bL = m.G0
	c = bL - 4256
	m.G0 = c
	if l0 == ae {
		e = ae
		goto a
	}
	if l0&3 == 0 {
		h = l0
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bM != 0 {
		goto z
	}
	aI = l0 - l0
A:
	if l1 != aI {
		e = ae
		goto a
	}
	K = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = l0 + K
	L = int32(*(*int8)(unsafe.Add(b, uint32(ai))))
	if base.B2i32(uint32(L+-48) < 10)|base.B2i32(uint32(L|32+-97) < 26) != 0 {
		goto C
	}
	aJ = L&255 + -43
	if 3 < uint32(aJ) {
		goto q
	}
	if aJ == 1 {
		goto q
	}
C:
	K = K + 1
	goto B
a:
	m.G0 = c + 4256
	m.StepsLeft = a
	return e
d:
	aI = u - l0
	goto A
c:
	az = h + -5
	aA = h + -4
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = 4
	aC = az + aB
	ag = aA + aB
	aD = *(*int32)(unsafe.Add(b, uint32(ag)))
	aE = -2139062144
	if (16843008-aD|aD)&aE == aE {
		az = aC
		aA = ag
		goto D
	}
	aF = aC
	ah = ag
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = 1
	aH = aF + aG
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if bQ != 0 {
		aF = aH
		ah = ah + aG
		goto E
	}
	u = aH
	goto d
z:
	H = l0 + 1
	if H&3 == 0 {
		h = H
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bN == 0 {
		u = H
		goto d
	}
	I = l0 + 2
	if I&3 == 0 {
		h = I
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bO == 0 {
		u = I
		goto d
	}
	ay = 3
	J = l0 + ay
	if J&ay == 0 {
		h = J
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bP == 0 {
		u = J
		goto d
	}
	af = l0 + 4
	if af&3 != 0 {
		u = af
		goto d
	}
	h = af
	goto c
q:
	if L != 58 {
		goto o
	}
	if K < 2 {
		goto o
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(ai+1))))
	if bR != 47 {
		goto o
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(ai+2))))
	if bS != 47 {
		goto o
	}
	m.StepsLeft = a - 1
	bT = Fn2961(m, l0, c+156, 128)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if bT != 11157616 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(b, uint32(c)+156))
	m.StepsLeft = a - 1
	aK = Fn2815(m, bV)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if aK != 0 {
		e = aK
		goto a
	}
r:
	e = 0
	goto a
o:
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aL != 46 {
		goto s
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	switch bX + -46 {
	case 0:
		goto F
	case 1:
		goto e
	default:
	}
s:
	if l2 == 0 {
		goto e
	}
	if aL == 47 {
		goto e
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if bZ == 0 {
		goto e
	}
	f = l1 + 1
	b0 = base.B2i32(4094 < uint32(l1))
	d = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto g
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aM == 0 {
		goto g
	}
	g = 0
	aj = aM
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = base.I32_extend8_s(aj)
	if base.B2i32(uint32(aN+-48) < 10)|base.B2i32(uint32(aN|32+-97) < 26) != 0 {
		goto H
	}
	aO = aj & 255
	aP = aO + -43
	if 3 < uint32(aP) {
		goto t
	}
	if aP == 1 {
		goto t
	}
H:
	aQ = 1
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(d+g+aQ))))
	g = g + aQ
	aj = b1
	goto G
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	cM = Fn2815(m, l0)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	e = cM
	goto a
F:
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if bY == 47 {
		goto e
	}
	goto s
g:
	V = 0
	cs = *(*int32)(unsafe.Add(b, _consts[91]))
	if base.B2i32(cs != V) == 0 {
		e = V
		goto a
	}
	bl = *(*int32)(unsafe.Add(b, _consts[92]))
	if bl != 0 {
		bn = bl
		goto u
	}
	bm = 11252760
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = *(*int32)(unsafe.Add(b, uint32(bm)))
	if aq != 0 {
		goto J
	}
	D = 0
K:
	if D == 0 {
		e = V
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(D)+12))
	if q == 0 {
		e = V
		goto a
	}
	bo = q + -1
	W = 0
	as = D + 15
	bp = -2 - l1
	bq = c + 160 | 1
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = 1
	bs = bp + br
	bt = W + br
	bu = bq + -1
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(as+q))))
	if cv == 47 {
		goto M
	}
	if bo != W {
		W = bt
		as = as + -1
		bp = bs
		bq = bu
		goto L
	}
M:
	at = 0
	if 4093 < uint32(l1) {
		e = at
		goto a
	}
	if bo == W {
		e = at
		goto a
	}
	if 4095 < uint32(q-bs) {
		e = at
		goto a
	}
	bv = q - bt + 1
	if bv == 0 {
		goto N
	}
	base.MemoryCopy(m, c+160, D+16, bv)
N:
	if f == 0 {
		goto O
	}
	base.MemoryCopy(m, bu+q, l0, f)
O:
	*(*int32)(unsafe.Add(b, uint32(c)+156)) = c + 160
	X = 0
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = c + 160 + X
	Y = int32(*(*int8)(unsafe.Add(b, uint32(au))))
	if base.B2i32(uint32(Y+-48) < 10)|base.B2i32(uint32(Y|32+-97) < 26) != 0 {
		goto Q
	}
	bw = Y&255 + -43
	if 3 < uint32(bw) {
		goto v
	}
	if bw == 1 {
		goto v
	}
Q:
	X = X + 1
	goto P
t:
	v = d + g
	aR = 1
	if aO != 58 {
		i = v
		j = aR
		goto h
	}
	if g < 2 {
		i = v
		j = aR
		goto h
	}
	N = 1
	w = d + g
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(w+N))))
	if b2 != 47 {
		i = v
		j = N
		goto h
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(w+2))))
	if b3 != 47 {
		i = v
		j = N
		goto h
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(w+-1))))
	if b4 != 46 {
		goto w
	}
	if g != 2 {
		goto w
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(w+-2))))
	if b5&255 == 46 {
		i = v
		j = N
		goto h
	}
w:
	i = w + 3
	j = 0
h:
	aS = 58
	m.StepsLeft = a - 1
	aT = Fn7212(m, i, aS)
	b = m.M
	a = m.StepsLeft
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if b6 == aS {
		goto R
	}
	x = 0
S:
	if x == 0 {
		goto T
	}
	if 4094 < uint32(l1) {
		goto x
	}
	y = x - d
	if 4096 < y {
		goto x
	}
	if 4294963199 < uint32(l1+-4094+y) {
		goto U
	}
x:
	d = x + 1
	goto f
y:
	a6 = c + 160
	*(*int32)(unsafe.Add(b, uint32(c)+156)) = a6
	if j != 0 {
		a7 = a6
		goto V
	}
	m.StepsLeft = a - 1
	R = Fn2961(m, c+160, c+156, 128)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	if R == 0 {
		d = A
		goto f
	}
	if R != 11157616 {
		goto W
	}
	cf = *(*int32)(unsafe.Add(b, uint32(c)+156))
	a7 = cf
V:
	m.StepsLeft = a - 1
	a8 = Fn2815(m, a7)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	if a8 == 0 {
		d = A
		goto f
	}
	e = a8
	goto a
T:
	if d&3 == 0 {
		k = d
		goto i
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if b8 != 0 {
		goto X
	}
	l = d - d
Y:
	if 4094 < uint32(l1) {
		goto g
	}
	if 4096 < uint32(l) {
		goto g
	}
	if 4094 < uint32(f+l) {
		goto g
	}
	if l == 0 {
		goto Z
	}
	base.MemoryCopy(m, c+160, d, l)
Z:
	a5 = c + 160 + l
	cd = 47
	*(*uint8)(unsafe.Add(b, uint32(a5))) = uint8(cd)
	if f == 0 {
		goto aa
	}
	base.MemoryCopy(m, a5+1, l0, f)
aa:
	A = 0
	goto y
R:
	x = aT
	goto S
U:
	if y == 0 {
		goto ab
	}
	base.MemoryCopy(m, c+160, d, y)
ab:
	aU = c + 160 + y
	b7 = 47
	*(*uint8)(unsafe.Add(b, uint32(aU))) = uint8(b7)
	if f == 0 {
		goto ac
	}
	base.MemoryCopy(m, aU+1, l0, f)
ac:
	A = x + 1
	goto y
j:
	l = z - d
	goto Y
i:
	aW = k + -5
	aX = k + -4
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = 4
	aZ = aW + aY
	al = aX + aY
	a0 = *(*int32)(unsafe.Add(b, uint32(al)))
	a1 = -2139062144
	if (16843008-a0|a0)&a1 == a1 {
		aW = aZ
		aX = al
		goto ad
	}
	a2 = aZ
	am = al
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = 1
	a4 = a2 + a3
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if cc != 0 {
		a2 = a4
		am = am + a3
		goto ae
	}
	z = a4
	goto j
X:
	O = d + 1
	if O&3 == 0 {
		k = O
		goto i
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if b9 == 0 {
		z = O
		goto j
	}
	P = d + 2
	if P&3 == 0 {
		k = P
		goto i
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if ca == 0 {
		z = P
		goto j
	}
	aV = 3
	Q = d + aV
	if Q&aV == 0 {
		k = Q
		goto i
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if cb == 0 {
		z = Q
		goto j
	}
	ak = d + 4
	if ak&3 != 0 {
		z = ak
		goto j
	}
	k = ak
	goto i
W:
	ch = *(*int32)(unsafe.Add(b, uint32(R)))
	a9 = *(*int32)(unsafe.Add(b, uint32(ch)+12))
	if a9 == 0 {
		d = A
		goto f
	}
	m.StepsLeft = a - 1
	ci = m.T0[a9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, R, c+160, 2, c+8, 0)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	if ci != 0 {
		goto af
	}
	n = c + 160
	if n&3 == 0 {
		o = n
		goto k
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ck != 0 {
		goto ag
	}
	p = n - n
ah:
	m.StepsLeft = a - 1
	C = Fn5415(m, p&-8+24)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = p
	bj = 0
	*(*int32)(unsafe.Add(b, uint32(C)+8)) = bj
	*(*int64)(unsafe.Add(b, uint32(C))) = 94489280513
	bk = C + 16
	if p == bj {
		goto ai
	}
	base.MemoryCopy(m, bk, c+160, p)
ai:
	cq = 0
	*(*uint8)(unsafe.Add(b, uint32(bk+p))) = uint8(cq)
	e = C
	goto a
af:
	cr = *(*int32)(unsafe.Add(b, _consts[15]))
	if cr != 0 {
		goto r
	}
	d = A
	goto f
l:
	p = B - n
	goto ah
k:
	ba = o + -5
	bb = o + -4
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = 4
	bd = ba + bc
	ao = bb + bc
	be = *(*int32)(unsafe.Add(b, uint32(ao)))
	bf = -2139062144
	if (16843008-be|be)&bf == bf {
		ba = bd
		bb = ao
		goto aj
	}
	bg = bd
	ap = ao
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = 1
	bi = bg + bh
	co = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if co != 0 {
		bg = bi
		ap = ap + bh
		goto ak
	}
	B = bi
	goto l
ag:
	S = c + 161
	if S&3 == 0 {
		o = S
		goto k
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if cl == 0 {
		B = S
		goto l
	}
	T = c + 162
	if T&3 == 0 {
		o = T
		goto k
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if cm == 0 {
		B = T
		goto l
	}
	U = c + 163
	if U&3 == 0 {
		o = U
		goto k
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if cn == 0 {
		B = U
		goto l
	}
	an = c + 164
	if an&3 != 0 {
		B = an
		goto l
	}
	o = an
	goto k
u:
	D = bn
	goto K
al:
	cu = *(*int32)(unsafe.Add(b, uint32(ar)+100))
	bn = cu
	goto u
J:
	ar = *(*int32)(unsafe.Add(b, uint32(aq)+12))
	if ar == 0 {
		goto am
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if ct != 1 {
		goto al
	}
am:
	bm = aq + 32
	goto I
v:
	Z = c + 160
	if Y != 58 {
		E = Z
		goto p
	}
	if X < 2 {
		E = Z
		goto p
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(au+1))))
	if cw != 47 {
		E = Z
		goto p
	}
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(au+2))))
	if cx != 47 {
		E = Z
		goto p
	}
	bx = 0
	m.StepsLeft = a - 1
	aa = Fn2961(m, c+160, c+156, 128)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if aa == 0 {
		e = bx
		goto a
	}
	if aa != 11157616 {
		goto an
	}
	cz = *(*int32)(unsafe.Add(b, uint32(c)+156))
	E = cz
p:
	m.StepsLeft = a - 1
	cA = Fn2815(m, E)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	e = cA
	goto a
an:
	cC = *(*int32)(unsafe.Add(b, uint32(aa)))
	by = *(*int32)(unsafe.Add(b, uint32(cC)+12))
	if by == 0 {
		e = bx
		goto a
	}
	bz = 0
	m.StepsLeft = a - 1
	cD = m.T0[by].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aa, c+160, 2, c+8, bz)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	if cD != 0 {
		e = bz
		goto a
	}
	r = c + 160
	if r&3 == 0 {
		s = r
		goto m
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if cF != 0 {
		goto ao
	}
	t = r - r
ap:
	m.StepsLeft = a - 1
	G = Fn5415(m, t&-8+24)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(G)+12)) = t
	bJ = 0
	*(*int32)(unsafe.Add(b, uint32(G)+8)) = bJ
	*(*int64)(unsafe.Add(b, uint32(G))) = 94489280513
	bK = G + 16
	if t == bJ {
		goto aq
	}
	base.MemoryCopy(m, bK, c+160, t)
aq:
	cL = 0
	*(*uint8)(unsafe.Add(b, uint32(bK+t))) = uint8(cL)
	e = G
	goto a
n:
	t = F - r
	goto ap
m:
	bA = s + -5
	bB = s + -4
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = 4
	bD = bA + bC
	aw = bB + bC
	bE = *(*int32)(unsafe.Add(b, uint32(aw)))
	bF = -2139062144
	if (16843008-bE|bE)&bF == bF {
		bA = bD
		bB = aw
		goto ar
	}
	bG = bD
	ax = aw
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = 1
	bI = bG + bH
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if cJ != 0 {
		bG = bI
		ax = ax + bH
		goto as
	}
	F = bI
	goto n
ao:
	ab = c + 161
	if ab&3 == 0 {
		s = ab
		goto m
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cG == 0 {
		F = ab
		goto n
	}
	ac = c + 162
	if ac&3 == 0 {
		s = ac
		goto m
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if cH == 0 {
		F = ac
		goto n
	}
	ad = c + 163
	if ad&3 == 0 {
		s = ad
		goto m
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cI == 0 {
		F = ad
		goto n
	}
	av = c + 164
	if av&3 != 0 {
		F = av
		goto n
	}
	s = av
	goto m
}
func Fn2902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var al, bJ, q, bK, aU, r, Y, am, Q, aV, bL, aW, bM, aX, bN, an int32
	var ao, Z, aY, ap, aZ, bO, bP, aq, bQ, aa, ar, i, k, as, C, at int32
	var ab, bR, a0, R, ac, a1, au, a2, a3, a4, J, ad, bS, bT, av, a5 int32
	var l, f, g, j, d, n, D, c, e, p, aw, ax, ae, S, ay, K int32
	var az, af, a6, L, bU, bV, a7, a8, bW, bX, a9, ba, s, ag, aA, T int32
	var bb, bY, bc, bZ, bd, b0, aB, aC, ah, be, aD, aE, b1, b2, aF, aG int32
	var bf, bg, bh, bi, bj, aH, aI, aJ, t, o, u, v, w, x, h, y int32
	var z, b3, b4, bk, E, N, F, O, G, aK, b5, bl, b6, bm, H, b7 int32
	var b8, aL, aM, bn, ai, bo, P, A, aN, b9, bp, ca, bq, I, cb, cc int32
	var br, aO, bs, B, aj, aP, U, bt, cd, bu, ce, bv, cf, aQ, aR, ak int32
	var bw, bx, cg, by, bz, bA, bB, V, aS, bC, aT, bD, W, X, ch, bE int32
	var bF, ci, cj, ck, bG, bH, bI, cl, cm int32
	_, _, _, _, _, _, _, _ = bK, bN, b0, b1, b5, b9, cf, cj
	al = 0
	bJ = m.G0
	q = bJ - 32
	m.G0 = q
	m.StepsLeft = a - 1
	bK = Fn7141(m, al, al, al)
	b = m.M
	a = m.StepsLeft
	aU = 0
	r = l5
	Y = l4
	am = aU
	Q = aU
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y == 0 {
		goto g
	}
	aV = 1
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if bL != 0 {
		goto C
	}
	an = Q
	ao = 0
	Z = aV
h:
	r = r + Z
	Y = Y - Z
	am = an
	Q = ao
	goto B
i:
	aZ = l5 - ap + l4
	m.StepsLeft = a - 1
	bO = Fn5415(m, l4+aZ+1)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aq = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aa = l1 & 255
	ar = l4
	i = l5
	k = ap
	as = aZ
	C = bO
	at = 1
	ab = l5
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) <= uint32(i) {
		goto E
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if bR == 0 {
		goto F
	}
	m.StepsLeft = a - 1
	a0 = Fn7141(m, 0, i, k-i)
	b = m.M
	a = m.StepsLeft
	if a0 != 1 {
		J = i
		ad = a0
		goto G
	}
F:
	R = i
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if ac != aa {
		goto I
	}
	au = l1
j:
	a2 = 255
	if au&a2 == l2&a2 {
		goto J
	}
	a3 = i
K:
	if uint32(R) < uint32(k) {
		goto L
	}
	a4 = i
M:
	J = a4
	ad = 1
G:
	if at&base.B2i32(J == k) == 0 {
		goto N
	}
O:
	m.StepsLeft = a - 1
	Fn5253(m, aq)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bG = C
	bH = 0
	bI = ab
P:
	m.StepsLeft = a - 1
	Fn5416(m, bG)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if l0 == 0 {
		goto Q
	}
	m.StepsLeft = a - 1
	Fn5416(m, bI)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
Q:
	m.G0 = q + 32
	m.StepsLeft = a
	return bH
g:
	switch Q&255 + -10 {
	case 0:
		goto R
	default:
		aY = r
	case 3:
		goto k
	}
S:
	ap = aY
	goto i
C:
	m.StepsLeft = a - 1
	aW = Fn7140(m, r, Y)
	b = m.M
	a = m.StepsLeft
	switch aW + 2 {
	case 0, 1:
		goto T
	case 2:
		goto g
	default:
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	an = Q
	ao = bM
	Z = aW
	goto h
T:
	aX = 0
	m.StepsLeft = a - 1
	bN = Fn7140(m, aX, aX)
	b = m.M
	a = m.StepsLeft
	an = am
	ao = Q
	Z = aV
	goto h
k:
	aY = r + -1
	goto S
R:
	if am&255 != 13 {
		goto k
	}
	ap = r + -2
	goto i
a:
	m.StepsLeft = a
	return 0
U:
	bG = V
	bH = aq
	bI = aS
	goto P
l:
	bD = 0
	*(*uint8)(unsafe.Add(b, uint32(aT))) = uint8(bD)
	W = aT - V
	m.StepsLeft = a - 1
	X = Fn5415(m, W&-8+24)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(X)+12)) = W
	bE = 0
	*(*int32)(unsafe.Add(b, uint32(X)+8)) = bE
	*(*int64)(unsafe.Add(b, uint32(X))) = 94489280513
	bF = X + 16
	if W == bE {
		goto V
	}
	base.MemoryCopy(m, bF, V, W)
V:
	ci = 0
	*(*uint8)(unsafe.Add(b, uint32(bF+W))) = uint8(ci)
	*(*int32)(unsafe.Add(b, uint32(q)+16)) = 262
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = X
	m.StepsLeft = a - 1
	cj = Fn5240(m, aq, q+8)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if bC != 0 {
		ar = by
		i = bz
		k = bA
		as = bB
		C = V
		at = bD
		ab = aS
		goto D
	}
	goto U
m:
	P = bo
	A = ai
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch P + 2 {
	case 0, 1:
		goto W
	case 2:
		br = P
		goto n
	case 3:
		goto o
	default:
		bq = P
	}
X:
	I = A + bq
	if uint32(k) <= uint32(I) {
		P = 0
		A = I
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if cb == 0 {
		P = 1
		A = I
		goto d
	}
	m.StepsLeft = a - 1
	cc = Fn7141(m, 0, I, k-I)
	b = m.M
	a = m.StepsLeft
	P = cc
	A = I
	goto d
p:
	ai = bn
	bo = 0
	goto m
N:
	if ad == 0 {
		bn = J
		goto p
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	av = l2 & 255
	if bT != av {
		ai = J
		bo = ad
		goto m
	}
	a5 = J + 1
	l = ar
	f = k
	g = as
	j = C
	d = C
	n = ab
	D = ad
	c = a5
	e = a5
	p = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch D + 2 {
	case 0, 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto q
	default:
	}
	switch p + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	t = l
	o = f
	u = g
	v = j
	w = d
	x = n
	h = c + D
	y = e
	z = p
c:
	if uint32(o) <= uint32(h) {
		l = t
		f = o
		g = u
		j = v
		d = w
		n = x
		D = 0
		c = h
		e = y
		p = z
		goto e
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if b3 == 0 {
		l = t
		f = o
		g = u
		j = v
		d = w
		n = x
		D = 1
		c = h
		e = y
		p = z
		goto e
	}
	m.StepsLeft = a - 1
	b4 = Fn7141(m, 0, h, o-h)
	b = m.M
	a = m.StepsLeft
	l = t
	f = o
	g = u
	j = v
	d = w
	n = x
	D = b4
	c = h
	e = y
	p = z
	goto e
E:
	if at&base.B2i32(i == k) == 1 {
		goto O
	}
	bn = i
	goto p
I:
	a1 = ac + -9
	if 23 < uint32(a1) {
		au = ac
		goto j
	}
	if int32(1)<<(uint(a1)%32)&8388639 == 0 {
		au = ac
		goto j
	}
	R = R + 1
	goto H
J:
	a3 = R
	goto K
L:
	a4 = a3
	goto M
b:
	O = D
	G = N
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch O + 2 {
	case 0, 1:
		goto ac
	case 2:
		aL = O
		goto r
	case 3:
		goto s
	default:
		bm = O
	}
ad:
	H = G + bm
	if uint32(f) <= uint32(H) {
		O = 0
		G = H
		goto f
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if b7 == 0 {
		O = 1
		G = H
		goto f
	}
	m.StepsLeft = a - 1
	b8 = Fn7141(m, 0, H, f-H)
	b = m.M
	a = m.StepsLeft
	O = b8
	G = H
	goto f
ae:
	bk = base.B2i32(uint32(f) < uint32(c))
	E = K - bk&base.B2i32(K == c)
	N = c - bk
	F = af
	goto b
q:
	switch p + -1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l3 == base.I32_extend8_s(bg) {
		goto ah
	}
	bh = p
ai:
	if l3 != -1 {
		goto aj
	}
	bi = p
ak:
	if bg == av {
		goto al
	}
	bj = bi
am:
	t = l
	o = f
	u = g
	v = j
	w = d
	x = n
	h = c + 1
	y = e
	z = bj
	goto c
Y:
	aE = 0
	m.StepsLeft = a - 1
	b1 = Fn7141(m, aE, aE, aE)
	b = m.M
	a = m.StepsLeft
	goto q
Z:
	switch p {
	default:
		ae = d
		S = e
	case 1:
		goto an
	case 2:
		goto ao
	}
ap:
	if S != f {
		goto aq
	}
	K = S
	az = ae
ar:
	if g == 0 {
		goto as
	}
	base.MemoryCopy(m, az, f, g)
as:
	af = az + g
	if l0 != 0 {
		goto at
	}
	if uint32(c) <= uint32(f) {
		E = K
		N = c
		F = af
		goto b
	}
	E = K - base.B2i32(K == c)
	N = c + -1
	F = af
	goto b
an:
	ax = c - e
	if ax == 0 {
		goto au
	}
	base.MemoryCopy(m, d, e, ax)
au:
	ae = d + ax
	S = c
	goto ap
ao:
	aw = c + (e ^ -1)
	if aw == 0 {
		goto av
	}
	base.MemoryCopy(m, d, e, aw)
av:
	E = c
	N = c
	F = d + aw
	goto b
aq:
	ay = c - S
	if ay == 0 {
		goto aw
	}
	base.MemoryCopy(m, ae, S, ay)
aw:
	K = c
	az = ae + ay
	goto ar
at:
	a6 = 0
	m.StepsLeft = a - 1
	L = Fn2939(m, l0, a6, a6, q+28)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if L == 0 {
		goto ae
	}
	bV = *(*int32)(unsafe.Add(b, uint32(q)+28))
	a7 = bV + l
	m.StepsLeft = a - 1
	a8 = Fn5417(m, j, a7)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(q)+28))
	ba = 0
	s = L
	ag = a9
	aA = ba
	T = ba
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ag == 0 {
		goto t
	}
	bb = 1
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if bY != 0 {
		goto ay
	}
	aB = T
	aC = 0
	ah = bb
u:
	s = s + ah
	ag = ag - ah
	aA = aB
	T = aC
	goto ax
v:
	t = a7
	o = aD
	u = a9 + L - aD
	v = a8
	w = a8 + (af - j)
	x = L
	h = L
	y = L
	z = 0
	goto c
t:
	switch T&255 + -10 {
	case 0:
		goto az
	default:
		be = s
	case 3:
		goto w
	}
aA:
	aD = be
	goto v
ay:
	m.StepsLeft = a - 1
	bc = Fn7140(m, s, ag)
	b = m.M
	a = m.StepsLeft
	switch bc + 2 {
	case 0, 1:
		goto aB
	case 2:
		goto t
	default:
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	aB = T
	aC = bZ
	ah = bc
	goto u
aB:
	bd = 0
	m.StepsLeft = a - 1
	b0 = Fn7140(m, bd, bd)
	b = m.M
	a = m.StepsLeft
	aB = aA
	aC = T
	ah = bb
	goto u
w:
	be = s + -1
	goto aA
az:
	if aA&255 != 13 {
		goto w
	}
	aD = s + -2
	goto v
ag:
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b2 == av {
		goto aC
	}
	aF = c + (e ^ -1)
	if aF == 0 {
		goto aD
	}
	base.MemoryCopy(m, d, e, aF)
aD:
	E = c
	N = c
	F = d + aF
	goto b
af:
	t = l
	o = f
	u = g
	v = j
	w = d
	x = n
	h = c + 1
	y = e
	z = 0
	goto c
aC:
	aG = c - e
	if aG == 0 {
		goto aE
	}
	base.MemoryCopy(m, d, e, aG)
aE:
	bf = c + 1
	t = l
	o = f
	u = g
	v = j
	w = d + aG
	x = n
	h = bf
	y = bf
	z = 0
	goto c
ah:
	bh = 1
	goto ai
aj:
	bi = bh
	goto ak
al:
	bj = 2
	goto am
aa:
	aI = c + D
	aJ = aI - e
	if aJ == 0 {
		goto aF
	}
	base.MemoryCopy(m, d, e, aJ)
aF:
	t = l
	o = f
	u = g
	v = j
	w = d + aJ
	x = n
	h = aI
	y = aI
	z = 0
	goto c
ab:
	aH = c + (e ^ -1)
	if aH == 0 {
		goto aG
	}
	base.MemoryCopy(m, d, e, aH)
aG:
	E = c
	N = c
	F = d + aH
	goto b
r:
	aM = G - E
	if aM == 0 {
		goto aH
	}
	base.MemoryCopy(m, F, E, aM)
aH:
	by = l
	bz = G + aL
	bA = f
	bB = g
	V = j
	aS = n
	bC = aL
	aT = F + aM
	goto l
s:
	bl = 1
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if b6 == aa {
		aL = bl
		goto r
	}
	bm = bl
	goto ad
ac:
	aK = 0
	m.StepsLeft = a - 1
	b5 = Fn7141(m, aK, aK, aK)
	b = m.M
	a = m.StepsLeft
	goto s
n:
	aO = A - ai
	if aO == 0 {
		goto aI
	}
	base.MemoryCopy(m, C, ai, aO)
aI:
	bs = 0
	B = C
	aj = aO
	aP = bs
	U = bs
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aj == 0 {
		goto x
	}
	bt = 1
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if cd != 0 {
		goto aK
	}
	aQ = U
	aR = 0
	ak = bt
y:
	B = B + ak
	aj = aj - ak
	aP = aQ
	U = aR
	goto aJ
o:
	bp = 1
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if ca == aa {
		br = bp
		goto n
	}
	bq = bp
	goto X
W:
	aN = 0
	m.StepsLeft = a - 1
	b9 = Fn7141(m, aN, aN, aN)
	b = m.M
	a = m.StepsLeft
	goto o
z:
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	by = ar
	bz = A + base.B2i32(cg == aa)
	bA = k
	bB = as
	V = C
	aS = ab
	bC = br
	aT = bx
	goto l
x:
	switch U&255 + -10 {
	case 0:
		goto aL
	default:
		bw = B
	case 3:
		goto A
	}
aM:
	bx = bw
	goto z
aK:
	m.StepsLeft = a - 1
	bu = Fn7140(m, B, aj)
	b = m.M
	a = m.StepsLeft
	switch bu + 2 {
	case 0, 1:
		goto aN
	case 2:
		goto x
	default:
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	aQ = U
	aR = ce
	ak = bu
	goto y
aN:
	bv = 0
	m.StepsLeft = a - 1
	cf = Fn7140(m, bv, bv)
	b = m.M
	a = m.StepsLeft
	aQ = aP
	aR = U
	ak = bt
	goto y
A:
	bw = B + -1
	goto aM
aL:
	if aP&255 != 13 {
		goto A
	}
	bx = B + -2
	goto z
}
func Fn3020(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, k, l, P, n, e, Q, o, R, S, T, U, V, p, W, X int32
	var Y, Z, q, aa, ab, ac, ad, r, s, ae, af, ag, t, u, ah, v int32
	var ai, aj, ak, al, am, w, an, ao, ap, x, b, d, aq, ar, as, at int32
	var au, y, av, aw, ax, ay, az, z, aA, aB, aC, g, A, aD, B, C int32
	var h, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, D int32
	var aS, E, F, aT, G, aU, aV, aW, H, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, i, a7, a8, a9, f, j, ba, bb, bc, bd, be, I, bf int32
	var bg, bh, bi, J, bj, bk, bl, bm, bn, bo, bp, bq, K, br, L, bs int32
	var bt, bu, bv, N, bw, bx, by, bz int32
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O == 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, _consts[93]))
	if k&1 == 0 {
		p = k
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	n = l + P*28
	e = l
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(n) <= uint32(e) {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if Q != 101 {
		goto d
	}
	o = e + 28
	if uint32(n) <= uint32(o) {
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if R != 101 {
		goto r
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(S)
	e = o
	goto h
f:
	m.StepsLeft = c
	return
g:
	if p&4 == 0 {
		goto i
	}
	W = 0
	X = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if X&4 == W {
		goto i
	}
	m.StepsLeft = c - 1
	Fn138(m, 11249468, 1434, l0)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
i:
	Z = *(*int32)(unsafe.Add(a, _consts[95]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Z == q {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = c - 1
	ab = Fn5417(m, aa, q<<2)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, _consts[95])) = ad
s:
	r = *(*int32)(unsafe.Add(a, _consts[96]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if r == s {
		u = r
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = c - 1
	af = Fn5417(m, ae, s*28)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = af
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, _consts[96])) = t
	u = t
t:
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ah == v {
		w = u
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = c - 1
	aj = Fn5417(m, ai, v<<4)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[97])) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aj
	am = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	w = am
u:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an | 33554432
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ap = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ao + base.B2i32(ap != -1)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b = x
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(x+w*28) <= uint32(b) {
		goto w
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch d + -253 {
	case 0:
		goto x
	case 1, 2:
		goto y
	default:
	}
	if uint32(d+-43) < 2 {
		goto c
	}
	if uint32(d+-46) < 2 {
		goto c
	}
	switch d + -62 {
	case 0:
		goto j
	case 1:
		goto a
	case 2:
		goto z
	default:
	}
	switch d + -77 {
	case 0:
		goto c
	case 1:
		goto k
	default:
	}
	switch d + -107 {
	case 0:
		goto A
	case 1, 2, 3:
		goto a
	case 4:
		goto j
	default:
	}
	switch d + -125 {
	case 0:
		goto c
	case 1:
		goto k
	default:
	}
	switch d + -151 {
	case 0:
		goto B
	case 1:
		goto c
	default:
	}
	if uint32(d+-187) < 2 {
		goto l
	}
	switch d + -195 {
	case 0:
		goto l
	case 1, 2:
		goto a
	case 3:
		goto c
	default:
	}
	if d == 42 {
		goto e
	}
	if d == 162 {
		goto C
	}
	if d == 169 {
		goto c
	}
	if d == 203 {
		goto c
	}
	if d != 208 {
		goto a
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq + ar*28
a:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if I != 1 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf + bg<<4
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if J != 1 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj + bk<<4
n:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if bn&6 == 0 {
		goto F
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = (bo+bp)<<4 + 48
F:
	bq = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[99]))))
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(L+K<<2)+2)))
	if bs&128 == bq {
		goto o
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if uint32(bu) <= uint32(bt) {
		goto o
	}
	m.StepsLeft = c - 1
	Fn4778(m, b)
	a = m.M
	c = m.StepsLeft
o:
	bv = *(*int32)(unsafe.Add(a, _consts[101]))
	N = 2
	bw = *(*int32)(unsafe.Add(a, uint32(L+br<<(uint(N)%32))))
	m.StepsLeft = c - 1
	bx = Fn4779(m, bw, b)
	a = m.M
	c = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(bv+bx<<(uint(N)%32))))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	b = b + 28
	goto v
p:
	V = *(*int32)(unsafe.Add(a, _consts[93]))
	p = V
	goto g
d:
	e = e + 28
	goto h
q:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(U)
	goto d
r:
	T = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = T
	goto d
b:
	m.StepsLeft = c
	return
w:
	m.StepsLeft = c - 1
	Fn3016(m, l0, 0)
	a = m.M
	c = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	goto f
l:
	a4 = *(*int32)(unsafe.Add(a, _consts[102]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+120))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(a5+a6<<4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	f = a8
	j = a9
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j == 0 {
		goto H
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ba == 0 {
		goto I
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + bc*28 - b
I:
	f = f + (a7<<1&8 ^ 24)
	j = j + -1
	goto G
j:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if a2&1 == 0 {
		goto a
	}
	a3 = 161
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(a3)
	goto a
A:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aZ&1 != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0 + a1*28
	goto a
k:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX + aY*28 - b
	goto a
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = aS * 28
	F = D + E
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(F+-4))))
	if aT == 103 {
		goto J
	}
	G = -28
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(F+G)+27)))
	if aU != 0 {
		H = D
		goto L
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	H = aW
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H + E
	goto a
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ + aR*28
	goto a
x:
	m.StepsLeft = c - 1
	Fn4923(m, l0, b)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aL&128 == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = base.I32_div_s(b-aM, int32(28))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn3022(m, l0, aN, aO)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto e
y:
	aB = *(*int32)(unsafe.Add(a, _consts[103]))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = aC
	A = b + 4
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aB + aD*20
	if g < 2 {
		goto N
	}
	g = g + -1
	A = B + 12
	goto M
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ay+az<<4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + z*28
	goto a
z:
	as = *(*int32)(unsafe.Add(a, _consts[102]))
	at = *(*int32)(unsafe.Add(a, uint32(as)+120))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = at + au<<4
	av = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if av != 11 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = (aw + 7) & -8
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ax + 16
	goto a
N:
	if d == 254 {
		goto O
	}
	C = 4
P:
	h = *(*int32)(unsafe.Add(a, uint32(B+C)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aE&128 == 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = base.I32_div_s(b-aF, int32(28))
	m.StepsLeft = c - 1
	Fn3022(m, l0, aG, h)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	aI = 42
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + h*28
	goto a
O:
	C = 8
	goto P
J:
	G = -56
	goto K
H:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + be*28 - b
	goto a
D:
	if I&6 == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (bh+bi)<<4 + 48
	goto m
E:
	if J&6 == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = (bl+bm)<<4 + 48
	goto n
}
func Fn3147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, q, c, f, z, aO, aP, aQ, aR, af, ag, aS, aT, A, B int32
	var aU, ah, C, ai, r, s, aV, aj, aW, aX, ak, D, al, E, F, aY int32
	var aZ, a0, k, l, am, an, G, H, I, a1, J, h, a2, ao, t, ap int32
	var K, a3, a4, p, L, a5, a6, N, aq, ar, u, as, v, O, at, j int32
	var P, a7, a8, a9, Q, au, ba, w, R, n, d, i, bb, bc, bd, be int32
	var bf, bg, S, bh, bi, bj, bk, bl, bm, av, bn, bo, aw, ax, bp, T int32
	var bq, br, bs, bt, bu, U, bv, ay, az, bw, V, bx, by, bz, bA, bB int32
	var W, bC, bD, bE, aA, o, aB, bF, bG, aC, aD, bH, X, aE, bI, bJ int32
	var Y, Z, bK, aF, aa, aG, x, y, bL, aH, bM, bN, aI, ab, aJ, ac int32
	var ad, aK, bO, bP, bQ, bR, bS, ae, aL, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, aM, b6, e int32
	_, _, _ = aS, bI, bY
	aN = m.G0
	g = aN - 48
	m.G0 = g
	q = l1 + 16
	c = l0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(f)+196))
	if l3 == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f != aO {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = aP
	d = aQ
n:
	if n < 16 {
		goto C
	}
	i = c + n
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bb != 0 {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+196))
	if bd == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	be = Fn3126(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bg&1 != 0 {
		goto o
	}
	S = 0
	if d == S {
		e = S
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if bh&1 == 0 {
		e = S
		goto b
	}
o:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bi) < 1073741824 {
		goto E
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if bj&4 != 0 {
		goto p
	}
E:
	if l2&-3 != 0 {
		goto F
	}
	if d == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3133(m, d, l1)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = 11252456
b:
	m.G0 = g + 48
	m.StepsLeft = b
	return e
q:
	e = 11252456
	goto b
p:
	m.StepsLeft = b - 1
	aM = Fn118(m, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aM != 0 {
		c = aM
		goto B
	}
	goto q
c:
	e = 0
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o == 0 {
		goto H
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aB) < 2 {
		X = o
		goto I
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bF&64 != 0 {
		aC = o
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + -1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = bG
J:
	m.StepsLeft = b - 1
	aD = Fn5221(m, aC)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	X = aD
I:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aE != 0 {
		Y = aE
		goto K
	}
	m.StepsLeft = b - 1
	bI = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = bJ
K:
	Z = *(*int32)(unsafe.Add(a, uint32(X)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Z+(bK|Y)<<2)))
	if aF == -1 {
		goto r
	}
	aa = Z + aF
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aG == l1 {
		ac = aa
		goto s
	}
	x = aa
	y = aG
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bL != Y {
		goto i
	}
	if y == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aH != bM {
		goto i
	}
	m.StepsLeft = b - 1
	bN = Fn7207(m, y+16, l1+16, aH)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		ac = x
		goto s
	}
i:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aI == -1 {
		goto r
	}
	ab = Z + aI
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if aJ != l1 {
		x = ab
		y = aJ
		goto L
	}
	ac = ab
s:
	ad = ac
M:
	if ad != 0 {
		e = ad
		goto b
	}
H:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(aK)+196))
	if bO == 0 {
		ae = aK
		goto N
	}
	m.StepsLeft = b - 1
	bP = Fn3126(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if bR&1 == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = bS
N:
	aL = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if aL&8192 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn3140(m, ae, l1)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = 11252456
	goto b
j:
	if l3 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	goto e
f:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+196))
	if bE != 0 {
		goto P
	}
	aA = 11252456
Q:
	e = aA
	goto b
t:
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3123(m, k, f, l1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto f
m:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if aR == 0 {
		goto R
	}
	af = f + 84
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag != 0 {
		A = ag
		goto S
	}
	m.StepsLeft = b - 1
	aS = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = aT
S:
	B = *(*int32)(unsafe.Add(a, uint32(af)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(B+(aU|A)<<2)))
	if ah == -1 {
		goto u
	}
	C = B + ah
	ai = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ai == l1 {
		E = C
		goto v
	}
	r = C
	s = ai
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aV != A {
		goto k
	}
	if s == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aj != aW {
		goto k
	}
	m.StepsLeft = b - 1
	aX = Fn7207(m, s+16, l1+16, aj)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		E = r
		goto v
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ak == -1 {
		goto u
	}
	D = B + ak
	al = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if al != l1 {
		r = D
		s = al
		goto T
	}
	E = D
v:
	F = E
U:
	if F != 0 {
		goto V
	}
R:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aY != 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aZ == 0 {
		goto j
	}
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3120(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto f
V:
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l&14 == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, _consts[104]))
	if am != 0 {
		h = am
		goto W
	}
	an = 11252760
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	if G != 0 {
		goto Y
	}
	J = 0
w:
	h = J
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if a2 == h {
		goto h
	}
	if l&8 == 0 {
		goto Z
	}
	if h == 0 {
		goto g
	}
	if h == f {
		goto g
	}
	ao = f
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if t == 0 {
		goto ab
	}
	if t != h {
		ao = t
		goto aa
	}
ab:
	if t == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ap = Fn5198(m, h+84, l1)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(ap)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if a3&4 == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if a4 == h {
		p = K
		goto ac
	}
g:
	p = 0
ac:
	if p == 0 {
		goto ad
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if l&16 != 0 {
		j = p
		P = L
		goto l
	}
	if L&16 == 0 {
		j = p
		P = L
		goto l
	}
ad:
	if l&1 != 0 {
		goto h
	}
Z:
	if l&4 == 0 {
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if a5 != f {
		goto j
	}
	goto t
u:
	F = 0
	goto U
a:
	m.StepsLeft = b
	return 0
l:
	if P&16 == 0 {
		goto af
	}
	if z != 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a7 + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8514452, g+32)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
h:
	j = k
	P = l
	goto l
Y:
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if H == 0 {
		goto ag
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a1 != 1 {
		J = I
		goto w
	}
	if I != 0 {
		J = I
		goto w
	}
ag:
	an = G + 32
	goto X
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	N = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if h != 0 {
		goto ah
	}
	at = 0
ai:
	if at == 0 {
		goto t
	}
	goto h
ah:
	aq = 1
	if N == h {
		O = aq
		goto x
	}
	ar = N
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if u == 0 {
		goto ak
	}
	if u != h {
		ar = u
		goto aj
	}
ak:
	if u != 0 {
		O = aq
		goto x
	}
	as = h
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if v == N {
		goto am
	}
	if v != 0 {
		as = v
		goto al
	}
am:
	O = base.B2i32(v != 0)
x:
	at = O
	goto ai
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if a9 == 0 {
		goto an
	}
	Q = 0
	if l3 == Q {
		e = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	e = Q
	goto b
an:
	au = 0
	ba = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if ba&33554431 == au {
		w = au
		goto ao
	}
	w = j
ao:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if l3 == 0 {
		n = R
		d = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	n = R
	d = w
	goto n
d:
	e = i
	goto b
C:
	if n <= -1 {
		goto e
	}
	if n != 0 {
		goto c
	}
	goto f
D:
	if d == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ay&7296 == 0 {
		goto d
	}
	if ay&128 != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, _consts[104]))
	if az != 0 {
		V = az
		goto ap
	}
	m.StepsLeft = b - 1
	bw = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	V = bw
ap:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bx != V {
		goto aq
	}
	W = 1
y:
	if W == 0 {
		goto c
	}
	e = i
	goto b
F:
	if d == 0 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw&7296 == 0 {
		goto ar
	}
	if aw&128 != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[104]))
	if ax != 0 {
		T = ax
		goto as
	}
	m.StepsLeft = b - 1
	bp = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	T = bp
as:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bq != T {
		goto at
	}
	U = 1
A:
	if U != 0 {
		e = i
		goto b
	}
	goto c
G:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	av = 16
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bm + av
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8428791, g+av)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bo != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto d
ar:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bv&33554431 != 0 {
		goto d
	}
	goto z
at:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if br&8 == 0 {
		U = 0
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	m.StepsLeft = b - 1
	bu = Fn3122(m, bt, T)
	a = m.M
	b = m.StepsLeft
	U = bu
	goto A
aq:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if by&8 == 0 {
		W = 0
		goto y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	m.StepsLeft = b - 1
	bB = Fn3122(m, bA, V)
	a = m.M
	b = m.StepsLeft
	W = bB
	goto y
P:
	aA = 0
	goto Q
r:
	ad = 0
	goto M
O:
	if aL&32768 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	bU = Fn3141(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto q
	}
au:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(bW) {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bX != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	bY = Fn3113(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
av:
	if l2&-3 != 0 {
		goto aw
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g))) = b1 + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8428791, g)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
aw:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	b4 = Fn5225(m, b3, l1, 11252440)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	e = b4
	goto b
}
func Fn4128(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, w, Z, aa, e, ab, c, ac, ad, ae, af, j, ag, x, ah int32
	var y, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, k, at, au, av int32
	var aw, l, n, ax, ay, o, z, az, aA, aB, aC, aD, aE, A, aF, aG int32
	var aH, B, aI, aJ, aK, C, D, aL, p, aM, q, aN, aO, d, E, F int32
	var aP, aQ, aR, aS, G, aT, H, aU, aV, I, aW, J, aX, K, aY, g int32
	var aZ, a0, L, r, a1, h, a2, a3, N, a4, O, a5, P, a6, a7, Q int32
	var a8, a9, s, ba, R, bb, S, bc, bd, be, bf, bg, bh, bi, bj, T int32
	var t, bk, bl, bm, bn, bo, bp, bq, U, br, bs, bt, u, bu, V, bv int32
	var W, bw, bx, by, bz, bA, bB, v, bC, X, bD, Y, bE, bF, bG int32
	_ = bj
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 == 0 {
		goto l
	}
	e = l0 + f
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn4127(m, e, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[15]))
	if ad == 0 {
		goto m
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ae&6 == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ag == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ah + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	if 4294967293 < uint32(c+-1) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am&6 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+an)+8)) = 0
f:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bG
l:
	if i == 8 {
		goto o
	}
	if i != 1 {
		e = 0
		goto c
	}
	e = f
	goto c
o:
	w = l0 + f
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if Z != 0 {
		e = w
		goto c
	}
	m.StepsLeft = b - 1
	Fn4129(m, f, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		e = 11252440
		goto c
	}
a:
	m.StepsLeft = b
	return 0
m:
	switch c + 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if as != 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+64))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if at != 62 {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k)+25)))
	if au != 1 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[105]))
	if av != 1426 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aw == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ay
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if z&65280 == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
k:
	m.StepsLeft = b - 1
	Fn3015(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bA&6 == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bC == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, bE)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
g:
	m.StepsLeft = b
	return l1 + 28
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ar)+8)) = 2
	goto b
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 3
	goto b
d:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD != 0 {
		goto r
	}
	A = 0
s:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = aH + 3
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aJ == 1 {
		C = B
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	C = aK + B
t:
	D = aI & 776
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = C << 4
	aM = *(*int32)(unsafe.Add(a, _consts[106]))
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(p) <= uint32(aM-q) {
		goto u
	}
	m.StepsLeft = b - 1
	aN = Fn3574(m, p)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = aN
	E = D | 1376256
v:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aP&16 == F {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = aQ
x:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	aT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aU == H {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4837(m, d)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
y:
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if I != 0 {
		g = I
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	J = Fn5415(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if K == 0 {
		goto A
	}
	base.MemoryFill(m, J, int32(0), K)
A:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g = aY
z:
	if g&1 == 0 {
		L = g
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[108]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+g)))
	L = a0
B:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = L
	*(*int32)(unsafe.Add(a, _consts[91])) = d
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if a1&260 != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if h == 0 {
		goto h
	}
	if h&1 == 0 {
		N = h
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[108]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+h)))
	N = a3
C:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a4 == 1 {
		goto D
	}
	O = 11164416
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	P = N + a5<<2
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a6 == 3 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn384(m, d, P)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
h:
	Q = *(*int32)(unsafe.Add(a, _consts[105]))
	if Q != 1426 {
		goto F
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if a8&6 == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ba == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	S = bb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
i:
	be = *(*int32)(unsafe.Add(a, _consts[91]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.StepsLeft = b
	return bf | 1
r:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + aE
	goto s
u:
	*(*int32)(unsafe.Add(a, _consts[107])) = q + p
	d = q
	E = D | 1114112
	goto v
w:
	m.StepsLeft = b - 1
	aR = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	G = aR
	goto x
D:
	O = 11164420
	goto E
F:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bg | 131072
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if bi&4 == 0 {
		goto G
	}
	bj = 312
	T = *(*int32)(unsafe.Add(a, _consts[109]))
	t = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, _consts[107])) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, _consts[106])) = bl
	*(*int32)(unsafe.Add(a, _consts[109])) = t
	m.StepsLeft = b - 1
	Fn5416(m, T)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
H:
	m.StepsLeft = b - 1
	Fn3015(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[15]))
	if bq == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(U)+24)))
	if br == 149 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11253092
I:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bs&6 == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if bu == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
j:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if by&6 == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bz)+8)) = 0
	goto f
G:
	*(*int32)(unsafe.Add(a, _consts[107])) = d
	goto H
}
func Fn4233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, d, aT, c, W, X, Y, Z, D, aa, h, g, ab, aU, E, aV int32
	var ac, aW, ad, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, ae, a8 int32
	var a9, af, ba, bb, bc, bd, be, e, ag, ah, ai, aj, ak, bf, bg, al int32
	var k, bh, bi, bj, t, bk, am, an, bl, bm, l, bn, ao, ap, aq, bo int32
	var F, ar, bp, u, bq, br, s, as, bs, bt, G, H, bu, at, bv, bw int32
	var au, bx, by, bz, av, i, q, bA, bB, j, I, J, bC, v, aw, w int32
	var bD, K, L, ax, x, r, bE, ay, az, bF, aA, n, bG, bH, bI, bJ int32
	var bK, f, aB, bL, bM, N, O, bN, aC, P, aD, y, z, bO, aE, bP int32
	var bQ, aF, Q, aG, R, S, aH, A, bR, bS, bT, aI, bU, aJ, bV, aK int32
	var aL, B, bW, bX, T, o, aM, aN, aO, bY, U, aP, bZ, C, b0 int32
	var p, aQ, V, aR float64
	var b1, b2, b3 int64
	_ = bL
	aS = m.G0
	d = aS - 32
	m.G0 = d
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + aT
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch W + -7 {
	case 0:
		av = l0
		goto k
	default:
		D = l0
		aa = W
	case 3:
		goto s
	}
t:
	switch aa + -6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if by != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
k:
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	q = l1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch bA + -4 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	case 6:
		goto A
	}
	m.StepsLeft = b - 1
	bH = Fn3621(m, i, q, d+16, l4)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	switch bH + -4 {
	case 0:
		goto B
	default:
	case 2:
		goto C
	}
g:
	o = 11252440
h:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aM&65280 == 0 {
		C = o
		goto l
	}
	if aM&255 != 10 {
		U = o
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = aN + 8
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+17)))
	if bY == 0 {
		C = aO
		goto l
	}
	U = aO
D:
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bZ + 1
	C = U
l:
	b3 = *(*int64)(unsafe.Add(a, uint32(C)))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(c))) = b3
	goto b
s:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = X + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if Z == 7 {
		av = Y
		goto k
	}
	D = Y
	aa = Z
	goto t
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
v:
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bh + 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bi != 0 {
		t = l1
		goto E
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	t = 11252440
E:
	if l2 != 1 {
		an = t
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bk == 1 {
		goto G
	}
	am = 0
H:
	an = t + am
F:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	m.StepsLeft = b - 1
	l = m.T0[bm].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, an, 3, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if l == 0 {
		goto I
	}
	if c == l {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ao&65280 == 0 {
		u = l
		goto n
	}
	if ao&255 != 10 {
		F = l
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = ap + 8
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+17)))
	if bo == 0 {
		u = aq
		goto n
	}
	F = aq
K:
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp + 1
	u = F
n:
	b1 = *(*int64)(unsafe.Add(a, uint32(u)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(c))) = b1
e:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	au = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, k)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
u:
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	g = l1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch ab {
	case 0:
		goto M
	case 1, 2, 3, 5:
		af = ab
		goto o
	case 4:
		goto N
	case 6:
		goto O
	default:
	case 10:
		goto P
	}
	m.StepsLeft = b - 1
	Fn3618(m, g, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
c:
	ag = 1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = 0
	if e < ai {
		goto Q
	}
	aj = e + ag
R:
	if uint32(ah) < uint32(aj) {
		al = ag
		goto S
	}
	if -1 < e {
		ak = e
		goto T
	}
	ak = ah + e
T:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h+ak+16))))
	bg = *(*int32)(unsafe.Add(a, uint32(bf<<2)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	al = 6
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	goto b
N:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	e = be
	goto c
U:
	m.StepsLeft = b - 1
	bc = Fn5109(m, g, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = bc
	goto c
P:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	g = ba + 8
	goto L
o:
	if af&255 != 5 {
		goto U
	}
	p = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.I64_reinterpret_f64(p)&9223372036854775807 <= 9218868437227405311 {
		goto V
	}
	e = 0
	goto c
M:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a3&64 != 0 {
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a4 + 1
W:
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a6&64 != 0 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
O:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aU)
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(E)+16)))
	if 57 < aV {
		goto m
	}
	ac = 16
	aW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ad = 0
	m.StepsLeft = b - 1
	aX = Fn5102(m, E+ac, aW, d+ac, ad, 1, ad, d+28)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 4 {
		goto m
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aZ != 1 {
		goto X
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8565367, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
X:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = a2
	goto c
a:
	m.StepsLeft = b
	return
p:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	af = a9
	goto o
V:
	if base.F64_gt(p, float64(2.147483647e+09)) != 0 {
		goto Y
	}
	if base.F64_lt(p, float64(-2.147483648e+09)) == 0 {
		goto Z
	}
Y:
	aQ = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aQ)), p)
	if base.F64_lt(V, float64(0)) != 0 {
		goto aa
	}
	aR = V
ab:
	e = base.I32_trunc_sat_f64_u(aR)
	goto c
Z:
	e = base.I32_trunc_sat_f64_s(p)
	goto c
aa:
	aR = base.F64_add(base.F64_ceil(V), aQ)
	goto ab
Q:
	aj = ai - e
	goto R
G:
	am = 16
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto e
J:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if br != 10 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if as != 1 {
		goto ac
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(c))) = b2
	m.StepsLeft = b - 1
	Fn5410(m, s)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto e
ac:
	*(*int32)(unsafe.Add(a, uint32(s))) = as + -1
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	at = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if at&65280 == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bv + 1
	goto e
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bR&4 == 0 {
		goto ad
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(bS) <= uint32(A) {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aI = bT + A<<4
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if bU == 0 {
		goto g
	}
	o = aI
	goto h
f:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aB != 0 {
		N = aB
		goto ae
	}
	m.StepsLeft = b - 1
	bL = Fn5285(m, f)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = bM
ae:
	O = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(O+(bN|N)<<2)))
	if aC == -1 {
		goto q
	}
	P = O + aC
	aD = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aD == f {
		R = P
		goto r
	}
	y = P
	z = aD
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bO != N {
		goto j
	}
	if z == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aE != bP {
		goto j
	}
	m.StepsLeft = b - 1
	bQ = Fn7207(m, z+16, f+16, aE)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		R = y
		goto r
	}
j:
	aF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aF == -1 {
		goto q
	}
	Q = O + aF
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aG != f {
		y = Q
		z = aG
		goto af
	}
	R = Q
r:
	S = R
ag:
	if S != 0 {
		goto ah
	}
	aH = 11252440
ai:
	o = aH
	goto h
A:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	q = bG + 8
	goto x
z:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < I {
		f = j
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 47 < I {
		goto aj
	}
	if I != 45 {
		f = j
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((bC+-58)&255) < 246 {
		f = j
		goto f
	}
aj:
	v = j + 16
	aw = d + 28
	w = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	K = base.B2i32(bD == 45)
	L = int32(*(*int8)(unsafe.Add(a, uint32(v+K))))
	if uint32(J) < 2 {
		goto ak
	}
	if L == 48 {
		n = w
		goto d
	}
ak:
	ax = J - K
	if 10 < ax {
		n = w
		goto d
	}
	if L < 51 {
		goto al
	}
	if ax == 10 {
		n = w
		goto d
	}
al:
	x = K + 1
	r = L + -48
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = r
	if J != x {
		goto an
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bE != 45 {
		goto ao
	}
	ay = 0
	if r+-1 < ay {
		n = ay
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0 - r
ap:
	n = 1
d:
	if n != 0 {
		goto i
	}
	f = j
	goto f
y:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bB
	goto i
an:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(v+x))))
	aA = (bF + -48) & 255
	if 9 < uint32(aA) {
		n = w
		goto d
	}
	x = x + 1
	r = r*10 + aA
	goto am
ao:
	az = 0
	if r < az {
		n = az
		goto d
	}
	goto ap
B:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bK
	goto i
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = bJ
	goto f
q:
	S = 0
	goto ag
ah:
	aH = S
	goto ai
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aK = aJ + (bV|A)<<2
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != -1 {
		goto ar
	}
	T = 0
as:
	if T != 0 {
		o = T
		goto h
	}
	goto g
ar:
	B = aJ + aL
	bW = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bW != A {
		goto at
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if bX == 0 {
		T = B
		goto as
	}
at:
	aK = B + 12
	goto aq
}
func Fn4511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, o, w, x, g, y, c, aF, aG, H, I, aH, J, p, q, K int32
	var L, aI, r, N, O, aJ, aK, s, aL, aM, aN, P, aO, Q, aP, R int32
	var d, S, T, aQ, U, aR, aS, aT, V, aU, aV, aW, aX, z, aY, aZ int32
	var W, a0, e, a1, A, a2, a3, X, a4, Y, h, a5, B, t, i, a6 int32
	var a7, Z, a8, a9, aa, C, ab, ba, ac, ad, j, ae, af, ag, ah, ai int32
	var aj, ak, al, bb, bc, am, D, an, ao, E, bd, be, ap, aq, bf, bg int32
	var bh, k, ar, bi, as, bj, bk, at, l, au, bl, av, bm, aw, bn, bo int32
	var ax, bp, bq, br, ay, u, az, F, bs, n, bt, aA, bu, bv, bw, bx int32
	var by, aB, G, bz, bA, bB, v, bC, bD, aC, aD, f int32
	var bE, bF int64
	_ = by
	aE = m.G0
	o = aE - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto j
	}
	s = 0
k:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[91])) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aN&16 != 0 {
		goto l
	}
	P = 212
m:
	aO = *(*int32)(unsafe.Add(a, uint32(aM+P)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Q
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if s != 0 {
		goto n
	}
	R = 7
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = R
	if s != 0 {
		goto p
	}
	d = 10170688
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if aP&64 != 0 {
		goto r
	}
	S = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = S
	T = w & 134217728
	if T == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aQ != 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aS
f:
	if g != 11253396 {
		goto u
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = W
	*(*int32)(unsafe.Add(a, _consts[113])) = W
v:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a1 != 2 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if A&1 == 0 {
		X = A
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[108]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+A)))
	X = a3
x:
	if X != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3646(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
y:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(h) <= uint32(a5) {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if a6&1 != 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7 + i*28
A:
	Z = B << 4
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+44))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	aa = a8 + a9
	if aa != i {
		goto B
	}
	C = l0 + Z + 41
	ab = i - B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ba != 0 {
		goto g
	}
	ac = ab + 1
	if ac != 0 {
		C = C + -16
		ab = ac
		goto C
	}
c:
	am = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if uint32(am) <= uint32(h) {
		goto D
	}
	D = h<<4 + l0 + 56
	an = h - am
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	ao = an + 1
	if ao != 0 {
		D = D + 16
		an = ao
		goto E
	}
D:
	E = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if E&1 == 0 {
		ap = E
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, _consts[108]))
	be = *(*int32)(unsafe.Add(a, uint32(bd+E)))
	ap = be
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ap
	*(*int32)(unsafe.Add(a, _consts[91])) = l0
	aq = *(*int32)(unsafe.Add(a, _consts[105]))
	if aq != 1426 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bf | 1
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return f
j:
	m.StepsLeft = b - 1
	c = Fn5201(m, y)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5205(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = l0 + 48
	I = 4
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = H
	q = aH + J<<(uint(I)%32)
	K = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int64)(unsafe.Add(a, uint32(p)))
	L = 8
	aI = *(*int32)(unsafe.Add(a, uint32(p+L)))
	*(*int32)(unsafe.Add(a, uint32(q+L))) = aI
	*(*int64)(unsafe.Add(a, uint32(q))) = bE
	r = K + 1
	N = 16
	O = p + N
	if O != H+y<<(uint(I)%32) {
		p = O
		q = q + N
		K = r
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK - aJ + r
	s = c
	goto k
a:
	m.StepsLeft = b
	return 0
l:
	P = 216
	goto m
n:
	R = 775
	goto o
p:
	d = s
	goto q
r:
	S = 6
	goto s
t:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(aT) {
		goto I
	}
	z = d
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn5260(m, z, aY, 117)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto f
I:
	m.StepsLeft = b - 1
	V = Fn5221(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = V
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aV&64 != 0 {
		z = V
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW + -1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	z = aX
	goto h
u:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto v
d:
	ay = 1
	u = *(*int32)(unsafe.Add(a, _consts[91]))
	if u == 0 {
		f = ay
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if az == 0 {
		f = ay
		goto b
	}
	F = 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bs == F {
		f = F
		goto b
	}
	if w&131072 != 0 {
		f = F
		goto b
	}
	if w&2097152 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn3232(m, n)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
e:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if bx&4 == 0 {
		goto K
	}
	by = 312
	aB = *(*int32)(unsafe.Add(a, _consts[109]))
	G = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, _consts[107])) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, _consts[106])) = bA
	*(*int32)(unsafe.Add(a, _consts[109])) = G
	m.StepsLeft = b - 1
	Fn5416(m, aB)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
L:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, _consts[15]))
	if bC == 0 {
		goto M
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if bD == 149 {
		aD = v
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = v
	aC = 11253092
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	aD = aC
N:
	f = aD | 1
	goto b
w:
	*(*int32)(unsafe.Add(a, _consts[91])) = l0
	if x != 0 {
		goto O
	}
	k = o
P:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	ar = *(*int32)(unsafe.Add(a, _consts[114]))
	if ar != 0 {
		as = ar
		goto Q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+52))
	as = bi
Q:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32))(m, l0, k)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[91])) = bk
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at == 0 {
		goto R
	}
	l = l0 + 48
	au = at
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if bl == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
i:
	ax = au + -1
	if ax != 0 {
		l = l + 16
		au = ax
		goto S
	}
R:
	if T == 0 {
		goto T
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn3653(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
T:
	if k != o {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5095(m, k)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
z:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bc&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + h*28
	goto c
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bb | 524288
	goto c
B:
	ad = i - B
	j = l0 + Z
	ae = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = j + (aa-i)<<4
	ag = 40
	ah = j + ag
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(af+ag))) = ai
	aj = 32
	bF = *(*int64)(unsafe.Add(a, uint32(j+aj)))
	*(*int64)(unsafe.Add(a, uint32(af+aj))) = bF
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ak = ai | ae
	al = ad + 1
	if al != 0 {
		ad = al
		j = j + -16
		ae = ak
		goto U
	}
	if ak&65280 == 0 {
		goto c
	}
	goto g
G:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bg | 131072
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto d
O:
	k = x
	goto P
J:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bv&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, n)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto e
K:
	*(*int32)(unsafe.Add(a, _consts[107])) = l0
	goto L
M:
	f = v + 28 | 1
	goto b
}
func Fn4593(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, j, bk, d, bl, f, k, g, ad, bm, bn, F, G, bo, ae, H int32
	var af, p, q, bp, ag, bq, br, ah, I, ai, J, r, aj, bs, ak, al int32
	var bt, am, bu, bv, s, bw, bx, by, an, bz, ao, bA, ap, aq, t, bB int32
	var bC, l, ar, bD, as, at, bE, au, bF, av, bG, K, bH, h, aw, bI int32
	var bJ, L, N, bK, ax, O, ay, u, v, bL, az, bM, bN, aA, P, aB int32
	var Q, w, aC, bO, aD, aE, bP, aF, bQ, x, bR, bS, bT, aG, bU, aH int32
	var bV, aI, aJ, y, bW, bX, n, aK, bY, aL, aM, bZ, aN, b0, b1, b2 int32
	var o, R, b3, aO, aP, S, aQ, z, A, b4, aR, b5, b6, aS, T, aT int32
	var U, B, aU, b7, aV, aW, b8, aX, b9, aY, aZ, ca, i, a0, cb, cc int32
	var V, W, cd, a1, X, a2, C, D, ce, a3, cf, cg, a4, Y, a5, Z int32
	var E, a6, ch, a7, a8, ci, a9, cj, ba, ck, bb, aa, ab, ac, cl, bc int32
	var cm, bd, cn, co, cp, be, bf, cq, cr, bg, cs, bh, ct, bi, cu, cv int32
	var e, cw, cx, c int32
	_, _, _ = bm, bI, cb
	bj = m.G0
	j = bj - 16
	m.G0 = j
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + bl
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k != 6 {
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ad != 0 {
		F = ad
		goto y
	}
	m.StepsLeft = b - 1
	bm = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = bn
y:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(G+(bo|F)<<2)))
	if ae == -1 {
		goto j
	}
	H = G + ae
	af = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if af == g {
		J = H
		goto k
	}
	p = H
	q = af
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bp != F {
		goto e
	}
	if q == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ag != bq {
		goto e
	}
	m.StepsLeft = b - 1
	br = Fn7207(m, q+16, g+16, ag)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		J = p
		goto k
	}
e:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ah == -1 {
		goto j
	}
	I = G + ah
	ai = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ai != g {
		p = I
		q = ai
		goto z
	}
	J = I
k:
	r = J
A:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 18 {
		goto B
	}
	if aj == 34 {
		goto C
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto D
	}
	ak = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l0+bs)+8)) = ak
	c = l1 + 28
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	cw = Fn3659(m, l0, e)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
	c = cw
	goto a
x:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bv == 0 {
		goto F
	}
	if k != 4 {
		goto G
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bw&4 == 0 {
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bx) <= uint32(s) {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = by + s<<4
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if bz != 0 {
		l = an
		goto m
	}
l:
	l = 0
m:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar == 18 {
		goto I
	}
	if ar == 34 {
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto K
	}
	as = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l0+bD)+8)) = as
	c = l1 + 28
	goto a
j:
	r = 0
	goto A
C:
	if r != 0 {
		goto M
	}
	c = l1 + 56
	goto a
B:
	if r == 0 {
		goto N
	}
	c = l1 + 56
	goto a
D:
	ak = 3
	goto E
N:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if bt != 1 {
		c = al
		goto a
	}
	e = al
	goto b
M:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if bu == 1 {
		e = am
		goto b
	}
	c = am
	goto a
O:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cv)+8)) = 2
	c = l1 + 28
	goto a
P:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if cu == 1 {
		e = bi
		goto b
	}
	c = bi
	goto a
f:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = ct
	goto a
d:
	cs = *(*int32)(unsafe.Add(a, _consts[15]))
	if cs != 0 {
		goto f
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bh == 18 {
		goto P
	}
	if bh != 34 {
		goto O
	}
	c = l1 + 56
	goto a
F:
	if 2 < uint32(k) {
		goto Q
	}
	if k != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[15]))
	if b2 != 0 {
		goto f
	}
R:
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(R+(b3|aO)<<2)))
	if aP == -1 {
		goto n
	}
	S = R + aP
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aQ == o {
		U = S
		goto o
	}
	z = S
	A = aQ
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if b4 != aO {
		goto g
	}
	if A == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aR != b5 {
		goto g
	}
	m.StepsLeft = b - 1
	b6 = Fn7207(m, A+16, o+16, aR)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		U = z
		goto o
	}
g:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aS == -1 {
		goto n
	}
	T = R + aS
	aT = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aT != o {
		z = T
		A = aT
		goto S
	}
	U = T
o:
	B = U
T:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 18 {
		goto U
	}
	if aU == 34 {
		goto V
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B != 0 {
		goto W
	}
	aV = 2
X:
	*(*int32)(unsafe.Add(a, uint32(l0+b7)+8)) = aV
	c = l1 + 28
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if av == 10 {
		goto Y
	}
	if av != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	goto d
H:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = ao + (bA|s)<<2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto l
	}
	t = ao + aq
	bB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bB != s {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bC == 0 {
		l = t
		goto m
	}
aa:
	ap = t + 12
	goto Z
J:
	if l != 0 {
		goto ab
	}
	c = l1 + 56
	goto a
I:
	if l == 0 {
		goto ac
	}
	c = l1 + 56
	goto a
K:
	as = 3
	goto L
ac:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if bE == 1 {
		e = at
		goto b
	}
	c = at
	goto a
ab:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if bF == 1 {
		e = au
		goto b
	}
	c = au
	goto a
Y:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	switch bH + -4 {
	case 0:
		goto ad
	default:
		goto d
	case 2:
		goto ae
	}
c:
	m.StepsLeft = b
	return 0
ad:
	x = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bR&4 == 0 {
		goto af
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bS) <= uint32(x) {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = bT + x<<4
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if bU != 0 {
		n = aG
		goto q
	}
p:
	n = 0
q:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 18 {
		goto ag
	}
	if aK == 34 {
		goto ah
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto ai
	}
	aL = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+bY)+8)) = aL
	c = l1 + 28
	goto a
ae:
	h = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aw != 0 {
		L = aw
		goto ak
	}
	m.StepsLeft = b - 1
	bI = Fn5285(m, h)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = bJ
ak:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(N+(bK|L)<<2)))
	if ax == -1 {
		goto r
	}
	O = N + ax
	ay = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ay == h {
		Q = O
		goto s
	}
	u = O
	v = ay
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bL != L {
		goto h
	}
	if v == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if az != bM {
		goto h
	}
	m.StepsLeft = b - 1
	bN = Fn7207(m, v+16, h+16, az)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		Q = u
		goto s
	}
h:
	aA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aA == -1 {
		goto r
	}
	P = N + aA
	aB = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aB != h {
		u = P
		v = aB
		goto al
	}
	Q = P
s:
	w = Q
am:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 18 {
		goto an
	}
	if aC == 34 {
		goto ao
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != 0 {
		goto ap
	}
	aD = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+bO)+8)) = aD
	c = l1 + 28
	goto a
r:
	w = 0
	goto am
ao:
	if w != 0 {
		goto ar
	}
	c = l1 + 56
	goto a
an:
	if w == 0 {
		goto as
	}
	c = l1 + 56
	goto a
ap:
	aD = 3
	goto aq
as:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if bP == 1 {
		e = aE
		goto b
	}
	c = aE
	goto a
ar:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if bQ == 1 {
		e = aF
		goto b
	}
	c = aF
	goto a
af:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = aH + (bV|x)<<2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == -1 {
		goto p
	}
	y = aH + aJ
	bW = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bW != x {
		goto au
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bX == 0 {
		n = y
		goto q
	}
au:
	aI = y + 12
	goto at
ah:
	if n != 0 {
		goto av
	}
	c = l1 + 56
	goto a
ag:
	if n == 0 {
		goto aw
	}
	c = l1 + 56
	goto a
ai:
	aL = 3
	goto aj
aw:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if bZ == 1 {
		e = aM
		goto b
	}
	c = aM
	goto a
av:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if b0 == 1 {
		e = aN
		goto b
	}
	c = aN
	goto a
Q:
	if k != 10 {
		ba = f
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = aY + 8
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	if ca != 6 {
		ba = aZ
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a0 != 0 {
		V = a0
		goto ax
	}
	m.StepsLeft = b - 1
	cb = Fn5285(m, i)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = cc
ax:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(W+(cd|V)<<2)))
	if a1 == -1 {
		goto u
	}
	X = W + a1
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a2 == i {
		Z = X
		goto v
	}
	C = X
	D = a2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if ce != V {
		goto i
	}
	if D == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a3 != cf {
		goto i
	}
	m.StepsLeft = b - 1
	cg = Fn7207(m, D+16, i+16, a3)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		Z = C
		goto v
	}
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a4 == -1 {
		goto u
	}
	Y = W + a4
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if a5 != i {
		C = Y
		D = a5
		goto ay
	}
	Z = Y
v:
	E = Z
az:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a6 == 18 {
		goto aA
	}
	if a6 == 34 {
		goto aB
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != 0 {
		goto aC
	}
	a7 = 2
aD:
	*(*int32)(unsafe.Add(a, uint32(l0+ch)+8)) = a7
	c = l1 + 28
	goto a
n:
	B = 0
	goto T
V:
	if B != 0 {
		goto aE
	}
	c = l1 + 56
	goto a
U:
	if B == 0 {
		goto aF
	}
	c = l1 + 56
	goto a
W:
	aV = 3
	goto X
aF:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if b8 == 1 {
		e = aW
		goto b
	}
	c = aW
	goto a
aE:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if b9 == 1 {
		e = aX
		goto b
	}
	c = aX
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ck = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = bb
	ab = ck * 24
	ac = bb + 20
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if cl == 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	cm = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if cm&64 != 0 {
		goto aH
	}
	bd = 262
aI:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bd
	m.StepsLeft = b - 1
	cn = Fn5157(m, ba, j)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto c
	}
	if cn != 0 {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
	if cp != 0 {
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if be == 18 {
		goto aJ
	}
	if be != 34 {
		goto aK
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if cq == 1 {
		e = bf
		goto b
	}
	c = bf
	goto a
u:
	E = 0
	goto az
aB:
	if E != 0 {
		goto aL
	}
	c = l1 + 56
	goto a
aA:
	if E == 0 {
		goto aM
	}
	c = l1 + 56
	goto a
aC:
	a7 = 3
	goto aD
aM:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if ci == 1 {
		e = a8
		goto b
	}
	c = a8
	goto a
aL:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if cj == 1 {
		e = a9
		goto b
	}
	c = a9
	goto a
aJ:
	c = l1 + 56
	goto a
w:
	bg = 24
	aa = aa + bg
	ab = ab + -24
	ac = ac + bg
	goto aG
aH:
	bd = 6
	goto aI
aK:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cr)+8)) = 3
	c = l1 + 28
	goto a
}
func Fn5175(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, e, b, af, s, t, ag, ah, ai, aj, u, ak, v, al, am, w int32
	var an, x, ao, y, ap, aq, d, ar, as, at, au, av, z, aw, A, ax int32
	var ay, az, B, C, g, aA, aB, i, aC, D, E, aD, aE, j, aF, F int32
	var G, aG, aH, aI, aJ, o, l, f, aK, H, I, aL, J, K, L, p int32
	var N, aM, aN, O, h, aO, P, k, q, aP, aQ, Q, aR, aS, r, aT int32
	var aU, aV, aW, aX, R, S, aY, T, aZ, a0, a1, a2, a3, U, a4, V int32
	var W, a5, a6, a7, a8, a9, X, Y, ba, Z, aa, ab, bb, bc, bd, be int32
	var ac, n, bf, ad int32
	var bg, bh float64
	var bi, bj int64
	_ = aL
	ae = m.G0
	e = ae - 32
	m.G0 = e
	b = l0
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch af + -1 {
	default:
	case 1, 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6, 8:
		goto h
	case 7:
		goto s
	case 9:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
c:
	ad = 0
u:
	m.G0 = e + 32
	m.StepsLeft = c
	return ad
d:
	ad = -1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	goto c
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if X != 10 {
		Z = b
		aa = X
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	Z = Y + 8
	aa = ba
w:
	ab = aa & 255
	switch ab {
	case 0:
		ac = 8464064
		goto i
	default:
	case 2:
		goto x
	case 3:
		goto y
	case 8:
		goto z
	}
	m.StepsLeft = c - 1
	be = Fn3416(m, ab)
	a = m.M
	c = m.StepsLeft
	n = be
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	m.StepsLeft = c - 1
	Fn5353(m, 8428943, e)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto d
s:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(S)+92))
	if aY == 0 {
		V = R
		W = S
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	T = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	m.StepsLeft = c - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, b, b, e+8)
	a = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	V = U
	W = a4
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+72))
	m.StepsLeft = c - 1
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, V, e+8, 19)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	bj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	goto g
t:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	b = aX + 8
	goto g
o:
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn5342(m, 2, 8525966, 0)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	aW = *(*int32)(unsafe.Add(a, _consts[15]))
	if aW != 0 {
		goto d
	}
	goto c
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	ah = Fn5176(m, ag, e+28, e+8)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	switch ah + -4 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ar&64 != 0 {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
D:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	Fn5342(m, 8192, 8511029, 0)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	if av == 0 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&64 != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	if z&128 == 0 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn7239(m, d)
	a = m.M
	c = m.StepsLeft
b:
	aS = *(*int32)(unsafe.Add(a, _consts[15]))
	if aS == 0 {
		goto c
	}
	goto d
q:
	bg = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(bg, float64(1))
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = s + 1
	if s <= t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
	r = 4
	goto f
C:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if an == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn5416(m, ap)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
j:
	bh = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(bh, float64(1))
	r = 5
	goto f
B:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aj == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn5416(m, al)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if w != 2147483647 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	r = 5
	goto f
a:
	m.StepsLeft = c
	return 0
E:
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = az & 64
	if B != 0 {
		goto H
	}
	C = 262
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	goto b
F:
	m.StepsLeft = c - 1
	Fn5416(m, d)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
H:
	C = 6
	goto I
J:
	if B == 0 {
		goto K
	}
	m.StepsLeft = c - 1
	i = Fn5415(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	D = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	E = i + 16
	if g == D {
		goto L
	}
	base.MemoryCopy(m, E, d+16, g)
L:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(E+g))) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = i
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	o = at
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = aJ + 15 + o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 25 < uint32((f+-97)&255) {
		goto N
	}
	aK = base.B2i32(f&255 == 122)
	if f&255 == 122 {
		goto O
	}
	H = f + 1
P:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
	if aK == 0 {
		goto b
	}
	p = 0
m:
	N = o + -1
	if N != 0 {
		o = N
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	O = aN + 1
	m.StepsLeft = c - 1
	h = Fn5415(m, O&-8+24)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	P = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if q == P {
		goto Q
	}
	base.MemoryCopy(m, h+17, k+16, q)
Q:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(h+16+q+1))) = uint8(aP)
	aQ = int32(base.Ui32(int32(3228001)) >> (uint(p<<3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aQ)
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Q&64 != 0 {
		goto n
	}
	if Q&128 == 0 {
		goto R
	}
	m.StepsLeft = c - 1
	Fn7239(m, k)
	a = m.M
	c = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	goto b
K:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aE) < 2 {
		goto S
	}
	m.StepsLeft = c - 1
	j = Fn5415(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	F = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	G = j + 16
	if g == F {
		goto T
	}
	base.MemoryCopy(m, G, d+16, g)
T:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(G+g))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + -1
	goto l
S:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aI & -513
	goto l
N:
	if 25 < uint32((f+-65)&255) {
		goto U
	}
	I = 1
	aL = base.B2i32(f&255 == 90)
	if f&255 == 90 {
		goto V
	}
	J = f + I
W:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J)
	if f&255 == 90 {
		p = I
		goto m
	}
	goto b
O:
	H = 97
	goto P
U:
	if 9 < uint32((f+-48)&255) {
		goto b
	}
	K = f & 255
	if K == 57 {
		goto X
	}
	L = f + 1
Y:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(L)
	if K != 57 {
		goto b
	}
	p = 2
	goto m
V:
	J = 65
	goto W
X:
	L = 48
	goto Y
R:
	m.StepsLeft = c - 1
	Fn5416(m, k)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto n
i:
	n = ac
	goto e
y:
	ac = 8477836
	goto i
x:
	n = 8481809
	goto e
z:
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	n = bd + 16
	goto e
}
func Fn5262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, R, n, y, aS, aT, S, aU, aV, aW, aX, o, aY, aZ, h, T int32
	var U, a0, e, V, c, a1, a2, a3, W, a4, z, a5, X, Y, A, Z int32
	var p, q, a6, B, a7, C, D, E, aa, ab, ac, ad, ae, F, af, G int32
	var ag, i, a8, a9, r, ah, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, ai, aj, bl, ak, al, j, am, bm, an, bn, bo, bp, bq, s, ao int32
	var ap, br, bs, bt, aq, bu, t, H, bv, bw, ar, bx, as, by, bz, u int32
	var bA, bB, k, at, au, bC, av, f, d, bD, bE, bF, aw, bG, I, bH int32
	var ax, ay, J, az, v, w, bI, K, bJ, L, N, O, aA, aB, aC, aD int32
	var aE, P, aF, Q, aG, x, bK, l, bL, aH, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, aI, aJ, bV, aK, aL, g, aM, bW, aN, bX, bY, aO, bZ int32
	var aP, b0, aQ, b1 int32
	var b2, b3 int64
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = aR & 4
	if l3 == 0 {
		goto s
	}
	if R == 0 {
		goto t
	}
	n = 0
	y = 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aS) <= uint32(n) {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = aT + y
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aU == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aV = Fn5242(m, l0, n, S+-8)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if l2 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	m.T0[l2].(func(*base.Module, int32))(m, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
j:
	n = n + 1
	y = y + 16
	goto u
c:
	m.StepsLeft = b
	return
s:
	if R == 0 {
		goto v
	}
	t = 0
	H = 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bv) <= uint32(t) {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = bw + H
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bx == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	as = Fn5236(m, l0, t, ar+-8)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	if as == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[l2].(func(*base.Module, int32))(m, as)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
d:
	t = t + 1
	H = H + 16
	goto w
t:
	o = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aY) <= uint32(o) {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = aZ + o*24
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T != 12 {
		e = h
		V = T
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	e = U
	V = a0
y:
	if V&255 == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if c == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 == 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.StepsLeft = b - 1
		a3 = Fn5286(m, c+16, a2)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if W&12 == 0 {
		goto A
	}
	if W&8 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
k:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bi&64 != 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bk & -17
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai + aj
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bl + aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = ai * 24
	j = ak + al
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = am
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = ak + (am|bm)<<2
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(an))) = al
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	s = j
	ao = bo
	ap = bp
D:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ao
	if l2 != 0 {
		aq = s
		goto l
	}
e:
	o = o + 1
	goto x
a:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	m.T0[l2].(func(*base.Module, int32))(m, aq)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
z:
	br = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	bs = Fn5242(m, l0, br, e)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	aq = bs
	goto l
f:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bf) < uint32(bg) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto k
B:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto f
A:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(z+(a5|X)<<2)))
	if Y == -1 {
		goto f
	}
	A = z + Y
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == c {
		i = A
		goto m
	}
	p = A
	q = Z
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a6 != X {
		goto g
	}
	if q == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != a7 {
		goto g
	}
	C = 0
	if B == C {
		F = C
		goto n
	}
	D = q + 16
	E = c + 16
	aa = B
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ab != ac {
		goto G
	}
	ad = 1
	ae = aa + -1
	if ae != 0 {
		D = D + ad
		E = E + ad
		aa = ae
		goto F
	}
	F = C
n:
	if F == 0 {
		i = p
		goto m
	}
g:
	af = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if af == -1 {
		goto f
	}
	G = z + af
	ag = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ag != c {
		p = G
		q = ag
		goto E
	}
	i = G
m:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a8 != 12 {
		r = i
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	r = a9
H:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ah == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
I:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	s = r
	ao = bb
	ap = bc
	goto D
G:
	F = ab - ac
	goto n
v:
	u = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bA) <= uint32(u) {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = bB + u*24
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if at != 12 {
		av = at
		f = k
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	av = bC
	f = au
K:
	if av&255 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if d == 0 {
		goto L
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD == 0 {
		bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
		m.StepsLeft = b - 1
		bF = Fn5286(m, d+16, bE)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bF
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw&12 == 0 {
		goto M
	}
	if aw&8 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
o:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bS&64 != 0 {
		goto O
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + 1
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bU & -17
O:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aI + aJ
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bV + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = aI * 24
	g = aK + aL
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aM
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = aK + (aM|bW)<<2
	bX = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(aN))) = aL
	b3 = *(*int64)(unsafe.Add(a, uint32(f)))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(g))) = b3
	aO = g
P:
	if l2 != 0 {
		aQ = aO
		goto p
	}
b:
	u = u + 1
	goto J
p:
	m.StepsLeft = b - 1
	m.T0[l2].(func(*base.Module, int32))(m, aQ)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	aP = Fn5236(m, l0, bZ, f)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if aP == 0 {
		goto b
	}
	aQ = aP
	goto p
h:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bP) < uint32(bQ) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto o
N:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto h
M:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(I+(bH|ax)<<2)))
	if ay == -1 {
		goto h
	}
	J = I + ay
	az = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if az == d {
		x = J
		goto q
	}
	v = J
	w = az
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bI != ax {
		goto i
	}
	if w == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K != bJ {
		goto i
	}
	L = 0
	if K == L {
		P = L
		goto r
	}
	N = w + 16
	O = d + 16
	aA = K
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aB != aC {
		goto S
	}
	aD = 1
	aE = aA + -1
	if aE != 0 {
		N = N + aD
		O = O + aD
		aA = aE
		goto R
	}
	P = L
r:
	if P == 0 {
		x = v
		goto q
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aF == -1 {
		goto h
	}
	Q = I + aF
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aG != d {
		v = Q
		w = aG
		goto Q
	}
	x = Q
q:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if bK != 12 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(x)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bL != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aH == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
T:
	b2 = *(*int64)(unsafe.Add(a, uint32(f)))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l))) = b2
	aO = l
	goto P
S:
	P = aB - aC
	goto r
}
func Fn5486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var g, w, A, B, C, j, D, E, k, F, G, H, I, J, K, q int32
	var b, t, c, L, h, ah, ai, u, aj, ak, N, al, am, x, O, an int32
	var P, ao, Q, R, ap, S, aq, T, U, ar, r, as, at, V, W, au int32
	var av, l, aw, X, Y, ax, ay, Z, aa, s, e, n, az, aA, aB, aC int32
	var y, d, ab, i, aD, aE, v, aF, aG, ac, aH, aI, z, ad, aJ, ae int32
	var aK, af, ag, aL, o, p int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	w = l0 + 1
	if 64 < uint32((g+-33)&255) {
		q = g
		b = w
		goto e
	}
	if 97 < uint32(g) {
		C = g
		goto g
	}
	if uint32(g) <= 84 {
		goto o
	}
	j = 85
f:
	D = g - j + 33
	E = D&255 + -39
	if 6 < uint32(E) {
		k = w
		goto h
	}
	if int32(1)<<(uint(E)%32)&71 == 0 {
		k = w
		goto h
	}
	k = l0 + 3
h:
	F = D & 255
	G = F + -35
	if 6 < uint32(G) {
		goto p
	}
	if int32(1)<<(uint(G)%32)&67 != 0 {
		H = 0
		goto q
	}
p:
	H = base.B2i32(F != 43)
q:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = H
	I = 29
	if j == 33 {
		J = I
		goto r
	}
	if j == 46 {
		t = I
		c = k
		goto c
	}
	if j == 85 {
		goto s
	}
	if j == 72 {
		goto t
	}
	if j != 59 {
		q = g
		b = k
		goto e
	}
	J = 31
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	d = k
u:
	ab = d + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l1 == 0 {
		goto i
	}
	if uint32(i) < 192 {
		goto i
	}
	if i&32 != 0 {
		goto v
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	o = i<<6&1984 | aD&63
	p = d + 2
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = o
	m.StepsLeft = f
	return p
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = e
	if uint32(e) < 128 {
		goto w
	}
	if l2|l1 != 0 {
		goto j
	}
	if 255 < uint32(e) {
		goto j
	}
w:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	y = az
x:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = y
	if e != y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	m.StepsLeft = f
	return n
k:
	e = h
	n = L
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = s - b
	m.StepsLeft = f
	return s
z:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aa
	s = l + aa
	goto d
l:
	m.StepsLeft = f
	return Z
m:
	Z = 0
	goto l
n:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	X = aw + -98
	if 11 < uint32(X) {
		s = l
		goto d
	}
	Y = int32(1) << (uint(X) % 32)
	if Y&1331 != 0 {
		goto z
	}
	if Y&524 == 0 {
		goto A
	}
	s = l + 1
	goto d
B:
	l = b + 32
	goto n
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	l = b + au<<8 + av + -1
	goto n
D:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if S == 10 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = S
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aq
	m.StepsLeft = f
	return b + 2
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	L = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l1 == 0 {
		goto k
	}
	if uint32(h) < 192 {
		goto k
	}
	if h&32 != 0 {
		goto F
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	e = h<<6&1984 | ah&63
	n = c + 2
	goto a
e:
	switch q + -6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		Z = b
		goto l
	case 8, 21, 22:
		goto m
	case 9, 10:
		goto D
	case 23, 25:
		d = b
		goto u
	case 24:
		goto G
	case 26:
		t = 31
		c = b
		goto c
	default:
	}
	switch q + -110 {
	case 0, 1:
		goto B
	case 2:
		goto C
	default:
		goto m
	}
g:
	j = C
	goto f
o:
	if !(uint32(g) <= 71) {
		j = 72
		goto f
	}
	if !(uint32(g) <= 58) {
		j = 59
		goto f
	}
	A = 46
	if uint32(g) < uint32(A) {
		goto H
	}
	B = A
I:
	C = B
	goto g
H:
	B = 33
	goto I
s:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = K
	q = K
	b = k + 1
	goto e
t:
	t = 31
	c = k
	goto c
G:
	t = 29
	c = b
	goto c
F:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	u = ai & 63
	if h&16 == 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		e = u<<6 | h<<12&61440 | aj&63
		n = c + 3
		goto a
	}
	if h&8 == 0 {
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		N = 63
		al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		e = u<<12 | h<<18&1835008 | ak&N<<6 | al&N
		n = c + 4
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = 63
	O = am & x
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	P = an & x
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Q = ao & x
	if h&4 == 0 {
		e = u<<18 | h<<24&50331648 | Q<<12 | P<<6 | O
		n = c + 5
		goto a
	}
	R = 6
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	e = u<<24 | h<<30&1073741824 | Q<<18 | P<<12 | O<<(uint(R)%32) | ap&63
	n = c + R
	goto a
E:
	T = 2
	U = b + T
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	r = 8
J:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint32(r) < 32 {
		goto K
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = at
	m.StepsLeft = f
	return U
L:
	if q == 16 {
		goto M
	}
	W = 31
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = W
	m.StepsLeft = f
	return U
K:
	V = *(*int32)(unsafe.Add(a, uint32(10188704+ar<<(uint(T)%32)+r+-8)))
	*(*int32)(unsafe.Add(a, uint32(l4+r))) = V
	if V != -1 {
		r = r + 4
		goto J
	}
	goto L
M:
	W = 29
	goto N
A:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = base.B2i32(ax|ay == 0)
	s = l + 5
	goto d
j:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&33554430)+uint32(_consts[117]))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aA<<8+e&127<<1))))
	aC = *(*int32)(unsafe.Add(a, uint32(aB*12)+uint32(_consts[118])))
	y = aC + e
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = -1
	m.StepsLeft = f
	return n
i:
	o = i
	p = ab
	goto b
v:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	v = aE & 63
	if i&16 == 0 {
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		o = v<<6 | i<<12&61440 | aF&63
		p = d + 3
		goto b
	}
	if i&8 == 0 {
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		ac = 63
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
		o = v<<12 | i<<18&1835008 | aG&ac<<6 | aH&ac
		p = d + 4
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = 63
	ad = aI & z
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ae = aJ & z
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	af = aK & z
	if i&4 == 0 {
		o = v<<18 | i<<24&50331648 | af<<12 | ae<<6 | ad
		p = d + 5
		goto b
	}
	ag = 6
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	o = v<<24 | i<<30&1073741824 | af<<18 | ae<<12 | ad<<(uint(ag)%32) | aL&63
	p = d + ag
	goto b
}
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var ag, d, J, x, g, ah, ai, r, aj, ak, K, al, am, y, L, an int32
	var N, ao, O, P, ap, n, o, s, Q, R, b, f, h, j, aq, ar int32
	var z, k, as, S, T, at, U, au, A, B, V, av, aw, ax, W, t int32
	var X, ay, az, C, p, Y, aA, aB, aC, aD, e, aE, aF, aG, q, u int32
	var D, E, aH, Z, aa, F, G, l, H, i, aI, aJ, v, aK, aL, ab int32
	var aM, aN, I, ac, aO, ad, aP, ae, af, aQ, w int32
	var aR, aS, aT, aU int64
	_ = aH
	ag = m.G0
	d = ag - 64
	if uint32(l1) <= uint32(l0) {
		goto f
	}
	J = 1
	x = l0 + J
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l2 == 0 {
		n = x
		o = g
		goto c
	}
	if uint32(g) < 192 {
		n = x
		o = g
		goto c
	}
	if g&32 != 0 {
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	n = l0 + 2
	o = g<<6&1984 | ah&63
c:
	if uint32(l1) <= uint32(n) {
		w = J
		goto e
	}
	s = 0
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s != 24 {
		goto m
	}
	Q = d | 12
	R = 0
	b = n
	f = o
	h = R
	j = R
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>6)&67108862)+uint32(_consts[117]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aq<<8+f&127<<1))))
	z = ar * 12
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[119]))))
	if k == 68 {
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[120]))))
	S = as & 1023
	if S != 0 {
		goto n
	}
	if k == 69 {
		e = j
		goto a
	}
	if k == 84 {
		e = j
		goto a
	}
n:
	*(*int64)(unsafe.Add(a, uint32(Q))) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 0
	T = S << 2
	aR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(d))) = aR
	at = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	if k == 69 {
		goto g
	}
	if k == 84 {
		goto g
	}
	U = d + int32(uint32(k)>>3)&28
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = int32(int64(au) | int64(int32(1)<<(uint(k)%32)))
g:
	switch j {
	default:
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
	}
	A = (k + -18) & 255
	if 5 < uint32(A) {
		goto t
	}
	if int32(base.Ui32(int32(61))>>(uint(A)%32))&1 != 0 {
		goto u
	}
t:
	aS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aU
v:
	e = 1
a:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[123]))))
	if aE == 13 {
		goto w
	}
	l = h
h:
	if uint32(l1) <= uint32(b) {
		goto f
	}
	H = b + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l2 == 0 {
		b = H
		f = i
		h = l
		j = e
		goto b
	}
	if uint32(i) < 192 {
		b = H
		f = i
		h = l
		j = e
		goto b
	}
	if i&32 != 0 {
		goto x
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b = b + 2
	f = i<<6&1984 | aI&63
	h = l
	j = e
	goto b
e:
	m.StepsLeft = c
	return w
f:
	w = 1
	goto e
k:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	r = ai & 63
	if g&16 == 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		n = l0 + 3
		o = r<<6 | g<<12&61440 | aj&63
		goto c
	}
	if g&8 == 0 {
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		K = 63
		al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		n = l0 + 4
		o = r<<12 | g<<18&1835008 | ak&K<<6 | al&K
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	y = 63
	L = am & y
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	N = an & y
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	O = ao & y
	if g&4 == 0 {
		n = l0 + 5
		o = r<<18 | g<<24&50331648 | O<<12 | N<<6 | L
		goto c
	}
	P = 6
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	n = l0 + P
	o = r<<24 | g<<30&1073741824 | O<<18 | N<<12 | L<<(uint(P)%32) | ap&63
	goto c
d:
	m.StepsLeft = c
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(d+32+s))) = 0
	s = s + 4
	goto l
y:
	aD = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[124])))
	e = aD
	goto a
u:
	aC = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[124])))
	e = aC
	goto a
o:
	W = 0
	t = W
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = t + 4
	if X == 28 {
		w = W
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+t)))
	az = *(*int32)(unsafe.Add(a, uint32(d+32+t)))
	if ay&az == 0 {
		t = X
		goto z
	}
	C = (k + -18) & 255
	if 5 < uint32(C) {
		goto A
	}
	if int32(base.Ui32(int32(61))>>(uint(C)%32))&1 != 0 {
		goto y
	}
A:
	p = 0
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == 24 {
		goto v
	}
	Y = d + 32 + p
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+p)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA & aB
	p = p + 4
	goto B
s:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ax&132 == 0 {
		goto d
	}
	e = 5
	goto a
r:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aw&192 == 0 {
		goto d
	}
	e = 4
	goto a
i:
	e = 3
	goto a
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if av&176 == 0 {
		goto d
	}
	goto i
p:
	if k == 23 {
		e = 2
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	V = int32(uint32(B)>>22)&1 | int32(uint32(B)>>19)&6 | int32(uint32(B)>>15)&8
	switch V {
	case 0:
		w = V
		goto e
	case 1:
		e = 4
		goto a
	default:
	case 6:
		goto i
	}
	e = 2
	goto a
w:
	aF = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(f) <= uint32(aF) {
		F = 1
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, _consts[126]))
	q = aG
	u = 1
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if q <= u+1 {
		F = q
		goto j
	}
	D = int32(uint32(q+u) >> 1)
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[126])))
	aH = base.B2i32(uint32(E) < uint32(f))
	if uint32(E) < uint32(f) {
		goto D
	}
	Z = D
E:
	if uint32(E) < uint32(f) {
		goto F
	}
	aa = u
G:
	q = Z
	u = aa
	goto C
j:
	if h != 0 {
		goto H
	}
	G = F
I:
	if h == 0 {
		l = G
		goto h
	}
	if F != h {
		goto d
	}
	l = G
	goto h
D:
	Z = q
	goto E
F:
	aa = D
	goto G
H:
	G = h
	goto I
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	v = aJ & 63
	if i&16 == 0 {
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		b = b + 3
		f = v<<6 | i<<12&61440 | aK&63
		h = l
		j = e
		goto b
	}
	if i&8 == 0 {
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		ab = 63
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
		b = b + 4
		f = v<<12 | i<<18&1835008 | aL&ab<<6 | aM&ab
		h = l
		j = e
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	I = 63
	ac = aN & I
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ad = aO & I
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ae = aP & I
	if i&4 == 0 {
		b = b + 5
		f = v<<18 | i<<24&50331648 | ae<<12 | ad<<6 | ac
		h = l
		j = e
		goto b
	}
	af = 6
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b = b + af
	f = v<<24 | i<<30&1073741824 | ae<<18 | ad<<12 | ac<<(uint(af)%32) | aQ&63
	h = l
	j = e
	goto b
}
func Fn5567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, c, g, av, aw, O, F, G, e, P, Q, R, ax, ay, az, aA int32
	var S, aB, aC, f, aD, w, aE, aF, aG, aH, aI, aJ, k, x, T, U int32
	var aK, V, H, h, y, aL, r, W, aM, X, l, s, aN, Y, Z, aO int32
	var aP, aQ, aR, z, aS, aa, aT, aU, I, ab, i, ac, ad, J, n, aV int32
	var aW, K, A, ae, aX, af, o, t, aY, ag, ah, aZ, a0, a1, a2, B int32
	var a3, ai, a4, a5, d, a6, a7, a8, a9, C, ba, bb, bc, L, aj, bd int32
	var ak, al, be, bf, bg, bh, bi, u, am, an, D, p, bj, bk, bl, bm int32
	var j, bn, bo, ao, bp, bq, br, ap, aq, q, v, bs, ar, as, bt, bu int32
	var bv, bw, E, bx, at, N, by, bz int32
	_, _, _ = aT, a4, by
	au = m.G0
	c = au - 16
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = O
	F = l4 & 4
	G = l4 & 1
	e = l1 + 16
	P = -1
	if 4294967293 < uint32(l3+P) {
		Q = P
		goto o
	}
	if l3 < 2 {
		j = O
		goto e
	}
	Q = l3
o:
	R = aw + 1
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if ax != 0 {
		goto f
	}
	if 32 < uint32(R) {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[129]))
	f = ay
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = f + 56
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	aI = Fn5531(m, aE, e, aF, aG, (aD^-1)<<11&1073741824, f, aH)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	k = aI
	x = 0
	T = Q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k < 0 {
		goto r
	}
	if k != 0 {
		V = k
		goto s
	}
	U = 0
	m.StepsLeft = b - 1
	Fn6840(m, U, 8, 8421172, U)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = R
s:
	H = V
	h = x
	y = T
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	r = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(r) <= uint32(aL) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = 1
	p = h
b:
	bj = *(*int32)(unsafe.Add(a, _consts[129]))
	if f == bj {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5526(m, f)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
v:
	bl = *(*int32)(unsafe.Add(a, _consts[127]))
	if bl == 0 {
		j = p
		goto e
	}
	m.StepsLeft = b - 1
	Fn5095(m, l2)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	if G == 0 {
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(bn) <= uint32(j) {
		goto c
	}
w:
	if F == 0 {
		goto x
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = 0
	m.StepsLeft = b - 1
	Fn5544(m, g, e, j, bo, ao, ao)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
f:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	S = Fn5525(m, az, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if S != 0 {
		f = S
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = 1
	m.StepsLeft = b - 1
	Fn5095(m, l2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto c
g:
	if u == -36 {
		goto y
	}
	if u != -47 {
		goto z
	}
	D = 2
d:
	*(*int32)(unsafe.Add(a, _consts[127])) = D
	p = am
	goto b
r:
	if k == -1 {
		p = x
		goto b
	}
	u = k
	am = x
	goto g
h:
	if i == -1 {
		goto A
	}
	if i < 2 {
		p = d
		goto b
	}
A:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	bh = Fn5531(m, be, e, bf, al, 1073741824, f, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	k = bh
	x = d
	T = i
	goto q
B:
	if C != -1 {
		u = C
		am = d
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(bb) <= uint32(d) {
		p = d
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if bc&8 == 0 {
		ak = 1
		goto C
	}
	L = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = L + 1
	bd = int32(*(*int8)(unsafe.Add(a, uint32(l1+17+d+L))))
	if bd < -64 {
		L = aj
		goto D
	}
	ak = aj
C:
	al = ak + d
	goto h
u:
	if G == 0 {
		goto E
	}
	if r == h {
		i = y
		goto F
	}
E:
	if F == 0 {
		goto G
	}
	W = 0
	m.StepsLeft = b - 1
	Fn5544(m, g, e, h, r, W, W)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
H:
	I = -1
	if y == I {
		goto I
	}
	ab = y + I
J:
	i = ab
F:
	if l4&2 == 0 {
		goto i
	}
	ac = 1
	if uint32(ac) < uint32(H) {
		goto K
	}
	ad = ac
L:
	J = ad + -1
	n = f + 64
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto i
	}
	if G == 0 {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aV == aW {
		goto j
	}
N:
	K = *(*int32)(unsafe.Add(a, uint32(n+4)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if F == 0 {
		goto O
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn5544(m, g, e, A, K, ae, ae)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
j:
	J = J + -1
	n = n + 8
	goto M
G:
	X = e + h
	l = r - h
	if uint32(l) < 2 {
		goto P
	}
	m.StepsLeft = b - 1
	s = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	Z = s + 16
	if l == Y {
		goto Q
	}
	base.MemoryCopy(m, Z, X, l)
Q:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+l))) = uint8(aO)
	z = s
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	aS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aS&64 != 0 {
		goto R
	}
	aa = 262
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	m.StepsLeft = b - 1
	aT = Fn5241(m, g, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto H
P:
	if r == h {
		aP = *(*int32)(unsafe.Add(a, _consts[18]))
		z = aP
		goto k
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[111])))
	z = aR
	goto k
R:
	aa = 6
	goto S
I:
	ab = I
	goto J
i:
	d = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if d == a6 {
		goto T
	}
	al = d
	goto h
K:
	ad = H
	goto L
O:
	af = e + A
	o = K - A
	if uint32(o) < 2 {
		goto U
	}
	m.StepsLeft = b - 1
	t = Fn5415(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	ah = t + 16
	if o == ag {
		goto V
	}
	base.MemoryCopy(m, ah, af, o)
V:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+o))) = uint8(aZ)
	B = t
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if a3&64 != 0 {
		goto W
	}
	ai = 262
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = b - 1
	a4 = Fn5241(m, g, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
U:
	if K == A {
		a0 = *(*int32)(unsafe.Add(a, _consts[18]))
		B = a0
		goto l
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1<<2)+uint32(_consts[111])))
	B = a2
	goto l
W:
	ai = 6
	goto X
T:
	if i == -1 {
		goto Y
	}
	if i < 2 {
		p = d
		goto b
	}
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a9 = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	C = Fn5531(m, a7, e, a8, d, -1073741816, f, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if -1 < C {
		H = C
		h = d
		y = i
		goto t
	}
	goto B
Z:
	if uint32(u+23) < 21 {
		goto aa
	}
	an = 1
ab:
	D = an
	goto d
y:
	D = 5
	goto d
z:
	if u != -53 {
		goto Z
	}
	D = 3
	goto d
aa:
	an = 4
	goto ab
x:
	if j != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bq&64 != 0 {
		N = 6
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = br + 1
	N = 262
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	m.StepsLeft = b - 1
	by = Fn5241(m, g, c)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto c
ac:
	ap = e + j
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = aq - j
	if uint32(q) < 2 {
		goto ad
	}
	m.StepsLeft = b - 1
	v = Fn5415(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	as = v + 16
	if q == ar {
		goto ae
	}
	base.MemoryCopy(m, as, ap, q)
ae:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(as+q))) = uint8(bt)
	E = v
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if bx&64 != 0 {
		goto af
	}
	at = 262
ag:
	N = at
	goto m
ad:
	if aq == j {
		bu = *(*int32)(unsafe.Add(a, _consts[18]))
		E = bu
		goto n
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bw = *(*int32)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[111])))
	E = bw
	goto n
af:
	at = 6
	goto ag
}
func Fn5684(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var b0, c, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, i, b1, o, Z int32
	var h, aa, ab, ac, p, ad, q, ae, r, af, ag, ah, s, ai, t, aj int32
	var u, ak, v, al, w, am, d, an, ao, ap, x, aq, ar, as, j, at int32
	var y, au, z, av, A, aw, k, ax, B, ay, C, az, e, aA, aB, aC int32
	var D, aD, E, aE, F, aF, aG, aH, G, aI, H, aJ, I, aK, J, aL int32
	var l, aM, f, aN, aO, aP, K, aQ, aR, aS, L, aT, N, aU, n, aV int32
	var O, aW, P, aX, Q, aY, R, aZ, g, a0, a1, a2, S, a3, T, a4 int32
	var U, a5, a6, a7, V, a8, W, a9, X, ba, Y, bb, b2, bc, b3, bq int32
	var b4, br, bs, bt, b5, b6, b7, bu, bv, bw, b8, bd, b9, bx, ca, by int32
	var bz, bA, cb, cc, cd, bB, bC, bD, bE, ce, be, cf, bF, cg, bG, bH int32
	var bI, ch, ci, cj, bJ, bK, bL, ck, bf, cl, bM, cm, bN, bO, bP, cn int32
	var co, cp, bQ, bR, bS, cq, bT, cr, bU, bV, bW, cs, ct, bX, bY, bZ int32
	b0 = m.G0
	c = b0 - 64
	m.G0 = c
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i == 64 {
			break
		}
		b1 = *(*int32)(unsafe.Add(a, uint32(l1+i)))
		*(*int32)(unsafe.Add(a, uint32(c+i))) = b1
		i = i + 4
		continue
		break
	}
	Z = bn
	aa = -16
	ac = bp
	ad = bo
	ae = bm
	af = bl
	ah = bk
	ai = bj
	aj = bi
	ak = bh
	al = bg
	o = Z
	h = aa
	ab = ac
	p = ad
	q = ae
	r = af
	ag = ah
	s = ai
	t = aj
	u = ak
	v = al
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			cq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[132]))))
			bT = 2
			cr = *(*int32)(unsafe.Add(a, uint32(c+cq<<(uint(bT)%32))))
			bU = o ^ p ^ q + ab + cr
			bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[133]))))
			bW = 32
			cs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[134]))))
			ct = *(*int32)(unsafe.Add(a, uint32(c+cs<<(uint(bT)%32))))
			bX = ag + (t | (u ^ -1) ^ s) + ct + 1352829926
			bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[135]))))
			bZ = 10
			Z = p
			aa = h + 1
			ac = r
			ad = int32(int64(bU<<(uint(bV)%32))+int64(r)) + int32(uint32(bU)>>(uint(bW-bV)%32))
			ae = base.I32_rotl(o, bZ)
			af = q
			ah = v
			ai = int32(int64(bX<<(uint(bY)%32))+int64(v)) + int32(uint32(bX)>>(uint(bW-bY)%32))
			aj = s
			ak = base.I32_rotl(t, bZ)
			al = u
			o = Z
			h = aa
			ab = ac
			p = ad
			q = ae
			r = af
			ag = ah
			s = ai
			t = aj
			u = ak
			v = al
			continue
		}
		break
		break
	}
	am = o
	an = 16
	ap = ab
	aq = r
	as = ag
	at = t
	au = v
	av = u
	aw = s
	ax = q
	ay = p
	w = am
	d = an
	ao = ap
	x = aq
	ar = as
	j = at
	y = au
	z = av
	A = aw
	k = ax
	B = ay
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 32 {
			ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[136]))))
			bf = 2
			cl = *(*int32)(unsafe.Add(a, uint32(c+ck<<(uint(bf)%32))))
			bM = int32(uint32(d)>>(uint(bf)%32)) & 1073741820
			cm = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[137])))
			bN = (B^j)&z ^ j + ar + cl + cm
			bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))))
			bP = 32
			cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[139]))))
			co = *(*int32)(unsafe.Add(a, uint32(c+cn<<(uint(bf)%32))))
			cp = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[140])))
			bQ = (w^k)&A ^ k + ao + co + cp
			bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))))
			bS = 10
			am = A
			an = d + 1
			ap = x
			aq = k
			as = y
			at = B
			au = z
			av = base.I32_rotl(j, bS)
			aw = int32(int64(bQ<<(uint(bR)%32))+int64(x)) + int32(uint32(bQ)>>(uint(bP-bR)%32))
			ax = base.I32_rotl(w, bS)
			ay = int32(int64(bN<<(uint(bO)%32))+int64(y)) + int32(uint32(bN)>>(uint(bP-bO)%32))
			w = am
			d = an
			ao = ap
			x = aq
			ar = as
			j = at
			y = au
			z = av
			A = aw
			k = ax
			B = ay
			continue
		}
		break
		break
	}
	az = w
	aA = 32
	aC = ao
	aD = k
	aE = z
	aF = x
	aH = ar
	aI = B
	aJ = j
	aK = A
	aL = y
	C = az
	e = aA
	aB = aC
	D = aD
	E = aE
	F = aF
	aG = aH
	G = aI
	H = aJ
	I = aK
	J = aL
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 48 {
			bE = -1
			ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))))
			be = 2
			cf = *(*int32)(unsafe.Add(a, uint32(c+ce<<(uint(be)%32))))
			bF = int32(uint32(e)>>(uint(be)%32)) & 1073741820
			cg = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[137])))
			bG = G | (H ^ bE) ^ D + aG + cf + cg
			bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))))
			bI = 32
			ch = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))))
			ci = *(*int32)(unsafe.Add(a, uint32(c+ch<<(uint(be)%32))))
			cj = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[140])))
			bJ = I | (C ^ bE) ^ E + aB + ci + cj
			bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[141]))))
			bL = 10
			az = I
			aA = e + 1
			aC = F
			aD = base.I32_rotl(H, bL)
			aE = base.I32_rotl(C, bL)
			aF = E
			aH = J
			aI = int32(int64(bG<<(uint(bH)%32))+int64(J)) + int32(uint32(bG)>>(uint(bI-bH)%32))
			aJ = G
			aK = int32(int64(bJ<<(uint(bK)%32))+int64(F)) + int32(uint32(bJ)>>(uint(bI-bK)%32))
			aL = D
			C = az
			e = aA
			aB = aC
			D = aD
			E = aE
			F = aF
			aG = aH
			G = aI
			H = aJ
			I = aK
			J = aL
			continue
		}
		break
		break
	}
	aM = C
	aN = 48
	aP = aB
	aQ = F
	aS = aG
	aT = H
	aU = J
	aV = D
	aW = G
	aX = E
	aY = I
	l = aM
	f = aN
	aO = aP
	K = aQ
	aR = aS
	L = aT
	N = aU
	n = aV
	O = aW
	P = aX
	Q = aY
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 64 {
			b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[136]))))
			bd = 2
			b9 = *(*int32)(unsafe.Add(a, uint32(c+b8<<(uint(bd)%32))))
			bx = int32(uint32(f)>>(uint(bd)%32)) & 1073741820
			ca = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[137])))
			by = (L^n)&O ^ n + aO + b9 + ca
			bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[138]))))
			bA = 32
			cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))))
			cc = *(*int32)(unsafe.Add(a, uint32(c+cb<<(uint(bd)%32))))
			cd = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[140])))
			bB = (Q^l)&P ^ l + aR + cc + cd
			bC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))))
			bD = 10
			aM = Q
			aN = f + 1
			aP = N
			aQ = P
			aS = K
			aT = O
			aU = n
			aV = base.I32_rotl(L, bD)
			aW = int32(int64(by<<(uint(bz)%32))+int64(N)) + int32(uint32(by)>>(uint(bA-bz)%32))
			aX = base.I32_rotl(l, bD)
			aY = int32(int64(bB<<(uint(bC)%32))+int64(K)) + int32(uint32(bB)>>(uint(bA-bC)%32))
			l = aM
			f = aN
			aO = aP
			K = aQ
			aR = aS
			L = aT
			N = aU
			n = aV
			O = aW
			P = aX
			Q = aY
			continue
		}
		break
		break
	}
	aZ = l
	a0 = 64
	a2 = aO
	a3 = n
	a4 = O
	a5 = K
	a7 = aR
	a8 = P
	a9 = L
	ba = Q
	bb = N
	R = aZ
	g = a0
	a1 = a2
	S = a3
	T = a4
	U = a5
	a6 = a7
	V = a8
	W = a9
	X = ba
	Y = bb
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g == 80 {
			break
		}
		b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[136]))))
		bc = 2
		b3 = *(*int32)(unsafe.Add(a, uint32(c+b2<<(uint(bc)%32))))
		bq = int32(uint32(g)>>(uint(bc)%32)) & 1073741820
		b4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[137])))
		br = R ^ T ^ S + a1 + b3 + b4
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[138]))))
		bt = 32
		b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[139]))))
		b6 = *(*int32)(unsafe.Add(a, uint32(c+b5<<(uint(bc)%32))))
		b7 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[140])))
		bu = W | (V ^ -1) ^ X + a6 + b6 + b7
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[141]))))
		bw = 10
		aZ = T
		a0 = g + 1
		a2 = Y
		a3 = base.I32_rotl(R, bw)
		a4 = int32(int64(br<<(uint(bs)%32))+int64(Y)) + int32(uint32(br)>>(uint(bt-bs)%32))
		a5 = V
		a7 = U
		a8 = base.I32_rotl(W, bw)
		a9 = X
		ba = int32(int64(bu<<(uint(bv)%32))+int64(U)) + int32(uint32(bu)>>(uint(bt-bv)%32))
		bb = S
		R = aZ
		g = a0
		a1 = a2
		S = a3
		T = a4
		U = a5
		a6 = a7
		V = a8
		W = a9
		X = ba
		Y = bb
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U + bg
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = S + bh
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R + bi
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T + bj
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a1 + bk
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y + bl
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + bm
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + bn
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6 + bp
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c + 64
	m.StepsLeft = b
	return
}
func Fn5743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	b := m.M
	var ad, P, v, c, t, Q, ae, af, w, ag, ah, d, x, h, y, i int32
	var ai, j, k, aj, l, z, e, u, R, ak, al, A, am, an int32
	var B, S, T, U, n, f, C, V, bo, bp, bq, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, o, p, q, r, ay, az, D, W, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, X, E, Y, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, F, G, Z, aX, aY, aZ, a0, a1, a2 int64
	var a3, br, a4, a5, aa, H, I, ab, a6, a7, a8, a9, ba, bb, bc, bd int64
	var J, K, L, N, s, g, O, ac, bs, bt, bu, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn int64
	ad = 0
	B = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	P = base.I32_wrap_i64(B) & 15
	S = *(*int64)(unsafe.Add(b, uint32(l1)))
	T = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	U = *(*int64)(unsafe.Add(b, uint32(l0)))
	v = (ad - l2) & 7
	if v == ad {
		d = l2
		x = l3
		o = B
		h = P
		p = S
		q = T
		r = U
		goto b
	}
	if l3 < v {
		d = l2
		x = l3
		o = B
		h = P
		p = S
		q = T
		r = U
		goto b
	}
	c = l2
	n = B
	t = P
	f = S
	C = T
	V = U
	Q = v
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 0 - Q
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 1
	w = ae + af
	if w == af {
		goto i
	}
	switch t {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto j
	case 8, 9, 10, 11, 12, 13, 14:
		goto k
	case 15:
		goto l
	default:
		ae = w
		goto h
	}
b:
	y = d + x&-16
	switch h {
	case 0:
		goto m
	case 1, 2, 3, 4, 5, 6, 7:
		goto n
	case 8:
		goto o
	default:
	}
	aj = h << 3
	a4 = base.I64_extend_i32_u(aj + -64)
	a5 = base.I64_extend_i32_u(128 - aj)
	l = d
	aa = o
	H = p
	I = q
	ab = r
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(l) {
		z = l
		J = aa
		K = H
		L = I
		N = ab
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(l)))
	a7 = a6<<(uint(a4)%64) | int64(uint64(aa)>>(uint(a5)%64))
	a8 = 5545529020109919103
	a9 = 31
	ba = -8663945395140668459
	bb = 5
	bc = (base.I64_rotl((int64(uint64(H*ba)>>33)|H*-8601547726154366976)*a8^ab, int64(27))+I)*bb + 1390208809
	bd = *(*int64)(unsafe.Add(b, uint32(l+8)))
	l = l + 16
	aa = bd
	H = bd<<(uint(a4)%64) | int64(uint64(a6)>>(uint(a5)%64))
	I = (base.I64_rotl((int64(uint64(a7*a8)>>(uint(a9)%64))|a7*5659660229084708864)*ba^I, a9)+bc)*bb + 944331445
	ab = bc
	goto p
d:
	ah = 1
	c = c + ah
	n = aw
	t = t + ah
	f = ax
	Q = 0 - w
	goto c
i:
	d = c
	x = l3 - v
	o = n
	h = t
	p = f
	q = C
	r = V
	goto b
l:
	bq = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	ao = bq<<56 | int64(uint64(n)>>8)
	ap = 5545529020109919103
	aq = 31
	ar = -8663945395140668459
	as = (int64(uint64(ao*ap)>>(uint(aq)%64)) | ao*5659660229084708864) * ar
	at = (int64(uint64(f*ar)>>33) | f*-8601547726154366976) * ap
	au = 5
	av = (base.I64_rotl(at^V, int64(27))+C)*au + 1390208809
	ag = 0
	c = c + 1
	n = as
	t = ag
	f = at
	C = (base.I64_rotl(as^C, aq)+av)*au + 944331445
	V = av
	Q = ag - w
	goto c
k:
	bp = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	aw = bp<<56 | int64(uint64(n)>>8)
	ax = f
	goto d
j:
	bo = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	aw = n
	ax = bo<<56 | int64(uint64(f)>>8)
	goto d
a:
	e = z
	s = J
	u = h
	g = K
	O = L
	ac = N
	R = x & 15
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = 0 - R
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 1
	A = ak + al
	if A == al {
		goto r
	}
	switch u {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14:
		goto s
	case 15:
		goto t
	default:
		ak = A
		goto q
	}
o:
	k = d
	aW = o
	F = p
	G = q
	Z = r
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(k) {
		z = k
		J = aW
		K = F
		L = G
		N = Z
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(k)))
	aY = 5545529020109919103
	aZ = 31
	a0 = -8663945395140668459
	a1 = (int64(uint64(aX*aY)>>(uint(aZ)%64)) | aX*5659660229084708864) * a0
	a2 = 5
	a3 = (base.I64_rotl((int64(uint64(F*a0)>>33)|F*-8601547726154366976)*aY^Z, int64(27))+G)*a2 + 1390208809
	br = *(*int64)(unsafe.Add(b, uint32(k+8)))
	k = k + 16
	aW = a1
	F = br
	G = (base.I64_rotl(a1^G, aZ)+a3)*a2 + 944331445
	Z = a3
	goto u
n:
	ai = h << 3
	aJ = base.I64_extend_i32_u(ai)
	aK = base.I64_extend_i32_u(64 - ai)
	j = d
	aL = o
	X = p
	E = q
	Y = r
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(j) {
		z = j
		J = aL
		K = X
		L = E
		N = Y
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(j)))
	aN = aM<<(uint(aJ)%64) | int64(uint64(X)>>(uint(aK)%64))
	aO = -8663945395140668459
	aP = 5545529020109919103
	aQ = 5
	aR = (base.I64_rotl((int64(uint64(aN*aO)>>33)|aN*-8601547726154366976)*aP^Y, int64(27))+E)*aQ + 1390208809
	aS = *(*int64)(unsafe.Add(b, uint32(j+8)))
	aT = aS<<(uint(aJ)%64) | int64(uint64(aM)>>(uint(aK)%64))
	aU = 31
	aV = (int64(uint64(aT*aP)>>(uint(aU)%64)) | aT*5659660229084708864) * aO
	j = j + 16
	aL = aV
	X = aS
	E = (aR+base.I64_rotl(aV^E, aU))*aQ + 944331445
	Y = aR
	goto v
m:
	i = d
	ay = o
	az = p
	D = q
	W = r
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(i) {
		z = i
		J = ay
		K = az
		L = D
		N = W
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(i)))
	aB = -8663945395140668459
	aC = 5545529020109919103
	aD = (int64(uint64(aA*aB)>>33) | aA*-8601547726154366976) * aC
	aE = 5
	aF = (base.I64_rotl(aD^W, int64(27))+D)*aE + 1390208809
	aG = *(*int64)(unsafe.Add(b, uint32(i+8)))
	aH = 31
	aI = (int64(uint64(aG*aC)>>(uint(aH)%64)) | aG*5659660229084708864) * aB
	i = i + 16
	ay = aI
	az = aD
	D = (aF+base.I64_rotl(aI^D, aH))*aE + 944331445
	W = aF
	goto w
g:
	an = 1
	e = e + an
	s = bm
	u = u + an
	g = bn
	R = 0 - A
	goto e
r:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
	*(*int64)(unsafe.Add(b, uint32(l1))) = g
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = s&-256 | base.I64_extend_i32_s(u)
	m.StepsLeft = a
	return
t:
	bu = int64(*(*uint8)(unsafe.Add(b, uint32(e))))
	be = bu<<56 | int64(uint64(s)>>8)
	bf = 5545529020109919103
	bg = 31
	bh = -8663945395140668459
	bi = (int64(uint64(be*bf)>>(uint(bg)%64)) | be*5659660229084708864) * bh
	bj = (int64(uint64(g*bh)>>33) | g*-8601547726154366976) * bf
	bk = 5
	bl = (base.I64_rotl(bj^ac, int64(27))+O)*bk + 1390208809
	am = 0
	e = e + 1
	s = bi
	u = am
	g = bj
	O = (base.I64_rotl(bi^O, bg)+bl)*bk + 944331445
	ac = bl
	R = am - A
	goto e
s:
	bt = int64(*(*uint8)(unsafe.Add(b, uint32(e))))
	bm = bt<<56 | int64(uint64(s)>>8)
	bn = g
	goto g
f:
	bs = int64(*(*uint8)(unsafe.Add(b, uint32(e))))
	bm = s
	bn = bs<<56 | int64(uint64(g)>>8)
	goto g
	goto f
}
func Fn5810(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var aa, c, q, ab, r, g, x, y, d, z, A, e, B, C, f, D int32
	var E, s, H, ac, ad, l, h, ae, af, ag, ah, ai, aj, t, ak, I int32
	var al, F, am, u, an, J, K, ao, v, L, ap, N, n, i, aq, ar int32
	var as, O, at, P, au, G, av, aw, ax, ay, az, Q, aA, aB, aC, aD int32
	var aE, o, R, j, aF, aG, aH, aI, aJ, aK, S, aL, T, aM, w, aN int32
	var U, aO, V, W, aP, aQ, aR, X, p, k, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, Y, a2, a3, a4, a5, a6, Z, a7 int32
	aa = m.G0
	c = aa - 160
	m.G0 = c
	q = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if q == 128 {
			break
		}
		ab = *(*int32)(unsafe.Add(a, uint32(l1+q)))
		*(*int32)(unsafe.Add(a, uint32(c+q))) = ab
		q = q + 4
		continue
		break
	}
	r = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if r != 32 {
			a7 = *(*int32)(unsafe.Add(a, uint32(l0+r)))
			*(*int32)(unsafe.Add(a, uint32(c+128+r))) = a7
			r = r + 4
			continue
		}
		break
		break
	}
	g = -64
	x = 0
	y = c
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			p = c + 128
			k = 2
			aS = *(*int32)(unsafe.Add(a, uint32(y)))
			aT = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[142]))))
			aU = *(*int32)(unsafe.Add(a, uint32(p+aT<<(uint(k)%32))))
			aV = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))))
			aW = *(*int32)(unsafe.Add(a, uint32(p+aV<<(uint(k)%32))))
			aX = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))))
			aY = *(*int32)(unsafe.Add(a, uint32(p+aX<<(uint(k)%32))))
			aZ = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[145]))))
			a0 = *(*int32)(unsafe.Add(a, uint32(p+aZ<<(uint(k)%32))))
			a1 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[146]))))
			Y = *(*int32)(unsafe.Add(a, uint32(p+a1<<(uint(k)%32))))
			a2 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[147]))))
			a3 = *(*int32)(unsafe.Add(a, uint32(p+a2<<(uint(k)%32))))
			a4 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[148]))))
			a5 = *(*int32)(unsafe.Add(a, uint32(p+a4<<(uint(k)%32))))
			a6 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[149]))))
			Z = *(*int32)(unsafe.Add(a, uint32(p+a6<<(uint(k)%32))))
			*(*int32)(unsafe.Add(a, uint32(p+(x^-1)&7<<(uint(k)%32)))) = aS + base.I32_rotl(aU, int32(21)) + base.I32_rotl(aW&aY^a0&Y^a3&a5^Z&Y^Z, int32(25))
			g = g + k
			x = x + 1
			y = y + 4
			continue
		}
		break
		break
	}
	d = -64
	z = 0
	A = 10374064
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			o = c + 128
			R = -1
			j = 2
			aF = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[150]))))
			aG = *(*int32)(unsafe.Add(a, uint32(c+aF<<(uint(j)%32))))
			aH = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))))
			aI = *(*int32)(unsafe.Add(a, uint32(o+aH<<(uint(j)%32))))
			aJ = *(*int32)(unsafe.Add(a, uint32(A)))
			aK = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))))
			S = *(*int32)(unsafe.Add(a, uint32(o+aK<<(uint(j)%32))))
			aL = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))))
			T = *(*int32)(unsafe.Add(a, uint32(o+aL<<(uint(j)%32))))
			aM = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))))
			w = *(*int32)(unsafe.Add(a, uint32(o+aM<<(uint(j)%32))))
			aN = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))))
			U = *(*int32)(unsafe.Add(a, uint32(o+aN<<(uint(j)%32))))
			aO = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))))
			V = *(*int32)(unsafe.Add(a, uint32(o+aO<<(uint(j)%32))))
			W = V & U
			aP = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
			aQ = *(*int32)(unsafe.Add(a, uint32(o+aP<<(uint(j)%32))))
			aR = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))))
			X = *(*int32)(unsafe.Add(a, uint32(o+aR<<(uint(j)%32))))
			*(*int32)(unsafe.Add(a, uint32(o+(z^R)&7<<(uint(j)%32)))) = aG + base.I32_rotl(aI, int32(21)) + aJ + base.I32_rotl(S&(T^R)&w^U&S^W&w^V&T^aQ&w^X&w^W^X, int32(25))
			d = d + j
			z = z + 1
			A = A + 4
			continue
		}
		break
		break
	}
	e = -64
	B = 0
	C = 10374256
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			n = c + 128
			i = 2
			aq = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))))
			ar = *(*int32)(unsafe.Add(a, uint32(n+aq<<(uint(i)%32))))
			as = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[147]))))
			O = *(*int32)(unsafe.Add(a, uint32(n+as<<(uint(i)%32))))
			at = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[149]))))
			P = *(*int32)(unsafe.Add(a, uint32(n+at<<(uint(i)%32))))
			au = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))))
			G = *(*int32)(unsafe.Add(a, uint32(n+au<<(uint(i)%32))))
			av = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))))
			aw = *(*int32)(unsafe.Add(a, uint32(n+av<<(uint(i)%32))))
			ax = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))))
			ay = *(*int32)(unsafe.Add(a, uint32(n+ax<<(uint(i)%32))))
			az = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))))
			Q = *(*int32)(unsafe.Add(a, uint32(n+az<<(uint(i)%32))))
			aA = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))))
			aB = *(*int32)(unsafe.Add(a, uint32(n+aA<<(uint(i)%32))))
			aC = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))))
			aD = *(*int32)(unsafe.Add(a, uint32(c+aC<<(uint(i)%32))))
			aE = *(*int32)(unsafe.Add(a, uint32(C)))
			*(*int32)(unsafe.Add(a, uint32(n+(B^-1)&7<<(uint(i)%32)))) = base.I32_rotl(ar&O^P&O&G^aw&P^ay&G^Q&G^Q, int32(25)) + base.I32_rotl(aB, int32(21)) + aD + aE
			e = e + i
			B = B + 1
			C = C + 4
			continue
		}
		break
		break
	}
	f = -64
	D = 0
	E = 10374448
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 0 {
			l = c + 128
			h = 2
			ae = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))))
			af = *(*int32)(unsafe.Add(a, uint32(c+ae<<(uint(h)%32))))
			ag = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))))
			ah = *(*int32)(unsafe.Add(a, uint32(l+ag<<(uint(h)%32))))
			ai = *(*int32)(unsafe.Add(a, uint32(E)))
			aj = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))))
			t = *(*int32)(unsafe.Add(a, uint32(l+aj<<(uint(h)%32))))
			ak = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))))
			I = *(*int32)(unsafe.Add(a, uint32(l+ak<<(uint(h)%32))))
			al = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))))
			F = *(*int32)(unsafe.Add(a, uint32(l+al<<(uint(h)%32))))
			am = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))))
			u = *(*int32)(unsafe.Add(a, uint32(l+am<<(uint(h)%32))))
			an = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))))
			J = *(*int32)(unsafe.Add(a, uint32(l+an<<(uint(h)%32))))
			K = J & t
			ao = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))))
			v = *(*int32)(unsafe.Add(a, uint32(l+ao<<(uint(h)%32))))
			L = t & u
			ap = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))))
			N = *(*int32)(unsafe.Add(a, uint32(l+ap<<(uint(h)%32))))
			*(*int32)(unsafe.Add(a, uint32(l+(D^-1)&7<<(uint(h)%32)))) = af + base.I32_rotl(ah, int32(21)) + ai + base.I32_rotl(t&I^F&I&u^K&F^J&u^v&L^v&F^v&u^v&t^N&t^K^L^N, int32(25))
			f = f + h
			D = D + 1
			E = E + 4
			continue
		}
		break
		break
	}
	s = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if s == 32 {
			break
		}
		H = l0 + s
		ac = *(*int32)(unsafe.Add(a, uint32(H)))
		ad = *(*int32)(unsafe.Add(a, uint32(c+128+s)))
		*(*int32)(unsafe.Add(a, uint32(H))) = ac + ad
		s = s + 4
		continue
		break
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	m.G0 = c + 160
	m.StepsLeft = b
	return
}
func Fn5912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bk, d, bl, f, ac, p, bm, q, bn, ad, bo, ae, af, ag, ah, bp int32
	var bq, ai, r, br, s, bs, aj, bt, ak, al, am, an, bu, bv, ao, bw int32
	var bx, e, by, k, t, ap, u, bz, v, bA, aq, bB, ar, as, at, au int32
	var bC, w, bD, x, bE, y, bF, bG, z, av, bH, bI, aw, bJ, ax, bK int32
	var ay, A, bL, B, bM, C, bN, bO, D, az, bP, bQ, bR, aA, E, aB int32
	var F, bS, G, bT, aC, bU, aD, aE, aF, aG, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, aH, b3, b4, b5, H, aI, I, b6, J, b7, aJ, b8, aK, aL int32
	var aM, aN, b9, ca, cb, cc, cd, ce, c, cf, l, cg, n, ch, aO, o int32
	var ci, K, g, aP, aQ, aR, aS, L, aT, aU, aV, N, aW, aX, cj, h int32
	var i, O, aY, P, ck, Q, cl, aZ, cm, a0, a1, a2, cn, R, a3, S int32
	var co, T, cp, a4, cq, a5, a6, a7, a8, cr, cs, ct, cu, j, U, cv int32
	var cw, V, W, a9, X, cx, Y, cy, ba, cz, bb, bc, bd, be, cA, cB int32
	var cC, cD, cE, Z, bf, aa, cF, ab, cG, bg, cH, bh, bi, bj, cI, cJ int32
	var cK, cL, cM, cN int64
	_, _, _, _, _, _ = bp, bu, bV, b9, cr, cA
	bk = m.G0
	d = bk - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8569948, d+16)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l4 != 0 {
		goto h
	}
	if f != 0 {
		goto i
	}
	q = 11
j:
	m.StepsLeft = b - 1
	Fn5447(m, l0, q)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ad
	af = q
	ag = bo
k:
	ah = ae + ag
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(ah)+23)) = bq
	cK = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = cK
	ao = af
l:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ao
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bx&33554431 == 0 {
		goto e
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cM
	m.StepsLeft = b - 1
	e = Fn4904(m, d+8)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		v = k
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = ap + k
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(bz) {
		ar = u
		as = t
		at = ap
		goto n
	}
	v = u
m:
	m.StepsLeft = b - 1
	Fn5447(m, l0, v)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = v
	as = aq
	at = bB
n:
	if k == 0 {
		goto o
	}
	au = 16
	base.MemoryCopy(m, as+at+au, e+au, k)
o:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = ar
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto p
	}
	y = 1
q:
	m.StepsLeft = b - 1
	Fn5447(m, l0, y)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	av = bG
r:
	bH = 32
	*(*uint8)(unsafe.Add(a, uint32(av+z+15))) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = z
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw&64 != 0 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto e
	}
	if aw&128 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay&100663296 == 0 {
		aA = ay
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		goto u
	}
	C = 1
v:
	m.StepsLeft = b - 1
	Fn5447(m, l0, C)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = C
	az = bO
w:
	bP = 38
	*(*uint8)(unsafe.Add(a, uint32(az+D+15))) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = D
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aA = bR
t:
	if aA&134217728 == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto y
	}
	G = 3
z:
	m.StepsLeft = b - 1
	Fn5447(m, l0, G)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = aC
	aE = G
	aF = bU
A:
	aG = aD + aF
	bV = 0
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	*(*uint8)(unsafe.Add(a, uint32(aG)+18)) = uint8(bW)
	bX = int32(*(*uint16)(unsafe.Add(a, _consts[158])))
	*(*uint16)(unsafe.Add(a, uint32(aG)+16)) = uint16(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = aE
x:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bZ != 1 {
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if b0&4 != 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = b1
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8428924, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if l4 != 0 {
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	if b4&8 != 0 {
		goto b
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b5 != 1 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != 0 {
		goto D
	}
	J = 3
E:
	m.StepsLeft = b - 1
	Fn5447(m, l0, J)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = J
	aL = aJ
	aM = b8
F:
	aN = aL + aM
	b9 = 0
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	*(*uint8)(unsafe.Add(a, uint32(aN)+18)) = uint8(ca)
	cb = int32(*(*uint16)(unsafe.Add(a, _consts[160])))
	*(*uint16)(unsafe.Add(a, uint32(aN)+16)) = uint16(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = aK
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cd != 1 {
		goto f
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ce&4 != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c == 0 {
		goto f
	}
	if c&3 == 0 {
		g = c
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cf != 0 {
		goto G
	}
	i = c - c
H:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		Q = i
		goto I
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = aY + i
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(ck) {
		a0 = P
		a1 = O
		a2 = aY
		goto J
	}
	Q = P
I:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a0 = Q
	a1 = aZ
	a2 = cm
J:
	if i == 0 {
		goto K
	}
	base.MemoryCopy(m, a1+a2+16, c, i)
K:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = a0
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != 0 {
		goto L
	}
	ab = 2
M:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = cH
	bi = bg
	bj = ab
N:
	cI = 23840
	*(*uint16)(unsafe.Add(a, uint32(bi+bh)+16)) = uint16(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = bj
	m.G0 = d + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	if f != 0 {
		goto O
	}
	s = 11
P:
	m.StepsLeft = b - 1
	Fn5447(m, l0, s)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = aj
	al = s
	am = bt
Q:
	an = ak + am
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(an)+23)) = bv
	cL = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = cL
	ao = al
	goto l
i:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = ac + 11
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(bm) {
		ae = f
		af = p
		ag = ac
		goto k
	}
	q = p
	goto j
O:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = ai + 11
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(br) {
		ak = f
		al = r
		am = ai
		goto Q
	}
	s = r
	goto P
p:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bD + 1
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(bE) {
		z = x
		av = w
		goto r
	}
	y = x
	goto q
s:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto e
u:
	bL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bL + 1
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bM) {
		D = B
		az = A
		goto w
	}
	C = B
	goto v
y:
	aB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = aB + 3
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(bS) {
		aD = E
		aE = F
		aF = aB
		goto A
	}
	G = F
	goto z
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = b2 + 16
	goto B
C:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	j = cu
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+24))))
	if uint32(U+-63) < 2 {
		goto S
	}
	if U != 164 {
		goto T
	}
S:
	cv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if cv == l3+1 {
		goto U
	}
T:
	j = j + 28
	goto R
D:
	aI = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = aI + 3
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(b6) {
		aK = I
		aL = H
		aM = aI
		goto F
	}
	J = I
	goto E
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != 0 {
		goto V
	}
	T = 9
W:
	m.StepsLeft = b - 1
	Fn5447(m, l0, T)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = cq
	a6 = a4
	a7 = T
X:
	a8 = a6 + a5
	cr = 0
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	*(*uint8)(unsafe.Add(a, uint32(a8)+24)) = uint8(cs)
	cN = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = cN
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = a7
	goto b
d:
	i = h - c
	goto H
c:
	aP = g + -5
	aQ = g + -4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 4
	aS = aP + aR
	L = aQ + aR
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	aU = -2139062144
	if (16843008-aT|aT)&aU == aU {
		aP = aS
		aQ = L
		goto Y
	}
	aV = aS
	N = L
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 1
	aX = aV + aW
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cj != 0 {
		aV = aX
		N = N + aW
		goto Z
	}
	h = aX
	goto d
G:
	l = c + 1
	if l&3 == 0 {
		g = l
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cg == 0 {
		h = l
		goto d
	}
	n = c + 2
	if n&3 == 0 {
		g = n
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ch == 0 {
		h = n
		goto d
	}
	aO = 3
	o = c + aO
	if o&aO == 0 {
		g = o
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ci == 0 {
		h = o
		goto d
	}
	K = c + 4
	if K&3 != 0 {
		h = K
		goto d
	}
	g = K
	goto c
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = a3 + 9
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(co) {
		a5 = a3
		a6 = R
		a7 = S
		goto X
	}
	T = S
	goto W
aa:
	if V == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W != 0 {
		goto ab
	}
	Y = 3
ac:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = Y
	bc = ba
	bd = cz
ad:
	be = bc + bd
	cA = 0
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	*(*uint8)(unsafe.Add(a, uint32(be)+18)) = uint8(cB)
	cC = int32(*(*uint16)(unsafe.Add(a, _consts[160])))
	*(*uint16)(unsafe.Add(a, uint32(be)+16)) = uint16(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = bb
	m.StepsLeft = b - 1
	Fn5959(m, l0, V)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
U:
	if U != 64 {
		V = 0
		goto ae
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j+8)))
	V = cw
ae:
	goto aa
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = a9 + 3
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(cx) {
		bb = X
		bc = W
		bd = a9
		goto ad
	}
	Y = X
	goto ac
L:
	bf = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = bf + 2
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(cF) {
		bh = bf
		bi = Z
		bj = aa
		goto N
	}
	ab = aa
	goto M
}
func Fn6313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d5, c, bP, d6, d7, d8, d9, bQ, J, K, ea, bR, bS, av, aw, bT int32
	var bU, eb, ec, bV, W, bW, X, bX, ed, Y, ee, bY, bZ, ef, eg, b0 int32
	var eh, ei, Z, ej, ek, el, em, en, eo, ep, eq, er, b1, b2, es, et int32
	var eu, ev, b3, L, N, ew, b4, b5, ax, ay, b6, b7, ex, ey, b8, aa int32
	var b9, ab, ca, ez, ac, eA, cb, cc, eB, eC, cd, eD, eE, az, eF, eG int32
	var ad, O, eH, ce, cf, aA, aB, cg, ch, eI, eJ, ci, ae, cj, af, ck int32
	var cl, eK, eL, eM, eN, eO, d, t, eP, eQ, eR, ag, eS, eT, B, eU int32
	var cm, cn, aC, aD, l, e, P, co, u, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, C, e3, cp, aE, e4, cq, aF, e5, cr, aG, e6, cs, aH, e7, ct int32
	var aI, e8, cu, cv, e9, aJ, cw, fa, cx, cy, ah, fb, aK, fc, fd, aL int32
	var fe, ai, cz, cA, ff, cB, aM, fg, cC, aN, aO, n, f, Q, cD, v int32
	var fh, fi, fj, fk, fl, fm, fn, fo, D, fp, cE, aP, fq, cF, aQ, fr int32
	var cG, aR, fs, cH, aS, ft, cI, aT, fu, cJ, cK, fv, aU, cL, fw, cM int32
	var cN, aj, fx, aV, fy, fz, aW, fA, ak, cO, fB, cP, fC, cQ, aX, aY int32
	var cR, o, g, R, cS, w, fD, fE, fF, fG, fH, fI, fJ, fK, E, fL int32
	var cT, aZ, fM, cU, a0, fN, cV, a1, fO, cW, a2, fP, cX, a3, fQ, cY int32
	var cZ, fR, a4, c0, fS, c1, c2, al, fT, a5, fU, fV, a6, fW, am, c3 int32
	var c4, fX, c5, a7, fY, c6, a8, a9, p, h, S, c7, x, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, F, f7, c8, ba, f8, c9, bb, f9, da, bc, ga int32
	var db, bd, gb, dc, be, gc, dd, de, gd, bf, df, ge, dg, dh, an, gf int32
	var bg, gg, gh, bh, gi, ao, di, gj, dj, gk, dk, bi, bj, dl, q, i int32
	var T, dm, y, gl, gm, gn, gp, gq, gr, gs, gt, G, gu, dn, bk, gv int32
	var do, bl, gw, dp, bm, gx, dq, bn, gy, dr, bo, gz, ds, dt, gA, bp int32
	var du, gB, dv, dw, ap, gC, bq, gD, gE, br, gF, aq, dx, dy, gG, dz int32
	var bs, gH, dA, bt, bu, r, j, U, dB, z, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, H, gQ, dC, bv, gR, dD, bw, gS, dE, bx, gT, dF, by, gU int32
	var dG, bz, gV, dH, dI, gW, bA, dJ, gX, dK, dL, ar, gY, bB, gZ, g0 int32
	var bC, g1, as, dM, g2, dN, g3, dO, bD, bE, dP, s, k, V, dQ, A int32
	var g4, g5, g6, g7, g8, g9, ha, hb, I, hc, dR, bF, hd, dS, bG, he int32
	var dT, bH, hf, dU, bI, hg, dV, bJ, hh, dW, dX, hi, bK, dY, hj, dZ int32
	var d0, at, hk, bL, hl, hm, bM, hn, au, d1, ho, d2, d3, hp, bN, hq int32
	var hr, hs, ht, hu, hv, d4, hw, hx, hy, bO, hz, hA, hB int32
	_ = eN
	d5 = m.G0
	c = d5 - 128
	m.G0 = c
	if l2 == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 1
	bP = 16
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 120
	m.StepsLeft = b - 1
	d7 = Fn3462(m, d6, 8464117, c+bP)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == -1 {
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bQ = *(*int32)(unsafe.Add(a, uint32(d9)))
	J = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	K = *(*int32)(unsafe.Add(a, _consts[163]))
	if J == K {
		bY = bQ
		bZ = J
		goto am
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if ea&1 == 0 {
		goto an
	}
	bR = *(*int32)(unsafe.Add(a, uint32(J)+268))
	if bR != 0 {
		goto ao
	}
	bX = 0
ap:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Y = *(*int32)(unsafe.Add(a, uint32(ed)))
	if bX == 0 {
		goto aq
	}
	ee = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	bY = Y
	bZ = ee
am:
	m.StepsLeft = b - 1
	ef = Fn6314(m, c+80, bZ, bY)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef == -1 {
		goto b
	}
	b0 = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = b0
	Z = b0
ar:
	ej = *(*int32)(unsafe.Add(a, uint32(Z)))
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	el = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = el
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ek
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ej
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	em = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = em
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	ep = Fn3474(m, c+96, eo, 2, c+32, en)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if ep == -1 {
		goto b
	}
	b1 = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = b1
	az = b1
m:
	eF = 0
	eG = *(*int32)(unsafe.Add(a, uint32(az)))
	ad = *(*int32)(unsafe.Add(a, uint32(eG)+16))
	O = *(*int32)(unsafe.Add(a, _consts[165]))
	if ad == O {
		goto n
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if eH&1 == 0 {
		goto as
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ad)+268))
	if ce != 0 {
		goto at
	}
	ck = 0
au:
	if ck != 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if cl == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn5095(m, cl)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
av:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[166]))
	m.StepsLeft = b - 1
	eN = Fn3385(m, eM, 8505796, eL)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
al:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = b2
	es = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 116
	m.StepsLeft = b - 1
	et = Fn3462(m, es, 8463600, c)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et == -1 {
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+124))
	b3 = *(*int32)(unsafe.Add(a, uint32(ev)))
	L = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	N = *(*int32)(unsafe.Add(a, _consts[163]))
	if L == N {
		cb = b3
		cc = L
		goto aw
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if ew&1 == 0 {
		goto ax
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+268))
	if b4 != 0 {
		goto ay
	}
	ca = 0
az:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ac = *(*int32)(unsafe.Add(a, uint32(ez)))
	if ca == 0 {
		goto aA
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	cb = ac
	cc = eA
aw:
	m.StepsLeft = b - 1
	eB = Fn6314(m, c+80, cc, cb)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == -1 {
		goto b
	}
	cd = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cd
	az = cd
	goto m
a:
	m.StepsLeft = b
	return
aq:
	eh = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh + 1
	ei = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Z = ei
	goto ar
c:
	bX = X
	goto ap
an:
	bV = J
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	bW = base.B2i32(W == K)
	if W == K {
		X = bW
		goto c
	}
	if W != 0 {
		bV = W
		goto aB
	}
	X = bW
	goto c
ao:
	bS = bR + 1
	av = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = bS + -1
	bT = 0
	bU = base.B2i32(aw != bT)
	if aw == bT {
		X = bU
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(J)+284))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+av)))
	if ec != K {
		bS = aw
		av = av + 4
		goto aC
	}
	X = bU
	goto c
aA:
	eD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = eD + 1
	eE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	az = eE
	goto m
d:
	ca = ab
	goto az
ax:
	b8 = L
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = base.B2i32(aa == N)
	if aa == N {
		ab = b9
		goto d
	}
	if aa != 0 {
		b8 = aa
		goto aD
	}
	ab = b9
	goto d
ay:
	b5 = b4 + 1
	ax = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = b5 + -1
	b6 = 0
	b7 = base.B2i32(ay != b6)
	if ay == b6 {
		ab = b7
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(L)+284))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+ax)))
	if ey != N {
		b5 = ay
		ax = ax + 4
		goto aE
	}
	ab = b7
	goto d
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = d + -88
	m.StepsLeft = b - 1
	Fn6315(m, t)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eQ = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d+-84))) = ag
	*(*int32)(unsafe.Add(a, uint32(t))) = eQ
	eS = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(d+-80))) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*uint8)(unsafe.Add(a, uint32(d+-68))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(d+-72))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+-76))) = eT
	B = d + -36
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(eU)+16))
	*(*int32)(unsafe.Add(a, uint32(B))) = cm
	cn = cm + 40
	aC = 8453997
	aD = 14
	l = 5381
	e = ag
	P = ag
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = aD + P
	if uint32(co) < 8 {
		goto aG
	}
	u = 33
	eV = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))))
	eW = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[168]))))
	eX = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))))
	eY = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[170]))))
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))))
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[172]))))
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[173]))))
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[174]))))
	l = (((((((l*u+eV)*u+eW)*u+eX)*u+eY)*u+eZ)*u+e0)*u+e1)*u + e2
	e = e + 8
	P = P + -8
	goto aF
e:
	ck = af
	goto au
as:
	ci = ad
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	cj = base.B2i32(ae == O)
	if ae == O {
		af = cj
		goto e
	}
	if ae != 0 {
		ci = ae
		goto aH
	}
	af = cj
	goto e
at:
	cf = ce + 1
	aA = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = cf + -1
	cg = 0
	ch = base.B2i32(aB != cg)
	if aB == cg {
		af = ch
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ad)+284))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+aA)))
	if eJ != O {
		cf = aB
		aA = aA + 4
		goto aI
	}
	af = ch
	goto e
o:
	cz = d + -64
	*(*int32)(unsafe.Add(a, uint32(cz))) = ai
	cA = 0
	ff = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if ff == l1 {
		goto aJ
	}
	cB = ai
aK:
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB
	aM = 0
	fg = *(*int32)(unsafe.Add(a, uint32(B)))
	cC = fg + 40
	aN = 8454012
	aO = 12
	n = 5381
	f = aM
	Q = aM
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = aO + Q
	if uint32(cD) < 8 {
		goto aM
	}
	v = 33
	fh = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[175]))))
	fi = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[176]))))
	fj = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[177]))))
	fk = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[178]))))
	fl = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[179]))))
	fm = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[180]))))
	fn = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))))
	fo = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[182]))))
	n = (((((((n*v+fh)*v+fi)*v+fj)*v+fk)*v+fl)*v+fm)*v+fn)*v + fo
	f = f + 8
	Q = Q + -8
	goto aL
aN:
	if aL == 0 {
		ai = eF
		goto o
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aL)))
	ai = fe
	goto o
aG:
	C = aC - P
	switch co {
	default:
		aJ = l
	case 1:
		goto aO
	case 2:
		ct = l
		aI = C
		goto p
	case 3:
		goto aP
	case 4:
		cr = l
		aG = C
		goto q
	case 5:
		goto aQ
	case 6:
		cp = l
		aE = C
		goto r
	case 7:
		goto aR
	}
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	cx = cw + (fa|aJ)<<2
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy != -1 {
		goto aU
	}
	aL = 0
aV:
	goto aN
s:
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	aJ = cu*33 + e9
	goto aS
p:
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	cu = ct*33 + e8
	cv = aI + 1
	goto s
t:
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	ct = cs*33 + e7
	aI = aH + 1
	goto p
q:
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	cs = cr*33 + e6
	aH = aG + 1
	goto t
u:
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	cr = cq*33 + e5
	aG = aF + 1
	goto q
r:
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	cq = cp*33 + e4
	aF = aE + 1
	goto u
aR:
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))))
	cp = l*33 + e3
	aE = aC - P + 1
	goto r
aO:
	cu = l
	cv = C
	goto s
aP:
	cs = l
	aH = C
	goto t
aQ:
	cq = l
	aF = C
	goto u
aU:
	ah = cw + cy
	fb = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if fb != aJ|-2147483648 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if aK == 0 {
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if fc != aD {
		goto f
	}
	m.StepsLeft = b - 1
	fd = Fn7207(m, aK+16, aC, aD)
	a = m.M
	b = m.StepsLeft
	if fd == 0 {
		aL = ah
		goto aV
	}
f:
	cx = ah + 12
	goto aT
aJ:
	cB = cA
	goto aK
v:
	cO = d + -60
	*(*int32)(unsafe.Add(a, uint32(cO))) = ak
	fB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if fB == l1 {
		goto aW
	}
	cP = ak
aX:
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	fC = *(*int32)(unsafe.Add(a, uint32(B)))
	cQ = fC + 40
	aX = 8459873
	aY = 15
	cR = 0
	o = 5381
	g = cR
	R = cR
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = aY + R
	if uint32(cS) < 8 {
		goto aZ
	}
	w = 33
	fD = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[183]))))
	fE = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[184]))))
	fF = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[185]))))
	fG = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[186]))))
	fH = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[187]))))
	fI = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[188]))))
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[189]))))
	fK = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[190]))))
	o = (((((((o*w+fD)*w+fE)*w+fF)*w+fG)*w+fH)*w+fI)*w+fJ)*w + fK
	g = g + 8
	R = R + -8
	goto aY
a0:
	if aW == 0 {
		ak = aM
		goto v
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aW)))
	ak = fA
	goto v
aM:
	D = aN - Q
	switch cD {
	default:
		aU = n
	case 1:
		goto a1
	case 2:
		cI = n
		aT = D
		goto w
	case 3:
		goto a2
	case 4:
		cG = n
		aR = D
		goto x
	case 5:
		goto a3
	case 6:
		cE = n
		aP = D
		goto y
	case 7:
		goto a4
	}
a5:
	cL = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cM = cL + (fw|aU)<<2
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cN != -1 {
		goto a7
	}
	aW = 0
a8:
	goto a0
z:
	fv = int32(*(*int8)(unsafe.Add(a, uint32(cK))))
	aU = cJ*33 + fv
	goto a5
w:
	fu = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	cJ = cI*33 + fu
	cK = aT + 1
	goto z
A:
	ft = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	cI = cH*33 + ft
	aT = aS + 1
	goto w
x:
	fs = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	cH = cG*33 + fs
	aS = aR + 1
	goto A
B:
	fr = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	cG = cF*33 + fr
	aR = aQ + 1
	goto x
y:
	fq = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	cF = cE*33 + fq
	aQ = aP + 1
	goto B
a4:
	fp = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[175]))))
	cE = n*33 + fp
	aP = aN - Q + 1
	goto y
a1:
	cJ = n
	cK = D
	goto z
a2:
	cH = n
	aS = D
	goto A
a3:
	cF = n
	aQ = D
	goto B
a7:
	aj = cL + cN
	fx = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if fx != aU|-2147483648 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if aV == 0 {
		goto g
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if fy != aO {
		goto g
	}
	m.StepsLeft = b - 1
	fz = Fn7207(m, aV+16, aN, aO)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		aW = aj
		goto a8
	}
g:
	cM = aj + 12
	goto a6
aW:
	cP = 0
	goto aX
C:
	c3 = d + -56
	*(*int32)(unsafe.Add(a, uint32(c3))) = am
	c4 = 0
	fX = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if fX == l1 {
		goto a9
	}
	c5 = am
ba:
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5
	a7 = 0
	fY = *(*int32)(unsafe.Add(a, uint32(B)))
	c6 = fY + 40
	a8 = 8459857
	a9 = 15
	p = 5381
	h = a7
	S = a7
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = a9 + S
	if uint32(c7) < 8 {
		goto bc
	}
	x = 33
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[191]))))
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[192]))))
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[193]))))
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[194]))))
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[195]))))
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[196]))))
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[197]))))
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[198]))))
	p = (((((((p*x+fZ)*x+f0)*x+f1)*x+f2)*x+f3)*x+f4)*x+f5)*x + f6
	h = h + 8
	S = S + -8
	goto bb
bd:
	if a6 == 0 {
		am = cA
		goto C
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a6)))
	am = fW
	goto C
aZ:
	E = aX - R
	switch cS {
	default:
		a4 = o
	case 1:
		goto be
	case 2:
		cX = o
		a3 = E
		goto D
	case 3:
		goto bf
	case 4:
		cV = o
		a1 = E
		goto E
	case 5:
		goto bg
	case 6:
		cT = o
		aZ = E
		goto F
	case 7:
		goto bh
	}
bi:
	c0 = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	c1 = c0 + (fS|a4)<<2
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if c2 != -1 {
		goto bk
	}
	a6 = 0
bl:
	goto bd
G:
	fR = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	a4 = cY*33 + fR
	goto bi
D:
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	cY = cX*33 + fQ
	cZ = a3 + 1
	goto G
H:
	fP = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	cX = cW*33 + fP
	a3 = a2 + 1
	goto D
E:
	fO = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	cW = cV*33 + fO
	a2 = a1 + 1
	goto H
I:
	fN = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	cV = cU*33 + fN
	a1 = a0 + 1
	goto E
F:
	fM = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	cU = cT*33 + fM
	a0 = aZ + 1
	goto I
bh:
	fL = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[183]))))
	cT = o*33 + fL
	aZ = aX - R + 1
	goto F
be:
	cY = o
	cZ = E
	goto G
bf:
	cW = o
	a2 = E
	goto H
bg:
	cU = o
	a0 = E
	goto I
bk:
	al = c0 + c2
	fT = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if fT != a4|-2147483648 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if a5 == 0 {
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if fU != aY {
		goto h
	}
	m.StepsLeft = b - 1
	fV = Fn7207(m, a5+16, aX, aY)
	a = m.M
	b = m.StepsLeft
	if fV == 0 {
		a6 = al
		goto bl
	}
h:
	c1 = al + 12
	goto bj
a9:
	c5 = c4
	goto ba
J:
	di = d + -52
	*(*int32)(unsafe.Add(a, uint32(di))) = ao
	gj = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if gj == l1 {
		goto bm
	}
	dj = ao
bn:
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	gk = *(*int32)(unsafe.Add(a, uint32(B)))
	dk = gk + 40
	bi = 8459889
	bj = 13
	dl = 0
	q = 5381
	i = dl
	T = dl
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = bj + T
	if uint32(dm) < 8 {
		goto bp
	}
	y = 33
	gl = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[199]))))
	gm = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[200]))))
	gn = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[201]))))
	gp = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[202]))))
	gq = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[203]))))
	gr = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[204]))))
	gs = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[205]))))
	gt = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[206]))))
	q = (((((((q*y+gl)*y+gm)*y+gn)*y+gp)*y+gq)*y+gr)*y+gs)*y + gt
	i = i + 8
	T = T + -8
	goto bo
bq:
	if bh == 0 {
		ao = a7
		goto J
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ao = gi
	goto J
bc:
	F = a8 - S
	switch c7 {
	default:
		bf = p
	case 1:
		goto br
	case 2:
		dc = p
		be = F
		goto K
	case 3:
		goto bs
	case 4:
		da = p
		bc = F
		goto L
	case 5:
		goto bt
	case 6:
		c8 = p
		ba = F
		goto M
	case 7:
		goto bu
	}
bv:
	df = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	dg = df + (ge|bf)<<2
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh != -1 {
		goto bx
	}
	bh = 0
by:
	goto bq
N:
	gd = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	bf = dd*33 + gd
	goto bv
K:
	gc = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	dd = dc*33 + gc
	de = be + 1
	goto N
O:
	gb = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	dc = db*33 + gb
	be = bd + 1
	goto K
L:
	ga = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	db = da*33 + ga
	bd = bc + 1
	goto O
P:
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	da = c9*33 + f9
	bc = bb + 1
	goto L
M:
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	c9 = c8*33 + f8
	bb = ba + 1
	goto P
bu:
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[191]))))
	c8 = p*33 + f7
	ba = a8 - S + 1
	goto M
br:
	dd = p
	de = F
	goto N
bs:
	db = p
	bd = F
	goto O
bt:
	c9 = p
	bb = F
	goto P
bx:
	an = df + dh
	gf = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if gf != bf|-2147483648 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bg == 0 {
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if gg != a9 {
		goto i
	}
	m.StepsLeft = b - 1
	gh = Fn7207(m, bg+16, a8, a9)
	a = m.M
	b = m.StepsLeft
	if gh == 0 {
		bh = an
		goto by
	}
i:
	dg = an + 12
	goto bw
bm:
	dj = 0
	goto bn
Q:
	dx = d + -48
	*(*int32)(unsafe.Add(a, uint32(dx))) = aq
	dy = 0
	gG = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if gG == l1 {
		goto bz
	}
	dz = aq
bA:
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz
	bs = 0
	gH = *(*int32)(unsafe.Add(a, uint32(B)))
	dA = gH + 40
	bt = 8459903
	bu = 11
	r = 5381
	j = bs
	U = bs
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = bu + U
	if uint32(dB) < 8 {
		goto bC
	}
	z = 33
	gI = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[207]))))
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[208]))))
	gK = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[209]))))
	gL = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[210]))))
	gM = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[211]))))
	gN = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[212]))))
	gO = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[213]))))
	gP = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[214]))))
	r = (((((((r*z+gI)*z+gJ)*z+gK)*z+gL)*z+gM)*z+gN)*z+gO)*z + gP
	j = j + 8
	U = U + -8
	goto bB
bD:
	if br == 0 {
		aq = c4
		goto Q
	}
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	aq = gF
	goto Q
bp:
	G = bi - T
	switch dm {
	default:
		bp = q
	case 1:
		goto bE
	case 2:
		dr = q
		bo = G
		goto R
	case 3:
		goto bF
	case 4:
		dp = q
		bm = G
		goto S
	case 5:
		goto bG
	case 6:
		dn = q
		bk = G
		goto T
	case 7:
		goto bH
	}
bI:
	du = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dv = du + (gB|bp)<<2
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if dw != -1 {
		goto bK
	}
	br = 0
bL:
	goto bD
U:
	gA = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	bp = ds*33 + gA
	goto bI
R:
	gz = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	ds = dr*33 + gz
	dt = bo + 1
	goto U
V:
	gy = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	dr = dq*33 + gy
	bo = bn + 1
	goto R
S:
	gx = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	dq = dp*33 + gx
	bn = bm + 1
	goto V
W:
	gw = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	dp = do*33 + gw
	bm = bl + 1
	goto S
T:
	gv = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	do = dn*33 + gv
	bl = bk + 1
	goto W
bH:
	gu = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[199]))))
	dn = q*33 + gu
	bk = bi - T + 1
	goto T
bE:
	ds = q
	dt = G
	goto U
bF:
	dq = q
	bn = G
	goto V
bG:
	do = q
	bl = G
	goto W
bK:
	ap = du + dw
	gC = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if gC != bp|-2147483648 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if bq == 0 {
		goto j
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if gD != bj {
		goto j
	}
	m.StepsLeft = b - 1
	gE = Fn7207(m, bq+16, bi, bj)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		br = ap
		goto bL
	}
j:
	dv = ap + 12
	goto bJ
bz:
	dz = dy
	goto bA
X:
	dM = d + -44
	*(*int32)(unsafe.Add(a, uint32(dM))) = as
	g2 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if g2 == l1 {
		goto bM
	}
	dN = as
bN:
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	g3 = *(*int32)(unsafe.Add(a, uint32(B)))
	dO = g3 + 40
	bD = 8404795
	bE = 11
	dP = 0
	s = 5381
	k = dP
	V = dP
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = bE + V
	if uint32(dQ) < 8 {
		goto bP
	}
	A = 33
	g4 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[215]))))
	g5 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[216]))))
	g6 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[217]))))
	g7 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[218]))))
	g8 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[219]))))
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[220]))))
	ha = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[221]))))
	hb = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[222]))))
	s = (((((((s*A+g4)*A+g5)*A+g6)*A+g7)*A+g8)*A+g9)*A+ha)*A + hb
	k = k + 8
	V = V + -8
	goto bO
bQ:
	if bC == 0 {
		as = bs
		goto X
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	as = g1
	goto X
bC:
	H = bt - U
	switch dB {
	default:
		bA = r
	case 1:
		goto bR
	case 2:
		dG = r
		bz = H
		goto Y
	case 3:
		goto bS
	case 4:
		dE = r
		bx = H
		goto Z
	case 5:
		goto bT
	case 6:
		dC = r
		bv = H
		goto aa
	case 7:
		goto bU
	}
bV:
	dJ = *(*int32)(unsafe.Add(a, uint32(dA)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	dK = dJ + (gX|bA)<<2
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if dL != -1 {
		goto bX
	}
	bC = 0
bY:
	goto bQ
ab:
	gW = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	bA = dH*33 + gW
	goto bV
Y:
	gV = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	dH = dG*33 + gV
	dI = bz + 1
	goto ab
ac:
	gU = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	dG = dF*33 + gU
	bz = by + 1
	goto Y
Z:
	gT = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	dF = dE*33 + gT
	by = bx + 1
	goto ac
ad:
	gS = int32(*(*int8)(unsafe.Add(a, uint32(bw))))
	dE = dD*33 + gS
	bx = bw + 1
	goto Z
aa:
	gR = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	dD = dC*33 + gR
	bw = bv + 1
	goto ad
bU:
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[207]))))
	dC = r*33 + gQ
	bv = bt - U + 1
	goto aa
bR:
	dH = r
	dI = H
	goto ab
bS:
	dF = r
	by = H
	goto ac
bT:
	dD = r
	bw = H
	goto ad
bX:
	ar = dJ + dL
	gY = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if gY != bA|-2147483648 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bB == 0 {
		goto k
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if gZ != bu {
		goto k
	}
	m.StepsLeft = b - 1
	g0 = Fn7207(m, bB+16, bt, bu)
	a = m.M
	b = m.StepsLeft
	if g0 == 0 {
		bC = ar
		goto bY
	}
k:
	dK = ar + 12
	goto bW
bM:
	dN = 0
	goto bN
ae:
	d1 = d + -40
	*(*int32)(unsafe.Add(a, uint32(d1))) = au
	ho = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if ho == l1 {
		goto bZ
	}
	d2 = au
b0:
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	hp = *(*int32)(unsafe.Add(a, uint32(d3)))
	bN = *(*int32)(unsafe.Add(a, uint32(hp)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(bN)+252))
	m.StepsLeft = b - 1
	hr = m.T0[hq].(func(*base.Module, int32, int32, int32) int32)(m, bN, d3, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hr
	hu = *(*int32)(unsafe.Add(a, uint32(c)+124))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d4)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(hw)+24)) = bN
	hx = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(hx)+28)) = 4
	hy = *(*int32)(unsafe.Add(a, uint32(t)))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(hy)+32)) = bO
	hz = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(hz)+36)) = bO
	hA = *(*int32)(unsafe.Add(a, _consts[15]))
	if hA == bO {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6315(m, t)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto b
b1:
	if bM == 0 {
		au = dy
		goto ae
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bM)))
	au = hn
	goto ae
bP:
	I = bD - V
	switch dQ {
	default:
		bK = s
	case 1:
		goto b2
	case 2:
		dV = s
		bJ = I
		goto af
	case 3:
		goto b3
	case 4:
		dT = s
		bH = I
		goto ag
	case 5:
		goto b4
	case 6:
		dR = s
		bF = I
		goto ah
	case 7:
		goto b5
	}
b6:
	dY = *(*int32)(unsafe.Add(a, uint32(dO)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dZ = dY + (hj|bK)<<2
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if d0 != -1 {
		goto b8
	}
	bM = 0
b9:
	goto b1
ai:
	hi = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	bK = dW*33 + hi
	goto b6
af:
	hh = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	dW = dV*33 + hh
	dX = bJ + 1
	goto ai
aj:
	hg = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	dV = dU*33 + hg
	bJ = bI + 1
	goto af
ag:
	hf = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	dU = dT*33 + hf
	bI = bH + 1
	goto aj
ak:
	he = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	dT = dS*33 + he
	bH = bG + 1
	goto ag
ah:
	hd = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	dS = dR*33 + hd
	bG = bF + 1
	goto ak
b5:
	hc = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[215]))))
	dR = s*33 + hc
	bF = bD - V + 1
	goto ah
b2:
	dW = s
	dX = I
	goto ai
b3:
	dU = s
	bI = I
	goto aj
b4:
	dS = s
	bG = I
	goto ak
b8:
	at = dY + d0
	hk = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if hk != bK|-2147483648 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if bL == 0 {
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if hl != bE {
		goto l
	}
	m.StepsLeft = b - 1
	hm = Fn7207(m, bL+16, bD, bE)
	a = m.M
	b = m.StepsLeft
	if hm == 0 {
		bM = at
		goto b9
	}
l:
	dZ = at + 12
	goto b7
bZ:
	d2 = 0
	goto b0
}
func Fn6348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, d, l, aA, aB, aC, aD, aE, aF, z, aG, N, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, i, h, O, aQ, aR, aS, aT, aU, aV, e int32
	var j, aW, P, Q, A, B, R, S, aX, aY, T, n, U, o, V, W int32
	var f, aZ, a0, X, Y, C, D, Z, aa, a1, a2, ab, p, ac, q, ad int32
	var a3, a4, a5, a6, a7, a8, a9, E, ba, bb, bc, bd, r, ae, be, bf int32
	var bg, af, bh, bi, bj, ag, bk, bl, bm, bn, bo, bp, bq, F, br, bs int32
	var G, bt, bu, bv, ah, bw, bx, ai, by, s, bz, bA, bB, H, bC, bD int32
	var t, bE, bF, bG, aj, bH, ak, I, bI, J, bJ, bK, bL, bM, al, bN int32
	var bO, bP, g, k, bQ, am, an, K, L, ao, ap, bR, bS, aq, u, ar int32
	var v, as, bT, bU, bV, bW, at, au, bX, w, bY, av, bZ, aw, b0, ax int32
	var x, ay, b1, b2, y, b3, b4, b5, b6 int32
	_, _, _, _ = aE, a6, bb, be
	az = m.G0
	c = az - 192
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = d + -48
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if aA == -1 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aB + 16
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[223]))
	m.StepsLeft = b - 1
	aE = Fn3405(m, aD, aC, 8494653, c+112)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return
l:
	switch l3 + -1 {
	case 0:
		goto m
	case 1, 2:
		goto n
	case 3:
		goto o
	default:
	case 6:
		goto p
	case 7, 8:
		goto q
	case 9, 10:
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 188
	m.StepsLeft = b - 1
	bL = Fn3462(m, bK, 8526769, c)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != -1 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(d+-120))) = ay
	*(*int32)(unsafe.Add(a, uint32(d+-112))) = 776
	if l3 == 4 {
		y = ax
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	y = b2
s:
	*(*int32)(unsafe.Add(a, uint32(d+-104))) = y
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d+-100))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+252))
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, y, x, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+-96))) = b5
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = l3
	bY = *(*int32)(unsafe.Add(a, uint32(c)+188))
	av = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bZ + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+188))
	b0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = w
	x = aw
	ay = b0
	goto h
c:
	w = 0
	goto d
i:
	k = *(*int32)(unsafe.Add(a, _consts[163]))
	if g == k {
		goto j
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bQ&1 == 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if am != 0 {
		goto u
	}
	as = 0
v:
	if as != 0 {
		goto j
	}
	w = g
	goto d
w:
	al = d + -40
	bN = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bN | i&65535
	m.StepsLeft = b - 1
	bO = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+-8))) = 775
	*(*int32)(unsafe.Add(a, uint32(d+-16))) = bO
	goto c
r:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = d + -40
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 188
	m.StepsLeft = b - 1
	bE = Fn3462(m, bD, 8530349, c+96)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == -1 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if bG != 11253396 {
		goto x
	}
	m.StepsLeft = b - 1
	aj = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	base.MemoryCopy(m, aj, ak, int32(152))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
x:
	I = *(*int32)(unsafe.Add(a, uint32(d+-28)))
	if I == 0 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bI + 1
y:
	J = *(*int32)(unsafe.Add(a, uint32(d+-24)))
	if J == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ + 1
	goto c
q:
	ag = d + -40
	*(*int64)(unsafe.Add(a, uint32(ag))) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+84))) = d + -36
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 180
	m.StepsLeft = b - 1
	bl = Fn3462(m, bk, 8464130, c+64)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == -1 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(bn) < 5 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8532462, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a8 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 184
	m.StepsLeft = b - 1
	aS = Fn3462(m, aR, 8568839, c+48)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	j = *(*int32)(unsafe.Add(a, _consts[224]))
	if e == j {
		w = e
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if aW&1 == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if P != 0 {
		goto C
	}
	V = 0
D:
	if V != 0 {
		w = e
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if W != 0 {
		goto E
	}
	g = e
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 128
	m.StepsLeft = b - 1
	aO = Fn3462(m, aN, 8462894, c+32)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+128))
	h = 1
	if uint32(h) < uint32(int32(uint32(i)>>(uint(h)%32))&h+i&h+int32(uint32(i)>>2)&h+int32(uint32(i)>>3)&h) {
		goto F
	}
	O = 0
G:
	if O == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8525155, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
m:
	z = d + -40
	*(*int64)(unsafe.Add(a, uint32(z))) = -4294967296
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = d + -36
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 188
	m.StepsLeft = b - 1
	aH = Fn3462(m, aG, 8463612, c+16)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == -1 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if -1 < aJ {
		goto H
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
H:
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if -2 < aL {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8554492, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
F:
	O = -1
	goto G
e:
	V = o
	goto D
B:
	T = e
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = base.B2i32(n == j)
	if n == j {
		o = U
		goto e
	}
	if n != 0 {
		T = n
		goto I
	}
	o = U
	goto e
C:
	Q = P + 1
	A = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = Q + -1
	R = 0
	S = base.B2i32(B != R)
	if B == R {
		o = S
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+284))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+A)))
	if aY != j {
		Q = B
		A = A + 4
		goto J
	}
	o = S
	goto e
E:
	m.StepsLeft = b - 1
	f = Fn4823(m, W)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	if e == f {
		goto K
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a0&1 == 0 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if X != 0 {
		goto M
	}
	ad = 0
N:
	if ad == 0 {
		goto k
	}
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+252))
	if a3 != 0 {
		g = f
		goto i
	}
k:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[225]))
	m.StepsLeft = b - 1
	a6 = Fn3385(m, a5, 8489156, a4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
f:
	ad = q
	goto N
L:
	ab = e
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(p == f)
	if p == f {
		q = ac
		goto f
	}
	if p != 0 {
		ab = p
		goto O
	}
	q = ac
	goto f
M:
	Y = X + 1
	C = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = Y + -1
	Z = 0
	aa = base.B2i32(D != Z)
	if D == Z {
		q = aa
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+284))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+C)))
	if a2 != f {
		Y = D
		C = C + 4
		goto P
	}
	q = aa
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
	E = d + -40
	ba = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	bb = Fn3473(m, E, ba)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	r = 0
	ae = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	be = Fn349(m, bd, ae, ae+184, 8408287, 11, r, r, r, r)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	af = *(*int32)(unsafe.Add(a, _consts[226]))
	bh = *(*int32)(unsafe.Add(a, uint32(af)+252))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, af, E, bg)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+-24))) = bi
	goto b
z:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[166]))
	F = c + 128
	if F == bp {
		goto Q
	}
	br = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	bs = *(*int32)(unsafe.Add(a, _consts[228]))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bs
Q:
	*(*int32)(unsafe.Add(a, _consts[228])) = bq
	*(*int32)(unsafe.Add(a, _consts[227])) = 1
	G = d + -32
	bt = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	bu = Fn5539(m, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	ah = c + 128
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, _consts[227])) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, _consts[228])) = bx
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(d+-24))) = by
	s = *(*int32)(unsafe.Add(a, uint32(c)+184))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bz&64 != 0 {
		H = ai
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bA + 1
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	H = bB
R:
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = s
	bC = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = bC + 1
	goto c
j:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.StepsLeft = b - 1
	bV = Fn6314(m, c+128, g, bU)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == -1 {
		goto b
	}
	at = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bX = *(*int32)(unsafe.Add(a, uint32(au)+16))
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	ax = bX
	x = at
	ay = au
	goto h
g:
	as = v
	goto v
t:
	aq = g
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(u == k)
	if u == k {
		v = ar
		goto g
	}
	if u != 0 {
		aq = u
		goto S
	}
	v = ar
	goto g
u:
	an = am + 1
	K = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = an + -1
	ao = 0
	ap = base.B2i32(L != ao)
	if L == ao {
		v = ap
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+284))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+K)))
	if bS != k {
		an = L
		K = K + 4
		goto T
	}
	v = ap
	goto g
}
func Fn6926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aR, l, ab, i, I, J, j, w, x, ac, aS, ad, ae, af, n int32
	var o, aT, ag, ah, ai, p, q, K, y, z, aj, ak, aU, al, am, an int32
	var A, B, C, r, ao, L, N, ap, e, O, aq, s, f, P, aV, t int32
	var ar, D, k, E, Q, as, at, d, au, g, R, av, S, aw, aW, ax int32
	var ay, az, h, aA, c, aB, aX, aY, aZ, a0, F, aC, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, aD, aE, aF, u, aG, aH, aI, T, a9, aJ, aK, U int32
	var ba, aL, V, W, aM, aN, aO, X, bb, aP, aQ, G int32
	var H, Y, Z, v int64
	aa = 0
	aR = m.G0
	l = aR - 16
	m.G0 = l
	ab = 1
	i = l - (l1<<(uint(ab)%32)|ab)*48
	m.G0 = i
	if l1 == aa {
		D = aa
		goto i
	}
	I = 0
	if l1 == 1 {
		y = I
		z = I
		aj = I
		goto j
	}
	J = 0
	j = l0
	w = J
	x = J
	ac = J
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if aS < 0 {
		n = w
		o = x
		goto f
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if ad == 0 {
		n = w
		o = x
		goto f
	}
	ae = ad & 65023
	af = 0
	n = base.B2i32(ae == af) | w
	o = base.B2i32(ae != af) | x
f:
	aT = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aT < 0 {
		p = n
		q = o
		goto g
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(j+12))))
	if ag == 0 {
		p = n
		q = o
		goto g
	}
	ah = ag & 65023
	ai = 0
	p = base.B2i32(ah == ai) | n
	q = base.B2i32(ah != ai) | o
g:
	K = ac + 2
	if l1&-2 != K {
		j = j + 16
		w = p
		x = q
		ac = K
		goto k
	}
	if l1&1 == 0 {
		A = p
		B = q
		goto b
	}
	y = p
	z = q
	aj = K
j:
	ak = l0 + aj<<3
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aU < 0 {
		A = y
		B = z
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+4)))
	if al == 0 {
		A = y
		B = z
		goto b
	}
	am = al & 65023
	an = 0
	A = base.B2i32(am == an) | y
	B = base.B2i32(am != an) | z
b:
	if A&1 == 0 {
		goto l
	}
	if B&1 == 0 {
		goto m
	}
l:
	C = l0
	r = 0
	ao = l1
	H = base.I64_extend_i32_u(l0)
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if L < 0 {
		t = r
		goto c
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(C+4))))
	ap = N & 1
	if ap == 0 {
		s = r
		goto o
	}
	e = i + r*48
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e)+9)) = O
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = O
	s = r + aq
o:
	if N&2 == 0 {
		goto p
	}
	f = i + s*48
	P = 0
	*(*int32)(unsafe.Add(a, uint32(f)+9)) = P
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = P
	t = s + 1
c:
	ar = ao + -1
	if ar != 0 {
		C = C + 8
		r = t
		ao = ar
		H = H + 8
		goto n
	}
	D = t
i:
	if l2 < 0 {
		E = D
		goto q
	}
	k = i + D*48
	v = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(k))) = v
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(l2) * 1000000
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = v
	E = D + 1
q:
	Q = i - E<<5
	m.G0 = Q
	m.StepsLeft = b - 1
	as = Fn6975(m, i, Q, E, l+12)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto r
	}
	if l1 == 0 {
		goto h
	}
	at = l1 & 7
	if uint32(l1) < 8 {
		av = 0
		goto s
	}
	d = l0
	au = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(d+62))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+54))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+46))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+38))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+30))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+22))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(g)
	R = au + 8
	if l1&-8 != R {
		d = d + 64
		au = R
		goto t
	}
	if at == 0 {
		goto h
	}
	av = R
s:
	S = av<<3 + l0 + 6
	aw = at
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 0
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(aW)
	ax = aw + -1
	if ax != 0 {
		S = S + 8
		aw = ax
		goto u
	}
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ay == 0 {
		goto v
	}
	az = ay
	h = Q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	if 1 < uint32((aA+-1)&255) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(h+8))))
	switch aB {
	case 0:
		goto x
	case 1, 2, 3, 4, 5, 6, 7:
		goto y
	case 8:
		goto z
	default:
	}
	if aB == 64 {
		goto A
	}
y:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	a0 = aZ | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a0)
a:
	aD = az + -1
	if aD != 0 {
		az = aD
		h = h + 32
		goto w
	}
v:
	if l1 != 0 {
		goto B
	}
	G = 0
d:
	m.G0 = l + 16
	m.StepsLeft = b
	return G
e:
	G = -1
	goto d
r:
	if E != 0 {
		goto C
	}
	aQ = 58
D:
	*(*int32)(unsafe.Add(a, _consts[66])) = aQ
	goto e
m:
	*(*int32)(unsafe.Add(a, _consts[66])) = 52
	goto e
p:
	if N&65023 == 0 {
		t = s
		goto c
	}
	if ap != 0 {
		t = s
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 52
	goto e
A:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	a8 = a7 | 8192
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a8)
	goto a
x:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if aA&255 != 1 {
		goto E
	}
	aC = 1
	a1 = F | aC
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h+24))))
	if a2&aC == 0 {
		goto a
	}
	a3 = F | 8193
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a3)
	goto a
z:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	aY = aX | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aY)
	goto a
E:
	a4 = F | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+24))))
	if a5&1 == 0 {
		goto a
	}
	a6 = F | 8194
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(a6)
	goto a
B:
	aE = 0
	if l1 == 1 {
		aM = aE
		aN = aE
		goto F
	}
	aF = 0
	u = l0 + 14
	aG = aF
	aH = aF
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = u + -8
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if T&8192 == 0 {
		aJ = T
		goto H
	}
	a9 = T & 65533
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(a9)
	aJ = 1
H:
	aK = 0
	U = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if U&8192 == aK {
		aL = U
		goto I
	}
	ba = U & 65533
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ba)
	aL = 1
I:
	V = aG + base.B2i32(aJ != aK) + base.B2i32(aL != 0)
	W = aH + 2
	if l1&-2 != W {
		u = u + 16
		aG = V
		aH = W
		goto G
	}
	if l1&1 == 0 {
		G = V
		goto d
	}
	aM = V
	aN = W
F:
	aO = l0 + aN<<3
	X = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+6)))
	if X&8192 == 0 {
		aP = X
		goto J
	}
	bb = X & 65533
	*(*uint16)(unsafe.Add(a, uint32(aO)+6)) = uint16(bb)
	aP = 1
J:
	G = aM + base.B2i32(aP != 0)
	goto d
C:
	aQ = as
	goto D
}
func Fn7242(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var d, O, z, i, c, ax, k, B, ay, az, r, P, Q, R, S, T int32
	var l, s, C, t, U, V, W, X, g, Y, Z, aA, aB, aC, aD, D int32
	var E, b, f, u, aE, aF, aG, aa, aH, ab, ac, aI, aJ, A, v, n int32
	var F, aK, aL, w, ad, ae, af, ag, ah, o, x, G, y, ai, aj, h int32
	var ak, al, aM, aN, aO, aP, H, I, j, J, am, an, ao, aQ, K, ap int32
	var aq, q, L, ar, as, at, aR, N, p, aS, au, av, aw int32
	_, _, _, _, _, _ = ay, aB, aF, aI, aK, aN
	d = l0 + l1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O&1 != 0 {
		b = l0
		f = l1
		goto a
	}
	if O&2 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z + l1
	c = l0 - z
	ax = *(*int32)(unsafe.Add(a, _consts[229]))
	if c == ax {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(z) {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != B {
		goto m
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[230]))
	*(*int32)(unsafe.Add(a, _consts[230])) = az & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	b = c
	f = i
a:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&2 != 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, _consts[231]))
	if d != aE {
		goto o
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[231])) = b
	aG = *(*int32)(unsafe.Add(a, _consts[232]))
	aa = aG + f
	*(*int32)(unsafe.Add(a, _consts[232])) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa | 1
	aH = *(*int32)(unsafe.Add(a, _consts[229]))
	if b == aH {
		ab = 0
		*(*int32)(unsafe.Add(a, _consts[233])) = ab
		*(*int32)(unsafe.Add(a, _consts[229])) = ab
		m.StepsLeft = e
		return
	}
e:
	m.StepsLeft = e
	return
c:
	if r == 0 {
		b = c
		f = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = Y << 2
	aA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[234])))
	if c != aA {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[234]))) = g
	if g != 0 {
		goto f
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, _consts[235])) = aC & base.I32_rotl(int32(-2), Y)
	b = c
	f = i
	goto a
q:
	g = 0
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	b = c
	f = i
	goto a
k:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = 3
	if W&X != X {
		b = c
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W & -2
	*(*int32)(unsafe.Add(a, _consts[233])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	m.StepsLeft = e
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != c {
		P = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(P)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
		g = k
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q == 0 {
		goto r
	}
	S = Q
	T = c + 20
s:
	s = S
	t = T
	l = s
	C = t
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if U != 0 {
		s = U
		t = l + 20
		l = s
		C = t
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if V != 0 {
		s = V
		t = l + 16
		l = s
		C = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	g = l
	goto c
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R == 0 {
		goto q
	}
	S = R
	T = c + 16
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = g
t:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		b = c
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = g
	b = c
	f = i
	goto a
p:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aD != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g
v:
	if g == 0 {
		b = c
		f = i
		goto a
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = g
	goto v
h:
	if 255 < uint32(j) {
		goto w
	}
	J = j & 248
	am = J + 28037188
	an = *(*int32)(unsafe.Add(a, _consts[230]))
	ao = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if an&ao != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[230])) = int32(int64(an) | int64(ao))
	K = am
y:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[236]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	m.StepsLeft = e
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b+v))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != ac {
		j = v
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[233])) = v
	m.StepsLeft = e
	return
d:
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = ak << 2
	aM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[234])))
	if d != aM {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[234]))) = h
	if h != 0 {
		goto i
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, _consts[235])) = aO & base.I32_rotl(int32(-2), ak)
	goto b
A:
	h = 0
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u & -2
	*(*int32)(unsafe.Add(a, uint32(b+f))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 1
	j = f
	goto h
o:
	ac = *(*int32)(unsafe.Add(a, _consts[229]))
	if d == ac {
		aI = 0
		*(*int32)(unsafe.Add(a, _consts[229])) = b
		aJ = *(*int32)(unsafe.Add(a, _consts[233]))
		A = aJ + f
		*(*int32)(unsafe.Add(a, _consts[233])) = A
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
		*(*int32)(unsafe.Add(a, uint32(b+A))) = A
		m.StepsLeft = e
		return
	}
	v = u&-8 + f
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(u) {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != F {
		goto C
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[230]))
	*(*int32)(unsafe.Add(a, _consts[230])) = aL & base.I32_rotl(int32(-2), int32(uint32(u)>>3))
	goto b
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n == d {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ad
	h = n
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	goto b
D:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ae == 0 {
		goto E
	}
	ag = ae
	ah = d + 20
F:
	x = ag
	y = ah
	o = x
	G = y
j:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ai != 0 {
		x = ai
		y = o + 20
		o = x
		G = y
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aj != 0 {
		x = aj
		y = o + 16
		o = x
		G = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	h = o
	goto d
E:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if af == 0 {
		goto A
	}
	ag = af
	ah = d + 16
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = h
G:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = h
	goto b
z:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aP != d {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
I:
	if h == 0 {
		goto b
	}
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
	goto I
w:
	if 16777215 < uint32(j) {
		q = 31
		goto J
	}
	ap = base.I32_clz(int32(uint32(j) >> 8))
	aq = 1
	q = int32(uint32(j)>>(uint(38-ap)%32))&aq | ap<<(uint(aq)%32) ^ 62
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	L = q << 2
	ar = *(*int32)(unsafe.Add(a, _consts[235]))
	as = int32(1) << (uint(q) % 32)
	if ar&as != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[234]))) = b
	*(*int32)(unsafe.Add(a, _consts[235])) = int32(int64(ar) | int64(as))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L + 28037452
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	m.StepsLeft = e
	return
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[236])))
	K = aQ
	goto y
K:
	if q == 31 {
		goto L
	}
	at = 25 - int32(uint32(q)>>1)
M:
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[234])))
	N = j << (uint(at) % 32)
	p = aR
N:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aS&-8 == j {
		goto O
	}
	au = p + int32(uint32(N)>>29)&4
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if av != 0 {
		N = N << 1
		p = av
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(au+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	m.StepsLeft = e
	return
L:
	at = 0
	goto M
O:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	goto e
}
func Fn7256(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var bh, b, aC, aD, aE, aF, aG, aH, aI, bi, K, t, L, aJ, bj, N int32
	var u, O, aK, h, f, aL, i, aM, aN, aO int32
	var aP, j, p, g, aQ, aR, q, aS, r, aT, P, aU, aV, aW, Q, R int64
	var aX, bk, S, T, U, aY, aZ, a0, V, W, bl, bm, v, w, X, Y int64
	var Z, a1, a2, e, x, y, a3, a4, z, A, aa, ab, B, C, ac, D int64
	var a5, ad, E, ae, af, a6, ag, ah, a7, ai, aj, ak, al, a8, am, an int64
	var ao, ap, a9, F, G, H, aq, ar, I, k, l, n, o, ba, as, at int64
	var bb, au, av, bc, aw, ax, bd, ay, az, bn, bo, bp, bq, br, bs, bt int64
	var bu, aA, J, be, s, aB, bf, bg, c, d int64
	_, _ = bi, bj
	bh = m.G0
	b = bh - 96
	m.G0 = b
	aP = 281474976710655
	j = l4 & aP
	p = (l4 ^ l2) & int64(-9223372036854775807-1)
	g = l2 & aP
	aQ = int64(uint64(g) >> 32)
	aR = 48
	aC = 32767
	aD = base.I32_wrap_i64(int64(uint64(l4)>>(uint(aR)%64))) & aC
	aE = base.I32_wrap_i64(int64(uint64(l2)>>(uint(aR)%64))) & aC
	if uint32(aE+-32767) < 4294934530 {
		goto i
	}
	aF = -32767
	if uint32(aF) < uint32(aD+aF) {
		v = l1
		w = l3
		X = j
		Y = g
		Z = aQ
		O = 0
		goto b
	}
i:
	q = l2 & 9223372036854775807
	aS = 9223090561878065152
	if q == aS {
		goto j
	}
	aG = base.B2i32(uint64(q) < uint64(aS))
k:
	if aG != 0 {
		goto l
	}
	c = l1
	d = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 96
	return
b:
	aK = aE + aD + O
	a1 = 15
	a2 = X << (uint(a1) % 64)
	e = 32
	x = int64(uint64(a2)>>(uint(e)%64)) | 2147483648
	y = int64(uint64(v) >> (uint(e) % 64))
	a3 = x * y
	a4 = w << (uint(a1) % 64)
	z = int64(uint64(a4) >> (uint(e) % 64))
	A = Z | 65536
	aa = a3 + z*A
	ab = 4294967295
	B = (int64(uint64(w)>>49) | a2) & ab
	C = Y & ab
	ac = aa + B*C
	D = a4 & 4294934528
	a5 = D * C
	ad = a5 + z*y
	E = v & ab
	ae = ad + B*E
	af = ac + (base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(a5))) + base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(ad))))
	a6 = B * A
	ag = a6 + x*C
	ah = af + ag<<(uint(e)%64)
	a7 = D * A
	ai = a7 + z*C
	aj = ai + x*E
	ak = aj + B*y
	al = ah + (int64(uint64(ak)>>(uint(e)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(a7)))+base.I64_extend_i32_u(base.B2i32(uint64(aj) < uint64(ai)))+base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(aj))))<<(uint(e)%64))
	a8 = D * y
	am = a8 + z*E
	an = ae + (int64(uint64(am)>>(uint(e)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(a8)))<<(uint(e)%64))
	ao = an + ak<<(uint(e)%64)
	ap = al + (base.I64_extend_i32_u(base.B2i32(uint64(an) < uint64(ae))) + base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(an))))
	a9 = am << (uint(e) % 64)
	F = a9 + D*E
	G = ao + base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(a9)))
	H = ap + base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(ao)))
	aq = base.I64_extend_i32_u(base.B2i32(uint64(aa) < uint64(a3))) + base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(aa))) + x*A + base.I64_extend_i32_u(base.B2i32(uint64(af) < uint64(ac))) + (base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(a6)))<<(uint(e)%64) | int64(uint64(ag)>>(uint(e)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(af))) + base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(ah))) + base.I64_extend_i32_u(base.B2i32(uint64(ap) < uint64(al))) + base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(ap)))
	if aq&281474976710656 == 0 {
		goto m
	}
	k = F
	l = G
	n = aq
	o = H
	h = aK + -16382
n:
	if h < 32767 {
		goto o
	}
	c = 0
	d = p | 9223090561878065152
	goto a
l:
	r = l4 & 9223372036854775807
	aT = 9223090561878065152
	if r == aT {
		goto p
	}
	aH = base.B2i32(uint64(r) < uint64(aT))
q:
	if aH != 0 {
		goto r
	}
	c = l3
	d = l4 | 140737488355328
	goto a
j:
	aG = base.B2i32(l1 == 0)
	goto k
r:
	if l1|(q^9223090561878065152) != 0 {
		goto s
	}
	if base.B2i32(l3|r == 0) == 0 {
		goto t
	}
	c = 0
	d = 9223231299366420480
	goto a
p:
	aH = base.B2i32(l3 == 0)
	goto q
s:
	if l3|(r^9223090561878065152) != 0 {
		goto u
	}
	P = 0
	if base.B2i32(l1|q == P) == 0 {
		goto v
	}
	c = P
	d = 9223231299366420480
	goto a
t:
	c = 0
	d = p | 9223090561878065152
	goto a
u:
	if l1|q != 0 {
		goto w
	}
	c = 0
	d = p
	goto a
v:
	c = P
	d = p | 9223090561878065152
	goto a
w:
	if l3|r == 0 {
		c = 0
		d = p
		goto a
	}
	if 281474976710655 < uint64(q) {
		S = l1
		T = g
		U = aQ
		L = 0
		goto x
	}
	aI = b + 80
	bi = base.B2i32(g == 0)
	if g == 0 {
		goto y
	}
	aU = g
z:
	if g == 0 {
		goto A
	}
	aV = 0
B:
	K = base.I32_wrap_i64(base.I64_clz(aU) + aV)
	t = K + -15
	if t&64 == 0 {
		goto C
	}
	Q = 0
	R = l1 << (uint(base.I64_extend_i32_u(K+-79)) % 64)
c:
	*(*int64)(unsafe.Add(a, uint32(aI))) = Q
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+80))
	S = bk
	T = aX
	U = int64(uint64(aX) >> 32)
	L = 16 - K
x:
	if 281474976710655 < uint64(r) {
		v = S
		w = l3
		X = j
		Y = T
		Z = U
		O = L
		goto b
	}
	aJ = b + 64
	bj = base.B2i32(j == 0)
	if j == 0 {
		goto D
	}
	aY = j
E:
	if j == 0 {
		goto F
	}
	aZ = 0
G:
	N = base.I32_wrap_i64(base.I64_clz(aY) + aZ)
	u = N + -15
	if u&64 == 0 {
		goto H
	}
	V = 0
	W = l3 << (uint(base.I64_extend_i32_u(N+-79)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = V
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = W
	bl = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	v = S
	w = bm
	X = bl
	Y = T
	Z = U
	O = L - N + 16
	goto b
y:
	aU = l1
	goto z
A:
	aV = 64
	goto B
C:
	if t == 0 {
		Q = l1
		R = g
		goto c
	}
	aW = base.I64_extend_i32_u(t)
	Q = l1 << (uint(aW) % 64)
	R = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-t))%64)) | g<<(uint(aW)%64)
	goto c
D:
	aY = l3
	goto E
F:
	aZ = 64
	goto G
H:
	if u == 0 {
		V = l3
		W = j
		goto d
	}
	a0 = base.I64_extend_i32_u(u)
	V = l3 << (uint(a0) % 64)
	W = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(64-u))%64)) | j<<(uint(a0)%64)
	goto d
m:
	ar = 63
	I = 1
	k = F << (uint(I) % 64)
	l = int64(uint64(F)>>(uint(ar)%64)) | G<<(uint(I)%64)
	n = aq<<(uint(I)%64) | int64(uint64(H)>>(uint(ar)%64))
	o = H<<(uint(I)%64) | int64(uint64(G)>>(uint(ar)%64))
	h = aK + -16383
	goto n
o:
	if 0 < h {
		goto I
	}
	f = 1 - h
	if 127 < uint32(f) {
		goto J
	}
	aL = b + 48
	i = h + 127
	if i&64 == 0 {
		goto K
	}
	as = 0
	at = k << (uint(base.I64_extend_i32_u(h+63)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(aL))) = as
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = at
	aM = b + 32
	if i&64 == 0 {
		goto L
	}
	au = 0
	av = o << (uint(base.I64_extend_i32_u(h+63)) % 64)
f:
	*(*int64)(unsafe.Add(a, uint32(aM))) = au
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = av
	aN = b + 16
	if f&64 == 0 {
		goto M
	}
	aw = int64(uint64(l) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	ax = 0
g:
	*(*int64)(unsafe.Add(a, uint32(aN))) = aw
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = ax
	if f&64 == 0 {
		goto N
	}
	ay = int64(uint64(n) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	az = 0
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	bn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	br = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	aA = bn | bo | base.I64_extend_i32_u(base.B2i32(bp|bq != 0))
	J = br | bs
	be = bt
	s = bu
O:
	aB = be | p
	if J == int64(-9223372036854775807-1) {
		goto P
	}
	aO = base.B2i32(-1 < J)
Q:
	if aO != 0 {
		goto R
	}
	bf = s + 1
	c = bf
	d = aB + base.I64_extend_i32_u(base.B2i32(bf == 0))
	goto a
I:
	aA = k
	J = l
	be = base.I64_extend_i32_u(h)<<48 | n&281474976710655
	s = o
	goto O
J:
	c = 0
	d = p
	goto a
K:
	if i == 0 {
		as = k
		at = l
		goto e
	}
	ba = base.I64_extend_i32_u(i)
	as = k << (uint(ba) % 64)
	at = int64(uint64(k)>>(uint(base.I64_extend_i32_u(64-i))%64)) | l<<(uint(ba)%64)
	goto e
L:
	if i == 0 {
		au = o
		av = n
		goto f
	}
	bb = base.I64_extend_i32_u(i)
	au = o << (uint(bb) % 64)
	av = int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-i))%64)) | n<<(uint(bb)%64)
	goto f
M:
	if f == 0 {
		aw = k
		ax = l
		goto g
	}
	bc = base.I64_extend_i32_u(f)
	aw = l<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(k)>>(uint(bc)%64))
	ax = int64(uint64(l) >> (uint(bc) % 64))
	goto g
N:
	if f == 0 {
		ay = o
		az = n
		goto h
	}
	bd = base.I64_extend_i32_u(f)
	ay = n<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(o)>>(uint(bd)%64))
	az = int64(uint64(n) >> (uint(bd) % 64))
	goto h
R:
	if aA|(J^int64(-9223372036854775807-1)) == 0 {
		goto S
	}
	c = s
	d = aB
	goto a
P:
	aO = base.B2i32(aA == 0)
	goto Q
S:
	bg = s + s&1
	c = bg
	d = aB + base.I64_extend_i32_u(base.B2i32(uint64(bg) < uint64(s)))
	goto a
}
