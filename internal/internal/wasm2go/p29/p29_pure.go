package p29

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p23"
	"unsafe"
)

func Fn868(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, c, z, P, Q, aI, R, S, T, aJ, U, aK, V, aL, W, aM int32
	var aN, X, aO, Y, aP, aQ, e, A, f, g, aR, Z, aa, aS, h, aT int32
	var aU, aV, aW, ab, aX, B, i, j, aY, ac, ad, aZ, k, a0, a1, a2 int32
	var a3, ae, a4, C, l, n, a5, af, ag, a6, o, a7, a8, a9, ba, ah int32
	var bb, bc, ai, bd, p, be, bf, bg, bh, aj, bi, D, bj, q, bk, bl int32
	var bm, bn, ak, bo, bp, bq, br, r, E, al, bs, am, F, an, v, w int32
	var bt, ao, bu, bv, ap, G, aq, H, s, bw, ar, bx, as, by, bz, t int32
	var I, at, bA, au, J, av, x, y, bB, aw, bC, bD, ax, K, ay, L int32
	var u, bE, az, bF, N, aA, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, aB, bW, aC, bX, bY, aD, bZ, b0, b1, b2 int32
	var b3, b4, aE, b5 int32
	var b6, d, aF, O, aG float64
	_, _, _, _, _ = bq, by, bK, bP, b3
	aH = m.G0
	c = aH - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if z == 0 {
		goto f
	}
	P = 83
	m.StepsLeft = b - 1
	Q = Fn10588(m, z, P)
	a = m.M
	b = m.StepsLeft
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aI == P {
		goto r
	}
	R = 0
s:
	if R == 0 {
		goto t
	}
u:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if aK == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aL - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn4646(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	X = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 775
	*(*int32)(unsafe.Add(a, _consts[2])) = X
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	if Y != 0 {
		goto v
	}
	e = X
w:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if A == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn10596(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	Z = g + 16
	if f != 0 {
		goto x
	}
y:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(f+Z))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	h = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, 8630380, 13, aa)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4538(m, e, h, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aV&64 != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = aW - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	if B == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn10596(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ac = j + 16
	if i != 0 {
		goto z
	}
A:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ac))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	k = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, 8615701, 11, ad)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4538(m, e, k, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a2&64 != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
d:
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	if C == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn10596(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn4978(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	af = n + 16
	if l != 0 {
		goto B
	}
C:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l+af))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	o = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, 8616716, 15, ag)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4538(m, e, o, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if a9&64 != 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = ba - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	b6 = Fn1371(m)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = b6
	ai = 0
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	p = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, 8619033, 18, ai)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4538(m, e, p, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bg&64 != 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = bh - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
h:
	d = *(*float64)(unsafe.Add(a, uint32(c)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		D = ai
		goto i
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto D
	}
	D = base.I32_trunc_sat_f64_s(d)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	q = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, 8642450, 12, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4538(m, e, q, c)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bm&64 != 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = bn - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, q)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
j:
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	if bp != 0 {
		goto E
	}
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bR != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8531649, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	Fn864(m, bT, 12726000)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
b:
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn872(m, b1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b3 = Fn4537(m, 12716056, l0, 12726000)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b5 + 1
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
f:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if bV == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bW - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn4646(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	aD = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 775
	*(*int32)(unsafe.Add(a, _consts[2])) = aD
	m.StepsLeft = b - 1
	Fn4516(m, aD)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
r:
	R = Q
	goto s
t:
	S = 115
	m.StepsLeft = b - 1
	T = Fn10588(m, z, S)
	a = m.M
	b = m.StepsLeft
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aJ == S {
		goto F
	}
	U = 0
G:
	if U == 0 {
		goto f
	}
	goto u
F:
	U = T
	goto G
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, 12726000)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	e = aQ
	goto w
x:
	base.MemoryCopy(m, Z, A, f)
	goto y
z:
	base.MemoryCopy(m, ac, B, i)
	goto A
B:
	base.MemoryCopy(m, af, C, l)
	goto C
D:
	aF = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aF)), d)
	if base.F64_lt(O, float64(0)) != 0 {
		goto H
	}
	aG = O
I:
	D = base.I32_trunc_sat_f64_u(aG)
	goto i
H:
	aG = base.F64_add(base.F64_ceil(O), aF)
	goto I
E:
	bq = 12716056
	br = *(*int32)(unsafe.Add(a, _consts[12]))
	r = *(*int32)(unsafe.Add(a, uint32(br)+204))
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bs = *(*int32)(unsafe.Add(a, _consts[14]))
	am = *(*int32)(unsafe.Add(a, uint32(E+(al|bs)<<2)))
	if am == -1 {
		goto l
	}
	F = am + E
	an = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if an == r {
		H = F
		goto m
	}
	v = F
	w = an
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(bt != al) != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ao != bu {
		goto n
	}
	m.StepsLeft = b - 1
	bv = Fn10583(m, w+16, r+16, ao)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		H = v
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ap == -1 {
		goto l
	}
	G = ap + E
	aq = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aq != r {
		v = G
		w = aq
		goto J
	}
	H = G
m:
	s = H
K:
	if s == 0 {
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bw == 12 {
		goto L
	}
	as = s
M:
	by = 12716056
	bz = *(*int32)(unsafe.Add(a, _consts[12]))
	t = *(*int32)(unsafe.Add(a, uint32(bz)+200))
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, _consts[14]))
	au = *(*int32)(unsafe.Add(a, uint32(I+(at|bA)<<2)))
	if au == -1 {
		goto o
	}
	J = au + I
	av = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if av == t {
		L = J
		goto p
	}
	x = J
	y = av
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(bB != at) != 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aw != bC {
		goto q
	}
	m.StepsLeft = b - 1
	bD = Fn10583(m, y+16, t+16, aw)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		L = x
		goto p
	}
q:
	ax = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ax == -1 {
		goto o
	}
	K = ax + I
	ay = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ay != t {
		x = K
		y = ay
		goto N
	}
	L = K
p:
	u = L
O:
	if u == 0 {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bE == 12 {
		goto P
	}
	N = u
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bG + 1
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	bI = *(*int32)(unsafe.Add(a, _consts[12]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+200))
	m.StepsLeft = b - 1
	bK = Fn4537(m, bH, bJ, N)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	bN = *(*int32)(unsafe.Add(a, _consts[12]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+204))
	m.StepsLeft = b - 1
	bP = Fn4537(m, bM, bO, as)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
l:
	s = 0
	goto K
L:
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if bx == 0 {
		goto b
	}
	as = ar
	goto M
o:
	u = 0
	goto O
P:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if bF == 0 {
		goto b
	}
	N = az
	goto Q
}
func Fn1632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	fH = *(*int32)(unsafe.Add(b, uint32(fG<<2)+uint32(_consts[15])))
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
	b0 = Fn4978(m, ds&-8+24)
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
	aT = Fn4992(m, I, bZ, dr&-8+24)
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
	ap = Fn4981(m, l4, 1, 24)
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
	fF = *(*int32)(unsafe.Add(b, _consts[16]))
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
	aw = Fn4978(m, av&-8+24)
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
func Fn1808(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aS, c, N, aT, A, B, aU, O, aV, aW, ae, aX, aY, aZ, a0 int32
	var P, af, a1, a2, ag, ah, ai, a3, a4, aj, a5, ak, al, am, a6, p int32
	var a7, an, Q, ao, k, R, C, ap, aq, S, D, E, T, U, ar, a8 int32
	var F, d, l, as, q, a9, at, au, G, V, H, ba, av, aw, ax, I int32
	var W, J, bb, ay, az, X, e, K, bc, bd, Y, aA, be, bf, bg, bh int32
	var bi, bj, bk, f, bl, bm, r, aB, Z, bn, aC, bo, aD, aE, aF, s int32
	var aa, aG, bp, g, bq, aH, h, t, i, br, aI, aJ, bs, n, ab, bt int32
	var bu, bv, aK, aL, aM, u, ac, L, bw, bx, by, o, bz, bA, bB, v int32
	var aN, ad, bC, aO, bD, aP, aQ, aR, bE, bF, w, x, y, z, bG int32
	var bH int64
	j = 0
	aS = m.G0
	c = aS - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N-5) <= 4294967292 {
		goto n
	}
	A = l0 + 48
	B = 9
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aU != 7 {
		goto o
	}
	O = l0 - -64
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aV == 4 {
		goto p
	}
	ae = 2
	m.StepsLeft = b - 1
	aX = Fn696(m, O, c+12, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto g
	}
	w = O
	x = j
	y = ae
	z = B
c:
	m.StepsLeft = b - 1
	Fn672(m, z, y, 0, x, w)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		w = j
		x = j
		y = j
		z = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
o:
	w = A
	x = 6
	y = 1
	z = B
	goto c
g:
	if N == 2 {
		goto q
	}
	P = l0 + 80
	af = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch a1 - af {
	case 0:
		ag = af
		ah = j
		goto h
	default:
	case 3:
		goto r
	}
	ai = 3
	m.StepsLeft = b - 1
	a3 = Fn696(m, P, c+8, ai)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto s
	}
	aj = 0
t:
	if N != 4 {
		p = 0
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch a5 - 2 {
	case 0:
		goto u
	case 1:
		p = 1
		goto d
	default:
	}
	ak = 4
	al = l0 + 96
	m.StepsLeft = b - 1
	am = Fn693(m, al, ak)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if am == 2 {
		w = al
		x = 2
		y = ak
		z = B
		goto c
	}
	p = base.B2i32(am != 0)
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if aj == 0 {
		k = an
		R = p
		goto v
	}
	Q = an
	ao = p
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	k = Q
	R = ao
v:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k < C {
		goto x
	}
	if C < 0 {
		goto y
	}
	D = C
z:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E < 0 {
		goto A
	}
	if uint32(E+D) <= uint32(k) {
		U = E
		goto B
	}
	T = k - D
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	U = T
B:
	if U <= 0 {
		goto D
	}
	m.StepsLeft = b - 1
	ar = Fn4508(m, U)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	F = *(*int32)(unsafe.Add(a, uint32(A)))
	d = *(*int32)(unsafe.Add(a, uint32(F)+16))
	l = *(*int32)(unsafe.Add(a, uint32(F)+20))
	as = *(*int32)(unsafe.Add(a, uint32(F)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if a9&4 != 0 {
		goto E
	}
	if as == l {
		goto F
	}
	ax = l * 24
	I = d
	W = ax
	J = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		X = d + ax
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if bb != 0 {
		goto H
	}
	ay = J
I:
	az = 24
	I = I + az
	W = W - az
	J = ay
	goto G
p:
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	goto g
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	Q = a0
	ao = 0
	goto w
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	aj = ag
	goto t
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	ag = 0
	ah = a2
	goto h
s:
	w = P
	x = 1
	y = ai
	z = B
	goto c
u:
	p = 0
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
y:
	ap = k + C
	aq = 0
	if aq < ap {
		goto J
	}
	S = aq
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	D = S
	goto z
J:
	S = ap
	goto K
A:
	T = k - D + E
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
f:
	aa = 0
	aG = d + l<<4
	if R&(base.B2i32(q != aa)|at) == aa {
		goto L
	}
	u = s
	ac = (s - d) >> 4
	L = aa
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == aG {
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if bw != 0 {
		goto N
	}
	aR = L
O:
	u = u + 16
	ac = ac + 1
	L = aR
	goto M
E:
	at = base.B2i32(as != l)
	if at == 0 {
		goto P
	}
	au = l << 4
	G = d
	V = au
	H = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		s = d + au
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if ba != 0 {
		goto R
	}
	av = H
S:
	aw = 16
	G = G + aw
	V = V - aw
	H = av
	goto Q
P:
	s = d + q<<4
	goto f
R:
	if !(q <= H) {
		av = H + 1
		goto S
	}
	s = G
	goto f
e:
	e = X
	K = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == d+l*24 {
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bc != 0 {
		goto U
	}
	aF = K
V:
	e = e + 24
	K = aF
	goto T
F:
	X = d + q*24
	goto e
H:
	if !(q <= J) {
		ay = J + 1
		goto I
	}
	X = I
	goto e
U:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd <= K {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if aA != 0 {
		goto W
	}
	if R != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bj = Fn4552(m, Y, e)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = bj
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bl == 0 {
		goto j
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(bm != 10)|base.B2i32(aB != 1) == 0 {
		goto Y
	}
	aD = aB
	aE = r
Z:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
j:
	aF = K + 1
	goto V
W:
	m.StepsLeft = b - 1
	be = Fn4539(m, Y, aA, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = be
	goto i
X:
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bh = Fn4550(m, Y, bg, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = bh
	goto i
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if aC&65280 == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	aD = bo
	aE = Z
	goto Z
k:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	bF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bF + (i - bE)
	goto b
L:
	m.StepsLeft = b - 1
	Fn4514(m, ar)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = s
	t = bq + aH<<4
	i = aH
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == aG {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(br) <= uint32(i) {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aI != 0 {
		goto ab
	}
	aL = t
	aM = i
ac:
	h = h + 16
	t = aL
	i = aM
	goto aa
ab:
	if aI != 10 {
		n = h
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bs != 1 {
		n = h
		goto l
	}
	n = aJ + 8
l:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if bt != 0 {
		goto ad
	}
	aK = ab
ae:
	bH = *(*int64)(unsafe.Add(a, uint32(n)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	aL = t + 16
	aM = i + 1
	goto ac
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = bv
	goto ae
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx <= L {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	o = Fn4550(m, by, ac, u)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if bA == 0 {
		goto m
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(bB != 10)|base.B2i32(aN != 1) == 0 {
		goto af
	}
	aP = aN
	aQ = v
ag:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
m:
	aR = L + 1
	goto O
af:
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if aO&65280 == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	aP = bD
	aQ = ad
	goto ag
}
func Fn1812(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, k, p, am, x, an, y, v, h, ao, K, L, ap, N, z, aq int32
	var ar, as, at, O, w, au, av, aw, d, P, ax, ay, e, q, az, aA int32
	var aB, aC, Q, aD, aE, R, A, B, C, aF, aG, D, aH, S, aI, aJ int32
	var aK, aL, aM, aN, T, aO, f, aP, aQ, aR, U, aS, V, aT, E, l int32
	var r, n, W, X, aU, o, F, aV, aW, aX, Y, Z, aa, ab, c, aY int32
	var aZ, a0, a1, i, G, ac, ad, a2, j, g, a3, ae, a4, af, ag, a5 int32
	var s, a6, a7, a8, a9, ba, bb, bc, bd, ah, be, ai, bf, bg, bh, bi int32
	var bj, bk, aj, ak, bl, bm, t, H, I, J, bn, bo, bp, bq int32
	var u, br, bs, bt int64
	_, _ = bj, bo
	al = m.G0
	k = al - 32
	m.G0 = k
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if am&8 != 0 {
		goto k
	}
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
a:
	m.G0 = k + 32
	m.StepsLeft = b
	return
k:
	x = 0
	m.StepsLeft = b - 1
	Fn672(m, 10, p, x, x, x)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
l:
	y = l0 + 48
	v = 0
	h = y
	u = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != p {
		goto n
	}
	if 33554432 <= uint64(u) {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if p != 2 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ax == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if ay != 0 {
		goto c
	}
	e = d
	q = y
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if az&4 != 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = R
	B = aE * 24
	C = R + 20
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	S = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if S&65280 == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
	goto a
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ao == 7 {
		av = *(*int32)(unsafe.Add(a, uint32(h)))
		br = int64(*(*uint32)(unsafe.Add(a, uint32(av)+24)))
		v = v + 1
		h = h + 16
		u = u + br
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 10 {
		goto u
	}
	N = h
	z = K
v:
	switch z {
	case 0:
		O = 8510066
		goto g
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	at = Fn667(m, z)
	a = m.M
	b = m.StepsLeft
	w = at
d:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	m.StepsLeft = b - 1
	Fn678(m, v+1, 8497358, k+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
u:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	z = ap
	goto v
g:
	w = O
	goto d
x:
	O = 8535465
	goto g
w:
	w = 8542427
	goto d
y:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	w = as + 16
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(k))) = 33554432
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8402301, k)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ&4 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	c = Fn4508(m, base.I32_wrap_i64(u))
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b - 1
	Fn4516(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = a1
	G = a0 * 24
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto B
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if ac == 0 {
		goto h
	}
	if ac != 10 {
		j = i
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a2 != 1 {
		j = i
		goto i
	}
	j = ad + 8
i:
	g = *(*int32)(unsafe.Add(a, uint32(i+20)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if a3 != 0 {
		goto C
	}
D:
	if g != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	bj = Fn4552(m, c, j)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
h:
	aj = 24
	i = i + aj
	G = G - aj
	goto A
p:
	e = P
	q = l0 - -64
	goto q
r:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aA != aB {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if Q&65280 == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
	goto a
t:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aF != 0 {
		goto F
	}
G:
	D = 24
	A = A + D
	B = B - D
	C = C + D
	goto s
F:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aG == 0 {
		goto c
	}
	goto G
e:
	I = l0 - -64
	J = p - 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto I
	}
	if H == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bq + 1
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ak
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	bm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bm + (n - bl)
	t = f
	H = ak
	goto e
z:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aK != aL {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aM == 0 {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&192 != 0 {
		goto f
	}
	T = 1
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO == T {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		t = d
		H = T
		goto e
	}
f:
	m.StepsLeft = b - 1
	f = Fn4508(m, base.I32_wrap_i64(u))
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn4514(m, f)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = 4
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = aR << (uint(U) % 32)
	l = aT
	r = aS + V<<(uint(U)%32)
	n = V
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto J
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if W != 10 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if aU != 1 {
		o = l
		goto j
	}
	o = X + 8
j:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aV != 0 {
		goto M
	}
	Y = F
N:
	bs = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	Z = r + 16
	aa = n + 1
O:
	ab = 16
	E = E - ab
	l = l + ab
	r = Z
	n = aa
	goto K
L:
	if W != 0 {
		o = l
		goto j
	}
	Z = r
	aa = n
	goto O
M:
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = aX
	goto N
B:
	t = c
	H = 0
	goto e
C:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
	goto D
E:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af + 1
	bt = *(*int64)(unsafe.Add(a, uint32(j)))
	ag = af * 24
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = ag + a5
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(s))) = bt
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8 & -17
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a9&64 == 0 {
		goto Q
	}
R:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb == 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
		m.StepsLeft = b - 1
		bd = Fn4486(m, g+16, bc)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = bd
	}
P:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ah
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = (ah | be) << 2
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(ai+bf)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bh+ai))) = ag
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 1
	goto h
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ba + 1
	goto R
I:
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	bo = Fn1809(m, t, bn)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	I = I + 16
	J = J - 1
	goto H
}
func Fn1815(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aH, e, C, Y, aI, Z, D, aa, aJ, r, aK, ab, ac, ad, aL int32
	var ae, s, c, f, t, aM, aN, af, ag, E, d, ah, u, aO, aP, aQ int32
	var ai, i, aj, ak, v, aR, aS, aT, aU, p, q, aV, aW, F, aX, al int32
	var G, H, I, am, an, ao, J, ap, K, aY, aZ, a0, a1, a2, a3, a4 int32
	var L, a5, a6, a7, aq, a8, a9, g, ba, N, ar, as, bb, bc, bd, w int32
	var x, O, be, bf, n, o, y, at, P, z, bg, bh, bi, j, au, av int32
	var aw, bj, bk, bl, Q, ax, ay, A, bm, bn, R, h, az, B, bo, bp int32
	var bq, aA, k, aB, aC, S, aD, br, aE, aF, aG, bs, bt, bu, bv, bw int32
	var T, bx, by, bz, U, V, W, X, bA int32
	var bB, bC, bD, bE float64
	_, _ = a6, by
	l = 0
	aH = m.G0
	e = aH - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-4) <= 4294967292 {
		goto p
	}
	D = l0 + 48
	aa = 9
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ != 7 {
		goto q
	}
	if C == 1 {
		ae = l
		goto i
	}
	r = l0 - -64
	if C != 3 {
		s = l
		c = r
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aK - 2 {
	case 0:
		ae = r
		goto i
	case 1:
		s = 1
		c = r
		goto e
	default:
	}
	ab = 3
	ac = l0 + 80
	m.StepsLeft = b - 1
	ad = Fn693(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ad == 2 {
		U = ac
		V = 2
		W = ab
		X = aa
		goto f
	}
	s = base.B2i32(ad != 0)
	c = r
e:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		goto r
	}
	if c != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aq = Fn4508(m, t)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	m.StepsLeft = b - 1
	Fn4514(m, aq)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	N = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ar = 4
	as = ba + N<<(uint(ar)%32)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bb&ar == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bc != bd {
		goto j
	}
	w = as
	x = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 4
	w = w + 16
	x = x + 1
	goto t
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn672(m, X, W, 0, V, U)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
p:
	Y = 1
	m.StepsLeft = b - 1
	Fn671(m, Y, 3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI == 0 {
		Z = 0
		U = Z
		V = Z
		W = l
		X = Y
		goto f
	}
a:
	m.StepsLeft = b
	return
q:
	U = D
	V = 6
	W = 1
	X = aa
	goto f
i:
	s = 0
	c = ae
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto d
v:
	R = af
	h = ag
	az = l
	B = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bo&4 != 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aA = bq
	k = bp
	aB = B
	aC = h + 24
y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if S == 0 {
		goto g
	}
	if S == 10 {
		goto z
	}
	aE = h
	aF = S
A:
	aG = aF & 255
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aG != bs {
		goto g
	}
	if 4 <= uint32(aG) {
		goto B
	}
C:
	if k != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	T = 4
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	by = Fn4552(m, bx, e)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	R = R - 1
	h = aC
	az = k
	B = aB
	goto w
s:
	m.StepsLeft = b - 1
	aM = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s != 0 {
		goto v
	}
	E = af
	d = ag
	ah = l
	u = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aO&4 != 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = aQ
	i = aP
	aj = u
	ak = d + 24
G:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aR - 4 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
h:
	m.StepsLeft = b - 1
	a0 = Fn4702(m, c, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
b:
	E = E - 1
	d = ak
	ah = i
	u = aj
	goto E
F:
	ai = u
	i = ah
	aj = u + 1
	ak = d + 16
	goto G
c:
	if i != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	L = 4
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a6 = Fn4552(m, a5, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
L:
	bE = *(*float64)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(bE, base.F64_convert_i32_s(a2)) != 0 {
		goto b
	}
	goto c
J:
	if v != 6 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == q {
		goto c
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if aV <= 57 {
		goto M
	}
N:
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if F != aX {
		goto b
	}
	al = 16
	G = 0
	if F == G {
		K = G
		goto m
	}
	H = p + al
	I = q + al
	am = F
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if an == ao {
		goto P
	}
	K = an - ao
m:
	if K == 0 {
		goto c
	}
	goto b
I:
	switch v - 4 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		goto h
	}
H:
	switch v - 4 {
	case 0:
	case 1:
		goto L
	default:
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS == aT {
		goto c
	}
	goto b
Q:
	bD = *(*float64)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bD, base.F64_convert_i32_s(aU)) != 0 {
		goto c
	}
	goto b
R:
	bB = *(*float64)(unsafe.Add(a, uint32(c)))
	bC = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bB, bC) != 0 {
		goto c
	}
	goto b
S:
	m.StepsLeft = b - 1
	aY = Fn4733(m, p, q)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto c
	}
	goto b
M:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if aW < 58 {
		goto S
	}
	goto N
P:
	J = 1
	ap = am - J
	if ap != 0 {
		H = H + J
		I = I + J
		am = ap
		goto O
	}
	K = G
	goto m
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a3&64 != 0 {
		L = 6
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
	L = 262
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	bn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bn + (A - bm)
	goto d
u:
	A = N + t
	goto n
j:
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	be = *(*int32)(unsafe.Add(a, uint32(O)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+16))
	n = as
	o = bf
	y = N
	at = 0
	P = be
	z = l
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		A = y
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if bg&4 != 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+16))
	j = bh
	au = z
	av = bi
	aw = o + 24
V:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bj != 0 {
		goto W
	}
	ax = n
	ay = y
X:
	n = ax
	o = aw
	y = ay
	at = j
	P = P - 1
	z = au
	goto T
U:
	j = at
	au = z + 1
	av = z
	aw = o + 16
	goto V
W:
	if j != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	Q = 4
o:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	ax = n + 16
	ay = y + 1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bk&64 != 0 {
		Q = 6
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
	Q = 262
	goto o
x:
	aA = B
	k = az
	aB = B + 1
	aC = h + 16
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	aE = aD + 8
	aF = br
	goto A
B:
	m.StepsLeft = b - 1
	bt = Fn4708(m, c, aE)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto g
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bv&64 != 0 {
		T = 6
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
	T = 262
	goto k
}
func Fn1870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = Fn4508(m, l2)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	a4 = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn4470(m, a4, 8431303, n)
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
	Fn684(m, 1)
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
	av = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn679(m, 2, 8687483, U)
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
	aY = Fn4978(m, w)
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
	Fn4930(m, p)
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
	Fn4514(m, a6)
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
func Fn1943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, A, aQ, c, aR, aS, ak, al, aT, j, aU, aV, B, aW, aX, aY int32
	var aZ, g, am, R, an, S, p, q, T, a0, a1, ao, ap, aq, C, D int32
	var a2, a3, a4, ar, U, as, V, r, s, W, a5, a6, at, au, av, E int32
	var F, a7, a8, a9, aw, X, ax, Y, t, u, Z, ba, bb, ay, az, aA int32
	var G, H, bc, bd, be, I, aB, aC, aa, v, w, ab, bf, bg, aD, aE int32
	var aF, J, K, bh, bi, bj, aG, L, bk, h, bl, bm, bn, bo, aH, ac int32
	var N, bp, bq, O, x, br, bs, bt, i, l, bu, bv, bw, bx, e, ad int32
	var by, bz, bA, bB, aI, bC, bD, bE, bF, bG, k, aJ, bH, bI, bJ, bK int32
	var P, aK, bL, bM, bN, bO, bP, bQ, bR, bS, y, ae, bT, bU, bV, af int32
	var bW, ag, bX, bY, Q, n, ah, bZ, b0, b1, b2, d, ai, b3, b4, b5 int32
	var b6, aL, b7, aM, b8, b9, aj, ca, cb, z, cc, cd, ce, o int32
	var aN, aO, aP int64
	f = l2
	A = 0
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	if l1 == A {
		goto l
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aR == 7 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8469790, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	o = A
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
l:
	ak = 46
	m.StepsLeft = b - 1
	al = Fn10588(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if aT == ak {
		goto u
	}
	j = 0
v:
	if j == 0 {
		o = A
		goto b
	}
	m.StepsLeft = b - 1
	aU = Fn1383(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == -1 {
		o = A
		goto b
	}
	B = j + 1
	if f != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aY = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	g = aY
x:
	am = 8563831
	R = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an == R {
		C = am
		D = R
		goto e
	}
	S = j + 2
	p = am
	q = an
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if T == 0 {
		goto z
	}
	if q == T {
		goto m
	}
	m.StepsLeft = b - 1
	a0 = Fn10497(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a1 = Fn10497(m, T)
	a = m.M
	b = m.StepsLeft
	if a0 == a1 {
		goto m
	}
	C = p
	D = q
e:
	m.StepsLeft = b - 1
	a2 = Fn10497(m, D)
	a = m.M
	b = m.StepsLeft
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	m.StepsLeft = b - 1
	a4 = Fn10497(m, a3)
	a = m.M
	b = m.StepsLeft
	if a2-a4 == 0 {
		L = 1
		goto f
	}
	ar = 8564116
	U = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if as == U {
		E = ar
		F = U
		goto g
	}
	V = j + 2
	r = ar
	s = as
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if W == 0 {
		goto B
	}
	if s == W {
		goto n
	}
	m.StepsLeft = b - 1
	a5 = Fn10497(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a6 = Fn10497(m, W)
	a = m.M
	b = m.StepsLeft
	if a5 == a6 {
		goto n
	}
	E = r
	F = s
g:
	m.StepsLeft = b - 1
	a7 = Fn10497(m, F)
	a = m.M
	b = m.StepsLeft
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	m.StepsLeft = b - 1
	a9 = Fn10497(m, a8)
	a = m.M
	b = m.StepsLeft
	if a7-a9 == 0 {
		L = 2
		goto f
	}
	aw = 8563807
	X = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ax == X {
		G = aw
		H = X
		goto h
	}
	Y = j + 2
	t = aw
	u = ax
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z == 0 {
		goto D
	}
	if u == Z {
		goto o
	}
	m.StepsLeft = b - 1
	ba = Fn10497(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bb = Fn10497(m, Z)
	a = m.M
	b = m.StepsLeft
	if ba == bb {
		goto o
	}
	G = t
	H = u
h:
	m.StepsLeft = b - 1
	bc = Fn10497(m, H)
	a = m.M
	b = m.StepsLeft
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	m.StepsLeft = b - 1
	be = Fn10497(m, bd)
	a = m.M
	b = m.StepsLeft
	if bc-be == 0 {
		L = 3
		goto f
	}
	I = 0
	aB = 8564092
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aC == I {
		J = aB
		K = I
		goto i
	}
	aa = j + 2
	v = aB
	w = aC
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ab == 0 {
		goto F
	}
	if w == ab {
		goto p
	}
	m.StepsLeft = b - 1
	bf = Fn10497(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bg = Fn10497(m, ab)
	a = m.M
	b = m.StepsLeft
	if bf == bg {
		goto p
	}
	J = v
	K = w
i:
	m.StepsLeft = b - 1
	bh = Fn10497(m, K)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	m.StepsLeft = b - 1
	bj = Fn10497(m, bi)
	a = m.M
	b = m.StepsLeft
	if bh-bj != 0 {
		goto G
	}
	aG = 4
H:
	L = aG
f:
	if l1 != 0 {
		goto I
	}
	h = 0
J:
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(f)
	if f != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bn = Fn4987(m, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aH = bn
L:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aH
	switch L - 1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aj != 0 {
		goto R
	}
	if f == 0 {
		goto q
	}
S:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto b
a:
	m.StepsLeft = b
	return 0
u:
	j = al
	goto v
w:
	m.StepsLeft = b - 1
	aW = Fn4928(m, 144)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	g = aW
	goto x
T:
	C = ap
	D = R
	goto e
z:
	C = p
	D = q
	goto e
m:
	ao = 1
	ap = p + ao
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aq != 0 {
		S = S + ao
		p = ap
		q = aq
		goto y
	}
	goto T
U:
	E = au
	F = U
	goto g
B:
	E = r
	F = s
	goto g
n:
	at = 1
	au = r + at
	av = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if av != 0 {
		V = V + at
		r = au
		s = av
		goto A
	}
	goto U
V:
	G = az
	H = X
	goto h
D:
	G = t
	H = u
	goto h
o:
	ay = 1
	az = t + ay
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aA != 0 {
		Y = Y + ay
		t = az
		u = aA
		goto C
	}
	goto V
W:
	J = aE
	K = I
	goto i
F:
	J = v
	K = w
	goto i
p:
	aD = 1
	aE = v + aD
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aF != 0 {
		aa = aa + aD
		v = aE
		w = aF
		goto E
	}
	goto W
G:
	aG = I
	goto H
I:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = bk
	goto J
K:
	m.StepsLeft = b - 1
	bl = Fn5009(m, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aH = bl
	goto L
r:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	cd = Fn1382(m, 9387876, g, f, 1, cc)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	o = cd
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	goto r
s:
	if f != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	b1 = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d = b1
Y:
	if n != 0 {
		goto Z
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 644
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 645
	*(*int32)(unsafe.Add(a, uint32(d))) = 646
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(f)
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	z = d
	goto c
k:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	Q = aK
	n = ag
	ah = bX | bY<<1&2
	goto s
t:
	ag = 0
	goto k
aa:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 638
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 639
	*(*int32)(unsafe.Add(a, uint32(e))) = 640
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = aO
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(f)
	z = e
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if h != 0 {
		goto ab
	}
ac:
	if f != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	bR = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	y = bR
ae:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ae != 0 {
		goto af
	}
	af = 0
	m.StepsLeft = b - 1
	Fn1952(m, y, af, af, af, f)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto r
	}
	goto Q
O:
	if h == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1944(m, h, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1945(m, h, c+28)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1951(m, h, c+19, 8393938, 7)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1951(m, h, c+18, 8404602, 19)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aK) <= 3 {
		goto ai
	}
	if P != 0 {
		ag = P
		goto k
	}
	m.StepsLeft = b - 1
	bM = Fn4987(m, 8761897)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	ag = bM
	goto k
N:
	if f != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	bF = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	k = bF
ak:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 641
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 642
	*(*int32)(unsafe.Add(a, uint32(k))) = 643
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = aN
	z = k
	goto c
M:
	N = 0
	if h == N {
		i = N
		l = ac
		goto d
	}
	m.StepsLeft = b - 1
	Fn1944(m, h, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1945(m, h, c+28)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(x) <= 3 {
		goto al
	}
	if O != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	bs = Fn4987(m, 8761897)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	i = bs
	l = x
d:
	if f != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bw = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = bw
ao:
	if i == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 638
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 639
	*(*int32)(unsafe.Add(a, uint32(e))) = 640
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	bA = Fn4988(m, i, ad)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aI = bA
aq:
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aI
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	z = e
	goto c
al:
	if O == 0 {
		i = N
		l = x
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, O)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	i = N
	l = x
	goto d
am:
	i = O
	l = x
	goto d
an:
	m.StepsLeft = b - 1
	bu = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = bu
	goto ao
ap:
	m.StepsLeft = b - 1
	by = Fn4989(m, i, ad)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aI = by
	goto aq
aj:
	m.StepsLeft = b - 1
	bD = Fn4928(m, 28)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	k = bD
	goto ak
ah:
	aJ = 0
	Q = aJ
	n = ac
	ah = aJ
	goto s
ai:
	if P == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4930(m, P)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto t
ab:
	m.StepsLeft = b - 1
	Fn1944(m, h, c+28, c+24)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	bP = Fn4928(m, 44)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	y = bP
	goto ae
af:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1952(m, y, ae, bT, 1, f)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, ae)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ag
X:
	m.StepsLeft = b - 1
	bZ = Fn4928(m, 48)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d = bZ
	goto Y
ar:
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	if f != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto j
Z:
	if uint32(Q) < 4 {
		goto ar
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 644
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 645
	*(*int32)(unsafe.Add(a, uint32(d))) = 646
	if f != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	b5 = Fn4988(m, n, ai)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aL = b5
au:
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	z = d
	goto c
at:
	m.StepsLeft = b - 1
	b3 = Fn4989(m, n, ai)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aL = b3
	goto au
as:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto j
q:
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	o = 0
	goto b
av:
	m.StepsLeft = b - 1
	Fn4930(m, aj)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto q
R:
	if f == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn10608(m, aj)
	a = m.M
	b = m.StepsLeft
	goto S
}
func Fn1954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var F, au, av, bh, bi, bj, bk, bl, bm, bn, G, H, I, J, K, L int32
	var N, s, t, u, v, w, x, y, k, p, z, l, q, n, A, r int32
	var aw, ax, ay, bo, bp, O, B, az, bq, br, bs, aA, aB, aC, aD, aE int32
	var aF, aG, ah, ai, aj, P, ak, al, Q, aH, c, d, e, g, f, h int32
	var i, am, bt, bu, bv, j, bw, bx, by, aI, an, bz, bA, bB, aJ, aK int32
	var aL, R, S, C, ao, bC, aM, bD, aN, aO, bE, bF, bG, bH, aP, ap int32
	var bI, bJ, bK, D, T, U, aq, aQ, aR, aS, bL, bM, bN, aT, ar, bO int32
	var bP, bQ, o, E, V, bR, bS, bT, as, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, at, a9, ba, bb, bc, bd, be, bf int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, bg int32
	F = 0
	if base.B2i32(l1 == F)|base.B2i32(l2 == F) == F {
		goto p
	}
	bg = F
q:
	m.StepsLeft = b
	return bg
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = au & 1
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	bi = *(*int32)(unsafe.Add(a, uint32(l3)))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = bi
	H = bh
	I = bl
	J = bm
	K = bk
	L = bj
	N = bn
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = G
	t = H
	u = I
	v = J
	w = K
	x = L
	y = N
	k = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = s
	z = v
	l = t
	q = w
	n = y
	A = u
	r = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 0 {
		ah = s
		ai = t
		aj = u
		P = v
		ak = w
		al = x
		Q = y
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 0
	if base.B2i32(ax == ay)|base.B2i32(r == ay) != 0 {
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(n+aw))))
	if bo != bp {
		goto s
	}
	O = n + 1
	if uint32(O) < uint32(ax) {
		goto t
	}
	if uint32(l) < uint32(O) {
		Z = p
		aa = z
		ab = l
		ac = q
		ad = n
		ae = A
		af = r
		ag = 2
		goto a
	}
	B = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = p + B
	if B != O {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aA = 0
	aB = az
	aC = aA
	aD = l + (n ^ -1)
	aE = bs
	aF = aA
w:
	aG = 1
	p = aB
	z = aC
	l = aD
	q = q + aG
	n = aF
	A = aE
	r = r - aG
	goto r
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	bg = ag
	goto q
b:
	Z = W
	aa = g
	ab = X
	ac = f
	ad = i
	ae = Y
	af = h
	ag = 2
	goto a
x:
	Z = be
	aa = g
	ab = 0
	ac = f
	ad = i
	ae = bf
	af = h
	ag = 2
	goto a
h:
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	at = 1
	a9 = e - at
	ba = d - at
	bb = c + at
	if am == 0 {
		goto z
	}
	bc = 1
	bd = 0
	G = bb
	H = ba
	I = a9
	J = bd
	K = f + bc
	L = h - bc
	N = bd
	goto c
i:
	am = base.B2i32(uint32(i) <= uint32(g))
	if am == 0 {
		goto A
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = bv
B:
	if base.B2i32(j != 32)&base.B2i32(j != 9)|(k|av) == 0 {
		goto C
	}
	if au&2 != 0 {
		goto D
	}
E:
	if base.B2i32(64 < uint32(j-62))&base.B2i32(28 <= uint32(j-33)) != 0 {
		goto j
	}
	if 1 < uint32(e) {
		D = c
		T = d
		U = e
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bF == 0 {
		D = c
		T = d
		U = e
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bG+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	bH = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	aP = c + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap != 0 {
		goto F
	}
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = ap + aP
	T = d + (bJ ^ -1)
	U = bK
k:
	if T == 0 {
		be = D
		bf = U
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(j)
	aq = 1
	aQ = U - aq
	aR = T - aq
	aS = D + aq
	if uint32(i) <= uint32(g) {
		aZ = aS
		a0 = aR
		a1 = aQ
		a2 = k
		goto l
	}
	a5 = aS
	a6 = aR
	a7 = aQ
	a8 = k
H:
	s = a5
	t = a6
	u = a7
	v = g + 1
	w = f
	x = h
	y = i
	k = a8
	goto d
f:
	if base.B2i32(uint32(P) < uint32(Q))|al != 0 {
		c = ah
		d = ai
		e = aj
		g = P
		f = ak
		h = al
		i = Q
		goto i
	}
	aH = 0
	Z = ah
	aa = P
	ab = ai
	ac = ak
	ad = Q
	ae = aj
	af = aH
	ag = aH
	goto a
I:
	ah = p
	ai = l
	aj = A
	P = z
	ak = q
	al = r
	Q = n
	goto f
g:
	goto I
s:
	c = p
	d = l
	e = A
	g = z
	f = q
	h = r
	i = n
	goto i
t:
	aB = p
	aC = z
	aD = l
	aE = A
	aF = O
	goto w
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+B))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(br)
	B = B + 1
	goto u
e:
	goto y
A:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt+g))))
	j = bu
	goto B
C:
	if 1 < uint32(e) {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bw == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bx+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	by = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(by)
	aI = c + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an != 0 {
		goto J
	}
K:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = an + aI
	H = d + (bA ^ -1)
	I = bB
	J = g
	K = f
	L = h
	N = i
	goto c
m:
	if d == 0 {
		be = c
		bf = e
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aJ == 0 {
		goto e
	}
	aK = 1
	aL = 0
	R = aL
	S = aL
	C = aK
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h-aK != S {
		goto M
	}
N:
	if C != 0 {
		s = c
		t = d
		u = e
		v = g
		w = f
		x = h
		y = i
		k = C
		goto d
	}
	goto e
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aI, bz, an)
	goto K
n:
	R = aN
	S = S + 1
	C = aO
	goto L
O:
	if base.B2i32(ao != 32)&base.B2i32(ao != 9)|R != 0 {
		goto e
	}
	aN = 0
	aO = C + 1
	goto n
M:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+S))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(aJ+R))))
	if ao != bC {
		goto O
	}
	aM = R + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aM) < uint32(bD) {
		aN = aM
		aO = C
		goto n
	}
	goto N
l:
	a3 = 1
	a4 = 0
	s = aZ
	t = a0
	u = a1
	v = a4
	w = f + a3
	x = h - a3
	y = a4
	k = a2
	goto d
j:
	if 3 < uint32(e) {
		o = c
		E = d
		V = e
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bL == 0 {
		o = c
		E = d
		V = e
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bM+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	bN = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bN)
	aT = c + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar != 0 {
		goto P
	}
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = ar + aT
	E = d + (bP ^ -1)
	V = bQ
o:
	if uint32(E) < 3 {
		W = o
		X = E
		Y = V
		goto b
	}
	bR = 61
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4))+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bT)
	as = 3
	aU = V - as
	aV = E - as
	aW = o + as
	aX = 0
	aY = k - base.B2i32(k != aX)
	if am == aX {
		a5 = aW
		a6 = aV
		a7 = aU
		a8 = aY
		goto H
	}
	aZ = aW
	a0 = aV
	a1 = aU
	a2 = aY
	goto l
D:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bE) <= uint32(e) {
		goto j
	}
	goto E
F:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aP, bI, ap)
	goto G
P:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aT, bO, ar)
	goto Q
z:
	G = bb
	H = ba
	I = a9
	J = g + 1
	K = f
	L = h
	N = i
	goto c
}
func Fn2247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2246(m, l0)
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
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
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
	z = Fn2241(m, l0, W, l2)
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
	a7 = Fn2242(m, l0, W, z)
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
	Fn2246(m, l0)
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
	Fn2214(m, ba, 9406752)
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
	C = *(*int32)(unsafe.Add(a, _consts[20]))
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
	aY = Fn2254(m, l0, d+1, l2)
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
	ay = Fn2255(m, l0, K, l2)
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
	l = Fn2251(m, l0, D, l2)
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
	aE = 9406752
	aF = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn2246(m, l0)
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
	E = Fn2252(m, l0, c, l2)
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
	au = Fn2253(m, l0, d)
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
	as = Fn2255(m, l0, J, l2)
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
	H = Fn2239(m, l0, d, l2)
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
	am = Fn2254(m, l0, H, l2)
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
	ah = Fn2253(m, l0, l2)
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
	Fn2248(m, l0, l2)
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
	r = Fn2236(m, h, x, e)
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
	Fn2233(m, h, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn2236(m, h, r+1, e)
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
	Fn2233(m, h, k+P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn2236(m, h, s+P, e)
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
	Fn2233(m, h, k+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aN = Fn2236(m, h, t+1, e)
	a = m.M
	b = m.StepsLeft
	if aN != e {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn2233(m, h, k+3)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, 9406752, aP)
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
	A = Fn2245(m, l0, l1, l2)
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
	bf = Fn2242(m, l0, l1, A)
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
	bh = Fn2243(m, l0, A, l2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	B = bh
	goto h
}
func Fn2559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, c, h, l, g, S, e, T, n, aM, U, V, aN, aO, W, aP int32
	var aQ, B, aR, aS, w, q, d, X, o, C, Y, aT, aU, D, aV, aW int32
	var Z, aX, aY, aZ, a0, aa, ab, ac, a1, ad, x, ae, a2, f, a3, af int32
	var E, r, y, ag, ah, a4, ai, a5, a6, j, s, a7, F, k, aj, i int32
	var z, a8, a9, ak, al, am, ba, bb, t, bc, bd, be, an, bf, bg, bh int32
	var ao, bi, G, H, ap, aq, ar, I, as, bj, bk, bl, J, bm, bn, bo int32
	var at, bp, K, au, bq, br, bs, A, bt, bu, bv, av, bw, aw, bx, by int32
	var bz, ax, bA, bB, ay, u, p, bC, az, aA, bD, aB, aC, bE, aD, aE int32
	var bF, bG, aF, aG, v, L, N, bH, bI, aH, bJ, aI, bK, bL, aJ, O int32
	var aK, P, Q, bM, R int32
	var bN, bO int64
	_, _ = aM, bt
	aL = m.G0
	c = aL - 16416
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = c + 16384
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = l1
	h = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = c
	l = c
	g = c
	S = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) < uint32(h) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = l3
	X = g + (l-g)&-4
	o = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(X) {
		goto v
	}
w:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aZ)
	if uint32(o) < uint32(X) {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	br = Fn2560(m, g, (bq-g)>>2, c+16388)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	A = br
h:
	if g == c {
		R = A
		goto i
	}
	m.StepsLeft = b - 1
	bt = Fn2325(m, g)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	R = A
i:
	m.G0 = c + 16416
	m.StepsLeft = b
	return R
y:
	R = 2
	goto i
z:
	m.StepsLeft = b - 1
	bv = Fn2549(m, d)
	a = m.M
	b = m.StepsLeft
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+2)))
	if av != 0 {
		goto A
	}
	aw = 2
B:
	switch aw&255&255 - 3 {
	case 0:
		P = l
		Q = g
		goto j
	case 1:
		goto C
	default:
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if uint32(l) < uint32(bJ) {
		goto D
	}
	m.StepsLeft = b - 1
	aI = Fn2558(m, g, c, c+16408, c+16404, 1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aI == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	aJ = aI
	O = bL
E:
	aK = O + 4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = aK
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	P = aK
	Q = aJ
j:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	l = P
	g = Q
	S = bM
	goto t
u:
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	T = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = T & 255
	if 0 <= T {
		goto F
	}
	if n&224 == 192 {
		goto G
	}
	if n&240 == 224 {
		goto H
	}
	if n&248 == 240 {
		goto I
	}
	w = e + 1
g:
	q = w
	d = 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = q
	if uint32(d) <= 1114111 {
		goto z
	}
	A = 12
	goto h
F:
	aM = base.B2i32(h-e <= 0)
	if h-e <= 0 {
		goto J
	}
	U = e + 1
K:
	if h-e <= 0 {
		goto L
	}
	V = n
M:
	q = U
	d = V
	goto d
J:
	U = h
	goto K
L:
	V = 2097151
	goto M
G:
	if h-e < 2 {
		w = h
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	q = e + 2
	d = n<<6&1984 | aN&127
	goto d
H:
	if h-e < 3 {
		w = h
		goto g
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	W = 127
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	q = e + 3
	d = aO&W | (n<<12&61440 | aP&W<<6)
	goto d
I:
	if h-e < 4 {
		w = h
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	B = 127
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	q = e + 4
	d = aQ&B | (n<<18&1835008 | aR&B<<12 | aS&B<<6)
	goto d
v:
	C = o + 4
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	aT = Fn2549(m, Y)
	a = m.M
	b = m.StepsLeft
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	D = aU << 3
	if D+10173136 != 10173136 {
		goto N
	}
	if 11171 < uint32(Y-44032) {
		o = C
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if aY&36 == 0 {
		o = C
		goto f
	}
l:
	goto w
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[29]))))
	if aV&aW != 0 {
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[30]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if uint32(Z) < uint32(aX) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	o = C
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	aa = 2
	ab = c + 16388
	ac = 0
	a1 = m.G0
	ad = 16
	x = a1 - ad
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 823
	ae = x + 12
	a2 = m.G0
	f = a2 - ad
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	E = ac
	r = af
	y = g
	ag = ac
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ai = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ag, f+4, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ai != 0 {
		goto P
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar
	K = 2
n:
	au = 16
	m.G0 = f + au
	m.G0 = x + au
	A = K
	goto h
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 0
	r = j
	y = bp
	goto m
R:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I == 0 {
		J = r
		goto o
	}
	as = r - 8
	if I == as {
		J = r
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32, int32, int32))(m, I, as, r)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = bl
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	bn = Fn2548(m, l0, bm, ab)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at
	K = bn
	goto n
O:
	if uint32(g+(a0-g)>>(uint(aa)%32)<<(uint(aa)%32)) <= uint32(y) {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y + 4
	E = 1
	ag = ah
	goto m
a:
	m.StepsLeft = b
	return 0
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = a6
	s = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(j) {
		goto Q
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if a7 != 0 {
		goto S
	}
	F = j - 8
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj == 0 {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32))(m, aj, F, j+8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if bc == 2097151 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32((t-k)>>3) < uint32(bd) {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	an = Fn2548(m, l0, be, ab)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if an != 0 {
		K = an
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	G = k
	H = k + (s - ao)
r:
	ap = G + 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	j = ap
	s = H
	goto p
S:
	G = j
	H = s
	goto r
T:
	i = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(k) < uint32(i)) {
		al = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
		am = al + 8
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
		j = am
		goto p
	}
	z = i - 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if uint32(a8) <= uint32(a9) {
		i = z
		goto s
	}
	bN = *(*int64)(unsafe.Add(a, uint32(i)))
	bO = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bO
	*(*int64)(unsafe.Add(a, uint32(z))) = bN
	if uint32(i) < uint32(F) {
		goto U
	}
	ak = z
V:
	i = ak
	goto s
U:
	ak = i + 8
	goto V
q:
	G = t
	H = s
	goto r
k:
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = v
	P = v
	Q = aG
	goto j
C:
	if 1114110 < uint32(d) {
		u = 9572512
		goto e
	}
	if uint32(d) <= 210041 {
		goto X
	}
	if uint32(d) < 917505 {
		goto b
	}
	if uint32(d) <= 983040 {
		goto Y
	}
	if uint32(d) < 1048573 {
		goto b
	}
	ay = 9572736
	if uint32(d) < 1048577 {
		u = ay
		goto e
	}
	if uint32(d) < 1114109 {
		goto b
	}
	if d != 1114110 {
		u = ay
		goto e
	}
b:
	u = 9572512
e:
	p = u
c:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	az = bC << 2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[31]))))
	if aA != 0 {
		goto Z
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = aB
	aC = aB
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if uint32(bE) < uint32(l+aD<<2) {
		goto ab
	}
	aF = l
	aG = g
ac:
	v = aF
	L = 0
	N = aC
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if uint32(bH) <= uint32(L) {
		goto W
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	aH = 4
	v = v + aH
	L = L + 1
	N = N + aH
	goto ad
A:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[33]))))
	aw = bw
	goto B
X:
	if uint32(d) <= 83526 {
		goto ae
	}
	if uint32(d) < 90368 {
		goto b
	}
	if uint32(d) <= 101874 {
		goto af
	}
	if uint32(d) < 110576 {
		goto b
	}
	ax = 2
	bA = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ax)%32))+uint32(_consts[34])))
	p = bA<<(uint(ax)%32) + 9572512
	goto c
ae:
	if uint32(d) <= 57344 {
		goto ag
	}
	if uint32(d) < 63743 {
		goto b
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[35]))))
	p = by<<2 + 9572512
	goto c
ag:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[36]))))
	p = bx<<2 + 9572512
	goto c
af:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[37]))))
	p = bz<<2 + 9572512
	goto c
