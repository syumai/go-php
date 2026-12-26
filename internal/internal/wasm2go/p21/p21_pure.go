//go:build !arm64 && !amd64

package p21

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p15"
	"unsafe"
)

func Fn205(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, f, q, F, h, r, G, c, d, H, I, J, s, i, K, L int32
	var N, j, t, O, P, Q, R, u, S, v, T, U, V, W, X, w int32
	var Y, e, x, y, z, k, Z, aa, l, ab, A, ac, ad, n, ae, af int32
	var ag, o, B, ah, C, ai, D, aj, ak, al, p, E, am int32
	_, _ = N, P
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = g
	q = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto g
	}
	c = f
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn206(m, d+128, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if I != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if J&1 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if K != 166 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if L == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+56)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+60))
	A = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	if A&65280 != 0 {
		goto j
	}
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i)+27)))
	if ad == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+92))
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = af + ag
	B = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if B&65280 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
b:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = C
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D == C {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak&-1008 != 0 {
		p = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	p = c
c:
	m.StepsLeft = b
	return p
m:
	E = *(*int32)(unsafe.Add(a, uint32(f)+136))
	am = *(*int32)(unsafe.Add(a, uint32(E)+48))
	f = E
	q = am
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if F == 1 {
		goto m
	}
	h = l0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+128))
	G = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if G != 0 {
		h = r
		goto n
	}
	c = h
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	N = 12716208
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l0 == c {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = l0 + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = j
p:
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	P = Fn506(m, O, 8558048, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	if R&1 != 0 {
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = u
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == u {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn207(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if X == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if w == 0 {
		goto s
	}
	k = w
t:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if Z == 0 {
		goto e
	}
	p = k
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = j
	goto p
q:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
r:
	m.StepsLeft = b
	return l0
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	e = Y
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if x != 0 {
		e = x
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if y != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = e
	k = e
	goto t
v:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = z
	goto w
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
}
func Fn207(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, X, aY, h, Y, Z, aa, A, aZ, a0, a1, s, a2, B, c, e int32
	var i, f, a3, ab, a4, ac, a5, a6, a7, a8, ad, a9, ba, bb, bc, bd int32
	var be, ae, bf, af, bg, t, ag, bh, bi, bj, ah, ai, d, n, aj, C int32
	var bk, D, E, F, ak, al, bl, bm, G, H, am, bn, an, bo, bp, ao int32
	var I, J, u, ap, aq, bq, br, q, K, bs, ar, bt, L, bu, r, bv int32
	var bw, bx, v, w, as, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, x int32
	var bI, bJ, bK, N, bL, at, bM, au, bN, bO, av, bP, bQ, bR, bS, bT int32
	var aw, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var O, b9, ca, cb, o, ax, cc, cd, ce, cf, P, ay, cg, Q, az, ch int32
	var ci, cj, aA, p, R, aB, aC, aD, S, aE, aF, aG, ck, cl, g, T int32
	var cm, cn, co, aH, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, y, cD, aI, cE, aJ, cF, aK, cG, cH, cI, aL, cJ, j, aM int32
	var aN, aO, U, cK, cL, cM, cN, aP, cO, k, aQ, aR, aS, V, cP, cQ int32
	var cR, z, cS, cT, cU, cV, aT, cW, l, aU, aV, aW, W, cX, cY, cZ int32
	var c0, c1 int32
	_, _, _, _, _, _, _, _ = be, bg, cl, cq, cs, cw, cy, cS
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aX == 0 {
		s = l0
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if X == 0 {
		goto q
	}
	A = X
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if aZ != 0 {
		s = A
		goto i
	}
	m.StepsLeft = b - 1
	a0 = Fn205(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	s = a0
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if a2 == 0 {
		goto e
	}
	B = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = B
	f = l0
	c = e
	i = f
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if a3&1 != 0 {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+196)))
	if ac&8 != 0 {
		goto t
	}
u:
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a7 != 0 {
		goto v
	}
w:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	bd = bc & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(bd)
	be = 12716216
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	af = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = af
	bg = 12716208
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bf
	ag = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bh = base.B2i32(l0 != c)
	if bh == af {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = l0 + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = t
y:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	bj = bi | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(bj)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if ah != 0 {
		goto z
	}
A:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bS != 0 {
		goto B
	}
C:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bU + 28
	bV = *(*int32)(unsafe.Add(a, _consts[5]))
	if bV != -1 {
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bX = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[bX].(func(*base.Module, int32))(m, bW)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
k:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	o = cb
E:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	cd = cc & 238
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(cd)
	if o == ax {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ce == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = cf
	ay = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)+28))
	Q = ay + cg + 3
	az = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if az != 0 {
		P = az
		ay = Q
		goto F
	}
	m.StepsLeft = b - 1
	ch = Fn4978(m, Q<<4)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aA = 0
	p = cj
	R = Q
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)+28))
	aC = 4
	aD = ch + (R-aB)<<(uint(aC)%32)
	S = aD - 48
	aE = aB + 3
	aF = aE << (uint(aC) % 32)
	if aF != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(aD-16))) = aA
	aG = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(p)+26)))
	if ck&4 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = p
f:
	if aG != 0 {
		aA = S
		p = aG
		R = R - aE
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = S
l:
	*(*int32)(unsafe.Add(a, _consts[4])) = ae
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	if cB == 0 {
		goto c
	}
	if l0 != c {
		goto K
	}
	m.StepsLeft = b - 1
	Fn198(m, c, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if y == 0 {
		goto L
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aI == 0 {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cE == 1 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+24)))
	if cF == 149 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aJ
	*(*int32)(unsafe.Add(a, uint32(y))) = 12716576
c:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aK == 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aK)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+24)))
	if cH != 166 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if cI == 0 {
		e = l0
		f = c
		c = e
		i = f
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aL == 0 {
		goto M
	}
	U = aL
N:
	cK = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if cK != 0 {
		e = U
		f = c
		c = e
		i = f
		goto b
	}
	m.StepsLeft = b - 1
	cL = Fn205(m, l0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	e = cL
	f = c
	c = e
	i = f
	goto b
q:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	h = aY
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if Y != 0 {
		h = Y
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+140))
	if Z != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = h
	A = h
	goto r
P:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+140)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = aa
	goto Q
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
R:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	c1 = c0 & 239
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(c1)
	goto e
n:
	goto R
S:
	m.StepsLeft = b - 1
	cY = Fn205(m, l0)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	B = cY
	goto j
s:
	ab = 0
	m.StepsLeft = b - 1
	Fn4470(m, ab, 8464858, ab)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
t:
	a5 = ac & 247
	*(*uint8)(unsafe.Add(a, uint32(i)+196)) = uint8(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if a6 != 0 {
		goto e
	}
	goto u
v:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	ad = 16
	a9 = a8 | ad
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(a9)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	bb = ba | ad
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(bb)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = t
	goto y
D:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn144(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32))(m, b6)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if O == 0 {
		o = 0
		goto E
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[9]))
	if O != b9 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn146(m, O, c+56)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto k
g:
	*(*int32)(unsafe.Add(a, _consts[4])) = ae
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	b1 = b0 & 239
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(b1)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	b3 = b2 & 238
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(b3)
	m.StepsLeft = b
	return
T:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bZ
	goto g
z:
	ai = c + 112
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == 7 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = as + 1
	if as != 0 {
		goto V
	}
W:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	m.StepsLeft = b - 1
	bE = m.T0[bD].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == -1 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	m.StepsLeft = b - 1
	x = m.T0[bH].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if bJ|base.B2i32(x == 0) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+56)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	at = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = N
	if at&65280 != 0 {
		goto X
	}
Y:
	au = c + 72
	m.StepsLeft = b - 1
	Fn4647(m, au)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+64))
	av = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if av == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32))(m, d, au)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if bQ == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
d:
	m.StepsLeft = b - 1
	Fn4647(m, ai)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	goto A
U:
	n = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aj) < uint32(n) {
		goto Z
	}
	C = aj
aa:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bk&4 != 0 {
		goto ab
	}
	ao = 24
	I = n
	J = n*ao - ao
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == C {
		goto d
	}
	u = I + 1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = J + 24
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+J+32))))
	if bq == 0 {
		I = u
		J = aq
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+56)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	q = aq + ap
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = K
	if ar&65280 != 0 {
		goto ad
	}
ae:
	L = c + 72
	m.StepsLeft = b - 1
	Fn4647(m, L)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if r != 0 {
		goto af
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	v = u
	w = 4
h:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	goto g
Z:
	C = n
	goto aa
ab:
	D = n
	E = n<<4 - 16
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == C {
		goto d
	}
	F = D + 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = E + 16
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ak+E+24))))
	if bl == 0 {
		D = F
		E = al
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+56)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	G = al + ak
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	am = 4
	bn = *(*int32)(unsafe.Add(a, uint32(G+am)))
	an = *(*int32)(unsafe.Add(a, uint32(G+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H
	if an&65280 != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	Fn4647(m, c+72)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = F - 1
	v = F
	w = am
	goto h
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bo + 1
	goto ai
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bt + 1
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(L))) = r
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bv&64 != 0 {
		v = u
		w = 6
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bw + 1
	v = u
	w = 262
	goto h
V:
	by = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+16))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	if bB != 0 {
		goto d
	}
	goto W
X:
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bM + 1
	goto Y
B:
	m.StepsLeft = b - 1
	Fn197(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto C
H:
	base.MemoryCopy(m, S, p, aF)
	goto I
J:
	cl = 12716200
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, _consts[7])) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, _consts[11])) = cn
	*(*int32)(unsafe.Add(a, _consts[10])) = T
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = co - g
	if aH == 16384 {
		goto aj
	}
	cu = *(*int32)(unsafe.Add(a, _consts[12]))
	if 31 < uint32(cu) {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, _consts[13]))
	if aH == cv {
		cw = 12717308
		cx = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = cx
		*(*int32)(unsafe.Add(a, _consts[14])) = g
		cy = 12717312
		cz = *(*int32)(unsafe.Add(a, _consts[12]))
		*(*int32)(unsafe.Add(a, _consts[12])) = cz + 1
		goto f
	}
o:
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto f
aj:
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
	if 31 < uint32(cp) {
		goto o
	}
	cq = 12717316
	cr = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cr
	*(*int32)(unsafe.Add(a, _consts[16])) = g
	cs = 12717320
	ct = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = ct + 1
	goto f
m:
	if l0 == c {
		goto n
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if cU == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if cV == 0 {
		e = l0
		f = l0
		c = e
		i = f
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aT == 0 {
		goto ak
	}
	W = aT
al:
	cX = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if cX != 0 {
		e = W
		f = l0
		c = e
		i = f
		goto b
	}
	goto S
K:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if cN == 0 {
		z = l0
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aP == 0 {
		goto am
	}
	V = aP
an:
	cP = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if cP != 0 {
		z = V
		goto p
	}
	m.StepsLeft = b - 1
	cQ = Fn205(m, l0)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	z = cQ
p:
	m.StepsLeft = b - 1
	cS = Fn208(m, z, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	B = z
	goto j
L:
	m.StepsLeft = b - 1
	Fn500(m, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto c
M:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	j = cJ
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if aM != 0 {
		j = aM
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)+140))
	if aN != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = j
	U = j
	goto N
ap:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+140)) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = aO
	goto aq
am:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	k = cO
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if aQ != 0 {
		k = aQ
		goto ar
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)+140))
	if aR != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = k
	V = k
	goto an
as:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+140)) = aS
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = aS
	goto at
ak:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	l = cW
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if aU != 0 {
		l = aU
		goto au
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+140))
	if aV != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = l
	W = l
	goto al
av:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(aV)+140)) = aW
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = aW
	goto aw
}
func Fn329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a8, b, u, g, L, V, ao, a9, ap, W, X, h, ba, aq, ar int32
	var as, at, au, bb, Y, i, N, bc, Z, bd, be, bf, av, bg, bh, v int32
	var bi, bj, aw, bk, l, aa, p, ax, ay, bl, bm, az, O, P, aA, aB int32
	var q, ab, w, aC, aD, bn, j, ac, aE, n, x, bo, Q, ad, bp, bq int32
	var br, aF, bs, bt, y, bu, bv, aG, bw, R, z, k, bx, by, bz, aH int32
	var aI, aJ, aK, e, r, ae, o, S, bA, aL, aM, bB, bC, T, af, bD int32
	var bE, bF, aN, bG, bH, A, bI, bJ, aO, bK, aP, aQ, bL, bM, ag, bN int32
	var bO, bP, ah, bQ, bR, bS, ai, bT, bU, bV, aR, bW, bX, bY, bZ, B int32
	var b0, b1, aS, b2, C, b3, b4, aT, b5, aU, D, b6, b7, aV, b8, s int32
	var aW, U, E, t, aX, b9, ca, aj, cb, cc, cd, aY, ce, cf, F, cg int32
	var ch, aZ, ci, G, cj, ck, a0, cl, a1, H, cm, cn, a2, co, cp, cq int32
	var ak, cr, cs, ct, al, cu, cv, cw, am, cx, cy, cz, a3, cA, cB, cC int32
	var cD, I, cE, cF, a4, cG, J, cH, cI, a5, cJ, a6, K, cK, cL, a7 int32
	var cM, d int32
	var an int64
	f = 0
	a8 = m.G0
	b = a8 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	g = l0 + 16
	L = f
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = l0 + L
	ao = V + 16
	if uint32(u+g) <= uint32(ao) {
		goto k
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = a9 - 9
	if base.B2i32(23 < uint32(ap))|base.B2i32(int32(1)<<(uint(ap)%32)&8388639 == 0) != 0 {
		goto k
	}
	L = L + 1
	goto D
E:
	W = V + 16
	X = u - L
	h = l0 + u + 15
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h+1) <= uint32(W) {
		goto l
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aq = ba - 9
	if base.B2i32(23 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&8388639 == 0) != 0 {
		goto l
	}
	ar = 1
	X = X - ar
	h = h - ar
	goto F
k:
	goto E
G:
	if X == 0 {
		goto m
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch as - 43 {
	case 0:
		at = f
		goto n
	default:
		Y = as
		i = W
		N = f
	case 2:
		goto H
	}
I:
	if 10 <= uint32((Y-48)&255) {
		goto J
	}
	l = h + 1
	if Y&255 != 48 {
		goto o
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if uint32((aa-48)&255) < 10 {
		goto o
	}
	if l == i+1 {
		goto m
	}
	p = aa & 255
	switch p - 71 {
	case 0, 4, 6:
		R = f
		z = i
		goto c
	case 1, 2, 3, 5, 7:
		goto p
	case 8:
		goto q
	default:
	}
	switch p - 103 {
	case 0, 4, 6:
		R = f
		z = i
		goto c
	case 1, 2, 3, 5, 7:
		goto p
	case 8:
		goto q
	default:
	}
	if p == 66 {
		goto r
	}
	ax = 16
	if p == 88 {
		O = ax
		P = 0
		goto d
	}
	if p == 98 {
		goto r
	}
	if p == 120 {
		O = ax
		P = 0
		goto d
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ay = 0
	m.StepsLeft = c - 1
	bl = Fn4447(m, ay, 8391367, b - -64)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bl
	d = ay
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return d
l:
	goto G
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = f
	goto b
n:
	au = V + 17
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	Y = bb
	i = au
	N = at
	goto I
H:
	at = 1
	goto n
J:
	m.StepsLeft = c - 1
	Fn5012(m, b+128, g, u)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Z != 0 {
		goto K
	}
	av = 0
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	m.StepsLeft = c - 1
	bg = Fn4447(m, 0, 8391270, b+96)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bg
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		d = f
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bi&64 != 0 {
		d = f
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = bj - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		d = f
		goto b
	}
	m.StepsLeft = c - 1
	Fn4930(m, v)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk == 0 {
		d = f
		goto b
	}
a:
	m.StepsLeft = c
	return 0
K:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+bd)+16)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	av = bf
	goto L
c:
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	m.StepsLeft = c - 1
	k = Fn10579(m, z, b+140, R)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[17]))
	if by == 68 {
		goto s
	}
	if l1 != 0 {
		goto M
	}
	aJ = 0
	if base.B2i32(k == -2147483648)&N != 0 {
		goto N
	}
	if k < 0 {
		goto s
	}
	if N != 0 {
		goto O
	}
	aK = k
P:
	e = aK
	r = aJ
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z != ae {
		goto Q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5012(m, b+128, g, bB)
	a = m.M
	c = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	T = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if af != 0 {
		goto R
	}
	aN = 0
S:
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	m.StepsLeft = c - 1
	bG = Fn4447(m, 0, 8391270, b)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bG
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A == 0 {
		d = T
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if bI&64 != 0 {
		d = T
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	aO = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		d = T
		goto b
	}
	m.StepsLeft = c - 1
	Fn4930(m, A)
	a = m.M
	c = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = T
	goto b
o:
	R = f
	z = i
	goto c
d:
	aA = 2
	aB = i + aA
	if l == aB {
		goto h
	}
	q = aA
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = q + i
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if uint32(l) <= uint32(ab) {
		goto U
	}
	aC = w - 9
	if base.B2i32(23 < uint32(aC))|base.B2i32(int32(1)<<(uint(aC)%32)&8388639 == 0) != 0 {
		goto V
	}
	q = q + 1
	goto T
r:
	az = 2
	O = az
	P = az
	goto d
q:
	O = 8
	P = 2
	goto d
h:
	m.StepsLeft = c - 1
	Fn5012(m, b+128, g, u)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Q = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ad != 0 {
		goto W
	}
	aF = 0
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	m.StepsLeft = c - 1
	bs = Fn4447(m, 0, 8391169, b+80)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bs
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		d = Q
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bu&64 != 0 {
		d = Q
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	aG = bv - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		d = Q
		goto b
	}
	m.StepsLeft = c - 1
	Fn4930(m, y)
	a = m.M
	c = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	d = Q
	goto b
i:
	if ac != 48 {
		x = j
		goto f
	}
	aE = j + i
	if l == aE+1 {
		x = j
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if uint32((n-48)&255) < 10 {
		x = j
		goto f
	}
	if n != 66 {
		goto Y
	}
Z:
	x = j + P
f:
	if x == 2 {
		R = O
		z = aB
		goto c
	}
	goto h
t:
	aD = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ab+aD))))
	j = q + aD
	ac = bn
	goto i
V:
	switch w - 43 {
	case 0, 2:
		goto t
	default:
		j = q
		ac = w
		goto i
	}
aa:
	switch w - 43 {
	case 0, 2:
		goto t
	default:
		j = q
		ac = w
		goto i
	}
U:
	goto aa
Y:
	if base.B2i32(n == 79)|base.B2i32(n == 88)|(base.B2i32(n == 120)|base.B2i32(n == 111)) != 0 {
		goto h
	}
	if n != 98 {
		x = j
		goto f
	}
	goto Z
W:
	bp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+bp)+16)) = uint8(bq)
	br = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aF = br
	goto X
s:
	e = k
	r = 1
	goto e
M:
	if N == 0 {
		goto ab
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aH = base.B2i32(k != 1) | base.B2i32(l != bz)
	if aH != 0 {
		goto ac
	}
	aI = -1
ad:
	e = aI
	r = aH
	goto e
ab:
	e = k
	r = 0
	goto e
ac:
	aI = k
	goto ad
N:
	e = -2147483648
	r = aJ
	goto e
O:
	aK = 0 - k
	goto P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	if o != l {
		goto ae
	}
	t = e
	aX = r
af:
	if aX == 0 {
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5012(m, b+128, g, b9)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aj != 0 {
		goto ah
	}
	aY = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	m.StepsLeft = c - 1
	ce = Fn4447(m, 0, 8390895, b+16)
	a = m.M
	c = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ce
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G != 0 {
		goto al
	}
am:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == a1 {
		d = t
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if cm&64 != 0 {
		d = t
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(H)))
	a2 = cn - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		d = t
		goto b
	}
	m.StepsLeft = c - 1
	Fn4930(m, H)
	a = m.M
	c = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d = t
	goto b
Q:
	o = ae
	S = ae - l0 - 16
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l) <= uint32(o) {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aL = bA - 9
	if base.B2i32(23 < uint32(aL))|base.B2i32(int32(1)<<(uint(aL)%32)&8388639 == 0) != 0 {
		goto u
	}
	aM = 1
	o = o + aM
	S = S + aM
	goto an
R:
	bD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(af+bD)+16)) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aN = bF
	goto S
ag:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = t
	goto b
ao:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5012(m, b+128, g, cp)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ak != 0 {
		goto ap
	}
aq:
	m.StepsLeft = c - 1
	Fn5012(m, b+120, g, S)
	a = m.M
	c = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al != 0 {
		goto ar
	}
as:
	m.StepsLeft = c - 1
	Fn5012(m, b+112, h, 1)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		goto at
	}
	a3 = 0
au:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	m.StepsLeft = c - 1
	cC = Fn4447(m, 0, 8390992, b+48)
	a = m.M
	c = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cC
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if J != 0 {
		goto ax
	}
ay:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == a6 {
		d = E
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if cK&64 != 0 {
		d = E
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		d = E
		goto b
	}
	m.StepsLeft = c - 1
	Fn4930(m, K)
	a = m.M
	c = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	d = E
	goto b
ae:
	aP = 1073741824
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch aQ - 71 {
	case 0:
		s = aP
		goto g
	case 1, 2, 3, 5:
		goto az
	case 4:
		goto v
	case 6:
		goto w
	default:
	}
	switch aQ - 103 {
	case 0:
		s = aP
		goto g
	default:
	case 4:
		goto v
	case 6:
		goto w
	}
az:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5012(m, b+128, g, bL)
	a = m.M
	c = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ag != 0 {
		goto aA
	}
aB:
	m.StepsLeft = c - 1
	Fn5012(m, b+120, g, S)
	a = m.M
	c = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah != 0 {
		goto aC
	}
aD:
	m.StepsLeft = c - 1
	Fn5012(m, b+112, h, 1)
	a = m.M
	c = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai != 0 {
		goto aE
	}
	aR = 0
aF:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	bX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	m.StepsLeft = c - 1
	bY = Fn4447(m, 0, 8391069, b+32)
	a = m.M
	c = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bY
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C != 0 {
		goto aI
	}
aJ:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == aU {
		d = e
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if b6&64 != 0 {
		d = e
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	aV = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		d = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn4930(m, D)
	a = m.M
	c = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	d = e
	goto b
g:
	if r != 0 {
		U = 1
		goto j
	}
	if l1 == 0 {
		goto aK
	}
	U = base.B2i32(uint32(int32(base.Ui32(int32(-1))>>(uint(base.I32_ctz(s))%32))) < uint32(e))
j:
	E = s * e
	if o != h {
		goto ao
	}
	t = E
	aX = U
	goto af
w:
	s = 1048576
	goto g
v:
	s = 1024
	goto g
aA:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+bN)+16)) = uint8(bO)
	goto aB
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+bQ)+16)) = uint8(bR)
	goto aD
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+bT)+16)) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aR = bV
	goto aF
aG:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if b0&64 != 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	aS = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn4930(m, B)
	a = m.M
	c = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto aH
aI:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if b3&64 != 0 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	aT = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto y
	}
	m.StepsLeft = c - 1
	Fn4930(m, C)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto aJ
aK:
	aW = base.I32_ctz(s)
	if 0 < e {
		U = base.B2i32(uint32(int32(base.Ui32(int32(2147483647))>>(uint(aW)%32))) < uint32(e))
		goto j
	}
	U = base.B2i32(e < 0-int32(base.Ui32(int32(-2147483648))>>(uint(aW)%32)))
	goto j
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+cb)+16)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aY = cd
	goto ai
aj:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cg&64 != 0 {
		goto z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	aZ = ch - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn4930(m, F)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto ak
al:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cj&64 != 0 {
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	a0 = ck - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto A
	}
	m.StepsLeft = c - 1
	Fn4930(m, G)
	a = m.M
	c = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto am
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+cr)+16)) = uint8(cs)
	goto aq
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(al)+12))
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(al+cu)+16)) = uint8(cv)
	goto as
at:
	cx = *(*int32)(unsafe.Add(a, uint32(am)+12))
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(am+cx)+16)) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a3 = cz
	goto au
av:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if cE&64 != 0 {
		goto B
	}
	cF = *(*int32)(unsafe.Add(a, uint32(I)))
	a4 = cF - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	if a4 != 0 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn4930(m, I)
	a = m.M
	c = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto aw
ax:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if cH&64 != 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	a5 = cI - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn4930(m, J)
	a = m.M
	c = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ay
}
func Fn1620(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cz, d, a4, cA, L, cB, cC, a5, a6, cD, a7, cE, o, N, O int32
	var cF, cG, a8, a9, cH, ba, cI, w, f, P, cJ, cK, bb, cL, cM, cN int32
	var p, Q, cO, cP, bc, bd, cQ, cR, be, bf, bg, bh, bi, av, aw, ax int32
	var ay, cS, cT, R, cU, cV, bj, S, i, T, bk, bl, bm, bn, j, bo int32
	var bp, bq, az, aA, U, aB, cW, br, V, aC, cX, bs, cY, bt, W, aD int32
	var cZ, bu, c0, bv, X, c1, c2, bw, c3, c4, c5, c6, bx, aE, x, v int32
	var c7, by, y, c8, bz, bA, Y, aF, c9, bB, da, bC, db, bD, dc, dd int32
	var bE, de, df, z, bF, dg, dh, di, dj, aG, k, l, n, Z, q, bG int32
	var aH, dk, dl, dm, bH, bI, r, bJ, bK, dn, do, bL, dp, A, g, aI int32
	var aa, dq, ab, aJ, dr, bM, ds, ac, aK, dt, bN, du, ad, ae, dv, dw int32
	var dx, dy, G, aL, bO, bP, bQ, bR, bS, aM, af, bT, bU, bV, bW, aN int32
	var aO, aP, c, aQ, ag, dz, aR, ah, dA, bX, dB, aS, ai, dC, bY, dD int32
	var aj, ak, dE, dF, dG, dH, bZ, dI, aT, dJ, H, aU, al, b0, b1, b2 int32
	var aV, s, am, aW, an, dK, aX, ao, dL, b3, dM, aY, ap, dN, b4, dO int32
	var aq, ar, dP, dQ, b5, dR, B, I, dS, b6, t, dT, b7, b8, b9, ca int32
	var cb, dU, cc, dV, as, dW, dX, cd, dY, dZ, ce, C, d0, cf, cg, ch int32
	var ci, cj, d1, ck, d2, aZ, D, d3, cl, cm, cn, d4, co, e, u, d5 int32
	var d6, cp, a0, a1, d7, at, cq, J, d8, a2, a3, cr, cs, E, au, d9 int32
	var ea, ct, F, eb, ec, ed, ee, ef, eg, K, eh, cu, ei, ej, ek, el int32
	var em, cv, en, cw, cx, cy int32
	_, _, _ = ec, ee, ej
	h = 0
	cz = m.G0
	d = cz - 32
	m.G0 = d
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(a4-5) <= 4294967293 {
		goto G
	}
	L = l0 + 48
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch cB - 6 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	a5 = 1
	m.StepsLeft = b - 1
	a6 = Fn689(m, L, a5)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if a6 == 0 {
		be = L
		bf = a5
		goto k
	}
	a7 = a6
J:
	o = a7
	N = 0
K:
	O = l0 - -64
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch cF - 6 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	a8 = 2
	m.StepsLeft = b - 1
	a9 = Fn689(m, O, a8)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if a9 == 0 {
		be = O
		bf = a8
		goto k
	}
	ba = a9
N:
	w = ba
	f = 0
O:
	P = l0 + 80
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch cJ - 4 {
	case 0:
		goto P
	default:
	case 3:
		goto Q
	}
	bb = 3
	m.StepsLeft = b - 1
	cL = Fn696(m, P, d+24, bb)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto l
	}
	bg = P
	bh = bb
	bi = 8
R:
	av = 9
	aw = bg
	ax = bi
	ay = bh
m:
	m.StepsLeft = b - 1
	Fn672(m, av, ay, 0, ax, aw)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	dg = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = dg
	di = *(*int32)(unsafe.Add(a, uint32(N)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aG = 0
	k = aG
	l = aG
	n = aG
	Z = h
	q = dj
	bG = h
	aH = di
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 0 {
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if dk&4 != 0 {
		goto T
	}
	dl = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bH = Z
	bI = dm
	r = dl
	bJ = q + 24
U:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bK != 0 {
		goto V
	}
	cw = k
	cx = l
	cy = n
W:
	k = cw
	l = cx
	n = cy
	Z = bH
	q = bJ
	bG = r
	aH = aH - 1
	goto S
o:
	m.StepsLeft = b - 1
	Fn678(m, 3, 8525790, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto d
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	by = c7 + (aE - U)
	m.StepsLeft = b - 1
	y = Fn4981(m, 1, by, 24)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	bz = 16
	bA = o + bz
	Y = y + bz
	if j != 0 {
		goto X
	}
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aF != 0 {
		goto Z
	}
	bB = h
aa:
	da = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bC = da - (j + U)
	if bC != 0 {
		goto ab
	}
ac:
	db = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+db))) = uint8(bD)
	if v == bD {
		goto g
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dc&64 != 0 {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	bE = dd - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto d
p:
	aE = i
	x = bx
	v = 0
	goto f
ad:
	m.StepsLeft = b - 1
	Fn678(m, 4, 8525790, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto d
q:
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if T < 0 {
		goto ae
	}
	if uint32(T) < uint32(i) {
		goto af
	}
	bn = i
ag:
	j = bn
ah:
	bo = S - j + i
	bp = 0
	if bp < bo {
		goto ai
	}
	bq = bp
aj:
	if S < 0 {
		goto ak
	}
	az = S
al:
	if uint32(az) < uint32(i) {
		goto am
	}
	aA = i
an:
	if i < aA+j {
		goto ao
	}
	U = aA
ap:
	if f == 0 {
		bx = w
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if cW&4 != 0 {
		goto aq
	}
	bt = 0
	W = bt
	aD = bt
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == aB {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bu = cZ + aD
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+8))))
	if c0 != 0 {
		bv = W
		X = bu
		goto r
	}
	W = W + 1
	aD = aD + 24
	goto ar
as:
	if R != 0 {
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if R != 0 {
		goto at
	}
	bj = cV
au:
	S = bj
	goto q
av:
	if p != 0 {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	S = cU
	goto q
s:
	if o == 0 {
		z = R
		bF = h
		goto n
	}
	if p == 0 {
		goto as
	}
	goto o
aw:
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = cT
	goto s
t:
	if o != 0 {
		goto av
	}
	z = h
	bF = 1
	goto n
G:
	m.StepsLeft = b - 1
	Fn671(m, 3, 4)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA == 0 {
		av = 1
		aw = h
		ax = h
		ay = h
		goto m
	}
a:
	m.StepsLeft = b
	return
k:
	bg = be
	bh = bf
	bi = 26
	goto R
I:
	cE = *(*int32)(unsafe.Add(a, uint32(L)))
	o = h
	N = cE
	goto K
H:
	cC = *(*int32)(unsafe.Add(a, uint32(L)))
	a7 = cC
	goto J
M:
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	w = h
	f = cI
	goto O
L:
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	ba = cG
	goto N
u:
	if a4 == 3 {
		goto t
	}
	Q = l0 + 96
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch cO - 1 {
	case 0:
		goto t
	default:
	case 3:
		goto ax
	case 6:
		goto aw
	}
	bc = 9
	bd = 4
	m.StepsLeft = b - 1
	cQ = Fn696(m, Q, d+20, bd)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		av = bc
		aw = Q
		ax = bc
		ay = bd
		goto m
	}
ay:
	R = 0
	goto s
l:
	p = 0
	goto u
P:
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cN
	goto l
Q:
	cK = *(*int32)(unsafe.Add(a, uint32(P)))
	p = cK
	goto u
ax:
	cP = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cP
	goto ay
at:
	bj = 0
	goto au
ae:
	bk = T + i
	bl = 0
	if bl < bk {
		goto az
	}
	bm = bl
aA:
	j = bm
	goto ah
az:
	bm = bk
	goto aA
af:
	bn = T
	goto ag
ai:
	bq = bo
	goto aj
ak:
	az = bq
	goto al
am:
	aA = az
	goto an
ao:
	U = i - j
	goto ap
h:
	c5 = *(*int32)(unsafe.Add(a, _consts[18]))
	aE = i
	x = c5
	v = 0
	goto f
r:
	if uint32(aB) <= uint32(bv) {
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if c1 == 6 {
		goto aB
	}
	m.StepsLeft = b - 1
	bw = Fn4671(m, X)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aE = c4
	x = bw
	v = bw
	goto f
aq:
	br = 0
	V = br
	aC = br
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == aB {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bs = cX + aC
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bs+8))))
	if cY != 0 {
		bv = V
		X = bs
		goto r
	}
	V = V + 1
	aC = aC + 16
	goto aC
aB:
	c2 = *(*int32)(unsafe.Add(a, uint32(X)))
	bx = c2
	goto p
X:
	base.MemoryCopy(m, Y, bA, j)
	goto Y
Z:
	if aF != 0 {
		goto aD
	}
aE:
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bB = c9
	goto aa
aD:
	base.MemoryCopy(m, j+Y, x+16, aF)
	goto aE
ab:
	base.MemoryCopy(m, j+Y+bB, bA+j+U, bC)
	goto ac
T:
	bH = Z + 1
	bI = Z
	r = bG
	bJ = q + 16
	goto U
V:
	dn = *(*int32)(unsafe.Add(a, _consts[19]))
	if dn != 0 {
		goto d
	}
	if bK == 6 {
		goto aF
	}
	m.StepsLeft = b - 1
	bL = Fn4671(m, q)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	A = bL
	g = bL
aG:
	if p != 0 {
		goto aH
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if af < 0 {
		goto aI
	}
	if af < aM {
		goto aJ
	}
	bW = aM
aK:
	aN = k
	aO = bW
v:
	aP = aN
	c = aO
w:
	if z != 0 {
		goto aL
	}
	if bF != 0 {
		aT = l
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	H = dI
	aU = l
x:
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b0 = al + (H - c)
	b1 = 0
	if b1 < b0 {
		goto aM
	}
	b2 = b1
aN:
	if H < 0 {
		goto aO
	}
	aV = H
aP:
	if uint32(al) < uint32(aV+c) {
		goto aQ
	}
	s = aV
aR:
	am = al - s
	if f != 0 {
		goto aS
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ce = dZ + am
	m.StepsLeft = b - 1
	C = Fn4981(m, 1, ce, 24)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	cf = 16
	cg = g + cf
	ch = C + cf
	if c != 0 {
		goto aT
	}
aU:
	ci = ch + c
	cj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cj != 0 {
		goto aV
	}
aW:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ck = d1 - (c + s)
	if ck == 0 {
		e = C
		u = n
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	base.MemoryCopy(m, ci+d2, c+cg+s, ck)
	e = C
	u = n
b:
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d5)+16)) = uint8(d6)
	if r != 0 {
		goto aX
	}
	eg = m.G0
	K = eg - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eh&64 != 0 {
		goto aY
	}
	cu = 262
aZ:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cu
	ei = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ej = Fn4553(m, ei, bI, K)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	m.G0 = K + 16
y:
	if A == 0 {
		goto j
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if el&64 != 0 {
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(A)))
	cv = em - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = cv
	if cv != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, A)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
j:
	cw = aP
	cx = aU
	cy = u
	goto W
aF:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	A = 0
	g = do
	goto aG
z:
	aP = aa
	c = 0
	goto w
aH:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(aI) < uint32(k) {
		goto a0
	}
	aa = aI
a1:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if dq&4 != 0 {
		goto a2
	}
	ac = k
	aK = k * 24
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == aa {
		goto z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bN = dt + aK
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bN+8))))
	if du != 0 {
		ad = ac
		ae = bN
		goto A
	}
	ac = ac + 1
	aK = aK + 24
	goto a3
a0:
	aa = k
	goto a1
A:
	if uint32(aI) <= uint32(ad) {
		aN = ad
		aO = 0
		goto v
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if dv == 4 {
		goto a4
	}
	m.StepsLeft = b - 1
	dx = Fn4660(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	G = dx
a5:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G < 0 {
		goto a6
	}
	if G < aL {
		goto a7
	}
	bR = aL
a8:
	bS = bR
a9:
	aP = ad + 1
	c = bS
	goto w
a2:
	ab = k
	aJ = k << 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == aa {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bM = dr + aJ
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bM+8))))
	if ds != 0 {
		ad = ab
		ae = bM
		goto A
	}
	ab = ab + 1
	aJ = aJ + 16
	goto ba
a4:
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	G = dw
	goto a5
a6:
	bO = G + aL
	bP = 0
	if bP < bO {
		goto bb
	}
	bQ = bP
bc:
	bS = bQ
	goto a9
bb:
	bQ = bO
	goto bc
a7:
	bR = G
	goto a8
aI:
	bT = aM + af
	bU = 0
	if bU < bT {
		goto bd
	}
	bV = bU
be:
	aN = k
	aO = bV
	goto v
bd:
	bV = bT
	goto be
aJ:
	bW = af
	goto aK
i:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = dJ
	aU = aT
	goto x
B:
	aT = ag
	goto i
aL:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(aQ) < uint32(l) {
		goto bf
	}
	ag = aQ
bg:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if dz&4 != 0 {
		goto bh
	}
	aS = l * 24
	ai = l
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == ai {
		goto B
	}
	dC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bY = dC + aS
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bY+8))))
	if dD != 0 {
		aj = ai
		ak = bY
		goto C
	}
	aS = aS + 24
	ai = ai + 1
	goto bi
bf:
	ag = l
	goto bg
C:
	if uint32(aQ) <= uint32(aj) {
		aT = aj
		goto i
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if dE == 4 {
		goto bj
	}
	m.StepsLeft = b - 1
	dG = Fn4660(m, ak, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bZ = dG
bk:
	H = bZ
	aU = aj + 1
	goto x
bh:
	aR = l << 4
	ah = l
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == ah {
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bX = dA + aR
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bX+8))))
	if dB != 0 {
		aj = ah
		ak = bX
		goto C
	}
	aR = aR + 16
	ah = ah + 1
	goto bl
bj:
	dF = *(*int32)(unsafe.Add(a, uint32(ak)))
	bZ = dF
	goto bk
aM:
	b2 = b0
	goto aN
aO:
	aV = b2
	goto aP
aQ:
	s = al - c
	goto aR
D:
	m.StepsLeft = b - 1
	D = Fn4981(m, 1, am, 24)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	cl = 16
	cm = D + cl
	cn = g + cl
	if c != 0 {
		goto bm
	}
bn:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	co = d4 - (c + s)
	if co == 0 {
		e = D
		u = aZ
		goto b
	}
	base.MemoryCopy(m, c+cm, c+cn+s, co)
	e = D
	u = aZ
	goto b
E:
	aZ = an
	goto D
aS:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aW) < uint32(n) {
		goto bo
	}
	an = aW
bp:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if dK&4 != 0 {
		goto bq
	}
	aY = n * 24
	ap = n
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == ap {
		goto E
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b4 = dN + aY
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b4+8))))
	if dO != 0 {
		aq = b4
		ar = ap
		goto F
	}
	aY = aY + 24
	ap = ap + 1
	goto br
bo:
	an = n
	goto bp
F:
	if uint32(aW) <= uint32(ar) {
		aZ = ar
		goto D
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if dP == 6 {
		goto bs
	}
	m.StepsLeft = b - 1
	b5 = Fn4671(m, aq)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	B = b5
	I = b5
bt:
	dS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	b6 = dS + am
	m.StepsLeft = b - 1
	t = Fn4981(m, 1, b6, 24)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	b7 = 16
	b8 = g + b7
	b9 = t + b7
	if c != 0 {
		goto bu
	}
bv:
	ca = b9 + c
	cb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if cb != 0 {
		goto bw
	}
bx:
	dU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cc = dU - (c + s)
	if cc != 0 {
		goto by
	}
bz:
	as = ar + 1
	if B == 0 {
		e = t
		u = as
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dW&64 != 0 {
		e = t
		u = as
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	cd = dX - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd != 0 {
		e = t
		u = as
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, B)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	e = t
	u = as
	goto b
bq:
	aX = n << 4
	ao = n
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == ao {
		goto E
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b3 = dL + aX
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b3+8))))
	if dM != 0 {
		aq = b3
		ar = ao
		goto F
	}
	aX = aX + 16
	ao = ao + 1
	goto bA
bs:
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 0
	I = dQ
	goto bt
bu:
	base.MemoryCopy(m, b9, b8, c)
	goto bv
bw:
	base.MemoryCopy(m, ca, I+16, cb)
	goto bx
by:
	dV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	base.MemoryCopy(m, ca+dV, c+b8+s, cc)
	goto bz
aT:
	base.MemoryCopy(m, ch, cg, c)
	goto aU
aV:
	base.MemoryCopy(m, ci, w+16, cj)
	goto aW
bm:
	base.MemoryCopy(m, cm, cn, c)
	goto bn
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(r)+16)))
	if 57 < a0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if a0 <= 47 {
		goto bB
	}
bC:
	at = r + 16
	cq = d + 28
	J = 0
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a2 = base.B2i32(d8 == 45)
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(at+a2))))
	if base.B2i32(a3 == 48)&base.B2i32(2 <= uint32(a1)) != 0 {
		F = J
		goto c
	}
	cr = a1 - a2
	cs = 10
	if base.B2i32(cs < cr)|base.B2i32(cr == cs)&base.B2i32(51 <= a3) != 0 {
		F = J
		goto c
	}
	E = a3 - 48
	au = a2 + 1
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = E
	if a1 == au {
		goto bE
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(at+au))))
	ct = (ea - 48) & 255
	if 9 < uint32(ct) {
		F = J
		goto c
	}
	E = E*10 + ct
	au = au + 1
	goto bD
e:
	m.StepsLeft = b - 1
	ee = Fn4537(m, cp, r, d)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto y
bB:
	if a0 != 45 {
		goto e
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if uint32((d7-58)&255) < 246 {
		goto e
	}
	goto bC
bF:
	if F == 0 {
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	ec = Fn4553(m, cp, eb, d)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto y
c:
	goto bF
bE:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if d9 == 45 {
		goto bG
	}
	if E < 0 {
		F = J
		goto c
	}
bH:
	F = 1
	goto c
bG:
	if E-1 < 0 {
		F = J
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0 - E
	goto bH
aY:
	cu = 6
	goto aZ
}
func Fn2276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var P, bn, k, ai, bo, c, Q, bp, l, R, bq, aj, ak, S, br, s int32
	var al, bs, bt, bu, T, am, bv, an, bw, bx, ao, t, U, by, o, V int32
	var I, bz, bA, bB, ap, aq, d, bC, B, u, bD, i, ar, v, C, as int32
	var bE, W, bF, at, au, bG, bH, bI, av, aw, ax, bJ, bK, bL, ay, bM int32
	var bN, bO, bP, az, aA, X, bQ, bR, bS, aB, aC, n, w, aD, bT, aE int32
	var aF, e, aG, aH, f, bU, aI, D, aJ, bV, bW, aK, aL, bX, bY, aM int32
	var aN, bZ, x, b0, Y, aO, J, b1, b2, b3, b4, b5, aP, aQ, aR, Z int32
	var b6, y, aS, aT, b7, aU, g, aV, b8, p, b9, aW, aX, aa, ca, cb int32
	var cc, aY, aZ, j, cd, ce, a0, cf, cg, ch, ab, a1, ci, cj, a2, E int32
	var a3, q, F, ck, a4, z, ac, r, cl, a5, a6, ad, cm, cn, co, ae int32
	var a7, a8, K, cp, cq, cr, G, cs, ct, a9, af, ba, cu, cv, bb, bc int32
	var cw, cx, bd, cy, be, L, bf, ag, cz, cA, cB, cC, cD, N, bg, bh int32
	var cE, cF, bi, cG, A, cH, cI, bj, cJ, bk, O, bl, ah, cK, H, bm int32
	var b int32
	P = 0
	bn = m.G0
	k = bn - 16
	m.G0 = k
	if l0|l3 != 0 {
		goto t
	}
	ai = P
u:
	if ai == 0 {
		goto v
	}
	if l2 <= 0 {
		goto w
	}
	if l0 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
y:
	c = l2 - 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q == 0 {
		s = P
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = bp - Q
	if l0 != 0 {
		goto z
	}
	aj = 4
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(ak^2147483647) < uint32(l) {
		b = aj
		goto a
	}
	S = l + ak
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	if S == 2147483647 {
		b = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = S + 1
	s = P
k:
	if l1 == 0 {
		goto A
	}
	al = 1
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bs != 0 {
		T = al
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bt != 0 {
		T = al
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	T = base.B2i32(bu != 0)
l:
	am = T
B:
	if am != 0 {
		goto C
	}
	j = s
g:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if cd == 0 {
		goto D
	}
E:
	if l0 != 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a2 == 2147483647 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = a2 + 1
	E = j
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a3 != 0 {
		goto G
	}
	K = E
H:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if cp == 0 {
		goto I
	}
	if l0 != 0 {
		G = K
		goto m
	}
J:
	a9 = 4
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	if af == 2147483647 {
		b = a9
		goto a
	}
	ba = af + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = ba
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bb = cu - cv
	if uint32(2147483646-af) < uint32(bb) {
		b = a9
		goto a
	}
	bc = ba + bb
	*(*int32)(unsafe.Add(a, uint32(l3))) = bc
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cw == 0 {
		goto i
	}
	N = bc
K:
	bg = 4
	if N == 2147483647 {
		b = bg
		goto a
	}
	bh = N + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = bh
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bi = cE - cF
	if uint32(2147483646-N) < uint32(bi) {
		b = bg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bi + bh
i:
	b = 0
a:
	m.G0 = k + 16
	m.StepsLeft = h
	return b
t:
	ai = l1
	goto u
v:
	b = 2
	goto a
w:
	b = 4
	goto a
x:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bo)
	goto y
d:
	b = 4
	goto a
C:
	if l0 != 0 {
		goto L
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ao&-2 == 2147483646 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao + 2
	t = s
M:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		d = t
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = by - U
	if l0 != 0 {
		goto N
	}
	ap = 4
	if 2147483646 < uint32(o) {
		b = ap
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(aq^2147483647) <= uint32(o) {
		b = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o + aq + 1
	d = t
n:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bC != 0 {
		goto O
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if bQ != 0 {
		goto P
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aN != 0 {
		goto Q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Z == 0 {
		g = d
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = b6 - Z
	if l0 != 0 {
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(aU^2147483647) < uint32(y) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aU + y
	g = d
e:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aV == 0 {
		j = g
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	p = b8 - aV
	if l0 != 0 {
		goto S
	}
	aY = 4
	if 2147483646 < uint32(p) {
		b = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(aZ^2147483647) <= uint32(p) {
		b = aY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + aZ + 1
	j = g
	goto g
T:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bv)
	b = R
	goto a
U:
	if l != 0 {
		goto V
	}
W:
	if uint32(c) <= uint32(l) {
		goto T
	}
	br = 58
	*(*uint8)(unsafe.Add(a, uint32(l0+l))) = uint8(br)
	s = l + 1
	goto k
z:
	R = 4
	if l < 0 {
		b = R
		goto a
	}
	if uint32(l) <= uint32(c) {
		goto U
	}
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bq)
	b = R
	goto a
V:
	base.MemoryCopy(m, l0, Q, l)
	goto W
A:
	am = 0
	goto B
L:
	an = s + 2
	if !(uint32(an) < uint32(l2)) {
		bx = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bx)
		b = 4
		goto a
	}
	bw = 12079
	*(*uint16)(unsafe.Add(a, uint32(l0+s))) = uint16(bw)
	t = an
	goto M
N:
	V = 4
	if uint32(t^2147483647) < uint32(o) {
		b = V
		goto a
	}
	I = t + o
	if uint32(I) <= uint32(c) {
		goto X
	}
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bA)
	b = V
	goto a
Y:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bB)
	b = V
	goto a
X:
	if o != 0 {
		goto Z
	}
aa:
	if uint32(c) <= uint32(I) {
		goto Y
	}
	bz = 64
	*(*uint8)(unsafe.Add(a, uint32(l0+I))) = uint8(bz)
	d = I + 1
	goto n
Z:
	base.MemoryCopy(m, l0+t, U, o)
	goto aa
O:
	B = d
	u = 0
ab:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	if u == 4 {
		g = B
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(bD+u))))
	if 9 < uint32(i) {
		goto ac
	}
	ar = 1
ad:
	if 99 < uint32(i) {
		goto ae
	}
	v = ar
af:
	if l0 != 0 {
		goto ag
	}
	az = v + base.B2i32(u != 3)
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(aA^2147483647) < uint32(az) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = az + aA
	X = B
o:
	B = X
	u = u + 1
	goto ab
ac:
	ar = 2
	goto ad
ae:
	v = 3
	goto af
ag:
	C = B + v
	if C < l2 {
		goto ah
	}
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bN)
	b = 4
	goto a
ai:
	if C < c {
		goto aj
	}
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bP)
	b = 4
	goto a
ah:
	if 100 <= uint32(i) {
		goto ak
	}
	if 10 <= uint32(i) {
		goto al
	}
	bL = i | 48
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(bL)
p:
	ay = k + 12
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+v))) = uint8(bM)
	if v != 0 {
		goto am
	}
an:
	if u != 3 {
		goto ai
	}
	X = C
	goto o
ak:
	as = 10
	bE = base.I32_rem_u_s(i, as)
	W = 48
	bF = bE | W
	*(*uint8)(unsafe.Add(a, uint32(k)+14)) = uint8(bF)
	at = 100
	au = base.I32_div_u_s(i, at)
	bG = au | W
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(bG)
	bH = base.I32_div_u_s((i-au*at)&255, as)
	bI = bH | W
	*(*uint8)(unsafe.Add(a, uint32(k)+13)) = uint8(bI)
	goto p
al:
	av = 10
	aw = base.I32_div_u_s(i, av)
	ax = 48
	bJ = aw | ax
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(bJ)
	bK = i - aw*av | ax
	*(*uint8)(unsafe.Add(a, uint32(k)+13)) = uint8(bK)
	goto p
am:
	base.MemoryCopy(m, l0+B, ay, v)
	goto an
aj:
	bO = 46
	*(*uint8)(unsafe.Add(a, uint32(l0+C))) = uint8(bO)
	X = C + 1
	goto o
P:
	if l0 != 0 {
		goto ao
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aB == 2147483647 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aB + 1
	aC = d
ap:
	n = aC
	w = 0
aq:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	if w != 16 {
		goto ar
	}
	if l0 != 0 {
		goto as
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aM == 2147483647 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aM + 1
	g = n
	goto e
ao:
	if !(uint32(d) < uint32(c)) {
		bS = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bS)
		b = 4
		goto a
	}
	bR = 91
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(bR)
	aC = d + 1
	goto ap
ar:
	if l0 != 0 {
		goto at
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aI&-2 == 2147483646 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aI + 2
	D = n
au:
	aJ = 0
	if base.B2i32(w&1 == aJ)|base.B2i32(w == 15) == aJ {
		goto av
	}
aw:
	aL = D
ax:
	n = aL
	w = w + 1
	goto aq
at:
	aD = n + 2
	if !(aD < l2) {
		bU = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bU)
		b = 4
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bT+w))))
	switch int32(uint32(aE) >> 4) {
	case 0:
		aF = 48
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	case 4:
		goto aC
	case 5:
		goto aD
	case 6:
		goto aE
	case 7:
		goto aF
	case 8:
		goto aG
	case 9:
		goto aH
	case 10:
		goto aI
	case 11:
		goto aJ
	case 12:
		goto aK
	case 13:
		goto aL
	case 14:
		goto aM
	default:
	}
	aF = 102
ay:
	e = aF
b:
	aG = l0 + n
	switch aE & 15 {
	case 0:
		aH = 48
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	case 4:
		goto aR
	case 5:
		goto aS
	case 6:
		goto aT
	case 7:
		goto aU
	case 8:
		goto aV
	case 9:
		goto aW
	case 10:
		goto aX
	case 11:
		goto aY
	case 12:
		goto aZ
	case 13:
		goto a0
	case 14:
		goto a1
	default:
	}
	aH = 102
aN:
	f = aH
c:
	*(*uint8)(unsafe.Add(a, uint32(aG)+1)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(e)
	D = aD
	goto au
aM:
	e = 101
	goto b
aL:
	e = 100
	goto b
aK:
	e = 99
	goto b
aJ:
	e = 98
	goto b
aI:
	e = 97
	goto b
aH:
	e = 57
	goto b
aG:
	e = 56
	goto b
aF:
	e = 55
	goto b
aE:
	e = 54
	goto b
aD:
	e = 53
	goto b
aC:
	e = 52
	goto b
aB:
	e = 51
	goto b
aA:
	e = 50
	goto b
az:
	e = 49
	goto b
a1:
	f = 101
	goto c
a0:
	f = 100
	goto c
aZ:
	f = 99
	goto c
aY:
	f = 98
	goto c
aX:
	f = 97
	goto c
aW:
	f = 57
	goto c
aV:
	f = 56
	goto c
aU:
	f = 55
	goto c
aT:
	f = 54
	goto c
aS:
	f = 53
	goto c
aR:
	f = 52
	goto c
aQ:
	f = 51
	goto c
aP:
	f = 50
	goto c
aO:
	f = 49
	goto c
av:
	if l0 != 0 {
		goto a2
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aK == 2147483647 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aK + 1
	goto aw
a2:
	if !(D < c) {
		bW = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bW)
		b = 4
		goto a
	}
	bV = 58
	*(*uint8)(unsafe.Add(a, uint32(l0+D))) = uint8(bV)
	aL = D + 1
	goto ax
as:
	if !(n < c) {
		bY = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bY)
		b = 4
		goto a
	}
	bX = 93
	*(*uint8)(unsafe.Add(a, uint32(l0+n))) = uint8(bX)
	g = n + 1
	goto e
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = bZ - aN
	if l0 != 0 {
		goto a3
	}
	aP = 4
	if 2147483645 < uint32(x) {
		b = aP
		goto a
	}
	aQ = x + 2
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(aR^2147483647) < uint32(aQ) {
		b = aP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ + aR
	g = d
	goto e
a3:
	if uint32(d) < uint32(c) {
		goto a4
	}
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b3)
	b = 4
	goto a
a5:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b5)
	b = Y
	goto a
a6:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b4)
	b = Y
	goto a
a4:
	b0 = 91
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(b0)
	Y = 4
	if uint32(2147483646-d) < uint32(x) {
		b = Y
		goto a
	}
	aO = d + 1
	J = x + aO
	if uint32(c) < uint32(J) {
		goto a6
	}
	if x != 0 {
		goto a7
	}
a8:
	if uint32(c) <= uint32(J) {
		goto a5
	}
	b2 = 93
	*(*uint8)(unsafe.Add(a, uint32(l0+J))) = uint8(b2)
	g = J + 1
	goto e
a7:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	base.MemoryCopy(m, l0+aO, b1, x)
	goto a8
q:
	g = aT
	goto e
R:
	aS = 4
	if uint32(d^2147483647) < uint32(y) {
		b = aS
		goto a
	}
	aT = d + y
	if !(uint32(aT) <= uint32(c)) {
		b7 = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b7)
		b = aS
		goto a
	}
	if y == 0 {
		goto q
	}
	base.MemoryCopy(m, l0+d, Z, y)
	goto q
S:
	if g < c {
		goto a9
	}
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cb)
	b = 4
	goto a
ba:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cc)
	b = aW
	goto a
a9:
	b9 = 58
	*(*uint8)(unsafe.Add(a, uint32(l0+g))) = uint8(b9)
	aW = 4
	if uint32(2147483646-g) < uint32(p) {
		b = aW
		goto a
	}
	aX = g + 1
	aa = p + aX
	if uint32(c) < uint32(aa) {
		goto ba
	}
	if p == 0 {
		j = aa
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	base.MemoryCopy(m, l0+aX, ca, p)
	j = aa
	goto g
D:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ce == 0 {
		E = j
		goto h
	}
	if l1 == 0 {
		goto bb
	}
	a0 = 1
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cf != 0 {
		ab = a0
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if cg != 0 {
		ab = a0
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ab = base.B2i32(ch != 0)
r:
	a1 = ab
bc:
	if a1 == 0 {
		E = j
		goto h
	}
	goto E
bb:
	a1 = 0
	goto bc
F:
	if !(j < c) {
		cj = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cj)
		b = 4
		goto a
	}
	ci = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+j))) = uint8(ci)
	E = j + 1
	goto h
f:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+H))) = uint8(bm)
	b = bm
	goto a
j:
	if c <= A {
		goto bd
	}
	cI = 35
	*(*uint8)(unsafe.Add(a, uint32(l0+A))) = uint8(cI)
	bj = 4
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	O = cJ - bk
	if uint32(2147483646-A) < uint32(O) {
		b = bj
		goto a
	}
	bl = A + 1
	ah = O + bl
	if uint32(ah) <= uint32(c) {
		goto be
	}
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cK)
	b = bj
	goto a
bf:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cG == 0 {
		H = r
		goto f
	}
	A = r
	goto j
bg:
	if l0 == 0 {
		goto i
	}
	H = K
	goto f
s:
	cD = *(*int32)(unsafe.Add(a, uint32(l3)))
	N = cD
	goto K
I:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cC == 0 {
		goto bg
	}
	if l0 != 0 {
		A = K
		goto j
	}
	goto s
bh:
	if L != 0 {
		goto bi
	}
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cB != 0 {
		A = ag
		goto j
	}
	H = ag
	goto f
bk:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cA != 0 {
		goto s
	}
	goto i
bl:
	cx = 63
	*(*uint8)(unsafe.Add(a, uint32(l0+G))) = uint8(cx)
	bd = 4
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	L = cy - be
	if uint32(2147483646-G) < uint32(L) {
		b = bd
		goto a
	}
	bf = G + 1
	ag = L + bf
	if uint32(ag) <= uint32(c) {
		goto bh
	}
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cz)
	b = bd
	goto a
bm:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ct == 0 {
		goto bk
	}
	goto J
m:
	if G < c {
		goto bl
	}
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cs)
	b = 4
	goto a
bn:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if cr == 0 {
		goto bf
	}
	G = r
	goto m
bo:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cq)
	b = ac
	goto a
G:
	q = a3
	F = E
bp:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	z = ck - a4
	if l0 != 0 {
		goto bq
	}
	a5 = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(a6^2147483647) < uint32(z) {
		b = a5
		goto a
	}
	ad = a6 + z
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad
	cm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cm == 0 {
		goto bm
	}
	if ad == 2147483647 {
		b = a5
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad + 1
	ae = F
	a7 = q + 8
br:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 != 0 {
		q = a8
		F = ae
		goto bp
	}
	K = ae
	goto H
bs:
	if z != 0 {
		goto bt
	}
bu:
	cn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cn == 0 {
		goto bn
	}
	if c <= r {
		goto bo
	}
	co = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+r))) = uint8(co)
	ae = r + 1
	a7 = q + 8
	goto br
bq:
	ac = 4
	if uint32(F^2147483647) < uint32(z) {
		b = ac
		goto a
	}
	r = F + z
	if uint32(r) <= uint32(c) {
		goto bs
	}
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cl)
	b = ac
	goto a
bt:
	base.MemoryCopy(m, l0+F, a4, z)
	goto bu
bi:
	base.MemoryCopy(m, l0+bf, be, L)
	goto bj
bd:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cH)
	b = 4
	goto a
be:
	if O == 0 {
		H = ah
		goto f
	}
	base.MemoryCopy(m, l0+bl, bk, O)
	H = ah
	goto f
}
func Fn2894(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aU, c, J, aV, Y, K, s, aW, aX, v, Z, d, aa, aY, aZ int32
	var w, ab, e, ac, a0, a1, x, ad, f, L, ae, a2, a3, af, ag, ah int32
	var a4, a5, N, O, ai, a6, a7, aj, ak, al, a8, a9, y, am, an, ao int32
	var ap, t, z, P, ba, bb, bc, bd, aq, ar, be, g, bf, bg, bh, Q int32
	var bi, bj, bk, R, bl, bm, bn, as, bo, bp, A, bq, l, at, br, bs int32
	var B, au, av, bt, bu, aw, bv, bw, bx, by, ax, ay, C, bz, bA, D int32
	var bB, S, bC, bD, az, T, h, E, aA, j, bE, bF, bG, aB, aC, F int32
	var aD, aE, bH, G, bI, bJ, U, bK, bL, bM, bN, bO, bP, bQ, k, bR int32
	var bS, u, aF, V, bT, aG, bU, aH, aI, H, bV, bW, W, aJ, aK, aL int32
	var aM, bX, n, bY, bZ, I, b0, X, aN, aO, aP, aQ, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, aR, aS, o, p, q, r, cc int32
	var aT, cd int64
	i = 0
	aU = m.G0
	c = aU - 12352
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(J-7) <= 4294967292 {
		goto m
	}
	Y = l0 + 48
	K = 7
	s = 9
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aW == 10 {
		goto n
	}
	v = Y
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Z == 7 {
		d = v
		goto p
	}
	if Z != 1 {
		goto q
	}
	d = 0
p:
	aa = l0 - -64
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aY == 10 {
		goto r
	}
	w = aa
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ab == 7 {
		e = w
		goto t
	}
	if ab != 1 {
		goto u
	}
	e = 0
t:
	ac = l0 + 80
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a0 == 10 {
		goto v
	}
	x = ac
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ad == 7 {
		f = x
		goto x
	}
	if ad != 1 {
		goto y
	}
	f = 0
x:
	L = l0 + 96
	ae = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch a2 - ae {
	case 0:
		af = 0
		ag = ae
		goto f
	default:
	case 3:
		goto z
	}
	ah = 4
	m.StepsLeft = b - 1
	a4 = Fn696(m, L, c+28, ah)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		aR = L
		aS = ah
		goto g
	}
	N = 0
A:
	if J == 4 {
		goto B
	}
	O = l0 + 112
	ai = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch a6 - ai {
	case 0:
		aj = 0
		ak = ai
		goto h
	default:
	case 3:
		goto C
	}
	al = 5
	m.StepsLeft = b - 1
	a8 = Fn696(m, O, c+24, al)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		aR = O
		aS = al
		goto g
	}
	y = 0
D:
	am = 6
	an = 0
	if J != am {
		t = an
		z = y
		goto d
	}
	ao = l0 + 128
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ap == 9 {
		goto E
	}
	if ap == 1 {
		t = an
		z = y
		goto d
	}
	o = ao
	p = 15
	q = am
	r = s
c:
	m.StepsLeft = b - 1
	Fn672(m, r, q, 0, p, o)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
b:
	m.G0 = c + 12352
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn671(m, 4, 6)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV == 0 {
		o = i
		p = i
		q = i
		r = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
n:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = aX + 8
	goto o
q:
	o = v
	p = K
	q = 1
	r = s
	goto c
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	w = aZ + 8
	goto s
u:
	o = w
	p = K
	q = 2
	r = s
	goto c
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = a1 + 8
	goto w
y:
	o = x
	p = K
	q = 3
	r = s
	goto c
g:
	o = aR
	p = 1
	q = aS
	r = s
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	N = ag
	goto A
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	af = a3
	ag = 0
	goto f
d:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if t != 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, _consts[22]))
	if aq != 0 {
		g = aq
		goto i
	}
	m.StepsLeft = b - 1
	ar = Fn3163(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = ar
	g = ar
i:
	if d != 0 {
		goto G
	}
	Q = 0
H:
	if e != 0 {
		goto I
	}
	R = Q
J:
	if f != 0 {
		goto K
	}
	as = R
L:
	if as == 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 1024 <= A {
		goto N
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = 0
	av = 1
	if base.B2i32(B == au)|base.B2i32(N&(z^av) != av) == au {
		goto O
	}
	if N == 0 {
		goto P
	}
	C = i
Q:
	if d != 0 {
		goto R
	}
	W = A
S:
	aJ = W + 1
	aK = c + 8236
	aL = c + 4136
	aM = c + 36
	bX = m.G0
	n = bX - 16
	m.G0 = n
	if C != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bZ = Fn10415(m, aJ, aK, aL, aM, 0)
	a = m.M
	b = m.StepsLeft
	I = bZ
j:
	m.G0 = n + 16
	m.StepsLeft = b - 1
	Fn3051(m, g)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if I != -1 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, _consts[17]))
	aN = *(*int32)(unsafe.Add(a, _consts[23]))
	if aN == 0 {
		goto V
	}
	aP = aN
W:
	if uint32(X) <= 76 {
		goto X
	}
	aQ = 0
Y:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[24]))))
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	m.StepsLeft = b - 1
	b3 = Fn10499(m, b1+11740984, b2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8692833, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	t = 0
	z = 1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	y = ak
	goto D
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	aj = a7
	ak = 0
	goto h
E:
	t = ao
	z = y
	goto d
F:
	bb = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	bc = Fn85(m, t, 8403716, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = bc
	goto i
G:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bg = Fn2895(m, bf, c+8236, c+32)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Q = bg
	goto H
I:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bj = Fn2895(m, bi, c+4136, c+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	R = bj + Q
	goto J
K:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	bm = Fn2895(m, bl, c+36, c+32)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	as = bm + R
	goto L
M:
	m.StepsLeft = b - 1
	Fn3051(m, g)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4474(m, 8587565, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
N:
	bq = m.G0
	l = bq - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	at = 1024
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = A&-1024 + at
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8685023, l)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.G0 = l + 16
	m.StepsLeft = b - 1
	Fn3051(m, g)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
O:
	m.StepsLeft = b - 1
	Fn3051(m, g)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn679(m, 5, 8509832, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
P:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aw < 0 {
		goto Z
	}
	if B < 0 {
		goto aa
	}
	ax = 1000000
	ay = base.I32_div_u_s(B, ax)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = base.I64_extend_i32_u(aw + ay)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = base.I64_extend_i32_u(B - ay*ax)
	C = c + 12336
	goto Q
Z:
	m.StepsLeft = b - 1
	Fn3051(m, g)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn679(m, 4, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
aa:
	m.StepsLeft = b - 1
	Fn3051(m, g)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn679(m, 5, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
U:
	if d != 0 {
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
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto b
ag:
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	m.StepsLeft = b - 1
	Fn3051(m, g)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if e != 0 {
		goto ah
	}
ai:
	if f != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto b
R:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	m.StepsLeft = b - 1
	D = Fn4508(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(S)+16))
	az = 0
	T = bC
	h = bD
	E = az
	aA = az
	j = i
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		goto am
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if bE&4 != 0 {
		goto an
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = bG
	aC = E
	F = bF
	aD = h + 24
ao:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aE == 0 {
		H = j
		goto e
	}
	if aE == 10 {
		goto ap
	}
	G = h
aq:
	bI = *(*int32)(unsafe.Add(a, _consts[28]))
	bJ = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	U = Fn86(m, G, 8508221, bI, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if U == 0 {
		H = j
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(U)+116))
	if bL <= bM {
		H = j
		goto e
	}
	if F == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	bP = Fn4537(m, D, F, G)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	k = bP
as:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if bR == 0 {
		goto l
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(bS != 10)|base.B2i32(aF != 1) == 0 {
		goto at
	}
	aH = aF
	aI = u
au:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
l:
	H = j + 1
e:
	T = T - 1
	h = aD
	E = aC
	aA = F
	j = H
	goto al
am:
	if 0 < j {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4565(m, D)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	W = bW
	goto S
an:
	aB = E
	aC = E + 1
	F = aA
	aD = h + 16
	goto ao
ap:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	G = bH + 8
	goto aq
ar:
	m.StepsLeft = b - 1
	bN = Fn4553(m, D, aB, G)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	k = bN
	goto as
at:
	V = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if aG&65280 == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	aH = bU
	aI = V
	goto au
T:
	aT = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if !(1000000 <= uint64(aT)) {
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
		cd = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(n))) = cd
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = base.I32_wrap_i64(aT) * 1000
		m.StepsLeft = b - 1
		bY = Fn10415(m, aJ, aK, aL, aM, n)
		a = m.M
		b = m.StepsLeft
		I = bY
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	I = -1
	goto j
V:
	aO = 29503808
	*(*int32)(unsafe.Add(a, _consts[23])) = aO
	aP = aO
	goto W
X:
	aQ = X
	goto Y
ah:
	m.StepsLeft = b - 1
	Fn4647(m, e)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(e))) = 10397548
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4647(m, f)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(f))) = 10397548
	goto ak
ab:
	m.StepsLeft = b - 1
	Fn2896(m, d, c+8236)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2896(m, e, c+4136)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2896(m, f, c+36)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, bX, c, T, r, bY, bZ, b0, U, aF, b1, b2, aG, d, aH, V int32
	var e, C, D, E, b3, aI, F, s, aJ, W, X, b4, aK, aL, b5, aM int32
	var aN, aO, t, aP, aQ, G, Y, Z, u, j, k, b6, H, aR, aS, I int32
	var aT, J, K, b7, L, aU, l, aV, b8, aW, aX, aY, aa, ab, ac, ad int32
	var b9, ca, aZ, a0, ae, a1, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var af, ag, cl, cm, cn, co, cp, a2, a3, ah, n, cq, a4, ai, cr, a5 int32
	var a6, v, cs, a7, a8, ct, cu, cv, cw, N, w, a9, ba, bb, x, bc int32
	var aj, bd, be, bf, bg, bh, ak, cx, O, P, Q, cy, bi, cz, cA, cB int32
	var cC, cD, cE, R, y, bj, al, bk, bl, am, o, cF, bm, f, bn, cG int32
	var bo, an, ao, cH, bp, cI, cJ, bq, p, br, bs, bt, bu, q, bv, bw int32
	var bx, ap, aq, ar, as, cK, cL, by, bz, at, cM, cN, bA, g, bB, cO int32
	var bC, bD, bE, au, av, aw, ax, cP, cQ, bF, bG, ay, bH, cR, cS, z int32
	var bI, az, bJ, bK, aA, h, cT, A, cU, bL, i, bM, bN, bO, bP, bQ int32
	var cV, aB, B, aC, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var bR, S, c7, c8, c9, da, db, dc, bS, aD, bT, dd, de, df, bU, dg int64
	var dh, bV, bW int64
	_ = b6
	aE = 0
	bX = m.G0
	c = bX - 176
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	r = T & 256
	if r != 0 {
		goto l
	}
m:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch bZ - 144 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	m.StepsLeft = b - 1
	Fn4872(m, c+168, l1)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	i = base.I32_wrap_i64(int64(uint64(bU) >> 32))
c:
	bM = i & 262143
	if bM == 1022 {
		goto p
	}
	bN = 0
q:
	if bN != 0 {
		goto r
	}
	bO = i & 2
	if bO != 0 {
		goto s
	}
	bP = 0
t:
	if bP != 0 {
		goto u
	}
	bQ = 0
	if bO|(r|base.B2i32(l2 == bQ)) == bQ {
		goto v
	}
w:
	if l2|r != 0 {
		goto x
	}
	B = bM
	aC = i
y:
	if B&16384 != 0 {
		goto z
	}
	if uint32(B) < 131072 {
		goto d
	}
	if aC&29360128|base.B2i32(B != 131072) != 0 {
		goto A
	}
d:
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(T)
	m.G0 = c + 176
	m.StepsLeft = b
	return
l:
	bY = T & 65279
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bY)
	goto m
A:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8547549, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8557648, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8509881, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = p
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8546609, c+128)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bW = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = bW
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bW
	m.StepsLeft = b - 1
	c0 = Fn4761(m, c+120, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c0
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8546609, c+112)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bV = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = bV
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = bV
	m.StepsLeft = b - 1
	cX = Fn4761(m, c+152, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cX
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8546609, c+144)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = (cE<<3 + 11) & -8
	y = *(*int32)(unsafe.Add(a, _consts[30]))
	bj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(R) <= uint32(bj-al) {
		goto D
	}
	bk = R + 16
	bl = bj - y
	if uint32(bl) < uint32(bk) {
		goto E
	}
	am = bl
F:
	m.StepsLeft = b - 1
	o = Fn4978(m, am)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[30])) = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + am
	bm = o + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = bm + R
	f = bm
G:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = cG
	an = bn
	ao = l1 + 12
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bo) <= uint32(an) {
		goto I
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	Fn4872(m, c+160, cI)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if bq&2097152 != 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if p != 0 {
		goto J
	}
	br = bq & 31457279
K:
	if br != 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = *(*int32)(unsafe.Add(a, _consts[31]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+260))
	q = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if bs == q {
		goto L
	}
	bA = bt
	g = bs
M:
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+264))
	cO = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if cO == g {
		goto N
	}
O:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bH + 1
	dg = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(f+4+bH<<3))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = dh
	m.StepsLeft = b - 1
	Fn4873(m, f, c+136)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = cS
	an = an + 1
	ao = ao + 4
	goto H
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = b0 << 3
	aF = U | 4
	if 32768 <= uint32(U) {
		goto P
	}
	aG = c - (aF+15)&-16
	m.G0 = aG
	d = aG
Q:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	V = d + 4
	e = aH
	C = aE
	D = 1
	E = aE
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b3) <= uint32(E) {
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+12+E<<2)))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if b4 != 145 {
		goto T
	}
	aK = 0
	if base.B2i32(e&29360128 == aK)|e&4194304 == aK {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	aL = e&-29360129 | 4194304
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aL
	m.StepsLeft = b - 1
	Fn4809(m, c+168, X)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = S
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	*(*int64)(unsafe.Add(a, uint32(V+aM<<3))) = S
	aO = base.I32_wrap_i64(int64(uint64(S) >> 32))
	t = base.I32_wrap_i64(S)
	aP = 0
	aQ = aN
	G = aP
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aQ-1) <= uint32(G) {
		goto X
	}
	Y = V + G<<3
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z&524288 != 0 {
		goto Y
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(c))) = c8
	m.StepsLeft = b - 1
	Fn4871(m, c+8, c)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
Z:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = co
	G = G + 1
	goto W
P:
	m.StepsLeft = b - 1
	b1 = Fn4978(m, aF)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 == 0 {
		d = b1
		goto Q
	}
a:
	m.StepsLeft = b
	return
aa:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8600014, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = a9
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bi
	df = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = df
	m.StepsLeft = b - 1
	cz = Fn4761(m, c+88, bi)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cz
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8419203, c+80)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8547636, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	goto ac
b:
	e = O
	C = P
	D = Q
	E = E + 1
	goto R
T:
	m.StepsLeft = b - 1
	Fn4872(m, c+168, X)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aD
	N = base.I32_wrap_i64(int64(uint64(aD) >> 32))
	w = N & 262143
	if w == 1022 {
		goto ad
	}
	a9 = w & e
	if a9 != 0 {
		goto ab
	}
	if w == 4 {
		goto ae
	}
	ba = 0
af:
	if w == 8 {
		goto ag
	}
	bb = 0
ah:
	if ba|bb != 0 {
		goto aa
	}
	x = w | e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = N & -262144
	bc = N & 29360128
	if bc == 0 {
		goto ai
	}
	aj = 0
	bd = (base.B2i32(bc == aj) | int32(uint32(N&2097152)>>21)) & D
	if (base.B2i32(e&29360128 != aj)|C)&1 == aj {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if bf != 0 {
		goto ak
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	bg = x&-29360129 | 4194304
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_wrap_i64(int64(uint64(bT)>>32)) & -262144
	bh = bg
	ak = 1
al:
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
	dd = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(V+ak<<3))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = de
	m.StepsLeft = b - 1
	Fn4873(m, d, c+72)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	O = bh
	P = C
	Q = bd
	goto b
f:
	if 32768 <= uint32(U) {
		goto am
	}
an:
	a7 = 0
	if base.B2i32(v&29360128 == a7)|D != 0 {
		goto ao
	}
	a8 = 1
ap:
	if base.B2i32(v&256 == a7)|base.B2i32(a8 == 0) != 0 {
		i = v
		goto c
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = bS
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = bS
	m.StepsLeft = b - 1
	ct = Fn4761(m, c+104, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ct
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8419136, c+96)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = cr<<3 | 4
	if a5 != 0 {
		goto aq
	}
ar:
	a6 = e&-30670849 | 5505024
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	v = a6
	goto f
as:
	a2 = F + 16
	a3 = aJ - s
	if uint32(a3) < uint32(a2) {
		goto at
	}
	ah = a3
au:
	m.StepsLeft = b - 1
	n = Fn4978(m, ah)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[30])) = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + ah
	a4 = n + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + F
	ai = a4
	goto g
S:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI == 0 {
		v = e
		goto f
	}
	F = (aI<<3 + 11) & -8
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aJ-W) < uint32(F) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + F
	ai = W
	goto g
U:
	bR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_wrap_i64(int64(uint64(bR)>>32)) & -262144
	goto V
av:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8624206, c+16)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	O = aL
	P = 1
	Q = aP
	goto b
aw:
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if K != cc {
		goto Z
	}
	if uint32(j) < uint32(k) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = t
	db = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = db
	m.StepsLeft = b - 1
	ch = Fn4761(m, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = u
	dc = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dc
	m.StepsLeft = b - 1
	cj = Fn4761(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	af = ch
	ag = cj
ay:
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if cl == cm {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8624144, c+32)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = base.B2i32(uint32(j) < uint32(k))
	if uint32(j) < uint32(k) {
		goto az
	}
	H = t
aA:
	aR = H + 4
	if uint32(j) < uint32(k) {
		goto aB
	}
	aS = k
aC:
	if uint32(j) < uint32(k) {
		goto aD
	}
	I = u
aE:
	aT = I + 4
	J = aR
	K = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aR+aS<<3) <= uint32(J) {
		goto aw
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	L = aT
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) < uint32(aT+b7<<3) {
		goto aH
	}
	a1 = K
aI:
	J = J + 8
	K = a1
	goto aF
az:
	H = u
	goto aA
aB:
	aS = j
	goto aC
aD:
	I = t
	goto aE
h:
	L = L + 8
	goto aG
aH:
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	l = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if l != b8 {
		goto h
	}
	aW = 16
	aX = aV + aW
	aY = aU + aW
	if aX == aY {
		goto aJ
	}
	aa = aX
	ab = aY
	ac = l
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto aL
	}
	ad = 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[32]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[32]))))
	if aZ == a0 {
		aa = aa + ad
		ab = ab + ad
		ac = ac - ad
		goto aK
	}
	ae = aZ - a0
i:
	if ae != 0 {
		goto h
	}
	a1 = K + 1
	goto aI
aJ:
	ae = 0
	goto i
aL:
	ae = base.B2i32(uint32(l) < uint32(l)) - base.B2i32(uint32(l) < uint32(l))
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = u
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c9
	m.StepsLeft = b - 1
	cd = Fn4761(m, c+48, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = t
	da = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = da
	m.StepsLeft = b - 1
	cf = Fn4761(m, c+40, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	af = cd
	ag = cf
	goto ay
at:
	ah = a2
	goto au
aq:
	base.MemoryCopy(m, ai, d, a5)
	goto ar
am:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto an
ao:
	a8 = v & 32768
	goto ap
ae:
	ba = e & 8
	goto af
ag:
	bb = e & 4
	goto ah
ai:
	O = x
	P = C
	Q = D
	goto b
aj:
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(aD)
	be = x | 16777216
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be
	O = be
	P = 0
	Q = bd
	goto b
ak:
	bh = x
	ak = bf
	goto al
D:
	*(*int32)(unsafe.Add(a, uint32(y))) = R + al
	f = al
	goto G
E:
	am = bk
	goto F
aM:
	z = *(*int32)(unsafe.Add(a, _consts[30]))
	bI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 16 <= uint32(bI-az) {
		goto aN
	}
	bJ = 32
	bK = bI - z
	if uint32(bK) <= uint32(bJ) {
		goto aO
	}
	aA = bK
aP:
	m.StepsLeft = b - 1
	h = Fn4978(m, aA)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[30])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aA + h
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 32
	A = h + 16
aQ:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 5767168
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = cU&-30670849 | 5505024
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bL
	i = bL
	goto c
I:
	if l2 != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bp = cH&-30932993 | 5767168
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp
	i = bp
	goto c
J:
	br = 0
	goto K
L:
	bv = 16
	bw = p + bv
	bx = bu + bv
	if bw == bx {
		goto aR
	}
	ap = bw
	aq = bx
	ar = q
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 0 {
		goto aT
	}
	as = 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[32]))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[32]))))
	if by == bz {
		ap = ap + as
		aq = aq + as
		ar = ar - as
		goto aS
	}
	at = by - bz
j:
	if at == 0 {
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cN = *(*int32)(unsafe.Add(a, _consts[31]))
	bA = cN
	g = cM
	goto M
aR:
	at = 0
	goto j
aT:
	at = base.B2i32(uint32(q) < uint32(q)) - base.B2i32(uint32(q) < uint32(q))
	goto j
N:
	bC = 16
	bD = p + bC
	bE = bB + bC
	if bD == bE {
		goto aU
	}
	au = bD
	av = bE
	aw = g
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 0 {
		goto aW
	}
	ax = 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[32]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[32]))))
	if bF == bG {
		au = au + ax
		av = av + ax
		aw = aw - ax
		goto aV
	}
	ay = bF - bG
k:
	if ay == 0 {
		goto e
	}
	goto O
aU:
	ay = 0
	goto k
aW:
	ay = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto k
aN:
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 16
	A = az
	goto aQ
aO:
	aA = bJ
	goto aP
p:
	bN = r
	goto q
s:
	bP = r
	goto t
v:
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cV)
	goto w
x:
	aB = i | 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	B = aB & 262143
	aC = aB
	goto y
z:
	if base.B2i32(aC&29360128 == 0)&base.B2i32(B == 16384) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8547593, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5059(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bA, c, bB, y, bC, bD, bE, bF, bG, bH, bI, bJ, I, bK, bL int32
	var bM, bN, as, bO, bP, at, au, bQ, bR, bS, g, bT, bU, bV, J, K int32
	var av, L, aw, ax, ay, az, aA, bW, s, bX, bY, d, bZ, z, b0, b1 int32
	var b2, h, b3, N, b4, A, b5, e, O, P, b6, Q, b7, b8, B, R int32
	var S, T, U, V, aB, b9, aC, t, aD, aE, ca, aF, aG, l, aH, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, W, aI, X, aJ, cn int32
	var co, cp, aK, cq, cr, cs, ct, cu, cv, aL, aM, n, aN, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, Y, aO, Z, aP, cI, cJ, cK int32
	var aQ, cL, cM, C, aR, cN, aS, D, f, aT, cO, aU, aa, cP, u, cQ int32
	var cR, aV, ab, E, ac, aW, ad, aX, cS, F, cT, cU, ae, v, aY, cV int32
	var af, aZ, a0, ag, cW, cX, cY, cZ, c0, ah, c1, c2, i, a1, a2, c3 int32
	var a3, a4, a5, a6, c4, c5, c6, c7, c8, c9, da, db, a7, a8, o, a9 int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, ai, ba, aj, bb int32
	var do, dp, dq, bc, dr, ds, p, bd, dt, w, du, j, be, bf, bg, bh int32
	var ak, bi, dv, G, bj, dw, dx, bk, dy, dz, dA, dB, bl, dC, dD, bm int32
	var bn, al, am, dE, dF, an, bo, dG, bp, ao, bq, dH, dI, dJ, br, dK int32
	var dL, bs, dM, dN, dO, dP, bt, dQ, dR, x, dS, dT, dU, dV, bu, bv int32
	var q, bw, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, ap, bx int32
	var aq, by, d8, d9, ea, bz, eb, ec, ed, ee, ef, eg, eh, ei, H, ej int32
	var ek, el int32
	var k, ar int64
	r = 0
	bA = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	c = m.T0[bA].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if c == 0 {
		goto v
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bJ
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bK
	if I == -1 {
		goto w
	}
	as = I
x:
	if as == 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bO != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bP != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if at == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bQ != 5 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	g = m.T0[bS].(func(*base.Module, int32) int32)(m, bR<<2)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if g != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	H = 0
	m.StepsLeft = b - 1
	Fn5484(m, H, H, H, 14, H)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
j:
	ek = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[ek].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	y = 0
	m.StepsLeft = b - 1
	Fn5484(m, y, y, y, 14, y)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	eh = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[eh].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto j
l:
	ef = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[ef].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto k
m:
	dS = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dS].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if x <= 0 {
		goto n
	}
	bu = x & 3
	bv = 0
	if 4 <= uint32(x) {
		goto A
	}
	bx = bv
B:
	aq = d + bx<<2
	by = bu
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	d9 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[d9].(func(*base.Module, int32))(m, d8)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bz = by - 1
	if bz != 0 {
		aq = aq + 4
		by = bz
		goto C
	}
n:
	eb = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[eb].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[ed].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	x = f
	goto m
b:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ar
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b - 1
	bL = Fn5065(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL < 0 {
		goto z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = bN
	goto x
o:
	dQ = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dQ].(func(*base.Module, int32))(m, bt)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bo != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	dO = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dO].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bt = h
	goto o
g:
	dE = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dE].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	an = am
	goto f
y:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < bU {
		goto F
	}
	s = r
G:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	d = m.T0[bY].(func(*base.Module, int32) int32)(m, bX<<2)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if d == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	h = m.T0[b2].(func(*base.Module, int32) int32)(m, b1<<2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if h != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	A = 0
	m.StepsLeft = b - 1
	Fn5484(m, A, A, A, 14, A)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto l
F:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = bV
	K = g
	av = r
	L = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if aw != 0 {
		goto K
	}
	ax = -1
L:
	*(*int32)(unsafe.Add(a, uint32(K))) = ax
	ay = 4
	az = L + base.B2i32(aw != 0)
	aA = av + 1
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aA < bW {
		J = J + ay
		K = K + ay
		av = aA
		L = az
		goto J
	}
	s = az
	goto G
K:
	ax = L
	goto L
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	z = 0
	m.StepsLeft = b - 1
	Fn5484(m, z, z, z, 14, z)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto k
p:
	aT = s + 1
	cO = base.I32_div_u_s(int32(-1), D)
	if uint32(int32(uint32(cO)>>2)) < uint32(aT) {
		goto e
	}
	aU = aT * D
	if 1000000000 < uint32(aU) {
		goto e
	}
	aa = aU << 2
	cP = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	u = m.T0[cP].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	if aa != 0 {
		goto M
	}
N:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < cR {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	bm = 0
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn != 0 {
		al = bn
		am = bm
		goto g
	}
	an = bm
	goto f
P:
	e = N
	O = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O << 2
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P+b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if b7 != 5 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if b8 != 2 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if 0 < e {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(h+P))) = e
	m.StepsLeft = b - 1
	aE = Fn5022(m, B)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+e<<2))) = aE
	if aE != 0 {
		goto T
	}
	if e <= 0 {
		goto r
	}
	aF = e & 3
	aG = 0
	if 4 <= uint32(e) {
		goto U
	}
	aI = aG
V:
	X = d + aI<<2
	aJ = aF
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	co = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[co].(func(*base.Module, int32))(m, cn)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aK = aJ - 1
	if aK != 0 {
		X = X + 4
		aJ = aK
		goto W
	}
r:
	cq = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto l
I:
	N = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N < b4 {
		goto P
	}
	D = 1
	f = N
	goto p
X:
	aS = C + 1
	if aS == 0 {
		x = -1
		goto m
	}
	D = aS
	f = C
	goto p
s:
	aR = O + 1
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aR < cN {
		e = C
		O = aR
		goto Q
	}
	goto X
T:
	C = e + 1
	goto s
q:
	cs = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cs].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if e <= 0 {
		goto t
	}
	aL = e & 3
	aM = 0
	if 4 <= uint32(e) {
		goto Y
	}
	aO = aM
Z:
	Z = d + aO<<2
	aP = aL
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	cJ = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cJ].(func(*base.Module, int32))(m, cI)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aQ = aP - 1
	if aQ != 0 {
		Z = Z + 4
		aP = aQ
		goto aa
	}
t:
	cL = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cL].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto j
R:
	R = d
	S = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	if T == B {
		goto ac
	}
	if T == 0 {
		goto ad
	}
	if B == 0 {
		goto ae
	}
	U = T
	V = B
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aB != b9 {
		goto ag
	}
	aC = 1
	if aB != 0 {
		U = U + aC
		V = V + aC
		goto af
	}
	t = 1
c:
	if t != 0 {
		goto ah
	}
	aD = S + 1
	if e != aD {
		R = R + 4
		S = aD
		goto ab
	}
	goto S
ac:
	t = 1
	goto c
ad:
	t = 0
	goto c
ae:
	t = 0
	goto c
ag:
	t = 0
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(h+P))) = S
	C = e
	goto s
U:
	l = d
	aH = aG
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	cc = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32))(m, cb)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cf = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cf].(func(*base.Module, int32))(m, ce)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l+8)))
	ci = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[ci].(func(*base.Module, int32))(m, ch)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cl = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cl].(func(*base.Module, int32))(m, ck)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	W = aH + 4
	if e&2147483644 != W {
		l = l + 16
		aH = W
		goto ai
	}
	if aF == 0 {
		goto r
	}
	aI = W
	goto V
Y:
	n = d
	aN = aM
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	cx = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cx].(func(*base.Module, int32))(m, cw)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cA = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32))(m, cz)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cD = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cD].(func(*base.Module, int32))(m, cC)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n+12)))
	cG = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32))(m, cF)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Y = aN + 4
	if e&2147483644 != Y {
		n = n + 16
		aN = Y
		goto aj
	}
	if aL == 0 {
		goto t
	}
	aO = Y
	goto Z
M:
	base.MemoryFill(m, u, int32(0), aa)
	goto N
O:
	aV = f * s
	ab = aV << 2
	E = 0
	ac = r
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = ac << 2
	ad = *(*int32)(unsafe.Add(a, uint32(g+aW)))
	if ad == -1 {
		j = E
		goto h
	}
	aX = u + D*ad<<2
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(cS+aW)))
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if cU <= 0 {
		j = E
		goto h
	}
	ae = 4
	v = E
	aY = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(F)+28))
	af = cV + ae
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if aZ < 0 {
		p = v
		goto d
	}
	a0 = af - 4
	ag = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ag == 0 {
		p = v
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	cX = *(*int32)(unsafe.Add(a, uint32(h+cW<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(ag)+60))
	if base.B2i32(cY == 0)|v != 0 {
		goto am
	}
	if f == 0 {
		goto i
	}
	cZ = base.I32_div_u_s(int32(-1), f)
	if base.B2i32(uint32(int32(uint32(cZ)>>2)) < uint32(s))|base.B2i32(1000000000 < uint32(aV)) != 0 {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	ah = m.T0[c0].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if ah == 0 {
		goto i
	}
	if ab != 0 {
		goto an
	}
ao:
	c2 = *(*int32)(unsafe.Add(a, uint32(af)))
	i = ah
	a1 = c2
ap:
	a2 = 2
	c3 = *(*int32)(unsafe.Add(a, uint32(g+a1<<(uint(a2)%32))))
	a3 = c3 + 1
	a4 = cX << (uint(a2) % 32)
	a5 = aX + a4 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = a3
	if i == 0 {
		goto ar
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a0)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+60))
	*(*int32)(unsafe.Add(a, uint32(i+f*ad<<2+a4))) = ds
	p = i
d:
	bd = aY + 1
	dt = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if bd < dt {
		ae = ae + 20
		v = p
		aY = bd
		goto al
	}
	j = p
h:
	be = ac + 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if be < bf {
		E = j
		ac = be
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg == 0 {
		an = j
		goto f
	}
	if bf <= 0 {
		al = bg
		am = j
		goto g
	}
	bh = 0
	ak = bh
	bi = bh
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(dv+ak)))
	if G != 0 {
		goto at
	}
au:
	bl = bi + 1
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bl < dC {
		ak = ak + 4
		bi = bl
		goto as
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = dD
	am = j
	goto g
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	w = 0
	m.StepsLeft = b - 1
	Fn5484(m, w, w, w, 14, w)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	j = w
	goto h
i:
	goto av
am:
	i = v
	a1 = aZ
	goto ap
an:
	base.MemoryFill(m, ah, int32(0), ab)
	goto ao
aq:
	if a3 == a6 {
		p = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if i != 0 {
		goto aw
	}
ax:
	c6 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[c8].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if f <= 0 {
		goto u
	}
	a7 = f & 3
	a8 = 0
	if 4 <= uint32(f) {
		goto ay
	}
	ba = a8
az:
	aj = d + ba<<2
	bb = a7
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(aj)))
	dp = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dp].(func(*base.Module, int32))(m, do)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bc = bb - 1
	if bc != 0 {
		aj = aj + 4
		bb = bc
		goto aA
	}
u:
	bt = d
	goto o
aw:
	c4 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[c4].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto ax
ay:
	o = d
	a9 = a8
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)))
	dd = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dd].(func(*base.Module, int32))(m, dc)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dg = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dg].(func(*base.Module, int32))(m, df)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(o+8)))
	dj = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dj].(func(*base.Module, int32))(m, di)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(o+12)))
	dm = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dm].(func(*base.Module, int32))(m, dl)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ai = a9 + 4
	if f&-4 != ai {
		o = o + 16
		a9 = ai
		goto aB
	}
	if a7 == 0 {
		goto u
	}
	ba = ai
	goto az
ar:
	p = 0
	goto d
at:
	bj = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if bj != 0 {
		goto aC
	}
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(G)+40))
	if bk != 0 {
		goto aE
	}
aF:
	dA = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dA].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto au
aC:
	dw = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dw].(func(*base.Module, int32))(m, bj)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aD
aE:
	dy = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dy].(func(*base.Module, int32))(m, bk)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto aF
D:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < dG {
		goto aG
	}
	bs = bo
aH:
	dM = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dM].(func(*base.Module, int32))(m, bs)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto E
aG:
	bp = 0
	ao = bp
	bq = bp
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+ao)))
	m.StepsLeft = b - 1
	Fn5066(m, dI)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	br = bq + 1
	dK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br < dK {
		ao = ao + 4
		bq = br
		goto aI
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = dL
	goto aH
A:
	q = d
	bw = bv
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q)))
	dX = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dX].(func(*base.Module, int32))(m, dW)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	d0 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[d0].(func(*base.Module, int32))(m, dZ)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	d3 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[d3].(func(*base.Module, int32))(m, d2)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	d6 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[d6].(func(*base.Module, int32))(m, d5)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ap = bw + 4
	if x&2147483644 != ap {
		q = q + 16
		bw = ap
		goto aJ
	}
	if bu == 0 {
		goto n
	}
	bx = ap
	goto B
}
func Fn5067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dp, n, dq, dr, b1, ds, aR, dt, du, b2, e, H, I, X, Y int32
	var c, aS, Z, aa, dv, dw, dx, dy, b3, dz, b4, dA, dB, dC, d, f int32
	var Q, h, o, p, dD, q, dE, bj, b5, dF, b6, b7, b8, g, u, dG int32
	var J, bk, am, aT, aU, dH, dI, dJ, b9, dK, bl, dL, ca, dM, dN, cb int32
	var dO, cc, dP, bm, r, cd, bn, bo, dQ, bp, ce, bq, dR, an, dS, dT int32
	var dU, dV, dW, br, cf, aV, cg, dX, bs, dY, ch, dZ, bt, ao, d0, ab int32
	var aW, d1, d2, d3, d4, bu, aX, ci, d5, d6, cj, d7, ck, ap, d8, aY int32
	var d9, cl, aZ, aq, ar, bv, cm, ea, bw, eb, ec, cn, co, cp, cq, ed int32
	var cr, cs, bx, ct, cu, cv, ee, C, ac, as, K, by, at, ef, eg, a0 int32
	var v, eh, ei, cw, au, ej, a1, ek, cx, a2, av, aw, cy, bz, cz, el int32
	var bA, em, en, cA, cB, cC, cD, a3, a4, bB, bC, L, bD, ax, a5, a6 int32
	var eo, ep, eq, cE, er, bE, es, cF, et, eu, cG, ev, cH, ew, bF, s int32
	var cI, cJ, bG, bH, ex, bI, cK, bJ, ey, ay, ez, eA, eB, eC, eD, bK int32
	var cL, a7, cM, eE, bL, eF, cN, eG, bM, az, eH, ad, eI, eJ, eK, eL int32
	var cO, cP, cQ, cR, aA, aB, cS, a8, bN, a9, cT, eM, bO, cU, cV, eN int32
	var t, D, E, N, R, aC, eO, cW, eP, eQ, cX, aD, eR, ba, eS, cY int32
	var bb, aE, aF, bP, cZ, eT, bQ, eU, eV, c0, c1, c2, c3, aG, aH, bR int32
	var bS, bT, c4, c5, c6, eW, w, x, y, z, A, c7, bU, eX, c8, c9 int32
	var da, eY, eZ, e0, db, e1, e2, bV, aI, aJ, bW, bc, bd, bX, be, e3 int32
	var F, B, ae, O, aK, bf, bg, bh, aL, aM, dc, dd, de, df, S, T int32
	var af, U, ag, V, ah, ai, l, i, j, k, P, W, aN, aj, aO, aP int32
	var dg, dh, di, bi, dj, e4, e5, dk, e6, e7, bY, dl, dm, e8, e9, fa int32
	var fb, bZ, b0, dn, aQ, fc, fd, do, ak, al int32
	G = 0
	dp = m.G0
	n = dp - 16
	m.G0 = n
	if base.B2i32(l0 == G)|base.B2i32(l1 == G) != 0 {
		ak = -1
		al = n
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b1 <= 0 {
		e = G
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	aR = m.T0[ds].(func(*base.Module, int32) int32)(m, b1<<2)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	if aR == 0 {
		goto V
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b2 = du << 2
	if b2 == 0 {
		e = aR
		goto x
	}
	base.MemoryFill(m, aR, int32(0), b2)
	e = aR
x:
	H = G
	I = G
	X = 0
	Y = G
	c = dr
	aS = G
	Z = G
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	if c == aa {
		goto X
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aS))))
	if dv != 0 {
		goto Y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if dw == 2 {
		l = H
		i = I
		j = aa
		k = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1
	if e != 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dx <= X {
		F = H
		B = I
		ae = Y
		O = Z
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b3 = dy + X*20
	dz = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if dz < 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	dA = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if dA != 0 {
		F = H
		B = I
		ae = Y
		O = Z
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if dB <= 0 {
		F = H
		B = I
		ae = Y
		O = Z
		goto k
	}
o:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dC <= X {
		goto Z
	}
	d = H
	f = I
	Q = X
	h = Y
	o = aS
	p = Z
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = dD + Q*20
	dE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dE < 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 0 <= bj {
		goto ab
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if g == 0 {
		goto ac
	}
	u = l1 + o
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dG != 0 {
		goto ad
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eK != 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 0 < eL {
		goto y
	}
	w = d
	x = f
	y = h
	z = o
	A = p
e:
	c7 = 1
	bU = Q + c7
	eX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bU < eX {
		d = w
		f = x
		Q = bU
		h = y
		o = z
		p = A
		goto aa
	}
	bV = c7
	aI = w
	aJ = x
	bW = bU
	bc = aa
	bd = y
	bX = z
	be = A
z:
	if bW == 0 {
		goto ae
	}
af:
	if bV == 0 {
		l = aI
		i = aJ
		j = bc
		k = c
		goto a
	}
	F = aI
	B = aJ
	ae = bd
	O = be
k:
	if ae <= 0 {
		goto ag
	}
	aK = ae - 1
	bf = B + aK<<4
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bf)))
	aM = 0
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dc <= aM {
		S = F
		T = B
		af = bg
		U = aM
		ag = aK
		V = aL
		ah = bh
		ai = O
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if dd == 0 {
		goto ah
	}
	if e == 0 {
		S = F
		T = B
		af = bg
		U = aM
		ag = aK
		V = aL
		ah = bh
		ai = O
		goto g
	}
	de = dc << 2
	if de == 0 {
		S = F
		T = B
		af = bg
		U = aM
		ag = aK
		V = aL
		ah = bh
		ai = O
		goto g
	}
	base.MemoryCopy(m, e, dd, de)
	S = F
	T = B
	af = bg
	U = aM
	ag = aK
	V = aL
	ah = bh
	ai = O
g:
	if U == 0 {
		H = S
		I = T
		X = af
		Y = ag
		c = V
		aS = ah
		Z = ai
		goto W
	}
	l = S
	i = T
	j = U
	k = V
a:
	if i == 0 {
		bZ = j
		b0 = e
		dn = k
		aQ = n
		goto ai
	}
	P = l
	W = i
	aN = j
	aj = e
	aO = k
	aP = n
l:
	dg = 0
	if base.B2i32(aj == dg)|base.B2i32(P <= dg) != 0 {
		goto p
	}
	dh = 0
	if P != 1 {
		goto aj
	}
	dl = dh
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(W+dl<<4)+12))
	if dm == 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[e8].(func(*base.Module, int32))(m, dm)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto b
	}
p:
	fa = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[fa].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	bZ = aN
	b0 = aj
	dn = aO
	aQ = aP
ai:
	if dn == 0 {
		goto al
	}
	if b0 != 0 {
		goto am
	}
an:
	do = 1
	switch bZ + do {
	case 0:
		goto ao
	case 1:
		ak = do
		al = aQ
		goto f
	default:
	}
	ak = bZ
	al = aQ
f:
	m.G0 = al + 16
	m.StepsLeft = b
	return ak
b:
	m.StepsLeft = b
	return 0
V:
	ak = -5
	al = n
	goto f
ap:
	l = aG
	i = aH
	j = -4
	k = c
	goto a
X:
	l = H
	i = I
	j = aa
	k = 0
	goto a
A:
	goto ap
B:
	S = aG
	T = aH
	af = db
	U = aa
	ag = bR
	V = e0
	ah = df
	ai = bS
	goto g
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1
	goto o
Z:
	bV = 1
	aI = H
	aJ = I
	bW = X
	bc = aa
	bd = Y
	bX = aS
	be = Z
	goto z
q:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eY+eZ<<2)))
	db = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if e1 == db {
		df = N
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	df = e2 + N
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(e+da<<2))) = 0
	goto q
aq:
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6 + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 1193046 <= uint32(c9) {
		goto q
	}
	da = c9
	goto C
ar:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 1193046 <= uint32(c8) {
		goto q
	}
	if e != 0 {
		da = c8
		goto C
	}
	l = aG
	i = aH
	j = -4
	k = c
	goto a
h:
	eO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if eO != 1 {
		goto as
	}
at:
	if 10000000 < R {
		goto au
	}
	if E < t {
		goto av
	}
	if t <= 0 {
		goto aw
	}
	if 134217727 < uint32(t) {
		goto ax
	}
	cX = 1
	aD = int32(uint32(t+cX)>>(uint(cX)%32)) + t
ay:
	eR = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	ba = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, D, aD<<4)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	if ba == 0 {
		goto az
	}
	cY = (aD - E) << 4
	if cY == 0 {
		bb = aD
		aE = ba
		goto D
	}
	base.MemoryFill(m, ba+E<<4, int32(0), cY)
	bb = aD
	aE = ba
D:
	aF = aE + E<<4
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bP <= 0 {
		goto E
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if cZ != 0 {
		goto aA
	}
	eT = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	bQ = m.T0[eT].(func(*base.Module, int32) int32)(m, bP<<2)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bQ
	if bQ == 0 {
		goto aB
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c0 = bQ
	c1 = eV
aC:
	c2 = c1 << 2
	if c2 == 0 {
		goto E
	}
	base.MemoryCopy(m, c0, e, c2)
E:
	c3 = 1
	aG = bb
	aH = aE
	bR = E + c3
	bS = R + c3
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bT < 0 {
		goto ar
	}
	if e == 0 {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c4 == 0 {
		goto A
	}
	c5 = e + bT<<2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	eW = *(*int32)(unsafe.Add(a, uint32(c4+bT<<3)+4))
	if c6 < eW {
		goto aq
	}
	w = aG
	x = aH
	y = bR
	z = N
	A = bS
	goto e
ab:
	if e == 0 {
		goto aE
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e+bj<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b6 = dF + bj<<3
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b5 < b7 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b8 < b5 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	t = d
	D = f
	E = h
	N = o
	R = p
	aC = base.B2i32(b8 != b7)
	goto h
aE:
	l = d
	i = f
	j = -4
	k = c
	goto a
F:
	eM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eM <= cS {
		goto aF
	}
	bO = 0
aG:
	if bO <= 0 {
		F = aA
		B = aB
		ae = a8
		O = a9
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 <= cU {
		goto aH
	}
aI:
	if bO != 1 {
		w = aA
		x = aB
		y = a8
		z = bN
		A = a9
		goto e
	}
	t = aA
	D = aB
	E = a8
	N = bN
	R = a9
	aC = aW
	goto h
G:
	aA = C
	aB = ac
	cS = as
	a8 = K
	bN = by
	a9 = at
	cT = 1
	goto F
H:
	l = C
	i = ac
	j = cR
	k = bu
	goto a
I:
	cR = -5
	goto H
y:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cQ
	t = d
	D = f
	E = h
	N = o
	R = p
	aC = cQ
	goto h
J:
	bV = cP
	aI = d
	aJ = f
	bW = Q
	bc = -4
	bd = h
	bX = o
	be = p
	goto z
ac:
	cP = 0
	goto J
aJ:
	cO = 0
	if cO <= ab {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	cP = cO
	goto J
ad:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 4
	J = n + 12
	bk = 0
	if base.B2i32(u == bk)|base.B2i32(J == bk) == bk {
		goto aK
	}
	if J == 0 {
		goto aL
	}
c:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
aL:
	bm = -1
K:
	r = bm
r:
	if r < 0 {
		goto aM
	}
	cd = 0
	if r <= 255 {
		goto aN
	}
	if base.B2i32(uint32(r) < 55296)|base.B2i32(uint32(r-57344) < 8190)|base.B2i32(uint32(r-65536) <= 1048575) != 0 {
		goto s
	}
	ab = -1
m:
	switch ab {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
		goto aJ
	}
aK:
	am = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aT = am & 255
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 0 <= am {
		goto aQ
	}
	if aU < 2 {
		goto c
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	if -65 < dH {
		goto c
	}
	if uint32(am) <= 4294967263 {
		goto aR
	}
	if aU == 2 {
		goto c
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	if -65 < dJ {
		goto c
	}
	if uint32(am) <= 4294967279 {
		goto aS
	}
	if uint32(aU) < 4 {
		goto c
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(u)+3)))
	if -65 < dM {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 4
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	cb = aT<<18&1835008 | dN&63<<12
	if uint32(cb-1114112) < 4293918720 {
		goto c
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	cc = 63
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	r = dO&cc | dP&cc<<6 | cb
	goto r
aQ:
	if aU <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	r = aT
	goto r
aR:
	if uint32(am) < 4294967234 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	r = aT<<6&1984 | dI&63
	goto r
aS:
	*(*int32)(unsafe.Add(a, uint32(J))) = 3
	b9 = aT << 12 & 61440
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bl = b9 | dK&63<<6
	if uint32(bl) < 2048 {
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ca = bl | dL&63
	if uint32(bl) < 55296 {
		bm = ca
		goto K
	}
	if uint32(b9) < 57344 {
		goto c
	}
	bm = ca
	goto K
aM:
	l = d
	i = f
	j = -7
	k = c
	goto a
aO:
	eI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eI != 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if eJ <= 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	goto y
aP:
	aW = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d1 < aW {
		t = d
		D = f
		E = h
		N = o
		R = p
		aC = aW
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if d2 <= 0 {
		t = d
		D = f
		E = h
		N = o
		R = p
		aC = aW
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d3+d4<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 <= aX {
		goto aT
	}
aU:
	cj = Q + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d7 <= cj {
		goto aV
	}
	if 10000000 < p {
		goto aW
	}
	if h < d {
		goto aX
	}
	if d <= 0 {
		goto aY
	}
	if 134217727 < uint32(d) {
		goto aZ
	}
	ck = 1
	ap = int32(uint32(d+ck)>>(uint(ck)%32)) + d
a0:
	d8 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	aY = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, f, ap<<4)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	if aY == 0 {
		goto a1
	}
	cl = (ap - h) << 4
	if cl == 0 {
		aZ = ap
		aq = aY
		goto L
	}
	base.MemoryFill(m, aY+h<<4, int32(0), cl)
	aZ = ap
	aq = aY
L:
	ar = aq + h<<4
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bv <= 0 {
		goto M
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if cm != 0 {
		goto a2
	}
	ea = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	bw = m.T0[ea].(func(*base.Module, int32) int32)(m, bv<<2)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bw
	if bw == 0 {
		goto a3
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cn = bw
	co = ec
a4:
	cp = co << 2
	if cp == 0 {
		goto M
	}
	base.MemoryCopy(m, cn, e, cp)
M:
	cq = 1
	ed = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cr = aZ
	cs = aq
	bx = ed
	ct = h + cq
	cu = p + cq
a5:
	if 0 <= bx {
		goto a6
	}
a7:
	C = cr
	ac = cs
	as = 1
	K = ct
	by = o
	at = cu
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if as == ef {
		goto G
	}
	eg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a0 = eg + by
	v = l1 + a0
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if eh == 0 {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if as < ei {
		goto a9
	}
	if 10000000 < at {
		cR = -6
		goto H
	}
	if K < C {
		goto ba
	}
	if C <= 0 {
		goto bb
	}
	if 134217727 < uint32(C) {
		goto I
	}
	cw = 1
	au = int32(uint32(C+cw)>>(uint(cw)%32)) + C
bc:
	ej = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	a1 = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, ac, au<<4)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto b
	}
	if a1 == 0 {
		goto I
	}
	cx = (au - K) << 4
	if cx == 0 {
		a2 = au
		av = a1
		goto N
	}
	base.MemoryFill(m, a1+K<<4, int32(0), cx)
	a2 = au
	av = a1
N:
	aw = av + K<<4
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(aw))) = bu
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bz <= cy {
		goto O
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if cz != 0 {
		goto bd
	}
	el = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	bA = m.T0[el].(func(*base.Module, int32) int32)(m, bz<<2)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bA
	if bA == 0 {
		goto be
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cA = bA
	cB = en
bf:
	cC = cB << 2
	if cC == 0 {
		goto O
	}
	base.MemoryCopy(m, cA, e, cC)
O:
	cD = 1
	a3 = a2
	a4 = av
	bB = K + cD
	bC = at + cD
bg:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 4
	L = n + 12
	bD = 0
	if base.B2i32(v == bD)|base.B2i32(L == bD) == bD {
		goto bh
	}
	if L == 0 {
		goto bi
	}
d:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
bi:
	bF = -1
P:
	s = bF
t:
	if s < 0 {
		goto bj
	}
	cI = as + 1
	cJ = 0
	if s <= 255 {
		goto bk
	}
	if base.B2i32(uint32(s) < 55296)|base.B2i32(uint32(s-57344) < 8190)|base.B2i32(uint32(s-65536) <= 1048575) != 0 {
		goto u
	}
	ad = -1
n:
	if ad == 1 {
		C = a3
		ac = a4
		as = cI
		K = bB
		by = a0
		at = bC
		goto a8
	}
	aA = a3
	aB = a4
	cS = cI
	a8 = bB
	bN = a0
	a9 = bC
	cT = ad
	goto F
bl:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ab = base.B2i32(r == d0)
	goto m
i:
	ab = ao
	goto m
s:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bn-100) < 37 {
		goto Q
	}
	switch bn - 1 {
	case 0, 3, 4:
		ao = -1
		goto i
	case 1:
		goto bl
	case 2:
		goto bm
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto Q
	default:
		bt = cd
	}
R:
	ao = bt
	goto i
aN:
	if 31 < r {
		goto s
	}
	if base.B2i32(int32(1)<<(uint(r)%32)&9728 == 0)|base.B2i32(13 < uint32(r)) != 0 {
		ao = -1
		goto i
	}
	goto s
Q:
	bs = 0
	dY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	ch = Fn5099(m, bn, r, bs, bs, dY)
	a = m.M
	b = m.StepsLeft
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if dZ == bs {
		bt = ch
		goto R
	}
	bt = base.B2i32(ch == 0)
	goto R
bm:
	bo = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if dQ <= bo {
		ao = bo
		goto i
	}
	bp = bo
	ce = 0
	bq = cd
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)+56))
	an = *(*int32)(unsafe.Add(a, uint32(dR+bq)))
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	dT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(an)+16))
	m.StepsLeft = b - 1
	br = Fn5099(m, dT, r, dU, dV, dW)
	a = m.M
	b = m.StepsLeft
	switch dS {
	case 0:
		goto bo
	default:
	case 2:
		goto bp
	}
	if br == 0 {
		aV = 1
		goto v
	}
	ab = 0
	goto m
bq:
	ao = aV
	goto i
v:
	cg = ce + 1
	dX = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if cg < dX {
		bp = aV
		ce = cg
		bq = bq + 4
		goto bn
	}
	goto bq
bo:
	if br != 0 {
		goto br
	}
	cf = bp
bs:
	aV = cf
	goto v
bp:
	if br == 0 {
		aV = bp
		goto v
	}
	ab = 0
	goto m
br:
	cf = 1
	goto bs
aT:
	if e == 0 {
		goto bt
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ci == 0 {
		goto bu
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e+aX<<2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ci+aX<<3)+4))
	if d6 <= d5 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	goto aU
bt:
	l = d
	i = f
	j = -4
	k = c
	goto a
bu:
	l = d
	i = f
	j = -4
	k = c
	goto a
aV:
	cr = d
	cs = f
	bx = aX
	ct = h
	cu = p
	goto a5
aW:
	l = d
	i = f
	j = -6
	k = c
	goto a
aX:
	aZ = d
	aq = f
	goto L
aY:
	ap = 4
	goto a0
aZ:
	l = d
	i = f
	j = -5
	k = c
	goto a
a1:
	l = d
	i = f
	j = -5
	k = c
	goto a
a2:
	cn = cm
	co = bv
	goto a4
a3:
	P = aZ
	W = aq
	aN = -5
	aj = e
	aO = c
	aP = n
	goto l
a6:
	cv = e + bx<<2
	ee = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ee + 1
	goto a7
a9:
	a3 = C
	a4 = ac
	bB = K
	bC = at
	goto bg
ba:
	a2 = C
	av = ac
	goto N
bb:
	au = 4
	goto bc
bd:
	cA = cz
	cB = bz
	goto bf
be:
	P = a2
	W = av
	aN = -5
	aj = e
	aO = bu
	aP = n
	goto l
bh:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	a5 = ax & 255
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 0 <= ax {
		goto bv
	}
	if a6 < 2 {
		goto d
	}
	eo = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	if -65 < eo {
		goto d
	}
	if uint32(ax) <= 4294967263 {
		goto bw
	}
	if a6 == 2 {
		goto d
	}
	eq = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	if -65 < eq {
		goto d
	}
	if uint32(ax) <= 4294967279 {
		goto bx
	}
	if uint32(a6) < 4 {
		goto d
	}
	et = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	if -65 < et {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 4
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	cG = a5<<18&1835008 | eu&63<<12
	if uint32(cG-1114112) < 4293918720 {
		goto d
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	cH = 63
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	s = ev&cH | ew&cH<<6 | cG
	goto t
bv:
	if a6 <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	s = a5
	goto t
bw:
	if uint32(ax) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	s = a5<<6&1984 | ep&63
	goto t
bx:
	*(*int32)(unsafe.Add(a, uint32(L))) = 3
	cE = a5 << 12 & 61440
	er = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bE = cE | er&63<<6
	if uint32(bE) < 2048 {
		goto d
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	cF = bE | es&63
	if uint32(bE) < 55296 {
		bF = cF
		goto P
	}
	if uint32(cE) < 57344 {
		goto d
	}
	bF = cF
	goto P
bj:
	l = a3
	i = a4
	j = -7
	k = c
	goto a
by:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ad = base.B2i32(s == eH)
	goto n
j:
	ad = az
	goto n
u:
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bG-100) < 37 {
		goto S
	}
	switch bG - 1 {
	case 0, 3, 4:
		az = -1
		goto j
	case 1:
		goto by
	case 2:
		goto bz
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto S
	default:
		bM = cJ
	}
T:
	az = bM
	goto j
bk:
	if 31 < s {
		goto u
	}
	if base.B2i32(int32(1)<<(uint(s)%32)&9728 == 0)|base.B2i32(13 < uint32(s)) != 0 {
		az = -1
		goto j
	}
	goto u
S:
	bL = 0
	eF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	cN = Fn5099(m, bG, s, bL, bL, eF)
	a = m.M
	b = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if eG == bL {
		bM = cN
		goto T
	}
	bM = base.B2i32(cN == 0)
	goto T
bz:
	bH = 0
	ex = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if ex <= bH {
		az = bH
		goto j
	}
	bI = bH
	cK = 0
	bJ = cJ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(ey+bJ)))
	ez = *(*int32)(unsafe.Add(a, uint32(ay)))
	eA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	m.StepsLeft = b - 1
	bK = Fn5099(m, eA, s, eB, eC, eD)
	a = m.M
	b = m.StepsLeft
	switch ez {
	case 0:
		goto bB
	default:
	case 2:
		goto bC
	}
	if bK == 0 {
		a7 = 1
		goto w
	}
	ad = 0
	goto n
bD:
	az = a7
	goto j
w:
	cM = cK + 1
	eE = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if cM < eE {
		bI = a7
		cK = cM
		bJ = bJ + 4
		goto bA
	}
	goto bD
bB:
	if bK != 0 {
		goto bE
	}
	cL = bI
bF:
	a7 = cL
	goto w
bC:
	if bK == 0 {
		a7 = bI
		goto w
	}
	ad = 0
	goto n
bE:
	cL = 1
	goto bF
aF:
	bO = cT
	goto aG
aH:
	if e != 0 {
		cV = e + cU<<2
		eN = *(*int32)(unsafe.Add(a, uint32(cV)))
		*(*int32)(unsafe.Add(a, uint32(cV))) = eN - 1
		goto aI
	}
	l = aA
	i = aB
	j = -4
	k = c
	goto a
U:
	aG = t
	aH = D
	bR = E
	bS = R
	goto aD
as:
	cW = 0
	eP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if base.B2i32(aC == cW)|base.B2i32(eP < cW) != 0 {
		goto U
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eQ <= Q+1 {
		goto U
	}
	goto at
au:
	l = t
	i = D
	j = -6
	k = c
	goto a
av:
	bb = t
	aE = D
	goto D
aw:
	aD = 4
	goto ay
ax:
	l = t
	i = D
	j = -5
	k = c
	goto a
az:
	l = t
	i = D
	j = -5
	k = c
	goto a
aA:
	c0 = cZ
	c1 = bP
	goto aC
aB:
	P = bb
	W = aE
	aN = -5
	aj = e
	aO = c
	aP = n
	goto l
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e3 != 0 {
		S = aI
		T = aJ
		af = 0
		U = bc
		ag = bd
		V = c
		ah = bX
		ai = be
		goto g
	}
	goto af
ag:
	l = F
	i = B
	j = -1
	k = c
	goto a
ah:
	P = F
	W = B
	aN = -4
	aj = e
	aO = aL
	aP = n
	goto l
aj:
	di = dh
	bi = W + 28
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bi-16)))
	if dj != 0 {
		goto bH
	}
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dk != 0 {
		goto bJ
	}
bK:
	bY = di + 2
	if P&-2 != bY {
		di = bY
		bi = bi + 32
		goto bG
	}
	if P&1 == 0 {
		goto p
	}
	dl = bY
	goto ak
bH:
	e4 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[e4].(func(*base.Module, int32))(m, dj)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto b
	}
	goto bI
bJ:
	e6 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[e6].(func(*base.Module, int32))(m, dk)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto b
	}
	goto bK
al:
	ak = -4
	al = aQ
	goto f
am:
	fc = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[fc].(func(*base.Module, int32))(m, b0)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto b
	}
	goto an
ao:
	ak = 0
	al = aQ
	goto f
}
func Fn5174(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, f, g, w, x, c, j, d, k, e, y, l, n, h, o int32
	var z, p, A, B, q, C, D, r, E, F, s, G, H, t, I, J int32
	var u, K, L, N, O int32
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto h
	}
	f = 0
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if l0 != w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5400(m, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto c
	}
	if f != 0 {
		goto j
	}
	p = c
k:
	A = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if q != 0 {
		goto l
	}
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if r != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if s != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t != 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u != 0 {
		goto t
	}
d:
	N = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(i)+80))
	f = v
	goto i
a:
	m.StepsLeft = b
	return
j:
	j = -1
	if c == 0 {
		h = j
		goto e
	}
	d = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		h = j
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k != 0 {
		goto v
	}
w:
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if n != 0 {
		d = n
		goto u
	}
	h = 0
e:
	o = h
x:
	if o != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = z
	goto k
v:
	e = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(e+20) {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(uint32(y) < uint32(c)) {
		o = 1
		goto x
	}
z:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		e = l
		goto y
	}
	goto w
l:
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto m
n:
	E = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto o
p:
	G = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto q
r:
	I = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto s
t:
	K = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5394(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, C, i, D, E, F, G, n, c, d, o, e, H, I, J, K int32
	var j, L, f, p, g, q, h, N, r, s, k, t, O, u, P, Q int32
	var v, R, S, w, T, U, x, V, y, W, z, X, A, Y, B, Z int32
	var aa, ab int32
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l != 0 {
		goto i
	}
	i = 0
j:
	D = *(*int32)(unsafe.Add(a, _consts[36]))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[37]))
	if E == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto d
	}
	if i != 0 {
		goto m
	}
	u = f
n:
	P = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if w != 0 {
		goto q
	}
r:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if x != 0 {
		goto s
	}
t:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if y != 0 {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if z != 0 {
		goto w
	}
x:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		goto y
	}
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B != 0 {
		goto A
	}
e:
	aa = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(l)+80))
	i = C
	goto j
a:
	m.StepsLeft = b
	return
k:
	c = n
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 3 <= uint32(o-15) {
		goto C
	}
D:
	if d != 0 {
		c = d
		goto B
	}
	goto l
C:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e != 0 {
		goto E
	}
F:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d != 0 {
		goto G
	}
H:
	if j != 0 {
		goto I
	}
J:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	m.StepsLeft = b - 1
	Fn5395(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto D
E:
	if o == 2 {
		goto K
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == I {
		goto L
	}
M:
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J != c {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto F
K:
	H = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if H != c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = d
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	goto M
G:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = d
	goto J
m:
	p = -1
	if f == 0 {
		k = p
		goto f
	}
	g = i
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		k = p
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if q != 0 {
		goto O
	}
P:
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if s != 0 {
		g = s
		goto N
	}
	k = 0
f:
	t = k
Q:
	if t != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = O
	goto n
O:
	h = q
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(h+20) {
		goto S
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(uint32(N) < uint32(f)) {
		t = 1
		goto Q
	}
S:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		h = r
		goto R
	}
	goto P
o:
	R = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
q:
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5102(m, x, 2890)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn5102(m, y, 2886)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5102(m, z, 2888)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn5178(m, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn5178(m, B)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5395(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, P, p, Q, R, q, S, T, U, V, W, X, Y, Z, aa, ab int32
	var r, ac, d, s, t, ad, ae, g, u, v, l, w, af, x, e, y int32
	var z, ag, ah, A, ai, aj, ak, al, c, B, h, C, i, am, D, E int32
	var n, F, an, G, ao, ap, f, aq, H, j, I, k, ar, J, K, o int32
	var L, as, N, at, au, av, aw int32
	if l0 != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return
h:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch O - 2 {
	case 0:
		goto j
	default:
	case 12:
		goto k
	case 15:
		goto l
	case 16:
		goto m
	}
	Y = *(*int32)(unsafe.Add(b, _consts[36]))
	if Y == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(b, _consts[37]))
	if Z == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if r != 0 {
		goto n
	}
	d = 0
o:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if t != 0 {
		goto p
	}
	g = s
q:
	u = 0
	if base.B2i32(int32(1)<<(uint(g)%32)&1572866 == u)|base.B2i32(20 < uint32(g)) == u {
		goto r
	}
	if g == 5 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if base.B2i32(c == 0)|base.B2i32(c == l0+44) != 0 {
		goto b
	}
	if d != 0 {
		goto s
	}
	G = c
t:
	ao = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[ao].(func(*base.Module, int32))(m, G)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch aq - 3 {
	case 0, 5:
		goto c
	default:
	}
	if d != 0 {
		goto u
	}
	N = f
v:
	at = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[at].(func(*base.Module, int32))(m, N)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	av = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[av].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto i
l:
	m.StepsLeft = a - 1
	Fn5174(m, l0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	Fn5399(m, l0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a
	return
m:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if p != 0 {
		goto w
	}
x:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q != 0 {
		goto y
	}
z:
	U = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn5394(m, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
w:
	Q = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[Q].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto x
y:
	S = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[S].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto z
n:
	ac = *(*int32)(unsafe.Add(b, uint32(r)+80))
	d = ac
	goto o
p:
	if s == 5 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5400(m, t)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = ae
	goto q
r:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if v != 0 {
		goto A
	}
B:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if x == 0 {
		goto b
	}
	e = x
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)))
	z = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if z != 0 {
		goto D
	}
E:
	A = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if A != 0 {
		goto F
	}
G:
	ak = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[ak].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if y != 0 {
		e = y
		goto C
	}
	goto b
A:
	l = v
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(l)+24))
	m.StepsLeft = a - 1
	Fn5399(m, l)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if w != 0 {
		l = w
		goto H
	}
	goto B
D:
	ag = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[ag].(func(*base.Module, int32))(m, z)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto E
F:
	ai = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[ai].(func(*base.Module, int32))(m, A)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto G
s:
	B = -1
	if c == 0 {
		n = B
		goto e
	}
	h = d
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		n = B
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if C != 0 {
		goto J
	}
K:
	E = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if E != 0 {
		h = E
		goto I
	}
	n = 0
e:
	F = n
L:
	if F != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	G = an
	goto t
J:
	i = C
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(i+20) {
		goto N
	}
	am = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if !(uint32(am) < uint32(c)) {
		F = 1
		goto L
	}
N:
	D = *(*int32)(unsafe.Add(b, uint32(i)))
	if D != 0 {
		i = D
		goto M
	}
	goto K
u:
	H = -1
	if f == 0 {
		o = H
		goto f
	}
	j = d
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		o = H
		goto f
	}
	I = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if I != 0 {
		goto P
	}
g:
	K = *(*int32)(unsafe.Add(b, uint32(j)+20))
	if K != 0 {
		j = K
		goto O
	}
	o = 0
f:
	L = o
Q:
	if L != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	N = as
	goto v
P:
	k = I
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(k+20) {
		goto S
	}
	ar = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if !(uint32(ar) < uint32(f)) {
		L = 1
		goto Q
	}
S:
	J = *(*int32)(unsafe.Add(b, uint32(k)))
	if J != 0 {
		k = J
		goto R
	}
	goto g
	goto g
}
func Fn5399(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, r, f, s, t, u, v, i, w, x, j, y, c, k, d, l int32
	var e, z, n, o, g, p, A, q, B, C, D, E int32
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return
g:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if h != 0 {
		goto i
	}
	f = 0
j:
	s = *(*int32)(unsafe.Add(b, _consts[36]))
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[37]))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if i == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if w == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5353(m, i, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j != 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto d
	}
	if f != 0 {
		goto m
	}
	q = c
n:
	B = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	r = *(*int32)(unsafe.Add(b, uint32(h)+80))
	f = r
	goto j
a:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn5400(m, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
m:
	k = -1
	if c == 0 {
		g = k
		goto e
	}
	d = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		g = k
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if l != 0 {
		goto p
	}
f:
	o = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if o != 0 {
		d = o
		goto o
	}
	g = 0
e:
	p = g
q:
	if p != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = A
	goto n
p:
	e = l
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(e+20) {
		goto s
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if !(uint32(z) < uint32(c)) {
		p = 1
		goto q
	}
s:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	if n != 0 {
		e = n
		goto r
	}
	goto f
	goto f
}
func Fn5400(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, am, e, E, F, an, ao, G, ap, aq, ar, as, H, at, f, g int32
	var l, I, u, v, n, w, x, y, J, K, L, N, O, P, c, o int32
	var z, Q, R, au, av, aw, ax, ay, az, h, S, A, T, aA, aB, i int32
	var U, d, V, p, W, q, aC, X, Y, B, Z, aD, aa, aE, aF, aG int32
	var C, ab, j, ac, ad, aH, aI, ae, aJ, aK, aL, aM, k, aN, af, r int32
	var ag, s, aO, ah, ai, D, aj, aP, ak, aQ, aR, aS, aT, al int32
	t = 0
	if l0 == t {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if am == 18 {
		goto m
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if H != 0 {
		goto n
	}
	f = t
o:
	g = l0
	l = t
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if I == 0 {
		O = g
		P = l
		goto e
	}
	v = g
	w = I
	y = l
	u = v
	n = w
	x = y
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if int32(1)<<(uint(J)%32)&25120 != 0 {
		goto q
	}
	K = 0
r:
	if K != 0 {
		O = u
		P = x
		goto e
	}
	L = x + 1
	N = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if N != 0 {
		v = n
		w = N
		y = L
		u = v
		n = w
		x = y
		goto p
	}
	c = n
	o = L
s:
	z = *(*int32)(unsafe.Add(b, uint32(c)+20))
	Q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	R = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch R - 9 {
	case 0, 4:
		goto t
	default:
	case 5:
		goto u
	}
	av = *(*int32)(unsafe.Add(b, _consts[36]))
	if av != 0 {
		goto v
	}
	h = R
w:
	if base.B2i32(int32(1)<<(uint(h)%32)&1572866 == 0)|base.B2i32(20 < uint32(h)) != 0 {
		i = h
		goto f
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if S == 0 {
		i = h
		goto f
	}
	A = S
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(A)+24))
	m.StepsLeft = a - 1
	Fn5399(m, A)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if T != 0 {
		A = T
		goto x
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = aB
f:
	if int32(1)<<(uint(i)%32)&1572898 != 0 {
		goto y
	}
	U = 0
z:
	if U == 0 {
		goto A
	}
	C = i
B:
	if base.B2i32(int32(1)<<(uint(C)%32)&1572866 == 0)|base.B2i32(20 < uint32(C)) != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if ab == 0 {
		goto g
	}
	j = ab
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(j)))
	ad = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if ad != 0 {
		goto D
	}
E:
	ae = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if ae != 0 {
		goto F
	}
G:
	aL = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[aL].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ac != 0 {
		j = ac
		goto C
	}
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if k == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch aN - 3 {
	case 0, 5:
		goto b
	default:
	}
	if f != 0 {
		goto H
	}
	ak = k
I:
	aQ = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[aQ].(func(*base.Module, int32))(m, ak)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	aS = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[aS].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
h:
	if Q != 0 {
		g = Q
		l = o
		goto d
	}
	al = 0
	if base.B2i32(o == al)|base.B2i32(z == al) == 0 {
		*(*int32)(unsafe.Add(b, uint32(z)+12)) = 0
		g = z
		l = o - 1
		goto d
	}
c:
	m.StepsLeft = a
	return
m:
	e = l0
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)))
	F = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if F != 0 {
		goto K
	}
L:
	G = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if G != 0 {
		goto M
	}
N:
	ar = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[ar].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if E != 0 {
		e = E
		goto J
	}
	goto c
K:
	an = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[an].(func(*base.Module, int32))(m, F)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		goto L
	}
a:
	m.StepsLeft = a
	return
M:
	ap = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[ap].(func(*base.Module, int32))(m, G)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto N
n:
	at = *(*int32)(unsafe.Add(b, uint32(H)+80))
	f = at
	goto o
e:
	c = O
	o = P
	goto s
q:
	K = base.B2i32(uint32(J) <= 14)
	goto r
u:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 0
	goto h
t:
	m.StepsLeft = a - 1
	Fn5402(m, c)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto h
v:
	aw = *(*int32)(unsafe.Add(b, _consts[37]))
	if aw != 0 {
		goto O
	}
P:
	az = *(*int32)(unsafe.Add(b, uint32(c)+4))
	h = az
	goto w
O:
	ax = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	m.T0[ax].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto P
y:
	U = base.B2i32(uint32(i) <= 20)
	goto z
A:
	d = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if base.B2i32(d == c+44)|base.B2i32(d == 0) != 0 {
		goto i
	}
	if f != 0 {
		goto Q
	}
	aa = d
R:
	aE = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[aE].(func(*base.Module, int32))(m, aa)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
i:
	aG = *(*int32)(unsafe.Add(b, uint32(c)+4))
	C = aG
	goto B
Q:
	V = -1
	if d == 0 {
		B = V
		goto j
	}
	p = f
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		B = V
		goto j
	}
	W = *(*int32)(unsafe.Add(b, uint32(p)+16))
	if W != 0 {
		goto T
	}
U:
	Y = *(*int32)(unsafe.Add(b, uint32(p)+20))
	if Y != 0 {
		p = Y
		goto S
	}
	B = 0
j:
	Z = B
V:
	if Z != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(b, uint32(c)+40))
	aa = aD
	goto R
T:
	q = W
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(q+20) {
		goto X
	}
	aC = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if !(uint32(aC) < uint32(d)) {
		Z = 1
		goto V
	}
X:
	X = *(*int32)(unsafe.Add(b, uint32(q)))
	if X != 0 {
		q = X
		goto W
	}
	goto U
D:
	aH = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[aH].(func(*base.Module, int32))(m, ad)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto E
F:
	aJ = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[aJ].(func(*base.Module, int32))(m, ae)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto G
H:
	af = -1
	if k == 0 {
		D = af
		goto k
	}
	r = f
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		D = af
		goto k
	}
	ag = *(*int32)(unsafe.Add(b, uint32(r)+16))
	if ag != 0 {
		goto Z
	}
l:
	ai = *(*int32)(unsafe.Add(b, uint32(r)+20))
	if ai != 0 {
		r = ai
		goto Y
	}
	D = 0
k:
	aj = D
aa:
	if aj != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ak = aP
	goto I
Z:
	s = ag
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(s+20) {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if !(uint32(aO) < uint32(k)) {
		aj = 1
		goto aa
	}
ac:
	ah = *(*int32)(unsafe.Add(b, uint32(s)))
	if ah != 0 {
		s = ah
		goto ab
	}
	goto l
	goto l
}
func Fn5402(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, J, K, L, N, t, O, u, P, l, c, n, e, Q, R, S int32
	var T, U, V, W, o, p, X, d, f, Y, Z, aa, ab, ac, ad, ae int32
	var q, r, af, v, ag, w, g, x, y, ah, ai, z, aj, ak, al, am int32
	var h, A, j, B, k, an, C, D, s, E, ao, F, ap, aq, G, ar int32
	var as, H, at, au, I, av, aw, ax, ay, az int32
	if l0 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	if J == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[37]))
	if K == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if t != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if u != 0 {
		goto k
	}
l:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if base.B2i32(c == l)|base.B2i32(c == n) == l {
		goto m
	}
n:
	if n != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v != 0 {
		goto q
	}
r:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if w != 0 {
		goto s
	}
t:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto f
	}
	if i != 0 {
		goto u
	}
	F = h
v:
	ap = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if G != 0 {
		goto w
	}
x:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if H != 0 {
		goto y
	}
z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if I != 0 {
		goto A
	}
g:
	ax = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5501(m, i)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn5350(m, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn5357(m, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto l
m:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e != 0 {
		goto B
	}
C:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p != 0 {
		goto D
	}
E:
	if o != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	m.StepsLeft = b - 1
	Fn5394(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
B:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q == 2 {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == T {
		goto I
	}
J:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if V != c {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = W
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto C
H:
	R = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if R != c {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = S
	goto b
I:
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	goto J
D:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = o
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	goto G
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f != 0 {
		goto K
	}
L:
	q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r != 0 {
		goto M
	}
N:
	if q != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	m.StepsLeft = b - 1
	Fn5394(m, n)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto p
K:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y == 2 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == ab {
		goto R
	}
S:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ad != d {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ae
c:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto L
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if Z != d {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aa
	goto c
R:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac
	goto S
M:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = q
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = r
	goto P
q:
	m.StepsLeft = b - 1
	Fn5400(m, v)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto r
s:
	g = w
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y != 0 {
		goto U
	}
V:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z != 0 {
		goto W
	}
X:
	al = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if x != 0 {
		g = x
		goto T
	}
	goto t
U:
	ah = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto V
W:
	aj = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto X
u:
	A = -1
	if h == 0 {
		s = A
		goto h
	}
	j = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		s = A
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if B != 0 {
		goto Z
	}
aa:
	D = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if D != 0 {
		j = D
		goto Y
	}
	s = 0
h:
	E = s
ab:
	if E != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = ao
	goto v
Z:
	k = B
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(k+20) {
		goto ad
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(an) < uint32(h)) {
		E = 1
		goto ab
	}
ad:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C != 0 {
		k = C
		goto ac
	}
	goto aa
w:
	ar = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto x
y:
	at = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto z
A:
	av = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, em, c, bM, bN, bO, ap, O, aq, ar, bP, as, bQ, bR, p, at int32
	var y, au, av, bS, bT, bU, bV, bW, bX, bY, bZ, b0, aw, b1, ax, b2 int32
	var b3, b4, b5, P, ay, b6, b7, az, b8, b9, ca, cb, aA, cc, cd, q int32
	var ce, Q, cf, cg, aB, aC, ch, R, ci, cj, i, en, S, aD, eo, aE int32
	var ck, aF, cl, aG, cm, z, j, cn, co, aH, T, aI, aJ, cp, cq, aK int32
	var cr, cs, ct, cu, cv, cw, ep, cx, eq, U, aL, aM, cy, er, aN, cz int32
	var es, cA, A, aO, cB, et, cC, cD, eu, V, cE, ev, cF, B, r, cG int32
	var ew, W, aP, cH, ex, X, aQ, cI, ey, cJ, aR, k, s, ez, Y, cK int32
	var cL, aS, aT, aU, Z, cM, aV, cN, cO, C, aW, aX, aY, aZ, cP, cQ int32
	var cR, a0, cS, a1, cT, cU, cV, cW, a2, cX, cY, cZ, c0, c1, a3, c2 int32
	var c3, c4, c5, c6, a4, c7, a5, c8, c9, aa, da, db, a6, a7, dc, a8 int32
	var ab, eA, eB, a9, dd, ba, de, df, bb, D, l, dg, dh, bc, ac, bd int32
	var be, di, dj, bf, dk, dl, dm, dn, do, dp, eC, dq, eD, ad, bg, bh int32
	var dr, eE, bi, ds, eF, dt, E, bj, du, eG, dv, dw, eH, ae, dx, eI int32
	var dy, F, t, dz, eJ, af, bk, dA, ag, eK, ah, dB, bl, eL, u, eM int32
	var bm, dC, G, dD, eN, dE, dF, ai, eO, dG, aj, dH, dI, bn, eP, dJ int32
	var dK, ak, eQ, dL, dM, eR, dN, dO, eS, eT, eU, bo, dP, eV, bp, bq int32
	var br, dQ, al, dR, bs, dS, am, dT, d, o, bt, dU, v, dV, bu, eW int32
	var dW, bv, H, dX, dY, bw, dZ, d0, bx, an, eX, f, eY, by, eZ, I int32
	var bz, e0, d1, d2, e1, e2, d3, bA, J, K, bB, d4, bC, w, d5, e3 int32
	var d6, bD, L, d7, d8, bE, d9, ea, bF, bG, ao, e4, g, e5, bH, e6 int32
	var bI, n, e7, eb, e8, e9, fa, ec, ed, fb, fc, ee, bJ, bK, fd, N int32
	var fe, ef, eg, eh, x, ff, ei, fg, ej, ek, el, fh, bL, e int32
	var fi, fj int64
	h = 0
	em = m.G0
	c = em - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if base.B2i32(l0 == h)|base.B2i32(l2 == h) != 0 {
		e = h
		goto a
	}
	if l1 == 0 {
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bU = base.I32_rotl(bT, int32(15))
	bV = bT ^ 15104
	bW = 0
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bX != 0 {
		goto w
	}
	b4 = bV
	b5 = bU
	P = h
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	ay = b4*9 + 522
	b6 = base.I32_rotl(ay+b5, int32(7)) * 5
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if b7 != 0 {
		goto y
	}
	q = bW
	ce = ay
	Q = b6
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	cf = 0
	cg = 1073741823
	if base.B2i32(uint32(cg) < uint32(q))|base.B2i32(uint32(cg-q) <= uint32(P)) != 0 {
		e = cf
		goto a
	}
	aB = ce ^ Q + base.I32_rotl(Q, int32(14))
	aC = aB ^ Q + base.I32_rotl(aB, int32(26))
	ch = aC ^ aB + base.I32_rotl(aC, int32(5))
	R = q
	ci = ch ^ aC + base.I32_rotl(ch, int32(24))
	cj = cf
	i = q + P + 1
A:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(en-1) < uint32(i) {
		e = cj
		goto a
	}
	S = ci | -2147483648
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aD == 0 {
		goto B
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = aD - 1
	ck = aE & S
	aF = eo + ck<<3
	cl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cl != 0 {
		goto C
	}
	X = aD
	aQ = aF
D:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cI
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ey+1) <= uint32(int32(uint32(X)>>3)*7) {
		aR = aQ
		k = cI
		goto k
	}
	cJ = 0
	if X < cJ {
		e = cJ
		goto a
	}
	aR = aQ
	k = X << 1
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ez == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if l1 == 0 {
		goto E
	}
	cQ = base.I32_rotl(Y, int32(15))
	cR = Y ^ 15104
	a0 = 0
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cS == a0 {
		goto F
	}
	a1 = 0
	cT = cQ
	cU = cR
	cV = cS
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = a1 + 1
	a2 = (cU + cV) * 9
	cX = base.I32_rotl(a2+cT, int32(7)) * 5
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(a1+(l1+1)))))
	if cY != 0 {
		a1 = cW
		cT = cX
		cU = a2
		cV = cY
		goto G
	}
	cZ = cW
	c0 = cX
	c1 = a2
H:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = cZ
	a3 = c1*9 + 522
	c2 = base.I32_rotl(a3+c0, int32(7)) * 5
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if c3 != 0 {
		goto I
	}
	aa = c2
	da = a3
	db = a0
J:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = db
	a6 = aa ^ da + base.I32_rotl(aa, int32(14))
	a7 = a6 ^ aa + base.I32_rotl(a6, int32(26))
	dc = a7 ^ a6 + base.I32_rotl(a7, int32(5))
	a8 = dc ^ a7 + base.I32_rotl(dc, int32(24)) | -2147483648
K:
	ab = c + 4
	eA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a9 = eB - 1
	dd = a9 & a8
	ba = eA + dd<<3
	de = *(*int32)(unsafe.Add(a, uint32(ba)))
	if de == 0 {
		goto L
	}
	df = de
	bb = 0
	D = ba
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if df != a8 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if l1 == 0 {
		goto N
	}
	ad = 0
	if l1 == ad {
		goto O
	}
	ds = 0
	if base.B2i32(l2 == ds)|base.B2i32(l == ds) != 0 {
		F = ad
		goto e
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dt = eF
	E = l
	bj = l1 + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = dt & 255
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if du != eG {
		F = ad
		goto e
	}
	if du != 0 {
		goto Q
	}
R:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	if eH != 58 {
		F = ad
		goto e
	}
	ae = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ae))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ae+E+2))))
	if dx != eI {
		goto T
	}
	dy = 1
	if dx != 0 {
		ae = ae + dy
		goto S
	}
	F = dy
e:
	t = F
b:
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	ag = D
h:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eK != 0 {
		e = ag
		goto a
	}
l:
	ah = 0
	if l4 == ah {
		e = ah
		goto a
	}
	if k == 0 {
		d = aR
		goto i
	}
	dB = -1
	if 536870911 < uint32(k) {
		bo = dB
		goto m
	}
	bl = k << 3
	eL = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	u = m.T0[eL].(func(*base.Module, int32) int32)(m, bl)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto f
	}
	if u == 0 {
		bo = dB
		goto m
	}
	if bl != 0 {
		goto U
	}
V:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bm != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	bo = 0
m:
	if bo != 0 {
		e = ah
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = eV - 1
	bq = bp & S
	br = dP + bq<<3
	dQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if dQ == 0 {
		d = br
		goto i
	}
	al = 0
	dR = dQ
	bs = br
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((al+bq-dR)&bp) < uint32(al) {
		d = bs
		goto i
	}
	dS = al + 1
	if (dS+bq)&bp != 0 {
		goto Z
	}
	am = dP
aa:
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	if dT != 0 {
		al = dS
		dR = dT
		bs = am
		goto Y
	}
	d = am
i:
	if l1 == 0 {
		goto ab
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d4 == bB {
		goto n
	}
	bC = bB
	w = d4
	d5 = bB
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(J+K+1) < uint32(e3-d6) {
		bI = d6
		n = w
		goto ad
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if uint32(bC) < uint32(bD) {
		goto ae
	}
	L = bC
af:
	d7 = bD + d5
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if d8 != 0 {
		bC = L
		w = d8
		d5 = d7
		goto ac
	}
	bE = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if base.B2i32(d9 == bE)|base.B2i32(uint32(d7) <= uint32(d9)) == bE {
		bJ = bE
		goto o
	}
	if L == 0 {
		goto n
	}
	if 1073741817 <= uint32(L) {
		goto ag
	}
	ea = L << 2
ah:
	bF = ea
ai:
	bG = J + K + 1
	if uint32(int32(uint32(bF)>>2)) < uint32(bG) {
		goto aj
	}
	ao = bF
ak:
	e4 = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	g = m.T0[e4].(func(*base.Module, int32) int32)(m, ao+24)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto f
	}
	if g == 0 {
		ee = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ao
	bH = g + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bH
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = e6
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bH + ao
	bI = bH
	n = g
ad:
	if J != 0 {
		goto am
	}
an:
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eb = e7 + J
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = eb + 1
	e8 = 58
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(e8)
	if K != 0 {
		goto ao
	}
ap:
	fa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ec = fa + K
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ec + ed
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(ec))) = uint8(fb)
	fc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = fc + ed
	ee = bI
al:
	bJ = ee
o:
	bK = bJ
aq:
	if bK == 0 {
		e = ah
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if fd == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ef = N + fe<<3
	eg = d
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = eg + 8
	if uint32(eh) < uint32(ef) {
		goto as
	}
	x = N
at:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if ff != 0 {
		eg = x
		goto ar
	}
	if uint32(x) < uint32(d) {
		goto au
	}
	ek = x
av:
	el = ek - d
	if el == 0 {
		goto p
	}
	base.MemoryCopy(m, d+8, d, el)
p:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fh + 1
	bL = d
q:
	e = bL
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
v:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bN = base.I32_rotl(bM, int32(15))
	bO = bM ^ 15104
	if l3 == 0 {
		goto aw
	}
	if l3 < 0 {
		goto ax
	}
	ap = l3
ay:
	O = 0
	aq = bO
	ar = bN
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l2+O))))
	if bP == 0 {
		p = O
		at = aq
		y = ar
		goto r
	}
	as = (aq + bP) * 9
	bQ = base.I32_rotl(as+ar, int32(7)) * 5
	bR = O + 1
	if ap != bR {
		O = bR
		aq = as
		ar = bQ
		goto az
	}
	p = ap
	at = as
	y = bQ
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	if 1073741823 < uint32(p) {
		e = h
		goto a
	}
	au = at ^ y + base.I32_rotl(y, int32(14))
	av = y ^ au + base.I32_rotl(au, int32(26))
	bS = av ^ au + base.I32_rotl(av, int32(5))
	R = p
	ci = bS ^ av + base.I32_rotl(bS, int32(24))
	cj = h
	i = p
	goto A
aw:
	p = 0
	at = bO
	y = bN
	goto r
ax:
	ap = -1
	goto ay
w:
	bY = bV
	bZ = bU
	b0 = bX
	aw = h
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = aw + 1
	ax = (bY + b0&255) * 9
	b2 = base.I32_rotl(ax+bZ, int32(7)) * 5
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+(l1+1)))))
	if b3 != 0 {
		bY = ax
		bZ = b2
		b0 = b3
		aw = b1
		goto aA
	}
	b4 = ax
	b5 = b2
	P = b1
	goto x
y:
	az = bW
	b8 = ay
	b9 = b6
	ca = b7
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = az + 1
	aA = (b8 + ca&255) * 9
	cc = base.I32_rotl(aA+b9, int32(7)) * 5
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(az+(l2+1)))))
	if cd != 0 {
		az = cb
		b8 = aA
		b9 = cc
		ca = cd
		goto aB
	}
	q = cb
	ce = aA
	Q = cc
	goto z
B:
	aR = 0
	k = 8
	goto k
C:
	aG = 0
	cm = cl
	z = aF
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cm != S {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if l1 == 0 {
		goto aD
	}
	U = 0
	if l1 == U {
		goto aE
	}
	cz = 0
	if base.B2i32(l2 == cz)|base.B2i32(j == cz) != 0 {
		B = U
		goto g
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cA = es
	A = j
	aO = l1 + 1
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = cA & 255
	et = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cB != et {
		B = U
		goto g
	}
	if cB != 0 {
		goto aG
	}
aH:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	if eu != 58 {
		B = U
		goto g
	}
	V = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l2+V))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(V+A+2))))
	if cE != ev {
		goto aJ
	}
	cF = 1
	if cE != 0 {
		V = V + cF
		goto aI
	}
	B = cF
g:
	r = B
c:
	if r != 0 {
		bL = z
		goto q
	}
j:
	cG = aG + (ck + 1)
	if cG&aE != 0 {
		goto aK
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = ew
aL:
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if aP != 0 {
		goto aM
	}
aN:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = ex
	aQ = W
	goto D
aD:
	if i == 0 {
		goto aO
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cn == 0 {
		goto aP
	}
	co = 1
	aH = j + co
	T = l2
	aI = i - co
	aJ = cn
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = 0
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(aI == cp)|(base.B2i32(aJ != cq)|base.B2i32(cq == cp)) != 0 {
		ct = T
		cu = aJ
		goto aR
	}
	aK = 1
	cr = T + aK
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cs != 0 {
		aH = aH + aK
		T = cr
		aI = aI - aK
		aJ = cs
		goto aQ
	}
	ct = cr
	cu = 0
aR:
	cv = ct
	cw = cu
aS:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	cx = cw - ep
aT:
	if cx != 0 {
		goto j
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	if eq != 0 {
		goto j
	}
	bL = z
	goto q
aO:
	cx = 0
	goto aT
aP:
	cv = l2
	cw = 0
	goto aS
aE:
	if l2 == j {
		goto aU
	}
	if l2 == 0 {
		goto aV
	}
	if j == 0 {
		goto aW
	}
	aL = l2
	aM = j
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cy == er {
		goto aY
	}
	r = 0
	goto c
aU:
	r = 1
	goto c
aV:
	r = 0
	goto c
aW:
	r = 0
	goto c
aY:
	aN = 1
	if cy != 0 {
		aL = aL + aN
		aM = aM + aN
		goto aX
	}
	B = aN
	goto g
aG:
	cC = 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cD != 0 {
		cA = cD
		A = A + cC
		aO = aO + cC
		goto aF
	}
	goto aH
aJ:
	r = 0
	goto c
aK:
	W = z + 8
	goto aL
aM:
	cH = aG + 1
	if uint32(cH) <= uint32((cG-aP)&aE) {
		aG = cH
		cm = aP
		z = W
		goto aC
	}
	goto aN
E:
	cK = base.I32_rotl(Y, int32(15))
	cL = Y ^ 15104
	aS = 0
	if R == aS {
		C = cK
		aW = cL
		aX = aS
		goto s
	}
	aT = cK
	aU = cL
	Z = aS
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l2+Z))))
	if cM == 0 {
		C = aT
		aW = aU
		aX = Z
		goto s
	}
	aV = (aU + cM) * 9
	cN = base.I32_rotl(aV+aT, int32(7)) * 5
	cO = Z + 1
	if R != cO {
		aT = cN
		aU = aV
		Z = cO
		goto aZ
	}
	C = cN
	aW = aV
	aX = R
s:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aX
	aY = C ^ aW + base.I32_rotl(C, int32(14))
	aZ = aY ^ C + base.I32_rotl(aY, int32(26))
	cP = aZ ^ aY + base.I32_rotl(aZ, int32(5))
	a8 = cP ^ aZ + base.I32_rotl(cP, int32(24)) | -2147483648
	goto K
F:
	cZ = 0
	c0 = cQ
	c1 = cR
	goto H
I:
	c4 = c3
	c5 = c2
	c6 = a3
	a4 = a0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = a4 + 1
	a5 = (c6 + c4&255) * 9
	c8 = base.I32_rotl(a5+c5, int32(7)) * 5
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+(l2+1)))))
	if c9 != 0 {
		c4 = c9
		c5 = c8
		c6 = a5
		a4 = c7
		goto a0
	}
	aa = c8
	da = a5
	db = c7
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ag = ba
	goto h
a1:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ag = af
	goto h
d:
	dz = bb + (dd + 1)
	if dz&a9 != 0 {
		goto a2
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	af = eJ
a3:
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	if bk != 0 {
		goto a4
	}
a5:
	goto a1
N:
	if i == 0 {
		goto a6
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if dg == 0 {
		goto a7
	}
	dh = 1
	bc = l + dh
	ac = l2
	bd = i - dh
	be = dg
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = 0
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(bd == di)|(base.B2i32(be != dj)|base.B2i32(dj == di)) != 0 {
		dm = ac
		dn = be
		goto a9
	}
	bf = 1
	dk = ac + bf
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if dl != 0 {
		bc = bc + bf
		ac = dk
		bd = bd - bf
		be = dl
		goto a8
	}
	dm = dk
	dn = 0
a9:
	do = dm
	dp = dn
ba:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	dq = dp - eC
bb:
	if dq != 0 {
		goto d
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l+i))))
	if eD != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	ag = D
	goto h
a6:
	dq = 0
	goto bb
a7:
	do = l2
	dp = 0
	goto ba
O:
	if l2 == l {
		goto bc
	}
	if l2 == 0 {
		goto bd
	}
	if l == 0 {
		goto be
	}
	bg = l2
	bh = l
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if dr == eE {
		goto bg
	}
	t = 0
	goto b
bc:
	t = 1
	goto b
bd:
	t = 0
	goto b
be:
	t = 0
	goto b
bg:
	bi = 1
	if dr != 0 {
		bg = bg + bi
		bh = bh + bi
		goto bf
	}
	F = bi
	goto e
Q:
	dv = 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if dw != 0 {
		dt = dw
		E = E + dv
		bj = bj + dv
		goto P
	}
	goto R
T:
	t = 0
	goto b
a2:
	af = D + 8
	goto a3
a4:
	dA = bb + 1
	if uint32(dA) <= uint32((dz-bk)&a9) {
		df = bk
		bb = dA
		D = af
		goto M
	}
	goto a5
f:
	m.StepsLeft = b
	return 0
U:
	base.MemoryFill(m, u, int32(0), bl)
	goto V
W:
	dC = 3
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = G + bm<<(uint(dC)%32)
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if eN == 0 {
		goto bh
	}
	dE = G
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = dE + 8
	if uint32(dF) < uint32(dD) {
		goto bj
	}
	ai = G
bk:
	eO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eO != 0 {
		dE = ai
		goto bi
	}
	dG = ai
bl:
	aj = dG
	dH = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dI != 0 {
		goto bn
	}
bo:
	dM = aj + 8
	if uint32(dD) <= uint32(dM) {
		goto bp
	}
	dN = dM
bq:
	dO = dH + 1
	if dO != bm {
		aj = dN
		dH = dO
		goto bm
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eT = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[eT].(func(*base.Module, int32))(m, eS)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto f
	}
	goto X
bh:
	dG = G
	goto bl
bj:
	ai = dF
	goto bk
bn:
	bn = u + dI&(k-1)<<3
	eP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if eP != 0 {
		goto br
	}
	dL = bn
bs:
	fi = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(dL))) = fi
	goto bo
br:
	dJ = bn
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = dJ + 8
	if uint32(dK) < uint32(k<<(uint(dC)%32)+u) {
		goto bu
	}
	ak = u
bv:
	eQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if eQ != 0 {
		dJ = ak
		goto bt
	}
	dL = ak
	goto bs
bu:
	ak = dK
	goto bv
bp:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dN = eR
	goto bq
Z:
	am = bs + 8
	goto aa
ab:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = 0
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dU == bt {
		goto t
	}
	v = dU
	dV = bt
	bu = bt
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(o) < uint32(eW-dW) {
		I = v
		bz = dW
		goto bx
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(bu) < uint32(bv) {
		goto by
	}
	H = bu
bz:
	dX = dV + bv
	dY = *(*int32)(unsafe.Add(a, uint32(v)))
	if dY != 0 {
		v = dY
		dV = dX
		bu = H
		goto bw
	}
	bw = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if base.B2i32(dZ == bw)|base.B2i32(uint32(dX) <= uint32(dZ)) == bw {
		bA = bw
		goto u
	}
	if H == 0 {
		goto t
	}
	if 1073741817 <= uint32(H) {
		goto bA
	}
	d0 = H << 2
bB:
	bx = d0
bC:
	if uint32(int32(uint32(bx)>>2)) < uint32(o) {
		goto bD
	}
	an = bx
bE:
	eX = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	f = m.T0[eX].(func(*base.Module, int32) int32)(m, an+24)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto f
	}
	if f == 0 {
		d3 = 0
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = an
	by = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = by
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = eZ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = by + an
	I = f
	bz = by
bx:
	if o != 0 {
		goto bG
	}
bH:
	e0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d1 = e0 + o
	d2 = 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d1 + d2
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(e1)
	e2 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = e2 + d2
	d3 = bz
bF:
	bA = d3
u:
	bK = bA
	goto aq
t:
	bx = 1000
	goto bC
by:
	H = bv
	goto bz
bA:
	d0 = -25
	goto bB
bD:
	if 1073741816 < uint32(o) {
		bA = 0
		goto u
	}
	an = o << 2
	goto bE
bG:
	base.MemoryCopy(m, bz, l2, o)
	goto bH
n:
	bF = 1000
	goto ai
ae:
	L = bD
	goto af
ag:
	ea = -25
	goto ah
aj:
	if 1073741816 < uint32(bG) {
		bJ = 0
		goto o
	}
	ao = bG << 2
	goto ak
am:
	base.MemoryCopy(m, bI, l1, J)
	goto an
ao:
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	base.MemoryCopy(m, e9, l2, K)
	goto ap
as:
	x = eh
	goto at
au:
	ei = x - N
	if ei != 0 {
		goto bI
	}
bJ:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = ef - 8
	fj = *(*int64)(unsafe.Add(a, uint32(ej)))
	*(*int64)(unsafe.Add(a, uint32(fg))) = fj
	ek = ej
	goto av
bI:
	base.MemoryCopy(m, N+8, N, ei)
	goto bJ
}
func Fn5965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aQ, f, aR, u, d, aS, l, v, aT, aU, i, Q, R, w, aV int32
	var S, x, aW, T, n, aX, c, j, e, aY, U, aZ, a0, V, a1, a2 int32
	var W, a3, a4, a5, a6, X, Y, a7, a8, a9, ba, bb, bc, bd, be, Z int32
	var bf, bg, aa, bh, ab, bi, bj, bk, bl, ac, bm, bn, bo, bp, ad, ae int32
	var bq, af, ag, br, y, bs, bt, bu, bv, bw, bx, by, bz, z, ah, ai int32
	var aj, ak, A, al, B, C, am, an, ao, ap, bA, bB, bC, bD, bE, aq int32
	var bF, bG, bH, bI, bJ, D, bK, bL, bM, bN, bO, E, bP, bQ, bR, bS int32
	var bT, F, bU, ar, bV, bW, G, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var o, b6, as, b7, b8, b9, at, ca, cb, cc, cd, ce, p, cf, au, cg int32
	var ch, ci, cj, av, ck, cl, cm, cn, co, cp, k, cq, cr, q, aw, cs int32
	var ct, cu, cv, r, ax, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, ay int32
	var cG, cH, cI, cJ, az, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aA, g int32
	var aB, cT, cU, aC, cV, cW, aD, aE, cX, cY, H, aF, aG, aH, I, s int32
	var aI, cZ, aJ, c0, c1, c2, h, aK, c3, c4, aL, c5, c6, c7, c8, c9 int32
	var da, J, aM, db, dc, dd, K, t int32
	var aN, aO, L, aP, N, O, de, df, dg, dh, di float64
	var dj float32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bt, bA, bF, bM, bR, bV, bY, b1, b7, ca, ch, cl, cs, cw, cG, cK
	P = 0
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	if l0 == P {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = aR
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = l0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	l = aS
p:
	if base.B2i32(2 <= uint32(l-1))&base.B2i32(l != 46) == 0 {
		goto q
	}
	n = 0
	aX = m.G0
	c = aX - 416
	m.G0 = c
	j = -1
	e = f + 12
	if base.B2i32(d == n)|base.B2i32(e == n) != 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aY - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	case 15, 16, 17, 19, 21, 22, 23, 25, 27, 28:
		goto G
	default:
	case 20:
		goto H
	case 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41:
		goto I
	case 42:
		goto J
	case 43:
		goto K
	}
	m.StepsLeft = b - 1
	cO = Fn5022(m, 8648500)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	g = 1
c:
	m.G0 = c + 416
	if g == -1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(l3 == 0)|base.B2i32(l != 3) != 0 {
		h = H
		goto d
	}
	if H == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aF = Fn10596(m, H)
	a = m.M
	b = m.StepsLeft
	aG = 0
	if aG < aF {
		goto N
	}
	aH = aG
O:
	I = aH
P:
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I < 3 {
		h = s
		goto d
	}
	aI = s + I
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aI-1))))
	if cZ != 48 {
		h = s
		goto d
	}
	aJ = aI - 2
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if c0 != 46 {
		h = s
		goto d
	}
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = c2
d:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK == 0 {
		goto Q
	}
	if h == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aL = Fn5036(m, aK, 8724185)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	m.StepsLeft = b - 1
	c6 = Fn5036(m, aL, h)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	J = c6
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
e:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aM != 0 {
		goto R
	}
S:
	if d == 0 {
		goto T
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = dd
U:
	if K != 0 {
		d = K
		goto n
	}
	t = 0
f:
	m.G0 = f + 16
	m.StepsLeft = b
	return t
k:
	t = -1
	goto f
l:
	u = 0
	goto m
h:
	m.StepsLeft = b - 1
	c9 = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	J = c9
	goto g
V:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c8|u != 0 {
		goto e
	}
	goto h
o:
	l = 0
	goto p
q:
	v = 0
	if d == v {
		i = v
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aT - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto W
	default:
		i = v
	}
i:
	if i == 0 {
		goto V
	}
	switch l1 - 2 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Q != 0 {
		goto Z
	}
	R = i
aa:
	h = R
	goto d
W:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = aU
	goto i
X:
	m.StepsLeft = b - 1
	x = Fn5989(m, i)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	if x != 0 {
		goto ab
	}
	T = i
ac:
	h = T
	goto d
Y:
	m.StepsLeft = b - 1
	w = Fn5990(m, i)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	if w != 0 {
		goto ad
	}
	S = i
ae:
	h = S
	goto d
Z:
	R = Q
	goto aa
a:
	m.StepsLeft = b
	return 0
ad:
	S = w
	goto ae
ab:
	T = x
	goto ac
b:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if cS != 0 {
		goto af
	}
	aA = -1
ag:
	g = aA
	goto c
ah:
	m.StepsLeft = b - 1
	cQ = Fn5022(m, U)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	goto b
E:
	di = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+288)) = di
	az = c + 304
	m.StepsLeft = b - 1
	cK = Fn10564(m, az, 40, 8570000, c+288)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cM = Fn5022(m, az)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	goto b
D:
	dj = *(*float32)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+272)) = base.F64_promote_f32(dj)
	ay = c + 304
	m.StepsLeft = b - 1
	cG = Fn10564(m, ay, 30, 8570000, c+272)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cI = Fn5022(m, ay)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	goto b
K:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	cE = Fn5022(m, cD)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	goto b
J:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	cB = Fn5022(m, cA)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	goto b
B:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if cp&1 != 0 {
		goto ai
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dh = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*float64)(unsafe.Add(a, uint32(c+232))) = dh
	*(*int32)(unsafe.Add(a, uint32(c+224))) = int32(uint32(r)>>14) & 63
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = r & 15
	ax = 31
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = int32(uint32(r)>>9) & ax
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = int32(uint32(r)>>4) & ax
	m.StepsLeft = b - 1
	cw = Fn10564(m, c+304, 50, 8530218, c+208)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
aj:
	m.StepsLeft = b - 1
	cy = Fn5022(m, c+304)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	goto b
A:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if ce&1 != 0 {
		goto ak
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = av & 15
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = int32(uint32(av)>>4) & 31
	m.StepsLeft = b - 1
	cl = Fn10564(m, c+304, 30, 8402178, c+176)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
al:
	m.StepsLeft = b - 1
	cn = Fn5022(m, c+304)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	goto b
u:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if b5&1 != 0 {
		goto am
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	df = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = df
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = int32(uint32(at)>>14) & 63
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = int32(uint32(at)>>9) & 31
	m.StepsLeft = b - 1
	ca = Fn10564(m, c+304, 30, 8530234, c+144)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
an:
	m.StepsLeft = b - 1
	cc = Fn5022(m, c+304)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	goto b
z:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G < 0 {
		goto ao
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = b0 & 15
	m.StepsLeft = b - 1
	b1 = Fn10564(m, c+304, 35, 8402207, c+128)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
ap:
	m.StepsLeft = b - 1
	b3 = Fn5022(m, c+304)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	goto b
x:
	bT = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	F = m.T0[bT].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F == 0 {
		g = j
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ar & 15
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = int32(uint32(ar)>>4) & 31
	m.StepsLeft = b - 1
	bV = Fn10564(m, F, 8, 8402194, c+96)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
v:
	bO = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	E = m.T0[bO].(func(*base.Module, int32) int32)(m, 6)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E == 0 {
		g = j
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = int32(uint32(bQ)>>4) & 31
	m.StepsLeft = b - 1
	bR = Fn10564(m, E, 6, 8402218, c+80)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
w:
	bJ = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	D = m.T0[bJ].(func(*base.Module, int32) int32)(m, 6)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D == 0 {
		g = j
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bL & 15
	m.StepsLeft = b - 1
	bM = Fn10564(m, D, 6, 8402219, c - -64)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
y:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bE
	aq = c + 304
	m.StepsLeft = b - 1
	bF = Fn10564(m, aq, 30, 8575350, c+48)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bH = Fn5022(m, aq)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	goto b
C:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = z >> 31
	ai = z ^ ah - ah
	aj = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(base.F64_convert_i32_u(ai), float64(12))))
	aN = *(*float64)(unsafe.Add(a, uint32(d)+16))
	aO = base.F64_abs(aN)
	ak = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(aO, float64(86400))))
	L = base.F64_sub(aO, base.F64_convert_i32_u(ak*86400))
	if base.F64_gt(L, float64(0)) == 0 {
		goto aq
	}
	aP = float64(0)
	A = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(L, float64(3600))))
	N = base.F64_sub(L, base.F64_convert_i32_u(A*3600))
	if base.F64_gt(N, aP) == 0 {
		B = n
		C = A
		O = aP
		goto j
	}
	al = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(N, float64(60))))
	B = al
	C = A
	O = base.F64_sub(N, base.F64_convert_i32_u(al*60))
j:
	*(*float64)(unsafe.Add(a, uint32(c+40))) = O
	*(*int32)(unsafe.Add(a, uint32(c+32))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj*-12 + ai
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	am = c + 304
	an = 8625865
	if base.F64_lt(aN, float64(0)) != 0 {
		goto ar
	}
	ao = 8625864
as:
	if z < 0 {
		goto at
	}
	ap = ao
au:
	m.StepsLeft = b - 1
	bA = Fn10564(m, am, 100, ap, c+16)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bC = Fn5022(m, am)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	goto b
F:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bv != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	by = Fn5022(m, 8542427)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	goto b
I:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bq = base.B2i32(ae == 43)
	if ae == 43 {
		goto aw
	}
	af = 2
ax:
	ag = bp + af
	br = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	y = m.T0[br].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + bq
	m.StepsLeft = b - 1
	bt = Fn10564(m, y, ag, 8461360, c)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
t:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	m.StepsLeft = b - 1
	bn = Fn5022(m, ac+base.B2i32(bm == 43))
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	goto b
H:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bb == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Z = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aa = Fn5036(m, Z, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	m.StepsLeft = b - 1
	ab = Fn5036(m, aa, 8388869)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	bk = Fn5036(m, ab, bj)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	goto b
G:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == 0 {
		g = j
		goto c
	}
	m.StepsLeft = b - 1
	Y = Fn5990(m, X)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	a9 = Fn5022(m, a8)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	goto b
s:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	W = Fn5989(m, V)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	a5 = Fn5022(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	goto b
r:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	aZ = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	goto b
az:
	m.StepsLeft = b - 1
	a1 = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	goto b
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bd = Fn5022(m, bc)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	g = 0
	goto c
aw:
	af = 1
	goto ax
av:
	m.StepsLeft = b - 1
	bw = Fn5022(m, 8535465)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	goto b
aq:
	B = n
	C = 0
	O = float64(0)
	goto j
ar:
	ao = an
	goto as
at:
	ap = an
	goto au
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0 - G
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bX & 15
	m.StepsLeft = b - 1
	bY = Fn10564(m, c+304, 35, 8402206, c+112)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto ap
am:
	m.StepsLeft = b - 1
	o = Fn6003(m, d, float64(0))
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if o == 0 {
		g = j
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+12))
	de = *(*float64)(unsafe.Add(a, uint32(o)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = de
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = int32(uint32(as)>>14) & 63
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = int32(uint32(as)>>9) & 31
	m.StepsLeft = b - 1
	b7 = Fn10564(m, c+304, 30, 8614426, c+160)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5987(m, o)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto an
ak:
	m.StepsLeft = b - 1
	p = Fn6003(m, d, float64(0))
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if p == 0 {
		g = j
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = au & 15
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = int32(uint32(au)>>4) & 31
	m.StepsLeft = b - 1
	ch = Fn10564(m, c+304, 30, 8614383, c+192)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5987(m, p)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto al
ai:
	m.StepsLeft = b - 1
	k = Fn6003(m, d, float64(0))
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if k == 0 {
		g = j
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dg = *(*float64)(unsafe.Add(a, uint32(k)+16))
	*(*float64)(unsafe.Add(a, uint32(c+264))) = dg
	*(*int32)(unsafe.Add(a, uint32(c+256))) = int32(uint32(q)>>14) & 63
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = q & 15
	aw = 31
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = int32(uint32(q)>>9) & aw
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = int32(uint32(q)>>4) & aw
	m.StepsLeft = b - 1
	cs = Fn10564(m, c+304, 50, 8614410, c+240)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5987(m, k)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aj
af:
	aA = 0
	goto ag
L:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aB != 0 {
		goto aA
	}
aB:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != 0 {
		goto aC
	}
aD:
	aD = -1
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aE == 0 {
		t = aD
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cX].(func(*base.Module, int32))(m, aE)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	t = aD
	goto f
aA:
	cT = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cT].(func(*base.Module, int32))(m, aB)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto aB
aC:
	cV = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cV].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aD
M:
	I = 0
	goto P
N:
	aH = aF
	goto O
Q:
	if h == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	c3 = Fn5022(m, h)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	J = c3
	goto g
aE:
	if u != 0 {
		goto e
	}
	goto h
R:
	db = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[db].(func(*base.Module, int32))(m, aM)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto S
T:
	K = 0
	goto U
}
func Fn5978(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, aF, Q, aG, o, aH, aI, c, aJ, p, aK, R, S, aL, aM, aN int32
	var aO, aP, h, aQ, q, aR, T, aS, aT, k, aU, r, aV, aW, i, aX int32
	var s, aY, aZ, g, a0, t, a1, U, a2, j, a3, u, a4, V, a5, d int32
	var a6, v, a7, W, X, a8, a9, ba, bb, bc, e, bd, w, be, Y, Z int32
	var bf, bg, bh, bi, bj, bk, f, bl, x, bm, aa, ab, bn, bo, bp, bq int32
	var br, ac, bs, bt, ad, bu, bv, ae, bw, bx, af, by, bz, ag, bA, bB int32
	var ah, bC, bD, ai, bE, bF, aj, bG, bH, ak, bI, bJ, al, bK, bL, am int32
	var bM, bN, an, bO, bP, ao, bQ, bR, ap, bS, bT, aq, bU, bV, ar, bW int32
	var bX, as, bY, bZ, y, b0, z, b1, at, b2, b3, A, b4, B, b5, C int32
	var b6, au, b7, b8, D, b9, E, ca, F, cb, G, cc, av, cd, ce, aw int32
	var cf, cg, H, ch, I, ci, ax, cj, ck, ay, cl, cm, az, cn, co, J int32
	var cp, aA, cq, cr, aB, cs, ct, aC, cu, cv, K, cw, cx, cy, L, cz int32
	var cA, cB, N, cC, cD, cE, cF int32
	var O, aD, P, l, n int64
	m.StepsLeft = b - 1
	Fn6010(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if aF == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn5980(m)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
d:
	*(*int64)(unsafe.Add(a, _consts[39])) = 9218868437227405312
	*(*int64)(unsafe.Add(a, _consts[40])) = 9221120237041090560
	*(*int64)(unsafe.Add(a, _consts[41])) = -4503599627370496
	m.StepsLeft = b - 1
	Q = Fn5100(m, 40)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = Q
	if Q == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	c = m.T0[aI].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	base.MemoryFill(m, c+4, int32(0), int32(116))
	R = 8611803
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = R
	S = 8548593
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	aL = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	aM = Fn5110(m, aL, S, R, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if 0 <= aM {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5808(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	goto b
f:
	o = 0
	m.StepsLeft = b - 1
	Fn5484(m, o, o, o, 15, o)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[43])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 45
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c
	aP = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	h = m.T0[aP].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(h))) = 25
	T = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	aS = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(aS)+28)) = h
	aT = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	k = m.T0[aT].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = aD
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(k))) = 6
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	aW = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	i = m.T0[aW].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = P
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(i))) = 25
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 1073741824
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	aZ = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	g = m.T0[aZ].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = l
	U = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	a2 = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	j = m.T0[a2].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(j))) = n
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4294967298
	V = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(V)+84)) = j
	a5 = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	d = m.T0[a5].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if d == 0 {
		goto o
	}
	base.MemoryFill(m, d+4, int32(0), int32(116))
	W = 8611803
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = W
	X = 8549083
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 6
	a8 = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	a9 = Fn5110(m, a8, X, W, d)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if 0 <= a9 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5808(m, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	goto b
g:
	p = 0
	m.StepsLeft = b - 1
	Fn5484(m, p, p, p, 15, p)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto i
j:
	q = 0
	m.StepsLeft = b - 1
	Fn5484(m, q, q, q, 15, q)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
k:
	r = 0
	m.StepsLeft = b - 1
	Fn5484(m, r, r, r, 15, r)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
l:
	s = 0
	m.StepsLeft = b - 1
	Fn5484(m, s, s, s, 15, s)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
m:
	t = 0
	m.StepsLeft = b - 1
	Fn5484(m, t, t, t, 15, t)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
n:
	u = 0
	m.StepsLeft = b - 1
	Fn5484(m, u, u, u, 15, u)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[44])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 46
	bc = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	e = m.T0[bc].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	base.MemoryFill(m, e+4, int32(0), int32(116))
	Y = 8611803
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = Y
	Z = 8526555
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 25769820416
	bf = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	bg = Fn5110(m, bf, Z, Y, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if 0 <= bg {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5808(m, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, _consts[45])) = 0
	goto b
o:
	v = 0
	m.StepsLeft = b - 1
	Fn5484(m, v, v, v, 15, v)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, _consts[45])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 1
	bj = *(*int32)(unsafe.Add(a, _consts[44]))
	bk = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	f = m.T0[bk].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if f == 0 {
		goto u
	}
	base.MemoryFill(m, f+4, int32(0), int32(116))
	aa = 8611803
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = aa
	ab = 8513154
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bj
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 25769820416
	bn = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	bo = Fn5110(m, bn, ab, aa, f)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 0 <= bo {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5808(m, f)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	goto b
r:
	w = 0
	m.StepsLeft = b - 1
	Fn5484(m, w, w, w, 15, w)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, _consts[46])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 3
	br = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	ac = Fn5979(m, 8541026, 10, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = ac
	if ac == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	ad = Fn5979(m, 8551705, 11, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = ad
	if ad == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	ae = Fn5979(m, 8551626, 4, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = ae
	if ae == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	af = Fn5979(m, 8476968, 8, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = af
	if af == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	ag = Fn5979(m, 8518238, 9, bz)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = ag
	if ag == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	ah = Fn5979(m, 8518249, 6, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = ah
	if ah == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	ai = Fn5979(m, 8398397, 7, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = ai
	if ai == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	aj = Fn5979(m, 8398407, 5, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = aj
	if aj == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	ak = Fn5979(m, 8490882, 12, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = ak
	if ak == 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	al = Fn5979(m, 8427250, 13, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = al
	if al == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	am = Fn5979(m, 8556804, 14, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = am
	if am == 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	an = Fn5979(m, 8503096, 15, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = an
	if an == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	ao = Fn5979(m, 8637226, 29, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = ao
	if ao == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	ap = Fn5979(m, 8393945, 43, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = ap
	if ap == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	aq = Fn5979(m, 8393955, 44, bT)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = aq
	if aq == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	ar = Fn5979(m, 8633567, 28, bV)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = ar
	if ar == 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	as = Fn5979(m, 8554239, 21, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = as
	if as == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	y = Fn5979(m, 8472959, 30, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = y
	if y == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn5979(m, 8472983, 31, y)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = z
	if z == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	at = Fn5979(m, 8473002, 32, z)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = at
	if at == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	A = Fn5979(m, 8523269, 37, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = A
	if A == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn5979(m, 8412684, 35, A)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = B
	if B == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn5979(m, 8409557, 39, B)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = C
	if C == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	au = Fn5979(m, 8538073, 41, C)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = au
	if au == 0 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	D = Fn5979(m, 8473021, 33, b8)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = D
	if D == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn5979(m, 8523331, 38, D)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = E
	if E == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn5979(m, 8419261, 36, E)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = F
	if F == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn5979(m, 8409563, 40, F)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = G
	if G == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	av = Fn5979(m, 8538078, 42, G)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = av
	if av == 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	aw = Fn5979(m, 8472967, 34, ce)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = aw
	if aw == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	H = Fn5979(m, 8526826, 2, cg)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = H
	if H == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn5979(m, 8502428, 16, H)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = I
	if I == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn5979(m, 8561059, 17, I)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = ax
	if ax == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	ay = Fn5979(m, 8554277, 20, ck)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = ay
	if ay == 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	az = Fn5979(m, 8634244, 18, cm)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = az
	if az == 0 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	J = Fn5979(m, 8554245, 22, co)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = J
	if J == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aA = Fn5979(m, 8645607, 23, J)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = aA
	if aA == 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	aB = Fn5979(m, 8640530, 24, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = aB
	if aB == 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	aC = Fn5979(m, 8614626, 26, ct)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = aC
	if aC == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	K = Fn5979(m, 8627509, 27, cv)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = K
	if K == 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = cx
	cy = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	L = Fn5979(m, 8627283, 25, cy)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = L
	if L == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = cA
	cB = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	N = Fn5979(m, 8626890, 19, cB)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = N
	if N == 0 {
		goto b
	}
	cD = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = cE
	goto e
u:
	x = 0
	m.StepsLeft = b - 1
	Fn5484(m, x, x, x, 15, x)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6083(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bU, q, C, R, bV, bW, bX, aL, aM, bY, aN, bZ, b0, aO, aP, b1 int32
	var D, S, aQ, b2, aR, b3, b4, b5, b6, b7, y, b8, b9, ca, cb, cc int32
	var cd, T, aS, aT, ce, E, ae, aU, aV, aW, aX, cf, af, aY, ag, ah int32
	var cg, aZ, n, ai, r, z, u, ch, e, U, aj, a0, a1, a2, ci, ak int32
	var a3, V, al, cj, a4, A, F, ck, cl, cm, cn, a5, a6, co, a7, cp int32
	var cq, a8, a9, cr, ba, cs, ct, cu, cv, G, am, W, cw, cx, bb, cy int32
	var cz, h, f, H, I, bc, an, cA, cB, X, bd, cC, ao, cD, be, B int32
	var ap, cE, cF, Y, cG, aq, bf, bg, bh, bi, cH, bj, cI, J, bk, cJ int32
	var cK, cL, cM, cN, o, s, Z, cO, cP, cQ, bl, cR, cS, cT, cU, bm int32
	var ar, cV, bn, cW, cX, cY, cZ, as, c0, K, c1, bo, at, c2, bp, au int32
	var bq, br, bs, c3, c, c4, bt, c5, bu, c6, c7, bv, L, bw, bx, c8 int32
	var i, av, c9, da, db, v, by, dc, bz, dd, de, df, bA, dg, j, aw int32
	var dh, di, dj, w, bB, dk, bC, dl, dm, dn, bD, do, ax, aa, ab, ay int32
	var d, az, t, aA, k, aB, g, aC, p, aD, bE, dp, aE, dq, dr, aF int32
	var ds, bF, bG, dt, bH, bI, bJ, aG, du, bK, dv, dw, dx, dy, dz, dA int32
	var bL, bM, dB, dC, dD, dE, dF, N, dG, dH, dI, bN, ac, l, O, dJ int32
	var aH, aI, aJ, P, dK, dL, dM, dN, aK, ad, bO, dO, bP, x, bQ, dP int32
	var bR, dQ, dR, bS, dS, bT, Q, dT, dU, dV int32
	_, _, _, _, _, _ = bZ, b5, cb, cL, cT, dJ
	bU = m.G0
	q = bU - 48
	m.G0 = q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bV != 60 {
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if bW != 33 {
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	aL = 2
	aM = R + aL
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aM
	bY = *(*int32)(unsafe.Add(a, uint32(C)+32))
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = bY + aL
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if aN != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bZ = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	D = aO
	S = aP
	aQ = b1
y:
	if aQ&255 != 45 {
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if b2 != 45 {
		goto b
	}
	aR = 2
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = S + aR
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = b3 + aR
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	if b4 == 0 {
		goto z
	}
	y = D
A:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+52)))
	if b8&64 != 0 {
		T = y
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if 249 < b9-ca {
		T = y
		goto l
	}
	m.StepsLeft = b - 1
	cb = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = cd
l:
	if bX&8 != 0 {
		goto B
	}
	aS = 10000000
C:
	aT = *(*int32)(unsafe.Add(a, uint32(T)+16))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	E = T
	ae = aT
	aU = 0
	aV = ce
	aW = 100
	aX = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV&255 == 10 {
		goto E
	}
	aZ = ae
F:
	n = E
	ai = aZ
	r = aU
	z = aW
	u = aX
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+32))
	e = ai
	U = ch
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	a0 = 0
	if base.B2i32(base.B2i32(45 < aj)|base.B2i32(aj == 9) == a0)&base.B2i32(12 < uint32((aj-32)&255)) == a0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = U
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a2 == 10 {
		goto H
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a4 == e {
		goto I
	}
	A = e - a4
	if uint32(aS-u) < uint32(A) {
		goto J
	}
	if r == 0 {
		goto K
	}
	a8 = A + u
	if uint32(a8+1) < uint32(z) {
		goto L
	}
	a9 = a8 + z + 100
	cr = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	ba = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, r, a9)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if ba != 0 {
		G = ba
		am = a9
		W = u
		goto f
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
b:
	m.G0 = q + 48
	m.StepsLeft = b
	return
x:
	D = C
	S = aM
	aQ = aN
	goto y
a:
	m.StepsLeft = b
	return
z:
	m.StepsLeft = b - 1
	b5 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = b7
	goto A
B:
	aS = 1000000000
	goto C
M:
	c3 = m.G0
	c = c3 - 96
	m.G0 = c
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if f != 0 {
		bv = H
		L = f
		bw = I
		goto o
	}
	bt = 100
	c5 = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	bu = m.T0[c5].(func(*base.Module, int32) int32)(m, bt)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if bu != 0 {
		bv = bt
		L = bu
		bw = 0
		goto o
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
c:
	m.G0 = c + 96
	goto b
E:
	cf = *(*int32)(unsafe.Add(a, uint32(E)+28))
	af = cf + 1
	aY = ae
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = af
	ah = aY + ag
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cg == 10 {
		af = af + ag
		aY = ah
		goto N
	}
	aZ = ah
	goto F
O:
	if base.B2i32(uint32((Z-9)&255) < 2)|base.B2i32(31 < Z) != 0 {
		E = o
		ae = s
		aU = f
		aV = Z
		aW = H
		aX = I
		goto D
	}
	goto M
G:
	a1 = 1
	e = e + a1
	U = U + a1
	goto n
H:
	ci = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ak = ci + 1
	a3 = e
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ak
	al = a3 + V
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cj == 10 {
		ak = ak + V
		a3 = al
		goto P
	}
	e = al
	U = V
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bc == 10 {
		goto Q
	}
	X = e
	bd = bc
R:
	if bd&255 != 13 {
		goto q
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if cC != 10 {
		goto q
	}
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = X + ao
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ao
	cD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = cD + ao
	n = h
	ai = X + 2
	r = f
	z = H
	u = I
	goto m
I:
	h = n
	f = r
	H = z
	I = u
	goto p
J:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = F
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 45, 3, F, F, F, F, 8572463, q+32)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cl].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
f:
	if A != 0 {
		goto S
	}
T:
	bb = A + W
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(G+bb))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = cz
	f = G
	H = am
	I = bb
	goto p
K:
	if a2 == 45 {
		goto U
	}
V:
	a5 = 100
W:
	a6 = a5 + A
	co = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	a7 = m.T0[co].(func(*base.Module, int32) int32)(m, a6)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if a7 != 0 {
		G = a7
		am = a6
		W = 0
		goto f
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
U:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cn == 45 {
		a5 = 1
		goto W
	}
	goto V
L:
	G = r
	am = z
	W = u
	goto f
S:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	base.MemoryCopy(m, G+W, cx, A)
	goto T
Q:
	an = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = an
	cA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = cA + an
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	X = e + an
	bd = cB
	goto R
q:
	be = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if be&64 != 0 {
		goto X
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	if ap == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Y = cE - cF
	if uint32(Y) < 81 {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	m.StepsLeft = b - 1
	aq = Fn5127(m, cG, Y-80)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto Y
	}
	bi = Y
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	m.StepsLeft = b - 1
	Fn5139(m, cH, B, bi)
	a = m.M
	b = m.StepsLeft
r:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(bj)+52))
	J = bj
	bk = cI
aa:
	if bk&64 != 0 {
		o = J
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if 249 < cJ-cK {
		o = J
		goto s
	}
	m.StepsLeft = b - 1
	cL = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = cN
s:
	s = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if Z == 45 {
		goto ab
	}
	goto O
X:
	J = h
	bk = be
	goto aa
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+36))
	bg = bf + aq
	if uint32(bg) < uint32(bf) {
		goto ac
	}
	bh = bg
ad:
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = bh
	bi = Y - aq
	goto Z
ac:
	bh = -1
	goto ad
ab:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cO != 45 {
		goto ae
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if cQ == 62 {
		goto af
	}
	if f != 0 {
		goto ag
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 80, 3, K, K, K, K, 8729014, q)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
ah:
	bo = 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c2 = *(*int32)(unsafe.Add(a, uint32(at)+32))
	bp = c2 + bo
	*(*int32)(unsafe.Add(a, uint32(at)+32)) = bp
	au = at
	bq = s + bo
	br = bp
ai:
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(au)+32)) = br + bs
	n = au
	ai = bq + bs
	r = f
	z = H
	u = I
	goto m
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(o)+32))
	au = o
	bq = s
	br = cP
	goto ai
af:
	bl = 3
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = s + bl
	cR = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cR + bl
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if cS == 0 {
		goto aj
	}
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bm == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+80))
	if ar == 0 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if cV != 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, bn, 8762000)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
aj:
	m.StepsLeft = b - 1
	cT = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto ak
t:
	cY = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cY].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
g:
	if f == 0 {
		goto b
	}
	goto t
al:
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, bn, f)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = f
	as = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 80, 3, f, as, as, as, 8731909, q+16)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto ah
o:
	m.StepsLeft = b - 1
	bx = Fn6024(m, l0, c+92)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if bx == 2097152 {
		goto am
	}
	i = bx
an:
	if i == 0 {
		goto h
	}
	if i <= 255 {
		goto ao
	}
	if base.B2i32(uint32(i) < 55296)|base.B2i32(uint32(i-57344) < 8190)|base.B2i32(uint32(i-65536) < 1048576) != 0 {
		goto i
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	av = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 9, 3, av, av, av, i, 8744793, c+80)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto c
h:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 45, 3, Q, Q, Q, Q, 8743918, c)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto c
am:
	i = 65533
	goto an
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	by = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dc == 10 {
		goto aq
	}
	de = *(*int32)(unsafe.Add(a, uint32(v)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = de + 1
ar:
	df = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = by + df
	m.StepsLeft = b - 1
	bA = Fn6024(m, l0, c+88)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if bA == 2097152 {
		goto as
	}
	j = bA
at:
	if j == 0 {
		goto h
	}
	if j <= 255 {
		goto au
	}
	if base.B2i32(uint32(j) < 55296)|base.B2i32(uint32(j-57344) < 8190)|base.B2i32(uint32(j-65536) < 1048576) != 0 {
		goto j
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	aw = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 9, 3, aw, aw, aw, j, 8744793, c - -64)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[di].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto c
ao:
	if 31 < i {
		goto i
	}
	if base.B2i32(int32(1)<<(uint(i)%32)&9728 == 0)|base.B2i32(13 < uint32(i)) != 0 {
		goto ap
	}
	goto i
aq:
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = bz
	dd = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dd + bz
	goto ar
as:
	j = 65533
	goto at
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if dk == 10 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = dm + 1
ax:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bB + dn
	m.StepsLeft = b - 1
	bD = Fn6024(m, l0, c+84)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if bD == 2097152 {
		goto ay
	}
	ax = bD
az:
	if ax == 0 {
		goto h
	}
	if c4&8 != 0 {
		goto aA
	}
	aa = 10000000
aB:
	ay = j
	az = i
	aA = bv
	aB = L
	aC = ax
	aD = bw
	ab = ay
	d = az
	t = aA
	k = aB
	g = aC
	p = aD
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= 255 {
		goto aD
	}
	if base.B2i32(uint32(g) < 55296)|base.B2i32(uint32(g-57344) < 8190)|base.B2i32(uint32(g-65536) < 1048576) != 0 {
		goto e
	}
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(dr)
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	aF = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 9, 3, aF, aF, aF, g, 8744793, c+48)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
d:
	dE = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dE].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto c
au:
	if 31 < j {
		goto j
	}
	if base.B2i32(int32(1)<<(uint(j)%32)&9728 == 0)|base.B2i32(13 < uint32(j)) != 0 {
		goto av
	}
	goto j
aw:
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bC
	dl = *(*int32)(unsafe.Add(a, uint32(w)+28))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = dl + bC
	goto ax
ay:
	ax = 65533
	goto az
aA:
	aa = 1000000000
	goto aB
u:
	if uint32(d) <= 127 {
		goto aF
	}
	l = ac + p
	O = 0
	if base.B2i32(l == O)|base.B2i32(d < O) != 0 {
		aK = O
		goto v
	}
	if 128 <= uint32(d) {
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(d)
	aK = 1
v:
	ad = aK
k:
	bO = ad + p
aH:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bP
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if dP == 10 {
		goto aI
	}
	dR = *(*int32)(unsafe.Add(a, uint32(x)+32))
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = dR + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bQ + bP
	m.StepsLeft = b - 1
	bS = Fn6024(m, l0, c+84)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if bS == 2097152 {
		goto aK
	}
	bT = bS
aL:
	ay = g
	az = ab
	aA = bN
	aB = ac
	aC = bT
	aD = bO
	ab = ay
	d = az
	t = aA
	k = aB
	g = aC
	p = aD
	goto aC
aM:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 45, 3, N, N, N, N, 8572463, c+16)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dH].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto c
aN:
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(dz)
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bL == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+80))
	if bM == 0 {
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dB != 0 {
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[bM].(func(*base.Module, int32, int32))(m, dC, k)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto d
e:
	bG = 45
	if base.B2i32(d != bG)|base.B2i32(ab != bG) == 0 {
		goto aO
	}
aP:
	if uint32(p+5) < uint32(t) {
		goto aQ
	}
	if 0 < t {
		goto aR
	}
	aG = 1
aS:
	du = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	bK = m.T0[du].(func(*base.Module, int32, int32) int32)(m, k, aG)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if bK != 0 {
		bN = aG
		ac = bK
		goto u
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dx].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto c
aT:
	bF = 45
	if base.B2i32(d != bF)|base.B2i32(ab != bF) != 0 {
		goto e
	}
	if g == 62 {
		goto aN
	}
	goto e
aD:
	if 31 < g {
		goto aT
	}
	if int32(1)<<(uint(g)%32)&9728 != 0 {
		goto aU
	}
	bE = 0
aV:
	if bE != 0 {
		goto e
	}
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(dp)
	if g != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	aE = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 45, 3, k, aE, aE, aE, 8731950, c+32)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto d
aU:
	bE = base.B2i32(uint32(g) <= 13)
	goto aV
aO:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 80, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto aP
aQ:
	bN = t
	ac = k
	goto u
aR:
	if uint32(aa) <= uint32(t) {
		goto aM
	}
	bH = 1
	bI = int32(uint32(t+bH) >> (uint(bH) % 32))
	if aa-bI < t {
		goto aW
	}
	bJ = bI + t
aX:
	aG = bJ
	goto aS
aW:
	bJ = aa
	goto aX
aF:
	*(*uint8)(unsafe.Add(a, uint32(ac+p))) = uint8(d)
	bO = p + 1
	goto aH
aG:
	dJ = base.B2i32(uint32(d) < 2048)
	if uint32(d) < 2048 {
		goto aY
	}
	if uint32(d) < 65536 {
		goto aZ
	}
	if 1114111 < uint32(d) {
		aK = 0
		goto v
	}
	aH = 240
	aI = 18
	aJ = 1
	P = 12
w:
	dK = aH | int32(uint32(d)>>(uint(aI)%32))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dK)
	dL = int32(uint32(d)>>(uint(P)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(dL)
	if uint32(d) < 2048 {
		goto a0
	}
	dM = int32(uint32(d)>>(uint(P-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(dM)
	if aJ == 0 {
		goto a1
	}
	dN = int32(uint32(d)>>(uint(P-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(dN)
	ad = l + 4 - l
	goto k
aY:
	aH = 192
	aI = 6
	aJ = O
	P = 0
	goto w
aZ:
	aH = 224
	aI = 12
	aJ = O
	P = 6
	goto w
a0:
	ad = l + 2 - l
	goto k
a1:
	ad = l + 3 - l
	goto k
aI:
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = bR
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = dQ + bR
	goto aJ
aK:
	bT = 65533
	goto aL
}
func Fn6110(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, c, u, al, am, an, bi, ao, bj, bk, ap, aq, bl, ar, as, at int32
	var au, av, w, bm, aw, x, U, i, ax, ay, bn, y, V, z, A, az int32
	var bo, bp, bq, br, bs, d, bt, bu, aA, W, X, aB, bv, aC, B, bw int32
	var Y, bx, by, bz, C, aD, bA, Z, bB, aE, bC, bD, D, E, aF, aG int32
	var aH, bE, aI, bF, bG, bH, bI, F, bJ, bK, q, bL, G, aJ, aK, aL int32
	var bM, aM, bN, bO, bP, bQ, H, bR, bS, r, bT, bU, bV, aN, aa, h int32
	var aO, bW, bX, bY, aP, I, ab, J, K, aQ, bZ, b0, b1, b2, b3, aR int32
	var e, aS, L, N, ac, O, aT, b4, b5, b6, b7, b8, b9, l, g, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, aU, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, n, j, cB, cC, aV int32
	var cD, aW, cE, cF, cG, cH, cI, aX, cJ, aY, cK, cL, cM, cN, s, cO int32
	var cP, cQ, cR, cS, o, k, cT, cU, aZ, cV, a0, cW, cX, cY, cZ, c0 int32
	var a1, c1, a2, c2, c3, c4, c5, t, c6, c7, c8, c9, da, db, a3, ad int32
	var a4, ae, dc, dd, de, a5, df, v, a6, f, a7, P, af, Q, R, a8 int32
	var dg, dh, di, dj, dk, dl, p, S, dm, dn, a9, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, ba, dy, dz, bb, ag, bc, ah, dA, dB, dC, dD int32
	var bd, ai, be, aj, dE, dF, bf, ak, bg, T, dG, dH, dI int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bj, br, bH, bP, bW, b2, b7, cm, co, cv, cF, cL, cX, c3, dd, dj
	_, _, _ = dq, dB, dH
	bh = m.G0
	c = bh - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = -2
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	al = *(*int32)(unsafe.Add(a, uint32(u)+16))
	am = 5
	an = al + am
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = an
	bi = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bi + am
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(al)+5)))
	if ao != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bj = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ar = aq
	as = ap
	at = bl
B:
	au = at&255 - 9
	if int32(1)<<(uint(au)%32)&8388627 != 0 {
		goto C
	}
	av = 0
D:
	if av == 0 {
		goto E
	}
	aw = 1
F:
	x = ar
	U = aw
	i = as
	ax = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto G
	}
	y = x
	V = x
	z = ax
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if A == 32 {
		goto g
	}
	if 2 <= uint32((A-9)&255) {
		goto I
	}
	if A != 10 {
		goto g
	}
	az = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = az
	bo = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bo + az
J:
	bf = z + 1
	if bf < z {
		goto K
	}
	ak = bf
L:
	bg = 1
	T = y + bg
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dG != 0 {
		y = T
		V = V + bg
		z = ak
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	m.StepsLeft = b - 1
	dH = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	x = T
	U = 0
	ax = ak
	goto t
A:
	ar = an
	as = u
	at = ao
	goto B
a:
	m.StepsLeft = b
	return
C:
	av = base.B2i32(uint32(au) <= 23)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8758035
	w = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 65, 3, w, w, w, w, 8461360, c+80)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aw = 0
	goto F
G:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	x = bn
	U = 1
	i = ay
	goto t
g:
	dF = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dF + 1
	goto J
M:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	if z < 5 {
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+52)))
	if bp&64 != 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if 249 < bq-V {
		goto h
	}
	m.StepsLeft = b - 1
	br = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	d = Fn6090(m, l0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if d == 0 {
		goto N
	}
	aA = 8679787
	if d == aA {
		goto O
	}
	if d == 0 {
		goto P
	}
	W = d
	X = aA
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aB != bv {
		goto R
	}
	aC = 1
	if aB != 0 {
		W = W + aC
		X = X + aC
		goto Q
	}
	B = 1
i:
	if B != 0 {
		goto j
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if bw&2 != 0 {
		goto S
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if by != 49 {
		goto u
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bz != 46 {
		goto u
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	aD = 1
	m.StepsLeft = b - 1
	Fn6015(m, l0, aD, 97, aD, d, C, C, C, 8757671, c+32)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
j:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aE != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
V:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aG = aF - 9
	if int32(1)<<(uint(aG)%32)&8388627 != 0 {
		goto W
	}
	aH = 0
X:
	if aH == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn6091(m, l0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bL == 0 {
		r = q
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aK = aJ - 9
	if int32(1)<<(uint(aK)%32)&8388627 != 0 {
		goto aa
	}
	aL = 0
ab:
	if aL != 0 {
		r = q
		goto k
	}
	if aJ != 63 {
		goto v
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if bM != 62 {
		goto v
	}
	aM = 2
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G + aM
	bN = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bN + aM
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if bO != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bP = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return
I:
	if A != 13 {
		goto M
	}
	goto g
N:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 96, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto V
O:
	B = 1
	goto i
P:
	B = 0
	goto i
R:
	B = 0
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	Y = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 108, 3, d, Y, Y, Y, 8757671, c - -64)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	Z = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 108, 3, d, Z, Z, Z, 8757671, c+48)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto j
T:
	bC = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, aE)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto U
W:
	aH = base.B2i32(uint32(aG) <= 23)
	goto X
Y:
	if aF != 63 {
		goto w
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if bE != 62 {
		goto w
	}
	aI = 2
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = E + aI
	bF = *(*int32)(unsafe.Add(a, uint32(D)+32))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = bF + aI
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bG != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bH = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8741143
	F = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 65, 3, F, F, F, F, 8461360, c+16)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto Z
k:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+52)))
	if bT&64 != 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if 249 < bU-bV {
		goto x
	}
	aN = 0
ac:
	aa = aN
	h = r
	aO = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	I = aP
	ab = aP
	J = aO
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if K == 32 {
		goto l
	}
	if 2 <= uint32((K-9)&255) {
		goto af
	}
	if K != 10 {
		goto l
	}
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aQ
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bZ + aQ
ag:
	bd = J + 1
	if bd < J {
		goto ah
	}
	ai = bd
ai:
	be = 1
	aj = I + be
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dE != 0 {
		I = aj
		ab = ab + be
		J = ai
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aj
	aa = 0
	aO = ai
	goto y
aa:
	aL = base.B2i32(uint32(aK) <= 23)
	goto ab
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8741143
	H = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 65, 3, H, H, H, H, 8461360, c)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = bS
	goto k
x:
	aN = 1
	goto ac
ad:
	m.StepsLeft = b - 1
	bW = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = 1
	h = bY
	goto y
l:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dD + 1
	goto ag
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	if J < 5 {
		goto m
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+52)))
	if b0&64 != 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 249 < b1-ab {
		goto m
	}
	m.StepsLeft = b - 1
	b2 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
m:
	aR = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = aR
	N = aS
	ac = aS
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O == 32 {
		goto n
	}
	if 2 <= uint32((O-9)&255) {
		goto am
	}
	if O != 10 {
		goto n
	}
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aT
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b4 + aT
an:
	a3 = L + 1
	if a3 < L {
		goto ao
	}
	ad = a3
ap:
	a4 = 1
	ae = N + a4
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dc != 0 {
		L = ad
		N = ae
		ac = ac + a4
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ae
	m.StepsLeft = b - 1
	dd = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aR = ad
	goto ak
af:
	if K != 13 {
		goto aj
	}
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
	a6 = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = a7
	af = a7
	Q = a6
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if R == 32 {
		goto o
	}
	if 2 <= uint32((R-9)&255) {
		goto as
	}
	if R != 10 {
		goto o
	}
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a8
	dg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dg + a8
at:
	bb = Q + 1
	if bb < Q {
		goto au
	}
	ag = bb
av:
	bc = 1
	ah = P + bc
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if dA != 0 {
		P = ah
		af = af + bc
		Q = ag
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	m.StepsLeft = b - 1
	dB = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	a6 = ag
	goto aq
aw:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 34, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	v = a5
	goto d
z:
	goto aw
n:
	db = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = db + 1
	goto an
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	if L < 5 {
		l = e
		goto p
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if b5&64 != 0 {
		l = e
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 249 < b6-ac {
		l = e
		goto p
	}
	m.StepsLeft = b - 1
	b7 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = b9
p:
	g = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ca != 115 {
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cb != 116 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cc != 97 {
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if cd != 110 {
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ce != 100 {
		goto b
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if cf != 97 {
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if cg != 108 {
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if ch != 111 {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ci != 110 {
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if cj != 101 {
		goto b
	}
	aU = 10
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g + aU
	ck = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ck + aU
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if cl == 0 {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	co = Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if cs != 61 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cv = Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	switch cz - 34 {
	case 0:
		goto aB
	default:
	case 5:
		goto aC
	}
	m.StepsLeft = b - 1
	Fn6018(m, l0, 33, 0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
b:
	v = -2
	goto d
am:
	if O != 13 {
		goto ax
	}
	goto n
ay:
	m.StepsLeft = b - 1
	cm = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 75, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	v = -2
	goto d
aB:
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch cT - 110 {
	case 0:
		goto aD
	default:
	case 11:
		goto aE
	}
q:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 78, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	t = -2
e:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if c8 != 34 {
		a5 = t
		goto z
	}
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	v = t
	goto d
aC:
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch cB - 110 {
	case 0:
		goto aF
	default:
	case 11:
		goto aG
	}
r:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 78, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	s = -2
f:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if cQ != 39 {
		a5 = s
		goto z
	}
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	v = s
	goto d
aG:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cH != 101 {
		goto r
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if cI != 115 {
		goto r
	}
	aX = 3
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j + aX
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cJ + aX
	aY = 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if cK != 0 {
		s = aY
		goto f
	}
	m.StepsLeft = b - 1
	cL = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	s = aY
	goto f
aF:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cC != 111 {
		goto r
	}
	aV = 2
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j + aV
	cD = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cD + aV
	aW = 0
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if cE != 0 {
		s = aW
		goto f
	}
	m.StepsLeft = b - 1
	cF = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	s = aW
	goto f
aE:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cZ != 101 {
		goto q
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if c0 != 115 {
		goto q
	}
	a1 = 3
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k + a1
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = c1 + a1
	a2 = 1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if c2 != 0 {
		t = a2
		goto e
	}
	m.StepsLeft = b - 1
	c3 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	t = a2
	goto e
aD:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cU != 111 {
		goto q
	}
	aZ = 2
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k + aZ
	cV = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cV + aZ
	a0 = 0
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if cW != 0 {
		t = a0
		goto e
	}
	m.StepsLeft = b - 1
	cX = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	t = a0
	goto e
ao:
	ad = 2147483647
	goto ap
o:
	dz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dz + 1
	goto at
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	if Q < 5 {
		p = f
		goto s
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if dh&64 != 0 {
		p = f
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if 249 < di-af {
		p = f
		goto s
	}
	m.StepsLeft = b - 1
	dj = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = dl
s:
	S = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	switch dm - 62 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
aK:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 57, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < dv {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if ba == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if ba != 62 {
		goto aL
	}
	goto c
as:
	if R != 13 {
		goto aH
	}
	goto o
aI:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 57, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto c
aJ:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if dn != 62 {
		goto aK
	}
	a9 = 2
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S + a9
	do = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = do + a9
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	if dp != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dq = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto c
au:
	ag = 2147483647
	goto av
ah:
	ai = 2147483647
	goto ai
K:
	ak = 2147483647
	goto L
}
func Fn6215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b3, N, aL, d, s, aM, b4, k, aN, aO, aP, aQ, c, am, e, an int32
	var aR, b5, b6, b7, O, aS, t, aT, ao, aU, ap, P, aq, b8, ar, Q int32
	var R, b9, ca, cb, cc, cd, ce, as, aV, cf, cg, aW, ch, ci, aX, cj int32
	var u, aY, aZ, ck, cl, v, cm, a0, a1, a2, at, cn, a3, co, cp, a4 int32
	var cq, a5, au, a6, a7, av, cr, w, a8, a9, cs, ba, ct, bb, bc, cu int32
	var cv, cw, bd, cx, cy, aw, ax, ay, S, x, be, cz, cA, cB, y, j int32
	var cC, cD, cE, bf, bg, cF, cG, cH, i, bh, cI, bi, bj, cJ, cK, bk int32
	var bl, bm, az, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, bn, cZ, c0, c1, c2, c3, c4, z, bo, c5, c6, c7, T, c8, c9 int32
	var U, bp, da, A, bq, db, dc, dd, l, de, df, dg, br, bs, dh, di int32
	var dj, B, bt, dk, dl, dm, V, dn, do, W, bu, dp, C, bv, dq, dr int32
	var ds, n, dt, du, dv, bw, bx, dw, dx, dy, D, by, dz, dA, dB, X int32
	var dC, dD, Y, bz, dE, E, bA, dF, dG, dH, o, dI, dJ, dK, bB, bC int32
	var dL, dM, dN, Z, bD, dO, F, bE, dP, dQ, dR, p, dS, dT, dU, bF int32
	var bG, dV, dW, dX, G, bH, dY, dZ, d0, aa, d1, d2, ab, bI, d3, H int32
	var bJ, d4, d5, d6, q, d7, d8, d9, bK, bL, ea, eb, ec, I, bM, ed int32
	var ee, ef, ac, eg, eh, ad, bN, ei, J, bO, ej, ek, el, r, em, en int32
	var eo, bP, bQ, ep, eq, er, K, bR, es, et, eu, ae, ev, ew, ex, ey int32
	var bS, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var aA, bT, eO, aB, eP, af, eQ, bU, eR, bV, eS, bW, eT, ag, eU, eV int32
	var aC, eW, aD, bX, bY, ah, eX, eY, aE, eZ, ai, e0, e1, aF, e2, e3 int32
	var e4, e5, aj, e6, e7, aG, e8, f, L, aH, aI, bZ, b0, ak, e9, fa int32
	var aJ, fb, fc, fd, fe, ff, b1, b2, al, fg, fh, aK, fi, g, h int32
	_, _, _, _, _, _, _, _ = dg, dv, dK, dU, d9, eo, eO, eP
	b3 = m.G0
	N = b3 - 16
	m.G0 = N
	aL = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aL + 1
	if 999 < aL {
		goto H
	}
	if l2 != 0 {
		goto I
	}
	d = 32
J:
	s = l0 + 20
	aM = l0 + 45
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = l1
	aN = b4
	aO = 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aN&255 - 137
	if base.B2i32(6 < uint32(aP))|base.B2i32(int32(1)<<(uint(aP)%32)&99 == 0) != 0 {
		goto L
	}
	aQ = k + 5
M:
	c = aQ
	am = aO
	e = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto N
	}
	aW = 120
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	aX = ch + (k + ci<<8)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cj == aW {
		k = aX
		aN = aW
		aO = am
		goto K
	}
	h = am
d:
	m.G0 = N + 16
	m.StepsLeft = b
	return h
H:
	h = 4
	goto d
I:
	d = 16
	goto J
L:
	aQ = k + 3
	goto M
e:
	e = an
	goto a
b:
	c = g
	e = 0
	goto a
O:
	g = c + 1
	goto b
f:
	b1 = 1
	m.StepsLeft = b - 1
	b2 = Fn6215(m, l0, c, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	switch b2 - b1 {
	case 0:
		e = b1
		goto a
	case 1:
		goto P
	default:
		h = b2
		goto d
	}
Q:
	aj = c
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	aG = e6 + (aj + e7<<8)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if e8 == 120 {
		aj = aG
		goto R
	}
	f = aG + 3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aH = 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH&1 == 0 {
		goto S
	}
	bZ = 0
	switch L - 118 {
	case 0:
		goto T
	case 1:
		goto U
	case 2, 3, 4, 5, 6, 7, 8:
		aH = bZ
		goto j
	case 9, 10, 11, 12, 13, 14:
		goto V
	default:
	}
	b0 = 2
	if base.B2i32(uint32(b0) <= uint32(L-4))&base.B2i32(uint32(b0) <= uint32(L-169)) != 0 {
		aH = bZ
		goto j
	}
	f = f + 1
	goto g
W:
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	g = c + e5
	goto b
X:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	g = e3 + (c + e4<<8)
	goto b
Y:
	ai = c
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	aF = e0 + (ai + e1<<8)
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if e2 == 120 {
		ai = aF
		goto Z
	}
	g = aF + 3
	goto b
aa:
	aD = 1
	bX = c + aD
	m.StepsLeft = b - 1
	bY = Fn6215(m, l0, bX, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if uint32(aD) < uint32(bY-aD) {
		h = bY
		goto d
	}
	ah = bX
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	aE = eX + (ah + eY<<8)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if eZ == 120 {
		ah = aE
		goto ab
	}
	g = aE + 3
	goto b
ac:
	ag = c + 1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	aC = eU + (ag + eV<<8)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if eW == 120 {
		ag = aC
		goto ad
	}
	g = aC + 3
	goto b
ae:
	bW = 0
	m.StepsLeft = b - 1
	eT = Fn6219(m, l0, c+1, bW, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eT
	e = bW
	goto a
af:
	bV = 1
	m.StepsLeft = b - 1
	eS = Fn6219(m, l0, c+bV, bV, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eS
	e = 0
	goto a
ag:
	bU = 0
	m.StepsLeft = b - 1
	eR = Fn6219(m, l0, c+3, bU, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eR
	e = bU
	goto a
ah:
	m.StepsLeft = b - 1
	eQ = Fn6219(m, l0, c+3, 1, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eQ
	e = 0
	goto a
h:
	c = af
	e = an
	goto a
k:
	m.StepsLeft = b - 1
	eP = Fn6219(m, l0, aB+1, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	af = aB
	goto h
ai:
	aB = c + 2
	goto k
l:
	bT = 1
	m.StepsLeft = b - 1
	eO = Fn6219(m, l0, aA+bT, bT, l2, l3)
	a = m.M
	b = m.StepsLeft
	af = aA
	goto h
aj:
	aA = c + 2
	goto l
ak:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	eF = eE | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	eH = eG | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(eH)
	if l2 != 0 {
		goto al
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	eN = eM | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(eN)
	af = c
	goto h
am:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	ex = ew | 60
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ex)
	if l2 != 0 {
		goto an
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	eD = eC | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(eD)
	goto e
ao:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != d {
		goto aq
	}
	if d == 32 {
		goto m
	}
	ae = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 8 {
		goto m
	}
	ev = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+ae))) = uint8(ev)
	ae = ae + 1
	goto ar
as:
	eh = m.G0
	ad = eh - 16
	m.G0 = ad
	bN = l0 + 20
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != d {
		goto au
	}
	if d == 32 {
		goto n
	}
	r = 128
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 256 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+int32(uint32(r)>>3))+512)))
	if int32(uint32(en)>>(uint(r&7)%32))&1 != 0 {
		goto aw
	}
ax:
	r = r + 1
	goto av
ay:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != d {
		goto aA
	}
	if d == 32 {
		goto o
	}
	ac = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 8 {
		goto o
	}
	eg = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+ac))) = uint8(eg)
	ac = ac + 1
	goto aB
aC:
	d2 = m.G0
	ab = d2 - 16
	m.G0 = ab
	bI = l0 + 20
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != d {
		goto aE
	}
	if d == 32 {
		goto p
	}
	q = 128
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 256 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+int32(uint32(q)>>3))+512)))
	if int32(uint32(d8)>>(uint(q&7)%32))&1 != 0 {
		goto aG
	}
aH:
	q = q + 1
	goto aF
aI:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != d {
		goto aK
	}
	if d == 32 {
		goto q
	}
	aa = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 8 {
		goto q
	}
	d1 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+aa))) = uint8(d1)
	aa = aa + 1
	goto aL
aM:
	dN = m.G0
	Z = dN - 16
	m.G0 = Z
	bD = l0 + 20
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = 0
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != d {
		goto aO
	}
	if d == 32 {
		goto r
	}
	p = 128
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 256 {
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+int32(uint32(p)>>3))+512)))
	if int32(uint32(dT)>>(uint(p&7)%32))&1 != 0 {
		goto aQ
	}
aR:
	p = p + 1
	goto aP
aS:
	g = c + 1
	goto b
aT:
	g = c + 3
	goto b
s:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	switch cL - 6 {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	case 4:
		goto aY
	case 5:
		goto aZ
	default:
		h = 0
		goto d
	case 11, 15:
		goto a0
	case 13:
		goto a1
	}
a2:
	az = c + 2
	goto s
i:
	bh = 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bi = cI - 98
	if 11 < uint32(bi) {
		c = i
		e = bh
		goto a
	}
	bj = int32(1) << (uint(bi) % 32)
	if bj&1331 == 0 {
		goto a3
	}
	g = i + 1
	goto b
a4:
	h = 3
	goto d
t:
	if l2 == 0 {
		goto a5
	}
	y = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 16 {
		goto a7
	}
	bg = y + s
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(y+S))))
	cH = cF | cG
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(cH)
	y = y + 1
	goto a6
u:
	ay = c + 33
	S = c + 1
	goto t
v:
	if ax != 0 {
		ay = aw
		S = ax
		goto t
	}
	i = aw
	goto i
w:
	if l2 != 0 {
		goto a8
	}
	bd = aR
a9:
	if bd != 112 {
		goto u
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = cx + (c + cy<<8)
	ax = bb
	goto v
ba:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if u&4|base.B2i32(u&3 == 1) != 0 {
		h = 0
		goto d
	}
	aY = c + 4
	aZ = aY & (u << 30 >> 31)
	if base.B2i32(l2 == 0)|u&1 != 0 {
		bb = aZ
		goto w
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	v = aY + u&2<<4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch cm {
	case 0:
		aw = ck + (c + cl<<8)
		ax = aZ
		goto v
	case 1:
		goto bb
	case 2:
		goto bc
	default:
		goto a4
	}
N:
	an = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aR {
	case 0, 1, 2, 3, 12, 13, 14, 15, 18, 20, 22, 23, 24, 25, 26, 28, 31, 32, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 113, 114, 115, 116, 117, 125, 126, 139, 144, 145, 146, 147, 148, 149, 150, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166:
		goto y
	case 4, 5, 169, 170:
		goto O
	case 6:
		goto ao
	case 7:
		goto as
	case 8:
		goto ay
	case 9:
		goto aC
	case 10:
		goto aI
	case 11:
		goto aM
	case 16:
		goto bd
	case 17, 21:
		goto am
	case 19:
		goto ak
	case 27:
		goto be
	case 29, 35, 36, 43:
		aB = c
		goto k
	case 30, 48, 49, 56:
		aA = c
		goto l
	case 33, 34, 37, 38, 42, 44:
		goto ae
	case 39, 40, 45:
		goto ag
	case 41:
		goto ai
	case 46, 47, 50, 51, 55, 57:
		goto af
	case 52, 53, 58:
		goto ah
	case 54:
		goto aj
	case 85, 86, 89, 90, 94, 96:
		az = c
		goto s
	case 87, 88, 95:
		goto aS
	case 91, 92, 97:
		goto a2
	case 93:
		goto aT
	default:
		h = 3
		goto d
	case 110:
		goto u
	case 111:
		bb = 0
		goto w
	case 112:
		goto ba
	case 118:
		goto W
	case 119:
		goto X
	case 120:
		am = 2
		e = an
		goto a
	case 121, 122, 123, 124:
	case 127, 131:
		goto Q
	case 128, 129, 130, 132:
		goto Y
	case 133, 134, 135, 136, 137, 138, 140, 141, 142, 143:
		goto f
	case 151, 152, 153:
		goto aa
	case 167:
		goto ac
	}
	h = 2
	goto d
bf:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = b7<<2 + 10475984
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = O + 4
	t = *(*int32)(unsafe.Add(a, uint32(O)))
	if t == -1 {
		goto e
	}
	if l2 != 0 {
		goto bg
	}
	if uint32(t) < 256 {
		as = t
		goto A
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	ce = cd | 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+51)) = uint8(ce)
	O = aS
	goto z
y:
	h = 0
	goto d
bd:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b6 == 10 {
		goto bf
	}
	goto y
be:
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	g = c + b5
	goto b
A:
	aV = s + int32(uint32(as)>>3)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cg = int32(int64(cf) | int64(int32(1)<<(uint(as&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cg)
	O = aS
	goto z
bg:
	aT = N + 10
	ao = 0
	aU = *(*int32)(unsafe.Add(a, _consts[91]))
	if ao < aU {
		goto bh
	}
	ap = ao
bi:
	P = ao
	aq = 10469120
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != ap {
		goto bk
	}
	ar = ap
bl:
	Q = t
	R = ar
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < R {
		goto bn
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[92])))
	cb = ca | Q
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(N)+10)))
	as = cc
	goto A
bh:
	ap = aU
	goto bi
bo:
	P = P + 1
	aq = aq + 4
	goto bj
bk:
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if b8 < t {
		goto bo
	}
	ar = P
	goto bl
bn:
	b9 = Q&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aT+R))) = uint8(b9)
	Q = int32(uint32(Q) >> 6)
	R = R - 1
	goto bm
bc:
	a4 = v + 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = a4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = a5 + 1
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if a6 < -64 {
		a5 = au
		goto bp
	}
	a7 = au
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = a7 + 1
	cr = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if cr < -64 {
		a7 = av
		goto bq
	}
	w = cq
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 255
	if uint32(a6&a8) < uint32(w&a8) {
		v = av
		goto x
	}
	a9 = s + int32(uint32(w&248)>>3)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = 1
	ct = int32(int64(cs) | int64(ba<<(uint(w&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ct)
	w = w + ba
	goto br
bb:
	a0 = v + 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a2 = a0
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = a2 + 1
	cn = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	if cn < -64 {
		a2 = at
		goto bs
	}
	a3 = s + int32(uint32(a1&248)>>3)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cp = int32(int64(co) | int64(int32(1)<<(uint(a1&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cp)
	v = at
	goto x
a8:
	bc = -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bc
	*(*int32)(unsafe.Add(a, uint32(aM)+3)) = bc
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	cv = cu | 240
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bd = cw
	goto a9
a5:
	x = 0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 32 {
		i = ay
		goto i
	}
	be = x + s
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(x+S))))
	cB = cz | cA
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cB)
	x = x + 1
	goto bt
a7:
	j = 128
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 255 < uint32(j) {
		i = ay
		goto i
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(j)>>3)))))
	if int32(uint32(cC)>>(uint(j&7)%32))&1 != 0 {
		goto bv
	}
	bf = j
bw:
	j = bf + 1
	goto bu
bv:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	cE = int32(int64(cD) | int64(int32(1)<<(uint(int32(uint32(j)>>6))%32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(cE)
	bf = j | 63
	goto bw
a3:
	if bj&2240 == 0 {
		c = i
		e = bh
		goto a
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bk = cJ | cK
	bl = 0
	if bk != 0 {
		goto bx
	}
	bm = 5
by:
	c = i + bm
	e = base.B2i32(bk != bl)
	goto a
bx:
	bm = bl
	goto by
c:
	g = az + 2
	goto b
aZ:
	dD = m.G0
	Y = dD - 16
	m.G0 = Y
	bz = l0 + 20
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != d {
		goto bA
	}
	if d == 32 {
		goto B
	}
	o = 128
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 256 {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(o)>>3))+512)))
	if int32(uint32(dJ)>>(uint(o&7)%32))&1 != 0 {
		goto bC
	}
bD:
	o = o + 1
	goto bB
aY:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = 0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != d {
		goto bF
	}
	if d == 32 {
		goto C
	}
	X = 0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 8 {
		goto C
	}
	dC = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+X))) = uint8(dC)
	X = X + 1
	goto bG
aX:
	do = m.G0
	W = do - 16
	m.G0 = W
	bu = l0 + 20
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != d {
		goto bI
	}
	if d == 32 {
		goto D
	}
	n = 128
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 256 {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt+int32(uint32(n)>>3))+512)))
	if int32(uint32(du)>>(uint(n&7)%32))&1 != 0 {
		goto bK
	}
bL:
	n = n + 1
	goto bJ
aW:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = 0
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != d {
		goto bN
	}
	if d == 32 {
		goto E
	}
	V = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 8 {
		goto E
	}
	dn = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+V))) = uint8(dn)
	V = V + 1
	goto bO
aV:
	c9 = m.G0
	U = c9 - 16
	m.G0 = U
	bp = l0 + 20
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != d {
		goto bQ
	}
	if d == 32 {
		goto F
	}
	l = 128
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 256 {
		goto F
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de+int32(uint32(l)>>3))+512)))
	if int32(uint32(df)>>(uint(l&7)%32))&1 != 0 {
		goto bS
	}
bT:
	l = l + 1
	goto bR
aU:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != d {
		goto bV
	}
	if d == 32 {
		goto G
	}
	T = 0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 8 {
		goto G
	}
	c8 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+T))) = uint8(c8)
	T = T + 1
	goto bW
a0:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	cX = cW | 60
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(cX)
	if l2 != 0 {
		goto bX
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	c3 = c2 | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c3)
	goto c
a1:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	cN = cM | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	cP = cO | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(cP)
	if l2 == 0 {
		cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
		cV = cU | 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(cV)
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	cR = cQ | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	cT = cS | 14
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(cT)
	goto c
bX:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	bn = 4
	cZ = cY | bn
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	c1 = c0 | bn
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c1)
	goto c
bV:
	bo = z + (l0 + 20)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(z+(c4+576)))))
	c7 = c5 | (c6 ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(c7)
	z = z + 1
	goto bU
G:
	goto c
bQ:
	bq = A + bp
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(A+(da+576)))))
	dd = db | dc
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(dd)
	A = A + 1
	goto bP
F:
	m.G0 = U + 16
	goto c
bS:
	m.StepsLeft = b - 1
	dg = Fn6214(m, l, U+10)
	a = m.M
	b = m.StepsLeft
	br = int32(*(*uint8)(unsafe.Add(a, uint32(U)+10)))
	bs = bp + int32(uint32(br)>>3)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	di = int32(int64(dh) | int64(int32(1)<<(uint(br&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(di)
	goto bT
bN:
	bt = B + (l0 + 20)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(B+(dj+512)))))
	dm = dk | (dl ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(dm)
	B = B + 1
	goto bM
E:
	goto c
bI:
	bv = C + bu
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(C+(dp+512)))))
	ds = dq | dr
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(ds)
	C = C + 1
	goto bH
D:
	m.G0 = W + 16
	goto c
bK:
	m.StepsLeft = b - 1
	dv = Fn6214(m, n, W+10)
	a = m.M
	b = m.StepsLeft
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(W)+10)))
	bx = bu + int32(uint32(bw)>>3)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	dx = int32(int64(dw) | int64(int32(1)<<(uint(bw&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(dx)
	goto bL
bF:
	by = D + (l0 + 20)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(D+(dy+672)))))
	dB = dz | (dA ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(dB)
	D = D + 1
	goto bE
C:
	goto c
bA:
	bA = E + bz
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(E+(dE+672)))))
	dH = dF | dG
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(dH)
	E = E + 1
	goto bz
B:
	m.G0 = Y + 16
	goto c
bC:
	m.StepsLeft = b - 1
	dK = Fn6214(m, o, Y+10)
	a = m.M
	b = m.StepsLeft
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+10)))
	bC = bz + int32(uint32(bB)>>3)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	dM = int32(int64(dL) | int64(int32(1)<<(uint(bB&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(dM)
	goto bD
aO:
	bE = F + bD
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(F+(dO+672)))))
	dR = dP | dQ
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(dR)
	F = F + 1
	goto aN
r:
	m.G0 = Z + 16
	goto e
aQ:
	m.StepsLeft = b - 1
	dU = Fn6214(m, p, Z+10)
	a = m.M
	b = m.StepsLeft
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+10)))
	bG = bD + int32(uint32(bF)>>3)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	dW = int32(int64(dV) | int64(int32(1)<<(uint(bF&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(dW)
	goto aR
aK:
	bH = G + (l0 + 20)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(G+(dX+672)))))
	d0 = dY | (dZ ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(d0)
	G = G + 1
	goto aJ
q:
	goto e
aE:
	bJ = H + bI
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(H+(d3+512)))))
	d6 = d4 | d5
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(d6)
	H = H + 1
	goto aD
p:
	m.G0 = ab + 16
	goto e
aG:
	m.StepsLeft = b - 1
	d9 = Fn6214(m, q, ab+10)
	a = m.M
	b = m.StepsLeft
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+10)))
	bL = bI + int32(uint32(bK)>>3)
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	eb = int32(int64(ea) | int64(int32(1)<<(uint(bK&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(eb)
	goto aH
aA:
	bM = I + (l0 + 20)
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(I+(ec+512)))))
	ef = ed | (ee ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(ef)
	I = I + 1
	goto az
o:
	goto e
au:
	bO = J + bN
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(J+(ei+576)))))
	el = ej | ek
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(el)
	J = J + 1
	goto at
n:
	m.G0 = ad + 16
	goto e
aw:
	m.StepsLeft = b - 1
	eo = Fn6214(m, r, ad+10)
	a = m.M
	b = m.StepsLeft
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+10)))
	bQ = bN + int32(uint32(bP)>>3)
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	eq = int32(int64(ep) | int64(int32(1)<<(uint(bP&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(eq)
	goto ax
aq:
	bR = K + (l0 + 20)
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(K+(er+576)))))
	eu = es | (et ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(eu)
	K = K + 1
	goto ap
m:
	goto e
an:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	bS = 4
	ez = ey | bS
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ez)
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	eB = eA | bS
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(eB)
	goto e
al:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	eJ = eI | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(eJ)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	eL = eK | 14
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(eL)
	af = c
	goto h
bY:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ff == 10 {
		c = f
		e = aI
		goto a
	}
	goto f
U:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	f = fd + (f + fe<<8)
	goto g
T:
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	f = f + fc
	goto g
V:
	ak = f
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	aJ = e9 + (ak + fa<<8)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if fb == 120 {
		ak = aJ
		goto bZ
	}
	f = aJ + 3
	goto g
S:
	aI = 0
	switch L - 6 {
	case 0, 1, 2, 3, 4, 5, 11, 13, 15, 23, 24, 29, 30, 35, 37, 42, 43:
		c = f
		e = aI
		goto a
	case 6, 7, 8, 9, 12, 14, 16, 17, 18, 19, 20, 21, 22, 25, 26, 27, 28, 31, 32, 33, 34, 36, 38, 39, 40, 41:
		goto f
	case 10:
		goto bY
	default:
	}
	switch L - 54 {
	case 0, 2:
		c = f
		e = aI
		goto a
	default:
		goto f
	}
P:
	al = c
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	aK = fg + (al + fh<<8)
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if fi == 120 {
		al = aK
		goto b0
	}
	g = aK + 3
	goto b
}
func Fn6216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ch, n, a0, ci, cj, ck, a1, an, a2, a3, ao, a4, f, d, j int32
	var e, ap, E, O, aq, l, t, P, ar, a5, as, at, au, Q, av, a6 int32
	var aw, cl, k, c, o, cm, cn, a7, co, cp, a8, cq, ax, R, cr, cs int32
	var ay, ct, cu, cv, a9, az, aA, ba, S, cw, cx, aB, cy, T, cz, cA int32
	var bb, U, cB, cC, aC, bc, bd, be, cD, cE, cF, cG, V, cH, cI, aD int32
	var cJ, aE, aF, bf, cK, bg, cL, bh, aG, cM, cN, aH, bi, cO, cP, cQ int32
	var cR, bj, bk, bl, bm, bn, cS, bo, cT, bp, cU, bq, cV, br, cW, cX int32
	var cY, w, cZ, bs, bt, bu, c0, c1, bv, aI, c2, c3, c4, bw, c5, c6 int32
	var c7, W, X, Y, aJ, c8, c9, x, da, bx, by, g, p, db, dc, dd int32
	var de, df, bz, bA, bB, dg, dh, y, di, bC, dj, bD, dk, bE, dl, bF int32
	var F, dm, Z, bG, dn, aa, do, dp, aK, dq, ab, dr, ds, aL, aM, bH int32
	var bI, bJ, aN, aO, ac, aP, aQ, dt, du, dv, dw, dx, ad, bK, dy, dz int32
	var dA, bL, z, dB, dC, bM, ae, dD, dE, aR, dF, af, dG, dH, ag, aS int32
	var aT, aU, aV, dI, dJ, u, dK, bN, aW, dL, bO, h, q, dM, dN, dO int32
	var dP, dQ, bP, bQ, bR, dR, dS, A, dT, bS, dU, bT, dV, bU, dW, bV int32
	var G, dX, ah, bW, dY, ai, dZ, d0, aj, d1, bX, i, r, d2, d3, d4 int32
	var d5, d6, bY, bZ, b0, d7, d8, b1, d9, b2, ea, b3, eb, b4, ec, b5 int32
	var H, ed, ak, b6, ee, al, ef, eg, aX, I, am, b7, b8, aY, aZ, b9 int32
	var ca, B, D, J, C, eh, cb, cc, cd, ei, ej, K, L, ek, ce, cf int32
	var cg, v, s int32
	_ = cl
	N = 0
	ch = m.G0
	n = ch - 16
	m.G0 = n
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((a0+116)&255) < 5 {
		s = N
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a1 + 1
	if 1000 < a1 {
		goto m
	}
	an = ci & 2097152
	a2 = l6 + 4
	if uint32((a0+119)&255) < 2 {
		goto D
	}
	a3 = 3
E:
	ao = -1
	a4 = 0
	d = a4
	e = l1 + a3
	E = a4
	aq = ao
	t = N
	ar = N
	as = l1 + ck<<8 + cj
	au = ao
	av = ao
	aw = N
	f = d
	j = e
	ap = E
	O = aq
	l = t
	P = ar
	a5 = as
	at = au
	Q = av
	a6 = aw
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = base.B2i32(65534 < f)
	if 65534 < f {
		goto F
	}
	k = f
G:
	if 65534 < f {
		goto H
	}
	c = j
I:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch o {
	case 0, 120, 121, 122, 123, 124:
		goto J
	case 1, 2, 4, 5, 23, 24, 25, 26, 27, 28, 118, 125, 126, 145, 146, 147, 148, 149, 150, 169, 170:
		bd = c
		be = o
		goto o
	case 3, 155, 157, 159, 161, 163, 166:
		goto K
	case 6, 7, 8, 9, 10, 11, 12, 13, 18, 19, 20, 21, 22:
		bk = c
		goto p
	case 14:
		goto L
	case 15, 16:
		goto M
	case 17:
		goto N
	case 29, 30, 31, 32, 35, 36, 43, 48, 49, 56, 61, 62, 69, 74, 75, 82:
		goto O
	case 33, 34, 37, 38, 39, 40, 42, 44, 45, 46, 47, 50, 51, 52, 53, 55, 57, 58, 59, 60, 63, 64, 65, 66, 68, 70, 71, 72, 73, 76, 77, 78, 79, 81, 83, 84:
		goto P
	case 41, 54, 67, 80:
		goto Q
	case 85, 86, 89, 90, 94, 96:
		goto R
	case 87, 88, 95:
		goto S
	case 91, 92, 97:
		goto T
	case 93:
		goto U
	default:
		s = -3
	case 110, 111, 112:
		goto V
	case 113, 114:
		goto W
	case 115, 116:
		goto X
	case 117:
		goto Y
	case 119:
		goto Z
	case 127, 128, 129, 130, 131, 132:
		goto aa
	case 133, 134, 136, 140, 141:
		goto k
	case 135:
		goto ab
	case 137, 138, 142, 143:
		goto ac
	case 139, 144:
		goto ad
	case 151, 152, 153, 167:
		goto ae
	case 154, 156, 158, 160, 162:
		goto af
	case 164, 165:
		goto m
	}
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return s
m:
	s = -1
	goto b
D:
	a3 = 5
	goto E
F:
	k = 65535
	goto G
c:
	d = k
	e = v
	f = d
	j = e
	goto a
ag:
	s = T
	goto b
g:
	C = c + J
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cb = eh - 98
	if 11 < uint32(cb) {
		goto ah
	}
	cc = int32(1) << (uint(cb) % 32)
	if cc&1331 == 0 {
		goto ai
	}
	K = 0
	L = C + 1
n:
	if 0 < B {
		goto aj
	}
ak:
	ce = 65535
	cf = B * K
	if ce-k < cf {
		goto al
	}
	cg = cf + k
am:
	d = cg
	e = L
	t = D
	f = d
	j = e
	l = t
	goto a
q:
	B = b9
	D = ca
	J = aI
	goto g
r:
	s = -2
	goto b
W:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = dI | dJ<<8
	dK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if u <= dK {
		goto an
	}
ao:
	aW = 0
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if dL&2 != 0 {
		I = aW
		am = l
		goto l
	}
	bO = 0
	h = l2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q != 112 {
		goto ap
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	h = dN + (h + dO<<8)
	goto d
Y:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bL = 8
	z = dz + (l2 + dA<<(uint(bL)%32))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	bM = dB | dC<<(uint(bL)%32)
	if Q == bM {
		aS = l
		aT = P
		aU = Q
		aV = k + P
		goto s
	}
	ae = z
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	aR = dD + (ae + dE<<8)
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dF == 120 {
		ae = aR
		goto aq
	}
	if base.B2i32(uint32(c) < uint32(aR))&base.B2i32(uint32(z) < uint32(c)) != 0 {
		goto t
	}
	af = l4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	m.StepsLeft = b - 1
	ag = Fn6216(m, l0, z, l2, l3, n+8, l5, l6)
	a = m.M
	b = m.StepsLeft
	if ag < 0 {
		goto at
	}
	aS = l
	aT = ag
	aU = bM
	aV = k + ag
s:
	d = aV
	e = c + ap + 3
	E = 0
	t = aS
	ar = aT
	av = aU
	f = d
	j = e
	ap = E
	l = t
	P = ar
	Q = av
	goto a
P:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[93]))))
	ad = c + dx
	if l3 == 0 {
		d = k
		e = ad
		f = d
		j = e
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ad-1))))
	if uint32(bK) < 192 {
		d = k
		e = ad
		f = d
		j = e
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bK&63)+uint32(_consts[94]))))
	v = ad + dy
	goto c
af:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[93]))))
	v = dv + (c + dw)
	goto c
K:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[93]))))
	v = c + du
	goto c
X:
	bv = 0
	aI = 5
	if an != 0 {
		B = bv
		D = l
		J = aI
		goto g
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if c2&2 != 0 {
		B = bv
		D = l
		J = aI
		goto g
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bw = 8
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	W = 2147483647
	X = l0 + 112 + c5*(c6|c7<<(uint(bw)%32))
	Y = l
	aJ = c3 | c4<<(uint(bw)%32)
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ <= 0 {
		b9 = W
		ca = Y
		goto q
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	x = c8 | c9<<8
	da = *(*int32)(unsafe.Add(a, uint32(l6)))
	if x <= da {
		goto av
	}
aw:
	by = 0
	g = l2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != 112 {
		goto ax
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	g = dc + (g + dd<<8)
	goto e
V:
	if o == 112 {
		goto ay
	}
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	w = c + cY
az:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bs = cZ - 98
	if uint32(bs) <= 11 {
		goto aA
	}
	d = k + 1
	e = w
	f = d
	j = e
	goto a
T:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[93]))))
	bq = 2
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((cV-15)&255) < uint32(bq) {
		goto aB
	}
	br = 0
aC:
	v = cU + (c + br)
	goto c
R:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[93]))))
	bo = 2
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((cT-15)&255) < uint32(bo) {
		goto aD
	}
	bp = 0
aE:
	v = cS + (c + bp)
	goto c
L:
	if l3 != 0 {
		goto m
	}
	bn = 1
	d = k + bn
	e = c + bn
	f = d
	j = e
	goto a
N:
	bm = 1
	d = k + bm
	e = c + bm
	f = d
	j = e
	goto a
p:
	bl = 1
	d = k + bl
	e = bk + bl
	f = d
	j = e
	goto a
M:
	bk = c + 2
	goto p
U:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((cR-15)&255) < 2 {
		goto aF
	}
	bj = 4
aG:
	d = cP | cQ<<8 + k
	e = c + bj
	f = d
	j = e
	goto a
Q:
	aG = c + 4
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aH = cM | cN<<8 + k
	if l3 == 0 {
		d = aH
		e = aG
		f = d
		j = e
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(bi) < 192 {
		d = aH
		e = aG
		f = d
		j = e
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bi&63)+uint32(_consts[94]))))
	d = aH
	e = aG + cO
	f = d
	j = e
	goto a
S:
	bg = 2
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((cL-15)&255) < uint32(bg) {
		goto aH
	}
	bh = bg
aI:
	d = k + 1
	e = c + bh
	f = d
	j = e
	goto a
O:
	aE = c + 2
	aF = k + 1
	if l3 == 0 {
		d = aF
		e = aE
		f = d
		j = e
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(bf) < 192 {
		d = aF
		e = aE
		f = d
		j = e
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bf&63)+uint32(_consts[94]))))
	d = aF
	e = aE + cK
	f = d
	j = e
	goto a
ae:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[93]))))
	V = c + cG
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	aD = cH + (V + cI<<8)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if cJ == 120 {
		V = aD
		goto aJ
	}
	v = aD + 3
	goto c
Z:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	v = cE + (c + cF<<8)
	goto c
o:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[93]))))
	v = bd + cD
	goto c
aa:
	U = c
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	aC = cB + (U + cC<<8)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bc == 120 {
		U = aC
		goto aK
	}
	bd = aC
	be = bc
	goto o
J:
	if (l|base.B2i32(O <= k))&base.B2i32(0 <= O) != 0 {
		goto aL
	}
	T = k
aM:
	if base.B2i32(T == 0)|base.B2i32(o != 120) != 0 {
		goto ag
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bb = 0
	d = bb
	e = c + 3
	aq = T
	t = bb
	as = cz + (c + cA<<8)
	f = d
	j = e
	O = aq
	l = t
	a5 = as
	goto a
ac:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a9 = cu | cv<<8
	if an == 0 {
		goto aN
	}
aO:
	m.StepsLeft = b - 1
	az = Fn6216(m, l0, c, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	if az < 0 {
		s = az
		goto b
	}
	aA = az
	ba = a9
aP:
	S = c
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	aB = cw + (S + cx<<8)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cy == 120 {
		S = aB
		goto aQ
	}
	d = aA + k
	e = aB + 3
	au = ba
	aw = aA
	f = d
	j = e
	at = au
	a6 = aw
	goto a
k:
	m.StepsLeft = b - 1
	ax = Fn6216(m, l0, c, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	if ax < 0 {
		s = ax
		goto b
	}
	R = c
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	ay = cr + (R + cs<<8)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if ct == 120 {
		R = ay
		goto aR
	}
	d = ax + k
	e = ay + 3
	f = d
	j = e
	goto a
ab:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if cp != 117 {
		goto k
	}
	a8 = 3
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if cq == 121 {
		d = k
		e = c + a8
		E = a8
		f = d
		j = e
		ap = E
		goto a
	}
	goto k
ad:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a7 = cm + (c + cn<<8)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if co == 120 {
		goto k
	}
	v = a7 + 3
	goto c
H:
	c = a5
	goto I
aN:
	if a9 == at {
		aA = a6
		ba = at
		goto aP
	}
	goto aO
aL:
	T = O
	goto aM
aH:
	bh = 4
	goto aI
aF:
	bj = 6
	goto aG
aD:
	bp = bo
	goto aE
aB:
	br = bq
	goto aC
ay:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	w = cW + (c + cX<<8)
	goto az
aA:
	bt = int32(1) << (uint(bs) % 32)
	if bt&1331 != 0 {
		goto aS
	}
	if bt&524 == 0 {
		goto aT
	}
	bu = k + 1
aU:
	d = bu
	e = w + 1
	f = d
	j = e
	goto a
aT:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	d = c0 | c1<<8 + k
	e = w + 5
	f = d
	j = e
	goto a
aS:
	bu = k
	goto aU
u:
	if ac < W {
		goto aV
	}
	aQ = W
aW:
	if ac <= 0 {
		b9 = aQ
		ca = aP
		goto q
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	W = aQ
	X = X + dt
	Y = aP
	aJ = aJ - 1
	goto au
av:
	bx = *(*int32)(unsafe.Add(a, uint32(l6+x<<2)))
	if 0 <= bx {
		ac = bx
		aP = Y
		goto u
	}
	goto aw
aX:
	if y == 0 {
		goto r
	}
	aa = y
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	aK = do + (aa + dp<<8)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dq == 120 {
		aa = aK
		goto aY
	}
	if base.B2i32(uint32(c) < uint32(aK))&base.B2i32(uint32(y) < uint32(c)) != 0 {
		goto v
	}
	ab = l4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	m.StepsLeft = b - 1
	aL = Fn6216(m, l0, y, l2, l3, n+8, l5, l6)
	a = m.M
	b = m.StepsLeft
	if aL < 0 {
		s = aL
		goto b
	}
	aM = aL
	bH = Y
a1:
	bI = 2
	*(*int32)(unsafe.Add(a, uint32(l6+x<<(uint(bI)%32)))) = aM
	bJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	aN = bJ + 1
	aO = a2 + bJ<<(uint(bI)%32)
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN < x {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = x
	ac = aM
	aP = bH
	goto u
h:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[93]))))
	Z = F + dm
	if base.B2i32(l3 == 0)|base.B2i32(55 < uint32((p-29)&255)) != 0 {
		g = Z
		goto e
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Z-1))))
	if uint32(bG) < 192 {
		g = Z
		goto e
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bG&63)+uint32(_consts[94]))))
	g = Z + dn
	goto e
a4:
	bE = 2
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((dl-15)&255) < uint32(bE) {
		goto a5
	}
	bF = 0
a6:
	F = g + bF
	goto h
a7:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	F = g + dk
	goto h
a8:
	if int32(1)<<(uint(bz)%32)&3647 != 0 {
		goto a4
	}
	bC = 2
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32((dj-15)&255) < uint32(bC) {
		goto a9
	}
	bD = 0
ba:
	F = g + bD
	goto h
bb:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[93]))))
	g = g + di
	goto e
w:
	goto aX
x:
	y = g
	goto w
bc:
	bz = p - 85
	if uint32(bz) <= 12 {
		goto a8
	}
	bA = p - 137
	if 25 < uint32(bA) {
		F = g
		goto h
	}
	bB = int32(1) << (uint(bA) % 32)
	if bB&44695552 != 0 {
		goto a7
	}
	if bB&99 == 0 {
		F = g
		goto h
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if dg|dh<<8 != x {
		goto bb
	}
	goto x
bd:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	g = de + (g + df<<8)
	goto e
ax:
	if p == 119 {
		goto bd
	}
	if p == 0 {
		y = by
		goto w
	}
	if 1 < uint32((p-125)&255) {
		goto bc
	}
	if x < by {
		goto x
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[93]))))
	g = g + db
	goto e
a9:
	bD = bC
	goto ba
a5:
	bF = bE
	goto a6
v:
	aM = 0
	bH = 1
	goto a1
a0:
	dr = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if dr == y {
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	ab = ds
	goto aZ
a3:
	*(*int32)(unsafe.Add(a, uint32(aO))) = -1
	aN = aN + 1
	aO = aO + 4
	goto a2
aV:
	aQ = ac
	goto aW
t:
	aS = 1
	aT = P
	aU = Q
	aV = k
	goto s
as:
	dG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if dG == z {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(af)))
	af = dH
	goto ar
at:
	s = ag
	goto b
an:
	bN = *(*int32)(unsafe.Add(a, uint32(l6+u<<2)))
	if 0 <= bN {
		B = bN
		D = l
		J = 3
		goto g
	}
	goto ao
l:
	b7 = 2
	*(*int32)(unsafe.Add(a, uint32(l6+u<<(uint(b7)%32)))) = I
	b8 = *(*int32)(unsafe.Add(a, uint32(l6)))
	aY = b8 + 1
	aZ = a2 + b8<<(uint(b7)%32)
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY < u {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	B = I
	D = am
	J = 3
	goto g
bg:
	if A == 0 {
		goto r
	}
	ai = A
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	aj = dZ + (ai + d0<<8)
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if d1 == 120 {
		ai = aj
		goto bh
	}
	if an != 0 {
		goto bi
	}
bj:
	if base.B2i32(uint32(c) < uint32(aj))&base.B2i32(uint32(A) < uint32(c)) != 0 {
		goto y
	}
	al = l4
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	m.StepsLeft = b - 1
	aX = Fn6216(m, l0, A, l2, l3, n+8, l5, l6)
	a = m.M
	b = m.StepsLeft
	if aX < 0 {
		s = aX
		goto b
	}
	I = aX
	am = l
	goto l
i:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[93]))))
	ah = G + dX
	if base.B2i32(l3 == 0)|base.B2i32(55 < uint32((q-29)&255)) != 0 {
		h = ah
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ah-1))))
	if uint32(bW) < 192 {
		h = ah
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bW&63)+uint32(_consts[94]))))
	h = ah + dY
	goto d
bm:
	bU = 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32((dW-15)&255) < uint32(bU) {
		goto bn
	}
	bV = 0
bo:
	G = h + bV
	goto i
bp:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	G = h + dV
	goto i
bq:
	if int32(1)<<(uint(bP)%32)&3647 != 0 {
		goto bm
	}
	bS = 2
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if uint32((dU-15)&255) < uint32(bS) {
		goto br
	}
	bT = 0
bs:
	G = h + bT
	goto i
bt:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[93]))))
	h = h + dT
	goto d
z:
	goto bg
A:
	A = h
	goto z
bu:
	bP = q - 85
	if uint32(bP) <= 12 {
		goto bq
	}
	bQ = q - 137
	if 25 < uint32(bQ) {
		G = h
		goto i
	}
	bR = int32(1) << (uint(bQ) % 32)
	if bR&44695552 != 0 {
		goto bp
	}
	if bR&99 == 0 {
		G = h
		goto i
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if dR|dS<<8 != u {
		goto bt
	}
	goto A
bv:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	h = dP + (h + dQ<<8)
	goto d
ap:
	if q == 119 {
		goto bv
	}
	if q == 0 {
		A = bO
		goto z
	}
	if 1 < uint32((q-125)&255) {
		goto bu
	}
	if u < bO {
		goto A
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[93]))))
	h = h + dM
	goto d
br:
	bT = bS
	goto bs
bn:
	bV = bU
	goto bo
bi:
	bX = 0
	i = aj
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r != 112 {
		goto bw
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	i = d3 + (i + d4<<8)
	goto f
bx:
	if b1 != 0 {
		I = aW
		am = l
		goto l
	}
	goto bj
j:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[93]))))
	ak = H + ed
	if base.B2i32(l3 == 0)|base.B2i32(55 < uint32((r-29)&255)) != 0 {
		i = ak
		goto f
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	if uint32(b6) < 192 {
		i = ak
		goto f
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b6&63)+uint32(_consts[94]))))
	i = ak + ee
	goto f
by:
	b4 = 2
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32((ec-15)&255) < uint32(b4) {
		goto bz
	}
	b5 = 0
bA:
	H = i + b5
	goto j
bB:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	H = i + eb
	goto j
bC:
	if int32(1)<<(uint(bY)%32)&3647 != 0 {
		goto by
	}
	b2 = 2
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if uint32((ea-15)&255) < uint32(b2) {
		goto bD
	}
	b3 = 0
bE:
	H = i + b3
	goto j
bF:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[93]))))
	i = i + d9
	goto f
B:
	goto bx
C:
	b1 = i
	goto B
bG:
	bY = r - 85
	if uint32(bY) <= 12 {
		goto bC
	}
	bZ = r - 137
	if 25 < uint32(bZ) {
		H = i
		goto j
	}
	b0 = int32(1) << (uint(bZ) % 32)
	if b0&44695552 != 0 {
		goto bB
	}
	if b0&99 == 0 {
		H = i
		goto j
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if d7|d8<<8 != u {
		goto bF
	}
	goto C
bH:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	i = d5 + (i + d6<<8)
	goto f
bw:
	if r == 119 {
		goto bH
	}
	if r == 0 {
		b1 = bX
		goto B
	}
	if 1 < uint32((r-125)&255) {
		goto bG
	}
	if u < bX {
		goto C
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[93]))))
	i = i + d2
	goto f
bD:
	b3 = b2
	goto bE
bz:
	b5 = b4
	goto bA
y:
	I = aW
	am = 1
	goto l
bl:
	ef = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if ef == A {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(al)))
	al = eg
	goto bk
bf:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = -1
	aY = aY + 1
	aZ = aZ + 4
	goto be
ah:
	K = 1
	L = C
	goto n
ai:
	if cc&524 == 0 {
		ei = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
		ej = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
		K = ei | ej<<8
		L = C + 5
		goto n
	}
	cd = 1
	K = cd
	L = C + cd
	goto n
aj:
	ek = base.I32_div_u_s(int32(2147483647), B)
	if uint32(ek) < uint32(K) {
		d = 65535
		e = L
		t = D
		f = d
		j = e
		l = t
		goto a
	}
	goto ak
al:
	cg = ce
	goto am
}
func Fn6231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, K, g, d, b, i, z, A, B, C, L, j, k, D, N, l int32
	var o, O, p, E, q, r, s, F, h, P, Q, t, R, u, n, v int32
	var S, w, T, U, G, H, V, I, e, f, J, W, x int32
	y = 0
	K = m.G0
	g = K - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	d = l0
	b = y
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == -2147483648 {
		goto b
	}
	if 0 <= i {
		e = d
		f = b
		goto a
	}
	switch int32(uint32(i+2147418112) >> 16) {
	case 0, 2, 8, 9, 10, 11, 12, 13, 21, 22, 29, 30, 41, 42, 43, 45, 47, 49, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		e = d
		f = b
		goto a
	case 1, 7, 14, 25, 33, 34, 35, 38:
		goto i
	case 3, 26, 32, 60, 61, 62:
		A = b
		goto c
	case 4, 27, 28, 31:
		z = b
		goto d
	case 5:
		B = b
		goto e
	case 6:
		goto j
	case 15:
		goto k
	case 16, 17, 18, 19:
		goto l
	case 20:
		goto m
	case 23:
		goto n
	case 24:
		goto o
	case 36, 37, 39:
		goto p
	case 40, 44, 46, 48, 50:
		goto q
	default:
		x = 170
	}
f:
	m.G0 = g + 16
	m.StepsLeft = c
	return x
b:
	x = 0
	goto f
r:
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = W
	goto f
a:
	J = e + 4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	d = J
	b = f
	goto h
n:
	if uint32(i+2145910769) < 2 {
		goto s
	}
	I = 0
t:
	e = d + I
	f = b
	goto a
p:
	j = g + 12
	k = g + 8
	D = 0
	N = m.G0
	l = N - 16
	m.G0 = l
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = o + 4
	E = p
	q = 2147483647
	r = o
	s = D
	F = D
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 4
	m.StepsLeft = c - 1
	h = Fn6242(m, j, l+12, k, l4, l2, l3)
	a = m.M
	c = m.StepsLeft
	if h < 0 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if R < h {
		goto w
	}
x:
	if s < h {
		goto y
	}
	u = s
z:
	if t < q {
		goto A
	}
	n = q
B:
	if h != t {
		goto C
	}
	v = F
D:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S | h
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if T<<16 == -2147418112 {
		E = w
		q = n
		r = w
		s = u
		F = v
		goto u
	}
	if v == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	U = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	if uint32(u) <= uint32(U) {
		G = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 200
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = O
G:
	H = 0
H:
	m.G0 = l + 16
	if H == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = V
	f = b
	goto a
q:
	C = d + 4
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	e = C + L<<2
	f = b
	goto a
e:
	e = d + 12
	f = B
	goto a
m:
	B = b + 1
	goto e
j:
	e = d + 16
	f = b
	goto a
c:
	e = d + 8
	f = A
	goto a
l:
	A = b + 1
	goto c
d:
	e = d + 4
	f = z
	goto a
k:
	z = b + 1
	goto d
i:
	e = d
	f = b + 1
	goto a
o:
	if 0 < b {
		goto I
	}
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
I:
	e = d
	f = b - 1
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P == 0 {
		goto J
	}
K:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if Q != -1 {
		goto G
	}
	goto F
J:
	*(*int32)(unsafe.Add(a, uint32(k))) = 125
	goto K
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+168)) = h
	goto x
y:
	u = h
	goto z
A:
	n = t
	goto B
C:
	v = 1
	goto D
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	H = 1
	goto H
E:
	G = 65535
	goto g
s:
	I = 4
	goto t
}
func Fn6236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, u, d, f, v, g, q, h, i, j, r, c, w, x, k, y int32
	var l, e, n, z, o, A, B, s, t int32
	p = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f + 4
	q = g
	h = 2147483647
	i = f
	j = p
	r = p
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 4
	m.StepsLeft = b - 1
	c = Fn6242(m, l0, d+12, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if c < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l4)+168))
	if y < c {
		goto d
	}
e:
	if j < c {
		goto f
	}
	l = j
g:
	if k < h {
		goto h
	}
	e = h
i:
	if c != k {
		goto j
	}
	n = r
k:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z | c
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if A<<16 == -2147418112 {
		q = o
		h = e
		i = o
		j = l
		r = n
		goto b
	}
	if n == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	B = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	if uint32(l) <= uint32(B) {
		s = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 200
m:
	*(*int32)(unsafe.Add(a, uint32(l4)+84)) = v
n:
	t = 0
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l4)+84))
	if x != -1 {
		goto n
	}
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 125
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+168)) = c
	goto e
f:
	l = c
	goto g
h:
	e = k
	goto i
j:
	n = 1
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	t = 1
	goto o
l:
	s = 65535
	goto a
}
func Fn6242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ce, c, a4, a5, d, az, W, t, n, H, u, o, cf, e, p int32
	var ab, a6, a7, a8, cg, aA, C, D, a9, ch, ba, bb, ac, X, ci, bc int32
	var bd, be, cj, E, q, f, ad, bf, bg, bh, bi, ck, cl, cm, bj, r int32
	var s, bk, cn, ae, aB, co, af, bl, cp, ag, aC, cq, aD, bm, aE, aF int32
	var aG, bn, I, cr, cs, aH, ct, aI, ah, aJ, cu, aK, cv, cw, bo, bp int32
	var cx, ai, cy, bq, cz, aL, R, cA, cB, cC, aM, aN, aO, br, bs, bt int32
	var aP, bu, aQ, cD, cE, cF, cG, aj, cH, bv, cI, v, ak, cJ, cK, F int32
	var aR, bw, bx, g, j, al, by, bz, bA, cL, bB, w, x, bC, cM, bD int32
	var bE, am, bF, an, cN, cO, aS, bG, bH, cP, ao, cQ, J, cR, aT, cS int32
	var aU, aV, aW, bI, ap, aq, bJ, cT, cU, bK, cV, S, cW, h, k, ar int32
	var bL, bM, bN, cX, bO, y, z, bP, cY, bQ, bR, aX, bS, K, as, Y int32
	var bT, cZ, at, c0, L, c1, aY, c2, c3, c4, aZ, a0, a1, bU, au, av int32
	var bV, c5, c6, bW, c7, T, bX, c8, bY, c9, aw, Z, bZ, da, b0, b1 int32
	var a2, b2, i, l, ax, b3, b4, b5, db, b6, A, B, b7, dc, b8, b9 int32
	var ay, ca, a3, N, G, O, P, Q, U, V, cb, dd, cc, cd int32
	aa = 0
	ce = m.G0
	c = ce - 32
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a5 + 1
	if a5 <= 2000 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 135
a:
	cd = -1
T:
	m.G0 = c + 32
	m.StepsLeft = b
	return cd
S:
	d = a4
	az = aa
	W = aa
	t = aa
	n = aa
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= H {
		goto V
	}
	u = 1
	o = 0
	switch int32(uint32(H+2147418112) >> 16) {
	case 0, 24:
		ca = d
		goto y
	case 1, 25, 33:
		bS = o
		goto z
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	case 8, 21, 43, 45, 47, 49:
		P = o
		Q = o
		U = t
		V = n
		goto j
	case 9, 13:
		goto ac
	default:
	case 11, 22:
		N = u
		G = u
		O = n
		goto i
	case 14:
		goto ad
	case 15:
		goto ae
	case 16, 17, 18, 19:
		K = o
		as = 12
		goto k
	case 20:
		goto af
	case 23:
		goto ag
	case 26:
		goto ah
	case 31:
		goto ai
	case 32:
		goto A
	case 34, 35, 38:
		goto aj
	case 36, 37, 39:
		goto ak
	case 40, 44, 46, 48, 50:
		goto al
	case 41, 42:
		goto am
	case 57, 58, 59:
		aw = o
		Z = u
		goto B
	case 60, 61, 62:
		goto an
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 125
	goto a
ao:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cc = dd + 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cc
	d = cc
	az = Q
	W = P
	t = cb
	n = Q + V
	goto U
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 187
	goto a
j:
	cb = P + U
	if cb < 65536 {
		goto ao
	}
	goto C
h:
	P = 0
	Q = o
	U = t
	V = n
	goto j
i:
	if t^2147483647 < G {
		goto C
	}
	P = G
	Q = N
	U = t
	V = O
	goto j
o:
	N = 1
	G = a3
	O = n
	goto i
V:
	a3 = 1
	goto o
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ca
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	cd = t
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 190
	goto a
am:
	b2 = 0
	i = d
	l = b2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = int32(uint32(ax) >> 16)
	switch b3 - 32768 {
	case 0:
		b6 = 0
		goto D
	case 1:
		goto aq
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto ar
	case 3:
		goto as
	default:
	case 13:
		goto at
	case 24:
		goto au
	case 25:
		goto av
	case 41, 45, 47, 49, 51:
		goto aw
	}
	if ax < 0 {
		A = i
		B = l
		goto d
	}
	b8 = i
	b9 = l
ax:
	i = b8 + 4
	l = b9
	goto ap
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	N = u
	G = u
	O = n
	goto i
B:
	bZ = 0
	if base.B2i32(W == bZ)|base.B2i32(Z == bZ) != 0 {
		goto E
	}
	da = base.I32_div_u_s(t^2147483647, W)
	if uint32(Z-1) <= uint32(da) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 187
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bY == 65536 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = c9
	Z = bY
	goto B
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = c8
	G = bX
	O = n
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + as
	Y = c + 24
	bT = c + 28
	cZ = m.G0
	at = cZ - 16
	m.G0 = at
	c0 = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	L = c0 + K<<3
	if K <= 0 {
		goto q
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if c1&32 != 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if aY&1073741824 != 0 {
		T = -1
		goto l
	}
	if 0 <= aY {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	c3 = Fn6243(m, c2, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(bT))) = c4
	T = aY & 65535
l:
	m.G0 = at + 16
	if T < 0 {
		goto a
	}
	bX = T
	goto F
z:
	K = bS
	as = 4
	goto k
ab:
	bS = H & 65535
	goto z
af:
	K = o
	as = 16
	goto k
ad:
	K = o
	as = 4
	goto k
ae:
	h = d + 4
	k = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = int32(uint32(ar) >> 16)
	switch bL - 32768 {
	case 0:
		bO = 0
		goto G
	case 1:
		goto az
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto aA
	case 3:
		goto aB
	default:
	case 13:
		goto aC
	case 24:
		goto aD
	case 25:
		goto aE
	case 41, 45, 47, 49, 51:
		goto aF
	}
	if ar < 0 {
		y = h
		z = k
		goto e
	}
	bQ = h
	bR = k
aG:
	h = bQ + 4
	k = bR
	goto ay
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(l5)+112))
	if uint32(cJ) < uint32(v) {
		goto aH
	}
	if v == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l5)+120))
	F = cK
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if aR == -2147483648 {
		goto H
	}
	if aR&-65536 == -2147155968 {
		goto aJ
	}
	if v|-2146959360 == aR {
		goto H
	}
	bw = F
aK:
	F = bw + 4
	goto aI
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = bv
	ak = cI
	goto m
ai:
	bv = H & 65535
	goto I
W:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+105)))
	if cF&2 != 0 {
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cG&32 != 0 {
		goto c
	}
	aj = H & 65535
	if 9 < uint32(aj) {
		bv = aj
		goto I
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l5+44+aj<<2)))
	v = aj
	ak = cH
	goto m
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l5)+96))
	aL = o
	R = cz
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(cA) <= uint32(aL) {
		goto J
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(R+8))))
	if cB == bq {
		goto aM
	}
aN:
	aL = aL + 1
	R = R + 12
	goto aL
X:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+105)))
	if cx&2 != 0 {
		goto c
	}
	goto A
ak:
	af = c + 24
	bl = 0
	cp = m.G0
	ag = cp - 16
	m.G0 = ag
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	cq = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = aC + 4
	bm = aD
	aE = 2147483647
	aF = aC
	aG = bl
	bn = bl
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bm + 4
	m.StepsLeft = b - 1
	I = Fn6242(m, af, ag+12, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if I < 0 {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(l5)+168))
	if ct < I {
		goto aQ
	}
aR:
	if aG < I {
		goto aS
	}
	aI = aG
aT:
	if aH < aE {
		goto aU
	}
	ah = aE
aV:
	if I != aH {
		goto aW
	}
	aJ = bn
aX:
	cu = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cu | I
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+2)))
	if cv<<16 == -2147418112 {
		bm = aK
		aE = ah
		aF = aK
		aG = aI
		bn = aJ
		goto aO
	}
	if aJ == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ah
	cw = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	if uint32(aI) <= uint32(cw) {
		bo = ah
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 200
aZ:
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = cq
a0:
	bp = 0
a1:
	m.G0 = ag + 16
	if bp != 0 {
		P = o
		Q = o
		U = t
		V = n
		goto j
	}
	goto a
aj:
	bc = d + 4
	bd = c + 24
	be = 0
	cj = m.G0
	E = cj - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = be
	q = bc
	f = be
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if ad == -2147483648 {
		goto r
	}
	if 0 <= ad {
		r = q
		s = f
		goto b
	}
	switch int32(uint32(ad+2147418112) >> 16) {
	case 0, 2, 8, 9, 10, 11, 12, 13, 21, 22, 29, 30, 41, 42, 43, 45, 47, 49, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		r = q
		s = f
		goto b
	case 1, 7, 14, 25, 33, 34, 35, 38:
		goto a3
	case 3, 26, 32, 60, 61, 62:
		bg = f
		goto L
	case 4, 27, 28, 31:
		bf = f
		goto M
	case 5:
		bh = f
		goto N
	case 6:
		goto a4
	case 15:
		goto a5
	case 16, 17, 18, 19:
		goto a6
	case 20:
		goto a7
	case 23:
		goto a8
	case 24:
		goto a9
	case 36, 37, 39:
		goto ba
	case 40, 44, 46, 48, 50:
		goto bb
	default:
		ae = 170
	}
O:
	m.G0 = E + 16
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	if ae != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	co = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	switch base.I32_rotl(co+2144075776, int32(16)) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8:
		goto bc
	case 9, 10, 11:
		goto bd
	default:
		P = 0
		Q = o
		U = t
		V = n
		goto j
	}
ag:
	X = H & 65535
	if X == 17 {
		goto be
	}
	if X == 22 {
		goto a
	}
	if 16 < uint32(X-6) {
		goto h
	}
	if X != 14 {
		goto P
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l5)+104))
	if ci&524288 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 136
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 16
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 12
	goto h
ac:
	e = d
	p = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = int32(uint32(ab) >> 16)
	switch a6 - 32768 {
	case 0:
		aA = 0
		goto s
	case 1:
		goto bg
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto bh
	case 3:
		goto bi
	default:
	case 13:
		goto bj
	case 24:
		goto bk
	case 25:
		goto bl
	case 41, 45, 47, 49, 51:
		goto bm
	}
	if ab < 0 {
		C = e
		D = p
		goto g
	}
	ba = e
	bb = p
bn:
	e = ba + 4
	p = bb
	goto bf
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	goto h
al:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + cf<<2 + 4
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	if ac != 0 {
		N = u
		G = u
		O = n
		goto i
	}
	goto p
g:
	a9 = a6 & 32767
	if 63 < uint32(a9) {
		goto bo
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[96]))))
	ba = C + ch<<2
	bb = D
	goto bn
s:
	ac = aA
	goto t
bj:
	aA = e
	goto s
bl:
	if p == 0 {
		goto bp
	}
	C = e
	D = p - 1
	goto g
bg:
	if 1|p != 0 {
		C = e
		D = p
		goto g
	}
	aA = e
	goto s
bh:
	C = e
	D = p + 1
	goto g
bm:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = e + cg<<2
	D = p
	goto g
bk:
	a8 = ab & 65535
	if 2 <= uint32(a8-27) {
		goto bq
	}
	C = e + 8
	D = p
	goto g
bi:
	if 9 < uint32(ab&65534) {
		goto br
	}
	a7 = 0
bs:
	C = e + a7
	D = p
	goto g
br:
	a7 = 4
	goto bs
bq:
	if 1 < uint32(a8-15) {
		C = e
		D = p
		goto g
	}
	C = e + 4
	D = p
	goto g
bp:
	ac = e
	goto t
bo:
	ac = 0
	goto t
be:
	N = u
	G = 2
	O = n
	goto i
P:
	if 1 < uint32(X-15) {
		a3 = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	a3 = u
	goto o
r:
	ae = 0
	goto O
bt:
	cn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ae = cn
	goto O
b:
	bk = r + 4
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bk
	q = bk
	f = s
	goto a2
a8:
	if uint32(ad+2145910769) < 2 {
		goto bu
	}
	bj = 0
bv:
	r = q + bj
	s = f
	goto b
ba:
	m.StepsLeft = b - 1
	cl = Fn6236(m, E+12, E+8, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto bt
	}
	cm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = cm
	s = f
	goto b
bb:
	bi = q + 4
	ck = *(*int32)(unsafe.Add(a, uint32(bi)))
	r = bi + ck<<2
	s = f
	goto b
N:
	r = q + 12
	s = bh
	goto b
a7:
	bh = f + 1
	goto N
a4:
	r = q + 16
	s = f
	goto b
L:
	r = q + 8
	s = bg
	goto b
a6:
	bg = f + 1
	goto L
M:
	r = q + 4
	s = bf
	goto b
a5:
	bf = f + 1
	goto M
a3:
	r = q
	s = f + 1
	goto b
a9:
	if 0 < f {
		goto bw
	}
	if bd == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = q
	goto r
bw:
	r = q
	s = f - 1
	goto b
bu:
	bj = 4
	goto bv
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB + 12
	goto h
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB + 4
	goto h
aP:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cr == 0 {
		goto bx
	}
by:
	cs = *(*int32)(unsafe.Add(a, uint32(l5)+84))
	if cs != -1 {
		goto a0
	}
	goto aZ
bx:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 125
	goto by
aQ:
	*(*int32)(unsafe.Add(a, uint32(l5)+168)) = I
	goto aR
aS:
	aI = I
	goto aT
aU:
	ah = aH
	goto aV
aW:
	aJ = 1
	goto aX
K:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bo
	bp = 1
	goto a1
aY:
	bo = 65535
	goto K
bz:
	if H&-65536 == -2145320960 {
		v = aQ
		ak = ai
		goto m
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(R+10))))
	if cD != 0 {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cE&32 == 0 {
		v = aQ
		ak = ai
		goto m
	}
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 115
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = ai
	goto a
bA:
	aQ = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if aQ != 0 {
		goto bz
	}
	goto J
aM:
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = ai + cy
	aN = cC
	aO = bq
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		goto bC
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if br != bs {
		goto bD
	}
	aP = 1
	aM = aM + aP
	aN = aN + aP
	aO = aO - aP
	goto bB
Q:
	if bu == 0 {
		goto bA
	}
	goto aN
bE:
	bu = bt
	goto Q
bC:
	bu = 0
	goto Q
bD:
	if uint32(bs) < uint32(br) {
		goto bF
	}
	bt = -1
bG:
	goto bE
bF:
	bt = 1
	goto bG
aH:
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = 115
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	bx = F + 4
	g = bx
	j = 0
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	by = int32(uint32(al) >> 16)
	switch by - 32768 {
	case 0:
		bB = 0
		goto R
	case 1:
		goto bJ
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto bK
	case 3:
		goto bL
	default:
	case 13:
		goto bM
	case 24:
		goto bN
	case 25:
		goto bO
	case 41, 45, 47, 49, 51:
		goto bP
	}
	if al < 0 {
		w = g
		x = j
		goto f
	}
	bD = g
	bE = j
bQ:
	g = bD + 4
	j = bE
	goto bI
H:
	goto bH
aJ:
	bw = F + 4
	goto aK
u:
	if am == 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(uint32(F) < uint32(bF))&base.B2i32(uint32(bF) < uint32(am)) != 0 {
		goto c
	}
	an = l4
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	aS = c + 12
	bG = c + 28
	bH = 16
	cP = m.G0
	ao = cP - bH
	m.G0 = ao
	cQ = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	J = cQ + v<<3
	if v <= 0 {
		goto v
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cR&32 != 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if aT&1073741824 != 0 {
		S = -1
		goto n
	}
	if 0 <= aT {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(bG))) = cS
	S = aT & 65535
n:
	m.G0 = ao + 16
	if 0 <= S {
		bX = S
		goto F
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cW == 0 {
		goto c
	}
	goto a
f:
	bC = by & 32767
	if 63 < uint32(bC) {
		goto bT
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[96]))))
	bD = w + cM<<2
	bE = x
	goto bQ
R:
	am = bB
	goto u
bM:
	w = g
	x = j
	goto f
bO:
	if j == 0 {
		goto bU
	}
	w = g
	x = j - 1
	goto f
bJ:
	if 2|j != 0 {
		w = g
		x = j
		goto f
	}
	bB = g
	goto R
bK:
	w = g
	x = j + 1
	goto f
bP:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = g + cL<<2
	x = j
	goto f
bN:
	bA = al & 65535
	if 2 <= uint32(bA-27) {
		goto bV
	}
	w = g + 8
	x = j
	goto f
bL:
	if 9 < uint32(al&65534) {
		goto bW
	}
	bz = 0
bX:
	w = g + bz
	x = j
	goto f
bW:
	bz = 4
	goto bX
bV:
	if 1 < uint32(bA-15) {
		w = g
		x = j
		goto f
	}
	w = g + 4
	x = j
	goto f
bU:
	am = g
	goto u
bT:
	am = 0
	goto u
bS:
	cN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if cN == F {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(an)))
	an = cO
	goto bR
v:
	aU = 2147483647
	aV = -1
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aW = Fn6242(m, aS, ao+12, l2, l3, c+bH, l5)
	a = m.M
	b = m.StepsLeft
	if aW < 0 {
		goto bZ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if bI < aU {
		goto b0
	}
	ap = aU
b1:
	if aV < aW {
		goto b2
	}
	aq = aV
b3:
	bJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	cT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cT != -2145845248 {
		goto b4
	}
	if 0 < v {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(bG))) = ap
	S = aq
	goto n
bZ:
	bK = -1
	if v <= 0 {
		S = bK
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cV | 1073741824
	S = bK
	goto n
b0:
	ap = bI
	goto b1
b2:
	aq = aW
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bJ + 4
	aU = ap
	aV = aq
	goto bY
b5:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ap
	cU = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aq | cU | -2147483648
	goto b6
w:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	goto h
e:
	bP = bL & 32767
	if 63 < uint32(bP) {
		goto b7
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[96]))))
	bQ = y + cY<<2
	bR = z
	goto aG
G:
	aX = bO
	goto w
aC:
	y = h
	z = k
	goto e
aE:
	if k == 0 {
		goto b8
	}
	y = h
	z = k - 1
	goto e
az:
	if 2|k != 0 {
		y = h
		z = k
		goto e
	}
	bO = h
	goto G
aA:
	y = h
	z = k + 1
	goto e
aF:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = h + cX<<2
	z = k
	goto e
aD:
	bN = ar & 65535
	if 2 <= uint32(bN-27) {
		goto b9
	}
	y = h + 8
	z = k
	goto e
aB:
	if 9 < uint32(ar&65534) {
		goto ca
	}
	bM = 0
cb:
	y = h + bM
	z = k
	goto e
ca:
	bM = 4
	goto cb
b9:
	if 1 < uint32(bN-15) {
		y = h
		z = k
		goto e
	}
	y = h + 4
	z = k
	goto e
b8:
	aX = h
	goto w
b7:
	aX = 0
	goto w
q:
	aZ = 2147483647
	a0 = -1
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a1 = Fn6242(m, Y, at+12, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if a1 < 0 {
		goto cd
	}
	bU = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if bU < aZ {
		goto ce
	}
	au = aZ
cf:
	if a0 < a1 {
		goto cg
	}
	av = a0
ch:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if c5 != -2145845248 {
		goto ci
	}
	if 0 < K {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(bT))) = au
	T = av
	goto l
cd:
	bW = -1
	if K <= 0 {
		T = bW
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c7 | 1073741824
	T = bW
	goto l
ce:
	au = bU
	goto cf
cg:
	av = a1
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV + 4
	aZ = au
	a0 = av
	goto cc
cj:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	c6 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = av | c6 | -2147483648
	goto ck
E:
	if aw != 0 {
		goto cl
	}
	b0 = az
cm:
	b1 = n - b0
	if aw != 0 {
		goto cn
	}
	a2 = 0
co:
	if Z == 0 {
		goto cp
	}
	N = a2
	G = (Z - 1) * W
	O = b1
	goto i
cl:
	b0 = 0
	goto cm
cn:
	a2 = (aw - 1) * az
	goto co
cp:
	P = o
	Q = a2
	U = t - W
	V = b1
	goto j
x:
	if ay != 0 {
		ca = ay
		goto y
	}
	goto p
d:
	b7 = b3 & 32767
	if 63 < uint32(b7) {
		goto cq
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[96]))))
	b8 = A + dc<<2
	b9 = B
	goto ax
D:
	ay = b6
	goto x
at:
	A = i
	B = l
	goto d
av:
	if l == 0 {
		goto cr
	}
	A = i
	B = l - 1
	goto d
aq:
	if b2|l != 0 {
		A = i
		B = l
		goto d
	}
	b6 = i
	goto D
ar:
	A = i
	B = l + 1
	goto d
aw:
	db = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = i + db<<2
	B = l
	goto d
au:
	b5 = ax & 65535
	if 2 <= uint32(b5-27) {
		goto cs
	}
	A = i + 8
	B = l
	goto d
as:
	if 9 < uint32(ax&65534) {
		goto ct
	}
	b4 = 0
cu:
	A = i + b4
	B = l
	goto d
ct:
	b4 = 4
	goto cu
cs:
	if 1 < uint32(b5-15) {
		A = i
		B = l
		goto d
	}
	A = i + 4
	B = l
	goto d
cr:
	ay = i
	goto x
cq:
	ay = 0
	goto x
}
func Fn6244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, i, D, g, E, n, F, b, c, j, s, t, u, G, v, e int32
	var f, w, H, x, y, o, I, p, q, r, z, k, l, A, J, K int32
	var B, L, h int32
	C = m.G0
	i = C - 16
	m.G0 = i
	D = *(*int32)(unsafe.Add(a, uint32(l7)+128))
	g = D + l5<<3
	if l5 <= 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+110)))
	if E&32 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n&1073741824 != 0 {
		h = -1
		goto b
	}
	if 0 <= n {
		goto c
	}
	if l2 != 0 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	h = n & 65535
b:
	m.G0 = i + 16
	m.StepsLeft = d
	return h
c:
	p = 2147483647
	q = -1
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	r = Fn6242(m, l0, i+12, l3, l4, l6, l7)
	a = m.M
	d = m.StepsLeft
	if r < 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z < p {
		goto j
	}
	k = p
k:
	if q < r {
		goto l
	}
	l = q
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if J != -2145845248 {
		goto n
	}
	if 0 < l5 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	h = l
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = F
	c = 0
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	s = int32(uint32(j) >> 16)
	switch s - 32768 {
	case 0:
		v = 0
		goto e
	case 1:
		goto r
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto s
	case 3:
		goto t
	default:
	case 13:
		goto u
	case 24:
		goto v
	case 25:
		goto w
	case 41, 45, 47, 49, 51:
		goto x
	}
	if j < 0 {
		e = b
		f = c
		goto a
	}
	x = b
	y = c
y:
	b = x + 4
	c = y
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto g
a:
	w = s & 32767
	if 63 < uint32(w) {
		goto z
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[96]))))
	x = e + H<<2
	y = f
	goto y
e:
	o = v
	goto d
u:
	e = b
	f = c
	goto a
w:
	if c == 0 {
		goto A
	}
	e = b
	f = c - 1
	goto a
r:
	if 2|c != 0 {
		e = b
		f = c
		goto a
	}
	v = b
	goto e
s:
	e = b
	f = c + 1
	goto a
x:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = b + G<<2
	f = c
	goto a
v:
	u = j & 65535
	if 2 <= uint32(u-27) {
		goto B
	}
	e = b + 8
	f = c
	goto a
t:
	if 9 < uint32(j&65534) {
		goto C
	}
	t = 0
D:
	e = b + t
	f = c
	goto a
C:
	t = 4
	goto D
B:
	if 1 < uint32(u-15) {
		e = b
		f = c
		goto a
	}
	e = b + 4
	f = c
	goto a
A:
	o = b
	goto d
z:
	o = 0
	goto d
i:
	B = -1
	if l5 <= 0 {
		h = B
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L | 1073741824
	h = B
	goto b
j:
	k = z
	goto k
l:
	l = r
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A + 4
	p = k
	q = l
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l | K | -2147483648
	goto p
}
func Fn6312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var A, fZ, rI, f0, rJ, a6, a7, rK, rL, f1, rM, rN, rO, cK, a8, rP int32
	var rQ, rR, rS, f2, a9, af, cL, rT, h, e, f3, f4, f5, cM, aS, ba int32
	var f6, rU, rV, f7, rW, rX, bb, f8, cN, f9, ga, gb, ag, gc, gd, bc int32
	var ge, rY, bd, gf, gg, rZ, r0, r1, r2, cO, cP, gh, be, bf, ah, E int32
	var cQ, gi, gj, F, bg, gk, gl, gm, bh, gn, gp, gq, gr, r3, r4, G int32
	var gs, cR, gt, r5, r6, gu, gv, bi, gw, r, k, r7, bj, B, gx, gy int32
	var cS, bk, gz, H, bl, gA, gB, gC, bm, gD, gE, gF, gG, r8, r9, I int32
	var gH, cT, gI, sa, sb, gJ, gK, bn, ai, sc, gL, gM, cU, sd, gN, gO int32
	var gP, se, gQ, sf, sg, gR, gS, gT, gU, gV, sh, gW, J, bo, gX, gY int32
	var gZ, bp, g0, g1, g2, g3, si, sj, K, g4, cV, g5, sk, sl, g6, g7 int32
	var bq, g8, g9, sm, ha, cW, sn, br, hb, so, aj, hc, hd, bs, sp, sq int32
	var sr, cX, cY, cZ, he, hf, bt, hg, hh, c0, ss, c1, st, bu, hi, hj int32
	var su, sv, sw, c2, sx, hk, sy, sz, c3, hl, hm, hn, c4, c5, bv, ho int32
	var bw, hp, sA, sB, sC, sD, sE, c6, ak, hq, c7, hr, c8, hs, c9, ht int32
	var da, hu, sF, sG, hv, hw, hx, sH, sI, l, hy, hz, sJ, hA, sK, hB int32
	var sL, hC, sM, hD, sN, hE, sO, hF, sP, hG, sQ, hH, sR, hI, sS, hJ int32
	var sT, hK, sU, hL, sV, sW, bx, hM, aT, hN, hO, db, sX, hP, hQ, hR int32
	var al, hS, aU, dc, hT, hU, hV, hW, hX, hY, hZ, dd, h0, h1, by, h2 int32
	var h3, h4, am, de, sY, i, f, h5, h6, h7, df, aV, bz, h8, sZ, s0 int32
	var h9, s1, s2, bA, ia, dg, ib, ic, id, an, ie, ig, bB, ih, s3, bC int32
	var ii, ij, s4, s5, s6, s7, dh, di, ik, bD, bE, ao, L, dj, il, im int32
	var N, bF, in, io, ip, bG, iq, ir, is, it, s8, s9, O, iu, dk, iv int32
	var ta, tb, iw, ix, bH, iy, s, n, tc, bI, C, iz, iA, dl, bJ, iB int32
	var P, bK, iC, iD, iE, bL, iF, iG, iH, iI, td, te, Q, iJ, dm, iK int32
	var tf, tg, iL, iM, bM, ap, th, iN, iO, dn, ti, iP, iQ, iR, tj, iS int32
	var tk, tl, iT, iU, iV, iW, iX, tm, iY, R, bN, iZ, i0, i1, bO, i2 int32
	var i3, i4, i5, tn, to, S, i6, do, i7, tp, tq, i8, i9, bP, ja, jb int32
	var tr, jc, dp, ts, bQ, jd, tt, aq, je, jf, bR, tu, tv, tw, dq, dr int32
	var ds, jg, jh, bS, ji, jj, dt, tx, du, ty, bT, jk, jl, tz, tA, tB int32
	var dv, tC, jm, tD, tE, dw, jn, jo, jp, dx, dy, bU, jq, bV, jr, tF int32
	var tG, tH, tI, tJ, dz, ar, js, dA, jt, dB, ju, dC, jv, dD, jw, tK int32
	var tL, jx, jy, jz, tM, tN, o, jA, jB, tO, jC, tP, jD, tQ, jE, tR int32
	var jF, tS, jG, tT, jH, tU, jI, tV, jJ, tW, jK, tX, jL, tY, jM, tZ int32
	var jN, t0, t1, bW, jO, aW, jP, jQ, dE, t2, jR, jS, jT, as, jU, aX int32
	var dF, jV, jW, jX, jY, jZ, j0, j1, dG, j2, j3, bX, j4, j5, j6, dH int32
	var T, dI, t3, j7, j8, j9, ka, t, dJ, dK, dL, dM, dN, kb, at, bY int32
	var kc, t4, t5, kd, t6, t7, t8, t9, ua, ub, uc, ud, ke, ue, kf, kg int32
	var kh, ki, kj, kk, kl, km, kn, dO, bZ, dP, uf, ko, kp, kq, kr, u int32
	var dQ, dR, dS, dT, dU, ks, au, b0, kt, ug, uh, ku, ui, uj, uk, ul int32
	var um, un, uo, up, kv, uq, kw, kx, ky, kz, kA, kB, kC, kD, kE, av int32
	var dV, ur, j, g, kF, kG, kH, dW, aY, b1, kI, us, ut, kJ, uu, uv int32
	var b2, kK, dX, kL, kM, kN, aw, kO, kP, b3, kQ, uw, b4, kR, kS, ux int32
	var uy, uz, uA, dY, dZ, kT, b5, b6, ax, U, d0, kU, kV, V, b7, kW int32
	var kX, kY, b8, kZ, k0, k1, k2, uB, uC, W, k3, d1, k4, uD, uE, k5 int32
	var k6, b9, k7, v, p, uF, ca, D, k8, k9, d2, cb, la, X, cc, lb int32
	var lc, ld, cd, le, lf, lg, lh, uG, uH, Y, li, d3, lj, uI, uJ, lk int32
	var ll, ce, ay, uK, lm, ln, d4, uL, lo, lp, lq, uM, lr, uN, uO, ls int32
	var lt, lu, lv, lw, uP, lx, Z, cf, ly, lz, lA, cg, lB, lC, lD, lE int32
	var uQ, uR, aa, lF, d5, lG, uS, uT, lH, lI, ch, lJ, lK, uU, lL, d6 int32
	var uV, ci, lM, uW, az, lN, lO, cj, uX, uY, uZ, d7, d8, d9, lP, lQ int32
	var ck, lR, lS, ea, u0, eb, u1, cl, lT, lU, u2, u3, u4, ec, u5, lV int32
	var u6, u7, ed, lW, lX, lY, ee, ef, cm, lZ, cn, l4, u8, u9, va, vb int32
	var vc, eg, aA, l5, eh, l6, ei, l7, ej, l8, ek, l9, vd, ve, ma, mb int32
	var mc, vf, vg, q, md, me, vh, mf, vi, mg, vj, mh, vk, mi, vl, mj int32
	var vm, mk, vn, ml, vo, mm, vp, mn, vq, mo, vr, mp, vs, mq, vt, vu int32
	var co, mr, aZ, ms, mt, el, vv, mu, mv, mw, aB, mx, a0, em, my, mz int32
	var mA, mB, mC, mD, mE, en, mF, mG, cp, mH, mI, mJ, vw, vx, vy, vz int32
	var vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, mK, d, eo int32
	var mL, vN, ep, mM, vO, mN, eq, cq, vP, mO, mP, mQ, vQ, mR, vR, vS int32
	var mS, er, cr, vT, mT, mU, mV, vU, mW, vV, vW, mX, mY, vX, mZ, es int32
	var cs, m0, m1, vY, m2, vZ, v0, m3, v1, m4, v2, m5, aC, v3, m6, v4 int32
	var m7, v5, m8, v6, m9, na, v7, v8, v9, wa, wb, et, ct, wc, nb, nc int32
	var nd, wd, ne, we, wf, nf, wg, wh, wi, ng, wj, nh, wk, wl, eu, wm int32
	var ni, ev, ew, nj, ex, wn, nk, ey, nl, nm, nn, wo, no, wp, wq, np int32
	var nq, wr, nr, cu, ez, ws, ns, eA, eB, nt, nu, wt, nv, wu, wv, nw int32
	var nx, ny, cv, ab, ww, eC, eD, nz, nA, nB, wx, nC, wy, wz, nD, nE int32
	var nF, nG, nH, eE, cw, nI, eF, nJ, nK, cx, eG, nL, eH, nM, nN, wA int32
	var nO, wB, wC, nP, nQ, nR, eI, ac, wD, eJ, eK, nS, nT, nU, wE, nV int32
	var wF, wG, nW, nX, wH, wI, a1, nY, nZ, wJ, cy, eL, wK, n0, n1, n2 int32
	var n3, wL, n4, wM, wN, n5, n6, wO, wP, eM, aD, eN, eO, a2, n7, n8 int32
	var n9, wQ, oa, wR, wS, ob, eP, aE, oc, od, oe, wT, of, wU, wV, og int32
	var eQ, aF, eR, oh, oi, oj, wW, ok, wX, wY, ol, om, eS, cz, on, eT int32
	var wZ, oo, eU, op, oq, w0, or, w1, w2, os, ot, ou, eV, ov, eW, eX int32
	var ow, ox, oy, eY, aG, eZ, e0, w, e1, oz, oA, aH, a3, oB, w3, oC int32
	var cA, w4, oD, oE, e2, oF, oG, w5, oH, w6, w7, oI, oJ, w8, e3, oK int32
	var x, w9, oL, oM, oN, e4, oO, oP, xa, oQ, xb, xc, oR, oS, xd, e5 int32
	var oT, cB, xe, oU, e6, e7, oV, oW, xf, oX, xg, xh, oY, oZ, aI, e8 int32
	var e9, o0, o1, o2, xi, o3, xj, xk, o4, xl, xm, o5, o6, fa, fb, o7 int32
	var o8, xn, o9, xo, xp, pa, pb, aJ, fc, fd, pc, pd, pe, xq, pf, xr int32
	var xs, pg, xt, xu, ph, fe, ff, pi, pj, xv, pk, xw, xx, pl, pm, aK int32
	var fg, fh, pn, po, pp, xy, pq, xz, xA, pr, xB, xC, aL, ps, xD, pt int32
	var pu, pv, pw, px, py, pz, pA, fi, fj, pB, pC, pD, fk, aM, fl, fm int32
	var y, fn, pE, pF, aN, a4, pG, xE, pH, cC, xF, pI, pJ, fo, pK, pL int32
	var xG, pM, xH, xI, pN, pO, xJ, fp, pP, z, xK, pQ, pR, pS, fq, pT int32
	var pU, xL, pV, xM, xN, pW, pX, xO, fr, pY, cD, xP, pZ, fs, ft, p0 int32
	var p1, xQ, p2, xR, xS, p3, p4, aO, fu, fv, p5, p6, p7, xT, p8, xU int32
	var xV, p9, xW, xX, qa, qb, fw, fx, qc, qd, xY, qe, xZ, x0, qf, qg int32
	var aP, fy, fz, qh, qi, qj, x1, qk, x2, x3, ql, x4, x5, qm, fA, fB int32
	var qn, qo, x6, qp, x7, x8, qq, qr, aQ, fC, fD, qs, qt, qu, x9, qv int32
	var ya, yb, qw, yc, yd, aR, qx, ye, qy, qz, qA, qB, qC, qD, qE, qF int32
	var qG, yf, yg, fE, yh, qH, fF, fG, qI, fH, yi, qJ, fI, qK, qL, qM int32
	var yj, qN, yk, yl, qO, qP, ym, qQ, fJ, qR, fK, yn, qS, fL, fM, qT int32
	var qU, yo, qV, yp, yq, qW, qX, qY, cE, ad, yr, fN, fO, qZ, q0, q1 int32
	var ys, q2, yt, yu, q3, q4, q5, q6, q7, fP, cF, q8, fQ, q9, ra, fR int32
	var rb, fS, rc, fT, rd, re, yv, rf, yw, yx, rg, rh, ri, fU, ae, yy int32
	var fV, fW, rj, rk, rl, yz, rm, yA, yB, rn, ro, yC, yD, a5, rp, rq int32
	var yE, cG, fX, yF, rr, rs, rt, ru, yG, rv, yH, yI, rw, rx, yJ, fY int32
	var ry, rz, rA, c, yK, rB, rC, rD, yL, yM, rE, yN, yO, rF, yP, yQ int32
	var rG, yR, rH int32
	var cH, cI, cJ int64
	_, _, _, _, _, _, _, _ = rY, s3, ue, uq, uw, wj, xD, ye
	A = l2
	fZ = 0
	rI = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if fZ < rI {
		goto W
	}
	er = A + 5
E:
	if base.B2i32(l1 == 0)|base.B2i32(uint32(er) < uint32(A+4)) != 0 {
		goto X
	}
Y:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if 14 <= cr {
		goto Z
	}
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	mZ = int32(int64(vX) | int64(l3<<(uint(cr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(mZ)
	es = mZ
	cs = cr + 3
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = cs
	if 9 <= cs {
		goto ab
	}
	if cs <= 0 {
		goto F
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m3 + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m3+v1))) = uint8(es)
F:
	m4 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(m4)
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m5 + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))) = (v2-aC)&7 + aC
	v3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m5+v3))) = uint8(A)
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m6 + aC
	v4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m7 = 8
	v5 = int32(uint32(A) >> (uint(m7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m6+v4))) = uint8(v5)
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m8 + aC
	v6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m9 = A ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(m8+v6))) = uint8(m9)
	na = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = na + aC
	v7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v8 = int32(uint32(m9) >> (uint(m7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(na+v7))) = uint8(v8)
	if A != 0 {
		goto ac
	}
ad:
	wb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = wb + A
G:
	fY = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ry = l0 + fY
	rz = 0
	*(*uint16)(unsafe.Add(a, uint32(ry+152))) = uint16(rz)
	*(*uint16)(unsafe.Add(a, uint32(ry+148))) = uint16(rz)
	rA = fY + 8
	if rA != 1144 {
		fY = rA
		goto ae
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = 0
	yK = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(yK)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = c
	if l3 != 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = aD
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	eO = eN + 65280
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	if 12 <= aD {
		goto ah
	}
	eP = int32(int64(eM) | int64(eO<<(uint(aD)%32)))
	aE = aD + 5
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = aE
	if 12 <= aE {
		goto aj
	}
	eQ = int32(int64(eP) | int64(a2<<(uint(aE)%32)))
	aF = aE + 5
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = aF
	eR = d + 65533
	if 13 <= aF {
		goto al
	}
	om = int32(int64(eQ) | int64(eR<<(uint(aF)%32)))
	eS = aF + 4
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = eS
	cz = eS
	on = om
	eT = -1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[103]))))
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(l0+wZ<<2)+2686)))
	eU = int32(int64(on) | int64(oo<<(uint(cz)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(eU)
	if 14 <= cz {
		goto ao
	}
	ou = eU
	eV = cz + 3
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = eV
	ov = eT + 1
	if d != ov {
		cz = eV
		on = ou
		eT = ov
		goto an
	}
	eW = 0
	if eW <= eN {
		goto aq
	}
ar:
	fi = 0
	if fi <= a2 {
		goto as
	}
at:
	qG = 0
	yf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
	if yf == qG {
		goto au
	}
	fE = qG
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104])))
	qH = yh + fE
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(qH+2))))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(qH))))
	if fG == 0 {
		goto aw
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[105]))))
	fJ = qQ << 2
	qR = T + fJ
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(qR)+1030)))
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(qR)+1028)))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	fM = int32(int64(yn) | int64(qS<<(uint(fL)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(fM)
	if 16-fK < fL {
		goto ax
	}
	cE = fM
	ad = fK + fL
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = ad
	if 236 <= uint32((qQ-28)&255) {
		goto az
	}
	cF = ad
	q8 = cE
aA:
	fQ = fG - 1
	if uint32(fG) < 257 {
		goto aB
	}
	q9 = int32(uint32(fQ)>>7) + 10602880
aC:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(q9))))
	fR = ra << 2
	rb = bZ + fR
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(rb)+2)))
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(rb))))
	fT = int32(int64(q8) | int64(rc<<(uint(cF)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(fT)
	if 16-fS < cF {
		goto aD
	}
	fU = fT
	ae = cF + fS
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = ae
	if uint32(ra) < 4 {
		rp = ae
		goto aF
	}
	yy = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[106])))
	fV = fQ - yy
	fW = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[107])))
	if 16-fW < ae {
		goto aG
	}
	yD = int32(int64(fU) | int64(fV<<(uint(ae)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(yD)
	a5 = ae + fW
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = a5
	rp = a5
aF:
	rq = fE + 3
	yE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
	if uint32(rq) < uint32(yE) {
		fE = rq
		goto av
	}
	cG = rp
aH:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(T)+1026)))
	yF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(T)+1024)))
	rs = int32(int64(yF) | int64(rr<<(uint(cG)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(rs)
	if 16-fX < cG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = fX + cG
aJ:
	goto G
aK:
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	eM = int32(int64(wP) | int64(eq<<(uint(cq)%32)))
	aD = cq + 3
	goto H
X:
	et = l3 + 2
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if 14 <= ct {
		goto aL
	}
	wh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	wi = int32(int64(wh) | int64(et<<(uint(ct)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(wi)
	ng = ct + 3
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = ng
	wj = 10603392
	nh = 0
	wk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
	if wk == nh {
		goto aN
	}
	eu = nh
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104])))
	ni = wm + eu
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ni+2))))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(ni))))
	if ew == 0 {
		goto aP
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[105]))))
	cu = nr << 2
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+uint32(_consts[108]))))
	ws = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+uint32(_consts[109]))))
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	eB = int32(int64(ws) | int64(ns<<(uint(eA)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(eB)
	if 16-ez < eA {
		goto aQ
	}
	cv = eB
	ab = ez + eA
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = ab
	if 236 <= uint32((nr-28)&255) {
		goto aS
	}
	cw = ab
	nI = cv
aT:
	eF = ew - 1
	if uint32(ew) < 257 {
		goto aU
	}
	nJ = int32(uint32(eF)>>7) + 10602880
aV:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(nJ))))
	cx = nK << 2
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+uint32(_consts[110]))))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+uint32(_consts[111]))))
	eH = int32(int64(nI) | int64(nL<<(uint(cw)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(eH)
	if 16-eG < cw {
		goto aW
	}
	eI = eH
	ac = cw + eG
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = ac
	if uint32(nK) < 4 {
		nY = ac
		goto aY
	}
	wD = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[106])))
	eJ = eF - wD
	eK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[107])))
	if 16-eK < ac {
		goto aZ
	}
	wI = int32(int64(eI) | int64(eJ<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(wI)
	a1 = ac + eK
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = a1
	nY = a1
aY:
	nZ = eu + 3
	wJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
	if uint32(nZ) < uint32(wJ) {
		eu = nZ
		goto aO
	}
	cy = nY
a0:
	eL = int32(*(*uint16)(unsafe.Add(a, _consts[112])))
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	n0 = int32(*(*uint16)(unsafe.Add(a, _consts[113])))
	n1 = int32(int64(wK) | int64(n0<<(uint(cy)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(n1)
	if 16-eL < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = eL + cy
a2:
	goto G
W:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	rJ = *(*int32)(unsafe.Add(a, uint32(f0)+44))
	if rJ == 2 {
		goto a3
	}
a4:
	af = l0 + 2840
	cL = 0
	rT = m.G0
	h = rT - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = 2461016260608
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	f3 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = -1
	cM = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	if cL < cM {
		goto a5
	}
	f9 = cL
	ga = f5
a6:
	gb = f9
	ag = ga
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = 1
	gd = gb + gc
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = gd
	bc = 2
	ge = ag + gc
	rY = base.B2i32(ag < bc)
	if ag < bc {
		goto a8
	}
	bd = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+gd<<(uint(bc)%32)))) = bd
	gf = bd << 2
	gg = 1
	*(*uint16)(unsafe.Add(a, uint32(e+gf))) = uint16(gg)
	rZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+(l0+5208)))) = uint8(rZ)
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = r0 - gg
	if f4 != 0 {
		goto ba
	}
bb:
	if ag < bc {
		goto bc
	}
	cO = ag
bd:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if cP < 2 {
		gb = cP
		ag = cO
		goto a7
	}
	gh = cP
	be = cO
be:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = be
	bf = l0 + 5208
	ah = l0 + 2908
	E = int32(uint32(gh) >> 1)
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ah+E<<2)))
	gi = E << 1
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if gj < gi {
		bi = E
		goto g
	}
	F = gi
	bg = E
	gk = gj
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(e+cQ<<2))))
	if gk <= F {
		G = F
		goto h
	}
	gm = F | 1
	bh = 2
	gn = *(*int32)(unsafe.Add(a, uint32(ah+gm<<(uint(bh)%32))))
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(e+gn<<(uint(bh)%32)))))
	gq = *(*int32)(unsafe.Add(a, uint32(ah+F<<(uint(bh)%32))))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(e+gq<<(uint(bh)%32)))))
	if uint32(gr) <= uint32(gp) {
		goto bh
	}
bi:
	G = gm
h:
	gs = 2
	cR = *(*int32)(unsafe.Add(a, uint32(ah+G<<(uint(gs)%32))))
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(e+cR<<(uint(gs)%32)))))
	if uint32(gl) < uint32(gt) {
		goto bj
	}
	if gt != gl {
		goto I
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+cQ))))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(cR+bf))))
	if uint32(r6) < uint32(r5) {
		goto I
	}
	bi = bg
g:
	*(*int32)(unsafe.Add(a, uint32(ah+bi<<2))) = cQ
	gw = 1
	if gw < E {
		E = E - gw
		goto bf
	}
	r = l0 + 5208
	k = l0 + 2908
	r7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	bj = r7
	B = cM
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = 1
	gy = bj - gx
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = gy
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bk = *(*int32)(unsafe.Add(a, uint32(k+bj<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bk
	if bj < 3 {
		bn = gx
		goto i
	}
	gz = 2
	H = gz
	bl = 1
	gA = gy
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(e+bk<<(uint(gz)%32)))))
	if gA <= H {
		I = H
		goto j
	}
	gC = H | 1
	bm = 2
	gD = *(*int32)(unsafe.Add(a, uint32(k+gC<<(uint(bm)%32))))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(e+gD<<(uint(bm)%32)))))
	gF = *(*int32)(unsafe.Add(a, uint32(k+H<<(uint(bm)%32))))
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(e+gF<<(uint(bm)%32)))))
	if uint32(gG) <= uint32(gE) {
		goto bm
	}
bn:
	I = gC
j:
	gH = 2
	cT = *(*int32)(unsafe.Add(a, uint32(k+I<<(uint(gH)%32))))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(e+cT<<(uint(gH)%32)))))
	if uint32(gB) < uint32(gI) {
		goto bo
	}
	if gI != gB {
		goto J
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(r+bk))))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(cT+r))))
	if uint32(sb) < uint32(sa) {
		goto J
	}
	bn = bl
i:
	ai = 2
	*(*int32)(unsafe.Add(a, uint32(k+bn<<(uint(ai)%32)))) = bk
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	gL = 1
	gM = sc - gL
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = gM
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(k+gM<<(uint(ai)%32)))) = cS
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	gN = sd - gL
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = gN
	*(*int32)(unsafe.Add(a, uint32(k+gN<<(uint(ai)%32)))) = cU
	gO = e + B<<(uint(ai)%32)
	gP = e + cU<<(uint(ai)%32)
	se = int32(*(*uint16)(unsafe.Add(a, uint32(gP))))
	gQ = e + cS<<(uint(ai)%32)
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(gQ))))
	sg = se + sf
	*(*uint16)(unsafe.Add(a, uint32(gO))) = uint16(sg)
	gR = B + r
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(r+cS))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cU+r))))
	if uint32(gT) < uint32(gS) {
		goto bp
	}
	gU = gT
bq:
	gV = 1
	sh = gU + gV
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(sh)
	*(*uint16)(unsafe.Add(a, uint32(gP)+2)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(gQ)+2)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = B
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if gW < 2 {
		bq = gV
		goto k
	}
	J = 2
	bo = 1
	gX = gW
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(gO))))
	if gX <= J {
		K = J
		goto l
	}
	gZ = J | 1
	bp = 2
	g0 = *(*int32)(unsafe.Add(a, uint32(k+gZ<<(uint(bp)%32))))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(e+g0<<(uint(bp)%32)))))
	g2 = *(*int32)(unsafe.Add(a, uint32(k+J<<(uint(bp)%32))))
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(e+g2<<(uint(bp)%32)))))
	if uint32(g3) <= uint32(g1) {
		goto bs
	}
bt:
	K = gZ
l:
	g4 = 2
	cV = *(*int32)(unsafe.Add(a, uint32(k+K<<(uint(g4)%32))))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(e+cV<<(uint(g4)%32)))))
	if uint32(gY) < uint32(g5) {
		goto bu
	}
	if g5 != gY {
		goto K
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(r+cV))))
	if uint32(sl) < uint32(sk) {
		goto K
	}
	bq = bo
k:
	g8 = 1
	*(*int32)(unsafe.Add(a, uint32(k+bq<<2))) = B
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if g8 < g9 {
		bj = g9
		B = B + g8
		goto bk
	}
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	ha = sm - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = ha
	cW = 2
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(k+ha<<(uint(cW)%32)))) = sn
	br = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(br)))
	so = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(br)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(br)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cH
	sp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	sq = *(*int32)(unsafe.Add(a, uint32(k+sp<<(uint(cW)%32))))
	sr = 0
	*(*uint16)(unsafe.Add(a, uint32(bs+sq<<(uint(cW)%32))+2)) = uint16(sr)
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	if 571 < cX {
		goto m
	}
	cY = l0 + 2876
	cZ = cX<<2 + l0 + 2912
	he = 0
	hf = cX - 572
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(cZ)))
	hg = 2
	hh = bt << (uint(hg) % 32)
	c0 = bs + hh
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(c0)+2)))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bs+ss<<(uint(hg)%32))+2)))
	st = base.B2i32(aj <= c1)
	if aj <= c1 {
		goto bw
	}
	bu = c1 + 1
bx:
	*(*uint16)(unsafe.Add(a, uint32(c0)+2)) = uint16(bu)
	if hd < bt {
		goto L
	}
	hi = 1
	hj = cY + bu<<(uint(hi)%32)
	su = int32(*(*uint16)(unsafe.Add(a, uint32(hj))))
	sv = su + hi
	*(*uint16)(unsafe.Add(a, uint32(hj))) = uint16(sv)
	if hc <= bt {
		goto by
	}
	c2 = 0
bz:
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = sx + hk*(c2+bu)
	if hb == 0 {
		goto L
	}
	sy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	sz = int32(*(*uint16)(unsafe.Add(a, uint32(hb+hh)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = sy + (c2+sz)*hk
L:
	c3 = he + st
	hl = hf + 1
	if hl != 0 {
		cZ = cZ + 4
		he = c3
		hf = hl
		goto bv
	}
	if c3 == 0 {
		goto m
	}
	hm = aj << 1
	hn = cY + hm
	c4 = c3
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = l0 + hm + 2878
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = c5 - 2
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(c5-4))))
	if ho == 0 {
		c5 = bv
		goto bB
	}
	bw = 2
	hp = 1
	sA = ho - hp
	*(*uint16)(unsafe.Add(a, uint32(bv-bw))) = uint16(sA)
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	sC = sB + bw
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(sC)
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(hn))))
	sE = sD - hp
	*(*uint16)(unsafe.Add(a, uint32(hn))) = uint16(sE)
	if bw < c4 {
		c4 = c4 - bw
		goto bA
	}
	if aj == 0 {
		goto m
	}
	c6 = 573
	ak = aj
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(cY+ak<<1))))
	if hq != 0 {
		goto bD
	}
	hw = c6
bE:
	hx = ak - 1
	if hx != 0 {
		c6 = hw
		ak = hx
		goto bC
	}
m:
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	sI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	l = 1
	hy = sI << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(hy)
	hz = (sH + hy) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(hz)
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	hA = (hz + sJ) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(hA)
	sK = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	hB = (hA + sK) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(hB)
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	hC = (hB + sL) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(hC)
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	hD = (hC + sM) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(hD)
	sN = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	hE = (hD + sN) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(hE)
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	hF = (hE + sO) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(hF)
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	hG = (hF + sP) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(hG)
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	hH = (hG + sQ) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(hH)
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	hI = (hH + sR) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+22)) = uint16(hI)
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	hJ = (hI + sS) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hJ)
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	hK = (sT + hJ) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+26)) = uint16(hK)
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	hL = (sU + hK) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(hL)
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	sW = (hL + sV) << (uint(l) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+30)) = uint16(sW)
	if 0 <= be {
		goto bF
	}
bG:
	am = l0 + 2852
	de = 0
	sY = m.G0
	i = sY - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = 2461016260608
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	h5 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = -1
	df = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	if de < df {
		goto bH
	}
	ib = de
	ic = h7
bI:
	id = ib
	an = ic
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = 1
	ig = id + ie
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = ig
	bB = 2
	ih = an + ie
	s3 = base.B2i32(an < bB)
	if an < bB {
		goto bK
	}
	bC = 0
bL:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+ig<<(uint(bB)%32)))) = bC
	ii = bC << 2
	ij = 1
	*(*uint16)(unsafe.Add(a, uint32(f+ii))) = uint16(ij)
	s4 = 0
	*(*uint8)(unsafe.Add(a, uint32(bC+(l0+5208)))) = uint8(s4)
	s5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = s5 - ij
	if h6 != 0 {
		goto bM
	}
bN:
	if an < bB {
		goto bO
	}
	dh = an
bP:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if di < 2 {
		id = di
		an = dh
		goto bJ
	}
	ik = di
	bD = dh
bQ:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bD
	bE = l0 + 5208
	ao = l0 + 2908
	L = int32(uint32(ik) >> 1)
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ao+L<<2)))
	il = L << 1
	im = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if im < il {
		bH = L
		goto n
	}
	N = il
	bF = L
	in = im
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = int32(*(*uint16)(unsafe.Add(a, uint32(f+dj<<2))))
	if in <= N {
		O = N
		goto o
	}
	ip = N | 1
	bG = 2
	iq = *(*int32)(unsafe.Add(a, uint32(ao+ip<<(uint(bG)%32))))
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(f+iq<<(uint(bG)%32)))))
	is = *(*int32)(unsafe.Add(a, uint32(ao+N<<(uint(bG)%32))))
	it = int32(*(*uint16)(unsafe.Add(a, uint32(f+is<<(uint(bG)%32)))))
	if uint32(it) <= uint32(ir) {
		goto bT
	}
bU:
	O = ip
o:
	iu = 2
	dk = *(*int32)(unsafe.Add(a, uint32(ao+O<<(uint(iu)%32))))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(f+dk<<(uint(iu)%32)))))
	if uint32(io) < uint32(iv) {
		goto bV
	}
	if iv != io {
		goto M
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(bE+dj))))
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(dk+bE))))
	if uint32(tb) < uint32(ta) {
		goto M
	}
	bH = bF
n:
	*(*int32)(unsafe.Add(a, uint32(ao+bH<<2))) = dj
	iy = 1
	if iy < L {
		L = L - iy
		goto bR
	}
	s = l0 + 5208
	n = l0 + 2908
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	bI = tc
	C = df
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = 1
	iA = bI - iz
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = iA
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bJ = *(*int32)(unsafe.Add(a, uint32(n+bI<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bJ
	if bI < 3 {
		bM = iz
		goto p
	}
	iB = 2
	P = iB
	bK = 1
	iC = iA
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(f+bJ<<(uint(iB)%32)))))
	if iC <= P {
		Q = P
		goto q
	}
	iE = P | 1
	bL = 2
	iF = *(*int32)(unsafe.Add(a, uint32(n+iE<<(uint(bL)%32))))
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(f+iF<<(uint(bL)%32)))))
	iH = *(*int32)(unsafe.Add(a, uint32(n+P<<(uint(bL)%32))))
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(f+iH<<(uint(bL)%32)))))
	if uint32(iI) <= uint32(iG) {
		goto bY
	}
bZ:
	Q = iE
q:
	iJ = 2
	dm = *(*int32)(unsafe.Add(a, uint32(n+Q<<(uint(iJ)%32))))
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(f+dm<<(uint(iJ)%32)))))
	if uint32(iD) < uint32(iK) {
		goto b0
	}
	if iK != iD {
		goto N
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(s+bJ))))
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(dm+s))))
	if uint32(tg) < uint32(tf) {
		goto N
	}
	bM = bK
p:
	ap = 2
	*(*int32)(unsafe.Add(a, uint32(n+bM<<(uint(ap)%32)))) = bJ
	th = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	iN = 1
	iO = th - iN
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = iO
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(n+iO<<(uint(ap)%32)))) = dl
	ti = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	iP = ti - iN
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = iP
	*(*int32)(unsafe.Add(a, uint32(n+iP<<(uint(ap)%32)))) = dn
	iQ = f + C<<(uint(ap)%32)
	iR = f + dn<<(uint(ap)%32)
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(iR))))
	iS = f + dl<<(uint(ap)%32)
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(iS))))
	tl = tj + tk
	*(*uint16)(unsafe.Add(a, uint32(iQ))) = uint16(tl)
	iT = C + s
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(s+dl))))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(dn+s))))
	if uint32(iV) < uint32(iU) {
		goto b1
	}
	iW = iV
b2:
	iX = 1
	tm = iW + iX
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(tm)
	*(*uint16)(unsafe.Add(a, uint32(iR)+2)) = uint16(C)
	*(*uint16)(unsafe.Add(a, uint32(iS)+2)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = C
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if iY < 2 {
		bP = iX
		goto r
	}
	R = 2
	bN = 1
	iZ = iY
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	if iZ <= R {
		S = R
		goto s
	}
	i1 = R | 1
	bO = 2
	i2 = *(*int32)(unsafe.Add(a, uint32(n+i1<<(uint(bO)%32))))
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(f+i2<<(uint(bO)%32)))))
	i4 = *(*int32)(unsafe.Add(a, uint32(n+R<<(uint(bO)%32))))
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(f+i4<<(uint(bO)%32)))))
	if uint32(i5) <= uint32(i3) {
		goto b4
	}
b5:
	S = i1
s:
	i6 = 2
	do = *(*int32)(unsafe.Add(a, uint32(n+S<<(uint(i6)%32))))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(f+do<<(uint(i6)%32)))))
	if uint32(i0) < uint32(i7) {
		goto b6
	}
	if i7 != i0 {
		goto O
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(s+do))))
	if uint32(tq) < uint32(tp) {
		goto O
	}
	bP = bN
r:
	ja = 1
	*(*int32)(unsafe.Add(a, uint32(n+bP<<2))) = C
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if ja < jb {
		bI = jb
		C = C + ja
		goto bW
	}
	tr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	jc = tr - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = jc
	dp = 2
	ts = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(n+jc<<(uint(dp)%32)))) = ts
	bQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(bQ)))
	tt = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	je = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(am)))
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cI
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	tv = *(*int32)(unsafe.Add(a, uint32(n+tu<<(uint(dp)%32))))
	tw = 0
	*(*uint16)(unsafe.Add(a, uint32(bR+tv<<(uint(dp)%32))+2)) = uint16(tw)
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	if 571 < dq {
		goto t
	}
	dr = l0 + 2876
	ds = dq<<2 + l0 + 2912
	jg = 0
	jh = dq - 572
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ds)))
	ji = 2
	jj = bS << (uint(ji) % 32)
	dt = bR + jj
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+2)))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(bR+tx<<(uint(ji)%32))+2)))
	ty = base.B2i32(aq <= du)
	if aq <= du {
		goto b8
	}
	bT = du + 1
b9:
	*(*uint16)(unsafe.Add(a, uint32(dt)+2)) = uint16(bT)
	if jf < bS {
		goto P
	}
	jk = 1
	jl = dr + bT<<(uint(jk)%32)
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(jl))))
	tA = tz + jk
	*(*uint16)(unsafe.Add(a, uint32(jl))) = uint16(tA)
	if je <= bS {
		goto ca
	}
	dv = 0
cb:
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = tC + jm*(dv+bT)
	if jd == 0 {
		goto P
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(jd+jj)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = tD + (dv+tE)*jm
P:
	dw = jg + ty
	jn = jh + 1
	if jn != 0 {
		ds = ds + 4
		jg = dw
		jh = jn
		goto b7
	}
	if dw == 0 {
		goto t
	}
	jo = aq << 1
	jp = dr + jo
	dx = dw
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = l0 + jo + 2878
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = dy - 2
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(dy-4))))
	if jq == 0 {
		dy = bU
		goto cd
	}
	bV = 2
	jr = 1
	tF = jq - jr
	*(*uint16)(unsafe.Add(a, uint32(bU-bV))) = uint16(tF)
	tG = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	tH = tG + bV
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(tH)
	tI = int32(*(*uint16)(unsafe.Add(a, uint32(jp))))
	tJ = tI - jr
	*(*uint16)(unsafe.Add(a, uint32(jp))) = uint16(tJ)
	if bV < dx {
		dx = dx - bV
		goto cc
	}
	if aq == 0 {
		goto t
	}
	dz = 573
	ar = aq
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = int32(*(*uint16)(unsafe.Add(a, uint32(dr+ar<<1))))
	if js != 0 {
		goto cf
	}
	jy = dz
cg:
	jz = ar - 1
	if jz != 0 {
		dz = jy
		ar = jz
		goto ce
	}
t:
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	o = 1
	jA = tN << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(jA)
	jB = (tM + jA) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(jB)
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	jC = (jB + tO) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(jC)
	tP = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	jD = (jC + tP) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(jD)
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	jE = (jD + tQ) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(jE)
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	jF = (jE + tR) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(jF)
	tS = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	jG = (jF + tS) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(jG)
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	jH = (jG + tT) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(jH)
	tU = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	jI = (jH + tU) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(jI)
	tV = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	jJ = (jI + tV) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(jJ)
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	jK = (jJ + tW) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+22)) = uint16(jK)
	tX = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	jL = (jK + tX) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(jL)
	tY = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	jM = (tY + jL) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+26)) = uint16(jM)
	tZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	jN = (tZ + jM) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(jN)
	t0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	t1 = (jN + t0) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(t1)
	if 0 <= bD {
		goto ch
	}
ci:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+150)))
	T = l0 + 148
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	t3 = 65535
	*(*uint16)(unsafe.Add(a, uint32(T+dI<<2+6))) = uint16(t3)
	j7 = 0
	if j7 <= dI {
		goto cj
	}
ck:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2442)))
	bZ = l0 + 2440
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	uf = 65535
	*(*uint16)(unsafe.Add(a, uint32(bZ+dP<<2+6))) = uint16(uf)
	ko = 0
	if ko <= dP {
		goto cl
	}
cm:
	av = l0 + 2864
	dV = 0
	ur = m.G0
	j = ur - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = 2461016260608
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	kF = *(*int32)(unsafe.Add(a, uint32(av)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = -1
	dW = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	if dV < dW {
		goto cn
	}
	kL = dV
	kM = kH
co:
	kN = kL
	aw = kM
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = 1
	kP = kN + kO
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = kP
	b3 = 2
	kQ = aw + kO
	uw = base.B2i32(aw < b3)
	if aw < b3 {
		goto cq
	}
	b4 = 0
cr:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kP<<(uint(b3)%32)))) = b4
	kR = b4 << 2
	kS = 1
	*(*uint16)(unsafe.Add(a, uint32(g+kR))) = uint16(kS)
	ux = 0
	*(*uint8)(unsafe.Add(a, uint32(b4+(l0+5208)))) = uint8(ux)
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = uy - kS
	if kG != 0 {
		goto cs
	}
ct:
	if aw < b3 {
		goto cu
	}
	dY = aw
cv:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if dZ < 2 {
		kN = dZ
		aw = dY
		goto cp
	}
	kT = dZ
	b5 = dY
cw:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = b5
	b6 = l0 + 5208
	ax = l0 + 2908
	U = int32(uint32(kT) >> 1)
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ax+U<<2)))
	kU = U << 1
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if kV < kU {
		b9 = U
		goto u
	}
	V = kU
	b7 = U
	kW = kV
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(g+d0<<2))))
	if kW <= V {
		W = V
		goto v
	}
	kY = V | 1
	b8 = 2
	kZ = *(*int32)(unsafe.Add(a, uint32(ax+kY<<(uint(b8)%32))))
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(g+kZ<<(uint(b8)%32)))))
	k1 = *(*int32)(unsafe.Add(a, uint32(ax+V<<(uint(b8)%32))))
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(g+k1<<(uint(b8)%32)))))
	if uint32(k2) <= uint32(k0) {
		goto cz
	}
cA:
	W = kY
v:
	k3 = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(ax+W<<(uint(k3)%32))))
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(g+d1<<(uint(k3)%32)))))
	if uint32(kX) < uint32(k4) {
		goto cB
	}
	if k4 != kX {
		goto Q
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(b6+d0))))
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(d1+b6))))
	if uint32(uE) < uint32(uD) {
		goto Q
	}
	b9 = b7
u:
	*(*int32)(unsafe.Add(a, uint32(ax+b9<<2))) = d0
	k7 = 1
	if k7 < U {
		U = U - k7
		goto cx
	}
	v = l0 + 5208
	p = l0 + 2908
	uF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	ca = uF
	D = dW
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = 1
	k9 = ca - k8
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = k9
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	cb = *(*int32)(unsafe.Add(a, uint32(p+ca<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = cb
	if ca < 3 {
		ce = k8
		goto w
	}
	la = 2
	X = la
	cc = 1
	lb = k9
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(g+cb<<(uint(la)%32)))))
	if lb <= X {
		Y = X
		goto x
	}
	ld = X | 1
	cd = 2
	le = *(*int32)(unsafe.Add(a, uint32(p+ld<<(uint(cd)%32))))
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(g+le<<(uint(cd)%32)))))
	lg = *(*int32)(unsafe.Add(a, uint32(p+X<<(uint(cd)%32))))
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(g+lg<<(uint(cd)%32)))))
	if uint32(lh) <= uint32(lf) {
		goto cE
	}
cF:
	Y = ld
x:
	li = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(p+Y<<(uint(li)%32))))
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(g+d3<<(uint(li)%32)))))
	if uint32(lc) < uint32(lj) {
		goto cG
	}
	if lj != lc {
		goto R
	}
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(v+cb))))
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(d3+v))))
	if uint32(uJ) < uint32(uI) {
		goto R
	}
	ce = cc
w:
	ay = 2
	*(*int32)(unsafe.Add(a, uint32(p+ce<<(uint(ay)%32)))) = cb
	uK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	lm = 1
	ln = uK - lm
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = ln
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(p+ln<<(uint(ay)%32)))) = d2
	uL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	lo = uL - lm
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = lo
	*(*int32)(unsafe.Add(a, uint32(p+lo<<(uint(ay)%32)))) = d4
	lp = g + D<<(uint(ay)%32)
	lq = g + d4<<(uint(ay)%32)
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(lq))))
	lr = g + d2<<(uint(ay)%32)
	uN = int32(*(*uint16)(unsafe.Add(a, uint32(lr))))
	uO = uM + uN
	*(*uint16)(unsafe.Add(a, uint32(lp))) = uint16(uO)
	ls = D + v
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(v+d2))))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d4+v))))
	if uint32(lu) < uint32(lt) {
		goto cH
	}
	lv = lu
cI:
	lw = 1
	uP = lv + lw
	*(*uint8)(unsafe.Add(a, uint32(ls))) = uint8(uP)
	*(*uint16)(unsafe.Add(a, uint32(lq)+2)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(lr)+2)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = D
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if lx < 2 {
		ch = lw
		goto y
	}
	Z = 2
	cf = 1
	ly = lx
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(lp))))
	if ly <= Z {
		aa = Z
		goto z
	}
	lA = Z | 1
	cg = 2
	lB = *(*int32)(unsafe.Add(a, uint32(p+lA<<(uint(cg)%32))))
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(g+lB<<(uint(cg)%32)))))
	lD = *(*int32)(unsafe.Add(a, uint32(p+Z<<(uint(cg)%32))))
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(g+lD<<(uint(cg)%32)))))
	if uint32(lE) <= uint32(lC) {
		goto cK
	}
cL:
	aa = lA
z:
	lF = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(p+aa<<(uint(lF)%32))))
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(g+d5<<(uint(lF)%32)))))
	if uint32(lz) < uint32(lG) {
		goto cM
	}
	if lG != lz {
		goto S
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(ls))))
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(v+d5))))
	if uint32(uT) < uint32(uS) {
		goto S
	}
	ch = cf
y:
	lJ = 1
	*(*int32)(unsafe.Add(a, uint32(p+ch<<2))) = D
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if lJ < lK {
		ca = lK
		D = D + lJ
		goto cC
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	lL = uU - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = lL
	d6 = 2
	uV = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(p+lL<<(uint(d6)%32)))) = uV
	ci = *(*int32)(unsafe.Add(a, uint32(av)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(ci)))
	uW = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	lN = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(av)))
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cJ
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	uY = *(*int32)(unsafe.Add(a, uint32(p+uX<<(uint(d6)%32))))
	uZ = 0
	*(*uint16)(unsafe.Add(a, uint32(cj+uY<<(uint(d6)%32))+2)) = uint16(uZ)
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	if 571 < d7 {
		goto A
	}
	d8 = l0 + 2876
	d9 = d7<<2 + l0 + 2912
	lP = 0
	lQ = d7 - 572
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d9)))
	lR = 2
	lS = ck << (uint(lR) % 32)
	ea = cj + lS
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(ea)+2)))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(cj+u0<<(uint(lR)%32))+2)))
	u1 = base.B2i32(az <= eb)
	if az <= eb {
		goto cO
	}
	cl = eb + 1
cP:
	*(*uint16)(unsafe.Add(a, uint32(ea)+2)) = uint16(cl)
	if lO < ck {
		goto T
	}
	lT = 1
	lU = d8 + cl<<(uint(lT)%32)
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(lU))))
	u3 = u2 + lT
	*(*uint16)(unsafe.Add(a, uint32(lU))) = uint16(u3)
	if lN <= ck {
		goto cQ
	}
	ec = 0
cR:
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = u5 + lV*(ec+cl)
	if lM == 0 {
		goto T
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(lM+lS)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = u6 + (ec+u7)*lV
T:
	ed = lP + u1
	lW = lQ + 1
	if lW != 0 {
		d9 = d9 + 4
		lP = ed
		lQ = lW
		goto cN
	}
	if ed == 0 {
		goto A
	}
	lX = az << 1
	lY = d8 + lX
	ee = ed
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = l0 + lX + 2878
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = ef - 2
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(ef-4))))
	if lZ == 0 {
		ef = cm
		goto cT
	}
	cn = 2
	l4 = 1
	u8 = lZ - l4
	*(*uint16)(unsafe.Add(a, uint32(cm-cn))) = uint16(u8)
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	va = u9 + cn
	*(*uint16)(unsafe.Add(a, uint32(cm))) = uint16(va)
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(lY))))
	vc = vb - l4
	*(*uint16)(unsafe.Add(a, uint32(lY))) = uint16(vc)
	if cn < ee {
		ee = ee - cn
		goto cS
	}
	if az == 0 {
		goto A
	}
	eg = 573
	aA = az
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(d8+aA<<1))))
	if l5 != 0 {
		goto cV
	}
	mb = eg
cW:
	mc = aA - 1
	if mc != 0 {
		eg = mb
		aA = mc
		goto cU
	}
A:
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	vg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	q = 1
	md = vg << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(md)
	me = (vf + md) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(me)
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	mf = (me + vh) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(mf)
	vi = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	mg = (mf + vi) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(mg)
	vj = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	mh = (mg + vj) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(mh)
	vk = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	mi = (mh + vk) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(mi)
	vl = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	mj = (mi + vl) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(mj)
	vm = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	mk = (mj + vm) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(mk)
	vn = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	ml = (mk + vn) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(ml)
	vo = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	mm = (ml + vo) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+20)) = uint16(mm)
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	mn = (mm + vp) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+22)) = uint16(mn)
	vq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	mo = (mn + vq) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+24)) = uint16(mo)
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	mp = (vr + mo) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+26)) = uint16(mp)
	vs = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	mq = (vs + mp) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(mq)
	vt = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	vu = (mq + vt) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(vu)
	if 0 <= b5 {
		goto cX
	}
cY:
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	vx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2746)))
	if vx != 0 {
		d = 18
		goto a
	}
	vy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2690)))
	if vy != 0 {
		d = 17
		goto a
	}
	vz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2742)))
	if vz != 0 {
		d = 16
		goto a
	}
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2694)))
	if vA != 0 {
		d = 15
		goto a
	}
	vB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2738)))
	if vB != 0 {
		d = 14
		goto a
	}
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2698)))
	if vC != 0 {
		d = 13
		goto a
	}
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2734)))
	if vD != 0 {
		d = 12
		goto a
	}
	vE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2702)))
	if vE != 0 {
		d = 11
		goto a
	}
	vF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2730)))
	if vF != 0 {
		d = 10
		goto a
	}
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2706)))
	if vG != 0 {
		d = 9
		goto a
	}
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2726)))
	if vH != 0 {
		d = 8
		goto a
	}
	vI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2710)))
	if vI != 0 {
		d = 7
		goto a
	}
	vJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2722)))
	if vJ != 0 {
		d = 6
		goto a
	}
	vK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2714)))
	if vK != 0 {
		d = 5
		goto a
	}
	vL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2718)))
	if vL != 0 {
		d = 4
		goto a
	}
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2686)))
	if vM != 0 {
		goto cZ
	}
	mK = 2
c0:
	d = mK
a:
	eo = 3
	mL = vw + d*eo
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = mL + 17
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	ep = int32(uint32(vN+10) >> (uint(eo) % 32))
	mM = int32(uint32(mL+27) >> (uint(eo) % 32))
	if uint32(ep) <= uint32(mM) {
		er = ep
		goto E
	}
	vO = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if vO == 4 {
		er = ep
		goto E
	}
	if uint32(A+4) <= uint32(mM) {
		goto c1
	}
	mN = 0
c2:
	if mN != 0 {
		goto Y
	}
	eq = l3 + 4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if cq < 14 {
		goto aK
	}
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	mO = int32(int64(vP) | int64(eq<<(uint(cq)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(mO)
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mP + mQ
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mP+vQ))) = uint8(mO)
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mR + mQ
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(mR+vR))) = uint8(vS)
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	eM = int32(uint32(eq&65535) >> (uint(16-mS) % 32))
	aD = mS - 13
	goto H
a3:
	a6 = -201342849
	a7 = fZ
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6&1 == 0 {
		goto U
	}
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(l0+a7+148))))
	if rK == 0 {
		goto U
	}
	a9 = 0
B:
	*(*int32)(unsafe.Add(a, uint32(f0)+44)) = a9
	goto a4
c4:
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+184)))
	if rM != 0 {
		goto b
	}
	rN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+188)))
	if rN != 0 {
		goto b
	}
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+200)))
	if rO != 0 {
		goto b
	}
	cK = 0
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = l0 + cK
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(a8+276))))
	if rP != 0 {
		goto b
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(a8+280))))
	if rQ != 0 {
		goto b
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(a8+284))))
	if rR != 0 {
		goto b
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(a8+288))))
	if rS != 0 {
		goto b
	}
	f2 = cK + 16
	if f2 != 896 {
		cK = f2
		goto c5
	}
	a9 = 0
	goto B
U:
	if a6&2 == 0 {
		goto c6
	}
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(l0+a7+152))))
	if rL != 0 {
		a9 = 0
		goto B
	}
c6:
	f1 = a7 + 8
	if f1 != 128 {
		a6 = int32(uint32(a6) >> 2)
		a7 = f1
		goto c3
	}
	goto c4
b:
	a9 = 1
	goto B
a5:
	aS = cL
	ba = e
	f6 = f5
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if rU != 0 {
		goto c8
	}
	rX = 0
	*(*uint16)(unsafe.Add(a, uint32(ba+2))) = uint16(rX)
	bb = f6
c9:
	f8 = aS + 1
	if cM != f8 {
		aS = f8
		ba = ba + 4
		f6 = bb
		goto c7
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if 1 < cN {
		gh = cN
		be = bb
		goto be
	}
	f9 = cN
	ga = bb
	goto a6
c8:
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	f7 = rV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = f7
	*(*int32)(unsafe.Add(a, uint32(l0+2908+f7<<2))) = aS
	rW = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+(l0+5208)))) = uint8(rW)
	bb = aS
	goto c9
a8:
	bd = ge
	goto a9
ba:
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(f4+gf)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = r1 - r2
	goto bb
bc:
	cO = ge
	goto bd
da:
	bi = G
	goto g
bh:
	if gp != gr {
		G = F
		goto h
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(gn+bf))))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+gq))))
	if uint32(r4) < uint32(r3) {
		G = F
		goto h
	}
	goto bi
bj:
	bi = bg
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(ah+bg<<2))) = cR
	gu = G << 1
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if gu <= gv {
		F = gu
		bg = G
		gk = gv
		goto bg
	}
	goto da
db:
	bn = I
	goto i
bm:
	if gE != gG {
		I = H
		goto j
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(gD+r))))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r+gF))))
	if uint32(r9) < uint32(r8) {
		I = H
		goto j
	}
	goto bn
bo:
	bn = bl
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(k+bl<<2))) = cT
	gJ = I << 1
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if gJ <= gK {
		H = gJ
		bl = I
		gA = gK
		goto bl
	}
	goto db
bp:
	gU = gS
	goto bq
dc:
	bq = K
	goto k
bs:
	if g1 != g3 {
		K = J
		goto l
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(r+g0))))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(r+g2))))
	if uint32(sj) < uint32(si) {
		K = J
		goto l
	}
	goto bt
bu:
	bq = bo
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(k+bo<<2))) = cV
	g6 = K << 1
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if g6 <= g7 {
		J = g6
		bo = K
		gX = g7
		goto br
	}
	goto dc
bw:
	bu = aj
	goto bx
by:
	sw = *(*int32)(unsafe.Add(a, uint32(so+(bt-hc)<<2)))
	c2 = sw
	goto bz
bD:
	c7 = c6
	hr = hq
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = l0 + 2904 + c7<<2
	hs = c7
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = hs - 1
	ht = *(*int32)(unsafe.Add(a, uint32(c8)))
	if hd < ht {
		c8 = c8 - 4
		hs = c9
		goto de
	}
	da = bs + ht<<2
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(da)+2)))
	if hu != ak {
		goto df
	}
dg:
	hv = hr - 1
	if hv != 0 {
		c7 = c9
		hr = hv
		goto dd
	}
	hw = c9
	goto bE
df:
	sF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = sF + sG*(ak-hu)
	*(*uint16)(unsafe.Add(a, uint32(da)+2)) = uint16(ak)
	goto dg
bF:
	bx = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = e + bx<<2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(hM)+2)))
	if aT != 0 {
		goto di
	}
dj:
	if bx != be {
		bx = bx + 1
		goto dh
	}
	goto bG
di:
	hN = 1
	hO = h + aT<<(uint(hN)%32)
	db = int32(*(*uint16)(unsafe.Add(a, uint32(hO))))
	sX = db + hN
	*(*uint16)(unsafe.Add(a, uint32(hO))) = uint16(sX)
	hP = aT & 3
	hQ = 0
	if 4 <= uint32(aT) {
		goto dk
	}
	hY = db
	hZ = hQ
dl:
	dd = hY
	h0 = hZ
	h1 = hP
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 1
	h2 = h0 | dd&by
	h3 = h1 - by
	if h3 != 0 {
		dd = int32(uint32(dd) >> (uint(by) % 32))
		h0 = h2 << (uint(by) % 32)
		h1 = h3
		goto dm
	}
	h4 = h2
dn:
	*(*uint16)(unsafe.Add(a, uint32(hM))) = uint16(h4)
	goto dj
dk:
	hR = aT & 65532
	al = db
	hS = hQ
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 1
	dc = 2
	hT = int32(uint32(al)>>3)&aU | (int32(uint32(al)>>(uint(dc)%32))&aU|(al&dc|(hS|al&aU)<<(uint(dc)%32)))<<(uint(aU)%32)
	hU = hT << (uint(aU) % 32)
	hV = 4
	hW = int32(uint32(al) >> (uint(hV) % 32))
	hX = hR - hV
	if hX != 0 {
		hR = hX
		al = hW
		hS = hU
		goto do
	}
	if hP == 0 {
		h4 = hT
		goto dn
	}
	hY = hW
	hZ = hU
	goto dl
bH:
	aV = de
	bz = f
	h8 = h7
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if sZ != 0 {
		goto dq
	}
	s2 = 0
	*(*uint16)(unsafe.Add(a, uint32(bz+2))) = uint16(s2)
	bA = h8
dr:
	ia = aV + 1
	if df != ia {
		aV = ia
		bz = bz + 4
		h8 = bA
		goto dp
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if 1 < dg {
		ik = dg
		bD = bA
		goto bQ
	}
	ib = dg
	ic = bA
	goto bI
dq:
	s0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	h9 = s0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = h9
	*(*int32)(unsafe.Add(a, uint32(l0+2908+h9<<2))) = aV
	s1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+(l0+5208)))) = uint8(s1)
	bA = aV
	goto dr
bK:
	bC = ih
	goto bL
bM:
	s6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(h6+ii)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = s6 - s7
	goto bN
bO:
	dh = ih
	goto bP
ds:
	bH = O
	goto n
bT:
	if ir != it {
		O = N
		goto o
	}
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(iq+bE))))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(bE+is))))
	if uint32(s9) < uint32(s8) {
		O = N
		goto o
	}
	goto bU
bV:
	bH = bF
	goto n
M:
	*(*int32)(unsafe.Add(a, uint32(ao+bF<<2))) = dk
	iw = O << 1
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if iw <= ix {
		N = iw
		bF = O
		in = ix
		goto bS
	}
	goto ds
dt:
	bM = Q
	goto p
bY:
	if iG != iI {
		Q = P
		goto q
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(iF+s))))
	te = int32(*(*uint8)(unsafe.Add(a, uint32(s+iH))))
	if uint32(te) < uint32(td) {
		Q = P
		goto q
	}
	goto bZ
b0:
	bM = bK
	goto p
N:
	*(*int32)(unsafe.Add(a, uint32(n+bK<<2))) = dm
	iL = Q << 1
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if iL <= iM {
		P = iL
		bK = Q
		iC = iM
		goto bX
	}
	goto dt
b1:
	iW = iU
	goto b2
du:
	bP = S
	goto r
b4:
	if i3 != i5 {
		S = R
		goto s
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(s+i2))))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(s+i4))))
	if uint32(to) < uint32(tn) {
		S = R
		goto s
	}
	goto b5
b6:
	bP = bN
	goto r
O:
	*(*int32)(unsafe.Add(a, uint32(n+bN<<2))) = do
	i8 = S << 1
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if i8 <= i9 {
		R = i8
		bN = S
		iZ = i9
		goto b3
	}
	goto du
b8:
	bT = aq
	goto b9
ca:
	tB = *(*int32)(unsafe.Add(a, uint32(tt+(bS-je)<<2)))
	dv = tB
	goto cb
cf:
	dA = dz
	jt = js
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = l0 + 2904 + dA<<2
	ju = dA
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = ju - 1
	jv = *(*int32)(unsafe.Add(a, uint32(dB)))
	if jf < jv {
		dB = dB - 4
		ju = dC
		goto dw
	}
	dD = bR + jv<<2
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(dD)+2)))
	if jw != ar {
		goto dx
	}
dy:
	jx = jt - 1
	if jx != 0 {
		dA = dC
		jt = jx
		goto dv
	}
	jy = dC
	goto cg
dx:
	tK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = tK + tL*(ar-jw)
	*(*uint16)(unsafe.Add(a, uint32(dD)+2)) = uint16(ar)
	goto dy
ch:
	bW = 0
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jO = f + bW<<2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(jO)+2)))
	if aW != 0 {
		goto dA
	}
dB:
	if bW != bD {
		bW = bW + 1
		goto dz
	}
	goto ci
dA:
	jP = 1
	jQ = i + aW<<(uint(jP)%32)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(jQ))))
	t2 = dE + jP
	*(*uint16)(unsafe.Add(a, uint32(jQ))) = uint16(t2)
	jR = aW & 3
	jS = 0
	if 4 <= uint32(aW) {
		goto dC
	}
	j0 = dE
	j1 = jS
dD:
	dG = j0
	j2 = j1
	j3 = jR
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 1
	j4 = j2 | dG&bX
	j5 = j3 - bX
	if j5 != 0 {
		dG = int32(uint32(dG) >> (uint(bX) % 32))
		j2 = j4 << (uint(bX) % 32)
		j3 = j5
		goto dE
	}
	j6 = j4
dF:
	*(*uint16)(unsafe.Add(a, uint32(jO))) = uint16(j6)
	goto dB
dC:
	jT = aW & 65532
	as = dE
	jU = jS
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	dF = 2
	jV = int32(uint32(as)>>3)&aX | (int32(uint32(as)>>(uint(dF)%32))&aX|(as&dF|(jU|as&aX)<<(uint(dF)%32)))<<(uint(aX)%32)
	jW = jV << (uint(aX) % 32)
	jX = 4
	jY = int32(uint32(as) >> (uint(jX) % 32))
	jZ = jT - jX
	if jZ != 0 {
		jT = jZ
		as = jY
		jU = jW
		goto dG
	}
	if jR == 0 {
		j6 = jV
		goto dF
	}
	j0 = jY
	j1 = jW
	goto dD
cj:
	if dH != 0 {
		goto dH
	}
	j8 = 138
dI:
	if dH != 0 {
		goto dJ
	}
	j9 = 3
dK:
	ka = l0 + 2684
	t = dH
	dJ = j7
	dK = l0 + 154
	dL = -1
	dM = j9
	dN = j8
	kb = dI + 1
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	bY = dJ + 1
	if base.B2i32(t != at)|base.B2i32(dN <= bY) == 0 {
		goto dM
	}
	if bY < dM {
		goto dN
	}
	if t != 0 {
		goto dO
	}
	if dJ <= 9 {
		goto dP
	}
	uc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	ud = uc + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(ud)
C:
	ke = 0
	if at == ke {
		goto dQ
	}
	ue = base.B2i32(at == t)
	if at == t {
		goto dR
	}
	kf = 4
dS:
	if at == t {
		goto dT
	}
	kg = 7
dU:
	kh = kf
	ki = kg
dV:
	kj = ke
	kk = t
	kl = kh
	km = ki
dW:
	kn = kb - 1
	if kn != 0 {
		t = at
		dJ = kj
		dK = dK + 4
		dL = kk
		dM = kl
		dN = km
		kb = kn
		goto dL
	}
	goto ck
dH:
	j8 = 7
	goto dI
dJ:
	j9 = 4
	goto dK
dM:
	kj = bY
	kk = dL
	kl = dM
	km = dN
	goto dW
dN:
	kc = ka + t<<2
	t4 = int32(*(*uint16)(unsafe.Add(a, uint32(kc))))
	t5 = t4 + bY
	*(*uint16)(unsafe.Add(a, uint32(kc))) = uint16(t5)
	goto C
dO:
	if t != dL {
		goto dX
	}
dY:
	t8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	t9 = t8 + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(t9)
	goto C
dX:
	kd = ka + t<<2
	t6 = int32(*(*uint16)(unsafe.Add(a, uint32(kd))))
	t7 = t6 + 1
	*(*uint16)(unsafe.Add(a, uint32(kd))) = uint16(t7)
	goto dY
dP:
	ua = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	ub = ua + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(ub)
	goto C
dQ:
	kh = 3
	ki = 138
	goto dV
dR:
	kf = 3
	goto dS
dT:
	kg = 6
	goto dU
cl:
	if dO != 0 {
		goto dZ
	}
	kp = 138
d0:
	if dO != 0 {
		goto d1
	}
	kq = 3
d2:
	kr = l0 + 2684
	u = dO
	dQ = ko
	dR = l0 + 2446
	dS = -1
	dT = kq
	dU = kp
	ks = dP + 1
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	b0 = dQ + 1
	if base.B2i32(u != au)|base.B2i32(dU <= b0) == 0 {
		goto d4
	}
	if b0 < dT {
		goto d5
	}
	if u != 0 {
		goto d6
	}
	if dQ <= 9 {
		goto d7
	}
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	up = uo + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(up)
D:
	kv = 0
	if au == kv {
		goto d8
	}
	uq = base.B2i32(au == u)
	if au == u {
		goto d9
	}
	kw = 4
ea:
	if au == u {
		goto eb
	}
	kx = 7
ec:
	ky = kw
	kz = kx
ed:
	kA = kv
	kB = u
	kC = ky
	kD = kz
ee:
	kE = ks - 1
	if kE != 0 {
		u = au
		dQ = kA
		dR = dR + 4
		dS = kB
		dT = kC
		dU = kD
		ks = kE
		goto d3
	}
	goto cm
dZ:
	kp = 7
	goto d0
d1:
	kq = 4
	goto d2
d4:
	kA = b0
	kB = dS
	kC = dT
	kD = dU
	goto ee
d5:
	kt = kr + u<<2
	ug = int32(*(*uint16)(unsafe.Add(a, uint32(kt))))
	uh = ug + b0
	*(*uint16)(unsafe.Add(a, uint32(kt))) = uint16(uh)
	goto D
d6:
	if u != dS {
		goto ef
	}
eg:
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	ul = uk + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(ul)
	goto D
ef:
	ku = kr + u<<2
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(ku))))
	uj = ui + 1
	*(*uint16)(unsafe.Add(a, uint32(ku))) = uint16(uj)
	goto eg
d7:
	um = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	un = um + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(un)
	goto D
d8:
	ky = 3
	kz = 138
	goto ed
d9:
	kw = 3
	goto ea
eb:
	kx = 6
	goto ec
cn:
	aY = dV
	b1 = g
	kI = kH
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	us = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	if us != 0 {
		goto ei
	}
	uv = 0
	*(*uint16)(unsafe.Add(a, uint32(b1+2))) = uint16(uv)
	b2 = kI
ej:
	kK = aY + 1
	if dW != kK {
		aY = kK
		b1 = b1 + 4
		kI = b2
		goto eh
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if 1 < dX {
		kT = dX
		b5 = b2
		goto cw
	}
	kL = dX
	kM = b2
	goto co
ei:
	ut = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	kJ = ut + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = kJ
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kJ<<2))) = aY
	uu = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+(l0+5208)))) = uint8(uu)
	b2 = aY
	goto ej
cq:
	b4 = kQ
	goto cr
cs:
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	uA = int32(*(*uint16)(unsafe.Add(a, uint32(kG+kR)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = uz - uA
	goto ct
cu:
	dY = kQ
	goto cv
ek:
	b9 = W
	goto u
cz:
	if k0 != k2 {
		W = V
		goto v
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(kZ+b6))))
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(b6+k1))))
	if uint32(uC) < uint32(uB) {
		W = V
		goto v
	}
	goto cA
cB:
	b9 = b7
	goto u
Q:
	*(*int32)(unsafe.Add(a, uint32(ax+b7<<2))) = d1
	k5 = W << 1
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if k5 <= k6 {
		V = k5
		b7 = W
		kW = k6
		goto cy
	}
	goto ek
el:
	ce = Y
	goto w
cE:
	if lf != lh {
		Y = X
		goto x
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(le+v))))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(v+lg))))
	if uint32(uH) < uint32(uG) {
		Y = X
		goto x
	}
	goto cF
cG:
	ce = cc
	goto w
R:
	*(*int32)(unsafe.Add(a, uint32(p+cc<<2))) = d3
	lk = Y << 1
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if lk <= ll {
		X = lk
		cc = Y
		lb = ll
		goto cD
	}
	goto el
cH:
	lv = lt
	goto cI
em:
	ch = aa
	goto y
cK:
	if lC != lE {
		aa = Z
		goto z
	}
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+lB))))
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(v+lD))))
	if uint32(uR) < uint32(uQ) {
		aa = Z
		goto z
	}
	goto cL
cM:
	ch = cf
	goto y
S:
	*(*int32)(unsafe.Add(a, uint32(p+cf<<2))) = d5
	lH = aa << 1
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if lH <= lI {
		Z = lH
		cf = aa
		ly = lI
		goto cJ
	}
	goto em
cO:
	cl = az
	goto cP
cQ:
	u4 = *(*int32)(unsafe.Add(a, uint32(uW+(ck-lN)<<2)))
	ec = u4
	goto cR
cV:
	eh = eg
	l6 = l5
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = l0 + 2904 + eh<<2
	l7 = eh
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = l7 - 1
	l8 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if lO < l8 {
		ei = ei - 4
		l7 = ej
		goto eo
	}
	ek = cj + l8<<2
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(ek)+2)))
	if l9 != aA {
		goto ep
	}
eq:
	ma = l6 - 1
	if ma != 0 {
		eh = ej
		l6 = ma
		goto en
	}
	mb = ej
	goto cW
ep:
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = vd + ve*(aA-l9)
	*(*uint16)(unsafe.Add(a, uint32(ek)+2)) = uint16(aA)
	goto eq
cX:
	co = 0
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = g + co<<2
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(mr)+2)))
	if aZ != 0 {
		goto es
	}
et:
	if co != b5 {
		co = co + 1
		goto er
	}
	goto cY
es:
	ms = 1
	mt = j + aZ<<(uint(ms)%32)
	el = int32(*(*uint16)(unsafe.Add(a, uint32(mt))))
	vv = el + ms
	*(*uint16)(unsafe.Add(a, uint32(mt))) = uint16(vv)
	mu = aZ & 3
	mv = 0
	if 4 <= uint32(aZ) {
		goto eu
	}
	mD = el
	mE = mv
ev:
	en = mD
	mF = mE
	mG = mu
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = 1
	mH = mF | en&cp
	mI = mG - cp
	if mI != 0 {
		en = int32(uint32(en) >> (uint(cp) % 32))
		mF = mH << (uint(cp) % 32)
		mG = mI
		goto ew
	}
	mJ = mH
ex:
	*(*uint16)(unsafe.Add(a, uint32(mr))) = uint16(mJ)
	goto et
eu:
	mw = aZ & 65532
	aB = el
	mx = mv
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 1
	em = 2
	my = int32(uint32(aB)>>3)&a0 | (int32(uint32(aB)>>(uint(em)%32))&a0|(aB&em|(mx|aB&a0)<<(uint(em)%32)))<<(uint(a0)%32)
	mz = my << (uint(a0) % 32)
	mA = 4
	mB = int32(uint32(aB) >> (uint(mA) % 32))
	mC = mw - mA
	if mC != 0 {
		mw = mC
		aB = mB
		mx = mz
		goto ey
	}
	if mu == 0 {
		mJ = my
		goto ex
	}
	mD = mB
	mE = mz
	goto ev
cZ:
	mK = 3
	goto c0
c1:
	mN = l1
	goto c2
Z:
	vT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	mT = int32(int64(vT) | int64(l3<<(uint(cr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(mT)
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mU + mV
	vU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mU+vU))) = uint8(mT)
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mW + mV
	vV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(mW+vV))) = uint8(vW)
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	mY = int32(uint32(l3&65535) >> (uint(16-mX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(mY)
	es = mY
	cs = mX - 13
	goto aa
ab:
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m0 + m1
	vY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m0+vY))) = uint8(es)
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m2 + m1
	vZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(m2+vZ))) = uint8(v0)
	goto F
ac:
	v9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, v9+wa, l1, A)
	goto ad
aL:
	wc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	nb = int32(int64(wc) | int64(et<<(uint(ct)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(nb)
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nc + nd
	wd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nc+wd))) = uint8(nb)
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ne + nd
	we = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(ne+we))) = uint8(wf)
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	wg = int32(uint32(et&65535) >> (uint(16-nf) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(wg)
	ng = nf - 13
	goto aM
aN:
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	cy = wl
	goto a0
aP:
	nj = ev << 2
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(nj)+uint32(_consts[117]))))
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(nj)+uint32(_consts[118]))))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	nl = int32(int64(wn) | int64(nk<<(uint(ey)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(nl)
	if !(16-ex < ey) {
		a1 = ex + ey
		goto f
	}
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nm + nn
	wo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nm+wo))) = uint8(nl)
	no = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = no + nn
	wp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(no+wp))) = uint8(wq)
	np = 16
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	wr = int32(uint32(nk) >> (uint(np-nq) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(wr)
	a1 = ex + nq - np
	goto f
aQ:
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nt + nu
	wt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nt+wt))) = uint8(eB)
	nv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nv + nu
	wu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(nv+wu))) = uint8(wv)
	nw = 16
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	ny = int32(uint32(ns) >> (uint(nw-nx) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(ny)
	cv = ny
	ab = ez + nx - nw
	goto aR
aS:
	ww = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[119])))
	eC = ev - ww
	eD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[120])))
	if 16-eD < ab {
		goto ez
	}
	nG = int32(int64(cv) | int64(eC<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(nG)
	nH = nG
	eE = ab + eD
eA:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = eE
	cw = eE
	nI = nH
	goto aT
ez:
	nz = int32(int64(cv) | int64(eC<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(nz)
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nA + nB
	wx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nA+wx))) = uint8(nz)
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nC + nB
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(nC+wy))) = uint8(wz)
	nD = 16
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	nF = int32(uint32(eC&65535) >> (uint(nD-nE) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(nF)
	nH = nF
	eE = nE + eD - nD
	goto eA
aU:
	nJ = eF + 10602624
	goto aV
aW:
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nM + nN
	wA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nM+wA))) = uint8(eH)
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nO + nN
	wB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(nO+wB))) = uint8(wC)
	nP = 16
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	nR = int32(uint32(nL) >> (uint(nP-nQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(nR)
	eI = nR
	ac = nQ + eG - nP
	goto aX
aZ:
	nS = int32(int64(eI) | int64(eJ<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(nS)
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nT + nU
	wE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nT+wE))) = uint8(nS)
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nV + nU
	wF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(nV+wF))) = uint8(wG)
	nW = 16
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	wH = int32(uint32(eJ&65535) >> (uint(nW-nX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(wH)
	a1 = nX + eK - nW
	goto f
a1:
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n2 + n3
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n2+wL))) = uint8(n1)
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n4 + n3
	wM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(n4+wM))) = uint8(wN)
	n5 = 16
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	wO = int32(uint32(n0) >> (uint(n5-n6) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(wO)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = n6 + eL - n5
	goto a2
ah:
	n7 = int32(int64(eM) | int64(eO<<(uint(aD)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(n7)
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n8 + n9
	wQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n8+wQ))) = uint8(n7)
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oa + n9
	wR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(oa+wR))) = uint8(wS)
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	eP = int32(uint32(eO&65535) >> (uint(16-ob) % 32))
	aE = ob - 11
	goto ai
aj:
	oc = int32(int64(eP) | int64(a2<<(uint(aE)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(oc)
	od = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = od + oe
	wT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(od+wT))) = uint8(oc)
	of = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = of + oe
	wU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(of+wU))) = uint8(wV)
	og = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	eQ = int32(uint32(a2&65535) >> (uint(16-og) % 32))
	aF = og - 11
	goto ak
al:
	oh = int32(int64(eQ) | int64(eR<<(uint(aF)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(oh)
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oi + oj
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oi+wW))) = uint8(oh)
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ok + oj
	wX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(ok+wX))) = uint8(wY)
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	om = int32(uint32(eR&65535) >> (uint(16-ol) % 32))
	eS = ol - 12
	goto am
ao:
	op = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = op + oq
	w0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(op+w0))) = uint8(eU)
	or = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = or + oq
	w1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(or+w1))) = uint8(w2)
	os = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	ot = int32(uint32(oo) >> (uint(16-os) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(ot)
	ou = ot
	eV = os - 13
	goto ap
aq:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	if eX != 0 {
		goto eB
	}
	ow = 3
eC:
	if eX != 0 {
		goto eD
	}
	ox = 138
eE:
	oy = l0 + 2684
	eY = ow
	aG = eW
	eZ = ox
	e0 = -1
	w = eX
	e1 = eW
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = 1
	oA = e1 + oz
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(T+oA<<2)+2)))
	a3 = aG + oz
	if base.B2i32(w != aH)|base.B2i32(eZ <= a3) == 0 {
		goto eG
	}
	if a3 < eY {
		goto eH
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if w != 0 {
		goto eI
	}
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	if aG <= 9 {
		goto eJ
	}
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	fe = int32(int64(o5) | int64(ph<<(uint(x)%32)))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-ff < x {
		goto eK
	}
	aK = ff + x
	fg = fe
eL:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = aK
	fh = aG + 65526
	if 10 <= aK {
		goto eM
	}
	xC = int32(int64(fg) | int64(fh<<(uint(aK)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(xC)
	aL = aK + 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = aL
eN:
	ps = 0
	if aH == ps {
		goto eO
	}
	xD = base.B2i32(w == aH)
	if w == aH {
		goto eP
	}
	pt = 7
eQ:
	if w == aH {
		goto eR
	}
	pu = 4
eS:
	pv = pt
	pw = pu
eT:
	px = pw
	py = ps
	pz = pv
	pA = w
eU:
	if eN != e1 {
		eY = px
		aG = py
		eZ = pz
		e0 = pA
		w = aH
		e1 = oA
		goto eF
	}
	goto ar
eB:
	ow = 4
	goto eC
eD:
	ox = 7
	goto eE
eG:
	px = eY
	py = a3
	pz = eZ
	pA = e0
	goto eU
eH:
	oB = oy + w<<2
	w3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	oC = a3
	cA = w3
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(oB))))
	oE = int32(int64(w4) | int64(oD<<(uint(cA)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(oE)
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(oB)+2)))
	if 16-e2 < cA {
		goto eW
	}
	e3 = e2 + cA
eX:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = e3
	oK = oC - 1
	if oK != 0 {
		oC = oK
		cA = e3
		goto eV
	}
	goto eN
eW:
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oF + oG
	w5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oF+w5))) = uint8(oE)
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oH + oG
	w6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(oH+w6))) = uint8(w7)
	oI = 16
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	w8 = int32(uint32(oD) >> (uint(oI-oJ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(w8)
	e3 = e2 + oJ - oI
	goto eX
eI:
	if e0 == w {
		goto eY
	}
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	oL = oy + w<<2
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(oL))))
	oN = int32(int64(w9) | int64(oM<<(uint(x)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(oN)
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(oL)+2)))
	if 16-e4 < x {
		goto eZ
	}
	e5 = e4 + x
e0:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = e5
	oT = aG
	cB = e5
e1:
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	e6 = int32(int64(xe) | int64(oU<<(uint(cB)%32)))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-e7 < cB {
		goto e2
	}
	aI = e7 + cB
	e8 = e6
e3:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = aI
	e9 = oT + 65533
	if 15 <= aI {
		goto e4
	}
	xm = int32(int64(e8) | int64(e9<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(xm)
	aL = aI + 2
	goto c
eY:
	oT = a3
	cB = x
	goto e1
eZ:
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oO + oP
	xa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oO+xa))) = uint8(oN)
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oQ + oP
	xb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(oQ+xb))) = uint8(xc)
	oR = 16
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	xd = int32(uint32(oM) >> (uint(oR-oS) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(xd)
	e5 = e4 + oS - oR
	goto e0
e2:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(e6)
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oV + oW
	xf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oV+xf))) = uint8(e6)
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oX + oW
	xg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(oX+xg))) = uint8(xh)
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	oZ = 16
	aI = e7 + oY - oZ
	e8 = int32(uint32(oU) >> (uint(oZ-oY) % 32))
	goto e3
e4:
	o0 = int32(int64(e8) | int64(e9<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(o0)
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o1 + o2
	xi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(o1+xi))) = uint8(o0)
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o3 + o2
	xj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(o3+xj))) = uint8(xk)
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	xl = int32(uint32(e9&65535) >> (uint(16-o4) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(xl)
	aL = o4 - 14
	goto c
eJ:
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	fa = int32(int64(o5) | int64(o6<<(uint(x)%32)))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-fb < x {
		goto e5
	}
	aJ = fb + x
	fc = fa
e6:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = aJ
	fd = aG + 65534
	if 14 <= aJ {
		goto e7
	}
	xu = int32(int64(fc) | int64(fd<<(uint(aJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(xu)
	aL = aJ + 3
	goto c
e5:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(fa)
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o7 + o8
	xn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(o7+xn))) = uint8(fa)
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o9 + o8
	xo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(o9+xo))) = uint8(xp)
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	pb = 16
	aJ = fb + pa - pb
	fc = int32(uint32(o6) >> (uint(pb-pa) % 32))
	goto e6
e7:
	pc = int32(int64(fc) | int64(fd<<(uint(aJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(pc)
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pd + pe
	xq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pd+xq))) = uint8(pc)
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pf + pe
	xr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(pf+xr))) = uint8(xs)
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	xt = int32(uint32(fd&65535) >> (uint(16-pg) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(xt)
	aL = pg - 13
	goto c
eK:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(fe)
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pi + pj
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pi+xv))) = uint8(fe)
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pk + pj
	xw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(pk+xw))) = uint8(xx)
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	pm = 16
	aK = ff + pl - pm
	fg = int32(uint32(ph) >> (uint(pm-pl) % 32))
	goto eL
eM:
	pn = int32(int64(fg) | int64(fh<<(uint(aK)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(pn)
	po = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = po + pp
	xy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(po+xy))) = uint8(pn)
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pq + pp
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(pq+xz))) = uint8(xA)
	pr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	xB = int32(uint32(fh&65535) >> (uint(16-pr) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(xB)
	aL = pr - 9
	goto c
eO:
	pv = 138
	pw = 3
	goto eT
eP:
	pt = 6
	goto eQ
eR:
	pu = 3
	goto eS
as:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(bZ)+2)))
	if fj != 0 {
		goto e8
	}
	pB = 3
e9:
	if fj != 0 {
		goto fa
	}
	pC = 138
fb:
	pD = l0 + 2684
	fk = pB
	aM = fi
	fl = pC
	fm = -1
	y = fj
	fn = fi
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pE = 1
	pF = fn + pE
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+pF<<2)+2)))
	a4 = aM + pE
	if base.B2i32(y != aN)|base.B2i32(fl <= a4) == 0 {
		goto fd
	}
	if a4 < fk {
		goto fe
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if y != 0 {
		goto ff
	}
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	if aM <= 9 {
		goto fg
	}
	qm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	fA = int32(int64(qa) | int64(qm<<(uint(z)%32)))
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-fB < z {
		goto fh
	}
	aQ = fB + z
	fC = fA
fi:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = aQ
	fD = aM + 65526
	if 10 <= aQ {
		goto fj
	}
	yd = int32(int64(fC) | int64(fD<<(uint(aQ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(yd)
	aR = aQ + 7
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = aR
fk:
	qx = 0
	if aN == qx {
		goto fl
	}
	ye = base.B2i32(y == aN)
	if y == aN {
		goto fm
	}
	qy = 7
fn:
	if y == aN {
		goto fo
	}
	qz = 4
fp:
	qA = qy
	qB = qz
fq:
	qC = qB
	qD = qx
	qE = qA
	qF = y
fr:
	if a2 != fn {
		fk = qC
		aM = qD
		fl = qE
		fm = qF
		y = aN
		fn = pF
		goto fc
	}
	goto at
e8:
	pB = 4
	goto e9
fa:
	pC = 7
	goto fb
fd:
	qC = fk
	qD = a4
	qE = fl
	qF = fm
	goto fr
fe:
	pG = pD + y<<2
	xE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	pH = a4
	cC = xE
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	pI = int32(*(*uint16)(unsafe.Add(a, uint32(pG))))
	pJ = int32(int64(xF) | int64(pI<<(uint(cC)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(pJ)
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(pG)+2)))
	if 16-fo < cC {
		goto ft
	}
	fp = fo + cC
fu:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = fp
	pP = pH - 1
	if pP != 0 {
		pH = pP
		cC = fp
		goto fs
	}
	goto fk
ft:
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pK + pL
	xG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pK+xG))) = uint8(pJ)
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pM + pL
	xH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(pM+xH))) = uint8(xI)
	pN = 16
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	xJ = int32(uint32(pI) >> (uint(pN-pO) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(xJ)
	fp = fo + pO - pN
	goto fu
ff:
	if fm == y {
		goto fv
	}
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	pQ = pD + y<<2
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(pQ))))
	pS = int32(int64(xK) | int64(pR<<(uint(z)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(pS)
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(pQ)+2)))
	if 16-fq < z {
		goto fw
	}
	fr = fq + z
fx:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = fr
	pY = aM
	cD = fr
fy:
	xP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	fs = int32(int64(xP) | int64(pZ<<(uint(cD)%32)))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-ft < cD {
		goto fz
	}
	aO = ft + cD
	fu = fs
fA:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = aO
	fv = pY + 65533
	if 15 <= aO {
		goto fB
	}
	xX = int32(int64(fu) | int64(fv<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(xX)
	aR = aO + 2
	goto d
fv:
	pY = a4
	cD = z
	goto fy
fw:
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pT + pU
	xL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pT+xL))) = uint8(pS)
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pV + pU
	xM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(pV+xM))) = uint8(xN)
	pW = 16
	pX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	xO = int32(uint32(pR) >> (uint(pW-pX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(xO)
	fr = fq + pX - pW
	goto fx
fz:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(fs)
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p0 + p1
	xQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(p0+xQ))) = uint8(fs)
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p2 + p1
	xR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(p2+xR))) = uint8(xS)
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	p4 = 16
	aO = ft + p3 - p4
	fu = int32(uint32(pZ) >> (uint(p4-p3) % 32))
	goto fA
fB:
	p5 = int32(int64(fu) | int64(fv<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(p5)
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p6 + p7
	xT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(p6+xT))) = uint8(p5)
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p8 + p7
	xU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(p8+xU))) = uint8(xV)
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	xW = int32(uint32(fv&65535) >> (uint(16-p9) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(xW)
	aR = p9 - 14
	goto d
fg:
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	fw = int32(int64(qa) | int64(qb<<(uint(z)%32)))
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-fx < z {
		goto fC
	}
	aP = fx + z
	fy = fw
fD:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = aP
	fz = aM + 65534
	if 14 <= aP {
		goto fE
	}
	x5 = int32(int64(fy) | int64(fz<<(uint(aP)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(x5)
	aR = aP + 3
	goto d
fC:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(fw)
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qc + qd
	xY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qc+xY))) = uint8(fw)
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qe + qd
	xZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(qe+xZ))) = uint8(x0)
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	qg = 16
	aP = fx + qf - qg
	fy = int32(uint32(qb) >> (uint(qg-qf) % 32))
	goto fD
fE:
	qh = int32(int64(fy) | int64(fz<<(uint(aP)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(qh)
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qi + qj
	x1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qi+x1))) = uint8(qh)
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qk + qj
	x2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(qk+x2))) = uint8(x3)
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	x4 = int32(uint32(fz&65535) >> (uint(16-ql) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(x4)
	aR = ql - 13
	goto d
fh:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(fA)
	qn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qn + qo
	x6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qn+x6))) = uint8(fA)
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qp + qo
	x7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(qp+x7))) = uint8(x8)
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	qr = 16
	aQ = fB + qq - qr
	fC = int32(uint32(qm) >> (uint(qr-qq) % 32))
	goto fi
fj:
	qs = int32(int64(fC) | int64(fD<<(uint(aQ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(qs)
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qt + qu
	x9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qt+x9))) = uint8(qs)
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qv + qu
	ya = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(qv+ya))) = uint8(yb)
	qw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	yc = int32(uint32(fD&65535) >> (uint(16-qw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(yc)
	aR = qw - 9
	goto d
fl:
	qA = 138
	qB = 3
	goto fq
fm:
	qy = 6
	goto fn
fo:
	qz = 3
	goto fp
au:
	yg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	cG = yg
	goto aH
aw:
	qI = T + fF<<2
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(qI)+2)))
	yi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(qI))))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	qK = int32(int64(yi) | int64(qJ<<(uint(fI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(qK)
	if !(16-fH < fI) {
		a5 = fH + fI
		goto e
	}
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qL + qM
	yj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qL+yj))) = uint8(qK)
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qN + qM
	yk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(qN+yk))) = uint8(yl)
	qO = 16
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	ym = int32(uint32(qJ) >> (uint(qO-qP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(ym)
	a5 = fH + qP - qO
	goto e
ax:
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qT + qU
	yo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qT+yo))) = uint8(fM)
	qV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qV + qU
	yp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(qV+yp))) = uint8(yq)
	qW = 16
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	qY = int32(uint32(qS) >> (uint(qW-qX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(qY)
	cE = qY
	ad = fK + qX - qW
	goto ay
az:
	yr = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[119])))
	fN = fF - yr
	fO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[120])))
	if 16-fO < ad {
		goto fF
	}
	q6 = int32(int64(cE) | int64(fN<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(q6)
	q7 = q6
	fP = ad + fO
fG:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = fP
	cF = fP
	q8 = q7
	goto aA
fF:
	qZ = int32(int64(cE) | int64(fN<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q0 + q1
	ys = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(q0+ys))) = uint8(qZ)
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q2 + q1
	yt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(q2+yt))) = uint8(yu)
	q3 = 16
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	q5 = int32(uint32(fN&65535) >> (uint(q3-q4) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(q5)
	q7 = q5
	fP = q4 + fO - q3
	goto fG
aB:
	q9 = fQ + 10602624
	goto aC
aD:
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	re = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rd + re
	yv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rd+yv))) = uint8(fT)
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rf + re
	yw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(rf+yw))) = uint8(yx)
	rg = 16
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	ri = int32(uint32(rc) >> (uint(rg-rh) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(ri)
	fU = ri
	ae = rh + fS - rg
	goto aE
aG:
	rj = int32(int64(fU) | int64(fV<<(uint(ae)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(rj)
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rk + rl
	yz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rk+yz))) = uint8(rj)
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rm + rl
	yA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(rm+yA))) = uint8(yB)
	rn = 16
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	yC = int32(uint32(fV&65535) >> (uint(rn-ro) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(yC)
	a5 = ro + fW - rn
	goto e
aI:
	rt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ru = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rt + ru
	yG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rt+yG))) = uint8(rs)
	rv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rv + ru
	yH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(rv+yH))) = uint8(yI)
	rw = 16
	rx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	yJ = int32(uint32(rr) >> (uint(rw-rx) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(yJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = rx + fX - rw
	goto aJ
af:
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if 9 <= rB {
		goto fH
	}
	if rB <= 0 {
		goto V
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rF + 1
	yP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(rF+yP))) = uint8(yQ)
V:
	rG = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = uint16(rG)
	yR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = rG
	rH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))) = (yR-rH)&7 + rH
	goto ag
fH:
	rC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rC + rD
	yL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(rC+yL))) = uint8(yM)
	rE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rE + rD
	yN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(rE+yN))) = uint8(yO)
	goto V
}
func Fn6313(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var aa, cE, d, c, aD, aE, aF, ab, w, z, aG, cF, cG, aH, cH, cI int32
	var A, aI, ac, aJ, aK, aL, q, aM, aN, B, aO, cJ, C, aP, aQ, cK int32
	var cL, cM, cN, ad, ae, aR, D, E, r, i, af, aS, aT, j, F, aU int32
	var aV, aW, G, aX, aY, aZ, a0, cO, cP, k, a1, ag, a2, cQ, cR, a3 int32
	var a4, H, a5, g, e, cS, I, h, a6, a7, ah, J, a8, l, K, a9 int32
	var ba, bb, L, bc, bd, be, bf, cT, cU, n, bg, ai, bh, cV, cW, bi int32
	var bj, N, s, cX, bk, bl, aj, cY, bm, bn, bo, cZ, bp, c0, c1, bq int32
	var br, bs, bt, bu, c2, bv, o, O, bw, bx, by, P, bz, bA, bB, bC int32
	var c3, c4, p, bD, ak, bE, c5, c6, bF, bG, Q, bH, bI, c7, bJ, al int32
	var c8, R, bK, c9, t, bL, bM, S, da, db, dc, am, an, ao, bN, bO int32
	var T, bP, bQ, ap, dd, aq, de, U, bR, bS, df, dg, dh, ar, di, bT int32
	var dj, dk, as, bU, bV, bW, at, au, V, bX, W, bY, dl, dm, dn, do int32
	var dp, av, u, bZ, aw, b0, ax, b1, ay, b2, az, b3, dq, dr, b4, b5 int32
	var b6, ds, dt, f, b7, b8, du, b9, dv, ca, dw, cb, dx, cc, dy, cd int32
	var dz, ce, dA, cf, dB, cg, dC, ch, dD, ci, dE, cj, dF, ck, dG, dH int32
	var X, cl, x, cm, cn, aA, dI, co, cp, cq, v, cr, y, aB, cs, ct int32
	var cu, cv, cw, cx, cy, aC, cz, cA, Y, cB, cC, cD int32
	var Z int64
	_ = cJ
	aa = 0
	cE = m.G0
	d = cE - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = 2461016260608
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = -1
	ab = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if aa < ab {
		goto l
	}
	aJ = aa
	aK = aF
m:
	aL = aJ
	q = aK
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 1
	aN = aL + aM
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = aN
	B = 2
	aO = q + aM
	cJ = base.B2i32(q < B)
	if q < B {
		goto o
	}
	C = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+aN<<(uint(B)%32)))) = C
	aP = C << 2
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(c+aP))) = uint16(aQ)
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(C+(l0+5208)))) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = cL - aQ
	if aE != 0 {
		goto q
	}
r:
	if q < B {
		goto s
	}
	ad = q
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if ae < 2 {
		aL = ae
		q = ad
		goto n
	}
	aR = ae
	D = ad
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D
	E = l0 + 5208
	r = l0 + 2908
	i = int32(uint32(aR) >> 1)
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(r+i<<2)))
	aS = i << 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if aT < aS {
		H = i
		goto a
	}
	j = aS
	F = i
	aU = aT
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+af<<2))))
	if aU <= j {
		k = j
		goto b
	}
	aW = j | 1
	G = 2
	aX = *(*int32)(unsafe.Add(a, uint32(r+aW<<(uint(G)%32))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+aX<<(uint(G)%32)))))
	aZ = *(*int32)(unsafe.Add(a, uint32(r+j<<(uint(G)%32))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aZ<<(uint(G)%32)))))
	if uint32(a0) <= uint32(aY) {
		goto x
	}
y:
	k = aW
b:
	a1 = 2
	ag = *(*int32)(unsafe.Add(a, uint32(r+k<<(uint(a1)%32))))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag<<(uint(a1)%32)))))
	if uint32(aV) < uint32(a2) {
		goto z
	}
	if a2 != aV {
		goto h
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+af))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ag+E))))
	if uint32(cR) < uint32(cQ) {
		goto h
	}
	H = F
a:
	*(*int32)(unsafe.Add(a, uint32(r+H<<2))) = af
	a5 = 1
	if a5 < i {
		i = i - a5
		goto v
	}
	g = l0 + 5208
	e = l0 + 2908
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	I = cS
	h = ab
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 1
	a7 = I - a6
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = a7
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	J = *(*int32)(unsafe.Add(a, uint32(e+I<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = J
	if I < 3 {
		N = a6
		goto c
	}
	a8 = 2
	l = a8
	K = 1
	a9 = a7
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<(uint(a8)%32)))))
	if a9 <= l {
		n = l
		goto d
	}
	bb = l | 1
	L = 2
	bc = *(*int32)(unsafe.Add(a, uint32(e+bb<<(uint(L)%32))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+bc<<(uint(L)%32)))))
	be = *(*int32)(unsafe.Add(a, uint32(e+l<<(uint(L)%32))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+be<<(uint(L)%32)))))
	if uint32(bf) <= uint32(bd) {
		goto C
	}
D:
	n = bb
d:
	bg = 2
	ai = *(*int32)(unsafe.Add(a, uint32(e+n<<(uint(bg)%32))))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+ai<<(uint(bg)%32)))))
	if uint32(ba) < uint32(bh) {
		goto E
	}
	if bh != ba {
		goto i
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(g+J))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ai+g))))
	if uint32(cW) < uint32(cV) {
		goto i
	}
	N = K
c:
	s = 2
	*(*int32)(unsafe.Add(a, uint32(e+N<<(uint(s)%32)))) = J
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	bk = 1
	bl = cX - bk
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = bl
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(e+bl<<(uint(s)%32)))) = ah
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	bm = cY - bk
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = bm
	*(*int32)(unsafe.Add(a, uint32(e+bm<<(uint(s)%32)))) = aj
	bn = c + h<<(uint(s)%32)
	bo = c + aj<<(uint(s)%32)
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	bp = c + ah<<(uint(s)%32)
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	c1 = cZ + c0
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(c1)
	bq = h + g
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g+ah))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aj+g))))
	if uint32(bs) < uint32(br) {
		goto F
	}
	bt = bs
G:
	bu = 1
	c2 = bt + bu
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(c2)
	*(*uint16)(unsafe.Add(a, uint32(bo)+2)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(bp)+2)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = h
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if bv < 2 {
		Q = bu
		goto e
	}
	o = 2
	O = 1
	bw = bv
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if bw <= o {
		p = o
		goto f
	}
	by = o | 1
	P = 2
	bz = *(*int32)(unsafe.Add(a, uint32(e+by<<(uint(P)%32))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+bz<<(uint(P)%32)))))
	bB = *(*int32)(unsafe.Add(a, uint32(e+o<<(uint(P)%32))))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+bB<<(uint(P)%32)))))
	if uint32(bC) <= uint32(bA) {
		goto I
	}
J:
	p = by
f:
	bD = 2
	ak = *(*int32)(unsafe.Add(a, uint32(e+p<<(uint(bD)%32))))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+ak<<(uint(bD)%32)))))
	if uint32(bx) < uint32(bE) {
		goto K
	}
	if bE != bx {
		goto j
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g+ak))))
	if uint32(c6) < uint32(c5) {
		goto j
	}
	Q = O
e:
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(e+Q<<2))) = h
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if bH < bI {
		I = bI
		h = h + bH
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	bJ = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = bJ
	al = 2
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(e+bJ<<(uint(al)%32)))) = c8
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	c9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	t = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = Z
	da = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	db = *(*int32)(unsafe.Add(a, uint32(e+da<<(uint(al)%32))))
	dc = 0
	*(*uint16)(unsafe.Add(a, uint32(S+db<<(uint(al)%32))+2)) = uint16(dc)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	if 571 < am {
		goto g
	}
	an = l0 + 2876
	ao = am<<2 + l0 + 2912
	bN = 0
	bO = am - 572
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(ao)))
	bP = 2
	bQ = T << (uint(bP) % 32)
	ap = S + bQ
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+2)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(S+dd<<(uint(bP)%32))+2)))
	de = base.B2i32(t <= aq)
	if t <= aq {
		goto M
	}
	U = aq + 1
N:
	*(*uint16)(unsafe.Add(a, uint32(ap)+2)) = uint16(U)
	if bM < T {
		goto k
	}
	bR = 1
	bS = an + U<<(uint(bR)%32)
	df = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	dg = df + bR
	*(*uint16)(unsafe.Add(a, uint32(bS))) = uint16(dg)
	if bL <= T {
		goto O
	}
	ar = 0
P:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = di + bT*(ar+U)
	if bK == 0 {
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(bK+bQ)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = dj + (ar+dk)*bT
k:
	as = bN + de
	bU = bO + 1
	if bU != 0 {
		ao = ao + 4
		bN = as
		bO = bU
		goto L
	}
	if as == 0 {
		goto g
	}
	bV = t << 1
	bW = an + bV
	at = as
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = l0 + bV + 2878
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = au - 2
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(au-4))))
	if bX == 0 {
		au = V
		goto R
	}
	W = 2
	bY = 1
	dl = bX - bY
	*(*uint16)(unsafe.Add(a, uint32(V-W))) = uint16(dl)
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	dn = dm + W
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(dn)
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	dp = do - bY
	*(*uint16)(unsafe.Add(a, uint32(bW))) = uint16(dp)
	if W < at {
		at = at - W
		goto Q
	}
	if t == 0 {
		goto g
	}
	av = 573
	u = t
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(an+u<<1))))
	if bZ != 0 {
		goto T
	}
	b5 = av
U:
	b6 = u - 1
	if b6 != 0 {
		av = b5
		u = b6
		goto S
	}
g:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	f = 1
	b7 = dt << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(b7)
	b8 = (ds + b7) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(b8)
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	b9 = (b8 + du) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(b9)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	ca = (b9 + dv) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(ca)
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	cb = (ca + dw) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cb)
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	cc = (cb + dx) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cc)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	cd = (cc + dy) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(cd)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	ce = (cd + dz) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ce)
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	cf = (ce + dA) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(cf)
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	cg = (cf + dB) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(cg)
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	ch = (cg + dC) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(ch)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	ci = (ch + dD) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(ci)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	cj = (dE + ci) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(cj)
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	ck = (dF + cj) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ck)
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	dH = (ck + dG) << (uint(f) % 32)
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(dH)
	if 0 <= D {
		goto V
	}
W:
	m.StepsLeft = b
	return
l:
	w = aa
	z = c
	aG = aF
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if cF != 0 {
		goto Y
	}
	cI = 0
	*(*uint16)(unsafe.Add(a, uint32(z+2))) = uint16(cI)
	A = aG
Z:
	aI = w + 1
	if ab != aI {
		w = aI
		z = z + 4
		aG = A
		goto X
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if 1 < ac {
		aR = ac
		D = A
		goto u
	}
	aJ = ac
	aK = A
	goto m
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	aH = cG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = aH
	*(*int32)(unsafe.Add(a, uint32(l0+2908+aH<<2))) = w
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(w+(l0+5208)))) = uint8(cH)
	A = w
	goto Z
o:
	C = aO
	goto p
q:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aP)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = cM - cN
	goto r
s:
	ad = aO
	goto t
aa:
	H = k
	goto a
x:
	if aY != a0 {
		k = j
		goto b
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aX+E))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(E+aZ))))
	if uint32(cP) < uint32(cO) {
		k = j
		goto b
	}
	goto y
z:
	H = F
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(r+F<<2))) = ag
	a3 = k << 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if a3 <= a4 {
		j = a3
		F = k
		aU = a4
		goto w
	}
	goto aa
ab:
	N = n
	goto c
C:
	if bd != bf {
		n = l
		goto d
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bc+g))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(g+be))))
	if uint32(cU) < uint32(cT) {
		n = l
		goto d
	}
	goto D
E:
	N = K
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e+K<<2))) = ai
	bi = n << 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if bi <= bj {
		l = bi
		K = n
		a9 = bj
		goto B
	}
	goto ab
F:
	bt = br
	goto G
ac:
	Q = p
	goto e
I:
	if bA != bC {
		p = o
		goto f
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g+bz))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+bB))))
	if uint32(c4) < uint32(c3) {
		p = o
		goto f
	}
	goto J
K:
	Q = O
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(e+O<<2))) = ak
	bF = p << 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if bF <= bG {
		o = bF
		O = p
		bw = bG
		goto H
	}
	goto ac
M:
	U = t
	goto N
O:
	dh = *(*int32)(unsafe.Add(a, uint32(c9+(T-bL)<<2)))
	ar = dh
	goto P
T:
	aw = av
	b0 = bZ
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = l0 + 2904 + aw<<2
	b1 = aw
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = b1 - 1
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bM < b2 {
		ax = ax - 4
		b1 = ay
		goto ae
	}
	az = S + b2<<2
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(az)+2)))
	if b3 != u {
		goto af
	}
ag:
	b4 = b0 - 1
	if b4 != 0 {
		aw = ay
		b0 = b4
		goto ad
	}
	b5 = ay
	goto U
af:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = dq + dr*(u-b3)
	*(*uint16)(unsafe.Add(a, uint32(az)+2)) = uint16(u)
	goto ag
V:
	X = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = c + X<<2
	x = int32(*(*uint16)(unsafe.Add(a, uint32(cl)+2)))
	if x != 0 {
		goto ai
	}
aj:
	if X != D {
		X = X + 1
		goto ah
	}
	goto W
ai:
	cm = 1
	cn = d + x<<(uint(cm)%32)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	dI = aA + cm
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(dI)
	co = x & 3
	cp = 0
	if 4 <= uint32(x) {
		goto ak
	}
	cx = aA
	cy = cp
al:
	aC = cx
	cz = cy
	cA = co
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	cB = cz | aC&Y
	cC = cA - Y
	if cC != 0 {
		aC = int32(uint32(aC) >> (uint(Y) % 32))
		cz = cB << (uint(Y) % 32)
		cA = cC
		goto am
	}
	cD = cB
an:
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(cD)
	goto aj
ak:
	cq = x & 65532
	v = aA
	cr = cp
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	aB = 2
	cs = int32(uint32(v)>>3)&y | (int32(uint32(v)>>(uint(aB)%32))&y|(v&aB|(cr|v&y)<<(uint(aB)%32)))<<(uint(y)%32)
	ct = cs << (uint(y) % 32)
	cu = 4
	cv = int32(uint32(v) >> (uint(cu) % 32))
	cw = cq - cu
	if cw != 0 {
		cq = cw
		v = cv
		cr = ct
		goto ao
	}
	if co == 0 {
		cD = cs
		goto an
	}
	cx = cv
	cy = ct
	goto al
}
func Fn8166(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c8, f, bb, c9, U, q, da, db, V, dc, bc, bd, ax, ay, be int32
	var bf, dd, de, bg, W, bh, X, bi, df, az, bj, dg, aA, bk, dh, bl int32
	var bm, bn, F, G, H, I, J, di, s, dj, dk, dl, e, l, aB, K int32
	var dm, dn, do, bo, dp, bp, dq, bq, br, Y, dr, ds, t, bs, bt, dt int32
	var aC, aD, du, dv, dw, u, dx, Z, dy, dz, dA, dB, bu, dC, aa, dD int32
	var dE, dF, dG, bv, dH, ab, dI, dJ, dK, dL, bw, dM, ac, dN, dO, dP int32
	var dQ, bx, aE, dR, j, g, r, dS, by, bz, aF, dT, bA, dU, ad, i int32
	var bB, L, N, bC, aG, dV, bD, bE, aH, bF, bG, aI, dW, bH, bI, aJ int32
	var bJ, bK, ae, af, dX, dY, dZ, d, bL, d0, d1, h, d2, c, d3, d4 int32
	var d5, d6, ag, ah, ai, bM, aj, ak, al, am, bN, an, d7, aK, bO, bP int32
	var bQ, bR, d8, aL, bS, bT, bU, bV, d9, ea, eb, ec, ed, ee, aM, aN int32
	var ef, bW, bX, eg, bY, bZ, aO, eh, ao, b0, b1, aP, ei, ap, b2, b3 int32
	var aQ, b4, b5, aR, b6, b7, ej, aq, ek, ar, el, v, b8, b9, ca, cb int32
	var cc, cd, ce, cf, em, O, P, cg, ch, w, aS, x, Q, ci, en, cj int32
	var eo, ep, eq, ck, cl, y, er, cm, o, es, et, eu, ev, ew, ex, cn int32
	var co, p, cp, cq, z, ey, aT, A, R, cr, ez, cs, eA, eB, eC, ct int32
	var cu, B, S, eD, aU, C, cv, aV, cw, cx, cy, cz, as, D, eE, eF int32
	var eG, eH, T, aW, cA, cB, cC, cD, cE, cF, aX, eI, at, cG, cH, aY int32
	var eJ, au, cI, cJ, aZ, cK, cL, a0, cM, eK, eL, cN, E, a1, cO, eM int32
	var eN, eO, eP, eQ, eR, k int32
	var eS, eT, av, eU, eV, cP, cQ, cR, cS, a2, a3, a4, cT, a5, cU, eW float64
	var cV, eX, eY, cW, aw, cX, eZ, cY, e0, cZ, e1, c0, e2, e3, e4, e5 float64
	var e6, c1, e7, c2, e8, e9, fa, fb, fc, a6, fd, a7, fe, c3, ff, c4 float64
	var fg, fh, fi, fj, fk, a8, fl, a9 float64
	var fm, c5, c6, ba, c7 int64
	_ = dY
	n = 0
	c8 = m.G0
	f = c8 - 112
	m.G0 = f
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bb&-2 != 2 {
		goto v
	}
	U = l0 + 48
	q = *(*int32)(unsafe.Add(a, _consts[121]))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if da == 8 {
		goto w
	}
	az = q
x:
	bj = 1
	if az == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(az)+4))
	F = bj
	G = U
	H = 3
	I = n
	J = dg + 16
f:
	m.StepsLeft = b - 1
	Fn672(m, H, F, J, I, G)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	k = f
b:
	m.G0 = k + 112
	m.StepsLeft = b
	return
m:
	dj = *(*int32)(unsafe.Add(a, uint32(aA)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+24))
	if dk == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8432995, 0)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	k = f
	goto b
n:
	s = 0
	goto m
v:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 == 0 {
		F = 0
		G = n
		H = 1
		I = n
		J = n
		goto f
	}
a:
	m.StepsLeft = b
	return
h:
	aA = l0 - -64
	bk = 9
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dh != 7 {
		goto A
	}
	if bb == 2 {
		goto n
	}
	bl = l0 + 80
	bm = 7
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bn == bm {
		s = bl
		goto m
	}
	if bn == 1 {
		goto n
	}
	F = 3
	G = bl
	H = bk
	I = bm
	J = n
	goto f
w:
	if q == 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(db)+16))
	if V == q {
		goto h
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if dc&1 != 0 {
		goto B
	}
	bg = V
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	bh = base.B2i32(W == q)
	if W == q {
		X = bh
		goto i
	}
	if W != 0 {
		bg = W
		goto C
	}
	X = bh
i:
	bi = X
D:
	if bi != 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, _consts[121]))
	az = df
	goto x
B:
	bc = *(*int32)(unsafe.Add(a, uint32(V)+272))
	if bc == 0 {
		goto E
	}
	bd = bc + 1
	ax = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = bd - 1
	be = 0
	bf = base.B2i32(ay != be)
	if ay == be {
		X = bf
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)+288))
	de = *(*int32)(unsafe.Add(a, uint32(dd+ax)))
	if de != q {
		bd = ay
		ax = ax + 4
		goto F
	}
	X = bf
	goto i
E:
	bi = 0
	goto D
y:
	F = bj
	G = U
	H = 9
	I = 18
	J = n
	goto f
A:
	F = 2
	G = aA
	H = bk
	I = 6
	J = n
	goto f
G:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8396355, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	k = f
	goto b
H:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8396380, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	k = f
	goto b
I:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8396314, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	k = f
	goto b
J:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8396334, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	k = f
	goto b
z:
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	e = *(*int32)(unsafe.Add(a, uint32(dl-40)))
	l = 0
	aB = f + 32
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 6 {
		goto L
	}
	u = f + 108
	if s != 0 {
		goto M
	}
	aE = 0
N:
	dR = m.G0
	j = dR - 80
	m.G0 = j
	if aE == 0 {
		goto O
	}
	g = aE
P:
	r = f + 32
	m.StepsLeft = b - 1
	dS = Fn7947(m, g, r, j+16)
	a = m.M
	b = m.StepsLeft
	if dS != 0 {
		goto Q
	}
R:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	E = f
	a1 = cN
o:
	m.G0 = j + 80
	if a1 == 0 {
		goto S
	}
	cO = *(*int32)(unsafe.Add(a, uint32(E)+108))
	if cO == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn8038(m, l1, cO)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	k = E
	goto b
L:
	K = *(*int32)(unsafe.Add(a, uint32(aA)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if dm&4 != 0 {
		goto U
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bq = bp + (dq|l)<<2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br == -1 {
		goto j
	}
	Y = br + bp
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if l == dr {
		goto W
	}
X:
	bq = Y + 12
	goto V
p:
	l = l + 1
	aB = aB + 8
	goto K
Y:
	if t == 0 {
		goto p
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bs == 10 {
		goto Z
	}
	aC = t
	aD = bs
aa:
	if uint32((aD-4)&255) <= 2 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	m.StepsLeft = b - 1
	Fn678(m, 2, 8517812, f+16)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	k = f
	goto b
k:
	goto Y
j:
	t = 0
	goto k
U:
	dn = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if uint32(dn) <= uint32(l) {
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bo = do + l<<4
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	if dp != 0 {
		t = bo
		goto k
	}
	goto j
W:
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if ds == 0 {
		t = Y
		goto k
	}
	goto X
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+16)))
	aC = bt + 8
	aD = dt
	goto aa
ab:
	if aD == 5 {
		goto ac
	}
	m.StepsLeft = b - 1
	eT = Fn4670(m, aC)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	av = eT
ad:
	*(*float64)(unsafe.Add(a, uint32(aB))) = av
	if base.F64_lt(av, float64(-2.147483648e+09))|base.F64_gt(av, float64(2.147483647e+09)) == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 9223372034707292160
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.StepsLeft = b - 1
	Fn679(m, 2, 8604112, f)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	k = f
	goto b
ac:
	eS = *(*float64)(unsafe.Add(a, uint32(aC)))
	av = eS
	goto ad
M:
	dx = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Z = Fn4501(m, dx, 8399585, 1)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto J
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if dy == 4 {
		goto ae
	}
	m.StepsLeft = b - 1
	dA = Fn4660(m, Z, 0)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bu = dA
af:
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = bu
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	aa = Fn4501(m, dC, 8398554, 1)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto I
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if dD == 4 {
		goto ag
	}
	m.StepsLeft = b - 1
	dF = Fn4660(m, aa, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bv = dF
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = bv
	dH = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ab = Fn4501(m, dH, 8518958, 5)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto H
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if dI == 4 {
		goto ai
	}
	m.StepsLeft = b - 1
	dK = Fn4660(m, ab, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bw = dK
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = bw
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ac = Fn4501(m, dM, 8421415, 6)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto G
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if dN == 4 {
		goto ak
	}
	m.StepsLeft = b - 1
	dP = Fn4660(m, ac, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bx = dP
al:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = bx
	aE = f + 92
	goto N
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	bu = dz
	goto af
ag:
	dE = *(*int32)(unsafe.Add(a, uint32(aa)))
	bv = dE
	goto ah
ai:
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	bw = dJ
	goto aj
ak:
	dO = *(*int32)(unsafe.Add(a, uint32(ac)))
	bx = dO
	goto al
O:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	fm = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fm
	g = j
	goto P
Q:
	by = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	aF = Fn7712(m, by, bz)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF == 0 {
		E = f
		a1 = n
		goto o
	}
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[122]))) = bA
	dU = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[123]))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	i = 0
	bB = 1
	L = by - bB
	N = bz - bB
	bC = 2130706432
	if base.B2i32(i != L)|base.B2i32(i != N) == i {
		goto am
	}
	if N < i {
		goto an
	}
	aG = N
ao:
	dV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bD = dV - 1
	if aG < bD {
		goto ap
	}
	bE = bD
aq:
	if i < N {
		goto ar
	}
	aH = N
as:
	bF = 0
	if bF < aH {
		goto at
	}
	bG = bF
au:
	if L < i {
		goto av
	}
	aI = L
aw:
	dW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bH = dW - 1
	if aI < bH {
		goto ax
	}
	bI = bH
ay:
	if i < L {
		goto az
	}
	aJ = L
aA:
	bJ = 0
	if bJ < aJ {
		goto aB
	}
	bK = bJ
aC:
	ae = bG
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE < ae {
		goto q
	}
	af = bK
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af <= bI {
		goto aF
	}
	ae = ae + 1
	goto aD
aG:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	if dX == 0 {
		goto aH
	}
aI:
	d = j + 32
	bL = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c5
	c6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d))) = c6
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c5
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_s(bL - d1)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_s(bL - d0)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c6
	eU = *(*float64)(unsafe.Add(a, uint32(d)+32))
	eV = *(*float64)(unsafe.Add(a, uint32(d)+40))
	cP = *(*float64)(unsafe.Add(a, uint32(r)+32))
	cQ = *(*float64)(unsafe.Add(a, uint32(r)+40))
	cR = *(*float64)(unsafe.Add(a, uint32(r)))
	cS = *(*float64)(unsafe.Add(a, uint32(r)+8))
	a2 = *(*float64)(unsafe.Add(a, uint32(d)))
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+16))
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cT = *(*float64)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	cU = *(*float64)(unsafe.Add(a, uint32(r)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(base.F64_mul(a4, cT), base.F64_mul(a5, cU))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(base.F64_mul(a2, cT), base.F64_mul(a3, cU))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(base.F64_mul(cR, a4), base.F64_mul(cS, a5))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_add(base.F64_mul(cR, a2), base.F64_mul(cS, a3))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_add(eV, base.F64_add(base.F64_mul(a4, cP), base.F64_mul(a5, cQ)))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_add(eU, base.F64_add(base.F64_mul(a2, cP), base.F64_mul(a3, cQ)))
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	d2 = m.G0
	c = d2 - 128
	m.G0 = c
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(c+48))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d6
	ag = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ai < ah {
		goto aJ
	}
	bM = ai
aK:
	if ag < ah {
		goto aL
	}
	aj = bM
aM:
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if am < al {
		goto aN
	}
	bN = am
aO:
	if ak < al {
		goto aP
	}
	an = bN
aQ:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = al + d7 - 1
	if am < aK {
		goto aR
	}
	bO = am
aS:
	if ak < aK {
		goto aT
	}
	bP = bO
aU:
	bQ = 1
	bR = bP - an + bQ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bR
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = ah + d8 - bQ
	if ai < aL {
		goto aV
	}
	bS = ai
aW:
	if ag < aL {
		goto aX
	}
	bT = bS
aY:
	bU = bT - aj + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bU
	bV = 0
	if base.B2i32(bV < aj)|base.B2i32(bV < an) != 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bU < d9 {
		goto r
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ea <= bR {
		b7 = 1
		goto aZ
	}
r:
	eb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c+124))) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(c+120))) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c+116))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = ee
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bW = 1
	bX = aM + ef - bW
	eg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bY = aN + eg - bW
	bZ = 0
	if bZ < bY {
		goto a0
	}
	aO = bZ
a1:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = eh - 1
	if aO < ao {
		goto a2
	}
	b0 = ao
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))) = b0
	b1 = 0
	if b1 < bX {
		goto a4
	}
	aP = b1
a5:
	ei = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = ei - 1
	if aP < ap {
		goto a6
	}
	b2 = ap
a7:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = b2
	b3 = 0
	if b3 < aN {
		goto a8
	}
	aQ = b3
a9:
	if aQ < ao {
		goto ba
	}
	b4 = ao
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = b4
	b5 = 0
	if b5 < aM {
		goto bc
	}
	aR = b5
bd:
	if aR < ap {
		goto be
	}
	b6 = ap
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))) = b6
	b7 = 0
aZ:
	m.StepsLeft = b - 1
	ej = Fn7947(m, g, d, c+16)
	a = m.M
	b = m.StepsLeft
	if ej == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	el = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eW = *(*float64)(unsafe.Add(a, uint32(d)))
	cV = *(*float64)(unsafe.Add(a, uint32(d)+24))
	eX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eY = *(*float64)(unsafe.Add(a, uint32(d)+16))
	cW = base.F64_sub(base.F64_mul(eW, cV), base.F64_mul(eX, eY))
	ba = base.I64_reinterpret_f64(cW) & 9223372036854775807
	c7 = 9218868437227405312
	if base.B2i32(ba == 0)|base.B2i32(ba == c7)|base.B2i32(uint64(c7) < uint64(ba)) != 0 {
		goto bg
	}
	v = c - -64
	aw = base.F64_div(float64(1), cW)
	cX = base.F64_mul(cV, aw)
	*(*float64)(unsafe.Add(a, uint32(v))) = cX
	eZ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cY = base.F64_mul(aw, base.F64_neg(eZ))
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = cY
	e0 = *(*float64)(unsafe.Add(a, uint32(d)+16))
	cZ = base.F64_mul(aw, base.F64_neg(e0))
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = cZ
	e1 = *(*float64)(unsafe.Add(a, uint32(d)))
	c0 = base.F64_mul(aw, e1)
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = c0
	e2 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	e3 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = base.F64_sub(base.F64_mul(cX, base.F64_neg(e2)), base.F64_mul(cZ, e3))
	e4 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	e5 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(v)+40)) = base.F64_sub(base.F64_mul(cY, base.F64_neg(e4)), base.F64_mul(c0, e5))
	b8 = 1
bh:
	if b8 == 0 {
		goto s
	}
	b9 = 31
	ca = aq >> (uint(b9) % 32)
	cb = ek + (aq ^ ca - ca)
	cc = ar >> (uint(b9) % 32)
	cd = ar ^ cc - cc + el
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2130706432
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	if em != 0 {
		goto bi
	}
	cm = h + 6200
	o = aq
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cb < o {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_add(base.F64_convert_i32_s(o), float64(0.5))
	if o < 0 {
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if es <= o {
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	if et != 0 {
		goto bk
	}
	ew = *(*int32)(unsafe.Add(a, uint32(h)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+o<<2)))
	cn = ex
	co = 0
bl:
	p = ar
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd < p {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(base.F64_convert_i32_s(p), float64(0.5))
	cp = c + 32
	cq = c + 48
	z = c - -64
	fe = *(*float64)(unsafe.Add(a, uint32(z)+32))
	c3 = *(*float64)(unsafe.Add(a, uint32(cq)))
	ff = *(*float64)(unsafe.Add(a, uint32(z)))
	c4 = *(*float64)(unsafe.Add(a, uint32(cq)+8))
	fg = *(*float64)(unsafe.Add(a, uint32(z)+16))
	*(*float64)(unsafe.Add(a, uint32(cp))) = base.F64_add(fe, base.F64_add(base.F64_mul(c3, ff), base.F64_mul(c4, fg)))
	fh = *(*float64)(unsafe.Add(a, uint32(z)+40))
	fi = *(*float64)(unsafe.Add(a, uint32(z)+8))
	fj = *(*float64)(unsafe.Add(a, uint32(z)+24))
	*(*float64)(unsafe.Add(a, uint32(cp)+8)) = base.F64_add(fh, base.F64_add(base.F64_mul(c3, fi), base.F64_mul(c4, fj)))
	if p < 0 {
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ey <= p {
		goto c
	}
	aT = c + 4
	fk = *(*float64)(unsafe.Add(a, uint32(c)+32))
	a8 = base.F64_add(fk, base.F64_convert_i32_s(cf))
	fl = *(*float64)(unsafe.Add(a, uint32(c)+40))
	a9 = base.F64_add(fl, base.F64_convert_i32_s(ce))
	A = 0
	R = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.F64_ge(a8, base.F64_add(base.F64_convert_i32_s(cr), float64(-2))) == A {
		B = A
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if base.F64_le(a8, base.F64_add(base.F64_convert_i32_s(cr+ez-1), float64(2))) == 0 {
		B = A
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if base.F64_ge(a9, base.F64_add(base.F64_convert_i32_s(cs), float64(-2))) == 0 {
		B = A
		goto d
	}
	eA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if base.F64_le(a9, base.F64_add(base.F64_convert_i32_s(cs+eA-1), float64(2))) == 0 {
		B = A
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aT)))
	eC = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	m.StepsLeft = b - 1
	ct = Fn7946(m, eB, a8, a9, eC, R)
	a = m.M
	b = m.StepsLeft
	cu = 2130706432
	if ct&cu == cu {
		B = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	B = 1
d:
	if B == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	eD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	if eD != 0 {
		goto bn
	}
	aU = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aU < C {
		goto bo
	}
	cv = aU
bp:
	aV = 255
	cw = S & aV
	cx = int32(uint32(S) >> 24)
	cy = int32(uint32(S)>>8) & aV
	cz = int32(uint32(S)>>16) & aV
	as = aU
	D = cm
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != cv {
		goto br
	}
	if C == 256 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C + 1
	T = C << 2
	*(*int32)(unsafe.Add(a, uint32(h+1040+T))) = cy
	*(*int32)(unsafe.Add(a, uint32(T+(h+16)))) = cz
	*(*int32)(unsafe.Add(a, uint32(T+(h+2064)))) = cw
	*(*int32)(unsafe.Add(a, uint32(T+cm))) = cx
	*(*int32)(unsafe.Add(a, uint32(T+(h+3088)))) = 0
	aW = C
bs:
	if aW < 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(p+cn))) = uint8(aW)
g:
	p = p + 1
	goto bm
q:
	goto aG
am:
	m.StepsLeft = b - 1
	Fn7725(m, ad, i, i, bC)
	a = m.M
	b = m.StepsLeft
	goto q
an:
	aG = i
	goto ao
ap:
	bE = aG
	goto aq
ar:
	aH = i
	goto as
at:
	bG = aH
	goto au
av:
	aI = i
	goto aw
ax:
	bI = aI
	goto ay
az:
	aJ = i
	goto aA
aB:
	bK = aJ
	goto aC
aF:
	m.StepsLeft = b - 1
	Fn7725(m, ad, af, ae, bC)
	a = m.M
	b = m.StepsLeft
	af = af + 1
	goto aE
aH:
	m.StepsLeft = b - 1
	dY = Fn7757(m, e)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aI
aJ:
	bM = ah
	goto aK
aL:
	aj = ag
	goto aM
aN:
	bN = al
	goto aO
aP:
	an = ak
	goto aQ
aR:
	bO = aK
	goto aS
aT:
	bP = ak
	goto aU
aV:
	bS = aL
	goto aW
aX:
	bT = ag
	goto aY
a0:
	aO = bY
	goto a1
a2:
	b0 = aO
	goto a3
a4:
	aP = bX
	goto a5
a6:
	b2 = aP
	goto a7
a8:
	aQ = aN
	goto a9
ba:
	b4 = aQ
	goto bb
bc:
	aR = aM
	goto bd
be:
	b6 = aR
	goto bf
u:
	if b7 == 0 {
		goto bt
	}
bu:
	m.G0 = c + 128
	if cA != 0 {
		E = f
		a1 = bA
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn7713(m, eK)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto R
s:
	cA = 0
	goto u
bg:
	b8 = 0
	goto bh
t:
	cA = 1
	goto u
bi:
	O = aq
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cb < O {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_add(base.F64_convert_i32_s(O), float64(0.5))
	P = ar
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(P <= cd) {
		O = O + 1
		goto bv
	}
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(base.F64_convert_i32_s(P), float64(0.5))
	cg = c + 32
	ch = c + 48
	w = c - -64
	e6 = *(*float64)(unsafe.Add(a, uint32(w)+32))
	c1 = *(*float64)(unsafe.Add(a, uint32(ch)))
	e7 = *(*float64)(unsafe.Add(a, uint32(w)))
	c2 = *(*float64)(unsafe.Add(a, uint32(ch)+8))
	e8 = *(*float64)(unsafe.Add(a, uint32(w)+16))
	*(*float64)(unsafe.Add(a, uint32(cg))) = base.F64_add(e6, base.F64_add(base.F64_mul(c1, e7), base.F64_mul(c2, e8)))
	e9 = *(*float64)(unsafe.Add(a, uint32(w)+40))
	fa = *(*float64)(unsafe.Add(a, uint32(w)+8))
	fb = *(*float64)(unsafe.Add(a, uint32(w)+24))
	*(*float64)(unsafe.Add(a, uint32(cg)+8)) = base.F64_add(e9, base.F64_add(base.F64_mul(c1, fa), base.F64_mul(c2, fb)))
	aS = c + 4
	fc = *(*float64)(unsafe.Add(a, uint32(c)+32))
	a6 = base.F64_add(fc, base.F64_convert_i32_s(cf))
	fd = *(*float64)(unsafe.Add(a, uint32(c)+40))
	a7 = base.F64_add(fd, base.F64_convert_i32_s(ce))
	x = 0
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.F64_ge(a6, base.F64_add(base.F64_convert_i32_s(ci), float64(-2))) == x {
		y = x
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if base.F64_le(a6, base.F64_add(base.F64_convert_i32_s(ci+en-1), float64(2))) == 0 {
		y = x
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if base.F64_ge(a7, base.F64_add(base.F64_convert_i32_s(cj), float64(-2))) == 0 {
		y = x
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if base.F64_le(a7, base.F64_add(base.F64_convert_i32_s(cj+eo-1), float64(2))) == 0 {
		y = x
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	eq = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	m.StepsLeft = b - 1
	ck = Fn7946(m, ep, a6, a7, eq, Q)
	a = m.M
	b = m.StepsLeft
	cl = 2130706432
	if ck&cl == cl {
		y = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	y = 1
e:
	if y != 0 {
		goto bx
	}
by:
	P = P + 1
	goto bw
bx:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn7725(m, h, P, O, er)
	a = m.M
	b = m.StepsLeft
	goto by
c:
	o = o + 1
	goto bj
bk:
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+o<<2)))
	cn = 0
	co = ev
	goto bl
bn:
	*(*int32)(unsafe.Add(a, uint32(co+p<<2))) = S
	goto g
bo:
	cv = C
	goto bp
br:
	eE = *(*int32)(unsafe.Add(a, uint32(D-6184)))
	if eE != cz {
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D-5160)))
	if eF != cy {
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D-4136)))
	if eG != cw {
		goto l
	}
	eH = *(*int32)(unsafe.Add(a, uint32(D)))
	if eH == cx {
		aW = as
		goto bs
	}
l:
	as = as + 1
	D = D + 4
	goto bq
bt:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	cF = 0
	if cF < cE {
		goto bz
	}
	aX = cF
bA:
	eI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = eI - 1
	if aX < at {
		goto bB
	}
	cG = at
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))) = cG
	cH = 0
	if cH < cD {
		goto bD
	}
	aY = cH
bE:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = eJ - 1
	if aY < au {
		goto bF
	}
	cI = au
bG:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = cI
	cJ = 0
	if cJ < cC {
		goto bH
	}
	aZ = cJ
bI:
	if aZ < at {
		goto bJ
	}
	cK = at
bK:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = cK
	cL = 0
	if cL < cB {
		goto bL
	}
	a0 = cL
bM:
	if a0 < au {
		goto bN
	}
	cM = au
bO:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))) = cM
	goto bu
bz:
	aX = cE
	goto bA
bB:
	cG = aX
	goto bC
bD:
	aY = cD
	goto bE
bF:
	cI = aY
	goto bG
bH:
	aZ = cC
	goto bI
bJ:
	cK = aZ
	goto bK
bL:
	a0 = cB
	goto bM
bN:
	cM = a0
	goto bO
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	k = E
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	k = E
	goto b
}
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bk, c, bl, bm, bn, bo, x, y, at, U, V, W, X, g, f int32
	var z, d, j, h, k, au, bp, bq, br, av, aw, bs, bt, A, s, Y int32
	var t, bu, ax, bv, bw, ay, az, bx, by, aA, aB, B, Z, bz, i, bA int32
	var bB, bC, bD, aC, aD, bE, bF, aa, ab, bG, C, D, bH, bI, ac, bJ int32
	var E, o, aE, bK, bL, aF, aG, aH, p, F, aI, aJ, bM, aK, aL, aM int32
	var aN, bN, bO, ad, aO, aP, e, G, bP, bQ, bR, bS, bT, bU, bV, aQ int32
	var bW, bX, ae, af, aR, aS, bY, bZ, b0, u, aT, ag, l, H, aU, ah int32
	var b1, q, ai, n, aj, aV, aW, ak, aX, aY, al, aZ, a0, b2, b3, b4 int32
	var b5, a1, a2, a3, b6, a4, a5, a6, a7, am, an, a8, a9, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, ba, ao, bb, cg, ch, ap, aq, bc, bd, ci int32
	var ar, v, cj, ck, be, w, as, bf, bg, cl, cm, bh, bi, cn, bj, I int32
	var J, K, L, N, O, co, cp, cq, cr, cs, ct, cu, P, Q, R, S int32
	var T int32
	r = 0
	bk = m.G0
	c = bk - 16
	m.G0 = c
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm
	m.StepsLeft = b - 1
	bn = Fn8421(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto b
	}
	x = l2 + 4
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y != 0 {
		goto s
	}
	U = r
	V = r
	W = r
	X = 0
k:
	g = l0
	f = l1
	z = X
	d = U
	j = V
	h = y
	k = W
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch z {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	u = int32(uint32(h) >> 24)
	aT = j
	ag = h
	l = k
	H = int32(uint32(h)>>16) & 255
v:
	aU = u * 12
	ah = l + H
	b1 = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[130])))
	q = 0
	ai = aU + 11317680 + H<<1
	n = aT
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = q + H
	if aj <= b1 {
		goto x
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+uint32(_consts[131]))))
	ao = base.I32_div_u_s(ba, int32(94))
	bb = l - q
	m.StepsLeft = b - 1
	cg = Fn8421(m, l2, c+12, c+8, bb+2)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = ba - ao*94
	if uint32(aq&65535) < 63 {
		goto y
	}
	bc = 33
z:
	if ao&1 != 0 {
		goto A
	}
	bd = aq + bc + 32
B:
	*(*uint8)(unsafe.Add(a, uint32(ap)+1)) = uint8(bd)
	ci = int32(uint32(ao+32)>>1) + 113
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(ci)
	I = n
	J = bb
	K = ap + 2
	L = n
	N = ag
	O = l
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	P = I
	Q = J
	R = L
	S = N
	T = O
i:
	g = P
	f = Q
	z = 0
	j = R
	h = S
	k = T
	goto g
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
C:
	U = at
	V = l0
	W = l1
	X = 2
	goto k
D:
	U = at
	V = r
	W = r
	X = 1
	goto k
s:
	at = y & 65535
	if 16777215 < uint32(y) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto D
E:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cp
	m.StepsLeft = b - 1
	Fn8668(m, d, 4538, l2)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cs
	m.StepsLeft = b - 1
	ct = Fn8421(m, l2, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto b
	}
	P = g
	Q = f
	R = ab
	S = h
	T = aa
	goto i
l:
	if uint32(w) <= 255 {
		goto F
	}
	m.StepsLeft = b - 1
	cl = Fn8421(m, l2, c+12, c+8, as+2)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = 8
	cn = w<<(uint(bi)%32) | int32(uint32(w)>>(uint(bi)%32))
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(cn)
	bj = bh + 2
G:
	I = bf
	J = as
	K = bj
	L = j
	N = h
	O = k
	goto h
e:
	v = -88
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto I
	}
	be = Y
J:
	w = be
	as = f
	bf = g
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	goto b
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = b0
	goto j
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bZ
	goto m
u:
	if uint32(d) <= 1119 {
		goto L
	}
	if uint32(d+-8192) <= 4351 {
		goto M
	}
	if uint32(d-19968) <= 20991 {
		goto N
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[132]))
	if uint32(d) < uint32(aw) {
		A = av
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, _consts[133]))
	if uint32(bs) <= uint32(d) {
		A = av
		goto n
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32((d-aw)<<1)+uint32(_consts[134]))))
	A = bt
n:
	if 8192 <= uint32(d) {
		Y = A
		goto o
	}
	E = A
p:
	if E != 0 {
		e = E
		goto c
	}
	if d == 160 {
		e = d
		goto c
	}
	if d != 165 {
		goto O
	}
	e = 92
c:
	G = 0
	if base.B2i32(base.B2i32(e == G)&base.B2i32(d != G) == G)&base.B2i32(uint32(e) <= 32895) == G {
		goto P
	}
	if uint32(e) <= 255 {
		goto Q
	}
	m.StepsLeft = b - 1
	bW = Fn8421(m, l2, c+12, c+8, f+2)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = e & 255
	if e&256 != 0 {
		goto R
	}
	aR = af + 126
S:
	*(*uint8)(unsafe.Add(a, uint32(ae)+1)) = uint8(aR)
	if uint32(e) < 24320 {
		goto T
	}
	aS = 177
U:
	bY = int32(uint32(int32(uint32(e)>>8)+511)>>1) + aS
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bY)
	I = g
	J = f
	K = ae + 2
	L = j
	N = h
	O = k
	goto h
t:
	if f == 0 {
		goto K
	}
	au = 1
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	g = g + 4
	f = f - au
	z = au
	d = bp
	goto g
V:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[135]))))
	E = bJ
	goto p
L:
	if d == 92 {
		e = 128
		goto c
	}
	if d != 169 {
		goto V
	}
	e = 253
	goto c
o:
	t = -88
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto X
	}
	if 2 < uint32(d-63584) {
		E = Y
		goto p
	}
	if f == 0 {
		goto Y
	}
	aa = f - 1
	ab = g + 4
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	C = 11317684
	D = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 12 {
		goto E
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(C-2))))
	if d != bH {
		goto q
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bG != bI {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		u = D
		aT = ab
		ag = ac
		l = aa
		H = 3
		goto v
	}
	z = 2
	j = ab
	h = ac
	k = aa
	goto g
f:
	Y = s & 65535
	goto o
aa:
	s = 11293
	goto f
M:
	if d == 8482 {
		s = 254
		goto f
	}
	if d == 8470 {
		goto aa
	}
	if d == 8212 {
		s = 8509
		goto f
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[136]))))
	s = bq
	goto f
N:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[137]))))
	s = br
	goto f
X:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[138]))))
	if bu != d {
		t = t + 2
		goto W
	}
	if f == 0 {
		goto ab
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	switch aB - 63610 {
	case 0:
		goto ac
	case 1, 2, 3:
		goto e
	case 4:
		goto ad
	case 5:
		goto ae
	default:
	}
	if aB != 8413 {
		goto e
	}
	if d == 22823 {
		i = 37
		goto d
	}
	if d == 23567 {
		goto af
	}
	if d != 25511 {
		goto e
	}
	i = 39
d:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[139]))))
	w = bA
	as = f - 1
	bf = g + 4
	goto l
ab:
	if l3 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = by
ah:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aA
	goto m
ag:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[140]))))
	m.StepsLeft = b - 1
	bv = Fn8421(m, l2, c+12, c+8, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = 8
	bx = ax<<(uint(az)%32) | int32(uint32(ax&65280)>>(uint(az)%32))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(bx)
	aA = ay + 2
	goto ah
ai:
	i = d - 8638
	goto d
ad:
	B = 0
	Z = 11318864
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 34 {
		goto e
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if d == bz {
		i = B
		goto d
	}
	B = B + 1
	Z = Z + 2
	goto aj
ak:
	i = 35
	goto d
af:
	i = 38
	goto d
ac:
	if uint32(d-8678) < 4 {
		goto ai
	}
	goto e
ae:
	if d == 8230 {
		i = 34
		goto d
	}
	if d == 65351 {
		goto ak
	}
	if d != 65357 {
		goto e
	}
	i = 36
	goto d
Y:
	if l3 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	aC = c + 8
	aD = c + 12
am:
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	ar = bF
	goto j
al:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bC
	m.StepsLeft = b - 1
	Fn8668(m, d, 4538, l2)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aC = x
	aD = l2
	goto am
q:
	C = C + 12
	D = D + 1
	goto Z
an:
	o = -54
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto ap
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[141]))))
	if uint32(aE) <= uint32(d) {
		goto aq
	}
ar:
	o = o + 6
	goto ao
as:
	e = 8512
	goto c
O:
	if d == 65340 {
		goto as
	}
	goto an
ap:
	p = -20
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto au
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[142]))))
	if uint32(d) < uint32(aN) {
		goto r
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[143]))))
	if uint32(bN) < uint32(d) {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(bO+(d-aN)<<1))))
	if ad != 0 {
		goto av
	}
r:
	p = p + 4
	goto at
aw:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[145]))))
	aF = bL + (d - aE)
	aG = 94
	aH = base.I32_div_u_s(aF, aG)
	e = aH<<8 | (aF - aH*aG) + 8481
	goto c
aq:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[146]))))
	if uint32(d) <= uint32(bK) {
		goto aw
	}
	goto ar
av:
	aO = 94
	aP = base.I32_div_u_s(ad, aO)
	e = aP<<8 + (ad-aP*aO+33)&65535 + 8448
	goto c
au:
	F = -100
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 0
	aJ = F + 4
	if aJ == aI {
		e = aI
		goto c
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[147]))))
	if d != bM {
		F = aJ
		goto ax
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[148]))))
	aL = 94
	aM = base.I32_div_u_s(aK, aL)
	e = aM<<8 + (aK-aM*aL+33)&65535 + 8448
	goto c
P:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bQ
	m.StepsLeft = b - 1
	Fn8668(m, d, 4538, l2)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bT
	m.StepsLeft = b - 1
	bU = Fn8421(m, l2, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		P = g
		Q = f
		R = j
		S = h
		T = k
		goto i
	}
	goto b
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(e)
	I = g
	J = f
	K = aQ + 1
	L = j
	N = h
	O = k
	goto h
R:
	aR = af - base.B2i32(uint32(af) < 96) + 32
	goto S
T:
	aS = 113
	goto U
x:
	if q == l {
		goto ay
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if a3 != b6 {
		goto az
	}
	q = q + 1
	ai = ai + 2
	n = n + 4
	goto w
ay:
	if l3 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = u<<24 | ah<<16 | d
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = b4
	a2 = b5
aB:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2
	ar = a1
	goto j
aA:
	aV = 1
	if uint32(ah) <= uint32(aV) {
		goto aC
	}
	aW = ah
aD:
	ak = aW - 1
	aX = c + 8
	aY = c + 12
	al = u*12 + 11317682
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ak == 0 {
		a1 = aZ
		a2 = a0
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	m.StepsLeft = b - 1
	Fn8668(m, b2, 4538, l2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ak = ak - 1
	aX = x
	aY = l2
	al = al + 2
	goto aE
aC:
	aW = aV
	goto aD
az:
	a4 = 1
	if uint32(aj) <= uint32(a4) {
		goto aF
	}
	a5 = aj
aG:
	a6 = q ^ -1 + l
	a7 = 12
	am = u*a7 + 11317682
	an = a5 - 1
	a8 = c + 8
	a9 = c + a7
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b8
	if an == 0 {
		goto aI
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	m.StepsLeft = b - 1
	Fn8668(m, ce, 4538, l2)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	am = am + 2
	an = an - 1
	a8 = x
	a9 = l2
	goto aH
aF:
	a5 = a4
	goto aG
aI:
	m.StepsLeft = b - 1
	Fn8668(m, a3, 4538, l2)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cb
	m.StepsLeft = b - 1
	cc = Fn8421(m, l2, c+12, c+8, a6)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		P = n + 4
		Q = a6
		R = n
		S = ag
		T = l
		goto i
	}
	goto b
y:
	bc = 32
	goto z
A:
	bd = aq - 97
	goto B
aJ:
	v = v + 2
	goto H
I:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[138]))))
	if d != cj {
		goto aJ
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[140]))))
	be = ck
	goto J
F:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(w)
	bj = bg + 1
	goto G
}
func Fn8744(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bJ, f, S, bK, T, bL, bM, ap, aq, bN, U, bO, V, bP, bQ int32
	var ar, bR, bS, W, X, bT, bU, as, at, au, bV, bW, x, av, Y, aw int32
	var ax, ay, bX, y, z, A, B, bY, bZ, C, D, E, b0, l, n, Z int32
	var az, aA, aa, h, ab, aB, aC, ac, g, aD, b1, aE, aF, b2, b3, aG int32
	var b4, aH, aI, ad, aJ, ae, aK, o, F, b5, aL, b6, b7, b8, b9, L int32
	var ca, aM, af, aN, r, ag, cb, aO, aP, aQ, aR, p, aS, s, aT, cc int32
	var aU, aV, aW, ah, t, G, cd, aX, ce, cf, cg, ch, N, ci, aY, aZ int32
	var cj, c, q, a0, a1, H, e, ck, cl, d, cm, a2, a3, ai, cn, co int32
	var a4, a5, O, a6, i, aj, ak, cp, cq, cr, cs, al, ct, cu, cv, cw int32
	var j, cx, cy, cz, am, a7, u, a8, a9, I, cA, cB, cC, cD, cE, cF int32
	var cG, ba, cH, bb, cI, cJ, cK, bc, an, cL, cM, cN, cO, cP, cQ, cR int32
	var bd, cS, be, cT, cU, cV, bf, cW, bg, cX, cY, cZ, bh, bi, c0, bj int32
	var c1, c2, c3, bk, c4, bl, c5, c6, c7, bm, P, Q, R, c8, c9, da int32
	var db, dc, dd, bn, de, df, dg, dh, di, dj, dk, dl, bo, dm, bp, dn int32
	var do, bq, dp, br, dq, bs, dr, ds, dt, bt, du, bu, dv, dw, dx, bv int32
	var bw, dy, bx, dz, by, dA, bz, dB, dC, dD, ao, bA, dE, bB, bC, dF int32
	var dG, dH, dI, dJ, dK, bD, dL, bE, dM, J, dN, dO, dP, dQ, dR, bF int32
	var dS, v, dT, K, w, dU, dV, bG, dW, bH, bI, dX, dY int32
	_, _, _, _ = cP, dj, dJ, dO
	k = 0
	bJ = m.G0
	f = bJ - 32
	m.G0 = f
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(S-5) <= 4294967292 {
		goto o
	}
	T = l0 + 48
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bL == 6 {
		goto p
	}
	ap = 1
	m.StepsLeft = b - 1
	aq = Fn689(m, T, ap)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aq != 0 {
		U = aq
		goto h
	}
	y = 4
	z = ap
	A = T
	B = 9
d:
	m.StepsLeft = b - 1
	Fn672(m, B, z, 0, y, A)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	E = Fn8721(m, D, 4)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	l = U + 16
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if C != 0 {
		goto q
	}
r:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if Z < 0 {
		goto s
	}
	h = Z
t:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ab < 0 {
		goto u
	}
	g = ab
v:
	if g != 0 {
		goto w
	}
	aD = 0
x:
	if aD == 0 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)+44))
	if aE != 0 {
		goto z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aH = b4 & 7
	if aH != 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if af != 0 {
		goto B
	}
	aZ = 0
	cj = m.G0
	c = cj - 272
	m.G0 = c
	q = f + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 11569280
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	H = c + 256
	m.StepsLeft = b - 1
	e = Fn8659(m, 10885016, a1, 4699, H)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if e == 0 {
		v = aZ
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	d = Fn8659(m, cl, 10885016, 4697, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if d != 0 {
		goto C
	}
	bF = aZ
D:
	m.StepsLeft = b - 1
	Fn8660(m, e)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	v = bF
i:
	m.G0 = c + 272
	if v == 0 {
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	w = Fn4992(m, K, 1, 24)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if w == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	bG = w + 16
	if K != 0 {
		goto F
	}
G:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(K+bG))) = uint8(dW)
	bH = w
	bI = 262
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH
	dX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	Fn4930(m, dX)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto b
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	C = x
	D = bZ
	goto c
o:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK == 0 {
		y = k
		z = k
		A = k
		B = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	bO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bO
	V = l0 - -64
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bP == 4 {
		goto J
	}
	ar = 2
	m.StepsLeft = b - 1
	bR = Fn696(m, V, f+28, ar)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto j
	}
	y = k
	z = ar
	A = V
	B = 9
	goto d
p:
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bM
	goto h
j:
	if S == 2 {
		goto K
	}
	W = l0 + 80
	X = 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch bT - X {
	case 0:
		as = X
		at = k
		goto k
	default:
	case 3:
		goto L
	}
	au = 3
	m.StepsLeft = b - 1
	bV = Fn696(m, W, f+24, au)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		y = X
		z = au
		A = W
		B = 9
		goto d
	}
	x = 0
M:
	av = 0
	if S != 4 {
		C = x
		D = av
		goto c
	}
	Y = l0 + 96
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aw == 6 {
		goto I
	}
	if aw == 1 {
		C = x
		D = av
		goto c
	}
	ax = 4
	m.StepsLeft = b - 1
	ay = Fn689(m, Y, ax)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if ay != 0 {
		C = x
		D = ay
		goto c
	}
	y = 5
	z = ax
	A = Y
	B = 9
	goto d
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bQ
	goto j
K:
	C = 1
	D = k
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = at
	x = as
	goto M
L:
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	as = 0
	at = bU
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	goto r
s:
	az = Z + n
	aA = 0
	if aA < az {
		goto N
	}
	aa = aA
O:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aa
	h = aa
	goto t
N:
	aa = az
	goto O
u:
	aB = n + ab - h
	aC = 0
	if aC < aB {
		goto P
	}
	ac = aC
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ac
	g = ac
	goto v
P:
	ac = aB
	goto Q
w:
	aD = base.B2i32(uint32(h) <= uint32(n))
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	b1 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b1
	goto b
z:
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, h, g, n+l)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if b3&64 != 0 {
		goto R
	}
	aG = 262
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	goto b
R:
	aG = 6
	goto S
A:
	aI = 0 - aH
	ad = h & aI
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ad
	aJ = ad + l
	ae = n - ad
	if uint32(ae) < uint32(g) {
		goto T
	}
	aK = g
U:
	o = aK & aI
	if 2 <= uint32(o) {
		goto V
	}
	if o == 0 {
		goto W
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8<<2)+uint32(_consts[149])))
	L = b9
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	ca = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ca&64 != 0 {
		goto X
	}
	aM = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ae
	aK = ae
	goto U
V:
	m.StepsLeft = b - 1
	F = Fn4981(m, o, 1, 24)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	aL = F + 16
	if o != 0 {
		goto Z
	}
aa:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+o))) = uint8(b6)
	L = F
	goto l
Z:
	base.MemoryCopy(m, aL, aJ, o)
	goto aa
W:
	b7 = *(*int32)(unsafe.Add(a, _consts[18]))
	L = b7
	goto l
X:
	aM = 6
	goto Y
B:
	aN = h + l
	r = l
	ag = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) < uint32(aN) {
		goto ac
	}
	aP = n + l
	aQ = 0
	if uint32(aN) < uint32(r) {
		goto ad
	}
	aR = aQ
ae:
	p = r + aR
	if uint32(g) < uint32(aP-p) {
		goto af
	}
	ah = aP
ag:
	t = ah - p
	if 2 <= uint32(t) {
		goto ah
	}
	if ah == p {
		goto ai
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ch = *(*int32)(unsafe.Add(a, uint32(cg<<2)+uint32(_consts[149])))
	N = ch
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	ci = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ci&64 != 0 {
		goto aj
	}
	aY = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY
	goto b
ac:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(af+cb))))
	r = r + aO
	ag = aO
	goto ab
ad:
	aR = aQ - ag
	goto ae
af:
	aS = p + g
	s = p
	aT = ag
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) < uint32(aS) {
		goto am
	}
	aV = 0
	if uint32(aS) < uint32(s) {
		goto an
	}
	aW = aV
ao:
	ah = s + aW
	goto ag
am:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(af+cc))))
	s = s + aU
	aT = aU
	goto al
an:
	aW = aV - aT
	goto ao
ah:
	m.StepsLeft = b - 1
	G = Fn4981(m, t, 1, 24)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	aX = G + 16
	if t != 0 {
		goto ap
	}
aq:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(t+aX))) = uint8(ce)
	N = G
	goto m
ap:
	base.MemoryCopy(m, aX, p, t)
	goto aq
ai:
	cf = *(*int32)(unsafe.Add(a, _consts[18]))
	N = cf
	goto m
aj:
	aY = 6
	goto ak
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(a2) < uint32(g) {
		goto ar
	}
	a3 = g
as:
	ai = a3 + 8
	if ai != 0 {
		goto at
	}
	a4 = k
au:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 64
	O = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(h) < uint32(a0) {
		goto av
	}
	a6 = a0
aw:
	i = O
	aj = O
	ak = a5 - O
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(O+a6) {
		goto ay
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = c + 60
	m.StepsLeft = b - 1
	Fn8661(m, e, j)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8661(m, d, c)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	cz = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cz
	am = cv + cw
	a7 = am - aj
	if uint32(g) < uint32(a7) {
		goto az
	}
	u = a7
aA:
	if 20 <= uint32(u) {
		goto aB
	}
	bm = 128
	base.MemoryCopy(m, c+bm, c, bm)
	P = i
g:
	Q = c + 188
	R = P
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) <= uint32(R) {
		goto n
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c8, d)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if 0 <= da {
		goto aD
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if bw != 0 {
		goto aE
	}
aF:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if bx == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32))(m, c+128)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn8660(m, d)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8660(m, e)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ao = c + 256
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bA != 0 {
		goto aG
	}
aH:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
	v = bB
	goto i
ar:
	a3 = a2
	goto as
at:
	m.StepsLeft = b - 1
	cn = Fn4978(m, ai)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a4 = cn
	goto au
av:
	a6 = h
	goto aw
n:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if bD != 0 {
		goto aI
	}
aJ:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if bE != 0 {
		goto aK
	}
aL:
	J = c + 256
	dN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dN
	m.StepsLeft = b - 1
	dO = Fn8686(m, 0, J)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	m.StepsLeft = b - 1
	Fn8660(m, d)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bF = f
	goto D
f:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bC != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	Fn8661(m, Q, e)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8661(m, c+128, d)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto n
ay:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	cr = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, cp, d)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr < 0 {
		goto e
	}
	al = 1
	i = i + al
	aj = aj + al
	ak = ak - al
	goto ax
aO:
	by = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if by != 0 {
		goto aP
	}
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto e
az:
	u = g
	goto aA
aB:
	a8 = ak + am
	if uint32(g) < uint32(a8) {
		goto aR
	}
	a9 = a8
aS:
	I = i
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) < uint32(i+a9-20) {
		goto aU
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if uint32(u) < uint32(cE) {
		goto aV
	}
	an = c + 188
	m.StepsLeft = b - 1
	Fn8661(m, e, an)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8661(m, d, c+128)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = I
	cN = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if uint32(u) < uint32(cR) {
		goto aW
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bi != 0 {
		goto aX
	}
aY:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj != 0 {
		goto aZ
	}
a0:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk != 0 {
		goto a1
	}
a2:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl != 0 {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	Fn8661(m, an, e)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8661(m, c+128, d)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	P = c3
	goto g
aR:
	a9 = g
	goto aS
aU:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	cC = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, cA, d)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC < 0 {
		goto aO
	}
	I = I + 1
	goto aT
aV:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba != 0 {
		goto a5
	}
a6:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if bb != 0 {
		goto a7
	}
a8:
	m.StepsLeft = b - 1
	Fn8661(m, j, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8661(m, c, d)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bc = 128
	base.MemoryCopy(m, c+bc, c, bc)
	P = cG
	goto g
a5:
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto a8
aW:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if bd != 0 {
		goto a9
	}
ba:
	be = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if be != 0 {
		goto bb
	}
bc:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf != 0 {
		goto bd
	}
be:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg != 0 {
		goto bf
	}
bg:
	m.StepsLeft = b - 1
	Fn8661(m, j, e)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8661(m, c, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bh = 128
	base.MemoryCopy(m, c+bh, c, bh)
	P = cV
	goto g
a9:
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, an)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32))(m, c+128)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto be
bf:
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto bg
aX:
	m.StepsLeft = b - 1
	m.T0[bi].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto a4
aD:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if uint32(u) < uint32(dc) {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn8661(m, e, j)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8661(m, d, c)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = R + 1
	dh = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	dj = m.T0[di].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if uint32(u) < uint32(dl) {
		goto bi
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if br != 0 {
		goto bj
	}
bk:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if bs != 0 {
		goto bl
	}
bm:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if bt != 0 {
		goto bn
	}
bo:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu != 0 {
		goto bp
	}
bq:
	m.StepsLeft = b - 1
	Fn8661(m, j, e)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8661(m, c, d)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bv = 128
	base.MemoryCopy(m, c+bv, c, bv)
	R = dt
	goto aC
bh:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = dd
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto f
bi:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bo != 0 {
		goto br
	}
bs:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp != 0 {
		goto bt
	}
bu:
	do = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = do
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[bq].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto f
br:
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto bu
bj:
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32))(m, c+128)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	m.T0[bt].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	m.T0[bu].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto bq
aE:
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto aF
aP:
	m.StepsLeft = b - 1
	m.T0[by].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto aQ
aG:
	m.StepsLeft = b - 1
	Fn4930(m, bA)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto aH
aM:
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aN
aI:
	m.StepsLeft = b - 1
	m.T0[bD].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32))(m, c+128)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aL
E:
	dV = *(*int32)(unsafe.Add(a, _consts[18]))
	bH = dV
	bI = 6
	goto H
F:
	base.MemoryCopy(m, bG, dT, K)
	goto G
}
func Fn9446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bK, c, G, bL, T, U, bM, bN, h, bO, bP, j, bQ, e, bR, bS int32
	var bT, bU, bV, bW, bX, bY, ap, bZ, b0, b1, b2, b3, b4, aq, ar, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, as, at, au, cd, ce, av, cf, aw, cg int32
	var ch, v, ci, cj, ax, H, w, ck, ay, az, V, W, aA, aB, cl, cm int32
	var aC, I, aD, J, aE, cn, x, co, cp, cq, cr, aF, cs, K, ct, cu int32
	var aG, y, aH, cv, cw, X, Y, aI, cx, cy, cz, aJ, cA, cB, aK, cC int32
	var cD, cE, cF, L, cG, r, cH, cI, cJ, aL, cK, Z, cL, cM, cN, aM int32
	var cO, f, aN, aO, cP, cQ, cR, aa, cS, cT, aP, cU, ab, cV, cW, cX int32
	var aQ, cY, cZ, c0, c1, c2, aR, aS, c3, c4, aT, aU, c5, c6, c7, c8 int32
	var c9, da, db, dc, aV, aW, aX, dd, de, aY, df, aZ, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, l, dt, a0, du, dv, dw, k int32
	var n, ac, a1, i, dx, dy, a2, dz, dA, dB, s, a3, a4, ad, N, ae int32
	var af, a5, a6, ag, a7, a8, a9, ba, bb, bc, dC, bd, O, dD, be, bf int32
	var bg, ah, ai, bh, bi, dE, dF, dG, dH, z, A, t, aj, ak, dI, dJ int32
	var dK, dL, dM, dN, bj, dO, dP, dQ, dR, dS, dT, bk, dU, bl, bm, dV int32
	var o, p, q, u, P, Q, R, dW, bn, bo, bp, dX, bq, B, dY, dZ int32
	var C, d0, d1, br, d2, al, d3, d4, d5, d6, d7, bs, bt, d8, S, d9 int32
	var ea, bu, D, bv, eb, ec, am, an, bw, ed, ee, ef, bx, by, bz, bA int32
	var eg, eh, E, ei, bB, g, ej, ek, bC, el, em, en, eo, ep, eq, F int32
	var er, es, bD, et, eu, ev, ew, ao, ex, ey, ez, eA, eB, bE, bF, eC int32
	var eD, eE, bG, eF, eG, eH, eI, eJ, eK, eL, eM, bH, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, bI, eX, eY, d int32
	var eZ, e0, bJ, e1, e2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bU, b2, cb, cq, ct, cC, c1, db, dk, dr, du, dz, dG, dM, dR, d3
	_, _, _, _, _, _, _ = d9, ei, em, ev, ez, eH, eO
	bK = m.G0
	c = bK - 352
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G != 0 {
		goto x
	}
	T = 0
y:
	U = 0
	bM = base.B2i32(T == U)
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = U
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	m.StepsLeft = b - 1
	j = m.T0[bP].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = 2
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	if bR != 0 {
		d = e
		goto b
	}
	if j == 0 {
		goto z
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch bW - 6 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 3:
		goto C
	}
D:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cZ
	c0 = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	c1 = Fn527(m, c0, 0, 8688692, c+16)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 352
	m.StepsLeft = b
	return d
x:
	bL = *(*int32)(unsafe.Add(a, uint32(G)+12))
	T = bL
	goto y
a:
	m.StepsLeft = b
	return 0
z:
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	bT = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	bU = Fn527(m, bT, 0, 8536345, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d = e
	goto b
l:
	R = 0
	if P == R {
		B = R
		goto c
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bn = base.B2i32(dW == 47)
	bo = P - bn
	if uint32(bo) < 5 {
		B = R
		goto c
	}
	bp = q + bn
	m.StepsLeft = b - 1
	dX = Fn10583(m, bp, 8476369, 5)
	a = m.M
	b = m.StepsLeft
	if dX != 0 {
		B = R
		goto c
	}
	if bo == 5 {
		B = 1
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+5)))
	B = base.B2i32(bq == 47) | base.B2i32(bq == 92)
c:
	if B != 0 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if d7 != 8 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if d8 != 2 {
		goto m
	}
	S = 0
	m.StepsLeft = b - 1
	d9 = Fn114(m, bs, bt, S, 8551723, 8, c+336, S, S, S)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	if bu == 10 {
		goto F
	}
	bx = bu
G:
	if bx&255 != 4 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if 0 <= by {
		bB = by
		goto n
	}
	bz = 8420620
I:
	m.StepsLeft = b - 1
	bA = Fn4987(m, bz)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = bA
	bC = bA
J:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bC
	el = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	em = Fn527(m, el, 0, 8459134, c - -64)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+332))
	m.StepsLeft = b - 1
	Fn4930(m, eo)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if p != 0 {
		goto K
	}
L:
	F = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if F == 0 {
		goto f
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if er&64 != 0 {
		goto f
	}
	es = *(*int32)(unsafe.Add(a, uint32(F)))
	bD = es - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, F)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
f:
	if o != 0 {
		goto M
	}
N:
	if Q == 0 {
		d = e
		goto b
	}
	m.StepsLeft = b - 1
	ev = Fn3120(m, u, 3)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	d = e
	goto b
o:
	m.StepsLeft = b - 1
	Fn4930(m, bl)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	d = bm
	goto b
p:
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bl = i
	bm = bk
	goto o
g:
	m.StepsLeft = b - 1
	dI = Fn1424(m, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bj = Fn3160(m, t, 8608286, 16, c+328, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if bj != 0 {
		o = z
		p = A
		q = aj
		u = bj
		P = ak
		Q = 1
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dP
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	dQ = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	dR = Fn527(m, dQ, 0, 8714412, c+48)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
P:
	if A != 0 {
		goto Q
	}
R:
	if z == 0 {
		d = e
		goto b
	}
	bl = z
	bm = e
	goto o
q:
	if G != 0 {
		goto S
	}
	a1 = 0
T:
	m.StepsLeft = b - 1
	i = Fn1421(m, a1, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if i == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	s = Fn10596(m, i)
	a = m.M
	b = m.StepsLeft
	if uint32(ac) < uint32(s) {
		goto h
	}
	if s == 0 {
		goto V
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if a3 == 0 {
		goto W
	}
	a4 = 1
	ad = n + a4
	N = i
	ae = s - a4
	af = a3
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(ae == a5)|(base.B2i32(af != a6)|base.B2i32(a6 == a5)) != 0 {
		a9 = N
		ba = af
		goto Y
	}
	ag = 1
	a7 = N + ag
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a8 != 0 {
		ad = ad + ag
		N = a7
		ae = ae - ag
		af = a8
		goto X
	}
	a9 = a7
	ba = 0
Y:
	bb = a9
	bc = ba
Z:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bd = bc - dC
aa:
	if bd != 0 {
		goto h
	}
	O = n + s
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(i+s-1))))
	be = 47
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(O-base.B2i32(dD == be)))))
	if bf != 0 {
		goto ab
	}
	bg = 0
ac:
	if bg != 0 {
		goto h
	}
	ah = ac - s
	if ah == 0 {
		goto ad
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(bh != 92)&base.B2i32(bh != 47) != 0 {
		z = i
		A = k
		t = n
		aj = O
		ak = ah
		goto g
	}
	bi = 1
	z = i
	A = k
	t = n
	aj = O + bi
	ak = ah - bi
	goto g
ae:
	m.StepsLeft = b - 1
	dw = Fn10596(m, l)
	a = m.M
	b = m.StepsLeft
	k = l
	n = l
	ac = dw
	goto q
i:
	dt = *(*int32)(unsafe.Add(a, _consts[150]))
	a0 = 0
	m.StepsLeft = b - 1
	du = Fn527(m, dt, a0, 8519231, a0)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	d = e
	goto b
d:
	if l != 0 {
		goto ae
	}
	goto i
af:
	dp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dp
	dq = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	dr = Fn527(m, dq, 0, 8691576, c+32)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	d = e
	goto b
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.StepsLeft = b - 1
	dn = Fn1421(m, dm+16, 0)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	l = dn
	goto d
ah:
	di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = di
	dj = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	dk = Fn527(m, dj, 0, 8691576, c+144)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	d = e
	goto b
A:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = aR + 16
	if bM == 0 {
		goto ai
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if aT == 0 {
		goto af
	}
	aU = c + 184
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32, int32))(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if c6 != 0 {
		d = e
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	if c7 != 6 {
		goto aj
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+184))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	m.StepsLeft = b - 1
	aX = Fn4988(m, aV+16, aW)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+193)))
	if de == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+184))
	df = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = df - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn4930(m, dg)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
r:
	z = 0
	A = aX
	t = aS
	aj = aX
	ak = aW
	goto g
B:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	w = *(*int32)(unsafe.Add(a, _consts[152]))
	if H != w {
		goto ak
	}
	x = ax
al:
	if T == U {
		goto am
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cs == 2 {
		goto an
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	L = x - cF
	cG = *(*int32)(unsafe.Add(a, uint32(L)+20))
	switch cG {
	case 0, 2:
		goto ag
	case 1:
		goto ao
	default:
		goto i
	}
C:
	bX = *(*int32)(unsafe.Add(a, _consts[28]))
	bY = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	ap = Fn86(m, j, 8508221, bX, bY)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if ap == 0 {
		goto ap
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if aq == 0 {
		goto ah
	}
	ar = c + 184
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b6 != 0 {
		d = e
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	if b7 != 6 {
		goto aq
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+184))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	au = Fn4988(m, as+16, at)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+193)))
	if ce == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+184))
	cf = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = cf - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn4930(m, cg)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
s:
	m.StepsLeft = b - 1
	v = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+24)) = uint8(cj)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 6732144106328585051
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = v
	o = 0
	p = au
	q = au
	u = ap
	P = at
	Q = 0
	goto l
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = b0
	b1 = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	b2 = Fn527(m, b1, 0, 8556374, c+128)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = e
	goto b
aq:
	m.StepsLeft = b - 1
	Fn4647(m, ar)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = b9
	ca = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	cb = Fn527(m, ca, 0, 8691576, c+160)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d = e
	goto b
ak:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if ck&1 != 0 {
		goto ar
	}
	aC = H
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = base.B2i32(I == w)
	if I == w {
		J = aD
		goto j
	}
	if I != 0 {
		aC = I
		goto as
	}
	J = aD
j:
	aE = J
at:
	if aE == 0 {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	x = cn
	goto al
ar:
	ay = *(*int32)(unsafe.Add(a, uint32(H)+272))
	if ay == 0 {
		goto au
	}
	az = ay + 1
	V = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = az - 1
	aA = 0
	aB = base.B2i32(W != aA)
	if W == aA {
		J = aB
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)+288))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+V)))
	if cm != w {
		az = W
		V = V + 4
		goto av
	}
	J = aB
	goto j
au:
	aE = 0
	goto at
am:
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = co
	cp = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	cq = Fn527(m, cp, 0, 8595360, c+176)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d = e
	goto b
e:
	if f == 0 {
		goto i
	}
	aN = f + 16
	aO = 0
	m.StepsLeft = b - 1
	cP = Fn3157(m, aN, aO, c+184, aO)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if cR&61440 != 16384 {
		goto t
	}
	aa = 0
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cS&64 != 0 {
		d = aa
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = cT - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		d = aa
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	d = aa
	goto b
an:
	K = 0
	m.StepsLeft = b - 1
	ct = Fn114(m, x, aF, K, 8552121, 11, c+184, K, K, K)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	if aG == 10 {
		goto aw
	}
	aJ = aG
ax:
	if aJ&255 == 6 {
		goto ay
	}
	cB = *(*int32)(unsafe.Add(a, _consts[150]))
	aK = 0
	m.StepsLeft = b - 1
	cC = Fn527(m, cB, aK, 8526389, aK)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	d = e
	goto b
aw:
	y = *(*int32)(unsafe.Add(a, uint32(c)+184))
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if aH == 1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH - 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+184))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aI
	cx = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = Y
	if aI&65280 == 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cy + 1
u:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	aJ = cz
	goto ax
az:
	eZ = *(*int64)(unsafe.Add(a, uint32(y)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = cv
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = eZ
	m.StepsLeft = b - 1
	Fn4974(m, y)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto u
ay:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+184))
	f = cA
	goto e
ao:
	m.StepsLeft = b - 1
	r = Fn9027(m, L)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = 47
	*(*uint8)(unsafe.Add(a, uint32(c)+184)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aL = L - -64
	m.StepsLeft = b - 1
	cK = Fn10596(m, aL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn4499(m, r+16, cJ, c+184, 1, aL, cK)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cM&64 != 0 {
		f = Z
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = cN - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		f = Z
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, r)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	f = Z
	goto e
t:
	m.StepsLeft = b - 1
	ab = Fn1421(m, aN, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cW&64 != 0 {
		l = ab
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = cX - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		l = ab
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	l = ab
	goto d
ai:
	c3 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	k = 0
	n = aS
	ac = c3
	goto q
aj:
	m.StepsLeft = b - 1
	Fn4647(m, aU)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c9
	da = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	db = Fn527(m, da, 0, 8691576, c+96)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	d = e
	goto b
S:
	a1 = G + 16
	goto T
U:
	dy = *(*int32)(unsafe.Add(a, _consts[150]))
	a2 = 0
	m.StepsLeft = b - 1
	dz = Fn527(m, dy, a2, 8519231, a2)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	d = e
	goto b
h:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dE
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	dF = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	dG = Fn527(m, dF, 0, 8708693, c+112)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if k != 0 {
		bk = e
		goto p
	}
	d = e
	goto b
V:
	bd = 0
	goto aa
W:
	bb = i
	bc = 0
	goto Z
ab:
	bg = base.B2i32(bf != be)
	goto ac
ad:
	ai = 0
	if k == ai {
		d = ai
		goto b
	}
	bk = ai
	goto p
O:
	dK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = t
	dL = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	dM = Fn527(m, dL, 0, 8527364, c+80)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4930(m, A)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto R
E:
	if p != 0 {
		goto aA
	}
aB:
	if o != 0 {
		goto aC
	}
aD:
	C = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if C == 0 {
		goto k
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if d0&64 != 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	br = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, C)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
k:
	al = 0
	if Q == al {
		d = al
		goto b
	}
	m.StepsLeft = b - 1
	d3 = Fn3120(m, u, 3)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d = al
	goto b
aA:
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aD
aE:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if ex == 2 {
		goto aF
	}
	bE = ao
aG:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+64)) = bF
	eC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(eC)+72)) = 1
	eD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(eE)+104))
	*(*int32)(unsafe.Add(a, uint32(eD)+56)) = bG
	eF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(eF)+52)) = bG
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bF
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	eH = Fn3146(m, u, eG, -1, c+336)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eJ = Fn3133(m, u, c+184)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ != -1 {
		goto aH
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = eN & -64
aI:
	if Q != 0 {
		goto aJ
	}
aK:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	eR = Fn10596(m, q)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(c)+328))
	m.StepsLeft = b - 1
	Fn725(m, eQ, q, eR, eS)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if p != 0 {
		goto aL
	}
aM:
	if o != 0 {
		goto aN
	}
v:
	eW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bI
	eX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = bI
	m.StepsLeft = b - 1
	Fn9545(m, g)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	d = 0
	goto b
n:
	m.StepsLeft = b - 1
	g = Fn9386(m, d6, q, P, 8608572, 0, c+332, bB)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if g != 0 {
		goto aE
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+332))
	bC = ek
	goto J
m:
	eh = m.G0
	E = eh - 16
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	bJ = 1000000000
	m.StepsLeft = b - 1
	ei = Fn10427(m, 0, bJ, E+8)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	e2 = base.I64_div_u_s(e1, bJ)
	m.G0 = E + 16
	bB = base.I32_wrap_i64(e2)
	goto n
F:
	D = *(*int32)(unsafe.Add(a, uint32(c)+336))
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if bv == 1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bv - 1
	am = *(*int32)(unsafe.Add(a, uint32(c)+336))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(am)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = bw
	ed = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = an
	if bw&65280 == 0 {
		goto w
	}
	ee = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ee + 1
w:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	bx = ef
	goto G
aO:
	e0 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = eb
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = e0
	m.StepsLeft = b - 1
	Fn4974(m, D)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto w
H:
	bz = 8412497
	goto I
K:
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto N
aF:
	ey = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	m.StepsLeft = b - 1
	ez = Fn3120(m, ey, 3)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bE = eB
	goto aG
aH:
	eL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(eL)+16)) = eM & 511
	goto aI
aJ:
	m.StepsLeft = b - 1
	eO = Fn3120(m, u, 3)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn10351(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bq, c, ai, aj, e, I, br, bs, bt, J, ak, al, d, am, bu int32
	var K, bv, bw, bx, w, by, g, bz, L, bA, i, bB, h, bC, N, x int32
	var bD, an, j, bE, ao, ap, aq, bF, bG, ar, bH, as, bI, n, bJ, bK int32
	var bL, at, bM, au, bN, f, av, bO, bP, bQ, bR, bS, bT, o, bU, aw int32
	var bV, y, ax, bW, bX, bY, bZ, b0, ay, b1, b2, b3, az, aA, aB, b4 int32
	var b5, aC, aD, z, aE, b6, b7, aF, aG, b8, aH, b9, ca, cb, aI, cc int32
	var cd, p, aJ, q, k, ce, aK, cf, aL, A, aM, aN, aO, cg, ch, ci int32
	var O, aP, aQ, cj, ck, cl, cm, cn, l, P, co, aR, cp, cq, B, Q int32
	var cr, R, cs, ct, aS, aT, aU, cu, cv, C, S, cw, r, cx, cy, cz int32
	var cA, cB, cC, aV, cD, D, cE, T, s, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, aW, aX, cQ, cR, U, t, cS, E, F, aY, V, cT int32
	var W, aZ, X, Y, cU, a0, cV, a1, u, Z, aa, G, ab, a2, a3, a4 int32
	var cW, a5, a6, a7, a8, a9, ac, ba, bb, bc, bd, cX, be, ad, bf, cY int32
	var cZ, c0, bg, bh, ae, bi, af, bj, c1, ag, c2, c3, c4 int32
	var v, bk, c5, c6, bl, c7, bm, ah, bn, bo, bp, c8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bs, bw, bA, bJ, bK, bL, bZ, b1, b2, cc, cg, cj, cm, cQ
	H = 0
	bq = m.G0
	c = bq - 208
	m.G0 = c
	ai = -1
	aj = H
	e = H
	I = H
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 1 {
		goto l
	}
	d = I
	am = aj
m:
	if am == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = d
	cO = *(*int32)(unsafe.Add(a, _consts[154]))
	if cO != 0 {
		goto o
	}
p:
	aW = -1
	aX = *(*int32)(unsafe.Add(a, _consts[155]))
	if aX == 0 {
		U = aW
		t = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	m.StepsLeft = b - 1
	cQ = Fn3120(m, aX, 3)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = 0
	U = aW
	t = e
e:
	*(*int32)(unsafe.Add(a, _consts[153])) = d
	cS = 1
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	E = 8627716
	F = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aY = Fn10588(m, E, 61)
	a = m.M
	b = m.StepsLeft
	if E == aY {
		goto q
	}
	V = aY - E
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[157]))))
	if cT != 0 {
		u = F
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[158]))
	if W == 0 {
		u = F
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aZ == 0 {
		u = F
		goto b
	}
	X = aZ
	Y = W + 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cU = Fn10598(m, E, X, V)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto s
	}
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a1 != 0 {
		X = a1
		Y = Y + 4
		goto r
	}
	u = F
b:
	Z = u
u:
	if Z == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = t
	aa = Z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = aa + 1
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	a2 = ab & 255
	if base.B2i32(a2 == 32)|base.B2i32(4294967290 < uint32(ab-14)) != 0 {
		aa = G
		goto w
	}
	a3 = 1
	switch a2 - 43 {
	case 0:
		a4 = a3
		goto f
	default:
	case 2:
		goto x
	}
	a5 = G - 1
	a6 = ab
	a7 = a3
y:
	a8 = 0
	a9 = a6 - 48
	if uint32(a9) <= 9 {
		goto z
	}
	ad = a8
A:
	if a7 != 0 {
		goto B
	}
	bf = ad
C:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = t
	cY = 0
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(cZ)+240)) = base.I64_extend_i32_s(bf)
v:
	m.G0 = c + 208
	m.StepsLeft = b
	return U
a:
	c0 = int32(m.ExcTag)
	c8 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if c0 == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	m.StepsLeft = b - 1
	Fn4504(m, 12715676, 1024, 2764, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 12716144
	bt = *(*int32)(unsafe.Add(a, _consts[153]))
	J = c + 32
	*(*int32)(unsafe.Add(a, _consts[153])) = J
	ak = c + 12
	al = 0
	if 0|base.B2i32(ak == al) == al {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	d = bt
	am = 0
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ak
	goto G
n:
	bu = 1
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(bu)
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[162])) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	bv = 12623520
	base.MemoryFill(m, bv, K, int32(36))
	*(*int32)(unsafe.Add(a, _consts[163])) = K
	*(*int64)(unsafe.Add(a, _consts[164])) = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = 4
	bw = 12623552
	bx = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = bx | 1048576
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(w)
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(w)
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(w)
	*(*uint16)(unsafe.Add(a, _consts[170])) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	by = m.G0
	g = by - 16
	m.G0 = g
	bz = *(*int32)(unsafe.Add(a, _consts[171]))
	if bz != 0 {
		goto H
	}
I:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(g))) = bk
	m.StepsLeft = b - 1
	bA = Fn10418(m, g)
	a = m.M
	b = m.StepsLeft
	c5 = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	c6 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, _consts[172])) = c5 + c6*1000000000
	m.G0 = g + 16
	m.StepsLeft = b - 1
	i = Fn4970(m, 65536)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[30])) = i
	*(*int32)(unsafe.Add(a, _consts[173])) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 65536
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 16
	base.MemoryFill(m, int32(12715548), h, int32(56))
	m.StepsLeft = b - 1
	Fn414(m, 12715448, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn414(m, 12715740, 28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn414(m, 12715808, 4)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[174])) = 0
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(h)
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(h)
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(h)
	*(*int32)(unsafe.Add(a, _consts[178])) = h
	m.StepsLeft = b - 1
	Fn89(m)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn69(m, 12715500, 40, 252, 0)
	a = m.M
	b = m.StepsLeft
	bl = 0
	*(*int64)(unsafe.Add(a, _consts[179])) = bl
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[180])) = uint8(N)
	*(*uint8)(unsafe.Add(a, _consts[181])) = uint8(N)
	*(*int64)(unsafe.Add(a, _consts[182])) = bl
	*(*int32)(unsafe.Add(a, _consts[183])) = N
	x = 0
	*(*int32)(unsafe.Add(a, _consts[184])) = x
	*(*int32)(unsafe.Add(a, _consts[185])) = 15
	*(*int32)(unsafe.Add(a, _consts[186])) = 1
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(x)
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(x)
	*(*int32)(unsafe.Add(a, _consts[189])) = x
	*(*int32)(unsafe.Add(a, _consts[190])) = 12715920
	bD = 12716048
	*(*int32)(unsafe.Add(a, _consts[191])) = bD
	c7 = *(*int64)(unsafe.Add(a, _consts[192]))
	*(*int64)(unsafe.Add(a, _consts[193])) = c7
	bm = 0
	*(*int64)(unsafe.Add(a, _consts[14])) = bm
	an = 262144
	*(*int32)(unsafe.Add(a, _consts[13])) = an
	*(*int64)(unsafe.Add(a, _consts[16])) = bm
	m.StepsLeft = b - 1
	j = Fn4970(m, an)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	*(*int32)(unsafe.Add(a, _consts[10])) = j
	ap = j + 262144
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ap
	aq = j + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	*(*int32)(unsafe.Add(a, _consts[11])) = ap
	*(*int32)(unsafe.Add(a, _consts[7])) = aq
	m.StepsLeft = b - 1
	Fn4504(m, 12716056, 64, 131, ao)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn73(m, 12712716, 1724)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn4504(m, 12716100, 8, ar, ar)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = b - 1
	Fn4504(m, 12716248, 8, as, as)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = n
	*(*int32)(unsafe.Add(a, _consts[195])) = n
	*(*int32)(unsafe.Add(a, _consts[196])) = n
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	bJ = 12716432
	*(*int32)(unsafe.Add(a, _consts[197])) = n
	*(*int64)(unsafe.Add(a, _consts[198])) = 0
	*(*int32)(unsafe.Add(a, _consts[199])) = 4
	bK = 12716448
	*(*int32)(unsafe.Add(a, _consts[200])) = 0
	*(*int64)(unsafe.Add(a, _consts[201])) = 0
	*(*int32)(unsafe.Add(a, _consts[202])) = 16
	bL = 12716464
	*(*int32)(unsafe.Add(a, _consts[203])) = 0
	*(*int64)(unsafe.Add(a, _consts[204])) = 0
	*(*int32)(unsafe.Add(a, _consts[205])) = 16
	m.StepsLeft = b - 1
	at = Fn4978(m, 4096)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[206])) = -1
	*(*int32)(unsafe.Add(a, _consts[207])) = 1024
	*(*int32)(unsafe.Add(a, _consts[208])) = 1
	*(*int32)(unsafe.Add(a, _consts[209])) = at
	au = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	m.StepsLeft = b - 1
	Fn4504(m, 12716524, 8, 2722, au)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*uint8)(unsafe.Add(a, _consts[210])) = uint8(f)
	*(*uint16)(unsafe.Add(a, _consts[211])) = uint16(f)
	*(*int32)(unsafe.Add(a, _consts[212])) = f
	*(*int32)(unsafe.Add(a, _consts[213])) = f
	av = 12716684
	*(*int32)(unsafe.Add(a, _consts[214])) = av
	*(*int64)(unsafe.Add(a, _consts[215])) = 16
	base.MemoryFill(m, av, f, int32(192))
	bO = *(*int32)(unsafe.Add(a, _consts[216]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	*(*int32)(unsafe.Add(a, _consts[217])) = bP
	bQ = *(*int32)(unsafe.Add(a, _consts[193]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	*(*int32)(unsafe.Add(a, _consts[218])) = bR
	bS = *(*int32)(unsafe.Add(a, _consts[219]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	*(*int32)(unsafe.Add(a, _consts[220])) = bT
	*(*int32)(unsafe.Add(a, _consts[221])) = -1
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[222])) = ah
	*(*int64)(unsafe.Add(a, _consts[223])) = ah
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(f)
	*(*int32)(unsafe.Add(a, _consts[225])) = f
	*(*int64)(unsafe.Add(a, _consts[226])) = ah
	m.StepsLeft = b - 1
	o = Fn4986(m, 1, 52)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aw
	y = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = y
	*(*int32)(unsafe.Add(a, _consts[227])) = o
	*(*int32)(unsafe.Add(a, _consts[228])) = o
	ax = 8
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + ax
	*(*int32)(unsafe.Add(a, _consts[229])) = y
	m.StepsLeft = b - 1
	Fn4504(m, 12717064, ax, y, y)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, 12717204, 8, 131, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4504(m, 12717248, 8, 1725, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 12717292
	*(*int32)(unsafe.Add(a, _consts[230])) = 0
	*(*int64)(unsafe.Add(a, _consts[231])) = 0
	*(*int32)(unsafe.Add(a, _consts[232])) = 4
	b0 = 1
	*(*uint8)(unsafe.Add(a, _consts[233])) = uint8(b0)
	bn = 0
	*(*int64)(unsafe.Add(a, _consts[234])) = bn
	ay = 0
	*(*uint8)(unsafe.Add(a, _consts[235])) = uint8(ay)
	b1 = 12622576
	*(*int32)(unsafe.Add(a, _consts[236])) = ay
	*(*int64)(unsafe.Add(a, _consts[237])) = bn
	*(*int32)(unsafe.Add(a, _consts[238])) = 4
	b2 = 12622612
	*(*int32)(unsafe.Add(a, _consts[239])) = 0
	*(*int64)(unsafe.Add(a, _consts[240])) = 0
	*(*int32)(unsafe.Add(a, _consts[241])) = 8
	b3 = 0
	*(*uint8)(unsafe.Add(a, _consts[242])) = uint8(b3)
	bo = 0
	*(*int64)(unsafe.Add(a, _consts[243])) = bo
	*(*int64)(unsafe.Add(a, _consts[244])) = bo
	az = 0
	*(*uint8)(unsafe.Add(a, _consts[245])) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, _consts[246]))
	if aA == az {
		goto g
	}
	aB = aA << 2
	if aB == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[247]))
	b5 = *(*int32)(unsafe.Add(a, _consts[248]))
	base.MemoryFill(m, b4+b5<<2, int32(0), aB)
g:
	aC = *(*int32)(unsafe.Add(a, _consts[249]))
	if aC == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, _consts[250]))
	if aD == 0 {
		goto h
	}
	base.MemoryFill(m, aC, int32(0), aD)
h:
	z = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = z
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, _consts[251])) = z
	bp = 0
	*(*int64)(unsafe.Add(a, _consts[252])) = bp
	*(*int64)(unsafe.Add(a, _consts[253])) = bp
	aE = 88
	base.MemoryFill(m, int32(12711976), z, aE)
	base.MemoryFill(m, int32(12712112), z, aE)
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	m.StepsLeft = b - 1
	Fn1355(m)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	b7 = *(*int32)(unsafe.Add(a, _consts[254]))
	aF = *(*int32)(unsafe.Add(a, _consts[255]))
	if aF == -1 {
		goto J
	}
	aG = aF
K:
	b8 = 0
	*(*uint8)(unsafe.Add(a, _consts[210])) = uint8(b8)
	*(*int32)(unsafe.Add(a, _consts[254])) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[256]))
	if aH == 0 {
		goto i
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if b9 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[257])) = 0
i:
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[258])))
	if ca != 1 {
		goto j
	}
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[259])))
	if cb&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	aI = 1
	m.StepsLeft = b - 1
	cc = Fn1359(m, 8677755, 23, aI, aI)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
j:
	p = *(*int32)(unsafe.Add(a, _consts[260]))
	if p != 0 {
		goto L
	}
	O = *(*int32)(unsafe.Add(a, _consts[261]))
	if O != 0 {
		goto M
	}
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[262])))
	if cl != 1 {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	cm = 12623552
	cn = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = cn&-2 | 1
	l = e
c:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = l
	P = 0
	base.MemoryFill(m, int32(12725952), P, int32(96))
	m.StepsLeft = b - 1
	Fn864(m, P, P)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[263]))
	cp = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	B = cq
	Q = cp * 24
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto O
	}
	aU = *(*int32)(unsafe.Add(a, _consts[263]))
	cu = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	C = cv
	S = cu * 24
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = l
	cD = m.G0
	D = cD - 16
	m.G0 = D
	cE = *(*int32)(unsafe.Add(a, _consts[264]))
	T = cE
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	if s == 0 {
		goto S
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+76)))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+84))
	cH = *(*int32)(unsafe.Add(a, uint32(s)+36))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, cF, cG)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != -1 {
		T = T + 4
		goto R
	}
	cK = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(D))) = cK
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8592748, D)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10466(m, 1)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	v = 0
	*(*int64)(unsafe.Add(a, _consts[265])) = v
	*(*int64)(unsafe.Add(a, _consts[266])) = v
	*(*int64)(unsafe.Add(a, _consts[267])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[268])) = v
	*(*int64)(unsafe.Add(a, _consts[269])) = v
	*(*int64)(unsafe.Add(a, _consts[270])) = v
	*(*int32)(unsafe.Add(a, _consts[271])) = 1
	L = 0
	*(*int32)(unsafe.Add(a, _consts[272])) = L
	*(*int32)(unsafe.Add(a, _consts[273])) = L
	*(*uint8)(unsafe.Add(a, _consts[274])) = uint8(L)
	goto I
J:
	aG = b7
	goto K
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aJ&64 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	k = Fn4978(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	aK = k + 16
	if q != 0 {
		goto U
	}
V:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(q+aK))) = uint8(cf)
	aL = 22
	A = k
	aM = k
W:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	if aL&64 != 0 {
		goto X
	}
	aN = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	aO = c + 16
	m.StepsLeft = b - 1
	cg = Fn1323(m, aO, 0, 112)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = A
	m.StepsLeft = b - 1
	Fn4647(m, aO)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	l = A
	goto c
T:
	aL = aJ
	A = e
	aM = p
	goto W
U:
	base.MemoryCopy(m, aK, p+16, q)
	goto V
X:
	aN = 6
	goto Y
M:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	aP = 0
	if 1 < O {
		goto Z
	}
	aQ = aP
aa:
	m.StepsLeft = b - 1
	cj = Fn1323(m, aP, aQ, 112)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	l = e
	goto c
Z:
	aQ = O
	goto aa
O:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	if cr != 0 {
		goto ab
	}
ac:
	aT = 24
	B = B + aT
	Q = Q - aT
	goto N
ab:
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if cs == 0 {
		goto ad
	}
	aS = 1
ae:
	*(*uint8)(unsafe.Add(a, uint32(R)+9)) = uint8(aS)
	goto ac
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aS = base.B2i32(ct != 0)
	goto ae
Q:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	if cw == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if cx != 1 {
		goto d
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if cy != 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	cB = m.T0[cA].(func(*base.Module, int32) int32)(m, cz)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+9)) = uint8(cB)
d:
	aV = 24
	C = C + aV
	S = S - aV
	goto P
S:
	m.G0 = D + 16
	cN = 1
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(cN)
	U = 0
	t = l
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	m.StepsLeft = b - 1
	Fn881(m)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto p
q:
	Z = 0
	goto u
af:
	u = a0 + 1
	goto b
s:
	a0 = X + V
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if cV == 61 {
		goto af
	}
	goto t
f:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	a5 = G
	a6 = cW
	a7 = a4
	goto y
x:
	a4 = 0
	goto f
z:
	ac = a5 + 1
	ba = a9
	bb = a8
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 10
	bd = bb*bc - ba
	cX = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	be = cX - 48
	if uint32(be) < uint32(bc) {
		ac = ac + 1
		ba = be
		bb = bd
		goto ag
	}
	ad = bd
	goto A
B:
	bf = 0 - ad
	goto C
D:
	bg = int32(c8)
	m.G0 = c
	bh = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = c + 12
	af = 0
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if base.B2i32(bj == af)|base.B2i32(bi == af) == af {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if ag != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn10404(m, ae, bh)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if c1 == bi {
		goto ak
	}
	ag = 0
al:
	goto ai
ak:
	ag = bj
	goto al
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	ai = ag
	aj = bh
	e = c3
	I = c2
	goto k
}
func Fn10361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cq, c, g, aX, k, cr, E, X, cs, aY, Y, Z, aa, aZ, a0, a1 int32
	var ab, a2, ac, ct, cu, ad, ae, cv, a3, af, ag, ah, a4, a5, a6, ai int32
	var a7, aj, i, cw, a8, ak, a9, cx, t, cy, A, cz, cA, u, cB, ba int32
	var bb, al, am, bc, bd, cC, cD, be, F, bf, G, bg, cE, bh, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, d, cN, cO, cP, v, cQ, cR, cS, cT, n int32
	var cU, cV, cW, cX, bi, cY, bj, cZ, c0, c1, c2, bk, an, bl, bm, bn int32
	var bo, bp, c3, c4, l, ao, c5, B, H, j, c6, I, ap, J, c7, K int32
	var aq, L, c8, bq, N, ar, O, c9, br, o, p, C, bs, da, P, as int32
	var db, bt, bu, bv, bw, at, bx, au, w, x, Q, by, dc, bz, bA, bB int32
	var dd, de, bC, R, h, bD, av, df, f, q, dg, dh, di, D, dj, dk int32
	var y, dl, bE, bF, bG, bH, dm, dn, do, bI, bJ, aw, dp, ax, dq, dr int32
	var bK, ds, bL, bM, bN, dt, du, ay, dv, az, dw, dx, dy, bO, aA, bP int32
	var bQ, dz, e, dA, bR, bS, dB, dC, bT, dD, bU, dE, dF, dG, dH, dI int32
	var dJ, bV, dK, dL, dM, dN, dO, bW, bX, dP, dQ, dR, bY, r, bZ, s int32
	var dS, dT, S, dU, b0, b1, dV, dW, b2, dX, dY, b3, b4, b5, dZ, d0 int32
	var z, aB, b6, aC, aD, aE, T, b7, aF, aG, aH, b8, aI, aJ, aK, U int32
	var b9, aL, aM, aN, ca, aO, aP, aQ, V, cb, aR, aS, d1, d2, aT, d3 int32
	var d4, d5, d6, d7, cc, cd, d8, d9, ce, cf, cg, ea, eb, ch, ec, ci int32
	var ed, aU, ee, ef, cj, eg, eh, ei, ej, ek, el, em, en, eo, ck, cl int32
	var cm, aV, cn, aW, ep, co, cp, eq, er, W, es, et int32
	_, _, _, _, _, _, _, _, _, _, _ = c0, dq, dw, dB, dQ, dV, dZ, d5, ea, ek, en
	cq = m.G0
	c = cq - 208
	m.G0 = c
	g = l0 & 30719
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	k = 1
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[275])))
	if cr != k {
		i = k
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[276]))
	if E == 0 {
		i = k
		goto d
	}
	if l3 != E {
		goto G
	}
H:
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[277])))
	if ct != 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, _consts[278]))
	if cu != l2 {
		i = k
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[279]))
	if ad == l1 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ae != cv {
		i = k
		goto d
	}
	a3 = 16
	af = 0
	if ae == af {
		aj = af
		goto m
	}
	ag = ad + a3
	ah = l1 + a3
	a4 = ae
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a5 == a6 {
		goto J
	}
	aj = a5 - a6
m:
	if aj != 0 {
		i = k
		goto d
	}
l:
	i = 0
d:
	cw = *(*int32)(unsafe.Add(a, _consts[189]))
	a8 = 1
	ak = base.I32_popcnt(g)
	if base.B2i32(cw != a8)|base.B2i32(ak != a8) != 0 {
		goto n
	}
	a9 = base.I32_ctz(g)
	if base.B2i32(9 < uint32(a9))|base.B2i32(int32(1)<<(uint(a9)%32)&674 == 0) != 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	if cx != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[280]))
	cy = m.G0
	A = cy - 16
	m.G0 = A
	m.StepsLeft = b - 1
	cz = Fn507(m, t, l3, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if t == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, _consts[281]))
	if u != t {
		goto K
	}
	bh = u
L:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	cF = *(*int32)(unsafe.Add(a, _consts[31]))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+116))
	m.StepsLeft = b - 1
	Fn784(m, bh, cz, cG, A)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
o:
	m.G0 = A + 16
e:
	m.G0 = c + 208
	m.StepsLeft = b
	return
G:
	X = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if X != cs {
		i = k
		goto d
	}
	aY = 16
	Y = 0
	if X == Y {
		ac = Y
		goto p
	}
	Z = E + aY
	aa = l3 + aY
	aZ = X
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if a0 == a1 {
		goto N
	}
	ac = a0 - a1
p:
	if ac != 0 {
		i = k
		goto d
	}
	goto H
N:
	ab = 1
	a2 = aZ - ab
	if a2 != 0 {
		Z = Z + ab
		aa = aa + ab
		aZ = a2
		goto M
	}
	ac = Y
	goto p
J:
	ai = 1
	a7 = a4 - ai
	if a7 != 0 {
		ag = ag + ai
		ah = ah + ai
		a4 = a7
		goto I
	}
	aj = af
	goto m
n:
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[233])))
	if cI != 1 {
		d = aX
		goto q
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if cJ == 0 {
		d = aX
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, _consts[282]))
	m.StepsLeft = b - 1
	cL = Fn521(m, cK, 1)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	d = cL
q:
	if i != 0 {
		goto O
	}
	n = l1
P:
	cU = *(*int32)(unsafe.Add(a, _consts[160]))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+160))
	if cV == 0 {
		goto r
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	cX = *(*int32)(unsafe.Add(a, _consts[283]))
	if cX != 0 {
		goto Q
	}
	bi = 0
R:
	cY = *(*int32)(unsafe.Add(a, _consts[284]))
	if cY != 0 {
		goto S
	}
	bj = 0
T:
	if (cW|bi|bj)&32 != 0 {
		goto r
	}
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[283]))
	if cZ != 0 {
		goto V
	}
r:
	if i == 0 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[285]))
	if c2&g|l0&48 == 0 {
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[286])))
	an = int32(*(*uint8)(unsafe.Add(a, _consts[287])))
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[288])))
	if base.B2i32(bk|an == 0)&(bl&1) != 0 {
		goto b
	}
	bm = 5
	bn = 8465799
	if ak != 1 {
		l = bn
		ao = bm
		goto s
	}
	bo = base.I32_ctz(g)
	if 14 < uint32(bo) {
		l = bn
		ao = bm
		goto s
	}
	bp = bo << 2
	c3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[289])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[290])))
	l = c4
	ao = c3
s:
	if bk != 0 {
		goto t
	}
	if bl&1 != 0 {
		bV = an
		goto u
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[291])))
	if c5 != 1 {
		goto t
	}
	if an&255 != 0 {
		goto v
	}
t:
	B = l3 + 16
	H = 0
	j = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if base.B2i32(B&3 == H)|base.B2i32(j == H) == H {
		goto W
	}
	o = B
	p = j
	C = base.B2i32(j != H)
g:
	if C == 0 {
		goto w
	}
	bs = 0
	da = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(bs == da)|base.B2i32(uint32(p) < 4) == bs {
		goto X
	}
	bx = o
	au = p
Y:
	if au == 0 {
		goto w
	}
	w = bx
	x = au
f:
	Q = w
	by = x
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if 0 == dc {
		goto aa
	}
	bz = 1
	bA = by - bz
	if bA != 0 {
		Q = Q + bz
		by = bA
		goto Z
	}
w:
	bB = 0
ab:
	if bB == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 0
	bC = 0
	R = bC
	h = bC
	bD = j
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bD) <= uint32(R) {
		goto ae
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(R+B))))
	if bI == 0 {
		goto af
	}
	if h == 0 {
		goto ag
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = du + 1
	dv = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if uint32(ay) < uint32(dv) {
		bO = h
		aA = ay
		goto ah
	}
	az = ay
ai:
	m.StepsLeft = b - 1
	dw = Fn5011(m, c+192, az, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+192))
	bO = dy
	aA = az
ah:
	*(*uint8)(unsafe.Add(a, uint32(bO+aA+15))) = uint8(bI)
	bP = aA
aj:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = bP
	dz = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	R = R + 1
	h = bQ
	bD = dz
	goto ad
a:
	m.StepsLeft = b
	return
K:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if cB&1 != 0 {
		goto ak
	}
	be = t
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bf = base.B2i32(F == u)
	if F == u {
		G = bf
		goto h
	}
	if F != 0 {
		be = F
		goto al
	}
	G = bf
h:
	bg = G
am:
	if bg == 0 {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, _consts[281]))
	bh = cE
	goto L
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ba == 0 {
		goto an
	}
	bb = ba + 1
	al = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = bb - 1
	bc = 0
	bd = base.B2i32(am != bc)
	if am == bc {
		G = bd
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(t)+288))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+al)))
	if cD != u {
		bb = am
		al = al + 4
		goto ao
	}
	G = bd
	goto h
an:
	bg = 0
	goto am
O:
	m.StepsLeft = b - 1
	Fn10353(m)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if l1 == 0 {
		goto ap
	}
	v = l1
aq:
	*(*int32)(unsafe.Add(a, _consts[292])) = g
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if cQ&64 == 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, _consts[276])) = l3
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cS&64 == 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, _consts[278])) = l2
	*(*int32)(unsafe.Add(a, _consts[279])) = v
	n = v
	goto P
ap:
	cO = *(*int32)(unsafe.Add(a, _consts[31]))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
	v = cP
	goto aq
ar:
	cR = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cR + 1
	goto as
at:
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cT + 1
	goto au
Q:
	bi = 16
	goto R
S:
	bj = 32
	goto T
V:
	m.StepsLeft = b - 1
	c0 = Fn1313(m, 17)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto U
b:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ch&64 != 0 {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = ec - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		goto i
	}
	if ch&128 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
i:
	if ak != 1 {
		goto e
	}
	aU = base.I32_ctz(g)
	if 12 < uint32(aU) {
		goto e
	}
	if int32(1)<<(uint(aU)%32)&4421 == 0 {
		goto aw
	}
ax:
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if ef != 0 {
		goto ay
	}
	cj = 255
az:
	*(*int32)(unsafe.Add(a, _consts[293])) = cj
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[288])))
	if eg == 0 {
		goto e
	}
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[287])))
	if eh != 0 {
		goto j
	}
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[259])))
	if ei&1 != 0 {
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, _consts[294]))
	if ej != 200 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8466851
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = 34
	m.StepsLeft = b - 1
	ek = Fn1360(m, 0, c+192)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
j:
	if l0&32768 != 0 {
		goto e
	}
	em = *(*int32)(unsafe.Add(a, _consts[295]))
	m.StepsLeft = b - 1
	en = Fn4996(m, em)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[209]))
	if ck == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, _consts[208]))
	if uint32(cl) < 2 {
		goto x
	}
	cm = 4
	aV = ck + cm
	cn = cl<<2 - cm
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW&1 == 0 {
		goto aB
	}
aC:
	co = 4
	cp = cn - co
	if cp != 0 {
		aV = aV + co
		cn = cp
		goto aA
	}
x:
	eq = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	if base.B2i32(g != 64)&base.B2i32(g != 4)|base.B2i32(eq != 1) == 0 {
		goto aD
	}
y:
	m.StepsLeft = b - 1
	Fn4455(m)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[288])))
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if dK&(dL^-1)&1 == 0 {
		goto aE
	}
aF:
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[296])))
	if dN == 1 {
		goto aG
	}
	m.StepsLeft = b - 1
	bY = Fn325(m, 8525221, 20)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		goto aH
	}
	r = 0
aI:
	m.StepsLeft = b - 1
	bZ = Fn325(m, 8525201, 19)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		goto aJ
	}
	s = 0
aK:
	dS = int32(*(*uint8)(unsafe.Add(a, _consts[297])))
	if dS == 1 {
		goto aL
	}
	z = *(*int32)(unsafe.Add(a, _consts[298]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[299])))
	if base.B2i32(aB == 0)|base.B2i32(aB != b6) != 0 {
		aF = aB
		aG = b6
		goto z
	}
	aC = z + 1
	aD = 8516899
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if T == 0 {
		aF = T
		aG = aE
		goto z
	}
	b7 = 1
	if T == aE {
		aC = aC + b7
		aD = aD + b7
		goto aM
	}
	aF = T
	aG = aE
z:
	if aF-aG == 0 {
		goto A
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[300])))
	if base.B2i32(aH == 0)|base.B2i32(aH != b8) != 0 {
		aL = aH
		aM = b8
		goto B
	}
	aI = z + 1
	aJ = 8517561
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if U == 0 {
		aL = U
		aM = aK
		goto B
	}
	b9 = 1
	if U == aK {
		aI = aI + b9
		aJ = aJ + b9
		goto aN
	}
	aL = U
	aM = aK
B:
	if aL-aM == 0 {
		goto A
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[301])))
	if base.B2i32(aN == 0)|base.B2i32(aN != ca) != 0 {
		aR = aN
		aS = ca
		goto C
	}
	aO = z + 1
	aP = 8529919
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if V == 0 {
		aR = V
		aS = aQ
		goto C
	}
	cb = 1
	if V == aQ {
		aO = aO + cb
		aP = aP + cb
		goto aO
	}
	aR = V
	aS = aQ
C:
	if aR-aS != 0 {
		goto D
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, _consts[287])))
	if d1 == 2 {
		goto E
	}
D:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto aP
	}
	ce = 8762000
aQ:
	*(*int32)(unsafe.Add(a, uint32(c+156))) = ce
	*(*int32)(unsafe.Add(a, uint32(c+152))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c+144))) = l2
	if d9 != 0 {
		goto aR
	}
	cf = 8762000
aS:
	*(*int32)(unsafe.Add(a, uint32(c+148))) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l
	if r != 0 {
		goto aT
	}
	cg = 8762000
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cg
	m.StepsLeft = b - 1
	ea = Fn10342(m, 8461196, c+128)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto b
u:
	if bV&255 == 0 {
		goto b
	}
	goto v
c:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c+180))) = d + 16
	if dA != 0 {
		goto aV
	}
	bR = 8762000
aW:
	*(*int32)(unsafe.Add(a, uint32(c+176))) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l2
	bS = 16
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = n + bS
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = e + bS
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	m.StepsLeft = b - 1
	dB = Fn4445(m, c+192, 0, 8454282, c+160)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bT&64 != 0 {
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = dD - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto k
	}
	if bT&128 != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
k:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+192))
	m.StepsLeft = b - 1
	Fn10340(m, dF, ao)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+192))
	m.StepsLeft = b - 1
	Fn4930(m, dH)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[287])))
	bV = dJ
	goto u
W:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if c6 == 0 {
		goto aY
	}
	I = j - 1
	ap = 0
	J = l3 + 17
	if base.B2i32(J&3 == ap)|base.B2i32(I == ap) != 0 {
		o = J
		p = I
		C = base.B2i32(I != ap)
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if c7 == 0 {
		w = J
		x = I
		goto f
	}
	K = j - 2
	aq = 0
	L = l3 + 18
	if base.B2i32(L&3 == aq)|base.B2i32(K == aq) != 0 {
		o = L
		p = K
		C = base.B2i32(K != aq)
		goto g
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if c8 == 0 {
		w = L
		x = K
		goto f
	}
	bq = 3
	N = j - bq
	ar = 0
	O = l3 + 19
	if base.B2i32(O&bq == ar)|base.B2i32(N == ar) != 0 {
		o = O
		p = N
		C = base.B2i32(N != ar)
		goto g
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if c9 == 0 {
		w = O
		x = N
		goto f
	}
	br = j - 4
	o = l3 + 20
	p = br
	C = base.B2i32(br != 0)
	goto g
aY:
	w = B
	x = j
	goto f
X:
	P = o
	as = p
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	bt = db ^ 0
	bu = -2139062144
	if (16843008-bt|bt)&bu != bu {
		w = P
		x = as
		goto f
	}
	bv = 4
	bw = P + bv
	at = as - bv
	if 3 < uint32(at) {
		P = bw
		as = at
		goto aZ
	}
	bx = bw
	au = at
	goto Y
aa:
	bB = Q
	goto ab
ac:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if dd&64 != 0 {
		e = l3
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = de + 1
	e = l3
	goto c
ae:
	if h == 0 {
		do = *(*int32)(unsafe.Add(a, _consts[18]))
		e = do
		goto c
	}
	av = 0
	df = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(h+df)+16)) = uint8(av)
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if f == av {
		e = av
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if uint32(dg) <= uint32(q) {
		goto a0
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dh&64 != 0 {
		goto F
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if di != 1 {
		goto F
	}
	m.StepsLeft = b - 1
	D = Fn4983(m, f, 1, q, 24)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = q
	dk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = dk & -513
	e = D
	goto c
a0:
	e = f
	goto c
F:
	m.StepsLeft = b - 1
	y = Fn4978(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(q) < uint32(bE) {
		goto a1
	}
	bF = bE
a2:
	bG = bF + 1
	if bG != 0 {
		goto a3
	}
a4:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dm&64 != 0 {
		e = y
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dn - 1
	e = y
	goto c
a1:
	bF = q
	goto a2
a3:
	bH = 16
	base.MemoryCopy(m, y+bH, f+bH, bG)
	goto a4
af:
	if h == 0 {
		goto a5
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = bJ + 2
	dp = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if uint32(aw) < uint32(dp) {
		bL = h
		bM = aw
		bN = bJ
		goto a6
	}
	ax = aw
a7:
	m.StepsLeft = b - 1
	dq = Fn5011(m, c+192, ax, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+192))
	ds = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = bK
	bM = ax
	bN = ds
a6:
	dt = 12380
	*(*uint16)(unsafe.Add(a, uint32(bL+bN)+16)) = uint16(dt)
	bP = bM
	goto aj
a5:
	ax = 2
	goto a7
ag:
	az = 1
	goto ai
aV:
	bR = 8754056
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto k
aE:
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[291])))
	if dM&1 == 0 {
		goto b
	}
	goto aF
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = 16
	*(*int32)(unsafe.Add(a, uint32(c+bW))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d + bW
	if dO != 0 {
		goto a8
	}
	bX = 8762000
a9:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bX
	dP = *(*int32)(unsafe.Add(a, _consts[302]))
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 16
	m.StepsLeft = b - 1
	dQ = Fn10342(m, 8649087, c)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
a8:
	bX = 8754056
	goto a9
aH:
	r = bY + 16
	goto aI
aJ:
	s = bZ + 16
	goto aK
aL:
	switch g - 1 {
	case 0, 3:
		goto ba
	default:
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto bb
	}
	b3 = 8762000
bc:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = b3
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	if dY != 0 {
		goto bd
	}
	b4 = 8762000
be:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	if r != 0 {
		goto bf
	}
	b5 = 8762000
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b5
	m.StepsLeft = b - 1
	dZ = Fn10342(m, 8461230, c+32)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
ba:
	dT = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	S = Fn10344(m, l3+16, dT)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if s != 0 {
		goto bh
	}
	b0 = 8762000
bi:
	*(*int32)(unsafe.Add(a, uint32(c+84))) = b0
	*(*int32)(unsafe.Add(a, uint32(c+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	if r != 0 {
		goto bj
	}
	b1 = 8762000
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b1
	m.StepsLeft = b - 1
	dV = Fn10342(m, 8461298, c - -64)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if b2&64 != 0 {
		goto b
	}
	if b2&128 != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn4930(m, S)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto b
bh:
	b0 = s
	goto bi
bj:
	b1 = r
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn10608(m, S)
	a = m.M
	b = m.StepsLeft
	goto b
bb:
	b3 = s
	goto bc
bd:
	b4 = 8754056
	goto be
bf:
	b5 = r
	goto bg
E:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	aT = *(*int32)(unsafe.Add(a, _consts[303]))
	m.StepsLeft = b - 1
	Fn10554(m, aT, 8723385, c+112)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	d5 = Fn10561(m, l3+16, 1, d4, aT)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = 16
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d + cc
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = n + cc
	if d7 != 0 {
		goto bm
	}
	cd = 8762000
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cd
	m.StepsLeft = b - 1
	Fn10554(m, aT, 8732029, c+96)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
A:
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[287])))
	if d2 != 2 {
		goto D
	}
	goto E
bm:
	cd = 8754056
	goto bn
aP:
	ce = s
	goto aQ
aR:
	cf = 8754056
	goto aS
aT:
	cg = r
	goto aU
av:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto i
bo:
	m.StepsLeft = b - 1
	Fn10466(m, -2)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if aU != 4 {
		goto e
	}
	ee = int32(*(*uint8)(unsafe.Add(a, _consts[288])))
	if ee == 0 {
		goto bo
	}
	goto ax
ay:
	cj = 121
	goto az
aB:
	ep = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ep | 256
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4748(m)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn414(m, 12715448, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn414(m, 12715740, 28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn414(m, 12715808, 4)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[174])) = 0
	W = 0
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(W)
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(W)
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(W)
	*(*int32)(unsafe.Add(a, _consts[178])) = W
	goto y
	goto y
}
func Fn10657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bC, i, bD, bE, bF, bG, bH, bI, q, D, bJ, bK, c, bL, bM, am int32
	var an, E, F, bN, bO, ao, l, G, ap, aq, ar, H, r, I, s, J int32
	var as, bP, bQ, K, at, au, av, L, N, bR, bS, bT, aw, ax, O, P int32
	var Q, R, ay, az, aA, S, aB, T, aC, j, bU, bV, U, aD, bW, bX int32
	var bY, aE, bZ, k, V, d, b0, b1, b2, aF, W, b3, b4, aG, aH, b5 int32
	var b6, X, Y, b7, aI, Z, aJ, v, w, b8, aK, b9, ca, aL, aa, aM int32
	var ab, ac, ad, cb, cc, aN, aO, cd, aP, aQ, ce, cf, ae, af, cg, aR int32
	var ag, aS, x, y, ch, aT, ci, cj, aU, ah, aV, ai, aW, ck, cl, aX int32
	var cm, cn, co, aY, cp, cq, aZ, cr, a0, f, cs, a1, ct, a2, cu, cv int32
	var cw, a3, cx, cy, cz, cA, a4, cB, a5, cC, cD, a6, cE, a7, a8, a9 int32
	var cF, cG, ba, e, cH, cI, cJ, cK, bb, cL, cM, bc, aj, z, A, B int32
	var cN, cO, ak, n, h, C, t, cP, cQ, o, cR, cS, cT, cU, u, cV int32
	var cW, cX, p, cY, cZ, c0, c1, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, c2, g, bn, al, bo, c3, c4, c5, bp, c6, c7, c8, bq, c9, da int32
	var db, br, dc, dd, de, bs, df, dg, dh, bt, di, dj, dk, bu, dl, dm int32
	var dn, bv, do, dp, dq, bw, dr, ds, dt, bx, du, dv, dw, by, dx, dy int32
	var dz, bz, dA, dB, dC, bA, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, bB int32
	var ei int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b5, ce, cq, cr, c3, c6, c9, dc, df, di, dl, do, dr, du, dx, dA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dD, dG, dJ, dM, dP, dS, dV, dY, d1, d4, d7, ea, ed, eg
	bC = m.G0
	i = bC - 16
	m.G0 = i
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[304])))
	if bD == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 12
	m.StepsLeft = b - 1
	bH = Fn709(m, bG, 8480821, i)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == -1 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bK = m.G0
	c = bK - 240
	m.G0 = c
	if D == 0 {
		goto y
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bL == 47 {
		goto c
	}
	m.StepsLeft = b - 1
	bM = Fn10604(m, q, 8682406)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[305]))
	if am != 0 {
		goto z
	}
	an = 12716208
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(an)))
	if E == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if F != 0 {
		goto C
	}
D:
	an = E + 32
	goto A
f:
	m.G0 = i + 16
	m.StepsLeft = b
	return
x:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	m.G0 = c + 240
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+236)))
	if z != 0 {
		goto E
	}
	ak = 0
F:
	n = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cN&4 != 0 {
		goto G
	}
	h = B & 65389
H:
	switch l3 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto P
	case 8:
		goto Q
	case 9:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	case 13:
		goto V
	case 14:
		goto W
	case 15:
		goto X
	case 16, 17:
		goto Y
	default:
	}
	bB = 0
	m.StepsLeft = b - 1
	Fn10345(m, bB, 2, 8510493, bB)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+106)))
	if cH&8 == 0 {
		goto Z
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if cM != 0 {
		goto aa
	}
	bc = 16384
ab:
	aj = e + 4
	z = e
	A = 0
	B = cL&511 | bc
	goto g
e:
	if uint32(l3-9) <= 6 {
		goto ac
	}
	ba = 0
	aj = k + 172
	z = ba
	A = ba
	B = 16895
	goto g
c:
	m.StepsLeft = b - 1
	m.T0[bJ].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
h:
	if l == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(G) < 7 {
		goto c
	}
	ap = l + 16
	aq = 8682340
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ar != 0 {
		goto ad
	}
	av = aq
ae:
	L = av
	N = 0
i:
	m.StepsLeft = b - 1
	bR = Fn10497(m, N)
	a = m.M
	b = m.StepsLeft
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	m.StepsLeft = b - 1
	bT = Fn10497(m, bS)
	a = m.M
	b = m.StepsLeft
	if bR-bT != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, _consts[306]))
	if aw == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, _consts[307]))
	O = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if uint32(G-7) < uint32(O) {
		goto j
	}
	P = 0
	if O == P {
		T = P
		goto k
	}
	Q = l + 23
	R = ax + 16
	ay = O
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if az == aA {
		goto ag
	}
	T = az - aA
k:
	if T == 0 {
		k = aw
		goto ah
	}
j:
	aC = 0
	m.StepsLeft = b - 1
	j = Fn9564(m, ap, G, aC, 2, aC)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	U = 0
	m.StepsLeft = b - 1
	aD = Fn9375(m, j+16, bV, U, U, U)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bX&64 != 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = bY - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
l:
	if aD == 0 {
		goto c
	}
	k = aD
ah:
	V = k + 36
	m.StepsLeft = b - 1
	d = Fn9562(m, q, D, 1)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if b1 == 47 {
		goto ai
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aH == 0 {
		goto aj
	}
	X = aH
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(V)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(Y+(b7|X)<<2)))
	if aI == -1 {
		goto m
	}
	Z = aI + Y
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if aJ == d {
		ab = Z
		goto n
	}
	v = Z
	w = aJ
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(b8 != X) != 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aK != b9 {
		goto o
	}
	m.StepsLeft = b - 1
	ca = Fn10583(m, w+16, d+16, aK)
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		ab = v
		goto n
	}
o:
	aL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aL == -1 {
		goto m
	}
	aa = aL + Y
	aM = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aM != d {
		v = aa
		w = aM
		goto al
	}
	ab = aa
n:
	ac = ab
am:
	if ac == 0 {
		goto an
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cb&64 != 0 {
		e = ad
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = cc - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		e = ad
		goto d
	}
	aO = ad
ao:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e = aO
	goto d
z:
	ao = am
ap:
	l = ao
	goto h
aq:
	bO = *(*int32)(unsafe.Add(a, uint32(F)+104))
	ao = bO
	goto ap
B:
	l = 0
	goto h
C:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bN != 1 {
		goto aq
	}
	goto D
ad:
	H = l + 17
	r = aq
	I = 6
	s = ar
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	as = 0
	if base.B2i32(J == as)|base.B2i32(I == as) != 0 {
		L = r
		N = s
		goto i
	}
	if s != J {
		goto as
	}
at:
	K = 1
	at = r + K
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if au != 0 {
		H = H + K
		r = at
		I = I - K
		s = au
		goto ar
	}
	av = at
	goto ae
as:
	m.StepsLeft = b - 1
	bP = Fn10497(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bQ = Fn10497(m, J)
	a = m.M
	b = m.StepsLeft
	if bP != bQ {
		L = r
		N = s
		goto i
	}
	goto at
ag:
	S = 1
	aB = ay - S
	if aB != 0 {
		Q = Q + S
		R = R + S
		ay = aB
		goto af
	}
	T = P
	goto k
p:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cn&64 != 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = co - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
q:
	cq = 12724308
	aZ = *(*int32)(unsafe.Add(a, _consts[308]))
	*(*int32)(unsafe.Add(a, _consts[308])) = 0
	cr = 12724304
	a0 = *(*int32)(unsafe.Add(a, _consts[309]))
	*(*int32)(unsafe.Add(a, _consts[309])) = 8683458
	m.StepsLeft = b - 1
	f = Fn9562(m, q, D, 1)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a1 = f + 17
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	a2 = Fn4501(m, k+36, a1, ct-1)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto au
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	cz = Fn4501(m, k+80, a1, cy-1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[308])) = aZ
	*(*int32)(unsafe.Add(a, _consts[309])) = a0
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = cA & 64
	if cz != 0 {
		goto av
	}
	if a4 != 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = cD - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
r:
	if 7 <= uint32(l3-9) {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
an:
	aP = k + 80
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQ == 0 {
		goto ay
	}
	ae = aQ
az:
	af = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(af+(cg|ae)<<2)))
	if aR == -1 {
		goto s
	}
	ag = aR + af
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if aS == d {
		ai = ag
		goto t
	}
	x = ag
	y = aS
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(ch != ae) != 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aT != ci {
		goto u
	}
	m.StepsLeft = b - 1
	cj = Fn10583(m, y+16, d+16, aT)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		ai = x
		goto t
	}
u:
	aU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aU == -1 {
		goto s
	}
	ah = aU + af
	aV = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if aV != d {
		x = ah
		y = aV
		goto aA
	}
	ai = ah
t:
	aW = ai
aB:
	if aW == 0 {
		goto p
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ck&64 != 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = cl - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
v:
	goto e
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aF = Fn4501(m, V, d+17, b2-1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(aF)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b3&64 != 0 {
		e = W
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG == 0 {
		aO = W
		goto ao
	}
	e = W
	goto d
aj:
	m.StepsLeft = b - 1
	b5 = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = b6
	goto ak
m:
	ac = 0
	goto am
ay:
	m.StepsLeft = b - 1
	ce = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = cf
	goto az
s:
	aW = 0
	goto aB
au:
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, _consts[308])) = aZ
	*(*int32)(unsafe.Add(a, _consts[309])) = a0
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cv&64 != 0 {
		goto w
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = cw - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
w:
	if 6 < uint32(l3-9) {
		e = cu
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
av:
	if a4 != 0 {
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = cB - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto e
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	a7 = 8636811
	if l3 == 16 {
		goto aC
	}
	a8 = 8762000
aD:
	if l3 == 8 {
		goto aE
	}
	a9 = a8
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8456293, c)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto ax
aC:
	a8 = a7
	goto aD
aE:
	a9 = a7
	goto aF
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if cK != 0 {
		goto aG
	}
	bb = 32768
aH:
	aj = e + 4
	z = e
	A = cI
	B = cJ&511 | bb
	goto g
aG:
	bb = 40960
	goto aH
aa:
	bc = 57344
	goto ab
E:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(z)+104)))
	ak = cO
	goto F
G:
	h = B
	goto H
Y:
	m.StepsLeft = b - 1
	bm = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bm
	g = 4
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = g
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = g
	al = -1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	bo = c + 224
	m.StepsLeft = b - 1
	c3 = Fn4551(m, bm, bo)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = c + 208
	m.StepsLeft = b - 1
	c6 = Fn4551(m, c5, bp)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = c + 192
	m.StepsLeft = b - 1
	c9 = Fn4551(m, c8, bq)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = c + 176
	m.StepsLeft = b - 1
	dc = Fn4551(m, db, br)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = c + 160
	m.StepsLeft = b - 1
	df = Fn4551(m, de, bs)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = c + 144
	m.StepsLeft = b - 1
	di = Fn4551(m, dh, bt)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = c + 128
	m.StepsLeft = b - 1
	dl = Fn4551(m, dk, bu)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = c + 112
	m.StepsLeft = b - 1
	do = Fn4551(m, dn, bv)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = c + 96
	m.StepsLeft = b - 1
	dr = Fn4551(m, dq, bw)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = c + 80
	m.StepsLeft = b - 1
	du = Fn4551(m, dt, bx)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = c - -64
	m.StepsLeft = b - 1
	dx = Fn4551(m, dw, by)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = c + 48
	m.StepsLeft = b - 1
	dA = Fn4551(m, dz, bz)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = c + 32
	m.StepsLeft = b - 1
	dD = Fn4551(m, dC, bA)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dG = Fn4544(m, dF, 8401530, 3, bo)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dJ = Fn4544(m, dI, 8481847, 3, bp)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dM = Fn4544(m, dL, 8563585, 4, bq)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dP = Fn4544(m, dO, 8514462, 5, br)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dS = Fn4544(m, dR, 8575442, 3, bs)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dV = Fn4544(m, dU, 8576199, 3, bt)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dY = Fn4544(m, dX, 8401529, 4, bu)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d1 = Fn4544(m, d0, 8532417, 4, bv)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d4 = Fn4544(m, d3, 8551367, 5, bw)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d7 = Fn4544(m, d6, 8551203, 5, bx)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ea = Fn4544(m, d9, 8551357, 5, by)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ed = Fn4544(m, ec, 8532199, 7, bz)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	eg = Fn4544(m, ef, 8444601, 6, bA)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
W:
	if h&61440 == 40960 {
		goto aI
	}
	bl = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	goto b
V:
	if h&61440 == 16384 {
		goto aK
	}
	bk = 2
aL:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bk
	goto b
U:
	if h&61440 == 32768 {
		goto aM
	}
	bj = 2
aN:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bj
	goto b
T:
	bg = 2
	if h&1 != 0 {
		goto aO
	}
	bh = bg
aP:
	if h&61440 == 16384 {
		goto aQ
	}
	bi = bh
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bi
	goto b
S:
	if h&4 != 0 {
		goto aS
	}
	bf = 2
aT:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bf
	goto b
R:
	bd = 2
	if h&bd != 0 {
		goto aU
	}
	be = bd
aV:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = be
	goto b
Q:
	C = h & 61440
	if C == 40960 {
		goto aW
	}
	if C != 32768 {
		goto aX
	}
	m.StepsLeft = b - 1
	u = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(cW)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1701603686
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto b
aW:
	m.StepsLeft = b - 1
	t = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1802398060
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8, 8688224, c+16)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+23)) = uint8(cZ)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	c0 = *(*int32)(unsafe.Add(a, _consts[310]))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c0
	c1 = *(*int32)(unsafe.Add(a, _consts[311]))
	*(*int32)(unsafe.Add(a, uint32(p)+19)) = c1
	goto b
aX:
	if C != 16384 {
		goto aY
	}
	m.StepsLeft = b - 1
	o = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+19)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	cT = int32(*(*uint16)(unsafe.Add(a, _consts[312])))
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[313])))
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(cU)
	goto b
aU:
	be = 3
	goto aV
aS:
	bf = 3
	goto aT
aO:
	bh = 3
	goto aP
aQ:
	bi = bg
	goto aR
aM:
	bj = 3
	goto aN
aK:
	bk = 3
	goto aL
aI:
	bl = 3
	goto aJ
}
