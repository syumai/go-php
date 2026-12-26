package p18

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p17"
	"unsafe"
)

func Fn473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cI, c, cJ, G, cK, H, cL, bD, I, cM, az, k, bE, bF, bG, bH int32
	var aA, bI, bJ, bK, aB, bL, bM, cN, s, i, aC, bN, bO, cO, f, e int32
	var l, aD, J, aE, aF, aG, K, bP, L, N, bQ, aH, aI, bR, bS, aJ int32
	var O, aK, aL, aM, P, bT, Q, R, bU, aN, aO, bV, bW, aP, S, aQ int32
	var aR, aS, T, bX, U, V, bY, aT, aU, bZ, b0, aV, W, aW, aX, aY int32
	var X, b1, Y, Z, b2, aZ, a0, b3, b4, b5, a1, aa, cP, ab, a2, b6 int32
	var cQ, cR, a3, a4, b7, b8, a5, ac, a6, a7, a8, ad, b9, ae, af, ca int32
	var a9, ba, cb, cc, bb, ag, bc, bd, be, ah, cd, ai, aj, ce, bf, bg int32
	var cf, cg, cS, bh, n, t, ch, ci, cT, o, p, bi, ak, bj, bk, bl int32
	var al, cj, am, an, ck, cU, cV, bm, bn, cl, cm, ao, cW, u, cn, co int32
	var v, cX, w, cp, cq, x, cY, y, cr, cs, ct, z, cZ, cu, j, g int32
	var h, c0, ap, bo, c1, cv, cw, cx, bp, bq, aq, q, r, ar, cy, c2 int32
	var cz, br, A, bs, as, bt, bu, bv, at, cA, au, av, B, C, cB, cC int32
	var D, E, F, aw, cD, bw, ax, bx, by, ay, c3, c4, bz, bA, cE, cF int32
	var c5, c6, bB, bC, cG, cH, d int32
	_, _, _, _ = cQ, cU, c3, c5
	cI = m.G0
	c = cI - 192
	m.G0 = c
	if l1&3 == 0 {
		k = l1
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if cJ != 0 {
		goto z
	}
	i = l1 - l1
A:
	aC = int32(*(*uint8)(unsafe.Add(b, _consts[0])))
	if l0 == 0 {
		goto B
	}
	bN = 2
	if uint32(aC&255) < uint32(bN) {
		bO = bN
		goto C
	}
B:
	if aC&1 != 0 {
		goto D
	}
	bO = aC
C:
	cO = bO | 1
	*(*uint8)(unsafe.Add(b, _consts[0])) = uint8(cO)
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if l != 0 {
		goto g
	}
	if f != 1 {
		goto g
	}
	aD = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if J == 0 {
		L = aD
		N = J
		goto h
	}
	if J != aD&255 {
		L = aD
		N = J
		goto h
	}
	aE = l1 + 1
	aF = 8566002
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if K == 0 {
		L = aG
		N = K
		goto h
	}
	bP = 1
	if K == aG&255 {
		aE = aE + bP
		aF = aF + bP
		goto E
	}
	L = aG
	N = K
h:
	if N-L&255 != 0 {
		goto g
	}
	bQ = 11
	if l0 == 0 {
		d = bQ
		goto a
	}
	aH = l0
	aI = 8488329
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	*(*uint8)(unsafe.Add(b, uint32(aH))) = uint8(bR)
	bS = 1
	if bR != 0 {
		aH = aH + bS
		aI = aI + bS
		goto F
	}
	d = bQ
a:
	m.G0 = c + 192
	m.StepsLeft = a
	return d
d:
	i = s - l1
	goto A
c:
	bE = k + -5
	bF = k + -4
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = 4
	bH = bE + bG
	aA = bF + bG
	bI = *(*int32)(unsafe.Add(b, uint32(aA)))
	bJ = -2139062144
	if (16843008-bI|bI)&bJ == bJ {
		bE = bH
		bF = aA
		goto G
	}
	bK = bH
	aB = aA
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = 1
	bM = bK + bL
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if cN != 0 {
		bK = bM
		aB = aB + bL
		goto H
	}
	s = bM
	goto d
z:
	G = l1 + 1
	if G&3 == 0 {
		k = G
		goto c
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if cK == 0 {
		s = G
		goto d
	}
	H = l1 + 2
	if H&3 == 0 {
		k = H
		goto c
	}
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if cL == 0 {
		s = H
		goto d
	}
	bD = 3
	I = l1 + bD
	if I&bD == 0 {
		k = I
		goto c
	}
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if cM == 0 {
		s = I
		goto d
	}
	az = l1 + 4
	if az&3 != 0 {
		s = az
		goto d
	}
	k = az
	goto c
r:
	if f != 1 {
		goto s
	}
	bi = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ak == 0 {
		am = bi
		an = ak
		goto i
	}
	if ak != bi&255 {
		am = bi
		an = ak
		goto i
	}
	bj = l1 + 1
	bk = 8565693
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(bj))))
	if al == 0 {
		am = bl
		an = al
		goto i
	}
	cj = 1
	if al == bl&255 {
		bj = bj + cj
		bk = bk + cj
		goto I
	}
	am = bl
	an = al
i:
	if an-am&255 != 0 {
		goto s
	}
	ck = 14
	if l0 == 0 {
		d = ck
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	cU = Fn7182(m, c+64, 120, 8519794, c)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto f
	}
	bm = l0
	bn = c + 64
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	*(*uint8)(unsafe.Add(b, uint32(bm))) = uint8(cl)
	cm = 1
	if cl != 0 {
		bm = bm + cm
		bn = bn + cm
		goto J
	}
	d = ck
	goto a
D:
	a5 = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ac == 0 {
		ae = a5
		af = ac
		goto j
	}
	if ac != a5&255 {
		ae = a5
		af = ac
		goto j
	}
	a6 = l1 + 1
	a7 = 8567661
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if ad == 0 {
		ae = a8
		af = ad
		goto j
	}
	b9 = 1
	if ad == a8&255 {
		a6 = a6 + b9
		a7 = a7 + b9
		goto K
	}
	ae = a8
	af = ad
j:
	if af-ae&255 != 0 {
		goto L
	}
	ca = 3
	if l0 == 0 {
		d = ca
		goto a
	}
	a9 = l0
	ba = 8566263
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	*(*uint8)(unsafe.Add(b, uint32(a9))) = uint8(cb)
	cc = 1
	if cb != 0 {
		a9 = a9 + cc
		ba = ba + cc
		goto M
	}
	d = ca
	goto a
g:
	aJ = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if O == 0 {
		Q = aJ
		R = O
		goto k
	}
	if O != aJ&255 {
		Q = aJ
		R = O
		goto k
	}
	aK = l1 + 1
	aL = 8567661
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if P == 0 {
		Q = aM
		R = P
		goto k
	}
	bT = 1
	if P == aM&255 {
		aK = aK + bT
		aL = aL + bT
		goto N
	}
	Q = aM
	R = P
k:
	if R-Q&255 != 0 {
		goto O
	}
	bU = 9
	if l0 == 0 {
		d = bU
		goto a
	}
	aN = l0
	aO = 8566257
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	*(*uint8)(unsafe.Add(b, uint32(aN))) = uint8(bV)
	bW = 1
	if bV != 0 {
		aN = aN + bW
		aO = aO + bW
		goto P
	}
	d = bU
	goto a
O:
	aP = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if S == 0 {
		U = aP
		V = S
		goto l
	}
	if S != aP&255 {
		U = aP
		V = S
		goto l
	}
	aQ = l1 + 1
	aR = 8565773
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if T == 0 {
		U = aS
		V = T
		goto l
	}
	bX = 1
	if T == aS&255 {
		aQ = aQ + bX
		aR = aR + bX
		goto Q
	}
	U = aS
	V = T
l:
	if V-U&255 != 0 {
		goto R
	}
	bY = 9
	if l0 == 0 {
		d = bY
		goto a
	}
	aT = l0
	aU = 8568088
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	*(*uint8)(unsafe.Add(b, uint32(aT))) = uint8(bZ)
	b0 = 1
	if bZ != 0 {
		aT = aT + b0
		aU = aU + b0
		goto S
	}
	d = bY
	goto a
R:
	aV = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if W == 0 {
		Y = aV
		Z = W
		goto m
	}
	if W != aV&255 {
		Y = aV
		Z = W
		goto m
	}
	aW = l1 + 1
	aX = 8564907
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if X == 0 {
		Y = aY
		Z = X
		goto m
	}
	b1 = 1
	if X == aY&255 {
		aW = aW + b1
		aX = aX + b1
		goto T
	}
	Y = aY
	Z = X
m:
	if Z-Y&255 != 0 {
		goto U
	}
	b2 = 17
	if l0 == 0 {
		d = b2
		goto a
	}
	aZ = l0
	a0 = 8466705
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	*(*uint8)(unsafe.Add(b, uint32(aZ))) = uint8(b3)
	b4 = 1
	if b3 != 0 {
		aZ = aZ + b4
		a0 = a0 + b4
		goto V
	}
	d = b2
	goto a
U:
	if 2 <= uint32(i) {
		goto W
	}
	a1 = i
	aa = l1
X:
	if a1 != 0 {
		goto Y
	}
	o = 0
	p = aa
	goto r
t:
	if b6&255 != 39 {
		o = ab
		p = a2
		goto r
	}
	if l0 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = a2 + 1
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = ab + -2
	m.StepsLeft = a - 1
	cQ = Fn7182(m, c+64, 120, 8565275, c+48)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto f
	}
	a3 = l0
	a4 = c + 64
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	*(*uint8)(unsafe.Add(b, uint32(a3))) = uint8(b7)
	b8 = 1
	if b7 != 0 {
		a3 = a3 + b8
		a4 = a4 + b8
		goto aa
	}
Z:
	d = ab + 6
	goto a
W:
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if b5 != 34 {
		ab = i
		a2 = l1
		b6 = b5
		goto t
	}
	a1 = i + -2
	aa = l1 + 1
	goto X
Y:
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	ab = a1
	a2 = aa
	b6 = cP
	goto t
f:
	m.StepsLeft = a
	return 0
L:
	bb = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ag == 0 {
		ai = bb
		aj = ag
		goto n
	}
	if ag != bb&255 {
		ai = bb
		aj = ag
		goto n
	}
	bc = l1 + 1
	bd = 8565773
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if ah == 0 {
		ai = be
		aj = ah
		goto n
	}
	cd = 1
	if ah == be&255 {
		bc = bc + cd
		bd = bd + cd
		goto ab
	}
	ai = be
	aj = ah
n:
	if aj-ai&255 != 0 {
		goto ac
	}
	ce = 9
	if l0 == 0 {
		d = ce
		goto a
	}
	bf = l0
	bg = 8568088
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(bg))))
	*(*uint8)(unsafe.Add(b, uint32(bf))) = uint8(cf)
	cg = 1
	if cf != 0 {
		bf = bf + cg
		bg = bg + cg
		goto ad
	}
	d = ce
	goto a
ac:
	if uint32(i) < 2 {
		bh = l1
		n = i
		goto u
	}
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if cS != 34 {
		bh = l1
		n = i
		goto u
	}
	bh = l1 + 1
	n = i + -2
u:
	if l0 == 0 {
		d = n
		goto a
	}
	t = 0
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == t {
		goto af
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(bh+t))))
	if ch == 39 {
		goto ag
	}
	ci = ch
ah:
	*(*uint8)(unsafe.Add(b, uint32(l0+t))) = uint8(ci)
	t = t + 1
	goto ae
af:
	cT = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+n))) = uint8(cT)
	d = n
	goto a
ag:
	ci = 34
	goto ah
s:
	ao = 0
	if e&3 == ao {
		goto v
	}
	if f == 0 {
		goto v
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cW != 10 {
		goto ai
	}
	q = e
	r = f
e:
	ar = q
	cy = r
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if c2 != 10 {
		goto ak
	}
	br = ar
al:
	if br != 0 {
		goto am
	}
	A = f
an:
	if A == 0 {
		ax = o
		bx = e
		by = p
		ay = ao
		goto w
	}
	bs = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if as == 0 {
		au = bs
		av = as
		goto o
	}
	if as != bs&255 {
		au = bs
		av = as
		goto o
	}
	bt = l1 + 1
	bu = 8565860
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if at == 0 {
		au = bv
		av = at
		goto o
	}
	cA = 1
	if at == bv&255 {
		bt = bt + cA
		bu = bu + cA
		goto ao
	}
	au = bv
	av = at
o:
	if av-au&255 != 0 {
		goto ap
	}
	if l != 34 {
		goto aq
	}
	B = 20
	C = 8472316
p:
	cB = e + 1
	cC = A + -1
	if cC == 0 {
		ax = B
		bx = cB
		by = C
		ay = ao
		goto w
	}
	D = B
	E = cC
	F = cB
	aw = C
x:
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(F+E+-1))))
	if cD == 39 {
		goto ar
	}
	if cD != 34 {
		bw = E
		goto as
	}
ar:
	bw = E + -1
as:
	if 34 <= uint32(bw) {
		goto at
	}
	ax = D
	bx = F
	by = aw
	ay = bw
w:
	if l0 == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = bx
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ay
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = by
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = ax
	m.StepsLeft = a - 1
	c3 = Fn7182(m, c+64, 120, 8565263, c+16)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto f
	}
	bz = l0
	bA = c + 64
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(bA))))
	*(*uint8)(unsafe.Add(b, uint32(bz))) = uint8(cE)
	cF = 1
	if cE != 0 {
		bz = bz + cF
		bA = bA + cF
		goto av
	}
au:
	d = ay + ax + 3
	goto a
at:
	if l0 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = F
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 30
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = aw
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = D
	m.StepsLeft = a - 1
	c5 = Fn7182(m, c+64, 120, 8566707, c+32)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto f
	}
	bB = l0
	bC = c + 64
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(bC))))
	*(*uint8)(unsafe.Add(b, uint32(bB))) = uint8(cG)
	cH = 1
	if cG != 0 {
		bB = bB + cH
		bC = bC + cH
		goto ax
	}
aw:
	d = D + 36
	goto a
q:
	br = 0
	goto al
b:
	if j == 0 {
		goto q
	}
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if c0 == 10 {
		bq = g
		aq = h
		goto y
	}
	if uint32(h) < 4 {
		bq = g
		aq = h
		goto y
	}
	ap = g
	bo = h
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(ap)))
	cv = c1 ^ 168430090
	cw = -2139062144
	if (16843008-cv|cv)&cw != cw {
		q = ap
		r = bo
		goto e
	}
	cx = ap + 4
	bp = bo + -4
	if 3 < uint32(bp) {
		ap = cx
		bo = bp
		goto ay
	}
	bq = cx
	aq = bp
y:
	if aq == 0 {
		goto q
	}
	q = bq
	r = aq
	goto e
v:
	j = base.B2i32(f != ao)
	g = e
	h = f
	goto b
ai:
	u = f + -1
	cn = 0
	co = base.B2i32(u != cn)
	v = e + 1
	if v&3 == cn {
		j = co
		g = v
		h = u
		goto b
	}
	if u == 0 {
		j = co
		g = v
		h = u
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if cX == 10 {
		q = v
		r = u
		goto e
	}
	w = f + -2
	cp = 0
	cq = base.B2i32(w != cp)
	x = e + 2
	if x&3 == cp {
		j = cq
		g = x
		h = w
		goto b
	}
	if w == 0 {
		j = cq
		g = x
		h = w
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if cY == 10 {
		q = x
		r = w
		goto e
	}
	y = f + -3
	cr = 0
	cs = base.B2i32(y != cr)
	ct = 3
	z = e + ct
	if z&ct == cr {
		j = cs
		g = z
		h = y
		goto b
	}
	if y == 0 {
		j = cs
		g = z
		h = y
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if cZ == 10 {
		q = z
		r = y
		goto e
	}
	cu = f + -4
	j = base.B2i32(cu != 0)
	g = e + 4
	h = cu
	goto b
ak:
	cz = cy + -1
	if cz != 0 {
		ar = ar + 1
		cy = cz
		goto aj
	}
	goto q
am:
	A = br - e
	goto an
ap:
	if l == 39 {
		B = o
		C = p
		goto p
	}
	if l != 34 {
		D = o
		E = A
		F = e
		aw = p
		goto x
	}
	B = o
	C = p
	goto p
aq:
	if l != 39 {
		D = o
		E = A
		F = e
		aw = p
		goto x
	}
	B = 20
	C = 8472295
	goto p
}
func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bE, dO, e, a1, a2, bF, bG, bH, bI, bJ, bK, w, dP, aC, dQ, aD int32
	var dR, aE, dS, a3, E, bL, bM, bN, bO, a4, bP, bQ, bR, a5, bS, bT int32
	var dT, U, F, dU, dV, c, f, bU, dW, V, bV, bW, W, dX, X, bX int32
	var bY, Y, dY, Z, bZ, b0, b1, aa, dZ, b2, y, h, i, d0, aF, a6 int32
	var d1, b3, b4, b5, a7, a8, aG, G, H, aH, b6, d2, b7, ab, b8, d3 int32
	var d, b9, d4, ac, ca, cb, ad, d5, ae, cc, cd, af, d6, ag, ce, cf int32
	var cg, ah, d7, ch, z, j, k, d8, aI, a9, d9, ci, cj, ck, ba, bb int32
	var aJ, I, J, aK, cl, ea, cm, A, cn, eb, ai, co, cp, aj, ec, ak int32
	var cq, cr, al, ed, am, cs, ct, cu, an, ee, cv, B, l, n, ef, aL int32
	var bc, eg, cw, cx, cy, bd, be, aM, K, L, aN, cz, eh, cA, aO, cB int32
	var ei, ej, ek, el, cC, em, cD, bf, bg, cE, cF, cG, cH, cI, cJ, en int32
	var cK, eo, ep, eq, bh, bi, cL, o, bj, p, g, q, cM, er, ao, cN int32
	var cO, ap, es, aq, cP, cQ, ar, et, as, cR, cS, at, eu, cT, C, r int32
	var s, ev, aP, bk, ew, cU, cV, cW, bl, bm, aQ, N, O, aR, cX, ex int32
	var cY, P, cZ, ey, au, c0, c1, av, ez, aw, c2, c3, ax, eA, ay, c4 int32
	var c5, az, eB, c6, D, t, u, eC, aS, bn, eD, c7, c8, c9, bo, bp int32
	var aT, Q, R, aU, da, eE, db, S, bq, br, dc, dd, de, df, dg, dh int32
	var eF, di, eG, aV, bs, bt, bu, dj, dk, dl, dm, dn, do, eH, dp, eI int32
	var dq, eJ, dr, bv, ds, eK, bw, dt, aW, eL, eM, du, eN, eO, bx, eP int32
	var eQ, dv, aA, by, dw, x, eR, eS, eT, dx, eU, eV, dy, eW, aX, eX int32
	var aY, eY, dz, aZ, eZ, bz, T, dA, dB, dC, dD, bA, dE, dF, dG, bB int32
	var dH, dI, e0, aB, bC, dJ, a0, e1, bD, e2, e3, dK, e4, dL, e5, e6 int32
	var v, dM, dN int32
	var e7 int64
	_, _ = eS, eU
	bE = 0
	dO = m.G0
	e = dO - 32
	m.G0 = e
	a1 = l1
	a2 = 8550472
	bF = 5
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if bG != bH {
		goto Q
	}
	bI = 1
	bJ = bF + -1
	if bJ != 0 {
		a1 = a1 + bI
		a2 = a2 + bI
		bF = bJ
		goto P
	}
	bK = bE
R:
	if bK != 0 {
		v = bE
		goto b
	}
	w = l1 + 5
	if w&3 == 0 {
		E = w
		goto h
	}
	dP = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if dP != 0 {
		goto S
	}
	F = w - w
T:
	if uint32(F) < 2 {
		c = w
		f = F
		goto q
	}
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if dU != 47 {
		c = w
		f = F
		goto q
	}
	dV = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+6)))
	if dV != 47 {
		c = w
		f = F
		goto q
	}
	c = l1 + 7
	f = F + -2
q:
	bU = 0
	if c&3 == bU {
		goto x
	}
	if f == 0 {
		goto x
	}
	dW = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dW != 44 {
		goto U
	}
	G = c
	H = f
i:
	aH = G
	b6 = H
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if d2 != 44 {
		goto W
	}
	ab = aH
X:
	if ab != 0 {
		goto Y
	}
	b8 = 0
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8527753, b8)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	v = b8
b:
	m.G0 = e + 32
	m.StepsLeft = a
	return v
Q:
	bK = bG - bH
	goto R
j:
	F = U - w
	goto T
h:
	bL = E + -5
	bM = E + -4
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = 4
	bO = bL + bN
	a4 = bM + bN
	bP = *(*int32)(unsafe.Add(b, uint32(a4)))
	bQ = -2139062144
	if (16843008-bP|bP)&bQ == bQ {
		bL = bO
		bM = a4
		goto Z
	}
	bR = bO
	a5 = a4
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bS = 1
	bT = bR + bS
	dT = int32(*(*uint8)(unsafe.Add(b, uint32(a5))))
	if dT != 0 {
		bR = bT
		a5 = a5 + bS
		goto aa
	}
	U = bT
	goto j
S:
	aC = l1 + 6
	if aC&3 == 0 {
		E = aC
		goto h
	}
	dQ = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if dQ == 0 {
		U = aC
		goto j
	}
	aD = l1 + 7
	if aD&3 == 0 {
		E = aD
		goto h
	}
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if dR == 0 {
		U = aD
		goto j
	}
	aE = l1 + 8
	if aE&3 == 0 {
		E = aE
		goto h
	}
	dS = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if dS == 0 {
		U = aE
		goto j
	}
	a3 = l1 + 9
	if a3&3 != 0 {
		U = a3
		goto j
	}
	E = a3
	goto h
Y:
	if ab == c {
		goto ab
	}
	d = ab - c
	b9 = 0
	if c&3 == b9 {
		goto y
	}
	if d == 0 {
		goto y
	}
	d4 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if d4 != 59 {
		goto ac
	}
	I = c
	J = d
k:
	aK = I
	cl = J
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ea = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if ea != 59 {
		goto ae
	}
	A = aK
af:
	cn = 0
	if c&3 == cn {
		goto z
	}
	if d == 0 {
		goto z
	}
	eb = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if eb != 47 {
		goto ag
	}
	K = c
	L = d
l:
	aN = K
	cz = L
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eh = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if eh != 47 {
		goto ai
	}
	aO = aN
aj:
	if A|aO != 0 {
		goto ak
	}
	cB = 0
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8484130, cB)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	v = cB
	goto b
r:
	ab = 0
	goto X
c:
	if y == 0 {
		goto r
	}
	d0 = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if d0 == 44 {
		a8 = h
		aG = i
		goto A
	}
	if uint32(i) < 4 {
		a8 = h
		aG = i
		goto A
	}
	aF = h
	a6 = i
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d1 = *(*int32)(unsafe.Add(b, uint32(aF)))
	b3 = d1 ^ 741092396
	b4 = -2139062144
	if (16843008-b3|b3)&b4 != b4 {
		G = aF
		H = a6
		goto i
	}
	b5 = aF + 4
	a7 = a6 + -4
	if 3 < uint32(a7) {
		aF = b5
		a6 = a7
		goto al
	}
	a8 = b5
	aG = a7
A:
	if aG == 0 {
		goto r
	}
	G = a8
	H = aG
	goto i
x:
	y = base.B2i32(f != bU)
	h = c
	i = f
	goto c
U:
	V = f + -1
	bV = 0
	bW = base.B2i32(V != bV)
	W = c + 1
	if W&3 == bV {
		y = bW
		h = W
		i = V
		goto c
	}
	if V == 0 {
		y = bW
		h = W
		i = V
		goto c
	}
	dX = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if dX == 44 {
		G = W
		H = V
		goto i
	}
	X = f + -2
	bX = 0
	bY = base.B2i32(X != bX)
	Y = c + 2
	if Y&3 == bX {
		y = bY
		h = Y
		i = X
		goto c
	}
	if X == 0 {
		y = bY
		h = Y
		i = X
		goto c
	}
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if dY == 44 {
		G = Y
		H = X
		goto i
	}
	Z = f + -3
	bZ = 0
	b0 = base.B2i32(Z != bZ)
	b1 = 3
	aa = c + b1
	if aa&b1 == bZ {
		y = b0
		h = aa
		i = Z
		goto c
	}
	if Z == 0 {
		y = b0
		h = aa
		i = Z
		goto c
	}
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if dZ == 44 {
		G = aa
		H = Z
		goto i
	}
	b2 = f + -4
	y = base.B2i32(b2 != 0)
	h = c + 4
	i = b2
	goto c
W:
	b7 = b6 + -1
	if b7 != 0 {
		aH = aH + 1
		b6 = b7
		goto V
	}
	goto r
a:
	m.StepsLeft = a
	return 0
B:
	m.StepsLeft = a - 1
	Fn3478(m, e+8, 8552785, 6, bv)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bw = ds + -1
	dt = ab + 1
	if bv == 0 {
		goto am
	}
	m.StepsLeft = a - 1
	aW = Fn570(m, dt, bw, 1)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if aW != 0 {
		goto an
	}
	m.StepsLeft = a - 1
	Fn5095(m, e+8)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	du = 0
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8492449, du)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	v = du
	goto b
C:
	bv = 0
	ds = dr
	goto B
s:
	cL = f - d
	o = bh
	bj = A
	p = bi
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bj == 0 {
		goto D
	}
	if bj != p {
		goto D
	}
	g = p + 1
	q = o + -1
	cM = 0
	if g&3 == cM {
		goto E
	}
	if q == 0 {
		goto E
	}
	er = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if er != 61 {
		goto ap
	}
	N = g
	O = q
m:
	aR = N
	cX = O
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if ex != 61 {
		goto ar
	}
	P = aR
as:
	cZ = 0
	if g&3 == cZ {
		goto F
	}
	if q == 0 {
		goto F
	}
	ey = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ey != 59 {
		goto at
	}
	Q = g
	R = q
n:
	aU = Q
	da = R
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eE = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if eE != 59 {
		goto av
	}
	S = aU
aw:
	if P == 0 {
		goto ax
	}
	if S == 0 {
		goto G
	}
	if uint32(P) <= uint32(S) {
		goto G
	}
ax:
	if q != 6 {
		goto H
	}
	bq = g
	br = 8552785
	dc = 6
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dd = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	de = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	if dd != de {
		goto az
	}
	df = 1
	dg = dc + -1
	if dg != 0 {
		bq = bq + df
		br = br + df
		dc = dg
		goto ay
	}
	dh = 0
aA:
	if dh != 0 {
		goto H
	}
	bv = 1
	ds = cL
	goto B
ab:
	m.StepsLeft = a - 1
	ep = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 775
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = ep
	dr = f
	goto C
ak:
	m.StepsLeft = a - 1
	ej = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 775
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = ej
	if A != 0 {
		goto aB
	}
	m.StepsLeft = a - 1
	Fn3482(m, e+8, 8483051, 9, c, d)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bh = 0
	bi = c
	goto s
t:
	A = 0
	goto af
d:
	if z == 0 {
		goto t
	}
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if d8 == 59 {
		bb = j
		aJ = k
		goto I
	}
	if uint32(k) < 4 {
		bb = j
		aJ = k
		goto I
	}
	aI = j
	a9 = k
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d9 = *(*int32)(unsafe.Add(b, uint32(aI)))
	ci = d9 ^ 993737531
	cj = -2139062144
	if (16843008-ci|ci)&cj != cj {
		I = aI
		J = a9
		goto k
	}
	ck = aI + 4
	ba = a9 + -4
	if 3 < uint32(ba) {
		aI = ck
		a9 = ba
		goto aC
	}
	bb = ck
	aJ = ba
I:
	if aJ == 0 {
		goto t
	}
	I = bb
	J = aJ
	goto k
y:
	z = base.B2i32(d != b9)
	j = c
	k = d
	goto d
ac:
	ac = d + -1
	ca = 0
	cb = base.B2i32(ac != ca)
	ad = c + 1
	if ad&3 == ca {
		z = cb
		j = ad
		k = ac
		goto d
	}
	if ac == 0 {
		z = cb
		j = ad
		k = ac
		goto d
	}
	d5 = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if d5 == 59 {
		I = ad
		J = ac
		goto k
	}
	ae = d + -2
	cc = 0
	cd = base.B2i32(ae != cc)
	af = c + 2
	if af&3 == cc {
		z = cd
		j = af
		k = ae
		goto d
	}
	if ae == 0 {
		z = cd
		j = af
		k = ae
		goto d
	}
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if d6 == 59 {
		I = af
		J = ae
		goto k
	}
	ag = d + -3
	ce = 0
	cf = base.B2i32(ag != ce)
	cg = 3
	ah = c + cg
	if ah&cg == ce {
		z = cf
		j = ah
		k = ag
		goto d
	}
	if ag == 0 {
		z = cf
		j = ah
		k = ag
		goto d
	}
	d7 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if d7 == 59 {
		I = ah
		J = ag
		goto k
	}
	ch = d + -4
	z = base.B2i32(ch != 0)
	j = c + 4
	k = ch
	goto d
ae:
	cm = cl + -1
	if cm != 0 {
		aK = aK + 1
		cl = cm
		goto ad
	}
	goto t
u:
	aO = 0
	goto aj
e:
	if B == 0 {
		goto u
	}
	ef = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ef == 47 {
		be = l
		aM = n
		goto J
	}
	if uint32(n) < 4 {
		be = l
		aM = n
		goto J
	}
	aL = l
	bc = n
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eg = *(*int32)(unsafe.Add(b, uint32(aL)))
	cw = eg ^ 791621423
	cx = -2139062144
	if (16843008-cw|cw)&cx != cx {
		K = aL
		L = bc
		goto l
	}
	cy = aL + 4
	bd = bc + -4
	if 3 < uint32(bd) {
		aL = cy
		bc = bd
		goto aD
	}
	be = cy
	aM = bd
J:
	if aM == 0 {
		goto u
	}
	K = be
	L = aM
	goto l
z:
	B = base.B2i32(d != cn)
	l = c
	n = d
	goto e
ag:
	ai = d + -1
	co = 0
	cp = base.B2i32(ai != co)
	aj = c + 1
	if aj&3 == co {
		B = cp
		l = aj
		n = ai
		goto e
	}
	if ai == 0 {
		B = cp
		l = aj
		n = ai
		goto e
	}
	ec = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if ec == 47 {
		K = aj
		L = ai
		goto l
	}
	ak = d + -2
	cq = 0
	cr = base.B2i32(ak != cq)
	al = c + 2
	if al&3 == cq {
		B = cr
		l = al
		n = ak
		goto e
	}
	if ak == 0 {
		B = cr
		l = al
		n = ak
		goto e
	}
	ed = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if ed == 47 {
		K = al
		L = ak
		goto l
	}
	am = d + -3
	cs = 0
	ct = base.B2i32(am != cs)
	cu = 3
	an = c + cu
	if an&cu == cs {
		B = ct
		l = an
		n = am
		goto e
	}
	if am == 0 {
		B = ct
		l = an
		n = am
		goto e
	}
	ee = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if ee == 47 {
		K = an
		L = am
		goto l
	}
	cv = d + -4
	B = base.B2i32(cv != 0)
	l = c + 4
	n = cv
	goto e
ai:
	cA = cz + -1
	if cA != 0 {
		aN = aN + 1
		cz = cA
		goto ah
	}
	goto u
aB:
	if aO == 0 {
		goto K
	}
	if uint32(A) <= uint32(aO) {
		goto K
	}
	cC = A - c
	m.StepsLeft = a - 1
	Fn3482(m, e+8, 8483051, 9, c, cC)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bh = d - cC
	bi = A
	goto s
K:
	if d != 7 {
		goto L
	}
	if A != c {
		goto L
	}
	cD = 7
	bf = c
	bg = 8552784
	cE = cD
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(bg))))
	if cF != cG {
		goto aF
	}
	cH = 1
	cI = cE + -1
	if cI != 0 {
		bf = bf + cH
		bg = bg + cH
		cE = cI
		goto aE
	}
	cJ = 0
aG:
	if cJ == 0 {
		bh = cD
		bi = c
		goto s
	}
L:
	m.StepsLeft = a - 1
	Fn5095(m, e+8)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cK = 0
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8484130, cK)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	v = cK
	goto b
aF:
	cJ = cF - cG
	goto aG
D:
	if o == 0 {
		dr = cL
		goto C
	}
	m.StepsLeft = a - 1
	Fn5095(m, e+8)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	dq = 0
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8527778, dq)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	v = dq
	goto b
v:
	P = 0
	goto as
f:
	if C == 0 {
		goto v
	}
	ev = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ev == 61 {
		bm = r
		aQ = s
		goto M
	}
	if uint32(s) < 4 {
		bm = r
		aQ = s
		goto M
	}
	aP = r
	bk = s
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ew = *(*int32)(unsafe.Add(b, uint32(aP)))
	cU = ew ^ 1027423549
	cV = -2139062144
	if (16843008-cU|cU)&cV != cV {
		N = aP
		O = bk
		goto m
	}
	cW = aP + 4
	bl = bk + -4
	if 3 < uint32(bl) {
		aP = cW
		bk = bl
		goto aH
	}
	bm = cW
	aQ = bl
M:
	if aQ == 0 {
		goto v
	}
	N = bm
	O = aQ
	goto m
E:
	C = base.B2i32(q != cM)
	r = g
	s = q
	goto f
ap:
	ao = o + -2
	cN = 0
	cO = base.B2i32(ao != cN)
	ap = p + 2
	if ap&3 == cN {
		C = cO
		r = ap
		s = ao
		goto f
	}
	if ao == 0 {
		C = cO
		r = ap
		s = ao
		goto f
	}
	es = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if es == 61 {
		N = ap
		O = ao
		goto m
	}
	aq = o + -3
	cP = 0
	cQ = base.B2i32(aq != cP)
	dM = 3
	ar = p + dM
	if ar&dM == cP {
		C = cQ
		r = ar
		s = aq
		goto f
	}
	if aq == 0 {
		C = cQ
		r = ar
		s = aq
		goto f
	}
	et = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if et == 61 {
		N = ar
		O = aq
		goto m
	}
	as = o + -4
	cR = 0
	cS = base.B2i32(as != cR)
	at = p + 4
	if at&3 == cR {
		C = cS
		r = at
		s = as
		goto f
	}
	if as == 0 {
		C = cS
		r = at
		s = as
		goto f
	}
	eu = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if eu == 61 {
		N = at
		O = as
		goto m
	}
	cT = o + -5
	C = base.B2i32(cT != 0)
	r = p + 5
	s = cT
	goto f
ar:
	cY = cX + -1
	if cY != 0 {
		aR = aR + 1
		cX = cY
		goto aq
	}
	goto v
w:
	S = 0
	goto aw
g:
	if D == 0 {
		goto w
	}
	eC = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if eC == 59 {
		bp = t
		aT = u
		goto N
	}
	if uint32(u) < 4 {
		bp = t
		aT = u
		goto N
	}
	aS = t
	bn = u
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eD = *(*int32)(unsafe.Add(b, uint32(aS)))
	c7 = eD ^ 993737531
	c8 = -2139062144
	if (16843008-c7|c7)&c8 != c8 {
		Q = aS
		R = bn
		goto n
	}
	c9 = aS + 4
	bo = bn + -4
	if 3 < uint32(bo) {
		aS = c9
		bn = bo
		goto aI
	}
	bp = c9
	aT = bo
N:
	if aT == 0 {
		goto w
	}
	Q = bp
	R = aT
	goto n
F:
	D = base.B2i32(q != cZ)
	t = g
	u = q
	goto g
at:
	au = o + -2
	c0 = 0
	c1 = base.B2i32(au != c0)
	av = p + 2
	if av&3 == c0 {
		D = c1
		t = av
		u = au
		goto g
	}
	if au == 0 {
		D = c1
		t = av
		u = au
		goto g
	}
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if ez == 59 {
		Q = av
		R = au
		goto n
	}
	aw = o + -3
	c2 = 0
	c3 = base.B2i32(aw != c2)
	dN = 3
	ax = p + dN
	if ax&dN == c2 {
		D = c3
		t = ax
		u = aw
		goto g
	}
	if aw == 0 {
		D = c3
		t = ax
		u = aw
		goto g
	}
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if eA == 59 {
		Q = ax
		R = aw
		goto n
	}
	ay = o + -4
	c4 = 0
	c5 = base.B2i32(ay != c4)
	az = p + 4
	if az&3 == c4 {
		D = c5
		t = az
		u = ay
		goto g
	}
	if ay == 0 {
		D = c5
		t = az
		u = ay
		goto g
	}
	eB = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if eB == 59 {
		Q = az
		R = ay
		goto n
	}
	c6 = o + -5
	D = base.B2i32(c6 != 0)
	t = p + 5
	u = c6
	goto g
av:
	db = da + -1
	if db != 0 {
		aU = aU + 1
		da = db
		goto au
	}
	goto w
G:
	aV = P - g
	if S != 0 {
		goto aJ
	}
	bs = q - aV
aK:
	if aV != 9 {
		goto aL
	}
	bt = g
	bu = 8483051
	dj = 9
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	if dk != dl {
		goto aN
	}
	dm = 1
	dn = dj + -1
	if dn != 0 {
		bt = bt + dm
		bu = bu + dm
		dj = dn
		goto aM
	}
	do = 0
aO:
	if do == 0 {
		goto aP
	}
aL:
	m.StepsLeft = a - 1
	Fn3482(m, e+8, g, aV, P+1, bs+-1)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
aP:
	dp = bs + aV
	o = q - dp
	bj = S
	p = g + dp
	goto ao
H:
	m.StepsLeft = a - 1
	Fn5095(m, e+8)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	di = 0
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8441534, di)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	v = di
	goto b
az:
	dh = dd - de
	goto aA
aJ:
	bs = S - P
	goto aK
aN:
	do = dk - dl
	goto aO
O:
	dw = 0
	m.StepsLeft = a - 1
	x = Fn593(m, dw, -1)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if x == 0 {
		goto aQ
	}
	m.StepsLeft = a - 1
	eS = Fn584(m, x, by, dv)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dx = 0
	m.StepsLeft = a - 1
	eU = Fn588(m, x, dx, dx, e+28)
	b = m.M
	a = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	dy = x + 58
	if l2&3 == 0 {
		T = l2
		goto o
	}
	eW = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if eW != 0 {
		goto aR
	}
	bC = l2 - l2
aS:
	dJ = 15
	if uint32(bC) < uint32(dJ) {
		goto aT
	}
	a0 = dJ
aU:
	if a0 == 0 {
		goto aV
	}
	base.MemoryCopy(m, dy, l2, a0)
aV:
	*(*int32)(unsafe.Add(b, uint32(x))) = 8643320
	e1 = 0
	*(*uint8)(unsafe.Add(b, uint32(dy+a0))) = uint8(e1)
	bD = *(*int32)(unsafe.Add(b, uint32(x)+4))
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if e2 != 114 {
		dK = dw
		goto aW
	}
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	dK = base.B2i32(e3 != 43)
aW:
	*(*int32)(unsafe.Add(b, uint32(bD)+8)) = dK
	e7 = *(*int64)(unsafe.Add(b, uint32(e)+8))
	*(*int64)(unsafe.Add(b, uint32(bD)+16)) = e7
	e4 = *(*int32)(unsafe.Add(b, uint32(e)+16))
	*(*int32)(unsafe.Add(b, uint32(bD)+24)) = e4
aQ:
	if aA == 0 {
		goto aX
	}
	dL = *(*int32)(unsafe.Add(b, uint32(aA)+4))
	if dL&64 != 0 {
		v = x
		goto b
	}
	if dL&128 == 0 {
		goto aY
	}
	m.StepsLeft = a - 1
	Fn7239(m, aA)
	b = m.M
	a = m.StepsLeft
	v = x
	goto b
am:
	m.StepsLeft = a - 1
	bx = Fn5426(m, dt, bw)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eQ = Fn279(m, bx, bx, bw)
	b = m.M
	a = m.StepsLeft
	dv = eQ
	aA = 0
	by = bx
	goto O
an:
	eO = *(*int32)(unsafe.Add(b, uint32(aW)+12))
	dv = eO
	aA = aW
	by = aW + 16
	goto O
p:
	bC = aB - l2
	goto aS
o:
	dA = T + -5
	dB = T + -4
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dC = 4
	dD = dA + dC
	bA = dB + dC
	dE = *(*int32)(unsafe.Add(b, uint32(bA)))
	dF = -2139062144
	if (16843008-dE|dE)&dF == dF {
		dA = dD
		dB = bA
		goto aZ
	}
	dG = dD
	bB = bA
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dH = 1
	dI = dG + dH
	e0 = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if e0 != 0 {
		dG = dI
		bB = bB + dH
		goto a0
	}
	aB = dI
	goto p
aR:
	aX = l2 + 1
	if aX&3 == 0 {
		T = aX
		goto o
	}
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if eX == 0 {
		aB = aX
		goto p
	}
	aY = l2 + 2
	if aY&3 == 0 {
		T = aY
		goto o
	}
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if eY == 0 {
		aB = aY
		goto p
	}
	dz = 3
	aZ = l2 + dz
	if aZ&dz == 0 {
		T = aZ
		goto o
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if eZ == 0 {
		aB = aZ
		goto p
	}
	bz = l2 + 4
	if bz&3 != 0 {
		aB = bz
		goto p
	}
	T = bz
	goto o
aT:
	a0 = bC
	goto aU
aX:
	m.StepsLeft = a - 1
	Fn5416(m, by)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	v = x
	goto b
aY:
	m.StepsLeft = a - 1
	Fn5416(m, aA)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	v = x
	goto b
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bM, c, aH, p, y, bN, bO, aI, aJ, W, X, Y, bP, bQ, aK, aL int32
	var aM, Z, aN, bR, bS, bT, bU, aO, bV, z, bW, aP, aQ, aa, ab, ac int32
	var bX, bY, aR, aS, aT, ad, bZ, A, aU, b0, B, b1, q, r, b2, aV int32
	var aW, b3, aX, g, aY, b4, b5, ae, af, b6, aZ, ag, a0, C, D, b7 int32
	var a1, b8, b9, a2, ah, a3, ai, E, ca, a4, cb, cc, cd, ce, aj, s int32
	var F, a5, ak, cf, G, a6, H, cg, al, am, a7, I, j, ch, a8, a9 int32
	var ci, ba, h, cj, ck, cl, cm, cn, co, cp, cq, J, K, cr, t, u int32
	var cs, bb, bc, ct, bd, i, L, be, bf, bg, an, k, ao, ap, N, aq int32
	var cu, cv, bh, bi, bj, bk, O, P, cw, cx, cy, cz, bl, bm, bn, ar int32
	var l, as, at, Q, au, cA, cB, bo, bp, bq, br, R, S, cC, cD, cE int32
	var cF, bs, av, bt, v, cG, cH, bu, bv, w, bw, bx, cI, by, cJ, cK int32
	var cL, cM, cN, T, n, aw, U, bz, d, ax, x, e, bA, f, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, o, cW, bB, ay, cX, bC, az, cY, bD, aA int32
	var cZ, bE, aB, c0, bF, aC, c1, bG, bH, c2, aD, bI, c3, bJ, bK, V int32
	var c4, aE, c5, c6, aF, bL, c7, c8, c9, aG, da, db int32
	_, _, _ = b4, cz, cF
	bM = m.G0
	c = bM - 32
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	if aH != 0 {
		goto A
	}
	p = l4
B:
	switch l3 + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
A:
	p = aH
	goto B
j:
	T = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = bu + T
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aw == 9 {
		goto k
	}
	if aw == 61 {
		goto k
	}
	if aw != 32 {
		goto G
	}
k:
	T = T + 1
	goto F
l:
	cN = 0
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(cN)
	goto b
H:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(by)+12))
	m.StepsLeft = b - 1
	cK = Fn5426(m, by+16, cJ)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cK
	m.StepsLeft = b - 1
	Fn132(m, 11164816, c+8)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
D:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(L) < 4 {
		goto l
	}
	be = i + 16
	bf = 8529440
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bg == 0 {
		bk = bf
		goto I
	}
	an = i + 17
	k = bf
	ao = 3
	ap = bg
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = ap & 255
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aq == 0 {
		O = k
		P = N
		goto f
	}
	if ao == 0 {
		O = k
		P = N
		goto f
	}
	if ap&255 == aq {
		goto K
	}
	m.StepsLeft = b - 1
	cu = Fn7086(m, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cv = Fn7086(m, aq)
	a = m.M
	b = m.StepsLeft
	if cu != cv {
		O = k
		P = N
		goto f
	}
K:
	bh = 1
	bi = k + bh
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bj != 0 {
		an = an + bh
		k = bi
		ao = ao + -1
		ap = bj
		goto J
	}
	bk = bi
I:
	O = bk
	P = 0
f:
	m.StepsLeft = b - 1
	cw = Fn7086(m, P)
	a = m.M
	b = m.StepsLeft
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	m.StepsLeft = b - 1
	cy = Fn7086(m, cx)
	a = m.M
	b = m.StepsLeft
	if cw-cy != 0 {
		goto L
	}
	cz = 0
	bl = 1
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(bl)
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(bl)
	bu = i + 20
	bv = L + -4
M:
	if bv == 0 {
		goto b
	}
	w = L
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 4 {
		goto j
	}
	bw = i + 15 + w
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if bx == 92 {
		goto O
	}
	if bx != 47 {
		goto j
	}
O:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(cI)
	w = w + -1
	goto N
E:
	if l1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aY != 0 {
		ae = aY
		goto P
	}
	m.StepsLeft = b - 1
	b4 = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = b5
P:
	af = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(af+(b6|ae)<<2)))
	if aZ == -1 {
		goto m
	}
	ag = af + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if a0 == g {
		ai = ag
		goto n
	}
	C = ag
	D = a0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b7 != ae {
		goto g
	}
	if D == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a1 != b8 {
		goto g
	}
	m.StepsLeft = b - 1
	b9 = Fn7207(m, D+16, g+16, a1)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		ai = C
		goto n
	}
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a2 == -1 {
		goto m
	}
	ah = af + a2
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if a3 != g {
		C = ah
		D = a3
		goto Q
	}
	ai = ah
n:
	E = ai
R:
	if E == 0 {
		goto S
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ca == 7 {
		aj = E
		goto T
	}
S:
	m.StepsLeft = b - 1
	a4 = Fn7236(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	m.StepsLeft = b - 1
	Fn5199(m, a4, 8, 135, 1)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cd = Fn5226(m, p, cc, c+8)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aj = cd
T:
	if l2 == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if F == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	if 57 < ak {
		goto d
	}
	if 47 < ak {
		goto U
	}
	if ak != 45 {
		goto d
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if uint32((cf+-58)&255) < 246 {
		goto d
	}
U:
	G = s + 16
	a6 = c + 28
	H = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	al = base.B2i32(cg == 45)
	am = int32(*(*int8)(unsafe.Add(a, uint32(G+al))))
	if uint32(F) < 2 {
		goto V
	}
	if am == 48 {
		h = H
		goto c
	}
V:
	a7 = F - al
	if 10 < a7 {
		h = H
		goto c
	}
	if am < 51 {
		goto W
	}
	if a7 == 10 {
		h = H
		goto c
	}
W:
	I = al + 1
	j = am + -48
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = j
	if F != I {
		goto Y
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ch != 45 {
		goto Z
	}
	a8 = 0
	if j+-1 < a8 {
		h = a8
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0 - j
aa:
	h = 1
c:
	if h == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ck = Fn5242(m, a5, cj, l1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	J = ck
p:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if cr&64 == 0 {
		goto ab
	}
	bd = K
ac:
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	goto b
C:
	if l1 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bN != 0 {
		A = y
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bO != 9 {
		z = y
		goto q
	}
	aI = y + 16
	aJ = 8455573
	if aI != aJ {
		goto ad
	}
	Z = 0
r:
	if Z != 0 {
		goto ae
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.StepsLeft = b - 1
	bS = Fn5426(m, aN+16, bR)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS
	m.StepsLeft = b - 1
	Fn132(m, 11164844, c+8)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	aU = Fn5226(m, p, A, l1)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(aU)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if b1&64 == 0 {
		goto af
	}
	aX = B
ag:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aX
	goto b
q:
	bW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bW != 14 {
		A = z
		goto e
	}
	aP = z + 16
	aQ = 8455568
	if aP != aQ {
		goto ah
	}
	ad = 0
s:
	if ad == 0 {
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = bZ
	goto e
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bV != 0 {
		A = aO
		goto e
	}
	z = aO
	goto q
ad:
	W = aI
	X = aJ
	Y = 9
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		goto aj
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aK = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[12]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[12]))))
	if aL == aM {
		W = W + aK
		X = X + aK
		Y = Y + -1
		goto ai
	}
	Z = aL - aM
	goto r
aj:
	Z = 0
	goto r
a:
	m.StepsLeft = b
	return
ah:
	aa = aP
	ab = aQ
	ac = 14
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto al
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aR = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[12]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[12]))))
	if aS == aT {
		aa = aa + aR
		ab = ab + aR
		ac = ac + -1
		goto ak
	}
	ad = aS - aT
	goto s
al:
	ad = 0
	goto s
af:
	q = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	r = Fn5420(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(r))) = 644245094401
	aW = r + 16
	if q == aV {
		goto am
	}
	base.MemoryCopy(m, aW, B+16, q)
am:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+q))) = uint8(b3)
	aX = r
	goto ag
m:
	E = 0
	goto R
o:
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = b - 1
	cp = Fn5240(m, co, l1)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	J = cp
	goto p
d:
	m.StepsLeft = b - 1
	cm = Fn5226(m, a5, s, l1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	J = cm
	goto p
Y:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(G+I))))
	ba = (ci + -48) & 255
	if 9 < uint32(ba) {
		h = H
		goto c
	}
	I = I + 1
	j = j*10 + ba
	goto X
Z:
	a9 = 0
	if j < a9 {
		h = a9
		goto c
	}
	goto aa
ab:
	t = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	u = Fn5420(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(u))) = 644245094401
	bc = u + 16
	if t == bb {
		goto an
	}
	base.MemoryCopy(m, bc, K+16, t)
an:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(bc+t))) = uint8(ct)
	bd = u
	goto ac
L:
	bm = 8520342
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bn == 0 {
		br = bm
		goto ao
	}
	ar = i + 17
	l = bm
	as = 3
	at = bn
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = at & 255
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if au == 0 {
		R = l
		S = Q
		goto h
	}
	if as == 0 {
		R = l
		S = Q
		goto h
	}
	if at&255 == au {
		goto aq
	}
	m.StepsLeft = b - 1
	cA = Fn7086(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cB = Fn7086(m, au)
	a = m.M
	b = m.StepsLeft
	if cA != cB {
		R = l
		S = Q
		goto h
	}
aq:
	bo = 1
	bp = l + bo
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bq != 0 {
		ar = ar + bo
		l = bp
		as = as + -1
		at = bq
		goto ap
	}
	br = bp
ao:
	R = br
	S = 0
h:
	m.StepsLeft = b - 1
	cC = Fn7086(m, S)
	a = m.M
	b = m.StepsLeft
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	m.StepsLeft = b - 1
	cE = Fn7086(m, cD)
	a = m.M
	b = m.StepsLeft
	if cC-cE != 0 {
		goto l
	}
	cF = 0
	bs = 1
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(bs)
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(bs)
	av = i + 20
	bt = L + -4
	v = av
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(av+bt) <= uint32(v)) {
		cG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
		cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[12]))))
		*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cH)
		v = v + 1
		goto ar
	}
	bu = av
	bv = bt
	goto M
G:
	U = w - T + -4
	bz = 0
	d = 5381
	ax = bz
	x = bz
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = n + ax
	bA = U + x
	if uint32(bA) < 8 {
		goto at
	}
	f = 33
	cO = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	cR = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	cS = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	cT = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	cU = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	cV = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	d = (((((((d*f+cO)*f+cP)*f+cQ)*f+cR)*f+cS)*f+cT)*f+cU)*f + cV
	ax = ax + 8
	x = x + -8
	goto as
t:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if da != 7 {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, _consts[9])) = db
	goto b
au:
	if aF != 0 {
		aG = aF
		goto t
	}
	m.StepsLeft = b - 1
	bL = Fn7236(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL
	m.StepsLeft = b - 1
	Fn5199(m, bL, 8, 135, 1)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c8 = Fn5232(m, l4, n, U, c+8)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aG = c8
	goto t
at:
	o = n - x
	switch bA {
	default:
		aD = d
	case 1:
		goto av
	case 2:
		bF = d
		aC = o
		goto u
	case 3:
		goto aw
	case 4:
		bD = d
		aA = o
		goto v
	case 5:
		goto ax
	case 6:
		bB = d
		ay = o
		goto w
	case 7:
		goto ay
	}
az:
	bI = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bJ = bI + (c3|aD)<<2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK != -1 {
		goto aB
	}
	aF = 0
aC:
	goto au
x:
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	aD = bG*33 + c2
	goto az
u:
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	bG = bF*33 + c1
	bH = aC + 1
	goto x
y:
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	bF = bE*33 + c0
	aC = aB + 1
	goto u
v:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	bE = bD*33 + cZ
	aB = aA + 1
	goto y
z:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	bD = bC*33 + cY
	aA = az + 1
	goto v
w:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	bC = bB*33 + cX
	az = ay + 1
	goto z
ay:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bB = d*33 + cW
	ay = n - x + 1
	goto w
av:
	bG = d
	bH = o
	goto x
aw:
	bE = d
	aB = o
	goto y
ax:
	bC = d
	az = o
	goto z
aB:
	V = bI + bK
	c4 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if c4 != aD|-2147483648 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aE == 0 {
		goto i
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if c5 != U {
		goto i
	}
	m.StepsLeft = b - 1
	c6 = Fn7207(m, aE+16, n, U)
	a = m.M
	b = m.StepsLeft
	if c6 == 0 {
		aF = V
		goto aC
	}
i:
	bJ = V + 12
	goto aA
}
func Fn931(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, e, Q, R, S, f, T, U, V, W int32
	var g, X, h, Y, Z, i, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, d, aC, j, k, aD, aE, aF int32
	var l, n, o, p, q, r, s int64
	_ = aC
	t = m.G0
	c = t - 16
	m.G0 = c
	m.StepsLeft = a - 1
	u = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	l = *(*int64)(unsafe.Add(b, uint32(l1)))
	if l != -9999999 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8445640, 4, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if n != -9999999 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8469075, 5, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if o != -9999999 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8394463, 3, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	p = *(*int64)(unsafe.Add(b, uint32(l1)+24))
	if p != -9999999 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8435538, 4, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
k:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+32))
	if q != -9999999 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8479845, 6, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
m:
	r = *(*int64)(unsafe.Add(b, uint32(l1)+40))
	if r != -9999999 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8498132, 6, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
o:
	s = *(*int64)(unsafe.Add(b, uint32(l1)+48))
	if s != -9999999 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8453054, 8, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
q:
	m.StepsLeft = a - 1
	Fn929(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn653(m, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(l1)+212))
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8485847, 12, base.B2i32(N != 0))
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)+212))
	if P == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+216))
	if e != -9999999 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8483239, 9, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
s:
	S = *(*int32)(unsafe.Add(b, uint32(l1)+216))
	switch S + -1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
b:
	ag = *(*int32)(unsafe.Add(b, uint32(l1)+196))
	if ag == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	ah = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = ah
	aj = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	m.StepsLeft = a - 1
	Fn3476(m, c, 8445640, 4, aj)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	m.StepsLeft = a - 1
	Fn3476(m, c, 8469075, 5, al)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	m.StepsLeft = a - 1
	Fn3476(m, c, 8394463, 3, an)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l1)+96))
	m.StepsLeft = a - 1
	Fn3476(m, c, 8435538, 4, ap)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l1)+104))
	m.StepsLeft = a - 1
	Fn3476(m, c, 8479845, 6, ar)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)+112))
	m.StepsLeft = a - 1
	Fn3476(m, c, 8498132, 6, at)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(l1)+168))
	if av == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l1)+128))
	m.StepsLeft = a - 1
	Fn3476(m, c, 8394432, 7, aw)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
x:
	ay = *(*int32)(unsafe.Add(b, uint32(l1)+172))
	if ay == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(b, uint32(l1)+152))
	if az != 1 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l1)+160))
	m.StepsLeft = a - 1
	Fn3476(m, c, 8411488, 8, aA)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	if d == 0 {
		goto y
	}
	aC = base.B2i32(d == 1)
	if d == 1 {
		goto z
	}
	j = 8469063
A:
	if d == 1 {
		goto B
	}
	k = 17
C:
	m.StepsLeft = a - 1
	Fn3478(m, c, j, k, 1)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
y:
	m.StepsLeft = a - 1
	Fn3484(m, l0, 8477519, 8, c)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
w:
	m.StepsLeft = a - 1
	Fn644(m, l1)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8445640, 4, base.I32_wrap_i64(l))
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8469075, 5, base.I32_wrap_i64(n))
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8394463, 3, base.I32_wrap_i64(o))
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8435538, 4, base.I32_wrap_i64(p))
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8479845, 6, base.I32_wrap_i64(q))
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8498132, 6, base.I32_wrap_i64(r))
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn3479(m, l0, 8453054, 8, base.F64_div(base.F64_convert_i64_s(s), float64(1e+06)))
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8483239, 9, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto s
u:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if i != -9999999 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8485058, 4, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
E:
	ac = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8400757, 6, base.B2i32(ac != 0))
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	m.StepsLeft = a - 1
	Fn3481(m, l0, 8445025, 7, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
v:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	if g == 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn3481(m, l0, 8445025, 7, g)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
F:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	if h == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn3481(m, l0, 8499178, 5, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
t:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if f != -9999999 {
		goto G
	}
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8485058, 4, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
H:
	V = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	m.StepsLeft = a - 1
	Fn3478(m, l0, 8400757, 6, base.B2i32(V != 0))
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8485058, 4, f)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto H
D:
	m.StepsLeft = a - 1
	Fn3476(m, l0, 8485058, 4, i)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto E
z:
	j = 8469044
	goto A
B:
	k = 18
	goto C
}
func Fn1065(m *base.Module, l0 float64, l1 int32, l2 int32) float64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g := m.M
	var T, f, n, i, o, j, U, V, p, W int32
	var l, q int64
	var X, Y, b, r, s, t, u, k, v, w, a, e, x, y, z, A float64
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, c float64
	var R, S, h float64
	_ = U
	T = m.G0
	f = T - 64
	m.G0 = f
	l = base.I64_reinterpret_f64(l0) & 9223372036854775807
	q = 9218868437227405312
	if base.B2i32(l == 0)|base.B2i32(l == q)|base.B2i32(q < l) != 0 {
		h = l0
		goto b
	}
	n = -2147483647
	if n < l1 {
		goto d
	}
	i = n
e:
	o = i >> 31
	j = i ^ o - o
	if uint32(j) < 23 {
		goto f
	}
	m.StepsLeft = d - 1
	X = Fn7129(m, float64(10), base.F64_convert_i32_u(j))
	g = m.M
	d = m.StepsLeft
	b = X
g:
	if base.F64_ge(l0, float64(0)) == 0 {
		goto h
	}
	if l1 < 1 {
		goto i
	}
	r = base.F64_mul(l0, b)
j:
	s = base.F64_floor(r)
	k = base.F64_add(s, float64(1))
	v = s
k:
	if l1 < 1 {
		goto l
	}
	w = base.F64_div(k, b)
m:
	if base.F64_eq(w, l0) != 0 {
		goto n
	}
	a = v
o:
	if base.F64_ge(base.F64_abs(a), float64(1e+16)) != 0 {
		h = l0
		goto b
	}
	e = base.F64_abs(l0)
	switch l2 + -1 {
	default:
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
		c = a
		goto a
	case 7:
		goto u
	}
	x = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if l1 < 1 {
		goto v
	}
	y = base.F64_div(x, b)
w:
	if base.F64_ge(e, base.F64_abs(y)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
a:
	if 22 < uint32(j) {
		goto x
	}
	if l1 < 1 {
		goto y
	}
	h = base.F64_div(c, b)
b:
	m.G0 = f + 64
	m.StepsLeft = d
	return h
f:
	Y = *(*float64)(unsafe.Add(g, uint32(j<<3)+uint32(_consts[14])))
	b = Y
	goto g
d:
	i = l1
	goto e
h:
	if l1 < 1 {
		goto z
	}
	t = base.F64_mul(l0, b)
A:
	u = base.F64_ceil(t)
	k = base.F64_add(u, float64(-1))
	v = u
	goto k
i:
	r = base.F64_div(l0, b)
	goto j
z:
	t = base.F64_div(l0, b)
	goto A
l:
	w = base.F64_mul(b, k)
	goto m
n:
	a = k
	goto o
r:
	N = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if l1 < 1 {
		goto B
	}
	O = base.F64_div(N, b)
C:
	P = base.F64_abs(O)
	if base.F64_gt(e, P) == 0 {
		goto D
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
q:
	I = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if l1 < 1 {
		goto E
	}
	J = base.F64_div(I, b)
F:
	K = base.F64_abs(J)
	if base.F64_gt(e, K) == 0 {
		goto G
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
u:
	if l1 < 1 {
		goto H
	}
	H = base.F64_div(a, b)
I:
	if base.F64_gt(e, base.F64_abs(H)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
t:
	if l1 < 1 {
		goto J
	}
	E = base.F64_div(a, b)
K:
	if base.F64_gt(e, base.F64_abs(E)) != 0 {
		goto L
	}
	F = a
M:
	if base.F64_lt(l0, float64(0)) != 0 {
		goto N
	}
	G = a
O:
	c = G
	goto a
s:
	if l1 < 1 {
		goto P
	}
	B = base.F64_div(a, b)
Q:
	if base.F64_gt(e, base.F64_abs(B)) != 0 {
		goto R
	}
	C = a
S:
	if base.F64_gt(l0, float64(0)) != 0 {
		goto T
	}
	D = a
U:
	c = D
	goto a
p:
	z = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if l1 < 1 {
		goto V
	}
	A = base.F64_div(z, b)
W:
	if base.F64_gt(e, base.F64_abs(A)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
v:
	y = base.F64_mul(b, x)
	goto w
V:
	A = base.F64_mul(b, z)
	goto W
P:
	B = base.F64_mul(b, a)
	goto Q
R:
	C = base.F64_add(a, float64(1))
	goto S
T:
	D = C
	goto U
J:
	E = base.F64_mul(b, a)
	goto K
L:
	F = base.F64_add(a, float64(-1))
	goto M
N:
	G = F
	goto O
H:
	H = base.F64_mul(b, a)
	goto I
E:
	J = base.F64_mul(b, I)
	goto F
G:
	if base.F64_ne(e, K) != 0 {
		c = a
		goto a
	}
	L = base.F64_trunc(base.F64_mul(a, float64(0.5)))
	if base.F64_eq(base.F64_sub(a, base.F64_add(L, L)), float64(0)) != 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
B:
	O = base.F64_mul(b, N)
	goto C
D:
	if base.F64_ne(e, P) != 0 {
		c = a
		goto a
	}
	Q = base.F64_trunc(base.F64_mul(a, float64(0.5)))
	if base.F64_ne(base.F64_sub(a, base.F64_add(Q, Q)), float64(0)) != 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
x:
	*(*float64)(unsafe.Add(g, uint32(f))) = c
	*(*int32)(unsafe.Add(g, uint32(f)+8)) = 0 - i
	m.StepsLeft = d - 1
	U = Fn536(m, f+16, 39, 8512601, f)
	g = m.M
	d = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	p = 0
	*(*uint8)(unsafe.Add(g, uint32(f)+55)) = uint8(p)
	m.StepsLeft = d - 1
	R = Fn143(m, f+16, p)
	g = m.M
	d = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if base.I64_reinterpret_f64(R)&9223372036854775807 < 9218868437227405312 {
		goto X
	}
	S = l0
Y:
	h = S
	goto b
y:
	h = base.F64_mul(b, c)
	goto b
c:
	m.StepsLeft = d
	return float64(0)
X:
	S = R
	goto Y
}
func Fn1262(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, a1, aj, a2, C, ak, a3, a4, c, al, am, an, a5, l, a6, ao int32
	var a7, a8, a9, ba, bb, g, bc, ap, bd, D, aq, ar, as, at, be, au int32
	var av, aw, bf, bg, bh, t, bi, ax, u, h, i, E, bj, ay, n, bk int32
	var bl, bm, F, bn, bo, az, aA, aB, bp, bq, br, G, j, v, bs, H int32
	var aC, aD, aE, aF, o, d, I, e, J, bt, aG, p, bu, bv, bw, K int32
	var bx, L, by, bz, bA, N, w, bB, aH, bC, bD, O, bE, bF, bG, P int32
	var k, x, bH, Q, aI, aJ, aK, R, aL, aM, aN, S, bI, T, aO, aP int32
	var aQ, aR, bJ, aS, aT, aU, bK, aV, bL, bM, aW, U, f, V, q, W int32
	var bN, bO, X, bP, bQ, aX, bR, aY, Y, Z, bS, r, y, bT, z, aa int32
	var bU, bV, A, ab, bW, bX, B, bY, s, aZ, bZ, b0, ac, ad, b1, a0 int32
	var b2, ae, af, ag, ah, b3 int32
	var b4, b5, b6 int64
	ai = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a1 == ai {
		goto l
	}
	aj = 1
	m.StepsLeft = b - 1
	Fn3420(m, aj, aj)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	C = 0
	ae = C
	af = ai
	ag = C
	ah = C
f:
	m.StepsLeft = b - 1
	Fn3421(m, af, ah, 0, ae, ag)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	ak = l0 + 48
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a3 != 10 {
		c = ak
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = a4 + 8
m:
	al = 1
	am = 6
	an = 9
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a5 != 7 {
		ae = am
		af = an
		ag = c
		ah = al
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(a6) < 2 {
		goto n
	}
	m.StepsLeft = b - 1
	ao = Fn5221(m, l)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if a8&64 != 0 {
		g = ao
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a9 + -1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ba != 7 {
		ae = am
		af = an
		ag = c
		ah = al
		goto f
	}
n:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	g = bb
o:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bc == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bd&4 == 0 {
		goto p
	}
	D = 8
	aq = ap + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq + -1
	if ar == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = D + 16
	be = int32(*(*uint8)(unsafe.Add(a, uint32(as+D))))
	if be == 0 {
		D = at
		aq = ar
		goto q
	}
	au = as + at
	av = au + -24
	b4 = *(*int64)(unsafe.Add(a, uint32(av)))
	aw = au + -16
	bf = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l1))) = b4
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5245(m, bg, av)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t)+10)))
	if bi != 0 {
		goto r
	}
	ax = 0
	u = ax
	h = t
	i = ax
	E = 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bj) <= uint32(u) {
		aN = h
		S = i
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = ay + E
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bk == 0 {
		aA = h
		aB = i
		goto t
	}
	if u == i {
		az = h
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	bm = *(*int32)(unsafe.Add(a, uint32(n+-8)))
	F = ay + i<<4
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	az = bo
u:
	aA = az
	aB = i + 1
t:
	u = u + 1
	h = aA
	i = aB
	E = E + 16
	goto s
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bT&4 == 0 {
		goto v
	}
	z = 0
	aa = 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == z {
		B = y
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+aa))))
	if bV == 0 {
		goto x
	}
	B = z
d:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = B
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bY != 10 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aZ != 1 {
		goto y
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(l1))) = b6
	m.StepsLeft = b - 1
	Fn5410(m, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	T = 8
	aO = ap + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aO + -1
	if aP == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aR = T + 24
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+T))))
	if bJ == 0 {
		T = aR
		aO = aP
		goto z
	}
	aS = aQ + aR
	aT = aS + -32
	b5 = *(*int64)(unsafe.Add(a, uint32(aT)))
	aU = aS + -24
	bK = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(l1))) = b5
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5246(m, bL, aT)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aW = 0
	U = aW
	f = aV
	V = 20
	q = aW
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if uint32(bN) <= uint32(U) {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)+16))
	X = bO + V
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(X+-12))))
	if bP == 0 {
		Y = f
		Z = q
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if bQ != 0 {
		Y = f
		Z = q
		goto h
	}
	aX = X + -4
	bR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bR == f {
		aY = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = f
	aY = 1
C:
	Y = f + 1
	Z = aY
h:
	U = U + 1
	f = Y
	V = V + 24
	q = Z
	goto A
g:
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = S
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bI)+36)) = S
	goto c
r:
	bp = *(*int32)(unsafe.Add(a, _consts[15]))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+20))
	br = *(*int32)(unsafe.Add(a, _consts[16]))
	G = bp * 12
	j = bq
	v = br
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if bs != t {
		aE = j
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(H) < uint32(j) {
		goto G
	}
	aC = j
H:
	if uint32(H) < 0 {
		goto I
	}
	aD = aC
J:
	aE = aD
F:
	G = G + -12
	j = aE
	v = v + 12
	goto D
E:
	aF = 0
	o = aF
	d = aF
	I = 8
	e = j
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if uint32(bt) <= uint32(o) {
		aN = J
		S = d
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)+16))
	p = aG + I
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bu == 0 {
		aL = d
		aM = e
		goto i
	}
	if o == d {
		R = e
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	bw = *(*int32)(unsafe.Add(a, uint32(p+-8)))
	K = aG + d<<4
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if o != e {
		R = e
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(L)+10)))
	if by == 0 {
		O = L
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, _consts[15]))
	bA = *(*int32)(unsafe.Add(a, _consts[16]))
	N = bz * 12
	w = bA
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if bB != L {
		goto k
	}
	aH = w + 4
	bC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bC != e {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = d
k:
	N = N + -12
	w = w + 12
	goto L
G:
	aC = H
	goto H
I:
	aD = j
	goto J
i:
	o = o + 1
	d = aL
	I = I + 16
	e = aM
	goto K
e:
	aL = d + 1
	aM = R
	goto i
j:
	bE = *(*int32)(unsafe.Add(a, _consts[15]))
	bF = *(*int32)(unsafe.Add(a, uint32(O)+20))
	bG = *(*int32)(unsafe.Add(a, _consts[16]))
	P = bE * 12
	k = bF
	x = bG
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto O
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if bH != O {
		aK = k
		goto P
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if uint32(Q) < uint32(k) {
		goto Q
	}
	aI = k
R:
	if uint32(Q) < uint32(e+1) {
		goto S
	}
	aJ = aI
T:
	aK = aJ
P:
	P = P + -12
	k = aK
	x = x + 12
	goto N
M:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	O = bD
	goto j
O:
	R = k
	goto e
Q:
	aI = Q
	goto R
S:
	aJ = k
	goto T
B:
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = f
	if q == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5208(m, bS)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	A = 0
	ab = 8
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == A {
		B = y
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+ab))))
	if bX == 0 {
		goto V
	}
	B = A
	goto d
x:
	z = z + 1
	aa = aa + 16
	goto w
V:
	A = A + 1
	ab = ab + 24
	goto U
y:
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ + -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	if a0&65280 == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2 + 1
	goto b
}
func Fn1283(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, c, ao, K, ap, r, k, L, aq, s, ar, N, O, as, at, au int32
	var n, av, P, t, o, Q, aw, R, ax, u, d, ay, S, az, T, aA int32
	var U, aB, aC, aD, e, aE, V, W, v, w, p, aF, x, aG, aH, X int32
	var aI, Y, f, aJ, Z, aK, l, y, i, j, aa, aL, aM, ab, aN, aO int32
	var ac, ad, aP, aQ, aR, g, aS, ae, af, z, A, q, aT, aU, ag, ah int32
	var B, aV, aW, aX, aY, C, aZ, a0, D, h, a1, ai, a2, aj, a3, ak int32
	var a4, a5, a6, a7, a8, al, am, E, a9, ba, bb, F, bc, bd, G, H int32
	var I, J, be int32
	var bf, bg, bh int64
	_, _, _, _ = aW, a4, a6, ba
	an = m.G0
	c = an - 16
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ao == 3 {
		goto g
	}
	K = 3
	m.StepsLeft = b - 1
	Fn3420(m, K, K)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	r = 0
	G = r
	H = 1
	I = r
	J = r
c:
	m.StepsLeft = b - 1
	Fn3421(m, H, J, 0, G, I)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	k = l0 + 48
	L = 9
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 7 {
		goto h
	}
	G = 6
	H = L
	I = k
	J = 1
	goto c
a:
	m.StepsLeft = b
	return
h:
	s = l0 + 64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar != 4 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	n = N
j:
	if 4227858431 <= uint32(n+-33554433) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8476491, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
i:
	O = 2
	m.StepsLeft = b - 1
	as = Fn3446(m, s, c+12, O)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		G = 0
		H = L
		I = s
		J = O
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = au
	goto j
k:
	P = n >> 31
	t = n ^ P - P
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if Q < t {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if R&65280 == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ax + 1
	goto b
l:
	u = l0 + 80
	d = t - Q
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if ay == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = az + d
m:
	m.StepsLeft = b - 1
	T = Fn5201(m, t)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aB&4 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5205(m, T)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < aD {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = 0
	if W < d {
		goto o
	}
	v = W
p:
	w = v
	p = aE + V<<4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto r
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aF
	*(*int64)(unsafe.Add(a, uint32(p))) = bf
	w = w + -1
	p = p + 16
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	F = ae + z
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	bc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	bd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F - bc + bd
	goto b
n:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < aU {
		C = U
		goto e
	}
	ag = 0
	if ag < d {
		goto t
	}
	ah = ag
u:
	B = ah
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aW = Fn5241(m, aV, u)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	B = B + -1
	goto v
d:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = *(*int32)(unsafe.Add(a, uint32(X)+20))
	Y = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(X)+16))
	l = aJ + Z<<(uint(Y)%32)
	y = aI << (uint(Y) % 32)
	i = Z
	j = aK
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto y
	}
	aa = j + 8
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aL == 0 {
		ac = l
		ad = i
		goto z
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if aM == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
A:
	bg = *(*int64)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l))) = bg
	ac = l + 16
	ad = i + 1
z:
	l = ac
	y = y + -16
	i = ad
	j = j + 16
	goto x
o:
	v = d
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	x = V + v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	aH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x - aG + aH
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = i - aP + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aR < 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	af = 0
	if af < d {
		goto B
	}
	z = af
C:
	A = z
	q = aS + ae<<4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto s
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = aT
	*(*int64)(unsafe.Add(a, uint32(q))) = bh
	A = A + -1
	q = q + 16
	goto D
B:
	z = d
	goto C
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = aZ * 24
	h = a0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto F
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if a1 == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h+20)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if a2 == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3 + 1
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	a4 = Fn5228(m, ak, ai, h)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
f:
	D = D + -24
	h = h + 24
	goto E
t:
	ah = d
	goto u
w:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	C = aY
	goto e
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a8 < 1 {
		goto b
	}
	al = 0
	if al < d {
		goto I
	}
	am = al
J:
	E = am
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ba = Fn5241(m, a9, u)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	E = E + -1
	goto K
H:
	m.StepsLeft = b - 1
	a6 = Fn5241(m, ak, h)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto f
I:
	am = d
	goto J
}
func Fn1422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cR, aY, Y, s, t, g, u, f, br, bs, bt, cS, h, E, v, bu int32
	var cT, Z, bv, bw, aa, cU, ab, bx, by, ac, cV, ad, bz, bA, bB, ae int32
	var cW, bC, w, i, j, cX, aE, aZ, cY, bD, bE, bF, a0, a1, aF, K int32
	var L, aG, bG, cZ, bH, N, c0, a2, a3, a4, bI, bJ, bK, bL, bM, a5 int32
	var c1, af, aH, a6, aI, c2, bN, F, ag, c3, c4, c5, c6, bO, G, bP int32
	var c7, ah, bQ, bR, ai, c8, aj, bS, bT, ak, c9, al, bU, bV, am, da int32
	var bW, x, k, l, db, aJ, a7, dc, bX, bY, bZ, a8, a9, aK, O, P int32
	var aL, b0, dd, b1, b2, ba, de, df, b3, dg, dh, di, bb, dj, dk, c int32
	var dl, b4, b5, bc, an, y, aM, dm, dn, do, dp, dq, aN, Q, ao, dr int32
	var b6, b7, ds, dt, du, dv, aO, dw, b8, e, d, H, z, b9, dx, ap int32
	var ca, cb, aq, dy, ar, cc, cd, as, dz, at, ce, cf, cg, au, dA, ch int32
	var A, n, o, dB, aP, bd, dC, ci, cj, ck, be, bf, aQ, R, S, aR int32
	var cl, dD, cm, cn, bg, co, cp, cq, cr, dE, p, I, B, cs, dF, av int32
	var ct, cu, aw, dG, ax, cv, cw, ay, dH, az, cx, cy, cz, aA, dI, cA int32
	var C, q, r, dJ, aS, bh, dK, cB, cC, cD, bi, bj, aT, T, U, aU int32
	var cE, dL, cF, V, dM, bk, bl, bm, cG, cH, cI, cJ, cK, bn, dN, aB int32
	var aV, bo, aW, dO, cL, J, aC, dP, dQ, dR, dS, cM, D, W, cN, dT int32
	var dU, dV, dW, dX, bp, X, aD, dY, cO, cP, dZ, d0, d1, d2, aX, d3 int32
	var cQ, bq, d4, d5 int32
	_ = dh
	cR = m.G0
	aY = 16
	Y = cR - aY
	m.G0 = Y
	s = l0 + aY
	t = l1 + aY
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = t + g
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch f {
	case 0:
		bb = t
		goto l
	case 1:
		goto J
	default:
	}
	if uint32(g) < uint32(f) {
		goto k
	}
	if uint32(g) < 1024 {
		goto K
	}
	if 8 < uint32(f) {
		goto L
	}
K:
	br = f + -2
	bs = u - f
	bt = f + -1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(s+bt))))
	h = t
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bs) < uint32(h) {
		goto k
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	v = bs + 1 - h
	bu = 0
	if h&3 == bu {
		goto s
	}
	if v == 0 {
		goto s
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cT != E&255 {
		goto N
	}
	K = h
	L = v
g:
	aG = K
	bG = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cZ != E&255 {
		goto P
	}
	N = aG
Q:
	if N == 0 {
		goto k
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(N+bt))))
	if cS&255 != c0 {
		goto R
	}
	a2 = 0
	if br == a2 {
		a5 = a2
		goto t
	}
	a3 = l0 + 17
	a4 = N + 1
	bI = br
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if bJ != bK {
		goto T
	}
	bL = 1
	bM = bI + -1
	if bM != 0 {
		a3 = a3 + bL
		a4 = a4 + bL
		bI = bM
		goto S
	}
	a5 = a2
t:
	if a5 == 0 {
		bb = N
		goto l
	}
R:
	h = N + 1
	goto M
u:
	m.G0 = Y + 16
	m.StepsLeft = b
	return
l:
	dj = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn5205(m, dj)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b5 = dl + b4<<4
	bc = l3
	an = t
	y = b4
	aM = bb
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(y) < uint32(dm) {
		aN = b5
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	dn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	do = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y - dn + do
	m.StepsLeft = b - 1
	Fn5203(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = dq + y<<4
V:
	Q = aM - an
	if uint32(Q) < 2 {
		goto W
	}
	m.StepsLeft = b - 1
	ao = Fn5415(m, Q&-8+24)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = Q
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(ao))) = 94489280513
	b7 = ao + 16
	if Q == b6 {
		goto X
	}
	base.MemoryCopy(m, b7, an, Q)
X:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(b7+Q))) = uint8(ds)
	aO = ao
v:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	dw = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if dw&64 != 0 {
		goto Y
	}
	b8 = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = b8
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = aM + e
	switch e {
	case 0:
		D = d
		goto f
	case 1:
		goto aa
	default:
	}
	bg = 0
	co = u - d
	if uint32(co) < uint32(e) {
		D = bg
		goto f
	}
	if uint32(e) < 9 {
		goto ab
	}
	if 1023 < uint32(co) {
		goto ac
	}
ab:
	cp = e + -2
	cq = u - e
	cr = e + -1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(s+cr))))
	p = d
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cq) < uint32(p) {
		D = bg
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	B = cq + 1 - p
	cs = 0
	if p&3 == cs {
		goto w
	}
	if B == 0 {
		goto w
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dF != I&255 {
		goto ae
	}
	T = p
	U = B
h:
	aU = T
	cE = U
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dL != I&255 {
		goto ag
	}
	V = aU
ah:
	if V == 0 {
		D = bg
		goto f
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(V+cr))))
	if dE&255 != dM {
		goto x
	}
	bk = 0
	if cp == bk {
		bn = bk
		goto y
	}
	bl = l0 + 17
	bm = V + 1
	cG = cp
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if cH != cI {
		goto aj
	}
	cJ = 1
	cK = cG + -1
	if cK != 0 {
		bl = bl + cJ
		bm = bm + cJ
		cG = cK
		goto ai
	}
	bn = bk
y:
	if bn != 0 {
		goto x
	}
	D = V
f:
	W = y + 1
	cN = aN + 16
	if D == 0 {
		goto ak
	}
	if 2 < bc {
		b5 = cN
		bc = bc + -1
		an = d
		y = W
		aM = D
		goto U
	}
ak:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(W) < uint32(dT) {
		bp = cN
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	dU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	dV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W - dU + dV
	m.StepsLeft = b - 1
	Fn5203(m, c)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bp = dX + W<<4
al:
	X = u - d
	if uint32(X) < 2 {
		goto am
	}
	m.StepsLeft = b - 1
	aD = Fn5415(m, X&-8+24)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = X
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(aD))) = 94489280513
	cP = aD + 16
	if X == cO {
		goto an
	}
	base.MemoryCopy(m, cP, d, X)
an:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cP+X))) = uint8(dZ)
	aX = aD
z:
	*(*int32)(unsafe.Add(a, uint32(bp))) = aX
	d3 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if d3&64 != 0 {
		goto ao
	}
	cQ = 262
ap:
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = cQ
	bq = y + 2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bq
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bq - d4 + d5
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(Y))) = l1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if de&64 != 0 {
		b3 = 6
		goto aq
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = df + 1
	b3 = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = b3
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	dh = Fn5241(m, dg, Y)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto e
	}
	goto u
A:
	if ba != 0 {
		bb = ba
		goto l
	}
	goto k
J:
	G = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	bP = 0
	if t&3 == bP {
		goto B
	}
	if g == 0 {
		goto B
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if c7 != G&255 {
		goto ar
	}
	O = t
	P = g
i:
	aL = O
	b0 = P
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if dd != G&255 {
		goto at
	}
	b2 = aL
au:
	ba = b2
	goto A
L:
	c1 = m.G0
	af = c1 - 1024
	m.G0 = af
	if uint32(u-t) <= uint32(f+-1) {
		goto m
	}
	aH = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH != 1024 {
		goto aw
	}
	a6 = s
	aI = f
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 0 {
		goto ay
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*int32)(unsafe.Add(a, uint32(af+c2<<2))) = aI
	a6 = a6 + 1
	aI = aI + -1
	goto ax
n:
	N = 0
	goto Q
a:
	if w == 0 {
		goto n
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cX == E&255 {
		a1 = i
		aF = j
		goto C
	}
	if uint32(j) < 4 {
		a1 = i
		aF = j
		goto C
	}
	aE = i
	aZ = j
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aE)))
	bD = cY ^ E&255*16843009
	bE = -2139062144
	if (16843008-bD|bD)&bE != bE {
		K = aE
		L = aZ
		goto g
	}
	bF = aE + 4
	a0 = aZ + -4
	if 3 < uint32(a0) {
		aE = bF
		aZ = a0
		goto az
	}
	a1 = bF
	aF = a0
C:
	if aF == 0 {
		goto n
	}
	K = a1
	L = aF
	goto g
s:
	w = base.B2i32(v != bu)
	i = h
	j = v
	goto a
N:
	Z = v + -1
	bv = 0
	bw = base.B2i32(Z != bv)
	aa = h + 1
	if aa&3 == bv {
		w = bw
		i = aa
		j = Z
		goto a
	}
	if Z == 0 {
		w = bw
		i = aa
		j = Z
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cU == E&255 {
		K = aa
		L = Z
		goto g
	}
	ab = v + -2
	bx = 0
	by = base.B2i32(ab != bx)
	ac = h + 2
	if ac&3 == bx {
		w = by
		i = ac
		j = ab
		goto a
	}
	if ab == 0 {
		w = by
		i = ac
		j = ab
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cV == E&255 {
		K = ac
		L = ab
		goto g
	}
	ad = v + -3
	bz = 0
	bA = base.B2i32(ad != bz)
	bB = 3
	ae = h + bB
	if ae&bB == bz {
		w = bA
		i = ae
		j = ad
		goto a
	}
	if ad == 0 {
		w = bA
		i = ae
		j = ad
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cW == E&255 {
		K = ae
		L = ad
		goto g
	}
	bC = v + -4
	w = base.B2i32(bC != 0)
	i = h + 4
	j = bC
	goto a
P:
	bH = bG + -1
	if bH != 0 {
		aG = aG + 1
		bG = bH
		goto O
	}
	goto n
T:
	a5 = bJ - bK
	goto t
aA:
	ba = bO
	goto A
D:
	m.G0 = af + 1024
	goto aA
m:
	bO = 0
	goto D
aw:
	*(*int32)(unsafe.Add(a, uint32(af+aH))) = f + 1
	aH = aH + 4
	goto av
ay:
	bN = u - f
	F = t
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bN) < uint32(F) {
		goto m
	}
	ag = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == ag {
		bO = F
		goto D
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+ag))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(F+ag))))
	if c3 == c4 {
		ag = ag + 1
		goto aC
	}
	if F == bN {
		goto m
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(F+f))))
	c6 = *(*int32)(unsafe.Add(a, uint32(af+c5<<2)))
	F = F + c6
	goto aB
o:
	b2 = 0
	goto au
b:
	if x == 0 {
		goto o
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if db == G&255 {
		a9 = k
		aK = l
		goto E
	}
	if uint32(l) < 4 {
		a9 = k
		aK = l
		goto E
	}
	aJ = k
	a7 = l
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bX = dc ^ G&255*16843009
	bY = -2139062144
	if (16843008-bX|bX)&bY != bY {
		O = aJ
		P = a7
		goto i
	}
	bZ = aJ + 4
	a8 = a7 + -4
	if 3 < uint32(a8) {
		aJ = bZ
		a7 = a8
		goto aD
	}
	a9 = bZ
	aK = a8
E:
	if aK == 0 {
		goto o
	}
	O = a9
	P = aK
	goto i
B:
	x = base.B2i32(g != bP)
	k = t
	l = g
	goto b
ar:
	ah = g + -1
	bQ = 0
	bR = base.B2i32(ah != bQ)
	ai = l1 + 17
	if ai&3 == bQ {
		x = bR
		k = ai
		l = ah
		goto b
	}
	if ah == 0 {
		x = bR
		k = ai
		l = ah
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if c8 == G&255 {
		O = ai
		P = ah
		goto i
	}
	aj = g + -2
	bS = 0
	bT = base.B2i32(aj != bS)
	ak = l1 + 18
	if ak&3 == bS {
		x = bT
		k = ak
		l = aj
		goto b
	}
	if aj == 0 {
		x = bT
		k = ak
		l = aj
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if c9 == G&255 {
		O = ak
		P = aj
		goto i
	}
	al = g + -3
	bU = 0
	bV = base.B2i32(al != bU)
	am = l1 + 19
	if am&3 == bU {
		x = bV
		k = am
		l = al
		goto b
	}
	if al == 0 {
		x = bV
		k = am
		l = al
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if da == G&255 {
		O = am
		P = al
		goto i
	}
	bW = g + -4
	x = base.B2i32(bW != 0)
	k = l1 + 20
	l = bW
	goto b
at:
	b1 = b0 + -1
	if b1 != 0 {
		aL = aL + 1
		b0 = b1
		goto as
	}
	goto o
e:
	m.StepsLeft = b
	return
W:
	if aM == an {
		dt = *(*int32)(unsafe.Add(a, _consts[17]))
		aO = dt
		goto v
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	dv = *(*int32)(unsafe.Add(a, uint32(du<<2)+uint32(_consts[18])))
	aO = dv
	goto v
Y:
	b8 = 6
	goto Z
aa:
	H = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	z = u - d
	b9 = 0
	if d&3 == b9 {
		goto F
	}
	if z == 0 {
		goto F
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dx != H&255 {
		goto aE
	}
	R = d
	S = z
j:
	aR = R
	cl = S
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dD != H&255 {
		goto aG
	}
	cn = aR
aH:
	D = cn
	goto f
p:
	cn = 0
	goto aH
c:
	if A == 0 {
		goto p
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dB == H&255 {
		bf = n
		aQ = o
		goto G
	}
	if uint32(o) < 4 {
		bf = n
		aQ = o
		goto G
	}
	aP = n
	bd = o
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aP)))
	ci = dC ^ H&255*16843009
	cj = -2139062144
	if (16843008-ci|ci)&cj != cj {
		R = aP
		S = bd
		goto j
	}
	ck = aP + 4
	be = bd + -4
	if 3 < uint32(be) {
		aP = ck
		bd = be
		goto aI
	}
	bf = ck
	aQ = be
G:
	if aQ == 0 {
		goto p
	}
	R = bf
	S = aQ
	goto j
F:
	A = base.B2i32(z != b9)
	n = d
	o = z
	goto c
aE:
	ap = z + -1
	ca = 0
	cb = base.B2i32(ap != ca)
	aq = d + 1
	if aq&3 == ca {
		A = cb
		n = aq
		o = ap
		goto c
	}
	if ap == 0 {
		A = cb
		n = aq
		o = ap
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if dy == H&255 {
		R = aq
		S = ap
		goto j
	}
	ar = z + -2
	cc = 0
	cd = base.B2i32(ar != cc)
	as = d + 2
	if as&3 == cc {
		A = cd
		n = as
		o = ar
		goto c
	}
	if ar == 0 {
		A = cd
		n = as
		o = ar
		goto c
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if dz == H&255 {
		R = as
		S = ar
		goto j
	}
	at = z + -3
	ce = 0
	cf = base.B2i32(at != ce)
	cg = 3
	au = d + cg
	if au&cg == ce {
		A = cf
		n = au
		o = at
		goto c
	}
	if at == 0 {
		A = cf
		n = au
		o = at
		goto c
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dA == H&255 {
		R = au
		S = at
		goto j
	}
	ch = z + -4
	A = base.B2i32(ch != 0)
	n = d + 4
	o = ch
	goto c
aG:
	cm = cl + -1
	if cm != 0 {
		aR = aR + 1
		cl = cm
		goto aF
	}
	goto p
ac:
	dN = m.G0
	aB = dN - 1024
	m.G0 = aB
	if uint32(u-d) <= uint32(e+-1) {
		goto q
	}
	aV = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV != 1024 {
		goto aK
	}
	bo = s
	aW = e
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == 0 {
		goto aM
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*int32)(unsafe.Add(a, uint32(aB+dO<<2))) = aW
	bo = bo + 1
	aW = aW + -1
	goto aL
r:
	V = 0
	goto ah
d:
	if C == 0 {
		goto r
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if dJ == I&255 {
		bj = q
		aT = r
		goto H
	}
	if uint32(r) < 4 {
		bj = q
		aT = r
		goto H
	}
	aS = q
	bh = r
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aS)))
	cB = dK ^ I&255*16843009
	cC = -2139062144
	if (16843008-cB|cB)&cC != cC {
		T = aS
		U = bh
		goto h
	}
	cD = aS + 4
	bi = bh + -4
	if 3 < uint32(bi) {
		aS = cD
		bh = bi
		goto aN
	}
	bj = cD
	aT = bi
H:
	if aT == 0 {
		goto r
	}
	T = bj
	U = aT
	goto h
w:
	C = base.B2i32(B != cs)
	q = p
	r = B
	goto d
ae:
	av = B + -1
	ct = 0
	cu = base.B2i32(av != ct)
	aw = p + 1
	if aw&3 == ct {
		C = cu
		q = aw
		r = av
		goto d
	}
	if av == 0 {
		C = cu
		q = aw
		r = av
		goto d
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dG == I&255 {
		T = aw
		U = av
		goto h
	}
	ax = B + -2
	cv = 0
	cw = base.B2i32(ax != cv)
	ay = p + 2
	if ay&3 == cv {
		C = cw
		q = ay
		r = ax
		goto d
	}
	if ax == 0 {
		C = cw
		q = ay
		r = ax
		goto d
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dH == I&255 {
		T = ay
		U = ax
		goto h
	}
	az = B + -3
	cx = 0
	cy = base.B2i32(az != cx)
	cz = 3
	aA = p + cz
	if aA&cz == cx {
		C = cy
		q = aA
		r = az
		goto d
	}
	if az == 0 {
		C = cy
		q = aA
		r = az
		goto d
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if dI == I&255 {
		T = aA
		U = az
		goto h
	}
	cA = B + -4
	C = base.B2i32(cA != 0)
	q = p + 4
	r = cA
	goto d
ag:
	cF = cE + -1
	if cF != 0 {
		aU = aU + 1
		cE = cF
		goto af
	}
	goto r
x:
	p = V + 1
	goto ad
aj:
	bn = cH - cI
	goto y
aO:
	D = cM
	goto f
I:
	m.G0 = aB + 1024
	goto aO
q:
	cM = 0
	goto I
aK:
	*(*int32)(unsafe.Add(a, uint32(aB+aV))) = e + 1
	aV = aV + 4
	goto aJ
aM:
	cL = u - e
	J = d
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cL) < uint32(J) {
		goto q
	}
	aC = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == aC {
		cM = J
		goto I
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(s+aC))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(J+aC))))
	if dP == dQ {
		aC = aC + 1
		goto aQ
	}
	if J == cL {
		goto q
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(J+e))))
	dS = *(*int32)(unsafe.Add(a, uint32(aB+dR<<2)))
	J = J + dS
	goto aP
am:
	if u == d {
		d0 = *(*int32)(unsafe.Add(a, _consts[17]))
		aX = d0
		goto z
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1<<2)+uint32(_consts[18])))
	aX = d2
	goto z
ao:
	cQ = 6
	goto ap
}
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, f, E, ad, ae, af, ag, s, F, t, G, d, g, H, ah int32
	var ai, aj, u, I, v, J, ak, al, am, i, an, K, L, N, ao, ap int32
	var aq, ar, w, x, as, at, au, av, y, aw, ax, o, p, ay, O, P int32
	var e, h, az, z, Q, aA, R, aB, aC, aD, aE, S, A, q, aF, j int32
	var aG, T, U, V, aH, aI, aJ, aK, B, C, aL, aM, aN, aO, D, aP int32
	var aQ, aR, W, k, aS, X, Y, Z, aT, aU, aV, aa, l, n, aW, aX int32
	var r, aY, ab int32
	ac = m.G0
	c = ac - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	if l3 != 0 {
		goto j
	}
	f = 64
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l3 != 0 {
		goto l
	}
	E = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	if l6 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ad = Fn5420(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = ad
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if F != 0 {
		goto p
	}
	O = s
	P = f
q:
	e = O
	h = P
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if az == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA != 0 {
		goto s
	}
	R = 0
	m.StepsLeft = b - 1
	aB = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, z, R, R, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = aB
t:
	switch S + -1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		l = e
		n = 8493538
		goto b
	default:
	case 5:
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aR != 0 {
		goto d
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
j:
	f = l4
	goto k
l:
	E = l4
	goto m
n:
	m.StepsLeft = b - 1
	af = Fn5415(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		s = af
		goto o
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
e:
	if l6 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn7239(m, r)
	a = m.M
	b = m.StepsLeft
h:
	ab = -1
	goto g
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, n, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	r = l
	goto e
i:
	l = aa
	n = 8443416
	goto b
z:
	l = d
	n = 8462409
	goto b
u:
	l = e
	n = 8439075
	goto b
A:
	l = d
	n = 8493538
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	G = 1
	d = s
	g = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, H, c+20, c+8, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	switch ai + -1 {
	case 0:
		l = d
		n = 8439075
		goto b
	case 1:
		goto D
	case 2:
		goto A
	case 3:
		goto z
	default:
		o = d
		p = g
	case 5:
		goto E
	}
c:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = ay
	d = o
	g = p
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	O = d
	P = g
	goto q
D:
	if -1 < g {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	i = Fn714(m, l1, d, g-am, 1, l6)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if i == 0 {
		r = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if K == i {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if L != 0 {
		goto H
	}
	N = l2
I:
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l6 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	ao = Fn5420(m, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = ao
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	o = w
	p = f
	goto c
E:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if u == 0 {
		o = d
		p = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I == 0 {
		goto L
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if 127 < uint32(v) {
		aa = d
		goto i
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u + J
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = v + J
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I + -1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	o = d
	p = g
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = d
	p = g
	goto c
F:
	x = g << 1
	if l6 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	as = Fn5423(m, d, x)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = as
N:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + g
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y + (ax - d)
	o = y
	p = x
	goto c
H:
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	aq = Fn5415(m, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	w = aq
	goto K
M:
	m.StepsLeft = b - 1
	au = Fn5417(m, d, x)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = au
	goto N
r:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(h) <= uint32(W) {
		goto O
	}
	m.StepsLeft = b - 1
	k = Fn714(m, l1, e, h-W, 1, l6)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if k == 0 {
		r = e
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if X == k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Y != 0 {
		goto P
	}
	Z = l2
Q:
	*(*int32)(unsafe.Add(a, uint32(Z))) = k
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l2
f:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4 - aU + aV
	ab = 0
	goto g
s:
	m.StepsLeft = b - 1
	aD = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, z, c+28, c+12, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = aD
	goto t
v:
	if -1 < h {
		goto R
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	j = Fn714(m, l1, e, h-aF, 1, l6)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if j == 0 {
		r = e
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if T == j {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if U != 0 {
		goto T
	}
	V = l2
U:
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l2
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l6 == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	aH = Fn5420(m, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	B = aH
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	e = B
	h = f
	goto d
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A == 0 {
		l = e
		n = 8421718
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 128 < uint32(q) {
		aa = e
		goto i
	}
	if q == 0 {
		goto X
	}
	base.MemoryCopy(m, l0+12, A, q)
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A + q
	goto x
R:
	C = h << 1
	if l6 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	aL = Fn5423(m, e, C)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	D = aL
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP + h
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D + (aQ - e)
	e = D
	h = C
	goto d
T:
	V = U
	goto U
V:
	m.StepsLeft = b - 1
	aJ = Fn5415(m, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	B = aJ
	goto W
Y:
	m.StepsLeft = b - 1
	aN = Fn5417(m, e, C)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	D = aN
	goto Z
O:
	if l6 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
P:
	Z = Y
	goto Q
aa:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
y:
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var y, U, V, l, z, W, X, b, i, n, o, Y, Z, p, aa, ab int32
	var A, ac, ad, f, ae, af, ag, ah, ai, B, aj, ak, C, al, q, am int32
	var an, ao, r, ap, aq, ar, s, as, at, au, D, av, aw, E, ax, t int32
	var ay, az, F, aA, aB, e, G, u, H, aC, c, j, k, aD, g, v int32
	var aE, I, aF, aG, aH, J, aI, K, L, aJ, N, O, P, aK, Q, aL int32
	var aM, h, aN, w, R, x, aO, aP, aQ, aR, aS, S, T int32
	_ = aF
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = U
	z = y
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l2) <= uint32(l) {
		T = y
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	b = X
	i = z
	n = W
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	switch n {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(G) < uint32(e+2) {
		h = e
		goto b
	}
	if b == 8722 {
		goto o
	}
	u = b
p:
	H = u + -65377
	if 62 < uint32(H) {
		c = u
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[19])))
	c = aC
q:
	if 65510 < uint32(c) {
		g = 65535
		goto d
	}
	if 13261 < uint32(c) {
		goto r
	}
	if 939 <= uint32(c+-167) {
		goto s
	}
	j = -334
	k = 11100128
f:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(k+c<<1+j))))
	g = aD
d:
	v = g & 65535
	if v == 65535 {
		goto g
	}
	if n == 2 {
		goto t
	}
	if uint32(G) < uint32(e+3) {
		h = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = aE + e
	aF = 0
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(aH)
	J = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI + K
	b = c
	i = i + K
	n = J
	goto k
h:
	m.StepsLeft = d
	return T
u:
	T = 15
	goto h
c:
	goto u
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = aS + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	l = S
	z = i
	goto j
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = aN - base.I32_extend8_s(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R != 0 {
		goto v
	}
	m.StepsLeft = d
	return 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h - base.I32_extend8_s(i)
	goto c
t:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + L
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = 94
	O = base.I32_div_u_s(v&65535, N)
	P = 33
	aK = O + P
	*(*uint8)(unsafe.Add(a, uint32(aJ+e))) = uint8(aK)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q + L
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = v - O*N + P
	*(*uint8)(unsafe.Add(a, uint32(Q+aL))) = uint8(aM)
	goto a
n:
	if 127 < uint32(b) {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(as) < uint32(s+4) {
		h = s
		goto b
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = au + s
	av = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(av)
	aw = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(aw)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 4
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(E+ax+3))) = uint8(b)
	goto a
m:
	if 27 < uint32(b) {
		goto x
	}
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto g
	}
x:
	if 127 < uint32(b) {
		goto y
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 92 {
		goto i
	}
	if b == 126 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == ae {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(af+f))) = uint8(b)
	goto a
l:
	if 27 < uint32(b) {
		goto z
	}
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto g
	}
z:
	if 127 < uint32(b) {
		goto A
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == Y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(Z+o))) = uint8(b)
	goto a
A:
	if b == 8254 {
		goto B
	}
	if b != 165 {
		goto e
	}
B:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aa) < uint32(p+4) {
		h = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = ab + p
	if b == 165 {
		*(*int32)(unsafe.Add(a, uint32(A))) = 1548363803
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + 4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 2118789147
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad + 4
	goto a
y:
	if b == 8254 {
		goto C
	}
	if b != 165 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == am {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = 92
	*(*uint8)(unsafe.Add(a, uint32(an+q))) = uint8(ao)
	goto a
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ag) < uint32(f+4) {
		h = f
		goto b
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = ai + f
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(ak)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + 4
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(C+al+3))) = uint8(b)
	goto a
C:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == ap {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = 126
	*(*uint8)(unsafe.Add(a, uint32(aq+r))) = uint8(ar)
	goto a
w:
	if b == 8254 {
		goto D
	}
	if b != 165 {
		goto e
	}
D:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ay) < uint32(t+4) {
		h = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = az + t
	if b == 165 {
		*(*int32)(unsafe.Add(a, uint32(F))) = 1548363803
		aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA + 4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 2118789147
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + 4
	goto a
o:
	u = 65293
	goto p
r:
	if uint32(c) < 19968 {
		g = 65535
		goto d
	}
	if 40865 <= uint32(c) {
		goto E
	}
	j = -39936
	k = 11112128
	goto f
s:
	if uint32(c) <= 8207 {
		g = 65535
		goto d
	}
	j = -16416
	k = 11102016
	goto f
E:
	if uint32(c) < 63785 {
		g = 65535
		goto d
	}
	if c == 65510 {
		g = 65535
		goto d
	}
	j = -127570
	k = 11153936
	goto f
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aO) < uint32(x+w) {
		goto c
	}
	if x == 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aP+w, R, x)
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ + aR
	goto a
}
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, r, s, ad, i, t, u, v, ae, w, x, af, ag, ah, ai, y int32
	var aj, ak, al, z, A, B, j, k, d, am, an, l, c, C, ao, D int32
	var ap, E, F, G, aq, H, ar, as, at, I, J, f, K, n, o, g int32
	var au, L, N, O, av, P, Q, aw, ax, ay, e, az, R, S, T, aA int32
	var U, V, aB, aC, aD, W, aE, p, aF, X, Y, Z, aG, aa, ab, aH int32
	var aI, aJ, ac, aK, q int32
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r == h {
		goto g
	}
	s = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if ad != s {
		goto k
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(i)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == i {
		q = s
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u+v) <= uint32(ae) {
		goto l
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(w)
b:
	m.StepsLeft = b
	return 15
e:
	m.StepsLeft = b
	return q
h:
	B = r
	j = z
	k = A
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch j {
	case 0:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	K = B & 255
	if uint32(K) < 160 {
		goto m
	}
	n = 193
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	if uint32(f) < 127 {
		goto o
	}
	o = 65
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	g = base.I32_extend8_s(f)
	if g < -3 {
		goto j
	}
	if 192 < uint32((f+-127)&255) {
		goto j
	}
	if g < 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au + -1
q:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(N+O) <= uint32(av) {
		goto r
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = P
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(P)
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ai) < uint32(l2) {
		goto s
	}
	y = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	q = y
	goto e
g:
	z = 0
	A = h
	goto h
l:
	x = u << 2
	if x == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, af+v<<2, t, x)
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag + ah
	goto g
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ak) <= uint32(aj) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 1
	A = al
	goto h
d:
	m.StepsLeft = b
	return 1
u:
	B = l
	j = 1
	k = I
	goto i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) < uint32(l2) {
		goto v
	}
	m.StepsLeft = b
	return 0
w:
	I = d + 1
	if uint32(I) < uint32(l2) {
		goto u
	}
	J = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	m.StepsLeft = b
	return J
v:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(an) <= uint32(am) {
		q = 15
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c = l & 255
	if !(128 < uint32(c)) {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + 1
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(ao+C<<2))) = c
		goto c
	}
	if !(62 < uint32((l+95)&255)) {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + 1
		ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(ap+D<<2))) = c + 65216
		goto c
	}
	if uint32(c) < 160 {
		goto f
	}
	if c == 224 {
		goto f
	}
	if c == 252 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(F+G) <= uint32(aq) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return 15
f:
	goto w
x:
	H = F << 2
	if H == 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ar+G<<2, E, H)
y:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as + at
	goto c
m:
	n = 129
	goto n
o:
	o = 64
	goto p
a:
	j = 0
	goto i
j:
	e = f - o + (K-n)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	if uint32(e) < 11104 {
		goto z
	}
	if g < 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = az + -1
A:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(S+T) <= uint32(aA) {
		goto B
	}
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = U
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(U)
	goto b
r:
	Q = N << 2
	if Q == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aw+O<<2, L, Q)
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax + ay
	goto a
z:
	if 1879 < uint32(e+-8836) {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aE+W<<2))) = e + 48508
	goto a
B:
	V = S << 2
	if V == 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aB+T<<2, R, V)
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC + aD
	goto a
D:
	p = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	if p != 2097151 {
		goto F
	}
	if g < 0 {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF + -1
G:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Y+Z) <= uint32(aG) {
		goto H
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aa
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aa)
	goto b
F:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aK+ac<<2))) = p
	goto a
H:
	ab = Y << 2
	if ab == 0 {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aH+Z<<2, X, ab)
I:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI + aJ
	goto a
}
func Fn2323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, Y, Z, aa, ab, w, x, ac, d, ad, g, ae, af, p, ag int32
	var ah, j, ai, E, F, G, H, aj, ak, al, k, I, am, an, J, ao int32
	var ap, aq, ar, y, as, z, at, A, au, av, K, v, aw, B, L, e int32
	var ax, h, ay, az, q, aA, aB, l, aC, N, O, P, Q, aD, aE, r int32
	var aF, aG, aH, C, D, aI, f, aJ, i, aK, aL, s, aM, aN, n, aO int32
	var R, S, T, U, aP, aQ, aR, o, aS, t, u, aT, V, W, aU int32
	_, _, _ = aa, aq, aG
	X = m.G0
	c = X - 16
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch Y {
	case 0:
		goto i
	default:
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	}
	if l1 != 2 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	aG = Fn2298(m, 11246988, l0+12, 741, c+8)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2198(m, 11246988)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == 0 {
		goto n
	}
	D = 0
	aI = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(C+aI)+16)) = uint8(D)
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == D {
		o = D
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(i) < uint32(aJ) {
		goto o
	}
	o = f
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	aF = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	I = 1
	m.StepsLeft = b - 1
	Fn5447(m, c+8, I)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = 16
	ao = 91
	*(*uint8)(unsafe.Add(a, uint32(an+J))) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 1
	m.StepsLeft = b - 1
	aq = Fn2302(m, l0+J, 741, c+8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		A = I
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = as + 1
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) < uint32(at) {
		K = y
		v = z
		goto q
	}
	A = z
p:
	m.StepsLeft = b - 1
	Fn5447(m, c+8, A)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = av
	v = A
q:
	aw = 93
	*(*uint8)(unsafe.Add(a, uint32(K+v+15))) = uint8(aw)
	B = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(L+v)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = v
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == B {
		r = B
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(h) < uint32(ax) {
		goto r
	}
	r = e
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aa = Fn2301(m, Z, 741, c+8)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == 0 {
		goto s
	}
	x = 0
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(w+ac)+16)) = uint8(x)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == x {
		k = x
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(g) < uint32(ad) {
		goto t
	}
	k = d
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	goto c
a:
	m.StepsLeft = b
	return 0
s:
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	k = al
	goto d
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn5417(m, d, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ah & -513
	k = p
	goto d
f:
	m.StepsLeft = b - 1
	j = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(g) < uint32(E) {
		goto u
	}
	F = E
v:
	G = F + 1
	if G == 0 {
		goto w
	}
	H = 16
	base.MemoryCopy(m, j+H, d+H, G)
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&64 != 0 {
		k = j
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + -1
	k = j
	goto d
u:
	F = g
	goto v
r:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if az != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	q = Fn5417(m, e, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aB & -513
	r = q
	goto e
g:
	m.StepsLeft = b - 1
	l = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(h) < uint32(N) {
		goto x
	}
	O = N
y:
	P = O + 1
	if P == 0 {
		goto z
	}
	Q = 16
	base.MemoryCopy(m, l+Q, e+Q, P)
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aD&64 != 0 {
		r = l
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + -1
	r = l
	goto e
x:
	O = h
	goto y
m:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	u = Fn5415(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	V = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	W = u + 16
	if t == V {
		goto A
	}
	base.MemoryCopy(m, W, aS, t)
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(W+t))) = uint8(aU)
	goto c
n:
	aR = *(*int32)(unsafe.Add(a, _consts[17]))
	o = aR
	goto b
o:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aK&64 != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if aL != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn5417(m, f, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aN & -513
	o = s
	goto b
h:
	m.StepsLeft = b - 1
	n = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(i) < uint32(R) {
		goto B
	}
	S = R
C:
	T = S + 1
	if T == 0 {
		goto D
	}
	U = 16
	base.MemoryCopy(m, n+U, f+U, T)
D:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aP&64 != 0 {
		o = n
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + -1
	o = n
	goto b
B:
	S = i
	goto C
}
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, c, aC, d, f, j, aD, t, aE, K, u, g, L, o, N, aF int32
	var O, P, Q, R, aG, aH, aI, aJ, v, S, w, aK, x, aL, T, aM int32
	var U, V, W, aN, y, X, z, aO, A, aP, Y, aQ, Z, aa, ab, aR int32
	var aS, k, e, aT, p, aU, q, aV, r, aW, B, h, ac, ad, ae, af int32
	var C, ag, ah, ai, D, aj, ak, aX, l, n, E, al, F, aY, G, aZ int32
	var am, a0, an, ao, ap, a1, H, aq, I, a2, J, a3, ar, a4, as, at int32
	var au, a5, a6, i, av, aw, a7, ax, ay, az, a8, a9, ba, bb, aA, s int32
	var bc, bd int32
	aB = m.G0
	c = aB - 96
	m.G0 = c
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch aC + -6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if av != 10 {
		ax = l2
		ay = av
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	ax = aw + 8
	ay = a7
m:
	az = ay & 255
	switch az {
	case 0:
		aA = 8464064
		goto h
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 8:
		goto p
	}
	m.StepsLeft = b - 1
	bb = Fn3416(m, az)
	a = m.M
	b = m.StepsLeft
	s = bb
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + 16
	m.StepsLeft = b - 1
	Fn5353(m, 8458579, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn2488(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
k:
	d = l1 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == j {
		goto i
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d+j))))
	t = base.I32_extend8_s(aD)
	if t < 33 {
		goto g
	}
	if t == 58 {
		goto g
	}
	if t&255 == 127 {
		goto g
	}
	j = j + 1
	goto q
i:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) <= uint32(g) {
		goto s
	}
	L = 1
	o = K + 16 + g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch N + -10 {
	case 0:
		goto t
	case 1, 2:
		i = L
		goto c
	case 3:
		goto u
	default:
	}
	if N != 0 {
		i = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	m.StepsLeft = b - 1
	Fn5355(m, 8443804, c+64)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
v:
	if uint32(f) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	m.StepsLeft = b - 1
	Fn5355(m, 8416958, c+80)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
g:
	goto v
a:
	m.StepsLeft = b
	return
c:
	g = i + g
	goto r
s:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		x = f
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = S + f
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) < uint32(aK) {
		U = w
		V = v
		W = S
		goto x
	}
	x = w
w:
	m.StepsLeft = b - 1
	Fn5447(m, l0, x)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = x
	V = T
	W = aM
x:
	if f == 0 {
		goto y
	}
	base.MemoryCopy(m, V+W+16, d, f)
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = U
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto z
	}
	A = 2
A:
	m.StepsLeft = b - 1
	Fn5447(m, l0, A)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = Y
	aa = A
	ab = aQ
B:
	aR = 8250
	*(*uint16)(unsafe.Add(a, uint32(Z+ab)+16)) = uint16(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aa
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = k + 16
	if e&3 == 0 {
		h = e
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aT != 0 {
		goto C
	}
	n = e - e
D:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		G = n
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = al + n
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(aY) {
		an = F
		ao = al
		ap = E
		goto F
	}
	G = F
E:
	m.StepsLeft = b - 1
	Fn5447(m, l0, G)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = G
	ao = a0
	ap = am
F:
	if n == 0 {
		goto G
	}
	base.MemoryCopy(m, ap+ao+16, e, n)
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = an
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != 0 {
		goto H
	}
	J = 2
I:
	m.StepsLeft = b - 1
	Fn5447(m, l0, J)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = ar
	at = J
	au = a4
J:
	a5 = 2573
	*(*uint16)(unsafe.Add(a, uint32(as+au)+16)) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = at
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn5355(m, 8443942, c+16)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	Fn5355(m, 8443736, c+32)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
t:
	if uint32(u-g) < 2 {
		goto L
	}
	Q = 2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if R == 9 {
		i = Q
		goto c
	}
	if R == 32 {
		i = Q
		goto c
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	m.StepsLeft = b - 1
	Fn5355(m, 8443874, c+48)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if aF != 10 {
		goto K
	}
	if uint32(u-g) < 3 {
		goto j
	}
	O = 3
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if P == 32 {
		i = O
		goto c
	}
	if P != 9 {
		goto j
	}
	i = O
	goto c
z:
	X = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = X + 2
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(aO) {
		Z = y
		aa = z
		ab = X
		goto B
	}
	A = z
	goto A
e:
	n = l - e
	goto D
d:
	ac = h + -5
	ad = h + -4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 4
	af = ac + ae
	C = ad + ae
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = C
		goto M
	}
	ai = af
	D = C
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aX != 0 {
		ai = ak
		D = D + aj
		goto N
	}
	l = ak
	goto e
C:
	p = k + 17
	if p&3 == 0 {
		h = p
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aU == 0 {
		l = p
		goto e
	}
	q = k + 18
	if q&3 == 0 {
		h = q
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aV == 0 {
		l = q
		goto e
	}
	r = k + 19
	if r&3 == 0 {
		h = r
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aW == 0 {
		l = r
		goto e
	}
	B = k + 20
	if B&3 != 0 {
		l = B
		goto e
	}
	h = B
	goto d
H:
	aq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = aq + 2
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(a2) {
		as = H
		at = I
		au = aq
		goto J
	}
	J = I
	goto I
h:
	s = aA
	goto f
o:
	aA = 8477836
	goto h
n:
	s = 8481809
	goto f
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	s = ba + 16
	goto f
}
func Fn2488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, h, x, y, d, i, l, z, A, f, n, j, k, B, o int32
	var C, e, p, q, r, D, s, t, u, E, F, G, H, v, g, I int32
	var J int32
	w = m.G0
	c = w - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = y
	i = x
	l = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if z&4 == 0 {
		goto g
	}
	f = l
	n = d + 16
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 0 {
		goto c
	}
	if f == 0 {
		goto i
	}
	k = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f + k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + k
	m.StepsLeft = b - 1
	Fn5353(m, 8498011, c+k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = A
	n = d + 24
	goto h
c:
	d = n
	i = i + -1
	l = f
	goto f
i:
	if j != 10 {
		e = d
		p = j
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	e = o + 8
	p = C
j:
	if p&255 == 6 {
		goto k
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q != 10 {
		s = e
		t = q
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	t = D
l:
	u = t & 255
	switch u {
	case 0:
		v = 8464064
		goto e
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	H = Fn3416(m, u)
	a = m.M
	b = m.StepsLeft
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + 16
	m.StepsLeft = b - 1
	Fn5353(m, 8496799, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto b
	}
d:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn2487(m, l0, l1, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	goto c
e:
	g = v
	goto a
n:
	v = 8477836
	goto e
m:
	g = 8481809
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = G + 16
	goto a
}
func Fn2502(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ce, c, cf, aE, cg, r, s, ch, ci, aF, cj, ck, aG, aH, aI, aJ int32
	var cl, q, cm, t, aK, cn, aL, co, d, u, n, aM, aN, cp, aO, aP int32
	var aQ, v, w, x, cq, cr, aR, aS, aT, y, cs, aU, ct, z, e, A int32
	var aV, cu, aW, aX, aY, B, C, D, cv, cw, aZ, a0, a1, E, cx, a2 int32
	var cy, F, f, G, a3, cz, a4, a5, a6, H, I, J, cA, cB, a7, a8 int32
	var a9, K, cC, ba, cD, L, g, N, bb, cE, bc, bd, be, O, P, Q int32
	var cF, cG, bf, bg, bh, R, cH, bi, cI, S, h, T, bj, cJ, bk, bl int32
	var bm, U, V, W, cK, cL, bn, bo, bp, X, cM, bq, cN, Y, i, Z int32
	var br, cO, bs, bt, bu, aa, ab, ac, cP, cQ, bv, bw, bx, ad, cR, by int32
	var cS, ae, j, af, bz, cT, bA, bB, bC, ag, ah, ai, cU, cV, bD, bE int32
	var bF, aj, cW, bG, cX, ak, k, al, bH, cY, bI, bJ, bK, am, an, ao int32
	var cZ, c0, bL, bM, bN, ap, c1, bO, c2, aq, l, ar, bP, c3, bQ, bR int32
	var bS, as, at, au, c4, c5, bT, bU, bV, av, c6, bW, c7, bX, o, bY int32
	var bZ, c8, b0, b1, b2, aw, ax, ay, c9, da, b3, b4, b5, az, db, dc int32
	var dd, de, b6, p, df, b7, dg, b8, b9, ca, aA, aB, aC, dh, di, cb int32
	var cc, cd, aD, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	_ = dr
	ce = m.G0
	c = ce - 32
	m.G0 = c
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cf == 2 {
		goto v
	}
	aE = 2
	m.StepsLeft = b - 1
	Fn3420(m, aE, aE)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	r = 0
	aG = 1
	aH = r
	aI = r
	aJ = r
w:
	m.StepsLeft = b - 1
	Fn3421(m, aG, aJ, 0, aH, aI)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if cm != 0 {
		goto x
	}
	d = q + 8
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aM = *(*int32)(unsafe.Add(a, _consts[25]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+172))
	cp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if n != cp {
		z = aM
		e = n
		A = u
		goto y
	}
	aO = 16
	aP = u + aO
	aQ = aN + aO
	if aP != aQ {
		goto z
	}
	y = 0
f:
	if y == 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, _consts[25]))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	z = cs
	e = ct
	A = aU
y:
	aV = *(*int32)(unsafe.Add(a, uint32(z)+212))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if e != cu {
		F = z
		f = e
		G = A
		goto A
	}
	aW = 16
	aX = A + aW
	aY = aV + aW
	if aX != aY {
		goto B
	}
	E = 0
h:
	if E == 0 {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, _consts[25]))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	F = cx
	f = cy
	G = a2
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+216))
	cz = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if f != cz {
		L = F
		g = f
		N = G
		goto C
	}
	a4 = 16
	a5 = G + a4
	a6 = a3 + a4
	if a5 != a6 {
		goto D
	}
	K = 0
i:
	if K == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, _consts[25]))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	L = cC
	g = cD
	N = ba
C:
	bb = *(*int32)(unsafe.Add(a, uint32(L)+176))
	cE = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if g != cE {
		S = L
		h = g
		T = N
		goto E
	}
	bc = 16
	bd = N + bc
	be = bb + bc
	if bd != be {
		goto F
	}
	R = 0
k:
	if R == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, _consts[25]))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	S = cH
	h = cI
	T = bi
E:
	bj = *(*int32)(unsafe.Add(a, uint32(S)+116))
	cJ = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if h != cJ {
		Y = S
		i = h
		Z = T
		goto G
	}
	bk = 16
	bl = T + bk
	bm = bj + bk
	if bl != bm {
		goto H
	}
	X = 0
l:
	if X == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, _consts[25]))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Y = cM
	i = cN
	Z = bq
G:
	br = *(*int32)(unsafe.Add(a, uint32(Y)+180))
	cO = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if i != cO {
		ae = Y
		j = i
		af = Z
		goto J
	}
	bs = 16
	bt = Z + bs
	bu = br + bs
	if bt != bu {
		goto K
	}
	ad = 0
m:
	if ad == 0 {
		goto L
	}
	cR = *(*int32)(unsafe.Add(a, _consts[25]))
	by = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ae = cR
	j = cS
	af = by
J:
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if j != cT {
		ak = ae
		k = j
		al = af
		goto M
	}
	bA = 16
	bB = af + bA
	bC = bz + bA
	if bB != bC {
		goto N
	}
	aj = 0
n:
	if aj == 0 {
		goto O
	}
	cW = *(*int32)(unsafe.Add(a, _consts[25]))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ak = cW
	k = cX
	al = bG
M:
	bH = *(*int32)(unsafe.Add(a, uint32(ak)+208))
	cY = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if k != cY {
		aq = ak
		l = k
		ar = al
		goto P
	}
	bI = 16
	bJ = al + bI
	bK = bH + bI
	if bJ != bK {
		goto Q
	}
	ap = 0
o:
	if ap == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[25]))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aq = c1
	l = c2
	ar = bO
P:
	bP = *(*int32)(unsafe.Add(a, uint32(aq)+168))
	c3 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if l != c3 {
		bX = aq
		o = l
		bY = ar
		goto R
	}
	bQ = 16
	bR = ar + bQ
	bS = bP + bQ
	if bR != bS {
		goto S
	}
	av = 0
q:
	if av == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[25]))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = c6
	o = c7
	bY = bW
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+244))
	c8 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if o != c8 {
		goto r
	}
	b0 = 16
	b1 = bY + b0
	b2 = bZ + b0
	if b1 != b2 {
		goto T
	}
	az = 0
s:
	if az != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5111(m, d)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
b:
	if d != c+8 {
		goto U
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	dr = Fn3543(m, dq, c+8)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
v:
	s = l0 + 64
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ch != 6 {
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ci
	goto d
a:
	m.StepsLeft = b
	return
V:
	aF = 2
	m.StepsLeft = b - 1
	cj = Fn3453(m, s, c+28, aF)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		goto d
	}
	aG = 9
	aH = 4
	aI = s
	aJ = aF
	goto w
x:
	t = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	cn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	aL = c + 8
	if aK&65280 == 0 {
		d = aL
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = co + 1
	d = aL
	goto e
p:
	m.StepsLeft = b - 1
	Fn5113(m, d)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
O:
	m.StepsLeft = b - 1
	Fn5121(m, d)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto b
L:
	m.StepsLeft = b - 1
	Fn5119(m, d)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn5110(m, d)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn5108(m, d)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
z:
	v = aP
	w = aQ
	x = n
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto X
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aR = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[12]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[12]))))
	if aS == aT {
		v = v + aR
		w = w + aR
		x = x + -1
		goto W
	}
	y = aS - aT
	goto f
X:
	y = base.B2i32(uint32(n) < uint32(n)) - base.B2i32(uint32(n) < uint32(n))
	goto f
B:
	B = aX
	C = aY
	D = e
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto Z
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aZ = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[12]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[12]))))
	if a0 == a1 {
		B = B + aZ
		C = C + aZ
		D = D + -1
		goto Y
	}
	E = a0 - a1
	goto h
Z:
	E = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto h
D:
	H = a5
	I = a6
	J = f
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto ab
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a7 = 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[12]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[12]))))
	if a8 == a9 {
		H = H + a7
		I = I + a7
		J = J + -1
		goto aa
	}
	K = a8 - a9
	goto i
ab:
	K = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto i
F:
	O = bd
	P = be
	Q = g
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		goto ad
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bf = 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[12]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[12]))))
	if bg == bh {
		O = O + bf
		P = P + bf
		Q = Q + -1
		goto ac
	}
	R = bg - bh
	goto k
ad:
	R = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto k
r:
	if d != c+8 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	df = *(*int32)(unsafe.Add(a, _consts[25]))
	b7 = *(*int32)(unsafe.Add(a, uint32(df)+184))
	dg = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if p != dg {
		goto t
	}
	b8 = 16
	b9 = b6 + b8
	ca = b7 + b8
	if b9 != ca {
		goto af
	}
	aD = 0
u:
	if aD != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8484047, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto c
I:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dc == 6 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5114(m, d)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
H:
	U = bl
	V = bm
	W = h
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto ah
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bn = 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[12]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[12]))))
	if bo == bp {
		U = U + bn
		V = V + bn
		W = W + -1
		goto ag
	}
	X = bo - bp
	goto l
ah:
	X = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto l
K:
	aa = bt
	ab = bu
	ac = i
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto aj
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bv = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[12]))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[12]))))
	if bw == bx {
		aa = aa + bv
		ab = ab + bv
		ac = ac + -1
		goto ai
	}
	ad = bw - bx
	goto m
aj:
	ad = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto m
N:
	ag = bB
	ah = bC
	ai = j
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		goto al
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bD = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[12]))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[12]))))
	if bE == bF {
		ag = ag + bD
		ah = ah + bD
		ai = ai + -1
		goto ak
	}
	aj = bE - bF
	goto n
al:
	aj = base.B2i32(uint32(j) < uint32(j)) - base.B2i32(uint32(j) < uint32(j))
	goto n
Q:
	am = bJ
	an = bK
	ao = k
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto an
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bL = 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[12]))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[12]))))
	if bM == bN {
		am = am + bL
		an = an + bL
		ao = ao + -1
		goto am
	}
	ap = bM - bN
	goto o
an:
	ap = base.B2i32(uint32(k) < uint32(k)) - base.B2i32(uint32(k) < uint32(k))
	goto o
S:
	as = bR
	at = bS
	au = l
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 0 {
		goto ap
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bT = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[12]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[12]))))
	if bU == bV {
		as = as + bT
		at = at + bT
		au = au + -1
		goto ao
	}
	av = bU - bV
	goto q
ap:
	av = base.B2i32(uint32(l) < uint32(l)) - base.B2i32(uint32(l) < uint32(l))
	goto q
T:
	aw = b1
	ax = b2
	ay = o
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == 0 {
		goto ar
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	b3 = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[12]))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[12]))))
	if b4 == b5 {
		aw = aw + b3
		ax = ax + b3
		ay = ay + -1
		goto aq
	}
	az = b4 - b5
	goto s
ar:
	az = base.B2i32(uint32(o) < uint32(o)) - base.B2i32(uint32(o) < uint32(o))
	goto s
t:
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8484109, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto c
af:
	aA = b9
	aB = ca
	aC = p
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 0 {
		goto at
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cb = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[12]))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[12]))))
	if cc == cd {
		aA = aA + cb
		aB = aB + cb
		aC = aC + -1
		goto as
	}
	aD = cc - cd
	goto u
at:
	aD = base.B2i32(uint32(p) < uint32(p)) - base.B2i32(uint32(p) < uint32(p))
	goto u
}
func Fn2687(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, c, aR, S, aS, C, n, aT, T, U, aU, aV, aW, d, V, aX int32
	var g, aY, o, aZ, p, a0, q, a1, D, h, W, X, Y, Z, E, aa int32
	var ab, ac, F, ad, ae, a2, k, af, r, a3, ag, ah, a4, a5, a6, e int32
	var ai, a7, i, a8, s, a9, t, ba, u, bb, G, j, aj, ak, al, am int32
	var H, an, ao, ap, I, aq, ar, bc, l, as, J, f, at, bd, be, K int32
	var L, bf, au, N, av, v, w, bg, aw, bh, bi, ax, O, ay, P, az int32
	var bj, bk, bl, bm, Q, bn, bo, x, aA, bp, bq, aB, br, bs, aC, bt int32
	var aD, aE, aF, aG, aH, bu, bv, bw, bx, by, aI, bz, bA, bB, bC, aJ int32
	var bD, R, aK, bE, bF, bG, bH, bI, bJ, bK, aL, aM, bL, aN, aO, aP int32
	var y, z, A, B, bM int32
	_, _, _, _ = bd, bt, bF, bI
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aR == 2 {
		goto o
	}
	S = 2
	m.StepsLeft = b - 1
	Fn3420(m, S, S)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	C = 0
	y = 1
	z = C
	A = C
	B = C
g:
	m.StepsLeft = b - 1
	Fn3421(m, y, B, 0, A, z)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
o:
	n = l0 + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT != 6 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
	d = T
q:
	if d == 0 {
		goto i
	}
	V = 16
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = d + V
	if g&3 == 0 {
		h = g
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aY != 0 {
		goto r
	}
	af = g - g
s:
	if aX == af {
		goto i
	}
	y = 9
	z = n
	A = V
	B = 1
	goto g
a:
	m.StepsLeft = b
	return
j:
	y = 9
	z = aO
	A = 16
	B = aP
	goto g
p:
	U = 1
	m.StepsLeft = b - 1
	aU = Fn3453(m, n, c+28, U)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		aO = n
		aP = U
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = aW
	goto q
i:
	r = l0 + 64
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a3 != 6 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	e = ag
u:
	if e == 0 {
		goto k
	}
	ai = 16
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = e + ai
	if i&3 == 0 {
		j = i
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a8 != 0 {
		goto v
	}
	as = i - i
w:
	if a7 == as {
		goto k
	}
	y = 9
	z = r
	A = ai
	B = 2
	goto g
d:
	af = k - g
	goto s
b:
	W = h + -5
	X = h + -4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 4
	Z = W + Y
	E = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = E
		goto x
	}
	ac = Z
	F = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = ac + ad
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a2 != 0 {
		ac = ae
		F = F + ad
		goto y
	}
	k = ae
	goto d
r:
	o = d + 17
	if o&3 == 0 {
		h = o
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aZ == 0 {
		k = o
		goto d
	}
	p = d + 18
	if p&3 == 0 {
		h = p
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a0 == 0 {
		k = p
		goto d
	}
	q = d + 19
	if q&3 == 0 {
		h = q
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a1 == 0 {
		k = q
		goto d
	}
	D = d + 20
	if D&3 != 0 {
		k = D
		goto d
	}
	h = D
	goto b
t:
	ah = 2
	m.StepsLeft = b - 1
	a4 = Fn3453(m, r, c+24, ah)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		aO = r
		aP = ah
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = a6
	goto u
k:
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	if J != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
e:
	as = l - i
	goto w
c:
	aj = j + -5
	ak = j + -4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 4
	am = aj + al
	H = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = H
		goto A
	}
	ap = am
	I = H
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 1
	ar = ap + aq
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bc != 0 {
		ap = ar
		I = I + aq
		goto B
	}
	l = ar
	goto e
v:
	s = e + 17
	if s&3 == 0 {
		j = s
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a9 == 0 {
		l = s
		goto e
	}
	t = e + 18
	if t&3 == 0 {
		j = t
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ba == 0 {
		l = t
		goto e
	}
	u = e + 19
	if u&3 == 0 {
		j = u
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bb == 0 {
		l = u
		goto e
	}
	G = e + 20
	if G&3 != 0 {
		l = G
		goto e
	}
	j = G
	goto c
z:
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if at != 0 {
		K = at
		goto C
	}
	m.StepsLeft = b - 1
	bd = Fn5285(m, f)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = be
C:
	L = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	au = *(*int32)(unsafe.Add(a, uint32(L+(bf|K)<<2)))
	if au == -1 {
		goto l
	}
	N = L + au
	av = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if av == f {
		P = N
		goto m
	}
	v = N
	w = av
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bg != K {
		goto h
	}
	if w == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aw != bh {
		goto h
	}
	m.StepsLeft = b - 1
	bi = Fn7207(m, w+16, f+16, aw)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		P = v
		goto m
	}
h:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ax == -1 {
		goto l
	}
	O = L + ax
	ay = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ay != f {
		v = O
		w = ay
		goto D
	}
	P = O
m:
	az = P
E:
	if az == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bk = Fn2813(m, bj+16)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
l:
	az = 0
	goto E
F:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = 16
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bo = m.G0
	x = bo - Q
	m.G0 = x
	m.StepsLeft = b - 1
	aA = Fn7001(m, bm+Q, x+8, 28034736, 28034740, 1)
	a = m.M
	b = m.StepsLeft
	if aA == -1 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, _consts[27]))
	bq = 28034728
	m.StepsLeft = b - 1
	aB = Fn7001(m, bn+Q, x+12, bq, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	if aB == -1 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	bs = Fn6995(m, aA, bp, aB, br)
	a = m.M
	b = m.StepsLeft
	aC = bs
G:
	m.G0 = x + 16
	if aC != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 52
	bt = 0
	aD = *(*int32)(unsafe.Add(a, _consts[29]))
	aE = *(*int32)(unsafe.Add(a, _consts[30]))
	if aE != 0 {
		aG = aE
		goto I
	}
	aF = 28034768
	*(*int32)(unsafe.Add(a, _consts[30])) = aF
	aG = aF
I:
	if 76 < uint32(aD) {
		goto J
	}
	aH = aD
K:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[31]))))
	bv = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	m.StepsLeft = b - 1
	bw = Fn7088(m, bu+10414028, bv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
L:
	bG = *(*int32)(unsafe.Add(a, _consts[26]))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bI = Fn5247(m, bG, bH)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aN = 3
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bK + aL
	aM = 2
	m.StepsLeft = b - 1
	Fn6840(m, 0, aM, 8565525, c+aL)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aN = aM
	goto M
H:
	by = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = 16
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bA = Fn2896(m, by+aI, bz+aI, 1024)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = bC + 16
	if bA != 0 {
		goto N
	}
	bD = m.G0
	R = bD - 16
	m.G0 = R
	m.StepsLeft = b - 1
	aK = Fn7001(m, aJ, R+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	if aK != -1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
P:
	m.G0 = R + 16
	goto L
n:
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	aC = -1
	goto G
J:
	aH = 0
	goto K
O:
	bE = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	bF = Fn6996(m, aK, bE)
	a = m.M
	b = m.StepsLeft
	goto P
}
func Fn2900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, g, d5, d, aV, d6, d7, d8, d9, ea, W, bp, bq, b3, b4, eb int32
	var aW, br, b5, bs, ec, bt, ed, b6, ee, bu, b7, b8, b9, bv, ef, bw int32
	var eg, bx, eh, ei, by, ca, ej, aX, cb, ek, cc, el, em, en, X, eo int32
	var ep, cd, eq, er, e, E, f, c, ce, es, Y, cf, cg, Z, et, aa int32
	var ch, ci, ab, eu, ac, cj, ck, ad, ev, cl, x, h, i, ew, aY, bz int32
	var ex, cm, cn, co, bA, bB, aZ, F, G, a0, cp, ey, cq, cr, cs, ez int32
	var ae, ct, cu, af, eA, ag, cv, cw, ah, eB, ai, cx, cy, aj, eC, cz int32
	var y, j, k, eD, a1, bC, eE, cA, cB, cC, bD, bE, a2, H, I, a3 int32
	var cD, eF, cE, cF, cG, eG, ak, cH, cI, al, eH, am, cJ, cK, an, eI int32
	var ao, cL, cM, ap, eJ, cN, z, l, n, eK, a4, bF, eL, cO, cP, cQ int32
	var bG, bH, a5, J, K, a6, cR, eM, cS, cT, cU, eN, aq, cV, cW, ar int32
	var eO, as, cX, cY, at, eP, au, cZ, c0, av, eQ, c1, A, o, p, eR int32
	var a7, bI, eS, c2, c3, c4, bJ, bK, a8, L, N, a9, c5, eT, c6, c7 int32
	var c8, eU, aw, c9, da, ax, eV, ay, db, dc, az, eW, aA, dd, de, aB int32
	var eX, df, B, q, r, eY, ba, bL, eZ, dg, dh, di, bM, bN, bb, O int32
	var P, bc, dj, e0, dk, dl, dm, e1, aC, dn, do, aD, e2, aE, dp, dq int32
	var aF, e3, aG, dr, ds, aH, e4, dt, C, s, t, e5, bd, bO, e6, du int32
	var dv, dw, bP, bQ, be, Q, R, bf, dx, e7, dy, dz, dA, e8, aI, dB int32
	var dC, aJ, e9, aK, dD, dE, aL, fa, aM, dF, dG, aN, fb, dH, D, u int32
	var v, fc, bg, bR, fd, dI, dJ, dK, bS, bT, bh, S, T, bi, dL, fe int32
	var dM, dN, bU, ff, bV, fg, bW, fh, fi, bj, dO, dP, U, aO, V, dQ int32
	var aP, bX, aQ, fj, fk, fl, dR, dS, fm, bk, bl, bm, bn, aR, fn, fo int32
	var fp, dT, dU, bo, fq, fr, fs, dV, bY, dW, bZ, ft, b0, fu, dX, fv int32
	var b1, dY, dZ, aS, d0, aT, b2, fw, fx, d1, fy, d2, d3, fz, fA, fB int32
	var d4, fC, aU int32
	_ = ea
	w = l2
	g = l3
	d5 = m.G0
	d = d5 - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	ea = base.B2i32(l4 == -1)
	W = d7
	bp = d8
	bq = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == 0 {
		goto R
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if b3 == 6 {
		goto S
	}
	if b3 == 0 {
		aU = bq
		goto j
	}
	m.StepsLeft = b - 1
	b4 = Fn5123(m, W)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	e = b4
	E = b4
T:
	f = e + 16
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = 0
	if f&3 == ce {
		goto B
	}
	if c == 0 {
		goto B
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if es != w&255 {
		goto U
	}
	F = f
	G = c
k:
	a0 = F
	cp = G
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if ey != w&255 {
		goto W
	}
	cr = a0
X:
	if cr != 0 {
		goto i
	}
	cs = 0
	if f&3 == cs {
		goto C
	}
	if c == 0 {
		goto C
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ez != g&255 {
		goto Y
	}
	H = f
	I = c
l:
	a3 = H
	cD = I
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if eF != g&255 {
		goto aa
	}
	cF = a3
ab:
	if cF != 0 {
		goto i
	}
	if l4 == -1 {
		goto ac
	}
	cG = 0
	if f&3 == cG {
		goto D
	}
	if c == 0 {
		goto D
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eG != l4&255 {
		goto ad
	}
	J = f
	K = c
m:
	a6 = J
	cR = K
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if eM != l4&255 {
		goto af
	}
	cT = a6
ag:
	if cT != 0 {
		goto i
	}
ac:
	cU = 0
	if f&3 == cU {
		goto E
	}
	if c == 0 {
		goto E
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eN != 10 {
		goto ah
	}
	L = f
	N = c
n:
	a9 = L
	c5 = N
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if eT != 10 {
		goto aj
	}
	c7 = a9
ak:
	if c7 != 0 {
		goto i
	}
	c8 = 0
	if f&3 == c8 {
		goto F
	}
	if c == 0 {
		goto F
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eU != 13 {
		goto al
	}
	O = f
	P = c
o:
	bc = O
	dj = P
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if e0 != 13 {
		goto an
	}
	dl = bc
ao:
	if dl != 0 {
		goto i
	}
	dm = 0
	if f&3 == dm {
		goto G
	}
	if c == 0 {
		goto G
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e1 != 9 {
		goto ap
	}
	Q = f
	R = c
p:
	bf = Q
	dx = R
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if e7 != 9 {
		goto ar
	}
	dz = bf
as:
	if dz != 0 {
		goto i
	}
	dA = 0
	if f&3 == dA {
		goto H
	}
	if c == 0 {
		goto H
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e8 != 32 {
		goto at
	}
	S = f
	T = c
q:
	bi = S
	dL = T
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if fe != 32 {
		goto av
	}
	dN = bi
aw:
	if dN == 0 {
		goto ax
	}
i:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU != 0 {
		goto ay
	}
	bW = 1
az:
	m.StepsLeft = b - 1
	Fn5447(m, d+8, bW)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = bW
	dO = fi
aA:
	*(*uint8)(unsafe.Add(a, uint32(dO+bj+15))) = uint8(g)
	dP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = bj
	U = bj
	aO = f
	V = dP
	dQ = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f+c) <= uint32(aO) {
		goto aC
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if l4 == -1 {
		goto aD
	}
	if l4 == aP {
		bk = U
		bl = aP
		bm = V
		bn = 1
		goto r
	}
aD:
	bX = 0
	if dQ != 0 {
		bk = U
		bl = aP
		bm = V
		bn = bX
		goto r
	}
	if aP != g {
		bk = U
		bl = aP
		bm = V
		bn = bX
		goto r
	}
	aQ = U + 1
	fj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(aQ) < uint32(fj) {
		dR = V
		goto aE
	}
	m.StepsLeft = b - 1
	Fn5447(m, d+8, aQ)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dR = fl
aE:
	*(*uint8)(unsafe.Add(a, uint32(dR+aQ+15))) = uint8(g)
	dS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = aQ
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	bk = aQ
	bl = fm
	bm = dS
	bn = bX
r:
	aR = bk + 1
	fn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(aR) < uint32(fn) {
		dT = bm
		goto aF
	}
	m.StepsLeft = b - 1
	Fn5447(m, d+8, aR)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dT = fp
aF:
	*(*uint8)(unsafe.Add(a, uint32(dT+aR+15))) = uint8(bl)
	dU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = aR
	U = aR
	aO = aO + 1
	V = dU
	dQ = bn
	goto aB
j:
	W = W + (d6<<1&8 ^ 24)
	bp = bp + -1
	bq = aU
	goto Q
S:
	er = *(*int32)(unsafe.Add(a, uint32(W)))
	e = er
	E = 0
	goto T
R:
	if l5 == 0 {
		goto aG
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if br == 0 {
		bt = aW
		goto aH
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = b5 + aW
	ec = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bs) < uint32(ec) {
		bu = bs
		b7 = br
		b8 = b5
		goto aI
	}
	bt = bs
aH:
	m.StepsLeft = b - 1
	Fn5447(m, d+8, bt)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	bu = bt
	b7 = b6
	b8 = ee
aI:
	if aW == 0 {
		aX = bu
		goto I
	}
	b9 = 16
	base.MemoryCopy(m, b7+b8+b9, l5+b9, aW)
	aX = bu
I:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(cb+aX)+16)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = aX
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	el = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	m.StepsLeft = b - 1
	em = Fn2934(m, l0, cc+16, el)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == 0 {
		goto s
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if eo&64 != 0 {
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	cd = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cd
	if cd != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5416(m, X)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
s:
	m.G0 = d + 16
	m.StepsLeft = b
	return em
a:
	m.StepsLeft = b
	return 0
aG:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bv != 0 {
		goto aJ
	}
	bx = 1
aK:
	m.StepsLeft = b - 1
	Fn5447(m, d+8, bx)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = bx
	ca = ei
aL:
	ej = 10
	*(*uint8)(unsafe.Add(a, uint32(ca+by+15))) = uint8(ej)
	aX = by
	goto I
aJ:
	ef = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = ef + 1
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bw) < uint32(eg) {
		by = bw
		ca = bv
		goto aL
	}
	bx = bw
	goto aK
t:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = aS
	aT = bq + 1
	if aT == d9 {
		goto aM
	}
	b2 = aS + 1
	fw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(b2) < uint32(fw) {
		d2 = aS
		d3 = d0
		goto aN
	}
	m.StepsLeft = b - 1
	Fn5447(m, d+8, b2)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	d2 = fy
	d3 = d1
aN:
	*(*uint8)(unsafe.Add(a, uint32(d3+d2)+16)) = uint8(w)
	fz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = b2
aM:
	if E == 0 {
		aU = aT
		goto j
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if fA&64 != 0 {
		aU = aT
		goto j
	}
	fB = *(*int32)(unsafe.Add(a, uint32(E)))
	d4 = fB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d4
	if d4 != 0 {
		aU = aT
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, E)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	aU = aT
	goto j
ax:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bY == 0 {
		b0 = c
		goto aO
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	bZ = dW + c
	ft = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bZ) < uint32(ft) {
		b1 = bZ
		dY = bY
		dZ = dW
		goto aP
	}
	b0 = bZ
aO:
	m.StepsLeft = b - 1
	Fn5447(m, d+8, b0)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	b1 = b0
	dY = dX
	dZ = fv
aP:
	if c == 0 {
		aS = b1
		goto t
	}
	base.MemoryCopy(m, dY+dZ+16, f, c)
	aS = b1
	goto t
u:
	cr = 0
	goto X
b:
	if x == 0 {
		goto u
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ew == w&255 {
		bB = h
		aZ = i
		goto J
	}
	if uint32(i) < 4 {
		bB = h
		aZ = i
		goto J
	}
	aY = h
	bz = i
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aY)))
	cm = ex ^ w&255*16843009
	cn = -2139062144
	if (16843008-cm|cm)&cn != cn {
		F = aY
		G = bz
		goto k
	}
	co = aY + 4
	bA = bz + -4
	if 3 < uint32(bA) {
		aY = co
		bz = bA
		goto aQ
	}
	bB = co
	aZ = bA
J:
	if aZ == 0 {
		goto u
	}
	F = bB
	G = aZ
	goto k
B:
	x = base.B2i32(c != ce)
	h = f
	i = c
	goto b
U:
	Y = c + -1
	cf = 0
	cg = base.B2i32(Y != cf)
	Z = e + 17
	if Z&3 == cf {
		x = cg
		h = Z
		i = Y
		goto b
	}
	if Y == 0 {
		x = cg
		h = Z
		i = Y
		goto b
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if et == w&255 {
		F = Z
		G = Y
		goto k
	}
	aa = c + -2
	ch = 0
	ci = base.B2i32(aa != ch)
	ab = e + 18
	if ab&3 == ch {
		x = ci
		h = ab
		i = aa
		goto b
	}
	if aa == 0 {
		x = ci
		h = ab
		i = aa
		goto b
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if eu == w&255 {
		F = ab
		G = aa
		goto k
	}
	ac = c + -3
	cj = 0
	ck = base.B2i32(ac != cj)
	ad = e + 19
	if ad&3 == cj {
		x = ck
		h = ad
		i = ac
		goto b
	}
	if ac == 0 {
		x = ck
		h = ad
		i = ac
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ev == w&255 {
		F = ad
		G = ac
		goto k
	}
	cl = c + -4
	x = base.B2i32(cl != 0)
	h = e + 20
	i = cl
	goto b
W:
	cq = cp + -1
	if cq != 0 {
		a0 = a0 + 1
		cp = cq
		goto V
	}
	goto u
v:
	cF = 0
	goto ab
c:
	if y == 0 {
		goto v
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eD == g&255 {
		bE = j
		a2 = k
		goto K
	}
	if uint32(k) < 4 {
		bE = j
		a2 = k
		goto K
	}
	a1 = j
	bC = k
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a1)))
	cA = eE ^ g&255*16843009
	cB = -2139062144
	if (16843008-cA|cA)&cB != cB {
		H = a1
		I = bC
		goto l
	}
	cC = a1 + 4
	bD = bC + -4
	if 3 < uint32(bD) {
		a1 = cC
		bC = bD
		goto aR
	}
	bE = cC
	a2 = bD
K:
	if a2 == 0 {
		goto v
	}
	H = bE
	I = a2
	goto l
C:
	y = base.B2i32(c != cs)
	j = f
	k = c
	goto c
Y:
	ae = c + -1
	ct = 0
	cu = base.B2i32(ae != ct)
	af = e + 17
	if af&3 == ct {
		y = cu
		j = af
		k = ae
		goto c
	}
	if ae == 0 {
		y = cu
		j = af
		k = ae
		goto c
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if eA == g&255 {
		H = af
		I = ae
		goto l
	}
	ag = c + -2
	cv = 0
	cw = base.B2i32(ag != cv)
	ah = e + 18
	if ah&3 == cv {
		y = cw
		j = ah
		k = ag
		goto c
	}
	if ag == 0 {
		y = cw
		j = ah
		k = ag
		goto c
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if eB == g&255 {
		H = ah
		I = ag
		goto l
	}
	ai = c + -3
	cx = 0
	cy = base.B2i32(ai != cx)
	aj = e + 19
	if aj&3 == cx {
		y = cy
		j = aj
		k = ai
		goto c
	}
	if ai == 0 {
		y = cy
		j = aj
		k = ai
		goto c
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if eC == g&255 {
		H = aj
		I = ai
		goto l
	}
	cz = c + -4
	y = base.B2i32(cz != 0)
	j = e + 20
	k = cz
	goto c
aa:
	cE = cD + -1
	if cE != 0 {
		a3 = a3 + 1
		cD = cE
		goto Z
	}
	goto v
w:
	cT = 0
	goto ag
d:
	if z == 0 {
		goto w
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if eK == l4&255 {
		bH = l
		a5 = n
		goto L
	}
	if uint32(n) < 4 {
		bH = l
		a5 = n
		goto L
	}
	a4 = l
	bF = n
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a4)))
	cO = eL ^ l4&255*16843009
	cP = -2139062144
	if (16843008-cO|cO)&cP != cP {
		J = a4
		K = bF
		goto m
	}
	cQ = a4 + 4
	bG = bF + -4
	if 3 < uint32(bG) {
		a4 = cQ
		bF = bG
		goto aS
	}
	bH = cQ
	a5 = bG
L:
	if a5 == 0 {
		goto w
	}
	J = bH
	K = a5
	goto m
D:
	z = base.B2i32(c != cG)
	l = f
	n = c
	goto d
ad:
	ak = c + -1
	cH = 0
	cI = base.B2i32(ak != cH)
	al = e + 17
	if al&3 == cH {
		z = cI
		l = al
		n = ak
		goto d
	}
	if ak == 0 {
		z = cI
		l = al
		n = ak
		goto d
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if eH == l4&255 {
		J = al
		K = ak
		goto m
	}
	am = c + -2
	cJ = 0
	cK = base.B2i32(am != cJ)
	an = e + 18
	if an&3 == cJ {
		z = cK
		l = an
		n = am
		goto d
	}
	if am == 0 {
		z = cK
		l = an
		n = am
		goto d
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if eI == l4&255 {
		J = an
		K = am
		goto m
	}
	ao = c + -3
	cL = 0
	cM = base.B2i32(ao != cL)
	ap = e + 19
	if ap&3 == cL {
		z = cM
		l = ap
		n = ao
		goto d
	}
	if ao == 0 {
		z = cM
		l = ap
		n = ao
		goto d
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if eJ == l4&255 {
		J = ap
		K = ao
		goto m
	}
	cN = c + -4
	z = base.B2i32(cN != 0)
	l = e + 20
	n = cN
	goto d
af:
	cS = cR + -1
	if cS != 0 {
		a6 = a6 + 1
		cR = cS
		goto ae
	}
	goto w
x:
	c7 = 0
	goto ak
e:
	if A == 0 {
		goto x
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if eR == 10 {
		bK = o
		a8 = p
		goto M
	}
	if uint32(p) < 4 {
		bK = o
		a8 = p
		goto M
	}
	a7 = o
	bI = p
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a7)))
	c2 = eS ^ 168430090
	c3 = -2139062144
	if (16843008-c2|c2)&c3 != c3 {
		L = a7
		N = bI
		goto n
	}
	c4 = a7 + 4
	bJ = bI + -4
	if 3 < uint32(bJ) {
		a7 = c4
		bI = bJ
		goto aT
	}
	bK = c4
	a8 = bJ
M:
	if a8 == 0 {
		goto x
	}
	L = bK
	N = a8
	goto n
E:
	A = base.B2i32(c != cU)
	o = f
	p = c
	goto e
ah:
	aq = c + -1
	cV = 0
	cW = base.B2i32(aq != cV)
	ar = e + 17
	if ar&3 == cV {
		A = cW
		o = ar
		p = aq
		goto e
	}
	if aq == 0 {
		A = cW
		o = ar
		p = aq
		goto e
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if eO == 10 {
		L = ar
		N = aq
		goto n
	}
	as = c + -2
	cX = 0
	cY = base.B2i32(as != cX)
	at = e + 18
	if at&3 == cX {
		A = cY
		o = at
		p = as
		goto e
	}
	if as == 0 {
		A = cY
		o = at
		p = as
		goto e
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if eP == 10 {
		L = at
		N = as
		goto n
	}
	au = c + -3
	cZ = 0
	c0 = base.B2i32(au != cZ)
	av = e + 19
	if av&3 == cZ {
		A = c0
		o = av
		p = au
		goto e
	}
	if au == 0 {
		A = c0
		o = av
		p = au
		goto e
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if eQ == 10 {
		L = av
		N = au
		goto n
	}
	c1 = c + -4
	A = base.B2i32(c1 != 0)
	o = e + 20
	p = c1
	goto e
aj:
	c6 = c5 + -1
	if c6 != 0 {
		a9 = a9 + 1
		c5 = c6
		goto ai
	}
	goto x
y:
	dl = 0
	goto ao
f:
	if B == 0 {
		goto y
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if eY == 13 {
		bN = q
		bb = r
		goto N
	}
	if uint32(r) < 4 {
		bN = q
		bb = r
		goto N
	}
	ba = q
	bL = r
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	dg = eZ ^ 218959117
	dh = -2139062144
	if (16843008-dg|dg)&dh != dh {
		O = ba
		P = bL
		goto o
	}
	di = ba + 4
	bM = bL + -4
	if 3 < uint32(bM) {
		ba = di
		bL = bM
		goto aU
	}
	bN = di
	bb = bM
N:
	if bb == 0 {
		goto y
	}
	O = bN
	P = bb
	goto o
F:
	B = base.B2i32(c != c8)
	q = f
	r = c
	goto f
al:
	aw = c + -1
	c9 = 0
	da = base.B2i32(aw != c9)
	ax = e + 17
	if ax&3 == c9 {
		B = da
		q = ax
		r = aw
		goto f
	}
	if aw == 0 {
		B = da
		q = ax
		r = aw
		goto f
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if eV == 13 {
		O = ax
		P = aw
		goto o
	}
	ay = c + -2
	db = 0
	dc = base.B2i32(ay != db)
	az = e + 18
	if az&3 == db {
		B = dc
		q = az
		r = ay
		goto f
	}
	if ay == 0 {
		B = dc
		q = az
		r = ay
		goto f
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if eW == 13 {
		O = az
		P = ay
		goto o
	}
	aA = c + -3
	dd = 0
	de = base.B2i32(aA != dd)
	aB = e + 19
	if aB&3 == dd {
		B = de
		q = aB
		r = aA
		goto f
	}
	if aA == 0 {
		B = de
		q = aB
		r = aA
		goto f
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eX == 13 {
		O = aB
		P = aA
		goto o
	}
	df = c + -4
	B = base.B2i32(df != 0)
	q = e + 20
	r = df
	goto f
an:
	dk = dj + -1
	if dk != 0 {
		bc = bc + 1
		dj = dk
		goto am
	}
	goto y
z:
	dz = 0
	goto as
g:
	if C == 0 {
		goto z
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if e5 == 9 {
		bQ = s
		be = t
		goto O
	}
	if uint32(t) < 4 {
		bQ = s
		be = t
		goto O
	}
	bd = s
	bO = t
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	du = e6 ^ 151587081
	dv = -2139062144
	if (16843008-du|du)&dv != dv {
		Q = bd
		R = bO
		goto p
	}
	dw = bd + 4
	bP = bO + -4
	if 3 < uint32(bP) {
		bd = dw
		bO = bP
		goto aV
	}
	bQ = dw
	be = bP
O:
	if be == 0 {
		goto z
	}
	Q = bQ
	R = be
	goto p
G:
	C = base.B2i32(c != dm)
	s = f
	t = c
	goto g
ap:
	aC = c + -1
	dn = 0
	do = base.B2i32(aC != dn)
	aD = e + 17
	if aD&3 == dn {
		C = do
		s = aD
		t = aC
		goto g
	}
	if aC == 0 {
		C = do
		s = aD
		t = aC
		goto g
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if e2 == 9 {
		Q = aD
		R = aC
		goto p
	}
	aE = c + -2
	dp = 0
	dq = base.B2i32(aE != dp)
	aF = e + 18
	if aF&3 == dp {
		C = dq
		s = aF
		t = aE
		goto g
	}
	if aE == 0 {
		C = dq
		s = aF
		t = aE
		goto g
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if e3 == 9 {
		Q = aF
		R = aE
		goto p
	}
	aG = c + -3
	dr = 0
	ds = base.B2i32(aG != dr)
	aH = e + 19
	if aH&3 == dr {
		C = ds
		s = aH
		t = aG
		goto g
	}
	if aG == 0 {
		C = ds
		s = aH
		t = aG
		goto g
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if e4 == 9 {
		Q = aH
		R = aG
		goto p
	}
	dt = c + -4
	C = base.B2i32(dt != 0)
	s = e + 20
	t = dt
	goto g
ar:
	dy = dx + -1
	if dy != 0 {
		bf = bf + 1
		dx = dy
		goto aq
	}
	goto z
A:
	dN = 0
	goto aw
h:
	if D == 0 {
		goto A
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if fc == 32 {
		bT = u
		bh = v
		goto P
	}
	if uint32(v) < 4 {
		bT = u
		bh = v
		goto P
	}
	bg = u
	bR = v
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bg)))
	dI = fd ^ 538976288
	dJ = -2139062144
	if (16843008-dI|dI)&dJ != dJ {
		S = bg
		T = bR
		goto q
	}
	dK = bg + 4
	bS = bR + -4
	if 3 < uint32(bS) {
		bg = dK
		bR = bS
		goto aW
	}
	bT = dK
	bh = bS
P:
	if bh == 0 {
		goto A
	}
	S = bT
	T = bh
	goto q
H:
	D = base.B2i32(c != dA)
	u = f
	v = c
	goto h
at:
	aI = c + -1
	dB = 0
	dC = base.B2i32(aI != dB)
	aJ = e + 17
	if aJ&3 == dB {
		D = dC
		u = aJ
		v = aI
		goto h
	}
	if aI == 0 {
		D = dC
		u = aJ
		v = aI
		goto h
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if e9 == 32 {
		S = aJ
		T = aI
		goto q
	}
	aK = c + -2
	dD = 0
	dE = base.B2i32(aK != dD)
	aL = e + 18
	if aL&3 == dD {
		D = dE
		u = aL
		v = aK
		goto h
	}
	if aK == 0 {
		D = dE
		u = aL
		v = aK
		goto h
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if fa == 32 {
		S = aL
		T = aK
		goto q
	}
	aM = c + -3
	dF = 0
	dG = base.B2i32(aM != dF)
	aN = e + 19
	if aN&3 == dF {
		D = dG
		u = aN
		v = aM
		goto h
	}
	if aM == 0 {
		D = dG
		u = aN
		v = aM
		goto h
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if fb == 32 {
		S = aN
		T = aM
		goto q
	}
	dH = c + -4
	D = base.B2i32(dH != 0)
	u = e + 20
	v = dH
	goto h
av:
	dM = dL + -1
	if dM != 0 {
		bi = bi + 1
		dL = dM
		goto au
	}
	goto A
ay:
	ff = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = ff + 1
	fg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bV) < uint32(fg) {
		bj = bV
		dO = bU
		goto aA
	}
	bW = bV
	goto az
aC:
	bo = U + 1
	fq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bo) < uint32(fq) {
		dV = V
		goto aX
	}
	m.StepsLeft = b - 1
	Fn5447(m, d+8, bo)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dV = fs
aX:
	*(*uint8)(unsafe.Add(a, uint32(dV+bo+15))) = uint8(g)
	aS = bo
	goto t
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, g, Q, aA, R, H, aB, S, aC, aD, aE, aF, aG, z, aH, A int32
	var aI, T, B, aJ, I, q, U, V, W, X, J, Y, Z, aa, K, ab int32
	var ac, aK, t, ad, aL, aM, aN, k, aO, ae, af, n, e, i, l, aP int32
	var aQ, r, aR, aS, aT, ag, u, aU, aV, ah, aW, ai, aX, aY, L, c int32
	var aZ, v, a0, a1, a2, a3, a4, d, N, a5, a6, a7, a8, a9, aj, ba int32
	var bb, bc, bd, ak, be, O, bf, bg, bh, bi, bj, al, bk, bl, bm, am int32
	var bn, bo, bp, bq, w, br, p, an, bs, bt, x, ao, C, P, D, ap int32
	var aq, bu, bv, bw, bx, by, ar, bz, as, at, bA, au, bB, av, bC, bD int32
	var bE, o, s, E, bF, y, bG, bH, aw, bI, ax, j, h, bJ, bK, bL int32
	var ay, F, G, bM, f int32
	_, _ = a2, bp
	az = m.G0
	g = az - 16
	m.G0 = g
	if l3 != 0 {
		goto r
	}
	H = 0
s:
	if l0 == 0 {
		goto t
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aB != 0 {
		goto u
	}
t:
	S = 0
	m.StepsLeft = b - 1
	Fn5355(m, 8389562, S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = S
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
r:
	Q = 0
	if l2&65536 == Q {
		R = Q
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = aA
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	H = R
	goto s
u:
	if l2&1 != 0 {
		goto w
	}
	n = l0
	e = 0
	i = l2
x:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	m.StepsLeft = b - 1
	l = Fn2961(m, n, g+12, i)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if i&256 == 0 {
		goto y
	}
	if l == 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aQ != 0 {
		goto k
	}
z:
	r = 0
	m.StepsLeft = b - 1
	Fn6840(m, r, 2, 8426459, r)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if e == 0 {
		f = r
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aS&64 != 0 {
		f = r
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag == 0 {
		F = r
		G = e
		goto g
	}
	f = r
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn5416(m, G)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	f = F
	goto b
c:
	m.StepsLeft = b - 1
	Fn2967(m, l)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if h == 0 {
		f = j
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bK&64 != 0 {
		f = j
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		f = j
		goto b
	}
	F = j
	G = h
	goto g
d:
	E = 0
	if s&8 == E {
		j = E
		h = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn2966(m, l, n, 8462387)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l3 == 0 {
		j = E
		h = o
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if y == 0 {
		j = E
		h = o
		goto c
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bG&64 != 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
l:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = ax
	j = ax
	h = o
	goto c
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ai != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn2919(m, l, i&-9, 8460219, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	o = e
	s = i
	goto d
y:
	if l == 0 {
		o = e
		s = i
		goto d
	}
	goto k
B:
	u = 0
	if k == u {
		f = u
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aU&64 != 0 {
		f = u
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah == 0 {
		F = u
		G = k
		goto g
	}
	f = u
	goto b
w:
	if H == 0 {
		goto C
	}
	aD = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	k = aE
D:
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	if aO != 0 {
		goto B
	}
	if k != 0 {
		goto E
	}
	ae = l0
F:
	if k != 0 {
		goto G
	}
	af = l2
H:
	n = ae
	e = k
	i = af
	goto x
C:
	if l0&3 == 0 {
		q = l0
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aG != 0 {
		goto I
	}
	ad = l0 - l0
J:
	aL = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aM = Fn2814(m, l0, ad, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	k = aM
	goto D
f:
	ad = t - l0
	goto J
e:
	U = q + -5
	V = q + -4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 4
	X = U + W
	J = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = J
		goto K
	}
	aa = X
	K = J
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	ac = aa + ab
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aK != 0 {
		aa = ac
		K = K + ab
		goto L
	}
	t = ac
	goto f
I:
	z = l0 + 1
	if z&3 == 0 {
		q = z
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aH == 0 {
		t = z
		goto f
	}
	A = l0 + 2
	if A&3 == 0 {
		q = A
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aI == 0 {
		t = A
		goto f
	}
	T = 3
	B = l0 + T
	if B&T == 0 {
		q = B
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aJ == 0 {
		t = B
		goto f
	}
	I = l0 + 4
	if I&3 != 0 {
		t = I
		goto f
	}
	q = I
	goto e
E:
	ae = k + 16
	goto F
G:
	af = l2&-16386 | 16384
	goto H
A:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = i & -9
	m.StepsLeft = b - 1
	c = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l, aY, l1, L, l3, l4)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	v = l2 & 2048
	if v == 0 {
		goto m
	}
	if c == 0 {
		goto m
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if a0&1 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2919(m, l, L, 8420162, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn2924(m, c, 3)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	o = e
	s = i
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	if l3 == 0 {
		d = e
		goto h
	}
	if e == 0 {
		d = e
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a4 != 0 {
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	d = 0
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if N == 0 {
		goto M
	}
	if v == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn7239(m, N)
	a = m.M
	b = m.StepsLeft
O:
	m.StepsLeft = b - 1
	a5 = Fn5445(m, n)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aj = a5
P:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aj
	if i&16 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	ba = Fn564(m, c, g+8, int32(uint32(i)>>5)&1)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	switch ba {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	m.StepsLeft = b - 1
	bp = Fn2924(m, c, 3)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if i&8 == 0 {
		o = d
		s = i
		goto d
	}
	m.StepsLeft = b - 1
	w = Fn5425(m, n)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if w != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	m.StepsLeft = b - 1
	Fn6842(m, 0, w, 2, 8434986, g)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	o = d
	s = L
	goto d
m:
	if c == 0 {
		o = e
		s = i
		goto d
	}
	goto n
o:
	m.StepsLeft = b - 1
	a8 = Fn5425(m, n)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aj = a8
	goto P
N:
	m.StepsLeft = b - 1
	Fn5416(m, N)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto o
M:
	if v == 0 {
		goto o
	}
	goto O
Q:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(by)+20))
	if ar == 0 {
		j = c
		h = d
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bz&1 != 0 {
		j = c
		h = d
		goto c
	}
	as = 97
	m.StepsLeft = b - 1
	at = Fn7212(m, l1, as)
	a = m.M
	b = m.StepsLeft
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bA == as {
		goto V
	}
	au = 0
W:
	if au == 0 {
		j = c
		h = d
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bB != 0 {
		j = c
		h = d
		goto c
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = av
	m.StepsLeft = b - 1
	bC = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, av, 1, g+8)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		j = c
		h = d
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bE
	j = c
	h = d
	goto c
S:
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(be)+88))
	if O == 0 {
		goto X
	}
	if v == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn7239(m, O)
	a = m.M
	b = m.StepsLeft
Z:
	m.StepsLeft = b - 1
	bf = Fn5445(m, n)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	al = bf
aa:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+88)) = al
	if d == 0 {
		goto i
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bl&64 != 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	am = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
i:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f = bo
	goto b
R:
	if d == 0 {
		f = c
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bc&64 != 0 {
		f = c
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak == 0 {
		F = c
		G = d
		goto g
	}
	f = c
	goto b
p:
	m.StepsLeft = b - 1
	bi = Fn5425(m, n)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	al = bi
	goto aa
Y:
	m.StepsLeft = b - 1
	Fn5416(m, O)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto p
X:
	if v == 0 {
		goto p
	}
	goto Z
T:
	p = w
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if an == 58 {
		goto ac
	}
	if an == 0 {
		goto j
	}
q:
	p = p + 1
	goto ab
j:
	goto U
ac:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if bs != 47 {
		goto q
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if bt != 47 {
		goto q
	}
	x = p + 3
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ao == 0 {
		goto j
	}
	if ao != 64 {
		goto ae
	}
	C = 3
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = p + C
	if 2 < uint32(C+-3) {
		goto ag
	}
	if uint32(P) < uint32(x) {
		goto ah
	}
ag:
	D = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = P + D
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x+D))))
	if aq == 0 {
		goto aj
	}
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aq)
	D = D + 1
	goto ai
ae:
	x = x + 1
	goto ad
ah:
	bv = 46
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bv)
	C = C + 1
	goto af
aj:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bu)
	goto j
V:
	au = at
	goto W
}
func Fn3050(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, P, Q, s, t, d, R, S, u, v, w, T, x, U, y int32
	var V, W, z, g, X, Y, n, h, A, Z, aa, B, ab, ac, ad, ae int32
	var i, af, ag, C, ah, ai, aj, ak, D, al, E, am, an, ao, ap, aq int32
	var ar, o, as, at, p, au, av, aw, ax, e, q, F, G, ay, H, j int32
	var az, r, aA, I, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var J, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, k, l, aZ int32
	var a0, K, f, a1, L, a2, a3, a4, a5, a6, a7, a8, N, a9, ba, bb int32
	_, _, _, _, _, _, _, _ = ad, aj, ao, aD, aJ, aQ, a5, ba
	O = m.G0
	c = O - 64
	m.G0 = c
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if P == 2 {
		s = 16
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = int32(uint32(Q)>>22) & 16
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	d = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if S&128 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if u == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = 16
	T = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	y = Fn5301(m, v+w, T, 8550478, 2, x+w, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = y
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if W&64 != 0 {
		goto i
	}
	z = 262
j:
	n = z
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	E = 8
k:
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	an = *(*int32)(unsafe.Add(a, uint32(am+E)))
	m.StepsLeft = b - 1
	ao = Fn5226(m, d, an, c+48)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if aq != 2 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ar == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if o&1 == 0 {
		p = o
		goto l
	}
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	at = *(*int32)(unsafe.Add(a, uint32(as+o)))
	p = at
l:
	m.StepsLeft = b - 1
	au = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = ax
	q = aw * 24
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto n
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if F == 0 {
		goto o
	}
	if F != 10 {
		j = e
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if ay == 1 {
		goto q
	}
	H = e
r:
	j = H
p:
	az = *(*int32)(unsafe.Add(a, uint32(e+20)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	if I&65280 == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
s:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	aD = Fn5228(m, aC, az, c+32)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
o:
	e = e + 24
	q = q + -24
	goto m
a:
	m.StepsLeft = b
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	A = 6
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Z&64 != 0 {
		B = A
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
	B = 262
t:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	ab = *(*int32)(unsafe.Add(a, _consts[25]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+192))
	m.StepsLeft = b - 1
	ad = Fn5226(m, d, ac, c+48)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if af&64 != 0 {
		C = A
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	C = 262
u:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	aj = Fn5226(m, d, ai, c+48)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	al = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al
	E = D
	goto k
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if X&64 != 0 {
		n = 6
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	n = 262
	goto d
i:
	z = 6
	goto j
b:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if aM == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
	aO = *(*int32)(unsafe.Add(a, _consts[25]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	m.StepsLeft = b - 1
	aQ = Fn5226(m, d, aP, l0+200)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
v:
	if t == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aS != 0 {
		goto w
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if aT&64 == 0 {
		goto c
	}
w:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	aV = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aV
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = t
	l = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if int32(uint32(aX)>>14)&1+aY == l {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0 + s
	if aZ&100663296 != 0 {
		goto z
	}
	K = 8581403
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	m.StepsLeft = b - 1
	f = Fn5314(m, 0, 8427669, c+16)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if uint32(l) < uint32(aU) {
		goto B
	}
	L = 8534786
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	m.StepsLeft = b - 1
	a2 = Fn5314(m, 0, 8435481, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	a5 = Fn5226(m, a4, f, c+32)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a7&64 != 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	N = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	k = k + 16
	l = l + 1
	goto x
n:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if aG == 0 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, _consts[25]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+80))
	m.StepsLeft = b - 1
	aJ = Fn5226(m, d, aI, c+48)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
q:
	H = G + 8
	goto r
D:
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
c:
	m.G0 = c + 64
	m.StepsLeft = b
	return d
y:
	m.StepsLeft = b - 1
	ba = Fn5232(m, d, 8441665, 9, c+48)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
z:
	K = 8564927
	goto A
B:
	L = 8535219
	goto C
}
func Fn3331(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, c, O, aE, P, aF, z, Q, aG, R, S, T, U, aH, k, d int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, V, g, W int32
	var A, r, aV, aW, aX, e, X, Y, Z, aY, B, aa, ab, p, ac, C int32
	var aZ, a0, a1, D, ad, a2, E, a3, F, ae, s, a4, a5, a6, a7, a8 int32
	var a9, f, ba, t, bb, u, bc, af, v, bd, G, l, ag, ah, ai, aj int32
	var H, ak, al, am, I, an, ao, be, q, n, h, bf, ap, aq, bg, bh int32
	var bi, bj, bk, bl, ar, bm, bn, bo, bp, as, bq, br, i, bs, at, bt int32
	var bu, bv, bw, bx, au, by, bz, bA, bB, bC, bD, bE, J, av, aw, K int32
	var bF, w, ax, x, bG, L, N, ay, y, o, bH, az, aA, bI, aB, j int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, aC, bR int32
	_, _, _, _, _, _ = a8, bv, by, bD, bK, bM
	aD = m.G0
	c = aD - 48
	m.G0 = c
	O = 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aE == O {
		goto o
	}
	P = 1
	m.StepsLeft = b - 1
	Fn3420(m, P, P)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	z = 0
	R = z
	S = O
	T = z
	U = z
p:
	m.StepsLeft = b - 1
	Fn3421(m, S, R, 0, U, T)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
q:
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	m.StepsLeft = b - 1
	d = Fn3173(m, c+24, 5)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto c
o:
	Q = l0 + 48
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aG == 8 {
		goto q
	}
	R = 1
	S = 9
	T = Q
	U = 18
	goto p
a:
	m.StepsLeft = b
	return
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if aK != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if d != aL {
		goto h
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aM&32 != 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	aO = Fn5284(m, d, base.B2i32(aN != 10147600))
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO
s:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bP&64 != 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto c
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aR = Fn5201(m, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = 0
	g = aU
	W = V
	A = aT
	r = V
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto s
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aV&4 == 0 {
		goto u
	}
	e = W
	X = r + 1
	Y = g + 16
	Z = r
v:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aY == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 12 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if ab != 0 {
		p = aa
		ac = ab
		C = 0
		goto j
	}
f:
	g = Y
	W = e
	A = A + -1
	r = X
	goto t
u:
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = aW
	X = r
	Y = g + 24
	Z = aX
	goto v
j:
	if e == 0 {
		D = ac
		goto x
	}
	m.StepsLeft = b - 1
	aZ = Fn3124(m, k, e, C)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	D = a1
x:
	if D&255 != 10 {
		F = p
		ae = D
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a2 == 1 {
		goto z
	}
	E = p
A:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	F = E
	ae = a3
y:
	if ae&255 != 13 {
		i = F
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if a4&2 == 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 == 0 {
		goto f
	}
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	a8 = Fn4906(m, a7, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f&3 == 0 {
		l = f
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ba != 0 {
		goto C
	}
	n = f - f
D:
	m.StepsLeft = b - 1
	h = Fn5415(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aq = h + 16
	if n == ap {
		goto E
	}
	base.MemoryCopy(m, aq, f, n)
E:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+n))) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b - 1
	bi = Fn3563(m, bh, k, h, 1, c+8)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bk&64 != 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
l:
	bn = *(*int32)(unsafe.Add(a, _consts[33]))
	if bn == 0 {
		i = bi
		goto k
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bo&64 != 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	as = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto c
w:
	p = g
	ac = B
	C = base.B2i32(B != 13)
	goto j
z:
	E = ad + 8
	goto A
k:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if bs == 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bt + 1
F:
	if e != 0 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bv = Fn5236(m, bu, Z, i)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto f
e:
	n = q - f
	goto D
d:
	ag = l + -5
	ah = l + -4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 4
	aj = ag + ai
	H = ah + ai
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	al = -2139062144
	if (16843008-ak|ak)&al == al {
		ag = aj
		ah = H
		goto H
	}
	am = aj
	I = H
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = am + an
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if be != 0 {
		am = ao
		I = I + an
		goto I
	}
	q = ao
	goto e
C:
	t = f + 1
	if t&3 == 0 {
		l = t
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bb == 0 {
		q = t
		goto e
	}
	u = f + 2
	if u&3 == 0 {
		l = u
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bc == 0 {
		q = u
		goto e
	}
	af = 3
	v = f + af
	if v&af == 0 {
		l = v
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bd == 0 {
		q = v
		goto e
	}
	G = f + 4
	if G&3 != 0 {
		q = G
		goto e
	}
	l = G
	goto d
G:
	if C == 0 {
		goto J
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	J = bx
K:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = base.I32_extend8_s(J)
	if 57 < aw {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 47 < aw {
		goto L
	}
	if J&255 != 45 {
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((bF+-58)&255) < 246 {
		goto g
	}
L:
	w = e + 16
	ax = c + 44
	x = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	L = base.B2i32(bG == 45)
	N = int32(*(*int8)(unsafe.Add(a, uint32(w+L))))
	if uint32(K) < 2 {
		goto M
	}
	if N == 48 {
		j = x
		goto b
	}
M:
	ay = K - L
	if 10 < ay {
		j = x
		goto b
	}
	if N < 51 {
		goto N
	}
	if ay == 10 {
		j = x
		goto b
	}
N:
	y = L + 1
	o = N + -48
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = o
	if K != y {
		goto P
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bH != 45 {
		goto Q
	}
	az = 0
	if o+-1 < az {
		j = az
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0 - o
n:
	j = 1
b:
	if j == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bK = Fn5239(m, av, bJ, i)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto i
J:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if au != 0 {
		J = au
		goto K
	}
	m.StepsLeft = b - 1
	by = Fn4906(m, e, c+40, c+44, c+4)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bD = Fn5234(m, bA, bB, bC, i)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto i
g:
	m.StepsLeft = b - 1
	bM = Fn5228(m, av, e, i)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto i
P:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(w+y))))
	aB = (bI + -48) & 255
	if 9 < uint32(aB) {
		j = x
		goto b
	}
	y = y + 1
	o = o*10 + aB
	goto O
Q:
	aA = 0
	if o < aA {
		j = aA
		goto b
	}
	goto n
	goto n
}
func Fn3467(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, i, ay, z, U, az, aA, d, e, V, aB, aC, W, aD, aE, o int32
	var aF, aG, f, A, aH, B, aI, c, g, aJ, X, aK, Y, Z, aL, aM int32
	var p, aa, aN, aO, C, D, aP, ab, E, ac, q, r, aQ, ad, aR, aS int32
	var ae, F, af, G, H, aT, j, aU, aV, ag, ah, aW, aX, aY, I, aZ int32
	var a0, J, a1, K, a2, a3, s, ai, aj, a4, t, k, ak, L, al, am int32
	var N, h, a5, an, l, a6, a7, u, v, O, ao, a8, n, ap, aq, a9 int32
	var ar, ba, as, w, at, P, Q, bb, bc, R, bd, au, be, bf, bg, bh int32
	var bi, bj, x, S, bk, T, bl, bm, av, bn, bo, bp, bq, br, bs, bt int32
	var bu, aw, ax int32
	_ = aN
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y&4096 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if i != 0 {
		goto t
	}
	d = y
	e = 0
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aB = Fn3467(m, V)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto c
	}
u:
	if d&16777216 == 0 {
		goto l
	}
	if i == 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W != 0 {
		o = W
		goto m
	}
	m.StepsLeft = b - 1
	aD = Fn3464(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	o = aD
m:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	f = aG
	A = aF * 24
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto l
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if aH == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aI != 11 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+20)))
	g = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if g == l0 {
		ag = B
		ah = g
		goto x
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	if aJ&1 == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if X == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = *(*int32)(unsafe.Add(a, uint32(aK+X)))
	if Y == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z != 0 {
		p = Z
		goto o
	}
y:
	m.StepsLeft = b - 1
	aL = Fn3464(m, g)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	p = aL
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa != 0 {
		C = aa
		goto z
	}
	m.StepsLeft = b - 1
	aN = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = aO
z:
	D = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(D+(aP|C)<<2)))
	if ab == -1 {
		goto p
	}
	E = D + ab
	ac = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ac == c {
		G = E
		goto q
	}
	q = E
	r = ac
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aQ != C {
		goto e
	}
	if r == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != aR {
		goto e
	}
	m.StepsLeft = b - 1
	aS = Fn7207(m, r+16, c+16, ad)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		G = q
		goto q
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ae == -1 {
		goto p
	}
	F = D + ae
	af = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if af != c {
		q = F
		r = af
		goto A
	}
	G = F
q:
	H = G
B:
	if H != 0 {
		goto C
	}
	j = 0
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aU != 11 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ag = j
	ah = aV
x:
	m.StepsLeft = b - 1
	aW = Fn3466(m, ag, c, ah)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto c
	}
d:
	f = f + 24
	A = A + -24
	goto w
c:
	m.StepsLeft = b
	return -1
r:
	m.StepsLeft = b
	return ax
b:
	ax = 0
	goto r
t:
	ay = *(*int32)(unsafe.Add(a, _consts[35]))
	z = *(*int32)(unsafe.Add(a, uint32(ay+i)))
	if z == 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if U&4096 == 0 {
		d = U
		e = z
		goto k
	}
	goto b
E:
	m.StepsLeft = b - 1
	az = Fn3465(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		d = y
		e = az
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aY != 0 {
		goto F
	}
	s = 0
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		w = ai
		goto g
	}
	if d&33554432 == 0 {
		w = ai
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj != 0 {
		w = aj
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = a4 << 4
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ak-L) < uint32(t) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + t
	l = L
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = a7 + u
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(v+ao)))
	n = l + u
	ap = 8
	aq = *(*int32)(unsafe.Add(a, uint32(v+ap)))
	*(*int32)(unsafe.Add(a, uint32(n+ap))) = aq
	*(*int32)(unsafe.Add(a, uint32(n+ao))) = a8
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if aq&65280 == 0 {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a9 + 1
J:
	ar = 12
	ba = *(*int32)(unsafe.Add(a, uint32(v+ar)))
	*(*int32)(unsafe.Add(a, uint32(n+ar))) = ba
	as = 16
	if n+as != l+a6<<4 {
		u = u + as
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	w = l
g:
	if d&100663296 == 0 {
		goto h
	}
	at = 0
	P = at
	Q = at
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bb) <= uint32(P) {
		goto L
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	R = *(*int32)(unsafe.Add(a, uint32(bc+Q)))
	if R == 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	au = w + (bd+-32)&-16
	be = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if be != 11 {
		goto s
	}
	m.StepsLeft = b - 1
	bf = Fn3468(m, au, R)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto c
	}
s:
	P = P + 1
	Q = Q + 4
	goto K
v:
	o = l0 + 128
	goto m
n:
	p = g + 128
	goto o
C:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	j = aT
	goto D
p:
	H = 0
	goto B
F:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if I&1 == 0 {
		J = I
		goto M
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[35]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+I)))
	J = a0
M:
	if J != 0 {
		s = J
		goto f
	}
	m.StepsLeft = b - 1
	Fn3161(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if K&1 == 0 {
		s = K
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[35]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+K)))
	s = a3
	goto f
G:
	al = t + 16
	am = ak - k
	if uint32(am) < uint32(al) {
		goto N
	}
	N = am
O:
	m.StepsLeft = b - 1
	h = Fn5415(m, N)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[36])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + N
	an = h + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = an + t
	l = an
	goto H
N:
	N = al
	goto O
h:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bq != 2 {
		goto i
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if br&16 == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if bs == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	bt = Fn402(m, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == -1 {
		ax = -1
		goto r
	}
i:
	aw = d&-117444609 | 4096
	if i == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	goto b
L:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bh == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	x = bj
	S = bi * 24
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto h
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if bk == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if bl&16 == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	av = s + bm<<4
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if bn != 11 {
		goto j
	}
	m.StepsLeft = b - 1
	bo = Fn3468(m, av, T)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto c
	}
j:
	x = x + 24
	S = S + -24
	goto Q
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aw
	goto b
}
func Fn3471(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aC, c, aD, aE, z, f, u, L, aF, aG, aH, N, O, g, v int32
	var aI, aJ, aK, aL, aM, p, h, aN, P, Q, R, aO, d, aP, aQ, w int32
	var aR, x, aS, S, y, aT, A, k, T, U, V, W, B, X, Y, Z int32
	var C, aa, ab, aU, q, l, i, aV, ac, ad, aW, aX, aY, aZ, a0, ae int32
	var a1, a2, a3, a4, a5, a6, af, a7, a8, a9, ba, j, ag, bb, e, bc int32
	var ah, bd, be, bf, r, ai, bg, D, bh, aj, bi, ak, al, am, bj, bk int32
	var E, an, bl, bm, bn, bo, ao, bp, bq, br, bs, bt, ap, bu, bv, bw int32
	var bx, aq, by, bz, F, n, bA, bB, s, ar, bC, G, bD, as, bE, at int32
	var au, H, av, bF, aw, bG, bH, bI, bJ, bK, bL, ax, bM, bN, I, o int32
	var bO, bP, t, ay, bQ, J, bR, az, bS, aA, aB, bT int32
	var bU int64
	_, _, _ = bj, bm, br
	K = 0
	aC = m.G0
	c = aC - 96
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = aD
	f = aE
	u = K
	L = K
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aF&4 == 0 {
		goto t
	}
	N = f + 16
	O = u + 1
	g = L
	v = u
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aI == 0 {
		goto e
	}
	if g == 0 {
		goto v
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aJ != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aK = Fn4906(m, g, c+92, c+88, c+68)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		j = -1
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	p = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	h = Fn5415(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	P = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	Q = h + 16
	if p == P {
		goto x
	}
	base.MemoryCopy(m, Q, aM, p)
x:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+p))) = uint8(R)
	aO = *(*int32)(unsafe.Add(a, _consts[37]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if d == R {
		goto f
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aP == 42 {
		goto f
	}
	if d&3 == 0 {
		k = d
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aQ != 0 {
		goto y
	}
	l = d - d
z:
	m.StepsLeft = b - 1
	i = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ad = i + 16
	if l == ac {
		goto A
	}
	base.MemoryCopy(m, ad, d, l)
A:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+l))) = uint8(aW)
	m.StepsLeft = b - 1
	aX = Fn4823(m, i)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = aX
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aZ&64 != 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	a3 = Fn3119(m, a2, h, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a5&64 != 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	af = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[37])) = aO
	j = a3
g:
	if 4294967293 < uint32(j+-1) {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ag&16 != 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	e = l0 + bb
	if ag&128 == 0 {
		goto j
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bc == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ah&2 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah & -3
j:
	m.StepsLeft = b - 1
	Fn5095(m, e)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(e))) = bU
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bf == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bg != 10 {
		goto l
	}
	if ai != 1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if aj&65280 == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	ak = bi
	al = D
C:
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
k:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if am == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	m.StepsLeft = b - 1
	bj = Fn5226(m, am, g, c+72)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
e:
	z = z + -1
	f = N
	u = O
	L = g
	goto s
d:
	m.G0 = c + 96
	m.StepsLeft = b
	return
B:
	m.StepsLeft = b - 1
	Fn3584(m, j)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto d
t:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	N = f + 24
	O = u
	g = aG
	v = aH
	goto u
v:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if av&8192 == 0 {
		goto D
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	aw = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bF + aw
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8512766, c+aw)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto d
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	a9 = Fn3119(m, a8, g, 1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba == 0 {
		j = a9
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	l = q - d
	goto z
b:
	T = k + -5
	U = k + -4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	B = U + V
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = B
		goto E
	}
	Z = W
	C = B
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aU != 0 {
		Z = ab
		C = C + aa
		goto F
	}
	q = ab
	goto c
y:
	w = d + 1
	if w&3 == 0 {
		k = w
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aR == 0 {
		q = w
		goto c
	}
	x = d + 2
	if x&3 == 0 {
		k = x
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aS == 0 {
		q = x
		goto c
	}
	S = 3
	y = d + S
	if y&S == 0 {
		k = y
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aT == 0 {
		q = y
		goto c
	}
	A = d + 4
	if A&3 != 0 {
		q = A
		goto c
	}
	k = A
	goto b
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if an&8192 == 0 {
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if j != -1 {
		goto H
	}
	ao = 8581403
I:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bl + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8428655, c+48)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
l:
	ak = ai
	al = r
	goto C
G:
	if an&32768 != 0 {
		goto J
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if j != -1 {
		goto K
	}
	ap = 8581403
L:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bq + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503482, c+32)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
J:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bv) < 1073741824 {
		goto M
	}
	m.StepsLeft = b - 1
	bw = Fn121(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	F = bw
m:
	m.StepsLeft = b - 1
	n = Fn5226(m, F, g, f)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if bB == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bC != 10 {
		goto o
	}
	if ar != 1 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	as = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if as&65280 == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	at = bE
	au = G
N:
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
n:
	goto e
H:
	m.StepsLeft = b - 1
	bm = Fn4906(m, g, c+92, c+88, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ao = bo
	goto I
K:
	m.StepsLeft = b - 1
	br = Fn4906(m, g, c+92, c+88, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ap = bt
	goto L
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aq != 0 {
		F = aq
		goto m
	}
	m.StepsLeft = b - 1
	by = Fn3113(m, l0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	F = by
	goto m
o:
	at = ar
	au = s
	goto N
D:
	if av&32768 != 0 {
		goto O
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8504226, c)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bJ) < 1073741824 {
		goto P
	}
	m.StepsLeft = b - 1
	bK = Fn121(m, l0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	I = bK
p:
	m.StepsLeft = b - 1
	o = Fn5242(m, I, v, f)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if bP == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bQ != 10 {
		goto r
	}
	if ay != 1 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	az = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if az&65280 == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = bS
	aB = J
Q:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
q:
	goto e
P:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ax != 0 {
		I = ax
		goto p
	}
	m.StepsLeft = b - 1
	bM = Fn3113(m, l0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	I = bM
	goto p
r:
	aA = ay
	aB = t
	goto Q
}
func Fn3838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, o, p, R, S, i, g, T, y, z, A, t, U, V, W, c int32
	var X, Y, Z, B, aa, ab, ac, C, ad, ae, af, ag, ah, ai, j, D int32
	var aj, ak, al, am, an, ao, ap, aq, d, ar, as, E, at, au, av, F int32
	var aw, ax, ay, az, aA, u, v, aB, aC, G, aD, H, aE, aF, k, q int32
	var I, aG, aH, aI, aJ, aK, aL, J, aM, aN, aO, aP, aQ, aR, r, w int32
	var l, aS, aT, n, aU, aV, h, aW, K, aX, L, N, aY, aZ, s, O int32
	var a0, a1, x, a2, a3, a4, a5, P, a6, e, f int32
	Q = m.G0
	o = Q - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if R == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if S != 1 {
		goto f
	}
	c = p
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if X != 4 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Y
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0-D <= j {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8512934, o)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ak == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + al
	f = 1
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	g = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	z = g + 16
	if i == y {
		goto n
	}
	base.MemoryCopy(m, z, p+16, i)
n:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(A)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if V == A {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = W + -1
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	c = g
	goto j
a:
	m.StepsLeft = b
	return
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + B
	m.StepsLeft = b - 1
	aa = Fn4783(m, l1, B, l4)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ae == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + af
	f = 1
	goto c
p:
	ag = *(*int32)(unsafe.Add(a, _consts[33]))
	if ag == 0 {
		j = aa
		goto l
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ai
	f = 0
	goto c
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if am == 6 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ao != 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	Fn3627(m, ap, l4)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
r:
	m.StepsLeft = b - 1
	d = Fn5118(m, l2)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	E = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	F = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ax == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ay
	f = 1
	goto c
d:
	switch q {
	case 0:
		goto t
	case 1:
		goto g
	default:
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8407161, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aN == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aO
	f = 1
	goto c
q:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = aE
	q = aF
	goto d
s:
	if d != 0 {
		goto v
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if az == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aA
	f = 0
	goto c
v:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aB&64 != 0 {
		k = u
		q = v
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	G = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		k = u
		q = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	k = u
	q = v
	goto d
g:
	r = j>>31&D + j
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(r) < uint32(w) {
		goto w
	}
	l = r + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aS&64 != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	n = Fn5417(m, c, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aV & -513
	s = n
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	O = r - w
	if O == 0 {
		goto x
	}
	base.MemoryFill(m, s+w+16, int32(32), O)
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+l+16))) = uint8(a1)
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(a3+r+16))) = uint8(k)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a4 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	P = l4 + a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(P))) = a6
	e = P
	f = 6
	goto c
t:
	I = 0
	m.StepsLeft = b - 1
	Fn5351(m, I, 8407219, I)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aH == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aI
	f = 1
	goto c
u:
	aP = *(*int32)(unsafe.Add(a, _consts[33]))
	if aP == 0 {
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aQ == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aR
	f = 0
	goto c
w:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a2 & -513
	goto y
h:
	m.StepsLeft = b - 1
	h = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	K = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = aX + 1
	if L == K {
		goto z
	}
	N = 16
	base.MemoryCopy(m, h+N, c+N, L)
z:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aY&64 != 0 {
		s = h
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + -1
	s = h
	goto i
}
func Fn3841(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, af, p, B, C, ag, k, n, D, E, F, G, c, H, I int32
	var g, ah, J, K, ai, L, aj, ak, al, q, am, N, an, O, ao, ap int32
	var aq, P, ar, as, at, au, av, r, aw, Q, ax, R, ay, az, S, aA int32
	var aB, aC, aD, s, aE, T, aF, U, aG, aH, aI, aJ, h, aK, aL, aM int32
	var aN, aO, V, aP, aQ, d, i, aR, W, aS, aT, aU, aV, t, aW, e int32
	var aX, aY, u, aZ, a0, v, a1, a2, a3, a4, a5, X, a6, w, a7, l int32
	var a8, o, a9, x, ba, bb, y, Y, bc, j, bd, Z, be, bf, bg, bh int32
	var z, bi, aa, bj, ab, bk, bl, bm, bn, bo, A, bp, ac, bq, ad, br int32
	var bs, bt int32
	var bu int64
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B != 12 {
		k = p
		n = B
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	n = ag
n:
	D = n & 255
	if D != 7 {
		goto o
	}
	d = k
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(aR) {
		goto p
	}
	t = i
g:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3840(m, t, aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aZ == 0 {
		l = e
		goto e
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a0 != 10 {
		w = e
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a1 == 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3635(m, e, u, 2, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
r:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bb
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Y&65280 == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5094(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bp == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn5094(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
j:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bt + 56
d:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bi == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5094(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
k:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = 1
	goto b
o:
	if D != 10 {
		c = k
		H = n
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
t:
	I = H & 255
	switch I + -6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if 2 < uint32(I) {
		goto w
	}
	if n&255 != 10 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if aA == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aB = Fn3623(m, S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aE == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
u:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aw == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
v:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ai == J {
		goto x
	}
	L = 0
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, g, K+L, l0+aj, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	O = an + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	P = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
x:
	L = 16
	goto y
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	h = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aL != 2 {
		d = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = b - 1
	W = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		t = W
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU + -1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aV
	goto g
e:
	bu = *(*int64)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l))) = bu
	o = l
	goto r
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	l = w
	goto e
q:
	X = v + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a6 == 0 {
		l = X
		goto e
	}
	w = X
	goto h
s:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, af, p, C, D, ag, k, n, E, F, G, H, c, I, J int32
	var g, ah, ai, aj, ak, al, q, am, K, an, L, ao, ap, aq, N, ar int32
	var as, at, au, av, r, aw, O, ax, P, ay, az, Q, aA, aB, aC, aD int32
	var s, aE, R, aF, S, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, T int32
	var aP, aQ, d, i, aR, U, aS, aT, aU, aV, t, aW, e, aX, aY, u int32
	var aZ, a0, v, a1, a2, a3, a4, a5, V, a6, w, a7, l, a8, o, a9 int32
	var x, ba, bb, y, W, bc, j, bd, X, be, bf, bg, bh, z, bi, Y int32
	var bj, Z, bk, bl, bm, bn, bo, A, bp, aa, bq, ab, br, bs, bt, B int32
	var bu, ac, bv, ad, bw, bx, by int32
	var bz int64
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 12 {
		k = p
		n = C
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	k = D
	n = ag
o:
	E = n & 255
	if E != 7 {
		goto p
	}
	d = k
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(aR) {
		goto q
	}
	t = i
g:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, t, l0+aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aZ == 0 {
		l = e
		goto e
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a0 != 10 {
		w = e
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a1 == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3635(m, e, u, 2, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
s:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bb
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if W&65280 == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	X = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5094(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bp == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn5094(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
j:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bu == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn5094(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
k:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return by + 56
d:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bi == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5094(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
l:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = 1
	goto b
p:
	if E != 10 {
		c = k
		I = n
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		d = G
		goto c
	}
	c = G
	I = H
u:
	J = I & 255
	switch J + -6 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	if 2 < uint32(J) {
		goto x
	}
	if n&255 != 10 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aA == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aB = Fn3623(m, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aE == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
m:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
v:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aw == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ax + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
w:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, g, l0+ai, l0+aj, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
n:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	h = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aL != 2 {
		d = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	T = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto d
q:
	m.StepsLeft = b - 1
	U = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		t = U
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU + -1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aV
	goto g
e:
	bz = *(*int64)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l))) = bz
	o = l
	goto s
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	l = w
	goto e
r:
	V = v + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a6 == 0 {
		l = V
		goto e
	}
	w = V
	goto h
t:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3848(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, g, ac, r, C, D, ad, l, p, E, F, G, H, c, I, J int32
	var h, ae, af, K, s, L, ag, ah, ai, aj, N, ak, al, am, an, ao int32
	var i, ap, aq, ar, as, at, O, au, av, aw, t, ax, ay, P, az, d int32
	var j, aA, Q, aB, aC, aD, aE, u, aF, e, aG, R, S, aH, aI, n int32
	var aJ, aK, v, aL, aM, aN, aO, aP, T, aQ, w, aR, f, aS, aT, q int32
	var x, aU, U, aV, o, aW, y, aX, aY, z, V, aZ, k, a0, W, a1 int32
	var a2, a3, a4, a5, a6, A, a7, X, a8, Y, a9, ba, bb, B, bc, Z int32
	var bd, aa, be, bf, bg int32
	ab = m.G0
	g = ab - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ac
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if C != 12 {
		l = r
		p = C
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	l = D
	p = ad
n:
	E = p & 255
	if E != 7 {
		goto o
	}
	d = l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(aA) {
		goto p
	}
	u = j
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, u, l0+aF, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	S = l0 + R
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aH != 0 {
		n = S
		goto q
	}
	m.StepsLeft = b - 1
	Fn3627(m, R, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = 11252440
q:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aJ == 0 {
		f = e
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK != 10 {
		w = e
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aL == 0 {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	aO = Fn3635(m, e, n, 8, int32(uint32(aN)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = aO
j:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aW == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aY
	V = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if V&65280 == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	W = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if a7 == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn5094(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
l:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + bb
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bc == 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn5094(m, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
m:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bg + 56
d:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = 1
	goto b
o:
	if E != 10 {
		c = l
		I = p
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		d = G
		goto c
	}
	c = G
	I = H
t:
	J = I & 255
	switch J + -6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if 2 < uint32(J) {
		goto w
	}
	if p&255 != 10 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if ak == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	al = Fn3623(m, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto f
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an&6 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn3837(m, h, l0+af, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	P = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b - 1
	Fn3627(m, K, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = 11252440
	goto g
u:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+ah, l0+ai, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
v:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if L == 0 {
		goto x
	}
	if L != 10 {
		t = s
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	t = ag + 8
	goto g
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aq != 2 {
		d = c
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	O = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = b - 1
	Q = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aC&64 != 0 {
		u = Q
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + -1
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aE
	goto h
e:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aS != 10 {
		q = n
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aT + 8
y:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	U = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if U&65280 == 0 {
		o = f
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
	o = f
	goto j
i:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	f = w
	goto e
r:
	T = v + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aQ == 0 {
		f = T
		goto e
	}
	w = T
	goto i
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a2&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3855(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, f, ag, p, B, C, ah, k, n, D, E, F, G, c, H, I int32
	var g, ai, aj, J, ak, al, K, am, an, ao, q, ap, L, aq, N, ar int32
	var as, at, O, au, av, aw, ax, ay, r, az, P, aA, Q, aB, aC, R int32
	var aD, aE, aF, S, aG, aH, aI, s, aJ, T, aK, U, aL, aM, aN, aO int32
	var h, aP, aQ, aR, aS, aT, V, aU, aV, W, aW, aX, d, i, aY, X int32
	var aZ, a0, a1, a2, t, a3, e, a4, a5, u, a6, a7, v, a8, a9, ba int32
	var bb, bc, Y, bd, w, be, l, bf, o, bg, x, bh, bi, y, Z, bj int32
	var j, bk, aa, bl, bm, bn, bo, z, bp, ab, bq, ac, br, bs, bt, bu int32
	var bv, A, bw, ad, bx, ae, by, bz, bA int32
	var bB int64
	af = m.G0
	f = af - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ag
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B != 12 {
		k = p
		n = B
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	n = ah
n:
	D = n & 255
	if D != 7 {
		goto o
	}
	d = k
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(aY) {
		goto p
	}
	t = i
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, t, l0+a3, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a6 == 0 {
		l = e
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a7 != 10 {
		w = e
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a8 == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	bb = Fn3635(m, e, u, 2, int32(uint32(ba)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = bb
r:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bg == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bi
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Z&65280 == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bj + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5094(m, j)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
b:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bw == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn5094(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
j:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bA + 56
c:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bp == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5094(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
k:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bt == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bu)+8)) = 1
	goto b
o:
	if D != 10 {
		c = k
		H = n
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto d
	}
	c = F
	H = G
t:
	I = H & 255
	switch I + -6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if 2 < uint32(I) {
		goto w
	}
	if n&255 != 10 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if aD == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aE = Fn3623(m, R)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+S)+8)))
	if aG != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3627(m, S, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aJ == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto b
u:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+av, l0+aw, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if az == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
v:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ak != 0 {
		K = J
		goto y
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 11252440
y:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, g, K, l0+am, l1, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ap == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	O = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+W)+8)))
	if aW != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, W, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	h = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aQ != 2 {
		d = c
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = c
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	X = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a0&64 != 0 {
		t = X
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + -1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = a2
	goto g
e:
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l))) = bB
	o = l
	goto r
h:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = be
	l = w
	goto e
q:
	Y = v + 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if bd == 0 {
		l = Y
		goto e
	}
	w = Y
	goto h
s:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bm&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, j)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, g, ad, r, B, C, ae, l, p, D, E, F, G, c, H, I int32
	var h, af, ag, J, ah, ai, K, L, s, N, aj, ak, al, am, O, an int32
	var ao, ap, P, aq, ar, as, at, i, au, av, aw, ax, ay, Q, az, aA int32
	var R, aB, aC, aD, t, aE, aF, S, aG, d, j, aH, T, aI, aJ, aK int32
	var aL, u, aM, e, aN, U, V, aO, aP, n, aQ, aR, v, aS, aT, aU int32
	var aV, aW, W, aX, w, aY, f, aZ, a0, q, x, a1, X, a2, o, a3 int32
	var y, a4, a5, z, Y, a6, k, a7, Z, a8, a9, ba, bb, bc, bd, A int32
	var be, aa, bf, ab, bg, bh, bi int32
	ac = m.G0
	g = ac - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ad
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if B != 12 {
		l = r
		p = B
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	l = C
	p = ae
m:
	D = p & 255
	if D != 7 {
		goto n
	}
	d = l
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(aH) {
		goto o
	}
	u = j
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, u, l0+aM, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	V = l0 + U
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aO != 0 {
		n = V
		goto p
	}
	m.StepsLeft = b - 1
	Fn3627(m, U, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = 11252440
p:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		f = e
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR != 10 {
		w = e
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn3635(m, e, n, 8, int32(uint32(aU)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
j:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + a5
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if Y&65280 == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
b:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if be == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn5094(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
l:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bi + 56
c:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bb == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = 1
	goto b
n:
	if D != 10 {
		c = l
		H = p
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto d
	}
	c = F
	H = G
s:
	I = H & 255
	switch I + -6 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	if 2 < uint32(I) {
		goto v
	}
	if p&255 != 10 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if an == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ao = Fn3623(m, O)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+P)+8)))
	if aq != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3627(m, P, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
w:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn3837(m, h, K, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	S = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b - 1
	Fn3627(m, L, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = 11252440
	goto g
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+ak, l0+al, l1, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
u:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ah != 0 {
		K = J
		goto y
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = 11252440
y:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N == 0 {
		goto x
	}
	if N != 10 {
		t = s
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aj + 8
	goto g
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+R)+8)))
	if aB != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, R, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if av != 2 {
		d = c
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		d = c
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = b - 1
	T = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aJ&64 != 0 {
		u = T
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + -1
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aL
	goto h
e:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aZ != 10 {
		q = n
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	q = a0 + 8
z:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if X&65280 == 0 {
		o = f
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a2 + 1
	o = f
	goto j
i:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aY
	f = w
	goto e
q:
	W = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		f = W
		goto e
	}
	w = W
	goto i
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a9&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3860(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h, ae, n, p, D, E, F, d, r, i, af, G, H, ag, I int32
	var ah, s, ai, aj, J, ak, al, t, am, K, an, L, ao, ap, aq, N int32
	var ar, as, at, au, av, u, aw, O, ax, P, ay, az, Q, aA, aB, aC int32
	var aD, v, aE, R, aF, S, aG, aH, aI, aJ, j, aK, aL, aM, aN, aO int32
	var T, aP, aQ, e, k, aR, U, aS, aT, aU, aV, w, aW, f, aX, aY int32
	var q, aZ, a0, x, a1, a2, a3, a4, a5, V, a6, y, a7, c, a8, W int32
	var o, z, a9, ba, X, bb, bc, Y, bd, g, be, A, bf, bg, B, Z int32
	var bh, l, bi, aa, bj, bk, bl, bm, C, bn, ab, bo, ac, bp, bq, br int32
	var bs, bt int32
	var bu int64
	ad = m.G0
	h = ad - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ae
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if p != 7 {
		goto n
	}
	e = n
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(aR) {
		goto o
	}
	w = k
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn3840(m, w, aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aZ == 0 {
		c = f
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a0 != 10 {
		y = f
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if a1 == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3635(m, f, q, 4, int32(uint32(a3)>>31), h+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = a4
c:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if be == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bg
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if Z&65280 == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bh + 1
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5094(m, l)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
b:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return bt + 56
e:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = l0 + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if bn == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn5094(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
k:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if br == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bs)+8)) = 1
	goto b
n:
	if p != 10 {
		d = n
		r = p
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = D + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if F == 7 {
		e = E
		goto d
	}
	d = E
	r = F
r:
	switch r + -6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if 2 < uint32(r) {
		goto u
	}
	if p != 10 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aA == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aB = Fn3623(m, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aE == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, d, as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aw == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ax + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
t:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = af + G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ag == G {
		goto v
	}
	I = 0
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ai != 10 {
		J = s
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	J = aj + 8
x:
	m.StepsLeft = b - 1
	Fn3837(m, i, H+I, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if am == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	N = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, i)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
v:
	I = 16
	goto w
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = b - 1
	j = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if aL != 2 {
		e = d
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aM + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	T = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		e = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, j)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
o:
	m.StepsLeft = b - 1
	U = Fn5221(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aT&64 != 0 {
		w = U
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + -1
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	w = aV
	goto h
f:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if a8 != 10 {
		o = 0
		z = q
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	o = W
	z = W + 8
y:
	bu = *(*int64)(unsafe.Add(a, uint32(z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(c))) = bu
	if o == 0 {
		g = c
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	X = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5410(m, o)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	g = c
	goto c
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a7
	c = y
	goto f
p:
	V = x + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if a6 == 0 {
		c = V
		goto f
	}
	y = V
	goto i
z:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bc == 0 {
		g = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
	g = c
	goto c
q:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bk&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3864(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h, ae, n, p, E, F, G, d, r, i, af, ag, ah, s, ai int32
	var aj, H, ak, al, t, am, I, an, J, ao, ap, aq, K, ar, as, at int32
	var au, av, u, aw, L, ax, N, ay, az, O, aA, aB, aC, aD, v, aE int32
	var P, aF, Q, aG, aH, aI, aJ, j, aK, aL, aM, aN, aO, R, aP, aQ int32
	var e, k, aR, S, aS, aT, aU, aV, w, aW, f, aX, aY, q, aZ, a0 int32
	var x, a1, a2, a3, a4, a5, T, a6, y, a7, c, a8, U, o, z, a9 int32
	var ba, V, bb, bc, W, bd, g, be, A, bf, bg, B, X, bh, l, bi int32
	var Y, bj, bk, bl, bm, C, bn, Z, bo, aa, bp, bq, br, bs, bt, D int32
	var bu, ab, bv, ac, bw, bx, by int32
	var bz int64
	ad = m.G0
	h = ad - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ae
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if p != 7 {
		goto o
	}
	e = n
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(aR) {
		goto p
	}
	w = k
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn3845(m, w, l0+aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aZ == 0 {
		c = f
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a0 != 10 {
		y = f
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if a1 == 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3635(m, f, q, 4, int32(uint32(a3)>>31), h+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = a4
c:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if be == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bg
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if X&65280 == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bh + 1
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5094(m, l)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
b:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if bu == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn5094(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
k:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return by + 56
e:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = l0 + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if bn == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn5094(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
l:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if br == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bs)+8)) = 1
	goto b
o:
	if p != 10 {
		d = n
		r = p
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		e = F
		goto d
	}
	d = F
	r = G
s:
	switch r + -6 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	if 2 < uint32(r) {
		goto v
	}
	if p != 10 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if aA == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aB = Fn3623(m, O)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aE == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
m:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
t:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, d, l0+as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aw == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ax + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
u:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ai != 10 {
		H = s
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	H = aj + 8
w:
	m.StepsLeft = b - 1
	Fn3837(m, i, l0+ag, H, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if am == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
n:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	K = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, i)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = b - 1
	j = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if aL != 2 {
		e = d
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aM + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	R = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		e = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, j)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
p:
	m.StepsLeft = b - 1
	S = Fn5221(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aT&64 != 0 {
		w = S
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + -1
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	w = aV
	goto h
f:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if a8 != 10 {
		o = 0
		z = q
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	o = U
	z = U + 8
x:
	bz = *(*int64)(unsafe.Add(a, uint32(z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(c))) = bz
	if o == 0 {
		g = c
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	V = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn5410(m, o)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	g = c
	goto c
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a7
	c = y
	goto f
q:
	T = x + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if a6 == 0 {
		c = T
		goto f
	}
	y = T
	goto i
y:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bc == 0 {
		g = c
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bd + 1
	g = c
	goto c
r:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bk&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, f, Y, k, n, A, B, C, c, p, g, Z, aa, D, ab, ac int32
	var E, ad, ae, af, q, ag, F, ah, G, ai, aj, ak, H, al, am, an int32
	var ao, ap, r, aq, I, ar, J, as, at, K, au, av, aw, L, ax, ay int32
	var az, s, aA, N, aB, O, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK int32
	var P, aL, aM, Q, aN, aO, d, i, aP, R, aQ, aR, aS, aT, t, aU int32
	var e, aV, aW, u, aX, aY, v, aZ, a0, a1, a2, a3, S, a4, w, a5 int32
	var l, a6, o, a7, x, a8, a9, y, T, ba, j, bb, U, bc, bd, be int32
	var bf, z, bg, V, bh, W, bi, bj, bk, bl, bm int32
	var bn int64
	X = m.G0
	f = X - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + Y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n != 7 {
		goto m
	}
	d = k
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(aP) {
		goto n
	}
	t = i
g:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, t, l0+aU, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aX == 0 {
		l = e
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aY != 10 {
		w = e
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aZ == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	m.StepsLeft = b - 1
	a2 = Fn3635(m, e, u, 2, int32(uint32(a1)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	o = a2
p:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a7 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + a9
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if T&65280 == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ba + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	U = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5094(m, j)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bm + 56
c:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bg == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5094(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
j:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bk == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bl)+8)) = 1
	goto b
m:
	if n != 10 {
		c = k
		p = n
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto d
	}
	c = B
	p = C
r:
	switch p + -6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if 2 < uint32(p) {
		goto u
	}
	if n != 10 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if au == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	av = Fn3623(m, K)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+L)+8)))
	if ax != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3627(m, L, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
v:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aA == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
k:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aE&6 == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aF)+8)) = 0
	goto b
s:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+am, l0+an, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aq == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ar + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ab != 0 {
		E = D
		goto w
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = 11252440
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, g, E, l0+ad, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ag == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ah + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
l:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	H = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q)+8)))
	if aN != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, Q, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	h = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aH != 2 {
		d = c
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		d = c
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, h)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
n:
	m.StepsLeft = b - 1
	R = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aR&64 != 0 {
		t = R
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + -1
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aT
	goto g
e:
	bn = *(*int64)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(l))) = bn
	o = l
	goto p
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	l = w
	goto e
o:
	S = v + 8
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a4 == 0 {
		l = S
		goto e
	}
	w = S
	goto h
q:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bd&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3872(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, h, af, n, p, D, E, F, d, r, i, ag, ah, G, ai, aj int32
	var H, ak, s, al, am, I, an, ao, t, ap, J, aq, K, ar, as, at int32
	var L, au, av, aw, ax, ay, u, az, N, aA, O, aB, aC, P, aD, aE int32
	var aF, Q, aG, aH, aI, v, aJ, R, aK, S, aL, aM, aN, aO, j, aP int32
	var aQ, aR, aS, aT, T, aU, aV, U, aW, aX, e, k, aY, V, aZ, a0 int32
	var a1, a2, w, a3, f, a4, a5, q, a6, a7, x, a8, a9, ba, bb, bc int32
	var W, bd, y, be, c, bf, X, o, z, bg, bh, Y, bi, bj, Z, bk int32
	var g, bl, A, bm, bn, B, aa, bo, l, bp, ab, bq, br, bs, bt, C int32
	var bu, ac, bv, ad, bw, bx, by, bz, bA int32
	var bB int64
	ae = m.G0
	h = ae - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + af
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if p != 7 {
		goto n
	}
	e = n
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(aY) {
		goto o
	}
	w = k
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn3845(m, w, l0+a3, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a6 == 0 {
		c = f
		goto f
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a7 != 10 {
		y = f
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if a8 == 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	bb = Fn3635(m, f, q, 4, int32(uint32(ba)>>31), h+12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = bb
d:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bl == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bn
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if aa&65280 == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5094(m, l)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return bA + 56
c:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = l0 + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if bu == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn5094(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
k:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if by == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bz)+8)) = 1
	goto b
n:
	if p != 10 {
		d = n
		r = p
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = D + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if F == 7 {
		e = E
		goto e
	}
	d = E
	r = F
r:
	switch r + -6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if 2 < uint32(r) {
		goto u
	}
	if p != 10 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if aD == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aE = Fn3623(m, P)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q)+8)))
	if aG != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3627(m, Q, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
v:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aJ == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto l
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
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto b
s:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, d, l0+av, l0+aw, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if az == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
t:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ai != 0 {
		H = G
		goto w
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	H = 11252440
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if al != 10 {
		I = s
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	I = am + 8
x:
	m.StepsLeft = b - 1
	Fn3837(m, i, H, I, l1, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ap == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	L = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+U)+8)))
	if aW != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, U, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	j = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if aQ != 2 {
		e = d
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	T = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		e = d
		goto e
	}
	m.StepsLeft = b - 1
	Fn5253(m, j)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = b - 1
	V = Fn5221(m, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a0&64 != 0 {
		w = V
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + -1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = a2
	goto h
f:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bf != 10 {
		o = 0
		z = q
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	o = X
	z = X + 8
y:
	bB = *(*int64)(unsafe.Add(a, uint32(z)))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(c))) = bB
	if o == 0 {
		g = c
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5410(m, o)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = c
	goto d
i:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = be
	c = y
	goto f
p:
	W = x + 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if bd == 0 {
		c = W
		goto f
	}
	y = W
	goto i
z:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bj == 0 {
		g = c
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
	g = c
	goto d
q:
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if br&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3874(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, f, ax, v, R, S, ay, p, T, c, U, az, V, e, W, aA int32
	var aB, q, aC, r, aD, aE, j, aF, w, aG, aH, d, x, aI, aJ, aK int32
	var aL, k, X, aM, aN, Y, Z, aO, y, z, aP, aa, ab, A, ac, s int32
	var t, aQ, ad, aR, aS, ae, B, af, C, D, ag, aT, aU, aV, ah, aW int32
	var aX, aY, aZ, a0, E, a1, a2, F, ai, a3, G, a4, aj, a5, a6, a7 int32
	var H, ak, I, a8, a9, ba, g, bb, bc, J, bd, be, bf, bg, bh, al int32
	var bi, K, bj, h, L, bk, am, bl, o, bm, N, bn, bo, O, an, bp int32
	var l, bq, br, bs, bt, bu, bv, bw, bx, i, by, ao, ap, aq, bz, P int32
	var ar, bA, u, bB, as, bC, n, bD, at, bE, bF, bG, bH, Q, bI, au int32
	var bJ, av, bK, bL, bM int32
	var bN int64
	_, _ = aK, aY
	aw = m.G0
	f = aw - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + ax
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if R != 12 {
		p = v
		T = R
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	p = S
	T = ay
r:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch T&255 + -8 {
	case 0:
		V = p
		goto g
	default:
	case 2:
		goto s
	}
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, p, a6, l1, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
u:
	i = 11252440
h:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if by == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ao&65280 == 0 {
		u = i
		goto i
	}
	if ao&255 != 10 {
		P = i
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = ap + 8
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+17)))
	if bz == 0 {
		u = aq
		goto i
	}
	P = aq
v:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA + 1
	u = P
i:
	bN = *(*int64)(unsafe.Add(a, uint32(u)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = l0 + bB
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(as))) = bN
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	at = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn5094(m, n)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
d:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = l0 + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if bI == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn5094(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
j:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bM + 56
c:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, br, c, bs+bt)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	i = bw
	goto h
k:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bb == 0 {
		h = g
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bc != 10 {
		K = g
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if bd == 0 {
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	bg = Fn3635(m, g, c, 1, int32(uint32(bf)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	o = bg
m:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + bo
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	if an&65280 == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bp + 1
	goto b
n:
	I = e + ak
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if a8 == 0 {
		l = e
		goto c
	}
	if H == 0 {
		g = I
		goto k
	}
	m.StepsLeft = b - 1
	a9 = Fn3876(m, H, I, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	i = a9
	goto h
g:
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aA + aB
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if W != aC {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r < 16 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	H = aD
	ak = r
	goto n
s:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if az != 8 {
		goto t
	}
	V = U + 8
	goto g
y:
	if -1 < r {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aF) < 1073741824 {
		d = e
		x = W
		goto A
	}
	m.StepsLeft = b - 1
	w = Fn118(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if w == 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aH
A:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+200))
	if aI != 0 {
		goto o
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aJ&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aK = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(X) < 2 {
		y = k
		goto C
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aM&64 != 0 {
		Y = k
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + -1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = aN
D:
	m.StepsLeft = b - 1
	Z = Fn5221(m, Y)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	y = Z
C:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(z+(aP|aa)<<2)))
	if ab == -1 {
		goto p
	}
	A = z + ab
	ac = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ac == j {
		C = A
		goto q
	}
	s = A
	t = ac
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aQ != aa {
		goto f
	}
	if t == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ad != aR {
		goto f
	}
	m.StepsLeft = b - 1
	aS = Fn7207(m, t+16, j+16, ad)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		C = s
		goto q
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ae == -1 {
		goto p
	}
	B = z + ae
	af = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if af != j {
		s = B
		t = af
		goto E
	}
	C = B
q:
	D = C
F:
	if D != 0 {
		g = D
		goto k
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+200))
	if aT != 0 {
		l = d
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aU&128 == 0 {
		l = d
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aV == 0 {
		goto G
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
G:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aY = Fn5228(m, aX, j, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + a2
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ai&65280 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a3 + 1
	goto b
z:
	if r&4 == 0 {
		l = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if a4&33554431 != 0 {
		goto H
	}
	aj = 0
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aj
	ak = a5
	goto n
a:
	m.StepsLeft = b
	return 0
p:
	D = 0
	goto F
H:
	aj = G
	goto I
e:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if am&65280 == 0 {
		o = h
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	o = h
	goto m
l:
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bj
	h = K
	goto e
x:
	al = J + 8
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if bi == 0 {
		h = al
		goto e
	}
	K = al
	goto l
w:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bF&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, n)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3877(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, f, ax, v, R, S, ay, o, T, az, U, aA, V, c, e, W int32
	var aB, aC, p, aD, q, aE, aF, i, aG, w, aH, aI, d, x, aJ, aK int32
	var aL, aM, j, X, aN, aO, Y, Z, aP, y, z, aQ, aa, ab, A, ac int32
	var r, s, aR, ad, aS, aT, ae, B, af, C, D, ag, aU, aV, aW, aX int32
	var aY, aZ, E, a0, a1, F, ah, a2, G, a3, ai, a4, a5, a6, H, aj int32
	var I, a7, a8, a9, g, ba, bb, J, bc, bd, be, bf, bg, ak, bh, K int32
	var bi, n, bj, t, bk, L, bl, bm, N, al, bn, k, bo, bp, bq, br int32
	var bs, bt, bu, bv, h, bw, am, an, ao, bx, O, ap, by, u, bz, aq int32
	var bA, bB, P, bC, ar, bD, as, bE, bF, l, bG, at, bH, bI, bJ, bK int32
	var Q, bL, au, bM, av, bN, bO, bP int32
	var bQ, bR int64
	_, _ = aL, aX
	aw = m.G0
	f = aw - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + ax
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if R != 12 {
		o = v
		T = R
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	o = S
	T = ay
r:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch T&255 + -8 {
	case 0:
		V = o
		goto g
	default:
	case 2:
		goto s
	}
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, o, a5, l1, l0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
u:
	h = 11252440
h:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bw == 0 {
		goto i
	}
	if h == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am&65280 == 0 {
		u = h
		goto j
	}
	if am&255 != 10 {
		O = h
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = an + 8
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(an)+17)))
	if bx == 0 {
		u = ao
		goto j
	}
	O = ao
v:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	by = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = by + 1
	u = O
j:
	bR = *(*int64)(unsafe.Add(a, uint32(u)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = l0 + bz
	bA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(aq))) = bR
i:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	P = l0 + bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if bC == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn5094(m, bE)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	at = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn5094(m, l)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
d:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = l0 + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if bL == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn5094(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
k:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bP + 56
c:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bp, c, bq+br)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	h = bu
	goto h
l:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ba == 0 {
		n = g
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bb != 10 {
		K = g
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if bc == 0 {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.StepsLeft = b - 1
	bf = Fn3635(m, g, c, 2, int32(uint32(be)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	t = bf
y:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bk == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + bm
	al = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if al&65280 == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bn + 1
	goto b
n:
	I = e + aj
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if a7 == 0 {
		k = e
		goto c
	}
	if H == 0 {
		g = I
		goto l
	}
	m.StepsLeft = b - 1
	a8 = Fn3876(m, H, I, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	h = a8
	goto h
g:
	c = l0 + az
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = aB + aC
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if W != aD {
		k = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q < 16 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	H = aE
	aj = q
	goto n
s:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if aA != 8 {
		goto t
	}
	V = U + 8
	goto g
z:
	if -1 < q {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aG) < 1073741824 {
		d = e
		x = W
		goto B
	}
	m.StepsLeft = b - 1
	w = Fn118(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if w == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aI
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+200))
	if aJ != 0 {
		goto o
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aK&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aL = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(X) < 2 {
		y = j
		goto D
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aN&64 != 0 {
		Y = j
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + -1
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = aO
E:
	m.StepsLeft = b - 1
	Z = Fn5221(m, Y)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	y = Z
D:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(z+(aQ|aa)<<2)))
	if ab == -1 {
		goto p
	}
	A = z + ab
	ac = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ac == i {
		C = A
		goto q
	}
	r = A
	s = ac
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aR != aa {
		goto f
	}
	if s == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ad != aS {
		goto f
	}
	m.StepsLeft = b - 1
	aT = Fn7207(m, s+16, i+16, ad)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		C = r
		goto q
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ae == -1 {
		goto p
	}
	B = z + ae
	af = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if af != i {
		r = B
		s = af
		goto F
	}
	C = B
q:
	D = C
G:
	if D != 0 {
		g = D
		goto l
	}
C:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+200))
	if aU != 0 {
		k = d
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aV&128 == 0 {
		k = d
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aX = Fn5228(m, aW, i, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aZ == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + a1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ah&65280 == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a2 + 1
	goto b
A:
	if q&4 == 0 {
		k = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if a3&33554431 != 0 {
		goto H
	}
	ai = 0
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ai
	aj = a4
	goto n
a:
	m.StepsLeft = b
	return 0
p:
	D = 0
	goto G
H:
	ai = G
	goto I
e:
	bQ = *(*int64)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(n))) = bQ
	t = n
	goto y
m:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bi
	n = K
	goto e
x:
	ak = J + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if bh == 0 {
		n = ak
		goto e
	}
	K = ak
	goto m
w:
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bI&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, l)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3891(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, f, S, T, aw, ax, c, e, U, ay, az, q, aA, r, aB, aC int32
	var i, aD, w, aE, aF, d, x, aG, aH, aI, aJ, j, V, aK, aL, W int32
	var X, aM, y, z, aN, Y, Z, A, aa, s, t, aO, ab, aP, aQ, ac int32
	var B, ad, C, D, ae, aR, aS, aT, af, ag, aU, aV, E, ah, aW, k int32
	var aX, aY, aZ, a0, F, a1, a2, G, ai, a3, H, a4, aj, a5, a6, I int32
	var ak, J, a7, a8, a9, g, ba, bb, K, bc, bd, be, bf, bg, al, bh int32
	var L, bi, h, bj, bk, u, N, bl, am, bm, o, bn, O, bo, bp, P int32
	var an, bq, l, br, bs, bt, bu, ao, bv, bw, bx, by, bz, bA, Q, bB int32
	var p, ap, aq, ar, bC, R, as, bD, v, bE, at, bF, n, bG, au, bH int32
	var bI, bJ, bK int32
	var bL int64
	_, _ = aI, aY
	av = m.G0
	f = av - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	T = l0 + S
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aw != 0 {
		c = T
		goto p
	}
	m.StepsLeft = b - 1
	Fn3627(m, S, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = 11252440
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = ay + az
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if U != aA {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r < 16 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	I = aB
	ak = r
r:
	J = e + ak
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if a7 == 0 {
		l = e
		goto c
	}
	if I == 0 {
		g = J
		goto g
	}
	m.StepsLeft = b - 1
	a8 = Fn3876(m, I, J, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Q = a8
s:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bB == 0 {
		goto b
	}
	if Q == 0 {
		goto b
	}
	p = Q
t:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ap&65280 == 0 {
		v = p
		goto h
	}
	if ap&255 != 10 {
		R = p
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = aq + 8
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+17)))
	if bC == 0 {
		v = ar
		goto h
	}
	R = ar
u:
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	bD = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bD + 1
	v = R
h:
	bL = *(*int64)(unsafe.Add(a, uint32(v)))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = l0 + bE
	bF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(at))) = bL
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	au = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5094(m, n)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
d:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bK + 56
a:
	m.StepsLeft = b
	return 0
c:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bt != 10 {
		ao = c
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = bu + 8
w:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+20))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+24))
	m.StepsLeft = b - 1
	bz = m.T0[by].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bs, ao, bv+bw)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Q = bz
	goto s
g:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ba == 0 {
		h = g
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bb != 10 {
		L = g
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if bc == 0 {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.StepsLeft = b - 1
	bf = Fn3635(m, g, c, 8, int32(uint32(be)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	o = bf
j:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + bp
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if an&65280 == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bq + 1
	goto b
q:
	if -1 < r {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aD) < 1073741824 {
		d = e
		x = U
		goto z
	}
	m.StepsLeft = b - 1
	w = Fn118(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if w == 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aF
z:
	aG = *(*int32)(unsafe.Add(a, uint32(x)+200))
	if aG != 0 {
		goto k
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aH&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aI = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(V) < 2 {
		y = j
		goto C
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aK&64 != 0 {
		W = j
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + -1
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = aL
D:
	m.StepsLeft = b - 1
	X = Fn5221(m, W)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	y = X
C:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(z+(aN|Y)<<2)))
	if Z == -1 {
		goto l
	}
	A = z + Z
	aa = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aa == i {
		C = A
		goto m
	}
	s = A
	t = aa
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aO != Y {
		goto f
	}
	if t == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ab != aP {
		goto f
	}
	m.StepsLeft = b - 1
	aQ = Fn7207(m, t+16, i+16, ab)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		C = s
		goto m
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ac == -1 {
		goto l
	}
	B = z + ac
	ad = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ad != i {
		s = B
		t = ad
		goto E
	}
	C = B
m:
	D = C
F:
	if D != 0 {
		g = D
		goto g
	}
B:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+200))
	if aR != 0 {
		l = d
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+17)))
	if aS&128 == 0 {
		l = d
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aT != 10 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = af + 8
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aU != 0 {
		E = ag
		goto n
	}
	k = ag
o:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aY = Fn5228(m, aX, i, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + a2
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if ai&65280 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	goto b
A:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a6 == 0 {
		goto b
	}
	p = 11252440
	goto t
y:
	if r&4 == 0 {
		l = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if a4&33554431 != 0 {
		goto H
	}
	aj = 0
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aj
	ak = a5
	goto r
l:
	D = 0
	goto F
n:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
	k = E
	goto o
G:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aV == 0 {
		k = c
		goto o
	}
	E = c
	goto n
H:
	aj = H
	goto I
e:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bj != 10 {
		u = c
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	u = bk + 8
J:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	am = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if am&65280 == 0 {
		o = h
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bm + 1
	o = h
	goto j
i:
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bi
	h = L
	goto e
x:
	al = K + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if bh == 0 {
		h = al
		goto e
	}
	L = al
	goto i
v:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bI&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, n)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3903(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, f, ay, q, S, T, az, aA, c, aB, U, aC, V, e, W, aD int32
	var aE, r, aF, s, aG, aH, j, aI, x, aJ, aK, d, y, aL, aM, aN int32
	var aO, k, X, aP, aQ, Y, Z, aR, z, A, aS, aa, ab, B, ac, t int32
	var u, aT, ad, aU, aV, ae, C, af, D, E, ag, aW, aX, aY, ah, ai int32
	var aZ, a0, F, aj, a1, l, a2, a3, a4, a5, G, a6, a7, H, ak, a8 int32
	var I, a9, al, ba, bb, bc, J, am, K, bd, be, bf, g, bg, bh, L int32
	var bi, bj, bk, bl, bm, an, bn, N, bo, h, bp, bq, v, O, br, ao int32
	var bs, p, bt, P, bu, bv, Q, ap, bw, n, bx, by, bz, bA, aq, bB int32
	var bC, bD, bE, bF, bG, i, bH, ar, as, at, bI, R, au, bJ, w, bK int32
	var av, bL, o, bM, aw, bN, bO, bP, bQ int32
	var bR int64
	_, _ = aN, a3
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ay
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	T = l0 + S
	az = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if az != 0 {
		c = T
		goto s
	}
	m.StepsLeft = b - 1
	Fn3627(m, S, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = 11252440
s:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch aB + -8 {
	case 0:
		V = q
		goto g
	default:
	case 2:
		goto t
	}
u:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, q, bb, l1, l0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
v:
	i = 11252440
h:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bH == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ar&65280 == 0 {
		w = i
		goto i
	}
	if ar&255 != 10 {
		R = i
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = as + 8
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	if bI == 0 {
		w = at
		goto i
	}
	R = at
w:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
	w = R
i:
	bR = *(*int64)(unsafe.Add(a, uint32(w)))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = l0 + bK
	bL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(av))) = bR
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn5094(m, o)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bQ + 56
a:
	m.StepsLeft = b
	return 0
c:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bz != 10 {
		aq = c
		goto y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bA + 8
y:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	m.StepsLeft = b - 1
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, by, aq, bB+bC)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	i = bF
	goto h
j:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bg == 0 {
		h = g
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bh != 10 {
		N = g
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if bi == 0 {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	m.StepsLeft = b - 1
	bl = Fn3635(m, g, c, 8, int32(uint32(bk)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	p = bl
l:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bt == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + bv
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if ap&65280 == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bw + 1
	goto b
m:
	K = e + am
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if bd == 0 {
		n = e
		goto c
	}
	if J == 0 {
		g = K
		goto j
	}
	m.StepsLeft = b - 1
	be = Fn3876(m, J, K, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	i = be
	goto h
g:
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aD + aE
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if W != aF {
		n = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s < 16 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	J = aG
	am = s
	goto m
t:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if aC != 8 {
		goto u
	}
	V = U + 8
	goto g
A:
	if -1 < s {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aI) < 1073741824 {
		d = e
		y = W
		goto C
	}
	m.StepsLeft = b - 1
	x = Fn118(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if x == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	d = x
	y = aK
C:
	aL = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if aL != 0 {
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if aM&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aN = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(X) < 2 {
		z = k
		goto E
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aP&64 != 0 {
		Y = k
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = aQ
F:
	m.StepsLeft = b - 1
	Z = Fn5221(m, Y)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	z = Z
E:
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(A+(aS|aa)<<2)))
	if ab == -1 {
		goto o
	}
	B = A + ab
	ac = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ac == j {
		D = B
		goto p
	}
	t = B
	u = ac
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aT != aa {
		goto f
	}
	if u == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ad != aU {
		goto f
	}
	m.StepsLeft = b - 1
	aV = Fn7207(m, u+16, j+16, ad)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		D = t
		goto p
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ae == -1 {
		goto o
	}
	C = A + ae
	af = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if af != j {
		t = C
		u = af
		goto G
	}
	D = C
p:
	E = D
H:
	if E != 0 {
		g = E
		goto j
	}
D:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+200))
	if aW != 0 {
		n = d
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aX&128 == 0 {
		n = d
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aY != 10 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = ah + 8
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if aZ != 0 {
		F = ai
		goto q
	}
	l = ai
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	a3 = Fn5228(m, a2, j, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a5 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + a7
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if ak&65280 == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a8 + 1
	goto b
B:
	if s&4 == 0 {
		n = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if a9&33554431 != 0 {
		goto J
	}
	al = 0
K:
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	J = al
	am = ba
	goto m
o:
	E = 0
	goto H
q:
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1 + 1
	l = F
	goto r
I:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a0 == 0 {
		l = c
		goto r
	}
	F = c
	goto q
J:
	al = I
	goto K
e:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bp != 10 {
		v = c
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	v = bq + 8
L:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if ao&65280 == 0 {
		p = h
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bs + 1
	p = h
	goto l
k:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bo
	h = N
	goto e
z:
	an = L + 8
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if bn == 0 {
		h = an
		goto e
	}
	N = an
	goto k
x:
	bO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bO&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, o)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4039(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, k, ai, l, aj, ak, f, e, p, al, v, am, an, w, ao, ap int32
	var x, q, aq, y, ar, z, A, as, B, at, C, h, au, D, av, E int32
	var aw, F, G, ax, H, I, i, ay, J, K, r, az, L, aA, N, aB int32
	var aC, O, aD, n, aE, aF, aG, aH, c, P, aI, aJ, aK, o, aL, aM int32
	var d, Q, aN, R, aO, S, aP, aQ, T, U, aR, V, aS, W, aT, aU int32
	var X, Y, j, aV, Z, aa, s, aW, ab, aX, aY, aZ, ac, a0, a1, ad int32
	var a2, a3, a4, ae, t, a5, a6, u, a7, af, a8, ag, a9, ba, bb, bc int32
	var g int32
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aj != 6 {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ak != 6 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + al
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if am&64 != 0 {
		w = 6
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
	w = 262
l:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ao&64 != 0 {
		g = l1
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		g = l1
		goto b
	}
m:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aD != 6 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aE&64 != 0 {
		c = n
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
	c = n
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P == 6 {
		goto o
	}
	if P != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
p:
	m.StepsLeft = b - 1
	aJ = Fn5123(m, k)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = aJ
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aN
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aO&64 != 0 {
		goto r
	}
	S = 262
s:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = S
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aP&64 != 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T == 0 {
		t = c
		goto d
	}
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a7 == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
h:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bb
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + aq
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar&64 != 0 {
		goto u
	}
	z = 262
v:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	g = l1
	goto b
t:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = A & as & 512
	if A&64 != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at != 1 {
		goto i
	}
	C = q + p
	m.StepsLeft = b - 1
	h = Fn5417(m, e, C&-8+24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = av & -513
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = aw + 1
	if F == D {
		goto w
	}
	G = 16
	base.MemoryCopy(m, h+p+G, f+G, F)
w:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E | B
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + ax
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	g = l1
	goto b
u:
	z = 6
	goto v
i:
	I = q + p
	m.StepsLeft = b - 1
	i = Fn5415(m, I&-8+24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	J = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	K = i + 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r == J {
		goto x
	}
	base.MemoryCopy(m, K, e+16, r)
x:
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = az + 1
	if L == 0 {
		goto y
	}
	base.MemoryCopy(m, K+r, f+16, L)
y:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B | 22
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + aA
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 262
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aB&64 != 0 {
		g = l1
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	O = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O == 0 {
		goto m
	}
	g = l1
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	aG = Fn5123(m, l)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = aG
	goto f
o:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aL&64 != 0 {
		d = o
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aM + 1
	d = o
	goto g
d:
	m.StepsLeft = b - 1
	Fn5416(m, t)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
q:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U != 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = l0 + aR
	*(*int32)(unsafe.Add(a, uint32(V))) = c
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aS&64 != 0 {
		goto A
	}
	W = 262
B:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = W
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aT&64 != 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	X = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X == 0 {
		t = d
		goto d
	}
	goto c
r:
	S = 6
	goto s
z:
	Y = U + Q
	m.StepsLeft = b - 1
	j = Fn5415(m, Y&-8+24)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	aa = j + 16
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == Z {
		goto C
	}
	base.MemoryCopy(m, aa, c+16, s)
C:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = aW + 1
	if ab == 0 {
		goto D
	}
	base.MemoryCopy(m, aa+s, d+16, ab)
D:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = l0 + aZ
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aY&aX&512 | 22
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a0&64 != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
j:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a3&64 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto c
	}
	t = d
	goto d
A:
	W = 6
	goto B
}
func Fn4056(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, e, c, d, ap, r, aq, ar, A, s, as, at, t, au, B, o int32
	var av, C, aw, ax, ay, az, aA, aB, D, E, i, aC, u, p, j, aD int32
	var aE, F, aF, aG, G, v, H, aH, I, J, k, K, L, N, O, P int32
	var Q, R, S, aI, T, w, U, V, x, aJ, aK, W, X, aL, Y, aM int32
	var aN, aO, Z, aP, aa, aQ, aR, aS, ab, l, ac, aT, ad, aU, ae, aV int32
	var aW, af, aX, aY, aZ, a0, f, a1, ag, a2, ah, a3, ai, a4, aj, ak int32
	var a5, g, h, a6, n, a7, al, a8, a9, ba, bb, bc, am, y, bd, be int32
	var bf, bg, z, bh, an, q int32
	var bi int64
	_ = bc
	ao = m.G0
	e = ao - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&536872960 == 0 {
		goto g
	}
	if r&2048 == 0 {
		A = r
		goto k
	}
	m.StepsLeft = b - 1
	Fn3601(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = ar
k:
	s = *(*int32)(unsafe.Add(a, _consts[33]))
	if A&536870912 == 0 {
		t = s
		goto h
	}
	if s != 0 {
		t = s
		goto h
	}
	m.StepsLeft = b - 1
	Fn3603(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[33]))
	t = at
h:
	if t == 0 {
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if au&64 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = B + -48
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	C = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3232(m, o)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az&6 == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
n:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ab == 0 {
		goto o
	}
	l = c + 48
	ac = ab
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if aT == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
i:
	af = ac + -1
	if af != 0 {
		l = l + 16
		ac = af
		goto p
	}
o:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aX&8 == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3653(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
q:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a0 == 0 {
		g = l0
		h = l1
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = l0
	h = l1
b:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if a6&32 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	al = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3232(m, n)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if bb&4 == 0 {
		goto t
	}
	bc = 312
	am = *(*int32)(unsafe.Add(a, _consts[38]))
	y = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, _consts[39])) = bd
	be = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, _consts[40])) = be
	*(*int32)(unsafe.Add(a, _consts[38])) = y
	m.StepsLeft = b - 1
	Fn5416(m, am)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
u:
	bg = *(*int32)(unsafe.Add(a, _consts[33]))
	if bg == 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if bh == 149 {
		q = z
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = z
	an = 11253092
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	q = an
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
g:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB != 2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	D = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(i) <= uint32(aC) {
		goto x
	}
	if E&262144 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if aD&1 != 0 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + j*28
y:
	F = u << 4
	aF = *(*int32)(unsafe.Add(a, uint32(p)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+56))
	G = aF + aG
	if G != j {
		goto z
	}
	v = c + F + 41
	H = j - u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aH != 0 {
		goto j
	}
	I = H + 1
	if I != 0 {
		v = v + -16
		H = I
		goto A
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(T) <= uint32(i) {
		goto B
	}
	w = i<<4 + c + 56
	U = i - T
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	V = U + 1
	if V != 0 {
		w = w + 16
		U = V
		goto C
	}
B:
	x = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if x&1 == 0 {
		W = x
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[35]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+x)))
	W = aK
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int32)(unsafe.Add(a, _consts[42])) = c
	X = *(*int32)(unsafe.Add(a, _consts[43]))
	if X != 1426 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	q = aL | 1
	goto f
a:
	m.StepsLeft = b
	return 0
l:
	ax = *(*int32)(unsafe.Add(a, uint32(B+-44)))
	if ax&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, o)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[42])) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	if Z != 0 {
		aa = Z
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aa = aP
F:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aR != 1 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3642(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
G:
	*(*int32)(unsafe.Add(a, _consts[42])) = l0
	goto n
x:
	if E&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + i*28
	goto c
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI | 524288
	goto c
z:
	J = j - u
	k = c + F
	K = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = k + (G-j)<<4
	N = 40
	O = k + N
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(L+N))) = P
	Q = 32
	bi = *(*int64)(unsafe.Add(a, uint32(k+Q)))
	*(*int64)(unsafe.Add(a, uint32(L+Q))) = bi
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	R = P | K
	S = J + 1
	if S != 0 {
		J = S
		k = k + -16
		K = R
		goto H
	}
	if R&65280 == 0 {
		goto c
	}
	goto j
E:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN | 131072
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = Y
	h = aM
	goto b
r:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ah != 26 {
		aj = f
		ak = ah
		goto I
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if a3&2 == 0 {
		g = l0
		h = l1
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = ai
	ak = a4
I:
	if ak&-1008 != 0 {
		g = l0
		h = l1
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, aj)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = l0
	h = l1
	goto b
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a9&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, n)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto e
t:
	*(*int32)(unsafe.Add(a, _consts[39])) = c
	goto u
v:
	q = h + 28
	goto f
}
func Fn4069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, l, e, aP, c, A, aQ, f, B, aR, aS, n, aT, aU, C, aV int32
	var W, aW, aX, aY, aZ, a0, a1, X, Y, a2, Z, a3, a4, a5, a6, D int32
	var a7, a8, E, a9, ba, F, aa, o, ab, G, bb, ac, H, d, ad, ae int32
	var I, af, bc, j, bd, be, bf, bg, bh, bi, p, bj, ag, bk, bl, ah int32
	var ai, bm, aj, bn, g, bo, q, bp, ak, al, J, K, am, an, bq, br int32
	var ao, r, ap, s, aq, t, bs, ar, bt, bu, as, at, bv, au, bw, h int32
	var bx, u, by, av, aw, L, N, ax, ay, bz, bA, az, v, aA, w, aB int32
	var O, aC, bB, bC, bD, bE, k, P, bF, bG, Q, bH, bI, bJ, R, i int32
	var bK, x, bL, aD, aE, S, T, aF, aG, bM, bN, aH, y, aI, z, aJ int32
	var bO, U, bP, aK, aL, bQ, V, bR, bS, bT, bU, bV, bW, bX, bY, aM int32
	var bZ, aN int32
	var b0, b1 int64
	aO = m.G0
	l = aO - 16
	m.G0 = l
	e = l1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = l0 + aP
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A) <= uint32(aQ) {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B&255 != 11 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = aR + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aT == 0 {
		goto u
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(n)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(c))) = b0
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if a9&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	ba = *(*int32)(unsafe.Add(a, uint32(E)+28))
	F = ba + A<<4
	aa = F + -8
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	if o&33554431 == 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ab != 10 {
		ac = ab
		H = 0
		d = c
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	ac = bb
	H = G
	d = G + 8
v:
	ad = ac & 255
	if int32(uint32(o)>>(uint(ad)%32))&1 != 0 {
		goto a
	}
	if o&29360128 == 0 {
		goto c
	}
	if ad != 8 {
		goto c
	}
	ae = F + -12
	if o&4194304 == 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(ae)))
	if o&524288 != 0 {
		goto x
	}
	af = I + 4
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	j = af
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(af+bc<<3) <= uint32(j) {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if bd&8 == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	m.StepsLeft = b - 1
	bh = Fn3592(m, be, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		goto a
	}
h:
	j = j + 8
	goto y
m:
	m.G0 = l + 16
	m.StepsLeft = b
	return aN
A:
	aN = aM
	goto m
a:
	aM = e + 28
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if bZ == 64 {
		e = aM
		goto s
	}
	goto A
n:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = bY
	goto m
t:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if B&65280 == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if W&65280 == 0 {
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aW + 1
B:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	m.StepsLeft = b - 1
	a0 = Fn4813(m, c, aZ, l+15)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a0 == 0 {
		goto C
	}
	if X&255 == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto n
b:
	m.StepsLeft = b
	return 0
C:
	if X&255 != 0 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if a5&1 != 0 {
		goto d
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(n))) = b1
	goto d
i:
	m.StepsLeft = b - 1
	Fn3576(m, E, F+-16, A, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto n
x:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	m.StepsLeft = b - 1
	bV = Fn3592(m, I, bU)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if bV != 0 {
		goto a
	}
	goto i
c:
	O = *(*int32)(unsafe.Add(a, uint32(aa)))
	if O&4096 == 0 {
		goto D
	}
	aC = 0
	m.StepsLeft = b - 1
	bB = Fn3538(m, d, aC, aC)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB != 0 {
		goto a
	}
D:
	if O&32768 == 0 {
		goto j
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bD != 8 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, _consts[42]))
	k = bE
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bF != 8 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = bG
q:
	i = R
G:
	if i == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	if x == i {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bL&1 == 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+268))
	if aD != 0 {
		goto I
	}
	aJ = 0
J:
	if aJ != 0 {
		goto a
	}
j:
	if H == 0 {
		goto K
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if bO != 0 {
		goto i
	}
K:
	U = 0
	bP = *(*int32)(unsafe.Add(a, _consts[42]))
	aK = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	if aK == U {
		V = U
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if aL == 0 {
		V = U
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	V = int32(uint32(bQ) >> 31)
r:
	m.StepsLeft = b - 1
	bR = Fn3578(m, O, d, V, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if bR != 0 {
		goto a
	}
	goto i
w:
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bs&32 == 0 {
		goto L
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	bt = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(bt) <= uint32(int32(uint32(ar+-1)>>2)) {
		goto M
	}
	bu = *(*int32)(unsafe.Add(a, _consts[35]))
	as = *(*int32)(unsafe.Add(a, uint32(bu+ar)))
	if as != 0 {
		h = as
		goto k
	}
M:
	m.StepsLeft = b - 1
	at = Fn4822(m, t, 0, 128)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if at != 0 {
		h = at
		goto k
	}
	goto c
z:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bj&32 == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	bk = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(bk) <= uint32(int32(uint32(ag+-1)>>2)) {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, _consts[35]))
	ah = *(*int32)(unsafe.Add(a, uint32(bl+ag)))
	if ah != 0 {
		g = ah
		goto l
	}
O:
	m.StepsLeft = b - 1
	ai = Fn4822(m, p, 0, 128)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if ai != 0 {
		g = ai
		goto l
	}
	goto h
l:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if q == g {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bp&1 == 0 {
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+268))
	if ak != 0 {
		goto Q
	}
	aq = 0
R:
	if aq != 0 {
		goto a
	}
	goto h
N:
	m.StepsLeft = b - 1
	aj = Fn4831(m, p, 388)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if aj == 0 {
		goto h
	}
	g = aj
	goto l
e:
	aq = s
	goto R
P:
	ao = q
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = base.B2i32(r == g)
	if r == g {
		s = ap
		goto e
	}
	if r != 0 {
		ao = r
		goto S
	}
	s = ap
	goto e
Q:
	al = ak + 1
	J = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = al + -1
	am = 0
	an = base.B2i32(K != am)
	if K == am {
		s = an
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+284))
	br = *(*int32)(unsafe.Add(a, uint32(bq+J)))
	if br != g {
		al = K
		J = J + 4
		goto T
	}
	s = an
	goto e
k:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if u == h {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if by&1 == 0 {
		goto U
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)+268))
	if av != 0 {
		goto V
	}
	aB = 0
W:
	if aB != 0 {
		goto a
	}
	goto c
L:
	m.StepsLeft = b - 1
	au = Fn4831(m, t, 388)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if au == 0 {
		goto c
	}
	h = au
	goto k
f:
	aB = w
	goto W
U:
	az = u
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = base.B2i32(v == h)
	if v == h {
		w = aA
		goto f
	}
	if v != 0 {
		az = v
		goto X
	}
	w = aA
	goto f
V:
	aw = av + 1
	L = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = aw + -1
	ax = 0
	ay = base.B2i32(N != ax)
	if N == ax {
		w = ay
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+284))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+L)))
	if bA != h {
		aw = N
		L = L + 4
		goto Y
	}
	w = ay
	goto f
p:
	i = 0
	goto G
F:
	if P != 0 {
		R = P
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if Q == 0 {
		goto Z
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bH != 1 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bI != 0 {
		R = 0
		goto q
	}
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k = bJ
	goto E
g:
	aJ = z
	goto J
H:
	aH = x
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = base.B2i32(y == i)
	if y == i {
		z = aI
		goto g
	}
	if y != 0 {
		aH = y
		goto aa
	}
	z = aI
	goto g
I:
	aE = aD + 1
	S = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = aE + -1
	aF = 0
	aG = base.B2i32(T != aF)
	if T == aF {
		z = aG
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)+284))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+S)))
	if bN != i {
		aE = T
		S = S + 4
		goto ab
	}
	z = aG
	goto g
}
func Fn4130(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, c, S, T, U, g, V, s, W, t, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, h, ai, aj, ak, al, i, j, am, an, k int32
	var u, ao, ap, aq, ar, as, at, v, au, av, aw, w, ax, ay, az, x int32
	var y, aA, l, aB, n, aC, aD, d, z, A, aE, aF, aG, aH, B, aI int32
	var C, aJ, aK, D, aL, f, aM, E, e, aN, aO, F, G, aP, o, aQ int32
	var H, aR, I, aS, aT, aU, aV, aW, aX, aY, aZ, J, p, a0, a1, a2 int32
	var a3, a4, a5, a6, K, a7, a8, q, a9, L, ba, N, bb, bc, bd, be int32
	var bf, r, bg, O, bh, P, bi, bj, bk int32
	_ = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn4127(m, l0+Q, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[33]))
	if T == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if V == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	t = W + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	if 4294967293 < uint32(c+-1) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
d:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bk
a:
	m.StepsLeft = b
	return 0
k:
	switch c + 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ah != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if ai != 62 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if aj != 1 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[43]))
	if ak != 1426 {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if al == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + an
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if u&65280 == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
f:
	m.StepsLeft = b - 1
	Fn3015(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bg == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	m.StepsLeft = b
	return l1 + 28
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 2
	goto b
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ae)+8)) = 3
	goto b
c:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as != 0 {
		goto o
	}
	v = 0
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = aw + 3
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ay == 1 {
		x = w
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+56))
	x = az + w
q:
	y = ax & 776
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = x << 4
	aB = *(*int32)(unsafe.Add(a, _consts[40]))
	n = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(l) <= uint32(aB-n) {
		goto r
	}
	m.StepsLeft = b - 1
	aC = Fn3574(m, l)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
	z = y | 1376256
s:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aE&16 == A {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = aF
u:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = B
	aI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aJ == C {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4837(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if D != 0 {
		e = D
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	f = Fn5415(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if E == 0 {
		e = f
		goto h
	}
	base.MemoryFill(m, f, int32(0), E)
	e = f
h:
	if e&1 == 0 {
		F = e
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, _consts[35]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+e)))
	F = aO
w:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int32)(unsafe.Add(a, _consts[42])) = d
	G = *(*int32)(unsafe.Add(a, _consts[43]))
	if G != 1426 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aQ == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
i:
	aU = *(*int32)(unsafe.Add(a, _consts[42]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.StepsLeft = b
	return aV | 1
o:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + at
	goto p
r:
	*(*int32)(unsafe.Add(a, _consts[39])) = n + l
	d = n
	z = y | 1114112
	goto s
t:
	m.StepsLeft = b - 1
	aG = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	B = aG
	goto u
x:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aW | 131072
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aY&4 == 0 {
		goto y
	}
	aZ = 312
	J = *(*int32)(unsafe.Add(a, _consts[38]))
	p = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, _consts[39])) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, _consts[40])) = a1
	*(*int32)(unsafe.Add(a, _consts[38])) = p
	m.StepsLeft = b - 1
	Fn5416(m, J)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
z:
	m.StepsLeft = b - 1
	Fn3015(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[33]))
	if a6 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+24)))
	if a7 == 149 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11253092
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if a9 == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ba + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
j:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bd&6 == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = 0
	goto d
y:
	*(*int32)(unsafe.Add(a, _consts[39])) = d
	goto z
}
func Fn4169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, c, x, d, f, Z, aa, q, ab, ac, y, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, r, am, z, an, ao, s, ap, aq, ar, as int32
	var A, at, au, av, aw, ax, ay, az, k, g, B, C, D, aA, E, aB int32
	var F, aC, h, aD, aE, aF, G, aG, aH, i, aI, H, I, J, aJ, t int32
	var K, aK, o, aL, aM, l, L, aN, aO, u, v, aP, N, aQ, aR, O int32
	var aS, aT, n, aU, aV, P, Q, aW, R, S, T, aX, aY, aZ, a0, U int32
	var p, a1, a2 int32
	var j, V, w, W float64
	var a3, a4 int64
	X = m.G0
	e = X - 48
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c = l3 + Y
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch x + -6 {
	case 0:
		goto m
	case 1:
		n = l0
		goto g
	case 2:
		goto n
	default:
	}
	if x != 0 {
		n = l0
		goto g
	}
	m.StepsLeft = b - 1
	Fn3620(m, l3)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	n = 11252440
g:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aU != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3619(m, l3)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
o:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if P != 10 {
		R = n
		S = P
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aW
p:
	T = S & 255
	switch T {
	case 0:
		U = 8464064
		goto h
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	a0 = Fn3416(m, T)
	a = m.M
	b = m.StepsLeft
	p = a0
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8430870, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn3618(m, f, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aE != 0 {
		G = l1
		goto t
	}
	m.StepsLeft = b - 1
	Fn3619(m, l3)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	G = 11252440
t:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	m.StepsLeft = b - 1
	i = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, G, 0, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if i == 0 {
		goto u
	}
	if c == i {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if H&65280 == 0 {
		o = i
		goto j
	}
	if H&255 != 10 {
		t = i
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = I + 8
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if aJ == 0 {
		o = J
		goto j
	}
	t = J
w:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aK + 1
	o = t
j:
	a3 = *(*int64)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(c))) = a3
c:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	O = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
m:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch Z {
	case 0:
		goto y
	case 1, 2, 3, 5:
		goto z
	case 4:
		goto A
	case 6:
		goto B
	default:
	case 10:
		goto C
	}
	m.StepsLeft = b - 1
	Fn3618(m, f, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = 0
	if g < C {
		goto D
	}
	D = g + 1
E:
	if uint32(D) <= uint32(B) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8512959, e+16)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = 11253836
G:
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = k
	g = k
	goto k
A:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	k = az
	goto d
H:
	m.StepsLeft = b - 1
	ax = Fn5109(m, f, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	k = ax
	goto d
C:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	f = av + 8
	goto x
f:
	if s&64 != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
I:
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8505325, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ar&64 != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	A = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
z:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = ao
	goto f
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&64 != 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
J:
	m.StepsLeft = b - 1
	Fn3619(m, l3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&64 != 0 {
		s = r
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	z = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		s = r
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
B:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+43)) = uint8(aa)
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < ab {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	y = 0
	m.StepsLeft = b - 1
	ad = Fn5102(m, q+16, ac, e+44, y, 1, y, e+43)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 4 {
		goto i
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if af != 1 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8565367, e+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
K:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g = ai
	goto k
a:
	m.StepsLeft = b
	return
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if au != 5 {
		goto H
	}
	j = *(*float64)(unsafe.Add(a, uint32(f)))
	if !(base.I64_reinterpret_f64(j)&9223372036854775807 <= 9218868437227405311) {
		k = 0
		goto d
	}
	if base.F64_gt(j, float64(2.147483647e+09)) != 0 {
		goto L
	}
	if base.F64_lt(j, float64(-2.147483648e+09)) == 0 {
		goto M
	}
L:
	V = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), V)), j)
	if base.F64_lt(w, float64(0)) != 0 {
		goto N
	}
	W = w
O:
	k = base.I32_trunc_sat_f64_u(W)
	goto d
M:
	k = base.I32_trunc_sat_f64_s(j)
	goto d
N:
	W = base.F64_add(base.F64_ceil(w), V)
	goto O
F:
	if -1 < g {
		E = g
		goto P
	}
	E = B + g
P:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d+E+16))))
	F = 11253904 + aB<<2
	goto G
D:
	D = C - g
	goto E
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto c
v:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aM != 10 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L != 1 {
		goto Q
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(c))) = a4
	m.StepsLeft = b - 1
	Fn5410(m, l)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(l))) = L + -1
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	N = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if N&65280 == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ + 1
	goto c
h:
	p = U
	goto e
r:
	U = 8477836
	goto h
q:
	p = 8481809
	goto e
s:
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	p = aZ + 16
	goto e
}
func Fn4184(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, l, P, Q, R, S, T, U, V, aJ, aK, aL, aM, W, e, aN int32
	var aO, aP, j, aQ, g, X, aR, h, aS, Y, aT, Z, aU, aV, aa, v int32
	var aW, w, aX, aY, d, ab, x, aZ, y, a0, a1, ac, ad, ae, z, af int32
	var ag, a2, n, a3, f, ah, a4, a5, o, p, a6, a7, A, a8, ai, B int32
	var C, D, aj, ak, al, am, an, E, a9, F, G, ba, ao, ap, H, aq int32
	var q, r, bb, ar, bc, bd, as, I, at, J, s, be, bf, au, av, bg int32
	var i, aw, ax, ay, bh, K, az, bi, t, bj, aA, bk, bl, bm, bn, bo int32
	var bp, c, bq, br, aB, aC, aD, bs, L, aE, bt, u, bu, aF, bv, bw int32
	var k, aG, bx, by, N, O, bz, aH, bA, bB int32
	var bC, bD, bE int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aI
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch P + -8 {
	case 0:
		W = l
		goto g
	default:
		U = l
		V = P
	case 2:
		goto n
	}
o:
	if V != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
p:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3414(m, U, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
b:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bB + 28
g:
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = aO + aP&-2
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN != aQ {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 16 <= g {
		au = g
		goto h
	}
	if g < 1 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g&2 != 0 {
		goto r
	}
	if g&8 == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(X)+36))
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + Y
	aT = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Z = aT + 3
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aU == Y {
		aa = Z
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+56))
	aa = aV + Z
s:
	v = aa << 4
	aW = *(*int32)(unsafe.Add(a, _consts[40]))
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(v) <= uint32(aW-w) {
		goto t
	}
	m.StepsLeft = b - 1
	aX = Fn3574(m, v)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = aX
	ab = 2360072
u:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + aZ
	y = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if y&1 == x {
		ac = y
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[35]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+y)))
	ac = a1
v:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ac
	*(*int32)(unsafe.Add(a, _consts[42])) = d
	ad = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if ad == 0 {
		goto w
	}
	ae = ad
	z = d + 56
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	af = ae + -1
	if af != 0 {
		ae = af
		z = z + 16
		goto x
	}
w:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	m.StepsLeft = b
	return ag | 1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	R = 8
	S = Q + R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if T == R {
		W = S
		goto g
	}
	U = S
	V = T
	goto o
a:
	m.StepsLeft = b
	return 0
c:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	m.StepsLeft = b - 1
	c = m.T0[bp].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, bm, 0, j, l0+bn)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+br {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB&65280 == 0 {
		u = c
		goto i
	}
	if aB&255 != 10 {
		L = c
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = aC + 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+17)))
	if bs == 0 {
		u = aD
		goto i
	}
	L = aD
z:
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	bt = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt + 1
	u = L
i:
	bD = *(*int64)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = l0 + bu
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(aF))) = bD
	goto b
d:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aw&65280 == 0 {
		t = i
		goto j
	}
	if aw&255 != 10 {
		K = i
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = ax + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+17)))
	if bh == 0 {
		t = ay
		goto j
	}
	K = ay
A:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bi + 1
	t = K
j:
	bC = *(*int64)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = l0 + bj
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(aA))) = bC
	m.StepsLeft = b
	return l1 + 28
h:
	av = e + au
	bg = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bg == 0 {
		goto c
	}
	i = av
	goto d
q:
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	if g == -1 {
		F = n
		goto B
	}
	ah = -2 - g
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(a4*24) <= uint32(ah) {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = a5 + ah
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == f {
		i = o
		goto d
	}
	if p == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a6 != a7 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != a8 {
		goto e
	}
	ai = 16
	B = 0
	if A == B {
		E = B
		goto k
	}
	C = p + ai
	D = f + ai
	aj = A
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ak != al {
		goto D
	}
	am = 1
	an = aj + -1
	if an != 0 {
		C = C + am
		D = D + am
		aj = an
		goto C
	}
	E = B
k:
	if E == 0 {
		i = o
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	F = a9
B:
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(G+(ba|ao)<<2)))
	if ap == -1 {
		goto l
	}
	H = G + ap
	aq = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aq == f {
		J = H
		goto m
	}
	q = H
	r = aq
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bb != ao {
		goto f
	}
	if r == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ar != bc {
		goto f
	}
	m.StepsLeft = b - 1
	bd = Fn7207(m, r+16, f+16, ar)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		J = q
		goto m
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if as == -1 {
		goto l
	}
	I = G + as
	at = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if at != f {
		q = I
		r = at
		goto E
	}
	J = I
m:
	s = J
F:
	if s == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bf - s + -2
	i = s
	goto d
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	au = a2
	goto h
t:
	*(*int32)(unsafe.Add(a, _consts[39])) = w + v
	d = w
	ab = 2097928
	goto u
D:
	E = ak - al
	goto k
l:
	s = 0
	goto F
y:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bw != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if aG != 1 {
		goto G
	}
	bE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(c))) = bE
	m.StepsLeft = b - 1
	Fn5410(m, k)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + -1
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if aH&65280 == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bA + 1
	goto b
}
func Fn4191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, e, ad, c, Q, l, A, B, ae, af, ag, ah, ai, h, C, aj int32
	var ak, al, am, f, an, ao, ap, aq, R, D, ar, as, d, at, au, av int32
	var aw, E, F, ax, G, ay, az, u, H, aA, aB, S, aC, v, aD, aE int32
	var aF, r, aG, T, aH, n, aI, aJ, aK, aL, aM, U, aN, aO, aP, aQ int32
	var i, s, aR, aS, aT, aU, aV, o, j, V, aW, aX, p, aY, aZ, g int32
	var I, J, a0, w, W, x, a1, K, L, X, y, q, a2, Y, Z, a3 int32
	var aa, k, a4, a5, a6, a7, a8, t, a9, ba, bb, N, z, bc, bd, be int32
	var ab, bf, bg, bh, O, P int32
	var bi int64
	_ = ak
	ac = m.G0
	e = ac - 48
	m.G0 = e
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + ad
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch Q + -7 {
	case 0:
		i = l0
		goto i
	default:
		h = l0
		C = Q
	case 3:
		goto s
	}
t:
	switch C + -6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if 2 < uint32(C) {
		goto w
	}
	m.StepsLeft = b - 1
	n = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	if aJ != 2 {
		o = h
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aK + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	U = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		o = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, n)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if l1 == 0 {
		goto j
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aO != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	V = Fn5240(m, j, 11252440)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if V != 0 {
		P = V
		goto f
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aR) < 2 {
		o = i
		goto c
	}
	m.StepsLeft = b - 1
	aS = Fn5221(m, s)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aU&64 != 0 {
		o = i
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + -1
	o = i
	goto c
s:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = l + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if B == 7 {
		i = A
		goto i
	}
	if 2 < uint32(B) {
		h = A
		C = B
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ae == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	af = Fn3623(m, l)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto b
	}
y:
	m.StepsLeft = b - 1
	ah = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = 775
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah
		o = A
		goto c
	}
a:
	m.StepsLeft = b
	return
v:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
	if l1 == 0 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ao != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 11252440
l:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	m.StepsLeft = b - 1
	d = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, D, 1, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if d != 11252440 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8409965, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	T = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
u:
	if l1 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3850(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
A:
	m.StepsLeft = b - 1
	ak = Fn4783(m, l1, 1, l4)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3600(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto B
k:
	if l2 != 1 {
		D = l1
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aq == 1 {
		goto C
	}
	R = 0
D:
	D = l1 + R
	goto l
C:
	R = 16
	goto D
z:
	if d == 0 {
		goto m
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E == 10 {
		goto E
	}
	if E == 0 {
		goto m
	}
	if c == d {
		u = d
		H = E
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if G&65280 == 0 {
		u = c
		H = G
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ay + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	u = c
	H = az
n:
	if H&255 == 8 {
		r = u
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	S = 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB + S
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8409965, e+S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	r = u
h:
	if c == r {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto g
E:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if aD != 1 {
		r = d
		goto h
	}
	bi = *(*int64)(unsafe.Add(a, uint32(v)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(d))) = bi
	m.StepsLeft = b - 1
	Fn5410(m, v)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	r = d
	goto h
w:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto b
x:
	p = l1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch aY + -4 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	m.StepsLeft = b - 1
	a6 = Fn3622(m, j, p, e+32, l4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	switch a6 + -4 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
o:
	if O != 0 {
		P = O
		goto f
	}
	goto L
p:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bc&4 == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(bd) <= uint32(z) {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ab = be + z<<4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if bf != 0 {
		P = ab
		goto f
	}
q:
	m.StepsLeft = b - 1
	bg = Fn5243(m, j, z)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	O = bg
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = N
	z = N
	goto p
J:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = bb
	goto r
e:
	m.StepsLeft = b - 1
	a9 = Fn5230(m, j, t)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	O = a9
	goto o
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	p = a5 + 8
	goto F
H:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < I {
		t = g
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 47 < I {
		goto M
	}
	if I != 45 {
		t = g
		goto e
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((a0+-58)&255) < 246 {
		t = g
		goto e
	}
M:
	w = g + 16
	W = e + 44
	x = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	K = base.B2i32(a1 == 45)
	L = int32(*(*int8)(unsafe.Add(a, uint32(w+K))))
	if uint32(J) < 2 {
		goto N
	}
	if L == 48 {
		k = x
		goto d
	}
N:
	X = J - K
	if 10 < X {
		k = x
		goto d
	}
	if L < 51 {
		goto O
	}
	if X == 10 {
		k = x
		goto d
	}
O:
	y = K + 1
	q = L + -48
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	if J != y {
		goto Q
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a2 != 45 {
		goto R
	}
	Y = 0
	if q+-1 < Y {
		k = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0 - q
S:
	k = 1
d:
	if k == 0 {
		t = g
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = a4
	goto p
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	N = aZ
	goto r
Q:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w+y))))
	aa = (a3 + -48) & 255
	if 9 < uint32(aa) {
		k = x
		goto d
	}
	y = y + 1
	q = q*10 + aa
	goto P
R:
	Z = 0
	if q < Z {
		k = Z
		goto d
	}
	goto S
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	t = a8
	goto e
}
func Fn4294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, d, au, c, U, V, W, B, C, n, av, aw, ax, ay, g, az int32
	var aA, aB, aC, X, D, aD, aE, e, aF, aG, aH, aI, E, F, aJ, G int32
	var aK, aL, s, H, aM, aN, Y, aO, t, aP, aQ, aR, o, aS, Z, aT int32
	var aU, aV, aa, aW, aX, aY, ab, aZ, p, q, a0, a1, a2, a3, a4, h int32
	var ac, a5, a6, k, a7, a8, i, I, J, a9, u, ad, v, ba, K, L int32
	var ae, w, l, bb, af, ag, bc, ah, j, bd, be, bf, bg, bh, f, ai int32
	var bi, bj, N, O, bk, aj, P, ak, x, y, bl, al, bm, bn, am, Q int32
	var an, R, S, ao, z, bo, bp, bq, ap, br, aq, bs, ar, as, A, bt int32
	var bu, T, r int32
	var bv int64
	_, _ = aw, bi
	at = m.G0
	d = at - 48
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + au
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch U + -7 {
	case 0:
		p = l0
		goto k
	default:
		C = l0
		n = U
	case 3:
		goto u
	}
v:
	switch n + -6 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
	if 2 < uint32(n) {
		goto y
	}
	if n != 0 {
		aa = n
		goto z
	}
	m.StepsLeft = b - 1
	Fn3620(m, l4)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	aa = aV
z:
	if aa&255 != 2 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	if l1 == 0 {
		goto m
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aX != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
k:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(a0) < 2 {
		goto n
	}
	m.StepsLeft = b - 1
	a1 = Fn5221(m, q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a3&64 != 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a4 + -1
n:
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	if l1 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ac = Fn5240(m, h, 11252440)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ac != 0 {
		r = ac
		goto d
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
y:
	ab = 0
	m.StepsLeft = b - 1
	Fn5351(m, ab, 8489875, ab)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = V + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if B == 7 {
		p = W
		goto k
	}
	if uint32(B) < 3 {
		goto l
	}
	C = W
	n = B
	goto v
x:
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
	if l1 == 0 {
		goto o
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aA != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	D = 11252440
p:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	m.StepsLeft = b - 1
	e = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, D, 5, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if e != 11252440 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8409965, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
f:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, g)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
w:
	if l1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3850(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
C:
	m.StepsLeft = b - 1
	aw = Fn4783(m, l1, 5, l4)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3600(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
o:
	if l2 != 1 {
		D = l1
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aC == 1 {
		goto E
	}
	X = 0
F:
	D = l1 + X
	goto p
E:
	X = 16
	goto F
B:
	if e == 0 {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if E == 10 {
		goto G
	}
	if E == 0 {
		goto q
	}
	if c == e {
		s = e
		H = E
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if G&65280 == 0 {
		s = c
		H = G
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aK + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	s = c
	H = aL
r:
	if H&255 == 8 {
		o = s
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aN + Y
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8409965, d+Y)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	o = s
g:
	if c == o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto f
G:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if aP != 1 {
		o = e
		goto g
	}
	bv = *(*int64)(unsafe.Add(a, uint32(t)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(e))) = bv
	m.StepsLeft = b - 1
	Fn5410(m, t)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	o = e
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	goto b
A:
	k = l1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch a7 + -4 {
	case 0:
		goto I
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	m.StepsLeft = b - 1
	be = Fn3621(m, h, k, d+32, l4)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	switch be + -4 {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
h:
	r = 11252440
	goto d
i:
	z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bo&4 == 0 {
		goto N
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bp) <= uint32(z) {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ap = bq + z<<4
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if br == 0 {
		goto h
	}
	r = ap
	goto d
e:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai != 0 {
		N = ai
		goto O
	}
	m.StepsLeft = b - 1
	bi = Fn5285(m, f)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = bj
O:
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(O+(bk|N)<<2)))
	if aj == -1 {
		goto s
	}
	P = O + aj
	ak = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ak == f {
		R = P
		goto t
	}
	x = P
	y = ak
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bl != N {
		goto j
	}
	if y == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if al != bm {
		goto j
	}
	m.StepsLeft = b - 1
	bn = Fn7207(m, y+16, f+16, al)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		R = x
		goto t
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if am == -1 {
		goto s
	}
	Q = O + am
	an = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if an != f {
		x = Q
		y = an
		goto P
	}
	R = Q
t:
	S = R
Q:
	if S != 0 {
		goto R
	}
	ao = 11252440
S:
	r = ao
	goto d
K:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	k = bd + 8
	goto H
J:
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < I {
		f = i
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 47 < I {
		goto T
	}
	if I != 45 {
		f = i
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((a9+-58)&255) < 246 {
		f = i
		goto e
	}
T:
	u = i + 16
	ad = d + 44
	v = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = base.B2i32(ba == 45)
	L = int32(*(*int8)(unsafe.Add(a, uint32(u+K))))
	if uint32(J) < 2 {
		goto U
	}
	if L == 48 {
		j = v
		goto c
	}
U:
	ae = J - K
	if 10 < ae {
		j = v
		goto c
	}
	if L < 51 {
		goto V
	}
	if ae == 10 {
		j = v
		goto c
	}
V:
	w = K + 1
	l = L + -48
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = l
	if J != w {
		goto X
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bb != 45 {
		goto Y
	}
	af = 0
	if l+-1 < af {
		j = af
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0 - l
Z:
	j = 1
c:
	if j != 0 {
		goto i
	}
	f = i
	goto e
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a8
	goto i
X:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u+w))))
	ah = (bc + -48) & 255
	if 9 < uint32(ah) {
		j = v
		goto c
	}
	w = w + 1
	l = l*10 + ah
	goto W
Y:
	ag = 0
	if l < ag {
		j = ag
		goto c
	}
	goto Z
L:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bh
	goto i
M:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = bg
	goto e
s:
	S = 0
	goto Q
R:
	ao = S
	goto S
N:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = aq + (bs|z)<<2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != -1 {
		goto ab
	}
	T = 0
ac:
	if T != 0 {
		r = T
		goto d
	}
	goto h
ab:
	A = aq + as
	bt = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bt != z {
		goto ad
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if bu == 0 {
		T = A
		goto ac
	}
ad:
	ar = A + 12
	goto aa
}
func Fn4545(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, h, f, W, X, d, Y, Z, aa, u, ab, v, ac, j, ad, w int32
	var ae, x, af, ag, c, i, y, ah, ai, aj, k, ak, z, al, A, am int32
	var an, ao, B, ap, aq, ar, as, at, au, C, av, g, D, E, F, l int32
	var aw, ax, ay, n, G, az, aA, aB, aC, aD, o, aE, aF, p, H, aG int32
	var e, aH, aI, q, aJ, I, aK, J, aL, aM, K, aN, aO, aP, aQ, L int32
	var aR, N, aS, aT, aU, O, aV, aW, aX, aY, aZ, a0, P, a1, a2, r int32
	var a3, Q, a4, R, a5, a6, a7, a8, a9, ba, bb, S, bc, bd, s, be int32
	var T, bf, U, bg, bh, bi, bj, bk, t int32
	var bl int64
	V = m.G0
	h = V - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if W&2 != 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + X
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch Y + -7 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 3:
		goto q
	}
r:
	P = 0
	m.StepsLeft = b - 1
	Fn5351(m, P, 8423900, P)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if a3 == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
e:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a7&6 == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a8)+8)) = 0
b:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = bk
f:
	m.G0 = h + 16
	m.StepsLeft = b
	return t
m:
	S = 0
	m.StepsLeft = b - 1
	Fn5351(m, S, 8438557, S)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if be == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
g:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bi&6 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bj)+8)) = 0
	goto b
c:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ba == 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bb)+8)) = 1
s:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = 1
	goto f
t:
	m.StepsLeft = b - 1
	Fn3241(m, f, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto c
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	d = a0 + 8
	goto n
p:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(i)+252))
	if y == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, _consts[47]))
	if i != ah {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ak == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	A = al + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ao != 0 {
		goto v
	}
	B = 0
	m.StepsLeft = b - 1
	Fn5351(m, B, 8477891, B)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar&6 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	goto b
o:
	bl = *(*int64)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = bl
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aa == 0 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
w:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = v
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ad == v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	e = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, i, d, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aJ == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
i:
	K = *(*int32)(unsafe.Add(a, _consts[33]))
	if e == 0 {
		goto x
	}
	if K == 0 {
		goto y
	}
x:
	if K != 0 {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8438233, h)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
z:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP&6 == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 0
	goto b
v:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if at != 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if au == 0 {
		n = c
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if C != 0 {
		l = C
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+128))
	g = av
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if D != 0 {
		g = D
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if E == 0 {
		goto D
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(E)+140)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = F
D:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	l = g
B:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if aw != 0 {
		n = l
		goto j
	}
	m.StepsLeft = b - 1
	ax = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = ax
j:
	if n != f {
		goto t
	}
	G = 0
	m.StepsLeft = b - 1
	Fn5351(m, G, 8449952, G)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB&6 == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aC)+8)) = 0
	goto b
A:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + aF
	H = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if H&65280 == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG + 1
k:
	t = l1 + 28
	goto f
y:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = L
	aR = *(*int32)(unsafe.Add(a, uint32(e)+64))
	N = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if N == L {
		goto l
	}
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[33]))
	if aT == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	O = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
d:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aY&6 == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 776
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = e
	goto c
E:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aW&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4936(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, g, ao, ap, L, N, y, k, z, n, A, h, aq, O, ar, as int32
	var at, B, au, P, av, aw, ax, ay, Q, az, aA, aB, o, R, aC, aD int32
	var p, aE, C, q, c, aF, aG, D, aH, aI, S, E, d, aJ, aK, r int32
	var T, aL, U, aM, aN, aO, aP, aQ, V, aR, W, X, aS, Y, Z, aa int32
	var aT, aU, aV, aW, ab, s, aX, aY, ac, aZ, i, a0, ad, l, F, G int32
	var a1, t, ae, u, a2, H, I, af, v, j, a3, ag, ah, a4, ai, f int32
	var a5, a6, a7, a8, a9, w, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, aj, bo, ak, bp, bq, br, bs, bt, bu, bv, x int32
	var e, al, J, am, bw, K float64
	_, _, _, _, _, _, _ = aM, a6, a8, bb, be, bh, bu
	an = m.G0
	g = an - 16
	m.G0 = g
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if ao != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5342(m, 64, 8454988, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
n:
	L = l1 + 12
	N = 0
	y = L
	k = 1
	z = N
	n = N
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(A) <= uint32(z) {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	if h != 0 {
		goto q
	}
	if n == 0 {
		goto r
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if aq&65534 == 64 {
		goto s
	}
	O = 4
t:
	ar = *(*int32)(unsafe.Add(a, uint32(n+O)))
	*(*int32)(unsafe.Add(a, _consts[48])) = ar
r:
	m.StepsLeft = b - 1
	Fn5342(m, 64, 8411390, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
q:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	B = h + 8
	m.StepsLeft = b - 1
	Fn4931(m, B)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 258 {
		goto u
	}
	P = h + 12
	m.StepsLeft = b - 1
	Fn4931(m, P)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if aw != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if ay != 64 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		o = k
		goto f
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if az == 64 {
		o = k
		goto f
	}
j:
	o = 0
f:
	y = y + 4
	k = o
	z = z + 1
	n = h
	goto o
a:
	m.StepsLeft = b
	return 0
p:
	R = 0
	if k&1 == R {
		x = R
		goto g
	}
	if A != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	x = 1
g:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
s:
	O = 20
	goto t
u:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	o = base.B2i32(aB == 64) & k
	goto f
v:
	m.StepsLeft = b - 1
	aC = Fn5201(m, A)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	p = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aE) <= uint32(p) {
		x = 1
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(L+p<<2)))
	q = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = q + 8
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aF != 258 {
		goto x
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if aG != 7 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(D)+16))
	S = 0
	E = aH
	d = aI
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aJ&4 == 0 {
		goto A
	}
	r = S
	T = d + 16
B:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aL == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aM = Fn5226(m, U, r, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
D:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aQ == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aR + 1
k:
	S = r
	E = E + -1
	d = T
	goto z
b:
	p = p + 1
	goto w
E:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	bu = Fn5242(m, bs, bt, c)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	x = 0
	goto g
x:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if aY == 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aZ + 1
F:
	i = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if i == 0 {
		goto G
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch a0 + -1 {
	case 0:
		goto h
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto E
	case 4:
		goto J
	case 5:
		goto K
	default:
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483479, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W != 10 {
		Y = c
		Z = W
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	Y = X + 8
	Z = aS
L:
	aa = Z & 255
	switch aa {
	case 0:
		ab = 8464064
		goto l
	default:
	case 2:
		goto M
	case 3:
		goto N
	case 8:
		goto O
	}
	m.StepsLeft = b - 1
	aW = Fn3416(m, aa)
	a = m.M
	b = m.StepsLeft
	s = aW
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8458858, g)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = aK
	T = d + 24
	goto B
C:
	m.StepsLeft = b - 1
	aO = Fn5240(m, U, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto d
	}
	goto D
l:
	s = ab
	goto i
N:
	ab = 8477836
	goto l
M:
	s = 8481809
	goto i
O:
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	s = aV + 16
	goto i
h:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if bn == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bo + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bl = Fn5240(m, bk, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto b
	}
	goto h
I:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bh = Fn5242(m, bg, 1, c)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
H:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	be = Fn5242(m, bd, 0, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
J:
	e = *(*float64)(unsafe.Add(a, uint32(i)+8))
	if base.I64_reinterpret_f64(e)&9223372036854775807 <= 9218868437227405311 {
		goto P
	}
	w = 0
	K = e
m:
	if base.F64_ne(K, base.F64_convert_i32_s(w)) != 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bb = Fn5242(m, ba, w, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < F {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 47 < F {
		goto Q
	}
	if F != 45 {
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((a1+-58)&255) < 246 {
		goto e
	}
Q:
	t = l + 16
	ae = g + 12
	u = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	H = base.B2i32(a2 == 45)
	I = int32(*(*int8)(unsafe.Add(a, uint32(t+H))))
	if uint32(G) < 2 {
		goto R
	}
	if I == 48 {
		f = u
		goto c
	}
R:
	af = G - H
	if 10 < af {
		f = u
		goto c
	}
	if I < 51 {
		goto S
	}
	if af == 10 {
		f = u
		goto c
	}
S:
	v = H + 1
	j = I + -48
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = j
	if G != v {
		goto U
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a3 != 45 {
		goto V
	}
	ag = 0
	if j+-1 < ag {
		f = ag
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0 - j
W:
	f = 1
c:
	if f == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	a6 = Fn5242(m, ad, a5, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	a8 = Fn5226(m, ad, l, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
U:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(t+v))))
	ai = (a4 + -48) & 255
	if 9 < uint32(ai) {
		f = u
		goto c
	}
	v = v + 1
	j = j*10 + ai
	goto T
V:
	ah = 0
	if j < ah {
		f = ah
		goto c
	}
	goto W
P:
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto X
	}
	if base.F64_lt(e, float64(-2.147483648e+09)) == 0 {
		goto Y
	}
X:
	al = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), al)), e)
	if base.F64_lt(J, float64(0)) != 0 {
		goto Z
	}
	am = J
aa:
	bw = *(*float64)(unsafe.Add(a, uint32(i)+8))
	w = base.I32_trunc_sat_f64_u(am)
	K = bw
	goto m
Y:
	w = base.I32_trunc_sat_f64_s(e)
	K = e
	goto m
Z:
	am = base.F64_add(base.F64_ceil(J), al)
	goto aa
}
func Fn5157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, g, c, j, k, f, d, h, i, q, r, R, s, t, S, u int32
	var v, w, x, T, U, y, z, V, W, X, Y, A, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, l int32
	var n, as, B, at, C, au, av, aw, ax, D, ay, az, aA, aB, aC, E int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, F, aX, G, e int32
	var H, I, J, K, L, N, o, p, O, P float64
	_ = ar
	Q = m.G0
	g = Q - 48
	m.G0 = g
	c = l0
	j = l1
	k = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = f<<4 | h
	switch i + -17 {
	case 0, 1:
		goto c
	case 2, 7:
		goto g
	case 3, 4, 6:
		goto e
	case 5:
		goto j
	default:
	}
	switch i + -97 {
	case 0:
		goto k
	case 1, 2:
		goto e
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
	switch i + -68 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	switch i + -84 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if uint32(i+-33) < 2 {
		goto c
	}
	switch i + -49 {
	case 0:
		goto f
	case 1:
		goto e
	case 2:
		goto c
	default:
	}
	if i == 119 {
		goto u
	}
	if i != 129 {
		goto e
	}
f:
	e = 1
a:
	m.G0 = g + 48
	m.StepsLeft = b
	return e
c:
	e = 0
	goto a
v:
	if f == 7 {
		goto w
	}
	G = -1
x:
	e = G
	goto a
h:
	if 2 < uint32(f) {
		goto y
	}
	m.StepsLeft = b - 1
	aL = Fn5140(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	e = 0 - aL
	goto a
z:
	if h == 3 {
		goto c
	}
	if uint32(h) < 3 {
		goto f
	}
	if h == 5 {
		j = d
		k = 0
		goto d
	}
	m.StepsLeft = b - 1
	aJ = Fn5162(m, d, g+16)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	j = aJ
	k = 1
	goto d
A:
	if f == 3 {
		goto c
	}
	if f == 5 {
		j = d
		k = 0
		goto d
	}
	m.StepsLeft = b - 1
	aH = Fn5162(m, c, g+32)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	c = aH
	j = d
	k = 1
	goto d
g:
	e = -1
	goto a
B:
	if f == 8 {
		goto C
	}
	if h != 8 {
		goto D
	}
C:
	ar = base.B2i32(f == 8)
	if f == 8 {
		goto E
	}
	l = d
F:
	if f == 8 {
		goto G
	}
	n = c
H:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch as + -2 {
	case 0, 1:
		goto I
	default:
	case 6:
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	E = aC
K:
	aD = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+96))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	e = aF
	goto a
e:
	if f != 10 {
		goto L
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	c = ap + 8
	goto d
m:
	p = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(p, p) != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	an = Fn5161(m, p, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	e = 0 - an
	goto a
t:
	o = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(o, o) != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ak = Fn5161(m, o, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = ak
	goto a
l:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ah = Fn5160(m, af, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = 0 - ah
	goto a
q:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ad = Fn5160(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	e = ad
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	e = base.B2i32(aa != 0)
	goto a
j:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if Y != 0 {
		goto M
	}
	A = 0
N:
	e = A
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == z {
		goto c
	}
	m.StepsLeft = b - 1
	V = Fn5159(m, y, z)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	e = V
	goto a
u:
	m.StepsLeft = b - 1
	T = Fn5158(m, c, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	e = T
	goto a
s:
	L = *(*float64)(unsafe.Add(a, uint32(c)))
	N = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(L, N) != 0 {
		goto O
	}
	w = 1
P:
	if base.F64_eq(L, N) != 0 {
		goto Q
	}
	x = w
R:
	e = x
	goto a
p:
	J = *(*float64)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	K = base.F64_convert_i32_s(S)
	if base.F64_gt(J, K) != 0 {
		goto S
	}
	u = 1
T:
	if base.F64_eq(J, K) != 0 {
		goto U
	}
	v = u
V:
	e = v
	goto a
r:
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	I = base.F64_convert_i32_s(R)
	if base.F64_lt(H, I) != 0 {
		goto W
	}
	s = 1
X:
	if base.F64_eq(H, I) != 0 {
		goto Y
	}
	t = s
Z:
	e = t
	goto a
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = base.B2i32(r < q) - base.B2i32(q < r)
	goto a
W:
	s = -1
	goto X
Y:
	t = 0
	goto Z
S:
	u = -1
	goto T
U:
	v = 0
	goto V
O:
	w = -1
	goto P
Q:
	x = 0
	goto R
b:
	m.StepsLeft = b
	return 0
M:
	A = -1
	goto N
L:
	if h != 10 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	d = aq + 8
	goto i
D:
	if k&1 != 0 {
		goto v
	}
	if f != 5 {
		goto aa
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(O, O) != 0 {
		goto z
	}
aa:
	if h != 5 {
		goto h
	}
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(P, P) != 0 {
		goto h
	}
	if 3 <= uint32(f) {
		goto A
	}
	goto g
E:
	l = c
	goto F
I:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(C)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)+72))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, C, g, 18)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != -1 {
		goto ab
	}
	if l == c {
		goto ac
	}
	D = -1
ad:
	e = D
	goto a
J:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if B == at {
		goto c
	}
	E = B
	goto K
G:
	n = d
	goto H
ab:
	if l != c {
		goto ae
	}
	m.StepsLeft = b - 1
	ay = Fn5157(m, g, n)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	e = ay
	goto a
ac:
	D = 1
	goto ad
ae:
	m.StepsLeft = b - 1
	aA = Fn5157(m, n, g)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	e = aA
	goto a
y:
	if f != 3 {
		goto af
	}
	m.StepsLeft = b - 1
	aN = Fn5140(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	e = aN ^ 1
	goto a
af:
	if 2 < uint32(h) {
		goto ag
	}
	m.StepsLeft = b - 1
	aP = Fn5140(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	e = aP
	goto a
ag:
	if h != 3 {
		goto ah
	}
	m.StepsLeft = b - 1
	aR = Fn5140(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	e = aR + -1
	goto a
ah:
	m.StepsLeft = b - 1
	aT = Fn5162(m, c, g+32)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aV = Fn5162(m, d, g+16)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	F = 1
	aX = *(*int32)(unsafe.Add(a, _consts[33]))
	if aX == 0 {
		c = aT
		j = aV
		k = F
		goto d
	}
	e = F
	goto a
w:
	G = 1
	goto x
}
func Fn5406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, w, x, f, q, ar, as, l, i, g, h, j, at, r, J, s int32
	var k, n, K, t, L, au, N, o, av, O, P, Q, R, aw, u, S int32
	var y, ax, ay, az, aA, aB, aC, aD, T, aE, aF, aG, U, aH, V, aI int32
	var z, W, X, d, Y, Z, aa, aJ, ab, ac, aK, aL, aM, ad, aN, aO int32
	var aP, aQ, c, p, e, ae, aR, af, aS, aT, aU, aV, aW, ag, aX, aY int32
	var A, ah, ai, aj, v, B, C, ak, al, aZ, am, D, E, an, ao, F int32
	var G, H, ap, aq, a0, a1, a2, a3 int32
	_ = av
	I = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	w = 0
	x = I
	f = I
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(q) < uint32(l1) {
		u = x
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+352))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = f + 356
	i = ar
	g = 0
	h = 512
	j = -1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != -1 {
		goto l
	}
	if g != 480 {
		goto m
	}
	if 0 < j {
		goto e
	}
	u = x
c:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S != u {
		goto n
	}
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if y == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ax + -1
	ay = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ay
	d = y
q:
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aa = Z + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aa
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Z < aJ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = aa
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = d
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967807
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = 1073741825
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM + ad
	c = d
	p = 511
	e = Y
b:
	if 7 < uint32(l1) {
		A = p
		goto f
	}
	if uint32(w) < 3 {
		A = p
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aR != c {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aS != c {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = c
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aY
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A - l1
	ah = c + 352
	if l1 != 1 {
		goto u
	}
	G = int32(1) << (uint(e) % 32)
	H = int32(uint32(e) >> 5)
g:
	ap = 2
	aq = ah + H<<(uint(ap)%32)
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a0 | G
	*(*int32)(unsafe.Add(a, uint32(c+e<<(uint(ap)%32))+416)) = l1 | 1073741824
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e != a1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + l1
v:
	m.StepsLeft = b
	return c + e<<12
e:
	c = f
	p = q
	e = j
	goto b
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn5374(m, l0, 8559372, aP, l1<<12)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	Fn5374(m, l0, 8559299, aN, l1<<12)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	u = aw
	goto c
l:
	r = base.I32_ctz(i ^ -1)
	J = r + g
	s = l
	k = 0
	n = (i + 1) & i
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto z
	}
	K = g + k
	if uint32(as) <= uint32(K+32) {
		goto A
	}
	if K+-480 != 0 {
		goto B
	}
A:
	t = r + g
	L = 512 - t
	if uint32(L) < uint32(l1) {
		goto i
	}
	if uint32(h) <= uint32(L) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t + l1
	c = f
	p = q
	e = t
	goto b
m:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	l = l + 4
	i = at
	g = g + 32
	goto d
z:
	N = base.I32_ctz(n)
	o = N - r + k
	if uint32(o) < uint32(l1) {
		Q = h
		R = j
		goto C
	}
	if N-(l1+r)+k == 0 {
		c = f
		p = q
		e = J
		goto b
	}
	av = base.B2i32(uint32(o) < uint32(h))
	if uint32(o) < uint32(h) {
		goto D
	}
	O = h
E:
	if uint32(o) < uint32(h) {
		goto F
	}
	P = j
G:
	Q = O
	R = P
C:
	l = s
	i = n + -1 | n
	g = g + k
	h = Q
	j = R
	goto d
B:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	s = s + 4
	k = k + 32
	n = au
	goto y
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	if j <= 0 {
		goto x
	}
	goto e
D:
	O = o
	goto E
F:
	P = J
	goto G
n:
	w = w + 1
	x = u
	f = S
	goto k
j:
	m.StepsLeft = b - 1
	T = Fn5407(m, l0, 2097152)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if T != 0 {
		V = T
		goto H
	}
	m.StepsLeft = b - 1
	aF = Fn5369(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	U = Fn5407(m, l0, 2097152)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if U == 0 {
		goto h
	}
	V = U
H:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	z = aI + 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = z
	W = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(z) < uint32(W) {
		goto I
	}
	X = z
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = X
	d = V
	goto q
K:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aD == 0 {
		goto w
	}
	goto j
p:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if 2097151 < uint32(az-aA) {
		goto j
	}
	m.StepsLeft = b - 1
	aB = Fn5369(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto o
	}
	goto K
a:
	m.StepsLeft = b
	return 0
I:
	X = W
	goto J
t:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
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
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ai = e & 31
	aj = 5
	v = int32(uint32(e) >> (uint(aj) % 32))
	B = l1 + e + -1
	C = int32(uint32(B) >> (uint(aj) % 32))
	if v == C {
		goto L
	}
	ak = v << 2
	al = ah + ak
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	am = -1
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(aZ) | int64(am<<(uint(ai)%32)))
	D = v ^ am + C
	E = ak + c + 356
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto N
	}
	an = -1
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	D = D + an
	E = E + 4
	goto M
L:
	F = -1
	G = int32(uint32(F)>>(uint(B^F)%32)) & (F << (uint(ai) % 32))
	H = v
	goto g
N:
	ao = -1
	G = int32(uint32(ao) >> (uint(B^ao) % 32))
	H = C
	goto g
}
func Fn5505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var y, z, l, A, c, s, B, U, d, V, q, W, X, C, Y, Z int32
	var u, D, aa, E, ab, F, ac, h, ad, ae, G, H, v, I, J, af int32
	var e, t, w, g, ag, r, ah, ai, K, aj, L, ak, x, N, al, O int32
	var am, P, Q, an, i, ao, ap, aq, ar, n, as, at, au, f, R, av int32
	var o, S, p, aw, T, j, k int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y + 1
	if l3 != 125 {
		c = z
		goto e
	}
	l = z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(l) {
		c = l
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if A == 32 {
		goto k
	}
	if A != 9 {
		c = l
		goto e
	}
k:
	l = l + 1
	goto j
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(c) < uint32(l1) {
		goto l
	}
	if s&255 != 42 {
		goto m
	}
	B = 160
n:
	*(*int32)(unsafe.Add(a, uint32(l7))) = B
	j = c
	k = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return k
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	U = *(*int32)(unsafe.Add(a, uint32(l8)+28))
	*(*int32)(unsafe.Add(a, uint32(l4))) = c - U
	if l2 == 0 {
		goto g
	}
	if s&255 == 42 {
		goto g
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) < 192 {
		h = d
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	q = V & 63
	if d&32 != 0 {
		goto o
	}
	h = d<<6&1984 | q
b:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&33554430)+uint32(_consts[49]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+ad<<8+h&127<<1))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ae*12)+uint32(_consts[50]))))
	if G == 13 {
		goto p
	}
	H = G
	v = c
	I = h
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = H & 255
	if J == 13 {
		goto h
	}
	if I == 95 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[51])))
	if af != 1 {
		f = v
		goto d
	}
h:
	e = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + 1
	if uint32(l1) <= uint32(t) {
		goto s
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if w < -64 {
		e = t
		goto r
	}
	g = w & 255
	if uint32(w) < 4294967232 {
		i = g
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	r = ag & 63
	if g&32 != 0 {
		goto t
	}
	i = g<<6&1984 | r
c:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&33554430)+uint32(_consts[49]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+ao<<8+i&127<<1))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap*12)+uint32(_consts[50]))))
	H = aq
	v = t
	I = i
	goto q
m:
	B = 162
	goto n
d:
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(f) <= uint32(R+128) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 148
	j = f
	k = 0
	goto a
s:
	f = e + 1
	goto d
g:
	if s&255 == 42 {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((ar+-48)&255) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
	goto a
o:
	if d&16 == 0 {
		W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		h = q<<6 | d<<12&61440 | W&63
		goto b
	}
	if d&8 == 0 {
		X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		C = 63
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		h = q<<12 | d<<18&1835008 | X&C<<6 | Y&C
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = 63
	D = Z & u
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	E = aa & u
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	F = ab & u
	if d&4 == 0 {
		h = q<<18 | d<<24&50331648 | F<<12 | E<<6 | D
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	h = q<<24 | d<<30&1073741824 | F<<18 | E<<12 | D<<6 | ac&63
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
	goto a
t:
	if g&16 == 0 {
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
		i = r<<6 | g<<12&61440 | ah&63
		goto c
	}
	if g&8 == 0 {
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
		K = 63
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
		i = r<<12 | g<<18&1835008 | ai&K<<6 | aj&K
		goto c
	}
	L = 4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	x = 63
	N = ak & x
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+L))))
	O = al & x
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	P = am & x
	if g&L == 0 {
		i = r<<18 | g<<24&50331648 | P<<12 | O<<6 | N
		goto c
	}
	Q = 6
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+Q))))
	i = r<<24 | g<<30&1073741824 | P<<18 | O<<12 | N<<(uint(Q)%32) | an&63
	goto c
i:
	n = c
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(n) {
		f = n
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(as+at))))
	if au&16 == 0 {
		f = n
		goto d
	}
	n = n + 1
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(l6))) = f - R
	if s&255 == 42 {
		j = f
		k = 1
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)))
	if f == av {
		*(*int32)(unsafe.Add(a, uint32(l7))) = 162
		j = f
		k = 0
		goto a
	}
	if l3 != 125 {
		p = f
		goto f
	}
	o = f
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(o) {
		p = o
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if S == 32 {
		goto x
	}
	if S != 9 {
		p = o
		goto f
	}
x:
	o = o + 1
	goto w
f:
	if uint32(l1) <= uint32(p) {
		goto y
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l3 == aw {
		goto z
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 142
	j = p
	k = 0
	goto a
z:
	T = 1
	j = p + T
	k = T
	goto a
}
func Fn5534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aj, L, p, ak, N, q, r, o, k, O, x, y, s, al, P, am int32
	var an, ao, ap, z, c, d, aq, A, e, ar, as, t, at, au, Q, av int32
	var aw, B, R, ax, S, ay, T, U, az, f, g, V, h, aA, aB, u int32
	var aC, aD, W, aE, aF, C, X, aG, Y, aH, Z, aa, aI, aJ, l, i int32
	var j, n, aK, aL, ab, aM, aN, D, ac, aO, E, F, v, aP, aQ, aR int32
	var G, aS, H, I, J, ad, ae, af, ag, ah, K, w, ai int32
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if uint32(aj) <= uint32(l0) {
		goto i
	}
	L = l2 + l0<<2
	p = *(*int32)(unsafe.Add(a, uint32(L)+88))
	if p != -1 {
		goto j
	}
i:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+129)))
	if ak&2 != 0 {
		ai = 0
		goto g
	}
c:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return 1
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ai
	m.StepsLeft = b
	return 0
j:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	q = N + p
	r = *(*int32)(unsafe.Add(a, uint32(L+92)))
	o = r - p
	k = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if l1 == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if O&655360 != 0 {
		goto l
	}
	x = q
	y = p - r
	s = k
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		w = k + o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(al) <= uint32(s) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P+am))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(P+ao))))
	if an != ap {
		goto c
	}
	z = 1
	x = x + z
	y = y + z
	s = s + z
	goto m
e:
	ai = w - k
	goto g
k:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+60)))
	if aO == 0 {
		goto n
	}
	E = q
	F = p - r
	v = k
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		w = k + o
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aP) <= uint32(v) {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aQ != aR {
		goto c
	}
	G = 1
	E = E + G
	F = F + G
	v = v + G
	goto o
l:
	c = q
	d = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(N+r) <= uint32(c) {
		w = d
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aq) <= uint32(d) {
		goto d
	}
	A = d + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O&524288 == 0 {
		goto p
	}
	if 192 <= uint32(e) {
		goto q
	}
	f = e
	g = A
b:
	V = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 192 <= uint32(h) {
		goto r
	}
	l = V
	i = f
	j = h
	n = g
a:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&33554430)+uint32(_consts[49]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aK<<8+j&127<<1))))
	ab = aL * 12
	if i == j {
		c = l
		d = n
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[52])))
	if i == aM+j {
		c = l
		d = n
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[53]))))
	D = 10188704 + aN<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(i) < uint32(ac) {
		goto c
	}
	if i == ac {
		c = l
		d = n
		goto f
	}
	D = D + 4
	goto s
p:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = c + 1
	i = e
	j = aJ
	n = A
	goto a
q:
	if e&32 == 0 {
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
		f = e<<6&1984 | ar&63
		g = d + 2
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	t = as & 63
	if e&16 == 0 {
		at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		f = t<<6 | e<<12&61440 | at&63
		g = d + 3
		goto b
	}
	if e&8 == 0 {
		au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		Q = 63
		av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
		f = t<<12 | e<<18&1835008 | au&Q<<6 | av&Q
		g = d + 4
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = 63
	R = aw & B
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	S = ax & B
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	T = ay & B
	if e&4 == 0 {
		f = t<<18 | e<<24&50331648 | T<<12 | S<<6 | R
		g = d + 5
		goto b
	}
	U = 6
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	f = t<<24 | e<<30&1073741824 | T<<18 | S<<12 | R<<(uint(U)%32) | az&63
	g = d + U
	goto b
r:
	if h&32 == 0 {
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		l = c + 2
		i = f
		j = h<<6&1984 | aA&63
		n = g
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	u = aB & 63
	if h&16 == 0 {
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		l = c + 3
		i = f
		j = u<<6 | h<<12&61440 | aC&63
		n = g
		goto a
	}
	if h&8 == 0 {
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		W = 63
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		l = c + 4
		i = f
		j = u<<12 | h<<18&1835008 | aD&W<<6 | aE&W
		n = g
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = 63
	X = aF & C
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Y = aG & C
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Z = aH & C
	if h&4 == 0 {
		l = c + 5
		i = f
		j = u<<18 | h<<24&50331648 | Z<<12 | Y<<6 | X
		n = g
		goto a
	}
	aa = 6
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	l = c + aa
	i = f
	j = u<<24 | h<<30&1073741824 | Z<<18 | Y<<12 | X<<(uint(aa)%32) | aI&63
	n = g
	goto a
n:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aS-k) < uint32(o) {
		goto d
	}
	H = 0
	if o == H {
		K = H
		goto h
	}
	I = q
	J = k
	ad = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ae != af {
		goto u
	}
	ag = 1
	ah = ad + -1
	if ah != 0 {
		I = I + ag
		J = J + ag
		ad = ah
		goto t
	}
	K = H
h:
	if K != 0 {
		goto c
	}
	w = k + o
	goto e
u:
	K = ae - af
	goto h
}
func Fn5545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aI, c, d, Q, R, S, o, y, z, aJ, aK, aL, aM, T, U, A int32
	var B, V, aN, aO, W, X, i, C, D, p, aP, Y, Z, e, j, aQ int32
	var aa, ab, aR, aS, aT, aU, q, aV, ac, E, ad, aW, aX, aY, aZ, ae int32
	var af, F, G, ag, a0, a1, a2, a3, ah, ai, r, H, a4, a5, a6, aj int32
	var ak, I, al, am, a7, an, ao, s, J, t, a8, ap, aq, f, k, a9 int32
	var ar, as, ba, bb, bc, bd, u, be, at, K, bf, bg, au, av, L, bh int32
	var bi, bj, v, bk, w, bl, aw, x, bm, N, g, ax, ay, az, aA, O int32
	var aB, aC, aD, P, aE, aF, bn, l, h, n, bo, aG, aH, bp, bq, br int32
	_, _, _, _, _, _ = aY, a0, a2, bf, bh, bq
	aI = m.G0
	c = aI - 16
	m.G0 = c
	d = l7 & 512
	Q = l7 & 256
	if l3 == 0 {
		goto i
	}
	if Q == 0 {
		goto j
	}
	R = 0
	if R < l5 {
		goto k
	}
	S = R
l:
	o = l2
	y = S
	z = l3
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(o)))
	aK = *(*int32)(unsafe.Add(b, uint32(o+4)))
	aL = *(*int32)(unsafe.Add(b, uint32(z)))
	m.StepsLeft = a - 1
	Fn5544(m, l0, l1, aJ, aK, aL, d)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	o = o + 8
	y = y + -1
	z = z + 4
	goto m
b:
	if l6 == 0 {
		goto o
	}
	if l6&3 == 0 {
		g = l6
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(l6))))
	if bj != 0 {
		goto p
	}
	h = l6 - l6
q:
	m.StepsLeft = a - 1
	n = Fn5415(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = h
	aG = 0
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = aG
	*(*int64)(unsafe.Add(b, uint32(n))) = 94489280513
	aH = n + 16
	if h == aG {
		goto r
	}
	base.MemoryCopy(m, aH, l6, h)
r:
	bp = 0
	*(*uint8)(unsafe.Add(b, uint32(aH+h))) = uint8(bp)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	bq = Fn5234(m, l0, 8528768, 4, c)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
o:
	m.G0 = c + 16
	m.StepsLeft = a
	return
i:
	if Q == 0 {
		goto s
	}
	ah = 0
	if ah < l5 {
		goto t
	}
	ai = ah
u:
	r = l2
	H = ai
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == 0 {
		goto w
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(r)))
	a5 = *(*int32)(unsafe.Add(b, uint32(r+4)))
	m.StepsLeft = a - 1
	Fn5544(m, l0, l1, a4, a5, 0, d)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	r = r + 8
	H = H + -1
	goto v
j:
	W = 0
	if W < l5 {
		goto x
	}
	X = W
y:
	i = l2
	C = X
	D = l3
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		goto A
	}
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	if p != -1 {
		goto B
	}
	if d != 0 {
		E = 1
		goto e
	}
	aP = *(*int32)(unsafe.Add(b, _consts[17]))
	*(*int32)(unsafe.Add(b, uint32(c))) = aP
	E = 6
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = E
	ad = *(*int32)(unsafe.Add(b, uint32(D)))
	if ad == 0 {
		goto C
	}
	aW = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn5548(m, l0, ad, c, base.B2i32(aW == -1))
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
C:
	m.StepsLeft = a - 1
	aY = Fn5241(m, l0, c)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	i = i + 8
	C = C + -1
	D = D + 4
	goto z
k:
	S = l5
	goto l
n:
	if d == 0 {
		goto b
	}
	T = l4 - l5
	if uint32(l4) < uint32(T) {
		goto D
	}
	U = T
E:
	A = U
	B = l3 + l5<<2
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto b
	}
	V = -1
	aN = *(*int32)(unsafe.Add(b, uint32(B)))
	m.StepsLeft = a - 1
	Fn5544(m, l0, 0, V, V, aN, 1)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO == 0 {
		A = A + -1
		B = B + 4
		goto F
	}
a:
	m.StepsLeft = a
	return
D:
	U = 0
	goto E
x:
	X = l5
	goto y
A:
	if d == 0 {
		goto b
	}
	ae = l4 - l5
	if uint32(l4) < uint32(ae) {
		goto G
	}
	af = ae
H:
	F = af
	G = l3 + l5<<2
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	ag = *(*int32)(unsafe.Add(b, uint32(G)))
	if ag == 0 {
		goto J
	}
	m.StepsLeft = a - 1
	a0 = Fn5225(m, l0, ag, c)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
J:
	m.StepsLeft = a - 1
	a2 = Fn5241(m, l0, c)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	F = F + -1
	G = G + 4
	goto I
B:
	Y = l1 + p
	Z = *(*int32)(unsafe.Add(b, uint32(i+4)))
	e = Z - p
	if uint32(e) < 2 {
		goto K
	}
	m.StepsLeft = a - 1
	j = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = e
	aa = 0
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = aa
	*(*int64)(unsafe.Add(b, uint32(j))) = 94489280513
	ab = j + 16
	if e == aa {
		goto L
	}
	base.MemoryCopy(m, ab, Y, e)
L:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(ab+e))) = uint8(aR)
	q = j
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(q)+4)))
	if aV&64 != 0 {
		goto M
	}
	ac = 262
N:
	E = ac
	goto e
K:
	if Z == p {
		aS = *(*int32)(unsafe.Add(b, _consts[17]))
		q = aS
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	aU = *(*int32)(unsafe.Add(b, uint32(aT<<2)+uint32(_consts[18])))
	q = aU
	goto f
M:
	ac = 6
	goto N
G:
	af = 0
	goto H
s:
	an = 0
	if an < l5 {
		goto O
	}
	ao = an
P:
	s = l2
	J = ao
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if J == 0 {
		goto R
	}
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != -1 {
		goto S
	}
	if d != 0 {
		K = 1
		goto g
	}
	a8 = *(*int32)(unsafe.Add(b, _consts[17]))
	*(*int32)(unsafe.Add(b, uint32(c))) = a8
	K = 6
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = K
	m.StepsLeft = a - 1
	bf = Fn5241(m, l0, c)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	s = s + 8
	J = J + -1
	goto Q
t:
	ai = l5
	goto u
w:
	if d == 0 {
		goto b
	}
	aj = l4 - l5
	if uint32(l4) < uint32(aj) {
		goto T
	}
	ak = aj
U:
	I = ak
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == 0 {
		goto b
	}
	al = 0
	am = -1
	m.StepsLeft = a - 1
	Fn5544(m, l0, al, am, am, al, 1)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	I = I + -1
	goto V
T:
	ak = 0
	goto U
O:
	ao = l5
	goto P
R:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	au = l4 - l5
	if uint32(l4) < uint32(au) {
		goto W
	}
	av = au
X:
	L = av
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	bh = Fn5241(m, l0, c)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	L = L + -1
	goto Y
S:
	ap = l1 + t
	aq = *(*int32)(unsafe.Add(b, uint32(s+4)))
	f = aq - t
	if uint32(f) < 2 {
		goto Z
	}
	m.StepsLeft = a - 1
	k = Fn5415(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = f
	ar = 0
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = ar
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	as = k + 16
	if f == ar {
		goto aa
	}
	base.MemoryCopy(m, as, ap, f)
aa:
	ba = 0
	*(*uint8)(unsafe.Add(b, uint32(as+f))) = uint8(ba)
	u = k
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	be = int32(*(*uint8)(unsafe.Add(b, uint32(u)+4)))
	if be&64 != 0 {
		goto ab
	}
	at = 262
ac:
	K = at
	goto g
Z:
	if aq == t {
		bb = *(*int32)(unsafe.Add(b, _consts[17]))
		u = bb
		goto h
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	bd = *(*int32)(unsafe.Add(b, uint32(bc<<2)+uint32(_consts[18])))
	u = bd
	goto h
ab:
	at = 6
	goto ac
W:
	av = 0
	goto X
d:
	h = l - l6
	goto q
c:
	ax = g + -5
	ay = g + -4
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = 4
	aA = ax + az
	O = ay + az
	aB = *(*int32)(unsafe.Add(b, uint32(O)))
	aC = -2139062144
	if (16843008-aB|aB)&aC == aC {
		ax = aA
		ay = O
		goto ad
	}
	aD = aA
	P = O
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 1
	aF = aD + aE
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bn != 0 {
		aD = aF
		P = P + aE
		goto ae
	}
	l = aF
	goto d
p:
	v = l6 + 1
	if v&3 == 0 {
		g = v
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bk == 0 {
		l = v
		goto d
	}
	w = l6 + 2
	if w&3 == 0 {
		g = w
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bl == 0 {
		l = w
		goto d
	}
	aw = 3
	x = l6 + aw
	if x&aw == 0 {
		g = x
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bm == 0 {
		l = x
		goto d
	}
	N = l6 + 4
	if N&3 != 0 {
		l = N
		goto d
	}
	g = N
	goto c
}
func Fn5564(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ae, c, o, af, p, ag, q, s, ah, ai, aj, H, I, J, ak int32
	var al, i, K, t, am, an, L, ao, ap, u, v, aq, ar, N, as, at int32
	var w, x, y, z, A, B, C, au, g, av, O, aw, D, ax, ay, az int32
	var P, e, j, Q, E, d, aA, aB, r, R, aC, aD, h, S, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, T, aR, aS, k, U int32
	var aT, V, aU, aV, F, aW, W, X, l, aX, aY, aZ, a0, a1, a2, Y int32
	var a3, Z, f, a4, a5, aa, a6, n, ab, a7, ac, a8 int32
	var ad, a9 int64
	_ = aY
	G = 0
	ae = m.G0
	c = ae - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = G
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967291 < uint32(o+-6) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 5)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = G
	x = 1
	y = 0
f:
	z = 0
	A = w
	B = x
	C = y
g:
	m.StepsLeft = b - 1
	Fn3421(m, B, A, 0, z, C)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
c:
	if i == 0 {
		goto q
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if av&64 == 0 {
		D = i
		goto h
	}
i:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+20))
	az = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = 0
	e = az
	j = P
	Q = P
	E = ay
	d = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto s
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aA&4 == 0 {
		goto t
	}
	r = Q
	R = e + 16
u:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aC == 0 {
		W = j
		X = d
		goto j
	}
	if r != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8411210, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = d
d:
	if f == 0 {
		goto w
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a4&64 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
p:
	p = 9
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 7 {
		goto x
	}
	z = 6
	A = 1
	B = p
	C = l0 + 48
	goto g
a:
	m.StepsLeft = b
	return
x:
	q = l0 + 64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ah + -6 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	J = 2
	m.StepsLeft = b - 1
	ak = Fn3453(m, q, c+92, J)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto A
	}
	z = 26
	A = J
	B = p
	C = q
	goto g
k:
	K = 0
	if o == 2 {
		g = K
		goto c
	}
	t = l0 + 80
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if am != 4 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = an
C:
	if uint32(o) < 4 {
		g = K
		goto c
	}
	u = l0 + 96
	if o != 5 {
		g = u
		goto c
	}
	v = l0 + 112
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aq != 4 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ar
	g = u
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = H
	i = I
	goto k
z:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	H = 0
	I = aj
	goto l
y:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	H = ai
	I = 0
	goto l
A:
	i = 0
	goto k
B:
	L = 3
	m.StepsLeft = b - 1
	ao = Fn3446(m, t, c+88, L)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		w = L
		x = p
		y = t
		goto f
	}
	goto C
D:
	N = 5
	m.StepsLeft = b - 1
	as = Fn3446(m, v, c+84, N)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		g = u
		goto c
	}
	w = N
	x = p
	y = v
	goto f
h:
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	goto i
q:
	O = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if aw&64 != 0 {
		goto i
	}
	D = O
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	f = d
	goto d
s:
	if g == 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aX == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aY = Fn3545(m, l, j)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
m:
	if d == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a1&64 == 0 {
		goto b
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a2)
	goto b
H:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = aB
	R = e + 24
	goto u
j:
	e = R
	j = W
	Q = r
	E = E + -1
	d = X
	goto r
v:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ad
	S = 48
	base.MemoryFill(m, c+16, h, S)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	a9 = *(*int64)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9
	m.StepsLeft = b - 1
	aF = Fn3537(m, e, h, h, h, c+64, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8420468, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = d
	goto d
I:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	aL = Fn5562(m, c, r, 0, c+16, c+64, aI, d, aJ, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3458(m, c+64)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aO + -1 {
	default:
		goto E
	case 1, 2, 3, 4:
		goto H
	case 5:
		goto J
	case 6:
		goto K
	}
n:
	aW = *(*int32)(unsafe.Add(a, _consts[33]))
	if aW != 0 {
		f = F
		goto d
	}
	W = aL + j
	X = F
	goto j
J:
	k = *(*int32)(unsafe.Add(a, uint32(c)+92))
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if U&64 != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	V = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto e
	}
	if U&128 == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn7239(m, k)
	a = m.M
	b = m.StepsLeft
e:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aV
	F = d
	goto n
K:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aP&64 != 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
o:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	F = aS
	goto n
L:
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto e
F:
	m.StepsLeft = b - 1
	Fn5096(m, l+8)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	goto m
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if a3&64 != 0 {
		goto M
	}
	Z = 262
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	goto b
M:
	Z = 6
	goto N
w:
	n = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ab&64 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto b
	}
	if ab&128 != 0 {
		m.StepsLeft = b - 1
		Fn7239(m, n)
		a = m.M
		b = m.StepsLeft
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5796(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var L, c, n, N, o, f, r, s, d, t, u, e, v, w, p, y int32
	var O, P, j, g, Q, R, S, z, T, A, U, x, V, W, X, Y int32
	var Z, B, aa, ab, ac, ad, ae, k, C, h, af, ag, ah, ai, aj, ak int32
	var D, al, E, am, q, an, F, ao, G, H, ap, aq, ar, I, l, i int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, J, aC, aD, aE, aF, aG int32
	var K, aH int32
	L = m.G0
	c = L - 160
	m.G0 = c
	n = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if n == 128 {
			break
		}
		N = *(*int32)(unsafe.Add(a, uint32(l1+n)))
		*(*int32)(unsafe.Add(a, uint32(c+n))) = N
		n = n + 4
		continue
		break
	}
	o = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if o != 32 {
			aH = *(*int32)(unsafe.Add(a, uint32(l0+o)))
			*(*int32)(unsafe.Add(a, uint32(c+128+o))) = aH
			o = o + 4
			continue
		}
		break
		break
	}
	f = -64
	r = 0
	s = c
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 0 {
			l = c + 128
			i = 2
			as = *(*int32)(unsafe.Add(a, uint32(s)))
			at = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
			au = *(*int32)(unsafe.Add(a, uint32(l+at<<(uint(i)%32))))
			av = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
			aw = *(*int32)(unsafe.Add(a, uint32(l+av<<(uint(i)%32))))
			ax = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))))
			ay = *(*int32)(unsafe.Add(a, uint32(l+ax<<(uint(i)%32))))
			az = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))))
			aA = *(*int32)(unsafe.Add(a, uint32(l+az<<(uint(i)%32))))
			aB = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[58]))))
			J = *(*int32)(unsafe.Add(a, uint32(l+aB<<(uint(i)%32))))
			aC = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[59]))))
			aD = *(*int32)(unsafe.Add(a, uint32(l+aC<<(uint(i)%32))))
			aE = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))))
			aF = *(*int32)(unsafe.Add(a, uint32(l+aE<<(uint(i)%32))))
			aG = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))))
			K = *(*int32)(unsafe.Add(a, uint32(l+aG<<(uint(i)%32))))
			*(*int32)(unsafe.Add(a, uint32(l+(r^-1)&7<<(uint(i)%32)))) = as + base.I32_rotl(au, int32(21)) + base.I32_rotl(aw&ay^aA&J^aD&aF^K&J^K, int32(25))
			f = f + i
			r = r + 1
			s = s + 4
			continue
		}
		break
		break
	}
	d = -64
	t = 0
	u = 10374064
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			k = c + 128
			C = -1
			h = 2
			af = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[62]))))
			ag = *(*int32)(unsafe.Add(a, uint32(c+af<<(uint(h)%32))))
			ah = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))))
			ai = *(*int32)(unsafe.Add(a, uint32(k+ah<<(uint(h)%32))))
			aj = *(*int32)(unsafe.Add(a, uint32(u)))
			ak = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))))
			D = *(*int32)(unsafe.Add(a, uint32(k+ak<<(uint(h)%32))))
			al = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
			E = *(*int32)(unsafe.Add(a, uint32(k+al<<(uint(h)%32))))
			am = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))))
			q = *(*int32)(unsafe.Add(a, uint32(k+am<<(uint(h)%32))))
			an = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))))
			F = *(*int32)(unsafe.Add(a, uint32(k+an<<(uint(h)%32))))
			ao = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))))
			G = *(*int32)(unsafe.Add(a, uint32(k+ao<<(uint(h)%32))))
			H = G & F
			ap = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))))
			aq = *(*int32)(unsafe.Add(a, uint32(k+ap<<(uint(h)%32))))
			ar = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))))
			I = *(*int32)(unsafe.Add(a, uint32(k+ar<<(uint(h)%32))))
			*(*int32)(unsafe.Add(a, uint32(k+(t^C)&7<<(uint(h)%32)))) = ag + base.I32_rotl(ai, int32(21)) + aj + base.I32_rotl(D&(E^C)&q^F&D^H&q^G&E^aq&q^I&q^H^I, int32(25))
			d = d + h
			t = t + 1
			u = u + 4
			continue
		}
		break
		break
	}
	e = -64
	v = 0
	w = 10374256
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			j = c + 128
			g = 2
			Q = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))))
			R = *(*int32)(unsafe.Add(a, uint32(j+Q<<(uint(g)%32))))
			S = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))))
			z = *(*int32)(unsafe.Add(a, uint32(j+S<<(uint(g)%32))))
			T = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))))
			A = *(*int32)(unsafe.Add(a, uint32(j+T<<(uint(g)%32))))
			U = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))))
			x = *(*int32)(unsafe.Add(a, uint32(j+U<<(uint(g)%32))))
			V = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))))
			W = *(*int32)(unsafe.Add(a, uint32(j+V<<(uint(g)%32))))
			X = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))))
			Y = *(*int32)(unsafe.Add(a, uint32(j+X<<(uint(g)%32))))
			Z = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))))
			B = *(*int32)(unsafe.Add(a, uint32(j+Z<<(uint(g)%32))))
			aa = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))))
			ab = *(*int32)(unsafe.Add(a, uint32(j+aa<<(uint(g)%32))))
			ac = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))))
			ad = *(*int32)(unsafe.Add(a, uint32(c+ac<<(uint(g)%32))))
			ae = *(*int32)(unsafe.Add(a, uint32(w)))
			*(*int32)(unsafe.Add(a, uint32(j+(v^-1)&7<<(uint(g)%32)))) = base.I32_rotl(R&z^A&z&x^W&A^Y&x^B&x^B, int32(25)) + base.I32_rotl(ab, int32(21)) + ad + ae
			e = e + g
			v = v + 1
			w = w + 4
			continue
		}
		break
		break
	}
	p = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if p == 32 {
			break
		}
		y = l0 + p
		O = *(*int32)(unsafe.Add(a, uint32(y)))
		P = *(*int32)(unsafe.Add(a, uint32(c+128+p)))
		*(*int32)(unsafe.Add(a, uint32(y))) = O + P
		p = p + 4
		continue
		break
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	m.G0 = c + 160
	m.StepsLeft = b
	return
}
func Fn5849(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aa, c, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am int32
	var an, f, ao, ap, aq, ar, as, g, at, au, k, av, aw, e, ax, ay int32
	var n, az, aA, aB, aC, aD, u, v, w, aE, aF, G, H, x, y, I int32
	var J, o, K, z, p, aG, aH, l, aI, L, aJ, N, O, P, h, Q int32
	var R, aK, aL, aM, S, A, aN, aO, aP, aQ, aR, aS, q, B, C, aT int32
	var aU, aV, T, D, U, V, aW, W, aX, aY, aZ, a0, a1, a2, X, i int32
	var a3, Y, a4, r, s, t, E, a5, a6, Z, a7, a8, a9, F, ba, bb int32
	j = 0
	aa = m.G0
	c = aa - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+51)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 64
	*(*int32)(unsafe.Add(a, uint32(c+24))) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c + 51
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 72
	m.StepsLeft = b - 1
	ac = Fn3462(m, ab, 8470352, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	d = Fn5821(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if ag&1 != 0 {
		goto f
	}
e:
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8461777, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(ai) < 2147483644 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8422529, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if 0 < ak {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3433(m, 4, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
h:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if -1 < am {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3433(m, 5, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	f = Fn5831(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, f, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	g = Fn5415(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	k = Fn5415(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	e = Fn5415(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	n = Fn5415(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn5836(m, g, d, f, aA, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	u = k
	v = g
	w = aD
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
		aF = aE ^ 106
		*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aF)
		G = 1
		u = u + G
		v = v + G
		w = w + -1
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if x != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	if H&1 != 0 {
		o = y
		goto c
	}
	I = y << 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I
	J = I
l:
	o = base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_promote_f32(base.F32_convert_i32_s(J)), float64(0.5))))
c:
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	z = base.I32_trunc_sat_f32_s(base.F32_ceil(base.F32_div(base.F32_convert_i32_s(o), base.F32_convert_i32_u(K))))
	m.StepsLeft = b - 1
	p = Fn5419(m, z, K, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	l = Fn5419(m, aH, 1, 4)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if L == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	base.MemoryCopy(m, l, aJ, L)
m:
	N = 0
	if N < z {
		goto n
	}
	O = N
o:
	P = 1
	h = P
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == O+P {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	R = 16711935
	*(*int32)(unsafe.Add(a, uint32(l+Q))) = base.I32_rotr(h&R, int32(8)) | base.I32_rotr(h, int32(24))&R
	m.StepsLeft = b - 1
	Fn5837(m, e, d, f, g, l, Q+4)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn5837(m, e, d, f, k, e, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if S == 0 {
		goto r
	}
	base.MemoryCopy(m, n, e, S)
r:
	A = 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aN <= A {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn5837(m, e, d, f, g, e, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn5837(m, e, d, f, k, e, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	q = n
	B = aS
	C = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto v
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aV)
	T = 1
	q = q + T
	B = B + -1
	C = C + T
	goto u
k:
	if H&1 != 0 {
		o = x
		goto c
	}
	J = x
	goto l
n:
	O = z
	goto o
q:
	U = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if U == 0 {
		goto w
	}
	base.MemoryFill(m, g, int32(0), U)
w:
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if V == 0 {
		goto x
	}
	base.MemoryFill(m, k, int32(0), V)
x:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	W = aW + 4
	if W == 0 {
		goto y
	}
	base.MemoryFill(m, l, int32(0), W)
y:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	i = Fn5415(m, X&-8+24)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Y = i + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	if a4 != 1 {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if r == 0 {
		F = r
		goto d
	}
	base.MemoryCopy(m, Y, p, r)
	F = r
d:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(i+F+16))) = uint8(ba)
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
t:
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if D == 0 {
		goto A
	}
	base.MemoryCopy(m, p+D*(h+-1), n, D)
A:
	h = h + 1
	goto p
v:
	A = A + 1
	goto s
z:
	s = Y
	t = p
	E = o
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a5)>>4))+uint32(_consts[64]))))
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a6)
		Z = 1
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7&15)+uint32(_consts[64]))))
		*(*uint8)(unsafe.Add(a, uint32(s+Z))) = uint8(a8)
		s = s + 2
		t = t + Z
		E = E + -1
		goto B
	}
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	F = a9
	goto d
	goto C
}
func Fn7096(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bX, en, c, eo, ep, eq, er, es, et, eu, ev, bY, I, bZ, J, b0 int32
	var b1, K, b2, w, a2, b3, a3, b4, b5, b6, a4, a5, b7, a6, b8, ao int32
	var b9, p, L, ap, ew, ex, ca, d, a7, cb, N, cc, O, cd, ce, P int32
	var cf, x, a8, cg, a9, ch, ci, cj, ba, bb, ck, bc, cl, aq, cm, q int32
	var Q, ar, ey, ez, cn, e, bd, co, R, cp, S, cq, cr, T, cs, y int32
	var be, ct, bf, cu, cv, cw, bg, bh, cx, bi, cy, as, cz, r, U, at int32
	var eA, eB, cA, f, bj, cB, V, cC, W, cD, cE, X, cF, z, bk, cG int32
	var bl, cH, cI, cJ, bm, bn, cK, bo, cL, au, cM, s, Y, av, eC, eD int32
	var cN, g, bp, cO, Z, cP, aa, cQ, cR, ab, cS, A, bq, cT, br, cU int32
	var cV, cW, bs, bt, cX, bu, cY, aw, cZ, t, ac, ax, eE, eF, c0, i int32
	var bv, c1, ad, c2, ae, c3, c4, af, c5, B, bw, c6, bx, c7, c8, c9 int32
	var by, bz, da, bA, db, ay, dc, u, bB, az, eG, bC, eH, v, aA, aB int32
	var aC, aD, aE, j, eI, aF, eJ, aG, eK, dd, aH, eL, bD, C, de, df int32
	var dg, dh, bE, di, dj, dk, bF, dl, dm, eM, ag, ah, eN, dn, k, eO int32
	var aI, eP, aJ, eQ, do, aK, eR, bG, D, dp, dq, dr, ds, bH, dt, du int32
	var dv, bI, dw, dx, eS, ai, aL, dy, eT, dz, l, eU, aM, eV, aN, eW int32
	var dA, aO, eX, bJ, E, dB, dC, dD, dE, bK, dF, dG, dH, bL, dI, dJ int32
	var eY, aj, aP, dK, eZ, dL, n, e0, aQ, e1, aR, e2, dM, aS, e3, bM int32
	var F, dN, dO, dP, dQ, bN, dR, dS, dT, bO, dU, dV, e4, ak, aT, dW int32
	var e5, dX, o, e6, aU, e7, aV, e8, dY, aW, e9, bP, G, dZ, d0, d1 int32
	var d2, bQ, d3, d4, d5, bR, d6, d7, fa, al, aX, d8, fb, d9, h, fc int32
	var aY, fd, aZ, fe, ea, a0, ff, bS, H, eb, ec, ed, ee, bT, ef, eg int32
	var eh, bU, ei, ej, fg, am, a1, fh, ek, el, bV, fi, bW, em, an int32
	var fj, fk, fl int64
	_, _, _ = eo, ev, eH
	bX = 0
	en = m.G0
	c = en - 32
	m.G0 = c
	if 6 < uint32(l0) {
		an = bX
		goto z
	}
	if l0 != 6 {
		goto M
	}
	if l1 != 0 {
		goto N
	}
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[65]))
	eq = *(*int32)(unsafe.Add(a, _consts[66]))
	er = *(*int32)(unsafe.Add(a, _consts[67]))
	es = *(*int32)(unsafe.Add(a, _consts[68]))
	et = *(*int32)(unsafe.Add(a, _consts[69]))
	eu = *(*int32)(unsafe.Add(a, _consts[70]))
	v = eu
	aA = ep
	aB = et
	aC = eq
	aD = er
	aE = es
O:
	if v != 0 {
		goto P
	}
	j = 8533991
Q:
	if j&3 == 0 {
		C = j
		goto h
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eI != 0 {
		goto R
	}
	ah = j - j
S:
	if ah == 0 {
		goto T
	}
	base.MemoryCopy(m, int32(28034912), j, ah)
T:
	eN = 59
	*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[71]))) = uint8(eN)
	dn = ah + 28034913
	if aB != 0 {
		goto U
	}
	k = 8533991
V:
	if k&3 == 0 {
		D = k
		goto i
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if eO != 0 {
		goto W
	}
	aL = k - k
X:
	if aL == 0 {
		goto Y
	}
	base.MemoryCopy(m, dn, k, aL)
Y:
	dy = dn + aL
	eT = 59
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(eT)
	dz = dy + 1
	if aE != 0 {
		goto Z
	}
	l = 8533991
aa:
	if l&3 == 0 {
		E = l
		goto j
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if eU != 0 {
		goto ab
	}
	aP = l - l
ac:
	if aP == 0 {
		goto ad
	}
	base.MemoryCopy(m, dz, l, aP)
ad:
	dK = dz + aP
	eZ = 59
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(eZ)
	dL = dK + 1
	if aD != 0 {
		goto ae
	}
	n = 8533991
af:
	if n&3 == 0 {
		F = n
		goto k
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if e0 != 0 {
		goto ag
	}
	aT = n - n
ah:
	if aT == 0 {
		goto ai
	}
	base.MemoryCopy(m, dL, n, aT)
ai:
	dW = dL + aT
	e5 = 59
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(e5)
	dX = dW + 1
	if aC != 0 {
		goto aj
	}
	o = 8533991
ak:
	if o&3 == 0 {
		G = o
		goto l
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e6 != 0 {
		goto al
	}
	aX = o - o
am:
	if aX == 0 {
		goto an
	}
	base.MemoryCopy(m, dX, o, aX)
an:
	d8 = dX + aX
	fb = 59
	*(*uint8)(unsafe.Add(a, uint32(d8))) = uint8(fb)
	d9 = d8 + 1
	if aA != 0 {
		goto ao
	}
	h = 8533991
ap:
	if h&3 == 0 {
		H = h
		goto m
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fc != 0 {
		goto aq
	}
	a1 = h - h
ar:
	if a1 == 0 {
		goto as
	}
	base.MemoryCopy(m, d9, h, a1)
as:
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(d9+a1))) = uint8(fh)
	if aB == v {
		goto at
	}
	ek = 1
au:
	if ek+base.B2i32(aE == v)+base.B2i32(aD == v)+base.B2i32(aC == v)+base.B2i32(aA == v) == 6 {
		goto av
	}
	el = 28034912
aw:
	an = el
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return an
g:
	an = 0
	goto z
M:
	if l1 == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	bV = Fn7095(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bV == -1 {
		an = bX
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[70]))) = bV
	bW = bV
ay:
	if bW != 0 {
		goto az
	}
	em = 8533991
aA:
	an = em
	goto z
N:
	ev = 0
	fj = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(c))) = fl
	if l1&3 == 0 {
		w = l1
		goto n
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bY != 0 {
		goto aB
	}
	L = l1
A:
	ap = L - l1
	if 23 < ap {
		d = l1
		goto aC
	}
	if ap == 0 {
		goto aD
	}
	base.MemoryCopy(m, c, l1, ap)
aD:
	ew = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ap))) = uint8(ew)
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ex != 0 {
		goto aE
	}
	ca = l1
aF:
	d = ca
aC:
	m.StepsLeft = b - 1
	a7 = Fn7095(m, 0, c)
	a = m.M
	b = m.StepsLeft
	if a7 == -1 {
		goto g
	}
	if d&3 == 0 {
		x = d
		goto o
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cb != 0 {
		goto aG
	}
	Q = d
B:
	ar = Q - d
	if 23 < ar {
		e = d
		goto aH
	}
	if ar == 0 {
		goto aI
	}
	base.MemoryCopy(m, c, d, ar)
aI:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ar))) = uint8(ey)
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ez != 0 {
		goto aJ
	}
	cn = d
aK:
	e = cn
aH:
	m.StepsLeft = b - 1
	bd = Fn7095(m, 1, c)
	a = m.M
	b = m.StepsLeft
	if bd == -1 {
		goto g
	}
	if e&3 == 0 {
		y = e
		goto p
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if co != 0 {
		goto aL
	}
	U = e
C:
	at = U - e
	if 23 < at {
		f = e
		goto aM
	}
	if at == 0 {
		goto aN
	}
	base.MemoryCopy(m, c, e, at)
aN:
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(c+at))) = uint8(eA)
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if eB != 0 {
		goto aO
	}
	cA = e
aP:
	f = cA
aM:
	m.StepsLeft = b - 1
	bj = Fn7095(m, 2, c)
	a = m.M
	b = m.StepsLeft
	if bj == -1 {
		goto g
	}
	if f&3 == 0 {
		z = f
		goto q
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cB != 0 {
		goto aQ
	}
	Y = f
D:
	av = Y - f
	if 23 < av {
		g = f
		goto aR
	}
	if av == 0 {
		goto aS
	}
	base.MemoryCopy(m, c, f, av)
aS:
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(c+av))) = uint8(eC)
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if eD != 0 {
		goto aT
	}
	cN = f
aU:
	g = cN
aR:
	m.StepsLeft = b - 1
	bp = Fn7095(m, 3, c)
	a = m.M
	b = m.StepsLeft
	if bp == -1 {
		goto g
	}
	if g&3 == 0 {
		A = g
		goto r
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cO != 0 {
		goto aV
	}
	ac = g
E:
	ax = ac - g
	if 23 < ax {
		i = g
		goto aW
	}
	if ax == 0 {
		goto aX
	}
	base.MemoryCopy(m, c, g, ax)
aX:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ax))) = uint8(eE)
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if eF != 0 {
		goto aY
	}
	c0 = g
aZ:
	i = c0
aW:
	m.StepsLeft = b - 1
	bv = Fn7095(m, 4, c)
	a = m.M
	b = m.StepsLeft
	if bv == -1 {
		goto g
	}
	if i&3 == 0 {
		B = i
		goto s
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if c1 != 0 {
		goto a0
	}
	bB = i
F:
	az = bB - i
	if 23 < az {
		goto a1
	}
	if az == 0 {
		goto a2
	}
	base.MemoryCopy(m, c, i, az)
a2:
	eG = 0
	*(*uint8)(unsafe.Add(a, uint32(c+az))) = uint8(eG)
a1:
	m.StepsLeft = b - 1
	bC = Fn7095(m, 5, c)
	a = m.M
	b = m.StepsLeft
	if bC == -1 {
		goto g
	}
	eH = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = bC
	*(*int32)(unsafe.Add(a, _consts[66])) = bv
	*(*int32)(unsafe.Add(a, _consts[67])) = bp
	*(*int32)(unsafe.Add(a, _consts[68])) = bj
	*(*int32)(unsafe.Add(a, _consts[69])) = bd
	*(*int32)(unsafe.Add(a, _consts[70])) = a7
	v = a7
	aA = bC
	aB = bd
	aC = bv
	aD = bp
	aE = bj
	goto O
a:
	L = p
	goto A
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	b3 = -2139062144
	if (16843008-a2|a2)&b3 != b3 {
		a6 = w
		goto G
	}
	a3 = w
	b4 = a2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = b4 ^ 993737531
	b6 = -2139062144
	if (16843008-b5|b5)&b6 != b6 {
		a6 = a3
		goto G
	}
	a4 = a3 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	b7 = -2139062144
	if (16843008-a5|a5)&b7 == b7 {
		a3 = a4
		b4 = a5
		goto a3
	}
	a6 = a4
G:
	b8 = a6 + -1
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = b8 + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if b9 == 0 {
		p = ao
		goto a
	}
	if b9 != 59 {
		b8 = ao
		goto a4
	}
	p = ao
	goto a
a5:
	I = l1 + 1
	if I&3 != 0 {
		goto a6
	}
	w = I
	goto n
aB:
	if bY != 59 {
		goto a5
	}
	L = l1
	goto A
a6:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bZ == 0 {
		p = I
		goto a
	}
	if bZ == 59 {
		p = I
		goto a
	}
	J = l1 + 2
	if J&3 == 0 {
		w = J
		goto n
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b0 == 0 {
		p = J
		goto a
	}
	if b0 == 59 {
		p = J
		goto a
	}
	b1 = 3
	K = l1 + b1
	if K&b1 == 0 {
		w = K
		goto n
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b2 == 0 {
		p = K
		goto a
	}
	if b2 == 59 {
		p = K
		goto a
	}
	w = l1 + 4
	goto n
aE:
	ca = L + 1
	goto aF
b:
	Q = q
	goto B
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	cg = -2139062144
	if (16843008-a8|a8)&cg != cg {
		bc = x
		goto H
	}
	a9 = x
	ch = a8
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = ch ^ 993737531
	cj = -2139062144
	if (16843008-ci|ci)&cj != cj {
		bc = a9
		goto H
	}
	ba = a9 + 4
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ck = -2139062144
	if (16843008-bb|bb)&ck == ck {
		a9 = ba
		ch = bb
		goto a7
	}
	bc = ba
H:
	cl = bc + -1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = cl + 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cm == 0 {
		q = aq
		goto b
	}
	if cm != 59 {
		cl = aq
		goto a8
	}
	q = aq
	goto b
a9:
	N = d + 1
	if N&3 != 0 {
		goto ba
	}
	x = N
	goto o
aG:
	if cb != 59 {
		goto a9
	}
	Q = d
	goto B
ba:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cc == 0 {
		q = N
		goto b
	}
	if cc == 59 {
		q = N
		goto b
	}
	O = d + 2
	if O&3 == 0 {
		x = O
		goto o
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cd == 0 {
		q = O
		goto b
	}
	if cd == 59 {
		q = O
		goto b
	}
	ce = 3
	P = d + ce
	if P&ce == 0 {
		x = P
		goto o
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cf == 0 {
		q = P
		goto b
	}
	if cf == 59 {
		q = P
		goto b
	}
	x = d + 4
	goto o
aJ:
	cn = Q + 1
	goto aK
c:
	U = r
	goto C
p:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	ct = -2139062144
	if (16843008-be|be)&ct != ct {
		bi = y
		goto I
	}
	bf = y
	cu = be
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = cu ^ 993737531
	cw = -2139062144
	if (16843008-cv|cv)&cw != cw {
		bi = bf
		goto I
	}
	bg = bf + 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	cx = -2139062144
	if (16843008-bh|bh)&cx == cx {
		bf = bg
		cu = bh
		goto bb
	}
	bi = bg
I:
	cy = bi + -1
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = cy + 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cz == 0 {
		r = as
		goto c
	}
	if cz != 59 {
		cy = as
		goto bc
	}
	r = as
	goto c
bd:
	R = e + 1
	if R&3 != 0 {
		goto be
	}
	y = R
	goto p
aL:
	if co != 59 {
		goto bd
	}
	U = e
	goto C
be:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cp == 0 {
		r = R
		goto c
	}
	if cp == 59 {
		r = R
		goto c
	}
	S = e + 2
	if S&3 == 0 {
		y = S
		goto p
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cq == 0 {
		r = S
		goto c
	}
	if cq == 59 {
		r = S
		goto c
	}
	cr = 3
	T = e + cr
	if T&cr == 0 {
		y = T
		goto p
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cs == 0 {
		r = T
		goto c
	}
	if cs == 59 {
		r = T
		goto c
	}
	y = e + 4
	goto p
aO:
	cA = U + 1
	goto aP
d:
	Y = s
	goto D
q:
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	cG = -2139062144
	if (16843008-bk|bk)&cG != cG {
		bo = z
		goto J
	}
	bl = z
	cH = bk
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = cH ^ 993737531
	cJ = -2139062144
	if (16843008-cI|cI)&cJ != cJ {
		bo = bl
		goto J
	}
	bm = bl + 4
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	cK = -2139062144
	if (16843008-bn|bn)&cK == cK {
		bl = bm
		cH = bn
		goto bf
	}
	bo = bm
J:
	cL = bo + -1
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = cL + 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cM == 0 {
		s = au
		goto d
	}
	if cM != 59 {
		cL = au
		goto bg
	}
	s = au
	goto d
bh:
	V = f + 1
	if V&3 != 0 {
		goto bi
	}
	z = V
	goto q
aQ:
	if cB != 59 {
		goto bh
	}
	Y = f
	goto D
bi:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cC == 0 {
		s = V
		goto d
	}
	if cC == 59 {
		s = V
		goto d
	}
	W = f + 2
	if W&3 == 0 {
		z = W
		goto q
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cD == 0 {
		s = W
		goto d
	}
	if cD == 59 {
		s = W
		goto d
	}
	cE = 3
	X = f + cE
	if X&cE == 0 {
		z = X
		goto q
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cF == 0 {
		s = X
		goto d
	}
	if cF == 59 {
		s = X
		goto d
	}
	z = f + 4
	goto q
aT:
	cN = Y + 1
	goto aU
e:
	ac = t
	goto E
r:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	cT = -2139062144
	if (16843008-bq|bq)&cT != cT {
		bu = A
		goto K
	}
	br = A
	cU = bq
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = cU ^ 993737531
	cW = -2139062144
	if (16843008-cV|cV)&cW != cW {
		bu = br
		goto K
	}
	bs = br + 4
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	cX = -2139062144
	if (16843008-bt|bt)&cX == cX {
		br = bs
		cU = bt
		goto bj
	}
	bu = bs
K:
	cY = bu + -1
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = cY + 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cZ == 0 {
		t = aw
		goto e
	}
	if cZ != 59 {
		cY = aw
		goto bk
	}
	t = aw
	goto e
bl:
	Z = g + 1
	if Z&3 != 0 {
		goto bm
	}
	A = Z
	goto r
aV:
	if cO != 59 {
		goto bl
	}
	ac = g
	goto E
bm:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cP == 0 {
		t = Z
		goto e
	}
	if cP == 59 {
		t = Z
		goto e
	}
	aa = g + 2
	if aa&3 == 0 {
		A = aa
		goto r
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cQ == 0 {
		t = aa
		goto e
	}
	if cQ == 59 {
		t = aa
		goto e
	}
	cR = 3
	ab = g + cR
	if ab&cR == 0 {
		A = ab
		goto r
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cS == 0 {
		t = ab
		goto e
	}
	if cS == 59 {
		t = ab
		goto e
	}
	A = g + 4
	goto r
aY:
	c0 = ac + 1
	goto aZ
f:
	bB = u
	goto F
s:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	c6 = -2139062144
	if (16843008-bw|bw)&c6 != c6 {
		bA = B
		goto L
	}
	bx = B
	c7 = bw
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = c7 ^ 993737531
	c9 = -2139062144
	if (16843008-c8|c8)&c9 != c9 {
		bA = bx
		goto L
	}
	by = bx + 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	da = -2139062144
	if (16843008-bz|bz)&da == da {
		bx = by
		c7 = bz
		goto bn
	}
	bA = by
L:
	db = bA + -1
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = db + 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dc == 0 {
		u = ay
		goto f
	}
	if dc != 59 {
		db = ay
		goto bo
	}
	u = ay
	goto f
bp:
	ad = i + 1
	if ad&3 != 0 {
		goto bq
	}
	B = ad
	goto s
a0:
	if c1 != 59 {
		goto bp
	}
	bB = i
	goto F
bq:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c2 == 0 {
		u = ad
		goto f
	}
	if c2 == 59 {
		u = ad
		goto f
	}
	ae = i + 2
	if ae&3 == 0 {
		B = ae
		goto s
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if c3 == 0 {
		u = ae
		goto f
	}
	if c3 == 59 {
		u = ae
		goto f
	}
	c4 = 3
	af = i + c4
	if af&c4 == 0 {
		B = af
		goto s
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if c5 == 0 {
		u = af
		goto f
	}
	if c5 == 59 {
		u = af
		goto f
	}
	B = i + 4
	goto s
P:
	j = v + 8
	goto Q
t:
	ah = ag - j
	goto S
h:
	de = C + -5
	df = C + -4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = 4
	dh = de + dg
	bE = df + dg
	di = *(*int32)(unsafe.Add(a, uint32(bE)))
	dj = -2139062144
	if (16843008-di|di)&dj == dj {
		de = dh
		df = bE
		goto br
	}
	dk = dh
	bF = bE
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = 1
	dm = dk + dl
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if eM != 0 {
		dk = dm
		bF = bF + dl
		goto bs
	}
	ag = dm
	goto t
R:
	aF = j + 1
	if aF&3 == 0 {
		C = aF
		goto h
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eJ == 0 {
		ag = aF
		goto t
	}
	aG = j + 2
	if aG&3 == 0 {
		C = aG
		goto h
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if eK == 0 {
		ag = aG
		goto t
	}
	dd = 3
	aH = j + dd
	if aH&dd == 0 {
		C = aH
		goto h
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eL == 0 {
		ag = aH
		goto t
	}
	bD = j + 4
	if bD&3 != 0 {
		ag = bD
		goto t
	}
	C = bD
	goto h
U:
	k = aB + 8
	goto V
u:
	aL = ai - k
	goto X
i:
	dp = D + -5
	dq = D + -4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = 4
	ds = dp + dr
	bH = dq + dr
	dt = *(*int32)(unsafe.Add(a, uint32(bH)))
	du = -2139062144
	if (16843008-dt|dt)&du == du {
		dp = ds
		dq = bH
		goto bt
	}
	dv = ds
	bI = bH
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = 1
	dx = dv + dw
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if eS != 0 {
		dv = dx
		bI = bI + dw
		goto bu
	}
	ai = dx
	goto u
W:
	aI = k + 1
	if aI&3 == 0 {
		D = aI
		goto i
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if eP == 0 {
		ai = aI
		goto u
	}
	aJ = k + 2
	if aJ&3 == 0 {
		D = aJ
		goto i
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eQ == 0 {
		ai = aJ
		goto u
	}
	do = 3
	aK = k + do
	if aK&do == 0 {
		D = aK
		goto i
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if eR == 0 {
		ai = aK
		goto u
	}
	bG = k + 4
	if bG&3 != 0 {
		ai = bG
		goto u
	}
	D = bG
	goto i
Z:
	l = aE + 8
	goto aa
v:
	aP = aj - l
	goto ac
j:
	dB = E + -5
	dC = E + -4
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = 4
	dE = dB + dD
	bK = dC + dD
	dF = *(*int32)(unsafe.Add(a, uint32(bK)))
	dG = -2139062144
	if (16843008-dF|dF)&dG == dG {
		dB = dE
		dC = bK
		goto bv
	}
	dH = dE
	bL = bK
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = 1
	dJ = dH + dI
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if eY != 0 {
		dH = dJ
		bL = bL + dI
		goto bw
	}
	aj = dJ
	goto v
ab:
	aM = l + 1
	if aM&3 == 0 {
		E = aM
		goto j
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eV == 0 {
		aj = aM
		goto v
	}
	aN = l + 2
	if aN&3 == 0 {
		E = aN
		goto j
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if eW == 0 {
		aj = aN
		goto v
	}
	dA = 3
	aO = l + dA
	if aO&dA == 0 {
		E = aO
		goto j
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if eX == 0 {
		aj = aO
		goto v
	}
	bJ = l + 4
	if bJ&3 != 0 {
		aj = bJ
		goto v
	}
	E = bJ
	goto j
ae:
	n = aD + 8
	goto af
w:
	aT = ak - n
	goto ah
k:
	dN = F + -5
	dO = F + -4
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = 4
	dQ = dN + dP
	bN = dO + dP
	dR = *(*int32)(unsafe.Add(a, uint32(bN)))
	dS = -2139062144
	if (16843008-dR|dR)&dS == dS {
		dN = dQ
		dO = bN
		goto bx
	}
	dT = dQ
	bO = bN
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = 1
	dV = dT + dU
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if e4 != 0 {
		dT = dV
		bO = bO + dU
		goto by
	}
	ak = dV
	goto w
ag:
	aQ = n + 1
	if aQ&3 == 0 {
		F = aQ
		goto k
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if e1 == 0 {
		ak = aQ
		goto w
	}
	aR = n + 2
	if aR&3 == 0 {
		F = aR
		goto k
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if e2 == 0 {
		ak = aR
		goto w
	}
	dM = 3
	aS = n + dM
	if aS&dM == 0 {
		F = aS
		goto k
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if e3 == 0 {
		ak = aS
		goto w
	}
	bM = n + 4
	if bM&3 != 0 {
		ak = bM
		goto w
	}
	F = bM
	goto k
aj:
	o = aC + 8
	goto ak
x:
	aX = al - o
	goto am
l:
	dZ = G + -5
	d0 = G + -4
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 4
	d2 = dZ + d1
	bQ = d0 + d1
	d3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d4 = -2139062144
	if (16843008-d3|d3)&d4 == d4 {
		dZ = d2
		d0 = bQ
		goto bz
	}
	d5 = d2
	bR = bQ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = 1
	d7 = d5 + d6
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if fa != 0 {
		d5 = d7
		bR = bR + d6
		goto bA
	}
	al = d7
	goto x
al:
	aU = o + 1
	if aU&3 == 0 {
		G = aU
		goto l
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if e7 == 0 {
		al = aU
		goto x
	}
	aV = o + 2
	if aV&3 == 0 {
		G = aV
		goto l
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if e8 == 0 {
		al = aV
		goto x
	}
	dY = 3
	aW = o + dY
	if aW&dY == 0 {
		G = aW
		goto l
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if e9 == 0 {
		al = aW
		goto x
	}
	bP = o + 4
	if bP&3 != 0 {
		al = bP
		goto x
	}
	G = bP
	goto l
ao:
	h = aA + 8
	goto ap
y:
	a1 = am - h
	goto ar
m:
	eb = H + -5
	ec = H + -4
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = 4
	ee = eb + ed
	bT = ec + ed
	ef = *(*int32)(unsafe.Add(a, uint32(bT)))
	eg = -2139062144
	if (16843008-ef|ef)&eg == eg {
		eb = ee
		ec = bT
		goto bB
	}
	eh = ee
	bU = bT
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = 1
	ej = eh + ei
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if fg != 0 {
		eh = ej
		bU = bU + ei
		goto bC
	}
	am = ej
	goto y
aq:
	aY = h + 1
	if aY&3 == 0 {
		H = aY
		goto m
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fd == 0 {
		am = aY
		goto y
	}
	aZ = h + 2
	if aZ&3 == 0 {
		H = aZ
		goto m
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fe == 0 {
		am = aZ
		goto y
	}
	ea = 3
	a0 = h + ea
	if a0&ea == 0 {
		H = a0
		goto m
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if ff == 0 {
		am = a0
		goto y
	}
	bS = h + 4
	if bS&3 != 0 {
		am = bS
		goto y
	}
	H = bS
	goto m
at:
	ek = 2
	goto au
av:
	el = h
	goto aw
ax:
	fi = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[70])))
	bW = fi
	goto ay
az:
	em = bW + 8
	goto aA
}
func Fn7107(m *base.Module, l0 float64, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var ai, c, r, d, s, j, t, u, v, b int32
	var f int64
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L float64
	var N, O, P, Q, R, S, T, U, g, i, V, k, W, h, X, l float64
	var Y, n, Z, aa, o, p, q, ab, ac, ad, ae, af, ag, aj, ah, ak float64
	var al float64
	ai = m.G0
	c = ai - 48
	m.G0 = c
	f = base.I64_reinterpret_f64(l0)
	r = base.I32_wrap_i64(int64(uint64(f) >> 32))
	d = r & 2147483647
	if 1074752122 < uint32(d) {
		goto d
	}
	if r&1048575 == 598523 {
		goto b
	}
	if 1073928572 < uint32(d) {
		goto e
	}
	if f < 0 {
		goto f
	}
	w = base.F64_add(l0, float64(-1.5707963267341256))
	x = float64(-6.077100506506192e-11)
	y = base.F64_add(w, x)
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(w, y), x)
	b = 1
a:
	m.G0 = c + 48
	m.StepsLeft = e
	return b
g:
	if uint32(d) < 2146435072 {
		goto h
	}
	ab = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = ab
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = ab
	b = 0
	goto a
b:
	g = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	i = base.F64_add(l0, base.F64_mul(g, float64(-1.5707963267341256)))
	V = base.F64_mul(g, float64(6.077100506506192e-11))
	k = base.F64_sub(i, V)
	*(*float64)(unsafe.Add(a, uint32(l1))) = k
	s = int32(uint32(d) >> 20)
	if s-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>52))&2047 < 17 {
		o = k
		p = i
		q = V
		goto c
	}
	W = base.F64_mul(g, float64(6.077100506303966e-11))
	h = base.F64_sub(i, W)
	X = base.F64_sub(base.F64_mul(g, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(i, h), W))
	l = base.F64_sub(h, X)
	*(*float64)(unsafe.Add(a, uint32(l1))) = l
	if 50 <= s-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l))>>52))&2047 {
		goto i
	}
	o = l
	p = h
	q = X
c:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(p, o), q)
	b = base.I32_trunc_sat_f64_s(g)
	goto a
d:
	if 1075594811 < uint32(d) {
		goto j
	}
	if 1075183036 < uint32(d) {
		goto k
	}
	if d == 1074977148 {
		goto b
	}
	if f < 0 {
		goto l
	}
	I = base.F64_add(l0, float64(-4.712388980202377))
	J = float64(-1.8231301519518578e-10)
	K = base.F64_add(I, J)
	*(*float64)(unsafe.Add(a, uint32(l1))) = K
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(I, K), J)
	b = 3
	goto a
e:
	if f < 0 {
		goto m
	}
	C = base.F64_add(l0, float64(-3.1415926534682512))
	D = float64(-1.2154201013012384e-10)
	E = base.F64_add(C, D)
	*(*float64)(unsafe.Add(a, uint32(l1))) = E
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(C, E), D)
	b = 2
	goto a
f:
	z = base.F64_add(l0, float64(1.5707963267341256))
	A = float64(6.077100506506192e-11)
	B = base.F64_add(z, A)
	*(*float64)(unsafe.Add(a, uint32(l1))) = B
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(z, B), A)
	b = -1
	goto a
m:
	F = base.F64_add(l0, float64(3.1415926534682512))
	G = float64(1.2154201013012384e-10)
	H = base.F64_add(F, G)
	*(*float64)(unsafe.Add(a, uint32(l1))) = H
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(F, H), G)
	b = -2
	goto a
j:
	if 1094263290 < uint32(d) {
		goto g
	}
	goto b
k:
	if d == 1075388923 {
		goto b
	}
	if f < 0 {
		goto n
	}
	P = base.F64_add(l0, float64(-6.2831853069365025))
	Q = float64(-2.430840202602477e-10)
	R = base.F64_add(P, Q)
	*(*float64)(unsafe.Add(a, uint32(l1))) = R
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(P, R), Q)
	b = 4
	goto a
l:
	L = base.F64_add(l0, float64(4.712388980202377))
	N = float64(1.8231301519518578e-10)
	O = base.F64_add(L, N)
	*(*float64)(unsafe.Add(a, uint32(l1))) = O
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(L, O), N)
	b = -3
	goto a
n:
	S = base.F64_add(l0, float64(6.2831853069365025))
	T = float64(2.430840202602477e-10)
	U = base.F64_add(S, T)
	*(*float64)(unsafe.Add(a, uint32(l1))) = U
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(S, U), T)
	b = -4
	goto a
i:
	Y = base.F64_mul(g, float64(2.0222662487111665e-21))
	n = base.F64_sub(h, Y)
	Z = base.F64_sub(base.F64_mul(g, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(h, n), Y))
	aa = base.F64_sub(n, Z)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aa
	o = aa
	p = n
	q = Z
	goto c
h:
	ac = base.F64_reinterpret_i64(f&4503599627370495 | 4710765210229538816)
	ad = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(ac))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = ad
	ae = float64(1.6777216e+07)
	af = base.F64_mul(base.F64_sub(ac, ad), ae)
	ag = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(af))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_mul(base.F64_sub(af, ag), ae)
	j = c + 32
	t = 4
o:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	u = t + -1
	aj = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_eq(aj, float64(0)) != 0 {
		j = j + -8
		t = u
		goto o
	}
	m.StepsLeft = e - 1
	v = Fn7106(m, c+16, c, int32(uint32(d)>>20)+-1046, u, 1)
	a = m.M
	e = m.StepsLeft
	ah = *(*float64)(unsafe.Add(a, uint32(c)))
	if !(-1 < f) {
		*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ah)
		ak = *(*float64)(unsafe.Add(a, uint32(c)+8))
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(ak)
		b = 0 - v
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ah
	al = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = al
	b = v
	goto a
}
func Fn7129(m *base.Module, l0 float64, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, O, d, q, r, P, Q, k, l, R, s, S, T, U, t, aF int64
	var u, V int64
	var W, X, v, w, Y, n, x, Z, i, aa, ab, y, g, z, aG, o int32
	var ac, aH, ad int32
	var A, ae, B, af, C, ag, ah, aI, aJ, ai, aj, ak, D, al, am, an float64
	var ao, aK, aL, ap, aq, e, E, F, ar, aM, aN, G, aO, aP, aQ, aR float64
	var aS, aT, as, H, I, J, at, aU, aV, aW, au, av, aw, aX, aY, j float64
	var K, aZ, a0, a1, a2, a3, L, ax, N, ay, h, p, az, aA, aB, aC float64
	var aD, aE, f float64
	_, _ = aG, aH
	c = base.I64_reinterpret_f64(l1)
	O = 52
	W = base.I32_wrap_i64(int64(uint64(c)>>(uint(O)%64))) & 2047
	X = W + -1086
	d = base.I64_reinterpret_f64(l0)
	v = base.I32_wrap_i64(int64(uint64(d) >> (uint(O) % 64)))
	if uint32(v+-2047) < 4294965250 {
		goto g
	}
	if 4294967167 < uint32(X) {
		l = d
		g = 0
		goto b
	}
g:
	q = c << 1
	if uint64(q+-1) < 18437736874454810623 {
		goto h
	}
	A = float64(1)
	if d == 4607182418800017408 {
		f = A
		goto a
	}
	if q == 0 {
		f = A
		goto a
	}
	r = d << 1
	if 18437736874454810624 < uint64(r) {
		goto i
	}
	if uint64(q) < 18437736874454810625 {
		goto j
	}
i:
	m.StepsLeft = b
	return base.F64_add(l0, l1)
a:
	m.StepsLeft = b
	return f
b:
	R = -134217728
	ai = base.F64_reinterpret_i64(c & R)
	s = l + -4604531861337669632
	S = l - s&-4503599627370496
	aj = base.F64_reinterpret_i64((S + 2147483648) & -4294967296)
	z = base.I32_wrap_i64(int64(uint64(s)>>45)) & 127 << 5
	ak = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[75])))
	D = base.F64_add(base.F64_mul(aj, ak), float64(-1))
	aG = 0
	al = *(*float64)(unsafe.Add(a, _consts[76]))
	am = base.F64_mul(D, al)
	an = base.F64_mul(D, am)
	T = 52
	ao = base.F64_convert_i64_s(s >> (uint(T) % 64))
	aK = *(*float64)(unsafe.Add(a, _consts[77]))
	aL = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	ap = base.F64_add(base.F64_mul(ao, aK), aL)
	aq = base.F64_mul(ak, base.F64_sub(base.F64_reinterpret_i64(S), aj))
	e = base.F64_add(D, aq)
	E = base.F64_add(ap, e)
	F = base.F64_add(an, E)
	ar = base.F64_mul(al, e)
	aM = *(*float64)(unsafe.Add(a, _consts[79]))
	aN = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
	G = base.F64_mul(e, ar)
	aO = *(*float64)(unsafe.Add(a, _consts[81]))
	aP = *(*float64)(unsafe.Add(a, _consts[82]))
	aQ = *(*float64)(unsafe.Add(a, _consts[83]))
	aR = *(*float64)(unsafe.Add(a, _consts[84]))
	aS = *(*float64)(unsafe.Add(a, _consts[85]))
	aT = *(*float64)(unsafe.Add(a, _consts[86]))
	as = base.F64_add(base.F64_add(base.F64_add(an, base.F64_sub(E, F)), base.F64_add(base.F64_mul(aq, base.F64_add(am, ar)), base.F64_add(base.F64_add(base.F64_mul(ao, aM), aN), base.F64_add(e, base.F64_sub(ap, E))))), base.F64_mul(base.F64_mul(e, G), base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(e, aO), aP)), base.F64_add(base.F64_mul(e, aQ), aR))), base.F64_add(base.F64_mul(e, aS), aT))))
	H = base.F64_add(F, as)
	I = base.F64_reinterpret_i64(base.I64_reinterpret_f64(H) & R)
	J = base.F64_mul(ai, I)
	U = base.I64_reinterpret_f64(J)
	o = base.I32_wrap_i64(int64(uint64(U)>>(uint(T)%64))) & 2047
	if uint32(o+-969) < 63 {
		ac = o
		goto e
	}
	if 968 < uint32(o) {
		goto k
	}
	if g != 0 {
		goto l
	}
	at = float64(1)
m:
	m.StepsLeft = b
	return at
h:
	if uint64(d<<1+-1) < 18437736874454810623 {
		goto n
	}
	B = base.F64_mul(l0, l0)
	if -1 < d {
		C = B
		goto o
	}
	w = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(w) < 1023 {
		n = 0
		goto c
	}
	if 1075 < uint32(w) {
		n = 2
		goto c
	}
	P = int64(1) << (uint(base.I64_extend_i32_u(1075-w)) % 64)
	if (P+-1)&c != 0 {
		n = 0
		goto c
	}
	if P&c == 0 {
		goto p
	}
	Y = 1
q:
	n = Y
c:
	if n == 1 {
		goto r
	}
	af = B
s:
	C = af
o:
	if -1 < c {
		f = C
		goto a
	}
	m.StepsLeft = b
	return base.F64_div(float64(1), C)
j:
	if r == 9214364837600034816 {
		f = A
		goto a
	}
	if base.B2i32(uint64(r) < 9214364837600034816)^base.B2i32(c < 0) != 0 {
		goto t
	}
	ae = base.F64_mul(l1, l1)
u:
	m.StepsLeft = b
	return ae
t:
	ae = float64(0)
	goto u
n:
	if -1 < d {
		k = d
		ab = v
		y = 0
		goto f
	}
	x = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(x) < 1023 {
		i = 0
		goto d
	}
	if 1075 < uint32(x) {
		i = 2
		goto d
	}
	Q = int64(1) << (uint(base.I64_extend_i32_u(1075-x)) % 64)
	if (Q+-1)&c != 0 {
		i = 0
		goto d
	}
	if Q&c == 0 {
		goto v
	}
	Z = 1
w:
	i = Z
d:
	if i != 0 {
		goto x
	}
	ag = base.F64_sub(l0, l0)
	m.StepsLeft = b
	return base.F64_div(ag, ag)
p:
	Y = 2
	goto q
r:
	af = base.F64_neg(B)
	goto s
f:
	if 4294967167 < uint32(X) {
		goto y
	}
	ah = float64(1)
	if k == 4607182418800017408 {
		f = ah
		goto a
	}
	if uint32(W) < 958 {
		f = ah
		goto a
	}
	if base.B2i32(c < 0) == base.B2i32(4607182418800017408 < uint64(k)) {
		goto z
	}
	m.StepsLeft = b - 1
	aI = Fn7112(m, 0, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aI
x:
	if i == 1 {
		goto A
	}
	aa = 0
B:
	k = base.I64_reinterpret_f64(l0) & 9223372036854775807
	ab = v & 2047
	y = aa
	goto f
v:
	Z = 2
	goto w
A:
	aa = 262144
	goto B
y:
	if ab != 0 {
		l = k
		g = y
		goto b
	}
	l = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 + -234187180623265792
	g = y
	goto b
z:
	m.StepsLeft = b - 1
	aJ = Fn7112(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aJ
e:
	aH = 0
	aW = *(*float64)(unsafe.Add(a, _consts[87]))
	au = *(*float64)(unsafe.Add(a, _consts[88]))
	av = base.F64_add(base.F64_mul(J, aW), au)
	aw = base.F64_sub(av, au)
	aX = *(*float64)(unsafe.Add(a, _consts[89]))
	aY = *(*float64)(unsafe.Add(a, _consts[90]))
	j = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ai), I), base.F64_mul(l1, base.F64_add(base.F64_add(as, base.F64_sub(F, H)), base.F64_sub(H, I)))), base.F64_add(base.F64_mul(aw, aX), base.F64_add(base.F64_mul(aw, aY), J)))
	K = base.F64_mul(j, j)
	aZ = *(*float64)(unsafe.Add(a, _consts[91]))
	a0 = *(*float64)(unsafe.Add(a, _consts[92]))
	a1 = *(*float64)(unsafe.Add(a, _consts[93]))
	a2 = *(*float64)(unsafe.Add(a, _consts[94]))
	t = base.I64_reinterpret_f64(av)
	ad = base.I32_wrap_i64(t) << 4 & 2032
	a3 = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
	L = base.F64_add(base.F64_mul(base.F64_mul(K, K), base.F64_add(base.F64_mul(j, aZ), a0)), base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(j, a1), a2)), base.F64_add(a3, j)))
	aF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[96])))
	u = aF + (t+base.I64_extend_i32_u(g))<<45
	if ac != 0 {
		goto C
	}
	if t&2147483648 != 0 {
		goto D
	}
	ax = base.F64_reinterpret_i64(u + -4544132024016830464)
	aD = base.F64_mul(base.F64_add(base.F64_mul(ax, L), ax), float64(5.486124068793689e+303))
E:
	m.StepsLeft = b
	return aD
k:
	if uint32(o) < 1033 {
		ac = 0
		goto e
	}
	if -1 < U {
		goto F
	}
	m.StepsLeft = b - 1
	aU = Fn7112(m, g, float64(1.2882297539194267e-231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aU
l:
	at = float64(-1)
	goto m
F:
	m.StepsLeft = b - 1
	aV = Fn7112(m, g, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aV
C:
	aE = base.F64_reinterpret_i64(u)
	f = base.F64_add(base.F64_mul(aE, L), aE)
	goto a
D:
	V = u + 4602678819172646912
	N = base.F64_reinterpret_i64(V)
	ay = base.F64_mul(N, L)
	h = base.F64_add(ay, N)
	if base.F64_lt(base.F64_abs(h), float64(1)) == 0 {
		aC = h
		goto G
	}
	if base.F64_lt(h, float64(0)) != 0 {
		goto H
	}
	p = float64(1)
I:
	az = base.F64_add(h, p)
	aA = base.F64_sub(base.F64_add(az, base.F64_add(base.F64_add(ay, base.F64_sub(N, h)), base.F64_add(h, base.F64_sub(p, az)))), p)
	if base.F64_eq(aA, float64(0)) != 0 {
		goto J
	}
	aB = aA
K:
	aC = aB
G:
	aD = base.F64_mul(aC, float64(2.2250738585072014e-308))
	goto E
H:
	p = float64(-1)
	goto I
J:
	aB = base.F64_reinterpret_i64(V & int64(-9223372036854775807-1))
	goto K
}