Y:
	if uint32(d) <= 917999 {
		goto ah
	}
	if d != 983040 {
		goto b
	}
	u = 9572736
	goto e
ah:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[38]))))
	p = bB<<2 + 9572512
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = aA
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(az)+uint32(_consts[39]))))
	aC = bD<<2 + 10257936
	goto aa
ab:
	m.StepsLeft = b - 1
	aE = Fn2558(m, g, c, c+16408, c+16404, aD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aE == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	aF = bG
	aG = aE
	goto ac
D:
	aJ = g
	O = l
	goto E
}
func Fn3266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, f, t, g, u, v, h, w, x, y, z, i, A int32
	var B, C, D, E, F, d, G, H, I, j, J, k, K, L, N, O int32
	var P, l, Q, R, S, T, U int32
	var c, n, e, o float64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch p {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	case 5:
		goto n
	case 9:
		goto o
	}
	m.StepsLeft = b - 1
	Fn3718(m, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 1
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 4
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return 4
d:
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	m.StepsLeft = b
	return 4
c:
	m.StepsLeft = b - 1
	Fn4565(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if K&64 == 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn3261(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&64 != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = P - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	switch l {
	case 0:
		goto c
	case 1:
		goto d
	default:
		goto b
	}
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if C&64 == 0 {
		goto r
	}
s:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto t
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto u
	}
	d = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(d)) == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&64 != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = I - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	switch j {
	case 0:
		goto c
	case 1:
		goto f
	default:
		goto b
	}
g:
	if h&64 == 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&64 != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	switch i {
	case 0:
		goto c
	case 1:
		goto h
	default:
		goto b
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = v
	goto g
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&64 == 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn3263(m, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&64 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	switch g {
	case 0:
		goto c
	case 1:
		goto i
	default:
		goto b
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	goto A
a:
	m.StepsLeft = b
	return 0
i:
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	if u == 0 {
		h = f
		goto g
	}
	goto b
x:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	goto y
h:
	A = *(*int32)(unsafe.Add(a, _consts[17]))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	m.StepsLeft = b
	return 6
r:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + 1
	goto s
t:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	goto e
u:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), n)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto B
	}
	o = e
C:
	d = base.I32_trunc_sat_f64_u(o)
	goto e
B:
	o = base.F64_add(base.F64_ceil(e), n)
	goto C
v:
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto w
f:
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	if J != 0 {
		goto D
	}
	k = 4
E:
	m.StepsLeft = b
	return k
D:
	k = 1
	goto E
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
	goto q
}
func Fn3636(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn4983(m, d, 1, F, 24)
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
	aQ = Fn4671(m, l)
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
	aV = Fn4671(m, k)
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
	j = Fn4978(m, aa&-8+24)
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
	Fn4930(m, e)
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
	Fn4930(m, u)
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
	Fn4646(m, bj)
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
	Fn4646(m, bo)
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
	Fn4930(m, q)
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
	i = Fn4978(m, L&-8+24)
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
	Fn4930(m, d)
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
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, c, R, S, T, h, U, t, V, u, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, i, ah, ai, aj, ak, j, k, al, am, l int32
	var v, an, ao, ap, aq, ar, as, w, at, au, av, x, aw, y, ax, ay int32
	var az, z, n, aA, o, aB, aC, d, A, aD, aE, aF, aG, B, aH, aI int32
	var aJ, C, aK, g, aL, D, f, aM, aN, E, F, aO, p, aP, G, aQ int32
	var H, aR, aS, aT, aU, aV, aW, aX, aY, e, q, aZ, a0, a1, I, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, J int32
	var bi, bj, r, bk, K, bl, L, bm, bn, bo, bp, bq, s, br, N, bs int32
	var O, bt, bu, bv, bw int32
	_, _, _, _, _ = aY, a3, a5, a9, bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3720(m, l0+P, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	if S != 0 {
		goto m
	}
	switch c + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ag != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if ah != 62 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	if ai != 1 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	if aj != 1720 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + am
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if v&65280 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
f:
	m.StepsLeft = b - 1
	Fn159(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if br == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bs - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
g:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bv + 28
a:
	m.StepsLeft = b
	return 0
d:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bw
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if U == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4646(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	if uint32(c-1) <= 4294967293 {
		goto p
	}
q:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto d
p:
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto q
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 2
	goto b
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 3
	goto b
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 0 {
		goto r
	}
	w = 0
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = av + 3
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = aw & 776
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ay != 1 {
		goto t
	}
	z = x
u:
	n = z << 4
	aA = *(*int32)(unsafe.Add(a, _consts[41]))
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(aA-o) < uint32(n) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = o + n
	d = o
	A = y | 1114112
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aD&16 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aF = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	B = aF
y:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = B
	aH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aI != 0 {
		goto z
	}
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C != 0 {
		f = C
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	g = Fn4978(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if D == 0 {
		f = g
		goto i
	}
	base.MemoryFill(m, g, int32(0), D)
	f = g
i:
	if f&1 != 0 {
		goto B
	}
	E = f
C:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	F = *(*int32)(unsafe.Add(a, _consts[40]))
	if F == 1720 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV | 131072
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aX&4 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = d
e:
	m.StepsLeft = b - 1
	Fn159(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[17]))
	if bh == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	if bi != 149 {
		goto F
	}
G:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bk == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bl - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
j:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bo&6 == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bp)+8)) = 0
	goto d
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + as
	goto s
t:
	az = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = az + x
	goto u
v:
	m.StepsLeft = b - 1
	aB = Fn3225(m, n)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	A = y | 1376256
	goto w
x:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = aE
	goto y
z:
	m.StepsLeft = b - 1
	Fn3222(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
B:
	aM = *(*int32)(unsafe.Add(a, _consts[44]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+f)))
	E = aN
	goto C
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aP == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
k:
	aT = *(*int32)(unsafe.Add(a, _consts[43]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.StepsLeft = b
	return aU | 1
E:
	aY = 12716200
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[42])) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, _consts[41])) = a0
	*(*int32)(unsafe.Add(a, _consts[45])) = q
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = a1 - e
	if I == 16384 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[46]))
	if 31 < uint32(a7) {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[47]))
	if I == a8 {
		a9 = 12717308
		ba = *(*int32)(unsafe.Add(a, _consts[48]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = ba
		*(*int32)(unsafe.Add(a, _consts[48])) = e
		bb = 12717312
		bc = *(*int32)(unsafe.Add(a, _consts[46]))
		*(*int32)(unsafe.Add(a, _consts[46])) = bc + 1
		goto e
	}
l:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
H:
	a2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if 31 < uint32(a2) {
		goto l
	}
	a3 = 12717316
	a4 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	*(*int32)(unsafe.Add(a, _consts[50])) = e
	a5 = 12717320
	a6 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = a6 + 1
	goto e
F:
	*(*int32)(unsafe.Add(a, _consts[51])) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12716576
	goto G
}
func Fn4009(m *base.Module, l0 int32, l1 int32) int32 {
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
		ai = 8510066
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
	bG = Fn667(m, z)
	a = m.M
	b = m.StepsLeft
	o = bG
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8497988, l)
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
	Fn4646(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
f:
	bP = *(*int32)(unsafe.Add(a, _consts[17]))
	if bP != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if bQ != 1 {
		e = am
		goto b
	}
	B = am
g:
	m.StepsLeft = b - 1
	bR = Fn3293(m, l0, B)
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
	bt = Fn3746(m, d, 1, l1, l0)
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
	Fn4646(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
h:
	bA = *(*int32)(unsafe.Add(a, _consts[17]))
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
	f = Fn4954(m)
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
	K = Fn4533(m, h)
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
	aB = Fn4529(m, r, 0)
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
	Fn4646(m, aH)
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
	aM = Fn4378(m, t)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn4646(m, aU)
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
	g = Fn4954(m)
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
	a4 = Fn4533(m, V)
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
	bk = Fn4529(m, W, 0)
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
	Fn4646(m, bq)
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
	Fn4646(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
n:
	bi = *(*int32)(unsafe.Add(a, _consts[17]))
	if bi != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if bj == 1 {
		B = Z
		goto g
	}
	e = Z
	goto b
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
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
	ai = 8535465
	goto e
w:
	o = 8542427
	goto d
y:
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	o = bF + 16
	goto d
}
func Fn4027(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, g, c, d, ax, s, ay, t, az, aA, E, F, G, aB, aC, u int32
	var H, aD, aE, I, aF, aG, aH, J, K, h, aI, v, n, i, aJ, aK int32
	var L, aL, aM, N, w, O, aN, P, j, Q, R, S, T, U, V, W int32
	var X, Y, aO, aP, Z, x, aa, ab, y, aQ, aR, ac, aS, z, aT, o int32
	var aU, aV, ad, aW, ae, aX, af, aY, aZ, a0, a1, k, A, a2, p, a3 int32
	var a4, ag, a5, ah, a6, ai, a7, a8, a9, ba, bb, bc, aj, bd, be, bf int32
	var q, ak, l, al, bg, am, bh, an, bi, bj, ao, B, bk, bl, bm, e int32
	var C, bn, bo, bp, ap, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, f, bE, aq, bF, ar, bG, as, bH, at, au, bI, bJ, D int32
	var bK, av, r int32
	var bL int64
	_, _, _, _, _ = bm, br, bt, bx, bz
	aw = m.G0
	g = aw - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay != 0 {
		goto m
	}
	t = 536870912
n:
	if s&(t|2048) == 0 {
		goto g
	}
	if s&2048 != 0 {
		goto o
	}
	E = s
p:
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	G = 0
	if F|base.B2i32(E&t == G) == G {
		goto q
	}
	u = F
r:
	if u == 0 {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H&6 != 0 {
		goto s
	}
	I = H
t:
	if I&255 != 0 {
		q = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	q = g
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ak != 0 {
		goto u
	}
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B&134479872 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = c
c:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bC != 0 {
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bD == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = bE - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ar == 26 {
		goto y
	}
	at = f
	au = ar
z:
	if au&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, at)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
b:
	bJ = *(*int32)(unsafe.Add(a, _consts[17]))
	if bJ != 0 {
		goto A
	}
	r = l1 + 28
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return r
g:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aF == 2 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[43])) = c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 != 0 {
		goto C
	}
	k = g
D:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	if a2&260 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if p == 0 {
		goto e
	}
	if p&1 != 0 {
		goto E
	}
	ag = p
F:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a5 == 1 {
		goto G
	}
	ah = 12620864
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = ag + a6<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a7 == 3 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn142(m, c, ai)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, c, k)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[53]))
	if bb == c {
		goto I
	}
J:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if be == 1 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, _consts[43])) = l0
	q = k
	goto h
m:
	t = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn3247(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
		E = aA
		goto p
	}
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn3249(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[17]))
	u = aC
	goto r
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	I = aE
	goto t
B:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aG != 0 {
		goto M
	}
	J = 0
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	K = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aI) < uint32(h) {
		goto O
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aP&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + h*28
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(h) < uint32(Z) {
		goto P
	}
Q:
	y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if y&1 != 0 {
		goto R
	}
	ac = y
S:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int32)(unsafe.Add(a, _consts[43])) = c
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if aT&260 != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if o == 0 {
		goto f
	}
	if o&1 != 0 {
		goto T
	}
	ad = o
U:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aW == 1 {
		goto V
	}
	ae = 12620864
W:
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ad + aX<<2
	aY = *(*int32)(unsafe.Add(a, uint32(af)))
	if aY == 3 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn142(m, c, af)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	r = aS | 1
	goto d
M:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + aH
	goto N
O:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if aJ&1 == 0 {
		goto X
	}
Y:
	L = v << 4
	aL = *(*int32)(unsafe.Add(a, uint32(n)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+60))
	N = aL + aM
	if i == N {
		goto Z
	}
	j = c + L
	Q = 0
	R = i - v
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = j + (N-i)<<4
	T = 40
	U = j + T
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(S+T))) = V
	W = 32
	bL = *(*int64)(unsafe.Add(a, uint32(j+W)))
	*(*int64)(unsafe.Add(a, uint32(S+W))) = bL
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	X = Q | V
	Y = R + 1
	if Y != 0 {
		j = j - 16
		Q = X
		R = Y
		goto aa
	}
	if X&65280 == 0 {
		goto j
	}
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO | 524288
j:
	goto i
X:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + i*28
	goto Y
Z:
	w = c + L + 41
	O = i - v
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aN != 0 {
		goto ab
	}
	P = O + 1
	if P != 0 {
		w = w - 16
		O = P
		goto ac
	}
	goto j
P:
	x = h<<4 + c + 56
	aa = h - Z
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	ab = aa + 1
	if ab != 0 {
		x = x + 16
		aa = ab
		goto ad
	}
	goto Q
R:
	aQ = *(*int32)(unsafe.Add(a, _consts[44]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+y)))
	ac = aR
	goto S
T:
	aU = *(*int32)(unsafe.Add(a, _consts[44]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+o)))
	ad = aV
	goto U
V:
	ae = 12620868
	goto W
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + a1
	goto D
E:
	a3 = *(*int32)(unsafe.Add(a, _consts[44]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+p)))
	ag = a4
	goto F
G:
	ah = 12620868
	goto H
I:
	bc = *(*int32)(unsafe.Add(a, _consts[17]))
	if bc != 0 {
		goto ae
	}
	aj = k
af:
	m.StepsLeft = b - 1
	Fn146(m, c, aj)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto J
ae:
	aj = 0
	goto af
K:
	m.StepsLeft = b - 1
	Fn3279(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto L
u:
	l = c + 48
	al = ak
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if bg == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bh - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
k:
	ao = al - 1
	if ao != 0 {
		l = l + 16
		al = ao
		goto ag
	}
	goto v
w:
	if B&134217728 != 0 {
		goto ah
	}
ai:
	if B&262144 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = c
	goto c
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3287(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto ai
aj:
	bm = 12716200
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, _consts[42])) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, _consts[41])) = bo
	*(*int32)(unsafe.Add(a, _consts[45])) = C
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = bp - e
	if ap == 16384 {
		goto ak
	}
	bv = *(*int32)(unsafe.Add(a, _consts[46]))
	if 31 < uint32(bv) {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, _consts[47]))
	if ap == bw {
		bx = 12717308
		by = *(*int32)(unsafe.Add(a, _consts[48]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = by
		*(*int32)(unsafe.Add(a, _consts[48])) = e
		bz = 12717312
		bA = *(*int32)(unsafe.Add(a, _consts[46]))
		*(*int32)(unsafe.Add(a, _consts[46])) = bA + 1
		goto c
	}
l:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
ak:
	bq = *(*int32)(unsafe.Add(a, _consts[49]))
	if 31 < uint32(bq) {
		goto l
	}
	br = 12717316
	bs = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bs
	*(*int32)(unsafe.Add(a, _consts[50])) = e
	bt = 12717320
	bu = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = bu + 1
	goto c
x:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
y:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if bG&2 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = as
	au = bH
	goto z
A:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if bK == 149 {
		r = D
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = D
	av = 12716576
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	r = av
	goto d
}
func Fn5016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, a5, c, a6, i, Y, j, a7, k, a8, a9, Z, ba, aa, ab, ac int32
	var bb, l, ad, n, bc, o, bd, be, ae, bf, af, ag, ah, bg, p, ai int32
	var q, bh, r, bi, bj, aj, bk, ak, al, am, an, bl, bm, bn, bo, bp int32
	var ao, s, ap, d, t, aq, ar, bq, u, br, bs, e, as, v, at, au int32
	var bt, w, f, x, av, y, bu, z, bv, bw, aw, bx, ax, ay, az, by int32
	var A, bz, B, bA, C, bB, bC, bD, aA, D, bE, bF, E, aB, aC, bG int32
	var bH, F, aD, G, bI, H, bJ, bK, aE, bL, aF, aG, aH, aI, bM, bN int32
	var bO, I, bP, J, bQ, K, bR, bS, bT, L, aJ, bU, bV, aK, bW, aL int32
	var bX, aM, g, N, aN, O, bY, P, bZ, b0, aO, b1, aP, aQ, aR, aS int32
	var b2, Q, aT, R, b3, S, b4, b5, aU, b6, aV, aW, aX, b7, b8, b9 int32
	var aY, h, T, aZ, U, ca, V, cb, cc, a0, cd, a1, a2, a3, a4, ce int32
	var W int32
	var cf float64
	_, _, _, _, _, _, _, _, _, _ = a8, bd, bi, bv, bB, bJ, bR, bZ, b4, cb
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if uint32(X) <= 6 {
		goto d
	}
	aK = -1
	if X != 8 {
		W = aK
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+19)))
	if bX&16 == 0 {
		W = aK
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	g = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		goto e
	}
	P = g
