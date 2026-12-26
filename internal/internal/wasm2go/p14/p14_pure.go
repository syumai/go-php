package p14

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p8"
	"unsafe"
)

func Fn50(m *base.Module) int32 {
	return 0
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a9, c, P, y, Q, ba, R, z, S, q, r, bb, T, bc, bd, U int32
	var A, V, B, C, d, W, be, bf, s, bg, bh, bi, bj, e, X, Y int32
	var t, Z, aa, ab, ac, ad, ae, af, bk, D, bl, ag, ah, ai, bm, bn int32
	var bo, bp, aj, bq, ak, al, am, an, br, bs, bt, bu, bv, E, bw, k int32
	var bx, by, ao, F, bz, ap, bA, aq, bB, bC, G, ar, bD, as, at, au int32
	var av, bE, bF, bG, bH, bI, bJ, bK, l, h, aw, ax, ay, az, aA, f int32
	var H, i, u, aB, aC, aD, bL, aE, aF, aG, I, aH, aI, aJ, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, g, aK, bU, aL, aM, aN, bV, aO, aP, bW int32
	var bX, aQ, bY, n, aR, J, aS, aT, K, j, bZ, L, b0, b1, b2, N int32
	var b3, v, b4, b5, w, b6, b7, b8, b9, aU, aV, aW, aX, ca, cb, cc int32
	var cd, aY, aZ, a0, ce, cf, cg, ch, a1, a2, ci, cj, ck, cl, a3, a4 int32
	var cm, cn, co, cp, cq, cr, cs, ct, a5, a6, cu, o, cv, cw, cx, cy int32
	var cz, cA, cB, a7, cC, a8, cD, cE, cF, cG, cH, O, cI, cJ, x, cK int32
	var cL, cM, cN, cO, p, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0 int64
	_, _ = bO, cQ
	a9 = m.G0
	c = a9 - 192
	m.G0 = c
	P = l2 + 88
	y = *(*int32)(unsafe.Add(a, uint32(P)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y+(Q|ba)<<2)))
	if R == -1 {
		goto h
	}
	z = R + y
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S == l1 {
		B = z
		goto i
	}
	q = z
	r = S
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(bb != Q) != 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T != bc {
		goto j
	}
	m.StepsLeft = b - 1
	bd = Fn6404(m, r+16, l1+16, T)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		B = q
		goto i
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if U == -1 {
		goto h
	}
	A = U + y
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if V != l1 {
		q = A
		r = V
		goto t
	}
	B = A
i:
	C = B
u:
	if C != 0 {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cq == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+280))
	*(*int32)(unsafe.Add(a, uint32(l2)+280)) = cr + 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cs&64 == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ct | 16
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = a5 + 1
	a6 = a5 * 24
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	o = a6 + cu
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(o))) = l0
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cv&64 != 0 {
		goto w
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = cw & -17
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cx&64 == 0 {
		goto x
	}
y:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cz == 0 {
		cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		m.StepsLeft = b - 1
		cB = Fn4387(m, l1+16, cA)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cB
	}
w:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l1
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = a7
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	a8 = (a7 | cC) << 2
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	cE = *(*int32)(unsafe.Add(a, uint32(a8+cD)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	*(*int32)(unsafe.Add(a, uint32(cF+a8))) = a6
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = cG + 1
c:
	m.G0 = c + 192
	m.StepsLeft = b
	return
z:
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cV
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8529011, c+32)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if cH&2 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if O == 0 {
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if cI == 0 {
		goto A
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if cJ != 0 {
		goto d
	}
	x = 2
m:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cK&33554431 != 0 {
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cS&33554431 != 0 {
		goto z
	}
e:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cT != l2 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cU & -268435457
	goto c
h:
	C = 0
	goto u
v:
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W&12 != 0 {
		goto C
	}
	s = W
D:
	if s&32 == 0 {
		goto E
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = co
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8527702, c+160)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = be | 8
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = bf
	goto D
E:
	if s&4 != 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	if bh&1 == 0 {
		goto F
	}
	e = s
G:
	X = 16
	Y = e & X
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = t & X
	if Y == Z {
		goto H
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c+148))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+144))) = cl
	if Z != 0 {
		goto I
	}
	a3 = 8581663
J:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ck
	if Y != 0 {
		goto K
	}
	a4 = 8581663
L:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a4
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8527164, c+128)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = bj
	goto G
H:
	aa = 0
	ab = 128
	ac = t & ab
	ad = e & ab
	if base.B2i32(e&64 == aa)&base.B2i32(ac != ad) == aa {
		goto M
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c+116))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+112))) = ch
	if ac != 0 {
		goto N
	}
	a1 = 8391889
O:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cg
	if ad != 0 {
		goto P
	}
	a2 = 8391889
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a2
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8528164, c+96)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ae = t & 7168
	if ae == 0 {
		goto n
	}
	if e&512 == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if af == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bk == 0 {
		goto n
	}
o:
	D = e & 7168
	if D != 0 {
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e&7<<2)+uint32(_consts[0])))
	ag = bl
S:
	if uint32(ag) < uint32(ae) {
		goto T
	}
n:
	ah = 7
	if uint32(t&ah) <= uint32(e&ah) {
		goto U
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aU = e & 1
	if aU != 0 {
		goto V
	}
	aV = 8440463
W:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if e&4 != 0 {
		goto X
	}
	aW = 8503795
Y:
	if aU != 0 {
		goto Z
	}
	aX = aW
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8429337, c)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if D != 0 {
		goto ab
	}
	aY = 8595725
ac:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cb
	if e&2048 != 0 {
		goto ad
	}
	aZ = 8502274
ae:
	if e&4096 != 0 {
		goto af
	}
	a0 = aZ
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a0
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8429394, c - -64)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ag = D
	goto S
U:
	if e&528 == 0 {
		goto ah
	}
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bJ == 0 {
		goto aj
	}
ak:
	l = 0
	h = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 2 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aw != 0 {
		goto am
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aA == az {
		goto b
	}
	f = az
	H = aA
an:
	i = *(*int32)(unsafe.Add(a, uint32(H+l)))
	if i == 0 {
		g = f
		aK = H
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if u&268435456 == 0 {
		I = u
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aB&512 == 0 {
		goto ao
	}
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aD == 0 {
		goto aq
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aD+h<<2)))
	aE = base.B2i32(bL != 0)
ar:
	aF = aE
as:
	if aF == 0 {
		I = u
		goto q
	}
	aG = u & -268435457
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aG
	I = aG
q:
	if f == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aH != 0 {
		goto at
	}
	aI = f
au:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aJ&4 != 0 {
		goto av
	}
	if aJ&32 == 0 {
		goto aw
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bR
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8574735, c+48)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ai = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bm != 0 {
		k = ai
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bn == 0 {
		k = ai
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo != -1 {
		k = 1
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = bp<<(uint(aj)%32) + 32
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ak = 1
	al = bq + ak
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = al
	am = al << (uint(aj) % 32)
	an = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if br == ak {
		goto ax
	}
	m.StepsLeft = b - 1
	bu = Fn4874(m, an, am)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	E = bu
ay:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = E
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(E+(bw-32)&-16)+8)) = 4294967296
	k = 1
f:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = by - 32
	F = bx + ao&-16
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if bz == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bA - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn4546(m, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
r:
	G = int32(uint32(ao) >> 4)
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar != -1 {
		goto az
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(bF+G<<4)+8)) = base.B2i32(bG&33554431 == 0)
	if k != 0 {
		goto s
	}
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
s:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bI & -513
	goto ai
ax:
	m.StepsLeft = b - 1
	bs = Fn4879(m, an, am)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt == 0 {
		E = bs
		goto ay
	}
a:
	m.StepsLeft = b
	return
az:
	if k == 0 {
		as = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		at = as + G<<4
		au = (ar - 32) & -16
		av = as + au
		cZ = *(*int64)(unsafe.Add(a, uint32(av)+8))
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = cZ
		c0 = *(*int64)(unsafe.Add(a, uint32(av)))
		*(*int64)(unsafe.Add(a, uint32(at))) = c0
		bE = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		*(*int32)(unsafe.Add(a, uint32(bE+au)+8)) = 0
		goto aA
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(bD+G<<4)+8)) = 0
	goto s
aj:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bK == 0 {
		goto l
	}
	goto ak
b:
	l = l + 4
	h = h + 1
	goto al
p:
	if g == 0 {
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bU&64 != 0 {
		goto aB
	}
	aQ = aK
aC:
	if aQ == 0 {
		goto aD
	}
aE:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b0 == 1 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if N != 0 {
		goto aG
	}
aH:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if v == 0 {
		w = g
		goto g
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if b4&64 != 0 {
		w = g
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b5 + 1
	w = g
g:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b6+l))) = w
	goto b
am:
	ax = *(*int32)(unsafe.Add(a, uint32(aw+l)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ay != 0 {
		f = ax
		H = ay
		goto an
	}
	g = ax
	aK = 0
	goto p
ao:
	aC = 0
	if base.B2i32(h == aC)|base.B2i32(aB&128 == aC) != 0 {
		aE = 1
		goto ar
	}
	goto ap
aq:
	aF = 0
	goto as
at:
	aI = aH
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I | 8
	goto b
aw:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	bO = Fn353(m, i, bM, f, bN, l2, 0, 124)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
aB:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL&512 == 0 {
		goto aI
	}
aJ:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aN == 0 {
		goto aK
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aN+h<<2)))
	aO = base.B2i32(bV != 0)
aL:
	aP = aO
aM:
	if aP != 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = bW | 16
	bX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aQ = bX
	goto aC
aI:
	aM = 0
	if base.B2i32(h == aM)|base.B2i32(aL&128 == aM) != 0 {
		aO = 1
		goto aL
	}
	goto aJ
aK:
	aP = 0
	goto aM
aD:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+280))
	*(*int32)(unsafe.Add(a, uint32(l2)+280)) = bY + 1
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 8 <= uint32(aR-J) {
		goto aN
	}
	aS = 24
	aT = aR - n
	if uint32(aT) <= uint32(aS) {
		goto aO
	}
	K = aT
aP:
	m.StepsLeft = b - 1
	j = Fn4873(m, K)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + K
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 24
	L = j + 16
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	goto aE
aN:
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 8
	L = J
	goto aQ
aO:
	K = aS
	goto aP
aF:
	m.StepsLeft = b - 1
	b1 = Fn354(m, g, l2)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	w = b1
	goto g
aG:
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = b3 + 1
	goto aH
V:
	aV = 8595725
	goto W
X:
	aW = 8480714
	goto Y
Z:
	aX = 8518868
	goto aa
ab:
	aY = 8440463
	goto ac
ad:
	aZ = 8570016
	goto ae
af:
	a0 = 8570003
	goto ag
N:
	a1 = 8392012
	goto O
P:
	a2 = 8392012
	goto Q
I:
	a3 = 8581667
	goto J
K:
	a4 = 8581667
	goto L
x:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cy + 1
	goto y
d:
	x = 0
	goto m
A:
	x = 1
	goto m
B:
	m.StepsLeft = b - 1
	cL = Fn356(m, l0, d, x, 1, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != -1 {
		goto e
	}
	m.StepsLeft = b - 1
	cN = Fn357(m, l2)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn4864(m)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = p
	m.StepsLeft = b - 1
	cQ = Fn4451(m, cN, c+176)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn4366(m, ah, ai, 8528946, c+32)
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
	q = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = Fn4873(m, C)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[1])) = g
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
	Fn4366(m, W, X, 8574952, c+80)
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
	Fn4366(m, ae, ad, 8529089, c+48)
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
	Fn4366(m, ac, ab, 8529150, c - -64)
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
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = Fn4873(m, G)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[1])) = h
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
	u = *(*int32)(unsafe.Add(a, _consts[1]))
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
	j = Fn4873(m, J)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[1])) = j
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
	L = Fn377(m, d, l1, i, l3)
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
	Fn378(m, d, l1, i, l3, L)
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
	v = *(*int32)(unsafe.Add(a, _consts[1]))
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
	l = Fn4873(m, P)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[1])) = l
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
	az = 8440463
ab:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if e&4 != 0 {
		goto ac
	}
	aA = 8503795
ad:
	if ay != 0 {
		goto ae
	}
	aB = aA
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aB
	m.StepsLeft = b - 1
	Fn4366(m, ax, aw, 8429455, c)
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
	az = 8595725
	goto ab
ac:
	aA = 8480714
	goto ad
ae:
	aB = 8518868
	goto af
S:
	m.StepsLeft = b - 1
	bE = Fn357(m, l4)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn4864(m)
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
	bJ = Fn4451(m, bE, c+96)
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
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, cQ, d, cR, q, cS, R, cT, cU, cV, e, r, h, cW, S, cX int32
	var T, cY, bc, U, cZ, ap, s, bd, be, bf, bg, aq, bh, bi, bj, ar int32
	var bk, bl, c0, F, bm, as, bn, i, c1, V, c2, W, c3, bo, X, c4 int32
	var at, t, bp, bq, br, bs, au, bt, bu, bv, av, bw, bx, c5, G, by int32
	var c6, c7, c8, c9, bz, bA, da, Y, db, dc, bB, dd, de, aw, Z, H int32
	var bC, ax, bD, bE, ay, u, df, bF, aa, az, bG, bH, dg, dh, di, I int32
	var v, aA, dj, bI, aB, bJ, bK, bL, aC, bM, bN, bO, J, bP, aD, bQ int32
	var aE, K, L, aF, dk, dl, bR, bS, bT, ab, ac, dm, dn, do, bU, aG int32
	var bV, aH, N, O, aI, dp, dq, bW, bX, bY, ad, ae, dr, ds, dt, bZ int32
	var du, b0, b1, dv, dw, aJ, k, n, o, p, dx, b2, b3, aK, aL, aM int32
	var aN, dy, dz, b4, b5, aO, dA, dB, b6, w, x, y, z, aP, dC, b7 int32
	var dD, dE, dF, dG, dH, b8, b9, ca, cb, cc, cd, ce, dI, dJ, dK, dL int32
	var dM, cf, dN, cg, ch, dO, dP, dQ, A, l, B, C, dR, dS, dT, f int32
	var dU, c, dV, aQ, dW, dX, dY, ci, dZ, cj, ck, af, cl, ag, d0, aR int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, cm, cn, ec, co, ed int32
	var ee, ef, eg, eh, ei, ej, cp, cq, ek, el, aS, em, cr, aT, aU, aV int32
	var aW, en, cs, ct, cu, cv, eo, ah, aX, aY, ep, ai, aZ, a0, cw, P int32
	var a1, a2, eq, er, cx, es, cy, a3, a4, et, eu, ev, ew, g, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, aj, ak int32
	var cz, eN, cA, eO, eP, al, j, eQ, am, eR, an, eS, cB, ao, eT, a5 int32
	var D, cC, cD, cE, cF, a6, cG, cH, cI, a7, cJ, cK, eU, Q, cL, eV int32
	var eW, cM, eX, cN, cO, eY, eZ, e0, cP int32
	var a8, E, e1, a9, ba, e2, e3, e4, e5 int64
	_, _, _, _ = d1, d5, ee, ei
	bb = 0
	a8 = 0
	cQ = m.G0
	d = cQ - 160
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = a8
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = a8
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = a8
	cR = base.B2i32(l3 == 1)
	if l3 == 1 {
		goto C
	}
	q = 2
D:
	cS = *(*int32)(unsafe.Add(a, _consts[2]))
	if l2 != 0 {
		goto E
	}
	R = cS
F:
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	cU = *(*int32)(unsafe.Add(a, _consts[4]))
	cV = *(*int32)(unsafe.Add(a, _consts[5]))
	e = l1
	r = bb
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		cP = bb
		goto p
	}
	if h&3 == 0 {
		s = h
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cW == 0 {
		goto G
	}
	S = h + 1
	if S&3 == 0 {
		s = S
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cX == 0 {
		F = S
		goto g
	}
	T = h + 2
	if T&3 == 0 {
		s = T
		goto f
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cY == 0 {
		F = T
		goto g
	}
	bc = 3
	U = h + bc
	if U&bc == 0 {
		s = U
		goto f
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cZ == 0 {
		F = U
		goto g
	}
	ap = h + 4
	if ap&3 != 0 {
		F = ap
		goto g
	}
	s = ap
f:
	bd = s - 5
	be = s - 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 4
	bg = bd + bf
	aq = be + bf
	bh = *(*int32)(unsafe.Add(a, uint32(aq)))
	bi = -2139062144
	if (16843008-bh|bh)&bi == bi {
		bd = bg
		be = aq
		goto H
	}
	bj = bg
	ar = aq
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	bl = bj + bk
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if c0 != 0 {
		bj = bl
		ar = ar + bk
		goto I
	}
	F = bl
g:
	bm = F - h
J:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if i != 0 {
		goto K
	}
	bz = bn
	bA = h
L:
	da = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Y = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, bA, bm, 1)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if l3 != 2 {
		goto M
	}
	bB = bn
N:
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if dd != 1 {
		az = 0
		goto q
	}
	de = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = de << 2
	Z = (aw + 7) & -8
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(Z) <= uint32(bC-ax) {
		goto O
	}
	bD = Z + 16
	bE = bC - H
	if uint32(bE) < uint32(bD) {
		goto P
	}
	ay = bE
Q:
	m.StepsLeft = b - 1
	u = Fn4873(m, ay)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = u + ay
	bF = u + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = bF + Z
	aa = bF
R:
	if aw == 0 {
		az = aa
		goto q
	}
	base.MemoryFill(m, aa, int32(0), aw)
	az = aa
q:
	E = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bG = base.I32_wrap_i64(E)
	if bG == 0 {
		goto S
	}
	if E&7 != 0 {
		I = bG
		ba = E
		goto r
	}
	bH = 0
	if base.B2i32(l0 == bH)|base.B2i32(E == 2048) == bH {
		goto T
	}
	a9 = E
U:
	I = base.I32_wrap_i64(a9) | 1
	ba = a9
r:
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto V
	}
	bZ = 8595725
	if l0 != 0 {
		goto W
	}
	b0 = bZ
	b1 = bZ
X:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dv
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = b0
	m.StepsLeft = b - 1
	Fn4365(m, 32, 8574170, d+80)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aJ = 0
	k = I
	n = aJ
	o = aJ
	p = aJ
s:
	if l0 != 0 {
		goto Y
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if dG&64 == 0 {
		goto Z
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if dH&16 == 0 {
		A = k
		l = n
		B = o
		C = p
		goto c
	}
	b8 = 8595725
	b9 = k
	ca = b8
	cb = n
	cc = o
	cd = p
	ce = b8
aa:
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dI
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ce
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ca
	m.StepsLeft = b - 1
	Fn4365(m, q, 8411520, d+32)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	A = b9
	l = cb
	B = cc
	C = cd
c:
	m.StepsLeft = b - 1
	dR = Fn4626(m, Y, cR)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	f = m.T0[dT].(func(*base.Module, int32) int32)(m, dR)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4825(m, 92)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cV
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = as
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aQ
	e2 = int64(uint64(ba) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(e2)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cT & base.B2i32(cU != -1)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dW)
	e3 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(d)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = e5
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = c
	m.StepsLeft = b - 1
	dX = Fn4436(m, R, f, d+144)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		goto ab
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ck != 0 {
		goto ac
	}
ad:
	aS = 0
	em = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = em + int32(uint32(cr)>>14)&1
	if base.B2i32(l == aS)|base.B2i32(aT == aS) == aS {
		goto ae
	}
	if l == 0 {
		goto t
	}
af:
	cu = aT + 1
	m.StepsLeft = b - 1
	cv = Fn4825(m, cu*20)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cv + 20
	ah = 0
	aX = cv
	aY = l - 16
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == cu {
		goto t
	}
	m.StepsLeft = b - 1
	Fn728(m, aX, aY, base.B2i32(ah == 0))
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ah = ah + 1
	aX = aX + 20
	aY = aY + 16
	goto ag
C:
	q = 32
	goto D
E:
	R = l2
	goto F
p:
	m.G0 = d + 160
	m.StepsLeft = b
	return cP
u:
	cP = -1
	goto p
v:
	m.StepsLeft = b - 1
	Fn731(m, l1, r, R)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto u
h:
	al = e
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	if j == 0 {
		goto v
	}
	if j&3 == 0 {
		D = j
		goto i
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eQ == 0 {
		goto ai
	}
	am = j + 1
	if am&3 == 0 {
		D = am
		goto i
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if eR == 0 {
		Q = am
		goto j
	}
	an = j + 2
	if an&3 == 0 {
		D = an
		goto i
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if eS == 0 {
		Q = an
		goto j
	}
	cB = 3
	ao = j + cB
	if ao&cB == 0 {
		D = ao
		goto i
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if eT == 0 {
		Q = ao
		goto j
	}
	a5 = j + 4
	if a5&3 != 0 {
		Q = a5
		goto j
	}
	D = a5
i:
	cC = D - 5
	cD = D - 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = 4
	cF = cC + cE
	a6 = cD + cE
	cG = *(*int32)(unsafe.Add(a, uint32(a6)))
	cH = -2139062144
	if (16843008-cG|cG)&cH == cH {
		cC = cF
		cD = a6
		goto aj
	}
	cI = cF
	a7 = a6
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = 1
	cK = cI + cJ
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if eU != 0 {
		cI = cK
		a7 = a7 + cJ
		goto ak
	}
	Q = cK
j:
	cL = Q - j
al:
	m.StepsLeft = b - 1
	eV = Fn4401(m, R, j, cL)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		goto am
	}
an:
	al = al + 32
	goto ah
ao:
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto h
G:
	bm = 0
	goto J
K:
	if i&3 == 0 {
		t = i
		goto k
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if c1 == 0 {
		goto ap
	}
	V = i + 1
	if V&3 == 0 {
		t = V
		goto k
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if c2 == 0 {
		G = V
		goto l
	}
	W = i + 2
	if W&3 == 0 {
		t = W
		goto k
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if c3 == 0 {
		G = W
		goto l
	}
	bo = 3
	X = i + bo
	if X&bo == 0 {
		t = X
		goto k
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if c4 == 0 {
		G = X
		goto l
	}
	at = i + 4
	if at&3 != 0 {
		G = at
		goto l
	}
	t = at
k:
	bp = t - 5
	bq = t - 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 4
	bs = bp + br
	au = bq + br
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	bu = -2139062144
	if (16843008-bt|bt)&bu == bu {
		bp = bs
		bq = au
		goto aq
	}
	bv = bs
	av = au
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 1
	bx = bv + bw
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if c5 != 0 {
		bv = bx
		av = av + bw
		goto ar
	}
	G = bx
l:
	by = G - i
as:
	c6 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	c7 = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, i, by, 1)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = c7
	bA = c9
	goto L
ap:
	by = 0
	goto as
a:
	m.StepsLeft = b
	return 0
M:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bB = dc
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + ax
	aa = ax
	goto R
P:
	ay = bD
	goto Q
S:
	I = 1
	ba = E
	goto r
T:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = dh
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = dg
	m.StepsLeft = b - 1
	Fn4365(m, q, 8480437, d+112)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	a9 = e1
	goto U
w:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = J
	m.StepsLeft = b - 1
	Fn4367(m, 16, 8484837, d+96)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(v+aA<<4)+8))
	bI = dj & 134217728
	aB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aB&100663296 != 0 {
		goto at
	}
	bJ = I
au:
	bK = int32(uint32(bI)>>13) | bJ
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if bL == -1 {
		goto av
	}
	aC = bL
aw:
	bM = v + 16
	bN = bI<<4>>31 + aA
	if aB&33554431 == 0 {
		k = bK
		n = bM
		o = bN
		p = aC
		goto s
	}
	bO = 0
	if base.B2i32(aB&16777216 == bO)|l0 == bO {
		goto ax
	}
ay:
	k = bK | 8192
	n = bM
	o = bN
	p = aC
	goto s
at:
	bJ = I | 4096
	goto au
av:
	aC = aA
	goto aw
ax:
	J = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bP = 8475642
	aD = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bQ == aD {
		ab = bP
		ac = aD
		goto n
	}
	aE = J + 1
	K = bP
	L = bQ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aF == 0 {
		goto aA
	}
	if L == aF {
		goto x
	}
	m.StepsLeft = b - 1
	dk = Fn6322(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dl = Fn6322(m, aF)
	a = m.M
	b = m.StepsLeft
	if dk == dl {
		goto x
	}
	ab = K
	ac = L
n:
	m.StepsLeft = b - 1
	dm = Fn6322(m, ac)
	a = m.M
	b = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	m.StepsLeft = b - 1
	do = Fn6322(m, dn)
	a = m.M
	b = m.StepsLeft
	if dm-do == 0 {
		goto w
	}
	bU = 8404738
	aG = 0
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bV == aG {
		ad = bU
		ae = aG
		goto o
	}
	aH = J + 1
	N = bU
	O = bV
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aI == 0 {
		goto aC
	}
	if O == aI {
		goto y
	}
	m.StepsLeft = b - 1
	dp = Fn6322(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dq = Fn6322(m, aI)
	a = m.M
	b = m.StepsLeft
	if dp == dq {
		goto y
	}
	ad = N
	ae = O
o:
	m.StepsLeft = b - 1
	dr = Fn6322(m, ae)
	a = m.M
	b = m.StepsLeft
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	m.StepsLeft = b - 1
	dt = Fn6322(m, ds)
	a = m.M
	b = m.StepsLeft
	if dr-dt == 0 {
		goto w
	}
	goto ay
aD:
	ab = bS
	ac = aD
	goto n
aA:
	ab = K
	ac = L
	goto n
x:
	bR = 1
	bS = K + bR
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bT != 0 {
		aE = aE + bR
		K = bS
		L = bT
		goto az
	}
	goto aD
aE:
	ad = bX
	ae = aG
	goto o
aC:
	ad = N
	ae = O
	goto o
y:
	bW = 1
	bX = N + bW
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bY != 0 {
		aH = aH + bW
		N = bX
		O = bY
		goto aB
	}
	goto aE
W:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b0 = du + 16
	b1 = 8560662
	goto X
z:
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	m.StepsLeft = b - 1
	Fn4365(m, q, 8451399, d)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto v
aF:
	if as != 0 {
		A = w
		l = x
		B = y
		C = z
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cg = dN + 16
	ch = 8560662
	goto z
Z:
	if as != 0 {
		A = k
		l = n
		B = o
		C = p
		goto c
	}
	cf = 8595725
	cg = cf
	ch = cf
	goto z
aG:
	if aP&1 == 0 {
		goto aF
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dL
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dK
	m.StepsLeft = b - 1
	Fn4365(m, q, 8574339, d+48)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto u
Y:
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if dx != 10 {
		w = k
		x = n
		y = o
		z = p
		goto A
	}
	b2 = Y + 16
	b3 = 8471010
	if b2 == b3 {
		goto aH
	}
	aK = b2
	aL = b3
	aM = 10
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM == 0 {
		goto aJ
	}
	aN = 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[9]))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[9]))))
	if b4 == b5 {
		aK = aK + aN
		aL = aL + aN
		aM = aM - aN
		goto aI
	}
	aO = b4 - b5
B:
	if aO|k&8192 != 0 {
		w = k
		x = n
		y = o
		z = p
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dA
	m.StepsLeft = b - 1
	Fn4365(m, 32, 8483861, d - -64)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	b6 = 0
	w = k | 8192
	x = 8663280
	y = b6
	z = b6
A:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if dC&64 == 0 {
		goto aG
	}
	if aP&1 != 0 {
		goto aK
	}
	b7 = 80
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aP | b7
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if dD&16 == 0 {
		A = w
		l = x
		B = y
		C = z
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dE&1 != 0 {
		A = w
		l = x
		B = y
		C = z
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b9 = w
	ca = dF + 16
	cb = x
	cc = y
	cd = z
	ce = 8560662
	goto aa
aH:
	aO = 0
	goto B
aJ:
	aO = 0
	goto B
aK:
	b7 = 16
	goto aL
ab:
	m.StepsLeft = b - 1
	Fn6429(m, c)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ci&64 != 0 {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = dZ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		goto h
	}
	if ci&128 == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn6429(m, f)
	a = m.M
	b = m.StepsLeft
	goto h
ac:
	af = ck
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if cl == 0 {
		eh = *(*int32)(unsafe.Add(a, _consts[10]))
		ei = 11204876
		ej = *(*int32)(unsafe.Add(a, _consts[11]))
		cp = 2
		cq = 0
		*(*int32)(unsafe.Add(a, uint32(eh+ej<<(uint(cp)%32)))) = cq
		ek = *(*int32)(unsafe.Add(a, _consts[12]))
		el = *(*int32)(unsafe.Add(a, _consts[11]))
		*(*int32)(unsafe.Add(a, uint32(ek+el<<(uint(cp)%32)))) = cq
		goto ad
	}
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	d0 = *(*int32)(unsafe.Add(a, _consts[13]))
	if ag == d0 {
		goto aN
	}
	cm = ag
	cn = cl
aO:
	ec = *(*int32)(unsafe.Add(a, _consts[10]))
	co = 2
	*(*int32)(unsafe.Add(a, uint32(ec+cm<<(uint(co)%32)))) = cn
	ed = *(*int32)(unsafe.Add(a, _consts[12]))
	ee = 11204876
	ef = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(ed+ef<<(uint(co)%32)))) = c
	eg = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = eg + 1
	af = af + 8
	goto aM
aN:
	if ag != 0 {
		goto aP
	}
	aR = 8
aQ:
	*(*int32)(unsafe.Add(a, _consts[13])) = aR
	d1 = 11204884
	d2 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	d3 = Fn4879(m, d2, aR<<2|4)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = d3
	d5 = 11204888
	d6 = *(*int32)(unsafe.Add(a, _consts[12]))
	d7 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	d8 = Fn4879(m, d6, d7<<2+4)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = d8
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	eb = *(*int32)(unsafe.Add(a, _consts[11]))
	cm = eb
	cn = ea
	goto aO
aP:
	aR = ag << 1
	goto aQ
t:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ai)
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(ai)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aZ == ai {
		goto m
	}
	a0 = 12
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(a0) <= uint32(cw) {
		goto aR
	}
	P = cw
aS:
	a1 = aZ + 8
	a2 = ai
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 != P<<1 {
		goto aU
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if es&64 == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aZ+P*20)+8))
	if cy&100663296 == 0 {
		goto m
	}
	a3 = P<<1 + 2
	a4 = a0 - P
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(int64(et) | int64(int32(uint32(cy)>>19)&192<<(uint(a3)%32)))
	a3 = a3 + 2
	a4 = a4 - 1
	goto aV
ae:
	aU = aT
	aV = l + 8
	aW = cr
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU == 0 {
		goto af
	}
	en = *(*int32)(unsafe.Add(a, uint32(aV)))
	if en&33554431 != 0 {
		goto aX
	}
	ct = aW
aY:
	aU = aU - 1
	aV = aV + 16
	aW = ct
	goto aW
aX:
	cs = aW | 256
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cs
	ct = cs
	goto aY
aZ:
	if l0 != 0 {
		goto a0
	}
a1:
	aj = r + 1
	ak = e + 32
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cz&64 != 0 {
		e = ak
		r = aj
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	cA = eN - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		e = ak
		r = aj
		goto e
	}
	if cz&128 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	e = ak
	r = aj
	goto e
m:
	goto aZ
aR:
	P = a0
	goto aS
aU:
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	er = *(*int32)(unsafe.Add(a, uint32(a1)))
	cx = a2 + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(int64(eq) | int64(int32(uint32(er)>>19)&192<<(uint(cx)%32)))
	a1 = a1 + 20
	a2 = cx
	goto aT
a0:
	m.StepsLeft = b - 1
	Fn729(m, l0, c, f, 16)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ev != 95 {
		goto b
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if ew != 95 {
		goto b
	}
	g = f + 16
	ex = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch ex - 5 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	default:
	case 5:
		goto a6
	case 6:
		goto a7
	case 7:
		goto a8
	case 8:
		goto a9
	}
b:
	goto a1
d:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eM | 1073741824
	goto b
a9:
	m.StepsLeft = b - 1
	eL = Fn6404(m, g, 8476347, 13)
	a = m.M
	b = m.StepsLeft
	if eL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = c
	goto b
ba:
	m.StepsLeft = b - 1
	eJ = Fn6404(m, g, 8447120, 11)
	a = m.M
	b = m.StepsLeft
	if eJ == 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	eK = Fn6404(m, g, 8476375, 11)
	a = m.M
	b = m.StepsLeft
	if eK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = c
	goto b
bc:
	m.StepsLeft = b - 1
	eI = Fn6404(m, g, 8471010, 10)
	a = m.M
	b = m.StepsLeft
	if eI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c
	goto b
a8:
	m.StepsLeft = b - 1
	eH = Fn6404(m, g, 8518322, 12)
	a = m.M
	b = m.StepsLeft
	if eH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = c
	goto b
bd:
	m.StepsLeft = b - 1
	eF = Fn6404(m, g, 8408170, 7)
	a = m.M
	b = m.StepsLeft
	if eF == 0 {
		goto be
	}
	m.StepsLeft = b - 1
	eG = Fn6404(m, g, 8408049, 7)
	a = m.M
	b = m.StepsLeft
	if eG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = c
	goto d
a4:
	m.StepsLeft = b - 1
	eE = Fn6404(m, g, 8463841, 6)
	a = m.M
	b = m.StepsLeft
	if eE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = c
	goto b
a3:
	m.StepsLeft = b - 1
	eC = Fn6404(m, g, 8409155, 5)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	eD = Fn6404(m, g, 8408535, 5)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = c
	goto d
a6:
	m.StepsLeft = b - 1
	eB = Fn6404(m, g, 8409360, 10)
	a = m.M
	b = m.StepsLeft
	if eB != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c
	goto b
a7:
	m.StepsLeft = b - 1
	ez = Fn6404(m, g, 8409348, 11)
	a = m.M
	b = m.StepsLeft
	if ez != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = c
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eA | 2097152
	goto b
a5:
	m.StepsLeft = b - 1
	ey = Fn6404(m, g, 8485404, 7)
	a = m.M
	b = m.StepsLeft
	if ey != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = c
	goto b
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = c
	goto d
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = c
	goto d
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = c
	goto d
a2:
	m.StepsLeft = b - 1
	Fn6429(m, f)
	a = m.M
	b = m.StepsLeft
	e = ak
	r = aj
	goto e
ai:
	cL = 0
	goto al
am:
	cM = 8595725
	if l0 != 0 {
		goto bg
	}
	cN = cM
	cO = cM
bh:
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eY
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cO
	m.StepsLeft = b - 1
	Fn4365(m, q, 8428995, d+16)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto an
bg:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cN = 8560662
	cO = eX + 16
	goto bh
}
func Fn751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = Fn4873(m, v)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[1])) = f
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
	aY = Fn4648(m, l2)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(g&7<<2)+uint32(_consts[14])))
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
	cf = Fn4663(m, 8569019, ax, d+16, cb, ay)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	o = cf
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ch = *(*int32)(unsafe.Add(a, _consts[8]))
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
	cy = Fn4437(m, l0+88, d, e+32)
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
	aQ = Fn4825(m, 40)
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
	Fn4367(m, 16, 8503357, 0)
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
	Fn4367(m, aM, 8390537, e+16)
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
	Fn4367(m, aL, 8484056, e)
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
	a7 = Fn6404(m, t+16, l1+16, Y)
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
	bI = Fn4874(m, aq, ap)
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
	as = Fn4879(m, bL, bM<<2)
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
	a2 = Fn4386(m, l1)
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
	bk = Fn4874(m, ah, ag)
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
	bs = Fn4377(m)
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
	Fn4547(m, a8+ab<<4)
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
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	bd = Fn4459(m, r, l1)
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
	Fn6429(m, i)
	a = m.M
	b = m.StepsLeft
	goto b
ah:
	m.StepsLeft = b - 1
	bi = Fn4879(m, ah, ag)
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
	Fn4547(m, bu+(ak-32)&-16)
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
	Fn6429(m, n)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	bz = Fn4459(m, r, l1)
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
	bG = Fn4879(m, aq, ap)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ar = bG
	goto af
G:
	bW = *(*int32)(unsafe.Add(a, _consts[8]))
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
	b9 = Fn4663(m, au+av, b4, d+av, b5, aw)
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
	cp = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	aF = m.T0[cp].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4378(m, aF)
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
	cv = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	aI = m.T0[cv].(func(*base.Module, int32) int32)(m, cu)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4378(m, aI)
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
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	bh = *(*int32)(unsafe.Add(a, _consts[15]))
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
	I = y&1023<<2 + 11205948
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if f == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, _consts[16]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[17]))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	ag = bq - (af + br) - 34
F:
	*(*int32)(unsafe.Add(a, _consts[17])) = ag
	m.StepsLeft = b - 1
	Fn6429(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
G:
	ad = 1
	m.StepsLeft = b - 1
	q = Fn784(m, l0, l1, e-ad, l3, l4, l5, ad, 0)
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
	bA = Fn6529(m, l0, i+8, am)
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
	bj = Fn6257(m, 0, aV, r+8)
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
	bp = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bB = Fn4873(m, h)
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
	Fn4827(m, j)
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
	aI = *(*int32)(unsafe.Add(a, _consts[15]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[17]))
	aO = Y + bN
	if aI < aO {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn6428(m, Y)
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
	*(*int32)(unsafe.Add(a, _consts[17])) = aO
	bR = aS | base.B2i32(0 < bM)
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(bR)
	bY = int64(*(*int32)(unsafe.Add(a, _consts[16])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bX + bY
	aT = aR & 1023 << 2
	bS = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[18]))) = g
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
	ay = Fn784(m, l0, l1, av, l3, l4, l5, o&1, i+156)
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
	t = Fn6275(m, j, l0, 4096)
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
	au = Fn784(m, l0, at, t, l3, l4, l5, o&at, i+156)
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
	u = Fn784(m, l0, l1, e-aC, l3, l4, aD, 1, 0)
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
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	goto u
	goto u
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dv, i, e, dw, J, f, dx, b6, ax, bf, ay, dy, b7, az, bg, aA int32
	var dz, bh, aB, bi, aC, dA, b8, b9, p, q, K, dB, aD, bj, dC, ca int32
	var cb, cc, cd, bk, ce, bl, z, A, aE, cf, dD, cg, ch, g, ci, aF int32
	var aG, bm, aH, bn, cj, ck, cl, dE, dF, L, N, O, dG, bo, cm, dH int32
	var P, dI, dJ, dK, dL, aI, aJ, dM, dN, Q, R, dO, bp, cn, dP, S int32
	var dQ, dR, dS, T, U, dT, bq, co, dU, V, dV, dW, dX, cp, dY, r int32
	var cq, dZ, cr, cs, br, bs, bt, bu, d0, d1, ct, cu, bv, d2, cv, l int32
	var cw, cx, d3, cy, bw, d4, cz, bx, d5, cA, d6, d7, d8, d9, ea, cB int32
	var eb, ec, ed, ee, d, j, by, cC, cD, cE, bz, cF, cG, ef, W, h int32
	var aK, eg, cH, aL, bA, aM, eh, cI, aN, bB, aO, ei, bC, aP, bD, aQ int32
	var ej, cJ, cK, s, t, X, ek, aR, bE, el, cL, cM, cN, cO, bF, cP int32
	var bG, B, C, aS, cQ, em, cR, cS, aT, Y, Z, en, bH, cT, eo, aa int32
	var ep, eq, er, cU, ab, ac, es, bI, cV, et, ad, eu, ev, ew, ae, ex int32
	var bJ, cW, ey, af, ez, eA, eB, u, eC, eD, bK, cX, cY, eE, D, eF int32
	var cZ, ag, c0, bL, eG, c1, eH, eI, eJ, eK, c2, aU, E, eL, ah, eM int32
	var bM, c3, eN, ai, eO, eP, eQ, k, c, n, aV, eR, c4, aW, bN, aX int32
	var eS, c5, aY, bO, aZ, eT, bP, a0, bQ, a1, eU, c6, c7, v, w, aj int32
	var eV, a2, bR, eW, c8, c9, da, db, bS, dc, bT, F, G, a3, dd, eX int32
	var de, df, a4, bU, ak, al, eY, bV, dg, eZ, am, e0, e1, e2, e3, an int32
	var o, a5, e4, dh, a6, bW, a7, e5, di, a8, bX, a9, e6, bY, ba, bZ int32
	var bb, e7, dj, dk, x, y, ao, e8, bc, b0, e9, dl, dm, dn, do, b1 int32
	var dp, b2, H, I, bd, dq, fa, dr, ds, ap, b3, aq, ar, fb, b4, dt int32
	var fc, as, fd, fe, ff, fg, be, at, au, fh, b5, du, fi, av, fj, fk int32
	var fl, aw int32
	dv = m.G0
	i = dv - 16
	m.G0 = i
	m.StepsLeft = b - 1
	e = Fn4880(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(J)
	f = l0 + l1
	if base.B2i32(l0&3 == J)|base.B2i32(l1 == J) == J {
		goto C
	}
	p = l0
	q = l1
	K = base.B2i32(l1 != J)
k:
	if K == 0 {
		goto r
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(58 == dB)|base.B2i32(uint32(q) < 4) == 0 {
		goto D
	}
	ce = p
	bl = q
E:
	if bl == 0 {
		goto r
	}
	z = ce
	A = bl
f:
	aE = z
	cf = A
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if 58 == dD {
		goto G
	}
	cg = 1
	ch = cf - cg
	if ch != 0 {
		aE = aE + cg
		cf = ch
		goto F
	}
r:
	g = 0
H:
	ci = 0
	if base.B2i32(g == ci)|base.B2i32(l0 == g) == ci {
		goto I
	}
	if g == 0 {
		goto J
	}
p:
	cv = g + 1
	l = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = l + cv
	if uint32(f) <= uint32(cw) {
		goto q
	}
	cx = l + 1
	if 6 < uint32(cx) {
		goto q
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if 9 < uint32((d3-48)&255) {
		goto q
	}
	l = cx
	goto K
a:
	m.StepsLeft = b
	return 0
g:
	m.G0 = i + 16
	m.StepsLeft = b
	return aw
e:
	n = f - c
	aV = 0
	if base.B2i32(c&3 == aV)|base.B2i32(n == aV) == aV {
		goto L
	}
	v = c
	w = n
	aj = base.B2i32(n != aV)
l:
	if aj == 0 {
		goto s
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(35 == eV)|base.B2i32(uint32(w) < 4) == 0 {
		goto M
	}
	dc = v
	bT = w
N:
	if bT == 0 {
		goto s
	}
	F = dc
	G = bT
h:
	a3 = F
	dd = G
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if 35 == eX {
		goto P
	}
	de = 1
	df = dd - de
	if df != 0 {
		a3 = a3 + de
		dd = df
		goto O
	}
s:
	a4 = 0
Q:
	if a4 != 0 {
		goto R
	}
	an = f
S:
	o = an - c
	a5 = 0
	if base.B2i32(c&3 == a5)|base.B2i32(o == a5) == a5 {
		goto T
	}
	x = c
	y = o
	ao = base.B2i32(o != a5)
m:
	if ao == 0 {
		goto t
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(63 == e8)|base.B2i32(uint32(y) < 4) == 0 {
		goto U
	}
	dp = x
	b2 = y
V:
	if b2 == 0 {
		goto t
	}
	H = dp
	I = b2
i:
	bd = H
	dq = I
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if 63 == fa {
		goto X
	}
	dr = 1
	ds = dq - dr
	if ds != 0 {
		bd = bd + dr
		dq = ds
		goto W
	}
t:
	ap = 0
Y:
	if ap == 0 {
		goto Z
	}
	b3 = ap + 1
	if uint32(b3) < uint32(an) {
		goto aa
	}
	fg = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fg
	be = ap
u:
	if base.B2i32(c != f)&base.B2i32(uint32(be) <= uint32(c)) != 0 {
		aw = e
		goto g
	}
	at = be - c
	m.StepsLeft = b - 1
	au = Fn4873(m, at&-8+24)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(au))) = 94489280513
	b5 = au + 16
	if at != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = au
	du = at + b5
	fi = 0
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(fi)
	av = b5
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(av) < uint32(du) {
		goto ae
	}
	aw = e
	goto g
b:
	c = k
	goto e
af:
	m.StepsLeft = b - 1
	ah = Fn4873(m, E&2147483640+24)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ah))) = 94489280513
	bM = ah + 16
	if E != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	c3 = E + bM
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(eN)
	ai = bM
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) < uint32(c3) {
		goto aj
	}
	if j != f {
		c = j
		goto e
	}
	aw = e
	goto g
d:
	m.StepsLeft = b - 1
	Fn786(m, e)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	aw = 0
	goto g
n:
	E = aU - u
	if 0 < E {
		goto af
	}
	goto d
v:
	aU = j
	goto n
ak:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if eK == 58 {
		goto al
	}
	c2 = r
am:
	c = c2
	goto e
c:
	j = f
	by = 8576480
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	if cC != 0 {
		goto ao
	}
	bz = j - d
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz == 0 {
		goto aq
	}
	cF = bz - 1
	cG = cF + d
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if ef != 64 {
		bz = cF
		goto ap
	}
	W = cG
ar:
	if W != 0 {
		goto as
	}
	u = d
at:
	if uint32(f) <= uint32(u) {
		goto w
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if eC != 91 {
		goto w
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if eD == 93 {
		goto v
	}
w:
	bK = j - u
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK == 0 {
		goto av
	}
	cX = bK - 1
	cY = cX + u
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if eE != 58 {
		bK = cX
		goto au
	}
	D = cY
aw:
	if D == 0 {
		goto v
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if eF != 0 {
		aU = D
		goto n
	}
	cZ = D + 1
	ag = j - cZ
	if 6 <= ag {
		goto d
	}
	if ag <= 0 {
		aU = D
		goto n
	}
	if ag != 0 {
		goto ax
	}
ay:
	c0 = 10
	bL = i + c0
	eG = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+bL))) = uint8(eG)
	m.StepsLeft = b - 1
	c1 = Fn6401(m, bL, i, c0)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if 65535 < uint32(c1) {
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)))
	if bL == eI {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(c1)
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(eJ)
	aU = D
	goto n
J:
	if uint32(l1) < 2 {
		k = l0
		goto b
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ed != 47 {
		k = l0
		goto b
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ee != 47 {
		k = l0
		goto b
	}
	d = l0 + 2
	goto c
C:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dx == 58 {
		goto az
	}
	b6 = 1
	ax = l1 - b6
	bf = 0
	ay = l0 + b6
	if base.B2i32(ay&3 == bf)|base.B2i32(ax == bf) != 0 {
		p = ay
		q = ax
		K = base.B2i32(ax != bf)
		goto k
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dy == 58 {
		z = ay
		A = ax
		goto f
	}
	b7 = 2
	az = l1 - b7
	bg = 0
	aA = l0 + b7
	if base.B2i32(aA&3 == bg)|base.B2i32(az == bg) != 0 {
		p = aA
		q = az
		K = base.B2i32(az != bg)
		goto k
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if dz == 58 {
		z = aA
		A = az
		goto f
	}
	bh = 3
	aB = l1 - bh
	bi = 0
	aC = l0 + bh
	if base.B2i32(aC&bh == bi)|base.B2i32(aB == bi) != 0 {
		p = aC
		q = aB
		K = base.B2i32(aB != bi)
		goto k
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if dA == 58 {
		z = aC
		A = aB
		goto f
	}
	b8 = 4
	b9 = l1 - b8
	p = l0 + b8
	q = b9
	K = base.B2i32(b9 != 0)
	goto k
az:
	z = l0
	A = l1
	goto f
D:
	aD = p
	bj = q
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aD)))
	ca = dC ^ 976894522
	cb = -2139062144
	if (16843008-ca|ca)&cb != cb {
		z = aD
		A = bj
		goto f
	}
	cc = 4
	cd = aD + cc
	bk = bj - cc
	if 3 < uint32(bk) {
		aD = cd
		bj = bk
		goto aA
	}
	ce = cd
	bl = bk
	goto E
G:
	g = aE
	goto H
I:
	aF = l0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(aF) {
		goto aC
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bm = 255
	if base.B2i32(aG == 43)|base.B2i32(uint32((aG-48)&bm) < 10)|base.B2i32(uint32((aG-45)&bm) < 2)|base.B2i32(uint32((aG|32-97)&bm) < 26) != 0 {
		aF = aF + 1
		goto aB
	}
	if uint32(g+1) < uint32(f) {
		goto aD
	}
aE:
	if uint32(l1) < 2 {
		k = l0
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dE != 47 {
		k = l0
		goto b
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if dF != 47 {
		k = l0
		goto b
	}
	d = l0 + 2
	goto c
aC:
	L = g + 1
	if f == L {
		goto aF
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dL != 47 {
		goto aG
	}
	T = g - l0
	m.StepsLeft = b - 1
	U = Fn4873(m, T&-8+24)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(U))) = 94489280513
	bq = U + 16
	if T != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	co = T + bq
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(dU)
	V = bq
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) < uint32(co) {
		goto aK
	}
	cp = g + 2
	if uint32(f) <= uint32(cp) {
		c = L
		goto e
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if dY != 47 {
		c = L
		goto e
	}
	r = g + 3
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if dZ != 4 {
		d = r
		goto c
	}
	cr = cq + 16
	cs = 8488821
	if cr == cs {
		goto aL
	}
	br = cr
	bs = cs
	bt = 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bt == 0 {
		goto aN
	}
	bu = 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[9]))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[9]))))
	if ct == cu {
		br = br + bu
		bs = bs + bu
		bt = bt - bu
		goto aM
	}
	bv = ct - cu
x:
	if bv|base.B2i32(uint32(f) <= uint32(r)) != 0 {
		d = r
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if d2 != 47 {
		d = r
		goto c
	}
	if uint32(g+5) < uint32(f) {
		goto ak
	}
	k = r
	goto b
aD:
	aH = f
	bn = 8576481
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	if cj != 0 {
		goto aP
	}
	if uint32(g) < uint32(aH) {
		goto p
	}
	goto aE
aP:
	m.StepsLeft = b - 1
	ck = Fn6403(m, l0, cj, aH-l0)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		goto aQ
	}
	cl = aH
aR:
	aH = cl
	bn = bn + 1
	goto aO
aQ:
	cl = ck
	goto aR
aF:
	N = g - l0
	m.StepsLeft = b - 1
	O = Fn4873(m, N&-8+24)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 94489280513
	bo = O + 16
	if N != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	cm = N + bo
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(dH)
	P = bo
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) < uint32(cm) {
		goto aV
	}
	aw = e
	goto g
aS:
	base.MemoryCopy(m, bo, l0, N)
	goto aT
aV:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	m.StepsLeft = b - 1
	dJ = Fn6313(m, dI)
	a = m.M
	b = m.StepsLeft
	if dJ != 0 {
		goto aW
	}
aX:
	P = P + 1
	goto aU
aW:
	dK = 95
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(dK)
	goto aX
aG:
	aI = 1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = aI + g
	if uint32(f) <= uint32(aJ) {
		goto y
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if 9 < uint32((dM-48)&255) {
		goto y
	}
	aI = aI + 1
	goto aY
aZ:
	if aJ != f {
		goto a0
	}
	if f-g < 7 {
		goto p
	}
z:
	Q = g - l0
	m.StepsLeft = b - 1
	R = Fn4873(m, Q&-8+24)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 94489280513
	bp = R + 16
	if Q != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	cn = Q + bp
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(dP)
	S = bp
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) < uint32(cn) {
		goto a4
	}
	c = L
	goto e
y:
	goto aZ
a0:
	if 6 < aI {
		goto z
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if dN != 47 {
		goto z
	}
	goto p
a1:
	base.MemoryCopy(m, bp, l0, Q)
	goto a2
a4:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	m.StepsLeft = b - 1
	dR = Fn6313(m, dQ)
	a = m.M
	b = m.StepsLeft
	if dR != 0 {
		goto a5
	}
a6:
	S = S + 1
	goto a3
a5:
	dS = 95
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dS)
	goto a6
aH:
	base.MemoryCopy(m, bq, l0, T)
	goto aI
aK:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	m.StepsLeft = b - 1
	dW = Fn6313(m, dV)
	a = m.M
	b = m.StepsLeft
	if dW != 0 {
		goto a7
	}
a8:
	V = V + 1
	goto aJ
a7:
	dX = 95
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(dX)
	goto a8
aL:
	bv = 0
	goto x
aN:
	bv = 0
	goto x
a9:
	cy = 1
	bw = l + g + cy
	if uint32(l-cy) <= 4 {
		goto ba
	}
	if l != 0 {
		goto A
	}
	if bw == f {
		goto d
	}
A:
	if uint32(l1) < 2 {
		k = l0
		goto b
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eb != 47 {
		k = l0
		goto b
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ec != 47 {
		k = l0
		goto b
	}
	d = l0 + 2
	goto c
q:
	goto a9
ba:
	if bw != f {
		goto bb
	}
bc:
	if l != 0 {
		goto bd
	}
be:
	cz = 10
	bx = i + cz
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+bx))) = uint8(d5)
	m.StepsLeft = b - 1
	cA = Fn6401(m, bx, i+4, cz)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if 65535 < uint32(cA) {
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bx == d7 {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cA)
	d8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d8)
	if uint32(l1) < 2 {
		d = l0
		goto c
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d9 != 47 {
		d = l0
		goto c
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ea == 47 {
		goto bf
	}
	cB = 0
bg:
	d = l0 + cB
	goto c
bb:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if d4 != 47 {
		goto A
	}
	goto bc
bd:
	base.MemoryCopy(m, i+10, cv, l)
	goto be
bf:
	cB = 2
	goto bg
ao:
	m.StepsLeft = b - 1
	cD = Fn6403(m, d, cC, j-d)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		goto bh
	}
	cE = j
bi:
	j = cE
	by = by + 1
	goto an
bh:
	cE = cD
	goto bi
aq:
	W = 0
	goto ar
as:
	h = W - d
	aK = 0
	if base.B2i32(d&3 == aK)|base.B2i32(h == aK) == aK {
		goto bj
	}
	s = d
	t = h
	X = base.B2i32(h != aK)
o:
	if X == 0 {
		goto B
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(58 == ek)|base.B2i32(uint32(t) < 4) == 0 {
		goto bk
	}
	cP = s
	bG = t
bl:
	if bG == 0 {
		goto B
	}
	B = cP
	C = bG
j:
	aS = B
	cQ = C
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if 58 == em {
		goto bn
	}
	cR = 1
	cS = cQ - cR
	if cS != 0 {
		aS = aS + cR
		cQ = cS
		goto bm
	}
B:
	aT = 0
bo:
	if aT != 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	ae = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 94489280513
	bJ = ae + 16
	if h != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	cW = h + bJ
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(ey)
	af = bJ
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(af) < uint32(cW) {
		goto bt
	}
bu:
	u = W + 1
	goto at
bj:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eg == 58 {
		goto bv
	}
	cH = 1
	aL = h - cH
	bA = 0
	aM = d + cH
	if base.B2i32(aM&3 == bA)|base.B2i32(aL == bA) != 0 {
		s = aM
		t = aL
		X = base.B2i32(aL != bA)
		goto o
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eh == 58 {
		B = aM
		C = aL
		goto j
	}
	cI = 2
	aN = h - cI
	bB = 0
	aO = d + cI
	if base.B2i32(aO&3 == bB)|base.B2i32(aN == bB) != 0 {
		s = aO
		t = aN
		X = base.B2i32(aN != bB)
		goto o
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if ei == 58 {
		B = aO
		C = aN
		goto j
	}
	bC = 3
	aP = h - bC
	bD = 0
	aQ = d + bC
	if base.B2i32(aQ&bC == bD)|base.B2i32(aP == bD) != 0 {
		s = aQ
		t = aP
		X = base.B2i32(aP != bD)
		goto o
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ej == 58 {
		B = aQ
		C = aP
		goto j
	}
	cJ = 4
	cK = h - cJ
	s = d + cJ
	t = cK
	X = base.B2i32(cK != 0)
	goto o
bv:
	B = d
	C = h
	goto j
bk:
	aR = s
	bE = t
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(aR)))
	cL = el ^ 976894522
	cM = -2139062144
	if (16843008-cL|cL)&cM != cM {
		B = aR
		C = bE
		goto j
	}
	cN = 4
	cO = aR + cN
	bF = bE - cN
	if 3 < uint32(bF) {
		aR = cO
		bE = bF
		goto bw
	}
	cP = cO
	bG = bF
	goto bl
bn:
	aT = aS
	goto bo
bp:
	Y = aT - d
	m.StepsLeft = b - 1
	Z = Fn4873(m, Y&-8+24)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 94489280513
	bH = Z + 16
	if Y != 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	cT = Y + bH
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(eo)
	aa = bH
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aa) < uint32(cT) {
		goto bA
	}
	cU = aT + 1
	ab = W - cU
	m.StepsLeft = b - 1
	ac = Fn4873(m, ab&-8+24)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = 94489280513
	bI = ac + 16
	if ab != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	cV = ab + bI
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(et)
	ad = bI
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) < uint32(cV) {
		goto bE
	}
	goto bu
bx:
	base.MemoryCopy(m, bH, d, Y)
	goto by
bA:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	m.StepsLeft = b - 1
	eq = Fn6313(m, ep)
	a = m.M
	b = m.StepsLeft
	if eq != 0 {
		goto bF
	}
bG:
	aa = aa + 1
	goto bz
bF:
	er = 95
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(er)
	goto bG
bB:
	base.MemoryCopy(m, bI, cU, ab)
	goto bC
bE:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	m.StepsLeft = b - 1
	ev = Fn6313(m, eu)
	a = m.M
	b = m.StepsLeft
	if ev != 0 {
		goto bH
	}
bI:
	ad = ad + 1
	goto bD
bH:
	ew = 95
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(ew)
	goto bI
bq:
	base.MemoryCopy(m, bJ, d, h)
	goto br
bt:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	m.StepsLeft = b - 1
	eA = Fn6313(m, ez)
	a = m.M
	b = m.StepsLeft
	if eA != 0 {
		goto bJ
	}
bK:
	af = af + 1
	goto bs
bJ:
	eB = 95
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(eB)
	goto bK
av:
	D = 0
	goto aw
ax:
	base.MemoryCopy(m, i+10, cZ, ag)
	goto ay
al:
	c2 = g + 4
	goto am
ag:
	base.MemoryCopy(m, bM, u, E)
	goto ah
aj:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	m.StepsLeft = b - 1
	eP = Fn6313(m, eO)
	a = m.M
	b = m.StepsLeft
	if eP != 0 {
		goto bL
	}
bM:
	ai = ai + 1
	goto ai
bL:
	eQ = 95
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(eQ)
	goto bM
L:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eR == 35 {
		goto bN
	}
	c4 = 1
	aW = n - c4
	bN = 0
	aX = c + c4
	if base.B2i32(aX&3 == bN)|base.B2i32(aW == bN) != 0 {
		v = aX
		w = aW
		aj = base.B2i32(aW != bN)
		goto l
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if eS == 35 {
		F = aX
		G = aW
		goto h
	}
	c5 = 2
	aY = n - c5
	bO = 0
	aZ = c + c5
	if base.B2i32(aZ&3 == bO)|base.B2i32(aY == bO) != 0 {
		v = aZ
		w = aY
		aj = base.B2i32(aY != bO)
		goto l
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if eT == 35 {
		F = aZ
		G = aY
		goto h
	}
	bP = 3
	a0 = n - bP
	bQ = 0
	a1 = c + bP
	if base.B2i32(a1&bP == bQ)|base.B2i32(a0 == bQ) != 0 {
		v = a1
		w = a0
		aj = base.B2i32(a0 != bQ)
		goto l
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if eU == 35 {
		F = a1
		G = a0
		goto h
	}
	c6 = 4
	c7 = n - c6
	v = c + c6
	w = c7
	aj = base.B2i32(c7 != 0)
	goto l
bN:
	F = c
	G = n
	goto h
M:
	a2 = v
	bR = w
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a2)))
	c8 = eW ^ 589505315
	c9 = -2139062144
	if (16843008-c8|c8)&c9 != c9 {
		F = a2
		G = bR
		goto h
	}
	da = 4
	db = a2 + da
	bS = bR - da
	if 3 < uint32(bS) {
		a2 = db
		bR = bS
		goto bO
	}
	dc = db
	bT = bS
	goto N
P:
	a4 = a3
	goto Q
R:
	bU = a4 + 1
	if uint32(bU) < uint32(f) {
		goto bP
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = e3
bQ:
	an = a4
	goto S
bP:
	ak = f - bU
	m.StepsLeft = b - 1
	al = Fn4873(m, ak&-8+24)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 94489280513
	bV = al + 16
	if ak != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = al
	dg = ak + bV
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(eZ)
	am = bV
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) < uint32(dg) {
		goto bU
	}
	goto bQ
bR:
	base.MemoryCopy(m, bV, bU, ak)
	goto bS
bU:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	m.StepsLeft = b - 1
	e1 = Fn6313(m, e0)
	a = m.M
	b = m.StepsLeft
	if e1 != 0 {
		goto bV
	}
bW:
	am = am + 1
	goto bT
bV:
	e2 = 95
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(e2)
	goto bW
T:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e4 == 63 {
		goto bX
	}
	dh = 1
	a6 = o - dh
	bW = 0
	a7 = c + dh
	if base.B2i32(a7&3 == bW)|base.B2i32(a6 == bW) != 0 {
		x = a7
		y = a6
		ao = base.B2i32(a6 != bW)
		goto m
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if e5 == 63 {
		H = a7
		I = a6
		goto i
	}
	di = 2
	a8 = o - di
	bX = 0
	a9 = c + di
	if base.B2i32(a9&3 == bX)|base.B2i32(a8 == bX) != 0 {
		x = a9
		y = a8
		ao = base.B2i32(a8 != bX)
		goto m
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if e6 == 63 {
		H = a9
		I = a8
		goto i
	}
	bY = 3
	ba = o - bY
	bZ = 0
	bb = c + bY
	if base.B2i32(bb&bY == bZ)|base.B2i32(ba == bZ) != 0 {
		x = bb
		y = ba
		ao = base.B2i32(ba != bZ)
		goto m
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if e7 == 63 {
		H = bb
		I = ba
		goto i
	}
	dj = 4
	dk = o - dj
	x = c + dj
	y = dk
	ao = base.B2i32(dk != 0)
	goto m
bX:
	H = c
	I = o
	goto i
U:
	bc = x
	b0 = y
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	dl = e9 ^ 1061109567
	dm = -2139062144
	if (16843008-dl|dl)&dm != dm {
		H = bc
		I = b0
		goto i
	}
	dn = 4
	do = bc + dn
	b1 = b0 - dn
	if 3 < uint32(b1) {
		bc = do
		b0 = b1
		goto bY
	}
	dp = do
	b2 = b1
	goto V
X:
	ap = bd
	goto Y
Z:
	be = an
	goto u
aa:
	aq = an - b3
	m.StepsLeft = b - 1
	ar = Fn4873(m, aq&-8+24)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 94489280513
	b4 = ar + 16
	if aq != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ar
	dt = aq + b4
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(fc)
	as = b4
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(as) < uint32(dt) {
		goto b2
	}
	be = ap
	goto u
bZ:
	base.MemoryCopy(m, b4, b3, aq)
	goto b0
b2:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	m.StepsLeft = b - 1
	fe = Fn6313(m, fd)
	a = m.M
	b = m.StepsLeft
	if fe != 0 {
		goto b3
	}
b4:
	as = as + 1
	goto b1
b3:
	ff = 95
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(ff)
	goto b4
ab:
	base.MemoryCopy(m, b5, c, at)
	goto ac
ae:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	m.StepsLeft = b - 1
	fk = Fn6313(m, fj)
	a = m.M
	b = m.StepsLeft
	if fk != 0 {
		goto b5
	}
b6:
	av = av + 1
	goto ad
b5:
	fl = 95
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(fl)
	goto b6
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, dP, d, dQ, Q, x, n, dR, dS, ae, dT, af, dU, ag, dV, aE int32
	var y, bw, bx, by, bz, aF, bA, bB, bC, aG, bD, bE, dW, R, aH, g int32
	var dX, dY, dZ, bF, d0, bG, d1, d2, bH, f, l, ah, ai, d3, d4, bI int32
	var bJ, bK, d5, bL, d6, bM, d7, d8, bN, z, bO, d9, ea, eb, ec, bP int32
	var ed, ee, bQ, ef, bR, eg, eh, ei, aI, aJ, bS, bT, bU, aK, bV, bW int32
	var ej, bX, ek, bY, el, em, c, h, o, i, aL, en, bZ, aM, eo, b0 int32
	var S, ep, aN, aO, b1, b2, A, aj, eq, er, b3, B, es, et, eu, ev int32
	var ew, b4, ex, b5, ey, ez, eA, eB, eC, eD, eE, b6, eF, b7, eG, eH int32
	var C, aP, b8, aQ, b9, eI, ca, cb, eJ, ak, eK, cc, al, am, eL, an int32
	var eM, ao, eN, cd, ap, eO, aR, D, ce, cf, cg, ch, aS, ci, cj, ck int32
	var aT, cl, cm, eP, T, cn, eQ, eR, co, eS, aq, eT, ar, eU, as, eV int32
	var aU, E, cp, cq, cr, cs, aV, ct, cu, cv, aW, cw, cx, eW, U, cy int32
	var aX, aY, aZ, eX, eY, cz, eZ, e0, e1, e2, cA, e3, cB, e4, e5, e6 int32
	var e7, e8, e9, cC, fa, cD, fb, cE, fc, fd, a0, fe, cF, V, ff, a1 int32
	var a2, cG, cH, F, at, fg, fh, cI, G, au, fi, fj, fk, cJ, fl, cK int32
	var fm, cL, cM, av, fn, fo, a3, cN, q, a4, W, s, cO, fp, fq, fr int32
	var fs, ft, fu, fv, fw, u, cP, H, fx, cQ, a5, fy, cR, a6, fz, cS int32
	var a7, fA, cT, a8, fB, cU, a9, fC, cV, cW, fD, ba, cX, fE, cY, cZ int32
	var aw, fF, bb, fG, fH, c0, X, fI, fJ, bc, fK, c1, Y, fL, bd, be int32
	var c2, c3, I, ax, fM, fN, c4, J, fO, fP, fQ, fR, fS, c5, c6, fT int32
	var j, c7, fU, c8, fV, c9, fW, fX, fY, fZ, Z, f0, f1, f2, f3, f4 int32
	var w, da, f5, db, dc, f6, dd, bf, bg, de, f7, f8, f9, df, ga, dg int32
	var gb, gc, e, k, p, gd, ge, gf, gg, dh, gh, di, gi, dj, gj, gk int32
	var gl, gm, bh, gn, dk, aa, gp, bi, bj, dl, dm, K, ay, gq, gr, dn int32
	var L, az, gs, gt, gu, do, gv, dp, gw, dq, dr, aA, gx, gy, bk, ds int32
	var r, bl, ab, t, dt, gz, gA, gB, gC, gD, gE, gF, gG, v, du, N int32
	var gH, dv, bm, gI, dw, bn, gJ, dx, bo, gK, dy, bp, gL, dz, bq, gM int32
	var dA, dB, gN, br, dC, gO, dD, dE, aB, gP, bs, gQ, gR, dF, gS, dG int32
	var gT, dH, gU, gV, bt, gW, dI, ac, gX, bu, bv, dJ, dK, O, aC, gY int32
	var gZ, dL, P, g0, g1, g2, g3, ad, g4, g5, g6, g7, dM, g8, g9, dN int32
	var dO int32
	_, _ = et, g1
	aD = 0
	dP = m.G0
	d = dP - 48
	m.G0 = d
	if l2 == aD {
		goto x
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dQ != 7 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 0 {
		goto x
	}
	x = l0 - 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = x + 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dR == 32 {
		x = n
		goto am
	}
	if n&3 == 0 {
		y = n
		goto l
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dS == 0 {
		goto an
	}
	ae = x + 2
	if ae&3 == 0 {
		y = ae
		goto l
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dT == 0 {
		R = ae
		goto m
	}
	dN = 3
	af = x + dN
	if af&dN == 0 {
		y = af
		goto l
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dU == 0 {
		R = af
		goto m
	}
	ag = x + 4
	if ag&3 == 0 {
		y = ag
		goto l
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dV == 0 {
		R = ag
		goto m
	}
	aE = x + 5
	if aE&3 != 0 {
		R = aE
		goto m
	}
	y = aE
l:
	bw = y - 5
	bx = y - 4
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 4
	bz = bw + by
	aF = bx + by
	bA = *(*int32)(unsafe.Add(a, uint32(aF)))
	bB = -2139062144
	if (16843008-bA|bA)&bB == bB {
		bw = bz
		bx = aF
		goto ao
	}
	bC = bz
	aG = aF
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 1
	bE = bC + bD
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if dW != 0 {
		bC = bE
		aG = aG + bD
		goto ap
	}
	R = bE
m:
	aH = R - n
aq:
	g = aH + 1
	if uint32(g) < 32769 {
		goto ar
	}
	m.StepsLeft = b - 1
	dX = Fn4873(m, g)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	f = dX
as:
	if g != 0 {
		goto at
	}
au:
	l = aD
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = l + f
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if base.B2i32(ai == 32)|base.B2i32(ai == 46) == 0 {
		goto aw
	}
	d4 = 95
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(d4)
ax:
	l = l + 1
	goto av
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
ar:
	bH = d - (aH+16)&-16
	m.G0 = bH
	f = bH
	goto as
x:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if dZ == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = d0 - 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bG != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, d1)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
an:
	aH = 0
	goto aq
a:
	m.StepsLeft = b
	return
at:
	base.MemoryCopy(m, f, n, g)
	goto au
G:
	if l == 0 {
		goto ay
	}
	if l != 4 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, _consts[20]))
	if bN == 0 {
		goto f
	}
	z = bN
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bO == 0 {
		goto H
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if d9 == 1 {
		goto H
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(z)+26)))
	if ea&16 == 0 {
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if eb != Q {
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if ec != 1936287860 {
		goto f
	}
	bP = 0
	m.StepsLeft = b - 1
	Fn4371(m, bP, 8422761, bP)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ee == 0 {
		goto I
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = ef - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if bR != 0 {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, eg)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
I:
	if 32769 <= uint32(g) {
		goto d
	}
	goto b
aA:
	bI = 0
	bJ = bI
	bK = bI
	goto G
aw:
	if ai == 0 {
		goto aA
	}
	if ai != 91 {
		goto ax
	}
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(d3)
	bJ = ah
	bK = 1
	goto G
d:
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	goto b
ay:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if d5 == 0 {
		goto J
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = d6 - 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bM != 0 {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, d7)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
J:
	if 32769 <= uint32(g) {
		goto d
	}
	goto b
f:
	if base.B2i32(Q != 11299240)|base.B2i32(l != 7) != 0 {
		goto K
	}
	aI = f
	aJ = 8532916
	bS = 7
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bT == bU {
		goto aC
	}
	bW = bT - bU
aD:
	if bW != 0 {
		goto K
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ej == 0 {
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = ek - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto L
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, el)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
L:
	if 32769 <= uint32(g) {
		goto d
	}
	goto b
H:
	ei = *(*int32)(unsafe.Add(a, uint32(z)+32))
	z = ei
	goto az
K:
	if bK != 0 {
		goto aE
	}
	dd = l
	bf = Q
	bg = f
aF:
	if bg != 0 {
		e = bg
		k = dd
		p = bf
		goto M
	}
	de = bf
aG:
	m.StepsLeft = b - 1
	f7 = Fn4451(m, de, l1)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 != 0 {
		goto c
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if f9 == 0 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	ga = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = ga - 1
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	if dg != 0 {
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, gb)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
c:
	if uint32(g) < 32769 {
		goto b
	}
	goto d
aC:
	aK = 1
	bV = bS - aK
	if bV != 0 {
		aI = aI + aK
		aJ = aJ + aK
		bS = bV
		goto aB
	}
	bW = 0
	goto aD
M:
	if uint32(k) < 7 {
		goto y
	}
	m.StepsLeft = b - 1
	gd = Fn6419(m, e, 8568935, 7)
	a = m.M
	b = m.StepsLeft
	if gd == 0 {
		goto aH
	}
aI:
	if uint32(k) < 9 {
		goto y
	}
	m.StepsLeft = b - 1
	gf = Fn6419(m, e, 8568943, 9)
	a = m.M
	b = m.StepsLeft
	if gf != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	gg = Fn6419(m, n, 8568943, 9)
	a = m.M
	b = m.StepsLeft
	if gg != 0 {
		goto N
	}
y:
	dh = 0
aJ:
	if dh != 0 {
		goto aK
	}
	gl = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if gl == 0 {
		goto n
	}
	gm = *(*int32)(unsafe.Add(a, _consts[22]))
	if p != gm {
		goto n
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 57 < bh {
		goto o
	}
	if bh <= 47 {
		goto aL
	}
aM:
	dk = d + 8
	aa = 0
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bi = base.B2i32(gp == 45)
	bj = int32(*(*int8)(unsafe.Add(a, uint32(e+bi))))
	if base.B2i32(bj == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		L = aa
		goto g
	}
	dl = k - bi
	dm = 10
	if base.B2i32(dm < dl)|base.B2i32(dl == dm)&base.B2i32(51 <= bj) != 0 {
		L = aa
		goto g
	}
	K = bj - 48
	ay = bi + 1
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = K
	if k == ay {
		goto aO
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	dn = (gr - 48) & 255
	if 9 < uint32(dn) {
		L = aa
		goto g
	}
	K = K*10 + dn
	ay = ay + 1
	goto aN
aE:
	c = f
	h = Q
	o = bJ
	i = l
	aL = aD
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, _consts[23]))
	if en <= aL {
		goto aQ
	}
	eD = *(*int32)(unsafe.Add(a, _consts[24]))
	if eD != 0 {
		goto aR
	}
	C = o + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	b8 = base.B2i32(aP != 32) & base.B2i32(uint32((aP-14)&255) < 251)
	if b8 != 0 {
		goto aS
	}
	aQ = o + 2
aT:
	if b8 != 0 {
		goto aU
	}
	b9 = 2
aV:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(o+b9))))
	if eI == 93 {
		goto aW
	}
	ca = 93
	m.StepsLeft = b - 1
	cb = Fn6409(m, aQ, ca)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if eJ == ca {
		goto aX
	}
	ak = 0
aY:
	if ak == 0 {
		goto aZ
	}
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(co)
	if C&3 == co {
		E = C
		goto p
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if eS == 0 {
		goto a0
	}
	aq = o + 2
	if aq&3 == 0 {
		E = aq
		goto p
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if eT == 0 {
		U = aq
		goto q
	}
	dO = 3
	ar = o + dO
	if ar&dO == 0 {
		E = ar
		goto p
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if eU == 0 {
		U = ar
		goto q
	}
	as = o + 4
	if as&3 == 0 {
		E = as
		goto p
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eV == 0 {
		U = as
		goto q
	}
	aU = o + 5
	if aU&3 != 0 {
		U = aU
		goto q
	}
	E = aU
p:
	cp = E - 5
	cq = E - 4
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = 4
	cs = cp + cr
	aV = cq + cr
	ct = *(*int32)(unsafe.Add(a, uint32(aV)))
	cu = -2139062144
	if (16843008-ct|ct)&cu == cu {
		cp = cs
		cq = aV
		goto a1
	}
	cv = cs
	aW = aV
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = 1
	cx = cv + cw
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if eW != 0 {
		cv = cx
		aW = aW + cw
		goto a2
	}
	U = cx
q:
	cy = U - C
a3:
	aX = ak
	aY = C
	aZ = cy
a4:
	if c == 0 {
		goto a5
	}
	if uint32(i) < 7 {
		goto z
	}
	m.StepsLeft = b - 1
	e6 = Fn6419(m, c, 8568935, 7)
	a = m.M
	b = m.StepsLeft
	if e6 == 0 {
		goto a6
	}
a7:
	if uint32(i) < 9 {
		goto z
	}
	m.StepsLeft = b - 1
	e8 = Fn6419(m, c, 8568943, 9)
	a = m.M
	b = m.StepsLeft
	if e8 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	e9 = Fn6419(m, n, 8568943, 9)
	a = m.M
	b = m.StepsLeft
	if e9 != 0 {
		goto O
	}
z:
	cC = 0
a8:
	if cC != 0 {
		goto a9
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < a0 {
		goto r
	}
	if a0 <= 47 {
		goto ba
	}
bb:
	cF = d + 8
	V = 0
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a1 = base.B2i32(ff == 45)
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(c+a1))))
	if base.B2i32(a2 == 48)&base.B2i32(2 <= uint32(i)) != 0 {
		G = V
		goto h
	}
	cG = i - a1
	cH = 10
	if base.B2i32(cH < cG)|base.B2i32(cG == cH)&base.B2i32(51 <= a2) != 0 {
		G = V
		goto h
	}
	F = a2 - 48
	at = a1 + 1
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = F
	if i == at {
		goto bd
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c+at))))
	cI = (fh - 48) & 255
	if 9 < uint32(cI) {
		G = V
		goto h
	}
	F = F*10 + cI
	at = at + 1
	goto bc
be:
	dd = aZ
	bf = da
	bg = aY
	goto aF
aQ:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 57 < aM {
		goto s
	}
	if aM <= 47 {
		goto bf
	}
bg:
	b0 = d + 8
	S = 0
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aN = base.B2i32(ep == 45)
	aO = int32(*(*int8)(unsafe.Add(a, uint32(f+aN))))
	if base.B2i32(aO == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		B = S
		goto i
	}
	b1 = l - aN
	b2 = 10
	if base.B2i32(b2 < b1)|base.B2i32(b1 == b2)&base.B2i32(51 <= aO) != 0 {
		B = S
		goto i
	}
	A = aO - 48
	aj = aN + 1
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = A
	if l == aj {
		goto bi
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(f+aj))))
	b3 = (er - 48) & 255
	if 9 < uint32(b3) {
		B = S
		goto i
	}
	A = A*10 + b3
	aj = aj + 1
	goto bh
P:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ew == 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ex = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = ex - 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b5 != 0 {
		goto Q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
Q:
	eA = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if eA == 0 {
		goto bj
	}
bk:
	if 32769 <= uint32(g) {
		goto d
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn4461(m, bZ, f, l)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto P
bf:
	if aM != 45 {
		goto s
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((eo-58)&255) < 246 {
		goto s
	}
	goto bg
bl:
	if B == 0 {
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	et = Fn4462(m, bZ, es)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto P
i:
	goto bl
bi:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eq == 45 {
		goto bm
	}
	if A < 0 {
		B = S
		goto i
	}
bn:
	B = 1
	goto i
bm:
	if A-1 < 0 {
		B = S
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0 - A
	goto bn
bj:
	eB = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	m.StepsLeft = b - 1
	Fn6180(m, 0, 2, 8568053, d)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto bk
aR:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eE == 0 {
		goto R
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eF = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = eF - 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	if b7 != 0 {
		goto R
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, eG)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
R:
	if 32769 <= uint32(g) {
		goto d
	}
	goto b
aS:
	aQ = C
	goto aT
aU:
	b9 = 1
	goto aV
aW:
	aX = aQ
	aY = 0
	aZ = 0
	goto a4
aX:
	ak = cb
	goto aY
aZ:
	eK = 95
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(eK)
	cc = aP
	al = o + 2
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = cc & 255
	if base.B2i32(am == 32)|base.B2i32(am == 46)|base.B2i32(am == 91) == 0 {
		goto bp
	}
	eQ = 95
	*(*uint8)(unsafe.Add(a, uint32(al-1))) = uint8(eQ)
bq:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cc = eR
	al = al + 1
	goto bo
bp:
	if am != 0 {
		goto bq
	}
	if c == 0 {
		de = h
		goto aG
	}
	if c&3 == 0 {
		D = c
		goto t
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eL == 0 {
		goto br
	}
	an = c + 1
	if an&3 == 0 {
		D = an
		goto t
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if eM == 0 {
		T = an
		goto u
	}
	ao = c + 2
	if ao&3 == 0 {
		D = ao
		goto t
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if eN == 0 {
		T = ao
		goto u
	}
	cd = 3
	ap = c + cd
	if ap&cd == 0 {
		D = ap
		goto t
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if eO == 0 {
		T = ap
		goto u
	}
	aR = c + 4
	if aR&3 != 0 {
		T = aR
		goto u
	}
	D = aR
t:
	ce = D - 5
	cf = D - 4
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = 4
	ch = ce + cg
	aS = cf + cg
	ci = *(*int32)(unsafe.Add(a, uint32(aS)))
	cj = -2139062144
	if (16843008-ci|ci)&cj == cj {
		ce = ch
		cf = aS
		goto bs
	}
	ck = ch
	aT = aS
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = 1
	cm = ck + cl
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if eP != 0 {
		ck = cm
		aT = aT + cl
		goto bt
	}
	T = cm
u:
	cn = T - c
bu:
	e = c
	k = cn
	p = h
	goto M
br:
	cn = 0
	goto bu
a0:
	cy = 0
	goto a3
e:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if f5 != 91 {
		goto be
	}
	db = 1
	dc = aX + db
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(f6)
	c = aY
	h = da
	o = dc
	i = aZ
	aL = aL + db
	goto aP
a5:
	m.StepsLeft = b - 1
	eX = Fn4408(m)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eX
	m.StepsLeft = b - 1
	cz = Fn4451(m, h, d+24)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if cz != 0 {
		w = cz
		goto e
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn4465(m, e0)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if e2 == 0 {
		goto S
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = e3 - 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	if cB != 0 {
		goto S
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, e4)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
S:
	if 32769 <= uint32(g) {
		goto d
	}
	goto b
O:
	cC = 1
	goto a8
a6:
	m.StepsLeft = b - 1
	e7 = Fn6419(m, n, 8568935, 7)
	a = m.M
	b = m.StepsLeft
	if e7 != 0 {
		goto O
	}
	goto a7
a9:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if fa == 0 {
		goto T
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	fb = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = fb - 1
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	if cE != 0 {
		goto T
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, fc)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
T:
	if 32769 <= uint32(g) {
		goto d
	}
	goto b
U:
	if X == 0 {
		goto bv
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if c5 == 12 {
		goto bw
	}
	j = X
	c7 = c5
bx:
	if c7&255 != 7 {
		goto by
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(f0) < 2 {
		w = j
		goto e
	}
	m.StepsLeft = b - 1
	f1 = Fn4433(m, Z)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = f1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if f3&64 != 0 {
		w = j
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = f4 - 1
	w = j
	goto e
r:
	cN = 0
	q = 5381
	a4 = cN
	W = cN
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = c + a4
	cO = i + W
	if 8 <= uint32(cO) {
		goto bA
	}
	H = c - W
	switch cO - 1 {
	case 0:
		goto bB
	case 1:
		cU = q
		a9 = H
		goto V
	case 2:
		goto bC
	case 3:
		cS = q
		a7 = H
		goto W
	case 4:
		goto bD
	case 5:
		cQ = q
		a5 = H
		goto X
	case 6:
		goto bE
	default:
		ba = q
	}
bF:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cY = cX + (fE|ba)<<2
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if cZ == -1 {
		goto bH
	}
	aw = cZ + cX
	fF = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if fF != ba|-2147483648 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if bb == 0 {
		goto A
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if fG != i {
		goto A
	}
	m.StepsLeft = b - 1
	fH = Fn6404(m, bb+16, c, i)
	a = m.M
	b = m.StepsLeft
	if fH == 0 {
		c0 = aw
		goto Y
	}
A:
	cY = aw + 12
	goto bG
ba:
	if a0 != 45 {
		goto r
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((fe-58)&255) < 246 {
		goto r
	}
	goto bb
bI:
	if G == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if fi&4 != 0 {
		goto bJ
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cL = cK + (fm|au)<<2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM == -1 {
		goto B
	}
	av = cM + cK
	fn = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if au == fn {
		goto bL
	}
bM:
	cL = av + 12
	goto bK
h:
	goto bI
bd:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fg == 45 {
		goto bN
	}
	if F < 0 {
		G = V
		goto h
	}
bO:
	G = 1
	goto h
bN:
	if F-1 < 0 {
		G = V
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0 - F
	goto bO
bP:
	X = a3
	goto U
C:
	goto bP
B:
	a3 = 0
	goto C
bJ:
	fj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(fj) <= uint32(au) {
		goto B
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cJ = fk + au<<4
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+8)))
	if fl != 0 {
		a3 = cJ
		goto C
	}
	goto B
bL:
	fo = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if fo == 0 {
		a3 = av
		goto C
	}
	goto bM
bQ:
	X = c0
	goto U
bA:
	fp = int32(*(*int8)(unsafe.Add(a, uint32(s+7))))
	fq = int32(*(*int8)(unsafe.Add(a, uint32(s+6))))
	fr = int32(*(*int8)(unsafe.Add(a, uint32(s+5))))
	fs = int32(*(*int8)(unsafe.Add(a, uint32(s+4))))
	ft = int32(*(*int8)(unsafe.Add(a, uint32(s+3))))
	fu = int32(*(*int8)(unsafe.Add(a, uint32(s+2))))
	fv = int32(*(*int8)(unsafe.Add(a, uint32(s+1))))
	fw = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	u = 33
	cP = 8
	q = fp + (fq+(fr+(fs+(ft+(fu+(fv+(fw+q*u)*u)*u)*u)*u)*u)*u)*u
	a4 = a4 + cP
	W = W - cP
	goto bz
Z:
	fD = int32(*(*int8)(unsafe.Add(a, uint32(cW))))
	ba = fD + cV*33
	goto bF
V:
	fC = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	cV = fC + cU*33
	cW = a9 + 1
	goto Z
aa:
	fB = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	cU = fB + cT*33
	a9 = a8 + 1
	goto V
W:
	fA = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	cT = fA + cS*33
	a8 = a7 + 1
	goto aa
ab:
	fz = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	cS = fz + cR*33
	a7 = a6 + 1
	goto W
X:
	fy = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	cR = fy + cQ*33
	a6 = a5 + 1
	goto ab
bE:
	fx = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	cQ = fx + q*33
	a5 = c - W + 1
	goto X
bB:
	cV = q
	cW = H
	goto Z
bC:
	cT = q
	a8 = H
	goto aa
bD:
	cR = q
	a6 = H
	goto ab
Y:
	goto bQ
bH:
	c0 = 0
	goto Y
bv:
	m.StepsLeft = b - 1
	fI = Fn4408(m)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fI
	bc = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < bc {
		goto v
	}
	if bc <= 47 {
		goto bR
	}
bS:
	c1 = d + 44
	Y = 0
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bd = base.B2i32(fL == 45)
	be = int32(*(*int8)(unsafe.Add(a, uint32(c+bd))))
	if base.B2i32(be == 48)&base.B2i32(2 <= uint32(i)) != 0 {
		J = Y
		goto j
	}
	c2 = i - bd
	c3 = 10
	if base.B2i32(c3 < c2)|base.B2i32(c2 == c3)&base.B2i32(51 <= be) != 0 {
		J = Y
		goto j
	}
	I = be - 48
	ax = bd + 1
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = I
	if i == ax {
		goto bU
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	c4 = (fN - 48) & 255
	if 9 < uint32(c4) {
		J = Y
		goto j
	}
	I = I*10 + c4
	ax = ax + 1
	goto bT
v:
	m.StepsLeft = b - 1
	fR = Fn4445(m, h, c, i, d+8)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	w = fR
	goto e
bR:
	if bc != 45 {
		goto v
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((fK-58)&255) < 246 {
		goto v
	}
	goto bS
bV:
	if J == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	fP = Fn4453(m, h, fO, d+8)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	w = fP
	goto e
j:
	goto bV
bU:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fM == 45 {
		goto bW
	}
	if I < 0 {
		J = Y
		goto j
	}
bX:
	J = 1
	goto j
bW:
	if I-1 < 0 {
		J = Y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0 - I
	goto bX
bw:
	c6 = *(*int32)(unsafe.Add(a, uint32(X)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+8)))
	j = c6
	c7 = fT
	goto bx
by:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if fU == 0 {
		goto ac
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	fV = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = fV - 1
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	if c9 != 0 {
		goto ac
	}
	fW = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, fW)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
ac:
	m.StepsLeft = b - 1
	fY = Fn4408(m)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = fY
	w = j
	goto e
N:
	dh = 1
	goto aJ
aH:
	m.StepsLeft = b - 1
	ge = Fn6419(m, n, 8568935, 7)
	a = m.M
	b = m.StepsLeft
	if ge != 0 {
		goto N
	}
	goto aI
aK:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if gh == 0 {
		goto ad
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	gi = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = gi - 1
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	if dj != 0 {
		goto ad
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, gj)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
ad:
	if 32769 <= uint32(g) {
		goto d
	}
	goto b
n:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 57 < bt {
		goto w
	}
	if bt <= 47 {
		goto bY
	}
bZ:
	dI = d + 8
	ac = 0
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bu = base.B2i32(gX == 45)
	bv = int32(*(*int8)(unsafe.Add(a, uint32(e+bu))))
	if base.B2i32(bv == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		P = ac
		goto k
	}
	dJ = k - bu
	dK = 10
	if base.B2i32(dK < dJ)|base.B2i32(dJ == dK)&base.B2i32(51 <= bv) != 0 {
		P = ac
		goto k
	}
	O = bv - 48
	aC = bu + 1
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = O
	if k == aC {
		goto b1
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+aC))))
	dL = (gZ - 48) & 255
	if 9 < uint32(dL) {
		P = ac
		goto k
	}
	O = O*10 + dL
	aC = aC + 1
	goto b0
ae:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if gS == 0 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l1)))
	gT = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = gT - 1
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	if dH != 0 {
		goto c
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, gU)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto c
o:
	ds = 0
	r = 5381
	bl = ds
	ab = ds
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + bl
	dt = k + ab
	if 8 <= uint32(dt) {
		goto b3
	}
	N = e - ab
	switch dt - 1 {
	case 0:
		goto b4
	case 1:
		dz = r
		bq = N
		goto af
	case 2:
		goto b5
	case 3:
		dx = r
		bo = N
		goto ag
	case 4:
		goto b6
	case 5:
		dv = r
		bm = N
		goto ah
	case 6:
		goto b7
	default:
		br = r
	}
b8:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dD = dC + (gO|br)<<2
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dE == -1 {
		goto ca
	}
	aB = dE + dC
	gP = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if gP != br|-2147483648 {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if bs == 0 {
		goto D
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if gQ != k {
		goto D
	}
	m.StepsLeft = b - 1
	gR = Fn6404(m, bs+16, e, k)
	a = m.M
	b = m.StepsLeft
	if gR == 0 {
		dF = aB
		goto ai
	}
D:
	dD = aB + 12
	goto b9
aL:
	if bh != 45 {
		goto o
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((gn-58)&255) < 246 {
		goto o
	}
	goto aM
cb:
	if L == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if gs&4 != 0 {
		goto cc
	}
	dp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dq = dp + (gw|az)<<2
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if dr == -1 {
		goto E
	}
	aA = dr + dp
	gx = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if az == gx {
		goto ce
	}
cf:
	dq = aA + 12
	goto cd
g:
	goto cb
aO:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gq == 45 {
		goto cg
	}
	if K < 0 {
		L = aa
		goto g
	}
ch:
	L = 1
	goto g
cg:
	if K-1 < 0 {
		L = aa
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0 - K
	goto ch
ci:
	if bk != 0 {
		goto ae
	}
	goto n
F:
	goto ci
E:
	bk = 0
	goto F
cc:
	gt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(gt) <= uint32(az) {
		goto E
	}
	gu = *(*int32)(unsafe.Add(a, uint32(p)+16))
	do = gu + az<<4
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(do)+8)))
	if gv != 0 {
		bk = do
		goto F
	}
	goto E
ce:
	gy = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if gy == 0 {
		bk = aA
		goto F
	}
	goto cf
cj:
	if dF == 0 {
		goto n
	}
	goto ae
b3:
	gz = int32(*(*int8)(unsafe.Add(a, uint32(t+7))))
	gA = int32(*(*int8)(unsafe.Add(a, uint32(t+6))))
	gB = int32(*(*int8)(unsafe.Add(a, uint32(t+5))))
	gC = int32(*(*int8)(unsafe.Add(a, uint32(t+4))))
	gD = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	gE = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	gF = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	gG = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	v = 33
	du = 8
	r = gz + (gA+(gB+(gC+(gD+(gE+(gF+(gG+r*v)*v)*v)*v)*v)*v)*v)*v
	bl = bl + du
	ab = ab - du
	goto b2
aj:
	gN = int32(*(*int8)(unsafe.Add(a, uint32(dB))))
	br = gN + dA*33
	goto b8
af:
	gM = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	dA = gM + dz*33
	dB = bq + 1
	goto aj
ak:
	gL = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	dz = gL + dy*33
	bq = bp + 1
	goto af
ag:
	gK = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	dy = gK + dx*33
	bp = bo + 1
	goto ak
al:
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	dx = gJ + dw*33
	bo = bn + 1
	goto ag
ah:
	gI = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	dw = gI + dv*33
	bn = bm + 1
	goto al
b7:
	gH = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	dv = gH + r*33
	bm = e - ab + 1
	goto ah
b4:
	dA = r
	dB = N
	goto aj
b5:
	dy = r
	bp = N
	goto ak
b6:
	dw = r
	bn = N
	goto al
ai:
	goto cj
ca:
	dF = 0
	goto ai
w:
	g3 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ad = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, e, k, 0)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4438(m, p, ad, l1)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if g6&64 != 0 {
		goto c
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	dM = g7 - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dM
	if dM != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, ad)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto c
bY:
	if bt != 45 {
		goto w
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((gW-58)&255) < 246 {
		goto w
	}
	goto bZ
ck:
	if P == 0 {
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	g1 = Fn4453(m, p, g0, l1)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto c
k:
	goto ck
b1:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gY == 45 {
		goto cl
	}
	if O < 0 {
		P = ac
		goto k
	}
cm:
	P = 1
	goto k
cl:
	if O-1 < 0 {
		P = ac
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0 - O
	goto cm
}
func Fn1017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, f, i, r, k, L, x, N, s, O, P, y, as, t, Q int32
	var R, l, S, T, U, at, n, V, W, X, z, Y, A, B, Z, C int32
	var aa, D, o, ab, p, ac, E, u, ad, ae, F, af, q, ag, ah, G int32
	var v, ai, aj, h, j, H, I, ak, w, al, au, J, am, an, ao, av int32
	var d, e, g, K, ap, aq, ar int32
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	if l2 == b {
		goto n
	}
	c = l2 - b
	switch l0 {
	case 0:
		goto o
	default:
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	d = b + 1
	e = av
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2 + 1
	goto d
h:
	ap = 2
	if K != 255 {
		goto u
	}
	aq = ap
v:
	if K == 160 {
		goto w
	}
	ar = aq
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ar + b
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 4
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
y:
	if u == 255 {
		goto j
	}
	g = E
	goto b
z:
	if p != 255 {
		d = F
		e = p
		goto a
	}
	g = F
	goto b
t:
	h = l1 + b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((j+95)&255) <= 93 {
		goto A
	}
	switch j - 142 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if base.B2i32(j == 160)|base.B2i32(j == 255) != 0 {
		goto c
	}
	d = b + 1
	e = j
	goto a
s:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	ag = 255
	if base.B2i32(31 <= uint32((q+127)&ag))&base.B2i32(28 < uint32((q+32)&ag)) == 0 {
		goto D
	}
	ai = b + 1
	aj = base.I32_extend8_s(q)
	if base.B2i32(0 <= aj)|base.B2i32(uint32((aj+95)&255) < 63) != 0 {
		d = ai
		e = q
		goto a
	}
	g = ai
	goto b
q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((p+95)&255) <= 93 {
		goto E
	}
	ae = 1
	F = b + ae
	af = p - 142
	if base.B2i32(18 < uint32(af))|base.B2i32(ae<<(uint(af)%32)&262147 == 0) != 0 {
		goto z
	}
	g = F
	goto b
r:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((C+127)&255) <= 125 {
		goto F
	}
	d = b + 1
	e = C
	goto a
p:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((z+127)&255) <= 125 {
		goto G
	}
	d = b + 1
	e = z
	goto a
o:
	f = l1 + b
	i = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	r = i & 255
	if 0 <= i {
		goto H
	}
	if uint32(i) <= 4294967233 {
		goto c
	}
	if uint32(i) <= 4294967263 {
		goto I
	}
	if uint32(i) <= 4294967279 {
		goto J
	}
	if uint32(i) <= 4294967284 {
		goto K
	}
	goto c
H:
	d = b + 1
	e = r
	goto a
I:
	if uint32(c) <= 1 {
		goto c
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -64 <= k {
		goto L
	}
	N = r << 6 & 1984
	if uint32(N) <= 127 {
		goto e
	}
	d = b + 2
	e = N | k&63
	goto a
L:
	if 0 <= k {
		x = 1
		goto k
	}
	if uint32(k) < 4294967234 {
		x = 2
		goto k
	}
	if uint32(k) < 4294967285 {
		goto M
	}
	L = 2
N:
	x = L
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + b
	goto d
M:
	L = 1
	goto N
J:
	if 3 <= uint32(c) {
		goto O
	}
	if c != 2 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	t = as
l:
	if base.B2i32(uint32((t+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(t)) != 0 {
		goto c
	}
	if uint32(c) < 3 {
		goto e
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if base.B2i32(0 <= Q)|base.B2i32(uint32((Q+62)&255) <= 50) != 0 {
		goto e
	}
	goto f
P:
	R = b + 3
	if base.B2i32(uint32(y) < 55296)|base.B2i32(57343 < uint32(P)) != 0 {
		d = R
		e = y | O&63
		goto a
	}
	g = R
	goto b
O:
	s = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < s {
		t = s
		goto l
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -64 <= O {
		t = s
		goto l
	}
	P = r << 12 & 61440
	y = P | s&63<<6
	if 2047 < uint32(y) {
		goto P
	}
	goto f
K:
	if 4 <= uint32(c) {
		goto Q
	}
	if uint32(c) < 2 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	n = at
g:
	if base.B2i32(uint32((n+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(n)) != 0 {
		goto c
	}
	if c == 2 {
		goto e
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if base.B2i32(0 <= V)|base.B2i32(uint32((V+62)&255) <= 50) != 0 {
		goto e
	}
	if uint32(c) < 4 {
		goto f
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	if base.B2i32(0 <= W)|base.B2i32(uint32((W+62)&255) <= 50) != 0 {
		goto f
	}
	goto i
R:
	X = 63
	d = b + 4
	e = T&X | S&X<<6 | U
	goto a
Q:
	l = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < l {
		n = l
		goto g
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -65 < S {
		n = l
		goto g
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	if -64 <= T {
		n = l
		goto g
	}
	U = r<<18&1835008 | l&63<<12
	if 4293918719 < uint32(U-1114112) {
		goto R
	}
	goto i
G:
	Y = 1
	A = b + Y
	if uint32(c) <= uint32(Y) {
		g = A
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+l1))))
	Z = 255
	if base.B2i32(63 <= uint32((B+-64)&Z))&base.B2i32(93 < uint32((B+95)&Z)) != 0 {
		g = A
		goto b
	}
	d = b + 2
	e = z<<8 | B
	goto a
F:
	aa = 1
	D = b + aa
	if uint32(c) <= uint32(aa) {
		g = D
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(D+l1))))
	ab = 255
	if base.B2i32(63 <= uint32((o+-64)&ab))&base.B2i32(93 < uint32((o+95)&ab)) == 0 {
		goto S
	}
	if base.B2i32(o == 128)|base.B2i32(o == 255) == 0 {
		g = D
		goto b
	}
	goto e
S:
	d = b + 2
	e = C<<8 | o
	goto a
E:
	ac = 1
	E = b + ac
	if uint32(c) <= uint32(ac) {
		g = E
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(E+l1))))
	if uint32((u+95)&255) <= 93 {
		goto T
	}
	ad = u - 142
	if base.B2i32(18 < uint32(ad))|base.B2i32(int32(1)<<(uint(ad)%32)&262147 == 0) != 0 {
		goto y
	}
	goto j
T:
	d = b + 2
	e = p<<8 | u
	goto a
D:
	ah = 1
	G = b + ah
	if uint32(c) <= uint32(ah) {
		g = G
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(G+l1))))
	if base.B2i32(v == 127)|base.B2i32(188 < uint32((v+-64)&255)) == 0 {
		goto U
	}
	if uint32(v) <= 252 {
		g = G
		goto b
	}
	goto e
U:
	d = b + 2
	e = q<<8 | v
	goto a
A:
	if uint32(c) <= 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if 94 <= uint32((H+95)&255) {
		K = H
		goto h
	}
	d = b + 2
	e = j<<8 | H
	goto a
C:
	if 3 <= uint32(c) {
		goto V
	}
	if c != 2 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	J = au
m:
	am = 255
	an = J & am
	if base.B2i32(an == 160)|base.B2i32(an == am) == 0 {
		goto c
	}
	if 3 <= uint32(c) {
		goto W
	}
X:
	goto e
B:
	if uint32(c) <= 1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if 63 <= uint32((I+95)&255) {
		K = I
		goto h
	}
	d = b + 2
	e = I | 36352
	goto a
V:
	ak = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h+ak))))
	if uint32((w+ak)&255) < 162 {
		J = w
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if uint32((al+1)&255) < 162 {
		J = w
		goto m
	}
	d = b + 3
	e = w<<8 | al | 9371648
	goto a
W:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if base.B2i32(ao == 160)|base.B2i32(ao == 255) != 0 {
		goto f
	}
	goto X
u:
	aq = 1
	goto v
w:
	ar = ap
	goto x
}
func Fn1243(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ev, iU, c, bJ, bK, w, d, aE, ew, iV, iW, iX, iY, iZ, i0, i1 int32
	var i2, Q, ex, ai, i3, ey, bL, i4, ez, bM, i5, eA, bN, i6, eB, bO int32
	var i7, eC, bP, i8, eD, eE, i9, bQ, eF, ja, eG, eH, bd, jb, bR, jc int32
	var jd, aj, je, eI, jf, eJ, eK, eL, jg, eM, jh, bS, eN, ji, jj, jk int32
	var eO, jl, eP, jm, jn, jo, jp, be, jq, jr, js, jt, ju, eQ, jv, jw int32
	var jx, bT, bU, eR, x, e, aF, eS, jy, jz, jA, jB, jC, jD, jE, jF int32
	var R, eT, ak, jG, eU, bV, jH, eV, bW, jI, eW, bX, jJ, eX, bY, jK int32
	var eY, bZ, jL, eZ, e0, jM, b0, e1, jN, e2, e3, bf, jO, b1, jP, jQ int32
	var aG, e4, jR, jS, jT, e5, jU, b2, b3, e6, y, f, aH, e7, jV, jW int32
	var jX, jY, jZ, j0, j1, j2, S, e8, al, j3, e9, b4, j4, fa, b5, j5 int32
	var fb, b6, j6, fc, b7, j7, fd, b8, j8, fe, ff, j9, b9, fg, ka, fh int32
	var fi, bg, kb, ca, kc, kd, aI, fj, ke, kf, kg, fk, kh, cb, cc, fl int32
	var z, g, aJ, fm, ki, kj, kk, kl, km, kn, ko, kp, T, fn, am, kq int32
	var fo, cd, kr, fp, ce, ks, fq, cf, kt, fr, cg, ku, fs, ch, kv, ft int32
	var fu, kw, ci, fv, kx, fw, fx, bh, ky, cj, kz, kA, aK, fy, kB, kC int32
	var kD, fz, kE, ck, cl, fA, A, h, aL, fB, kF, kG, kH, kI, kJ, kK int32
	var kL, kM, U, fC, an, kN, fD, cm, kO, fE, cn, kP, fF, co, kQ, fG int32
	var cp, kR, fH, cq, kS, fI, fJ, kT, cr, fK, kU, fL, fM, bi, kV, cs int32
	var kW, kX, aM, fN, kY, kZ, k0, fO, k1, ct, cu, fP, B, i, aN, fQ int32
	var k2, k3, k4, k5, k6, k7, k8, k9, V, fR, ao, la, fS, cv, lb, fT int32
	var cw, lc, fU, cx, ld, fV, cy, le, fW, cz, lf, fX, fY, lg, cA, fZ int32
	var lh, f0, f1, bj, li, cB, lj, lk, aO, f2, ll, lm, ln, f3, lo, cC int32
	var cD, f4, C, j, aP, f5, lp, lq, lr, ls, lt, lu, lv, lw, W, f6 int32
	var ap, lx, f7, cE, ly, f8, cF, lz, f9, cG, lA, ga, cH, lB, gb, cI int32
	var lC, gc, gd, lD, cJ, ge, lE, gf, gg, bk, lF, cK, lG, lH, aQ, gh int32
	var lI, lJ, lK, gi, lL, cL, cM, gj, D, k, aR, gk, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, X, gl, aq, lU, gm, cN, lV, gn, cO, lW, gp, cP int32
	var lX, gq, cQ, lY, gr, cR, lZ, gs, gt, l2, cS, gu, l3, gv, gw, bl int32
	var l4, cT, l5, l6, aS, l7, l8, l9, ma, cU, mb, bm, cV, cW, gx, E int32
	var l, aT, gy, mc, md, me, mf, mg, mh, mi, mj, Y, gz, ar, mk, gA int32
	var cX, ml, gB, cY, mm, gC, cZ, mn, gD, c0, mo, gE, c1, mp, gF, gG int32
	var mq, c2, gH, mr, gI, gJ, bn, ms, c3, mt, mu, aU, gK, mv, mw, mx int32
	var bo, my, c4, c5, gL, F, n, aV, gM, mz, mA, mB, mC, mD, mE, mF int32
	var mG, Z, gN, as, mH, gO, c6, mI, gP, c7, mJ, gQ, c8, mK, gR, c9 int32
	var mL, gS, da, mM, gT, gU, mN, db, gV, mO, gW, gX, bp, mP, dc, mQ int32
	var mR, aW, gY, mS, mT, mU, bq, mV, gZ, dd, de, g0, G, o, aX, g1 int32
	var mW, mX, mY, mZ, m0, m1, m2, m3, aa, g2, at, m4, g3, df, m5, g4 int32
	var dg, m6, g5, dh, m7, g6, di, m8, g7, dj, m9, g8, g9, na, dk, ha int32
	var nb, hb, hc, br, nc, dl, nd, ne, aY, hd, nf, ng, nh, bs, ni, bt int32
	var dm, dn, H, p, aZ, he, nj, nk, nl, nm, nn, no, np, nq, ab, hf int32
	var au, nr, hg, do, ns, hh, dp, nt, hi, dq, nu, hj, dr, nv, hk, ds int32
	var nw, hl, hm, nx, dt, hn, ny, ho, hp, bu, nz, du, nA, nB, a0, hq int32
	var nC, nD, nE, bv, nF, dv, dw, hr, I, q, a1, hs, nG, nH, nI, nJ int32
	var nK, nL, nM, nN, ac, ht, av, nO, hu, dx, nP, hv, dy, nQ, hw, dz int32
	var nR, hx, dA, nS, hy, dB, nT, hz, hA, nU, dC, hB, nV, hC, hD, bw int32
	var nW, dD, nX, nY, a2, dE, nZ, n0, hE, n1, aw, hF, n2, n3, n4, n5 int32
	var hG, n6, n7, bx, dF, dG, J, r, a3, hH, n8, n9, oa, ob, oc, od int32
	var oe, of, ad, hI, ax, og, hJ, dH, oh, hK, dI, oi, hL, dJ, oj, hM int32
	var dK, ok, hN, dL, ol, hO, hP, om, dM, hQ, on, hR, hS, by, oo, dN int32
	var op, oq, a4, hT, or, os, ot, bz, ou, dO, dP, hU, K, s, a5, hV int32
	var ov, ow, ox, oy, oz, oA, oB, oC, ae, hW, ay, oD, hX, dQ, oE, hY int32
	var dR, oF, hZ, dS, oG, h0, dT, oH, h1, dU, oI, h2, h3, oJ, dV, h4 int32
	var oK, h5, h6, bA, oL, dW, oM, oN, a6, h7, oO, h8, oP, az, h9, oQ int32
	var oR, oS, oT, ia, oU, oV, aA, dX, dY, L, t, a7, ib, oW, oX, oY int32
	var oZ, o0, o1, o2, o3, af, ic, aB, o4, id, dZ, o5, ie, d0, o6, ig int32
	var d1, o7, ih, d2, o8, ii, d3, o9, ij, ik, pa, d4, il, pb, im, in int32
	var bB, pc, d5, pd, pe, a8, io, pf, pg, ph, bC, pi, d6, d7, ip, N int32
	var u, a9, iq, pj, pk, pl, pm, pn, po, pp, pq, ag, ir, aC, pr, is int32
	var d8, ps, it, d9, pt, iu, ea, pu, iv, eb, pv, iw, ec, pw, ix, iy int32
	var px, ed, iz, py, iA, iB, bD, pz, ee, pA, pB, ba, iC, pC, pD, pE int32
	var bE, pF, ef, eg, iD, O, v, bb, iE, pG, pH, pI, pJ, pK, pL, pM int32
	var pN, ah, iF, aD, pO, iG, eh, pP, iH, ei, pQ, iI, ej, pR, iJ, ek int32
	var pS, iK, el, pT, iL, iM, pU, em, iN, pV, iO, iP, bF, pW, en, pX int32
	var pY, bc, pZ, p0, p1, p2, iQ, p3 int32
	var bG, eo, ep, bH, eq, er, bI, es, et, p4, p5 int64
	var p6, p7, iR, P, iS, eu, iT float64
	ev = 0
	iU = m.G0
	c = iU - 32
	m.G0 = c
	bJ = 8471257
	bK = 11
	w = 5381
	d = ev
	aE = ev
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = bK + aE
	if 8 <= uint32(ew) {
		goto b0
	}
	ai = bJ - aE
	switch ew - 1 {
	case 0:
		goto b1
	case 1:
		eC = w
		bP = ai
		goto I
	case 2:
		goto b2
	case 3:
		eA = w
		bN = ai
		goto J
	case 4:
		goto b3
	case 5:
		ey = w
		bL = ai
		goto K
	case 6:
		goto b4
	default:
		bQ = w
	}
b5:
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eG = eF + (ja|bQ)<<2
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if eH == -1 {
		goto b7
	}
	bd = eH + eF
	jb = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if jb != bQ|-2147483648 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if bR == 0 {
		goto k
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if jc != bK {
		goto k
	}
	m.StepsLeft = b - 1
	jd = Fn6404(m, bR+16, bJ, bK)
	a = m.M
	b = m.StepsLeft
	if jd == 0 {
		aj = bd
		goto L
	}
k:
	eG = bd + 12
	goto b6
M:
	m.G0 = c + 32
	m.StepsLeft = b
	return
N:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eQ != 0 {
		goto b8
	}
b9:
	m.StepsLeft = b - 1
	jw = Fn925(m)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jw
	bG = -1
	bT = 8394915
	bU = 1
	eR = 0
	x = 5381
	e = eR
	aF = eR
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = bU + aF
	if 8 <= uint32(eS) {
		goto cb
	}
	ak = bT - aF
	switch eS - 1 {
	case 0:
		goto cc
	case 1:
		eY = x
		bZ = ak
		goto O
	case 2:
		goto cd
	case 3:
		eW = x
		bX = ak
		goto P
	case 4:
		goto ce
	case 5:
		eU = x
		bV = ak
		goto Q
	case 6:
		goto cf
	default:
		b0 = x
	}
cg:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e2 = e1 + (jN|b0)<<2
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if e3 == -1 {
		goto ci
	}
	bf = e3 + e1
	jO = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if jO != b0|-2147483648 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if b1 == 0 {
		goto l
	}
	jP = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if jP != bU {
		goto l
	}
	m.StepsLeft = b - 1
	jQ = Fn6404(m, b1+16, bT, bU)
	a = m.M
	b = m.StepsLeft
	if jQ == 0 {
		aG = bf
		goto R
	}
l:
	e2 = bf + 12
	goto ch
cj:
	if aj == 0 {
		goto N
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if je != 6 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(aj)))
	jf = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	eJ = *(*int32)(unsafe.Add(a, _consts[26]))
	if eJ != 0 {
		goto ck
	}
	eK = 9026020
cl:
	m.StepsLeft = b - 1
	eL = Fn1067(m, eI+16, jf, c+28, eK)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jh = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	if 0 < jh {
		goto cm
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eP != 0 {
		goto cn
	}
co:
	m.StepsLeft = b - 1
	jn = Fn927(m, eL+72)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jn
	jp = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(jp)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if jq&64 == 0 {
		goto cp
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be
cr:
	m.StepsLeft = b - 1
	Fn922(m, eL)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn931(m, jt)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	goto M
b0:
	iV = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))))
	iW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	iX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))))
	iY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))))
	iZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	i0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))))
	i1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))))
	i2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))))
	Q = 33
	ex = 8
	w = iV + (iW+(iX+(iY+(iZ+(i0+(i1+(i2+w*Q)*Q)*Q)*Q)*Q)*Q)*Q)*Q
	d = d + ex
	aE = aE - ex
	goto bZ
S:
	i9 = int32(*(*int8)(unsafe.Add(a, uint32(eE))))
	bQ = i9 + eD*33
	goto b5
I:
	i8 = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	eD = i8 + eC*33
	eE = bP + 1
	goto S
T:
	i7 = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	eC = i7 + eB*33
	bP = bO + 1
	goto I
J:
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	eB = i6 + eA*33
	bO = bN + 1
	goto T
U:
	i5 = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	eA = i5 + ez*33
	bN = bM + 1
	goto J
K:
	i4 = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	ez = i4 + ey*33
	bM = bL + 1
	goto U
b4:
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))))
	ey = i3 + w*33
	bL = bJ - aE + 1
	goto K
b1:
	eD = w
	eE = ai
	goto S
b2:
	eB = w
	bO = ai
	goto T
b3:
	ez = w
	bM = ai
	goto U
L:
	goto cj
b7:
	aj = 0
	goto L
ck:
	eK = eJ
	goto cl
a:
	m.StepsLeft = b
	return
cm:
	bS = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = int32(*(*int8)(unsafe.Add(a, uint32(bS)+8)))
	ji = *(*int32)(unsafe.Add(a, uint32(aj)))
	jj = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jk
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jj
	*(*int32)(unsafe.Add(a, uint32(c))) = ji
	if eN != 0 {
		goto cs
	}
	eO = 32
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(eO)
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8431650, c)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto cr
cs:
	eO = eN
	goto ct
cn:
	m.StepsLeft = b - 1
	Fn926(m, eP)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto co
cp:
	jr = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = jr + 1
	goto cq
b8:
	m.StepsLeft = b - 1
	Fn926(m, eQ)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto b9
m:
	jU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(jU))) = eo
	b2 = 8462190
	b3 = 1
	e6 = 0
	y = 5381
	f = e6
	aH = e6
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = b3 + aH
	if 8 <= uint32(e7) {
		goto cv
	}
	al = b2 - aH
	switch e7 - 1 {
	case 0:
		goto cw
	case 1:
		fd = y
		b8 = al
		goto V
	case 2:
		goto cx
	case 3:
		fb = y
		b6 = al
		goto W
	case 4:
		goto cy
	case 5:
		e9 = y
		b4 = al
		goto X
	case 6:
		goto cz
	default:
		b9 = y
	}
cA:
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fh = fg + (ka|b9)<<2
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	if fi == -1 {
		goto cC
	}
	bg = fi + fg
	kb = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if kb != b9|-2147483648 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if ca == 0 {
		goto n
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if kc != b3 {
		goto n
	}
	m.StepsLeft = b - 1
	kd = Fn6404(m, ca+16, b2, b3)
	a = m.M
	b = m.StepsLeft
	if kd == 0 {
		aI = bg
		goto Y
	}
n:
	fh = bg + 12
	goto cB
cD:
	if aG == 0 {
		eo = bG
		goto m
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if 6 < uint32(e4) {
		eo = bG
		goto m
	}
	if e4 == 4 {
		goto cE
	}
	m.StepsLeft = b - 1
	jS = Fn4559(m, aG, 0)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	e5 = jS
cF:
	eo = base.I64_extend_i32_s(e5)
	goto m
cb:
	jy = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))))
	jz = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	jA = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	jB = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	jC = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))))
	jD = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	jE = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	jF = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))))
	R = 33
	eT = 8
	x = jy + (jz+(jA+(jB+(jC+(jD+(jE+(jF+x*R)*R)*R)*R)*R)*R)*R)*R
	e = e + eT
	aF = aF - eT
	goto ca
Z:
	jM = int32(*(*int8)(unsafe.Add(a, uint32(e0))))
	b0 = jM + eZ*33
	goto cg
O:
	jL = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	eZ = jL + eY*33
	e0 = bZ + 1
	goto Z
aa:
	jK = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	eY = jK + eX*33
	bZ = bY + 1
	goto O
P:
	jJ = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	eX = jJ + eW*33
	bY = bX + 1
	goto aa
ab:
	jI = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	eW = jI + eV*33
	bX = bW + 1
	goto P
Q:
	jH = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	eV = jH + eU*33
	bW = bV + 1
	goto ab
cf:
	jG = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))))
	eU = jG + x*33
	bV = bT - aF + 1
	goto Q
cc:
	eZ = x
	e0 = ak
	goto Z
cd:
	eX = x
	bY = ak
	goto aa
ce:
	eV = x
	bW = ak
	goto ab
R:
	goto cD
ci:
	aG = 0
	goto R
cE:
	jR = *(*int32)(unsafe.Add(a, uint32(aG)))
	e5 = jR
	goto cF
o:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(kh)+8)) = ep
	bH = -1
	cb = 8517755
	cc = 1
	fl = 0
	z = 5381
	g = fl
	aJ = fl
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = cc + aJ
	if 8 <= uint32(fm) {
		goto cH
	}
	am = cb - aJ
	switch fm - 1 {
	case 0:
		goto cI
	case 1:
		fs = z
		ch = am
		goto ac
	case 2:
		goto cJ
	case 3:
		fq = z
		cf = am
		goto ad
	case 4:
		goto cK
	case 5:
		fo = z
		cd = am
		goto ae
	case 6:
		goto cL
	default:
		ci = z
	}
cM:
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	kx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fw = fv + (kx|ci)<<2
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if fx == -1 {
		goto cO
	}
	bh = fx + fv
	ky = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if ky != ci|-2147483648 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if cj == 0 {
		goto p
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if kz != cc {
		goto p
	}
	m.StepsLeft = b - 1
	kA = Fn6404(m, cj+16, cb, cc)
	a = m.M
	b = m.StepsLeft
	if kA == 0 {
		aK = bh
		goto af
	}
p:
	fw = bh + 12
	goto cN
cP:
	if aI == 0 {
		ep = bG
		goto o
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if 6 < uint32(fj) {
		ep = bG
		goto o
	}
	if fj == 4 {
		goto cQ
	}
	m.StepsLeft = b - 1
	kf = Fn4559(m, aI, 0)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	fk = kf
cR:
	ep = base.I64_extend_i32_s(fk)
	goto o
cv:
	jV = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))))
	jW = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))))
	jX = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))))
	jY = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))))
	jZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))))
	j0 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))))
	j1 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))))
	j2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))))
	S = 33
	e8 = 8
	y = jV + (jW+(jX+(jY+(jZ+(j0+(j1+(j2+y*S)*S)*S)*S)*S)*S)*S)*S
	f = f + e8
	aH = aH - e8
	goto cu
ag:
	j9 = int32(*(*int8)(unsafe.Add(a, uint32(ff))))
	b9 = j9 + fe*33
	goto cA
V:
	j8 = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	fe = j8 + fd*33
	ff = b8 + 1
	goto ag
ah:
	j7 = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	fd = j7 + fc*33
	b8 = b7 + 1
	goto V
W:
	j6 = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	fc = j6 + fb*33
	b7 = b6 + 1
	goto ah
ai:
	j5 = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	fb = j5 + fa*33
	b6 = b5 + 1
	goto W
X:
	j4 = int32(*(*int8)(unsafe.Add(a, uint32(b4))))
	fa = j4 + e9*33
	b5 = b4 + 1
	goto ai
cz:
	j3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))))
	e9 = j3 + y*33
	b4 = b2 - aH + 1
	goto X
cw:
	fe = y
	ff = al
	goto ag
cx:
	fc = y
	b7 = al
	goto ah
cy:
	fa = y
	b5 = al
	goto ai
Y:
	goto cP
cC:
	aI = 0
	goto Y
cQ:
	ke = *(*int32)(unsafe.Add(a, uint32(aI)))
	fk = ke
	goto cR
q:
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(kE)+16)) = eq
	ck = 8469867
	cl = 1
	fA = 0
	A = 5381
	h = fA
	aL = fA
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = cl + aL
	if 8 <= uint32(fB) {
		goto cT
	}
	an = ck - aL
	switch fB - 1 {
	case 0:
		goto cU
	case 1:
		fH = A
		cq = an
		goto aj
	case 2:
		goto cV
	case 3:
		fF = A
		co = an
		goto ak
	case 4:
		goto cW
	case 5:
		fD = A
		cm = an
		goto al
	case 6:
		goto cX
	default:
		cr = A
	}
cY:
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fL = fK + (kU|cr)<<2
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM == -1 {
		goto c0
	}
	bi = fM + fK
	kV = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if kV != cr|-2147483648 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if cs == 0 {
		goto r
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if kW != cl {
		goto r
	}
	m.StepsLeft = b - 1
	kX = Fn6404(m, cs+16, ck, cl)
	a = m.M
	b = m.StepsLeft
	if kX == 0 {
		aM = bi
		goto am
	}
r:
	fL = bi + 12
	goto cZ
c1:
	if aK == 0 {
		eq = bH
		goto q
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if 6 < uint32(fy) {
		eq = bH
		goto q
	}
	if fy == 4 {
		goto c2
	}
	m.StepsLeft = b - 1
	kC = Fn4559(m, aK, 0)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	fz = kC
c3:
	eq = base.I64_extend_i32_s(fz)
	goto q
cH:
	ki = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))))
	kj = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))))
	kk = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[53]))))
	kl = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))))
	km = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[55]))))
	kn = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[56]))))
	ko = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))))
	kp = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))))
	T = 33
	fn = 8
	z = ki + (kj+(kk+(kl+(km+(kn+(ko+(kp+z*T)*T)*T)*T)*T)*T)*T)*T
	g = g + fn
	aJ = aJ - fn
	goto cG
an:
	kw = int32(*(*int8)(unsafe.Add(a, uint32(fu))))
	ci = kw + ft*33
	goto cM
ac:
	kv = int32(*(*int8)(unsafe.Add(a, uint32(ch))))
	ft = kv + fs*33
	fu = ch + 1
	goto an
ao:
	ku = int32(*(*int8)(unsafe.Add(a, uint32(cg))))
	fs = ku + fr*33
	ch = cg + 1
	goto ac
ad:
	kt = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	fr = kt + fq*33
	cg = cf + 1
	goto ao
ap:
	ks = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	fq = ks + fp*33
	cf = ce + 1
	goto ad
ae:
	kr = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	fp = kr + fo*33
	ce = cd + 1
	goto ap
cL:
	kq = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))))
	fo = kq + z*33
	cd = cb - aJ + 1
	goto ae
cI:
	ft = z
	fu = am
	goto an
cJ:
	fr = z
	cg = am
	goto ao
cK:
	fp = z
	ce = am
	goto ap
af:
	goto c1
cO:
	aK = 0
	goto af
c2:
	kB = *(*int32)(unsafe.Add(a, uint32(aK)))
	fz = kB
	goto c3
s:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(k1)+24)) = er
	bI = -1
	ct = 8468312
	cu = 1
	fP = 0
	B = 5381
	i = fP
	aN = fP
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = cu + aN
	if 8 <= uint32(fQ) {
		goto c5
	}
	ao = ct - aN
	switch fQ - 1 {
	case 0:
		goto c6
	case 1:
		fW = B
		cz = ao
		goto aq
	case 2:
		goto c7
	case 3:
		fU = B
		cx = ao
		goto ar
	case 4:
		goto c8
	case 5:
		fS = B
		cv = ao
		goto as
	case 6:
		goto c9
	default:
		cA = B
	}
da:
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	lh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f0 = fZ + (lh|cA)<<2
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if f1 == -1 {
		goto dc
	}
	bj = f1 + fZ
	li = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if li != cA|-2147483648 {
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if cB == 0 {
		goto t
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	if lj != cu {
		goto t
	}
	m.StepsLeft = b - 1
	lk = Fn6404(m, cB+16, ct, cu)
	a = m.M
	b = m.StepsLeft
	if lk == 0 {
		aO = bj
		goto at
	}
t:
	f0 = bj + 12
	goto db
dd:
	if aM == 0 {
		er = bH
		goto s
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if 6 < uint32(fN) {
		er = bH
		goto s
	}
	if fN == 4 {
		goto de
	}
	m.StepsLeft = b - 1
	kZ = Fn4559(m, aM, 0)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	fO = kZ
df:
	er = base.I64_extend_i32_s(fO)
	goto s
cT:
	kF = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[59]))))
	kG = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[60]))))
	kH = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[61]))))
	kI = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[62]))))
	kJ = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[63]))))
	kK = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[64]))))
	kL = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[65]))))
	kM = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[66]))))
	U = 33
	fC = 8
	A = kF + (kG+(kH+(kI+(kJ+(kK+(kL+(kM+A*U)*U)*U)*U)*U)*U)*U)*U
	h = h + fC
	aL = aL - fC
	goto cS
au:
	kT = int32(*(*int8)(unsafe.Add(a, uint32(fJ))))
	cr = kT + fI*33
	goto cY
aj:
	kS = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	fI = kS + fH*33
	fJ = cq + 1
	goto au
av:
	kR = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	fH = kR + fG*33
	cq = cp + 1
	goto aj
ak:
	kQ = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	fG = kQ + fF*33
	cp = co + 1
	goto av
aw:
	kP = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	fF = kP + fE*33
	co = cn + 1
	goto ak
al:
	kO = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	fE = kO + fD*33
	cn = cm + 1
	goto aw
cX:
	kN = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[66]))))
	fD = kN + A*33
	cm = ck - aL + 1
	goto al
cU:
	fI = A
	fJ = an
	goto au
cV:
	fG = A
	cp = an
	goto av
cW:
	fE = A
	cn = an
	goto aw
am:
	goto dd
c0:
	aM = 0
	goto am
de:
	kY = *(*int32)(unsafe.Add(a, uint32(aM)))
	fO = kY
	goto df
u:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(lo)+32)) = es
	cC = 8432920
	cD = 1
	f4 = 0
	C = 5381
	j = f4
	aP = f4
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = cD + aP
	if 8 <= uint32(f5) {
		goto dh
	}
	ap = cC - aP
	switch f5 - 1 {
	case 0:
		goto di
	case 1:
		gb = C
		cI = ap
		goto ax
	case 2:
		goto dj
	case 3:
		f9 = C
		cG = ap
		goto ay
	case 4:
		goto dk
	case 5:
		f7 = C
		cE = ap
		goto az
	case 6:
		goto dl
	default:
		cJ = C
	}
dm:
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	lE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gf = ge + (lE|cJ)<<2
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if gg == -1 {
		goto do
	}
	bk = gg + ge
	lF = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if lF != cJ|-2147483648 {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if cK == 0 {
		goto v
	}
	lG = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if lG != cD {
		goto v
	}
	m.StepsLeft = b - 1
	lH = Fn6404(m, cK+16, cC, cD)
	a = m.M
	b = m.StepsLeft
	if lH == 0 {
		aQ = bk
		goto aA
	}
v:
	gf = bk + 12
	goto dn
dp:
	if aO == 0 {
		es = bI
		goto u
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if 6 < uint32(f2) {
		es = bI
		goto u
	}
	if f2 == 4 {
		goto dq
	}
	m.StepsLeft = b - 1
	lm = Fn4559(m, aO, 0)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	f3 = lm
dr:
	es = base.I64_extend_i32_s(f3)
	goto u
c5:
	k2 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[67]))))
	k3 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[68]))))
	k4 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[69]))))
	k5 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[70]))))
	k6 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[71]))))
	k7 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[72]))))
	k8 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[73]))))
	k9 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[74]))))
	V = 33
	fR = 8
	B = k2 + (k3+(k4+(k5+(k6+(k7+(k8+(k9+B*V)*V)*V)*V)*V)*V)*V)*V
	i = i + fR
	aN = aN - fR
	goto c4
aB:
	lg = int32(*(*int8)(unsafe.Add(a, uint32(fY))))
	cA = lg + fX*33
	goto da
aq:
	lf = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	fX = lf + fW*33
	fY = cz + 1
	goto aB
aC:
	le = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	fW = le + fV*33
	cz = cy + 1
	goto aq
ar:
	ld = int32(*(*int8)(unsafe.Add(a, uint32(cx))))
	fV = ld + fU*33
	cy = cx + 1
	goto aC
aD:
	lc = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	fU = lc + fT*33
	cx = cw + 1
	goto ar
as:
	lb = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	fT = lb + fS*33
	cw = cv + 1
	goto aD
c9:
	la = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[74]))))
	fS = la + B*33
	cv = ct - aN + 1
	goto as
c6:
	fX = B
	fY = ao
	goto aB
c7:
	fV = B
	cy = ao
	goto aC
c8:
	fT = B
	cw = ao
	goto aD
at:
	goto dp
dc:
	aO = 0
	goto at
dq:
	ll = *(*int32)(unsafe.Add(a, uint32(aO)))
	f3 = ll
	goto dr
w:
	lL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(lL)+40)) = et
	cL = 8476137
	cM = 1
	gj = 0
	D = 5381
	k = gj
	aR = gj
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = cM + aR
	if 8 <= uint32(gk) {
		goto dt
	}
	aq = cL - aR
	switch gk - 1 {
	case 0:
		goto du
	case 1:
		gr = D
		cR = aq
		goto aE
	case 2:
		goto dv
	case 3:
		gp = D
		cP = aq
		goto aF
	case 4:
		goto dw
	case 5:
		gm = D
		cN = aq
		goto aG
	case 6:
		goto dx
	default:
		cS = D
	}
dy:
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gv = gu + (l3|cS)<<2
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	if gw == -1 {
		goto dA
	}
	bl = gw + gu
	l4 = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if l4 != cS|-2147483648 {
		goto x
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if cT == 0 {
		goto x
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	if l5 != cM {
		goto x
	}
	m.StepsLeft = b - 1
	l6 = Fn6404(m, cT+16, cL, cM)
	a = m.M
	b = m.StepsLeft
	if l6 == 0 {
		aS = bl
		goto aH
	}
x:
	gv = bl + 12
	goto dz
dB:
	if aQ == 0 {
		et = bI
		goto w
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if 6 < uint32(gh) {
		et = bI
		goto w
	}
	if gh == 4 {
		goto dC
	}
	m.StepsLeft = b - 1
	lJ = Fn4559(m, aQ, 0)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	gi = lJ
dD:
	et = base.I64_extend_i32_s(gi)
	goto w
dh:
	lp = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[75]))))
	lq = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[76]))))
	lr = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[77]))))
	ls = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[78]))))
	lt = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[79]))))
	lu = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[80]))))
	lv = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[81]))))
	lw = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[82]))))
	W = 33
	f6 = 8
	C = lp + (lq+(lr+(ls+(lt+(lu+(lv+(lw+C*W)*W)*W)*W)*W)*W)*W)*W
	j = j + f6
	aP = aP - f6
	goto dg
aI:
	lD = int32(*(*int8)(unsafe.Add(a, uint32(gd))))
	cJ = lD + gc*33
	goto dm
ax:
	lC = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	gc = lC + gb*33
	gd = cI + 1
	goto aI
aJ:
	lB = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	gb = lB + ga*33
	cI = cH + 1
	goto ax
ay:
	lA = int32(*(*int8)(unsafe.Add(a, uint32(cG))))
	ga = lA + f9*33
	cH = cG + 1
	goto aJ
aK:
	lz = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	f9 = lz + f8*33
	cG = cF + 1
	goto ay
az:
	ly = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	f8 = ly + f7*33
	cF = cE + 1
	goto aK
dl:
	lx = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[82]))))
	f7 = lx + C*33
	cE = cC - aP + 1
	goto az
di:
	gc = C
	gd = ap
	goto aI
dj:
	ga = C
	cH = ap
	goto aJ
dk:
	f8 = C
	cF = ap
	goto aK
aA:
	goto dB
do:
	aQ = 0
	goto aA
dC:
	lI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gi = lI
	goto dD
dE:
	if aS != 0 {
		goto dF
	}
dG:
	bm = -1
	cV = 8394764
	cW = 7
	gx = 0
	E = 5381
	l = gx
	aT = gx
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = cW + aT
	if 8 <= uint32(gy) {
		goto dI
	}
	ar = cV - aT
	switch gy - 1 {
	case 0:
		goto dJ
	case 1:
		gE = E
		c1 = ar
		goto aL
	case 2:
		goto dK
	case 3:
		gC = E
		cZ = ar
		goto aM
	case 4:
		goto dL
	case 5:
		gA = E
		cX = ar
		goto aN
	case 6:
		goto dM
	default:
		c2 = E
	}
dN:
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	mr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gI = gH + (mr|c2)<<2
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if gJ == -1 {
		goto dP
	}
	bn = gJ + gH
	ms = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if ms != c2|-2147483648 {
		goto y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if c3 == 0 {
		goto y
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	if mt != cW {
		goto y
	}
	m.StepsLeft = b - 1
	mu = Fn6404(m, c3+16, cV, cW)
	a = m.M
	b = m.StepsLeft
	if mu == 0 {
		aU = bn
		goto aO
	}
y:
	gI = bn + 12
	goto dO
dt:
	lM = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[83]))))
	lN = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[84]))))
	lO = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[85]))))
	lP = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))))
	lQ = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))))
	lR = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[88]))))
	lS = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[89]))))
	lT = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[90]))))
	X = 33
	gl = 8
	D = lM + (lN+(lO+(lP+(lQ+(lR+(lS+(lT+D*X)*X)*X)*X)*X)*X)*X)*X
	k = k + gl
	aR = aR - gl
	goto ds
aP:
	l2 = int32(*(*int8)(unsafe.Add(a, uint32(gt))))
	cS = l2 + gs*33
	goto dy
aE:
	lZ = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	gs = lZ + gr*33
	gt = cR + 1
	goto aP
aQ:
	lY = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	gr = lY + gq*33
	cR = cQ + 1
	goto aE
aF:
	lX = int32(*(*int8)(unsafe.Add(a, uint32(cP))))
	gq = lX + gp*33
	cQ = cP + 1
	goto aQ
aR:
	lW = int32(*(*int8)(unsafe.Add(a, uint32(cO))))
	gp = lW + gn*33
	cP = cO + 1
	goto aF
aG:
	lV = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	gn = lV + gm*33
	cO = cN + 1
	goto aR
dx:
	lU = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[90]))))
	gm = lU + D*33
	cN = cL - aR + 1
	goto aG
du:
	gs = D
	gt = aq
	goto aP
dv:
	gq = D
	cQ = aq
	goto aQ
dw:
	gn = D
	cO = aq
	goto aR
aH:
	goto dE
dA:
	aS = 0
	goto aH
dF:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if l7 == 5 {
		goto dQ
	}
	m.StepsLeft = b - 1
	p7 = Fn4569(m, aS)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	iR = p7
dR:
	P = base.F64_mul(iR, float64(1e+06))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(P)&9223372036854775807) {
		goto dS
	}
	if base.F64_lt(P, float64(-2.147483648e+09))|base.F64_gt(P, float64(2.147483647e+09)) != 0 {
		goto dT
	}
	cU = base.I32_trunc_sat_f64_s(P)
aS:
	mb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(mb)+48)) = base.I64_extend_i32_s(cU)
	goto dG
dQ:
	p6 = *(*float64)(unsafe.Add(a, uint32(aS)))
	iR = p6
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn4555(m, P)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	cU = 0
	goto aS
dT:
	m.StepsLeft = b - 1
	Fn4555(m, P)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	iS = float64(4.294967296e+09)
	eu = base.F64_copysign(base.F64_sub(P, base.F64_mul(base.F64_trunc(base.F64_mul(P, float64(2.3283064365386963e-10))), iS)), P)
	if base.F64_lt(eu, float64(0)) != 0 {
		goto dU
	}
	iT = eu
dV:
	cU = base.I32_trunc_sat_f64_u(iT)
	goto aS
dU:
	iT = base.F64_add(base.F64_ceil(eu), iS)
	goto dV
d:
	my = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(my)+56)) = bo
	c4 = 8437402
	c5 = 16
	gL = 0
	F = 5381
	n = gL
	aV = gL
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = c5 + aV
	if 8 <= uint32(gM) {
		goto dX
	}
	as = c4 - aV
	switch gM - 1 {
	case 0:
		goto dY
	case 1:
		gS = F
		da = as
		goto aT
	case 2:
		goto dZ
	case 3:
		gQ = F
		c8 = as
		goto aU
	case 4:
		goto d0
	case 5:
		gO = F
		c6 = as
		goto aV
	case 6:
		goto d1
	default:
		db = F
	}
d2:
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	mO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gW = gV + (mO|db)<<2
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	if gX == -1 {
		goto d4
	}
	bp = gX + gV
	mP = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if mP != db|-2147483648 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if dc == 0 {
		goto z
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	if mQ != c5 {
		goto z
	}
	m.StepsLeft = b - 1
	mR = Fn6404(m, dc+16, c4, c5)
	a = m.M
	b = m.StepsLeft
	if mR == 0 {
		aW = bp
		goto aW
	}
z:
	gW = bp + 12
	goto d3
d5:
	if aU == 0 {
		bo = bm
		goto d
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if 6 < uint32(gK) {
		bo = bm
		goto d
	}
	if gK == 4 {
		goto d6
	}
	m.StepsLeft = b - 1
	mw = Fn4559(m, aU, 0)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	bo = mw
	goto d
dI:
	mc = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[91]))))
	md = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[92]))))
	me = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[93]))))
	mf = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))))
	mg = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[95]))))
	mh = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[96]))))
	mi = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[97]))))
	mj = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[98]))))
	Y = 33
	gz = 8
	E = mc + (md+(me+(mf+(mg+(mh+(mi+(mj+E*Y)*Y)*Y)*Y)*Y)*Y)*Y)*Y
	l = l + gz
	aT = aT - gz
	goto dH
aX:
	mq = int32(*(*int8)(unsafe.Add(a, uint32(gG))))
	c2 = mq + gF*33
	goto dN
aL:
	mp = int32(*(*int8)(unsafe.Add(a, uint32(c1))))
	gF = mp + gE*33
	gG = c1 + 1
	goto aX
aY:
	mo = int32(*(*int8)(unsafe.Add(a, uint32(c0))))
	gE = mo + gD*33
	c1 = c0 + 1
	goto aL
aM:
	mn = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	gD = mn + gC*33
	c0 = cZ + 1
	goto aY
aZ:
	mm = int32(*(*int8)(unsafe.Add(a, uint32(cY))))
	gC = mm + gB*33
	cZ = cY + 1
	goto aM
aN:
	ml = int32(*(*int8)(unsafe.Add(a, uint32(cX))))
	gB = ml + gA*33
	cY = cX + 1
	goto aZ
dM:
	mk = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[98]))))
	gA = mk + E*33
	cX = cV - aT + 1
	goto aN
dJ:
	gF = E
	gG = ar
	goto aX
dK:
	gD = E
	c0 = ar
	goto aY
dL:
	gB = E
	cY = ar
	goto aZ
aO:
	goto d5
dP:
	aU = 0
	goto aO
d6:
	mv = *(*int32)(unsafe.Add(a, uint32(aU)))
	bo = mv
	goto d
e:
	mV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mV)+60)) = bq
	gZ = -1
	dd = 8474930
	de = 17
	g0 = 0
	G = 5381
	o = g0
	aX = g0
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = de + aX
	if 8 <= uint32(g1) {
		goto d8
	}
	at = dd - aX
	switch g1 - 1 {
	case 0:
		goto d9
	case 1:
		g7 = G
		dj = at
		goto a0
	case 2:
		goto ea
	case 3:
		g5 = G
		dh = at
		goto a1
	case 4:
		goto eb
	case 5:
		g3 = G
		df = at
		goto a2
	case 6:
		goto ec
	default:
		dk = G
	}
ed:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	nb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hb = ha + (nb|dk)<<2
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	if hc == -1 {
		goto ef
	}
	br = hc + ha
	nc = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if nc != dk|-2147483648 {
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(br)+20))
	if dl == 0 {
		goto A
	}
	nd = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if nd != de {
		goto A
	}
	m.StepsLeft = b - 1
	ne = Fn6404(m, dl+16, dd, de)
	a = m.M
	b = m.StepsLeft
	if ne == 0 {
		aY = br
		goto a3
	}
A:
	hb = br + 12
	goto ee
eg:
	if aW == 0 {
		bq = bm
		goto e
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	if 6 < uint32(gY) {
		bq = bm
		goto e
	}
	if gY == 4 {
		goto eh
	}
	m.StepsLeft = b - 1
	mT = Fn4559(m, aW, 0)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	bq = mT
	goto e
dX:
	mz = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[99]))))
	mA = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[100]))))
	mB = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[101]))))
	mC = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[102]))))
	mD = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[103]))))
	mE = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[104]))))
	mF = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[105]))))
	mG = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[106]))))
	Z = 33
	gN = 8
	F = mz + (mA+(mB+(mC+(mD+(mE+(mF+(mG+F*Z)*Z)*Z)*Z)*Z)*Z)*Z)*Z
	n = n + gN
	aV = aV - gN
	goto dW
a4:
	mN = int32(*(*int8)(unsafe.Add(a, uint32(gU))))
	db = mN + gT*33
	goto d2
aT:
	mM = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	gT = mM + gS*33
	gU = da + 1
	goto a4
a5:
	mL = int32(*(*int8)(unsafe.Add(a, uint32(c9))))
	gS = mL + gR*33
	da = c9 + 1
	goto aT
aU:
	mK = int32(*(*int8)(unsafe.Add(a, uint32(c8))))
	gR = mK + gQ*33
	c9 = c8 + 1
	goto a5
a6:
	mJ = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	gQ = mJ + gP*33
	c8 = c7 + 1
	goto aU
aV:
	mI = int32(*(*int8)(unsafe.Add(a, uint32(c6))))
	gP = mI + gO*33
	c7 = c6 + 1
	goto a6
d1:
	mH = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[106]))))
	gO = mH + F*33
	c6 = c4 - aV + 1
	goto aV
dY:
	gT = F
	gU = as
	goto a4
dZ:
	gR = F
	c9 = as
	goto a5
d0:
	gP = F
	c7 = as
	goto a6
aW:
	goto eg
d4:
	aW = 0
	goto aW
eh:
	mS = *(*int32)(unsafe.Add(a, uint32(aW)))
	bq = mS
	goto e
f:
	ni = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ni)+64)) = bs
	bt = 0
	dm = 8402475
	dn = 6
	H = 5381
	p = bt
	aZ = bt
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = dn + aZ
	if 8 <= uint32(he) {
		goto ej
	}
	au = dm - aZ
	switch he - 1 {
	case 0:
		goto ek
	case 1:
		hk = H
		ds = au
		goto a7
	case 2:
		goto el
	case 3:
		hi = H
		dq = au
		goto a8
	case 4:
		goto em
	case 5:
		hg = H
		do = au
		goto a9
	case 6:
		goto en
	default:
		dt = H
	}
eo:
	hn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ny = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ho = hn + (ny|dt)<<2
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	if hp == -1 {
		goto eq
	}
	bu = hp + hn
	nz = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if nz != dt|-2147483648 {
		goto B
	}
	du = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if du == 0 {
		goto B
	}
	nA = *(*int32)(unsafe.Add(a, uint32(du)+12))
	if nA != dn {
		goto B
	}
	m.StepsLeft = b - 1
	nB = Fn6404(m, du+16, dm, dn)
	a = m.M
	b = m.StepsLeft
	if nB == 0 {
		a0 = bu
		goto ba
	}
B:
	ho = bu + 12
	goto ep
er:
	if aY == 0 {
		bs = gZ
		goto f
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if 6 < uint32(hd) {
		bs = gZ
		goto f
	}
	if hd == 4 {
		goto es
	}
	m.StepsLeft = b - 1
	ng = Fn4559(m, aY, 0)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	bs = ng
	goto f
d8:
	mW = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[107]))))
	mX = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[108]))))
	mY = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[109]))))
	mZ = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[110]))))
	m0 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[111]))))
	m1 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[112]))))
	m2 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[113]))))
	m3 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[114]))))
	aa = 33
	g2 = 8
	G = mW + (mX+(mY+(mZ+(m0+(m1+(m2+(m3+G*aa)*aa)*aa)*aa)*aa)*aa)*aa)*aa
	o = o + g2
	aX = aX - g2
	goto d7
bb:
	na = int32(*(*int8)(unsafe.Add(a, uint32(g9))))
	dk = na + g8*33
	goto ed
a0:
	m9 = int32(*(*int8)(unsafe.Add(a, uint32(dj))))
	g8 = m9 + g7*33
	g9 = dj + 1
	goto bb
bc:
	m8 = int32(*(*int8)(unsafe.Add(a, uint32(di))))
	g7 = m8 + g6*33
	dj = di + 1
	goto a0
a1:
	m7 = int32(*(*int8)(unsafe.Add(a, uint32(dh))))
	g6 = m7 + g5*33
	di = dh + 1
	goto bc
bd:
	m6 = int32(*(*int8)(unsafe.Add(a, uint32(dg))))
	g5 = m6 + g4*33
	dh = dg + 1
	goto a1
a2:
	m5 = int32(*(*int8)(unsafe.Add(a, uint32(df))))
	g4 = m5 + g3*33
	dg = df + 1
	goto bd
ec:
	m4 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[114]))))
	g3 = m4 + G*33
	df = dd - aX + 1
	goto a2
d9:
	g8 = G
	g9 = at
	goto bb
ea:
	g6 = G
	di = at
	goto bc
eb:
	g4 = G
	dg = at
	goto bd
a3:
	goto er
ef:
	aY = 0
	goto a3
es:
	nf = *(*int32)(unsafe.Add(a, uint32(aY)))
	bs = nf
	goto f
g:
	nF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nF)+68)) = bv
	dv = 8412775
	dw = 4
	hr = 0
	I = 5381
	q = hr
	a1 = hr
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = dw + a1
	if 8 <= uint32(hs) {
		goto eu
	}
	av = dv - a1
	switch hs - 1 {
	case 0:
		goto ev
	case 1:
		hy = I
		dB = av
		goto be
	case 2:
		goto ew
	case 3:
		hw = I
		dz = av
		goto bf
	case 4:
		goto ex
	case 5:
		hu = I
		dx = av
		goto bg
	case 6:
		goto ey
	default:
		dC = I
	}
ez:
	hB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hC = hB + (nV|dC)<<2
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	if hD == -1 {
		goto eB
	}
	bw = hD + hB
	nW = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if nW != dC|-2147483648 {
		goto C
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if dD == 0 {
		goto C
	}
	nX = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	if nX != dw {
		goto C
	}
	m.StepsLeft = b - 1
	nY = Fn6404(m, dD+16, dv, dw)
	a = m.M
	b = m.StepsLeft
	if nY == 0 {
		a2 = bw
		goto bh
	}
C:
	hC = bw + 12
	goto eA
eC:
	if a0 == 0 {
		bv = bt
		goto g
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if 6 < uint32(hq) {
		bv = bt
		goto g
	}
	if hq == 4 {
		goto eD
	}
	m.StepsLeft = b - 1
	nD = Fn4559(m, a0, 0)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	bv = nD
	goto g
ej:
	nj = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[115]))))
	nk = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[116]))))
	nl = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[117]))))
	nm = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[118]))))
	nn = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[119]))))
	no = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[120]))))
	np = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[121]))))
	nq = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[122]))))
	ab = 33
	hf = 8
	H = nj + (nk+(nl+(nm+(nn+(no+(np+(nq+H*ab)*ab)*ab)*ab)*ab)*ab)*ab)*ab
	p = p + hf
	aZ = aZ - hf
	goto ei
bi:
	nx = int32(*(*int8)(unsafe.Add(a, uint32(hm))))
	dt = nx + hl*33
	goto eo
a7:
	nw = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	hl = nw + hk*33
	hm = ds + 1
	goto bi
bj:
	nv = int32(*(*int8)(unsafe.Add(a, uint32(dr))))
	hk = nv + hj*33
	ds = dr + 1
	goto a7
a8:
	nu = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	hj = nu + hi*33
	dr = dq + 1
	goto bj
bk:
	nt = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	hi = nt + hh*33
	dq = dp + 1
	goto a8
a9:
	ns = int32(*(*int8)(unsafe.Add(a, uint32(do))))
	hh = ns + hg*33
	dp = do + 1
	goto bk
en:
	nr = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[122]))))
	hg = nr + H*33
	do = dm - aZ + 1
	goto a9
ek:
	hl = H
	hm = au
	goto bi
el:
	hj = H
	dr = au
	goto bj
em:
	hh = H
	dp = au
	goto bk
ba:
	goto eC
eq:
	a0 = 0
	goto ba
eD:
	nC = *(*int32)(unsafe.Add(a, uint32(a0)))
	bv = nC
	goto g
b:
	bx = 0
	dF = 8483328
	dG = 12
	J = 5381
	r = bx
	a3 = bx
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = dG + a3
	if 8 <= uint32(hH) {
		goto eF
	}
	ax = dF - a3
	switch hH - 1 {
	case 0:
		goto eG
	case 1:
		hN = J
		dL = ax
		goto bl
	case 2:
		goto eH
	case 3:
		hL = J
		dJ = ax
		goto bm
	case 4:
		goto eI
	case 5:
		hJ = J
		dH = ax
		goto bn
	case 6:
		goto eJ
	default:
		dM = J
	}
eK:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	on = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hR = hQ + (on|dM)<<2
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if hS == -1 {
		goto eM
	}
	by = hS + hQ
	oo = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if oo != dM|-2147483648 {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(by)+20))
	if dN == 0 {
		goto D
	}
	op = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	if op != dG {
		goto D
	}
	m.StepsLeft = b - 1
	oq = Fn6404(m, dN+16, dF, dG)
	a = m.M
	b = m.StepsLeft
	if oq == 0 {
		a4 = by
		goto bo
	}
D:
	hR = by + 12
	goto eL
bp:
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(n7)+72)) = -1
	goto b
eN:
	if a2 == 0 {
		goto bp
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if dE == 2 {
		goto eO
	}
	if 6 < uint32(dE) {
		goto bp
	}
	if dE == 6 {
		goto eP
	}
	m.StepsLeft = b - 1
	hE = Fn4570(m, a2)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	aw = hE
	hF = hE
eQ:
	m.StepsLeft = b - 1
	p4 = Fn6399(m, hF+16)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(n3)+72)) = p4
	if aw == 0 {
		goto b
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if n4&64 != 0 {
		goto b
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	hG = n5 - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hG
	if hG != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, aw)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	goto b
eu:
	nG = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[123]))))
	nH = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[124]))))
	nI = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[125]))))
	nJ = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[126]))))
	nK = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[127]))))
	nL = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[128]))))
	nM = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[129]))))
	nN = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[130]))))
	ac = 33
	ht = 8
	I = nG + (nH+(nI+(nJ+(nK+(nL+(nM+(nN+I*ac)*ac)*ac)*ac)*ac)*ac)*ac)*ac
	q = q + ht
	a1 = a1 - ht
	goto et
bq:
	nU = int32(*(*int8)(unsafe.Add(a, uint32(hA))))
	dC = nU + hz*33
	goto ez
be:
	nT = int32(*(*int8)(unsafe.Add(a, uint32(dB))))
	hz = nT + hy*33
	hA = dB + 1
	goto bq
br:
	nS = int32(*(*int8)(unsafe.Add(a, uint32(dA))))
	hy = nS + hx*33
	dB = dA + 1
	goto be
bf:
	nR = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	hx = nR + hw*33
	dA = dz + 1
	goto br
bs:
	nQ = int32(*(*int8)(unsafe.Add(a, uint32(dy))))
	hw = nQ + hv*33
	dz = dy + 1
	goto bf
bg:
	nP = int32(*(*int8)(unsafe.Add(a, uint32(dx))))
	hv = nP + hu*33
	dy = dx + 1
	goto bs
ey:
	nO = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[130]))))
	hu = nO + I*33
	dx = dv - a1 + 1
	goto bg
ev:
	hz = I
	hA = av
	goto bq
ew:
	hx = I
	dA = av
	goto br
ex:
	hv = I
	dy = av
	goto bs
bh:
	goto eN
eB:
	a2 = 0
	goto bh
eO:
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(nZ)+72)) = -9999999
	goto b
eP:
	n0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	aw = 0
	hF = n0
	goto eQ
h:
	ou = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ou)+80)) = bz
	dO = 8403616
	dP = 14
	hU = 0
	K = 5381
	s = hU
	a5 = hU
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = dP + a5
	if 8 <= uint32(hV) {
		goto eS
	}
	ay = dO - a5
	switch hV - 1 {
	case 0:
		goto eT
	case 1:
		h1 = K
		dU = ay
		goto bt
	case 2:
		goto eU
	case 3:
		hZ = K
		dS = ay
		goto bu
	case 4:
		goto eV
	case 5:
		hX = K
		dQ = ay
		goto bv
	case 6:
		goto eW
	default:
		dV = K
	}
eX:
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	oK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h5 = h4 + (oK|dV)<<2
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if h6 == -1 {
		goto eZ
	}
	bA = h6 + h4
	oL = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if oL != dV|-2147483648 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if dW == 0 {
		goto E
	}
	oM = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	if oM != dP {
		goto E
	}
	m.StepsLeft = b - 1
	oN = Fn6404(m, dW+16, dO, dP)
	a = m.M
	b = m.StepsLeft
	if oN == 0 {
		a6 = bA
		goto bw
	}
E:
	h5 = bA + 12
	goto eY
e0:
	if a4 == 0 {
		bz = bx
		goto h
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+8)))
	if 6 < uint32(hT) {
		bz = bx
		goto h
	}
	if hT == 4 {
		goto e1
	}
	m.StepsLeft = b - 1
	os = Fn4559(m, a4, 0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	bz = os
	goto h
eF:
	n8 = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[131]))))
	n9 = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[132]))))
	oa = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[133]))))
	ob = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[134]))))
	oc = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[135]))))
	od = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[136]))))
	oe = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[137]))))
	of = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[138]))))
	ad = 33
	hI = 8
	J = n8 + (n9+(oa+(ob+(oc+(od+(oe+(of+J*ad)*ad)*ad)*ad)*ad)*ad)*ad)*ad
	r = r + hI
	a3 = a3 - hI
	goto eE
bx:
	om = int32(*(*int8)(unsafe.Add(a, uint32(hP))))
	dM = om + hO*33
	goto eK
bl:
	ol = int32(*(*int8)(unsafe.Add(a, uint32(dL))))
	hO = ol + hN*33
	hP = dL + 1
	goto bx
by:
	ok = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	hN = ok + hM*33
	dL = dK + 1
	goto bl
bm:
	oj = int32(*(*int8)(unsafe.Add(a, uint32(dJ))))
	hM = oj + hL*33
	dK = dJ + 1
	goto by
bz:
	oi = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	hL = oi + hK*33
	dJ = dI + 1
	goto bm
bn:
	oh = int32(*(*int8)(unsafe.Add(a, uint32(dH))))
	hK = oh + hJ*33
	dI = dH + 1
	goto bz
eJ:
	og = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[138]))))
	hJ = og + J*33
	dH = dF - a3 + 1
	goto bn
eG:
	hO = J
	hP = ax
	goto bx
eH:
	hM = J
	dK = ax
	goto by
eI:
	hK = J
	dI = ax
	goto bz
bo:
	goto e0
eM:
	a4 = 0
	goto bo
e1:
	or = *(*int32)(unsafe.Add(a, uint32(a4)))
	bz = or
	goto h
c:
	aA = 0
	dX = 8477268
	dY = 21
	L = 5381
	t = aA
	a7 = aA
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = dY + a7
	if 8 <= uint32(ib) {
		goto e3
	}
	aB = dX - a7
	switch ib - 1 {
	case 0:
		goto e4
	case 1:
		ii = L
		d3 = aB
		goto bA
	case 2:
		goto e5
	case 3:
		ig = L
		d1 = aB
		goto bB
	case 4:
		goto e6
	case 5:
		id = L
		dZ = aB
		goto bC
	case 6:
		goto e7
	default:
		d4 = L
	}
e8:
	il = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	pb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	im = il + (pb|d4)<<2
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	if in == -1 {
		goto fa
	}
	bB = in + il
	pc = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if pc != d4|-2147483648 {
		goto F
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if d5 == 0 {
		goto F
	}
	pd = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	if pd != dY {
		goto F
	}
	m.StepsLeft = b - 1
	pe = Fn6404(m, d5+16, dX, dY)
	a = m.M
	b = m.StepsLeft
	if pe == 0 {
		a8 = bB
		goto bD
	}
F:
	im = bB + 12
	goto e9
bE:
	oV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(oV)+88)) = -1
	goto c
fb:
	if a6 == 0 {
		goto bE
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if 6 < uint32(h7) {
		goto bE
	}
	if h7 == 6 {
		goto fc
	}
	m.StepsLeft = b - 1
	h8 = Fn4570(m, a6)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	az = h8
	h9 = h8
fd:
	m.StepsLeft = b - 1
	p5 = Fn6399(m, h9+16)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	oR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(oR)+88)) = p5
	if az == 0 {
		goto c
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if oS&64 != 0 {
		goto c
	}
	oT = *(*int32)(unsafe.Add(a, uint32(az)))
	ia = oT - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = ia
	if ia != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, az)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	goto c
eS:
	ov = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[139]))))
	ow = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[140]))))
	ox = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[141]))))
	oy = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[142]))))
	oz = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[143]))))
	oA = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[144]))))
	oB = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[145]))))
	oC = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[146]))))
	ae = 33
	hW = 8
	K = ov + (ow+(ox+(oy+(oz+(oA+(oB+(oC+K*ae)*ae)*ae)*ae)*ae)*ae)*ae)*ae
	s = s + hW
	a5 = a5 - hW
	goto eR
bF:
	oJ = int32(*(*int8)(unsafe.Add(a, uint32(h3))))
	dV = oJ + h2*33
	goto eX
bt:
	oI = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	h2 = oI + h1*33
	h3 = dU + 1
	goto bF
bG:
	oH = int32(*(*int8)(unsafe.Add(a, uint32(dT))))
	h1 = oH + h0*33
	dU = dT + 1
	goto bt
bu:
	oG = int32(*(*int8)(unsafe.Add(a, uint32(dS))))
	h0 = oG + hZ*33
	dT = dS + 1
	goto bG
bH:
	oF = int32(*(*int8)(unsafe.Add(a, uint32(dR))))
	hZ = oF + hY*33
	dS = dR + 1
	goto bu
bv:
	oE = int32(*(*int8)(unsafe.Add(a, uint32(dQ))))
	hY = oE + hX*33
	dR = dQ + 1
	goto bH
eW:
	oD = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[146]))))
	hX = oD + K*33
	dQ = dO - a5 + 1
	goto bv
eT:
	h2 = K
	h3 = ay
	goto bF
eU:
	h0 = K
	dT = ay
	goto bG
eV:
	hY = K
	dR = ay
	goto bH
bw:
	goto fb
eZ:
	a6 = 0
	goto bw
fc:
	oO = *(*int32)(unsafe.Add(a, uint32(a6)))
	az = 0
	h9 = oO
	goto fd
i:
	pi = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pi)+96)) = bC
	d6 = 8477290
	d7 = 21
	ip = 0
	N = 5381
	u = ip
	a9 = ip
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = d7 + a9
	if 8 <= uint32(iq) {
		goto ff
	}
	aC = d6 - a9
	switch iq - 1 {
	case 0:
		goto fg
	case 1:
		iw = N
		ec = aC
		goto bI
	case 2:
		goto fh
	case 3:
		iu = N
		ea = aC
		goto bJ
	case 4:
		goto fi
	case 5:
		is = N
		d8 = aC
		goto bK
	case 6:
		goto fj
	default:
		ed = N
	}
fk:
	iz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	py = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	iA = iz + (py|ed)<<2
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	if iB == -1 {
		goto fm
	}
	bD = iB + iz
	pz = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if pz != ed|-2147483648 {
		goto G
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if ee == 0 {
		goto G
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	if pA != d7 {
		goto G
	}
	m.StepsLeft = b - 1
	pB = Fn6404(m, ee+16, d6, d7)
	a = m.M
	b = m.StepsLeft
	if pB == 0 {
		ba = bD
		goto bL
	}
G:
	iA = bD + 12
	goto fl
fn:
	if a8 == 0 {
		bC = aA
		goto i
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+8)))
	if 6 < uint32(io) {
		bC = aA
		goto i
	}
	if io == 4 {
		goto fo
	}
	m.StepsLeft = b - 1
	pg = Fn4559(m, a8, 0)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	bC = pg
	goto i
e3:
	oW = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[147]))))
	oX = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[148]))))
	oY = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[149]))))
	oZ = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[150]))))
	o0 = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[151]))))
	o1 = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[152]))))
	o2 = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[153]))))
	o3 = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[154]))))
	af = 33
	ic = 8
	L = oW + (oX+(oY+(oZ+(o0+(o1+(o2+(o3+L*af)*af)*af)*af)*af)*af)*af)*af
	t = t + ic
	a7 = a7 - ic
	goto e2
bM:
	pa = int32(*(*int8)(unsafe.Add(a, uint32(ik))))
	d4 = pa + ij*33
	goto e8
bA:
	o9 = int32(*(*int8)(unsafe.Add(a, uint32(d3))))
	ij = o9 + ii*33
	ik = d3 + 1
	goto bM
bN:
	o8 = int32(*(*int8)(unsafe.Add(a, uint32(d2))))
	ii = o8 + ih*33
	d3 = d2 + 1
	goto bA
bB:
	o7 = int32(*(*int8)(unsafe.Add(a, uint32(d1))))
	ih = o7 + ig*33
	d2 = d1 + 1
	goto bN
bO:
	o6 = int32(*(*int8)(unsafe.Add(a, uint32(d0))))
	ig = o6 + ie*33
	d1 = d0 + 1
	goto bB
bC:
	o5 = int32(*(*int8)(unsafe.Add(a, uint32(dZ))))
	ie = o5 + id*33
	d0 = dZ + 1
	goto bO
e7:
	o4 = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[154]))))
	id = o4 + L*33
	dZ = dX - a7 + 1
	goto bC
e4:
	ij = L
	ik = aB
	goto bM
e5:
	ih = L
	d2 = aB
	goto bN
e6:
	ie = L
	d0 = aB
	goto bO
bD:
	goto fn
fa:
	a8 = 0
	goto bD
fo:
	pf = *(*int32)(unsafe.Add(a, uint32(a8)))
	bC = pf
	goto i
j:
	pF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pF)+100)) = bE
	ef = 8463647
	eg = 13
	iD = 0
	O = 5381
	v = iD
	bb = iD
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = eg + bb
	if 8 <= uint32(iE) {
		goto fq
	}
	aD = ef - bb
	switch iE - 1 {
	case 0:
		goto fr
	case 1:
		iK = O
		el = aD
		goto bP
	case 2:
		goto fs
	case 3:
		iI = O
		ej = aD
		goto bQ
	case 4:
		goto ft
	case 5:
		iG = O
		eh = aD
		goto bR
	case 6:
		goto fu
	default:
		em = O
	}
fv:
	iN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	pV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	iO = iN + (pV|em)<<2
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	if iP == -1 {
		goto fx
	}
	bF = iP + iN
	pW = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if pW != em|-2147483648 {
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if en == 0 {
		goto H
	}
	pX = *(*int32)(unsafe.Add(a, uint32(en)+12))
	if pX != eg {
		goto H
	}
	m.StepsLeft = b - 1
	pY = Fn6404(m, en+16, ef, eg)
	a = m.M
	b = m.StepsLeft
	if pY == 0 {
		bc = bF
		goto bS
	}
H:
	iO = bF + 12
	goto fw
fy:
	if ba == 0 {
		bE = aA
		goto j
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+8)))
	if 6 < uint32(iC) {
		bE = aA
		goto j
	}
	if iC == 4 {
		goto fz
	}
	m.StepsLeft = b - 1
	pD = Fn4559(m, ba, 0)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	bE = pD
	goto j
ff:
	pj = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[155]))))
	pk = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[156]))))
	pl = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[157]))))
	pm = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[158]))))
	pn = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[159]))))
	po = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[160]))))
	pp = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[161]))))
	pq = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[162]))))
	ag = 33
	ir = 8
	N = pj + (pk+(pl+(pm+(pn+(po+(pp+(pq+N*ag)*ag)*ag)*ag)*ag)*ag)*ag)*ag
	u = u + ir
	a9 = a9 - ir
	goto fe
bT:
	px = int32(*(*int8)(unsafe.Add(a, uint32(iy))))
	ed = px + ix*33
	goto fk
bI:
	pw = int32(*(*int8)(unsafe.Add(a, uint32(ec))))
	ix = pw + iw*33
	iy = ec + 1
	goto bT
bU:
	pv = int32(*(*int8)(unsafe.Add(a, uint32(eb))))
	iw = pv + iv*33
	ec = eb + 1
	goto bI
bJ:
	pu = int32(*(*int8)(unsafe.Add(a, uint32(ea))))
	iv = pu + iu*33
	eb = ea + 1
	goto bU
bV:
	pt = int32(*(*int8)(unsafe.Add(a, uint32(d9))))
	iu = pt + it*33
	ea = d9 + 1
	goto bJ
bK:
	ps = int32(*(*int8)(unsafe.Add(a, uint32(d8))))
	it = ps + is*33
	d9 = d8 + 1
	goto bV
fj:
	pr = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[162]))))
	is = pr + N*33
	d8 = d6 - a9 + 1
	goto bK
fg:
	ix = N
	iy = aC
	goto bT
fh:
	iv = N
	eb = aC
	goto bU
fi:
	it = N
	d9 = aC
	goto bV
bL:
	goto fy
fm:
	ba = 0
	goto bL
fz:
	pC = *(*int32)(unsafe.Add(a, uint32(ba)))
	bE = pC
	goto j
fA:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	if bc != 0 {
		goto fB
	}
fC:
	p3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p3)
	goto M
fq:
	pG = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[163]))))
	pH = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[164]))))
	pI = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[165]))))
	pJ = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[166]))))
	pK = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[167]))))
	pL = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[168]))))
	pM = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[169]))))
	pN = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[170]))))
	ah = 33
	iF = 8
	O = pG + (pH+(pI+(pJ+(pK+(pL+(pM+(pN+O*ah)*ah)*ah)*ah)*ah)*ah)*ah)*ah
	v = v + iF
	bb = bb - iF
	goto fp
bW:
	pU = int32(*(*int8)(unsafe.Add(a, uint32(iM))))
	em = pU + iL*33
	goto fv
bP:
	pT = int32(*(*int8)(unsafe.Add(a, uint32(el))))
	iL = pT + iK*33
	iM = el + 1
	goto bW
bX:
	pS = int32(*(*int8)(unsafe.Add(a, uint32(ek))))
	iK = pS + iJ*33
	el = ek + 1
	goto bP
bQ:
	pR = int32(*(*int8)(unsafe.Add(a, uint32(ej))))
	iJ = pR + iI*33
	ek = ej + 1
	goto bX
bY:
	pQ = int32(*(*int8)(unsafe.Add(a, uint32(ei))))
	iI = pQ + iH*33
	ej = ei + 1
	goto bQ
bR:
	pP = int32(*(*int8)(unsafe.Add(a, uint32(eh))))
	iH = pP + iG*33
	ei = eh + 1
	goto bY
fu:
	pO = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[170]))))
	iG = pO + O*33
	eh = ef - bb + 1
	goto bR
fr:
	iL = O
	iM = aD
	goto bW
fs:
	iJ = O
	ek = aD
	goto bX
ft:
	iH = O
	ei = aD
	goto bY
bS:
	goto fA
fx:
	bc = 0
	goto bS
fB:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	if pZ == 4 {
		goto fD
	}
	m.StepsLeft = b - 1
	p1 = Fn4559(m, bc, 0)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	iQ = p1
fE:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iQ
	goto fC
fD:
	p0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	iQ = p0
	goto fE
}
func Fn1431(m *base.Module, l0 int32, l1 int32) {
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
	ax = Fn674(m, V, aw)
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
	ay = 8595707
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
	bA = Fn681(m, X, j+12, az)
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
	Fn657(m, R, T, 0, U, S)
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
	Fn656(m, av, 4)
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
	F = Fn4886(m, i, aN, 24)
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
	A = Fn4889(m, e, 1, s, 24)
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
	aB = Fn674(m, Y, aA)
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
	aE = Fn678(m, aD, aC)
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
	bH = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH
	goto b
s:
	m.StepsLeft = b - 1
	Fn669(m, 3)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn664(m, 4, 8566208, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	q = Fn4886(m, i, 1, 24)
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
	E = Fn4886(m, af, c, i&-8+24)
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
	x = Fn4889(m, e, 1, G, 24)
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
	y = Fn4884(m, G&-8+24)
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
	t = Fn4884(m, s&-8+24)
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
func Fn1563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, c, d, aw, ax, ay, I, az, aA, aB, aC, J, aD, aE, aF, aG int32
	var aH, aI, K, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, r, aZ, a0, L, a1, a2, a3, a4, s, a5, a6, N, a7 int32
	var a8, a9, ba, t, bb, bc, O, bd, be, bf, bg, u, bh, bi, P, Q int32
	var bj, bk, bl, v, bm, f, bn, bo, bp, bq, i, br, R, bs, bt, bu int32
	var bv, S, T, x, n, bw, bx, by, bz, bA, bB, bC, U, bD, V, y int32
	var z, W, g, e, o, X, bE, bF, bG, bH, bI, bJ, bK, bL, h, Y int32
	var j, bM, Z, A, bN, aa, B, bO, ab, C, bP, ac, D, bQ, ad, E int32
	var bR, ae, af, bS, F, ag, bT, ah, ai, w, bU, G, bV, bW, aj, ak int32
	var bX, bY, al, bZ, am, k, b0, an, ao, b1, ap, b2, p, b3, H, aq int32
	var b4, b5, b6, l, b7, ar, as, b8, at, b9, q, ca, au, cb, cc int32
	var cd, ce, cf int64
	_, _ = bs, bB
	av = m.G0
	c = av - 448
	m.G0 = c
	d = c + 116
	base.MemoryFill(m, d, int32(0), int32(332))
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, 8485646, 13, 1)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9218016
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10208420
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ax
	m.StepsLeft = b - 1
	I = Fn744(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = I
	base.MemoryFill(m, d, int32(0), int32(332))
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, 8485622, 23, 1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10208420
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aB
	m.StepsLeft = b - 1
	J = Fn744(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = I
	m.StepsLeft = b - 1
	Fn743(m, J, 1, c+80)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = J
	aF = *(*int32)(unsafe.Add(a, _consts[173]))
	base.MemoryFill(m, d, int32(0), int32(332))
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, 8437006, 18, 1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10208420
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aH
	m.StepsLeft = b - 1
	K = Fn741(m, d, aF, 8192)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = K
	base.MemoryFill(m, d, int32(0), int32(332))
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, 8437126, 30, 1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10208420
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aL
	m.StepsLeft = b - 1
	aN = Fn741(m, d, K, 8192)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = aN
	aP = *(*int32)(unsafe.Add(a, _consts[176]))
	base.MemoryFill(m, d, int32(0), int32(332))
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, 8450186, 22, 1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10208420
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aR
	m.StepsLeft = b - 1
	aT = Fn741(m, d, aP, 8192)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = aT
	aV = *(*int32)(unsafe.Add(a, _consts[171]))
	base.MemoryFill(m, d, int32(0), int32(332))
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, 8561826, 21, 1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9218096
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10208420
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aX
	m.StepsLeft = b - 1
	r = Fn741(m, d, 0, 8224)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aV
	m.StepsLeft = b - 1
	Fn743(m, r, 1, c - -64)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = r
	*(*int32)(unsafe.Add(a, uint32(r)+252)) = 515
	L = 11213648
	*(*int32)(unsafe.Add(a, uint32(r)+240)) = L
	base.MemoryCopy(m, L, int32(10208420), int32(104))
	*(*int32)(unsafe.Add(a, _consts[179])) = 516
	*(*int32)(unsafe.Add(a, _consts[180])) = 517
	*(*int32)(unsafe.Add(a, _consts[181])) = 8
	a1 = *(*int32)(unsafe.Add(a, _consts[171]))
	base.MemoryFill(m, d, int32(0), int32(332))
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, 8563274, 33, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9218384
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10208420
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a3
	m.StepsLeft = b - 1
	s = Fn741(m, d, 0, 8224)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	m.StepsLeft = b - 1
	Fn743(m, s, 1, c+48)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = s
	*(*int32)(unsafe.Add(a, uint32(s)+252)) = 518
	N = 11213756
	*(*int32)(unsafe.Add(a, uint32(s)+240)) = N
	base.MemoryCopy(m, N, int32(10208420), int32(104))
	*(*int32)(unsafe.Add(a, _consts[183])) = 516
	*(*int32)(unsafe.Add(a, _consts[184])) = 517
	*(*int32)(unsafe.Add(a, _consts[185])) = 8
	a7 = *(*int32)(unsafe.Add(a, _consts[171]))
	base.MemoryFill(m, d, int32(0), int32(332))
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, 8443206, 32, 1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9218672
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10208420
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a9
	m.StepsLeft = b - 1
	t = Fn741(m, d, 0, 8224)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	m.StepsLeft = b - 1
	Fn743(m, t, 1, c+32)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = t
	*(*int32)(unsafe.Add(a, uint32(t)+252)) = 519
	O = 11213864
	*(*int32)(unsafe.Add(a, uint32(t)+240)) = O
	base.MemoryCopy(m, O, int32(10208420), int32(104))
	*(*int32)(unsafe.Add(a, _consts[187])) = 516
	*(*int32)(unsafe.Add(a, _consts[188])) = 517
	*(*int32)(unsafe.Add(a, _consts[189])) = 8
	bd = *(*int32)(unsafe.Add(a, _consts[172]))
	base.MemoryFill(m, d, int32(0), int32(332))
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, 8482601, 20, 1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9218944
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10208420
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bf
	m.StepsLeft = b - 1
	u = Fn741(m, d, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	m.StepsLeft = b - 1
	Fn743(m, u, 1, c+16)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = u
	*(*int32)(unsafe.Add(a, uint32(u)+252)) = 520
	P = 11213972
	*(*int32)(unsafe.Add(a, uint32(u)+240)) = P
	base.MemoryCopy(m, P, int32(10208420), int32(104))
	*(*int32)(unsafe.Add(a, _consts[191])) = 517
	*(*int32)(unsafe.Add(a, _consts[192])) = 8
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[193])) = Q
	base.MemoryFill(m, d, Q, int32(332))
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, 8438108, 17, 1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9219008
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10208420
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bk
	m.StepsLeft = b - 1
	v = Fn741(m, d, 0, 8224)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	m.StepsLeft = b - 1
	f = Fn4825(m, 24)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bp
	bq = int32(*(*uint16)(unsafe.Add(a, _consts[195])))
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bq)
	m.StepsLeft = b - 1
	i = Fn4825(m, 32)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(i))) = 644245094401
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+29)) = uint8(R)
	cd = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(i)+21)) = cd
	ce = *(*int64)(unsafe.Add(a, _consts[197]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	cf = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cf
	m.StepsLeft = b - 1
	bs = Fn751(m, v, f, c+96, 129, R, c+8)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bu&64 != 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	S = bv - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6429(m, f)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, _consts[198])) = v
	*(*int32)(unsafe.Add(a, uint32(v)+252)) = 521
	T = 11214080
	*(*int32)(unsafe.Add(a, uint32(v)+240)) = T
	base.MemoryCopy(m, T, int32(10208420), int32(104))
	*(*int32)(unsafe.Add(a, _consts[199])) = 522
	*(*int32)(unsafe.Add(a, _consts[200])) = 16
	x = 0
	*(*int32)(unsafe.Add(a, _consts[201])) = x
	m.StepsLeft = b - 1
	n = Fn259(m, 8391663, x, x)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn261(m, n, 8459531, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn261(m, n, 8507697, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn261(m, n, 8507686, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn261(m, n, 8459497, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[202])) = n
	m.StepsLeft = b - 1
	bB = Fn391(m, 8561900, 15, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn391(m, 8535736, 11, 1, 5, l1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	y = 8477878
	z = 9
	W = 0
	g = 5381
	e = W
	o = W
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = z + o
	if 8 <= uint32(X) {
		goto l
	}
	j = y - o
	switch X - 1 {
	case 0:
		goto m
	case 1:
		ad = g
		E = j
		goto d
	case 2:
		goto n
	case 3:
		ab = g
		C = j
		goto e
	case 4:
		goto o
	case 5:
		Z = g
		A = j
		goto f
	case 6:
		goto p
	default:
		F = g
	}
q:
	ag = *(*int32)(unsafe.Add(a, uint32(V)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ah = ag + (bT|F)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == -1 {
		goto s
	}
	w = ai + ag
	bU = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bU != F|-2147483648 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if G == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if bV != z {
		goto b
	}
	m.StepsLeft = b - 1
	bW = Fn6404(m, G+16, y, z)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		aj = w
		goto g
	}
b:
	ah = w + 12
	goto r
a:
	m.StepsLeft = b
	return 0
t:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	bX = *(*int32)(unsafe.Add(a, _consts[203]))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+336))
	al = 2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	am = 0
	m.StepsLeft = b - 1
	k = Fn243(m, ak+32, bY, al, base.B2i32(bZ != al), am, am)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[203]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+372))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = ao
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if b1&64 != 0 {
		goto u
	}
	ap = 262
v:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ap
	b2 = *(*int32)(unsafe.Add(a, uint32(an)+340))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = b2
	m.StepsLeft = b - 1
	p = Fn4825(m, 64)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 180388626432
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	base.MemoryCopy(m, p+16, int32(8515186), int32(42))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+58)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = p
	aq = *(*int32)(unsafe.Add(a, _consts[203]))
	b4 = *(*int32)(unsafe.Add(a, uint32(aq)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)+336))
	b6 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	l = Fn243(m, U+24, b5, 2, base.B2i32(b6&-256 != 2147483392), H, H)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[203]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+368))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = as
	b8 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if b8&64 != 0 {
		goto w
	}
	at = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = at
	b9 = *(*int32)(unsafe.Add(a, uint32(ar)+340))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = b9
	m.StepsLeft = b - 1
	q = Fn4825(m, 72)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 219043332096
	*(*int64)(unsafe.Add(a, uint32(q))) = 644245094401
	base.MemoryCopy(m, q+16, int32(8561848), int32(51))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+67)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = q
	cb = *(*int32)(unsafe.Add(a, _consts[203]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+112))
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = cc
	m.G0 = c + 448
	m.StepsLeft = b
	return au
l:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[204]))))
	bF = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[205]))))
	bG = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))))
	bH = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[207]))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[208]))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[209]))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[210]))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[211]))))
	h = 33
	Y = 8
	g = bE + (bF+(bG+(bH+(bI+(bJ+(bK+(bL+g*h)*h)*h)*h)*h)*h)*h)*h
	e = e + Y
	o = o - Y
	goto k
h:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	F = bS + ae*33
	goto q
d:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ae = bR + ad*33
	af = E + 1
	goto h
i:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ad = bQ + ac*33
	E = D + 1
	goto d
e:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ac = bP + ab*33
	D = C + 1
	goto i
j:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	ab = bO + aa*33
	C = B + 1
	goto e
f:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	aa = bN + Z*33
	B = A + 1
	goto j
p:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[211]))))
	Z = bM + g*33
	A = y - o + 1
	goto f
m:
	ae = g
	af = j
	goto h
n:
	ac = g
	D = j
	goto i
o:
	aa = g
	B = j
	goto j
g:
	goto t
s:
	aj = 0
	goto g
u:
	ap = 6
	goto v
w:
	at = 6
	goto x
}
func Fn1700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a0, c, a1, ai, a2, a3, O, aj, ak, al, am, an, ao, P, A int32
	var Q, R, S, a4, a5, a6, ap, i, u, B, aq, a7, a8, a9, ba, T int32
	var bb, U, bc, bd, d, be, ar, C, as, bf, k, V, bg, v, bh, at int32
	var au, bi, av, W, bj, bk, bl, bm, aw, D, bn, l, bo, ax, ay, bp int32
	var bq, br, bs, bt, w, az, aA, aB, bu, E, j, F, bv, aC, bw, bx int32
	var aD, p, n, X, by, bz, aE, aF, aG, bA, bB, G, bC, bD, aH, bE int32
	var bF, bG, aI, x, Y, aJ, aK, bH, H, I, bI, bJ, o, y, bK, J int32
	var Z, q, aL, bL, bM, aa, bN, aM, e, aN, aO, bO, bP, ab, bQ, aP int32
	var ac, aQ, bR, bS, bT, aR, bU, ad, bV, f, g, bW, bX, r, bY, aS int32
	var aT, bZ, b0, b1, b2, b3, b4, s, K, b5, b6, b7, ae, b8, t, aU int32
	var aV, b9, ca, cb, cc, cd, L, ce, cf, cg, ch, z, aW, af, ag, ah int32
	var ci, aX, cj, ck, cl, cm, cn, co, cp, aY, cq int32
	var N, cr, aZ, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG int64
	_, _, _, _, _, _, _ = a7, a8, a9, b0, b2, ca, cc
	h = 0
	N = 0
	a0 = m.G0
	c = a0 - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = N
	if l2 == 1 {
		goto o
	}
	if l3|l4 == 0 {
		goto p
	}
	aj = 8476136
	ak = 603
	if base.B2i32(l3 == 0)|l4 != 0 {
		goto q
	}
	al = aj
	am = ak
r:
	P = al
	A = 604
	Q = h
	R = am
	S = 0
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 232
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 280
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 284
	m.StepsLeft = b - 1
	a5 = Fn694(m, a4, P, c+32)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == -1 {
		goto d
	}
	ap = A
	i = Q
	u = R
	B = S
	aq = A
s:
	base.MemoryCopy(m, c+88, int32(11293976), int32(48))
	a7 = 11294024
	cr = *(*int64)(unsafe.Add(a, _consts[212]))
	aZ = 0
	*(*int64)(unsafe.Add(a, _consts[212])) = aZ
	a8 = 11294032
	cs = *(*int64)(unsafe.Add(a, _consts[213]))
	*(*int64)(unsafe.Add(a, _consts[213])) = aZ
	a9 = 11294040
	ba = *(*int32)(unsafe.Add(a, _consts[214]))
	T = 0
	*(*int32)(unsafe.Add(a, _consts[214])) = T
	*(*uint8)(unsafe.Add(a, _consts[215])) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cs
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cr
	bb = *(*int32)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	U = Fn4876(m, bb, 4, T)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	d = Fn4876(m, bd, 4, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ar = 0
	if base.B2i32(l3 == ar)|base.B2i32(l2 != 1) == ar {
		goto t
	}
	if uint32(l2) < 2 {
		goto h
	}
	if l4 == 0 {
		goto h
	}
	C = i
	as = B
u:
	base.MemoryCopy(m, int32(11293976), as, int32(48))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, _consts[214])) = bf
	ct = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, _consts[213])) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, _consts[212])) = cu
h:
	k = h
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+284))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(bg) <= uint32(k) {
		goto w
	}
	v = V + k<<4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if bh != 7 {
		goto x
	}
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ax = 24
	ay = bo*ax + ax
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bp&128 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	bs = Fn4873(m, ay)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	w = bs
z:
	az = k << 2
	*(*int32)(unsafe.Add(a, uint32(d+az))) = w
	aA = az + U
	*(*int32)(unsafe.Add(a, uint32(aA))) = w
	aB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bu&4 != 0 {
		goto A
	}
	p = aB
	n = w
	X = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(by) <= uint32(X) {
		aF = n
		goto i
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if bz != 0 {
		goto C
	}
	aE = n
D:
	p = p + 24
	n = aE
	X = X + 1
	goto B
d:
	m.G0 = c + 288
	m.StepsLeft = b
	return
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 232
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 280
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 284
	if l3 != 0 {
		goto E
	}
	ai = 8568975
F:
	m.StepsLeft = b - 1
	a2 = Fn694(m, a1, ai, c+16)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == -1 {
		goto d
	}
	if l3 != 0 {
		goto G
	}
	O = 592
H:
	ap = O
	i = h
	u = O
	B = h
	aq = 579
	goto s
E:
	ai = 8476136
	goto F
a:
	m.StepsLeft = b
	return
G:
	O = 603
	goto H
q:
	an = 605
	ao = 0
	if l3|base.B2i32(l4 == ao) == ao {
		goto I
	}
	P = 8475932
	A = an
	Q = c + 136
	R = ak
	S = c + 184
	goto g
p:
	al = 8568975
	am = 592
	goto r
I:
	P = aj
	A = an
	Q = c + 160
	R = 592
	S = c + 232
	goto g
t:
	C = c + 160
	as = c + 232
	goto u
c:
	aW = 0
	af = aW
	ag = aW
	ah = U
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(af) < uint32(ci) {
		goto K
	}
	base.MemoryCopy(m, int32(11293976), c+88, int32(48))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, _consts[214])) = cn
	cF = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, _consts[213])) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, _consts[212])) = cG
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, U)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cq + 1
	goto d
w:
	G = *(*int32)(unsafe.Add(a, uint32(V)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	if bC == 0 {
		goto j
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if bD&192 != 0 {
		goto j
	}
	aH = 1
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if bE == aH {
		aI = G
		x = aH
		goto L
	}
j:
	m.StepsLeft = b - 1
	bF = Fn4433(m, G)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aI = bF
	x = 0
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	Y = 1
	aJ = base.B2i32(uint32(Y) < uint32(l2))
	aK = 0
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	H = aK
	I = bH
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if bI == 0 {
		z = x
		goto c
	}
	if aJ&base.B2i32(l4 != aK) != 0 {
		goto M
	}
N:
	o = H
	y = 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(y) < uint32(bK) {
		goto P
	}
	if o != 0 {
		ae = o
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	s = b4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = s + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+32))))
	if b5 == 0 {
		z = x
		goto c
	}
	if l2 != 1 {
		goto Q
	}
	m.StepsLeft = b - 1
	b6 = m.T0[u].(func(*base.Module, int32, int32) int32)(m, s, K)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		s = K
		goto l
	}
R:
	H = o
	I = s + 24
	goto e
x:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if at == 10 {
		goto S
	}
	av = v
	W = at
T:
	switch W {
	case 0:
		aw = 8463491
		goto m
	default:
	case 2:
		goto U
	case 3:
		goto V
	case 8:
		goto W
	}
	m.StepsLeft = b - 1
	bm = Fn652(m, W)
	a = m.M
	b = m.StepsLeft
	D = bm
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn663(m, k+1, 8456212, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = k
	z = h
	goto c
S:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	av = au + 8
	W = bi
	goto T
m:
	D = aw
	goto f
V:
	aw = 8477641
	goto m
U:
	D = 8481743
	goto f
W:
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	D = bl + 16
	goto f
y:
	m.StepsLeft = b - 1
	bq = Fn4825(m, ay)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	w = bq
	goto z
i:
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if 2 <= uint32(aG) {
		goto X
	}
Y:
	k = k + 1
	goto v
A:
	E = aB
	j = w
	F = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(bv) <= uint32(F) {
		aF = j
		goto i
	}
	aC = E + 8
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bw != 0 {
		goto aa
	}
	aD = j
ab:
	E = E + 16
	j = aD
	F = F + 1
	goto Z
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(aC)))
	cv = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(j))) = cv
	aD = j + 24
	goto ab
C:
	cw = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cy
	aE = n + 24
	goto D
X:
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.StepsLeft = b - 1
	Fn64(m, bA, aG, 24, ap, 606)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto Y
M:
	base.MemoryCopy(m, int32(11293976), B, int32(48))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, _consts[214])) = bJ
	cz = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, _consts[213])) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, _consts[212])) = cA
	goto N
k:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = b8 + 32
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(t-12)))
	if aV == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	cc = Fn4459(m, aU, aV)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
ae:
	L = t - 8
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ce == 0 {
		z = x
		goto c
	}
	if l2 == 1 {
		goto af
	}
	if uint32(Y) < uint32(l2) {
		H = ae
		I = L
		goto e
	}
ag:
	t = t + 24
	goto ac
P:
	J = d + y<<2
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if l2&Y != 0 {
		goto ah
	}
	if uint32(l2) < 2 {
		f = Z
		g = o
		goto b
	}
	e = Z
	aN = o
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = e + 8
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bO == 0 {
		ac = aN
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ab = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, bP, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if ab <= 0 {
		ac = ab
		goto n
	}
	aP = e + 24
	*(*int32)(unsafe.Add(a, uint32(J))) = aP
	e = aP
	aN = ab
	goto ai
b:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bW == 0 {
		goto aj
	}
	if g != 0 {
		ae = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = f + 24
	o = 0
	y = y + 1
	goto O
ah:
	q = Z
	aL = o
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if bL == 0 {
		f = q
		g = aL
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aa = m.T0[u].(func(*base.Module, int32, int32) int32)(m, bM, q)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aa <= 0 {
		f = q
		g = aa
		goto b
	}
	aM = q + 24
	*(*int32)(unsafe.Add(a, uint32(J))) = aM
	q = aM
	aL = aa
	goto ak
al:
	if ac != 0 {
		f = e
		g = ac
		goto b
	}
	aQ = 0
	if l2 != 6 {
		f = e
		g = aQ
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bR == 0 {
		f = e
		g = aQ
		goto b
	}
	if l3 != 0 {
		goto am
	}
an:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aR = m.T0[u].(func(*base.Module, int32, int32) int32)(m, bT, e)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ad = 0
	if base.B2i32(l4 == ad)|base.B2i32(aR == ad) != 0 {
		f = e
		g = base.B2i32(aR != ad)
		goto b
	}
	base.MemoryCopy(m, int32(11293976), B, int32(48))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, _consts[214])) = bV
	cD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, _consts[213])) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, _consts[212])) = cE
	f = e
	g = 1
	goto b
n:
	goto al
am:
	base.MemoryCopy(m, int32(11293976), c+232, int32(48))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, _consts[214])) = bS
	cB = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, _consts[213])) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, _consts[212])) = cC
	goto an
aj:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	r = bX + 24
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(r-16))))
	if bY == 0 {
		z = x
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(r-4)))
	if aT == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	b2 = Fn4459(m, aS, aT)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
aq:
	r = r + 24
	goto ao
ap:
	bZ = *(*int32)(unsafe.Add(a, uint32(r-8)))
	m.StepsLeft = b - 1
	b0 = Fn4462(m, aS, bZ)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto aq
Q:
	if aJ == 0 {
		s = K
		goto l
	}
	goto R
ad:
	b9 = *(*int32)(unsafe.Add(a, uint32(t-16)))
	m.StepsLeft = b - 1
	ca = Fn4462(m, aU, b9)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto ae
af:
	cf = *(*int32)(unsafe.Add(a, uint32(d+y<<2)))
	m.StepsLeft = b - 1
	cg = m.T0[u].(func(*base.Module, int32, int32) int32)(m, L, cf)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if 0 <= cg {
		H = ae
		I = L
		goto e
	}
	goto ag
K:
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+284))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+ag)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+4)))
	if cl&128 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn4827(m, aX)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
as:
	af = af + 1
	ag = ag + 16
	ah = ah + 4
	goto J
ar:
	m.StepsLeft = b - 1
	Fn6429(m, aX)
	a = m.M
	b = m.StepsLeft
	goto as
}
func Fn1702(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cN, g, cO, cP, cQ, z, f, cR, c, ar, as, at, bk, bl, cS, cT int32
	var R, cU, cV, bm, cW, cX, cY, j, bn, cZ, c0, k, S, au, bo, c1 int32
	var c2, c3, bp, T, bq, br, c4, c5, c6, c7, c8, bs, c9, da, db, bt int32
	var dc, av, dd, de, df, A, aw, ax, bu, dg, U, bv, ay, bw, dh, bx int32
	var di, dj, l, by, az, dk, dl, dm, B, aA, aB, bz, dn, V, bA, bB int32
	var bC, aC, do, d, n, aD, aE, dp, W, bD, C, dq, aF, aG, bE, bF int32
	var o, X, dr, ds, bG, p, D, Y, dt, du, dv, bH, dw, bI, dx, bJ int32
	var bK, Z, dy, dz, aH, dA, E, F, dB, dC, dD, bL, dE, bM, dF, bN int32
	var bO, aa, dG, dH, aI, bP, bQ, dI, dJ, aJ, aK, dK, bR, aL, bS, ab int32
	var ac, dL, bT, dM, dN, bU, aM, bV, aN, bW, G, dO, dP, bX, dQ, i int32
	var dR, ad, dS, dT, bY, dU, dV, dW, aO, h, bZ, aP, b0, ae, dX, dY int32
	var b1, q, b2, dZ, aQ, H, aR, d0, aS, aT, I, b3, d1, af, b4, aU int32
	var d2, aV, b5, e, r, aW, aX, d3, ag, b6, J, d4, aY, aZ, b7, b8 int32
	var s, ah, d5, d6, b9, t, K, ai, d7, d8, d9, ca, ea, cb, eb, cc int32
	var cd, aj, ec, ed, a0, ee, L, ef, eg, eh, ce, ei, cf, ej, cg, ch int32
	var ak, ek, el, a1, ci, cj, em, en, a2, a3, eo, ck, a4, cl, al, am int32
	var ep, cm, eq, er, cn, a5, co, a6, cp, N, es, et, cq, eu, u, ev int32
	var cr, ew, a7, a8, ex, ey, cs, ez, ct, eA, O, a9, ba, P, cu, an int32
	var bb, bc, eB, eC, eD, eE, cv, cw, eF, eG, eH, eI, eJ, cx, cy, cz int32
	var eK, eL, cA, eM, bd, eN, eO, v, w, be, bf, eP, ao, cB, Q, eQ int32
	var bg, bh, cC, cD, x, ap, eR, eS, cE, y, eT, eU, eV, eW, eX, eY int32
	var eZ, cF, e0, cG, e1, cH, bi, cI, cJ, e2, cK, bj, e3, e4, e5, e6 int32
	var cL, aq, e7, cM, e8 int32
	_, _, _, _, _, _, _, _, _, _ = c5, c7, di, dI, em, eC, eF, eI, eU, eW
	cN = m.G0
	g = cN - 16
	m.G0 = g
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 12
	m.StepsLeft = b - 1
	cP = Fn694(m, cO, 8568975, g)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == -1 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 2 <= uint32(z) {
		goto U
	}
	cM = 0
	m.StepsLeft = b - 1
	Fn1700(m, l0, l1, 1, cM, cM)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
x:
	m.G0 = g + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
U:
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cR = m.G0
	c = cR - 80
	m.G0 = c
	ar = 0
	as = f + 8
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == z {
		goto W
	}
	cG = ar + 1
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cH = as + 16
	if e1 == 7 {
		ar = cG
		as = cH
		goto V
	}
	bi = cH - 24
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+8)))
	if cI == 10 {
		goto X
	}
	cK = bi
	bj = cI
Y:
	switch bj {
	case 0:
		cL = 8463491
		goto y
	default:
	case 2:
		goto Z
	case 3:
		goto aa
	case 8:
		goto ab
	}
	m.StepsLeft = b - 1
	e6 = Fn652(m, bj)
	a = m.M
	b = m.StepsLeft
	aq = e6
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	m.StepsLeft = b - 1
	Fn663(m, cG, 8456212, c)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
f:
	m.G0 = c + 80
	goto x
W:
	at = f
	bk = -1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = bk + 1
	if z == bl {
		goto ad
	}
	cS = *(*int32)(unsafe.Add(a, uint32(at)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+24))
	if cT != 0 {
		at = at + 16
		bk = bl
		goto ac
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if cU == 0 {
		goto z
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if cV&192 != 0 {
		goto z
	}
	bm = 1
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if cW == bm {
		j = R
		bn = bm
		goto ae
	}
z:
	m.StepsLeft = b - 1
	cX = Fn4433(m, R)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	j = cX
	bn = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = c0
	S = 0
	au = cZ
	bo = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au != 0 {
		goto ag
	}
	if bn == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = c9 + 1
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	da = *(*int32)(unsafe.Add(a, uint32(f)+16))
	db = *(*int32)(unsafe.Add(a, uint32(da)+24))
	bt = 0
	m.StepsLeft = b - 1
	Fn4405(m, c+12, db, bt, bt)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(av)+8))
	de = *(*int32)(unsafe.Add(a, uint32(av)+16))
	df = *(*int32)(unsafe.Add(a, uint32(av)+20))
	A = de
	aw = df
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 0 {
		goto ai
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if ax == 0 {
		goto b
	}
	if ax == 10 {
		goto aj
	}
	U = A
	bv = ax
ak:
	switch bv&255 - 4 {
	case 0:
		goto al
	default:
	case 2:
		goto am
	}
	m.StepsLeft = b - 1
	bd = Fn4567(m, U)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if bd != 0 {
		v = bd
		w = bd
		goto A
	}
an:
	m.StepsLeft = b - 1
	Fn4463(m, c+12)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto f
ag:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if c1&4 != 0 {
		goto ao
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bp = c3
	T = c2
	bq = S
	br = k + 24
ap:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if c4 == 0 {
		goto B
	}
	if T != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	c7 = Fn4462(m, j, bp)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
B:
	k = br
	S = bq
	au = au - 1
	bo = T
	goto af
ao:
	bp = S
	T = bo
	bq = S + 1
	br = k + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	c5 = Fn4459(m, j, T)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto B
b:
	A = A + (dd<<1&8 ^ 24)
	aw = aw - 1
	goto ah
A:
	be = int32(*(*int8)(unsafe.Add(a, uint32(w)+16)))
	if 57 < be {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if be <= 47 {
		goto ar
	}
as:
	ao = w + 16
	cB = c + 76
	Q = 0
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bg = base.B2i32(eQ == 45)
	bh = int32(*(*int8)(unsafe.Add(a, uint32(ao+bg))))
	if base.B2i32(bh == 48)&base.B2i32(2 <= uint32(bf)) != 0 {
		y = Q
		goto c
	}
	cC = bf - bg
	cD = 10
	if base.B2i32(cD < cC)|base.B2i32(cC == cD)&base.B2i32(51 <= bh) != 0 {
		y = Q
		goto c
	}
	x = bh - 48
	ap = bg + 1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = x
	if bf == ap {
		goto au
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ap))))
	cE = (eS - 48) & 255
	if 9 < uint32(cE) {
		y = Q
		goto c
	}
	x = x*10 + cE
	ap = ap + 1
	goto at
ai:
	l = 2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != l {
		goto aw
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if dS == 0 {
		goto C
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if dT&192 != 0 {
		goto C
	}
	bY = 1
	dU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dU == bY {
		aO = bY
		h = ad
		goto ax
	}
C:
	m.StepsLeft = b - 1
	dV = Fn4433(m, ad)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	aO = 0
	h = dV
ax:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aP = bZ + 31
	b0 = int32(uint32(aP) >> 5)
	ae = b0 << 2
	if 262176 <= uint32(aP) {
		goto ay
	}
	b1 = c - (ae+15)&1073741808
	m.G0 = b1
	q = b1
az:
	if ae != 0 {
		goto aA
	}
aB:
	b2 = 1
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = dZ<<(uint(b2)%32)&8 ^ 24
	H = 0
	aR = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != bZ {
		goto aD
	}
	a7 = 0
	if aO == a7 {
		O = h
		a9 = a7
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ex == 0 {
		goto E
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if ey&192 != 0 {
		goto E
	}
	cs = 1
	ez = *(*int32)(unsafe.Add(a, uint32(a8)))
	if ez == cs {
		O = h
		a9 = cs
		goto D
	}
E:
	m.StepsLeft = b - 1
	ct = Fn4433(m, a8)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ct
	O = ct
	a9 = 0
D:
	ba = 16
	P = a7
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == b0 {
		cy = a9
		goto F
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q+P<<2)))
	if cu == 0 {
		goto G
	}
	an = cu
	bb = ba
	bc = P << 5
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto G
	}
	if an&1 == 0 {
		goto n
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if eB&4 != 0 {
		goto aG
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cv = eE + bb
	cw = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	if cw != 0 {
		goto aH
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cv)))
	m.StepsLeft = b - 1
	eI = Fn4462(m, O, eH)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
n:
	cx = 1
	an = int32(uint32(an) >> (uint(cx) % 32))
	bb = bb + aQ
	bc = bc + cx
	goto aF
H:
	m.StepsLeft = b - 1
	di = Fn4453(m, c+12, bx, c+56)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto b
al:
	dh = *(*int32)(unsafe.Add(a, uint32(U)))
	bx = dh
	goto H
am:
	ay = 0
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if bw == ay {
		bx = ay
		goto H
	}
	v = ay
	w = bw
	goto A
aj:
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+16)))
	U = bu + 8
	bv = dg
	goto ak
aI:
	l = l + 1
	goto av
aw:
	by = 1
	az = *(*int32)(unsafe.Add(a, uint32(f+l<<4)))
	dk = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(az)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(az)+20))
	B = dl
	aA = dm
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		goto aI
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	if aB == 0 {
		goto j
	}
	if aB == 10 {
		goto aK
	}
	V = B
	bA = aB
aL:
	switch bA&255 - 4 {
	case 0:
		goto aM
	default:
	case 2:
		goto aN
	}
	m.StepsLeft = b - 1
	aC = Fn4567(m, V)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if aC == 0 {
		goto an
	}
	d = aC
	n = aC
aO:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aD <= 47 {
		goto aP
	}
aQ:
	W = d + 16
	bD = c + 76
	C = 0
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aF = base.B2i32(dq == 45)
	aG = int32(*(*int8)(unsafe.Add(a, uint32(W+aF))))
	if base.B2i32(aG == 48)&base.B2i32(2 <= uint32(aE)) != 0 {
		p = C
		goto d
	}
	bE = aE - aF
	bF = 10
	if base.B2i32(bF < bE)|base.B2i32(bE == bF)&base.B2i32(51 <= aG) != 0 {
		p = C
		goto d
	}
	o = aG - 48
	X = aF + 1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = o
	if aE == X {
		goto aS
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(W+X))))
	bG = (ds - 48) & 255
	if 9 < uint32(bG) {
		p = C
		goto d
	}
	o = o*10 + bG
	X = X + 1
	goto aR
j:
	B = B + (dk<<(uint(by)%32)&8 ^ 24)
	aA = aA - 1
	goto aJ
g:
	if i == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i)))
	if dR != l-by {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	goto j
I:
	if n == 0 {
		i = G
		goto g
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if dO&64 != 0 {
		i = G
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = dP - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		i = G
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	i = G
	goto g
k:
	bP = c + 12
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ == 0 {
		goto aT
	}
	aJ = bQ
aU:
	aK = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aK+(dK|aJ)<<2)))
	if bR == -1 {
		goto J
	}
	aL = bR + aK
	bS = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if bS == d {
		aN = aL
		goto K
	}
	ab = aL
	ac = bS
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if base.B2i32(ac == 0)|base.B2i32(dL != aJ) != 0 {
		goto L
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bT != dM {
		goto L
	}
	m.StepsLeft = b - 1
	dN = Fn6404(m, ac+16, d+16, bT)
	a = m.M
	b = m.StepsLeft
	if dN == 0 {
		aN = ab
		goto K
	}
L:
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if bU == -1 {
		goto J
	}
	aM = bU + aK
	bV = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if bV != d {
		ab = aM
		ac = bV
		goto aV
	}
	aN = aM
K:
	bW = aN
aW:
	G = bW
	goto I
M:
	F = c + 12
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if dB&4 != 0 {
		goto aX
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bN = bM + (dF|E)<<2
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO == -1 {
		goto o
	}
	aa = bO + bM
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if E == dG {
		goto aZ
	}
a0:
	bN = aa + 12
	goto aY
aM:
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	E = dA
	goto M
aN:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	if bC != 0 {
		d = bC
		n = bB
		goto aO
	}
	E = bB
	goto M
aK:
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+16)))
	V = bz + 8
	bA = dn
	goto aL
aP:
	if aD != 45 {
		goto k
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((dp-58)&255) < 246 {
		goto k
	}
	goto aQ
a1:
	if p == 0 {
		goto k
	}
	D = c + 12
	Y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if dt&4 != 0 {
		goto a2
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bJ = bI + (dx|Y)<<2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK == -1 {
		goto p
	}
	Z = bK + bI
	dy = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if Y == dy {
		goto a4
	}
a5:
	bJ = Z + 12
	goto a3
d:
	goto a1
aS:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dr == 45 {
		goto a6
	}
	if o < 0 {
		p = C
		goto d
	}
a7:
	p = 1
	goto d
a6:
	if o-1 < 0 {
		p = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0 - o
	goto a7
a8:
	G = aH
	goto I
q:
	goto a8
p:
	aH = 0
	goto q
a2:
	du = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if uint32(du) <= uint32(Y) {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bH = dv + Y<<4
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+8)))
	if dw != 0 {
		aH = bH
		goto q
	}
	goto p
a4:
	dz = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if dz == 0 {
		aH = Z
		goto q
	}
	goto a5
a9:
	i = aI
	goto g
r:
	goto a9
o:
	aI = 0
	goto r
aX:
	dC = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if uint32(dC) <= uint32(E) {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bL = dD + E<<4
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+8)))
	if dE != 0 {
		aI = bL
		goto r
	}
	goto o
aZ:
	dH = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if dH == 0 {
		aI = aa
		goto r
	}
	goto a0
aT:
	m.StepsLeft = b - 1
	dI = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = dJ
	goto aU
J:
	bW = 0
	goto aW
ay:
	m.StepsLeft = b - 1
	dX = Fn4873(m, ae)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	q = dX
	goto az
aA:
	base.MemoryFill(m, q, int32(0), ae)
	goto aB
F:
	cz = 0
	if base.B2i32(q == cz)|base.B2i32(uint32(aP) < 262176) == cz {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	Fn4463(m, c+12)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if cy == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	eM = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eM + 1
	goto f
aD:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = d0 + aR
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+8))))
	if aT == 0 {
		goto s
	}
	I = c + 12
	if aT == 10 {
		goto bc
	}
	af = aS
	b4 = aT
bd:
	switch b4&255 - 4 {
	case 0:
		goto be
	default:
	case 2:
		goto bf
	}
	m.StepsLeft = b - 1
	aU = Fn4567(m, af)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if aU != 0 {
		e = aU
		r = aU
		goto N
	}
	cy = aO
	goto F
s:
	H = H + 1
	aR = aR + aQ
	goto aC
h:
	if u != 0 {
		goto bg
	}
bh:
	cr = q + int32(uint32(H)>>3)&536870908
	ew = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = int32(int64(ew) | int64(int32(1)<<(uint(H)%32)))
	goto s
O:
	if r == 0 {
		u = N
		goto h
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if es&64 != 0 {
		u = N
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(r)))
	cq = et - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		u = N
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, r)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	u = N
	goto h
l:
	ci = c + 12
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cj == 0 {
		goto bi
	}
	a2 = cj
bj:
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(a3+(eo|a2)<<2)))
	if ck == -1 {
		goto P
	}
	a4 = ck + a3
	cl = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	if cl == e {
		a6 = a4
		goto Q
	}
	al = a4
	am = cl
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if base.B2i32(am == 0)|base.B2i32(ep != a2) != 0 {
		goto R
	}
	cm = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cm != eq {
		goto R
	}
	m.StepsLeft = b - 1
	er = Fn6404(m, am+16, e+16, cm)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		a6 = al
		goto Q
	}
R:
	cn = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if cn == -1 {
		goto P
	}
	a5 = cn + a3
	co = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if co != e {
		al = a5
		am = co
		goto bk
	}
	a6 = a5
Q:
	cp = a6
bl:
	N = cp
	goto O
S:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ef&4 != 0 {
		goto bm
	}
	cf = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cg = cf + (ej|L)<<2
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ch == -1 {
		goto t
	}
	ak = ch + cf
	ek = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if L == ek {
		goto bo
	}
bp:
	cg = ak + 12
	goto bn
be:
	ee = *(*int32)(unsafe.Add(a, uint32(af)))
	L = ee
	goto S
N:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < aW {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aW <= 47 {
		goto bq
	}
br:
	ag = e + 16
	b6 = c + 76
	J = 0
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	aY = base.B2i32(d4 == 45)
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(ag+aY))))
	if base.B2i32(aZ == 48)&base.B2i32(2 <= uint32(aX)) != 0 {
		t = J
		goto e
	}
	b7 = aX - aY
	b8 = 10
	if base.B2i32(b8 < b7)|base.B2i32(b7 == b8)&base.B2i32(51 <= aZ) != 0 {
		t = J
		goto e
	}
	s = aZ - 48
	ah = aY + 1
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = s
	if aX == ah {
		goto bt
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+ah))))
	b9 = (d6 - 48) & 255
	if 9 < uint32(b9) {
		t = J
		goto e
	}
	s = s*10 + b9
	ah = ah + 1
	goto bs
bf:
	aV = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b5 == aV {
		L = aV
		goto S
	}
	e = b5
	r = aV
	goto N
bc:
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+16)))
	af = b3 + 8
	b4 = d1
	goto bd
bq:
	if aW != 45 {
		goto l
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((d3-58)&255) < 246 {
		goto l
	}
	goto br
bu:
	if t == 0 {
		goto l
	}
	K = c + 12
	ai = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if d7&4 != 0 {
		goto bv
	}
	cb = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cc = cb + (eb|ai)<<2
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == -1 {
		goto u
	}
	aj = cd + cb
	ec = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if ai == ec {
		goto bx
	}
by:
	cc = aj + 12
	goto bw
e:
	goto bu
bt:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if d5 == 45 {
		goto bz
	}
	if s < 0 {
		t = J
		goto e
	}
bA:
	t = 1
	goto e
bz:
	if s-1 < 0 {
		t = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0 - s
	goto bA
bB:
	N = a0
	goto O
v:
	goto bB
u:
	a0 = 0
	goto v
bv:
	d8 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if uint32(d8) <= uint32(ai) {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ca = d9 + ai<<4
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+8)))
	if ea != 0 {
		a0 = ca
		goto v
	}
	goto u
bx:
	ed = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if ed == 0 {
		a0 = aj
		goto v
	}
	goto by
bC:
	u = a1
	goto h
w:
	goto bC
t:
	a1 = 0
	goto w
bm:
	eg = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(eg) <= uint32(L) {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ce = eh + L<<4
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+8)))
	if ei != 0 {
		a1 = ce
		goto w
	}
	goto t
bo:
	el = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if el == 0 {
		a1 = ak
		goto w
	}
	goto bp
bi:
	m.StepsLeft = b - 1
	em = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a2 = en
	goto bj
P:
	cp = 0
	goto bl
bg:
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if ev == z-b2 {
		goto s
	}
	goto bh
G:
	ba = ba + aQ<<5
	P = P + 1
	goto aE
aG:
	m.StepsLeft = b - 1
	eC = Fn4462(m, O, bc)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto n
aH:
	m.StepsLeft = b - 1
	eF = Fn4459(m, O, cw)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto n
ba:
	m.StepsLeft = b - 1
	Fn4827(m, q)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto bb
T:
	if v == 0 {
		goto b
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if eY&64 != 0 {
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(v)))
	cF = eZ - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = cF
	if cF != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, v)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	eW = Fn4437(m, c+12, w, c+56)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto T
ar:
	if be != 45 {
		goto i
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if uint32((eP-58)&255) < 246 {
		goto i
	}
	goto as
bD:
	if y == 0 {
		goto i
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	eU = Fn4453(m, c+12, eT, c+56)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto T
c:
	goto bD
au:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if eR == 45 {
		goto bE
	}
	if x < 0 {
		y = Q
		goto c
	}
bF:
	y = 1
	goto c
bE:
	if x-1 < 0 {
		y = Q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0 - x
	goto bF
X:
	cJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+16)))
	cK = cJ + 8
	bj = e2
	goto Y
y:
	aq = cL
	goto m
aa:
	cL = 8477641
	goto y
Z:
	aq = 8481743
	goto m
ab:
	e3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	aq = e5 + 16
	goto m
}
func Fn1711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	ae = 604
	if l3|l4 == 0 {
		goto q
	}
	af = 8476136
	ag = 603
	P = 0
	if base.B2i32(l3 == P)|l4 == P {
		y = af
		r = ae
		z = ag
		A = e
		B = P
		goto f
	}
	ah = 605
	ai = 0
	if l3|base.B2i32(l4 == ai) == ai {
		goto r
	}
	y = 8475932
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
	aV = Fn694(m, aU, y, c+32)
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
	base.MemoryCopy(m, c+88, int32(11293976), int32(48))
	aX = 11294024
	b6 = *(*int64)(unsafe.Add(a, _consts[212]))
	aP = 0
	*(*int64)(unsafe.Add(a, _consts[212])) = aP
	aY = 11294032
	b7 = *(*int64)(unsafe.Add(a, _consts[213]))
	*(*int64)(unsafe.Add(a, _consts[213])) = aP
	aZ = 11294040
	a0 = *(*int32)(unsafe.Add(a, _consts[214]))
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[214])) = Q
	*(*uint8)(unsafe.Add(a, _consts[215])) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = b7
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b6
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	R = Fn4876(m, a1, 4, Q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	d = Fn4876(m, a3, 4, 0)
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
	base.MemoryCopy(m, int32(11293976), am, int32(48))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, _consts[214])) = a5
	b8 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, _consts[213])) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, _consts[212])) = b9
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
	bi = Fn4873(m, at)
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
	ad = 8568975
F:
	m.StepsLeft = b - 1
	aS = Fn694(m, aR, ad, c+16)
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
	O = 592
H:
	aj = O
	s = O
	f = e
	C = e
	ak = 604
	goto s
E:
	ad = 8476136
	goto F
a:
	m.StepsLeft = b
	return
G:
	O = 603
	goto H
q:
	y = 8568975
	r = ae
	z = 592
	A = e
	B = 0
	goto f
r:
	y = af
	r = ah
	z = 592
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
	base.MemoryCopy(m, int32(11293976), c+88, int32(48))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, _consts[214])) = b3
	ck = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, _consts[213])) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, _consts[212])) = cl
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, R)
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
	bt = Fn4433(m, bs)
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
		ar = 8463491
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
	bc = Fn652(m, S)
	a = m.M
	b = m.StepsLeft
	E = bc
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	Fn663(m, j+1, 8456212, c)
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
	ar = 8477641
	goto m
S:
	E = 8481743
	goto h
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	E = bb + 16
	goto h
y:
	m.StepsLeft = b - 1
	bg = Fn4825(m, at)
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
	Fn64(m, bq, aB, 24, aj, 606)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto W
K:
	base.MemoryCopy(m, int32(11293976), C, int32(48))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, _consts[214])) = bx
	ce = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, _consts[213])) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, _consts[212])) = cf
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
	bT = Fn4459(m, aL, aM)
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
	base.MemoryCopy(m, int32(11293976), c+232, int32(48))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, _consts[214])) = bL
	cg = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, _consts[213])) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, _consts[212])) = ch
	goto ao
ap:
	base.MemoryCopy(m, int32(11293976), C, int32(48))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, _consts[214])) = bO
	ci = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, _consts[213])) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, _consts[212])) = cj
	x = -1
	goto c
ab:
	bQ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	bR = Fn4462(m, aL, bQ)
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
	Fn4827(m, aO)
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
	Fn6429(m, aO)
	a = m.M
	b = m.StepsLeft
	goto ar
}
func Fn1733(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a0, c, t, an, a1, ao, J, a2, K, a3, a4, L, ap, aq, a5 int32
	var a6, a7, N, O, P, Q, R, a8, p, ar, h, a9, ba, g, bb, as int32
	var bc, at, bd, be, bf, d, bg, bh, au, S, av, aw, T, bi, bj, u int32
	var v, w, x, U, bk, bl, bm, bn, bo, ax, ay, bp, bq, az, aA, aB int32
	var V, br, bs, e, bt, bu, bv, bw, k, W, bx, f, by, bz, bA, bB int32
	var aC, aD, bC, q, bD, bE, bF, bG, bH, bI, bJ, bK, aE, bL, aF, bM int32
	var bN, bO, bP, bQ, bR, aG, j, y, l, bS, bT, aH, aI, aJ, aK, bU int32
	var aL, X, bV, bW, bX, bY, aM, z, bZ, A, b0, aN, b1, b2, b3, b4 int32
	var aO, b5, Y, b6, b7, b8, r, Z, n, B, aP, aa, b9, C, ab, ca int32
	var ac, aQ, cb, ad, cc, aR, cd, D, ae, ce, af, aS, cf, ag, cg, aT int32
	var ch, ci, cj, ck, cl, cm, cn, E, co, ah, ai, aj, F, aU, i, o int32
	var G, aV, ak, cp, H, al, cq, aW, aX, cr, cs, I, am, ct, aY, aZ int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH int64
	_, _, _, _, _, _, _ = bl, bz, bQ, cj, cm, cw, cA
	s = 0
	a0 = m.G0
	c = a0 - 112
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = s
	an = 1
	if uint32(t) <= uint32(an) {
		goto n
	}
	J = l0 + 48
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a2 == 1 {
		goto o
	}
	m.StepsLeft = b - 1
	a3 = Fn692(m, J, c+48, c+28, c+96)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if L != 0 {
		goto p
	}
	ap = 13
q:
	if L != 0 {
		goto r
	}
	aq = 9
s:
	N = ap
	O = J
	P = aq
	Q = 1
	R = L
g:
	m.StepsLeft = b - 1
	Fn657(m, P, Q, R, N, O)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
t:
	p = l0 - -64
	ar = 1
	h = t - ar
	if h != ar {
		goto u
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a9 != 7 {
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bb != 0 {
		goto w
	}
x:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if at&65280 == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
	goto b
n:
	m.StepsLeft = b - 1
	Fn656(m, 2, -1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 == 0 {
		ao = 0
		N = ao
		O = s
		P = an
		Q = ao
		R = s
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn693(m, c+28)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if a6&8 == 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	N = 0
	O = J
	P = 10
	Q = t
	R = a7
	goto g
o:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = K
	goto f
p:
	ap = 0
	goto q
r:
	aq = 11
	goto s
u:
	j = p
	y = 1
	l = s
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == t {
		goto z
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if bS == 7 {
		goto A
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aJ == 10 {
		goto B
	}
	aL = j
	X = aJ
C:
	switch X {
	case 0:
		aM = 8463491
		goto h
	default:
	case 2:
		goto D
	case 3:
		goto E
	case 8:
		goto F
	}
	m.StepsLeft = b - 1
	bY = Fn652(m, X)
	a = m.M
	b = m.StepsLeft
	z = bY
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	m.StepsLeft = b - 1
	Fn663(m, y+1, 8456212, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn662(m, 2, 6, p)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 96
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if be&4 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	e = Fn4409(m, as)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b - 1
	Fn4417(m, e)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = bw
	W = bv * 24
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if bx == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(k+20)))
	by = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	m.StepsLeft = b - 1
	bz = Fn3105(m, c+48, c+28)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if bB == 0 {
		goto b
	}
	if f != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	bQ = Fn4450(m, e, by, c+96)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
i:
	aG = 24
	k = k + aG
	W = W - aG
	goto I
w:
	as = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if as != 0 {
		goto G
	}
	goto x
H:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	d = Fn4409(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b - 1
	Fn4415(m, d)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	au = 0
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = 4
	T = S + av
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	u = bj
	v = au
	w = bi + S<<(uint(aw)%32)
	x = au - S
	U = av << (uint(aw) % 32)
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
		br = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
		bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = T + bs - (br + v)
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if bk != 0 {
		goto L
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = az
	aA = v + 1
	aB = az
M:
	cE = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(w))) = cE
	*(*int32)(unsafe.Add(a, uint32(w+8))) = aB
	V = 16
	u = u + V
	v = aA
	w = w + V
	x = x - 1
	U = U - V
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	m.StepsLeft = b - 1
	bl = Fn3105(m, c+48, c+28)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if bn == 0 {
		ax = 0
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = ax
		ay = ax - x
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = ay
		bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = ay
		bq = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = bq - bp - x
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aA = v
	aB = bo
	goto M
J:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aC + 1
	cF = *(*int64)(unsafe.Add(a, uint32(c)+96))
	aD = aC * 24
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = aD + bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(q))) = cF
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bE&64 != 0 {
		goto N
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bF & -17
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bG&64 == 0 {
		goto O
	}
P:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bI == 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
		m.StepsLeft = b - 1
		bK = Fn4387(m, f+16, bJ)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = bK
	}
N:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = f
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aE
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = (aE | bL) << 2
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(aF+bM)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(bO+aF))) = aD
	bP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bP + 1
	goto i
O:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bH + 1
	goto P
z:
	m.StepsLeft = b - 1
	A = Fn4410(m, l)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if A == 0 {
		goto Q
	}
	aN = 1
	m.StepsLeft = b - 1
	b1 = Fn4414(m, A, aN, aN)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == -1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b4 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	E = Fn4876(m, h, 16, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ah = h
	ai = E + 12
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 96
	aj = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == l {
		goto j
	}
	F = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != F {
		goto X
	}
	m.StepsLeft = b - 1
	cw = Fn3105(m, c+48, c+28)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if cy == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cA = Fn4452(m, cz, c+96)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aj = aj + 1
	goto V
A:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(bT)+24))
	if uint32(l) < uint32(aH) {
		goto Y
	}
	aI = l
Z:
	j = j + 16
	y = y + 1
	l = aI
	goto y
Y:
	aI = aH
	goto Z
B:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	aL = aK + 8
	X = bU
	goto C
h:
	z = aM
	goto c
E:
	aM = 8477641
	goto h
D:
	z = 8481743
	goto c
F:
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	z = bX + 16
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
R:
	m.StepsLeft = b - 1
	Fn4827(m, A)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
k:
	m.StepsLeft = b - 1
	Fn4827(m, aO)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	aO = Fn4880(m, h, 4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Y = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == l {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[24]))
	if b6 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	b7 = Fn4409(m, h)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b7
	r = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != r {
		goto ac
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cj = Fn4452(m, ci, c+96)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Y = Y + 1
	goto aa
d:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	cm = Fn4452(m, cl, c+8)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	r = r + 1
	goto ab
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto d
ac:
	Z = aO + r<<2
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = *(*int32)(unsafe.Add(a, uint32(p+r<<4)))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if uint32(aP) < uint32(n) {
		goto ad
	}
	aa = aP
ae:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if b9&4 != 0 {
		goto af
	}
	D = n
	ae = n * 24
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == aa {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)+16))
	af = ce + ae
	aS = af + 8
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cf != 0 {
		goto ah
	}
	D = D + 1
	ae = ae + 24
	goto ag
ad:
	aa = n
	goto ae
af:
	C = n
	ab = n << 4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == aa {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ac = ca + ab
	aQ = ac + 8
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cb == 0 {
		C = C + 1
		ab = ab + 16
		goto ai
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	cc = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	if aR&65280 != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(Z))) = C + 1
	goto d
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd + 1
	goto ak
ah:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	cg = *(*int32)(unsafe.Add(a, uint32(af+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	if aT&65280 != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(Z))) = D + 1
	goto d
al:
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch + 1
	goto am
U:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	ah = ah - 1
	ai = ai + 16
	goto T
an:
	m.StepsLeft = b - 1
	Fn4827(m, E)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
j:
	goto an
e:
	F = F + 1
	goto W
m:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto e
X:
	aU = F << 4
	i = E + aU
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aU+p)))
	aV = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if uint32(aV) < uint32(o) {
		goto ao
	}
	ak = aV
ap:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if cp&4 != 0 {
		goto aq
	}
	I = o
	am = o * 24
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == ak {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aY = ct + am
	aZ = aY + 8
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cu != 0 {
		goto as
	}
	I = I + 1
	am = am + 24
	goto ar
ao:
	ak = o
	goto ap
aq:
	H = o
	al = o << 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == ak {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aW = cq + al
	aX = aW + 8
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cr == 0 {
		H = H + 1
		al = al + 16
		goto at
	}
	cG = *(*int64)(unsafe.Add(a, uint32(aW)))
	cs = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(i))) = cG
	goto e
as:
	cH = *(*int64)(unsafe.Add(a, uint32(aY)))
	cv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(i))) = cH
	goto e
}
func Fn1756(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, as, c, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, J, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, d, v, aW, aX, aY, aZ, w, K, a0, a1, a2, a3, a4, a5, a6 int32
	var L, a7, a8, x, h, t, N, a9, ba, bb, O, l, P, Q, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, y, bn, R, bo, bp, bq, br int32
	var bs, bt, j, S, bu, bv, i, T, U, bw, bx, e, by, V, bz, bA int32
	var f, bB, z, W, X, A, Y, Z, B, bC, bD, bE, aa, C, bF, bG int32
	var bH, bI, bJ, bK, ab, bL, D, bM, bN, g, u, E, ac, bO, bP, bQ int32
	var ad, ae, n, af, ag, ah, o, p, bR, bS, bT, bU, ai, bV, F, G int32
	var bW, aj, q, r, bX, bY, bZ, b0, b1, b2, b3, H, ak, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, k, cg, ch, ci, al, cj, am int32
	var ck, cl, cm, cn, an, co, cp, cq, cr, cs, ct, ao, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, ap, cD, cE, I, aq, cF, cG, ar, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV float64
	var cW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = at, aw, ay, aA, aD, aG, aK, aN, aS, aU, aW, a3, a5, bd, bf, bi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bk, bq, bs, bw, bH, bY, b0, b2, b5, b7, ca, cd, ch, cq, cv, cx
	_, _, _, _, _ = cH, cL, cP, cR, cT
	s = 0
	as = m.G0
	c = as - 400
	m.G0 = c
	if 2 <= l1 {
		goto m
	}
n:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch av - 1 {
	case 0:
		goto o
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
	case 8:
		goto w
	case 9:
		goto x
	default:
	}
	m.StepsLeft = b - 1
	cT = Fn2853(m, 8593956, 10)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
b:
	m.G0 = c + 400
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = l1 - 1
	m.StepsLeft = b - 1
	at = Fn6178(m, 8519519, c+384)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		goto n
	}
a:
	m.StepsLeft = b
	return
x:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = cK
	m.StepsLeft = b - 1
	cL = Fn6178(m, 8585055, c+368)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn1756(m, cN+8, l1+2)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if 2 <= l1 {
		goto y
	}
f:
	m.StepsLeft = b - 1
	cR = Fn2853(m, 8584585, 2)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
w:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	m.StepsLeft = b - 1
	ap = Fn4475(m, 11203364, cC)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	I = cE
A:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	cF = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = cG
	if I != 0 {
		goto B
	}
	ar = 8447772
C:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = cF
	m.StepsLeft = b - 1
	cH = Fn6178(m, 8594621, c+336)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
v:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(S)+19)))
	if bu&64 != 0 {
		goto D
	}
	i = 0
E:
	if i != 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if U&32 == 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	bw = Fn2853(m, 8594608, 12)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
u:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&64 == 0 {
		goto I
	}
J:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aZ&4 != 0 {
		goto K
	}
	w = 8595725
L:
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if a0 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = K
	m.StepsLeft = b - 1
	a5 = Fn6178(m, 8584725, c+112)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
N:
	L = l1 + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = a7
	h = a8
	t = s
	N = s
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto P
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&64 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y & -97
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	R = bn - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R == 0 {
		goto Q
	}
	if y&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4530(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
e:
	if 2 <= l1 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	bs = Fn2853(m, 8584585, 2)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
t:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aJ
	m.StepsLeft = b - 1
	aK = Fn6178(m, 8579862, c+48)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.StepsLeft = b - 1
	aN = Fn2853(m, J+16, aM)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if aP != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	aU = Fn2853(m, 8586113, 11)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
s:
	cV = *(*float64)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = cV
	m.StepsLeft = b - 1
	aG = Fn6178(m, 8594823, c+16)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	m.StepsLeft = b - 1
	aD = Fn6178(m, 8594771, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	aA = Fn2853(m, 8586477, 5)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	ay = Fn2853(m, 8594708, 11)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	aw = Fn2853(m, 8594722, 12)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aR
	m.StepsLeft = b - 1
	aS = Fn6178(m, 8594661, c+32)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
I:
	if v&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = v | 32
		aY = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
		goto J
	}
	m.StepsLeft = b - 1
	aW = Fn2853(m, 8594608, 12)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
K:
	w = 8581655
	goto L
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = a2 - 1
	m.StepsLeft = b - 1
	a3 = Fn6178(m, 8584588, c+128)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto N
P:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a9&4 != 0 {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	O = bb
	l = ba
	P = t
	Q = h + 24
V:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bc != 0 {
		goto W
	}
X:
	x = x - 1
	h = Q
	t = P
	N = l
	goto O
U:
	O = t
	l = N
	P = t + 1
	Q = h + 16
	goto V
W:
	if l == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = L
	m.StepsLeft = b - 1
	bf = Fn6178(m, 8577782, c+96)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	bi = Fn2853(m, l+16, bh)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bk = Fn6178(m, 8593432, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
Z:
	m.StepsLeft = b - 1
	Fn1756(m, h, l1+2)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = L
	m.StepsLeft = b - 1
	bd = Fn6178(m, 8593421, c+80)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto Z
Q:
	m.StepsLeft = b - 1
	Fn4546(m, d)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1 - 1
	m.StepsLeft = b - 1
	bq = Fn6178(m, 8519519, c - -64)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto S
g:
	m.StepsLeft = b - 1
	e = Fn4341(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(V)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+68))
	m.StepsLeft = b - 1
	f = m.T0[bA].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if 1073741824 <= uint32(W) {
		goto aa
	}
	A = 8595725
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if e != 0 {
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c+176))) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = f
	m.StepsLeft = b - 1
	cq = Fn6178(m, 8584615, c+160)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cs&64 != 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = ct - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
d:
	if 2 <= l1 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	cx = Fn2853(m, 8584585, 2)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if i != 0 {
		goto af
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cA & -33
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = U | 32
	goto g
D:
	bv = *(*int32)(unsafe.Add(a, uint32(S)+24))
	i = j + bv<<4 + 44
	goto E
F:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T&32 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T | 32
	goto g
aa:
	if W&1073741824 != 0 {
		goto ag
	}
	X = 8580987
ah:
	A = X
	goto ab
ag:
	X = 8580889
	goto ah
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z&32 != 0 {
		goto ai
	}
	if e == 11299240 {
		goto aj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aa = bE
ak:
	C = aa
h:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(c+320))) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = f
	m.StepsLeft = b - 1
	bH = Fn6178(m, 8584615, c+304)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bJ&64 != 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = bK - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
i:
	D = l1 + 1
	bM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = bN
	u = s
	E = bM
	ac = s
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto am
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cm&64 != 0 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	an = cn - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4465(m, e)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto d
ai:
	m.StepsLeft = b - 1
	B = Fn4428(m, e)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if B != bC {
		aa = B
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z & -33
	C = B
	goto h
aj:
	m.StepsLeft = b - 1
	bD = Fn4428(m, 11299240)
	a = m.M
	b = m.StepsLeft
	C = bD
	goto h
am:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bO&4 != 0 {
		goto an
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ad = u
	ae = bQ
	n = bP
	af = g + 24
ao:
	ag = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ah != 12 {
		goto ap
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		q = o
		r = ag
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	if bR&64 != 0 {
		goto aq
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+184))
	ai = *(*int32)(unsafe.Add(a, uint32(bU+(o-p-32)>>2)))
	if ai != 0 {
		G = ai
		goto ar
	}
	m.StepsLeft = b - 1
	bV = Fn4271(m, p, o)
	a = m.M
	b = m.StepsLeft
	F = bV
as:
	if F == 0 {
		goto at
	}
	G = F
ar:
	bW = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if bW&33554431 != 0 {
		aj = G
		goto au
	}
at:
	aj = 0
au:
	q = o
	r = aj
j:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bX|r == 0 {
		goto c
	}
	if n == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	b0 = Fn4664(m, n, c+392, c+396, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = D
	m.StepsLeft = b - 1
	b2 = Fn6178(m, 8523319, c+288)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if H != 0 {
		goto aw
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = b9
	m.StepsLeft = b - 1
	ca = Fn6178(m, 8577171, c+240)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
k:
	cc = *(*int32)(unsafe.Add(a, _consts[217]))
	m.StepsLeft = b - 1
	cd = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, 8593433, 4)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
ax:
	if r == 0 {
		goto l
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if cf != 0 {
		goto l
	}
	cW = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = cW
	m.StepsLeft = b - 1
	k = Fn4662(m, c+216)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = D
	m.StepsLeft = b - 1
	ch = Fn6178(m, 8594798, c+192)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if al&64 != 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	am = cj - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto c
	}
	if al&128 != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
c:
	g = af
	u = ad
	E = E - 1
	ac = n
	goto al
an:
	ad = u + 1
	ae = u
	n = ac
	af = g + 16
	goto ao
ap:
	if ah != 0 {
		q = g
		r = ag
		goto j
	}
	goto c
aq:
	m.StepsLeft = b - 1
	bS = Fn4283(m, p, o)
	a = m.M
	b = m.StepsLeft
	F = bS
	goto as
av:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = D
	m.StepsLeft = b - 1
	bY = Fn6178(m, 8593421, c+224)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto ax
aw:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+396))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if b4 == 42 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = ak
	m.StepsLeft = b - 1
	b7 = Fn6178(m, 8480354, c+272)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto k
az:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = ak
	m.StepsLeft = b - 1
	b5 = Fn6178(m, 8503776, c+256)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn1756(m, q, l1+2)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
ay:
	m.StepsLeft = b - 1
	Fn6429(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l1 - 1
	m.StepsLeft = b - 1
	cv = Fn6178(m, 8519519, c+144)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto ae
af:
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cz & -33
	goto b
z:
	I = 0
	goto A
B:
	ar = I
	goto C
y:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l1 - 1
	m.StepsLeft = b - 1
	cP = Fn6178(m, 8519519, c+352)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, cS, e, c, cT, cU, l, cV, N, bk, bl, bm, O, P, Q, R int32
	var cW, cX, bn, bo, S, bp, cY, T, U, bq, br, V, W, X, Y, cZ int32
	var c0, bs, bt, Z, bu, c1, aa, ab, bv, bw, ac, ad, ae, af, c2, c3 int32
	var bx, by, ag, bz, c4, ah, ai, bA, bB, aj, ak, al, am, c5, c6, bC int32
	var bD, an, bE, c7, ao, ap, bF, bG, aq, ar, as, at, c8, c9, bH, bI int32
	var au, bJ, da, av, aw, bK, bL, ax, ay, az, aA, db, dc, bM, bN, aB int32
	var bO, dd, aC, bP, bQ, bR, aD, aE, aF, aG, de, df, bS, bT, aH, dg int32
	var f, aI, bU, dh, di, aJ, aK, dj, bV, aL, bW, C, D, dk, bX, dl int32
	var dm, bY, aM, bZ, aN, aO, v, dn, do, dp, dq, dr, ds, dt, E, du int32
	var dv, n, b0, dw, dx, dy, dz, o, dA, b1, dB, dC, b2, dD, dE, dF int32
	var dG, dH, g, h, dI, dJ, dK, p, b3, dL, b4, dM, dN, dO, dP, dQ int32
	var b5, b6, b7, j, w, b8, dR, dS, aP, b9, aQ, F, x, G, k, ca int32
	var cb, cc, y, cd, aR, z, ce, aS, cf, cg, ch, q, dT, ci, r, aT int32
	var dU, cj, ck, cl, aU, aV, aW, aX, dV, dW, cm, cn, aY, dX, H, dY int32
	var dZ, s, d0, co, aZ, d1, d2, cp, d, cq, a0, cr, a1, cs, I, ct int32
	var d3, d4, d5, a2, cu, d6, d7, a3, a4, d8, cv, a5, cw, J, K, d9 int32
	var cx, ea, eb, cy, a6, cz, a7, a8, A, ec, ed, B, cA, ee, ef, eg int32
	var eh, cB, i, cC, ei, ej, ek, el, L, em, en, a9, eo, ba, ep, eq int32
	var bb, cD, t, er, cE, cF, cG, bc, bd, be, bf, es, et, cH, cI, bg int32
	var eu, cJ, cK, ev, ew, u, cL, ex, cM, ey, ez, bh, cN, eA, eB, eC int32
	var eD, bi, eE, cO, cP, cQ, eF, eG, eH, cR, eI int32
	_, _, _, _, _, _ = dh, du, dJ, dY, d6, em
	bj = 0
	cS = m.G0
	e = cS - 48
	m.G0 = e
	if l0 == bj {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	l = cU & 128
	switch l3 - 1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
c:
	dT = *(*int32)(unsafe.Add(a, _consts[203]))
	ci = *(*int32)(unsafe.Add(a, uint32(dT)+264))
	r = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if r == dU {
		goto F
	}
	H = aT
G:
	dY = base.B2i32(l != 0)
	dZ = m.G0
	s = dZ - 16
	m.G0 = s
	d0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	co = d0 & -8
	aZ = co + 24
	if 32769 <= uint32(aZ) {
		goto H
	}
	cp = s - (co+39)&-16
	m.G0 = cp
	d = cp
I:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cq
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a0
	cr = 16
	a1 = d + cr
	cs = H + cr
	I = cq
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = cs + I
	if uint32(ct) < uint32(cs+a0) {
		goto K
	}
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+a0))) = uint8(d5)
	a2 = l4 + 12
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cu == 0 {
		goto L
	}
	a3 = cu
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(a4+(d8|a3)<<2)))
	if cv == -1 {
		goto j
	}
	a5 = cv + a4
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if cw == d {
		a7 = a5
		goto k
	}
	J = a5
	K = cw
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if base.B2i32(K == 0)|base.B2i32(d9 != a3) != 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cx != ea {
		goto l
	}
	m.StepsLeft = b - 1
	eb = Fn6404(m, K+16, d+16, cx)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		a7 = J
		goto k
	}
l:
	cy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if cy == -1 {
		goto j
	}
	a6 = cy + a4
	cz = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if cz != d {
		J = a6
		K = cz
		goto N
	}
	a7 = a6
k:
	a8 = a7
O:
	if a8 != 0 {
		goto P
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cA = B&-8 + 24
	if l != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	eg = Fn4873(m, cA)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cB = 22
	i = eg
R:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	cC = i + 16
	if B != 0 {
		goto S
	}
T:
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(cC+B))) = uint8(ei)
	if l != 0 {
		goto U
	}
	L = i
V:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	m.StepsLeft = b - 1
	em = Fn4439(m, a2, L, s)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	a9 = L
m:
	if 32769 <= uint32(aZ) {
		goto W
	}
X:
	m.G0 = s + 16
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ba == ep {
		goto Y
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = ba
	cP = eq
Z:
	cQ = 3
	*(*int32)(unsafe.Add(a, uint32(cP+cO<<(uint(cQ)%32)))) = a9
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(eF+eG<<(uint(cQ)%32))+4)) = q
	eH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cR = eH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cR
	eI = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = cR
	goto b
n:
	b9 = 255
	if uint32(b9) <= uint32(aP) {
		goto aa
	}
	aQ = aP
ab:
	*(*uint8)(unsafe.Add(a, uint32(h)+31)) = uint8(aQ)
	F = aQ
	x = bj
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 5 {
		goto b
	}
	if uint32(F) < uint32(j) {
		goto ad
	}
	G = F
ae:
	k = F
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == k {
		goto ag
	}
	ca = g + k
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+16))))
	if base.B2i32(cb == 42)|base.B2i32(cb == 63)|base.B2i32(uint32(j) <= uint32(k+1)) != 0 {
		goto o
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ca+17))))
	if cc == 63 {
		goto o
	}
	if cc != 42 {
		goto ah
	}
o:
	k = k + 1
	goto af
d:
	dS = *(*int32)(unsafe.Add(a, _consts[19]))
	q = dS
	goto c
g:
	dR = *(*int32)(unsafe.Add(a, _consts[218]))
	q = dR
	goto c
E:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 65536 <= uint32(b0) {
		goto ai
	}
	if l != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	dG = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	g = n
	h = dG
ak:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = h
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = h
	m.StepsLeft = b - 1
	dJ = Fn4437(m, dI, g, e+32)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if p == 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if b3&64 != 0 {
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(p)))
	b4 = dL - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto e
	}
	if b3&128 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
e:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dN&64 == 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = g
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dP&64 == 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b5
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b6
	b7 = g + 16
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = b6
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == w {
		goto ar
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(w+b7))))
	if base.B2i32(b8 == 42)|base.B2i32(b8 == 63) != 0 {
		aP = w
		goto n
	}
	w = w + 1
	goto aq
D:
	if l1 == 0 {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cV == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bk == 2 {
		goto as
	}
	T = bk
	U = N
at:
	if T == 3 {
		goto au
	}
	aa = T
	ab = U
av:
	if aa == 4 {
		goto aw
	}
	ah = aa
	ai = ab
ax:
	if ah == 2 {
		goto ay
	}
	ao = ah
	ap = ai
az:
	if ao == 3 {
		goto aA
	}
	av = ao
	aw = ap
aB:
	if av == 4 {
		goto aC
	}
	aC = aw
	bP = av
aD:
	if bP == 5 {
		goto aE
	}
	f = aC
aF:
	aI = l4 + 12
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU == 0 {
		goto aG
	}
	aJ = bU
aH:
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aK+(dj|aJ)<<2)))
	if bV == -1 {
		goto p
	}
	aL = bV + aK
	bW = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if bW == f {
		aN = aL
		goto q
	}
	C = aL
	D = bW
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if base.B2i32(D == 0)|base.B2i32(dk != aJ) != 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bX != dl {
		goto r
	}
	m.StepsLeft = b - 1
	dm = Fn6404(m, D+16, f+16, bX)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		aN = C
		goto q
	}
r:
	bY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bY == -1 {
		goto p
	}
	aM = bY + aK
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if bZ != f {
		C = aM
		D = bZ
		goto aI
	}
	aN = aM
q:
	aO = aN
aJ:
	if aO != 0 {
		goto aK
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dp&64 == 0 {
		goto aL
	}
aM:
	if l != 0 {
		goto aN
	}
	E = f
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	m.StepsLeft = b - 1
	du = Fn4439(m, aI, E, e+32)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	q = E
	goto c
as:
	bl = N + 16
	bm = 8454923
	if bl == bm {
		goto aP
	}
	O = bl
	P = bm
	Q = 2
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		goto aR
	}
	R = 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[9]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[9]))))
	if bn == bo {
		O = O + R
		P = P + R
		Q = Q - R
		goto aQ
	}
	S = bn - bo
s:
	if S == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	T = cY
	U = bp
	goto at
aP:
	S = 0
	goto s
aR:
	S = 0
	goto s
au:
	bq = U + 16
	br = 8423668
	if bq == br {
		goto aS
	}
	V = bq
	W = br
	X = 3
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto aU
	}
	Y = 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[9]))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[9]))))
	if bs == bt {
		V = V + Y
		W = W + Y
		X = X - Y
		goto aT
	}
	Z = bs - bt
t:
	if Z == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aa = c1
	ab = bu
	goto av
aS:
	Z = 0
	goto t
aU:
	Z = 0
	goto t
aw:
	bv = ab + 16
	bw = 8477641
	if bv == bw {
		goto aV
	}
	ac = bv
	ad = bw
	ae = 4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto aX
	}
	af = 1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[9]))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[9]))))
	if bx == by {
		ac = ac + af
		ad = ad + af
		ae = ae - af
		goto aW
	}
	ag = bx - by
u:
	if ag == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ah = c4
	ai = bz
	goto ax
aV:
	ag = 0
	goto u
aX:
	ag = 0
	goto u
ay:
	bA = ai + 16
	bB = 8446689
	if bA == bB {
		goto aY
	}
	aj = bA
	ak = bB
	al = 2
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		goto a0
	}
	am = 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[9]))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[9]))))
	if bC == bD {
		aj = aj + am
		ak = ak + am
		al = al - am
		goto aZ
	}
	an = bC - bD
v:
	if an == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ao = c7
	ap = bE
	goto az
aY:
	an = 0
	goto v
a0:
	an = 0
	goto v
aA:
	bF = ap + 16
	bG = 8475859
	if bF == bG {
		goto a1
	}
	aq = bF
	ar = bG
	as = 3
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 0 {
		goto a3
	}
	at = 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[9]))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[9]))))
	if bH == bI {
		aq = aq + at
		ar = ar + at
		as = as - at
		goto a2
	}
	au = bH - bI
w:
	if au == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	av = da
	aw = bJ
	goto aB
a1:
	au = 0
	goto w
a3:
	au = 0
	goto w
aC:
	bK = aw + 16
	bL = 8485385
	if bK == bL {
		goto a4
	}
	ax = bK
	ay = bL
	az = 4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 0 {
		goto a6
	}
	aA = 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[9]))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[9]))))
	if bM == bN {
		ax = ax + aA
		ay = ay + aA
		az = az - aA
		goto a5
	}
	aB = bM - bN
x:
	if aB == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aC = bO
	bP = dd
	goto aD
a4:
	aB = 0
	goto x
a6:
	aB = 0
	goto x
aE:
	bQ = aC + 16
	bR = 8481743
	if bQ == bR {
		goto a7
	}
	aD = bQ
	aE = bR
	aF = 5
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 0 {
		goto a9
	}
	aG = 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(df)+uint32(_consts[9]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[9]))))
	if bS == bT {
		aD = aD + aG
		aE = aE + aG
		aF = aF - aG
		goto a8
	}
	aH = bS - bT
y:
	if aH == 0 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = dg
	goto aF
a7:
	aH = 0
	goto y
a9:
	aH = 0
	goto y
aG:
	m.StepsLeft = b - 1
	dh = Fn4386(m, f)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = di
	goto aH
p:
	aO = 0
	goto aJ
aK:
	v = *(*int32)(unsafe.Add(a, uint32(aO)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dn&64 != 0 {
		q = v
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = do + 1
	q = v
	goto c
aL:
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dq + 1
	goto aM
aN:
	dr = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ds = m.T0[dr].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt == 0 {
		E = ds
		goto aO
	}
a:
	m.StepsLeft = b
	return
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b0
	m.StepsLeft = b - 1
	Fn6180(m, 0, 2, 8496930, e+16)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
aj:
	dx = *(*int32)(unsafe.Add(a, _consts[8]))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if dy&64 == 0 {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	o = m.T0[dx].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b1&64 != 0 {
		goto bc
	}
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	b2 = dC - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto h
	}
	if b1&128 != 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	dE = Fn4825(m, 32)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	g = o
	h = dE
	goto ak
ba:
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = dz + 1
	goto bb
bc:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dB)
	goto h
bd:
	m.StepsLeft = b - 1
	Fn6429(m, o)
	a = m.M
	b = m.StepsLeft
	goto h
al:
	m.StepsLeft = b - 1
	Fn6429(m, p)
	a = m.M
	b = m.StepsLeft
	goto e
am:
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dO + 1
	goto an
ao:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ + 1
	goto ap
ar:
	aP = j
	goto n
aa:
	aQ = b9
	goto ab
ad:
	G = j
	goto ae
z:
	*(*uint16)(unsafe.Add(a, uint32(h+16+x<<1))) = uint16(y)
	if uint32(j) < uint32(y) {
		goto be
	}
	aR = j
bf:
	z = cd
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR == z {
		goto bh
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(z+b7))))
	if base.B2i32(ce == 42)|base.B2i32(ce == 63) != 0 {
		aS = z
		goto A
	}
	z = z + 1
	goto bg
ah:
	y = k
	cd = k
	goto z
ag:
	y = G
	cd = G
	goto z
be:
	aR = y
	goto bf
bi:
	cf = 255
	cg = aS - y&65535
	if uint32(cf) <= uint32(cg) {
		goto bj
	}
	ch = cg
bk:
	*(*uint8)(unsafe.Add(a, uint32(x+(h+26)))) = uint8(ch)
	F = aS
	x = x + 1
	goto ac
A:
	goto bi
bh:
	aS = aR
	goto A
bj:
	ch = cf
	goto bk
Y:
	bh = ba << 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bh
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	eC = Fn4877(m, cN, 8, bh, 0)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bi = eC
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bi
	eE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = eE
	cP = bi
	goto Z
bn:
	bb = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bb == 0 {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if t != er {
		goto i
	}
	cE = 16
	cF = bb + cE
	cG = cD + cE
	if cF == cG {
		goto bo
	}
	bc = cF
	bd = cG
	be = t
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == 0 {
		goto bq
	}
	bf = 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[9]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[9]))))
	if cH == cI {
		bc = bc + bf
		bd = bd + bf
		be = be - bf
		goto bp
	}
	bg = cH - cI
B:
	if bg != 0 {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	cJ = Fn317(m, 8445863, 8)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		goto br
	}
	cK = 0
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(e))) = eu
	m.StepsLeft = b - 1
	Fn4365(m, 16, 8571372, e)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto b
F:
	cj = 16
	ck = aT + cj
	cl = ci + cj
	if ck == cl {
		goto bt
	}
	aU = ck
	aV = cl
	aW = r
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == 0 {
		goto bv
	}
	aX = 1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[9]))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[9]))))
	if cm == cn {
		aU = aU + aX
		aV = aV + aX
		aW = aW - aX
		goto bu
	}
	aY = cm - cn
C:
	if aY == 0 {
		goto bn
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = dX
	goto G
bt:
	aY = 0
	goto C
bv:
	aY = base.B2i32(uint32(r) < uint32(r)) - base.B2i32(uint32(r) < uint32(r))
	goto C
H:
	m.StepsLeft = b - 1
	d1 = Fn4873(m, aZ)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d = d1
	goto I
K:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(a1+I))) = uint8(d4)
	I = I + 1
	goto J
L:
	m.StepsLeft = b - 1
	d6 = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = d7
	goto M
j:
	a8 = 0
	goto O
P:
	A = *(*int32)(unsafe.Add(a, uint32(a8)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if ec&64 != 0 {
		a9 = A
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ed + 1
	a9 = A
	goto m
Q:
	m.StepsLeft = b - 1
	ee = Fn4825(m, cA)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	cB = 150
	i = ee
	goto R
S:
	base.MemoryCopy(m, cC, a1, B)
	goto T
U:
	ej = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	L = ek
	goto V
W:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto X
i:
	ew = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	if u == 0 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cL&64 != 0 {
		goto f
	}
	ex = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = ex - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto f
	}
	if cL&128 != 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn4827(m, u)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
f:
	ez = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = q
	goto b
bo:
	bg = 0
	goto B
bq:
	bg = base.B2i32(uint32(t) < uint32(t)) - base.B2i32(uint32(t) < uint32(t))
	goto B
br:
	cK = cJ + 16
	goto bs
bw:
	m.StepsLeft = b - 1
	Fn6429(m, u)
	a = m.M
	b = m.StepsLeft
	goto f
bl:
	m.StepsLeft = b - 1
	eA = Fn4878(m, cN, 8, bh, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bi = eA
	goto bm
}
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, am, F, a3, z, G, an, a4, a5, a6, a7, ao, ap, aq, H, I int32
	var A, a8, J, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, c, q, ar int32
	var as, at, K, au, e, d, h, i, L, g, av, j, aw, t, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, ax, bt, bu, bv, B, k, bw, bx int32
	var ay, u, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, az, bI, bJ, bK int32
	var C, aA, N, r, O, aB, P, bL, aC, aD, bM, bN, bO, bP, aE, aF int32
	var Q, bQ, bR, aG, bS, bT, bU, l, bV, bW, v, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, aH, b7, b8, b9, D, n, aI, w, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, aJ, ck, cl, cm, E, R, S, cn, co int32
	var cp, cq, T, U, cr, aK, aL, cs, aM, ct, cu, cv, aN, aO, V, W int32
	var cw, X, Y, Z, aa, ab, ac, aP, aQ, f, s, x, o, ad, ae, cx int32
	var cy, aR, cz, cA, cB, af, ag, cC, aS, aT, cD, aU, cE, cF, cG, ah int32
	var cH, cI, aV, cJ, cK, cL, cM, ai, cN, cO, aj, ak, cP, aW, aX, cQ int32
	var aY, cR, cS, cT, cU, aZ, a0, a1, cV, cW, al, cX, a2, p, cY, cZ int32
	var c0, c1, c2, c3, c4 int32
	y = 0
	if uint32(l2) <= uint32(l1) {
		goto k
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch am - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 17, 18, 19, 20, 21, 22, 45, 49, 50, 51, 52, 53, 54:
		goto v
	case 11, 12, 13, 14, 15, 16, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44, 46, 47, 48:
		goto n
	case 38:
		goto w
	default:
	}
	if am != 118 {
		goto n
	}
w:
	F = l2 - l1
	if F <= 1 {
		goto k
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch a3 - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto x
	default:
	}
	m.StepsLeft = b - 1
	Fn2105(m, l0, l1+1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn2105(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto d
o:
	if a2 == 1 {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+20)) = p
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c0)+36)) = p
	if p == 0 {
		goto d
	}
	if uint32(l2) <= uint32(p) {
		goto z
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if c2 != 93 {
		goto A
	}
	m.StepsLeft = b
	return p + 1
n:
	m.StepsLeft = b - 1
	Fn2105(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto d
v:
	ba = 9231632
	bb = *(*int32)(unsafe.Add(a, _consts[219]))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ba, 16)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(be)+28)) = bc
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	if bg == 0 {
		goto B
	}
	bi = m.G0
	c = bi - 32
	m.G0 = c
	q = l1
	ar = y
	as = y
	at = y
	K = y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(q) {
		goto e
	}
	if ar&1 == 0 {
		goto D
	}
	aQ = 0
	f = aQ
	s = 1
	x = aQ
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = q + x
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch ad - 46 {
	case 0:
		goto F
	case 1:
		goto f
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto G
	default:
	}
	if base.B2i32(f&-5 == 0)|(base.B2i32(ad != 93)|base.B2i32(s != 3)) != 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ah|base.B2i32(f < 2) == 0 {
		goto H
	}
	if f != 3 {
		goto p
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if uint32(cI+(aV*10+ah*100)) < 256 {
		goto p
	}
	if 3 <= uint32(ah) {
		goto I
	}
	if 6 <= uint32(aV) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn2105(m, l0, o-1)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
b:
	al = 0
q:
	m.G0 = c + 32
	m.StepsLeft = b
	return al
x:
	z = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = l1 + z
	an = G + 2
	if uint32(l2) <= uint32(an) {
		goto k
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	switch a4 - 46 {
	case 0:
		goto L
	default:
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto M
	}
	m.StepsLeft = b - 1
	Fn2105(m, l0, G+2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto d
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = l1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a7)+32)) = l1
	ao = F - z
	ap = 3
	aq = G + ap
	H = ao - ap
	I = 1
	A = aq
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto O
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch a8 - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto P
	default:
		a2 = I
		p = A
		goto o
	}
M:
	z = z + 1
	goto K
a:
	m.StepsLeft = b
	return 0
O:
	a2 = ao - 2
	p = l1 + F
	goto o
P:
	J = 1
	H = H - J
	I = I + J
	A = A + J
	goto N
B:
	m.StepsLeft = b - 1
	Fn2103(m, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	Fn2105(m, l0, o)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	Fn2105(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
D:
	au = 0
	e = q
	d = au
	h = as
	i = at
	L = au
	g = K
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch av - 46 {
	case 0:
		goto R
	default:
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto S
	case 12:
		goto T
	case 19, 20, 21, 22, 23, 24:
		goto U
	case 47:
		goto V
	case 51, 52, 53, 54, 55, 56:
		goto W
	}
c:
	m.StepsLeft = b - 1
	Fn2105(m, l0, e)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
l:
	aP = X + 1
	if uint32(aP) < uint32(l2) {
		e = aP
		d = Y
		h = Z
		i = aa
		L = ab
		g = ac
		goto Q
	}
	goto e
m:
	cw = V + av
	*(*uint8)(unsafe.Add(a, uint32(c+28+d))) = uint8(cw)
	X = e
	Y = d + 1
	Z = h
	aa = i
	ab = W
	ac = g
	goto l
r:
	T = c + 28
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	switch d - 1 {
	case 0:
		aM = U
		goto X
	case 1:
		goto Y
	default:
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	aK = cr*10 + U*100
	aL = 2
Z:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aL+T))))
	aM = cs + aK
X:
	ct = aM & 255
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+28))
	*(*uint8)(unsafe.Add(a, uint32(cv)+12)) = uint8(ct)
	aN = 1
	aO = e + aN
	if uint32(aO) < uint32(l2) {
		q = aO
		ar = aN
		as = h
		at = i
		K = g
		goto C
	}
	goto e
V:
	if h == 0 {
		goto aa
	}
	if d <= 0 {
		R = g
		goto s
	}
	if 7 <= i {
		goto c
	}
	n = c + 28
	aI = 1
	w = c + 14 + g<<(uint(aI)%32)
	switch d - aI {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	default:
	}
af:
	R = g + 1
s:
	S = R << 1
	if S != 0 {
		goto ag
	}
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cp)+20)) = e
	al = e + 1
	goto q
R:
	aE = 0
	aF = 6
	if base.B2i32(h == aE)&base.B2i32(i < aF)|base.B2i32(aF < h+i)|(L|base.B2i32(d&-5 == aE)) != 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if Q|base.B2i32(d < 2) == 0 {
		goto ai
	}
	if d != 3 {
		goto r
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if uint32(bR+(aG*10+Q*100)) < 256 {
		goto r
	}
	if 3 <= uint32(Q) {
		goto aj
	}
	if 6 <= uint32(aG) {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn2105(m, l0, e-1)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
T:
	if 0 < d {
		goto al
	}
	N = d
	r = i
	O = g
am:
	if 8-h <= r {
		goto c
	}
	if l2-e <= 1 {
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aB == 58 {
		goto an
	}
	if base.B2i32(r == 0)|base.B2i32(aB == 93) != 0 {
		goto c
	}
	X = e
	Y = N
	Z = h
	aa = r
	ab = 0
	ac = O
	goto l
S:
	if d == 4 {
		goto c
	}
	V = 208
	W = L
	goto m
U:
	if d == 4 {
		goto c
	}
	V = 201
	W = 1
	goto m
W:
	if d == 4 {
		goto c
	}
	V = 169
	W = 1
	goto m
al:
	if h != 0 {
		goto ao
	}
	k = c + 28
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	ay = 1
	u = bx + i<<(uint(ay)%32)
	switch d - ay {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	default:
	}
at:
	aA = g
au:
	N = 0
	r = i + 1
	O = aA
	goto am
ao:
	j = c + 28
	aw = 1
	t = c + 14 + g<<(uint(aw)%32)
	switch d - aw {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	default:
	}
az:
	aA = g + 1
	goto au
g:
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(B)
	goto az
ay:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ax = 4
	bt = br + bs<<(uint(ax)%32)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	B = bu + bv<<(uint(ax)%32)
	goto g
ax:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	B = bp + bq<<4
	goto g
aw:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = bm + bn<<4
	goto g
av:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = bk
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(C)
	goto at
as:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	az = 4
	bI = bG + bH<<(uint(az)%32)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bI)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	C = bJ + bK<<(uint(az)%32)
	goto h
ar:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	C = bE + bF<<4
	goto h
aq:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	C = bB + bC<<4
	goto h
ap:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(by)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	C = bz
	goto h
an:
	P = e + 1
	if h != 0 {
		goto aA
	}
	aC = r << 1
	aD = 16 - aC
	if aD != 0 {
		goto aB
	}
aC:
	if l2-P <= 1 {
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bO != 58 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn2105(m, l0, e+2)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
aA:
	m.StepsLeft = b - 1
	Fn2105(m, l0, P)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
aB:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	base.MemoryFill(m, bN+aC, int32(0), aD)
	goto aC
aD:
	X = P
	Y = N
	Z = 1
	aa = r
	ab = 0
	ac = O
	goto l
ai:
	m.StepsLeft = b - 1
	Fn2105(m, l0, e-d)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
aj:
	m.StepsLeft = b - 1
	Fn2105(m, l0, e-3)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ak:
	m.StepsLeft = b - 1
	Fn2105(m, l0, e-2)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
aa:
	if base.B2i32(i != 7)|base.B2i32(d <= 0) != 0 {
		goto c
	}
	l = c + 28
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	v = bW + 14
	switch d - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	default:
	}
aI:
	R = g
	goto s
i:
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(D)
	goto aI
aH:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aH = 4
	b7 = b5 + b6<<(uint(aH)%32)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(b7)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	D = b8 + b9<<(uint(aH)%32)
	goto i
aG:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	D = b3 + b4<<4
	goto i
aF:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	D = b0 + b1<<4
	goto i
aE:
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bX)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	D = bY
	goto i
j:
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(E)
	goto af
ae:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aJ = 4
	ck = ci + cj<<(uint(aJ)%32)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ck)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	E = cl + cm<<(uint(aJ)%32)
	goto j
ad:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cf)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	E = cg + ch<<4
	goto j
ac:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cc)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = cd + ce<<4
	goto j
ab:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ca)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = cb
	goto j
ag:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+28))
	base.MemoryCopy(m, co-S+16, c+14, S)
	goto ah
Y:
	aK = U * 10
	aL = 1
	goto Z
t:
	a1 = x + 1
	if l2-q != a1 {
		f = a0
		s = aZ
		x = a1
		goto E
	}
	goto e
aJ:
	cU = ad - 48
	*(*uint8)(unsafe.Add(a, uint32(c+28+f))) = uint8(cU)
	aZ = s
	a0 = f + 1
	goto t
F:
	if base.B2i32(f&-5 == 0)|base.B2i32(s == 4) != 0 {
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ae|base.B2i32(f < 2) == 0 {
		goto aK
	}
	if f != 3 {
		goto u
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if uint32(cy+(aR*10+ae*100)) < 256 {
		goto u
	}
	if 3 <= uint32(ae) {
		goto aL
	}
	if 6 <= uint32(aR) {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn2105(m, l0, o-1)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
G:
	if f != 4 {
		goto aJ
	}
	goto f
aK:
	m.StepsLeft = b - 1
	Fn2105(m, l0, q-f+x)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
u:
	af = c + 28
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	switch f - 1 {
	case 0:
		aU = ag
		goto aN
	case 1:
		goto aO
	default:
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	aS = cC*10 + ag*100
	aT = 2
aP:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aT+af))))
	aU = cD + aS
aN:
	cE = aU & 255
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+28))
	*(*uint8)(unsafe.Add(a, uint32(cG+s+12))) = uint8(cE)
	aZ = s + 1
	a0 = 0
	goto t
aL:
	m.StepsLeft = b - 1
	Fn2105(m, l0, o-3)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
aM:
	m.StepsLeft = b - 1
	Fn2105(m, l0, o-2)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto b
aO:
	aS = ag * 10
	aT = 1
	goto aP
H:
	m.StepsLeft = b - 1
	Fn2105(m, l0, q-f+x)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
p:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = o
	ai = K << 1
	if ai != 0 {
		goto aQ
	}
aR:
	aj = c + 28
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	switch f - 1 {
	case 0:
		aY = ak
		goto aS
	case 1:
		goto aT
	default:
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	aW = cP*10 + ak*100
	aX = 2
aU:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aX+aj))))
	aY = cQ + aW
aS:
	cR = aY & 255
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+28))
	*(*uint8)(unsafe.Add(a, uint32(cT)+15)) = uint8(cR)
	al = o + 1
	goto q
I:
	m.StepsLeft = b - 1
	Fn2105(m, l0, o-3)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
J:
	m.StepsLeft = b - 1
	Fn2105(m, l0, o-2)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
aQ:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+28))
	base.MemoryCopy(m, cO-ai+12, c+14, ai)
	goto aR
aT:
	aW = ak * 10
	aX = 1
	goto aU
y:
	m.StepsLeft = b - 1
	Fn2105(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto d
z:
	m.StepsLeft = b - 1
	Fn2105(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
A:
	m.StepsLeft = b - 1
	Fn2105(m, l0, p)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[220])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(ae<<3)+uint32(_consts[221])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(I&255*760+aF+Y<<2)+uint32(_consts[222])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[220])))
	if uint32(j) < uint32(aY) {
		F = P
		s = i
		goto f
	}
	ad = aY
	ae = P
	goto k
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[220])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[220])))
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
func Fn2654(m *base.Module, l0 int32, l1 int32) {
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
	aW = Fn674(m, z, aV)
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
	Fn657(m, a0, aX, 0, aZ, aY)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[203]))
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
	Fn4561(m, c)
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
	Fn656(m, aU, aU)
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
	Fn705(m, c)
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
	dV = *(*int32)(unsafe.Add(a, _consts[203]))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	m.StepsLeft = b - 1
	dX = Fn4439(m, dT, dW, v)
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
	Fn4568(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = b - 1
	Fn4560(m, c)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	Fn4558(m, c)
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
	cC = *(*int32)(unsafe.Add(a, _consts[203]))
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
	cH = *(*int32)(unsafe.Add(a, _consts[203]))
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
	cM = *(*int32)(unsafe.Add(a, _consts[203]))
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
	cR = *(*int32)(unsafe.Add(a, _consts[203]))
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
	do = *(*int32)(unsafe.Add(a, _consts[203]))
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
	Fn4375(m, 8484253, 0)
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
	Fn4563(m, c)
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
	cW = *(*int32)(unsafe.Add(a, _consts[203]))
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
	c1 = *(*int32)(unsafe.Add(a, _consts[203]))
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
	c6 = *(*int32)(unsafe.Add(a, _consts[203]))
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
	db = *(*int32)(unsafe.Add(a, _consts[203]))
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
	dg = *(*int32)(unsafe.Add(a, _consts[203]))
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
	Fn4547(m, e)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto aD
u:
	m.StepsLeft = b - 1
	Fn664(m, 2, 8484315, 0)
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
	Fn4562(m, 8)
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
	Fn705(m, c)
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
	q = Fn4493(m, dz)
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
	dH = *(*int32)(unsafe.Add(a, _consts[223]))
	m.StepsLeft = b - 1
	b9 = Fn4263(m, dH)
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
	dC = Fn4433(m, q)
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
	Fn4547(m, c)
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
	Fn4869(m, w)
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
	Fn4547(m, c)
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
	Fn4547(m, c)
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
	Fn4827(m, t)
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
	Fn4547(m, c)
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
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c)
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
	em = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8430464, o)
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
	Fn4869(m, x)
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
	eu = Fn753(m, et, e)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4543(m, l2)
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
	Fn4543(m, l2)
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
	Fn4543(m, l2)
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
	Fn4543(m, l2)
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
	Fn4543(m, l2)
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
	bm = *(*int32)(unsafe.Add(a, _consts[225]))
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
	Fn4543(m, l2)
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
	Fn4543(m, l2)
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
	Fn4543(m, l2)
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
	Fn4543(m, l2)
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
	Fn4543(m, l2)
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
func Fn3649(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, u, bf, bg, i, bh, l, aD, bi, f, aE, bj, bk, d, bl, v int32
	var aF, j, w, aG, ab, ac, bm, aH, bn, aI, bo, bp, bq, J, aJ, br int32
	var aK, bs, n, aL, x, bt, K, ad, bu, bv, L, ae, bw, bx, aM, af int32
	var aN, by, g, N, bz, ag, aO, aP, bA, bB, bC, bD, aQ, bE, bF, aR int32
	var bG, bH, bI, aS, O, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, ah, bV, bW, bX, bY, bZ, b0, ai, aT, b1, b2, b3, b4, b5, b6 int32
	var b7, aU, b8, b9, ca, cb, o, p, cc, cd, ce, k, cf, cg, aV, ch int32
	var ci, aj, cj, ck, cl, cm, cn, co, y, z, cp, aW, aX, cq, c, q int32
	var cr, cs, r, ct, cu, ak, cv, cw, cx, cy, aY, cz, A, B, cA, cB int32
	var P, al, cC, aZ, cD, cE, a0, cF, cG, cH, Q, cI, cJ, R, am, cK int32
	var a1, cL, cM, a2, cN, an, ao, ap, cO, cP, aq, cQ, cR, S, s, ar int32
	var a3, as, a4, cS, C, D, cT, a5, cU, at, cV, cW, a6, T, h, cX int32
	var a7, cY, E, cZ, c0, F, G, c1, c2, c3, U, V, W, X, e, au int32
	var c4, c5, t, c6, c7, av, c8, c9, da, db, a8, dc, H, I, dd, de int32
	var Y, aw, df, a9, dg, dh, ba, di, dj, dk, Z, dl, dm, aa, ax, dn int32
	var bb, do, dp, dq, bc, dr, ay, az, aA, ds, dt, aB, du, aC, bd, dv int32
	var dw int32
	var dx int64
	_ = cl
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bf != 7 {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if uint32(a3) < uint32(s) {
		goto y
	}
	as = a3
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if cS&4 != 0 {
		goto A
	}
	T = s
	h = a4 + s*24
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == as {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = T + 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cZ == 0 {
		e = h
		au = E
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + c0
	G = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if G == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if c2&64 != 0 {
		U = h
		V = E
		W = F
		X = 6
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c3 + 1
	U = h
	V = E
	W = F
	X = 262
f:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = X
	e = U
	au = V
m:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if c4 == 8 {
		goto F
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dq == 10 {
		goto G
	}
	ay = e
	az = au
H:
	aA = *(*int32)(unsafe.Add(a, uint32(ay)))
	ds = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = l0 + dt
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	if az&65280 != 0 {
		goto I
	}
J:
	aC = l1 + 28
n:
	m.StepsLeft = b
	return aC
x:
	bg = m.G0
	i = bg - 16
	m.G0 = i
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = bh + l0
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if bi == 8595728 {
		goto K
	}
	f = 0
L:
	if f == 0 {
		goto M
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+68))
	aS = bI + 1
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aS
	O = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if aS == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+16))
	m.StepsLeft = b - 1
	m.T0[bJ].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[226]))
	if bL != 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != -1 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, _consts[226]))
	if bR == 0 {
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bS&6 == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bT)+8)) = 0
b:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = cb
h:
	m.G0 = i + 16
	m.StepsLeft = b
	return S
d:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cr == 8 {
		goto O
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cM == 10 {
		goto P
	}
	an = c
	ao = q
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(an)))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = l0 + cP
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	if ao&65280 == 0 {
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cQ + 1
c:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = cR + 28
	goto h
p:
	cc = *(*int32)(unsafe.Add(a, _consts[227]))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(cc+cd*12)+4)) = N + 1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ce == 0 {
		c = o
		q = p
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if k == 0 {
		goto R
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if ch != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	cl = Fn4664(m, k, i+12, i+8, i+4)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	co = *(*int32)(unsafe.Add(a, uint32(i)+8))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	z = Fn4873(m, y&-8+24)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	aW = z + 16
	if y != 0 {
		goto T
	}
U:
	aX = l0 + cn
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(aX))) = z
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(y+aW))) = uint8(cq)
	c = o
	q = p
	goto d
i:
	o = g
	p = ag
	goto p
g:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = l1 + b7
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[228])))
	if b8 != 1 {
		S = aU
		goto h
	}
	m.StepsLeft = b - 1
	b9 = Fn3194(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	S = b9
	goto h
K:
	f = aD
	goto L
M:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	bj = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	m.StepsLeft = b - 1
	d = m.T0[bk].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, _consts[227]))
	j = aF + v*12
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == d {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if v != aG {
		goto V
	}
	J = w
W:
	if 4294967293 < uint32(J-1) {
		goto q
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+10)))
	if aJ == 255 {
		goto q
	}
	br = aJ - 1
	*(*uint8)(unsafe.Add(a, uint32(J)+10)) = uint8(br)
q:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aK != 255 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	n = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aL) < uint32(n) {
		goto Z
	}
	x = aL
aa:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bt&4 != 0 {
		goto ab
	}
	L = n
	ae = n*24 + 8
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == x {
		af = x
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+ae))))
	if bx != 0 {
		aM = L
		goto r
	}
	L = L + 1
	ae = ae + 24
	goto ac
a:
	m.StepsLeft = b
	return 0
ad:
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = by + aN*24
	N = aN
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bz) <= uint32(N) {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ag == 0 {
		goto l
	}
	if ag == 12 {
		goto af
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+24))
	if bF == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if aR == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	bG = Fn4295(m, aQ, aR, 1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto i
	}
l:
	g = g + 24
	N = N + 1
	goto ae
j:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	goto ad
V:
	ab = aG
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == ab {
		m.StepsLeft = b - 1
		Fn4431(m, v)
		a = m.M
		b = m.StepsLeft
		bq = *(*int32)(unsafe.Add(a, uint32(j)))
		J = bq
		goto W
	}
	ac = aF + ab*12
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if d != bm {
		bp = *(*int32)(unsafe.Add(a, uint32(ac)+8))
		ab = bp
		goto ag
	}
	if 4294967293 < uint32(w-1) {
		goto s
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+10)))
	if aH == 255 {
		goto s
	}
	bn = aH - 1
	*(*uint8)(unsafe.Add(a, uint32(w)+10)) = uint8(bn)
s:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aI != 255 {
		goto ah
	}
ai:
	dx = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(j))) = dx
	m.StepsLeft = b - 1
	Fn4431(m, v)
	a = m.M
	b = m.StepsLeft
	goto j
ah:
	bo = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bo)
	goto ai
X:
	bs = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bs)
	goto Y
Z:
	x = n
	goto aa
k:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af
	goto j
r:
	af = aM
	goto k
ab:
	K = n
	ad = n<<4 | 8
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == x {
		af = x
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+ad))))
	if bv != 0 {
		aM = K
		goto r
	}
	K = K + 1
	ad = ad + 16
	goto aj
af:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if aP == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(g+20)))
	m.StepsLeft = b - 1
	bC = Fn4295(m, bA, bB, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto l
	}
	o = aO
	p = aP
	goto p
o:
	bU = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	ah = m.T0[bU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[226]))
	if bW != 0 {
		goto ak
	}
	if ah == 0 {
		goto g
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bZ == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = l0 + b0
	aT = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if aT != 0 {
		goto al
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = b5
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c = ah
	q = b6
	goto d
N:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bM&6 == 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bN)+8)) = 0
	goto b
ak:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bX&6 == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bY)+8)) = 0
	goto b
al:
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32, int32))(m, f, ai)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[226]))
	if b2 == 0 {
		goto t
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if b3&6 == 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+b4)+8)) = 0
	goto b
R:
	cf = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = l0 + cg
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = cf
	c = o
	q = p
	goto d
S:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = l0 + ci
	*(*int32)(unsafe.Add(a, uint32(aj))) = k
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cj&64 == 0 {
		ck = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = ck + 1
		*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 262
		c = o
		q = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 6
	c = o
	q = p
	goto d
T:
	base.MemoryCopy(m, aW, co, y)
	goto U
O:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if ct == 0 {
		Q = r
		goto u
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if cu == 10 {
		goto am
	}
	A = r
an:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cA == 10 {
		goto ao
	}
	P = c
ap:
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	cC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	if aZ&65280 != 0 {
		goto aq
	}
ar:
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	a0 = cE - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 == 0 {
		goto as
	}
	cG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if cG&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, B)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto c
u:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cI == 10 {
		goto at
	}
	R = c
au:
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	cK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(Q))) = am
	if a1&65280 == 0 {
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = cL + 1
	goto c
am:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if cv != 0 {
		goto av
	}
	aY = ak + 8
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+17)))
	if cz == 0 {
		Q = aY
		goto u
	}
	A = aY
	goto an
av:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	m.StepsLeft = b - 1
	Fn3175(m, r, c, 8, int32(uint32(cx)>>31))
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto c
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	P = cB + 8
	goto ap
aq:
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cD + 1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4546(m, B)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
at:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	R = cJ + 8
	goto au
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	an = a2 + 8
	ao = cN
	goto Q
y:
	as = s
	goto z
v:
	m.StepsLeft = b - 1
	dv = Fn3194(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	m.StepsLeft = b
	return dv
A:
	C = s
	D = a4 + s<<4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == as {
		goto ax
	}
	at = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if at == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = C + 1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cV == 0 {
		e = D
		au = at
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a6 = l0 + cW
	*(*int32)(unsafe.Add(a, uint32(a6))) = C
	U = D
	V = at
	W = a6
	X = 4
	goto f
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = l1 + cT
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[228])))
	if cU != 1 {
		aC = a5
		goto n
	}
	bd = a5
	goto v
ay:
	C = C + 1
	D = D + 16
	goto aw
C:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a7 = l1 + cX
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[228])))
	if cY == 1 {
		bd = a7
		goto v
	}
	aC = a7
	goto n
D:
	T = T + 1
	h = h + 24
	goto B
E:
	c1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c1
	U = h
	V = E
	W = F
	X = 4
	goto f
F:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = l0 + c5
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if c6 == 0 {
		Z = t
		goto w
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if c7 == 10 {
		goto az
	}
	H = t
aA:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dd == 10 {
		goto aB
	}
	Y = e
aC:
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	df = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	if a9&65280 != 0 {
		goto aD
	}
aE:
	dh = *(*int32)(unsafe.Add(a, uint32(I)))
	ba = dh - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba == 0 {
		goto aF
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dj&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4530(m, I)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
e:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return dp + 28
w:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dl == 10 {
		goto aG
	}
	aa = e
aH:
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	dn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax
	if bb&65280 == 0 {
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = do + 1
	goto e
az:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	c8 = *(*int32)(unsafe.Add(a, uint32(av)+24))
	if c8 != 0 {
		goto aI
	}
	a8 = av + 8
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(av)+17)))
	if dc == 0 {
		Z = a8
		goto w
	}
	H = a8
	goto aA
aI:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	m.StepsLeft = b - 1
	Fn3175(m, t, e, 8, int32(uint32(da)>>31))
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto e
aB:
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = de + 8
	goto aC
aD:
	dg = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg + 1
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4546(m, I)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto e
aG:
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = dm + 8
	goto aH
G:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	dr = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	ay = bc + 8
	az = dr
	goto H
I:
	du = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = du + 1
	goto J
}
func Fn3912(m *base.Module, l0 int32, l1 int32) int32 {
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
		aX = 8463491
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
	cN = Fn652(m, al)
	a = m.M
	b = m.StepsLeft
	T = cN
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8456530, g)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
H:
	cP = *(*int32)(unsafe.Add(a, _consts[226]))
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
	cX = *(*int32)(unsafe.Add(a, _consts[227]))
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
	c7 = Fn4664(m, p, g+44, g+40, g+36)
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
	J = Fn4873(m, I&-8+24)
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
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[228])))
	if cT != 1 {
		V = aY
		goto h
	}
	m.StepsLeft = b - 1
	cU = Fn3194(m, l0, aY)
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
	if bu == 8595728 {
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
	cn = *(*int32)(unsafe.Add(a, _consts[226]))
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
	ct = *(*int32)(unsafe.Add(a, _consts[226]))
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
	r = Fn4432(m, bf, h)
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
	bn = *(*int32)(unsafe.Add(a, _consts[227]))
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
	bi = *(*int32)(unsafe.Add(a, _consts[227]))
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
	aw = *(*int32)(unsafe.Add(a, _consts[227]))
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
	ci = Fn4295(m, aQ, aR, 1)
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
		Fn4431(m, C)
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
	Fn4431(m, C)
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
	bP = Fn4295(m, bN, bO, 0)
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
	v = Fn4851(m)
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
	Fn3172(m, v+24, H)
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
	bY = Fn4271(m, aJ, e)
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
	G = Fn4274(m, u)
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
	Fn4371(m, 0, 8527324, g+16)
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
	cy = *(*int32)(unsafe.Add(a, _consts[226]))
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
	cE = *(*int32)(unsafe.Add(a, _consts[226]))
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
	aX = 8477641
	goto n
E:
	T = 8481743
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
	w = Fn4851(m)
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
	Fn4530(m, a6)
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
	Fn4546(m, q)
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
func Fn4337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ch = Fn4301(m, p, l1, bb, l0, e+16)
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
	Fn4547(m, e+16)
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
	w = Fn4279(m, l0)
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
	Q = Fn4297(m, w, l1)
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
	dP = Fn4337(m, w, l1, l2, l3)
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
	cL = Fn4297(m, L, l1)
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
	cO = Fn4337(m, L, l1, l2, l3)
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
	cy = Fn6404(m, I+16, l1+16, bl)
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
	cs = *(*int32)(unsafe.Add(a, _consts[226]))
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
	aO = *(*int32)(unsafe.Add(a, _consts[229]))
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
	bU = Fn6404(m, y+16, l1+16, aL)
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
	bP = Fn4386(m, l1)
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
	aP = 11299392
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
	aU = Fn4404(m, f+88, l1)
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
	Fn4371(m, bc, 8527456, e)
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
	cj = *(*int32)(unsafe.Add(a, _consts[226]))
	if cj == bd {
		goto t
	}
	c = bd
	goto b
S:
	m.StepsLeft = b - 1
	ck = Fn4584(m, e+16)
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
	ct = Fn4386(m, l1)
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
	cB = Fn4584(m, q)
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
	l = Fn4297(m, l0, l1)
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
	Fn4303(m, l0, l1, av)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	br = Fn4584(m, av)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, av)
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
	c5 = Fn6404(m, O+16, l1+16, bw)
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
	Fn4530(m, l0)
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
	cH = Fn4273(m, l0)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	L = cI
	goto X
k:
	r = 0
	dk = *(*int32)(unsafe.Add(a, _consts[226]))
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
	Fn4304(m, l0, l1, bD)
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
	Fn4547(m, e+16)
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
	c0 = Fn4386(m, l1)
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
	de = Fn4585(m, g)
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
	Fn4562(m, 18)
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
	dy = Fn4585(m, h)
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
	Fn4562(m, 18)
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
	Fn4270(m, l0)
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
	dS = Fn4337(m, w, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	c = dS
	goto b
}
func Fn4874(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, be, bf, bg, bh, ag, bi, bj, bk, bl, d, bm, ah, f, o, ai int32
	var p, q, aj, g, bn, B, ak, C, al, am, bo, D, an, ao, ap, aq int32
	var r, E, bp, ar, bq, as, at, au, br, F, s, av, G, aw, ax, bs int32
	var H, ay, az, aA, t, I, bt, aB, bu, aC, aD, aE, bv, J, bw, aF int32
	var u, aG, bx, aH, aI, aJ, e, aK, v, aL, k, by, K, aM, bz, l int32
	var w, aN, bA, aO, aP, x, L, N, aQ, aR, bB, aS, O, P, aT, bC int32
	var Q, aU, bD, y, R, j, aV, i, n, S, bE, aW, T, U, aX, bF int32
	var V, aY, aZ, bG, bH, a0, bI, W, a1, bJ, X, a2, a3, bK, a4, a5 int32
	var z, Y, Z, a6, a7, bL, aa, ab, a8, ac, ad, ae, a9, bM, bN, h int32
	var ba, bO, bP, af, bQ, bb, A, bc, bR, bd, bS, bT int32
	c = *(*int32)(unsafe.Add(a, _consts[230]))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be != 0 {
		goto h
	}
	ag = l0 & 2097151
	if ag == 0 {
		goto i
	}
	d = l0 & -2097152
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == bm {
		goto j
	}
c:
	m.StepsLeft = b - 1
	Fn4824(m, 8503311)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh == 0 {
		m.StepsLeft = b
		return bg
	}
a:
	m.StepsLeft = b
	return 0
i:
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bk = Fn4842(m, c, l0, l1, l1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b
	return bk
k:
	m.StepsLeft = b - 1
	bi = Fn4836(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b
	return bi
e:
	if f != 0 {
		goto l
	}
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ - g
	bb = ap + q<<2
	A = *(*int32)(unsafe.Add(a, uint32(bb)))
	if A != l0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4824(m, 8571782)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return 0
b:
	if uint32(h) < uint32(l1) {
		goto o
	}
	ba = l1
p:
	m.StepsLeft = b - 1
	bO = Fn4843(m, c, l0, f, ba)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b
	return bO
q:
	m.StepsLeft = b - 1
	Fn4824(m, 8571782)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ah = 8
	if uint32(l1) <= uint32(ah) {
		goto r
	}
	f = l1
s:
	o = int32(uint32(ag) >> 12)
	ai = d | o<<2
	p = *(*int32)(unsafe.Add(a, uint32(ai)+432))
	if p < 0 {
		goto t
	}
	if l0&4095|base.B2i32(uint32(p) <= 1073741823) != 0 {
		goto c
	}
	e = p << 12 & 4190208
	if 2089983 < uint32(l1-3073) {
		h = e
		goto b
	}
	aK = f + 4095
	v = aK & 4190208
	if v == e {
		goto d
	}
	aL = ai + 432
	k = int32(uint32(aK) >> 12)
	if uint32(v) < uint32(e) {
		goto u
	}
	R = o + k
	if 512 < uint32(R) {
		h = e
		goto b
	}
	j = d + 368
	aV = int32(uint32(e) >> 12)
	i = aV + o
	n = int32(uint32(i) >> 5)
	S = k - aV
	if S == 1 {
		goto v
	}
	aW = i & 31
	T = R - 1
	U = int32(uint32(T) >> 5)
	if U != n {
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	W = -1
	a1 = bI & (W << (uint(aW) % 32) & int32(uint32(W)>>(uint(T^W)%32)))
x:
	if a1 != 0 {
		h = e
		goto b
	}
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = bJ + (v - e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(X) < uint32(a2) {
		goto z
	}
	a3 = X
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a3
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bK - S
	if S == 1 {
		goto B
	}
	a4 = i & 31
	a5 = 5
	z = int32(uint32(i) >> (uint(a5) % 32))
	Y = R - 1
	Z = int32(uint32(Y) >> (uint(a5) % 32))
	if z != Z {
		goto C
	}
	ac = -1
	ad = z
	ae = ac << (uint(a4) % 32) & int32(uint32(ac)>>(uint(Y^ac)%32))
g:
	a9 = j + ad<<2
	bM = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bM | ae
	*(*int32)(unsafe.Add(a, uint32(aL))) = k | 1073741824
d:
	m.StepsLeft = b
	return l0
r:
	f = ah
	goto s
t:
	q = p & 31
	aj = q << 2
	g = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[231])))
	if uint32(f) <= uint32(g) {
		goto D
	}
	if 3072 < uint32(l1) {
		h = g
		goto b
	}
	F = f - 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 64 {
		goto E
	}
	av = base.I32_clz(F)
	G = int32(uint32(F)>>(uint(29-av)%32)) - av<<2 + 104
F:
	aw = G << 2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[231])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = ax + bs
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	if uint32(H) < uint32(s) {
		goto G
	}
	ay = H
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	az = c + 20
	aA = aw + az
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	if t != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aE = Fn4837(m, c, G)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aE == 0 {
		goto f
	}
	J = aE
J:
	if g != 0 {
		goto K
	}
L:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw - g
	aF = az + q<<2
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	if l0 == u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	aG = l0 + g - 4
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = 16711935
	*(*int32)(unsafe.Add(a, uint32(aG))) = bx ^ (aG ^ (base.I32_rotr(u, int32(24))&aH | base.I32_rotr(u&aH, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(aF))) = l0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aI) < uint32(s) {
		goto M
	}
	aJ = aI
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	m.StepsLeft = b
	return J
D:
	if q == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[232])))
	if uint32(bn) < uint32(f) {
		goto d
	}
	B = f - 1
	if uint32(l1) <= 64 {
		goto O
	}
	ak = base.I32_clz(B)
	C = int32(uint32(B)>>(uint(29-ak)%32)) - ak<<2 + 104
P:
	al = C << 2
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[231])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = am + bo
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(D) < uint32(an) {
		goto Q
	}
	ao = D
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	ap = c + 20
	aq = al + ap
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	au = Fn4837(m, c, C)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if au != 0 {
		af = au
		goto e
	}
	goto f
O:
	C = int32(uint32(B) >> 3)
	goto P
Q:
	ao = an
	goto R
S:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(aq))) = E
	af = r
	goto e
T:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = r + am - 4
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bp ^ (bq ^ ar)
	at = 16711935
	if E != base.I32_rotr(as&at, int32(8))|base.I32_rotr(as, int32(24))&at {
		goto c
	}
	goto U
E:
	G = int32(uint32(F) >> 3)
	goto F
G:
	ay = s
	goto H
I:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(aA))) = I
	J = t
	goto J
V:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = t + ax - 4
	bu = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bt ^ (bu ^ aB)
	aD = 16711935
	if I != base.I32_rotr(aC&aD, int32(8))|base.I32_rotr(aC, int32(24))&aD {
		goto c
	}
	goto W
K:
	base.MemoryCopy(m, J, l0, g)
	goto L
M:
	aJ = s
	goto N
u:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = e - v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = by - K
	*(*int32)(unsafe.Add(a, uint32(aL))) = k | 1073741824
	aM = int32(uint32(K) >> 12)
	bz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aM + bz
	l = o + k
	w = d + 368
	if K == 4096 {
		goto X
	}
	aO = l & 31
	aP = 5
	x = int32(uint32(l) >> (uint(aP) % 32))
	L = l + aM - 1
	N = int32(uint32(L) >> (uint(aP) % 32))
	if x != N {
		goto Y
	}
	aU = w + x<<2
	bD = *(*int32)(unsafe.Add(a, uint32(aU)))
	y = -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bD & (y<<(uint(aO)%32)&int32(uint32(y)>>(uint(L^y)%32)) ^ y)
	m.StepsLeft = b
	return l0
X:
	aN = w + int32(uint32(l)>>3)&262140
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA & base.I32_rotl(int32(-2), l)
	m.StepsLeft = b
	return l0
Y:
	aQ = x << 2
	aR = w + aQ
	bB = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = bB & int32(int64(aS<<(uint(aO)%32))^int64(aS))
	O = x - N + 1
	P = d + aQ + 372
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		aT = w + N<<2
		bC = *(*int32)(unsafe.Add(a, uint32(aT)))
		Q = -1
		*(*int32)(unsafe.Add(a, uint32(aT))) = bC & (int32(uint32(Q)>>(uint(L^Q)%32)) ^ Q)
		m.StepsLeft = b
		return l0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	O = O + 1
	P = P + 4
	goto Z
v:
	bE = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	if int32(uint32(bE)>>(uint(i)%32))&1 == 0 {
		goto y
	}
	h = e
	goto b
w:
	aX = n << 2
	bF = *(*int32)(unsafe.Add(a, uint32(j+aX)))
	if int32(uint32(bF)>>(uint(aW)%32)) != 0 {
		h = e
		goto b
	}
	V = d + aX + 372
	aY = n - U
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY + 1
	if aZ == 0 {
		bH = *(*int32)(unsafe.Add(a, uint32(j+U<<2)))
		a0 = -1
		a1 = bH & int32(uint32(a0)>>(uint(T^a0)%32))
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if bG == 0 {
		V = V + 4
		aY = aZ
		goto aa
	}
	h = e
	goto b
z:
	a3 = a2
	goto A
B:
	ad = int32(uint32(i) >> 5)
	ae = int32(1) << (uint(i) % 32)
	goto g
C:
	a6 = z << 2
	a7 = j + a6
	bL = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = int32(int64(bL) | int64(int32(-1)<<(uint(a4)%32)))
	aa = z - Z + 1
	ab = d + a6 + 372
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		a8 = -1
		ad = Z
		ae = int32(uint32(a8) >> (uint(Y^a8) % 32))
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = -1
	aa = aa + 1
	ab = ab + 4
	goto ab
o:
	ba = h
	goto p
l:
	base.MemoryCopy(m, af, l0, f)
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	bc = l0 + g - 4
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = 16711935
	*(*int32)(unsafe.Add(a, uint32(bc))) = bR ^ (bc ^ (base.I32_rotr(A, int32(24))&bd | base.I32_rotr(A&bd, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(bb))) = l0
	m.StepsLeft = b
	return af
}
func Fn4875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bg, bh, bi, bj, ai, bk, bl, bm, bn, d, bo, aj, f, o, ak int32
	var p, q, al, g, bp, B, am, C, an, ao, bq, D, ap, aq, ar, as int32
	var r, E, br, at, bs, au, av, aw, bt, F, s, ax, G, ay, az, bu int32
	var H, aA, aB, aC, t, I, bv, aD, bw, aE, aF, aG, bx, J, K, by int32
	var aH, u, aI, bz, aJ, aK, aL, e, aM, v, aN, k, bA, L, aO, bB int32
	var l, w, aP, bC, aQ, aR, x, N, O, aS, aT, bD, aU, P, Q, aV int32
	var bE, R, aW, bF, y, S, j, aX, i, n, T, bG, aY, U, V, aZ int32
	var bH, W, a0, a1, bI, bJ, a2, bK, X, a3, bL, Y, a4, a5, bM, a6 int32
	var a7, z, Z, aa, a8, a9, bN, ab, ac, ba, ad, ae, af, bb, bO, bP int32
	var h, bc, bQ, bR, ag, ah, bS, bd, A, be, bT, bf, bU, bV int32
	c = *(*int32)(unsafe.Add(a, _consts[230]))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg != 0 {
		goto h
	}
	ai = l0 & 2097151
	if ai == 0 {
		goto i
	}
	d = l0 & -2097152
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == bo {
		goto j
	}
c:
	m.StepsLeft = b - 1
	Fn4824(m, 8503311)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj == 0 {
		m.StepsLeft = b
		return bi
	}
a:
	m.StepsLeft = b
	return 0
i:
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bm = Fn4842(m, c, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b
	return bm
k:
	m.StepsLeft = b - 1
	bk = Fn4836(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b
	return bk
e:
	if uint32(f) < uint32(l2) {
		goto l
	}
	ah = l2
m:
	if ah != 0 {
		goto n
	}
o:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS - g
	bd = ar + q<<2
	A = *(*int32)(unsafe.Add(a, uint32(bd)))
	if A != l0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4824(m, 8571782)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return 0
b:
	if uint32(h) < uint32(l2) {
		goto q
	}
	bc = l2
r:
	m.StepsLeft = b - 1
	bQ = Fn4843(m, c, l0, f, bc)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b
	return bQ
s:
	m.StepsLeft = b - 1
	Fn4824(m, 8571782)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = 8
	if uint32(l1) <= uint32(aj) {
		goto t
	}
	f = l1
u:
	o = int32(uint32(ai) >> 12)
	ak = d | o<<2
	p = *(*int32)(unsafe.Add(a, uint32(ak)+432))
	if p < 0 {
		goto v
	}
	if l0&4095|base.B2i32(uint32(p) <= 1073741823) != 0 {
		goto c
	}
	e = p << 12 & 4190208
	if 2089983 < uint32(l1-3073) {
		h = e
		goto b
	}
	aM = f + 4095
	v = aM & 4190208
	if v == e {
		goto d
	}
	aN = ak + 432
	k = int32(uint32(aM) >> 12)
	if uint32(v) < uint32(e) {
		goto w
	}
	S = o + k
	if 512 < uint32(S) {
		h = e
		goto b
	}
	j = d + 368
	aX = int32(uint32(e) >> 12)
	i = aX + o
	n = int32(uint32(i) >> 5)
	T = k - aX
	if T == 1 {
		goto x
	}
	aY = i & 31
	U = S - 1
	V = int32(uint32(U) >> 5)
	if V != n {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	X = -1
	a3 = bK & (X << (uint(aY) % 32) & int32(uint32(X)>>(uint(U^X)%32)))
z:
	if a3 != 0 {
		h = e
		goto b
	}
A:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = bL + (v - e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(Y) < uint32(a4) {
		goto B
	}
	a5 = Y
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bM - T
	if T == 1 {
		goto D
	}
	a6 = i & 31
	a7 = 5
	z = int32(uint32(i) >> (uint(a7) % 32))
	Z = S - 1
	aa = int32(uint32(Z) >> (uint(a7) % 32))
	if z != aa {
		goto E
	}
	ad = -1
	ae = z
	af = ad << (uint(a6) % 32) & int32(uint32(ad)>>(uint(Z^ad)%32))
g:
	bb = j + ae<<2
	bO = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bO | af
	*(*int32)(unsafe.Add(a, uint32(aN))) = k | 1073741824
d:
	m.StepsLeft = b
	return l0
t:
	f = aj
	goto u
v:
	q = p & 31
	al = q << 2
	g = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[231])))
	if uint32(f) <= uint32(g) {
		goto F
	}
	if 3072 < uint32(l1) {
		h = g
		goto b
	}
	F = f - 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 64 {
		goto G
	}
	ax = base.I32_clz(F)
	G = int32(uint32(F)>>(uint(29-ax)%32)) - ax<<2 + 104
H:
	ay = G << 2
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[231])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = az + bu
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	if uint32(H) < uint32(s) {
		goto I
	}
	aA = H
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	aB = c + 20
	aC = ay + aB
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	if t != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	aG = Fn4837(m, c, G)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aG == 0 {
		goto f
	}
	J = aG
L:
	if uint32(g) < uint32(l2) {
		goto M
	}
	K = l2
N:
	if K != 0 {
		goto O
	}
P:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = by - g
	aH = aB + q<<2
	u = *(*int32)(unsafe.Add(a, uint32(aH)))
	if l0 == u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	aI = l0 + g - 4
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = 16711935
	*(*int32)(unsafe.Add(a, uint32(aI))) = bz ^ (aI ^ (base.I32_rotr(u, int32(24))&aJ | base.I32_rotr(u&aJ, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(aH))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aK) < uint32(s) {
		goto Q
	}
	aL = aK
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	m.StepsLeft = b
	return J
F:
	if q == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[232])))
	if uint32(bp) < uint32(f) {
		goto d
	}
	B = f - 1
	if uint32(l1) <= 64 {
		goto S
	}
	am = base.I32_clz(B)
	C = int32(uint32(B)>>(uint(29-am)%32)) - am<<2 + 104
T:
	an = C << 2
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[231])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = ao + bq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(D) < uint32(ap) {
		goto U
	}
	aq = D
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	ar = c + 20
	as = an + ar
	r = *(*int32)(unsafe.Add(a, uint32(as)))
	if r != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	aw = Fn4837(m, c, C)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aw != 0 {
		ag = aw
		goto e
	}
	goto f
S:
	C = int32(uint32(B) >> 3)
	goto T
U:
	aq = ap
	goto V
W:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(as))) = E
	ag = r
	goto e
X:
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = r + ao - 4
	bs = *(*int32)(unsafe.Add(a, uint32(at)))
	au = br ^ (bs ^ at)
	av = 16711935
	if E != base.I32_rotr(au&av, int32(8))|base.I32_rotr(au, int32(24))&av {
		goto c
	}
	goto Y
G:
	G = int32(uint32(F) >> 3)
	goto H
I:
	aA = s
	goto J
K:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(aC))) = I
	J = t
	goto L
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = t + az - 4
	bw = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bv ^ (bw ^ aD)
	aF = 16711935
	if I != base.I32_rotr(aE&aF, int32(8))|base.I32_rotr(aE, int32(24))&aF {
		goto c
	}
	goto aa
M:
	K = g
	goto N
O:
	base.MemoryCopy(m, J, l0, K)
	goto P
Q:
	aL = s
	goto R
w:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = e - v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA - L
	*(*int32)(unsafe.Add(a, uint32(aN))) = k | 1073741824
	aO = int32(uint32(L) >> 12)
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aO + bB
	l = o + k
	w = d + 368
	if L == 4096 {
		goto ab
	}
	aQ = l & 31
	aR = 5
	x = int32(uint32(l) >> (uint(aR) % 32))
	N = l + aO - 1
	O = int32(uint32(N) >> (uint(aR) % 32))
	if x != O {
		goto ac
	}
	aW = w + x<<2
	bF = *(*int32)(unsafe.Add(a, uint32(aW)))
	y = -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = bF & (y<<(uint(aQ)%32)&int32(uint32(y)>>(uint(N^y)%32)) ^ y)
	m.StepsLeft = b
	return l0
ab:
	aP = w + int32(uint32(l)>>3)&262140
	bC = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bC & base.I32_rotl(int32(-2), l)
	m.StepsLeft = b
	return l0
ac:
	aS = x << 2
	aT = w + aS
	bD = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = bD & int32(int64(aU<<(uint(aQ)%32))^int64(aU))
	P = aS + d + 372
	Q = x - O + 1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		aV = w + O<<2
		bE = *(*int32)(unsafe.Add(a, uint32(aV)))
		R = -1
		*(*int32)(unsafe.Add(a, uint32(aV))) = bE & (int32(uint32(R)>>(uint(N^R)%32)) ^ R)
		m.StepsLeft = b
		return l0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	P = P + 4
	Q = Q + 1
	goto ad
x:
	bG = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	if int32(uint32(bG)>>(uint(i)%32))&1 == 0 {
		goto A
	}
	h = e
	goto b
y:
	aZ = n << 2
	bH = *(*int32)(unsafe.Add(a, uint32(j+aZ)))
	if int32(uint32(bH)>>(uint(aY)%32)) != 0 {
		h = e
		goto b
	}
	W = d + aZ + 372
	a0 = n - V
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = a0 + 1
	if a1 == 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(j+V<<2)))
		a2 = -1
		a3 = bJ & int32(uint32(a2)>>(uint(U^a2)%32))
		goto z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	if bI == 0 {
		W = W + 4
		a0 = a1
		goto ae
	}
	h = e
	goto b
B:
	a5 = a4
	goto C
D:
	ae = int32(uint32(i) >> 5)
	af = int32(1) << (uint(i) % 32)
	goto g
E:
	a8 = z << 2
	a9 = j + a8
	bN = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = int32(int64(bN) | int64(int32(-1)<<(uint(a6)%32)))
	ab = d + a8 + 372
	ac = z - aa + 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		ba = -1
		ae = aa
		af = int32(uint32(ba) >> (uint(Z^ba) % 32))
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = -1
	ab = ab + 4
	ac = ac + 1
	goto af
q:
	bc = h
	goto r
l:
	ah = f
	goto m
n:
	base.MemoryCopy(m, ag, l0, ah)
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	be = l0 + g - 4
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = 16711935
	*(*int32)(unsafe.Add(a, uint32(be))) = bT ^ (be ^ (base.I32_rotr(A, int32(24))&bf | base.I32_rotr(A&bf, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(bd))) = l0
	m.StepsLeft = b
	return ag
}
func Fn4929(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.StepsLeft
	a := m.M
	var p, q, E, aq, ar, F, G, H, I, J, K, L, N, O, b, P int32
	var Q, f, as, at, r, au, av, R, aw, ax, w, S, ay, T, az, U int32
	var V, aA, j, k, W, g, aB, aC, s, aD, aE, X, aF, aG, x, Y int32
	var aH, Z, aI, aa, ab, aJ, l, c, ac, h, aK, aL, t, aM, aN, ad int32
	var aO, aP, y, ae, aQ, af, aR, ag, d, aS, aT, e, z, aU, ah, aV int32
	var aW, aX, aY, aZ, a0, a1, A, a2, a3, a4, a5, ai, B, aj, a6, a7 int32
	var a8, ak, a9, al, am, u, C, ba, D, bb, an, bc, ao, n, o, ap int32
	var bd, be, v int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = p & 1
	if 255 < uint32(l0) {
		goto h
	}
	E = p & 2
	if p&4 == 0 {
		goto m
	}
	if E == 0 {
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l0)>>3))+1)))
	if int32(uint32(ar)>>(uint(l0&7)%32))&1 == 0 {
		goto h
	}
	m.StepsLeft = i
	return base.B2i32(q == 0)
g:
	m.StepsLeft = i
	return v
h:
	F = base.B2i32(uint32(l0-8298) < 4294967292)
	G = 10
	H = 6
	I = base.I32_div_s(l0, int32(128))
	J = 1
	if p&2 != 0 {
		goto n
	}
	K = J
o:
	L = l0 - 9
	N = l0 - 8232
	O = base.B2i32(l0 == 6158)
	b = l1 + K
i:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch P {
	case 0:
		v = q
		goto g
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	d = base.B2i32(P == 3)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(J)%32))+uint32(_consts[233]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32((l0-I<<7)<<1+10265632+aS<<8))))
	e = aT * 12
	z = 0
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aU {
	case 0:
		goto c
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7, 8:
		goto x
	case 9:
		goto y
	default:
		v = z
		goto g
	case 11:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	case 16:
		goto E
	case 17:
		goto F
	}
m:
	if E == 0 {
		v = q
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l0)>>3))+1)))
	m.StepsLeft = i
	return int32(uint32(aq)>>(uint(l0&7)%32)) & 1
n:
	K = 33
	goto o
b:
	b = b + 3
	goto i
a:
	v = base.B2i32(q == 0)
	goto g
c:
	if d == 0 {
		goto b
	}
	goto a
k:
	if int32(1)<<(uint(N)%32)&131 != 0 {
		goto G
	}
	ap = 0
H:
	if base.B2i32(l0 == 133)|base.B2i32(l0 == 160)|ap|(O|base.B2i32(l0 == 5760)|(base.B2i32(l0 == 12288)|base.B2i32(base.B2i32(l0 != 8287) == 0))) != 0 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
	be = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[235])))
	if d^base.B2i32(be != 6) == 0 {
		goto b
	}
	goto a
I:
	if int32(1)<<(uint(L)%32)&8388639 != 0 {
		goto c
	}
	goto k
d:
	if base.B2i32(uint32(l0) < uint32(l))|base.B2i32(uint32(o) < uint32(l0)) != 0 {
		b = n
		goto i
	}
	goto a
J:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	ao = 6
	n = c + ao
	o = bc&63 | (h<<30&1073741824 | t<<24 | ag<<18 | af<<12 | ae<<(uint(ao)%32))
	goto d
q:
	W = b + 2
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(g) < 192 {
		l = g
		c = W
		goto e
	}
	if g&32 == 0 {
		goto K
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	s = aC & 63
	if g&16 == 0 {
		goto L
	}
	if g&8 == 0 {
		goto M
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	x = 63
	Y = aG & x
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Z = aH & x
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aa = aI & x
	if g&4 == 0 {
		goto N
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	l = aJ&63 | (g<<30&1073741824 | s<<24 | aa<<18 | Z<<12 | Y<<6)
	c = b + 7
e:
	ac = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(h) < 192 {
		n = ac
		o = h
		goto d
	}
	if h&32 == 0 {
		goto O
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	t = aL & 63
	if h&16 == 0 {
		goto P
	}
	if h&8 == 0 {
		goto Q
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	y = 63
	ae = aP & y
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	af = aQ & y
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ag = aR & y
	if h&4 != 0 {
		goto J
	}
	n = c + 5
	o = h<<24&50331648 | t<<18 | ag<<12 | af<<6 | ae
	goto d
p:
	Q = b + 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(f) < 192 {
		j = f
		k = Q
		goto f
	}
	if f&32 == 0 {
		goto R
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	r = at & 63
	if f&16 == 0 {
		goto S
	}
	if f&8 == 0 {
		goto T
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	w = 63
	S = ax & w
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	T = ay & w
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	U = az & w
	if f&4 == 0 {
		goto U
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	j = aA&63 | (f<<30&1073741824 | r<<24 | U<<18 | T<<12 | S<<6)
	k = b + 7
f:
	if l0 != j {
		b = k
		goto i
	}
	goto a
R:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	j = f<<6&1984 | as&63
	k = b + 3
	goto f
S:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	j = au&63 | (f<<12&61440 | r<<6)
	k = b + 4
	goto f
T:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	R = 63
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	j = av&R | (f<<18&1835008 | r<<12 | aw&R<<6)
	k = b + 5
	goto f
U:
	V = 6
	j = f<<24&50331648 | r<<18 | U<<12 | T<<(uint(V)%32) | S
	k = b + V
	goto f
K:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	l = g<<6&1984 | aB&63
	c = b + 3
	goto e
L:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	l = aD&63 | (g<<12&61440 | s<<6)
	c = b + 4
	goto e
M:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	X = 63
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	l = aE&X | (g<<18&1835008 | s<<12 | aF&X<<6)
	c = b + 5
	goto e
N:
	ab = 6
	l = g<<24&50331648 | s<<18 | aa<<12 | Z<<(uint(ab)%32) | Y
	c = b + ab
	goto e
O:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	n = c + 2
	o = h<<6&1984 | aK&63
	goto d
P:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	n = c + 3
	o = aM&63 | (h<<12&61440 | t<<6)
	goto d
Q:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ad = 63
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	n = c + 4
	o = aN&ad | (h<<18&1835008 | t<<12 | aO&ad<<6)
	goto d
V:
	if d^base.B2i32(ah != 8) != 0 {
		goto a
	}
	goto b
F:
	if base.B2i32(uint32(l0-48) < uint32(G))|base.B2i32(uint32(l0&-33-65) < uint32(H))|base.B2i32(uint32(l0-65296) < uint32(G))|base.B2i32(uint32(l0-65313) < uint32(H)) != 0 {
		goto c
	}
	if d^base.B2i32(uint32(l0-65351) < 4294967290) == 0 {
		goto b
	}
	goto a
E:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
	an = *(*int32)(unsafe.Add(a, uint32(bb<<2)+uint32(_consts[235])))
	if base.B2i32(an != 4)&(base.B2i32(127 < uint32(l0))|base.B2i32(an != 5))^d == 0 {
		goto b
	}
	goto a
D:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
	if 253 < uint32((C-29)&255) {
		D = 0
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[235])))
	if ba != 0 {
		D = 1
		goto l
	}
	D = base.B2i32(C == 1) & (F & base.B2i32(l0 != 1564))
l:
	if D != d {
		goto b
	}
	goto a
C:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[235])))
	if am == 6 {
		u = z
		goto j
	}
	if am == 0 {
		goto W
	}
	u = 1
j:
	if u != d {
		goto b
	}
	goto a
B:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[236]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8&4095<<2+10229712+int32(uint32(ak)>>3)&28)))
	if (d^int32(uint32(a9)>>(uint(ak)%32)))&1 != 0 {
		goto b
	}
	goto a
A:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[237]))))
	if d^base.B2i32(a6 != int32(uint32(a7)>>11)) == 0 {
		goto b
	}
	goto a
z:
	if base.B2i32(159 < uint32(l0)) == 0 {
		goto X
	}
	if d^base.B2i32(l0&-2048 == 55296) == 0 {
		goto b
	}
	goto a
y:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
	aj = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[235])))
	if base.B2i32(aj == 1)|base.B2i32(B == 12)|base.B2i32(aj == 3) != 0 {
		goto c
	}
	if d^base.B2i32(B != 16) == 0 {
		goto b
	}
	goto a
x:
	if uint32(l0+-8192) < 11 {
		goto c
	}
	if base.B2i32(23 < uint32(L)) == 0 {
		goto I
	}
	goto k
w:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
	ai = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[235])))
	if ai == 1 {
		goto c
	}
	if d^base.B2i32(ai != 3) == 0 {
		goto b
	}
	goto a
v:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[238]))))
	if A == a2 {
		goto c
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[237]))))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3&1023<<2+10228944+int32(uint32(A)>>3)&28)))
	if (d^int32(uint32(a4)>>(uint(A)%32)))&1 != 0 {
		goto b
	}
	goto a
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[238]))))
	if d^base.B2i32(a0 != a1) == 0 {
		goto b
	}
	goto a
t:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
	if d^base.B2i32(aY != aZ) == 0 {
		goto b
	}
	goto a
s:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
	aW = *(*int32)(unsafe.Add(a, uint32(aV<<2)+uint32(_consts[235])))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if d^base.B2i32(aW != aX) == 0 {
		goto b
	}
	goto a
r:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
	switch ah - 5 {
	case 0, 4:
		goto c
	default:
		goto V
	}
X:
	if base.B2i32(l0 == 36)|base.B2i32(l0 == 64) != 0 {
		goto c
	}
	if d^base.B2i32(l0 != 96) == 0 {
		goto b
	}
	goto a
W:
	if O|(base.B2i32(l0 == 1564)|base.B2i32(al != 1)) != 0 {
		u = z
		goto j
	}
	u = F
	goto j
G:
	ap = base.B2i32(uint32(N) <= 7)
	goto H
}
func Fn5020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, q, e, aX, ac, ad, aY, ae, af, ag, Q, aZ, a0, a1, a2, ah int32
	var a3, l, a4, s, a5, r, a6, a7, a8, a9, H, z, t, A, I, ai int32
	var R, aj, ak, ba, al, J, c, i, am, B, S, T, bb, bc, bd, an int32
	var ao, ap, be, bf, bg, bh, aq, bi, bj, bk, ar, bl, bm, bn, as, bo int32
	var d, bp, at, au, K, j, C, bq, U, br, bs, av, bt, bu, bv, u int32
	var bw, bx, v, by, bz, aw, ax, bA, bB, bC, bD, ay, bE, az, bF, aA int32
	var bG, aB, bH, bI, k, D, L, V, aC, aD, bJ, bK, bL, aE, bM, W int32
	var h, bN, aF, aG, bO, bP, bQ, N, bR, aH, aI, aJ, bS, X, aK, bT int32
	var aL, bU, aM, aN, bV, bW, bX, bY, f, Y, O, Z, bZ, b0, b1, aa int32
	var n, b2, b3, E, b4, b5, w, b6, aO, aP, aQ, aR, b7, b8, F, aS int32
	var b9, o, g, aT, P, x, G, ca, cb, aU, cc, p, cd, ce, ab, aV int32
	var aW int64
	_ = bi
	y = 0
	q = m.G0
	e = q + -64
	m.G0 = e
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ac == y {
		ae = y
		goto h
	}
	m.StepsLeft = b - 1
	ad = Fn4978(m, ac, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ad != 0 {
		ae = ad
		goto h
	}
	aV = 0
u:
	m.G0 = e - -64
	m.StepsLeft = b
	return aV
h:
	af = 0
	*(*int32)(unsafe.Add(a, _consts[239])) = af
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[240])))
	Q = aX + 1
	if ag|base.B2i32(32 < uint32(Q)) == af {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = b - 1
	ah = Fn4966(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if ah != 0 {
		l = ah
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[239])) = 1
	ab = 0
j:
	*(*uint8)(unsafe.Add(a, _consts[240])) = uint8(ag)
	aV = ab
	goto u
a:
	m.StepsLeft = b
	return 0
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = l + 56
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = l1 + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, _consts[242]))
	m.StepsLeft = b - 1
	a8 = Fn4970(m, a5, r, a6, 0, (a4^-1)<<11&1073741824, l, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	H = l4
	z = 0
	t = a8
	A = y
	I = y
	ai = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = A + r
	aj = 0
	if base.B2i32(H == aj)|base.B2i32(t < aj) != 0 {
		goto x
	}
	if t == 0 {
		goto y
	}
	al = t
z:
	J = 1 - H
	c = z
	i = al
	am = A
	B = I
	S = ai
	T = R
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bb) < uint32(bc) {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bd + 1
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	ap = Fn4409(m, i+base.B2i32(ao != 0))
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	m.StepsLeft = b - 1
	bf = Fn4980(m, ap, r, s, ae, Q, i, ao, l6)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == -1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q + -16
	aq = q + -32
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aq
	m.StepsLeft = b - 1
	bi = Fn3105(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, aq)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if ar != 6 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+48))
	d = bl
E:
	if d == 0 {
		o = c
		g = i
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = bp + 24
	au = B - am + an
	aW = base.I64_extend_i32_u(at) + base.I64_extend_i32_u(au)
	if uint64(aW) < 4294967296 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	m.StepsLeft = b - 1
	Fn4367(m, aB, 8569664, e)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aZ = 1
	*(*uint8)(unsafe.Add(a, _consts[240])) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, _consts[243]))
	l = a0
	goto i
c:
	cd = *(*int32)(unsafe.Add(a, _consts[243]))
	if l == cd {
		ab = p
		goto j
	}
	m.StepsLeft = b - 1
	Fn4967(m, l)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ab = p
	goto j
k:
	G = 0
	if x == G {
		p = G
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if ca&64 != 0 {
		p = G
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = cb - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		p = G
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, x)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	p = G
	goto c
b:
	if g != -36 {
		goto G
	}
	P = 5
f:
	*(*int32)(unsafe.Add(a, _consts[239])) = P
	x = o
	goto k
g:
	if f == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = b1 - Y
	n = aa + O
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b2&64 != 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b3 != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	E = Fn4877(m, f, 1, n, 24)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b5 & -513
	F = E
m:
	aS = F + 16
	if aa != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+n))) = uint8(b9)
	p = F
	goto c
x:
	if t == -1 {
		f = z
		Y = A
		O = I
		Z = R
		goto g
	}
	if H != 0 {
		o = z
		g = t
		goto b
	}
	f = z
	Y = A
	O = I
	Z = R
	goto g
y:
	ak = 0
	m.StepsLeft = b - 1
	Fn6180(m, ak, 8, 8423223, ak)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	al = Q
	goto z
n:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	bW = *(*int32)(unsafe.Add(a, _consts[242]))
	m.StepsLeft = b - 1
	bX = Fn4970(m, bV, r, aM, aN, 1073741824, l, bW)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	H = 0 - J
	z = k
	t = bX
	A = h
	I = W
	ai = D
	goto w
K:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = bU
	aN = h
	goto n
L:
	if base.B2i32(N != -1)&base.B2i32(aF != 1) != 0 {
		o = k
		g = N
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(aJ) <= uint32(h) {
		f = k
		Y = h
		O = W
		Z = aG
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if bS&8 != 0 {
		goto M
	}
	aL = 1
N:
	aM = aJ
	aN = aL + h
	goto n
B:
	*(*int32)(unsafe.Add(a, _consts[239])) = 1
	x = c
	goto k
C:
	m.StepsLeft = b - 1
	Fn4547(m, q+-32)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	o = c
	g = i
	goto b
o:
	m.StepsLeft = b - 1
	Fn4547(m, q+-16)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = as
	goto E
O:
	m.StepsLeft = b - 1
	bm = Fn4567(m, q+-16)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	as = bm
	goto o
D:
	if ar != 0 {
		goto O
	}
	as = 0
	goto o
d:
	L = r + an - T
	if 0 < L {
		goto P
	}
	V = B
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC != 0 {
		goto R
	}
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bK&64 != 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = bL - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
p:
	W = bJ + V
	h = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if h != bN {
		goto K
	}
	aF = J + 1
	aG = h + r
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bQ = *(*int32)(unsafe.Add(a, _consts[242]))
	m.StepsLeft = b - 1
	N = Fn4970(m, bO, r, bP, h, -1073741816, l, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aH = 0
	if J != 0 {
		goto T
	}
	aI = aH
U:
	if aI != 0 {
		J = aF
		c = k
		i = N
		am = h
		B = W
		S = D
		T = aG
		goto A
	}
	goto L
q:
	k = v
	D = j
	goto d
e:
	o = 0
	g = i
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 24
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 2
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8569664, q+-48)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	K = base.I32_wrap_i64(aW) - 24
	if uint32(K) < uint32(S) {
		k = c
		D = S
		goto d
	}
	if 2147483636 <= uint32(K) {
		goto V
	}
	j = K << 1
	if c == 0 {
		goto W
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bu&64 != 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv != 1 {
		goto r
	}
	m.StepsLeft = b - 1
	u = Fn4889(m, c, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	bx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bx & -513
	k = u
	D = j
	goto d
W:
	m.StepsLeft = b - 1
	C = Fn4884(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if C != 0 {
		goto X
	}
	U = 0
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if br&64 != 0 {
		o = U
		g = i
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	av = bs - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		o = U
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	o = U
	g = i
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	k = C
	D = j
	goto d
s:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bC&64 != 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = bD - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
t:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az&64 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bF - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto e
	}
	if az&128 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto e
r:
	m.StepsLeft = b - 1
	v = Fn4884(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if v == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = bz + 1
	if aw != 0 {
		goto Z
	}
aa:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bA&64 != 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bB - 1
	goto q
Z:
	ax = 16
	base.MemoryCopy(m, v+ax, c+ax, aw)
	goto aa
Y:
	m.StepsLeft = b - 1
	Fn6429(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
P:
	if L != 0 {
		goto ab
	}
ac:
	V = L + B
	goto Q
ab:
	base.MemoryCopy(m, k+B+16, T, L)
	goto ac
R:
	aD = 16
	base.MemoryCopy(m, k+V+aD, d+aD, aC)
	goto S
T:
	aI = base.B2i32(aH <= N)
	goto U
M:
	X = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = X + 1
	bT = int32(*(*int8)(unsafe.Add(a, uint32(X+(h+(l1+17))))))
	if bT < -64 {
		X = aK
		goto ad
	}
	aL = aK
	goto N
H:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bZ&64 != 0 {
		p = l1
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b0 + 1
	p = l1
	goto c
l:
	m.StepsLeft = b - 1
	w = Fn4873(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(n) < uint32(aO) {
		goto ae
	}
	aP = aO
af:
	aQ = aP + 1
	if aQ != 0 {
		goto ag
	}
ah:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b7&64 != 0 {
		F = w
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 - 1
	F = w
	goto m
ae:
	aP = n
	goto af
ag:
	aR = 16
	base.MemoryCopy(m, w+aR, f+aR, aQ)
	goto ah
I:
	base.MemoryCopy(m, aS+O, Z, aa)
	goto J
ai:
	if uint32(g+23) < 21 {
		goto aj
	}
	aT = 1
ak:
	P = aT
	goto f
G:
	if g == -47 {
		P = 2
		goto f
	}
	if g != -53 {
		goto ai
	}
	P = 3
	goto f
aj:
	aT = 4
	goto ak
}
func Fn5471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bz = Fn692(m, aC, c+32, c+12, c+4)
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
	Fn693(m, c+12)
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
	bD = Fn681(m, O, c+8, aG)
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
	Fn657(m, Q, P, R, T, S)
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
	al = *(*int32)(unsafe.Add(a, _consts[226]))
	if al != 0 {
		goto z
	}
A:
	am = 0
	m.StepsLeft = b - 1
	Fn4371(m, am, 8410204, am)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
z:
	bh = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bi = *(*int32)(unsafe.Add(a, _consts[244]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[223]))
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
	Fn4371(m, aQ, 8529211, h+16)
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
	bP = *(*int32)(unsafe.Add(a, _consts[244]))
	aK = 0
	m.StepsLeft = b - 1
	bQ = Fn515(m, bP, aK, 8389058, aK)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
m:
	bM = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	Fn667(m, bM, aJ, 8423508, 0)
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
	Fn657(m, z, y, v, x, w)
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
	bq = Fn692(m, av, c+32, c+12, c+4)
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
	Fn693(m, c+12)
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
	bv = Fn681(m, L, c+8, az)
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
	Fn656(m, 2, 3)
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
	bI = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	Fn667(m, bI, 2, 8533848, 0)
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
	Fn656(m, aA, 2)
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
	bT = Fn749(m, c+40, A, A, A, c+12, A)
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
	Fn4371(m, aO, 8465419, h)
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
	cH = Fn699(m, e)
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
	g = Fn4853(m)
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
	if base.I32_wrap_i64(be) == 11300064 {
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
	Fn4278(m, j, g)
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
	E = Fn4263(m, e)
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
	Fn4371(m, W, 8452785, W)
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
	cb = 11299708
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[245])))
	if cc&4 != 0 {
		goto as
	}
	aV = *(*int32)(unsafe.Add(a, _consts[246]))
	cg = *(*int32)(unsafe.Add(a, _consts[247]))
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
	b8 = Fn4273(m, k)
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
	Fn4275(m, d)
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
	if ck == 2718 {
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
	cr = *(*int32)(unsafe.Add(a, _consts[226]))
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
	cd = *(*int32)(unsafe.Add(a, _consts[248]))
	if uint32(cd) <= uint32(C) {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, _consts[246]))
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
	Fn4371(m, Y, 8500931, Y)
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
	Fn4470(m, a3, 2721)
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
	a2 = Fn4433(m, a1)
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
	Fn4259(m, d, p)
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
	cF = Fn703(m, h+32, e)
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
	bc = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.MemoryCopy(m, bc, int32(11300064), int32(156))
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	*(*int32)(unsafe.Add(a, _consts[249])) = 0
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
	Fn693(m, B)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cR, l, cS, n, cT, aN, o, cU, z, e, aO, aP, aQ, aR, A int32
	var aS, aT, aU, B, aV, aW, cV, h, i, C, aX, D, cW, E, cX, cY int32
	var aY, cZ, aZ, a0, a1, c0, F, a2, G, c1, H, c2, c3, a3, c4, a4 int32
	var a5, a6, a7, c5, c6, I, c7, J, c8, K, c9, da, db, L, a8, dc int32
	var dd, N, a9, O, de, P, df, dg, ba, dh, bb, bc, bd, be, di, dj int32
	var bf, Q, bg, R, dk, S, dl, dm, bh, dn, bi, bj, bk, do, dp, T int32
	var bl, U, dq, V, dr, ds, bm, dt, bn, bo, bp, bq, du, W, br, X int32
	var dv, Y, dw, dx, bs, dy, bt, bu, bv, dz, dA, Z, bw, aa, dB, ab int32
	var dC, dD, bx, dE, by, bz, bA, bB, dF, dG, ac, bC, ad, dH, ae, dI int32
	var dJ, bD, dK, bE, bF, bG, dL, dM, bH, bI, dN, bJ, p, dO, dP, dQ int32
	var dR, c, dS, q, dT, r, dU, bK, s, dV, af, f, bL, bM, bN, bO int32
	var ag, bP, bQ, bR, ah, bS, bT, dW, j, k, ai, bU, aj, dX, ak, dY int32
	var dZ, bV, d0, bW, bX, bY, d1, al, d2, am, d3, an, d4, d5, d6, bZ int32
	var ao, d7, d8, t, ap, b0, aq, d9, ar, ea, eb, b1, ec, b2, b3, b4 int32
	var b5, ed, as, b6, at, ee, au, ef, eg, b7, eh, b8, b9, ca, cb, ei int32
	var ej, ek, el, em, cc, u, av, cd, aw, en, ax, eo, ep, ce, eq, cf int32
	var cg, ch, ci, er, cj, v, ay, ck, az, es, aA, et, eu, cl, ev, cm int32
	var cn, co, cp, ew, ex, ey, ez, cq, w, aB, cr, aC, eA, aD, eB, eC int32
	var cs, eD, ct, cu, cv, cw, eE, eF, cx, x, aE, cy, aF, eG, aG, eH int32
	var eI, cz, eJ, cA, cB, cC, cD, eK, g, eL, y, aH, cE, aI, eM, aJ int32
	var eN, eO, cF, eP, cG, cH, cI, cJ, eQ, eR, eS, cK, eT, aK, cL, aL int32
	var eU, aM, eV, eW, cM, eX, cN, cO, cP, cQ, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5 int64
	var e6 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cX, c2, c9, df, dl, dr, dw, dC, dI, dY, d4, ea, ef, eo, et, eB
	_, _, _ = eH, eN, eV
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3&3 == 0 {
		e = l3
		goto c
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if cR == 0 {
		goto l
	}
	l = l3 + 1
	if l&3 == 0 {
		e = l
		goto c
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cS == 0 {
		h = l
		goto d
	}
	n = l3 + 2
	if n&3 == 0 {
		e = n
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cT == 0 {
		h = n
		goto d
	}
	aN = 3
	o = l3 + aN
	if o&aN == 0 {
		e = o
		goto c
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if cU == 0 {
		h = o
		goto d
	}
	z = l3 + 4
	if z&3 != 0 {
		h = z
		goto d
	}
	e = z
c:
	aO = e - 5
	aP = e - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 4
	aR = aO + aQ
	A = aP + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = A
		goto m
	}
	aU = aR
	B = A
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 1
	aW = aU + aV
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cV != 0 {
		aU = aW
		B = B + aV
		goto n
	}
	h = aW
d:
	i = h - l3
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto p
	}
	E = i
q:
	m.StepsLeft = b - 1
	cX = Fn4905(m, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = aY
	a0 = E
	a1 = cZ
r:
	if i != 0 {
		goto s
	}
t:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = a0
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 0 {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = a2 + 11
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(c1) {
		a4 = F
		a5 = a2
		a6 = G
		goto v
	}
	H = G
w:
	m.StepsLeft = b - 1
	c2 = Fn4905(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = a3
	a5 = c4
	a6 = H
v:
	a7 = a4 + a5
	c5 = *(*int32)(unsafe.Add(a, _consts[250]))
	*(*int32)(unsafe.Add(a, uint32(a7)+23)) = c5
	e1 = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = e1
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = a6
	if d&7 != 0 {
		goto x
	}
y:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bH == 10 {
		goto z
	}
	bJ = l2
	p = bH
A:
	if p == 0 {
		goto B
	}
	if p == 8 {
		goto C
	}
	m.StepsLeft = b - 1
	dR = Fn652(m, p)
	a = m.M
	b = m.StepsLeft
	c = dR
g:
	if c&3 == 0 {
		f = c
		goto e
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dS == 0 {
		goto D
	}
	q = c + 1
	if q&3 == 0 {
		f = q
		goto e
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if dT == 0 {
		j = q
		goto f
	}
	r = c + 2
	if r&3 == 0 {
		f = r
		goto e
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if dU == 0 {
		j = r
		goto f
	}
	bK = 3
	s = c + bK
	if s&bK == 0 {
		f = s
		goto e
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if dV == 0 {
		j = s
		goto f
	}
	af = c + 4
	if af&3 != 0 {
		j = af
		goto f
	}
	f = af
e:
	bL = f - 5
	bM = f - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 4
	bO = bL + bN
	ag = bM + bN
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	bQ = -2139062144
	if (16843008-bP|bP)&bQ == bQ {
		bL = bO
		bM = ag
		goto E
	}
	bR = bO
	ah = ag
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = 1
	bT = bR + bS
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if dW != 0 {
		bR = bT
		ah = ah + bS
		goto F
	}
	j = bT
f:
	k = j - c
G:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != 0 {
		goto H
	}
	ak = k
I:
	m.StepsLeft = b - 1
	dY = Fn4905(m, l0, ak, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = ak
	bX = d0
	bY = bV
J:
	if k != 0 {
		goto K
	}
L:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d1)+12)) = bW
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al == 0 {
		goto M
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = d2 + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(d3) {
		bZ = al
		ao = am
		goto N
	}
	an = am
O:
	m.StepsLeft = b - 1
	d4 = Fn4905(m, l0, an, 0)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = d6
	ao = an
N:
	d7 = 32
	*(*uint8)(unsafe.Add(a, uint32(bZ+ao+15))) = uint8(d7)
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = ao
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap != 0 {
		goto P
	}
	ar = t
Q:
	m.StepsLeft = b - 1
	ea = Fn4905(m, l0, ar, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ec = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = ar
	b3 = ec
	b4 = b1
R:
	if t != 0 {
		goto S
	}
T:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = b2
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as == 0 {
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = b6 + 5
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(ee) {
		b8 = at
		b9 = as
		ca = b6
		goto V
	}
	au = at
W:
	m.StepsLeft = b - 1
	ef = Fn4905(m, l0, au, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eh = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = au
	b9 = b7
	ca = eh
V:
	cb = b9 + ca
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[252])))
	*(*uint8)(unsafe.Add(a, uint32(cb)+20)) = uint8(ei)
	ej = *(*int32)(unsafe.Add(a, _consts[253]))
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ek)+12)) = b8
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch el - 2 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	}
	m.StepsLeft = b - 1
	g = Fn4570(m, l2)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aH != 0 {
		goto ac
	}
	aJ = y
ad:
	m.StepsLeft = b - 1
	eN = Fn4905(m, l0, aJ, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	eP = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = aJ
	cH = eP
	cI = cF
ae:
	if y != 0 {
		goto af
	}
ag:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = cG
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if eR&64 != 0 {
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	cK = eS - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK == 0 {
		goto ah
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = cL + 3
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aL) < uint32(eU) {
		cN = aK
		cO = cL
		cP = aL
		goto ai
	}
	aM = aL
aj:
	m.StepsLeft = b - 1
	eV = Fn4905(m, l0, aM, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	eX = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cN = cM
	cO = eX
	cP = aM
ai:
	cQ = cN + cO
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[254])))
	*(*uint8)(unsafe.Add(a, uint32(cQ)+18)) = uint8(eY)
	eZ = int32(*(*uint16)(unsafe.Add(a, _consts[255])))
	*(*uint16)(unsafe.Add(a, uint32(cQ)+16)) = uint16(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e0)+12)) = cP
	m.StepsLeft = b
	return
l:
	i = 0
	goto o
p:
	aX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = aX + i
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(cW) {
		aZ = C
		a0 = D
		a1 = aX
		goto r
	}
	E = D
	goto q
a:
	m.StepsLeft = b
	return
s:
	base.MemoryCopy(m, aZ+a1+16, l3, i)
	goto t
u:
	H = 11
	goto w
x:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto ak
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = c7 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(c8) {
		L = J
		a8 = I
		goto al
	}
	K = J
am:
	m.StepsLeft = b - 1
	c9 = Fn4905(m, l0, K, 0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = K
	a8 = db
al:
	dc = 60
	*(*uint8)(unsafe.Add(a, uint32(L+a8+15))) = uint8(dc)
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = L
	if d&1 != 0 {
		goto an
	}
	if d&2 != 0 {
		goto h
	}
	if d&4 != 0 {
		goto i
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 0 {
		goto ao
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = bC + 2
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(dH) {
		bE = ad
		bF = ac
		bG = bC
		goto ap
	}
	ae = ad
aq:
	m.StepsLeft = b - 1
	dI = Fn4905(m, l0, ae, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dK = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = ae
	bF = bD
	bG = dK
ap:
	dL = 8254
	*(*uint16)(unsafe.Add(a, uint32(bF+bG)+16)) = uint16(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = bE
	goto y
ak:
	K = 1
	goto am
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto ar
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = bw + 10
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(dB) {
		by = aa
		bz = Z
		bA = bw
		goto as
	}
	ab = aa
at:
	m.StepsLeft = b - 1
	dC = Fn4905(m, l0, ab, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	dE = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	by = ab
	bz = bx
	bA = dE
as:
	bB = bz + bA
	dF = int32(*(*uint16)(unsafe.Add(a, _consts[256])))
	*(*uint16)(unsafe.Add(a, uint32(bB)+24)) = uint16(dF)
	e5 = *(*int64)(unsafe.Add(a, _consts[257]))
	*(*int64)(unsafe.Add(a, uint32(bB)+16)) = e5
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = by
	goto j
k:
	if d&4 == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = br + 2
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(dv) {
		bt = X
		bu = W
		bv = br
		goto av
	}
	Y = X
aw:
	m.StepsLeft = b - 1
	dw = Fn4905(m, l0, Y, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	dy = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = Y
	bu = bs
	bv = dy
av:
	dz = 8236
	*(*uint16)(unsafe.Add(a, uint32(bu+bv)+16)) = uint16(dz)
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = bt
	goto i
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto ax
	}
	bl = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = bl + 13
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(dq) {
		bn = T
		bo = bl
		bp = U
		goto ay
	}
	V = U
az:
	m.StepsLeft = b - 1
	dr = Fn4905(m, l0, V, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	dt = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = bm
	bo = dt
	bp = V
ay:
	bq = bn + bo
	e3 = *(*int64)(unsafe.Add(a, _consts[258]))
	*(*int64)(unsafe.Add(a, uint32(bq)+21)) = e3
	e4 = *(*int64)(unsafe.Add(a, _consts[259]))
	*(*int64)(unsafe.Add(a, uint32(bq)+16)) = e4
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = bp
	goto k
an:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto aA
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = a9 + 10
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(de) {
		bb = N
		bc = a9
		bd = O
		goto aB
	}
	P = O
aC:
	m.StepsLeft = b - 1
	df = Fn4905(m, l0, P, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	dh = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = ba
	bc = dh
	bd = P
aB:
	be = bb + bc
	di = int32(*(*uint16)(unsafe.Add(a, _consts[260])))
	*(*uint16)(unsafe.Add(a, uint32(be)+24)) = uint16(di)
	e2 = *(*int64)(unsafe.Add(a, _consts[261]))
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = e2
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = bd
	bf = 2
	if d&bf == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		goto aD
	}
	S = bf
aE:
	m.StepsLeft = b - 1
	dl = Fn4905(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	dn = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = S
	bj = dn
	bk = bh
aF:
	do = 8236
	*(*uint16)(unsafe.Add(a, uint32(bj+bk)+16)) = uint16(do)
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dp)+12)) = bi
	goto h
aA:
	P = 10
	goto aC
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = bg + 2
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(dk) {
		bi = R
		bj = bg
		bk = Q
		goto aF
	}
	S = R
	goto aE
ax:
	V = 13
	goto az
au:
	Y = 2
	goto aw
ar:
	ab = 10
	goto at
ao:
	ae = 2
	goto aq
z:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+16)))
	bJ = bI + 8
	p = dN
	goto A
B:
	c = 8463491
	goto g
C:
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	c = dQ + 16
	goto g
D:
	k = 0
	goto G
H:
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = bU + k
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aj) < uint32(dX) {
		bW = aj
		bX = bU
		bY = ai
		goto J
	}
	ak = aj
	goto I
K:
	base.MemoryCopy(m, bX+bY+16, c, k)
	goto L
M:
	an = 1
	goto O
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = b0 + t
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq) < uint32(d9) {
		b2 = aq
		b3 = b0
		b4 = ap
		goto R
	}
	ar = aq
	goto Q
S:
	b5 = 16
	base.MemoryCopy(m, b3+b4+b5, l1+b5, t)
	goto T
U:
	au = 5
	goto W
Y:
	eF = *(*int32)(unsafe.Add(a, _consts[203]))
	cx = *(*int32)(unsafe.Add(a, uint32(eF)+244))
	x = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE != 0 {
		goto aG
	}
	aG = x
aH:
	m.StepsLeft = b - 1
	eH = Fn4905(m, l0, aG, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = cz
	cB = aG
	cC = eJ
aI:
	if x != 0 {
		goto aJ
	}
aK:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = cB
	goto b
X:
	ez = *(*int32)(unsafe.Add(a, _consts[203]))
	cq = *(*int32)(unsafe.Add(a, uint32(ez)+240))
	w = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aB != 0 {
		goto aL
	}
	aD = w
aM:
	m.StepsLeft = b - 1
	eB = Fn4905(m, l0, aD, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	eD = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	ct = cs
	cu = aD
	cv = eD
aN:
	if w != 0 {
		goto aO
	}
aP:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = cu
	goto b
Z:
	e6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ex = *(*int32)(unsafe.Add(a, _consts[262]))
	m.StepsLeft = b - 1
	Fn4907(m, l0, e6, ex, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto b
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay != 0 {
		goto aQ
	}
	aA = v
aR:
	m.StepsLeft = b - 1
	et = Fn4905(m, l0, aA, 0)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	ev = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = cl
	cn = aA
	co = ev
aS:
	if v != 0 {
		goto aT
	}
aU:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = cn
	goto b
ab:
	em = *(*int32)(unsafe.Add(a, _consts[203]))
	cc = *(*int32)(unsafe.Add(a, uint32(em)+208))
	u = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av != 0 {
		goto aV
	}
	ax = u
aW:
	m.StepsLeft = b - 1
	eo = Fn4905(m, l0, ax, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	eq = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = ce
	cg = ax
	ch = eq
aX:
	if u != 0 {
		goto aY
	}
aZ:
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(er)+12)) = cg
	goto b
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = cd + u
	en = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aw) < uint32(en) {
		cf = av
		cg = aw
		ch = cd
		goto aX
	}
	ax = aw
	goto aW
aY:
	ci = 16
	base.MemoryCopy(m, cf+ch+ci, cc+ci, u)
	goto aZ
aQ:
	ck = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = ck + v
	es = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(az) < uint32(es) {
		cm = ay
		cn = az
		co = ck
		goto aS
	}
	aA = az
	goto aR
aT:
	cp = 16
	base.MemoryCopy(m, cm+co+cp, cj+cp, v)
	goto aU
aL:
	cr = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = cr + w
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aC) < uint32(eA) {
		ct = aB
		cu = aC
		cv = cr
		goto aN
	}
	aD = aC
	goto aM
aO:
	cw = 16
	base.MemoryCopy(m, ct+cv+cw, cq+cw, w)
	goto aP
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = cy + x
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(eG) {
		cA = aE
		cB = aF
		cC = cy
		goto aI
	}
	aG = aF
	goto aH
aJ:
	cD = 16
	base.MemoryCopy(m, cA+cC+cD, cx+cD, x)
	goto aK
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = cE + y
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aI) < uint32(eM) {
		cG = aI
		cH = cE
		cI = aH
		goto ae
	}
	aJ = aI
	goto ad
af:
	cJ = 16
	base.MemoryCopy(m, cH+cI+cJ, g+cJ, y)
	goto ag
ah:
	aM = 3
	goto aj
}
func Fn5694(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, aJ, S, aK, aL, T, u, f, n, aM, aN, aO, aP, aQ, aR int32
	var v, aS, aT, aU, aV, w, aW, U, V, aX, g, x, W, X, d, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, Y, a7, a8, a9, ba, bb, Z, bc int32
	var bd, o, be, bf, aa, bg, bh, bi, bj, bk, y, bl, bm, ab, z, bn int32
	var bo, bp, bq, A, br, bs, bt, bu, B, bv, bw, bx, by, ac, bz, bA int32
	var bB, ad, ae, bC, bD, bE, bF, bG, bH, bI, af, bJ, bK, h, bL, bM int32
	var bN, ag, bO, bP, C, bQ, bR, bS, bT, D, bU, ah, ai, aj, bV, bW int32
	var i, bX, bY, ak, bZ, b0, al, b1, b2, p, b3, b4, b5, E, b6, b7 int32
	var b8, b9, F, ca, cb, cc, cd, G, ce, cf, cg, ch, ci, cj, e, j int32
	var ck, am, an, H, I, ao, ap, cl, cm, aq, q, ar, r, as, cn, co int32
	var cp, cq, cr, cs, at, ct, au, av, cu, cv, cw, cx, J, cy, cz, cA int32
	var s, aw, cB, cC, cD, cE, cF, cG, cH, ax, K, L, cI, cJ, cK, cL int32
	var ay, cM, az, aA, cN, cO, aB, aC, cP, aD, cQ, aE, cR, cS, k, cT int32
	var cU, cV, N, cW, cX, cY, cZ, O, c0, c1, P, aF, aG, c2, c3, l int32
	var c4, c5, c6, Q, c7, c8, c9, da, R, db, aH, dc, t, dd, de, df int32
	var dg, dh, di, dj int32
	var dk, dl int64
	_, _, _ = bn, b6, cp
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ == 0 {
		goto w
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, _consts[226]))
	if aL != 0 {
		goto b
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = T + u*40
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	switch aM {
	case 0:
		goto x
	case 1:
		goto g
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		g = n
		x = u
		W = T
		goto h
	default:
		P = n
		aF = u
	}
A:
	if aF <= 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aG == 0 {
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = 0
	m.StepsLeft = b - 1
	Fn3107(m, aG, c2, c3, l, l, l, l, l)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[226]))
	if c5 == 0 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = 0
	if c6&16 == Q {
		R = Q
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	c8 = Fn486(m, c7)
	a = m.M
	b = m.StepsLeft
	if c8 != 0 {
		R = Q
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	da = Fn487(m, c9)
	a = m.M
	b = m.StepsLeft
	R = da ^ 1
j:
	if R == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn492(m)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
i:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH <= 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = dc + aH*40
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if dd != P {
		goto d
	}
	dl = *(*int64)(unsafe.Add(a, uint32(t)+8))
	de = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(c))) = dl
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn93(m, P)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dh - 1
	goto d
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
w:
	S = 0
	m.StepsLeft = b - 1
	Fn4371(m, S, 8509431, S)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
B:
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(di+dj*40)+28)) = 0
	goto b
k:
	goto B
C:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = g
	aF = c1
	goto A
z:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if al != 0 {
		goto D
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = 0
	m.StepsLeft = b - 1
	b6 = Fn108(m, b4, b5, f+36, 8459079, 11, c+16, E, E, E)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
E:
	b8 = *(*int32)(unsafe.Add(a, _consts[226]))
	if b8 != 0 {
		goto F
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ci != 8 {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if e == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, _consts[263]))
	if e == j {
		goto m
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if ck&1 != 0 {
		goto G
	}
	aq = e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(q == j)
	if q == j {
		r = ar
		goto e
	}
	if q != 0 {
		aq = q
		goto H
	}
	r = ar
e:
	as = r
I:
	if as != 0 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[264]))
	m.StepsLeft = b - 1
	cp = Fn494(m, co, 8435613, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ai != 0 {
		goto J
	}
	ak = ah
K:
	if ak != 1 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ+b0*40)+28)) = 3
	goto b
n:
	bp = *(*int32)(unsafe.Add(a, _consts[226]))
	if bp != 0 {
		goto L
	}
M:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if by == 0 {
		goto f
	}
	ac = c + 32
	m.StepsLeft = b - 1
	bz = Fn4584(m, ac)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, ac)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bz == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad != -1 {
		goto N
	}
O:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch bC {
	case 0, 2:
		goto P
	case 1:
		goto Q
	default:
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if af != 0 {
		goto R
	}
S:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(bM+bN*40)+28)) = ag
	bO = *(*int32)(unsafe.Add(a, _consts[226]))
	if bO == ag {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 0
	if bP&16 == C {
		D = C
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	bR = Fn486(m, bQ)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		D = C
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	bT = Fn487(m, bS)
	a = m.M
	b = m.StepsLeft
	D = bT ^ 1
o:
	if D == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn492(m)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
T:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = bj + bk*40
	bl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ab = 32
	z = 0
	m.StepsLeft = b - 1
	bn = Fn108(m, bl, bm, y+ab, 8459095, 11, c+ab, z, z, z)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto n
U:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = bf - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa == 0 {
		goto V
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bh&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, d)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Z == 0 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = 0
	m.StepsLeft = b - 1
	Fn3107(m, Z, bc, bd, c+32, o, o, o, o)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto n
h:
	X = x * 40
	d = *(*int32)(unsafe.Add(a, uint32(W+X)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+64))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a3 != x {
		goto U
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+X)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y == 0 {
		goto W
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a8&-1008 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4530(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
p:
	if g != a5 {
		goto b
	}
	if a1 == -1 {
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+bb*40)+28)) = 1
	goto g
x:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+64))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[226]))
	if aQ != 0 {
		goto X
	}
Y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(U+V*40)))
	g = aX
	x = V
	W = U
	goto h
X:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = 0
	if aR&16 == v {
		w = v
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	aT = Fn486(m, aS)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		w = v
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	aV = Fn487(m, aU)
	a = m.M
	b = m.StepsLeft
	w = aV ^ 1
q:
	if w == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn492(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto Y
W:
	m.StepsLeft = b - 1
	Fn4270(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto p
V:
	m.StepsLeft = b - 1
	Fn4270(m, d)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
L:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
	if bq&16 == A {
		B = A
		goto r
	}
	br = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	bs = Fn486(m, br)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		B = A
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	bu = Fn487(m, bt)
	a = m.M
	b = m.StepsLeft
	B = bu ^ 1
r:
	if B == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn492(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto M
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bv+bw*40)+28)) = 0
	goto b
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bH != 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bI+ae*40)+28)) = 0
	goto c
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ad <= ae {
		goto aa
	}
	goto O
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bF+bG*40)+28)) = 2
	goto c
P:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bD+bE*40)+28)) = 3
	goto c
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = 0
	m.StepsLeft = b - 1
	Fn3107(m, af, bJ, bK, h, h, h, h, h)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto S
J:
	aj = 1
	if uint32(aj) < uint32(ah-aj) {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = 0
	m.StepsLeft = b - 1
	Fn3107(m, ai, bV, bW, i, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = bY
	goto K
D:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = 0
	m.StepsLeft = b - 1
	Fn3107(m, al, b1, b2, c+16, p, p, p, p)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto E
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = 0
	if b9&16 == F {
		G = F
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	cb = Fn486(m, ca)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		G = F
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	cd = Fn487(m, cc)
	a = m.M
	b = m.StepsLeft
	G = cd ^ 1
s:
	if G == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn492(m)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cg+ch*40)+28)) = 0
	goto c
m:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = 2
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ct == at {
		goto ab
	}
	au = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(cr+cs*40)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av + 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cv = Fn4874(m, cu, av*40+80)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cv
	cx = *(*int32)(unsafe.Add(a, uint32(e)+256))
	m.StepsLeft = b - 1
	J = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, e, c+16, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 40
	aw = cz + cA*s
	cB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = cB
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = dk
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cC+cD*s))) = J
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cE+cF*s)+24)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cG+cH*s)+28)) = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K <= 0 {
		goto t
	}
	L = ax + K*40
	cI = *(*int32)(unsafe.Add(a, uint32(L-16)))
	if cI != 0 {
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(L-8)))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = cK + cL*40
	cM = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	aB = ay
	aC = cM
ad:
	*(*int32)(unsafe.Add(a, uint32(aB)+36)) = aC
	cP = *(*int32)(unsafe.Add(a, uint32(J)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	if aD != 0 {
		goto ae
	}
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aE == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = 0
	m.StepsLeft = b - 1
	Fn3107(m, aE, cR, cS, k, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[226]))
	if cU == 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = 0
	if cV&16 == N {
		O = N
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	cX = Fn486(m, cW)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		O = N
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	cZ = Fn487(m, cY)
	a = m.M
	b = m.StepsLeft
	O = cZ ^ 1
v:
	if O == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn492(m)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if am == 0 {
		goto af
	}
	an = am + 1
	H = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = an - 1
	ao = 0
	ap = base.B2i32(I != ao)
	if I == ao {
		r = ap
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+288))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+H)))
	if cm != j {
		an = I
		H = H + 4
		goto ag
	}
	r = ap
	goto e
af:
	as = 0
	goto I
ab:
	au = at
	goto ac
t:
	az = 40
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(ax+K*az)+32)) = aA
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = cN + cO*az
	aC = aA
	goto ad
ae:
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn6299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[265])) = 5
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
func Fn6306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bp, di, g, bq, C, j, ap, br, bs, I, dj, W, aq, ar, bt, J int32
	var dk, dl, dm, dn, as, t, bu, at, bv, K, do, bw, bx, h, dp, e int32
	var d, i, by, bz, bA, bB, bC, bD, bE, au, bF, bG, X, dq, dr, av int32
	var ds, aw, ax, dt, du, bH, bI, dv, dw, dx, ay, az, bJ, dy, dz, u int32
	var bK, aA, bL, bM, Y, dA, dB, aB, dC, aC, aD, dD, dE, bN, bO, dF int32
	var dG, dH, aE, aF, bP, dI, dJ, v, bQ, bR, aG, dK, dL, dM, bS, aH int32
	var dN, Z, aa, aI, bT, ab, bU, aJ, D, aK, aL, bV, bW, bX, aM, bY int32
	var n, dO, bZ, L, N, aN, aO, b0, b1, b2, aP, b3, b4, aQ, aR, aS int32
	var aT, dP, b5, b6, dQ, b7, b8, dR, dS, b9, dT, dU, dV, aU, dW, dX int32
	var aV, ca, cb, ac, dY, dZ, aW, d0, aX, aY, d1, d2, cc, cd, d3, d4 int32
	var d5, aZ, a0, ce, d6, d7, w, cf, d8, d9, ea, cg, ch, ci, cj, eb int32
	var ec, ed, ee, ef, k, q, x, a1, eg, eh, ei, ej, ek, el, y, em int32
	var ck, cl, z, O, cm, cn, E, ad, a2, co, en, cp, cq, cr, a3, ae int32
	var eo, ep, eq, r, a4, f, er, af, es, ag, et, cs, ah, eu, a5, F int32
	var ct, cu, cv, cw, a6, cx, cy, cz, a7, cA, cB, ev, P, cC, G, ew int32
	var cD, cE, A, Q, cF, cG, H, ai, a8, cH, ex, cI, cJ, cK, a9, aj int32
	var ey, ez, eA, s, ba, R, cL, eB, cM, c, eC, cN, eD, eE, cO, eF int32
	var bb, cP, bc, bd, be, bf, cQ, cR, S, o, bg, cS, eG, T, eH, eI int32
	var cT, cU, cV, ak, B, cW, cX, cY, bh, bi, al, U, cZ, V, c0, am int32
	var bj, c1, c2, c3, c4, eJ, c5 int32
	var eK, eL, eM, bk, bl, c6, c7, an, eN, c8, c9, eO, da, ao, bm, db int64
	var dc, bn, dd, eP, eQ, eR, eS, eT, eU, bo, eV, de, df, dg, dh, eW int64
	var l, p int64
	bp = 0
	di = m.G0
	g = di - 128
	m.G0 = g
	if l1 != 0 {
		goto N
	}
	c5 = bp
O:
	m.G0 = g + 128
	m.StepsLeft = b
	return c5
N:
	bq = l1 - 1
	C = l2
	j = bp
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ap != 37 {
		goto Q
	}
	br = 0
	bs = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	switch I - 45 {
	case 0, 3:
		goto R
	case 1, 2:
		W = br
		aq = I
		ar = bs
		goto s
	default:
	}
	if I != 95 {
		W = br
		aq = I
		ar = bs
		goto s
	}
R:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	W = I
	aq = dj
	ar = 2
s:
	bt = aq & 255
	J = C + ar + base.B2i32(bt == 43)
	dk = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if uint32(dk-48) <= 9 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	as = 0
	t = J
T:
	bu = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bv = at - 67
	if base.B2i32(22 < uint32(bv))|base.B2i32(int32(1)<<(uint(bv)%32)&4194329 == bu) != 0 {
		K = bu
		goto t
	}
	if as != 0 {
		K = as
		goto t
	}
	K = base.B2i32(J != t)
t:
	switch at - 69 {
	case 0, 10:
		goto U
	default:
		bw = t
		bx = at
	}
V:
	h = g + 16
	dp = m.G0
	e = dp - 80
	m.G0 = e
	d = 48
	i = g + 124
	by = base.I32_extend8_s(bx)
	switch by - 37 {
	case 0:
		goto W
	default:
		c = 0
	case 28:
		goto X
	case 29:
		goto Y
	case 30:
		goto Z
	case 31:
		R = 8394908
		goto k
	case 33:
		goto aa
	case 34, 66:
		goto ab
	case 35:
		goto ac
	case 36:
		goto ad
	case 40:
		goto ae
	case 45:
		goto af
	case 46:
		goto ag
	case 47:
		goto ah
	case 48:
		goto ai
	case 49:
		goto aj
	case 50:
		goto ak
	case 51:
		goto al
	case 52:
		goto am
	case 53:
		goto an
	case 60:
		goto ao
	case 61, 67:
		goto ap
	case 62:
		G = 131112
		goto m
	case 63:
		bD = d
		goto u
	case 64:
		goto aq
	case 69:
		goto ar
	case 72:
		goto as
	case 73:
		goto at
	case 75:
		goto au
	case 77:
		goto av
	case 78:
		goto aw
	case 79:
		goto ax
	case 80:
		goto ay
	case 82:
		goto az
	case 83:
		goto aA
	case 84:
		goto aB
	case 85:
		goto aC
	}
a:
	m.G0 = e + 80
	if c == 0 {
		bj = j
		c1 = bq
		goto aD
	}
	if K == 0 {
		goto aE
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch cN - 43 {
	case 0, 2:
		goto aF
	default:
	}
	eD = *(*int32)(unsafe.Add(a, uint32(g)+124))
	bb = c
	cP = cN
	bc = eD
aG:
	if cP&255 != 48 {
		S = bb
		o = bc
		goto v
	}
	bd = bb
	be = bc
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = bd + 1
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	if 9 < uint32(cQ-48) {
		goto aI
	}
	cR = be - 1
	if cQ == 48 {
		bd = bf
		be = cR
		goto aH
	}
	S = bf
	o = cR
v:
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = o
	bg = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = bg + 1
	eG = int32(*(*int8)(unsafe.Add(a, uint32(S+bg))))
	if uint32(eG-48) < 10 {
		bg = cS
		goto aJ
	}
	if uint32(o) < uint32(K) {
		goto aK
	}
	T = o
aL:
	eH = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if eH < -1900 {
		goto aM
	}
	if bt != 43 {
		ak = T
		B = j
		goto w
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if eI == 67 {
		goto aN
	}
	cT = 5
aO:
	if uint32(o^-1+T+cS) < uint32(cT) {
		ak = T
		B = j
		goto w
	}
	cU = 43
aP:
	*(*uint8)(unsafe.Add(a, uint32(l0+j))) = uint8(cU)
	cV = 1
	ak = T - cV
	B = j + cV
w:
	if base.B2i32(uint32(ak) <= uint32(o))|base.B2i32(uint32(l1) <= uint32(B)) != 0 {
		bi = S
		al = o
		U = B
		goto x
	}
	cW = ak + (o ^ -1)
	cX = bq - B
	if uint32(cW) < uint32(cX) {
		goto aQ
	}
	cY = cX
aR:
	bh = cY + 1
	if bh != 0 {
		goto aS
	}
aT:
	bi = S
	al = o
	U = bh + B
x:
	cZ = l1 - U
	if uint32(al) < uint32(cZ) {
		goto aU
	}
	V = cZ
aV:
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = V
	if V != 0 {
		goto aW
	}
aX:
	c0 = bw
	am = V + U
aY:
	if uint32(am) < uint32(l1) {
		C = c0 + 1
		j = am
		goto P
	}
	bj = am
	c1 = l1 - 1
aD:
	if l1 == bj {
		goto aZ
	}
	c2 = bj
a0:
	c3 = c2
	c4 = 0
a1:
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+c3))) = uint8(eJ)
	c5 = c4
	goto O
a2:
	c3 = j
	c4 = j
	goto a1
Q:
	if ap == 0 {
		goto a2
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+j))) = uint8(ap)
	c0 = C
	am = j + 1
	goto aY
S:
	m.StepsLeft = b - 1
	dl = Fn6400(m, J, g+12, 10)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm == 0 {
		dn = *(*int32)(unsafe.Add(a, uint32(g)+12))
		as = dl
		t = dn
		goto T
	}
f:
	m.StepsLeft = b
	return 0
U:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	bw = t + 1
	bx = do
	goto V
k:
	m.StepsLeft = b - 1
	cL = Fn6306(m, h, 100, R, l3, l4)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto a3
	}
	cM = 0
a4:
	c = cM
	goto a
m:
	if G == 14 {
		goto a5
	}
	cE = 65535
	A = G & cE
	Q = G >> 16
	if base.B2i32(A != cE)|base.B2i32(5 < Q) == 0 {
		goto a6
	}
	H = 8595725
	switch Q - 1 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
		s = H
	case 3:
		goto a9
	case 4:
		goto ba
	}
c:
	ba = s
y:
	R = ba
	goto k
av:
	G = 131115
	goto m
g:
	if f&3 == 0 {
		F = f
		goto n
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if er == 0 {
		goto bb
	}
	af = f + 1
	if af&3 == 0 {
		F = af
		goto n
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if es == 0 {
		P = af
		goto o
	}
	ag = f + 2
	if ag&3 == 0 {
		F = ag
		goto n
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if et == 0 {
		P = ag
		goto o
	}
	cs = 3
	ah = f + cs
	if ah&cs == 0 {
		F = ah
		goto n
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if eu == 0 {
		P = ah
		goto o
	}
	a5 = f + 4
	if a5&3 != 0 {
		P = a5
		goto o
	}
	F = a5
n:
	ct = F - 5
	cu = F - 4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = 4
	cw = ct + cv
	a6 = cu + cv
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	cy = -2139062144
	if (16843008-cx|cx)&cy == cy {
		ct = cw
		cu = a6
		goto bc
	}
	cz = cw
	a7 = a6
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = 1
	cB = cz + cA
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if ev != 0 {
		cz = cB
		a7 = a7 + cA
		goto bd
	}
	P = cB
o:
	cC = P - f
be:
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	c = f
	goto a
l:
	if y == 14 {
		goto bf
	}
	cl = 65535
	z = y & cl
	O = y >> 16
	if base.B2i32(z != cl)|base.B2i32(5 < O) == 0 {
		goto bg
	}
	E = 8595725
	switch O - 1 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
		r = E
	case 3:
		goto bj
	case 4:
		goto bk
	}
d:
	a4 = r
z:
	f = a4
	goto g
bl:
	y = bz | 131072
	goto l
e:
	if W != 0 {
		goto bm
	}
	a1 = x
bn:
	if a1 != 95 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	m.StepsLeft = b - 1
	ei = Fn6386(m, h, 100, 8499947, e+32)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	c = h
	goto a
b:
	q = 2
	x = k
	p = l
	goto e
bp:
	eW = base.I64_rem_s(an, int64(100))
	k = d
	l = eW
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	c = 8576413
	goto a
an:
	ee = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if ee < 0 {
		goto bq
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	f = ef
	goto g
aC:
	ea = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if ea < 0 {
		goto br
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ch = 3600
	ci = base.I32_div_s(cg, ch)
	cj = 100
	eb = base.I32_div_s(base.I32_extend16_s(cg-ci*ch), int32(60))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ci*cj + base.I32_extend16_s(eb)
	m.StepsLeft = b - 1
	ec = Fn6386(m, h, cj, 8516403, e - -64)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec
	c = h
	goto a
am:
	dg = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	dh = dg + 1900
	if dg < 8100 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = dh
	m.StepsLeft = b - 1
	d8 = Fn6386(m, h, 100, 8499953, e+48)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d8
	c = h
	goto a
aB:
	eV = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	de = base.I64_rem_s(eV+1900, int64(100))
	df = de >> 63
	k = d
	l = de ^ df - df
	goto b
al:
	G = 131114
	goto m
aA:
	G = 131113
	goto m
p:
	q = 1
	x = d
	p = bo
	goto e
az:
	eU = int64(*(*int32)(unsafe.Add(a, uint32(l3)+24)))
	bo = eU
	goto p
aj:
	aV = 53
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ac = 7
	dY = base.I32_rem_u_s(cb+6, ac)
	dZ = base.I32_div_u_s(ca-dY+ac, ac)
	aW = cb - ca
	d0 = base.I32_rem_u_s(aW+369, ac)
	aX = dZ + base.B2i32(uint32(d0) < 3)
	if aX != aV {
		goto bt
	}
	d5 = base.I32_rem_u_s(aW+371, int32(7))
	switch d5 - 3 {
	case 0:
		goto bu
	case 1:
		w = aV
		goto h
	default:
	}
A:
	w = 1
h:
	cf = w
bv:
	k = d
	l = base.I64_extend_i32_u(cf)
	goto b
ak:
	dU = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aU = 7
	dW = base.I32_rem_u_s(dV+6, aU)
	dX = base.I32_div_u_s(dU-dW+aU, aU)
	k = d
	l = base.I64_extend_i32_u(dX)
	goto b
ai:
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	b9 = 7
	dT = base.I32_div_u_s(dR-dS+b9, b9)
	k = d
	l = base.I64_extend_i32_u(dT)
	goto b
ay:
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if b7 != 0 {
		goto bw
	}
	b8 = 7
bx:
	bo = base.I64_extend_i32_s(b8)
	goto p
ah:
	R = 8533443
	goto k
ax:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	c = 8595709
	goto a
ag:
	eT = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	k = d
	l = eT
	goto b
aw:
	aH = 0
	dN = m.G0
	Z = dN - 16
	m.G0 = Z
	da = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 12 <= uint32(aa) {
		goto by
	}
	aJ = aa
	ao = da
bz:
	D = Z + 12
	if uint64(ao-2) <= 136 {
		goto bA
	}
	bm = ao - 100
	db = 400
	dc = base.I64_div_s(bm, db)
	bn = bm - dc*db
	bY = base.I32_wrap_i64(bn)
	if bn < 0 {
		goto bB
	}
	n = bY
bC:
	if n != 0 {
		goto bD
	}
	aN = aH
	aO = 1
bE:
	if D != 0 {
		aP = aO
		b3 = aN
		b4 = aH
		goto B
	}
	aQ = aO
	aR = aN
	aS = aH
C:
	dd = bm*31536000 + base.I64_extend_i32_s(aS+(aR*24+(base.I32_wrap_i64(bn>>63)+base.I32_wrap_i64(dc))*97)-aQ)*86400 + 946771200
bF:
	aT = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[266])))
	dP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if dP != 0 {
		goto bG
	}
	b5 = aT
bH:
	if 1 < aJ {
		goto bI
	}
	b6 = aT
bJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	eP = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	eQ = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	eR = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	m.G0 = Z + 16
	eS = int64(*(*int32)(unsafe.Add(a, uint32(l3)+36)))
	bo = eR + (dd + base.I64_extend_i32_s(b6) + base.I64_extend_i32_s(dQ-1)*86400 + eP*3600 + eQ*60) - eS
	goto p
af:
	R = 8537618
	goto k
au:
	dM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 11 < dM {
		goto bK
	}
	bS = 131110
bL:
	y = bS
	goto l
at:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	c = 8595707
	goto a
ae:
	eO = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	k = d
	l = eO
	goto b
as:
	dL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	k = d
	l = base.I64_extend_i32_s(dL + 1)
	goto b
ar:
	dK = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	q = 3
	x = d
	p = base.I64_extend_i32_s(dK + 1)
	goto e
ad:
	bR = 2
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG == 0 {
		goto bM
	}
	c8 = base.I64_extend_i32_s(aG)
	if 12 < aG {
		goto bN
	}
	c9 = c8
bO:
	q = bR
	x = d
	p = c9
	goto e
ac:
	eN = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	k = d
	l = eN
	goto b
ab:
	bk = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	bl = bk + 1900
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if bE <= 2 {
		goto bP
	}
	if uint32(bE) < 361 {
		an = bl
		goto D
	}
	aA = 53
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	Y = 7
	dA = base.I32_rem_u_s(bM+6, Y)
	dB = base.I32_div_u_s(bL-dA+Y, Y)
	aB = bM - bL
	dC = base.I32_rem_u_s(aB+369, Y)
	aC = dB + base.B2i32(uint32(dC) < 3)
	if aC != aA {
		goto bQ
	}
	dH = base.I32_rem_u_s(aB+371, int32(7))
	switch dH - 3 {
	case 0:
		goto bR
	case 1:
		v = aA
		goto i
	default:
	}
E:
	v = 1
i:
	bQ = v
bS:
	if bQ == 1 {
		goto bT
	}
	c7 = bl
bU:
	an = c7
D:
	if by == 103 {
		goto bp
	}
	q = 4
	x = d
	p = an
	goto e
aa:
	R = 8516755
	goto k
u:
	eM = int64(*(*int32)(unsafe.Add(a, uint32(l3)+12)))
	k = bD
	l = eM
	goto b
aq:
	bD = 95
	goto u
Z:
	eK = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	eL = base.I64_div_s(eK+1900, int64(100))
	k = d
	l = eL
	goto b
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 11 < uint32(bC) {
		f = 8568954
		goto g
	}
	y = bC + 131098
	goto l
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 11 < uint32(bB) {
		f = 8568954
		goto g
	}
	y = bB + 131086
	goto l
X:
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if 6 < uint32(bA) {
		f = 8568954
		goto g
	}
	y = bA + 131079
	goto l
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(bz) <= 6 {
		goto bl
	}
	f = 8568954
	goto g
bP:
	au = 53
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	X = 7
	dq = base.I32_rem_u_s(bG+6, X)
	dr = base.I32_div_u_s(bF-dq+X, X)
	av = bG - bF
	ds = base.I32_rem_u_s(av+369, X)
	aw = dr + base.B2i32(uint32(ds) < 3)
	if aw != au {
		goto bV
	}
	dx = base.I32_rem_u_s(av+371, int32(7))
	switch dx - 3 {
	case 0:
		goto bW
	case 1:
		u = au
		goto j
	default:
	}
F:
	u = 1
j:
	bK = u
bX:
	if bK == 1 {
		goto bY
	}
	c6 = bk + 1899
bZ:
	an = c6
	goto D
bV:
	if aw != 0 {
		u = aw
		goto j
	}
	ax = 52
	dt = base.I32_rem_u_s(av+6, int32(7))
	switch dt - 4 {
	case 0:
	case 1:
		goto b0
	default:
		u = ax
		goto j
	}
G:
	bK = 53
	goto bX
b0:
	du = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bH = base.I32_rem_s(du, int32(400))
	if bH&3 != 1 {
		u = ax
		goto j
	}
	bI = (bH + 1899) & 65535
	dv = base.I32_rem_u_s(bI, int32(400))
	dw = base.I32_rem_u_s(bI, int32(100))
	if dw != 0 {
		goto G
	}
	if dv != 0 {
		u = ax
		goto j
	}
	goto G
bW:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < ay {
		goto b1
	}
	az = ay
b2:
	if az&3 != 0 {
		goto F
	}
	bJ = az + 1900
	dy = base.I32_rem_s(bJ, int32(400))
	dz = base.I32_rem_s(bJ, int32(100))
	if base.B2i32(dy == 0)|dz != 0 {
		u = au
		goto j
	}
	goto F
b1:
	az = ay - 2000
	goto b2
bY:
	c6 = bl
	goto bZ
bQ:
	if aC != 0 {
		v = aC
		goto i
	}
	aD = 52
	dD = base.I32_rem_u_s(aB+6, int32(7))
	switch dD - 4 {
	case 0:
	case 1:
		goto b3
	default:
		v = aD
		goto i
	}
H:
	bQ = 53
	goto bS
b3:
	dE = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bN = base.I32_rem_s(dE, int32(400))
	if bN&3 != 1 {
		v = aD
		goto i
	}
	bO = (bN + 1899) & 65535
	dF = base.I32_rem_u_s(bO, int32(400))
	dG = base.I32_rem_u_s(bO, int32(100))
	if dG != 0 {
		goto H
	}
	if dF != 0 {
		v = aD
		goto i
	}
	goto H
bR:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < aE {
		goto b4
	}
	aF = aE
b5:
	if aF&3 != 0 {
		goto E
	}
	bP = aF + 1900
	dI = base.I32_rem_s(bP, int32(400))
	dJ = base.I32_rem_s(bP, int32(100))
	if base.B2i32(dI == 0)|dJ != 0 {
		v = aA
		goto i
	}
	goto E
b4:
	aF = aE - 2000
	goto b5
bT:
	c7 = bk + 1901
	goto bU
bM:
	q = bR
	x = d
	p = 12
	goto e
bN:
	c9 = c8 - 12
	goto bO
bK:
	bS = 131111
	goto bL
by:
	aI = 12
	bT = base.I32_div_s(aa, aI)
	ab = aa - bT*aI
	if ab < 0 {
		goto b6
	}
	bU = ab
b7:
	aJ = bU
	ao = base.I64_extend_i32_s(bT+ab>>31) + da
	goto bz
b6:
	bU = ab + aI
	goto b7
bA:
	aK = base.I32_wrap_i64(ao)
	aL = (aK - 68) >> 2
	if aK&3 == 0 {
		goto b8
	}
	if D == 0 {
		aM = aL
		goto I
	}
	bW = aL
	bX = 0
b9:
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	aM = bW
I:
	dd = base.I64_extend_i32_s(aK*31536000 + aM*86400 + 2087447296)
	goto bF
b8:
	bV = aL - 1
	if D == 0 {
		aM = bV
		goto I
	}
	bW = bV
	bX = 1
	goto b9
B:
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	aQ = aP
	aR = b3
	aS = b4
	goto C
ca:
	b0 = int32(uint32(N) >> 2)
	b1 = 0
	b2 = base.B2i32(N&3 == b1)
	if D == b1 {
		aQ = b2
		aR = L
		aS = b0
		goto C
	}
	aP = b2
	b3 = L
	b4 = b0
	goto B
bB:
	n = bY + 400
	goto bC
bD:
	if 200 <= n {
		goto cb
	}
	dO = base.B2i32(99 < n)
	if 99 < n {
		goto cc
	}
	bZ = n
cd:
	L = dO
	N = bZ
J:
	if N != 0 {
		goto ca
	}
	aN = L
	aO = 0
	goto bE
cb:
	if !(300 <= uint32(n)) {
		L = 2
		N = n - 200
		goto J
	}
	L = 3
	N = n - 300
	goto J
cc:
	bZ = n - 100
	goto cd
bG:
	b5 = aT + 86400
	goto bH
bI:
	b6 = b5
	goto bJ
bw:
	b8 = b7
	goto bx
bt:
	if aX != 0 {
		w = aX
		goto h
	}
	aY = 52
	d1 = base.I32_rem_u_s(aW+6, int32(7))
	switch d1 - 4 {
	case 0:
	case 1:
		goto ce
	default:
		w = aY
		goto h
	}
K:
	cf = 53
	goto bv
ce:
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	cc = base.I32_rem_s(d2, int32(400))
	if cc&3 != 1 {
		w = aY
		goto h
	}
	cd = (cc + 1899) & 65535
	d3 = base.I32_rem_u_s(cd, int32(400))
	d4 = base.I32_rem_u_s(cd, int32(100))
	if d4 != 0 {
		goto K
	}
	if d3 != 0 {
		w = aY
		goto h
	}
	goto K
bu:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < aZ {
		goto cf
	}
	a0 = aZ
cg:
	if a0&3 != 0 {
		goto A
	}
	ce = a0 + 1900
	d6 = base.I32_rem_s(ce, int32(400))
	d7 = base.I32_rem_s(ce, int32(100))
	if base.B2i32(d6 == 0)|d7 != 0 {
		w = aV
		goto h
	}
	goto A
cf:
	a0 = aZ - 2000
	goto cg
bs:
	q = 4
	x = d
	p = dh
	goto e
br:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	c = 8595725
	goto a
bq:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	c = 8595725
	goto a
ch:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	m.StepsLeft = b - 1
	ek = Fn6386(m, h, 100, 8499940, e)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ek
	c = h
	goto a
bm:
	a1 = W
	goto bn
bo:
	if a1 != 45 {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = p
	m.StepsLeft = b - 1
	eg = Fn6386(m, h, 100, 8499954, e+16)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eg
	c = h
	goto a
bf:
	em = *(*int32)(unsafe.Add(a, uint32(l4)))
	if em != 0 {
		goto ci
	}
	ck = 8539114
cj:
	a4 = ck
	goto z
ci:
	ck = 8561622
	goto cj
bg:
	cm = *(*int32)(unsafe.Add(a, uint32(l4+O<<2)))
	if cm != 0 {
		goto ck
	}
	cn = 8544186
cl:
	a4 = cn
	goto z
ck:
	cn = cm + 8
	goto cl
L:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if eo == 0 {
		r = ae
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l4+O<<2)))
	m.StepsLeft = b - 1
	eq = Fn6324(m, ae, ep)
	a = m.M
	b = m.StepsLeft
	r = eq
	goto d
q:
	if z != 0 {
		goto cm
	}
	a3 = ad
cn:
	if O == 1 {
		r = a3
		goto d
	}
	ae = a3
	goto L
bk:
	if 3 < uint32(z) {
		r = E
		goto d
	}
	ad = 10459568
	goto q
bj:
	if z == 0 {
		ae = E
		goto L
	}
	r = E
	goto d
bi:
	if 49 < uint32(z) {
		r = E
		goto d
	}
	ad = 10459248
	goto q
bh:
	if 1 < uint32(z) {
		r = E
		goto d
	}
	ad = 10459232
	goto q
cm:
	a2 = ad
	co = z
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	en = Fn6417(m, a2)
	a = m.M
	b = m.StepsLeft
	cp = 1
	cq = en + a2 + cp
	cr = co - cp
	if cr != 0 {
		a2 = cq
		co = cr
		goto co
	}
	a3 = cq
	goto cn
bb:
	cC = 0
	goto be
a5:
	ew = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ew != 0 {
		goto cp
	}
	cD = 8539114
cq:
	ba = cD
	goto y
cp:
	cD = 8561622
	goto cq
a6:
	cF = *(*int32)(unsafe.Add(a, uint32(l4+Q<<2)))
	if cF != 0 {
		goto cr
	}
	cG = 8544186
cs:
	ba = cG
	goto y
cr:
	cG = cF + 8
	goto cs
M:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ey == 0 {
		s = aj
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l4+Q<<2)))
	m.StepsLeft = b - 1
	eA = Fn6324(m, aj, ez)
	a = m.M
	b = m.StepsLeft
	s = eA
	goto c
r:
	if A != 0 {
		goto ct
	}
	a9 = ai
cu:
	if Q == 1 {
		s = a9
		goto c
	}
	aj = a9
	goto M
ba:
	if 3 < uint32(A) {
		s = H
		goto c
	}
	ai = 10459568
	goto r
a9:
	if A == 0 {
		aj = H
		goto M
	}
	s = H
	goto c
a8:
	if 49 < uint32(A) {
		s = H
		goto c
	}
	ai = 10459248
	goto r
a7:
	if 1 < uint32(A) {
		s = H
		goto c
	}
	ai = 10459232
	goto r
ct:
	a8 = ai
	cH = A
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ex = Fn6417(m, a8)
	a = m.M
	b = m.StepsLeft
	cI = 1
	cJ = ex + a8 + cI
	cK = cH - cI
	if cK != 0 {
		a8 = cJ
		cH = cK
		goto cv
	}
	a9 = cJ
	goto cu
a3:
	cM = h
	goto a4
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(g)+124))
	bi = c
	al = eC
	U = j
	goto x
aF:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cO = 1
	eF = *(*int32)(unsafe.Add(a, uint32(g)+124))
	bb = c + cO
	cP = eE
	bc = eF - cO
	goto aG
aI:
	S = bd
	o = be
	goto v
aK:
	T = K
	goto aL
aM:
	cU = 45
	goto aP
aN:
	cT = 3
	goto aO
aQ:
	cY = cW
	goto aR
aS:
	base.MemoryFill(m, l0+B, int32(48), bh)
	goto aT
aU:
	V = al
	goto aV
aW:
	base.MemoryCopy(m, l0+U, bi, V)
	goto aX
aZ:
	c2 = c1
	goto a0
}
func Fn6437(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var bw, eT, b, V, bx, by, bz, bA, bB, eU, bC, O, aD, bD, eV, bE int32
	var P, aE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, i, bX, Q, bY, W, bZ, b0, b1, b2, b3 int32
	var b4, j, k, n, b5, R, b6, o, b7, b8, b9, ca, cb, aF, aG, eW int64
	var eX, aH, aI, cc, cd, ce, aJ, aK, eY, eZ, p, c, aL, X, l, d int64
	var cf, r, s, cg, ch, Y, ci, cj, ck, cl, cm, aM, e0, aN, t, cn int64
	var co, Z, cp, cq, cr, cs, ct, e1, e2, u, cu, v, cv, cw, aa, cx int64
	var cy, cz, cA, cB, aO, e3, aP, w, cC, cD, ab, cE, cF, cG, cH, cI int64
	var e4, e5, x, cJ, y, cK, cL, ac, cM, cN, cO, cP, cQ, aQ, e6, aR int64
	var z, cR, cS, ad, cT, cU, cV, cW, cX, e7, e8, A, cY, B, cZ, c0 int64
	var ae, c1, c2, c3, c4, c5, aS, e9, aT, C, c6, c7, af, c8, c9, da int64
	var db, dc, dd, fa, de, fb, f, D, df, dg, ag, dh, di, dj, dk, dl int64
	var aU, dm, E, dn, do, ah, dp, dq, dr, ds, dt, aV, fc, du, fd, aW int64
	var aX, F, dv, dw, ai, dx, dy, dz, dA, dB, aY, dC, G, dD, dE, aj int64
	var dF, dG, dH, dI, dJ, dK, q, dL, dM, fe, ak, aZ, a0, e, al, dN int64
	var dO, am, dP, a1, an, ff, dQ, ao, a2, a3, ap, dR, aq, a4, dS, a5 int64
	var a6, ar, dT, a7, as, a8, a9, dU, ba, bb, bc, bd, dV, be, bf, bg int64
	var bh, dW, dX, at, H, dY, au, dZ, I, d0, d1, av, d2, d3, d4, d5 int64
	var d6, fg, d7, d8, d9, aw, ea, J, eb, ec, ax, ed, ee, ef, eg, eh int64
	var fh, ei, ej, S, K, ek, ay, bi, bj, el, em, bk, bl, en, bm, bn int64
	var az, eo, L, ep, eq, aA, er, es, et, eu, ev, fi, fj, ew, ex, ey int64
	var ez, eA, eB, aB, eC, bo, bp, T, eD, bq, eE, eF, eG, eH, br, bs int64
	var U, eI, bt, eJ, eK, eL, eM, eN, aC, N, bu, eO, fk, eP, bv, eQ int64
	var fl, eR, eS, g, h int64
	_, _ = eU, eV
	bw = 0
	eT = m.G0
	b = eT - 336
	m.G0 = b
	b4 = 281474976710655
	j = l4 & b4
	k = l2 & b4
	n = (l2 ^ l4) & int64(-9223372036854775807-1)
	b5 = 48
	V = 32767
	bx = base.I32_wrap_i64(int64(uint64(l4)>>(uint(b5)%64))) & V
	by = base.I32_wrap_i64(int64(uint64(l2)>>(uint(b5)%64))) & V
	if base.B2i32(4294934529 < uint32(bx-V))&base.B2i32(4294934530 <= uint32(by-V)) != 0 {
		p = l1
		c = l3
		aE = bw
		aL = j
		X = k
		goto b
	}
	R = l2 & 9223372036854775807
	b6 = 9223090561878065152
	if R == b6 {
		goto g
	}
	bz = base.B2i32(uint64(R) < uint64(b6))
h:
	if bz == 0 {
		goto i
	}
	o = l4 & 9223372036854775807
	b7 = 9223090561878065152
	if o == b7 {
		goto j
	}
	bA = base.B2i32(uint64(o) < uint64(b7))
k:
	if bA == 0 {
		goto l
	}
	if l1|(R^9223090561878065152) == 0 {
		goto m
	}
	if l3|(o^9223090561878065152) == 0 {
		goto n
	}
	if l1|R == 0 {
		goto o
	}
	if o|l3 == 0 {
		goto p
	}
	if uint64(R) <= 281474976710655 {
		goto q
	}
	aH = l1
	aD = bw
	aI = k
r:
	if 281474976710655 < uint64(o) {
		p = aH
		c = l3
		aE = aD
		aL = j
		X = aI
		goto b
	}
	bD = b + 304
	eV = base.B2i32(j == 0)
	if j == 0 {
		goto s
	}
	cc = j
t:
	if j == 0 {
		goto u
	}
	cd = 0
v:
	bE = base.I32_wrap_i64(base.I64_clz(cc) + cd)
	P = bE - 15
	if P&64 != 0 {
		goto w
	}
	if P == 0 {
		aJ = l3
		aK = j
		goto c
	}
	ce = base.I64_extend_i32_u(P)
	aJ = l3 << (uint(ce) % 64)
	aK = j<<(uint(ce)%64) | int64(uint64(l3)>>(uint(base.I64_extend_i32_u(64-P))%64))
c:
	*(*int64)(unsafe.Add(a, uint32(bD))) = aJ
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = aK
	eY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	p = aH
	c = eZ
	aE = aD + bE - 16
	aL = eY
	X = aI
b:
	bF = b + 288
	l = aL | 281474976710656
	d = l<<15 | int64(uint64(c)>>49)
	cf = 0
	r = 8432131802713292800 - d
	s = 32
	cg = int64(uint64(r) >> (uint(s) % 64))
	ch = int64(uint64(d) >> (uint(s) % 64))
	Y = 4294967295
	ci = r & Y
	cj = d & Y
	ck = ci * cj
	cl = int64(uint64(ck)>>(uint(s)%64)) + ci*ch
	cm = cj*cg + cl&Y
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = d*cf + cf*r + cg*ch + int64(uint64(cl)>>(uint(s)%64)) + int64(uint64(cm)>>(uint(s)%64))
	*(*int64)(unsafe.Add(a, uint32(bF))) = ck&Y | cm<<(uint(s)%64)
	bG = b + 272
	aM = 0
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aN = aM - e0
	t = 32
	cn = int64(uint64(r) >> (uint(t) % 64))
	co = int64(uint64(aN) >> (uint(t) % 64))
	Z = 4294967295
	cp = r & Z
	cq = aN & Z
	cr = cp * cq
	cs = int64(uint64(cr)>>(uint(t)%64)) + cp*co
	ct = cq*cn + cs&Z
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = aN*aM + aM*r + cn*co + int64(uint64(cs)>>(uint(t)%64)) + int64(uint64(ct)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(bG))) = cr&Z | ct<<(uint(t)%64)
	bH = b + 256
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	u = e1<<1 | int64(uint64(e2)>>63)
	cu = 0
	v = 32
	cv = int64(uint64(d) >> (uint(v) % 64))
	cw = int64(uint64(u) >> (uint(v) % 64))
	aa = 4294967295
	cx = d & aa
	cy = u & aa
	cz = cx * cy
	cA = int64(uint64(cz)>>(uint(v)%64)) + cx*cw
	cB = cy*cv + cA&aa
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = u*cu + cu*d + cv*cw + int64(uint64(cA)>>(uint(v)%64)) + int64(uint64(cB)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(bH))) = cz&aa | cB<<(uint(v)%64)
	bI = b + 240
	aO = 0
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	aP = aO - e3
	w = 32
	cC = int64(uint64(aP) >> (uint(w) % 64))
	cD = int64(uint64(u) >> (uint(w) % 64))
	ab = 4294967295
	cE = aP & ab
	cF = u & ab
	cG = cE * cF
	cH = int64(uint64(cG)>>(uint(w)%64)) + cE*cD
	cI = cF*cC + cH&ab
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = u*aO + aO*aP + cC*cD + int64(uint64(cH)>>(uint(w)%64)) + int64(uint64(cI)>>(uint(w)%64))
	*(*int64)(unsafe.Add(a, uint32(bI))) = cG&ab | cI<<(uint(w)%64)
	bJ = b + 224
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	x = e4<<1 | int64(uint64(e5)>>63)
	cJ = 0
	y = 32
	cK = int64(uint64(d) >> (uint(y) % 64))
	cL = int64(uint64(x) >> (uint(y) % 64))
	ac = 4294967295
	cM = d & ac
	cN = x & ac
	cO = cM * cN
	cP = int64(uint64(cO)>>(uint(y)%64)) + cM*cL
	cQ = cN*cK + cP&ac
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = x*cJ + cJ*d + cK*cL + int64(uint64(cP)>>(uint(y)%64)) + int64(uint64(cQ)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = cO&ac | cQ<<(uint(y)%64)
	bK = b + 208
	aQ = 0
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aR = aQ - e6
	z = 32
	cR = int64(uint64(aR) >> (uint(z) % 64))
	cS = int64(uint64(x) >> (uint(z) % 64))
	ad = 4294967295
	cT = aR & ad
	cU = x & ad
	cV = cT * cU
	cW = int64(uint64(cV)>>(uint(z)%64)) + cT*cS
	cX = cU*cR + cW&ad
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = x*aQ + aQ*aR + cR*cS + int64(uint64(cW)>>(uint(z)%64)) + int64(uint64(cX)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(bK))) = cV&ad | cX<<(uint(z)%64)
	bL = b + 192
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	A = e7<<1 | int64(uint64(e8)>>63)
	cY = 0
	B = 32
	cZ = int64(uint64(d) >> (uint(B) % 64))
	c0 = int64(uint64(A) >> (uint(B) % 64))
	ae = 4294967295
	c1 = d & ae
	c2 = A & ae
	c3 = c1 * c2
	c4 = int64(uint64(c3)>>(uint(B)%64)) + c1*c0
	c5 = c2*cZ + c4&ae
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = A*cY + cY*d + cZ*c0 + int64(uint64(c4)>>(uint(B)%64)) + int64(uint64(c5)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bL))) = c3&ae | c5<<(uint(B)%64)
	bM = b + 176
	aS = 0
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aT = aS - e9
	C = 32
	c6 = int64(uint64(aT) >> (uint(C) % 64))
	c7 = int64(uint64(A) >> (uint(C) % 64))
	af = 4294967295
	c8 = aT & af
	c9 = A & af
	da = c8 * c9
	db = int64(uint64(da)>>(uint(C)%64)) + c8*c7
	dc = c9*c6 + db&af
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = A*aS + aS*aT + c6*c7 + int64(uint64(db)>>(uint(C)%64)) + int64(uint64(dc)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(bM))) = da&af | dc<<(uint(C)%64)
	bN = b + 160
	dd = 0
	fa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	de = 1
	fb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	f = fa<<(uint(de)%64) | int64(uint64(fb)>>63) - de
	D = 32
	df = int64(uint64(f) >> (uint(D) % 64))
	dg = int64(uint64(d) >> (uint(D) % 64))
	ag = 4294967295
	dh = f & ag
	di = d & ag
	dj = dh * di
	dk = int64(uint64(dj)>>(uint(D)%64)) + dh*dg
	dl = di*df + dk&ag
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = d*dd + dd*f + df*dg + int64(uint64(dk)>>(uint(D)%64)) + int64(uint64(dl)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(bN))) = dj&ag | dl<<(uint(D)%64)
	bO = b + 144
	aU = c << 15
	dm = 0
	E = 32
	dn = int64(uint64(f) >> (uint(E) % 64))
	do = int64(uint64(aU) >> (uint(E) % 64))
	ah = 4294967295
	dp = f & ah
	dq = aU & ah
	dr = dp * dq
	ds = int64(uint64(dr)>>(uint(E)%64)) + dp*do
	dt = dq*dn + ds&ah
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = aU*dm + dm*f + dn*do + int64(uint64(ds)>>(uint(E)%64)) + int64(uint64(dt)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bO))) = dr&ah | dt<<(uint(E)%64)
	bP = b + 112
	aV = 0
	fc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	du = *(*int64)(unsafe.Add(a, uint32(b)+160))
	fd = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aW = du + fd
	aX = aV - (fc + base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(du))) + base.I64_extend_i32_u(base.B2i32(1 < uint64(aW))))
	F = 32
	dv = int64(uint64(aX) >> (uint(F) % 64))
	dw = int64(uint64(f) >> (uint(F) % 64))
	ai = 4294967295
	dx = aX & ai
	dy = f & ai
	dz = dx * dy
	dA = int64(uint64(dz)>>(uint(F)%64)) + dx*dw
	dB = dy*dv + dA&ai
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = f*aV + aV*aX + dv*dw + int64(uint64(dA)>>(uint(F)%64)) + int64(uint64(dB)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(bP))) = dz&ai | dB<<(uint(F)%64)
	bQ = b + 128
	aY = 1 - aW
	dC = 0
	G = 32
	dD = int64(uint64(f) >> (uint(G) % 64))
	dE = int64(uint64(aY) >> (uint(G) % 64))
	aj = 4294967295
	dF = f & aj
	dG = aY & aj
	dH = dF * dG
	dI = int64(uint64(dH)>>(uint(G)%64)) + dF*dE
	dJ = dG*dD + dI&aj
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = aY*dC + dC*f + dD*dE + int64(uint64(dI)>>(uint(G)%64)) + int64(uint64(dJ)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = dH&aj | dJ<<(uint(G)%64)
	bR = aE + (by - bx)
	bS = bR + 16383
	dK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	q = 1
	dL = dK << (uint(q) % 64)
	dM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+128))
	ak = 63
	aZ = dL + (dM<<(uint(q)%64) | int64(uint64(fe)>>(uint(ak)%64)))
	a0 = aZ - 13927
	e = 32
	al = int64(uint64(a0) >> (uint(e) % 64))
	dN = X | 281474976710656
	dO = dN << (uint(q) % 64)
	am = int64(uint64(dO) >> (uint(e) % 64))
	dP = al * am
	a1 = p << (uint(q) % 64)
	an = int64(uint64(a1) >> (uint(e) % 64))
	ff = *(*int64)(unsafe.Add(a, uint32(b)+120))
	dQ = base.I64_extend_i32_u(base.B2i32(uint64(a0) < uint64(aZ))) + (base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dL))) + (ff<<(uint(q)%64) | int64(uint64(dK)>>(uint(ak)%64)) + int64(uint64(dM)>>(uint(ak)%64)))) - q
	ao = int64(uint64(dQ) >> (uint(e) % 64))
	a2 = dP + an*ao
	a3 = 4294967295
	ap = dQ & a3
	dR = int64(uint64(p) >> (uint(ak) % 64))
	aq = (dR | X<<(uint(q)%64)) & a3
	a4 = a2 + ap*aq
	dS = am * ap
	a5 = dS + aq*ao
	a6 = a4 + a5<<(uint(e)%64)
	ar = a0 & a3
	dT = ar * aq
	a7 = dT + al*an
	as = a1 & 4294967294
	a8 = a7 + ap*as
	a9 = a6 + (base.I64_extend_i32_u(base.B2i32(uint64(a7) < uint64(dT))) + base.I64_extend_i32_u(base.B2i32(uint64(a8) < uint64(a7))))
	dU = am * ar
	ba = dU + as*ao
	bb = ba + al*aq
	bc = bb + an*ap
	bd = a9 + (int64(uint64(bc)>>(uint(e)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(bc) < uint64(bb)))+(base.I64_extend_i32_u(base.B2i32(uint64(ba) < uint64(dU)))+base.I64_extend_i32_u(base.B2i32(uint64(bb) < uint64(ba)))))<<(uint(e)%64))
	dV = al * as
	be = dV + an*ar
	bf = a8 + (int64(uint64(be)>>(uint(e)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(be) < uint64(dV)))<<(uint(e)%64))
	bg = bf + bc<<(uint(e)%64)
	bh = bd + (base.I64_extend_i32_u(base.B2i32(uint64(bf) < uint64(a8))) + base.I64_extend_i32_u(base.B2i32(uint64(bg) < uint64(bf))))
	dW = be << (uint(e) % 64)
	dX = base.I64_extend_i32_u(base.B2i32(uint64(dW+as*ar) < uint64(dW))) ^ -1
	at = bh + base.I64_extend_i32_u(base.B2i32(uint64(dX) < uint64(bg))&base.B2i32(dX != bg))
	H = base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(dP))) + base.I64_extend_i32_u(base.B2i32(uint64(a4) < uint64(a2))) + am*ao + (base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(dS)))<<(uint(e)%64) | int64(uint64(a5)>>(uint(e)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(a6) < uint64(a4))) + base.I64_extend_i32_u(base.B2i32(uint64(a9) < uint64(a6))) + base.I64_extend_i32_u(base.B2i32(uint64(bd) < uint64(a9))) + base.I64_extend_i32_u(base.B2i32(uint64(bh) < uint64(bd))) + base.I64_extend_i32_u(base.B2i32(uint64(at) < uint64(bh)))
	if uint64(H) <= 562949953421311 {
		goto x
	}
	bW = b + 96
	d9 = 1
	aw = H<<63 | int64(uint64(at)>>(uint(d9)%64))
	ea = int64(uint64(H) >> (uint(d9) % 64))
	J = 32
	eb = int64(uint64(c) >> (uint(J) % 64))
	ec = int64(uint64(aw) >> (uint(J) % 64))
	ax = 4294967295
	ed = c & ax
	ee = aw & ax
	ef = ed * ee
	eg = int64(uint64(ef)>>(uint(J)%64)) + ed*ec
	eh = ee*eb + eg&ax
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = aw*l + ea*c + eb*ec + int64(uint64(eg)>>(uint(J)%64)) + int64(uint64(eh)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(bW))) = ef&ax | eh<<(uint(J)%64)
	fh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ej = 0
	S = p
	K = ea
	i = bS
	ek = p<<48 - fh - base.I64_extend_i32_u(base.B2i32(ei != ej))
	ay = aw
	bi = dN
	bj = ej - ei
y:
	if 32767 <= i {
		goto z
	}
	if 0 < i {
		goto A
	}
	if i <= -113 {
		goto B
	}
	bX = b - -64
	Q = 1 - i
	if Q&64 != 0 {
		goto C
	}
	if Q == 0 {
		bk = ay
		bl = K
		goto d
	}
	em = base.I64_extend_i32_u(Q)
	bk = K<<(uint(base.I64_extend_i32_u(64-Q))%64) | int64(uint64(ay)>>(uint(em)%64))
	bl = int64(uint64(K) >> (uint(em) % 64))
d:
	*(*int64)(unsafe.Add(a, uint32(bX))) = bk
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = bl
	bY = b + 48
	W = i + 112
	if W&64 != 0 {
		goto D
	}
	if W == 0 {
		bm = S
		bn = bi
		goto e
	}
	en = base.I64_extend_i32_u(W)
	bm = S << (uint(en) % 64)
	bn = bi<<(uint(en)%64) | int64(uint64(S)>>(uint(base.I64_extend_i32_u(64-W))%64))
e:
	*(*int64)(unsafe.Add(a, uint32(bY))) = bm
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = bn
	bZ = b + 32
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	eo = *(*int64)(unsafe.Add(a, uint32(b)+72))
	L = 32
	ep = int64(uint64(az) >> (uint(L) % 64))
	eq = int64(uint64(c) >> (uint(L) % 64))
	aA = 4294967295
	er = az & aA
	es = c & aA
	et = er * es
	eu = int64(uint64(et)>>(uint(L)%64)) + er*eq
	ev = es*ep + eu&aA
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = c*eo + l*az + ep*eq + int64(uint64(eu)>>(uint(L)%64)) + int64(uint64(ev)>>(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(bZ))) = et&aA | ev<<(uint(L)%64)
	fi = *(*int64)(unsafe.Add(a, uint32(b)+56))
	fj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ew = 1
	ex = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ez = ex << (uint(ew) % 64)
	eA = fi - (fj<<(uint(ew)%64) | int64(uint64(ex)>>63)) - base.I64_extend_i32_u(base.B2i32(uint64(ey) < uint64(ez)))
	eB = eo
	aB = az
	eC = ey - ez
E:
	b0 = b + 16
	bo = 3
	bp = 0
	T = 32
	eD = int64(uint64(c) >> (uint(T) % 64))
	bq = 4294967295
	eE = c & bq
	eF = bo * eE
	eG = int64(uint64(eF)>>(uint(T)%64)) + bo*eD
	eH = eE*bp + eG&bq
	*(*int64)(unsafe.Add(a, uint32(b0)+8)) = c*bp + l*bo + bp*eD + int64(uint64(eG)>>(uint(T)%64)) + int64(uint64(eH)>>(uint(T)%64))
	*(*int64)(unsafe.Add(a, uint32(b0))) = eF&bq | eH<<(uint(T)%64)
	br = 5
	bs = 0
	U = 32
	eI = int64(uint64(c) >> (uint(U) % 64))
	bt = 4294967295
	eJ = c & bt
	eK = br * eJ
	eL = int64(uint64(eK)>>(uint(U)%64)) + br*eI
	eM = eJ*bs + eL&bt
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c*bs + l*br + bs*eI + int64(uint64(eL)>>(uint(U)%64)) + int64(uint64(eM)>>(uint(U)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = eK&bt | eM<<(uint(U)%64)
	eN = aB & 1
	aC = eN + eC
	N = eA + base.I64_extend_i32_u(base.B2i32(uint64(aC) < uint64(eN)))
	if N == l {
		goto F
	}
	b1 = base.B2i32(uint64(l) < uint64(N))
G:
	bu = aB + base.I64_extend_i32_u(b1)
	eO = eB + base.I64_extend_i32_u(base.B2i32(uint64(bu) < uint64(aB)))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if N == eP {
		goto H
	}
	b2 = base.B2i32(uint64(eP) < uint64(N))
I:
	bv = bu + base.I64_extend_i32_u(base.B2i32(uint64(eO) < 9223090561878065152)&b2)
	eQ = eO + base.I64_extend_i32_u(base.B2i32(uint64(bv) < uint64(bu)))
	fl = *(*int64)(unsafe.Add(a, uint32(b)))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if N == eR {
		goto J
	}
	b3 = base.B2i32(uint64(eR) < uint64(N))
K:
	eS = bv + base.I64_extend_i32_u(base.B2i32(uint64(eQ) < 9223090561878065152)&b3)
	g = eS
	h = eQ + base.I64_extend_i32_u(base.B2i32(uint64(eS) < uint64(bv))) | n
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	m.G0 = b + 336
	return
g:
	bz = base.B2i32(l1 == 0)
	goto h
i:
	g = l1
	h = l2 | 140737488355328
	goto a
j:
	bA = base.B2i32(l3 == 0)
	goto k
l:
	g = l3
	h = l4 | 140737488355328
	goto a
m:
	if l3|(o^9223090561878065152) != 0 {
		g = 0
		h = n | 9223090561878065152
		goto a
	}
	g = 0
	h = 9223231299366420480
	goto a
n:
	g = 0
	h = n
	goto a
o:
	if o|l3 == 0 {
		goto L
	}
	b8 = n
M:
	g = 0
	h = b8
	goto a
L:
	b8 = 9223231299366420480
	goto M
p:
	g = 0
	h = n | 9223090561878065152
	goto a
q:
	bB = b + 320
	eU = base.B2i32(k == 0)
	if k == 0 {
		goto N
	}
	b9 = k
O:
	if k == 0 {
		goto P
	}
	ca = 0
Q:
	bC = base.I32_wrap_i64(base.I64_clz(b9) + ca)
	O = bC - 15
	if O&64 != 0 {
		goto R
	}
	if O == 0 {
		aF = l1
		aG = k
		goto f
	}
	cb = base.I64_extend_i32_u(O)
	aF = l1 << (uint(cb) % 64)
	aG = k<<(uint(cb)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-O))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(bB))) = aF
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = aG
	eW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	aH = eX
	aD = 16 - bC
	aI = eW
	goto r
N:
	b9 = l1
	goto O
P:
	ca = 64
	goto Q
R:
	aF = 0
	aG = l1 << (uint(base.I64_extend_i32_u(O+-64)) % 64)
	goto f
s:
	cc = l3
	goto t
u:
	cd = 64
	goto v
w:
	aJ = 0
	aK = l3 << (uint(base.I64_extend_i32_u(P+-64)) % 64)
	goto c
x:
	bT = b + 80
	bU = base.B2i32(uint64(H) < 281474976710656)
	dY = base.I64_extend_i32_u(bU)
	au = at << (uint(dY) % 64)
	dZ = H<<(uint(dY)%64) | int64(uint64(int64(uint64(at)>>1))>>(uint(base.I64_extend_i32_u(bU^63))%64))
	I = 32
	d0 = int64(uint64(c) >> (uint(I) % 64))
	d1 = int64(uint64(au) >> (uint(I) % 64))
	av = 4294967295
	d2 = c & av
	d3 = au & av
	d4 = d2 * d3
	d5 = int64(uint64(d4)>>(uint(I)%64)) + d2*d1
	d6 = d3*d0 + d5&av
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = au*l + dZ*c + d0*d1 + int64(uint64(d5)>>(uint(I)%64)) + int64(uint64(d6)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(bT))) = d4&av | d6<<(uint(I)%64)
	if uint64(H) < 281474976710656 {
		goto S
	}
	bV = bS
T:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	d8 = 0
	S = a1
	K = dZ
	i = bV - 1
	ek = p<<49 - fg - base.I64_extend_i32_u(base.B2i32(d7 != d8))
	ay = au
	bi = dO | dR
	bj = d8 - d7
	goto y
S:
	bV = bR + 16382
	goto T
z:
	g = 0
	h = n | 9223090561878065152
	goto a
A:
	el = 1
	eA = ek<<(uint(el)%64) | int64(uint64(bj)>>63)
	eB = K&281474976710655 | base.I64_extend_i32_u(i)<<48
	aB = ay
	eC = bj << (uint(el) % 64)
	goto E
B:
	g = 0
	h = n
	goto a
C:
	bk = int64(uint64(K) >> (uint(base.I64_extend_i32_u(Q+-64)) % 64))
	bl = 0
	goto d
D:
	bm = 0
	bn = S << (uint(base.I64_extend_i32_u(i+48)) % 64)
	goto e
F:
	b1 = base.B2i32(uint64(c) < uint64(aC))
	goto G
H:
	b2 = base.B2i32(uint64(fk) < uint64(aC))
	goto I
J:
	b3 = base.B2i32(uint64(fl) < uint64(aC))
	goto K
}
