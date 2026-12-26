package p15

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p14"
	"unsafe"
)

func Fn275(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, w, x, y, X, z, t, Y, A, B, Z, aa, C, D, ab int32
	var u, ac, ad, E, ae, af, F, G, H, I, J, K, L, ag, d, ah int32
	var v, e, ai, aj, f, ak, al, am, an, g, ao, ap, h, aq, ar, i int32
	var as, at, j, au, av, k, aw, ax, ay, N, az, l, aA, aB, aC, O int32
	var P, aD, aE, aF, aG, n, aH, aI, Q, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, o, aV, aW, R, aX, aY, aZ, a0, a1, p, a2 int32
	var a3, S, a4, a5, a6, a7, a8, q, a9, ba, T, bb, bc, bd, be, bf int32
	var r, bg, bh, U, bi, bj, bk, bl, bm, s, bn, bo, V, bp, bq, br int32
	var bs, bt, bu int32
	_, _, _, _, _, _, _, _ = aF, aM, aT, a0, a7, be, bl, bs
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = -3
	if uint32(x) < uint32(w+x) {
		goto e
	}
	y = 1
	m.StepsLeft = b - 1
	Fn3420(m, y, 2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	z = 0
	F = y
	G = z
	H = z
f:
	I = F
	J = 0
	K = G
	L = H
g:
	m.StepsLeft = b - 1
	Fn3421(m, I, K, 0, J, L)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	d = Fn272(m, D+16, ab, c+7)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if d != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
e:
	t = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y != 6 {
		goto i
	}
	C = t
j:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if w == 1 {
		goto c
	}
	u = l0 + 64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac != 4 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	goto c
b:
	m.StepsLeft = b
	return
i:
	A = c + 8
	B = 1
	m.StepsLeft = b - 1
	Z = Fn3453(m, t, A, B)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		C = A
		goto j
	}
	I = 9
	J = 4
	K = B
	L = t
	goto g
k:
	E = 2
	m.StepsLeft = b - 1
	ae = Fn3446(m, u, c+28, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		goto c
	}
	F = 9
	G = E
	H = u
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v < 0 {
		goto l
	}
	switch v {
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
	case 7:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8459390, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn270(m, d)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	goto d
l:
	m.StepsLeft = b - 1
	N = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aA&64 != 0 {
		O = N
		P = 6
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aB + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = aC
	P = 262
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+124))
	m.StepsLeft = b - 1
	aF = Fn5228(m, O, aE, c+8)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
u:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aH&64 != 0 {
		Q = 6
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aI + 1
	Q = 262
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	m.StepsLeft = b - 1
	aM = Fn5228(m, aJ, aL, c+8)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
w:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if aO != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+132))
	m.StepsLeft = b - 1
	aT = Fn5228(m, aQ, aS, c+8)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
y:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aV&64 != 0 {
		R = 6
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aW + 1
	R = 262
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+136))
	m.StepsLeft = b - 1
	a0 = Fn5228(m, aX, aZ, c+8)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
z:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a2&64 != 0 {
		S = 6
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a3 + 1
	S = 262
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+144))
	m.StepsLeft = b - 1
	a7 = Fn5228(m, a4, a6, c+8)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
B:
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a9&64 != 0 {
		T = 6
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ba + 1
	T = 262
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+152))
	m.StepsLeft = b - 1
	be = Fn5228(m, bb, bd, c+8)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
D:
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bg&64 != 0 {
		U = 6
		goto G
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bh + 1
	U = 262
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+156))
	m.StepsLeft = b - 1
	bl = Fn5228(m, bi, bk, c+8)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
F:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bn&64 != 0 {
		V = 6
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bo + 1
	V = 262
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+160))
	m.StepsLeft = b - 1
	bs = Fn5228(m, bp, br, c+8)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	goto a
t:
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aw&64 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
s:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&64 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
r:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if as&64 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
q:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aq&64 == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ao&64 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
o:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if am != 1 {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	goto a
n:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ak&64 == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
m:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
N:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
M:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
L:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
K:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
J:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
I:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
}
func Fn642(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aE, b, aF, aG, aH, aI, P, q, B, C, D, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, g, r, Q, R, S, aS, s, E, aT, aU, T, U int32
	var V, aV, t, W, aW, aX, d, aY, X, aZ, Y, a0, u, Z, a1, l int32
	var a2, a3, aa, a4, ab, a5, v, ac, a6, n, a7, a8, ad, e, ae, af int32
	var ag, ah, a9, ai int32
	var ba, bb, aj, bc, bd, be, bf, bg, bh, w, bi, o, ak, F, bj, bk int64
	var al, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var G, am, an, p, bA, bB, bC, k, bD, f, ao, ap, i, aq, bE, bF int64
	var bG, ar, bH, H, as, bI, bJ, x, at, au, I, bK, bL, av, bM, J int64
	var aw, bN, bO, y, ax, ay, K, bP, bQ, z, az, bR, bS, bT, bU, j int64
	var bV, bW, bX, L, N, aA, bY, bZ, A, O, aB, h, aC, aD int64
	_, _ = a3, a8
	aE = m.G0
	b = aE - 48
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aF == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	switch aG + -2 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
c:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch aH + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
j:
	m.StepsLeft = c - 1
	Fn640(m, l0)
	a = m.M
	c = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aI == 0 {
		goto k
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l0)))
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	w = Fn596(m, bf, bg, bh, 0)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if P != 2 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if w != 0 {
		goto v
	}
	if q != 0 {
		goto w
	}
	C = 0
l:
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi - w + base.I64_extend_i32_s(C)
k:
	m.StepsLeft = c - 1
	Fn640(m, l0)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if aJ == 0 {
		goto x
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bl + bm
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bn + bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bp + bq
	br = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = br + bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bt + bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv + bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)))
	by = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx + by
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch aK + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
m:
	m.StepsLeft = c - 1
	Fn640(m, l0)
	a = m.M
	c = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aL == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aM != 1 {
		goto n
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	am = 5
	an = base.I64_div_s(G, am)
	p = G - an*am
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	k = Fn596(m, bA, bB, bC, 0)
	a = m.M
	c = m.StepsLeft
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	f = bD + an*7
	if G < 1 {
		goto A
	}
	if p != 0 {
		goto B
	}
	if k == 6 {
		goto C
	}
	if k != 0 {
		i = f
		goto a
	}
	i = f + -2
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i + p
n:
	m.StepsLeft = c - 1
	Fn640(m, l0)
	a = m.M
	c = m.StepsLeft
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = aq
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ar = bF*60 + bE*3600 + bG
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = ar
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < H {
		goto D
	}
	as = 9
E:
	bI = base.I64_div_s((as+H)*153+2, int64(5))
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	x = bJ - base.I64_extend_i32_u(base.B2i32(H < 3))
	if x < 0 {
		goto F
	}
	at = x
G:
	au = base.I64_div_s(at, int64(400))
	I = au*-400 + x
	bK = base.I64_div_s(I, int64(4))
	bL = base.I64_div_s(I, int64(-100))
	av = ar + (bH+bI+au*146097+bK+I*365+bL+-719469)*43200
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = av
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < J {
		goto H
	}
	aw = 9
I:
	bN = base.I64_div_s((aw+J)*153+2, int64(5))
	bO = *(*int64)(unsafe.Add(a, uint32(l0)))
	y = bO - base.I64_extend_i32_u(base.B2i32(J < 3))
	if y < 0 {
		goto J
	}
	ax = y
K:
	ay = base.I64_div_s(ax, int64(400))
	K = ay*-400 + y
	bP = base.I64_div_s(K, int64(4))
	bQ = base.I64_div_s(K, int64(-100))
	z = (bM+bN+ay*146097+bP+K*365+bQ+-719469)*43200 + av
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = z
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch aN + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
		g = l1
	}
O:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	if g == r {
		goto d
	}
	Q = b + 44
	R = b + 32
	S = b + 28
	aS = m.G0
	s = aS - 16
	m.G0 = s
	if g == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	E = Fn633(m, g, z, s+8)
	a = m.M
	c = m.StepsLeft
	if E == 0 {
		goto e
	}
	if Q == 0 {
		goto P
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aT
P:
	if S == 0 {
		goto Q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(S))) = aU
Q:
	if R == 0 {
		goto e
	}
	bR = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = bR
e:
	m.G0 = s + 16
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	bT = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	T = b + 24
	U = 16
	V = b + U
	aV = m.G0
	t = aV - U
	m.G0 = t
	if g == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	W = Fn633(m, g, bS-bT, t+8)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		goto f
	}
	if T == 0 {
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aW
R:
	if V == 0 {
		goto f
	}
	bU = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(V))) = bU
f:
	m.G0 = t + 16
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aX != d {
		h = j
		e = d
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if aY == 0 {
		h = j
		e = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d < 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aZ == 0 {
		goto g
	}
	if X != 0 {
		goto g
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Y = b + 12
	a0 = m.G0
	u = a0 - 16
	m.G0 = u
	if g == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Z = Fn633(m, g, bV-base.I64_extend_i32_u(d)+-7200, u+8)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		goto h
	}
	if Y == 0 {
		goto S
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = a1
S:
	if b == 0 {
		goto h
	}
	bW = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
h:
	m.G0 = u + 16
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l == a2 {
		h = j
		e = d
		goto b
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	a3 = base.B2i32(L-base.I64_extend_i32_s(l) < N)
	if L-base.I64_extend_i32_s(l) < N {
		goto T
	}
	aA = j
U:
	if L-base.I64_extend_i32_s(l) < N {
		goto V
	}
	aa = d
W:
	h = aA
	e = aa
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	if h == int64(-9223372036854775807-1) {
		ah = e
		goto X
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aD = aC - base.I64_extend_i32_s(e)
	if h+base.I64_extend_i32_s(ae-e) <= aD {
		goto Y
	}
	af = e
Z:
	if aD < h {
		goto aa
	}
	ag = e
ab:
	ah = ag
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = aC + base.I64_extend_i32_s(0-ah)
	m.StepsLeft = c - 1
	Fn611(m, l0, g)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto ac
	}
d:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 0
	m.G0 = b + 48
	m.StepsLeft = c
	return
r:
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc + bd + aj
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba + bb
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be + 1
	goto j
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto j
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	o = base.I64_extend_i32_s(D) - w
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if -1 < ak {
		goto ad
	}
	if o < 0 {
		goto ae
	}
ad:
	if ak < 0 {
		F = o
		goto o
	}
	if base.I64_extend_i32_s(0-P) < o {
		F = o
		goto o
	}
ae:
	F = o + 7
o:
	if D < 0 {
		goto af
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	al = bj + F
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = B
	C = B
	goto l
v:
	if q != 0 {
		C = q
		goto l
	}
	B = 7
	goto p
w:
	B = q + -7
	goto p
af:
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	al = base.I64_extend_i32_s(0-D) - w + bk + -7
	goto ag
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz + 1
	goto m
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto m
A:
	if p != 0 {
		goto ah
	}
	if k == 0 {
		goto ai
	}
	if k != 6 {
		i = f
		goto a
	}
	i = f + 2
	goto a
B:
	if k != 6 {
		goto aj
	}
	i = f + 1
	goto a
C:
	i = f + -1
	goto a
aj:
	if 5 < k+p {
		goto ak
	}
	ao = f
al:
	i = ao
	goto a
ak:
	ao = f + 2
	goto al
ah:
	if k != 0 {
		goto am
	}
	i = f + -1
	goto a
ai:
	i = f + 1
	goto a
am:
	if k+p < 1 {
		goto an
	}
	ap = f
ao:
	i = ap
	goto a
an:
	ap = f + -2
	goto ao
D:
	as = -3
	goto E
F:
	at = x + -399
	goto G
H:
	aw = -3
	goto I
J:
	ax = y + -399
	goto K
N:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = aR
	goto O
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = z + base.I64_extend_i32_s(aP*-3600-aQ)
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = z + base.I64_extend_i32_s(0-aO)
	goto d
g:
	if 0 < d {
		h = j
		e = d
		goto b
	}
	if X == 0 {
		h = j
		e = d
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if a4 != 0 {
		h = j
		e = d
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	ab = b + 12
	a5 = m.G0
	v = a5 - 16
	m.G0 = v
	if g == 0 {
		goto i
	}
	m.StepsLeft = c - 1
	ac = Fn633(m, g, bY-base.I64_extend_i32_s(d)+7200, v+8)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		goto i
	}
	if ab == 0 {
		goto ap
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a6
ap:
	if b == 0 {
		goto i
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
i:
	m.G0 = v + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n == a7 {
		h = j
		e = d
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	O = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	a8 = base.B2i32(O-base.I64_extend_i32_s(n) < A)
	if O-base.I64_extend_i32_s(n) < A {
		goto aq
	}
	aB = A
ar:
	if O-base.I64_extend_i32_s(n) < A {
		goto as
	}
	ad = n
at:
	h = aB
	e = ad
	goto b
T:
	aA = bX
	goto U
V:
	aa = l
	goto W
aq:
	aB = j
	goto ar
as:
	ad = d
	goto at
Y:
	af = ae
	goto Z
aa:
	ag = af
	goto ab
ac:
	m.StepsLeft = c
	return
}
func Fn1036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bY, c, l, aH, aI, bZ, aJ, y, b0, b1, aK, b2, b3, z, b4 int32
	var b5, aL, b6, b7, t, b8, b9, aM, ca, cb, cc, p, A, cd, ce, aN int32
	var cf, cg, B, ch, ci, aO, cj, ck, cl, aP, aQ, aR, cm, cn, co, aS int32
	var aT, aU, cp, cq, aV, aW, cr, C, D, aX, cs, E, ct, aY, aZ, a0 int32
	var cu, F, a1, cv, cw, cx, u, a2, G, d, f, g, cy, cz, e, a3 int32
	var cA, H, I, a4, cB, J, cC, a5, a6, a7, cD, K, a8, cE, a9, ba int32
	var bb, L, N, O, cF, cG, bc, bd, be, P, cH, cI, cJ, cK, bf, cL int32
	var Q, bg, bh, R, S, T, cM, cN, bi, bj, bk, U, cO, V, v, bl int32
	var W, X, Y, cP, cQ, bm, bn, bo, Z, cR, q, cS, cT, cU, r, cV int32
	var cW, cX, cY, aa, cZ, c0, ab, bp, bq, ac, ad, ae, c1, c2, br, bs int32
	var bt, af, c3, c4, c5, w, x, bu, ag, ah, ai, c6, c7, bv, bw, bx int32
	var aj, c8, c9, by, bz, ak, al, am, da, db, bA, bB, bC, an, dc, s int32
	var dd, de, df, ao, bD, bE, ap, aq, ar, dg, dh, bF, bG, bH, as, di int32
	var dj, at, au, bI, dk, av, dl, bJ, bK, bL, dm, aw, bM, dn, do, dp int32
	var h, i, ax, ay, az, aA, aB, aC, aD, aE, aF, dq, bN, bO, aG, bP int32
	var dr, ds, dt, du, dv, dw, bQ, dx, dy, bR, j, n, bS, dz, bT, dA int32
	var o, bU, dB, bV, dC, bW, dD, bX, dE int32
	var dF int64
	k = 0
	bY = m.G0
	c = bY - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aH = -8
	if uint32(aH) < uint32(l+aH) {
		goto J
	}
	aI = 1
	m.StepsLeft = b - 1
	Fn3420(m, aI, 7)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aJ = 0
	aC = aI
	aD = k
	aE = aJ
	aF = aJ
l:
	m.StepsLeft = b - 1
	Fn3421(m, aC, aD, 0, aE, aF)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
c:
	m.G0 = c + 64
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if n == 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bS&64 != 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	bT = dz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto e
	}
	if bS&128 == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn7239(m, n)
	a = m.M
	b = m.StepsLeft
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if o == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bU&64 != 0 {
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	bV = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto f
	}
	if bU&128 == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn7239(m, o)
	a = m.M
	b = m.StepsLeft
f:
	if j == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bW&64 != 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = dD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto c
	}
	if bW&128 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn7239(m, j)
	a = m.M
	b = m.StepsLeft
	goto c
m:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dF = int64(*(*int32)(unsafe.Add(a, uint32(c)+60)))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	du = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	bQ = 1
	m.StepsLeft = b - 1
	dx = Fn1034(m, dr, ds, dF, dt, du, dv, dw, aG, bP&bQ, l2^bQ)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 0 {
		goto N
	}
	bR = 3
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bR
	if bO != 0 {
		goto c
	}
	j = aG
	goto g
h:
	bN = 0
	bO = 1
	aG = bN
	bP = bN
	goto m
J:
	y = l0 + 48
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if b0 != 6 {
		goto P
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b1
Q:
	if l == 1 {
		goto h
	}
	z = l0 + 64
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if b4 != 6 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b5
S:
	if uint32(l) < 3 {
		goto h
	}
	t = l0 + 80
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch b8 + -4 {
	case 0:
		goto T
	default:
	case 3:
		goto U
	}
	aM = 3
	m.StepsLeft = b - 1
	ca = Fn3446(m, t, c+60, aM)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto n
	}
	az = aM
	aA = 8
	aB = t
o:
	aC = 9
	aD = az
	aE = aA
	aF = aB
	goto l
a:
	m.StepsLeft = b
	return
i:
	az = ax
	aA = 4
	aB = ay
	goto o
P:
	aK = 1
	m.StepsLeft = b - 1
	b2 = Fn3453(m, y, c+56, aK)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		ax = aK
		ay = y
		goto i
	}
	goto Q
R:
	aL = 2
	m.StepsLeft = b - 1
	b6 = Fn3453(m, z, c+52, aL)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		ax = aL
		ay = z
		goto i
	}
	goto S
p:
	if l == 3 {
		goto d
	}
	A = l0 + 96
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cd != 6 {
		goto V
	}
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ce
W:
	if uint32(l) < 5 {
		goto d
	}
	B = l0 + 112
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ch != 6 {
		goto X
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ci
Y:
	if l == 5 {
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch cl + -2 {
	case 0:
		goto Z
	case 1:
		aP = 1
		goto q
	default:
	}
	aQ = 6
	aR = l0 + 128
	m.StepsLeft = b - 1
	cm = Fn3443(m, aR, c+43, aQ)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		aV = aQ
		aW = aR
		goto aa
	}
ab:
	if l != 7 {
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	switch co + -2 {
	case 0:
		goto ac
	case 1:
		aS = 1
		goto r
	default:
	}
	aT = 7
	aU = l0 + 144
	m.StepsLeft = b - 1
	cp = Fn3443(m, aU, c+42, aT)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto d
	}
	aV = aT
	aW = aU
aa:
	az = aV
	aA = 2
	aB = aW
	goto o
n:
	p = 0
	goto p
T:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cc
	goto n
U:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	p = b9
	goto p
d:
	if p == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(cr) < 4 {
		goto ad
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if D == C {
		F = C
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cs == 1 {
		a0 = aX
		goto t
	}
	m.StepsLeft = b - 1
	E = Fn4802(m, D)
	a = m.M
	b = m.StepsLeft
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch ct + -1 {
	case 0:
		a0 = E
		goto t
	case 1:
		goto ae
	default:
		F = C
	}
s:
	a1 = F
af:
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	m.StepsLeft = b - 1
	Fn5354(m, 8393771, c)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto c
V:
	aN = 4
	m.StepsLeft = b - 1
	cf = Fn3453(m, A, c+48, aN)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto W
	}
	aC = 9
	aD = aN
	aE = 4
	aF = A
	goto l
X:
	aO = 5
	m.StepsLeft = b - 1
	cj = Fn3453(m, B, c+44, aO)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		ax = aO
		ay = B
		goto i
	}
	goto Y
q:
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(aP)
	goto ab
Z:
	aP = 0
	goto q
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(aS)
	goto d
ac:
	aS = 0
	goto r
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	u = 0
	a2 = u
	G = cw
	d = cx
	f = u
	g = u
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		bO = u
		aG = f
		bP = g
		goto m
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if cy&4 == 0 {
		goto ah
	}
	e = a2
	a3 = d + 16
ai:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cA == 0 {
		h = f
		i = g
		goto b
	}
	if e != 0 {
		goto aj
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if I == H {
		K = H
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cB == 1 {
		a7 = a4
		goto v
	}
	m.StepsLeft = b - 1
	J = Fn4802(m, I)
	a = m.M
	b = m.StepsLeft
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch cC + -1 {
	case 0:
		a7 = J
		goto v
	case 1:
		goto ak
	default:
		K = H
	}
u:
	a8 = K
al:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a8
	m.StepsLeft = b - 1
	Fn5355(m, 8411298, c+16)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	j = f
	goto g
t:
	cu = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	F = cu + 16
	goto s
ae:
	aY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if aY != 0 {
		goto am
	}
	aZ = 8456567
an:
	a1 = aZ
	goto af
am:
	aZ = aY + 16
	goto an
ah:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = cz
	a3 = d + 24
	goto ai
b:
	a2 = e
	G = G + -1
	d = a3
	f = h
	g = i
	goto ag
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a9 != 7 {
		Q = a9
		goto w
	}
	ba = e + 16
	bb = 8423074
	if ba != bb {
		goto ao
	}
	P = 0
x:
	if P != 0 {
		goto ap
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cH != 4 {
		goto aq
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = cI
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bf
	h = f
	i = g
	goto b
v:
	cD = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	K = cD + 16
	goto u
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if a5 != 0 {
		goto as
	}
	a6 = 8456567
at:
	a8 = a6
	goto al
as:
	a6 = a5 + 16
	goto at
w:
	if Q != 4 {
		V = Q
		goto au
	}
	bg = e + 16
	bh = 8469532
	if bg != bh {
		goto av
	}
	U = 0
y:
	if U == 0 {
		goto aw
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = cO
au:
	if V != 6 {
		w = V
		goto j
	}
	v = e + 16
	bl = 8456565
	if v != bl {
		goto ax
	}
	Z = 0
z:
	if Z != 0 {
		goto ay
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cR != 6 {
		goto az
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cS&64 != 0 {
		ab = q
		goto A
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cT + 1
	ab = q
A:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ab
	h = f
	i = g
	goto b
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = cL
	goto w
ao:
	L = ba
	N = bb
	O = 7
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto aB
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bc = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[2]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[2]))))
	if bd == be {
		L = L + bc
		N = N + bc
		O = O + -1
		goto aA
	}
	P = bd - be
	goto x
aB:
	P = 0
	goto x
aq:
	m.StepsLeft = b - 1
	cJ = Fn5109(m, d, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bf = cJ
	goto ar
j:
	if w != 8 {
		ao = w
		goto k
	}
	x = e + 16
	bu = 8391525
	if x != bu {
		goto aC
	}
	aj = 0
B:
	if aj != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	c8 = Fn5140(m, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(c8)
	h = f
	i = g
	goto b
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bp != 6 {
		w = bp
		goto j
	}
	bq = 8482496
	if v != bq {
		goto aE
	}
	af = 0
C:
	if af != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	c3 = Fn5140(m, d)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(c3)
	h = f
	i = g
	goto b
az:
	m.StepsLeft = b - 1
	cZ = Fn5123(m, d)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ab = cZ
	goto A
aw:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cU != 6 {
		goto aG
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cV&64 != 0 {
		aa = r
		goto D
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cW + 1
	aa = r
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aa
	h = f
	i = g
	goto b
av:
	R = bg
	S = bh
	T = 4
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		goto aI
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bi = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[2]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[2]))))
	if bj == bk {
		R = R + bi
		S = S + bi
		T = T + -1
		goto aH
	}
	U = bj - bk
	goto y
aI:
	U = 0
	goto y
ax:
	W = v
	X = bl
	Y = 6
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		goto aK
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bm = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[2]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[2]))))
	if bn == bo {
		W = W + bm
		X = X + bm
		Y = Y + -1
		goto aJ
	}
	Z = bn - bo
	goto z
aK:
	Z = 0
	goto z
aG:
	m.StepsLeft = b - 1
	cX = Fn5123(m, d)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aa = cX
	goto D
aF:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = c5
	goto j
aE:
	ac = v
	ad = bq
	ae = 6
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto aM
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	br = 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[2]))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[2]))))
	if bs == bt {
		ac = ac + br
		ad = ad + br
		ae = ae + -1
		goto aL
	}
	af = bs - bt
	goto C
aM:
	af = 0
	goto C
aN:
	m.StepsLeft = b - 1
	do = Fn5123(m, d)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	h = do
	i = g
	goto b
k:
	if ao != 11 {
		goto E
	}
	bD = e + 16
	bE = 8506564
	if bD != bE {
		goto aO
	}
	as = 0
F:
	if as != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	di = Fn5140(m, d)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	h = f
	i = di
	goto b
aD:
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if by != 8 {
		ao = by
		goto k
	}
	bz = 8480436
	if x != bz {
		goto aP
	}
	an = 0
G:
	if an != 0 {
		goto aQ
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dc != 6 {
		goto aN
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dd&64 != 0 {
		h = s
		i = g
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = de + 1
	h = s
	i = g
	goto b
aC:
	ag = x
	ah = bu
	ai = 8
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		goto aS
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bv = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[2]))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[2]))))
	if bw == bx {
		ag = ag + bv
		ah = ah + bv
		ai = ai + -1
		goto aR
	}
	aj = bw - bx
	goto B
aS:
	aj = 0
	goto B
aQ:
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = df
	goto k
aP:
	ak = x
	al = bz
	am = 8
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 0 {
		goto aU
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bA = 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[2]))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[2]))))
	if bB == bC {
		ak = ak + bA
		al = al + bA
		am = am + -1
		goto aT
	}
	an = bB - bC
	goto G
aU:
	an = 0
	goto G
E:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if au == at {
		aw = at
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if dk == 1 {
		bL = bI
		goto I
	}
	m.StepsLeft = b - 1
	av = Fn4802(m, au)
	a = m.M
	b = m.StepsLeft
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	switch dl + -1 {
	case 0:
		bL = av
		goto I
	case 1:
		goto aV
	default:
		aw = at
	}
H:
	bM = aw
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + 16
	m.StepsLeft = b - 1
	Fn5355(m, 8499020, c+32)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	j = f
	goto g
aO:
	ap = bD
	aq = bE
	ar = 11
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 0 {
		goto aY
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bF = 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[2]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[2]))))
	if bG == bH {
		ap = ap + bF
		aq = aq + bF
		ar = ar + -1
		goto aX
	}
	as = bG - bH
	goto F
aY:
	as = 0
	goto F
I:
	dm = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	aw = dm + 16
	goto H
aV:
	bJ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bJ != 0 {
		goto aZ
	}
	bK = 8456567
a0:
	bM = bK
	goto aW
aZ:
	bK = bJ + 16
	goto a0
N:
	bR = 2
	goto O
K:
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto e
L:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto f
M:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1320(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var by, c, h, al, bz, bA, am, L, bB, e, bC, an, ao, bD, ap, aq int32
	var ar, bE, bF, bG, bH, as, v, bI, i, bJ, N, O, at, w, bK, au int32
	var av, bL, aw, ax, ay, bM, bN, bO, bP, az, x, bQ, bR, bS, bT, p int32
	var P, Q, R, aA, y, bU, aB, aC, bV, aD, aE, aF, bW, bX, bY, bZ int32
	var aG, z, b0, aH, b1, aI, b2, A, l, S, q, r, b3, aJ, aK, b4 int32
	var aL, aM, aN, b5, b6, b7, b8, aO, B, b9, T, ca, cb, cc, s, U int32
	var aP, aQ, cd, ce, d, C, V, cf, W, X, Y, aR, aS, aT, aU, aV int32
	var Z, cg, ch, aW, ci, cj, ck, aX, cl, cm, cn, aY, co, aa, cp, aZ int32
	var cq, a0, j, D, E, cr, a1, a2, cs, a3, a4, a5, ct, cu, cv, cw int32
	var a6, F, cx, cy, cz, cA, a7, cB, a8, cC, G, ab, cD, cE, cF, t int32
	var ac, a9, ba, cG, cH, bb, n, cI, cJ, cK, cL, bc, cM, cN, cO, cP int32
	var cQ, ad, cR, cS, bd, be, ae, f, H, cT, cU, cV, I, bf, bg, bh int32
	var bi, bj, cW, cX, cY, o, g, bk, bl, cZ, c0, af, ag, c1, bm, ah int32
	var bn, J, K, c2, bo, c3, c4, bp, ai, bq, aj, br, bs, c5, c6, c7 int32
	var c8, k, c9, u, bt, da, ak, db, bu, dc, bv, bw, dd, de, bx, df int32
	_, _ = cI, cZ
	by = m.G0
	c = by - 144
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto A
	}
	al = 1
	m.StepsLeft = b - 1
	Fn3420(m, al, -1)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	am = al
B:
	L = 0
	m.StepsLeft = b - 1
	Fn3421(m, am, h, L, L, L)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return
C:
	e = l0 + 48
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bC == 7 {
		goto D
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if an != 10 {
		ap = e
		aq = an
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	ap = ao + 8
	aq = bD
E:
	ar = aq & 255
	switch ar {
	case 0:
		as = 8464064
		goto o
	default:
	case 2:
		goto F
	case 3:
		goto G
	case 8:
		goto H
	}
	m.StepsLeft = b - 1
	bH = Fn3416(m, ar)
	a = m.M
	b = m.StepsLeft
	v = bH
g:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8457245, c+64)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
A:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bA&8 == 0 {
		goto C
	}
	am = 11
	goto B
a:
	m.StepsLeft = b
	return
D:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	switch bJ {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	j = l0 + 64
	D = 1
	E = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == D {
		goto L
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if cr == 7 {
		goto M
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a1 != 10 {
		a3 = j
		a4 = a1
		goto N
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	a3 = a2 + 8
	a4 = cs
N:
	a5 = a4 & 255
	switch a5 {
	case 0:
		a6 = 8464064
		goto p
	default:
	case 2:
		goto O
	case 3:
		goto P
	case 8:
		goto Q
	}
	m.StepsLeft = b - 1
	cw = Fn3416(m, a5)
	a = m.M
	b = m.StepsLeft
	F = cw
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn3432(m, D+1, 8457245, c)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
o:
	v = as
	goto g
G:
	as = 8477836
	goto o
F:
	v = 8481809
	goto g
H:
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	v = bG + 16
	goto g
J:
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	p = bS
	P = bT
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != 0 {
		goto S
	}
	Q = 1
	R = e
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == Q {
		goto U
	}
	aA = Q + 1
	y = R + 16
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(R+24))))
	if bU == 7 {
		Q = aA
		R = y
		goto T
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aB != 10 {
		aD = y
		aE = aB
		goto V
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	aE = bV
V:
	aF = aE & 255
	switch aF {
	case 0:
		aG = 8464064
		goto q
	default:
	case 2:
		goto W
	case 3:
		goto X
	case 8:
		goto Y
	}
	m.StepsLeft = b - 1
	bZ = Fn3416(m, aF)
	a = m.M
	b = m.StepsLeft
	z = bZ
i:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	m.StepsLeft = b - 1
	Fn3432(m, aA, 8457245, c+32)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
I:
	N = 1
	O = e
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == N {
		goto aa
	}
	at = N + 1
	w = O + 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(O+24))))
	if bK == 7 {
		N = at
		O = w
		goto Z
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if au != 10 {
		aw = w
		ax = au
		goto ab
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	aw = av + 8
	ax = bL
ab:
	ay = ax & 255
	switch ay {
	case 0:
		az = 8464064
		goto r
	default:
	case 2:
		goto ac
	case 3:
		goto ad
	case 8:
		goto ae
	}
	m.StepsLeft = b - 1
	bP = Fn3416(m, ay)
	a = m.M
	b = m.StepsLeft
	x = bP
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	m.StepsLeft = b - 1
	Fn3432(m, at, 8457245, c+16)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
r:
	x = az
	goto j
ad:
	az = 8477836
	goto r
ac:
	x = 8481809
	goto j
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	x = bO + 16
	goto j
s:
	S = 0
	q = 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == h {
		goto ag
	}
	r = e + q<<4
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if b3 == 7 {
		goto ah
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aJ != 10 {
		aL = r
		aM = aJ
		goto ai
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	aL = aK + 8
	aM = b4
ai:
	aN = aM & 255
	switch aN {
	case 0:
		aO = 8464064
		goto t
	default:
	case 2:
		goto aj
	case 3:
		goto ak
	case 8:
		goto al
	}
	m.StepsLeft = b - 1
	b8 = Fn3416(m, aN)
	a = m.M
	b = m.StepsLeft
	B = b8
k:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	m.StepsLeft = b - 1
	Fn3432(m, q+1, 8457245, c+48)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
am:
	m.StepsLeft = b - 1
	aI = Fn5123(m, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	A = aI
	l = aI
	goto s
an:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	A = b1
	l = 0
	goto s
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
S:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if aH == 6 {
		goto an
	}
	if aH != 0 {
		goto am
	}
	p = p + (bR<<1&8 ^ 24)
	P = P + -1
	goto R
q:
	z = aG
	goto i
X:
	aG = 8477836
	goto q
W:
	z = 8481809
	goto i
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(aD)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	z = bY + 16
	goto i
u:
	S = a0
	q = q + 1
	goto af
c:
	a0 = 1
	goto u
ag:
	if l == 0 {
		goto l
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cm&64 != 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	aY = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
l:
	if S == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
ah:
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(T)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+20))
	s = cb
	U = cc
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U != 0 {
		goto aq
	}
	a0 = 0
	goto u
t:
	B = aO
	goto k
ak:
	aO = 8477836
	goto t
aj:
	B = 8481809
	goto k
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	B = b7 + 16
	goto k
aq:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if aP == 6 {
		goto ar
	}
	if aP == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aQ = Fn5123(m, s)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = aQ
	C = aQ
as:
	if A == C {
		goto at
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if V != cf {
		goto v
	}
	W = 0
	if V == W {
		Z = W
		goto w
	}
	X = A + 16
	Y = C + 16
	aR = V
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aS != aT {
		goto av
	}
	aU = 1
	aV = aR + -1
	if aV != 0 {
		X = X + aU
		Y = Y + aU
		aR = aV
		goto au
	}
	Z = W
w:
	if Z != 0 {
		goto v
	}
at:
	if d == 0 {
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cg&64 != 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto c
d:
	s = s + (ca<<1&8 ^ 24)
	U = U + -1
	goto ap
ar:
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	d = 0
	C = ce
	goto as
v:
	if d == 0 {
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cj&64 != 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
av:
	Z = aS - aT
	goto w
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	if aZ&65280 == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq + 1
	goto b
L:
	if E != 0 {
		goto aw
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if a7&65280 == 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cB + 1
	goto b
M:
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+24))
	j = j + 16
	D = D + 1
	E = cz + E
	goto K
p:
	F = a6
	goto h
P:
	a6 = 8477836
	goto p
O:
	F = 8481809
	goto h
Q:
	ct = *(*int32)(unsafe.Add(a, uint32(a3)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	F = cv + 16
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	a8 = 0
	m.StepsLeft = b - 1
	Fn5199(m, c+100, E, a8, a8)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	G = 1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == h {
		goto ay
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+G<<4)))
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	t = cE
	ac = cF
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto aA
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if a9 == 6 {
		goto aB
	}
	if a9 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ba = Fn5123(m, t)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bb = ba
	n = ba
aC:
	m.StepsLeft = b - 1
	cI = Fn5225(m, c+100, bb, c+80)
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
	bc = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
e:
	t = t + (cD<<1&8 ^ 24)
	ac = ac + -1
	goto az
ay:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+24))
	m.StepsLeft = b - 1
	cP = Fn5201(m, cO)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cP
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bd = 0
	be = bd
	ae = cR
	f = cS
	H = bd
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto aE
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if cT&4 == 0 {
		goto aF
	}
	I = be
	bf = f + 16
	bg = H
	bh = H + 1
aG:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bi == 6 {
		goto aH
	}
	if bi == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bj = Fn5123(m, f)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	o = bj
	g = bj
aI:
	bk = c + 100
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bl != 0 {
		af = bl
		goto aJ
	}
	m.StepsLeft = b - 1
	cZ = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = c0
aJ:
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ag+(c1|af)<<2)))
	if bm == -1 {
		goto x
	}
	ah = ag + bm
	bn = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if bn == g {
		aj = ah
		goto y
	}
	J = ah
	K = bn
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if c2 != af {
		goto m
	}
	if K == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bo != c3 {
		goto m
	}
	m.StepsLeft = b - 1
	c4 = Fn7207(m, K+16, g+16, bo)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		aj = J
		goto y
	}
m:
	bp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bp == -1 {
		goto x
	}
	ai = ag + bp
	bq = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if bq != g {
		J = ai
		K = bq
		goto aK
	}
	aj = ai
y:
	br = aj
aL:
	if br != 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	c5 = Fn5228(m, bs, I, f)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	k = c5
aN:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if c9 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if da != 10 {
		goto z
	}
	if bt != 1 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+8))
	db = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if bu&65280 == 0 {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	bv = dc
	bw = ak
aO:
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
n:
	if o == 0 {
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dd&64 != 0 {
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	bx = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
f:
	be = I
	ae = ae + -1
	f = bf
	H = bh
	goto aD
aB:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = cH
	n = 0
	goto aC
aA:
	G = G + 1
	goto ax
aH:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	g = cY
	goto aI
aE:
	m.StepsLeft = b - 1
	Fn5251(m, c+100)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
aF:
	cU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	I = cU
	bf = f + 24
	bg = cV
	bh = H
	goto aG
x:
	br = 0
	goto aL
aM:
	m.StepsLeft = b - 1
	c7 = Fn5239(m, bs, bg, f)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	k = c7
	goto aN
z:
	bv = bt
	bw = u
	goto aO
}
func Fn1327(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ai, a3, a4, aj, F, a5, h, a6, n, a7, v, t, f, G, H int32
	var i, c, d, ak, al, a8, o, am, u, a9, ba, bb, bc, bd, be, an int32
	var ao, ap, aq, ar, as, at, k, au, av, I, J, aw, ax, ay, bf, bg int32
	var bh, bi, az, aA, bj, bk, e, K, aB, aC, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, aD, aE, aF, aG, aH, aI, aJ, l, bu, bv, j, bw, aK int32
	var aL, aM, bx, L, N, O, p, w, P, by, aN, Q, bz, x, aO, bA int32
	var aP, y, z, R, A, bB, aQ, bC, bD, bE, B, bF, bG, aR, aS, aT int32
	var q, S, T, C, bH, bI, bJ, U, bK, bL, aU, aV, bM, bN, r, bO int32
	var g, aW, bP, V, W, X, bQ, aX, bR, aY, bS, aZ, D, E, Y, Z int32
	var aa, bT, ab, bU, ac, bV, a0, bW, a1, a2, bX, bY, bZ, b0, b1, ad int32
	var ae, af, ag, ah int32
	var b2, b3, b4, b5, b6, b7, b8, b9 int64
	_, _ = be, bt
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto j
	}
	ai = 1
	m.StepsLeft = b - 1
	Fn3420(m, ai, -1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aj = ai
k:
	F = 0
	m.StepsLeft = b - 1
	Fn3421(m, aj, s, F, F, F)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	h = Fn5424(m, s, 4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn5424(m, s, 4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	v = 0
	t = l0 + 48
	f = 0
	G = v
	H = v
	i = v
	c = 4
	d = v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == i {
		goto n
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if ak != 10 {
		o = t
		am = ak
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	o = al + 8
	am = a8
o:
	switch am&255 + -4 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	}
	m.StepsLeft = b - 1
	Fn3432(m, i+1, 8474619, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if a4&8 == 0 {
		goto l
	}
	aj = 11
	goto k
a:
	m.StepsLeft = b
	return
e:
	t = t + 16
	f = ad
	G = ae
	H = af
	i = i + 1
	c = ag
	d = ah
	goto m
r:
	if e != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
n:
	az = 1
	if uint32(az) < uint32(d) {
		goto t
	}
	aA = az
u:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	e = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	K = h + 4
	aB = aA
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = aB + -1
	if aC == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	if bn == e {
		K = K + 4
		aB = aC
		goto v
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8403272, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto d
p:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = J & -9
	if 6 < uint32(aw) {
		goto w
	}
	if int32(1)<<(uint(aw)%32)&103 != 0 {
		goto x
	}
	if H != 1 {
		goto y
	}
	ax = 3
	if J == ax {
		goto z
	}
	ay = 4
A:
	ad = f
	ae = G
	af = 0
	ag = ay
	ah = d
	goto e
q:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a9) < 2 {
		goto g
	}
	m.StepsLeft = b - 1
	ba = Fn5221(m, u)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bc&64 != 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bd + -1
g:
	if i == 0 {
		au = f
		av = c
		goto B
	}
	be = base.B2i32(c != 4)
	switch f&-9 + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	case 4:
		goto E
	case 5:
		goto F
	}
	if c != 4 {
		goto G
	}
	at = 370
H:
	k = at
b:
	*(*int32)(unsafe.Add(a, uint32(n+d<<2+-4))) = k
	au = 0
	av = 4
B:
	*(*int32)(unsafe.Add(a, uint32(h+d<<2))) = o
	I = 1
	ad = au
	ae = I
	af = I
	ag = av
	ah = d + I
	goto e
E:
	if c != 4 {
		goto I
	}
	as = 368
J:
	k = as
	goto b
F:
	if f&8 == 0 {
		goto K
	}
	if c != 4 {
		goto L
	}
	aq = 364
M:
	k = aq
	goto b
D:
	if f&8 == 0 {
		goto N
	}
	if c != 4 {
		goto O
	}
	ao = 360
P:
	k = ao
	goto b
C:
	if c != 4 {
		goto Q
	}
	an = 358
R:
	k = an
	goto b
Q:
	an = 357
	goto R
N:
	if c != 4 {
		goto S
	}
	ap = 362
T:
	k = ap
	goto b
O:
	ao = 359
	goto P
S:
	ap = 361
	goto T
K:
	if c != 4 {
		goto U
	}
	ar = 366
V:
	k = ar
	goto b
L:
	aq = 363
	goto M
U:
	ar = 365
	goto V
I:
	as = 367
	goto J
G:
	at = 369
	goto H
w:
	m.StepsLeft = b - 1
	Fn3433(m, i+1, 8474593, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto d
x:
	if G == 1 {
		ad = J
		ae = 0
		af = H
		ag = c
		ah = d
		goto e
	}
	m.StepsLeft = b - 1
	Fn3432(m, i+1, 8508024, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto d
y:
	m.StepsLeft = b - 1
	Fn3432(m, i+1, 8508024, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto d
z:
	ay = ax
	goto A
t:
	aA = d
	goto u
s:
	bt = base.B2i32(c != 4)
	switch f&-9 + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	case 4:
		goto Y
	case 5:
		goto Z
	}
	if c != 4 {
		goto aa
	}
	aJ = 370
ab:
	l = aJ
c:
	*(*int32)(unsafe.Add(a, uint32(n+d<<2+-4))) = l
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	m.StepsLeft = b - 1
	j = Fn5419(m, e, 4, bu)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aK = 24
	aL = d*aK + aK
	m.StepsLeft = b - 1
	aM = Fn5419(m, e, aL, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	L = e
	N = j
	O = aM
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != 0 {
		goto ad
	}
	p = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != d {
		goto af
	}
	w = 0
	P = j
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == w {
		goto ah
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	aN = by + d*24
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 0
	w = w + 1
	P = P + 4
	goto ag
Y:
	if c != 4 {
		goto ai
	}
	aI = 368
aj:
	l = aI
	goto c
Z:
	if f&8 == 0 {
		goto ak
	}
	if c != 4 {
		goto al
	}
	aG = 364
am:
	l = aG
	goto c
X:
	if f&8 == 0 {
		goto an
	}
	if c != 4 {
		goto ao
	}
	aE = 360
ap:
	l = aE
	goto c
W:
	if c != 4 {
		goto aq
	}
	aD = 358
ar:
	l = aD
	goto c
aq:
	aD = 357
	goto ar
an:
	if c != 4 {
		goto as
	}
	aF = 362
at:
	l = aF
	goto c
ao:
	aE = 359
	goto ap
as:
	aF = 361
	goto at
ak:
	if c != 4 {
		goto au
	}
	aH = 366
av:
	l = aH
	goto c
al:
	aG = 363
	goto am
au:
	aH = 365
	goto av
ai:
	aI = 367
	goto aj
aa:
	aJ = 369
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	L = L + -1
	N = N + 4
	O = O + aL
	goto ac
ah:
	m.StepsLeft = b - 1
	Fn130(m, j, e, 4, 377, 378)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	if bN != 0 {
		goto h
	}
	r = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == d {
		goto ax
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h+r<<2)))
	g = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aW
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bP&4 == aW {
		goto ay
	}
	V = e
	W = 8
	X = j
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	aX = bQ + r*24
	b6 = *(*int64)(unsafe.Add(a, uint32(aX)))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = bR + W
	bS = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bS
	*(*int64)(unsafe.Add(a, uint32(aY+-8))) = b6
	V = V + -1
	W = W + 16
	X = X + 4
	goto az
af:
	Q = h + p<<2
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if bA&4 == 0 {
		goto aA
	}
	aP = 0
	y = aO
	z = aP
	R = x
	A = aP
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if uint32(bB) <= uint32(z) {
		goto i
	}
	aQ = y + 8
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bC == 0 {
		aR = R
		aS = A
		goto aC
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b2 = *(*int64)(unsafe.Add(a, uint32(y)))
	bE = *(*int32)(unsafe.Add(a, uint32(j+A<<2)))
	B = bE + p*24
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(B))) = b2
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aR = bG
	aS = A + 1
aC:
	y = y + 16
	z = z + 1
	R = aR
	A = aS
	goto aB
i:
	p = p + 1
	goto ae
aA:
	aT = 0
	q = aO
	S = aT
	T = x
	C = aT
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if uint32(bH) <= uint32(S) {
		goto i
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if bI == 0 {
		aU = T
		aV = C
		goto aE
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j+C<<2)))
	U = bJ + p*24
	b3 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(U))) = b5
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aU = bL
	aV = C + 1
aE:
	q = q + 24
	S = S + 1
	T = aU
	C = aV
	goto aD
h:
	m.StepsLeft = b - 1
	Fn5416(m, aM)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = bv
	m.StepsLeft = b
	return
ax:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto h
f:
	r = r + 1
	goto aw
ay:
	aZ = 0
	D = aZ
	E = aZ
	Y = e
	Z = j
	aa = 1
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		goto aG
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = bT + D
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	ac = bU + r*24
	b7 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = b9
	bV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = bV + D
	bW = *(*int32)(unsafe.Add(a, uint32(a0+20)))
	if bW == 0 {
		goto aH
	}
	a1 = E
	a2 = 0
aI:
	D = D + 24
	E = a1
	Y = Y + -1
	Z = Z + 4
	aa = a2
	goto aF
aG:
	if aa&1 == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn5211(m, g)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto f
aH:
	*(*int32)(unsafe.Add(a, uint32(a0+16))) = E
	a1 = E + 1
	a2 = aa
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5208(m, g)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn1474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, eH, cs, bI, U, eI, ct, cu, cv, cw, d, J, x, cx, eJ, ao int32
	var cy, cz, ap, eK, aq, cA, cB, ar, eL, as, cC, cD, cE, at, eM, cF int32
	var y, f, g, eN, ba, bJ, eO, cG, cH, cI, bK, bL, bb, V, W, bc int32
	var cJ, eP, cK, cL, cM, eQ, h, K, z, cN, eR, au, cO, cP, av, eS int32
	var aw, cQ, cR, ax, eT, ay, cS, cT, cU, az, eU, cV, A, i, j, eV int32
	var bd, bM, eW, cW, cX, cY, bN, bO, be, X, Y, bf, cZ, eX, c0, Z int32
	var eY, bP, bQ, bR, c1, c2, c3, c4, c5, bS, eZ, aA, bg, bT, bh, e0 int32
	var c6, L, aB, e1, e2, e3, e4, c7, bi, bU, bj, e5, c8, bk, c9, da int32
	var db, bl, aC, dc, e, aa, N, B, dd, e6, aD, de, df, aE, e7, aF int32
	var dg, dh, aG, e8, aH, di, dj, dk, aI, e9, dl, C, k, l, fa, bm int32
	var bV, fb, dm, dn, do, bW, bX, bn, ab, ac, bo, dp, fc, dq, dr, ds int32
	var fd, n, O, D, dt, fe, aJ, du, dv, aK, ff, aL, dw, dx, aM, fg int32
	var aN, dy, dz, dA, aO, fh, dB, E, o, p, fi, bp, bY, fj, dC, dD int32
	var dE, bZ, b0, bq, ad, ae, br, dF, fk, dG, af, fl, b1, b2, b3, dH int32
	var dI, dJ, dK, dL, b4, fm, aP, bs, b5, bt, fn, dM, P, aQ, fo, fp int32
	var fq, fr, dN, bu, dO, aR, fs, dP, dQ, ft, b6, bv, fu, dR, bw, fv int32
	var bx, v, by, b7, dS, Q, dT, b8, c, ag, R, F, dU, fw, aS, dV int32
	var dW, aT, fx, aU, dX, dY, aV, fy, aW, dZ, d0, d1, aX, fz, d2, G int32
	var q, r, fA, bz, b9, fB, d3, d4, d5, ca, cb, bA, ah, ai, bB, d6 int32
	var fC, d7, d8, d9, fD, s, S, H, ea, fE, aY, eb, ec, aZ, fF, a0 int32
	var ed, ee, a1, fG, a2, ef, eg, eh, a3, fH, ei, I, t, u, fI, bC int32
	var cc, fJ, ej, ek, el, cd, ce, bD, aj, ak, bE, em, fK, en, al, fL int32
	var cf, cg, ch, eo, ep, eq, er, es, ci, fM, a4, bF, cj, bG, fN, et int32
	var T, a5, fO, fP, fQ, fR, eu, bH, ck, cl, ev, cm, cn, fS, a6, fT int32
	var fU, a7, fV, fW, am, fX, ew, ex, fY, fZ, co, cp, cq, ey, ez, eA int32
	var eB, eC, cr, a8, f0, eD, eE, f1, a9, f2, eF, eG, f3, an int32
	if uint32(l1) <= uint32(l3) {
		goto aa
	}
	if l5 != l3 {
		goto ab
	}
	m.StepsLeft = a - 1
	w = Fn5415(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = l1
	cs = 0
	*(*int32)(unsafe.Add(b, uint32(w)+8)) = cs
	*(*int64)(unsafe.Add(b, uint32(w))) = 94489280513
	bI = w + 16
	if l1 == cs {
		goto ac
	}
	base.MemoryCopy(m, bI, l0, l1)
ac:
	U = bI + l1
	eI = 0
	*(*uint8)(unsafe.Add(b, uint32(U))) = uint8(eI)
	ct = l3 + -2
	cu = 1
	cv = l3 + -1
	cw = U - l3
	d = bI
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l3 {
	case 0:
		bi = d
		goto q
	case 1:
		goto ae
	default:
	}
	cM = U - d
	if uint32(cM) < uint32(l3) {
		an = w
		goto h
	}
	if uint32(l3) < 9 {
		goto af
	}
	if 1023 < uint32(cM) {
		goto ag
	}
af:
	eQ = int32(*(*uint8)(unsafe.Add(b, uint32(l2+cv))))
	h = d
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(cw) < uint32(h) {
		an = w
		goto h
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	z = cw + cu - h
	cN = 0
	if h&3 == cN {
		goto C
	}
	if z == 0 {
		goto C
	}
	eR = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if eR != K&255 {
		goto ai
	}
	X = h
	Y = z
i:
	bf = X
	cZ = Y
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	if eX != K&255 {
		goto ak
	}
	Z = bf
al:
	if Z == 0 {
		an = w
		goto h
	}
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(Z+cv))))
	if eQ&255 != eY {
		goto am
	}
	bP = 0
	if ct == bP {
		bS = bP
		goto D
	}
	bQ = l2 + cu
	bR = Z + 1
	c1 = ct
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(bR))))
	if c2 != c3 {
		goto ao
	}
	c4 = 1
	c5 = c1 + -1
	if c5 != 0 {
		bQ = bQ + c4
		bR = bR + c4
		c1 = c5
		goto an
	}
	bS = bP
D:
	if bS == 0 {
		bU = Z
		goto E
	}
am:
	h = Z + 1
	goto ah
h:
	m.StepsLeft = a
	return an
aa:
	if uint32(l1) < uint32(l3) {
		goto ap
	}
	co = 0
	if l1 == co {
		cr = co
		goto F
	}
	cp = l0
	cq = l2
	ey = l1
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if ez != eA {
		goto ar
	}
	eB = 1
	eC = ey + -1
	if eC != 0 {
		cp = cp + eB
		cq = cq + eB
		ey = eC
		goto aq
	}
	cr = co
F:
	if cr == 0 {
		goto as
	}
ap:
	m.StepsLeft = a - 1
	a8 = Fn5415(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a8)+12)) = l1
	eD = 0
	*(*int32)(unsafe.Add(b, uint32(a8)+8)) = eD
	*(*int64)(unsafe.Add(b, uint32(a8))) = 94489280513
	eE = a8 + 16
	if l1 == eD {
		goto at
	}
	base.MemoryCopy(m, eE, l0, l1)
at:
	f1 = 0
	*(*uint8)(unsafe.Add(b, uint32(eE+l1))) = uint8(f1)
	m.StepsLeft = a
	return a8
ab:
	if uint32(l3) <= uint32(l5) {
		goto au
	}
	m.StepsLeft = a - 1
	bj = Fn5415(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(bj)+12)) = l1
	c8 = 0
	*(*int32)(unsafe.Add(b, uint32(bj)+8)) = c8
	*(*int64)(unsafe.Add(b, uint32(bj))) = 94489280513
	bx = l3 + -2
	v = bj
	by = l3 + -1
	b7 = c8 - l3
G:
	dS = 1
	Q = l0 + l1
	dT = Q + b7
	b8 = v + 16
	c = l0
	ag = b8
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l3 {
	case 0:
		bH = c
		goto r
	case 1:
		goto aw
	default:
	}
	d9 = Q - c
	if uint32(d9) < uint32(l3) {
		goto o
	}
	if uint32(l3) < 9 {
		goto ax
	}
	if 1023 < uint32(d9) {
		goto ay
	}
ax:
	fD = int32(*(*uint8)(unsafe.Add(b, uint32(l2+by))))
	s = c
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(dT) < uint32(s) {
		goto o
	}
	S = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	H = dT + dS - s
	ea = 0
	if s&3 == ea {
		goto H
	}
	if H == 0 {
		goto H
	}
	fE = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if fE != S&255 {
		goto aA
	}
	aj = s
	ak = H
j:
	bE = aj
	em = ak
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fK = int32(*(*uint8)(unsafe.Add(b, uint32(bE))))
	if fK != S&255 {
		goto aC
	}
	al = bE
aD:
	if al == 0 {
		goto o
	}
	fL = int32(*(*uint8)(unsafe.Add(b, uint32(al+by))))
	if fD&255 != fL {
		goto aE
	}
	cf = 0
	if bx == cf {
		ci = cf
		goto I
	}
	cg = l2 + dS
	ch = al + 1
	eo = bx
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ep = int32(*(*uint8)(unsafe.Add(b, uint32(cg))))
	eq = int32(*(*uint8)(unsafe.Add(b, uint32(ch))))
	if ep != eq {
		goto aG
	}
	er = 1
	es = eo + -1
	if es != 0 {
		cg = cg + er
		ch = ch + er
		eo = es
		goto aF
	}
	ci = cf
I:
	if ci == 0 {
		ck = al
		goto J
	}
aE:
	s = al + 1
	goto az
a:
	m.StepsLeft = a
	return 0
E:
	if l3 == 0 {
		goto aH
	}
	base.MemoryCopy(m, bU, l4, l3)
aH:
	d = bU + l3
	goto ad
q:
	if bi == 0 {
		an = w
		goto h
	}
	bU = bi
	goto E
ae:
	J = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	x = U - d
	cx = 0
	if d&3 == cx {
		goto K
	}
	if x == 0 {
		goto K
	}
	eJ = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if eJ != J&255 {
		goto aI
	}
	V = d
	W = x
k:
	bc = V
	cJ = W
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if eP != J&255 {
		goto aK
	}
	cL = bc
aL:
	bi = cL
	goto q
s:
	cL = 0
	goto aL
b:
	if y == 0 {
		goto s
	}
	eN = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if eN == J&255 {
		bL = f
		bb = g
		goto L
	}
	if uint32(g) < 4 {
		bL = f
		bb = g
		goto L
	}
	ba = f
	bJ = g
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eO = *(*int32)(unsafe.Add(b, uint32(ba)))
	cG = eO ^ J&255*16843009
	cH = -2139062144
	if (16843008-cG|cG)&cH != cH {
		V = ba
		W = bJ
		goto k
	}
	cI = ba + 4
	bK = bJ + -4
	if 3 < uint32(bK) {
		ba = cI
		bJ = bK
		goto aM
	}
	bL = cI
	bb = bK
L:
	if bb == 0 {
		goto s
	}
	V = bL
	W = bb
	goto k
K:
	y = base.B2i32(x != cx)
	f = d
	g = x
	goto b
aI:
	ao = x + -1
	cy = 0
	cz = base.B2i32(ao != cy)
	ap = d + 1
	if ap&3 == cy {
		y = cz
		f = ap
		g = ao
		goto b
	}
	if ao == 0 {
		y = cz
		f = ap
		g = ao
		goto b
	}
	eK = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if eK == J&255 {
		V = ap
		W = ao
		goto k
	}
	aq = x + -2
	cA = 0
	cB = base.B2i32(aq != cA)
	ar = d + 2
	if ar&3 == cA {
		y = cB
		f = ar
		g = aq
		goto b
	}
	if aq == 0 {
		y = cB
		f = ar
		g = aq
		goto b
	}
	eL = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if eL == J&255 {
		V = ar
		W = aq
		goto k
	}
	as = x + -3
	cC = 0
	cD = base.B2i32(as != cC)
	cE = 3
	at = d + cE
	if at&cE == cC {
		y = cD
		f = at
		g = as
		goto b
	}
	if as == 0 {
		y = cD
		f = at
		g = as
		goto b
	}
	eM = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if eM == J&255 {
		V = at
		W = as
		goto k
	}
	cF = x + -4
	y = base.B2i32(cF != 0)
	f = d + 4
	g = cF
	goto b
aK:
	cK = cJ + -1
	if cK != 0 {
		bc = bc + 1
		cJ = cK
		goto aJ
	}
	goto s
ag:
	eZ = m.G0
	aA = eZ - 1024
	m.G0 = aA
	if uint32(U-d) <= uint32(l3+-1) {
		goto t
	}
	bg = 0
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bg != 1024 {
		goto aO
	}
	bT = l2
	bh = l3
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bh == 0 {
		goto aQ
	}
	e0 = int32(*(*uint8)(unsafe.Add(b, uint32(bT))))
	*(*int32)(unsafe.Add(b, uint32(aA+e0<<2))) = bh
	bT = bT + 1
	bh = bh + -1
	goto aP
u:
	Z = 0
	goto al
c:
	if A == 0 {
		goto u
	}
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if eV == K&255 {
		bO = i
		be = j
		goto M
	}
	if uint32(j) < 4 {
		bO = i
		be = j
		goto M
	}
	bd = i
	bM = j
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eW = *(*int32)(unsafe.Add(b, uint32(bd)))
	cW = eW ^ K&255*16843009
	cX = -2139062144
	if (16843008-cW|cW)&cX != cX {
		X = bd
		Y = bM
		goto i
	}
	cY = bd + 4
	bN = bM + -4
	if 3 < uint32(bN) {
		bd = cY
		bM = bN
		goto aR
	}
	bO = cY
	be = bN
M:
	if be == 0 {
		goto u
	}
	X = bO
	Y = be
	goto i
C:
	A = base.B2i32(z != cN)
	i = h
	j = z
	goto c
ai:
	au = z + -1
	cO = 0
	cP = base.B2i32(au != cO)
	av = h + 1
	if av&3 == cO {
		A = cP
		i = av
		j = au
		goto c
	}
	if au == 0 {
		A = cP
		i = av
		j = au
		goto c
	}
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if eS == K&255 {
		X = av
		Y = au
		goto i
	}
	aw = z + -2
	cQ = 0
	cR = base.B2i32(aw != cQ)
	ax = h + 2
	if ax&3 == cQ {
		A = cR
		i = ax
		j = aw
		goto c
	}
	if aw == 0 {
		A = cR
		i = ax
		j = aw
		goto c
	}
	eT = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if eT == K&255 {
		X = ax
		Y = aw
		goto i
	}
	ay = z + -3
	cS = 0
	cT = base.B2i32(ay != cS)
	cU = 3
	az = h + cU
	if az&cU == cS {
		A = cT
		i = az
		j = ay
		goto c
	}
	if ay == 0 {
		A = cT
		i = az
		j = ay
		goto c
	}
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if eU == K&255 {
		X = az
		Y = ay
		goto i
	}
	cV = z + -4
	A = base.B2i32(cV != 0)
	i = h + 4
	j = cV
	goto c
ak:
	c0 = cZ + -1
	if c0 != 0 {
		bf = bf + 1
		cZ = c0
		goto aj
	}
	goto u
ao:
	bS = c2 - c3
	goto D
aS:
	bi = c7
	goto q
N:
	m.G0 = aA + 1024
	goto aS
t:
	c7 = 0
	goto N
aO:
	*(*int32)(unsafe.Add(b, uint32(aA+bg))) = l3 + 1
	bg = bg + 4
	goto aN
aQ:
	c6 = U - l3
	L = d
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c6) < uint32(L) {
		goto t
	}
	aB = 0
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l3 == aB {
		c7 = L
		goto N
	}
	e1 = int32(*(*uint8)(unsafe.Add(b, uint32(l2+aB))))
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(L+aB))))
	if e1 == e2 {
		aB = aB + 1
		goto aU
	}
	if L == c6 {
		goto t
	}
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(L+l3))))
	e4 = *(*int32)(unsafe.Add(b, uint32(aA+e3<<2)))
	L = L + e4
	goto aT
au:
	bk = l3 + -2
	c9 = 1
	da = 0
	db = da - l3
	bl = l3 + -1
	aC = l0 + l1
	dc = aC - l3
	e = l0
	aa = da
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l3 {
	case 0:
		bu = e
		goto v
	case 1:
		goto aW
	default:
	}
	ds = aC - e
	if uint32(ds) < uint32(l3) {
		goto p
	}
	if uint32(l3) < 9 {
		goto aX
	}
	if 1023 < uint32(ds) {
		goto aY
	}
aX:
	fd = int32(*(*uint8)(unsafe.Add(b, uint32(l2+bl))))
	n = e
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(dc) < uint32(n) {
		goto p
	}
	O = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	D = dc + c9 - n
	dt = 0
	if n&3 == dt {
		goto O
	}
	if D == 0 {
		goto O
	}
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if fe != O&255 {
		goto a0
	}
	ad = n
	ae = D
l:
	br = ad
	dF = ae
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	if fk != O&255 {
		goto a2
	}
	af = br
a3:
	if af == 0 {
		goto p
	}
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(af+bl))))
	if fd&255 != fl {
		goto a4
	}
	b1 = 0
	if bk == b1 {
		b4 = b1
		goto P
	}
	b2 = l2 + c9
	b3 = af + 1
	dH = bk
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dI = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	dJ = int32(*(*uint8)(unsafe.Add(b, uint32(b3))))
	if dI != dJ {
		goto a6
	}
	dK = 1
	dL = dH + -1
	if dL != 0 {
		b2 = b2 + dK
		b3 = b3 + dK
		dH = dL
		goto a5
	}
	b4 = b1
P:
	if b4 == 0 {
		dO = af
		goto Q
	}
a4:
	n = af + 1
	goto aZ
p:
	if aa != 0 {
		goto a7
	}
	m.StepsLeft = a - 1
	aR = Fn5415(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(aR)+12)) = l1
	dP = 0
	*(*int32)(unsafe.Add(b, uint32(aR)+8)) = dP
	*(*int64)(unsafe.Add(b, uint32(aR))) = 94489280513
	dQ = aR + 16
	if l1 == dP {
		goto a8
	}
	base.MemoryCopy(m, dQ, l0, l1)
a8:
	ft = 0
	*(*uint8)(unsafe.Add(b, uint32(dQ+l1))) = uint8(ft)
	m.StepsLeft = a
	return aR
Q:
	e = dO + l3
	aa = aa + 1
	goto aV
v:
	if bu == 0 {
		goto p
	}
	dO = bu
	goto Q
aW:
	N = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	B = aC - e
	dd = 0
	if e&3 == dd {
		goto R
	}
	if B == 0 {
		goto R
	}
	e6 = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if e6 != N&255 {
		goto a9
	}
	ab = e
	ac = B
m:
	bo = ab
	dp = ac
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fc = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	if fc != N&255 {
		goto bb
	}
	dr = bo
bc:
	bu = dr
	goto v
w:
	dr = 0
	goto bc
d:
	if C == 0 {
		goto w
	}
	fa = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if fa == N&255 {
		bX = k
		bn = l
		goto S
	}
	if uint32(l) < 4 {
		bX = k
		bn = l
		goto S
	}
	bm = k
	bV = l
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fb = *(*int32)(unsafe.Add(b, uint32(bm)))
	dm = fb ^ N&255*16843009
	dn = -2139062144
	if (16843008-dm|dm)&dn != dn {
		ab = bm
		ac = bV
		goto m
	}
	do = bm + 4
	bW = bV + -4
	if 3 < uint32(bW) {
		bm = do
		bV = bW
		goto bd
	}
	bX = do
	bn = bW
S:
	if bn == 0 {
		goto w
	}
	ab = bX
	ac = bn
	goto m
R:
	C = base.B2i32(B != dd)
	k = e
	l = B
	goto d
a9:
	aD = B + -1
	de = 0
	df = base.B2i32(aD != de)
	aE = e + 1
	if aE&3 == de {
		C = df
		k = aE
		l = aD
		goto d
	}
	if aD == 0 {
		C = df
		k = aE
		l = aD
		goto d
	}
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if e7 == N&255 {
		ab = aE
		ac = aD
		goto m
	}
	aF = B + -2
	dg = 0
	dh = base.B2i32(aF != dg)
	aG = e + 2
	if aG&3 == dg {
		C = dh
		k = aG
		l = aF
		goto d
	}
	if aF == 0 {
		C = dh
		k = aG
		l = aF
		goto d
	}
	e8 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if e8 == N&255 {
		ab = aG
		ac = aF
		goto m
	}
	aH = B + -3
	di = 0
	dj = base.B2i32(aH != di)
	dk = 3
	aI = e + dk
	if aI&dk == di {
		C = dj
		k = aI
		l = aH
		goto d
	}
	if aH == 0 {
		C = dj
		k = aI
		l = aH
		goto d
	}
	e9 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if e9 == N&255 {
		ab = aI
		ac = aH
		goto m
	}
	dl = B + -4
	C = base.B2i32(dl != 0)
	k = e + 4
	l = dl
	goto d
bb:
	dq = dp + -1
	if dq != 0 {
		bo = bo + 1
		dp = dq
		goto ba
	}
	goto w
aY:
	fm = m.G0
	aP = fm - 1024
	m.G0 = aP
	if uint32(aC-e) <= uint32(l3+-1) {
		goto x
	}
	bs = 0
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bs != 1024 {
		goto bf
	}
	b5 = l2
	bt = l3
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bt == 0 {
		goto bh
	}
	fn = int32(*(*uint8)(unsafe.Add(b, uint32(b5))))
	*(*int32)(unsafe.Add(b, uint32(aP+fn<<2))) = bt
	b5 = b5 + 1
	bt = bt + -1
	goto bg
y:
	af = 0
	goto a3
e:
	if E == 0 {
		goto y
	}
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if fi == O&255 {
		b0 = o
		bq = p
		goto T
	}
	if uint32(p) < 4 {
		b0 = o
		bq = p
		goto T
	}
	bp = o
	bY = p
bi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fj = *(*int32)(unsafe.Add(b, uint32(bp)))
	dC = fj ^ O&255*16843009
	dD = -2139062144
	if (16843008-dC|dC)&dD != dD {
		ad = bp
		ae = bY
		goto l
	}
	dE = bp + 4
	bZ = bY + -4
	if 3 < uint32(bZ) {
		bp = dE
		bY = bZ
		goto bi
	}
	b0 = dE
	bq = bZ
T:
	if bq == 0 {
		goto y
	}
	ad = b0
	ae = bq
	goto l
O:
	E = base.B2i32(D != dt)
	o = n
	p = D
	goto e
a0:
	aJ = D + -1
	du = 0
	dv = base.B2i32(aJ != du)
	aK = n + 1
	if aK&3 == du {
		E = dv
		o = aK
		p = aJ
		goto e
	}
	if aJ == 0 {
		E = dv
		o = aK
		p = aJ
		goto e
	}
	ff = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if ff == O&255 {
		ad = aK
		ae = aJ
		goto l
	}
	aL = D + -2
	dw = 0
	dx = base.B2i32(aL != dw)
	aM = n + 2
	if aM&3 == dw {
		E = dx
		o = aM
		p = aL
		goto e
	}
	if aL == 0 {
		E = dx
		o = aM
		p = aL
		goto e
	}
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if fg == O&255 {
		ad = aM
		ae = aL
		goto l
	}
	aN = D + -3
	dy = 0
	dz = base.B2i32(aN != dy)
	dA = 3
	aO = n + dA
	if aO&dA == dy {
		E = dz
		o = aO
		p = aN
		goto e
	}
	if aN == 0 {
		E = dz
		o = aO
		p = aN
		goto e
	}
	fh = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	if fh == O&255 {
		ad = aO
		ae = aN
		goto l
	}
	dB = D + -4
	E = base.B2i32(dB != 0)
	o = n + 4
	p = dB
	goto e
a2:
	dG = dF + -1
	if dG != 0 {
		br = br + 1
		dF = dG
		goto a1
	}
	goto y
a6:
	b4 = dI - dJ
	goto P
bj:
	bu = dN
	goto v
U:
	m.G0 = aP + 1024
	goto bj
x:
	dN = 0
	goto U
bf:
	*(*int32)(unsafe.Add(b, uint32(aP+bs))) = l3 + 1
	bs = bs + 4
	goto be
bh:
	dM = aC - l3
	P = e
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(dM) < uint32(P) {
		goto x
	}
	aQ = 0
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l3 == aQ {
		dN = P
		goto U
	}
	fo = int32(*(*uint8)(unsafe.Add(b, uint32(l2+aQ))))
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(P+aQ))))
	if fo == fp {
		aQ = aQ + 1
		goto bl
	}
	if P == dM {
		goto x
	}
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(P+l3))))
	fr = *(*int32)(unsafe.Add(b, uint32(aP+fq<<2)))
	P = P + fr
	goto bk
a7:
	b6 = l5 - l3
	if uint32(l5) <= uint32(l3) {
		goto bm
	}
	m.StepsLeft = a - 1
	bv = Fn5419(m, aa, b6, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(bv)+12)) = aa*b6 + l1
	*(*int32)(unsafe.Add(b, uint32(bv)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(bv))) = 94489280513
	bx = bk
	v = bv
	by = bl
	b7 = db
	goto G
bm:
	dR = aa*b6 + l1
	m.StepsLeft = a - 1
	bw = Fn5415(m, dR&-8+24)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(bw)+12)) = dR
	*(*int32)(unsafe.Add(b, uint32(bw)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(bw))) = 94489280513
	bx = bk
	v = bw
	by = bl
	b7 = db
	goto G
o:
	if uint32(Q) <= uint32(c) {
		cn = ag
		goto bn
	}
	cm = Q - c
	if cm == 0 {
		goto bo
	}
	base.MemoryCopy(m, ag, c, cm)
bo:
	cn = ag + cm
bn:
	fS = 0
	*(*uint8)(unsafe.Add(b, uint32(cn))) = uint8(fS)
	a6 = cn - b8
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(v)+4)))
	if fT&64 != 0 {
		goto V
	}
	fU = *(*int32)(unsafe.Add(b, uint32(v)))
	if fU != 1 {
		goto V
	}
	m.StepsLeft = a - 1
	a7 = Fn5417(m, v, a6&-8+24)
	b = m.M
	a = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a7)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(a7)+12)) = a6
	fW = *(*int32)(unsafe.Add(b, uint32(a7)+4))
	*(*int32)(unsafe.Add(b, uint32(a7)+4)) = fW & -513
	m.StepsLeft = a
	return a7
J:
	cl = ck - c
	if cl == 0 {
		goto bp
	}
	base.MemoryCopy(m, ag, c, cl)
bp:
	ev = ag + cl
	if l5 == 0 {
		goto bq
	}
	base.MemoryCopy(m, ev, l4, l5)
bq:
	c = ck + l3
	ag = ev + l5
	goto av
r:
	if bH == 0 {
		goto o
	}
	ck = bH
	goto J
aw:
	R = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	F = Q - c
	dU = 0
	if c&3 == dU {
		goto W
	}
	if F == 0 {
		goto W
	}
	fw = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if fw != R&255 {
		goto br
	}
	ah = c
	ai = F
n:
	bB = ah
	d6 = ai
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fC = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if fC != R&255 {
		goto bt
	}
	d8 = bB
bu:
	bH = d8
	goto r
z:
	d8 = 0
	goto bu
f:
	if G == 0 {
		goto z
	}
	fA = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if fA == R&255 {
		cb = q
		bA = r
		goto X
	}
	if uint32(r) < 4 {
		cb = q
		bA = r
		goto X
	}
	bz = q
	b9 = r
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fB = *(*int32)(unsafe.Add(b, uint32(bz)))
	d3 = fB ^ R&255*16843009
	d4 = -2139062144
	if (16843008-d3|d3)&d4 != d4 {
		ah = bz
		ai = b9
		goto n
	}
	d5 = bz + 4
	ca = b9 + -4
	if 3 < uint32(ca) {
		bz = d5
		b9 = ca
		goto bv
	}
	cb = d5
	bA = ca
X:
	if bA == 0 {
		goto z
	}
	ah = cb
	ai = bA
	goto n
W:
	G = base.B2i32(F != dU)
	q = c
	r = F
	goto f
br:
	aS = F + -1
	dV = 0
	dW = base.B2i32(aS != dV)
	aT = c + 1
	if aT&3 == dV {
		G = dW
		q = aT
		r = aS
		goto f
	}
	if aS == 0 {
		G = dW
		q = aT
		r = aS
		goto f
	}
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if fx == R&255 {
		ah = aT
		ai = aS
		goto n
	}
	aU = F + -2
	dX = 0
	dY = base.B2i32(aU != dX)
	aV = c + 2
	if aV&3 == dX {
		G = dY
		q = aV
		r = aU
		goto f
	}
	if aU == 0 {
		G = dY
		q = aV
		r = aU
		goto f
	}
	fy = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	if fy == R&255 {
		ah = aV
		ai = aU
		goto n
	}
	aW = F + -3
	dZ = 0
	d0 = base.B2i32(aW != dZ)
	d1 = 3
	aX = c + d1
	if aX&d1 == dZ {
		G = d0
		q = aX
		r = aW
		goto f
	}
	if aW == 0 {
		G = d0
		q = aX
		r = aW
		goto f
	}
	fz = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if fz == R&255 {
		ah = aX
		ai = aW
		goto n
	}
	d2 = F + -4
	G = base.B2i32(d2 != 0)
	q = c + 4
	r = d2
	goto f
bt:
	d7 = d6 + -1
	if d7 != 0 {
		bB = bB + 1
		d6 = d7
		goto bs
	}
	goto z
ay:
	fM = m.G0
	a4 = fM - 1024
	m.G0 = a4
	if uint32(Q-c) <= uint32(l3+-1) {
		goto A
	}
	bF = 0
bw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bF != 1024 {
		goto bx
	}
	cj = l2
	bG = l3
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bG == 0 {
		goto bz
	}
	fN = int32(*(*uint8)(unsafe.Add(b, uint32(cj))))
	*(*int32)(unsafe.Add(b, uint32(a4+fN<<2))) = bG
	cj = cj + 1
	bG = bG + -1
	goto by
B:
	al = 0
	goto aD
g:
	if I == 0 {
		goto B
	}
	fI = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if fI == S&255 {
		ce = t
		bD = u
		goto Y
	}
	if uint32(u) < 4 {
		ce = t
		bD = u
		goto Y
	}
	bC = t
	cc = u
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fJ = *(*int32)(unsafe.Add(b, uint32(bC)))
	ej = fJ ^ S&255*16843009
	ek = -2139062144
	if (16843008-ej|ej)&ek != ek {
		aj = bC
		ak = cc
		goto j
	}
	el = bC + 4
	cd = cc + -4
	if 3 < uint32(cd) {
		bC = el
		cc = cd
		goto bA
	}
	ce = el
	bD = cd
Y:
	if bD == 0 {
		goto B
	}
	aj = ce
	ak = bD
	goto j
H:
	I = base.B2i32(H != ea)
	t = s
	u = H
	goto g
aA:
	aY = H + -1
	eb = 0
	ec = base.B2i32(aY != eb)
	aZ = s + 1
	if aZ&3 == eb {
		I = ec
		t = aZ
		u = aY
		goto g
	}
	if aY == 0 {
		I = ec
		t = aZ
		u = aY
		goto g
	}
	fF = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if fF == S&255 {
		aj = aZ
		ak = aY
		goto j
	}
	a0 = H + -2
	ed = 0
	ee = base.B2i32(a0 != ed)
	a1 = s + 2
	if a1&3 == ed {
		I = ee
		t = a1
		u = a0
		goto g
	}
	if a0 == 0 {
		I = ee
		t = a1
		u = a0
		goto g
	}
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	if fG == S&255 {
		aj = a1
		ak = a0
		goto j
	}
	a2 = H + -3
	ef = 0
	eg = base.B2i32(a2 != ef)
	eh = 3
	a3 = s + eh
	if a3&eh == ef {
		I = eg
		t = a3
		u = a2
		goto g
	}
	if a2 == 0 {
		I = eg
		t = a3
		u = a2
		goto g
	}
	fH = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if fH == S&255 {
		aj = a3
		ak = a2
		goto j
	}
	ei = H + -4
	I = base.B2i32(ei != 0)
	t = s + 4
	u = ei
	goto g
aC:
	en = em + -1
	if en != 0 {
		bE = bE + 1
		em = en
		goto aB
	}
	goto B
aG:
	ci = ep - eq
	goto I
bB:
	bH = eu
	goto r
Z:
	m.G0 = a4 + 1024
	goto bB
A:
	eu = 0
	goto Z
bx:
	*(*int32)(unsafe.Add(b, uint32(a4+bF))) = l3 + 1
	bF = bF + 4
	goto bw
bz:
	et = Q - l3
	T = c
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(et) < uint32(T) {
		goto A
	}
	a5 = 0
bD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l3 == a5 {
		eu = T
		goto Z
	}
	fO = int32(*(*uint8)(unsafe.Add(b, uint32(l2+a5))))
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(T+a5))))
	if fO == fP {
		a5 = a5 + 1
		goto bD
	}
	if T == et {
		goto A
	}
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(T+l3))))
	fR = *(*int32)(unsafe.Add(b, uint32(a4+fQ<<2)))
	T = T + fR
	goto bC
V:
	m.StepsLeft = a - 1
	am = Fn5415(m, a6&-8+24)
	b = m.M
	a = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(am)+12)) = a6
	ew = 0
	*(*int32)(unsafe.Add(b, uint32(am)+8)) = ew
	*(*int64)(unsafe.Add(b, uint32(am))) = 94489280513
	ex = a6 + 1
	if ex == ew {
		goto bE
	}
	base.MemoryCopy(m, am+16, b8, ex)
bE:
	fY = int32(*(*uint8)(unsafe.Add(b, uint32(v)+4)))
	if fY&64 != 0 {
		an = am
		goto h
	}
	fZ = *(*int32)(unsafe.Add(b, uint32(v)))
	*(*int32)(unsafe.Add(b, uint32(v))) = fZ + -1
	m.StepsLeft = a
	return am
as:
	m.StepsLeft = a - 1
	a9 = Fn5415(m, l5&-8+24)
	b = m.M
	a = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a9)+12)) = l5
	eF = 0
	*(*int32)(unsafe.Add(b, uint32(a9)+8)) = eF
	*(*int64)(unsafe.Add(b, uint32(a9))) = 94489280513
	eG = a9 + 16
	if l5 == eF {
		goto bF
	}
	base.MemoryCopy(m, eG, l4, l5)
bF:
	f3 = 0
	*(*uint8)(unsafe.Add(b, uint32(eG+l5))) = uint8(f3)
	an = a9
	goto h
ar:
	cr = ez - eA
	goto F
}
func Fn1526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bG, bH, B, eS, ar, eT, as, eU, d, h, at, P, C, cs, eV, au int32
	var ct, cu, av, eW, aw, cv, cw, ax, eX, ay, cx, cy, cz, az, eY, cA int32
	var D, j, k, eZ, be, bI, e0, cB, cC, cD, bJ, bK, bf, Z, aa, bg int32
	var cE, e1, cF, cG, cH, cI, cJ, cK, e2, l, Q, E, cL, e3, aA, cM int32
	var cN, aB, e4, aC, cO, cP, aD, e5, aE, cQ, cR, cS, aF, e6, cT, F int32
	var n, o, e7, bh, bL, e8, cU, cV, cW, bM, bN, bi, ab, ac, bj, cX int32
	var e9, cY, ad, fa, bO, bP, bQ, cZ, c0, c1, c2, c3, bR, fb, aG, bk int32
	var bS, bl, fc, c4, R, aH, fd, fe, ff, fg, c5, bm, bT, aI, aJ, fh int32
	var c6, c7, fi, bU, fj, c8, fk, fl, c9, fm, aK, da, e, fn, db, z int32
	var fo, f, ae, g, S, G, dc, fp, aL, dd, de, aM, fq, aN, df, dg int32
	var aO, fr, aP, dh, di, dj, aQ, fs, dk, H, p, q, ft, bn, bV, fu int32
	var dl, dm, dn, bW, bX, bo, af, ag, bp, do, fv, dp, dq, dr, ds, dt int32
	var du, fw, r, T, I, dv, fx, aR, dw, dx, aS, fy, aT, dy, dz, aU int32
	var fz, aV, dA, dB, dC, aW, fA, dD, J, s, t, fB, bq, bY, fC, dE int32
	var dF, dG, bZ, b0, br, ah, ai, bs, dH, fD, dI, aj, fE, b1, b2, b3 int32
	var dJ, dK, dL, dM, dN, b4, fF, aX, bt, b5, bu, fG, dO, U, aY, fH int32
	var fI, fJ, fK, dP, bv, fL, dQ, b6, fM, fN, dR, dS, b7, dT, b8, fO int32
	var fP, dU, b9, fQ, dV, ak, dW, dX, fR, V, fS, c, al, i, W, K int32
	var dY, fT, aZ, dZ, d0, a0, fU, a1, d1, d2, a2, fV, a3, d3, d4, d5 int32
	var a4, fW, d6, L, u, v, fX, bw, ca, fY, d7, d8, d9, cb, cc, bx int32
	var am, an, by, ea, fZ, eb, ec, ed, ee, ef, eg, f0, w, X, N, eh int32
	var f1, a5, ei, ej, a6, f2, a7, ek, el, a8, f3, a9, em, en, eo, ba int32
	var f4, ep, O, x, y, f5, bz, cd, f6, eq, er, es, ce, cf, bA, ao int32
	var ap, bB, et, f7, eu, aq, f8, cg, ch, ci, ev, ew, ex, ey, ez, cj int32
	var f9, bb, bC, ck, bD, ga, eA, Y, bc, gb, gc, gd, ge, eB, bE, cl int32
	var cm, eC, gf, eD, cn, eE, gg, gh, gi, eF, gj, A, gk, gl, eG, eH int32
	var co, cp, cq, eI, eJ, eK, eL, eM, cr, gm, eN, gn, eO, gp, bd, gq int32
	var eP, eQ, gr, gs, bF, eR, gt, gu, gv int32
	bG = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	bH = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(bH) <= uint32(bG) {
		goto ad
	}
	if bG != l4 {
		goto ae
	}
	m.StepsLeft = a - 1
	B = Fn5184(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ar = B + 16
	eT = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	as = l1 + eT
	eU = *(*int32)(unsafe.Add(b, uint32(B)+12))
	d = l1
	h = eU
	at = 0
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch h {
	case 0:
		bm = d
		goto s
	case 1:
		goto ag
	default:
	}
	cH = as - d
	if uint32(cH) < uint32(h) {
		goto o
	}
	if uint32(cH) < 1024 {
		goto ah
	}
	if 8 < uint32(h) {
		goto ai
	}
ah:
	cI = h + -2
	cJ = as - h
	cK = h + -1
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(ar+cK))))
	l = d
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(cJ) < uint32(l) {
		goto o
	}
	Q = int32(*(*int8)(unsafe.Add(b, uint32(ar))))
	E = cJ + 1 - l
	cL = 0
	if l&3 == cL {
		goto E
	}
	if E == 0 {
		goto E
	}
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if e3 != Q&255 {
		goto ak
	}
	ab = l
	ac = E
i:
	bj = ab
	cX = ac
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e9 = int32(*(*uint8)(unsafe.Add(b, uint32(bj))))
	if e9 != Q&255 {
		goto am
	}
	ad = bj
an:
	if ad == 0 {
		goto o
	}
	fa = int32(*(*uint8)(unsafe.Add(b, uint32(ad+cK))))
	if e2&255 != fa {
		goto ao
	}
	bO = 0
	if cI == bO {
		bR = bO
		goto F
	}
	bP = B + 17
	bQ = ad + 1
	cZ = cI
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(bP))))
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	if c0 != c1 {
		goto aq
	}
	c2 = 1
	c3 = cZ + -1
	if c3 != 0 {
		bP = bP + c2
		bQ = bQ + c2
		cZ = c3
		goto ap
	}
	bR = bO
F:
	if bR == 0 {
		bT = ad
		goto G
	}
ao:
	l = ad + 1
	goto aj
h:
	gu = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if gu&64 != 0 {
		goto ar
	}
	gv = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = gv + 1
ar:
	m.StepsLeft = a
	return l0
H:
	m.StepsLeft = a - 1
	Fn5416(m, eR)
	b = m.M
	a = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto h
p:
	m.StepsLeft = a
	return bF
ad:
	if uint32(bH) < uint32(bG) {
		goto h
	}
	m.StepsLeft = a - 1
	A = Fn5184(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	gl = *(*int32)(unsafe.Add(b, uint32(A)+4))
	eG = gl & 64
	eH = *(*int32)(unsafe.Add(b, uint32(A)+12))
	co = 0
	if eH == co {
		cr = co
		goto I
	}
	cp = l1
	cq = A + 16
	eI = eH
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eJ = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	eK = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if eJ != eK {
		goto at
	}
	eL = 1
	eM = eI + -1
	if eM != 0 {
		cp = cp + eL
		cq = cq + eL
		eI = eM
		goto as
	}
	cr = co
I:
	if cr == 0 {
		goto au
	}
	if eG != 0 {
		goto h
	}
	gm = *(*int32)(unsafe.Add(b, uint32(A)))
	eN = gm + -1
	*(*int32)(unsafe.Add(b, uint32(A))) = eN
	if eN == 0 {
		eR = A
		goto H
	}
	goto h
ae:
	aK = l1 + bH
	da = 0
	m.StepsLeft = a - 1
	e = Fn5184(m, l2, da)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	db = e + 17
	z = e + 16
	fo = *(*int32)(unsafe.Add(b, uint32(e)+12))
	f = l1
	ae = da
	g = fo
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g {
	case 0:
		bv = f
		goto t
	case 1:
		goto aw
	default:
	}
	dr = aK - f
	if uint32(dr) < uint32(g) {
		goto q
	}
	if uint32(g) < 9 {
		goto ax
	}
	if 1023 < uint32(dr) {
		goto ay
	}
ax:
	ds = g + -2
	dt = aK - g
	du = g + -1
	fw = int32(*(*uint8)(unsafe.Add(b, uint32(z+du))))
	r = f
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(dt) < uint32(r) {
		goto q
	}
	T = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	I = dt + 1 - r
	dv = 0
	if r&3 == dv {
		goto J
	}
	if I == 0 {
		goto J
	}
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if fx != T&255 {
		goto aA
	}
	ah = r
	ai = I
j:
	bs = ah
	dH = ai
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fD = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if fD != T&255 {
		goto aC
	}
	aj = bs
aD:
	if aj == 0 {
		goto q
	}
	fE = int32(*(*uint8)(unsafe.Add(b, uint32(aj+du))))
	if fw&255 != fE {
		goto aE
	}
	b1 = 0
	if ds == b1 {
		b4 = b1
		goto K
	}
	b2 = db
	b3 = aj + 1
	dJ = ds
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	dL = int32(*(*uint8)(unsafe.Add(b, uint32(b3))))
	if dK != dL {
		goto aG
	}
	dM = 1
	dN = dJ + -1
	if dN != 0 {
		b2 = b2 + dM
		b3 = b3 + dM
		dJ = dN
		goto aF
	}
	b4 = b1
K:
	if b4 == 0 {
		dQ = aj
		b6 = g
		goto L
	}
aE:
	r = aj + 1
	goto az
a:
	m.StepsLeft = a
	return 0
o:
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(B)+4)))
	if fk&64 != 0 {
		goto M
	}
	fl = *(*int32)(unsafe.Add(b, uint32(B)))
	c9 = fl + -1
	*(*int32)(unsafe.Add(b, uint32(B))) = c9
	if c9 != 0 {
		goto M
	}
	m.StepsLeft = a - 1
	Fn5416(m, B)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
M:
	if at == 0 {
		goto h
	}
	bF = at
	goto p
G:
	if at != 0 {
		bU = at
		goto aH
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	aJ = Fn5415(m, aI&-8+24)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(aJ)+12)) = aI
	c6 = 0
	*(*int32)(unsafe.Add(b, uint32(aJ)+8)) = c6
	*(*int64)(unsafe.Add(b, uint32(aJ))) = 94489280513
	c7 = aJ + 16
	if aI == c6 {
		goto aI
	}
	base.MemoryCopy(m, c7, l0+16, aI)
aI:
	fi = 0
	*(*uint8)(unsafe.Add(b, uint32(c7+aI))) = uint8(fi)
	bU = aJ
aH:
	if l4 == 0 {
		goto aJ
	}
	base.MemoryCopy(m, bU+(bT-l1)+16, l3, l4)
aJ:
	fj = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fj + 1
	c8 = *(*int32)(unsafe.Add(b, uint32(B)+12))
	d = bT + c8
	h = c8
	at = bU
	goto af
s:
	if bm == 0 {
		goto o
	}
	bT = bm
	goto G
ag:
	P = int32(*(*int8)(unsafe.Add(b, uint32(ar))))
	C = as - d
	cs = 0
	if d&3 == cs {
		goto N
	}
	if C == 0 {
		goto N
	}
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if eV != P&255 {
		goto aK
	}
	Z = d
	aa = C
k:
	bg = Z
	cE = aa
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e1 = int32(*(*uint8)(unsafe.Add(b, uint32(bg))))
	if e1 != P&255 {
		goto aM
	}
	cG = bg
aN:
	bm = cG
	goto s
u:
	cG = 0
	goto aN
b:
	if D == 0 {
		goto u
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if eZ == P&255 {
		bK = j
		bf = k
		goto O
	}
	if uint32(k) < 4 {
		bK = j
		bf = k
		goto O
	}
	be = j
	bI = k
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e0 = *(*int32)(unsafe.Add(b, uint32(be)))
	cB = e0 ^ P&255*16843009
	cC = -2139062144
	if (16843008-cB|cB)&cC != cC {
		Z = be
		aa = bI
		goto k
	}
	cD = be + 4
	bJ = bI + -4
	if 3 < uint32(bJ) {
		be = cD
		bI = bJ
		goto aO
	}
	bK = cD
	bf = bJ
O:
	if bf == 0 {
		goto u
	}
	Z = bK
	aa = bf
	goto k
N:
	D = base.B2i32(C != cs)
	j = d
	k = C
	goto b
aK:
	au = C + -1
	ct = 0
	cu = base.B2i32(au != ct)
	av = d + 1
	if av&3 == ct {
		D = cu
		j = av
		k = au
		goto b
	}
	if au == 0 {
		D = cu
		j = av
		k = au
		goto b
	}
	eW = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if eW == P&255 {
		Z = av
		aa = au
		goto k
	}
	aw = C + -2
	cv = 0
	cw = base.B2i32(aw != cv)
	ax = d + 2
	if ax&3 == cv {
		D = cw
		j = ax
		k = aw
		goto b
	}
	if aw == 0 {
		D = cw
		j = ax
		k = aw
		goto b
	}
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if eX == P&255 {
		Z = ax
		aa = aw
		goto k
	}
	ay = C + -3
	cx = 0
	cy = base.B2i32(ay != cx)
	cz = 3
	az = d + cz
	if az&cz == cx {
		D = cy
		j = az
		k = ay
		goto b
	}
	if ay == 0 {
		D = cy
		j = az
		k = ay
		goto b
	}
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if eY == P&255 {
		Z = az
		aa = ay
		goto k
	}
	cA = C + -4
	D = base.B2i32(cA != 0)
	j = d + 4
	k = cA
	goto b
aM:
	cF = cE + -1
	if cF != 0 {
		bg = bg + 1
		cE = cF
		goto aL
	}
	goto u
ai:
	fb = m.G0
	aG = fb - 1024
	m.G0 = aG
	if uint32(as-d) <= uint32(h+-1) {
		goto v
	}
	bk = 0
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bk != 1024 {
		goto aQ
	}
	bS = ar
	bl = h
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bl == 0 {
		goto aS
	}
	fc = int32(*(*uint8)(unsafe.Add(b, uint32(bS))))
	*(*int32)(unsafe.Add(b, uint32(aG+fc<<2))) = bl
	bS = bS + 1
	bl = bl + -1
	goto aR
w:
	ad = 0
	goto an
c:
	if F == 0 {
		goto w
	}
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if e7 == Q&255 {
		bN = n
		bi = o
		goto P
	}
	if uint32(o) < 4 {
		bN = n
		bi = o
		goto P
	}
	bh = n
	bL = o
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e8 = *(*int32)(unsafe.Add(b, uint32(bh)))
	cU = e8 ^ Q&255*16843009
	cV = -2139062144
	if (16843008-cU|cU)&cV != cV {
		ab = bh
		ac = bL
		goto i
	}
	cW = bh + 4
	bM = bL + -4
	if 3 < uint32(bM) {
		bh = cW
		bL = bM
		goto aT
	}
	bN = cW
	bi = bM
P:
	if bi == 0 {
		goto w
	}
	ab = bN
	ac = bi
	goto i
E:
	F = base.B2i32(E != cL)
	n = l
	o = E
	goto c
ak:
	aA = E + -1
	cM = 0
	cN = base.B2i32(aA != cM)
	aB = l + 1
	if aB&3 == cM {
		F = cN
		n = aB
		o = aA
		goto c
	}
	if aA == 0 {
		F = cN
		n = aB
		o = aA
		goto c
	}
	e4 = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if e4 == Q&255 {
		ab = aB
		ac = aA
		goto i
	}
	aC = E + -2
	cO = 0
	cP = base.B2i32(aC != cO)
	aD = l + 2
	if aD&3 == cO {
		F = cP
		n = aD
		o = aC
		goto c
	}
	if aC == 0 {
		F = cP
		n = aD
		o = aC
		goto c
	}
	e5 = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if e5 == Q&255 {
		ab = aD
		ac = aC
		goto i
	}
	aE = E + -3
	cQ = 0
	cR = base.B2i32(aE != cQ)
	cS = 3
	aF = l + cS
	if aF&cS == cQ {
		F = cR
		n = aF
		o = aE
		goto c
	}
	if aE == 0 {
		F = cR
		n = aF
		o = aE
		goto c
	}
	e6 = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if e6 == Q&255 {
		ab = aF
		ac = aE
		goto i
	}
	cT = E + -4
	F = base.B2i32(cT != 0)
	n = l + 4
	o = cT
	goto c
am:
	cY = cX + -1
	if cY != 0 {
		bj = bj + 1
		cX = cY
		goto al
	}
	goto w
aq:
	bR = c0 - c1
	goto F
aU:
	bm = c5
	goto s
Q:
	m.G0 = aG + 1024
	goto aU
v:
	c5 = 0
	goto Q
aQ:
	*(*int32)(unsafe.Add(b, uint32(aG+bk))) = h + 1
	bk = bk + 4
	goto aP
aS:
	c4 = as - h
	R = d
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c4) < uint32(R) {
		goto v
	}
	aH = 0
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == aH {
		c5 = R
		goto Q
	}
	fd = int32(*(*uint8)(unsafe.Add(b, uint32(ar+aH))))
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(R+aH))))
	if fd == fe {
		aH = aH + 1
		goto aW
	}
	if R == c4 {
		goto v
	}
	ff = int32(*(*uint8)(unsafe.Add(b, uint32(R+h))))
	fg = *(*int32)(unsafe.Add(b, uint32(aG+ff<<2)))
	R = R + fg
	goto aV
q:
	if ae != 0 {
		goto aX
	}
	fM = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if fM&64 != 0 {
		goto h
	}
	fN = *(*int32)(unsafe.Add(b, uint32(e)))
	dR = fN + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = dR
	if dR != 0 {
		goto h
	}
	eR = e
	goto H
L:
	f = dQ + b6
	ae = ae + 1
	g = b6
	goto av
t:
	if bv == 0 {
		goto q
	}
	fL = *(*int32)(unsafe.Add(b, uint32(e)+12))
	dQ = bv
	b6 = fL
	goto L
aw:
	S = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	G = aK - f
	dc = 0
	if f&3 == dc {
		goto R
	}
	if G == 0 {
		goto R
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if fp != S&255 {
		goto aY
	}
	af = f
	ag = G
l:
	bp = af
	do = ag
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(bp))))
	if fv != S&255 {
		goto a0
	}
	dq = bp
a1:
	bv = dq
	goto t
x:
	dq = 0
	goto a1
d:
	if H == 0 {
		goto x
	}
	ft = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ft == S&255 {
		bX = p
		bo = q
		goto S
	}
	if uint32(q) < 4 {
		bX = p
		bo = q
		goto S
	}
	bn = p
	bV = q
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fu = *(*int32)(unsafe.Add(b, uint32(bn)))
	dl = fu ^ S&255*16843009
	dm = -2139062144
	if (16843008-dl|dl)&dm != dm {
		af = bn
		ag = bV
		goto l
	}
	dn = bn + 4
	bW = bV + -4
	if 3 < uint32(bW) {
		bn = dn
		bV = bW
		goto a2
	}
	bX = dn
	bo = bW
S:
	if bo == 0 {
		goto x
	}
	af = bX
	ag = bo
	goto l
R:
	H = base.B2i32(G != dc)
	p = f
	q = G
	goto d
aY:
	aL = G + -1
	dd = 0
	de = base.B2i32(aL != dd)
	aM = f + 1
	if aM&3 == dd {
		H = de
		p = aM
		q = aL
		goto d
	}
	if aL == 0 {
		H = de
		p = aM
		q = aL
		goto d
	}
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if fq == S&255 {
		af = aM
		ag = aL
		goto l
	}
	aN = G + -2
	df = 0
	dg = base.B2i32(aN != df)
	aO = f + 2
	if aO&3 == df {
		H = dg
		p = aO
		q = aN
		goto d
	}
	if aN == 0 {
		H = dg
		p = aO
		q = aN
		goto d
	}
	fr = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	if fr == S&255 {
		af = aO
		ag = aN
		goto l
	}
	aP = G + -3
	dh = 0
	di = base.B2i32(aP != dh)
	dj = 3
	aQ = f + dj
	if aQ&dj == dh {
		H = di
		p = aQ
		q = aP
		goto d
	}
	if aP == 0 {
		H = di
		p = aQ
		q = aP
		goto d
	}
	fs = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if fs == S&255 {
		af = aQ
		ag = aP
		goto l
	}
	dk = G + -4
	H = base.B2i32(dk != 0)
	p = f + 4
	q = dk
	goto d
a0:
	dp = do + -1
	if dp != 0 {
		bp = bp + 1
		do = dp
		goto aZ
	}
	goto x
ay:
	fF = m.G0
	aX = fF - 1024
	m.G0 = aX
	if uint32(aK-f) <= uint32(g+-1) {
		goto y
	}
	bt = 0
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bt != 1024 {
		goto a4
	}
	b5 = z
	bu = g
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bu == 0 {
		goto a6
	}
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(b5))))
	*(*int32)(unsafe.Add(b, uint32(aX+fG<<2))) = bu
	b5 = b5 + 1
	bu = bu + -1
	goto a5
z:
	aj = 0
	goto aD
e:
	if J == 0 {
		goto z
	}
	fB = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if fB == T&255 {
		b0 = s
		br = t
		goto T
	}
	if uint32(t) < 4 {
		b0 = s
		br = t
		goto T
	}
	bq = s
	bY = t
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fC = *(*int32)(unsafe.Add(b, uint32(bq)))
	dE = fC ^ T&255*16843009
	dF = -2139062144
	if (16843008-dE|dE)&dF != dF {
		ah = bq
		ai = bY
		goto j
	}
	dG = bq + 4
	bZ = bY + -4
	if 3 < uint32(bZ) {
		bq = dG
		bY = bZ
		goto a7
	}
	b0 = dG
	br = bZ
T:
	if br == 0 {
		goto z
	}
	ah = b0
	ai = br
	goto j
J:
	J = base.B2i32(I != dv)
	s = r
	t = I
	goto e
aA:
	aR = I + -1
	dw = 0
	dx = base.B2i32(aR != dw)
	aS = r + 1
	if aS&3 == dw {
		J = dx
		s = aS
		t = aR
		goto e
	}
	if aR == 0 {
		J = dx
		s = aS
		t = aR
		goto e
	}
	fy = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if fy == T&255 {
		ah = aS
		ai = aR
		goto j
	}
	aT = I + -2
	dy = 0
	dz = base.B2i32(aT != dy)
	aU = r + 2
	if aU&3 == dy {
		J = dz
		s = aU
		t = aT
		goto e
	}
	if aT == 0 {
		J = dz
		s = aU
		t = aT
		goto e
	}
	fz = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if fz == T&255 {
		ah = aU
		ai = aT
		goto j
	}
	aV = I + -3
	dA = 0
	dB = base.B2i32(aV != dA)
	dC = 3
	aW = r + dC
	if aW&dC == dA {
		J = dB
		s = aW
		t = aV
		goto e
	}
	if aV == 0 {
		J = dB
		s = aW
		t = aV
		goto e
	}
	fA = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if fA == T&255 {
		ah = aW
		ai = aV
		goto j
	}
	dD = I + -4
	J = base.B2i32(dD != 0)
	s = r + 4
	t = dD
	goto e
aC:
	dI = dH + -1
	if dI != 0 {
		bs = bs + 1
		dH = dI
		goto aB
	}
	goto z
aG:
	b4 = dK - dL
	goto K
a8:
	bv = dP
	goto t
U:
	m.G0 = aX + 1024
	goto a8
y:
	dP = 0
	goto U
a4:
	*(*int32)(unsafe.Add(b, uint32(aX+bt))) = g + 1
	bt = bt + 4
	goto a3
a6:
	dO = aK - g
	U = f
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(dO) < uint32(U) {
		goto y
	}
	aY = 0
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == aY {
		dP = U
		goto U
	}
	fH = int32(*(*uint8)(unsafe.Add(b, uint32(z+aY))))
	fI = int32(*(*uint8)(unsafe.Add(b, uint32(U+aY))))
	if fH == fI {
		aY = aY + 1
		goto ba
	}
	if U == dO {
		goto y
	}
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(U+g))))
	fK = *(*int32)(unsafe.Add(b, uint32(aX+fJ<<2)))
	U = U + fK
	goto a9
aX:
	dS = *(*int32)(unsafe.Add(b, uint32(e)+12))
	b7 = l4 - dS
	if uint32(l4) <= uint32(dS) {
		goto bb
	}
	dT = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	b8 = Fn5419(m, ae, b7, dT&-8+24)
	b = m.M
	a = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(b8)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(b8))) = 94489280513
	dV = dT + b7*ae
	ak = b8
bc:
	*(*int32)(unsafe.Add(b, uint32(ak)+12)) = dV
	dW = 16
	dX = l0 + dW
	fR = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	V = l1 + fR
	fS = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = l1
	al = ak + dW
	i = fS
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch i {
	case 0:
		bE = c
		goto A
	case 1:
		goto be
	default:
	}
	ed = V - c
	if uint32(ed) < uint32(i) {
		goto r
	}
	if uint32(i) < 9 {
		goto bf
	}
	if 1023 < uint32(ed) {
		goto bg
	}
bf:
	ee = i + -2
	ef = V - i
	eg = i + -1
	f0 = int32(*(*uint8)(unsafe.Add(b, uint32(z+eg))))
	w = c
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ef) < uint32(w) {
		goto r
	}
	X = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	N = ef + 1 - w
	eh = 0
	if w&3 == eh {
		goto V
	}
	if N == 0 {
		goto V
	}
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if f1 != X&255 {
		goto bi
	}
	ao = w
	ap = N
m:
	bB = ao
	et = ap
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f7 = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if f7 != X&255 {
		goto bk
	}
	aq = bB
bl:
	if aq == 0 {
		goto r
	}
	f8 = int32(*(*uint8)(unsafe.Add(b, uint32(aq+eg))))
	if f0&255 != f8 {
		goto bm
	}
	cg = 0
	if ee == cg {
		cj = cg
		goto W
	}
	ch = db
	ci = aq + 1
	ev = ee
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ew = int32(*(*uint8)(unsafe.Add(b, uint32(ch))))
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(ci))))
	if ew != ex {
		goto bo
	}
	ey = 1
	ez = ev + -1
	if ez != 0 {
		ch = ch + ey
		ci = ci + ey
		ev = ez
		goto bn
	}
	cj = cg
W:
	if cj == 0 {
		cl = aq
		goto X
	}
bm:
	w = aq + 1
	goto bh
bb:
	fP = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	dU = fP + b7*ae
	m.StepsLeft = a - 1
	b9 = Fn5415(m, dU&-8+24)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(b9)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(b9))) = 94489280513
	dV = dU
	ak = b9
	goto bc
r:
	if uint32(V) <= uint32(c) {
		eE = al
		goto bp
	}
	cn = V - c
	if cn == 0 {
		goto bq
	}
	base.MemoryCopy(m, al, dX+(c-l1), cn)
bq:
	eE = al + cn
bp:
	gg = 0
	*(*uint8)(unsafe.Add(b, uint32(eE))) = uint8(gg)
	gh = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if gh&64 != 0 {
		bF = ak
		goto p
	}
	gi = *(*int32)(unsafe.Add(b, uint32(e)))
	eF = gi + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = eF
	if eF != 0 {
		bF = ak
		goto p
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	m.StepsLeft = a
	return ak
X:
	cm = cl - c
	if cm == 0 {
		goto br
	}
	base.MemoryCopy(m, al, dX+(c-l1), cm)
br:
	eC = al + cm
	if l4 == 0 {
		goto bs
	}
	base.MemoryCopy(m, eC, l3, l4)
bs:
	gf = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = gf + 1
	eD = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = cl + eD
	al = eC + l4
	i = eD
	goto bd
A:
	if bE == 0 {
		goto r
	}
	cl = bE
	goto X
be:
	W = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	K = V - c
	dY = 0
	if c&3 == dY {
		goto Y
	}
	if K == 0 {
		goto Y
	}
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if fT != W&255 {
		goto bt
	}
	am = c
	an = K
n:
	by = am
	ea = an
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fZ = int32(*(*uint8)(unsafe.Add(b, uint32(by))))
	if fZ != W&255 {
		goto bv
	}
	ec = by
bw:
	bE = ec
	goto A
B:
	ec = 0
	goto bw
f:
	if L == 0 {
		goto B
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if fX == W&255 {
		cc = u
		bx = v
		goto Z
	}
	if uint32(v) < 4 {
		cc = u
		bx = v
		goto Z
	}
	bw = u
	ca = v
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fY = *(*int32)(unsafe.Add(b, uint32(bw)))
	d7 = fY ^ W&255*16843009
	d8 = -2139062144
	if (16843008-d7|d7)&d8 != d8 {
		am = bw
		an = ca
		goto n
	}
	d9 = bw + 4
	cb = ca + -4
	if 3 < uint32(cb) {
		bw = d9
		ca = cb
		goto bx
	}
	cc = d9
	bx = cb
Z:
	if bx == 0 {
		goto B
	}
	am = cc
	an = bx
	goto n
Y:
	L = base.B2i32(K != dY)
	u = c
	v = K
	goto f
bt:
	aZ = K + -1
	dZ = 0
	d0 = base.B2i32(aZ != dZ)
	a0 = c + 1
	if a0&3 == dZ {
		L = d0
		u = a0
		v = aZ
		goto f
	}
	if aZ == 0 {
		L = d0
		u = a0
		v = aZ
		goto f
	}
	fU = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if fU == W&255 {
		am = a0
		an = aZ
		goto n
	}
	a1 = K + -2
	d1 = 0
	d2 = base.B2i32(a1 != d1)
	a2 = c + 2
	if a2&3 == d1 {
		L = d2
		u = a2
		v = a1
		goto f
	}
	if a1 == 0 {
		L = d2
		u = a2
		v = a1
		goto f
	}
	fV = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if fV == W&255 {
		am = a2
		an = a1
		goto n
	}
	a3 = K + -3
	d3 = 0
	d4 = base.B2i32(a3 != d3)
	d5 = 3
	a4 = c + d5
	if a4&d5 == d3 {
		L = d4
		u = a4
		v = a3
		goto f
	}
	if a3 == 0 {
		L = d4
		u = a4
		v = a3
		goto f
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if fW == W&255 {
		am = a4
		an = a3
		goto n
	}
	d6 = K + -4
	L = base.B2i32(d6 != 0)
	u = c + 4
	v = d6
	goto f
bv:
	eb = ea + -1
	if eb != 0 {
		by = by + 1
		ea = eb
		goto bu
	}
	goto B
bg:
	f9 = m.G0
	bb = f9 - 1024
	m.G0 = bb
	if uint32(V-c) <= uint32(i+-1) {
		goto C
	}
	bC = 0
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bC != 1024 {
		goto bz
	}
	ck = z
	bD = i
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bD == 0 {
		goto bB
	}
	ga = int32(*(*uint8)(unsafe.Add(b, uint32(ck))))
	*(*int32)(unsafe.Add(b, uint32(bb+ga<<2))) = bD
	ck = ck + 1
	bD = bD + -1
	goto bA
D:
	aq = 0
	goto bl
g:
	if O == 0 {
		goto D
	}
	f5 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if f5 == X&255 {
		cf = x
		bA = y
		goto aa
	}
	if uint32(y) < 4 {
		cf = x
		bA = y
		goto aa
	}
	bz = x
	cd = y
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f6 = *(*int32)(unsafe.Add(b, uint32(bz)))
	eq = f6 ^ X&255*16843009
	er = -2139062144
	if (16843008-eq|eq)&er != er {
		ao = bz
		ap = cd
		goto m
	}
	es = bz + 4
	ce = cd + -4
	if 3 < uint32(ce) {
		bz = es
		cd = ce
		goto bC
	}
	cf = es
	bA = ce
aa:
	if bA == 0 {
		goto D
	}
	ao = cf
	ap = bA
	goto m
V:
	O = base.B2i32(N != eh)
	x = w
	y = N
	goto g
bi:
	a5 = N + -1
	ei = 0
	ej = base.B2i32(a5 != ei)
	a6 = w + 1
	if a6&3 == ei {
		O = ej
		x = a6
		y = a5
		goto g
	}
	if a5 == 0 {
		O = ej
		x = a6
		y = a5
		goto g
	}
	f2 = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if f2 == X&255 {
		ao = a6
		ap = a5
		goto m
	}
	a7 = N + -2
	ek = 0
	el = base.B2i32(a7 != ek)
	a8 = w + 2
	if a8&3 == ek {
		O = el
		x = a8
		y = a7
		goto g
	}
	if a7 == 0 {
		O = el
		x = a8
		y = a7
		goto g
	}
	f3 = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if f3 == X&255 {
		ao = a8
		ap = a7
		goto m
	}
	a9 = N + -3
	em = 0
	en = base.B2i32(a9 != em)
	eo = 3
	ba = w + eo
	if ba&eo == em {
		O = en
		x = ba
		y = a9
		goto g
	}
	if a9 == 0 {
		O = en
		x = ba
		y = a9
		goto g
	}
	f4 = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	if f4 == X&255 {
		ao = ba
		ap = a9
		goto m
	}
	ep = N + -4
	O = base.B2i32(ep != 0)
	x = w + 4
	y = ep
	goto g
bk:
	eu = et + -1
	if eu != 0 {
		bB = bB + 1
		et = eu
		goto bj
	}
	goto D
bo:
	cj = ew - ex
	goto W
bD:
	bE = eB
	goto A
ab:
	m.G0 = bb + 1024
	goto bD
C:
	eB = 0
	goto ab
bz:
	*(*int32)(unsafe.Add(b, uint32(bb+bC))) = i + 1
	bC = bC + 4
	goto by
bB:
	eA = V - i
	Y = c
bE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(eA) < uint32(Y) {
		goto C
	}
	bc = 0
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == bc {
		eB = Y
		goto ab
	}
	gb = int32(*(*uint8)(unsafe.Add(b, uint32(z+bc))))
	gc = int32(*(*uint8)(unsafe.Add(b, uint32(Y+bc))))
	if gb == gc {
		bc = bc + 1
		goto bF
	}
	if Y == eA {
		goto C
	}
	gd = int32(*(*uint8)(unsafe.Add(b, uint32(Y+i))))
	ge = *(*int32)(unsafe.Add(b, uint32(bb+gd<<2)))
	Y = Y + ge
	goto bE
au:
	if eG != 0 {
		goto ac
	}
	gn = *(*int32)(unsafe.Add(b, uint32(A)))
	eO = gn + -1
	*(*int32)(unsafe.Add(b, uint32(A))) = eO
	if eO != 0 {
		goto ac
	}
	m.StepsLeft = a - 1
	Fn5416(m, A)
	b = m.M
	a = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
ac:
	m.StepsLeft = a - 1
	bd = Fn5415(m, l4&-8+24)
	b = m.M
	a = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(bd)+12)) = l4
	eP = 0
	*(*int32)(unsafe.Add(b, uint32(bd)+8)) = eP
	*(*int64)(unsafe.Add(b, uint32(bd))) = 94489280513
	eQ = bd + 16
	if l4 == eP {
		goto bG
	}
	base.MemoryCopy(m, eQ, l3, l4)
bG:
	gr = 0
	*(*uint8)(unsafe.Add(b, uint32(eQ+l4))) = uint8(gr)
	gs = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = gs + 1
	bF = bd
	goto p
at:
	cr = eJ - eK
	goto I
}
func Fn1595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, c, a0, al, a1, am, an, a2, j, v, a3, a4, a5, a6, h, ao int32
	var L, ap, N, q, O, P, Q, a7, a8, aq, ar, as, w, x, a9, ba int32
	var bb, at, R, au, S, r, T, U, V, bc, bd, av, aw, ax, y, z int32
	var be, bf, bg, ay, W, az, X, s, Y, Z, aa, bh, bi, aA, aB, aC int32
	var A, B, bj, bk, bl, C, aD, aE, ab, t, ac, ad, ae, bm, bn, aF int32
	var aG, aH, D, E, bo, bp, bq, aI, F, aJ, br, g, aK, k, bs, bt int32
	var bu, bv, af, aL, ag, bw, bx, G, u, by, bz, bA, i, n, bB, bC int32
	var bD, bE, e, aM, bF, bG, bH, bI, bJ, aN, bK, bL, bM, bN, bO, o int32
	var aO, bP, bQ, bR, bS, H, aP, bT, bU, bV, aQ, bW, bX, bY, bZ, b0 int32
	var f, I, b1, b2, b3, b4, b5, aR, b6, ah, b7, b8, p, J, ai, b9 int32
	var ca, cb, cc, d, cd, ce, cf, cg, ch, aS, ci, aT, cj, ck, cl, K int32
	var aU, cm, cn, l, co, cp, aj int32
	var aV, aW, ak, aX, aY int64
	aZ = m.G0
	c = aZ - 32
	m.G0 = c
	if l1 == 0 {
		goto j
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a0 == 7 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	al = 0
	m.StepsLeft = b - 1
	Fn6840(m, al, 2, 8441489, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aj = al
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return aj
j:
	am = 46
	m.StepsLeft = b - 1
	an = Fn7212(m, l0, am)
	a = m.M
	b = m.StepsLeft
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a2 == am {
		goto r
	}
	j = 0
s:
	if j == 0 {
		goto l
	}
	v = j + 1
	if l2 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	a3 = Fn5420(m, 144)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = a3
u:
	ao = 8492175
	L = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ap == L {
		w = ao
		x = L
		goto d
	}
	N = j + 2
	q = ao
	O = ap
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O & 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Q != 0 {
		goto w
	}
	w = q
	x = P
d:
	m.StepsLeft = b - 1
	a9 = Fn7086(m, x)
	a = m.M
	b = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	m.StepsLeft = b - 1
	bb = Fn7086(m, ba)
	a = m.M
	b = m.StepsLeft
	if a9-bb != 0 {
		goto x
	}
	F = 1
e:
	aJ = 0
	if l1 == aJ {
		g = aJ
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = br
y:
	aK = 0
	k = base.B2i32(l2 != aK)
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(k)
	if l2 == aK {
		goto z
	}
	m.StepsLeft = b - 1
	bs = Fn5445(m, l0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	af = bs
A:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = af
	switch F + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
		K = af
	}
F:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if K == aU {
		goto G
	}
	if l2 == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn7239(m, K)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
l:
	aj = 0
	goto k
a:
	m.StepsLeft = b
	return 0
r:
	j = an
	goto s
t:
	m.StepsLeft = b - 1
	a5 = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	h = a5
	goto u
x:
	at = 8492435
	R = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if au == R {
		y = at
		z = R
		goto f
	}
	S = j + 2
	r = at
	T = au
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = T & 255
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if V != 0 {
		goto J
	}
	y = r
	z = U
f:
	m.StepsLeft = b - 1
	be = Fn7086(m, z)
	a = m.M
	b = m.StepsLeft
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	m.StepsLeft = b - 1
	bg = Fn7086(m, bf)
	a = m.M
	b = m.StepsLeft
	if be-bg != 0 {
		goto K
	}
	F = 2
	goto e
L:
	w = ar
	x = L
	goto d
w:
	if O&255 == Q {
		goto M
	}
	m.StepsLeft = b - 1
	a7 = Fn7086(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a8 = Fn7086(m, Q)
	a = m.M
	b = m.StepsLeft
	if a7 != a8 {
		w = q
		x = P
		goto d
	}
M:
	aq = 1
	ar = q + aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if as != 0 {
		N = N + aq
		q = ar
		O = as
		goto v
	}
	goto L
K:
	ay = 8492151
	W = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if az == W {
		A = ay
		B = W
		goto g
	}
	X = j + 2
	s = ay
	Y = az
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = Y & 255
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aa != 0 {
		goto O
	}
	A = s
	B = Z
g:
	m.StepsLeft = b - 1
	bj = Fn7086(m, B)
	a = m.M
	b = m.StepsLeft
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	m.StepsLeft = b - 1
	bl = Fn7086(m, bk)
	a = m.M
	b = m.StepsLeft
	if bj-bl != 0 {
		goto P
	}
	F = 3
	goto e
Q:
	y = aw
	z = R
	goto f
J:
	if T&255 == V {
		goto R
	}
	m.StepsLeft = b - 1
	bc = Fn7086(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bd = Fn7086(m, V)
	a = m.M
	b = m.StepsLeft
	if bc != bd {
		y = r
		z = U
		goto f
	}
R:
	av = 1
	aw = r + av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ax != 0 {
		S = S + av
		r = aw
		T = ax
		goto I
	}
	goto Q
P:
	C = 0
	aD = 8492411
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aE == C {
		D = aD
		E = C
		goto h
	}
	ab = j + 2
	t = aD
	ac = aE
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = ac & 255
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ae != 0 {
		goto T
	}
	D = t
	E = ad
h:
	m.StepsLeft = b - 1
	bo = Fn7086(m, E)
	a = m.M
	b = m.StepsLeft
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	m.StepsLeft = b - 1
	bq = Fn7086(m, bp)
	a = m.M
	b = m.StepsLeft
	if bo-bq != 0 {
		goto U
	}
	aI = 4
V:
	F = aI
	goto e
W:
	A = aB
	B = W
	goto g
O:
	if Y&255 == aa {
		goto X
	}
	m.StepsLeft = b - 1
	bh = Fn7086(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bi = Fn7086(m, aa)
	a = m.M
	b = m.StepsLeft
	if bh != bi {
		A = s
		B = Z
		goto g
	}
X:
	aA = 1
	aB = s + aA
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aC != 0 {
		X = X + aA
		s = aB
		Y = aC
		goto N
	}
	goto W
Y:
	D = aG
	E = C
	goto h
T:
	if ac&255 == ae {
		goto Z
	}
	m.StepsLeft = b - 1
	bm = Fn7086(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bn = Fn7086(m, ae)
	a = m.M
	b = m.StepsLeft
	if bm != bn {
		D = t
		E = ad
		goto h
	}
Z:
	aF = 1
	aG = t + aF
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aH != 0 {
		ab = ab + aF
		t = aG
		ac = aH
		goto S
	}
	goto Y
U:
	aI = C
	goto V
z:
	m.StepsLeft = b - 1
	bu = Fn5425(m, l0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	af = bu
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	m.StepsLeft = b - 1
	co = Fn721(m, 9196472, h, l2)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aj = co
	goto k
n:
	if l2 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	b9 = Fn5420(m, 44)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d = b9
ab:
	if p == 0 {
		goto ac
	}
	if uint32(J) < 4 {
		goto ad
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 432
	*(*int32)(unsafe.Add(a, uint32(d))) = 433
	if l2 == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	ce = Fn5445(m, p)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aS = ce
af:
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	l = d
	goto b
i:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	p = ah
	J = aP
	ai = b7<<1&2 | b8
	goto n
o:
	ah = 0
	goto i
ag:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 426
	*(*int32)(unsafe.Add(a, uint32(e))) = 427
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aX
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(k)
	l = e
	goto b
E:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aQ
	if g == aQ {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1596(m, g, c+28, c+24)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
ah:
	if l2 == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	bX = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	f = bX
aj:
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if I == 0 {
		goto ak
	}
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 430
	*(*int32)(unsafe.Add(a, uint32(f))) = 431
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aW
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l2 == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	b2 = Fn5445(m, I)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aR = b2
am:
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aR
	m.StepsLeft = b - 1
	Fn5416(m, I)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	l = f
	goto b
D:
	if g != 0 {
		goto an
	}
	aO = 0
	p = aL
	J = aO
	ai = aO
	goto n
C:
	if l2 == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	bL = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	o = bL
ap:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 428
	*(*int32)(unsafe.Add(a, uint32(o))) = 429
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aV
	l = o
	goto b
B:
	ag = 0
	if g != 0 {
		goto aq
	}
	i = ag
	n = 0
c:
	if l2 == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	bB = Fn5420(m, 36)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	e = bB
as:
	if i == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 426
	*(*int32)(unsafe.Add(a, uint32(e))) = 427
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l2 == aM {
		goto at
	}
	m.StepsLeft = b - 1
	bG = Fn5445(m, i)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aN = bG
au:
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	l = e
	goto b
aq:
	m.StepsLeft = b - 1
	Fn1596(m, g, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1597(m, g, c+28)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 3 < uint32(u) {
		goto av
	}
	if G == 0 {
		i = ag
		n = u
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, G)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	i = ag
	n = u
	goto c
av:
	if G != 0 {
		i = G
		n = u
		goto c
	}
	m.StepsLeft = b - 1
	bz = Fn5425(m, 8581307)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	i = bz
	n = u
	goto c
ar:
	m.StepsLeft = b - 1
	bD = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	e = bD
	goto as
at:
	m.StepsLeft = b - 1
	bI = Fn5425(m, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aN = bI
	goto au
ao:
	m.StepsLeft = b - 1
	bN = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	o = bN
	goto ap
an:
	m.StepsLeft = b - 1
	Fn1596(m, g, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1597(m, g, c+28)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1602(m, g, c+19, 8391279, 7)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1602(m, g, c+18, 8398570, 19)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 3 < uint32(aP) {
		goto aw
	}
	if H == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5416(m, H)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto o
aw:
	if H != 0 {
		ah = H
		goto i
	}
	m.StepsLeft = b - 1
	bU = Fn5425(m, 8581307)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	ah = bU
	goto i
ai:
	m.StepsLeft = b - 1
	bZ = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	f = bZ
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 430
	*(*int32)(unsafe.Add(a, uint32(f))) = 431
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(k)
	l = f
	goto b
al:
	m.StepsLeft = b - 1
	b4 = Fn5425(m, I)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aR = b4
	goto am
aa:
	m.StepsLeft = b - 1
	cb = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d = cb
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	if l2 == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
p:
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = cl
	goto F
ac:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 432
	*(*int32)(unsafe.Add(a, uint32(d))) = 433
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(k)
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	l = d
	goto b
ae:
	m.StepsLeft = b - 1
	cg = Fn5425(m, p)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aS = cg
	goto af
ax:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto l
H:
	m.StepsLeft = b - 1
	Fn5416(m, K)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto q
G:
	if l2 == 0 {
		goto q
	}
	goto m
	goto m
}
func Fn1616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, c, aa, ab, ac, n, l, ad, ae, d, af, o, ag, ah, ai int32
	var p, aj, q, ak, al, e, am, r, an, ao, ap, aq, s, ar, t, as int32
	var f, at, u, au, av, aw, ax, v, ay, w, az, aA, aB, aC, aD, x int32
	var k, aE, g, aF, y, aG, aH, aI, aJ, z, aK, A, aL, j, aM, B int32
	var aN, aO, C, aP, D, aQ, h, aR, E, aS, aT, aU, aV, F, aW, G int32
	var aX, i, aY, H, aZ, a0, a1, I, a2, J, a3, K, a4, a5, a6, a7 int32
	var a8, L, a9, ba, bb, N, bc, bd, O, be, bf, bg, bh, P, bi, bj int32
	var bk, bl, Q int32
	var bm, R, S, T, U, V, W, bn, X int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ah, ap, aw, aI, aN, aU, a0, ba, bc, be, bg, bi, bk
	Y = 0
	Z = m.G0
	c = Z - 480
	m.G0 = c
	base.MemoryFill(m, c+152, Y, int32(328))
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, 8441069, 15, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = 9198032
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ab
	n = 0
	m.StepsLeft = b - 1
	l = Fn3526(m, c+152, n, n)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 6
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ae
	m.StepsLeft = b - 1
	d = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(o)
	ag = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(ag)
	bm = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bm
	R = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = R
	m.StepsLeft = b - 1
	ah = Fn3541(m, l, d, c+136, 1, o, c+48)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	q = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	if p&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 6
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = al
	m.StepsLeft = b - 1
	e = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(r)
	an = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ao
	S = 4389456576512
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	m.StepsLeft = b - 1
	ap = Fn3541(m, l, e, c+112, 1, r, c+40)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	t = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto d
	}
	if s&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	m.StepsLeft = b - 1
	f = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(u)
	au = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(au)
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	m.StepsLeft = b - 1
	aw = Fn3541(m, l, f, c+88, 1, u, c+32)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v&64 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	w = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto e
	}
	if v&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
e:
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = l
	base.MemoryFill(m, c+152, aA, int32(328))
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, 8407611, 12, 1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aC
	m.StepsLeft = b - 1
	k = Fn3526(m, c+152, x, 32)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 1
	m.StepsLeft = b - 1
	g = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(y)
	aG = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(g)+20)) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aH
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	m.StepsLeft = b - 1
	aI = Fn3541(m, k, g, c+136, 1, y, c+24)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z&64 != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	A = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto f
	}
	if z&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	m.StepsLeft = b - 1
	j = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1635017060
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	V = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	m.StepsLeft = b - 1
	aN = Fn3541(m, k, j, c+112, 1, B, c+16)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if C&64 != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	D = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto g
	}
	if C&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7239(m, j)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	m.StepsLeft = b - 1
	h = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+23)) = uint8(E)
	aS = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(h)+19)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aT
	W = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	m.StepsLeft = b - 1
	aU = Fn3541(m, k, h, c+88, 1, E, c+8)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if F&64 != 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	G = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto h
	}
	if F&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	m.StepsLeft = b - 1
	i = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(i))) = 644245094401
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+26)) = uint8(H)
	aZ = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(aZ)
	bn = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bn
	X = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	m.StepsLeft = b - 1
	a0 = Fn3541(m, k, i, c+64, 1, H, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if I&64 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	J = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto b
	}
	if I&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn7239(m, i)
	a = m.M
	b = m.StepsLeft
b:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = k
	m.StepsLeft = b - 1
	a4 = Fn4859(m, K, K, 8493056, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = a4
	a6 = 0
	m.StepsLeft = b - 1
	a7 = Fn4859(m, 449, a6, 8407593, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = a7
	L = -1
	a9 = *(*int32)(unsafe.Add(a, _consts[21]))
	if a9 == L {
		Q = L
		goto p
	}
	m.StepsLeft = b - 1
	ba = Fn238(m, 8526909, 12, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	N = 1
	m.StepsLeft = b - 1
	bc = Fn238(m, 8531660, 12, N, N, l1)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = b - 1
	be = Fn238(m, 8528487, 14, O, 1, l1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bg = Fn238(m, 8528636, 16, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	P = 1
	m.StepsLeft = b - 1
	bi = Fn238(m, 8533734, 19, P, P, l1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bk = Fn238(m, 8531210, 21, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Q = O
p:
	m.G0 = c + 480
	m.StepsLeft = b
	return Q
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
k:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
l:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto g
n:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto h
o:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, c, a6, a7, v, w, ao, R, a8, a9, x, ap, y, S, ba, bb int32
	var T, aq, U, V, bc, ar, bd, as, n, W, at, be, au, X, o, Y int32
	var av, bf, p, aw, ax, ay, az, bg, z, q, aA, d, h, r, aB, A int32
	var bh, bi, B, aC, aD, C, aE, aF, bj, aG, bk, bl, aH, bm, s, Z int32
	var D, bn, k, i, aa, E, aI, F, bo, aJ, aK, G, ab, ac, ad, ae int32
	var aL, bp, bq, br, bs, H, aM, t, aN, bt, bu, I, J, e, K, f int32
	var bv, aO, aP, bw, bx, by, aQ, af, aR, ag, aS, aT, ah, bz, bA, aU int32
	var bB, aV, aW, bC, L, ai, bD, aj, bE, l, aX, aY, aZ, u, g, bF int32
	var a0, N, ak, O, bG, bH, a1, bI, bJ, bK, al, P, Q, bL, bM, bN int32
	var a2, bO, bP, bQ, a3, bR, bS, bT, bU, bV, bW, bX, am, an, j int32
	var a4 int64
	a5 = m.G0
	c = a5 - 16416
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 0
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if a6 != 126 {
		z = l0
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if a7&8 == 0 {
		z = l0
		goto b
	}
	v = l0 + 2
	w = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = c + w
	if w == 8190 {
		goto f
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if R == 0 {
		goto f
	}
	if R == 47 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(R)
	v = v + 2
	w = w + 1
	goto p
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = z
	d = c
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = aA + 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(h+-4))))
	if r == 42 {
		goto s
	}
	if r == 0 {
		goto t
	}
	if r == 63 {
		goto u
	}
	if r != 91 {
		goto v
	}
	aB = h + -2
	A = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	bh = base.B2i32(A != 33)
	if A != 33 {
		B = aB
		aC = A
		goto w
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	B = h
	aC = bi
w:
	if aC&65535 == 0 {
		goto x
	}
	aD = B + 2
	C = aD
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if 93 == aE {
		aF = C
		goto z
	}
	if aE != 0 {
		C = C + 2
		goto y
	}
	aF = 0
z:
	if aF != 0 {
		goto A
	}
x:
	bj = 91
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bj)
	if A == 33 {
		goto B
	}
	aG = 0
C:
	am = B + aG
	an = d
j:
	aA = am
	d = an + 2
	goto q
f:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a9 != 0 {
		goto D
	}
	x = 8531673
	m.StepsLeft = b - 1
	Fn7003(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ap = Fn7212(m, x, 61)
	a = m.M
	b = m.StepsLeft
	if ap != x {
		goto E
	}
	W = 0
F:
	if W != 0 {
		au = W
		goto G
	}
D:
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if at == 0 {
		z = l0
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = be
G:
	X = au
	o = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = c + o
	if 8190 <= uint32(o) {
		goto k
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if av == 0 {
		goto k
	}
	bf = base.I32_extend8_s(av)
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(bf)
	X = X + 1
	o = o + 2
	goto H
E:
	y = 0
	S = ap - x
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[24]))))
	if ba != 0 {
		n = y
		goto c
	}
	bb = 0
	T = *(*int32)(unsafe.Add(a, _consts[25]))
	if T == bb {
		n = y
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if aq == 0 {
		n = y
		goto c
	}
	U = aq
	V = T + 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bc = Fn7223(m, x, U, S)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		goto J
	}
	ar = U + S
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bd == 61 {
		goto K
	}
J:
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if as != 0 {
		U = as
		V = V + 4
		goto I
	}
	n = y
c:
	W = n
	goto F
K:
	n = ar + 1
	goto c
k:
	p = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = Y + p
	if 8189 < uint32(o+p) {
		az = aw
		goto M
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(v+p))))
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(ax)
	ay = p + 2
	if ax != 0 {
		p = ay
		goto L
	}
	az = Y + ay
M:
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(bg)
	z = c
	goto b
a:
	m.G0 = c + 16416
	m.StepsLeft = b
	return j
N:
	j = -3
	goto a
l:
	goto N
g:
	am = h + -2
	an = d
	goto j
u:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bW | 256
	bX = 32831
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bX)
	goto g
O:
	bV = 32810
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bV)
	goto g
s:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bT | 256
	if d == c {
		goto P
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(d+-2))))
	if bU == 32810 {
		h = h + 2
		goto r
	}
P:
	goto O
v:
	bS = r & 255
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bS)
	goto g
t:
	aU = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aU)
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bB == aU {
		goto Q
	}
	aV = c + 8224
	m.StepsLeft = b - 1
	aW = Fn1710(m, aV, aV, c+16414, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto h
	}
	if aW != 0 {
		j = aW
		goto a
	}
Q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai != q {
		goto R
	}
	if L&16 != 0 {
		goto S
	}
	if L&768 != 512 {
		goto l
	}
S:
	m.StepsLeft = b - 1
	bD = Fn1711(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	j = bD
	goto a
A:
	bk = 32859
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bk)
	if bh == 0 {
		goto T
	}
	aH = d + 2
U:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	s = aD
	Z = bm
	D = aH
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z&65535 != 91 {
		e = s
		K = Z
		f = D
		goto d
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if bn != 58 {
		I = s
		J = D
		goto e
	}
	k = s
	i = D
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = k + 2
	E = aa
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if 58 == aI {
		F = E
		goto Y
	}
	if aI != 0 {
		E = E + 2
		goto X
	}
	F = 0
Y:
	if F == 0 {
		I = k
		J = i
		goto e
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	if bo != 93 {
		I = k
		J = i
		goto e
	}
	aJ = F - aa
	aK = aJ >> 1
	G = 9205280
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if ab == 0 {
		goto aa
	}
	ac = ab
	ad = aK
	ae = aa
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 0 {
		goto ac
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aL != bp {
		goto ad
	}
	if aL != 0 {
		ac = ac + 1
		ad = ad + -1
		ae = ae + 2
		goto ab
	}
ac:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ab+aK))))
	if bq == 0 {
		goto ae
	}
ad:
	G = G + 8
	goto Z
B:
	aG = -2
	goto C
T:
	bl = 32801
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(bl)
	aH = d + 4
	goto U
m:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bz | 256
	bA = 32861
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(bA)
	am = aT
	an = ah
	goto j
af:
	aT = aS
	ah = ag
	goto m
d:
	bv = K & 255
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bv)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aO != 45 {
		aQ = aO
		goto n
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if aP == 93 {
		aQ = 45
		goto n
	}
	bw = 32813
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bw)
	bx = aP & 255
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bx)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	af = by
	aR = e + 4
	ag = f + 6
ag:
	aS = aR + 2
	if af&65535 != 93 {
		s = aS
		Z = af
		D = ag
		goto V
	}
	goto af
e:
	e = I
	K = 91
	f = J
	goto d
aa:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bu&16 != 0 {
		e = k
		K = 91
		f = i
		goto d
	}
	goto l
ah:
	br = 32826
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(br)
	bs = int32(uint32(G-9205280) >> 3)
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(bs)
	H = i + 4
	aM = k + aJ
	t = aM + 8
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM+6))))
	switch aN + -91 {
	case 0:
		goto ai
	default:
		e = t
		K = aN
		f = H
		goto d
	case 2:
		aT = t
		ah = H
		goto m
	}
ae:
	goto ah
ai:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bt != 58 {
		I = t
		J = H
		goto e
	}
	k = t
	i = H
	goto W
n:
	af = aQ
	aR = e
	ag = f + 2
	goto ag
h:
	m.StepsLeft = b
	return 0
R:
	aj = 0
	if L&32 != 0 {
		j = aj
		goto a
	}
	if L&16384 == 0 {
		goto aj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = ai - q
	aX = 8
	if l != 0 {
		goto ak
	}
	u = 0
o:
	m.StepsLeft = b - 1
	g = Fn7236(m, u)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto i
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g+-4))))
	if bF&3 == 0 {
		goto i
	}
	if u == 0 {
		goto i
	}
	base.MemoryFill(m, g, int32(0), u)
i:
	if g != 0 {
		goto al
	}
	j = -1
	goto a
aj:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = 2
	m.StepsLeft = b - 1
	Fn7200(m, bP+bQ<<(uint(a3)%32)+q<<(uint(a3)%32), ai-q, 4, 465)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto h
	}
	j = aj
	goto a
al:
	a0 = bE + q
	N = a0 << 2
	ak = l
	O = g
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto an
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bH
	a1 = 4
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+N)))
	*(*int32)(unsafe.Add(a, uint32(O+a1))) = bJ
	N = N + a1
	ak = ak + -1
	O = O + 8
	goto am
ak:
	a4 = base.I64_extend_i32_u(l) * base.I64_extend_i32_u(aX)
	aY = base.I32_wrap_i64(a4)
	if uint32(aX|l) < 65536 {
		u = aY
		goto o
	}
	if base.I32_wrap_i64(int64(uint64(a4)>>32)) != 0 {
		goto ao
	}
	aZ = aY
ap:
	u = aZ
	goto o
ao:
	aZ = -1
	goto ap
an:
	m.StepsLeft = b - 1
	Fn7200(m, g, l, 8, 464)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto h
	}
	al = l
	P = a0 << 2
	Q = g
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al != 0 {
		bL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		bM = *(*int32)(unsafe.Add(a, uint32(Q)))
		*(*int32)(unsafe.Add(a, uint32(bL+P))) = bM
		bN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		a2 = 4
		bO = *(*int32)(unsafe.Add(a, uint32(Q+a2)))
		*(*int32)(unsafe.Add(a, uint32(bN+P))) = bO
		al = al + -1
		P = P + a2
		Q = Q + 8
		goto aq
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
	j = aj
	goto a
}
func Fn1808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cr, fb, e, cs, ct, aR, n, aS, aT, L, aU, fc, fd, cu, cv, cw int32
	var cx, N, O, fe, ff, fg, cy, c, cz, cA, aV, o, aW, aX, P, aY int32
	var fh, fi, cB, cC, cD, cE, Q, R, fj, fk, fl, cF, cG, aZ, p, a0 int32
	var a1, S, a2, fm, fn, cH, cI, cJ, cK, T, U, fo, fp, fq, cL, cM int32
	var fr, fs, cN, ft, fu, cO, fv, fw, cP, a3, cQ, a4, z, a5, a6, a7 int32
	var fx, fy, cR, cS, cT, V, W, fz, fA, fB, fC, fD, cU, fE, fF, cV int32
	var a8, cW, a9, A, ba, bb, bc, fG, fH, cX, cY, cZ, X, Y, fI, fJ int32
	var fK, c0, fL, fM, c1, bd, c2, be, B, bf, bg, bh, fN, fO, c3, c4 int32
	var c5, Z, aa, fP, fQ, fR, fS, bi, fT, bj, fU, bk, c6, fV, fW, fX int32
	var c7, fY, fZ, f0, c8, bl, c9, bm, C, bn, bo, bp, f1, f2, da, db int32
	var dc, ab, ac, f3, f4, f5, f6, bq, f7, f8, dd, br, ad, bs, bt, bu int32
	var ae, de, af, ag, f9, ga, gb, gc, df, bv, dg, bw, D, bx, by, bz int32
	var gd, ge, dh, di, dj, ah, ai, gf, gg, gh, gi, dk, bA, aj, bB, bC int32
	var bD, ak, dl, al, am, gj, dm, dn, gk, gl, do, bE, dp, bF, E, bG int32
	var bH, bI, gm, gn, dq, dr, ds, an, ao, gp, gq, gr, gs, dt, bJ, ap int32
	var bK, bL, bM, aq, du, ar, as, gt, dv, gu, gv, dw, dx, bN, q, bO int32
	var bP, at, bQ, gw, gx, dy, dz, dA, dB, au, av, gy, gz, gA, gB, dC int32
	var bR, aw, bS, bT, bU, ax, dD, ay, az, dE, gC, gD, dF, gE, dG, bV int32
	var gF, dH, gG, gH, dI, gI, gJ, bW, dJ, dK, dL, dM, gK, gL, gM, gN int32
	var dN, dO, bX, r, bY, bZ, aA, b0, gO, gP, dP, dQ, dR, dS, aB, aC int32
	var gQ, gR, gS, dT, dU, gT, dV, dW, dX, gU, dY, b1, dZ, d0, gV, d1 int32
	var d2, d3, gW, d4, d5, d6, gX, d7, b2, l, gY, aD, gZ, aE, g0, aF int32
	var g1, b3, s, d8, d9, ea, eb, b4, ec, ed, ee, b5, ef, eg, g2, F int32
	var eh, t, g3, ei, ej, b6, G, g, b7, b8, ek, g4, el, em, en, b9 int32
	var eo, ep, eq, er, es, et, eu, g5, ev, ew, g6, ex, ey, ez, ca, eA int32
	var eB, eC, eD, eE, eF, g7, g8, g9, ha, H, i, cb, hb, hc, u, hd int32
	var he, hf, eG, eH, eI, aG, eJ, cc, hg, I, hh, eK, hi, cd, hj, hk int32
	var aH, j, eL, eM, ce, v, cf, cg, aI, ch, hl, hm, eN, eO, eP, eQ int32
	var aJ, aK, hn, ho, hp, hq, eR, eS, ci, w, cj, ck, aL, cl, hr, hs int32
	var eT, eU, eV, eW, aM, aN, ht, hu, hv, hw, hx, eX, aO, cm, hy, J int32
	var hz, eY, hA, cn, hB, hC, aP, hD, hE, hF, hG, co, hH, hI, x, aQ int32
	var d, eZ, hJ, h, e0, K, hK, e1, hL, cp, hM, cq, hN, hO, hP, e2 int32
	var e3, hQ, e4, f int32
	var k, hR, hS, hT, hU, e5, y, e6, e7, e8, e9, fa, hV, hW, hX int64
	_, _, _, _, _, _, _ = fV, gj, gk, gt, gu, gJ, hF
	cr = 0
	fb = m.G0
	e = fb - 176
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+172)) = cr
	cs = 8556289
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ct == 0 {
		cx = cs
		goto M
	}
	aR = l1 + 1
	n = cs
	aS = 5
	aT = ct
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = aT & 255
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aU == 0 {
		N = n
		O = L
		goto i
	}
	if aS == 0 {
		N = n
		O = L
		goto i
	}
	if aT&255 == aU {
		goto O
	}
	m.StepsLeft = a - 1
	fc = Fn7086(m, L)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fd = Fn7086(m, aU)
	b = m.M
	a = m.StepsLeft
	if fc != fd {
		N = n
		O = L
		goto i
	}
O:
	cu = 1
	cv = n + cu
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if cw != 0 {
		aR = aR + cu
		n = cv
		aS = aS + -1
		aT = cw
		goto N
	}
	cx = cv
M:
	N = cx
	O = 0
i:
	m.StepsLeft = a - 1
	fe = Fn7086(m, O)
	b = m.M
	a = m.StepsLeft
	ff = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	m.StepsLeft = a - 1
	fg = Fn7086(m, ff)
	b = m.M
	a = m.StepsLeft
	if fe-fg != 0 {
		goto P
	}
	cy = 6
Q:
	c = l1 + cy
	cz = 8447208
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cA == 0 {
		cE = cz
		goto R
	}
	aV = c + 1
	o = cz
	aW = 3
	aX = cA
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = aX & 255
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aY == 0 {
		Q = o
		R = P
		goto j
	}
	if aW == 0 {
		Q = o
		R = P
		goto j
	}
	if aX&255 == aY {
		goto T
	}
	m.StepsLeft = a - 1
	fh = Fn7086(m, P)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fi = Fn7086(m, aY)
	b = m.M
	a = m.StepsLeft
	if fh != fi {
		Q = o
		R = P
		goto j
	}
T:
	cB = 1
	cC = o + cB
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	if cD != 0 {
		aV = aV + cB
		o = cC
		aW = aW + -1
		aX = cD
		goto S
	}
	cE = cC
R:
	Q = cE
	R = 0
j:
	m.StepsLeft = a - 1
	fj = Fn7086(m, R)
	b = m.M
	a = m.StepsLeft
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	m.StepsLeft = a - 1
	fl = Fn7086(m, fk)
	b = m.M
	a = m.StepsLeft
	if fj-fl != 0 {
		goto U
	}
	cF = 8550231
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	if cG == 0 {
		cK = cF
		goto V
	}
	aZ = c + 5
	p = cF
	a0 = 10
	a1 = cG
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = a1 & 255
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if a2 == 0 {
		T = p
		U = S
		goto k
	}
	if a0 == 0 {
		T = p
		U = S
		goto k
	}
	if a1&255 == a2 {
		goto X
	}
	m.StepsLeft = a - 1
	fm = Fn7086(m, S)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fn = Fn7086(m, a2)
	b = m.M
	a = m.StepsLeft
	if fm != fn {
		T = p
		U = S
		goto k
	}
X:
	cH = 1
	cI = p + cH
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if cJ != 0 {
		aZ = aZ + cH
		p = cI
		a0 = a0 + -1
		a1 = cJ
		goto W
	}
	cK = cI
V:
	T = cK
	U = 0
k:
	m.StepsLeft = a - 1
	fo = Fn7086(m, U)
	b = m.M
	a = m.StepsLeft
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	m.StepsLeft = a - 1
	fq = Fn7086(m, fp)
	b = m.M
	a = m.StepsLeft
	if fo-fq != 0 {
		cN = 2097152
		goto D
	}
	cL = 0
	m.StepsLeft = a - 1
	cM = Fn7204(m, c+15, cL, 10)
	b = m.M
	a = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if -1 < cM {
		cN = cM
		goto D
	}
	m.StepsLeft = a - 1
	Fn3433(m, 2, 8555421, 0)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	f = cL
b:
	m.G0 = e + 176
	m.StepsLeft = a
	return f
U:
	cP = 8391027
	a3 = 0
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cQ == a3 {
		V = cP
		W = a3
		goto l
	}
	a4 = c + 1
	z = cP
	a5 = cQ
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = a5 & 255
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if a7 != 0 {
		goto Z
	}
	V = z
	W = a6
l:
	m.StepsLeft = a - 1
	fz = Fn7086(m, W)
	b = m.M
	a = m.StepsLeft
	fA = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	m.StepsLeft = a - 1
	fB = Fn7086(m, fA)
	b = m.M
	a = m.StepsLeft
	if fz-fB != 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	fC = Fn7211(m, l2, 97)
	b = m.M
	a = m.StepsLeft
	if fC != 0 {
		cU = 4
		goto ab
	}
	m.StepsLeft = a - 1
	fD = Fn7227(m, l2, 8558098)
	b = m.M
	a = m.StepsLeft
	cU = base.B2i32(fD == 0)
ab:
	m.StepsLeft = a - 1
	fE = Fn582(m, cU)
	b = m.M
	a = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	f = fE
	goto b
P:
	cy = cr
	goto Q
D:
	m.StepsLeft = a - 1
	ft = Fn7211(m, l2, 97)
	b = m.M
	a = m.StepsLeft
	if ft != 0 {
		cO = 4
		goto ac
	}
	m.StepsLeft = a - 1
	fu = Fn7227(m, l2, 8558098)
	b = m.M
	a = m.StepsLeft
	cO = base.B2i32(fu == 0)
ac:
	m.StepsLeft = a - 1
	fv = Fn593(m, cO, cN)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw == 0 {
		f = fv
		goto b
	}
a:
	m.StepsLeft = a
	return 0
aa:
	cV = 8398301
	a8 = 0
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cW == a8 {
		X = cV
		Y = a8
		goto m
	}
	a9 = c + 1
	A = cV
	ba = cW
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = ba & 255
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bc != 0 {
		goto ae
	}
	X = A
	Y = bb
m:
	m.StepsLeft = a - 1
	fI = Fn7086(m, Y)
	b = m.M
	a = m.StepsLeft
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	m.StepsLeft = a - 1
	fK = Fn7086(m, fJ)
	b = m.M
	a = m.StepsLeft
	if fI-fK != 0 {
		goto af
	}
	c0 = 0
	m.StepsLeft = a - 1
	fL = Fn2922(m, 9205900, c0, c0, 8515546)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	f = fL
	goto b
ag:
	V = cS
	W = a3
	goto l
Z:
	if a5&255 == a7 {
		goto ah
	}
	m.StepsLeft = a - 1
	fx = Fn7086(m, a6)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fy = Fn7086(m, a7)
	b = m.M
	a = m.StepsLeft
	if fx != fy {
		V = z
		W = a6
		goto l
	}
ah:
	cR = 1
	cS = z + cR
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if cT != 0 {
		a4 = a4 + cR
		z = cS
		a5 = cT
		goto Y
	}
	goto ag
af:
	c1 = 8398343
	bd = 0
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if c2 == bd {
		Z = c1
		aa = bd
		goto n
	}
	be = c + 1
	B = c1
	bf = c2
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = bf & 255
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bh != 0 {
		goto aj
	}
	Z = B
	aa = bg
n:
	m.StepsLeft = a - 1
	fP = Fn7086(m, aa)
	b = m.M
	a = m.StepsLeft
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	m.StepsLeft = a - 1
	fR = Fn7086(m, fQ)
	b = m.M
	a = m.StepsLeft
	if fP-fR != 0 {
		goto ak
	}
	if l3&128 == 0 {
		goto E
	}
	fS = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if fS&1 != 0 {
		goto E
	}
	if l3&8 == 0 {
		goto c
	}
	bi = 0
	m.StepsLeft = a - 1
	Fn6840(m, bi, 2, 8453862, bi)
	b = m.M
	a = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	f = bi
	goto b
al:
	X = cY
	Y = a8
	goto m
ae:
	if ba&255 == bc {
		goto am
	}
	m.StepsLeft = a - 1
	fG = Fn7086(m, bb)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fH = Fn7086(m, bc)
	b = m.M
	a = m.StepsLeft
	if fG != fH {
		X = A
		Y = bb
		goto m
	}
am:
	cX = 1
	cY = A + cX
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(a9))))
	if cZ != 0 {
		a9 = a9 + cX
		A = cY
		ba = cZ
		goto ad
	}
	goto al
c:
	f = 0
	goto b
ak:
	c8 = 8456430
	bl = 0
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if c9 == bl {
		ab = c8
		ac = bl
		goto o
	}
	bm = c + 1
	C = c8
	bn = c9
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = bn & 255
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bp != 0 {
		goto ao
	}
	ab = C
	ac = bo
o:
	m.StepsLeft = a - 1
	f3 = Fn7086(m, ac)
	b = m.M
	a = m.StepsLeft
	f4 = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	m.StepsLeft = a - 1
	f5 = Fn7086(m, f4)
	b = m.M
	a = m.StepsLeft
	if f3-f5 != 0 {
		goto ap
	}
	if l3&128 == 0 {
		goto F
	}
	f6 = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if f6&1 != 0 {
		goto F
	}
	if l3&8 == 0 {
		goto c
	}
	bq = 0
	m.StepsLeft = a - 1
	Fn6840(m, bq, 2, 8453862, bq)
	b = m.M
	a = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f = bq
	goto b
aq:
	Z = c4
	aa = bd
	goto n
aj:
	if bf&255 == bh {
		goto ar
	}
	m.StepsLeft = a - 1
	fN = Fn7086(m, bg)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fO = Fn7086(m, bh)
	b = m.M
	a = m.StepsLeft
	if fN != fO {
		Z = B
		aa = bg
		goto n
	}
ar:
	c3 = 1
	c4 = B + c3
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(be))))
	if c5 != 0 {
		be = be + c3
		B = c4
		bf = c5
		goto ai
	}
	goto aq
E:
	m.StepsLeft = a - 1
	bj = Fn5424(m, 1, 8)
	b = m.M
	a = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(b, _consts[27]))
	*(*int32)(unsafe.Add(b, uint32(bj))) = bk
	if bk == 0 {
		goto as
	}
	c6 = 0
	m.StepsLeft = a - 1
	fV = Fn2944(m, bk, c6, c6)
	b = m.M
	a = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
at:
	m.StepsLeft = a - 1
	fZ = Fn2922(m, 9205936, bj, 0, 8515694)
	b = m.M
	a = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f = fZ
	goto b
as:
	fX = *(*int32)(unsafe.Add(b, _consts[28]))
	m.StepsLeft = a - 1
	c7 = Fn592(m, 0, 16384, fX)
	b = m.M
	a = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[27])) = c7
	*(*int32)(unsafe.Add(b, uint32(bj))) = c7
	goto at
p:
	d = e + 24
	eZ = 0
	base.MemoryFill(m, d, eZ, int32(144))
	hJ = m.G0
	h = hJ - 64
	m.G0 = h
	m.StepsLeft = a - 1
	e0 = Fn6954(m, x, h)
	b = m.M
	a = m.StepsLeft
	if e0 == eZ {
		goto au
	}
	*(*int32)(unsafe.Add(b, _consts[29])) = e0
	cp = -1
G:
	m.G0 = h + 64
	if cp != 0 {
		goto q
	}
	hM = *(*int32)(unsafe.Add(b, uint32(e)+48))
	if hM&61440 != 49152 {
		goto q
	}
	m.StepsLeft = a - 1
	cq = Fn1804(m, x, 0)
	b = m.M
	a = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if cq == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(cq))) = 9205688
	f = cq
	goto b
e:
	hI = 0
	*(*int32)(unsafe.Add(b, _consts[29])) = 52
	f = hI
	goto b
ap:
	df = 8398429
	bv = 0
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dg == bv {
		ah = df
		ai = bv
		goto r
	}
	bw = c + 1
	D = df
	bx = dg
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = bx & 255
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bz != 0 {
		goto aw
	}
	ah = D
	ai = by
r:
	m.StepsLeft = a - 1
	gf = Fn7086(m, ai)
	b = m.M
	a = m.StepsLeft
	gg = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	m.StepsLeft = a - 1
	gh = Fn7086(m, gg)
	b = m.M
	a = m.StepsLeft
	if gf-gh != 0 {
		goto ax
	}
	gi = 0
	dk = *(*int32)(unsafe.Add(b, _consts[30]))
	bA = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(dk))))
	if aj == gi {
		al = bA
		am = aj
		goto s
	}
	if aj != bA&255 {
		al = bA
		am = aj
		goto s
	}
	bB = dk + 1
	bC = 8468219
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(bC))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if ak == 0 {
		al = bD
		am = ak
		goto s
	}
	dl = 1
	if ak == bD&255 {
		bB = bB + dl
		bC = bC + dl
		goto ay
	}
	al = bD
	am = ak
s:
	if am-al&255 != 0 {
		goto e
	}
	gj = 0
	dm = *(*int32)(unsafe.Add(b, _consts[32]))
	*(*int32)(unsafe.Add(b, _consts[32])) = dm + 1
	if dm != 0 {
		goto e
	}
	dn = 1
	gk = 0
	*(*int32)(unsafe.Add(b, _consts[32])) = dn
	gl = *(*int32)(unsafe.Add(b, _consts[33]))
	x = dn
	aQ = gl
	goto p
az:
	ab = db
	ac = bl
	goto o
ao:
	if bn&255 == bp {
		goto aA
	}
	m.StepsLeft = a - 1
	f1 = Fn7086(m, bo)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f2 = Fn7086(m, bp)
	b = m.M
	a = m.StepsLeft
	if f1 != f2 {
		ab = C
		ac = bo
		goto o
	}
aA:
	da = 1
	db = C + da
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if dc != 0 {
		bm = bm + da
		C = db
		bn = dc
		goto an
	}
	goto az
F:
	f8 = 0
	dd = *(*int32)(unsafe.Add(b, _consts[30]))
	br = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(dd))))
	if ad == f8 {
		af = br
		ag = ad
		goto t
	}
	if ad != br&255 {
		af = br
		ag = ad
		goto t
	}
	bs = dd + 1
	bt = 8468219
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if ae == 0 {
		af = bu
		ag = ae
		goto t
	}
	de = 1
	if ae == bu&255 {
		bs = bs + de
		bt = bt + de
		goto aB
	}
	af = bu
	ag = ae
t:
	if ag-af&255 != 0 {
		goto e
	}
	f9 = int32(*(*uint8)(unsafe.Add(b, _consts[34])))
	if f9 != 0 {
		goto e
	}
	ga = 0
	gb = 1
	*(*uint8)(unsafe.Add(b, _consts[34])) = uint8(gb)
	gc = *(*int32)(unsafe.Add(b, _consts[35]))
	x = ga
	aQ = gc
	goto p
ax:
	do = 8435700
	bE = 0
	dp = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dp == bE {
		an = do
		ao = bE
		goto u
	}
	bF = c + 1
	E = do
	bG = dp
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = bG & 255
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bI != 0 {
		goto aD
	}
	an = E
	ao = bH
u:
	m.StepsLeft = a - 1
	gp = Fn7086(m, ao)
	b = m.M
	a = m.StepsLeft
	gq = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	m.StepsLeft = a - 1
	gr = Fn7086(m, gq)
	b = m.M
	a = m.StepsLeft
	if gp-gr != 0 {
		goto aE
	}
	gs = 0
	dt = *(*int32)(unsafe.Add(b, _consts[30]))
	bJ = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(dt))))
	if ap == gs {
		ar = bJ
		as = ap
		goto v
	}
	if ap != bJ&255 {
		ar = bJ
		as = ap
		goto v
	}
	bK = dt + 1
	bL = 8468219
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(bL))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(bK))))
	if aq == 0 {
		ar = bM
		as = aq
		goto v
	}
	du = 1
	if aq == bM&255 {
		bK = bK + du
		bL = bL + du
		goto aF
	}
	ar = bM
	as = aq
v:
	if as-ar&255 != 0 {
		goto e
	}
	gt = 0
	dv = *(*int32)(unsafe.Add(b, _consts[36]))
	*(*int32)(unsafe.Add(b, _consts[36])) = dv + 1
	if dv != 0 {
		goto e
	}
	gu = 0
	*(*int32)(unsafe.Add(b, _consts[36])) = 1
	gv = *(*int32)(unsafe.Add(b, _consts[37]))
	x = 2
	aQ = gv
	goto p
aG:
	ah = di
	ai = bv
	goto r
aw:
	if bx&255 == bz {
		goto aH
	}
	m.StepsLeft = a - 1
	gd = Fn7086(m, by)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ge = Fn7086(m, bz)
	b = m.M
	a = m.StepsLeft
	if gd != ge {
		ah = D
		ai = by
		goto r
	}
aH:
	dh = 1
	di = D + dh
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if dj != 0 {
		bw = bw + dh
		D = di
		bx = dj
		goto av
	}
	goto aG
aE:
	dw = 8556057
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dx == 0 {
		dB = dw
		goto aI
	}
	bN = c + 1
	q = dw
	bO = 2
	bP = dx
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = bP & 255
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if bQ == 0 {
		au = q
		av = at
		goto w
	}
	if bO == 0 {
		au = q
		av = at
		goto w
	}
	if bP&255 == bQ {
		goto aK
	}
	m.StepsLeft = a - 1
	gw = Fn7086(m, at)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gx = Fn7086(m, bQ)
	b = m.M
	a = m.StepsLeft
	if gw != gx {
		au = q
		av = at
		goto w
	}
aK:
	dy = 1
	dz = q + dy
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(bN))))
	if dA != 0 {
		bN = bN + dy
		q = dz
		bO = bO + -1
		bP = dA
		goto aJ
	}
	dB = dz
aI:
	au = dB
	av = 0
w:
	m.StepsLeft = a - 1
	gy = Fn7086(m, av)
	b = m.M
	a = m.StepsLeft
	gz = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	m.StepsLeft = a - 1
	gA = Fn7086(m, gz)
	b = m.M
	a = m.StepsLeft
	if gy-gA != 0 {
		goto aL
	}
	gB = 0
	dC = *(*int32)(unsafe.Add(b, _consts[30]))
	bR = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(dC))))
	if aw == gB {
		ay = bR
		az = aw
		goto x
	}
	if aw != bR&255 {
		ay = bR
		az = aw
		goto x
	}
	bS = dC + 1
	bT = 8468219
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(bT))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(bS))))
	if ax == 0 {
		ay = bU
		az = ax
		goto x
	}
	dD = 1
	if ax == bU&255 {
		bS = bS + dD
		bT = bT + dD
		goto aM
	}
	ay = bU
	az = ax
x:
	if az-ay&255 == 0 {
		goto aN
	}
	if l3&8 == 0 {
		goto c
	}
	dE = 0
	m.StepsLeft = a - 1
	Fn6840(m, dE, 2, 8526230, dE)
	b = m.M
	a = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto c
aO:
	an = dr
	ao = bE
	goto u
aD:
	if bG&255 == bI {
		goto aP
	}
	m.StepsLeft = a - 1
	gm = Fn7086(m, bH)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gn = Fn7086(m, bI)
	b = m.M
	a = m.StepsLeft
	if gm != gn {
		an = E
		ao = bH
		goto u
	}
aP:
	dq = 1
	dr = E + dq
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(bF))))
	if ds != 0 {
		bF = bF + dq
		E = dr
		bG = ds
		goto aC
	}
	goto aO
aL:
	dN = 8556033
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dO == 0 {
		dS = dN
		goto aQ
	}
	bX = c + 1
	r = dN
	bY = 6
	bZ = dO
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = bZ & 255
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if b0 == 0 {
		aB = r
		aC = aA
		goto y
	}
	if bY == 0 {
		aB = r
		aC = aA
		goto y
	}
	if bZ&255 == b0 {
		goto aS
	}
	m.StepsLeft = a - 1
	gO = Fn7086(m, aA)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gP = Fn7086(m, b0)
	b = m.M
	a = m.StepsLeft
	if gO != gP {
		aB = r
		aC = aA
		goto y
	}
aS:
	dP = 1
	dQ = r + dP
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(bX))))
	if dR != 0 {
		bX = bX + dP
		r = dQ
		bY = bY + -1
		bZ = dR
		goto aR
	}
	dS = dQ
aQ:
	aB = dS
	aC = 0
y:
	m.StepsLeft = a - 1
	gQ = Fn7086(m, aC)
	b = m.M
	a = m.StepsLeft
	gR = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	m.StepsLeft = a - 1
	gS = Fn7086(m, gR)
	b = m.M
	a = m.StepsLeft
	if gQ-gS != 0 {
		goto aT
	}
	dT = 114
	m.StepsLeft = a - 1
	dU = Fn7212(m, l2, dT)
	b = m.M
	a = m.StepsLeft
	gT = int32(*(*uint8)(unsafe.Add(b, uint32(dU))))
	if gT == dT {
		goto aU
	}
	dV = 0
aV:
	if dV != 0 {
		goto H
	}
	dW = 43
	m.StepsLeft = a - 1
	dX = Fn7212(m, l2, dW)
	b = m.M
	a = m.StepsLeft
	gU = int32(*(*uint8)(unsafe.Add(b, uint32(dX))))
	if gU == dW {
		goto aW
	}
	dY = 0
aX:
	if dY != 0 {
		goto H
	}
	b1 = 0
aY:
	dZ = 119
	m.StepsLeft = a - 1
	d0 = Fn7212(m, l2, dZ)
	b = m.M
	a = m.StepsLeft
	gV = int32(*(*uint8)(unsafe.Add(b, uint32(d0))))
	if gV == dZ {
		goto aZ
	}
	d1 = 0
a0:
	if d1 != 0 {
		goto I
	}
	d2 = 43
	m.StepsLeft = a - 1
	d3 = Fn7212(m, l2, d2)
	b = m.M
	a = m.StepsLeft
	gW = int32(*(*uint8)(unsafe.Add(b, uint32(d3))))
	if gW == d2 {
		goto a1
	}
	d4 = 0
a2:
	if d4 != 0 {
		goto I
	}
	d5 = 97
	m.StepsLeft = a - 1
	d6 = Fn7212(m, l2, d5)
	b = m.M
	a = m.StepsLeft
	gX = int32(*(*uint8)(unsafe.Add(b, uint32(d6))))
	if gX == d5 {
		goto a3
	}
	d7 = 0
a4:
	if d7 == 0 {
		b2 = b1
		goto a5
	}
I:
	b2 = b1 | 2
a5:
	l = c + 6
	if l&3 == 0 {
		s = l
		goto f
	}
	gY = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if gY != 0 {
		goto a6
	}
	eh = l - l
a7:
	m.StepsLeft = a - 1
	t = Fn5426(m, l, eh)
	b = m.M
	a = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	ei = 8550085
	ej = int32(*(*int8)(unsafe.Add(b, _consts[38])))
	b6 = ej & 255
	if b6 != 0 {
		goto a8
	}
	i = t
d:
	if i != 0 {
		goto a9
	}
	cb = 0
	m.StepsLeft = a - 1
	Fn5351(m, cb, 8508092, cb)
	b = m.M
	a = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, t)
	b = m.M
	a = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	f = cb
	goto b
aN:
	if l3&128 == 0 {
		goto J
	}
	gD = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if gD&1 != 0 {
		goto J
	}
	if l3&8 == 0 {
		goto c
	}
	dF = 0
	m.StepsLeft = a - 1
	Fn6840(m, dF, 2, 8453862, dF)
	b = m.M
	a = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto c
J:
	dG = c + 3
	m.StepsLeft = a - 1
	bV = Fn7204(m, dG, e+24, 10)
	b = m.M
	a = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if dH == dG {
		goto ba
	}
	gG = int32(*(*uint8)(unsafe.Add(b, uint32(dH))))
	if gG == 0 {
		goto bb
	}
ba:
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8535153, 0)
	b = m.M
	a = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto c
bb:
	dI = 3
	if bV < 0 {
		goto bc
	}
	if bV < dI {
		goto bd
	}
bc:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = dI
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8513365, e+16)
	b = m.M
	a = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto c
bd:
	*(*int32)(unsafe.Add(b, _consts[29])) = 52
	gJ = 0
	bW = *(*int32)(unsafe.Add(b, _consts[29]))
	dJ = *(*int32)(unsafe.Add(b, _consts[39]))
	if dJ != 0 {
		dL = dJ
		goto be
	}
	dK = 28034768
	*(*int32)(unsafe.Add(b, _consts[39])) = dK
	dL = dK
be:
	if 76 < uint32(bW) {
		goto bf
	}
	dM = bW
bg:
	gK = int32(*(*uint16)(unsafe.Add(b, uint32(dM<<1)+uint32(_consts[40]))))
	gL = *(*int32)(unsafe.Add(b, uint32(dL)+20))
	m.StepsLeft = a - 1
	gM = Fn7088(m, gK+10414028, gL)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = gM
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = bW
	*(*int32)(unsafe.Add(b, uint32(e))) = bV
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8434602, e)
	b = m.M
	a = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto c
bf:
	dM = 0
	goto bg
aT:
	co = 0
	m.StepsLeft = a - 1
	Fn6840(m, co, 2, 8508118, co)
	b = m.M
	a = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	f = co
	goto b
H:
	b1 = 1
	goto aY
aU:
	dV = dU
	goto aV
aW:
	dY = dX
	goto aX
aZ:
	d1 = d0
	goto a0
a1:
	d4 = d3
	goto a2
a3:
	d7 = d6
	goto a4
a9:
	m.StepsLeft = a - 1
	u = Fn2969(m, i+10, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if u != 0 {
		goto bh
	}
	m.StepsLeft = a - 1
	Fn5416(m, t)
	b = m.M
	a = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto c
g:
	eh = F - l
	goto a7
f:
	d8 = s + -5
	d9 = s + -4
bi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ea = 4
	eb = d8 + ea
	b4 = d9 + ea
	ec = *(*int32)(unsafe.Add(b, uint32(b4)))
	ed = -2139062144
	if (16843008-ec|ec)&ed == ed {
		d8 = eb
		d9 = b4
		goto bi
	}
	ee = eb
	b5 = b4
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ef = 1
	eg = ee + ef
	g2 = int32(*(*uint8)(unsafe.Add(b, uint32(b5))))
	if g2 != 0 {
		ee = eg
		b5 = b5 + ef
		goto bj
	}
	F = eg
	goto g
a6:
	aD = c + 7
	if aD&3 == 0 {
		s = aD
		goto f
	}
	gZ = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if gZ == 0 {
		F = aD
		goto g
	}
	aE = c + 8
	if aE&3 == 0 {
		s = aE
		goto f
	}
	g0 = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if g0 == 0 {
		F = aE
		goto g
	}
	aF = c + 9
	if aF&3 == 0 {
		s = aF
		goto f
	}
	g1 = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if g1 == 0 {
		F = aF
		goto g
	}
	b3 = c + 10
	if b3&3 != 0 {
		F = b3
		goto g
	}
	s = b3
	goto f
a8:
	G = 0
	m.StepsLeft = a - 1
	g = Fn7211(m, t, ej)
	b = m.M
	a = m.StepsLeft
	if g == G {
		H = G
		goto h
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, _consts[41])))
	if b7 != 0 {
		goto bk
	}
	i = g
	goto d
h:
	i = H
	goto d
bk:
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if b8 == 0 {
		H = G
		goto h
	}
	ek = int32(*(*uint8)(unsafe.Add(b, _consts[42])))
	if ek != 0 {
		goto bl
	}
	g4 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	el = 8
	em = g4<<(uint(el)%32) | b8
	en = b6<<(uint(el)%32) | b7
	if em != en {
		goto bm
	}
	i = g
	goto d
bl:
	eu = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	if eu == 0 {
		H = G
		goto h
	}
	g5 = int32(*(*uint8)(unsafe.Add(b, _consts[43])))
	if g5 != 0 {
		goto bn
	}
	ev = 8
	ew = 16
	g6 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	ex = 24
	ey = eu<<(uint(ev)%32) | b8<<(uint(ew)%32) | g6<<(uint(ex)%32)
	ez = b7<<(uint(ew)%32) | b6<<(uint(ex)%32) | ek<<(uint(ev)%32)
	if ey != ez {
		goto bo
	}
	i = g
	goto d
bm:
	b9 = g
	eo = em
bp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ep = b9 + 1
	eq = int32(*(*uint8)(unsafe.Add(b, uint32(b9+2))))
	er = eq & 255
	if er == 0 {
		goto bq
	}
	es = eo<<8&65280 | er
	if es != en {
		b9 = ep
		eo = es
		goto bp
	}
bq:
	if eq&255 != 0 {
		goto br
	}
	et = 0
bs:
	i = et
	goto d
br:
	et = ep
	goto bs
bn:
	g7 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+3)))
	if g7 == 0 {
		H = G
		goto h
	}
	g8 = int32(*(*uint8)(unsafe.Add(b, _consts[44])))
	if g8 != 0 {
		goto bt
	}
	m.StepsLeft = a - 1
	g9 = Fn7231(m, g, ei)
	b = m.M
	a = m.StepsLeft
	i = g9
	goto d
bo:
	ca = g
	eA = ey
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eB = ca + 1
	eC = int32(*(*uint8)(unsafe.Add(b, uint32(ca+3))))
	eD = eC & 255
	if eD == 0 {
		goto bv
	}
	eE = (eA | eD) << 8
	if eE != ez {
		ca = eB
		eA = eE
		goto bu
	}
bv:
	if eC&255 != 0 {
		goto bw
	}
	eF = 0
bx:
	i = eF
	goto d
bw:
	eF = eB
	goto bx
bt:
	m.StepsLeft = a - 1
	ha = Fn7232(m, g, ei)
	b = m.M
	a = m.StepsLeft
	H = ha
	goto h
bh:
	hf = 0
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(hf)
	eG = 1
	eH = t + eG
	eI = 8556314
	aG = e + 172
	if eH != 0 {
		cc = eH
		goto K
	}
	eJ = *(*int32)(unsafe.Add(b, uint32(aG)))
	if eJ != 0 {
		cc = eJ
		goto K
	}
	aH = 0
z:
	j = aH
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto bz
	}
	eL = 8550096
	eM = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if eM == 0 {
		eQ = eL
		goto bA
	}
	ce = j + 1
	v = eL
	cf = 4
	cg = eM
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = cg & 255
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ch == 0 {
		aJ = v
		aK = aI
		goto A
	}
	if cf == 0 {
		aJ = v
		aK = aI
		goto A
	}
	if cg&255 == ch {
		goto bC
	}
	m.StepsLeft = a - 1
	hl = Fn7086(m, aI)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	hm = Fn7086(m, ch)
	b = m.M
	a = m.StepsLeft
	if hl != hm {
		aJ = v
		aK = aI
		goto A
	}
bC:
	eN = 1
	eO = v + eN
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(ce))))
	if eP != 0 {
		ce = ce + eN
		v = eO
		cf = cf + -1
		cg = eP
		goto bB
	}
	eQ = eO
bA:
	aJ = eQ
	aK = 0
A:
	m.StepsLeft = a - 1
	hn = Fn7086(m, aK)
	b = m.M
	a = m.StepsLeft
	ho = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	m.StepsLeft = a - 1
	hp = Fn7086(m, ho)
	b = m.M
	a = m.StepsLeft
	if hn-hp != 0 {
		goto bD
	}
	m.StepsLeft = a - 1
	Fn1809(m, u, j+5, 1, 0)
	b = m.M
	a = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
L:
	eX = 8556314
	aO = e + 172
	cm = *(*int32)(unsafe.Add(b, uint32(aO)))
	if cm != 0 {
		goto bE
	}
	aP = 0
B:
	j = aP
	goto by
K:
	m.StepsLeft = a - 1
	hg = Fn7229(m, cc, eI)
	b = m.M
	a = m.StepsLeft
	I = cc + hg
	hh = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if hh == 0 {
		eK = 0
		*(*int32)(unsafe.Add(b, uint32(aG))) = eK
		aH = eK
		goto z
	}
	m.StepsLeft = a - 1
	hi = Fn7216(m, I, eI)
	b = m.M
	a = m.StepsLeft
	cd = I + hi
	hj = int32(*(*uint8)(unsafe.Add(b, uint32(cd))))
	if hj != 0 {
		hk = 0
		*(*uint8)(unsafe.Add(b, uint32(cd))) = uint8(hk)
		*(*int32)(unsafe.Add(b, uint32(aG))) = cd + 1
		aH = I
		goto z
	}
	*(*int32)(unsafe.Add(b, uint32(aG))) = 0
	aH = I
	goto z
bz:
	m.StepsLeft = a - 1
	Fn5416(m, t)
	b = m.M
	a = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	hE = *(*int32)(unsafe.Add(b, _consts[4]))
	if hE == 0 {
		f = u
		goto b
	}
	m.StepsLeft = a - 1
	hF = Fn2924(m, u, 3)
	b = m.M
	a = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	goto c
bD:
	eR = 8550055
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if eS == 0 {
		eW = eR
		goto bF
	}
	ci = j + 1
	w = eR
	cj = 5
	ck = eS
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = ck & 255
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if cl == 0 {
		aM = w
		aN = aL
		goto C
	}
	if cj == 0 {
		aM = w
		aN = aL
		goto C
	}
	if ck&255 == cl {
		goto bH
	}
	m.StepsLeft = a - 1
	hr = Fn7086(m, aL)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	hs = Fn7086(m, cl)
	b = m.M
	a = m.StepsLeft
	if hr != hs {
		aM = w
		aN = aL
		goto C
	}
bH:
	eT = 1
	eU = w + eT
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(ci))))
	if eV != 0 {
		ci = ci + eT
		w = eU
		cj = cj + -1
		ck = eV
		goto bG
	}
	eW = eU
bF:
	aM = eW
	aN = 0
C:
	m.StepsLeft = a - 1
	ht = Fn7086(m, aN)
	b = m.M
	a = m.StepsLeft
	hu = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	m.StepsLeft = a - 1
	hv = Fn7086(m, hu)
	b = m.M
	a = m.StepsLeft
	if ht-hv != 0 {
		goto bI
	}
	m.StepsLeft = a - 1
	Fn1809(m, u, j+6, 0, 1)
	b = m.M
	a = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto L
bI:
	m.StepsLeft = a - 1
	Fn1809(m, u, j, b2&eG, b2&2)
	b = m.M
	a = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto L
bE:
	m.StepsLeft = a - 1
	hy = Fn7229(m, cm, eX)
	b = m.M
	a = m.StepsLeft
	J = cm + hy
	hz = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if hz == 0 {
		eY = 0
		*(*int32)(unsafe.Add(b, uint32(aO))) = eY
		aP = eY
		goto B
	}
	m.StepsLeft = a - 1
	hA = Fn7216(m, J, eX)
	b = m.M
	a = m.StepsLeft
	cn = J + hA
	hB = int32(*(*uint8)(unsafe.Add(b, uint32(cn))))
	if hB != 0 {
		hC = 0
		*(*uint8)(unsafe.Add(b, uint32(cn))) = uint8(hC)
		*(*int32)(unsafe.Add(b, uint32(aO))) = cn + 1
		aP = J
		goto B
	}
	*(*int32)(unsafe.Add(b, uint32(aO))) = 0
	aP = J
	goto B
q:
	if aQ == 0 {
		goto bJ
	}
	m.StepsLeft = a - 1
	hO = Fn2832(m, aQ, l2)
	b = m.M
	a = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	f = hO
	goto b
au:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = k
	hR = *(*int64)(unsafe.Add(b, uint32(h)+24))
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(h)+8))
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(d))) = hT
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(d)+56)) = k
	hU = *(*int64)(unsafe.Add(b, uint32(h)+32))
	*(*int64)(unsafe.Add(b, uint32(d)+48)) = hU
	*(*int64)(unsafe.Add(b, uint32(d)+64)) = k
	K = 0
	*(*int32)(unsafe.Add(b, uint32(d)+100)) = K
	*(*int32)(unsafe.Add(b, uint32(d)+84)) = K
	e5 = *(*int64)(unsafe.Add(b, uint32(h)+56))
	y = 1000000000
	e6 = base.I64_div_u_s(e5, y)
	*(*int64)(unsafe.Add(b, uint32(d)+104)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(h)+48))
	e8 = base.I64_div_u_s(e7, y)
	*(*int64)(unsafe.Add(b, uint32(d)+88)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(h)+40))
	fa = base.I64_div_u_s(e9, y)
	*(*int64)(unsafe.Add(b, uint32(d)+72)) = fa
	hV = e9 - fa*y
	*(*uint32)(unsafe.Add(b, uint32(d)+80)) = uint32(hV)
	hW = e7 - e8*y
	*(*uint32)(unsafe.Add(b, uint32(d)+96)) = uint32(hW)
	hX = e5 - e6*y
	*(*uint32)(unsafe.Add(b, uint32(d)+112)) = uint32(hX)
	*(*int32)(unsafe.Add(b, uint32(d)+140)) = K
	*(*int64)(unsafe.Add(b, uint32(d)+132)) = k
	*(*int64)(unsafe.Add(b, uint32(d)+124)) = k
	*(*int64)(unsafe.Add(b, uint32(d)+116)) = k
	hK = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	e1 = (hK + -2) & 255
	if 5 < uint32(e1) {
		cp = K
		goto G
	}
	hL = *(*int32)(unsafe.Add(b, uint32(e1<<2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(b, uint32(e+48))) = hL
	cp = K
	goto G
bJ:
	e2 = 0
	m.StepsLeft = a - 1
	e3 = Fn2829(m, x, l2, e2, e2)
	b = m.M
	a = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if e3 != 0 {
		f = e3
		goto b
	}
	m.StepsLeft = a - 1
	Fn7026(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e4 = Fn6950(m, x)
	b = m.M
	a = m.StepsLeft
	if e4 != 0 {
		goto bK
	}
bL:
	goto c
bK:
	*(*int32)(unsafe.Add(b, _consts[29])) = e4
	goto bL
}
func Fn1856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, c, al, am, J, an, v, a0, ao, K, ap, w, a1, aq, ar, L int32
	var as, h, a2, N, at, a3, a4, a5, a6, a7, x, a8, au, O, a9, ba int32
	var bb, P, av, i, bc, Q, aw, bd, be, bf, bg, bh, y, bi, ax, z int32
	var e, A, bj, bk, bl, j, bm, R, ay, bn, bo, bp, bq, br, B, bs int32
	var C, S, az, bt, aA, r, aB, bu, bv, bw, bx, aC, o, T, aD, by int32
	var aE, s, aF, bz, bA, bB, D, bC, U, bD, aG, bE, bF, V, W, f int32
	var X, bG, Y, g, k, bH, p, bI, Z, aa, aH, bJ, q, bK, E, ab int32
	var bL, aI, bM, bN, aJ, bO, bP, bQ, aK, aL, bR, t, ac, aM, aN, bS int32
	var u, bT, bU, bV, bW, bX, bY, aO, bZ, ad, aP, b0, b1, b2, b3, b4 int32
	var ae, aQ, l, b5, af, aR, b6, b7, b8, b9, ca, F, ag, aS, n, cb int32
	var ah, aT, cc, cd, ce, cf, cg, G, ch, ai, ci, H, aj, cj, aU, ck int32
	var cl, aV, cm, I, ak, cn, aW, co, cp, aX, cq, aY, cr, cs, ct, cu int32
	var cv, cw, d int32
	var cx int64
	aZ = m.G0
	c = aZ - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if l0 != 0 {
		goto O
	}
	if l2 != 0 {
		goto P
	}
	d = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
O:
	if l2 != 0 {
		goto Q
	}
	if l1 != 0 {
		goto R
	}
	d = 0
	goto b
P:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	d = al
	goto b
z:
	m.StepsLeft = b - 1
	Fn1855(m, l0, o, l3)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	d = 3
	goto b
A:
	if l1&16 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if H == 0 {
		goto e
	}
	aj = l0 + 60
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cj == 0 {
		goto S
	}
	if H == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aU == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1868(m, H, aU, H, aj)
	a = m.M
	b = m.StepsLeft
e:
	if l1&32 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if I == 0 {
		goto f
	}
	ak = l0 + 68
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cn == 0 {
		goto T
	}
	if I == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aW == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1868(m, I, aW, I, ak)
	a = m.M
	b = m.StepsLeft
f:
	aY = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cr != 0 {
		d = aY
		goto b
	}
	m.StepsLeft = b - 1
	cs = Fn1864(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto U
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1855(m, l0, cu, l3)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	d = 3
	goto b
B:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ae == 0 {
		goto n
	}
	if uint32(aQ) <= uint32(ae) {
		goto n
	}
	l = ae + 2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aQ) <= uint32(l) {
		goto n
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l+-2))))
	if b5 != 37 {
		goto W
	}
	af = 1
	aR = int32(*(*int8)(unsafe.Add(a, uint32(l+-1))))
	if uint32((aR+-97)&255) < 6 {
		F = af
		goto h
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((b6+-97)&255) < 6 {
		F = af
		goto h
	}
	m.StepsLeft = b - 1
	b7 = Fn1845(m, aR)
	a = m.M
	b = m.StepsLeft
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	b9 = Fn1845(m, b8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ca = Fn1854(m, b7<<4+b9)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		F = af
		goto h
	}
W:
	l = l + 1
	goto V
C:
	if l2 == 0 {
		goto A
	}
	goto B
R:
	C = 0
	if l1&1 == C {
		o = C
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S == 0 {
		o = C
		goto i
	}
	az = l0 + 4
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bt == 0 {
		goto X
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(aA) <= uint32(S) {
		goto D
	}
	r = S
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aA) <= uint32(r) {
		goto D
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 25 < uint32((aB+-65)&255) {
		goto Z
	}
	bu = aB | 32
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bu)
Z:
	r = r + 1
	goto Y
Q:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J == am {
		goto o
	}
	if uint32(an) <= uint32(J) {
		goto o
	}
	v = J
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(an) <= uint32(v) {
		goto o
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 25 < uint32((a0+-65)&255) {
		v = v + 1
		goto aa
	}
	ao = 1
ab:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K == 0 {
		goto p
	}
	if uint32(ap) <= uint32(K) {
		goto p
	}
	w = K
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ap) <= uint32(w) {
		goto p
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 25 < uint32((a1+-65)&255) {
		w = w + 1
		goto ac
	}
	aq = 1
ad:
	if ao != 0 {
		goto ae
	}
	ar = 4
af:
	if aq != 0 {
		au = ar
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L == 0 {
		goto q
	}
	if uint32(as) <= uint32(L) {
		goto q
	}
	h = L + 2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(as) <= uint32(h) {
		goto q
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h+-2))))
	if a2 != 37 {
		goto ah
	}
	N = 1
	at = int32(*(*int8)(unsafe.Add(a, uint32(h+-1))))
	if uint32((at+-97)&255) < 6 {
		x = N
		goto j
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((a3+-97)&255) < 6 {
		x = N
		goto j
	}
	m.StepsLeft = b - 1
	a4 = Fn1845(m, at)
	a = m.M
	b = m.StepsLeft
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	m.StepsLeft = b - 1
	a6 = Fn1845(m, a5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn1854(m, a4<<4+a6)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		x = N
		goto j
	}
ah:
	h = h + 1
	goto ag
o:
	ao = 0
	goto ab
p:
	aq = 0
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	ar = 5
	goto af
F:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if O == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(a9-O) < 2 {
		goto r
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ba != 48 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb | 64
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P == 0 {
		goto s
	}
	if uint32(av) <= uint32(P) {
		goto s
	}
	i = P + 2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(av) <= uint32(i) {
		goto s
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i+-2))))
	if bc != 37 {
		goto aj
	}
	Q = 1
	aw = int32(*(*int8)(unsafe.Add(a, uint32(i+-1))))
	if uint32((aw+-97)&255) < 6 {
		y = Q
		goto k
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((bd+-97)&255) < 6 {
		y = Q
		goto k
	}
	m.StepsLeft = b - 1
	be = Fn1845(m, aw)
	a = m.M
	b = m.StepsLeft
	bf = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	m.StepsLeft = b - 1
	bg = Fn1845(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bh = Fn1854(m, be<<4+bg)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		y = Q
		goto k
	}
aj:
	i = i + 1
	goto ai
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = au
	goto F
ak:
	if x == 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = a8 | 4
	goto E
j:
	goto ak
q:
	x = 0
	goto j
G:
	ax = l0 + 48
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(ax)))
	if z == 0 {
		goto C
	}
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	if e == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(A) <= uint32(e) {
		goto t
	}
	switch e ^ -1 + A {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
u:
	if e == 0 {
		goto v
	}
	if uint32(A) <= uint32(e) {
		goto v
	}
	j = e + 2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(A) <= uint32(j) {
		goto v
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j+-2))))
	if bm != 37 {
		goto ap
	}
	R = 1
	ay = int32(*(*int8)(unsafe.Add(a, uint32(j+-1))))
	if uint32((ay+-97)&255) < 6 {
		B = R
		goto l
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((bn+-97)&255) < 6 {
		B = R
		goto l
	}
	m.StepsLeft = b - 1
	bo = Fn1845(m, ay)
	a = m.M
	b = m.StepsLeft
	bp = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	bq = Fn1845(m, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	br = Fn1854(m, bo<<4+bq)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		B = R
		goto l
	}
ap:
	j = j + 1
	goto ao
aq:
	if y == 0 {
		goto G
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi | 2
	goto G
k:
	goto aq
s:
	y = 0
	goto k
t:
	ax = z + 8
	goto al
w:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bs | 8
	goto B
an:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bk != 46 {
		goto u
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bl == 46 {
		goto w
	}
	goto u
am:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bj != 46 {
		goto u
	}
	goto w
ar:
	if B == 0 {
		goto t
	}
	goto w
l:
	goto ar
v:
	B = 0
	goto l
i:
	if l1&4 == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if T == 0 {
		goto as
	}
	aD = l0 + 36
	by = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if by == 0 {
		goto at
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(aE) <= uint32(T) {
		goto H
	}
	s = T
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aE) <= uint32(s) {
		goto H
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 25 < uint32((aF+-65)&255) {
		goto av
	}
	bz = aF | 32
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bz)
av:
	s = s + 1
	goto au
X:
	m.StepsLeft = b - 1
	bv = Fn1860(m, l0, az, l3)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1855(m, l0, 0, l3)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = 3
	goto b
ax:
	o = C
	goto i
D:
	goto ax
aw:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	o = aC
	goto i
a:
	m.StepsLeft = b
	return 0
c:
	if l1&64 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bH == 0 {
		goto ay
	}
	if g == k {
		goto d
	}
	p = g
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(p) {
		goto I
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bI != 48 {
		goto I
	}
	p = p + 1
	goto az
as:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bC != 0 {
		goto c
	}
	U = l0 + 20
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bD == 0 {
		goto aA
	}
	if D == 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if aG == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1868(m, D, aG, D, U)
	a = m.M
	b = m.StepsLeft
x:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(W) <= uint32(V) {
		goto c
	}
	f = V
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(W) <= uint32(f) {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 25 < uint32((X+-65)&255) {
		goto aC
	}
	bG = X | 32
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bG)
	Y = f
J:
	f = Y + 1
	goto aB
K:
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cx
	goto c
at:
	m.StepsLeft = b - 1
	bA = Fn1860(m, l0+32, aD, l3)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o | 4
	goto K
H:
	goto K
aA:
	m.StepsLeft = b - 1
	bE = Fn1862(m, l0+16, U, l3)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o | 4
	goto x
aC:
	if X&255 != 37 {
		Y = f
		goto J
	}
	if uint32(W) <= uint32(f+3) {
		goto c
	}
	Y = f + 2
	goto J
d:
	if l1&2 == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		goto g
	}
	ab = l0 + 12
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bL == 0 {
		goto aD
	}
	if E == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aI == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1868(m, E, aI, E, ab)
	a = m.M
	b = m.StepsLeft
g:
	if l1&8 == 0 {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bP != 0 {
		aK = 0
		goto aE
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aK = base.B2i32(bQ == 0)
aE:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bR != 0 {
		goto aF
	}
	u = aL
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	bT = Fn1862(m, u, u+4, l3)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto aI
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	u = bV
	goto aG
ay:
	if g == k {
		goto d
	}
	q = g
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(q) {
		goto L
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bK != 48 {
		goto L
	}
	q = q + 1
	goto aJ
aK:
	if uint32(Z) <= uint32(g) {
		goto d
	}
	aa = k - Z
	if aa == 0 {
		goto aL
	}
	base.MemoryCopy(m, g, Z, aa)
aL:
	aH = g + aa
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aH
	goto d
I:
	Z = p - base.B2i32(p == k)
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q - base.B2i32(q == k)
	goto d
L:
	goto aM
aD:
	m.StepsLeft = b - 1
	bM = Fn1862(m, l0+8, ab, l3)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bM != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1855(m, l0, aJ, l3)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = 3
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ | 2
	goto g
M:
	aP = 3
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	b1 = Fn1842(m, l0, aK, base.B2i32(b0 == 1)|int32(uint32(ad&8)>>(uint(aP)%32)), l3)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn1855(m, l0, ad, l3)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = aP
	goto b
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = bZ
	goto M
aF:
	t = aL
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto aP
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	aM = t + 4
	if ac == 0 {
		goto N
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1868(m, ac, aN, ac, aM)
	a = m.M
	b = m.StepsLeft
N:
	bS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	t = bS
	goto aQ
aH:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = bY | 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	ad = aO
	goto M
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1855(m, l0, bW, l3)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = 3
	goto b
aO:
	m.StepsLeft = b - 1
	Fn1853(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto C
aR:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ag == 0 {
		goto y
	}
	if uint32(aS) <= uint32(ag) {
		goto y
	}
	n = ag + 2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS) <= uint32(n) {
		goto y
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(n+-2))))
	if cb != 37 {
		goto aT
	}
	ah = 1
	aT = int32(*(*int8)(unsafe.Add(a, uint32(n+-1))))
	if uint32((aT+-97)&255) < 6 {
		G = ah
		goto m
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((cc+-97)&255) < 6 {
		G = ah
		goto m
	}
	m.StepsLeft = b - 1
	cd = Fn1845(m, aT)
	a = m.M
	b = m.StepsLeft
	ce = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	m.StepsLeft = b - 1
	cf = Fn1845(m, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cg = Fn1854(m, cd<<4+cf)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		G = ah
		goto m
	}
aT:
	n = n + 1
	goto aS
h:
	goto aR
n:
	F = 0
	goto h
aU:
	if F == 0 {
		goto aV
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ch | 16
aV:
	ai = 0
	if G == ai {
		d = ai
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ci | 32
	d = ai
	goto b
m:
	goto aU
y:
	G = 0
	goto m
S:
	m.StepsLeft = b - 1
	ck = Fn1862(m, l0+56, aj, l3)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ck != 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn1855(m, l0, aV, l3)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d = 3
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV | 16
	goto e
T:
	m.StepsLeft = b - 1
	co = Fn1862(m, l0+64, ak, l3)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if co != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn1855(m, l0, aX, l3)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d = 3
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX | 32
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	d = aY
	goto b
}
func Fn2427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aL, c, aM, P, aN, z, aO, Q, aP, R, S, aQ, T, aR, U int32
	var V, aS, W, X, o, Y, Z, aT, aU, aa, aV, aW, aX, ab, aY, aZ int32
	var ac, a0, d, a1, a2, a3, a4, ad, a5, e, a6, a7, a8, g, a9, ae int32
	var af, ba, A, q, w, B, ag, ah, bb, ai, aj, ak, al, C, am, an int32
	var ao, ap, bc, aq, D, r, bd, E, be, x, ar, as, bf, bg, at, bh int32
	var bi, bj, F, bk, bl, G, bm, bn, bo, H, bp, bq, f, n, au, br int32
	var av, aw, bs, bt, ax, bu, bv, bw, s, bx, ay, by, bz, I, bA, bB int32
	var bC, t, bD, bE, bF, bG, bH, bI, bJ, bK, bL, J, az, aA, bM, bN int32
	var aB, bO, aC, aD, bP, bQ, bR, K, k, bS, bT, bU, bV, y, bW, bX int32
	var bY, bZ, b0, aE, aF, b1, aG, b2, b3, u, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, L, N, i, j, cf, aH, cg, O, ch, ci, cj int32
	var ck, cl, p, aI, cm, v, aJ, cn, aK, co, h int32
	_, _, _, _, _, _, _, _, _, _, _, _ = a3, a7, bn, by, bD, bG, bJ, bM, bX, bZ, cb, ci
	l = 0
	aL = m.G0
	c = aL - 688
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l
	m.StepsLeft = b - 1
	aM = Fn7216(m, l2, 8558101)
	a = m.M
	b = m.StepsLeft
	P = l2 + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aN != 0 {
		goto q
	}
	z = l
r:
	m.StepsLeft = b - 1
	aO = Fn7216(m, l2, 8558104)
	a = m.M
	b = m.StepsLeft
	Q = l2 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aP != 0 {
		goto s
	}
	R = 0
t:
	if R == 0 {
		goto u
	}
	if z == 0 {
		goto v
	}
	S = 0
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8419214, S)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	h = S
b:
	m.G0 = c + 688
	m.StepsLeft = b
	return h
q:
	z = P
	goto r
h:
	if l5 == 0 {
		goto i
	}
	Y = 8446972
	Z = 8389101
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	aU = Fn7221(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aa = Fn5196(m, aT, Y, aU)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto w
	}
	ab = 0
x:
	if ab == 0 {
		goto i
	}
	if o != 1 {
		goto y
	}
	m.StepsLeft = b - 1
	aY = Fn2419(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = aY
	goto b
v:
	U = 97
	m.StepsLeft = b - 1
	V = Fn7212(m, l2, U)
	a = m.M
	b = m.StepsLeft
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aS == U {
		goto z
	}
	W = 0
A:
	if W != 0 {
		goto B
	}
	X = 2
C:
	o = X
	goto h
u:
	if z != 0 {
		o = 1
		goto h
	}
	T = 0
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8491835, T)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = T
	goto b
s:
	R = Q
	goto t
a:
	m.StepsLeft = b
	return 0
z:
	W = V
	goto A
B:
	X = 3
	goto C
i:
	m.StepsLeft = b - 1
	d = Fn2428(m, l0, l1, l3, l5, c+128, c+684, c+136, c+132)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if d != 0 {
		goto D
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+684))
	L = a2
	N = 0
E:
	if L == 0 {
		aH = N
		goto F
	}
	i = L
	j = N
c:
	m.StepsLeft = b - 1
	Fn2348(m, i)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aH = j
F:
	if d == 0 {
		goto G
	}
	if l5 == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cg == 0 {
		goto j
	}
	O = 0
	m.StepsLeft = b - 1
	Fn2929(m, l5, 9, 2, c+160, aH, O, O, O)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	ci = Fn2924(m, d, 3)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
G:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if ck == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 160
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8429251, c+16)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
H:
	p = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aI == p {
		h = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 16
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8434184, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aJ&64 != 0 {
		h = p
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		h = p
		goto b
	}
	if aJ&128 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn7239(m, v)
	a = m.M
	b = m.StepsLeft
	h = p
	goto b
w:
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	aW = Fn7221(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aX = Fn5196(m, aV, Z, aW)
	a = m.M
	b = m.StepsLeft
	ab = aX
	goto x
y:
	ac = 0
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8491907, ac)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = ac
	goto b
D:
	m.StepsLeft = b - 1
	a3 = Fn2934(m, d, 8581259, 8)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ad = Fn2429(m, d, c+160)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if uint32(ad+-300) < 4294967196 {
		L = e
		N = ad
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = a6 + 16
	m.StepsLeft = b - 1
	a7 = Fn2942(m, d, 8581063, c+112)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn2429(m, d, c+160)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if o != 1 {
		goto J
	}
	if uint32(g+-300) < 4294967196 {
		goto K
	}
	ae = 32
	m.StepsLeft = b - 1
	af = Fn7212(m, c+160, ae)
	a = m.M
	b = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ba == ae {
		goto L
	}
	A = 0
M:
	if A == 0 {
		goto k
	}
	q = A + 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = q + 1
	B = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	ag = B & 255
	if ag == 32 {
		q = w
		goto l
	}
	if 4294967290 < uint32(B+-14) {
		q = w
		goto l
	}
	switch ag + -43 {
	case 0:
		ah = 1
		goto m
	default:
	case 2:
		goto N
	}
	ai = q + 0
	aj = B
	ak = 1
O:
	al = aj + -48
	if 9 < uint32(al) {
		D = 0
		goto P
	}
	C = ai + 1
	am = al
	an = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 10
	ap = an*ao - am
	bc = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	aq = bc + -48
	if uint32(aq) < uint32(ao) {
		C = C + 1
		am = aq
		an = ap
		goto Q
	}
	D = ap
P:
	if ak != 0 {
		goto R
	}
	r = D
S:
	if l5 == 0 {
		f = g
		n = r
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bd == 0 {
		f = g
		n = r
		goto d
	}
	E = 0
	m.StepsLeft = b - 1
	Fn2929(m, l5, 5, E, c+160, g, E, r, E)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = g
	n = r
d:
	m.StepsLeft = b - 1
	au = Fn2430(m, d, c+144, c+140)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if au == 0 {
		i = e
		j = f
		goto c
	}
	if o != 1 {
		goto T
	}
	if l5 == 0 {
		t = f
		goto e
	}
	av = 8446972
	aw = 8418611
	bs = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	bt = Fn7221(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn5196(m, bs, av, bt)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto U
	}
	s = 0
V:
	if s == 0 {
		t = f
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bx != 4 {
		t = f
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if ay < 1 {
		t = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ay
	m.StepsLeft = b - 1
	by = Fn2942(m, d, 8581197, c+80)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn2429(m, d, c+160)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if 4294967195 < uint32(I+-400) {
		t = I
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bB
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8512902, c+64)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	i = e
	j = I
	goto c
k:
	f = g
	n = 0
	goto d
J:
	if o != 2 {
		goto k
	}
	x = 0
	if l5 == x {
		G = x
		goto n
	}
	ar = 8446972
	as = 8480445
	bf = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	bg = Fn7221(m, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	at = Fn5196(m, bf, ar, bg)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto W
	}
	F = 0
X:
	if F == 0 {
		G = 0
		goto n
	}
	m.StepsLeft = b - 1
	bk = Fn5140(m, F)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	G = bk
n:
	if 99 < uint32(g+-200) {
		f = g
		n = x
		goto d
	}
	if G == 0 {
		goto Y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bm + 16
	m.StepsLeft = b - 1
	bn = Fn2942(m, d, 8581073, c+96)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn2429(m, d, c+160)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if uint32(H+-300) < 4294967196 {
		i = e
		j = H
		goto c
	}
	f = H
	n = x
	goto d
K:
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	i = e
	j = g
	goto c
L:
	A = af
	goto M
m:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	ai = w
	aj = bb
	ak = ah
	goto O
N:
	ah = 0
	goto m
R:
	r = 0 - D
	goto S
W:
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	m.StepsLeft = b - 1
	bi = Fn7221(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn5196(m, bh, as, bi)
	a = m.M
	b = m.StepsLeft
	F = bj
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8507920, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 20
	i = e
	j = g
	goto c
f:
	az = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if az != 0 {
		goto Z
	}
	aA = 8556314
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 160
	m.StepsLeft = b - 1
	bM = Fn2942(m, d, 8580995, c+48)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if aB != 0 {
		aD = aB
		goto ab
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = bO + 16
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aC
	aD = aC
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aD
	m.StepsLeft = b - 1
	bP = Fn5312(m, c+124, 0, 8512707, c+32)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	K = 0
	m.StepsLeft = b - 1
	k = Fn698(m, bR, bP, 8, 2, K, K, l5, c+120, K)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn5416(m, bT)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if k != 0 {
		goto ac
	}
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(bV)
	i = e
	j = J
	goto c
T:
	if o != 2 {
		goto ad
	}
	bG = 0
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bI
	J = f
	goto f
e:
	bD = 0
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bF
	J = t
	goto f
U:
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	bv = Fn7221(m, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bw = Fn5196(m, bu, aw, bv)
	a = m.M
	b = m.StepsLeft
	s = bw
	goto V
ad:
	bJ = 0
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bL
	J = f
	goto f
Z:
	aA = az + 16
	goto aa
ac:
	m.StepsLeft = b - 1
	y = Fn2429(m, d, c+160)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if y == 125 {
		goto o
	}
	if y == 150 {
		goto o
	}
	m.StepsLeft = b - 1
	bX = Fn2924(m, k, 3)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	i = e
	j = y
	goto c
o:
	m.StepsLeft = b - 1
	bZ = Fn2970(m, k, l5)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if l5 == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aE == 0 {
		goto g
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = aF
	b1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(b1)+20)) = n
	aG = *(*int32)(unsafe.Add(a, uint32(l5)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = b2 | 1
	b3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if b3 == aF {
		goto g
	}
	u = 0
	m.StepsLeft = b - 1
	Fn2929(m, l5, 7, u, u, u, u, n, u)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
g:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if b5 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	b6 = Fn704(m, k, 57, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 < 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	b8 = Fn705(m, k, 1)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if -1 < b8 {
		goto p
	}
ae:
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8491947, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cb = Fn2924(m, k, 3)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(cd)
	i = e
	j = y
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = d
	m.StepsLeft = b - 1
	Fn2348(m, e)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	h = k
	goto b
I:
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	h = p
	goto b
}
func Fn2557(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bb, c, aa, bc, ab, B, bd, ac, ad, be, bf, ae, C, af, D int32
	var bg, ag, bh, bi, bj, h, bk, k, bl, w, bm, x, bn, y, bo, E int32
	var l, ah, ai, aj, ak, F, al, am, an, G, ao, ap, bp, p, aq, H int32
	var bq, br, ar, bs, bt, I, J, K, as, at, au, av, bu, L, bv, bw int32
	var bx, aw, by, bz, bA, ax, bB, N, ay, bC, O, e, bD, az, aA, bE int32
	var aB, aC, aD, d, bF, g, aE, q, bG, aF, bH, P, bI, bJ, aG, aH int32
	var r, bK, Q, aI, aJ, bL, aK, aL, f, bM, bN, bO, bP, bQ, bR, bS int32
	var aM, bT, bU, R, S, T, U, bV, z, aN, bW, aO, aP, bX, aQ, j int32
	var bY, bZ, b0, b1, aR, b2, aS, b3, b4, aT, b5, b6, s, aU, b7, A int32
	var b8, V, aV, b9, ca, cb, cc, cd, aW, ce, W, X, cf, cg, ch, aX int32
	var ci, aY, cj, ck, aZ, cl, cm, cn, a0, co, Y, cp, cq, cr, cs, ct int32
	var a1, cu, cv, cw, cx, cy, cz, cA, cB, a2, t, cC, cD, u, cE, cF int32
	var n, cG, a3, a4, cH, cI, Z int32
	var i, cJ, cK, cL, cM, a5, o, a6, a7, a8, a9, ba, cN, cO, cP int64
	_, _, _, _, _, _, _ = bC, bI, bO, b6, cq, cv, cy
	v = 0
	bb = m.G0
	c = bb - 176
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = v
	base.MemoryFill(m, c+16, v, int32(144))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa&-2 == 2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ab = 0
	as = 1
	at = v
	au = ab
	av = ab
q:
	m.StepsLeft = b - 1
	Fn3421(m, as, av, 0, at, au)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	m.G0 = c + 176
	m.StepsLeft = b
	return
f:
	L = h + 16
	m.StepsLeft = b - 1
	bv = Fn2813(m, L)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	B = l0 + 48
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bd != 6 {
		goto s
	}
	ae = B
t:
	C = l0 + 64
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	D = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bg != 6 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = ag
	h = ag
v:
	if h == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = h + 16
	if k&3 == 0 {
		l = k
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bl != 0 {
		goto w
	}
	aq = k - k
x:
	if bk == aq {
		goto h
	}
y:
	I = 16
	J = C
	K = 2
i:
	as = 9
	at = I
	au = J
	av = K
	goto q
a:
	m.StepsLeft = b
	return
s:
	ac = c + 172
	ad = 1
	m.StepsLeft = b - 1
	be = Fn3453(m, B, ac, ad)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		ae = ac
		goto t
	}
	I = 4
	J = B
	K = ad
	goto i
h:
	if aa == 2 {
		goto f
	}
	H = l0 + 80
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bq != 4 {
		goto z
	}
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = br
	goto f
u:
	m.StepsLeft = b - 1
	bh = Fn3453(m, C, c+172, 2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+172))
	h = bj
	goto v
d:
	aq = p - k
	goto x
c:
	ah = l + -5
	ai = l + -4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 4
	ak = ah + aj
	F = ai + aj
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	am = -2139062144
	if (16843008-al|al)&am == am {
		ah = ak
		ai = F
		goto A
	}
	an = ak
	G = F
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	ap = an + ao
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bp != 0 {
		an = ap
		G = G + ao
		goto B
	}
	p = ap
	goto d
w:
	w = h + 17
	if w&3 == 0 {
		l = w
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bm == 0 {
		p = w
		goto d
	}
	x = h + 18
	if x&3 == 0 {
		l = x
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bn == 0 {
		p = x
		goto d
	}
	y = h + 19
	if y&3 == 0 {
		l = y
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bo == 0 {
		p = y
		goto d
	}
	E = h + 20
	if E&3 != 0 {
		p = E
		goto d
	}
	l = E
	goto c
z:
	ar = 3
	m.StepsLeft = b - 1
	bs = Fn3446(m, H, c+168, ar)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto f
	}
	I = 0
	J = H
	K = ar
	goto i
r:
	if uint32(D) < 4294966241 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8490750, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
C:
	aw = 8515694
	by = int32(*(*int8)(unsafe.Add(a, _consts[52])))
	m.StepsLeft = b - 1
	bz = Fn7206(m, 8515888, by, 4)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto D
	}
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 28
	e = bA
E:
	if e != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8431310, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	az = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if az < 2 {
		goto G
	}
	aA = 0
	bE = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if bE != 0 {
		goto H
	}
	aB = aA
I:
	aK = az
	aL = aB
	f = aA
J:
	m.StepsLeft = b - 1
	bM = Fn2558(m, e, aK, aL)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 255 {
		goto K
	}
	m.StepsLeft = b - 1
	bO = Fn7156(m, e)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if f == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
D:
	ax = 0
	m.StepsLeft = b - 1
	bB = Fn7161(m, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn7009(m, L, bB)
	a = m.M
	b = m.StepsLeft
	if N < ax {
		O = ax
		goto j
	}
	m.StepsLeft = b - 1
	ay = Fn7144(m, N, aw)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		O = ay
		goto j
	}
	m.StepsLeft = b - 1
	bC = Fn6946(m, N)
	a = m.M
	b = m.StepsLeft
	O = 0
j:
	e = O
	goto E
G:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if -1 < aC {
		aD = aC
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 8
	aD = -1
M:
	d = c + 16
	bF = m.G0
	g = bF - 64
	m.G0 = g
	m.StepsLeft = b - 1
	aE = Fn6954(m, aD, g)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = aE
	P = -1
k:
	m.G0 = g + 64
	if P == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bI = Fn7156(m, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	aB = c + 164
	goto I
O:
	aG = D + 1054
	aH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	r = Fn5419(m, 1, aG, aH&-8+24)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Q = aG + aH
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aJ = r + 16
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aJ
	if Q == aI {
		goto P
	}
	base.MemoryFill(m, aJ, int32(0), Q)
P:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+168))
	aK = bL
	aL = c + 164
	f = r
	goto J
N:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	cJ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cL
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = i
	cM = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cM
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = i
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = q
	a5 = *(*int64)(unsafe.Add(a, uint32(g)+56))
	o = 1000000000
	a6 = base.I64_div_u_s(a5, o)
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(g)+48))
	a8 = base.I64_div_u_s(a7, o)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	ba = base.I64_div_u_s(a9, o)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ba
	cN = a9 - ba*o
	*(*uint32)(unsafe.Add(a, uint32(d)+80)) = uint32(cN)
	cO = a7 - a8*o
	*(*uint32)(unsafe.Add(a, uint32(d)+96)) = uint32(cO)
	cP = a5 - a6*o
	*(*uint32)(unsafe.Add(a, uint32(d)+112)) = uint32(cP)
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = i
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aF = (bG + -2) & 255
	if 5 < uint32(aF) {
		P = q
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c+40))) = bH
	P = q
	goto k
K:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if bS != 0 {
		goto Q
	}
	aM = 0
R:
	m.StepsLeft = b - 1
	bT = Fn2558(m, e, bR, aM)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 216 {
		goto S
	}
	R = 0
	S = D
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T&1 == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if bV != 0 {
		goto T
	}
	z = 0
U:
	m.StepsLeft = b - 1
	aN = Fn2558(m, e, U, z)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aN == -1 {
		goto e
	}
	aO = aN
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 255 {
		goto m
	}
	m.StepsLeft = b - 1
	aP = Fn2558(m, e, U, z)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aP != -1 {
		aO = aP
		goto V
	}
e:
	m.StepsLeft = b - 1
	cy = Fn7156(m, e)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if 1 < cA {
		goto W
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+164))
	a2 = f + 16
	t = cB - a2
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cC&64 != 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	u = Fn5417(m, f, t&-8+24)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	cF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cF & -513
	Z = u
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto b
S:
	m.StepsLeft = b - 1
	cv = Fn7156(m, e)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if f == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
Q:
	aM = c + 164
	goto R
T:
	z = c + 164
	goto U
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 0
	m.StepsLeft = b - 1
	j = Fn2558(m, e, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if j != 255 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn2559(m, U, 255, z)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto m
Y:
	if j == -1 {
		goto e
	}
	if j == 217 {
		goto e
	}
	if j == 237 {
		goto Z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if b1 != 0 {
		goto aa
	}
	aR = 0
ab:
	m.StepsLeft = b - 1
	Fn2559(m, b0, j&255, aR)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if j == 218 {
		goto ac
	}
	if 2 <= uint32(j+-224) {
		goto ad
	}
	aS = 1
	if R&aS != 0 {
		R = aS
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if b4 != 0 {
		goto ae
	}
	aT = 0
af:
	m.StepsLeft = b - 1
	Fn2560(m, e, b3, aT)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = 0
	s = S&1 + S
	aU = s + 28
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(aU)
	b7 = int32(uint32(aU) >> 8)
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(b7)
	A = -28
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if b8 != 0 {
		goto ah
	}
	V = 0
ai:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if A == 0 {
		goto aj
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[55]))))
	m.StepsLeft = b - 1
	Fn2559(m, aV, b9, V)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	A = A + 1
	goto ag
Z:
	Y = 0
	m.StepsLeft = b - 1
	Fn2560(m, e, Y, Y)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cq = Fn7159(m, e)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if ct != 0 {
		goto ak
	}
	a1 = 0
al:
	m.StepsLeft = b - 1
	Fn2561(m, e, cs, a1)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	T = Y
	goto l
aa:
	aR = c + 164
	goto ab
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if cn != 0 {
		goto am
	}
	a0 = 0
an:
	m.StepsLeft = b - 1
	Fn2560(m, e, cm, a0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto g
ac:
	aY = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if ck != 0 {
		goto ao
	}
	aZ = aY
ap:
	m.StepsLeft = b - 1
	Fn2561(m, e, cj, aZ)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	T = aY
	goto l
ae:
	aT = c + 164
	goto af
aj:
	m.StepsLeft = b - 1
	Fn2559(m, aV, int32(uint32(s)>>8)&255, V)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if cd != 0 {
		goto aq
	}
	aW = 0
ar:
	m.StepsLeft = b - 1
	Fn2559(m, cc, s&255, aW)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	W = s
	X = af + 16
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W != 0 {
		goto at
	}
	R = 1
	S = s
	goto g
ah:
	V = c + 164
	goto ai
aq:
	aW = c + 164
	goto ar
at:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if ch != 0 {
		goto au
	}
	aX = 0
av:
	m.StepsLeft = b - 1
	Fn2559(m, cf, cg, aX)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	W = W + -1
	X = X + 1
	goto as
au:
	aX = c + 164
	goto av
ao:
	aZ = c + 164
	goto ap
am:
	a0 = c + 164
	goto an
ak:
	a1 = c + 164
	goto al
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
n:
	m.StepsLeft = b - 1
	n = Fn5415(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	a4 = t + 1
	if a4 == a3 {
		goto aw
	}
	base.MemoryCopy(m, n+16, a2, a4)
aw:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cH&64 != 0 {
		Z = n
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cI + -1
	Z = n
	goto o
}
func Fn2794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bQ, d, bR, bS, aJ, X, bT, aK, bU, bV, h, bW, aL, aM, c, bX int32
	var aN, v, aO, aP, bY, bZ, b0, i, aQ, aR, aS, b1, g, b2, aT, k int32
	var w, aU, b3, b4, b5, aV, aW, Y, j, Z, aa, x, ab, b6, b7, aX int32
	var aY, aZ, a0, y, z, b8, b9, ca, l, a1, cb, n, A, ac, a2, a3 int32
	var cc, a4, a5, a6, a7, ad, a8, a9, ba, bb, cd, bc, ae, bd, be, ce int32
	var bf, cf, bg, bh, cg, o, B, bi, bj, af, p, ag, ah, ai, ch, ci int32
	var bk, bl, bm, C, D, cj, ck, cl, bn, aj, E, cm, cn, co, F, cp int32
	var cq, cr, cs, ct, cu, G, q, cv, bo, bp, H, cw, ak, al, cx, cy int32
	var cz, bq, cA, cB, br, am, bs, an, r, ao, ap, aq, cC, cD, bt, bu int32
	var bv, I, J, cE, cF, cG, e, cH, cI, bw, cJ, cK, cL, cM, bx, cN int32
	var by, ar, bz, as, s, at, au, av, cO, cP, bA, bB, bC, K, L, cQ int32
	var cR, cS, bD, cT, cU, t, aw, N, ax, ay, az, O, bE, P, Q, aA int32
	var R, aB, aC, aD, S, bF, T, U, cV, cW, bG, aE, bH, aF, u, aG int32
	var aH, aI, cX, cY, bI, bJ, bK, V, W, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, bL, bM, da, bN, db, dc, dd, bO, bP, de, df, dg int32
	var dh, f int32
	var di, dj, dk int64
	_, _, _, _, _, _ = bY, b2, cx, cy, cJ, de
	bQ = m.G0
	d = bQ - 32
	m.G0 = d
	bR = int32(*(*uint8)(unsafe.Add(b, _consts[56])))
	if bR == 0 {
		goto o
	}
	bS = int32(*(*uint8)(unsafe.Add(b, _consts[57])))
	if bS&1 != 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[58]))
	if aJ != 0 {
		goto w
	}
	X = 0
x:
	bT = *(*int32)(unsafe.Add(b, _consts[59]))
	aK = *(*int32)(unsafe.Add(b, _consts[60]))
	if X == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bT
	*(*int32)(unsafe.Add(b, uint32(d))) = X
	m.StepsLeft = a - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32))(m, 2, 8561268, d)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	f = -1
c:
	m.G0 = d + 32
	m.StepsLeft = a
	return f
o:
	h = -1
	switch l0 {
	case 0, 1, 2, 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
		f = h
		goto c
	}
w:
	X = aJ + 16
	goto x
y:
	m.StepsLeft = a - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32))(m, 2, 8403384, 0)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV == 0 {
		f = -1
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = 0
	goto c
f:
	b2 = base.B2i32(l0 == 3)
	aT = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if l0&-2 == 2 {
		goto C
	}
	if l0 == 3 {
		goto D
	}
	k = aT
E:
	w = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == w {
		goto G
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(c+w))))
	switch aU + -10 {
	case 0, 3:
		goto H
	case 1, 2:
		goto I
	default:
	}
	if aU == 0 {
		goto J
	}
I:
	w = w + 1
	goto F
p:
	i = v
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 1 {
		goto K
	}
	aQ = i + -1
	aR = int32(*(*int8)(unsafe.Add(b, uint32(c+i+-2))))
	if aR == 32 {
		i = aQ
		goto q
	}
	if 4294967290 < uint32(aR+-14) {
		i = aQ
		goto q
	}
K:
	aS = i + -1
	b1 = 0
	*(*uint8)(unsafe.Add(b, uint32(aS+c))) = uint8(b1)
	g = aS
	goto f
A:
	aP = *(*int32)(unsafe.Add(b, _consts[61]))
	if aP == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	bY = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, d+24, 4, 11248812)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
L:
	m.StepsLeft = a - 1
	Fn135(m, 11248812)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto d
z:
	aL = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aL == 0 {
		f = h
		goto c
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if aM == 0 {
		f = h
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn5426(m, aL, aM)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aN = 0
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if v == aN {
		g = aN
		goto f
	}
	aO = int32(*(*int8)(unsafe.Add(b, uint32(c+v+-1))))
	if aO == 32 {
		goto p
	}
	if 4294967291 <= uint32(aO+-14) {
		goto p
	}
	g = v
	goto f
B:
	m.StepsLeft = a - 1
	Fn2795(m, l1)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto d
C:
	if l0 != 2 {
		goto r
	}
	bL = 58
	m.StepsLeft = a - 1
	bM = Fn7212(m, c, bL)
	b = m.M
	a = m.StepsLeft
	da = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	if da == bL {
		goto M
	}
	bN = 0
N:
	if bN == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	m.T0[dc].(func(*base.Module, int32, int32, int32))(m, 2, 8556785, 0)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	f = h
	goto c
D:
	k = 0
	goto E
J:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	m.T0[c8].(func(*base.Module, int32, int32, int32))(m, 2, 8422457, 0)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	f = h
	goto c
G:
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = g
	if uint32(g) < 5 {
		goto s
	}
	aV = 8556135
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aW == 0 {
		a0 = aV
		goto O
	}
	Y = c + 1
	j = aV
	Z = 4
	aa = aW
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = aa & 255
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ab == 0 {
		y = j
		z = x
		goto g
	}
	if Z == 0 {
		y = j
		z = x
		goto g
	}
	if aa&255 == ab {
		goto Q
	}
	m.StepsLeft = a - 1
	b6 = Fn7086(m, x)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b7 = Fn7086(m, ab)
	b = m.M
	a = m.StepsLeft
	if b6 != b7 {
		y = j
		z = x
		goto g
	}
Q:
	aX = 1
	aY = j + aX
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if aZ != 0 {
		Y = Y + aX
		j = aY
		Z = Z + -1
		aa = aZ
		goto P
	}
	a0 = aY
O:
	y = a0
	z = 0
g:
	m.StepsLeft = a - 1
	b8 = Fn7086(m, z)
	b = m.M
	a = m.StepsLeft
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	m.StepsLeft = a - 1
	ca = Fn7086(m, b9)
	b = m.M
	a = m.StepsLeft
	if b8-ca != 0 {
		goto s
	}
	l = c + 1
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(l+-1))))
	if a1 == 32 {
		goto S
	}
	if a1 == 0 {
		goto T
	}
U:
	l = l + 1
	goto R
H:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	m.T0[b4].(func(*base.Module, int32, int32, int32))(m, 2, 8502183, 0)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	f = h
	goto c
s:
	bg = 58
	m.StepsLeft = a - 1
	bh = Fn7212(m, c, bg)
	b = m.M
	a = m.StepsLeft
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	if cg == bg {
		goto V
	}
	o = 0
W:
	if o == 0 {
		goto h
	}
	B = 0
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(B)
	bi = 8484412
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bj == B {
		C = bi
		D = B
		goto i
	}
	af = c + 1
	p = bi
	ag = bj
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = ag & 255
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ai != 0 {
		goto Y
	}
	C = p
	D = ah
i:
	m.StepsLeft = a - 1
	cj = Fn7086(m, D)
	b = m.M
	a = m.StepsLeft
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	m.StepsLeft = a - 1
	cl = Fn7086(m, ck)
	b = m.M
	a = m.StepsLeft
	if cj-cl != 0 {
		goto Z
	}
	bn = o + 1
	aj = g + c - bn
	E = bn
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if cm != 32 {
		goto ab
	}
	aj = aj + -1
	E = E + 1
	goto aa
t:
	m.StepsLeft = a - 1
	Fn2795(m, be)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, _consts[62]))
	if bf == 0 {
		goto ac
	}
	m.StepsLeft = a - 1
	Fn5416(m, bf)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
ac:
	*(*int32)(unsafe.Add(b, _consts[62])) = c
	goto d
T:
	be = 200
	goto t
S:
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if cb == 32 {
		goto U
	}
	n = l
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = n + 1
	ac = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	a2 = ac & 255
	if a2 == 32 {
		n = A
		goto u
	}
	if 4294967290 < uint32(ac+-14) {
		n = A
		goto u
	}
	switch a2 + -43 {
	case 0:
		a3 = 1
		goto v
	default:
	case 2:
		goto ad
	}
	a4 = n + 0
	a5 = ac
	a6 = 1
ae:
	a7 = a5 + -48
	if 9 < uint32(a7) {
		ae = 0
		goto af
	}
	ad = a4 + 1
	a8 = a7
	a9 = 0
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = 10
	bb = a9*ba - a8
	cd = int32(*(*int8)(unsafe.Add(b, uint32(ad))))
	bc = cd + -48
	if uint32(bc) < uint32(ba) {
		ad = ad + 1
		a8 = bc
		a9 = bb
		goto ag
	}
	ae = bb
af:
	if a6 != 0 {
		goto ah
	}
	bd = ae
ai:
	be = bd
	goto t
v:
	cc = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	a4 = A
	a5 = cc
	a6 = a3
	goto ae
ad:
	a3 = 0
	goto v
ah:
	bd = 0 - ae
	goto ai
h:
	if k == 0 {
		goto aj
	}
	m.StepsLeft = a - 1
	Fn2795(m, k)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
aj:
	m.StepsLeft = a - 1
	Fn2796(m, l0, d+24)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto d
V:
	o = bh
	goto W
b:
	c3 = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if c3 != c {
		goto h
	}
	c4 = 58
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(c4)
	goto h
Z:
	br = 8469283
	am = 0
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bs == am {
		I = br
		J = am
		goto j
	}
	an = c + 1
	r = br
	ao = bs
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = ao & 255
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aq != 0 {
		goto al
	}
	I = r
	J = ap
j:
	m.StepsLeft = a - 1
	cE = Fn7086(m, J)
	b = m.M
	a = m.StepsLeft
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	m.StepsLeft = a - 1
	cG = Fn7086(m, cF)
	b = m.M
	a = m.StepsLeft
	if cE-cG != 0 {
		goto am
	}
	m.StepsLeft = a - 1
	e = Fn5392(m)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 98784247808
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	cI = 0
	*(*uint8)(unsafe.Add(b, uint32(e)+39)) = uint8(cI)
	di = *(*int64)(unsafe.Add(b, _consts[63]))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = di
	dj = *(*int64)(unsafe.Add(b, _consts[64]))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = dj
	dk = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(e)+31)) = dk
	bw = 1
	m.StepsLeft = a - 1
	cJ = Fn180(m, e, 8556007, bw, bw, 16)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if cL&64 != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(b, uint32(e)))
	bx = cM + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = bx
	if bx != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
an:
	C = bl
	D = B
	goto i
Y:
	if ag&255 == ai {
		goto ao
	}
	m.StepsLeft = a - 1
	ch = Fn7086(m, ah)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ci = Fn7086(m, ai)
	b = m.M
	a = m.StepsLeft
	if ch != ci {
		C = p
		D = ah
		goto i
	}
ao:
	bk = 1
	bl = p + bk
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if bm != 0 {
		af = af + bk
		p = bl
		ag = bm
		goto X
	}
	goto an
ab:
	m.StepsLeft = a - 1
	cn = Fn5425(m, E)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = cn
	m.StepsLeft = a - 1
	F = Fn2786(m, d+20, aj)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(b, _consts[66]))
	if cq != 0 {
		goto ap
	}
	cr = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	cs = Fn5425(m, cr)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[66])) = cs
ap:
	if F != 0 {
		goto aq
	}
	cu = *(*int32)(unsafe.Add(b, uint32(d)+20))
	bq = cu
ar:
	m.StepsLeft = a - 1
	Fn5416(m, bq)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 0
	*(*uint8)(unsafe.Add(b, _consts[67])) = uint8(cB)
	goto b
aq:
	G = F + 15
	m.StepsLeft = a - 1
	q = Fn5415(m, G)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bo = 14
	bp = F + bo
	if 4294967280 < uint32(F) {
		goto as
	}
	H = bo
at:
	if H == 0 {
		goto au
	}
	base.MemoryCopy(m, q, int32(8570264), H)
au:
	cw = 0
	*(*uint8)(unsafe.Add(b, uint32(q+H))) = uint8(cw)
	ak = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	al = Fn7226(m, q, G)
	b = m.M
	a = m.StepsLeft
	if G != al {
		goto av
	}
	m.StepsLeft = a - 1
	cx = Fn7221(m, ak)
	b = m.M
	a = m.StepsLeft
aw:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = bp
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = q
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bq = ak
	goto ar
as:
	H = bp
	goto at
av:
	m.StepsLeft = a - 1
	cy = Fn7220(m, q+al, ak, G-al)
	b = m.M
	a = m.StepsLeft
	goto aw
am:
	by = 8454402
	ar = 0
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bz == ar {
		K = by
		L = ar
		goto k
	}
	as = c + 1
	s = by
	at = bz
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = at & 255
	av = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if av != 0 {
		goto ay
	}
	K = s
	L = au
k:
	m.StepsLeft = a - 1
	cQ = Fn7086(m, L)
	b = m.M
	a = m.StepsLeft
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	m.StepsLeft = a - 1
	cS = Fn7086(m, cR)
	b = m.M
	a = m.StepsLeft
	if cQ-cS != 0 {
		goto az
	}
	bD = *(*int32)(unsafe.Add(b, _consts[68]))
	if bD == 201 {
		goto b
	}
	if 4294967195 < uint32(bD+-400) {
		goto b
	}
	if k == 0 {
		goto aA
	}
	m.StepsLeft = a - 1
	Fn2795(m, k)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
aB:
	I = bu
	J = am
	goto j
al:
	if ao&255 == aq {
		goto aC
	}
	m.StepsLeft = a - 1
	cC = Fn7086(m, ap)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cD = Fn7086(m, aq)
	b = m.M
	a = m.StepsLeft
	if cC != cD {
		I = r
		J = ap
		goto j
	}
aC:
	bt = 1
	bu = r + bt
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bv != 0 {
		an = an + bt
		r = bu
		ao = bv
		goto ak
	}
	goto aB
az:
	bG = 8481392
	aE = 0
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bH == aE {
		V = bG
		W = aE
		goto l
	}
	aF = c + 1
	u = bG
	aG = bH
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = aG & 255
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aI != 0 {
		goto aE
	}
	V = u
	W = aH
l:
	m.StepsLeft = a - 1
	cZ = Fn7086(m, W)
	b = m.M
	a = m.StepsLeft
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	m.StepsLeft = a - 1
	c1 = Fn7086(m, c0)
	b = m.M
	a = m.StepsLeft
	if cZ-c1 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2795(m, 401)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
aF:
	K = bB
	L = ar
	goto k
ay:
	if at&255 == av {
		goto aG
	}
	m.StepsLeft = a - 1
	cO = Fn7086(m, au)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cP = Fn7086(m, av)
	b = m.M
	a = m.StepsLeft
	if cO != cP {
		K = s
		L = au
		goto k
	}
aG:
	bA = 1
	bB = s + bA
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if bC != 0 {
		as = as + bA
		s = bB
		at = bC
		goto ax
	}
	goto aF
aA:
	cU = *(*int32)(unsafe.Add(b, _consts[69]))
	if cU < 1001 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, _consts[70]))
	if t == 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(b, _consts[71])))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if N == 0 {
		P = aw
		Q = N
		goto m
	}
	if N != aw&255 {
		P = aw
		Q = N
		goto m
	}
	ax = t + 1
	ay = 8533464
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if O == 0 {
		P = az
		Q = O
		goto m
	}
	bE = 1
	if O == az&255 {
		ax = ax + bE
		ay = ay + bE
		goto aH
	}
	P = az
	Q = O
m:
	if Q-P&255 == 0 {
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(b, _consts[72])))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if R == 0 {
		T = aA
		U = R
		goto n
	}
	if R != aA&255 {
		T = aA
		U = R
		goto n
	}
	aB = t + 1
	aC = 8521748
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if S == 0 {
		T = aD
		U = S
		goto n
	}
	bF = 1
	if S == aD&255 {
		aB = aB + bF
		aC = aC + bF
		goto aI
	}
	T = aD
	U = S
n:
	if U-T&255 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn2795(m, 303)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn2795(m, 302)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
aJ:
	V = bJ
	W = aE
	goto l
aE:
	if aG&255 == aI {
		goto aK
	}
	m.StepsLeft = a - 1
	cX = Fn7086(m, aH)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cY = Fn7086(m, aI)
	b = m.M
	a = m.StepsLeft
	if cX != cY {
		V = u
		W = aH
		goto l
	}
aK:
	bI = 1
	bJ = u + bI
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if bK != 0 {
		aF = aF + bI
		u = bJ
		aG = bK
		goto aD
	}
	goto aJ
r:
	if l0 == 3 {
		goto aL
	}
	bO = 0
aM:
	bP = *(*int32)(unsafe.Add(b, _consts[61]))
	if bP == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = c
	m.StepsLeft = a - 1
	de = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, d+24, l0, 11248812)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
aN:
	m.StepsLeft = a - 1
	Fn2797(m, c, g, bO)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto d
M:
	bN = bM
	goto N
aL:
	bO = aT
	goto aM
}
func Fn2864(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, bB, c, bC, bD, ad, bE, ax, ae, bF, ay, bG, bH, bI, i, bJ int32
	var az, n, bK, J, bL, K, bM, L, bN, af, o, aA, aB, aC, aD, ag int32
	var aE, aF, aG, ah, aH, aI, bO, t, aJ, ai, aK, aj, bP, bQ, aL, bR int32
	var bS, aM, aN, aO, aP, N, O, P, Q, bT, u, p, bU, bV, bW, aQ int32
	var bX, aR, bY, bZ, b0, b1, aS, aT, b2, R, v, ak, S, aU, e, k int32
	var aV, b3, w, aW, aX, x, b4, y, aY, aZ, z, b5, A, a0, a1, a2 int32
	var B, b6, a3, l, f, g, b7, T, al, b8, a4, a5, a6, am, an, U int32
	var q, r, V, a7, b9, a8, C, ca, cb, a9, ba, ao, s, ap, aq, W int32
	var ar, cc, cd, bb, bc, bd, be, X, Y, ce, cf, cg, bf, ch, D, bg int32
	var j, ci, cj, ck, cl, cm, cn, co, cp, bh, cq, cr, cs, ct, bi, cu int32
	var bj, cv, cw, as, bk, cx, cy, bl, bm, bn, Z, cz, cA, bo, cB, aa int32
	var cC, cD, cE, cF, E, F, at, bp, bq, cG, cH, ab, h, au, cI, cJ int32
	var br, G, cK, cL, bs, cM, H, cN, bt, cO, av, cP, bu, cQ, bv, cR int32
	var cS, cT, bw, bx, cU, ac, cV, cW, by, cX, I, cY, bz, cZ, bA, c0 int32
	var c1, d, c2, c3 int32
	_, _, _ = co, cs, c2
	aw = 0
	bB = m.G0
	c = bB - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aw
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(bC)
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(bD)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(ad+-5) {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ax = 0
	N = aw
	O = 1
	P = ax
	Q = ax
k:
	m.StepsLeft = b - 1
	Fn3421(m, O, Q, 0, N, P)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	p = l0 + 64
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bU != 9 {
		aR = aK
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, _consts[75]))
	bW = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	aQ = Fn4849(m, p, 8462775, bV, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aQ == 0 {
		goto d
	}
	aR = aQ
x:
	if u == 0 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	bZ = Fn4848(m, u, 8398149, bY)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	R = bZ
l:
	v = i + 16
	ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ak&8 != 0 {
		D = 97
		goto e
	}
	if ak&2 == 0 {
		goto o
	}
	S = 99
	if uint32(ai) < 3 {
		D = S
		goto e
	}
	aU = v + ai
	e = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aU+-3) < uint32(e) {
		D = S
		goto e
	}
	k = aU + -2 - e
	aV = 0
	if e&3 == aV {
		goto p
	}
	if k == 0 {
		goto p
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b3 != 58 {
		goto A
	}
	q = e
	r = k
f:
	V = q
	a7 = r
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b9 != 58 {
		goto C
	}
	C = V
D:
	if C == 0 {
		D = S
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if ca != 47 {
		goto E
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if cb == 47 {
		goto F
	}
E:
	e = C + 1
	goto z
G:
	u = 0
	goto i
w:
	ae = l0 + 48
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bF != 6 {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ay
	i = ay
I:
	if i != 0 {
		goto J
	}
	bJ = *(*int32)(unsafe.Add(a, 12))
	ai = bJ
K:
	aK = 0
	if ad == 2 {
		u = aK
		goto i
	}
	aj = l0 + 80
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bP != 4 {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bQ
M:
	aM = 4
	if ad != aM {
		u = 0
		goto i
	}
	aN = l0 + 96
	aO = 9
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aP == aO {
		u = aN
		goto i
	}
	if aP == 1 {
		goto G
	}
	N = 15
	O = aO
	P = aN
	Q = aM
	goto k
a:
	m.StepsLeft = b
	return
q:
	N = 16
	O = 9
	P = ae
	Q = 1
	goto k
H:
	m.StepsLeft = b - 1
	bG = Fn3453(m, ae, c+56, 1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i = bI
	goto I
J:
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = i + 16
	if n&3 == 0 {
		o = n
		goto g
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bK != 0 {
		goto N
	}
	aJ = n - n
O:
	if az == aJ {
		ai = az
		goto K
	}
	goto q
h:
	aJ = t - n
	goto O
g:
	aA = o + -5
	aB = o + -4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 4
	aD = aA + aC
	ag = aB + aC
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	aF = -2139062144
	if (16843008-aE|aE)&aF == aF {
		aA = aD
		aB = ag
		goto P
	}
	aG = aD
	ah = ag
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 1
	aI = aG + aH
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bO != 0 {
		aG = aI
		ah = ah + aH
		goto Q
	}
	t = aI
	goto h
N:
	J = i + 17
	if J&3 == 0 {
		o = J
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bL == 0 {
		t = J
		goto h
	}
	K = i + 18
	if K&3 == 0 {
		o = K
		goto g
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bM == 0 {
		t = K
		goto h
	}
	L = i + 19
	if L&3 == 0 {
		o = L
		goto g
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bN == 0 {
		t = L
		goto h
	}
	af = i + 20
	if af&3 != 0 {
		t = af
		goto h
	}
	o = af
	goto g
L:
	aL = 3
	m.StepsLeft = b - 1
	bR = Fn3446(m, aj, c+76, aL)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto M
	}
	N = 0
	O = 9
	P = aj
	Q = aL
	goto k
y:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if b1&16 != 0 {
		R = 0
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, _consts[78]))
	if aS != 0 {
		R = aS
		goto l
	}
	m.StepsLeft = b - 1
	aT = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = aT
	R = aT
	goto l
o:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(bg)
	m.StepsLeft = b - 1
	j = Fn2969(m, v, c+72, ak&1|8, bg, R)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if j != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(D)
	goto o
F:
	a9 = 8556296
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ba == 0 {
		be = a9
		goto S
	}
	ao = i + 17
	s = a9
	ap = 6
	aq = ba
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = aq & 255
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ar == 0 {
		X = s
		Y = W
		goto m
	}
	if ap == 0 {
		X = s
		Y = W
		goto m
	}
	if aq&255 == ar {
		goto U
	}
	m.StepsLeft = b - 1
	cc = Fn7086(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cd = Fn7086(m, ar)
	a = m.M
	b = m.StepsLeft
	if cc != cd {
		X = s
		Y = W
		goto m
	}
U:
	bb = 1
	bc = s + bb
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bd != 0 {
		ao = ao + bb
		s = bc
		ap = ap + -1
		aq = bd
		goto T
	}
	be = bc
S:
	X = be
	Y = 0
m:
	m.StepsLeft = b - 1
	ce = Fn7086(m, Y)
	a = m.M
	b = m.StepsLeft
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	m.StepsLeft = b - 1
	cg = Fn7086(m, cf)
	a = m.M
	b = m.StepsLeft
	if ce-cg == 0 {
		D = S
		goto e
	}
	bf = 0
	m.StepsLeft = b - 1
	Fn6840(m, bf, 2, 8423729, bf)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
n:
	C = 0
	goto D
c:
	if l == 0 {
		goto n
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b7 == 58 {
		an = f
		U = g
		goto r
	}
	if uint32(g) < 4 {
		an = f
		U = g
		goto r
	}
	T = f
	al = g
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	a4 = b8 ^ 976894522
	a5 = -2139062144
	if (16843008-a4|a4)&a5 != a5 {
		q = T
		r = al
		goto f
	}
	a6 = T + 4
	am = al + -4
	if 3 < uint32(am) {
		T = a6
		al = am
		goto V
	}
	an = a6
	U = am
r:
	if U == 0 {
		goto n
	}
	q = an
	r = U
	goto f
p:
	l = base.B2i32(k != aV)
	f = e
	g = k
	goto c
A:
	w = k + -1
	aW = 0
	aX = base.B2i32(w != aW)
	x = e + 1
	if x&3 == aW {
		l = aX
		f = x
		g = w
		goto c
	}
	if w == 0 {
		l = aX
		f = x
		g = w
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b4 == 58 {
		q = x
		r = w
		goto f
	}
	y = k + -2
	aY = 0
	aZ = base.B2i32(y != aY)
	z = e + 2
	if z&3 == aY {
		l = aZ
		f = z
		g = y
		goto c
	}
	if y == 0 {
		l = aZ
		f = z
		g = y
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if b5 == 58 {
		q = z
		r = y
		goto f
	}
	A = k + -3
	a0 = 0
	a1 = base.B2i32(A != a0)
	a2 = 3
	B = e + a2
	if B&a2 == a0 {
		l = a1
		f = B
		g = A
		goto c
	}
	if A == 0 {
		l = a1
		f = B
		g = A
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if b6 == 58 {
		q = B
		r = A
		goto f
	}
	a3 = k + -4
	l = base.B2i32(a3 != 0)
	f = e + 4
	g = a3
	goto c
C:
	a8 = a7 + -1
	if a8 != 0 {
		V = V + 1
		a7 = a8
		goto B
	}
	goto n
R:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if cj&2 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ck = Fn2933(m, j, 6, 0, 1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	cm = Fn2933(m, j, 6, 2, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto s
	}
W:
	m.StepsLeft = b - 1
	co = Fn2924(m, j, 3)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bh = 0
	m.StepsLeft = b - 1
	Fn6840(m, bh, 2, 8462310, bh)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
s:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if cr != 99 {
		goto X
	}
	m.StepsLeft = b - 1
	cs = Fn2946(m, j, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
X:
	bi = -1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch cu + bi {
	case 0, 1, 2, 3, 4:
		goto Y
	case 5:
		goto t
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto ab
	default:
		d = bi
	}
b:
	m.StepsLeft = b - 1
	c2 = Fn2924(m, j, 3)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if -1 < d {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
u:
	d = 0
	goto b
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	cR = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	if cR == 0 {
		d = -1
		goto b
	}
	m.StepsLeft = b - 1
	cS = Fn3144(m, bv, c+56, 6)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		goto ad
	}
	bw = -1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cU = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	m.StepsLeft = b - 1
	ac = Fn2934(m, j, bx+16, cU)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if ac == -1 {
		I = bw
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	by = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	if ac != by {
		goto ae
	}
	I = ac
v:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if cY == 0 {
		d = I
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	if bA != 0 {
		d = I
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn5416(m, c0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	d = I
	goto b
Z:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	cC = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if cC == 0 {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	E = cE
	F = 0
	at = cF
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 0 {
		d = F
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if bp == 6 {
		goto ag
	}
	if bp == 0 {
		H = F
		goto j
	}
	m.StepsLeft = b - 1
	bq = Fn5123(m, E)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ab = bq
	h = bq
ah:
	au = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if au == 0 {
		G = F
		goto ai
	}
	m.StepsLeft = b - 1
	cI = Fn2934(m, j, ab+16, au)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if cI != br {
		goto aj
	}
	G = au + F
ai:
	if h == 0 {
		H = G
		goto j
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if cK&64 != 0 {
		H = G
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = cL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		H = G
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	H = G
j:
	E = E + (cD<<1&8 ^ 24)
	F = H
	at = at + -1
	goto af
t:
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bm == 0 {
		goto u
	}
	bn = -1
	m.StepsLeft = b - 1
	Z = Fn2934(m, j, bl+16, bm)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if Z == -1 {
		d = bn
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if Z != bo {
		goto ak
	}
	d = Z
	goto b
Y:
	m.StepsLeft = b - 1
	Fn5114(m, p)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto t
ab:
	bj = -1
	m.StepsLeft = b - 1
	cv = Fn2949(m, aR, j, bj, c+56)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		d = bj
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if !(as <= -1) {
		d = as
		goto b
	}
	bk = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8422300, c)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	d = bk
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8495199, c+16)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	d = bn
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = br
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8430577, c+32)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bt = -1
	if h == 0 {
		d = bt
		goto b
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if cO&64 != 0 {
		d = bt
		goto b
	}
	av = -1
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = cP + av
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		d = av
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	d = av
	goto b
ag:
	cH = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = cH
	h = 0
	goto ah
ad:
	d = -1
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8495199, c+48)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	I = bw
	goto v
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto d
}
func Fn3088(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, aT, b, aU, s, L, aV, f, t, o, aW, N, O, aX, P, Q int32
	var p, aY, aZ, a0, l, u, q, a1, a2, R, g, r, v, a3, a4, S int32
	var T, w, x, d, y, n, U, e, z, V, a5, W, a6, X, Y, h int32
	var Z, a7, aa, a8, ab, ac, A, j, ad, a9, ae, ba, af, ag, ah, ai int32
	var aj, B, ak, bb, C, al, am, an, D, ao, ap, aq, E, bc, ar, as int32
	var bd, F, at, be, au, bf, av, aw, i, ax, bg, ay, bh, az, aA, G int32
	var k, aB, bi, aC, bj, aD, aE, aF, aG, aH, aI, bk, H, aJ, aK, aL int32
	var I, aM, aN, aO, J, bl, aP, aQ, aR, bm int32
	var aS int64
	_, _ = bb, bk
	K = 0
	aT = m.G0
	b = aT - 176
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = s & 64
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = K
	t = aU * 24
	o = aV
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t == 0 {
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aW == 0 {
		p = f
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O&64 == 0 {
		p = f
		goto a
	}
	if L == 0 {
		goto i
	}
	if O&4 == 0 {
		p = f
		goto a
	}
i:
	if 2 < f {
		P = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+152+f<<2))) = N
	aX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	P = aX
j:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	p = Q
a:
	f = p
	t = t + -24
	o = o + 24
	goto g
h:
	if L != 0 {
		d = f
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	l = f
	u = a0
	q = aZ
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if u == 0 {
		d = l
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if a1 == 0 {
		x = l
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	if R == 0 {
		x = l
		goto b
	}
	g = l
	r = 0
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if r == 8 {
		x = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(R+r)))
	if v == 0 {
		w = g
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if a3&64 == 0 {
		w = g
		goto e
	}
	if 2 < g {
		S = g
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+152+g<<2))) = v
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	S = a4
m:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
	w = T
e:
	g = w
	r = r + 4
	goto l
d:
	if d == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y&2 == 0 {
		goto o
	}
	n = 8406510
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if s&268435524 != 0 {
		goto p
	}
	z = 8581403
	if e == 0 {
		X = z
		Y = z
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if V == 0 {
		W = 8581403
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = a5 + 16
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = W
	Y = a6 + 16
q:
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h == 0 {
		ab = z
		ac = 8581403
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Z == 0 {
		aa = 8581403
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = a7 + 16
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = aa
	ac = a8 + 16
s:
	A = 8581403
	j = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if j == 0 {
		af = A
		ag = A
		ah = A
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ad == 0 {
		ae = 8581403
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = a9 + 16
v:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = ae
	ag = 8550478
	ah = ba + 16
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = X
	if e != 0 {
		goto w
	}
	ai = 8581403
x:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+28))) = Y
	*(*int32)(unsafe.Add(a, uint32(b+36))) = ab
	if h != 0 {
		goto y
	}
	aj = 8581403
z:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+52))) = af
	*(*int32)(unsafe.Add(a, uint32(b+56))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+60))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if 1 < d {
		goto A
	}
	B = 8581403
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = B
	if e != 0 {
		goto C
	}
	ak = 8581403
D:
	bb = base.B2i32(3 < d)
	if 3 < d {
		goto E
	}
	C = 8581403
F:
	if h != 0 {
		goto G
	}
	al = C
H:
	if e != 0 {
		goto I
	}
	am = C
J:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = am
	if h != 0 {
		goto K
	}
	an = 8581403
L:
	if 3 < d {
		goto M
	}
	D = 8581403
N:
	if j != 0 {
		goto O
	}
	ao = D
P:
	if h != 0 {
		goto Q
	}
	ap = D
R:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	if j != 0 {
		goto S
	}
	aq = 8581403
T:
	if 3 < d {
		goto U
	}
	E = 8581403
V:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bc != 0 {
		goto W
	}
	ar = E
X:
	if j != 0 {
		goto Y
	}
	as = E
Z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = as
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	m.StepsLeft = c - 1
	Fn5345(m, 1, 8559682, b)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = x
	u = u + -1
	q = q + (aY<<1&8 ^ 24)
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s & -17
	m.G0 = b + 176
	m.StepsLeft = c
	return
o:
	if y&1 != 0 {
		n = 8495796
		goto c
	}
	if y&268435456 != 0 {
		n = 8461127
		goto c
	}
	n = 8416206
	goto c
p:
	F = 8581403
	if e == 0 {
		av = F
		aw = F
		goto aa
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if at == 0 {
		au = 8581403
		goto ab
	}
	be = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = be + 16
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = au
	aw = bf + 16
aa:
	i = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if i == 0 {
		az = F
		aA = 8581403
		goto ac
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ax == 0 {
		ay = 8581403
		goto ad
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = bg + 16
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = ay
	aA = bh + 16
ac:
	G = 8581403
	k = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if k == 0 {
		aD = G
		aE = G
		aF = G
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aB == 0 {
		aC = 8581403
		goto af
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = bi + 16
af:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aD = aC
	aE = 8550478
	aF = bj + 16
ae:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = av
	if e != 0 {
		goto ag
	}
	aG = 8581403
ah:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = aG
	*(*int32)(unsafe.Add(a, uint32(b+104))) = aw
	*(*int32)(unsafe.Add(a, uint32(b+112))) = az
	if i != 0 {
		goto ai
	}
	aH = 8581403
aj:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = aH
	*(*int32)(unsafe.Add(a, uint32(b+120))) = aA
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+132))) = aE
	*(*int32)(unsafe.Add(a, uint32(b+136))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	if e != 0 {
		goto ak
	}
	aI = 8581403
al:
	bk = base.B2i32(3 < d)
	if 3 < d {
		goto am
	}
	H = 8581403
an:
	if i != 0 {
		goto ao
	}
	aJ = H
ap:
	if e != 0 {
		goto aq
	}
	aK = H
ar:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = aK
	if i != 0 {
		goto as
	}
	aL = 8581403
at:
	if 3 < d {
		goto au
	}
	I = 8581403
av:
	if k != 0 {
		goto aw
	}
	aM = I
ax:
	if i != 0 {
		goto ay
	}
	aN = I
az:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = aN
	if k != 0 {
		goto aA
	}
	aO = 8581403
aB:
	if 3 < d {
		goto aC
	}
	J = 8581403
aD:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bl != 0 {
		goto aE
	}
	aP = J
aF:
	if k != 0 {
		goto aG
	}
	aQ = J
aH:
	*(*int32)(unsafe.Add(a, uint32(b+140))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U + 16
	if 1 < d {
		goto aI
	}
	aR = 8581403
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	m.StepsLeft = c - 1
	Fn5345(m, 1, 8559613, b+80)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ai = 8550478
	goto x
y:
	aj = 8550478
	goto z
A:
	B = 8435482
	goto B
C:
	ak = 8558063
	goto D
E:
	C = ak
	goto F
G:
	al = 8570457
	goto H
I:
	am = al
	goto J
K:
	an = 8558063
	goto L
M:
	D = an
	goto N
O:
	ao = 8570457
	goto P
Q:
	ap = ao
	goto R
S:
	aq = 8558063
	goto T
U:
	E = aq
	goto V
W:
	ar = 8570457
	goto X
Y:
	as = ar
	goto Z
f:
	m.StepsLeft = c
	return
ag:
	aG = 8550478
	goto ah
ai:
	aH = 8550478
	goto aj
ak:
	aI = 8558063
	goto al
am:
	H = aI
	goto an
ao:
	aJ = 8570457
	goto ap
aq:
	aK = aJ
	goto ar
as:
	aL = 8558063
	goto at
au:
	I = aL
	goto av
aw:
	aM = 8570457
	goto ax
ay:
	aN = aM
	goto az
aA:
	aO = 8558063
	goto aB
aC:
	J = aO
	goto aD
aE:
	aP = 8570457
	goto aF
aG:
	aQ = aP
	goto aH
aI:
	aR = 8435482
	goto aJ
}
func Fn3091(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, O, y, P, Q, z, g, at, b, au, A, av, aw, ax, R, ay int32
	var az, S, aA, aB, aC, r, s, B, T, aD, aE, aF, U, aG, aH, aI int32
	var V, W, aJ, aK, X, aL, t, C, d, e, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, Y, a2, a3, a4, u, v int32
	var D, a5, Z, a6, a7, a8, aa, a9, ba, bb, ab, ac, bc, bd, E, be int32
	var l, ad, n, ae, F, af, ag, G, h, bf, f, bg, bh, o, ah, H int32
	var ai, aj, I, i, bi, J, bj, p, bk, ak, al, bl, bm, bn, bo, bp int32
	var am, bq, br, bs, an, ao, bt, bu, ap, bv, w, K, bw, q, aq, L int32
	var ar, as, N, j, bx, x int32
	var by, bz, bA, bB int64
	k = *(*int32)(unsafe.Add(a, _consts[79]))
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(O-y) < 328 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 328
	b = y
h:
	base.MemoryCopy(m, b, l0, int32(328))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au & -129
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	av = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if av&128 == A {
		R = A
		goto i
	}
	m.StepsLeft = c - 1
	aw = Fn5359(m)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = aw
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ay == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	S = Fn5415(m, az<<4)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = S
	s = aB
	B = aC << 4
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == 0 {
		goto b
	}
	by = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bz
	T = 16
	r = r + T
	s = s + T
	B = B + -16
	goto j
g:
	P = O - k
	Q = 344
	if uint32(Q) < uint32(P) {
		goto k
	}
	z = Q
l:
	m.StepsLeft = c - 1
	g = Fn5415(m, z)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[79])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + z
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 344
	b = g + 16
	goto h
k:
	z = P
	goto l
a:
	m.StepsLeft = c
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1473
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aD&8 != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	U = Fn5415(m, aE*24-aF<<2)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = aI << 2
	W = aH*24 - V
	if W == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	base.MemoryCopy(m, U, aJ+V, W)
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	X = U - aK<<2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = X
	C = aL * 24
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if C == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = c - 1
	e = Fn3100(m, d, b, l0)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	aN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if d != aN {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
o:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aO != d {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aP != d {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aQ != d {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aR != d {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aS != d {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aT != d {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
u:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aU != d {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
v:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aV != d {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
w:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aW != d {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
x:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aX != d {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
y:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aY != d {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aZ != d {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e
A:
	t = t + 24
	C = C + -24
	goto n
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a0 == 0 {
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Y = Fn5415(m, a1<<4)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = Y
	v = a3
	D = a4 << 4
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D != 0 {
		bA = *(*int64)(unsafe.Add(a, uint32(v)))
		a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
		*(*int32)(unsafe.Add(a, uint32(u+8))) = a5
		*(*int64)(unsafe.Add(a, uint32(u))) = bA
		Z = 16
		u = u + Z
		v = v + Z
		D = D + -16
		goto C
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if a6&8 != 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	aa = Fn5415(m, a7*24-a8<<2)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ab = bb << 2
	ac = ba*24 - ab
	if ac == 0 {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryCopy(m, aa, bc+ab, ac)
D:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	E = aa - bd<<2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = E
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l == E+be*24 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ae-F) < 40 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 40
	f = F
G:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	base.MemoryCopy(m, f, ad, int32(40))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f
	m.StepsLeft = c - 1
	Fn3096(m, f+24)
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bh == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ah-H) < 8 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 8
	J = H
I:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = J
	bj = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	bB = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(J))) = bB
	p = 0
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == 8 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(bk+p)))
	if ak == 0 {
		goto K
	}
	m.StepsLeft = c - 1
	al = Fn3100(m, ak, b, l0)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	bm = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(bm+p))) = al
K:
	p = p + 4
	goto J
d:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if bn&8 != 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.StepsLeft = c - 1
	am = Fn5415(m, bo*24-bp<<2)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+140))
	an = bs << 2
	ao = br*24 - an
	if ao == 0 {
		goto L
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	base.MemoryCopy(m, am, bt+an, ao)
L:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ap = am - bu<<2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ap
	bv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	w = ap
	K = bv * 24
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if K == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	q = *(*int32)(unsafe.Add(a, _consts[79]))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aq-L) < 40 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 40
	x = L
O:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	base.MemoryCopy(m, x, bw, int32(40))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = b
	w = w + 24
	K = K + -24
	goto M
F:
	af = ae - n
	ag = 56
	if uint32(ag) < uint32(af) {
		goto P
	}
	G = ag
Q:
	m.StepsLeft = c - 1
	h = Fn5415(m, G)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[79])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + G
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 56
	f = h + 16
	goto G
P:
	G = af
	goto Q
e:
	l = l + 24
	goto E
H:
	ai = ah - o
	aj = 24
	if uint32(aj) < uint32(ai) {
		goto R
	}
	I = aj
S:
	m.StepsLeft = c - 1
	i = Fn5415(m, I)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[79])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + I
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 24
	J = i + 16
	goto I
R:
	I = ai
	goto S
f:
	m.StepsLeft = c
	return b
N:
	ar = aq - q
	as = 56
	if uint32(as) < uint32(ar) {
		goto T
	}
	N = as
U:
	m.StepsLeft = c - 1
	j = Fn5415(m, N)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[79])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + N
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 56
	x = j + 16
	goto O
T:
	N = ar
	goto U
}
func Fn3169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, d, h, bf, bg, bh, bi, at, au, bj, bk, L, N, bl, av, O int32
	var aw, v, w, bm, ax, bn, bo, ay, P, az, Q, R, bp, bq, q, l int32
	var aA, aB, S, T, U, br, V, e, bs, aC, x, aD, W, bt, bu, r int32
	var X, bv, bw, Y, aE, aF, y, aG, z, Z, aH, g, A, bx, aI, by int32
	var aa, aJ, n, aK, B, ab, aL, bz, bA, C, D, bB, bC, ac, bD, aM int32
	var ad, ae, af, aN, aO, aP, aQ, aR, ag, bE, o, bF, bG, aS, bH, bI int32
	var bJ, aT, aU, bK, bL, bM, aV, bN, bO, bP, aW, bQ, bR, E, bS, bT int32
	var aX, s, bU, bV, ah, bW, aY, F, ai, aZ, bX, bY, aj, ak, bZ, a0 int32
	var al, a1, G, H, b0, a2, b1, b2, a3, am, a4, an, t, b3, b4, p int32
	var a5, b5, b6, a6, b7, b8, a7, I, b9, ca, i, cb, cc, cd, ce, cf int32
	var ao, cg, ch, ap, ci, cj, ck, a8, cl, cm, f, cn, co, cp, a9, ba int32
	var aq, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, J, ar, cB, cC int32
	var u, cD, cE, cF, K, cG, bb, cH, cI, cJ, cK, cL, j, cM, k, cN int32
	var cO, bc, cP, cQ, cR, c int32
	var as, cS, bd float64
	_, _ = bj, bX
	be = m.G0
	d = be - 32
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 == 0 {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h != bf {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = bg
	aK = bh
G:
	if 16 <= n {
		aX = n
		goto v
	}
	if -1 < n {
		goto H
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B == 0 {
		goto k
	}
	ab = l0 + 24
	if n == -1 {
		F = B
		ai = ab
		goto w
	}
	aL = -2 - n
	bz = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if uint32(bz*24) <= uint32(aL) {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+16))
	C = bA + aL
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if D == l1 {
		p = C
		goto h
	}
	if D == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bB != bC {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac != bD {
		goto g
	}
	aM = 16
	ad = 0
	if ac == ad {
		ag = ad
		goto x
	}
	ae = D + aM
	af = l1 + aM
	aN = ac
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aO != aP {
		goto J
	}
	aQ = 1
	aR = aN + -1
	if aR != 0 {
		ae = ae + aQ
		af = af + aQ
		aN = aR
		goto I
	}
	ag = ad
x:
	if ag == 0 {
		p = C
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	F = bE
	ai = ab
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 0 {
		aj = aZ
		goto K
	}
	m.StepsLeft = b - 1
	bX = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = bY
K:
	ak = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak+(bZ|aj)<<2)))
	if a0 == -1 {
		goto y
	}
	al = ak + a0
	a1 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if a1 == l1 {
		an = al
		goto z
	}
	G = al
	H = a1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if b0 != aj {
		goto l
	}
	if H == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a2 != b1 {
		goto l
	}
	m.StepsLeft = b - 1
	b2 = Fn7207(m, H+16, l1+16, a2)
	a = m.M
	b = m.StepsLeft
	if b2 == 0 {
		an = G
		goto z
	}
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if a3 == -1 {
		goto y
	}
	am = ak + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if a4 != l1 {
		G = am
		H = a4
		goto L
	}
	an = am
z:
	t = an
M:
	if t == 0 {
		goto k
	}
	if l3 == 0 {
		p = t
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b4 - t + -2
	p = t
h:
	a5 = 1
	if l2 != a5 {
		goto N
	}
	m.StepsLeft = b - 1
	b5 = Fn5140(m, p)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	c = b5
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
d:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cN & -9
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = cO + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	if bc != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	c = k
	goto b
c:
	m.StepsLeft = b - 1
	Fn5095(m, d+16)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	k = j
	goto d
e:
	j = 1
	goto c
m:
	ar = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(cB) < 1073741824 {
		c = ar
		goto b
	}
	if J == 0 {
		goto P
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if cC&4 == 0 {
		c = ar
		goto b
	}
P:
	m.StepsLeft = b - 1
	u = Fn118(m, l0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if u == 0 {
		c = ar
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+208))
	if cF == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	K = Fn3126(m, u, l1)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb&8 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bb | 8
	m.StepsLeft = b - 1
	cH = Fn3169(m, u, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = cJ & -9
	c = cH
	goto b
n:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+208))
	if ca == 0 {
		J = I
		goto m
	}
	if l2 == 2 {
		c = 0
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn3126(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cc&8 != 0 {
		J = I
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ce | 8
	m.StepsLeft = b - 1
	Fn3132(m, l0, l1, d+16)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn5140(m, d+16)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+16)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if l2 != 1 {
		k = ao
		goto d
	}
	if ao == 0 {
		k = ao
		goto d
	}
	ap = 0
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	if ci != 0 {
		k = ap
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+196))
	if ck == 0 {
		k = ap
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a8&1 != 0 {
		k = ap
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a8 | 1
	m.StepsLeft = b - 1
	Fn3135(m, l0, l1, d+16)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cm & -2
	f = d + 16
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch cn + -3 {
	case 0:
		goto e
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	default:
	}
Y:
	j = 0
	goto c
k:
	I = 0
	goto n
o:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aY == 0 {
		goto k
	}
	F = aY
	ai = l0 + 24
	goto w
p:
	if l3 == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto o
i:
	ah = 0
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	if bW == ah {
		I = ah
		goto n
	}
	c = ah
	goto b
v:
	s = l0 + aX
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bU != 0 {
		p = s
		goto h
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	if bV&1 != 0 {
		J = s
		goto m
	}
	I = s
	goto n
q:
	if l2 != 2 {
		goto Z
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if bF&2 != 0 {
		c = 1
		goto b
	}
B:
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = bT
	goto v
u:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if bi == 0 {
		goto aa
	}
	at = h + 84
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au != 0 {
		L = au
		goto ab
	}
	m.StepsLeft = b - 1
	bj = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = bk
ab:
	N = *(*int32)(unsafe.Add(a, uint32(at)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = *(*int32)(unsafe.Add(a, uint32(N+(bl|L)<<2)))
	if av == -1 {
		goto C
	}
	O = N + av
	aw = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aw == l1 {
		Q = O
		goto D
	}
	v = O
	w = aw
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bm != L {
		goto r
	}
	if w == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ax != bn {
		goto r
	}
	m.StepsLeft = b - 1
	bo = Fn7207(m, w+16, l1+16, ax)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		Q = v
		goto D
	}
r:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ay == -1 {
		goto C
	}
	P = N + ay
	az = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if az != l1 {
		v = P
		w = az
		goto ac
	}
	Q = P
D:
	R = Q
ad:
	if R != 0 {
		goto ae
	}
aa:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bp != 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bq != 0 {
		goto i
	}
	goto p
ae:
	q = *(*int32)(unsafe.Add(a, uint32(R)))
	l = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if l&14 == 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, _consts[81]))
	if aA != 0 {
		e = aA
		goto af
	}
	aB = 11252760
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(aB)))
	if S != 0 {
		goto ah
	}
	V = 0
E:
	e = V
af:
	bs = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bs == e {
		goto s
	}
	if l&8 == 0 {
		goto ai
	}
	if e == 0 {
		goto f
	}
	if e == h {
		goto f
	}
	aC = h
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if x == 0 {
		goto ak
	}
	if x != e {
		aC = x
		goto aj
	}
ak:
	if x == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aD = Fn5198(m, e+84, l1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(aD)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if bt&4 == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if bu == e {
		r = W
		goto al
	}
f:
	r = 0
al:
	if r == 0 {
		goto am
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if l&16 != 0 {
		g = r
		A = X
		goto j
	}
	if X&16 == 0 {
		g = r
		A = X
		goto j
	}
am:
	if l&1 != 0 {
		goto s
	}
ai:
	if l&4 == 0 {
		goto an
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bv != h {
		goto p
	}
	goto i
C:
	R = 0
	goto ad
j:
	if A&16 != 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if bx == 0 {
		goto ao
	}
	if l3 == 0 {
		o = g
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	o = g
	goto q
s:
	g = q
	A = l
	goto j
ah:
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T == 0 {
		goto ap
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if br != 1 {
		V = U
		goto E
	}
	if U != 0 {
		V = U
		goto E
	}
ap:
	aB = S + 32
	goto ag
an:
	bw = *(*int32)(unsafe.Add(a, uint32(q)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if e != 0 {
		goto aq
	}
	aH = 0
ar:
	if aH == 0 {
		goto i
	}
	g = q
	A = l
	goto j
aq:
	aE = 1
	if Y == e {
		Z = aE
		goto F
	}
	aF = Y
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if y == 0 {
		goto at
	}
	if y != e {
		aF = y
		goto as
	}
at:
	if y != 0 {
		Z = aE
		goto F
	}
	aG = e
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if z == Y {
		goto av
	}
	if z != 0 {
		aG = z
		goto au
	}
av:
	Z = base.B2i32(z != 0)
F:
	aH = Z
	goto ar
ao:
	aI = 0
	by = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if by&33554431 == aI {
		aa = aI
		goto aw
	}
	aa = g
aw:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if l3 == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
ax:
	n = aJ
	aK = aa
	goto G
H:
	if n == 0 {
		goto i
	}
	o = aK
	goto q
J:
	ag = aO - aP
	goto x
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(o)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if aS != 0 {
		goto ay
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if bH&2 == 0 {
		goto B
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aT = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + aT
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + aT
	aU = 0
	m.StepsLeft = b - 1
	Fn5351(m, aU, 8391708, d)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c = aU
	goto b
ay:
	m.StepsLeft = b - 1
	bL = Fn3130(m, o, l1, aS, l0, d+16)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto az
	}
	aV = 0
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	if bN == aV {
		goto B
	}
	c = aV
	goto b
a:
	m.StepsLeft = b
	return 0
az:
	if l2 != 1 {
		goto aA
	}
	m.StepsLeft = b - 1
	bO = Fn5140(m, d+16)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	E = bO
t:
	m.StepsLeft = b - 1
	Fn5095(m, d+16)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c = E
	goto b
aA:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if aW == 1 {
		E = 0
		goto t
	}
	if aW == 10 {
		bQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
		bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+16)))
		E = base.B2i32(bR != 1)
		goto t
	}
	E = 1
	goto t
y:
	t = 0
	goto M
N:
	if 0 < l2 {
		c = a5
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if a6 != 10 {
		a7 = a6
		goto aB
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+16)))
	a7 = b8
aB:
	c = base.B2i32(a7&255 != 1)
	goto b
X:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	f = cA + 8
	goto Q
W:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	j = base.B2i32(cz != 0)
	goto c
V:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if cv == 50 {
		goto e
	}
	m.StepsLeft = b - 1
	cw = Fn5141(m, f)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	j = cw
	goto c
U:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+24))
	j = base.B2i32(cs != 0)
	goto c
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if 1 < uint32(ba) {
		goto e
	}
	aq = 0
	if ba == aq {
		j = aq
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+16)))
	if cq == 48 {
		j = aq
		goto c
	}
	goto e
S:
	as = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_eq(as, as) != 0 {
		bd = as
		goto aC
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(f)))
	bd = cS
aC:
	if base.F64_ne(bd, float64(0)) != 0 {
		goto e
	}
	goto Y
R:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	j = base.B2i32(co != 0)
	goto c
A:
	m.StepsLeft = b - 1
	cK = Fn3169(m, u, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	c = cK
	goto b
O:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cQ&-1008 != 0 {
		c = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	c = k
	goto b
}
func Fn3401(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b4, c, b5, b6, b7, b8, B, b9, ax, N, ca, ay, cb, C, az, O int32
	var P, aA, g, f, u, aB, k, cc, cd, ce, cf, cg, ch, ci, cj, r int32
	var ck, aC, Q, cl, aD, R, cm, aE, S, cn, aF, T, co, aG, U, cp int32
	var aH, aI, cq, V, aJ, cr, aK, aL, D, cs, W, ct, cu, X, cv, aM int32
	var aN, cw, d, h, Y, aO, E, v, cx, aP, aQ, Z, aa, aR, aS, cy int32
	var cz, aT, F, aU, G, aV, cA, aW, aX, ab, cB, aY, cC, aZ, cD, cE int32
	var cF, cG, ac, cH, cI, w, cJ, cK, cL, cM, i, cN, a0, ad, cO, a1 int32
	var cP, a2, cQ, cR, cS, cT, ae, cU, cV, x, cW, cX, cY, cZ, l, c0 int32
	var a3, af, c1, a4, c2, a5, c3, c4, c5, c6, ag, c7, c8, c9, da, db int32
	var ah, a6, dc, dd, de, df, dg, dh, a7, di, dj, a8, a9, ba, ai, y int32
	var e, aj, ak, bb, dk, bc, bd, be, al, bf, bg, bh, bi, bj, bk, bl int32
	var dl, bm, bn, dm, bo, bp, bq, am, br, bs, bt, bu, bv, bw, dn, do int32
	var dp, dq, z, n, an, dr, ds, dt, bx, du, j, dv, s, dw, dx, dy int32
	var t, dz, dA, dB, o, dC, ao, dD, dE, by, dF, dG, dH, dI, dJ, H int32
	var dK, dL, bz, dM, dN, dO, bA, dP, dQ, dR, bB, dS, dT, dU, bC, dV int32
	var dW, bD, dX, dY, bE, ap, dZ, bF, d0, bG, d1, d2, d3, d4, aq, d5 int32
	var bH, bI, d6, I, bJ, bK, bL, bM, d7, d8, A, p, d9, ea, bN, ar int32
	var eb, bO, ec, q, bP, J, ed, bQ, bR, as, at, bS, bT, ee, ef, bU int32
	var K, bV, L, bW, eg, au, bX, eh, bY, av, ei, bZ, ej, b0, ek, el int32
	var em, en, aw, eo, ep, eq, er, b1, es, et, eu, ev, ew, b2 int32
	var b3, ex int64
	_ = dd
	b4 = m.G0
	c = b4 - 192
	m.G0 = c
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b5 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
C:
	m.G0 = c + 192
	m.StepsLeft = b
	return
B:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[6]))
	B = l0 + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	if ax == N {
		C = N
		goto D
	}
	m.StepsLeft = b - 1
	ca = Fn5173(m, ax, N)
	a = m.M
	b = m.StepsLeft
	if ca&1 != 0 {
		goto E
	}
	ay = 11250216
F:
	cb = *(*int32)(unsafe.Add(a, uint32(ay)))
	C = cb
D:
	az = C + 40
	O = 8471401
	P = 16
	aA = 0
	g = 5381
	f = aA
	u = aA
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = P + u
	if uint32(aB) < 8 {
		goto H
	}
	k = 33
	cc = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[83]))))
	cd = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))))
	cf = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))))
	ch = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[89]))))
	cj = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))))
	g = (((((((g*k+cc)*k+cd)*k+ce)*k+cf)*k+cg)*k+ch)*k+ci)*k + cj
	f = f + 8
	u = u + -8
	goto G
a:
	m.StepsLeft = b
	return
i:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = b3
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 48
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 176
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aM
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	d = B
	h = b8
	Y = base.B2i32(cw == 8)
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y&1 == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	if E == v {
		aW = aO
		goto I
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if cx&1 == 0 {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)+268))
	if aP != 0 {
		goto K
	}
	aV = 0
L:
	if aV == 0 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = cA
I:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[82]))
	if aX == ab {
		aZ = ab
		goto M
	}
	m.StepsLeft = b - 1
	cB = Fn5173(m, aX, ab)
	a = m.M
	b = m.StepsLeft
	if cB&1 != 0 {
		goto N
	}
	aY = 11250216
O:
	cC = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cC
M:
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+108))
	m.StepsLeft = b - 1
	ac = Fn3563(m, aZ, cD, cG, cE, c+160)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if cI != 6 {
		goto P
	}
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cJ&64 != 0 {
		i = w
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cK + 1
	i = w
l:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[82]))
	if a0 == ad {
		a2 = ad
		goto Q
	}
	m.StepsLeft = b - 1
	cO = Fn5173(m, a0, ad)
	a = m.M
	b = m.StepsLeft
	if cO&1 != 0 {
		goto R
	}
	a1 = 11250216
S:
	cP = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = cP
Q:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	m.StepsLeft = b - 1
	ae = Fn3563(m, a2, cQ, cT, cR, c+160)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if cV != 6 {
		goto T
	}
	x = *(*int32)(unsafe.Add(a, uint32(ae)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cW&64 != 0 {
		l = x
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cX + 1
	l = x
m:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c0)+16))
	af = *(*int32)(unsafe.Add(a, _consts[82]))
	if a3 == af {
		a5 = af
		goto U
	}
	m.StepsLeft = b - 1
	c1 = Fn5173(m, a3, af)
	a = m.M
	b = m.StepsLeft
	if c1&1 != 0 {
		goto V
	}
	a4 = 11250216
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = c2
U:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	m.StepsLeft = b - 1
	ag = Fn3563(m, a5, c3, c6, c4, c+160)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if c8 != 4 {
		goto X
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = c9
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = a6
	dc = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dc
	m.StepsLeft = b - 1
	dd = Fn4816(m, c+96, c+76)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if df == 6 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+176)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
Z:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	di = *(*int32)(unsafe.Add(a, _consts[92]))
	if a7 == di {
		goto aa
	}
	dj = *(*int32)(unsafe.Add(a, _consts[93]))
	if a7 != dj {
		goto n
	}
aa:
	a8 = i + 16
	a9 = 8569519
	ba = int32(*(*int8)(unsafe.Add(a, _consts[94])))
	ai = ba & 255
	if ai != 0 {
		goto ab
	}
	n = a8
b:
	if n == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i
	m.StepsLeft = b - 1
	an = Fn5315(m, 0, 8506700, c+64)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ds&64 != 0 {
		j = an
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = dt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		j = an
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	j = an
g:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if dv != 6 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+176))
	dw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if dw == 0 {
		goto o
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dx&64 != 0 {
		o = s
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dy + 1
	o = s
p:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dC != 0 {
		goto ac
	}
	ao = 8581403
ad:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+16))
	by = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dF == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c+56))) = h
	*(*int32)(unsafe.Add(a, uint32(c+52))) = ao
	*(*int32)(unsafe.Add(a, uint32(c+48))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = by
	m.StepsLeft = b - 1
	dG = Fn5315(m, 0, 8523128, c+32)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	H = dG
af:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dK&64 != 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o)))
	bz = dL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
q:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dN&64 != 0 {
		goto r
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = dO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
r:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if dQ&64 != 0 {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = dR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
s:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if dT&64 != 0 {
		goto t
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l)))
	bC = dU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
t:
	m.StepsLeft = b - 1
	Fn5095(m, c+176)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	dX = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = dX | 32
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	ap = *(*int32)(unsafe.Add(a, _consts[82]))
	if bE == ap {
		bG = ap
		goto ag
	}
	m.StepsLeft = b - 1
	dZ = Fn5173(m, bE, ap)
	a = m.M
	b = m.StepsLeft
	if dZ&1 != 0 {
		goto ah
	}
	bF = 11250216
ai:
	d0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = d0
ag:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+100))
	m.StepsLeft = b - 1
	aq = Fn3563(m, bG, d1, d4, d2, c+160)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if bH != 10 {
		I = aq
		bJ = bH
		goto aj
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+16)))
	I = bI + 8
	bJ = d6
aj:
	bK = bJ & 255
	bL = 8
	bM = base.B2i32(bK == bL)
	if bK != bL {
		d = I
		h = H
		Y = bM
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+4)))
	if d8&32 == 0 {
		d = I
		h = H
		Y = bM
		goto j
	}
	A = H
ak:
	p = B
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if d9 != 8 {
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(p)))
	bN = *(*int32)(unsafe.Add(a, uint32(ea)+16))
	ar = *(*int32)(unsafe.Add(a, _consts[82]))
	if bN == ar {
		q = ar
		goto al
	}
	m.StepsLeft = b - 1
	eb = Fn5173(m, bN, ar)
	a = m.M
	b = m.StepsLeft
	if eb&1 != 0 {
		goto am
	}
	bO = 11250216
an:
	ec = *(*int32)(unsafe.Add(a, uint32(bO)))
	q = ec
al:
	if q == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if J == q {
		au = bP
		goto ao
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if ed&1 == 0 {
		goto ap
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+268))
	if bQ != 0 {
		goto aq
	}
	bW = 0
ar:
	if bW == 0 {
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(p)))
	au = eg
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bX&32 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bX & -33
	eh = *(*int32)(unsafe.Add(a, uint32(p)))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+16))
	av = *(*int32)(unsafe.Add(a, _consts[82]))
	if bY == av {
		b0 = av
		goto as
	}
	m.StepsLeft = b - 1
	ei = Fn5173(m, bY, av)
	a = m.M
	b = m.StepsLeft
	if ei&1 != 0 {
		goto at
	}
	bZ = 11250216
au:
	ej = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = ej
as:
	ek = *(*int32)(unsafe.Add(a, uint32(p)))
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[0]))
	en = *(*int32)(unsafe.Add(a, uint32(em)+100))
	m.StepsLeft = b - 1
	aw = Fn3563(m, b0, ek, en, el, c+160)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if ep != 10 {
		p = aw
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = eq + 8
	goto u
E:
	ay = 11250092
	goto F
av:
	if X == 0 {
		aM = b7
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(X)))
	aM = cv
	goto i
H:
	r = O - u
	switch aB {
	default:
		V = g
	case 1:
		goto aw
	case 2:
		aG = g
		U = r
		goto v
	case 3:
		goto ax
	case 4:
		aE = g
		S = r
		goto w
	case 5:
		goto ay
	case 6:
		aC = g
		Q = r
		goto x
	case 7:
		goto az
	}
aA:
	aJ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aK = aJ + (cr|V)<<2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != -1 {
		goto aC
	}
	X = 0
aD:
	goto av
y:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	V = aH*33 + cq
	goto aA
v:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aH = aG*33 + cp
	aI = U + 1
	goto y
z:
	co = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aG = aF*33 + co
	U = T + 1
	goto v
w:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aF = aE*33 + cn
	T = S + 1
	goto z
A:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aE = aD*33 + cm
	S = R + 1
	goto w
x:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aD = aC*33 + cl
	R = Q + 1
	goto A
az:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[83]))))
	aC = g*33 + ck
	Q = O - u + 1
	goto x
aw:
	aH = g
	aI = r
	goto y
ax:
	aF = g
	T = r
	goto z
ay:
	aD = g
	R = r
	goto A
aC:
	D = aJ + aL
	cs = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cs != V|-2147483648 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if W == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if ct != P {
		goto h
	}
	m.StepsLeft = b - 1
	cu = Fn7207(m, W+16, O, P)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		X = D
		goto aD
	}
h:
	aK = D + 12
	goto aB
k:
	A = h
	goto ak
e:
	aV = G
	goto L
J:
	aT = E
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = base.B2i32(F == v)
	if F == v {
		G = aU
		goto e
	}
	if F != 0 {
		aT = F
		goto aE
	}
	G = aU
	goto e
K:
	aQ = aP + 1
	Z = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = aQ + -1
	aR = 0
	aS = base.B2i32(aa != aR)
	if aa == aR {
		G = aS
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(E)+284))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+Z)))
	if cz != v {
		aQ = aa
		Z = Z + 4
		goto aF
	}
	G = aS
	goto e
P:
	m.StepsLeft = b - 1
	cL = Fn5123(m, ac)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	i = cL
	goto l
N:
	aY = 11250092
	goto O
T:
	m.StepsLeft = b - 1
	cY = Fn5123(m, ae)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	l = cY
	goto m
R:
	a1 = 11250092
	goto S
X:
	m.StepsLeft = b - 1
	da = Fn5109(m, ag, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ah = da
	goto Y
V:
	a4 = 11250092
	goto W
n:
	j = i
	goto g
ab:
	y = 0
	m.StepsLeft = b - 1
	e = Fn7211(m, a8, ba)
	a = m.M
	b = m.StepsLeft
	if e == y {
		z = y
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if aj != 0 {
		goto aG
	}
	n = e
	goto b
c:
	n = z
	goto b
aG:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ak == 0 {
		z = y
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bb != 0 {
		goto aH
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bc = 8
	bd = dk<<(uint(bc)%32) | ak
	be = ai<<(uint(bc)%32) | aj
	if bd != be {
		goto aI
	}
	n = e
	goto b
aH:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bl == 0 {
		z = y
		goto c
	}
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if dl != 0 {
		goto aJ
	}
	bm = 8
	bn = 16
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bo = 24
	bp = bl<<(uint(bm)%32) | ak<<(uint(bn)%32) | dm<<(uint(bo)%32)
	bq = aj<<(uint(bn)%32) | ai<<(uint(bo)%32) | bb<<(uint(bm)%32)
	if bp != bq {
		goto aK
	}
	n = e
	goto b
aI:
	al = e
	bf = bd
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = al + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(al+2))))
	bi = bh & 255
	if bi == 0 {
		goto aM
	}
	bj = bf<<8&65280 | bi
	if bj != be {
		al = bg
		bf = bj
		goto aL
	}
aM:
	if bh&255 != 0 {
		goto aN
	}
	bk = 0
aO:
	n = bk
	goto b
aN:
	bk = bg
	goto aO
aJ:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if dn == 0 {
		z = y
		goto c
	}
	do = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if do != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	dp = Fn7231(m, e, a9)
	a = m.M
	b = m.StepsLeft
	n = dp
	goto b
aK:
	am = e
	br = bp
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = am + 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(am+3))))
	bu = bt & 255
	if bu == 0 {
		goto aR
	}
	bv = (br | bu) << 8
	if bv != bq {
		am = bs
		br = bv
		goto aQ
	}
aR:
	if bt&255 != 0 {
		goto aS
	}
	bw = 0
aT:
	n = bw
	goto b
aS:
	bw = bs
	goto aT
aP:
	m.StepsLeft = b - 1
	dq = Fn7232(m, e, a9)
	a = m.M
	b = m.StepsLeft
	z = dq
	goto c
o:
	m.StepsLeft = b - 1
	t = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+26)) = uint8(dA)
	ex = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ex
	dB = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(t)+24)) = uint16(dB)
	o = t
	goto p
ac:
	ao = 8569223
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = h
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	m.StepsLeft = b - 1
	dI = Fn5315(m, 0, 8523132, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	H = dI
	goto af
ah:
	bF = 11250092
	goto ai
d:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = A
	er = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if er&64 != 0 {
		goto aU
	}
	b1 = 262
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = b1
	es = *(*int32)(unsafe.Add(a, uint32(B)))
	et = *(*int32)(unsafe.Add(a, _consts[0]))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+116))
	m.StepsLeft = b - 1
	Fn3555(m, C, es, eu, c+144)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	ew = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if ew&64 != 0 {
		goto aW
	}
	b2 = 262
aX:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b2
	goto C
am:
	bO = 11250092
	goto an
f:
	bW = L
	goto ar
ap:
	bU = J
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	bV = base.B2i32(K == q)
	if K == q {
		L = bV
		goto f
	}
	if K != 0 {
		bU = K
		goto aY
	}
	L = bV
	goto f
aq:
	bR = bQ + 1
	as = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = bR + -1
	bS = 0
	bT = base.B2i32(at != bS)
	if at == bS {
		L = bT
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(J)+284))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+as)))
	if ef != q {
		bR = at
		as = as + 4
		goto aZ
	}
	L = bT
	goto f
at:
	bZ = 11250092
	goto au
aU:
	b1 = 6
	goto aV
aW:
	b2 = 6
	goto aX
}
func Fn4058(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, h, c, d, aN, aO, z, A, aP, aQ, L, B, aR, aS, p, aT int32
	var N, q, aU, O, aV, aW, aX, P, aY, aZ, Q, a0, R, a1, a2, S int32
	var T, U, i, a3, C, r, j, a4, a5, V, a6, a7, W, D, X, a8 int32
	var Y, Z, k, aa, ab, ac, ad, ae, af, ag, ah, a9, ai, E, aj, ak int32
	var F, ba, bb, al, s, bc, G, bd, t, be, bf, am, bg, an, bh, ao int32
	var bi, bj, H, bk, u, bl, bm, ap, bn, aq, bo, ar, bp, bq, br, v int32
	var as, bs, bt, bu, bv, bw, l, I, bx, w, by, bz, at, bA, au, bB int32
	var av, bC, bD, aw, bE, ax, bF, bG, bH, ay, bI, bJ, bK, x, az, n int32
	var aA, bL, aB, bM, aC, bN, bO, aD, bP, bQ, bR, bS, bT, f, bU, aE int32
	var bV, aF, bW, aG, bX, aH, aI, bY, e, g, bZ, o, b0, aJ, b1, b2 int32
	var b3, b4, b5, aK, J, b6, b7, b8, b9, K, ca, aL, y int32
	var cb int64
	_ = b5
	aM = m.G0
	h = aM - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aO != 0 {
		goto o
	}
	z = 536870912
p:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (z|2048)&A == 0 {
		goto j
	}
	if A&2048 == 0 {
		L = A
		goto q
	}
	m.StepsLeft = b - 1
	Fn3601(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = aQ
q:
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if L&z == 0 {
		p = B
		goto k
	}
	if B != 0 {
		p = B
		goto k
	}
	m.StepsLeft = b - 1
	Fn3603(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	p = aS
k:
	if p == 0 {
		goto j
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aT&64 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = N + -48
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	O = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	if O != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3232(m, q)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		Q = P
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	Q = aZ
s:
	if Q&255 != 0 {
		x = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	x = h
l:
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if az == 0 {
		goto t
	}
	n = c + 48
	aA = az
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if bL == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
m:
	aD = aA + -1
	if aD != 0 {
		n = n + 16
		aA = aD
		goto u
	}
t:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if bP&8 == 0 {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3653(m, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
v:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bS != 0 {
		e = l0
		g = l1
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if bT == 0 {
		e = l0
		g = l1
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = l0
	g = l1
b:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if bZ&32 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3232(m, o)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
e:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if b4&4 == 0 {
		goto y
	}
	b5 = 312
	aK = *(*int32)(unsafe.Add(a, _consts[101]))
	J = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, _consts[102])) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, _consts[103])) = b7
	*(*int32)(unsafe.Add(a, _consts[101])) = J
	m.StepsLeft = b - 1
	Fn5416(m, aK)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
z:
	b9 = *(*int32)(unsafe.Add(a, _consts[4]))
	if b9 == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(K)+24)))
	if ca == 149 {
		y = K
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = K
	aL = 11253092
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	y = aL
f:
	m.G0 = h + 16
	m.StepsLeft = b
	return y
j:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a0 != 2 {
		goto B
	}
	R = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a1 == R {
		S = R
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + a2
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	T = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(i) <= uint32(a3) {
		goto D
	}
	if U&262144 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if a4&1 != 0 {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + j*28
E:
	V = C << 4
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	W = a6 + a7
	if W != j {
		goto F
	}
	D = c + V + 41
	X = j - C
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a8 != 0 {
		goto n
	}
	Y = X + 1
	if Y != 0 {
		D = D + -16
		X = Y
		goto G
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(ai) <= uint32(i) {
		goto H
	}
	E = i<<4 + c + 56
	aj = i - ai
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ak = aj + 1
	if ak != 0 {
		E = E + 16
		aj = ak
		goto I
	}
H:
	F = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if F&1 == 0 {
		al = F
		goto J
	}
	ba = *(*int32)(unsafe.Add(a, _consts[105]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+F)))
	al = bb
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = al
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	s = *(*int32)(unsafe.Add(a, _consts[106]))
	if s != 1426 {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if bd&260 != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if t == 0 {
		goto g
	}
	if t&1 == 0 {
		am = t
		goto L
	}
	be = *(*int32)(unsafe.Add(a, _consts[105]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+t)))
	am = bf
L:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bg == 1 {
		goto M
	}
	an = 11164416
N:
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = am + bh<<2
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bi == 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn384(m, c, ao)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	y = bc | 1
	goto f
o:
	z = 0
	goto p
a:
	m.StepsLeft = b
	return 0
r:
	aW = *(*int32)(unsafe.Add(a, uint32(N+-44)))
	if aW&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, q)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bv != 0 {
		goto O
	}
	l = h
P:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if bx&260 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if w == 0 {
		goto h
	}
	if w&1 == 0 {
		at = w
		goto Q
	}
	by = *(*int32)(unsafe.Add(a, _consts[105]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+w)))
	at = bz
Q:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bA == 1 {
		goto R
	}
	au = 11164416
S:
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	av = at + bB<<2
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	if bC == 3 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn384(m, c, av)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
h:
	aw = *(*int32)(unsafe.Add(a, _consts[107]))
	if aw != 0 {
		ax = aw
		goto T
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ax = bE
T:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, c, l)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[108]))
	if c != bG {
		goto U
	}
	bH = *(*int32)(unsafe.Add(a, _consts[4]))
	if bH != 0 {
		goto V
	}
	ay = l
W:
	m.StepsLeft = b - 1
	Fn389(m, c, ay)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
U:
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bJ != 1 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn3642(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
X:
	*(*int32)(unsafe.Add(a, _consts[1])) = l0
	x = l
	goto l
D:
	if U&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + i*28
	goto c
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a9 | 524288
	goto c
F:
	Z = j - C
	k = c + V
	aa = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = k + (W-j)<<4
	ac = 40
	ad = k + ac
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ab+ac))) = ae
	af = 32
	cb = *(*int64)(unsafe.Add(a, uint32(k+af)))
	*(*int64)(unsafe.Add(a, uint32(ab+af))) = cb
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ag = ae | aa
	ah = Z + 1
	if ah != 0 {
		Z = ah
		k = k + -16
		aa = ag
		goto Y
	}
	if ag&65280 == 0 {
		goto c
	}
	goto n
K:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	if bk&260 != 0 {
		v = s
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if u == 0 {
		v = s
		goto i
	}
	if u&1 == 0 {
		ap = u
		goto Z
	}
	bl = *(*int32)(unsafe.Add(a, _consts[105]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+u)))
	ap = bm
Z:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bn == 1 {
		goto aa
	}
	aq = 11164416
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = ap + bo<<2
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bp == 3 {
		v = s
		goto i
	}
	m.StepsLeft = b - 1
	Fn384(m, c, ar)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, _consts[106]))
	v = br
i:
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt | 131072
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = as
	g = bs
	goto b
M:
	an = 11164420
	goto N
aa:
	aq = 11164420
	goto ab
O:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + bw
	goto P
R:
	au = 11164420
	goto S
V:
	ay = 0
	goto W
w:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aF != 26 {
		aH = f
		aI = aF
		goto ac
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if bW&2 == 0 {
		e = l0
		g = l1
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = aG
	aI = bX
ac:
	if aI&-1008 != 0 {
		e = l0
		g = l1
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, aH)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e = l0
	g = l1
	goto b
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b2&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, o)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto e
y:
	*(*int32)(unsafe.Add(a, _consts[102])) = c
	goto z
A:
	y = g + 28
	goto f
}
func Fn4165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, c, a1, d, ad, ae, af, ag, u, H, e, g, a2, a3, I, a4 int32
	var a5, ah, a6, a7, a8, a9, ba, bb, bc, bd, be, J, bf, ai, bg, bh int32
	var K, bi, bj, bk, bl, aj, bm, bn, bo, bp, bq, br, bs, q, h, ak int32
	var al, am, bt, an, bu, ao, bv, k, bw, bx, by, x, bz, ap, aq, bA int32
	var bB, l, bC, ar, as, at, bD, L, au, bE, y, bF, bG, v, av, bH int32
	var bI, N, O, bJ, aw, bK, bL, ax, bM, bN, w, bO, bP, ay, az, bQ int32
	var aA, aB, aC, bR, bS, bT, bU, aD, z, bV, bW, aE, i, r, bX, bY int32
	var j, P, Q, bZ, A, aF, B, b0, R, S, aG, C, s, b1, aH, aI int32
	var b2, aJ, n, b3, b4, b5, b6, b7, f, aK, b8, b9, T, U, ca, aL int32
	var V, aM, D, E, cb, aN, cc, cd, aO, W, aP, X, Y, ce, t, cf int32
	var cg, ch, aQ, ci, aR, cj, aS, aT, F, ck, cl, Z, cm, aa, cn, o int32
	var aU, aV, aW, co, ab, aX, cp, G, cq int32
	var p, aY, ac, aZ float64
	var cr, cs, ct int64
	_ = b8
	a0 = m.G0
	c = a0 - 64
	m.G0 = c
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = l4 + a1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch ad + -7 {
	case 0:
		aE = l0
		goto m
	default:
		u = l0
		H = ad
	case 3:
		goto x
	}
y:
	switch H + -6 {
	case 0:
		goto z
	case 1:
		w = u
		goto n
	case 2:
		goto A
	default:
	}
	if H != 0 {
		w = u
		goto n
	}
	m.StepsLeft = b - 1
	Fn3620(m, l4)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	w = 11252440
n:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bO != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ay != 10 {
		aA = w
		aB = ay
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	aA = az + 8
	aB = bQ
C:
	aC = aB & 255
	switch aC {
	case 0:
		aD = 8464064
		goto o
	default:
	case 2:
		goto D
	case 3:
		goto E
	case 8:
		goto F
	}
	m.StepsLeft = b - 1
	bU = Fn3416(m, aC)
	a = m.M
	b = m.StepsLeft
	z = bU
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8430870, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
m:
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = l1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch bX + -4 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	m.StepsLeft = b - 1
	b4 = Fn3621(m, i, r, c+48, l4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	switch b4 + -4 {
	case 0:
		goto K
	default:
	case 2:
		goto L
	}
p:
	o = 11252440
h:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aU&65280 == 0 {
		G = o
		goto q
	}
	if aU&255 != 10 {
		ab = o
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = aV + 8
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+17)))
	if co == 0 {
		G = aW
		goto q
	}
	ab = aW
M:
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	cp = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cp + 1
	G = ab
q:
	ct = *(*int64)(unsafe.Add(a, uint32(G)))
	cq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cq
	*(*int64)(unsafe.Add(a, uint32(d))) = ct
	goto b
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = ae + 8
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if ag == 7 {
		aE = af
		goto m
	}
	u = af
	H = ag
	goto y
r:
	m.StepsLeft = b - 1
	Fn3618(m, g, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
A:
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bx != 0 {
		x = l1
		goto N
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	x = 11252440
N:
	if l2 != 1 {
		aq = x
		goto O
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bz == 1 {
		goto P
	}
	ap = 0
Q:
	aq = x + ap
O:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+28))
	m.StepsLeft = b - 1
	l = m.T0[bB].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, aq, 0, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if l == 0 {
		goto R
	}
	if d == l {
		goto S
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ar&65280 == 0 {
		y = l
		goto s
	}
	if ar&255 != 10 {
		L = l
		goto T
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = as + 8
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	if bD == 0 {
		y = at
		goto s
	}
	L = at
T:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	bE = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bE + 1
	y = L
s:
	cr = *(*int64)(unsafe.Add(a, uint32(y)))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(d))) = cr
d:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, k)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
z:
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	g = l1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch a2 {
	case 0:
		goto V
	case 1, 2, 3, 5:
		goto W
	case 4:
		goto X
	case 6:
		goto Y
	default:
	case 10:
		goto Z
	}
	m.StepsLeft = b - 1
	Fn3618(m, g, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
t:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = 0
	if h < al {
		goto aa
	}
	am = h + 1
ab:
	if uint32(am) <= uint32(ak) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8512959, c+16)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ao = 11253836
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	h = q
	goto t
X:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	q = bs
	goto e
ae:
	m.StepsLeft = b - 1
	bq = Fn5109(m, g, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	q = bq
	goto e
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	g = bo + 8
	goto U
i:
	if K&64 != 0 {
		goto af
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bi + 1
af:
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8505325, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bk&64 != 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
W:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = bh
	goto i
V:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bc&64 != 0 {
		goto ag
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bd + 1
ag:
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J&64 != 0 {
		K = J
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		K = J
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
Y:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(a3)
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(I)+16)))
	if 57 < a4 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ah = 0
	m.StepsLeft = b - 1
	a6 = Fn5102(m, I+16, a5, c+48, ah, 1, ah, c+60)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 4 {
		goto r
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if a8 != 1 {
		goto ah
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9 + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8565367, c+32)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h = bb
	goto t
a:
	m.StepsLeft = b
	return
u:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bn != 5 {
		goto ae
	}
	p = *(*float64)(unsafe.Add(a, uint32(g)))
	if !(base.I64_reinterpret_f64(p)&9223372036854775807 <= 9218868437227405311) {
		q = 0
		goto e
	}
	if base.F64_gt(p, float64(2.147483647e+09)) != 0 {
		goto ai
	}
	if base.F64_lt(p, float64(-2.147483648e+09)) == 0 {
		goto aj
	}
ai:
	aY = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aY)), p)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto ak
	}
	aZ = ac
al:
	q = base.I32_trunc_sat_f64_u(aZ)
	goto e
aj:
	q = base.I32_trunc_sat_f64_s(p)
	goto e
ak:
	aZ = base.F64_add(base.F64_ceil(ac), aY)
	goto al
ac:
	if -1 < h {
		an = h
		goto am
	}
	an = ak + h
am:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e+an+16))))
	ao = 11253904 + bu<<2
	goto ad
aa:
	am = al - h
	goto ab
P:
	ap = 16
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto d
S:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bG != 10 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if av != 1 {
		goto an
	}
	cs = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(d))) = cs
	m.StepsLeft = b - 1
	Fn5410(m, v)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(v))) = av + -1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if aw&65280 == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bK + 1
	goto d
o:
	z = aD
	goto g
E:
	aD = 8477836
	goto o
D:
	z = 8481809
	goto g
F:
	bR = *(*int32)(unsafe.Add(a, uint32(aA)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	z = bT + 16
	goto g
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if cf&4 == 0 {
		goto ao
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(cg) <= uint32(t) {
		aa = t
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aQ = ch + t<<4
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if ci == 0 {
		aa = t
		goto k
	}
	o = aQ
	goto h
f:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aK != 0 {
		T = aK
		goto ap
	}
	m.StepsLeft = b - 1
	b8 = Fn5285(m, f)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = b9
ap:
	U = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(U+(ca|T)<<2)))
	if aL == -1 {
		goto v
	}
	V = U + aL
	aM = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aM == f {
		X = V
		goto w
	}
	D = V
	E = aM
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cb != T {
		goto l
	}
	if E == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aN != cc {
		goto l
	}
	m.StepsLeft = b - 1
	cd = Fn7207(m, E+16, f+16, aN)
	a = m.M
	b = m.StepsLeft
	if cd == 0 {
		X = D
		goto w
	}
l:
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aO == -1 {
		goto v
	}
	W = U + aO
	aP = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aP != f {
		D = W
		E = aP
		goto aq
	}
	X = W
w:
	Y = X
ar:
	if Y != 0 {
		o = Y
		goto h
	}
	m.StepsLeft = b - 1
	Fn3611(m, f)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto p
J:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	r = b3 + 8
	goto G
I:
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	P = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < P {
		f = j
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 47 < P {
		goto as
	}
	if P != 45 {
		f = j
		goto f
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((bZ+-58)&255) < 246 {
		f = j
		goto f
	}
as:
	A = j + 16
	aF = c + 60
	B = 0
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	R = base.B2i32(b0 == 45)
	S = int32(*(*int8)(unsafe.Add(a, uint32(A+R))))
	if uint32(Q) < 2 {
		goto at
	}
	if S == 48 {
		n = B
		goto c
	}
at:
	aG = Q - R
	if 10 < aG {
		n = B
		goto c
	}
	if S < 51 {
		goto au
	}
	if aG == 10 {
		n = B
		goto c
	}
au:
	C = R + 1
	s = S + -48
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = s
	if Q != C {
		goto aw
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if b1 != 45 {
		goto ax
	}
	aH = 0
	if s+-1 < aH {
		n = aH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0 - s
ay:
	n = 1
c:
	if n != 0 {
		goto j
	}
	f = j
	goto f
H:
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bY
	goto j
aw:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(A+C))))
	aJ = (b2 + -48) & 255
	if 9 < uint32(aJ) {
		n = B
		goto c
	}
	C = C + 1
	s = s*10 + aJ
	goto av
ax:
	aI = 0
	if s < aI {
		n = aI
		goto c
	}
	goto ay
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b7
	goto j
L:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f = b6
	goto f
v:
	Y = 0
	goto ar
k:
	m.StepsLeft = b - 1
	Fn3609(m, aa)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto p
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = aR + (cj|t)<<2
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != -1 {
		goto aA
	}
	Z = 0
aB:
	if Z != 0 {
		o = Z
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aa = cm
	goto k
aA:
	F = aR + aT
	ck = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ck != t {
		goto aC
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cl == 0 {
		Z = F
		goto aB
	}
aC:
	aS = F + 12
	goto az
}
func Fn4479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, c, u, D, P, aR, aS, r, aT, d, e, aU, j, aV, aW, aX int32
	var Q, R, aY, aZ, S, a0, T, a1, n, s, E, o, U, V, a2, p int32
	var F, a3, a4, a5, W, X, Y, a6, a7, a8, a9, G, Z, g, ba, bb int32
	var v, aa, ab, ac, bc, f, bd, ad, be, bf, bg, bh, bi, bj, bk, ae int32
	var bl, af, bm, bn, ag, ah, bo, ai, aj, ak, bp, bq, br, bs, al, w int32
	var bt, bu, bv, x, am, an, ao, bw, ap, aq, ar, bx, by, bz, bA, as int32
	var y, bB, h, bC, bD, bE, H, bF, at, bG, au, bH, bI, bJ, bK, av int32
	var bL, bM, bN, t, aw, bO, bP, bQ, bR, bS, bT, I, bU, bV, ax, bW int32
	var bX, ay, az, aA, bY, bZ, i, b0, aB, b1, b2, aC, k, J, K, b3 int32
	var z, aD, A, b4, L, N, aE, B, q, b5, aF, aG, b6, aH, l, b7 int32
	var C, b8, b9, ca, aI, cb, aJ, cc, cd, ce, cf, cg, ch, ci, aK, cj int32
	var aL, ck, cl, aM, cm, cn, co, cp, cq, cr, cs, ct, O, cu, aN, cv int32
	var aO, cw, cx, cy, aP int32
	var cz int64
	_, _, _ = bf, bL, b8
	aQ = m.G0
	c = aQ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if D&6 == 0 {
		goto v
	}
	r = l0 + u
e:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0+aT)))
	e = r
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aU + -7 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	case 3:
		goto z
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ag != 10 {
		ai = e
		aj = ag
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	ai = ah + 8
	aj = bo
A:
	ak = aj & 255
	switch ak {
	case 0:
		al = 8464064
		goto l
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 8:
		goto D
	}
	m.StepsLeft = b - 1
	bs = Fn3416(m, ak)
	a = m.M
	b = m.StepsLeft
	w = bs
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8458858, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
b:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cs&6 == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = l0 + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cu == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	cv = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn5094(m, cw)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
h:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = cy + 28
E:
	m.G0 = c + 64
	m.StepsLeft = b
	return aP
v:
	if D == 8 {
		goto F
	}
	if D != 1 {
		r = 0
		goto e
	}
	r = u
	goto e
F:
	P = l0 + u
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aR != 0 {
		r = P
		goto e
	}
	m.StepsLeft = b - 1
	Fn4129(m, u, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		r = 11252440
		goto e
	}
a:
	m.StepsLeft = b
	return 0
y:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if x == 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)+252))
	if am != 0 {
		goto H
	}
G:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if an != 10 {
		ap = e
		aq = an
		goto I
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	ap = ao + 8
	aq = bw
I:
	ar = aq & 255
	switch ar {
	case 0:
		as = 8464064
		goto m
	default:
	case 2:
		goto J
	case 3:
		goto K
	case 8:
		goto L
	}
	m.StepsLeft = b - 1
	bA = Fn3416(m, ar)
	a = m.M
	b = m.StepsLeft
	y = bA
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	m.StepsLeft = b - 1
	Fn5353(m, 8458858, c+16)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
z:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bu + 8
	goto w
x:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aV&4 == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aW == 0 {
		goto M
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aX&4 == 0 {
		goto n
	}
M:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if Q == 0-R {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5212(m, d, R+Q, 1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	S = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	n = a1
	s = a0 + T<<(uint(S)%32)
	E = aZ << (uint(S) % 32)
	o = T
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto O
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if U == 0 {
		X = s
		Y = o
		goto P
	}
	if U != 10 {
		p = n
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a2 != 1 {
		p = n
		goto o
	}
	p = V + 8
o:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if a3 == 0 {
		W = F
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a4 + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	W = a5
Q:
	cz = *(*int64)(unsafe.Add(a, uint32(p)+4))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	X = s + 16
	Y = o + 1
P:
	n = n + 16
	s = X
	E = E + -16
	o = Y
	goto N
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	G = a8
	Z = 0
	g = a9
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ba&4 == 0 {
		goto S
	}
	v = Z
	aa = g + 16
T:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab == 0 {
		goto p
	}
	if ab != 10 {
		f = g
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bc != 1 {
		f = g
		goto q
	}
	f = ac + 8
q:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bd == 0 {
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
U:
	if v == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	bf = Fn5226(m, d, v, f)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
p:
	G = G + -1
	Z = v
	g = aa
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o - a6 + a7
	goto b
S:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	v = bb
	aa = g + 24
	goto T
V:
	m.StepsLeft = b - 1
	bh = Fn5240(m, d, f)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bk == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
l:
	w = al
	goto g
C:
	al = 8477836
	goto l
B:
	w = 8481809
	goto g
D:
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	w = br + 16
	goto g
H:
	m.StepsLeft = b - 1
	h = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, x, e, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if h != 0 {
		goto W
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bD&6 == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = l0 + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if bF == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	bG = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn5094(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
j:
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	if bJ != 0 {
		goto X
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bK + 16
	av = 0
	m.StepsLeft = b - 1
	bL = Fn3405(m, av, av, 8438233, c+32)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
X:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = bN
	goto E
m:
	y = as
	goto i
K:
	as = 8477836
	goto m
J:
	y = 8481809
	goto i
L:
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	y = bz + 16
	goto i
W:
	t = *(*int32)(unsafe.Add(a, uint32(h)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aw == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	bQ = m.T0[bP].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	if bS != 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	I = m.T0[bT].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, _consts[4]))
	if bV != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ax == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, h, c+48)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, _consts[4]))
	if bX != 0 {
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	switch ay + -4 {
	case 0, 2:
		aA = ay
		goto s
	default:
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn5351(m, aM, 8473566, aM)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn333(m, h)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
f:
	co = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	m.T0[co].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[4]))
	if cq == 0 {
		goto r
	}
	goto c
s:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if bY != 10 {
		i = I
		goto Z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	i = bZ + 8
Z:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if b0 == 0 {
		aC = aA
		goto aa
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1 + 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	aC = b2
aa:
	if aC&255 != 6 {
		goto t
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	J = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < J {
		C = k
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 47 < J {
		goto ab
	}
	if J != 45 {
		C = k
		goto k
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((b3+-58)&255) < 246 {
		C = k
		goto k
	}
ab:
	z = k + 16
	aD = c + 44
	A = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	L = base.B2i32(b4 == 45)
	N = int32(*(*int8)(unsafe.Add(a, uint32(z+L))))
	if uint32(K) < 2 {
		goto ac
	}
	if N == 48 {
		l = A
		goto d
	}
ac:
	aE = K - L
	if 10 < aE {
		l = A
		goto d
	}
	if N < 51 {
		goto ad
	}
	if aE == 10 {
		l = A
		goto d
	}
ad:
	B = L + 1
	q = N + -48
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = q
	if K != B {
		goto af
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if b5 != 45 {
		goto ag
	}
	aF = 0
	if q+-1 < aF {
		l = aF
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0 - q
u:
	l = 1
d:
	if l != 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	C = b7
k:
	m.StepsLeft = b - 1
	b8 = Fn5226(m, d, C, i)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if ca == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5416(m, cc)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto f
Y:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = az
	aA = az
	goto s
t:
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cf = Fn5240(m, d, i)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ci == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	cj = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, ck)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
af:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(z+B))))
	aH = (b6 + -48) & 255
	if 9 < uint32(aH) {
		l = A
		goto d
	}
	B = B + 1
	q = q*10 + aH
	goto ae
ag:
	aG = 0
	if q < aG {
		l = aG
		goto d
	}
	goto u
	goto u
}
func Fn4574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, f, a2, a3, S, T, a4, a5, q, a6, a7, U, a8, a9, r, ba int32
	var V, bb, W, bc, bd, be, bf, d, h, X, s, bg, bh, t, Y, bi int32
	var bj, g, Z, bk, bl, aa, bm, bn, u, bo, ab, bp, ac, bq, br, e int32
	var bs, ad, ae, v, w, x, bt, bu, af, ag, ah, y, bv, ai, i, bw int32
	var bx, aj, by, bz, z, bA, ak, bB, al, bC, bD, bE, am, bF, an, ao int32
	var bG, bH, j, ap, bI, bJ, A, B, bK, aq, C, ar, k, l, bL, as int32
	var bM, bN, at, D, au, E, F, c, bO, av, aw, ax, bP, bQ, bR, ay int32
	var az, aA, aB, aC, bS, aD, bT, bU, aE, bV, bW, G, bX, aF, bY, aG int32
	var bZ, b0, H, b1, I, b2, b3, aH, b4, b5, J, b6, aI, b7, aJ, b8 int32
	var b9, K, ca, cb, cc, cd, ce, cf, cg, ch, n, ci, cj, ck, cl, cm int32
	var aK, cn, co, L, cp, aL, cq, aM, cr, cs, ct, aN, cu, cv, N, cw int32
	var aO, cx, aP, cy, cz, cA, cB, cC, cD, cE, aQ, cF, cG, O, cH, aR int32
	var cI, aS, cJ, cK, cL, aT, cM, cN, aU, cO, cP, P, cQ, aV, cR, aW int32
	var cS, cT, o, cU, cV, p, aX, aY, cW, cX, cY, cZ, Q, c0, aZ, c1 int32
	var a0, c2, c3, c4, R int32
	_ = bI
	a1 = m.G0
	f = a1 - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(a2+a3)))
	if S != 0 {
		d = S
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	m.StepsLeft = b - 1
	q = Fn4835(m, a4, a5, 512)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if q != 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0+a7)+8)) = U
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a8&6 == U {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if ba == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
a:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = c4
j:
	m.G0 = f + 48
	m.StepsLeft = b
	return R
i:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if X&6 == 0 {
		goto u
	}
	if X != 2 {
		goto v
	}
	g = l0 + h
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Z == 6 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3587(m, Z)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bl)+8)) = aa
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bm&6 == aa {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if bo == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	bp = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto a
t:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(be+bf))) = q
	d = q
	goto i
b:
	m.StepsLeft = b
	return 0
u:
	t = l0 + h
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if Y == 0 {
		goto x
	}
	if Y != 10 {
		g = t
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	g = bi + 8
	goto c
v:
	s = l0 + h
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bg != 10 {
		g = s
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	g = bh + 8
	goto c
x:
	m.StepsLeft = b - 1
	Fn4129(m, h, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	g = 11252440
	goto c
w:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bs != 5 {
		goto k
	}
	ad = e + 16
	ae = 8415985
	if ad != ae {
		goto y
	}
	y = 0
l:
	if y != 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = l0 + bv
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ai))) = i
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bw&64 != 0 {
		aj = 6
		goto z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
	aj = 262
z:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aj
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if by&6 == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + bz
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bA == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5094(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
e:
	R = l1 + 28
	goto j
k:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bE&1 == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if am == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, _consts[105]))
	an = *(*int32)(unsafe.Add(a, uint32(bF+am)))
	if an == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao != 0 {
		j = ao
		goto n
	}
A:
	m.StepsLeft = b - 1
	bG = Fn3464(m, d)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	j = bG
n:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ap != 0 {
		A = ap
		goto B
	}
	m.StepsLeft = b - 1
	bI = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = bJ
B:
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(B+(bK|A)<<2)))
	if aq == -1 {
		goto o
	}
	C = B + aq
	ar = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ar == e {
		E = C
		goto p
	}
	k = C
	l = ar
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bL != A {
		goto f
	}
	if l == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if as != bM {
		goto f
	}
	m.StepsLeft = b - 1
	bN = Fn7207(m, l+16, e+16, as)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		E = k
		goto p
	}
f:
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if at == -1 {
		goto o
	}
	D = B + at
	au = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if au != e {
		k = D
		l = au
		goto C
	}
	E = D
p:
	F = E
D:
	if F == 0 {
		goto E
	}
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aw = 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax&aw != 0 {
		ay = aw
		goto q
	}
	if ax&4 == 0 {
		goto F
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = base.B2i32(bP == av)
G:
	if az != 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aA&4 != 0 {
		goto I
	}
	aB = 8502116
J:
	if aA&1 != 0 {
		goto K
	}
	aC = aB
L:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = e + aD
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bS + aD
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427122, f+32)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bU)+8)) = aE
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bV&6 == aE {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bX == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn5094(m, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	goto a
y:
	v = ad
	w = ae
	x = 5
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto N
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	af = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[2]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[2]))))
	if ag == ah {
		v = v + af
		w = w + af
		x = x + -1
		goto M
	}
	y = ag - ah
	goto l
N:
	y = 0
	goto l
m:
	j = d + 128
	goto n
r:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + cV
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if aX&65280 == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aY&128 == 0 {
		goto O
	}
	if aY&15 != 8 {
		goto P
	}
O:
	cW = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cW + 1
g:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cY&6 == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = l0 + cZ
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if c0 == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 != 0 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn5094(m, c2)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
h:
	R = l1 + 28
	goto j
E:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + aT
	*(*int32)(unsafe.Add(a, uint32(f))) = cL + aT
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427248, f)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cN)+8)) = aU
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cO&6 == aU {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = l0 + cP
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if cQ == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	cR = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn5094(m, cS)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	goto a
o:
	F = 0
	goto D
H:
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H&2 == 0 {
		goto Q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e + I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b1 + I
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391413, f+I)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b3)+8)) = aH
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b4&6 == aH {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if b6 == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn5094(m, b8)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	goto a
q:
	az = ay
	goto G
F:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bR = Fn3151(m, bQ, av)
	a = m.M
	b = m.StepsLeft
	ay = bR
	goto q
I:
	aB = 8480924
	goto J
K:
	aC = 8514846
	goto L
Q:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K&2048 == 0 {
		n = H
		goto s
	}
	if K&16 != 0 {
		n = H
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if cb != 2 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K | 16
R:
	m.StepsLeft = b - 1
	Fn3604(m, c, e)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if ce != 2 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf & -17
S:
	cg = *(*int32)(unsafe.Add(a, _consts[4]))
	if cg != 0 {
		goto T
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = ch
s:
	if n&268435456 == 0 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if ci == 0 {
		goto d
	}
	if n&4096 != 0 {
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cj&255 != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	ck = Fn3467(m, d)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	if ck != -1 {
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cm)+8)) = aK
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cn&6 == aK {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + co
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cp == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	cq = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn5094(m, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	goto a
d:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cA != 11 {
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cC = Fn3466(m, c, e, cB)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	if cC == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cE)+8)) = aQ
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cF&6 == aQ {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cG
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cH == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	cI = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn5094(m, cJ)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	goto a
T:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0+ct)+8)) = aN
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cu&6 == aN {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cv
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cw == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	cx = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn5094(m, cy)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	goto a
P:
	m.StepsLeft = b - 1
	Fn5099(m, p)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn4576(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, f, aV, e, h, Q, q, aW, aX, r, R, aY, aZ, g, S, a0 int32
	var a1, T, a2, a3, s, a4, U, a5, V, a6, a7, d, a8, W, X, t int32
	var u, v, a9, ba, Y, Z, aa, w, bb, ab, i, bc, bd, ac, be, bf int32
	var x, bg, ad, bh, ae, bi, bj, bk, af, bl, ag, ah, bm, bn, j, ai int32
	var bo, bp, y, z, bq, aj, A, ak, k, l, br, al, bs, bt, am, B int32
	var an, C, D, c, bu, ao, ap, aq, bv, bw, bx, ar, as, at, au, av int32
	var by, aw, bz, bA, ax, bB, bC, E, bD, ay, bE, az, bF, bG, F, bH int32
	var G, bI, bJ, aA, bK, bL, H, bM, aB, bN, aC, bO, bP, I, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, n, bY, bZ, b0, b1, b2, aD, b3, b4, J int32
	var b5, aE, b6, aF, b7, b8, b9, aG, ca, cb, K, cc, aH, cd, aI, ce int32
	var cf, cg, ch, ci, cj, ck, aJ, cl, cm, L, cn, aK, co, aL, cp, cq int32
	var cr, aM, cs, ct, aN, cu, cv, N, cw, aO, cx, aP, cy, cz, o, cA int32
	var cB, p, aQ, aR, cC, cD, cE, cF, O, cG, aS, cH, aT, cI, cJ, cK int32
	var P int32
	_ = bo
	aU = m.G0
	f = aU - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if Q&6 == 0 {
		goto s
	}
	if Q != 2 {
		goto t
	}
	g = l0 + h
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if S == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3587(m, S)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = T
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a2&6 == T {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if a4 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
a:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = cK
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return P
s:
	r = l0 + h
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if R == 0 {
		goto v
	}
	if R != 10 {
		g = r
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	g = aY + 8
	goto c
t:
	q = l0 + h
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aW != 10 {
		g = q
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	g = aX + 8
	goto c
v:
	m.StepsLeft = b - 1
	Fn4129(m, h, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ == 0 {
		g = 11252440
		goto c
	}
b:
	m.StepsLeft = b
	return 0
u:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a8 != 5 {
		goto j
	}
	W = d + 16
	X = 8415985
	if W != X {
		goto w
	}
	w = 0
k:
	if w != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = l0 + bb
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = i
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bc&64 != 0 {
		ac = 6
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
	ac = 262
x:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ac
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if be&6 == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if bg == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
e:
	P = l1 + 28
	goto i
j:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if bk&1 == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if af == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, _consts[105]))
	ag = *(*int32)(unsafe.Add(a, uint32(bl+af)))
	if ag == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah != 0 {
		j = ah
		goto m
	}
y:
	m.StepsLeft = b - 1
	bm = Fn3464(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	j = bm
m:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai != 0 {
		y = ai
		goto z
	}
	m.StepsLeft = b - 1
	bo = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = bp
z:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(z+(bq|y)<<2)))
	if aj == -1 {
		goto n
	}
	A = z + aj
	ak = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ak == d {
		C = A
		goto o
	}
	k = A
	l = ak
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if br != y {
		goto f
	}
	if l == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if al != bs {
		goto f
	}
	m.StepsLeft = b - 1
	bt = Fn7207(m, l+16, d+16, al)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		C = k
		goto o
	}
f:
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if am == -1 {
		goto n
	}
	B = z + am
	an = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if an != d {
		k = B
		l = an
		goto A
	}
	C = B
o:
	D = C
B:
	if D == 0 {
		goto C
	}
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ap = 1
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq&ap != 0 {
		ar = ap
		goto p
	}
	if aq&4 == 0 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = base.B2i32(bv == ao)
E:
	if as != 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if at&4 != 0 {
		goto G
	}
	au = 8502116
H:
	if at&1 != 0 {
		goto I
	}
	av = au
J:
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = d + aw
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = by + aw
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427122, f+32)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bA)+8)) = ax
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bB&6 == ax {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = l0 + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if bD == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn5094(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	goto a
w:
	t = W
	u = X
	v = 5
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto L
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[2]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[2]))))
	if Z == aa {
		t = t + Y
		u = u + Y
		v = v + -1
		goto K
	}
	w = Z - aa
	goto k
L:
	w = 0
	goto k
l:
	j = e + 128
	goto m
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + cB
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if aQ&65280 == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aR&128 == 0 {
		goto M
	}
	if aR&15 != 8 {
		goto N
	}
M:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cC + 1
g:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cE&6 == 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cF
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cG == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	cH = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn5094(m, cI)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
h:
	P = l1 + 28
	goto i
C:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + aM
	*(*int32)(unsafe.Add(a, uint32(f))) = cr + aM
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427248, f)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0+ct)+8)) = aN
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cu&6 == aN {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cv
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cw == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	cx = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn5094(m, cy)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	goto a
n:
	D = 0
	goto B
F:
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F&2 == 0 {
		goto O
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d + G
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bH + G
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391413, f+G)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bJ)+8)) = aA
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bK&6 == aA {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if bM == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	bN = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn5094(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto a
p:
	as = ar
	goto E
D:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bx = Fn3151(m, bw, ao)
	a = m.M
	b = m.StepsLeft
	ar = bx
	goto p
G:
	au = 8480924
	goto H
I:
	av = 8514846
	goto J
O:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I&2048 == 0 {
		n = F
		goto r
	}
	if I&16 != 0 {
		n = F
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if bR != 2 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I | 16
P:
	m.StepsLeft = b - 1
	Fn3604(m, c, d)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if bU != 2 {
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV & -17
Q:
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	if bW != 0 {
		goto R
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = bX
r:
	if n&268435456 == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+304))
	if bY == 0 {
		goto d
	}
	if n&4096 != 0 {
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bZ&255 != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	b0 = Fn3467(m, e)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	if b0 != -1 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b2)+8)) = aD
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b3&6 == aD {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if b5 == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn5094(m, b7)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	goto a
d:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cg != 11 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ci = Fn3466(m, c, d, ch)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	if ci == 0 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+ck)+8)) = aJ
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cl&6 == aJ {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + cm
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cn == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	co = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = co + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn5094(m, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	goto a
R:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b9)+8)) = aG
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ca&6 == aG {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cc == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	cd = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn5094(m, ce)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	goto a
N:
	m.StepsLeft = b - 1
	Fn5099(m, p)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn4578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, f, aZ, d, a0, a1, R, a2, a3, q, a4, S, a5, T, a6, a7 int32
	var h, U, r, a8, a9, s, V, ba, bb, g, W, bc, bd, X, be, bf int32
	var t, bg, Y, bh, Z, bi, bj, e, bk, aa, ab, u, v, w, bl, bm int32
	var ac, ad, ae, x, bn, af, i, bo, bp, ag, bq, br, y, bs, ah, bt int32
	var ai, bu, bv, bw, aj, bx, ak, al, by, bz, j, am, bA, bB, z, A int32
	var bC, an, B, ao, k, l, bD, ap, bE, bF, aq, C, ar, D, E, c int32
	var bG, as, at, au, bH, bI, bJ, av, aw, ax, ay, az, bK, aA, bL, bM int32
	var aB, bN, bO, F, bP, aC, bQ, aD, bR, bS, G, bT, H, bU, bV, aE int32
	var bW, bX, I, bY, aF, bZ, aG, b0, b1, J, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, n, ca, cb, cc, cd, ce, aH, cf, cg, K, ch, aI, ci, aJ int32
	var cj, ck, cl, aK, cm, cn, L, co, aL, cp, aM, cq, cr, cs, ct, cu int32
	var cv, cw, aN, cx, cy, N, cz, aO, cA, aP, cB, cC, cD, aQ, cE, cF int32
	var aR, cG, cH, O, cI, aS, cJ, aT, cK, cL, o, cM, cN, p, aU, aV int32
	var cO, cP, cQ, cR, P, cS, aW, cT, aX, cU, cV, cW, Q int32
	_ = bA
	aY = m.G0
	f = aY - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn4831(m, 0, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if d != 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = R
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a2&6 == R {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if a4 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
a:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = cW
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return Q
s:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if U&6 == 0 {
		goto t
	}
	if U != 2 {
		goto u
	}
	g = l0 + h
c:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if W == 6 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3587(m, W)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bd)+8)) = X
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if be&6 == X {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if bg == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
t:
	s = l0 + h
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if V == 0 {
		goto w
	}
	if V != 10 {
		g = s
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	g = ba + 8
	goto c
u:
	r = l0 + h
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if a8 != 10 {
		g = r
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	g = a9 + 8
	goto c
w:
	m.StepsLeft = b - 1
	Fn4129(m, h, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	g = 11252440
	goto c
v:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bk != 5 {
		goto j
	}
	aa = e + 16
	ab = 8415985
	if aa != ab {
		goto x
	}
	x = 0
k:
	if x != 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = l0 + bn
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(af))) = i
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bo&64 != 0 {
		ag = 6
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bp + 1
	ag = 262
y:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ag
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bq&6 == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + br
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bs == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn5094(m, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
e:
	Q = l1 + 28
	goto i
j:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bw&1 == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aj == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, _consts[105]))
	ak = *(*int32)(unsafe.Add(a, uint32(bx+aj)))
	if ak == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al != 0 {
		j = al
		goto m
	}
z:
	m.StepsLeft = b - 1
	by = Fn3464(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	j = by
m:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if am != 0 {
		z = am
		goto A
	}
	m.StepsLeft = b - 1
	bA = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = bB
A:
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(A+(bC|z)<<2)))
	if an == -1 {
		goto n
	}
	B = A + an
	ao = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ao == e {
		D = B
		goto o
	}
	k = B
	l = ao
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bD != z {
		goto f
	}
	if l == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ap != bE {
		goto f
	}
	m.StepsLeft = b - 1
	bF = Fn7207(m, l+16, e+16, ap)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		D = k
		goto o
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aq == -1 {
		goto n
	}
	C = A + aq
	ar = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ar != e {
		k = C
		l = ar
		goto B
	}
	D = C
o:
	E = D
C:
	if E == 0 {
		goto D
	}
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	at = 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au&at != 0 {
		av = at
		goto p
	}
	if au&4 == 0 {
		goto E
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = base.B2i32(bH == as)
F:
	if aw != 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax&4 != 0 {
		goto H
	}
	ay = 8502116
I:
	if ax&1 != 0 {
		goto J
	}
	az = ay
K:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = e + aA
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bK + aA
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427122, f+32)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bM)+8)) = aB
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bN&6 == aB {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if bP == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn5094(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	goto a
x:
	u = aa
	v = ab
	w = 5
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto M
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ac = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[2]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[2]))))
	if ad == ae {
		u = u + ac
		v = v + ac
		w = w + -1
		goto L
	}
	x = ad - ae
	goto k
M:
	x = 0
	goto k
l:
	j = d + 128
	goto m
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + cN
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if aU&65280 == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aV&128 == 0 {
		goto N
	}
	if aV&15 != 8 {
		goto O
	}
N:
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cO + 1
g:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cQ&6 == 0 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = l0 + cR
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if cS == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	cT = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn5094(m, cU)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
h:
	Q = l1 + 28
	goto i
D:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + aQ
	*(*int32)(unsafe.Add(a, uint32(f))) = cD + aQ
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427248, f)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cF)+8)) = aR
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cG&6 == aR {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cH
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cI == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn5094(m, cK)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	goto a
n:
	E = 0
	goto C
G:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G&2 == 0 {
		goto P
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e + H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bT + H
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391413, f+H)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bV)+8)) = aE
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bW&6 == aE {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if bY == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn5094(m, b0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	goto a
p:
	aw = av
	goto F
E:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bJ = Fn3151(m, bI, as)
	a = m.M
	b = m.StepsLeft
	av = bJ
	goto p
H:
	ay = 8480924
	goto I
J:
	az = 8514846
	goto K
P:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J&2048 == 0 {
		n = G
		goto r
	}
	if J&16 != 0 {
		n = G
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if b3 != 2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J | 16
Q:
	m.StepsLeft = b - 1
	Fn3604(m, c, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if b6 != 2 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7 & -17
R:
	b8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if b8 != 0 {
		goto S
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = b9
r:
	if n&268435456 == 0 {
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if ca == 0 {
		goto d
	}
	if n&4096 != 0 {
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cb&255 != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	cc = Fn3467(m, d)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	if cc != -1 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+ce)+8)) = aH
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cf&6 == aH {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if ch == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	ci = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn5094(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	goto a
d:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cs != 11 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cu = Fn3466(m, c, e, ct)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	if cu == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cw)+8)) = aN
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cx&6 == aN {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cz == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	cA = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn5094(m, cB)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	goto a
S:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cl)+8)) = aK
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cm&6 == aK {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if co == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	cp = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn5094(m, cq)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	goto a
O:
	m.StepsLeft = b - 1
	Fn5099(m, p)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn4592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, j, bA, d, bB, f, o, g, ai, bC, bD, F, G, bE, aj, H int32
	var ak, p, q, bF, al, bG, bH, am, I, an, J, r, bI, ao, bJ, ap int32
	var bK, bL, aq, bM, ar, as, bN, at, bO, bP, s, bQ, bR, bS, au, bT int32
	var av, bU, aw, ax, t, bV, bW, k, ay, bX, az, aA, bY, aB, bZ, b0 int32
	var K, b1, h, aC, b2, b3, L, N, b4, aD, O, aE, u, v, b5, aF int32
	var b6, b7, aG, P, aH, Q, w, b8, R, b9, aI, ca, aJ, cb, cc, aK int32
	var cd, aL, aM, ce, aN, cf, x, cg, ch, ci, aO, cj, aP, ck, aQ, aR int32
	var y, cl, cm, l, cn, S, co, aS, cp, aT, cq, cr, aU, cs, aV, aW int32
	var ct, aX, cu, n, T, cv, aY, aZ, U, a0, z, A, cw, a1, cx, cy int32
	var a2, V, a3, W, B, a4, cz, a5, a6, cA, a7, cB, a8, a9, cC, i int32
	var ba, cD, cE, X, Y, cF, bb, Z, bc, C, D, cG, bd, cH, cI, be int32
	var aa, bf, ab, E, cJ, ac, cK, bg, cL, bh, cM, cN, bi, cO, bj, bk int32
	var cP, bl, cQ, bm, cR, bn, ad, ae, af, cS, bo, cT, bp, cU, cV, cW int32
	var ag, cX, bq, cY, br, cZ, c0, c1, bs, bt, c2, c3, bu, c4, ah, c5 int32
	var bv, c6, bw, c7, c8, c9, bx, by, da, db, dc, e, dd, de, c int32
	_, _, _ = bC, b2, cD
	bz = m.G0
	j = bz - 16
	m.G0 = j
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + bB
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o != 6 {
		goto D
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ai != 0 {
		F = ai
		goto E
	}
	m.StepsLeft = b - 1
	bC = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = bD
E:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(G+(bE|F)<<2)))
	if aj == -1 {
		goto i
	}
	H = G + aj
	ak = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ak == g {
		J = H
		goto j
	}
	p = H
	q = ak
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bF != F {
		goto d
	}
	if q == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if al != bG {
		goto d
	}
	m.StepsLeft = b - 1
	bH = Fn7207(m, q+16, g+16, al)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		J = p
		goto j
	}
d:
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if am == -1 {
		goto i
	}
	I = G + am
	an = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if an != g {
		p = I
		q = an
		goto F
	}
	J = I
j:
	r = J
G:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bI == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5416(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto c
	}
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 18 {
		goto H
	}
	if aq == 34 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto J
	}
	ar = 2
K:
	*(*int32)(unsafe.Add(a, uint32(l0+bM)+8)) = ar
	c = l1 + 28
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	dd = Fn3659(m, l0, e)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto c
	}
	c = dd
	goto a
D:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bP == 0 {
		goto L
	}
	if o != 4 {
		goto M
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bQ&4 == 0 {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bR) <= uint32(s) {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = bS + s<<4
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if bT != 0 {
		k = au
		goto m
	}
l:
	k = 0
m:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay == 18 {
		goto O
	}
	if ay == 34 {
		goto P
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto Q
	}
	az = 2
R:
	*(*int32)(unsafe.Add(a, uint32(l0+bX)+8)) = az
	c = l1 + 28
	goto a
i:
	r = 0
	goto G
c:
	m.StepsLeft = b
	return 0
I:
	if r != 0 {
		goto S
	}
	c = l1 + 56
	goto a
H:
	if r == 0 {
		goto T
	}
	c = l1 + 56
	goto a
J:
	ar = 3
	goto K
T:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bN != 1 {
		c = as
		goto a
	}
	e = as
	goto b
S:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bO == 1 {
		e = at
		goto b
	}
	c = at
	goto a
n:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = dc
	goto a
e:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = l0 + c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+9)))
	if c5 == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ah)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw != 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	Fn5094(m, c7)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto c
	}
o:
	c9 = *(*int32)(unsafe.Add(a, _consts[4]))
	if c9 != 0 {
		goto n
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bx == 18 {
		goto U
	}
	if bx != 34 {
		goto V
	}
	c = l1 + 56
	goto a
L:
	if 2 < uint32(o) {
		goto W
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(T+(cv|aY)<<2)))
	if aZ == -1 {
		goto p
	}
	U = T + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if a0 == n {
		W = U
		goto q
	}
	z = U
	A = a0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if cw != aY {
		goto f
	}
	if A == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if a1 != cx {
		goto f
	}
	m.StepsLeft = b - 1
	cy = Fn7207(m, A+16, n+16, a1)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		W = z
		goto q
	}
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a2 == -1 {
		goto p
	}
	V = T + a2
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if a3 != n {
		z = V
		A = a3
		goto X
	}
	W = V
q:
	B = W
Y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 18 {
		goto Z
	}
	if a4 == 34 {
		goto aa
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B != 0 {
		goto ab
	}
	a5 = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+cz)+8)) = a5
	c = l1 + 28
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if b0 != 10 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	switch b1 + -4 {
	case 0:
		goto ad
	default:
		goto e
	case 2:
		goto ae
	}
N:
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = av + (bU|s)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == -1 {
		goto l
	}
	t = av + ax
	bV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bV != s {
		goto ag
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bW == 0 {
		k = t
		goto m
	}
ag:
	aw = t + 12
	goto af
P:
	if k != 0 {
		goto ah
	}
	c = l1 + 56
	goto a
O:
	if k == 0 {
		goto ai
	}
	c = l1 + 56
	goto a
Q:
	az = 3
	goto R
ai:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bY == 1 {
		e = aA
		goto b
	}
	c = aA
	goto a
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bZ == 1 {
		e = aB
		goto b
	}
	c = aB
	goto a
ad:
	x = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cg&4 == 0 {
		goto aj
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ch) <= uint32(x) {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = ci + x<<4
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if cj != 0 {
		l = aO
		goto s
	}
r:
	l = 0
s:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = l0 + cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if co == 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	cp = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn5094(m, cq)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto c
	}
t:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 18 {
		goto ak
	}
	if aU == 34 {
		goto al
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto am
	}
	aV = 2
an:
	*(*int32)(unsafe.Add(a, uint32(l0+cs)+8)) = aV
	c = l1 + 28
	goto a
ae:
	h = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aC != 0 {
		L = aC
		goto ao
	}
	m.StepsLeft = b - 1
	b2 = Fn5285(m, h)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = b3
ao:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(N+(b4|L)<<2)))
	if aD == -1 {
		goto u
	}
	O = N + aD
	aE = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aE == h {
		Q = O
		goto v
	}
	u = O
	v = aE
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if b5 != L {
		goto g
	}
	if v == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aF != b6 {
		goto g
	}
	m.StepsLeft = b - 1
	b7 = Fn7207(m, v+16, h+16, aF)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		Q = u
		goto v
	}
g:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aG == -1 {
		goto u
	}
	P = N + aG
	aH = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aH != h {
		u = P
		v = aH
		goto ap
	}
	Q = P
v:
	w = Q
aq:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = l0 + b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if b9 == 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	ca = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto w
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn5094(m, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto c
	}
w:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 18 {
		goto ar
	}
	if aK == 34 {
		goto as
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != 0 {
		goto at
	}
	aL = 2
au:
	*(*int32)(unsafe.Add(a, uint32(l0+cd)+8)) = aL
	c = l1 + 28
	goto a
u:
	w = 0
	goto aq
as:
	if w != 0 {
		goto av
	}
	c = l1 + 56
	goto a
ar:
	if w == 0 {
		goto aw
	}
	c = l1 + 56
	goto a
at:
	aL = 3
	goto au
aw:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if ce == 1 {
		e = aM
		goto b
	}
	c = aM
	goto a
av:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if cf == 1 {
		e = aN
		goto b
	}
	c = aN
	goto a
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = aP + (ck|x)<<2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == -1 {
		goto r
	}
	y = aP + aR
	cl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cl != x {
		goto ay
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if cm == 0 {
		l = y
		goto s
	}
ay:
	aQ = y + 12
	goto ax
al:
	if l != 0 {
		goto az
	}
	c = l1 + 56
	goto a
ak:
	if l == 0 {
		goto aA
	}
	c = l1 + 56
	goto a
am:
	aV = 3
	goto an
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if ct == 1 {
		e = aW
		goto b
	}
	c = aW
	goto a
az:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if cu == 1 {
		e = aX
		goto b
	}
	c = aX
	goto a
W:
	if o != 10 {
		bm = f
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = a8 + 8
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+16)))
	if cC != 6 {
		bm = a9
		goto x
	}
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ba != 0 {
		X = ba
		goto aB
	}
	m.StepsLeft = b - 1
	cD = Fn5285(m, i)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = cE
aB:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(Y+(cF|X)<<2)))
	if bb == -1 {
		goto y
	}
	Z = Y + bb
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if bc == i {
		ab = Z
		goto z
	}
	C = Z
	D = bc
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cG != X {
		goto h
	}
	if D == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bd != cH {
		goto h
	}
	m.StepsLeft = b - 1
	cI = Fn7207(m, D+16, i+16, bd)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		ab = C
		goto z
	}
h:
	be = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if be == -1 {
		goto y
	}
	aa = Y + be
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if bf != i {
		C = aa
		D = bf
		goto aC
	}
	ab = aa
z:
	E = ab
aD:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = l0 + cJ
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+9)))
	if cK == 0 {
		goto A
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	cL = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = cL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	if bh != 0 {
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	Fn5094(m, cM)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
A:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bi == 18 {
		goto aE
	}
	if bi == 34 {
		goto aF
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != 0 {
		goto aG
	}
	bj = 2
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+cO)+8)) = bj
	c = l1 + 28
	goto a
p:
	B = 0
	goto Y
aa:
	if B != 0 {
		goto aI
	}
	c = l1 + 56
	goto a
Z:
	if B == 0 {
		goto aJ
	}
	c = l1 + 56
	goto a
ab:
	a5 = 3
	goto ac
aJ:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if cA == 1 {
		e = a6
		goto b
	}
	c = a6
	goto a
aI:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if cB == 1 {
		e = a7
		goto b
	}
	c = a7
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	cR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = bn
	ae = cR * 24
	af = bn + 20
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto e
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if cS == 0 {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	cT = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if cT&64 != 0 {
		goto aL
	}
	bp = 262
aM:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bp
	m.StepsLeft = b - 1
	cU = Fn5157(m, bm, j)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	if cU != 0 {
		goto B
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = l0 + cW
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+9)))
	if cX == 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	cY = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = cY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn5094(m, cZ)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto c
	}
C:
	c1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if c1 != 0 {
		goto n
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bs == 18 {
		goto aN
	}
	if bs != 34 {
		goto aO
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if c2 == 1 {
		e = bt
		goto b
	}
	c = bt
	goto a
y:
	E = 0
	goto aD
aF:
	if E != 0 {
		goto aP
	}
	c = l1 + 56
	goto a
aE:
	if E == 0 {
		goto aQ
	}
	c = l1 + 56
	goto a
aG:
	bj = 3
	goto aH
aQ:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if cP == 1 {
		e = bk
		goto b
	}
	c = bk
	goto a
aP:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if cQ == 1 {
		e = bl
		goto b
	}
	c = bl
	goto a
aN:
	c = l1 + 56
	goto a
B:
	bu = 24
	ad = ad + bu
	ae = ae + -24
	af = af + bu
	goto aK
aL:
	bp = 6
	goto aM
aO:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+c3)+8)) = 3
	c = l1 + 28
	goto a
V:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+db)+8)) = 2
	c = l1 + 28
	goto a
U:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	da = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if da == 1 {
		e = by
		goto b
	}
	c = by
	goto a
}
func Fn4932(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, h, c, d, B, C, D, at, E, F, au, av, aw, ax, ay, G int32
	var e, az, aA, aB, aC, aD, H, aE, aF, I, aG, J, aH, aI, aJ, K int32
	var aK, aL, i, aM, aN, L, aO, f, o, N, O, aP, P, aQ, aR, aS int32
	var k, v, Q, aT, R, aU, aV, aW, p, S, T, aX, U, aY, q, aZ int32
	var w, a0, a1, a2, V, a3, a4, a5, W, a6, a7, X, a8, g, r, Y int32
	var Z, a9, aa, ba, bb, bc, l, x, ab, bd, ac, be, bf, bg, s, ad int32
	var ae, bh, af, bi, n, ag, bj, ah, bk, bl, ai, bm, bn, bo, j, bp int32
	var aj, bq, br, bs, bt, ak, bu, bv, bw, bx, by, al, bz, am, an, bA int32
	var bB, ao, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, y, t, u int32
	var z, bN, bO, A, ap, aq, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, ar, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg int32
	as = m.G0
	h = as - 32
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto d
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	B = d + -512
	if 18 < uint32(B) {
		goto t
	}
	if int32(1)<<(uint(B)%32)&327223 != 0 {
		goto c
	}
t:
	C = d + -257
	if 18 < uint32(C) {
		goto u
	}
	if int32(1)<<(uint(C)%32)&266271 != 0 {
		goto c
	}
u:
	D = d + -770
	if 7 < uint32(D) {
		goto v
	}
	if int32(1)<<(uint(D)%32)&131 != 0 {
		goto c
	}
v:
	switch d {
	case 0, 3:
		goto c
	case 1, 2:
		goto w
	default:
	}
	if uint32(d+-128) < 2 {
		goto c
	}
	if d == 64 {
		goto d
	}
	if d == 69 {
		goto c
	}
	if d == 549 {
		goto c
	}
w:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8419352, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8454826, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8487327, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8454770, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8419352, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8454668, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8514500, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8501156, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8397625, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8419715, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8424972, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	m.StepsLeft = b
	return
c:
	switch d + -257 {
	case 0:
		goto H
	case 1, 2, 3:
		goto b
	case 4:
		goto I
	default:
	}
	switch d + -516 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	if d == 0 {
		goto L
	}
	if d == 69 {
		goto M
	}
	if d == 128 {
		goto N
	}
	if d == 275 {
		goto O
	}
	if d == 527 {
		goto P
	}
	if d != 770 {
		goto b
	}
J:
	if d == 516 {
		goto Q
	}
	E = 16
R:
	F = c + E
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if av != 3 {
		goto A
	}
	m.StepsLeft = b - 1
	aw = Fn5359(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aw
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(G)+8))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if az != 516 {
		goto S
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aA != 64 {
		goto z
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aB != 6 {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	m.StepsLeft = b - 1
	H = Fn4944(m, aC, aD, h+8)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if aF == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn5094(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aJ&64 != 0 {
		goto T
	}
	K = 262
U:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aK != 1 {
		goto b
	}
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(aL)
b:
	m.StepsLeft = b - 1
	Fn449(m, c, 2683, l1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
L:
	m.StepsLeft = b - 1
	Fn447(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b4 = Fn430(m, 2)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b4
	goto b
S:
	m.StepsLeft = b - 1
	Fn4945(m, e)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if b0 != 64 {
		goto x
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	if b1 == 6 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8487533, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bQ&16 == 0 {
		goto C
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bR != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bS = Fn4946(m, h+8, c, 2)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn447(m, bU)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bW = Fn425(m, bS)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bW
	goto d
N:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = bM + 1
	t = c + 12
	u = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y + -1
	if z != 0 {
		goto V
	}
	if u&1 == 0 {
		goto b
	}
	bN = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bN)
	goto b
P:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bF == 0 {
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4945(m, bG)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	if bK != 3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8454529, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if bC != 8 {
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bD != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8397578, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[110])) = bn
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2)))
	m.StepsLeft = b - 1
	j = Fn4938(m, bm, bo, h+7)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	m.StepsLeft = b - 1
	bq = Fn4939(m, h+8, j, aj)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto W
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bs&64 != 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn447(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bw = Fn421(m, h+8)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ao = bw
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	goto b
O:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if a8 != 64 {
		goto F
	}
	g = *(*int32)(unsafe.Add(a, uint32(X)+8))
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+256))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if r != a9 {
		l = r
		x = Y
		goto k
	}
	aa = 16
	m.StepsLeft = b - 1
	ba = Fn5150(m, g+aa, r, Z+aa, r)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto Y
	}
	n = 1
e:
	if n == 3 {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag&64 != 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto f
	}
	if ag&128 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
K:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if aM != 64 {
		goto G
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aN == 6 {
		goto ab
	}
	L = 0
	m.StepsLeft = b - 1
	Fn5351(m, L, 8472640, L)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
ab:
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+256))
	aP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if o != aP {
		k = o
		v = N
		goto l
	}
	P = 16
	m.StepsLeft = b - 1
	aQ = Fn5150(m, f+P, o, O+P, o)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto ac
	}
	q = 1
g:
	switch q {
	case 0:
		goto ad
	default:
	case 3:
		goto ae
	}
m:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	a7 = a6 | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(a7)
	goto b
Q:
	E = 12
	goto R
T:
	K = 6
	goto U
ad:
	m.StepsLeft = b - 1
	w = Fn4940(m, i)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a1&64 != 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	V = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
n:
	if w == f {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(a5)
	if a4&64 != 0 {
		goto af
	}
	W = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W
	goto m
ae:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8414268, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+260))
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if k != aT {
		p = k
		S = v
		goto o
	}
	R = 16
	m.StepsLeft = b - 1
	aU = Fn5150(m, f+R, k, Q+R, k)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto ah
	}
	q = 2
	goto g
ac:
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = aS
	v = aR
	goto l
o:
	T = *(*int32)(unsafe.Add(a, uint32(S)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if p != aX {
		goto p
	}
	U = 16
	m.StepsLeft = b - 1
	aY = Fn5150(m, f+U, p, T+U, p)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto p
	}
	q = 3
	goto g
ah:
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = aW
	S = aV
	goto o
p:
	q = 0
	goto g
af:
	W = 6
	goto ag
aa:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto f
Z:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8451083, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ab = *(*int32)(unsafe.Add(a, uint32(x)+260))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if l != bd {
		s = l
		ad = x
		goto q
	}
	ac = 16
	m.StepsLeft = b - 1
	be = Fn5150(m, g+ac, l, ab+ac, l)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		goto ai
	}
	n = 2
	goto e
Y:
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = bc
	x = bb
	goto k
q:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if s != bh {
		goto r
	}
	af = 16
	m.StepsLeft = b - 1
	bi = Fn5150(m, g+af, s, ae+af, s)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		goto r
	}
	n = 3
	goto e
ai:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bg
	ad = bf
	goto q
r:
	n = 0
	goto e
W:
	m.StepsLeft = b - 1
	Fn447(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	al = 0
	bz = *(*int32)(unsafe.Add(a, _consts[111]))
	if bz != 0 {
		goto aj
	}
	am = al
ak:
	if aj != 0 {
		goto al
	}
	an = am
am:
	m.StepsLeft = b - 1
	bA = Fn424(m, j, an)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ao = bA
	goto X
aj:
	am = 2048
	goto ak
al:
	an = al
	goto am
s:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8404057, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	if A == 258 {
		goto D
	}
	ap = t + 4
	aq = base.B2i32(A == 549)
	if A == 549 {
		y = z
		t = ap
		u = aq
		goto i
	}
	if (u^1)&1 != 0 {
		y = z
		t = ap
		u = aq
		goto i
	}
	goto s
	goto s
}
func Fn5002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, ag, B, ah, e, h, C, p, q, ai, aj, ak, al, am, d int32
	var f, an, D, ao, E, F, n, G, k, H, I, ap, aq, ar, J, K int32
	var as, at, L, au, g, av, N, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, O, aN, aO, o, aP, aQ, aR, i int32
	var P, aS, r, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, Q, a3, a4 int32
	var a5, R, a6, a7, a8, S, a9, ba, s, t, T, bb, bc, bd, u, be int32
	var U, l, V, v, W, X, w, j, bf, x, bg, Y, Z, bh, bi, bj int32
	var bk, bl, aa, bm, ab, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ac int32
	var bx, by, bz, bA, ad, bB, bC, bD, bE, y, bF, bG, bH, bI, z, bJ int32
	var bK, bL, bM, A, bN, bO int32
	var ae int64
	af = m.G0
	c = af - 160
	m.G0 = c
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ag&128 != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B == 0 {
		goto k
	}
	ah = 16
	e = *(*int32)(unsafe.Add(a, _consts[112]))
	h = l1 + ah
	C = B
	p = l3 + 12
	q = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) < uint32(C) {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+276))
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(e)+252))
	if aj != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = 59
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3067(m, e, l0, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
o:
	m.G0 = c + 160
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8565553, c+16)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	A = 16
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bM + A
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f + A
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bL + A
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8478382, c+96)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = h
	z = 16
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bI + z
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = f + z
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bH + z
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8514906, c+112)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h
	y = 16
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bE + y
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f + y
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bD + y
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8493717, c+128)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = h
	ad = 16
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = f + ad
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bA + ad
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8416779, c+144)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = by + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8400392, c+48)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = f + ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw + ac
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8565115, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8392944, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8480745, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8392904, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8480837, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8389308, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8389525, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8391560, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[110])) = an
	D = 4
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ao&7 == D {
		goto B
	}
	E = 1
C:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = E | F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G&16 != 0 {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	H = n & 4
	I = F & 32
	if I == 0 {
		goto D
	}
	if H != 0 {
		goto z
	}
D:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ap&1 != 0 {
		goto E
	}
	if G&64 == 0 {
		goto d
	}
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n | 64
F:
	if H != 0 {
		goto x
	}
	if I == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8466200, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
B:
	E = D
	goto C
e:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ar != 3 {
		goto c
	}
	J = f + 16
	K = 3
	m.StepsLeft = b - 1
	as = Fn5150(m, J, K, 8408102, K)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto G
	}
	g = 0
f:
	if g == -1 {
		goto v
	}
	if k == 0 {
		goto g
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if av != 287 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if g != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	aw = Fn427(m, 278, N)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	O = aw
I:
	m.StepsLeft = b - 1
	aN = Fn437(m, 132, O)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aN
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g != 0 {
		goto J
	}
	if o != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aP = Fn436(m, 136)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP
	s = 0
	t = d + 36
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	T = f + 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
	m.StepsLeft = b - 1
	bb = Fn5314(m, 0, 8427076, c+32)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bb
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	u = Fn4950(m, 0, d, 1, bd, g)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = l0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U != 0 {
		Y = U
		goto L
	}
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(V-v) < 8 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 8
	x = v
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = bg
L:
	Z = Y + g<<2
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bh != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = u
	if g != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	bi = Fn3070(m, l0, u)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	switch bi + 1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
h:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa&64 != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	if aa&128 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
b:
	if t == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
R:
	if s == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
S:
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = bo
	p = p + 4
	q = q + 1
	goto l
d:
	if k == 0 {
		goto w
	}
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n | 64
	if k != 0 {
		goto y
	}
	goto F
c:
	g = -1
	goto f
G:
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if at != 3 {
		goto c
	}
	L = 3
	m.StepsLeft = b - 1
	au = Fn5150(m, J, L, 8407513, L)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto c
	}
	g = 1
	goto f
H:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	m.StepsLeft = b - 1
	aA = Fn422(m, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn427(m, 256, aA)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aF = Fn5018(m, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn422(m, aF)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn428(m, 513, aC, aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn428(m, 518, aJ, N)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	O = aL
	goto I
J:
	if o == 0 {
		goto T
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aR != 1 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if P&8 != 0 {
		goto s
	}
	if P&16 != 0 {
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aS != 0 {
		goto q
	}
	r = 0
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(l2 != r)^base.B2i32(aT == r) != 0 {
		R = r
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn3068(m, aV, aW, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+228))
	m.StepsLeft = b - 1
	S = Fn422(m, a8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = S
	s = R
	t = a6
	goto K
T:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	m.StepsLeft = b - 1
	a1 = Fn422(m, a0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c+80))) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	m.StepsLeft = b - 1
	Q = Fn434(m, 1536, c+64)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a4 = Fn437(m, 136, Q)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a4
	R = Q + 8
	goto i
M:
	W = V - l
	X = 24
	if uint32(X) < uint32(W) {
		goto U
	}
	w = X
V:
	m.StepsLeft = b - 1
	j = Fn5415(m, w)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[79])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + w
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 24
	x = j + 16
	goto N
U:
	w = W
	goto V
O:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = bl + 1
	goto h
P:
	m.StepsLeft = b - 1
	Fn3069(m, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aa, c, y, e, h, ab, n, o, z, i, ac, p, ad, q, r int32
	var f, ae, af, ag, ah, ai, aj, ak, A, al, am, B, an, ao, j, k int32
	var ap, C, D, E, g, F, aq, ar, as, at, G, s, au, av, H, aw int32
	var I, ax, ay, az, aA, aB, aC, aD, aE, aF, J, aG, aH, aI, aJ, K int32
	var aK, aL, t, aM, aN, L, aO, aP, N, aQ, aR, O, P, aS, Q, aT int32
	var u, v, R, S, T, aU, aV, aW, w, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, x, U, be, V, bf, bg int32
	var l, bh, bi, W, bj, X, Y, Z, bk, bl int64
	_, _, _, _, _, _, _, _ = ac, aj, al, au, aM, aO, aU, aV
	d = 0
	l = 0
	aa = m.G0
	c = aa - 96
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[113]))
	if y == d {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = y + 1
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return
l:
	e = l0 & 30719
	h = l0 & 4437
	if h != 0 {
		goto m
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if ab != 0 {
		q = d
		r = d
		goto f
	}
	j = d
	k = d
g:
	m.StepsLeft = b - 1
	Fn5095(m, 11252712)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = C
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	if D == C {
		goto n
	}
	if h == 0 {
		goto b
	}
	E = 11252760
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	if g != 0 {
		goto p
	}
	s = 0
q:
	m.StepsLeft = b - 1
	au = Fn3380(m, D, 2)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = H
	if s == H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
b:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if az != 1 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn394(m, e, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
r:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if aB == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, _consts[118]))
	if aC&e == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, _consts[119]))
	if aD == 0 {
		goto s
	}
j:
	aE = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	if e != 4 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if x == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if U == 0 {
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if be == 1 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(V)+24)))
	if bf != 73 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if bg == 1 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, _consts[121])) = 255
	goto c
f:
	m.StepsLeft = b - 1
	f = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if af&64 != 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag + 1
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if ah&64 != 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai + 1
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	aj = 1216
	ak = *(*int32)(unsafe.Add(a, _consts[122]))
	A = ak + 1
	*(*int32)(unsafe.Add(a, _consts[122])) = A
	al = 1220
	am = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	B = Fn5417(m, am, A<<2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = B
	ao = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(B+ao<<2+-4))) = f
	if h == 0 {
		goto c
	}
	j = q
	k = r
	goto g
m:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	o = *(*int32)(unsafe.Add(a, _consts[122]))
	if o == 0 {
		goto v
	}
	z = 0
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(z)
	i = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	ac = 464
	p = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = z
	m.StepsLeft = b - 1
	Fn5338(m, o, i)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = i
	*(*int32)(unsafe.Add(a, _consts[122])) = o
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[118])) = p
	if n&1 != 0 {
		q = i
		r = p
		goto f
	}
	j = i
	k = p
	goto g
v:
	if n&1 == 0 {
		j = d
		k = d
		goto g
	}
	q = d
	r = d
	goto f
a:
	m.StepsLeft = b
	return
n:
	if h == 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if aw&1 == 0 {
		goto b
	}
	I = 0
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	m.StepsLeft = b - 1
	Fn3369(m, 11252712, I, ax<<1&2, I)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
w:
	ar = *(*int32)(unsafe.Add(a, _consts[104]))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+24)))
	if at == 149 {
		goto x
	}
	G = 0
y:
	s = G
	goto q
p:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == 0 {
		goto z
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aq != 1 {
		goto w
	}
z:
	E = g + 32
	goto o
x:
	G = ar
	goto y
s:
	if base.I32_popcnt(e) != 1 {
		goto h
	}
	J = base.I32_ctz(e)
	if 7 < uint32(J) {
		goto h
	}
	if int32(1)<<(uint(J)%32)&245 == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if aI&64 != 0 {
		K = 6
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aJ + 1
	K = 262
A:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = K
	if l1 == 0 {
		t = 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aK&64 != 0 {
		t = 6
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL + 1
	t = 262
k:
	aM = 480
	aN = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	bh = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(c))) = bh
	L = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if L == 1 {
		goto B
	}
	u = j
	v = k
	R = 0
	Y = l
	S = d
	Z = l
	T = d
C:
	aU = 1216
	bk = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	aV = 1212
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(w)
	m.StepsLeft = b - 1
	aX = Fn4815(m, w, c, c+16, 4, c+32, w)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = bk
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(aW)
	if aX != 0 {
		goto D
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aZ {
	case 0:
		goto i
	default:
	case 2:
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
i:
	if L == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = R
	if v == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn97(m, 11252060)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[128])) = Y
	*(*int32)(unsafe.Add(a, _consts[129])) = v
	*(*int32)(unsafe.Add(a, _consts[130])) = S
H:
	if u == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn97(m, 11252352)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[131])) = Z
	*(*int32)(unsafe.Add(a, _consts[132])) = u
	*(*int32)(unsafe.Add(a, _consts[133])) = T
I:
	a8 = 1
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(a8)
G:
	m.StepsLeft = b - 1
	Fn5095(m, c+64)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if bb != 0 {
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[117])) = bc
	bl = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[126])) = bl
	goto d
B:
	aO = 16
	aP = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
	N = *(*int32)(unsafe.Add(a, _consts[129]))
	if N != 0 {
		goto K
	}
	W = l
	O = d
L:
	P = *(*int32)(unsafe.Add(a, _consts[132]))
	if P != 0 {
		goto M
	}
	X = l
	Q = d
N:
	aT = 0
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(aT)
	u = P
	v = N
	R = aP
	Y = W
	S = O
	Z = X
	T = Q
	goto C
K:
	bi = *(*int64)(unsafe.Add(a, _consts[128]))
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = aQ
	*(*int64)(unsafe.Add(a, _consts[129])) = 0
	aR = *(*int32)(unsafe.Add(a, _consts[130]))
	W = bi
	O = aR
	goto L
M:
	bj = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[135])) = 0
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	aS = *(*int32)(unsafe.Add(a, _consts[133]))
	X = bj
	Q = aS
	goto N
D:
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a3 != 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto i
E:
	a0 = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto F
J:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5369(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, T, aA, aB, l, f, n, aC, g, q, U, aD, D, E, F, V int32
	var aE, W, X, Y, Z, aF, aa, r, aG, aH, aI, ab, ac, aJ, aK, s int32
	var k, d, ad, aL, ae, af, G, aM, ag, aN, h, aO, aP, aQ, ah, ai int32
	var aR, aS, aj, t, ak, aT, aU, aV, al, am, aW, aX, c, an, ao, aY int32
	var e, i, j, ap, H, aq, u, v, ar, I, w, J, K, aZ, a0, o int32
	var as, L, N, O, P, Q, at, a1, R, x, au, a2, y, z, A, a3 int32
	var a4, B, a5, av, a6, a7, a8, a9, p, aw, ax, ba, bb, bc, S, bd int32
	var ay, be, bf, bg, bh, bi, bj, bk, bl, bm, C, bn, bo, bp, bq int32
	var br float64
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az != 0 {
		goto l
	}
	l = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 30 {
		goto n
	}
	f = l << 2
	n = l0 + 20 + f
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	g = aC
	q = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto o
	}
	U = g & -2097152
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if aD != l0 {
		goto p
	}
	D = U + 416
	E = int32(uint32(g)>>12) & 511
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<2)))
	if F&1073741824 == 0 {
		W = E
		X = F
		goto q
	}
	V = E - int32(uint32(F)>>16)&511
	aE = *(*int32)(unsafe.Add(a, uint32(D+V<<2)))
	W = V
	X = aE
q:
	Y = 16
	Z = int32(uint32(X)>>(uint(Y)%32))&511 + 1
	*(*int32)(unsafe.Add(a, uint32(D+W<<2))) = Z<<(uint(Y)%32) | (l | -2147483648)
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	aa = base.B2i32(Z == aF) | q
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 0 {
		g = r
		q = aa
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	aI = *(*int32)(unsafe.Add(a, uint32(g+aH+-4)))
	ab = aG ^ aI
	ac = 16711935
	if r == base.I32_rotr(ab&ac, int32(8))|base.I32_rotr(ab, int32(24))&ac {
		g = r
		q = aa
		goto d
	}
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if T == 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b - 1
	aA = m.T0[T].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		m.StepsLeft = b
		return aA
	}
a:
	m.StepsLeft = b
	return 0
e:
	l = l + 1
	goto m
p:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	c = aX
	an = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = c + 352
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 1
	i = aY
	j = an
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(e) {
		goto v
	}
	ap = 1
	H = int32(uint32(e) >> 5)
	aq = H << 2
	u = ao + aq
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = ap << (uint(e) % 32)
	if v&ar == 0 {
		y = ap
		z = i
		A = j
		goto b
	}
	I = c + 416 + e<<2
	w = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < w {
		goto w
	}
	J = w & 31
	K = J << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[136])))
	if int32(uint32(w)>>16)&511 != aZ {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0 + o
	if int32(1)<<(uint(J)%32)&851967 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = v & int32(int64(ar)^int64(int32(-1)))
f:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if i != o+e {
		au = i
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	au = e
z:
	y = o
	z = au
	A = o + j
b:
	e = y + e
	i = z
	j = A
	goto u
o:
	if q&1 == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	s = aK
	k = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto e
	}
	ad = d & -2097152
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aL != l0 {
		goto r
	}
	ae = ad + 416
	af = int32(uint32(d)>>12) & 511
	G = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	if G&1073741824 == 0 {
		ag = G
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ae+(af-int32(uint32(G)>>16)&511)<<2)))
	ag = aM
A:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	if int32(uint32(ag)>>16)&511 != aN {
		goto B
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+aP+-4)))
	ah = aO ^ aQ
	ai = 16711935
	if h != base.I32_rotr(ah&ai, int32(8))|base.I32_rotr(ah, int32(24))&ai {
		goto s
	}
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	if k == n {
		d = h
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = 16711935
	*(*int32)(unsafe.Add(a, uint32(k+aR+-4))) = aS ^ (base.I32_rotr(h&aj, int32(8)) | base.I32_rotr(h, int32(24))&aj)
	d = h
	goto g
D:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == n {
		s = t
		k = d
		goto c
	}
	ak = 0
	if t == ak {
		s = ak
		k = d
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	aV = *(*int32)(unsafe.Add(a, uint32(d+aU+-4)))
	al = aT ^ aV
	am = 16711935
	if t == base.I32_rotr(al&am, int32(8))|base.I32_rotr(al, int32(24))&am {
		s = t
		k = d
		goto c
	}
	goto D
E:
	m.StepsLeft = b
	return j << 12
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a3 != 511 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if c == a4 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if a5 != c {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if a6 != c {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = av
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	p = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = p
	br = *(*float64)(unsafe.Add(a, uint32(l0)+184))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if base.F64_gt(base.F64_add(br, float64(0.1)), base.F64_convert_i32_s(aw+p)) != 0 {
		goto H
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if p != ax {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if ba < 4 {
		goto i
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = aw + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bb
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = c
	C = B
j:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if C != bn {
		c = C
		an = j
		goto t
	}
	goto E
w:
	y = w & 1023
	z = i
	A = j
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(I))) = J | -2147483648
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	y = a2
	z = i
	A = j
	goto b
y:
	as = e & 31
	L = e + o + -1
	N = int32(uint32(L) >> 5)
	if H == N {
		goto J
	}
	O = -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v & int32(int64(O<<(uint(as)%32))^int64(O))
	P = c + 356 + aq
	Q = H ^ O + N
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	P = P + 4
	Q = Q + -1
	goto K
J:
	x = -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v & (int32(uint32(x)>>(uint(L^x)%32))&(x<<(uint(as)%32)) ^ x)
	goto f
L:
	at = ao + N<<2
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	R = -1
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 & (int32(uint32(R)>>(uint(L^R)%32)) ^ R)
	goto f
k:
	m.StepsLeft = b - 1
	Fn5370(m, l0, c, 2097152)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	C = B
	goto j
G:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = bj
	goto j
i:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bc + -2097152
	S = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if S != 0 {
		goto M
	}
	if p == ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = p
	ay = 0
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = ay
	goto k
M:
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if uint32(bf) < uint32(be) {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b - 1
	Fn5370(m, l0, bh, 2097152)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto I
N:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	ay = bd + 1
	goto O
}
func Fn5592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aR, c, aS, ab, ac, aT, ad, P, aU, ae, aV, aW, aX, aY, aZ int32
	var af, a0, k, a1, p, a2, n, a3, a4, a5, a6, a7, D, E, F, q int32
	var t, u, ag, Q, ah, a8, ai, G, v, H, aj, d, R, S, a9, ba int32
	var w, bb, bc, ak, bd, al, am, an, be, bf, bg, bh, bi, ao, bj, bk int32
	var ap, bl, bm, g, bn, aq, ar, I, i, J, bo, bp, bq, x, br, bs int32
	var y, bt, as, bu, at, au, bv, bw, j, z, K, T, av, aw, bx, by int32
	var bz, ax, bA, U, h, bB, ay, az, bC, bD, bE, L, bF, aA, bG, V int32
	var aB, bH, aC, bI, aD, aE, bJ, bK, bL, bM, bN, aF, bO, bP, N, W int32
	var e, X, bQ, bR, bS, Y, l, bT, bU, A, bV, bW, r, bX, aG, aH int32
	var aI, aJ, bY, bZ, B, aK, b0, s, o, aL, O, C, b1, b2, aM, aN int32
	var aO, b3, f, b4, b5, Z, aP int32
	var aQ int64
	_, _ = aV, bg
	aa = 0
	aR = m.G0
	c = aR - 64
	m.G0 = c
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab == aa {
		ad = aa
		goto g
	}
	m.StepsLeft = b - 1
	ac = Fn5543(m, ab, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ac != 0 {
		ad = ac
		goto g
	}
	aP = 0
p:
	m.G0 = c + 64
	m.StepsLeft = b
	return aP
g:
	P = aS + 1
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = aU
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ae != 0 {
		goto h
	}
	if 32 < uint32(P) {
		goto h
	}
	aV = 0
	aW = 1
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, _consts[141]))
	k = aX
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = k + 56
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = l1 + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	a6 = Fn5531(m, a2, n, a3, a4, (a1^-1)<<11&1073741824, k, a5)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	D = 0
	E = l4
	F = D
	q = a6
	t = D
	u = D
	ag = D
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = n + t
	if q < 0 {
		goto i
	}
	if E == 0 {
		goto i
	}
	if q != 0 {
		ai = q
		goto s
	}
	ah = 0
	m.StepsLeft = b - 1
	Fn6840(m, ah, 8, 8421172, ah)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ai = P
s:
	G = 1 - E
	v = F
	H = ai
	aj = t
	d = u
	R = ag
	S = Q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ba) <= uint32(a9) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = 1
	w = 0
	if d == w {
		f = w
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bb&64 != 0 {
		f = w
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		f = w
		goto b
	}
	aN = w
	aO = d
v:
	m.StepsLeft = b - 1
	Fn5416(m, aO)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	f = aN
b:
	b4 = *(*int32)(unsafe.Add(a, _consts[141]))
	if k == b4 {
		Z = f
		goto j
	}
	m.StepsLeft = b - 1
	Fn5526(m, k)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Z = f
j:
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(ae)
	aP = Z
	goto p
a:
	m.StepsLeft = b
	return 0
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	af = Fn5525(m, aY, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if af != 0 {
		k = af
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = 1
	Z = 0
	goto j
c:
	if s == -36 {
		goto w
	}
	if s != -47 {
		goto x
	}
	O = 2
d:
	*(*int32)(unsafe.Add(a, _consts[139])) = O
	C = 0
	if o == C {
		f = C
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if b1&64 != 0 {
		f = C
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		f = C
		goto b
	}
	aN = C
	aO = o
	goto v
e:
	if e != 0 {
		goto y
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bQ&64 != 0 {
		f = l1
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bR + 1
	f = l1
	goto b
i:
	if q == -1 {
		N = F
		W = t
		e = u
		X = Q
		goto e
	}
	if E != 0 {
		s = q
		o = u
		goto c
	}
	N = F
	W = t
	e = u
	X = Q
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8558745, c+16)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	m.StepsLeft = b - 1
	Fn5345(m, aF, 8558745, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto A
k:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	bM = Fn5531(m, bK, n, aE, aD, 1073741824, k, bL)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	E = bJ - G
	F = U
	q = bM
	t = h
	u = j
	ag = z
	goto r
C:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = h
	aE = bI
	goto k
D:
	if L == -1 {
		goto E
	}
	if ay != 1 {
		s = L
		o = j
		goto c
	}
E:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(aA) <= uint32(h) {
		N = U
		W = h
		e = j
		X = az
		goto e
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if bG&8 == 0 {
		aC = 1
		goto F
	}
	V = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = V + 1
	bH = int32(*(*int8)(unsafe.Add(a, uint32(l1+17+h+V))))
	if bH < -64 {
		V = aB
		goto G
	}
	aC = aB
F:
	aD = aC + h
	aE = aA
	goto k
u:
	bd = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bd + 1
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	an = Fn5201(m, H+base.B2i32(am != 0))
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	m.StepsLeft = b - 1
	Fn5545(m, an, n, p, ad, P, H, am, l6)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = c + 32
	m.StepsLeft = b - 1
	bg = Fn4816(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if ao == 6 {
		goto H
	}
	if ao == 0 {
		ap = 0
		goto I
	}
	m.StepsLeft = b - 1
	bj = Fn5118(m, c+48)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = bj
I:
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	g = ap
J:
	if g == 0 {
		s = H
		o = d
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = bn + 24
	ar = v - aj + al
	aQ = base.I64_extend_i32_u(aq) + base.I64_extend_i32_u(ar)
	if 4294967296 <= uint64(aQ) {
		goto B
	}
	I = base.I32_wrap_i64(aQ) + -24
	if uint32(I) < uint32(R) {
		j = d
		z = R
		goto f
	}
	if 2147483636 <= uint32(I) {
		goto z
	}
	i = I << 1
	if d != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	J = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	j = J
	z = i
f:
	K = n + al - S
	if K < 1 {
		T = v
		goto L
	}
	if K == 0 {
		goto M
	}
	base.MemoryCopy(m, j+v+16, S, K)
M:
	T = K + v
L:
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if av == 0 {
		goto N
	}
	aw = 16
	base.MemoryCopy(m, j+T+aw, g+aw, av)
N:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if by&64 != 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
l:
	U = bx + T
	h = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if h != bB {
		goto C
	}
	ay = G + 1
	az = n + h
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bE = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	L = Fn5531(m, bC, n, bD, h, -1073741816, k, bE)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if L < 0 {
		goto O
	}
	if G != 0 {
		G = ay
		v = U
		H = L
		aj = h
		d = j
		R = z
		S = az
		goto t
	}
O:
	goto D
H:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g = bm
	goto J
K:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bp&64 != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	x = Fn5417(m, d, i&-8+24)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	bs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bs & -513
	j = x
	z = i
	goto f
m:
	m.StepsLeft = b - 1
	y = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	as = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = bu + 1
	if at == as {
		goto P
	}
	au = 16
	base.MemoryCopy(m, y+au, d+au, at)
P:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bv&64 != 0 {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bw + -1
Q:
	j = y
	z = i
	goto f
y:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = bS - W
	l = Y + N
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bT&64 != 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if bU != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	A = Fn5417(m, e, l&-8+24)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	bW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bW & -513
	B = A
o:
	aK = B + 16
	if Y == 0 {
		goto R
	}
	base.MemoryCopy(m, aK+N, X, Y)
R:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aK+l))) = uint8(b0)
	f = B
	goto b
n:
	m.StepsLeft = b - 1
	r = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(l) < uint32(aG) {
		goto S
	}
	aH = aG
T:
	aI = aH + 1
	if aI == 0 {
		goto U
	}
	aJ = 16
	base.MemoryCopy(m, r+aJ, e+aJ, aI)
U:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bY&64 != 0 {
		B = r
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ + -1
	B = r
	goto o
S:
	aH = l
	goto T
V:
	if uint32(s+23) < 21 {
		goto W
	}
	aL = 1
X:
	O = aL
	goto d
w:
	O = 5
	goto d
x:
	if s != -53 {
		goto V
	}
	O = 3
	goto d
W:
	aL = 4
	goto X
}
func Fn5856(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cZ, y, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, a6 int32
	var dZ, d0, a7, V, W, a8, j, c, G, a9, r, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, z, d9, ba, X, ea, bb, Y, eb, bc, Z, ec, bd, aa int32
	var ed, be, ab, ee, bf, bg, ef, ac, bh, eg, bi, bj, O, eh, ad, ei int32
	var ej, bk, bl, bm, ek, el, em, en, eo, bn, ae, af, bo, k, d, H int32
	var bp, s, ep, eq, er, es, et, eu, ev, ew, A, ex, bq, ag, ey, br int32
	var ah, ez, bs, ai, eA, bt, aj, eB, bu, ak, eC, bv, bw, eD, al, bx int32
	var eE, by, bz, P, eF, am, eG, eH, bA, bB, bC, eI, eJ, eK, eL, eM int32
	var bD, an, ao, bE, l, e, I, bF, t, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, B, eV, bG, ap, eW, bH, aq, eX, bI, ar, eY, bJ, as, eZ, bK int32
	var at, e0, bL, bM, e1, au, bN, e2, bO, bP, Q, e3, av, e4, e5, bQ int32
	var bR, bS, e6, e7, e8, e9, fa, bT, aw, ax, bU, n, f, J, bV, u int32
	var fb, fc, fd, fe, ff, fg, fh, fi, C, fj, bW, ay, fk, bX, az, fl int32
	var bY, aA, fm, bZ, aB, fn, b0, aC, fo, b1, b2, fp, aD, b3, fq, b4 int32
	var b5, R, fr, aE, fs, ft, b6, b7, b8, fu, fv, fw, b9, fx, fy, ca int32
	var aF, aG, cb, o, g, K, cc, v, fz, fA, fB, fC, fD, fE, fF, fG int32
	var D, fH, cd, aH, fI, ce, aI, fJ, cf, aJ, fK, cg, aK, fL, ch, aL int32
	var fM, ci, cj, fN, aM, ck, fO, cl, cm, S, fP, aN, fQ, fR, cn, co int32
	var cp, fS, fT, fU, fV, fW, cq, aO, aP, cr, p, h, L, cs, w, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, E, f5, ct, aQ, f6, cu, aR, f7, cv int32
	var aS, f8, cw, aT, f9, cx, aU, ga, cy, cz, gb, aV, cA, gc, cB, cC int32
	var T, gd, aW, ge, gf, cD, cE, cF, gg, gh, gi, cG, gj, gk, cH, aX int32
	var aY, cI, q, i, N, cJ, x, gl, gm, gn, gp, gq, gr, gs, gt, F int32
	var gu, cK, aZ, gv, cL, a0, gw, cM, a1, gx, cN, a2, gy, cO, a3, gz int32
	var cP, cQ, gA, a4, cR, gB, cS, cT, U, gC, a5, gD, gE, cU, cV, cW int32
	var gF, gG, gH, cX, gI, gJ, gK, gL, gM, gN, gO, cY, gP, gQ int32
	_, _, _, _, _, _, _, _ = dZ, en, eL, e9, fx, fV, gj, gI
	cZ = m.G0
	y = cZ - 336
	m.G0 = y
	m.StepsLeft = b - 1
	Fn5199(m, 11255252, 35, 0, 1)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553625, 10315760)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552654, 10315712)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552302, 10315664)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8554141, 10316128)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552838, 10316224)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8551971, 10316176)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552716, 10316272)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552845, 10316416)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552004, 10316368)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553951, 10316320)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552856, 10318068)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552015, 10318116)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552723, 10318164)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553971, 10318212)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8551346, 10318260)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8554965, 10318308)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8551961, 10318356)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8555015, 10318404)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8463359, 10318928)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553431, 10343648)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553497, 10343696)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553475, 10343744)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552996, 10343792)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553062, 10343840)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553040, 10343888)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8396934, 10343936)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8551951, 10343936)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8398872, 10368576)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8448244, 10368624)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553834, 10368672)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553860, 10371792)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8515793, 10371840)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8515272, 10371888)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553890, 10371936)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553876, 10371984)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552800, 10372032)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552792, 10372080)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8411058, 10372128)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8518464, 10372176)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8515263, 10372224)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8476237, 10372272)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553854, 10372320)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552778, 10372368)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553132, 10372416)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8551339, 10372464)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553442, 10372736)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553508, 10372816)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553486, 10372864)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553464, 10372912)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553453, 10372960)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553007, 10373008)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553073, 10373056)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553051, 10373104)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553029, 10373152)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8553018, 10373200)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552569, 10373248)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552613, 10373296)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552602, 10373344)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552591, 10373392)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5822(m, 8552580, 10373440)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	a6 = 1
	m.StepsLeft = b - 1
	dZ = Fn238(m, 8533940, 9, a6, a6, l1)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[144]))
	V = 8515189
	W = 9
	a8 = 0
	j = 5381
	c = a8
	G = a8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = W + G
	if uint32(a9) < 8 {
		goto Z
	}
	r = 33
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))))
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))))
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))))
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))))
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))))
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))))
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))))
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))))
	j = (((((((j*r+d1)*r+d2)*r+d3)*r+d4)*r+d5)*r+d6)*r+d7)*r + d8
	c = c + 8
	G = G + -8
	goto Y
a:
	m.StepsLeft = b
	return 0
aa:
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+304))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	m.StepsLeft = b - 1
	en = Fn222(m, bl+32, el, bm, base.B2i32(em != 2), 3, bm)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[144]))
	ae = 8488221
	af = 14
	bo = 0
	k = 5381
	d = bo
	H = bo
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = af + H
	if uint32(bp) < 8 {
		goto ac
	}
	s = 33
	ep = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))))
	eq = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[154]))))
	er = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[155]))))
	es = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[156]))))
	et = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))))
	eu = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))))
	ev = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[159]))))
	ew = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[160]))))
	k = (((((((k*s+ep)*s+eq)*s+er)*s+es)*s+et)*s+eu)*s+ev)*s + ew
	d = d + 8
	H = H + -8
	goto ab
Z:
	z = V - G
	switch a9 {
	default:
		ac = j
	case 1:
		goto ad
	case 2:
		be = j
		ab = z
		goto i
	case 3:
		goto ae
	case 4:
		bc = j
		Z = z
		goto j
	case 5:
		goto af
	case 6:
		ba = j
		X = z
		goto k
	case 7:
		goto ag
	}
ah:
	bh = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	bi = bh + (eg|ac)<<2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != -1 {
		goto aj
	}
	bk = 0
ak:
	goto aa
l:
	ef = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	ac = bf*33 + ef
	goto ah
i:
	ee = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bf = be*33 + ee
	bg = ab + 1
	goto l
m:
	ed = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	be = bd*33 + ed
	ab = aa + 1
	goto i
j:
	ec = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	bd = bc*33 + ec
	aa = Z + 1
	goto m
n:
	eb = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	bc = bb*33 + eb
	Z = Y + 1
	goto j
k:
	ea = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	bb = ba*33 + ea
	Y = X + 1
	goto n
ag:
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))))
	ba = j*33 + d9
	X = V - G + 1
	goto k
ad:
	bf = j
	bg = z
	goto l
ae:
	bd = j
	aa = z
	goto m
af:
	bb = j
	Y = z
	goto n
aj:
	O = bh + bj
	eh = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if eh != ac|-2147483648 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ad == 0 {
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if ei != W {
		goto b
	}
	m.StepsLeft = b - 1
	ej = Fn7207(m, ad+16, V, W)
	a = m.M
	b = m.StepsLeft
	if ej == 0 {
		bk = O
		goto ak
	}
b:
	bi = O + 12
	goto ai
al:
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 0
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+304))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	m.StepsLeft = b - 1
	eL = Fn222(m, bB+32, eJ, bC, base.B2i32(eK != 2), 3, bC)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[144]))
	an = 8406037
	ao = 9
	bE = 0
	l = 5381
	e = bE
	I = bE
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = ao + I
	if uint32(bF) < 8 {
		goto an
	}
	t = 33
	eN = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[161]))))
	eO = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[162]))))
	eP = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))))
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[164]))))
	eR = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[165]))))
	eS = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[166]))))
	eT = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))))
	eU = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[168]))))
	l = (((((((l*t+eN)*t+eO)*t+eP)*t+eQ)*t+eR)*t+eS)*t+eT)*t + eU
	e = e + 8
	I = I + -8
	goto am
ac:
	A = ae - H
	switch bp {
	default:
		al = k
	case 1:
		goto ao
	case 2:
		bu = k
		ak = A
		goto o
	case 3:
		goto ap
	case 4:
		bs = k
		ai = A
		goto p
	case 5:
		goto aq
	case 6:
		bq = k
		ag = A
		goto q
	case 7:
		goto ar
	}
as:
	bx = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	by = bx + (eE|al)<<2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bz != -1 {
		goto au
	}
	bA = 0
av:
	goto al
r:
	eD = int32(*(*int8)(unsafe.Add(a, uint32(bw))))
	al = bv*33 + eD
	goto as
o:
	eC = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	bv = bu*33 + eC
	bw = ak + 1
	goto r
s:
	eB = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	bu = bt*33 + eB
	ak = aj + 1
	goto o
p:
	eA = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	bt = bs*33 + eA
	aj = ai + 1
	goto s
t:
	ez = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	bs = br*33 + ez
	ai = ah + 1
	goto p
q:
	ey = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	br = bq*33 + ey
	ah = ag + 1
	goto t
ar:
	ex = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))))
	bq = k*33 + ex
	ag = ae - H + 1
	goto q
ao:
	bv = k
	bw = A
	goto r
ap:
	bt = k
	aj = A
	goto s
aq:
	br = k
	ah = A
	goto t
au:
	P = bx + bz
	eF = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if eF != al|-2147483648 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if am == 0 {
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if eG != af {
		goto c
	}
	m.StepsLeft = b - 1
	eH = Fn7207(m, am+16, ae, af)
	a = m.M
	b = m.StepsLeft
	if eH == 0 {
		bA = P
		goto av
	}
c:
	by = P + 12
	goto at
aw:
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+304))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	m.StepsLeft = b - 1
	e9 = Fn222(m, bR+32, e7, bS, base.B2i32(e8 != 2), 3, bS)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[144]))
	aw = 8553606
	ax = 11
	bU = 0
	n = 5381
	f = bU
	J = bU
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = ax + J
	if uint32(bV) < 8 {
		goto ay
	}
	u = 33
	fb = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[169]))))
	fc = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[170]))))
	fd = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))))
	fe = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[172]))))
	ff = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[173]))))
	fg = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[174]))))
	fh = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[175]))))
	fi = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[176]))))
	n = (((((((n*u+fb)*u+fc)*u+fd)*u+fe)*u+ff)*u+fg)*u+fh)*u + fi
	f = f + 8
	J = J + -8
	goto ax
an:
	B = an - I
	switch bF {
	default:
		au = l
	case 1:
		goto az
	case 2:
		bK = l
		at = B
		goto u
	case 3:
		goto aA
	case 4:
		bI = l
		ar = B
		goto v
	case 5:
		goto aB
	case 6:
		bG = l
		ap = B
		goto w
	case 7:
		goto aC
	}
aD:
	bN = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bO = bN + (e2|au)<<2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP != -1 {
		goto aF
	}
	bQ = 0
aG:
	goto aw
x:
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	au = bL*33 + e1
	goto aD
u:
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bL = bK*33 + e0
	bM = at + 1
	goto x
y:
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bK = bJ*33 + eZ
	at = as + 1
	goto u
v:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bJ = bI*33 + eY
	as = ar + 1
	goto y
z:
	eX = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bI = bH*33 + eX
	ar = aq + 1
	goto v
w:
	eW = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bH = bG*33 + eW
	aq = ap + 1
	goto z
aC:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[161]))))
	bG = l*33 + eV
	ap = an - I + 1
	goto w
az:
	bL = l
	bM = B
	goto x
aA:
	bJ = l
	as = B
	goto y
aB:
	bH = l
	aq = B
	goto z
aF:
	Q = bN + bP
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if e3 != au|-2147483648 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if av == 0 {
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if e4 != ao {
		goto d
	}
	m.StepsLeft = b - 1
	e5 = Fn7207(m, av+16, an, ao)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		bQ = Q
		goto aG
	}
d:
	bO = Q + 12
	goto aE
aH:
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = 0
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+304))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	b9 = 2
	m.StepsLeft = b - 1
	fx = Fn222(m, b7+32, fv, b8, base.B2i32(fw != b9), b9, b8)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, _consts[144]))
	aF = 8420288
	aG = 11
	cb = 0
	o = 5381
	g = cb
	K = cb
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = aG + K
	if uint32(cc) < 8 {
		goto aJ
	}
	v = 33
	fz = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[177]))))
	fA = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[178]))))
	fB = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[179]))))
	fC = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[180]))))
	fD = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[181]))))
	fE = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[182]))))
	fF = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[183]))))
	fG = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[184]))))
	o = (((((((o*v+fz)*v+fA)*v+fB)*v+fC)*v+fD)*v+fE)*v+fF)*v + fG
	g = g + 8
	K = K + -8
	goto aI
ay:
	C = aw - J
	switch bV {
	default:
		aD = n
	case 1:
		goto aK
	case 2:
		b0 = n
		aC = C
		goto A
	case 3:
		goto aL
	case 4:
		bY = n
		aA = C
		goto B
	case 5:
		goto aM
	case 6:
		bW = n
		ay = C
		goto C
	case 7:
		goto aN
	}
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	b4 = b3 + (fq|aD)<<2
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 != -1 {
		goto aQ
	}
	b6 = 0
aR:
	goto aH
D:
	fp = int32(*(*int8)(unsafe.Add(a, uint32(b2))))
	aD = b1*33 + fp
	goto aO
A:
	fo = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	b1 = b0*33 + fo
	b2 = aC + 1
	goto D
E:
	fn = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	b0 = bZ*33 + fn
	aC = aB + 1
	goto A
B:
	fm = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	bZ = bY*33 + fm
	aB = aA + 1
	goto E
F:
	fl = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	bY = bX*33 + fl
	aA = az + 1
	goto B
C:
	fk = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	bX = bW*33 + fk
	az = ay + 1
	goto F
aN:
	fj = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[169]))))
	bW = n*33 + fj
	ay = aw - J + 1
	goto C
aK:
	b1 = n
	b2 = C
	goto D
aL:
	bZ = n
	aB = C
	goto E
aM:
	bX = n
	az = C
	goto F
aQ:
	R = b3 + b5
	fr = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if fr != aD|-2147483648 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aE == 0 {
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if fs != ax {
		goto e
	}
	m.StepsLeft = b - 1
	ft = Fn7207(m, aE+16, aw, ax)
	a = m.M
	b = m.StepsLeft
	if ft == 0 {
		b6 = R
		goto aR
	}
e:
	b4 = R + 12
	goto aP
aS:
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = 0
	fS = *(*int32)(unsafe.Add(a, _consts[0]))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+304))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	m.StepsLeft = b - 1
	fV = Fn222(m, co+32, fT, cp, base.B2i32(fU != 2), 1, cp)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[144]))
	aO = 8420288
	aP = 11
	cr = 0
	p = 5381
	h = cr
	L = cr
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = aP + L
	if uint32(cs) < 8 {
		goto aU
	}
	w = 33
	fX = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[177]))))
	fY = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[178]))))
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[179]))))
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[180]))))
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[181]))))
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[182]))))
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[183]))))
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[184]))))
	p = (((((((p*w+fX)*w+fY)*w+fZ)*w+f0)*w+f1)*w+f2)*w+f3)*w + f4
	h = h + 8
	L = L + -8
	goto aT
aJ:
	D = aF - K
	switch cc {
	default:
		aM = o
	case 1:
		goto aV
	case 2:
		ch = o
		aL = D
		goto G
	case 3:
		goto aW
	case 4:
		cf = o
		aJ = D
		goto H
	case 5:
		goto aX
	case 6:
		cd = o
		aH = D
		goto I
	case 7:
		goto aY
	}
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cl = ck + (fO|aM)<<2
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm != -1 {
		goto a1
	}
	cn = 0
a2:
	goto aS
J:
	fN = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	aM = ci*33 + fN
	goto aZ
G:
	fM = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	ci = ch*33 + fM
	cj = aL + 1
	goto J
K:
	fL = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	ch = cg*33 + fL
	aL = aK + 1
	goto G
H:
	fK = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	cg = cf*33 + fK
	aK = aJ + 1
	goto K
L:
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	cf = ce*33 + fJ
	aJ = aI + 1
	goto H
I:
	fI = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	ce = cd*33 + fI
	aI = aH + 1
	goto L
aY:
	fH = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[177]))))
	cd = o*33 + fH
	aH = aF - K + 1
	goto I
aV:
	ci = o
	cj = D
	goto J
aW:
	cg = o
	aK = D
	goto K
aX:
	ce = o
	aI = D
	goto L
a1:
	S = ck + cm
	fP = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if fP != aM|-2147483648 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aN == 0 {
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if fQ != aG {
		goto f
	}
	m.StepsLeft = b - 1
	fR = Fn7207(m, aN+16, aF, aG)
	a = m.M
	b = m.StepsLeft
	if fR == 0 {
		cn = S
		goto a2
	}
f:
	cl = S + 12
	goto a0
a3:
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = 0
	gg = *(*int32)(unsafe.Add(a, _consts[0]))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+304))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	cG = 2
	m.StepsLeft = b - 1
	gj = Fn222(m, cE+32, gh, cF, base.B2i32(gi != cG), cG, cF)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, _consts[144]))
	aX = 8476198
	aY = 9
	cI = 0
	q = 5381
	i = cI
	N = cI
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = aY + N
	if uint32(cJ) < 8 {
		goto a5
	}
	x = 33
	gl = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[185]))))
	gm = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[186]))))
	gn = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[187]))))
	gp = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[188]))))
	gq = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[189]))))
	gr = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[190]))))
	gs = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[191]))))
	gt = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[192]))))
	q = (((((((q*x+gl)*x+gm)*x+gn)*x+gp)*x+gq)*x+gr)*x+gs)*x + gt
	i = i + 8
	N = N + -8
	goto a4
aU:
	E = aO - L
	switch cs {
	default:
		aV = p
	case 1:
		goto a6
	case 2:
		cx = p
		aU = E
		goto M
	case 3:
		goto a7
	case 4:
		cv = p
		aS = E
		goto N
	case 5:
		goto a8
	case 6:
		ct = p
		aQ = E
		goto O
	case 7:
		goto a9
	}
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cB = cA + (gc|aV)<<2
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if cC != -1 {
		goto bc
	}
	cD = 0
bd:
	goto a3
P:
	gb = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	aV = cy*33 + gb
	goto ba
M:
	ga = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	cy = cx*33 + ga
	cz = aU + 1
	goto P
Q:
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	cx = cw*33 + f9
	aU = aT + 1
	goto M
N:
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	cw = cv*33 + f8
	aT = aS + 1
	goto Q
R:
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	cv = cu*33 + f7
	aS = aR + 1
	goto N
O:
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	cu = ct*33 + f6
	aR = aQ + 1
	goto R
a9:
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[177]))))
	ct = p*33 + f5
	aQ = aO - L + 1
	goto O
a6:
	cy = p
	cz = E
	goto P
a7:
	cw = p
	aT = E
	goto Q
a8:
	cu = p
	aR = E
	goto R
bc:
	T = cA + cC
	gd = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if gd != aV|-2147483648 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aW == 0 {
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if ge != aP {
		goto g
	}
	m.StepsLeft = b - 1
	gf = Fn7207(m, aW+16, aO, aP)
	a = m.M
	b = m.StepsLeft
	if gf == 0 {
		cD = T
		goto bd
	}
g:
	cB = T + 12
	goto bb
be:
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = 0
	gF = *(*int32)(unsafe.Add(a, _consts[0]))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+304))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	cX = 2
	m.StepsLeft = b - 1
	gI = Fn222(m, cV+32, gG, cW, base.B2i32(gH != cX), cX, cW)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	gK = 0
	base.MemoryFill(m, y+8, gK, int32(328))
	gL = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	gM = m.T0[gL].(func(*base.Module, int32, int32, int32) int32)(m, 8398137, 11, 1)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+324)) = 10375376
	*(*int32)(unsafe.Add(a, uint32(y)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gM
	gO = 0
	m.StepsLeft = b - 1
	cY = Fn3526(m, y+8, gO, 32)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = cY
	*(*int32)(unsafe.Add(a, uint32(cY)+248)) = 2936
	base.MemoryCopy(m, int32(11255300), int32(10147600), int32(104))
	gQ = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = 2937
	*(*int32)(unsafe.Add(a, _consts[195])) = 2938
	*(*int32)(unsafe.Add(a, _consts[196])) = 16
	m.G0 = y + 336
	m.StepsLeft = b
	return gQ
a5:
	F = aX - N
	switch cJ {
	default:
		a4 = q
	case 1:
		goto bf
	case 2:
		cO = q
		a3 = F
		goto S
	case 3:
		goto bg
	case 4:
		cM = q
		a1 = F
		goto T
	case 5:
		goto bh
	case 6:
		cK = q
		aZ = F
		goto U
	case 7:
		goto bi
	}
bj:
	cR = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cS = cR + (gB|a4)<<2
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cT != -1 {
		goto bl
	}
	cU = 0
bm:
	goto be
V:
	gA = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	a4 = cP*33 + gA
	goto bj
S:
	gz = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	cP = cO*33 + gz
	cQ = a3 + 1
	goto V
W:
	gy = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	cO = cN*33 + gy
	a3 = a2 + 1
	goto S
T:
	gx = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	cN = cM*33 + gx
	a2 = a1 + 1
	goto W
X:
	gw = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	cM = cL*33 + gw
	a1 = a0 + 1
	goto T
U:
	gv = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	cL = cK*33 + gv
	a0 = aZ + 1
	goto X
bi:
	gu = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[185]))))
	cK = q*33 + gu
	aZ = aX - N + 1
	goto U
bf:
	cP = q
	cQ = F
	goto V
bg:
	cN = q
	a2 = F
	goto W
bh:
	cL = q
	a0 = F
	goto X
bl:
	U = cR + cT
	gC = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if gC != a4|-2147483648 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if a5 == 0 {
		goto h
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if gD != aY {
		goto h
	}
	m.StepsLeft = b - 1
	gE = Fn7207(m, a5+16, aX, aY)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		cU = U
		goto bm
	}
h:
	cS = U + 12
	goto bk
}
func Fn5959(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, g, bv, bw, c, bx, at, au, by, av, bz, aw, v, i, w, j int32
	var ax, bA, ay, bB, az, k, l, x, n, y, bC, bD, bE, aA, aB, d int32
	var z, bF, A, bG, B, bH, bI, C, aC, bJ, bK, aD, D, bL, bM, aE int32
	var o, E, F, e, aF, bN, bO, bP, p, h, aG, aH, bQ, G, aI, H int32
	var bR, I, bS, aJ, bT, aK, aL, aM, bU, bV, J, bW, K, bX, L, bY int32
	var bZ, N, aN, b0, b1, b2, b3, O, b4, P, b5, Q, b6, b7, R, aO int32
	var b8, b9, aP, q, S, aQ, aR, ca, T, cb, cc, r, aS, U, aT, aU int32
	var cd, V, s, W, aV, X, ce, Y, cf, aW, cg, aX, aY, aZ, ch, Z int32
	var a0, aa, ci, ab, cj, a1, ck, a2, a3, a4, cl, cm, a5, ac, cn, ad int32
	var co, ae, cp, cq, af, a6, cr, cs, ct, ag, a7, ah, cu, ai, cv, a8 int32
	var cw, a9, ba, bb, bc, cx, cy, cz, cA, bd, t, aj, be, ak, cB, al int32
	var cC, bf, cD, bg, bh, bi, bj, cE, am, cF, an, cG, ao, cH, cI, ap int32
	var bk, cJ, cK, bl, f, cL, u, aq, bm, ar, cM, as, cN, bn, cO, bo int32
	var bp, bq, br, cP, bs, cQ, bt, cR int32
	bu = m.G0
	g = bu - 32
	m.G0 = g
	m.StepsLeft = b - 1
	bv = Fn5454(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bx + -7 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	bl = 8581403
	m.StepsLeft = b - 1
	f = Fn450(m, bl, c+8, bl)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq == 0 {
		as = u
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = bm + u
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ar) < uint32(cM) {
		bo = ar
		bp = aq
		bq = bm
		goto g
	}
	as = ar
f:
	m.StepsLeft = b - 1
	Fn5447(m, l0, as)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = as
	bp = bn
	bq = cO
g:
	if u == 0 {
		goto h
	}
	br = 16
	base.MemoryCopy(m, bp+bq+br, f+br, u)
h:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = bo
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bs&64 != 0 {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto b
	}
	if bs&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		goto j
	}
	ai = 7
k:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ai)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = a8
	ba = cw
	bb = ai
l:
	bc = a9 + ba
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, uint32(bc)+19)) = cy
	cz = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = bb
	bd = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	t = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == cx {
		al = t
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = be + t
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(cB) {
		bg = aj
		bh = ak
		bi = be
		goto n
	}
	al = ak
m:
	m.StepsLeft = b - 1
	Fn5447(m, l0, al)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = bf
	bh = al
	bi = cD
n:
	if t == 0 {
		goto o
	}
	bj = 16
	base.MemoryCopy(m, bg+bi+bj, bd+bj, t)
o:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = bh
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		goto p
	}
	ao = 1
q:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = ao
	bk = cI
r:
	cJ = 41
	*(*uint8)(unsafe.Add(a, uint32(bk+ap+15))) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = ap
	goto b
d:
	at = 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if au == 0 {
		d = at
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if by&4 == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if av == au {
		d = 1
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = 0
	v = bz
	i = av << 4
	w = aw
	j = aw
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = base.B2i32(i == 0)
	if i == 0 {
		d = ax
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if bA == 0 {
		ay = j
		goto u
	}
	if w != j {
		d = ax
		goto c
	}
	ay = j + 1
u:
	v = v + 16
	i = i + -16
	w = w + 1
	j = ay
	goto t
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		B = at
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bF + 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(bG) {
		C = A
		aC = z
		goto w
	}
	B = A
v:
	m.StepsLeft = b - 1
	Fn5447(m, l0, B)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = B
	aC = bI
w:
	bJ = 91
	*(*uint8)(unsafe.Add(a, uint32(aC+C+15))) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = C
	aD = g + 31
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aE = 0
	o = aE
	E = bL
	F = 1
	e = bM
	aF = aE
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto y
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if bN&4 == 0 {
		goto z
	}
	p = o
	h = aF
	aG = o + 1
	aH = e + 16
A:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bQ == 0 {
		a5 = F
		goto B
	}
	if F&1 != 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto D
	}
	I = 2
E:
	m.StepsLeft = b - 1
	Fn5447(m, l0, I)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = I
	aL = aJ
	aM = bT
F:
	bU = 8236
	*(*uint16)(unsafe.Add(a, uint32(aL+aM)+16)) = uint16(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = aK
C:
	if d != 0 {
		goto G
	}
	if h == 0 {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		goto I
	}
	L = 1
J:
	m.StepsLeft = b - 1
	Fn5447(m, l0, L)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = L
	aN = bZ
K:
	b0 = 39
	*(*uint8)(unsafe.Add(a, uint32(aN+N+15))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = N
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn5448(m, l0, h+16, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto L
	}
	Q = 1
M:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Q
	aO = b7
N:
	b8 = 39
	*(*uint8)(unsafe.Add(a, uint32(aO+R+15))) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = R
O:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != 0 {
		goto P
	}
	ab = 4
Q:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = a1
	a3 = ck
	a4 = ab
R:
	*(*int32)(unsafe.Add(a, uint32(a2+a3)+16)) = 540949792
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = a4
G:
	m.StepsLeft = b - 1
	Fn5959(m, l0, e)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a5 = 0
B:
	o = aG
	E = E + -1
	F = a5
	e = aH
	aF = h
	goto x
s:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = az + 20
	l = bB * 24
	x = az
	n = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = base.B2i32(l == 0)
	if l == 0 {
		d = y
		goto c
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if bC == 0 {
		aA = n
		goto T
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if bD != 0 {
		d = y
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k+-4)))
	if bE != n {
		d = y
		goto c
	}
	aA = n + 1
T:
	aB = 24
	k = k + aB
	l = l + -24
	x = x + aB
	n = aA
	goto S
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac != 0 {
		goto U
	}
	ae = 1
V:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ae)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = ae
	a6 = cq
W:
	cr = 93
	*(*uint8)(unsafe.Add(a, uint32(a6+af+15))) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = af
	goto b
z:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = bP
	h = bO
	aG = o
	aH = e + 24
	goto A
D:
	aI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = aI + 2
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(bR) {
		aK = H
		aL = G
		aM = aI
		goto F
	}
	I = H
	goto E
H:
	if -1 < p {
		goto X
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(aP)
	q = aP - p
	S = g + 30
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 10
	aR = base.I32_div_u_s(q, aQ)
	ca = q - aR*aQ | 48
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ca)
	T = S + -1
	if 9 < uint32(q) {
		q = aR
		S = T
		goto Y
	}
	cb = 45
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cb)
	V = T
Z:
	s = aD - V
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
		Y = s
		goto aa
	}
	aV = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = aV + s
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(ce) {
		aX = X
		aY = W
		aZ = aV
		goto ab
	}
	Y = X
aa:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = Y
	aY = aW
	aZ = cg
ab:
	if s == 0 {
		goto ac
	}
	base.MemoryCopy(m, aY+aZ+16, V, s)
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = aX
	goto O
I:
	bW = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bW + 1
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(bX) {
		N = K
		aN = J
		goto K
	}
	L = K
	goto J
L:
	b4 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = b4 + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(b5) {
		R = P
		aO = O
		goto N
	}
	Q = P
	goto M
X:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(cc)
	r = p
	aS = aD
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = aS + -1
	aT = 10
	aU = base.I32_div_u_s(r, aT)
	cd = r - aU*aT | 48
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cd)
	if 9 < uint32(r) {
		r = aU
		aS = U
		goto ad
	}
	V = U
	goto Z
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = a0 + 4
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(ci) {
		a2 = Z
		a3 = a0
		a4 = aa
		goto R
	}
	ab = aa
	goto Q
U:
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = cn + 1
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(co) {
		af = ad
		a6 = ac
		goto W
	}
	ae = ad
	goto V
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = a7 + 7
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) < uint32(cu) {
		a9 = ag
		ba = a7
		bb = ah
		goto l
	}
	ai = ah
	goto k
p:
	cF = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = cF + 1
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(cG) {
		ap = an
		bk = am
		goto r
	}
	ao = an
	goto q
i:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, c, J, K, L, N, O, P, Q, l, e, R, S, n, T int32
	var f, U, V, W, o, X, p, Y, Z, g, aa, ab, ac, q, ad, r int32
	var ae, af, s, ag, ah, ai, aj, ak, al, am, t, d, an, ao, u, ap int32
	var h, aq, ar, as, v, at, w, au, av, i, aw, ax, ay, x, az, y int32
	var aA, aB, aC, aD, aE, aF, k, aG, aH, z, aI, j, aJ, aK, aL, A int32
	var aM, B, aN, aO int32
	var C, D, E, F, G int64
	_, _, _, _, _ = V, ab, ar, ax, aK
	H = 0
	I = m.G0
	c = I - 480
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, _consts[199]))
	K = *(*int32)(unsafe.Add(a, _consts[200]))
	L = *(*int32)(unsafe.Add(a, _consts[201]))
	N = *(*int32)(unsafe.Add(a, _consts[202]))
	base.MemoryFill(m, c+152, H, int32(328))
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, 8409763, 11, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = 10389280
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = P
	l = 0
	m.StepsLeft = b - 1
	e = Fn3526(m, c+152, l, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = J
	m.StepsLeft = b - 1
	Fn3528(m, e, 4, c+80)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 4
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = n
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	f = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, 8520395, 13, n)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	C = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = C
	m.StepsLeft = b - 1
	V = Fn3553(m, e, f, c+136, 1, 0, c+72)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	p = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto c
	}
	if o&128 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 2
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	g = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, 8522511, 14, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = D
	m.StepsLeft = b - 1
	ab = Fn3553(m, e, g, c+112, 1, 0, c+64)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q&64 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	r = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto d
	}
	if q&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
d:
	af = 0
	*(*int32)(unsafe.Add(a, _consts[203])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = 3261
	s = 11255712
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = s
	base.MemoryCopy(m, s, int32(10147600), int32(96))
	*(*int32)(unsafe.Add(a, _consts[204])) = 3262
	*(*int32)(unsafe.Add(a, _consts[205])) = 3263
	*(*int32)(unsafe.Add(a, _consts[206])) = 3264
	*(*int32)(unsafe.Add(a, _consts[207])) = 3265
	*(*int32)(unsafe.Add(a, _consts[208])) = 64
	*(*int32)(unsafe.Add(a, _consts[209])) = 3266
	*(*int32)(unsafe.Add(a, _consts[210])) = 3267
	*(*int32)(unsafe.Add(a, _consts[211])) = 3268
	*(*int32)(unsafe.Add(a, _consts[212])) = 3269
	*(*int32)(unsafe.Add(a, _consts[213])) = 3270
	*(*int32)(unsafe.Add(a, _consts[214])) = 3271
	*(*int32)(unsafe.Add(a, _consts[215])) = 3272
	*(*int32)(unsafe.Add(a, _consts[216])) = 3273
	*(*int32)(unsafe.Add(a, _consts[217])) = 3274
	*(*int32)(unsafe.Add(a, _consts[218])) = 3275
	*(*int32)(unsafe.Add(a, _consts[219])) = 3276
	ag = *(*int32)(unsafe.Add(a, _consts[220]))
	ah = *(*int32)(unsafe.Add(a, _consts[200]))
	ai = *(*int32)(unsafe.Add(a, _consts[201]))
	aj = *(*int32)(unsafe.Add(a, _consts[202]))
	base.MemoryFill(m, c+152, af, int32(328))
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, 8437677, 13, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = 10390560
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = al
	t = 0
	m.StepsLeft = b - 1
	d = Fn3526(m, c+152, t, t)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ag
	m.StepsLeft = b - 1
	Fn3528(m, d, 4, c+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 4
	u = 1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = u
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	h = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, 8520395, 13, u)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = E
	m.StepsLeft = b - 1
	ar = Fn3553(m, d, h, c+136, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v&64 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	w = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto e
	}
	if v&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 2
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	i = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, 8522511, 14, 1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = F
	m.StepsLeft = b - 1
	ax = Fn3553(m, d, i, c+112, 1, 0, c+32)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x&64 != 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	y = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		goto f
	}
	if x&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7239(m, i)
	a = m.M
	b = m.StepsLeft
f:
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 3261
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 3277
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 11255712
	aC = *(*int32)(unsafe.Add(a, _consts[222]))
	base.MemoryFill(m, c+152, aB, int32(328))
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, 8437668, 22, 1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = 10391520
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aE
	m.StepsLeft = b - 1
	k = Fn3526(m, c+152, d, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	m.StepsLeft = b - 1
	Fn3528(m, k, 1, c+16)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 4
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = z
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	j = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, 8519547, 17, 1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	G = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = G
	m.StepsLeft = b - 1
	aK = Fn3553(m, k, j, c+136, 1, 0, c+8)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if A&64 != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	B = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		goto b
	}
	if A&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7239(m, j)
	a = m.M
	b = m.StepsLeft
b:
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[223])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+252)) = 3277
	*(*int32)(unsafe.Add(a, uint32(k)+248)) = 3261
	m.G0 = c + 480
	m.StepsLeft = b
	return aO
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
i:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
k:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6318(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, c, ai, A, aj, B, C, D, E, ak, al, F, e, f, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, p, aC int32
	var aD, aE, aF, q, aG, aH, G, r, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, H, I, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, h int32
	var a3, a4, a5, a6, J, a7, a8, a9, K, ba, bb, bc, i, bd, be, bf int32
	var L, bg, bh, bi, bj, bk, s, bl, bm, bn, bo, t, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, d, g, bz, N, O, u, v, P, Q, bA int32
	var bB, R, j, S, k, T, bC, bD, bE, bF, bG, bH, bI, U, bJ, V int32
	var W, bK, bL, bM, bN, w, bO, bP, bQ, l, X, bR, bS, bT, bU, bV int32
	var bW, bX, Y, x, y, bY, bZ, b0, b1, Z, b2, aa, ab, b3, b4, ac int32
	var ad, b5, ae, b6, b7, b8, b9, n, ca, cb, cc, cd, ce, cf, af, cg int32
	var ch, ci, o, cj, ck, cl, cm, cn, ag, co, z, cp, cq, cr, cs, ct int32
	var cu int32
	var cv, cw int64
	_, _, _, _, _, _, _, _, _ = aC, aI, a3, bd, bl, bp, bF, ca, cj
	ah = m.G0
	c = ah - 48
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != 0 {
		goto o
	}
	A = 0
	m.StepsLeft = b - 1
	Fn5351(m, A, 8507004, A)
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
o:
	B = l0 + 44
	C = l0 + 32
	D = l0 + 40
	E = l0 + 36
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	if ak != 0 {
		goto b
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = al + F*40
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+28))
	switch am {
	case 0:
		goto p
	case 1:
		goto h
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto e
	default:
		af = F
	}
s:
	if af < 1 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	if cg == 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = 0
	m.StepsLeft = b - 1
	cj = Fn349(m, ch, ci, B, 8459903, 11, o, o, o, o)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, _consts[4]))
	if cl == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cm&16 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3383(m)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag < 1 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = co + ag*40
	cw = *(*int64)(unsafe.Add(a, uint32(z)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(c))) = cw
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn333(m, f)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr == 0 {
		cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cs + -1
		goto g
	}
a:
	m.StepsLeft = b
	return
t:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ct+cu*40)+28)) = 0
	goto b
j:
	goto t
u:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = cf
	goto s
r:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if bi == 0 {
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = 0
	m.StepsLeft = b - 1
	bl = Fn349(m, bj, bk, E, 8459927, 15, c+16, s, s, s)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
w:
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	if br == 0 {
		goto x
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bs&16 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3383(m)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bv+bw*40)+28)) = 0
	goto c
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ba == 0 {
		L = K
		goto y
	}
	if 1 < uint32(K+-1) {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = 0
	m.StepsLeft = b - 1
	bd = Fn349(m, bb, bc, l0+48, 8404795, 11, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = bf
y:
	if L != 1 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bg+bh*40)+28)) = 3
	goto b
h:
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if az == 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = 0
	m.StepsLeft = b - 1
	aC = Fn349(m, aA, aB, C, 8459955, 15, c+32, p, p, p)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
A:
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	if aK == 0 {
		goto k
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aL&16 != 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aM+aN*40)+28)) = 0
	goto b
e:
	at = *(*int32)(unsafe.Add(a, uint32(f)+64))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == -1 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ax+ay*40)+28)) = 1
	goto h
p:
	an = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	if aq == 0 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ar&16 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3383(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
z:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = aE + aF*40
	aG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+24))
	G = 32
	r = 0
	m.StepsLeft = b - 1
	aI = Fn349(m, aG, aH, q+G, 8459877, 11, c+G, r, r, r)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
k:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aP == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aQ = Fn5140(m, c+32)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aQ == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == -1 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H <= I {
		goto D
	}
C:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch aT {
	case 0, 2:
		goto E
	case 1:
		goto F
	default:
	}
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a0 == 0 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = 0
	m.StepsLeft = b - 1
	a3 = Fn349(m, a1, a2, l0+48, 8404795, 11, h, h, h, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(a5+a6*40)+28)) = J
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a7 == J {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if a8&16 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3383(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn3383(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto k
D:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aY != 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aZ+I*40)+28)) = 0
	goto c
F:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aW+aX*40)+28)) = 2
	goto c
E:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aU+aV*40)+28)) = 3
	goto c
v:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	t = 0
	m.StepsLeft = b - 1
	bp = Fn349(m, bn, bo, e+36, 8459861, 11, c+16, t, t, t)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto w
x:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if bx != 8 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if d == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, _consts[222]))
	if d == g {
		goto m
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bz&1 == 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if N != 0 {
		goto I
	}
	T = 0
J:
	if T != 0 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	bF = Fn3385(m, bE, 8438014, bD)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bJ == U {
		goto K
	}
	V = 0
L:
	*(*int32)(unsafe.Add(a, uint32(bH+bI*40)+28)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bL = Fn5417(m, bK, W*40+80)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL
	bN = *(*int32)(unsafe.Add(a, uint32(d)+252))
	m.StepsLeft = b - 1
	w = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, d, c+16, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 40
	X = bP + bQ*l
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bR
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = cv
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bS+bT*l))) = w
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bU+bV*l)+24)) = d
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bW+bX*l)+28)) = 4
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x < 1 {
		goto n
	}
	y = Y + x*40
	bY = *(*int32)(unsafe.Add(a, uint32(y+-16)))
	if bY != 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(y+-8)))
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = b0 + b1*40
	b2 = *(*int32)(unsafe.Add(a, uint32(Z+-4)))
	ac = Z
	ad = b2
M:
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = ad
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	if ae == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if b7 == 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = 0
	m.StepsLeft = b - 1
	ca = Fn349(m, b8, b9, D, 8459889, 13, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[4]))
	if cc == 0 {
		goto c
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cd&16 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3383(m)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
d:
	T = k
	goto J
H:
	R = d
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(j == g)
	if j == g {
		k = S
		goto d
	}
	if j != 0 {
		R = j
		goto O
	}
	k = S
	goto d
I:
	O = N + 1
	u = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = O + -1
	P = 0
	Q = base.B2i32(v != P)
	if v == P {
		k = Q
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+284))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+u)))
	if bB != g {
		O = v
		u = u + 4
		goto P
	}
	k = Q
	goto d
K:
	V = U
	goto L
n:
	aa = 0
	ab = 40
	*(*int32)(unsafe.Add(a, uint32(Y+x*ab)+32)) = aa
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = b3 + b4*ab
	ad = aa
	goto M
}
func Fn6908(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b))) = l0
	e = m.G1
	m.StepsLeft = a - 1
	Fn6914(m, e+8565589, b)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aj, cK, aX, j, aY, q, aZ, ak, c, d, x, y, al, am, an, ao int32
	var a0, G, ap, cL, aq, a1, a2, cM, cN, a3, cO, a4, a5, z, f, p int32
	var a6, a7, a8, cP, a9, cQ, ba, cR, bb, bc, A, ar, bd, be, bf, g int32
	var cS, H, cT, I, cU, bg, J, cV, as, r, bh, bi, bj, bk, at, bl int32
	var bm, bn, au, bo, bp, cW, B, K, bq, av, s, aw, ax, L, ay, cX int32
	var cY, br, bs, bt, bu, N, O, cZ, c0, c1, bv, c2, c3, bw, bx, by int32
	var h, c4, P, c5, Q, c6, bz, R, c7, az, t, bA, bB, bC, bD, aA int32
	var bE, bF, bG, aB, bH, bI, c8, C, S, bJ, aC, u, aD, aE, T, aF int32
	var c9, da, bK, bL, bM, bN, U, V, db, dc, dd, bO, de, bP, df, bQ int32
	var bR, bS, dg, bT, dh, bU, di, bV, dj, bW, bX, bY, bZ, b0, dk, b1 int32
	var dl, b2, b3, b4, dm, b5, dn, b6, b7, do, l, o, n, k, dp, b8 int32
	var W, b9, aG, dq, ca, cb, aH, cc, cd, ce, aI, cf, cg, aJ, X, aK int32
	var D, dr, ch, E, aL, ds, Y, ci, aM, dt, cj, aN, ck, cl, aO, Z int32
	var cm, cn, aP, co, aa, cp, cq, cr, i, cs, du, ab, dv, ac, dw, ct int32
	var ad, dx, aQ, v, cu, cv, cw, cx, aR, cy, cz, cA, aS, cB, cC, dy int32
	var F, ae, cD, aT, w, aU, aV, af, aW, dz, dA, cE, cF, cG, cH, ag int32
	var ah, dB, dC, dD, cI, dE, ai, dF, cJ, e int32
	_ = cL
	aj = 0
	cK = m.G0
	aX = 16
	j = cK - aX
	m.G0 = j
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = aj
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = aj
	aY = l2 + aX
	q = l2 + 8
	aZ = l2 + 24
	ak = l2 + 20
	c = l0
	d = l1
	x = aj
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if y == 0 {
		goto t
	}
	if y == 37 {
		goto u
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if y == 32 {
		goto v
	}
	if uint32(base.I32_extend8_s(y)+-14) < 4294967291 {
		goto w
	}
v:
	if al&255 == 0 {
		G = c
		goto k
	}
	am = c
	an = al
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if an&255 == 32 {
		goto y
	}
	if uint32(base.I32_extend8_s(an)+-14) < 4294967291 {
		G = am
		goto k
	}
y:
	ao = am + 1
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if a0 != 0 {
		am = ao
		an = a0
		goto x
	}
	G = ao
k:
	c = G
	d = d + 1
	goto a
b:
	m.G0 = j + 16
	m.StepsLeft = a
	return e
t:
	if x == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(b, uint32(j)+4))
	*(*int32)(unsafe.Add(b, uint32(ak))) = ai
	if x&2 == 0 {
		goto z
	}
	dF = *(*int32)(unsafe.Add(b, uint32(j)+8))
	cJ = ai + dF*100 + -1900
A:
	*(*int32)(unsafe.Add(b, uint32(ak))) = cJ
p:
	e = c
	goto b
u:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	cL = base.B2i32(ap == 43)
	if ap == 43 {
		goto B
	}
	aq = d + 1
C:
	if ap == 43 {
		goto D
	}
	a1 = 1
E:
	a2 = int32(*(*int8)(unsafe.Add(b, uint32(d+a1))))
	if 9 < uint32(a2+-48) {
		a4 = a2
		a5 = aq
		z = -1
		goto F
	}
	m.StepsLeft = a - 1
	cM = Fn7203(m, aq, j, 10)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(j)))
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	a4 = cO
	a5 = a3
	z = cM
F:
	f = a5 + 1
	p = 0
	switch a4&255 + -37 {
	case 0:
		goto G
	default:
		e = p
		goto b
	case 28, 60:
		cn = 131072
		aP = 7
		co = aZ
		goto q
	case 29, 61, 67:
		goto H
	case 30:
		goto I
	case 31:
		goto J
	case 35:
		goto K
	case 36:
		goto L
	case 40:
		goto M
	case 45:
		goto N
	case 46:
		l = 61
		o = p
		n = p
		k = l2
		goto c
	case 47:
		goto O
	case 48, 50:
		goto P
	case 51:
		goto Q
	case 52:
		goto R
	case 62:
		goto S
	case 63, 64:
		goto T
	case 69:
		goto U
	case 72:
		goto V
	case 73, 79:
		goto W
	case 75:
		goto X
	case 77:
		goto Y
	case 82:
		goto Z
	case 83:
		goto aa
	case 84:
		goto ab
	}
w:
	if al&255 != y {
		e = 0
		goto b
	}
	G = c + 1
	goto k
B:
	aq = d + 2
	goto C
D:
	a1 = 2
	goto E
d:
	m.StepsLeft = a
	return 0
q:
	aa = aP << 1
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa < 1 {
		e = p
		goto b
	}
	cp = *(*int32)(unsafe.Add(b, _consts[39]))
	if cp != 0 {
		cr = cp
		goto ad
	}
	cq = 28034768
	*(*int32)(unsafe.Add(b, _consts[39])) = cq
	cr = cq
ad:
	m.StepsLeft = a - 1
	i = Fn7090(m, cn+-1+aa, cr)
	b = m.M
	a = m.StepsLeft
	cs = aa + -1
	if i&3 == 0 {
		v = i
		goto e
	}
	du = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if du != 0 {
		goto ae
	}
	ae = i - i
af:
	if ae != 0 {
		goto ag
	}
	cI = 0
ah:
	if cI != 0 {
		aa = cs
		goto ac
	}
	dE = base.I32_rem_u_s(cs, aP)
	*(*int32)(unsafe.Add(b, uint32(co))) = dE
	c = c + ae
	d = f
	goto a
H:
	cn = 131086
	aP = 12
	co = aY
	goto q
l:
	dr = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch dr + -43 {
	case 0:
		goto ai
	default:
		E = c
		aL = 1
	case 2:
		goto aj
	}
r:
	ds = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	if 9 < uint32(ds+-48) {
		e = p
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(D))) = 0
	if 1 <= X {
		goto ak
	}
	aO = E
	Z = 0
s:
	if aL != 0 {
		goto al
	}
	cm = 0 - Z
am:
	*(*int32)(unsafe.Add(b, uint32(D))) = cm + aK
	c = aO
	d = f
	x = aJ
	goto a
I:
	cf = 0
	if z < cf {
		goto an
	}
	cg = z
ao:
	aJ = x | 2
	X = cg
	aK = cf
	D = j + 8
	goto l
c:
	dp = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if 9 < uint32(dp+-48) {
		e = p
		goto b
	}
	b8 = 0
	*(*int32)(unsafe.Add(b, uint32(k))) = b8
	W = c
	b9 = 1
	aG = b8
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dq = int32(*(*int8)(unsafe.Add(b, uint32(W))))
	ca = dq + -48
	if 9 < uint32(ca) {
		ce = W
		aI = aG
		goto aq
	}
	cb = 10
	aH = ca + aG*cb
	*(*int32)(unsafe.Add(b, uint32(k))) = aH
	cc = W + 1
	cd = b9 * cb
	if uint32(cd) <= uint32(l+n) {
		W = cc
		b9 = cd
		aG = aH
		goto ap
	}
	ce = cc
	aI = aH
aq:
	if uint32(aI-n) < uint32(l) {
		goto ar
	}
	e = 0
	goto b
T:
	l = 31
	o = 0
	n = 1
	k = l2 + 12
	goto c
G:
	do = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if do == 37 {
		c = c + 1
		d = f
		goto a
	}
	e = p
	goto b
R:
	b6 = 0
	if z < b6 {
		goto as
	}
	b7 = z
at:
	aJ = b6
	X = b7
	aK = -1900
	D = ak
	goto l
ab:
	aJ = x | 1
	X = 2
	aK = 0
	D = j + 4
	goto l
Q:
	b2 = *(*int32)(unsafe.Add(b, _consts[39]))
	if b2 != 0 {
		b4 = b2
		goto au
	}
	b3 = 28034768
	*(*int32)(unsafe.Add(b, _consts[39])) = b3
	b4 = b3
au:
	m.StepsLeft = a - 1
	dm = Fn7090(m, 131114, b4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b5 = Fn7070(m, c, dm, l2)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto d
	}
	if b5 != 0 {
		c = b5
		d = f
		goto a
	}
	e = 0
	goto b
aa:
	bY = *(*int32)(unsafe.Add(b, _consts[39]))
	if bY != 0 {
		b0 = bY
		goto av
	}
	bZ = 28034768
	*(*int32)(unsafe.Add(b, _consts[39])) = bZ
	b0 = bZ
av:
	m.StepsLeft = a - 1
	dk = Fn7090(m, 131113, b0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b1 = Fn7070(m, c, dk, l2)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto d
	}
	if b1 != 0 {
		c = b1
		d = f
		goto a
	}
	e = 0
	goto b
Z:
	bX = 0
	l = 7
	o = bX
	n = bX
	k = aZ
	goto c
P:
	bW = 0
	l = 54
	o = bW
	n = bW
	k = j + 12
	goto c
O:
	m.StepsLeft = a - 1
	bV = Fn7070(m, c, 8523316, l2)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto d
	}
	if bV != 0 {
		c = bV
		d = f
		goto a
	}
	e = 0
	goto b
N:
	m.StepsLeft = a - 1
	bU = Fn7070(m, c, 8527656, l2)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto d
	}
	if bU != 0 {
		c = bU
		d = f
		goto a
	}
	e = 0
	goto b
Y:
	bQ = *(*int32)(unsafe.Add(b, _consts[39]))
	if bQ != 0 {
		bS = bQ
		goto aw
	}
	bR = 28034768
	*(*int32)(unsafe.Add(b, _consts[39])) = bR
	bS = bR
aw:
	m.StepsLeft = a - 1
	dg = Fn7090(m, 131115, bS)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bT = Fn7070(m, c, dg, l2)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto d
	}
	if bT != 0 {
		c = bT
		d = f
		goto a
	}
	e = 0
	goto b
X:
	bd = *(*int32)(unsafe.Add(b, _consts[39]))
	if bd != 0 {
		bf = bd
		goto ax
	}
	be = 28034768
	*(*int32)(unsafe.Add(b, _consts[39])) = be
	bf = be
ax:
	m.StepsLeft = a - 1
	g = Fn7090(m, 131110, bf)
	b = m.M
	a = m.StepsLeft
	if g&3 == 0 {
		r = g
		goto f
	}
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if cS != 0 {
		goto ay
	}
	K = g - g
az:
	if K != 0 {
		goto aA
	}
	bv = 0
aB:
	if bv != 0 {
		goto aC
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(q)))
	c3 = base.I32_rem_s(c2, int32(12))
	*(*int32)(unsafe.Add(b, uint32(q))) = c3
	c = c + K
	d = f
	goto a
W:
	A = c
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if ar == 0 {
		c = A
		d = f
		goto a
	}
	if ar&255 == 32 {
		goto aE
	}
	if uint32(base.I32_extend8_s(ar)+-14) < 4294967291 {
		c = A
		d = f
		goto a
	}
aE:
	A = A + 1
	goto aD
M:
	bc = 0
	l = 60
	o = bc
	n = bc
	k = l2 + 4
	goto c
V:
	l = 12
	o = -1
	n = 1
	k = aY
	goto c
U:
	l = 366
	o = -1
	n = 1
	k = l2 + 28
	goto c
L:
	l = 12
	o = 0
	n = 1
	k = q
	goto c
K:
	bb = 0
	l = 24
	o = bb
	n = bb
	k = q
	goto c
J:
	m.StepsLeft = a - 1
	ba = Fn7070(m, c, 8394556, l2)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto d
	}
	if ba != 0 {
		c = ba
		d = f
		goto a
	}
	e = p
	goto b
S:
	a6 = *(*int32)(unsafe.Add(b, _consts[39]))
	if a6 != 0 {
		a8 = a6
		goto aF
	}
	a7 = 28034768
	*(*int32)(unsafe.Add(b, _consts[39])) = a7
	a8 = a7
aF:
	m.StepsLeft = a - 1
	cP = Fn7090(m, 131112, a8)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a9 = Fn7070(m, c, cP, l2)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto d
	}
	if a9 != 0 {
		c = a9
		d = f
		goto a
	}
	e = 0
	goto b
aC:
	bw = *(*int32)(unsafe.Add(b, _consts[39]))
	if bw != 0 {
		by = bw
		goto aG
	}
	bx = 28034768
	*(*int32)(unsafe.Add(b, _consts[39])) = bx
	by = bx
aG:
	m.StepsLeft = a - 1
	h = Fn7090(m, 131111, by)
	b = m.M
	a = m.StepsLeft
	if h&3 == 0 {
		t = h
		goto g
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if c4 != 0 {
		goto aH
	}
	S = h - h
aI:
	if S != 0 {
		goto aJ
	}
	bO = 0
aK:
	if bO == 0 {
		goto aL
	}
	e = 0
	goto b
h:
	K = B - g
	goto az
f:
	bh = r + -5
	bi = r + -4
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = 4
	bk = bh + bj
	at = bi + bj
	bl = *(*int32)(unsafe.Add(b, uint32(at)))
	bm = -2139062144
	if (16843008-bl|bl)&bm == bm {
		bh = bk
		bi = at
		goto aM
	}
	bn = bk
	au = at
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = 1
	bp = bn + bo
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if cW != 0 {
		bn = bp
		au = au + bo
		goto aN
	}
	B = bp
	goto h
ay:
	H = g + 1
	if H&3 == 0 {
		r = H
		goto f
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if cT == 0 {
		B = H
		goto h
	}
	I = g + 2
	if I&3 == 0 {
		r = I
		goto f
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if cU == 0 {
		B = I
		goto h
	}
	bg = 3
	J = g + bg
	if J&bg == 0 {
		r = J
		goto f
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if cV == 0 {
		B = J
		goto h
	}
	as = g + 4
	if as&3 != 0 {
		B = as
		goto h
	}
	r = as
	goto f
aA:
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bq == 0 {
		bu = g
		goto aO
	}
	av = c + 1
	s = g
	aw = K + -1
	ax = bq
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = ax & 255
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ay == 0 {
		N = s
		O = L
		goto m
	}
	if aw == 0 {
		N = s
		O = L
		goto m
	}
	if ax&255 == ay {
		goto aQ
	}
	m.StepsLeft = a - 1
	cX = Fn7086(m, L)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cY = Fn7086(m, ay)
	b = m.M
	a = m.StepsLeft
	if cX != cY {
		N = s
		O = L
		goto m
	}
aQ:
	br = 1
	bs = s + br
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bt != 0 {
		av = av + br
		s = bs
		aw = aw + -1
		ax = bt
		goto aP
	}
	bu = bs
aO:
	N = bu
	O = 0
m:
	m.StepsLeft = a - 1
	cZ = Fn7086(m, O)
	b = m.M
	a = m.StepsLeft
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	m.StepsLeft = a - 1
	c1 = Fn7086(m, c0)
	b = m.M
	a = m.StepsLeft
	bv = cZ - c1
	goto aB
aL:
	de = *(*int32)(unsafe.Add(b, uint32(q)))
	bP = 12
	df = base.I32_rem_s(de, bP)
	*(*int32)(unsafe.Add(b, uint32(q))) = df + bP
	c = c + S
	d = f
	goto a
i:
	S = C - h
	goto aI
g:
	bA = t + -5
	bB = t + -4
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = 4
	bD = bA + bC
	aA = bB + bC
	bE = *(*int32)(unsafe.Add(b, uint32(aA)))
	bF = -2139062144
	if (16843008-bE|bE)&bF == bF {
		bA = bD
		bB = aA
		goto aR
	}
	bG = bD
	aB = aA
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = 1
	bI = bG + bH
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if c8 != 0 {
		bG = bI
		aB = aB + bH
		goto aS
	}
	C = bI
	goto i
aH:
	P = h + 1
	if P&3 == 0 {
		t = P
		goto g
	}
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if c5 == 0 {
		C = P
		goto i
	}
	Q = h + 2
	if Q&3 == 0 {
		t = Q
		goto g
	}
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if c6 == 0 {
		C = Q
		goto i
	}
	bz = 3
	R = h + bz
	if R&bz == 0 {
		t = R
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if c7 == 0 {
		C = R
		goto i
	}
	az = h + 4
	if az&3 != 0 {
		C = az
		goto i
	}
	t = az
	goto g
aJ:
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bJ == 0 {
		bN = h
		goto aT
	}
	aC = c + 1
	u = h
	aD = S + -1
	aE = bJ
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = aE & 255
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aF == 0 {
		U = u
		V = T
		goto n
	}
	if aD == 0 {
		U = u
		V = T
		goto n
	}
	if aE&255 == aF {
		goto aV
	}
	m.StepsLeft = a - 1
	c9 = Fn7086(m, T)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	da = Fn7086(m, aF)
	b = m.M
	a = m.StepsLeft
	if c9 != da {
		U = u
		V = T
		goto n
	}
aV:
	bK = 1
	bL = u + bK
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if bM != 0 {
		aC = aC + bK
		u = bL
		aD = aD + -1
		aE = bM
		goto aU
	}
	bN = bL
aT:
	U = bN
	V = 0
n:
	m.StepsLeft = a - 1
	db = Fn7086(m, V)
	b = m.M
	a = m.StepsLeft
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	m.StepsLeft = a - 1
	dd = Fn7086(m, dc)
	b = m.M
	a = m.StepsLeft
	bO = db - dd
	goto aK
as:
	b7 = 4
	goto at
ar:
	*(*int32)(unsafe.Add(b, uint32(k))) = aI + o
	c = ce
	d = f
	goto a
an:
	cg = 2
	goto ao
aj:
	E = c + 1
	aL = 0
	goto r
ai:
	ch = 1
	E = c + ch
	aL = ch
	goto r
ak:
	Y = E
	ci = X
	aM = 0
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dt = int32(*(*int8)(unsafe.Add(b, uint32(Y))))
	cj = dt + -48
	if 9 < uint32(cj) {
		aO = Y
		Z = aM
		goto s
	}
	aN = cj + aM*10
	*(*int32)(unsafe.Add(b, uint32(D))) = aN
	ck = Y + 1
	cl = ci + -1
	if cl != 0 {
		Y = ck
		ci = cl
		aM = aN
		goto aW
	}
	aO = ck
	Z = aN
	goto s
al:
	cm = Z
	goto am
j:
	ae = F - i
	goto af
e:
	cu = v + -5
	cv = v + -4
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = 4
	cx = cu + cw
	aR = cv + cw
	cy = *(*int32)(unsafe.Add(b, uint32(aR)))
	cz = -2139062144
	if (16843008-cy|cy)&cz == cz {
		cu = cx
		cv = aR
		goto aX
	}
	cA = cx
	aS = aR
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = 1
	cC = cA + cB
	dy = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if dy != 0 {
		cA = cC
		aS = aS + cB
		goto aY
	}
	F = cC
	goto j
ae:
	ab = i + 1
	if ab&3 == 0 {
		v = ab
		goto e
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if dv == 0 {
		F = ab
		goto j
	}
	ac = i + 2
	if ac&3 == 0 {
		v = ac
		goto e
	}
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if dw == 0 {
		F = ac
		goto j
	}
	ct = 3
	ad = i + ct
	if ad&ct == 0 {
		v = ad
		goto e
	}
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if dx == 0 {
		F = ad
		goto j
	}
	aQ = i + 4
	if aQ&3 != 0 {
		F = aQ
		goto j
	}
	v = aQ
	goto e
ag:
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cD == 0 {
		cH = i
		goto aZ
	}
	aT = c + 1
	w = i
	aU = ae + -1
	aV = cD
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = aV & 255
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aW == 0 {
		ag = w
		ah = af
		goto o
	}
	if aU == 0 {
		ag = w
		ah = af
		goto o
	}
	if aV&255 == aW {
		goto a1
	}
	m.StepsLeft = a - 1
	dz = Fn7086(m, af)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dA = Fn7086(m, aW)
	b = m.M
	a = m.StepsLeft
	if dz != dA {
		ag = w
		ah = af
		goto o
	}
a1:
	cE = 1
	cF = w + cE
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if cG != 0 {
		aT = aT + cE
		w = cF
		aU = aU + -1
		aV = cG
		goto a0
	}
	cH = cF
aZ:
	ag = cH
	ah = 0
o:
	m.StepsLeft = a - 1
	dB = Fn7086(m, ah)
	b = m.M
	a = m.StepsLeft
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	m.StepsLeft = a - 1
	dD = Fn7086(m, dC)
	b = m.M
	a = m.StepsLeft
	cI = dB - dD
	goto ah
z:
	if 68 < ai {
		goto p
	}
	cJ = ai + 100
	goto A
}
func Fn7189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, n, E, aV, aW, aX, aY, o, F, G, aZ, a0, a1, a2, p, h int32
	var H, a3, a4, a5, a6, v, I, a7, a8, a9, ba, J, ae, bb, af, bc int32
	var bd, be, K, bf, bg, bh, bi, bj, L, N, O, ag, ah, P, bk, bl int32
	var bm, bn, ai, Q, R, S, T, bo, bp, bq, br, w, U, c, i, aj int32
	var ak, al, am, an, V, bs, bt, bu, bv, x, ao, ap, q, bw, aq, W int32
	var bx, by, bz, bA, y, ar, as, at, X, bB, bC, bD, bE, z, Y, r int32
	var bF, au, av, Z, bG, bH, bI, bJ, s, aw, d, e, bK, aa, bL, bM int32
	var bN, bO, ax, bP, bQ, ay, t, bR int32
	var ab, bS, az, aA, bT, ac, aB, aC, u, aD, aE, A, aF, aG, aH, B int64
	var aI, C, ad, aJ, aK, j, aL, k, aM, aN, D, aO, aP, aQ, aR, aS int64
	var bU, f, l, bV, aT, g int64
	_, _ = bw, bF
	aU = m.G0
	n = aU - 16
	m.G0 = n
	if 36 < uint32(l1) {
		goto f
	}
	if l1 == 1 {
		goto f
	}
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if E == aV {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	o = aW
o:
	if uint32(o+-9) < 5 {
		goto g
	}
	switch o + -32 {
	case 0:
		goto g
	default:
	case 11, 13:
		goto p
	}
	p = o
	h = 0
h:
	if base.B2i32(l1 != 0)&base.B2i32(l1 != 16) != 0 {
		goto i
	}
	if p != 48 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if H == a3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	v = a4
r:
	if v&-33 != 88 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if I == a7 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = a8
u:
	ae = 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[225]))))
	if uint32(bb) < uint32(ae) {
		c = ae
		i = J
		goto e
	}
	ab = 0
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if bS < ab {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af + -1
	if l2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af + -2
	g = ab
c:
	m.G0 = n + 16
	m.StepsLeft = b
	return g
d:
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if bV < 0 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bR + -1
w:
	if uint64(l) < uint64(l3) {
		goto k
	}
	if base.I32_wrap_i64(l3)&1 != 0 {
		goto l
	}
	if t != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 68
	g = l3 + -1
	goto c
a:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[225]))))
	if uint32(d) <= uint32(bK) {
		t = h
		l = f
		goto d
	}
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aa == bL {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa + 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ax = bM
z:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[225]))))
	if uint32(bP) < uint32(d) {
		goto x
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 68
	if l3&1 == 0 {
		goto A
	}
	ay = bQ
B:
	t = ay
	l = l3
	goto d
e:
	if c&(c+-1) == 0 {
		goto C
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[225]))))
	if uint32(aj) < uint32(c) {
		goto D
	}
	d = c
	e = i
	f = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[29])) = 28
	g = 0
	goto c
p:
	if o == 45 {
		goto E
	}
	F = 0
F:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if G == aZ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	p = a0
	h = F
	goto h
n:
	m.StepsLeft = b - 1
	aX = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY == 0 {
		o = aX
		goto o
	}
b:
	m.StepsLeft = b
	return 0
E:
	F = -1
	goto F
G:
	m.StepsLeft = b - 1
	a1 = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	p = a1
	h = F
	goto h
m:
	if L != 10 {
		c = L
		i = N
		goto e
	}
	O = N + -48
	if 9 < uint32(O) {
		S = O
		ac = 0
		goto H
	}
	ag = O
	ah = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if P == bk {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ai = bl
K:
	Q = ah*10 + ag
	R = ai + -48
	if 9 < uint32(R) {
		goto L
	}
	if uint32(Q) < 429496729 {
		ag = R
		ah = Q
		goto I
	}
L:
	S = R
	ac = base.I64_extend_i32_u(Q)
H:
	if 9 < uint32(S) {
		t = h
		l = ac
		goto d
	}
	aB = ac * 10
	aC = base.I64_extend_i32_u(S)
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if T == bo {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T + 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	w = bp
O:
	u = aB + aC
	U = w + -48
	if 9 < uint32(U) {
		goto P
	}
	if uint64(u) < 1844674407370955162 {
		goto Q
	}
P:
	if 9 < uint32(U) {
		t = h
		l = u
		goto d
	}
	d = 10
	e = w
	f = u
	goto a
i:
	if l1 != 0 {
		goto R
	}
	K = 10
S:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[225]))))
	if uint32(bf) < uint32(K) {
		L = K
		N = p
		goto m
	}
	aA = 0
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if bT < aA {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bg + -1
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(bh - bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bj
	*(*int32)(unsafe.Add(a, _consts[29])) = 28
	g = aA
	goto c
q:
	m.StepsLeft = b - 1
	a5 = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	v = a5
	goto r
s:
	if l1 != 0 {
		L = l1
		N = v
		goto m
	}
	c = 8
	i = v
	goto e
t:
	m.StepsLeft = b - 1
	a9 = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	J = a9
	goto u
j:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = az
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(bc - bd)
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = be
	g = az
	goto c
v:
	if l2 != 0 {
		g = ab
		goto c
	}
	goto j
R:
	K = l1
	goto S
J:
	m.StepsLeft = b - 1
	bm = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	ai = bm
	goto K
U:
	d = 10
	e = w
	f = u
	goto a
N:
	m.StepsLeft = b - 1
	bq = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	w = bq
	goto O
Q:
	aD = u * 10
	aE = base.I64_extend_i32_u(U)
	if uint64(aD) <= uint64(aE^-1) {
		aB = aD
		aC = aE
		goto M
	}
	goto U
D:
	as = 0
	at = aj
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if X == bB {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	z = bC
X:
	Y = at + as*c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[225]))))
	bF = base.B2i32(uint32(c) <= uint32(r))
	if uint32(c) <= uint32(r) {
		goto Y
	}
	if uint32(Y) < 119304647 {
		as = Y
		at = r
		goto V
	}
Y:
	aI = base.I64_extend_i32_u(Y)
	if uint32(c) <= uint32(r) {
		d = c
		e = z
		f = aI
		goto a
	}
	C = base.I64_extend_i32_u(c)
	au = z
	ad = aI
	av = r
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = ad * C
	aK = base.I64_extend_i32_u(av) & 255
	if uint64(aK^-1) < uint64(aJ) {
		d = c
		e = au
		f = ad
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Z == bG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	s = bH
ab:
	j = aJ + aK
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[225]))))
	if uint32(c) <= uint32(aw) {
		d = c
		e = s
		f = j
		goto a
	}
	aL = 0
	k = 32
	aM = int64(uint64(j) >> (uint(k) % 64))
	aN = int64(uint64(C) >> (uint(k) % 64))
	D = 4294967295
	aO = j & D
	aP = C & D
	aQ = aO * aP
	aR = int64(uint64(aQ)>>(uint(k)%64)) + aO*aN
	aS = aR&D + aM*aP
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aL*C + aL*j + aM*aN + int64(uint64(aR)>>(uint(k)%64)) + int64(uint64(aS)>>(uint(k)%64))
	*(*int64)(unsafe.Add(a, uint32(n))) = aS<<(uint(k)%64) | aQ&D
	bU = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if bU == 0 {
		au = s
		ad = j
		av = aw
		goto Z
	}
	d = c
	e = s
	f = j
	goto a
C:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[225]))))
	if !(uint32(ak) < uint32(c)) {
		d = c
		e = i
		f = 0
		goto a
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c*23)>>5)&7)+uint32(_consts[226]))))
	am = ak
	an = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V == bs {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V + 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	x = bt
ae:
	ao = an << (uint(al) % 32)
	ap = int32(int64(am) | int64(ao))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[225]))))
	bw = base.B2i32(uint32(c) <= uint32(q))
	if uint32(c) <= uint32(q) {
		goto af
	}
	if uint32(ao) < 134217728 {
		am = q
		an = ap
		goto ac
	}
af:
	A = base.I64_extend_i32_u(ap)
	if uint32(c) <= uint32(q) {
		d = c
		e = x
		f = A
		goto a
	}
	aF = base.I64_extend_i32_u(al)
	aG = int64(base.Ui64(int64(-1)) >> (uint(aF) % 64))
	if uint64(aG) < uint64(A) {
		d = c
		e = x
		f = A
		goto a
	}
	aq = q
	aH = A
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if W == bx {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	y = by
ai:
	B = aH<<(uint(aF)%64) | base.I64_extend_i32_u(aq)&255
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[225]))))
	if uint32(c) <= uint32(ar) {
		d = c
		e = y
		f = B
		goto a
	}
	if uint64(B) <= uint64(aG) {
		aq = ar
		aH = B
		goto ag
	}
	d = c
	e = y
	f = B
	goto a
ad:
	m.StepsLeft = b - 1
	bu = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	x = bu
	goto ae
ah:
	m.StepsLeft = b - 1
	bz = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	y = bz
	goto ai
W:
	m.StepsLeft = b - 1
	bD = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	z = bD
	goto X
aa:
	m.StepsLeft = b - 1
	bI = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	s = bI
	goto ab
y:
	m.StepsLeft = b - 1
	bN = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	ax = bN
	goto z
A:
	ay = h
	goto B
k:
	aT = base.I64_extend_i32_s(t)
	g = l ^ aT - aT
	goto c
l:
	if uint64(l) <= uint64(l3) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 68
	g = l3
	goto c
}
func Fn7239(m *base.Module, l0 int32) {
	e := m.StepsLeft
	a := m.M
	var R, z, C, D, d, A, c, aL, i, aM, k, E, aN, aO, s, S int32
	var T, U, V, W, l, t, F, u, X, Y, Z, aa, g, ab, ac, aP int32
	var aQ, aR, aS, G, H, f, b, q, aT, aU, aV, ad, aW, ae, af, aX int32
	var aY, B, v, n, I, aZ, a0, w, ag, ah, ai, aj, ak, o, x, J int32
	var y, al, am, h, an, ao, a1, a2, a3, a4, K, L, j, N, ap, aq int32
	var ar, a5, O, as, at, r, P, au, av, aw, a6, Q, p, a7, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, a8, a9, aI, aJ, aK int32
	_, _, _, _, _, _, _ = aN, aQ, aU, aX, aZ, a2, a8
	if l0 == 0 {
		goto c
	}
	R = -8
	z = l0 + R
	C = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	D = C & R
	d = z + D
	if C&1 != 0 {
		f = D
		b = z
		goto a
	}
	if C&2 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = z - A
	aL = *(*int32)(unsafe.Add(a, _consts[227]))
	if uint32(c) < uint32(aL) {
		goto c
	}
	i = A + D
	aM = *(*int32)(unsafe.Add(a, _consts[228]))
	if c == aM {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(A) {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != E {
		goto m
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[229]))
	*(*int32)(unsafe.Add(a, _consts[229])) = aO & base.I32_rotl(int32(-2), int32(uint32(A)>>3))
	f = i
	b = c
a:
	if uint32(d) <= uint32(b) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&1 == 0 {
		goto c
	}
	if q&2 != 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, _consts[230]))
	if d != aT {
		goto o
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[230])) = b
	aV = *(*int32)(unsafe.Add(a, _consts[231]))
	ad = aV + f
	*(*int32)(unsafe.Add(a, _consts[231])) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad | 1
	aW = *(*int32)(unsafe.Add(a, _consts[228]))
	if b == aW {
		ae = 0
		*(*int32)(unsafe.Add(a, _consts[232])) = ae
		*(*int32)(unsafe.Add(a, _consts[228])) = ae
		m.StepsLeft = e
		return
	}
c:
	m.StepsLeft = e
	return
d:
	if s == 0 {
		f = i
		b = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = ab << 2
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[233])))
	if c != aP {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[233]))) = g
	if g != 0 {
		goto f
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[234]))
	*(*int32)(unsafe.Add(a, _consts[234])) = aR & base.I32_rotl(int32(-2), ab)
	f = i
	b = c
	goto a
q:
	g = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	f = i
	b = c
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = 3
	if Z&aa != aa {
		f = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z & -2
	*(*int32)(unsafe.Add(a, _consts[232])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	m.StepsLeft = e
	return
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != c {
		S = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(S)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
		g = k
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if T == 0 {
		goto r
	}
	V = T
	W = c + 20
s:
	t = V
	u = W
	l = t
	F = u
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if X != 0 {
		t = X
		u = l + 20
		l = t
		F = u
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if Y != 0 {
		t = Y
		u = l + 16
		l = t
		F = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	g = l
	goto d
r:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U == 0 {
		goto q
	}
	V = U
	W = c + 16
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = g
t:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H == 0 {
		f = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g
	f = i
	b = c
	goto a
p:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aS != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
v:
	if g == 0 {
		f = i
		b = c
		goto a
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
	goto v
h:
	if 255 < uint32(j) {
		goto w
	}
	N = j & 248
	ap = N + 28037188
	aq = *(*int32)(unsafe.Add(a, _consts[229]))
	ar = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if aq&ar != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[229])) = int32(int64(aq) | int64(ar))
	O = ap
y:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[235]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	m.StepsLeft = e
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b+v))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != af {
		j = v
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[232])) = v
	m.StepsLeft = e
	return
e:
	if w == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = an << 2
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[233])))
	if d != a1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[233]))) = h
	if h != 0 {
		goto i
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[234]))
	*(*int32)(unsafe.Add(a, _consts[234])) = a3 & base.I32_rotl(int32(-2), an)
	goto b
A:
	h = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q & -2
	*(*int32)(unsafe.Add(a, uint32(b+f))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 1
	j = f
	goto h
o:
	af = *(*int32)(unsafe.Add(a, _consts[228]))
	if d == af {
		aX = 0
		*(*int32)(unsafe.Add(a, _consts[228])) = b
		aY = *(*int32)(unsafe.Add(a, _consts[232]))
		B = aY + f
		*(*int32)(unsafe.Add(a, _consts[232])) = B
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = B | 1
		*(*int32)(unsafe.Add(a, uint32(b+B))) = B
		m.StepsLeft = e
		return
	}
	v = q&-8 + f
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(q) {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != I {
		goto C
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[229]))
	*(*int32)(unsafe.Add(a, _consts[229])) = a0 & base.I32_rotl(int32(-2), int32(uint32(q)>>3))
	goto b
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n == d {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	h = n
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	goto b
D:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ah == 0 {
		goto E
	}
	aj = ah
	ak = d + 20
F:
	x = aj
	y = ak
	o = x
	J = y
j:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if al != 0 {
		x = al
		y = o + 20
		o = x
		J = y
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if am != 0 {
		x = am
		y = o + 16
		o = x
		J = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	h = o
	goto e
E:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ai == 0 {
		goto A
	}
	aj = ai
	ak = d + 16
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = h
G:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = h
	goto b
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a4 != d {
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
		r = 31
		goto J
	}
	as = base.I32_clz(int32(uint32(j) >> 8))
	at = 1
	r = int32(uint32(j)>>(uint(38-as)%32))&at | as<<(uint(at)%32) ^ 62
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	P = r << 2
	au = *(*int32)(unsafe.Add(a, _consts[234]))
	av = int32(1) << (uint(r) % 32)
	if au&av != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[233]))) = b
	*(*int32)(unsafe.Add(a, _consts[234])) = int32(int64(au) | int64(av))
	az = 8
	aA = 24
	aB = P + 28037452
L:
	aD = az
	aE = aA
	aF = b
	aG = b
	aH = aB
M:
	*(*int32)(unsafe.Add(a, uint32(b+aE))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(b+aD))) = aF
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[236]))
	aI = -1
	aJ = a9 + aI
	if aJ != 0 {
		goto N
	}
	aK = aI
O:
	*(*int32)(unsafe.Add(a, _consts[236])) = aK
	goto c
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[235])))
	O = a5
	goto y
P:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	aD = 24
	aE = 8
	aF = 0
	aG = p
	aH = aC
	goto M
K:
	if r == 31 {
		goto Q
	}
	aw = 25 - int32(uint32(r)>>1)
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[233])))
	Q = j << (uint(aw) % 32)
	p = a6
S:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a7&-8 == j {
		goto P
	}
	ax = p + int32(uint32(Q)>>29)&4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if ay != 0 {
		Q = Q << 1
		p = ay
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ax+16))) = b
	az = 8
	aA = 24
	aB = p
	goto L
Q:
	aw = 0
	goto R
N:
	aK = aJ
	goto O
}