f:
	m.StepsLeft = b - 1
	bZ = Fn5011(m, l0, P, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = P
	aQ = aO
	aR = b1
g:
	if g != 0 {
		goto h
	}
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = aP
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = aT + 2
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(b3) {
		aV = Q
		aW = R
		aX = aT
		goto k
	}
	S = R
l:
	m.StepsLeft = b - 1
	b4 = Fn5011(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = aU
	aW = S
	aX = b6
k:
	b7 = 14906
	*(*uint16)(unsafe.Add(a, uint32(aV+aX)+16)) = uint16(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = aW
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(b9)+32))
	h = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != 0 {
		goto m
	}
	V = h
n:
	m.StepsLeft = b - 1
	cb = Fn5011(m, l0, V, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = V
	a2 = a0
	a3 = cd
o:
	if h != 0 {
		goto p
	}
q:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = a1
r:
	W = 0
c:
	m.StepsLeft = b
	return W
d:
	a5 = m.G0
	c = a5 - 32
	m.G0 = c
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch a6 - 2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = Y + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(a7) {
		aa = i
		ab = j
		ac = Y
		goto y
	}
	k = j
z:
	m.StepsLeft = b - 1
	a8 = Fn5011(m, l0, k, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = Z
	ab = k
	ac = ba
y:
	*(*int32)(unsafe.Add(a, uint32(aa+ac)+16)) = 1280070990
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ab
b:
	m.G0 = c + 32
	goto r
w:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bz + 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bA) {
		aA = A
		D = B
		goto B
	}
	C = B
C:
	m.StepsLeft = b - 1
	bB = Fn5011(m, l0, C, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = bD
	D = C
B:
	bE = 39
	*(*uint8)(unsafe.Add(a, uint32(aA+D+15))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(l2) < uint32(aB) {
		goto D
	}
	aC = aB
E:
	m.StepsLeft = b - 1
	Fn5012(m, l0, E+16, aC)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(l2) < uint32(bH) {
		goto F
	}
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto H
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bP + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(bQ) {
		L = J
		aJ = I
		goto I
	}
	K = J
J:
	m.StepsLeft = b - 1
	bR = Fn5011(m, l0, K, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = K
	aJ = bT
I:
	bU = 39
	*(*uint8)(unsafe.Add(a, uint32(L+aJ+15))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = L
	goto b
u:
	ao = c + 31
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s < 0 {
		goto K
	}
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bs)
	e = s
	as = ao
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = as - 1
	at = 10
	au = base.I32_div_u_s(e, at)
	bt = e - au*at | 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bt)
	if 9 < uint32(e) {
		e = au
		as = v
		goto L
	}
	w = v
M:
	f = ao - w
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto N
	}
	z = f
O:
	m.StepsLeft = b - 1
	bv = Fn5011(m, l0, z, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	ay = z
	az = bx
P:
	if f != 0 {
		goto Q
	}
R:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = ay
	goto b
v:
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	Fn5013(m, l0, cf, bo, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ai + 5
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(bh) {
		ak = p
		al = q
		am = ai
		goto T
	}
	r = q
U:
	m.StepsLeft = b - 1
	bi = Fn5011(m, l0, r, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = aj
	al = r
	am = bk
T:
	an = ak + am
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(an)+20)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = al
	goto b
t:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = ad + 4
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(bc) {
		af = l
		ag = n
		ah = ad
		goto W
	}
	o = n
X:
	m.StepsLeft = b - 1
	bd = Fn5011(m, l0, o, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = ae
	ag = o
	ah = bf
W:
	*(*int32)(unsafe.Add(a, uint32(af+ah)+16)) = 1702195828
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = ag
	goto b
x:
	k = 4
	goto z
a:
	m.StepsLeft = b
	return 0
V:
	o = 4
	goto X
S:
	r = 5
	goto U
K:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ap)
	d = ap - s
	t = c + 30
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 10
	ar = base.I32_div_u_s(d, aq)
	bq = d - ar*aq | 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bq)
	u = t - 1
	if 9 < uint32(d) {
		d = ar
		t = u
		goto Y
	}
	br = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(br)
	w = u
	goto M
N:
	av = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = av + f
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(bu) {
		ax = x
		ay = y
		az = av
		goto P
	}
	z = y
	goto O
Q:
	base.MemoryCopy(m, ax+az+16, w, f)
	goto R
A:
	C = 1
	goto C
D:
	aC = l2
	goto E
F:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = aD + 3
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(bI) {
		aF = F
		aG = G
		aH = aD
		goto aa
	}
	H = G
ab:
	m.StepsLeft = b - 1
	bJ = Fn5011(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = aE
	aG = H
	aH = bL
aa:
	aI = aF + aH
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(aI)+18)) = uint8(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(aI)+16)) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = aG
	goto G
Z:
	H = 3
	goto ab
H:
	K = 1
	goto J
e:
	aN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = aN + g
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(bY) {
		aP = O
		aQ = N
		aR = aN
		goto g
	}
	P = O
	goto f
h:
	aS = 16
	base.MemoryCopy(m, aQ+aR+aS, aM+aS, g)
	goto i
j:
	S = 2
	goto l
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aZ + h
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(ca) {
		a1 = U
		a2 = T
		a3 = aZ
		goto o
	}
	V = U
	goto n
p:
	a4 = 16
	base.MemoryCopy(m, a2+a3+a4, aY+a4, h)
	goto q
}
func Fn5155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, e, h, f, X, Y, y, i, Z, aa, o, z, ab, aE, aF, ac int32
	var aG, aH, aI, ad, ae, af, aJ, aK, G, aL, aM, c, s, H, ag, ah int32
	var I, ai, aN, J, d, K, L, aO, aj, p, aP, A, B, k, N, O int32
	var aQ, ak, t, u, aR, aS, C, l, P, Q, aT, al, v, w, g, R int32
	var am, D, j, an, ao, q, S, ap, aq, ar, as, aU, x, aV, at, aW int32
	var aX, au, aY, aZ, E, av, a0, a1, a2, a3, a4, T, r, a5, U, aw int32
	var ax, ay, V, az, aA, aB, F, aC, W, n int32
	aD = m.G0
	e = aD - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Y = 0
	if l0 == Y {
		o = Y
		goto d
	}
	y = 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Z = 255
	if base.B2i32(uint32((i-48)&Z) < 10)|base.B2i32(uint32((i&223-65)&Z) < 26)|(base.B2i32(i == 95)|base.B2i32(uint32(i-45) < 2))|base.B2i32(i == 126) != 0 {
		o = y
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aa&1 != 0 {
		goto z
	}
	if aa&4 == 0 {
		goto p
	}
	if base.I32_extend8_s(i) < 33 {
		o = y
		goto d
	}
	switch i - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		o = y
		goto d
	default:
	}
p:
	o = 0
d:
	if o != 0 {
		goto j
	}
	z = X - 33
	if 31 < uint32(z) {
		c = h
		goto e
	}
	if int32(1)<<(uint(z)%32)&369102825 != 0 {
		goto j
	}
	if z != 4 {
		goto A
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((ad-48)&255) < 10 {
		goto q
	}
	switch ad - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto q
	default:
		c = h
	}
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if s == 91 {
		goto B
	}
	if 9 < uint32((s-48)&255) {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((I-48)&255) {
		J = I
		d = c + 1
		goto o
	}
	if s == 48 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((ai-48)&255) {
		goto C
	}
	switch s - 49 {
	case 0:
		goto r
	case 1:
		goto D
	default:
	}
a:
	g = c
	R = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 0
	if l0 == am {
		q = am
		goto f
	}
	D = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	an = 255
	if base.B2i32(uint32((j-48)&an) < 10)|base.B2i32(uint32((j&223-65)&an) < 26)|(base.B2i32(j == 95)|base.B2i32(uint32(j-45) < 2))|base.B2i32(j == 126) != 0 {
		q = D
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ao&1 != 0 {
		goto F
	}
	if ao&4 == 0 {
		goto s
	}
	if base.I32_extend8_s(j) < 33 {
		q = D
		goto f
	}
	switch j - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		q = D
		goto f
	default:
	}
s:
	q = 0
f:
	if q != 0 {
		goto k
	}
	S = R&255 - 33
	if 28 < uint32(S) {
		x = g
		goto l
	}
	if int32(1)<<(uint(S)%32)&335548393 != 0 {
		goto k
	}
	if S != 4 {
		x = g
		goto l
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((ap-48)&255) < 10 {
		goto t
	}
	switch ap - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto t
	default:
		x = g
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
G:
	if l0 == 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if at != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if au != 0 {
		goto K
	}
L:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c != E {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	r = E
u:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a5 != 58 {
		W = r
		goto v
	}
	U = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if 9 < uint32((aw-48)&255) {
		n = U
		goto b
	}
	ax = r + 1
	ay = aw
	V = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748364 < V {
		n = U
		goto b
	}
	az = V * 10
	aA = (ay - 48) & 255
	if aA^2147483647 < az {
		n = U
		goto b
	}
	aB = aA + az
	F = ax + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((aC-48)&255) < 10 {
		ax = F
		ay = aC
		V = aB
		goto N
	}
	if l0 == 0 {
		W = F
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB
	W = F
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	n = 0
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return n
w:
	c = f + 1
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	if G == 0 {
		goto O
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aL == 64 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = aM
	goto e
P:
	m.StepsLeft = b - 1
	aJ = Fn5160(m, h, ac)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	G = aJ
	goto x
j:
	if X == 37 {
		goto Q
	}
	af = 1
R:
	f = f + af
	goto y
z:
	switch i - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		o = y
		goto d
	default:
		goto p
	}
A:
	if z != 31 {
		c = h
		goto e
	}
	if l0 == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab != 0 {
		goto S
	}
T:
	ac = f - h
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if aG&2 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	aH = Fn5021(m, h, ac)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	G = aH
	goto x
S:
	aE = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		goto T
	}
c:
	m.StepsLeft = b
	return 0
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((ae-48)&255) < 10 {
		goto j
	}
	switch ae - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto j
	default:
		c = h
		goto e
	}
Q:
	af = 3
	goto R
O:
	n = -1
	goto b
U:
	n = 1
	goto b
B:
	H = c + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ag == 0 {
		goto U
	}
	ah = H + 1
	if ag != 93 {
		H = ah
		goto V
	}
	x = ah
	goto l
o:
	if J&255 != 46 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32((K-48)&255) {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 9 < uint32((L-48)&255) {
		p = d + 2
		goto g
	}
	if K == 48 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 9 < uint32((aO-48)&255) {
		p = d + 3
		goto g
	}
	switch K - 49 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		goto a
	}
C:
	J = ai
	d = c + 2
	goto o
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	J = aN
	d = c + 3
	goto o
D:
	if 53 < uint32(I&255) {
		goto a
	}
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aP != 46 {
		goto a
	}
	A = e + 12
	B = 1
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 9 < uint32((N-48)&255) {
		u = B
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32((O-48)&255) {
		t = k + 1
		goto h
	}
	if N == 48 {
		u = B
		goto m
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if 9 < uint32((aQ-48)&255) {
		t = k + 2
		goto h
	}
	switch N - 49 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		u = B
	}
m:
	if u != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if aS != 46 {
		goto a
	}
	C = 1
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 9 < uint32((P-48)&255) {
		w = C
		goto n
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32((Q-48)&255) {
		v = l + 1
		goto i
	}
	if P == 48 {
		w = C
		goto n
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if 9 < uint32((aT-48)&255) {
		v = l + 2
		goto i
	}
	switch P - 49 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		w = C
	}
n:
	if w == 0 {
		goto G
	}
	goto a
X:
	aj = d + 4
	if uint32(L) <= 52 {
		p = aj
		goto g
	}
	if L != 53 {
		goto a
	}
	p = aj
	goto g
W:
	p = d + 4
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	u = 0
	goto m
Z:
	ak = k + 3
	if uint32(O) <= 52 {
		t = ak
		goto h
	}
	if O != 53 {
		u = B
		goto m
	}
	t = ak
	goto h
Y:
	t = k + 3
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	w = 0
	goto n
ab:
	al = l + 3
	if uint32(Q) <= 52 {
		v = al
		goto i
	}
	if Q != 53 {
		w = C
		goto n
	}
	v = al
	goto i
aa:
	v = l + 3
	goto i
k:
	if R&255 == 37 {
		goto ac
	}
	ar = 1
ad:
	as = g + ar
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	g = as
	R = aU
	goto E
F:
	switch j - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		q = D
		goto f
	default:
		goto s
	}
t:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((aq-48)&255) < 10 {
		goto k
	}
	switch aq - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto k
	default:
		x = g
		goto l
	}
ac:
	ar = 3
	goto ad
H:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = aV
	goto u
I:
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, at)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	goto J
K:
	aY = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, au)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	goto L
M:
	av = E - c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if a0&2 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	a3 = Fn5160(m, c, av)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	T = a3
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	if T != 0 {
		r = E
		goto u
	}
	n = -1
	goto b
ae:
	m.StepsLeft = b - 1
	a1 = Fn5021(m, c, av)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	T = a1
	goto af
}
func Fn5204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ax, e, i, ay, az, P, x, n, Q, R, S, T, y, U, V int32
	var z, aA, aB, r, aC, W, A, X, Y, Z, B, C, aD, aE, aF, h int32
	var aa, D, E, ab, aG, ac, s, aH, aI, aJ, aK, F, aL, aM, aN, ad int32
	var aO, aP, c, aQ, ae, aR, aS, af, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, t, a3, a4, a5, a6, a7, a8, u, a9, ba, bb, bc, ag, bd int32
	var be, v, bf, j, bg, bh, bi, bj, bk, bl, bm, G, bn, bo, bp, bq int32
	var br, bs, bt, o, bu, bv, bw, bx, ah, by, bz, bA, bB, bC, bD, p int32
	var bE, bF, bG, bH, bI, H, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var ai, I, aj, ak, bT, bU, bV, bW, w, bX, bY, k, bZ, b0, b1, b2 int32
	var al, b3, J, b4, b5, b6, b7, b8, b9, am, ca, cb, cc, cd, ce, an int32
	var K, f, ao, q, L, cf, cg, ap, ch, N, aq, ci, cj, ar, as, at int32
	var ck, cl, au, av, cm, g, cn, co, cp, aw, cq, cr, d int32
	var l int64
	_, _, _, _ = aC, b6, cd, co
	O = 0
	ax = m.G0
	e = ax - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = O
	if l2 == O {
		goto g
	}
	i = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 == ay {
		h = i
		goto e
	}
	if l2 != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if Z == 2147483647 {
		h = i
		goto e
	}
	B = Z
	C = Y
r:
	aD = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if B < aD {
		h = i
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+B*20)))
	h = aF
e:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = h
	if h != 0 {
		goto g
	}
	aa = 8509289
	if l2 == aa {
		goto s
	}
	if l2 == 0 {
		goto t
	}
	D = l2
	E = aa
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ab != aG {
		goto v
	}
	ac = 1
	if ab != 0 {
		D = D + ac
		E = E + ac
		goto u
	}
	s = 1
i:
	if s == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	aI = Fn5438(m, aH, l2, e+76)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 0 <= aI {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if F != 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	ad = m.T0[aN].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ad != 0 {
		c = ad
		goto k
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = e + 80
	m.StepsLeft = b
	return d
q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	P = Fn5504(m, az, l2)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	n = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if n == 0 {
		h = i
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = (n - 1) & P
	S = Q + R<<3
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		h = i
		goto e
	}
	y = S
	U = R
	V = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.B2i32(z == 2147483647)|base.B2i32(P != V) == 0 {
		goto y
	}
z:
	r = U + 1
	aC = base.B2i32(r == n)
	if r == n {
		goto A
	}
	W = r
B:
	if r == n {
		goto C
	}
	A = y + 8
D:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if X != 0 {
		y = A
		U = W
		V = X
		goto x
	}
	h = i
	goto e
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+z<<3)))
	if aB == l2 {
		B = z
		C = x
		goto r
	}
	goto z
A:
	W = 0
	goto B
C:
	A = Q
	goto D
s:
	s = 1
	goto i
t:
	s = 0
	goto i
