package p48

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p42"
	"unsafe"
)

func Fn379(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, aK, b, aL, r, H, aM, o, s, f, aN, I, J, K, L, aO int32
	var N, O, t, P, aP, aQ, aR, p, l, u, aS, aT, Q, q, g, v int32
	var aU, aV, R, S, w, x, d, y, n, T, e, U, aW, aX, V, W int32
	var aY, h, aZ, a0, X, Y, a1, Z, j, a2, a3, aa, ab, ac, a4, ad int32
	var ae, z, af, a5, A, ag, ah, ai, B, aj, ak, al, C, a6, am, an int32
	var a7, ao, a8, a9, ap, aq, ba, i, bb, bc, ar, as, bd, at, k, be int32
	var bf, au, av, aw, bg, ax, ay, az, bh, D, aA, aB, aC, E, aD, aE int32
	var aF, F, bi, aG, aH, aI, bj int32
	var aJ int64
	_, _ = a5, bh
	G = 0
	aK = m.G0
	b = aK - 176
	m.G0 = b
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = r & 64
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	o = aM
	s = aL * 24
	f = G
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s != 0 {
		goto h
	}
	if H != 0 {
		d = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = aQ
	l = f
	u = aR
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if u == 0 {
		d = l
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aS == 0 {
		x = l
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+36))
	if Q == 0 {
		x = l
		goto a
	}
	q = 0
	g = l
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if q == 8 {
		x = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(q+Q)))
	if v == 0 {
		w = g
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aU&64 == 0 {
		w = g
		goto d
	}
	if g <= 2 {
		goto k
	}
	R = g
l:
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	w = S
d:
	q = q + 4
	g = w
	goto j
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aN == 0 {
		t = f
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = 0
	if J&4 != 0 {
		goto m
	}
	L = H
n:
	if base.B2i32(J&64 == K)|L != 0 {
		t = f
		goto e
	}
	if f <= 2 {
		goto o
	}
	N = f
p:
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	t = O
e:
	P = 24
	o = o + P
	s = s - P
	f = t
	goto g
m:
	L = K
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b+152+f<<2))) = I
	aO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	N = aO
	goto p
c:
	if d != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r & -17
	m.G0 = b + 176
	m.StepsLeft = c
	return
a:
	p = p + (aP<<1&8 ^ 24)
	l = x
	u = u - 1
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b+152+g<<2))) = v
	aV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	R = aV
	goto l
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y&2 != 0 {
		goto r
	}
	if y&1 != 0 {
		goto s
	}
	if y&268435456 != 0 {
		goto t
	}
	n = 8473262
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r&268435524 == 0 {
		goto u
	}
	ao = 8993003
	if e != 0 {
		goto v
	}
	ap = ao
	aq = 13687440
w:
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if i != 0 {
		goto x
	}
	ar = ao
	as = 13687440
y:
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	at = 8993003
	k = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if k != 0 {
		goto z
	}
	au = at
	av = at
	aw = 13687440
A:
	bg = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ba
	if e != 0 {
		goto B
	}
	ax = 8993003
C:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+104))) = ap
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bd
	if i != 0 {
		goto D
	}
	ay = 8993003
E:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = ay
	*(*int32)(unsafe.Add(a, uint32(b+120))) = ar
	*(*int32)(unsafe.Add(a, uint32(b+128))) = bg
	*(*int32)(unsafe.Add(a, uint32(b+132))) = av
	*(*int32)(unsafe.Add(a, uint32(b+136))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	if e != 0 {
		goto F
	}
	az = 8993003
G:
	bh = base.B2i32(3 < d)
	if 3 < d {
		goto H
	}
	D = 8993003
I:
	if i != 0 {
		goto J
	}
	aA = D
K:
	if e != 0 {
		goto L
	}
	aB = D
M:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = aB
	if i != 0 {
		goto N
	}
	aC = 8993003
O:
	if 3 < d {
		goto P
	}
	E = 8993003
Q:
	if k != 0 {
		goto R
	}
	aD = E
S:
	if i != 0 {
		goto T
	}
	aE = E
U:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = aE
	if k != 0 {
		goto V
	}
	aF = 8993003
W:
	if 3 < d {
		goto X
	}
	F = 8993003
Y:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bi != 0 {
		goto Z
	}
	aG = F
aa:
	if k != 0 {
		goto ab
	}
	aH = F
ac:
	*(*int32)(unsafe.Add(a, uint32(b+140))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	if 1 < d {
		goto ad
	}
	aI = 8993003
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	m.StepsLeft = c - 1
	Fn4501(m, 1, 8906871, b+80)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	n = 8447944
	goto b
s:
	n = 8707302
	goto b
t:
	n = 8589963
	goto b
u:
	U = 8993003
	if e != 0 {
		goto af
	}
	V = U
	W = 13687440
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h != 0 {
		goto ah
	}
	X = U
	Y = 13687440
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = 8993003
	j = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if j != 0 {
		goto aj
	}
	aa = Z
	ab = Z
	ac = 13687440
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aY
	if e != 0 {
		goto al
	}
	ad = 8993003
am:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+28))) = V
	*(*int32)(unsafe.Add(a, uint32(b+36))) = a1
	if h != 0 {
		goto an
	}
	ae = 8993003
ao:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+44))) = X
	*(*int32)(unsafe.Add(a, uint32(b+52))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+56))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+60))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if 1 < d {
		goto ap
	}
	z = 8993003
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = z
	if e != 0 {
		goto ar
	}
	af = 8993003
as:
	a5 = base.B2i32(3 < d)
	if 3 < d {
		goto at
	}
	A = 8993003
au:
	if h != 0 {
		goto av
	}
	ag = A
aw:
	if e != 0 {
		goto ax
	}
	ah = A
ay:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ah
	if h != 0 {
		goto az
	}
	ai = 8993003
aA:
	if 3 < d {
		goto aB
	}
	B = 8993003
aC:
	if j != 0 {
		goto aD
	}
	aj = B
aE:
	if h != 0 {
		goto aF
	}
	ak = B
aG:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	if j != 0 {
		goto aH
	}
	al = 8993003
aI:
	if 3 < d {
		goto aJ
	}
	C = 8993003
aK:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a6 != 0 {
		goto aL
	}
	am = C
aM:
	if j != 0 {
		goto aN
	}
	an = C
aO:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = an
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	m.StepsLeft = c - 1
	Fn4501(m, 1, 8906944, b)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = aW + 16
	W = aX + 4
	goto ag
ah:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = aZ + 16
	Y = a0 + 4
	goto ai
aj:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = a2 + 16
	ab = 8853499
	ac = a3 + 4
	goto ak
al:
	ad = 8853499
	goto am
an:
	ae = 8853499
	goto ao
ap:
	z = 8515951
	goto aq
ar:
	af = 8903118
	goto as
at:
	A = af
	goto au
av:
	ag = 8951942
	goto aw
ax:
	ah = ag
	goto ay
az:
	ai = 8903118
	goto aA
aB:
	B = ai
	goto aC
aD:
	aj = 8951942
	goto aE
aF:
	ak = aj
	goto aG
aH:
	al = 8903118
	goto aI
aJ:
	C = al
	goto aK
aL:
	am = 8951942
	goto aM
aN:
	an = am
	goto aO
f:
	m.StepsLeft = c
	return
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = a8 + 16
	aq = a9 + 4
	goto w
x:
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = bb + 16
	as = bc + 4
	goto y
z:
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = be + 16
	av = 8853499
	aw = bf + 4
	goto A
B:
	ax = 8853499
	goto C
D:
	ay = 8853499
	goto E
F:
	az = 8903118
	goto G
H:
	D = az
	goto I
J:
	aA = 8951942
	goto K
L:
	aB = aA
	goto M
N:
	aC = 8903118
	goto O
P:
	E = aC
	goto Q
R:
	aD = 8951942
	goto S
T:
	aE = aD
	goto U
V:
	aF = 8903118
	goto W
X:
	F = aF
	goto Y
Z:
	aG = 8951942
	goto aa
ab:
	aH = aG
	goto ac
ad:
	aI = 8515951
	goto ae
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, d, B, g, h, C, k, D, E, F, l, G, H, n, o int32
	var p, I, J, K, c, L, N, i, q, O, P, Q, R, S, T, f int32
	var U, r, V, W, X, Y, s, e, t, Z, u, v, aa, ab, j, w int32
	var ac, x, y int32
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z == 6 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	m.StepsLeft = b - 1
	d = Fn4707(m, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H&64 != 0 {
		goto f
	}
	n = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I != 6 {
		goto h
	}
	c = o
i:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = N + p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 1 {
		goto c
	}
	if q&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	S = Fn5019(m, c, 1, i, 24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U & -513
	j = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = ac + 1
	if x != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	h = Fn4964(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	k = h + 16
	if g != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(k+g))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	l = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
n:
	base.MemoryCopy(m, k, d+16, g)
	goto o
f:
	n = 6
	goto g
h:
	m.StepsLeft = b - 1
	Fn4700(m, l2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = K
	goto i
c:
	r = i&-8 + 24
	if q&1 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	X = Fn5014(m, r)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = 22
	e = X
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	t = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Z + t
	if u != 0 {
		goto r
	}
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		j = e
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab - 1
	j = e
	goto d
j:
	m.StepsLeft = b - 1
	Q = Fn5020(m, c, 1, i, 24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
	goto k
p:
	m.StepsLeft = b - 1
	V = Fn4964(m, r)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 150
	e = V
	goto q
r:
	v = 16
	base.MemoryCopy(m, e+v, c+v, u)
	goto s
l:
	y = 16
	base.MemoryCopy(m, j+p+y, w+y, x)
	goto m
}
func Fn2204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, f, h, Z, s, aa, ab, ac, ad, ae, af, B, ag, j, ah int32
	var ai, aj, ak, C, D, al, am, an, k, E, F, ao, G, t, ap, aq int32
	var ar, as, H, l, I, at, au, n, J, o, i, av, aw, ax, ay, az int32
	var aA, aB, aC, K, aD, u, aE, aF, aG, aH, v, aI, e, aJ, L, N int32
	var aK, w, aL, aM, aN, p, O, aO, aP, aQ, aR, aS, aT, P, aU, aV int32
	var aW, aX, aY, Q, R, aZ, a0, a1, q, S, T, a2, U, x, a3, a4 int32
	var a5, a6, V, r, a7, a8, y, a9, ba, z, g, bb, bc, bd, be, bf int32
	var bg, bh, bi, W, bj, A, bk, bl, bm, bn, bo, X, bp, bq, br, d int32
	var bs, bt, bu, bv, bw, bx, by int64
	Y = m.G0
	c = Y - 160
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 1 {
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
	y = 4
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	if l1 == y {
		goto q
	}
	if l1&-2 != 2 {
		goto r
	}
	if l3 == 0 {
		z = 1024
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = ba
f:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = z
r:
	m.StepsLeft = b - 1
	g = Fn4991(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+33)) = uint8(bc)
	bx = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = by
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	bf = Fn3242(m, be, g, c+96, 3, c+112)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bh&64 != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	W = bi - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4966(m, g)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	A = -1
	if bf == A {
		goto s
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if bo == 0 {
		d = A
		goto b
	}
	X = c + 96
	m.StepsLeft = b - 1
	bp = Fn4721(m, X)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, X)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = bp - 1
	goto b
o:
	m.StepsLeft = b - 1
	e = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(L)
	bu = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(e)+23)) = bv
	if l2 == L {
		goto t
	}
	p = -1
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	if O < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = O
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	aQ = Fn3242(m, aP, e, c+112, 1, c+96)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aS&64 != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	P = aT - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	if aQ == -1 {
		goto v
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch Q {
	case 0:
		d = p
		goto b
	default:
	case 2, 3:
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	q = c + 112
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if S == 10 {
		goto x
	}
	U = q
	x = S
y:
	switch x {
	case 0:
		V = 8599186
		goto i
	default:
	case 2:
		goto z
	case 3:
		goto A
	case 8:
		goto B
	}
	m.StepsLeft = b - 1
	a6 = Fn668(m, x)
	a = m.M
	b = m.StepsLeft
	r = a6
c:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a1 + 16
	m.StepsLeft = b - 1
	Fn3093(m, l0, 0, 2, 1, 77, 8581687, c - -64)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, q)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = p
	goto b
n:
	n = l2 & 4
	J = l2 & -5
	switch J - 1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	if J != 8 {
		o = n
		goto d
	}
	o = n | 3
d:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = o
	m.StepsLeft = b - 1
	i = Fn4990(m)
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
	bt = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bt
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(i)+23)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	az = Fn3242(m, ay, i, c+112, 1, c+96)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aB&64 != 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	K = aC - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4966(m, i)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
j:
	u = -1
	if az == u {
		goto E
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if v == 0 {
		d = u
		goto b
	}
	if v&254 == 2 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4682(m, c+112)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = -2
	goto b
p:
	m.StepsLeft = b - 1
	h = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+26)) = uint8(s)
	bs = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bs
	aa = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	ac = Fn3242(m, ab, h, c+112, s, s)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ae&64 != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4966(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	j = -1
	if ac == j {
		goto G
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch C {
	case 0:
		d = j
		goto b
	default:
	case 2, 3:
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	k = c + 112
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if E == 10 {
		goto I
	}
	G = k
	t = E
J:
	switch t {
	case 0:
		H = 8599186
		goto l
	default:
	case 2:
		goto K
	case 3:
		goto L
	case 8:
		goto M
	}
	m.StepsLeft = b - 1
	as = Fn668(m, t)
	a = m.M
	b = m.StepsLeft
	l = as
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	I = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an + I
	m.StepsLeft = b - 1
	Fn3093(m, l0, 0, 2, 1, 77, 8581635, c+I)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, k)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		d = j
		goto b
	}
a:
	m.StepsLeft = b
	return 0
G:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 16
	m.StepsLeft = b - 1
	Fn3093(m, l0, 0, 2, 1, 39, 8818509, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = j
	goto b
H:
	if C == 3 {
		goto N
	}
	D = 0
O:
	d = D
	goto b
N:
	D = -1
	goto O
I:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	G = F + 8
	t = ao
	goto J
l:
	l = H
	goto e
L:
	H = 8641412
	goto l
K:
	l = 8654103
	goto e
M:
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	l = ar + 16
	goto e
D:
	o = n | 2
	goto d
C:
	o = n | 1
	goto d
E:
	if l2 == 0 {
		goto P
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG + 16
	m.StepsLeft = b - 1
	Fn3093(m, l0, 0, 2, 1, 39, 8944522, c+32)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = u
	goto b
P:
	d = 0
	goto b
F:
	d = base.B2i32(v == 2)
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = e
	N = c + 112
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = 0
	m.StepsLeft = b - 1
	aL = Fn772(m, N, aK, 2, w, w, w)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, N)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aL - 1
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = p
	goto b
v:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX + 16
	m.StepsLeft = b - 1
	Fn3093(m, l0, 0, 2, 1, 39, 8944595, c+48)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = p
	goto b
w:
	if Q != 3 {
		goto Q
	}
	R = 0
R:
	d = R
	goto b
Q:
	R = -1
	goto R
x:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	U = T + 8
	x = a2
	goto y
i:
	r = V
	goto c
A:
	V = 8641412
	goto i
z:
	r = 8654103
	goto c
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	r = a5 + 16
	goto c
q:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*uint32)(unsafe.Add(a, uint32(c)+128)) = uint32(bw)
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = a9
	goto f
s:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bm + 16
	m.StepsLeft = b - 1
	Fn3093(m, l0, 0, 2, 1, 39, 8944413, c+80)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d = A
	goto b
}
func Fn2803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, ch, g, ci, cj, i, n, r, a2, G, ck, cl, W, cm, X, H int32
	var a3, a4, a5, a6, cn, Y, co, Z, cp, aa, cq, cr, cs, a7, ab, ct int32
	var cu, ac, ad, a8, ae, cv, af, cw, cx, a9, cy, ba, bb, bc, cz, ag int32
	var cA, bd, e, j, cB, cC, cD, s, cE, cF, o, cG, be, bf, bg, bh int32
	var cH, cI, t, cJ, ah, cK, c, h, d, I, cL, J, ai, K, cM, L int32
	var aj, N, cN, bi, O, ak, P, cO, bj, k, l, u, cP, Q, al, cQ int32
	var bk, bl, bm, bn, am, bo, an, p, q, R, bp, cR, bq, br, S, T int32
	var bs, cS, bt, cT, bu, f, bv, bw, bx, ao, v, ap, w, aq, by, cU int32
	var cV, ar, bz, bA, bB, as, at, cW, cX, cY, bC, bD, cZ, c0, bE, c1 int32
	var c2, c3, au, c4, c5, c6, x, av, bF, c7, c8, aw, c9, da, db, bG int32
	var ax, ay, bH, dc, dd, de, bI, bJ, az, y, aA, z, aB, bK, df, dg int32
	var aC, bL, bM, bN, aD, aE, dh, di, dj, dk, U, dl, bO, bP, aF, A int32
	var aG, B, aH, bQ, dm, dn, aI, bR, bS, bT, aJ, aK, do, dp, dq, dr int32
	var bU, ds, bV, dt, bW, aL, du, aM, dv, bX, bY, aN, C, aO, D, aP int32
	var bZ, dw, dx, aQ, b0, b1, b2, aR, aS, dy, dz, dA, b3, b4, aT, E int32
	var aU, F, aV, b5, dB, dC, aW, b6, b7, b8, aX, aY, dD, dE, dF, b9 int32
	var ca, dG, dH, cb, dI, dJ, dK, aZ, dL, dM, cc, dN, cd, dO, ce, dP int32
	var dQ, dR, dS, dT, cf, dU, a0, dV, V, cg int32
	_, _, _ = cq, cw, dR
	a1 = 0
	ch = m.G0
	g = ch - 32
	m.G0 = g
	if l5 == a1 {
		goto e
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	switch ci - 10 {
	case 0, 3:
		goto e
	default:
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l6)))
	i = cj + l5 - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(i) < uint32(l5) {
		goto z
	}
	switch n - 9 {
	case 0:
		goto f
	case 1, 4:
		goto A
	case 2, 3:
		goto B
	default:
	}
	if n == 32 {
		goto f
	}
B:
	G = i + 1
h:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(l6))) = G - l5
	if base.B2i32(n == 32)|base.B2i32(n == 9) != 0 {
		goto C
	}
D:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if base.B2i32(W != 32)&base.B2i32(W != 9) != 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l6)))
	X = l5
	H = 0 - cm
	a3 = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = a3 & 255
	if base.B2i32(a4 != 32)&base.B2i32(a4 != 9) == 0 {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y == 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = co + 1
	cp = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(Z) < uint32(cp) {
		a7 = Y
		ab = Z
		goto H
	}
	aa = Z
I:
	m.StepsLeft = b - 1
	cq = Fn5047(m, l4, aa, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l4)))
	a7 = cs
	ab = aa
H:
	ct = 32
	*(*uint8)(unsafe.Add(a, uint32(a7+ab+15))) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = ab
	ac = 0 - H
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad != 0 {
		goto J
	}
	af = ac
K:
	m.StepsLeft = b - 1
	cw = Fn5047(m, l4, af, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	cy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = cy
	bb = a9
	bc = af
L:
	if ac != 0 {
		goto M
	}
N:
	cz = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = bc
O:
	V = 1
g:
	m.G0 = g + 32
	m.StepsLeft = b
	return V
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ag != 0 {
		goto P
	}
	cK = *(*int32)(unsafe.Add(a, _consts[10]))
	c = cK
Q:
	h = c + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = 0
	if base.B2i32(h&3 == I)|base.B2i32(d == I) == I {
		goto R
	}
	k = h
	l = d
	u = base.B2i32(d != I)
d:
	if u == 0 {
		goto i
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(58 == cP)|base.B2i32(uint32(l) < 4) == 0 {
		goto S
	}
	bo = k
	an = l
T:
	if an == 0 {
		goto i
	}
	p = bo
	q = an
c:
	R = p
	bp = q
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 58 == cR {
		goto V
	}
	bq = 1
	br = bp - bq
	if br != 0 {
		R = R + bq
		bp = br
		goto U
	}
i:
	S = 0
W:
	if S != 0 {
		goto X
	}
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(dT)
	cf = 0
	m.StepsLeft = b - 1
	Fn3094(m, l0, l2, l3, 62, 8945079, cf)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	a0 = cf
j:
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	V = a0
	goto g
f:
	r = i - 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) < uint32(l5) {
		goto k
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(a2 != 32)&base.B2i32(a2 != 9) != 0 {
		goto k
	}
	r = r - 1
	goto Y
z:
	if base.B2i32(n == 9)|base.B2i32(n == 32) != 0 {
		goto f
	}
	G = i + 1
	goto h
A:
	i = i - 1
	goto y
Z:
	G = r + 1
	goto h
k:
	goto Z
C:
	cl = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cl == 0 {
		goto O
	}
	goto D
F:
	a5 = 1
	a6 = X + a5
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	X = a6
	H = H + a5
	a3 = cn
	goto E
G:
	aa = 1
	goto I
a:
	m.StepsLeft = b
	return 0
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = a8 - H
	cv = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(ae) < uint32(cv) {
		ba = a8
		bb = ad
		bc = ae
		goto L
	}
	af = ae
	goto K
M:
	base.MemoryCopy(m, ba+bb+16, X, ac)
	goto N
P:
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+cA)+16)) = uint8(bd)
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e == bd {
		ah = a1
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(cB) <= uint32(j) {
		goto aa
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cC&64 != 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if cD != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	s = Fn5019(m, e, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	cF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cF & -513
	t = s
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cJ
	ah = t
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = ah
	goto Q
aa:
	ah = e
	goto l
m:
	m.StepsLeft = b - 1
	o = Fn5014(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(j) < uint32(be) {
		goto ab
	}
	bf = be
ac:
	bg = bf + 1
	if bg != 0 {
		goto ad
	}
ae:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cH&64 != 0 {
		t = o
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cI - 1
	t = o
	goto n
ab:
	bf = j
	goto ac
ad:
	bh = 16
	base.MemoryCopy(m, o+bh, e+bh, bg)
	goto ae
R:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cL == 58 {
		goto af
	}
	J = d - 1
	ai = 0
	K = c + 17
	if base.B2i32(K&3 == ai)|base.B2i32(J == ai) != 0 {
		k = K
		l = J
		u = base.B2i32(J != ai)
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cM == 58 {
		p = K
		q = J
		goto c
	}
	L = d - 2
	aj = 0
	N = c + 18
	if base.B2i32(N&3 == aj)|base.B2i32(L == aj) != 0 {
		k = N
		l = L
		u = base.B2i32(L != aj)
		goto d
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cN == 58 {
		p = N
		q = L
		goto c
	}
	bi = 3
	O = d - bi
	ak = 0
	P = c + 19
	if base.B2i32(P&bi == ak)|base.B2i32(O == ak) != 0 {
		k = P
		l = O
		u = base.B2i32(O != ak)
		goto d
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cO == 58 {
		p = P
		q = O
		goto c
	}
	bj = d - 4
	k = c + 20
	l = bj
	u = base.B2i32(bj != 0)
	goto d
af:
	p = h
	q = d
	goto c
S:
	Q = k
	al = l
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bk = cQ ^ 976894522
	bl = -2139062144
	if (16843008-bk|bk)&bl != bl {
		p = Q
		q = al
		goto c
	}
	bm = 4
	bn = Q + bm
	am = al - bm
	if 3 < uint32(am) {
		Q = bn
		al = am
		goto ag
	}
	bo = bn
	an = am
	goto T
V:
	S = R
	goto W
X:
	T = c + 17
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) < uint32(S) {
		goto ai
	}
	bu = 1
	f = S + bu
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h+d-bu) <= uint32(f) {
		goto o
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(bv != 32)&base.B2i32(bv != 9) != 0 {
		goto o
	}
	f = f + 1
	goto aj
ai:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(bs != 32)&base.B2i32(bs != 9) != 0 {
		goto ak
	}
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(cS)
	bt = 0
	m.StepsLeft = b - 1
	Fn3094(m, l0, l2, l3, 62, 8945135, bt)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a0 = bt
	goto j
ak:
	T = T + 1
	goto ah
al:
	if uint32(d) < 9 {
		goto b
	}
	bw = 8852984
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bx != 0 {
		goto am
	}
	bB = bw
an:
	as = bB
	at = 0
p:
	m.StepsLeft = b - 1
	cW = Fn18479(m, at)
	a = m.M
	b = m.StepsLeft
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	m.StepsLeft = b - 1
	cY = Fn18479(m, cX)
	a = m.M
	b = m.StepsLeft
	if cW-cY == 0 {
		goto ao
	}
	if uint32(d) < 13 {
		goto b
	}
	bI = 8853183
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bJ != 0 {
		goto ap
	}
	bN = bI
aq:
	aD = bN
	aE = 0
q:
	m.StepsLeft = b - 1
	dh = Fn18479(m, aE)
	a = m.M
	b = m.StepsLeft
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	m.StepsLeft = b - 1
	dj = Fn18479(m, di)
	a = m.M
	b = m.StepsLeft
	if dh-dj == 0 {
		goto ar
	}
	if uint32(d) < 15 {
		goto b
	}
	bO = 8853082
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bP != 0 {
		goto as
	}
	bT = bO
at:
	aJ = bT
	aK = 0
r:
	m.StepsLeft = b - 1
	do = Fn18479(m, aK)
	a = m.M
	b = m.StepsLeft
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	m.StepsLeft = b - 1
	dq = Fn18479(m, dp)
	a = m.M
	b = m.StepsLeft
	if do-dq == 0 {
		goto au
	}
	if uint32(d) < 18 {
		goto b
	}
	bX = 8853098
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bY != 0 {
		goto av
	}
	b2 = bX
aw:
	aR = b2
	aS = 0
s:
	m.StepsLeft = b - 1
	dy = Fn18479(m, aS)
	a = m.M
	b = m.StepsLeft
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	m.StepsLeft = b - 1
	dA = Fn18479(m, dz)
	a = m.M
	b = m.StepsLeft
	if dy-dA != 0 {
		goto b
	}
	b3 = 8744355
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b4 != 0 {
		goto ax
	}
	b8 = b3
ay:
	aX = b8
	aY = 0
t:
	m.StepsLeft = b - 1
	dD = Fn18479(m, aY)
	a = m.M
	b = m.StepsLeft
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	m.StepsLeft = b - 1
	dF = Fn18479(m, dE)
	a = m.M
	b = m.StepsLeft
	if dD-dF|l3&512 != 0 {
		goto b
	}
	if l2 == 0 {
		goto u
	}
	b9 = 8544738
	ca = 8699729
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	dH = Fn18585(m, b9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cb = Fn4536(m, dG, b9, dH)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto az
	}
	dI = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.StepsLeft = b - 1
	dJ = Fn18585(m, ca)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dK = Fn4536(m, dI, ca, dJ)
	a = m.M
	b = m.StepsLeft
	aZ = dK
aA:
	if aZ == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	dL = Fn4721(m, aZ)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		goto b
	}
u:
	cc = *(*int32)(unsafe.Add(a, uint32(l9)))
	if cc != 0 {
		goto aB
	}
v:
	cd = 0
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+64)))
	m.StepsLeft = b - 1
	ce = Fn1386(m, 8606008, cd, dO&1)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = ce
	if ce != 0 {
		a0 = cd
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	dQ = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.StepsLeft = b - 1
	dR = Fn4586(m, dQ, g+16)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	V = 0
	goto g
o:
	goto al
am:
	ao = c + 17
	v = bw
	ap = 8
	w = bx
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	by = 0
	if base.B2i32(aq == by)|base.B2i32(ap == by) != 0 {
		as = v
		at = w
		goto p
	}
	if w != aq {
		goto aD
	}
aE:
	ar = 1
	bz = v + ar
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bA != 0 {
		ao = ao + ar
		v = bz
		ap = ap - ar
		w = bA
		goto aC
	}
	bB = bz
	goto an
aD:
	m.StepsLeft = b - 1
	cU = Fn18479(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cV = Fn18479(m, aq)
	a = m.M
	b = m.StepsLeft
	if cU != cV {
		as = v
		at = w
		goto p
	}
	goto aE
ao:
	if l2 == 0 {
		goto w
	}
	bC = 8544738
	bD = 8570572
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	c0 = Fn18585(m, bC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bE = Fn4536(m, cZ, bC, c0)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto aF
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.StepsLeft = b - 1
	c2 = Fn18585(m, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c3 = Fn4536(m, c1, bD, c2)
	a = m.M
	b = m.StepsLeft
	au = c3
aG:
	if au == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	c4 = Fn4721(m, au)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(c4)
x:
	m.StepsLeft = b - 1
	x = Fn18585(m, f)
	a = m.M
	b = m.StepsLeft
	if uint32(x) <= 8182 {
		goto aH
	}
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(g))) = 8182
	m.StepsLeft = b - 1
	Fn3094(m, l0, l2, l3, 62, 8491858, g)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	V = 0
	goto g
w:
	if base.B2i32(l7&-4 == 300)|base.B2i32(uint32(l7-307) < 2) != 0 {
		goto x
	}
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(c6)
	goto x
aF:
	au = 0
	goto aG
aH:
	av = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	if av == 0 {
		goto aI
	}
	aw = x + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	if uint32(x) < uint32(c9) {
		ay = aw
		bH = av
		goto aJ
	}
	m.StepsLeft = b - 1
	da = Fn5015(m, av, aw)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bG = aw
	ax = da
aK:
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = ax
	ay = bG
	bH = ax
aJ:
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = x
	if ay == 0 {
		goto b
	}
	base.MemoryCopy(m, bH, f, ay)
	goto b
aI:
	bF = x + 1
	m.StepsLeft = b - 1
	c7 = Fn5014(m, bF)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bG = bF
	ax = c7
	goto aK
ap:
	az = c + 17
	y = bI
	aA = 12
	z = bJ
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bK = 0
	if base.B2i32(aB == bK)|base.B2i32(aA == bK) != 0 {
		aD = y
		aE = z
		goto q
	}
	if z != aB {
		goto aM
	}
aN:
	aC = 1
	bL = y + aC
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bM != 0 {
		az = az + aC
		y = bL
		aA = aA - aC
		z = bM
		goto aL
	}
	bN = bL
	goto aq
aM:
	m.StepsLeft = b - 1
	df = Fn18479(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dg = Fn18479(m, aB)
	a = m.M
	b = m.StepsLeft
	if df != dg {
		aD = y
		aE = z
		goto q
	}
	goto aN
ar:
	if l2 == 0 {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dk == 0 {
		goto b
	}
	U = 0
	m.StepsLeft = b - 1
	Fn3160(m, l2, 4, U, f, U, U, U)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
as:
	aF = c + 17
	A = bO
	aG = 14
	B = bP
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bQ = 0
	if base.B2i32(aH == bQ)|base.B2i32(aG == bQ) != 0 {
		aJ = A
		aK = B
		goto r
	}
	if B != aH {
		goto aP
	}
aQ:
	aI = 1
	bR = A + aI
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bS != 0 {
		aF = aF + aI
		A = bR
		aG = aG - aI
		B = bS
		goto aO
	}
	bT = bR
	goto at
aP:
	m.StepsLeft = b - 1
	dm = Fn18479(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dn = Fn18479(m, aH)
	a = m.M
	b = m.StepsLeft
	if dm != dn {
		aJ = A
		aK = B
		goto r
	}
	goto aQ
au:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((dr-48)&255) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b - 1
	bU = Fn18568(m, f, g+16, 10)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bV == 0 {
		goto b
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if dt != 0 {
		goto b
	}
	bW = 2147483647
	if uint32(bW) <= uint32(bU) {
		goto aR
	}
	aL = bU
aS:
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = aL
	if l2 == 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)))
	if du == 0 {
		goto b
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn3160(m, l2, 5, aM, h, aM, aM, aL)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
aR:
	aL = bW
	goto aS
av:
	cg = 17
	aN = c + cg
	C = bX
	aO = cg
	D = bY
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bZ = 0
	if base.B2i32(aP == bZ)|base.B2i32(aO == bZ) != 0 {
		aR = C
		aS = D
		goto s
	}
	if D != aP {
		goto aU
	}
aV:
	aQ = 1
	b0 = C + aQ
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if b1 != 0 {
		aN = aN + aQ
		C = b0
		aO = aO - aQ
		D = b1
		goto aT
	}
	b2 = b0
	goto aw
aU:
	m.StepsLeft = b - 1
	dw = Fn18479(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dx = Fn18479(m, aP)
	a = m.M
	b = m.StepsLeft
	if dw != dx {
		aR = C
		aS = D
		goto s
	}
	goto aV
ax:
	aT = f + 1
	E = b3
	aU = 6
	F = b4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	b5 = 0
	if base.B2i32(aV == b5)|base.B2i32(aU == b5) != 0 {
		aX = E
		aY = F
		goto t
	}
	if F != aV {
		goto aX
	}
aY:
	aW = 1
	b6 = E + aW
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if b7 != 0 {
		aT = aT + aW
		E = b6
		aU = aU - aW
		F = b7
		goto aW
	}
	b8 = b6
	goto ay
aX:
	m.StepsLeft = b - 1
	dB = Fn18479(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dC = Fn18479(m, aV)
	a = m.M
	b = m.StepsLeft
	if dB != dC {
		aX = E
		aY = F
		goto t
	}
	goto aY
az:
	aZ = 0
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1389(m, cc)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn2886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ai, c, k, L, aj, E, ak, al, N, O, am, F, e, G, an int32
	var ao, P, ap, aq, l, w, H, ar, Q, as, x, y, z, A, at, n int32
	var o, au, g, h, I, B, p, av, aw, ax, ay, az, aA, R, aB, S int32
	var i, aC, C, aD, aE, D, T, aF, aG, U, aH, aI, aJ, q, aK, aL int32
	var aM, aN, V, W, aO, X, aP, r, aQ, aR, aS, aT, aU, f, s, aV int32
	var aW, aX, Y, aY, Z, aa, aZ, ab, a0, t, a1, a2, a3, u, a4, a5 int32
	var a6, a7, v, a8, a9, ac, ba, bb, bc, bd, ad, be, ae, bf int32
	var bg, J, j float64
	var K, af, ag, ah int64
	_ = ax
	d = 0
	ai = m.G0
	c = ai - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-6) <= 4294967290 {
		goto n
	}
	E = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 6 {
		goto o
	}
	N = 1
	m.StepsLeft = b - 1
	O = Fn690(m, E, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if O != 0 {
		F = O
		goto j
	}
	x = 9
	y = E
	z = N
	A = 4
d:
	m.StepsLeft = b - 1
	Fn673(m, x, z, 0, A, y)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	m.G0 = c + 144
	m.StepsLeft = b
	return
p:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4294967295
	m.StepsLeft = b - 1
	Fn4501(m, ae, 8905009, c+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	m.StepsLeft = b - 1
	Fn4501(m, ad, 8905009, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = F + 16
	if l2 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn3152(m, B, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = p
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aw
	m.StepsLeft = b - 1
	ax = Fn4480(m, c+104, 0, 8757247, c+80)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if az&64 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	R = aA - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4966(m, p)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if S <= 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = S
	m.StepsLeft = b - 1
	i = Fn885(m, c+112, 32, 8757287, c - -64)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = base.I64_extend_i32_u(i) + base.I64_extend_i32_u(e)
	if 4294967296 <= uint64(K) {
		goto q
	}
	if K == 4294967295 {
		goto p
	}
	m.StepsLeft = b - 1
	C = Fn5014(m, base.I32_wrap_i64(K)+1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if e != 0 {
		goto s
	}
t:
	if i != 0 {
		goto u
	}
v:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(C+e+i))) = uint8(aE)
	D = C
	T = i + e
w:
	if base.F64_le(j, float64(1.844674407370955e+13))&base.F64_ge(j, float64(0))|base.F64_eq(j, float64(-1)) == 0 {
		goto x
	}
	af = base.I64_trunc_sat_f64_s(base.F64_mul(j, float64(1e+06)))
	ag = 1000000
	ah = base.I64_div_s(af, ag)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = af - ah*ag
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	q = Fn819(m, D, T, 8, 2, aJ, c+112, 0, c+96, c+100)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < aL {
		goto y
	}
z:
	if q == 0 {
		goto A
	}
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if X != 0 {
		goto C
	}
D:
	if q == 0 {
		goto E
	}
	if g == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if a1 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4683(m, t+8)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
k:
	if h == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if a4 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4683(m, u+8)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 6
	a7 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a7
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if v == 0 {
		goto i
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if a8&64 != 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4966(m, v)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(q)+64)))
	bd = bc | 16
	*(*uint16)(unsafe.Add(a, uint32(q)+64)) = uint16(bd)
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	au = *(*int32)(unsafe.Add(a, _consts[11]))
	g = n
	h = o
	j = base.F64_convert_i32_s(au)
	I = l1 + 8
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = l
	h = w
	j = J
	I = l1 + 8
	goto f
n:
	L = 1
	m.StepsLeft = b - 1
	Fn672(m, L, 5)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		x = L
		y = d
		z = d
		A = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if k == 1 {
		n = d
		o = d
		goto c
	}
	G = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an == 4 {
		goto I
	}
	P = 2
	m.StepsLeft = b - 1
	ap = Fn697(m, G, c+108, P)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto l
	}
	x = 9
	y = G
	z = P
	A = 0
	goto d
o:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	F = al
	goto j
l:
	if uint32(k) < 3 {
		n = d
		o = d
		goto c
	}
	l = l0 + 80
	if k == 3 {
		n = l
		o = d
		goto c
	}
	w = l0 + 96
	if k != 5 {
		n = l
		o = w
		goto c
	}
	H = l0 + 112
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch ar - 1 {
	case 0:
		n = l
		o = w
		goto c
	default:
	case 4:
		goto J
	}
	Q = 5
	m.StepsLeft = b - 1
	J = Fn700(m, H, Q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if base.F64_eq(J, J) != 0 {
		goto H
	}
	x = 9
	y = H
	z = Q
	A = 21
	goto d
I:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ao
	goto l
J:
	bg = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = l
	h = w
	j = bg
	I = l1 + 8
	goto f
r:
	D = B
	T = e
	goto w
s:
	base.MemoryCopy(m, C, B, e)
	goto t
u:
	base.MemoryCopy(m, C+e, c+112, i)
	goto v
x:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < aF {
		goto K
	}
L:
	U = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if U != 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 18446744073709
	m.StepsLeft = b - 1
	Fn680(m, 5, 8416520, c+48)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
K:
	m.StepsLeft = b - 1
	Fn4966(m, D)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn4966(m, U)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto N
y:
	m.StepsLeft = b - 1
	Fn4966(m, D)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	aN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aN
	V = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if V != 0 {
		goto O
	}
	W = 8523133
P:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8907527, c+32)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto B
O:
	W = V + 16
	goto P
C:
	m.StepsLeft = b - 1
	Fn4966(m, X)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto D
E:
	if g == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aQ != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4683(m, r+8)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 4
	aU = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aU
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if f == 0 {
		goto b
	}
	if h != 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa&64 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	if aa&128 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(I))) = 2
	goto e
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	Fn779(m, r, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto m
R:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aV != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4683(m, s+8)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Y
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aY&64 != 0 {
		goto U
	}
	Z = 262
V:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Z
	goto b
T:
	m.StepsLeft = b - 1
	Fn782(m, s, f)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
U:
	Z = 6
	goto V
S:
	m.StepsLeft = b - 1
	Fn18598(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	m.StepsLeft = b - 1
	Fn779(m, t, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
G:
	m.StepsLeft = b - 1
	Fn781(m, u)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn3141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cB, s, a8, t, ad, Q, aq, a9, cC, ba, cD, bb, cE, ar, ae, as int32
	var bc, at, bd, cF, cG, af, cH, ag, au, g, av, n, u, aw, R, cI int32
	var cJ, ax, be, bf, bg, bh, bi, bj, cK, bk, ay, bl, bm, bn, bo, cL int32
	var cM, S, ah, T, az, bp, bq, br, bs, bt, J, ai, cN, aA, cO, bu int32
	var o, c, d, F, e, r, h, j, i, p, aB, aC, U, aj, aD, aE int32
	var K, ak, bv, L, cP, cQ, bw, bx, cR, cS, by, bz, v, al, V, aF int32
	var bA, cT, bB, cU, bC, cV, aG, am, aH, bD, aI, cW, aJ, aK, bE, bF int32
	var bG, bH, bI, aL, aM, aN, w, f, x, y, z, q, A, B, C, cX int32
	var aO, bJ, bK, bL, bM, bN, bO, cY, bP, aP, bQ, bR, bS, bT, cZ, c0 int32
	var W, aQ, bU, G, N, H, I, O, bV, c1, bW, k, c2, aR, bX, bY int32
	var bZ, b0, b1, b2, c3, b3, aS, b4, b5, b6, b7, c4, c5, X, aT, aU int32
	var aV, b8, an, b9, D, P, ca, c6, cb, l, c7, aW, cc, cd, ce, cf int32
	var cg, ch, c8, ci, aX, cj, ck, cl, cm, c9, da, Y, aY, cn, aZ, co int32
	var E, ao, Z, a0, cp, db, cq, dc, cr, dd, a1, ap, a2, cs, ct, de int32
	var cu, a3, cv, cw, aa, cx, a4, cy, cz, ab, ac, df, cA, dg, dh, di int32
	var a5, a6, a7, dj, dk int32
	_, _, _, _ = cE, cV, dd, dh
	cB = m.G0
	s = cB - 32
	m.G0 = s
	a8 = 0
	t = l5
	ad = l4
	Q = a8
	aq = a8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 0 {
		goto p
	}
	a9 = 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cC == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	ba = Fn18519(m, t, ad)
	a = m.M
	b = m.StepsLeft
	switch ba + 2 {
	case 0, 1:
		goto R
	case 2:
		goto p
	default:
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ar = cD
	ae = ba
	as = Q
q:
	t = t + ae
	ad = ad - ae
	Q = ar
	aq = as
	goto P
r:
	bd = l5 - at + l4
	m.StepsLeft = b - 1
	cF = Fn5014(m, l4+bd+1)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ag = l1 & 255
	au = l4
	g = l5
	av = 1
	n = at
	u = cF
	aw = bd
	R = l5
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, _consts[12]))
	if cI != 0 {
		a5 = u
		a6 = af
		a7 = R
		goto l
	}
	if uint32(g) < uint32(n) {
		goto T
	}
	if base.B2i32(g == n)&av != 0 {
		goto s
	}
	b8 = g
U:
	an = b8
	b9 = 0
V:
	D = an
	P = b9
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch P + 2 {
	case 0, 1:
		goto t
	case 2:
		cn = P
		goto u
	case 3:
		goto t
	default:
		cb = P
	}
W:
	l = D + cb
	if uint32(n) <= uint32(l) {
		D = l
		P = 0
		goto m
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if c7 == 0 {
		D = l
		P = 1
		goto m
	}
	aW = n - l
	cc = 0
	if l == cc {
		aY = cc
		goto v
	}
	if aW == 0 {
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ce = base.I32_extend8_s(cd)
	if 0 <= ce {
		goto X
	}
	cf = *(*int32)(unsafe.Add(a, _consts[13]))
	if cf != 0 {
		goto Y
	}
	cg = 30490640
	*(*int32)(unsafe.Add(a, _consts[13])) = cg
	ch = cg
Z:
	c8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if c8 == 0 {
		Y = 1
		goto h
	}
	ci = cd - 194
	if 50 < uint32(ci) {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ci<<2)+uint32(_consts[14])))
	cj = 6
	if base.B2i32(aX<<(uint(aW*cj-cj)%32) < 0)&base.B2i32(uint32(aW) <= 3) != 0 {
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cl = int32(uint32(ck) >> 3)
	if 7 < uint32(cl-16|(cl+aX>>26)) {
		goto b
	}
	cm = ck - 128 | aX<<6
	if 0 <= cm {
		Y = 2
		goto h
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if 63 < uint32(c9-128) {
		goto b
	}
	if 0 <= cm<<6 {
		Y = 3
		goto h
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if 63 < uint32(da-128) {
		goto b
	}
	Y = 4
h:
	aY = Y
v:
	D = l
	P = aY
	goto m
aa:
	switch Q - 10 {
	case 0:
		goto ab
	default:
		bc = t
	case 3:
		goto w
	}
ac:
	at = bc
	goto r
p:
	goto aa
Q:
	ar = 0
	ae = a9
	as = Q
	goto q
R:
	bb = 0
	m.StepsLeft = b - 1
	cE = Fn18519(m, bb, bb)
	a = m.M
	b = m.StepsLeft
	ar = Q
	ae = a9
	as = aq
	goto q
w:
	bc = t - 1
	goto ac
ab:
	if aq&255 != 13 {
		goto w
	}
	at = t - 2
	goto r
a:
	m.StepsLeft = b
	return 0
ad:
	m.StepsLeft = b - 1
	Fn4966(m, a5)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if l0 != 0 {
		goto ae
	}
x:
	m.G0 = s + 32
	m.StepsLeft = b
	return a6
l:
	goto ad
y:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cz)
	ab = a3 - aa
	m.StepsLeft = b - 1
	ac = Fn5014(m, ab&-8+24)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = 94489280513
	cA = ac + 16
	if ab != 0 {
		goto af
	}
ag:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+cA))) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ac
	m.StepsLeft = b - 1
	dh = Fn4587(m, af, s+8)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if cv != 0 {
		au = cu
		g = cy
		av = cz
		n = cw
		u = aa
		aw = cx
		R = a4
		goto S
	}
	a5 = aa
	a6 = af
	a7 = a4
	goto l
ah:
	if ai == 0 {
		b8 = J
		goto U
	}
	aA = l2 & 255
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aA != cO {
		an = J
		b9 = ai
		goto V
	}
	bu = J + 1
	o = au
	c = bu
	d = bu
	F = ai
	e = u
	r = 0
	h = n
	j = u
	i = aw
	p = R
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch F + 2 {
	case 0, 1:
		goto z
	case 2:
		goto ai
	case 3:
		goto z
	default:
	}
	switch r - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	w = o
	f = c + F
	x = d
	y = e
	z = r
	q = h
	A = j
	B = i
	C = p
g:
	if uint32(q) <= uint32(f) {
		o = w
		c = f
		d = x
		F = 0
		e = y
		r = z
		h = q
		j = A
		i = B
		p = C
		goto n
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cX == 0 {
		o = w
		c = f
		d = x
		F = 1
		e = y
		r = z
		h = q
		j = A
		i = B
		p = C
		goto n
	}
	aO = q - f
	bJ = 0
	if f == bJ {
		aQ = bJ
		goto A
	}
	if aO == 0 {
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bL = base.I32_extend8_s(bK)
	if 0 <= bL {
		goto al
	}
	bM = *(*int32)(unsafe.Add(a, _consts[13]))
	if bM != 0 {
		goto am
	}
	bN = 30490640
	*(*int32)(unsafe.Add(a, _consts[13])) = bN
	bO = bN
an:
	cY = *(*int32)(unsafe.Add(a, uint32(bO)))
	if cY == 0 {
		W = 1
		goto i
	}
	bP = bK - 194
	if 50 < uint32(bP) {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bP<<2)+uint32(_consts[14])))
	bQ = 6
	if base.B2i32(aP<<(uint(aO*bQ-bQ)%32) < 0)&base.B2i32(uint32(aO) <= 3) != 0 {
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bS = int32(uint32(bR) >> 3)
	if 7 < uint32(bS-16|(bS+aP>>26)) {
		goto c
	}
	bT = bR - 128 | aP<<6
	if 0 <= bT {
		W = 2
		goto i
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if 63 < uint32(cZ-128) {
		goto c
	}
	if 0 <= bT<<6 {
		W = 3
		goto i
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 63 < uint32(c0-128) {
		goto c
	}
	W = 4
i:
	aQ = W
A:
	o = w
	c = f
	d = x
	F = aQ
	e = y
	r = z
	h = q
	j = A
	i = B
	p = C
	goto n
s:
	m.StepsLeft = b - 1
	Fn4600(m, af)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a5 = u
	a6 = 0
	a7 = R
	goto l
B:
	if av&base.B2i32(J == n) == 0 {
		goto ah
	}
	goto s
C:
	if uint32(T) < uint32(n) {
		goto ao
	}
	br = g
ap:
	bs = 255
	if bq&bs == l2&bs {
		goto aq
	}
	bt = g
ar:
	J = bt
	ai = 1
	goto B
T:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cJ != 0 {
		goto as
	}
at:
	T = g
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ag == az {
		goto av
	}
	bp = az - 9
	if base.B2i32(23 < uint32(bp))|base.B2i32(int32(1)<<(uint(bp)%32)&8388639 == 0) != 0 {
		bq = az
		goto C
	}
	T = T + 1
	goto au
as:
	ax = n - g
	be = 0
	if g == be {
		ah = be
		goto D
	}
	if ax == 0 {
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bg = base.I32_extend8_s(bf)
	if 0 <= bg {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, _consts[13]))
	if bh != 0 {
		goto ax
	}
	bi = 30490640
	*(*int32)(unsafe.Add(a, _consts[13])) = bi
	bj = bi
ay:
	cK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cK == 0 {
		S = 1
		goto j
	}
	bk = bf - 194
	if 50 < uint32(bk) {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[14])))
	bl = 6
	if base.B2i32(ay<<(uint(ax*bl-bl)%32) < 0)&base.B2i32(uint32(ax) <= 3) != 0 {
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bn = int32(uint32(bm) >> 3)
	if 7 < uint32(bn-16|(bn+ay>>26)) {
		goto d
	}
	bo = bm - 128 | ay<<6
	if 0 <= bo {
		S = 2
		goto j
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 63 < uint32(cL-128) {
		goto d
	}
	if 0 <= bo<<6 {
		S = 3
		goto j
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 63 < uint32(cM-128) {
		goto d
	}
	S = 4
j:
	ah = S
D:
	if ah != 1 {
		J = g
		ai = ah
		goto B
	}
	goto at
d:
	*(*int32)(unsafe.Add(a, _consts[15])) = 25
	S = -1
	goto j
aw:
	ah = base.B2i32(bg != 0)
	goto D
ax:
	bj = bh
	goto ay
av:
	bq = l1
	goto C
ao:
	br = T
	goto ap
aq:
	bt = br
	goto ar
e:
	I = N
	O = F
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch O + 2 {
	case 0, 1:
		goto E
	case 2:
		aU = O
		goto F
	case 3:
		goto E
	default:
		bW = O
	}
az:
	k = I + bW
	if uint32(h) <= uint32(k) {
		I = k
		O = 0
		goto o
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c2 == 0 {
		I = k
		O = 1
		goto o
	}
	aR = h - k
	bX = 0
	if k == bX {
		aT = bX
		goto G
	}
	if aR == 0 {
		goto f
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bZ = base.I32_extend8_s(bY)
	if 0 <= bZ {
		goto aA
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[13]))
	if b0 != 0 {
		goto aB
	}
	b1 = 30490640
	*(*int32)(unsafe.Add(a, _consts[13])) = b1
	b2 = b1
aC:
	c3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if c3 == 0 {
		X = 1
		goto k
	}
	b3 = bY - 194
	if 50 < uint32(b3) {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b3<<2)+uint32(_consts[14])))
	b4 = 6
	if base.B2i32(aS<<(uint(aR*b4-b4)%32) < 0)&base.B2i32(uint32(aR) <= 3) != 0 {
		goto f
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	b6 = int32(uint32(b5) >> 3)
	if 7 < uint32(b6-16|(b6+aS>>26)) {
		goto f
	}
	b7 = b5 - 128 | aS<<6
	if 0 <= b7 {
		X = 2
		goto k
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if 63 < uint32(c4-128) {
		goto f
	}
	if 0 <= b7<<6 {
		X = 3
		goto k
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if 63 < uint32(c5-128) {
		goto f
	}
	X = 4
k:
	aT = X
G:
	I = k
	O = aT
	goto o
aD:
	bU = base.B2i32(uint32(h) < uint32(c))
	G = K - bU&base.B2i32(K == c)
	N = c - bU
	H = ak
	goto e
z:
	switch r - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l3 == base.I32_extend8_s(bF) {
		goto aG
	}
	bG = r
aH:
	if l3 != -1 {
		goto aI
	}
	bH = r
aJ:
	if bF == aA {
		goto aK
	}
	bI = bH
aL:
	w = o
	f = c + 1
	x = d
	y = e
	z = bI
	q = h
	A = j
	B = i
	C = p
	goto g
ai:
	switch r - 1 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
		U = d
		aj = e
	}
aO:
	if U == h {
		goto aP
	}
	aD = c - U
	if aD != 0 {
		goto aQ
	}
aR:
	aE = aD + aj
	K = c
aS:
	if i != 0 {
		goto aT
	}
aU:
	ak = aE + i
	if l0 == 0 {
		goto aV
	}
	bv = 0
	m.StepsLeft = b - 1
	L = Fn3170(m, l0, bv, bv, s+28)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if L == 0 {
		goto aD
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bw = cQ + o
	m.StepsLeft = b - 1
	bx = Fn5015(m, j, bw)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, p)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bz = 0
	v = L
	al = by
	V = bz
	aF = bz
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		goto H
	}
	bA = 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cT == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	bB = Fn18519(m, v, al)
	a = m.M
	b = m.StepsLeft
	switch bB + 2 {
	case 0, 1:
		goto aY
	case 2:
		goto H
	default:
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aG = cU
	am = bB
	aH = V
I:
	v = v + am
	al = al - am
	V = aG
	aF = aH
	goto aW
aM:
	aC = c - d
	if aC != 0 {
		goto aZ
	}
a0:
	U = c
	aj = aC + e
	goto aO
aN:
	aB = c + (d ^ -1)
	if aB != 0 {
		goto a1
	}
a2:
	G = c
	N = c
	H = aB + e
	goto e
a1:
	base.MemoryCopy(m, e, d, aB)
	goto a2
aZ:
	base.MemoryCopy(m, e, d, aC)
	goto a0
aP:
	aE = aj
	K = U
	goto aS
aQ:
	base.MemoryCopy(m, aj, U, aD)
	goto aR
aT:
	base.MemoryCopy(m, aE, h, i)
	goto aU
aV:
	if uint32(c) <= uint32(h) {
		G = K
		N = c
		H = ak
		goto e
	}
	G = K - base.B2i32(K == c)
	N = c - 1
	H = ak
	goto e
J:
	w = bw
	f = L
	x = L
	y = bx + (ak - j)
	z = 0
	q = aI
	A = bx
	B = by + L - aI
	C = L
	goto g
a3:
	switch V - 10 {
	case 0:
		goto a4
	default:
		bD = v
	case 3:
		goto K
	}
a5:
	aI = bD
	goto J
H:
	goto a3
aX:
	aG = 0
	am = bA
	aH = V
	goto I
aY:
	bC = 0
	m.StepsLeft = b - 1
	cV = Fn18519(m, bC, bC)
	a = m.M
	b = m.StepsLeft
	aG = V
	am = bA
	aH = aF
	goto I
K:
	bD = v - 1
	goto a5
a4:
	if aF&255 != 13 {
		goto K
	}
	aI = v - 2
	goto J
aF:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aA != cW {
		goto a6
	}
	aK = c - d
	if aK != 0 {
		goto a7
	}
a8:
	bE = c + 1
	w = o
	f = bE
	x = bE
	y = aK + e
	z = 0
	q = h
	A = j
	B = i
	C = p
	goto g
aE:
	w = o
	f = c + 1
	x = d
	y = e
	z = 0
	q = h
	A = j
	B = i
	C = p
	goto g
a6:
	aJ = c + (d ^ -1)
	if aJ != 0 {
		goto a9
	}
ba:
	G = c
	N = c
	H = aJ + e
	goto e
a9:
	base.MemoryCopy(m, e, d, aJ)
	goto ba
a7:
	base.MemoryCopy(m, e, d, aK)
	goto a8
aG:
	bG = 1
	goto aH
aI:
	bH = bG
	goto aJ
aK:
	bI = 2
	goto aL
aj:
	aM = c + F
	aN = aM - d
	if aN != 0 {
		goto bb
	}
bc:
	w = o
	f = aM
	x = aM
	y = aN + e
	z = 0
	q = h
	A = j
	B = i
	C = p
	goto g
ak:
	aL = c + (d ^ -1)
	if aL != 0 {
		goto bd
	}
be:
	G = c
	N = c
	H = aL + e
	goto e
bd:
	base.MemoryCopy(m, e, d, aL)
	goto be
bb:
	base.MemoryCopy(m, e, d, aN)
	goto bc
c:
	*(*int32)(unsafe.Add(a, _consts[15])) = 25
	W = -1
	goto i
al:
	aQ = base.B2i32(bL != 0)
	goto A
am:
	bO = bM
	goto an
bf:
	aV = I - G
	if aV != 0 {
		goto bg
	}
bh:
	cu = o
	a3 = aV + H
	cv = aU
	cw = h
	aa = j
	cx = i
	a4 = p
	cy = I + aU
	goto y
F:
	goto bf
E:
	bV = 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if c1 == ag {
		aU = bV
		goto F
	}
	bW = bV
	goto az
f:
	*(*int32)(unsafe.Add(a, _consts[15])) = 25
	X = -1
	goto k
aA:
	aT = base.B2i32(bZ != 0)
	goto G
aB:
	b2 = b0
	goto aC
bg:
	base.MemoryCopy(m, H, G, aV)
	goto bh
bi:
	aZ = D - an
	if aZ != 0 {
		goto bj
	}
bk:
	co = 0
	E = u
	ao = aZ
	Z = co
	a0 = co
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto L
	}
	cp = 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if db == 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	cq = Fn18519(m, E, ao)
	a = m.M
	b = m.StepsLeft
	switch cq + 2 {
	case 0, 1:
		goto bn
	case 2:
		goto L
	default:
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a1 = dc
	ap = cq
	a2 = Z
M:
	E = E + ap
	ao = ao - ap
	Z = a1
	a0 = a2
	goto bl
u:
	goto bi
t:
	ca = 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if c6 == ag {
		cn = ca
		goto u
	}
	cb = ca
	goto W
b:
	*(*int32)(unsafe.Add(a, _consts[15])) = 25
	Y = -1
	goto h
X:
	aY = base.B2i32(ce != 0)
	goto v
Y:
	ch = cf
	goto Z
bj:
	base.MemoryCopy(m, u, an, aZ)
	goto bk
N:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cu = au
	a3 = ct
	cv = cn
	cw = n
	aa = u
	cx = aw
	a4 = R
	cy = D + base.B2i32(de == ag)
	goto y
bo:
	switch Z - 10 {
	case 0:
		goto bp
	default:
		cs = E
	case 3:
		goto O
	}
bq:
	ct = cs
	goto N
L:
	goto bo
bm:
	a1 = 0
	ap = cp
	a2 = Z
	goto M
bn:
	cr = 0
	m.StepsLeft = b - 1
	dd = Fn18519(m, cr, cr)
	a = m.M
	b = m.StepsLeft
	a1 = Z
	ap = cp
	a2 = a0
	goto M
O:
	cs = E - 1
	goto bq
bp:
	if a0&255 != 13 {
		goto O
	}
	ct = E - 2
	goto N
af:
	base.MemoryCopy(m, cA, aa, ab)
	goto ag
ae:
	m.StepsLeft = b - 1
	Fn4966(m, a7)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn3859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, d, aS, c, X, Y, Z, aa, E, ab, e, h, ac, aT, F, aU int32
	var ad, aV, ae, aW, aX, aY, aZ, a0, a1, a2, a3, a4, af, a5, a6, a7 int32
	var a8, a9, ba, bb, ag, bc, bd, ah, be, bf, bg, bh, f, ai, u, bi int32
	var aj, ak, bj, bk, al, k, bl, bm, bn, v, bo, am, an, bp, bq, l int32
	var br, ao, ap, aq, bs, G, ar, bt, w, bu, bv, s, as, bw, bx, H int32
	var I, by, at, bz, bA, au, bB, bC, bD, bE, av, i, p, bF, bG, j int32
	var J, K, bH, x, aw, t, bI, L, N, ax, ay, q, y, bJ, bK, az int32
	var r, bL, bM, bN, bO, bP, g, aA, bQ, bR, O, P, bS, aB, Q, aC int32
	var z, A, bT, aD, bU, bV, aE, R, aF, S, T, aG, B, bW, bX, bY int32
	var aH, bZ, aI, b0, aJ, aK, C, b1, b2, U, n, aL, aM, aN, b3, V int32
	var aO, b4, D, b5 int32
	var o, aP, W, aQ float64
	var b6, b7, b8 int64
	_, _ = bi, bQ
	aR = m.G0
	d = aR - 32
	m.G0 = d
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + aS
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch X - 7 {
	case 0:
		av = l0
		goto k
	default:
		E = l0
		ab = X
	case 3:
		goto u
	}
v:
	switch ab - 6 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bC == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
k:
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	p = l1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch bF - 4 {
	case 0:
		goto B
	default:
	case 2:
		goto C
	case 6:
		goto D
	}
	m.StepsLeft = b - 1
	bM = Fn3300(m, i, p, d+16, l4)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	switch bM - 4 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
g:
	n = 13689280
h:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aL&65280 == 0 {
		D = n
		goto l
	}
	if aL&255 == 10 {
		goto G
	}
	V = n
H:
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b4 + 1
	D = V
l:
	b8 = *(*int64)(unsafe.Add(a, uint32(D)))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(c))) = b8
	goto b
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = Y + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if aa == 7 {
		av = Z
		goto k
	}
	E = Z
	ab = aa
	goto v
I:
	m.StepsLeft = b - 1
	Fn3297(m, h, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
x:
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bl + 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bm == 0 {
		goto J
	}
	v = l1
K:
	if l2 == 1 {
		goto L
	}
	an = v
M:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	m.StepsLeft = b - 1
	l = m.T0[bq].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, an, 3, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if l != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
e:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	au = bA - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4404(m, k)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
w:
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	h = l1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch ac {
	case 0:
		goto P
	case 1, 2, 3, 5:
		ah = ac
		goto m
	case 4:
		goto Q
	case 6:
		goto R
	default:
		goto I
	case 10:
		goto S
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = 0
	bi = base.B2i32(f < u)
	if f < u {
		goto T
	}
	aj = f + 1
U:
	if uint32(aj) <= uint32(ai) {
		goto V
	}
	al = 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	goto b
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	f = bh
	goto c
X:
	m.StepsLeft = b - 1
	bf = Fn4695(m, h, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = bf
	goto c
S:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	h = be + 8
	goto O
m:
	if ah&255 != 5 {
		goto X
	}
	o = *(*float64)(unsafe.Add(a, uint32(h)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(o)&9223372036854775807) {
		f = 0
		goto c
	}
	if base.F64_lt(o, float64(-2.147483648e+09))|base.F64_gt(o, float64(2.147483647e+09)) != 0 {
		goto Y
	}
	f = base.I32_trunc_sat_f64_s(o)
	goto c
P:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a7&64 == 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn3298(m, l4)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ba&64 != 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = bb - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
R:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aT)
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(F)+16)))
	if 57 < aU {
		goto o
	}
	ad = 16
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ae = 0
	m.StepsLeft = b - 1
	aW = Fn4688(m, F+ad, aV, d+ad, ae, 1, ae, d+28)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 4 {
		goto o
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aY != 1 {
		goto i
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 == 0 {
		goto ab
	}
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	m.StepsLeft = b - 1
	Fn4499(m, 2, 8940463, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a3&64 != 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	af = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = a6
	goto c
a:
	m.StepsLeft = b
	return
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a0 + 1
	goto ac
Z:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a8 + 1
	goto aa
n:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	ah = bd
	goto m
Y:
	aP = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aP)), o)
	if base.F64_lt(W, float64(0)) != 0 {
		goto ad
	}
	aQ = W
ae:
	f = base.I32_trunc_sat_f64_u(aQ)
	goto c
ad:
	aQ = base.F64_add(base.F64_ceil(W), aP)
	goto ae
T:
	aj = u - f
	goto U
V:
	if f < u {
		goto af
	}
	ak = f
ag:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e+ak+16))))
	bk = *(*int32)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	al = 6
	goto W
af:
	ak = f + ai
	goto ag
J:
	m.StepsLeft = b - 1
	Fn3298(m, l4)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	v = 13689280
	goto K
L:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bo == 1 {
		goto ah
	}
	am = 0
ai:
	an = v + am
	goto M
ah:
	am = 16
	goto ai
N:
	if l != c {
		goto aj
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bv != 10 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if as == 1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as - 1
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	by = *(*int32)(unsafe.Add(a, uint32(H)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if at&65280 == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bz + 1
	goto e
aj:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ao&65280 == 0 {
		w = l
		goto p
	}
	if ao&255 == 10 {
		goto al
	}
	G = l
am:
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bt + 1
	w = G
p:
	b6 = *(*int64)(unsafe.Add(a, uint32(w)))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(c))) = b6
	goto e
al:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = ap + 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+17)))
	if bs == 0 {
		w = aq
		goto p
	}
	G = aq
	goto am
ak:
	b7 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(c))) = b7
	m.StepsLeft = b - 1
	Fn5010(m, s)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto e
y:
	m.StepsLeft = b - 1
	Fn3298(m, l4)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto z
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bW&4 != 0 {
		goto an
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = aI + (b0|B)<<2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == -1 {
		goto ap
	}
	C = aK + aI
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if B == b1 {
		goto aq
	}
ar:
	aJ = C + 12
	goto ao
f:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aA == 0 {
		goto as
	}
	O = aA
at:
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(P+(bS|O)<<2)))
	if aB == -1 {
		goto q
	}
	Q = aB + P
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aC == g {
		S = Q
		goto r
	}
	z = Q
	A = aC
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if base.B2i32(A == 0)|base.B2i32(bT != O) != 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aD != bU {
		goto s
	}
	m.StepsLeft = b - 1
	bV = Fn18572(m, A+16, g+16, aD)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		S = z
		goto r
	}
s:
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aE == -1 {
		goto q
	}
	R = aE + P
	aF = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aF != g {
		z = R
		A = aF
		goto au
	}
	S = R
r:
	T = S
av:
	if T != 0 {
		goto aw
	}
	aG = 13689280
ax:
	n = aG
	goto h
D:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	p = bL + 8
	goto A
C:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < J {
		g = j
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J <= 47 {
		goto ay
	}
az:
	x = j + 16
	aw = d + 28
	t = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	L = base.B2i32(bI == 45)
	N = int32(*(*int8)(unsafe.Add(a, uint32(x+L))))
	if base.B2i32(N == 48)&base.B2i32(2 <= uint32(K)) != 0 {
		r = t
		goto d
	}
	ax = K - L
	ay = 10
	if base.B2i32(ay < ax)|base.B2i32(ax == ay)&base.B2i32(51 <= N) != 0 {
		r = t
		goto d
	}
	q = N - 48
	y = L + 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = q
	if K == y {
		goto aB
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	az = (bK - 48) & 255
	if 9 < uint32(az) {
		r = t
		goto d
	}
	q = q*10 + az
	y = y + 1
	goto aA
B:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bG
	goto j
ay:
	if J != 45 {
		g = j
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((bH-58)&255) < 246 {
		g = j
		goto f
	}
	goto az
aC:
	if r != 0 {
		goto j
	}
	g = j
	goto f
d:
	goto aC
aB:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bJ == 45 {
		goto aD
	}
	if q < 0 {
		r = t
		goto d
	}
aE:
	r = 1
	goto d
aD:
	if q-1 < 0 {
		r = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0 - q
	goto aE
E:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bP
	goto j
F:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = bO
	goto f
as:
	m.StepsLeft = b - 1
	bQ = Fn4520(m, g)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = bR
	goto at
q:
	T = 0
	goto av
aw:
	aG = T
	goto ax
an:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(bX) <= uint32(B) {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aH = bY + B<<4
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if bZ == 0 {
		goto g
	}
	n = aH
	goto h
aF:
	if U != 0 {
		n = U
		goto h
	}
	goto g
t:
	goto aF
ap:
	U = 0
	goto t
aq:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if b2 == 0 {
		U = C
		goto t
	}
	goto ar
G:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = aM + 8
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+17)))
	if b3 == 0 {
		D = aN
		goto l
	}
	V = aN
	goto H
}
func Fn4101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, j, d, w, E, T, aQ, aR, s, aS, c, e, aT, k, aU, aV int32
	var aW, U, V, aX, aY, W, aZ, X, a0, t, n, o, F, Y, Z, a1 int32
	var p, G, a2, a3, a4, aa, ab, ac, ad, a5, a6, a7, a8, g, ae, H int32
	var a9, ba, x, af, ag, ah, bb, f, bc, ai, bd, be, bf, bg, bh, bi int32
	var bj, aj, bk, ak, bl, bm, al, am, bn, an, I, bo, bp, bq, br, ao int32
	var y, bs, bt, bu, z, ap, aq, ar, bv, as, J, bw, bx, by, bz, at int32
	var A, bA, h, bB, bC, bD, K, bE, au, bF, av, bG, bH, bI, bJ, aw int32
	var bK, bL, bM, u, ax, bN, bO, bP, bQ, bR, bS, L, bT, bU, ay, bV int32
	var bW, az, aA, aB, bX, bY, i, bZ, aC, b0, b1, aD, l, N, O, b2 int32
	var B, aE, v, b3, P, Q, aF, aG, q, C, b4, b5, aH, r, b6, D int32
	var b7, b8, b9, aI, ca, aJ, cb, cc, cd, ce, cf, cg, ch, aK, ci, aL int32
	var cj, ck, aM, cl, cm, cn, co, cp, cq, cr, cs, R, ct, aN, cu, aO int32
	var cv, cw, cx, aP int32
	var cy int64
	_, _, _ = be, bK, b7
	S = 0
	j = m.G0
	d = j + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if E&6 != 0 {
		goto t
	}
	if E != 8 {
		goto u
	}
	T = l0 + w
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aQ != 0 {
		s = T
		goto e
	}
	m.StepsLeft = b - 1
	Fn3757(m, w, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	s = 13689280
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	e = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aT - 7 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	case 3:
		goto y
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if al == 10 {
		goto z
	}
	an = e
	I = al
A:
	switch I {
	case 0:
		ao = 8599186
		goto m
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 8:
		goto D
	}
	m.StepsLeft = b - 1
	br = Fn668(m, I)
	a = m.M
	b = m.StepsLeft
	y = br
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8582345, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
c:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cr&6 == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = l0 + cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if ct == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	cu = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cu - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn4681(m, cv)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
i:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = cx + 28
E:
	m.G0 = d - -64
	m.StepsLeft = b
	return aP
t:
	s = l0 + w
	goto e
u:
	if E != 1 {
		s = S
		goto e
	}
	s = w
	goto e
a:
	m.StepsLeft = b
	return 0
x:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if z != 0 {
		goto F
	}
G:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aq == 10 {
		goto H
	}
	as = e
	J = aq
I:
	switch J {
	case 0:
		at = 8599186
		goto n
	default:
	case 2:
		goto J
	case 3:
		goto K
	case 8:
		goto L
	}
	m.StepsLeft = b - 1
	bz = Fn668(m, J)
	a = m.M
	b = m.StepsLeft
	A = bz
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	m.StepsLeft = b - 1
	Fn4507(m, 8582345, j+-48)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
y:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bt + 8
	goto v
w:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aU&4 == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aV != 0 {
		goto M
	}
N:
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if U == 0-V {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4559(m, c, U+V, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	W = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	t = aZ + X<<(uint(W)%32)
	n = a0
	o = X
	F = aY << (uint(W) % 32)
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a6 + (o - a5)
	goto c
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	g = a8
	ae = S
	H = a7
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a9&4 != 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = ba
	af = g + 24
S:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ag == 0 {
		goto k
	}
	if ag != 10 {
		f = g
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bb != 1 {
		f = g
		goto p
	}
	f = ah + 8
p:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bc != 0 {
		goto T
	}
U:
	if x != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	bg = Fn4586(m, c, f)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3295(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bj == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bk - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4681(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
M:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW&4 == 0 {
		goto o
	}
	goto N
P:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if Y != 0 {
		goto W
	}
	ab = t
	ac = o
X:
	ad = 16
	t = ab
	n = n + ad
	o = ac
	F = F - ad
	goto O
W:
	if Y != 10 {
		p = n
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if a1 != 1 {
		p = n
		goto q
	}
	p = Z + 8
q:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if a2 != 0 {
		goto Y
	}
	aa = G
Z:
	cy = *(*int64)(unsafe.Add(a, uint32(p)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	ab = t + 16
	ac = o + 1
	goto X
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a3 + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = a4
	goto Z
R:
	x = ae
	af = g + 16
	goto S
k:
	g = af
	ae = x
	H = H - 1
	goto Q
T:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd + 1
	goto U
V:
	m.StepsLeft = b - 1
	be = Fn4572(m, c, x, f)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto k
z:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	an = am + 8
	I = bn
	goto A
m:
	y = ao
	goto h
C:
	ao = 8641412
	goto m
B:
	y = 8654103
	goto h
D:
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	y = bq + 16
	goto h
aa:
	m.StepsLeft = b - 1
	h = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, z, e, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if h == 0 {
		goto ab
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ax != 0 {
		goto ac
	}
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, _consts[17]))
	if bR != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	L = m.T0[bS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[17]))
	if bU != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ay != 0 {
		goto ad
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aA
	aB = aA
ae:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bX == 10 {
		goto af
	}
	i = L
ag:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if bZ != 0 {
		goto ah
	}
	aD = aB
ai:
	if aD&255 != 6 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	N = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < N {
		D = l
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N <= 47 {
		goto aj
	}
ak:
	B = l + 16
	aE = j + -20
	v = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	P = base.B2i32(b3 == 45)
	Q = int32(*(*int8)(unsafe.Add(a, uint32(B+P))))
	if base.B2i32(Q == 48)&base.B2i32(2 <= uint32(O)) != 0 {
		r = v
		goto d
	}
	aF = O - P
	aG = 10
	if base.B2i32(aG < aF)|base.B2i32(aF == aG)&base.B2i32(51 <= Q) != 0 {
		r = v
		goto d
	}
	q = Q - 48
	C = P + 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = q
	if O == C {
		goto am
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+C))))
	aH = (b5 - 48) & 255
	if 9 < uint32(aH) {
		r = v
		goto d
	}
	q = q*10 + aH
	C = C + 1
	goto al
F:
	ap = *(*int32)(unsafe.Add(a, uint32(z)+256))
	if ap != 0 {
		goto aa
	}
	goto G
H:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	J = bv
	goto I
n:
	A = at
	goto j
K:
	at = 8641412
	goto n
J:
	A = 8654103
	goto j
L:
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	A = by + 16
	goto j
ab:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bC&6 == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = l0 + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if bE == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bF - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4681(m, bG)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
l:
	bI = *(*int32)(unsafe.Add(a, _consts[17]))
	if bI == 0 {
		goto an
	}
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = bM
	goto E
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bJ
	aw = 0
	m.StepsLeft = b - 1
	bK = Fn528(m, aw, aw, 8520644, j+-32)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ao
ac:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto r
ap:
	m.StepsLeft = b - 1
	Fn100(m, h)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto c
b:
	goto ap
g:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[17]))
	if cp == 0 {
		goto r
	}
	goto b
aq:
	aM = 0
	m.StepsLeft = b - 1
	Fn4505(m, aM, 8628942, aM)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, j+-16)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
ad:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32))(m, h, j+-16)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[17]))
	if bW != 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	switch az - 4 {
	case 0, 2:
		aB = az
		goto ae
	default:
		goto aq
	}
af:
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	i = bY + 8
	goto ag
s:
	m.StepsLeft = b - 1
	Fn4682(m, j+-16)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn4586(m, c, i)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3295(m)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ch == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = ci - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4681(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = b0 + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	aD = b1
	goto ai
f:
	m.StepsLeft = b - 1
	b7 = Fn4572(m, c, D, i)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	if b9 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = ca - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	Fn4966(m, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto g
aj:
	if N != 45 {
		D = l
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((b2-58)&255) < 246 {
		D = l
		goto f
	}
	goto ak
ar:
	if r != 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	D = b6
	goto f
d:
	goto ar
am:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if b4 == 45 {
		goto as
	}
	if q < 0 {
		r = v
		goto d
	}
at:
	r = 1
	goto d
as:
	if q-1 < 0 {
		r = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0 - q
	goto at
}
func Fn4453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, d, c, e, I, aW, aX, aY, aZ, ad, ae, a0, a1, J, K, a2 int32
	var af, L, ag, z, A, a3, ah, a4, a5, ai, N, aj, O, P, a6, a7 int32
	var ak, a8, l, n, al, am, Q, R, an, a9, ao, g, ba, S, ap, B int32
	var aq, ar, T, bb, bc, o, as, at, bd, be, U, au, av, C, aw, ax int32
	var D, ay, V, az, p, aA, aB, bf, bg, bh, bi, E, W, i, f, h int32
	var q, F, bj, bk, bl, bm, X, bn, bo, bp, t, u, bq, br, bs, bt int32
	var v, bu, bv, aC, bw, Y, bx, by, bz, bA, bB, Z, bC, w, aD, aE int32
	var bD, aF, bE, bF, bG, aa, bH, aG, aH, bI, aI, bJ, aJ, bK, bL, bM int32
	var aK, bN, aL, x, r, aM, bO, bP, aN, aO, bQ, aP, bR, bS, s, bT int32
	var y, ab, bU, bV, bW, bX, G, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var j, b7, b8, b9, ca, aQ, aR, cb, ac, cc, cd, ce, aS, cf, cg, ch int32
	var ci, cj, aT, ck, k, cl, cm, cn, H, co, aU, cp, cq int32
	var cr int64
	_ = a0
	aV = m.G0
	d = aV - 48
	m.G0 = d
	c = l0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if l2 == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e != aW {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = aX
	f = aY
n:
	if 16 <= i {
		goto B
	}
	if i < 0 {
		goto C
	}
	aJ = 0
	if i == aJ {
		s = aJ
		goto c
	}
o:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8790063, d)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
D:
	*(*int32)(unsafe.Add(a, uint32(H))) = aU | 4
	m.StepsLeft = b - 1
	Fn4453(m, k, l1, l2)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cq & -5
	goto b
g:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bU&-1073741824 != 1073741824 {
		goto p
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if bV&64 != 0 {
		goto E
	}
	G = c
F:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+19)))
	if bZ&64 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	b0 = Fn4431(m, G, l1)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if b2&4 != 0 {
		c = G
		goto d
	}
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+208))
	if b4 == 0 {
		aT = y
		goto q
	}
	if y == 0 {
		goto G
	}
	j = y
H:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b7&4 == 0 {
		goto I
	}
	if ab != 0 {
		aT = j
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4439(m, ci, l1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
c:
	bT = *(*int32)(unsafe.Add(a, _consts[17]))
	if bT != 0 {
		goto b
	}
	y = 0
	ab = s
	goto g
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if r == 0 {
		s = x
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 2 <= uint32(aM) {
		goto J
	}
	aP = r
K:
	m.StepsLeft = b - 1
	bR = Fn4594(m, aP, l1)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != -1 {
		goto b
	}
	y = 0
	ab = 1
	goto g
h:
	aL = -1
	if l2 == 0 {
		x = aL
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	x = aL
	goto e
r:
	aK = 0
	if I != 0 {
		s = aK
		goto c
	}
	m.StepsLeft = b - 1
	Fn4428(m, l, e, l1)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	s = aK
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto b
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if aZ != 0 {
		goto L
	}
M:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a6 != 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a7 == 0 {
		goto h
	}
	ak = 0
	if I != 0 {
		s = ak
		goto c
	}
	m.StepsLeft = b - 1
	Fn4425(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = ak
	goto c
N:
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n&14 == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	if al == 0 {
		goto O
	}
	g = al
P:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ba == g {
		goto i
	}
	if n&8 != 0 {
		goto Q
	}
R:
	if n&4 != 0 {
		goto S
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)+32))
	U = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if g == 0 {
		goto T
	}
	au = 1
	if U == g {
		V = au
		goto t
	}
	av = U
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if g != C {
		goto V
	}
	aw = 0
W:
	if aw != 0 {
		av = C
		goto U
	}
	if C != 0 {
		V = au
		goto t
	}
	ax = g
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if D != 0 {
		goto Y
	}
	ay = 0
Z:
	if ay != 0 {
		ax = D
		goto X
	}
	V = base.B2i32(D != 0)
t:
	az = V
aa:
	if az == 0 {
		goto r
	}
i:
	p = l
	aA = n
ab:
	if aA&16 != 0 {
		goto ac
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if bh != 0 {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if bi&33554431 != 0 {
		goto ae
	}
	E = 0
af:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if l2 == 0 {
		i = W
		f = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	i = W
	f = E
	goto n
L:
	ad = e + 88
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		goto ag
	}
	J = ae
ah:
	K = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(K+(a2|J)<<2)))
	if af == -1 {
		goto u
	}
	L = af + K
	ag = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ag == l1 {
		O = L
		goto v
	}
	z = L
	A = ag
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if base.B2i32(A == 0)|base.B2i32(a3 != J) != 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ah != a4 {
		goto w
	}
	m.StepsLeft = b - 1
	a5 = Fn18572(m, A+16, l1+16, ah)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		O = z
		goto v
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ai == -1 {
		goto u
	}
	N = ai + K
	aj = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aj != l1 {
		z = N
		A = aj
		goto ai
	}
	O = N
v:
	P = O
aj:
	if P != 0 {
		goto N
	}
	goto M
ag:
	m.StepsLeft = b - 1
	a0 = Fn4520(m, l1)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = a1
	goto ah
u:
	P = 0
	goto aj
a:
	m.StepsLeft = b
	return
O:
	am = 13689600
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(am)))
	if Q == 0 {
		goto al
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R != 0 {
		goto am
	}
an:
	am = Q + 32
	goto ak
ao:
	g = ao
	goto P
x:
	goto ao
al:
	ao = 0
	goto x
am:
	an = *(*int32)(unsafe.Add(a, uint32(R)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if an|base.B2i32(a9 != 1) != 0 {
		ao = an
		goto x
	}
	goto an
Q:
	S = 0
	if base.B2i32(g == S)|base.B2i32(g == e) != 0 {
		o = S
		goto j
	}
	ap = e
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if g != B {
		goto aq
	}
	aq = 0
ar:
	if aq != 0 {
		ap = B
		goto ap
	}
	if B == 0 {
		o = S
		goto j
	}
	m.StepsLeft = b - 1
	ar = Fn4538(m, g+88, l1)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(ar)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if bb&4 == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bc == g {
		o = T
		goto j
	}
y:
	o = 0
j:
	if o != 0 {
		goto as
	}
at:
	if n&1 != 0 {
		goto i
	}
	goto R
aq:
	aq = B
	goto ar
as:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	at = 16
	if base.B2i32(as&at == 0)|n&at != 0 {
		p = o
		aA = as
		goto ab
	}
	goto at
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if bd != e {
		goto h
	}
	goto r
T:
	az = 0
	goto aa
V:
	aw = C
	goto W
Y:
	ay = base.B2i32(U != D)
	goto Z
ac:
	aB = -1
	if I != 0 {
		x = aB
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf
	m.StepsLeft = b - 1
	Fn4499(m, 8, 8761806, d+16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	x = aB
	goto e
ad:
	if l2 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto o
ae:
	E = p
	goto af
B:
	h = c + i
	q = 0
	if f == q {
		w = q
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F&7296 == 0 {
		w = q
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bj != 0 {
		t = F
		u = q
		goto k
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if bk&1 != 0 {
		t = F
		u = q
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+208))
	if bm == 0 {
		t = F
		u = q
		goto k
	}
	m.StepsLeft = b - 1
	X = Fn4431(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bo&4 == 0 {
		w = X
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = bp
	u = X
k:
	if t&128 == 0 {
		goto l
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bq == 0 {
		goto l
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if br&2 != 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bt = m.G0
	v = bt - 16
	m.G0 = v
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8789533, v)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.G0 = v + 16
	goto b
f:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aD != 0 {
		goto au
	}
	aG = 1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aH&aG == 0 {
		y = w
		ab = aG
		goto g
	}
	if aH&4 == 0 {
		goto s
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bI) < 1073741824 {
		goto s
	}
	m.StepsLeft = b - 1
	aI = Fn4413(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aI != 0 {
		c = aI
		goto d
	}
	goto b
l:
	if t&7168 == 0 {
		w = u
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, _consts[18]))
	if aC == 0 {
		goto av
	}
	Y = aC
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if Y == bx {
		goto ax
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if by&8 == 0 {
		goto ay
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	m.StepsLeft = b - 1
	bB = Fn4427(m, bA, Y)
	a = m.M
	b = m.StepsLeft
	Z = bB
z:
	if Z != 0 {
		w = u
		goto f
	}
	m.StepsLeft = b - 1
	Fn3271(m, f, 8449371)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
av:
	m.StepsLeft = b - 1
	bw = Fn3234(m)
	a = m.M
	b = m.StepsLeft
	Y = bw
	goto aw
ax:
	Z = 1
	goto z
ay:
	Z = 0
	goto z
au:
	if aD != 10 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	aF = 0
	if base.B2i32(bD == aF)|base.B2i32(f == aF) != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3312(m, aE+24, f)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
A:
	cr = *(*int64)(unsafe.Add(a, uint32(h)))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bF
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cr
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	Fn4682(m, d+32)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bH | 32
	goto b
C:
	x = i
	goto e
J:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bO&64 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM - 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = bP
aA:
	m.StepsLeft = b - 1
	aO = Fn4568(m, aN)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO
	aP = aO
	goto K
az:
	aN = r
	goto aA
E:
	m.StepsLeft = b - 1
	bW = Fn4407(m, c)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	G = bX
	goto F
q:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ck) < 1073741824 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn4413(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if aT == 0 {
		c = k
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+19)))
	if cn&64 == 0 {
		c = k
		goto d
	}
	m.StepsLeft = b - 1
	H = Fn4431(m, k, l1)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if aU&4 != 0 {
		c = k
		goto d
	}
	goto D
G:
	m.StepsLeft = b - 1
	b5 = Fn4431(m, c, l1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	j = b5
	goto H
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b9 | 4
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ca&64 != 0 {
		goto aB
	}
	aQ = 262
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+208))
	ac = 0
	m.StepsLeft = b - 1
	Fn3240(m, cb, c, aR, ac, 1, d+32, ac, ac)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cd & -5
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = ce - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS == 0 {
		goto aD
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cg&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4665(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
aB:
	aQ = 6
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4404(m, c)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cb, cc, I, aO, J, K, aP, cd, aQ, k, aR, L, aS, N, O, aT int32
	var ce, aU, l, cf, aV, cg, P, aW, Q, R, aX, ch, aY, n, aZ, S int32
	var a0, T, U, a1, ci, a2, o, cj, a3, ck, V, a4, W, X, a5, cl int32
	var a6, p, cm, Y, a7, Z, aa, a8, cn, a9, q, co, r, cp, cq, ba int32
	var c, cr, cs, ab, bb, ac, ad, bc, ct, bd, s, be, ae, bf, af, ag int32
	var bg, cu, bh, t, cv, bi, cw, ah, bj, ai, aj, bk, cx, bl, u, bm int32
	var ak, bn, al, am, bo, cy, bp, v, cz, bq, cA, an, br, ao, ap, bs int32
	var cB, bt, w, bu, aq, bv, ar, as, bw, cC, bx, x, cD, by, cE, at int32
	var bz, au, av, bA, cF, bB, y, cG, aw, bC, ax, ay, bD, cH, bE, z int32
	var cI, A, cJ, f, cK, bF, B, bG, cL, bH, bI, g, bJ, bK, az, bL int32
	var cM, h, C, aA, aB, aC, bM, cN, bN, bO, bP, aD, cO, cP, bQ, cQ int32
	var cR, cS, e, cT, cU, bR, bS, aE, aF, bT, cV, bU, D, cW, cX, bV int32
	var cY, aG, bW, aH, aI, bX, cZ, bY, E, c0, bZ, c1, c2, c3, b0, c4 int32
	var b1, c5, c6, F, b2, aJ, aK, b3, c7, b4, G, c8, c9, b5, da, db int32
	var dc, i, b6, j, aL, H, dd, aM, b7, de, df, b8, dg, d, b9, aN int32
	var ca int32
	cb = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if cb == 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cc != 1 {
		c = l2
		goto d
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aO = 8674312
	if I == aO {
		goto E
	}
	if I == 0 {
		goto F
	}
	J = I
	K = aO
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aP != cd {
		goto H
	}
	aQ = 1
	if aP != 0 {
		J = J + aQ
		K = K + aQ
		goto G
	}
	k = 1
e:
	aR = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if k != 0 {
		goto I
	}
	aV = aR
J:
	if aV == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cg != 1 {
		c = l2
		goto d
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aW = 8674465
	if P == aW {
		goto K
	}
	if P == 0 {
		goto L
	}
	Q = P
	R = aW
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aX != ch {
		goto N
	}
	aY = 1
	if aX != 0 {
		Q = Q + aY
		R = R + aY
		goto M
	}
	n = 1
f:
	aZ = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if n != 0 {
		goto O
	}
	a3 = aZ
P:
	if a3 == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if ck != 1 {
		c = l2
		goto d
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	a4 = 8674654
	if V == a4 {
		goto Q
	}
	if V == 0 {
		goto R
	}
	W = V
	X = a4
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if a5 != cl {
		goto T
	}
	a6 = 1
	if a5 != 0 {
		W = W + a6
		X = X + a6
		goto S
	}
	p = 1
g:
	if p == 0 {
		c = l2
		goto d
	}
	cm = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	Y = *(*int32)(unsafe.Add(b, uint32(cm)+8))
	a7 = 8895560
	if Y == a7 {
		goto U
	}
	if Y == 0 {
		goto V
	}
	Z = Y
	aa = a7
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if a8 != cn {
		goto X
	}
	a9 = 1
	if a8 != 0 {
		Z = Z + a9
		aa = aa + a9
		goto W
	}
	q = 1
h:
	if q == 0 {
		c = l2
		goto d
	}
y:
	co = *(*int32)(unsafe.Add(b, uint32(l2)))
	switch co - 4 {
	case 0, 5:
		c = l2
		goto d
	default:
	}
	m.StepsLeft = a - 1
	r = Fn5728(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if r == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(b, uint32(r)+28)) = l2
	cq = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if cq&1 != 0 {
		goto Z
	}
	ba = 4
aa:
	*(*int32)(unsafe.Add(b, uint32(r))) = ba
	c = r
d:
	cr = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if cr == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cs != 1 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	bb = 8674312
	if ab == bb {
		goto ab
	}
	if ab == 0 {
		goto ac
	}
	ac = ab
	ad = bb
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if bc != ct {
		goto ae
	}
	bd = 1
	if bc != 0 {
		ac = ac + bd
		ad = ad + bd
		goto ad
	}
	s = 1
i:
	be = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if s != 0 {
		goto af
	}
	bi = be
ag:
	if bi == 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cw != 1 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	bj = 8674465
	if ah == bj {
		goto ah
	}
	if ah == 0 {
		goto ai
	}
	ai = ah
	aj = bj
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if bk != cx {
		goto ak
	}
	bl = 1
	if bk != 0 {
		ai = ai + bl
		aj = aj + bl
		goto aj
	}
	u = 1
j:
	bm = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if u != 0 {
		goto al
	}
	bq = bm
am:
	if bq == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cA != 1 {
		goto b
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	br = 8674654
	if an == br {
		goto an
	}
	if an == 0 {
		goto ao
	}
	ao = an
	ap = br
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if bs != cB {
		goto aq
	}
	bt = 1
	if bs != 0 {
		ao = ao + bt
		ap = ap + bt
		goto ap
	}
	w = 1
k:
	bu = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if w != 0 {
		goto ar
	}
	by = bu
as:
	if by == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if cE != 1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	bz = 8705575
	if at == bz {
		goto at
	}
	if at == 0 {
		goto au
	}
	au = at
	av = bz
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bA != cF {
		goto aw
	}
	bB = 1
	if bA != 0 {
		au = au + bB
		av = av + bB
		goto av
	}
	y = 1
l:
	if y == 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	aw = *(*int32)(unsafe.Add(b, uint32(cG)+8))
	bC = 8895560
	if aw == bC {
		goto ax
	}
	if aw == 0 {
		goto ay
	}
	ax = aw
	ay = bC
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if bD != cH {
		goto aA
	}
	bE = 1
	if bD != 0 {
		ax = ax + bE
		ay = ay + bE
		goto az
	}
	z = 1
m:
	if z == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(b, uint32(l2)))
	if cI == 17 {
		i = l2
		goto z
	}
	m.StepsLeft = a - 1
	A = Fn5728(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if A != 0 {
		goto aB
	}
	m.StepsLeft = a
	return 0
c:
	if l2 != d {
		goto aC
	}
aD:
	m.StepsLeft = a
	return d
aE:
	b8 = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1007, 8954695, b8, b8)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	d = i
	goto c
b:
	de = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1006, 8961586, de, 0)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
E:
	k = 1
	goto e
F:
	k = 0
	goto e
H:
	k = 0
	goto e
I:
	L = *(*int32)(unsafe.Add(b, uint32(aR)+8))
	aS = 8895560
	if L == aS {
		goto aF
	}
	if L == 0 {
		goto aG
	}
	N = L
	O = aS
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aT != ce {
		goto aI
	}
	aU = 1
	if aT != 0 {
		N = N + aU
		O = O + aU
		goto aH
	}
	l = 1
n:
	if l != 0 {
		goto y
	}
	cf = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	aV = cf
	goto J
aF:
	l = 1
	goto n
aG:
	l = 0
	goto n
aI:
	l = 0
	goto n
K:
	n = 1
	goto f
L:
	n = 0
	goto f
N:
	n = 0
	goto f
O:
	S = *(*int32)(unsafe.Add(b, uint32(aZ)+8))
	a0 = 8895560
	if S == a0 {
		goto aJ
	}
	if S == 0 {
		goto aK
	}
	T = S
	U = a0
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if a1 != ci {
		goto aM
	}
	a2 = 1
	if a1 != 0 {
		T = T + a2
		U = U + a2
		goto aL
	}
	o = 1
o:
	if o != 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	a3 = cj
	goto P
aJ:
	o = 1
	goto o
aK:
	o = 0
	goto o
aM:
	o = 0
	goto o
Q:
	p = 1
	goto g
R:
	p = 0
	goto g
T:
	p = 0
	goto g
U:
	q = 1
	goto h
V:
	q = 0
	goto h
X:
	q = 0
	goto h
a:
	m.StepsLeft = a
	return 0
Y:
	m.StepsLeft = a
	return 0
Z:
	ba = 9
	goto aa
ab:
	s = 1
	goto i
ac:
	s = 0
	goto i
ae:
	s = 0
	goto i
z:
	b6 = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if b6 == 0 {
		goto aE
	}
	j = 0
	aL = b6
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn5771(m, l0, aL, i)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if H == 0 {
		aM = j
		goto A
	}
	if j != 0 {
		goto aO
	}
aP:
	aM = H
A:
	b7 = *(*int32)(unsafe.Add(b, uint32(aL)+24))
	if b7 != 0 {
		j = aM
		aL = b7
		goto aN
	}
	d = i
	goto c
aB:
	*(*int32)(unsafe.Add(b, uint32(A))) = 17
	*(*int32)(unsafe.Add(b, uint32(A)+28)) = l2
	i = A
	goto z
aQ:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	b0 = Fn5506(m, l1, 8482776)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = b0
	if b0 == 0 {
		goto aR
	}
aS:
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if c6&1 == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if F == 0 {
		goto p
	}
	b2 = 8482383
	if F == b2 {
		goto aT
	}
	if F == 0 {
		goto aU
	}
	aJ = F
	aK = b2
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if b3 != c7 {
		goto aW
	}
	b4 = 1
	if b3 != 0 {
		aJ = aJ + b4
		aK = aK + b4
		goto aV
	}
	G = 1
q:
	if G == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1122, 8972712, c8, 0)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
p:
	b5 = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if b5 == 0 {
		d = c
		goto c
	}
	da = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	db = Fn5774(m, l0, b5, base.B2i32(da == 9))
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = db
	d = c
	goto c
aX:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	bZ = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if bZ == 0 {
		d = c
		goto c
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	c2 = Fn5774(m, l0, bZ, base.B2i32(c1 == 9))
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = c2
	d = c
	goto c
aY:
	m.StepsLeft = a - 1
	f = Fn5477(m, l1)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bF = 0
	if f == bF {
		goto r
	}
	B = bF
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = f + B
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(bG))))
	bH = cL - 9
	bI = 0
	if base.B2i32(23 < uint32(bH))|base.B2i32(int32(1)<<(uint(bH)%32)&8388627 == bI) == bI {
		goto a0
	}
	if B == 0 {
		goto a1
	}
	h = f
	C = bG
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	switch aA {
	case 0:
		aD = h
		goto s
	default:
		bN = aA
		bO = C
	case 9, 10, 13, 32:
		goto a3
	}
a4:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(bN)
	bP = 1
	h = h + bP
	C = bO + bP
	goto a2
af:
	ae = *(*int32)(unsafe.Add(b, uint32(be)+8))
	bf = 8895560
	if ae == bf {
		goto a5
	}
	if ae == 0 {
		goto a6
	}
	af = ae
	ag = bf
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if bg != cu {
		goto a8
	}
	bh = 1
	if bg != 0 {
		af = af + bh
		ag = ag + bh
		goto a7
	}
	t = 1
t:
	if t != 0 {
		goto aY
	}
	cv = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	bi = cv
	goto ag
a5:
	t = 1
	goto t
a6:
	t = 0
	goto t
a8:
	t = 0
	goto t
ah:
	u = 1
	goto j
ai:
	u = 0
	goto j
ak:
	u = 0
	goto j
al:
	ak = *(*int32)(unsafe.Add(b, uint32(bm)+8))
	bn = 8895560
	if ak == bn {
		goto a9
	}
	if ak == 0 {
		goto ba
	}
	al = ak
	am = bn
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bo != cy {
		goto bc
	}
	bp = 1
	if bo != 0 {
		al = al + bp
		am = am + bp
		goto bb
	}
	v = 1
u:
	if v != 0 {
		goto aX
	}
	cz = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	bq = cz
	goto am
a9:
	v = 1
	goto u
ba:
	v = 0
	goto u
bc:
	v = 0
	goto u
an:
	w = 1
	goto k
ao:
	w = 0
	goto k
aq:
	w = 0
	goto k
ar:
	aq = *(*int32)(unsafe.Add(b, uint32(bu)+8))
	bv = 8895560
	if aq == bv {
		goto bd
	}
	if aq == 0 {
		goto be
	}
	ar = aq
	as = bv
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if bw != cC {
		goto bg
	}
	bx = 1
	if bw != 0 {
		ar = ar + bx
		as = as + bx
		goto bf
	}
	x = 1
v:
	if x != 0 {
		goto aQ
	}
	cD = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	by = cD
	goto as
bd:
	x = 1
	goto v
be:
	x = 0
	goto v
bg:
	x = 0
	goto v
at:
	y = 1
	goto l
au:
	y = 0
	goto l
aw:
	y = 0
	goto l
ax:
	z = 1
	goto m
ay:
	z = 0
	goto m
aA:
	z = 0
	goto m
bh:
	m.StepsLeft = a - 1
	cP = Fn18814(m, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	if cP == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if bQ != 0 {
		goto bi
	}
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1019, 8971344, f, 0)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a - 1
	e = Fn5506(m, l1, 8482776)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	bR = 0
	if base.B2i32(cU&1 == bR)|base.B2i32(e == bR) != 0 {
		goto C
	}
	bS = 8482383
	if e == bS {
		goto bj
	}
	if e == 0 {
		goto bk
	}
	aE = e
	aF = bS
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if bT != cV {
		goto bm
	}
	bU = 1
	if bT != 0 {
		aE = aE + bU
		aF = aF + bU
		goto bl
	}
	D = 1
w:
	if D == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1122, 8972712, e, 0)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
C:
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	bV = 0
	if base.B2i32(cX&1 == bV)|base.B2i32(e == bV) != 0 {
		d = c
		goto c
	}
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cY != 0 {
		d = c
		goto c
	}
	aG = *(*int32)(unsafe.Add(b, uint32(c)+8))
	bW = 8482406
	if aG == bW {
		goto bn
	}
	if aG == 0 {
		goto bo
	}
	aH = aG
	aI = bW
bp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if bX != cZ {
		goto bq
	}
	bY = 1
	if bX != 0 {
		aH = aH + bY
		aI = aI + bY
		goto bp
	}
	E = 1
x:
	if E == 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1121, 8972667, e, 0)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	d = c
	goto c
r:
	goto bh
a0:
	B = B + 1
	goto aZ
s:
	cO = 0
	*(*uint8)(unsafe.Add(b, uint32(aD))) = uint8(cO)
	goto r
a1:
	g = f
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch bJ {
	case 0:
		goto r
	default:
	case 9, 10, 13, 32:
		goto br
	}
	g = g + 1
	goto D
br:
	bK = bJ
	az = g
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch bK & 255 {
	case 0:
		aD = g
		goto s
	default:
	case 9, 10, 13, 32:
		goto bt
	}
	g = az
	goto D
bt:
	bL = az + 1
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(bL))))
	bK = cM
	az = bL
	goto bs
a3:
	aB = aA
	aC = C
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch aB & 255 {
	case 0:
		aD = h
		goto s
	default:
		bN = aB
		bO = aC
		goto a4
	case 9, 10, 13, 32:
	}
	bM = aC + 1
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	aB = cN
	aC = bM
	goto bu
bi:
	cQ = *(*int32)(unsafe.Add(b, uint32(bQ)+8))
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1019, 8971228, cQ, f)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto B
bj:
	D = 1
	goto w
bk:
	D = 0
	goto w
bm:
	D = 0
	goto w
bn:
	E = 1
	goto x
bo:
	E = 0
	goto x
bq:
	E = 0
	goto x
aR:
	b1 = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1057, 8969646, b1, b1)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aS
aT:
	G = 1
	goto q
aU:
	G = 0
	goto q
aW:
	G = 0
	goto q
aO:
	if i == H {
		aM = j
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(j)+32)) = H
	goto aP
aC:
	b9 = *(*int32)(unsafe.Add(b, uint32(l2)+40))
	if b9 == 0 {
		goto bv
	}
	aN = b9
bw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ca = *(*int32)(unsafe.Add(b, uint32(aN)+32))
	if ca != 0 {
		aN = ca
		goto bw
	}
	*(*int32)(unsafe.Add(b, uint32(aN)+32)) = d
	goto aD
bv:
	*(*int32)(unsafe.Add(b, uint32(l2)+40)) = d
	m.StepsLeft = a
	return d
}
func Fn5774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, i, p, j, k, q, E, r, d, F, l, s, n, o, t int32
	var G, u, e, v, H, I, w, J, K, x, L, f, N, y, z, g int32
	var h, c, O, P, Q, A, B int32
	C = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if D != 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	p = 8432072
	if i == p {
		goto f
	}
	if i == 0 {
		goto g
	}
	j = i
	k = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if q != E {
		goto i
	}
	r = 1
	if q != 0 {
		j = j + r
		k = k + r
		goto h
	}
	d = 1
c:
	if d == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	l = *(*int32)(unsafe.Add(b, uint32(F)+8))
	s = 8895560
	if l == s {
		goto j
	}
	if l == 0 {
		goto k
	}
	n = l
	o = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if t != G {
		goto m
	}
	u = 1
	if t != 0 {
		n = n + u
		o = o + u
		goto l
	}
	e = 1
d:
	if e != 0 {
		goto n
	}
b:
	v = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1028, 8971657, v, v)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
n:
	I = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if I != 0 {
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if K == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	f = Fn5728(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 2
	y = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if y == 0 {
		goto e
	}
	if l2 != 0 {
		goto s
	}
	z = 4
t:
	g = 0
	h = y
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn5728(m, l0, h)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = z
	m.StepsLeft = a - 1
	P = Fn5771(m, l0, h, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto v
	}
	A = g
w:
	B = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if B != 0 {
		g = A
		h = B
		goto u
	}
e:
	m.StepsLeft = a
	return f
f:
	d = 1
	goto c
g:
	d = 0
	goto c
i:
	d = 0
	goto c
j:
	e = 1
	goto d
k:
	e = 0
	goto d
m:
	e = 0
	goto d
a:
	m.StepsLeft = a
	return 0
o:
	w = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1029, 8971683, w, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	x = 0
	m.StepsLeft = a - 1
	Fn5723(m, l0, l1, 1027, 8956925, x, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a
	return 0
s:
	z = 9
	goto t
v:
	if g == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = c
y:
	A = c
	goto w
x:
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = c
	goto y
}
func Fn5855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, z, aL, aM, S, aN, n, T, aO, d, aP, aQ, U, V, W, aR int32
	var aS, aT, aU, X, aV, Y, Z, aW, o, aa, ab, ac, ad, aX, aY, aZ int32
	var a0, a1, ae, a2, a3, a4, a5, a6, a7, a8, a9, A, ba, bb, af, k int32
	var bc, ag, bd, be, ah, l, bf, p, bg, c, bh, q, bi, bj, bk, bl int32
	var r, bm, ai, bn, B, s, bo, C, bp, bq, D, aj, br, ak, al, am int32
	var an, ao, ap, h, bs, bt, t, bu, aq, bv, bw, ar, bx, by, bz, bA int32
	var u, bB, i, as, bC, bD, E, bE, at, bF, bG, bH, F, au, bI, bJ int32
	var bK, bL, av, aw, bM, ax, ay, bN, G, az, H, I, aA, bO, aB, v int32
	var J, aC, K, L, aD, bP, aE, w, N, aF, O, P, aG, bQ, aH, x int32
	var bR, bS, Q, bT, bU, R, aI, bV, bW, y, aJ, aK, bX, bY, bZ, j int32
	var e, f, b0 int32
	g = 0
	z = -1
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		j = z
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aL - 1000 {
	case 0, 1, 2, 3, 7:
		goto r
	case 4:
		at = 34
		goto k
	case 5, 9, 10, 11:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	default:
		e = g
		f = l2
	}
c:
	if l2 != 0 {
		goto v
	}
	if f == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn5850(m, f)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b
	return 1717
b:
	m.StepsLeft = b
	return j
l:
	aJ = 1717
	aK = 0
	m.StepsLeft = b - 1
	Fn5858(m, d, aJ, ab, l0, 8926828, aa, y, aK, aK)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if y == 0 {
		j = aJ
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	bV = Fn5072(m, aI, 8915154)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	y = bV
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	e = g
	f = l2
	goto c
n:
	j = -1
	goto b
x:
	m.StepsLeft = b - 1
	Fn5850(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto n
u:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = 8637993
	if G == az {
		goto y
	}
	if G == 0 {
		goto z
	}
	H = G
	I = az
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aA != bO {
		goto B
	}
	aB = 1
	if aA != 0 {
		H = H + aB
		I = I + aB
		goto A
	}
	v = 1
f:
	if v != 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = 8706950
	if J == aC {
		goto D
	}
	if J == 0 {
		goto E
	}
	K = J
	L = aC
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aD != bP {
		goto G
	}
	aE = 1
	if aD != 0 {
		K = K + aE
		L = L + aE
		goto F
	}
	w = 1
g:
	if w != 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = 8653246
	if N == aF {
		goto I
	}
	if N == 0 {
		goto J
	}
	O = N
	P = aF
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aG != bQ {
		goto L
	}
	aH = 1
	if aG != 0 {
		O = O + aH
		P = P + aH
		goto K
	}
	x = 1
h:
	if x != 0 {
		goto M
	}
	if l2 == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = 0
	m.StepsLeft = b - 1
	Fn5858(m, l2, 1717, bR, l1, 8718742, bS, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto d
k:
	m.StepsLeft = b - 1
	bF = Fn6019(m, at)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = 0
	m.StepsLeft = b - 1
	au = Fn6028(m, bF, bH, l0+32, F, F, 1, F)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if au == 0 {
		e = g
		f = l2
		goto c
	}
	if au < 0 {
		goto N
	}
	if l2 == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = av - 1000
	if uint32(aw) <= 11 {
		goto O
	}
	ax = 8526006
P:
	if av == 1004 {
		goto Q
	}
	ay = 8536286
R:
	m.StepsLeft = b - 1
	Fn5858(m, l2, 1717, bK, l1, 8927076, bL, ax, ay, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
s:
	at = 33
	goto k
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = 0
	bf = m.G0
	p = bf - 16
	m.G0 = p
	if ah == l {
		i = l
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	c = m.T0[bg].(func(*base.Module, int32) int32)(m, 88)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if c == 0 {
		i = l
		goto i
	}
	base.MemoryFill(m, c, int32(0), int32(88))
	m.StepsLeft = b - 1
	q = Fn5058(m, ah)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bl = Fn18585(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	r = Fn5092(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	if r == 0 {
		u = l
		goto j
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	m.StepsLeft = b - 1
	Fn5093(m, c, ai)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bo == 124 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ak = s
	al = br
U:
	if al == 0 {
		goto o
	}
	am = ak
V:
	an = 1450
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = 8475988
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	h = 0
	m.StepsLeft = b - 1
	bs = Fn5530(m, h, h, h, h, h, 14, an, 3, h, ap, ao, h, am-ao, 8964781, p)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if 0 <= bs {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	t = 0
	m.StepsLeft = b - 1
	Fn5520(m, t, t, t, 14, t)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
o:
	aq = 0
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bv != 0 {
		u = aq
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(ar))) = 2
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if by != 0 {
		u = aq
		goto j
	}
	m.StepsLeft = b - 1
	bz = Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	u = bz
j:
	m.StepsLeft = b - 1
	Fn5096(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	i = u
i:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	if i != 0 {
		goto W
	}
	as = 1756
X:
	if base.B2i32(l2 == 0)|i != 0 {
		e = as
		f = l2
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = 0
	m.StepsLeft = b - 1
	Fn5858(m, l2, 1756, bC, l1, 8572982, bD, E, E, E)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1756
r:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aM == 1 {
		n = l1
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if S != 0 {
		n = S
		goto p
	}
	m.StepsLeft = b - 1
	Fn5856(m, l2, 8452392, 8663864)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
p:
	if l2 == 0 {
		goto Y
	}
	d = l2
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = l0 + 32
	V = 1
	m.StepsLeft = b - 1
	W = Fn5857(m, d, aP, n, aQ, U, V, V, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if W != 0 {
		goto aa
	}
	if l2 == 0 {
		e = g
		f = d
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a5 != 0 {
		e = g
		f = d
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn5058(m, 8951758)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn5072(m, a6, 8722790)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn5072(m, a8, 8987272)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bb - 1 {
	case 0:
		goto ab
	case 1:
		af = 1818
		goto q
	default:
	}
ac:
	ag = 0
	if A == ag {
		j = ag
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
Y:
	m.StepsLeft = b - 1
	T = Fn5849(m, 8903496)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if T == 0 {
		j = z
		goto b
	}
	d = T
	goto Z
aa:
	if W < 0 {
		goto ad
	}
	if l2 == 0 {
		goto ae
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+112))
	if ac == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	aY = Fn5058(m, 8389500)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn5072(m, aY, ac)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn5072(m, a0, 8389331)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if o == 0 {
		aI = ae
		goto m
	}
	m.StepsLeft = b - 1
	a3 = Fn5072(m, ae, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	y = a3
	goto l
ad:
	if l2 == 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = aU - 1000
	if uint32(X) <= 11 {
		goto ag
	}
	Y = 8526006
ah:
	Z = 0
	m.StepsLeft = b - 1
	Fn5858(m, d, 3069, aS, 0, 8663952, aT, Y, Z, Z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto n
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[21])))
	Y = aV
	goto ah
ae:
	e = 1717
	f = d
	goto c
af:
	if o == 0 {
		goto ai
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn5858(m, d, 1717, ab, l0, 8926828, aa, o, ad, ad)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto d
ai:
	aI = 0
	goto m
q:
	k = 0
	m.StepsLeft = b - 1
	Fn5859(m, d, 2, af, k, k, A, 8452392, k, k, k)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto ac
ab:
	af = 3069
	goto q
S:
	bj = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	i = l
	goto i
T:
	C = s
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bp != 0 {
		am = C
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 1
	m.StepsLeft = b - 1
	Fn5093(m, c, B)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj == 124 {
		C = D
		goto aj
	}
	ak = D
	al = aj
	goto U
W:
	as = 0
	goto X
N:
	if l2 == 0 {
		j = z
		goto b
	}
	m.StepsLeft = b - 1
	Fn5856(m, l2, 8452392, 8642338)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
O:
	bM = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[21])))
	ax = bM
	goto P
Q:
	ay = 8536232
	goto R
y:
	v = 1
	goto f
z:
	v = 0
	goto f
B:
	v = 0
	goto f
C:
	R = 1
	goto e
D:
	w = 1
	goto g
E:
	w = 0
	goto g
G:
	w = 0
	goto g
H:
	R = 2
	goto e
I:
	x = 1
	goto h
J:
	x = 0
	goto h
L:
	x = 0
	goto h
M:
	R = 3
	goto e
v:
	m.StepsLeft = b
	return e
w:
	m.StepsLeft = b
	return e
}
func Fn6145(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, d, j, aW, aX, aY, aZ, a0, a1, g, q, a2, a3, a4, W, a5 int32
	var a6, a7, a8, k, D, a9, ba, l, bb, bc, bd, be, bf, bg, h, E int32
	var X, F, e, G, Y, Z, aa, ab, H, n, ac, ad, I, ae, af, ag int32
	var bh, ah, J, ai, aj, ak, al, bi, r, bj, bk, am, an, i, s, bl int32
	var bm, bn, ao, c, K, ap, bo, bp, bq, aq, t, u, L, v, ar, br int32
	var bs, bt, bu, bv, bw, f, N, bx, by, as, bz, bA, bB, bC, at, au int32
	var O, bD, av, aw, bE, bF, bG, bH, bI, bJ, w, ax, ay, P, az, aA int32
	var Q, aB, aC, aD, x, bK, aE, y, R, aF, bL, aG, aH, z, aI, S int32
	var aJ, aK, o, aL, p, aM, aN, bM, A, B, bN, aO, C, aP, aQ, T int32
	var aR, aS, bO, bP, aT, U, aU, V, bQ int32
	_, _, _, _, _, _, _ = aZ, a7, be, bo, bu, bB, bN
	aV = m.G0
	d = aV - 32
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+52)))
	if aW&64 != 0 {
		g = j
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 249 < aX-aY {
		g = j
		goto g
	}
	m.StepsLeft = b - 1
	aZ = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = a1
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a2 == 60 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn6054(m, l0, 74, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
h:
	m.G0 = d + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
p:
	W = 2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q + W
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a5 + W
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if a6 == 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+52)))
	if bb&64 != 0 {
		h = l
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if 249 < bc-bd {
		h = l
		goto i
	}
	m.StepsLeft = b - 1
	be = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = bg
i:
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if X == 0 {
		goto b
	}
	F = D
	e = E + 1
	G = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if Y == G&255 {
		goto u
	}
	if base.B2i32(G&255 != 58)|Y != 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ab != 0 {
		goto v
	}
	af = e
	ag = k
w:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = 0
	J = af
	ai = bh
x:
	if ai&255 != 0 {
		goto b
	}
	aj = ah & 255
	ak = aj - 9
	if int32(1)<<(uint(ak)%32)&8388627 != 0 {
		goto y
	}
	al = 0
z:
	if al|base.B2i32(aj == 62) != 0 {
		goto A
	}
b:
	m.StepsLeft = b - 1
	Fn6167(m, d+16, l0, d+24)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r != 0 {
		goto B
	}
	i = 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+52)))
	if bl&64 != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if 249 < bm-bn {
		goto j
	}
	ao = 0
C:
	c = s
	K = ao
	ap = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = aq
	u = ap
	L = aq
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if v == 32 {
		goto d
	}
	if 2 <= uint32((v-9)&255) {
		goto F
	}
	if v != 10 {
		goto d
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = br + ar
G:
	aT = u + 1
	if aT < u {
		goto H
	}
	U = aT
I:
	aU = 1
	V = t + aU
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bQ != 0 {
		t = V
		u = U
		L = L + aU
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	K = 0
	ap = U
	goto k
n:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if a3 == 47 {
		goto p
	}
	goto o
q:
	m.StepsLeft = b - 1
	a7 = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	a9 = Fn6138(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	i = a9
	goto c
B:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if D == bk {
		goto J
	}
	am = r
K:
	if r == k {
		goto L
	}
	an = r
M:
	i = an
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	bj = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bj + (J - E)
	i = 1
	goto c
u:
	Z = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aa != 0 {
		F = F + Z
		e = e + Z
		G = aa
		goto t
	}
	goto b
N:
	ah = H
	J = e + n
	ai = ac
	goto x
v:
	H = ab
	n = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n+k))))
	if ac != H&255 {
		goto N
	}
	ad = 1
	I = n + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e+n+ad))))
	if ae != 0 {
		H = ae
		n = I
		goto O
	}
	af = e + I
	ag = I + k
	goto w
y:
	al = base.B2i32(uint32(ak) <= 23)
	goto z
J:
	am = 1
	goto K
L:
	an = am
	goto M
j:
	ao = 1
	goto C
D:
	m.StepsLeft = b - 1
	bo = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = bq
	K = 1
	goto k
d:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bP + 1
	goto G
P:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	if u < 5 {
		f = c
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if bs&64 != 0 {
		f = c
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < bt-L {
		f = c
		goto e
	}
	m.StepsLeft = b - 1
	bu = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = bw
e:
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bx != 62 {
		goto Q
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N + as
	bz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bz + as
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if bA != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bB = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
l:
	if i != 1 {
		goto R
	}
S:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+120))
	if aw == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bE != 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32, int32, int32, int32))(m, bF, bG, bH, bI)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if 0 < w {
		goto T
	}
U:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Q == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	aC = aB - Q
	if 0 < Q {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = aC
	goto h
F:
	if v != 13 {
		goto P
	}
	goto d
Q:
	m.StepsLeft = b - 1
	Fn6054(m, l0, 73, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto l
R:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 0 {
		goto X
	}
	O = 8680015
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 76, 3, at, O, 0, au, 8963955, d)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto S
X:
	O = i
	goto Y
T:
	ax = 1
	ay = w - ax
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = ay
	P = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	az = 2
	*(*int32)(unsafe.Add(a, uint32(P+ay<<(uint(az)%32)))) = -1
	if w == ax {
		goto Z
	}
	aA = P + w<<(uint(az)%32) - 8
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aA
	goto U
Z:
	aA = P
	goto aa
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	aE = aB
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = aE - 1
	R = bK + y*20
	aF = *(*int32)(unsafe.Add(a, uint32(aD+y<<3)))
	if aF == 0 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aI = aH & (z - 1)
	S = aG + aI<<3
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if aJ == 0 {
		goto ad
	}
	aK = aJ
	o = S
	aL = aI
	p = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aM == 2147483647 {
		goto af
	}
	if aK != aH {
		A = p
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aD+aM<<3)))
	if bM == aF {
		aS = o
		goto ag
	}
	A = p
m:
	B = aL + 1
	bN = base.B2i32(B == z)
	if B == z {
		goto ah
	}
	aO = B
ai:
	if B == z {
		goto aj
	}
	C = o + 8
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP != 0 {
		aK = aP
		o = C
		aL = aO
		p = A
		goto ae
	}
	aQ = C
	T = A
al:
	if T != 0 {
		goto am
	}
	aR = aQ
an:
	aS = aR
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bO
ao:
	if aC < y {
		aE = y
		goto ab
	}
	goto W
ac:
	bL = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bL
	goto ao
ad:
	aQ = S
	T = 0
	goto al
af:
	if p != 0 {
		goto ap
	}
	aN = o
aq:
	A = aN
	goto m
ap:
	aN = p
	goto aq
ah:
	aO = 0
	goto ai
aj:
	C = aG
	goto ak
am:
	aR = T
	goto an
H:
	U = 2147483647
	goto I
}
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, eS, q, eT, ad, ae, af, eU, cn, eV, ag, z, co, cp, cq, ah int32
	var cr, cs, ai, aj, ct, cu, ak, al, cv, am, an, cw, ao, ap, cx, cy int32
	var cz, cA, cB, cC, cD, cE, eW, aq, cF, cG, ar, cH, as, at, cI, au int32
	var av, cJ, aw, ax, cK, cL, A, eX, eY, eZ, e0, e1, e2, B, e3, C int32
	var e4, d, e5, f, e6, e7, g, e8, e9, fa, cM, ay, fb, az, aA, D int32
	var cN, aB, r, E, F, s, aC, cO, cP, i, fc, G, cQ, fd, cR, fe int32
	var cS, ff, fg, fh, cT, fi, fj, fk, aD, aE, aF, fl, cU, fm, aG, H int32
	var cV, cW, cX, aH, cY, cZ, aI, aJ, c0, c1, aK, aL, c2, aM, aN, c3 int32
	var aO, aP, c4, c5, c6, c7, c8, c9, da, db, fn, aQ, dc, dd, aR, de int32
	var aS, aT, df, aU, aV, dg, aW, aX, dh, di, aY, aZ, a0, a1, fo, dj int32
	var fp, a2, I, dk, dl, dm, a3, dn, do, a4, a5, dp, dq, a6, a7, dr int32
	var a8, a9, ds, ba, bb, dt, du, dv, dw, dx, dy, dz, dA, fq, bc, dB int32
	var dC, bd, dD, be, bf, dE, bg, bh, dF, bi, bj, dG, dH, bk, c, fr int32
	var fs, dI, bl, dJ, ft, fu, bm, dK, fv, fw, dL, fx, dM, dN, bn, fy int32
	var J, h, j, k, K, t, e, L, N, O, u, P, dO, dP, dQ, fz int32
	var dR, bo, bp, bq, dS, dT, dU, br, bs, dV, bt, dW, dX, fA, fB, bu int32
	var dY, dZ, d0, d1, d2, bv, d3, fC, d4, d5, v, fD, fE, bw, l, w int32
	var x, bx, by, bz, y, bA, bB, d6, n, d7, bC, fF, d8, fG, bD, fH int32
	var d9, fI, Q, ea, fJ, fK, eb, fL, fM, bE, ec, R, ed, fN, fO, ee int32
	var fP, fQ, bF, ef, bG, bH, eg, S, eh, ei, bI, ej, bJ, bK, ek, bL int32
	var bM, el, bN, bO, em, en, eo, fR, ep, bP, fS, T, bQ, U, bR, eq int32
	var bS, er, fT, fU, bT, bU, es, bV, fV, fW, bW, fX, fY, et, eu, ev int32
	var fZ, ew, bX, f0, V, bY, W, bZ, ex, b0, ey, f1, f2, b1, b2, ez int32
	var b3, f3, f4, b4, f5, f6, eA, eB, X, f7, Y, b5, f8, eC, b6, eD int32
	var f9, ga, eE, gb, eF, b7, gc, Z, b8, aa, b9, eG, ca, eH, gd, ge int32
	var cb, cc, eI, cd, gf, gg, ce, gh, gi, eJ, eK, gj, gk, o, eL, gl int32
	var eM, cf, gm, ab, cg, ac, ch, eN, ci, eO, gn, gp, cj, ck, eP, cl int32
	var gq, gr, cm, gs, gt, eQ, eR int32
	_ = fx
	p = 0
	m.StepsLeft = b - 1
	Fn6432(m, l3)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn6434(m, l3)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if q == 0 {
		o = p
		goto c
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = ae - 1
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if eU&4 != 0 {
		goto A
	}
	if ae == 0 {
		goto B
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(eW+af<<2)))
	cF = 0
	cG = 16
	ar = int32(uint32(aq) >> (uint(cG) % 32))
	if ar != 0 {
		goto C
	}
	cH = cF
D:
	if ar != 0 {
		goto E
	}
	as = aq
F:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto G
	}
	cI = 0
H:
	if at != 0 {
		goto I
	}
	au = as
J:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto K
	}
	cJ = 0
L:
	if av != 0 {
		goto M
	}
	aw = au
N:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto O
	}
	cK = 0
P:
	if ax != 0 {
		goto Q
	}
	cL = aw
R:
	A = af<<5 | base.B2i32(aq != cF) | cH | cI | cJ | cK + base.B2i32(1 < uint32(cL))
d:
	if A < 2 {
		o = p
		goto c
	}
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eX = Fn6907(m, q, A-1, -1, 0, l3)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX == 0 {
		o = p
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if eZ == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	e0 = Fn6924(m, l0, l1, q, l2, l3)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		o = p
		goto c
	}
	m.StepsLeft = b - 1
	Fn6432(m, l3)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn6434(m, l3)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn6434(m, l3)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6434(m, l3)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6434(m, l3)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	e7 = m.G0
	g = e7 - 32
	m.G0 = g
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e8 <= 0 {
		goto T
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	cM = fa & 1
U:
	if cM == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ay <= 0 {
		goto V
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = ay
	aA = 0
	D = ay << 5
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = az - 1
	aB = *(*int32)(unsafe.Add(a, uint32(fb+cN<<2)))
	if aB != 0 {
		goto X
	}
	i = aA
Y:
	if 1 < az {
		az = cN
		aA = i
		D = D - 32
		goto W
	}
	if i <= 0 {
		G = i
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(661 < fc)|base.B2i32(5 < uint32(i)) != 0 {
		goto e
	}
	G = i
f:
	cQ = -1
	*(*int32)(unsafe.Add(a, uint32(g+G<<2))) = cQ
	if G != cQ {
		goto Z
	}
e:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cR = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, cR, 8709300)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cS = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 106, cS, cS)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cT = cR
aa:
	m.G0 = g + 32
	if cT == 0 {
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fi == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fj = Fn6501(m, f, l2)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		goto b
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = aE - 1
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if fl&4 != 0 {
		goto ab
	}
	if aE == 0 {
		goto ac
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(fn+aF<<2)))
	dc = 0
	dd = 16
	aR = int32(uint32(aQ) >> (uint(dd) % 32))
	if aR != 0 {
		goto ad
	}
	de = dc
ae:
	if aR != 0 {
		goto af
	}
	aS = aQ
ag:
	aT = int32(uint32(aS) >> 8)
	if aT != 0 {
		goto ah
	}
	df = 0
ai:
	if aT != 0 {
		goto aj
	}
	aU = aS
ak:
	aV = int32(uint32(aU) >> 4)
	if aV != 0 {
		goto al
	}
	dg = 0
am:
	if aV != 0 {
		goto an
	}
	aW = aU
ao:
	aX = int32(uint32(aW) >> 2)
	if aX != 0 {
		goto ap
	}
	dh = 0
aq:
	if aX != 0 {
		goto ar
	}
	di = aW
as:
	aY = aF<<5 | base.B2i32(aQ != dc) | de | df | dg | dh + base.B2i32(1 < uint32(di))
g:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = a0 - 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if fo&4 != 0 {
		goto at
	}
	if a0 == 0 {
		goto au
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(fq+a1<<2)))
	dB = 0
	dC = 16
	bd = int32(uint32(bc) >> (uint(dC) % 32))
	if bd != 0 {
		goto av
	}
	dD = dB
aw:
	if bd != 0 {
		goto ax
	}
	be = bc
ay:
	bf = int32(uint32(be) >> 8)
	if bf != 0 {
		goto az
	}
	dE = 0
aA:
	if bf != 0 {
		goto aB
	}
	bg = be
aC:
	bh = int32(uint32(bg) >> 4)
	if bh != 0 {
		goto aD
	}
	dF = 0
aE:
	if bh != 0 {
		goto aF
	}
	bi = bg
aG:
	bj = int32(uint32(bi) >> 2)
	if bj != 0 {
		goto aH
	}
	dG = 0
aI:
	if bj != 0 {
		goto aJ
	}
	dH = bi
aK:
	bk = a1<<5 | base.B2i32(bc != dB) | dD | dE | dF | dG + base.B2i32(1 < uint32(dH))
h:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	fr = Fn6502(m, d, c)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr == 0 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c <= bl {
		goto i
	}
	dJ = (c - bl) << 2
	if dJ == 0 {
		goto i
	}
	base.MemoryFill(m, dI+bl<<2, int32(0), dJ)
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	m.StepsLeft = b - 1
	ft = Fn6502(m, B, c)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	if c < 2 {
		goto j
	}
	dK = c<<2 - 4
	if dK == 0 {
		goto j
	}
	base.MemoryFill(m, bm+4, int32(0), dK)
j:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	m.StepsLeft = b - 1
	fv = Fn6502(m, C, c)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv == 0 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	fx = base.B2i32(c <= 0)
	if c <= 0 {
		goto k
	}
	dM = c << 2
	if dM == 0 {
		goto k
	}
	base.MemoryFill(m, dL, int32(0), dM)
k:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	dN = 1
	bn = c - dN
	fy = *(*int32)(unsafe.Add(a, uint32(f)))
	J = aY
	h = dI
	j = bm
	k = bk
	K = dL
	t = d
	e = B
	L = f
	N = fy
	O = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto m
	}
	u = J
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P&1 == 0 {
		goto aM
	}
	if 32 < u {
		v = u
		goto aN
	}
	d4 = u
	d5 = P
aO:
	switch d5 {
	case 0:
		goto b
	case 1:
		goto aP
	default:
		v = d4
	}
aN:
	if k <= v {
		goto aQ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(t)))
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = k
	l = N
	w = K
	x = fE
	bx = L
	by = O
	bz = t
	y = fD
	bA = e
	bB = v
aR:
	if c <= 0 {
		goto n
	}
	if bn == 0 {
		goto aS
	}
	d6 = 0
	n = d6
	d7 = d6
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = l + n
	fF = *(*int32)(unsafe.Add(a, uint32(bC)))
	d8 = n + y
	fG = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = fF ^ fG
	bD = n + w
	fH = *(*int32)(unsafe.Add(a, uint32(bD)))
	d9 = n + x
	fI = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = fH ^ fI
	Q = 4
	ea = bC + Q
	fJ = *(*int32)(unsafe.Add(a, uint32(ea)))
	fK = *(*int32)(unsafe.Add(a, uint32(d8+Q)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = fJ ^ fK
	eb = bD + Q
	fL = *(*int32)(unsafe.Add(a, uint32(eb)))
	fM = *(*int32)(unsafe.Add(a, uint32(d9+Q)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = fL ^ fM
	bE = d7 + 2
	if c&2147483646 != bE {
		n = n + 8
		d7 = bE
		goto aT
	}
	if c&dN == 0 {
		goto n
	}
	ec = bE
aU:
	R = ec << 2
	ed = l + R
	fN = *(*int32)(unsafe.Add(a, uint32(ed)))
	fO = *(*int32)(unsafe.Add(a, uint32(R+y)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = fN ^ fO
	ee = w + R
	fP = *(*int32)(unsafe.Add(a, uint32(ee)))
	fQ = *(*int32)(unsafe.Add(a, uint32(R+x)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = fP ^ fQ
n:
	if v != k {
		J = bw
		h = l
		j = w
		k = bB
		K = x
		t = bx
		e = by
		L = bz
		N = y
		O = bA
		goto l
	}
	bF = base.I32_div_s(bw-1, int32(32))
	ef = (bF ^ -1) << 5
	bG = l + bF<<2
	bH = bF
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = ef + 32
	S = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == 0 {
		goto aW
	}
	if S == 0 {
		ef = eg
		bG = bG - 4
		bH = bH - 1
		goto aV
	}
aW:
	eh = 0
	ei = 16
	bI = int32(uint32(S) >> (uint(ei) % 32))
	if bI != 0 {
		goto aX
	}
	ej = eh
aY:
	if bI != 0 {
		goto aZ
	}
	bJ = S
a0:
	bK = int32(uint32(bJ) >> 8)
	if bK != 0 {
		goto a1
	}
	ek = 0
a2:
	if bK != 0 {
		goto a3
	}
	bL = bJ
a4:
	bM = int32(uint32(bL) >> 4)
	if bM != 0 {
		goto a5
	}
	el = 0
a6:
	if bM != 0 {
		goto a7
	}
	bN = bL
a8:
	bO = int32(uint32(bN) >> 2)
	if bO != 0 {
		goto a9
	}
	em = 0
ba:
	if bO != 0 {
		goto bb
	}
	en = bN
bc:
	J = base.B2i32(S != eh) | ej | ek | el | em + base.B2i32(1 < uint32(en)) - eg
	h = l
	j = w
	k = bB
	K = x
	t = bx
	e = by
	L = bz
	N = y
	O = bA
	goto l
a:
	m.StepsLeft = b
	return 0
c:
	if l3 != 0 {
		goto bd
	}
o:
	m.StepsLeft = b
	return o
A:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < cn {
		goto be
	}
	cD = ad
bf:
	if ae != 0 {
		goto bg
	}
	cE = 0
bh:
	A = cE
	goto d
be:
	eV = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = eV
	z = af
	co = ad
	cp = cn
	cq = ad
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto bj
	}
	ah = -1
bk:
	cr = 0
	cs = 16
	ai = *(*int32)(unsafe.Add(a, uint32(ag)))
	aj = int32(uint32(ai) >> (uint(cs) % 32))
	if aj != 0 {
		goto bl
	}
	ct = cr
bm:
	cu = 0
	if aj != 0 {
		goto bn
	}
	ak = ai
bo:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto bp
	}
	cv = cu
bq:
	if al != 0 {
		goto br
	}
	am = ak
bs:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto bt
	}
	cw = 0
bu:
	if an != 0 {
		goto bv
	}
	ao = am
bw:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto bx
	}
	cx = 0
by:
	if ap != 0 {
		goto bz
	}
	cy = ao
bA:
	if z != 0 {
		goto bB
	}
	cz = ct | base.B2i32(ai != cu) | cv | cw | cx + base.B2i32(1 < uint32(cy))
bC:
	cA = (ah^-1)&32 + co + cz
	cB = 1
	cC = cp - cB
	if cC != 0 {
		ag = ag + 4
		z = z - cB
		co = cA
		cp = cC
		cq = ah
		goto bi
	}
	cD = cA
	goto bf
bj:
	ah = cq
	goto bk
bl:
	ct = cs
	goto bm
bn:
	ak = aj
	goto bo
bp:
	cv = 8
	goto bq
br:
	am = al
	goto bs
bt:
	cw = 4
	goto bu
bv:
	ao = an
	goto bw
bx:
	cx = 2
	goto by
bz:
	cy = ap
	goto bA
bB:
	cz = cr
	goto bC
bg:
	cE = cD
	goto bh
B:
	A = 0
	goto d
C:
	cH = cG
	goto D
E:
	as = ar
	goto F
G:
	cI = 8
	goto H
I:
	au = at
	goto J
K:
	cJ = 4
	goto L
M:
	aw = av
	goto N
O:
	cK = 2
	goto P
Q:
	cL = ax
	goto R
aP:
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < X {
		goto bD
	}
	eD = X
bE:
	if eD == 0 {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	f9 = Fn6501(m, l0, e)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if l3 != 0 {
		goto bH
	}
p:
	if f9 == 0 {
		o = p
		goto c
	}
	m.StepsLeft = b - 1
	gj = Fn6924(m, l0, l0, q, l2, l3)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	o = base.B2i32(gj != 0)
	goto c
b:
	if l3 != 0 {
		goto bI
	}
q:
	if l3 != 0 {
		goto bJ
	}
r:
	m.StepsLeft = b
	return 0
Z:
	m.StepsLeft = b - 1
	fg = Fn6920(m, d, l0, g)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cT = fg
	goto aa
T:
	cM = 0
	goto U
V:
	G = 0
	goto f
X:
	r = aA
	E = -2147483648
	F = 32
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E&aB != 0 {
		goto bL
	}
	s = r
bM:
	if int32(uint32(E)>>1)&aB != 0 {
		goto bN
	}
	aC = s
bO:
	cO = 2
	cP = F - cO
	if cP != 0 {
		r = aC
		E = int32(uint32(E) >> (uint(cO) % 32))
		F = cP
		goto bK
	}
	i = aC
	goto Y
bL:
	if r <= 5 {
		goto bP
	}
bQ:
	s = r + 1
	goto bM
bP:
	*(*int32)(unsafe.Add(a, uint32(g+r<<2))) = D + F - 33
	goto bQ
bN:
	if s <= 5 {
		goto bR
	}
bS:
	aC = s + 1
	goto bO
bR:
	*(*int32)(unsafe.Add(a, uint32(g+s<<2))) = D + F - 34
	goto bS
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cU {
		goto bT
	}
	da = aD
bU:
	if aE != 0 {
		goto bV
	}
	db = 0
bW:
	aY = db
	goto g
bT:
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = fm
	H = aF
	cV = aD
	cW = cU
	cX = aD
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto bY
	}
	aH = -1
bZ:
	cY = 0
	cZ = 16
	aI = *(*int32)(unsafe.Add(a, uint32(aG)))
	aJ = int32(uint32(aI) >> (uint(cZ) % 32))
	if aJ != 0 {
		goto b0
	}
	c0 = cY
b1:
	c1 = 0
	if aJ != 0 {
		goto b2
	}
	aK = aI
b3:
	aL = int32(uint32(aK) >> 8)
	if aL != 0 {
		goto b4
	}
	c2 = c1
b5:
	if aL != 0 {
		goto b6
	}
	aM = aK
b7:
	aN = int32(uint32(aM) >> 4)
	if aN != 0 {
		goto b8
	}
	c3 = 0
b9:
	if aN != 0 {
		goto ca
	}
	aO = aM
cb:
	aP = int32(uint32(aO) >> 2)
	if aP != 0 {
		goto cc
	}
	c4 = 0
cd:
	if aP != 0 {
		goto ce
	}
	c5 = aO
cf:
	if H != 0 {
		goto cg
	}
	c6 = c0 | base.B2i32(aI != c1) | c2 | c3 | c4 + base.B2i32(1 < uint32(c5))
ch:
	c7 = (aH^-1)&32 + cV + c6
	c8 = 1
	c9 = cW - c8
	if c9 != 0 {
		aG = aG + 4
		H = H - c8
		cV = c7
		cW = c9
		cX = aH
		goto bX
	}
	da = c7
	goto bU
bY:
	aH = cX
	goto bZ
b0:
	c0 = cZ
	goto b1
b2:
	aK = aJ
	goto b3
b4:
	c2 = 8
	goto b5
b6:
	aM = aL
	goto b7
b8:
	c3 = 4
	goto b9
ca:
	aO = aN
	goto cb
cc:
	c4 = 2
	goto cd
ce:
	c5 = aP
	goto cf
cg:
	c6 = cY
	goto ch
bV:
	db = da
	goto bW
ac:
	aY = 0
	goto g
ad:
	de = dd
	goto ae
af:
	aS = aR
	goto ag
ah:
	df = 8
	goto ai
aj:
	aU = aT
	goto ak
al:
	dg = 4
	goto am
an:
	aW = aV
	goto ao
ap:
	dh = 2
	goto aq
ar:
	di = aX
	goto as
at:
	dj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < dj {
		goto ci
	}
	dz = aZ
cj:
	if a0 != 0 {
		goto ck
	}
	dA = 0
cl:
	bk = dA
	goto h
ci:
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = fp
	I = a1
	dk = aZ
	dl = dj
	dm = aZ
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto cn
	}
	a3 = -1
co:
	dn = 0
	do = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a5 = int32(uint32(a4) >> (uint(do) % 32))
	if a5 != 0 {
		goto cp
	}
	dp = dn
cq:
	dq = 0
	if a5 != 0 {
		goto cr
	}
	a6 = a4
cs:
	a7 = int32(uint32(a6) >> 8)
	if a7 != 0 {
		goto ct
	}
	dr = dq
cu:
	if a7 != 0 {
		goto cv
	}
	a8 = a6
cw:
	a9 = int32(uint32(a8) >> 4)
	if a9 != 0 {
		goto cx
	}
	ds = 0
cy:
	if a9 != 0 {
		goto cz
	}
	ba = a8
cA:
	bb = int32(uint32(ba) >> 2)
	if bb != 0 {
		goto cB
	}
	dt = 0
cC:
	if bb != 0 {
		goto cD
	}
	du = ba
cE:
	if I != 0 {
		goto cF
	}
	dv = dp | base.B2i32(a4 != dq) | dr | ds | dt + base.B2i32(1 < uint32(du))
cG:
	dw = (a3^-1)&32 + dk + dv
	dx = 1
	dy = dl - dx
	if dy != 0 {
		a2 = a2 + 4
		I = I - dx
		dk = dw
		dl = dy
		dm = a3
		goto cm
	}
	dz = dw
	goto cj
cn:
	a3 = dm
	goto co
cp:
	dp = do
	goto cq
cr:
	a6 = a5
	goto cs
ct:
	dr = 8
	goto cu
cv:
	a8 = a7
	goto cw
cx:
	ds = 4
	goto cy
cz:
	ba = a9
	goto cA
cB:
	dt = 2
	goto cC
cD:
	du = bb
	goto cE
cF:
	dv = dn
	goto cG
ck:
	dA = dz
	goto cl
au:
	bk = 0
	goto h
av:
	dD = dC
	goto aw
ax:
	be = bd
	goto ay
az:
	dE = 8
	goto aA
aB:
	bg = bf
	goto aC
aD:
	dF = 4
	goto aE
aF:
	bi = bh
	goto aG
aH:
	dG = 2
	goto aI
aJ:
	dH = bj
	goto aK
m:
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	d4 = 0
	d5 = fC
	goto aO
aM:
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	dP = 0 - dO&1
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	fz = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = dP&fz ^ dO
	if 2 <= c {
		goto cH
	}
	dZ = dR
	d0 = P
	d1 = 0
cI:
	d2 = d1 << 2
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(h+d2))) = int32(uint32(d0) >> (uint(bv) % 32))
	*(*int32)(unsafe.Add(a, uint32(d2+j))) = int32(uint32(dZ) >> (uint(bv) % 32))
	d3 = u - bv
	if d3 != 0 {
		u = d3
		goto aL
	}
	goto m
cH:
	bo = j
	bp = h
	bq = dQ + 4
	dS = dR
	dT = P
	dU = bn
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 1
	bs = 4
	dV = bp + bs
	bt = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = 31
	*(*int32)(unsafe.Add(a, uint32(bp))) = int32(uint32(dT)>>(uint(br)%32)) | bt<<(uint(dW)%32)
	dX = bo + bs
	fA = *(*int32)(unsafe.Add(a, uint32(dX)))
	fB = *(*int32)(unsafe.Add(a, uint32(bq)))
	bu = fA ^ fB&dP
	*(*int32)(unsafe.Add(a, uint32(bo))) = bu<<(uint(dW)%32) | int32(uint32(dS)>>(uint(br)%32))
	dY = dU - br
	if dY != 0 {
		bo = dX
		bp = dV
		bq = bq + bs
		dS = bu
		dT = bt
		dU = dY
		goto cJ
	}
	dZ = bu
	d0 = bt
	d1 = bn
	goto cI
aQ:
	bw = v
	l = h
	w = j
	x = K
	bx = t
	by = e
	bz = L
	y = N
	bA = O
	bB = k
	goto aR
aS:
	ec = 0
	goto aU
aX:
	ej = ei
	goto aY
aZ:
	bJ = bI
	goto a0
a1:
	ek = 8
	goto a2
a3:
	bL = bK
	goto a4
a5:
	el = 4
	goto a6
a7:
	bN = bM
	goto a8
a9:
	em = 2
	goto ba
bb:
	en = bO
	goto bc
bI:
	eo = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eo != 0 {
		goto cK
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ep = fR - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ep
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	T = *(*int32)(unsafe.Add(a, uint32(fS+ep<<2)))
	if uint32(bP) <= uint32(T) {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	U = bP - T
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bQ - U
	bR = 1
	eq = (bQ - bR) & 15
	if U&bR == 0 {
		bT = U
		bU = eq
		goto t
	}
	bS = 1
	er = U - bS
	if bQ&15 != bS {
		bT = er
		bU = eq - bS
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fU
	bT = er
	bU = 15
t:
	if bP == T+bR {
		goto s
	}
	es = bT
	bV = bU
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bV == 0 {
		goto cM
	}
	bW = bV - 1
cN:
	if bW != 0 {
		goto cO
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fY
	et = 15
cP:
	eu = es - 2
	if eu != 0 {
		es = eu
		bV = et
		goto cL
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = T
	goto q
cK:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eo - 1
	goto q
cM:
	fV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fW
	bW = 15
	goto cN
cO:
	et = bW - 1
	goto cP
bJ:
	ev = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if ev != 0 {
		goto cQ
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ew = fZ - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ew
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	f0 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	V = *(*int32)(unsafe.Add(a, uint32(f0+ew<<2)))
	if uint32(bX) <= uint32(V) {
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	W = bX - V
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bY - W
	bZ = 1
	ex = (bY - bZ) & 15
	if W&bZ == 0 {
		b1 = W
		b2 = ex
		goto v
	}
	b0 = 1
	ey = W - b0
	if bY&15 != b0 {
		b1 = ey
		b2 = ex - b0
		goto v
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f2
	b1 = ey
	b2 = 15
v:
	if bX == V+bZ {
		goto u
	}
	ez = b1
	b3 = b2
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 == 0 {
		goto cS
	}
	b4 = b3 - 1
cT:
	if b4 != 0 {
		goto cU
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f6
	eA = 15
cV:
	eB = ez - 2
	if eB != 0 {
		ez = eB
		b3 = eA
		goto cR
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = V
	goto r
cQ:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = ev - 1
	goto r
cS:
	f3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f4
	b4 = 15
	goto cT
cU:
	eA = b4 - 1
	goto cV
bD:
	f7 = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = X
	b5 = f7 + X<<2 - 4
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if f8 != 0 {
		b6 = Y
		goto cX
	}
	eC = 1
	if eC < Y {
		Y = Y - eC
		b5 = b5 - 4
		goto cW
	}
	b6 = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b6
	eD = b6
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto bG
bH:
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eE != 0 {
		goto cY
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eF = gb - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = eF
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(gc+eF<<2)))
	if uint32(b7) <= uint32(Z) {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aa = b7 - Z
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = b8 - aa
	b9 = 1
	eG = (b8 - b9) & 15
	if aa&b9 == 0 {
		cb = aa
		cc = eG
		goto x
	}
	ca = 1
	eH = aa - ca
	if b8&15 != ca {
		cb = eH
		cc = eG - ca
		goto x
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ge
	cb = eH
	cc = 15
x:
	if b7 == Z+b9 {
		goto w
	}
	eI = cb
	cd = cc
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd == 0 {
		goto c0
	}
	ce = cd - 1
c1:
	if ce != 0 {
		goto c2
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gi
	eJ = 15
c3:
	eK = eI - 2
	if eK != 0 {
		eI = eK
		cd = eJ
		goto cZ
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = Z
	goto p
cY:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eE - 1
	goto p
c0:
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gg
	ce = 15
	goto c1
c2:
	eJ = ce - 1
	goto c3
bd:
	eL = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eL != 0 {
		goto c4
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eM = gl - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = eM
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gm = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(gm+eM<<2)))
	if uint32(cf) <= uint32(ab) {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ac = cf - ab
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = cg - ac
	ch = 1
	eN = (cg - ch) & 15
	if ac&ch == 0 {
		cj = ac
		ck = eN
		goto z
	}
	ci = 1
	eO = ac - ci
	if cg&15 != ci {
		cj = eO
		ck = eN - ci
		goto z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gp
	cj = eO
	ck = 15
z:
	if cf == ab+ch {
		goto y
	}
	eP = cj
	cl = ck
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cl == 0 {
		goto c6
	}
	cm = cl - 1
c7:
	if cm != 0 {
		goto c8
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gt
	eQ = 15
c9:
	eR = eP - 2
	if eR != 0 {
		eP = eR
		cl = eQ
		goto c5
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = ab
	goto o
c4:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eL - 1
	goto o
c6:
	gq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gr
	cm = 15
	goto c7
c8:
	eQ = cm - 1
	goto c9
}
func Fn6927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, gI, gJ, cP, gK, o, cQ, gL, gM, gN, cR, gO, gP, cS, cT, gQ int32
	var gR, cU, gS, gT, gU, cV, gV, cW, gW, cX, gX, gY, gZ, g0, g1, cY int32
	var g2, g3, p, Z, aa, ab, g4, cZ, g5, ac, E, c0, c1, c2, ad, c3 int32
	var c4, ae, af, c5, c6, ag, ah, c7, ai, aj, c8, ak, al, c9, da, db int32
	var dc, dd, de, df, dg, g6, am, dh, di, an, dj, ao, ap, dk, aq, ar int32
	var dl, as, at, dm, dn, au, j, av, F, do, q, g7, g8, dp, g9, dq int32
	var ha, dr, hb, aw, hc, ax, d, hd, i, he, f, hf, hg, hh, hi, hj int32
	var hk, ds, dt, ay, az, aA, hl, du, hm, aB, G, dv, dw, dx, aC, dy int32
	var dz, aD, aE, dA, dB, aF, aG, dC, aH, aI, dD, aJ, aK, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, hn, aL, dM, dN, aM, dO, aN, aO, dP, aP, aQ int32
	var dQ, aR, aS, dR, dS, aT, dT, r, aU, dU, dV, aV, s, dW, dX, dY int32
	var ho, dZ, aW, d0, aX, t, d1, hp, hq, d2, d3, d4, d5, d6, u, aY int32
	var aZ, a0, hr, d7, hs, a1, H, d8, d9, ea, a2, eb, ec, a3, a4, ed int32
	var ee, a5, a6, ef, a7, a8, eg, a9, ba, eh, ei, ej, ek, el, em, en int32
	var eo, ht, bb, ep, eq, bc, er, bd, be, es, bf, bg, et, bh, bi, eu int32
	var ev, bj, ew, I, ex, bk, ey, ez, bl, v, eA, eB, eC, hu, eD, bm int32
	var eE, bn, w, eF, hv, hw, eG, eH, eI, eJ, eK, J, eL, eM, hx, eN int32
	var bo, hy, K, bp, L, bq, eO, br, eP, hz, hA, bs, bt, eQ, bu, hB int32
	var hC, bv, hD, hE, eR, eS, hF, hG, hH, eT, hI, eU, hJ, eV, bw, hK int32
	var N, bx, O, by, eW, bz, eX, hL, hM, bA, bB, eY, bC, hN, hO, bD int32
	var hP, hQ, eZ, e0, bE, hR, l, e1, hS, e2, hT, e3, hU, hV, hW, hX int32
	var hY, e4, hZ, h0, h1, h2, k, bF, P, e5, x, h3, h4, e6, h5, e7 int32
	var h6, e8, bG, h7, bH, c, h8, g, h9, h, ia, Q, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, im, e9, in, io, bI, bJ, bK, ip, fa, iq int32
	var bL, R, fb, fc, fd, bM, fe, ff, bN, bO, fg, fh, bP, bQ, fi, bR int32
	var bS, fj, bT, bU, fk, fl, fm, fn, fo, fp, fq, fr, ir, bV, fs, ft int32
	var bW, fu, bX, bY, fv, bZ, b0, fw, b1, b2, fx, fy, b3, fz, y, b4 int32
	var fA, fB, b5, z, fC, fD, fE, is, fF, b6, fG, b7, A, fH, it, iu int32
	var fI, fJ, fK, fL, fM, B, b8, b9, ca, iv, fN, iw, cb, S, fO, fP int32
	var fQ, cc, fR, fS, cd, ce, fT, fU, cf, cg, fV, ch, ci, fW, cj, ck int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, ix, cl, f5, f6, cm, f7, cn, co int32
	var f8, cp, cq, f9, cr, cs, ga, gb, ct, gc, T, gd, cu, ge, gf, cv int32
	var C, gg, gh, gi, iy, gj, cw, gk, cx, D, gl, iz, iA, gm, gn, gp int32
	var gq, gr, U, gs, gt, iB, gu, cy, iC, V, cz, W, cA, gv, cB, gw int32
	var iD, iE, cC, cD, gx, cE, iF, iG, cF, iH, iI, gy, gz, iJ, iK, iL int32
	var gA, iM, gB, iN, gC, cG, iO, X, cH, Y, cI, gD, cJ, gE, iP, iQ int32
	var cK, cL, gF, cM, iR, iS, cN, iT, iU, gG, gH, cO, iV, n, iW, iX int32
	e = l2
	if l1 == 0 {
		goto J
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if cQ != 0 {
		goto o
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gL&1 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8453860)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	cR = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 786689, cR, cR)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
J:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8453860)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	cP = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 786690, cP, cP)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
o:
	gP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gP == o {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8453860)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	cU = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 101, cU, cU)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
p:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gT&1 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	iW = m.T0[cQ].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, e, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	m.StepsLeft = b
	return iW
K:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cS == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(cT == 0)|base.B2i32(cS == cT) != 0 {
		goto p
	}
	goto L
M:
	gU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if gU == 406 {
		goto N
	}
	if int32(1)<<(uint(e)%32)&84 != 0 {
		goto O
	}
	e1 = 0
P:
	if e1 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	hV = Fn8067(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	h1 = Fn8060(m, l0)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	k = base.I32_div_s(h1+7, int32(8))
	bF = 1
	P = k + bF
	e5 = k << (uint(bF) % 32)
	if e == 2 {
		goto S
	}
	x = e5 | bF
T:
	if l3 == 0 {
		goto U
	}
	if uint32(l4) < uint32(x) {
		goto V
	}
	e8 = 0
	if l5 == e8 {
		goto W
	}
	bH = e8
	c = l5
X:
	m.StepsLeft = b - 1
	Fn6432(m, c)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ic = Fn8066(m, l0, l1, g, h, c)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ic == 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	if e == 4 {
		goto g
	}
	ie = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ie == 0 {
		goto g
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l0)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+136))
	m.StepsLeft = b - 1
	ii = m.T0[ih].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, Q, h, g, c)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	if ii == 0 {
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ik <= 0 {
		goto Y
	}
	il = *(*int32)(unsafe.Add(a, uint32(Q)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	e9 = im & 1
Z:
	if e9 == 0 {
		goto g
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	io = in + 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(io)
g:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bK = bJ - 1
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ip&4 != 0 {
		goto aa
	}
	if bJ == 0 {
		goto ab
	}
	ir = *(*int32)(unsafe.Add(a, uint32(g)))
	bV = *(*int32)(unsafe.Add(a, uint32(ir+bK<<2)))
	fs = 0
	ft = 16
	bW = int32(uint32(bV) >> (uint(ft) % 32))
	if bW != 0 {
		goto ac
	}
	fu = fs
ad:
	if bW != 0 {
		goto ae
	}
	bX = bV
af:
	bY = int32(uint32(bX) >> 8)
	if bY != 0 {
		goto ag
	}
	fv = 0
ah:
	if bY != 0 {
		goto ai
	}
	bZ = bX
aj:
	b0 = int32(uint32(bZ) >> 4)
	if b0 != 0 {
		goto ak
	}
	fw = 0
al:
	if b0 != 0 {
		goto am
	}
	b1 = bZ
an:
	b2 = int32(uint32(b1) >> 2)
	if b2 != 0 {
		goto ao
	}
	fx = 0
ap:
	if b2 != 0 {
		goto aq
	}
	fy = b1
ar:
	b3 = bK<<5 | base.B2i32(bV != fs) | fu | fv | fw | fx + base.B2i32(1 < uint32(fy))
q:
	fz = base.I32_div_s(b3+7, int32(-8))
	y = fz + k
	if uint32(k) < uint32(y) {
		goto e
	}
	if y != 0 {
		goto as
	}
	b4 = 1
at:
	fA = b4 + l3
	fB = 0
	m.StepsLeft = b - 1
	b5 = Fn6495(m, g)
	a = m.M
	b = m.StepsLeft
	z = base.I32_div_s(b5+7, int32(8))
	fC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fC == fB {
		goto au
	}
	if uint32(b5+14) < 15 {
		goto av
	}
	fD = 1
	fE = 0
	is = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fF = 2
	b6 = fE - is<<(uint(fF)%32)
	fG = fE
	b7 = z
	A = fB
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = 31
	it = *(*int32)(unsafe.Add(a, uint32(g)))
	iu = *(*int32)(unsafe.Add(a, uint32(it+A&-4)))
	fI = 255
	fJ = b6 >> (uint(fH) % 32) & int32(uint32(iu)>>(uint(A<<3)%32)) & fI
	fK = fJ + fG
	*(*uint8)(unsafe.Add(a, uint32(b7+(fA-fD)))) = uint8(fK)
	fL = 1
	fM = b7 - fL
	if fM != 0 {
		b6 = b6 + fL
		fG = base.B2i32(uint32(fK&fI) < uint32(fJ))
		b7 = fM
		A = int32(uint32(A+(fD-fC<<(uint(fF)%32)))>>(uint(fH)%32)) + A
		goto aw
	}
ax:
	B = z
h:
	if b4+B != P {
		goto e
	}
	if 4 <= uint32(e) {
		goto ay
	}
	gs = P
az:
	if gs != x {
		goto e
	}
	if c != 0 {
		goto aA
	}
r:
	m.StepsLeft = b - 1
	Fn6431(m, bH)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	n = x
b:
	m.StepsLeft = b
	return n
N:
	if int32(1)<<(uint(e)%32)&84 != 0 {
		goto aB
	}
	cV = 0
aC:
	if cV == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	gY = Fn8067(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY != 0 {
		goto aE
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = aa - 1
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if g4&4 != 0 {
		goto aF
	}
	if aa == 0 {
		goto aG
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(g6+ab<<2)))
	dh = 0
	di = 16
	an = int32(uint32(am) >> (uint(di) % 32))
	if an != 0 {
		goto aH
	}
	dj = dh
aI:
	if an != 0 {
		goto aJ
	}
	ao = am
aK:
	ap = int32(uint32(ao) >> 8)
	if ap != 0 {
		goto aL
	}
	dk = 0
aM:
	if ap != 0 {
		goto aN
	}
	aq = ao
aO:
	ar = int32(uint32(aq) >> 4)
	if ar != 0 {
		goto aP
	}
	dl = 0
aQ:
	if ar != 0 {
		goto aR
	}
	as = aq
aS:
	at = int32(uint32(as) >> 2)
	if at != 0 {
		goto aT
	}
	dm = 0
aU:
	if at != 0 {
		goto aV
	}
	dn = as
aW:
	au = ab<<5 | base.B2i32(am != dh) | dj | dk | dl | dm + base.B2i32(1 < uint32(dn))
s:
	j = base.I32_div_s(au+7, int32(8))
	av = 1
	F = j + av
	do = j << (uint(av) % 32)
	if e == 2 {
		goto aX
	}
	q = do | av
aY:
	if l3 == 0 {
		goto aZ
	}
	if uint32(l4) < uint32(q) {
		goto a0
	}
	dr = 0
	if l5 == dr {
		goto a1
	}
	ax = dr
	d = l5
a2:
	m.StepsLeft = b - 1
	Fn6432(m, d)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn6434(m, d)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6434(m, d)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	hg = Fn8066(m, l0, l1, i, f, d)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if hg == 0 {
		goto i
	}
	switch e - 2 {
	case 0, 4:
		goto a3
	default:
		dt = e
	}
a4:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(dt)
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = az - 1
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if hl&4 != 0 {
		goto a5
	}
	if az == 0 {
		goto a6
	}
	hn = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = *(*int32)(unsafe.Add(a, uint32(hn+aA<<2)))
	dM = 0
	dN = 16
	aM = int32(uint32(aL) >> (uint(dN) % 32))
	if aM != 0 {
		goto a7
	}
	dO = dM
a8:
	if aM != 0 {
		goto a9
	}
	aN = aL
ba:
	aO = int32(uint32(aN) >> 8)
	if aO != 0 {
		goto bb
	}
	dP = 0
bc:
	if aO != 0 {
		goto bd
	}
	aP = aN
be:
	aQ = int32(uint32(aP) >> 4)
	if aQ != 0 {
		goto bf
	}
	dQ = 0
bg:
	if aQ != 0 {
		goto bh
	}
	aR = aP
bi:
	aS = int32(uint32(aR) >> 2)
	if aS != 0 {
		goto bj
	}
	dR = 0
bk:
	if aS != 0 {
		goto bl
	}
	dS = aR
bm:
	aT = aA<<5 | base.B2i32(aL != dM) | dO | dP | dQ | dR + base.B2i32(1 < uint32(dS))
t:
	dT = base.I32_div_s(aT+7, int32(-8))
	r = dT + j
	if uint32(j) < uint32(r) {
		goto f
	}
	if r != 0 {
		goto bn
	}
	aU = 1
bo:
	dU = aU + l3
	dV = 0
	m.StepsLeft = b - 1
	aV = Fn6495(m, i)
	a = m.M
	b = m.StepsLeft
	s = base.I32_div_s(aV+7, int32(8))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dW == dV {
		goto bp
	}
	if uint32(aV+14) < 15 {
		goto bq
	}
	dX = 1
	dY = 0
	ho = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dZ = 2
	aW = dY - ho<<(uint(dZ)%32)
	d0 = dY
	aX = s
	t = dV
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 31
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp+t&-4)))
	d2 = 255
	d3 = aW >> (uint(d1) % 32) & int32(uint32(hq)>>(uint(t<<3)%32)) & d2
	d4 = d3 + d0
	*(*uint8)(unsafe.Add(a, uint32(aX+(dU-dX)))) = uint8(d4)
	d5 = 1
	d6 = aX - d5
	if d6 != 0 {
		aW = aW + d5
		d0 = base.B2i32(uint32(d4&d2) < uint32(d3))
		aX = d6
		t = int32(uint32(t+(dX-dW<<(uint(dZ)%32)))>>(uint(d1)%32)) + t
		goto br
	}
bs:
	u = s
j:
	if aU+u != F {
		goto f
	}
	switch e - 4 {
	case 0, 2:
		goto bt
	default:
		eL = F
	}
bu:
	if eL != q {
		goto f
	}
	if d != 0 {
		goto bv
	}
u:
	m.StepsLeft = b - 1
	Fn6431(m, ax)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	l = q
c:
	m.StepsLeft = b
	return l
v:
	l = 0
	goto c
k:
	m.StepsLeft = b - 1
	Fn6431(m, bE)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto v
aB:
	cV = base.B2i32(uint32(e) <= 6)
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	cW = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, cW, 8453801)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	cX = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 104, cX, cX)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	bE = cW
	goto k
aE:
	if l3 == 0 {
		l = 1
		goto c
	}
	if l4 != 0 {
		g3 = 0
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(g3)
		l = 1
		goto c
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8453801)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	cY = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 100, cY, cY)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	l = 0
	goto c
aF:
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < cZ {
		goto bw
	}
	df = Z
bx:
	if aa != 0 {
		goto by
	}
	dg = 0
bz:
	au = dg
	goto s
bw:
	g5 = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = g5
	E = ab
	c0 = Z
	c1 = cZ
	c2 = Z
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto bB
	}
	ad = -1
bC:
	c3 = 0
	c4 = 16
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = int32(uint32(ae) >> (uint(c4) % 32))
	if af != 0 {
		goto bD
	}
	c5 = c3
bE:
	c6 = 0
	if af != 0 {
		goto bF
	}
	ag = ae
bG:
	ah = int32(uint32(ag) >> 8)
	if ah != 0 {
		goto bH
	}
	c7 = c6
bI:
	if ah != 0 {
		goto bJ
	}
	ai = ag
bK:
	aj = int32(uint32(ai) >> 4)
	if aj != 0 {
		goto bL
	}
	c8 = 0
bM:
	if aj != 0 {
		goto bN
	}
	ak = ai
bO:
	al = int32(uint32(ak) >> 2)
	if al != 0 {
		goto bP
	}
	c9 = 0
bQ:
	if al != 0 {
		goto bR
	}
	da = ak
bS:
	if E != 0 {
		goto bT
	}
	db = c5 | base.B2i32(ae != c6) | c7 | c8 | c9 + base.B2i32(1 < uint32(da))
bU:
	dc = (ad^-1)&32 + c0 + db
	dd = 1
	de = c1 - dd
	if de != 0 {
		ac = ac + 4
		E = E - dd
		c0 = dc
		c1 = de
		c2 = ad
		goto bA
	}
	df = dc
	goto bx
bB:
	ad = c2
	goto bC
bD:
	c5 = c4
	goto bE
bF:
	ag = af
	goto bG
bH:
	c7 = 8
	goto bI
bJ:
	ai = ah
	goto bK
bL:
	c8 = 4
	goto bM
bN:
	ak = aj
	goto bO
bP:
	c9 = 2
	goto bQ
bR:
	da = al
	goto bS
bT:
	db = c3
	goto bU
by:
	dg = df
	goto bz
aG:
	au = 0
	goto s
aH:
	dj = di
	goto aI
aJ:
	ao = an
	goto aK
aL:
	dk = 8
	goto aM
aN:
	aq = ap
	goto aO
aP:
	dl = 4
	goto aQ
aR:
	as = ar
	goto aS
aT:
	dm = 2
	goto aU
aV:
	dn = at
	goto aW
aX:
	q = F
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn6431(m, 0)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	l = q
	goto c
a0:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dp = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, dp, 8453801)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dq = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 100, dq, dq)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	bE = dp
	goto k
a1:
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	aw = Fn6427(m, hb)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if aw == 0 {
		goto v
	}
	ax = aw
	d = aw
	goto a2
i:
	if d != 0 {
		goto bV
	}
w:
	bE = ax
	goto k
a3:
	hi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hi <= 0 {
		goto bW
	}
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	ds = hk & 1
bX:
	dt = e | base.B2i32(ds != 0)
	goto a4
bW:
	ds = 0
	goto bX
f:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8453801)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	eT = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 786691, eT, eT)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto i
a5:
	du = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < du {
		goto bY
	}
	dK = ay
bZ:
	if az != 0 {
		goto b0
	}
	dL = 0
b1:
	aT = dL
	goto t
bY:
	hm = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = hm
	G = aA
	dv = ay
	dw = du
	dx = ay
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto b3
	}
	aC = -1
b4:
	dy = 0
	dz = 16
	aD = *(*int32)(unsafe.Add(a, uint32(aB)))
	aE = int32(uint32(aD) >> (uint(dz) % 32))
	if aE != 0 {
		goto b5
	}
	dA = dy
b6:
	dB = 0
	if aE != 0 {
		goto b7
	}
	aF = aD
b8:
	aG = int32(uint32(aF) >> 8)
	if aG != 0 {
		goto b9
	}
	dC = dB
ca:
	if aG != 0 {
		goto cb
	}
	aH = aF
cc:
	aI = int32(uint32(aH) >> 4)
	if aI != 0 {
		goto cd
	}
	dD = 0
ce:
	if aI != 0 {
		goto cf
	}
	aJ = aH
cg:
	aK = int32(uint32(aJ) >> 2)
	if aK != 0 {
		goto ch
	}
	dE = 0
ci:
	if aK != 0 {
		goto cj
	}
	dF = aJ
ck:
	if G != 0 {
		goto cl
	}
	dG = dA | base.B2i32(aD != dB) | dC | dD | dE + base.B2i32(1 < uint32(dF))
cm:
	dH = (aC^-1)&32 + dv + dG
	dI = 1
	dJ = dw - dI
	if dJ != 0 {
		aB = aB + 4
		G = G - dI
		dv = dH
		dw = dJ
		dx = aC
		goto b2
	}
	dK = dH
	goto bZ
b3:
	aC = dx
	goto b4
b5:
	dA = dz
	goto b6
b7:
	aF = aE
	goto b8
b9:
	dC = 8
	goto ca
cb:
	aH = aG
	goto cc
cd:
	dD = 4
	goto ce
cf:
	aJ = aI
	goto cg
ch:
	dE = 2
	goto ci
cj:
	dF = aK
	goto ck
cl:
	dG = dy
	goto cm
b0:
	dL = dK
	goto b1
a6:
	aT = 0
	goto t
a7:
	dO = dN
	goto a8
a9:
	aN = aM
	goto ba
bb:
	dP = 8
	goto bc
bd:
	aP = aO
	goto be
bf:
	dQ = 4
	goto bg
bh:
	aR = aQ
	goto bi
bj:
	dR = 2
	goto bk
bl:
	dS = aS
	goto bm
bn:
	if r != 0 {
		goto cn
	}
co:
	aU = r + 1
	goto bo
cn:
	base.MemoryFill(m, l3+1, int32(0), r)
	goto co
bp:
	if uint32(aV+14) < 15 {
		goto cp
	}
	if s == 0 {
		goto bs
	}
	base.MemoryFill(m, dU, int32(0), s)
	u = s
	goto j
cp:
	u = 0
	goto j
bq:
	u = 0
	goto j
bt:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = aZ - 1
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if hr&4 != 0 {
		goto cq
	}
	if aZ == 0 {
		goto cr
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(ht+a0<<2)))
	ep = 0
	eq = 16
	bc = int32(uint32(bb) >> (uint(eq) % 32))
	if bc != 0 {
		goto cs
	}
	er = ep
ct:
	if bc != 0 {
		goto cu
	}
	bd = bb
cv:
	be = int32(uint32(bd) >> 8)
	if be != 0 {
		goto cw
	}
	es = 0
cx:
	if be != 0 {
		goto cy
	}
	bf = bd
cz:
	bg = int32(uint32(bf) >> 4)
	if bg != 0 {
		goto cA
	}
	et = 0
cB:
	if bg != 0 {
		goto cC
	}
	bh = bf
cD:
	bi = int32(uint32(bh) >> 2)
	if bi != 0 {
		goto cE
	}
	eu = 0
cF:
	if bi != 0 {
		goto cG
	}
	ev = bh
cH:
	bj = a0<<5 | base.B2i32(bb != ep) | er | es | et | eu + base.B2i32(1 < uint32(ev))
x:
	ew = base.I32_div_s(bj+7, int32(-8))
	I = ew + j
	if uint32(j) < uint32(I) {
		goto f
	}
	if I != 0 {
		goto cI
	}
	bk = F
cJ:
	ey = l3 + bk
	ez = 0
	m.StepsLeft = b - 1
	bl = Fn6495(m, f)
	a = m.M
	b = m.StepsLeft
	v = base.I32_div_s(bl+7, int32(8))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eA == ez {
		goto cK
	}
	if uint32(bl+14) < 15 {
		goto cL
	}
	eB = 1
	eC = 0
	hu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eD = 2
	bm = eC - hu<<(uint(eD)%32)
	eE = eC
	bn = v
	w = ez
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = 31
	hv = *(*int32)(unsafe.Add(a, uint32(f)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv+w&-4)))
	eG = 255
	eH = bm >> (uint(eF) % 32) & int32(uint32(hw)>>(uint(w<<3)%32)) & eG
	eI = eH + eE
	*(*uint8)(unsafe.Add(a, uint32(bn+(ey-eB)))) = uint8(eI)
	eJ = 1
	eK = bn - eJ
	if eK != 0 {
		bm = bm + eJ
		eE = base.B2i32(uint32(eI&eG) < uint32(eH))
		bn = eK
		w = int32(uint32(w+(eB-eA<<(uint(eD)%32)))>>(uint(eF)%32)) + w
		goto cM
	}
cN:
	J = v
l:
	eL = J + bk
	goto bu
cq:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < d7 {
		goto cO
	}
	en = aY
cP:
	if aZ != 0 {
		goto cQ
	}
	eo = 0
cR:
	bj = eo
	goto x
cO:
	hs = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = hs
	H = a0
	d8 = aY
	d9 = d7
	ea = aY
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto cT
	}
	a2 = -1
cU:
	eb = 0
	ec = 16
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a4 = int32(uint32(a3) >> (uint(ec) % 32))
	if a4 != 0 {
		goto cV
	}
	ed = eb
cW:
	ee = 0
	if a4 != 0 {
		goto cX
	}
	a5 = a3
cY:
	a6 = int32(uint32(a5) >> 8)
	if a6 != 0 {
		goto cZ
	}
	ef = ee
c0:
	if a6 != 0 {
		goto c1
	}
	a7 = a5
c2:
	a8 = int32(uint32(a7) >> 4)
	if a8 != 0 {
		goto c3
	}
	eg = 0
c4:
	if a8 != 0 {
		goto c5
	}
	a9 = a7
c6:
	ba = int32(uint32(a9) >> 2)
	if ba != 0 {
		goto c7
	}
	eh = 0
c8:
	if ba != 0 {
		goto c9
	}
	ei = a9
da:
	if H != 0 {
		goto db
	}
	ej = ed | base.B2i32(a3 != ee) | ef | eg | eh + base.B2i32(1 < uint32(ei))
dc:
	ek = (a2^-1)&32 + d8 + ej
	el = 1
	em = d9 - el
	if em != 0 {
		a1 = a1 + 4
		H = H - el
		d8 = ek
		d9 = em
		ea = a2
		goto cS
	}
	en = ek
	goto cP
cT:
	a2 = ea
	goto cU
cV:
	ed = ec
	goto cW
cX:
	a5 = a4
	goto cY
cZ:
	ef = 8
	goto c0
c1:
	a7 = a6
	goto c2
c3:
	eg = 4
	goto c4
c5:
	a9 = a8
	goto c6
c7:
	eh = 2
	goto c8
c9:
	ei = ba
	goto da
db:
	ej = eb
	goto dc
cQ:
	eo = en
	goto cR
cr:
	bj = 0
	goto x
cs:
	er = eq
	goto ct
cu:
	bd = bc
	goto cv
cw:
	es = 8
	goto cx
cy:
	bf = be
	goto cz
cA:
	et = 4
	goto cB
cC:
	bh = bg
	goto cD
cE:
	eu = 2
	goto cF
cG:
	ev = bi
	goto cH
cI:
	ex = dT + u
	if I != 0 {
		goto dd
	}
de:
	bk = ex + ew + do + 1
	goto cJ
dd:
	base.MemoryFill(m, ex+l3+j+1, int32(0), I)
	goto de
cK:
	if uint32(bl+14) < 15 {
		goto df
	}
	if v == 0 {
		goto cN
	}
	base.MemoryFill(m, ey, int32(0), v)
	J = v
	goto l
df:
	J = 0
	goto l
cL:
	J = 0
	goto l
bv:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if eM != 0 {
		goto dg
	}
	hx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eN = hx - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eN
	bo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	K = *(*int32)(unsafe.Add(a, uint32(hy+eN<<2)))
	if uint32(bo) <= uint32(K) {
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = bo - K
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp - L
	bq = 1
	eO = (bp - bq) & 15
	if L&bq == 0 {
		bs = L
		bt = eO
		goto z
	}
	br = 1
	eP = L - br
	if bp&15 != br {
		bs = eP
		bt = eO - br
		goto z
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hA
	bs = eP
	bt = 15
z:
	if bo == K+bq {
		goto y
	}
	eQ = bs
	bu = bt
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu == 0 {
		goto di
	}
	bv = bu - 1
dj:
	if bv != 0 {
		goto dk
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hE
	eR = 15
dl:
	eS = eQ - 2
	if eS != 0 {
		eQ = eS
		bu = eR
		goto dh
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = K
	goto u
dg:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eM - 1
	goto u
di:
	hB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hC
	bv = 15
	goto dj
dk:
	eR = bv - 1
	goto dl
bV:
	eU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if eU != 0 {
		goto dm
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eV = hJ - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eV
	bw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	N = *(*int32)(unsafe.Add(a, uint32(hK+eV<<2)))
	if uint32(bw) <= uint32(N) {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = bw - N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bx - O
	by = 1
	eW = (bx - by) & 15
	if O&by == 0 {
		bA = O
		bB = eW
		goto B
	}
	bz = 1
	eX = O - bz
	if bx&15 != bz {
		bA = eX
		bB = eW - bz
		goto B
	}
	hL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hM
	bA = eX
	bB = 15
B:
	if bw == N+by {
		goto A
	}
	eY = bA
	bC = bB
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC == 0 {
		goto do
	}
	bD = bC - 1
dp:
	if bD != 0 {
		goto dq
	}
	hP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hQ
	eZ = 15
dr:
	e0 = eY - 2
	if e0 != 0 {
		eY = e0
		bC = eZ
		goto dn
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = N
	goto w
dm:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eU - 1
	goto w
do:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hO
	bD = 15
	goto dp
dq:
	eZ = bD - 1
	goto dr
C:
	n = 0
	goto b
m:
	m.StepsLeft = b - 1
	Fn6431(m, cO)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto C
O:
	e1 = base.B2i32(uint32(e) <= 6)
	goto P
Q:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	e2 = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, e2, 8453830)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	e3 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 104, e3, e3)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	cO = e2
	goto m
R:
	if l3 == 0 {
		n = 1
		goto b
	}
	if l4 != 0 {
		h0 = 0
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(h0)
		n = 1
		goto b
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8453830)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	e4 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 100, e4, e4)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	n = 0
	goto b
S:
	x = P
	goto T
U:
	m.StepsLeft = b - 1
	Fn6431(m, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	n = x
	goto b
V:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	e6 = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, e6, 8453830)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	e7 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 100, e7, e7)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	cO = e6
	goto m
W:
	m.StepsLeft = b - 1
	bG = Fn6428(m)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if bG == 0 {
		goto C
	}
	bH = bG
	c = bG
	goto X
d:
	if c != 0 {
		goto ds
	}
D:
	cO = bH
	goto m
Y:
	e9 = 0
	goto Z
e:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8453830)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	gA = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 786691, gA, gA)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto d
aa:
	fa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < fa {
		goto dt
	}
	fq = bI
du:
	if bJ != 0 {
		goto dv
	}
	fr = 0
dw:
	b3 = fr
	goto q
dt:
	iq = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = iq
	R = bK
	fb = bI
	fc = fa
	fd = bI
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto dy
	}
	bM = -1
dz:
	fe = 0
	ff = 16
	bN = *(*int32)(unsafe.Add(a, uint32(bL)))
	bO = int32(uint32(bN) >> (uint(ff) % 32))
	if bO != 0 {
		goto dA
	}
	fg = fe
dB:
	fh = 0
	if bO != 0 {
		goto dC
	}
	bP = bN
dD:
	bQ = int32(uint32(bP) >> 8)
	if bQ != 0 {
		goto dE
	}
	fi = fh
dF:
	if bQ != 0 {
		goto dG
	}
	bR = bP
dH:
	bS = int32(uint32(bR) >> 4)
	if bS != 0 {
		goto dI
	}
	fj = 0
dJ:
	if bS != 0 {
		goto dK
	}
	bT = bR
dL:
	bU = int32(uint32(bT) >> 2)
	if bU != 0 {
		goto dM
	}
	fk = 0
dN:
	if bU != 0 {
		goto dO
	}
	fl = bT
dP:
	if R != 0 {
		goto dQ
	}
	fm = fg | base.B2i32(bN != fh) | fi | fj | fk + base.B2i32(1 < uint32(fl))
dR:
	fn = (bM^-1)&32 + fb + fm
	fo = 1
	fp = fc - fo
	if fp != 0 {
		bL = bL + 4
		R = R - fo
		fb = fn
		fc = fp
		fd = bM
		goto dx
	}
	fq = fn
	goto du
dy:
	bM = fd
	goto dz
dA:
	fg = ff
	goto dB
dC:
	bP = bO
	goto dD
dE:
	fi = 8
	goto dF
dG:
	bR = bQ
	goto dH
dI:
	fj = 4
	goto dJ
dK:
	bT = bS
	goto dL
dM:
	fk = 2
	goto dN
dO:
	fl = bU
	goto dP
dQ:
	fm = fe
	goto dR
dv:
	fr = fq
	goto dw
ab:
	b3 = 0
	goto q
ac:
	fu = ft
	goto ad
ae:
	bX = bW
	goto af
ag:
	fv = 8
	goto ah
ai:
	bZ = bY
	goto aj
ak:
	fw = 4
	goto al
am:
	b1 = b0
	goto an
ao:
	fx = 2
	goto ap
aq:
	fy = b2
	goto ar
as:
	if y != 0 {
		goto dS
	}
dT:
	b4 = y + 1
	goto at
dS:
	base.MemoryFill(m, l3+1, int32(0), y)
	goto dT
au:
	if uint32(b5+14) < 15 {
		goto dU
	}
	if z == 0 {
		goto ax
	}
	base.MemoryFill(m, fA, int32(0), z)
	B = z
	goto h
dU:
	B = 0
	goto h
av:
	B = 0
	goto h
ay:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ca = b9 - 1
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if iv&4 != 0 {
		goto dV
	}
	if b9 == 0 {
		goto dW
	}
	ix = *(*int32)(unsafe.Add(a, uint32(h)))
	cl = *(*int32)(unsafe.Add(a, uint32(ix+ca<<2)))
	f5 = 0
	f6 = 16
	cm = int32(uint32(cl) >> (uint(f6) % 32))
	if cm != 0 {
		goto dX
	}
	f7 = f5
dY:
	if cm != 0 {
		goto dZ
	}
	cn = cl
d0:
	co = int32(uint32(cn) >> 8)
	if co != 0 {
		goto d1
	}
	f8 = 0
d2:
	if co != 0 {
		goto d3
	}
	cp = cn
d4:
	cq = int32(uint32(cp) >> 4)
	if cq != 0 {
		goto d5
	}
	f9 = 0
d6:
	if cq != 0 {
		goto d7
	}
	cr = cp
d8:
	cs = int32(uint32(cr) >> 2)
	if cs != 0 {
		goto d9
	}
	ga = 0
ea:
	if cs != 0 {
		goto eb
	}
	gb = cr
ec:
	ct = ca<<5 | base.B2i32(cl != f5) | f7 | f8 | f9 | ga + base.B2i32(1 < uint32(gb))
E:
	gc = base.I32_div_s(ct+7, int32(-8))
	T = gc + k
	if uint32(k) < uint32(T) {
		goto e
	}
	if T != 0 {
		goto ed
	}
	cu = P
ee:
	ge = l3 + cu
	gf = 0
	m.StepsLeft = b - 1
	cv = Fn6495(m, h)
	a = m.M
	b = m.StepsLeft
	C = base.I32_div_s(cv+7, int32(8))
	gg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gg == gf {
		goto ef
	}
	if uint32(cv+14) < 15 {
		goto eg
	}
	gh = 1
	gi = 0
	iy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gj = 2
	cw = gi - iy<<(uint(gj)%32)
	gk = gi
	cx = C
	D = gf
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = 31
	iz = *(*int32)(unsafe.Add(a, uint32(h)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+D&-4)))
	gm = 255
	gn = cw >> (uint(gl) % 32) & int32(uint32(iA)>>(uint(D<<3)%32)) & gm
	gp = gn + gk
	*(*uint8)(unsafe.Add(a, uint32(cx+(ge-gh)))) = uint8(gp)
	gq = 1
	gr = cx - gq
	if gr != 0 {
		cw = cw + gq
		gk = base.B2i32(uint32(gp&gm) < uint32(gn))
		cx = gr
		D = int32(uint32(D+(gh-gg<<(uint(gj)%32)))>>(uint(gl)%32)) + D
		goto eh
	}
ei:
	U = C
n:
	gs = U + cu
	goto az
dV:
	fN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < fN {
		goto ej
	}
	f3 = b8
ek:
	if b9 != 0 {
		goto el
	}
	f4 = 0
em:
	ct = f4
	goto E
ej:
	iw = *(*int32)(unsafe.Add(a, uint32(h)))
	cb = iw
	S = ca
	fO = b8
	fP = fN
	fQ = b8
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S != 0 {
		goto eo
	}
	cc = -1
ep:
	fR = 0
	fS = 16
	cd = *(*int32)(unsafe.Add(a, uint32(cb)))
	ce = int32(uint32(cd) >> (uint(fS) % 32))
	if ce != 0 {
		goto eq
	}
	fT = fR
er:
	fU = 0
	if ce != 0 {
		goto es
	}
	cf = cd
et:
	cg = int32(uint32(cf) >> 8)
	if cg != 0 {
		goto eu
	}
	fV = fU
ev:
	if cg != 0 {
		goto ew
	}
	ch = cf
ex:
	ci = int32(uint32(ch) >> 4)
	if ci != 0 {
		goto ey
	}
	fW = 0
ez:
	if ci != 0 {
		goto eA
	}
	cj = ch
eB:
	ck = int32(uint32(cj) >> 2)
	if ck != 0 {
		goto eC
	}
	fX = 0
eD:
	if ck != 0 {
		goto eE
	}
	fY = cj
eF:
	if S != 0 {
		goto eG
	}
	fZ = fT | base.B2i32(cd != fU) | fV | fW | fX + base.B2i32(1 < uint32(fY))
eH:
	f0 = (cc^-1)&32 + fO + fZ
	f1 = 1
	f2 = fP - f1
	if f2 != 0 {
		cb = cb + 4
		S = S - f1
		fO = f0
		fP = f2
		fQ = cc
		goto en
	}
	f3 = f0
	goto ek
eo:
	cc = fQ
	goto ep
eq:
	fT = fS
	goto er
es:
	cf = ce
	goto et
eu:
	fV = 8
	goto ev
ew:
	ch = cg
	goto ex
ey:
	fW = 4
	goto ez
eA:
	cj = ci
	goto eB
eC:
	fX = 2
	goto eD
eE:
	fY = ck
	goto eF
eG:
	fZ = fR
	goto eH
el:
	f4 = f3
	goto em
dW:
	ct = 0
	goto E
dX:
	f7 = f6
	goto dY
dZ:
	cn = cm
	goto d0
d1:
	f8 = 8
	goto d2
d3:
	cp = co
	goto d4
d5:
	f9 = 4
	goto d6
d7:
	cr = cq
	goto d8
d9:
	ga = 2
	goto ea
eb:
	gb = cs
	goto ec
ed:
	gd = fz + B
	if T != 0 {
		goto eI
	}
eJ:
	cu = gd + gc + e5 + 1
	goto ee
eI:
	base.MemoryFill(m, gd+l3+k+1, int32(0), T)
	goto eJ
ef:
	if uint32(cv+14) < 15 {
		goto eK
	}
	if C == 0 {
		goto ei
	}
	base.MemoryFill(m, ge, int32(0), C)
	U = C
	goto n
eK:
	U = 0
	goto n
eg:
	U = 0
	goto n
aA:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gt != 0 {
		goto eL
	}
	iB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gu = iB - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gu
	cy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(iC+gu<<2)))
	if uint32(cy) <= uint32(V) {
		goto F
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = cy - V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cz - W
	cA = 1
	gv = (cz - cA) & 15
	if W&cA == 0 {
		cC = W
		cD = gv
		goto G
	}
	cB = 1
	gw = W - cB
	if cz&15 != cB {
		cC = gw
		cD = gv - cB
		goto G
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iE
	cC = gw
	cD = 15
G:
	if cy == V+cA {
		goto F
	}
	gx = cC
	cE = cD
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cE == 0 {
		goto eN
	}
	cF = cE - 1
eO:
	if cF != 0 {
		goto eP
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iI
	gy = 15
eQ:
	gz = gx - 2
	if gz != 0 {
		gx = gz
		cE = gy
		goto eM
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	goto r
eL:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gt - 1
	goto r
eN:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iG
	cF = 15
	goto eO
eP:
	gy = cF - 1
	goto eQ
ds:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gB != 0 {
		goto eR
	}
	iN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gC = iN - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gC
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = *(*int32)(unsafe.Add(a, uint32(iO+gC<<2)))
	if uint32(cG) <= uint32(X) {
		goto H
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = cG - X
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cH - Y
	cI = 1
	gD = (cH - cI) & 15
	if Y&cI == 0 {
		cK = Y
		cL = gD
		goto I
	}
	cJ = 1
	gE = Y - cJ
	if cH&15 != cJ {
		cK = gE
		cL = gD - cJ
		goto I
	}
	iP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iQ
	cK = gE
	cL = 15
I:
	if cG == X+cI {
		goto H
	}
	gF = cK
	cM = cL
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cM == 0 {
		goto eT
	}
	cN = cM - 1
eU:
	if cN != 0 {
		goto eV
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iU
	gG = 15
eW:
	gH = gF - 2
	if gH != 0 {
		gF = gH
		cM = gG
		goto eS
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X
	goto D
eR:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gB - 1
	goto D
eT:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iS
	cN = 15
	goto eU
eV:
	gG = cN - 1
	goto eW
}
func Fn7426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bi, e, ab, j, ac, bj, ad, k, q, c, bk, r, l, bl, bm int32
	var ae, s, af, bn, bo, bp, bq, ag, B, br, ah, C, ai, aj, t, bs int32
	var bt, bu, ak, bv, bw, bx, al, by, D, bz, bA, bB, am, bC, bD, bE int32
	var an, bF, bG, bH, bI, E, bJ, bK, ao, bL, F, bM, bN, ap, bO, bP int32
	var aq, ar, as, u, at, G, H, bQ, bR, au, bS, av, I, aw, v, ax int32
	var bT, J, bU, bV, ay, bW, az, K, aA, w, aB, bX, L, bY, bZ, aC int32
	var b0, aD, N, aE, x, aF, b1, O, b2, b3, aG, b4, aH, aI, aJ, b5 int32
	var aK, aL, g, h, d, i, b6, b7, aM, b8, aN, aO, P, y, Q, R int32
	var aP, aQ, S, aR, aS, aT, aU, aV, aW, b9, aX, aY, T, z, U, V int32
	var aZ, a0, W, a1, a2, a3, a4, a5, a6, ca, cb, cc, cd, a7, a8, X int32
	var A, Y, Z, a9, ba, aa, bb, bc, bd, be, bf, bg, ce, cf, cg, bh int32
	var ch, n, o, f int32
	p = 0
	bi = m.G0
	e = bi - 16
	m.G0 = e
	if l0 == p {
		goto b
	}
	ab = 0
	if l1 <= ab {
		k = l1
		q = p
		c = ab
		goto h
	}
	j = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = l0 + j
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bj == 58 {
		goto l
	}
	ad = j + 1
	if l1 != ad {
		j = ad
		goto k
	}
	k = l1
	q = p
	c = 0
h:
	if k == -1 {
		goto m
	}
	r = k
n:
	l = -588
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	if bl == r {
		goto p
	}
q:
	aj = l + 12
	if aj != 0 {
		l = aj
		goto o
	}
r:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8768667)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 194, 8504707, e)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	f = -1
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
f:
	f = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	goto f
l:
	k = j
	q = j ^ -1 + l1
	c = ac + 1
	goto h
m:
	m.StepsLeft = b - 1
	bk = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	r = bk
	goto n
s:
	if t&65536 == 0 {
		goto t
	}
	switch t - 65537 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		goto f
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
	}
B:
	t = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	if t != -1 {
		goto s
	}
	goto r
p:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	ae = 0
	if r == ae {
		goto C
	}
	s = ae
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = bm + s
	bn = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	m.StepsLeft = b - 1
	bo = Fn6282(m, bn)
	a = m.M
	b = m.StepsLeft
	bp = int32(*(*int8)(unsafe.Add(a, uint32(l0+s))))
	m.StepsLeft = b - 1
	bq = Fn6282(m, bp)
	a = m.M
	b = m.StepsLeft
	ag = bo - bq
	if ag != 0 {
		C = ag
		goto i
	}
	B = 0
	br = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if br == B {
		C = B
		goto i
	}
	ah = s + 1
	if uint32(ah) < uint32(r) {
		s = ah
		goto D
	}
	C = B
i:
	ai = C
E:
	if ai == 0 {
		goto B
	}
	goto q
C:
	ai = 0
	goto E
a:
	m.StepsLeft = b
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = t
	ak = 0
	if c != 0 {
		f = ak
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k))))
	if bv == 0 {
		f = ak
		goto c
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8768667)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 189, al, al)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
A:
	if c == 0 {
		goto F
	}
	aN = 8814221
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aO == 0 {
		goto G
	}
	P = c + 1
	y = aN
	Q = 4
	R = aO
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 0
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(Q == aP)|(base.B2i32(R != aQ)|base.B2i32(aQ == aP)) != 0 {
		aT = y
		aU = R
		goto I
	}
	S = 1
	aR = y + S
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aS != 0 {
		P = P + S
		y = aR
		Q = Q - S
		R = aS
		goto H
	}
	aT = aR
	aU = 0
I:
	aV = aT
	aW = aU
J:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if aW-b9 == 0 {
		goto K
	}
	aX = 8856489
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY == 0 {
		goto L
	}
	T = c + 1
	z = aX
	U = 3
	V = aY
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(U == aZ)|(base.B2i32(V != a0)|base.B2i32(a0 == aZ)) != 0 {
		a3 = z
		a4 = V
		goto N
	}
	W = 1
	a1 = z + W
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a2 != 0 {
		T = T + W
		z = a1
		U = U - W
		V = a2
		goto M
	}
	a3 = a1
	a4 = 0
N:
	a5 = a3
	a6 = a4
O:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if a6-ca == 0 {
		goto P
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cb != 72 {
		goto g
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cc != 69 {
		goto g
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cd != 88 {
		goto g
	}
	n = l2
	o = 3
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	n = d
	o = i
	goto e
x:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if O == 20 {
		goto Q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = O + 1
	aI = 20
	aJ = l2 + O*aI + aI
	if aH == -1 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	aK = b5
	aL = aH
S:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
	g = 0
	h = aK
	d = aJ
	i = 0
	goto d
w:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if L == 20 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = L + N
	aE = 20
	x = l2 + L*aE + aE
	aF = 0
	if aD == -1 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	g = aF
	h = b1
	d = x
	i = N
	goto d
z:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if J == 20 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = J + K
	aA = 20
	w = l2 + J*aA + aA
	aB = 0
	if az == -1 {
		goto W
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	g = K
	h = bX
	d = w
	i = aB
	goto d
y:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if H == 20 {
		goto X
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = H + I
	aw = 20
	v = l2 + H*aw + aw
	ax = 0
	if av == -1 {
		goto Y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	g = I
	h = bT
	d = v
	i = ax
	goto d
v:
	an = -1
	m.StepsLeft = b - 1
	bF = Fn7429(m, c, q, e+12, e+8)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		f = an
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E != -1 {
		goto Z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if F == 20 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = F + 1
	if E != -1 {
		goto ab
	}
	aq = bH
	ar = bI
ac:
	as = 20
	u = l2 + F*as + as
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	at = 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	G = at
j:
	if G != 0 {
		goto f
	}
	f = an
	goto c
u:
	D = -1
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bz != D {
		goto ad
	}
	m.StepsLeft = b - 1
	bD = Fn7429(m, c, q, l2, l2+4)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto f
	}
	f = D
	goto c
ad:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8768667)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 181, am, am)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = D
	goto c
Z:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8543751)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 179, ao, ao)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	G = 0
	goto j
aa:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8543751)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ap = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 174, ap, ap)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	G = 0
	goto j
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	aq = E
	ar = bP
	goto ac
X:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8543751)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 174, au, au)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(v))) = 16
	g = I
	h = 0
	d = v
	i = ax
	goto d
V:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8543751)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ay = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 174, ay, ay)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(w))) = 17
	g = K
	h = 0
	d = w
	i = aB
	goto d
T:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8543751)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 174, aC, aC)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = 3
	g = aF
	h = 0
	d = x
	i = N
	goto d
Q:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8543751)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aG = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 174, aG, aG)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
R:
	aK = 0
	aL = 4
	goto S
F:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8768667)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 160, aM, aM)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
G:
	aV = aN
	aW = 0
	goto J
K:
	n = l2
	o = 1
	goto e
L:
	a5 = aX
	a6 = 0
	goto O
P:
	n = l2
	o = 2
	goto e
g:
	a7 = 8784554
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a8 == 0 {
		goto ae
	}
	X = c + 1
	A = a7
	Y = 6
	Z = a8
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(Y == a9)|(base.B2i32(Z != ba)|base.B2i32(ba == a9)) != 0 {
		bd = A
		be = Z
		goto ag
	}
	aa = 1
	bb = A + aa
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bc != 0 {
		X = X + aa
		A = bb
		Y = Y - aa
		Z = bc
		goto af
	}
	bd = bb
	be = 0
ag:
	bf = bd
	bg = be
ah:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if bg-ce == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8768667)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bh = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 160, bh, bh)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
ae:
	bf = a7
	bg = 0
	goto ah
ai:
	n = l2
	o = 4
	goto e
}
func Fn8923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	s := m.StepsLeft
	a := m.M
	var Z, O, g, t, u, aa, P, ab, Q, ac, R, ad, S, T, e, o int32
	var p, q, r, N, ae, v, w, af, x, b, ag, y, ah, z, ai, h int32
	var aj, ak, al, am, an, i, ao, ap, aq, ar, as, j, at, au, av, aw int32
	var ax, k, ay, A, B, az, C, c, aA, D, aB, E, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, U, aN, aO, aP, aQ, aR, F, aS, G int32
	var H, aT, I, d, aU, J, K, aV, l, L, aW, f, V, n, aX, aY int32
	var aZ, a0, a1, W, a2, a3, a4, a5, a6, X, a7, a8, a9, ba, bb, Y int32
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = 16711935
	t = 8
	u = 24
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	S = 1
	T = ad >> (uint(S) % 32)
	e = l2
	o = ac ^ (base.I32_rotr(R&g, t) | base.I32_rotr(R, u)&g)
	p = Z ^ (base.I32_rotr(O&g, t) | base.I32_rotr(O, u)&g)
	q = aa ^ (base.I32_rotr(P&g, t) | base.I32_rotr(P, u)&g)
	r = ab ^ (base.I32_rotr(Q&g, t) | base.I32_rotr(Q, u)&g)
	N = T - S
	for {
		s--
		if s < 0 {
			s = base.StepsOut(m, s)
		}
		ae = *(*int32)(unsafe.Add(a, uint32(e+28)))
		v = 255
		w = 2
		af = *(*int32)(unsafe.Add(a, uint32(q&v<<(uint(w)%32))+uint32(_consts[25])))
		x = 6
		b = 1020
		ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(x)%32))&b)+uint32(_consts[26])))
		y = 14
		ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(y)%32))&b)+uint32(_consts[27])))
		z = 22
		ai = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(z)%32))&b)+uint32(_consts[28])))
		h = ae ^ (af ^ (ag ^ (ah ^ ai)))
		aj = *(*int32)(unsafe.Add(a, uint32(e+24)))
		ak = *(*int32)(unsafe.Add(a, uint32(r&v<<(uint(w)%32))+uint32(_consts[25])))
		al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(x)%32))&b)+uint32(_consts[26])))
		am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(y)%32))&b)+uint32(_consts[27])))
		an = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(z)%32))&b)+uint32(_consts[28])))
		i = aj ^ (ak ^ (al ^ (am ^ an)))
		ao = *(*int32)(unsafe.Add(a, uint32(e+20)))
		ap = *(*int32)(unsafe.Add(a, uint32(o&v<<(uint(w)%32))+uint32(_consts[25])))
		aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(x)%32))&b)+uint32(_consts[26])))
		ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(y)%32))&b)+uint32(_consts[27])))
		as = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(z)%32))&b)+uint32(_consts[28])))
		j = ao ^ (ap ^ (aq ^ (ar ^ as)))
		at = *(*int32)(unsafe.Add(a, uint32(e+16)))
		au = *(*int32)(unsafe.Add(a, uint32(p&v<<(uint(w)%32))+uint32(_consts[25])))
		av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(x)%32))&b)+uint32(_consts[26])))
		aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(y)%32))&b)+uint32(_consts[27])))
		ax = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(z)%32))&b)+uint32(_consts[28])))
		k = at ^ (au ^ (av ^ (aw ^ ax)))
		if N != 0 {
			ay = *(*int32)(unsafe.Add(a, uint32(e+44)))
			A = 255
			B = 2
			az = *(*int32)(unsafe.Add(a, uint32(i&A<<(uint(B)%32))+uint32(_consts[25])))
			C = 6
			c = 1020
			aA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(C)%32))&c)+uint32(_consts[26])))
			D = 14
			aB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(D)%32))&c)+uint32(_consts[27])))
			E = 22
			aC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(E)%32))&c)+uint32(_consts[28])))
			aD = *(*int32)(unsafe.Add(a, uint32(e+40)))
			aE = *(*int32)(unsafe.Add(a, uint32(j&A<<(uint(B)%32))+uint32(_consts[25])))
			aF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(C)%32))&c)+uint32(_consts[26])))
			aG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(D)%32))&c)+uint32(_consts[27])))
			aH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(E)%32))&c)+uint32(_consts[28])))
			aI = *(*int32)(unsafe.Add(a, uint32(e+36)))
			aJ = *(*int32)(unsafe.Add(a, uint32(k&A<<(uint(B)%32))+uint32(_consts[25])))
			aK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(C)%32))&c)+uint32(_consts[26])))
			aL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(D)%32))&c)+uint32(_consts[27])))
			aM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(E)%32))&c)+uint32(_consts[28])))
			U = e + 32
			aN = *(*int32)(unsafe.Add(a, uint32(U)))
			aO = *(*int32)(unsafe.Add(a, uint32(h&A<<(uint(B)%32))+uint32(_consts[25])))
			aP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(C)%32))&c)+uint32(_consts[26])))
			aQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(D)%32))&c)+uint32(_consts[27])))
			aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(E)%32))&c)+uint32(_consts[28])))
			e = U
			o = aN ^ (aO ^ (aP ^ (aQ ^ aR)))
			p = ay ^ (az ^ (aA ^ (aB ^ aC)))
			q = aD ^ (aE ^ (aF ^ (aG ^ aH)))
			r = aI ^ (aJ ^ (aK ^ (aL ^ aM)))
			N = N - 1
			continue
		}
		break
		break
	}
	F = l2 + T<<5
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 255
	H = 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h&G<<(uint(H)%32))+uint32(_consts[27]))))
	I = 14
	d = 1020
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(I)%32))&d)+uint32(_consts[29]))))
	J = 16
	K = 22
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(K)%32))&d)+uint32(_consts[30]))))
	l = 24
	L = 6
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(L)%32))&d)+uint32(_consts[31]))))
	f = 8
	V = aS ^ (aT | (aU<<(uint(J)%32) | aV<<(uint(l)%32) | aW<<(uint(f)%32)))
	n = 16711935
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(V&n, f) | base.I32_rotr(V, l)&n
	aX = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k&G<<(uint(H)%32))+uint32(_consts[27]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(I)%32))&d)+uint32(_consts[29]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(K)%32))&d)+uint32(_consts[30]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(L)%32))&d)+uint32(_consts[31]))))
	W = aX ^ (aY | (aZ<<(uint(J)%32) | a0<<(uint(l)%32) | a1<<(uint(f)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_rotr(W&n, f) | base.I32_rotr(W, l)&n
	a2 = *(*int32)(unsafe.Add(a, uint32(F+f)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j&G<<(uint(H)%32))+uint32(_consts[27]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(I)%32))&d)+uint32(_consts[29]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(K)%32))&d)+uint32(_consts[30]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(L)%32))&d)+uint32(_consts[31]))))
	X = a2 ^ (a3 | (a4<<(uint(J)%32) | a5<<(uint(l)%32) | a6<<(uint(f)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.I32_rotr(X&n, f) | base.I32_rotr(X, l)&n
	a7 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i&G<<(uint(H)%32))+uint32(_consts[27]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(I)%32))&d)+uint32(_consts[29]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(K)%32))&d)+uint32(_consts[30]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(L)%32))&d)+uint32(_consts[31]))))
	Y = a7 ^ (a8 | (a9<<(uint(J)%32) | ba<<(uint(l)%32) | bb<<(uint(f)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = base.I32_rotr(Y&n, f) | base.I32_rotr(Y, l)&n
	m.StepsLeft = s
	return
}
func Fn8926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, f, r, G, c, H, ah, I, d, J, bc, bd, be, bf, ai, bg int32
	var bh, bi, aj, bj, bk, bl, ak, bm, bn, bo, al, bp, bq, br, am, bs int32
	var bt, bu, an, bv, bw, bx, ao, by, bz, bA, ap, bB, bC, bD, aq, bE int32
	var bF, bG, ar, bH, bI, bJ, as, bK, bL, bM, at, bN, bO, bP, au, bQ int32
	var bR, bS, av, bT, bU, bV, aw, ax, bW, bX, bY, K, ay, L, N, s int32
	var O, h, P, az, Q, o, R, bZ, b0, b1, aA, b2, b3, aB, b4, b5 int32
	var aC, b6, b7, S, aD, T, U, V, W, X, t, u, Y, aE, b8, j int32
	var aF, v, b9, aG, aH, aI, ca, aJ, cb, cc, w, cd, aK, ce, cf, cg int32
	var aL, Z, aM, aN, aa, i, k, aO, ch, ci, cj, ck, aP, cl, cm, cn int32
	var aQ, co, cp, cq, aR, cr, cs, ct, ab, aS, aT, ac, x, y, p, g int32
	var l, e, cu, n, aU, cv, aV, ad, cw, aW, cx, cy, z, cz, aX, cA int32
	var cB, cC, A, aY, q, aZ, cD, a0, cE, cF, cG, B, a1, a2, C, cH int32
	var a3, a4, a5, D, ae, a6, af, E, F, cI, a7, cJ, a8, cK, a9, cL int32
	var ag, ba int32
	var cM, cN int64
	bb = m.G0
	f = bb - 16
	m.G0 = f
	if l2 == 0 {
		goto c
	}
	if l0 != l1 {
		goto e
	}
	if (l0|l4)&3 != 0 {
		goto f
	}
	if uint32(l2) < 16 {
		g = l0
		l = l1
		e = l2
		goto b
	}
	i = l0
	k = l1
	aO = l2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, i, f, l3)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	cj = *(*int32)(unsafe.Add(a, uint32(l4)))
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cj ^ ck
	*(*int32)(unsafe.Add(a, uint32(l4))) = ci
	aP = 4
	cl = *(*int32)(unsafe.Add(a, uint32(i+aP)))
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(k+aP))) = cm ^ cn
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cl
	aQ = 8
	co = *(*int32)(unsafe.Add(a, uint32(i+aQ)))
	cp = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(k+aQ))) = cp ^ cq
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = co
	aR = 12
	cr = *(*int32)(unsafe.Add(a, uint32(i+aR)))
	cs = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(k+aR))) = cs ^ ct
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = cr
	ab = 16
	aS = k + ab
	aT = i + ab
	ac = aO - ab
	if 15 < uint32(ac) {
		i = aT
		k = aS
		aO = ac
		goto g
	}
	x = aT
	y = aS
	p = ac
d:
	if p == 0 {
		goto c
	}
	g = x
	l = y
	e = p
b:
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, g, f, l3)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if e == 1 {
		goto h
	}
	n = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = g + n
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = l + n
	ad = l4 + n
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aW = n + f
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	cy = cw ^ cx
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cv)
	z = 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aU+z))))
	aX = ad + z
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aW+z))))
	cC = cA ^ cB
	*(*uint8)(unsafe.Add(a, uint32(aV+z))) = uint8(cC)
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(cz)
	A = n + 2
	if e&-2 != A {
		n = A
		goto i
	}
	aY = A - e
	if e&1 == 0 {
		goto j
	}
	q = A
	aZ = aY + 17
k:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(g+q))))
	a0 = l4 + q
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(q+f))))
	cG = cE ^ cF
	*(*uint8)(unsafe.Add(a, uint32(l+q))) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(cD)
	B = aZ
l:
	a1 = (B - e) & 3
	if a1 != 0 {
		goto m
	}
	D = e
n:
	if 4294967292 < uint32(e-B) {
		goto c
	}
	ae = g
	a6 = B
	af = l4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = af + D
	F = ae + D
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cI)
	a7 = 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(F+a7))))
	*(*uint8)(unsafe.Add(a, uint32(E+a7))) = uint8(cJ)
	a8 = 2
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(F+a8))))
	*(*uint8)(unsafe.Add(a, uint32(E+a8))) = uint8(cK)
	a9 = 3
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(F+a9))))
	*(*uint8)(unsafe.Add(a, uint32(E+a9))) = uint8(cL)
	ag = 4
	ba = a6 - ag
	if D != ba {
		ae = ae + ag
		a6 = ba
		af = af + ag
		goto o
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return
e:
	if (l1|l4|l0)&3 != 0 {
		goto p
	}
	if uint32(l2) < 16 {
		g = l0
		l = l1
		e = l2
		goto b
	}
	O = l0
	P = l1
	Q = l2
	R = l4
	s = O
	h = P
	az = Q
	o = R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, s, h, l3)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b0 ^ b1
	aA = h + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 ^ b3
	aB = h + 8
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = b4 ^ b5
	aC = h + 12
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(aC))) = b6 ^ b7
	S = 16
	aD = h + S
	T = s + S
	U = az - S
	if 15 < uint32(U) {
		O = T
		P = aD
		Q = U
		R = s
		s = O
		h = P
		az = Q
		o = R
		goto q
	}
	V = T
	W = aD
	X = U
	t = T - 16
r:
	if t == l4 {
		x = V
		y = W
		p = X
		goto d
	}
	cM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cN
	x = V
	y = W
	p = X
	goto d
p:
	if uint32(l2) < 16 {
		g = l0
		l = l1
		e = l2
		goto b
	}
	G = l0
	H = l1
	I = l2
	J = l4
	r = G
	c = H
	ah = I
	d = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, r, c, l3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bf = bd ^ be
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bf)
	ai = c + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bi = bg ^ bh
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bi)
	aj = c + 2
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bl = bj ^ bk
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bl)
	ak = c + 3
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bo = bm ^ bn
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bo)
	al = c + 4
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	br = bp ^ bq
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(br)
	am = c + 5
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	bu = bs ^ bt
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bu)
	an = c + 6
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	bx = bv ^ bw
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bx)
	ao = c + 7
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	bA = by ^ bz
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bA)
	ap = c + 8
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bD = bB ^ bC
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bD)
	aq = c + 9
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	bG = bE ^ bF
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bG)
	ar = c + 10
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	bJ = bH ^ bI
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bJ)
	as = c + 11
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	bM = bK ^ bL
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bM)
	at = c + 12
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	bP = bN ^ bO
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bP)
	au = c + 13
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	bS = bQ ^ bR
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bS)
	av = c + 14
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	bV = bT ^ bU
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bV)
	aw = 15
	ax = c + aw
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	bY = bW ^ bX
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bY)
	K = 16
	ay = c + K
	L = r + K
	N = ah - K
	if uint32(aw) < uint32(N) {
		G = L
		H = ay
		I = N
		J = r
		r = G
		c = H
		ah = I
		d = J
		goto s
	}
	V = L
	W = ay
	X = N
	t = L - 16
	goto r
a:
	m.StepsLeft = b
	return
f:
	if uint32(l2) < 16 {
		g = l0
		l = l1
		e = l2
		goto b
	}
	u = l0
	Y = l1
	aE = l2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, u, f, l3)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	j = -16
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = u + j
	v = 16
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+v))))
	aG = Y + j
	aH = l4 + j
	aI = aH + v
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aJ = j + f
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+v))))
	cc = ca ^ cb
	*(*uint8)(unsafe.Add(a, uint32(aG+v))) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(b9)
	w = 17
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aF+w))))
	aK = aH + w
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+w))))
	cg = ce ^ cf
	*(*uint8)(unsafe.Add(a, uint32(aG+w))) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(cd)
	aL = j + 2
	if aL != 0 {
		j = aL
		goto u
	}
	Z = 16
	aM = Y + Z
	aN = u + Z
	aa = aE - Z
	if 15 < uint32(aa) {
		u = aN
		Y = aM
		aE = aa
		goto t
	}
	x = aN
	y = aM
	p = aa
	goto d
j:
	B = aY + 16
	goto l
h:
	q = 0
	aZ = 17 - e
	goto k
m:
	a2 = a1
	C = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(g+C))))
	*(*uint8)(unsafe.Add(a, uint32(l4+C))) = uint8(cH)
	a3 = 1
	a4 = C + a3
	a5 = a2 - a3
	if a5 != 0 {
		a2 = a5
		C = a4
		goto v
	}
	D = a4
	goto n
}
func Fn8932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, r, aV, aW, aX, s, A, B, C, D, E, h int32
	var i, o, f, F, G, t, O, aY, aZ, P, a0, d, Q, a1, R, a2 int32
	var S, a3, T, a4, U, a5, V, a6, W, a7, X, a8, Y, a9, Z, ba int32
	var aa, bb, ab, bc, ac, bd, ad, be, bf, bg, bh, bi, u, ae, af, j int32
	var k, ag, bj, bk, ah, bl, c, ai, bm, aj, bn, ak, bo, al, bp, am int32
	var bq, an, br, ao, bs, ap, bt, aq, bu, ar, bv, as, bw, at, bx, au int32
	var by, av, bz, bA, bB, bC, aw, bD, bE, bF, bG, ax, bH, bI, H, ay int32
	var az, I, J, K, g, l, bJ, bK, aA, aB, bL, e, aC, bM, aD, bN int32
	var aE, bO, aF, bP, aG, bQ, aH, bR, aI, bS, aJ, bT, aK, bU, aL, bV int32
	var aM, bW, aN, bX, aO, bY, aP, bZ, b0, b1, b2, b3, aQ, n, aR, p int32
	var aS, aT, b4, aU, b5, b6, L, b7, b8, b9, N, q int32
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(w == v)|base.B2i32(l2 == v) == v {
		goto d
	}
	h = l0
	i = l1
	o = w
	f = l2
b:
	if (i|l5|h)&3 != 0 {
		goto e
	}
	if 16 <= uint32(f) {
		goto f
	}
	J = h
	K = i
	g = o
	l = f
g:
	if l == 0 {
		q = g
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l5, l3)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+15)))
	aA = 1
	aB = bK + aA
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(aB)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	e = 8
	aC = bL + int32(uint32(aB)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(aC)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	aD = bM + int32(uint32(aC)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(aD)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	aE = bN + int32(uint32(aD)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(aE)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+11)))
	aF = bO + int32(uint32(aE)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(aF)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+10)))
	aG = bP + int32(uint32(aF)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(aG)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+9)))
	aH = bQ + int32(uint32(aG)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(aH)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	aI = bR + int32(uint32(aH)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(aI)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	aJ = bS + int32(uint32(aI)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(aJ)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	aK = bT + int32(uint32(aJ)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(aK)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	aL = bU + int32(uint32(aK)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(aL)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	aM = bV + int32(uint32(aL)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(aM)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	aN = bW + int32(uint32(aM)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(aN)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	aO = bX + int32(uint32(aN)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(aO)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	aP = bY + int32(uint32(aO)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(aP)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	b0 = bZ + int32(uint32(aP)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(b0)
	if l&aA != 0 {
		goto h
	}
	n = g
	aR = l
i:
	if l == 1 {
		q = n
		goto a
	}
	p = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = p + (K + n)
	aT = p + (l5 + n)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = p + (J + n)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	b6 = b4 ^ b5
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(b6)
	L = 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT+L))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+L))))
	b9 = b7 ^ b8
	*(*uint8)(unsafe.Add(a, uint32(aS+L))) = uint8(b9)
	N = p + 2
	if aR != N {
		p = N
		goto j
	}
	q = N + n
a:
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	m.StepsLeft = b
	return
d:
	x = l0
	y = l1
	z = l2
	r = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l5+r))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aX = aV ^ aW
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aX)
	s = 1
	A = z - s
	B = y + s
	C = x + s
	D = 15
	E = (r + s) & D
	if r&D == D {
		h = C
		i = B
		o = E
		f = A
		goto b
	}
	if z != 1 {
		x = C
		y = B
		z = A
		r = E
		goto k
	}
	h = C
	i = B
	o = E
	f = A
	goto b
e:
	if f == 0 {
		q = o
		goto a
	}
	F = h
	G = i
	t = o
	O = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto m
	}
n:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l5+t))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bi = bg ^ bh
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bi)
	u = 1
	ae = (t + u) & 15
	af = O - u
	if af != 0 {
		F = F + u
		G = G + u
		t = ae
		O = af
		goto l
	}
	q = ae
	goto a
m:
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l5, l3)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY == 0 {
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+15)))
		P = aZ + 1
		*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(P)
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
		d = 8
		Q = a0 + int32(uint32(P)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(Q)
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
		R = a1 + int32(uint32(Q)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(R)
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
		S = a2 + int32(uint32(R)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(S)
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+11)))
		T = a3 + int32(uint32(S)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(T)
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+10)))
		U = a4 + int32(uint32(T)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(U)
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+9)))
		V = a5 + int32(uint32(U)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(V)
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
		W = a6 + int32(uint32(V)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(W)
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
		X = a7 + int32(uint32(W)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(X)
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
		Y = a8 + int32(uint32(X)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(Y)
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
		Z = a9 + int32(uint32(Y)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(Z)
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
		aa = ba + int32(uint32(Z)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(aa)
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
		ab = bb + int32(uint32(aa)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(ab)
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
		ac = bc + int32(uint32(ab)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(ac)
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
		ad = bd + int32(uint32(ac)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(ad)
		be = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
		bf = be + int32(uint32(ad)>>(uint(d)%32))
		*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bf)
		goto n
	}
c:
	m.StepsLeft = b
	return
f:
	j = h
	k = i
	ag = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l5, l3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+15)))
	ah = bk + 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(ah)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	c = 8
	ai = bl + int32(uint32(ah)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(ai)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	aj = bm + int32(uint32(ai)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(aj)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	ak = bn + int32(uint32(aj)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(ak)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+11)))
	al = bo + int32(uint32(ak)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(al)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+10)))
	am = bp + int32(uint32(al)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(am)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+9)))
	an = bq + int32(uint32(am)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(an)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	ao = br + int32(uint32(an)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(ao)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	ap = bs + int32(uint32(ao)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(ap)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	aq = bt + int32(uint32(ap)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(aq)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	ar = bu + int32(uint32(aq)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(ar)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	as = bv + int32(uint32(ar)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(as)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	at = bw + int32(uint32(as)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(at)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	au = bx + int32(uint32(at)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(au)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	av = by + int32(uint32(au)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(av)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	bA = bz + int32(uint32(av)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l5)))
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bB ^ bC
	aw = 4
	bD = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(j+aw)))
	*(*int32)(unsafe.Add(a, uint32(k+aw))) = bD ^ bE
	bF = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(j+c)))
	*(*int32)(unsafe.Add(a, uint32(k+c))) = bF ^ bG
	ax = 12
	bH = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(j+ax)))
	*(*int32)(unsafe.Add(a, uint32(k+ax))) = bH ^ bI
	H = 16
	ay = j + H
	az = k + H
	I = ag - H
	if 15 < uint32(I) {
		j = ay
		k = az
		ag = I
		goto o
	}
	J = ay
	K = az
	g = 0
	l = I
	goto g
h:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+g))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(J+g))))
	b3 = b1 ^ b2
	*(*uint8)(unsafe.Add(a, uint32(K+g))) = uint8(b3)
	aQ = 1
	n = g + aQ
	aR = l - aQ
	goto i
}
func Fn9736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a3, h, a4, a5, I, k, a6, a7, J, a8, a9, ba, bb, K, bc int32
	var bd, be, bf, L, bg, N, j, A, O, l, P, bh, Q, bi, bj, R int32
	var bk, d, bl, S, bm, bn, bo, bp, bq, br, B, bs, bt, bu, bv, C int32
	var T, bw, i, bx, by, U, bz, bA, bB, V, bC, W, D, q, E, X int32
	var bD, Y, Z, o, bE, aa, bF, bG, ab, ac, bH, bI, ad, ae, bJ, bK int32
	var af, ag, ah, ai, aj, r, ak, bL, F, al, bM, bN, p, s, am, bO int32
	var bP, bQ, bR, bS, an, bT, ao, t, ap, bU, bV, aq, bW, bX, bY, bZ int32
	var b0, b1, G, b2, b3, b4, b5, ar, H, b6, b7, as, b8, at, au, av int32
	var aw, b9, ca, ax, ay, cb, cc, az, cd, g, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, aA, cw, cx, cy int32
	var aB, cz, aC, cA, aD, cB, cC, e, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, aN, u, aO, v, c3 int32
	var w, c4, aP, c5, c6, aQ, c7, c8, aR, c9, da, aS, aT, aU, x, aV int32
	var y, db, z, dc, aW, dd, de, aX, df, dg, aY, dh, di, aZ, a0, dj int32
	var a1, dk, a2, dl, f, dm, dn, n int32
	c = 0
	a3 = m.G0
	h = a3 - 80
	m.G0 = h
	m.StepsLeft = b - 1
	a4 = Fn9737(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		n = c
		goto c
	}
	I = l0 + 4
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	if k == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a9 == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bd == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(I)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == l2 {
		goto e
	}
	P = 0
	if k == P {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = bh
m:
	if base.B2i32(base.B2i32(l2 != 21)|base.B2i32(l != 24) == P)&base.B2i32(Q == 44) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8819091)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 139, R, R)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	n = c
c:
	m.G0 = h + 80
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8640259)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 155, J, J)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = c
	goto c
j:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8640259)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 128, K, K)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	n = c
	goto c
k:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8640259)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 156, L, L)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	n = c
	goto c
e:
	m.StepsLeft = b - 1
	d = Fn8530(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if d == 0 {
		n = c
		goto c
	}
	S = 0
	m.StepsLeft = b - 1
	bm = Fn8545(m, d, k, N, S, S)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	bo = Fn8571(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != l {
		goto n
	}
o:
	B = 0
	m.StepsLeft = b - 1
	bs = Fn8545(m, d, B, B, O, B)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	bu = Fn8550(m, d)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		f = c
		goto b
	}
	C = 0
	if d == C {
		i = C
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T == 0 {
		i = C
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i = bw
f:
	if i == 0 {
		goto p
	}
	if uint32(i) <= uint32(j-1) {
		goto q
	}
	if j != i {
		goto r
	}
	if j == 0 {
		goto d
	}
	base.MemoryCopy(m, h+16, A, j)
d:
	if l2 == 0 {
		goto g
	}
	al = h + 48
	m.StepsLeft = b - 1
	bM = Fn8539(m, d, al, h+12, h+16, i)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		f = c
		goto b
	}
	p = al
	s = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	bO = Fn8543(m, d, p, h+12)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		f = c
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bQ != 0 {
		goto t
	}
	ao = l2 - s
	if uint32(am) < uint32(ao) {
		goto u
	}
	t = ao
v:
	if t != 0 {
		goto w
	}
x:
	ap = t + s
	if uint32(l2) <= uint32(ap) {
		goto g
	}
	m.StepsLeft = b - 1
	bU = Fn8528(m, d)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		f = c
		goto b
	}
	aq = 0
	m.StepsLeft = b - 1
	bW = Fn8545(m, d, k, N, aq, aq)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	bY = Fn8571(m, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != l {
		goto y
	}
z:
	G = 0
	m.StepsLeft = b - 1
	b2 = Fn8545(m, d, G, G, O, G)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	b4 = Fn8550(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		f = c
		goto b
	}
	ar = h + 16
	if p == ar {
		goto A
	}
	H = ar
B:
	m.StepsLeft = b - 1
	b6 = Fn8539(m, d, H, h+12, p, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		p = H
		s = ap
		goto s
	}
	f = c
b:
	m.StepsLeft = b - 1
	Fn8531(m, d)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, h+16, 64)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	n = f
	goto c
l:
	Q = 0
	goto m
n:
	m.StepsLeft = b - 1
	bq = Fn8549(m, d, l)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq <= 0 {
		f = c
		goto b
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8819091)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 155, U, U)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = c
	goto b
q:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8819091)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 157, V, V)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = c
	goto b
r:
	D = i
	E = j
	W = D
	q = E
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = base.I32_rem_u_s(W, q)
	if X != 0 {
		D = q
		E = X
		W = D
		q = E
		goto C
	}
	if i != 0 {
		goto D
	}
E:
	bD = base.I32_div_u_s(j*i, q)
	Y = bD - 1
	if Y < 0 {
		goto d
	}
	Z = 0
	o = Y
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = base.I32_rem_u_s(o, i)
	aa = h + 16 + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bG = base.I32_div_u_s(o, j)
	ab = bG * 13
	ac = o - int32(uint32(ab)>>3)
	bH = base.I32_rem_u_s(ac, j)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(A+bH))))
	ad = ab & 7
	ae = 1
	bJ = base.I32_rem_u_s(ac-ae, j)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(A+bJ))))
	af = 8
	ag = Z + bF + (int32(uint32(bI)>>(uint(ad)%32)) | bK<<(uint(af-ad)%32)&254)
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ag)
	ah = int32(uint32(ag) >> (uint(af) % 32))
	if o != 0 {
		Z = ah
		o = o - ae
		goto F
	}
	ai = 0
	aj = i - 1
	if base.B2i32(ah == ai)|base.B2i32(aj < ai) != 0 {
		goto d
	}
	r = aj
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = h + 16 + r
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	F = bL + 1
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(F)
	if r == 0 {
		goto d
	}
	if F&255 != F {
		r = r - 1
		goto G
	}
	goto d
D:
	base.MemoryFill(m, h+16, int32(0), i)
	goto E
g:
	as = 1
	if k == 0 {
		goto H
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	at = b8
I:
	if base.B2i32(l2 != l)|base.B2i32(at != 44) != 0 {
		f = as
		goto b
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+14))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(au)
	*(*uint8)(unsafe.Add(a, uint32(l1)+22)) = uint8(aw)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	ax = 4
	ay = 16
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	az = 2
	cd = b9<<6&64 | (au<<5&32 | (ca<<(uint(ax)%32)&ay | (cb<<3&8 | (cc<<(uint(az)%32)&ax | av<<1&az)))) | aw<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(cd)
	g = l1 + ay
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cf)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cj)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(ct)
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+11)))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+7))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cv
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(cu)
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(aA)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aB = 4
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aC = 8
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aD = 2
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	cC = cw<<6&64 | (cx<<5&32 | (cy<<(uint(aB)%32)&16 | (cz<<3&aC | (cA<<(uint(aD)%32)&aB | cB<<1&aD)))) | aA<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(cC)
	e = l1 + aC
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cG)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(cS)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aH = 4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aK = 2
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	cT = aE<<6&64 | (aF<<5&32 | (aG<<(uint(aH)%32)&16 | (aI<<3&8 | (aJ<<(uint(aK)%32)&aH | aL<<1&aK)))) | aM<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(cV)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(c2)
	aN = 0
	u = aN
	aO = aN
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l1 + u
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = e + u
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aP = 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aP))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(w+aP))))
	aQ = 2
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aQ))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(w+aQ))))
	aR = 3
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aR))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(w+aR))))
	aS = aO | (c3 ^ c4) | (c5 ^ c6) | (c7 ^ c8) | (c9 ^ da)
	aT = u + 4
	if 8 != aT {
		u = aT
		aO = aS
		goto J
	}
	if aS&255 != 0 {
		goto K
	}
h:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a1 = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, a1, 8819091)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a2 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 121, a2, a2)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	f = a1
	goto b
t:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8819091)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 107, an, an)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = c
	goto b
u:
	t = am
	goto v
w:
	base.MemoryCopy(m, l1+s, p, t)
	goto x
y:
	m.StepsLeft = b - 1
	b0 = Fn8549(m, d, l)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 <= 0 {
		f = c
		goto b
	}
	goto z
A:
	H = p + 32
	goto B
H:
	at = 0
	goto I
K:
	aU = 0
	x = aU
	aV = aU
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = e + x
	db = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = g + x
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aW = 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(y+aW))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(z+aW))))
	aX = 2
	df = int32(*(*uint8)(unsafe.Add(a, uint32(y+aX))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(z+aX))))
	aY = 3
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(y+aY))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(z+aY))))
	aZ = aV | (db ^ dc) | (dd ^ de) | (df ^ dg) | (dh ^ di)
	a0 = x + 4
	if 8 != a0 {
		x = a0
		aV = aZ
		goto L
	}
	if aZ&255 != 0 {
		f = as
		goto b
	}
	goto h
	goto h
}
func Fn11296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	J := m.StepsLeft
	a := m.M
	var eE, f, b7, X, bM, b8, Y, b9, Z, aa, ab, G, ca, cb, cc, cd int32
	var ac, bN, ce, cf, ad, cg, eF, eG, ae, g, b, eH, eI, eJ, eK, eL int32
	var eM, h, eN, i, j, eO, k, eP, ch, eQ, eR, af, eS, eT, eU, eV int32
	var ci, eW, ag, eX, eY, eZ, e0, cj, e1, e2, ah, e3, e4, e5, e6, ck int32
	var e7, e8, ai, e9, fa, fb, fc, cl, fd, aj, fe, ff, fg, fh, cm, fi int32
	var fj, ak, fk, fl, fm, fn, cn, fo, fp, al, fq, fr, fs, ft, co, fu int32
	var am, fv, fw, fx, fy, cp, fz, fA, an, fB, fC, fD, fE, cq, fF, fG int32
	var ao, fH, fI, fJ, fK, bO, fL, ap, fM, fN, fO, fP, bP, fQ, fR, fS int32
	var aq, ar, l, fT, fU, as, fV, at, au, fW, av, fX, cr, fY, fZ, aw int32
	var f0, f1, f2, f3, cs, f4, ax, f5, f6, f7, f8, ct, f9, ga, ay, gb int32
	var gc, gd, ge, cu, cv, cw, L, N, Q, gf, cx, gg, cy, gh, gi, gj int32
	var gk, cz, cA, cB, bQ, I, K, F, cC, az, cD, cE, cF, R, cG, S int32
	var cH, gl, cI, cJ, cK, gm, cL, cM, cN, gn, cO, cP, cQ, gp, cR, cS int32
	var cT, cU, gq, cV, cW, cX, cY, gr, cZ, c0, c1, gs, c2, c3, aA, c4 int32
	var gt, gu, aB, n, c, gv, gw, gx, gy, gz, gA, o, gB, p, q, gC int32
	var r, gD, c5, gE, gF, aC, gG, gH, gI, gJ, c6, gK, aD, gL, gM, gN int32
	var gO, c7, gP, gQ, aE, gR, gS, gT, gU, c8, gV, gW, aF, gX, gY, gZ int32
	var g0, c9, g1, aG, g2, g3, g4, g5, da, g6, g7, aH, g8, g9, ha, hb int32
	var db, hc, hd, aI, he, hf, hg, hh, dc, hi, aJ, hj, hk, hl, hm, dd int32
	var hn, ho, aK, hp, hq, hr, hs, de, ht, hu, aL, hv, hw, hx, hy, bR int32
	var hz, aM, hA, hB, hC, hD, bS, hE, hF, hG, aN, aO, s, hH, hI, aP int32
	var hJ, aQ, aR, hK, aS, hL, df, hM, hN, aT, hO, hP, hQ, hR, dg, hS int32
	var aU, hT, hU, hV, hW, dh, hX, hY, aV, hZ, h0, h1, h2, di, dj, T int32
	var U, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, aW, H, dB, dC, dD, dE, aX, bT, dF, bU, dG, bV, aY, bW int32
	var dH, h3, h4, h5, aZ, a0, t, h6, h7, a1, h8, a2, a3, h9, a4, ia int32
	var dI, ib, a5, ic, id, ie, ig, dJ, ih, ii, a6, ij, ik, il, im, dK int32
	var in, io, a7, ip, iq, ir, is, bX, dL, it, iu, iv, iw, ix, iy, iz int32
	var a8, u, d, iA, v, w, iB, x, iC, y, iD, dM, iE, iF, a9, iG int32
	var iH, iI, iJ, dN, iK, iL, ba, iM, iN, iO, iP, dO, iQ, bb, iR, iS int32
	var iT, iU, dP, iV, iW, bc, iX, iY, iZ, i0, dQ, i1, i2, bd, i3, i4 int32
	var i5, i6, dR, i7, be, i8, i9, ja, jb, dS, jc, jd, bf, je, jf, jg int32
	var jh, dT, ji, jj, bg, jk, jl, jm, jn, dU, jo, bh, jp, jq, jr, js int32
	var dV, jt, ju, bi, jv, jw, jx, jy, dW, bj, jz, jA, jB, jC, dX, jD int32
	var bk, jE, bl, V, jF, dY, jG, dZ, jH, jI, jJ, jK, d0, d1, d2, bY int32
	var bZ, b0, bm, d3, b1, bn, d4, bo, d5, b2, d6, b3, bp, b4, d7, jL int32
	var jM, jN, bq, br, z, jO, jP, bs, jQ, bt, bu, jR, bv, jS, d8, jT int32
	var bw, jU, jV, jW, jX, d9, jY, jZ, bx, j0, j1, j2, j3, ea, j4, j5 int32
	var by, j6, j7, j8, j9, b5, eb, ka, kb, kc, kd, ke, kf, kg, bz, A int32
	var e, kh, B, C, ki, D, kj, E, kk, ec, kl, km, bA, kn, ko, kp int32
	var kq, ed, kr, ks, bB, kt, ku, kv, kw, ee, kx, bC, ky, kz, kA, kB int32
	var ef, kC, kD, bD, kE, kF, kG, kH, eg, kI, kJ, bE, kK, kL, kM, kN int32
	var eh, kO, bF, kP, kQ, kR, kS, ei, kT, kU, bG, kV, kW, kX, kY, ej int32
	var kZ, k0, bH, k1, k2, k3, k4, ek, k5, bI, k6, k7, k8, k9, el, la int32
	var lb, bJ, lc, ld, le, lf, em, bK, lg, lh, li, lj, W, en, lk, b6 int32
	var ll, bL, eo, lm, ep, eq, ln, er, es, lo, et, eu, ev, ew, lp, ex int32
	var ey, lq, ez, lr, O, P, eA, ls, eB, lt, eC, lu, lv, lw, lx, eD int32
	eE = m.G0
	f = eE - 16
	m.G0 = f
	b7 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	X = 16711935
	bM = 8
	b8 = 24
	Y = base.I32_rotr(b7&X, bM) | base.I32_rotr(b7, b8)&X
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	Z = base.I32_rotr(b9&X, bM) | base.I32_rotr(b9, b8)&X
	aa = l2 - bM
	if l5 != 0 {
		goto n
	}
	if l2 < 8 {
		goto o
	}
	aW = l0
	H = l1
	dB = Z
	dC = Y
	dD = l2
p:
	J--
	if J < 0 {
		J = base.StepsOut(m, J)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = 16711935
	bT = 8
	dF = 24
	bU = base.I32_rotr(dE&aX, bT) | base.I32_rotr(dE, dF)&aX
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bU
	dG = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	bV = base.I32_rotr(dG&aX, bT) | base.I32_rotr(dG, dF)&aX
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bV
	aY = f + bT
	bW = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(aY)))
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if h3 == 0 {
		goto q
	}
	bX = bW
	dL = dH
r:
	it = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(l3)))
	iv = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	iw = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ix = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	iy = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	iz = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	a8 = base.I32_rotl(iy-bX, iz)
	u = 6
	d = 1020
	iA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(u)%32))&d)+uint32(_consts[33])))
	v = 255
	w = 2
	iB = *(*int32)(unsafe.Add(a, uint32(a8&v<<(uint(w)%32))+uint32(_consts[35])))
	x = 22
	iC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(x)%32))&d)+uint32(_consts[36])))
	y = 14
	iD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(y)%32))&d)+uint32(_consts[34])))
	dM = dL ^ (iA + iB ^ iC - iD)
	iE = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	iF = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	a9 = base.I32_rotl(dM^iE, iF)
	iG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(y)%32))&d)+uint32(_consts[34])))
	iH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(x)%32))&d)+uint32(_consts[36])))
	iI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(u)%32))&d)+uint32(_consts[33])))
	iJ = *(*int32)(unsafe.Add(a, uint32(a9&v<<(uint(w)%32))+uint32(_consts[35])))
	dN = bX ^ (iG ^ (iH + (iI - iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	iL = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	ba = base.I32_rotl(dN+iK, iL)
	iM = *(*int32)(unsafe.Add(a, uint32(ba&v<<(uint(w)%32))+uint32(_consts[35])))
	iN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(u)%32))&d)+uint32(_consts[33])))
	iO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(x)%32))&d)+uint32(_consts[36])))
	iP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(y)%32))&d)+uint32(_consts[34])))
	dO = iM ^ iN - iO + iP ^ dM
	iQ = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	bb = base.I32_rotl(ix-dO, iQ)
	iR = *(*int32)(unsafe.Add(a, uint32(bb&v<<(uint(w)%32))+uint32(_consts[35])))
	iS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(u)%32))&d)+uint32(_consts[33])))
	iT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(x)%32))&d)+uint32(_consts[36])))
	iU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(y)%32))&d)+uint32(_consts[34])))
	dP = iR + iS ^ iT - iU ^ dN
	iV = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	iW = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	bc = base.I32_rotl(dP^iV, iW)
	iX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(y)%32))&d)+uint32(_consts[34])))
	iY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(x)%32))&d)+uint32(_consts[36])))
	iZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(u)%32))&d)+uint32(_consts[33])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bc&v<<(uint(w)%32))+uint32(_consts[35])))
	dQ = iX ^ (iY + (iZ - i0)) ^ dO
	i1 = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	i2 = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	bd = base.I32_rotl(dQ+i1, i2)
	i3 = *(*int32)(unsafe.Add(a, uint32(bd&v<<(uint(w)%32))+uint32(_consts[35])))
	i4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(u)%32))&d)+uint32(_consts[33])))
	i5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(x)%32))&d)+uint32(_consts[36])))
	i6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(y)%32))&d)+uint32(_consts[34])))
	dR = i3 ^ i4 - i5 + i6 ^ dP
	i7 = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	be = base.I32_rotl(iw-dR, i7)
	i8 = *(*int32)(unsafe.Add(a, uint32(be&v<<(uint(w)%32))+uint32(_consts[35])))
	i9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(u)%32))&d)+uint32(_consts[33])))
	ja = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(x)%32))&d)+uint32(_consts[36])))
	jb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(y)%32))&d)+uint32(_consts[34])))
	dS = i8 + i9 ^ ja - jb ^ dQ
	jc = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	jd = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	bf = base.I32_rotl(dS^jc, jd)
	je = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(y)%32))&d)+uint32(_consts[34])))
	jf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(x)%32))&d)+uint32(_consts[36])))
	jg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(u)%32))&d)+uint32(_consts[33])))
	jh = *(*int32)(unsafe.Add(a, uint32(bf&v<<(uint(w)%32))+uint32(_consts[35])))
	dT = je ^ (jf + (jg - jh)) ^ dR
	ji = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	jj = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bg = base.I32_rotl(dT+ji, jj)
	jk = *(*int32)(unsafe.Add(a, uint32(bg&v<<(uint(w)%32))+uint32(_consts[35])))
	jl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(u)%32))&d)+uint32(_consts[33])))
	jm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(x)%32))&d)+uint32(_consts[36])))
	jn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(y)%32))&d)+uint32(_consts[34])))
	dU = jk ^ jl - jm + jn ^ dS
	jo = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bh = base.I32_rotl(iv-dU, jo)
	jp = *(*int32)(unsafe.Add(a, uint32(bh&v<<(uint(w)%32))+uint32(_consts[35])))
	jq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(u)%32))&d)+uint32(_consts[33])))
	jr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(x)%32))&d)+uint32(_consts[36])))
	js = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(y)%32))&d)+uint32(_consts[34])))
	dV = jp + jq ^ jr - js ^ dT
	jt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bi = base.I32_rotl(dV^jt, ju)
	jv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(y)%32))&d)+uint32(_consts[34])))
	jw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(x)%32))&d)+uint32(_consts[36])))
	jx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(u)%32))&d)+uint32(_consts[33])))
	jy = *(*int32)(unsafe.Add(a, uint32(bi&v<<(uint(w)%32))+uint32(_consts[35])))
	dW = jv ^ (jw + (jx - jy)) ^ dU
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = dW
	bj = base.I32_rotl(dW+iu, it)
	jz = *(*int32)(unsafe.Add(a, uint32(bj&v<<(uint(w)%32))+uint32(_consts[35])))
	jA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(u)%32))&d)+uint32(_consts[33])))
	jB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(x)%32))&d)+uint32(_consts[36])))
	jC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(y)%32))&d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aY))) = jz ^ jA - jB + jC ^ dV
	dX = 7
	jD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = dC ^ jD
	*(*uint8)(unsafe.Add(a, uint32(H+dX))) = uint8(bk)
	jE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = dB ^ jE
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(bl)
	V = 8
	jF = int32(uint32(bk) >> (uint(V) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+6))) = uint8(jF)
	dY = 16
	jG = int32(uint32(bk) >> (uint(dY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+5))) = uint8(jG)
	dZ = 24
	jH = int32(uint32(bk) >> (uint(dZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+4))) = uint8(jH)
	jI = int32(uint32(bl) >> (uint(V) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+2))) = uint8(jI)
	jJ = int32(uint32(bl) >> (uint(dY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+1))) = uint8(jJ)
	jK = int32(uint32(bl) >> (uint(dZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(jK)
	d0 = aW + V
	d1 = H + V
	d2 = dD - V
	if uint32(dX) < uint32(d2) {
		aW = d0
		H = d1
		dB = bU
		dC = bV
		dD = d2
		goto p
	}
	bY = d0
	bZ = d1
	b0 = bU
	bm = l2 & 7
	d3 = l2 - aa&-8 - 16
	b1 = bV
s:
	if bm == 0 {
		goto t
	}
	bn = 8
	d4 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bo = 16711935
	d5 = 24
	b2 = base.I32_rotr(d4&bo, bn) | base.I32_rotr(d4, d5)&bo
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b2
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)))
	b3 = base.I32_rotr(d6&bo, bn) | base.I32_rotr(d6, d5)&bo
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b3
	bp = f + bn
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	jL = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if jL == 0 {
		goto u
	}
	b5 = b4
	eb = d7
v:
	ka = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(l3)))
	kc = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ke = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	kf = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	kg = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	bz = base.I32_rotl(kf-b5, kg)
	A = 6
	e = 1020
	kh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(A)%32))&e)+uint32(_consts[33])))
	B = 255
	C = 2
	ki = *(*int32)(unsafe.Add(a, uint32(bz&B<<(uint(C)%32))+uint32(_consts[35])))
	D = 22
	kj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(D)%32))&e)+uint32(_consts[36])))
	E = 14
	kk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(E)%32))&e)+uint32(_consts[34])))
	ec = eb ^ (kh + ki ^ kj - kk)
	kl = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	km = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	bA = base.I32_rotl(ec^kl, km)
	kn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(E)%32))&e)+uint32(_consts[34])))
	ko = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(D)%32))&e)+uint32(_consts[36])))
	kp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(A)%32))&e)+uint32(_consts[33])))
	kq = *(*int32)(unsafe.Add(a, uint32(bA&B<<(uint(C)%32))+uint32(_consts[35])))
	ed = b5 ^ (kn ^ (ko + (kp - kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	ks = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	bB = base.I32_rotl(ed+kr, ks)
	kt = *(*int32)(unsafe.Add(a, uint32(bB&B<<(uint(C)%32))+uint32(_consts[35])))
	ku = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(A)%32))&e)+uint32(_consts[33])))
	kv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(D)%32))&e)+uint32(_consts[36])))
	kw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(E)%32))&e)+uint32(_consts[34])))
	ee = kt ^ ku - kv + kw ^ ec
	kx = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	bC = base.I32_rotl(ke-ee, kx)
	ky = *(*int32)(unsafe.Add(a, uint32(bC&B<<(uint(C)%32))+uint32(_consts[35])))
	kz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(A)%32))&e)+uint32(_consts[33])))
	kA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(D)%32))&e)+uint32(_consts[36])))
	kB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(E)%32))&e)+uint32(_consts[34])))
	ef = ky + kz ^ kA - kB ^ ed
	kC = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	kD = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	bD = base.I32_rotl(ef^kC, kD)
	kE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(E)%32))&e)+uint32(_consts[34])))
	kF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(D)%32))&e)+uint32(_consts[36])))
	kG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(A)%32))&e)+uint32(_consts[33])))
	kH = *(*int32)(unsafe.Add(a, uint32(bD&B<<(uint(C)%32))+uint32(_consts[35])))
	eg = kE ^ (kF + (kG - kH)) ^ ee
	kI = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	kJ = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	bE = base.I32_rotl(eg+kI, kJ)
	kK = *(*int32)(unsafe.Add(a, uint32(bE&B<<(uint(C)%32))+uint32(_consts[35])))
	kL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(A)%32))&e)+uint32(_consts[33])))
	kM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(D)%32))&e)+uint32(_consts[36])))
	kN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(E)%32))&e)+uint32(_consts[34])))
	eh = kK ^ kL - kM + kN ^ ef
	kO = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	bF = base.I32_rotl(kd-eh, kO)
	kP = *(*int32)(unsafe.Add(a, uint32(bF&B<<(uint(C)%32))+uint32(_consts[35])))
	kQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(A)%32))&e)+uint32(_consts[33])))
	kR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(D)%32))&e)+uint32(_consts[36])))
	kS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(E)%32))&e)+uint32(_consts[34])))
	ei = kP + kQ ^ kR - kS ^ eg
	kT = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	kU = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	bG = base.I32_rotl(ei^kT, kU)
	kV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&e)+uint32(_consts[34])))
	kW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&e)+uint32(_consts[36])))
	kX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(A)%32))&e)+uint32(_consts[33])))
	kY = *(*int32)(unsafe.Add(a, uint32(bG&B<<(uint(C)%32))+uint32(_consts[35])))
	ej = kV ^ (kW + (kX - kY)) ^ eh
	kZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	k0 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bH = base.I32_rotl(ej+kZ, k0)
	k1 = *(*int32)(unsafe.Add(a, uint32(bH&B<<(uint(C)%32))+uint32(_consts[35])))
	k2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(A)%32))&e)+uint32(_consts[33])))
	k3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&e)+uint32(_consts[36])))
	k4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&e)+uint32(_consts[34])))
	ek = k1 ^ k2 - k3 + k4 ^ ei
	k5 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bI = base.I32_rotl(kc-ek, k5)
	k6 = *(*int32)(unsafe.Add(a, uint32(bI&B<<(uint(C)%32))+uint32(_consts[35])))
	k7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(A)%32))&e)+uint32(_consts[33])))
	k8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&e)+uint32(_consts[36])))
	k9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&e)+uint32(_consts[34])))
	el = k6 + k7 ^ k8 - k9 ^ ej
	la = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bJ = base.I32_rotl(el^la, lb)
	lc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&e)+uint32(_consts[34])))
	ld = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&e)+uint32(_consts[36])))
	le = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(A)%32))&e)+uint32(_consts[33])))
	lf = *(*int32)(unsafe.Add(a, uint32(bJ&B<<(uint(C)%32))+uint32(_consts[35])))
	em = lc ^ (ld + (le - lf)) ^ ek
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = em
	bK = base.I32_rotl(em+kb, ka)
	lg = *(*int32)(unsafe.Add(a, uint32(bK&B<<(uint(C)%32))+uint32(_consts[35])))
	lh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(A)%32))&e)+uint32(_consts[33])))
	li = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&e)+uint32(_consts[36])))
	lj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bp))) = lg ^ lh - li + lj ^ el
	W = bZ + bm
	en = bZ + d3
	lk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b6 = lk ^ b1
	ll = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bL = ll ^ b0
	switch bm - 1 {
	case 0:
		ez = W
		goto a
	case 1:
		ex = W
		goto b
	case 2:
		ev = W
		goto c
	case 3:
		et = W
		goto d
	case 4:
		er = W
		goto e
	case 5:
		ep = bn
		goto f
	case 6:
		goto w
	default:
		O = b3
		P = b2
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(O)
	eA = 8
	ls = int32(uint32(P) >> (uint(eA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(ls)
	eB = 16
	lt = int32(uint32(P) >> (uint(eB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(lt)
	eC = 24
	lu = int32(uint32(P) >> (uint(eC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(lu)
	lv = int32(uint32(O) >> (uint(eA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(lv)
	lw = int32(uint32(O) >> (uint(eB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(lw)
	lx = int32(uint32(O) >> (uint(eC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(lx)
	eD = P
x:
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(eD)
	m.G0 = f + 16
	m.StepsLeft = J
	return
n:
	if l2 < 8 {
		goto y
	}
	ab = l0
	G = l1
	ca = l2
	cb = Z
	cc = Y
z:
	J--
	if J < 0 {
		J = base.StepsOut(m, J)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 16711935
	bN = 8
	ce = 24
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cb ^ (base.I32_rotr(cd&ac, bN) | base.I32_rotr(cd, ce)&ac)
	cf = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_rotr(cf&ac, bN) | base.I32_rotr(cf, ce)&ac ^ cc
	ad = f + bN
	cg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(l3)))
	eG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = base.I32_rotl(cg+eF, eG)
	g = 6
	b = 1020
	eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(g)%32))&b)+uint32(_consts[33])))
	eI = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	eJ = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	eL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = 14
	eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(h)%32))&b)+uint32(_consts[34])))
	i = 255
	j = 2
	eO = *(*int32)(unsafe.Add(a, uint32(ae&i<<(uint(j)%32))+uint32(_consts[35])))
	k = 22
	eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(k)%32))&b)+uint32(_consts[36])))
	ch = eM ^ (eN + (eO ^ eH - eP))
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	af = base.I32_rotl(ch^eQ, eR)
	eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(h)%32))&b)+uint32(_consts[34])))
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(k)%32))&b)+uint32(_consts[36])))
	eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(g)%32))&b)+uint32(_consts[33])))
	eV = *(*int32)(unsafe.Add(a, uint32(af&i<<(uint(j)%32))+uint32(_consts[35])))
	ci = cg ^ (eS ^ (eT + (eU - eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ag = base.I32_rotl(eL-ci, eW)
	eX = *(*int32)(unsafe.Add(a, uint32(ag&i<<(uint(j)%32))+uint32(_consts[35])))
	eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(g)%32))&b)+uint32(_consts[33])))
	eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(k)%32))&b)+uint32(_consts[36])))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(h)%32))&b)+uint32(_consts[34])))
	cj = eX + eY ^ eZ - e0 ^ ch
	e1 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ah = base.I32_rotl(cj+e1, e2)
	e3 = *(*int32)(unsafe.Add(a, uint32(ah&i<<(uint(j)%32))+uint32(_consts[35])))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(g)%32))&b)+uint32(_consts[33])))
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(k)%32))&b)+uint32(_consts[36])))
	e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(h)%32))&b)+uint32(_consts[34])))
	ck = e3 ^ e4 - e5 + e6 ^ ci
	e7 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	e8 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ai = base.I32_rotl(ck^e7, e8)
	e9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(h)%32))&b)+uint32(_consts[34])))
	fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(k)%32))&b)+uint32(_consts[36])))
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(g)%32))&b)+uint32(_consts[33])))
	fc = *(*int32)(unsafe.Add(a, uint32(ai&i<<(uint(j)%32))+uint32(_consts[35])))
	cl = e9 ^ (fa + (fb - fc)) ^ cj
	fd = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aj = base.I32_rotl(eK-cl, fd)
	fe = *(*int32)(unsafe.Add(a, uint32(aj&i<<(uint(j)%32))+uint32(_consts[35])))
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(g)%32))&b)+uint32(_consts[33])))
	fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(k)%32))&b)+uint32(_consts[36])))
	fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(h)%32))&b)+uint32(_consts[34])))
	cm = fe + ff ^ fg - fh ^ ck
	fi = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	fj = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	ak = base.I32_rotl(cm+fi, fj)
	fk = *(*int32)(unsafe.Add(a, uint32(ak&i<<(uint(j)%32))+uint32(_consts[35])))
	fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(g)%32))&b)+uint32(_consts[33])))
	fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(k)%32))&b)+uint32(_consts[36])))
	fn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(h)%32))&b)+uint32(_consts[34])))
	cn = fk ^ fl - fm + fn ^ cl
	fo = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	fp = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	al = base.I32_rotl(cn^fo, fp)
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(h)%32))&b)+uint32(_consts[34])))
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(k)%32))&b)+uint32(_consts[36])))
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(g)%32))&b)+uint32(_consts[33])))
	ft = *(*int32)(unsafe.Add(a, uint32(al&i<<(uint(j)%32))+uint32(_consts[35])))
	co = fq ^ (fr + (fs - ft)) ^ cm
	fu = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	am = base.I32_rotl(eJ-co, fu)
	fv = *(*int32)(unsafe.Add(a, uint32(am&i<<(uint(j)%32))+uint32(_consts[35])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(g)%32))&b)+uint32(_consts[33])))
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(k)%32))&b)+uint32(_consts[36])))
	fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(h)%32))&b)+uint32(_consts[34])))
	cp = fv + fw ^ fx - fy ^ cn
	fz = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	fA = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	an = base.I32_rotl(cp+fz, fA)
	fB = *(*int32)(unsafe.Add(a, uint32(an&i<<(uint(j)%32))+uint32(_consts[35])))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(g)%32))&b)+uint32(_consts[33])))
	fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(k)%32))&b)+uint32(_consts[36])))
	fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(h)%32))&b)+uint32(_consts[34])))
	cq = fB ^ fC - fD + fE ^ co
	fF = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	fG = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	ao = base.I32_rotl(cq^fF, fG)
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(h)%32))&b)+uint32(_consts[34])))
	fI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(k)%32))&b)+uint32(_consts[36])))
	fJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(g)%32))&b)+uint32(_consts[33])))
	fK = *(*int32)(unsafe.Add(a, uint32(ao&i<<(uint(j)%32))+uint32(_consts[35])))
	bO = fH ^ (fI + (fJ - fK)) ^ cp
	fL = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	ap = base.I32_rotl(eI-bO, fL)
	fM = *(*int32)(unsafe.Add(a, uint32(ap&i<<(uint(j)%32))+uint32(_consts[35])))
	fN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(g)%32))&b)+uint32(_consts[33])))
	fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(k)%32))&b)+uint32(_consts[36])))
	fP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(h)%32))&b)+uint32(_consts[34])))
	bP = fM + fN ^ fO - fP ^ cq
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if fQ != 0 {
		goto A
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	aq = base.I32_rotl(fR+bP, fS)
	ar = 6
	l = 1020
	fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ar)%32))&l)+uint32(_consts[33])))
	fU = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	as = 14
	fV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(as)%32))&l)+uint32(_consts[34])))
	at = 255
	au = 2
	fW = *(*int32)(unsafe.Add(a, uint32(aq&at<<(uint(au)%32))+uint32(_consts[35])))
	av = 22
	fX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(av)%32))&l)+uint32(_consts[36])))
	cr = fV + (fW ^ fT - fX) ^ bO
	fY = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	aw = base.I32_rotl(cr^fY, fZ)
	f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(as)%32))&l)+uint32(_consts[34])))
	f1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(av)%32))&l)+uint32(_consts[36])))
	f2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ar)%32))&l)+uint32(_consts[33])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aw&at<<(uint(au)%32))+uint32(_consts[35])))
	cs = bP ^ (f0 ^ (f1 + (f2 - f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	ax = base.I32_rotl(fU-cs, f4)
	f5 = *(*int32)(unsafe.Add(a, uint32(ax&at<<(uint(au)%32))+uint32(_consts[35])))
	f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(ar)%32))&l)+uint32(_consts[33])))
	f7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(av)%32))&l)+uint32(_consts[36])))
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(as)%32))&l)+uint32(_consts[34])))
	ct = f5 + f6 ^ f7 - f8 ^ cr
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	ay = base.I32_rotl(ct+f9, ga)
	gb = *(*int32)(unsafe.Add(a, uint32(ay&at<<(uint(au)%32))+uint32(_consts[35])))
	gc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ar)%32))&l)+uint32(_consts[33])))
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(av)%32))&l)+uint32(_consts[36])))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(as)%32))&l)+uint32(_consts[34])))
	cu = ct
	cv = gb ^ gc - gd + ge ^ cs
B:
	*(*int32)(unsafe.Add(a, uint32(ad))) = cv
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cu
	cw = 7
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(G+cw))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*uint8)(unsafe.Add(a, uint32(G+3))) = uint8(N)
	Q = 8
	gf = int32(uint32(L) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+6))) = uint8(gf)
	cx = 16
	gg = int32(uint32(L) >> (uint(cx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+5))) = uint8(gg)
	cy = 24
	gh = int32(uint32(L) >> (uint(cy) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+4))) = uint8(gh)
	gi = int32(uint32(N) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+2))) = uint8(gi)
	gj = int32(uint32(N) >> (uint(cx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+1))) = uint8(gj)
	gk = int32(uint32(N) >> (uint(cy) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(gk)
	cz = ab + Q
	cA = G + Q
	cB = ca - Q
	if uint32(cw) < uint32(cB) {
		ab = cz
		G = cA
		ca = cB
		cb = N
		cc = L
		goto z
	}
	bQ = cz
	I = cA
	K = N
	F = L
	cC = l2 - aa&-8 - 16
	az = l2 & 7
C:
	if az == 0 {
		goto D
	}
	R = bQ + az
	cG = bQ + cC
	S = 0
	switch az - 1 {
	case 0:
		cZ = S
		c0 = R
		c1 = F
		goto h
	case 1:
		cV = S
		cW = R
		cX = F
		goto i
	case 2:
		cR = S
		cS = R
		cT = F
		goto j
	case 3:
		cO = R
		cP = F
		goto k
	case 4:
		cL = S
		cM = R
		goto l
	case 5:
		cI = S
		cJ = 8
		goto m
	case 6:
		goto E
	default:
		c2 = K
		c3 = F
	}
F:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c2
	aA = f + 8
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(l3)))
	gu = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aB = base.I32_rotl(c4+gt, gu)
	n = 6
	c = 1020
	gv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(n)%32))&c)+uint32(_consts[33])))
	gw = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	gy = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	gz = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(aA)))
	o = 14
	gB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(o)%32))&c)+uint32(_consts[34])))
	p = 255
	q = 2
	gC = *(*int32)(unsafe.Add(a, uint32(aB&p<<(uint(q)%32))+uint32(_consts[35])))
	r = 22
	gD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(r)%32))&c)+uint32(_consts[36])))
	c5 = gA ^ (gB + (gC ^ gv - gD))
	gE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aC = base.I32_rotl(c5^gE, gF)
	gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(o)%32))&c)+uint32(_consts[34])))
	gH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(r)%32))&c)+uint32(_consts[36])))
	gI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(n)%32))&c)+uint32(_consts[33])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aC&p<<(uint(q)%32))+uint32(_consts[35])))
	c6 = c4 ^ (gG ^ (gH + (gI - gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aD = base.I32_rotl(gz-c6, gK)
	gL = *(*int32)(unsafe.Add(a, uint32(aD&p<<(uint(q)%32))+uint32(_consts[35])))
	gM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(n)%32))&c)+uint32(_consts[33])))
	gN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(r)%32))&c)+uint32(_consts[36])))
	gO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(o)%32))&c)+uint32(_consts[34])))
	c7 = gL + gM ^ gN - gO ^ c5
	gP = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aE = base.I32_rotl(c7+gP, gQ)
	gR = *(*int32)(unsafe.Add(a, uint32(aE&p<<(uint(q)%32))+uint32(_consts[35])))
	gS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(n)%32))&c)+uint32(_consts[33])))
	gT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(r)%32))&c)+uint32(_consts[36])))
	gU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(o)%32))&c)+uint32(_consts[34])))
	c8 = gR ^ gS - gT + gU ^ c6
	gV = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gW = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	aF = base.I32_rotl(c8^gV, gW)
	gX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(o)%32))&c)+uint32(_consts[34])))
	gY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(r)%32))&c)+uint32(_consts[36])))
	gZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(n)%32))&c)+uint32(_consts[33])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aF&p<<(uint(q)%32))+uint32(_consts[35])))
	c9 = gX ^ (gY + (gZ - g0)) ^ c7
	g1 = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aG = base.I32_rotl(gy-c9, g1)
	g2 = *(*int32)(unsafe.Add(a, uint32(aG&p<<(uint(q)%32))+uint32(_consts[35])))
	g3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(n)%32))&c)+uint32(_consts[33])))
	g4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(r)%32))&c)+uint32(_consts[36])))
	g5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(o)%32))&c)+uint32(_consts[34])))
	da = g2 + g3 ^ g4 - g5 ^ c8
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	aH = base.I32_rotl(da+g6, g7)
	g8 = *(*int32)(unsafe.Add(a, uint32(aH&p<<(uint(q)%32))+uint32(_consts[35])))
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(n)%32))&c)+uint32(_consts[33])))
	ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(r)%32))&c)+uint32(_consts[36])))
	hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(o)%32))&c)+uint32(_consts[34])))
	db = g8 ^ g9 - ha + hb ^ c9
	hc = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	hd = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	aI = base.I32_rotl(db^hc, hd)
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(o)%32))&c)+uint32(_consts[34])))
	hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(r)%32))&c)+uint32(_consts[36])))
	hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(n)%32))&c)+uint32(_consts[33])))
	hh = *(*int32)(unsafe.Add(a, uint32(aI&p<<(uint(q)%32))+uint32(_consts[35])))
	dc = he ^ (hf + (hg - hh)) ^ da
	hi = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	aJ = base.I32_rotl(gx-dc, hi)
	hj = *(*int32)(unsafe.Add(a, uint32(aJ&p<<(uint(q)%32))+uint32(_consts[35])))
	hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(n)%32))&c)+uint32(_consts[33])))
	hl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(r)%32))&c)+uint32(_consts[36])))
	hm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(o)%32))&c)+uint32(_consts[34])))
	dd = hj + hk ^ hl - hm ^ db
	hn = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	ho = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	aK = base.I32_rotl(dd+hn, ho)
	hp = *(*int32)(unsafe.Add(a, uint32(aK&p<<(uint(q)%32))+uint32(_consts[35])))
	hq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(n)%32))&c)+uint32(_consts[33])))
	hr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(r)%32))&c)+uint32(_consts[36])))
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(o)%32))&c)+uint32(_consts[34])))
	de = hp ^ hq - hr + hs ^ dc
	ht = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	hu = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	aL = base.I32_rotl(de^ht, hu)
	hv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(o)%32))&c)+uint32(_consts[34])))
	hw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(r)%32))&c)+uint32(_consts[36])))
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(n)%32))&c)+uint32(_consts[33])))
	hy = *(*int32)(unsafe.Add(a, uint32(aL&p<<(uint(q)%32))+uint32(_consts[35])))
	bR = hv ^ (hw + (hx - hy)) ^ dd
	hz = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	aM = base.I32_rotl(gw-bR, hz)
	hA = *(*int32)(unsafe.Add(a, uint32(aM&p<<(uint(q)%32))+uint32(_consts[35])))
	hB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(n)%32))&c)+uint32(_consts[33])))
	hC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(r)%32))&c)+uint32(_consts[36])))
	hD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(o)%32))&c)+uint32(_consts[34])))
	bS = hA + hB ^ hC - hD ^ de
	hE = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if hE != 0 {
		goto G
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	hG = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	aN = base.I32_rotl(hF+bS, hG)
	aO = 6
	s = 1020
	hH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&s)+uint32(_consts[33])))
	hI = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	aP = 14
	hJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aP)%32))&s)+uint32(_consts[34])))
	aQ = 255
	aR = 2
	hK = *(*int32)(unsafe.Add(a, uint32(aN&aQ<<(uint(aR)%32))+uint32(_consts[35])))
	aS = 22
	hL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aS)%32))&s)+uint32(_consts[36])))
	df = hJ + (hK ^ hH - hL) ^ bR
	hM = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	hN = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	aT = base.I32_rotl(df^hM, hN)
	hO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aP)%32))&s)+uint32(_consts[34])))
	hP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aS)%32))&s)+uint32(_consts[36])))
	hQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aO)%32))&s)+uint32(_consts[33])))
	hR = *(*int32)(unsafe.Add(a, uint32(aT&aQ<<(uint(aR)%32))+uint32(_consts[35])))
	dg = bS ^ (hO ^ (hP + (hQ - hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	aU = base.I32_rotl(hI-dg, hS)
	hT = *(*int32)(unsafe.Add(a, uint32(aU&aQ<<(uint(aR)%32))+uint32(_consts[35])))
	hU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aO)%32))&s)+uint32(_consts[33])))
	hV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aS)%32))&s)+uint32(_consts[36])))
	hW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aP)%32))&s)+uint32(_consts[34])))
	dh = hT + hU ^ hV - hW ^ df
	hX = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	hY = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	aV = base.I32_rotl(dh+hX, hY)
	hZ = *(*int32)(unsafe.Add(a, uint32(aV&aQ<<(uint(aR)%32))+uint32(_consts[35])))
	h0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aO)%32))&s)+uint32(_consts[33])))
	h1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aS)%32))&s)+uint32(_consts[36])))
	h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aP)%32))&s)+uint32(_consts[34])))
	di = dh
	dj = hZ ^ h0 - h1 + h2 ^ dg
H:
	*(*int32)(unsafe.Add(a, uint32(aA))) = dj
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = di
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(I)+7)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*uint8)(unsafe.Add(a, uint32(I)+3)) = uint8(U)
	dk = 8
	dl = int32(uint32(T) >> (uint(dk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+6)) = uint8(dl)
	dm = 16
	dn = int32(uint32(T) >> (uint(dm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+5)) = uint8(dn)
	do = 24
	dp = int32(uint32(T) >> (uint(do) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(dp)
	dq = int32(uint32(U) >> (uint(dk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(dq)
	dr = int32(uint32(U) >> (uint(dm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(dr)
	ds = int32(uint32(U) >> (uint(do) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ds)
	dt = dl
	du = ds
	dv = dq
	dw = dn
	dx = U
	dy = T
	dz = dp
	dA = dr
I:
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(dv)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(dA)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(du)
	eD = dy
	goto x
y:
	bQ = l0
	I = l1
	K = Z
	F = Y
	cC = aa
	az = l2
	goto C
A:
	cu = bO
	cv = bP
	goto B
D:
	cD = 8
	cE = 16
	cF = 24
	dt = int32(uint32(F) >> (uint(cD) % 32))
	du = int32(uint32(K) >> (uint(cF) % 32))
	dv = int32(uint32(K) >> (uint(cD) % 32))
	dw = int32(uint32(F) >> (uint(cE) % 32))
	dx = K
	dy = F
	dz = int32(uint32(F) >> (uint(cF) % 32))
	dA = int32(uint32(K) >> (uint(cE) % 32))
	goto I
h:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c0-1))))
	c2 = gs<<24 | cZ ^ K
	c3 = c1
	goto F
i:
	cY = cW - 1
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	cZ = gr<<16 | cV
	c0 = cY
	c1 = cX
	goto h
j:
	cU = cS - 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	cV = gq<<8 | cR
	cW = cU
	cX = cT
	goto i
k:
	cQ = cO - 1
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cR = gp
	cS = cQ
	cT = cP
	goto j
l:
	cN = cM - 1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	cO = cN
	cP = gn<<24 | cL ^ F
	goto k
m:
	cK = cJ + cG - 1
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	cL = gm<<16 | cI
	cM = cK
	goto l
E:
	cH = 7
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cG+cH))))
	cI = gl << 8
	cJ = cH
	goto m
G:
	di = bR
	dj = bS
	goto H
o:
	bY = l0
	bZ = l1
	b0 = Z
	bm = l2
	d3 = aa
	b1 = Y
	goto s
q:
	h4 = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	h5 = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	aZ = base.I32_rotl(h4+bW, h5)
	a0 = 6
	t = 1020
	h6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a0)%32))&t)+uint32(_consts[33])))
	h7 = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	a1 = 14
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a1)%32))&t)+uint32(_consts[34])))
	a2 = 255
	a3 = 2
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ&a2<<(uint(a3)%32))+uint32(_consts[35])))
	a4 = 22
	ia = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a4)%32))&t)+uint32(_consts[36])))
	dI = h8 + (h9 ^ h6 - ia) ^ dH
	ib = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	a5 = base.I32_rotl(h7-dI, ib)
	ic = *(*int32)(unsafe.Add(a, uint32(a5&a2<<(uint(a3)%32))+uint32(_consts[35])))
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a0)%32))&t)+uint32(_consts[33])))
	ie = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a4)%32))&t)+uint32(_consts[36])))
	ig = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a1)%32))&t)+uint32(_consts[34])))
	dJ = bW ^ (ic + id ^ ie - ig)
	ih = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	ii = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	a6 = base.I32_rotl(dJ^ih, ii)
	ij = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a1)%32))&t)+uint32(_consts[34])))
	ik = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a4)%32))&t)+uint32(_consts[36])))
	il = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a0)%32))&t)+uint32(_consts[33])))
	im = *(*int32)(unsafe.Add(a, uint32(a6&a2<<(uint(a3)%32))+uint32(_consts[35])))
	dK = ij ^ (ik + (il - im)) ^ dI
	in = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	io = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	a7 = base.I32_rotl(dK+in, io)
	ip = *(*int32)(unsafe.Add(a, uint32(a7&a2<<(uint(a3)%32))+uint32(_consts[35])))
	iq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a0)%32))&t)+uint32(_consts[33])))
	ir = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a4)%32))&t)+uint32(_consts[36])))
	is = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a1)%32))&t)+uint32(_consts[34])))
	bX = ip ^ iq - ir + is ^ dJ
	dL = dK
	goto r
t:
	O = b0
	P = b1
	goto g
u:
	jM = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	jN = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	bq = base.I32_rotl(jM+b4, jN)
	br = 6
	z = 1020
	jO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(br)%32))&z)+uint32(_consts[33])))
	jP = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	bs = 14
	jQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bs)%32))&z)+uint32(_consts[34])))
	bt = 255
	bu = 2
	jR = *(*int32)(unsafe.Add(a, uint32(bq&bt<<(uint(bu)%32))+uint32(_consts[35])))
	bv = 22
	jS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bv)%32))&z)+uint32(_consts[36])))
	d8 = jQ + (jR ^ jO - jS) ^ d7
	jT = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	bw = base.I32_rotl(jP-d8, jT)
	jU = *(*int32)(unsafe.Add(a, uint32(bw&bt<<(uint(bu)%32))+uint32(_consts[35])))
	jV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(br)%32))&z)+uint32(_consts[33])))
	jW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(bv)%32))&z)+uint32(_consts[36])))
	jX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(bs)%32))&z)+uint32(_consts[34])))
	d9 = b4 ^ (jU + jV ^ jW - jX)
	jY = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	jZ = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	bx = base.I32_rotl(d9^jY, jZ)
	j0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(bs)%32))&z)+uint32(_consts[34])))
	j1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(bv)%32))&z)+uint32(_consts[36])))
	j2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(br)%32))&z)+uint32(_consts[33])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bx&bt<<(uint(bu)%32))+uint32(_consts[35])))
	ea = j0 ^ (j1 + (j2 - j3)) ^ d8
	j4 = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	j5 = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	by = base.I32_rotl(ea+j4, j5)
	j6 = *(*int32)(unsafe.Add(a, uint32(by&bt<<(uint(bu)%32))+uint32(_consts[35])))
	j7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(br)%32))&z)+uint32(_consts[33])))
	j8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(bv)%32))&z)+uint32(_consts[36])))
	j9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(bs)%32))&z)+uint32(_consts[34])))
	b5 = j6 ^ j7 - j8 + j9 ^ d9
	eb = ea
	goto v
a:
	lr = int32(uint32(bL) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ez-1))) = uint8(lr)
	O = b3
	P = b2
	goto g
b:
	ey = ex - 1
	lq = int32(uint32(bL) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(lq)
	ez = ey
	goto a
c:
	ew = ev - 1
	lp = int32(uint32(bL) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(lp)
	ex = ew
	goto b
d:
	eu = et - 1
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(bL)
	ev = eu
	goto c
e:
	es = er - 1
	lo = int32(uint32(b6) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(lo)
	et = es
	goto d
f:
	eq = en + ep - 1
	ln = int32(uint32(b6) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(ln)
	er = eq
	goto e
w:
	eo = 7
	lm = int32(uint32(b6) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(en+eo))) = uint8(lm)
	ep = eo
	goto f
}
func Fn11317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	J := m.StepsLeft
	a := m.M
	var da, j, bF, a9, bs, bG, ba, bH, bb, bc, bd, G, bI, bJ, bK, bL int32
	var be, bt, bM, bN, bf, b, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, Q, k, f, dr, l, ds, n, dt, o, p int32
	var du, dv, dw, R, dx, dy, dz, dA, S, dB, dC, dD, dE, T, dF, dG int32
	var dH, dI, U, dJ, dK, dL, dM, V, dN, dO, dP, dQ, W, dR, dS, dT int32
	var dU, X, dV, dW, dX, dY, Y, dZ, d0, d1, d2, Z, d3, d4, d5, d6 int32
	var aa, d7, d8, d9, ea, ab, eb, ec, ed, ee, ac, ef, eg, eh, ei, ad int32
	var ej, ek, el, em, ae, en, eo, ep, eq, af, er, es, et, eu, ev, ew int32
	var bO, L, N, ag, ex, bP, ey, bQ, ez, eA, eB, eC, bR, bS, bT, bu int32
	var I, K, F, bU, bg, bV, bW, bX, ah, bY, ai, bZ, eD, b0, b1, b2 int32
	var eE, b3, b4, b5, eF, b6, b7, b8, eG, b9, ca, cb, cc, eH, cd, ce int32
	var cf, cg, eI, ch, ci, cj, eJ, ck, cl, bh, c, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, aj, q, g, e0, r int32
	var e1, s, e2, t, u, e3, e4, e5, ak, e6, e7, e8, e9, al, fa, fb int32
	var fc, fd, am, fe, ff, fg, fh, an, fi, fj, fk, fl, ao, fm, fn, fo int32
	var fp, ap, fq, fr, fs, ft, aq, fu, fv, fw, fx, ar, fy, fz, fA, fB int32
	var as, fC, fD, fE, fF, at, fG, fH, fI, fJ, au, fK, fL, fM, fN, av int32
	var fO, fP, fQ, fR, aw, fS, fT, fU, fV, ax, fW, fX, fY, fZ, ay, f0 int32
	var f1, f2, f3, f4, f5, az, aA, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, bi, H, cD, cE, cF, cG, bj, bv int32
	var cH, bw, cI, bx, bk, d, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, aB, v, h, gm, w, gn, x, gp, y, z int32
	var gq, gr, gs, aC, gt, gu, gv, gw, aD, gx, gy, gz, gA, aE, gB, gC int32
	var gD, gE, aF, gF, gG, gH, gI, aG, gJ, gK, gL, gM, aH, gN, gO, gP int32
	var gQ, aI, gR, gS, gT, gU, aJ, gV, gW, gX, gY, aK, gZ, g0, g1, g2 int32
	var aL, g3, g4, g5, g6, aM, g7, g8, g9, ha, aN, hb, hc, hd, he, aO int32
	var hf, hg, hh, hi, aP, hj, hk, hl, hm, aQ, hn, ho, hp, hq, hr, hs int32
	var cJ, ht, bl, hu, bm, aR, hv, cK, hw, cL, hx, hy, hz, hA, cM, cN int32
	var cO, by, bz, bA, bn, cP, bB, bo, cQ, bp, cR, bC, cS, bD, bq, e int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var aS, A, i, hR, B, hS, C, hT, D, E, hU, hV, hW, aT, hX, hY int32
	var hZ, h0, aU, h1, h2, h3, h4, aV, h5, h6, h7, h8, aW, h9, ia, ib int32
	var ic, aX, id, ie, ig, ih, aY, ii, ij, ik, il, aZ, im, in, io, ip int32
	var a0, iq, ir, is, it, a1, iu, iv, iw, ix, a2, iy, iz, iA, iB, a3 int32
	var iC, iD, iE, iF, a4, iG, iH, iI, iJ, a5, iK, iL, iM, iN, a6, iO int32
	var iP, iQ, iR, a7, iS, iT, iU, iV, iW, iX, a8, cT, iY, bE, iZ, br int32
	var cU, i0, cV, cW, i1, cX, cY, i2, cZ, c0, c1, c2, i3, c3, c4, i4 int32
	var c5, i5, O, P, c6, i6, c7, i7, c8, i8, i9, ja, jb, c9 int32
	da = m.G0
	j = da - 16
	m.G0 = j
	bF = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a9 = 16711935
	bs = 8
	bG = 24
	ba = base.I32_rotr(bF&a9, bs) | base.I32_rotr(bF, bG)&a9
	bH = *(*int32)(unsafe.Add(a, uint32(l4)))
	bb = base.I32_rotr(bH&a9, bs) | base.I32_rotr(bH, bG)&a9
	bc = l2 - bs
	if l5 != 0 {
		goto n
	}
	if l2 < 8 {
		goto o
	}
	bi = l0
	H = l1
	cD = bb
	cE = ba
	cF = l2
p:
	J--
	if J < 0 {
		J = base.StepsOut(m, J)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = 16711935
	bv = 8
	cH = 24
	bw = base.I32_rotr(cG&bj, bv) | base.I32_rotr(cG, cH)&bj
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bw
	cI = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bx = base.I32_rotr(cI&bj, bv) | base.I32_rotr(cI, cH)&bj
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bx
	bk = j + bv
	d = l3 + 72
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	gb = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	gc = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	gg = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	gi = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	gj = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	gk = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	gl = *(*int32)(unsafe.Add(a, uint32(bk)))
	aB = gk ^ gl
	v = 14
	h = 1020
	gm = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aB)>>(uint(v)%32))&h)+1024))
	w = 22
	gn = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aB)>>(uint(w)%32))&h)))
	x = 6
	gp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aB)>>(uint(x)%32))&h)+2048))
	y = 255
	z = 2
	gq = *(*int32)(unsafe.Add(a, uint32(d+aB&y<<(uint(z)%32))+3072))
	gr = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	gs = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	aC = gm + gn ^ gp + gq ^ (gr ^ gs)
	gt = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aC)>>(uint(v)%32))&h)+1024))
	gu = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aC)>>(uint(w)%32))&h)))
	gv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aC)>>(uint(x)%32))&h)+2048))
	gw = *(*int32)(unsafe.Add(a, uint32(d+aC&y<<(uint(z)%32))+3072))
	aD = gj ^ (gt + gu ^ gv + gw) ^ aB
	gx = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(v)%32))&h)+1024))
	gy = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(w)%32))&h)))
	gz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(x)%32))&h)+2048))
	gA = *(*int32)(unsafe.Add(a, uint32(d+aD&y<<(uint(z)%32))+3072))
	aE = gi ^ (gx + gy ^ gz + gA) ^ aC
	gB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(v)%32))&h)+1024))
	gC = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(w)%32))&h)))
	gD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(x)%32))&h)+2048))
	gE = *(*int32)(unsafe.Add(a, uint32(d+aE&y<<(uint(z)%32))+3072))
	aF = gh ^ (gB + gC ^ gD + gE) ^ aD
	gF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(v)%32))&h)+1024))
	gG = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(w)%32))&h)))
	gH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(x)%32))&h)+2048))
	gI = *(*int32)(unsafe.Add(a, uint32(d+aF&y<<(uint(z)%32))+3072))
	aG = gg ^ (gF + gG ^ gH + gI) ^ aE
	gJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(v)%32))&h)+1024))
	gK = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(w)%32))&h)))
	gL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(x)%32))&h)+2048))
	gM = *(*int32)(unsafe.Add(a, uint32(d+aG&y<<(uint(z)%32))+3072))
	aH = gf ^ (gJ + gK ^ gL + gM) ^ aF
	gN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(v)%32))&h)+1024))
	gO = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(w)%32))&h)))
	gP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(x)%32))&h)+2048))
	gQ = *(*int32)(unsafe.Add(a, uint32(d+aH&y<<(uint(z)%32))+3072))
	aI = ge ^ (gN + gO ^ gP + gQ) ^ aG
	gR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(v)%32))&h)+1024))
	gS = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(w)%32))&h)))
	gT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(x)%32))&h)+2048))
	gU = *(*int32)(unsafe.Add(a, uint32(d+aI&y<<(uint(z)%32))+3072))
	aJ = gd ^ (gR + gS ^ gT + gU) ^ aH
	gV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(v)%32))&h)+1024))
	gW = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(w)%32))&h)))
	gX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(x)%32))&h)+2048))
	gY = *(*int32)(unsafe.Add(a, uint32(d+aJ&y<<(uint(z)%32))+3072))
	aK = gc ^ (gV + gW ^ gX + gY) ^ aI
	gZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(v)%32))&h)+1024))
	g0 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(w)%32))&h)))
	g1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(x)%32))&h)+2048))
	g2 = *(*int32)(unsafe.Add(a, uint32(d+aK&y<<(uint(z)%32))+3072))
	aL = gb ^ (gZ + g0 ^ g1 + g2) ^ aJ
	g3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(v)%32))&h)+1024))
	g4 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(w)%32))&h)))
	g5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(x)%32))&h)+2048))
	g6 = *(*int32)(unsafe.Add(a, uint32(d+aL&y<<(uint(z)%32))+3072))
	aM = ga ^ (g3 + g4 ^ g5 + g6) ^ aK
	g7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(v)%32))&h)+1024))
	g8 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(w)%32))&h)))
	g9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(x)%32))&h)+2048))
	ha = *(*int32)(unsafe.Add(a, uint32(d+aM&y<<(uint(z)%32))+3072))
	aN = f9 ^ (g7 + g8 ^ g9 + ha) ^ aL
	hb = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(v)%32))&h)+1024))
	hc = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(w)%32))&h)))
	hd = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(x)%32))&h)+2048))
	he = *(*int32)(unsafe.Add(a, uint32(d+aN&y<<(uint(z)%32))+3072))
	aO = f8 ^ (hb + hc ^ hd + he) ^ aM
	hf = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(v)%32))&h)+1024))
	hg = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(w)%32))&h)))
	hh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(x)%32))&h)+2048))
	hi = *(*int32)(unsafe.Add(a, uint32(d+aO&y<<(uint(z)%32))+3072))
	aP = f7 ^ (hf + hg ^ hh + hi) ^ aN
	hj = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(v)%32))&h)+1024))
	hk = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(w)%32))&h)))
	hl = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(x)%32))&h)+2048))
	hm = *(*int32)(unsafe.Add(a, uint32(d+aP&y<<(uint(z)%32))+3072))
	aQ = f6 ^ (hj + hk ^ hl + hm) ^ aO
	hn = *(*int32)(unsafe.Add(a, uint32(d+aQ&y<<(uint(z)%32))+3072))
	ho = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(x)%32))&h)+2048))
	hp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(v)%32))&h)+1024))
	hq = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(w)%32))&h)))
	hr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = hs ^ aQ
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = hr ^ (hn + (ho ^ (hq + hp))) ^ aP
	cJ = 7
	ht = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = cE ^ ht
	*(*uint8)(unsafe.Add(a, uint32(H+cJ))) = uint8(bl)
	hu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = cD ^ hu
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(bm)
	aR = 8
	hv = int32(uint32(bl) >> (uint(aR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+6))) = uint8(hv)
	cK = 16
	hw = int32(uint32(bl) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+5))) = uint8(hw)
	cL = 24
	hx = int32(uint32(bl) >> (uint(cL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+4))) = uint8(hx)
	hy = int32(uint32(bm) >> (uint(aR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+2))) = uint8(hy)
	hz = int32(uint32(bm) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+1))) = uint8(hz)
	hA = int32(uint32(bm) >> (uint(cL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(hA)
	cM = bi + aR
	cN = H + aR
	cO = cF - aR
	if uint32(cJ) < uint32(cO) {
		bi = cM
		H = cN
		cD = bw
		cE = bx
		cF = cO
		goto p
	}
	by = cM
	bz = cN
	bA = bw
	bn = l2 & 7
	cP = l2 - bc&-8 - 16
	bB = bx
q:
	if bn == 0 {
		goto r
	}
	bo = 8
	cQ = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bp = 16711935
	cR = 24
	bC = base.I32_rotr(cQ&bp, bo) | base.I32_rotr(cQ, cR)&bp
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bC
	cS = *(*int32)(unsafe.Add(a, uint32(by)))
	bD = base.I32_rotr(cS&bp, bo) | base.I32_rotr(cS, cR)&bp
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bD
	bq = j + bo
	e = l3 + 72
	hB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	hG = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	hH = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	hI = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	hJ = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	hK = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	hL = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	hM = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	hN = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	hO = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	hP = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	hQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	aS = hP ^ hQ
	A = 14
	i = 1020
	hR = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aS)>>(uint(A)%32))&i)+1024))
	B = 22
	hS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aS)>>(uint(B)%32))&i)))
	C = 6
	hT = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aS)>>(uint(C)%32))&i)+2048))
	D = 255
	E = 2
	hU = *(*int32)(unsafe.Add(a, uint32(e+aS&D<<(uint(E)%32))+3072))
	hV = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	hW = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aT = hR + hS ^ hT + hU ^ (hV ^ hW)
	hX = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aT)>>(uint(A)%32))&i)+1024))
	hY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aT)>>(uint(B)%32))&i)))
	hZ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aT)>>(uint(C)%32))&i)+2048))
	h0 = *(*int32)(unsafe.Add(a, uint32(e+aT&D<<(uint(E)%32))+3072))
	aU = hO ^ (hX + hY ^ hZ + h0) ^ aS
	h1 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aU)>>(uint(A)%32))&i)+1024))
	h2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aU)>>(uint(B)%32))&i)))
	h3 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aU)>>(uint(C)%32))&i)+2048))
	h4 = *(*int32)(unsafe.Add(a, uint32(e+aU&D<<(uint(E)%32))+3072))
	aV = hN ^ (h1 + h2 ^ h3 + h4) ^ aT
	h5 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(A)%32))&i)+1024))
	h6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(B)%32))&i)))
	h7 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(C)%32))&i)+2048))
	h8 = *(*int32)(unsafe.Add(a, uint32(e+aV&D<<(uint(E)%32))+3072))
	aW = hM ^ (h5 + h6 ^ h7 + h8) ^ aU
	h9 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(A)%32))&i)+1024))
	ia = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(B)%32))&i)))
	ib = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(C)%32))&i)+2048))
	ic = *(*int32)(unsafe.Add(a, uint32(e+aW&D<<(uint(E)%32))+3072))
	aX = hL ^ (h9 + ia ^ ib + ic) ^ aV
	id = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(A)%32))&i)+1024))
	ie = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(B)%32))&i)))
	ig = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(C)%32))&i)+2048))
	ih = *(*int32)(unsafe.Add(a, uint32(e+aX&D<<(uint(E)%32))+3072))
	aY = hK ^ (id + ie ^ ig + ih) ^ aW
	ii = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(A)%32))&i)+1024))
	ij = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(B)%32))&i)))
	ik = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(C)%32))&i)+2048))
	il = *(*int32)(unsafe.Add(a, uint32(e+aY&D<<(uint(E)%32))+3072))
	aZ = hJ ^ (ii + ij ^ ik + il) ^ aX
	im = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(A)%32))&i)+1024))
	in = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(B)%32))&i)))
	io = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(C)%32))&i)+2048))
	ip = *(*int32)(unsafe.Add(a, uint32(e+aZ&D<<(uint(E)%32))+3072))
	a0 = hI ^ (im + in ^ io + ip) ^ aY
	iq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(A)%32))&i)+1024))
	ir = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(B)%32))&i)))
	is = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(C)%32))&i)+2048))
	it = *(*int32)(unsafe.Add(a, uint32(e+a0&D<<(uint(E)%32))+3072))
	a1 = hH ^ (iq + ir ^ is + it) ^ aZ
	iu = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(A)%32))&i)+1024))
	iv = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(B)%32))&i)))
	iw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(C)%32))&i)+2048))
	ix = *(*int32)(unsafe.Add(a, uint32(e+a1&D<<(uint(E)%32))+3072))
	a2 = hG ^ (iu + iv ^ iw + ix) ^ a0
	iy = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(A)%32))&i)+1024))
	iz = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(B)%32))&i)))
	iA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(C)%32))&i)+2048))
	iB = *(*int32)(unsafe.Add(a, uint32(e+a2&D<<(uint(E)%32))+3072))
	a3 = hF ^ (iy + iz ^ iA + iB) ^ a1
	iC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(A)%32))&i)+1024))
	iD = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(B)%32))&i)))
	iE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(C)%32))&i)+2048))
	iF = *(*int32)(unsafe.Add(a, uint32(e+a3&D<<(uint(E)%32))+3072))
	a4 = hE ^ (iC + iD ^ iE + iF) ^ a2
	iG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(A)%32))&i)+1024))
	iH = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(B)%32))&i)))
	iI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(C)%32))&i)+2048))
	iJ = *(*int32)(unsafe.Add(a, uint32(e+a4&D<<(uint(E)%32))+3072))
	a5 = hD ^ (iG + iH ^ iI + iJ) ^ a3
	iK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(A)%32))&i)+1024))
	iL = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(B)%32))&i)))
	iM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(C)%32))&i)+2048))
	iN = *(*int32)(unsafe.Add(a, uint32(e+a5&D<<(uint(E)%32))+3072))
	a6 = hC ^ (iK + iL ^ iM + iN) ^ a4
	iO = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(A)%32))&i)+1024))
	iP = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(B)%32))&i)))
	iQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(C)%32))&i)+2048))
	iR = *(*int32)(unsafe.Add(a, uint32(e+a6&D<<(uint(E)%32))+3072))
	a7 = hB ^ (iO + iP ^ iQ + iR) ^ a5
	iS = *(*int32)(unsafe.Add(a, uint32(e+a7&D<<(uint(E)%32))+3072))
	iT = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(C)%32))&i)+2048))
	iU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(A)%32))&i)+1024))
	iV = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(B)%32))&i)))
	iW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = iX ^ a7
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = iW ^ (iS + (iT ^ (iV + iU))) ^ a6
	a8 = bz + bn
	cT = bz + cP
	iY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = iY ^ bB
	iZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	br = iZ ^ bA
	switch bn - 1 {
	case 0:
		c5 = a8
		goto a
	case 1:
		c3 = a8
		goto b
	case 2:
		c1 = a8
		goto c
	case 3:
		cZ = a8
		goto d
	case 4:
		cX = a8
		goto e
	case 5:
		cV = bo
		goto f
	case 6:
		goto s
	default:
		O = bD
		P = bC
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(O)
	c6 = 8
	i6 = int32(uint32(P) >> (uint(c6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(i6)
	c7 = 16
	i7 = int32(uint32(P) >> (uint(c7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(i7)
	c8 = 24
	i8 = int32(uint32(P) >> (uint(c8) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(i8)
	i9 = int32(uint32(O) >> (uint(c6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(i9)
	ja = int32(uint32(O) >> (uint(c7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(ja)
	jb = int32(uint32(O) >> (uint(c8) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(jb)
	c9 = P
t:
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(c9)
	m.G0 = j + 16
	m.StepsLeft = J
	return
n:
	if l2 < 8 {
		goto u
	}
	bd = l0
	G = l1
	bI = l2
	bJ = bb
	bK = ba
v:
	J--
	if J < 0 {
		J = base.StepsOut(m, J)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = 16711935
	bt = 8
	bM = 24
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bJ ^ (base.I32_rotr(bL&be, bt) | base.I32_rotr(bL, bM)&be)
	bN = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = base.I32_rotr(bN&be, bt) | base.I32_rotr(bN, bM)&be ^ bK
	bf = j + bt
	b = l3 + 72
	db = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	de = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	df = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	di = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	do = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(l3)))
	dq = *(*int32)(unsafe.Add(a, uint32(bf)))
	Q = dp ^ dq
	k = 14
	f = 1020
	dr = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Q)>>(uint(k)%32))&f)+1024))
	l = 22
	ds = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Q)>>(uint(l)%32))&f)))
	n = 6
	dt = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Q)>>(uint(n)%32))&f)+2048))
	o = 255
	p = 2
	du = *(*int32)(unsafe.Add(a, uint32(b+Q&o<<(uint(p)%32))+3072))
	dv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	R = dr + ds ^ dt + du ^ (dv ^ dw)
	dx = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(R)>>(uint(k)%32))&f)+1024))
	dy = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(R)>>(uint(l)%32))&f)))
	dz = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(R)>>(uint(n)%32))&f)+2048))
	dA = *(*int32)(unsafe.Add(a, uint32(b+R&o<<(uint(p)%32))+3072))
	S = do ^ (dx + dy ^ dz + dA) ^ Q
	dB = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(S)>>(uint(k)%32))&f)+1024))
	dC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(S)>>(uint(l)%32))&f)))
	dD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(S)>>(uint(n)%32))&f)+2048))
	dE = *(*int32)(unsafe.Add(a, uint32(b+S&o<<(uint(p)%32))+3072))
	T = dn ^ (dB + dC ^ dD + dE) ^ R
	dF = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(T)>>(uint(k)%32))&f)+1024))
	dG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(T)>>(uint(l)%32))&f)))
	dH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(T)>>(uint(n)%32))&f)+2048))
	dI = *(*int32)(unsafe.Add(a, uint32(b+T&o<<(uint(p)%32))+3072))
	U = dm ^ (dF + dG ^ dH + dI) ^ S
	dJ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(U)>>(uint(k)%32))&f)+1024))
	dK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(U)>>(uint(l)%32))&f)))
	dL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(U)>>(uint(n)%32))&f)+2048))
	dM = *(*int32)(unsafe.Add(a, uint32(b+U&o<<(uint(p)%32))+3072))
	V = dl ^ (dJ + dK ^ dL + dM) ^ T
	dN = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(V)>>(uint(k)%32))&f)+1024))
	dO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(V)>>(uint(l)%32))&f)))
	dP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(V)>>(uint(n)%32))&f)+2048))
	dQ = *(*int32)(unsafe.Add(a, uint32(b+V&o<<(uint(p)%32))+3072))
	W = dk ^ (dN + dO ^ dP + dQ) ^ U
	dR = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(W)>>(uint(k)%32))&f)+1024))
	dS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(W)>>(uint(l)%32))&f)))
	dT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(W)>>(uint(n)%32))&f)+2048))
	dU = *(*int32)(unsafe.Add(a, uint32(b+W&o<<(uint(p)%32))+3072))
	X = dj ^ (dR + dS ^ dT + dU) ^ V
	dV = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(X)>>(uint(k)%32))&f)+1024))
	dW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(X)>>(uint(l)%32))&f)))
	dX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(X)>>(uint(n)%32))&f)+2048))
	dY = *(*int32)(unsafe.Add(a, uint32(b+X&o<<(uint(p)%32))+3072))
	Y = di ^ (dV + dW ^ dX + dY) ^ W
	dZ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Y)>>(uint(k)%32))&f)+1024))
	d0 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Y)>>(uint(l)%32))&f)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Y)>>(uint(n)%32))&f)+2048))
	d2 = *(*int32)(unsafe.Add(a, uint32(b+Y&o<<(uint(p)%32))+3072))
	Z = dh ^ (dZ + d0 ^ d1 + d2) ^ X
	d3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Z)>>(uint(k)%32))&f)+1024))
	d4 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Z)>>(uint(l)%32))&f)))
	d5 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Z)>>(uint(n)%32))&f)+2048))
	d6 = *(*int32)(unsafe.Add(a, uint32(b+Z&o<<(uint(p)%32))+3072))
	aa = dg ^ (d3 + d4 ^ d5 + d6) ^ Y
	d7 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aa)>>(uint(k)%32))&f)+1024))
	d8 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aa)>>(uint(l)%32))&f)))
	d9 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aa)>>(uint(n)%32))&f)+2048))
	ea = *(*int32)(unsafe.Add(a, uint32(b+aa&o<<(uint(p)%32))+3072))
	ab = df ^ (d7 + d8 ^ d9 + ea) ^ Z
	eb = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ab)>>(uint(k)%32))&f)+1024))
	ec = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ab)>>(uint(l)%32))&f)))
	ed = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ab)>>(uint(n)%32))&f)+2048))
	ee = *(*int32)(unsafe.Add(a, uint32(b+ab&o<<(uint(p)%32))+3072))
	ac = de ^ (eb + ec ^ ed + ee) ^ aa
	ef = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ac)>>(uint(k)%32))&f)+1024))
	eg = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ac)>>(uint(l)%32))&f)))
	eh = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ac)>>(uint(n)%32))&f)+2048))
	ei = *(*int32)(unsafe.Add(a, uint32(b+ac&o<<(uint(p)%32))+3072))
	ad = dd ^ (ef + eg ^ eh + ei) ^ ab
	ej = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ad)>>(uint(k)%32))&f)+1024))
	ek = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ad)>>(uint(l)%32))&f)))
	el = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ad)>>(uint(n)%32))&f)+2048))
	em = *(*int32)(unsafe.Add(a, uint32(b+ad&o<<(uint(p)%32))+3072))
	ae = dc ^ (ej + ek ^ el + em) ^ ac
	en = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ae)>>(uint(k)%32))&f)+1024))
	eo = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ae)>>(uint(l)%32))&f)))
	ep = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ae)>>(uint(n)%32))&f)+2048))
	eq = *(*int32)(unsafe.Add(a, uint32(b+ae&o<<(uint(p)%32))+3072))
	af = db ^ (en + eo ^ ep + eq) ^ ad
	er = *(*int32)(unsafe.Add(a, uint32(b+af&o<<(uint(p)%32))+3072))
	es = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(af)>>(uint(n)%32))&f)+2048))
	et = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(af)>>(uint(k)%32))&f)+1024))
	eu = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(af)>>(uint(l)%32))&f)))
	ev = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	ew = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ew ^ af
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ev ^ (er + (es ^ (eu + et))) ^ ae
	bO = 7
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(G+bO))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(G+3))) = uint8(N)
	ag = 8
	ex = int32(uint32(L) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+6))) = uint8(ex)
	bP = 16
	ey = int32(uint32(L) >> (uint(bP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+5))) = uint8(ey)
	bQ = 24
	ez = int32(uint32(L) >> (uint(bQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+4))) = uint8(ez)
	eA = int32(uint32(N) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+2))) = uint8(eA)
	eB = int32(uint32(N) >> (uint(bP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+1))) = uint8(eB)
	eC = int32(uint32(N) >> (uint(bQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(eC)
	bR = bd + ag
	bS = G + ag
	bT = bI - ag
	if uint32(bO) < uint32(bT) {
		bd = bR
		G = bS
		bI = bT
		bJ = N
		bK = L
		goto v
	}
	bu = bR
	I = bS
	K = N
	F = L
	bU = l2 - bc&-8 - 16
	bg = l2 & 7
w:
	if bg == 0 {
		goto x
	}
	ah = bu + bg
	bY = bu + bU
	ai = 0
	switch bg - 1 {
	case 0:
		ch = ai
		ci = ah
		cj = F
		goto h
	case 1:
		cd = ai
		ce = ah
		cf = F
		goto i
	case 2:
		b9 = ai
		ca = ah
		cb = F
		goto j
	case 3:
		b6 = ah
		b7 = F
		goto k
	case 4:
		b3 = ai
		b4 = ah
		goto l
	case 5:
		b0 = ai
		b1 = 8
		goto m
	case 6:
		goto y
	default:
		ck = K
		cl = F
	}
z:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ck
	bh = j + 8
	c = l3 + 72
	eK = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	eL = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	eN = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	eT = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(l3)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	aj = eY ^ eZ
	q = 14
	g = 1020
	e0 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aj)>>(uint(q)%32))&g)+1024))
	r = 22
	e1 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aj)>>(uint(r)%32))&g)))
	s = 6
	e2 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aj)>>(uint(s)%32))&g)+2048))
	t = 255
	u = 2
	e3 = *(*int32)(unsafe.Add(a, uint32(c+aj&t<<(uint(u)%32))+3072))
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ak = e0 + e1 ^ e2 + e3 ^ (e4 ^ e5)
	e6 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ak)>>(uint(q)%32))&g)+1024))
	e7 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ak)>>(uint(r)%32))&g)))
	e8 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ak)>>(uint(s)%32))&g)+2048))
	e9 = *(*int32)(unsafe.Add(a, uint32(c+ak&t<<(uint(u)%32))+3072))
	al = eX ^ (e6 + e7 ^ e8 + e9) ^ aj
	fa = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(al)>>(uint(q)%32))&g)+1024))
	fb = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(al)>>(uint(r)%32))&g)))
	fc = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(al)>>(uint(s)%32))&g)+2048))
	fd = *(*int32)(unsafe.Add(a, uint32(c+al&t<<(uint(u)%32))+3072))
	am = eW ^ (fa + fb ^ fc + fd) ^ ak
	fe = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(am)>>(uint(q)%32))&g)+1024))
	ff = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(am)>>(uint(r)%32))&g)))
	fg = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(am)>>(uint(s)%32))&g)+2048))
	fh = *(*int32)(unsafe.Add(a, uint32(c+am&t<<(uint(u)%32))+3072))
	an = eV ^ (fe + ff ^ fg + fh) ^ al
	fi = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(an)>>(uint(q)%32))&g)+1024))
	fj = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(an)>>(uint(r)%32))&g)))
	fk = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(an)>>(uint(s)%32))&g)+2048))
	fl = *(*int32)(unsafe.Add(a, uint32(c+an&t<<(uint(u)%32))+3072))
	ao = eU ^ (fi + fj ^ fk + fl) ^ am
	fm = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ao)>>(uint(q)%32))&g)+1024))
	fn = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ao)>>(uint(r)%32))&g)))
	fo = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ao)>>(uint(s)%32))&g)+2048))
	fp = *(*int32)(unsafe.Add(a, uint32(c+ao&t<<(uint(u)%32))+3072))
	ap = eT ^ (fm + fn ^ fo + fp) ^ an
	fq = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ap)>>(uint(q)%32))&g)+1024))
	fr = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ap)>>(uint(r)%32))&g)))
	fs = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ap)>>(uint(s)%32))&g)+2048))
	ft = *(*int32)(unsafe.Add(a, uint32(c+ap&t<<(uint(u)%32))+3072))
	aq = eS ^ (fq + fr ^ fs + ft) ^ ao
	fu = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aq)>>(uint(q)%32))&g)+1024))
	fv = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aq)>>(uint(r)%32))&g)))
	fw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aq)>>(uint(s)%32))&g)+2048))
	fx = *(*int32)(unsafe.Add(a, uint32(c+aq&t<<(uint(u)%32))+3072))
	ar = eR ^ (fu + fv ^ fw + fx) ^ ap
	fy = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ar)>>(uint(q)%32))&g)+1024))
	fz = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ar)>>(uint(r)%32))&g)))
	fA = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ar)>>(uint(s)%32))&g)+2048))
	fB = *(*int32)(unsafe.Add(a, uint32(c+ar&t<<(uint(u)%32))+3072))
	as = eQ ^ (fy + fz ^ fA + fB) ^ aq
	fC = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(as)>>(uint(q)%32))&g)+1024))
	fD = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(as)>>(uint(r)%32))&g)))
	fE = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(as)>>(uint(s)%32))&g)+2048))
	fF = *(*int32)(unsafe.Add(a, uint32(c+as&t<<(uint(u)%32))+3072))
	at = eP ^ (fC + fD ^ fE + fF) ^ ar
	fG = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(at)>>(uint(q)%32))&g)+1024))
	fH = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(at)>>(uint(r)%32))&g)))
	fI = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(at)>>(uint(s)%32))&g)+2048))
	fJ = *(*int32)(unsafe.Add(a, uint32(c+at&t<<(uint(u)%32))+3072))
	au = eO ^ (fG + fH ^ fI + fJ) ^ as
	fK = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(au)>>(uint(q)%32))&g)+1024))
	fL = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(au)>>(uint(r)%32))&g)))
	fM = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(au)>>(uint(s)%32))&g)+2048))
	fN = *(*int32)(unsafe.Add(a, uint32(c+au&t<<(uint(u)%32))+3072))
	av = eN ^ (fK + fL ^ fM + fN) ^ at
	fO = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(av)>>(uint(q)%32))&g)+1024))
	fP = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(av)>>(uint(r)%32))&g)))
	fQ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(av)>>(uint(s)%32))&g)+2048))
	fR = *(*int32)(unsafe.Add(a, uint32(c+av&t<<(uint(u)%32))+3072))
	aw = eM ^ (fO + fP ^ fQ + fR) ^ au
	fS = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aw)>>(uint(q)%32))&g)+1024))
	fT = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aw)>>(uint(r)%32))&g)))
	fU = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aw)>>(uint(s)%32))&g)+2048))
	fV = *(*int32)(unsafe.Add(a, uint32(c+aw&t<<(uint(u)%32))+3072))
	ax = eL ^ (fS + fT ^ fU + fV) ^ av
	fW = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(q)%32))&g)+1024))
	fX = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(r)%32))&g)))
	fY = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(s)%32))&g)+2048))
	fZ = *(*int32)(unsafe.Add(a, uint32(c+ax&t<<(uint(u)%32))+3072))
	ay = eK ^ (fW + fX ^ fY + fZ) ^ aw
	f0 = *(*int32)(unsafe.Add(a, uint32(c+ay&t<<(uint(u)%32))+3072))
	f1 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(s)%32))&g)+2048))
	f2 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(q)%32))&g)+1024))
	f3 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(r)%32))&g)))
	f4 = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	*(*int32)(unsafe.Add(a, uint32(bh))) = f5 ^ ay
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = f4 ^ (f0 + (f1 ^ (f3 + f2))) ^ ax
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(I)+7)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(I)+3)) = uint8(aA)
	cm = 8
	cn = int32(uint32(az) >> (uint(cm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+6)) = uint8(cn)
	co = 16
	cp = int32(uint32(az) >> (uint(co) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+5)) = uint8(cp)
	cq = 24
	cr = int32(uint32(az) >> (uint(cq) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(cr)
	cs = int32(uint32(aA) >> (uint(cm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(cs)
	ct = int32(uint32(aA) >> (uint(co) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(ct)
	cu = int32(uint32(aA) >> (uint(cq) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cu)
	cv = cn
	cw = cu
	cx = cs
	cy = cp
	cz = aA
	cA = az
	cB = cr
	cC = ct
A:
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(cC)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(cw)
	c9 = cA
	goto t
u:
	bu = l0
	I = l1
	K = bb
	F = ba
	bU = bc
	bg = l2
	goto w
x:
	bV = 8
	bW = 16
	bX = 24
	cv = int32(uint32(F) >> (uint(bV) % 32))
	cw = int32(uint32(K) >> (uint(bX) % 32))
	cx = int32(uint32(K) >> (uint(bV) % 32))
	cy = int32(uint32(F) >> (uint(bW) % 32))
	cz = K
	cA = F
	cB = int32(uint32(F) >> (uint(bX) % 32))
	cC = int32(uint32(K) >> (uint(bW) % 32))
	goto A
h:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ci-1))))
	ck = eJ<<24 | ch ^ K
	cl = cj
	goto z
i:
	cg = ce - 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	ch = eI<<16 | cd
	ci = cg
	cj = cf
	goto h
j:
	cc = ca - 1
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	cd = eH<<8 | b9
	ce = cc
	cf = cb
	goto i
k:
	b8 = b6 - 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	b9 = eG
	ca = b8
	cb = b7
	goto j
l:
	b5 = b4 - 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	b6 = b5
	b7 = eF<<24 | b3 ^ F
	goto k
m:
	b2 = b1 + bY - 1
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	b3 = eE<<16 | b0
	b4 = b2
	goto l
y:
	bZ = 7
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bY+bZ))))
	b0 = eD << 8
	b1 = bZ
	goto m
o:
	by = l0
	bz = l1
	bA = bb
	bn = l2
	cP = bc
	bB = ba
	goto q
r:
	O = bA
	P = bB
	goto g
a:
	i5 = int32(uint32(br) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c5-1))) = uint8(i5)
	O = bD
	P = bC
	goto g
b:
	c4 = c3 - 1
	i4 = int32(uint32(br) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(i4)
	c5 = c4
	goto a
c:
	c2 = c1 - 1
	i3 = int32(uint32(br) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(i3)
	c3 = c2
	goto b
d:
	c0 = cZ - 1
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(br)
	c1 = c0
	goto c
e:
	cY = cX - 1
	i2 = int32(uint32(bE) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(i2)
	cZ = cY
	goto d
f:
	cW = cT + cV - 1
	i1 = int32(uint32(bE) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(i1)
	cX = cW
	goto e
s:
	cU = 7
	i0 = int32(uint32(bE) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cT+cU))) = uint8(i0)
	cV = cU
	goto f
}
func Fn11335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	e := m.StepsLeft
	a := m.M
	var qK, b, ev, q, ax, ew, r, ex, s, t, u, v, ey, ez, eA, eB int32
	var w, ay, eC, eD, x, eE, eF, qL, eG, eH, eI, eJ, az, eK, eL, aA int32
	var qM, eM, eN, aB, eO, eP, aC, eQ, eR, aD, eS, eT, aE, eU, eV, eW int32
	var aF, eX, eY, y, eZ, qN, e0, e1, e2, aG, e3, e4, aH, qO, e5, e6 int32
	var aI, e7, e8, aJ, e9, fa, aK, fb, fc, aL, fd, fe, ff, aM, fg, fh int32
	var z, fi, qP, fj, fk, fl, aN, fm, fn, aO, qQ, fo, fp, aP, fq, fr int32
	var aQ, fs, ft, aR, fu, fv, aS, fw, fx, fy, aT, fz, fA, A, fB, qR int32
	var fC, fD, fE, aU, fF, fG, aV, qS, fH, fI, aW, fJ, fK, aX, fL, fM int32
	var aY, fN, fO, aZ, fP, fQ, fR, a0, fS, fT, B, fU, qT, fV, fW, fX int32
	var a1, fY, fZ, a2, qU, f0, f1, a3, f2, f3, a4, f4, f5, a5, f6, f7 int32
	var a6, f8, f9, ga, a7, gb, gc, C, gd, qV, ge, gf, gg, a8, gh, gi int32
	var a9, qW, gj, gk, ba, gl, gm, bb, gn, gp, bc, gq, gr, bd, gs, gt int32
	var gu, be, gv, gw, D, gx, qX, gy, gz, gA, bf, gB, gC, bg, qY, gD int32
	var gE, bh, gF, gG, bi, gH, gI, bj, gJ, gK, bk, gL, gM, gN, bl, gO int32
	var gP, E, gQ, qZ, gR, gS, gT, bm, gU, gV, bn, q0, gW, gX, bo, gY int32
	var gZ, bp, g0, g1, bq, g2, g3, br, g4, g5, g6, bs, g7, g8, F, g9 int32
	var ha, hb, bt, hc, hd, he, q1, q2, hf, hg, bu, hh, hi, hj, hk, hl int32
	var G, H, k, hm, I, hn, ho, hp, bv, bw, f, c, hq, J, hr, hs int32
	var ht, l, hu, n, hv, q3, hw, hx, hy, q4, hz, hA, hB, q5, hC, hD int32
	var hE, q6, hF, hG, hH, hI, q7, hJ, hK, hL, hM, q8, hN, hO, hP, q9 int32
	var hQ, hR, K, hS, hT, ra, hU, hV, hW, hX, bx, hY, hZ, by, rb, h0 int32
	var h1, bz, h2, h3, bA, h4, h5, bB, h6, h7, bC, h8, h9, ia, bD, ib int32
	var ic, L, id, rc, ie, ig, ih, bE, ii, ij, bF, rd, ik, il, bG, im int32
	var in, bH, io, ip, bI, iq, ir, bJ, is, it, iu, bK, iv, iw, N, ix int32
	var re, iy, iz, iA, bL, iB, iC, bM, rf, iD, iE, bN, iF, iG, bO, iH int32
	var iI, bP, iJ, iK, bQ, iL, iM, iN, bR, iO, iP, O, iQ, rg, iR, iS int32
	var iT, bS, iU, iV, bT, rh, iW, iX, bU, iY, iZ, bV, i0, i1, bW, i2 int32
	var i3, bX, i4, i5, i6, bY, i7, i8, P, i9, ri, ja, jb, jc, bZ, jd int32
	var je, b0, rj, jf, jg, b1, jh, ji, b2, jj, jk, b3, jl, jm, b4, jn int32
	var jo, jp, b5, jq, jr, Q, js, rk, jt, ju, jv, b6, jw, jx, b7, rl int32
	var jy, jz, b8, jA, jB, b9, jC, jD, ca, jE, jF, cb, jG, jH, jI, cc int32
	var jJ, jK, R, jL, rm, jM, jN, jO, cd, jP, jQ, ce, rn, jR, jS, cf int32
	var jT, jU, cg, jV, jW, ch, jX, jY, ci, jZ, j0, j1, cj, j2, j3, S int32
	var j4, ro, j5, j6, j7, ck, j8, j9, cl, rp, ka, kb, cm, kc, kd, cn int32
	var ke, kf, co, kg, kh, cp, ki, kj, kk, cq, kl, km, T, kn, ko, kp int32
	var cr, kq, kr, ks, rq, rr, kt, ku, cs, kv, kw, kx, ky, kz, g, U int32
	var V, W, h, kA, kB, kC, kD, kE, kF, kG, kH, kI, X, d, kJ, kK int32
	var kL, kM, Y, ct, kN, cu, kO, cv, Z, kP, kQ, rs, kR, kS, kT, kU int32
	var cw, kV, kW, cx, rt, kX, kY, cy, kZ, k0, cz, k1, k2, cA, k3, k4 int32
	var cB, k5, k6, k7, cC, k8, k9, aa, la, ru, lb, lc, ld, cD, le, lf int32
	var cE, rv, lg, lh, cF, li, lj, cG, lk, ll, cH, lm, ln, cI, lo, lp int32
	var lq, cJ, lr, ls, ab, lt, rw, lu, lv, lw, cK, lx, ly, cL, rx, lz int32
	var lA, cM, lB, lC, cN, lD, lE, cO, lF, lG, cP, lH, lI, lJ, cQ, lK int32
	var lL, ac, lM, ry, lN, lO, lP, cR, lQ, lR, cS, rz, lS, lT, cT, lU int32
	var lV, cU, lW, lX, cV, lY, lZ, cW, l6, l7, l8, cX, l9, ma, ad, mb int32
	var rA, mc, md, me, cY, mf, mg, cZ, rB, mh, mi, c0, mj, mk, c1, ml int32
	var mm, c2, mn, mo, c3, mp, mq, mr, c4, ms, mt, ae, mu, rC, mv, mw int32
	var mx, c5, my, mz, c6, rD, mA, mB, c7, mC, mD, c8, mE, mF, c9, mG int32
	var mH, da, mI, mJ, mK, db, mL, mM, af, mN, rE, mO, mP, mQ, dc, mR int32
	var mS, dd, rF, mT, mU, de, mV, mW, df, mX, mY, dg, mZ, m0, dh, m1 int32
	var m2, m3, di, m4, m5, ag, m6, rG, m7, m8, m9, dj, na, nb, dk, rH int32
	var nc, nd, dl, ne, nf, dm, ng, nh, dn, ni, nj, do, nk, nl, nm, dp int32
	var nn, no, ah, np, nq, nr, dq, ns, nt, nu, rI, rJ, nv, nw, dr, nx int32
	var ny, nz, nA, nB, nC, rK, ai, rL, aj, o, rM, nD, rN, nE, rO, rP int32
	var rQ, rR, nF, nG, nH, ds, dt, du, ak, nI, dv, al, nJ, am, nK, dw int32
	var nL, dx, an, nM, nN, rS, nO, nP, nQ, nR, dy, nS, nT, dz, rT, nU int32
	var nV, dA, nW, nX, dB, nY, nZ, dC, n0, n1, dD, n2, n3, n4, dE, n5 int32
	var n6, ao, n7, rU, n8, n9, oa, dF, ob, oc, dG, rV, od, oe, dH, of int32
	var og, dI, oh, oi, dJ, oj, ok, dK, ol, om, on, dL, oo, op, ap, oq int32
	var rW, or, os, ot, dM, ou, ov, dN, rX, ow, ox, dO, oy, oz, dP, oA int32
	var oB, dQ, oC, oD, dR, oE, oF, oG, dS, oH, oI, aq, oJ, rY, oK, oL int32
	var oM, dT, oN, oO, dU, rZ, oP, oQ, dV, oR, oS, dW, oT, oU, dX, oV int32
	var oW, dY, oX, oY, oZ, dZ, o0, o1, ar, o2, r0, o3, o4, o5, d0, o6 int32
	var o7, d1, r1, o8, o9, d2, pa, pb, d3, pc, pd, d4, pe, pf, d5, pg int32
	var ph, pi, d6, pj, pk, as, pl, r2, pm, pn, po, d7, pp, pq, d8, r3 int32
	var pr, ps, d9, pt, pu, ea, pv, pw, eb, px, py, ec, pz, pA, pB, ed int32
	var pC, pD, at, pE, r4, pF, pG, pH, ee, pI, pJ, ef, r5, pK, pL, eg int32
	var pM, pN, eh, pO, pP, ei, pQ, pR, ej, pS, pT, pU, ek, pV, pW, au int32
	var pX, r6, pY, pZ, p0, el, p1, p2, em, r7, p3, p4, en, p5, p6, eo int32
	var p7, p8, ep, p9, qa, eq, qb, qc, qd, er, qe, qf, av, qg, qh, qi int32
	var es, qj, qk, ql, r8, r9, qm, qn, et, qo, qp, qq, qr, qs, p, qt int32
	var sa, eu, sb, aw, qu, sc, qv, qw, sd, qx, qy, se, qz, qA, qB, qC int32
	var sf, qD, qE, sg, qF, sh, i, j, qG, si, qH, sj, qI, sk, sl, sm int32
	var sn, qJ int32
	qK = m.G0
	b = qK - 16
	m.G0 = b
	ev = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	q = 16711935
	ax = 8
	ew = 24
	r = base.I32_rotr(ev&q, ax) | base.I32_rotr(ev, ew)&q
	ex = *(*int32)(unsafe.Add(a, uint32(l4)))
	s = base.I32_rotr(ex&q, ax) | base.I32_rotr(ex, ew)&q
	t = l2 - ax
	if l5 != 0 {
		goto n
	}
	if l2 < 8 {
		goto o
	}
	X = l0
	d = l1
	kJ = s
	kK = r
	kL = l2
p:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	kM = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = 16711935
	ct = 8
	kN = 24
	cu = base.I32_rotr(kM&Y, ct) | base.I32_rotr(kM, kN)&Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	kO = *(*int32)(unsafe.Add(a, uint32(X+4)))
	cv = base.I32_rotr(kO&Y, ct) | base.I32_rotr(kO, kN)&Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	Z = b + ct
	kP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	kQ = 16
	rs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(l3)))
	kT = *(*int32)(unsafe.Add(a, uint32(Z)))
	kU = int32(uint32(kT) >> (uint(kQ) % 32))
	cw = kS * kU
	if cw != 0 {
		goto q
	}
	cx = 1 - (kU + kS)
r:
	rt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kX = rt + int32(uint32(kP)>>(uint(kQ)%32))
	kY = (cx ^ kX) & 65535
	cy = kR * kY
	if cy != 0 {
		goto s
	}
	cz = 1 - (kY + kR)
t:
	k1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	k2 = kP & 65535
	cA = k1 * k2
	if cA != 0 {
		goto u
	}
	cB = 1 - (k1 + k2)
v:
	k5 = kT + rs
	k6 = (cz + (cB ^ k5)) & 65535
	k7 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	cC = k6 * k7
	if cC != 0 {
		goto w
	}
	aa = 1 - (k7 + k6)
x:
	la = aa + cz
	ru = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	lb = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	lc = (aa ^ cx) & 65535
	ld = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	cD = lc * ld
	if cD != 0 {
		goto y
	}
	cE = 1 - (ld + lc)
z:
	rv = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	lg = rv + (k5 ^ la)
	lh = (cE ^ lg) & 65535
	cF = lb * lh
	if cF != 0 {
		goto A
	}
	cG = 1 - (lh + lb)
B:
	lk = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ll = (cB ^ la) & 65535
	cH = lk * ll
	if cH != 0 {
		goto C
	}
	cI = 1 - (lk + ll)
D:
	lo = ru + (aa ^ kX)
	lp = (cG + (cI ^ lo)) & 65535
	lq = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	cJ = lp * lq
	if cJ != 0 {
		goto E
	}
	ab = 1 - (lq + lp)
F:
	lt = ab + cG
	rw = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	lu = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	lv = (ab ^ cE) & 65535
	lw = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	cK = lv * lw
	if cK != 0 {
		goto G
	}
	cL = 1 - (lw + lv)
H:
	rx = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	lz = rx + (lo ^ lt)
	lA = (cL ^ lz) & 65535
	cM = lu * lA
	if cM != 0 {
		goto I
	}
	cN = 1 - (lA + lu)
J:
	lD = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	lE = (cI ^ lt) & 65535
	cO = lD * lE
	if cO != 0 {
		goto K
	}
	cP = 1 - (lD + lE)
L:
	lH = rw + (ab ^ lg)
	lI = (cN + (cP ^ lH)) & 65535
	lJ = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	cQ = lI * lJ
	if cQ != 0 {
		goto M
	}
	ac = 1 - (lJ + lI)
N:
	lM = ac + cN
	ry = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	lN = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	lO = (ac ^ cL) & 65535
	lP = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	cR = lO * lP
	if cR != 0 {
		goto O
	}
	cS = 1 - (lP + lO)
P:
	rz = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	lS = rz + (lH ^ lM)
	lT = (cS ^ lS) & 65535
	cT = lN * lT
	if cT != 0 {
		goto Q
	}
	cU = 1 - (lT + lN)
R:
	lW = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	lX = (cP ^ lM) & 65535
	cV = lW * lX
	if cV != 0 {
		goto S
	}
	cW = 1 - (lW + lX)
T:
	l6 = ry + (ac ^ lz)
	l7 = (cU + (cW ^ l6)) & 65535
	l8 = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	cX = l7 * l8
	if cX != 0 {
		goto U
	}
	ad = 1 - (l8 + l7)
V:
	mb = ad + cU
	rA = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	mc = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	md = (ad ^ cS) & 65535
	me = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	cY = md * me
	if cY != 0 {
		goto W
	}
	cZ = 1 - (me + md)
X:
	rB = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	mh = rB + (l6 ^ mb)
	mi = (cZ ^ mh) & 65535
	c0 = mc * mi
	if c0 != 0 {
		goto Y
	}
	c1 = 1 - (mi + mc)
Z:
	ml = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	mm = (cW ^ mb) & 65535
	c2 = ml * mm
	if c2 != 0 {
		goto aa
	}
	c3 = 1 - (ml + mm)
ab:
	mp = rA + (ad ^ lS)
	mq = (c1 + (c3 ^ mp)) & 65535
	mr = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	c4 = mq * mr
	if c4 != 0 {
		goto ac
	}
	ae = 1 - (mr + mq)
ad:
	mu = ae + c1
	rC = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	mv = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	mw = (ae ^ cZ) & 65535
	mx = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	c5 = mw * mx
	if c5 != 0 {
		goto ae
	}
	c6 = 1 - (mx + mw)
af:
	rD = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	mA = rD + (mp ^ mu)
	mB = (c6 ^ mA) & 65535
	c7 = mv * mB
	if c7 != 0 {
		goto ag
	}
	c8 = 1 - (mB + mv)
ah:
	mE = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	mF = (c3 ^ mu) & 65535
	c9 = mE * mF
	if c9 != 0 {
		goto ai
	}
	da = 1 - (mE + mF)
aj:
	mI = rC + (ae ^ mh)
	mJ = (c8 + (da ^ mI)) & 65535
	mK = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	db = mJ * mK
	if db != 0 {
		goto ak
	}
	af = 1 - (mK + mJ)
al:
	mN = af + c8
	rE = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	mO = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	mP = (af ^ c6) & 65535
	mQ = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	dc = mP * mQ
	if dc != 0 {
		goto am
	}
	dd = 1 - (mQ + mP)
an:
	rF = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	mT = rF + (mI ^ mN)
	mU = (dd ^ mT) & 65535
	de = mO * mU
	if de != 0 {
		goto ao
	}
	df = 1 - (mU + mO)
ap:
	mX = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	mY = (da ^ mN) & 65535
	dg = mX * mY
	if dg != 0 {
		goto aq
	}
	dh = 1 - (mX + mY)
ar:
	m1 = rE + (af ^ mA)
	m2 = (df + (dh ^ m1)) & 65535
	m3 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	di = m2 * m3
	if di != 0 {
		goto as
	}
	ag = 1 - (m3 + m2)
at:
	m6 = ag + df
	rG = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	m7 = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	m8 = (ag ^ dd) & 65535
	m9 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	dj = m8 * m9
	if dj != 0 {
		goto au
	}
	dk = 1 - (m9 + m8)
av:
	rH = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	nc = rH + (m1 ^ m6)
	nd = (dk ^ nc) & 65535
	dl = m7 * nd
	if dl != 0 {
		goto aw
	}
	dm = 1 - (nd + m7)
ax:
	ng = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	nh = (dh ^ m6) & 65535
	dn = ng * nh
	if dn != 0 {
		goto ay
	}
	do = 1 - (ng + nh)
az:
	nk = rG + (ag ^ mT)
	nl = (dm + (do ^ nk)) & 65535
	nm = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	dp = nl * nm
	if dp != 0 {
		goto aA
	}
	ah = 1 - (nm + nl)
aB:
	np = ah + dm
	nq = (ah ^ dk) & 65535
	nr = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	dq = nq * nr
	if dq != 0 {
		goto aC
	}
	nu = 1 - (nr + nq)
aD:
	rI = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	rJ = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	nv = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	nw = (do ^ np) & 65535
	dr = nv * nw
	if dr != 0 {
		goto aE
	}
	nz = 1 - (nw + nv)
aF:
	nA = 65535
	nB = 16
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = nz&nA | (rI+(ah^nc))<<(uint(nB)%32)
	*(*int32)(unsafe.Add(a, uint32(Z))) = (rJ+(np^nk))&nA | nu<<(uint(nB)%32)
	nC = 7
	rK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = kK ^ rK
	*(*uint8)(unsafe.Add(a, uint32(d+nC))) = uint8(ai)
	rL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = kJ ^ rL
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(aj)
	o = 8
	rM = int32(uint32(ai) >> (uint(o) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(rM)
	nD = 16
	rN = int32(uint32(ai) >> (uint(nD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(rN)
	nE = 24
	rO = int32(uint32(ai) >> (uint(nE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(rO)
	rP = int32(uint32(aj) >> (uint(o) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(rP)
	rQ = int32(uint32(aj) >> (uint(nD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(rQ)
	rR = int32(uint32(aj) >> (uint(nE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rR)
	nF = X + o
	nG = d + o
	nH = kL - o
	if uint32(nC) < uint32(nH) {
		X = nF
		d = nG
		kJ = cu
		kK = cv
		kL = nH
		goto p
	}
	ds = nF
	dt = nG
	du = cu
	ak = l2 & 7
	nI = l2 - t&-8 - 16
	dv = cv
aG:
	if ak == 0 {
		goto aH
	}
	al = 8
	nJ = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	am = 16711935
	nK = 24
	dw = base.I32_rotr(nJ&am, al) | base.I32_rotr(nJ, nK)&am
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dw
	nL = *(*int32)(unsafe.Add(a, uint32(ds)))
	dx = base.I32_rotr(nL&am, al) | base.I32_rotr(nL, nK)&am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	an = b + al
	nM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	nN = 16
	rS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	nO = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	nP = *(*int32)(unsafe.Add(a, uint32(l3)))
	nQ = *(*int32)(unsafe.Add(a, uint32(an)))
	nR = int32(uint32(nQ) >> (uint(nN) % 32))
	dy = nP * nR
	if dy != 0 {
		goto aI
	}
	dz = 1 - (nR + nP)
aJ:
	rT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	nU = rT + int32(uint32(nM)>>(uint(nN)%32))
	nV = (dz ^ nU) & 65535
	dA = nO * nV
	if dA != 0 {
		goto aK
	}
	dB = 1 - (nV + nO)
aL:
	nY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	nZ = nM & 65535
	dC = nY * nZ
	if dC != 0 {
		goto aM
	}
	dD = 1 - (nY + nZ)
aN:
	n2 = nQ + rS
	n3 = (dB + (dD ^ n2)) & 65535
	n4 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	dE = n3 * n4
	if dE != 0 {
		goto aO
	}
	ao = 1 - (n4 + n3)
aP:
	n7 = ao + dB
	rU = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	n8 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	n9 = (ao ^ dz) & 65535
	oa = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dF = n9 * oa
	if dF != 0 {
		goto aQ
	}
	dG = 1 - (oa + n9)
aR:
	rV = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	od = rV + (n2 ^ n7)
	oe = (dG ^ od) & 65535
	dH = n8 * oe
	if dH != 0 {
		goto aS
	}
	dI = 1 - (oe + n8)
aT:
	oh = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	oi = (dD ^ n7) & 65535
	dJ = oh * oi
	if dJ != 0 {
		goto aU
	}
	dK = 1 - (oh + oi)
aV:
	ol = rU + (ao ^ nU)
	om = (dI + (dK ^ ol)) & 65535
	on = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	dL = om * on
	if dL != 0 {
		goto aW
	}
	ap = 1 - (on + om)
aX:
	oq = ap + dI
	rW = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	or = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	os = (ap ^ dG) & 65535
	ot = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	dM = os * ot
	if dM != 0 {
		goto aY
	}
	dN = 1 - (ot + os)
aZ:
	rX = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	ow = rX + (ol ^ oq)
	ox = (dN ^ ow) & 65535
	dO = or * ox
	if dO != 0 {
		goto a0
	}
	dP = 1 - (ox + or)
a1:
	oA = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	oB = (dK ^ oq) & 65535
	dQ = oA * oB
	if dQ != 0 {
		goto a2
	}
	dR = 1 - (oA + oB)
a3:
	oE = rW + (ap ^ od)
	oF = (dP + (dR ^ oE)) & 65535
	oG = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	dS = oF * oG
	if dS != 0 {
		goto a4
	}
	aq = 1 - (oG + oF)
a5:
	oJ = aq + dP
	rY = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	oK = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	oL = (aq ^ dN) & 65535
	oM = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	dT = oL * oM
	if dT != 0 {
		goto a6
	}
	dU = 1 - (oM + oL)
a7:
	rZ = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	oP = rZ + (oE ^ oJ)
	oQ = (dU ^ oP) & 65535
	dV = oK * oQ
	if dV != 0 {
		goto a8
	}
	dW = 1 - (oQ + oK)
a9:
	oT = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	oU = (dR ^ oJ) & 65535
	dX = oT * oU
	if dX != 0 {
		goto ba
	}
	dY = 1 - (oT + oU)
bb:
	oX = rY + (aq ^ ow)
	oY = (dW + (dY ^ oX)) & 65535
	oZ = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	dZ = oY * oZ
	if dZ != 0 {
		goto bc
	}
	ar = 1 - (oZ + oY)
bd:
	o2 = ar + dW
	r0 = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	o3 = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	o4 = (ar ^ dU) & 65535
	o5 = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	d0 = o4 * o5
	if d0 != 0 {
		goto be
	}
	d1 = 1 - (o5 + o4)
bf:
	r1 = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	o8 = r1 + (oX ^ o2)
	o9 = (d1 ^ o8) & 65535
	d2 = o3 * o9
	if d2 != 0 {
		goto bg
	}
	d3 = 1 - (o9 + o3)
bh:
	pc = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	pd = (dY ^ o2) & 65535
	d4 = pc * pd
	if d4 != 0 {
		goto bi
	}
	d5 = 1 - (pc + pd)
bj:
	pg = r0 + (ar ^ oP)
	ph = (d3 + (d5 ^ pg)) & 65535
	pi = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	d6 = ph * pi
	if d6 != 0 {
		goto bk
	}
	as = 1 - (pi + ph)
bl:
	pl = as + d3
	r2 = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	pm = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	pn = (as ^ d1) & 65535
	po = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	d7 = pn * po
	if d7 != 0 {
		goto bm
	}
	d8 = 1 - (po + pn)
bn:
	r3 = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	pr = r3 + (pg ^ pl)
	ps = (d8 ^ pr) & 65535
	d9 = pm * ps
	if d9 != 0 {
		goto bo
	}
	ea = 1 - (ps + pm)
bp:
	pv = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	pw = (d5 ^ pl) & 65535
	eb = pv * pw
	if eb != 0 {
		goto bq
	}
	ec = 1 - (pv + pw)
br:
	pz = r2 + (as ^ o8)
	pA = (ea + (ec ^ pz)) & 65535
	pB = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	ed = pA * pB
	if ed != 0 {
		goto bs
	}
	at = 1 - (pB + pA)
bt:
	pE = at + ea
	r4 = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	pF = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	pG = (at ^ d8) & 65535
	pH = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	ee = pG * pH
	if ee != 0 {
		goto bu
	}
	ef = 1 - (pH + pG)
bv:
	r5 = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	pK = r5 + (pz ^ pE)
	pL = (ef ^ pK) & 65535
	eg = pF * pL
	if eg != 0 {
		goto bw
	}
	eh = 1 - (pL + pF)
bx:
	pO = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	pP = (ec ^ pE) & 65535
	ei = pO * pP
	if ei != 0 {
		goto by
	}
	ej = 1 - (pO + pP)
bz:
	pS = r4 + (at ^ pr)
	pT = (eh + (ej ^ pS)) & 65535
	pU = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ek = pT * pU
	if ek != 0 {
		goto bA
	}
	au = 1 - (pU + pT)
bB:
	pX = au + eh
	r6 = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	pY = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	pZ = (au ^ ef) & 65535
	p0 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	el = pZ * p0
	if el != 0 {
		goto bC
	}
	em = 1 - (p0 + pZ)
bD:
	r7 = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	p3 = r7 + (pS ^ pX)
	p4 = (em ^ p3) & 65535
	en = pY * p4
	if en != 0 {
		goto bE
	}
	eo = 1 - (p4 + pY)
bF:
	p7 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	p8 = (ej ^ pX) & 65535
	ep = p7 * p8
	if ep != 0 {
		goto bG
	}
	eq = 1 - (p7 + p8)
bH:
	qb = r6 + (au ^ pK)
	qc = (eo + (eq ^ qb)) & 65535
	qd = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	er = qc * qd
	if er != 0 {
		goto bI
	}
	av = 1 - (qd + qc)
bJ:
	qg = av + eo
	qh = (av ^ em) & 65535
	qi = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	es = qh * qi
	if es != 0 {
		goto bK
	}
	ql = 1 - (qi + qh)
bL:
	r8 = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	r9 = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	qm = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	qn = (eq ^ qg) & 65535
	et = qm * qn
	if et != 0 {
		goto bM
	}
	qq = 1 - (qn + qm)
bN:
	qr = 65535
	qs = 16
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = qq&qr | (r8+(av^p3))<<(uint(qs)%32)
	*(*int32)(unsafe.Add(a, uint32(an))) = (r9+(qg^qb))&qr | ql<<(uint(qs)%32)
	p = dt + ak
	qt = dt + nI
	sa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eu = sa ^ dv
	sb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = sb ^ du
	switch ak - 1 {
	case 0:
		qF = p
		goto a
	case 1:
		qD = p
		goto b
	case 2:
		qB = p
		goto c
	case 3:
		qz = p
		goto d
	case 4:
		qx = p
		goto e
	case 5:
		qv = al
		goto f
	case 6:
		goto bO
	default:
		i = dx
		j = dw
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(i)
	qG = 8
	si = int32(uint32(j) >> (uint(qG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(si)
	qH = 16
	sj = int32(uint32(j) >> (uint(qH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(sj)
	qI = 24
	sk = int32(uint32(j) >> (uint(qI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(sk)
	sl = int32(uint32(i) >> (uint(qG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(sl)
	sm = int32(uint32(i) >> (uint(qH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(sm)
	sn = int32(uint32(i) >> (uint(qI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(sn)
	qJ = j
bP:
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(qJ)
	m.G0 = b + 16
	m.StepsLeft = e
	return
n:
	if l2 < 8 {
		goto bQ
	}
	u = l0
	v = l1
	ey = l2
	ez = s
	eA = r
bR:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(u)))
	w = 16711935
	ay = 8
	eC = 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez ^ (base.I32_rotr(eB&w, ay) | base.I32_rotr(eB, eC)&w)
	eD = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_rotr(eD&w, ay) | base.I32_rotr(eD, eC)&w ^ eA
	x = b + ay
	eE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eF = 16
	qL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(l3)))
	eI = *(*int32)(unsafe.Add(a, uint32(x)))
	eJ = int32(uint32(eI) >> (uint(eF) % 32))
	az = eH * eJ
	if az != 0 {
		goto bS
	}
	aA = 1 - (eJ + eH)
bT:
	qM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eM = qM + int32(uint32(eE)>>(uint(eF)%32))
	eN = (aA ^ eM) & 65535
	aB = eG * eN
	if aB != 0 {
		goto bU
	}
	aC = 1 - (eN + eG)
bV:
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	eR = eE & 65535
	aD = eQ * eR
	if aD != 0 {
		goto bW
	}
	aE = 1 - (eQ + eR)
bX:
	eU = eI + qL
	eV = (aC + (aE ^ eU)) & 65535
	eW = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aF = eV * eW
	if aF != 0 {
		goto bY
	}
	y = 1 - (eW + eV)
bZ:
	eZ = y + aC
	qN = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	e0 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	e1 = (y ^ aA) & 65535
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aG = e1 * e2
	if aG != 0 {
		goto b0
	}
	aH = 1 - (e2 + e1)
b1:
	qO = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	e5 = qO + (eU ^ eZ)
	e6 = (aH ^ e5) & 65535
	aI = e0 * e6
	if aI != 0 {
		goto b2
	}
	aJ = 1 - (e6 + e0)
b3:
	e9 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	fa = (aE ^ eZ) & 65535
	aK = e9 * fa
	if aK != 0 {
		goto b4
	}
	aL = 1 - (e9 + fa)
b5:
	fd = qN + (y ^ eM)
	fe = (aJ + (aL ^ fd)) & 65535
	ff = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aM = fe * ff
	if aM != 0 {
		goto b6
	}
	z = 1 - (ff + fe)
b7:
	fi = z + aJ
	qP = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	fj = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	fk = (z ^ aH) & 65535
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	aN = fk * fl
	if aN != 0 {
		goto b8
	}
	aO = 1 - (fl + fk)
b9:
	qQ = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	fo = qQ + (fd ^ fi)
	fp = (aO ^ fo) & 65535
	aP = fj * fp
	if aP != 0 {
		goto ca
	}
	aQ = 1 - (fp + fj)
cb:
	fs = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	ft = (aL ^ fi) & 65535
	aR = fs * ft
	if aR != 0 {
		goto cc
	}
	aS = 1 - (fs + ft)
cd:
	fw = qP + (z ^ e5)
	fx = (aQ + (aS ^ fw)) & 65535
	fy = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	aT = fx * fy
	if aT != 0 {
		goto ce
	}
	A = 1 - (fy + fx)
cf:
	fB = A + aQ
	qR = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	fC = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	fD = (A ^ aO) & 65535
	fE = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	aU = fD * fE
	if aU != 0 {
		goto cg
	}
	aV = 1 - (fE + fD)
ch:
	qS = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	fH = qS + (fw ^ fB)
	fI = (aV ^ fH) & 65535
	aW = fC * fI
	if aW != 0 {
		goto ci
	}
	aX = 1 - (fI + fC)
cj:
	fL = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	fM = (aS ^ fB) & 65535
	aY = fL * fM
	if aY != 0 {
		goto ck
	}
	aZ = 1 - (fL + fM)
cl:
	fP = qR + (A ^ fo)
	fQ = (aX + (aZ ^ fP)) & 65535
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	a0 = fQ * fR
	if a0 != 0 {
		goto cm
	}
	B = 1 - (fR + fQ)
cn:
	fU = B + aX
	qT = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	fV = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	fW = (B ^ aV) & 65535
	fX = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	a1 = fW * fX
	if a1 != 0 {
		goto co
	}
	a2 = 1 - (fX + fW)
cp:
	qU = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	f0 = qU + (fP ^ fU)
	f1 = (a2 ^ f0) & 65535
	a3 = fV * f1
	if a3 != 0 {
		goto cq
	}
	a4 = 1 - (f1 + fV)
cr:
	f4 = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	f5 = (aZ ^ fU) & 65535
	a5 = f4 * f5
	if a5 != 0 {
		goto cs
	}
	a6 = 1 - (f4 + f5)
ct:
	f8 = qT + (B ^ fH)
	f9 = (a4 + (a6 ^ f8)) & 65535
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	a7 = f9 * ga
	if a7 != 0 {
		goto cu
	}
	C = 1 - (ga + f9)
cv:
	gd = C + a4
	qV = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	gf = (C ^ a2) & 65535
	gg = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	a8 = gf * gg
	if a8 != 0 {
		goto cw
	}
	a9 = 1 - (gg + gf)
cx:
	qW = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	gj = qW + (f8 ^ gd)
	gk = (a9 ^ gj) & 65535
	ba = ge * gk
	if ba != 0 {
		goto cy
	}
	bb = 1 - (gk + ge)
cz:
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	gp = (a6 ^ gd) & 65535
	bc = gn * gp
	if bc != 0 {
		goto cA
	}
	bd = 1 - (gn + gp)
cB:
	gs = qV + (C ^ f0)
	gt = (bb + (bd ^ gs)) & 65535
	gu = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	be = gt * gu
	if be != 0 {
		goto cC
	}
	D = 1 - (gu + gt)
cD:
	gx = D + bb
	qX = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	gy = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	gz = (D ^ a9) & 65535
	gA = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	bf = gz * gA
	if bf != 0 {
		goto cE
	}
	bg = 1 - (gA + gz)
cF:
	qY = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	gD = qY + (gs ^ gx)
	gE = (bg ^ gD) & 65535
	bh = gy * gE
	if bh != 0 {
		goto cG
	}
	bi = 1 - (gE + gy)
cH:
	gH = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	gI = (bd ^ gx) & 65535
	bj = gH * gI
	if bj != 0 {
		goto cI
	}
	bk = 1 - (gH + gI)
cJ:
	gL = qX + (D ^ gj)
	gM = (bi + (bk ^ gL)) & 65535
	gN = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	bl = gM * gN
	if bl != 0 {
		goto cK
	}
	E = 1 - (gN + gM)
cL:
	gQ = E + bi
	qZ = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	gR = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	gS = (E ^ bg) & 65535
	gT = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	bm = gS * gT
	if bm != 0 {
		goto cM
	}
	bn = 1 - (gT + gS)
cN:
	q0 = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	gW = q0 + (gL ^ gQ)
	gX = (bn ^ gW) & 65535
	bo = gR * gX
	if bo != 0 {
		goto cO
	}
	bp = 1 - (gX + gR)
cP:
	g0 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	g1 = (bk ^ gQ) & 65535
	bq = g0 * g1
	if bq != 0 {
		goto cQ
	}
	br = 1 - (g0 + g1)
cR:
	g4 = qZ + (E ^ gD)
	g5 = (bp + (br ^ g4)) & 65535
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	bs = g5 * g6
	if bs != 0 {
		goto cS
	}
	F = 1 - (g6 + g5)
cT:
	g9 = F + bp
	ha = (F ^ bn) & 65535
	hb = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	bt = ha * hb
	if bt != 0 {
		goto cU
	}
	he = 1 - (hb + ha)
cV:
	q1 = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	q2 = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	hf = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	hg = (br ^ g9) & 65535
	bu = hf * hg
	if bu != 0 {
		goto cW
	}
	hj = 1 - (hg + hf)
cX:
	hk = 65535
	hl = 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = hj&hk | (q1+(F^gW))<<(uint(hl)%32)
	*(*int32)(unsafe.Add(a, uint32(x))) = (q2+(g9^g4))&hk | he<<(uint(hl)%32)
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = 16711935
	k = 8
	hm = 24
	*(*int32)(unsafe.Add(a, uint32(v))) = base.I32_rotr(G&H, k) | base.I32_rotr(G, hm)&H
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(v+4))) = base.I32_rotr(I&H, k) | base.I32_rotr(I, hm)&H
	hn = u + k
	ho = v + k
	hp = ey - k
	if 7 < uint32(hp) {
		u = hn
		v = ho
		ey = hp
		ez = G
		eA = I
		goto bR
	}
	bv = hn
	bw = ho
	f = G
	c = I
	hq = l2 - t&-8 - 16
	J = l2 & 7
cY:
	if J == 0 {
		goto cZ
	}
	l = bv + J
	hu = bv + hq
	n = 0
	switch J - 1 {
	case 0:
		hN = n
		hO = l
		hP = c
		goto h
	case 1:
		hJ = n
		hK = l
		hL = c
		goto i
	case 2:
		hF = n
		hG = l
		hH = c
		goto j
	case 3:
		hC = l
		hD = c
		goto k
	case 4:
		hz = n
		hA = l
		goto l
	case 5:
		hw = n
		hx = 8
		goto m
	case 6:
		goto c0
	default:
		hQ = f
		hR = c
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hQ
	K = b + 8
	hS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hT = 16
	ra = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(l3)))
	hW = *(*int32)(unsafe.Add(a, uint32(K)))
	hX = int32(uint32(hW) >> (uint(hT) % 32))
	bx = hV * hX
	if bx != 0 {
		goto c2
	}
	by = 1 - (hX + hV)
c3:
	rb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h0 = rb + int32(uint32(hS)>>(uint(hT)%32))
	h1 = (by ^ h0) & 65535
	bz = hU * h1
	if bz != 0 {
		goto c4
	}
	bA = 1 - (h1 + hU)
c5:
	h4 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	h5 = hS & 65535
	bB = h4 * h5
	if bB != 0 {
		goto c6
	}
	bC = 1 - (h4 + h5)
c7:
	h8 = hW + ra
	h9 = (bA + (bC ^ h8)) & 65535
	ia = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bD = h9 * ia
	if bD != 0 {
		goto c8
	}
	L = 1 - (ia + h9)
c9:
	id = L + bA
	rc = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ie = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ig = (L ^ by) & 65535
	ih = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	bE = ig * ih
	if bE != 0 {
		goto da
	}
	bF = 1 - (ih + ig)
db:
	rd = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	ik = rd + (h8 ^ id)
	il = (bF ^ ik) & 65535
	bG = ie * il
	if bG != 0 {
		goto dc
	}
	bH = 1 - (il + ie)
dd:
	io = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ip = (bC ^ id) & 65535
	bI = io * ip
	if bI != 0 {
		goto de
	}
	bJ = 1 - (io + ip)
df:
	is = rc + (L ^ h0)
	it = (bH + (bJ ^ is)) & 65535
	iu = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	bK = it * iu
	if bK != 0 {
		goto dg
	}
	N = 1 - (iu + it)
dh:
	ix = N + bH
	re = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	iy = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	iz = (N ^ bF) & 65535
	iA = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	bL = iz * iA
	if bL != 0 {
		goto di
	}
	bM = 1 - (iA + iz)
dj:
	rf = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	iD = rf + (is ^ ix)
	iE = (bM ^ iD) & 65535
	bN = iy * iE
	if bN != 0 {
		goto dk
	}
	bO = 1 - (iE + iy)
dl:
	iH = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	iI = (bJ ^ ix) & 65535
	bP = iH * iI
	if bP != 0 {
		goto dm
	}
	bQ = 1 - (iH + iI)
dn:
	iL = re + (N ^ ik)
	iM = (bO + (bQ ^ iL)) & 65535
	iN = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	bR = iM * iN
	if bR != 0 {
		goto do
	}
	O = 1 - (iN + iM)
dp:
	iQ = O + bO
	rg = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	iR = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	iS = (O ^ bM) & 65535
	iT = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	bS = iS * iT
	if bS != 0 {
		goto dq
	}
	bT = 1 - (iT + iS)
dr:
	rh = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	iW = rh + (iL ^ iQ)
	iX = (bT ^ iW) & 65535
	bU = iR * iX
	if bU != 0 {
		goto ds
	}
	bV = 1 - (iX + iR)
dt:
	i0 = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	i1 = (bQ ^ iQ) & 65535
	bW = i0 * i1
	if bW != 0 {
		goto du
	}
	bX = 1 - (i0 + i1)
dv:
	i4 = rg + (O ^ iD)
	i5 = (bV + (bX ^ i4)) & 65535
	i6 = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	bY = i5 * i6
	if bY != 0 {
		goto dw
	}
	P = 1 - (i6 + i5)
dx:
	i9 = P + bV
	ri = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	ja = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	jb = (P ^ bT) & 65535
	jc = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	bZ = jb * jc
	if bZ != 0 {
		goto dy
	}
	b0 = 1 - (jc + jb)
dz:
	rj = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	jf = rj + (i4 ^ i9)
	jg = (b0 ^ jf) & 65535
	b1 = ja * jg
	if b1 != 0 {
		goto dA
	}
	b2 = 1 - (jg + ja)
dB:
	jj = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	jk = (bX ^ i9) & 65535
	b3 = jj * jk
	if b3 != 0 {
		goto dC
	}
	b4 = 1 - (jj + jk)
dD:
	jn = ri + (P ^ iW)
	jo = (b2 + (b4 ^ jn)) & 65535
	jp = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	b5 = jo * jp
	if b5 != 0 {
		goto dE
	}
	Q = 1 - (jp + jo)
dF:
	js = Q + b2
	rk = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	jt = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	ju = (Q ^ b0) & 65535
	jv = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	b6 = ju * jv
	if b6 != 0 {
		goto dG
	}
	b7 = 1 - (jv + ju)
dH:
	rl = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	jy = rl + (jn ^ js)
	jz = (b7 ^ jy) & 65535
	b8 = jt * jz
	if b8 != 0 {
		goto dI
	}
	b9 = 1 - (jz + jt)
dJ:
	jC = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	jD = (b4 ^ js) & 65535
	ca = jC * jD
	if ca != 0 {
		goto dK
	}
	cb = 1 - (jC + jD)
dL:
	jG = rk + (Q ^ jf)
	jH = (b9 + (cb ^ jG)) & 65535
	jI = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	cc = jH * jI
	if cc != 0 {
		goto dM
	}
	R = 1 - (jI + jH)
dN:
	jL = R + b9
	rm = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	jM = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	jN = (R ^ b7) & 65535
	jO = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	cd = jN * jO
	if cd != 0 {
		goto dO
	}
	ce = 1 - (jO + jN)
dP:
	rn = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	jR = rn + (jG ^ jL)
	jS = (ce ^ jR) & 65535
	cf = jM * jS
	if cf != 0 {
		goto dQ
	}
	cg = 1 - (jS + jM)
dR:
	jV = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	jW = (cb ^ jL) & 65535
	ch = jV * jW
	if ch != 0 {
		goto dS
	}
	ci = 1 - (jV + jW)
dT:
	jZ = rm + (R ^ jy)
	j0 = (cg + (ci ^ jZ)) & 65535
	j1 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	cj = j0 * j1
	if cj != 0 {
		goto dU
	}
	S = 1 - (j1 + j0)
dV:
	j4 = S + cg
	ro = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	j5 = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	j6 = (S ^ ce) & 65535
	j7 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	ck = j6 * j7
	if ck != 0 {
		goto dW
	}
	cl = 1 - (j7 + j6)
dX:
	rp = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	ka = rp + (jZ ^ j4)
	kb = (cl ^ ka) & 65535
	cm = j5 * kb
	if cm != 0 {
		goto dY
	}
	cn = 1 - (kb + j5)
dZ:
	ke = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	kf = (ci ^ j4) & 65535
	co = ke * kf
	if co != 0 {
		goto d0
	}
	cp = 1 - (ke + kf)
d1:
	ki = ro + (S ^ jR)
	kj = (cn + (cp ^ ki)) & 65535
	kk = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	cq = kj * kk
	if cq != 0 {
		goto d2
	}
	T = 1 - (kk + kj)
d3:
	kn = T + cn
	ko = (T ^ cl) & 65535
	kp = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	cr = ko * kp
	if cr != 0 {
		goto d4
	}
	ks = 1 - (kp + ko)
d5:
	rq = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	rr = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	kt = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	ku = (cp ^ kn) & 65535
	cs = kt * ku
	if cs != 0 {
		goto d6
	}
	kx = 1 - (ku + kt)
d7:
	ky = 65535
	kz = 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = kx&ky | (rq+(T^ka))<<(uint(kz)%32)
	*(*int32)(unsafe.Add(a, uint32(K))) = (rr+(kn^ki))&ky | ks<<(uint(kz)%32)
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = 16711935
	V = 8
	W = 24
	*(*int32)(unsafe.Add(a, uint32(bw))) = base.I32_rotr(g&U, V) | base.I32_rotr(g, W)&U
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = base.I32_rotr(h&U, V) | base.I32_rotr(h, W)&U
	kA = 16
	kB = int32(uint32(h) >> (uint(V) % 32))
	kC = int32(uint32(g) >> (uint(kA) % 32))
	kD = int32(uint32(h) >> (uint(W) % 32))
	kE = g
	kF = h
	kG = int32(uint32(g) >> (uint(V) % 32))
	kH = int32(uint32(g) >> (uint(W) % 32))
	kI = int32(uint32(h) >> (uint(kA) % 32))
d8:
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(kB)
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(kI)
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(kD)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(kE)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(kG)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(kC)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(kH)
	qJ = kF
	goto bP
bQ:
	bv = l0
	bw = l1
	f = s
	c = r
	hq = t
	J = l2
	goto cY
bS:
	eK = 16
	eL = az&65535 - int32(uint32(az)>>(uint(eK)%32))
	aA = eL - int32(uint32(eL)>>(uint(eK)%32))
	goto bT
bU:
	eO = 16
	eP = aB&65535 - int32(uint32(aB)>>(uint(eO)%32))
	aC = eP - int32(uint32(eP)>>(uint(eO)%32))
	goto bV
bW:
	eS = 16
	eT = aD&65535 - int32(uint32(aD)>>(uint(eS)%32))
	aE = eT - int32(uint32(eT)>>(uint(eS)%32))
	goto bX
bY:
	eX = 16
	eY = aF&65535 - int32(uint32(aF)>>(uint(eX)%32))
	y = eY - int32(uint32(eY)>>(uint(eX)%32))
	goto bZ
b0:
	e3 = 16
	e4 = aG&65535 - int32(uint32(aG)>>(uint(e3)%32))
	aH = e4 - int32(uint32(e4)>>(uint(e3)%32))
	goto b1
b2:
	e7 = 16
	e8 = aI&65535 - int32(uint32(aI)>>(uint(e7)%32))
	aJ = e8 - int32(uint32(e8)>>(uint(e7)%32))
	goto b3
b4:
	fb = 16
	fc = aK&65535 - int32(uint32(aK)>>(uint(fb)%32))
	aL = fc - int32(uint32(fc)>>(uint(fb)%32))
	goto b5
b6:
	fg = 16
	fh = aM&65535 - int32(uint32(aM)>>(uint(fg)%32))
	z = fh - int32(uint32(fh)>>(uint(fg)%32))
	goto b7
b8:
	fm = 16
	fn = aN&65535 - int32(uint32(aN)>>(uint(fm)%32))
	aO = fn - int32(uint32(fn)>>(uint(fm)%32))
	goto b9
ca:
	fq = 16
	fr = aP&65535 - int32(uint32(aP)>>(uint(fq)%32))
	aQ = fr - int32(uint32(fr)>>(uint(fq)%32))
	goto cb
cc:
	fu = 16
	fv = aR&65535 - int32(uint32(aR)>>(uint(fu)%32))
	aS = fv - int32(uint32(fv)>>(uint(fu)%32))
	goto cd
ce:
	fz = 16
	fA = aT&65535 - int32(uint32(aT)>>(uint(fz)%32))
	A = fA - int32(uint32(fA)>>(uint(fz)%32))
	goto cf
cg:
	fF = 16
	fG = aU&65535 - int32(uint32(aU)>>(uint(fF)%32))
	aV = fG - int32(uint32(fG)>>(uint(fF)%32))
	goto ch
ci:
	fJ = 16
	fK = aW&65535 - int32(uint32(aW)>>(uint(fJ)%32))
	aX = fK - int32(uint32(fK)>>(uint(fJ)%32))
	goto cj
ck:
	fN = 16
	fO = aY&65535 - int32(uint32(aY)>>(uint(fN)%32))
	aZ = fO - int32(uint32(fO)>>(uint(fN)%32))
	goto cl
cm:
	fS = 16
	fT = a0&65535 - int32(uint32(a0)>>(uint(fS)%32))
	B = fT - int32(uint32(fT)>>(uint(fS)%32))
	goto cn
co:
	fY = 16
	fZ = a1&65535 - int32(uint32(a1)>>(uint(fY)%32))
	a2 = fZ - int32(uint32(fZ)>>(uint(fY)%32))
	goto cp
cq:
	f2 = 16
	f3 = a3&65535 - int32(uint32(a3)>>(uint(f2)%32))
	a4 = f3 - int32(uint32(f3)>>(uint(f2)%32))
	goto cr
cs:
	f6 = 16
	f7 = a5&65535 - int32(uint32(a5)>>(uint(f6)%32))
	a6 = f7 - int32(uint32(f7)>>(uint(f6)%32))
	goto ct
cu:
	gb = 16
	gc = a7&65535 - int32(uint32(a7)>>(uint(gb)%32))
	C = gc - int32(uint32(gc)>>(uint(gb)%32))
	goto cv
cw:
	gh = 16
	gi = a8&65535 - int32(uint32(a8)>>(uint(gh)%32))
	a9 = gi - int32(uint32(gi)>>(uint(gh)%32))
	goto cx
cy:
	gl = 16
	gm = ba&65535 - int32(uint32(ba)>>(uint(gl)%32))
	bb = gm - int32(uint32(gm)>>(uint(gl)%32))
	goto cz
cA:
	gq = 16
	gr = bc&65535 - int32(uint32(bc)>>(uint(gq)%32))
	bd = gr - int32(uint32(gr)>>(uint(gq)%32))
	goto cB
cC:
	gv = 16
	gw = be&65535 - int32(uint32(be)>>(uint(gv)%32))
	D = gw - int32(uint32(gw)>>(uint(gv)%32))
	goto cD
cE:
	gB = 16
	gC = bf&65535 - int32(uint32(bf)>>(uint(gB)%32))
	bg = gC - int32(uint32(gC)>>(uint(gB)%32))
	goto cF
cG:
	gF = 16
	gG = bh&65535 - int32(uint32(bh)>>(uint(gF)%32))
	bi = gG - int32(uint32(gG)>>(uint(gF)%32))
	goto cH
cI:
	gJ = 16
	gK = bj&65535 - int32(uint32(bj)>>(uint(gJ)%32))
	bk = gK - int32(uint32(gK)>>(uint(gJ)%32))
	goto cJ
cK:
	gO = 16
	gP = bl&65535 - int32(uint32(bl)>>(uint(gO)%32))
	E = gP - int32(uint32(gP)>>(uint(gO)%32))
	goto cL
cM:
	gU = 16
	gV = bm&65535 - int32(uint32(bm)>>(uint(gU)%32))
	bn = gV - int32(uint32(gV)>>(uint(gU)%32))
	goto cN
cO:
	gY = 16
	gZ = bo&65535 - int32(uint32(bo)>>(uint(gY)%32))
	bp = gZ - int32(uint32(gZ)>>(uint(gY)%32))
	goto cP
cQ:
	g2 = 16
	g3 = bq&65535 - int32(uint32(bq)>>(uint(g2)%32))
	br = g3 - int32(uint32(g3)>>(uint(g2)%32))
	goto cR
cS:
	g7 = 16
	g8 = bs&65535 - int32(uint32(bs)>>(uint(g7)%32))
	F = g8 - int32(uint32(g8)>>(uint(g7)%32))
	goto cT
cU:
	hc = 16
	hd = bt&65535 - int32(uint32(bt)>>(uint(hc)%32))
	he = hd - int32(uint32(hd)>>(uint(hc)%32))
	goto cV
cW:
	hh = 16
	hi = bu&65535 - int32(uint32(bu)>>(uint(hh)%32))
	hj = hi - int32(uint32(hi)>>(uint(hh)%32))
	goto cX
cZ:
	hr = 8
	hs = 24
	ht = 16
	kB = int32(uint32(c) >> (uint(hr) % 32))
	kC = int32(uint32(f) >> (uint(ht) % 32))
	kD = int32(uint32(c) >> (uint(hs) % 32))
	kE = f
	kF = c
	kG = int32(uint32(f) >> (uint(hr) % 32))
	kH = int32(uint32(f) >> (uint(hs) % 32))
	kI = int32(uint32(c) >> (uint(ht) % 32))
	goto d8
h:
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(hO-1))))
	hQ = q9<<24 | hN ^ f
	hR = hP
	goto c1
i:
	hM = hK - 1
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(hM))))
	hN = q8<<16 | hJ
	hO = hM
	hP = hL
	goto h
j:
	hI = hG - 1
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	hJ = q7<<8 | hF
	hK = hI
	hL = hH
	goto i
k:
	hE = hC - 1
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	hF = q6
	hG = hE
	hH = hD
	goto j
l:
	hB = hA - 1
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	hC = hB
	hD = q5<<24 | hz ^ c
	goto k
m:
	hy = hx + hu - 1
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	hz = q4<<16 | hw
	hA = hy
	goto l
c0:
	hv = 7
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(hu+hv))))
	hw = q3 << 8
	hx = hv
	goto m
c2:
	hY = 16
	hZ = bx&65535 - int32(uint32(bx)>>(uint(hY)%32))
	by = hZ - int32(uint32(hZ)>>(uint(hY)%32))
	goto c3
c4:
	h2 = 16
	h3 = bz&65535 - int32(uint32(bz)>>(uint(h2)%32))
	bA = h3 - int32(uint32(h3)>>(uint(h2)%32))
	goto c5
c6:
	h6 = 16
	h7 = bB&65535 - int32(uint32(bB)>>(uint(h6)%32))
	bC = h7 - int32(uint32(h7)>>(uint(h6)%32))
	goto c7
c8:
	ib = 16
	ic = bD&65535 - int32(uint32(bD)>>(uint(ib)%32))
	L = ic - int32(uint32(ic)>>(uint(ib)%32))
	goto c9
da:
	ii = 16
	ij = bE&65535 - int32(uint32(bE)>>(uint(ii)%32))
	bF = ij - int32(uint32(ij)>>(uint(ii)%32))
	goto db
dc:
	im = 16
	in = bG&65535 - int32(uint32(bG)>>(uint(im)%32))
	bH = in - int32(uint32(in)>>(uint(im)%32))
	goto dd
de:
	iq = 16
	ir = bI&65535 - int32(uint32(bI)>>(uint(iq)%32))
	bJ = ir - int32(uint32(ir)>>(uint(iq)%32))
	goto df
dg:
	iv = 16
	iw = bK&65535 - int32(uint32(bK)>>(uint(iv)%32))
	N = iw - int32(uint32(iw)>>(uint(iv)%32))
	goto dh
di:
	iB = 16
	iC = bL&65535 - int32(uint32(bL)>>(uint(iB)%32))
	bM = iC - int32(uint32(iC)>>(uint(iB)%32))
	goto dj
dk:
	iF = 16
	iG = bN&65535 - int32(uint32(bN)>>(uint(iF)%32))
	bO = iG - int32(uint32(iG)>>(uint(iF)%32))
	goto dl
dm:
	iJ = 16
	iK = bP&65535 - int32(uint32(bP)>>(uint(iJ)%32))
	bQ = iK - int32(uint32(iK)>>(uint(iJ)%32))
	goto dn
do:
	iO = 16
	iP = bR&65535 - int32(uint32(bR)>>(uint(iO)%32))
	O = iP - int32(uint32(iP)>>(uint(iO)%32))
	goto dp
dq:
	iU = 16
	iV = bS&65535 - int32(uint32(bS)>>(uint(iU)%32))
	bT = iV - int32(uint32(iV)>>(uint(iU)%32))
	goto dr
ds:
	iY = 16
	iZ = bU&65535 - int32(uint32(bU)>>(uint(iY)%32))
	bV = iZ - int32(uint32(iZ)>>(uint(iY)%32))
	goto dt
du:
	i2 = 16
	i3 = bW&65535 - int32(uint32(bW)>>(uint(i2)%32))
	bX = i3 - int32(uint32(i3)>>(uint(i2)%32))
	goto dv
dw:
	i7 = 16
	i8 = bY&65535 - int32(uint32(bY)>>(uint(i7)%32))
	P = i8 - int32(uint32(i8)>>(uint(i7)%32))
	goto dx
dy:
	jd = 16
	je = bZ&65535 - int32(uint32(bZ)>>(uint(jd)%32))
	b0 = je - int32(uint32(je)>>(uint(jd)%32))
	goto dz
dA:
	jh = 16
	ji = b1&65535 - int32(uint32(b1)>>(uint(jh)%32))
	b2 = ji - int32(uint32(ji)>>(uint(jh)%32))
	goto dB
dC:
	jl = 16
	jm = b3&65535 - int32(uint32(b3)>>(uint(jl)%32))
	b4 = jm - int32(uint32(jm)>>(uint(jl)%32))
	goto dD
dE:
	jq = 16
	jr = b5&65535 - int32(uint32(b5)>>(uint(jq)%32))
	Q = jr - int32(uint32(jr)>>(uint(jq)%32))
	goto dF
dG:
	jw = 16
	jx = b6&65535 - int32(uint32(b6)>>(uint(jw)%32))
	b7 = jx - int32(uint32(jx)>>(uint(jw)%32))
	goto dH
dI:
	jA = 16
	jB = b8&65535 - int32(uint32(b8)>>(uint(jA)%32))
	b9 = jB - int32(uint32(jB)>>(uint(jA)%32))
	goto dJ
dK:
	jE = 16
	jF = ca&65535 - int32(uint32(ca)>>(uint(jE)%32))
	cb = jF - int32(uint32(jF)>>(uint(jE)%32))
	goto dL
dM:
	jJ = 16
	jK = cc&65535 - int32(uint32(cc)>>(uint(jJ)%32))
	R = jK - int32(uint32(jK)>>(uint(jJ)%32))
	goto dN
dO:
	jP = 16
	jQ = cd&65535 - int32(uint32(cd)>>(uint(jP)%32))
	ce = jQ - int32(uint32(jQ)>>(uint(jP)%32))
	goto dP
dQ:
	jT = 16
	jU = cf&65535 - int32(uint32(cf)>>(uint(jT)%32))
	cg = jU - int32(uint32(jU)>>(uint(jT)%32))
	goto dR
dS:
	jX = 16
	jY = ch&65535 - int32(uint32(ch)>>(uint(jX)%32))
	ci = jY - int32(uint32(jY)>>(uint(jX)%32))
	goto dT
dU:
	j2 = 16
	j3 = cj&65535 - int32(uint32(cj)>>(uint(j2)%32))
	S = j3 - int32(uint32(j3)>>(uint(j2)%32))
	goto dV
dW:
	j8 = 16
	j9 = ck&65535 - int32(uint32(ck)>>(uint(j8)%32))
	cl = j9 - int32(uint32(j9)>>(uint(j8)%32))
	goto dX
dY:
	kc = 16
	kd = cm&65535 - int32(uint32(cm)>>(uint(kc)%32))
	cn = kd - int32(uint32(kd)>>(uint(kc)%32))
	goto dZ
d0:
	kg = 16
	kh = co&65535 - int32(uint32(co)>>(uint(kg)%32))
	cp = kh - int32(uint32(kh)>>(uint(kg)%32))
	goto d1
d2:
	kl = 16
	km = cq&65535 - int32(uint32(cq)>>(uint(kl)%32))
	T = km - int32(uint32(km)>>(uint(kl)%32))
	goto d3
d4:
	kq = 16
	kr = cr&65535 - int32(uint32(cr)>>(uint(kq)%32))
	ks = kr - int32(uint32(kr)>>(uint(kq)%32))
	goto d5
d6:
	kv = 16
	kw = cs&65535 - int32(uint32(cs)>>(uint(kv)%32))
	kx = kw - int32(uint32(kw)>>(uint(kv)%32))
	goto d7
o:
	ds = l0
	dt = l1
	du = s
	ak = l2
	nI = t
	dv = r
	goto aG
q:
	kV = 16
	kW = cw&65535 - int32(uint32(cw)>>(uint(kV)%32))
	cx = kW - int32(uint32(kW)>>(uint(kV)%32))
	goto r
s:
	kZ = 16
	k0 = cy&65535 - int32(uint32(cy)>>(uint(kZ)%32))
	cz = k0 - int32(uint32(k0)>>(uint(kZ)%32))
	goto t
u:
	k3 = 16
	k4 = cA&65535 - int32(uint32(cA)>>(uint(k3)%32))
	cB = k4 - int32(uint32(k4)>>(uint(k3)%32))
	goto v
w:
	k8 = 16
	k9 = cC&65535 - int32(uint32(cC)>>(uint(k8)%32))
	aa = k9 - int32(uint32(k9)>>(uint(k8)%32))
	goto x
y:
	le = 16
	lf = cD&65535 - int32(uint32(cD)>>(uint(le)%32))
	cE = lf - int32(uint32(lf)>>(uint(le)%32))
	goto z
A:
	li = 16
	lj = cF&65535 - int32(uint32(cF)>>(uint(li)%32))
	cG = lj - int32(uint32(lj)>>(uint(li)%32))
	goto B
C:
	lm = 16
	ln = cH&65535 - int32(uint32(cH)>>(uint(lm)%32))
	cI = ln - int32(uint32(ln)>>(uint(lm)%32))
	goto D
E:
	lr = 16
	ls = cJ&65535 - int32(uint32(cJ)>>(uint(lr)%32))
	ab = ls - int32(uint32(ls)>>(uint(lr)%32))
	goto F
G:
	lx = 16
	ly = cK&65535 - int32(uint32(cK)>>(uint(lx)%32))
	cL = ly - int32(uint32(ly)>>(uint(lx)%32))
	goto H
I:
	lB = 16
	lC = cM&65535 - int32(uint32(cM)>>(uint(lB)%32))
	cN = lC - int32(uint32(lC)>>(uint(lB)%32))
	goto J
K:
	lF = 16
	lG = cO&65535 - int32(uint32(cO)>>(uint(lF)%32))
	cP = lG - int32(uint32(lG)>>(uint(lF)%32))
	goto L
M:
	lK = 16
	lL = cQ&65535 - int32(uint32(cQ)>>(uint(lK)%32))
	ac = lL - int32(uint32(lL)>>(uint(lK)%32))
	goto N
O:
	lQ = 16
	lR = cR&65535 - int32(uint32(cR)>>(uint(lQ)%32))
	cS = lR - int32(uint32(lR)>>(uint(lQ)%32))
	goto P
Q:
	lU = 16
	lV = cT&65535 - int32(uint32(cT)>>(uint(lU)%32))
	cU = lV - int32(uint32(lV)>>(uint(lU)%32))
	goto R
S:
	lY = 16
	lZ = cV&65535 - int32(uint32(cV)>>(uint(lY)%32))
	cW = lZ - int32(uint32(lZ)>>(uint(lY)%32))
	goto T
U:
	l9 = 16
	ma = cX&65535 - int32(uint32(cX)>>(uint(l9)%32))
	ad = ma - int32(uint32(ma)>>(uint(l9)%32))
	goto V
W:
	mf = 16
	mg = cY&65535 - int32(uint32(cY)>>(uint(mf)%32))
	cZ = mg - int32(uint32(mg)>>(uint(mf)%32))
	goto X
Y:
	mj = 16
	mk = c0&65535 - int32(uint32(c0)>>(uint(mj)%32))
	c1 = mk - int32(uint32(mk)>>(uint(mj)%32))
	goto Z
aa:
	mn = 16
	mo = c2&65535 - int32(uint32(c2)>>(uint(mn)%32))
	c3 = mo - int32(uint32(mo)>>(uint(mn)%32))
	goto ab
ac:
	ms = 16
	mt = c4&65535 - int32(uint32(c4)>>(uint(ms)%32))
	ae = mt - int32(uint32(mt)>>(uint(ms)%32))
	goto ad
ae:
	my = 16
	mz = c5&65535 - int32(uint32(c5)>>(uint(my)%32))
	c6 = mz - int32(uint32(mz)>>(uint(my)%32))
	goto af
ag:
	mC = 16
	mD = c7&65535 - int32(uint32(c7)>>(uint(mC)%32))
	c8 = mD - int32(uint32(mD)>>(uint(mC)%32))
	goto ah
ai:
	mG = 16
	mH = c9&65535 - int32(uint32(c9)>>(uint(mG)%32))
	da = mH - int32(uint32(mH)>>(uint(mG)%32))
	goto aj
ak:
	mL = 16
	mM = db&65535 - int32(uint32(db)>>(uint(mL)%32))
	af = mM - int32(uint32(mM)>>(uint(mL)%32))
	goto al
am:
	mR = 16
	mS = dc&65535 - int32(uint32(dc)>>(uint(mR)%32))
	dd = mS - int32(uint32(mS)>>(uint(mR)%32))
	goto an
ao:
	mV = 16
	mW = de&65535 - int32(uint32(de)>>(uint(mV)%32))
	df = mW - int32(uint32(mW)>>(uint(mV)%32))
	goto ap
aq:
	mZ = 16
	m0 = dg&65535 - int32(uint32(dg)>>(uint(mZ)%32))
	dh = m0 - int32(uint32(m0)>>(uint(mZ)%32))
	goto ar
as:
	m4 = 16
	m5 = di&65535 - int32(uint32(di)>>(uint(m4)%32))
	ag = m5 - int32(uint32(m5)>>(uint(m4)%32))
	goto at
au:
	na = 16
	nb = dj&65535 - int32(uint32(dj)>>(uint(na)%32))
	dk = nb - int32(uint32(nb)>>(uint(na)%32))
	goto av
aw:
	ne = 16
	nf = dl&65535 - int32(uint32(dl)>>(uint(ne)%32))
	dm = nf - int32(uint32(nf)>>(uint(ne)%32))
	goto ax
ay:
	ni = 16
	nj = dn&65535 - int32(uint32(dn)>>(uint(ni)%32))
	do = nj - int32(uint32(nj)>>(uint(ni)%32))
	goto az
aA:
	nn = 16
	no = dp&65535 - int32(uint32(dp)>>(uint(nn)%32))
	ah = no - int32(uint32(no)>>(uint(nn)%32))
	goto aB
aC:
	ns = 16
	nt = dq&65535 - int32(uint32(dq)>>(uint(ns)%32))
	nu = nt - int32(uint32(nt)>>(uint(ns)%32))
	goto aD
aE:
	nx = 16
	ny = dr&65535 - int32(uint32(dr)>>(uint(nx)%32))
	nz = ny - int32(uint32(ny)>>(uint(nx)%32))
	goto aF
aH:
	i = du
	j = dv
	goto g
aI:
	nS = 16
	nT = dy&65535 - int32(uint32(dy)>>(uint(nS)%32))
	dz = nT - int32(uint32(nT)>>(uint(nS)%32))
	goto aJ
aK:
	nW = 16
	nX = dA&65535 - int32(uint32(dA)>>(uint(nW)%32))
	dB = nX - int32(uint32(nX)>>(uint(nW)%32))
	goto aL
aM:
	n0 = 16
	n1 = dC&65535 - int32(uint32(dC)>>(uint(n0)%32))
	dD = n1 - int32(uint32(n1)>>(uint(n0)%32))
	goto aN
aO:
	n5 = 16
	n6 = dE&65535 - int32(uint32(dE)>>(uint(n5)%32))
	ao = n6 - int32(uint32(n6)>>(uint(n5)%32))
	goto aP
aQ:
	ob = 16
	oc = dF&65535 - int32(uint32(dF)>>(uint(ob)%32))
	dG = oc - int32(uint32(oc)>>(uint(ob)%32))
	goto aR
aS:
	of = 16
	og = dH&65535 - int32(uint32(dH)>>(uint(of)%32))
	dI = og - int32(uint32(og)>>(uint(of)%32))
	goto aT
aU:
	oj = 16
	ok = dJ&65535 - int32(uint32(dJ)>>(uint(oj)%32))
	dK = ok - int32(uint32(ok)>>(uint(oj)%32))
	goto aV
aW:
	oo = 16
	op = dL&65535 - int32(uint32(dL)>>(uint(oo)%32))
	ap = op - int32(uint32(op)>>(uint(oo)%32))
	goto aX
aY:
	ou = 16
	ov = dM&65535 - int32(uint32(dM)>>(uint(ou)%32))
	dN = ov - int32(uint32(ov)>>(uint(ou)%32))
	goto aZ
a0:
	oy = 16
	oz = dO&65535 - int32(uint32(dO)>>(uint(oy)%32))
	dP = oz - int32(uint32(oz)>>(uint(oy)%32))
	goto a1
a2:
	oC = 16
	oD = dQ&65535 - int32(uint32(dQ)>>(uint(oC)%32))
	dR = oD - int32(uint32(oD)>>(uint(oC)%32))
	goto a3
a4:
	oH = 16
	oI = dS&65535 - int32(uint32(dS)>>(uint(oH)%32))
	aq = oI - int32(uint32(oI)>>(uint(oH)%32))
	goto a5
a6:
	oN = 16
	oO = dT&65535 - int32(uint32(dT)>>(uint(oN)%32))
	dU = oO - int32(uint32(oO)>>(uint(oN)%32))
	goto a7
a8:
	oR = 16
	oS = dV&65535 - int32(uint32(dV)>>(uint(oR)%32))
	dW = oS - int32(uint32(oS)>>(uint(oR)%32))
	goto a9
ba:
	oV = 16
	oW = dX&65535 - int32(uint32(dX)>>(uint(oV)%32))
	dY = oW - int32(uint32(oW)>>(uint(oV)%32))
	goto bb
bc:
	o0 = 16
	o1 = dZ&65535 - int32(uint32(dZ)>>(uint(o0)%32))
	ar = o1 - int32(uint32(o1)>>(uint(o0)%32))
	goto bd
be:
	o6 = 16
	o7 = d0&65535 - int32(uint32(d0)>>(uint(o6)%32))
	d1 = o7 - int32(uint32(o7)>>(uint(o6)%32))
	goto bf
bg:
	pa = 16
	pb = d2&65535 - int32(uint32(d2)>>(uint(pa)%32))
	d3 = pb - int32(uint32(pb)>>(uint(pa)%32))
	goto bh
bi:
	pe = 16
	pf = d4&65535 - int32(uint32(d4)>>(uint(pe)%32))
	d5 = pf - int32(uint32(pf)>>(uint(pe)%32))
	goto bj
bk:
	pj = 16
	pk = d6&65535 - int32(uint32(d6)>>(uint(pj)%32))
	as = pk - int32(uint32(pk)>>(uint(pj)%32))
	goto bl
bm:
	pp = 16
	pq = d7&65535 - int32(uint32(d7)>>(uint(pp)%32))
	d8 = pq - int32(uint32(pq)>>(uint(pp)%32))
	goto bn
bo:
	pt = 16
	pu = d9&65535 - int32(uint32(d9)>>(uint(pt)%32))
	ea = pu - int32(uint32(pu)>>(uint(pt)%32))
	goto bp
bq:
	px = 16
	py = eb&65535 - int32(uint32(eb)>>(uint(px)%32))
	ec = py - int32(uint32(py)>>(uint(px)%32))
	goto br
bs:
	pC = 16
	pD = ed&65535 - int32(uint32(ed)>>(uint(pC)%32))
	at = pD - int32(uint32(pD)>>(uint(pC)%32))
	goto bt
bu:
	pI = 16
	pJ = ee&65535 - int32(uint32(ee)>>(uint(pI)%32))
	ef = pJ - int32(uint32(pJ)>>(uint(pI)%32))
	goto bv
bw:
	pM = 16
	pN = eg&65535 - int32(uint32(eg)>>(uint(pM)%32))
	eh = pN - int32(uint32(pN)>>(uint(pM)%32))
	goto bx
by:
	pQ = 16
	pR = ei&65535 - int32(uint32(ei)>>(uint(pQ)%32))
	ej = pR - int32(uint32(pR)>>(uint(pQ)%32))
	goto bz
bA:
	pV = 16
	pW = ek&65535 - int32(uint32(ek)>>(uint(pV)%32))
	au = pW - int32(uint32(pW)>>(uint(pV)%32))
	goto bB
bC:
	p1 = 16
	p2 = el&65535 - int32(uint32(el)>>(uint(p1)%32))
	em = p2 - int32(uint32(p2)>>(uint(p1)%32))
	goto bD
bE:
	p5 = 16
	p6 = en&65535 - int32(uint32(en)>>(uint(p5)%32))
	eo = p6 - int32(uint32(p6)>>(uint(p5)%32))
	goto bF
bG:
	p9 = 16
	qa = ep&65535 - int32(uint32(ep)>>(uint(p9)%32))
	eq = qa - int32(uint32(qa)>>(uint(p9)%32))
	goto bH
bI:
	qe = 16
	qf = er&65535 - int32(uint32(er)>>(uint(qe)%32))
	av = qf - int32(uint32(qf)>>(uint(qe)%32))
	goto bJ
bK:
	qj = 16
	qk = es&65535 - int32(uint32(es)>>(uint(qj)%32))
	ql = qk - int32(uint32(qk)>>(uint(qj)%32))
	goto bL
bM:
	qo = 16
	qp = et&65535 - int32(uint32(et)>>(uint(qo)%32))
	qq = qp - int32(uint32(qp)>>(uint(qo)%32))
	goto bN
a:
	sh = int32(uint32(aw) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(qF-1))) = uint8(sh)
	i = dx
	j = dw
	goto g
b:
	qE = qD - 1
	sg = int32(uint32(aw) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(qE))) = uint8(sg)
	qF = qE
	goto a
c:
	qC = qB - 1
	sf = int32(uint32(aw) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(qC))) = uint8(sf)
	qD = qC
	goto b
d:
	qA = qz - 1
	*(*uint8)(unsafe.Add(a, uint32(qA))) = uint8(aw)
	qB = qA
	goto c
e:
	qy = qx - 1
	se = int32(uint32(eu) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(qy))) = uint8(se)
	qz = qy
	goto d
f:
	qw = qt + qv - 1
	sd = int32(uint32(eu) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(qw))) = uint8(sd)
	qx = qw
	goto e
bO:
	qu = 7
	sc = int32(uint32(eu) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(qt+qu))) = uint8(sc)
	qv = qu
	goto f
}
func Fn11400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	n := m.StepsLeft
	a := m.M
	var b, ac, ad, ae, d, e, af, f, ag, o, c, ah, p, ai, aj, ak int32
	var bo, bp, bq, q, al, r, am, an, ao, br, bs, bt, s, ap, t, aq int32
	var ar, as, bu, bv, bw, u, at, v, au, av, aw, bx, by, bz, w, ax int32
	var x, ay, az, aA, bA, bB, bC, y, aB, z, aC, aD, aE, bD, bE, bF int32
	var A, aF, B, aG, aH, aI, bG, bH, bI, C, D, aJ, E, F, aK, aL int32
	var bJ, bK, bL, aM, aN, aO, h, i, G, g, l, aP, aQ, H, aR, I int32
	var J, aS, aT, bM, bN, bO, aU, aV, K, aW, L, N, aX, aY, bP, bQ int32
	var bR, aZ, a0, O, a1, P, Q, a2, a3, bS, bT, bU, a4, a5, R, a6 int32
	var S, T, a7, a8, bV, bW, bX, a9, ba, U, bb, V, W, bc, bd, bY int32
	var bZ, b0, be, bf, X, bg, Y, Z, bh, bi, b1, b2, b3, bj, aa, bk int32
	var ab, bl, bm, bn, b4, b5, b6, j, k int32
	b = l0 + 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ae = int32(uint32(l1) >> 3)
	if ae != 0 {
		d = l2
		e = l3
		af = ac
		f = ad
		ag = ae
		for {
			n--
			if n < 0 {
				n = base.StepsOut(m, n)
			}
			o = 1
			c = 255
			ah = b + (f+o)&c
			p = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
			ai = af + p
			aj = b + ai&c
			ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
			*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ak)
			*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(p)
			bo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			bp = int32(*(*uint8)(unsafe.Add(a, uint32(b+(p+ak)&c))))
			bq = bo ^ bp
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bq)
			q = 2
			al = b + (f+q)&c
			r = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
			am = ai + r
			an = b + am&c
			ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
			*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ao)
			*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(r)
			br = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
			bs = int32(*(*uint8)(unsafe.Add(a, uint32(b+(r+ao)&c))))
			bt = br ^ bs
			*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(bt)
			s = 3
			ap = b + (f+s)&c
			t = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
			aq = t + am
			ar = b + aq&c
			as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
			*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(as)
			*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(t)
			bu = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
			bv = int32(*(*uint8)(unsafe.Add(a, uint32(b+(t+as)&c))))
			bw = bu ^ bv
			*(*uint8)(unsafe.Add(a, uint32(e+q))) = uint8(bw)
			u = 4
			at = b + (f+u)&c
			v = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
			au = v + aq
			av = b + au&c
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
			*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(aw)
			*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(v)
			bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+s))))
			by = int32(*(*uint8)(unsafe.Add(a, uint32(b+(v+aw)&c))))
			bz = bx ^ by
			*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(bz)
			w = 5
			ax = b + (f+w)&c
			x = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
			ay = x + au
			az = b + ay&c
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
			*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(aA)
			*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(x)
			bA = int32(*(*uint8)(unsafe.Add(a, uint32(d+u))))
			bB = int32(*(*uint8)(unsafe.Add(a, uint32(b+(x+aA)&c))))
			bC = bA ^ bB
			*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(bC)
			y = 6
			aB = b + (f+y)&c
			z = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
			aC = z + ay
			aD = b + aC&c
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
			*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aE)
			*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(z)
			bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+w))))
			bE = int32(*(*uint8)(unsafe.Add(a, uint32(b+(z+aE)&c))))
			bF = bD ^ bE
			*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(bF)
			A = 7
			aF = b + (f+A)&c
			B = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
			aG = B + aC
			aH = b + aG&c
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
			*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aI)
			*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(B)
			bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
			bH = int32(*(*uint8)(unsafe.Add(a, uint32(b+(B+aI)&c))))
			bI = bG ^ bH
			*(*uint8)(unsafe.Add(a, uint32(e+y))) = uint8(bI)
			C = 8
			D = f + C
			aJ = b + D&c
			E = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
			F = aG + E
			aK = b + F&c
			aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
			*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aL)
			*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(E)
			bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+A))))
			bK = int32(*(*uint8)(unsafe.Add(a, uint32(b+(E+aL)&c))))
			bL = bJ ^ bK
			*(*uint8)(unsafe.Add(a, uint32(e+A))) = uint8(bL)
			aM = e + C
			aN = d + C
			aO = ag - o
			if aO != 0 {
				d = aN
				e = aM
				af = F
				f = D
				ag = aO
				continue
			}
			break
			break
		}
		h = aN
		i = aM
		G = F
		g = D
	} else {
		h = l2
		i = l3
		G = ac
		g = ad
	}
	l = l1 & 7
	if l == 0 {
		j = G
		k = g
	} else {
		aP = 1
		aQ = g + aP
		H = 255
		aR = b + aQ&H
		I = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
		J = I + G
		aS = b + J&H
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
		*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aT)
		*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(I)
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(b+(I+aT)&H))))
		bO = bM ^ bN
		*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bO)
		if l == aP {
			j = J
			k = aQ
		} else {
			aU = 2
			aV = g + aU
			K = 255
			aW = b + aV&K
			L = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
			N = L + J
			aX = b + N&K
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
			*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(aY)
			*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(L)
			bP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
			bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+(L+aY)&K))))
			bR = bP ^ bQ
			*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bR)
			if l == aU {
				j = N
				k = aV
			} else {
				aZ = 3
				a0 = g + aZ
				O = 255
				a1 = b + a0&O
				P = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
				Q = P + N
				a2 = b + Q&O
				a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
				*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(a3)
				*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(P)
				bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
				bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+(P+a3)&O))))
				bU = bS ^ bT
				*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(bU)
				if l == aZ {
					j = Q
					k = a0
				} else {
					a4 = 4
					a5 = g + a4
					R = 255
					a6 = b + a5&R
					S = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
					T = S + Q
					a7 = b + T&R
					a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
					*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a8)
					*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(S)
					bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
					bW = int32(*(*uint8)(unsafe.Add(a, uint32(b+(S+a8)&R))))
					bX = bV ^ bW
					*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(bX)
					if l == a4 {
						j = T
						k = a5
					} else {
						a9 = 5
						ba = g + a9
						U = 255
						bb = b + ba&U
						V = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
						W = V + T
						bc = b + W&U
						bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
						*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bd)
						*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(V)
						bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
						bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+(V+bd)&U))))
						b0 = bY ^ bZ
						*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(b0)
						be = l - a9
						if be == 0 {
							j = W
							k = ba
						} else {
							bf = g + 6
							X = 255
							bg = b + bf&X
							Y = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
							Z = Y + W
							bh = b + Z&X
							bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
							*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(bi)
							*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(Y)
							b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
							b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(bi+Y)&X))))
							b3 = b1 ^ b2
							*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(b3)
							if be == 1 {
								j = Z
								k = bf
							} else {
								bj = g + 7
								aa = 255
								bk = b + bj&aa
								ab = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
								bl = ab + Z
								bm = b + bl&aa
								bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
								*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bn)
								*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(ab)
								b4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
								b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(ab+bn)&aa))))
								b6 = b4 ^ b5
								*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(b6)
								j = bl
								k = bj
							}
						}
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	m.StepsLeft = n
	return
}
func Fn11695(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ar, as, at, au, v, av, i, w, aw, ax, ay, x, j, az, aA int32
	var y, aB, aC, aD, aE, aF, aG, z, A, B, aH, aI, C, D, E, aJ int32
	var F, G, H, aK, I, J, aL, aM, aN, aO, aP, aQ, aR, aS, K, aT int32
	var aU, aV, L, g, aW, k, aX, aY, aZ, a0, a1, d, a2, a3, a4, a5 int32
	var N, n, O, P, a6, a7, e, Q, R, a8, a9, o, ba, bb, bc, bd int32
	var be, bf, bg, S, bh, l, T, c, bi, U, bj, bk, p, q, f, r int32
	var bl, bm, bn, s, V, t, bo, W, X, bp, Y, bq, br, Z, aa, bs int32
	var ab, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, ac, ad, ae, bQ, af, ag, ah, bR int32
	var bS, bT, ai, aj, ak, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, u, al, b6, am, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, an, ao, ap, cj, ck, cl, cm, aq int32
	_, _, _, _, _, _, _, _, _ = aG, aI, aJ, a1, bq, bP, bQ, bT, ci
	h = 0
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ar == h {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if as != 0 {
		goto c
	}
	at = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(at)
	au = *(*int32)(unsafe.Add(a, _consts[39]))
	if au != -1 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, _consts[40]))
	if x != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	aC = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Fn11750(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	aE = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn11750(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	aG = 13694624
	z = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(z) <= 255 {
		goto o
	}
p:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if aH != 0 {
		goto q
	}
r:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aK != 0 {
		goto s
	}
t:
	aV = m.G0
	L = 16
	g = aV - L
	m.G0 = g
	aW = m.G0
	k = aW - L
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	m.StepsLeft = b - 1
	aX = Fn11751(m, 13692128, 4006)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		l = h
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aZ == 0 {
		l = h
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a0 == 0 {
		l = h
		goto b
	}
	a1 = 13692136
	d = *(*int32)(unsafe.Add(a, _consts[48]))
	a2 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, _consts[48])) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn11744(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	N = a5
v:
	if 0 < N {
		goto d
	}
w:
	m.StepsLeft = b - 1
	Fn6249(m, d)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	l = 1
b:
	m.G0 = k + 16
	if l == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	c = Fn6248(m, T)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	if c == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	U = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if c == 0 {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	p = bk
y:
	if 0 < p {
		goto z
	}
A:
	if c == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = bs
C:
	if ab == 0 {
		goto D
	}
E:
	bu = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, _consts[49])) = bu
	bv = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn11744(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6249(m, T)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6264(m, U, 4007)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
e:
	m.G0 = g + 16
	bz = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn6271(m, bz)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	bB = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	Fn6249(m, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	bD = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn6249(m, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 0
	bF = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	Fn6235(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	bH = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Fn11750(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if bJ != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn11553(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 13397008
	ai = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(ai) <= 255 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[39])) = -1
	m.StepsLeft = b - 1
	Fn6406(m, 6)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6406(m, 2)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6406(m, 1)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6406(m, -1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	Fn6264(m, bY, 3791)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	Fn6264(m, b0, 3534)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn6249(m, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	Fn11750(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = u
	*(*int32)(unsafe.Add(a, _consts[54])) = u
	*(*int32)(unsafe.Add(a, _consts[56])) = u
	al = *(*int32)(unsafe.Add(a, _consts[57]))
	if al != 0 {
		goto J
	}
K:
	am = *(*int32)(unsafe.Add(a, _consts[58]))
	if am != 0 {
		goto L
	}
M:
	cf = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	Fn11750(m, cf)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if ch != 0 {
		goto N
	}
O:
	cj = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	Fn11750(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	cl = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	Fn6235(m, cl)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = aq
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(aq)
c:
	m.StepsLeft = b
	return
k:
	v = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(v) <= 255 {
		goto P
	}
	i = 0
Q:
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(w) <= 255 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn11555(m, 0, i)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11557(m, i)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, i, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto l
P:
	av = *(*int32)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[63])))
	i = av
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(w<<3)+uint32(_consts[63]))) = 0
	goto S
a:
	m.StepsLeft = b
	return
m:
	j = x
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	Fn11740(m, j, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if y != 0 {
		j = y
		goto T
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[43])) = 257
	A = z << 3
	B = 0
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63]))) = B
	*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[64]))) = uint8(B)
	goto p
q:
	aI = 13694584
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(C) <= 255 {
		goto U
	}
V:
	aJ = 13694588
	F = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(F) <= 255 {
		goto W
	}
X:
	goto r
U:
	*(*int32)(unsafe.Add(a, _consts[65])) = 257
	D = C << 3
	E = 0
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63]))) = E
	*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[64]))) = uint8(E)
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[66])) = 257
	G = F << 3
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[63]))) = H
	*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[64]))) = uint8(H)
	goto X
s:
	I = *(*int32)(unsafe.Add(a, _consts[67]))
	if I == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	aM = Fn11751(m, 13692152, 4008)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, _consts[68]))
	if aO == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, _consts[69]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(aQ == 1) != 0 {
		*(*int32)(unsafe.Add(a, _consts[67])) = 0
	}
g:
	aR = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	Fn11750(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	if K != 0 {
		goto Y
	}
Z:
	aU = 0
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(aU)
	goto t
Y:
	m.StepsLeft = b - 1
	Fn8525(m, K)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	goto Z
u:
	N = -1
	goto v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	if d == n {
		e = n
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O == 0 {
		e = n
		goto h
	}
	P = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+P<<2)))
	e = a7
h:
	if e != 0 {
		goto aa
	}
ab:
	if d == 0 {
		goto ac
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bg
ad:
	if 0 < S {
		goto d
	}
	goto w
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R != 0 {
		goto ae
	}
	o = Q
af:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ba - 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn11740(m, bb, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn11740(m, bd, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, e, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto ab
ae:
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	o = a9
	goto af
ac:
	S = -1
	goto ad
x:
	p = -1
	goto y
z:
	q = p + 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = q - 2
	r = 0
	if base.B2i32(c == r)|base.B2i32(f < r) != 0 {
		s = r
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl <= f {
		s = 0
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+f<<2)))
	s = bn
i:
	V = 0
	if base.B2i32(c == V)|base.B2i32(f < V) != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t <= f {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = bo + f<<2
	if t-1 != f {
		goto ah
	}
	Y = f
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
j:
	m.StepsLeft = b - 1
	bq = Fn6261(m, U, s)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Z = 1
	aa = q - Z
	if uint32(Z) < uint32(aa) {
		q = aa
		goto ag
	}
	goto A
ah:
	X = (t + (f ^ -1)) << 2
	if X != 0 {
		goto aj
	}
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = bp - 1
	goto ai
aj:
	base.MemoryCopy(m, W, W+4, X)
	goto ak
B:
	ab = -1
	goto C
D:
	m.StepsLeft = b - 1
	Fn6249(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto E
F:
	m.StepsLeft = b - 1
	Fn11556(m, 13694388)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11541(m, 13694388)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6270(m, 13694388)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn11750(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	bP = 13694500
	ac = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(ac) <= 255 {
		goto al
	}
am:
	bQ = 13694552
	af = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(af) <= 255 {
		goto an
	}
ao:
	bR = 0
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(bR)
	goto G
al:
	*(*int32)(unsafe.Add(a, _consts[72])) = 257
	ad = ac << 3
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[63]))) = ae
	*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[64]))) = uint8(ae)
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[73])) = 257
	ag = af << 3
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[63]))) = ah
	*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[64]))) = uint8(ah)
	goto ao
H:
	*(*int32)(unsafe.Add(a, _consts[39])) = 257
	aj = ai << 3
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[63]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[64]))) = uint8(ak)
	goto I
J:
	m.StepsLeft = b - 1
	Fn6264(m, al, 3977)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(am)+48)) = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	Fn6240(m, b7, 3119)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	Fn6240(m, b9, 3120)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	Fn6240(m, cb, 3121)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	Fn6235(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	goto M
N:
	ci = 13694720
	an = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(an) <= 255 {
		goto ap
	}
aq:
	goto O
ap:
	*(*int32)(unsafe.Add(a, _consts[74])) = 257
	ao = an << 3
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[63]))) = ap
	*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[64]))) = uint8(ap)
	goto aq
}
func Fn11782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, aI, c, U, V, d, aJ, aK, W, aL, X, aM, o, r, aN, aO int32
	var C, Y, aP, Z, aQ, D, E, F, aR, aS, aT, e, aU, aV, aW, aX int32
	var aY, aa, aZ, ab, a0, k, a1, a2, a3, a4, s, a5, G, H, a6, a7 int32
	var a8, t, a9, ac, ad, I, u, j, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, ae, af, bo, ag, bp, ah, bq, f, br, bs int32
	var bt, bu, ai, bv, aj, bw, ak, al, bx, am, v, by, bz, bA, bB, an int32
	var ao, bC, w, ap, bD, aq, bE, bF, ar, bG, J, bH, as, bI, at, K int32
	var bJ, bK, bL, au, bM, bN, bO, bP, bQ, av, bR, aw, bS, l, n, x int32
	var y, z, bT, bU, bV, ax, bW, bX, A, bY, bZ, b0, b1, b2, L, b3 int32
	var b4, N, O, b5, b6, b7, p, b8, b9, ca, cb, cc, cd, P, ce, Q int32
	var R, cf, cg, ch, B, q, ci, cj, ck, cl, cm, cn, co, ay, cp, cq int32
	var cr, S, cs, ct, cu, cv, cw, az, aA, cx, aB, cy, aC, cz, aD, cA int32
	var g, h, i, cB, cC, cD, cE, aE, cF, aF, cG, cH, cI, cJ, cK, cL int32
	var cM, aG, aH int32
	_, _, _, _, _, _, _ = bd, bf, bl, bU, bW, ca, cL
	T = 0
	aI = m.G0
	c = aI - 272
	m.G0 = c
	if l2 == T {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = l1
	if l1 == 1 {
		goto p
	}
	if l1 != 2 {
		goto q
	}
	U = 8542940
	V = c + 60
r:
	*(*int32)(unsafe.Add(b, uint32(V))) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = c + 48
	m.StepsLeft = a - 1
	d = Fn6644(m)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if d == 0 {
		goto s
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	r = Fn8456(m, l2, l4, l5, c+44)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if aO == 0 {
		goto d
	}
	C = 0
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = C
	Y = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if Y == C {
		goto t
	}
	aP = *(*int32)(unsafe.Add(b, uint32(Y)))
	Z = aP
u:
	if Z <= 0 {
		g = C
		h = c
		i = d
		goto b
	}
	aQ = base.B2i32(l1 != 2)
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(o)+4))
	E = *(*int32)(unsafe.Add(b, uint32(c)+44))
	F = 0
	if base.B2i32(D == F)|base.B2i32(E < F) != 0 {
		e = F
		goto f
	}
	aR = *(*int32)(unsafe.Add(b, uint32(D)))
	if aR <= E {
		e = 0
		goto f
	}
	aS = *(*int32)(unsafe.Add(b, uint32(D)+4))
	aT = *(*int32)(unsafe.Add(b, uint32(aS+E<<2)))
	e = aT
f:
	aU = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	aV = Fn18585(m, aU)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aW = Fn6646(m, d, aV+17)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto w
	}
	k = 0
	if l1 != 2 {
		I = k
		u = k
		goto g
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if a1 == 0 {
		I = k
		u = k
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = r
	a2 = *(*int32)(unsafe.Add(b, uint32(o)+8))
	a3 = *(*int32)(unsafe.Add(b, uint32(a2)))
	if base.B2i32(a3 == 1) == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	s = Fn6258(m, a4, c+28)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if 0 <= s {
		goto x
	}
	ac = k
	ad = k
y:
	I = ac
	u = ad
g:
	j = I
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = *(*int32)(unsafe.Add(b, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(b, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c+16))) = j
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 47
	*(*int32)(unsafe.Add(b, uint32(c))) = bc
	m.StepsLeft = a - 1
	bd = Fn6348(m, bb, ba, 8756841, c)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bf = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if base.B2i32(l1 != 1) == 0 {
		goto A
	}
	if l1 != 2 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(b, uint32(e)+4))
	ae = 0
	af = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if af == ae {
		goto C
	}
	m.StepsLeft = a - 1
	f = Fn6314(m, 13225104)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if f != 0 {
		goto D
	}
E:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, ai, 8676689)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 524320, aj, aj)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	l = ai
	n = f
c:
	x = l
	y = 0
	z = n
e:
	m.StepsLeft = a - 1
	Fn7607(m, y)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bU = Fn6315(m, z)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ax = x
F:
	m.StepsLeft = a - 1
	bW = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if ax != 0 {
		j = j + 1
		goto z
	}
G:
	if j <= 0 {
		goto h
	}
	A = 0
	bY = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	bZ = *(*int32)(unsafe.Add(b, uint32(bY)+76))
	m.StepsLeft = a - 1
	b0 = Fn11749(m, bZ)
	b = m.M
	a = m.StepsLeft
	if b0 == 0 {
		g = A
		h = c
		i = d
		goto b
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	b2 = *(*int32)(unsafe.Add(b, uint32(b1)+4))
	m.StepsLeft = a - 1
	L = Fn6258(m, b2, c+36)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(b, uint32(b4)+4))
	O = 0
	if base.B2i32(N == O)|base.B2i32(L < O) != 0 {
		p = O
		goto i
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(N)))
	if b5 <= L {
		p = 0
		goto i
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(N)+4))
	b7 = *(*int32)(unsafe.Add(b, uint32(b6+L<<2)))
	p = b7
i:
	b8 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	b9 = *(*int32)(unsafe.Add(b, uint32(b8)+76))
	m.StepsLeft = a - 1
	ca = Fn11749(m, b9)
	b = m.M
	a = m.StepsLeft
	if aQ == 0 {
		goto H
	}
I:
	if p == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = ct
	cu = *(*int32)(unsafe.Add(b, uint32(p)+4))
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = cu
	m.StepsLeft = a - 1
	Fn11719(m)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	g = 1
	h = c
	i = d
b:
	cB = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	cC = *(*int32)(unsafe.Add(b, uint32(cB)+76))
	m.StepsLeft = a - 1
	cD = Fn11749(m, cC)
	b = m.M
	a = m.StepsLeft
	if cD != 0 {
		goto J
	}
K:
	m.StepsLeft = a - 1
	Fn6645(m, i)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aG = g
	aH = h
L:
	m.G0 = aH + 272
	m.StepsLeft = a
	return aG
o:
	aG = 0
	aH = c
	goto L
q:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aC = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aC, 8411017)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aD = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 112, aD, aD)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	g = aC
	h = c
	i = T
	goto b
p:
	U = 8993003
	V = c + 88
	goto r
a:
	m.StepsLeft = a
	return 0
s:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, W, 8411017)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 524295, X, X)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = W
	h = c
	i = 0
	goto b
d:
	g = 0
	h = c
	i = d
	goto b
t:
	Z = -1
	goto u
w:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aa, 8411017)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 524295, ab, ab)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	g = aa
	h = c
	i = d
	goto b
x:
	G = *(*int32)(unsafe.Add(b, uint32(e)+8))
	H = 0
	if base.B2i32(G == H)|base.B2i32(s < H) != 0 {
		t = H
		goto j
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(G)))
	if a6 <= s {
		t = 0
		goto j
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(G)+4))
	a8 = *(*int32)(unsafe.Add(b, uint32(a7+s<<2)))
	t = a8
j:
	a9 = *(*int32)(unsafe.Add(b, uint32(t)+4))
	ac = a9
	ad = t
	goto y
A:
	bh = *(*int32)(unsafe.Add(b, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	bj = Fn11772(m, l0, bh, bi, l4, l5)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ax = bj
	goto F
B:
	m.StepsLeft = a - 1
	bl = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto G
C:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, ag, 8676689)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 786690, ah, ah)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	l = ag
	n = ae
	goto c
M:
	switch bn - 1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	av = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, av, 8676689)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aw = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 100, aw, aw)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	l = av
	n = f
	goto c
D:
	m.StepsLeft = a - 1
	bs = Fn6329(m, f, 108, 3, af)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if 0 < bs {
		goto M
	}
	goto E
O:
	at = 0
	m.StepsLeft = a - 1
	K = Fn7826(m, 13238600, f, at)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if K == 0 {
		goto P
	}
	bN = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	bO = Fn7622(m, bN, K)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	x = bO
	y = K
	z = f
	goto e
N:
	ak = 0
	m.StepsLeft = a - 1
	al = Fn10803(m, f)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if al != 0 {
		goto Q
	}
	w = ak
R:
	m.StepsLeft = a - 1
	ap = Fn11726(m)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ap < 0 {
		goto S
	}
	aq = 8388607
T:
	if base.B2i32(w == 0)|base.B2i32(aq&ap != 108) == 0 {
		goto U
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, ar, 8676689)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if w == 0 {
		goto V
	}
	as = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 524297, as, as)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	x = 0
	y = ar
	z = f
	goto e
Q:
	am = ak
	v = al
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	bz = Fn7622(m, by, v)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto X
	}
	m.StepsLeft = a - 1
	Fn7607(m, v)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	an = am + 1
	m.StepsLeft = a - 1
	ao = Fn10803(m, f)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if ao != 0 {
		am = an
		v = ao
		goto W
	}
	w = an
	goto R
X:
	x = 0
	y = v
	z = f
	goto e
S:
	aq = 2147483647
	goto T
U:
	m.StepsLeft = a - 1
	Fn11719(m)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	l = w
	n = f
	goto c
V:
	J = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 137, J, J)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	l = J
	n = f
	goto c
P:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8676689)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 137, au, au)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	l = at
	n = f
	goto c
h:
	cw = *(*int32)(unsafe.Add(b, uint32(c)+44))
	az = cw + 1
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = az
	aA = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if aA == 0 {
		goto Y
	}
	cx = *(*int32)(unsafe.Add(b, uint32(aA)))
	aB = cx
Z:
	if az < aB {
		goto v
	}
	goto d
H:
	cb = *(*int32)(unsafe.Add(b, uint32(o)+8))
	cc = *(*int32)(unsafe.Add(b, uint32(cb)))
	if base.B2i32(cc == 1) == 0 {
		g = A
		h = c
		i = d
		goto b
	}
	if u != 0 {
		S = u
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = r
	cd = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	P = Fn6258(m, cd, c+28)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(e)+8))
	R = 0
	if base.B2i32(Q == R)|base.B2i32(P < R) != 0 {
		B = R
		goto l
	}
	cf = *(*int32)(unsafe.Add(b, uint32(Q)))
	if cf <= P {
		B = 0
		goto l
	}
	cg = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	ch = *(*int32)(unsafe.Add(b, uint32(cg+P<<2)))
	B = ch
l:
	if B != 0 {
		S = B
		goto k
	}
	m.StepsLeft = a - 1
	q = Fn11736(m, 8, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if q == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(q))) = r
	cj = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	ck = Fn6261(m, cj, q)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto ab
	}
	cq = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	Fn6268(m, cq)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
m:
	goto I
k:
	cs = *(*int32)(unsafe.Add(b, uint32(S)+4))
	if j <= cs {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(S)+4)) = j
	goto m
aa:
	g = A
	h = c
	i = d
	goto b
ab:
	m.StepsLeft = a - 1
	Fn11740(m, q, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8411017)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ay = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 524303, ay, ay)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	g = A
	h = c
	i = d
	goto b
Y:
	aB = -1
	goto Z
J:
	cE = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(b, uint32(cE)+4))
	if aE == 0 {
		goto ac
	}
	cF = *(*int32)(unsafe.Add(b, uint32(aE)+8))
	aF = cF
ad:
	if aF == 0 {
		goto ae
	}
n:
	cJ = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	cK = *(*int32)(unsafe.Add(b, uint32(cJ)+76))
	m.StepsLeft = a - 1
	cL = Fn11749(m, cK)
	b = m.M
	a = m.StepsLeft
	goto K
ac:
	aF = 1
	goto ad
ae:
	cG = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	cH = *(*int32)(unsafe.Add(b, uint32(cG)+4))
	m.StepsLeft = a - 1
	Fn6268(m, cH)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn11986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, aQ, c, aR, aS, aT, aU, O, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, a6, a7, a8, a9, ba, Q, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, s, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, t, u, v, w, x, y, bx, o, by, R, bz, bA, bB, z, S int32
	var T, U, A, V, B, bC, bD, C, bE, W, X, Y, bF, bG, D, Z int32
	var aa, ab, ac, ad, ae, af, E, j, F, G, H, I, J, ag, ah, ai int32
	var bH, aj, ak, al, am, an, bI, bJ, ao, ap, p, h, k, i, bK, bL int32
	var aq, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ar, as, at, au, av, aw int32
	var bV, bW, bX, bY, q, K, ax, ay, L, l, bZ, b0, az, b1, aA, b2 int32
	var b3, r, f, b4, b5, b6, aB, n, N, b7, b8, b9, g, ca, cb, cc int32
	var aC, cd, ce, cf, aD, aE, cg, ch, ci, cj, ck, cl, aF, cm, cn, co int32
	var cp, aG, cq, aH, cr, aI, cs, aJ, ct, cu, cv, cw, d, cx, aK, aL int32
	var cy, aM, cz, aN, cA, aO, aP int32
	e = 0
	aQ = m.G0
	c = aQ - 192
	m.G0 = c
	m.StepsLeft = a - 1
	aR = Fn6326(m, l0, 8983789, 21)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	aT = Fn6326(m, l0, 8984599, 10)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	O = Fn7475(m, l1)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if O == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+180)) = O
	*(*int32)(unsafe.Add(b, uint32(c)+176)) = 8993003
	m.StepsLeft = a - 1
	aY = Fn6342(m, l0, 8987956, c+176)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY <= 0 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(b, uint32(c)+144)) = 32
	m.StepsLeft = a - 1
	a0 = Fn6342(m, l0, 8765623, c+144)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 <= 0 {
		d = e
		goto b
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	P = 0
	m.StepsLeft = a - 1
	a3 = Fn6847(m, l0, a2, P, P)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	a5 = Fn6326(m, l0, 8992977, 1)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	a7 = Fn6326(m, l0, 8984274, 33)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = 8993003
	m.StepsLeft = a - 1
	a9 = Fn6342(m, l0, 8950715, c+128)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 <= 0 {
		goto c
	}
	Q = c + 188
	bb = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if Q != 0 {
		goto l
	}
m:
	be = *(*int32)(unsafe.Add(b, uint32(c)+188))
	m.StepsLeft = a - 1
	bf = Fn6545(m, l0, be)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	bh = Fn6330(m, l0, 8992977)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh <= 0 {
		goto c
	}
	if l1 != 0 {
		goto n
	}
	s = 0
o:
	if s == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	bp = Fn8239(m, l0, s)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp <= 0 {
		goto c
	}
q:
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = 8993003
	m.StepsLeft = a - 1
	br = Fn6342(m, l0, 8984054, c+96)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br <= 0 {
		d = e
		goto b
	}
	bt = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	m.StepsLeft = a - 1
	bu = Fn6265(m, bt)
	b = m.M
	a = m.StepsLeft
	if bu != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8993003
	m.StepsLeft = a - 1
	bX = Fn6342(m, l0, 8987944, c - -64)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX <= 0 {
		d = e
		goto b
	}
e:
	q = 0
	if l1 == q {
		r = q
		goto d
	}
	K = *(*int32)(unsafe.Add(b, _consts[75]))
	if K == 0 {
		r = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(b, uint32(K)))
	if ax != 0 {
		goto s
	}
t:
	m.StepsLeft = a - 1
	b2 = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	r = b2
d:
	f = r
u:
	if f != 0 {
		goto v
	}
w:
	aI = c + 184
	if aI != 0 {
		goto x
	}
y:
	aJ = c + 188
	if aJ != 0 {
		goto z
	}
A:
	ct = *(*int32)(unsafe.Add(b, uint32(c)+188))
	cu = *(*int32)(unsafe.Add(b, uint32(c)+184))
	m.StepsLeft = a - 1
	cv = Fn7681(m, l0, ct, cu)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		aO = c
		aP = 1
		goto B
	}
c:
	d = 0
b:
	m.StepsLeft = a - 1
	Fn6264(m, d, 3455)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aK = c
	aL = 524295
C:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aM, 8410884)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aN = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, aL, aN, aN)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aO = aK
	aP = aM
B:
	m.G0 = aO + 192
	m.StepsLeft = a
	return aP
a:
	m.StepsLeft = a
	return 0
j:
	*(*int64)(unsafe.Add(b, uint32(c)+164)) = 1
	*(*int32)(unsafe.Add(b, uint32(c)+160)) = 8993003
	m.StepsLeft = a - 1
	aW = Fn6342(m, l0, 8987527, c+160)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 < aW {
		goto k
	}
	goto c
l:
	bc = *(*int32)(unsafe.Add(b, uint32(bb)))
	bd = *(*int32)(unsafe.Add(b, uint32(bc)))
	*(*int32)(unsafe.Add(b, uint32(Q))) = bd
	goto m
n:
	bj = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	bk = Fn7408(m, bj)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	s = bk
	goto o
p:
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = 8993003
	m.StepsLeft = a - 1
	bm = Fn6342(m, l0, 8955615, c+112)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7123(m, l0)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto q
r:
	bv = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	m.StepsLeft = a - 1
	bw = Fn6265(m, bv)
	b = m.M
	a = m.StepsLeft
	if bw <= 0 {
		goto e
	}
	t = e
	u = e
	v = e
	w = e
	x = e
	y = e
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	m.StepsLeft = a - 1
	o = Fn7463(m, bx, x)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn7470(m, o)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bA = Fn6568(m, R)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	z = 0
	S = *(*int32)(unsafe.Add(b, _consts[75]))
	T = *(*int32)(unsafe.Add(b, uint32(S)))
	if T == z {
		B = z
		goto f
	}
	U = T
	A = S + 4
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U != bA {
		goto F
	}
	B = 1
f:
	if B != 0 {
		ar = t
		as = u
		at = v
		au = w
		av = y
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 8993003
	m.StepsLeft = a - 1
	bC = Fn6342(m, l0, 8503294, c+80)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn6545(m, l0, R)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if C <= 0 {
		goto G
	}
	Y = 0
	if o == Y {
		goto H
	}
	bF = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	bG = Fn6265(m, bF)
	b = m.M
	a = m.StepsLeft
	D = bG
I:
	if D == 0 {
		aK = c
		aL = 138
		goto C
	}
	Z = t
	aa = u
	ab = Y
	ac = D
	ad = w
	ae = y
	af = 0
J:
	E = C
	j = Z
	F = af
	G = aa
	H = ab
	I = ad
	J = ae
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == 0 {
		goto K
	}
	al = 1
	if 0 < j {
		goto L
	}
	am = j
M:
	an = j + al
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bI = Fn6326(m, l0, 8952340, 1)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 1 {
		d = e
		goto b
	}
	ao = 1
	ap = an - ao
	if ao < ap {
		an = ap
		goto N
	}
	p = am - 1
	h = G
	k = I
	i = J
O:
	m.StepsLeft = a - 1
	bK = Fn6330(m, l0, 8853619)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK <= 0 {
		d = e
		goto b
	}
	aq = 0
	if base.B2i32(int32(1)<<(uint(k)%32)&6033408 == aq)|base.B2i32(22 < uint32(k)) == aq {
		goto P
	}
	m.StepsLeft = a - 1
	bT = Fn6330(m, l0, 8969619)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT <= 0 {
		d = e
		goto b
	}
Q:
	if ac <= i {
		ar = p
		as = h
		at = i
		au = k
		av = i
		goto g
	}
	E = p
	j = p
	F = 0
	G = h
	H = i
	I = k
	J = i
	goto h
F:
	V = *(*int32)(unsafe.Add(b, uint32(A)))
	if V != 0 {
		U = V
		A = A + 4
		goto E
	}
	B = z
	goto f
g:
	aw = x + 1
	bV = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	m.StepsLeft = a - 1
	bW = Fn6265(m, bV)
	b = m.M
	a = m.StepsLeft
	if aw < bW {
		t = ar
		u = as
		v = at
		w = au
		x = aw
		y = av
		goto D
	}
	goto e
R:
	Z = 25 - C
	aa = W
	ab = v
	ac = X
	ad = W
	ae = X
	af = 1
	goto J
G:
	W = 0
	X = 1
	goto R
H:
	D = 0
	goto I
K:
	ag = 25 - E
	ah = H + 1
	m.StepsLeft = a - 1
	ai = Fn7471(m, o, H)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(b, uint32(ai)))
	if 24 < E {
		p = ag
		h = aj
		k = ak
		i = ah
		goto O
	}
	j = ag
	F = 1
	G = aj
	I = ak
	J = ah
	goto h
L:
	am = al
	goto M
P:
	bM = *(*int32)(unsafe.Add(b, uint32(h)+8))
	bN = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	bO = Fn6326(m, l0, bM, bN)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(h)))
	if bO != bQ {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	bR = Fn6330(m, l0, 8992977)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if 0 < bR {
		goto Q
	}
	d = e
	goto b
s:
	ay = ax
	L = K + 4
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn7473(m, l1, ay)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if l == 0 {
		r = q
		goto d
	}
	if l == 0 {
		goto T
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(l)))
	az = b0
U:
	if 0 < az {
		f = l
		goto u
	}
	m.StepsLeft = a - 1
	Fn6249(m, l)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(L)))
	if aA != 0 {
		ay = aA
		L = L + 4
		goto S
	}
	goto t
T:
	az = -1
	goto U
v:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8993003
	m.StepsLeft = a - 1
	b4 = Fn6342(m, l0, 8983969, c+48)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 <= 0 {
		d = f
		goto b
	}
	if f == 0 {
		goto V
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(f)))
	aB = b6
W:
	if 0 < aB {
		goto X
	}
Y:
	m.StepsLeft = a - 1
	Fn6264(m, f, 3455)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto w
V:
	aB = -1
	goto W
X:
	n = 0
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 0
	if base.B2i32(f == N)|base.B2i32(n < N) != 0 {
		g = N
		goto i
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(f)))
	if b7 <= n {
		g = 0
		goto i
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(b, uint32(b8+n<<2)))
	g = b9
i:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8993003
	m.StepsLeft = a - 1
	ca = Fn6342(m, l0, 8503209, c+32)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca <= 0 {
		d = f
		goto b
	}
	if g == 0 {
		goto aa
	}
	cc = *(*int32)(unsafe.Add(b, uint32(g)))
	aC = cc
ab:
	m.StepsLeft = a - 1
	cd = Fn6545(m, l0, aC)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd <= 0 {
		d = f
		goto b
	}
	if g == 0 {
		goto ac
	}
	cf = *(*int32)(unsafe.Add(b, uint32(g)+4))
	aD = base.B2i32(0 < cf)
ad:
	if aD != 0 {
		goto ae
	}
	aE = 8993003
af:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aE
	m.StepsLeft = a - 1
	cg = Fn6342(m, l0, 8965420, c+16)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg <= 0 {
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	ci = Fn7568(m, l0, g, 20)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto ag
	}
ah:
	m.StepsLeft = a - 1
	co = Fn6326(m, l0, 8992977, 1)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co <= 0 {
		d = f
		goto b
	}
	aG = n + 1
	if f == 0 {
		goto ai
	}
	cq = *(*int32)(unsafe.Add(b, uint32(f)))
	aH = cq
aj:
	if aG < aH {
		n = aG
		goto Z
	}
	goto Y
aa:
	aC = 0
	goto ab
ac:
	aD = 0
	goto ad
ae:
	aE = 8604924
	goto af
ag:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8993003
	m.StepsLeft = a - 1
	ck = Fn6342(m, l0, 8503305, c)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck <= 0 {
		d = f
		goto b
	}
	if g != 0 {
		goto ak
	}
	aF = 0
al:
	m.StepsLeft = a - 1
	cm = Fn6828(m, l0, aF)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm <= 0 {
		d = f
		goto b
	}
	goto ah
ak:
	aF = g + 8
	goto al
ai:
	aH = -1
	goto aj
x:
	cs = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(aI))) = cs
	goto y
z:
	*(*int32)(unsafe.Add(b, uint32(aJ))) = l1 + 28
	goto A
}
func Fn12103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var g, z, A, B, C, j, D, E, l, F, G, H, I, J, q, b int32
	var t, c, K, h, ai, aj, u, ak, al, L, am, an, w, N, ao, O int32
	var ap, P, aq, Q, R, ar, S, T, as, r, at, au, U, V, av, aw int32
	var k, ax, W, X, ay, az, Y, Z, s, e, n, aa, aA, aB, aC, aD int32
	var x, d, ab, ac, i, aE, aF, v, aG, aH, ad, aI, aJ, y, ae, aK int32
	var af, aL, ag, aM, ah, o, p int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	z = l0 + 1
	if 64 < uint32((g-33)&255) {
		q = g
		b = z
		goto e
	}
	if uint32(g) <= 97 {
		goto j
	}
	C = g
k:
	j = C
f:
	D = g - j + 33
	E = D&255 - 39
	if base.B2i32(6 < uint32(E))|base.B2i32(int32(1)<<(uint(E)%32)&71 == 0) != 0 {
		goto l
	}
	l = l0 + 3
m:
	F = D & 255
	G = F - 35
	if uint32(G) <= 6 {
		goto n
	}
o:
	H = base.B2i32(F != 43)
p:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = H
	if j != 33 {
		goto q
	}
	I = 29
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = I
	d = l
s:
	ab = d + 1
	ac = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(l1 == ac)|base.B2i32(uint32(i) < 192) == ac {
		goto t
	}
	o = i
	p = ab
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = o
	m.StepsLeft = f
	return p
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = e
	if l1|l2|base.B2i32(255 < uint32(e)) != 0 {
		goto u
	}
	aa = 0
v:
	if aa == 0 {
		goto w
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&33554430)+uint32(_consts[76]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<8+10938032+e&127<<1))))
	aD = *(*int32)(unsafe.Add(a, uint32(aC*12)+uint32(_consts[77])))
	x = aD + e
x:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = x
	if x == e {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = -1
	m.StepsLeft = f
	return n
z:
	e = h
	n = K
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = s - b
	m.StepsLeft = f
	return s
A:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Z
	s = k + Z
	goto c
g:
	m.StepsLeft = f
	return Y
h:
	Y = 0
	goto g
i:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	W = ax - 98
	if 11 < uint32(W) {
		s = k
		goto c
	}
	X = int32(1) << (uint(W) % 32)
	if X&1331 != 0 {
		goto A
	}
	if X&524 != 0 {
		goto B
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = base.B2i32(ay|az == 0)
	s = k + 5
	goto c
C:
	k = b + 32
	goto i
D:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = av + (b + aw<<8) - 1
	goto i
E:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 10 {
		goto F
	}
	S = 2
	T = b + S
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	r = 8
G:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if 32 <= uint32(r) {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+(as<<(uint(S)%32)+10900608)-8)))
	*(*int32)(unsafe.Add(a, uint32(r+l4))) = U
	if U != -1 {
		r = r + 4
		goto G
	}
	if q == 16 {
		goto I
	}
	V = 31
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = V
	m.StepsLeft = f
	return T
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	K = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(l1 == 0)|base.B2i32(uint32(h) < 192) != 0 {
		goto z
	}
	if h&32 == 0 {
		goto K
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	u = aj & 63
	if h&16 == 0 {
		goto L
	}
	if h&8 == 0 {
		goto M
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	w = 63
	N = an & w
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	O = ao & w
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	P = ap & w
	if h&4 == 0 {
		goto N
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	Q = 6
	e = aq&63 | (h<<30&1073741824 | u<<24 | P<<18 | O<<12 | N<<(uint(Q)%32))
	n = c + Q
	goto a
e:
	switch q - 6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		Y = b
		goto g
	case 8, 21, 22:
		goto h
	case 9, 10:
		goto E
	case 23, 25:
		d = b
		goto s
	case 24:
		goto O
	case 26:
		t = 31
		c = b
		goto d
	default:
	}
	switch q - 110 {
	case 0, 1:
		goto C
	case 2:
		goto D
	default:
		goto h
	}
j:
	if 84 < uint32(g) {
		goto P
	}
	if 71 < uint32(g) {
		goto Q
	}
	if 58 < uint32(g) {
		goto R
	}
	A = 46
	if uint32(g) < uint32(A) {
		goto S
	}
	B = A
T:
	C = B
	goto k
P:
	j = 85
	goto f
Q:
	j = 72
	goto f
R:
	j = 59
	goto f
S:
	B = 33
	goto T
l:
	l = z
	goto m
n:
	if int32(1)<<(uint(G)%32)&67 != 0 {
		H = 0
		goto p
	}
	goto o
U:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	q = J
	b = l + 1
	goto e
V:
	t = 31
	c = l
	goto d
q:
	if j == 46 {
		t = 29
		c = l
		goto d
	}
	if j == 85 {
		goto U
	}
	if j == 72 {
		goto V
	}
	if j != 59 {
		q = g
		b = l
		goto e
	}
	I = 31
	goto r
O:
	t = 29
	c = b
	goto d
K:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	e = h<<6&1984 | ai&63
	n = c + 2
	goto a
L:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = ak&63 | (h<<12&61440 | u<<6)
	n = c + 3
	goto a
M:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	L = 63
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = al&L | (h<<18&1835008 | u<<12 | am&L<<6)
	n = c + 4
	goto a
N:
	e = h<<24&50331648 | u<<18 | P<<12 | O<<6 | N
	n = c + 5
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = R
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = ar
	m.StepsLeft = f
	return b + 2
H:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = au
	m.StepsLeft = f
	return T
I:
	V = 29
	goto J
B:
	s = k + 1
	goto c
u:
	aa = base.B2i32(128 <= uint32(e))
	goto v
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	x = aA
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	m.StepsLeft = f
	return n
t:
	if i&32 == 0 {
		goto W
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	v = aF & 63
	if i&16 == 0 {
		goto X
	}
	if i&8 == 0 {
		goto Y
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	y = 63
	ae = aJ & y
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	af = aK & y
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ag = aL & y
	if i&4 == 0 {
		goto Z
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ah = 6
	o = aM&63 | (i<<30&1073741824 | v<<24 | ag<<18 | af<<12 | ae<<(uint(ah)%32))
	p = d + ah
	goto b
W:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	o = i<<6&1984 | aE&63
	p = d + 2
	goto b
X:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	o = aG&63 | (i<<12&61440 | v<<6)
	p = d + 3
	goto b
Y:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ad = 63
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	o = aH&ad | (i<<18&1835008 | v<<12 | aI&ad<<6)
	p = d + 4
	goto b
Z:
	o = i<<24&50331648 | v<<18 | ag<<12 | af<<6 | ae
	p = d + 5
	goto b
}
func Fn12179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, as, c, g, at, au, F, O, G, e, P, Q, R, av, aw, ax int32
	var ay, S, az, aA, f, aB, x, aC, aD, aE, aF, aG, l, r, T, aH int32
	var U, aI, V, H, h, y, s, aJ, W, aK, X, n, t, aL, Y, aM int32
	var aN, aO, aP, z, aQ, Z, aR, aS, aa, ab, i, ac, ad, I, o, aT int32
	var aU, J, A, ae, aV, af, p, u, aW, ag, aX, aY, aZ, a0, B, a1 int32
	var ah, a2, a3, d, a4, a5, a6, a7, C, a8, a9, ba, K, ai, bb, aj int32
	var ak, bc, bd, be, bf, bg, v, al, am, D, j, bh, bi, bj, bk, k int32
	var bl, bm, an, bn, bo, bp, ao, ap, q, w, bq, aq, br, bs, bt, bu int32
	var E, bv, ar, L, bw, bx int32
	_, _, _ = aR, a2, bw
	N = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
	F = l4 & 4
	O = 1
	G = l4 & O
	e = l1 + 16
	if uint32(l3-O) <= 4294967293 {
		goto n
	}
	P = -1
o:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	R = au + 1
	if Q|base.B2i32(32 < uint32(R)) == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	S = Fn12140(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if S != 0 {
		f = S
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	m.StepsLeft = b - 1
	Fn4682(m, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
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
f:
	if G != 0 {
		goto q
	}
r:
	if F != 0 {
		goto s
	}
	if k == 0 {
		goto t
	}
	ao = k + e
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = ap - k
	if 2 <= uint32(q) {
		goto u
	}
	if ap == k {
		goto v
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bu = *(*int32)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[16])))
	E = bu
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if bv&64 != 0 {
		goto w
	}
	ar = 262
x:
	L = ar
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	m.StepsLeft = b - 1
	bw = Fn4587(m, g, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
n:
	if l3 < 2 {
		k = N
		goto f
	}
	P = l3
	goto o
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = f + 56
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	aF = Fn12144(m, aC, e, aD, 0, (aB^-1)<<11&1073741824, f, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	l = aF
	r = N
	T = P
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	if aH != 0 {
		goto z
	}
	if 0 <= l {
		goto A
	}
	if l == -1 {
		j = r
		goto b
	}
	v = l
	al = r
B:
	if v != -36 {
		goto C
	}
	D = 5
d:
	*(*int32)(unsafe.Add(a, _consts[78])) = D
	j = al
b:
	bh = *(*int32)(unsafe.Add(a, _consts[82]))
	if bh != f {
		goto D
	}
E:
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(Q)
	bj = *(*int32)(unsafe.Add(a, _consts[78]))
	if bj == 0 {
		k = j
		goto f
	}
	m.StepsLeft = b - 1
	Fn4682(m, l2)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto c
p:
	av = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, _consts[82]))
	f = aw
	goto e
z:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	j = r
	goto b
A:
	if l == 0 {
		goto F
	}
	V = l
G:
	H = V
	h = r
	y = T
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(aJ) < uint32(s) {
		goto I
	}
	if base.B2i32(s == h)&G == 0 {
		goto J
	}
	i = y
K:
	if l4&2 == 0 {
		goto i
	}
	ac = 1
	if uint32(H) <= uint32(ac) {
		goto L
	}
	ad = H
M:
	I = ad - 1
	o = f + 64
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto i
	}
	if G != 0 {
		goto O
	}
P:
	J = *(*int32)(unsafe.Add(a, uint32(o+4)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if F != 0 {
		goto Q
	}
	af = A + e
	p = J - A
	if 2 <= uint32(p) {
		goto R
	}
	if J == A {
		goto S
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<2)+uint32(_consts[16])))
	B = a0
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if a1&64 != 0 {
		goto T
	}
	ah = 262
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = b - 1
	a2 = Fn4587(m, g, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	I = I - 1
	o = o + 8
	goto N
F:
	U = 0
	m.StepsLeft = b - 1
	Fn18325(m, U, 8, 8488572, U)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = R
	goto G
l:
	if base.B2i32(i != -1)&base.B2i32(i < 2) != 0 {
		j = d
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	bf = Fn12144(m, bc, e, bd, ak, 1073741824, f, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	l = bf
	r = d
	T = i
	goto y
V:
	if C != -1 {
		v = C
		al = d
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(a9) <= uint32(d) {
		j = d
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if ba&8 != 0 {
		goto W
	}
	aj = 1
X:
	ak = aj + d
	goto l
I:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	j = h
	goto b
J:
	if F != 0 {
		goto Y
	}
	X = h + e
	n = s - h
	if 2 <= uint32(n) {
		goto Z
	}
	if s == h {
		goto aa
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aP = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[16])))
	z = aP
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aQ&64 != 0 {
		goto ab
	}
	Z = 262
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	m.StepsLeft = b - 1
	aR = Fn4587(m, g, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
ad:
	aa = -1
	if y == aa {
		goto ae
	}
	ab = y - 1
af:
	i = ab
	goto K
Y:
	W = 0
	m.StepsLeft = b - 1
	Fn12156(m, g, e, h, s, W, W)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto ad
Z:
	m.StepsLeft = b - 1
	t = Fn5017(m, n, 1, 24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	Y = t + 16
	if n != 0 {
		goto ag
	}
ah:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+n))) = uint8(aM)
	z = t
	goto m
ag:
	base.MemoryCopy(m, Y, X, n)
	goto ah
aa:
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	z = aN
	goto m
ab:
	Z = 6
	goto ac
ae:
	ab = aa
	goto af
i:
	d = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if d != a4 {
		goto ai
	}
	if base.B2i32(i != -1)&base.B2i32(i < 2) != 0 {
		j = d
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	C = Fn12144(m, a5, e, a6, d, -1073741816, f, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 <= C {
		H = C
		h = d
		y = i
		goto H
	}
	goto V
L:
	ad = ac
	goto M
O:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aT == aU {
		goto k
	}
	goto P
Q:
	ae = 0
	m.StepsLeft = b - 1
	Fn12156(m, g, e, A, J, ae, ae)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto k
R:
	m.StepsLeft = b - 1
	u = Fn5017(m, p, 1, 24)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	ag = u + 16
	if p != 0 {
		goto aj
	}
ak:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+p))) = uint8(aX)
	B = u
	goto j
aj:
	base.MemoryCopy(m, ag, af, p)
	goto ak
S:
	aY = *(*int32)(unsafe.Add(a, _consts[10]))
	B = aY
	goto j
T:
	ah = 6
	goto U
ai:
	ak = d
	goto l
W:
	K = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = K + 1
	bb = int32(*(*int8)(unsafe.Add(a, uint32(K+(d+(l1+17))))))
	if bb < -64 {
		K = ai
		goto al
	}
	aj = ai
	goto X
am:
	if uint32(v+23) < 21 {
		goto an
	}
	am = 1
ao:
	D = am
	goto d
C:
	if v == -47 {
		D = 2
		goto d
	}
	if v != -53 {
		goto am
	}
	D = 3
	goto d
an:
	am = 4
	goto ao
D:
	m.StepsLeft = b - 1
	Fn12141(m, f)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto E
q:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(bl) <= uint32(k) {
		goto c
	}
	goto r
s:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = 0
	m.StepsLeft = b - 1
	Fn12156(m, g, e, k, bm, an, an)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bo&64 != 0 {
		L = 6
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bp + 1
	L = 262
	goto h
u:
	m.StepsLeft = b - 1
	w = Fn5017(m, q, 1, 24)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	aq = w + 16
	if q != 0 {
		goto ap
	}
aq:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+q))) = uint8(br)
	E = w
	goto g
ap:
	base.MemoryCopy(m, aq, ao, q)
	goto aq
v:
	bs = *(*int32)(unsafe.Add(a, _consts[10]))
	E = bs
	goto g
w:
	ar = 6
	goto x
}
func Fn14417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var bH, i, bI, aF, b, s, ab, g, h, aG, aH, bJ, aI, aJ, aK, aL int32
	var A, aM, aN, aO, aP, aQ, aR, aS, t, B, f, C, u, ac, ad, ae int32
	var bK, bL, aT, bM, bN, aU, aV, bO, aW, aX, af, aY, D, bP, E, o int32
	var bQ, F, G, aZ, a0, a1, H, a2, a3, bR, a4, a5, a6, bS, bT, ag int32
	var ah, bU, I, a7, bV, p, J, bW, bX, K, a8, ai, bY, bZ, aj, a9 int32
	var b0, L, ak, ba, al, bb, am, b1, bc, bd, be, b2, an, ao, ap, q int32
	var r, aq, v, b3, N, bf, ar, b4, O, b5, bg, b6, d, j, l, P int32
	var w, as, at, bh, au, av, bi, bj, Q, bk, bl, bm, bn, bo, b7, b8 int32
	var b9, bp, bq, R, S, aw, ax, T, U, ca, x, br, cb, V, bs, ay int32
	var cc, W, cd, bt, ce, n, e, k, X, y, az, aA, bu, aB, aC, bv int32
	var bw, Y, bx, by, bz, bA, bB, cf, cg, ch, bC, bD, Z, aa, aD, ci int32
	var aE, bE, cj, bF, z, ck, cl, cm, bG int32
	_ = bJ
	bH = m.G0
	i = bH - 528
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(i))) = l3
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bI
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aF
	b = i
	s = l2
	ab = l3
	g = l4
	h = aF
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = 0 - aG
	bJ = base.B2i32(h < g)
	if h < g {
		goto n
	}
	aI = g
o:
	if g < h {
		goto p
	}
	aJ = g
q:
	if base.B2i32(aH&aI <= s)&base.B2i32(s <= (aJ+aG-1)&aH) == 0 {
		goto r
	}
	if g == h {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h < g {
		goto s
	}
	t = 2
t:
	if aS != t {
		goto u
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h < g {
		goto w
	}
	ax = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = ax - T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax - ca
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = ax - x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	if base.B2i32(q < T)|base.B2i32(x < r) != 0 {
		aE = U
		goto c
	}
	if T < r {
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = (0 - cb) & U
y:
	if q < x {
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = (bs + (x ^ -1)) & (0 - bs)
A:
	if br == ay {
		goto B
	}
	W = ay
C:
	if V < W {
		aE = U
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(cd) <= uint32(bt+int32(uint32(V-W)>>(uint(ce)%32))<<2+4) {
		goto D
	}
	n = bt
	e = b
	k = W
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k < y {
		goto F
	}
	if k == y {
		goto G
	}
	bC = n
	bD = k
H:
	Z = bC
	aa = bD
	aD = e - 16
d:
	if aa <= V {
		n = Z
		e = aD
		k = aa
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = ci
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0 - aE
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ab
	if b == i {
		bG = 0
		goto e
	}
	bE = b - 16
	cj = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = cj
	z = bE
I:
	ck = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+20))
	b = z
	s = cl
	ab = bF
	g = ck
	h = cm
	goto m
e:
	m.G0 = i + 528
	m.StepsLeft = c
	return bG
b:
	bG = 1
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 98
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 98
	goto b
n:
	aI = h
	goto o
p:
	aJ = h
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = s + h
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL >> (uint(A) % 32)
	aM = s + g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM >> (uint(A) % 32)
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aO = ab + aN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO >> (uint(A) % 32)
	aP = aN + aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP >> (uint(A) % 32)
	aQ = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (aM + aL) >> (uint(aQ) % 32)
	aR = (aO + aP) >> (uint(aQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	bF = aR
	z = b + 16
	goto I
s:
	t = 1
	goto t
u:
	if aS != 0 {
		goto K
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ah != 0 {
		goto M
	}
N:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = I
	a7 = I + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a7
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bV) <= uint32(a7) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	p = I
P:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(J)
	if t == 1 {
		goto Q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bZ <= aj&(a9-1) {
		goto R
	}
S:
	L = aj & (0 - a9)
	ak = aj
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if L < ba {
		goto T
	}
	al = ba
U:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bb < al {
		goto V
	}
	am = bb
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = am >> (uint(b1) % 32)
	bc = 0
	bd = 80
	if ak != am {
		an = t
		ao = bc
		ap = bd
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(be))) = b2
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = be + 4
	an = t
	ao = bc
	ap = bd
g:
	*(*int32)(unsafe.Add(a, uint32(l0+ap))) = an
	if ao != 0 {
		goto b
	}
	goto v
K:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	C = f + 28
	u = (B - C) >> 2
	if u < 0 {
		goto X
	}
	if C != B {
		goto Y
	}
Z:
	ag = 0
h:
	if ag != 0 {
		goto b
	}
	goto L
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 99
	ag = 1
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 98
	ag = 1
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	if ae&8 != 0 {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bM <= (ac+ad-1)&(0-ac)-ad {
		goto ac
	}
ad:
	aU = 1
	aV = u - aU
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aV
	bO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = bO + aU
	aX = aW - u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aX
	af = aW
	aY = C + aV<<2
	D = aX
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bP
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(E+o<<2))) = af
ah:
	F = o
	G = o<<2 + E - 4
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F == 0 {
		goto i
	}
	aZ = F - 1
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if D < a0 {
		F = aZ
		G = G - 4
		goto ai
	}
	if aZ+1 <= 0 {
		goto i
	}
	if D <= a0 {
		goto aj
	}
i:
	a1 = E - 4
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a1
	if uint32(a1) <= uint32(B) {
		goto aa
	}
	H = G
	a2 = D
	a3 = F
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	a4 = a3 - 1
	if 0 <= a4 {
		H = H - 4
		a2 = bR
		a3 = a4
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o + 1
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if a5 == 0 {
		goto al
	}
	a6 = a5
am:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a6
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	bT = bS + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(bT)
	goto Z
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bK <= (ac-1)&ad {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = u + aT
	aY = C
	D = aT
	goto ae
an:
	bL = ae | 16
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bL)
	goto ao
ac:
	bN = ae | 32
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bN)
	goto ad
af:
	bQ = *(*int32)(unsafe.Add(a, uint32(E+o<<2)))
	if af <= bQ {
		goto ah
	}
	goto ag
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	a6 = f
	goto am
M:
	bU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if bU == 0 {
		p = ah
		goto P
	}
	goto N
O:
	an = 98
	ao = 1
	ap = 36
	goto g
Q:
	bW = J | 8
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = (K + a8 - 1) & (0 - a8)
	if ai-K < bX {
		L = ai
		ak = K
		goto f
	}
	bY = J | 40
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(bY)
	L = ai
	ak = K
	goto f
R:
	b0 = J | 16
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(b0)
	goto S
T:
	al = L
	goto U
V:
	am = al
	goto W
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aq < r {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q < v {
		goto a
	}
	if aq <= q {
		goto ap
	}
	N = q
aq:
	if r <= v {
		goto ar
	}
	ar = r
as:
	if v == ar {
		goto at
	}
	O = ar
au:
	if N < O {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(b5) <= uint32(bg+int32(uint32(N-O)>>(uint(b6)%32))<<2+4) {
		goto J
	}
	d = b
	j = O
	l = bg
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j < w {
		goto aw
	}
	if j == w {
		goto ax
	}
	bp = j
	bq = l
ay:
	R = bp
	S = bq
	aw = d - 16
j:
	if R <= N {
		d = aw
		j = R
		l = S
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = S
	goto a
ap:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = aq & (0 - b3)
	goto aq
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = (v + bf - 1) & (0 - bf)
	goto as
at:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = b4 + v
	goto au
aw:
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bh = w - at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au < bh {
		goto k
	}
	av = P - as
	if au < av {
		goto k
	}
	if 0-av <= au {
		goto az
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = at
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = P + bi
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bj >> (uint(Q) % 32)
	bk = as + bi
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bk >> (uint(Q) % 32)
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = w + bl
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm >> (uint(Q) % 32)
	bn = bl + at
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bn >> (uint(Q) % 32)
	bo = 2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = (bj + bk) >> (uint(bo) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = (bm + bn) >> (uint(bo) % 32)
	R = j
	S = l
	aw = d + 16
	goto j
az:
	b7 = base.I32_div_s(av*(w-j), bh)
	*(*int32)(unsafe.Add(a, uint32(l))) = P - b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = b8 + j
	S = l + 4
	aw = d - 16
	goto j
ax:
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bp = b9 + j
	bq = l + 4
	goto ay
x:
	V = 0 - r
	goto y
z:
	ay = 0 - q
	goto A
B:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = cc - x
	goto C
F:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bu = y - aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB < bu {
		goto l
	}
	aC = X - az
	if aB < aC {
		goto l
	}
	if 0-aC <= aB {
		goto aA
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = X + bv
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bw >> (uint(Y) % 32)
	bx = az + bv
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bx >> (uint(Y) % 32)
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = y + by
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bz >> (uint(Y) % 32)
	bA = by + aA
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bA >> (uint(Y) % 32)
	bB = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = (bw + bx) >> (uint(bB) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = (bz + bA) >> (uint(bB) % 32)
	Z = n
	aa = k
	aD = e + 16
	goto d
aA:
	cf = base.I32_div_s(aC*(y-k), bu)
	*(*int32)(unsafe.Add(a, uint32(n))) = X - cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = n + 4
	aa = cg + k
	aD = e - 16
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = n + 4
	bD = ch + k
	goto H
}
func Fn14906(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bs, c, bt, ao, bu, E, o, bv, bw, F, bx, ap, aq, R, S int32
	var ar, as, by, bz, at, G, au, H, av, aw, T, ax, p, x, bA, bB int32
	var I, bC, ay, az, U, V, aA, aB, bD, bE, aC, J, aD, K, aE, bF int32
	var W, aF, aG, bG, aH, aI, aJ, bH, L, X, bI, bJ, aK, bK, bL, bM int32
	var Y, aL, bN, bO, bP, bQ, Z, bR, bS, aM, bT, bU, aa, bV, bW, aN int32
	var bX, bY, ab, bZ, b0, aO, b1, b2, ac, b3, b4, aP, b5, b6, ad, b7 int32
	var aQ, aR, b8, b9, h, i, j, k, l, ca, cb, ae, cc, aS, e, cd int32
	var f, ce, cf, cg, ch, ci, cj, ck, d, af, ag, aT, aU, y, B, z int32
	var ah, ai, r, q, aV, cl, aW, cm, cn, co, aX, aY, cp, cq, cr, aj int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, cs, a7, a8, A, N, ct, a9, ba int32
	var O, cu, bb, bc, bd, be, bf, cv, cw, s, t, u, v, cx, P, cy int32
	var cz, cA, cB, cC, cD, bg, cE, cF, cG, cH, cI, C, n, Q, cJ, cK int32
	var cL, cM, cN, cO, bh, cP, cQ, cR, cS, cT, D, w, ak, cU, bi, al int32
	var cV, bj, cW, bk, cX, bl, cY, bm, cZ, bn, c0, bo, bp, bq int32
	var br, am, an float64
	g = 0
	bs = m.G0
	c = bs - 32
	m.G0 = c
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bt != 9 {
		goto s
	}
	E = l0 + 48
	o = *(*int32)(unsafe.Add(a, _consts[83]))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bv == 8 {
		goto t
	}
	T = o
u:
	ax = 1
	if T != 0 {
		goto v
	}
	h = 18
	i = ax
	j = E
	k = g
	l = 9
a:
	m.StepsLeft = b - 1
	Fn673(m, l, i, k, h, j)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
w:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	aS = 40
	e = *(*int32)(unsafe.Add(a, uint32(cc-aS)))
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	f = *(*int32)(unsafe.Add(a, uint32(cd-aS)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = m.G0
	d = ck - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cf
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ce
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cj
	af = d + 28
	ag = d + 24
	aT = d + 20
	aU = d + 16
	y = d + 12
	B = d + 8
	z = 0
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if ah <= z {
		A = z
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if ai <= 0 {
		A = z
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	if 0 < q {
		goto x
	}
y:
	aV = base.B2i32(q+ah <= 0)
z:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cl <= q {
		A = z
		goto c
	}
	if 0 < r {
		goto A
	}
B:
	aW = base.B2i32(r+ai <= 0)
C:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aW|(base.B2i32(cm <= r)|aV) != 0 {
		A = z
		goto c
	}
	if q < 0 {
		goto D
	}
	aY = q
E:
	if r < 0 {
		goto F
	}
	aj = aY
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if aZ < a0+aj {
		goto H
	}
	a2 = a0
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a3 < a4+a5 {
		goto J
	}
	a7 = a4
	a8 = a2
K:
	if a8 <= 0 {
		A = z
		goto c
	}
	A = base.B2i32(0 < a7)
c:
	if A == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = N + ct
	if a9 < N {
		goto L
	}
	ba = a9
M:
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = O + cu
	if bb < O {
		goto N
	}
	bc = bb
O:
	bd = 2064
	be = 1040
	bf = 16
	br = float64(100)
	am = base.F64_div(base.F64_convert_i32_s(ae), br)
	an = base.F64_div(base.F64_convert_i32_s(100-ae), br)
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = N
	t = cw
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == ba {
		goto j
	}
	u = cv
	v = O
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != bc {
		goto R
	}
	bq = 1
	s = s + bq
	t = t + bq
	goto P
S:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = cb
	goto i
s:
	ao = 9
	m.StepsLeft = b - 1
	Fn672(m, ao, ao)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu == 0 {
		h = 0
		i = g
		j = g
		k = g
		l = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
k:
	Y = l0 + 96
	aL = 4
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bN == aL {
		goto T
	}
	m.StepsLeft = b - 1
	bP = Fn697(m, Y, c+8, 4)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP != 0 {
		goto l
	}
	h = 0
	i = aL
	j = Y
	k = g
	l = 9
	goto a
v:
	bM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	h = 0
	i = ax
	j = E
	k = bM + 16
	l = 3
	goto a
d:
	X = l0 + 80
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bI == 4 {
		goto U
	}
	aK = 3
	m.StepsLeft = b - 1
	bK = Fn697(m, X, c+12, aK)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	if bK != 0 {
		goto k
	}
	h = 0
	i = aK
	j = X
	k = g
	l = 9
	goto a
V:
	bH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h = 0
	i = aF
	j = x
	k = bH + 16
	l = 3
	goto a
m:
	h = aJ
	i = aH
	j = aI
	k = g
	l = 9
	goto a
W:
	aG = l0 - -64
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bG == 8 {
		L = aG
		goto d
	}
	aH = 2
	aI = aG
	aJ = 18
	goto m
n:
	x = l0 - -64
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bA == 8 {
		goto X
	}
	W = p
Y:
	aF = 2
	if W != 0 {
		goto V
	}
	aH = aF
	aI = x
	aJ = 18
	goto m
t:
	if o == 0 {
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if F == o {
		p = o
		goto n
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if bx&1 != 0 {
		goto Z
	}
	at = F
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(G == o)
	if G == o {
		H = au
		goto g
	}
	if G != 0 {
		at = G
		goto aa
	}
	H = au
g:
	av = H
ab:
	aw = *(*int32)(unsafe.Add(a, _consts[83]))
	if av != 0 {
		p = aw
		goto n
	}
	T = aw
	goto u
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+272))
	if ap == 0 {
		goto ac
	}
	aq = ap + 1
	R = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = aq - 1
	ar = 0
	as = base.B2i32(S != ar)
	if S == ar {
		H = as
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)+288))
	bz = *(*int32)(unsafe.Add(a, uint32(by+R)))
	if bz != o {
		aq = S
		R = R + 4
		goto ad
	}
	H = as
	goto g
ac:
	av = 0
	goto ab
X:
	if p == 0 {
		L = x
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if I == p {
		L = x
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if bC&1 != 0 {
		goto ae
	}
	aC = I
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = base.B2i32(J == p)
	if J == p {
		K = aD
		goto h
	}
	if J != 0 {
		aC = J
		goto af
	}
	K = aD
h:
	aE = K
ag:
	if aE != 0 {
		L = x
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, _consts[83]))
	W = bF
	goto Y
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(I)+272))
	if ay == 0 {
		goto ah
	}
	az = ay + 1
	U = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = az - 1
	aA = 0
	aB = base.B2i32(V != aA)
	if V == aA {
		K = aB
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)+288))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+U)))
	if bE != p {
		az = V
		U = U + 4
		goto ai
	}
	K = aB
	goto h
ah:
	aE = 0
	goto ag
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	goto k
l:
	Z = l0 + 112
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bR == 4 {
		goto aj
	}
	aM = 5
	m.StepsLeft = b - 1
	bT = Fn697(m, Z, c+28, aM)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if bT != 0 {
		goto o
	}
	h = 0
	i = aM
	j = Z
	k = g
	l = 9
	goto a
T:
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bO
	goto l
o:
	aa = l0 + 128
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if bV == 4 {
		goto ak
	}
	aN = 6
	m.StepsLeft = b - 1
	bX = Fn697(m, aa, c+24, aN)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX != 0 {
		goto p
	}
	h = 0
	i = aN
	j = aa
	k = g
	l = 9
	goto a
aj:
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bS
	goto o
p:
	ab = l0 + 144
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if bZ == 4 {
		goto al
	}
	aO = 7
	m.StepsLeft = b - 1
	b1 = Fn697(m, ab, c+20, aO)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if b1 != 0 {
		goto q
	}
	h = 0
	i = aO
	j = ab
	k = g
	l = 9
	goto a
ak:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bW
	goto p
q:
	ac = l0 + 160
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if b3 == 4 {
		goto am
	}
	aP = 8
	m.StepsLeft = b - 1
	b5 = Fn697(m, ac, c+16, aP)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if b5 != 0 {
		goto r
	}
	h = 0
	i = aP
	j = ac
	k = g
	l = 9
	goto a
al:
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b0
	goto q
r:
	ad = l0 + 176
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if b7 == 4 {
		goto an
	}
	aR = 9
	m.StepsLeft = b - 1
	b8 = Fn697(m, ad, c+4, aR)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	if b8 != 0 {
		goto S
	}
	h = 0
	i = aR
	j = ad
	k = g
	l = 9
	goto a
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b4
	goto r
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aQ
	ae = aQ
	goto i
j:
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto w
x:
	if uint32(q^2147483647) < uint32(ah) {
		aV = 0
		goto z
	}
	goto y
A:
	if uint32(r^2147483647) < uint32(ai) {
		aW = 0
		goto C
	}
	goto B
D:
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cn - q
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = co + q
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = aX
	aY = aX
	goto E
F:
	cp = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cp - r
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cq + r
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	aj = cr
	goto G
H:
	a1 = aZ - aj
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	a2 = a1
	goto I
J:
	a6 = a3 - a5
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	a7 = a6
	a8 = cs
	goto K
L:
	ba = N
	goto M
N:
	bc = O
	goto O
R:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	P = 0
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	if s < cy {
		C = P
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	if cz < s {
		C = P
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	if v < cA {
		C = P
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	if cB < v {
		C = P
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	if cC != 0 {
		goto ao
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+s<<2)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH+v))))
	C = cI
e:
	n = C
ap:
	if cx != n {
		goto aq
	}
ar:
	bp = 1
	u = u + bp
	v = v + bp
	goto Q
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	bg = 2
	cE = *(*int32)(unsafe.Add(a, uint32(cD+s<<(uint(bg)%32))))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+v<<(uint(bg)%32))))
	n = cF
	goto ap
aq:
	if e != f {
		goto as
	}
	bo = n
at:
	m.StepsLeft = b - 1
	Fn14469(m, e, u, t, bo)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	Q = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	if t < cJ {
		D = Q
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	if cK < t {
		D = Q
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	if u < cL {
		D = Q
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	if cM < u {
		D = Q
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	if cN != 0 {
		goto au
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+t<<2)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+u))))
	D = cT
f:
	w = D
av:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	if ak != 0 {
		goto aw
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f+bf+n<<2)))
	bi = cU
ax:
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	if al != 0 {
		goto ay
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e+bf+w<<2)))
	bj = cV
az:
	if ak != 0 {
		goto aA
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f+be+n<<2)))
	bk = cW
aB:
	if al != 0 {
		goto aC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e+be+w<<2)))
	bl = cX
aD:
	if ak != 0 {
		goto aE
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f+bd+n<<2)))
	bm = cY
aF:
	if al != 0 {
		goto aG
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e+bd+w<<2)))
	bn = cZ
aH:
	m.StepsLeft = b - 1
	c0 = Fn14466(m, e, base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(am, base.F64_convert_i32_s(bi)), base.F64_mul(an, base.F64_convert_i32_s(bj)))), base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(am, base.F64_convert_i32_s(bk)), base.F64_mul(an, base.F64_convert_i32_s(bl)))), base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(am, base.F64_convert_i32_s(bm)), base.F64_mul(an, base.F64_convert_i32_s(bn)))), 0)
	a = m.M
	b = m.StepsLeft
	bo = c0
	goto at
au:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	bh = 2
	cP = *(*int32)(unsafe.Add(a, uint32(cO+t<<(uint(bh)%32))))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+u<<(uint(bh)%32))))
	w = cQ
	goto av
aw:
	bi = int32(uint32(n)>>16) & 255
	goto ax
ay:
	bj = int32(uint32(w)>>16) & 255
	goto az
aA:
	bk = int32(uint32(n)>>8) & 255
	goto aB
aC:
	bl = int32(uint32(w)>>8) & 255
	goto aD
aE:
	bm = n & 255
	goto aF
aG:
	bn = w & 255
	goto aH
}
func Fn14946(m *base.Module, l0 int32, l1 int32) {
	Q := m.StepsLeft
	a := m.M
	var aG, b, R, y, h, aD, z, aH, ak, al, am, an, ao, e, A, S int32
	var B, f, C, T, D, E, ap, aq, ar, as, F, G, H, I, at, au int32
	var av, aw, J, K, L, N, ax, ay, az, O, i, j, c, k, U, l int32
	var g, n, V, o, p, q, r, s, t, u, v, w, x, P, aA, aB int32
	var aE, d, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var aC, aF int32
	aG = m.G0
	b = aG + -64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 0
	for {
		Q--
		if Q < 0 {
			Q = base.StepsOut(m, Q)
		}
		if z != 64 {
			aH = *(*int32)(unsafe.Add(a, uint32(l1+z)))
			*(*int32)(unsafe.Add(a, uint32(z+b))) = aH
			z = z + 4
			continue
		}
		break
		break
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = 3
	A = base.I32_rotl(an+((y^R)&h^R+aD), e)
	S = 7
	B = base.I32_rotl(R+al+(A&(h^y)^y), S)
	f = 11
	C = base.I32_rotl(y+am+(B&(A^h)^h), f)
	T = 19
	D = base.I32_rotl(h+ak+(C&(A^B)^A), T)
	E = base.I32_rotl(ao+A+(D&(B^C)^B), e)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = base.I32_rotl(B+as+(E&(D^C)^C), S)
	G = base.I32_rotl(C+ar+(F&(D^E)^D), f)
	H = base.I32_rotl(D+aq+(G&(F^E)^E), T)
	I = base.I32_rotl(E+ap+(H&(G^F)^F), e)
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	J = base.I32_rotl(F+aw+(I&(G^H)^G), S)
	K = base.I32_rotl(G+av+(J&(H^I)^H), f)
	L = base.I32_rotl(H+au+(K&(J^I)^I), T)
	N = base.I32_rotl(I+at+(L&(J^K)^J), e)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = base.I32_rotl(J+az+(N&(K^L)^K), S)
	i = base.I32_rotl(K+ay+(O&(L^N)^L), f)
	j = base.I32_rotl(L+ax+(i&(N^O)^N), T)
	c = 1518500249
	k = base.I32_rotl(an+N+(j&(i|O)|i&O)+c, e)
	U = 5
	l = base.I32_rotl(O+ao+(k&(i|j)|i&j)+c, U)
	g = 9
	n = base.I32_rotl(i+ap+(l&(k|j)|k&j)+c, g)
	V = 13
	o = base.I32_rotl(j+at+(n&(l|k)|l&k)+c, V)
	p = base.I32_rotl(al+k+(o&(l|n)|l&n)+c, e)
	q = base.I32_rotl(l+as+(p&(o|n)|o&n)+c, U)
	r = base.I32_rotl(n+aw+(q&(o|p)|o&p)+c, g)
	s = base.I32_rotl(o+az+(r&(q|p)|q&p)+c, V)
	t = base.I32_rotl(am+p+(s&(q|r)|q&r)+c, e)
	u = base.I32_rotl(q+ar+(t&(s|r)|s&r)+c, U)
	v = base.I32_rotl(r+av+(u&(s|t)|s&t)+c, g)
	w = base.I32_rotl(s+ay+(v&(u|t)|u&t)+c, V)
	x = base.I32_rotl(ak+t+(w&(u|v)|u&v)+c, e)
	P = base.I32_rotl(u+aq+(x&(w|v)|w&v)+c, U)
	aA = base.I32_rotl(v+au+(P&(w|x)|w&x)+c, g)
	aB = base.I32_rotl(w+ax+(aA&(P|x)|P&x)+c, V)
	aE = aB ^ aA
	d = 1859775393
	W = base.I32_rotl(an+x+(aE^P)+d, e)
	X = base.I32_rotl(P+ap+(W^aE)+d, g)
	Y = base.I32_rotl(aA+ao+(X^(W^aB))+d, f)
	Z = 15
	aa = base.I32_rotl(aB+at+(X^W^Y)+d, Z)
	ab = base.I32_rotl(am+W+(Y^X^aa)+d, e)
	ac = base.I32_rotl(X+av+(Y^aa^ab)+d, g)
	ad = base.I32_rotl(Y+ar+(ac^(aa^ab))+d, f)
	ae = base.I32_rotl(aa+ay+(ac^ab^ad)+d, Z)
	af = base.I32_rotl(al+ab+(ad^ac^ae)+d, e)
	ag = base.I32_rotl(ac+aw+(ad^ae^af)+d, g)
	ah = base.I32_rotl(ad+as+(ag^(ae^af))+d, f)
	ai = base.I32_rotl(ae+az+(ag^af^ah)+d, Z)
	aj = base.I32_rotl(ak+af+(ah^ag^ai)+d, e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD + aj
	aC = base.I32_rotl(ag+au+(ah^ai^aj)+d, g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC + R
	aF = base.I32_rotl(ah+aq+(ai^aj^aC)+d, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y + aF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(ai+ax+(aC^aj^aF)+d, Z) + h
	m.StepsLeft = Q
	return
}
func Fn15155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, d int32
	var aJ, aK, aL, aM, e, aN, aO, f, aP, aQ, aR, aS, aT, g, aU, aV int32
	var h, aW, aX, aY, aZ, a0, i, a1, a2, j, a3, a4, a5, a6, a7, k int32
	var a8, a9, l, ba, n, bb, bc, bd, be, o, bf, bg, p, bh, bi, bj int32
	var bk, bl, q, bm, bn, r, bo, s, bp, bq, br, bs, t, bt, bu, u int32
	var bv, v, bw, bx, w, by, bz, bA, x, bB, bC int32
	_, _, _, _, _, _, _, _ = aJ, aQ, aX, a4, bb, bi, bp, bw
	y = m.G0
	c = y - 336
	m.G0 = c
	m.StepsLeft = a - 1
	Fn4539(m, 13708096, 35, 0, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8879194, 11353012)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8869106, 11352960)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8867055, 11352908)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8888843, 11353392)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8872330, 11353496)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8860868, 11353444)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8869544, 11353548)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8872429, 11353704)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8864435, 11353652)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8881505, 11353600)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8872577, 11355364)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8864659, 11355416)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8871565, 11355468)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8882012, 11355520)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8857461, 11355572)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8893457, 11355624)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8860667, 11355676)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8893852, 11355728)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8597610, 11356256)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8878075, 11380992)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8878141, 11381044)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8878119, 11381096)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8874047, 11381148)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8874113, 11381200)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8874091, 11381252)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8416345, 11381304)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8860464, 11381304)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8421764, 11405952)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8548924, 11406004)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8880721, 11406056)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8880753, 11409184)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8768768, 11409236)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8765147, 11409288)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8880861, 11409340)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8880795, 11409392)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8871959, 11409444)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8871867, 11409496)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8459149, 11409548)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8777199, 11409600)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8765124, 11409652)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8635968, 11409704)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8880741, 11409756)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8871836, 11409808)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8876272, 11409860)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8857372, 11409912)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8878086, 11410176)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8878152, 11410272)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8878130, 11410324)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8878108, 11410376)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8878097, 11410428)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8874058, 11410480)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8874124, 11410532)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8874102, 11410584)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8874080, 11410636)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8874069, 11410688)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8868863, 11410740)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8868907, 11410792)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8868896, 11410844)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8868885, 11410896)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15122(m, 8868874, 11410948)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = 1
	m.StepsLeft = a - 1
	aJ = Fn401(m, 8830190, 9, d, d, l1)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	aM = Fn4536(m, aL, 8764607, 9)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, uint32(aM)))
	aN = *(*int32)(unsafe.Add(b, _consts[92]))
	aO = *(*int32)(unsafe.Add(b, uint32(aN)+328))
	f = 0
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	aQ = Fn250(m, e+32, aO, f, base.B2i32(aP != 2), 3, f)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	aT = Fn4536(m, aS, 8676901, 14)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, uint32(aT)))
	aU = *(*int32)(unsafe.Add(b, _consts[92]))
	aV = *(*int32)(unsafe.Add(b, uint32(aU)+328))
	h = 0
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	aX = Fn250(m, g+32, aV, h, base.B2i32(aW != 2), 3, h)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	a0 = Fn4536(m, aZ, 8445678, 9)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(b, _consts[92]))
	a2 = *(*int32)(unsafe.Add(b, uint32(a1)+328))
	j = 0
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	a4 = Fn250(m, i+32, a2, j, base.B2i32(a3 != 2), 3, j)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	a7 = Fn4536(m, a6, 8879159, 11)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(b, _consts[92]))
	a9 = *(*int32)(unsafe.Add(b, uint32(a8)+328))
	l = 0
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	n = 2
	m.StepsLeft = a - 1
	bb = Fn250(m, k+32, a9, l, base.B2i32(ba != n), n, l)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	be = Fn4536(m, bd, 8486447, 11)
	b = m.M
	a = m.StepsLeft
	o = *(*int32)(unsafe.Add(b, uint32(be)))
	bf = *(*int32)(unsafe.Add(b, _consts[92]))
	bg = *(*int32)(unsafe.Add(b, uint32(bf)+328))
	p = 0
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	bi = Fn250(m, o+32, bg, p, base.B2i32(bh != 2), 1, p)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	bl = Fn4536(m, bk, 8486447, 11)
	b = m.M
	a = m.StepsLeft
	q = *(*int32)(unsafe.Add(b, uint32(bl)))
	bm = *(*int32)(unsafe.Add(b, _consts[92]))
	bn = *(*int32)(unsafe.Add(b, uint32(bm)+328))
	r = 0
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	s = 2
	m.StepsLeft = a - 1
	bp = Fn250(m, q+32, bn, r, base.B2i32(bo != s), s, r)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	bs = Fn4536(m, br, 8635641, 9)
	b = m.M
	a = m.StepsLeft
	t = *(*int32)(unsafe.Add(b, uint32(bs)))
	bt = *(*int32)(unsafe.Add(b, _consts[92]))
	bu = *(*int32)(unsafe.Add(b, uint32(bt)+328))
	u = 0
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	v = 2
	m.StepsLeft = a - 1
	bw = Fn250(m, t+32, bu, u, base.B2i32(bv != v), v, u)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	w = c + 4
	base.MemoryFill(m, w, int32(0), int32(332))
	by = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, 8419598, 11, 1)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+324)) = 11412928
	*(*int32)(unsafe.Add(b, uint32(c)+244)) = 10620308
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = bz
	m.StepsLeft = a - 1
	x = Fn763(m, w, 0, 32)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB == 0 {
		*(*int32)(unsafe.Add(b, _consts[94])) = x
		*(*int32)(unsafe.Add(b, uint32(x)+252)) = 9821
		bC = 13708144
		base.MemoryCopy(m, bC, int32(10620308), int32(104))
		*(*int32)(unsafe.Add(b, _consts[95])) = 9822
		*(*int32)(unsafe.Add(b, _consts[96])) = 9823
		*(*int32)(unsafe.Add(b, _consts[97])) = 16
		m.G0 = c + 336
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn15257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, c, aw, ax, ay, az, v, aA, U, V, g, h, w, d, W, aB int32
	var i, x, y, aC, X, Y, Z, z, aD, aa, ab, A, B, ac, ad, aE int32
	var aF, aG, aH, C, aI, aJ, aK, aL, j, k, l, n, ae, aM, aN, aO int32
	var D, f, E, af, ag, F, ah, o, G, ai, H, aP, aQ, p, aR, aS int32
	var q, aj, I, ak, r, al, J, am, K, aT, L, an, N, ao, s, ap int32
	var O, aq, P, aU, e, ar, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, Q, a6, a7, R, a8, a9, ba, bb, bc, bd, be, t, bf, bg, bh int32
	var as, bi, bj, bk, S, at, bl, bm, bn, bo, au, bp, bq, br, u, bs int32
	var bt, T int32
	av = m.G0
	c = av - 16
	m.G0 = c
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	m.StepsLeft = b - 1
	ay = Fn15192(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v&65280 != 0 {
		goto p
	}
	U = 0
	V = 0
q:
	g = l0
	h = l1
	w = V
	d = U
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto r
	}
	if base.B2i32(base.B2i32(d == 230)|base.B2i32(uint32(d-12363) < 9)|(base.B2i32(d == 12791)|base.B2i32(uint32(d-596) < 150)) == 0)&base.B2i32(29 < uint32(d-12459)) != 0 {
		j = g
		k = h
		goto e
	}
	i = 0
	x = 11774080
	y = 256
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == -25 {
		j = g
		k = h
		goto e
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if aC == d {
		goto t
	}
	i = i - 1
	x = x + 4
	y = y + 256
	goto s
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
u:
	U = aA
	V = 1
	goto q
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v & 255
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(v)>>6)&67108860)+uint32(_consts[98]))))
	goto u
f:
	af = E & 65535
	if af|base.B2i32(12287 < uint32(d-7680)) != 0 {
		q = af
		goto g
	}
	ag = 0
	F = 409
	ah = ag
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = ah
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F <= o {
		goto x
	}
	G = o + (F - 1)
	ai = 1
	H = G >> (uint(ai) % 32)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(G&2147483646<<(uint(ai)%32))+uint32(_consts[99]))))
	if uint32(d) < uint32(aP) {
		goto y
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1|2)+uint32(_consts[99]))))
	if uint32(d&65535) <= uint32(aQ) {
		p = H
		goto l
	}
	o = H + 1
	goto w
e:
	l = 11798096
	n = -20
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(d) < uint32(ae) {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(aM) < uint32(d) {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN+(d-ae)<<1))))
	D = j
	f = k
	E = aO
	goto f
c:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aL
	goto b
B:
	if l3 == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aG = Fn15192(m, l2, c+12, c+8, 3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = 66
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(aI)
	aJ = 10267
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 3
	goto c
r:
	if h == 0 {
		goto B
	}
	W = 1
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	g = g + 4
	h = h - W
	w = W
	d = aB
	goto k
C:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aE | y
	goto c
t:
	if h == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = 2
	z = (base.B2i32(d == 596)|base.B2i32(d == 652)|base.B2i32(uint32(d-601) < uint32(Z)))&base.B2i32(Y == 769) - i
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(z<<(uint(Z)%32))+uint32(_consts[101]))))
	if Y == aD {
		goto E
	}
	aa = z
F:
	A = g
	B = h
	ac = aa<<1 + 11798032
G:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if ad != 0 {
		D = A
		f = B
		E = ad
		goto f
	}
	j = A
	k = B
	goto e
E:
	ab = 1
	A = g + 4
	B = h - ab
	ac = z<<(uint(ab)%32) + 11774016
	goto G
D:
	X = 0
	if l3 == X {
		goto C
	}
	aa = X - i
	goto F
A:
	D = j
	f = k
	E = 0
	goto f
m:
	l = l + 8
	n = n + 4
	goto z
g:
	if base.B2i32(42663 < uint32(d-131083))|q == 0 {
		goto H
	}
	L = q
I:
	if L != 0 {
		e = L
		goto d
	}
J:
	switch d - 65093 {
	case 0:
		t = 9022
		goto h
	case 1:
		goto K
	default:
	}
	an = 0
	if 191 < uint32(d-63773) {
		e = an
		goto d
	}
	N = 7
	ao = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ao
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N <= s {
		goto N
	}
	ap = s + (N - 1)
	O = int32(uint32(ap) >> 1)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap&-2)+uint32(_consts[102]))))
	if d < aq {
		goto O
	}
	if uint32(d) <= uint32(aq) {
		P = O
		goto n
	}
	s = O + 1
	goto M
P:
	if p < 0 {
		q = ag
		goto g
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[103]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[99]))))
	q = d + aR - aS
	goto g
l:
	goto P
x:
	p = -1
	goto l
y:
	F = H
	ah = o
	goto v
i:
	g = D
	h = f
	w = 0
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	goto i
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm != 3 {
		goto R
	}
	m.StepsLeft = b - 1
	bp = Fn15192(m, l2, c+12, c+8, f+2)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = br
S:
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(e)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>7)&510)+uint32(_consts[104]))))
	bt = bs + 33
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bt)
	T = u + 2
	goto j
h:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf != 2 {
		goto T
	}
	m.StepsLeft = b - 1
	bi = Fn15192(m, l2, c+12, c+8, f+2)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = bk
U:
	at = 8
	bl = t<<(uint(at)%32) | int32(uint32(t&65280)>>(uint(at)%32))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(bl)
	T = S + 2
	goto j
d:
	ar = 0
	if base.B2i32(d == ar)|e == ar {
		goto V
	}
	if uint32(e) <= 127 {
		goto W
	}
	if uint32(e) <= 255 {
		goto X
	}
	if 32511 < uint32(e) {
		goto Q
	}
	t = e
	goto h
H:
	aj = d - 131072
	I = 303
	ak = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ak
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I <= r {
		goto aa
	}
	al = r + (I - 1)
	J = int32(uint32(al) >> 1)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al&-2)+uint32(_consts[105]))))
	if aj < am {
		goto ab
	}
	if uint32(aj) <= uint32(am) {
		K = J
		goto o
	}
	r = J + 1
	goto Z
ac:
	if K < 0 {
		goto J
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[106]))))
	L = aT
	goto I
o:
	goto ac
aa:
	K = -1
	goto o
ab:
	I = J
	ak = r
	goto Y
K:
	t = 9021
	goto h
ad:
	if P < 0 {
		e = an
		goto d
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[107]))))
	e = aU
	goto d
n:
	goto ad
N:
	P = -1
	goto n
O:
	N = O
	ao = s
	goto L
V:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aW
	m.StepsLeft = b - 1
	Fn15439(m, d, 9923, l2)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	m.StepsLeft = b - 1
	a0 = Fn15192(m, l2, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto i
	}
	goto b
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	a4 = Fn15192(m, l2, c+12, c+8, f+4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = 66
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(a6)
	a7 = 10267
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	R = Q + 3
af:
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(e)
	T = R + 1
	goto j
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = a3
	goto af
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a9
	m.StepsLeft = b - 1
	Fn15439(m, d, 9923, l2)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bc
	m.StepsLeft = b - 1
	bd = Fn15192(m, l2, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto i
	}
	goto b
T:
	m.StepsLeft = b - 1
	bg = Fn15192(m, l2, c+12, c+8, f+6)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(as))) = 1361585179
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	S = as + 4
	goto U
R:
	m.StepsLeft = b - 1
	bn = Fn15192(m, l2, c+12, c+8, f+6)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(au))) = 1344807963
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	u = au + 4
	goto S
}
func Fn15304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, d, ag, ah, ai, aj, j, g, q, F, b, G, ak, al, am, an int32
	var ao, ap, aq, ar, H, as, k, r, s, t, u, I, at, au, f, J int32
	var v, K, l, L, w, N, x, av, aw, ax, O, P, Q, R, S, T int32
	var U, V, e, y, W, n, z, X, A, ay, az, B, aA, o, aB, C int32
	var Y, aC, aD, aE, h, aF, D, Z, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aa, i, aQ, aR, ab, ac, aS, E, aT, aU, ad, ae, p int32
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	m.StepsLeft = c - 1
	ai = Fn15192(m, l2, d+12, d+8, l1)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai != 0 {
		goto d
	}
	j = l0
	g = l1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g != 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ax
d:
	m.G0 = d + 16
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	j = F
	g = q
	goto g
a:
	if base.B2i32(65407 < uint32(b-128))|e == 0 {
		goto o
	}
	h = b - 65536
	if uint32(h) <= 1048575 {
		goto p
	}
	if e != 0 {
		goto q
	}
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aK
	m.StepsLeft = c - 1
	Fn15439(m, b, 9943, l2)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aN
	m.StepsLeft = c - 1
	aO = Fn15192(m, l2, d+12, d+8, q)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if aO == 0 {
		j = F
		g = q
		goto g
	}
	goto d
f:
	e = 0
	goto a
s:
	if uint32(b) <= 58565 {
		goto t
	}
	Q = b + 6970
	R = 65535
	S = 96
	T = base.I32_div_u_s(Q&R, S)
	U = (Q - T*S) & R
	if 62 < uint32(U) {
		goto u
	}
	V = 64
v:
	e = T<<8 + (V + U) + 41216
	goto a
n:
	q = g - 1
	F = j + 4
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b == 0 {
		goto w
	}
	if uint32(b) <= 1105 {
		goto x
	}
	if uint32(b+-8192) <= 1602 {
		goto y
	}
	if uint32(b-12288) <= 981 {
		goto z
	}
	if uint32(b-19968) <= 20991 {
		goto A
	}
	if uint32(b-63744) <= 302 {
		goto B
	}
	if uint32(b-65072) <= 31 {
		goto C
	}
	if uint32(b-65104) <= 31 {
		goto D
	}
	if uint32(b-65280) <= 254 {
		goto E
	}
	k = b - 57344
	if 2148 < uint32(k) {
		goto h
	}
	if uint32(b) < 59238 {
		goto s
	}
	r = 32
	s = 0
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(r) <= uint32(s) {
		goto h
	}
	t = int32(uint32(r+s) >> 1)
	u = t * 6
	I = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[108]))))
	if uint32(b) < uint32(I) {
		goto F
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[109]))))
	if uint32(at) < uint32(b&65535) {
		goto G
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[110]))))
	f = au + (b - I)
b:
	if f != 0 {
		e = f
		goto a
	}
h:
	if 7981 < uint32(b-11905) {
		goto f
	}
	J = 0
	v = 79
	K = J
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = K
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if v <= l {
		goto J
	}
	L = l + (v - 1)
	w = int32(uint32(L) >> 1)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L&-2)+uint32(_consts[111]))))
	if b < N {
		goto K
	}
	if uint32(b) <= uint32(N) {
		x = w
		goto j
	}
	l = w + 1
	goto I
w:
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ak)
	p = G + 1
	goto e
x:
	if b != 505 {
		al = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[112]))))
		f = al
		goto b
	}
	e = 43199
	goto a
y:
	if b != 8364 {
		am = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[113]))))
		f = am
		goto b
	}
	e = 41699
	goto a
z:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[114]))))
	f = an
	goto b
A:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[115]))))
	f = ao
	goto b
B:
	if b == 63788 {
		goto L
	}
	if b != 63985 {
		goto M
	}
	e = 64928
	goto a
L:
	e = 64924
	goto a
N:
	if 29 < uint32(b-64012) {
		goto f
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[116]))))
	f = ap
	goto b
M:
	if b != 63893 {
		goto O
	}
	e = 64926
	goto a
P:
	e = 64927
	goto a
O:
	if b == 63975 {
		goto P
	}
	if b != 63865 {
		goto N
	}
	e = 64925
	goto a
C:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[117]))))
	f = aq
	goto b
D:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[117]))))
	f = ar
	goto b
E:
	H = b & 255
	if H == 4 {
		goto Q
	}
	if H == 94 {
		goto R
	}
	if uint32(b-65281) <= 92 {
		goto S
	}
	if 5 < uint32(b-65504) {
		goto f
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[118]))))
	f = as
	goto b
Q:
	e = 41447
	goto a
R:
	e = 41387
	goto a
S:
	e = b - 23392
	goto a
F:
	r = t
	goto i
G:
	s = t + 1
	goto i
T:
	if x < 0 {
		e = J
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[119]))))
	e = av
	goto a
j:
	goto T
J:
	x = -1
	goto j
K:
	v = w
	K = l
	goto H
t:
	O = base.I32_div_u_s(k&65535, int32(94))
	if uint32(k) < 564 {
		goto U
	}
	P = 242
V:
	e = (O+P)<<8 | (k-O*94+161)&65535
	goto a
U:
	P = 170
	goto V
u:
	V = 65
	goto v
k:
	m.StepsLeft = c - 1
	aT = Fn15192(m, l2, d+12, d+8, g+3)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = 16711935
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.I32_rotr(E, int32(24))&ae | base.I32_rotr(E&ae, int32(8))
	p = ad + 4
	goto e
l:
	if 16777216 <= uint32(i) {
		E = i
		goto k
	}
	m.StepsLeft = c - 1
	aQ = Fn15192(m, l2, d+12, d+8, g+1)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = 8
	aS = i<<(uint(ac)%32) | int32(uint32(i&65280)>>(uint(ac)%32))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aS)
	p = ab + 2
	goto e
q:
	if 127 < uint32(e) {
		i = e
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(e)
	p = aa + 1
	goto e
o:
	y = 206
	W = 0
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = W
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y <= n {
		goto Y
	}
	z = n + (y - 1)
	X = 1
	A = z >> (uint(X) % 32)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(z&2147483646<<(uint(X)%32))+uint32(_consts[120]))))
	if uint32(b) < uint32(ay) {
		goto Z
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1|2)+uint32(_consts[120]))))
	if uint32(b&65535) <= uint32(az) {
		B = A
		goto m
	}
	n = A + 1
	goto X
aa:
	if B < 0 {
		goto r
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[121]))))
	o = b - aA
	aB = base.I32_div_u_s(o, int32(12600))
	C = 10
	Y = base.I32_div_u_s(o, C)
	aC = base.I32_rem_u_s(Y, int32(126))
	aD = base.I32_div_u_s(o, int32(1260))
	aE = base.I32_rem_u_s(aD, C)
	i = aB<<24 + (aC<<8 + (o - Y*C) + 33024 | aE<<16) - 2127560656
	goto l
m:
	goto aa
Y:
	B = -1
	goto m
Z:
	y = A
	W = n
	goto W
p:
	aF = base.I32_div_u_s(h, int32(12600))
	D = 10
	Z = base.I32_div_u_s(h, D)
	aG = base.I32_rem_u_s(Z, int32(126))
	aH = base.I32_div_u_s(h, int32(1260))
	aI = base.I32_rem_u_s(aH&65535, D)
	E = aF<<24 - 1879048192 | (aG<<8 + (h - Z*D) + 33024 | aI<<16) | 3145776
	goto k
}
func Fn15551(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aR, c, ai, aS, O, aT, aU, aj, ak, aV, P, al, am, aW, aX int32
	var Q, an, ao, ap, aY, B, C, D, E, aZ, a0, F, w, a1, q, a2 int32
	var aq, G, ar, a3, as, at, x, R, a4, a5, a6, au, av, n, S, r int32
	var a7, a8, a9, ba, aw, ax, H, d, i, I, bb, ay, az, s, bc, aA int32
	var f, j, T, aB, aC, U, V, W, J, X, Y, Z, aD, o, bd, aa int32
	var be, bf, bg, aE, aF, h, ab, ac, g, K, L, bh, aG, p, bi, ad int32
	var bj, bk, aH, bl, aI, aJ, aK, aL, t, y, k, e, ae, aM, z, bm int32
	var af, aN, ag, ah, u, v, bn, bo, aO, bp, N, aP, l, bq, br, bs int32
	var bt, bu, aQ, bv int32
	var bw int64
	A = 0
	aR = m.G0
	c = aR - 1072
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai&-2 != 2 {
		goto m
	}
	O = l0 + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 6 {
		goto n
	}
	aj = 1
	m.StepsLeft = b - 1
	ak = Fn690(m, O, aj)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ak != 0 {
		P = ak
		goto h
	}
	B = O
	C = aj
	D = 9
	E = 4
f:
	m.StepsLeft = b - 1
	Fn673(m, D, C, 0, E, B)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	m.G0 = c + 1072
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	w = Fn15492(m, F, 3)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	q = Fn15550(m, aX, c+4)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P + 16
	G = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bw = *(*int64)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	ar = Fn5014(m, G+17)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(bw, int64(32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	as = ar + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G + as
	at = G
	x = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at != 0 {
		goto p
	}
	N = c + 8
	aP = 0
	l = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bq - l - 16
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(aP)
	if w != 12087632 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if bs == 4 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bt | 512
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	bu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bu&64 != 0 {
		goto q
	}
	aQ = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	m.StepsLeft = b - 1
	Fn4966(m, q)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto g
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	F = a0
	goto e
m:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		B = A
		C = A
		D = 1
		E = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
h:
	al = l0 - -64
	am = 9
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aW != 7 {
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	if ai == 2 {
		F = A
		goto e
	}
	Q = l0 + 80
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if an == 6 {
		goto s
	}
	if an == 1 {
		F = A
		goto e
	}
	ao = 3
	m.StepsLeft = b - 1
	ap = Fn690(m, Q, ao)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ap != 0 {
		F = ap
		goto e
	}
	B = Q
	C = ao
	D = am
	E = 5
	goto f
n:
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aU
	goto h
t:
	B = al
	C = 2
	D = am
	E = 6
	goto f
p:
	R = c + 560
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+40, c+36, R+x<<2, 127-x, c+44)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	au = a5 + x
	av = au << 2
	n = av + R
	*(*int32)(unsafe.Add(a, uint32(n))) = 38
	if x != 0 {
		goto u
	}
	S = -4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = S + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(S+c+564)))
	if a7 != 38 {
		S = r
		goto v
	}
	if av == r {
		goto w
	}
	if r != 0 {
		goto x
	}
y:
	aw = r
	ax = c + 560 + r
z:
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d = ax
	i = aw
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = c + 48 + i
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bb == 35 {
		goto B
	}
	aJ = 0
	aK = d + 4
	if base.B2i32(H == aJ)|base.B2i32(aK != n) == aJ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 38
	aL = aK
D:
	k = 4
	e = aL
b:
	ae = -4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	z = ae + aM
	bm = *(*int32)(unsafe.Add(a, uint32(ae+e+aM)))
	if bm != 38 {
		ae = z
		goto E
	}
	af = k + i
	aN = z + e
	if uint32(aN) <= uint32(e) {
		goto F
	}
	if z != 0 {
		goto G
	}
H:
	ag = aN
	ah = z + af
I:
	if uint32(ag) < uint32(n) {
		d = ag
		i = ah
		goto A
	}
	u = 0
	v = ah
c:
	bn = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32, int32, int32, int32))(m, c+48, v>>2, c+8, base.B2i32(H == 0))
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aO = u
J:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	at = bp
	x = aO
	goto o
u:
	aw = 0
	ax = R
	goto z
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32, int32, int32))(m, c+560, au, c+8, base.B2i32(a8 == 0))
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aO = 0
	goto J
x:
	base.MemoryCopy(m, c+48, c+560, r)
	goto y
d:
	base.MemoryCopy(m, I, d, t)
	k = t
	e = y
	goto b
K:
	if f == 0 {
		k = f
		e = j
		goto b
	}
	t = f
	y = j
	goto d
L:
	if g != 0 {
		t = g
		y = h
		goto d
	}
	k = g
	e = h
	goto b
B:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ay != 120 {
		goto M
	}
	aA = 12
	f = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = f + d
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = 0
	if base.B2i32(base.B2i32(uint32(T-48) < 10)|base.B2i32(uint32(T-97) < 6) == aB)&base.B2i32(5 < uint32(T-65)) == aB {
		goto O
	}
	aC = 0
	if base.B2i32(H == aC)|base.B2i32(j != n) == aC {
		goto P
	}
Q:
	if uint32(f>>2-12) < 4294967288 {
		goto K
	}
	W = 0
	J = d + aA
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) < uint32(j) {
		goto S
	}
	aD = q + aq<<2
	o = q
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(aD) {
		goto U
	}
V:
	if uint32(o) < uint32(aD) {
		goto W
	}
	if f != 0 {
		t = f
		y = j
		goto d
	}
	k = f
	e = j
	goto b
X:
	aF = 0
	h = s + d + 8
	if base.B2i32(H == aF)|base.B2i32(h != n) == aF {
		goto Y
	}
Z:
	g = s + 8
	if uint32(g>>2-13) < 4294967286 {
		goto L
	}
	K = 0
	L = d + 8
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) < uint32(h) {
		goto ab
	}
	aG = q + aq<<2
	p = q
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) < uint32(aG) {
		goto ad
	}
ae:
	if uint32(p) < uint32(aG) {
		goto af
	}
	if g != 0 {
		t = g
		y = h
		goto d
	}
	k = g
	e = h
	goto b
M:
	az = ay
	s = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32(az-48) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s+d+12)))
	az = bc
	s = s + 4
	goto ag
O:
	f = f + 4
	goto N
ah:
	if U == 0 {
		u = V
		v = i
		goto c
	}
	base.MemoryCopy(m, c+560, d, U)
	u = V
	v = i
	goto c
P:
	U = n - d
	V = U >> 2
	if V < 12 {
		goto ah
	}
	goto Q
S:
	X = W << 4
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(Y) <= 57 {
		Z = X - 48
		goto j
	}
	if 97 <= uint32(Y) {
		Z = X - 87
		goto j
	}
	Z = X - 55
j:
	W = Z + Y
	J = J + 4
	goto R
k:
	o = o + 16
	goto T
U:
	bd = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aa = W - bd
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aa) < uint32(be) {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if uint32(bf) < uint32(aa) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa
	goto V
W:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg == 59 {
		goto ai
	}
	aE = 0
aj:
	aL = d + aE + f
	goto D
ai:
	aE = 4
	goto aj
ak:
	if ab == 0 {
		u = ac
		v = i
		goto c
	}
	base.MemoryCopy(m, c+560, d, ab)
	u = ac
	v = i
	goto c
Y:
	ab = n - d
	ac = ab >> 2
	if ac < 13 {
		goto ak
	}
	goto Z
al:
	if g != 0 {
		t = g
		y = h
		goto d
	}
	k = g
	e = h
	goto b
ab:
	if 429496729 < uint32(K) {
		goto al
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	K = bh + K*10 - 48
	L = L + 4
	goto aa
l:
	p = p + 16
	goto ac
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ad = K - bi
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ad) < uint32(bj) {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if uint32(bk) < uint32(ad) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad
	goto ae
af:
	aH = 4
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if bl == 59 {
		goto am
	}
	aI = 0
an:
	k = aH
	e = d + aI + s + 8
	goto b
am:
	aI = aH
	goto an
C:
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 38
	u = 1
	v = i
	goto c
F:
	ag = e
	ah = af
	goto I
G:
	base.MemoryCopy(m, c+48+af, e, z)
	goto H
q:
	aQ = 6
	goto r
}
func Fn16141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, c, ah, ai, l, aV, aW, e, aX, aY, g, aZ, a0, aj, a1, a2 int32
	var a3, a4, a5, a6, d, ak, A, al, am, n, B, C, D, a7, E, F int32
	var G, an, ao, ap, H, aq, I, a8, ar, as, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, at, h, bi, bj, au, bk, av, o, i, bl, aw, ax, j int32
	var f, bm, r, bn, bo, bp, ay, bq, az, br, aA, aB, s, bs, bt, t int32
	var u, bu, bv, bw, bx, by, bz, bA, v, w, J, bB, K, L, bC, N int32
	var O, P, aC, aD, aE, Q, aF, R, aG, bD, bE, bF, bG, bH, p, bI int32
	var bJ, aH, bK, bL, aI, bM, bN, S, aJ, T, U, V, x, aK, W, X int32
	var bO, bP, q, bQ, bR, aL, bS, aM, bT, bU, aN, bV, bW, bX, bY, bZ int32
	var Y, b0, b1, b2, b3, b4, b5, b6, b7, b8, Z, b9, ca, cb, y, aO int32
	var cc, aP, cd, ce, aa, aQ, ab, ac, ad, z, aR, ae, af, cf, cg, aS int32
	var ch, ci, cj, ck, cl, ag, aT, k int32
	_, _, _, _ = a9, bT, ch, ck
	aU = m.G0
	c = aU - 32
	m.G0 = c
	if l2 != 0 {
		goto u
	}
	ah = 24
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+ah)))
	if ai != 0 {
		e = ai
		goto k
	}
	m.StepsLeft = b - 1
	l = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4539(m, l, 13, 10642, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if l2 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l
	e = l
k:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aX == 10 {
		goto x
	}
	g = l0
y:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+52)))
	switch aZ - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	case 4:
		goto B
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l2 == 0 {
		goto C
	}
	if d == 0 {
		goto D
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bg == 58 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = bh + 1
	m.StepsLeft = b - 1
	h = Fn5014(m, at&-8+24)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 58
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = bk + 1
	if av != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	j = h
l:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if bm != 0 {
		goto c
	}
	if j == 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = 0
	w = bz
	J = bA
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto I
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if bB != 0 {
		goto J
	}
	aG = v
K:
	v = aG
	w = w + (by<<1&8 ^ 24)
	J = J - 1
	goto H
u:
	ah = 16
	goto v
a:
	m.StepsLeft = b
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l
	e = l
	goto k
x:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aY + 8
	goto y
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
g:
	k = 0
	goto d
B:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a5 != 4 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4699(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
z:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a3&254 != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4694(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < a0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if base.B2i32(aj == 1)|base.B2i32(aj == 6) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	a1 = Fn4703(m, g)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto b
	}
	goto g
e:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aT
	k = aT
	goto d
c:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	if aI == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, 6)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if base.B2i32(S == 0)|base.B2i32(S != aJ) != 0 {
		W = S
		X = aJ
		goto n
	}
	T = l1 + 9
	U = 8894990
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if x == 0 {
		W = x
		X = V
		goto n
	}
	aK = 1
	if x == V {
		T = T + aK
		U = U + aK
		goto L
	}
	W = x
	X = V
n:
	if W-X != 0 {
		goto M
	}
N:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q == 0 {
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bQ&64 != 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = bR - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4966(m, q)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	i = Fn5014(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aw = i + 16
	if o != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(o+aw))) = uint8(ax)
	if l2 == ax {
		goto c
	}
	j = i
	goto l
C:
	if d == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ak == 0 {
		goto f
	}
	A = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if A < al {
		goto Q
	}
	am = A
R:
	n = A
	B = ak
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != am {
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = a8
U:
	if ar != -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	as = 0
	m.StepsLeft = b - 1
	a9 = Fn4480(m, c+16, as, 8712765, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn16196(m, bb, l1, 8894589, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4966(m, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	k = as
	goto d
Q:
	am = al
	goto R
T:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if d != C {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	ar = n
	goto U
o:
	n = n + 1
	B = B + 12
	goto S
V:
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != a7 {
		goto o
	}
	E = 0
	if D == E {
		I = E
		goto p
	}
	F = C + 16
	G = d + 16
	an = D
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ao == ap {
		goto Y
	}
	I = ao - ap
p:
	if I != 0 {
		goto o
	}
	goto W
Y:
	H = 1
	aq = an - H
	if aq != 0 {
		F = F + H
		G = G + H
		an = aq
		goto X
	}
	I = E
	goto p
D:
	j = 0
	goto l
E:
	base.MemoryCopy(m, h+17, au+16, av)
	goto F
O:
	base.MemoryCopy(m, aw, d+16, o)
	goto P
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	goto c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		goto g
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bI&64 != 0 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4966(m, p)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto e
G:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bn&4 != 0 {
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = az + (br|r)<<2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == -1 {
		goto i
	}
	s = aB + az
	bs = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if r == bs {
		goto ac
	}
ad:
	aA = s + 12
	goto ab
ae:
	if t != 0 {
		goto af
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	Fn16196(m, bw, l1, 8876605, 8738687)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto h
j:
	goto ae
i:
	t = 0
	goto j
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(bo) <= uint32(r) {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = bp + r<<4
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if bq != 0 {
		t = ay
		goto j
	}
	goto i
ac:
	bt = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bt == 0 {
		t = s
		goto j
	}
	goto ad
af:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bu&64 == 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	goto c
ag:
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bv + 1
	goto ah
I:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	Fn16196(m, bG, l1, 8876605, 8738687)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto h
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bD < 0 {
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	Fn16196(m, bE, l1, 8890794, 8751692)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto h
q:
	goto ai
J:
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if K == j {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if L == bC {
		goto aj
	}
ak:
	aG = v + 1
	goto K
aj:
	N = 0
	if L == N {
		R = N
		goto r
	}
	O = K + 16
	P = j + 16
	aC = L
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aD == aE {
		goto am
	}
	R = aD - aE
r:
	if R == 0 {
		goto q
	}
	goto ak
am:
	Q = 1
	aF = aC - Q
	if aF != 0 {
		O = O + Q
		P = P + Q
		aC = aF
		goto al
	}
	R = N
	goto r
m:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 <= aM {
		goto an
	}
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aN != 0 {
		goto ap
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b4&128 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	b7 = Fn4994(m)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Z = b7
ar:
	base.MemoryCopy(m, Z, l0, int32(64))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	m.StepsLeft = b - 1
	b9 = Fn4588(m, e, b3, c+16)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b9)))
	y = cb
as:
	aO = 1
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if aP == 0 {
		k = aO
		goto d
	}
	m.StepsLeft = b - 1
	cd = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, l1, y, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		k = aO
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if base.B2i32(aa == 0)|base.B2i32(aa != aQ) != 0 {
		ae = aa
		af = aQ
		goto s
	}
	ab = l1 + 9
	ac = 8894990
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if z == 0 {
		ae = z
		af = ad
		goto s
	}
	aR = 1
	if z == ad {
		ab = ab + aR
		ac = ac + aR
		goto at
	}
	ae = z
	af = ad
s:
	if ae-af != 0 {
		goto au
	}
av:
	aS = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if aS != 0 {
		goto aw
	}
	cj = *(*int32)(unsafe.Add(a, uint32(y)+32))
	m.StepsLeft = b - 1
	ck = Fn4597(m, e, cj)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
t:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag
	k = ag
	goto d
M:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	Fn16197(m, bO, l1)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto N
an:
	m.StepsLeft = b - 1
	bT = Fn4597(m, e, aM)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto ao
ap:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bV&128 != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	bY = Fn4994(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Y = bY
ay:
	base.MemoryCopy(m, Y, l0, int32(64))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	m.StepsLeft = b - 1
	b0 = Fn4572(m, e, aN, c+16)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	y = b2
	goto as
ax:
	m.StepsLeft = b - 1
	bW = Fn4964(m, 64)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Y = bW
	goto ay
aq:
	m.StepsLeft = b - 1
	b5 = Fn4964(m, 64)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Z = b5
	goto ar
au:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	Fn16197(m, cf, l1)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto av
aw:
	m.StepsLeft = b - 1
	ch = Fn4594(m, e, aS)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn16265(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bo, bp, bq, L, N, br, bs, bt, bu, bv, o, O, P, bw, bx, by int32
	var bz, p, q, Q, j, r, k, s, R, S, l, t, bA, bB, u, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, v int32
	var w, x, y, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var c, aw, ax, d, ay, az, aA, aB, aC, aD, aE, e, aF, aG, f, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, z, A, B, aZ, a0, a1, a2, a3, a4, a5, a6, C, D, E, a7 int32
	var a8, a9, ba, bb, bc, bd, F, G, H, be, bf, bg, bh, bi, bj, I int32
	var J, K, bk, bl, n, g, bm, bn, bC, bD, bE int32
	var bF, bG, bH, bI, h, i int64
	_, _, _ = bx, bA, bC
	bo = *(*int32)(unsafe.Add(a, _consts[124]))
	if bo == 0 {
		goto d
	}
e:
	L = 0
	if l1 != 0 {
		goto f
	}
	N = L
g:
	if N != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = 0
i:
	m.StepsLeft = b
	return
h:
	br = *(*int32)(unsafe.Add(a, _consts[125]))
	if br != 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, _consts[124]))
	if bt != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bu = Fn16243(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, _consts[135])) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, _consts[125])) = bG
k:
	h = 0
	*(*int64)(unsafe.Add(a, _consts[127])) = h
	*(*int64)(unsafe.Add(a, _consts[137])) = h
	*(*int64)(unsafe.Add(a, _consts[129])) = h
	*(*int64)(unsafe.Add(a, _consts[134])) = h
	*(*int64)(unsafe.Add(a, _consts[128])) = h
	O = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = O
	p = O
c:
	*(*int32)(unsafe.Add(a, _consts[140])) = p
	q = 0
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(q)
	*(*int32)(unsafe.Add(a, _consts[127])) = q
	Q = q
l:
	j = Q & 255
	if uint32(j) < uint32(l0) {
		goto m
	}
	g = l0
	bm = l1
	bn = j
n:
	if g != 0 {
		goto o
	}
p:
	bC = 13710464
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	bE = bD - g
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(bE)
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	bp = Fn16243(m)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto i
	}
	goto e
a:
	m.StepsLeft = b
	return
f:
	N = base.B2i32(L < l0)
	goto g
j:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	Q = bs
	goto l
q:
	P = *(*int32)(unsafe.Add(a, _consts[161]))
	if P != 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)+56))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, o, 44, 13710352)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[127]))
	p = bz
	goto c
b:
	bH = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, _consts[125])) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, _consts[135])) = bI
	o = *(*int32)(unsafe.Add(a, _consts[160]))
	if o != 0 {
		goto q
	}
	goto k
r:
	i = 0
	*(*int64)(unsafe.Add(a, _consts[132])) = i
	*(*int64)(unsafe.Add(a, _consts[141])) = i
	*(*int64)(unsafe.Add(a, _consts[133])) = i
	*(*int64)(unsafe.Add(a, _consts[138])) = i
	*(*int64)(unsafe.Add(a, _consts[130])) = i
	*(*int32)(unsafe.Add(a, _consts[128])) = P
	p = 0
	goto c
m:
	r = l0
	k = l1
	s = j
	R = base.B2i32(j == 0)
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R&1 == 0 {
		goto t
	}
	l = r
	t = k
u:
	bA = 13710384
	bB = *(*int32)(unsafe.Add(a, _consts[127]))
	u = bB + 1
	*(*int32)(unsafe.Add(a, _consts[127])) = u
	T = *(*int32)(unsafe.Add(a, _consts[128]))
	U = *(*int32)(unsafe.Add(a, _consts[125]))
	V = *(*int32)(unsafe.Add(a, _consts[129]))
	W = *(*int32)(unsafe.Add(a, _consts[130]))
	X = *(*int32)(unsafe.Add(a, _consts[131]))
	Y = *(*int32)(unsafe.Add(a, _consts[132]))
	Z = *(*int32)(unsafe.Add(a, _consts[133]))
	aa = *(*int32)(unsafe.Add(a, _consts[134]))
	ab = *(*int32)(unsafe.Add(a, _consts[135]))
	ac = *(*int32)(unsafe.Add(a, _consts[136]))
	ad = *(*int32)(unsafe.Add(a, _consts[137]))
	ae = *(*int32)(unsafe.Add(a, _consts[138]))
	af = *(*int32)(unsafe.Add(a, _consts[139]))
	ag = *(*int32)(unsafe.Add(a, _consts[140]))
	ah = *(*int32)(unsafe.Add(a, _consts[141]))
	ai = u
	v = T
	w = W
	x = aa
	y = ae
	aj = U
	ak = V
	al = X
	am = Y
	an = ab
	ao = ad
	ap = ag
	aq = Z
	ar = ac
	as = 10
	at = af
	au = ah
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = y + at
	c = 16
	aw = base.I32_rotl(ap^av, c)
	ax = aw + au
	d = 12
	ay = base.I32_rotl(y^ax, d)
	az = ay + av
	aA = v + aj
	aB = base.I32_rotl(ai^aA, c)
	aC = aB + ak
	aD = base.I32_rotl(v^aC, d)
	aE = aD + aA
	e = 8
	aF = base.I32_rotl(aE^aB, e)
	aG = aF + aC
	f = 7
	aH = base.I32_rotl(aG^aD, f)
	aI = az + aH
	aJ = x + an
	aK = base.I32_rotl(ar^aJ, c)
	aL = aK + ao
	aM = base.I32_rotl(x^aL, d)
	aN = aM + aJ
	aO = base.I32_rotl(aN^aK, e)
	aP = base.I32_rotl(aI^aO, c)
	aQ = w + al
	aR = base.I32_rotl(am^aQ, c)
	aS = aR + aq
	aT = base.I32_rotl(w^aS, d)
	aU = aT + aQ
	aV = base.I32_rotl(aU^aR, e)
	aW = aV + aS
	aX = aP + aW
	aY = base.I32_rotl(aX^aH, d)
	z = aY + aI
	A = base.I32_rotl(z^aP, e)
	B = A + aX
	aZ = base.I32_rotl(B^aY, f)
	a0 = base.I32_rotl(az^aw, e)
	a1 = a0 + ax
	a2 = base.I32_rotl(a1^ay, f)
	a3 = aN + a2
	a4 = base.I32_rotl(aV^a3, c)
	a5 = aG + a4
	a6 = base.I32_rotl(a5^a2, d)
	C = a6 + a3
	D = base.I32_rotl(C^a4, e)
	E = D + a5
	a7 = base.I32_rotl(E^a6, f)
	a8 = aL + aO
	a9 = base.I32_rotl(a8^aM, f)
	ba = aU + a9
	bb = base.I32_rotl(aF^ba, c)
	bc = a1 + bb
	bd = base.I32_rotl(bc^a9, d)
	F = bd + ba
	G = base.I32_rotl(F^bb, e)
	H = G + bc
	be = base.I32_rotl(H^bd, f)
	bf = base.I32_rotl(aT^aW, f)
	bg = bf + aE
	bh = base.I32_rotl(a0^bg, c)
	bi = a8 + bh
	bj = base.I32_rotl(bi^bf, d)
	I = bj + bg
	J = base.I32_rotl(I^bh, e)
	K = J + bi
	bk = base.I32_rotl(K^bj, f)
	bl = as - 1
	if bl != 0 {
		ai = G
		v = aZ
		w = bk
		x = be
		y = a7
		aj = I
		ak = E
		al = F
		am = D
		an = C
		ao = K
		ap = J
		aq = B
		ar = A
		as = bl
		at = z
		au = H
		goto v
	}
	n = 64
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[142])) = J + ag
	*(*int32)(unsafe.Add(a, _consts[143])) = A + ac
	*(*int32)(unsafe.Add(a, _consts[144])) = D + Y
	*(*int32)(unsafe.Add(a, _consts[145])) = G + u
	*(*int32)(unsafe.Add(a, _consts[146])) = H + ah
	*(*int32)(unsafe.Add(a, _consts[147])) = K + ad
	*(*int32)(unsafe.Add(a, _consts[148])) = B + Z
	*(*int32)(unsafe.Add(a, _consts[149])) = E + V
	*(*int32)(unsafe.Add(a, _consts[150])) = a7 + ae
	*(*int32)(unsafe.Add(a, _consts[151])) = be + aa
	*(*int32)(unsafe.Add(a, _consts[152])) = bk + W
	*(*int32)(unsafe.Add(a, _consts[153])) = aZ + T
	*(*int32)(unsafe.Add(a, _consts[154])) = z + af
	*(*int32)(unsafe.Add(a, _consts[155])) = C + ab
	*(*int32)(unsafe.Add(a, _consts[156])) = F + X
	*(*int32)(unsafe.Add(a, _consts[157])) = I + U
	if n < l {
		r = l
		k = t
		s = n
		R = 0
		goto s
	}
	g = l
	bm = t
	bn = n
	goto n
t:
	if s != 0 {
		goto w
	}
x:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	l = r - S
	t = k + S
	goto u
w:
	base.MemoryCopy(m, k, int32(13710400), s)
	goto x
o:
	base.MemoryCopy(m, bm, bn-g+13710400, g)
	goto p
}
func Fn16577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ad, b, ae, d, g, af, ag, u, ah, v, w, ai, k, x, aj, o int32
	var ak, al, am, e, y, an, z, ao, A, ap, B, p, q, aq, C, ar int32
	var as, at, D, E, au, av, F, aw, G, h, H, I, ax, ay, az, f int32
	var J, aA, K, aB, aC, aD, L, N, aE, aF, aG, O, aH, P, Q, aI int32
	var aJ, R, S, aK, T, U, V, r, W, aL, aM, aN, X, Y, aO, aP int32
	var l, Z, aa, ab, i, aQ, n, aR, aS, aT, s, t, aU, j, aV, ac int32
	var aW int32
	ad = m.G0
	b = ad - 224
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l2 == 0 {
		j = l3
		goto b
	}
	d = l2
	g = l3
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		j = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ag) <= uint32(d-1) {
		goto p
	}
	u = int32(1) << (uint(d&7) % 32)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = ah + int32(uint32(d)>>3)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if u&w != 0 {
		goto q
	}
	ai = int32(int64(w) | int64(u))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ai)
	k = g - 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(x)+220))
	m.StepsLeft = c - 1
	o = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, d, b+212, 0)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if o != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if l1 != 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(S)+17)))
	T = 0
	if base.B2i32(aK == T)|base.B2i32(k == T) != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = 16711935
	r = base.I32_rotr(U&V, int32(8)) | base.I32_rotr(U, int32(24))&V
	m.StepsLeft = c - 1
	W = Fn16529(m, S, r, b+223, b+216)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	switch W {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto u
	default:
	}
	if W != 3082 {
		goto d
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aM != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	m.StepsLeft = c - 1
	Fn16578(m, l0, 8417280, b+32)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	l = k
i:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = 16711935
	ab = base.I32_rotr(Z&aa, int32(8)) | base.I32_rotr(Z, int32(24))&aa
	i = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if i == 0 {
		goto j
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if aQ&32 != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn16289(m, i)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
j:
	if ab != 0 {
		d = ab
		g = l
		goto o
	}
	j = l
b:
	if j == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ae != aV {
		goto k
	}
	if l1 != 0 {
		goto w
	}
	ac = 8613211
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3 - j
	m.StepsLeft = c - 1
	Fn16578(m, l0, 8417705, b)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
k:
	m.G0 = b + 224
	m.StepsLeft = c
	return
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	Fn16578(m, l0, t, b+16)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	j = s
	goto b
e:
	goto y
p:
	s = g
	t = 8417360
	goto e
q:
	s = g
	t = 8417552
	goto e
a:
	m.StepsLeft = c
	return
r:
	if base.B2i32(o != 3082)&base.B2i32(o != 7) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if al != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
l:
	s = k
	t = 8417530
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	m.StepsLeft = c - 1
	Fn16578(m, l0, 8417629, b+80)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	l = g - 2
	goto i
s:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	z = an << 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	A = ao << 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	B = ap << 24
	p = y | (z | (A | B))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if aq != 0 {
		goto A
	}
	F = q
B:
	aw = *(*int32)(unsafe.Add(a, uint32(F)+40))
	G = 2
	if uint32(int32(uint32(aw)>>(uint(G)%32))-G) < uint32(p) {
		goto z
	}
	if 0 < p {
		goto C
	}
D:
	l = k - p
	goto i
A:
	m.StepsLeft = c - 1
	C = Fn16529(m, q, d, b+223, b+216)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	switch C {
	case 0:
		goto E
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto F
	default:
	}
	if C != 3082 {
		goto f
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if as != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	m.StepsLeft = c - 1
	Fn16578(m, l0, 8417280, b+176)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = av
	goto B
E:
	D = *(*int32)(unsafe.Add(a, uint32(b)+216))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if base.B2i32(D == 0)&base.B2i32(E == 2) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	m.StepsLeft = c - 1
	Fn16578(m, l0, 8905244, b+192)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
C:
	h = e + 11
	H = A + B + z + y
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h-2))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h-3))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	f = I | (ax<<16 | ay<<24 | az<<8)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if aA == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	K = Fn16529(m, J, f, b+223, b+216)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	switch K {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6:
		goto h
	case 7:
		goto I
	default:
	}
	if K != 3082 {
		goto h
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aC != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	m.StepsLeft = c - 1
	Fn16578(m, l0, 8417280, b+128)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aF) <= uint32(f-1) {
		goto J
	}
	O = int32(1) << (uint(I&7) % 32)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = aH + int32(uint32(f)>>3)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if O&Q != 0 {
		goto K
	}
	aJ = int32(int64(O) | int64(Q))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aJ)
n:
	R = H - 1
	if R != 0 {
		h = h + 4
		H = R
		goto G
	}
	goto D
H:
	L = *(*int32)(unsafe.Add(a, uint32(b)+216))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if base.B2i32(L == 0)&base.B2i32(N == 2) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	m.StepsLeft = c - 1
	Fn16578(m, l0, 8905244, b+144)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	m.StepsLeft = c - 1
	Fn16578(m, l0, 8417360, b+112)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto n
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	m.StepsLeft = c - 1
	Fn16578(m, l0, 8417552, b+96)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto n
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if base.B2i32(X == 4)&base.B2i32(Y == d) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	m.StepsLeft = c - 1
	Fn16578(m, l0, 8905244, b+48)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
v:
	n = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(n)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = aS - 1
	goto j
w:
	ac = 8637126
	goto x
}
func Fn16871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, d, V, t, aP, aQ, r, W, X, aR, E, aS, Y, Z, aa int32
	var u, F, ab, G, H, aT, I, ac, aU, ad, aV, aW, ae, aX, af, ag int32
	var aY, J, aZ, a0, K, ah, a1, a2, a3, ai, L, a4, g, o, s, a5 int32
	var h, aj, ak, al, am, an, ao, a6, a7, a8, ap, a9, v, aq, ba, ar int32
	var bb, bc, bd, be, bf, bg, p, w, bh, i, x, N, bi, j, O, c int32
	var bj, as, bk, bl, bm, bn, bo, bp, P, bq, br, bs, bt, Q, y, at int32
	var bu, z, bv, au, bw, A, bx, av, aw, by, bz, bA, B, ax, ay, bB int32
	var C, bC, k, bD, az, R, bE, aA, aB, l, bF, bG, S, bH, T, aC int32
	var aD, bI, aE, aF, bJ, bK, aG, aH, bL, U, aI, bM, n, bN, bO, bP int32
	var bQ, aJ, bR, aK, aL, bS, aM, bT, bU, bV, bW, bX, bY, bZ, aN, b0 int32
	var b1, b2, aO, b3, b4, f int32
	var q int64
	_, _, _ = be, by, bV
	e = 0
	D = m.G0
	d = D + -64
	m.G0 = d
	if l2 == e {
		f = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V&33562624 != 0 {
		f = e
		goto b
	}
	t = l3 + l4*48 + 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if aP&80 != 0 {
		f = e
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aQ != 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ag != 0 {
		goto p
	}
q:
	J = V & 1
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aZ != 0 {
		f = e
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if a0 == 44 {
		goto r
	}
	g = l2
	o = e
s:
	s = 0
	a5 = m.G0
	h = a5 - 32
	m.G0 = h
	aj = l3 + l4*48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+20))))
	if ak&64 != 0 {
		p = s
		goto c
	}
	al = 8
	am = aj + al
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = an & 1
	if ak&al != 0 {
		goto t
	}
	if ao != 0 {
		p = s
		goto c
	}
u:
	if an&3 == 0 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	ap = 0
	if base.B2i32(a8&64 == ap)|base.B2i32(l4 <= ap) != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	v = l3 + 20
	aq = l4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if ba != a9 {
		goto w
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bb&64 != 0 {
		p = s
		goto c
	}
d:
	bc = *(*int32)(unsafe.Add(a, uint32(am)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bc
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 10808
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 10732
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	bd = 3
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(bd)
	m.StepsLeft = b - 1
	be = Fn16396(m, h+4, g)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	p = bg
c:
	m.G0 = h + 32
	if p == 0 {
		f = o
		goto b
	}
	if J != 0 {
		goto x
	}
y:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bC | 16777216
	k = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = 0
	m.StepsLeft = b - 1
	R = Fn16828(m, bD, g, az, az)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aA = -1
	aB = 1
	if R != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	bL = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bL
	U = k
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(U)+44))
	if aI != 0 {
		U = aI
		goto C
	}
	bM = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bM
	m.StepsLeft = b - 1
	n = Fn17037(m, D+-56, R)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bO == 0 {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if bY != 0 {
		goto E
	}
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = k + bZ&8
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	m.StepsLeft = b - 1
	b1 = Fn16785(m, l0, b0, n)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = b1
	aO = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if aO != 0 {
		k = aO
		goto z
	}
	f = o + 1
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return f
o:
	r = l1
	W = e
	X = e
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if aR != 0 {
		f = e
		goto b
	}
	E = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aS&E != 0 {
		goto G
	}
	Y = X
H:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aa = base.B2i32(Z != 136) & base.B2i32(Z != 139)
	if aa != 0 {
		goto I
	}
	u = Y
J:
	if aa != 0 {
		goto K
	}
	F = W
L:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if ab != 0 {
		r = ab
		W = F
		X = u
		goto F
	}
	if F == 0 {
		J = u
		goto h
	}
	G = l1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < aT {
		goto N
	}
O:
	af = *(*int32)(unsafe.Add(a, uint32(G)+44))
	if af != 0 {
		G = af
		goto M
	}
	J = u
	goto h
G:
	Y = E
	goto H
I:
	u = E
	goto J
K:
	F = 1
	goto L
N:
	I = H + 8
	ac = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	ad = Fn16431(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ad == 0 {
		goto Q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if aW != 10734 {
		f = e
		goto b
	}
Q:
	ae = ac + 1
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae < aX {
		I = I + 16
		ac = ae
		goto P
	}
	goto O
a:
	m.StepsLeft = b
	return 0
p:
	aY = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if aY == 0 {
		f = e
		goto b
	}
	goto q
r:
	K = l2
	ah = e
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	m.StepsLeft = b - 1
	a2 = Fn16871(m, l0, l1, a1, l3, l4)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ai = a2 + ah
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a4 == 44 {
		K = L
		ah = ai
		goto R
	}
	g = L
	o = ai
	goto s
t:
	if ao == 0 {
		p = s
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if a6 == a7 {
		goto u
	}
	p = s
	goto c
w:
	ar = aq - 1
	if ar != 0 {
		v = v + 48
		aq = ar
		goto v
	}
	goto d
x:
	w = 0
	bh = m.G0
	i = bh - 32
	m.G0 = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(N)+34)))
	if w < bi {
		goto S
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	if bw == 0 {
		A = w
		goto i
	}
	C = 0
f:
	m.G0 = i + 32
	if C == 0 {
		f = o
		goto b
	}
	goto y
j:
	m.StepsLeft = b - 1
	Fn16416(m, x, ay)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	C = ax
	goto f
i:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bx != 0 {
		B = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = A
	av = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 10792
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0
	if g == av {
		B = aw
		goto k
	}
	m.StepsLeft = b - 1
	by = Fn16396(m, i+4, g)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	B = bA
k:
	if A == 0 {
		C = B
		goto f
	}
	ax = B
	ay = A
	goto j
S:
	j = w
	O = w
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c = Fn16258(m, x, 52)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if c != 0 {
		goto U
	}
	z = j
V:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	if bv == 0 {
		A = z
		goto i
	}
	au = 0
	if z != 0 {
		ax = au
		ay = z
		goto j
	}
	C = au
	goto f
U:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	bk = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(bk)
	bl = 168
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(O)
	bm = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bm
	if j == as {
		goto W
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bq <= P {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	Q = j + P<<4
	*(*int32)(unsafe.Add(a, uint32(Q+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(Q+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = c
	y = j
l:
	at = O + 1
	bu = int32(*(*int16)(unsafe.Add(a, uint32(N)+34)))
	if at < bu {
		j = y
		O = at
		goto T
	}
	z = y
	goto V
W:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bo = Fn16770(m, bn, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	y = bo
	goto l
X:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bs = Fn16839(m, br, j, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	y = bs
	goto l
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn16239(m, b3, n)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	f = o
	goto b
E:
	if n == 0 {
		f = o
		goto b
	}
	goto m
A:
	l = R
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bF & -4
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch bG - 168 {
	case 0:
	default:
	case 4:
		goto Z
	}
g:
	bK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn16866(m, bK, aA, aB)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aG != 0 {
		l = aG
		goto Y
	}
	goto B
Z:
	S = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if S == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if bH <= 0 {
		goto g
	}
	T = 8
	aC = S
	aD = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T+aC)))
	m.StepsLeft = b - 1
	Fn16866(m, bI, aA, aB)
	a = m.M
	b = m.StepsLeft
	aE = aD + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aE < bJ {
		T = T + 16
		aC = aF
		aD = aE
		goto aa
	}
	goto g
D:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bP != 50 {
		goto n
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if bQ&16 == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = 32
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bR | aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bS | aK
n:
	aM = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if aM == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 10792
	bU = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0
	m.StepsLeft = b - 1
	bV = Fn16396(m, D+-28, n)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if bX == 0 {
		goto m
	}
	goto e
	goto e
}
func Fn17054(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, i, C, ab, ac, ad, ae, af, b, d, ag, ah, ai, aj, D, u int32
	var ak, E, al, am, an, p, F, G, v, ao, H, ap, aq, ar, q, I int32
	var J, w, as, at, au, av, j, K, L, aw, ax, ay, N, az, aA, O int32
	var aB, k, P, x, aC, aD, r, y, aE, aF, aG, aH, l, Q, e, g int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, R, a3, S, T, z, a4, a5, a6, a7, n, U int32
	var V, A, a8, W, a9, ba, bb, s, X, Y, B, bc, bd, be, bf, o int32
	var f, h, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, Z, bB, aa int32
	_, _, _, _, _, _, _, _, _, _, _ = al, ap, at, aF, aV, aX, a5, a9, bd, bt, bv
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if C == 0 {
		goto e
	}
	b = C
f:
	if t != 0 {
		goto g
	}
h:
	m.StepsLeft = c
	return
e:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if ab == 0 {
		goto i
	}
j:
	m.StepsLeft = c - 1
	ae = Fn16397(m, i)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b = ae
	goto f
i:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(i)+27)))
	ad = ac | 128
	*(*uint16)(unsafe.Add(a, uint32(i)+27)) = uint16(ad)
	goto j
a:
	m.StepsLeft = c
	return
g:
	d = t
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if ag != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if ai&16 == 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if aj == 91 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+56))
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak <= u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = an + u*20
	F = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(p))) = 76
m:
	G = *(*int32)(unsafe.Add(a, uint32(d)+60))
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao <= v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = ar + v*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(q))) = 31
o:
	I = *(*int32)(unsafe.Add(a, uint32(d)+56))
	J = *(*int32)(unsafe.Add(a, uint32(d)+60))
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as <= w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = av + w*20
	K = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j))) = 95
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+83)))
	if ax != 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = ay + L*20 - 40
s:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
b:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aa != 0 {
		d = aa
		goto k
	}
	goto h
d:
	az = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if az != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+72))
	O = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if O != 0 {
		goto t
	}
	k = 0
u:
	P = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if P != 0 {
		goto v
	}
	x = i
w:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(x)+27)))
	aD = aC | 2
	*(*uint16)(unsafe.Add(a, uint32(x)+27)) = uint16(aD)
	r = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if l1 != 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc <= B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B + 1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = bf + B*20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(o))) = 168
z:
	f = *(*int32)(unsafe.Add(a, uint32(d)+44))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	if bg != 0 {
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = bz + bA*20
	*(*int32)(unsafe.Add(a, uint32(Z-4))) = f
	bB = 248
	*(*uint8)(unsafe.Add(a, uint32(Z-19))) = uint8(bB)
	goto b
l:
	E = 0
	m.StepsLeft = c - 1
	al = Fn16410(m, b, 76, E, D, E)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto m
n:
	H = 0
	m.StepsLeft = c - 1
	ap = Fn16410(m, b, 31, G, H, H)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = c - 1
	at = Fn16410(m, b, 95, J, 0, I)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto q
r:
	N = 13710664
	goto s
t:
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	k = aB
	goto u
v:
	x = P
	goto w
x:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aE <= y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = aH + y*20
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l))) = 169
C:
	e = *(*int32)(unsafe.Add(a, uint32(d)+44))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if aI != 0 {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	R = a1 + a2*20
	*(*int32)(unsafe.Add(a, uint32(R-4))) = e
	a3 = 248
	*(*uint8)(unsafe.Add(a, uint32(R-19))) = uint8(a3)
c:
	S = *(*int32)(unsafe.Add(a, uint32(d)+56))
	T = *(*int32)(unsafe.Add(a, uint32(d)+52))
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a4 <= z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = a7 + z*20
	U = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(n))) = 81
F:
	V = *(*int32)(unsafe.Add(a, uint32(d)+52))
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a8 <= A {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = bb + A*20
	X = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(s))) = 76
	goto b
B:
	m.StepsLeft = c - 1
	aF = Fn16410(m, b, 169, r, k, 0)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto C
D:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aJ&16 == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+364))
	if uint32(aK) <= uint32(e) {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(aL) <= uint32(e) {
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+360))
	if !(uint32(e) < uint32(aN)) {
		aO = *(*int32)(unsafe.Add(a, uint32(g)+344))
		*(*int32)(unsafe.Add(a, uint32(e))) = aO
		*(*int32)(unsafe.Add(a, uint32(g)+344)) = e
		goto c
	}
H:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+536))
	if aP != 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, _consts[162]))
	if aR != 0 {
		goto K
	}
L:
	aZ = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = c - 1
	m.T0[aZ].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
I:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+352)) = e
	goto c
J:
	m.StepsLeft = c - 1
	Fn16238(m, g, e)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
K:
	aS = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = c - 1
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 13710252
	aW = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = aW - aT
	aX = 13710288
	aY = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = aY - 1
	goto L
E:
	m.StepsLeft = c - 1
	a5 = Fn16410(m, b, 81, T, S, 0)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto F
G:
	W = 0
	m.StepsLeft = c - 1
	a9 = Fn16410(m, b, 76, W, V, W)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = c - 1
	bd = Fn16410(m, b, 168, r, k, Y)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto z
A:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bh&16 == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+364))
	if uint32(bi) <= uint32(f) {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)+356))
	if uint32(bj) <= uint32(f) {
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+360))
	if !(uint32(f) < uint32(bl)) {
		bm = *(*int32)(unsafe.Add(a, uint32(h)+344))
		*(*int32)(unsafe.Add(a, uint32(f))) = bm
		*(*int32)(unsafe.Add(a, uint32(h)+344)) = f
		goto b
	}
M:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+536))
	if bn != 0 {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, _consts[162]))
	if bp != 0 {
		goto P
	}
Q:
	bx = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = c - 1
	m.T0[bx].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
N:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	*(*int32)(unsafe.Add(a, uint32(h)+352)) = f
	goto b
O:
	m.StepsLeft = c - 1
	Fn16238(m, h, f)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
P:
	bq = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = c - 1
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = 13710252
	bu = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = bu - br
	bv = 13710288
	bw = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = bw - 1
	goto Q
}
func Fn17092(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ag, bm, H, bn, e, ah, bo, bp, c, bq, br, y, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, ai, aj, I, J, bC, K, ak, al, am int32
	var L, an, bD, bE, bF, bG, t, ao, ap, aq, ar, as, at, au, z, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, av, aw, N, O, bR, P, ax int32
	var ay, az, Q, aA, bS, bT, bU, bV, u, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, l, v, bW, R, S, w, n, aK, o, aL, aM, aN, aO, aP int32
	var aQ, T, i, U, bX, bY, V, bZ, b0, W, b1, aR, b2, X, b3, b4 int32
	var A, aS, aT, aU, aV, B, Y, b5, b6, Z, aW, aa, b7, b8, C, aX int32
	var b9, ab, aY, ca, ac, f, cb, cc, cd, ce, cf, cg, aZ, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, a0, a1, D, E, p, j, cr, cs, ad int32
	var ct, F, a2, cu, ae, g, cv, cw, cx, cy, cz, cA, a3, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, a4, a5, G, r, h, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var d, c5, a6, c6, c7, c8, c9, a7, da, db, a8, dc, dd, a9, ba, q int32
	var de, bb, df, bc, k int32
	var x, dg, bd, be, dh, bf, bg, bh, bi, di, bj, bk, bl, s, dj, dk int64
	var dl, dm, dn, do int64
	_, _ = cY, c0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if af == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	e = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af - 1
	ah = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if ah == 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bo&512 == 0 {
		goto s
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	c = ah
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bq != bp {
		goto l
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if br&2 == 0 {
		goto l
	}
	y = 0
	bs = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	bt = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if bs <= bt {
		goto t
	}
	bu = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if bu <= bv {
		goto t
	}
	ao = 0
D:
	if ao != 0 {
		goto E
	}
	z = 0
	bH = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	bI = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if bH <= bI {
		goto u
	}
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if bJ <= bK {
		goto u
	}
	aB = 0
F:
	if aB == 0 {
		goto l
	}
	aC = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if aD < aC {
		goto G
	}
	aE = aD
H:
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(aE)
	aF = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if aG < aF {
		goto I
	}
	aH = aG + 1
J:
	aI = aH
K:
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(aI)
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aJ != 0 {
		c = aJ
		goto C
	}
s:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		goto L
	}
	ab = H + 60
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aY == 0 {
		D = ab
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	ac = ab
	f = aY
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cb != ca {
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if cc != cd {
		goto c
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if ce&64 == 0 {
		goto m
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if cf != 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aZ = 513
	if cg&aZ != aZ {
		goto m
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	dh = *(*int64)(unsafe.Add(a, uint32(f)))
	if be&dh == be {
		D = ac
		goto e
	}
m:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	bg = *(*int64)(unsafe.Add(a, uint32(f)))
	bh = bf & bg
	if bh != bg {
		goto f
	}
	ch = int32(*(*int16)(unsafe.Add(a, uint32(f)+18)))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(l1)+18)))
	if ci < ch {
		goto f
	}
	cj = int32(*(*int16)(unsafe.Add(a, uint32(f)+20)))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if ck < cj {
		goto f
	}
	cl = int32(*(*int16)(unsafe.Add(a, uint32(f)+22)))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cm < cl {
		goto f
	}
	E = 0
N:
	if E == 0 {
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	if p == 0 {
		goto P
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if ct == 0 {
		d = p
		goto g
	}
	F = p + 56
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a2 == 0 {
		G = F
		goto h
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	ae = F
	g = a2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if cv != cu {
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if cw != cx {
		goto d
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+41)))
	if cy&64 == 0 {
		goto n
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if cz != 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	a3 = 513
	if cA&a3 != a3 {
		goto n
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	di = *(*int64)(unsafe.Add(a, uint32(g)))
	if bi&di == bi {
		G = ae
		goto h
	}
n:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(g)))
	bl = bj & bk
	if bl != bk {
		goto i
	}
	cB = int32(*(*int16)(unsafe.Add(a, uint32(g)+18)))
	cC = int32(*(*int16)(unsafe.Add(a, uint32(l1)+18)))
	if cC < cB {
		goto i
	}
	cD = int32(*(*int16)(unsafe.Add(a, uint32(g)+20)))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if cE < cD {
		goto i
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(g)+22)))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cG < cF {
		goto i
	}
	r = 0
S:
	if r == 0 {
		d = p
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == 0 {
		d = p
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	m.StepsLeft = b - 1
	Fn17048(m, e, h)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(cN) <= uint32(h) {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(cO) <= uint32(h) {
		goto T
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(h) < uint32(cQ) {
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = h
o:
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c4 != 0 {
		F = r
		goto Q
	}
	d = p
g:
	m.StepsLeft = b - 1
	Fn17096(m, e, d)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+48)))
	if uint32(a6) <= uint32(c6) {
		goto w
	}
	m.StepsLeft = b - 1
	c7 = Fn17076(m, e, d, a6)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	if c7 == 0 {
		goto w
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(d))) = s
	q = 7
p:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if de&4 != 0 {
		k = q
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bb == 0 {
		k = q
		goto a
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+55)))
	bc = 3
	if df&bc != bc {
		k = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	k = q
a:
	m.StepsLeft = b
	return k
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag == 0 {
		k = 101
		goto a
	}
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bm)
	m.StepsLeft = b
	return 101
t:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if uint32(bx) <= uint32(bw) {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if by != bz {
		goto q
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if bA != 0 {
		goto q
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if bB == 0 {
		goto x
	}
q:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if uint32(aj) < uint32(ai) {
		t = y
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if J-ai <= I-aj {
		t = y
		goto j
	}
	if I != 0 {
		goto U
	}
V:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bF&64 == 0 {
		goto x
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if bG&64 == 0 {
		t = y
		goto j
	}
x:
	t = 1
j:
	ao = t
	goto D
U:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	K = I
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = K - 1
	al = *(*int32)(unsafe.Add(a, uint32(bC+ak<<2)))
	if al != 0 {
		goto X
	}
Y:
	if 1 < K {
		K = ak
		goto W
	}
	goto V
X:
	am = J + 1
	L = J<<2 - 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = am - 1
	if an <= 0 {
		t = y
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+L)))
	if bE != al {
		am = an
		L = L - 4
		goto Z
	}
	goto Y
E:
	ap = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if ap < aq {
		goto aa
	}
	ar = aq
ab:
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(ar)
	as = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	at = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if as < at {
		goto ac
	}
	au = at - 1
ad:
	aI = au
	goto K
aa:
	ar = ap
	goto ab
ac:
	au = as
	goto ad
u:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(bM) <= uint32(bL) {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bN != bO {
		goto r
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if bP != 0 {
		goto r
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if bQ == 0 {
		goto y
	}
r:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if uint32(aw) < uint32(av) {
		u = z
		goto k
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	if O-av <= N-aw {
		u = z
		goto k
	}
	if N != 0 {
		goto ae
	}
af:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if bU&64 == 0 {
		goto y
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bV&64 == 0 {
		u = z
		goto k
	}
y:
	u = 1
k:
	aB = u
	goto F
ae:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	P = N
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = P - 1
	ay = *(*int32)(unsafe.Add(a, uint32(bR+ax<<2)))
	if ay != 0 {
		goto ah
	}
ai:
	if 1 < P {
		P = ax
		goto ag
	}
	goto af
ah:
	az = O + 1
	Q = O<<2 - 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = az - 1
	if aA <= 0 {
		u = z
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+Q)))
	if bT != ay {
		az = aA
		Q = Q - 4
		goto aj
	}
	goto ai
G:
	aE = aC
	goto H
I:
	aH = aF
	goto J
L:
	v = 0
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if bW == v {
		k = v
		goto a
	}
	R = l + 8
	S = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if n == 0 {
		goto z
	}
	aK = n
	o = l + 16
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = o - 8
	aM = int32(*(*int16)(unsafe.Add(a, uint32(o))))
	if w <= aM {
		goto al
	}
am:
	if aM <= w {
		goto an
	}
ao:
	aN = aK - 1
	if aN&65535 != 0 {
		aK = aN
		o = o + 16
		goto ak
	}
	if uint32(n) < 3 {
		goto z
	}
	aO = n - 1
	aP = 3
	aQ = aO & aP
	if uint32(aP) <= uint32((n-2)&65535) {
		goto ap
	}
	aT = R
	aU = 1
aq:
	aV = aQ
	B = l + aU<<4 + 8
	Y = aT
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(Y)+8)))
	b6 = int32(*(*int16)(unsafe.Add(a, uint32(B+8))))
	if b5 < b6 {
		goto as
	}
	Z = Y
at:
	aW = aV - 1
	if aW != 0 {
		aV = aW
		B = B + 16
		Y = Z
		goto ar
	}
	aa = Z
au:
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(aa)+8)))
	if w < b7 {
		C = aa
		goto A
	}
	k = v
	goto a
av:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(o-8))) = x
	aX = o + 2
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(aX))))
	if b9 <= S {
		k = v
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(S)
	m.StepsLeft = b
	return 0
A:
	*(*uint16)(unsafe.Add(a, uint32(C)+8)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(C))) = x
	*(*uint16)(unsafe.Add(a, uint32(C)+10)) = uint16(S)
	m.StepsLeft = b
	return 0
z:
	b8 = n + 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(b8)
	C = R + n<<4
	goto A
al:
	dg = *(*int64)(unsafe.Add(a, uint32(aL)))
	if dg&x == x {
		goto av
	}
	goto am
an:
	bd = *(*int64)(unsafe.Add(a, uint32(aL)))
	if bd&x == bd {
		k = v
		goto a
	}
	goto ao
ap:
	T = 0
	i = l
	U = R
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*int16)(unsafe.Add(a, uint32(U)+8)))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(i+32))))
	if bX < bY {
		goto ax
	}
	V = U
ay:
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(V)+8)))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(i+48))))
	if bZ < b0 {
		goto az
	}
	W = V
aA:
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(W)+8)))
	aR = i - -64
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(aR))))
	if b1 < b2 {
		goto aB
	}
	X = W
aC:
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(X)+8)))
	b4 = int32(*(*int16)(unsafe.Add(a, uint32(i+80))))
	if b3 < b4 {
		goto aD
	}
	A = X
aE:
	aS = T + 4
	if aO&-4 != aS {
		T = aS
		i = aR
		U = A
		goto aw
	}
	if aQ == 0 {
		aa = A
		goto au
	}
	aT = A
	aU = T + 5
	goto aq
ax:
	V = i + 24
	goto ay
az:
	W = i + 40
	goto aA
aB:
	X = i + 56
	goto aC
aD:
	A = i + 72
	goto aE
as:
	Z = B
	goto at
e:
	E = D
	goto N
aF:
	D = a0
	goto e
c:
	a0 = f + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if a1 != 0 {
		ac = a0
		f = a1
		goto M
	}
	goto aF
f:
	if bf != bh {
		goto c
	}
	cn = int32(*(*int16)(unsafe.Add(a, uint32(f)+20)))
	co = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if cn < co {
		goto c
	}
	cp = int32(*(*int16)(unsafe.Add(a, uint32(f)+22)))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cq <= cp {
		D = ac
		goto e
	}
	goto c
O:
	m.StepsLeft = b
	return 0
P:
	m.StepsLeft = b - 1
	j = Fn16258(m, e, 72)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	if j == 0 {
		goto aG
	}
	cs = 3
	*(*uint16)(unsafe.Add(a, uint32(j)+48)) = uint16(cs)
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+44)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = j + 60
	d = j
	goto g
b:
	m.StepsLeft = b
	return 0
aG:
	m.StepsLeft = b
	return 7
h:
	r = G
	goto S
aH:
	G = a4
	goto h
d:
	a4 = g + 56
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if a5 != 0 {
		ae = a4
		g = a5
		goto R
	}
	goto aH
i:
	if bj != bl {
		goto d
	}
	cH = int32(*(*int16)(unsafe.Add(a, uint32(g)+20)))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if cH < cI {
		goto d
	}
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(g)+22)))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cK <= cJ {
		G = ae
		goto h
	}
	goto d
v:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if cS != 0 {
		goto aI
	}
	cU = *(*int32)(unsafe.Add(a, _consts[162]))
	if cU != 0 {
		goto aJ
	}
aK:
	c2 = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	m.T0[c2].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	goto o
T:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = h
	goto o
aI:
	m.StepsLeft = b - 1
	Fn16238(m, e, h)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	goto o
aJ:
	cV = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	cW = m.T0[cV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	cY = 13710252
	cZ = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = cZ - cW
	c0 = 13710288
	c1 = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = c1 - 1
	goto aK
w:
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = do
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	a7 = c9 << 2
	if a7 != 0 {
		goto aL
	}
aM:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a8&1024 != 0 {
		goto aN
	}
	a9 = 0
	if a8&16384 == a9 {
		q = a9
		goto p
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ba
	q = ba
	goto p
aL:
	da = *(*int32)(unsafe.Add(a, uint32(d)+52))
	db = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	base.MemoryCopy(m, da, db, a7)
	goto aM
aN:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	dd = dc & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(dd)
	q = 0
	goto p
}
func Fn17300(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var t, c, f, i, g, u, aa, j, E, ab, F, ac, aQ, p, ad, aR int32
	var aS, v, ae, w, aT, x, af, G, H, I, J, K, k, ag, ah, ai int32
	var aj, ak, al, am, y, aU, L, N, O, P, l, an, ao, ap, aq, ar int32
	var as, at, au, z, aV, Q, av, R, S, T, U, n, aw, ax, ay, az int32
	var aA, aB, aC, A, aW, V, aD, W, X, Y, Z, o, aE, aF, aG, aH int32
	var aI, aJ, aK, B, aX, aY, q, aL, aZ, a0, r, a1, s, aM, a2, C int32
	var D, aN, aO, h, d, e, aP int32
	t = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f-c <= 1 {
		goto h
	}
i:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch i - 45 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	if i == 0 {
		goto b
	}
	if i == 34 {
		goto m
	}
	if i == 39 {
		goto n
	}
	if i == 58 {
		goto o
	}
	if i == 63 {
		goto p
	}
	if i == 91 {
		goto q
	}
	if i == 96 {
		goto r
	}
k:
	g = c + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(g) {
		h = g
		goto c
	}
	u = 1
	aa = g + u
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch j - 45 {
	case 0, 2:
		d = g
		e = u
		goto a
	case 1:
		g = aa
		goto e
	default:
	}
	if base.B2i32(j == 0)|base.B2i32(j == 34)|(base.B2i32(j == 39)|base.B2i32(j == 58))|(base.B2i32(j == 63)|base.B2i32(j == 91)) != 0 {
		d = g
		e = u
		goto a
	}
	if j != 96 {
		g = aa
		goto e
	}
	d = g
	e = u
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	aP = e
s:
	m.StepsLeft = a
	return aP
h:
	if uint32(f-1) <= uint32(c) {
		aP = 6
		goto s
	}
	goto i
c:
	d = h
	e = 6
	goto a
f:
	d = aO
	e = 1
	goto a
b:
	aN = 1
	d = c + aN
	e = aN
	goto a
d:
	if D != 0 {
		aO = C
		goto f
	}
	goto b
o:
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch a0 - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto t
	case 10:
		goto u
	default:
		goto b
	}
p:
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aY != 63 {
		goto v
	}
	q = c + 2
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(q) {
		h = q
		goto c
	}
	aL = 1
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aZ == 63 {
		q = q + aL
		goto w
	}
	d = q
	e = aL
	goto a
q:
	V = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = V
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aD == 0 {
		goto b
	}
	W = V
	X = V
	Y = aD
	Z = t
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y != 93 {
		goto y
	}
	o = X + 1
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	if uint32(f) <= uint32(o) {
		h = o
		goto c
	}
	aE = 1
	aF = o + aE
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aG == 93 {
		o = aF
		goto z
	}
	if aG == 0 {
		d = o
		e = aE
		goto a
	}
	aH = aF - 1
	aI = aH
	aJ = aH
	aK = 3
A:
	B = aJ + 1
	if uint32(f) <= uint32(B) {
		goto B
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	W = aI
	X = B
	Y = aX
	Z = aK
	goto x
r:
	Q = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = Q
	av = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if av == 0 {
		goto b
	}
	R = Q
	S = Q
	T = av
	U = t
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T != 96 {
		goto D
	}
	n = S + 1
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	if uint32(f) <= uint32(n) {
		h = n
		goto c
	}
	aw = 1
	ax = n + aw
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ay == 96 {
		n = ax
		goto E
	}
	if ay == 0 {
		d = n
		e = aw
		goto a
	}
	az = ax - 1
	aA = az
	aB = az
	aC = 4
F:
	A = aB + 1
	if uint32(f) <= uint32(A) {
		goto G
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	R = aA
	S = A
	T = aW
	U = aC
	goto C
H:
	L = E
	N = E
	O = ab
	P = t
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O != 34 {
		goto J
	}
	l = N + 1
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	if uint32(f) <= uint32(l) {
		h = l
		goto c
	}
	an = 1
	ao = l + an
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ap == 34 {
		l = ao
		goto K
	}
	if ap == 0 {
		d = l
		e = an
		goto a
	}
	aq = 1
	ar = ao - aq
	as = ar
	at = ar
	au = aq
L:
	z = at + 1
	if uint32(f) <= uint32(z) {
		goto M
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	L = as
	N = z
	O = aV
	P = au
	goto I
N:
	H = F
	I = F
	J = ac
	K = t
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if J != 39 {
		goto P
	}
	k = I + 1
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	if uint32(f) <= uint32(k) {
		h = k
		goto c
	}
	ag = 1
	ah = k + ag
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ai == 39 {
		k = ah
		goto Q
	}
	if ai == 0 {
		d = k
		e = ag
		goto a
	}
	aj = ah - 1
	ak = aj
	al = aj
	am = 2
R:
	y = al + 1
	if uint32(f) <= uint32(y) {
		goto S
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	H = ak
	I = y
	J = aU
	K = am
	goto O
l:
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aS != 42 {
		goto b
	}
	v = c + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 6
	w = v + 1
	if uint32(f) <= uint32(w) {
		d = w
		e = ae
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aT != 42 {
		v = w
		goto g
	}
	x = v + 2
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(x) {
		goto U
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	G = x + 1
	if af == 42 {
		x = G
		goto T
	}
	if af == 47 {
		aO = G
		goto f
	}
	v = G - 1
	goto g
j:
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aQ != 45 {
		goto b
	}
	p = c + 2
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(p) {
		h = p
		goto c
	}
	ad = 1
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aR != 10 {
		p = p + ad
		goto V
	}
	d = p
	e = ad
	goto a
n:
	F = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = F
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if ac == 0 {
		goto b
	}
	goto N
m:
	E = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = E
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if ab == 0 {
		goto b
	}
	goto H
U:
	d = f
	e = ae
	goto a
P:
	if J == 0 {
		C = H
		D = K
		goto d
	}
	ak = H
	al = I
	am = K
	goto R
S:
	d = y
	e = 6
	goto a
J:
	if O == 0 {
		C = L
		D = P
		goto d
	}
	as = L
	at = N
	au = P
	goto L
M:
	d = z
	e = 6
	goto a
D:
	if T == 0 {
		C = R
		D = U
		goto d
	}
	aA = R
	aB = S
	aC = U
	goto F
G:
	d = A
	e = 6
	goto a
y:
	if Y == 0 {
		C = W
		D = Z
		goto d
	}
	aI = W
	aJ = X
	aK = Z
	goto A
B:
	d = B
	e = 6
	goto a
v:
	d = c + 1
	e = 3
	goto a
u:
	s = c + 2
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(s) {
		h = s
		goto c
	}
	aM = 1
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if a2 == 58 {
		s = s + aM
		goto W
	}
	d = s
	e = aM
	goto a
t:
	r = c + 2
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(r) {
		h = r
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	switch a1 - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
	default:
		d = r
		e = 2
		goto a
	}
	r = r + 1
	goto X
}
func Fn17355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, c, aV, f, Z, aW, l, n, o, aa, ab, ac, p, ad, q, ae int32
	var r, aX, aY, s, t, u, af, ag, ah, v, ai, w, aZ, aj, a0, a1 int32
	var ak, a2, a3, al, a4, a5, a6, a7, a8, a9, x, y, ba, bb, z, A int32
	var B, am, an, ao, C, ap, D, aq, bc, ar, as, bd, i, E, be, F int32
	var G, H, at, au, av, I, aw, J, bf, bg, bh, bi, ax, bj, bk, bl int32
	var ay, az, e, K, bm, bn, L, N, O, aA, aB, aC, P, aD, Q, R int32
	var bo, bp, bq, aE, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var aF, g, aG, bD, bE, bF, S, T, U, aH, aI, aJ, V, aK, W, X int32
	var bG, aL, bH, bI, bJ, bK, bL, aM, bM, aN, aO, j, bN, bO, bP, Y int32
	var k, bQ, aP, aQ, aR, bR, aS, aT, bS, h, bT, bU, bV, bW, bX, bY int32
	var d int32
	_, _, _, _, _, _, _, _, _ = a0, a6, a8, bf, bp, bv, bx, bH, bU
	aU = m.G0
	c = aU - 80
	m.G0 = c
	m.StepsLeft = b - 1
	Fn17539(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if l4 != 0 {
		goto t
	}
u:
	f = *(*int32)(unsafe.Add(a, _consts[167]))
	if f == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[168]))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aW != l1 {
		goto c
	}
	l = 0
	if l1 == l {
		q = l
		goto g
	}
	n = Z + 16
	o = l0
	aa = l1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == ac {
		goto w
	}
	q = ab - ac
g:
	if q != 0 {
		goto c
	}
	ae = 0
	if base.B2i32(l2 == ae)|base.B2i32(l3 == ae) != 0 {
		d = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+236)))
	if aX&1 == 0 {
		goto x
	}
	if r == 0 {
		goto h
	}
	ak = r
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	a3 = Fn4536(m, 13710980, a2, ak)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[167]))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	m.StepsLeft = b - 1
	a6 = Fn4596(m, 13710980, a4, a5)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	m.StepsLeft = b - 1
	a8 = Fn4578(m, 13710980, l2, l3, c - -64)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = l2
	*(*int32)(unsafe.Add(a, _consts[170])) = l3
	d = f
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto u
d:
	d = 0
	goto a
c:
	x = 0
	y = base.B2i32(l2 != x) & base.B2i32(l3 != x)
	if y == x {
		goto e
	}
	if f == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, _consts[170]))
	if l3 != ba {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, _consts[169]))
	z = 0
	if l3 == z {
		D = z
		goto j
	}
	A = l2
	B = bb
	am = l3
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an == ao {
		goto A
	}
	D = an - ao
j:
	if D == 0 {
		i = f
		goto B
	}
i:
	m.StepsLeft = b - 1
	aq = Fn4536(m, 13710980, l2, l3)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto C
	}
	as = aq
D:
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	i = bd
B:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if l1 == be {
		goto E
	}
F:
	if l4 != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	bh = Fn17356(m, i)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if l4 == 0 {
		goto d
	}
	ax = 0
	if bh != 0 {
		d = ax
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	Fn4966(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = ax
	goto a
w:
	p = 1
	ad = aa - p
	if ad != 0 {
		n = n + p
		o = o + p
		aa = ad
		goto v
	}
	q = l
	goto g
x:
	if r == l3 {
		goto I
	}
J:
	if l4 == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ + 16
	aj = 0
	m.StepsLeft = b - 1
	a0 = Fn4480(m, l4, aj, 8937788, c+48)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	d = aj
	goto a
I:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = 0
	if l3 == s {
		w = s
		goto k
	}
	t = aY
	u = l2
	af = l3
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ag == ah {
		goto L
	}
	w = ag - ah
k:
	if w == 0 {
		ak = l3
		goto y
	}
	goto J
L:
	v = 1
	ai = af - v
	if ai != 0 {
		t = t + v
		u = u + v
		af = ai
		goto K
	}
	w = s
	goto k
e:
	ay = 0
	if base.B2i32(l0 == ay)|base.B2i32(l1 == ay) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	az = Fn4536(m, 13710932, l0, l1)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto M
	}
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if bC != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	aF = Fn4536(m, 13711252, l0, l1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = 0
	if base.B2i32(l3 == aG)|base.B2i32(l2 == aG) != 0 {
		goto f
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(g)+236)))
	if bD&1 != 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bE == l3 {
		goto N
	}
O:
	X = 0
	if l4 == X {
		d = X
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG + aL
	m.StepsLeft = b - 1
	bH = Fn4480(m, l4, 0, 8937788, c+aL)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	d = X
	goto a
A:
	C = 1
	ap = am - C
	if ap != 0 {
		A = A + C
		B = B + C
		am = ap
		goto z
	}
	D = z
	goto j
C:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if bc != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn4536(m, 13711208, l2, l3)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto e
	}
	as = ar
	goto D
P:
	*(*int32)(unsafe.Add(a, _consts[167])) = i
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[169])) = l2
	*(*int32)(unsafe.Add(a, _consts[168])) = bl
	*(*int32)(unsafe.Add(a, _consts[170])) = l3
	d = i
	goto a
E:
	F = 0
	if l1 == F {
		J = F
		goto m
	}
	G = E + 16
	H = l0
	at = l1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if au == av {
		goto R
	}
	J = au - av
m:
	if J == 0 {
		goto P
	}
	goto F
R:
	I = 1
	aw = at - I
	if aw != 0 {
		G = G + I
		H = H + I
		at = aw
		goto Q
	}
	J = F
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 16
	m.StepsLeft = b - 1
	bf = Fn4480(m, l4, 0, 8937788, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto H
M:
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	if y != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[167])) = e
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[168])) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, _consts[169])) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, _consts[170])) = bB
	d = e
	goto a
S:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+236)))
	if bm&1 == 0 {
		goto U
	}
	if K == 0 {
		goto n
	}
	aE = K
V:
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	bs = Fn4536(m, 13710980, br, aE)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	bv = Fn4596(m, 13710980, bt, bu)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	m.StepsLeft = b - 1
	bx = Fn4578(m, 13710980, l2, l3, c - -64)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	goto T
U:
	if l3 == K {
		goto W
	}
X:
	R = 0
	if l4 == R {
		d = R
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bo + 16
	m.StepsLeft = b - 1
	bp = Fn4480(m, l4, 0, 8937788, c+32)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	d = R
	goto a
W:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = 0
	if l3 == L {
		Q = L
		goto o
	}
	N = bn
	O = l2
	aA = l3
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aB == aC {
		goto Z
	}
	Q = aB - aC
o:
	if Q == 0 {
		aE = l3
		goto V
	}
	goto X
Z:
	P = 1
	aD = aA - P
	if aD != 0 {
		N = N + P
		O = O + P
		aA = aD
		goto Y
	}
	Q = L
	goto o
l:
	m.StepsLeft = b - 1
	aM = Fn4536(m, 13710980, l0, l1)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto aa
	}
	aO = aM
ab:
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, _consts[167])) = j
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, _consts[168])) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, _consts[169])) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, _consts[170])) = bP
	d = j
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[167])) = g
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[168])) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, _consts[169])) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, _consts[170])) = bL
	d = g
	goto a
N:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = 0
	if l3 == S {
		W = S
		goto p
	}
	T = bF
	U = l2
	aH = l3
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aI == aJ {
		goto ad
	}
	W = aI - aJ
p:
	if W == 0 {
		goto f
	}
	goto O
ad:
	V = 1
	aK = aH - V
	if aK != 0 {
		T = T + V
		U = U + V
		aH = aK
		goto ac
	}
	W = S
	goto p
q:
	Y = 0
	m.StepsLeft = b - 1
	k = Fn1426(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if k == 0 {
		d = Y
		goto a
	}
	m.StepsLeft = b - 1
	aP = Fn18585(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aQ = Fn4536(m, 13710932, k, aP)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto ae
	}
	aT = aQ
af:
	bS = *(*int32)(unsafe.Add(a, uint32(aT)))
	h = bS
r:
	m.StepsLeft = b - 1
	Fn4966(m, k)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	if h == 0 {
		d = Y
		goto a
	}
	if y != 0 {
		goto ag
	}
s:
	*(*int32)(unsafe.Add(a, _consts[167])) = h
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[168])) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, _consts[169])) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, _consts[170])) = bY
	d = h
	goto a
aa:
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if bM != 1 {
		goto q
	}
	m.StepsLeft = b - 1
	aN = Fn4536(m, 13711208, l0, l1)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto q
	}
	aO = aN
	goto ab
ae:
	aR = 0
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if bR != 1 {
		h = aR
		goto r
	}
	m.StepsLeft = b - 1
	aS = Fn4536(m, 13711252, k, aP)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		h = aR
		goto r
	}
	aT = aS
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	m.StepsLeft = b - 1
	bU = Fn4578(m, 13710980, l2, l3, c - -64)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	goto s
	goto s
}
func Fn17381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, br, c, am, bs, bt, bu, an, bv, bw, e, i, ao, ap, bx, by int32
	var aq, bz, bA, q, ar, as, P, at, au, bB, bC, Q, bD, bE, av, aw int32
	var bF, ax, u, v, bG, R, S, bH, ay, az, bI, aA, w, x, bJ, T int32
	var U, bK, aB, aC, aD, aE, bL, bM, aF, bN, bO, aG, bP, aH, y, z int32
	var bQ, V, W, bR, aI, aJ, aK, aL, bS, bT, aM, bU, bV, bW, j, k int32
	var l, X, aN, aO, aP, Y, A, aQ, aR, Z, B, aS, aT, aa, C, aU int32
	var f, g, r, h, bX, D, E, ab, ac, aV, ad, aW, aX, ae, F, G int32
	var H, n, o, p, I, J, aY, aZ, af, a0, a1, a2, K, s, bY, bZ int32
	var a3, a4, b0, b1, b2, a5, b3, b4, b5, b6, b7, ag, ah, L, a6, b8 int32
	var a7, a8, N, O, b9, ai, aj, ca, a9, ba, bb, bc, cb, cc, cd, bd int32
	var ce, cf, cg, ch, ci, cj, ck, be, bf, cl, cm, cn, bg, co, cp, cq int32
	var bh, cr, t, cs, ct, cu, bi, cv, cw, bj, cx, cy, cz, bk, cA, cB int32
	var cC, cD, cE, cF, cG, cH, bl, cI, cJ, cK, bm, cL, cM, bn, cN, bo int32
	var cO, cP, cQ, cR, cS, ak, bp, cT, cU, cV, cW, cX, bq, d int32
	_, _, _, _, _, _, _, _, _, _, _ = bz, bD, bN, bU, b3, ce, co, cA, cL, cO, cW
	al = 0
	br = m.G0
	c = br - 1168
	m.G0 = c
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	if am&16 != 0 {
		d = al
		goto a
	}
	if am&4 != 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bv = *(*int32)(unsafe.Add(a, uint32(an)+12))
	m.StepsLeft = b - 1
	Fn17367(m, bu, an+16, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	base.MemoryFill(m, c+656, int32(0), int32(512))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 101 <= uint32(i) {
		goto p
	}
	if i == 0 {
		goto e
	}
	base.MemoryCopy(m, c+656, e+16, i)
e:
	aw = c + 756
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = 7
	u = bF & 511
	v = ax
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto r
	}
	if u == 0 {
		goto h
	}
	R = aw
	S = ax
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto h
	}
	bH = 55
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bH)
	ay = 1
	R = R + ay
	S = S - ay
	goto s
a:
	m.G0 = c + 1168
	m.StepsLeft = b
	return d
o:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bs != 0 {
		d = al
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = base.B2i32(bt == 0)
	goto a
b:
	m.StepsLeft = b
	return 0
p:
	if 257 <= uint32(i) {
		goto t
	}
	q = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = q + (e + i)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar-85))))
	if as == 0 {
		goto v
	}
	if as != 47 {
		goto w
	}
	P = q + i - 101
	if P < 156 {
		goto x
	}
v:
	at = 2
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au == 0 {
		d = at
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e + Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bC + Q
	m.StepsLeft = b - 1
	bD = Fn4480(m, au, 4096, 8458395, c+Q)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	d = at
	goto a
t:
	ao = 2
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		d = ao
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aq = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + aq
	*(*int32)(unsafe.Add(a, uint32(c))) = by + aq
	m.StepsLeft = b - 1
	bz = Fn4480(m, ap, 4096, 8458395, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	d = ao
	goto a
x:
	if P != 0 {
		goto y
	}
z:
	av = 100 - q
	if av == 0 {
		goto e
	}
	base.MemoryCopy(m, c+656, ar-84, av)
	goto e
w:
	q = q + 1
	goto u
y:
	base.MemoryCopy(m, c+1001, e+16, P)
	goto z
A:
	az = c + 780
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = 11
	w = bI
	x = aA
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto C
	}
	if w == 0 {
		goto D
	}
	T = az
	U = aA
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		aC = -1
		goto i
	}
	bK = 55
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bK)
	aB = 1
	T = T + aB
	U = U - aB
	goto E
r:
	bG = u&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(v+(aw-1)))) = uint8(bG)
	u = int32(uint32(u) >> 3)
	v = v - 1
	goto q
h:
	goto A
F:
	if aC == -1 {
		goto G
	}
	aG = c + 792
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = 11
	y = bP
	z = aH
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto I
	}
	if y == 0 {
		goto J
	}
	V = aG
	W = aH
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		aJ = -1
		goto j
	}
	bR = 55
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bR)
	aI = 1
	V = V + aI
	W = W - aI
	goto K
C:
	bJ = w&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(x+(az-1)))) = uint8(bJ)
	w = int32(uint32(w) >> 3)
	x = x - 1
	goto B
i:
	goto F
D:
	aC = 0
	goto i
G:
	aD = 2
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aE == 0 {
		d = aD
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + aF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bM + aF
	m.StepsLeft = b - 1
	bN = Fn4480(m, aE, 4096, 8458480, c+32)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	d = aD
	goto a
L:
	if aJ == -1 {
		goto M
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	*(*uint8)(unsafe.Add(a, uint32(c)+812)) = uint8(bW)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if j == 0 {
		goto k
	}
	k = c + 813
	l = j + 16
	X = 99
	if (k^l)&3 != 0 {
		goto N
	}
	aN = 0
	if base.B2i32(l&3 == aN)|0 == aN {
		goto O
	}
	f = l
	g = X
	r = 1
	h = k
d:
	if r == 0 {
		K = f
		s = h
		goto f
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(bX == 0)|base.B2i32(uint32(g) < 4) != 0 {
		F = f
		G = h
		H = g
		goto l
	}
	D = f
	E = h
	ab = g
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	aV = -2139062144
	if (16843008-ac|ac)&aV != aV {
		n = D
		o = E
		p = ab
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac
	ad = 4
	aW = E + ad
	aX = D + ad
	ae = ab - ad
	if 3 < uint32(ae) {
		D = aX
		E = aW
		ab = ae
		goto P
	}
	F = aX
	G = aW
	H = ae
l:
	if H == 0 {
		K = F
		s = G
		goto f
	}
	n = F
	o = G
	p = H
c:
	I = n
	J = o
	aY = p
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aZ)
	if aZ == 0 {
		K = I
		s = J
		goto f
	}
	af = 1
	a0 = J + af
	a1 = I + af
	a2 = aY - af
	if a2 != 0 {
		I = a1
		J = a0
		aY = a2
		goto Q
	}
	K = a1
	s = a0
f:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bY)
	m.StepsLeft = b - 1
	bZ = Fn18585(m, K)
	a = m.M
	b = m.StepsLeft
	if uint32(bZ+(s-k)) < 100 {
		goto k
	}
	a3 = 2
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		d = a3
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = b2 + a5
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = b1 + a5
	m.StepsLeft = b - 1
	b3 = Fn4480(m, a4, 4096, 8458101, c+128)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	d = a3
	goto a
I:
	bQ = y&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(z+(aG-1)))) = uint8(bQ)
	y = int32(uint32(y) >> 3)
	z = z - 1
	goto H
j:
	goto L
J:
	aJ = 0
	goto j
M:
	aK = 2
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aL == 0 {
		d = aK
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aM = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e + aM
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bT + aM
	m.StepsLeft = b - 1
	bU = Fn4480(m, aL, 4096, 8458660, c+48)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	d = aK
	goto a
k:
	b5 = 12336
	*(*uint16)(unsafe.Add(a, uint32(c)+919)) = uint16(b5)
	*(*int64)(unsafe.Add(a, uint32(c)+804)) = 2314885530818453536
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	*(*uint8)(unsafe.Add(a, uint32(c)+917)) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(c)+913)) = b7
	ag = c + 656
	ah = 512
	L = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	a7 = c + 804
	a8 = 7
	N = L
	O = a8
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto U
	}
	if N == 0 {
		goto V
	}
	ai = a7
	aj = a8
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 0 {
		ba = -1
		goto m
	}
	ca = 55
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ca)
	a9 = 1
	ai = ai + a9
	aj = aj - a9
	goto W
N:
	F = l
	G = k
	H = X
	goto l
O:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aO)
	if aO == 0 {
		goto X
	}
	aP = 98
	Y = c + 814
	A = j + 17
	if base.B2i32(A&3 == 0)|0 != 0 {
		f = A
		g = aP
		r = 1
		h = Y
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aQ)
	if aQ == 0 {
		n = A
		o = Y
		p = aP
		goto c
	}
	aR = 97
	Z = c + 815
	B = j + 18
	if base.B2i32(B&3 == 0)|0 != 0 {
		f = B
		g = aR
		r = 1
		h = Z
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aS)
	if aS == 0 {
		n = B
		o = Z
		p = aR
		goto c
	}
	aT = 96
	aa = c + 816
	C = j + 19
	if base.B2i32(C&3 == 0)|0 != 0 {
		f = C
		g = aT
		r = 1
		h = aa
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aU)
	if aU == 0 {
		n = C
		o = aa
		p = aT
		goto c
	}
	f = j + 20
	g = 95
	r = 1
	h = c + 817
	goto d
X:
	n = l
	o = k
	p = X
	goto c
S:
	a6 = 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ag = ag + a6
	ah = ah - a6
	L = L + b8
	goto R
Y:
	if ba == -1 {
		goto Z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	cj = Fn3165(m, ci, c+656, 512)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if cj != 512 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cq)+104))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cr != 0 {
		goto ab
	}
ac:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	cR = cQ & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cS != 2 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cT = *(*int32)(unsafe.Add(a, uint32(bp)+180))
	if ak == cT {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bp)+184))
	if ak == cU {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cV == 0 {
		goto ad
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bh
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bq
	d = bq
	goto a
U:
	b9 = N&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(O+(a7-1)))) = uint8(b9)
	N = int32(uint32(N) >> 3)
	O = O - 1
	goto T
m:
	goto Y
V:
	ba = 0
	goto m
Z:
	bb = 2
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bc == 0 {
		d = bb
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bd = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cd + bd
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cc + bd
	m.StepsLeft = b - 1
	ce = Fn4480(m, bc, 4096, 8458566, c - -64)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	d = bb
	goto a
aa:
	be = 2
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bf == 0 {
		d = be
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bg = 16
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cn + bg
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cm + bg
	m.StepsLeft = b - 1
	co = Fn4480(m, bf, 4096, 8584575, c+112)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	d = be
	goto a
ab:
	t = 2
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	ct = Fn17362(m, l0, cs, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if ct == -1 {
		d = t
		goto a
	}
	bi = 0
	m.StepsLeft = b - 1
	cv = Fn17350(m, l0, bi, bi)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if cv == -1 {
		goto ae
	}
	m.StepsLeft = b - 1
	cC = Fn17345(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cG = Fn3181(m, cC, cE, cF, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	if cG != 0 {
		goto af
	}
	bn = c + 144
	base.MemoryFill(m, bn, int32(0), int32(512))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cO = Fn3165(m, cN, bn, (bo+511)&-512-bo)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	goto ac
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bj == 0 {
		d = t
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bk = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cz + bk
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cy + bk
	m.StepsLeft = b - 1
	cA = Fn4480(m, bj, 4096, 8741643, c+80)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	d = t
	goto a
af:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl == 0 {
		d = t
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bm = 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cK + bm
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cJ + bm
	m.StepsLeft = b - 1
	cL = Fn4480(m, bl, 4096, 8584656, c+96)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	d = t
	goto a
ad:
	m.StepsLeft = b - 1
	cW = Fn3155(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	goto n
	goto n
}
func Fn17457(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a5, c, a6, a7, a8, ae, a9, ba, h, r, bb, af, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, i, bl, bm, bn, bo, bp, bq, br, I, bs int32
	var bt, bu, bv, bw, bx, ag, ah, by, bz, J, K, bA, ai, L, aj, u int32
	var v, bB, ak, bC, bD, al, N, am, O, P, an, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, ao, k, ap, bN, bO, Q, R, bP, aq, S, ar, w int32
	var x, bQ, as, bR, bS, at, T, au, U, V, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, av, b2, y, z, j, aw, b3, b4, b5, d, e, b6, ax int32
	var ay, az, b7, aA, aB, b8, b9, aC, ca, aD, cb, A, B, C, cc, aE int32
	var aF, s, W, cd, ce, cf, cg, ch, aG, aH, D, aI, aJ, aK, ci, aL int32
	var aM, cj, n, f, g, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, aN, l, aO, cC, cD, X, Y, cE, aP int32
	var Z, aQ, E, F, cF, aR, cG, cH, aS, aa, aT, ab, ac, cI, o, cJ int32
	var G, cK, cL, t, cM, cN, aU, cO, cP, cQ, cR, cS, cT, p, aV, cU int32
	var aW, cV, q, aX, cW, aY, cX, aZ, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, a0, a1, a2, c8, c9, da, db, dc, dd, ad, a3, de, df, dg int32
	var dh, di, a4, dj, dk, dl, dm, dn int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bc, bj, bq, bw, by, bK, bN, b0, cc, cq, cz, cC, c0, c4, dh, dk
	H = 0
	a5 = m.G0
	c = a5 - 304
	m.G0 = c
	base.MemoryFill(m, c+168, H, int32(112))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = H
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = c + 164
	m.StepsLeft = b - 1
	a7 = Fn710(m, a6, 8804441, c+144)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == -1 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	h = ae - ba
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto A
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if be != 1 {
		goto k
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(r)+236)))
	if bf&128 != 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	bj = Fn528(m, bi, 0, 8399079, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
d:
	m.G0 = c + 304
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
A:
	bb = *(*int32)(unsafe.Add(a, _consts[176]))
	af = 0
	m.StepsLeft = b - 1
	bc = Fn528(m, bb, af, 8455263, af)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto d
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	bm = Fn17353(m, i+16, bl)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+164))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	bt = Fn17353(m, I+16, bs)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto C
	}
	ag = r + 36
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ah == 0 {
		goto D
	}
	J = ah
E:
	K = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(K+(bA|J)<<2)))
	if ai == -1 {
		goto l
	}
	L = ai + K
	aj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aj == i {
		O = L
		goto m
	}
	u = L
	v = aj
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(bB != J) != 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ak != bC {
		goto n
	}
	m.StepsLeft = b - 1
	bD = Fn18572(m, v+16, i+16, ak)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		O = u
		goto m
	}
n:
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if al == -1 {
		goto l
	}
	N = al + K
	am = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if am != i {
		u = N
		v = am
		goto F
	}
	O = N
m:
	P = O
G:
	if P != 0 {
		goto H
	}
I:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bG
	bJ = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	bK = Fn528(m, bJ, 0, 8792439, c+48)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto d
B:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	bo = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn
	bp = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	bq = Fn528(m, bp, 0, 8792509, c+16)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
C:
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bu
	bv = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	bw = Fn528(m, bv, 0, 8792586, c+32)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
J:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = bM + 36
	k = *(*int32)(unsafe.Add(a, uint32(c)+164))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ap == 0 {
		goto K
	}
	Q = ap
L:
	R = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(R+(bP|Q)<<2)))
	if aq == -1 {
		goto o
	}
	S = aq + R
	ar = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if ar == k {
		U = S
		goto p
	}
	w = S
	x = ar
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bQ != Q) != 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as != bR {
		goto q
	}
	m.StepsLeft = b - 1
	bS = Fn18572(m, x+16, k+16, as)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		U = w
		goto p
	}
q:
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if at == -1 {
		goto o
	}
	T = at + R
	au = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if au != k {
		w = T
		x = au
		goto M
	}
	U = T
p:
	V = U
N:
	if V == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+106)))
	if bU&4 != 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bW
	bZ = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	b0 = Fn528(m, bZ, 0, 8792088, c+128)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto d
D:
	m.StepsLeft = b - 1
	by = Fn4520(m, i)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = bz
	goto E
l:
	P = 0
	goto G
H:
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(an)+106)))
	if bE&4 == 0 {
		goto J
	}
	goto I
r:
	av = *(*int32)(unsafe.Add(a, uint32(c)+164))
	b2 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = av + 16
	y = c + 152
	z = c + 156
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	switch aw - 1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
h:
	d = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(e) <= 91 {
		goto Q
	}
	if uint32(e) <= 236 {
		goto R
	}
	if uint32(e) <= 240 {
		goto S
	}
	if uint32(e) < 244 {
		goto T
	}
	aA = 7
	aB = 8530958
	if e != 244 {
		f = aA
		g = aB
		goto b
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -112 <= b8 {
		f = aA
		g = aB
		goto b
	}
s:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= ci {
		goto c
	}
	aL = 2
U:
	aM = aL + d
	cj = int32(*(*int8)(unsafe.Add(a, uint32(aM)+1)))
	if -64 <= cj {
		goto c
	}
	n = aM + 1
f:
	d = n + 1
	goto e
K:
	m.StepsLeft = b - 1
	bN = Fn4520(m, k)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Q = bO
	goto L
o:
	V = 0
	goto N
V:
	if 2 <= uint32(f) {
		goto W
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+237)))
	if ct&1 == 0 {
		o = an
		goto t
	}
	m.StepsLeft = b - 1
	cu = Fn17360(m, h)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == -1 {
		goto X
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = cB + 36
	l = *(*int32)(unsafe.Add(a, uint32(c)+160))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aO == 0 {
		goto Y
	}
	X = aO
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(Y+(cE|X)<<2)))
	if aP == -1 {
		goto u
	}
	Z = aP + Y
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if aQ == l {
		ab = Z
		goto v
	}
	E = Z
	F = aQ
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if base.B2i32(F == 0)|base.B2i32(cF != X) != 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aR != cG {
		goto w
	}
	m.StepsLeft = b - 1
	cH = Fn18572(m, F+16, l+16, aR)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		ab = E
		goto v
	}
w:
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aS == -1 {
		goto u
	}
	aa = aS + Y
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aT != l {
		E = aa
		F = aT
		goto aa
	}
	ab = aa
v:
	ac = ab
ab:
	if ac == 0 {
		goto ac
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	o = cI
t:
	base.MemoryCopy(m, c+168, o, int32(112))
	m.StepsLeft = b - 1
	Fn17533(m, c+192)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+164))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cK&64 == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = G
	t = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if t != 0 {
		goto af
	}
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if aU != 0 {
		goto ah
	}
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if cQ == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	cS = Fn17368(m, o, c+168, c+284)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if cS != -1 {
		a0 = p
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aV&64 != 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = cU - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto i
	}
	if aV&128 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4966(m, p)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if q == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aX&64 != 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = cW - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto g
	}
	if aX&128 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn4966(m, q)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if aZ != 0 {
		goto am
	}
an:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	c0 = Fn3155(m, cZ, 3)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c2
	c3 = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	c4 = Fn528(m, c3, 0, 8515931, c+96)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.StepsLeft = b - 1
	Fn4966(m, c6)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c+280))) = g
	goto V
P:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b4 != 46 {
		goto h
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if b5 != 46 {
		goto h
	}
	f = 3
	g = 8703253
	goto b
O:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b3 != 46 {
		goto h
	}
	f = 4
	g = 8703225
	goto b
ao:
	f = 7
	g = 8530958
	goto b
c:
	goto ao
j:
	aL = 1
	goto U
ap:
	aG = 4
	aH = 8703225
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if D == 0 {
		f = aG
		g = aH
		goto b
	}
	if uint32(D) < 46 {
		d = s
		goto e
	}
	if D != 46 {
		goto aq
	}
	aI = 3
	aJ = 8703253
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aK == 47 {
		f = aI
		g = aJ
		goto b
	}
	if aK != 0 {
		d = s
		goto e
	}
	f = aI
	g = aJ
	goto b
T:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= ch {
		goto c
	}
	goto s
ar:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((cg+112)&255) {
		goto c
	}
	goto s
as:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= cf {
		goto c
	}
	goto j
y:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= ce {
		goto c
	}
	goto j
at:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= cd {
		goto c
	}
	n = d + 1
	goto f
au:
	s = d + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(W) < 46 {
		d = s
		goto e
	}
	if W == 46 {
		goto ap
	}
	if 48 <= uint32(W) {
		d = s
		goto e
	}
	f = 2
	g = 8616039
	goto b
av:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b9 == 47 {
		goto aw
	}
	A = j
	B = aw
ax:
	C = 1
	cc = base.B2i32(d+C+(A^-1) == B)
	if d+C+(A^-1) == B {
		goto ay
	}
	aE = 7
az:
	if d+C+(A^-1) == B {
		goto aA
	}
	aF = 8530958
aB:
	f = aE
	g = aF
	goto b
Q:
	if uint32(e) <= 41 {
		goto aC
	}
	if uint32(e) <= 47 {
		goto aD
	}
	if e != 63 {
		n = d
		goto f
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b6 == 47 {
		goto aE
	}
	ay = j
aF:
	*(*int32)(unsafe.Add(a, uint32(z))) = d + 1 + (ay ^ -1)
	az = 0
	f = az
	g = az
	goto b
aC:
	if uint32(e) <= 12 {
		goto aG
	}
	if uint32(e) < 26 {
		goto c
	}
	n = d
	goto f
aG:
	if e == 0 {
		goto av
	}
	goto c
aD:
	if e == 47 {
		goto au
	}
	if e != 42 {
		n = d
		goto f
	}
	f = 6
	g = 8541216
	goto b
aE:
	ax = j + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	ay = ax
	goto aF
R:
	if uint32(e) <= 193 {
		goto aH
	}
	if uint32(e) < 224 {
		goto at
	}
	if e != 224 {
		goto y
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b7&224 != 160 {
		goto c
	}
	goto j
aH:
	if e == 92 {
		goto aI
	}
	if base.I32_extend8_s(e) < 0 {
		goto c
	}
	n = d
	goto f
aI:
	f = 5
	g = 8616028
	goto b
S:
	switch e - 237 {
	case 0:
		goto as
	default:
		goto y
	case 3:
		goto ar
	}
aw:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = j + aC
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = ca - aC
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	A = cb
	B = aD
	goto ax
ay:
	aE = C
	goto az
aA:
	aF = 0
	goto aB
aq:
	if 48 <= uint32(D) {
		d = s
		goto e
	}
	f = aG
	g = aH
	goto b
W:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cl
	cp = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	cq = Fn528(m, cp, 0, 8792171, c - -64)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
X:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cx
	cy = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	cz = Fn528(m, cy, 0, 8646865, c+112)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto d
Y:
	m.StepsLeft = b - 1
	cC = Fn4520(m, l)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = cD
	goto Z
u:
	ac = 0
	goto ab
ac:
	o = 0
	goto t
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cL + 1
	goto ae
af:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cM&64 == 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = t
	goto ag
aJ:
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cN + 1
	goto aK
ah:
	m.StepsLeft = b - 1
	cO = Fn5023(m, aU)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cO
	goto ai
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	m.StepsLeft = b - 1
	a2 = Fn4571(m, a1+36, a0, c+288)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if a2 != 0 {
		goto aL
	}
aM:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+236)))
	df = de | 2
	*(*uint16)(unsafe.Add(a, uint32(a3)+236)) = uint16(df)
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	dh = Fn17527(m, dg, c+284)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if a4 != 0 {
		goto aN
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+216))
	a0 = cR
	goto x
ak:
	m.StepsLeft = b - 1
	Fn18598(m, p)
	a = m.M
	b = m.StepsLeft
	goto i
al:
	m.StepsLeft = b - 1
	Fn18598(m, q)
	a = m.M
	b = m.StepsLeft
	goto g
am:
	m.StepsLeft = b - 1
	Fn4966(m, aZ)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto an
aL:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+40)))
	if c9&128 != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dc = Fn4997(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ad = dc
aP:
	*(*int32)(unsafe.Add(a, uint32(a2))) = ad
	base.MemoryCopy(m, ad, c+168, int32(112))
	goto aM
aO:
	m.StepsLeft = b - 1
	da = Fn4964(m, 112)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ad = da
	goto aP
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a4
	dj = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	dk = Fn528(m, dj, 0, 8515931, c+80)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.StepsLeft = b - 1
	Fn4966(m, dm)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto z
	goto z
}
func Fn17646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bf, f, Q, bg, bh, bi, R, am, bj, A, bk, bl, an, ao, bm int32
	var ap, bn, h, u, S, aq, ar, as, bo, T, U, V, W, bp, at, au int32
	var bq, av, X, br, bs, aw, ax, bt, ay, az, aA, aB, bu, bv, i, bw int32
	var bx, by, bz, bA, n, aC, B, aD, d, g, C, bB, aE, D, Y, E int32
	var bC, aF, F, Z, G, bD, aa, H, ab, I, bE, aG, aH, j, k, v int32
	var bF, J, ac, bG, aI, aJ, aK, aL, ad, aM, ae, o, p, K, aN, bH int32
	var aO, aP, q, bI, r, w, bJ, aQ, bK, aR, bL, c, af, ag, ah, bM int32
	var bN, bO, bP, bQ, aS, bR, aT, bS, aU, bT, aV, bU, ai, aW, aX, aY int32
	var aZ, a0, bV, a1, bW, bX, s, e, t, x, aj, y, ak, L, bY, bZ int32
	var a2, b0, b1, b2, a3, b3, a4, al, b4, b5, a5, l, a6, a7, b6, b7 int32
	var b8, b9, ca, cb, cc, N, a8, cd, a9, ba, ce, cf, cg, ch, ci, bb int32
	var O, cj, ck, bc, bd, cl, P, cm, cn, be, co, cp, cq int32
	var cr int64
	_, _ = bP, b8
	z = 0
	bf = m.G0
	f = bf - 32
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto q
	}
	at = 1
	if Q != at {
		goto r
	}
	X = l0 + 48
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if br == 6 {
		goto s
	}
	aw = 1
	m.StepsLeft = b - 1
	ax = Fn690(m, X, aw)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ax != 0 {
		n = ax
		goto d
	}
	ay = X
	az = 9
	aA = aw
	aB = 4
t:
	m.StepsLeft = b - 1
	Fn673(m, az, aA, 0, aB, ay)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8455562, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
g:
	co = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	Fn683(m, co, 1, 8674041, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
j:
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = y - 32
	m.StepsLeft = b - 1
	L = Fn4761(m, aj, e)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if base.B2i32(t == 0)|base.B2i32(e != 8) != 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[179]))
	if x != bZ {
		goto e
	}
	cr = *(*int64)(unsafe.Add(a, uint32(L)))
	if cr != 7308057374787985247 {
		goto e
	}
	m.StepsLeft = b - 1
	a2 = Fn183(m, t)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if a2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4682(m, ak)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	N = a2
	a8 = 776
u:
	*(*int32)(unsafe.Add(a, uint32(y-24))) = a8
	m.StepsLeft = b - 1
	Fn4966(m, L)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a9 = y - 16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba != 0 {
		goto v
	}
w:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+32)) = O
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if cj&64 != 0 {
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ck + 1
	bc = 262
y:
	*(*int32)(unsafe.Add(a, uint32(bb)+40)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	cl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+48)) = P
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if cm&64 != 0 {
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cn + 1
	be = 262
A:
	*(*int32)(unsafe.Add(a, uint32(bd)+56)) = be
	*(*int32)(unsafe.Add(a, uint32(y-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = N
	*(*int32)(unsafe.Add(a, uint32(y-12))) = x
	goto b
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bV = *(*int32)(unsafe.Add(a, _consts[180]))
	if a0 != 0 {
		goto C
	}
	a1 = bV
D:
	m.StepsLeft = b - 1
	bW = Fn719(m, l1, a1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto b
	}
	s = l1
	e = af
	t = ai
	x = ah
	aj = ag
	goto j
k:
	s = l0 + 16
	e = aW
	t = aX
	x = aY
	aj = aZ
	goto j
l:
	m.StepsLeft = b - 1
	ah = Fn3245(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if ah == 0 {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aU&64 != 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = bT - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto h
	}
	if aU&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
h:
	ai = 0
	if l2 == ai {
		goto B
	}
	aW = af
	aX = ai
	aY = ah
	aZ = ag
	goto k
d:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(aC) < 2 {
		goto g
	}
	B = n + 16
	aD = B + aC
	d = B
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD-2) < uint32(d) {
		goto g
	}
	g = aD - 1 - d
	C = 0
	if base.B2i32(d&3 == C)|base.B2i32(g == C) == C {
		goto H
	}
	j = d
	k = g
	v = base.B2i32(g != C)
f:
	if v == 0 {
		goto m
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(58 == bF)|base.B2i32(uint32(k) < 4) == 0 {
		goto I
	}
	aM = j
	ae = k
J:
	if ae == 0 {
		goto m
	}
	o = aM
	p = ae
c:
	K = o
	aN = p
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 58 == bH {
		goto L
	}
	aO = 1
	aP = aN - aO
	if aP != 0 {
		K = K + aO
		aN = aP
		goto K
	}
m:
	q = 0
M:
	if q == 0 {
		goto g
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bI != 58 {
		d = q + 1
		goto G
	}
	r = q - B
	m.StepsLeft = b - 1
	w = Fn5014(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	aQ = w + 16
	if r != 0 {
		goto N
	}
O:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(r+aQ))) = uint8(bK)
	aR = 2
	bL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = w
	af = bL - r - aR
	ag = q + aR
	goto l
n:
	if u != 0 {
		goto i
	}
	n = h
	goto d
o:
	if u != 0 {
		goto P
	}
	if i == 0 {
		n = h
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if by&64 == 0 {
		goto Q
	}
R:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = h
	af = bA
	ag = i + 16
	goto l
S:
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	i = bv
	goto o
q:
	if Q == 1 {
		goto T
	}
	R = Q
U:
	if uint32(R-3) <= 4294967293 {
		goto V
	}
	A = l0 + 48
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bk - 6 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
	an = 1
	m.StepsLeft = b - 1
	ao = Fn690(m, A, an)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ao == 0 {
		goto Y
	}
	ap = ao
Z:
	h = ap
	u = 0
aa:
	if R == 1 {
		goto n
	}
	S = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 6 {
		goto S
	}
	if aq == 1 {
		goto n
	}
	ar = 2
	m.StepsLeft = b - 1
	as = Fn690(m, S, ar)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if as != 0 {
		i = as
		goto o
	}
	T = 9
	U = S
	V = ar
	W = 5
p:
	m.StepsLeft = b - 1
	Fn673(m, T, V, 0, W, U)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
T:
	m.StepsLeft = b - 1
	Fn4499(m, 8192, 8755372, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[17]))
	if bh != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = bi
	goto U
a:
	m.StepsLeft = b
	return
V:
	am = 1
	m.StepsLeft = b - 1
	Fn672(m, am, 2)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	T = am
	U = z
	V = z
	W = 0
	goto p
X:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	h = z
	u = bn
	goto aa
Y:
	T = 9
	U = A
	V = an
	W = 34
	goto p
W:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = bl
	goto Z
r:
	au = 1
	m.StepsLeft = b - 1
	Fn672(m, au, au)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	av = 0
	ay = av
	az = at
	aA = z
	aB = av
	goto t
s:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	n = bs
	goto d
P:
	if i == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aW = bw
	aX = u
	aY = bx
	aZ = i + 16
	goto k
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
	goto R
H:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bB == 58 {
		goto ab
	}
	aE = 1
	D = g - aE
	Y = 0
	E = d + aE
	if base.B2i32(E&3 == Y)|base.B2i32(D == Y) != 0 {
		j = E
		k = D
		v = base.B2i32(D != Y)
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bC == 58 {
		o = E
		p = D
		goto c
	}
	aF = 2
	F = g - aF
	Z = 0
	G = d + aF
	if base.B2i32(G&3 == Z)|base.B2i32(F == Z) != 0 {
		j = G
		k = F
		v = base.B2i32(F != Z)
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bD == 58 {
		o = G
		p = F
		goto c
	}
	aa = 3
	H = g - aa
	ab = 0
	I = d + aa
	if base.B2i32(I&aa == ab)|base.B2i32(H == ab) != 0 {
		j = I
		k = H
		v = base.B2i32(H != ab)
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bE == 58 {
		o = I
		p = H
		goto c
	}
	aG = 4
	aH = g - aG
	j = d + aG
	k = aH
	v = base.B2i32(aH != 0)
	goto f
ab:
	o = d
	p = g
	goto c
I:
	J = j
	ac = k
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	aI = bG ^ 976894522
	aJ = -2139062144
	if (16843008-aI|aI)&aJ != aJ {
		o = J
		p = ac
		goto c
	}
	aK = 4
	aL = J + aK
	ad = ac - aK
	if 3 < uint32(ad) {
		J = aL
		ac = ad
		goto ac
	}
	aM = aL
	ae = ad
	goto J
L:
	q = K
	goto M
N:
	base.MemoryCopy(m, aQ, B, r)
	goto O
E:
	bN = *(*int32)(unsafe.Add(a, _consts[17]))
	if bN == 0 {
		goto ad
	}
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aS&64 != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = bR - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto b
	}
	if aS&128 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	bO = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	bP = Fn528(m, bO, 0, 8423178, f)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
C:
	a1 = a0
	goto D
e:
	m.StepsLeft = b - 1
	a3 = Fn4536(m, x+44, L, e)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto ag
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.StepsLeft = b - 1
	Fn4682(m, ak)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	N = cb
	a8 = 0
	goto u
ag:
	m.StepsLeft = b - 1
	Fn4966(m, L)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	a4 = e & -8
	al = a4 + 24
	if 32769 <= uint32(al) {
		goto ah
	}
	a5 = f - (a4+39)&-16
	m.G0 = a5
	l = a5
ai:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	a6 = l + 16
	if e != 0 {
		goto aj
	}
ak:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+e))) = uint8(a7)
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	b7 = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	b8 = Fn528(m, b7, a7, 8423085, f+16)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if uint32(al) < 32769 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, l)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
ah:
	m.StepsLeft = b - 1
	b4 = Fn5014(m, al)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	l = b4
	goto ai
aj:
	base.MemoryCopy(m, a6, aj, e)
	goto ak
v:
	m.StepsLeft = b - 1
	Fn17609(m, ba)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4682(m, cf+32)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4682(m, ch+48)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto w
x:
	bc = 6
	goto y
z:
	be = 6
	goto A
}
func Fn17956(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, c, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, d, W, n, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, o, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, p, av, f, aw, ax, q, ay, j, az, aA, r int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, e, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, k, s, t, a1, a2 int32
	var a3, a4, g, a5, a6, u, a7, a8, a9, ba, l, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, h, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, i, bz, bA, v, bB, bC, bD, bE, bF, w int32
	_, _, _, _, _, _, _ = P, Y, ak, as, a8, be, bs
	x = 0
	y = m.G0
	c = y - 112
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(x)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 111
	m.StepsLeft = b - 1
	A = Fn710(m, z, 8765743, c+96)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[181]))
	if C != 2 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if E == 1 {
		goto l
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+111)))
	if G == 1 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn17945(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[183]))
	if d == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, _consts[184]))
	ab = *(*int32)(unsafe.Add(a, _consts[185]))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, 13711588, aa, d, ab)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af&64 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ag - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	if ad != -1 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, _consts[183]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, 13711588)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = 1
	am = *(*int32)(unsafe.Add(a, _consts[183]))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ao
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8914007, c+80)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn17936(m, 2, 8572172)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	m.StepsLeft = b - 1
	Fn17934(m, 8437278)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	aq = *(*int32)(unsafe.Add(a, _consts[183]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, 13711588)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[181]))
	if au != 2 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, _consts[187]))
	if f != 0 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, _consts[184]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if az&64 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	r = aA - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	if r != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4966(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[184])) = 0
	aC = *(*int32)(unsafe.Add(a, _consts[186]))
	aD = *(*int32)(unsafe.Add(a, _consts[188]))
	aE = *(*int32)(unsafe.Add(a, _consts[183]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, 13711588, aC, aD)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, _consts[183]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	m.StepsLeft = b - 1
	e = m.T0[aO].(func(*base.Module, int32) int32)(m, 13711588)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = e
	if e == 0 {
		goto s
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if aV != 1 {
		h = e
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if aW == 0 {
		goto t
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
	if a0 == 0 {
		h = e
		goto c
	}
h:
	k = e
	s = -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s + 1
	if t == 0 {
		h = k
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[183]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, 13711588, k)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[184]))
	if a3 != 0 {
		h = g
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a5&64 != 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	u = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4966(m, g)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
i:
	a8 = 13711544
	*(*int32)(unsafe.Add(a, _consts[184])) = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[183]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	m.StepsLeft = b - 1
	l = m.T0[ba].(func(*base.Module, int32) int32)(m, 13711588)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = l
	if l != 0 {
		k = l
		s = t
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, _consts[183]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32) int32)(m, 13711588)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = 1
	bg = *(*int32)(unsafe.Add(a, _consts[17]))
	if bg != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, _consts[183]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bj
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8913658, c - -64)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
m:
	H = *(*int32)(unsafe.Add(a, _consts[184]))
	I = *(*int32)(unsafe.Add(a, _consts[183]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 13711588, H)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[183]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32) int32)(m, 13711588)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = 1
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	if R == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	S = *(*int32)(unsafe.Add(a, _consts[183]))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8913953, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto w
n:
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, 13711588)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	p = 0
	m.StepsLeft = b - 1
	Fn18325(m, p, 2, 8572300, p)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aw&64 != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	q = ax - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, _consts[187])) = 0
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[181])) = 1
	aI = *(*int32)(unsafe.Add(a, _consts[17]))
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[183]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	aL = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8913619, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[181])) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[17]))
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[183]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aT
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8913811, c+32)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	bl = *(*int32)(unsafe.Add(a, _consts[185]))
	bm = *(*int32)(unsafe.Add(a, _consts[183]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32) int32)(m, 13711588, h, c+104, bl)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == -1 {
		goto x
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if i == 0 {
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bz&64 != 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	v = bA - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4966(m, i)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
d:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	if bC == 1 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	bE = Fn17933(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto A
	}
	w = 3
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
t:
	aX = *(*int32)(unsafe.Add(a, _consts[183]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	if aY != 0 {
		goto h
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
	if aZ != 0 {
		goto h
	}
	h = e
	goto c
x:
	bq = *(*int32)(unsafe.Add(a, _consts[183]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	m.StepsLeft = b - 1
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, 13711588)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[17]))
	if bu != 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[183]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bx
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8913903, c+48)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
y:
	bD = 1
	*(*uint8)(unsafe.Add(a, _consts[193])) = uint8(bD)
	goto z
A:
	w = 2
	goto B
}
func Fn18611(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aB, bi, b, v, aC, aD, aE, aF, aG, bj, aH, t, L, aI, bk, aJ int32
	var u, N, aK, h, f, aL, i, aM, aN, aO int32
	var aP, j, p, g, aQ, aR, q, aS, r, aT, O, aU, aV, aW, P, Q int64
	var aX, bl, R, S, T, aY, aZ, a0, U, V, bm, bn, w, x, W, X int64
	var Y, a1, a2, e, y, z, a3, a4, A, B, Z, aa, C, D, ab, E int64
	var a5, ac, F, ad, ae, a6, af, ag, a7, ah, ai, aj, ak, a8, al, am int64
	var an, ao, a9, G, H, I, ap, aq, J, k, l, n, o, ba, ar, as int64
	var bb, at, au, bc, av, aw, bd, ax, ay, bo, bp, bq, br, bs, bt, bu int64
	var bv, az, K, s, be, aA, bf, bg, bh, c, d int64
	_, _ = bj, bk
	aB = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	aP = 281474976710655
	j = l4 & aP
	p = (l2 ^ l4) & int64(-9223372036854775807-1)
	g = l2 & aP
	aQ = int64(uint64(g) >> 32)
	aR = 48
	v = 32767
	aC = base.I32_wrap_i64(int64(uint64(l4)>>(uint(aR)%64))) & v
	aD = base.I32_wrap_i64(int64(uint64(l2)>>(uint(aR)%64))) & v
	if base.B2i32(4294934529 < uint32(aC-v))&base.B2i32(4294934530 <= uint32(aD-v)) != 0 {
		w = l1
		x = l3
		N = aB
		W = j
		X = g
		Y = aQ
		goto b
	}
	q = l2 & 9223372036854775807
	aS = 9223090561878065152
	if q == aS {
		goto i
	}
	aE = base.B2i32(uint64(q) < uint64(aS))
j:
	if aE == 0 {
		goto k
	}
	r = l4 & 9223372036854775807
	aT = 9223090561878065152
	if r == aT {
		goto l
	}
	aF = base.B2i32(uint64(r) < uint64(aT))
m:
	if aF == 0 {
		goto n
	}
	if l1|(q^9223090561878065152) == 0 {
		goto o
	}
	if l3|(r^9223090561878065152) == 0 {
		goto p
	}
	if l1|q == 0 {
		goto q
	}
	if r|l3 == 0 {
		goto r
	}
	if uint64(q) <= 281474976710655 {
		goto s
	}
	R = l1
	L = aB
	S = g
	T = aQ
t:
	if 281474976710655 < uint64(r) {
		w = R
		x = l3
		N = L
		W = j
		X = S
		Y = T
		goto b
	}
	aI = b - -64
	bk = base.B2i32(j == 0)
	if j == 0 {
		goto u
	}
	aY = j
v:
	if j == 0 {
		goto w
	}
	aZ = 0
x:
	aJ = base.I32_wrap_i64(base.I64_clz(aY) + aZ)
	u = aJ - 15
	if u&64 != 0 {
		goto y
	}
	if u == 0 {
		U = l3
		V = j
		goto c
	}
	a0 = base.I64_extend_i32_u(u)
	U = l3 << (uint(a0) % 64)
	V = j<<(uint(a0)%64) | int64(uint64(l3)>>(uint(base.I64_extend_i32_u(64-u))%64))
c:
	*(*int64)(unsafe.Add(a, uint32(aI))) = U
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = V
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	w = R
	x = bn
	N = L - aJ + 16
	W = bm
	X = S
	Y = T
b:
	aK = aC + aD + N - 16383
	a1 = 15
	a2 = W << (uint(a1) % 64)
	e = 32
	y = int64(uint64(a2)>>(uint(e)%64)) | 2147483648
	z = int64(uint64(w) >> (uint(e) % 64))
	a3 = y * z
	a4 = x << (uint(a1) % 64)
	A = int64(uint64(a4) >> (uint(e) % 64))
	B = Y | 65536
	Z = a3 + A*B
	aa = 4294967295
	C = (int64(uint64(x)>>49) | a2) & aa
	D = X & aa
	ab = Z + C*D
	E = a4 & 4294934528
	a5 = E * D
	ac = a5 + z*A
	F = w & aa
	ad = ac + C*F
	ae = ab + (base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(a5))) + base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ac))))
	a6 = C * B
	af = a6 + y*D
	ag = ae + af<<(uint(e)%64)
	a7 = B * E
	ah = a7 + A*D
	ai = ah + F*y
	aj = ai + C*z
	ak = ag + (int64(uint64(aj)>>(uint(e)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(aj) < uint64(ai)))+(base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(a7)))+base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(ah)))))<<(uint(e)%64))
	a8 = z * E
	al = a8 + F*A
	am = ad + (int64(uint64(al)>>(uint(e)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(a8)))<<(uint(e)%64))
	an = am + aj<<(uint(e)%64)
	ao = ak + (base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(ad))) + base.I64_extend_i32_u(base.B2i32(uint64(an) < uint64(am))))
	a9 = al << (uint(e) % 64)
	G = a9 + F*E
	H = an + base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(a9)))
	I = ao + base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(an)))
	ap = base.I64_extend_i32_u(base.B2i32(uint64(Z) < uint64(a3))) + base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(Z))) + y*B + base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(ab))) + (base.I64_extend_i32_u(base.B2i32(uint64(af) < uint64(a6)))<<(uint(e)%64) | int64(uint64(af)>>(uint(e)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(ae))) + base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(ag))) + base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(ak))) + base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(ao)))
	if base.B2i32(ap&281474976710656 == 0) == 0 {
		goto z
	}
	aq = 63
	J = 1
	k = G << (uint(J) % 64)
	l = int64(uint64(G)>>(uint(aq)%64)) | H<<(uint(J)%64)
	n = ap<<(uint(J)%64) | int64(uint64(I)>>(uint(aq)%64))
	o = I<<(uint(J)%64) | int64(uint64(H)>>(uint(aq)%64))
	h = aK
A:
	if 32767 <= h {
		goto B
	}
	if h <= 0 {
		goto C
	}
	az = k
	K = l
	s = o
	be = n&281474976710655 | base.I64_extend_i32_u(h)<<48
D:
	aA = be | p
	bf = 0
	if K == int64(-9223372036854775807-1) {
		goto E
	}
	aO = base.B2i32(bf <= K)
F:
	if aO == 0 {
		goto G
	}
	if base.B2i32(az|(K^int64(-9223372036854775807-1)) == 0) == 0 {
		goto H
	}
	bh = s + s&1
	c = bh
	d = aA + base.I64_extend_i32_u(base.B2i32(uint64(bh) < uint64(s)))
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 96
	return
i:
	aE = base.B2i32(l1 == 0)
	goto j
k:
	c = l1
	d = l2 | 140737488355328
	goto a
l:
	aF = base.B2i32(l3 == 0)
	goto m
n:
	c = l3
	d = l4 | 140737488355328
	goto a
o:
	if r|l3 != 0 {
		c = 0
		d = p | 9223090561878065152
		goto a
	}
	c = 0
	d = 9223231299366420480
	goto a
p:
	O = 0
	if l1|q != O {
		c = O
		d = p | 9223090561878065152
		goto a
	}
	c = O
	d = 9223231299366420480
	goto a
q:
	c = 0
	d = p
	goto a
r:
	c = 0
	d = p
	goto a
s:
	aG = b + 80
	bj = base.B2i32(g == 0)
	if g == 0 {
		goto I
	}
	aU = g
J:
	if g == 0 {
		goto K
	}
	aV = 0
L:
	aH = base.I32_wrap_i64(base.I64_clz(aU) + aV)
	t = aH - 15
	if t&64 != 0 {
		goto M
	}
	if t == 0 {
		P = l1
		Q = g
		goto d
	}
	aW = base.I64_extend_i32_u(t)
	P = l1 << (uint(aW) % 64)
	Q = g<<(uint(aW)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-t))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aG))) = P
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = Q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	R = bl
	L = 16 - aH
	S = aX
	T = int64(uint64(aX) >> 32)
	goto t
I:
	aU = l1
	goto J
K:
	aV = 64
	goto L
M:
	P = 0
	Q = l1 << (uint(base.I64_extend_i32_u(t+-64)) % 64)
	goto d
u:
	aY = l3
	goto v
w:
	aZ = 64
	goto x
y:
	U = 0
	V = l3 << (uint(base.I64_extend_i32_u(u+-64)) % 64)
	goto c
z:
	k = G
	l = H
	n = ap
	o = I
	h = aK + 1
	goto A
B:
	c = 0
	d = p | 9223090561878065152
	goto a
C:
	f = 1 - h
	if !(uint32(f) <= 127) {
		c = 0
		d = p
		goto a
	}
	aL = b + 48
	i = h + 127
	if i&64 != 0 {
		goto N
	}
	if i == 0 {
		ar = k
		as = l
		goto e
	}
	ba = base.I64_extend_i32_u(i)
	ar = k << (uint(ba) % 64)
	as = l<<(uint(ba)%64) | int64(uint64(k)>>(uint(base.I64_extend_i32_u(64-i))%64))
e:
	*(*int64)(unsafe.Add(a, uint32(aL))) = ar
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = as
	aM = b + 32
	if i&64 != 0 {
		goto O
	}
	if i == 0 {
		at = o
		au = n
		goto f
	}
	bb = base.I64_extend_i32_u(i)
	at = o << (uint(bb) % 64)
	au = n<<(uint(bb)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-i))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(aM))) = at
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = au
	aN = b + 16
	if f&64 != 0 {
		goto P
	}
	if f == 0 {
		av = k
		aw = l
		goto g
	}
	bc = base.I64_extend_i32_u(f)
	av = l<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(k)>>(uint(bc)%64))
	aw = int64(uint64(l) >> (uint(bc) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(aN))) = av
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = aw
	if f&64 != 0 {
		goto Q
	}
	if f == 0 {
		ax = o
		ay = n
		goto h
	}
	bd = base.I64_extend_i32_u(f)
	ax = n<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(o)>>(uint(bd)%64))
	ay = int64(uint64(n) >> (uint(bd) % 64))
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	bo = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	br = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	az = base.I64_extend_i32_u(base.B2i32(bo|bp != 0)) | (bq | br)
	K = bs | bt
	s = bu
	be = bv
	goto D
N:
	ar = 0
	as = k << (uint(base.I64_extend_i32_u(h+63)) % 64)
	goto e
O:
	at = 0
	au = o << (uint(base.I64_extend_i32_u(h+63)) % 64)
	goto f
P:
	av = int64(uint64(l) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	aw = 0
	goto g
Q:
	ax = int64(uint64(n) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	ay = 0
	goto h
E:
	aO = base.B2i32(az == bf)
	goto F
G:
	bg = s + 1
	c = bg
	d = aA + base.I64_extend_i32_u(base.B2i32(bg == 0))
	goto a
H:
	c = s
	d = aA
	goto a
}