v:
	s = 0
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if aS != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	af = Fn5022(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	if af != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
l:
	aV = *(*int32)(unsafe.Add(a, _consts[61]))
	if aV == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, _consts[62]))
	if aW == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ != 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a0 != 0 {
		goto n
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if a1 != 0 {
		goto F
	}
	if uint32(l4) <= uint32(l3) {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	a5 = Fn5403(m, a4, c, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 <= a5 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ba != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bb == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bc == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ag == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	if bd == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if be == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	H = Fn5021(m, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if H == 0 {
		goto H
	}
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if bM != 0 {
		goto J
	}
K:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bQ = Fn5366(m, l0+108, bO, bP, c, H)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bQ & bS
	ai = 136
	I = H
	aj = -9
L:
	ak = l0 + ai
	bT = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bT & aj
	if I != 0 {
		aw = I
		goto o
	}
	d = c
	goto b
w:
	aL = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = aM - 1
	c = F
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	goto l
n:
	if l3 == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	u = Fn5205(m, l0, a8, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = c
	goto d
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	t = Fn5205(m, l0, a2, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = c
	goto d
o:
	cq = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d = c
	goto b
f:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if bU&8 != 0 {
		d = c
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+64))
	if bW != 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		d = c
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bX != 3 {
		d = c
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if bY != 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 != bZ {
		goto h
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b0 != 105 {
		goto h
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if b1 != 100 {
		goto h
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if b2 != 0 {
		goto h
	}
	al = 1
	m.StepsLeft = b - 1
	b3 = Fn10729(m, k, al, al)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto M
	}
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	b6 = Fn5349(m, l0+108, b5, k, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = c
	goto b
G:
	v = l3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l4) <= uint32(v) {
		goto P
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bf != 38 {
		v = v + 1
		goto O
	}
	m.StepsLeft = b - 1
	j = Fn6065(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if j != 0 {
		goto Q
	}
P:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bh == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	G = Fn5021(m, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if G == 0 {
		goto S
	}
T:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	br = Fn5366(m, l0+108, bp, bq, c, G)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ai = 100
	I = G
	aj = br
	goto L
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if bt == 0 {
		p = j
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn5382(m, l1, l2, e+16, 50)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if o == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	ah = Fn5364(m, l0+108, bw, bx, o, j)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if bz != 1 {
		goto V
	}
W:
	if base.B2i32(o == e+16)|base.B2i32(l1 == o) == 0 {
		goto X
	}
Y:
	if ah == 0 {
		p = j
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	p = ah
j:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bG = Fn5366(m, l0+108, bE, bF, c, p)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bG & bI
	aw = p
	goto o
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bk = Fn5366(m, l0+108, bi, bj, c, l3)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bk & bm
	d = c
	goto b
S:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	p = j
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto W
X:
	bA = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto Y
H:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto I
J:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bN | 8
	goto K
h:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	am = Fn5351(m, b8, b9, c)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if am < 0 {
		goto Z
	}
	if am != 0 {
		goto aa
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = 0
	if c == f {
		g = f
		goto c
	}
	if an == 0 {
		goto ab
	}
	q = an
ac:
	L = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if L == 0 {
		goto ad
	}
ae:
	if K == 0 {
		g = f
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cg == 13 {
		g = f
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ap != 0 {
		goto af
	}
	N = 0
ag:
	if L == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L)+44))
	if aq == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	ar = Fn5113(m, aq, ci, N, cj)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		av = ar
		goto ah
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if as == 0 {
		g = f
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+44))
	if at == 0 {
		g = f
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	au = Fn5113(m, at, ck, N, cl)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		g = f
		goto c
	}
	av = au
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(av)+40))
	g = base.B2i32(uint32(cm-3) < 2)
c:
	if g == 0 {
		d = c
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	co = Fn5355(m, l0+108, cn, k, c)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d = c
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	J = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 539, 2, k, J, J, J, 8741930, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto N
Z:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = c
	goto b
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cd = Fn5349(m, l0+108, cc, k, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = c
	goto b
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ao == 0 {
		g = f
		goto c
	}
	q = ao
	goto ac
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if cf == 0 {
		g = f
		goto c
	}
	goto ae
af:
	ch = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	N = ch
	goto ag
}
func Fn5366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cT, c, ah, cU, R, ai, a8, cV, g, a9, ba, i, cW, bb, t int32
	var aj, u, cX, S, cY, cZ, bc, c0, c1, c2, c3, v, ak, bd, w, al int32
	var x, c4, T, c5, c6, be, c7, c8, c9, da, U, y, db, dc, dd, de int32
	var df, dg, V, W, z, A, B, dh, X, di, dj, bf, dk, dl, dm, dn int32
	var C, bg, D, am, bh, E, do, Y, dp, dq, bi, dr, ds, dt, du, F int32
	var bj, bk, Z, dv, dw, d, bl, bm, dx, dy, dz, bn, dA, o, G, an int32
	var ao, bo, bp, aa, dB, ap, ab, dC, bq, dD, H, I, dE, br, bs, bt int32
	var aq, ar, bu, ac, bv, bw, as, bx, dF, ad, dG, by, dH, e, J, bz int32
	var bA, ae, dI, dJ, at, dK, au, av, aw, bB, dL, bC, K, bD, bE, bF int32
	var bG, dM, dN, L, bH, dO, dP, dQ, bI, dR, ax, ay, dS, dT, bJ, dU int32
	var af, bK, bL, bM, p, l, bN, bO, bP, bQ, bR, bS, bT, az, bU, aA int32
	var bV, bW, aB, bX, bY, bZ, b0, aC, aD, aE, aF, b1, b2, aG, b3, b4 int32
	var b5, j, aH, b6, dV, b7, dW, dX, dY, dZ, d0, b8, aI, aJ, b9, d1 int32
	var q, ca, r, n, cb, cc, cd, ce, cf, cg, ch, aK, ci, aL, cj, ck int32
	var aM, cl, cm, cn, co, aN, aO, aP, aQ, cp, cq, aR, cr, cs, ct, k int32
	var aS, cu, d2, cv, d3, d4, d5, d6, d7, cw, aT, aU, cx, d8, s, cy int32
	var cz, cA, d9, ea, aV, aW, aX, aY, aZ, cB, eb, cC, N, cD, cE, cF int32
	var cG, ec, ed, O, ee, cH, a0, a1, a2, a3, cI, ef, cJ, P, cK, cL int32
	var cM, eg, eh, ag, ei, a4, a5, a6, cN, ej, cO, Q, cP, cQ, cR, cS int32
	var ek, el, a7, em, en, eo, ep, eq, f int32
	_, _, _, _, _, _, _, _ = dv, dy, dI, dM, d9, ec, eg, ek
	h = 0
	cT = m.G0
	c = cT - 176
	m.G0 = c
	if l1 == h {
		f = h
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ah == 0 {
		goto J
	}
	if l2 == 0 {
		f = h
		goto c
	}
K:
	if l3 == 0 {
		f = h
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		f = h
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai == 0 {
		f = h
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if a8 != 0 {
		goto L
	}
	g = 0
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if a9 == 0 {
		V = ah
		W = R
		z = ai
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if ba == 0 {
		V = ah
		W = R
		z = ai
		goto t
	}
	m.StepsLeft = b - 1
	i = Fn5382(m, R, ba, c+112, 50)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	if i == 0 {
		goto N
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bb == 0 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	if t == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = 0
	cX = m.G0
	S = cX - 16
	m.G0 = S
	if base.B2i32(t == u)|base.B2i32(aj == u) != 0 {
		v = u
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cY == 0 {
		v = u
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bc = 0
	m.StepsLeft = b - 1
	c0 = Fn5106(m, cZ, aj, g, i, bc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c1 = Fn5107(m, t, aj, g, i, c0, S+12)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if c2 == bc {
		v = u
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	v = c3
k:
	m.G0 = S + 16
	if v != 0 {
		y = v
		goto l
	}
u:
	ak = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bd == ak {
		y = ak
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	if w == 0 {
		y = ak
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = 0
	c4 = m.G0
	T = c4 - 16
	m.G0 = T
	if base.B2i32(w == x)|base.B2i32(al == x) != 0 {
		U = x
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if c5 == 0 {
		U = x
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	be = 0
	m.StepsLeft = b - 1
	c7 = Fn5106(m, c6, al, g, i, be)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c8 = Fn5107(m, w, al, g, i, c7, T+12)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if c9 == be {
		U = x
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	U = da
m:
	m.G0 = T + 16
	y = U
l:
	if i == c+112 {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == db {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[dc].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
v:
	if y != 0 {
		d = y
		goto n
	}
	de = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	df = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	V = dg
	W = df
	z = de
t:
	if V == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if A == 0 {
		goto w
	}
	B = 0
	dh = m.G0
	X = dh - 16
	m.G0 = X
	if base.B2i32(A == B)|base.B2i32(z == B) != 0 {
		C = B
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if di == 0 {
		C = B
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bf = 0
	m.StepsLeft = b - 1
	dk = Fn5106(m, dj, z, g, W, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dl = Fn5107(m, A, z, g, W, dk, X+12)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if dm == bf {
		C = B
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dl)+16))
	C = dn
o:
	m.G0 = X + 16
	if C != 0 {
		d = C
		goto n
	}
w:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bg == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(bg)+44))
	if D == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = 0
	do = m.G0
	Y = do - 16
	m.G0 = Y
	if base.B2i32(D == E)|base.B2i32(am == E) != 0 {
		F = E
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dp == 0 {
		F = E
		goto p
	}
	dq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bi = 0
	m.StepsLeft = b - 1
	dr = Fn5106(m, dq, am, g, bh, bi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ds = Fn5107(m, D, am, g, bh, dr, Y+12)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if dt == bi {
		F = E
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	F = du
p:
	m.G0 = Y + 16
	if F != 0 {
		d = F
		goto n
	}
x:
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	m.StepsLeft = b - 1
	dv = Fn5330(m, l0, l2, 533, 2, bj, bk, Z, Z, 8733296, c)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	f = Z
c:
	m.G0 = c + 176
	m.StepsLeft = b
	return f
J:
	if l2 == 0 {
		f = h
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cU != 0 {
		goto K
	}
	f = h
	goto c
L:
	cV = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	g = cV
	goto M
N:
	m.StepsLeft = b - 1
	Fn5327(m, l0)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto b
	}
	f = 0
	goto c
n:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	if bl == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bm == 0 {
		goto y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = b - 1
	dy = Fn5120(m, bm, dx, 2892)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
y:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = bn
	if l1 != 0 {
		goto O
	}
	o = 0
P:
	switch bn - 2 {
	case 0, 1, 3, 8:
		goto Q
	case 2, 4:
		goto R
	case 5:
		goto S
	case 6, 7:
		goto T
	default:
		e = 1
	}
a:
	J = e
f:
	if J == 0 {
		goto U
	}
	at = 1
V:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if dK != 4 {
		L = at
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l4 == au {
		goto W
	}
	if l4 == 0 {
		goto X
	}
	if au == 0 {
		goto Y
	}
	av = l4
	aw = au
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bB != dL {
		goto aa
	}
	bC = 1
	if bB != 0 {
		av = av + bC
		aw = aw + bC
		goto Z
	}
	K = 1
g:
	if K != 0 {
		L = at
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bD
	bG = 0
	m.StepsLeft = b - 1
	dM = Fn5330(m, l0, l2, 500, 2, bD, bE, bF, bG, 8759321, c+80)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	L = bG
z:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bH == 2 {
		goto ab
	}
	ax = bH
	ay = L
ac:
	if uint32(ax-3) <= 1 {
		goto ad
	}
	af = ay
	bK = ax
ae:
	if bK != 10 {
		O = af
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bM == 0 {
		goto A
	}
	p = *(*int32)(unsafe.Add(a, uint32(bM)+36))
	if p == 0 {
		goto A
	}
	l = 0
	if base.B2i32(p == l)|base.B2i32(l4 == l) != 0 {
		q = l
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bN == 0 {
		q = l
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bP = base.I32_rotl(bO, int32(15))
	bQ = bO ^ 15104
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bR != 0 {
		goto af
	}
	aB = bQ
	bX = bP
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	bZ = aB * 81
	b0 = 7
	aC = 5
	aD = base.I32_rotl(bZ+base.I32_rotl(bX+aB*9, b0)*aC, b0) * aC
	aE = aD ^ bZ + base.I32_rotl(aD, int32(14))
	aF = aE ^ aD + base.I32_rotl(aE, int32(26))
	b1 = aF ^ aE + base.I32_rotl(aF, aC)
	b2 = b1 ^ aF + base.I32_rotl(b1, int32(24))
	aG = bN - 1
	b3 = b2 & aG
	b4 = bY + b3*20
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 == 0 {
		q = l
		goto d
	}
	j = b4
	aH = 0
	b6 = b5
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 != b2|-2147483648 {
		goto r
	}
	dV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if base.B2i32(dV == 0)|base.B2i32(b7 != l4) != 0 {
		goto B
	}
	dW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dW != 0 {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dX == 0 {
		goto C
	}
B:
	m.StepsLeft = b - 1
	dY = Fn10589(m, b7, l4)
	a = m.M
	b = m.StepsLeft
	if dY != 0 {
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dZ != 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if d0 == 0 {
		goto C
	}
r:
	b8 = aH + (b3 + 1)
	if b8&aG != 0 {
		goto ai
	}
	aI = bY
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		q = l
		goto d
	}
	b9 = aH + 1
	if uint32(b9) <= uint32((b8-aJ)&aG) {
		j = aI
		aH = b9
		b6 = aJ
		goto ah
	}
	q = l
d:
	if q != 0 {
		aV = af
		goto D
	}
A:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ca == 0 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(ca)+36))
	if r == 0 {
		goto E
	}
	n = 0
	if base.B2i32(r == n)|base.B2i32(l4 == n) != 0 {
		s = n
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cb == 0 {
		s = n
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cd = base.I32_rotl(cc, int32(15))
	ce = cc ^ 15104
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if cf != 0 {
		goto ak
	}
	aM = ce
	cl = cd
al:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	cn = aM * 81
	co = 7
	aN = 5
	aO = base.I32_rotl(cn+base.I32_rotl(cl+aM*9, co)*aN, co) * aN
	aP = aO ^ cn + base.I32_rotl(aO, int32(14))
	aQ = aP ^ aO + base.I32_rotl(aP, int32(26))
	cp = aQ ^ aP + base.I32_rotl(aQ, aN)
	cq = cp ^ aQ + base.I32_rotl(cp, int32(24))
	aR = cb - 1
	cr = cq & aR
	cs = cm + cr*20
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct == 0 {
		s = n
		goto e
	}
	k = cs
	aS = 0
	cu = ct
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu != cq|-2147483648 {
		goto s
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(d2 == 0)|base.B2i32(cv != l4) != 0 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d3 != 0 {
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d4 == 0 {
		goto G
	}
F:
	m.StepsLeft = b - 1
	d5 = Fn10589(m, cv, l4)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d6 != 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d7 == 0 {
		goto G
	}
s:
	cw = aS + (cr + 1)
	if cw&aR != 0 {
		goto an
	}
	aT = cm
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 0 {
		s = n
		goto e
	}
	cx = aS + 1
	if uint32(cx) <= uint32((cw-aU)&aR) {
		k = aT
		aS = cx
		cu = aU
		goto am
	}
	s = n
e:
	if s != 0 {
		aV = af
		goto D
	}
E:
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l4
	cA = 0
	m.StepsLeft = b - 1
	d9 = Fn5330(m, l0, l2, 537, 2, l4, cy, cz, cA, 8737614, c - -64)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	aV = cA
D:
	if bL != 0 {
		goto ap
	}
aq:
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	cG = 0
	m.StepsLeft = b - 1
	ec = Fn5330(m, l0, l2, 527, 2, l4, cE, cF, cG, 8731101, c+48)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	O = cG
q:
	ee = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ee != 9 {
		ag = O
		goto H
	}
	cH = d + 52
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if a0 != 0 {
		goto as
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	cM = 0
	m.StepsLeft = b - 1
	eg = Fn5330(m, l0, l2, 502, 2, l4, cK, cL, cM, 8730089, c+32)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto b
	}
	ag = cM
H:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ei != 4 {
		a7 = ag
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if a4 == l4 {
		goto at
	}
	if a4 == 0 {
		goto au
	}
	if l4 == 0 {
		goto av
	}
	a5 = a4
	a6 = l4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cN != ej {
		goto ax
	}
	cO = 1
	if cN != 0 {
		a5 = a5 + cO
		a6 = a6 + cO
		goto aw
	}
	Q = 1
h:
	if Q != 0 {
		a7 = ag
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cR
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	cS = 0
	m.StepsLeft = b - 1
	ek = Fn5330(m, l0, l2, 502, 2, cP, cQ, cR, cS, 8759663, c+16)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	a7 = cS
I:
	em = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	en = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	eo = Fn5367(m, l0, l1, em, en, l4)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep == 0 {
		f = eo & a7
		goto c
	}
b:
	m.StepsLeft = b
	return 0
O:
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	o = dA & 4
	goto P
ay:
	J = base.B2i32(bu == 0)
	goto f
S:
	ad = 0
	if l4 == ad {
		e = ad
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if dG == 0 {
		e = ad
		goto a
	}
	m.StepsLeft = b - 1
	by = Fn6067(m, l4, -1, o|2)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		e = ad
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	J = base.B2i32(dH == 0)
	goto f
T:
	H = 0
	if l4 == H {
		e = H
		goto a
	}
	I = l4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	br = dE - 9
	bs = 0
	if base.B2i32(23 < uint32(br))|base.B2i32(int32(1)<<(uint(br)%32)&8388627 == bs) == bs {
		goto aA
	}
	bt = o | 2
	m.StepsLeft = b - 1
	aq = Fn6067(m, I, -1, bt)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(aq == 0)|base.B2i32(aq == I) != 0 {
		e = H
		goto a
	}
	ar = aq
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bu != 32 {
		goto ay
	}
	ac = ar
	bv = 32
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = bv & 255
	if bw != 32 {
		goto aD
	}
	bx = ac + 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	ac = bx
	bv = dF
	goto aC
Q:
	ab = 0
	if l4 == ab {
		e = ab
		goto a
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if dC == 0 {
		e = ab
		goto a
	}
	m.StepsLeft = b - 1
	bq = Fn6067(m, l4, -1, o)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		e = ab
		goto a
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	J = base.B2i32(dD == 0)
	goto f
R:
	G = 0
	if l4 == G {
		e = G
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn6067(m, l4, -1, o)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(an == 0)|base.B2i32(an == l4) != 0 {
		e = G
		goto a
	}
	ao = an
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bo != 32 {
		J = base.B2i32(bo == 0)
		goto f
	}
	bp = ao
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = bp + 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dB == 32 {
		bp = aa
		goto aF
	}
	m.StepsLeft = b - 1
	ap = Fn6067(m, aa, -1, o)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		e = G
		goto a
	}
	if ap != aa {
		ao = ap
		goto aE
	}
	e = G
	goto a
aA:
	I = I + 1
	goto az
aD:
	if bw == 0 {
		e = 1
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn6067(m, ac, -1, bt)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		e = H
		goto a
	}
	if ac != as {
		ar = as
		goto aB
	}
	e = H
	goto a
U:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bz
	m.StepsLeft = b - 1
	dI = Fn5330(m, l0, l2, 502, 2, bz, bA, ae, ae, 8743258, c+96)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	at = ae
	goto V
W:
	K = 1
	goto g
X:
	K = 0
	goto g
Y:
	K = 0
	goto g
aa:
	K = 0
	goto g
ab:
	if l0 != 0 {
		goto aG
	}
aH:
	m.StepsLeft = b - 1
	dP = Fn5349(m, l0, l1, l4, l3)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	if dP != 0 {
		goto aI
	}
	bI = 0
aJ:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ax = dR
	ay = bI
	goto ac
aG:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if dO&8 != 0 {
		O = L
		goto q
	}
	goto aH
aI:
	bI = L
	goto aJ
ad:
	m.StepsLeft = b - 1
	dS = Fn5355(m, l0, l1, l4, l3)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	if dS != 0 {
		goto aK
	}
	bJ = 0
aL:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+40))
	af = bJ
	bK = dU
	goto ae
aK:
	bJ = ay
	goto aL
af:
	bS = bR
	bT = bQ
	az = l4 + 1
	bU = bP
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = (bT + bS&255) * 9
	bV = base.I32_rotl(aA+bU, int32(7)) * 5
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bW != 0 {
		bS = bW
		bT = aA
		az = az + 1
		bU = bV
		goto aM
	}
	aB = aA
	bX = bV
	goto ag
aN:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	q = d1
	goto d
C:
	goto aN
ai:
	aI = j + 20
	goto aj
ak:
	cg = cf
	ch = ce
	aK = l4 + 1
	ci = cd
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = (ch + cg&255) * 9
	cj = base.I32_rotl(aL+ci, int32(7)) * 5
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ck != 0 {
		cg = ck
		ch = aL
		aK = aK + 1
		ci = cj
		goto aO
	}
	aM = aL
	cl = cj
	goto al
aP:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	s = d8
	goto e
G:
	goto aP
an:
	aT = k + 20
	goto ao
ap:
	aW = bL
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == l4 {
		goto aR
	}
	if aX == 0 {
		goto aS
	}
	if l4 == 0 {
		goto aT
	}
	aY = aX
	aZ = l4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cB != eb {
		goto aV
	}
	cC = 1
	if cB != 0 {
		aY = aY + cC
		aZ = aZ + cC
		goto aU
	}
	N = 1
i:
	if N != 0 {
		O = aV
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cD != 0 {
		aW = cD
		goto aQ
	}
	goto aq
aR:
	N = 1
	goto i
aS:
	N = 0
	goto i
aT:
	N = 0
	goto i
aV:
	N = 0
	goto i
as:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1 == l4 {
		goto aW
	}
	if a1 == 0 {
		goto aX
	}
	if l4 == 0 {
		goto aY
	}
	a2 = a1
	a3 = l4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cI != ef {
		goto a0
	}
	cJ = 1
	if cI != 0 {
		a2 = a2 + cJ
		a3 = a3 + cJ
		goto aZ
	}
	P = 1
j:
	if P == 0 {
		cH = a0
		goto ar
	}
	ag = O
	goto H
aW:
	P = 1
	goto j
aX:
	P = 0
	goto j
aY:
	P = 0
	goto j
a0:
	P = 0
	goto j
at:
	Q = 1
	goto h
au:
	Q = 0
	goto h
av:
	Q = 0
	goto h
ax:
	Q = 0
	goto h
}
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn5370(m, l0, l1, l2, c+92)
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
	bG = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn6013(m, bJ)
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
	aQ = Fn5050(m, aP, l3, 0)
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
	bB = Fn5330(m, l0, aR, 504, 2, aS, l3, B, B, 8735165, c+32)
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
	bx = Fn5330(m, l0, aN, 515, 2, l3, aO, A, A, 8738358, c+48)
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
	a9 = Fn5330(m, l0, am, 528, 2, an, u, u, u, 8728534, c+16)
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
	bt = Fn5330(m, l0, l, 519, 2, l, l, l, l, 8743537, c+80)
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
	bc = Fn5330(m, l0, ao, 529, 2, ap, w, w, w, 8731473, c - -64)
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
	Fn5327(m, l0)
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
	a2 = Fn5048(m, a0, a1, a1)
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
	Fn5484(m, a4, b3, b4, 23, a4)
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
	Fn5484(m, aW, bR, bS, 23, aW)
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
	Fn5484(m, aV, bO, bP, 23, aV)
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
	Fn6013(m, bM)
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
	b8 = Fn5330(m, l0, i, 1, 2, a5, D, D, D, 8733424, c)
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
	bW = Fn5326(m, l0, i)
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
	Fn6013(m, b1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = d
	goto c
}
func Fn5515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, a1, a2, F, G, a3, a4, aa, s, a5, ab, ac, H, a6, I int32
	var ad, a7, a8, ae, af, v, w, x, c, y, l, z, A, a9, ag, t int32
	var ba, ah, ai, J, bb, K, aj, bc, u, n, q, L, ak, al, B, bd int32
	var am, an, N, ao, O, g, be, bf, P, Q, bg, bh, d, e, bi, bj int32
	var C, ap, D, aq, ar, as, f, at, au, E, av, aw, ax, ay, o, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, R, aI, aJ, bk, bl, bm, bn, bo int32
	var bp, bq, aK, aL, S, r, aM, aN, aO, aP, aQ, aR, aS, aT, aU, T int32
	var aV, aW, br, bs, bt, bu, bv, bw, bx, aX, aY, U, j, k, V, W int32
	var aZ, by, bz, bA, bB, X, Y, bC, bD, a0, Z, p int32
	h = 0
	if l0 == h {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	if l0 == l1 {
		goto r
	}
	i = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch a1 - i {
	case 0:
		goto s
	case 1:
		goto t
	case 2, 3, 6, 7:
		goto u
	default:
		c = l0
		y = h
		l = h
		z = i
	case 17:
		p = i
		goto a
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 18 < uint32(A) {
		u = h
		goto f
	}
	if int32(1)<<(uint(A)%32)&408 == 0 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ag != 0 {
		goto w
	}
	ai = l1
x:
	J = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if J == 0 {
		u = l1
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bb != 1 {
		u = l1
		goto f
	}
	K = J
	aj = 2
y:
	bc = *(*int32)(unsafe.Add(a, uint32(K)+40))
	if 0 <= bc {
		u = l1
		goto f
	}
	n = K
	q = aj
	L = l1
k:
	if n == c {
		goto z
	}
	if base.B2i32(q != 3)|base.B2i32(uint32(l) < 2) != 0 {
		goto l
	}
	an = c
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if N == 0 {
		goto l
	}
	if N != n {
		an = N
		goto A
	}
d:
	m.StepsLeft = b
	return 1
p:
	m.StepsLeft = b
	return -2
q:
	m.StepsLeft = b
	return -2
r:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return p
c:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bi == e {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bj == e {
		goto b
	}
	C = 0
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ap != 0 {
		goto B
	}
	f = C
	at = d
C:
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if au != 0 {
		goto D
	}
	ay = e
	o = C
E:
	if ay != at {
		goto F
	}
	if o <= f {
		S = e
		r = o
		goto m
	}
	az = (o - f) & 7
	if az == 0 {
		goto G
	}
	aA = o
	aB = e
	aC = az
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	aE = aA - aD
	aF = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	aG = aC - aD
	if aG != 0 {
		aA = aE
		aB = aF
		aC = aG
		goto H
	}
	aH = aE
	R = aF
I:
	if 4294967288 < uint32(f-o) {
		S = R
		r = f
		goto m
	}
	aI = aH
	aJ = R
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	aL = aI - 8
	if f < aL {
		aI = aL
		aJ = aK
		goto J
	}
	S = aK
	r = f
m:
	if f <= r {
		U = d
		goto n
	}
	aM = (f - r) & 7
	if aM == 0 {
		goto K
	}
	aN = f
	aO = d
	aP = aM
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 1
	aR = aN - aQ
	aS = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	aT = aP - aQ
	if aT != 0 {
		aN = aR
		aO = aS
		aP = aT
		goto L
	}
	aU = aR
	T = aS
M:
	if 4294967288 < uint32(r-f) {
		U = T
		goto n
	}
	aV = aU
	aW = T
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	aY = aV - 8
	if r < aY {
		aV = aY
		aW = aX
		goto N
	}
	U = aX
n:
	j = U
	k = S
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	W = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if V == W {
		goto P
	}
	if V == 0 {
		goto Q
	}
	if W != 0 {
		j = W
		k = V
		goto O
	}
	m.StepsLeft = b
	return -2
i:
	d = l1
	e = l0
	goto c
g:
	c = v
	y = l0
	l = w
	z = x
	goto h
o:
	v = ae
	w = af
	x = 0
	goto g
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = a8
	af = 1
	goto o
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 0 {
		goto R
	}
	ac = l0
S:
	H = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if H == 0 {
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if a6 != 1 {
		goto U
	}
	I = H
	ad = 2
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if a7 < 0 {
		ae = I
		af = ad
		goto o
	}
	v = l0
	w = 0
	x = i
	goto g
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 != 1 {
		c = l0
		y = h
		l = h
		z = i
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 <= F {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if 0 <= G {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if a3 != a4 {
		goto i
	}
	if G < F {
		goto d
	}
	if !(G <= F) {
		goto b
	}
	c = l0
	y = 0
	l = h
	z = i
	goto h
R:
	s = aa
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if a5 == 1 {
		I = s
		ad = 3
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if ab != 0 {
		s = ab
		goto W
	}
	ac = s
	goto S
T:
	v = l0
	w = h
	x = i
	goto g
U:
	v = l0
	w = h
	x = i
	goto g
j:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if be != 1 {
		d = g
		e = c
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bf != 1 {
		d = g
		e = c
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= P {
		d = g
		e = c
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= Q {
		d = g
		e = c
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bg != bh {
		d = g
		e = c
		goto c
	}
	if Q < P {
		goto d
	}
	if Q <= P {
		d = g
		e = c
		goto c
	}
	goto b
f:
	if z != 0 {
		g = l1
		goto j
	}
	n = l1
	q = 0
	L = u
	goto k
v:
	if A == 2 {
		a9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		n = a9
		q = 1
		L = l1
		goto k
	}
	if A != 18 {
		u = h
		goto f
	}
	goto d
w:
	t = ag
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ba == 1 {
		K = t
		aj = 3
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if ah != 0 {
		t = ah
		goto X
	}
	ai = t
	goto x
z:
	if q == l {
		goto Y
	}
	if l < q {
		goto Z
	}
	am = -1
aa:
	m.StepsLeft = b
	return am
Y:
	ak = L
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = -1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	if B == 0 {
		p = al
		goto a
	}
	if B == y {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bd != 1 {
		ak = B
		goto ab
	}
	p = al
	goto a
Z:
	am = 1
	goto aa
l:
	if base.B2i32(l != 3)|base.B2i32(q < 2) != 0 {
		g = n
		goto j
	}
	ao = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if O == 0 {
		g = n
		goto j
	}
	if O != c {
		ao = O
		goto ac
	}
	p = -1
	goto a
B:
	D = ap
	aq = C
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == e {
		p = 1
		goto a
	}
	ar = aq + 1
	as = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if as != 0 {
		D = as
		aq = ar
		goto ad
	}
	f = ar
	at = D
	goto C
D:
	E = au
	av = C
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == E {
		goto b
	}
	aw = av + 1
	ax = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ax != 0 {
		E = ax
		av = aw
		goto ae
	}
	ay = E
	o = aw
	goto E
F:
	m.StepsLeft = b
	return -2
G:
	aH = o
	R = e
	goto I
K:
	aU = f
	T = d
	goto M
P:
	aZ = 1
	by = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if k == by {
		p = aZ
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bz == k {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bA != 1 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bB != 1 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 <= X {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= Y {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bC != bD {
		goto e
	}
	if Y < X {
		goto d
	}
	if Y <= X {
		goto e
	}
	goto b
Q:
	m.StepsLeft = b
	return -2
e:
	a0 = k
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	if Z == 0 {
		goto b
	}
	if j != Z {
		a0 = Z
		goto af
	}
	p = aZ
	goto a
}
func Fn5654(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, x, C, ag, ah, ai, aj, ak, r, D, al, am, an, ao, bh int32
	var h, ap, bi, e, aq, ar, as, at, au, av, bj, E, l, F, aw, ax int32
	var ay, az, bk, G, c, aA, aB, aC, bl, bm, bn, bo, d, bp, aD, bq int32
	var j, aE, s, br, aF, H, bs, bt, I, bu, bv, bw, J, K, aG, aH int32
	var aI, bx, by, bz, y, aJ, aK, aL, aM, t, aN, L, aO, aP, aQ, bA int32
	var i, aR, N, bB, f, aS, aT, aU, aV, aW, bC, O, n, P, aX, aY int32
	var aZ, a0, bD, Q, g, a1, a2, a3, bE, bF, bG, bH, a4, u, bI, bJ int32
	var bK, bL, bM, a5, bN, bO, R, bP, z, A, bQ, S, T, U, a6, bR int32
	var a7, v, bS, a8, bT, a9, bU, bV, bW, bX, V, bY, ba, W, B, bZ int32
	var b0, b1, o, b2, b3, b4, b5, bb, b6, bc, b7, b8, b9, ca, cb, cc int32
	var k, bd, w, cd, be, X, ce, cf, Y, cg, ch, Z, bf, aa, ab, ac int32
	var ad, bg, ci, cj, ck, cl, p, q, cm, cn, co, cp, cq, cr, cs, ct int32
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = af
	C = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ah = ag - 9
	if int32(1)<<(uint(ah)%32)&8388627 != 0 {
		goto q
	}
	ai = 0
r:
	if ai != 0 {
		goto s
	}
	r = x + 1
	D = C
	al = ag
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = al&255 - 9
	an = 0
	if base.B2i32(23 < uint32(am))|base.B2i32(int32(1)<<(uint(am)%32)&8388627 == an) == an {
		goto u
	}
	h = r - 1
	ap = 50000
	bi = m.G0
	e = bi - 16
	m.G0 = e
	aq = 58
	ar = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if ar < 0 {
		goto v
	}
	at = ar & 255
	if aq == at {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	au = at
w:
	av = 0
	m.StepsLeft = b - 1
	bj = Fn6069(m, au, av)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		c = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ap) < uint32(E) {
		goto i
	}
	l = h + E
	F = ap - E
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= aw {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	m.StepsLeft = b - 1
	ay = Fn5039(m, l, e+12)
	a = m.M
	b = m.StepsLeft
	if ay < 0 {
		c = l
		goto c
	}
	az = ay
z:
	m.StepsLeft = b - 1
	bk = Fn6068(m, az, av)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		c = l
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(F) < uint32(G) {
		goto i
	}
	l = l + G
	F = F - G
	goto x
b:
	m.StepsLeft = b
	return
e:
	if p == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn != 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[co].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
j:
	if q == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr != 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[cs].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj != 0 {
		p = ac
		q = ad
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[ck].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	p = ac
	q = ad
	goto e
h:
	ac = 0
	ad = ae
	bg = ab
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	m.StepsLeft = b
	return
q:
	ai = base.B2i32(uint32(ah) <= 23)
	goto r
s:
	aj = 1
	ak = x + aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	x = ak
	C = C + aj
	goto p
l:
	goto A
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	ao = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	r = r + ao
	D = D + ao
	al = bh
	goto t
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if by < 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bz == 58 {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+20))
	w = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bd < w {
		goto D
	}
	if w <= 0 {
		goto E
	}
	if 178956970 < uint32(w) {
		goto F
	}
	be = 1
	X = int32(uint32(w+be)>>(uint(be)%32)) + w
G:
	ce = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cf = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Y = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, ce, X*12)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if Y == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = Y
	ch = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Z = ch
	bf = Y
I:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = Z + 1
	aa = bf + Z*12
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aa))) = 4
	goto b
J:
	aA = 0
	if base.B2i32(c == aA)|base.B2i32(c == h) == aA {
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bp < 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bq == 42 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	m.StepsLeft = b
	return
c:
	m.G0 = e + 16
	goto J
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	m.StepsLeft = b - 1
	as = Fn5039(m, h, e+12)
	a = m.M
	b = m.StepsLeft
	if 0 <= as {
		au = as
		goto w
	}
	c = h
	goto c
i:
	c = 0
	goto c
y:
	ax = aw & 255
	if aq == ax {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	az = ax
	goto z
K:
	aB = c - D
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aC != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bn = Fn5021(m, h, aB)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = bn
N:
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	m.StepsLeft = b
	return
M:
	m.StepsLeft = b - 1
	bl = Fn5506(m, aC, h, aB)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm == 0 {
		d = bl
		goto N
	}
a:
	m.StepsLeft = b
	return
L:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	s = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aE < s {
		goto O
	}
	if s <= 0 {
		goto P
	}
	if 178956970 < uint32(s) {
		goto l
	}
	aF = 1
	H = int32(uint32(s+aF)>>(uint(aF)%32)) + s
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bt = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	I = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, bs, H*12)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if I == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = I
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	J = bv
	K = bw
	aG = I
R:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K + 1
	aH = aG + K*12
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(aH))) = 4
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bx == aI {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
	m.StepsLeft = b
	return
O:
	br = *(*int32)(unsafe.Add(a, uint32(j)+28))
	J = aD
	K = aE
	aG = br
	goto R
P:
	H = 10
	goto Q
C:
	y = 1
	aJ = c + y
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aL = aK - 9
	aM = 0
	if base.B2i32(23 < uint32(aL))|base.B2i32(y<<(uint(aL)%32)&8388627 == aM) == aM {
		ab = y
		goto h
	}
	t = c + 2
	aN = aK
	L = aJ
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = aN&255 - 9
	aP = 0
	if base.B2i32(23 < uint32(aO))|base.B2i32(int32(1)<<(uint(aO)%32)&8388627 == aP) == aP {
		goto T
	}
	i = t - 1
	aR = 50000
	N = 0
	bB = m.G0
	f = bB - 16
	m.G0 = f
	aS = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if aS < N {
		goto U
	}
	aU = aS & 255
	if N == aU {
		g = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	aV = aU
V:
	aW = 0
	m.StepsLeft = b - 1
	bC = Fn6069(m, aV, aW)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		g = i
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aR) < uint32(O) {
		goto m
	}
	n = i + O
	P = aR - O
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= aX {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	m.StepsLeft = b - 1
	aZ = Fn5039(m, n, f+12)
	a = m.M
	b = m.StepsLeft
	if aZ < 0 {
		g = n
		goto d
	}
	a0 = aZ
Y:
	m.StepsLeft = b - 1
	bD = Fn6068(m, a0, aW)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		g = n
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(P) < uint32(Q) {
		goto m
	}
	n = n + Q
	P = P - Q
	goto W
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	aQ = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	t = t + aQ
	aN = bA
	L = L + aQ
	goto S
Z:
	a1 = 0
	if base.B2i32(g == a1)|base.B2i32(i == g) == a1 {
		goto aa
	}
	u = ae
ab:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bI != 120 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bJ != 109 {
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bK != 108 {
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if bL != 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if a5 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	bN = Fn5506(m, a5, 8568525, -1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	o = bN
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b3 == 0 {
		goto ad
	}
ae:
	if u == 0 {
		goto af
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	cb = Fn5653(m, l0, ca, 4, u, o)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		p = o
		q = u
		goto e
	}
	goto b
d:
	m.G0 = f + 16
	goto Z
U:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	m.StepsLeft = b - 1
	aT = Fn5039(m, i, f+12)
	a = m.M
	b = m.StepsLeft
	if 0 <= aT {
		aV = aT
		goto V
	}
	g = i
	goto d
m:
	g = 0
	goto d
X:
	aY = aX & 255
	if N == aY {
		g = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	a0 = aY
	goto Y
aa:
	a2 = g - L
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a3 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	bG = Fn5021(m, i, a2)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	a4 = bG
ah:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	u = a4
	goto ab
ag:
	m.StepsLeft = b - 1
	bE = Fn5506(m, a3, i, a2)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	a4 = bE
	goto ah
ac:
	m.StepsLeft = b - 1
	b0 = Fn5022(m, 8568525)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	o = b0
	goto n
f:
	R = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R < bP {
		goto ai
	}
	ba = R
aj:
	W = ba
	B = 0
o:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bZ <= W {
		ac = B
		ad = u
		bg = y
		goto k
	}
	o = B
	goto n
ai:
	z = 0
	A = R
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(bQ+z+4)))
	if S == d {
		goto al
	}
	if S == 0 {
		goto am
	}
	if d == 0 {
		goto an
	}
	T = S
	U = d
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a6 != bR {
		goto ap
	}
	a7 = 1
	if a6 != 0 {
		T = T + a7
		U = U + a7
		goto ao
	}
	v = 1
g:
	if v != 0 {
		goto aq
	}
	V = A + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V < bY {
		z = z + 8
		A = V
		goto ak
	}
	ba = V
	goto aj
al:
	v = 1
	goto g
am:
	v = 0
	goto g
an:
	v = 0
	goto g
ap:
	v = 0
	goto g
aq:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(bS+z)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if a9 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	bW = Fn5022(m, a8)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	W = A
	B = bW
	goto o
ar:
	m.StepsLeft = b - 1
	bU = Fn5506(m, a9, a8, -1)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	W = A
	B = bU
	goto o
ad:
	b4 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ae
af:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if b6 != 42 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		p = o
		q = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb + 1
	bc = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	b8 = Fn5653(m, l0, b7, 4, bc, o)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		p = o
		q = bc
		goto e
	}
	goto b
D:
	cd = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Z = bd
	bf = cd
	goto I
E:
	X = 10
	goto G
F:
	ab = -1
	goto h
H:
	ab = -1
	goto h
}
func Fn5691(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[60]))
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
	bg = *(*int32)(unsafe.Add(a, _consts[60]))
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
	bi = Fn5100(m, f)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn5484(m, aY, aZ, b0, 18, 0)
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
	Fn5484(m, w, w, w, 18, w)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[60]))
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
	ba = Fn5702(m, l1, j, 2)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	m.StepsLeft = b - 1
	bd = Fn5702(m, l1, j, 1)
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
	bn = Fn5703(m, bm, F)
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
	bv = Fn5703(m, bu, L)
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
	Fn5687(m, l1, bp, 1021, 8739743, au, au)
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
	Fn5687(m, l1, bx, 1001, 8739784, aF, aF)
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
	bR = Fn5110(m, aQ, 8394162, l, d)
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
	bB = Fn5110(m, bA, 8403940, 0, d)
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
	bJ = Fn5110(m, aN, u, l, d)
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
	bE = Fn5110(m, bD, u, 0, d)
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
	bH = Fn5110(m, aN, u, 0, d)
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
	bM = Fn5110(m, bL, 8394162, 0, d)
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
	bP = Fn5110(m, aQ, 8394162, 0, d)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	b2 = *(*int32)(unsafe.Add(a, _consts[59]))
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
func Fn5812(m *base.Module, l0 int32) {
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
	bJ = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bD = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bF = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bH = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bq = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bs = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bB = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bg = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bi = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bo = *(*int32)(unsafe.Add(b, _consts[59]))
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
	ba = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bc = *(*int32)(unsafe.Add(b, _consts[59]))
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
	be = *(*int32)(unsafe.Add(b, _consts[59]))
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
	a0 = *(*int32)(unsafe.Add(b, _consts[59]))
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
	a2 = *(*int32)(unsafe.Add(b, _consts[59]))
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
	a8 = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aU = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aW = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aY = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aO = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aQ = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aS = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aG = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aI = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aM = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aE = *(*int32)(unsafe.Add(b, _consts[59]))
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
	ax = *(*int32)(unsafe.Add(b, _consts[59]))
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
	az = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aC = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aq = *(*int32)(unsafe.Add(b, _consts[59]))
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
	as = *(*int32)(unsafe.Add(b, _consts[59]))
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
	av = *(*int32)(unsafe.Add(b, _consts[59]))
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
	Fn5808(m, c)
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
	Fn5987(m, H)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto ag
ac:
	m.StepsLeft = a - 1
	Fn5987(m, K)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto ad
X:
	m.StepsLeft = a - 1
	Fn5075(m, O)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = a - 1
	Fn5987(m, P)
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
	a6 = *(*int32)(unsafe.Add(b, _consts[59]))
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
	a4 = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bk = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bm = *(*int32)(unsafe.Add(b, _consts[59]))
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
	bw = *(*int32)(unsafe.Add(b, _consts[59]))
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
	Fn5649(m, ag)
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
	bz = *(*int32)(unsafe.Add(b, _consts[59]))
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
	Fn5649(m, ak)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn5890(m *base.Module, l0 int32) {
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
	Fn5809(m, w)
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
	Fn5817(m, l0, ab)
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
	Fn5501(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bl = Fn5499(m)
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
	Fn5987(m, x)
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
	aA = *(*int32)(unsafe.Add(a, _consts[59]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[59]))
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
	aF = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[59]))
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
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn5987(m, K)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[59]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn5650(m, R)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn5987(m, X)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto U
u:
	bh = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bn = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bK = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bu = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bA = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32))(m, bz)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bH = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bF = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn5102(m, aw, 2981)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn6013(m, l0)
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
	Fn6013(m, l0)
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
	aK = *(*int32)(unsafe.Add(a, _consts[63]))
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
	aO = *(*int32)(unsafe.Add(a, _consts[63]))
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
	V = 8443007
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	w = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 42, 3, V, w, w, w, 8744205, e)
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
	bb = *(*int32)(unsafe.Add(a, _consts[60]))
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
	bl = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn6013(m, l0)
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
	aj = 8443007
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aj
	I = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 42, 3, aj, u, I, I, 8744148, e+16)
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
func Fn6139(m *base.Module, l0 int32) int32 {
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
	bM = 8664996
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
	cN = Fn10497(m, aY)
	b = m.M
	a = m.StepsLeft
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	m.StepsLeft = a - 1
	cP = Fn10497(m, cO)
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
	cL = Fn10497(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cM = Fn10497(m, aV)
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
	q = Fn4978(m, (J^-1+g)&-8+24)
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
	Fn4930(m, T)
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
	cm = 8421909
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
	c8 = Fn10497(m, bm)
	b = m.M
	a = m.StepsLeft
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	m.StepsLeft = a - 1
	da = Fn10497(m, c9)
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
	j = Fn4978(m, P&-8+24)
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
	c6 = Fn10497(m, S)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c7 = Fn10497(m, bj)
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
func Fn6266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	bd = Fn4552(m, l0, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[64]))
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
	bk = *(*int32)(unsafe.Add(a, _consts[64]))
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
	aU = Fn4552(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[64]))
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
	Fn6265(m, l0, 0, w, w, aD, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[64]))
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
	Fn6265(m, l0, l1, ay, az, aA, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[64]))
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
	aL = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[15])))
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
	aP = Fn4552(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[64]))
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
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	y = 6
	goto f
N:
	m.StepsLeft = b - 1
	h = Fn4981(m, e, 1, 24)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[16]))
	o = aJ
	goto e
P:
	T = 6
	goto Q
R:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn6269(m, l0, U, c, base.B2i32(aN == -1))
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
	aS = Fn4536(m, l0, Z, c)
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
	Fn6265(m, l0, ai, A, A, ai, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[64]))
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
	Fn6265(m, l0, l1, aX, aY, 0, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[64]))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[15])))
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
	ba = Fn4552(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[64]))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	B = 6
	goto h
ad:
	m.StepsLeft = b - 1
	i = Fn4981(m, f, 1, 24)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	j = Fn10596(m, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4978(m, j&-8+24)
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
	bi = Fn4544(m, l0, 8636866, 4, c)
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
func Fn6343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, c, aS, O int32
	var aT, aU, aV, aW, y, aX, aY, aZ, aa, a0, a1, a2, a3, z, a4, a5 int32
	var ab, a6, ac, P, ad, Q, q, r, R, a7, a8, ae, af, ag, A, B int32
	var a9, ba, bb, s, bc, bd, ah, be, bf, bg, bh, ai, C, aj, ak, al int32
	var S, am, bi, bj, bk, D, bl, f, bm, bn, bo, an, T, ao, U, t int32
	var u, V, bp, bq, ap, aq, ar, E, F, br, bs, bt, g, G, v, bu int32
	var bv, as, bw, bx, by, bz, H, I, at, au, av, W, aw, bA, bB, bC int32
	var J, bD, h, X, K, ax, ay, az, aA, Y, bE, bF, bG, L, bH, i int32
	var N, aB, aC, aD, Z, aE, bI, bJ, bK, bL, bM, bN, w, x, k, bO int32
	var bP, l, j, n, bQ, bR, bS, aF, aG, aH, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, o int32
	e = l2
	p = 0
	aI = m.G0
	d = aI - 128
	m.G0 = d
	if l1 == p {
		goto j
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aJ != 8 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = l0
	m.StepsLeft = b - 1
	Fn10345(m, 8493609, 8192, 8597905, d+112)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[17]))
	if aL != 0 {
		goto k
	}
j:
	m.StepsLeft = b - 1
	aM = Fn1383(m, l1, d+124)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == -1 {
		o = p
		goto b
	}
	if e != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aQ = Fn4986(m, 1, 80)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = aQ
r:
	if c == 0 {
		goto s
	}
	O = 32768
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3095
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3096
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c
	if e != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aV = Fn4970(m, 32768)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	y = aV
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	if y == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if e != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	a2 = Fn4978(m, aa)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	z = a2
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	if z == 0 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	ac = 8540525
	P = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad == P {
		A = ac
		B = P
		goto g
	}
	Q = l0 + 1
	q = ac
	r = ad
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R == 0 {
		goto A
	}
	if r == R {
		goto l
	}
	m.StepsLeft = b - 1
	a7 = Fn10497(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a8 = Fn10497(m, R)
	a = m.M
	b = m.StepsLeft
	if a7 == a8 {
		goto l
	}
	A = q
	B = r
g:
	m.StepsLeft = b - 1
	a9 = Fn10497(m, B)
	a = m.M
	b = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	m.StepsLeft = b - 1
	bb = Fn10497(m, ba)
	a = m.M
	b = m.StepsLeft
	if a9-bb == 0 {
		goto B
	}
	an = 8540562
	T = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ao == T {
		E = an
		F = T
		goto h
	}
	U = l0 + 1
	t = an
	u = ao
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if V == 0 {
		goto D
	}
	if u == V {
		goto m
	}
	m.StepsLeft = b - 1
	bp = Fn10497(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bq = Fn10497(m, V)
	a = m.M
	b = m.StepsLeft
	if bp == bq {
		goto m
	}
	E = t
	F = u
h:
	m.StepsLeft = b - 1
	br = Fn10497(m, F)
	a = m.M
	b = m.StepsLeft
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	m.StepsLeft = b - 1
	bt = Fn10497(m, bs)
	a = m.M
	b = m.StepsLeft
	if br-bt != 0 {
		goto E
	}
	g = 9
	G = -15
	v = -1
	if l1 == 0 {
		l = v
		j = G
		n = g
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bu - 4 {
	case 0:
		goto F
	case 1, 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	default:
	}
	m.StepsLeft = b - 1
	Fn10345(m, 8493609, 2, 8588935, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	l = v
	j = G
	n = g
c:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	m.StepsLeft = b - 1
	bQ = Fn6316(m, c, l, 8, j, n, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+77)) = uint8(bS)
	aF = bQ
	aG = 10605400
J:
	if aF == 0 {
		goto K
	}
E:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4930(m, aH)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4930(m, bV)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
M:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
k:
	o = 0
b:
	m.G0 = d + 128
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	aO = Fn5008(m, 1, 80)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = aO
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 80
	m.StepsLeft = b - 1
	Fn10345(m, 8493609, 2, 8447676, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	o = p
	goto b
t:
	m.StepsLeft = b - 1
	aT = Fn4928(m, 32768)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	y = aT
	goto u
v:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aX
	m.StepsLeft = b - 1
	Fn10345(m, 8493609, 2, 8447676, d+16)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if e != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	o = p
	goto b
N:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	o = p
	goto b
w:
	m.StepsLeft = b - 1
	a0 = Fn4928(m, aa)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = a0
	goto x
n:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a4
	m.StepsLeft = b - 1
	Fn10345(m, 8493609, 2, 8447676, d+32)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if e != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn4930(m, ab)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto M
O:
	m.StepsLeft = b - 1
	Fn10608(m, ab)
	a = m.M
	b = m.StepsLeft
	goto n
K:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+124))
	m.StepsLeft = b - 1
	bY = Fn1382(m, aG, c, e, 1, bX)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	o = bY
	goto b
P:
	A = af
	B = P
	goto g
A:
	A = q
	B = r
	goto g
l:
	ae = 1
	af = q + ae
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ag != 0 {
		Q = Q + ae
		q = af
		r = ag
		goto z
	}
	goto P
B:
	s = -15
	if l1 == 0 {
		f = s
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bc - 7 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		f = s
	}
d:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+77)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	m.StepsLeft = b - 1
	bn = Fn2092(m, c, f)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aF = bn
	aG = 10605384
	goto J
o:
	m.StepsLeft = b - 1
	C = Fn4501(m, ai, 8400776, 6)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		f = s
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aj == 12 {
		goto S
	}
	S = C
	am = aj
T:
	if am == 4 {
		goto U
	}
	m.StepsLeft = b - 1
	bj = Fn4660(m, S, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	D = bj
V:
	if 4294967232 < uint32(D-48) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = D
	m.StepsLeft = b - 1
	Fn10345(m, 8493609, 2, 8693553, d+48)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	f = s
	goto d
R:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+56))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ai = bg
	goto o
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = bd
	goto o
S:
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if al == 0 {
		f = s
		goto d
	}
	S = ak
	am = al
	goto T
U:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	D = bi
	goto V
W:
	f = D
	goto d
X:
	E = aq
	F = T
	goto h
D:
	E = t
	F = u
	goto h
m:
	ap = 1
	aq = t + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ar != 0 {
		U = U + ap
		t = aq
		u = ar
		goto C
	}
	goto X
e:
	if 4294967284 < uint32(k-10) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	m.StepsLeft = b - 1
	Fn10345(m, 8493609, 2, 8693621, d - -64)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	l = v
	j = w
	n = x
	goto c
G:
	m.StepsLeft = b - 1
	bM = Fn4660(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	w = G
	x = g
	k = bM
	goto e
F:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = G
	x = g
	k = bL
	goto e
f:
	X = -15
	m.StepsLeft = b - 1
	K = Fn4501(m, H, 8400776, 6)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		i = X
		goto i
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ax == 12 {
		goto Z
	}
	aA = ax
	Y = K
aa:
	if aA == 4 {
		goto ab
	}
	m.StepsLeft = b - 1
	bF = Fn4660(m, Y, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	L = bF
ac:
	if 4294967248 < uint32(L-32) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = L
	m.StepsLeft = b - 1
	Fn10345(m, 8493609, 2, 8693553, d+80)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	i = X
i:
	m.StepsLeft = b - 1
	N = Fn4501(m, H, 8511524, 5)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		l = v
		j = i
		n = h
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if aB == 12 {
		goto ae
	}
	Z = N
	aE = aB
af:
	if aE == 4 {
		goto ag
	}
	m.StepsLeft = b - 1
	bJ = Fn4660(m, Z, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	w = i
	x = h
	k = bJ
	goto e
p:
	m.StepsLeft = b - 1
	I = Fn4501(m, H, 8393370, 6)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		h = g
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if at == 12 {
		goto ah
	}
	W = I
	aw = at
ai:
	if aw == 4 {
		goto aj
	}
	m.StepsLeft = b - 1
	bB = Fn4660(m, W, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	J = bB
ak:
	if 4294967286 < uint32(J-10) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = J
	m.StepsLeft = b - 1
	Fn10345(m, 8493609, 2, 8693507, d+96)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	h = g
	goto f
I:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(as)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+56))
	m.StepsLeft = b - 1
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	H = by
	goto p
H:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = bv
	goto p
ah:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if av == 0 {
		h = g
		goto f
	}
	W = au
	aw = av
	goto ai
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	J = bA
	goto ak
al:
	h = J
	goto f
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if az == 0 {
		i = X
		goto i
	}
	aA = az
	Y = ay
	goto aa
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	L = bE
	goto ac
ad:
	i = L
	goto i
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+8)))
	if aD == 0 {
		l = v
		j = i
		n = h
		goto c
	}
	Z = aC
	aE = aD
	goto af
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = i
	x = h
	k = bI
	goto e
Y:
	l = k
	j = w
	n = x
	goto c
L:
	m.StepsLeft = b - 1
	Fn10608(m, aH)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn10608(m, bT)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn6900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, l, z, as, A, i, at, B, n, au, av, aw, ax, ay, az int32
	var aA, C, D, aB, e, c, aC, aD, aE, aF, aG, E, F, G, H, aH int32
	var aI, aJ, aK, j, aL, aM, I, J, K, o, aN, aO, L, k, f, N int32
	var aP, aQ, O, aR, P, Q, aS, aT, aU, aV, p, R, aW, aX, aY, S int32
	var aZ, T, U, a0, g, V, W, q, r, X, Y, Z, s, aa, ab, a1 int32
	var a2, ac, a3, ad, t, ae, af, a4, a5, ag, a6, ah, ai, u, aj, v int32
	var ak, a7, a8, h, a9, ba, bb, bc, bd, be, bf, w, al, am, bg, bh int32
	var bi, an, bj, bk, bl, ao, bm, bn, bo, bp, d, bq, br, bs, ap, aq int32
	var ar int32
	_, _ = aN, bf
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	l = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if l == 1 {
		goto q
	}
	z = 0
r:
	if z == 0 {
		goto s
	}
	i = x
t:
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch at - 2 {
	case 0:
		goto b
	case 1:
		goto u
	default:
	}
e:
	m.StepsLeft = b - 1
	ax = Fn6905(m, i)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto v
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aA&1 != 0 {
		goto w
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ap = br
x:
	if ap == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if aq != 0 {
		goto y
	}
	ar = l1
z:
	m.StepsLeft = b
	return ar
q:
	z = x
	goto r
s:
	if l == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(as+l<<2-4)))
	if A == 0 {
		goto b
	}
	i = A
	goto t
u:
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(B-128) <= 4 {
		goto A
	}
	if B != 16 {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if av&1 != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aw != 177 {
		goto e
	}
	goto b
A:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if au&1 == 0 {
		goto B
	}
	if n != 2 {
		goto e
	}
	goto b
B:
	if base.B2i32(n == 118)|base.B2i32(n == 127) != 0 {
		goto e
	}
	goto b
k:
	if D == 1 {
		goto b
	}
	aB = m.G0
	e = aB - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aC&1 != 0 {
		goto C
	}
	switch c - 91 {
	case 0, 1, 2, 3, 4, 5, 6, 9, 11, 14, 22, 25, 32, 33:
		goto d
	case 7, 8, 10, 12, 13, 15, 16, 17, 18, 19, 20, 21, 23, 24, 26, 27, 28, 29, 30, 31:
		goto g
	default:
	}
	E = c - 28
	if int32(1)<<(uint(E)%32)&260114717 != 0 {
		goto D
	}
	F = 0
E:
	if F != 0 {
		goto d
	}
	G = c - 150
	if int32(1)<<(uint(G)%32)&292684545 != 0 {
		goto F
	}
	H = 0
G:
	if base.B2i32(uint32(c-191) < 4)|H != 0 {
		goto d
	}
	switch c - 2 {
	case 0:
		goto H
	case 1:
		goto g
	case 2:
		goto I
	case 3:
		goto J
	default:
	}
	switch c - 141 {
	case 0, 4:
		goto d
	case 1, 2, 3:
		goto g
	default:
	}
	if base.B2i32(c == 22)|base.B2i32(c == 84)|base.B2i32(c == 136) != 0 {
		goto d
	}
g:
	m.StepsLeft = b - 1
	aH = Fn6899(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = aH
c:
	m.G0 = e + 16
	ap = d
	goto x
a:
	m.StepsLeft = b
	return 0
v:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	D = az
	goto k
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if C != 2 {
		D = C
		goto k
	}
	goto b
h:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if bn == 0 {
		goto K
	}
L:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(bp)+144)) = 3
	d = 1
	goto c
i:
	m.StepsLeft = b - 1
	ao = Fn6914(m, l2, e+8)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = ao
	if ao == 0 {
		d = S
		goto c
	}
	goto h
I:
	m.StepsLeft = b - 1
	bk = Fn6915(m, l2, l1, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		d = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = 2
	goto h
J:
	m.StepsLeft = b - 1
	Fn6904(m, l2, l1, 35)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	d = 1
	goto c
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a3 != 84 {
		goto j
	}
	ad = l1 + 24
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	if t != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	a4 = Fn6899(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	an = a4
O:
	d = an
	goto c
C:
	if base.B2i32(c == 32)|base.B2i32(c == 145) != 0 {
		goto d
	}
	if c == 161 {
		goto P
	}
	m.StepsLeft = b - 1
	aF = Fn6898(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto c
P:
	m.StepsLeft = b - 1
	aD = Fn6897(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
	goto c
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aJ != 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	m.StepsLeft = b - 1
	aU = Fn6735(m, l1, e+8, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	p = aU
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = p
	if p != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R == 0 {
		goto S
	}
	S = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+41)))
	if aZ != S {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = R + T
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	g = T
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == U {
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a0 == V {
		goto U
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[66]))))
	if a1 == 2 {
		ac = 1
		goto l
	}
m:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+41)) = uint8(a2)
	goto i
D:
	F = base.B2i32(uint32(E) <= 27)
	goto E
F:
	H = base.B2i32(uint32(G) <= 28)
	goto G
Q:
	m.StepsLeft = b - 1
	Fn6904(m, l2, l1, 2)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	j = e + 8
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = I - (J + K) + J*3
	m.StepsLeft = b - 1
	aN = Fn2567(m, j, aM, o)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L == 0 {
		Q = 2
		goto V
	}
	k = K
	f = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(I) {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+o))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	Q = P
V:
	p = Q
	goto R
X:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N != 0 {
		goto Y
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aP)
	aQ = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aQ)
	O = f + 3
Z:
	k = k + 1
	f = O
	goto W
Y:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(N)
	O = f + 1
	goto Z
S:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	m.StepsLeft = b - 1
	Fn2570(m, e+8, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = 1
	goto c
l:
	g = g + ac
	goto T
U:
	if uint32(U-g) < 3 {
		goto m
	}
	W = 3
	q = g
	r = 10324544
	X = W
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Y == Z {
		goto ab
	}
	ab = Y - Z
ac:
	if ab != 0 {
		goto m
	}
	ac = W
	goto l
ab:
	s = 1
	aa = X - s
	if aa != 0 {
		q = q + s
		r = r + s
		X = aa
		goto aa
	}
	ab = 0
	goto ac
j:
	ag = 0
	m.StepsLeft = b - 1
	Fn6904(m, l2, l1, ag)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	u = ag
	aj = ai
	v = base.B2i32(ai == 0)
	ak = ah
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto ad
	}
	h = u
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a9 == 3 {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	bb = Fn6905(m, h)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bd == 2 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	bf = Fn2339(m, be)
	a = m.M
	b = m.StepsLeft
	w = 0
	al = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if am == w {
		h = w
		goto ae
	}
	u = w
	aj = am
	v = 0
	ak = al
	goto n
N:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ae == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	switch af - 6 {
	case 0, 4:
		goto j
	case 1, 2, 3:
		goto o
	default:
	}
	if af == 29 {
		goto j
	}
o:
	ad = t + 28
	goto M
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+aj<<2-4)))
	u = a8
	v = 1
	goto n
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	an = bh
	goto O
f:
	goto ah
af:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(ba-128) < 5 {
		goto f
	}
	goto ag
K:
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = 16
	goto L
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aq
	ar = 0
	goto z
}
func Fn7097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aK, f, aL, aM, O, aN, C, o, P, h, k, l, Q, R, S, D int32
	var r, T, U, aO, V, W, X, Y, Z, aa, aP, ab, aQ, aR, s, t int32
	var u, aS, aT, E, aU, aV, F, G, ac, ad, ae, aW, af, ag, p, v int32
	var ah, ai, aX, H, c, d, e, aj, aY, aZ, a0, a1, ak, a2, a3, a4 int32
	var a5, al, a6, a7, am, a8, a9, n, ba, bb, an, bc, bd, be, bf, ao int32
	var bg, bh, i, w, ap, bi, bj, x, bk, bl, aq, ar, I, as, g, at int32
	var au, av, aw, y, J, K, L, ax, q, ay, az, aA, aB, N, aC, aD int32
	var aE, z, A, bm, aF, bn, bo, bp, bq, br, aG, aH, aI, bs, bt, bu int32
	var bv, aJ, bw, bx, B, by, j int32
	aK = m.G0
	f = aK - 16
	m.G0 = f
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if base.B2i32(aL != 1)|base.B2i32(uint32(l3) < uint32(l2+3)) != 0 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if aM != 43 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	if O != 63 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 13
	C = 1
	o = l2 + 2
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 0
	h = P
	k = P
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = k + o
	if base.B2i32(k == 6)|base.B2i32(uint32(l3) <= uint32(l)) != 0 {
		goto k
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[68]))))
	if R == 255 {
		goto B
	}
	h = h<<4 | R
	k = k + 1
	goto A
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return j
f:
	m.StepsLeft = a - 1
	u = Fn7076(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if base.B2i32(u == 0)|base.B2i32(uint32(l3) <= uint32(u)) != 0 {
		goto l
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aT != 40 {
		goto l
	}
	E = u + 1
	aU = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if aU != 3 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	F = aV
	G = 10783264
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[69]))))
	ae = 0
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(aW)+uint32(_consts[69]))))
	if base.B2i32(ac == ae)|base.B2i32(ad != af) == ae {
		goto D
	}
	if base.B2i32(af == ad) == 0 {
		goto m
	}
	p = E
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l3) <= uint32(p) {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ah = 2
	if base.B2i32(uint32(v-9) < uint32(ah))|base.B2i32(uint32(v-12) < uint32(ah)) != 0 {
		goto n
	}
	switch v - 32 {
	case 0:
		goto n
	case 1:
		goto F
	case 2:
		goto g
	default:
	}
	if v == 39 {
		goto g
	}
F:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = ai
	aX = 0
	*(*uint8)(unsafe.Add(b, uint32(ai))) = uint8(aX)
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = p
	H = p
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = H
	d = H
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(l3) {
		goto H
	}
	ak = c - d
	if 0 < ak {
		goto I
	}
J:
	a4 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6730(m, a4, c, 3)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	x = c
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 7
	m.StepsLeft = a - 1
	bk = Fn7068(m, l0, l1, x)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	j = bk
	goto c
x:
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(O)+uint32(_consts[68]))))
	if aN == 255 {
		goto f
	}
	goto y
K:
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = s
	j = t
	goto c
d:
	goto K
L:
	if C == 0 {
		s = h
		t = l
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = h
	aa = k + o
	if uint32(l3) < uint32(aa+2) {
		s = h
		t = l
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aP != 45 {
		s = h
		t = l
		goto d
	}
	ab = aa + 1
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(aQ)+uint32(_consts[68]))))
	if aR != 255 {
		C = 0
		o = ab
		goto z
	}
	s = h
	t = l
	goto d
k:
	goto L
B:
	if (C^-1|base.B2i32(Q != 63))&1 != 0 {
		goto k
	}
	S = l3 - o
	D = -5
	r = k + 1
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == S {
		V = S - k
		W = l3
		goto N
	}
	T = 1
	U = r + T
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(r+o))))
	if aO == 63 {
		goto O
	}
P:
	V = D + 6
	W = U + o - 1
N:
	X = V << 2
	Y = h << (uint(X) % 32)
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = Y
	Z = -1
	s = int32(int64(Y) | int64(int32(int64(Z<<(uint(X)%32))^int64(Z))))
	t = W
	goto d
O:
	if r != 6 {
		D = D + T
		r = U
		goto M
	}
	goto P
b:
	j = 0
	goto c
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 1
	j = u
	goto c
a:
	m.StepsLeft = a
	return 0
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 2
	j = E
	goto c
D:
	ag = 1
	F = F + ag
	G = G + ag
	goto C
n:
	p = p + 1
	goto E
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 2
	j = E
	goto c
o:
	m.StepsLeft = a - 1
	B = Fn7073(m, l0, n, l3)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = B
	if B != 0 {
		c = B
		d = B
		goto h
	}
	goto b
p:
	m.StepsLeft = a - 1
	bw = Fn7098(m, l0, l1, aJ, l3)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	j = bw
	goto c
e:
	aI = c - d
	if 0 < aI {
		goto Q
	}
q:
	bu = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6730(m, bu, c, 5)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aJ = c
	goto p
r:
	aH = c + 1
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = aH
	c = aH
	d = aG
	goto h
s:
	if base.I32_extend8_s(e) < 0 {
		goto R
	}
	if base.B2i32(uint32(e) < 9)|base.B2i32(uint32((e-14)&255) < 18) != 0 {
		goto e
	}
	aG = d
	goto r
S:
	if e != 127 {
		goto s
	}
	goto e
t:
	ao = c - d
	if 0 < ao {
		goto T
	}
U:
	i = c + 1
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) < uint32(l3) {
		goto W
	}
	bi = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6730(m, bi, i, 3)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	x = i
	goto i
u:
	if e != 92 {
		goto X
	}
	am = c - d
	if 0 < am {
		goto Y
	}
Z:
	n = c + 1
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	if uint32(l3) <= uint32(n) {
		goto aa
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(13 < uint32(an))|base.B2i32(int32(1)<<(uint(an)%32)&13312 == 0) != 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6730(m, bc, n, 6)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	be = Fn7098(m, l0, l1, n, l3)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = be
	goto c
H:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 13 < uint32(e) {
		goto u
	}
	if e != 0 {
		goto ab
	}
	aj = c - d
	if 0 < aj {
		goto ac
	}
ad:
	m.StepsLeft = a - 1
	a0 = Fn7066(m, l0, 8388622, 3)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto b
	}
	aG = c + 1
	goto r
ab:
	if int32(1)<<(uint(e)%32)&13824 != 0 {
		goto t
	}
	if e != 11 {
		goto u
	}
	goto e
ac:
	m.StepsLeft = a - 1
	aY = Fn7066(m, l0, d, aj)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto b
	}
	goto ad
I:
	m.StepsLeft = a - 1
	a2 = Fn7066(m, l0, d, ak)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto b
	}
	goto J
X:
	switch e - 32 {
	case 0:
		goto t
	case 1, 3, 4, 5, 6:
		goto s
	case 2, 7, 8:
		goto e
	case 9:
	default:
		goto S
	}
	al = c - d
	if 0 < al {
		goto ae
	}
af:
	x = c + 1
	goto i
ae:
	m.StepsLeft = a - 1
	a6 = Fn7066(m, l0, d, al)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto b
	}
	goto af
Y:
	m.StepsLeft = a - 1
	a8 = Fn7066(m, l0, d, am)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto b
	}
	goto Z
aa:
	ba = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6730(m, ba, n, 6)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto o
T:
	m.StepsLeft = a - 1
	bg = Fn7066(m, l0, d, ao)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto b
	}
	goto U
ag:
	i = i + 1
	goto V
W:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ap = 2
	if base.B2i32(uint32(w-9) < uint32(ap))|base.B2i32(uint32(w-12) < uint32(ap))|base.B2i32(w == 32) != 0 {
		goto ag
	}
	if w != 41 {
		aJ = i
		goto p
	}
	x = i + 1
	goto i
R:
	aq = f + 12
	ar = 1
	I = *(*int32)(unsafe.Add(b, uint32(aq)))
	as = I + ar
	g = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if uint32(g) <= 223 {
		goto ah
	}
	if uint32(g) <= 239 {
		goto ai
	}
	if 244 < uint32(g) {
		goto v
	}
	if g == 244 {
		goto aj
	}
	av = 191
ak:
	if g == 240 {
		goto al
	}
	aw = 128
am:
	y = 3
	J = av
	K = aw
	L = 7
w:
	ax = L & g
	q = as
	ay = y
	az = J
	aA = K
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = 2097151
	if uint32(l3) <= uint32(q) {
		z = aB
		A = q
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if base.B2i32(uint32(N) < uint32(aA))|base.B2i32(uint32(az) < uint32(N)) != 0 {
		z = aB
		A = q
		goto j
	}
	aC = N&63 | ax<<6
	aD = 1
	aE = ay - aD
	if aE != 0 {
		ax = aC
		q = q + aD
		ay = aE
		az = 191
		aA = 128
		goto an
	}
	z = aC
	A = I + y + 1
j:
	*(*int32)(unsafe.Add(b, uint32(aq))) = A
	if z != 2097151 {
		goto ao
	}
	aF = c - d
	if 0 < aF {
		goto ap
	}
aq:
	m.StepsLeft = a - 1
	bp = Fn7066(m, l0, 8388622, 3)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(b, uint32(f)+12))
	H = br
	goto G
v:
	z = 2097151
	A = as
	goto j
ah:
	if uint32(g) < 194 {
		goto v
	}
	y = ar
	J = 191
	K = 128
	L = 31
	goto w
ai:
	if g == 237 {
		goto ar
	}
	at = 191
as:
	if g == 224 {
		goto at
	}
	au = 128
au:
	y = 2
	J = at
	K = au
	L = 15
	goto w
ar:
	at = 159
	goto as
at:
	au = 160
	goto au
aj:
	av = 143
	goto ak
al:
	aw = 144
	goto am
ao:
	bm = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = bm
	goto h
ap:
	m.StepsLeft = a - 1
	bn = Fn7066(m, l0, d, aF)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto b
	}
	goto aq
Q:
	m.StepsLeft = a - 1
	bs = Fn7066(m, l0, d, aI)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto b
	}
	goto q
	goto q
}
func Fn7273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, e, ao, B, C, ap, aq, p, j, D, ar, as, at, au, E, F int32
	var av, aw, ax, d, c, q, ay, G, H, az, I, J, K, aA, aB, aC int32
	var aD, L, N, r, aE, O, aF, s, aG, aH, aI, P, t, Q, R, S int32
	var T, aJ, aK, U, V, aL, aM, aN, u, aO, aP, aQ, f, aR, W, aS int32
	var aT, aU, aV, v, aW, X, Y, aX, Z, aY, aa, aZ, a0, a1, ab, w int32
	var a2, a3, a4, ac, a5, ad, k, a6, a7, a8, a9, ae, ba, x, bb, bc int32
	var bd, be, af, ag, bf, bg, ah, bh, ai, bi, aj, l, bj, bk, bl, bm int32
	var ak, bn, y, bo, bp, bq, br, bs, bt, z, h, bu, n, bv, bw, bx int32
	var by, bz, A, i, al, bA, o, bB, bC, bD, bE, g, bF, am, bG int32
	_, _ = aG, aS
	an = m.G0
	e = an - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto o
	}
	B = 12720360
p:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = e + 92
	m.StepsLeft = b - 1
	ap = Fn709(m, ao, 8719291, e - -64)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = p - 16
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if D == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+92))
	E = *(*int32)(unsafe.Add(a, uint32(au)))
	F = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if F == 0 {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if l2 != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (base.B2i32(14 < uint32(P))|int32(base.Ui32(int32(10855))>>(uint(P)%32)))&1 == 0 {
		goto t
	}
	t = p - 12
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q != 0 {
		goto u
	}
v:
	S = 10786296
w:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	m.StepsLeft = b - 1
	aJ = Fn7274(m, d, c, T, 1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto x
	}
	if q == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(U-16)))
	if V == 0 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if d != aO {
		goto A
	}
	if u != c {
		f = u
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = aQ
e:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aR != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if W == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aS = Fn5423(m, c, W)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn7270(m, c, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if v == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	X = aW + 1
	if X == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = X
g:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f != 0 {
		goto B
	}
	if Y != 0 {
		goto C
	}
D:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch af - 2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	if af == 11 {
		goto G
	}
h:
	m.StepsLeft = b - 1
	y = Fn5432(m, d, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn7635(m, bp, y)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = y
c:
	m.StepsLeft = b - 1
	Fn7586(m, g, l1, j)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
b:
	m.G0 = e + 96
	m.StepsLeft = b
	return
o:
	B = 12720408
	goto p
a:
	m.StepsLeft = b
	return
q:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
r:
	av = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aw
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, e+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
s:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = 1
	H = base.I32_rotl(ay-G, int32(31))
	if (base.B2i32(6 < uint32(H))|int32(base.Ui32(int32(14))>>(uint(H)%32)))&G != 0 {
		goto H
	}
	I = 0
	if q != 0 {
		goto I
	}
	L = I
J:
	N = p - 12
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if r == 0 {
		s = I
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	O = aE + 1
	if O == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	s = aF
i:
	m.StepsLeft = b - 1
	aG = Fn7213(m, s, c, d, L)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7586(m, c, l1, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
H:
	m.StepsLeft = b - 1
	Fn6548(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
I:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if K != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(K)))
		L = aD
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aB
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, e+32)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
K:
	s = r
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R != 0 {
		S = R
		goto w
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	f = 0
	goto e
z:
	aL = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aM
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, e+48)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn6548(m, 8, T)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	am = 0
	m.StepsLeft = b - 1
	Fn4470(m, am, 8562133, am)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
L:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto M
	}
N:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn7637(m, bD, i, bz)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	g = i
	goto c
G:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto O
	}
P:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn7637(m, bx, h, bt)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	g = h
	goto c
Q:
	m.StepsLeft = b - 1
	Fn7586(m, c, l1, j)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
R:
	m.StepsLeft = b - 1
	Fn7586(m, c, l1, j)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
B:
	if Y != 0 {
		goto S
	}
T:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch Z - 2 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	if Z == 11 {
		goto L
	}
j:
	m.StepsLeft = b - 1
	x = Fn5430(m, f, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn7635(m, bc, x)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = x
	goto c
S:
	m.StepsLeft = b - 1
	Fn5434(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto T
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ac != 0 {
		goto W
	}
	ad = 0
X:
	m.StepsLeft = b - 1
	k = Fn5469(m, a3, a4, ad)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a7 == 16 {
		goto k
	}
	if k == c {
		goto R
	}
	m.StepsLeft = b - 1
	Fn5434(m, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6186(m, k)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	ae = Fn5430(m, f, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ae != 0 {
		g = ae
		goto c
	}
	goto d
V:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aY != 3 {
		goto Y
	}
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ab != 0 {
		goto aa
	}
ab:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w == 0 {
		g = c
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if a2 != f {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	g = c
	goto c
Y:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aa == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aZ != 3 {
		goto j
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = c
	goto ab
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = a5
	goto X
C:
	m.StepsLeft = b - 1
	Fn5434(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto D
E:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ai != 0 {
		goto ac
	}
	aj = 0
ad:
	m.StepsLeft = b - 1
	l = Fn5469(m, d, bh, aj)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bk == 16 {
		goto l
	}
	if l == c {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn5434(m, l)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6186(m, l)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	ak = Fn5432(m, d, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ak == 0 {
		goto d
	}
	g = ak
	goto c
F:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ag == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bf != 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bg != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
		*(*int32)(unsafe.Add(a, uint32(ah)+24)) = c
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	g = c
	goto c
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = bi
	goto ad
O:
	if z == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = h
af:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = z
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bu
	n = h
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n == bv {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)+24))
	n = bw
	goto ag
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	goto af
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto P
m:
	goto ah
M:
	if A == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = i
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = A
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bA
al:
	o = i
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = d
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o == bB {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)+24))
	o = bC
	goto am
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	goto al
an:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto N
n:
	goto an
}
func Fn7465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	N = 12720360
p:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 116
	m.StepsLeft = b - 1
	aB = Fn709(m, az, 8608589, c+16)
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
	A = Fn5464(m, p)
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
	e = Fn5610(m, aY, d)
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
	g = 10397548
	h = 0
c:
	if l3 != 0 {
		goto E
	}
	av = 12720752
F:
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	bz = Fn718(m, l1, by)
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
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = 10610848
d:
	m.StepsLeft = b - 1
	Fn5523(m, e)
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
	N = 12720408
	goto p
a:
	m.StepsLeft = b
	return
q:
	P = 0
	m.StepsLeft = b - 1
	Fn4470(m, P, 8403800, P)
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
	Fn10345(m, R, 2, 8469106, R)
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
	Fn4470(m, Q, 8469106, Q)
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
	Fn4470(m, Y, 8415414, Y)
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
	Fn4470(m, 0, 8623891, c)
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
	Fn6530(m, c+80, aR+8, p, 0)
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
	Fn6531(m, c+96)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[17]))
	if a3 != 0 {
		goto b
	}
	ab = 0
	m.StepsLeft = b - 1
	Fn4470(m, ab, 8493487, ab)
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
	j = Fn10596(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4978(m, j&-8+24)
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
	ad = 10397548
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
	D = Fn4508(m, ae)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = D
	m.StepsLeft = b - 1
	a6 = Fn4515(m, D)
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
	Fn4647(m, c+80)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5523(m, e)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l1)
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
	bp = Fn4551(m, ar, c - -64)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, _consts[64]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[17]))
	if bb != 0 {
		g = t
		h = u
		goto c
	}
	m.StepsLeft = b - 1
	Fn6547(m, 9, 8685802, 1)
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
	Fn7586(m, F, c+48, al)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn7645(m, F, i, c - -64, bi-16)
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
	aj = Fn7478(m, v, ah)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		al = aj
		goto m
	}
	goto af
ah:
	m.StepsLeft = b - 1
	Fn7586(m, i, c - -64, aq)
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
	ao = Fn7478(m, w, am)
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
	av = 12720800
	goto F
}
func Fn7669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ap, j, aq, k, ar, as, at, au, l, Y, F, av, t, aw, ax int32
	var ay, az, u, v, w, x, n, d, G, aA, aB, aC, Z, o, g, H int32
	var aa, ab, f, I, J, K, ac, aD, ad, y, L, aE, aF, aG, N, O int32
	var aH, P, aI, aJ, aK, ae, z, A, af, p, ag, Q, aL, aM, R, aN int32
	var aO, aP, S, ah, T, U, q, B, V, C, ai, aj, aQ, ak, al, h int32
	var r, aR, s, am, aS, aT, an, W, D, E, ao, i, X, aU, aV, aW int32
	var aX, c int32
	e = 0
	ap = m.G0
	j = ap - 16
	m.G0 = j
	if l2 == e {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	k = Fn4501(m, aq, 8560225, 9)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		l = e
		goto f
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ar == 4 {
		goto o
	}
	m.StepsLeft = b - 1
	at = Fn4660(m, k, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	l = at
f:
	Y = 0
	F = base.B2i32(k == Y)
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	t = Fn4501(m, av, 8560215, 9)
	a = m.M
	b = m.StepsLeft
	if t == Y {
		u = F
		v = l
		w = e
		x = e
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aw == 4 {
		goto p
	}
	m.StepsLeft = b - 1
	ay = Fn4660(m, t, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	u = F
	v = l
	w = ay
	x = 1
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if d == 0 {
		goto q
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Z
	o = Z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != d {
		goto s
	}
	L = 0
	aE = *(*int32)(unsafe.Add(a, _consts[17]))
	if aE != 0 {
		c = L
		goto a
	}
	if l1&268435456 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = L
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
n:
	u = 1
	v = e
	w = e
	x = e
	goto e
o:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	l = as
	goto f
b:
	m.StepsLeft = b
	return 0
p:
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	u = F
	v = l
	w = ax
	x = 1
	goto e
q:
	G = 0
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
	if aA != 0 {
		c = G
		goto a
	}
	if l1&268435456 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = G
	goto a
v:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = G
	goto a
x:
	N = 0
	switch H - 43 {
	case 0:
		S = e
		goto g
	default:
	case 2:
		goto y
	case 5:
		goto z
	}
	q = g + 17
	B = H
	V = g + 16
	C = e
h:
	ai = ac + 16
	if base.B2i32(8 < uint32((B-49)&255))|base.B2i32(uint32(ai) <= uint32(V)) != 0 {
		goto c
	}
	aj = d - q
	if 10 < aj-J {
		goto c
	}
	if aj == K {
		goto A
	}
B:
	ak = (B - 48) & 255
	if C != 0 {
		goto C
	}
	al = ak
D:
	h = al
	r = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) <= uint32(r) {
		i = h
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = (aR - 48) & 255
	if 9 < uint32(s) {
		goto c
	}
	am = r + 1
	if C == 0 {
		goto E
	}
	aT = base.I32_div_u_s(-2147483648-s, int32(10))
	if h < 0-aT {
		goto c
	}
	h = h*10 - s
	r = am
	goto i
s:
	g = o + n
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	aa = H - 9
	if int32(1)<<(uint(aa)%32)&8388631 != 0 {
		goto F
	}
	ab = 0
G:
	if ab != 0 {
		goto H
	}
	f = o
	I = n
	J = -16 - n
	K = -6 - n
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = I + d
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ac+15))))
	ad = aD - 9
	if base.B2i32(23 < uint32(ad))|base.B2i32(int32(1)<<(uint(ad)%32)&8388631 == 0) != 0 {
		goto x
	}
	y = 1
	f = f + y
	I = I - y
	J = J + y
	K = K + y
	goto I
F:
	ab = base.B2i32(uint32(aa) <= 23)
	goto G
H:
	o = o + 1
	goto r
t:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = L
	goto a
J:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	c = 0
	goto a
c:
	X = 0
	aU = *(*int32)(unsafe.Add(a, _consts[17]))
	if aU != 0 {
		c = X
		goto a
	}
	if l1&268435456 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = X
	goto a
d:
	if (u^-1)&base.B2i32(i < v) != 0 {
		goto c
	}
	if x&base.B2i32(w < i) == 0 {
		goto J
	}
	goto c
j:
	D = N
	E = W
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(an+W) <= uint32(E) {
		i = D
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ao&248 != 48 {
		goto c
	}
	if uint32(D) < 536870912 {
		D = (ao-48)&255 | D<<3
		E = E + 1
		goto M
	}
	goto c
N:
	if d-1 != f {
		goto c
	}
	i = N
	goto d
g:
	ah = g + 18
	T = g + 17
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if d-2 != f {
		q = ah
		B = U
		V = T
		C = S
		goto h
	}
	if U == 48 {
		i = N
		goto d
	}
	q = ah
	B = U
	V = T
	C = S
	goto h
y:
	S = 1
	goto g
z:
	O = g + 17
	if l1&2 == 0 {
		goto k
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aH|32 != 120 {
		goto k
	}
	if f == d-2 {
		goto O
	}
	ae = g + 18
	z = ae
	A = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = base.B2i32(uint32(ae+(d-f-2)) <= uint32(z))
	if af == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j+12))) = A
l:
	if af == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i = aL
	goto d
k:
	if l1&1 == 0 {
		goto N
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aM|32 != 111 {
		goto R
	}
	if f != d-2 {
		goto S
	}
	R = 0
	aN = *(*int32)(unsafe.Add(a, _consts[17]))
	if aN != 0 {
		c = R
		goto a
	}
	if l1&268435456 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = R
	goto a
O:
	P = 0
	aI = *(*int32)(unsafe.Add(a, _consts[17]))
	if aI != 0 {
		c = P
		goto a
	}
	if l1&268435456 != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = P
	goto a
V:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = P
	goto a
Q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ag = p - 48
	if uint32(ag&255) < 10 {
		Q = ag
		goto m
	}
	if uint32((p-97)&255) <= 5 {
		goto X
	}
	if 5 < uint32((p-65)&255) {
		goto l
	}
	Q = p - 55
m:
	if 268435455 < uint32(A) {
		goto l
	}
	z = z + 1
	A = Q&255 + A<<4
	goto P
X:
	Q = p - 87
	goto m
R:
	an = f ^ -1 + d
	W = O
	goto j
S:
	an = d - f - 2
	W = g + 18
	goto j
T:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = R
	goto a
A:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if 50 < aQ {
		goto c
	}
	goto B
C:
	al = 0 - ak
	goto D
E:
	aS = base.I32_div_u_s(s^2147483646, int32(10))
	if aS < h {
		goto c
	}
	h = h*10 + s
	r = am
	goto i
K:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = X
	goto a
}
func Fn7890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn7779(m, l0, aj)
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
	Fn7779(m, l0, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+l)+8))
	m.StepsLeft = b - 1
	Fn7779(m, l0, a3)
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
	Fn7779(m, l0, be)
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
	Fn7779(m, l0, v)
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
	Fn7779(m, l0, ae)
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
	Fn7779(m, l0, an)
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
	Fn7779(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	m.StepsLeft = b - 1
	Fn7779(m, l0, as)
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
	Fn7779(m, l0, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	m.StepsLeft = b - 1
	Fn7779(m, l0, ay)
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
	Fn7779(m, l0, E)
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
	Fn7779(m, l0, aC)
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
	Fn7779(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.StepsLeft = b - 1
	Fn7779(m, l0, aL)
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
	Fn7779(m, l0, I)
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
	Fn7779(m, l0, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+d)))
	m.StepsLeft = b - 1
	Fn7779(m, l0, aU)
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
	Fn7779(m, l0, O)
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
	Fn7779(m, l0, a9)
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
	Fn7779(m, l0, Q)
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
	Fn7779(m, l0, bk)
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
	Fn7779(m, l0, bo)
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
	Fn7779(m, l0, X)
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
	Fn7779(m, l0, bu)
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
func Fn8133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bz, d, bA, aF, bB, w, n, bC, bD, x, bE, aG, aH, O, P int32
	var aI, aJ, bF, bG, aK, y, aL, z, aM, bH, Q, aN, r, aO, aP, A int32
	var s, bI, aQ, aR, R, S, aS, aT, bJ, bK, aU, B, aV, C, aW, bL int32
	var bM, aX, bN, aY, bO, bP, D, T, bQ, bR, aZ, bS, bT, a0, bU, bV int32
	var bW, U, a1, bX, bY, bZ, b0, a2, V, b1, b2, a3, a4, b3, W, X int32
	var b4, a5, a6, b5, b6, a7, g, h, i, j, k, b7, b8, t, a8, b9 int32
	var E, ca, a9, cb, ba, cc, cd, o, u, Y, f, e, bb, ce, cf, cg int32
	var ch, ci, cj, bc, ck, c, Z, cl, bd, be, bf, bg, aa, F, G, H int32
	var bh, cm, cn, co, cp, bi, bj, cq, ab, ac, p, ad, ae, cr, af, ag int32
	var ah, ai, bk, aj, ak, bl, al, I, J, am, cs, ct, cu, bm, bn, bo int32
	var cv, an, ao, l, ap, aq, cw, ar, as, bp, bq, br, at, au, bs, av int32
	var K, v, cx, cy, cz, bt, bu, cA, aw, cB, ax, ay, az, aA, bv, aB int32
	var aC, bw, aD, L, N, aE, cC, cD, cE, bx, by, cF int32
	q = 0
	bz = m.G0
	d = bz - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bA != 6 {
		goto q
	}
	w = l0 + 48
	n = *(*int32)(unsafe.Add(a, _consts[70]))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bC == 8 {
		goto r
	}
	Q = n
s:
	aN = 1
	if Q != 0 {
		goto t
	}
	g = 18
	h = aN
	i = q
	j = w
	k = 9
b:
	m.StepsLeft = b - 1
	Fn672(m, k, h, i, g, j)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return
k:
	a8 = W + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	E = *(*int32)(unsafe.Add(a, uint32(b9-40)))
	if uint32(l2) <= 1 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.StepsLeft = b - 1
	ba = Fn4988(m, a8, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn10596(m, ba)
	a = m.M
	b = m.StepsLeft
	o = q
	u = ba
	Y = cd
w:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 0 {
		goto x
	}
	switch bb - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	default:
	}
	if bb <= 0 {
		goto D
	}
	bc = 12616612
E:
	ck = *(*int32)(unsafe.Add(a, uint32(bc)))
	c = ck
c:
	switch l2 - 1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < aw {
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if cB+aw <= o {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = f + ay
	if base.B2i32(f < 0)^base.B2i32(az < ay) != 0 {
		goto I
	}
	aA = az
J:
	if f < aA {
		goto K
	}
	bv = f
L:
	aB = e + ax
	if base.B2i32(e < 0)^base.B2i32(aB < ax) != 0 {
		goto M
	}
	aC = aB
N:
	if e < aC {
		goto O
	}
	bw = e
P:
	aD = e
	L = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == bw-e {
		goto e
	}
	N = f
	aE = (o - aw) * (ax * ay)
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != bv {
		goto S
	}
	by = 1
	aD = aD + by
	L = L + by
	goto Q
T:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = b8
	goto k
q:
	aF = 6
	m.StepsLeft = b - 1
	Fn671(m, aF, aF)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB == 0 {
		g = 0
		h = q
		i = q
		j = q
		k = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	U = l0 + 96
	a1 = 4
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bX == a1 {
		goto U
	}
	m.StepsLeft = b - 1
	bZ = Fn696(m, U, d+8, 4)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto m
	}
	a2 = 0
	g = a2
	h = a1
	i = a2
	j = U
	k = 9
	goto b
V:
	bV = *(*int32)(unsafe.Add(a, _consts[71]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	g = 0
	h = aY
	i = bW + 16
	j = r
	k = 7
	goto b
t:
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g = 0
	h = aN
	i = bU + 16
	j = w
	k = 3
	goto b
f:
	r = l0 - -64
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aO == 8 {
		goto W
	}
	aX = aO
X:
	if aX&255 == 4 {
		goto Y
	}
	aY = 2
	m.StepsLeft = b - 1
	bO = Fn696(m, r, d, aY)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto V
	}
Z:
	D = 0
n:
	T = l0 + 80
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bQ == 4 {
		goto aa
	}
	aZ = 3
	m.StepsLeft = b - 1
	bS = Fn696(m, T, d+12, aZ)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto l
	}
	a0 = 0
	g = a0
	h = aZ
	i = a0
	j = T
	k = 9
	goto b
r:
	if n == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if x == n {
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bE&1 != 0 {
		goto ab
	}
	aK = x
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = base.B2i32(y == n)
	if y == n {
		z = aL
		goto g
	}
	if y != 0 {
		aK = y
		goto ac
	}
	z = aL
g:
	aM = z
ad:
	if aM != 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, _consts[70]))
	Q = bH
	goto s
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if aG == 0 {
		goto ae
	}
	aH = aG + 1
	O = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = aH - 1
	aI = 0
	aJ = base.B2i32(P != aI)
	if P == aI {
		z = aJ
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)+288))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+O)))
	if bG != n {
		aH = P
		O = O + 4
		goto af
	}
	z = aJ
	goto g
ae:
	aM = 0
	goto ad
W:
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	if A == s {
		D = aP
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if bI&1 != 0 {
		goto ag
	}
	aU = A
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = base.B2i32(B == s)
	if B == s {
		C = aV
		goto h
	}
	if B != 0 {
		aU = B
		goto ah
	}
	C = aV
h:
	aW = C
ai:
	if aW != 0 {
		goto aj
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	aX = bM
	goto X
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if aQ == 0 {
		goto ak
	}
	aR = aQ + 1
	R = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = aR - 1
	aS = 0
	aT = base.B2i32(S != aS)
	if S == aS {
		C = aT
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+288))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+R)))
	if bK != s {
		aR = S
		R = R + 4
		goto al
	}
	C = aT
	goto h
ak:
	aW = 0
	goto ai
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	D = bL
	goto n
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	goto Z
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bR
	goto l
m:
	V = l0 + 112
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b1 == 6 {
		goto am
	}
	a3 = 5
	m.StepsLeft = b - 1
	a4 = Fn689(m, V, a3)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if a4 != 0 {
		W = a4
		goto o
	}
	g = 4
	h = a3
	i = 0
	j = V
	k = 9
	goto b
U:
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bY
	goto m
o:
	X = l0 + 128
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if b4 == 4 {
		goto an
	}
	a6 = 6
	m.StepsLeft = b - 1
	b5 = Fn696(m, X, d+4, a6)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto T
	}
	a7 = 0
	g = a7
	h = a6
	i = a7
	j = X
	k = 9
	goto b
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = b2
	goto o
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	t = a5
	goto k
v:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = 0
	o = ca
	u = a9
	Y = a9
	goto w
x:
	ce = *(*int32)(unsafe.Add(a, uint32(D-8)))
	c = ce
	goto c
C:
	cj = *(*int32)(unsafe.Add(a, _consts[72]))
	c = cj
	goto c
B:
	ci = *(*int32)(unsafe.Add(a, _consts[73]))
	c = ci
	goto c
A:
	ch = *(*int32)(unsafe.Add(a, _consts[74]))
	c = ch
	goto c
z:
	cg = *(*int32)(unsafe.Add(a, _consts[75]))
	c = cg
	goto c
y:
	cf = *(*int32)(unsafe.Add(a, _consts[76]))
	c = cf
	goto c
D:
	bc = 12505892
	goto E
d:
	if u != 0 {
		goto ao
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto u
H:
	an = Y
	ao = u
	l = e
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if aq < ap {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw+ap <= aq {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = l - ar
	if bp < l {
		goto aq
	}
	bq = l
ar:
	if l < ar|-2147483648 {
		goto as
	}
	br = bq
at:
	at = f + as
	if base.B2i32(f < 0)^base.B2i32(at < as) != 0 {
		goto au
	}
	au = at
av:
	if f < au {
		goto aw
	}
	bs = f
ax:
	av = l
	K = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == l-br {
		goto i
	}
	v = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v+(f-bs) != 0 {
		goto aA
	}
	bt = 1
	av = av - bt
	K = K + bt
	goto ay
G:
	ab = Y
	ac = u
	p = f
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad < ae {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if cr+ae <= ad {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = p + ag
	if base.B2i32(p < 0)^base.B2i32(ah < ag) != 0 {
		goto aC
	}
	ai = ah
aD:
	if p < ai {
		goto aE
	}
	bk = p
aF:
	aj = e + af
	if base.B2i32(e < 0)^base.B2i32(aj < af) != 0 {
		goto aG
	}
	ak = aj
aH:
	if e < ak {
		goto aI
	}
	bl = e
aJ:
	al = e
	I = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == bl-e {
		goto j
	}
	J = p
	am = (ad - ae) * (af * ag)
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != bk {
		goto aM
	}
	bn = 1
	al = al + bn
	I = I + bn
	goto aK
F:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < Z {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl+Z <= o {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = bd
	bg = be
	aa = 0
	F = e
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F <= e-bf {
		goto d
	}
	G = 0
	H = bg
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = G + f
	if !(bh < H+f) {
		bj = 1
		cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
		bf = cq
		bg = H
		aa = aa + bj
		F = F - bj
		goto aN
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cm+bd*(be*(o-Z))+cn*G+aa))))
	if co != 0 {
		goto aP
	}
	bi = H
aQ:
	G = G + 1
	H = bi
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn7725(m, E, bh, F, t)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = cp
	goto aQ
aR:
	bo = 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = ab - bo
	ac = ac + bo
	p = cv + p
	goto aB
j:
	goto aR
aC:
	ai = ah>>31 ^ -2147483648
	goto aD
aE:
	bk = ai
	goto aF
aG:
	ak = aj>>31 ^ -2147483648
	goto aH
aI:
	bl = ak
	goto aJ
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(cs+I*ct+am))))
	if cu != 0 {
		goto aS
	}
aT:
	bm = 1
	J = J + bm
	am = am + bm
	goto aL
aS:
	m.StepsLeft = b - 1
	Fn7725(m, E, J, al, t)
	a = m.M
	b = m.StepsLeft
	goto aT
i:
	bu = 1
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = an - bu
	ao = ao + bu
	l = l - cA
	goto ap
aq:
	bq = bp
	goto ar
as:
	br = -2147483648
	goto at
au:
	au = at>>31 ^ -2147483648
	goto av
aw:
	bs = au
	goto ax
aA:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cx+(aq-ap)*(ar*as)+cy*v+K))))
	if cz != 0 {
		goto aU
	}
aV:
	v = v + 1
	goto az
aU:
	m.StepsLeft = b - 1
	Fn7725(m, E, v+f, av, t)
	a = m.M
	b = m.StepsLeft
	goto aV
e:
	goto d
I:
	aA = az>>31 ^ -2147483648
	goto J
K:
	bv = aA
	goto L
M:
	aC = aB>>31 ^ -2147483648
	goto N
O:
	bw = aC
	goto P
S:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cC+L*cD+aE))))
	if cE != 0 {
		goto aW
	}
aX:
	bx = 1
	N = N + bx
	aE = aE + bx
	goto R
aW:
	m.StepsLeft = b - 1
	Fn7725(m, E, N, aD, t)
	a = m.M
	b = m.StepsLeft
	goto aX
ao:
	m.StepsLeft = b - 1
	Fn4930(m, u)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn8431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	x = Fn4995(m, Q, R, V, 17)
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
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[77]))))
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
func Fn8477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))))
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
		E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))))
		return E + 12290
	}
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))))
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))))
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
		J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))))
		return J + 12290
	}
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))))
	return K | 12288
s:
	if base.B2i32(4 < uint32(l0-65418))&base.B2i32(15 <= uint32(l0-65398)) != 0 {
		goto e
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))))
	return H + 12289
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[82]))))
	if u != 0 {
		goto G
	}
H:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[83]))))
	return O | 65280
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u | 65280
	goto H
x:
	w = l0 << 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[84]))))
	if x != 0 {
		goto I
	}
J:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[85]))))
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
func Fn8544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	B = Fn8421(m, l2, c+12, c+8, l1)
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
	af = Fn8421(m, l2, c+12, c+8, 2)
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
	H = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[86]))))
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
	Z = Fn8421(m, l2, c+12, c+8, f)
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
	D = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[87]))))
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
	E = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[88]))))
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
	F = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[89]))))
	e = F
	goto a
y:
	e = 41380
	goto a
k:
	G = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[90]))))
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
	Fn8668(m, a, 4555, l2)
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
	O = Fn8421(m, l2, c+12, c+8, f-2)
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
	Q = Fn8421(m, l2, c+12, c+8, f+1)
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
	T = Fn8421(m, l2, c+12, c+8, f)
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
	W = Fn8421(m, l2, c+12, c+8, f+2)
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
func Fn8552(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, L, ac, k, N, d, l, n, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, g, u, O, p, P, v, Q int32
	var w, at, R, x, S, q, T, y, U, z, au, V, A, W, r, X int32
	var B, Y, C, av, f, e, Z, D, E, aw, h, F, j, G, s, H int32
	var ax, ay, az, i, I, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, J, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, aa, a2, a3, a4, a5, a6, a7, a8, a9, ab, K, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, c int32
	t = l0 << 1
	if uint32(l0) <= 1119 {
		k = t + 10919376
		goto g
	}
	if uint32(l0+-8192) <= 4351 {
		k = t + 10905232
		goto g
	}
	if uint32(l0-19968) <= 20991 {
		k = t + 10890384
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[91]))
	if l0 < L {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[92]))
	if ac <= l0 {
		goto j
	}
	k = (l0-L)<<1 + 10972304
g:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if N != 0 {
		d = N
		goto d
	}
j:
	switch l0 - 65504 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if l0 != 65340 {
		goto t
	}
	d = 8512
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l&15 != 1 {
		goto u
	}
	n = l & -256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	if l0 == 8419 {
		goto v
	}
	if l&65280 != 0 {
		goto w
	}
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, o, ap)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	g = 0
y:
	if base.B2i32(l0 != 35)&base.B2i32(9 < uint32(l0-48)) == 0 {
		goto z
	}
	if l0 == 169 {
		f = g
		e = 10204
		goto e
	}
	if l0 == 174 {
		f = g
		e = 10205
		goto e
	}
	if uint32(l0-8194) <= 4759 {
		goto A
	}
	if uint32(l0-126980) <= 1724 {
		goto B
	}
	if 1565 < uint32(l0-1042477) {
		goto c
	}
	V = l0 - 983040
	A = 14
	W = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = W
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= r {
		goto E
	}
	X = r + (A - 1)
	B = int32(uint32(X) >> 1)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X&-2)+uint32(_consts[93]))))
	if V < Y {
		goto F
	}
	if uint32(V) <= uint32(Y) {
		C = B
		goto k
	}
	r = B + 1
	goto D
s:
	d = 8780
	goto d
r:
	d = 8562
	goto d
q:
	d = 8561
	goto d
G:
	d = 8541
	goto d
H:
	d = 8514
	goto d
t:
	if l0 == 8741 {
		goto H
	}
	if l0 == 65293 {
		goto G
	}
	if l0 != 165 {
		d = 0
		goto d
	}
	d = 8559
	goto d
b:
	m.StepsLeft = b
	return c
f:
	c = 0
	goto b
h:
	G = 0
	if base.B2i32(F&base.B2i32(41376 < h) == G)&base.B2i32(G < h) == G {
		goto I
	}
	if uint32(h) <= 127 {
		ab = h
		goto l
	}
	i = h
J:
	if uint32(i-161) <= 62 {
		goto K
	}
	if 32382 < uint32(i) {
		goto f
	}
	if j&65280 != 512 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	aa = -1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, int32(uint32(i)>>8), a2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 < 0 {
		c = aa
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, i&127, a6)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 <= a8 {
		goto f
	}
	c = aa
	goto b
c:
	D = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if E&255 != D {
		h = d
		F = D
		j = E
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aw != 0 {
		goto f
	}
	h = d
	F = D
	j = E
	goto h
e:
	Z = base.I32_div_s(e, int32(94))
	h = Z<<8 + 8448 | (e + Z*-94 + 33) - 5632
	F = 0
	j = f
	goto h
u:
	g = l
	goto y
v:
	if o == 35 {
		f = n
		e = 9660
		goto e
	}
	if o == 48 {
		f = n
		e = 10288
		goto e
	}
	f = n
	e = o + 10101
	goto e
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, 27, ad)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, 40, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 66, al)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		goto c
	}
	goto x
a:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g | 1
	goto c
A:
	u = 112
	O = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = O
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u <= p {
		goto P
	}
	P = p + (u - 1)
	v = int32(uint32(P) >> 1)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P&-2)+uint32(_consts[94]))))
	if l0 < Q {
		goto Q
	}
	if uint32(l0) <= uint32(Q) {
		w = v
		goto m
	}
	p = v + 1
	goto O
R:
	if w < 0 {
		goto c
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[95]))))
	f = g
	e = at
	goto e
m:
	goto R
P:
	w = -1
	goto m
Q:
	u = v
	O = p
	goto N
B:
	R = l0 - 65536
	x = 508
	S = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = S
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x <= q {
		goto U
	}
	T = q + (x - 1)
	y = int32(uint32(T) >> 1)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T&-2)+uint32(_consts[96]))))
	if R < U {
		goto V
	}
	if uint32(R) <= uint32(U) {
		z = y
		goto n
	}
	q = y + 1
	goto T
W:
	if z < 0 {
		goto c
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[97]))))
	f = g
	e = au
	goto e
n:
	goto W
U:
	z = -1
	goto n
V:
	x = y
	S = q
	goto S
X:
	if C < 0 {
		goto c
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[98]))))
	f = g
	e = av
	goto e
k:
	goto X
E:
	C = -1
	goto k
F:
	A = B
	W = r
	goto C
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto f
i:
	m.StepsLeft = b
	return -1
l:
	if j&65280 != 0 {
		goto Z
	}
o:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, ab, bm)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 0 <= bo {
		goto Y
	}
	goto i
p:
	ab = 0
	goto l
I:
	s = 11553
	H = 10972768
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 11647 {
		goto ab
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if ax != l0 {
		goto ac
	}
	if l0 != 0 {
		i = s
		goto J
	}
	goto p
ab:
	if l0 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ay = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 0 {
		goto i
	}
	goto f
ac:
	s = s + 1
	H = H + 2
	goto aa
K:
	if j&65280 != 256 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 256
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, i&127, aM)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		goto i
	}
	goto f
ad:
	I = -1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, 27, aA)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 0 {
		c = I
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, 40, aE)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 0 {
		c = I
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, 73, aI)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		c = I
		goto b
	}
	goto ae
L:
	J = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, 27, aQ)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS < 0 {
		c = J
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, 36, aU)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		c = J
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, 66, aY)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		c = J
		goto b
	}
	goto M
Z:
	K = -1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, 27, ba)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 0 {
		c = K
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, 40, be)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg < 0 {
		c = K
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, 66, bi)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk < 0 {
		c = K
		goto b
	}
	goto o
	goto o
}
func Fn8596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, k, G, H, I, J, K, L, N, O, P, Q, s, t, R int32
	var S, u, T, U, c, v, w, V, W, X, x, Y, l, n, e, f int32
	var y, Z, aa, ab, ac, ad, ae, af, ag, z, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, o, p, g, h, A, av, aw, ax int32
	var ay, az, aA, aB, aC, B, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, C, i, j, D, aQ, aR, aS, aT, aU, aV, aW, aX, E int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, ba, bb, d int32
	_, _, _, _, _, _, _ = J, ab, an, ax, aJ, aS, a4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if q != 0 {
		goto h
	}
	if l0 == 43 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 127 < uint32(l0) {
		goto j
	}
	m.StepsLeft = b - 1
	V = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 0 {
		goto c
	}
b:
	d = 0
d:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return -1
j:
	F = -1
	m.StepsLeft = b - 1
	ba = m.T0[w].(func(*base.Module, int32, int32) int32)(m, F, v)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba < 0 {
		d = F
		goto d
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = C & 268369920
	j = C&65535 | c
	D = j & -1024
	if D != 56320 {
		goto l
	}
	if i != 0 {
		goto m
	}
	E = -1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, E, aY)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		d = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 9
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aP | c<<6
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 8
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = o&65535 | int32(uint32(c)>>4)
	g = o & 268369920
	h = c << 12 & 61440
	A = o & 64512
	if A != 56320 {
		goto p
	}
	if g != 0 {
		goto q
	}
	B = -1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, B, aD)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		d = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 7
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = au | c<<2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 6
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = at | c<<8
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 5
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l&65535 | int32(uint32(c)>>2)
	e = l & 268369920
	f = c << 14 & 49152
	y = l & 64512
	if y != 56320 {
		goto u
	}
	if e != 0 {
		goto v
	}
	z = -1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, z, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 0 {
		d = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	goto b
w:
	x = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = x
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Y | c<<(uint(x)%32)
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = X | c<<10
	goto b
h:
	r = 255
	k = l0 & r
	if uint32((l0-65)&r) <= 25 {
		goto y
	}
	if uint32((l0-97)&255) <= 25 {
		goto z
	}
	if uint32((l0-48)&255) <= 9 {
		goto A
	}
	switch l0&255 - 43 {
	case 0:
		c = 62
		goto e
	default:
	case 4:
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if G != 0 {
		goto C
	}
D:
	if l0 == 45 {
		goto E
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0) <= 127 {
		goto F
	}
	u = -1
	m.StepsLeft = b - 1
	T = m.T0[t].(func(*base.Module, int32, int32) int32)(m, u, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		d = u
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto b
e:
	switch q - 3 {
	case 0:
		goto w
	case 1:
		goto t
	case 2:
		goto s
	case 3:
		goto r
	case 4:
		goto o
	case 5:
		goto n
	case 6:
		goto k
	default:
		goto x
	}
y:
	c = k - 65
	goto e
z:
	c = k - 71
	goto e
A:
	c = k + 4
	goto e
B:
	c = 63
	goto e
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, -1, H)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return 0
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if L != 1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 43, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 <= P {
		goto f
	}
	goto c
F:
	m.StepsLeft = b - 1
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto c
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto b
G:
	if e != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, n, ap)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		goto c
	}
	goto b
u:
	if y != 55296 {
		goto G
	}
	if e != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = n<<16&67043328 | f + 4194304
	goto b
J:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, -1, Z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto K
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, n&1023|int32(uint32(e)>>6), ad)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto c
	}
	goto b
H:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, -1, al)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto I
L:
	if g != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, p, aL)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		goto c
	}
	goto b
p:
	if A != 55296 {
		goto L
	}
	if g != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = p<<16&67043328 | h + 4194304
	goto b
O:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, -1, av)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto P
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, p&1023|int32(uint32(g)>>6), az)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB < 0 {
		goto c
	}
	goto b
M:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, -1, aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto N
Q:
	if i != 0 {
		goto R
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, j, a6)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 < 0 {
		goto c
	}
	goto b
l:
	if D != 55296 {
		goto Q
	}
	if i != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j<<16&67043328 + 4194304
	goto b
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, -1, aQ)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto T
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, j&1023|int32(uint32(i)>>6), aU)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		goto c
	}
	goto b
R:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, -1, a2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn8606(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8773(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bm, f, L, ad, bn, N, bo, bp, ae, af, bq, O, P, br, bs int32
	var ag, ah, bt, Q, bu, R, ai, aj, ak, bv, bw, s, al, z, i, A int32
	var x, bx, by, am, S, B, an, T, U, ao, ap, aq, ar, bz, as, bA int32
	var bB, bC, bD, bE, V, at, au, W, X, Y, Z, bF, e, C, D, bG int32
	var E, av, bH, aw, ax, o, bI, bJ, bK, ay, F, t, j, k, az, aa int32
	var c, aA, ab, u, y, aB, aC, aD, aE, aF, aG, G, bL, bM, bN, bO int32
	var bP, bQ, aH, ac, bR, bS, bT, bU, bV, aI, aJ, bW, bX, aK, aL, v int32
	var aM, aN, aO, aP, bY, aQ, aR, aS, bZ, aT, aU, p, g, aV, H, b0 int32
	var b1, l, aW, d, aX, aY, aZ, a0, a1, a2, b2, a3, b3, a4, a5, b4 int32
	var b5, a6, a7, w, a8, a9, ba, bb, b6, bc, bd, be, b7, bf, bg, q int32
	var h, bh, b8, I, J, bi, b9, ca, cb, bj, cc, K, bk, n, cd, ce int32
	var cf, cg, ch, bl int32
	var ci int64
	r = 0
	bm = m.G0
	f = bm - 848
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L-4) <= 4294967292 {
		goto C
	}
	N = l0 + 48
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bo == 6 {
		goto D
	}
	ae = 1
	m.StepsLeft = b - 1
	af = Fn689(m, N, ae)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if af == 0 {
		at = N
		au = ae
		goto l
	}
	O = af
E:
	if L == 1 {
		goto F
	}
	P = l0 - -64
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if br == 6 {
		goto G
	}
	ag = 2
	m.StepsLeft = b - 1
	ah = Fn689(m, P, ag)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	if ah == 0 {
		at = P
		au = ag
		goto l
	}
	Q = ah
H:
	bu = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if L != 3 {
		s = r
		goto h
	}
	R = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai != 6 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	s = bw
h:
	al = Q + 16
	z = al
	i = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) < uint32(al+bu) {
		goto K
	}
	am = i & int32(uint32(i)>>8) & 255
	if am != 0 {
		goto L
	}
	as = 48
	if i&as == as {
		goto M
	}
	if i&8192 != 0 {
		goto N
	}
	if i&4096 == 0 {
		e = i
		C = s
		goto g
	}
	if i&128 != 0 {
		goto O
	}
	if i&32768 == 0 {
		e = i
		C = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8446001, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
d:
	m.G0 = f + 848
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	D = Fn8721(m, C, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = O + 16
	E = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	ci = *(*int64)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	av = Fn4978(m, E+17)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = base.I64_rotl(ci, int64(32))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = av
	aw = av + 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = E + aw
	ax = E
	o = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != 0 {
		goto Q
	}
	K = f + 40
	bk = 0
	n = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cd - n - 16
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(bk)
	if D != 11556944 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if cf == 4 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cg | 512
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ch&64 != 0 {
		goto R
	}
	bl = 262
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	goto d
i:
	m.StepsLeft = b - 1
	Fn672(m, W, Y, 0, Z, X)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	goto d
C:
	ad = 1
	m.StepsLeft = b - 1
	Fn671(m, ad, 3)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn == 0 {
		W = ad
		X = r
		Y = r
		Z = 0
		goto i
	}
c:
	m.StepsLeft = b
	return
l:
	W = 9
	X = at
	Y = au
	Z = 4
	goto i
D:
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bp
	goto E
F:
	e = 65552
	C = r
	goto g
G:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bs
	goto H
I:
	if ai == 1 {
		s = r
		goto h
	}
	aj = 3
	m.StepsLeft = b - 1
	ak = Fn689(m, R, aj)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	if ak != 0 {
		s = ak
		goto h
	}
	W = 9
	X = R
	Y = aj
	Z = 5
	goto i
j:
	z = z + 1
	i = V | i
	goto J
T:
	V = 1792
	goto j
K:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A == 65 {
		V = 7
		goto j
	}
	if A == 97 {
		goto T
	}
	x = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 17 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_extend8_s(A)
	m.StepsLeft = b - 1
	Fn679(m, 2, 8707056, f)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto d
W:
	V = int32(1) << (uint(x) % 32)
	goto j
V:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[100]))))
	if A == bx {
		goto W
	}
	x = x + 1
	goto U
L:
	S = am
	B = 12618208
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S&1 == 0 {
		goto Y
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch U - 78 {
	case 0, 4:
		goto Z
	default:
		ap = U
	}
aa:
	switch T - 110 {
	case 0, 4:
		goto ab
	default:
		ar = T
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = base.I32_extend8_s(ar)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = base.I32_extend8_s(ap)
	m.StepsLeft = b - 1
	Fn679(m, 2, 8446071, f+16)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	goto d
Y:
	an = 1
	S = int32(uint32(S) >> (uint(an) % 32))
	B = B + an
	goto X
Z:
	if i&1 != 0 {
		goto ad
	}
	ao = U
ae:
	ap = ao
	goto aa
ad:
	ao = 65
	goto ae
ab:
	if i&256 != 0 {
		goto af
	}
	aq = T
ag:
	ar = aq
	goto ac
af:
	aq = 97
	goto ag
M:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8446108, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	goto d
N:
	if i&128 != 0 {
		goto ah
	}
	if i&32768 == 0 {
		e = i
		C = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8446036, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	goto d
ah:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8446178, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	goto d
O:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8446143, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	goto d
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+32))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f+72, f+68, f+592+o<<2, 64-o, f+76)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	ay = bJ + o
	if ay != 0 {
		goto ai
	}
	bj = o
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ax = cc
	o = bj
	goto P
ai:
	F = ay - 1
	t = 0
	j = f + 80
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(t) {
		goto ak
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = k
	*(*uint8)(unsafe.Add(a, uint32(f)+35)) = uint8(k)
	az = f + 592
	aa = 2
	c = *(*int32)(unsafe.Add(a, uint32(az+t<<(uint(aa)%32))))
	aA = 1
	ab = t + aA
	u = *(*int32)(unsafe.Add(a, uint32(az+ab<<(uint(aa)%32))))
	y = f + 35
	aB = f + 36
	aC = 92
	if base.B2i32(base.B2i32(e&aA == k)|(base.B2i32(c == aC)|base.B2i32(c == 39)|(base.B2i32(c == 34)|base.B2i32(uint32(aC) < uint32(c-33)))) == k)|(base.B2i32(base.B2i32(e&aa == k)|base.B2i32(25 < uint32(c&-33-65)) == k)|base.B2i32(base.B2i32(e&4 == k)|base.B2i32(9 < uint32(c-48)) == k)) == k {
		goto al
	}
	g = c + 65248
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	aV = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aV != 0 {
		goto am
	}
	H = j + 4
an:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	if b0 != 1 {
		goto ao
	}
	if ab != F {
		goto ap
	}
	I = H
	J = 0
k:
	bi = f + 80
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ca = *(*int32)(unsafe.Add(a, uint32(D)+36))
	m.StepsLeft = b - 1
	m.T0[ca].(func(*base.Module, int32, int32, int32, int32))(m, bi, (I-bi)>>2, f+40, base.B2i32(b9 == 0))
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	bj = J
	goto aj
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if b1 == 0 {
		goto aq
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f+592+F<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+592)) = b8
	I = j
	J = 1
	goto k
ar:
	g = c - 65248
	goto a
al:
	aD = 0
	if base.B2i32(e&8 == aD)|base.B2i32(c != 32) == aD {
		goto as
	}
	if e&48 == 0 {
		goto o
	}
	aE = c - 65377
	aF = base.B2i32(62 < uint32(aE))
	aG = 65552
	if aF|base.B2i32(e&aG != aG) == 0 {
		goto at
	}
	aH = 65568
	if aF|base.B2i32(e&aH != aH) == 0 {
		goto au
	}
	aI = base.B2i32(62 < uint32(aE))
	aJ = 0
	if aI|base.B2i32(e&16 == aJ) == aJ {
		goto av
	}
	if aI|base.B2i32(e&32 == 0) != 0 {
		goto o
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	g = bX | 12288
	goto a
as:
	g = 12288
	goto a
o:
	if e&64 == 0 {
		goto p
	}
	if c != 34 {
		goto aw
	}
	g = 8221
	goto a
at:
	G = c - 65376
	if 62 < uint32(u-65377) {
		goto q
	}
	if u == 65438 {
		goto ax
	}
	if base.B2i32(u != 65439)|base.B2i32(4 < uint32(c-65418)) == 0 {
		bO = 1
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bO)
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[79]))))
		g = bP + 12290
		goto a
	}
q:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[79]))))
	g = bQ | 12288
	goto a
ax:
	if base.B2i32(4 < uint32(c-65418))&base.B2i32(15 <= uint32(c-65398)) == 0 {
		goto ay
	}
	if G != 19 {
		goto q
	}
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bN)
	g = 12532
	goto a
ay:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[79]))))
	g = bM + 12289
	goto a
au:
	ac = c - 65376
	if 62 < uint32(u-65377) {
		goto r
	}
	if u == 65438 {
		goto az
	}
	if base.B2i32(u != 65439)|base.B2i32(4 < uint32(c-65418)) == 0 {
		bT = 1
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bT)
		bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[80]))))
		g = bU + 12290
		goto a
	}
r:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[80]))))
	g = bV | 12288
	goto a
az:
	if base.B2i32(4 < uint32(c-65418))&base.B2i32(15 <= uint32(c-65398)) != 0 {
		goto r
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[80]))))
	g = bS + 12289
	goto a
av:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))))
	g = bW | 12288
	goto a
e:
	g = p
	goto a
aA:
	p = 34
	goto e
s:
	g = 126
	goto a
t:
	g = 65507
	goto a
p:
	if e&3840 == 0 {
		goto u
	}
	aL = e & 256
	v = 0
	if base.B2i32(base.B2i32(aL == v)|(base.B2i32(c == 65340)|base.B2i32(c == 65287)|(base.B2i32(c == 65282)|base.B2i32(92 < uint32(c-65281)))) == v)|(base.B2i32(base.B2i32(e&512 == v)|base.B2i32(25 < uint32(c-65345))&base.B2i32(26 <= uint32(c-65313)) == v)|base.B2i32(base.B2i32(e&1024 == v)|base.B2i32(9 < uint32(c-65296)) == v)) != 0 {
		goto ar
	}
	aM = 0
	if base.B2i32(e&2048 == aM)|base.B2i32(c != 12288) == aM {
		goto aB
	}
	if base.B2i32(aL == 0)|base.B2i32(c != 8722) != 0 {
		goto u
	}
	g = 45
	goto a
aw:
	if c == 8254 {
		goto t
	}
	aK = 65509
	if c == 92 {
		p = aK
		goto e
	}
	if c == 126 {
		goto t
	}
	if c == 165 {
		p = aK
		goto e
	}
	if c != 39 {
		goto p
	}
	g = 8217
	goto a
u:
	if e&12288 == 0 {
		goto aC
	}
	aN = 0
	if base.B2i32(e&4096 == aN)|base.B2i32(83 < uint32(c-12449)) == aN {
		goto aD
	}
	aQ = 0
	if base.B2i32(e&8192 == aQ)|base.B2i32(82 < uint32(c-12353)) == aQ {
		goto aE
	}
	switch c - 12289 {
	case 0:
		p = 65380
		goto e
	case 1:
		goto aF
	default:
	}
	switch c - 12300 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
	switch c - 12443 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	switch c - 12539 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
aC:
	if e&32896 == 0 {
		goto v
	}
	aT = 0
	if base.B2i32(e&128 == aT)|base.B2i32(1 < uint32(c-12445))&base.B2i32(83 <= uint32(c-12353)) == aT {
		goto aM
	}
	if base.B2i32(e&32768 == 0)|base.B2i32(1 < uint32(c-12541))&base.B2i32(83 <= uint32(c-12449)) != 0 {
		goto v
	}
	g = c - 96
	goto a
aB:
	g = 32
	goto a
aD:
	aO = c << 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[82]))))
	if aP != 0 {
		goto aN
	}
aO:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[83]))))
	g = bY | 65280
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aP | 65280
	goto aO
aE:
	aR = c << 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[84]))))
	if aS != 0 {
		goto aP
	}
aQ:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[85]))))
	g = bZ | 65280
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aS | 65280
	goto aQ
aK:
	g = 65381
	goto a
aL:
	g = 65392
	goto a
aJ:
	g = 65439
	goto a
aI:
	g = 65438
	goto a
aH:
	g = 65379
	goto a
aG:
	g = 65378
	goto a
aF:
	g = 65377
	goto a
v:
	if e&16384 == 0 {
		goto aR
	}
	aU = 92
	switch c - 65507 {
	case 0:
		goto s
	case 1:
		goto aS
	case 2:
		p = aU
		goto e
	default:
	}
	if c == 8254 {
		goto s
	}
	if c == 65340 {
		p = aU
		goto e
	}
aS:
	switch c&-2 - 8216 {
	case 0:
		p = 39
		goto e
	default:
	case 4:
		goto aA
	}
aR:
	g = c
	goto a
aM:
	g = c + 96
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aV
	H = j + 8
	goto an
ao:
	t = ab
	j = H
	goto n
ap:
	t = t + 2
	j = H
	goto n
aq:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l
	aW = 2
	d = *(*int32)(unsafe.Add(a, uint32(f+592+F<<(uint(aW)%32))))
	aX = f + 36
	aY = 92
	if base.B2i32(base.B2i32(e&1 == l)|(base.B2i32(d == aY)|base.B2i32(d == 39)|(base.B2i32(d == 34)|base.B2i32(uint32(aY) < uint32(d-33)))) == l)|(base.B2i32(base.B2i32(e&aW == l)|base.B2i32(25 < uint32(d&-33-65)) == l)|base.B2i32(base.B2i32(e&4 == l)|base.B2i32(9 < uint32(d-48)) == l)) == l {
		goto aT
	}
	h = d + 65248
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	bh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bh == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bh
	I = j + 8
	J = o
	goto k
aV:
	h = d - 65248
	goto b
aT:
	aZ = 0
	if base.B2i32(e&8 == aZ)|base.B2i32(d != 32) == aZ {
		goto aW
	}
	if e&48 == 0 {
		goto w
	}
	a0 = d - 65377
	a1 = base.B2i32(62 < uint32(a0))
	a2 = 65552
	if a1|base.B2i32(e&a2 != a2) == 0 {
		goto aX
	}
	a3 = 65568
	if a1|base.B2i32(e&a3 != a3) == 0 {
		goto aY
	}
	a4 = base.B2i32(62 < uint32(a0))
	a5 = 0
	if a4|base.B2i32(e&16 == a5) == a5 {
		goto aZ
	}
	if a4|base.B2i32(e&32 == 0) != 0 {
		goto w
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))))
	h = b5 | 12288
	goto b
aW:
	h = 12288
	goto b
w:
	if e&64 == 0 {
		goto x
	}
	if d != 34 {
		goto a0
	}
	h = 8221
	goto b
aX:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d-65376)+uint32(_consts[79]))))
	h = b2 | 12288
	goto b
aY:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d-65376)+uint32(_consts[80]))))
	h = b3 | 12288
	goto b
aZ:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))))
	h = b4 | 12288
	goto b
f:
	h = q
	goto b
a1:
	q = 34
	goto f
y:
	h = 126
	goto b
z:
	h = 65507
	goto b
x:
	if e&3840 == 0 {
		goto A
	}
	a7 = e & 256
	w = 0
	if base.B2i32(base.B2i32(a7 == w)|(base.B2i32(d == 65340)|base.B2i32(d == 65287)|(base.B2i32(d == 65282)|base.B2i32(92 < uint32(d-65281)))) == w)|(base.B2i32(base.B2i32(e&512 == w)|base.B2i32(25 < uint32(d-65345))&base.B2i32(26 <= uint32(d-65313)) == w)|base.B2i32(base.B2i32(e&1024 == w)|base.B2i32(9 < uint32(d-65296)) == w)) != 0 {
		goto aV
	}
	a8 = 0
	if base.B2i32(e&2048 == a8)|base.B2i32(d != 12288) == a8 {
		goto a2
	}
	if base.B2i32(a7 == 0)|base.B2i32(d != 8722) != 0 {
		goto A
	}
	h = 45
	goto b
a0:
	if d == 8254 {
		goto z
	}
	a6 = 65509
	if d == 92 {
		q = a6
		goto f
	}
	if d == 126 {
		goto z
	}
	if d == 165 {
		q = a6
		goto f
	}
	if d != 39 {
		goto x
	}
	h = 8217
	goto b
A:
	if e&12288 == 0 {
		goto a3
	}
	a9 = 0
	if base.B2i32(e&4096 == a9)|base.B2i32(83 < uint32(d-12449)) == a9 {
		goto a4
	}
	bc = 0
	if base.B2i32(e&8192 == bc)|base.B2i32(82 < uint32(d-12353)) == bc {
		goto a5
	}
	switch d - 12289 {
	case 0:
		q = 65380
		goto f
	case 1:
		goto a6
	default:
	}
	switch d - 12300 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	switch d - 12443 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	switch d - 12539 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
a3:
	if e&32896 == 0 {
		goto B
	}
	bf = 0
	if base.B2i32(e&128 == bf)|base.B2i32(1 < uint32(d-12445))&base.B2i32(83 <= uint32(d-12353)) == bf {
		goto bd
	}
	if base.B2i32(e&32768 == 0)|base.B2i32(1 < uint32(d-12541))&base.B2i32(83 <= uint32(d-12449)) != 0 {
		goto B
	}
	h = d - 96
	goto b
a2:
	h = 32
	goto b
a4:
	ba = d << 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[82]))))
	if bb != 0 {
		goto be
	}
bf:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[83]))))
	h = b6 | 65280
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(aX))) = bb | 65280
	goto bf
a5:
	bd = d << 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[84]))))
	if be != 0 {
		goto bg
	}
bh:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[85]))))
	h = b7 | 65280
	goto b
bg:
	*(*int32)(unsafe.Add(a, uint32(aX))) = be | 65280
	goto bh
bb:
	h = 65381
	goto b
bc:
	h = 65392
	goto b
ba:
	h = 65439
	goto b
a9:
	h = 65438
	goto b
a8:
	h = 65379
	goto b
a7:
	h = 65378
	goto b
a6:
	h = 65377
	goto b
B:
	if e&16384 == 0 {
		goto bi
	}
	bg = 92
	switch d - 65507 {
	case 0:
		goto y
	case 1:
		goto bj
	case 2:
		q = bg
		goto f
	default:
	}
	if d == 8254 {
		goto y
	}
	if d == 65340 {
		q = bg
		goto f
	}
bj:
	switch d&-2 - 8216 {
	case 0:
		q = 39
		goto f
	default:
	case 4:
		goto a1
	}
bi:
	h = d
	goto b
bd:
	h = d + 96
	goto b
aU:
	I = j + 4
	J = o
	goto k
R:
	bl = 6
	goto S
}
func Fn8892(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, c, Q, aY, aZ, a0, a1, R, g, h, a2, S, T, D, E, U int32
	var V, a3, a4, W, l, X, n, Y, a5, o, a6, Z, aa, F, a7, a8 int32
	var a9, ba, p, bb, bc, bd, be, G, bf, ab, bg, bh, bi, ac, bj, bk int32
	var bl, bm, ad, i, j, bn, ae, af, H, I, ag, ah, bo, bp, ai, q int32
	var aj, r, ak, bq, s, br, al, am, J, bs, bt, bu, bv, K, bw, t int32
	var k, bx, an, ao, L, N, ap, aq, by, bz, ar, u, as, v, at, au int32
	var bA, bB, bC, bD, d, e, bE, bF, bG, av, bH, bI, f, bJ, aw, ax int32
	var bK, w, ay, az, bL, aA, bM, aB, bN, x, aC, bO, aD, bP, aE, bQ int32
	var y, aF, aG, bR, aH, bS, aI, bT, z, aJ, bU, aK, bV, aL, bW, A int32
	var aM, aN, bX, aO, bY, aP, bZ, B, aQ, b0, aR, b1, aS, b2, C, aT int32
	var b3, aU, aV, b4, O, b5, b6, b7, b8, b9, ca, aW, cb, cc, cd, P int32
	var ce, cf, cg int32
	_ = bC
	aX = m.G0
	c = aX - 128
	m.G0 = c
	if l2 != 0 {
		goto h
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ac
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 116
	m.StepsLeft = b - 1
	bk = Fn709(m, bj, 8509511, c)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == -1 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ad = *(*int32)(unsafe.Add(a, uint32(bm)))
	i = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	j = *(*int32)(unsafe.Add(a, _consts[101]))
	if i != j {
		goto i
	}
	al = ad
	am = i
j:
	J = c + 80
	m.StepsLeft = b - 1
	bs = Fn8893(m, J, am, al)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = J
	K = J
f:
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	t = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	k = *(*int32)(unsafe.Add(a, _consts[102]))
	if t == k {
		goto g
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bx&1 != 0 {
		goto k
	}
	ar = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = base.B2i32(u == k)
	if u == k {
		v = as
		goto c
	}
	if u != 0 {
		ar = u
		goto l
	}
	v = as
c:
	at = v
m:
	if at != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if au != 0 {
		goto n
	}
o:
	bB = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	bC = Fn506(m, bB, 8588990, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 1
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 120
	m.StepsLeft = b - 1
	aZ = Fn709(m, aY, 8510140, c+Q)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	R = *(*int32)(unsafe.Add(a, uint32(a1)))
	g = *(*int32)(unsafe.Add(a, uint32(R)+16))
	h = *(*int32)(unsafe.Add(a, _consts[101]))
	if g != h {
		goto p
	}
	Z = R
	aa = g
q:
	F = c + 80
	m.StepsLeft = b - 1
	a7 = Fn8893(m, F, aa, Z)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = F
	p = F
r:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	be = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = be
	G = c + 96
	bf = *(*int32)(unsafe.Add(a, _consts[104]))
	ab = c + 32
	m.StepsLeft = b - 1
	bg = Fn719(m, G, bf, 2, ab, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, ab)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bg == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = G
	K = G
	goto f
a:
	m.StepsLeft = b
	return
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a9 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(c)+124))
	p = ba
	goto r
p:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if a2&1 != 0 {
		goto t
	}
	W = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(l == h)
	if l == h {
		n = X
		goto d
	}
	if l != 0 {
		W = l
		goto u
	}
	n = X
d:
	Y = n
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	o = *(*int32)(unsafe.Add(a, uint32(a5)))
	if Y == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Z = o
	aa = a6
	goto q
t:
	S = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if S == 0 {
		goto w
	}
	T = S + 1
	D = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = T - 1
	U = 0
	V = base.B2i32(E != U)
	if E == U {
		n = V
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+288))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+D)))
	if a4 != h {
		T = E
		D = D + 4
		goto x
	}
	n = V
	goto d
w:
	Y = 0
	goto v
y:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+124))
	K = bv
	goto f
i:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bn&1 != 0 {
		goto z
	}
	ai = i
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(q == j)
	if q == j {
		r = aj
		goto e
	}
	if q != 0 {
		ai = q
		goto A
	}
	r = aj
e:
	ak = r
B:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	s = *(*int32)(unsafe.Add(a, uint32(bq)))
	if ak == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)+16))
	al = s
	am = br
	goto j
z:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if ae == 0 {
		goto C
	}
	af = ae + 1
	H = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = af - 1
	ag = 0
	ah = base.B2i32(I != ag)
	if I == ag {
		r = ah
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+288))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+H)))
	if bp != j {
		af = I
		H = H + 4
		goto D
	}
	r = ah
	goto e
C:
	ak = 0
	goto B
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 88
	m.StepsLeft = b - 1
	Fn8894(m, e)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bF = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d-84))) = av
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	bH = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(d-80))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*uint8)(unsafe.Add(a, uint32(d-68))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(d-72))) = -1
	*(*int32)(unsafe.Add(a, uint32(d-76))) = bI
	f = d - 36
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	m.StepsLeft = b - 1
	ax = Fn4501(m, aw+44, 8490905, 14)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto E
	}
	w = 0
F:
	ay = d + -64
	*(*int32)(unsafe.Add(a, uint32(ay))) = w
	az = 0
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bL != l1 {
		goto G
	}
	aA = az
H:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aB = Fn4501(m, bM+44, 8490920, 12)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto I
	}
	x = 0
J:
	aC = d - 60
	*(*int32)(unsafe.Add(a, uint32(aC))) = x
	bO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bO != l1 {
		goto K
	}
	aD = 0
L:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aE = Fn4501(m, bP+44, 8501449, 15)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto M
	}
	y = az
N:
	aF = d - 56
	*(*int32)(unsafe.Add(a, uint32(aF))) = y
	aG = 0
	bR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bR != l1 {
		goto O
	}
	aH = aG
P:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aI = Fn4501(m, bS+44, 8501433, 15)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto Q
	}
	z = 0
R:
	aJ = d - 52
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z
	bU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bU != l1 {
		goto S
	}
	aK = 0
T:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aL = Fn4501(m, bV+44, 8501465, 13)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto U
	}
	A = aG
V:
	aM = d - 48
	*(*int32)(unsafe.Add(a, uint32(aM))) = A
	aN = 0
	bX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bX != l1 {
		goto W
	}
	aO = aN
X:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aP = Fn4501(m, bY+44, 8501479, 11)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto Y
	}
	B = 0
Z:
	aQ = d - 44
	*(*int32)(unsafe.Add(a, uint32(aQ))) = B
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if b0 != l1 {
		goto aa
	}
	aR = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aS = Fn4501(m, b1+44, 8417630, 11)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto ac
	}
	C = aN
ad:
	aT = d - 40
	*(*int32)(unsafe.Add(a, uint32(aT))) = C
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if b3 != l1 {
		goto ae
	}
	aU = 0
af:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+124))
	b4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	O = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+256))
	m.StepsLeft = b - 1
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, O, aV, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b6
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(cb)+24)) = O
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(cc)+28)) = 4
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(cd)+32)) = P
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ce)+36)) = P
	cf = *(*int32)(unsafe.Add(a, _consts[17]))
	if cf == P {
		goto b
	}
	m.StepsLeft = b - 1
	Fn8894(m, e)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
k:
	an = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if an == 0 {
		goto ag
	}
	ao = an + 1
	L = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = ao - 1
	ap = 0
	aq = base.B2i32(N != ap)
	if N == ap {
		v = aq
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)+288))
	bz = *(*int32)(unsafe.Add(a, uint32(by+L)))
	if bz != k {
		ao = N
		L = L + 4
		goto ah
	}
	v = aq
	goto c
ag:
	at = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn4647(m, au)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto o
E:
	bK = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = bK
	goto F
G:
	aA = w
	goto H
I:
	bN = *(*int32)(unsafe.Add(a, uint32(aB)))
	x = bN
	goto J
K:
	aD = x
	goto L
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	y = bQ
	goto N
O:
	aH = y
	goto P
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = bT
	goto R
S:
	aK = z
	goto T
U:
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	A = bW
	goto V
W:
	aO = A
	goto X
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = bZ
	goto Z
aa:
	aR = B
	goto ab
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	C = b2
	goto ad
ae:
	aU = C
	goto af
}
func Fn8923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, c, d, y, av, aw, ax, ay, az, z, aA, L, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, i, h, N, aK, aL, aM, aN, aO, aP, e, j int32
	var aQ, O, P, A, B, Q, R, aR, aS, S, n, T, o, U, V, f int32
	var aT, aU, W, X, C, D, Y, Z, aV, aW, aa, p, ab, q, ac, aX int32
	var aY, aZ, a0, ad, a1, a2, a3, a4, a5, a6, k, a7, a8, E, a9, ba int32
	var bb, bc, bd, ae, be, r, bf, bg, bh, F, bi, bj, s, bk, bl, bm int32
	var af, bn, ag, G, bo, H, bp, bq, br, bs, ah, bt, bu, bv, g, l int32
	var bw, ai, aj, I, J, ak, al, bx, by, am, t, an, u, ao, K, bz int32
	var bA, bB, bC, ap, bD, v, bE, aq, bF, ar, bG, as, at, w, bH, bI int32
	var x, bJ, bK, bL, bM int32
	_, _ = ay, aZ
	au = m.G0
	c = au - 192
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = d - 48
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av != -1 {
		goto l
	}
	switch l3 - 1 {
	case 0:
		goto m
	case 1, 2:
		goto n
	case 3:
		goto o
	default:
	case 7, 8:
		goto p
	case 9, 10:
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 188
	m.StepsLeft = b - 1
	br = Fn709(m, bq, 8633190, c)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != -1 {
		goto c
	}
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	ay = Fn527(m, ax, 0, 8567870, c+112)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(d-120))) = at
	*(*int32)(unsafe.Add(a, uint32(d-112))) = 776
	if l3 != 4 {
		goto r
	}
	x = as
s:
	*(*int32)(unsafe.Add(a, uint32(d-104))) = x
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d-100))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(x)+256))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, x, w, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-96))) = bL
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(y))) = l3
	bE = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF + 1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bG = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = v
	at = bG
	w = ar
	goto h
c:
	v = 0
	goto d
i:
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	if g == l {
		goto j
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bw&1 != 0 {
		goto t
	}
	am = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = base.B2i32(t == l)
	if t == l {
		u = an
		goto e
	}
	if t != 0 {
		am = t
		goto u
	}
	u = an
e:
	ao = u
v:
	if ao != 0 {
		goto j
	}
	v = g
	goto d
w:
	ah = d - 40
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt | i&65535
	m.StepsLeft = b - 1
	bu = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 775
	*(*int32)(unsafe.Add(a, uint32(d-16))) = bu
	goto c
q:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = d - 40
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 188
	m.StepsLeft = b - 1
	bk = Fn709(m, bj, 8640220, c+96)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == -1 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if bm == 12716880 {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(d-28)))
	if G != 0 {
		goto z
	}
A:
	H = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if H == 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	goto c
p:
	ad = d - 40
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+84))) = d - 36
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 180
	m.StepsLeft = b - 1
	a2 = Fn709(m, a1, 8510153, c - -64)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == -1 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if 5 <= uint32(a4) {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[103]))
	k = c + 128
	if k != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[106])) = a6
	*(*int32)(unsafe.Add(a, _consts[107])) = 1
	E = d - 32
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	ba = Fn6257(m, a9)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[107])) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, _consts[106])) = bd
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if ae == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(d-24))) = be
	r = *(*int32)(unsafe.Add(a, uint32(c)+184))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bf&64 == 0 {
		goto E
	}
	F = ae
F:
	*(*int32)(unsafe.Add(a, uint32(d-28))) = r
	bi = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bi + 1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 184
	m.StepsLeft = b - 1
	aM = Fn709(m, aL, 8719262, c+48)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == -1 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	e = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	j = *(*int32)(unsafe.Add(a, _consts[108]))
	if e == j {
		v = e
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if aQ&1 != 0 {
		goto G
	}
	S = e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(n == j)
	if n == j {
		o = T
		goto f
	}
	if n != 0 {
		S = n
		goto H
	}
	o = T
f:
	U = o
I:
	if U != 0 {
		v = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if V == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	f = Fn3210(m, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	if e != f {
		goto K
	}
L:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+256))
	if aX != 0 {
		g = f
		goto i
	}
k:
	aY = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	aZ = Fn506(m, aY, 8557419, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 128
	m.StepsLeft = b - 1
	aI = Fn709(m, aH, 8508384, c+32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+128))
	h = 1
	if uint32(h) < uint32(int32(uint32(i)>>(uint(h)%32))&h+i&h+int32(uint32(i)>>2)&h+int32(uint32(i)>>3)&h) {
		goto M
	}
	N = 0
N:
	if N == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8630488, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
m:
	z = d - 40
	*(*int64)(unsafe.Add(a, uint32(z))) = -4294967296
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = d - 36
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 188
	m.StepsLeft = b - 1
	aB = Fn709(m, aA, 8509528, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD < 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if -2 < aF {
		goto c
	}
	m.StepsLeft = b - 1
	Fn679(m, 3, 8677920, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
O:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
M:
	N = -1
	goto N
G:
	O = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if O == 0 {
		goto P
	}
	P = O + 1
	A = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = P - 1
	Q = 0
	R = base.B2i32(B != Q)
	if B == Q {
		o = R
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+288))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+A)))
	if aS != j {
		P = B
		A = A + 4
		goto Q
	}
	o = R
	goto f
P:
	U = 0
	goto I
J:
	g = e
	goto i
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aU&1 != 0 {
		goto R
	}
	aa = e
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(p == f)
	if p == f {
		q = ab
		goto g
	}
	if p != 0 {
		aa = p
		goto S
	}
	q = ab
g:
	ac = q
T:
	if ac == 0 {
		goto k
	}
	goto L
R:
	W = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if W == 0 {
		goto U
	}
	X = W + 1
	C = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = X - 1
	Y = 0
	Z = base.B2i32(D != Y)
	if D == Y {
		q = Z
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+288))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+C)))
	if aW != f {
		X = D
		C = C + 4
		goto V
	}
	q = Z
	goto g
U:
	ac = 0
	goto T
B:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8644701, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
C:
	a7 = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a8
	goto D
E:
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bg + 1
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	F = bh
	goto F
x:
	m.StepsLeft = b - 1
	af = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, af, ag, int32(156))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	goto y
z:
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bo + 1
	goto A
j:
	K = c + 128
	bz = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.StepsLeft = b - 1
	bB = Fn8893(m, K, g, bA)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = K
	ap = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(y))) = 4
	as = bD
	at = ap
	w = K
	goto h
t:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if ai == 0 {
		goto W
	}
	aj = ai + 1
	I = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = aj - 1
	ak = 0
	al = base.B2i32(J != ak)
	if J == ak {
		u = al
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+288))
	by = *(*int32)(unsafe.Add(a, uint32(bx+I)))
	if by != l {
		aj = J
		I = I + 4
		goto X
	}
	u = al
	goto e
W:
	ao = 0
	goto v
r:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	x = bI
	goto s
}
func Fn9378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, c, a9, ab, t, ba, ac, ad, ae, bb, af, o, ag, bc, bd, E int32
	var be, bf, u, v, j, ah, bg, bh, bi, d, f, bj, ai, aj, ak, bk int32
	var al, am, bl, bm, an, bn, ao, bo, w, x, y, bp, ap, aq, p, F int32
	var bq, br, bs, bt, bu, ar, as, z, at, au, av, bv, aw, ax, bw, n int32
	var g, h, G, bx, by, bz, bA, k, bB, H, ay, az, A, bC, aA, aB int32
	var aC, aD, aE, bD, bE, bF, aF, aG, aH, aI, bG, bH, bI, bJ, bK, bL int32
	var q, bM, bN, bO, bP, r, s, bQ, aJ, bR, bS, bT, bU, aK, aL, bV int32
	var I, J, K, bW, i, L, N, aM, O, B, P, Q, aN, aO, R, aP int32
	var aQ, aR, aS, aT, aU, bX, aV, aW, bY, bZ, S, T, b0, aX, U, aY int32
	var C, D, b1, aZ, b2, b3, a0, V, a1, W, X, b4, b5, a2, a3, b6 int32
	var Y, b7, b8, b9, ca, cb, cc, l, cd, ce, cf, cg, ch, ci, a4, a5 int32
	var cj, ck, cl, cm, cn, a6, co, cp, cq, cr, cs, ct, cu, Z, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, a7, cK, cL int32
	var cM, cN, cO, cP, aa, cQ, cR, cS, e int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bc, be, bp, bz, bE, bH, bY, b4, b7, cm, cr, cC, cM
	a8 = m.G0
	c = a8 - 336
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = l1
	if l2 != 0 {
		goto t
	}
	ab = 0
u:
	if l4 != 0 {
		goto v
	}
w:
	if l5 == 0 {
		goto k
	}
	t = 0
	if l2 == t {
		o = t
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ac = base.B2i32(ba == 47)
	ad = l2 - ac
	if uint32(ad) < 5 {
		o = t
		goto g
	}
	ae = l1 + ac
	m.StepsLeft = b - 1
	bb = Fn10583(m, ae, 8476369, 5)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		o = t
		goto g
	}
	if ad == 5 {
		o = 1
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+5)))
	o = base.B2i32(af == 47) | base.B2i32(af == 92)
g:
	if o == 0 {
		goto k
	}
	if l4 == 0 {
		goto l
	}
	ag = 0
	m.StepsLeft = b - 1
	bc = Fn4445(m, l4, 4096, 8421013, ag)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	e = ag
a:
	m.G0 = c + 336
	m.StepsLeft = b
	return e
t:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	ab = base.B2i32(a9 == 47)
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto w
l:
	e = 0
	goto a
k:
	if l2|l3 == 0 {
		goto x
	}
	u = c + 332
	v = c + 328
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	switch ah - 1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
h:
	d = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(f) <= 91 {
		goto A
	}
	if uint32(f) <= 236 {
		goto B
	}
	if uint32(f) <= 240 {
		goto C
	}
	if uint32(f) < 244 {
		goto D
	}
	al = 7
	am = 8470250
	if f != 244 {
		g = al
		h = am
		goto c
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -112 <= bl {
		g = al
		h = am
		goto c
	}
m:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= bv {
		goto d
	}
	aw = 2
E:
	ax = aw + d
	bw = int32(*(*int8)(unsafe.Add(a, uint32(ax)+1)))
	if -64 <= bw {
		goto d
	}
	n = ax + 1
f:
	d = n + 1
	goto e
b:
	m.StepsLeft = b
	return 0
x:
	E = 0
	if l4 == E {
		e = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l1
	m.StepsLeft = b - 1
	be = Fn4445(m, l4, 4096, 8390264, c+160)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	e = E
	goto a
F:
	if 2 <= uint32(g) {
		goto G
	}
	k = 0
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if bB&8 != 0 {
		e = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if ab != 0 {
		goto H
	}
	az = H
I:
	A = l0 + 36
	bC = *(*int32)(unsafe.Add(a, uint32(c)+332))
	m.StepsLeft = b - 1
	aA = Fn4501(m, A, bC, az)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto J
	}
	if l3 == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+332))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	bL = Fn4501(m, l0+80, bJ, bK)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	q = Fn4986(m, 1, 112)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(q)+106)))
	bO = bN | 40
	*(*uint16)(unsafe.Add(a, uint32(q)+106)) = uint16(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(c)+332))
	r = *(*int32)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	s = Fn4978(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	aJ = s + 16
	if r != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = l0
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = s
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(r+aJ))) = uint8(bR)
	e = q
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c+324))) = h
	goto F
z:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bh != 46 {
		goto h
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bi != 46 {
		goto h
	}
	g = 3
	h = 8566752
	goto c
y:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bg != 46 {
		goto h
	}
	g = 4
	h = 8566724
	goto c
M:
	g = 7
	h = 8470250
	goto c
d:
	goto M
i:
	aw = 1
	goto E
N:
	ar = 4
	as = 8566724
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if z == 0 {
		g = ar
		h = as
		goto c
	}
	if uint32(z) < 46 {
		d = p
		goto e
	}
	if z != 46 {
		goto O
	}
	at = 3
	au = 8566752
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if av == 47 {
		g = at
		h = au
		goto c
	}
	if av != 0 {
		d = p
		goto e
	}
	g = at
	h = au
	goto c
D:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= bu {
		goto d
	}
	goto m
P:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((bt+112)&255) {
		goto d
	}
	goto m
Q:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= bs {
		goto d
	}
	goto i
o:
	br = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= br {
		goto d
	}
	goto i
R:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= bq {
		goto d
	}
	n = d + 1
	goto f
S:
	p = d + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(F) < 46 {
		d = p
		goto e
	}
	if F == 46 {
		goto N
	}
	if 48 <= uint32(F) {
		d = p
		goto e
	}
	g = 2
	h = 8519996
	goto c
T:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bm == 47 {
		goto U
	}
	w = j
	x = ah
V:
	y = 1
	bp = base.B2i32(d+y+(w^-1) == x)
	if d+y+(w^-1) == x {
		goto W
	}
	ap = 7
X:
	if d+y+(w^-1) == x {
		goto Y
	}
	aq = 8470250
Z:
	g = ap
	h = aq
	goto c
A:
	if uint32(f) <= 41 {
		goto aa
	}
	if uint32(f) <= 47 {
		goto ab
	}
	if f != 63 {
		n = d
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bj == 47 {
		goto ac
	}
	aj = j
ad:
	*(*int32)(unsafe.Add(a, uint32(v))) = d + 1 + (aj ^ -1)
	ak = 0
	g = ak
	h = ak
	goto c
aa:
	if uint32(f) <= 12 {
		goto ae
	}
	if uint32(f) < 26 {
		goto d
	}
	n = d
	goto f
ae:
	if f == 0 {
		goto T
	}
	goto d
ab:
	if f == 47 {
		goto S
	}
	if f != 42 {
		n = d
		goto f
	}
	g = 6
	h = 8475931
	goto c
ac:
	ai = j + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	aj = ai
	goto ad
B:
	if uint32(f) <= 193 {
		goto af
	}
	if uint32(f) < 224 {
		goto R
	}
	if f != 224 {
		goto o
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bk&224 != 160 {
		goto d
	}
	goto i
af:
	if f == 92 {
		goto ag
	}
	if base.I32_extend8_s(f) < 0 {
		goto d
	}
	n = d
	goto f
ag:
	g = 5
	h = 8519985
	goto c
C:
	switch f - 237 {
	case 0:
		goto Q
	default:
		goto o
	case 3:
		goto P
	}
U:
	an = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = j + an
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = bn - an
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	w = bo
	x = ao
	goto V
W:
	ap = y
	goto X
Y:
	aq = 0
	goto Z
O:
	if 48 <= uint32(z) {
		d = p
		goto e
	}
	g = ar
	h = as
	goto c
G:
	G = 0
	if l4 == G {
		e = G
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+324))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by
	m.StepsLeft = b - 1
	bz = Fn4445(m, l4, 4096, 8455842, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	e = G
	goto a
H:
	if uint32(H) < 2 {
		e = k
		goto a
	}
	ay = H - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ay
	az = ay
	goto I
J:
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+106)))
	if aC&4 != 0 {
		e = k
		goto a
	}
	aD = aC & 8
	aE = 0
	if l3|base.B2i32(aD == aE) == aE {
		goto ah
	}
	aF = 0
	aG = base.B2i32(aD == aF) & base.B2i32(l3 == 2)
	if aG != 0 {
		goto ai
	}
	aH = aB
aj:
	aI = 0
	if base.B2i32(l4 == aI)|base.B2i32(aG == aI) != 0 {
		e = aH
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bG
	m.StepsLeft = b - 1
	bH = Fn4445(m, l4, 4096, 8392400, c+128)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	goto l
ah:
	if l4 == 0 {
		e = k
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bD
	m.StepsLeft = b - 1
	bE = Fn4445(m, l4, 4096, 8392468, c+144)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	e = k
	goto a
ai:
	aH = aF
	goto aj
n:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if bS&8 != 0 {
		e = k
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if bT == 0 {
		e = k
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+332))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+328))
	I = bU * 24
	J = aK
	K = aK + 20
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		e = k
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if bW == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(bV) <= uint32(L) {
		goto j
	}
	N = i + 16
	if L == 0 {
		goto al
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aM == 0 {
		goto am
	}
	O = i + 17
	B = aL
	P = L - 1
	Q = aM
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 0
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(P == aN)|(base.B2i32(Q != aO)|base.B2i32(aO == aN)) != 0 {
		aR = B
		aS = Q
		goto ao
	}
	R = 1
	aP = B + R
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aQ != 0 {
		O = O + R
		B = aP
		P = P - R
		Q = aQ
		goto an
	}
	aR = aP
	aS = 0
ao:
	aT = aR
	aU = aS
ap:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aV = aU - bX
aq:
	if aV != 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aW == 0 {
		goto ar
	}
	S = aW
as:
	T = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(T+(b0|S)<<2)))
	if aX == -1 {
		goto p
	}
	U = aX + T
	aY = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aY == i {
		W = U
		goto q
	}
	C = U
	D = aY
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if base.B2i32(D == 0)|base.B2i32(b1 != S) != 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aZ != b2 {
		goto r
	}
	m.StepsLeft = b - 1
	b3 = Fn10583(m, D+16, i+16, aZ)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		W = C
		goto q
	}
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a0 == -1 {
		goto p
	}
	V = a0 + T
	a1 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if a1 != i {
		C = V
		D = a1
		goto at
	}
	W = V
q:
	X = W
au:
	if X == 0 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	if a3 != 0 {
		goto aw
	}
ax:
	Y = 0
	if l4 == Y {
		e = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	m.StepsLeft = b - 1
	b7 = Fn4445(m, l4, 4096, 8519360, c+32)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	e = Y
	goto a
K:
	base.MemoryCopy(m, aJ, bP, r)
	goto L
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4930(m, cR)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	e = cQ
	goto a
j:
	aa = 24
	I = I - aa
	J = J + aa
	K = K + aa
	goto ak
al:
	aV = 0
	goto aq
am:
	aT = aL
	aU = 0
	goto ap
ar:
	m.StepsLeft = b - 1
	bY = Fn4485(m, i)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = bZ
	goto as
p:
	X = 0
	goto au
av:
	if l4 == 0 {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	m.StepsLeft = b - 1
	b4 = Fn4445(m, l4, 4096, 8408060, c+16)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	e = k
	goto a
az:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = a3
	ca = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b9 + ca
	m.StepsLeft = b - 1
	cb = Fn4445(m, c+320, 4096, 8454672, c+112)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	l = 0
	cd = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	ce = Fn3157(m, cd, l, c+176, l)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	if ce != 0 {
		goto aA
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+200))
	a4 = ci & 16384
	a5 = 0
	if l3|base.B2i32(a4 == a5) == a5 {
		goto aB
	}
	a6 = 0
	if base.B2i32(l3 == a6)|a4 == a6 {
		goto aC
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+332))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	Z = Fn4988(m, ct, cu)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+320))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	cy = Fn9372(m, l0, cw, cb, Z, cx)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	if cy != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn4930(m, Z)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+332))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	a7 = Fn4501(m, A, cI, cJ)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto ay
	}
	if l4 != 0 {
		goto aE
	}
s:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4930(m, cO)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	e = l
	goto a
aw:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+106)))
	if b6&16 != 0 {
		goto az
	}
	goto ax
aA:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4930(m, cg)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	e = l
	goto a
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4930(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if l4 == 0 {
		e = l
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cl
	m.StepsLeft = b - 1
	cm = Fn4445(m, l4, 4096, 8392468, c+96)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	e = l
	goto a
aC:
	co = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4930(m, co)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if l4 == 0 {
		e = l
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cq
	m.StepsLeft = b - 1
	cr = Fn4445(m, l4, 4096, 8392400, c+48)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	e = l
	goto a
aD:
	if l4 != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	Fn4930(m, Z)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4930(m, cF)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	e = l
	goto a
aF:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cB
	m.StepsLeft = b - 1
	cC = Fn4445(m, l4, 4096, 8580949, c+80)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	goto aG
aE:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cL
	m.StepsLeft = b - 1
	cM = Fn4445(m, l4, 4096, 8580860, c - -64)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	goto s
	goto s
}
func Fn9572(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, aj, b, D, e, f, d, E, r, ak, al, am, q, F, s, G int32
	var H, an, t, I, J, u, K, L, ao, l, v, ap, aq, i, ar, as int32
	var j, at, w, N, au, av, aw, ax, ay, n, O, az, P, aA, aB, k int32
	var Q, aC, R, aD, aE, aF, S, T, aG, aH, U, aI, aJ, aK, aL, aM int32
	var V, aN, aO, aP, W, aQ, aR, h, aS, aT, x, X, Y, g, o, y int32
	var Z, aU, aa, aV, ab, z, ac, aW, ad, aX, aY, aZ, ae, af, A, ag int32
	var B, ah, a0, C, a1, a2, a3, a4, ai int32
	var a5 int64
	_, _, _ = aN, aQ, aS
	p = 0
	aj = m.G0
	b = aj - 240
	m.G0 = b
	D = -1
	e = p
	f = p
	d = p
	E = p
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == 1 {
		goto i
	}
	if l0 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	ak = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = c - 1
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ai = al
l:
	m.G0 = b + 240
	m.StepsLeft = c
	return ai
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto m
a:
	aZ = int32(m.ExcTag)
	a5 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aZ == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	m.StepsLeft = c
	return 0
g:
	Z = 0
	if y == Z {
		goto q
	}
	ab = Z
	z = d
r:
	*(*int32)(unsafe.Add(a, _consts[111])) = o
	if g == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac&64 != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = aW - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto c
	}
	if ac&128 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	m.StepsLeft = c - 1
	Fn4930(m, g)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
c:
	if y == 0 {
		ai = ab
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	m.StepsLeft = c - 1
	Fn4455(m)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
i:
	g = e
	o = f
	y = E
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	q = r + 16
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = F
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 0 {
		goto v
	}
	G = s - 1
	H = G + q
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if an != 47 {
		s = G
		goto u
	}
	t = H
w:
	if t != 0 {
		goto x
	}
	I = q
y:
	J = I
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	u = Fn10604(m, J, 8476369)
	a = m.M
	c = m.StepsLeft
	K = 0
	if u == K {
		goto A
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if L != 46 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	ao = Fn10604(m, q, 8682406)
	a = m.M
	c = m.StepsLeft
	l = 0
	if ao != 0 {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	v = 0
	m.StepsLeft = c - 1
	ap = Fn9537(m, q, F, v, v, b+224, v)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		h = l
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+236)))
	if ar&96 != 0 {
		goto D
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+170)))
	if aH&240 == 0 {
		h = l
		goto b
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5381
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5382
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+237)))
	if aJ&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(i)+180))
	W = 0
	m.StepsLeft = c - 1
	aQ = Fn3139(m, aP, W, W)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = l
b:
	aS = 12716144
	aT = *(*int32)(unsafe.Add(a, _consts[111]))
	x = b + 16
	*(*int32)(unsafe.Add(a, _consts[111])) = x
	X = b + 12
	Y = 0
	if 0|base.B2i32(X == Y) == Y {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		goto t
	}
	goto k
v:
	t = 0
	goto w
x:
	I = t + 1
	goto y
A:
	h = 0
	goto b
B:
	if L != 0 {
		J = u + 5
		goto z
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8480220
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	m.StepsLeft = c - 1
	j = Fn4447(m, 4096, 8454944, b)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	w = b + 184
	N = 0
	base.MemoryFill(m, w, N, int32(40))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&64 == N {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aw = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = c - 1
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		h = j
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+204))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if O&64 != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	P = az - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto e
	}
	if O&128 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	Fn4930(m, n)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aB
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if k == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Q&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	R = aC - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto d
	}
	if Q&128 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	Fn4930(m, k)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aF != 2 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	m.T0[S].(func(*base.Module, int32))(m, T)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	base.MemoryCopy(m, l0, b+184, int32(40))
	h = j
	goto b
G:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
	goto H
I:
	m.StepsLeft = c - 1
	Fn10608(m, n)
	a = m.M
	c = m.StepsLeft
	goto e
J:
	m.StepsLeft = c - 1
	Fn10608(m, k)
	a = m.M
	c = m.StepsLeft
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aK = *(*int32)(unsafe.Add(a, _consts[113]))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+232))
	aM = *(*int32)(unsafe.Add(a, uint32(aK+aL*12)))
	V = 0
	m.StepsLeft = c - 1
	aN = Fn3139(m, aM, V, V)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = l
	goto b
K:
	g = h
	o = aT
	y = K
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	goto K
q:
	*(*int32)(unsafe.Add(a, _consts[114])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	aU = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = c - 1
	aa = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ab = aa
	z = aa
	goto r
s:
	m.StepsLeft = c - 1
	Fn10608(m, g)
	a = m.M
	c = m.StepsLeft
	goto c
o:
	ae = int32(a5)
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = b + 12
	B = 0
	ah = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if base.B2i32(ah == B)|base.B2i32(ag == B) == B {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if C != 0 {
		goto N
	}
	m.StepsLeft = c - 1
	Fn10404(m, A, af)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a0 == ag {
		goto O
	}
	C = 0
P:
	goto M
O:
	C = ah
	goto P
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	D = C
	e = a1
	f = a2
	d = a3
	E = af
	goto h
}
func Fn9828(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, am, ap, 0, an, ao)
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
	bE = Fn9829(m, h+12, B)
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
	bH = Fn4717(m, x, O)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bI = Fn4717(m, O, x)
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
	Fn671(m, ac, 2)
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
	af = Fn689(m, A, 1)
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
	aq = *(*int32)(unsafe.Add(a, _consts[17]))
	if aq != 0 {
		goto M
	}
N:
	ar = 0
	m.StepsLeft = b - 1
	Fn4470(m, ar, 8425164, ar)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto a
M:
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bj = *(*int32)(unsafe.Add(a, _consts[115]))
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
	a4 = Fn4378(m, c)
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
	ct = Fn10583(m, z+16, j+16, a8)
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
	p = Fn4396(m, c, b3)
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
	Fn3205(m, b9, c, ca, l1, 1, h+16, a0, a0)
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
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto a
X:
	bY = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	bZ = Fn506(m, bY, 8496625, 0)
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
	aA = Fn4503(m, az+88, bt)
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
	bm = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	bn = Fn506(m, bm, 8450958, 0)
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
	bC = Fn10583(m, w+16, i+16, aG)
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
	bx = Fn4485(m, i)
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
	Fn4430(m, g)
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
	aR = Fn4378(m, o)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[44]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+R)))
	aS = bR
	goto aq
ar:
	bT = *(*int32)(unsafe.Add(a, _consts[44]))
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
	Fn4974(m, q)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	goto h
W:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	goto a
P:
	m.StepsLeft = b - 1
	co = Fn4485(m, j)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = cp
	goto Q
n:
	bb = 0
	goto S
}
func Fn9857(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aN, b, aO, aP, aQ, f, K, aR, aS, L, aT, N, O, aU, aV, j int32
	var aW, P, Q, aX, aY, R, g, k, aZ, a0, a1, S, a2, T, U, V int32
	var W, l, a3, a4, a5, X, a6, Y, Z, a7, t, aa, a8, a9, u, ba int32
	var bb, ab, bc, ac, ad, ae, bd, be, bf, bg, bh, bi, n, o, bj, bk int32
	var v, af, w, bl, x, bm, bn, ag, bo, ah, ai, p, aj, y, bp, bq int32
	var br, ak, bs, al, am, bt, an, bu, ao, z, q, A, ap, B, bv, C int32
	var bw, bx, aq, by, r, ar, as, at, au, D, bz, bA, bB, av, bC, aw int32
	var ax, ay, bD, bE, bF, bG, az, bH, E, aA, F, bI, G, bJ, bK, aB int32
	var bL, aC, aD, aE, aF, bM, bN, bO, s, bP, bQ, bR, aG, bS, H, aH int32
	var bT, d, e, bU, bV, bW, i, bX, bY, h, bZ, aI, aJ, aK, aL, b0 int32
	var b1, I, J, b2, aM int32
	var b3 int64
	_, _, _, _, _, _, _, _, _, _ = aU, a0, a4, ba, bm, bq, bw, bA, bJ, bP
	aN = m.G0
	b = aN - 32
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aO != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(aQ-16)))
	if f == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	N = 12
	O = b + 24
	m.StepsLeft = c - 1
	aU = Fn5011(m, O, N, 0)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = 12
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	Q = aW + j
	aX = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = aX
	b3 = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = b3
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aY)))
	g = *(*int32)(unsafe.Add(a, uint32(R)+12))
	k = g + P
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aZ) <= uint32(k) {
		goto g
	}
	T = j
	U = N
h:
	if g != 0 {
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = k
	l = g + 14
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(a3) <= uint32(l) {
		goto k
	}
	Y = W
	Z = k
l:
	a7 = 23840
	*(*uint16)(unsafe.Add(a, uint32(Z+Y)+16)) = uint16(a7)
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if a9 != 0 {
		goto m
	}
	s = g + 15
	if uint32(aa) <= uint32(s) {
		goto n
	}
	aG = t
o:
	bS = 10
	*(*uint8)(unsafe.Add(a, uint32(s+aG+15))) = uint8(bS)
	H = s
p:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+H)+16)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = H
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bU) <= uint32(e) {
		goto q
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bV&64 != 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if bW != 1 {
		goto c
	}
	m.StepsLeft = c - 1
	i = Fn4983(m, d, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bY & -513
	I = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	J = I
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if b2&64 != 0 {
		goto s
	}
	aM = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn670(m)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
f:
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	if K != 0 {
		goto u
	}
v:
	L = 0
	m.StepsLeft = c - 1
	Fn4470(m, L, 8425164, L)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
u:
	aR = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aS = *(*int32)(unsafe.Add(a, _consts[115]))
	if aR == aS {
		goto b
	}
	goto v
g:
	m.StepsLeft = c - 1
	a0 = Fn5011(m, O, k, 0)
	a = m.M
	c = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = S
	U = a2
	goto h
i:
	V = 16
	base.MemoryCopy(m, T+U+V, R+V, g)
	goto j
k:
	m.StepsLeft = c - 1
	a4 = Fn5011(m, b+24, l, 0)
	a = m.M
	c = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	Z = a6
	goto l
m:
	u = g + 17
	if uint32(aa) <= uint32(u) {
		goto w
	}
	ac = t
	ad = l
x:
	ae = ad + ac
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	*(*uint8)(unsafe.Add(a, uint32(ae)+18)) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, _consts[119])))
	*(*uint16)(unsafe.Add(a, uint32(ae)+16)) = uint16(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = u
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	m.StepsLeft = c - 1
	Fn5014(m, b+24, 8725774, b+16)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	n = 0
	o = 32
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if uint32(bk) <= uint32(n) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	an = b + 24
	m.StepsLeft = c - 1
	Fn5014(m, an, 8722221, b)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ao+o)))
	if z != 0 {
		goto A
	}
	az = ao
B:
	m.StepsLeft = c - 1
	Fn9632(m, an, az+o+8)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E == 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = aA + 3
	bI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(F) < uint32(bI) {
		aC = E
		aD = F
		aE = aA
		goto D
	}
	G = F
E:
	m.StepsLeft = c - 1
	bJ = Fn5011(m, b+24, G, 0)
	a = m.M
	c = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = aB
	aD = G
	aE = bL
D:
	aF = aC + aE
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	*(*uint8)(unsafe.Add(a, uint32(aF)+18)) = uint8(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, _consts[121])))
	*(*uint16)(unsafe.Add(a, uint32(aF)+16)) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = aD
	n = n + 1
	o = o + 24
	goto y
w:
	m.StepsLeft = c - 1
	ba = Fn5011(m, b+24, u, 0)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ab
	ad = bc
	goto x
z:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = af + 4
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(w) < uint32(bl) {
		ah = v
		ai = af
		p = w
		goto G
	}
	x = w
H:
	m.StepsLeft = c - 1
	bm = Fn5011(m, b+24, x, 0)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = ag
	ai = bo
	p = x
G:
	*(*int32)(unsafe.Add(a, uint32(ah+ai)+16)) = 175972384
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = p
	y = p + 2
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bp) <= uint32(y) {
		goto I
	}
	al = aj
	am = p
J:
	bt = 2685
	*(*uint16)(unsafe.Add(a, uint32(am+al)+16)) = uint16(bt)
	H = y
	goto p
F:
	x = 4
	goto H
I:
	m.StepsLeft = c - 1
	bq = Fn5011(m, b+24, y, 0)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ak
	am = bs
	goto J
A:
	q = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A != 0 {
		goto K
	}
	C = q
L:
	m.StepsLeft = c - 1
	bw = Fn5011(m, b+24, C, 0)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	by = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	r = C
	ar = aq
	as = by
M:
	if q != 0 {
		goto N
	}
O:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = r
	D = r + 3
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bz) <= uint32(D) {
		goto P
	}
	aw = au
	ax = r
Q:
	ay = ax + aw
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	*(*uint8)(unsafe.Add(a, uint32(ay)+18)) = uint8(bD)
	bE = int32(*(*uint16)(unsafe.Add(a, _consts[123])))
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = D
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = bG
	goto B
K:
	ap = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = ap + q
	bv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(B) < uint32(bv) {
		r = B
		ar = A
		as = ap
		goto M
	}
	C = B
	goto L
N:
	at = 16
	base.MemoryCopy(m, ar+as+at, z+at, q)
	goto O
P:
	m.StepsLeft = c - 1
	bA = Fn5011(m, b+24, D, 0)
	a = m.M
	c = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = av
	ax = bC
	goto Q
C:
	G = 3
	goto E
n:
	m.StepsLeft = c - 1
	bP = Fn5011(m, b+24, s, 0)
	a = m.M
	c = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = bR
	goto o
q:
	J = d
	goto r
c:
	m.StepsLeft = c - 1
	h = Fn4978(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(aI) {
		goto R
	}
	aJ = aI
S:
	aK = aJ + 1
	if aK != 0 {
		goto T
	}
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b0&64 != 0 {
		I = h
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 - 1
	I = h
	goto d
R:
	aJ = e
	goto S
T:
	aL = 16
	base.MemoryCopy(m, h+aL, d+aL, aK)
	goto U
s:
	aM = 6
	goto t
}
func Fn10028(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn4505(m)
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
	Fn4470(m, S, 8576524, S)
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
	aP = Fn4505(m)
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
	Fn4566(m, P)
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
	a5 = Fn5025(m, a4, ad)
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
	E = Fn10031(m, a7, a8)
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
	ag = Fn10596(m, af)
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
	Fn728(m, c, bf, aj, c+16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[64]))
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
	Fn4566(m, e)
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
	Fn4470(m, F, 8576524, F)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	am = F
W:
	m.StepsLeft = b - 1
	f = Fn10029(m, i, am)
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
	aD = Fn10596(m, v)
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
	N = Fn10031(m, bV, bW)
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
	Fn10032(m, e, v, aG, c+16)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
r:
	ca = *(*int32)(unsafe.Add(a, _consts[64]))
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
	cc = Fn10035(m, i, aN, 0)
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
	V = Fn10029(m, i, x)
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
	bc = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	m.StepsLeft = b - 1
	Fn10032(m, e, 8448342, 11, c)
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
	by = Fn10033(m, i, 0)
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
	G = Fn10031(m, bm, bn)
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
	bq = Fn4551(m, e, c+16)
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
	J = Fn10031(m, bH, d)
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
	bK = Fn4551(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[64]))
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
	bQ = Fn5025(m, bP, aC)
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
	p = Fn10034(m, bZ, b0)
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
	Fn6183(m, p, d, 0)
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
	b7 = Fn4551(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn10325(m *base.Module, l0 int32, l1 int32) {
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
	ah = *(*int32)(unsafe.Add(a, _consts[124]))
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
	ai = Fn710(m, af, A, 8718379, c+16)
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
	ao = Fn10729(m, an, C, C)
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
	J = Fn10281(m, d, x, r)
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
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 8760903
	n = 0
	m.StepsLeft = b - 1
	aM = Fn5494(m, n, n, n, aL, n, 25, 1, 3, n, n, n, n, n, 8461360, g+32)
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
	ab = Fn10263(m, d)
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
	Fn4470(m, B, 8424944, B)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
i:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8553041
	aq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	if ap == 8 {
		goto w
	}
	D = 2
x:
	m.StepsLeft = b - 1
	Fn679(m, D, 8500683, c)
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
	G = Fn10281(m, d, x, r)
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
	H = Fn10266(m, d, w)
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
	I = Fn10263(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 8761179
	h = 0
	m.StepsLeft = b - 1
	az = Fn5494(m, h, h, h, h, h, 25, 1, 3, h, h, h, h, h, 8461360, g)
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
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8760903
	k = 0
	m.StepsLeft = b - 1
	aE = Fn5494(m, k, k, k, aD, k, 25, 1, 3, k, k, k, k, k, 8461360, g+16)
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
	S = Fn5291(m, aZ, 8634822)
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
	U = Fn5291(m, a1, 8724185)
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
	W = Fn5260(m, a3, 1, V)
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
	X = Fn5291(m, a5, q)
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
	Y = Fn5260(m, a7, 1, V)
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
	Z = Fn5291(m, a9, 8723017)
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
	aa = Fn5291(m, bb, u)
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
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 8760589
	l = 0
	m.StepsLeft = b - 1
	aJ = Fn5494(m, l, l, l, aI, l, 25, 1, 3, l, l, l, l, l, 8461360, g - -64)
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
	L = Fn5291(m, aR, 8723008)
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
	O = Fn5260(m, aT, 1, N)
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
	P = Fn5291(m, aV, s)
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
	Q = Fn5260(m, aX, 1, N)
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
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 8761251
	o = 0
	m.StepsLeft = b - 1
	aP = Fn5494(m, o, o, o, aO, o, 25, 1, 3, o, o, o, o, o, 8461360, g+48)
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
func Fn10526(m *base.Module, l0 float64, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, P, Q, q, r, R, k, s, S, h, T, U, t, f, u int32
	var l, V, W int32
	var c, X, d, Y, v, w, Z, aa, ab, ac, ad, n, o, ae, x, af int64
	var ag, ah, y, aK, z, ai int64
	var aj, ak, A, al, B, am, aL, aM, an, ao, ap, C, aq, ar, as, at float64
	var aN, aO, au, av, e, D, E, aw, aP, aQ, F, aR, aS, aT, aU, aV float64
	var aW, ax, G, H, I, ay, aX, aY, aZ, az, aA, aB, a0, a1, i, J float64
	var a2, a3, a4, a5, a6, K, aC, L, aD, g, p, aE, aF, aG, aH, aI float64
	var aJ, j float64
	N = 0
	c = base.I64_reinterpret_f64(l1)
	X = 52
	O = 2047
	P = base.I32_wrap_i64(int64(uint64(c)>>(uint(X)%64))) & O
	Q = P - 1086
	d = base.I64_reinterpret_f64(l0)
	q = base.I32_wrap_i64(int64(uint64(d) >> (uint(X) % 64)))
	if base.B2i32(4294967167 < uint32(Q))&base.B2i32(4294965250 <= uint32(q-O)) != 0 {
		o = d
		f = N
		goto d
	}
	Y = 1
	v = c << (uint(Y) % 64)
	if 18437736874454810623 <= uint64(v-Y) {
		goto f
	}
	Z = 1
	if 18437736874454810623 <= uint64(d<<(uint(Z)%64)-Z) {
		goto g
	}
	if d < 0 {
		goto h
	}
	n = d
	U = q
	t = N
i:
	if uint32(Q) <= 4294967167 {
		goto j
	}
	if U != 0 {
		o = n
		f = t
		goto d
	}
	o = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 - 234187180623265792
	f = t
d:
	ae = -134217728
	an = base.F64_reinterpret_i64(c & ae)
	x = o - 4604531861337669632
	af = o - x&-4503599627370496
	ao = base.F64_reinterpret_i64((af + 2147483648) & -4294967296)
	u = base.I32_wrap_i64(int64(uint64(x)>>45)) & 127 << 5
	ap = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	C = base.F64_add(base.F64_mul(ao, ap), float64(-1))
	aq = *(*float64)(unsafe.Add(a, _consts[126]))
	ar = base.F64_mul(C, aq)
	as = base.F64_mul(C, ar)
	ag = 52
	at = base.F64_convert_i64_s(x >> (uint(ag) % 64))
	aN = *(*float64)(unsafe.Add(a, _consts[127]))
	aO = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[128])))
	au = base.F64_add(base.F64_mul(at, aN), aO)
	av = base.F64_mul(ap, base.F64_sub(base.F64_reinterpret_i64(af), ao))
	e = base.F64_add(C, av)
	D = base.F64_add(au, e)
	E = base.F64_add(as, D)
	aw = base.F64_mul(aq, e)
	aP = *(*float64)(unsafe.Add(a, _consts[129]))
	aQ = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[130])))
	F = base.F64_mul(e, aw)
	aR = *(*float64)(unsafe.Add(a, _consts[131]))
	aS = *(*float64)(unsafe.Add(a, _consts[132]))
	aT = *(*float64)(unsafe.Add(a, _consts[133]))
	aU = *(*float64)(unsafe.Add(a, _consts[134]))
	aV = *(*float64)(unsafe.Add(a, _consts[135]))
	aW = *(*float64)(unsafe.Add(a, _consts[136]))
	ax = base.F64_add(base.F64_add(base.F64_add(as, base.F64_sub(D, E)), base.F64_add(base.F64_mul(av, base.F64_add(ar, aw)), base.F64_add(base.F64_add(base.F64_mul(at, aP), aQ), base.F64_add(e, base.F64_sub(au, D))))), base.F64_mul(base.F64_mul(e, F), base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(e, aR), aS)), base.F64_add(base.F64_mul(e, aT), aU))), base.F64_add(base.F64_mul(e, aV), aW))))
	G = base.F64_add(E, ax)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & ae)
	I = base.F64_mul(an, H)
	ah = base.I64_reinterpret_f64(I)
	l = base.I32_wrap_i64(int64(uint64(ah)>>(uint(ag)%64))) & 2047
	if uint32(l-969) < 63 {
		V = l
		goto e
	}
	if uint32(l) <= 968 {
		goto k
	}
	if uint32(l) < 1033 {
		V = 0
		goto e
	}
	if ah < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aY = Fn10513(m, f, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aY
a:
	m.StepsLeft = b
	return j
f:
	aj = float64(1)
	if base.B2i32(v == 0)|base.B2i32(d == 4607182418800017408) != 0 {
		j = aj
		goto a
	}
	w = d << 1
	if base.B2i32(uint64(v) < 18437736874454810625)&base.B2i32(uint64(w) <= 18437736874454810624) == 0 {
		goto m
	}
	if w == 9214364837600034816 {
		j = aj
		goto a
	}
	if base.B2i32(c < 0)^base.B2i32(uint64(w) < 9214364837600034816) != 0 {
		goto n
	}
	ak = base.F64_mul(l1, l1)
o:
	m.StepsLeft = b
	return ak
m:
	m.StepsLeft = b
	return base.F64_add(l0, l1)
n:
	ak = float64(0)
	goto o
g:
	A = base.F64_mul(l0, l0)
	if d < 0 {
		goto p
	}
	B = A
q:
	if 0 <= c {
		j = B
		goto a
	}
	m.StepsLeft = b
	return base.F64_div(float64(1), B)
p:
	r = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(r) < 1023 {
		k = 0
		goto b
	}
	if 1075 < uint32(r) {
		k = 2
		goto b
	}
	aa = 1
	ab = aa << (uint(base.I64_extend_i32_u(1075-r)) % 64)
	if (ab-aa)&c != 0 {
		k = 0
		goto b
	}
	if c&ab == 0 {
		goto r
	}
	R = 1
s:
	k = R
b:
	if k == 1 {
		goto t
	}
	al = A
u:
	B = al
	goto q
r:
	R = 2
	goto s
t:
	al = base.F64_neg(A)
	goto u
h:
	s = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(s) < 1023 {
		h = 0
		goto c
	}
	if 1075 < uint32(s) {
		h = 2
		goto c
	}
	ac = 1
	ad = ac << (uint(base.I64_extend_i32_u(1075-s)) % 64)
	if (ad-ac)&c != 0 {
		h = 0
		goto c
	}
	if c&ad == 0 {
		goto v
	}
	S = 1
w:
	h = S
c:
	if h == 0 {
		goto x
	}
	if h == 1 {
		goto y
	}
	T = 0
z:
	n = base.I64_reinterpret_f64(l0) & 9223372036854775807
	U = q & 2047
	t = T
	goto i
v:
	S = 2
	goto w
x:
	am = base.F64_sub(l0, l0)
	m.StepsLeft = b
	return base.F64_div(am, am)
y:
	T = 262144
	goto z
j:
	if base.B2i32(uint32(P) < 958)|base.B2i32(n == 4607182418800017408) != 0 {
		j = float64(1)
		goto a
	}
	if base.B2i32(c < 0) == base.B2i32(4607182418800017408 < uint64(n)) {
		m.StepsLeft = b - 1
		aM = Fn10513(m, 0, float64(1.2882297539194267e-231))
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return aM
	}
	m.StepsLeft = b - 1
	aL = Fn10513(m, 0, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aL
e:
	aZ = *(*float64)(unsafe.Add(a, _consts[137]))
	az = *(*float64)(unsafe.Add(a, _consts[138]))
	aA = base.F64_add(base.F64_mul(I, aZ), az)
	aB = base.F64_sub(aA, az)
	a0 = *(*float64)(unsafe.Add(a, _consts[139]))
	a1 = *(*float64)(unsafe.Add(a, _consts[140]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, an), H), base.F64_mul(l1, base.F64_add(base.F64_add(ax, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(aB, a0), base.F64_add(base.F64_mul(aB, a1), I)))
	J = base.F64_mul(i, i)
	a2 = *(*float64)(unsafe.Add(a, _consts[141]))
	a3 = *(*float64)(unsafe.Add(a, _consts[142]))
	a4 = *(*float64)(unsafe.Add(a, _consts[143]))
	a5 = *(*float64)(unsafe.Add(a, _consts[144]))
	y = base.I64_reinterpret_f64(aA)
	W = base.I32_wrap_i64(y) << 4 & 2032
	a6 = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[145])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, a2), a3)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a4), a5)), base.F64_add(a6, i)))
	aK = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[146])))
	z = aK + (y+base.I64_extend_i32_u(f))<<45
	if V == 0 {
		goto A
	}
	aJ = base.F64_reinterpret_i64(z)
	j = base.F64_add(base.F64_mul(aJ, K), aJ)
	goto a
k:
	if f != 0 {
		goto B
	}
	ay = float64(1)
C:
	m.StepsLeft = b
	return ay
B:
	ay = float64(-1)
	goto C
l:
	m.StepsLeft = b - 1
	aX = Fn10513(m, f, float64(1.2882297539194267e-231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aX
A:
	if y&2147483648 == 0 {
		goto D
	}
	ai = z + 4602678819172646912
	L = base.F64_reinterpret_i64(ai)
	aD = base.F64_mul(L, K)
	g = base.F64_add(aD, L)
	if base.F64_lt(base.F64_abs(g), float64(1)) != 0 {
		goto E
	}
	aH = g
F:
	aI = base.F64_mul(aH, float64(2.2250738585072014e-308))
G:
	m.StepsLeft = b
	return aI
D:
	aC = base.F64_reinterpret_i64(z - 4544132024016830464)
	aI = base.F64_mul(base.F64_add(base.F64_mul(aC, K), aC), float64(5.486124068793689e+303))
	goto G
E:
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	p = float64(1)
I:
	aE = base.F64_add(g, p)
	aF = base.F64_sub(base.F64_add(aE, base.F64_add(base.F64_add(aD, base.F64_sub(L, g)), base.F64_add(g, base.F64_sub(p, aE)))), p)
	if base.F64_eq(aF, float64(0)) != 0 {
		goto J
	}
	aG = aF
K:
	aH = aG
	goto F
H:
	p = float64(-1)
	goto I
J:
	aG = base.F64_reinterpret_i64(ai & int64(-9223372036854775807-1))
	goto K
}
func Fn10612(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
