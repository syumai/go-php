package p20

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p14"
	"math"
	"unsafe"
)

func Fn114(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ae, i, af, c, ag, C, j, d, ah, f, ai, D, r, aj, E int32
	var F, ak, al, am, an, e, g, s, k, l, G, H, I, ao, ap, J int32
	var K, t, u, L, N, O, P, aq, ar, v, as, Q, R, S, n, T int32
	var U, at, au, w, av, o, x, V, W, X, aw, ax, h, Y, Z, y int32
	var p, z, ay, az, aA, A, B, aa, aB, aC, aD, ab, aE, aF, ac, ad int32
	var aG int32
	_, _, _ = ag, aj, ak
	q = l2
	ae = l3
	i = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = base.B2i32(l1 < i)
	if l1 < i {
		goto d
	}
	C = 2
e:
	if l1 < i {
		goto f
	}
	j = l1
g:
	m.StepsLeft = b - 1
	d = Fn110(m, l0, C, j, c+12, c+11, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 9999 {
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if am == 1 {
		goto i
	}
	e = l4
j:
	if 0 <= f {
		goto k
	}
	if 4294967292 < uint32(f) {
		goto l
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I - f
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ap)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if J == 0 {
		goto n
	}
	K = 2
	t = e + K
	u = d + K
	L = J
o:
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
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	h = O
	Y = aq
p:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ae)
	if Y&1 != 0 {
		goto q
	}
	Z = 43
r:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(Z)
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 10 <= y {
		goto s
	}
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aE)
	aF = y + 48
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(aF)
a:
	ac = d - 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(1) << (uint(ad) % 32)
	m.StepsLeft = b - 1
	Fn99(m, ac)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if aG == d {
		goto t
	}
u:
	m.G0 = c + 16
	m.StepsLeft = b
	return l4
d:
	C = i
	goto e
f:
	j = 17
	goto g
b:
	m.StepsLeft = b
	return 0
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if ai != 0 {
		goto v
	}
	D = 8581403
w:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aj = base.B2i32(r == 73)
	if r == 73 {
		goto x
	}
	E = 8581403
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if r == 73 {
		goto z
	}
	F = 8527406
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	m.StepsLeft = b - 1
	ak = Fn6113(m, l4, j+1, 8426928, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
v:
	D = 8558088
	goto w
x:
	E = D
	goto y
z:
	F = 8530353
	goto A
i:
	an = 45
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(an)
	e = l4 + 1
	goto j
n:
	ax = 48
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ax)
	h = e + 3
	Y = int32(uint32(f) >> 31)
	goto p
B:
	if l == 0 {
		X = g
		goto c
	}
	if k == d {
		goto C
	}
	w = g
D:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(q)
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = w + 1
	x = d + av
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V == 0 {
		X = o
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(V)
	W = 1
	o = o + W
	x = x + W
	goto E
l:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(q)
	ar = 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ar)
	v = e + 2
F:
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
		goto F
	}
	n = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S + n
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	if U != 0 {
		goto H
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(at)
	goto a
I:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f - 1
	goto m
k:
	if uint32(j) < uint32(f) {
		goto I
	}
	g = e
	s = f
	k = d
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == 0 {
		goto B
	}
	if l != 0 {
		goto K
	}
	G = 48
L:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	H = 1
	g = g + H
	s = s - H
	k = k + base.B2i32(l != 0)
	goto J
K:
	G = l
	goto L
H:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	n = n + 1
	goto G
c:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aw)
	goto a
C:
	au = 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(au)
	w = g + 1
	goto D
q:
	Z = 45
	goto r
s:
	p = h + 2
	z = y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 10 <= uint32(z) {
		goto N
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = p
	B = aA
O:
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
	A = A - 1
	B = ab
	goto O
N:
	ay = base.I32_div_u_s(z, int32(10))
	p = p + 1
	z = ay
	goto M
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	goto u
}
func Fn205(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aO, e, D, W, aP, E, aQ, X, aR, aS, aT, f, aU, t, aV int32
	var u, aW, v, aX, w, aY, F, j, Y, Z, aa, ab, G, ac, ad, ae int32
	var H, af, ag, aZ, n, ah, ai, a0, aj, ak, al, a1, a2, am, an, ao int32
	var ap, x, y, z, A, a3, a4, a5, a6, aq, ar, a7, I, o, a8, a9 int32
	var ba, bb, bc, bd, J, be, bf, bg, i, K, bh, p, bi, as, at, bj int32
	var c, bk, au, k, bl, av, aw, ax, ay, bm, q, L, az, d, N, r int32
	var g, aA, bn, bo, bp, bq, br, bs, bt, bu, h, aB, l, bv, aC, O int32
	var bw, aD, P, bx, aE, Q, by, aF, R, bz, aG, S, bA, aH, aI, bB int32
	var T, aJ, bC, aK, aL, B, bD, U, bE, bF, C, V, aM, bG, bH, bI int32
	var aN, bJ, bK, bL, bM, bN, bO, bP int32
	_, _ = ba, bL
	s = 0
	aO = m.G0
	e = aO - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(s)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(D-4) <= 4294967292 {
		goto v
	}
	E = l0 + 48
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aQ == 6 {
		goto w
	}
	m.StepsLeft = b - 1
	aR = Fn2829(m, E, e+12, 1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = aT
y:
	if f == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = f + 16
	if t&3 == 0 {
		j = t
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aV == 0 {
		goto z
	}
	u = f + 17
	if u&3 == 0 {
		j = u
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aW == 0 {
		n = u
		goto c
	}
	v = f + 18
	if v&3 == 0 {
		j = v
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aX == 0 {
		n = v
		goto c
	}
	w = f + 19
	if w&3 == 0 {
		j = w
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aY == 0 {
		n = w
		goto c
	}
	F = f + 20
	if F&3 != 0 {
		n = F
		goto c
	}
	j = F
b:
	Y = j - 5
	Z = j - 4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	G = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = G
		goto A
	}
	ae = ab
	H = G
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aZ != 0 {
		ae = ag
		H = H + af
		goto B
	}
	n = ag
c:
	ah = n - t
C:
	if aU == ah {
		goto j
	}
x:
	x = E
	y = 9
	z = 1
	A = 16
d:
	m.StepsLeft = b - 1
	Fn2807(m, y, z, 0, A, x)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	o = Fn2415(m, f+16, 8446267, 776, 0, I)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if o == 0 {
		goto D
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+48)))
	if a9 != 7 {
		goto E
	}
	m.StepsLeft = b - 1
	bc = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bc
	J = *(*int32)(unsafe.Add(a, uint32(o)+40))
	be = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(J)+20))
	i = bf
	K = bg
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	bL = Fn2379(m, o, 3)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto e
g:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if aq != 0 {
		I = aq
		goto f
	}
	m.StepsLeft = b - 1
	ar = Fn2418(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ar
	I = ar
	goto f
H:
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	a5 = Fn4136(m, an, 8398149, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	I = a5
	goto f
v:
	W = 1
	m.StepsLeft = b - 1
	Fn2806(m, W, 3)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		x = s
		y = W
		z = s
		A = s
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	ai = 1
	if D == ai {
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch a0 - 2 {
	case 0:
		goto I
	case 1:
		aj = ai
		goto k
	default:
	}
	ak = 2
	al = l0 - -64
	m.StepsLeft = b - 1
	a1 = Fn2819(m, al, e+11, ak)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto l
	}
	x = al
	y = 9
	z = 2
	A = ak
	goto d
w:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	f = X
	goto y
z:
	ah = 0
	goto C
l:
	am = 3
	if D != am {
		goto g
	}
	an = l0 + 80
	ao = 9
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ap == ao {
		goto H
	}
	if ap == 1 {
		goto g
	}
	x = an
	y = ao
	z = am
	A = 15
	goto d
k:
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aj)
	goto l
I:
	aj = 0
	goto k
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
E:
	m.StepsLeft = b - 1
	ba = Fn2379(m, o, 3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
h:
	i = i + (be<<1&8 ^ 24)
	K = K - 1
	goto F
m:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bN&64 == 0 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn2861(m, l1, p)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto h
G:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bh != 6 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if bi == 0 {
		goto m
	}
	as = 58
	m.StepsLeft = b - 1
	at = Fn6136(m, p+16, as)
	a = m.M
	b = m.StepsLeft
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bj == as {
		goto L
	}
	c = 0
M:
	if c == 0 {
		goto m
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(au)
	k = au
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k+(c+1)))))
	av = bl - 9
	aw = 0
	if base.B2i32(23 < uint32(av))|base.B2i32(int32(1)<<(uint(av)%32)&8388639 == aw) == aw {
		goto O
	}
	ax = k + c + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	q = bm + 16
	L = c - q
	az = 0
	d = 5381
	N = az
	r = az
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = q + N
	aA = L + r
	if 8 <= uint32(aA) {
		goto Q
	}
	l = q - r
	switch aA - 1 {
	case 0:
		goto R
	case 1:
		aG = d
		S = l
		goto n
	case 2:
		goto S
	case 3:
		aE = d
		Q = l
		goto o
	case 4:
		goto T
	case 5:
		aC = d
		O = l
		goto p
	case 6:
		goto U
	default:
		T = d
	}
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aK = aJ + (bC|T)<<2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == -1 {
		goto X
	}
	B = aL + aJ
	bD = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bD != T|-2147483648 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if U == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bE != L {
		goto i
	}
	m.StepsLeft = b - 1
	bF = Fn6131(m, U+16, q, L)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		C = B
		goto q
	}
i:
	aK = B + 12
	goto W
L:
	c = at
	goto M
O:
	k = k + 1
	goto N
r:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bk)
	goto h
Y:
	if C == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4359(m, C)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.StepsLeft = b - 1
	Fn2863(m, C, ax, bJ+aN-c-k+15)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto r
Q:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(g+7))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(g+6))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(g+5))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(g+4))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	bt = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	h = 33
	aB = 8
	d = bn + (bo+(bp+(bq+(br+(bs+(bt+(bu+d*h)*h)*h)*h)*h)*h)*h)*h
	N = N + aB
	r = r - aB
	goto P
s:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	T = bB + aH*33
	goto V
n:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aH = bA + aG*33
	aI = S + 1
	goto s
t:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aG = bz + aF*33
	S = R + 1
	goto n
o:
	by = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aF = by + aE*33
	R = Q + 1
	goto t
u:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aE = bx + aD*33
	Q = P + 1
	goto o
p:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aD = bw + aC*33
	P = O + 1
	goto u
U:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aC = bv + d*33
	O = q - r + 1
	goto p
R:
	aH = d
	aI = l
	goto s
S:
	aF = d
	R = l
	goto t
T:
	aD = d
	P = l
	goto u
q:
	goto Y
X:
	C = 0
	goto q
Z:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = V + 16
	bG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	m.StepsLeft = b - 1
	Fn2855(m, l1, aM, c-aM, ax, bG+V-c-k+15)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto r
J:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bO + 1
	goto K
}
func Fn547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cp, bg, f, D, s, cq, X, aI, Y, cr, Z, aJ, aa, cs, bh int32
	var ab, aK, ac, ct, bi, x, y, Q, cu, ad, aL, cv, bj, bk, bl, bm int32
	var aM, bn, aN, E, F, ae, bo, cw, bp, bq, br, cx, cy, cz, cA, cB int32
	var af, R, cC, aO, cD, cE, G, cF, S, cG, bs, aP, cH, ag, bt, bu int32
	var t, h, o, ah, cI, bv, ai, aQ, aj, cJ, bw, ak, aR, al, cK, aS int32
	var am, aT, an, cL, bx, by, z, A, T, cM, ao, aU, cN, bz, bA, bB int32
	var bC, aV, bD, aW, H, I, ap, bE, cO, bF, bG, e, aX, g, aq, bH int32
	var l, bI, cP, cQ, d, ar, bJ, bK, bL, J, aY, cR, bM, bN, u, as int32
	var cS, at, aZ, au, cT, av, a0, aw, cU, bO, ax, a1, ay, cV, bP, B int32
	var C, U, cW, az, a2, cX, bQ, bR, bS, bT, a3, bU, a4, K, L, aA int32
	var bV, cY, bW, bX, N, aB, bY, q, a5, V, v, bZ, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, w, b0, O, c7, b1, a6, c8, b2, a7, c9, b3, a8 int32
	var da, b4, a9, db, b5, ba, dc, b6, b7, dd, b8, de, df, dg, dh, P int32
	var b9, di, dj, dk, dl, ca, dm, dn, do, dp, cb, cc, aC, c, dq, r int32
	var cd, ce, aD, aE, cf, k, p, dr, ds, j, i, dt, du, cg, ch, dv int32
	var dw, dx, bb, bc, dy, dz, dA, dB, ci, aF, n, dC, dD, cj, ck, dE int32
	var dF, dG, bd, be, dH, dI, dJ, dK, cl, aG, cm, dL, bf, aH, dM, cn int32
	var co int32
	W = 0
	cp = m.G0
	bg = 16
	f = cp - bg
	m.G0 = f
	D = l0 + bg
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(D&3 == W)|base.B2i32(s == W) == W {
		goto G
	}
	x = D
	y = s
	Q = base.B2i32(s != W)
h:
	if Q == 0 {
		goto s
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(38 == cu)|base.B2i32(uint32(y) < 4) == 0 {
		goto H
	}
	bn = x
	aN = y
I:
	if aN == 0 {
		goto s
	}
	E = bn
	F = aN
d:
	ae = E
	bo = F
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if 38 == cw {
		goto K
	}
	bp = 1
	bq = bo - bp
	if bq != 0 {
		ae = ae + bp
		bo = bq
		goto J
	}
s:
	br = 0
L:
	if br == 0 {
		goto M
	}
	if l1 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	cz = Fn548(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = cB
	R = cz
O:
	cC = base.I32_div_u_s(af, int32(5))
	aO = af + cC + 2
	if uint32(aO) < uint32(af) {
		goto P
	}
	m.StepsLeft = b - 1
	G = Fn4609(m, aO&-8+24)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	S = l2 & 48
	if l1 != 0 {
		goto Q
	}
	if S != 0 {
		goto R
	}
	bs = 9008724
S:
	aP = bs
T:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = D + cH
	bt = 0
	bu = G + 16
	t = bu
	h = D
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) <= uint32(h) {
		aH = t
		goto o
	}
	o = ag - h
	ah = 0
	if base.B2i32(h&3 == ah)|base.B2i32(o == ah) == ah {
		goto U
	}
	z = h
	A = o
	T = base.B2i32(o != ah)
i:
	if T == 0 {
		goto t
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(38 == cM)|base.B2i32(uint32(A) < 4) == 0 {
		goto V
	}
	bD = z
	aW = A
W:
	if aW == 0 {
		goto t
	}
	H = bD
	I = aW
e:
	ap = H
	bE = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if 38 == cO {
		goto Y
	}
	bF = 1
	bG = bE - bF
	if bG != 0 {
		ap = ap + bF
		bE = bG
		goto X
	}
t:
	e = 0
Z:
	if e == 0 {
		goto aa
	}
	if h != e {
		goto ab
	}
	g = t
ac:
	aq = ag - e
	if aq <= 3 {
		goto ad
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bH
	l = e + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bI == 35 {
		goto ae
	}
	bM = 32
	bN = ag - l
	if bM <= bN {
		goto af
	}
	u = bN
ag:
	as = 0
	if base.B2i32(l&3 == as)|base.B2i32(u == as) == as {
		goto ah
	}
	B = l
	C = u
	U = base.B2i32(u != as)
j:
	if U == 0 {
		goto u
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(59 == cW)|base.B2i32(uint32(C) < 4) == 0 {
		goto ai
	}
	bU = B
	a4 = C
aj:
	if a4 == 0 {
		goto u
	}
	K = bU
	L = a4
f:
	aA = K
	bV = L
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if 59 == cY {
		goto al
	}
	bW = 1
	bX = bV - bW
	if bX != 0 {
		aA = aA + bW
		bV = bX
		goto ak
	}
u:
	N = 0
am:
	if base.B2i32(N == 0)|base.B2i32(N == l) != 0 {
		goto c
	}
	aB = N - l
	bY = 0
	q = 5381
	a5 = bY
	V = bY
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l + a5
	bZ = aB + V
	if 8 <= uint32(bZ) {
		goto ao
	}
	O = l - V
	switch bZ - 1 {
	case 0:
		goto ap
	case 1:
		b5 = q
		ba = O
		goto v
	case 2:
		goto aq
	case 3:
		b3 = q
		a8 = O
		goto w
	case 4:
		goto ar
	case 5:
		b1 = q
		a6 = O
		goto x
	case 6:
		goto as
	default:
		b8 = q
	}
at:
	de = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aP)))
	dg = base.I32_rem_u_s(b8|-2147483648, df)
	dh = *(*int32)(unsafe.Add(a, uint32(de+dg<<2)))
	P = dh
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if b9 == 0 {
		goto av
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(P+4))))
	if aB != di {
		goto y
	}
	m.StepsLeft = b - 1
	dj = Fn6131(m, l, b9, aB)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		goto y
	}
	dk = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(P+12)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = dl
	ca = 0
aw:
	if ca != -1 {
		goto ax
	}
	if base.B2i32(bI != 97)|base.B2i32(S != 32)|base.B2i32(aB != 4) != 0 {
		goto c
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dn != 112 {
		goto c
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if do != 111 {
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dp != 115 {
		goto c
	}
	cb = 39
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cb
	cc = cb
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	aC = N
	c = cc
az:
	if base.B2i32(l2&1 == bt)&base.B2i32(c == 39)|base.B2i32(l2&2 == bt)&base.B2i32(c == 34) != 0 {
		goto p
	}
	if R == 0 {
		goto aA
	}
	r = -1
	switch R - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		aD = 127
		aE = 9097088
		goto k
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	case 7:
		goto aH
	case 8, 9, 10:
		goto aI
	case 11, 12:
		goto aJ
	default:
		p = r
	}
b:
	if p == -1 {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dr != 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = ds
	i = 0
aK:
	switch R {
	case 0:
		goto aL
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto z
	default:
		ci = 0
	}
aM:
	aF = ci
q:
	n = aF + g
	if i != 0 {
		goto aN
	}
	cm = n
aO:
	t = cm
	h = aC + 1
	goto n
A:
	m.G0 = f + 16
	m.StepsLeft = b
	return cn
l:
	cn = l0
	goto A
G:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cq == 38 {
		goto aP
	}
	X = s - 1
	aI = 0
	Y = l0 + 17
	if base.B2i32(Y&3 == aI)|base.B2i32(X == aI) != 0 {
		x = Y
		y = X
		Q = base.B2i32(X != aI)
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cr == 38 {
		E = Y
		F = X
		goto d
	}
	Z = s - 2
	aJ = 0
	aa = l0 + 18
	if base.B2i32(aa&3 == aJ)|base.B2i32(Z == aJ) != 0 {
		x = aa
		y = Z
		Q = base.B2i32(Z != aJ)
		goto h
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cs == 38 {
		E = aa
		F = Z
		goto d
	}
	bh = 3
	ab = s - bh
	aK = 0
	ac = l0 + 19
	if base.B2i32(ac&bh == aK)|base.B2i32(ab == aK) != 0 {
		x = ac
		y = ab
		Q = base.B2i32(ab != aK)
		goto h
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ct == 38 {
		E = ac
		F = ab
		goto d
	}
	bi = s - 4
	x = l0 + 20
	y = bi
	Q = base.B2i32(bi != 0)
	goto h
aP:
	E = D
	F = s
	goto d
H:
	ad = x
	aL = y
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	bj = cv ^ 640034342
	bk = -2139062144
	if (16843008-bj|bj)&bk != bk {
		E = ad
		F = aL
		goto d
	}
	bl = 4
	bm = ad + bl
	aM = aL - bl
	if 3 < uint32(aM) {
		ad = bm
		aL = aM
		goto aQ
	}
	bn = bm
	aN = aM
	goto I
K:
	br = ae
	goto L
M:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cx&64 != 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cy + 1
	goto l
N:
	af = s
	R = 1
	goto O
m:
	m.StepsLeft = b
	return 0
P:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cD&64 != 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cE + 1
	goto l
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>2))+uint32(_consts[3])))
	aP = cG
	goto T
R:
	bs = 9008716
	goto S
aR:
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aH - bu
	cn = G
	goto A
o:
	goto aR
U:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cI == 38 {
		goto aS
	}
	bv = 1
	ai = o - bv
	aQ = 0
	aj = h + bv
	if base.B2i32(aj&3 == aQ)|base.B2i32(ai == aQ) != 0 {
		z = aj
		A = ai
		T = base.B2i32(ai != aQ)
		goto i
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cJ == 38 {
		H = aj
		I = ai
		goto e
	}
	bw = 2
	ak = o - bw
	aR = 0
	al = h + bw
	if base.B2i32(al&3 == aR)|base.B2i32(ak == aR) != 0 {
		z = al
		A = ak
		T = base.B2i32(ak != aR)
		goto i
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cK == 38 {
		H = al
		I = ak
		goto e
	}
	aS = 3
	am = o - aS
	aT = 0
	an = h + aS
	if base.B2i32(an&aS == aT)|base.B2i32(am == aT) != 0 {
		z = an
		A = am
		T = base.B2i32(am != aT)
		goto i
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cL == 38 {
		H = an
		I = am
		goto e
	}
	bx = 4
	by = o - bx
	z = h + bx
	A = by
	T = base.B2i32(by != 0)
	goto i
aS:
	H = h
	I = o
	goto e
V:
	ao = z
	aU = A
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	bz = cN ^ 640034342
	bA = -2139062144
	if (16843008-bz|bz)&bA != bA {
		H = ao
		I = aU
		goto e
	}
	bB = 4
	bC = ao + bB
	aV = aU - bB
	if 3 < uint32(aV) {
		ao = bC
		aU = aV
		goto aT
	}
	bD = bC
	aW = aV
	goto W
Y:
	e = ap
	goto Z
aa:
	if o != 0 {
		goto aU
	}
aV:
	aH = o + t
	goto o
aU:
	base.MemoryCopy(m, t, h, o)
	goto aV
ab:
	aX = e - h
	if aX != 0 {
		goto aW
	}
aX:
	g = aX + t
	goto ac
aW:
	base.MemoryCopy(m, t, h, aX)
	goto aX
ad:
	if aq != 0 {
		goto aY
	}
aZ:
	aH = aq + g
	goto o
aY:
	base.MemoryCopy(m, g, e, aq)
	goto aZ
p:
	bf = aC - e
	if bf != 0 {
		goto a0
	}
a1:
	t = bf + g
	h = aC
	goto n
c:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dL)
	t = g + 1
	h = l
	goto n
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 2
	m.StepsLeft = b - 1
	cP = Fn550(m, f+4, f+12)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto m
	}
	if cP == -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(l1 == 0)&(base.B2i32(63 < uint32(d))|base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(d))%64)&-5764608364847824897 != 0)) != 0 {
		goto c
	}
	ar = 1
	switch base.I32_rotl(S, int32(28)) {
	case 0:
		goto a2
	case 1, 2:
		goto a3
	case 3:
		goto a4
	default:
		J = ar
	}
g:
	aY = J
B:
	if base.B2i32(aY == 0)|base.B2i32(S == 48)&base.B2i32(d == 13) != 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = cR
	c = d
	goto az
a3:
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto a5
	}
	bL = 0
a6:
	if base.B2i32(uint32(d-32) < 55264)|bL != 0 {
		J = ar
		goto g
	}
	J = base.B2i32(uint32(d-65536) < 4294967294) & base.B2i32(uint32(d-57344) < 1056768)
	goto g
a4:
	if base.B2i32(d != 11)&base.B2i32(uint32(d-9) < 5)|(base.B2i32(uint32(d-32) < 95)|base.B2i32(uint32(d-160) < 55136)) != 0 {
		J = ar
		goto g
	}
	bK = 65534
	if base.B2i32(d&bK == bK)|base.B2i32(uint32(d-1114112) < 4293910528) != 0 {
		J = 0
		goto g
	}
	aY = base.B2i32(uint32(d-65008) < 4294967264)
	goto B
a2:
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto a7
	}
	bJ = 0
a8:
	if base.B2i32(uint32(d-32) < 95)|bJ|base.B2i32(uint32(d-160) < 55136) != 0 {
		J = ar
		goto g
	}
	aY = base.B2i32(uint32(d-57344) < 1056768)
	goto B
a7:
	bJ = base.B2i32(uint32(d) <= 13)
	goto a8
a5:
	bL = base.B2i32(uint32(d) <= 13)
	goto a6
af:
	u = bM
	goto ag
ah:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cS == 59 {
		goto a9
	}
	at = u - 1
	aZ = 0
	au = e + 2
	if base.B2i32(au&3 == aZ)|base.B2i32(at == aZ) != 0 {
		B = au
		C = at
		U = base.B2i32(at != aZ)
		goto j
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cT == 59 {
		K = au
		L = at
		goto f
	}
	av = u - 2
	a0 = 0
	co = 3
	aw = e + co
	if base.B2i32(aw&co == a0)|base.B2i32(av == a0) != 0 {
		B = aw
		C = av
		U = base.B2i32(av != a0)
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cU == 59 {
		K = aw
		L = av
		goto f
	}
	bO = 3
	ax = u - bO
	a1 = 0
	ay = e + 4
	if base.B2i32(ay&bO == a1)|base.B2i32(ax == a1) != 0 {
		B = ay
		C = ax
		U = base.B2i32(ax != a1)
		goto j
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cV == 59 {
		K = ay
		L = ax
		goto f
	}
	bP = u - 4
	B = e + 5
	C = bP
	U = base.B2i32(bP != 0)
	goto j
a9:
	K = l
	L = u
	goto f
ai:
	az = B
	a2 = C
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(az)))
	bQ = cX ^ 993737531
	bR = -2139062144
	if (16843008-bQ|bQ)&bR != bR {
		K = az
		L = a2
		goto f
	}
	bS = 4
	bT = az + bS
	a3 = a2 - bS
	if 3 < uint32(a3) {
		az = bT
		a2 = a3
		goto ba
	}
	bU = bT
	a4 = a3
	goto aj
al:
	N = aA
	goto am
ao:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(v+7))))
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(v+6))))
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(v+5))))
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(v+4))))
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	w = 33
	b0 = 8
	q = cZ + (c0+(c1+(c2+(c3+(c4+(c5+(c6+q*w)*w)*w)*w)*w)*w)*w)*w
	a5 = a5 + b0
	V = V - b0
	goto an
C:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	b8 = dd + b6*33
	goto at
v:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	b6 = dc + b5*33
	b7 = ba + 1
	goto C
D:
	db = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	b5 = db + b4*33
	ba = a9 + 1
	goto v
w:
	da = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	b4 = da + b3*33
	a9 = a8 + 1
	goto D
E:
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	b3 = c9 + b2*33
	a8 = a7 + 1
	goto w
x:
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	b2 = c8 + b1*33
	a7 = a6 + 1
	goto E
as:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	b1 = c7 + q*33
	a6 = l - V + 1
	goto x
ap:
	b6 = q
	b7 = O
	goto C
aq:
	b4 = q
	a9 = O
	goto D
ar:
	b2 = q
	a7 = O
	goto E
av:
	ca = -1
	goto aw
y:
	P = P + 16
	goto au
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cc = dm
	goto ay
aA:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = c
	i = dq
	goto aK
a:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = k
	p = 0
	goto b
aI:
	if 93 < uint32(c-32) {
		p = r
		goto b
	}
	k = c
	goto a
aJ:
	if c == 92 {
		p = r
		goto b
	}
	if 4294967202 <= uint32(c-126) {
		k = c
		goto a
	}
	p = r
	goto b
k:
	if uint32(c) < 128 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	cf = Fn563(m, aE, c, aD)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		k = cf
		goto a
	}
	p = r
	goto b
aF:
	aD = 128
	aE = 9098112
	goto k
aH:
	aD = 128
	aE = 9097600
	goto k
aG:
	if c == 127 {
		p = r
		goto b
	}
	aD = 128
	aE = 9096576
	goto k
aC:
	if base.B2i32(uint32(c) < 128)|base.B2i32(uint32(c-160) < 96) != 0 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn563(m, 9096464, c, 27)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		k = ce
		goto a
	}
	p = r
	goto b
aD:
	if base.B2i32(uint32(c) < 164)|base.B2i32(uint32(c-191) < 65) != 0 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn563(m, 9096352, c, 27)
	a = m.M
	b = m.StepsLeft
	if cd != 0 {
		k = cd
		goto a
	}
	p = r
	goto b
aE:
	if base.B2i32(c == 173)|base.B2i32(uint32(c) < 161) != 0 {
		k = c
		goto a
	}
	if c == 8470 {
		goto bb
	}
	if c == 167 {
		goto bc
	}
	if base.B2i32(c == 1037)|base.B2i32(94 < uint32(c-1025))|(base.B2i32(c == 1104)|base.B2i32(c == 1117)) != 0 {
		p = r
		goto b
	}
	k = c - 864
	goto a
aB:
	if uint32(c) <= 255 {
		k = c
		goto a
	}
	p = r
	goto b
bb:
	k = 240
	goto a
bc:
	k = 253
	goto a
z:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	ci = 1
	goto aM
aL:
	if uint32(j) <= 127 {
		goto z
	}
	if uint32(j) <= 2047 {
		goto bd
	}
	if uint32(j) <= 65535 {
		goto be
	}
	bb = 63
	bc = 128
	dy = j&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(dy)
	dz = int32(uint32(j)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dz)
	dA = int32(uint32(j)>>6)&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dA)
	dB = int32(uint32(j)>>12)&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dB)
	aF = 4
	goto q
bd:
	dt = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dt)
	du = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(du)
	aF = 2
	goto q
be:
	cg = 63
	ch = 128
	dv = j&cg | ch
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dv)
	dw = int32(uint32(j)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dw)
	dx = int32(uint32(j)>>6)&cg | ch
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dx)
	aF = 3
	goto q
aN:
	switch R {
	case 0:
		goto bf
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto F
	default:
		cl = 0
	}
bg:
	aG = cl
r:
	cm = aG + n
	goto aO
F:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(i)
	cl = 1
	goto bg
bf:
	if uint32(i) <= 127 {
		goto F
	}
	if uint32(i) <= 2047 {
		goto bh
	}
	if uint32(i) <= 65535 {
		goto bi
	}
	bd = 63
	be = 128
	dH = i&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(dH)
	dI = int32(uint32(i)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dI)
	dJ = int32(uint32(i)>>6)&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(dJ)
	dK = int32(uint32(i)>>12)&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dK)
	aG = 4
	goto r
bh:
	dC = i&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dC)
	dD = int32(uint32(i)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dD)
	aG = 2
	goto r
bi:
	cj = 63
	ck = 128
	dE = i&cj | ck
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(dE)
	dF = int32(uint32(i)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dF)
	dG = int32(uint32(i)>>6)&cj | ck
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dG)
	aG = 3
	goto r
a0:
	base.MemoryCopy(m, g, e, bf)
	goto a1
}
func Fn843(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aK, c, aL, aM, R, S, aN, T, e, U, V, W, f, l, aO int32
	var X, Y, x, y, Z, aa, aP, aQ, ab, n, ac, o, ad, aR, aS, z int32
	var A, aT, aU, ae, af, aV, B, C, D, E, F, aW, aX, p, q, i int32
	var aY, aZ, a0, a1, ag, d, a2, r, a3, s, a4, ah, t, a5, G, g int32
	var ai, aj, ak, al, H, am, an, ao, I, ap, aq, a6, j, h, k, a7 int32
	var ar, a8, as, at, u, J, a9, v, ba, bb, bc, bd, au, K, be, av int32
	var aw, ax, ay, L, N, bf, bg, az, O, bh, bi, P, bj, aA, aB, Q int32
	var bk, aC, aD, aE, bl, bm, bn, bo, bp, aF, aG, bq, br, bs, bt, bu int32
	var bv, aH, aI, bw, bx, aJ, by, bz, bA int32
	_, _, _ = bl, bt, by
	w = 0
	aK = m.G0
	c = aK - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = w
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if aL == 1 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R-3) <= 4294967293 {
		goto u
	}
	if R == 1 {
		goto i
	}
	e = l0 - -64
	U = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 8 {
		goto v
	}
	z = V
w:
	if z == 6 {
		goto x
	}
	if z == 1 {
		p = U
		q = 0
		goto c
	}
	A = 2
	m.StepsLeft = b - 1
	aT = Fn2829(m, e, c+108, A)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto i
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	if af == ae {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	B = aV + 16
	C = 6
	D = A
	E = e
	F = 0
j:
	m.StepsLeft = b - 1
	Fn2807(m, C, D, B, F, E)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
r:
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	if 0 < aM {
		goto t
	}
	goto s
k:
	m.StepsLeft = b - 1
	aY = Fn4375(m, l0+48)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto z
	}
	if i != 0 {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if ag != 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == 0 {
		goto l
	}
	if d&3 == 0 {
		g = d
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a2 == 0 {
		goto B
	}
	r = d + 1
	if r&3 == 0 {
		g = r
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a3 == 0 {
		j = r
		goto e
	}
	s = d + 2
	if s&3 == 0 {
		g = s
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a4 == 0 {
		j = s
		goto e
	}
	ah = 3
	t = d + ah
	if t&ah == 0 {
		g = t
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a5 == 0 {
		j = t
		goto e
	}
	G = d + 4
	if G&3 != 0 {
		j = G
		goto e
	}
	g = G
d:
	ai = g - 5
	aj = g - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 4
	al = ai + ak
	H = aj + ak
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	an = -2139062144
	if (16843008-am|am)&an == an {
		ai = al
		aj = H
		goto C
	}
	ao = al
	I = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 1
	aq = ao + ap
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a6 != 0 {
		ao = aq
		I = I + ap
		goto D
	}
	j = aq
e:
	h = j - d
E:
	m.StepsLeft = b - 1
	k = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ar = k + 16
	if h != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[7])) = 262
	*(*int32)(unsafe.Add(a, _consts[9])) = k
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h+ar))) = uint8(a8)
H:
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	if as == -1 {
		goto I
	}
	av = as
J:
	aw = av
K:
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	if ax != 0 {
		goto L
	}
	ay = 11252760
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	if L == 0 {
		goto N
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if N != 0 {
		goto O
	}
P:
	ay = L + 32
	goto M
i:
	i = 0
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = q
	i = p
	goto k
m:
	p = W
	q = 0
	goto c
x:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	p = U
	q = aX
	goto c
u:
	S = 1
	m.StepsLeft = b - 1
	Fn2806(m, S, 2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		T = 0
		B = T
		C = S
		D = w
		E = w
		F = T
		goto j
	}
a:
	m.StepsLeft = b
	return
v:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	if f == 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if l == f {
		goto m
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aO&1 != 0 {
		goto Q
	}
	ab = l
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(n == f)
	if n == f {
		o = ac
		goto f
	}
	if n != 0 {
		ab = n
		goto R
	}
	o = ac
f:
	ad = o
S:
	if ad != 0 {
		goto T
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	z = aS
	goto w
Q:
	X = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if X == 0 {
		goto U
	}
	Y = X + 1
	x = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = Y - 1
	Z = 0
	aa = base.B2i32(y != Z)
	if y == Z {
		o = aa
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)+284))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+x)))
	if aQ != f {
		Y = y
		x = x + 4
		goto V
	}
	o = aa
	goto f
U:
	ad = 0
	goto S
T:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aR
	q = 0
	goto c
y:
	B = ae
	C = 9
	D = A
	E = e
	F = 33
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a0 + 1
	m.StepsLeft = b - 1
	Fn2770(m, i)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
n:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if bo == 1 {
		goto W
	}
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if bv != 1 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aH != 0 {
		goto X
	}
	aI = 8451185
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8507130, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
g:
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if bx == 1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	if ag == 0 {
		goto n
	}
	goto H
B:
	h = 0
	goto E
F:
	base.MemoryCopy(m, ar, d, h)
	goto G
I:
	at = 11252760
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(at)))
	if u == 0 {
		goto ab
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if J != 0 {
		goto ac
	}
ad:
	at = u + 32
	goto aa
ae:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto af
	}
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	if bb == 0 {
		goto h
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if bc != 149 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bd != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	if au != 0 {
		K = au
		goto o
	}
h:
	K = v
o:
	be = *(*int32)(unsafe.Add(a, uint32(K)+20))
	av = be
	goto J
ab:
	aw = 0
	goto K
ac:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a9 != 1 {
		goto ae
	}
	goto ad
af:
	ba = *(*int32)(unsafe.Add(a, uint32(J)+64))
	K = ba
	goto o
p:
	if O == 0 {
		goto ag
	}
	P = O
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	bj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aw
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	if bj&64 != 0 {
		goto ai
	}
	aB = 262
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aB
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if Q == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Q
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bk&64 != 0 {
		goto al
	}
	aC = 262
am:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aC
	aD = aA
an:
	aE = c + 16
	m.StepsLeft = b - 1
	bl = Fn4108(m, 0, 11165576, aE, aD, c+32)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, aE)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto n
L:
	az = ax
ao:
	O = az
	goto p
ap:
	bg = *(*int32)(unsafe.Add(a, uint32(N)+100))
	az = bg
	goto ao
N:
	O = 0
	goto p
O:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bf != 1 {
		goto ap
	}
	goto P
ag:
	bh = *(*int32)(unsafe.Add(a, _consts[17]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+40))
	P = bi
	goto ah
ai:
	aB = 6
	goto aj
ak:
	aD = 3
	goto an
al:
	aC = 6
	goto am
W:
	bp = *(*int32)(unsafe.Add(a, _consts[18]))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aF != 0 {
		goto aq
	}
	aG = 0
ar:
	m.StepsLeft = b - 1
	Fn2776(m, bp, aG, 1)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if br != 1 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	bt = Fn2771(m, bs, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto g
aq:
	aG = aF + 16
	goto ar
X:
	aI = aH + 16
	goto Y
Z:
	aJ = *(*int32)(unsafe.Add(a, _consts[15]))
	if aJ != 0 {
		goto as
	}
q:
	m.StepsLeft = b - 1
	Fn2798(m)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
as:
	m.StepsLeft = b - 1
	by = Fn2771(m, aJ, 2)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn890(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, aQ, c, aR, R, aS, z, aT, aU, S, aV, aW, A, aX, aY, T int32
	var aZ, a0, B, a1, a2, U, a3, a4, V, W, X, Y, Z, aa, ab, ac int32
	var ad, a5, ae, a6, a7, a8, a9, r, ba, d, bb, f, af, bc, bd, be int32
	var s, ag, ah, C, ai, aj, ak, al, D, t, am, an, ao, E, u, ap int32
	var aq, F, ar, as, v, bf, at, g, au, h, bg, bh, bi, bj, w, bk int32
	var bl, x, av, aw, ax, G, ay, bm, i, j, bn, bo, az, k, bp, aA int32
	var bq, aB, n, e, aC, aD, o, aE float64
	var p, H, l, aF, aG, aH, aI, I, aJ, aK, aL, J, K, L, aM, aN int64
	var N, O, y, P, aO, Q, aP int64
	q = 0
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aR != 3 {
		goto i
	}
	z = l0 + 48
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aT == 6 {
		goto j
	}
	S = 1
	m.StepsLeft = a - 1
	aV = Fn2829(m, z, c+12, S)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto e
	}
	X = z
	Y = S
	Z = 4
k:
	aa = Z
	ab = X
	ac = Y
	ad = 9
l:
	m.StepsLeft = a - 1
	Fn2807(m, ad, ac, 0, aa, ab)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
f:
	ae = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(ae-37) <= 4294967260 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if uint32(a7-37) <= 4294967260 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	r = c + 16
	m.StepsLeft = a - 1
	Fn882(m, a9, ae, r)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	bb = m.G0
	f = bb - 96
	m.G0 = f
	af = int32(*(*uint8)(unsafe.Add(b, uint32(r)+8)))
	if af != 4 {
		goto o
	}
	if 4294967260 < uint32(d-37) {
		goto p
	}
q:
	bd = *(*int32)(unsafe.Add(b, _consts[19]))
	k = bd
d:
	m.G0 = f + 96
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	bp = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if bp&64 != 0 {
		goto r
	}
	aA = 262
s:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = aA
	goto b
i:
	R = 3
	m.StepsLeft = a - 1
	Fn2806(m, R, R)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		aa = 0
		ab = q
		ac = q
		ad = 1
		goto l
	}
a:
	m.StepsLeft = a
	return
e:
	A = l0 - -64
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aX == 4 {
		goto t
	}
	T = 2
	m.StepsLeft = a - 1
	aZ = Fn2822(m, A, c+8, T)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		V = A
		W = T
		goto u
	}
v:
	B = l0 + 80
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if a1 == 4 {
		goto w
	}
	U = 3
	m.StepsLeft = a - 1
	a3 = Fn2822(m, B, c+4, U)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto f
	}
	V = B
	W = U
u:
	X = V
	Y = W
	Z = 0
	goto k
j:
	aU = *(*int32)(unsafe.Add(b, uint32(z)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aU
	goto e
t:
	aY = *(*int32)(unsafe.Add(b, uint32(A)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aY
	goto v
w:
	a2 = *(*int32)(unsafe.Add(b, uint32(B)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = a2
	goto f
m:
	m.StepsLeft = a - 1
	Fn2810(m, 2, 8560798, 0)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn2810(m, 3, 8560798, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
p:
	bi = *(*int32)(unsafe.Add(b, uint32(r)))
	bj = m.G0
	w = bj - 48
	m.G0 = w
	if uint32(d-37) <= 4294967260 {
		goto x
	}
	bl = 0
	*(*uint8)(unsafe.Add(b, uint32(w)+32)) = uint8(bl)
	x = bi
	av = q
	aw = w + 32
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = 1
	G = aw - ax
	ay = base.I32_div_u_s(x, d)
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(x-ay*d)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(bm)
	i = av + ax
	if uint32(d) <= uint32(x) {
		x = ay
		av = i
		aw = G
		goto y
	}
	m.StepsLeft = a - 1
	j = Fn4609(m, i&-8+24)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(j))) = 94489280513
	if i != 0 {
		goto z
	}
A:
	bo = 0
	*(*uint8)(unsafe.Add(b, uint32(j+i+16))) = uint8(bo)
	az = j
B:
	m.G0 = w + 48
	k = az
	goto d
C:
	be = 0
	*(*uint8)(unsafe.Add(b, uint32(f)+80)) = uint8(be)
	n = base.F64_convert_i32_u(d)
	s = f + 79
	ag = q
	e = aB
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = base.I64_reinterpret_f64(n)
	H = p << 1
	if base.B2i32(H == 0)|base.F64_ne(n, n) == 0 {
		goto E
	}
F:
	aC = base.F64_mul(e, n)
	o = base.F64_div(aC, aC)
c:
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_trunc_sat_f64_s(o))+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(bf)
	at = 1
	g = ag + at
	au = s - at
	if uint32(s) <= uint32(f+16) {
		goto G
	}
	aE = base.F64_div(e, n)
	if base.F64_ge(base.F64_abs(aE), float64(1)) != 0 {
		s = au
		ag = g
		e = aE
		goto D
	}
G:
	m.StepsLeft = a - 1
	h = Fn4609(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	if g != 0 {
		goto H
	}
I:
	bh = 0
	*(*uint8)(unsafe.Add(b, uint32(h+g+16))) = uint8(bh)
	k = h
	goto d
o:
	if base.B2i32(af != 5)|base.B2i32(uint32(d-37) < 4294967261) != 0 {
		goto q
	}
	bq = *(*float64)(unsafe.Add(b, uint32(r)))
	aB = base.F64_floor(bq)
	if base.F64_ne(base.F64_abs(aB), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = d
	m.StepsLeft = a - 1
	Fn4555(m, 8513431, f)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	k = 0
	goto d
J:
	aF = l << 1
	if uint64(aF) <= uint64(H) {
		goto K
	}
	ai = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	if C == 0 {
		goto L
	}
	t = C
	I = l&4503599627370495 | 4503599627370496
M:
	if ai == 0 {
		goto N
	}
	u = ai
	J = p&4503599627370495 | 4503599627370496
O:
	if u < t {
		goto P
	}
	N = I
	F = t
Q:
	O = N - J
	if O < 0 {
		y = N
		goto g
	}
	if O != 0 {
		y = O
		goto g
	}
	o = base.F64_mul(e, float64(0))
	goto c
E:
	l = base.I64_reinterpret_f64(e)
	ah = 2047
	C = base.I32_wrap_i64(int64(uint64(l)>>52)) & ah
	if C != ah {
		goto J
	}
	goto F
K:
	if aF == H {
		goto R
	}
	aD = e
S:
	o = aD
	goto c
R:
	aD = base.F64_mul(e, float64(0))
	goto S
L:
	aj = 0
	aG = l << 12
	if 0 <= aG {
		goto T
	}
	D = aj
U:
	t = D
	I = l << (uint(base.I64_extend_i32_u(1-D)) % 64)
	goto M
T:
	aH = aG
	ak = aj
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = ak - 1
	aI = aH << 1
	if 0 <= aI {
		aH = aI
		ak = al
		goto V
	}
	D = al
	goto U
N:
	am = 0
	aJ = p << 12
	if 0 <= aJ {
		goto W
	}
	E = am
X:
	u = E
	J = p << (uint(base.I64_extend_i32_u(1-E)) % 64)
	goto O
W:
	aK = aJ
	an = am
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = an - 1
	aL = aK << 1
	if 0 <= aL {
		aK = aL
		an = ao
		goto Y
	}
	E = ao
	goto X
P:
	K = I
	ap = t
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = K - J
	if L < 0 {
		aM = K
		goto h
	}
	if L != 0 {
		aM = L
		goto h
	}
	o = base.F64_mul(e, float64(0))
	goto c
aa:
	N = aN
	F = u
	goto Q
h:
	aN = aM << 1
	aq = ap - 1
	if u < aq {
		K = aN
		ap = aq
		goto Z
	}
	goto aa
g:
	if uint64(y) <= 4503599627370495 {
		goto ab
	}
	Q = y
	v = F
ac:
	if 0 < v {
		goto ad
	}
	aP = int64(uint64(Q) >> (uint(base.I64_extend_i32_u(1-v)) % 64))
ae:
	o = base.F64_reinterpret_i64(l&int64(-9223372036854775807-1) | aP)
	goto c
ab:
	P = y
	ar = F
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = ar - 1
	aO = P << 1
	if uint64(P) < 2251799813685248 {
		P = aO
		ar = as
		goto af
	}
	Q = aO
	v = as
	goto ac
ad:
	aP = Q - 4503599627370496 | base.I64_extend_i32_u(v)<<52
	goto ae
H:
	base.MemoryCopy(m, h+16, au+1, g)
	goto I
x:
	bk = *(*int32)(unsafe.Add(b, _consts[19]))
	az = bk
	goto B
z:
	base.MemoryCopy(m, j+16, G, i)
	goto A
r:
	aA = 6
	goto s
}
func Fn1033(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, al, am, d, o, w, H, an, ao, ap, k, e, I, J, K, aq int32
	var f, L, x, N, ar, O, y, P, p, q, as, Q, at, au, R, z int32
	var S, A, h, T, av, aw, ax, ay, az, aA, aB, U, aC, V, aD, W int32
	var X, r, aE, aF, g, Y, aG, aH, aI, aJ, B, aK, c, C, s, t int32
	var aL, aM, aN, aO, aP, aQ, u, aR, Z, aS, aT, i, aU, aV, aa, aW int32
	var aX, D, aY, aZ, a0, ab, a1, v, l, a2, a3, a4, a5, a6, a7, ac int32
	var a8, E, a9, ba, bb, ad, bc, bd, be, bf, ae, bg, bh, af, bi, ag int32
	var j, bj, bk, n, ah, F, bl, ai, bm, aj, ak int32
	var bn int64
	G = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = am
	o = G
	w = al
	H = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto s
	}
	ag = 1
t:
	m.StepsLeft = b
	return ag
e:
	d = J
	o = I
	w = w - 1
	H = e
	goto r
k:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if bj == 0 {
		goto l
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(bk != 10)|base.B2i32(ah != 1) == 0 {
		goto u
	}
	aj = ah
	ak = n
v:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
l:
	goto e
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if an&4 != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = ap
	e = ao
	I = o
	J = d + 24
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if K == 0 {
		goto e
	}
	if K == 10 {
		goto y
	}
	f = d
z:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != 0 {
		goto A
	}
	if L != 7 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if az&4 != 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = V + (aD|k)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == -1 {
		goto f
	}
	r = X + V
	aE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if k == aE {
		goto D
	}
E:
	W = r + 12
	goto C
w:
	k = o
	e = H
	I = o + 1
	J = d + 16
	goto x
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aq + 8
	goto z
g:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if aM&32 != 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if aO&32 != 0 {
		goto m
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aP != 10 {
		goto F
	}
	if t == 0 {
		v = s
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
m:
	Z = 0
	m.StepsLeft = b - 1
	Fn4551(m, Z, 8502164, Z)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
n:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	c = B
	C = aK + 8
	s = 10
	t = 1
	goto g
A:
	if L != 7 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(x+(N|ar)<<2)))
	if O == -1 {
		goto o
	}
	y = O + x
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P == e {
		A = y
		goto p
	}
	p = y
	q = P
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(as != N) != 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Q != at {
		goto q
	}
	m.StepsLeft = b - 1
	au = Fn6131(m, q+16, e+16, Q)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		A = p
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if R == -1 {
		goto o
	}
	z = R + x
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S != e {
		p = z
		q = S
		goto G
	}
	A = z
p:
	h = A
H:
	if h == 0 {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch T - 7 {
	case 0:
		c = h
		C = h
		s = T
		t = 0
		goto g
	default:
	case 3:
		goto I
	}
i:
	m.StepsLeft = b - 1
	ax = Fn4453(m, l0, e, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = ax
	goto k
o:
	h = 0
	goto H
I:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	if aw == 7 {
		B = h
		goto n
	}
	goto i
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	aI = Fn4467(m, l0, k, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = aI
	goto k
J:
	if g == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch Y - 7 {
	case 0:
		c = g
		C = g
		s = Y
		t = 0
		goto g
	default:
		goto c
	case 3:
		goto K
	}
j:
	goto J
f:
	g = 0
	goto j
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aA) <= uint32(k) {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = aB + k<<4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aC != 0 {
		g = U
		goto j
	}
	goto f
D:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aF == 0 {
		g = r
		goto j
	}
	goto E
K:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if aH == 7 {
		B = g
		goto n
	}
	goto c
b:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a7 != 0 {
		goto L
	}
M:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a9 != 0 {
		goto N
	}
	ad = E
O:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bd = Fn1033(m, bc, ad)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bf != 0 {
		goto P
	}
Q:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bh != 0 {
		goto R
	}
S:
	if bd != 0 {
		goto e
	}
	ag = 0
	goto t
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
	a3 = Fn4449(m, l)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 - 1
	goto b
h:
	bn = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(c))) = bn
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = aV - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa == 0 {
		goto T
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&255 == 7 {
		goto U
	}
	if D&65280 == 0 {
		v = D
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1 + 1
	goto b
F:
	if t == 0 {
		v = s
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aT
	goto h
T:
	m.StepsLeft = b - 1
	Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v = aX
	goto d
U:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aZ = Fn4449(m, aY)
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
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a8 | 32
	goto M
N:
	ba = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ba | 32
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = bb
	goto O
P:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bg & -33
	goto Q
R:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bi & -33
	goto S
u:
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if ai&65280 == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = bm
	ak = F
	goto v
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, al, c, H, I, J, K, q, r, am, an, ao, ap, s, t, L int32
	var aq, N, u, O, P, ar, Q, v, as, at, au, av, R, j, aw, ax int32
	var ay, az, w, aA, aB, d, x, S, k, aC, aD, aE, g, e, T, U int32
	var V, W, aF, X, f, y, z, aG, aH, Y, A, Z, aI, aa, B, ab int32
	var l, n, aJ, ac, aK, aL, ad, C, ae, D, E, aM, aN, F, G, aO int32
	var aP, h, aQ, aR, aS, af, aT, ag, aU, ah, ai, o, aV, aW, p, aX int32
	var aY, aZ, aj, a0, a1, a2, a3, a4, ak, a5, a6, a7, a8 int32
	_, _ = a2, a7
	i = 0
	al = m.G0
	c = al - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	switch l2 {
	case 0:
		goto k
	case 1:
		K = 8476362
		q = 371
		r = i
		goto l
	default:
	}
	I = 1
	J = 0
m:
	K = 8558109
	q = J
	r = I
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 11247720
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 11247672
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	am = Fn2837(m, H, K, c+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	s = 0
	t = ao + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == ap {
		goto o
	}
	L = s + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	N = t + 16
	if aq == 7 {
		s = L
		t = N
		goto n
	}
	u = N - 24
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if O == 10 {
		goto p
	}
	Q = u
	v = O
q:
	switch v {
	case 0:
		R = 8464064
		goto g
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	av = Fn2802(m, v)
	a = m.M
	b = m.StepsLeft
	j = av
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn2809(m, L, 8457245, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	I = i
	J = 372
	goto m
a:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	ax = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	az = *(*int32)(unsafe.Add(a, uint32(c)+40))
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = aB
	x = aA
	S = i
	k = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aC&4 != 0 {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = aE
	e = aD
	T = k
	U = d + 24
w:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V != 10 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if aF == 1 {
		goto y
	}
	X = d
z:
	f = X
A:
	if e != 0 {
		goto B
	}
	F = 1
	G = 16
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(F) < uint32(aO) {
		goto D
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aZ != 0 {
		goto E
	}
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a2 = Fn4464(m, a1, g, f)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	d = U
	x = x - 1
	S = e
	k = T
	goto u
p:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = P + 8
	v = ar
	goto q
g:
	j = R
	goto c
s:
	R = 8477836
	goto g
r:
	j = 8481809
	goto c
t:
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	j = au + 16
	goto c
v:
	g = k
	e = S
	T = k + 1
	U = d + 16
	goto w
x:
	if V != 0 {
		f = d
		goto A
	}
	goto b
y:
	X = W + 8
	goto z
G:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a4 != 0 {
		goto H
	}
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a7 = Fn4455(m, a6, e, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
B:
	y = 1
	z = 16
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aG) <= uint32(y) {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(aH+z)))
	A = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(A+(Z|aI)<<2)))
	if aa == -1 {
		goto h
	}
	B = aa + A
	ab = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ab == e {
		D = B
		goto i
	}
	l = B
	n = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aJ != Z) != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ac != aK {
		goto j
	}
	m.StepsLeft = b - 1
	aL = Fn6131(m, n+16, e+16, ac)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		D = l
		goto i
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ad == -1 {
		goto h
	}
	C = ad + A
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae != e {
		l = C
		n = ae
		goto K
	}
	D = C
i:
	E = D
L:
	if E == 0 {
		goto b
	}
	if r == 0 {
		goto M
	}
N:
	y = y + 1
	z = z + 16
	goto J
h:
	E = 0
	goto L
M:
	m.StepsLeft = b - 1
	aM = m.T0[q].(func(*base.Module, int32, int32) int32)(m, f, E)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto b
	}
	goto N
D:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(aP+G)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aQ&4 != 0 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = ag + (aU|g)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == -1 {
		goto d
	}
	o = ai + ag
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if g == aV {
		goto Q
	}
R:
	ah = o + 12
	goto P
S:
	if p == 0 {
		goto b
	}
	if r == 0 {
		goto T
	}
U:
	F = F + 1
	G = G + 16
	goto C
e:
	goto S
d:
	p = 0
	goto e
O:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aR) <= uint32(g) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	af = aS + g<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if aT != 0 {
		p = af
		goto e
	}
	goto d
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aW == 0 {
		p = o
		goto e
	}
	goto R
T:
	m.StepsLeft = b - 1
	aX = m.T0[q].(func(*base.Module, int32, int32) int32)(m, f, p)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto b
	}
	goto U
E:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a0 + 1
	goto F
H:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
	goto I
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, c, l, ab, u, ac, ad, ae, F, af, G, H, n, ag, ah, ai int32
	var v, g, aj, w, ak, al, am, I, J, K, an, ao, ap, x, o, L int32
	var N, d, y, e, O, P, Q, p, R, aq, ar, z, q, as, at, r int32
	var s, au, S, av, T, aw, U, V, ax, h, A, B, ay, t, i, C int32
	var f, az, aA, aB, j, aC, W, aD, k, aE, X, D, Y, Z, aF, E int32
	var aG int32
	aa = m.G0
	c = aa - 304
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ab != 6 {
		goto g
	}
	G = l1
	H = l
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	v = G
i:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aj == 6 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	if w&65280 != 0 {
		goto k
	}
	I = w
l:
	if I&255 == 6 {
		goto m
	}
	K = c + 16
	m.StepsLeft = b - 1
	an = Fn2830(m, K, c+8, 2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = K
	o = ap
c:
	L = 16
	N = o + L
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = d + L
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = y + e
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if P == 1 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1162(m, N, P, c+48)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = e
	q = y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto q
	}
	r = O
r:
	s = d + e + 15
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == s+1 {
		T = r
		goto t
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = s - 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+(c+48)))))
	if av != 0 {
		s = S
		goto s
	}
	T = S + 2
t:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = T
	i = r
	C = aw
d:
	f = t - i
	if f == C {
		goto u
	}
	if t == i {
		goto v
	}
	m.StepsLeft = b - 1
	j = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	W = j + 16
	if f != 0 {
		goto w
	}
x:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(W+f))) = uint8(aD)
	k = j
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aE&64 != 0 {
		goto y
	}
	X = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	D = x
A:
	if v != c+32 {
		E = D
		goto B
	}
	Y = v
	Z = D
C:
	m.StepsLeft = b - 1
	Fn4337(m, Y)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = Z
B:
	if c+16 == E {
		goto D
	}
e:
	m.G0 = c + 304
	m.StepsLeft = b
	return
E:
	n = c + 32
	m.StepsLeft = b - 1
	ag = Fn2830(m, n, c+12, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		v = n
		goto i
	}
	m.StepsLeft = b - 1
	Fn2808(m, 1, 4, n)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Y = n
	Z = l2
	goto C
g:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac
	if u&65280 != 0 {
		goto F
	}
	F = u
G:
	if F&255 != 6 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = c + 32
	H = af
	goto h
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	F = ae
	goto G
a:
	m.StepsLeft = b
	return
f:
	A = d + e + 17
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A - 1
	if h == B {
		goto I
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(A-2))))
	if ay == Q {
		A = B
		goto H
	}
	t = B
	i = h
	C = e
	goto d
n:
	V = c + 16
	m.StepsLeft = b - 1
	Fn2808(m, 2, 4, V)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	D = V
	goto A
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	x = l2
	o = g
	goto c
k:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	I = am
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	x = c + 16
	o = J
	goto c
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	p = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == e {
		goto K
	}
	R = p + y
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aq != Q {
		h = R
		goto f
	}
	p = p + 1
	goto J
K:
	h = O
	goto f
L:
	U = 1
	z = z - U
	q = q + U
	goto p
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+(c+48)))))
	if at != 0 {
		goto L
	}
	r = q
	goto r
I:
	t = h
	i = h
	C = e
	goto d
u:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		k = d
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
	k = d
	goto b
v:
	aB = *(*int32)(unsafe.Add(a, _consts[19]))
	k = aB
	goto b
w:
	base.MemoryCopy(m, W, i, f)
	goto x
y:
	X = 6
	goto z
D:
	m.StepsLeft = b - 1
	Fn4337(m, E)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1185(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aB, c, K, L, aC, w, aD, N, O, aE, aF, P, Q, e, x int32
	var aG, aH, R, aI, aJ, S, T, U, V, W, X, Y, aK, n, aL, aM int32
	var aN, aO, d, aP, Z, y, z, aa, ab, aQ, o, ac, aR, p, ad, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, ae, af, i, a0, a1, a2, a3, a4, ag int32
	var a5, ah, a6, a7, k, ai, aj, A, ak, al, a8, q, a9, f, ba, am int32
	var bb, bc, r, an, B, ao, C, ap, aq, bd, D, ar, be, l, bf, bg int32
	var as, bh, bi, at, g, E, j, F, bj, au, s, G, bk, bl, t, H int32
	var bm, bn, u, av, h, aw, ax, ay, bo, I, az, bp, v, bq, br, aA int32
	var bs int32
	var bt, bu int64
	J = 0
	aB = m.G0
	c = aB - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(K-3) <= 4294967293 {
		goto o
	}
	w = l0 + 48
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aD == 6 {
		goto p
	}
	N = 1
	O = c + 16
	m.StepsLeft = b - 1
	aE = Fn2829(m, w, O, N)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		P = O
		goto g
	}
	V = 9
	W = w
	X = N
	Y = 4
q:
	m.StepsLeft = b - 1
	Fn2807(m, V, X, 0, Y, W)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	n = Q + 16
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aM = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aM
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aO&1 != 0 {
		goto r
	}
s:
	ae = aL & 2
	if ae != 0 {
		goto t
	}
	ag = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if a5&4 == ag {
		f = ag
		goto d
	}
	ah = 0
	m.StepsLeft = b - 1
	a6 = Fn1179(m, n, e, ah, ah)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	k = a6
u:
	ai = k + 16
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = aj
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto w
	}
	ak = A - 1
	al = ak + ai
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if a8 != 46 {
		A = ak
		goto v
	}
	q = al
x:
	if q == 0 {
		f = k
		goto d
	}
	m.StepsLeft = b - 1
	Fn2855(m, c+16, 8455573, 9, q+1, aj+(q-ai^-1))
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = k
d:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ba&8 != 0 {
		goto y
	}
	if f != 0 {
		l = f
		goto i
	}
	at = 0
z:
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if at != 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	j = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if uint32(j) < uint32(E) {
		goto B
	}
	F = j
C:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = bj & 4
	if au != 0 {
		goto D
	}
	t = j
	H = j*24 + 8
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == F {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+H))))
	if bn != 0 {
		u = t
		goto j
	}
	t = t + 1
	H = H + 24
	goto E
k:
	V = S
	W = T
	X = U
	Y = 0
	goto q
o:
	L = 1
	m.StepsLeft = b - 1
	Fn2806(m, L, 2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		S = L
		T = J
		U = J
		goto k
	}
a:
	m.StepsLeft = b
	return
g:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	e = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if K == 1 {
		goto c
	}
	x = l0 - -64
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aG == 4 {
		goto F
	}
	R = 2
	m.StepsLeft = b - 1
	aI = Fn2822(m, x, c+12, R)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto c
	}
	S = 9
	T = x
	U = R
	goto k
p:
	P = w
	goto g
F:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	goto c
r:
	m.StepsLeft = b - 1
	d = Fn4620(m, n, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Z = 0
	if e == Z {
		goto b
	}
	y = d + e
	z = Z
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = z + (y - 1)
	if uint32(aa) < uint32(d) {
		goto H
	}
	ab = z - 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aQ == 47 {
		z = ab
		goto G
	}
	o = ab
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = o + y
	if uint32(d) <= uint32(ac) {
		goto J
	}
	aT = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aT)
b:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aX != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto s
H:
	aW = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aW)
	goto b
M:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(d+(e+p)+1))) = uint8(aV)
	goto b
N:
	aU = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aU)
	goto b
J:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aR != 47 {
		o = o - 1
		goto I
	}
	p = o
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = p + y
	if uint32(ad) < uint32(d) {
		goto N
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aS != 47 {
		goto M
	}
	p = p - 1
	goto O
K:
	m.StepsLeft = b - 1
	Fn2854(m, c+16, 8486422, 7, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto L
t:
	af = 0
	m.StepsLeft = b - 1
	i = Fn1179(m, n, e, af, af)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a1&64 == 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn2853(m, c+16, 8486530, 8, i)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if a4&4 != 0 {
		k = i
		goto u
	}
	f = i
	goto d
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a2 + 1
	goto Q
w:
	q = 0
	goto x
i:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bf&64 != 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	as = bg - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
l:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = base.B2i32(bi == 15)
	goto z
y:
	if f|ae == 0 {
		goto R
	}
	r = f
S:
	an = 16
	B = r + an
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	C = ao
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto U
	}
	ap = C - 1
	aq = ap + B
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bd != 46 {
		C = ap
		goto T
	}
	D = aq
V:
	if D != 0 {
		goto W
	}
	ar = ao
X:
	m.StepsLeft = b - 1
	Fn2855(m, c+an, 8486586, 8, B, ar)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	l = r
	goto i
R:
	am = 0
	m.StepsLeft = b - 1
	bb = Fn1179(m, n, e, am, am)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	r = bb
	goto S
U:
	D = 0
	goto V
W:
	ar = D - B
	goto X
A:
	bt = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto h
f:
	if h != 0 {
		goto Y
	}
	br = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = br
	aA = 6
	goto m
B:
	F = E
	goto C
e:
	h = 0
	goto f
j:
	if uint32(E) <= uint32(u) {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if au != 0 {
		goto Z
	}
	h = av + u*24
	goto f
D:
	s = j
	G = j<<4 | 8
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == F {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+G))))
	if bl != 0 {
		u = s
		goto j
	}
	s = s + 1
	G = G + 16
	goto aa
Z:
	h = av + u<<4
	goto f
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aw&65280 == 0 {
		v = h
		goto n
	}
	if aw&255 == 10 {
		goto ab
	}
	I = h
ac:
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	bp = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bp + 1
	v = I
n:
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bu
	aA = bq
	goto m
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = ax + 8
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+17)))
	if bo == 0 {
		v = ay
		goto n
	}
	I = ay
	goto ac
}
func Fn1232(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, l, z, U, A, V, B, q, W, C, D, X, Y, E, F, G int32
	var H, Z, aa, r, n, i, ab, I, ac, ad, J, h, s, K, o, j int32
	var c, d, L, g, t, ae, af, ag, ah, ai, aj, ak, al, u, v, w int32
	var x, am, an, N, O, ao, ap, aq, k, P, p, y, Q, R, ar, as int32
	var at, e, f, S int32
	T = m.G0
	l = T - 16
	m.G0 = l
	z = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != z {
		goto h
	}
	q = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto i
	}
	D = 1
	m.StepsLeft = b - 1
	X = Fn2829(m, q, l+12, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto j
	}
	E = D
	F = 9
	G = q
	H = 4
k:
	m.StepsLeft = b - 1
	Fn2807(m, F, E, 0, H, G)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
l:
	m.G0 = l + 16
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	i = Fn4609(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	I = i + 16
	if n != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(n+I))) = uint8(ac)
	ad = m.G0
	J = 16
	h = ad - J
	m.G0 = h
	s = i + J
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = s + K
	j = s
	c = K
	d = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(o) {
		goto p
	}
	if c != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	m.G0 = h + 16
	goto l
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	r = aa
	goto d
h:
	A = 1
	m.StepsLeft = b - 1
	Fn2806(m, A, A)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		B = 0
		E = B
		F = z
		G = 0
		H = B
		goto k
	}
b:
	m.StepsLeft = b
	return
i:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	r = C
	goto d
m:
	base.MemoryCopy(m, I, r+16, n)
	goto n
a:
	S = 1
	j = e + S
	c = f
	d = d + S
	goto o
c:
	k = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = j + k
	p = P + 1
	if uint32(o) <= uint32(p) {
		goto e
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(y < 48)|base.B2i32(55 < uint32(y))|base.B2i32(2 < uint32(k)) != 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(h+12+k))) = uint8(y)
	k = k + 1
	goto s
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L != 92 {
		goto f
	}
	g = j + 1
	if uint32(o) <= uint32(g) {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch t - 110 {
	case 0:
		goto t
	case 1, 2, 3, 5, 7, 9:
		goto c
	case 4:
		goto u
	case 6:
		goto v
	case 8:
		goto w
	case 10:
		goto x
	default:
	}
	switch t - 97 {
	case 0:
		goto y
	case 1:
		goto z
	case 2, 3, 4:
		goto c
	case 5:
		goto A
	default:
	}
	if t == 92 {
		goto B
	}
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
	e = j
	f = c
	goto a
x:
	u = j + 2
	if uint32(o) <= uint32(u) {
		goto c
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if base.B2i32(uint32(v-48) < 10)|base.B2i32(uint32(v|32-97) < 6) == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(v)
	w = j + 3
	if uint32(o) <= uint32(w) {
		goto g
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(uint32(x-48) < 10)|base.B2i32(uint32(x|32-97) < 6) == 0 {
		goto g
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(x)
	N = w
	O = -3
C:
	m.StepsLeft = b - 1
	ao = Fn6128(m, h+12, 0, 16)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ao)
	e = N
	f = O + c
	goto a
B:
	al = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(al)
	e = g
	f = c - 1
	goto a
A:
	ak = 12
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ak)
	e = g
	f = c - 1
	goto a
z:
	aj = 8
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aj)
	e = g
	f = c - 1
	goto a
w:
	ai = 11
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ai)
	e = g
	f = c - 1
	goto a
v:
	ah = 9
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	e = g
	f = c - 1
	goto a
y:
	ag = 7
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ag)
	e = g
	f = c - 1
	goto a
u:
	af = 13
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	e = g
	f = c - 1
	goto a
t:
	ae = 10
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ae)
	e = g
	f = c - 1
	goto a
g:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(an)
	N = u
	O = -2
	goto C
q:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aq)
	goto r
D:
	if k != 0 {
		goto E
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(at)
	e = p
	f = c - 1
	goto a
e:
	goto D
E:
	Q = h + 12
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+k))) = uint8(R)
	m.StepsLeft = b - 1
	ar = Fn6128(m, Q, R, 8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ar)
	e = P
	f = c - k
	goto a
}
func Fn1254(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, bO, c, ah, bP, ai, bQ, aS, aT, bR, bS, aU, aj, aV, G, bT int32
	var aW, aX, bU, bV, aY, ak, d, al, am, bW, bX, aZ, bY, bZ, an, b0 int32
	var b1, a0, a1, ao, b2, b3, H, b4, a2, I, ap, J, b5, x, y, aq int32
	var a3, K, b6, ar, z, o, f, as, g, L, b7, a4, N, at, O, b8 int32
	var a5, P, au, Q, b9, av, R, aw, S, ca, a6, a7, i, j, A, a8 int32
	var cb, T, ax, cc, a9, ba, bb, bc, ay, bd, az, p, q, U, be, cd int32
	var bf, bg, aA, bh, bi, bj, bk, V, bl, B, r, bm, bn, ce, e, s int32
	var h, W, cf, bo, X, aB, Y, cg, bp, Z, aC, aa, ch, aD, ab, aE int32
	var ac, ci, bq, br, k, l, C, bs, cj, ad, aF, ck, bt, bu, bv, bw int32
	var aG, bx, aH, t, u, ae, by, cl, bz, bA, v, cm, aI, aJ, aK, bB int32
	var bC, bD, aL, bE, aM, cn, D, af, ag, aN, co, bF, bG, n, E, cp int32
	var cq, cr, cs, aO, bH, F, bI, bJ, aP, aQ, aR, bK, bL, bM, bN, ct int32
	w = 0
	bO = m.G0
	c = bO - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = w
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(ah-5) <= 4294967292 {
		goto s
	}
	ai = l0 + 48
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bQ == 6 {
		goto t
	}
	aS = 1
	aT = c + 12
	m.StepsLeft = a - 1
	bR = Fn2829(m, ai, aT, aS)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		bI = ai
		bJ = aS
		goto j
	}
	aU = aT
u:
	aj = l0 - -64
	aV = *(*int32)(unsafe.Add(b, uint32(aU)))
	G = *(*int32)(unsafe.Add(b, uint32(aV)+12))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bT == 6 {
		goto v
	}
	aW = 2
	aX = c + 12
	m.StepsLeft = a - 1
	bU = Fn2829(m, aj, aX, aW)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		bI = aj
		bJ = aW
		goto j
	}
	aY = aX
w:
	ak = *(*int32)(unsafe.Add(b, uint32(aY)))
	d = *(*int32)(unsafe.Add(b, uint32(ak)+12))
	al = 1
	if ah == 2 {
		H = al
		goto e
	}
	am = l0 + 80
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if bW == 4 {
		goto x
	}
	aZ = 3
	m.StepsLeft = a - 1
	bY = Fn2822(m, am, c+8, aZ)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto k
	}
	aP = am
	aQ = aZ
	aR = 0
l:
	bK = aP
	bL = aR
	bM = aQ
	bN = 9
y:
	m.StepsLeft = a - 1
	Fn2807(m, bN, bM, 0, bL, bK)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
s:
	m.StepsLeft = a - 1
	Fn2806(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP == 0 {
		bK = w
		bL = w
		bM = w
		bN = 1
		goto y
	}
a:
	m.StepsLeft = a
	return
j:
	aP = bI
	aQ = bJ
	aR = 4
	goto l
t:
	aU = ai
	goto u
v:
	aY = aj
	goto w
e:
	if d == 0 {
		goto z
	}
	a2 = aV + 16
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if I != 0 {
		goto A
	}
	x = a2
	y = G
B:
	if H == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = y
	ar = y
D:
	z = ak + 16
	if d == 1 {
		goto E
	}
	bi = d - 2
	bj = 1
	bk = d - bj
	V = x + ar
	bl = V - d
	B = x
	r = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = V - B
	if uint32(bm) < uint32(d) {
		F = r
		goto b
	}
	bn = 0
	if base.B2i32(base.B2i32(uint32(d) < 9) == bn)&base.B2i32(1023 < uint32(bm)) == bn {
		goto G
	}
	cn = m.G0
	D = cn - 1024
	m.G0 = D
	if uint32(V-B) <= uint32(d-1) {
		goto i
	}
	af = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if af == 1024 {
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(af+D))) = d + 1
	af = af + 4
	goto H
k:
	if ah != 4 {
		H = al
		goto e
	}
	an = l0 + 96
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	switch b0 - 1 {
	case 0:
		a0 = al
		a1 = 0
		goto m
	default:
	case 3:
		goto J
	}
	ao = 4
	m.StepsLeft = a - 1
	b2 = Fn2822(m, an, c+ao, ao)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		aP = an
		aQ = ao
		aR = 1
		goto l
	}
	H = 0
	goto e
x:
	bX = *(*int32)(unsafe.Add(b, uint32(am)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = bX
	goto k
m:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = a1
	H = a0
	goto e
J:
	b1 = *(*int32)(unsafe.Add(b, uint32(an)))
	a0 = 0
	a1 = b1
	goto m
z:
	m.StepsLeft = a - 1
	Fn2813(m, 2)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto f
A:
	if I < 0 {
		goto K
	}
	J = I
L:
	if uint32(J) <= uint32(G) {
		goto M
	}
N:
	m.StepsLeft = a - 1
	Fn2810(m, 3, 8560744, 0)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto f
M:
	x = a2 + J
	y = G - J
	goto B
K:
	ap = I + G
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = ap
	if ap < 0 {
		goto N
	}
	J = ap
	goto L
C:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aq < 0 {
		goto O
	}
	K = aq
P:
	if base.B2i32(uint32(K) <= uint32(y))&base.B2i32(0 <= K) != 0 {
		ar = K
		goto D
	}
	m.StepsLeft = a - 1
	Fn2810(m, 4, 8560744, 0)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto f
O:
	a3 = aq + y
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = a3
	K = a3
	goto P
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	goto f
E:
	o = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	f = x
	as = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = x + ar - f
	L = 0
	if base.B2i32(f&3 == L)|base.B2i32(g == L) == L {
		goto R
	}
	i = f
	j = g
	A = base.B2i32(g != L)
g:
	if A == 0 {
		goto n
	}
	a8 = o & 255
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(a8 == cb)|base.B2i32(uint32(j) < 4) == 0 {
		goto S
	}
	bd = i
	az = j
T:
	if az == 0 {
		goto n
	}
	p = bd
	q = az
c:
	U = p
	be = q
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if o&255 == cd {
		goto V
	}
	bf = 1
	bg = be - bf
	if bg != 0 {
		U = U + bf
		be = bg
		goto U
	}
n:
	aA = 0
W:
	if aA == 0 {
		F = as
		goto b
	}
	bh = 1
	f = aA + bh
	as = as + bh
	goto Q
R:
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if b7 == o&255 {
		goto X
	}
	a4 = 1
	N = g - a4
	at = 0
	O = f + a4
	if base.B2i32(O&3 == at)|base.B2i32(N == at) != 0 {
		i = O
		j = N
		A = base.B2i32(N != at)
		goto g
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if b8 == o&255 {
		p = O
		q = N
		goto c
	}
	a5 = 2
	P = g - a5
	au = 0
	Q = f + a5
	if base.B2i32(Q&3 == au)|base.B2i32(P == au) != 0 {
		i = Q
		j = P
		A = base.B2i32(P != au)
		goto g
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if b9 == o&255 {
		p = Q
		q = P
		goto c
	}
	av = 3
	R = g - av
	aw = 0
	S = f + av
	if base.B2i32(S&av == aw)|base.B2i32(R == aw) != 0 {
		i = S
		j = R
		A = base.B2i32(R != aw)
		goto g
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if ca == o&255 {
		p = S
		q = R
		goto c
	}
	a6 = 4
	a7 = g - a6
	i = f + a6
	j = a7
	A = base.B2i32(a7 != 0)
	goto g
X:
	p = f
	q = g
	goto c
S:
	T = i
	ax = j
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = *(*int32)(unsafe.Add(b, uint32(T)))
	a9 = cc ^ a8*16843009
	ba = -2139062144
	if (16843008-a9|a9)&ba != ba {
		p = T
		q = ax
		goto c
	}
	bb = 4
	bc = T + bb
	ay = ax - bb
	if 3 < uint32(ay) {
		T = bc
		ax = ay
		goto Y
	}
	bd = bc
	az = ay
	goto T
V:
	aA = U
	goto W
o:
	B = bH + d
	r = r + 1
	goto F
G:
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(z+bk))))
	e = B
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bl) < uint32(e) {
		F = r
		goto b
	}
	s = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	h = bl + bj - e
	W = 0
	if base.B2i32(e&3 == W)|base.B2i32(h == W) == W {
		goto aa
	}
	k = e
	l = h
	C = base.B2i32(h != W)
h:
	if C == 0 {
		goto p
	}
	bs = s & 255
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(bs == cj)|base.B2i32(uint32(l) < 4) == 0 {
		goto ab
	}
	bx = k
	aH = l
ac:
	if aH == 0 {
		goto p
	}
	t = bx
	u = aH
d:
	ae = t
	by = u
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if s&255 == cl {
		goto ae
	}
	bz = 1
	bA = by - bz
	if bA != 0 {
		ae = ae + bz
		by = bA
		goto ad
	}
p:
	v = 0
af:
	if v == 0 {
		F = r
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(v+bk))))
	if cm == ce {
		goto ag
	}
ah:
	e = v + 1
	goto Z
aa:
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cf == s&255 {
		goto ai
	}
	bo = 1
	X = h - bo
	aB = 0
	Y = e + bo
	if base.B2i32(Y&3 == aB)|base.B2i32(X == aB) != 0 {
		k = Y
		l = X
		C = base.B2i32(X != aB)
		goto h
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if cg == s&255 {
		t = Y
		u = X
		goto d
	}
	bp = 2
	Z = h - bp
	aC = 0
	aa = e + bp
	if base.B2i32(aa&3 == aC)|base.B2i32(Z == aC) != 0 {
		k = aa
		l = Z
		C = base.B2i32(Z != aC)
		goto h
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if ch == s&255 {
		t = aa
		u = Z
		goto d
	}
	aD = 3
	ab = h - aD
	aE = 0
	ac = e + aD
	if base.B2i32(ac&aD == aE)|base.B2i32(ab == aE) != 0 {
		k = ac
		l = ab
		C = base.B2i32(ab != aE)
		goto h
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if ci == s&255 {
		t = ac
		u = ab
		goto d
	}
	bq = 4
	br = h - bq
	k = e + bq
	l = br
	C = base.B2i32(br != 0)
	goto h
ai:
	t = e
	u = h
	goto d
ab:
	ad = k
	aF = l
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ck = *(*int32)(unsafe.Add(b, uint32(ad)))
	bt = ck ^ bs*16843009
	bu = -2139062144
	if (16843008-bt|bt)&bu != bu {
		t = ad
		u = aF
		goto d
	}
	bv = 4
	bw = ad + bv
	aG = aF - bv
	if 3 < uint32(aG) {
		ad = bw
		aF = aG
		goto aj
	}
	bx = bw
	aH = aG
	goto ac
ae:
	v = ae
	goto af
ag:
	aI = 0
	if bi == aI {
		aM = aI
		goto q
	}
	aJ = ak + 17
	aK = v + 1
	bB = bi
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if bC == bD {
		goto al
	}
	aM = bC - bD
q:
	if aM == 0 {
		bH = v
		goto o
	}
	goto ah
al:
	aL = 1
	bE = bB - aL
	if bE != 0 {
		aJ = aJ + aL
		aK = aK + aL
		bB = bE
		goto ak
	}
	aM = aI
	goto q
am:
	if aO == 0 {
		F = r
		goto b
	}
	bH = aO
	goto o
r:
	m.G0 = D + 1024
	goto am
i:
	aO = 0
	goto r
I:
	ag = d
	aN = z
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ag != 0 {
		goto ao
	}
	bG = V - d
	n = B
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bG) < uint32(n) {
		goto i
	}
	E = 0
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == E {
		aO = n
		goto r
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(z+E))))
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(n+E))))
	if cp == cq {
		E = E + 1
		goto aq
	}
	if n == bG {
		goto i
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(n+d))))
	cs = *(*int32)(unsafe.Add(b, uint32(D+cr<<2)))
	n = n + cs
	goto ap
ao:
	co = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	*(*int32)(unsafe.Add(b, uint32(D+co<<2))) = ag
	bF = 1
	ag = ag - bF
	aN = aN + bF
	goto an
}
func Fn1263(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aw, c, p, ax, q, ay, az, L, aA, aB, r, aC, aD, N, aE int32
	var aF, s, aG, aH, O, aI, aJ, t, P, aK, aL, Q, R, S, aM, aN int32
	var T, aO, U, V, W, aP, aQ, u, aR, v, X, i, w, Y, Z, x int32
	var g, aS, aT, aa, ab, ac, d, ad, ae, j, e, k, f, aU, y, af int32
	var ag, z, ah, ai, aj, ak, al, A, am, B, C, D, E, F, G, H int32
	var I, J, an, ao, ap, K, aq, ar, l, n, o, as, at, au, av, aV int32
	h = 0
	aw = m.G0
	c = aw - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(h)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-6) <= 4294967292 {
		goto k
	}
	q = l0 + 48
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ay == 6 {
		goto l
	}
	L = 1
	m.StepsLeft = b - 1
	aA = Fn2829(m, q, c+28, L)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		aq = q
		ar = L
		goto e
	}
m:
	r = l0 - -64
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aC == 6 {
		goto n
	}
	N = 2
	m.StepsLeft = b - 1
	aE = Fn2829(m, r, c+24, N)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		aq = r
		ar = N
		goto e
	}
o:
	s = l0 + 80
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aG == 4 {
		goto p
	}
	O = 3
	m.StepsLeft = b - 1
	aI = Fn2822(m, s, c+20, O)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto f
	}
	l = s
	n = O
	o = 0
c:
	as = o
	at = l
	au = n
	av = 9
q:
	m.StepsLeft = b - 1
	Fn2807(m, av, au, 0, as, at)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn2806(m, 3, 5)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		as = 0
		at = h
		au = h
		av = 1
		goto q
	}
a:
	m.StepsLeft = b
	return
e:
	l = aq
	n = ar
	o = 4
	goto c
l:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	goto m
n:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	goto o
f:
	if p == 3 {
		goto r
	}
	t = l0 + 96
	P = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aK - P {
	case 0:
		Q = 0
		R = P
		goto g
	default:
	case 3:
		goto s
	}
	S = 4
	m.StepsLeft = b - 1
	aM = Fn2822(m, t, c+16, S)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		l = t
		n = S
		o = 1
		goto c
	}
	T = 0
t:
	if p != 5 {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aO - 2 {
	case 0:
		goto u
	case 1:
		U = 1
		goto h
	default:
	}
	V = 5
	W = l0 + 112
	m.StepsLeft = b - 1
	aP = Fn2819(m, W, c+15, V)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto d
	}
	l = W
	n = V
	o = 2
	goto c
p:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	goto f
i:
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w < 0 {
		goto v
	}
	g = w
w:
	if uint32(i) < uint32(g) {
		goto x
	}
	if v == 0 {
		goto y
	}
	d = v
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = 16
	j = ad + ae
	e = i - g
	k = g + X + ae
	f = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if aU == 0 {
		goto A
	}
	if k == j {
		K = 0
		goto j
	}
	if uint32(e) < uint32(f) {
		goto B
	}
	A = f
C:
	if uint32(d) < uint32(A) {
		goto D
	}
	am = A
E:
	B = k
	C = j
	D = am
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto G
	}
	E = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32(F-65) < 26 {
		goto H
	}
	H = F
I:
	if uint32(G-65) < 26 {
		goto J
	}
	I = G
K:
	if H == I {
		B = B + E
		C = C + E
		D = D - E
		goto F
	}
	K = H - I
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto b
r:
	v = 0
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	T = R
	goto t
s:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = aL
	R = 0
	goto g
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T|base.B2i32(0 < u) != 0 {
		v = u
		goto i
	}
	if u == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn2810(m, 4, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(U)
	goto d
u:
	U = 0
	goto h
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
v:
	Y = w + i
	Z = 0
	if Z < Y {
		goto M
	}
	x = Z
N:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	g = x
	goto w
M:
	x = Y
	goto N
x:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8560744, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
y:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ab = i - g
	if uint32(ab) < uint32(aa) {
		goto O
	}
	ac = ab
P:
	d = ac
	goto z
O:
	ac = aa
	goto P
A:
	if k == j {
		goto Q
	}
	if uint32(e) < uint32(f) {
		goto R
	}
	y = f
S:
	if uint32(d) < uint32(y) {
		goto T
	}
	af = y
U:
	m.StepsLeft = b - 1
	ag = Fn6131(m, k, j, af)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto V
	}
	if uint32(d) < uint32(f) {
		goto W
	}
	z = f
X:
	if uint32(e) < uint32(z) {
		goto Y
	}
	ah = 1
Z:
	if uint32(d) < uint32(e) {
		goto aa
	}
	ai = e
ab:
	if ai != z {
		goto ac
	}
	aj = 0
ad:
	ak = aj
ae:
	al = ak
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	goto b
Q:
	al = 0
	goto af
R:
	y = e
	goto S
T:
	af = d
	goto U
V:
	ak = ag
	goto ae
W:
	z = d
	goto X
Y:
	ah = -1
	goto Z
aa:
	ai = d
	goto ab
ac:
	aj = ah
	goto ad
B:
	A = e
	goto C
D:
	am = d
	goto E
G:
	if uint32(d) < uint32(f) {
		goto ag
	}
	J = f
ah:
	if uint32(e) < uint32(J) {
		goto ai
	}
	an = 1
aj:
	if uint32(d) < uint32(e) {
		goto ak
	}
	ao = e
al:
	if ao != J {
		goto am
	}
	ap = 0
an:
	K = ap
	goto j
H:
	H = F | 32
	goto I
J:
	I = G | 32
	goto K
ag:
	J = d
	goto ah
ai:
	an = -1
	goto aj
ak:
	ao = d
	goto al
am:
	ap = an
	goto an
}
func Fn1352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	a := m.M
	var r, s, t, u, ag, v, e, w, ah, x, y, ai, z, A, aj, B int32
	var ak, C, al, D, am, E, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var F, G, ax, f, H, g, j, k, l, h, n, o, p, b, q, I int32
	var J, K, L, ay, N, O, P, Q, az, i, aA, R, aB, aC, aD, S int32
	var aE, aF, aG, aH, T, U, d, V, aI, W, X, aJ, Y, Z, aK, aa int32
	var ab, aL, ac, aM, ad, aN, ae, aO, af, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX int32
	_ = aw
	r = l4 >> 31
	s = 255
	t = 2
	u = l1 & s << (uint(t) % 32)
	ag = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	v = 6
	e = 1020
	w = int32(uint32(l1)>>(uint(v)%32)) & e
	ah = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	x = 14
	y = int32(uint32(l1)>>(uint(x)%32)) & e
	ai = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	z = 22
	A = int32(uint32(l1)>>(uint(z)%32)) & e
	aj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	B = l0 & s << (uint(t) % 32)
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	C = int32(uint32(l0)>>(uint(v)%32)) & e
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	D = int32(uint32(l0)>>(uint(x)%32)) & e
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	E = int32(uint32(l0)>>(uint(z)%32)) & e
	an = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32])))
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34])))
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[36])))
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
	f = ao | (ap | (aq | (ar | (as | (at | (au | av))))))
	H = l5
	g = ag | (ah | (ai | (aj | (ak | (al | (am | an))))))
	j = l4 ^ r - r
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if j != 0 {
			l = f
			n = 0
			p = H
			q = g
			k = l
			h = n
			o = p
			b = q
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				if h == 64 {
					break
				}
				I = 4032
				J = 16515072
				K = 258048
				L = int32(uint32(b)>>15)&63 | (int32(uint32(b)>>13)&I | (base.I32_rotl(b, int32(23))&J | int32(uint32(b)>>11)&K))
				ay = *(*int32)(unsafe.Add(a, uint32(h+(l5+G))))
				N = b<<1&62 | (b<<3&I | (b<<7&J | (b<<5&K | int32(uint32(b)>>31))))
				O = (L ^ N) & ax
				P = L ^ ay ^ O
				Q = 4095
				az = int32(*(*uint8)(unsafe.Add(a, uint32(P&Q)+uint32(_consts[37]))))
				i = 2
				aA = *(*int32)(unsafe.Add(a, uint32(az<<(uint(i)%32))+uint32(_consts[38])))
				R = 12
				aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(R)%32)))+uint32(_consts[39]))))
				aC = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(i)%32))+uint32(_consts[40])))
				aD = *(*int32)(unsafe.Add(a, uint32(h+(l5+F))))
				S = N ^ aD ^ O
				aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(R)%32)))+uint32(_consts[41]))))
				aF = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(i)%32))+uint32(_consts[42])))
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(S&Q)+uint32(_consts[43]))))
				aH = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(i)%32))+uint32(_consts[44])))
				T = k ^ (aA | aC | aF | aH)
				l = b
				n = h + 4
				p = T
				q = T
				k = l
				h = n
				o = p
				b = q
				continue
				break
			}
			f = o
			H = o
			g = k
			j = j - 1
			continue
		}
		break
		break
	}
	U = 2
	d = 1020
	V = g << (uint(U) % 32) & d
	aI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[45])))
	W = 6
	X = int32(uint32(g)>>(uint(W)%32)) & d
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[46])))
	Y = 14
	Z = int32(uint32(g)>>(uint(Y)%32)) & d
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[47])))
	aa = 22
	ab = int32(uint32(g)>>(uint(aa)%32)) & d
	aL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[48])))
	ac = f << (uint(U) % 32) & d
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	ad = int32(uint32(f)>>(uint(W)%32)) & d
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[50])))
	ae = int32(uint32(f)>>(uint(Y)%32)) & d
	aO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	af = int32(uint32(f)>>(uint(aa)%32)) & d
	aP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI | (aJ | (aK | (aL | (aM | (aN | (aO | aP))))))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[53])))
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[54])))
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[55])))
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56])))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[57])))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59])))
	aX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ | (aR | (aS | (aT | (aU | (aV | (aW | aX))))))
	m.StepsLeft = c
	return
}
func Fn1410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, h, A, g, ah, ai, d, aj, i, j, k, ak, al, am, c int32
	var an, l, n, o, B, C, D, ao, E, ap, F, p, G, H, I, J int32
	var K, L, q, N, aq, r, ar, e, as, at, s, t, u, O, P, Q int32
	var R, S, T, U, V, W, X, Y, au, av, v, Z, aa, ab, ac, f int32
	var w, x, aw, ax, ad, ay, az, aA, ae, aB int32
	var af, ag int64
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = y + z
	A = 2147483646
	if base.B2i32(uint32(A) < uint32(y))|base.B2i32(uint32(A) < uint32(z)) != 0 {
		goto a
	}
	g = h + 2
	if 1073741823 <= uint32(g) {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = base.I64_extend_i32_u(g) << 2
	if base.B2i32(int64(uint64(af)>>32) == 0) == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ai = Fn6158(m, ah, base.I32_wrap_i64(af))
	a = m.M
	b = m.StepsLeft
	d = ai
h:
	if d == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aj != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto c
	}
	j = i
	k = i<<2 + d - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	j = j - 1
	k = k - 4
	goto i
b:
	m.StepsLeft = b
	return -1
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = h - aa
	if uint32(ab) <= uint32(h) {
		goto j
	}
	ac = 0
k:
	f = aa << 2
	w = ac
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 0 {
		goto m
	}
	if x != 0 {
		goto n
	}
o:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ax&64 == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ad == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ad+f)))
	if ay == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az+f)))
	m.StepsLeft = b - 1
	Fn6156(m, aA)
	a = m.M
	b = m.StepsLeft
d:
	f = f + 4
	w = w - 1
	goto l
g:
	*(*int32)(unsafe.Add(a, _consts[61])) = 48
	d = 0
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ak&64 != 0 {
		goto p
	}
q:
	q = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = q + 2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+q))))
	if aq != 0 {
		q = N
		goto r
	}
	r = N >> 1
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + ar
	m.StepsLeft = b - 1
	e = Fn6155(m, r)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto s
	}
	s = l0
	t = e
	u = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		Q = 1
		goto u
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(O)
	P = 1
	if O != 0 {
		s = s + 2
		t = t + P
		u = u - P
		goto t
	}
	Q = 0
u:
	if Q != 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = 2
	*(*int32)(unsafe.Add(a, uint32(d+T<<(uint(U)%32)+R<<(uint(U)%32)))) = e
	V = T
	W = S
w:
	X = 2
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d+V<<(uint(X)%32)+W<<(uint(X)%32)))) = Y
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if au&32 == Y {
		v = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(av+g<<2) < 65537 {
		v = e
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	goto b
e:
	if v != 0 {
		goto x
	}
	Z = -1
y:
	m.StepsLeft = b
	return Z
p:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = base.I64_extend_i32_u(g) << 2
	if base.B2i32(int64(uint64(ag)>>32) == 0) == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	am = Fn6158(m, al, base.I32_wrap_i64(ag))
	a = m.M
	b = m.StepsLeft
	c = am
A:
	if c == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if an != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto f
	}
	n = l
	o = l<<2 + c - 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	n = n - 1
	o = o - 4
	goto B
z:
	*(*int32)(unsafe.Add(a, _consts[61])) = 48
	c = 0
	goto A
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c
	if l3 == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = ao + 144
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	F = 0
	if base.B2i32(ap&32 == F)|base.B2i32(uint32(E) < 65536) == F {
		goto D
	}
	m.StepsLeft = b - 1
	p = Fn6155(m, 144)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = 2
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c+G<<(uint(H)%32)+I<<(uint(H)%32)))) = p
	if p == 0 {
		goto E
	}
	base.MemoryCopy(m, p, l3, int32(144))
	J = G
	K = I
F:
	L = 2
	*(*int32)(unsafe.Add(a, uint32(c+J<<(uint(L)%32)+K<<(uint(L)%32)+4))) = 0
	goto q
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = 2
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c+B<<(uint(C)%32)+D<<(uint(C)%32)))) = 0
	J = B
	K = D
	goto F
D:
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	goto b
E:
	v = 0
	goto e
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = at
	W = as
	goto w
v:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
x:
	Z = 0
	goto y
j:
	ac = ab
	goto k
m:
	m.StepsLeft = b - 1
	Fn6156(m, x)
	a = m.M
	b = m.StepsLeft
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ae
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	Fn6156(m, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ae
	goto b
n:
	aw = *(*int32)(unsafe.Add(a, uint32(x+f)))
	m.StepsLeft = b - 1
	Fn6156(m, aw)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn1429(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aF, c, L, N, aG, w, aH, O, aI, aJ, aK, d, aL, P, o int32
	var aM, p, aN, q, aO, r, aP, x, g, Q, R, S, T, y, U, V int32
	var W, z, X, Y, aQ, j, Z, aa, A, aR, aS, ab, aT, aU, ac, ad int32
	var ae, af, ag, ah, ai, aV, aW, aj, ak, aX, al, aY, aZ, a0, a1, a2 int32
	var a3, B, k, C, D, a4, am, a5, a6, a7, a8, a9, ba, an, ao, bb int32
	var bc, bd, be, bf, e, bg, s, bh, t, bi, ap, u, bj, E, h, aq int32
	var ar, as, at, F, au, av, aw, G, ax, ay, bk, l, i, n, bl, az int32
	var bm, bn, bo, bp, aA, f, aB, bq, br, H, I, bs, bt, bu, aC, J int32
	var K, aD, bv, bw, aE, bx, by int32
	_ = bo
	v = 0
	aF = m.G0
	c = aF - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = v
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L-3) <= 4294967293 {
		goto m
	}
	w = l0 + 48
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aH == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	aI = Fn2829(m, w, c+8, 1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = aK
p:
	if d == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = d + 16
	if o&3 == 0 {
		g = o
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aM == 0 {
		goto r
	}
	p = d + 17
	if p&3 == 0 {
		g = p
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aN == 0 {
		j = p
		goto d
	}
	q = d + 18
	if q&3 == 0 {
		g = q
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aO == 0 {
		j = q
		goto d
	}
	r = d + 19
	if r&3 == 0 {
		g = r
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP == 0 {
		j = r
		goto d
	}
	x = d + 20
	if x&3 != 0 {
		j = x
		goto d
	}
	g = x
c:
	Q = g - 5
	R = g - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 4
	T = Q + S
	y = R + S
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = y
		goto s
	}
	W = T
	z = y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 1
	Y = W + X
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aQ != 0 {
		W = Y
		z = z + X
		goto t
	}
	j = Y
d:
	Z = j - o
u:
	if P == Z {
		aa = P
		goto i
	}
o:
	af = 9
	ag = w
	ah = 1
	ai = 16
v:
	m.StepsLeft = b - 1
	Fn2807(m, af, ah, 0, ai, ag)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
g:
	if 4096 <= uint32(aa) {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if aj&-1073746109 != 0 {
		goto x
	}
	al = c + 172
	base.MemoryFill(m, al, int32(0), int32(48))
	m.StepsLeft = b - 1
	aY = Fn1405(m, d+16, aj&4284, al)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	switch aY + 3 {
	case 0:
		goto h
	default:
	case 3:
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	af = ac
	ag = ad
	ah = ae
	ai = 0
	goto v
m:
	N = 1
	m.StepsLeft = b - 1
	Fn2806(m, N, 2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		ac = N
		ad = v
		ae = v
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	if L == 1 {
		goto g
	}
	A = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR == 4 {
		goto z
	}
	ab = 2
	m.StepsLeft = b - 1
	aT = Fn2822(m, A, c+220, ab)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto g
	}
	ac = 9
	ad = A
	ae = ab
	goto j
n:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	d = O
	goto p
q:
	aL = *(*int32)(unsafe.Add(a, 12))
	aa = aL
	goto i
r:
	Z = 0
	goto u
z:
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = aS
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4096
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8417049, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	ak = 0
	m.StepsLeft = b - 1
	Fn5906(m, ak, 2, 8461217, ak)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	m.StepsLeft = b - 1
	a2 = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a2
	B = 0
	k = B
	C = B
	D = B
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if uint32(a4) <= uint32(D) {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, _consts[62]))
	if am == 0 {
		goto k
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a5 == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+k)))
	m.StepsLeft = b - 1
	a8 = Fn2285(m, a7, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		aA = 1
		goto D
	}
k:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+223)))
	if ba&64 != 0 {
		goto E
	}
F:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+188))
	e = *(*int32)(unsafe.Add(a, uint32(bf+k)))
	if e&3 == 0 {
		h = e
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bg == 0 {
		goto G
	}
	s = e + 1
	if s&3 == 0 {
		h = s
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bh == 0 {
		l = s
		goto f
	}
	t = e + 2
	if t&3 == 0 {
		h = t
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bi == 0 {
		l = t
		goto f
	}
	ap = 3
	u = e + ap
	if u&ap == 0 {
		h = u
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bj == 0 {
		l = u
		goto f
	}
	E = e + 4
	if E&3 != 0 {
		l = E
		goto f
	}
	h = E
e:
	aq = h - 5
	ar = h - 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 4
	at = aq + as
	F = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	av = -2139062144
	if (16843008-au|au)&av == av {
		aq = at
		ar = F
		goto H
	}
	aw = at
	G = F
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	ay = aw + ax
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bk != 0 {
		aw = ay
		G = G + ax
		goto I
	}
	l = ay
f:
	i = l - e
J:
	m.StepsLeft = b - 1
	n = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	az = n + 16
	if i != 0 {
		goto K
	}
L:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(i+az))) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = n
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bo = Fn4466(m, bn, c+152)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
l:
	aA = C
D:
	k = k + 4
	C = aA
	D = D + 1
	goto B
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a0 == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if a1 != 0 {
		goto A
	}
	goto h
C:
	f = c + 172
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aB != 0 {
		goto M
	}
N:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bu != 0 {
		goto O
	}
P:
	if C&1 == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if bx != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4478(m, aE)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
E:
	an = c + 8
	ao = 0
	base.MemoryFill(m, an, ao, int32(144))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+k)))
	m.StepsLeft = b - 1
	bd = Fn6251(m, bc, an, ao)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if be&61440 != 16384 {
		goto l
	}
	goto F
G:
	i = 0
	goto J
K:
	base.MemoryCopy(m, az, e, i)
	goto L
M:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	H = aB + bq<<2
	I = br
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
		m.StepsLeft = b - 1
		Fn6156(m, bt)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn6156(m, bs)
	a = m.M
	b = m.StepsLeft
	H = H + 4
	I = I - 1
	goto Q
O:
	aC = 0
	J = aC
	K = aC
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(uint32(bv) <= uint32(K)) {
		bw = *(*int32)(unsafe.Add(a, uint32(J+aD)))
		m.StepsLeft = b - 1
		Fn6156(m, bw)
		a = m.M
		b = m.StepsLeft
		J = J + 4
		K = K + 1
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn6156(m, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto P
	goto S
}
func Fn1440(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ay, o, O, az, P, aA, u, aB, Q, R, aC, aD, aE, d, S int32
	var aF, v, aG, w, aH, x, aI, y, aJ, A, j, T, U, V, W, B int32
	var X, Y, Z, C, aa, ab, aK, p, ac, D, E, F, G, aL, aM, k int32
	var l, ad, aN, aO, c, aP, aQ, ae, af, q, g, e, h, H, ag, ah int32
	var ai, aj, ak, al, aR, am, I, an, ao, ap, aq, aS, aT, r, f, ar int32
	var as, aU, aV, J, K, L, aW, at, i, au, aX, aY, aZ, av, a0, a1 int32
	var a2, a3, s, a4, a5, n, a6, aw, a7, a8, t, z, a9, ax int32
	N = 0
	ay = m.G0
	o = ay - 16
	m.G0 = o
	O = 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if az != O {
		goto n
	}
	u = l0 + 48
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aB == 6 {
		goto o
	}
	R = 1
	m.StepsLeft = b - 1
	aC = Fn2829(m, u, o+12, R)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = aE
q:
	if d == 0 {
		goto g
	}
	S = 16
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = d + S
	if v&3 == 0 {
		j = v
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aG == 0 {
		goto r
	}
	w = d + 17
	if w&3 == 0 {
		j = w
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aH == 0 {
		p = w
		goto d
	}
	x = d + 18
	if x&3 == 0 {
		j = x
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aI == 0 {
		p = x
		goto d
	}
	y = d + 19
	if y&3 == 0 {
		j = y
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aJ == 0 {
		p = y
		goto d
	}
	A = d + 20
	if A&3 != 0 {
		p = A
		goto d
	}
	j = A
c:
	T = j - 5
	U = j - 4
s:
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
		goto s
	}
	Z = W
	C = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aK != 0 {
		Z = ab
		C = C + aa
		goto t
	}
	p = ab
d:
	ac = p - v
u:
	if aF == ac {
		goto g
	}
	D = 1
	E = 9
	F = u
	G = S
h:
	m.StepsLeft = b - 1
	Fn2807(m, E, D, 0, G, F)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
v:
	m.G0 = o + 16
	m.StepsLeft = b
	return
g:
	aM = m.G0
	k = aM - 32
	m.G0 = k
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(ad-3) < uint32(l) {
		goto w
	}
	m.StepsLeft = b - 1
	c = Fn4613(m, 4, l, 24)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 39
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aQ)
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	af = 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l<<(uint(af)%32) | af
	q = c + 16
	g = ae
	e = 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) < uint32(l) {
		goto y
	}
	aW = 39
	*(*uint16)(unsafe.Add(a, uint32(e+q))) = uint16(aW)
	at = 1
	i = e + at
	au = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(au+at) < uint32(i) {
		goto z
	}
	if uint64(base.I64_extend_i32_u(l)<<2|3-base.I64_extend_i32_u(i)) < 4097 {
		goto A
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a2&64 != 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	s = Fn4611(m, c, i&-8+24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a5 & -513
	t = s
f:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	z = t
j:
	m.G0 = k + 32
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a9&64 != 0 {
		goto B
	}
	ax = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	goto v
n:
	P = 1
	m.StepsLeft = b - 1
	Fn2806(m, P, P)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		D = 0
		E = O
		F = N
		G = N
		goto h
	}
a:
	m.StepsLeft = b
	return
o:
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	d = Q
	goto q
p:
	D = R
	E = 9
	F = u
	G = 16
	goto h
r:
	ac = 0
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	m.StepsLeft = b - 1
	Fn4555(m, 8421892, k)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[19]))
	z = aO
	goto j
y:
	h = g + (d + 16)
	H = l - g
	ag = 0
	if h == ag {
		f = ag
		goto k
	}
	if H == 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ai = base.I32_extend8_s(ah)
	if 0 <= ai {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, _consts[64]))
	if aj != 0 {
		goto E
	}
	ak = 28034768
	*(*int32)(unsafe.Add(a, _consts[64])) = ak
	al = ak
F:
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if aR == 0 {
		r = 1
		goto e
	}
	am = ah - 194
	if 50 < uint32(am) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[65])))
	an = 6
	if base.B2i32(I<<(uint(H*an-an)%32) < 0)&base.B2i32(uint32(H) <= 3) != 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ap = int32(uint32(ao) >> 3)
	if 7 < uint32(ap-16|(ap+I>>26)) {
		goto b
	}
	aq = ao - 128 | I<<6
	if 0 <= aq {
		r = 2
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if 63 < uint32(aS-128) {
		goto b
	}
	if 0 <= aq<<6 {
		r = 3
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if 63 < uint32(aT-128) {
		goto b
	}
	r = 4
e:
	f = r
k:
	if f < 0 {
		K = g
		L = e
		goto l
	}
	if 2 <= uint32(f) {
		goto G
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ar == 39 {
		goto H
	}
	J = e
I:
	*(*uint8)(unsafe.Add(a, uint32(J+q))) = uint8(ar)
	K = g
	L = J + 1
l:
	g = K + 1
	e = L
	goto x
b:
	*(*int32)(unsafe.Add(a, _consts[61])) = 25
	r = -1
	goto e
D:
	f = base.B2i32(ai != 0)
	goto k
E:
	al = aj
	goto F
G:
	if f != 0 {
		goto J
	}
K:
	K = g + f - 1
	L = e + f
	goto l
J:
	base.MemoryCopy(m, e+q, h, f)
	goto K
H:
	as = e + q
	aU = 23591
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(aU)
	aV = 39
	*(*uint8)(unsafe.Add(a, uint32(as+2))) = uint8(aV)
	J = e + 3
	goto I
z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = au
	m.StepsLeft = b - 1
	Fn4555(m, 8421835, k+16)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aY&64 != 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	av = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
m:
	a1 = *(*int32)(unsafe.Add(a, _consts[19]))
	z = a1
	goto j
A:
	t = c
	goto f
i:
	m.StepsLeft = b - 1
	n = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	aw = e + 2
	if aw != 0 {
		goto L
	}
M:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a7&64 != 0 {
		t = n
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 - 1
	t = n
	goto f
L:
	base.MemoryCopy(m, n+16, q, aw)
	goto M
B:
	ax = 6
	goto C
}
func Fn1574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, J, h, j, K, L, N, O, P, k, s, Q, R, S, n, t int32
	var u, T, e, U, V, W, v, f, w, X, o, Y, x, Z, y, aa int32
	var ab, ac, p, z, q, A, l, ad, ae, g, af, ag, ah, B, C, ai int32
	var D, aj, ak, al, E, F, am, an, ao, ap, aq, ar, as, G, at, au int32
	var av, r, H, i, aw, ax, ay, az, aA, aB, aC, aD, aE, I, c int32
	var aF int64
	d = 0
	J = m.G0
	h = J - 96
	m.G0 = h
	if base.B2i32(l0 == d)|base.B2i32(base.B2i32(l1 == d) == base.B2i32(l2 != d)) != 0 {
		c = 2
		goto b
	}
	j = 0
	K = *(*int32)(unsafe.Add(a, _consts[66]))
	if K == j {
		k = j
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[67]))
	if L == 0 {
		k = j
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[68]))
	if N == 0 {
		k = j
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[69]))
	if O == 0 {
		k = j
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[70]))
	k = base.B2i32(P != 0)
d:
	if k != 1 {
		goto k
	}
	if l1 == 0 {
		goto f
	}
	if l0 == 0 {
		goto l
	}
	s = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q != 0 {
		n = s
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if R != 0 {
		n = s
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = base.B2i32(S != 0)
g:
	t = n
m:
	u = 0
	if base.B2i32(l1 == u)|base.B2i32(l2 == u) != 0 {
		f = d
		goto c
	}
	if t == 1 {
		goto n
	}
o:
	e = l1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(e) {
		goto q
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch U - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		v = e
		goto h
	default:
		f = d
	case 4:
		goto r
	}
c:
	if f != 0 {
		goto f
	}
	c = 1
b:
	m.G0 = h + 96
	m.StepsLeft = b
	return c
k:
	c = 10
	goto b
f:
	m.StepsLeft = b - 1
	w = Fn1512(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	if l1 == o {
		c = o
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if Y == 0 {
		goto s
	}
t:
	if l0 == 0 {
		goto u
	}
	y = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa != 0 {
		p = y
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab != 0 {
		p = y
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = base.B2i32(ac != 0)
i:
	z = p
v:
	if z == 1 {
		goto w
	}
	if l1 == l2 {
		c = 0
		goto b
	}
	q = l1
x:
	A = 3
	l = l2 - q
	if 4294967291 < uint32(l) {
		c = A
		goto b
	}
	ad = 9206484
	ae = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	g = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, ad, l+4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if g == 0 {
		c = A
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ah)
	B = g + 3
	if l != 0 {
		goto y
	}
z:
	C = B + l
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ai)
	m.StepsLeft = b - 1
	D = Fn1555(m, h+12, g, C)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if D != 0 {
		goto A
	}
	E = h + 12
	m.StepsLeft = b - 1
	F = Fn1533(m, E)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if F != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aF = *(*int64)(unsafe.Add(a, uint32(h)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(h)+60)) = 0
	m.StepsLeft = b - 1
	Fn1556(m, h+12)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, 9206484, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l0 == 0 {
		goto C
	}
	G = 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at != 0 {
		r = G
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au != 0 {
		r = G
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = base.B2i32(av != 0)
j:
	H = r
D:
	if H == 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aw != ax {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	az = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32))(m, 9206484, i)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
e:
	m.StepsLeft = b - 1
	aB = Fn1522(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aD = Fn1524(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto F
	}
	I = 3
G:
	c = I
	goto b
l:
	t = 0
	goto m
n:
	if uint32(l2) <= uint32(l1) {
		f = d
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if T != 47 {
		f = d
		goto c
	}
	goto o
q:
	f = 1
	goto c
h:
	e = v + 1
	goto p
r:
	if l2-e < 3 {
		f = d
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch V - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		f = d
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	switch W - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		v = e + 2
		goto h
	default:
		f = d
		goto c
	}
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	x = Fn1533(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if x != 0 {
		c = x
		goto b
	}
	goto t
u:
	z = 0
	goto v
w:
	q = l1 + 1
	goto x
y:
	base.MemoryCopy(m, B, q, l)
	goto z
A:
	ak = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int32))(m, 9206484, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = D
	goto b
B:
	m.StepsLeft = b - 1
	Fn1556(m, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, 9206484, g)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = F
	goto b
C:
	H = 0
	goto D
E:
	c = 3
	goto b
F:
	I = 0
	goto G
}
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, S, aw, ax, ay, az, aA, c, e, T, D, E, U, V, aB, s int32
	var t, u, W, aC, X, aD, F, Y, Z, j, v, w, G, x, k, l int32
	var H, y, I, aa, z, ab, ac, ad, ae, n, J, aE, A, af, K, ag int32
	var ah, ai, aj, ak, L, aF, N, aG, o, O, aH, aI, P, aJ, al, aK int32
	var aL, am, an, ao, Q, ap, R, aq, ar, as, aM, aN, f, at, aO, aP int32
	var B, i, g, au, p, aQ, q, aR, aS, aT, aU, aV, aW, aX, aY, r int32
	var C, av, aZ, a0, d, a1, a2, a3, a4 int32
	_ = aO
	h = 0
	S = l1 - l0
	if S < 13 {
		i = h
		goto c
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aw|32 != 120 {
		i = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ax|32 != 110 {
		i = h
		goto c
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ay != 45 {
		i = h
		goto c
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if az != 45 {
		i = h
		goto c
	}
	aA = m.G0
	c = aA - 16400
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[73]))) = c + 16384
	e = l0 + 16
	T = 2
	D = (l1 - e) >> (uint(T) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[74]))) = c
	E = D << (uint(T) % 32)
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 0 {
		goto j
	}
	U = E - 4
	V = U + e
	aB = *(*int32)(unsafe.Add(b, uint32(V)))
	if aB != 45 {
		E = U
		goto i
	}
	s = V
k:
	t = c
	u = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(u) < uint32(s) {
		goto m
	}
	if s == e {
		goto n
	}
	Z = s + 4
o:
	j = t
	v = (Z - e) >> 2
	w = h
	G = 128
	x = 72
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(v) < uint32(D) {
		goto q
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[74])))
	m.StepsLeft = a - 1
	aM = Fn1825(m, as, (j-as)>>2, l2)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	f = aM
d:
	at = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[74])))
	if c == at {
		B = f
		goto f
	}
	m.StepsLeft = a - 1
	aO = Fn1610(m, at)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	B = f
f:
	m.G0 = c + 16400
	if B != 0 {
		i = B
		goto c
	}
	m.StepsLeft = a
	return 0
c:
	g = S >> 2
	au = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	p = 0
	aQ = m.G0
	q = aQ - 16
	m.G0 = q
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = l0
	if au&4 != 0 {
		goto r
	}
	if uint32(g) < 4 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aV|32 != 120 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aW|32 != 110 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if aX != 45 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aY != 45 {
		goto b
	}
	d = p
a:
	m.G0 = q + 16
	if d == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	a2 = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, a1, i)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	m.StepsLeft = a
	return a3
j:
	s = e
	goto k
g:
	B = 2
	goto f
m:
	W = *(*int32)(unsafe.Add(b, uint32(u)))
	if 127 < uint32(W) {
		goto t
	}
	aC = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[73])))
	if uint32(aC) <= uint32(t) {
		goto u
	}
	F = t
v:
	Y = 4
	*(*int32)(unsafe.Add(b, uint32(F))) = W
	t = F + Y
	u = u + Y
	goto l
t:
	f = 12
	goto d
u:
	m.StepsLeft = a - 1
	X = Fn1814(m, c+16396, c+16392, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	if X == 0 {
		goto g
	}
	F = X
	goto v
e:
	m.StepsLeft = a
	return 0
n:
	Z = e
	goto o
q:
	k = 36
	l = 1
	H = w
	y = v
	I = e + v<<2
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 12
	if y == D {
		f = aa
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(z-48) <= 9 {
		n = z - 22
		goto x
	}
	ab = z - 65
	if 26 <= uint32(ab) {
		goto y
	}
	ae = ab
z:
	n = ae
x:
	if 35 < uint32(n) {
		f = aa
		goto d
	}
	J = 13
	aE = base.I32_div_u_s(H^-1, l)
	if uint32(aE) < uint32(n) {
		f = J
		goto d
	}
	A = l*n + H
	if uint32(x+26) <= uint32(k) {
		goto A
	}
	af = k + (0 - x)
B:
	if uint32(k) <= uint32(x) {
		goto C
	}
	K = af
D:
	if uint32(K) <= uint32(n) {
		goto E
	}
	ah = A - w
	ai = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[74])))
	aj = (j - ai) >> 2
	ak = 1
	L = aj + ak
	aF = base.I32_div_u_s(ah, int32(700))
	if w == 0 {
		goto F
	}
	N = int32(uint32(ah) >> (uint(ak) % 32))
G:
	aG = base.I32_div_u_s(N, L)
	o = N + aG
	O = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 456 <= uint32(o) {
		goto I
	}
	aI = base.I32_div_u_s(o*36&65532, (o+38)&65535)
	P = base.I32_div_u_s(A, L)
	if uint32(G^-1) < uint32(P) {
		f = J
		goto d
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[73])))
	if uint32(aJ) <= uint32(j) {
		goto J
	}
	am = j
	an = ai
K:
	ao = P + G
	Q = A - L*P
	ap = 2
	R = an + Q<<(uint(ap)%32)
	aq = (aj - Q) << (uint(ap) % 32)
	if aq != 0 {
		goto L
	}
M:
	ar = 1
	*(*int32)(unsafe.Add(b, uint32(R))) = ao
	j = am + 4
	v = y + ar
	w = Q + ar
	G = ao
	x = O + aI
	goto p
y:
	ac = z - 97
	if 26 <= uint32(ac) {
		goto N
	}
	ad = ac
O:
	ae = ad
	goto z
N:
	ad = 36
	goto O
A:
	af = 26
	goto B
C:
	K = 1
	goto D
E:
	ag = 36 - K
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ag)*base.I64_extend_i32_u(l))>>32)) != 0 {
		f = J
		goto d
	}
	k = k + 36
	l = l * ag
	H = A
	y = y + 1
	I = I + 4
	goto w
F:
	N = aF
	goto G
I:
	aH = base.I32_div_u_s(o, int32(35))
	o = aH
	O = O + 36
	goto H
J:
	m.StepsLeft = a - 1
	al = Fn1814(m, c+16396, c+16392, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	if al == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[74])))
	am = al
	an = aL
	goto K
L:
	base.MemoryCopy(m, R+4, R, aq)
	goto M
b:
	r = l0
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = base.B2i32(uint32(l0+g<<2) <= uint32(r))
	if uint32(l0+g<<2) <= uint32(r) {
		d = C
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = r + 4
	if av == 46 {
		d = C
		goto a
	}
	m.StepsLeft = a - 1
	aZ = Fn1810(m, av)
	b = m.M
	a = m.StepsLeft
	switch aZ - 1 {
	case 0:
		goto Q
	default:
		d = C
		goto a
	case 4:
		goto h
	}
r:
	if 5 <= uint32(g) {
		goto R
	}
	if g == 0 {
		goto b
	}
S:
	aT = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aT == 45 {
		d = p
		goto a
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l0+g<<2-4)))
	if aU == 45 {
		d = p
		goto a
	}
	goto b
R:
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aR == 45 {
		d = p
		goto a
	}
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aS != 45 {
		goto S
	}
	d = p
	goto a
h:
	a0 = *(*int32)(unsafe.Add(b, uint32(q)+12))
	r = a0
	goto P
Q:
	if au&32 != 0 {
		d = C
		goto a
	}
	goto h
s:
	m.StepsLeft = a
	return 11
}
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, be, c, q, r, d, bf, j, S, T, bg, A, bh, bi, bj, U int32
	var bk, bl, bm, bn, V, W, bo, bp, bq, br, B, s, C, X, Y, Z int32
	var bs, aa, ab, ac, ad, ae, D, af, ag, ah, ai, bt, aj, E, ak, al int32
	var am, bu, bv, bw, t, an, bx, by, bz, bA, ao, i, bB, bC, bD, bE int32
	var bF, o, bG, h, ap, aq, ar, u, as, bH, v, F, at, bI, w, G int32
	var au, bJ, x, av, k, aw, ax, H, ay, I, az, aA, y, bK, J, aB int32
	var aC, aD, aE, aF, z, bL, aG, aH, bM, aI, K, e, l, f, aJ, aK int32
	var aL, aM, bN, aN, aO, bO, bP, bQ, bR, n, g, aP, aQ, aR, aS, bS int32
	var aT, aU, bT, bU, bV, bW, bX, p int32
	var aV, aW, bY, bZ, aX, aY, aZ, a0, L, a1, N, a2, a3, O, a4, a5 int64
	var b0, b1, a6, a7, a8, b2, b3, b4, b5, b6, b7, b8, a9, b9, ba, bb int64
	var bc, ca, cb, cc, cd, ce, cf, cg, bd, P, Q, ch, ci int64
	_, _, _, _ = bk, bz, bG, bV
	R = 0
	be = m.G0
	c = be - 704
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = R
	q = -1
	if l3 == R {
		p = q
		goto b
	}
	r = 0
	m.StepsLeft = b - 1
	d = Fn1973(m, l0, l1, r, l4, r, c+700, r, r)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+700))
	if d != 0 {
		goto i
	}
	if j == 0 {
		p = q
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn1902(m, j)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if d == 0 {
		p = q
		goto b
	}
	m.StepsLeft = b - 1
	bz = Fn2379(m, d, 3)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	p = q
b:
	m.G0 = c + 704
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return 0
e:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = P
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = P
	Q = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = 4096
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+48))
	ci = base.I64_div_s(ch+4095, int64(4096))
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = base.I64_extend32_s(ci)
	m.StepsLeft = b - 1
	bV = Fn2379(m, d, 3)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1902(m, j)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	p = 0
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = -1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 132
	i = c + 128
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 148
	m.StepsLeft = b - 1
	bB = Fn6115(m, ao, 8512582, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 6 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bD - 1900
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = -1
	bE = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bE - 1
	bF = m.G0
	o = bF - 16
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	aW = 1000000000
	m.StepsLeft = b - 1
	bG = Fn5983(m, 0, aW, o+8)
	a = m.M
	b = m.StepsLeft
	bY = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bZ = base.I64_div_u_s(bY, aW)
	m.G0 = o + 16
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bZ
	aX = *(*int64)(unsafe.Add(a, uint32(c+72)))
	h = c + 80
	ap = 0
	aq = -1
	if uint64(aX-67908586878892801) < 18310926899920143615 {
		K = aq
		goto g
	}
	aY = aX - 951868800
	aZ = 86400
	a0 = base.I64_div_s(aY, aZ)
	L = aY - a0*aZ
	a1 = 63
	N = L>>(uint(a1)%64) + a0
	a2 = 146097
	a3 = base.I64_div_s(N, a2)
	O = N - a3*a2
	ar = base.I32_wrap_i64(O)
	if O < 0 {
		goto j
	}
	u = ar
k:
	as = 36524
	bH = base.I32_div_u_s(u, as)
	if uint32(u-146096) < uint32(as) {
		goto l
	}
	v = bH
m:
	F = v*-36524 + u
	at = 1461
	bI = base.I32_div_s(F, at)
	if uint32(F-36525) < uint32(at) {
		goto n
	}
	w = bI
o:
	G = w*-1461 + F
	au = 365
	bJ = base.I32_div_s(G, au)
	if uint32(G-1460) < uint32(au) {
		goto p
	}
	x = bJ
q:
	av = 31
	k = x*-365 + G
	if av <= k {
		goto r
	}
	aA = k
	y = ap
s:
	bK = base.B2i32(9 < uint32(y))
	a4 = (O>>(uint(a1)%64)+a3)*400 + base.I64_extend_i32_s(w<<2+v*100+x) + base.I64_extend_i32_u(bK)
	if uint64(a4-2147483548) < 18446744069414584320 {
		K = aq
		goto g
	}
	J = 0
	aB = 306
	if k < aB {
		goto t
	}
	aC = k - aB
u:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aC
	a5 = base.I64_rem_s(N+3, int64(7))
	aD = base.I32_wrap_i64(a5)
	if a5 < 0 {
		goto v
	}
	aE = aD
w:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aA + 1
	aF = base.I32_wrap_i64(L)
	if L < 0 {
		goto x
	}
	z = aF
y:
	bL = base.I32_div_u_s(z, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = base.I32_wrap_i64(a4) + 100
	aG = 60
	aH = base.I32_div_u_s(z, aG)
	bM = base.I32_rem_u_s(aH, aG)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bM
	if 9 < uint32(y) {
		goto z
	}
	aI = 2
A:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aI + y
	*(*int32)(unsafe.Add(a, uint32(h))) = z - aH*60
	K = 0
g:
	if K < 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 10415750
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	e = h
C:
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	l = m.G0
	f = l + -64
	m.G0 = f
	m.StepsLeft = b - 1
	b1 = Fn6030(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = l + -16
	aK = l + -12
	aL = l + -52
	aM = l + -8
	m.StepsLeft = b - 1
	Fn6028(m, aJ, aK, aL, aM)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if aO != bO {
		goto D
	}
	a6 = 0
E:
	if 0 <= aO {
		goto F
	}
	a7 = 0
G:
	a8 = b1 - (a7 + base.I64_extend_i32_s(aN))
	m.StepsLeft = b - 1
	Fn6028(m, aJ, aK, aL, aM)
	a = m.M
	b = m.StepsLeft
	b2 = int64(*(*int32)(unsafe.Add(a, uint32(f)+52)))
	m.StepsLeft = b - 1
	bP = Fn6027(m, a8+b2, l+-48)
	a = m.M
	b = m.StepsLeft
	if 0 <= bP {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 61
	a9 = -1
I:
	m.G0 = f - -64
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bR + base.I32_wrap_i64(b0-a9)
	n = m.G0
	g = n + -64
	m.G0 = g
	m.StepsLeft = b - 1
	b9 = Fn6030(m, i)
	a = m.M
	b = m.StepsLeft
	aP = n + -16
	aQ = n + -12
	aR = n + -52
	aS = n + -8
	m.StepsLeft = b - 1
	Fn6028(m, aP, aQ, aR, aS)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if aU != bT {
		goto J
	}
	ba = 0
K:
	if 0 <= aU {
		goto L
	}
	bb = 0
M:
	bc = b9 - (bb + base.I64_extend_i32_s(aT))
	m.StepsLeft = b - 1
	Fn6028(m, aP, aQ, aR, aS)
	a = m.M
	b = m.StepsLeft
	ca = int64(*(*int32)(unsafe.Add(a, uint32(g)+52)))
	m.StepsLeft = b - 1
	bU = Fn6027(m, bc+ca, n+-48)
	a = m.M
	b = m.StepsLeft
	if 0 <= bU {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 61
	bd = -1
O:
	m.G0 = g - -64
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bd
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 420
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if S != 0 {
		goto P
	}
	T = 8556314
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T
	m.StepsLeft = b - 1
	Fn2396(m, d, 8581083, c - -64)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	A = c + 176
	m.StepsLeft = b - 1
	bh = Fn1974(m, d, A)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(bh-300) < 4294967196 {
		goto R
	}
	U = 16457
S:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = bj | U
	m.StepsLeft = b - 1
	bk = Fn2389(m, d, 8581259, 8)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bm = Fn1974(m, d, A)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if uint32(bm-300) < 4294967196 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if V != 0 {
		goto T
	}
	W = 8556314
U:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = W
	m.StepsLeft = b - 1
	Fn2396(m, d, 8581063, c+48)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bp = Fn1974(m, d, A)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if uint32(bp-300) <= 4294967195 {
		goto V
	}
	B = c + 176 | 4
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = B + 1
	C = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	X = C & 255
	if base.B2i32(X == 32)|base.B2i32(4294967290 < uint32(C-14)) != 0 {
		B = s
		goto W
	}
	Y = 1
	switch X - 43 {
	case 0:
		Z = Y
		goto h
	default:
	case 2:
		goto X
	}
	aa = s - 1
	ab = C
	ac = Y
Y:
	ad = 0
	ae = ab - 48
	if uint32(ae) <= 9 {
		goto Z
	}
	E = ad
aa:
	if ac != 0 {
		goto ab
	}
	ak = E
ac:
	aV = base.I64_extend_i32_s(ak)
ad:
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = aV
	al = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if al != 0 {
		goto ae
	}
	am = 8556314
af:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	m.StepsLeft = b - 1
	Fn2396(m, d, 8581053, c+32)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bv = Fn1974(m, d, c+176)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 213 {
		goto c
	}
	t = 4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 511 < uint32(t) {
		goto ah
	}
	an = c + 176 + t
	bx = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if 4294967285 < uint32(bx-58) {
		ao = an
		goto f
	}
	t = t + 1
	goto ag
P:
	T = S + 16
	goto Q
R:
	U = 32768
	goto S
T:
	W = V + 16
	goto U
V:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if br&64 != 0 {
		aV = 0
		goto ad
	}
	goto d
h:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	aa = s
	ab = bs
	ac = Z
	goto Y
X:
	Z = 0
	goto h
Z:
	D = aa + 1
	af = ae
	ag = ad
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 10
	ai = ag*ah - af
	bt = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	aj = bt - 48
	if uint32(aj) < uint32(ah) {
		D = D + 1
		af = aj
		ag = ai
		goto ai
	}
	E = ai
	goto aa
ab:
	ak = 0 - E
	goto ac
ae:
	am = al + 16
	goto af
ah:
	ao = c + 688
	goto f
j:
	u = ar + 146097
	goto k
l:
	v = 3
	goto m
n:
	w = 24
	goto o
p:
	x = 3
	goto q
r:
	aw = k
	ax = av
	H = ap
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = H + 1
	I = aw - ax
	az = int32(*(*int8)(unsafe.Add(a, uint32(H)+uint32(_consts[75]))))
	if az <= I {
		aw = I
		ax = az
		H = ay
		goto aj
	}
	aA = I
	y = ay
	goto s
t:
	aC = k + base.B2i32(x == J)&(base.B2i32(v == J)|base.B2i32(w != J)) + 59
	goto u
v:
	aE = aD + 7
	goto w
x:
	z = aF + 86400
	goto y
z:
	aI = -10
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[61])) = 61
	e = 0
	goto C
D:
	a6 = base.I64_extend_i32_s(bN - aN)
	goto E
F:
	a7 = a6
	goto G
H:
	b3 = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = b8
	a9 = a8
	goto I
J:
	ba = base.I64_extend_i32_s(bS - aT)
	goto K
L:
	bb = ba
	goto M
N:
	cb = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = cg
	bd = bc
	goto O
}
func Fn2080(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, c, o, B, aa, f, p, C, s, ab, D, E, ac, ad, F int32
	var G, ae, t, H, I, af, ag, ah, J, u, ai, aj, K, ak, al, i int32
	var j, k, l, am, an, L, N, O, v, ao, ap, P, Q, aq, R, w int32
	var ar, as, at, au, S, q, av, aw, ax, ay, az, aA, aB, T, x, y int32
	var aC, aD, aE, z, aF, aG, d, e, aH, aI, aJ, n, aK, aL, h, aM int32
	var U, V, W, X, aN, aO, A, aP, r, aQ, Y int32
	g = 0
	Z = m.G0
	c = Z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-5) <= 4294967291 {
		goto m
	}
	f = l0 + 48
	p = 9
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if 1 < uint32((C-7)&255) {
		goto n
	}
	if o == 1 {
		L = C
		N = g
		O = 0
		goto e
	}
	s = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 6 {
		goto o
	}
	D = 2
	E = c + 28
	m.StepsLeft = b - 1
	ac = Fn2829(m, s, E, D)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		F = E
		goto f
	}
	i = s
	j = D
	k = p
	l = 4
b:
	m.StepsLeft = b - 1
	Fn2807(m, k, j, 0, l, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	switch L - 7 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		x = 0
		y = g
	}
h:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2079(m, x, c+16, O, N, 0, y, aC, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z != 0 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, _consts[19]))
	r = aP
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aQ&64 != 0 {
		goto s
	}
	Y = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	goto g
c:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	L = an
	N = ae
	O = G + 16
	goto e
m:
	B = 1
	m.StepsLeft = b - 1
	Fn2806(m, B, 4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		i = g
		j = g
		k = B
		l = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
n:
	i = f
	j = 1
	k = p
	l = 6
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if uint32(o) < 3 {
		goto c
	}
	t = l0 + 80
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if H != 6 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	J = ah
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
w:
	if o != 4 {
		goto c
	}
	u = l0 + 96
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ai == 4 {
		goto x
	}
	K = 4
	m.StepsLeft = b - 1
	ak = Fn2822(m, u, c+12, K)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto c
	}
	i = u
	j = K
	k = p
	l = 0
	goto b
o:
	F = s
	goto f
u:
	if H == 1 {
		J = 0
		goto v
	}
	I = 3
	m.StepsLeft = b - 1
	af = Fn2829(m, t, c+24, I)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto w
	}
	i = t
	j = I
	k = p
	l = 5
	goto b
x:
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	goto c
y:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aB == 8 {
		goto z
	}
	T = 0
A:
	x = az
	y = T
	goto h
p:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	x = aw
	y = g
	goto h
q:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+19)))
	if ap&16 == 0 {
		goto y
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P == 10 {
		goto B
	}
	R = f
	w = P
C:
	switch w {
	case 0:
		S = 8464064
		goto j
	default:
	case 2:
		goto D
	case 3:
		goto E
	case 8:
		goto F
	}
	m.StepsLeft = b - 1
	au = Fn2802(m, w)
	a = m.M
	b = m.StepsLeft
	q = au
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8458238, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto g
B:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	w = aq
	goto C
j:
	q = S
	goto d
E:
	S = 8477836
	goto j
D:
	q = 8481809
	goto d
F:
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	q = at + 16
	goto d
z:
	T = f
	goto A
r:
	aF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(z+aF)+16)) = uint8(aG)
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aH) <= uint32(e) {
		goto G
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aI&64 != 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	n = Fn4611(m, d, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aL & -513
	A = n
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	r = A
	goto i
G:
	r = d
	goto i
k:
	m.StepsLeft = b - 1
	h = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(U) {
		goto H
	}
	V = U
I:
	W = V + 1
	if W != 0 {
		goto J
	}
K:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&64 != 0 {
		A = h
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aO - 1
	A = h
	goto l
H:
	V = e
	goto I
J:
	X = 16
	base.MemoryCopy(m, h+X, d+X, W)
	goto K
s:
	Y = 6
	goto t
}
func Fn2104(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, Y, i, z, Z, A, aa, B, q, ab, C, D, ac, ad, E, F int32
	var G, H, ae, af, r, p, ag, I, ah, J, d, ai, s, j, g, c int32
	var f, K, t, L, h, aj, ak, al, u, e, N, am, v, O, P, an int32
	var ao, Q, R, ap, aq, w, S, ar, k, as, at, l, au, av, n, aw int32
	var T, ax, ay, o, U, az, aA, aB, V, W, x, aC, X int32
	y = 0
	Y = m.G0
	i = Y - 16
	m.G0 = i
	z = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != z {
		goto i
	}
	q = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 6 {
		goto j
	}
	D = 1
	m.StepsLeft = b - 1
	ac = Fn2829(m, q, i+12, D)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto k
	}
	E = D
	F = q
	G = 9
	H = 4
l:
	m.StepsLeft = b - 1
	Fn2807(m, G, E, 0, H, F)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if p == 0 {
		goto m
	}
	I = 3
	ah = base.I32_div_u_s(p*I, int32(66))
	J = ah + p + 1
	m.StepsLeft = b - 1
	d = Fn4613(m, I, J, 24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J * 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	j = p
	g = r + 16
	c = s
	f = y
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto n
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ar)
	k = c - s
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn4611(m, d, k&-8+24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = av & -513
	x = l
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	aC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aC&64 != 0 {
		goto p
	}
	X = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	goto b
k:
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = af
	goto c
i:
	A = 1
	m.StepsLeft = b - 1
	Fn2806(m, A, A)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		B = 0
		E = B
		F = y
		G = z
		H = B
		goto l
	}
a:
	m.StepsLeft = b
	return
j:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	r = C
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto b
f:
	j = L
	g = t
	c = W
	f = V
	goto d
g:
	az = 61
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(aB)
	V = U
	W = o + 3
	goto f
r:
	o = c
	U = P
	goto g
n:
	K = 1
	t = g + K
	L = j - K
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(L == 0)|base.B2i32(h != 13) != 0 {
		goto s
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aj == 10 {
		ak = 13
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ak)
		al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(al)
		u = 2
		j = j - u
		g = g + u
		c = c + u
		f = 0
		goto d
	}
s:
	e = base.I32_extend8_s(h)
	N = 0
	if base.B2i32(h == 127)|base.B2i32(uint32(h) < 32)|base.B2i32(e == 127)|(base.B2i32(e == 61)|base.B2i32(e < N)) == N {
		goto t
	}
u:
	v = -77
	O = 0
	P = f + 3
	if base.B2i32(base.B2i32(e&240 == 224)&base.B2i32(uint32(f-67) <= uint32(v))|(base.B2i32(O <= e)&base.B2i32(76 <= uint32(P))|base.B2i32(e < -32)&base.B2i32(uint32(f-70) <= uint32(v))) == O)&(base.B2i32(uint32(v) < uint32(f+-64))|base.B2i32(4 < uint32((e+16)&255))) != 0 {
		goto r
	}
	an = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(an)
	ao = 3389
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ao)
	Q = 3
	o = c + Q
	U = Q
	goto g
h:
	R = f + 1
	if 76 <= uint32(R) {
		goto v
	}
	w = c
	S = R
w:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(e)
	V = S
	W = w + 1
	goto f
t:
	if e != 32 {
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if am != 13 {
		goto h
	}
	goto u
v:
	ap = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ap)
	aq = 3389
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aq)
	w = c + 3
	S = 1
	goto w
e:
	m.StepsLeft = b - 1
	n = Fn4609(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	T = k + 1
	if T != 0 {
		goto x
	}
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ax&64 == 0 {
		goto z
	}
A:
	x = n
	goto o
x:
	base.MemoryCopy(m, n+16, s, T)
	goto y
z:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay - 1
	goto A
p:
	X = 6
	goto q
}
func Fn2285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aj, c1, e, ak, c2, c3, G, c4, H, c5, a6, I, c6, al, j, a7 int32
	var a8, a9, ba, am, bb, bc, bd, an, be, bf, c7, u, bg, c8, ao, c9 int32
	var d, da, bh, bi, db, J, dc, bj, dd, c, de, df, bk, ap, bl, dg int32
	var dh, bm, aq, K, ar, bn, bo, bp, bq, L, br, bs, bt, N, bu, bv int32
	var bw, bx, O, by, f, g, v, h, di, P, as, Q, at, bz, au, bA int32
	var bB, av, R, S, T, k, l, n, U, bC, V, bD, aw, bE, bF, bG int32
	var W, X, dj, dk, bH, dl, Y, dm, Z, dn, bI, aa, do, ax, o, bJ int32
	var bK, bL, bM, ay, bN, bO, bP, az, bQ, bR, dp, w, bS, x, dq, dr int32
	var ds, aA, dt, aB, du, aC, dv, aD, p, bT, bU, bV, bW, aE, bX, bY int32
	var bZ, aF, b0, b1, dw, y, aG, b2, b3, aH, dx, dy, b4, ab, dz, dA int32
	var aI, dB, b5, b6, dC, b7, z, dD, dE, dF, ac, dG, ad, dH, b8, ae int32
	var dI, aJ, q, b9, ca, cb, cc, aK, cd, ce, cf, aL, cg, ch, dJ, A int32
	var ci, dK, aM, dL, aN, dM, aO, dN, aP, r, cj, ck, cl, cm, aQ, cn int32
	var co, cp, aR, cq, cr, dO, B, af, cs, dP, dQ, dR, ct, dS, i, C int32
	var dT, aS, dU, aT, dV, aU, dW, aV, s, cu, cv, cw, cx, aW, cy, cz int32
	var cA, aX, cB, cC, dX, D, E, dY, cD, dZ, d0, cE, d1, t, cF, cG int32
	var aY, ag, aZ, a0, cH, cI, a1, cJ, cK, cL, cM, cN, cO, d2, cP, d3 int32
	var d4, cQ, cR, a2, ah, a3, a4, cS, cT, a5, cU, cV, cW, cX, cY, cZ int32
	var d5, c0, F, d6, d7, d8, d9, ai int32
	_ = dk
	aj = 0
	c1 = m.G0
	e = c1 - 32
	m.G0 = e
	ak = *(*int32)(unsafe.Add(b, _consts[62]))
	if ak == aj {
		ai = aj
		goto r
	}
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if c2 == 0 {
		ai = aj
		goto r
	}
	if l0&3 == 0 {
		j = l0
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if c3 == 0 {
		goto C
	}
	G = l0 + 1
	if G&3 == 0 {
		j = G
		goto c
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if c4 == 0 {
		u = G
		goto d
	}
	H = l0 + 2
	if H&3 == 0 {
		j = H
		goto c
	}
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if c5 == 0 {
		u = H
		goto d
	}
	a6 = 3
	I = l0 + a6
	if I&a6 == 0 {
		j = I
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if c6 == 0 {
		u = I
		goto d
	}
	al = l0 + 4
	if al&3 != 0 {
		u = al
		goto d
	}
	j = al
c:
	a7 = j - 5
	a8 = j - 4
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 4
	ba = a7 + a9
	am = a8 + a9
	bb = *(*int32)(unsafe.Add(b, uint32(am)))
	bc = -2139062144
	if (16843008-bb|bb)&bc == bc {
		a7 = ba
		a8 = am
		goto D
	}
	bd = ba
	an = am
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = 1
	bf = bd + be
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if c7 != 0 {
		bd = bf
		an = an + be
		goto E
	}
	u = bf
d:
	bg = u - l0
F:
	if 4096 <= uint32(bg) {
		goto G
	}
	m.StepsLeft = a - 1
	ao = Fn4619(m, ak)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	d = ao
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto u
	}
	da = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if da == 0 {
		goto u
	}
	bh = 58
	m.StepsLeft = a - 1
	bi = Fn6136(m, d, bh)
	b = m.M
	a = m.StepsLeft
	db = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if db == bh {
		goto I
	}
	J = 0
J:
	if J != 0 {
		goto K
	}
	bj = 0
L:
	dd = m.G0
	c = dd - 16432
	m.G0 = c
	de = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if de != 46 {
		goto v
	}
	df = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if df != 0 {
		goto v
	}
	bk = c + 4112
	ap = *(*int32)(unsafe.Add(b, _consts[77]))
	if bk == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	dg = Fn6144(m, ap)
	b = m.M
	a = m.StepsLeft
	if 4096 < uint32(dg+1) {
		goto N
	}
	m.StepsLeft = a - 1
	dh = Fn6138(m, bk, ap)
	b = m.M
	a = m.StepsLeft
	bm = dh
O:
	aq = bm
w:
	if aq != 0 {
		goto P
	}
v:
	K = c + 4112
	ar = 4095
	if (K^d)&3 != 0 {
		goto Q
	}
	bn = 0
	if base.B2i32(d&3 == bn)|0 == bn {
		goto R
	}
	f = d
	g = ar
	v = 1
	h = K
e:
	if v == 0 {
		W = f
		X = h
		goto s
	}
	di = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(di == 0)|base.B2i32(uint32(g) < 4) != 0 {
		R = f
		S = g
		T = h
		goto x
	}
	P = f
	as = g
	Q = h
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(P)))
	bz = -2139062144
	if (16843008-at|at)&bz != bz {
		k = P
		l = as
		n = Q
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(Q))) = at
	au = 4
	bA = Q + au
	bB = P + au
	av = as - au
	if 3 < uint32(av) {
		P = bB
		as = av
		Q = bA
		goto S
	}
	R = bB
	S = av
	T = bA
x:
	if S == 0 {
		W = R
		X = T
		goto s
	}
	k = R
	l = S
	n = T
b:
	U = k
	bC = l
	V = n
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(bD)
	if bD == 0 {
		W = U
		X = V
		goto s
	}
	aw = 1
	bE = V + aw
	bF = U + aw
	bG = bC - aw
	if bG != 0 {
		U = bF
		bC = bG
		V = bE
		goto T
	}
	W = bF
	X = bE
s:
	dj = 0
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(dj)
	m.StepsLeft = a - 1
	dk = Fn6144(m, W)
	b = m.M
	a = m.StepsLeft
P:
	bH = -1
	if l0&3 == 0 {
		o = l0
		goto f
	}
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if dl == 0 {
		goto U
	}
	Y = l0 + 1
	if Y&3 == 0 {
		o = Y
		goto f
	}
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if dm == 0 {
		w = Y
		goto g
	}
	Z = l0 + 2
	if Z&3 == 0 {
		o = Z
		goto f
	}
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if dn == 0 {
		w = Z
		goto g
	}
	bI = 3
	aa = l0 + bI
	if aa&bI == 0 {
		o = aa
		goto f
	}
	do = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if do == 0 {
		w = aa
		goto g
	}
	ax = l0 + 4
	if ax&3 != 0 {
		w = ax
		goto g
	}
	o = ax
f:
	bJ = o - 5
	bK = o - 4
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = 4
	bM = bJ + bL
	ay = bK + bL
	bN = *(*int32)(unsafe.Add(b, uint32(ay)))
	bO = -2139062144
	if (16843008-bN|bN)&bO == bO {
		bJ = bM
		bK = ay
		goto V
	}
	bP = bM
	az = ay
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = 1
	bR = bP + bQ
	dp = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if dp != 0 {
		bP = bR
		az = az + bQ
		goto W
	}
	w = bR
g:
	bS = w - l0
X:
	if 4095 < uint32(bS) {
		F = bH
		goto h
	}
	x = c + 12320
	m.StepsLeft = a - 1
	dq = Fn2284(m, l0, x)
	b = m.M
	a = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		F = bH
		goto h
	}
	if x&3 == 0 {
		p = x
		goto i
	}
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[78]))))
	if ds == 0 {
		goto Y
	}
	aA = c + 12321
	if aA&3 == 0 {
		p = aA
		goto i
	}
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[79]))))
	if dt == 0 {
		y = aA
		goto j
	}
	aB = c + 12322
	if aB&3 == 0 {
		p = aB
		goto i
	}
	du = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[80]))))
	if du == 0 {
		y = aB
		goto j
	}
	aC = c + 12323
	if aC&3 == 0 {
		p = aC
		goto i
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[81]))))
	if dv == 0 {
		y = aC
		goto j
	}
	aD = c + 12324
	if aD&3 != 0 {
		y = aD
		goto j
	}
	p = aD
i:
	bT = p - 5
	bU = p - 4
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = 4
	bW = bT + bV
	aE = bU + bV
	bX = *(*int32)(unsafe.Add(b, uint32(aE)))
	bY = -2139062144
	if (16843008-bX|bX)&bY == bY {
		bT = bW
		bU = aE
		goto Z
	}
	bZ = bW
	aF = aE
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = 1
	b1 = bZ + b0
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if dw != 0 {
		bZ = b1
		aF = aF + b0
		goto aa
	}
	y = b1
j:
	aG = y - x
ab:
	b2 = aG + 1
	if b2 != 0 {
		goto ac
	}
ad:
	b3 = aG
	aH = 0
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	dx = Fn185(m, c, c+12320)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto af
	}
	b7 = b3
ag:
	z = c + 8208
	m.StepsLeft = a - 1
	dD = Fn2284(m, c+4112, z)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		goto k
	}
	if d&3 == 0 {
		q = d
		goto l
	}
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if dF == 0 {
		goto ah
	}
	ac = d + 1
	if ac&3 == 0 {
		q = ac
		goto l
	}
	dG = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if dG == 0 {
		A = ac
		goto m
	}
	ad = d + 2
	if ad&3 == 0 {
		q = ad
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if dH == 0 {
		A = ad
		goto m
	}
	b8 = 3
	ae = d + b8
	if ae&b8 == 0 {
		q = ae
		goto l
	}
	dI = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if dI == 0 {
		A = ae
		goto m
	}
	aJ = d + 4
	if aJ&3 != 0 {
		A = aJ
		goto m
	}
	q = aJ
l:
	b9 = q - 5
	ca = q - 4
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cb = 4
	cc = b9 + cb
	aK = ca + cb
	cd = *(*int32)(unsafe.Add(b, uint32(aK)))
	ce = -2139062144
	if (16843008-cd|cd)&ce == ce {
		b9 = cc
		ca = aK
		goto ai
	}
	cf = cc
	aL = aK
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cg = 1
	ch = cf + cg
	dJ = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if dJ != 0 {
		cf = ch
		aL = aL + cg
		goto aj
	}
	A = ch
m:
	ci = A - d
ak:
	if z&3 == 0 {
		r = z
		goto n
	}
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[82]))))
	if dK == 0 {
		goto al
	}
	aM = c + 8209
	if aM&3 == 0 {
		r = aM
		goto n
	}
	dL = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[83]))))
	if dL == 0 {
		B = aM
		goto o
	}
	aN = c + 8210
	if aN&3 == 0 {
		r = aN
		goto n
	}
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[84]))))
	if dM == 0 {
		B = aN
		goto o
	}
	aO = c + 8211
	if aO&3 == 0 {
		r = aO
		goto n
	}
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[85]))))
	if dN == 0 {
		B = aO
		goto o
	}
	aP = c + 8212
	if aP&3 != 0 {
		B = aP
		goto o
	}
	r = aP
n:
	cj = r - 5
	ck = r - 4
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = 4
	cm = cj + cl
	aQ = ck + cl
	cn = *(*int32)(unsafe.Add(b, uint32(aQ)))
	co = -2139062144
	if (16843008-cn|cn)&co == co {
		cj = cm
		ck = aQ
		goto am
	}
	cp = cm
	aR = aQ
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = 1
	cr = cp + cq
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if dO != 0 {
		cp = cr
		aR = aR + cq
		goto an
	}
	B = cr
o:
	af = B - z
ao:
	cs = z + af
	dP = int32(*(*uint8)(unsafe.Add(b, uint32(d+ci-1))))
	if dP == 47 {
		goto ap
	}
aq:
	dR = 47
	*(*uint8)(unsafe.Add(b, uint32(cs))) = uint8(dR)
	ct = af + 1
	dS = 0
	*(*uint8)(unsafe.Add(b, uint32(ct+(c+8208)))) = uint8(dS)
	i = ct
ar:
	C = c + 12320
	if C&3 == 0 {
		s = C
		goto p
	}
	dT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[78]))))
	if dT == 0 {
		goto as
	}
	aS = c + 12321
	if aS&3 == 0 {
		s = aS
		goto p
	}
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[79]))))
	if dU == 0 {
		D = aS
		goto q
	}
	aT = c + 12322
	if aT&3 == 0 {
		s = aT
		goto p
	}
	dV = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[80]))))
	if dV == 0 {
		D = aT
		goto q
	}
	aU = c + 12323
	if aU&3 == 0 {
		s = aU
		goto p
	}
	dW = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[81]))))
	if dW == 0 {
		D = aU
		goto q
	}
	aV = c + 12324
	if aV&3 != 0 {
		D = aV
		goto q
	}
	s = aV
p:
	cu = s - 5
	cv = s - 4
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = 4
	cx = cu + cw
	aW = cv + cw
	cy = *(*int32)(unsafe.Add(b, uint32(aW)))
	cz = -2139062144
	if (16843008-cy|cy)&cz == cz {
		cu = cx
		cv = aW
		goto at
	}
	cA = cx
	aX = aW
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = 1
	cC = cA + cB
	dX = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if dX != 0 {
		cA = cC
		aX = aX + cB
		goto au
	}
	D = cC
q:
	E = D - C
av:
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(c+b7-1))))
	if dY != 47 {
		t = E
		goto y
	}
	cD = E + C
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(cD-1))))
	if dZ == 47 {
		t = E
		goto y
	}
	d0 = 47
	*(*uint8)(unsafe.Add(b, uint32(cD))) = uint8(d0)
	cE = E + 1
	d1 = 0
	*(*uint8)(unsafe.Add(b, uint32(C+cE))) = uint8(d1)
	t = cE
y:
	cF = c + 12320
	if i == 0 {
		goto aw
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[82]))))
	if cG == 0 {
		goto ax
	}
	aY = c + 8209
	ag = cF
	aZ = i - 1
	a0 = cG
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cH = 0
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if base.B2i32(aZ == cH)|(base.B2i32(a0 != cI)|base.B2i32(cI == cH)) != 0 {
		cL = ag
		cM = a0
		goto az
	}
	a1 = 1
	cJ = ag + a1
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if cK != 0 {
		aY = aY + a1
		ag = cJ
		aZ = aZ - a1
		a0 = cK
		goto ay
	}
	cL = cJ
	cM = 0
az:
	cN = cL
	cO = cM
aA:
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(cN))))
	cP = cO - d2
aB:
	if cP == 0 {
		goto aC
	}
	if i != t+1 {
		goto k
	}
	d4 = int32(*(*uint8)(unsafe.Add(b, uint32(c+i)+uint32(_consts[86]))))
	if d4 != 47 {
		goto k
	}
	cQ = c + 12320
	if t == 0 {
		goto aD
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[82]))))
	if cR == 0 {
		goto aE
	}
	a2 = c + 8209
	ah = cQ
	a3 = t - 1
	a4 = cR
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cS = 0
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if base.B2i32(a3 == cS)|(base.B2i32(a4 != cT)|base.B2i32(cT == cS)) != 0 {
		cW = ah
		cX = a4
		goto aG
	}
	a5 = 1
	cU = ah + a5
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if cV != 0 {
		a2 = a2 + a5
		ah = cU
		a3 = a3 - a5
		a4 = cV
		goto aF
	}
	cW = cU
	cX = 0
aG:
	cY = cW
	cZ = cX
aH:
	d5 = int32(*(*uint8)(unsafe.Add(b, uint32(cY))))
	c0 = cZ - d5
aI:
	if c0 == 0 {
		goto t
	}
k:
	F = -1
h:
	m.G0 = c + 16432
	if F != 0 {
		d = bj
		goto H
	}
	m.StepsLeft = a - 1
	Fn4610(m, ao)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ai = 0
r:
	m.G0 = e + 32
	m.StepsLeft = a
	return ai
z:
	ai = -1
	goto r
C:
	bg = 0
	goto F
G:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(e))) = 4096
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8434671, e)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 == 0 {
		*(*int32)(unsafe.Add(b, _consts[61])) = 28
		goto z
	}
a:
	m.StepsLeft = a
	return 0
u:
	if l1 != 0 {
		goto aJ
	}
A:
	m.StepsLeft = a - 1
	Fn4610(m, ao)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[61])) = 63
	goto z
I:
	J = bi
	goto J
K:
	dc = 0
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(dc)
	bj = J + 1
	goto L
M:
	m.StepsLeft = a - 1
	bl = Fn6140(m, ap)
	b = m.M
	a = m.StepsLeft
	if bl != 0 {
		bm = bl
		goto O
	}
	*(*int32)(unsafe.Add(b, _consts[61])) = 48
	aq = 0
	goto w
N:
	*(*int32)(unsafe.Add(b, _consts[61])) = 68
	aq = 0
	goto w
Q:
	R = d
	S = ar
	T = K
	goto x
R:
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[87]))) = uint8(bo)
	if bo == 0 {
		goto aK
	}
	bp = 4094
	bq = c + 4113
	L = d + 1
	if base.B2i32(L&3 == 0)|0 != 0 {
		f = L
		g = bp
		v = 1
		h = bq
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[88]))) = uint8(br)
	if br == 0 {
		k = L
		l = bp
		n = bq
		goto b
	}
	bs = 4093
	bt = c + 4114
	N = d + 2
	if base.B2i32(N&3 == 0)|0 != 0 {
		f = N
		g = bs
		v = 1
		h = bt
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[89]))) = uint8(bu)
	if bu == 0 {
		k = N
		l = bs
		n = bt
		goto b
	}
	bv = 4092
	bw = 3
	bx = c + 4115
	O = d + bw
	if base.B2i32(O&bw == 0)|0 != 0 {
		f = O
		g = bv
		v = 1
		h = bx
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[90]))) = uint8(by)
	if by == 0 {
		k = O
		l = bv
		n = bx
		goto b
	}
	f = d + 4
	g = 4091
	v = 1
	h = c + 4116
	goto e
aK:
	k = d
	l = ar
	n = K
	goto b
U:
	bS = 0
	goto X
Y:
	aG = 0
	goto ab
ac:
	base.MemoryCopy(m, c, x, b2)
	goto ad
t:
	F = 0
	goto h
af:
	if aH != 0 {
		goto B
	}
	b4 = c + 8208
	m.StepsLeft = a - 1
	ab = Fn6002(m, c, b4, 4095)
	b = m.M
	a = m.StepsLeft
	if ab == -1 {
		goto B
	}
	if ab != 0 {
		goto aL
	}
aM:
	dz = 0
	*(*uint8)(unsafe.Add(b, uint32(c+ab))) = uint8(dz)
B:
	m.StepsLeft = a - 1
	dA = Fn6144(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aI = Fn6132(m, c, 47, dA+1)
	b = m.M
	a = m.StepsLeft
	if aI == 0 {
		goto k
	}
	dB = 0
	*(*uint8)(unsafe.Add(b, uint32(aI))) = uint8(dB)
	b5 = 1
	b6 = aI - c + b5
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dC != 0 {
		b3 = b6
		aH = aH - b5
		goto ae
	}
	b7 = b6
	goto ag
aL:
	base.MemoryCopy(m, c, b4, ab)
	goto aM
ah:
	ci = 0
	goto ak
al:
	af = 0
	goto ao
ap:
	dQ = int32(*(*uint8)(unsafe.Add(b, uint32(cs-1))))
	if dQ == 47 {
		i = af
		goto ar
	}
	goto aq
as:
	E = 0
	goto av
aw:
	cP = 0
	goto aB
ax:
	cN = cF
	cO = 0
	goto aA
aC:
	if uint32(t) <= uint32(i) {
		goto t
	}
	d3 = int32(*(*uint8)(unsafe.Add(b, uint32(c+i)+uint32(_consts[91]))))
	if d3 != 47 {
		F = -1
		goto h
	}
	goto t
aD:
	c0 = 0
	goto aI
aE:
	cY = cQ
	cZ = 0
	goto aH
aJ:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = l0
	d7 = *(*int32)(unsafe.Add(b, _consts[62]))
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = d7
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8560189, e+16)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn2310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, g, d, r, s, t, ak, f, i, u, v, w, x, j, al, y int32
	var e, am, an, ao, ap, z, A, B, C, D, E, F, aq, ar, G, H int32
	var as, I, J, K, L, h, k, N, O, P, Q, R, S, at, au, l int32
	var av, n, aw, ax, T, U, V, W, ay, az, X, aA, aB, Y, Z, aa int32
	var ab, aC, ac, ad, ae, af, ag, o, aD, aE, aF, ah, aG, aH, c int32
	var p, aI, q, ai int64
	aj = m.G0
	g = aj - 48
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = ak
g:
	i = -2
	switch l1 - 1 {
	case 0:
		goto h
	default:
		c = i
	case 2:
		goto i
	case 5:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 13:
		goto n
	}
a:
	m.G0 = g + 48
	m.StepsLeft = b
	return c
f:
	s = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if s < 0 {
		goto o
	}
	t = s
p:
	f = t
	goto g
o:
	*(*int32)(unsafe.Add(a, _consts[61])) = 8
	t = -1
	goto p
c:
	c = 0
	goto a
m:
	ag = -1
	if f == ag {
		c = ag
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = o
	m.StepsLeft = b - 1
	aD = Fn5969(m, f, 3, g+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2851(m, l3, 8398436, 9, o)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2851(m, l3, 8507734, 7, base.B2i32(aD&4 == 0))
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	ah = 3
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	m.StepsLeft = b - 1
	Fn2851(m, l3, 8475152, ah, int32(uint32(aG&8)>>(uint(ah)%32)))
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	c = o
	goto a
l:
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		c = i
		goto a
	}
n:
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
		c = -1
		goto a
	}
v:
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if n == 0 {
		c = -1
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(n-8)))
	if aw != ax {
		goto w
	}
	m.StepsLeft = b - 1
	Fn6156(m, n-24)
	a = m.M
	b = m.StepsLeft
x:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	c = T
	goto a
y:
	p = *(*int64)(unsafe.Add(a, uint32(d)+80))
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p < base.I64_extend_i32_u(K) {
		goto z
	}
	h = K
	q = p
A:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.I64_extend_i32_u(k) <= q-base.I64_extend_i32_u(h) {
		goto B
	}
	N = 0
C:
	if N == 0 {
		goto D
	}
	P = k
E:
	Q = -1
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(R) {
		c = Q
		goto a
	}
	S = R << 2
	at = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[92])))
	au = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[93])))
	m.StepsLeft = b - 1
	l = Fn5954(m, P, at, au, f, base.I64_extend_i32_u(h))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = l
	if l == -1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	goto c
d:
	c = -1
	goto a
k:
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto v
	default:
		c = i
		goto a
	}
j:
	z = -1
	if f == z {
		c = z
		goto a
	}
	if l3 == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	goto c
i:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto d
	}
	if l3 == 0 {
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
		c = -1
		goto a
	}
h:
	u = -1
	if f == u {
		c = u
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	m.StepsLeft = b - 1
	w = Fn5969(m, f, 3, g+16)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto L
	}
	x = 4
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = w&-5 | x
	j = -1
	m.StepsLeft = b - 1
	al = Fn5969(m, f, 4, g)
	a = m.M
	b = m.StepsLeft
	if al == j {
		goto N
	}
	y = int32(uint32(w^j)>>2) & 1
O:
	c = y
	goto a
L:
	x = v
	goto M
N:
	y = j
	goto O
K:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = -1
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ap | 64
	c = 0
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = -1
	an = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if an == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 10
P:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao | 64
	c = 0
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = am | 64
	c = 0
	goto a
H:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0|D&16 != 0 {
		goto Q
	}
	E = C
R:
	if E == 0 {
		goto S
	}
	J = C
T:
	if J == 0 {
		goto y
	}
	goto d
G:
	A = -1
	if f == A {
		goto U
	}
	B = 0
V:
	c = B
	goto a
U:
	B = A
	goto V
Q:
	E = D & 4
	goto R
S:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto W
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = ar
X:
	m.StepsLeft = b - 1
	H = Fn5973(m, G, d+32)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H != 0 {
		goto Y
	}
	I = 4
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as&-5 | I
	J = H
	goto T
W:
	m.StepsLeft = b - 1
	aq = Fn6098(m, F)
	a = m.M
	b = m.StepsLeft
	G = aq
	goto X
Y:
	I = 0
	goto Z
z:
	L = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	aI = *(*int64)(unsafe.Add(a, uint32(d)+80))
	h = L
	q = aI
	goto A
B:
	N = k
	goto C
D:
	O = base.I32_wrap_i64(q) - h
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = O
	P = O
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = 0
	c = Q
	goto a
w:
	*(*int32)(unsafe.Add(a, _consts[61])) = 28
	goto x
u:
	m.StepsLeft = b - 1
	aA = Fn2311(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		goto aa
	}
	Y = 0
ab:
	c = Y
	goto a
t:
	W = 0
	m.StepsLeft = b - 1
	ay = Fn2311(m, l0, W)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		goto ac
	}
	X = W
ad:
	c = X
	goto a
s:
	U = -1
	if f == U {
		goto ae
	}
	V = 0
af:
	c = V
	goto a
ae:
	V = U
	goto af
b:
	m.StepsLeft = b
	return 0
ac:
	X = -1
	goto ad
aa:
	Y = -1
	goto ab
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab < 0 {
		c = -1
		goto a
	}
	ai = base.I64_extend_i32_u(ab)
	if uint64(ai) < 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	aC = m.Wasi_snapshot_preview1.Fd_filestat_set_size(m, f, ai)
	a = m.M
	b = m.StepsLeft
	ac = aC & 65535
	if ac != 0 {
		ad = ac
		goto e
	}
	ae = 0
ah:
	if ae != 0 {
		goto ai
	}
	af = 0
aj:
	c = af
	goto a
q:
	Z = -1
	if f == Z {
		goto ak
	}
	aa = 0
al:
	c = aa
	goto a
ak:
	aa = Z
	goto al
e:
	*(*int32)(unsafe.Add(a, _consts[61])) = ad
	ae = -1
	goto ah
ag:
	ad = 28
	goto e
ai:
	af = -1
	goto aj
}
func Fn2329(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, bT, f, av, a1, bU, aw, bV, a2, bW, bX, bY, g, bZ, N, b0 int32
	var O, b1, P, b2, Q, b3, ax, u, a3, a4, a5, a6, ay, a7, a8, a9 int32
	var az, ba, bb, b4, A, bc, aA, b5, b6, bd, b7, b8, be, bf, bg, bh int32
	var R, S, T, U, b9, B, C, ca, cb, cc, cd, bi, bj, ce, V, d int32
	var cf, cg, ch, h, ci, D, cj, E, ck, bk, cl, cm, F, G, W, X int32
	var bl, H, bm, cn, co, j, cp, bn, i, aB, aC, Y, e, bo, cq, aD int32
	var bp, bq, cr, aE, n, k, Z, cs, aa, aF, ab, ct, ac, aG, ad, cu int32
	var br, ae, aH, af, cv, bs, o, p, I, bt, cw, ag, aI, cx, bu, bv int32
	var bw, bx, aJ, by, aK, v, w, ah, bz, cy, bA, bB, ai, aL, aM, aN int32
	var aO, aP, c, aQ, aj, q, aR, aS, ak, J, aT, K, cz, bC, x, l int32
	var al, cA, bD, am, aU, an, cB, bE, ao, aV, ap, cC, aW, aq, aX, ar int32
	var cD, bF, bG, r, s, L, bH, cE, as, aY, cF, bI, bJ, bK, bL, aZ int32
	var bM, a0, y, z, at, bN, cG, bO, bP, au, bQ, bR, cH, cI, cJ, bS int32
	_ = cI
	t = 0
	bT = m.G0
	f = bT - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = t
	av = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(av-4) <= 4294967292 {
		goto u
	}
	aw = l0 + 48
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bV == 6 {
		goto v
	}
	m.StepsLeft = a - 1
	bW = Fn2829(m, aw, f+12, 1)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto w
	}
	bY = *(*int32)(unsafe.Add(b, uint32(f)+12))
	g = bY
x:
	if g == 0 {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(g)+12))
	N = g + 16
	if N&3 == 0 {
		u = N
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if b0 == 0 {
		goto y
	}
	O = g + 17
	if O&3 == 0 {
		u = O
		goto d
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if b1 == 0 {
		A = O
		goto e
	}
	P = g + 18
	if P&3 == 0 {
		u = P
		goto d
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if b2 == 0 {
		A = P
		goto e
	}
	Q = g + 19
	if Q&3 == 0 {
		u = Q
		goto d
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if b3 == 0 {
		A = Q
		goto e
	}
	ax = g + 20
	if ax&3 != 0 {
		A = ax
		goto e
	}
	u = ax
d:
	a3 = u - 5
	a4 = u - 4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = 4
	a6 = a3 + a5
	ay = a4 + a5
	a7 = *(*int32)(unsafe.Add(b, uint32(ay)))
	a8 = -2139062144
	if (16843008-a7|a7)&a8 == a8 {
		a3 = a6
		a4 = ay
		goto z
	}
	a9 = a6
	az = ay
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = 1
	bb = a9 + ba
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if b4 != 0 {
		a9 = bb
		az = az + ba
		goto A
	}
	A = bb
e:
	bc = A - N
B:
	if bZ == bc {
		goto o
	}
w:
	R = aw
	S = 9
	T = 1
	U = 16
k:
	m.StepsLeft = a - 1
	Fn2807(m, S, T, 0, U, R)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
l:
	m.G0 = f + 16
	m.StepsLeft = a
	return
f:
	C = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if C&-24 != 0 {
		goto C
	}
	if B != 0 {
		goto D
	}
	if 15 < uint32(C) {
		V = 0
		goto m
	}
	bi = *(*int32)(unsafe.Add(b, _consts[1]))
	if bi != 0 {
		V = bi
		goto m
	}
	m.StepsLeft = a - 1
	bj = Fn2418(m)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[1])) = bj
	V = bj
m:
	m.StepsLeft = a - 1
	d = Fn2415(m, g+16, 8515694, C&1|8, 0, V)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if d == 0 {
		goto E
	}
	m.StepsLeft = a - 1
	cg = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = cg
	m.StepsLeft = a - 1
	h = Fn2400(m, d, -1)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	D = h + 16
	cj = *(*int32)(unsafe.Add(b, uint32(h)+12))
	E = D + cj
	if h == 0 {
		goto F
	}
	cm = *(*int32)(unsafe.Add(b, uint32(h)+12))
	F = cm
	G = h + 16
G:
	W = *(*int32)(unsafe.Add(b, uint32(d)+76))
	if W&4 != 0 {
		goto H
	}
	if W&8 != 0 {
		goto I
	}
	m.StepsLeft = a - 1
	co = Fn6130(m, G, 10, F)
	b = m.M
	a = m.StepsLeft
	j = co
h:
	if j == 0 {
		goto J
	}
	cp = *(*int32)(unsafe.Add(b, uint32(d)+76))
	bn = cp & 8
	if bn != 0 {
		goto K
	}
	i = 10
L:
	aB = 0
	if C&2 == aB {
		goto M
	}
	aC = D
	Y = aB
	e = j
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = 0
	if bn != 0 {
		aD = bo
		goto p
	}
	if D == e {
		aD = 0
		goto p
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(e-1))))
	aD = base.B2i32(cq == 13)
p:
	bp = aD + aC
	if bp == e {
		goto O
	}
	bq = bo
P:
	if bq == 0 {
		goto Q
	}
	aE = Y
R:
	n = e + 1
	k = E - n
	Z = 0
	if base.B2i32(n&3 == Z)|base.B2i32(k == Z) == Z {
		goto S
	}
	o = n
	p = k
	I = base.B2i32(k != Z)
i:
	if I == 0 {
		goto q
	}
	bt = i & 255
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(bt == cw)|base.B2i32(uint32(p) < 4) == 0 {
		goto T
	}
	by = o
	aK = p
U:
	if aK == 0 {
		goto q
	}
	v = by
	w = aK
b:
	ah = v
	bz = w
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if i&255 == cy {
		goto W
	}
	bA = 1
	bB = bz - bA
	if bB != 0 {
		ah = ah + bA
		bz = bB
		goto V
	}
q:
	ai = 0
X:
	if ai != 0 {
		aC = n
		Y = aE
		e = ai
		goto N
	}
	aL = n
	aM = aE
	aN = ai
	aO = i
	aP = 2
r:
	aQ = aL
	q = aP
	aS = D
	J = aM
	K = aN
	c = aQ
	aj = q
	aR = aS
	ak = J
	aT = K
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch aj {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	if base.B2i32(c != E) == 0 {
		goto aa
	}
	bQ = E
ab:
	aQ = bQ
	q = 1
	aS = c
	c = aQ
	aj = q
	aR = aS
	goto n
u:
	a1 = 1
	m.StepsLeft = a - 1
	Fn2806(m, a1, 3)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU == 0 {
		R = t
		S = a1
		T = t
		U = 0
		goto k
	}
a:
	m.StepsLeft = a
	return
o:
	if av == 1 {
		B = t
		goto f
	}
	aA = l0 - -64
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if b5 == 4 {
		goto ac
	}
	bd = 2
	m.StepsLeft = a - 1
	b7 = Fn2822(m, aA, f+8, bd)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto s
	}
	R = aA
	S = 9
	T = bd
	U = 0
	goto k
v:
	a2 = *(*int32)(unsafe.Add(b, uint32(aw)))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = a2
	g = a2
	goto x
y:
	bc = 0
	goto B
s:
	be = 3
	if av != be {
		B = t
		goto f
	}
	bf = l0 + 80
	bg = 9
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if bh == bg {
		goto ad
	}
	if bh == 1 {
		B = t
		goto f
	}
	R = bf
	S = bg
	T = be
	U = 15
	goto k
ac:
	b6 = *(*int32)(unsafe.Add(b, uint32(aA)))
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = b6
	goto s
ad:
	B = bf
	goto f
C:
	m.StepsLeft = a - 1
	Fn2810(m, 2, 8479110, 0)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto l
D:
	cb = *(*int32)(unsafe.Add(b, _consts[2]))
	m.StepsLeft = a - 1
	cc = Fn4136(m, B, 8398149, cb)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	V = cc
	goto m
E:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto l
g:
	m.StepsLeft = a - 1
	cI = Fn2379(m, d, 3)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto l
J:
	aL = E
	aM = 0
	aN = j
	aO = 10
	aP = 1
	goto r
F:
	ck = *(*int32)(unsafe.Add(b, uint32(d)+112))
	bk = *(*int32)(unsafe.Add(b, uint32(d)+108))
	cl = *(*int32)(unsafe.Add(b, uint32(d)+100))
	F = ck - bk
	G = cl + bk
	goto G
H:
	m.StepsLeft = a - 1
	X = Fn6130(m, G, 13, F)
	b = m.M
	a = m.StepsLeft
	bl = 0
	m.StepsLeft = a - 1
	H = Fn6130(m, G, 10, F)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(X == bl)|base.B2i32(H == X+1) == bl {
		goto ae
	}
	if H == 0 {
		j = 0
		goto h
	}
af:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = W & -5
	j = H
	goto h
ae:
	if uint32(H) < uint32(X) {
		goto ag
	}
	bm = 0
ah:
	if bm != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = W&-13 | 8
	j = X
	goto h
ag:
	bm = H
	goto ah
I:
	m.StepsLeft = a - 1
	cn = Fn6130(m, G, 13, F)
	b = m.M
	a = m.StepsLeft
	j = cn
	goto h
K:
	i = 13
	goto L
M:
	aL = D
	aM = aB
	aN = j
	aO = i
	aP = 0
	goto r
O:
	bq = C & 4
	goto P
Q:
	m.StepsLeft = a - 1
	Fn2859(m, l1, Y, aC, e-bp)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aE = Y + 1
	goto R
S:
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if cs == i&255 {
		goto ai
	}
	aa = k - 1
	aF = 0
	ab = e + 2
	if base.B2i32(ab&3 == aF)|base.B2i32(aa == aF) != 0 {
		o = ab
		p = aa
		I = base.B2i32(aa != aF)
		goto i
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if ct == i&255 {
		v = ab
		w = aa
		goto b
	}
	ac = k - 2
	aG = 0
	bS = 3
	ad = e + bS
	if base.B2i32(ad&bS == aG)|base.B2i32(ac == aG) != 0 {
		o = ad
		p = ac
		I = base.B2i32(ac != aG)
		goto i
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cu == i&255 {
		v = ad
		w = ac
		goto b
	}
	br = 3
	ae = k - br
	aH = 0
	af = e + 4
	if base.B2i32(af&br == aH)|base.B2i32(ae == aH) != 0 {
		o = af
		p = ae
		I = base.B2i32(ae != aH)
		goto i
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if cv == i&255 {
		v = af
		w = ae
		goto b
	}
	bs = k - 4
	o = e + 5
	p = bs
	I = base.B2i32(bs != 0)
	goto i
ai:
	v = n
	w = k
	goto b
T:
	ag = o
	aI = p
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = *(*int32)(unsafe.Add(b, uint32(ag)))
	bu = cx ^ bt*16843009
	bv = -2139062144
	if (16843008-bu|bu)&bv != bv {
		v = ag
		w = aI
		goto b
	}
	bw = 4
	bx = ag + bw
	aJ = aI - bw
	if 3 < uint32(aJ) {
		ag = bx
		aI = aJ
		goto aj
	}
	by = bx
	aK = aJ
	goto U
W:
	ai = ah
	goto X
ak:
	q = 0
	J = bC
	K = au
	aj = q
	ak = J
	aT = K
	goto n
al:
	q = 2
	J = bC
	K = au
	aj = q
	ak = J
	aT = K
	goto n
aa:
	bR = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if bR&64 != 0 {
		goto g
	}
	if bR&128 != 0 {
		goto am
	}
	m.StepsLeft = a - 1
	Fn4610(m, h)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto g
Z:
	m.StepsLeft = a - 1
	Fn2859(m, l1, ak, aR, c-aR)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bC = ak + 1
	x = aO & 255
	l = E - c
	al = 0
	if base.B2i32(c&3 == al)|base.B2i32(l == al) == al {
		goto an
	}
	r = c
	s = l
	L = base.B2i32(l != al)
j:
	if L == 0 {
		goto t
	}
	bH = x & 255
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if base.B2i32(bH == cE)|base.B2i32(uint32(s) < 4) == 0 {
		goto ao
	}
	bM = r
	a0 = s
ap:
	if a0 == 0 {
		goto t
	}
	y = bM
	z = a0
c:
	at = y
	bN = z
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if x&255 == cG {
		goto ar
	}
	bO = 1
	bP = bN - bO
	if bP != 0 {
		at = at + bO
		bN = bP
		goto aq
	}
t:
	au = 0
as:
	if au != 0 {
		goto ak
	}
	goto al
Y:
	bQ = aT + 1
	goto ab
an:
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cA == x&255 {
		goto at
	}
	bD = 1
	am = l - bD
	aU = 0
	an = c + bD
	if base.B2i32(an&3 == aU)|base.B2i32(am == aU) != 0 {
		r = an
		s = am
		L = base.B2i32(am != aU)
		goto j
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if cB == x&255 {
		y = an
		z = am
		goto c
	}
	bE = 2
	ao = l - bE
	aV = 0
	ap = c + bE
	if base.B2i32(ap&3 == aV)|base.B2i32(ao == aV) != 0 {
		r = ap
		s = ao
		L = base.B2i32(ao != aV)
		goto j
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if cC == x&255 {
		y = ap
		z = ao
		goto c
	}
	aW = 3
	aq = l - aW
	aX = 0
	ar = c + aW
	if base.B2i32(ar&aW == aX)|base.B2i32(aq == aX) != 0 {
		r = ar
		s = aq
		L = base.B2i32(aq != aX)
		goto j
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if cD == x&255 {
		y = ar
		z = aq
		goto c
	}
	bF = 4
	bG = l - bF
	r = c + bF
	s = bG
	L = base.B2i32(bG != 0)
	goto j
at:
	y = c
	z = l
	goto c
ao:
	as = r
	aY = s
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cF = *(*int32)(unsafe.Add(b, uint32(as)))
	bI = cF ^ bH*16843009
	bJ = -2139062144
	if (16843008-bI|bI)&bJ != bJ {
		y = as
		z = aY
		goto c
	}
	bK = 4
	bL = as + bK
	aZ = aY - bK
	if 3 < uint32(aZ) {
		as = bL
		aY = aZ
		goto au
	}
	bM = bL
	a0 = aZ
	goto ap
ar:
	au = at
	goto as
am:
	m.StepsLeft = a - 1
	Fn6156(m, h)
	b = m.M
	a = m.StepsLeft
	goto g
}
func Fn2363(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ag, c, e, y, ah, z, ai, aj, j, ak, al, am, an, A, B int32
	var C, D, k, l, n, E, o, ao, ap, F, G, H, aq, ar, p, q int32
	var as, I, J, at, au, K, L, N, r, av, O, P, aw, ax, Q, R int32
	var ay, s, az, aA, S, aB, aC, T, U, V, W, X, f, g, h, i int32
	var aD, aE, aF, aG, Y, aH, t, u, v, aI, Z, aJ, w, aa, aK, ab int32
	var ac, aL, x, aM, aN, aO, aP, aQ, ad, aR, ae, aS, aT, aU, af int32
	d = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-6) <= 4294967290 {
		goto n
	}
	z = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 9 {
		goto o
	}
p:
	A = 1
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	if B != 0 {
		goto q
	}
	C = 9
r:
	if B != 0 {
		goto s
	}
	D = 14
t:
	f = C
	g = D
	h = z
	i = A
c:
	m.StepsLeft = b - 1
	Fn2807(m, f, i, 0, g, h)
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
d:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Z = Fn2360(m, aI, 5)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if Z == -500 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = 0
	if v|base.B2i32(w == aa) == aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	ab = 0
	m.StepsLeft = b - 1
	ac = Fn2394(m, l, ab, ab, c+12)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ac != 0 {
		ad = ac
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	t = aH
	u = Y
	v = p
	goto d
v:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	Y = aG
	goto g
h:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8441848, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
e:
	if N != 1 {
		goto h
	}
	if ay == 1 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn2810(m, 4, 8441848, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
n:
	y = 1
	m.StepsLeft = b - 1
	Fn2806(m, y, 5)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		f = y
		g = 0
		h = d
		i = d
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	n = 34
	E = 44
	if e == k {
		t = E
		u = n
		v = k
		goto d
	}
	o = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ao - 1 {
	case 0:
		F = d
		G = k
		goto j
	default:
	case 3:
		goto w
	}
	H = 2
	m.StepsLeft = b - 1
	aq = Fn2822(m, o, c+8, H)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		V = o
		W = H
		X = 1
		goto k
	}
	p = 0
x:
	if uint32(e) < 3 {
		t = E
		u = n
		v = p
		goto d
	}
	q = l0 + 80
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if as == 6 {
		goto y
	}
	I = c + 12
	J = 3
	m.StepsLeft = b - 1
	at = Fn2829(m, q, I, J)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		T = q
		U = J
		goto l
	}
	K = I
z:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if e != 3 {
		goto A
	}
	if N == 1 {
		Y = n
		goto g
	}
	goto h
o:
	aj = *(*int32)(unsafe.Add(a, _consts[94]))
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aj == ak {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, _consts[95]))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if al == am {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto p
q:
	C = A
	goto r
s:
	D = 0
	goto t
k:
	f = 9
	g = X
	h = V
	i = W
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	p = G
	goto x
w:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	F = ap
	G = 0
	goto j
l:
	V = T
	W = U
	X = 4
	goto k
y:
	K = q
	goto z
m:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	ay = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if e != 5 {
		goto e
	}
	s = l0 + 112
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if az == 6 {
		goto B
	}
	S = 5
	m.StepsLeft = b - 1
	aB = Fn2829(m, s, c+4, S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto e
	}
	T = s
	U = S
	goto l
A:
	r = l0 + 96
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if av == 6 {
		goto C
	}
	O = 4
	P = c + 12
	m.StepsLeft = b - 1
	aw = Fn2829(m, r, P, O)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		Q = P
		goto m
	}
	f = 9
	g = 4
	h = r
	i = O
	goto c
C:
	Q = r
	goto m
B:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	goto e
f:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ae = Fn2364(m, l, base.I32_extend8_s(t), base.I32_extend8_s(u), Z, aR, ad)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ae == 0 {
		goto D
	}
	af = ae
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	goto b
F:
	m.StepsLeft = b - 1
	x = Fn4609(m, w+1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aO = Fn2394(m, l, x, aN+1, c+12)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		ad = x
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	if uint32(w) < 2147483647 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483646
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8513692, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
D:
	m.StepsLeft = b - 1
	aT = Fn2365(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	af = aT
	goto E
}
func Fn2379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, h, L, w, N, l, n, x, i, j, O, d, P, y, z int32
	var Q, R, S, T, A, U, V, W, B, X, Y, Z, aa, ab, ac, k int32
	var ad, ae, C, af, ag, ah, ai, f, o, p, D, aj, ak, E, al, F int32
	var am, an, G, ao, q, H, I, ap, aq, ar, as, J, r, at, au, s int32
	var t, av, aw, u, v, ax, ay, K, az, aA, aB, g int32
	_, _, _ = S, af, ap
	c = l0
	e = l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 1
	if e&40 == 0 {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if w != 0 {
		goto n
	}
	l = 0
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if n&32 == 0 {
		goto p
	}
q:
	i = 1
r:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	switch int32(uint32(j)>>1) & 3 {
	case 0:
		d = e
		goto g
	case 1:
		goto s
	default:
		g = h
	}
b:
	m.StepsLeft = b
	return g
t:
	z = 0
	if base.B2i32(i == z)|base.B2i32(j&96 != 64) == z {
		goto u
	}
	if 0 <= n {
		goto v
	}
w:
	m.StepsLeft = b - 1
	S = Fn2380(m, c, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
x:
	if d&8 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4131(m, A)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn4129(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
d:
	if d&1 == 0 {
		f = h
		goto c
	}
	if i != 0 {
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	if B&96 != 64 {
		goto h
	}
	X = B & 65497
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Z = Fn6095(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b
	return Z
l:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if L&4 != 0 {
		g = h
		goto b
	}
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(w)+16))
	l = N
	goto o
p:
	x = 0
	if base.B2i32(e&8 == x)|base.B2i32(n&512 == x) != 0 {
		i = int32(uint32(e)>>2) & 1
		goto r
	}
	goto q
g:
	P = (j+2)&6 | j&65529
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(P)
	if base.B2i32(d&3 == 0)|base.B2i32(d&40 != 8) != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if y == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	c = y
	e = d&-106 | 65
	goto k
s:
	if e&32 == 0 {
		g = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if O != 0 {
		g = h
		goto b
	}
	d = e | 8
	goto g
i:
	goto t
u:
	Q = j | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(Q)
	m.StepsLeft = b
	return 0
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R == 0 {
		goto x
	}
	goto w
a:
	m.StepsLeft = b
	return 0
c:
	if d&2 == 0 {
		goto e
	}
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if F != 0 {
		goto z
	}
	G = o
A:
	m.StepsLeft = b - 1
	Fn543(m, G)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto y
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	m.StepsLeft = b - 1
	k = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, base.B2i32(i == 0))
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if i != 0 {
		f = k
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	if ae&96 != 32 {
		f = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if C == 0 {
		f = k
		goto c
	}
	m.StepsLeft = b - 1
	af = Fn6095(m, C)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	ai = ah & 65439
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(ai)
	f = k
	goto c
e:
	if l == 0 {
		g = f
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = b - 1
	Fn4129(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = f
	goto b
B:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if q == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ap = m.T0[I].(func(*base.Module, int32, int32) int32)(m, q, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
f:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if ar != 0 {
		goto C
	}
D:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if r != 0 {
		goto E
	}
	s = J
F:
	t = 0
	if base.B2i32(d&16 == t)|base.B2i32(s&1 == t) == t {
		goto G
	}
	u = s
H:
	v = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if v != 0 {
		goto I
	}
	K = u
J:
	if K&1 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if D != 0 {
		goto L
	}
	E = p
M:
	m.StepsLeft = b - 1
	Fn543(m, E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto j
L:
	m.StepsLeft = b - 1
	Fn4131(m, D)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = ak
	goto M
z:
	m.StepsLeft = b - 1
	Fn4131(m, F)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = an
	goto A
C:
	m.StepsLeft = b - 1
	Fn4337(m, c+40)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto D
E:
	if J&1 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn4610(m, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	s = au
	goto F
N:
	m.StepsLeft = b - 1
	Fn6156(m, r)
	a = m.M
	b = m.StepsLeft
	goto O
G:
	m.StepsLeft = b - 1
	Fn4482(m, 11252860, 1421, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	u = aw
	goto H
I:
	if u&1 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4610(m, v)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	K = ay
	goto J
P:
	m.StepsLeft = b - 1
	Fn6156(m, v)
	a = m.M
	b = m.StepsLeft
	goto Q
K:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bF, e, aE, n, c, K, E, aF, L, bG, bH, N, O, aG, aH int32
	var aI, P, aJ, aK, aL, f, Q, u, h, aM, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, j, aN, r, bQ, aO, R, bR, aP, S, bS, aQ, T, bT, aR int32
	var U, bU, aS, V, bV, aT, aU, bW, W, aV, bX, aW, aX, F, bY, X int32
	var bZ, b0, Y, b1, o, b2, v, b3, b4, aY, g, Z, w, i, aZ, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, k, a0, s, cd, a1, aa, ce, a2, ab int32
	var cf, a3, ac, cg, a4, ad, ch, a5, ae, ci, a6, a7, cj, af, a8, ck int32
	var a9, ba, G, cl, ag, cm, cn, ah, co, bb, x, ai, bc, cp, bd, aj int32
	var ak, cq, p, q, y, be, bf, bg, al, z, am, A, an, bh, cr, cs int32
	var ao, bi, bj, bk, ap, aq, ct, cu, cv, bl, bm, bn, ar, B, as, C int32
	var at, bo, cw, cx, au, bp, bq, br, av, aw, cy, cz, cA, bs, bt, ax int32
	var cB, bu, H, cC, bv, l, cD, bw, cE, D, ay, bx, cF, by, az, bz int32
	var I, J, cG, bA, cH, cI, bB, aA, bC, aB, aC, cJ, bD, cK, cL, cM int32
	var cN, cO, aD, cP, cQ, bE, d int32
	t = 0
	bF = m.G0
	e = bF - 96
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, _consts[97]))
	if l1 != 0 {
		goto D
	}
E:
	if l2&2 == 0 {
		goto F
	}
	if l2&64 != 0 {
		goto G
	}
	bE = 11157616
H:
	d = bE
a:
	m.G0 = e + 96
	m.StepsLeft = b
	return d
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	goto E
d:
	d = q
	goto a
F:
	if aE != 0 {
		goto I
	}
	n = 11249224
J:
	c = t
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = l0 + c
	E = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(uint32(E-48) < 10)|base.B2i32(uint32(E|32-97) < 26) == 0 {
		goto L
	}
M:
	c = c + 1
	goto K
I:
	n = aE
	goto J
N:
	L = 0
	if base.B2i32(E != 58)|base.B2i32(uint32(c) < 2) != 0 {
		l = t
		goto c
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	if bG == 47 {
		goto O
	}
P:
	if c != 4 {
		l = t
		goto c
	}
	N = 8550472
	O = l0
	aG = 5
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aH == aI {
		goto R
	}
	aK = aH - aI
S:
	if aK == 0 {
		goto g
	}
	l = t
c:
	if l2&64 != 0 {
		d = 0
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, _consts[97]))
	if cD == 0 {
		goto T
	}
	if l != 0 {
		d = l
		goto a
	}
	bw = 0
	cE = *(*int32)(unsafe.Add(a, _consts[17]))
	D = *(*int32)(unsafe.Add(a, uint32(cE)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ay+(bx|cF)<<2)))
	if by == -1 {
		goto h
	}
	az = by + ay
	bz = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if bz == D {
		aB = az
		goto i
	}
	I = az
	J = bz
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if base.B2i32(J == 0)|base.B2i32(cG != bx) != 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bA != cH {
		goto j
	}
	m.StepsLeft = b - 1
	cI = Fn6131(m, J+16, D+16, bA)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		aB = I
		goto i
	}
j:
	bB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bB == -1 {
		goto h
	}
	aA = bB + ay
	bC = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if bC != D {
		I = aA
		J = bC
		goto U
	}
	aB = aA
i:
	aC = aB
V:
	if aC != 0 {
		goto W
	}
	if l2&8 == 0 {
		d = bw
		goto a
	}
	bD = 0
	m.StepsLeft = b - 1
	Fn5906(m, bD, 2, 8453918, bD)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	d = bw
	goto a
L:
	aF = E&255 - 43
	if base.B2i32(3 < uint32(aF))|base.B2i32(aF == 1) != 0 {
		goto N
	}
	goto M
X:
	if q == 0 {
		d = L
		goto a
	}
	if l2&8192 != 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cL == 0 {
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if cM == 1 {
		goto Y
	}
	if l2&8 == 0 {
		d = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8554738, e+32)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	d = L
	goto a
g:
	aL = 0
	f = 5381
	Q = aL
	u = aL
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l0 + Q
	aM = c + u
	if 8 <= uint32(aM) {
		goto aa
	}
	r = l0 - u
	switch aM - 1 {
	case 0:
		goto ab
	case 1:
		aS = f
		V = r
		goto k
	case 2:
		goto ac
	case 3:
		aQ = f
		T = r
		goto l
	case 4:
		goto ad
	case 5:
		aO = f
		R = r
		goto m
	case 6:
		goto ae
	default:
		W = f
	}
af:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aW = aV + (bX|W)<<2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == -1 {
		goto ah
	}
	F = aX + aV
	bY = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bY != W|-2147483648 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if X == 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if bZ != c {
		goto e
	}
	m.StepsLeft = b - 1
	b0 = Fn6131(m, X+16, l0, c)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		Y = F
		goto n
	}
e:
	aW = F + 12
	goto ag
ai:
	if l0 == 0 {
		l = t
		goto c
	}
	goto g
O:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	if bH == 47 {
		goto ai
	}
	goto P
R:
	P = 1
	aJ = aG - P
	if aJ != 0 {
		N = N + P
		O = O + P
		aG = aJ
		goto Q
	}
	aK = 0
	goto S
o:
	be = 8488336
	if p == 0 {
		goto aj
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bf != 0 {
		goto ak
	}
	bk = be
al:
	ap = bk
	aq = 0
p:
	m.StepsLeft = b - 1
	ct = Fn6049(m, aq)
	a = m.M
	b = m.StepsLeft
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	m.StepsLeft = b - 1
	cv = Fn6049(m, cu)
	a = m.M
	b = m.StepsLeft
	bl = ct - cv
am:
	if bl != 0 {
		goto X
	}
	bm = 8556015
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bn != 0 {
		goto an
	}
	br = bm
ao:
	av = br
	aw = 0
q:
	m.StepsLeft = b - 1
	cy = Fn6049(m, aw)
	a = m.M
	b = m.StepsLeft
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	m.StepsLeft = b - 1
	cA = Fn6049(m, cz)
	a = m.M
	b = m.StepsLeft
	bs = cy - cA
	if bs == 0 {
		goto r
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p+3))))
	if base.B2i32(bt == 0)|base.B2i32(bt == 47) != 0 {
		goto r
	}
	ax = 0
	if l2&8 == ax {
		d = ax
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8435218, e)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	d = ax
	goto a
ap:
	if Y != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	o = Fn4620(m, l0, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	v = o
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) < uint32(o+c) {
		goto as
	}
	aY = 0
	g = 5381
	Z = aY
	w = aY
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = o + Z
	aZ = c + w
	if 8 <= uint32(aZ) {
		goto au
	}
	s = o - w
	switch aZ - 1 {
	case 0:
		goto av
	case 1:
		a5 = g
		ae = s
		goto s
	case 2:
		goto aw
	case 3:
		a3 = g
		ac = s
		goto t
	case 4:
		goto ax
	case 5:
		a1 = g
		aa = s
		goto u
	case 6:
		goto ay
	default:
		af = g
	}
az:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = a8 + (ck|af)<<2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba == -1 {
		goto aB
	}
	G = ba + a8
	cl = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cl != af|-2147483648 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ag == 0 {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cm != c {
		goto f
	}
	m.StepsLeft = b - 1
	cn = Fn6131(m, ag+16, o, c)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		ah = G
		goto v
	}
f:
	a9 = G + 12
	goto aA
aa:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(h+7))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(h+6))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(h+5))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(h+4))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(h+3))))
	bN = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	j = 33
	aN = 8
	f = bI + (bJ+(bK+(bL+(bM+(bN+(bO+(bP+f*j)*j)*j)*j)*j)*j)*j)*j
	Q = Q + aN
	u = u - aN
	goto Z
w:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	W = bW + aT*33
	goto af
k:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aT = bV + aS*33
	aU = V + 1
	goto w
x:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aS = bU + aR*33
	V = U + 1
	goto k
l:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aR = bT + aQ*33
	U = T + 1
	goto x
y:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aQ = bS + aP*33
	T = S + 1
	goto l
m:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aP = bR + aO*33
	S = R + 1
	goto y
ae:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	aO = bQ + f*33
	R = l0 - u + 1
	goto m
ab:
	aT = f
	aU = r
	goto w
ac:
	aR = f
	U = r
	goto x
ad:
	aP = f
	S = r
	goto y
n:
	goto ap
ah:
	Y = 0
	goto n
aq:
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = c
	q = b1
	y = l0
	goto o
b:
	m.StepsLeft = b
	return 0
as:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(b4)
	v = v + 1
	goto ar
z:
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	if aj == 0 {
		l = ak
		goto c
	}
	p = bd
	q = ak
	y = aj
	goto o
aC:
	if ah != 0 {
		goto aD
	}
	bb = 31
	if uint32(bb) <= uint32(c) {
		goto aE
	}
	x = c
aF:
	if x != 0 {
		goto aG
	}
aH:
	ai = 0
	bc = e - -64
	*(*uint8)(unsafe.Add(a, uint32(bc+x))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bc
	m.StepsLeft = b - 1
	Fn5906(m, ai, 2, 8534347, e+48)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	bd = x
	aj = ai
	ak = 0
	goto z
au:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(i+7))))
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(i+6))))
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(i+5))))
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(i+4))))
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(i+3))))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(i+2))))
	cb = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	cc = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	k = 33
	a0 = 8
	g = b5 + (b6+(b7+(b8+(b9+(ca+(cb+(cc+g*k)*k)*k)*k)*k)*k)*k)*k
	Z = Z + a0
	w = w - a0
	goto at
A:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	af = cj + a6*33
	goto az
s:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	a6 = ci + a5*33
	a7 = ae + 1
	goto A
B:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	a5 = ch + a4*33
	ae = ad + 1
	goto s
t:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	a4 = cg + a3*33
	ad = ac + 1
	goto B
C:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	a3 = cf + a2*33
	ac = ab + 1
	goto t
u:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	a2 = ce + a1*33
	ab = aa + 1
	goto C
ay:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	a1 = cd + g*33
	aa = o - w + 1
	goto u
av:
	a6 = g
	a7 = s
	goto A
aw:
	a4 = g
	ad = s
	goto B
ax:
	a2 = g
	ab = s
	goto C
v:
	goto aC
aB:
	ah = 0
	goto v
aD:
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	bd = c
	aj = l0
	ak = co
	goto z
aE:
	x = bb
	goto aF
aG:
	base.MemoryCopy(m, e - -64, l0, x)
	goto aH
aj:
	bl = 0
	goto am
ak:
	bg = 1
	al = y + bg
	z = be
	am = p - bg
	A = bf
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bh = 0
	if base.B2i32(an == bh)|base.B2i32(am == bh) != 0 {
		ap = z
		aq = A
		goto p
	}
	if A != an {
		goto aJ
	}
aK:
	ao = 1
	bi = z + ao
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bj != 0 {
		al = al + ao
		z = bi
		am = am - ao
		A = bj
		goto aI
	}
	bk = bi
	goto al
aJ:
	m.StepsLeft = b - 1
	cr = Fn6049(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cs = Fn6049(m, an)
	a = m.M
	b = m.StepsLeft
	if cr != cs {
		ap = z
		aq = A
		goto p
	}
	goto aK
r:
	if l1 == 0 {
		l = q
		goto c
	}
	if bs != 0 {
		goto aL
	}
	bu = 12
aM:
	H = bu + p + l0 + 1
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bv = H + 1
	if cC == 47 {
		H = bv
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bv - 2
	l = q
	goto c
an:
	ar = l0 + 1
	B = bm
	as = 16
	C = bn
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bo = 0
	if base.B2i32(at == bo)|base.B2i32(as == bo) != 0 {
		av = B
		aw = C
		goto q
	}
	if C != at {
		goto aP
	}
aQ:
	au = 1
	bp = B + au
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bq != 0 {
		ar = ar + au
		B = bp
		as = as - au
		C = bq
		goto aO
	}
	br = bp
	goto ao
aP:
	m.StepsLeft = b - 1
	cw = Fn6049(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cx = Fn6049(m, at)
	a = m.M
	b = m.StepsLeft
	if cw != cx {
		av = B
		aw = C
		goto q
	}
	goto aQ
aL:
	bu = 1
	goto aM
T:
	d = 11157616
	goto a
h:
	aC = 0
	goto V
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	d = cJ
	goto a
Y:
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if (cN|int32(uint32(l2)>>7))&1 == 0 {
		goto d
	}
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if cO&1 != 0 {
		d = q
		goto a
	}
	aD = 0
	if l2&8 == aD {
		d = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8554874, e+16)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	d = aD
	goto a
G:
	bE = 0
	goto H
}
func Fn2583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, S, e, g, T, U, k, r, s, h, V, W, X, Y, Z, aa int32
	var ab, ac, ad, t, u, ae, af, ag, ah, v, ai, c, d, w, aj, ak int32
	var al, am, an, ao, x, y, ap, aq, z, ar, l, n, A, as, at, B int32
	var C, D, E, F, au, G, av, aw, H, ax, ay, az, aA, I, aB, aC int32
	var o, aD, aE, aF, J, aG, aH, p, K, aI, aJ, L, aK, aL, aM, aN int32
	var N, i, O, aO, aP, P, aQ, aR, aS, aT, Q, R, aU, q, aV, aW int32
	var f int32
	_ = U
	j = 0
	S = m.G0
	e = S - 32
	m.G0 = e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != T {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == d {
		f = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w != aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ak != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741823 < uint32(am) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741823 < uint32(an) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ao == 0 {
		f = j
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&32 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x | 32
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + z
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + z
	l = 0
	n = j
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if as <= n {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+180))
	B = *(*int32)(unsafe.Add(a, uint32(at+l)))
	if B == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = d + C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	F = c + C
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if au != 0 {
		goto s
	}
	if E != 0 {
		goto h
	}
g:
	l = l + 4
	n = n + 1
	goto q
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
o:
	U = base.B2i32(g == 8)
	if g == 8 {
		goto t
	}
	k = l1
u:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 8 {
		goto v
	}
	s = l0
w:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	V = *(*int32)(unsafe.Add(a, uint32(r)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+72))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, r, e+16, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto x
	}
y:
	if g == 8 {
		goto z
	}
	m.StepsLeft = b - 1
	ag = Fn4392(m, l0, e+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = ag
A:
	m.StepsLeft = b - 1
	Fn4337(m, e+16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = v
	goto b
t:
	k = l0
	goto u
v:
	s = l1
	goto w
a:
	m.StepsLeft = b
	return 0
x:
	if h&254 == 4 {
		goto B
	}
	if g == 8 {
		goto C
	}
	t = -1
D:
	f = t
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	goto y
E:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4607182418800017408
	u = 5
	goto i
B:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8430646, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if h != 4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	u = 4
	goto i
C:
	t = 1
	goto D
z:
	m.StepsLeft = b - 1
	ae = Fn4392(m, e+16, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = ae
	goto A
f:
	f = 1
	goto b
j:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV&-1008 != 0 {
		f = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = q
	goto b
k:
	m.StepsLeft = b - 1
	Fn2636(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = R
	goto b
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aO & -33
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aP - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aR&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aT - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		q = i
		goto j
	}
	R = i
	goto k
h:
	i = 1
	goto d
c:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + H
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + H
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(ay) {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if I != 0 {
		o = I
		goto l
	}
	m.StepsLeft = b - 1
	aB = Fn2533(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = aB
l:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(aD) {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if J != 0 {
		p = J
		goto m
	}
	m.StepsLeft = b - 1
	aG = Fn2533(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	p = aG
m:
	m.StepsLeft = b - 1
	K = Fn4397(m, o, p)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	L = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL&-1008 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
n:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	N = aN - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		R = K
		goto k
	}
	q = K
	goto j
p:
	y = 0
	m.StepsLeft = b - 1
	Fn4551(m, y, 8534204, y)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
r:
	i = 0
	goto d
J:
	m.StepsLeft = b - 1
	G = Fn4392(m, F, D)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G != 0 {
		i = G
		goto d
	}
	goto g
s:
	if E != 0 {
		goto J
	}
	goto h
G:
	m.StepsLeft = b - 1
	az = Fn78(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = az
	goto l
H:
	m.StepsLeft = b - 1
	aE = Fn78(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = aE
	goto m
I:
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto n
F:
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, e, f, c, z, q, aI, aJ, j, A, W, k, B, C, D, aK int32
	var E, F, G, X, Y, Z, H, aa, I, aL, aM, J, l, aN, d, aO int32
	var r, aP, s, aQ, ab, t, aR, K, i, ac, ad, ae, af, L, ag, ah int32
	var ai, N, aj, ak, aS, n, u, O, P, Q, al, am, an, R, ao, S int32
	var aT, v, aU, ap, h, aq, aV, g, aW, ar, aX, as, aY, at, au, aZ int32
	var av, aw, a0, w, x, y, a1, ax, a2, a3, ay, a4, o, az, aA, aB int32
	var aC, T, aD, aE, a5, aF, a6, U, V, aG, a7, p int32
	aH = m.G0
	e = aH - 48
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = z | 1
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q == aI {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A != 2 {
		goto p
	}
q:
	k = 0
	B = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == k {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != l1 {
		goto t
	}
u:
	if A != 2 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aL != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
g:
	h = k
b:
	if h != -1 {
		g = h
		goto h
	}
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = l1 + 16
	aq = 0
	m.StepsLeft = b - 1
	Fn4551(m, aq, 8428849, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	p = aq
c:
	m.G0 = e + 48
	m.StepsLeft = b
	return p
h:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aW == g {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(w) <= uint32(g) {
		goto z
	}
	aF = f + g<<4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+56))))
	if a6 != 0 {
		goto A
	}
	U = aF + 48
	V = g + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	p = U
	goto c
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = aJ
	goto b
j:
	if v&16384 == 0 {
		goto x
	}
	switch A - 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		h = j
		goto b
	}
s:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = aT
	goto j
D:
	J = z
	l = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == l {
		v = W
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	if d&3 == 0 {
		i = d
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aO == 0 {
		goto F
	}
	r = d + 1
	if r&3 == 0 {
		i = r
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP == 0 {
		n = r
		goto e
	}
	s = d + 2
	if s&3 == 0 {
		i = s
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aQ == 0 {
		n = s
		goto e
	}
	ab = 3
	t = d + ab
	if t&ab == 0 {
		i = t
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR == 0 {
		n = t
		goto e
	}
	K = d + 4
	if K&3 != 0 {
		n = K
		goto e
	}
	i = K
d:
	ac = i - 5
	ad = i - 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 4
	af = ac + ae
	L = ad + ae
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = L
		goto G
	}
	ai = af
	N = L
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aS != 0 {
		ai = ak
		N = N + aj
		goto H
	}
	n = ak
e:
	u = n - d
I:
	if aN != u {
		goto k
	}
	O = 0
	if u == O {
		S = O
		goto l
	}
	P = l1 + 16
	Q = d
	al = u
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if am == an {
		goto K
	}
	S = am - an
l:
	if S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	g = l
	goto h
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W&67108864 == 0 {
		goto D
	}
	goto q
m:
	k = k + 1
	B = B + 16
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D != aK {
		goto m
	}
	E = 0
	if D == E {
		I = E
		goto n
	}
	F = l1 + 16
	G = C + 16
	X = D
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Y == Z {
		goto M
	}
	I = Y - Z
n:
	if I != 0 {
		goto m
	}
	goto u
M:
	H = 1
	aa = X - H
	if aa != 0 {
		F = F + H
		G = G + H
		X = aa
		goto L
	}
	I = E
	goto n
v:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if aM&64 != 0 {
		goto g
	}
	goto w
k:
	J = J + 16
	l = l + 1
	goto E
F:
	u = 0
	goto I
K:
	R = 1
	ao = al - R
	if ao != 0 {
		P = P + R
		Q = Q + R
		al = ao
		goto J
	}
	S = O
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ap
	h = ap
	goto b
B:
	if v&67108864 != 0 {
		h = j
		goto b
	}
	goto f
C:
	if v&4194304 == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aU == 0 {
		goto f
	}
	h = j
	goto b
a:
	m.StepsLeft = b
	return 0
y:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ar&134217728 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ar | 134217728
	m.StepsLeft = b - 1
	as = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = as
	at = as
O:
	m.StepsLeft = b - 1
	au = Fn4463(m, at, l1)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if au == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	p = au
	goto c
N:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+44))
	at = aX
	goto O
P:
	av = 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1 + av
	aw = 0
	m.StepsLeft = b - 1
	Fn4551(m, aw, 8403801, e+av)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	p = aw
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l1 + 16
	aG = 0
	m.StepsLeft = b - 1
	Fn4551(m, aG, 8403801, e+32)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	p = aG
	goto c
z:
	x = g + 1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	y = x - w
	a1 = *(*int32)(unsafe.Add(a, _consts[103]))
	ax = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(y) < uint32((a1-ax)>>4) {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ay = Fn2977(m, a3, w, y)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	o = ay
R:
	az = g << 4
	aA = o + az + 48
	if uint32(y) < 2 {
		U = aA
		V = x
		goto i
	}
	aB = w << 4
	aC = az - aB
	T = aB + o + 56
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	aD = 16
	aE = aC - aD
	if aE != 0 {
		aC = aE
		T = T + aD
		goto S
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a5 | 67108864
	U = aA
	V = x
	goto i
Q:
	*(*int32)(unsafe.Add(a, _consts[104])) = ax + y<<4
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = a2
	goto R
}
func Fn3032(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, k, Q, l, R, S, c, d, h, T, q, U, r, V, W, s int32
	var i, X, t, Y, u, Z, aa, v, w, ab, x, ac, y, f, ad, ae int32
	var z, af, A, B, ag, C, ah, ai, D, E, g, aj, F, n, ak, G int32
	var al, H, am, an, I, ao, ap, aq, J, j, ar, as, at, au, av, o int32
	var aw, K, ax, L, ay, az, aA, p, aB, N, aC, O, aD, aE, aF, e int32
	var aG int32
	_ = at
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if R != 6 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if S != 6 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = w & ab & 512
	if w&64 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac != 1 {
		goto e
	}
	if uint32(-25-i) < uint32(h) {
		goto k
	}
	y = i + h
	m.StepsLeft = b - 1
	f = Fn4611(m, d, y&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = ae & -513
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = af + 1
	if A != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z | x
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 != 0 {
		e = l1
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		j = c
		goto c
	}
	e = l1
a:
	m.StepsLeft = b
	return e + 28
k:
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8454345, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	at = Fn4384(m, l0+as, l, k)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aw == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ax - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aB == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aC - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aF
	goto a
c:
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	e = l1
	goto a
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + T
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U&64 != 0 {
		goto n
	}
	r = 262
o:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 != 0 {
		e = l1
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	s = W - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s == 0 {
		j = d
		goto c
	}
	e = l1
	goto a
n:
	r = 6
	goto o
j:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + X
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y&64 != 0 {
		goto p
	}
	u = 262
q:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		e = l1
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		j = c
		goto c
	}
	e = l1
	goto a
p:
	u = 6
	goto q
e:
	E = i + h
	m.StepsLeft = b - 1
	g = Fn4609(m, E&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	F = g + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto r
	}
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = ak + 1
	if G != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x | 22
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + al
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 262
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if am&64 != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	I = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
h:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 != 0 {
		e = l1
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		e = l1
		goto a
	}
	j = c
	goto c
b:
	m.StepsLeft = b
	return 0
l:
	B = 16
	base.MemoryCopy(m, f+h+B, c+B, A)
	goto m
r:
	base.MemoryCopy(m, F, d+16, n)
	goto s
t:
	base.MemoryCopy(m, n+F, c+16, G)
	goto u
}
func Fn3177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, k, u, v, T, h, i, w, x, y, z, c, A, B, e, U int32
	var V, W, X, l, Y, C, Z, D, aa, ab, ac, E, ad, ae, af, n int32
	var ag, F, ah, G, ai, aj, ak, al, H, am, an, ao, ap, o, aq, I int32
	var ar, J, as, at, au, av, f, aw, ax, ay, az, aA, K, aB, aC, d int32
	var g, aD, L, aE, aF, aG, aH, p, aI, j, aJ, aK, aL, q, aM, aN int32
	var r, N, aO, aP, s, aQ, O, aR, P, aS, aT, aU, aV, aW, t, aX int32
	var Q, aY, R, aZ, a0, a1 int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + S
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if u == 12 {
		goto l
	}
	h = k
	i = u
m:
	w = i & 255
	if w == 7 {
		goto n
	}
	if w == 10 {
		goto o
	}
	c = h
	A = i
p:
	B = A & 255
	switch B - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if uint32(B) <= 2 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aQ == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aR - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aV)+8)) = 1
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aX == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aY - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a1 + 56
l:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	h = v
	i = T
	goto m
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aD) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	L = Fn4449(m, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aF&64 != 0 {
		p = L
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aG - 1
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aH
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	j = Fn4465(m, p, l0+aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if j == 0 {
		goto u
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aN
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if N&65280 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
	goto b
n:
	d = h
	goto c
o:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto c
	}
	c = y
	A = z
	goto p
q:
	m.StepsLeft = b - 1
	Fn3176(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ag == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
i:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak&6 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	goto b
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, e, 0, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Y == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	D = Z - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ac - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	if i&255 != 10 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if am == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn2960(m, H)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aq == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ar - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au&6 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	f = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ax != 2 {
		d = c
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ay + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	K = aA - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, f)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
t:
	p = g
	goto h
u:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, n, t, u, R, i, j, v, w, x, y, d, z, f, S, A int32
	var o, B, T, U, V, W, C, X, Y, Z, aa, ab, g, ac, ad, ae int32
	var af, ag, D, ah, ai, aj, p, ak, al, E, am, c, k, an, ao, ap int32
	var aq, ar, F, G, as, e, at, au, av, H, aw, I, ax, ay, J, az int32
	var l, aA, aB, aC, K, h, aD, aE, aF, L, aG, aH, q, aI, aJ, r int32
	var N, aK, aL, aM, aN, s, aO, O, aP, P, aQ, aR, aS int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + Q
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if t == 12 {
		goto j
	}
	i = n
	j = t
k:
	if j == 7 {
		goto l
	}
	if j == 10 {
		goto m
	}
	y = j
	d = i
n:
	z = y & 255
	switch z - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if uint32(z) <= 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aO == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aP - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aS + 56
j:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	i = u
	j = R
	goto k
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(an) < 2 {
		goto i
	}
	m.StepsLeft = b - 1
	ao = Fn4449(m, k)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aq&64 != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ar - 1
i:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = l0 + F
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if as != 0 {
		l = G
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if at&64 != 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = av
s:
	m.StepsLeft = b - 1
	Fn2963(m, H, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 11252440
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ax&64 != 0 {
		l = I
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		l = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn4478(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
l:
	c = i
	goto c
m:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = v + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if x == 7 {
		c = w
		goto c
	}
	y = x
	d = w
	goto n
f:
	m.StepsLeft = b - 1
	Fn3163(m, f, 0, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	E = al - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn2963(m, A, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 11252440
	goto f
o:
	m.StepsLeft = b - 1
	Fn3176(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto b
p:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if B == 0 {
		goto t
	}
	if B != 10 {
		p = o
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	p = T + 8
	goto f
a:
	m.StepsLeft = b
	return 0
q:
	if j != 10 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if X == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Y = Fn2960(m, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	g = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if ad != 2 {
		c = d
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ae + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	D = ag - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		c = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aB == 10 {
		goto u
	}
	K = l
v:
	m.StepsLeft = b - 1
	h = Fn4465(m, aA, K)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if h == 0 {
		goto w
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if aF != 0 {
		goto x
	}
y:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aJ
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if N&65280 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
	goto b
r:
	H = F
	goto s
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	K = aC + 8
	goto v
w:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
x:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aG + 1
	goto y
}
func Fn3184(m *base.Module, l0 int32, l1 int32) int32 {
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
	if o == 7 {
		goto j
	}
	if o == 10 {
		goto k
	}
	c = l
	q = o
l:
	switch q - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if uint32(q) <= 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aL + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aj) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	G = Fn4449(m, j)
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
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am - 1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	r = an
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3166(m, r, ao, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aq == 0 {
		f = e
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ar == 10 {
		goto q
	}
	t = e
r:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	f = t
g:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if I&65280 == 0 {
		n = f
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	n = f
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB == 0 {
		goto i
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
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aE + 1
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	K = aF - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K == 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aH&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
j:
	d = l
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto c
	}
	c = y
	q = z
	goto l
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, U, V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = O + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if P == A {
		goto t
	}
	C = 0
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, h, B+C, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	D = S - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
t:
	C = 16
	goto u
a:
	m.StepsLeft = b
	return 0
o:
	if o != 10 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if X == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn2960(m, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn4430(m)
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
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	F = ag - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
p:
	r = j
	goto f
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if as != 0 {
		goto v
	}
	H = s + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if ax == 0 {
		f = H
		goto g
	}
	t = H
	goto r
v:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	av = Fn2966(m, e, p, 1, int32(uint32(au)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = av
	goto h
s:
	m.StepsLeft = b - 1
	Fn4336(m, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3188(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, N, l, o, y, z, A, c, q, h, O, P, Q, R, S int32
	var B, T, U, V, W, C, X, Y, Z, aa, ab, i, ac, ad, ae, af int32
	var ag, D, ah, ai, d, j, aj, E, ak, al, am, an, r, ao, e, ap int32
	var p, aq, ar, s, as, at, au, av, aw, F, ax, t, ay, f, u, az int32
	var G, aA, n, aB, v, aC, aD, w, H, aE, k, aF, I, aG, aH, aI int32
	var aJ, aK, aL, x, aM, J, aN, K, aO, aP, aQ int32
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + N
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if o == 7 {
		goto k
	}
	if o == 10 {
		goto l
	}
	c = l
	q = o
m:
	switch q - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if uint32(q) <= 2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aM == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aN - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4336(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aQ + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aj) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn4449(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if al&64 != 0 {
		r = E
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am - 1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	r = an
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3171(m, r, l0+ao, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aq == 0 {
		f = e
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ar == 10 {
		goto r
	}
	t = e
s:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	f = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if G&65280 == 0 {
		n = f
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	n = f
i:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aD
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if H&65280 == 0 {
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
	I = aF - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aH&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
k:
	d = l
	goto c
l:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = y + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if A == 7 {
		d = z
		goto c
	}
	c = z
	q = A
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, l0+U, V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, h, l0+P, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	B = S - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	if o != 10 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if X == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn2960(m, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn4430(m)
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
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	D = ag - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
q:
	r = j
	goto g
r:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if as != 0 {
		goto u
	}
	F = s + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if ax == 0 {
		f = F
		goto h
	}
	t = F
	goto s
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	av = Fn2966(m, e, p, 1, int32(uint32(au)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = av
	goto i
t:
	m.StepsLeft = b - 1
	Fn4336(m, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, g, O, l, o, x, y, z, c, q, h, P, Q, A, R, S int32
	var B, T, U, V, C, W, X, Y, Z, D, aa, ab, ac, E, ad, ae int32
	var af, ag, i, ah, ai, aj, ak, al, F, am, an, G, ao, ap, d, j int32
	var aq, H, ar, as, at, au, r, av, e, aw, p, ax, ay, s, az, aA int32
	var aB, aC, aD, I, aE, t, aF, f, u, aG, J, aH, n, aI, v, aJ int32
	var aK, w, K, aL, k, aM, L, aN, aO, aP, aQ, aR, aS int32
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + O
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if o == 7 {
		goto j
	}
	if o == 10 {
		goto k
	}
	c = l
	q = o
l:
	switch q - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if uint32(q) <= 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+G)+8)))
	if ao != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, G, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aQ == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aR)+8)) = 1
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aS + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aq) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	H = Fn4449(m, j)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if as&64 != 0 {
		r = H
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at - 1
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	r = au
f:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3171(m, r, l0+av, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ax == 0 {
		f = e
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ay == 10 {
		goto q
	}
	t = e
r:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	f = t
g:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if J&65280 == 0 {
		n = f
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	n = f
h:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aK
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if K&65280 == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	L = aM - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aO&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
j:
	d = l
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto c
	}
	c = y
	q = z
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, l0+X, Y, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if R != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = 11252440
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, h, B, T, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	C = V - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
t:
	B = A
	goto u
a:
	m.StepsLeft = b
	return 0
o:
	if o != 10 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if aa == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ab = Fn2960(m, D)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+E)+8)))
	if ad == 0 {
		goto v
	}
w:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af&6 == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ai != 2 {
		d = c
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	F = al - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
v:
	m.StepsLeft = b - 1
	Fn2963(m, E, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto w
p:
	r = j
	goto f
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if az != 0 {
		goto x
	}
	I = s + 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aE == 0 {
		f = I
		goto g
	}
	t = I
	goto r
x:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m.StepsLeft = b - 1
	aC = Fn2966(m, e, p, 1, int32(uint32(aB)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = aC
	goto h
s:
	m.StepsLeft = b - 1
	Fn4336(m, k)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, o, y, z, S, p, i, A, B, C, q, d, T, D, U, E int32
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
	if y == 12 {
		goto k
	}
	p = y
	i = o
l:
	switch p&255 - 7 {
	case 0:
		g = i
		goto f
	default:
		q = p
		d = i
	case 3:
		goto m
	}
n:
	if q&255 == 8 {
		goto o
	}
	if uint32(q&255) <= 2 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3251(m, d, ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aE&6 == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aG == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aH - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4336(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 1
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aN == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aO - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4336(m, aP)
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
k:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	p = S
	i = z
	goto l
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3252(m, h, aj, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 != 0 {
		goto q
	}
	if r != 8 {
		goto r
	}
	H = l0 + k
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if al != 0 {
		f = H
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, k, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 11252440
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
	Fn3243(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = I
s:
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
	L = aB - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4336(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ae) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	G = Fn4449(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = ah - 1
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ai
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		g = B
		goto f
	}
	q = C
	d = B
	goto n
o:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if U == 1 {
		goto u
	}
	E = 0
v:
	m.StepsLeft = b - 1
	Fn3250(m, T, D+E, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
u:
	E = 16
	goto v
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	c = Fn4430(m)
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
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	F = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
t:
	h = e
	goto c
q:
	f = l0 + k
	goto d
r:
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[105])))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = l
	goto s
}
func Fn3253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, o, z, A, T, p, i, B, C, D, q, d, U, V, W, c int32
	var X, Y, Z, aa, ab, E, ac, ad, ae, g, e, af, F, ag, ah, ai int32
	var aj, h, ak, j, al, k, r, G, am, an, f, ao, s, H, ap, aq int32
	var l, ar, as, at, au, n, av, t, aw, ax, u, I, ay, az, aA, v int32
	var aB, J, aC, K, aD, aE, aF, aG, w, aH, L, aI, N, aJ, aK, aL int32
	var aM, aN, x, aO, O, aP, P, aQ, aR, aS, y, aT, Q, aU, R, aV int32
	var aW, aX int32
	_ = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + S
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if z == 12 {
		goto l
	}
	p = z
	i = o
m:
	switch p&255 - 7 {
	case 0:
		g = i
		goto f
	default:
		q = p
		d = i
	case 3:
		goto n
	}
o:
	if q&255 == 8 {
		goto p
	}
	if uint32(q&255) <= 2 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3251(m, d, l0+ad, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aF&6 == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aH == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aI - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4336(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aO == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aP - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4336(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if aT == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aU - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4336(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
i:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aX + 56
l:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	p = T
	i = A
	goto m
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3254(m, h, l0+ak, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 != 0 {
		goto r
	}
	if r != 8 {
		goto s
	}
	G = l0 + k
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if am != 0 {
		f = G
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, k, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 11252440
d:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ao != 10 {
		l = j
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	H = s + 8
	ap = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if ap == 0 {
		l = H
		goto j
	}
	m.StepsLeft = b - 1
	Fn3243(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = H
t:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ax
	I = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if I&65280 == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if az&6 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aB == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aC - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4336(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(af) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	F = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		h = F
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai - 1
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	h = aj
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		g = C
		goto f
	}
	q = D
	d = C
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3250(m, U, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	c = Fn4430(m)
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
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
u:
	h = e
	goto c
r:
	f = l0 + k
	goto d
s:
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[105])))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = l
	goto t
}
func Fn3256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, o, y, z, T, p, i, A, B, C, q, d, U, V, W, c int32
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
	if y == 12 {
		goto k
	}
	p = y
	i = o
l:
	switch p&255 - 7 {
	case 0:
		g = i
		goto f
	default:
		q = p
		d = i
	case 3:
		goto m
	}
n:
	if q&255 == 8 {
		goto o
	}
	if uint32(q&255) <= 2 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + E
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ad != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn2963(m, E, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = 11252440
r:
	m.StepsLeft = b - 1
	Fn3251(m, d, G, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aG&6 == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aI == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4336(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = 1
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aP == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4336(m, aR)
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
k:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	p = T
	i = z
	goto l
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3254(m, h, l0+al, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 != 0 {
		goto s
	}
	if r != 8 {
		goto t
	}
	I = l0 + k
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if an != 0 {
		f = I
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = 11252440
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
	Fn3243(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = J
u:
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
	N = aD - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4336(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ag) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	H = Fn4449(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = aj - 1
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ak
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		g = B
		goto f
	}
	q = C
	d = B
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3250(m, U, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	c = Fn4430(m)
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
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
q:
	G = F
	goto r
v:
	h = e
	goto c
s:
	f = l0 + k
	goto d
t:
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
i:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[105])))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = l
	goto u
}
func Fn3272(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, v, L, N, O, w, P, x, j, g, Q, R, S, T, U int32
	var V, W, X, Y, y, Z, aa, h, d, ab, z, ac, l, ad, ae, af int32
	var ag, ah, n, ai, aj, ak, al, am, o, an, A, ao, B, ap, aq, k int32
	var p, C, ar, as, e, at, q, D, au, av, f, aw, ax, ay, az, aA int32
	var aB, i, aC, r, aD, aE, s, E, aF, aG, aH, t, aI, F, aJ, G int32
	var aK, aL, aM, aN, aO, aP, aQ, u, aR, H, aS, I, aT, aU, aV, J int32
	_, _ = V, aA
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if L != 1 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch N {
	case 0:
		goto n
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = b - 1
	y = Fn2961(m, c+20, v, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = y
	d = aa
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ab&28 == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, _consts[106]))
	if z == 0 {
		goto o
	}
	l = z
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l == ad {
		goto q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ae&8 == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	m.StepsLeft = b - 1
	ah = Fn2542(m, ag, l)
	a = m.M
	b = m.StepsLeft
	n = ah
j:
	if n != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2931(m, d, 8392362)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 != 0 {
		goto s
	}
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if al&6 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if an == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ao - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aV
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return J
g:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 != 0 {
		goto v
	}
w:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aP&6 == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aR == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aS - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = P + v
	j = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if j == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(x+8)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Q != 0 {
		h = j
		d = g
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if R&33554431 == 0 {
		h = j
		d = g
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	V = Fn4173(m, U, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 16
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8453426, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = 1
	if uint32(w) < uint32(O&15-w) {
		goto d
	}
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto x
	}
	if p != 8 {
		goto y
	}
	C = l0 + k
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ar != 0 {
		e = C
		goto c
	}
	m.StepsLeft = b - 1
	Fn2963(m, k, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = 11252440
c:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if at != 10 {
		f = h
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	D = q + 8
	au = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if au == 0 {
		f = D
		goto k
	}
	m.StepsLeft = b - 1
	Fn3243(m, q, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	i = D
l:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + aE
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if E&65280 == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aF + 1
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aG&6 == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aI == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aM + 56
	goto u
o:
	m.StepsLeft = b - 1
	ac = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	l = ac
	goto p
q:
	n = 1
	goto j
r:
	n = 0
	goto j
s:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto t
x:
	e = l0 + k
	goto c
y:
	if p != 1 {
		e = 0
		goto c
	}
	e = k
	goto c
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aw&33554431 != 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[105])))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, f, f, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	i = f
	goto l
z:
	m.StepsLeft = b - 1
	Fn3262(m, d, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = f
	goto l
v:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto w
}
func Fn3379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, ae, af, ag, ah, ai, u, j, aj, v, ak, al, am, an, ao int32
	var ap, aq, w, x, e, ar, n, k, f, as, at, y, au, av, z, o int32
	var A, aw, B, g, C, D, E, F, G, H, I, J, K, ax, L, p int32
	var N, O, q, ay, az, P, Q, aA, R, aB, aC, aD, aE, S, T, aF int32
	var U, aG, aH, aI, V, h, W, aJ, X, aK, Y, aL, aM, Z, aN, aO int32
	var aP, l, r, aQ, i, aR, aa, aS, aT, aU, aV, aW, ab, s, aX, aY int32
	var aZ, a0, t, a1, ac, ad int32
	var a2 int64
	_ = aW
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if af&8 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2940(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	if ah == 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ai&64 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = u - 48
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	v = aj - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(u-44)))
	if al&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, j)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an&6 == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 0
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if V != 0 {
		goto k
	}
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aN&8 == 0 {
		l = l0
		r = l1
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn2980(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	l = l0
	r = l1
g:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aQ&32 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = aR - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aT&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, i)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aV&4 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = c
o:
	a0 = *(*int32)(unsafe.Add(a, _consts[15]))
	if a0 != 0 {
		goto p
	}
	ad = r + 28
q:
	m.StepsLeft = b
	return ad
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap == 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[107])) = c
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + aE
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 1
	T = *(*int32)(unsafe.Add(a, _consts[108]))
	if T != 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+52))
	U = aF
t:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32))(m, c, S)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aH == 1 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[107])) = l0
	goto f
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn2636(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + aq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ar) < uint32(e) {
		goto w
	}
	if x&256 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + e*28
d:
	L = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(e) < uint32(L) {
		goto x
	}
y:
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if q&1 != 0 {
		goto z
	}
	P = q
A:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int32)(unsafe.Add(a, _consts[107])) = c
	Q = *(*int32)(unsafe.Add(a, _consts[110]))
	if Q == 1426 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC | 131072
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = R
	r = aB
	goto g
w:
	if x&262144 != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(k)+20))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if as&1 == 0 {
		goto C
	}
D:
	y = n << 4
	au = *(*int32)(unsafe.Add(a, uint32(k)+44))
	av = *(*int32)(unsafe.Add(a, uint32(k)+56))
	z = au + av
	if f == z {
		goto E
	}
	g = c + y
	C = 0
	D = f - n
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = g + (z-f)<<4
	F = 40
	G = g + F
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(E+F))) = H
	I = 32
	a2 = *(*int64)(unsafe.Add(a, uint32(g+I)))
	*(*int64)(unsafe.Add(a, uint32(E+I))) = a2
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	J = C | H
	K = D + 1
	if K != 0 {
		g = g - 16
		C = J
		D = K
		goto F
	}
	if J&65280 == 0 {
		goto h
	}
G:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax | 524288
h:
	goto d
C:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at + f*28
	goto D
E:
	o = c + y + 41
	A = f - n
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw != 0 {
		goto G
	}
	B = A + 1
	if B != 0 {
		o = o - 16
		A = B
		goto H
	}
	goto h
x:
	p = e<<4 + c + 56
	N = e - L
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	O = N + 1
	if O != 0 {
		p = p + 16
		N = O
		goto I
	}
	goto y
z:
	ay = *(*int32)(unsafe.Add(a, _consts[111]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+q)))
	P = az
	goto A
B:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return aA | 1
s:
	U = T
	goto t
u:
	m.StepsLeft = b - 1
	Fn2972(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto v
k:
	h = c + 48
	W = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if aJ == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aK - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
i:
	Z = W - 1
	if Z != 0 {
		h = h + 16
		W = Z
		goto J
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2636(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
n:
	aW = 11252752
	ab = *(*int32)(unsafe.Add(a, _consts[112]))
	s = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, _consts[104])) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, _consts[103])) = aY
	*(*int32)(unsafe.Add(a, _consts[112])) = s
	m.StepsLeft = b - 1
	Fn4610(m, ab)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto o
p:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if a1 == 149 {
		ad = t
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = t
	ac = 11253092
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	m.StepsLeft = b
	return ac
}
func Fn3427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, i, I, j, o, J, t, K, e, u, v, L, k, N, O, P int32
	var p, Q, w, R, x, S, T, f, U, y, V, W, q, X, z, Y int32
	var c, g, Z, aa, ab, l, r, ac, ad, ae, af, ag, A, ah, ai, aj int32
	var ak, al, n, am, an, ao, ap, aq, ar, B, as, C, at, au, D, av int32
	var aw, ax, ay, az, h, aA, aB, aC, aD, aE, E int32
	var aF, aG int64
	var d, F, s, G float64
	_, _ = ay, aC
	H = m.G0
	i = H - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + I
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if J&1 != 0 {
		goto h
	}
	if o != 10 {
		c = j
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y == 0 {
		goto i
	}
	q = f + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if X == 0 {
		c = q
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
	c = q
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch Z - 1 {
	case 0:
		goto j
	case 1:
		h = 0
		goto c
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		D = g
		goto e
	default:
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	Fn3443(m, g)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ar == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	C = as - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aE + 28
o:
	m.G0 = i + 16
	m.StepsLeft = b
	return E
h:
	if o == 12 {
		goto p
	}
	e = j
	u = o
q:
	if u&255 == 10 {
		goto r
	}
	m.StepsLeft = b - 1
	k = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 111669149698
	aF = *(*int64)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = k
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if Q == 0 {
		c = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	x = R - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		c = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = e
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	e = t
	u = K
	goto q
r:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	goto s
a:
	m.StepsLeft = b
	return 0
i:
	aG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(i))) = aG
	m.StepsLeft = b - 1
	Fn4605(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = i
	goto b
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	m.StepsLeft = b - 1
	aC = Fn4467(m, aB, h, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto d
e:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	ay = Fn4453(m, aw, ax, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	Fn2954(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	h = ap
	goto c
m:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto t
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto u
	}
	n = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(n)) != 0 {
		h = n
		goto c
	}
	m.StepsLeft = b - 1
	Fn4346(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = n
	goto c
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&65280 != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	if af == 0 {
		D = 11253836
		goto e
	}
	if r&65280 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aj
	goto o
k:
	h = 1
	goto c
l:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	h = aa
	goto c
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto w
t:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = 0
	goto f
u:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), F)), d)
	if base.F64_lt(s, float64(0)) != 0 {
		goto x
	}
	G = s
y:
	n = base.I32_trunc_sat_f64_u(G)
	goto f
x:
	G = base.F64_add(base.F64_ceil(s), F)
	goto y
}
func Fn3455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, g, ac, E, ad, u, F, G, ae, v, q, H, I, J, r, K int32
	var L, af, ag, ah, N, ai, O, aj, ak, k, h, al, P, am, an, ao int32
	var ap, d, e, aq, f, w, x, ar, s, Q, l, as, y, z, R, S int32
	var i, t, at, au, T, j, av, aw, ax, ay, az, aA, aB, n, aC, aD int32
	var aE, U, aF, aG, aH, o, aI, aJ, aK, aL, aM, aN, p, A, aO, aP int32
	var aQ, B, aR, V, aS, W, aT, aU, aV, C, aW, X, aX, Y, aY, aZ int32
	var a0 int32
	var c, Z, D, aa float64
	_, _ = aI, aO
	ab = m.G0
	g = ab - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = l0 + ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + ad
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if F == 12 {
		goto m
	}
	v = F
	q = u
n:
	switch v - 7 {
	case 0:
		k = q
		goto g
	default:
		r = v
		K = q
	case 3:
		goto o
	}
p:
	switch r - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if 3 <= uint32(r) {
		goto s
	}
	if r != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aR == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aS - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4336(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aW == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aX - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn4336(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a0 + 28
m:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	v = ae
	q = G
	goto n
g:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(al) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	P = Fn4449(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if an&64 != 0 {
		d = P
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao - 1
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	d = ap
j:
	e = E
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aq - 1 {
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
	case 5:
		goto A
	default:
	case 8:
		goto B
	case 9:
		goto C
	}
	m.StepsLeft = b - 1
	Fn3454(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
o:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = H + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if J == 7 {
		k = I
		goto g
	}
	r = J
	K = I
	goto p
q:
	N = 0
	m.StepsLeft = b - 1
	Fn4551(m, N, 8414674, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
r:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	af = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+52))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, L, E)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	O = 0
	m.StepsLeft = b - 1
	Fn4551(m, O, 8489875, O)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
t:
	d = h
	goto j
f:
	m.StepsLeft = b - 1
	aO = Fn4475(m, d, A)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	A = p
	goto f
B:
	m.StepsLeft = b - 1
	Fn2954(m, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	p = aM
	goto e
x:
	p = 1
	goto e
w:
	p = 0
	goto e
d:
	m.StepsLeft = b - 1
	aI = Fn4472(m, d, o)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
v:
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	o = aH
	goto d
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 == 0 {
		goto D
	}
E:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto F
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto G
	}
	n = base.I32_trunc_sat_f64_s(c)
k:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aD&64 != 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aE - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
C:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ax + 8
	goto u
y:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aw
	goto e
A:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		o = f
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w <= 47 {
		goto J
	}
K:
	s = f + 16
	Q = g + 12
	l = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	y = base.B2i32(as == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(s+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = l
		goto c
	}
	R = x - y
	S = 10
	if base.B2i32(S < R)|base.B2i32(R == S)&base.B2i32(51 <= z) != 0 {
		j = l
		goto c
	}
	i = z - 48
	t = y + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = i
	if x == t {
		goto M
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	T = (au - 48) & 255
	if 9 < uint32(T) {
		j = l
		goto c
	}
	i = i*10 + T
	t = t + 1
	goto L
J:
	if w != 45 {
		o = f
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ar-58)&255) < 246 {
		o = f
		goto d
	}
	goto K
N:
	if j == 0 {
		o = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = av
	goto f
c:
	goto N
M:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if at == 45 {
		goto O
	}
	if i < 0 {
		j = l
		goto c
	}
P:
	j = 1
	goto c
O:
	if i-1 < 0 {
		j = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0 - i
	goto P
D:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
	goto E
F:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	n = 0
	goto k
G:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Z = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(D, float64(0)) != 0 {
		goto Q
	}
	aa = D
R:
	n = base.I32_trunc_sat_f64_u(aa)
	goto k
Q:
	aa = base.F64_add(base.F64_ceil(D), Z)
	goto R
H:
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto I
l:
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	if aG == 0 {
		A = n
		goto f
	}
	goto b
	goto b
}
func Fn3456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, g, Z, t, aa, u, E, F, ab, q, G, H, I, ac, v, ad int32
	var ae, J, w, K, af, ag, ah, L, ai, N, aj, ak, l, h, al, O int32
	var am, an, ao, ap, d, e, aq, f, x, y, ar, r, P, n, as, z int32
	var A, Q, R, i, s, at, au, S, j, av, aw, ax, ay, az, aA, aB int32
	var o, aC, aD, aE, T, aF, aG, aH, aI, aJ, aK, aL, aM, k, aN, aO int32
	var aP, p, B, aQ, aR, aS, C, aT, U, aU, V, aV, aW, aX int32
	var c, W, D, X float64
	_, _ = aN, aQ
	Y = m.G0
	g = Y - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aa
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if E == 12 {
		goto l
	}
	q = u
	G = E
m:
	switch G - 7 {
	case 0:
		l = q
		goto g
	default:
		v = q
	case 3:
		goto n
	}
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ad == 0 {
		goto p
	}
	J = t
q:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	switch w - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if 3 <= uint32(w) {
		goto t
	}
	if w != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aT == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aU - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn4336(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aX + 28
g:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(al) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	O = Fn4449(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if an&64 != 0 {
		d = O
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao - 1
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	d = ap
i:
	e = t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aq {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	default:
	case 9:
		goto D
	case 10:
		goto E
	}
	m.StepsLeft = b - 1
	Fn3454(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
n:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = H + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ac == 7 {
		l = I
		goto g
	}
	v = I
	goto o
l:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	q = F
	G = ab
	goto m
p:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		J = 11252440
		goto q
	}
a:
	m.StepsLeft = b
	return 0
r:
	L = 0
	m.StepsLeft = b - 1
	Fn4551(m, L, 8414674, L)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+52))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, K, J)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
t:
	N = 0
	m.StepsLeft = b - 1
	Fn4551(m, N, 8489875, N)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
u:
	d = h
	goto i
f:
	m.StepsLeft = b - 1
	aQ = Fn4475(m, d, B)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	B = p
	goto f
c:
	m.StepsLeft = b - 1
	aN = Fn4472(m, d, k)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[19]))
	k = aM
	goto c
D:
	m.StepsLeft = b - 1
	Fn2954(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	p = aK
	goto e
z:
	p = 1
	goto e
y:
	p = 0
	goto e
x:
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	k = aH
	goto c
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 == 0 {
		goto F
	}
G:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto H
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto I
	}
	o = base.I32_trunc_sat_f64_s(c)
j:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(o)) == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aD&64 != 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aE - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
E:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ax + 8
	goto v
A:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aw
	goto e
C:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < x {
		k = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x <= 47 {
		goto L
	}
M:
	r = f + 16
	P = g + 12
	n = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	z = base.B2i32(as == 45)
	A = int32(*(*int8)(unsafe.Add(a, uint32(r+z))))
	if base.B2i32(A == 48)&base.B2i32(2 <= uint32(y)) != 0 {
		j = n
		goto d
	}
	Q = y - z
	R = 10
	if base.B2i32(R < Q)|base.B2i32(Q == R)&base.B2i32(51 <= A) != 0 {
		j = n
		goto d
	}
	i = A - 48
	s = z + 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	if y == s {
		goto O
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	S = (au - 48) & 255
	if 9 < uint32(S) {
		j = n
		goto d
	}
	i = i*10 + S
	s = s + 1
	goto N
L:
	if x != 45 {
		k = f
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ar-58)&255) < 246 {
		k = f
		goto c
	}
	goto M
P:
	if j == 0 {
		k = f
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = av
	goto f
d:
	goto P
O:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 45 {
		goto Q
	}
	if i < 0 {
		j = n
		goto d
	}
R:
	j = 1
	goto d
Q:
	if i-1 < 0 {
		j = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - i
	goto R
F:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
	goto G
H:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = 0
	goto j
I:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	W = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), W)), c)
	if base.F64_lt(D, float64(0)) != 0 {
		goto S
	}
	X = D
T:
	o = base.I32_trunc_sat_f64_u(X)
	goto j
S:
	X = base.F64_add(base.F64_ceil(D), W)
	goto T
J:
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto K
k:
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	if aG == 0 {
		B = o
		goto f
	}
	goto b
	goto b
}
func Fn3458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, g, Y, C, Z, q, D, E, F, G, u, H, aa, ab, r, I int32
	var J, ac, ad, ae, K, af, L, ag, ah, k, h, ai, N, aj, ak, al int32
	var am, d, e, an, f, v, w, ao, s, O, l, ap, x, y, P, Q int32
	var i, t, aq, ar, R, j, as, at, au, av, aw, ax, ay, n, az, aA int32
	var aB, S, aC, aD, aE, o, aF, aG, aH, aI, aJ, aK, p, z, aL, aM int32
	var aN, A, aO, T, aP, U, aQ, aR, aS int32
	var c, V, B, W float64
	_, _ = aF, aL
	X = m.G0
	g = X - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = l0 + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + Z
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch D - 7 {
	case 0:
		k = q
		goto g
	default:
		u = D
		H = q
	case 3:
		goto l
	}
m:
	if u == 0 {
		goto n
	}
	r = u
	I = H
o:
	switch r - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if 3 <= uint32(r) {
		goto r
	}
	if r != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if aO == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aP - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4336(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aS + 28
g:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ai) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	N = Fn4449(m, h)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ak&64 != 0 {
		d = N
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = al - 1
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	d = am
i:
	e = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch an - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	default:
	case 8:
		goto A
	case 9:
		goto B
	}
	m.StepsLeft = b - 1
	Fn3454(m, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
l:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		k = F
		goto g
	}
	u = G
	H = F
	goto m
n:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		ab = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
		r = ab
		I = 11252440
		goto o
	}
a:
	m.StepsLeft = b
	return 0
p:
	K = 0
	m.StepsLeft = b - 1
	Fn4551(m, K, 8414674, K)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32))(m, J, C)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	L = 0
	m.StepsLeft = b - 1
	Fn4551(m, L, 8489875, L)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
s:
	d = h
	goto i
f:
	m.StepsLeft = b - 1
	aL = Fn4475(m, d, z)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	z = p
	goto f
A:
	m.StepsLeft = b - 1
	Fn2954(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	p = aJ
	goto e
w:
	p = 1
	goto e
v:
	p = 0
	goto e
d:
	m.StepsLeft = b - 1
	aF = Fn4472(m, d, o)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
u:
	aE = *(*int32)(unsafe.Add(a, _consts[19]))
	o = aE
	goto d
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if av&64 == 0 {
		goto C
	}
D:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto E
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto F
	}
	n = base.I32_trunc_sat_f64_s(c)
j:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aA&64 != 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
B:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	e = au + 8
	goto t
x:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	p = at
	goto e
z:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < v {
		o = f
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v <= 47 {
		goto I
	}
J:
	s = f + 16
	O = g + 12
	l = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	x = base.B2i32(ap == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(s+x))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		j = l
		goto c
	}
	P = w - x
	Q = 10
	if base.B2i32(Q < P)|base.B2i32(P == Q)&base.B2i32(51 <= y) != 0 {
		j = l
		goto c
	}
	i = y - 48
	t = x + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	if w == t {
		goto L
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	R = (ar - 48) & 255
	if 9 < uint32(R) {
		j = l
		goto c
	}
	i = i*10 + R
	t = t + 1
	goto K
I:
	if v != 45 {
		o = f
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ao-58)&255) < 246 {
		o = f
		goto d
	}
	goto J
M:
	if j == 0 {
		o = f
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	z = as
	goto f
c:
	goto M
L:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq == 45 {
		goto N
	}
	if i < 0 {
		j = l
		goto c
	}
O:
	j = 1
	goto c
N:
	if i-1 < 0 {
		j = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - i
	goto O
C:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
	goto D
E:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = 0
	goto j
F:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	V = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), V)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto P
	}
	W = B
Q:
	n = base.I32_trunc_sat_f64_u(W)
	goto j
P:
	W = base.F64_add(base.F64_ceil(B), V)
	goto Q
G:
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto H
k:
	aD = *(*int32)(unsafe.Add(a, _consts[15]))
	if aD == 0 {
		z = n
		goto f
	}
	goto b
	goto b
}
func Fn3459(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, g, W, t, X, q, C, D, E, F, G, H, Y, u, Z, aa int32
	var I, v, J, ab, ac, ad, K, ae, L, af, ag, l, h, ah, N, ai int32
	var aj, ak, al, d, e, am, f, w, x, an, r, O, n, ao, y, z int32
	var P, Q, i, s, ap, aq, R, j, ar, as, at, au, av, aw, ax, o int32
	var ay, az, aA, S, aB, aC, aD, aE, aF, aG, aH, aI, k, aJ, aK, aL int32
	var p, A, aM, aN, aO int32
	var c, T, B, U float64
	_, _ = aJ, aM
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + X
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch C - 7 {
	case 0:
		l = q
		goto g
	default:
		G = q
		H = C
	case 3:
		goto k
	}
l:
	if H == 0 {
		goto m
	}
	u = G
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if Z == 0 {
		goto o
	}
	I = t
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch v - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if 3 <= uint32(v) {
		goto s
	}
	if v != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aO + 28
g:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ah) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	N = Fn4449(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aj&64 != 0 {
		d = N
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ak - 1
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	d = al
h:
	e = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch am {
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
	case 5:
		goto A
	case 6:
		goto B
	default:
	case 9:
		goto C
	case 10:
		goto D
	}
	m.StepsLeft = b - 1
	Fn3454(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = D + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if F == 7 {
		l = E
		goto g
	}
	G = E
	H = F
	goto l
m:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		u = 11252440
		goto n
	}
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	I = 11252440
	goto p
q:
	K = 0
	m.StepsLeft = b - 1
	Fn4551(m, K, 8414674, K)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, J, I)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	L = 0
	m.StepsLeft = b - 1
	Fn4551(m, L, 8489875, L)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
t:
	d = h
	goto h
f:
	m.StepsLeft = b - 1
	aM = Fn4475(m, d, A)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	A = p
	goto f
c:
	m.StepsLeft = b - 1
	aJ = Fn4472(m, d, k)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[19]))
	k = aI
	goto c
C:
	m.StepsLeft = b - 1
	Fn2954(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	p = aG
	goto e
y:
	p = 1
	goto e
x:
	p = 0
	goto e
w:
	aD = *(*int32)(unsafe.Add(a, _consts[19]))
	k = aD
	goto c
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 == 0 {
		goto E
	}
F:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto G
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto H
	}
	o = base.I32_trunc_sat_f64_s(c)
i:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(o)) == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
D:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	e = at + 8
	goto u
z:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	p = as
	goto e
B:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		k = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w <= 47 {
		goto K
	}
L:
	r = f + 16
	O = g + 12
	n = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = base.B2i32(ao == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(r+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = n
		goto d
	}
	P = x - y
	Q = 10
	if base.B2i32(Q < P)|base.B2i32(P == Q)&base.B2i32(51 <= z) != 0 {
		j = n
		goto d
	}
	i = z - 48
	s = y + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	if x == s {
		goto N
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	R = (aq - 48) & 255
	if 9 < uint32(R) {
		j = n
		goto d
	}
	i = i*10 + R
	s = s + 1
	goto M
K:
	if w != 45 {
		k = f
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((an-58)&255) < 246 {
		k = f
		goto c
	}
	goto L
O:
	if j == 0 {
		k = f
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = ar
	goto f
d:
	goto O
N:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ap == 45 {
		goto P
	}
	if i < 0 {
		j = n
		goto d
	}
Q:
	j = 1
	goto d
P:
	if i-1 < 0 {
		j = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - i
	goto Q
E:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto F
G:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = 0
	goto i
H:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	T = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), T)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto R
	}
	U = B
S:
	o = base.I32_trunc_sat_f64_u(U)
	goto i
R:
	U = base.F64_add(base.F64_ceil(B), T)
	goto S
I:
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto J
j:
	aC = *(*int32)(unsafe.Add(a, _consts[15]))
	if aC == 0 {
		A = o
		goto f
	}
	goto b
	goto b
}
func Fn3537(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, c, q, ag, r, G, H, ah, l, I, J, ai, K, d int32
	var aj, f, ak, s, g, al, e, L, N, am, t, an, ao, ap, aq, ar int32
	var u, as, v, at, O, au, av, aw, ax, h, P, ay, az, Q, R, aA int32
	var w, j, x, S, aB, T, y, U, n, o, aC, V, aD, aE, W, z int32
	var X, A, B, Y, aF, aG, C, aH, aI, aJ, i, aK, aL, p, aM, aN int32
	var aO, aP, aQ, Z, aR, aS, aa, aT, D, aU, ab, aV, k, aW, E, F int32
	var aX, ac, aY, aZ, a0 int32
	var a1 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + af
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ag
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if G == 12 {
		goto l
	}
	l = r
	I = G
m:
	switch I - 8 {
	case 0:
		K = l
		goto d
	default:
	case 2:
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn3201(m, l, q, l1, l0)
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
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = aU - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	if ab != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aW != 12 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if ac&65280 == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
f:
	m.StepsLeft = b - 1
	Fn4336(m, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a0 + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ad + ae
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == ak {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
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
	if C == 0 {
		goto q
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aQ != 15 {
		Z = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ai != 8 {
		goto o
	}
	K = J + 8
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	l = H
	I = ah
	goto m
p:
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= s {
		goto r
	}
	if 0 < s {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(P) {
		goto s
	}
	w = h
t:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = *(*int32)(unsafe.Add(a, uint32(x+(S|aB)<<2)))
	if T == -1 {
		goto h
	}
	y = T + x
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U == j {
		A = y
		goto i
	}
	n = y
	o = U
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aC != S) != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != aD {
		goto j
	}
	m.StepsLeft = b - 1
	aE = Fn6131(m, o+16, j+16, V)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		A = n
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W == -1 {
		goto h
	}
	z = W + x
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X != j {
		n = z
		o = X
		goto u
	}
	A = z
i:
	B = A
v:
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto a
r:
	g = s + d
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
	if L&128 == 0 {
		goto w
	}
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if as == 8 {
		goto y
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn2931(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
w:
	N = *(*int32)(unsafe.Add(a, _consts[106]))
	if N == 0 {
		goto B
	}
	t = N
C:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if t == an {
		goto D
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ao&8 == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	ar = Fn2542(m, aq, t)
	a = m.M
	b = m.StepsLeft
	u = ar
k:
	if u != 0 {
		goto a
	}
	goto x
B:
	m.StepsLeft = b - 1
	am = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	t = am
	goto C
D:
	u = 1
	goto k
E:
	u = 0
	goto k
y:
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
z:
	m.StepsLeft = b - 1
	Fn2929(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		goto A
	}
b:
	m.StepsLeft = b
	return 0
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P - 1
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = az
G:
	m.StepsLeft = b - 1
	R = Fn4449(m, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	w = R
	goto t
F:
	Q = h
	goto G
h:
	B = 0
	goto v
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto a
q:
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
	if c == i {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, _consts[15]))
	if aP == 0 {
		Z = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
H:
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
	Fn4605(m, p)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, c, F, ag, p, G, H, ah, q, I, J, ai, K, d int32
	var aj, f, ak, r, g, al, e, L, N, am, s, an, ao, ap, aq, ar int32
	var t, as, u, at, O, au, av, aw, ax, h, P, ay, az, Q, R, aA int32
	var v, j, w, S, aB, T, x, U, l, n, aC, V, aD, aE, W, y int32
	var X, z, A, Y, aF, aG, B, aH, aI, aJ, i, aK, aL, o, aM, aN int32
	var aO, aP, aQ, Z, aR, aa, aS, C, aT, ab, aU, k, aV, D, E, aW int32
	var ac, aX, aY, aZ int32
	var a0 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + af
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ag
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if G == 12 {
		goto l
	}
	q = p
	I = G
m:
	switch I - 8 {
	case 0:
		K = q
		goto d
	default:
	case 2:
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if aS == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(aa)))
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = aT - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	if ab != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aV != 12 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if ac&65280 == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
f:
	m.StepsLeft = b - 1
	Fn4336(m, C)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aZ + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ad + ae
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == ak {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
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
	if B == 0 {
		goto q
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aQ != 15 {
		Z = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ai != 8 {
		goto o
	}
	K = J + 8
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	q = H
	I = ah
	goto m
p:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= r {
		goto r
	}
	if 0 < r {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(P) {
		goto s
	}
	v = h
t:
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = *(*int32)(unsafe.Add(a, uint32(w+(S|aB)<<2)))
	if T == -1 {
		goto h
	}
	x = T + w
	U = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if U == j {
		z = x
		goto i
	}
	l = x
	n = U
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aC != S) != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != aD {
		goto j
	}
	m.StepsLeft = b - 1
	aE = Fn6131(m, n+16, j+16, V)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		z = l
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W == -1 {
		goto h
	}
	y = W + w
	X = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if X != j {
		l = y
		n = X
		goto u
	}
	z = y
i:
	A = z
v:
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
r:
	g = r + d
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
	if L&128 == 0 {
		goto w
	}
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if as == 8 {
		goto y
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn2931(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
w:
	N = *(*int32)(unsafe.Add(a, _consts[106]))
	if N == 0 {
		goto B
	}
	s = N
C:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == an {
		goto D
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ao&8 == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	ar = Fn2542(m, aq, s)
	a = m.M
	b = m.StepsLeft
	t = ar
k:
	if t != 0 {
		goto a
	}
	goto x
B:
	m.StepsLeft = b - 1
	am = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	s = am
	goto C
D:
	t = 1
	goto k
E:
	t = 0
	goto k
y:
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
z:
	m.StepsLeft = b - 1
	Fn2929(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		goto A
	}
b:
	m.StepsLeft = b
	return 0
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P - 1
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = az
G:
	m.StepsLeft = b - 1
	R = Fn4449(m, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	v = R
	goto t
F:
	Q = h
	goto G
h:
	A = 0
	goto v
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto a
q:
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
	if c == i {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, _consts[15]))
	if aP == 0 {
		Z = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
H:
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
	Fn4605(m, o)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3673(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, d, ab, ac, j, ad, u, ae, f, g, v, w, af, ag, k, ah int32
	var x, ai, y, aj, ak, z, A, B, C, D, E, al, am, an, l, ao int32
	var F, ap, G, aq, ar, H, as, at, n, au, I, av, J, aw, ax, K int32
	var h, L, ay, az, aA, c, aB, aC, aD, aE, aF, aG, o, aH, N, aI int32
	var O, aJ, aK, aL, p, aM, aN, P, aO, aP, q, aQ, Q, aR, R, aS int32
	var aT, aU, S, aV, aW, T, r, i, aX, U, aY, aZ, V, W, X, s int32
	var a0, t, a1, a2, e, Y, a3, a4, Z int32
	aa = m.G0
	d = aa - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch ad - 6 {
	case 0:
		f = j
		goto c
	default:
	case 4:
		goto i
	}
j:
	w = 0
	m.StepsLeft = b - 1
	Fn4551(m, w, 8472805, w)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ah == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ai - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = a4
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return Z
d:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+60))
	m.StepsLeft = b - 1
	c = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, d+12, ay, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL != 2 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&1 != 0 {
		goto m
	}
	P = p
n:
	if P != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2975(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
e:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aQ == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aR - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aU&16 != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + 1
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = aW
	r = 2097928
p:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = i + aX + 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY != 1 {
		goto q
	}
	X = U
r:
	s = X << 4
	a0 = *(*int32)(unsafe.Add(a, _consts[103]))
	t = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(a0-t) < uint32(s) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = t + s
	e = t
	Y = r
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	Z = l1 + 28
	goto k
g:
	if D != 0 {
		H = E
		goto h
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	if am == 0 {
		H = 11252440
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ao == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ap - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
u:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = 8
	B = z + A
	C = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if C == A {
		K = B
		goto d
	}
	D = C
	E = B
	goto g
c:
	g = l0 + ab
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch v - 8 {
	case 0:
		K = g
		goto d
	default:
		D = v
		E = g
		goto g
	case 2:
		goto u
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if ae != 6 {
		goto j
	}
	f = u + 8
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn3663(m, H, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if au == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	J = av - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
l:
	aC = *(*int32)(unsafe.Add(a, _consts[15]))
	if aC == 0 {
		goto v
	}
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aH == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aI - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
v:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn2950(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto w
m:
	aM = *(*int32)(unsafe.Add(a, _consts[111]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+p)))
	P = aN
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	T = L
	r = 0
	goto p
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(V) < uint32(i) {
		goto x
	}
	W = i
y:
	X = aZ + U - W
	goto r
x:
	W = V
	goto y
s:
	m.StepsLeft = b - 1
	a1 = Fn2920(m, s)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = a1
	Y = r | 262144
	goto t
}
func Fn3697(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, n, au, w, av, q, aw, O, P, ax, x, ay, az, aA, aB, aC int32
	var Q, f, i, aD, c, y, z, aE, r, R, o, aF, A, B, S, T int32
	var j, s, aG, aH, U, k, aI, V, p, aJ, aK, aL, W, aM, X, aN int32
	var Y, Z, t, aO, aP, C, aQ, aR, aS, aT, aa, aU, aV, D, E, aW int32
	var ab, F, ac, u, v, aX, ad, aY, aZ, ae, G, af, H, ag, h, ah int32
	var a0, I, ai, a1, a2, d, a3, a4, a5, aj, ak, J, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, g, e, bh, K, bi, al, bj, am, bk int32
	var bl, bm, L, bn, an, bo, ao, bp, bq, br, bs, ap, bt, aq, ar, bu int32
	var bv, bw, l int32
	var N, bx, as float64
	_ = aU
	at = m.G0
	n = at - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch aw - 7 {
	case 0:
		Q = q
		goto k
	default:
		x = q
	case 3:
		goto r
	}
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ay&1 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aB = Fn3693(m, x, w, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	e = aB
a:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if bi == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bj - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4336(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
l:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = l0 + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if bn == 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bo - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4336(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
m:
	br = *(*int32)(unsafe.Add(a, _consts[15]))
	if br != 0 {
		goto u
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap != 18 {
		goto v
	}
	if e != 0 {
		l = l1 + 56
		goto e
	}
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bu != 1 {
		l = ar
		goto e
	}
	m.StepsLeft = b - 1
	bv = Fn2986(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	l = bv
e:
	m.G0 = n + 16
	m.StepsLeft = b
	return l
k:
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = w
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch aD - 4 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	case 6:
		goto A
	}
	m.StepsLeft = b - 1
	aR = Fn3691(m, f, i, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, _consts[15]))
	if aT == 0 {
		h = aR
		goto h
	}
	e = 0
	goto a
r:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	P = O + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if ax == 7 {
		Q = P
		goto k
	}
	x = P
	goto s
t:
	m.StepsLeft = b - 1
	az = Fn3692(m, x, w, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		e = az
		goto a
	}
b:
	m.StepsLeft = b
	return 0
h:
	ah = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a0&ah == 0 {
		goto B
	}
	if h == 0 {
		e = ah
		goto a
	}
	d = h
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch a3 - 3 {
	case 0:
		goto f
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	default:
	}
K:
	g = 0
c:
	e = g ^ 1
	goto a
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa == 0 {
		goto L
	}
	D = aa
M:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(E+(aW|D)<<2)))
	if ab == -1 {
		goto n
	}
	F = ab + E
	ac = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ac == c {
		H = F
		goto o
	}
	u = F
	v = ac
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aX != D) != 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != aY {
		goto p
	}
	m.StepsLeft = b - 1
	aZ = Fn6131(m, v+16, c+16, ad)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		H = u
		goto o
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ae == -1 {
		goto n
	}
	G = ae + E
	af = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if af != c {
		u = G
		v = af
		goto N
	}
	H = G
o:
	ag = H
O:
	h = ag
	goto h
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	i = aQ + 8
	goto x
q:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aJ&4 != 0 {
		goto P
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = X + (aN|p)<<2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == -1 {
		goto i
	}
	t = Z + X
	aO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if p == aO {
		goto R
	}
S:
	Y = t + 12
	goto Q
y:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
	p = V
	goto q
z:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y <= 47 {
		goto T
	}
U:
	r = c + 16
	R = n + 12
	o = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	A = base.B2i32(aF == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(r+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		k = o
		goto d
	}
	S = z - A
	T = 10
	if base.B2i32(T < S)|base.B2i32(S == T)&base.B2i32(51 <= B) != 0 {
		k = o
		goto d
	}
	j = B - 48
	s = A + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	if z == s {
		goto W
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	U = (aH - 48) & 255
	if 9 < uint32(U) {
		k = o
		goto d
	}
	j = j*10 + U
	s = s + 1
	goto V
T:
	if y != 45 {
		goto g
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((aE-58)&255) < 246 {
		goto g
	}
	goto U
X:
	if k == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = aI
	goto q
d:
	goto X
W:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aG == 45 {
		goto Y
	}
	if j < 0 {
		k = o
		goto d
	}
Z:
	k = 1
	goto d
Y:
	if j-1 < 0 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0 - j
	goto Z
aa:
	h = C
	goto h
j:
	goto aa
i:
	C = 0
	goto j
P:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aK) <= uint32(p) {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = aL + p<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aM != 0 {
		C = W
		goto j
	}
	goto i
R:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aP == 0 {
		C = t
		goto j
	}
	goto S
L:
	m.StepsLeft = b - 1
	aU = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aV
	goto M
n:
	ag = 0
	goto O
B:
	I = 0
	if h == I {
		e = I
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ai) < 2 {
		e = I
		goto a
	}
	if ai != 10 {
		e = 1
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	e = base.B2i32(a2 != 1)
	goto a
ab:
	g = 1
	goto c
f:
	goto ab
J:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	d = bg + 8
	goto C
I:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	g = base.B2i32(bf != 0)
	goto c
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if bb == 50 {
		goto f
	}
	m.StepsLeft = b - 1
	bc = Fn4376(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	g = bc
	goto c
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	g = base.B2i32(a8 != 0)
	goto c
F:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if 1 < uint32(ak) {
		goto f
	}
	J = 0
	if ak == J {
		g = J
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if a6 == 48 {
		g = J
		goto c
	}
	goto f
E:
	N = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(N, N) != 0 {
		goto ac
	}
	as = N
ad:
	if base.F64_ne(as, float64(0)) != 0 {
		goto f
	}
	goto K
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	g = base.B2i32(a4 != 0)
	goto c
ac:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	bx = *(*float64)(unsafe.Add(a, uint32(d)))
	as = bx
	goto ad
u:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = bs
	goto e
ae:
	if e == 0 {
		l = l1 + 56
		goto e
	}
	goto w
v:
	if ap == 34 {
		goto ae
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto af
	}
	aq = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+bt)+8)) = aq
	l = l1 + 28
	goto e
af:
	aq = 3
	goto ag
}
func Fn3698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, n, ar, w, as, q, at, N, O, au, x, av, aw, ax, ay, az int32
	var P, f, i, aA, c, y, z, aB, r, Q, o, aC, A, B, R, S int32
	var j, s, aD, aE, T, k, aF, U, p, aG, aH, aI, V, aJ, W, aK int32
	var X, Y, t, aL, aM, C, aN, aO, aP, aQ, Z, aR, aS, D, E, aT int32
	var aa, F, ab, u, v, aU, ac, aV, aW, ad, G, ae, H, af, h, ag int32
	var aX, I, ah, aY, aZ, d, a0, a1, a2, ai, aj, J, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, g, e, be, K, bf, ak, bg, al, bh int32
	var bi, bj, bk, am, bl, an, ao, bm, bn, bo, l int32
	var L, bp, ap float64
	_ = aR
	aq = m.G0
	n = aq - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch at - 7 {
	case 0:
		P = q
		goto k
	default:
		x = q
	case 3:
		goto q
	}
r:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if av&1 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ay = Fn3693(m, x, w, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	e = ay
a:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if bf == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	bg = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bg - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4336(m, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
l:
	bj = *(*int32)(unsafe.Add(a, _consts[15]))
	if bj != 0 {
		goto t
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am != 18 {
		goto u
	}
	if e != 0 {
		l = l1 + 56
		goto e
	}
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bm != 1 {
		l = ao
		goto e
	}
	m.StepsLeft = b - 1
	bn = Fn2986(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	l = bn
e:
	m.G0 = n + 16
	m.StepsLeft = b
	return l
k:
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	i = w
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch aA - 4 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	case 6:
		goto z
	}
	m.StepsLeft = b - 1
	aO = Fn3691(m, f, i, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[15]))
	if aQ == 0 {
		h = aO
		goto h
	}
	e = 0
	goto a
q:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	O = N + 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if au == 7 {
		P = O
		goto k
	}
	x = O
	goto r
s:
	m.StepsLeft = b - 1
	aw = Fn3692(m, x, w, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		e = aw
		goto a
	}
c:
	m.StepsLeft = b
	return 0
h:
	ag = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aX&ag == 0 {
		goto A
	}
	if h == 0 {
		e = ag
		goto a
	}
	d = h
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch a0 - 3 {
	case 0:
		goto f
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
	case 6:
		goto H
	case 7:
		goto I
	default:
	}
J:
	g = 0
b:
	e = g ^ 1
	goto a
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z == 0 {
		goto K
	}
	D = Z
L:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E+(aT|D)<<2)))
	if aa == -1 {
		goto m
	}
	F = aa + E
	ab = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ab == c {
		H = F
		goto n
	}
	u = F
	v = ab
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aU != D) != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac != aV {
		goto o
	}
	m.StepsLeft = b - 1
	aW = Fn6131(m, v+16, c+16, ac)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		H = u
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ad == -1 {
		goto m
	}
	G = ad + E
	ae = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ae != c {
		u = G
		v = ae
		goto M
	}
	H = G
n:
	af = H
N:
	h = af
	goto h
z:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	i = aN + 8
	goto w
p:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aG&4 != 0 {
		goto O
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = W + (aK|p)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == -1 {
		goto i
	}
	t = Y + W
	aL = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if p == aL {
		goto Q
	}
R:
	X = t + 12
	goto P
x:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = U
	p = U
	goto p
y:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y <= 47 {
		goto S
	}
T:
	r = c + 16
	Q = n + 12
	o = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	A = base.B2i32(aC == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(r+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		k = o
		goto d
	}
	R = z - A
	S = 10
	if base.B2i32(S < R)|base.B2i32(R == S)&base.B2i32(51 <= B) != 0 {
		k = o
		goto d
	}
	j = B - 48
	s = A + 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	if z == s {
		goto V
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	T = (aE - 48) & 255
	if 9 < uint32(T) {
		k = o
		goto d
	}
	j = j*10 + T
	s = s + 1
	goto U
S:
	if y != 45 {
		goto g
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((aB-58)&255) < 246 {
		goto g
	}
	goto T
W:
	if k == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = aF
	goto p
d:
	goto W
V:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aD == 45 {
		goto X
	}
	if j < 0 {
		k = o
		goto d
	}
Y:
	k = 1
	goto d
X:
	if j-1 < 0 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0 - j
	goto Y
Z:
	h = C
	goto h
j:
	goto Z
i:
	C = 0
	goto j
O:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aH) <= uint32(p) {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = aI + p<<4
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aJ != 0 {
		C = V
		goto j
	}
	goto i
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aM == 0 {
		C = t
		goto j
	}
	goto R
K:
	m.StepsLeft = b - 1
	aR = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aS
	goto L
m:
	af = 0
	goto N
A:
	I = 0
	if h == I {
		e = I
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ah) < 2 {
		e = I
		goto a
	}
	if ah != 10 {
		e = 1
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	e = base.B2i32(aZ != 1)
	goto a
aa:
	g = 1
	goto b
f:
	goto aa
I:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	d = bd + 8
	goto B
H:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	g = base.B2i32(bc != 0)
	goto b
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if a8 == 50 {
		goto f
	}
	m.StepsLeft = b - 1
	a9 = Fn4376(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	g = a9
	goto b
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	g = base.B2i32(a5 != 0)
	goto b
E:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if 1 < uint32(aj) {
		goto f
	}
	J = 0
	if aj == J {
		g = J
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if a3 == 48 {
		g = J
		goto b
	}
	goto f
D:
	L = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(L, L) != 0 {
		goto ab
	}
	ap = L
ac:
	if base.F64_ne(ap, float64(0)) != 0 {
		goto f
	}
	goto J
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	g = base.B2i32(a1 != 0)
	goto b
ab:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	bp = *(*float64)(unsafe.Add(a, uint32(d)))
	ap = bp
	goto ac
t:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = bk
	goto e
ad:
	if e == 0 {
		l = l1 + 56
		goto e
	}
	goto v
u:
	if am == 34 {
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto ae
	}
	an = 2
af:
	*(*int32)(unsafe.Add(a, uint32(l0+bl)+8)) = an
	l = l1 + 28
	goto e
ae:
	an = 3
	goto af
}
func Fn3730(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aE, z, R, S, aF, c, A, T, B, aG, U, aH, h, V, n int32
	var i, aI, W, aJ, aK, C, aL, X, aM, Y, d, l, D, aN, Z, E int32
	var aa, aO, j, aP, aQ, aR, aS, aT, aU, o, aV, aW, ab, aX, ac, ad int32
	var aY, ae, aZ, e, a0, p, a1, af, ag, F, G, ah, ai, a2, a3, aj int32
	var q, ak, r, al, s, a4, a5, am, a6, an, ao, a7, ap, a8, f, a9 int32
	var t, ba, aq, ar, H, I, as, at, bb, bc, au, u, av, v, aw, J int32
	var bd, be, bf, bg, k, K, bh, bi, L, bj, bk, bl, N, g, bm, w int32
	var bn, ax, ay, O, P, az, aA, bo, bp, aB, x, aC, y, aD, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = l0 + aE
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if R == 12 {
		goto r
	}
	c = z
	A = R
s:
	T = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	B = T - 8
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if A&255 == 10 {
		goto t
	}
	h = c
	V = A
u:
	if int32(uint32(aG)>>(uint(V)%32))&1 != 0 {
		goto v
	}
	n = 0
	if h == c {
		Y = n
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+5)))
	if aI&16 != 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W == 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W - 1
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if X&65280 == 0 {
		d = c
		l = n
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aM + 1
	d = c
	l = n
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	if D&29360128 == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aN != 8 {
		goto c
	}
	Z = T - 12
	if D&4194304 != 0 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if a4&32 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	ap = Fn4122(m, s, 388)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if ap == 0 {
		goto c
	}
	f = ap
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if t == f {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ba&1 != 0 {
		goto A
	}
	au = t
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = base.B2i32(u == f)
	if u == f {
		v = av
		goto f
	}
	if u != 0 {
		au = u
		goto B
	}
	v = av
f:
	aw = v
C:
	if aw != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if J&4096 != 0 {
		goto D
	}
E:
	if J&32768 == 0 {
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bf != 8 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, _consts[107]))
	k = bg
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bh == 8 {
		goto G
	}
	if K != 0 {
		N = K
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L != 0 {
		goto H
	}
I:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k = bl
	goto F
r:
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	c = S
	A = aF
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	h = U + 8
	V = aH
	goto u
v:
	m.StepsLeft = b
	return l1 + 28
l:
	d = h
	l = Y
	goto e
w:
	Y = i
	goto l
x:
	bD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c))) = bD
	m.StepsLeft = b - 1
	Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		d = c
		l = n
		goto e
	}
b:
	m.StepsLeft = b
	return 0
h:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn2935(m, bA, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bC
a:
	m.StepsLeft = b
	return l1 + 28
J:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	m.StepsLeft = b - 1
	by = Fn2934(m, E, bx)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by == 0 {
		goto h
	}
	goto a
y:
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	if D&524288 != 0 {
		goto J
	}
	aa = E + 4
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	j = aa
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aa+aO<<3) <= uint32(j) {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if aP&8 != 0 {
		goto L
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aV&32 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	ae = Fn4122(m, o, 388)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if ae == 0 {
		goto i
	}
	e = ae
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if p == e {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a1&1 != 0 {
		goto N
	}
	aj = p
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(q == e)
	if q == e {
		r = ak
		goto j
	}
	if q != 0 {
		aj = q
		goto O
	}
	r = ak
j:
	al = r
P:
	if al != 0 {
		goto a
	}
i:
	j = j + 8
	goto K
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	m.StepsLeft = b - 1
	aT = Fn2934(m, aQ, aS)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT == 0 {
		goto i
	}
	goto a
M:
	aW = *(*int32)(unsafe.Add(a, _consts[114]))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(int32(uint32(ab-1)>>2)) < uint32(aW) {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	ad = Fn4115(m, o, 0, 128)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if ad != 0 {
		e = ad
		goto o
	}
	goto i
Q:
	aX = *(*int32)(unsafe.Add(a, _consts[111]))
	ac = *(*int32)(unsafe.Add(a, uint32(aX+ab)))
	if ac != 0 {
		e = ac
		goto o
	}
	goto R
N:
	af = *(*int32)(unsafe.Add(a, uint32(p)+268))
	if af == 0 {
		goto S
	}
	ag = af + 1
	F = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = ag - 1
	ah = 0
	ai = base.B2i32(G != ah)
	if G == ah {
		r = ai
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+284))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+F)))
	if a3 != e {
		ag = G
		F = F + 4
		goto T
	}
	r = ai
	goto j
S:
	al = 0
	goto P
z:
	a5 = *(*int32)(unsafe.Add(a, _consts[114]))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(int32(uint32(am-1)>>2)) < uint32(a5) {
		goto U
	}
V:
	m.StepsLeft = b - 1
	ao = Fn4115(m, s, 0, 128)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if ao != 0 {
		f = ao
		goto m
	}
	goto c
U:
	a6 = *(*int32)(unsafe.Add(a, _consts[111]))
	an = *(*int32)(unsafe.Add(a, uint32(a6+am)))
	if an != 0 {
		f = an
		goto m
	}
	goto V
A:
	aq = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if aq == 0 {
		goto W
	}
	ar = aq + 1
	H = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ar - 1
	as = 0
	at = base.B2i32(I != as)
	if I == as {
		v = at
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+284))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+H)))
	if bc != f {
		ar = I
		H = H + 4
		goto X
	}
	v = at
	goto f
W:
	aw = 0
	goto C
D:
	m.StepsLeft = b - 1
	bd = Fn2892(m, d)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd != 0 {
		goto a
	}
	goto E
d:
	if l != 0 {
		goto Y
	}
p:
	br = *(*int32)(unsafe.Add(a, _consts[107]))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	m.StepsLeft = b - 1
	bu = Fn2923(m, J, d, int32(uint32(bt)>>31))
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if bu != 0 {
		goto a
	}
	goto h
q:
	if g == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if w == g {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bn&1 != 0 {
		goto Z
	}
	aB = w
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = base.B2i32(x == g)
	if x == g {
		y = aC
		goto k
	}
	if x != 0 {
		aB = x
		goto aa
	}
	y = aC
k:
	aD = y
ab:
	if aD != 0 {
		goto a
	}
	goto d
n:
	g = 0
	goto q
ac:
	g = N
	goto q
g:
	goto ac
G:
	bi = *(*int32)(unsafe.Add(a, uint32(K)+16))
	N = bi
	goto g
H:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bj != 1 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bk != 0 {
		N = 0
		goto g
	}
	goto I
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(w)+268))
	if ax == 0 {
		goto ad
	}
	ay = ax + 1
	O = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = ay - 1
	az = 0
	aA = base.B2i32(P != az)
	if P == az {
		y = aA
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)+284))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+O)))
	if bp != g {
		ay = P
		O = O + 4
		goto ae
	}
	y = aA
	goto k
ad:
	aD = 0
	goto ab
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if bq != 0 {
		goto h
	}
	goto p
	goto p
}
func Fn3732(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aC, d, O, P, o, aD, Q, R, aE, h, S, T, aF, aG, aH int32
	var i, aI, U, aJ, aK, A, aL, V, aM, W, c, j, B, aN, X, C int32
	var Y, aO, k, aP, aQ, aR, aS, aT, aU, p, aV, aW, Z, aX, aa, ab int32
	var aY, ac, aZ, e, a0, q, a1, ad, ae, D, E, af, ag, a2, a3, ah int32
	var r, ai, s, aj, t, a4, a5, ak, a6, al, am, a7, an, a8, f, a9 int32
	var u, ba, ao, ap, F, G, aq, ar, bb, bc, as, v, at, w, au, H int32
	var bd, be, bf, bg, l, I, bh, bi, J, bj, bk, bl, K, g, bm, x int32
	var bn, av, aw, L, N, ax, ay, bo, bp, az, y, aA, z, aB, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD int64
	n = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + aC
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+28))
	o = P - 8
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Q == 10 {
		goto s
	}
	h = d
	S = Q
t:
	T = S & 255
	if int32(uint32(aD)>>(uint(T)%32))&1 != 0 {
		goto a
	}
	if T == 0 {
		goto u
	}
	if h == d {
		W = n
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(O)+5)))
	if aI&16 != 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U == 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U - 1
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if V&65280 == 0 {
		c = d
		j = n
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aM + 1
	c = d
	j = n
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B&29360128 == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aN != 8 {
		goto c
	}
	X = P - 12
	if B&4194304 != 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(X)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a4&32 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	an = Fn4122(m, t, 388)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if an == 0 {
		goto c
	}
	f = an
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if u == f {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ba&1 != 0 {
		goto z
	}
	as = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = base.B2i32(v == f)
	if v == f {
		w = at
		goto f
	}
	if v != 0 {
		as = v
		goto A
	}
	w = at
f:
	au = w
B:
	if au != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H&4096 != 0 {
		goto C
	}
D:
	if H&32768 == 0 {
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bf != 8 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, _consts[107]))
	l = bg
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if bh == 8 {
		goto F
	}
	if I != 0 {
		K = I
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J != 0 {
		goto G
	}
H:
	bl = *(*int32)(unsafe.Add(a, uint32(l)+32))
	l = bl
	goto E
a:
	m.StepsLeft = b
	return l1 + 28
s:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	h = R + 8
	S = aE
	goto t
o:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bC
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	if aG != 0 {
		goto o
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aH&2 == 0 {
		goto I
	}
	goto a
b:
	m.StepsLeft = b
	return 0
I:
	c = 11252440
	j = n
	goto d
l:
	c = h
	j = W
	goto d
v:
	W = i
	goto l
w:
	bD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d))) = bD
	m.StepsLeft = b - 1
	Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	c = d
	j = n
	goto d
h:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn2935(m, bA, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	goto o
J:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	m.StepsLeft = b - 1
	by = Fn2934(m, C, bx)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by == 0 {
		goto h
	}
	goto a
x:
	C = *(*int32)(unsafe.Add(a, uint32(X)))
	if B&524288 != 0 {
		goto J
	}
	Y = C + 4
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	k = Y
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Y+aO<<3) <= uint32(k) {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	if aP&8 != 0 {
		goto L
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aV&32 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	ac = Fn4122(m, p, 388)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if ac == 0 {
		goto i
	}
	e = ac
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if q == e {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a1&1 != 0 {
		goto N
	}
	ah = q
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(r == e)
	if r == e {
		s = ai
		goto j
	}
	if r != 0 {
		ah = r
		goto O
	}
	s = ai
j:
	aj = s
P:
	if aj != 0 {
		goto a
	}
i:
	k = k + 8
	goto K
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	m.StepsLeft = b - 1
	aT = Fn2934(m, aQ, aS)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT == 0 {
		goto i
	}
	goto a
M:
	aW = *(*int32)(unsafe.Add(a, _consts[114]))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(int32(uint32(Z-1)>>2)) < uint32(aW) {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	ab = Fn4115(m, p, 0, 128)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if ab != 0 {
		e = ab
		goto p
	}
	goto i
Q:
	aX = *(*int32)(unsafe.Add(a, _consts[111]))
	aa = *(*int32)(unsafe.Add(a, uint32(aX+Z)))
	if aa != 0 {
		e = aa
		goto p
	}
	goto R
N:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+268))
	if ad == 0 {
		goto S
	}
	ae = ad + 1
	D = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = ae - 1
	af = 0
	ag = base.B2i32(E != af)
	if E == af {
		s = ag
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+284))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+D)))
	if a3 != e {
		ae = E
		D = D + 4
		goto T
	}
	s = ag
	goto j
S:
	aj = 0
	goto P
y:
	a5 = *(*int32)(unsafe.Add(a, _consts[114]))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(ak-1)>>2)) < uint32(a5) {
		goto U
	}
V:
	m.StepsLeft = b - 1
	am = Fn4115(m, t, 0, 128)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if am != 0 {
		f = am
		goto m
	}
	goto c
U:
	a6 = *(*int32)(unsafe.Add(a, _consts[111]))
	al = *(*int32)(unsafe.Add(a, uint32(a6+ak)))
	if al != 0 {
		f = al
		goto m
	}
	goto V
z:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+268))
	if ao == 0 {
		goto W
	}
	ap = ao + 1
	F = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = ap - 1
	aq = 0
	ar = base.B2i32(G != aq)
	if G == aq {
		w = ar
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)+284))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+F)))
	if bc != f {
		ap = G
		F = F + 4
		goto X
	}
	w = ar
	goto f
W:
	au = 0
	goto B
C:
	m.StepsLeft = b - 1
	bd = Fn2892(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd != 0 {
		goto a
	}
	goto D
e:
	if j != 0 {
		goto Y
	}
q:
	br = *(*int32)(unsafe.Add(a, _consts[107]))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	m.StepsLeft = b - 1
	bu = Fn2923(m, H, c, int32(uint32(bt)>>31))
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if bu != 0 {
		goto a
	}
	goto h
r:
	if g == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if x == g {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bn&1 != 0 {
		goto Z
	}
	az = x
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = base.B2i32(y == g)
	if y == g {
		z = aA
		goto k
	}
	if y != 0 {
		az = y
		goto aa
	}
	z = aA
k:
	aB = z
ab:
	if aB != 0 {
		goto a
	}
	goto e
n:
	g = 0
	goto r
ac:
	g = K
	goto r
g:
	goto ac
F:
	bi = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = bi
	goto g
G:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bj != 1 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bk != 0 {
		K = 0
		goto g
	}
	goto H
Z:
	av = *(*int32)(unsafe.Add(a, uint32(x)+268))
	if av == 0 {
		goto ad
	}
	aw = av + 1
	L = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = aw - 1
	ax = 0
	ay = base.B2i32(N != ax)
	if N == ax {
		z = ay
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)+284))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+L)))
	if bp != g {
		aw = N
		L = L + 4
		goto ae
	}
	z = ay
	goto k
ad:
	aB = 0
	goto ab
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bq != 0 {
		goto h
	}
	goto q
	goto q
}
func Fn3734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, j, L, c, N, O, e, P, f, u, Q, o, R, S, T, p int32
	var U, V, W, k, X, Y, Z, aa, ab, ac, ad, g, ae, h, i, v int32
	var af, ag, ah, w, ai, aj, ak, al, l, am, an, x, ao, ap, aq, ar int32
	var y, as, at, au, av, aw, ax, ay, az, aA, aB, q, aC, z, aD, A int32
	var aE, aF, aG, B, aH, C, D, aI, E, r, aJ, aK, aL, aM, F, n int32
	var aN, aO, G, aP, aQ, s, aR, H, aS, I, aT, aU, aV, J, aW, t int32
	var aX, aY, aZ, d int32
	var a0, a1 int64
	_ = aa
	K = m.G0
	j = K - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch N - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 10 {
		goto m
	}
	E = c
	r = C
n:
	switch r {
	case 0:
		F = 8464064
		goto e
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	aM = Fn2802(m, r)
	a = m.M
	b = m.StepsLeft
	n = aM
d:
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8457563, j)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = G
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aP)+12)) = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aR == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aS - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	aV = *(*int32)(unsafe.Add(a, _consts[15]))
	if aV != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aW != 1 {
		d = J
		goto b
	}
	t = J
g:
	m.StepsLeft = b - 1
	aX = Fn2986(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = aX
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aZ
	goto b
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+252))
	if Y == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	az = Fn3471(m, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aC == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aD - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	if aG != 0 {
		goto c
	}
	if az != 0 {
		goto s
	}
	d = l1 + 28
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	u = l0 + O
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 778
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(Q) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	o = Fn4449(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 != 0 {
		p = o
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T - 1
	p = o
i:
	m.StepsLeft = b - 1
	U = Fn4445(m, p, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+W)+12)) = U
		d = l1 + 28
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	p = f
	goto i
r:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1073741824 <= uint32(Z) {
		goto u
	}
	g = k
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + ae
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	i = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if i == 0 {
		l = g
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(v) < 2 {
		l = g
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if af&64 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v - 1
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	w = ah
x:
	m.StepsLeft = b - 1
	ai = Fn4449(m, w)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = ai
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	l = al
j:
	am = *(*int32)(unsafe.Add(a, uint32(l)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+56))
	m.StepsLeft = b - 1
	x = m.T0[an].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if ap != 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+12)) = -1
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
	if ar != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if as == 1 {
		t = y
		goto g
	}
	d = y
	goto b
y:
	m.StepsLeft = b - 1
	av = Fn4445(m, x, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+12)) = av
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ay + 28
	goto b
z:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at&6 == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+au)+8)) = 0
	goto c
u:
	m.StepsLeft = b - 1
	aa = Fn75(m, k)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	if ac != 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	g = ad
	goto v
w:
	w = i
	goto x
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aH == 1 {
		t = B
		goto g
	}
	d = B
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	r = aI
	goto n
e:
	n = F
	goto d
p:
	F = 8477836
	goto e
o:
	n = 8481809
	goto d
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	n = aL + 16
	goto d
}
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, al, f, am, r, an, ao, ap, F, aq, G, ar, H, I, n, as int32
	var at, h, s, au, av, aw, J, ax, K, ay, L, N, o, az, aA, i int32
	var O, P, aB, Q, R, aC, t, u, S, v, aD, T, U, aE, k, V int32
	var w, aF, g, aG, j, aH, W, X, aI, aJ, aK, aL, d, aM, aN, aO int32
	var aP, aQ, aR, p, aS, aT, Y, aU, Z, aV, aa, aW, aX, aY, x, aZ int32
	var a0, a1, a2, a3, a4, y, a5, a6, ab, ac, a7, e, ad, z, ae, A int32
	var a8, a9, af, ba, bb, B, bc, ag, bd, ah, ai, aj, C, be, l, D int32
	var bf, q, ak, bg, c int32
	E = 0
	al = m.G0
	f = al - 16
	m.G0 = f
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if am == 2 {
		goto i
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn4551(m, ak, 8414007, ak)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c = E
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
i:
	r = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if an&4 != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = G + (ar|r)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto c
	}
	n = I + G
	as = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if r == as {
		goto l
	}
m:
	H = n + 12
	goto k
n:
	s = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if au&4 != 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = K + (ay|s)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == -1 {
		goto d
	}
	o = N + K
	az = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if s == az {
		goto q
	}
r:
	L = o + 12
	goto p
e:
	goto n
c:
	h = 0
	goto e
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ao) <= uint32(r) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = ap + 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if aq != 0 {
		h = F
		goto e
	}
	goto c
l:
	at = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if at == 0 {
		h = n
		goto e
	}
	goto m
s:
	if i != 0 {
		goto t
	}
	O = 0
u:
	if O == 0 {
		goto v
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Q == 10 {
		goto w
	}
	t = Q
	u = h
x:
	S = t & 255
	if base.B2i32(S == 6)|base.B2i32(S == 8) == 0 {
		goto y
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if T == 10 {
		goto z
	}
	k = i
	V = T
A:
	if V&255 != 6 {
		goto B
	}
	if t&255 == 6 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+60))
	m.StepsLeft = b - 1
	x = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, f+12, aW, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if x == 0 {
		goto D
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if a5&16 != 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
	ab = 35652360
	ac = f + 12
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	e = x
	ad = a7
	z = ab
G:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ae != 2 {
		B = ae
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if A&1 != 0 {
		goto H
	}
	af = A
I:
	if af != 0 {
		B = 2
		goto g
	}
	m.StepsLeft = b - 1
	Fn2975(m, e)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = bb
g:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ag = l1 + bc + 3
	if B&255 != 1 {
		goto J
	}
	aj = ag
K:
	C = aj << 4
	be = *(*int32)(unsafe.Add(a, _consts[103]))
	l = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(be-l) < uint32(C) {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = l + C
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = z
	q = l
M:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	c = q
	goto b
f:
	goto s
d:
	i = 0
	goto f
o:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(av) <= uint32(s) {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = aw + 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ax != 0 {
		i = J
		goto f
	}
	goto d
q:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aA == 0 {
		i = o
		goto f
	}
	goto r
t:
	O = h
	goto u
v:
	P = 0
	m.StepsLeft = b - 1
	Fn4551(m, P, 8554619, P)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		c = E
		goto b
	}
a:
	m.StepsLeft = b
	return 0
w:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	t = aC
	u = R + 8
	goto x
y:
	v = 0
	m.StepsLeft = b - 1
	Fn4551(m, v, 8408797, v)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = v
	goto b
z:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	k = U + 8
	V = aE
	goto A
B:
	w = 0
	m.StepsLeft = b - 1
	Fn4551(m, w, 8496452, w)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = w
	goto b
C:
	g = 0
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	j = Fn4125(m, aG, g, 512)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if j == 0 {
		c = g
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+256))
	if X != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	aK = Fn2578(m, j, W, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = aK
O:
	if d == 0 {
		goto P
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aP&16 != 0 {
		e = d
		ad = j
		z = 33554432
		goto G
	}
	m.StepsLeft = b - 1
	Fn2951(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aR&4 == 0 {
		c = g
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aS&64 != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = aT - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, p)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	if d == 11253396 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = g
	goto b
N:
	m.StepsLeft = b - 1
	aI = m.T0[X].(func(*base.Module, int32, int32) int32)(m, j, W)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto O
P:
	aM = *(*int32)(unsafe.Add(a, _consts[15]))
	if aM != 0 {
		c = g
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn2950(m, j, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = g
	goto b
Q:
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = Z
	*(*int32)(unsafe.Add(a, _consts[116])) = Z
	c = g
	goto b
D:
	a0 = *(*int32)(unsafe.Add(a, _consts[15]))
	if a0 == 0 {
		goto R
	}
S:
	c = 0
	goto b
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn2950(m, a2, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto S
E:
	ab = 33554432
	ac = y + 16
	goto F
H:
	a8 = *(*int32)(unsafe.Add(a, _consts[111]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+A)))
	af = a9
	goto I
J:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ah) < uint32(l1) {
		goto T
	}
	ai = l1
U:
	aj = bd + ag - ai
	goto K
T:
	ai = ah
	goto U
L:
	m.StepsLeft = b - 1
	D = Fn2920(m, C)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = z | 262144
	q = D
	goto M
}
func Fn3751(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, e, c, d, ae, n, af, ag, v, w, ah, ai, x, aj, ak, al int32
	var y, g, am, o, k, h, an, ao, z, ap, aq, A, p, B, ar, C int32
	var i, D, E, F, G, H, I, J, K, L, as, at, N, q, O, P int32
	var r, au, av, Q, aw, ax, ay, az, aA, R, j, S, aB, T, aC, U int32
	var aD, aE, V, s, aF, aG, aH, W, t, aI, aJ, aK, aL, f, aM, X int32
	var aN, Y, aO, Z, aP, aa, ab, aQ, aR, u, aS, ac, l int32
	var aT int64
	_ = aH
	ad = m.G0
	e = ad - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&536872960 == 0 {
		goto d
	}
	if n&2048 != 0 {
		goto i
	}
	v = n
j:
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	if w|base.B2i32(v&536870912 == 0) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2942(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[15]))
	x = ai
l:
	if x == 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
o:
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if R != 0 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if s&134479872 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = c
e:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aL == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	X = aM - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Y == 26 {
		goto t
	}
	aa = f
	ab = Y
u:
	if ab&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, aa)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	aR = *(*int32)(unsafe.Add(a, _consts[15]))
	if aR != 0 {
		goto v
	}
	l = l1 + 28
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
d:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if al == 2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[107])) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if az == 1 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[107])) = l0
	goto o
i:
	m.StepsLeft = b - 1
	Fn2940(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
		v = ag
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	x = w
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	y = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(am) < uint32(g) {
		goto z
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if at&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + g*28
f:
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(g) < uint32(N) {
		goto A
	}
B:
	r = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if r&1 != 0 {
		goto C
	}
	Q = r
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int32)(unsafe.Add(a, _consts[107])) = c
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	l = aw | 1
	goto c
z:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(k)+20))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if an&1 == 0 {
		goto E
	}
F:
	z = o << 4
	ap = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+56))
	A = ap + aq
	if h == A {
		goto G
	}
	i = c + z
	D = 0
	E = h - o
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = i + (A-h)<<4
	G = 40
	H = i + G
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(F+G))) = I
	J = 32
	aT = *(*int64)(unsafe.Add(a, uint32(i+J)))
	*(*int64)(unsafe.Add(a, uint32(F+J))) = aT
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	K = D | I
	L = E + 1
	if L != 0 {
		i = i - 16
		D = K
		E = L
		goto H
	}
	if K&65280 == 0 {
		goto g
	}
I:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as | 524288
g:
	goto f
E:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + h*28
	goto F
G:
	p = c + z + 41
	B = h - o
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ar != 0 {
		goto I
	}
	C = B + 1
	if C != 0 {
		p = p - 16
		B = C
		goto J
	}
	goto g
A:
	q = g<<4 + c + 56
	O = g - N
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	P = O + 1
	if P != 0 {
		q = q + 16
		O = P
		goto K
	}
	goto B
C:
	au = *(*int32)(unsafe.Add(a, _consts[111]))
	av = *(*int32)(unsafe.Add(a, uint32(au+r)))
	Q = av
	goto D
x:
	m.StepsLeft = b - 1
	Fn2972(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto y
p:
	j = c + 48
	S = R
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if aB == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aC - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	V = S - 1
	if V != 0 {
		j = j + 16
		S = V
		goto L
	}
	goto q
r:
	if s&134217728 != 0 {
		goto M
	}
N:
	if s&262144 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = c
	goto e
M:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn2980(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto N
O:
	aH = 11252752
	W = *(*int32)(unsafe.Add(a, _consts[112]))
	t = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, _consts[104])) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, _consts[103])) = aJ
	*(*int32)(unsafe.Add(a, _consts[112])) = t
	m.StepsLeft = b - 1
	Fn4610(m, W)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto e
s:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
t:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if aO&2 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = Z
	ab = aP
	goto u
v:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	if aS == 149 {
		l = u
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = u
	ac = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	l = ac
	goto c
}
func Fn3859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, f, p, q, K, L, r, N, s, O, P, Q, d, R, S int32
	var c, i, t, T, U, V, u, W, X, Y, Z, aa, ab, v, ac, g int32
	var w, x, y, j, ad, ae, af, k, z, ag, ah, ai, aj, ak, l, al int32
	var am, n, A, an, B, e, ao, C, D, ap, aq, ar, as, E, at, F int32
	var au, av, aw, G, ax, ay, az, aA, aB, H, aC, aD, aE, aF, aG, aH int32
	var I, aI, aJ, aK, aL, o int32
	var aM int64
	J = m.G0
	h = J - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if K == 0 {
		goto i
	}
	r = q
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if N&2 != 0 {
		goto k
	}
	d = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch R - 7 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	case 3:
		goto o
	}
p:
	H = 0
	m.StepsLeft = b - 1
	Fn4551(m, H, 8423900, H)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD&6 == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 0
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = aL
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
i:
	m.StepsLeft = b - 1
	Fn2963(m, p, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 11252440
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	s = 0
	m.StepsLeft = b - 1
	Fn4551(m, s, 8438557, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	goto b
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = 1
	goto d
m:
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = aG
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = aM
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aH != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 0
	goto c
u:
	m.StepsLeft = b - 1
	Fn2644(m, f, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
n:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(i)+252))
	if t == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, _consts[117]))
	if T == i {
		goto v
	}
	B = 0
	m.StepsLeft = b - 1
	e = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, i, d, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	if C != 0 {
		goto w
	}
	D = e
x:
	if D == 0 {
		goto y
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = E
	at = *(*int32)(unsafe.Add(a, uint32(e)+64))
	F = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if F == E {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	if av == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	G = aw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G == 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4321(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA&6 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+8)) = 0
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	d = S + 8
	goto l
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if V == 0 {
		goto A
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if aa == 0 {
		goto B
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+88))
	al = *(*int32)(unsafe.Add(a, uint32(c)+92))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + am
	A = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if A&65280 == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
g:
	o = l1 + 28
	goto d
A:
	u = 0
	m.StepsLeft = b - 1
	Fn4551(m, u, 8477891, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y&6 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
B:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ab == 0 {
		k = c
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if v == 0 {
		goto C
	}
	j = v
D:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if ad != 0 {
		k = j
		goto h
	}
	m.StepsLeft = b - 1
	ae = Fn2646(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = ae
h:
	if k != f {
		goto u
	}
	z = 0
	m.StepsLeft = b - 1
	Fn4551(m, z, 8449952, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto b
C:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+128))
	g = ac
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if w != 0 {
		g = w
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if x != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	j = g
	goto D
F:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = y
	goto G
w:
	D = B
	goto x
y:
	if C == 0 {
		goto H
	}
I:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar&6 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8438233, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto I
e:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 776
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = e
	goto c
z:
	m.StepsLeft = b - 1
	Fn2636(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
s:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aI + 1
	goto t
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
	goto r
}
func Fn3888(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, e, aa, d, ab, ac, w, ad, ae, x, y, af, ag, ah, f, ai int32
	var z, aj, A, B, ak, al, i, o, C, am, D, p, E, j, k, an int32
	var F, ao, ap, G, q, H, r, s, c, aq, I, J, ar, as, at, K int32
	var L, N, O, P, au, Q, av, aw, ax, R, ay, t, az, aA, aB, u int32
	var S, T, aC, aD, aE, aF, aG, aH, aI, aJ, v, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, U, h, l, aY, aZ, n, V int32
	var W, X, a0, a1, a2, a3, a4, Y, a5, a6, a7, g int32
	Z = m.G0
	e = Z - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = ab + ac
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if d == ad {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if y != 6 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ai&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if z == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[111]))
	A = *(*int32)(unsafe.Add(a, uint32(aj+z)))
	if A != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	ak = Fn2839(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = ak
f:
	o = *(*int32)(unsafe.Add(a, uint32(i)+16))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = *(*int32)(unsafe.Add(a, uint32(o+(C|am)<<2)))
	if D == -1 {
		goto g
	}
	p = D + o
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if E == f {
		r = p
		goto h
	}
	j = p
	k = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(an != C) != 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F != ao {
		goto i
	}
	m.StepsLeft = b - 1
	ap = Fn6131(m, k+16, f+16, F)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		r = j
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if G == -1 {
		goto g
	}
	q = G + o
	H = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if H != f {
		j = q
		k = H
		goto o
	}
	r = q
h:
	s = r
p:
	if s == 0 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J&1 != 0 {
		goto r
	}
	if J&4 != 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	at = Fn2570(m, as, I)
	a = m.M
	b = m.StepsLeft
	K = at
t:
	L = K
u:
	if L == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if R&2 != 0 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = u & 2048
	T = 0
	if base.B2i32(S == T)|u&16 == T {
		goto x
	}
	v = R
y:
	if v&268435456 == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if base.B2i32(aK == 0)|v&4096 != 0 {
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aL != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	aM = Fn2842(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != -1 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aP
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f + Y
	*(*int32)(unsafe.Add(a, uint32(e))) = a4 + Y
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8427248, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a6)+8)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a7
	goto b
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a2)+8)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a3
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + aZ
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if V&65280 == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if W&15 != 8 {
		goto A
	}
	X = 0
B:
	if X == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4341(m, n)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
j:
	g = l1 + 28
	goto b
k:
	ae = *(*int32)(unsafe.Add(a, uint32(w+4)))
	h = ae
	goto d
l:
	m.StepsLeft = b - 1
	Fn2930(m, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
		ah = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = ah
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	i = d + 128
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B != 0 {
		i = B
		goto f
	}
	goto n
g:
	s = 0
	goto p
r:
	K = 1
	goto t
s:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = base.B2i32(ar == I)
	goto u
v:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N&4 != 0 {
		goto D
	}
	O = 8502116
E:
	if N&1 != 0 {
		goto F
	}
	P = O
G:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f + Q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = au + Q
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8427122, e+32)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ax
	goto b
D:
	O = 8480924
	goto E
F:
	P = 8514846
	goto G
w:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f + t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ay + t
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8391413, e+t)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aB
	goto b
x:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD == 2 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn2943(m, c, f)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG == 2 {
		goto J
	}
K:
	aI = *(*int32)(unsafe.Add(a, _consts[15]))
	if aI != 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = aJ
	goto y
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u | 16
	goto I
J:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH & -17
	goto K
c:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aQ != 11 {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aS = Fn2841(m, c, f, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aU)+8)) = 0
		aV = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = aV
		goto b
	}
L:
	if S != 0 {
		h = c
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = aW + aX
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	h = c
	goto d
A:
	X = W & 128
	goto B
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
	goto j
}
func Fn3902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, ar, d, j, t, g, u, G, as, H, v, I, k, l, at int32
	var J, au, av, K, w, L, x, n, N, aw, O, P, ax, Q, ay, az int32
	var o, aA, aB, aC, R, aD, S, aE, T, U, p, aF, aG, h, V, aH int32
	var W, X, aI, Y, aJ, i, y, Z, aK, aa, z, ab, q, r, aL, ac int32
	var aM, aN, ad, A, ae, B, s, af, aO, ag, ah, aP, ai, aQ, aR, aj int32
	var C, D, E, aS, ak, aT, al, aU, aV, aW, am, an, aX, aY, F, aZ int32
	var ao, ap, a0, a1, a2, e, a3, a4, c int32
	aq = m.G0
	f = aq - 16
	m.G0 = f
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 6 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az != 0 {
		goto p
	}
	if uint32(t) <= 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = aj
	D = aR * 24
	E = aj + 20
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aS == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	aT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aT&64 != 0 {
		goto s
	}
	al = 262
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	m.StepsLeft = b - 1
	aU = Fn4392(m, j, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	if aU != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, _consts[15]))
	if aW != 0 {
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 18 {
		goto u
	}
	if am == 34 {
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = 3
	c = l1 + 28
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	a3 = Fn2986(m, l0, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	c = a3
	goto a
o:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(u+(G|as)<<2)))
	if H == -1 {
		goto i
	}
	v = H + u
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if I == g {
		x = v
		goto j
	}
	k = v
	l = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(at != G) != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J != au {
		goto k
	}
	m.StepsLeft = b - 1
	av = Fn6131(m, l+16, g+16, J)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		x = k
		goto j
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto i
	}
	w = K + u
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if L != g {
		k = w
		l = L
		goto w
	}
	x = w
j:
	n = x
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N != 18 {
		goto y
	}
	if n != 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if ax != 1 {
		c = P
		goto a
	}
	e = P
	goto b
i:
	n = 0
	goto x
A:
	if n == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if ay == 1 {
		e = Q
		goto b
	}
	c = Q
	goto a
y:
	if N == 34 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto C
	}
	O = 2
D:
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = O
	c = l1 + 28
	goto a
C:
	O = 3
	goto D
z:
	c = l1 + 56
	goto a
B:
	c = l1 + 56
	goto a
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = a2
	goto a
e:
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	if aZ != 0 {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao != 18 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if a0 == 1 {
		e = ap
		goto b
	}
	c = ap
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto e
p:
	if t != 4 {
		goto F
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aA&4 != 0 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = S + (aE|o)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto c
	}
	p = U + S
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aF {
		goto I
	}
J:
	T = p + 12
	goto H
K:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V != 18 {
		goto L
	}
	if h != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aI == 1 {
		e = X
		goto b
	}
	c = X
	goto a
d:
	goto K
c:
	h = 0
	goto d
G:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aB) <= uint32(o) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = aC + o<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aD != 0 {
		h = R
		goto d
	}
	goto c
I:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aG == 0 {
		h = p
		goto d
	}
	goto J
N:
	if h == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aJ == 1 {
		e = Y
		goto b
	}
	c = Y
	goto a
L:
	if V == 34 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto P
	}
	W = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = W
	c = l1 + 28
	goto a
P:
	W = 3
	goto Q
M:
	c = l1 + 56
	goto a
O:
	c = l1 + 56
	goto a
q:
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(y+(Z|aK)<<2)))
	if aa == -1 {
		goto l
	}
	z = aa + y
	ab = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ab == i {
		B = z
		goto m
	}
	q = z
	r = ab
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aL != Z) != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ac != aM {
		goto n
	}
	m.StepsLeft = b - 1
	aN = Fn6131(m, r+16, i+16, ac)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		B = q
		goto m
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ad == -1 {
		goto l
	}
	A = ad + y
	ae = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ae != i {
		q = A
		r = ae
		goto R
	}
	B = A
m:
	s = B
S:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af != 18 {
		goto T
	}
	if s != 0 {
		goto U
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aP == 1 {
		e = ah
		goto b
	}
	c = ah
	goto a
l:
	s = 0
	goto S
V:
	if s == 0 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aQ == 1 {
		e = ai
		goto b
	}
	c = ai
	goto a
T:
	if af == 34 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto X
	}
	ag = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = ag
	c = l1 + 28
	goto a
X:
	ag = 3
	goto Y
U:
	c = l1 + 56
	goto a
W:
	c = l1 + 56
	goto a
u:
	c = l1 + 56
	goto a
f:
	F = 24
	C = C + F
	D = D - F
	E = E + F
	goto r
s:
	al = 6
	goto t
g:
	m.StepsLeft = b
	return 0
v:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aX == 1 {
		e = an
		goto b
	}
	c = an
	goto a
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 2
	c = l1 + 28
	goto a
E:
	if ao != 34 {
		goto Z
	}
	c = l1 + 56
	goto a
}
func Fn4167(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aw, a0, a1, a2, ax, ay, a3, x, l, a4, a5, a6, a7, a8, n int32
	var a9, y, ba, az, bb, aA, bc, u, bd, be, bf, bg, o, d, bh, bi int32
	var bj, bk, bl, U, bm, bn, p, V, bo, bp, W, bq, br, bs, X, Y int32
	var bt, z, bu, bv, Z, bw, bx, by, bz, aa, bA, bB, bC, bD, ab, bE int32
	var bF, bG, bH, ac, bI, bJ, bK, bL, ad, bM, bN, bO, bP, ae, bQ, bR int32
	var bS, bT, af, aB, ag, bU, bV, bW, bX, ah, bY, bZ, b0, b1, ai, b2 int32
	var b3, b4, b5, c, f, e, A, b6, B, aj, C, b7, D, ak, E, b8 int32
	var aC, F, al, G, b9, aD, g, h, v, ca, H, am, cb, aE, aF, aG int32
	var aH, an, aI, ao, q, r, I, aJ, cc, aK, aL, aM, J, cd, K, ap int32
	var L, ce, N, aq, O, cf, aN, P, ar, Q, cg, aO, i, j, w, ch int32
	var R, as, ci, aP, aQ, aR, aS, at, aT, au, s, t, S, aU, cj, aV int32
	var aW, aX, T, ck, aY, cl, aZ, cm, cn, co, cp, cq, av int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&524288 != 0 {
		goto q
	}
	if k&4194304 != 0 {
		goto r
	}
	if k&16777216 == 0 {
		o = 0
		d = k
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	be = Fn4169(m, bd, l1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = be
	d = k
h:
	if d&262143 == 1022 {
		goto s
	}
	if d&32768 != 0 {
		goto t
	}
	Z = o
u:
	if d&4096 != 0 {
		goto v
	}
	aa = Z
w:
	if d&256 != 0 {
		goto x
	}
	ab = aa
y:
	if d&128 != 0 {
		goto z
	}
	ac = ab
A:
	if d&64 != 0 {
		goto B
	}
	ad = ac
C:
	if d&16 != 0 {
		goto D
	}
	ae = ad
E:
	if d&32 != 0 {
		goto F
	}
	af = ae
G:
	aB = 12
	if d&aB == aB {
		ag = 208
		goto k
	}
	if d&4 != 0 {
		ag = 236
		goto k
	}
	if d&8 == 0 {
		ah = af
		goto H
	}
	ag = 240
k:
	bU = *(*int32)(unsafe.Add(a, _consts[17]))
	bV = *(*int32)(unsafe.Add(a, uint32(ag+bU)))
	m.StepsLeft = b - 1
	bW = Fn4170(m, af, bV, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ah = bW
H:
	if d&16384 != 0 {
		goto I
	}
	ai = ah
J:
	if d&131072 != 0 {
		goto K
	}
	c = ai
L:
	if d&2 == 0 {
		goto M
	}
	if c == 0 {
		goto l
	}
	f = c + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = 0
	if base.B2i32(f&3 == A)|base.B2i32(e == A) == A {
		goto N
	}
	g = f
	h = e
	v = base.B2i32(e != A)
d:
	if v == 0 {
		goto m
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(124 == ca)|base.B2i32(uint32(h) < 4) == 0 {
		goto O
	}
	aI = g
	ao = h
P:
	if ao == 0 {
		goto m
	}
	q = aI
	r = ao
b:
	I = q
	aJ = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 124 == cc {
		goto R
	}
	aK = 1
	aL = aJ - aK
	if aL != 0 {
		I = I + aK
		aJ = aL
		goto Q
	}
m:
	aM = 0
S:
	J = 0
	if base.B2i32(f&3 == J)|base.B2i32(e == J) == J {
		goto T
	}
	i = f
	j = e
	w = base.B2i32(e != J)
e:
	if w == 0 {
		goto n
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(38 == ch)|base.B2i32(uint32(j) < 4) == 0 {
		goto U
	}
	aT = i
	au = j
V:
	if au == 0 {
		goto n
	}
	s = aT
	t = au
c:
	S = s
	aU = t
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 38 == cj {
		goto X
	}
	aV = 1
	aW = aU - aV
	if aW != 0 {
		S = S + aV
		aU = aW
		goto W
	}
n:
	aX = 0
Y:
	if aM|aX != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	T = Fn4520(m, 8534644, 1, f, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aY&64 != 0 {
		av = T
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = cl - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		av = T
		goto i
	}
	if aY&128 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b
	return T
q:
	aw = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a1 = Fn4168(m, aw, a0, aw)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		o = a1
		d = k
		goto h
	}
a:
	m.StepsLeft = b
	return 0
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = x
	d = bg
	goto h
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = ax + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	x = 0
	l = ay
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ay+a3<<3) <= uint32(l) {
		goto aa
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if a4&8 != 0 {
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	n = Fn4169(m, a8, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4170(m, x, n, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if az&64 != 0 {
		u = y
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = bb - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		u = y
		goto f
	}
	if az&128 != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	u = y
f:
	x = u
	l = l + 8
	goto ab
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	a6 = Fn4168(m, x, a5, 1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	u = a6
	goto f
ad:
	m.StepsLeft = b - 1
	Fn6156(m, n)
	a = m.M
	b = m.StepsLeft
	u = y
	goto f
s:
	bh = *(*int32)(unsafe.Add(a, _consts[17]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+248))
	m.StepsLeft = b - 1
	bj = Fn4170(m, o, bi, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return bj
t:
	bl = *(*int32)(unsafe.Add(a, _consts[17]))
	U = *(*int32)(unsafe.Add(a, uint32(bl)+80))
	if l1 == 0 {
		z = U
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if bm&1 != 0 {
		z = U
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[107]))
	p = bn
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if bo == 8 {
		goto af
	}
	if V != 0 {
		X = V
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W != 0 {
		goto ag
	}
ah:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+32))
	p = bs
	goto ae
g:
	m.StepsLeft = b - 1
	bu = Fn4170(m, o, z, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Z = bu
	goto u
p:
	if Y == 0 {
		z = U
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	z = bt
	goto g
o:
	Y = 0
	goto p
ai:
	Y = X
	goto p
j:
	goto ai
af:
	bp = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = bp
	goto j
ag:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bq != 1 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if br != 0 {
		X = 0
		goto j
	}
	goto ah
v:
	bw = *(*int32)(unsafe.Add(a, _consts[17]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+220))
	m.StepsLeft = b - 1
	by = Fn4170(m, Z, bx, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aa = by
	goto w
x:
	bA = *(*int32)(unsafe.Add(a, _consts[17]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	m.StepsLeft = b - 1
	bC = Fn4170(m, aa, bB, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ab = bC
	goto y
z:
	bE = *(*int32)(unsafe.Add(a, _consts[17]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+180))
	m.StepsLeft = b - 1
	bG = Fn4170(m, ab, bF, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ac = bG
	goto A
B:
	bI = *(*int32)(unsafe.Add(a, _consts[17]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+116))
	m.StepsLeft = b - 1
	bK = Fn4170(m, ac, bJ, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ad = bK
	goto C
D:
	bM = *(*int32)(unsafe.Add(a, _consts[17]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+212))
	m.StepsLeft = b - 1
	bO = Fn4170(m, ad, bN, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ae = bO
	goto E
F:
	bQ = *(*int32)(unsafe.Add(a, _consts[17]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+216))
	m.StepsLeft = b - 1
	bS = Fn4170(m, ae, bR, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	af = bS
	goto G
I:
	bY = *(*int32)(unsafe.Add(a, _consts[17]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+228))
	m.StepsLeft = b - 1
	b0 = Fn4170(m, ah, bZ, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ai = b0
	goto J
K:
	b2 = *(*int32)(unsafe.Add(a, _consts[17]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+232))
	m.StepsLeft = b - 1
	b4 = Fn4170(m, ai, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c = b4
	goto L
M:
	m.StepsLeft = b
	return c
i:
	m.StepsLeft = b
	return av
l:
	cn = *(*int32)(unsafe.Add(a, _consts[17]))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+244))
	m.StepsLeft = b - 1
	cp = Fn4170(m, c, co, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	av = cp
	goto i
N:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b6 == 124 {
		goto aj
	}
	B = e - 1
	aj = 0
	C = c + 17
	if base.B2i32(C&3 == aj)|base.B2i32(B == aj) != 0 {
		g = C
		h = B
		v = base.B2i32(B != aj)
		goto d
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if b7 == 124 {
		q = C
		r = B
		goto b
	}
	D = e - 2
	ak = 0
	E = c + 18
	if base.B2i32(E&3 == ak)|base.B2i32(D == ak) != 0 {
		g = E
		h = D
		v = base.B2i32(D != ak)
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b8 == 124 {
		q = E
		r = D
		goto b
	}
	aC = 3
	F = e - aC
	al = 0
	G = c + 19
	if base.B2i32(G&aC == al)|base.B2i32(F == al) != 0 {
		g = G
		h = F
		v = base.B2i32(F != al)
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b9 == 124 {
		q = G
		r = F
		goto b
	}
	aD = e - 4
	g = c + 20
	h = aD
	v = base.B2i32(aD != 0)
	goto d
aj:
	q = f
	r = e
	goto b
O:
	H = g
	am = h
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = cb ^ 2088533116
	aF = -2139062144
	if (16843008-aE|aE)&aF != aF {
		q = H
		r = am
		goto b
	}
	aG = 4
	aH = H + aG
	an = am - aG
	if 3 < uint32(an) {
		H = aH
		am = an
		goto ak
	}
	aI = aH
	ao = an
	goto P
R:
	aM = I
	goto S
T:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cd == 38 {
		goto al
	}
	K = e - 1
	ap = 0
	L = c + 17
	if base.B2i32(L&3 == ap)|base.B2i32(K == ap) != 0 {
		i = L
		j = K
		w = base.B2i32(K != ap)
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ce == 38 {
		s = L
		t = K
		goto c
	}
	N = e - 2
	aq = 0
	O = c + 18
	if base.B2i32(O&3 == aq)|base.B2i32(N == aq) != 0 {
		i = O
		j = N
		w = base.B2i32(N != aq)
		goto e
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cf == 38 {
		s = O
		t = N
		goto c
	}
	aN = 3
	P = e - aN
	ar = 0
	Q = c + 19
	if base.B2i32(Q&aN == ar)|base.B2i32(P == ar) != 0 {
		i = Q
		j = P
		w = base.B2i32(P != ar)
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cg == 38 {
		s = Q
		t = P
		goto c
	}
	aO = e - 4
	i = c + 20
	j = aO
	w = base.B2i32(aO != 0)
	goto e
al:
	s = f
	t = e
	goto c
U:
	R = i
	as = j
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	aP = ci ^ 640034342
	aQ = -2139062144
	if (16843008-aP|aP)&aQ != aQ {
		s = R
		t = as
		goto c
	}
	aR = 4
	aS = R + aR
	at = as - aR
	if 3 < uint32(at) {
		R = aS
		as = at
		goto am
	}
	aT = aS
	au = at
	goto V
X:
	aX = S
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
}
func Fn4379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, g, p, K, L, N, O, c, P, Q, d, q, R, r, i, s int32
	var l, S, T, U, t, V, u, W, X, Y, Z, aa, v, ab, ac, ad int32
	var ae, af, ag, w, ah, x, y, ai, aj, z, ak, al, am, an, ao, ap int32
	var A, aq, B, ar, j, k, n, h, as, C, e, D, at, o, au, av int32
	var aw, ax, E, ay, F, G, az, H, aA, I, aB, aC, f int32
	J = m.G0
	g = J - 16
	m.G0 = g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 4 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if L != 4 {
		c = l1
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = O | N
d:
	f = 0
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if P == 10 {
		goto l
	}
	d = l2
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if q != 8 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	v = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	if v == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ab = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 9, l0, c, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		f = 0
		goto b
	}
e:
	m.StepsLeft = b - 1
	ad = Fn4344(m, c, g+15)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if af != 1 {
		x = ad
		goto i
	}
	m.StepsLeft = b - 1
	Fn4365(m, 8388841, c, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = -1
	if l0 == c {
		f = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = w
	goto b
k:
	if p != 10 {
		c = l1
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = K + 8
	goto c
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = Q + 8
	goto m
f:
	m.StepsLeft = b - 1
	h = Fn4609(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	e = C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(e) < uint32(at) {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ay - e + 1
	if F != 0 {
		goto r
	}
s:
	if l0 != c {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if az == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aA - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4610(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto d
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 4 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aq
u:
	if l0 == c {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B | x
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ah
	goto i
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if R != 6 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(i) < uint32(l) {
		goto x
	}
	if i != 1 {
		goto y
	}
	if l != 1 {
		j = c
		k = i
		n = d
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if l0 != c {
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if U == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4610(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32((S|T)<<2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	goto d
x:
	j = d
	k = l
	n = c
	goto f
y:
	j = c
	k = i
	n = d
	goto f
a:
	m.StepsLeft = b
	return 0
t:
	if y != 8 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	z = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	if z == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ak = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 9, l0, c, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		f = 0
		goto b
	}
j:
	m.StepsLeft = b - 1
	am = Fn4344(m, d, g+14)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if ao != 1 {
		B = am
		goto u
	}
	m.StepsLeft = b - 1
	Fn4365(m, 8388841, c, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = -1
	if l0 == c {
		f = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = A
	goto b
v:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto w
q:
	o = 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+D+o))))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+e+o))))
	ax = au | aw
	*(*uint8)(unsafe.Add(a, uint32(e+h+o))) = uint8(ax)
	e = e + 1
	goto p
r:
	G = 16
	base.MemoryCopy(m, e+h+G, E+e+G, F)
	goto s
}
func Fn4411(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, d, b, D, h, i, j, E, F, G, H, I, J, K, k, L int32
	var l, N, O, n, P, o, Q, p, R, S, e, T, U, V, W, q int32
	var X, r, Y, Z, aa, s, ab, ac, ad, ae, af, ag, ah, t, u, ai int32
	var aj, ak, al, am, an, v, ao, w, x, ap, aq, ar, as, at, y, z int32
	var au, A, g, av, aw, ax, ay, B, f, az int32
	var aA, aB float64
	var aC, aD, aE int64
	C = m.G0
	d = C - 32
	m.G0 = d
	b = l0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch D - 2 {
	case 0, 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5, 7:
		goto e
	case 6:
		goto m
	case 8:
		goto n
	default:
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4545(m, 2, 8526142, 0)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4337(m, b)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto a
p:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y == 10 {
		goto q
	}
	A = b
	g = y
r:
	switch g {
	case 0:
		B = 8464064
		goto f
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = c - 1
	ay = Fn2802(m, g)
	a = m.M
	c = m.StepsLeft
	f = ay
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = c - 1
	Fn4553(m, 8428963, d)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
e:
	goto p
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+92))
	if ai != 0 {
		goto v
	}
	w = t
	x = u
w:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+72))
	m.StepsLeft = c - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, w, d+8, 19)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4337(m, b)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	b = ah + 8
	goto d
i:
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4545(m, 2, 8526054, 0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4337(m, b)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	goto a
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == 0 {
		goto x
	}
	m.StepsLeft = c - 1
	I = Fn4410(m, j, d+28, d+8)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	switch I - 4 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 == 0 {
		goto A
	}
B:
	m.StepsLeft = c - 1
	Fn4545(m, 8192, 8504162, 0)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	if W != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn4337(m, b)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&64 != 0 {
		goto D
	}
	s = 262
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	goto a
k:
	aA = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aA, float64(-1))
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h - 1
	if i < h {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
x:
	m.StepsLeft = c - 1
	Fn4545(m, 8192, 8514648, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	if G != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = -1
		goto a
	}
b:
	m.StepsLeft = c
	return
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if P == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4610(m, R)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	aB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aB, float64(-1))
	goto a
y:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if K == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	l = L - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4610(m, N)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if n != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = n - 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
A:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	goto B
C:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	r = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	if q&128 != 0 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn4610(m, e)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
F:
	m.StepsLeft = c - 1
	Fn6156(m, e)
	a = m.M
	c = m.StepsLeft
	goto a
D:
	s = 6
	goto E
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	m.StepsLeft = c - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, b, b, d+8)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+20))
	w = v
	x = ao
	goto w
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	g = au
	goto r
f:
	f = B
	goto c
t:
	B = 8477836
	goto f
s:
	f = 8481809
	goto c
u:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	f = ax + 16
	goto c
}
func Fn4441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, j, g, E, F, G, H, I, J, K, h, L, N int32
	var k, d, O, P, Q, l, R, S, T, U, n, o, i, p, V, f int32
	var q, r, W, X, Y, s, t, Z, aa, ab, u, ac, ad, ae, v, e int32
	var w, af, ag, ah, ai, aj, x, y, ak, z, A, al, am, an, ao, ap int32
	B = m.G0
	c = B - 48
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if C&8 != 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) <= uint32(ad) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 9 <= uint32(l1) {
		goto g
	}
	e = 8
h:
	w = e << 5
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if af&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ai = Fn4609(m, w)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = ai
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	y = x + e<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0 - e<<1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = ak * 24
	if z != 0 {
		goto k
	}
l:
	A = ae<<2 + v
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if al&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4610(m, A)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	Fn4437(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
o:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8558810, c+16)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8558810, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8558810, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(D) < uint32(l1) {
		goto r
	}
s:
	if l2 != 0 {
		goto t
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&128 != 0 {
		goto u
	}
	if d == 8 {
		goto v
	}
	m.StepsLeft = b - 1
	T = Fn4609(m, d<<5)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = T
w:
	o = 0 - d<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	i = d << 3
	p = n + i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	if i != 0 {
		goto x
	}
c:
	goto b
r:
	if 9 <= uint32(l1) {
		goto y
	}
	j = 8
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	goto s
y:
	if 33554433 <= uint32(l1) {
		goto q
	}
	j = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
	goto z
t:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if E&128 != 0 {
		goto A
	}
	if g == 8 {
		goto B
	}
	m.StepsLeft = b - 1
	J = Fn4609(m, g<<4|8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = J
d:
	L = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = h - N<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(k-8))) = -1
	goto c
A:
	m.StepsLeft = b - 1
	F = Fn4614(m, g<<4|8)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		h = F
		goto d
	}
a:
	m.StepsLeft = b
	return
B:
	m.StepsLeft = b - 1
	H = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = H
	goto d
u:
	m.StepsLeft = b - 1
	P = Fn4614(m, d<<5)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = P
	goto w
v:
	m.StepsLeft = b - 1
	l = Fn4599(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	S = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l - -64
	base.MemoryFill(m, l, int32(255), int32(64))
	goto c
x:
	base.MemoryFill(m, p+o<<2, int32(255), i)
	goto c
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) <= uint32(V) {
		goto b
	}
	if 9 <= uint32(l1) {
		goto C
	}
	f = 8
D:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if W&128 != 0 {
		goto E
	}
	s = q << 2
	t = 4
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	aa = Fn4612(m, r+s, f<<(uint(t)%32)|8, Z<<(uint(t)%32)-s)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = aa
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u - ac<<2
	goto b
C:
	if 33554433 <= uint32(l1) {
		goto p
	}
	f = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
	goto D
E:
	m.StepsLeft = b - 1
	X = Fn4617(m, r+q<<2, f<<4|8)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = X
	goto F
g:
	if 33554433 <= uint32(l1) {
		goto o
	}
	e = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
	goto h
i:
	m.StepsLeft = b - 1
	ag = Fn4614(m, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = ag
	goto j
k:
	base.MemoryCopy(m, y, v, z)
	goto l
m:
	m.StepsLeft = b - 1
	Fn6156(m, A)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn4502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, z, W, X, Y, l, A, c, n, f, o, p, B, Z, q int32
	var r, aa, C, ab, D, E, s, t, e, ac, ad, F, u, ae, af, G int32
	var H, ag, ah, v, I, ai, J, g, w, aj, x, d, K, ak, L, al int32
	var am, N, an, O, ao, ap, aq, ar, P, as, Q, at, au, av, aw, ax int32
	var R, S, T, ay, h, y, i, az, U, aA, aB, aC, aD, V, aE int32
	var aF, aG, aH, aI int64
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = 1
	if base.B2i32(uint32(k) <= uint32(z))&base.B2i32(l3&base.B2i32(k == z) == j) != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if W&4 != 0 {
		goto e
	}
	l = k
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != A {
		goto g
	}
	s = l
	t = 12
	e = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(e) {
		F = s
		u = e
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ac+t))) = e
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = ad
	t = t + 24
	e = e + 1
	goto h
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		l = Y
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ae&4 == 0 {
		goto i
	}
	v = F
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 != 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am&4 != 0 {
		goto l
	}
	N = 376
m:
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, I, v, 24, l2, N)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ao&4 == O {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	F = c
	u = c
	goto d
g:
	c = 0
	n = 8
	f = j
	o = A
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) <= uint32(f) {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = p + n
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Z != 0 {
		goto q
	}
	D = c
	E = o
r:
	c = D
	n = n + 24
	f = f + 1
	o = E
	goto p
q:
	if c != f {
		goto s
	}
	C = p
t:
	*(*int32)(unsafe.Add(a, uint32(C+c*24)+12)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = c + 1
	E = ab
	goto r
s:
	q = p + c*24
	r = B - 8
	aF = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = aH
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = aa
	goto t
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = af << 2
	H = 0 - G
	if H != 0 {
		goto u
	}
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = ah
	goto j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, ag+G, int32(255), H)
	goto v
n:
	m.StepsLeft = b - 1
	Fn4437(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aq&4 != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = ar<<4 | 8
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if at&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aw = Fn4609(m, P)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = aw
y:
	S = as<<2 + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	T = R + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay | 20
	h = Q
	y = 0
	i = T
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y) < uint32(az) {
		goto A
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aB&128 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4610(m, S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
C:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = -1
	*(*int32)(unsafe.Add(a, uint32(aD-8))) = V
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aE-4))) = V
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, I, v, 24, l2, 2698)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	g = J
	w = 20
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == u {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = aj + w
	*(*int32)(unsafe.Add(a, uint32(x-4))) = g
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	if d != 0 {
		goto E
	}
F:
	g = g + 1
	w = w + 24
	goto D
E:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&64 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	L = ak - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto c
	}
	if K&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto F
G:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
l:
	N = 2699
	goto m
x:
	m.StepsLeft = b - 1
	au = Fn4614(m, P)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = au
	goto y
A:
	aI = *(*int64)(unsafe.Add(a, uint32(h)))
	U = 8
	aA = *(*int32)(unsafe.Add(a, uint32(h+U)))
	*(*int32)(unsafe.Add(a, uint32(i+U))) = aA
	*(*int64)(unsafe.Add(a, uint32(i))) = aI
	h = h + 24
	y = y + 1
	i = i + 16
	goto z
B:
	m.StepsLeft = b - 1
	Fn6156(m, S)
	a = m.M
	b = m.StepsLeft
	goto C
}
func Fn4524(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, aX, af, aY, r, c, f, aZ, a0, ag, a1, a2, a3, a4, a5, o int32
	var C, a6, s, i, a7, a8, a9, ba, D, E, F, ah, ai, bb, aj, G int32
	var H, t, I, ak, bc, al, am, J, K, bd, an, be, ao, ap, aq, ar int32
	var bf, g, d, u, bg, bh, as, bi, bj, bk, bl, bm, p, L, bn, v int32
	var j, bo, bp, bq, br, N, O, P, at, au, bs, av, Q, R, w, S int32
	var aw, bt, ax, ay, T, U, az, bu, aA, aB, aC, aD, bv, e, bw, x int32
	var aE, bx, by, aF, bz, bA, bB, bC, bD, q, V, bE, y, k, bF, bG int32
	var bH, bI, W, X, Y, aG, aH, bJ, aI, Z, aa, z, ab, aJ, bK, aK int32
	var aL, ac, ad, aM, bL, aN, aO, aP, aQ, bM, h, aR, aS, ae, aT, aU int32
	var A, aV, B, aW, l int32
	n = 1612824704
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if aX != 0 {
		l = n
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if af != 2 {
		goto h
	}
	if l1 == 0 {
		l = n
		goto d
	}
i:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if aY&16 != 0 {
		l = n
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if f != 0 {
		goto j
	}
	ag = 0
k:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+25)))
	if a1 == 1 {
		goto l
	}
	ap = -486539265
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aq == 0 {
		g = f
		d = ap
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ar < 0 {
		g = f
		d = ap
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq+ar*24)))
	g = f
	d = bf
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g != 0 {
		goto m
	}
	as = 0
n:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u)+25)))
	if bi == 1 {
		goto o
	}
	aB = -486539265
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aC == 0 {
		e = aB
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(as)))
	if aD < 0 {
		e = aB
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aC+aD*24)))
	e = bv
b:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bw == 3 {
		goto p
	}
	aR = 0
q:
	if e&64 != 0 {
		goto r
	}
	aS = 1073741952
s:
	if d&64 != 0 {
		goto t
	}
	ae = 1073741952
u:
	aT = ae | 32768
	if aR != 0 {
		goto v
	}
	aU = ae
w:
	if (e|d)&96 != 0 {
		goto x
	}
	A = aU
y:
	if e&991 != 0 {
		goto z
	}
	aV = A
A:
	if d&991 != 0 {
		goto B
	}
	B = A
C:
	if B&114688 != 0 {
		goto D
	}
	aW = B
E:
	l = aW
d:
	m.StepsLeft = b
	return l
h:
	if l1 == 0 {
		l = n
		goto d
	}
	if af == 3 {
		goto i
	}
	l = n
	goto d
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a0 = base.I32_div_s(r-aZ, int32(28))
	ag = f + a0*36
	goto k
l:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if a2&2 != 0 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = a4 + a5<<4
G:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch C - 7 {
	case 0:
		goto H
	default:
	case 4:
		g = f
		d = -521143298
		goto a
	}
	an = int32(1) << (uint(C) % 32)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if be != 0 {
		g = f
		d = an
		goto a
	}
	if C == 6 {
		goto I
	}
	ao = an
J:
	g = f
	d = ao
	goto a
H:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if a6 != 0 {
		goto K
	}
	s = -2147483520
L:
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if a7 == 0 {
		goto M
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a8&4 != 0 {
		goto N
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = bb * 24
	H = aj
	t = s
	I = aj + 20
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		K = t
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if ak != 0 {
		goto P
	}
	am = t
Q:
	J = 24
	G = G - J
	H = H + J
	t = am
	I = I + J
	goto O
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = a3
	goto G
R:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g = bd
	d = K
	goto a
K:
	s = -1073741696
	goto L
e:
	goto R
M:
	K = s | 536870912
	goto e
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	D = a9 << 4
	E = ba
	F = s | 2097152
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		K = F
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ah != 0 {
		goto T
	}
	ai = 0
U:
	D = D - 16
	E = E + 16
	F = F | ai
	goto S
T:
	ai = int32(1024) << (uint(ah) % 32)
	goto U
P:
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if bc != 0 {
		goto V
	}
	al = 4194304
W:
	am = int32(int64(int32(1024)<<(uint(ak)%32))|int64(al)) | t
	goto Q
V:
	al = 8388608
	goto W
I:
	ao = -2147483584
	goto J
m:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bh = base.I32_div_s(u-bg, int32(28))
	as = g + bh*36
	goto n
o:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bj&2 != 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = bl + bm<<4
Y:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch L - 7 {
	case 0:
		goto Z
	default:
	case 4:
		e = -521143298
		goto b
	}
	az = int32(1) << (uint(L) % 32)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if bu != 0 {
		e = az
		goto b
	}
	if L == 6 {
		goto aa
	}
	aA = az
ab:
	e = aA
	goto b
Z:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if bn != 0 {
		goto ac
	}
	v = -2147483520
ad:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bo == 0 {
		goto ae
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bp&4 != 0 {
		goto af
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)+20))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Q = bs * 24
	R = av
	w = v
	S = av + 20
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		U = w
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aw != 0 {
		goto ah
	}
	ay = w
ai:
	T = 24
	Q = Q - T
	R = R + T
	w = ay
	S = S + T
	goto ag
X:
	bk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = bk
	goto Y
aj:
	e = U
	goto b
ac:
	v = -1073741696
	goto ad
f:
	goto aj
ae:
	U = v | 536870912
	goto f
af:
	bq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	N = bq << 4
	O = br
	P = v | 2097152
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		U = P
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if at != 0 {
		goto al
	}
	au = 0
am:
	N = N - 16
	O = O + 16
	P = P | au
	goto ak
al:
	au = int32(1024) << (uint(at) % 32)
	goto am
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if bt != 0 {
		goto an
	}
	ax = 4194304
ao:
	ay = int32(int64(int32(1024)<<(uint(aw)%32))|int64(ax)) | w
	goto ai
an:
	ax = 8388608
	goto ao
aa:
	aA = -2147483584
	goto ab
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aE != 0 {
		goto ap
	}
	aF = 0
aq:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+25)))
	if bz == 1 {
		goto ar
	}
	aO = -486539265
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aP == 0 {
		h = aO
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aQ < 0 {
		h = aO
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aP+aQ*24)))
	h = bM
c:
	aR = base.B2i32(h&96 != 0)
	goto q
ap:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	by = base.I32_div_s(x-bx, int32(28))
	aF = aE + by*36
	goto aq
ar:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bA&2 != 0 {
		goto as
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = bC + bD<<4
at:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch V - 7 {
	case 0:
		goto au
	default:
	case 4:
		h = -521143298
		goto c
	}
	aM = int32(1) << (uint(V) % 32)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bL != 0 {
		h = aM
		goto c
	}
	if V == 6 {
		goto av
	}
	aN = aM
aw:
	h = aN
	goto c
au:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bE != 0 {
		goto ax
	}
	y = -2147483520
ay:
	k = *(*int32)(unsafe.Add(a, uint32(q)))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bF == 0 {
		goto az
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bG&4 != 0 {
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Z = bJ * 24
	aa = aI
	z = y
	ab = aI + 20
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		ad = z
		goto g
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if aJ != 0 {
		goto aC
	}
	aL = z
aD:
	ac = 24
	Z = Z - ac
	aa = aa + ac
	z = aL
	ab = ab + ac
	goto aB
as:
	bB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = bB
	goto at
aE:
	h = ad
	goto c
ax:
	y = -1073741696
	goto ay
g:
	goto aE
az:
	ad = y | 536870912
	goto g
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	W = bH << 4
	X = bI
	Y = y | 2097152
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		ad = Y
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aG != 0 {
		goto aG
	}
	aH = 0
aH:
	W = W - 16
	X = X + 16
	Y = Y | aH
	goto aF
aG:
	aH = int32(1024) << (uint(aG) % 32)
	goto aH
aC:
	bK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bK != 0 {
		goto aI
	}
	aK = 4194304
aJ:
	aL = int32(int64(int32(1024)<<(uint(aJ)%32))|int64(aK)) | z
	goto aD
aI:
	aK = 8388608
	goto aJ
av:
	aN = -2147483584
	goto aw
r:
	aS = 1073856640
	goto s
t:
	ae = aS
	goto u
v:
	aU = aT
	goto w
x:
	A = aT
	goto y
z:
	aV = A | 16384
	goto A
B:
	B = aV
	goto C
D:
	aW = B | 2097152
	goto E
}
func Fn4569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, j, G, H, d, h, k, I, J, p, q, r, K, L, N int32
	var O, P, Q, s, t, R, S, T, U, e, V, W, X, Y, u, Z int32
	var f, v, aa, ab, ac, w, ad, ae, l, af, ag, ah, ai, aj, ak, x int32
	var n, i, al, am, an, y, g, z, c, o, ao, A, ap, aq int32
	var ar, B, C, as float64
	var D int64
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	e = U
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = Z
	v = u
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != v {
		goto h
	}
	if l1 != 0 {
		goto b
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l0)+184))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	B = base.F64_mul(base.F64_add(ar, base.F64_convert_i32_s(aj)), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(l0)+184)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	x = ak
	C = B
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if base.B2i32(base.F64_gt(base.F64_add(base.F64_convert_i32_s(x), float64(0.9)), C) == n)|base.B2i32(i == n) == n {
		goto j
	}
	g = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967807
	*(*int32)(unsafe.Add(a, uint32(c))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	base.MemoryFill(m, l0+20, o, int32(120))
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 4294967297
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	A = ao<<21 + 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = A
	base.MemoryFill(m, c+352, o, int32(2112))
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 1073741825
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 1
	ap = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, l0+240, l0+16, 4)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
m:
	m.StepsLeft = b
	return
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if F == 2724 {
		goto n
	}
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if l1 != 0 {
		goto p
	}
q:
	if t == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	if l2 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	G = *(*int32)(unsafe.Add(a, uint32(j)+20))
	H = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = H
	h = 0
	k = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if I&4 != 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = J
	q = h
	r = d + 24
t:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if K != 0 {
		goto u
	}
v:
	d = r
	h = q
	k = k - 1
	goto r
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	m.StepsLeft = b - 1
	Fn4479(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l1 != 0 {
		goto w
	}
x:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	goto o
s:
	p = h
	q = h + 1
	r = d + 16
	goto t
u:
	m.StepsLeft = b - 1
	Fn6156(m, p<<3)
	a = m.M
	b = m.StepsLeft
	goto v
a:
	m.StepsLeft = b
	return
w:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	m.StepsLeft = b - 1
	Fn4476(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	m.StepsLeft = b - 1
	Fn6156(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 2725
	goto x
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto q
f:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn4568(m, l0, W, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = V
	goto e
h:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ac - w
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ad + w
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	f = aa
	v = ae
	goto g
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if l != 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	m.StepsLeft = b - 1
	Fn4568(m, l0, ah, 2097152)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b
	return
y:
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = af
	m.StepsLeft = b - 1
	Fn4568(m, l0, l, 2097152)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
j:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = al
	m.StepsLeft = b - 1
	Fn4568(m, l0, i, 2097152)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	y = an - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = y
	as = *(*float64)(unsafe.Add(a, uint32(l0)+184))
	x = y
	C = as
	goto i
l:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	base.MemoryFill(m, g, int32(0), int32(2464))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	g = z
	goto k
}
func Fn4676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ae, aR, c, h, aS, i, f, aT, aU, af, j, k, d, u, g, e int32
	var ag, ah, v, ai, aj, ak, al, w, am, an, aV, x, y, z, A, ao int32
	var ap, aq, B, C, D, E, ar, as, at, au, F, G, H, I, av, aw int32
	var ax, J, K, L, N, ay, az, aA, aB, O, P, Q, R, aC, aD, aE int32
	var S, T, U, V, aF, aG, aH, l, aI, aJ, W, aK, aW, aX, o, aL int32
	var aY, p, X, aZ, q, r, Y, Z, a0, aa, ab, ac, ad, aM, aN, n int32
	var a1, aO, aP, a2, aQ, a3, s, t int32
	_ = a1
	ae = 0
	aR = m.G0
	c = aR + -64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(aS) <= uint32(h) {
		s = h
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = h + 1
	if i == 123 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+i))))
	if aX&2 != 0 {
		goto k
	}
	o = f
c:
	s = o
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 146
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
g:
	t = 0
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return t
e:
	aZ = *(*int32)(unsafe.Add(a, _consts[121]))
	q = aZ
	r = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(r) {
		goto m
	}
	Y = int32(uint32(q+r) >> 1)
	Z = Y * 6
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[122]))))
	aa = c
	ab = a0 + 10182160
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac|ad == 0 {
		goto o
	}
	aM = 1
	if ac == ad {
		aa = aa + aM
		ab = ab + aM
		goto n
	}
	if uint32(ad) < uint32(ac) {
		goto p
	}
	aN = -1
q:
	n = aN
r:
	if n != 0 {
		goto s
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[123]))))
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(a2)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[124]))))
	if (X^-1)&base.B2i32(p != 255) == 0 {
		goto t
	}
	switch aQ - 4 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 147
	goto g
k:
	if uint32(i-65) < 26 {
		goto w
	}
	aL = i
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aL)
	p = 255
	X = 1
	goto e
j:
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(aT) <= uint32(f) {
		o = f
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aU == 94 {
		goto y
	}
	af = f
z:
	j = af
	k = ae
	d = ae
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 49 {
		o = j
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(u) <= uint32(j) {
		o = j
		goto c
	}
	g = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch e {
	case 0:
		goto C
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto D
	case 9, 10, 11, 12, 13:
		goto h
	default:
	}
	if base.B2i32(e == 32)|base.B2i32(e == 45)|base.B2i32(e == 95) != 0 {
		goto h
	}
	if e == 125 {
		goto E
	}
D:
	ag = c + k
	if uint32(e-65) < 26 {
		goto F
	}
	ah = e
G:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ah)
	if d != 0 {
		goto H
	}
	v = ag
I:
	if e == 61 {
		goto J
	}
	ai = d
K:
	if e == 58 {
		goto L
	}
	aj = ai
M:
	ak = 1
	j = g + ak
	k = k + ak
	d = aj
	goto A
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	af = h + 2
	goto z
C:
	s = g + 1
	goto b
h:
	aK = g + 1
	if aK != u {
		g = aK
		goto B
	}
	s = u
	goto b
E:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + al
	w = c + k
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(am)
	an = 255
	if d == am {
		p = an
		X = al
		goto e
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aV)
	x = c
	y = 8415445
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z|A == 0 {
		goto O
	}
	ao = 1
	if z == A {
		x = x + ao
		y = y + ao
		goto N
	}
	if uint32(A) < uint32(z) {
		goto P
	}
	ap = -1
Q:
	aq = ap
R:
	if aq == 0 {
		goto i
	}
	B = c
	C = 8515186
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D|E == 0 {
		goto T
	}
	ar = 1
	if D == E {
		B = B + ar
		C = C + ar
		goto S
	}
	if uint32(E) < uint32(D) {
		goto U
	}
	as = -1
V:
	at = as
W:
	if at == 0 {
		goto i
	}
	au = 4
	F = c
	G = 8402079
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H|I == 0 {
		goto Y
	}
	av = 1
	if H == I {
		F = F + av
		G = G + av
		goto X
	}
	if uint32(I) < uint32(H) {
		goto Z
	}
	aw = -1
aa:
	ax = aw
ab:
	if ax == 0 {
		l = au
		goto a
	}
	J = c
	K = 8513809
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L|N == 0 {
		goto ad
	}
	ay = 1
	if L == N {
		J = J + ay
		K = K + ay
		goto ac
	}
	if uint32(N) < uint32(L) {
		goto ae
	}
	az = -1
af:
	aA = az
ag:
	if aA == 0 {
		l = au
		goto a
	}
	aB = 5
	O = c
	P = 8419783
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q|R == 0 {
		goto ai
	}
	aC = 1
	if Q == R {
		O = O + aC
		P = P + aC
		goto ah
	}
	if uint32(R) < uint32(Q) {
		goto aj
	}
	aD = -1
ak:
	aE = aD
al:
	if aE == 0 {
		l = aB
		goto a
	}
	S = c
	T = 8394919
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if U|V == 0 {
		goto an
	}
	aF = 1
	if U == V {
		S = S + aF
		T = T + aF
		goto am
	}
	if uint32(V) < uint32(U) {
		goto ao
	}
	aG = -1
ap:
	aH = aG
aq:
	if aH == 0 {
		l = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 147
	goto g
F:
	ah = e | 32
	goto G
H:
	v = d
	goto I
J:
	ai = v
	goto K
L:
	aj = v
	goto M
f:
	p = W
	X = 0
	goto e
i:
	aJ = w - d
	if aJ != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1768188258
	W = an
	goto f
O:
	aq = 0
	goto R
P:
	ap = 1
	goto Q
T:
	at = 0
	goto W
U:
	as = 1
	goto V
a:
	aI = w - d
	if aI == 0 {
		W = l
		goto f
	}
	base.MemoryCopy(m, c, d+1, aI)
	W = l
	goto f
Y:
	ax = 0
	goto ab
Z:
	aw = 1
	goto aa
ad:
	aA = 0
	goto ag
ae:
	az = 1
	goto af
ai:
	aE = 0
	goto al
aj:
	aD = 1
	goto ak
an:
	aH = 0
	goto aq
ao:
	aG = 1
	goto ap
ar:
	base.MemoryCopy(m, c|4, d+1, aJ)
	goto as
w:
	aL = i | 32
	goto x
o:
	n = 0
	goto r
p:
	aN = 1
	goto q
s:
	a1 = base.B2i32(0 < n)
	if 0 < n {
		goto at
	}
	aO = r
au:
	if 0 < n {
		goto av
	}
	aP = Y
aw:
	q = aP
	r = aO
	goto l
at:
	aO = Y + 1
	goto au
av:
	aP = q
	goto aw
t:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(aQ)
	t = 1
	goto d
v:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(p)
	t = 1
	goto d
u:
	a3 = 4
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(a3)
	t = 1
	goto d
}
func Fn4809(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, c, G, H, I, J, l, K, n, L, g, N, o, O, p, P int32
	var q, Q, h, R, S, T, U, V, aL, aG, aM, aN, aO, aP, aQ, i int32
	var W, d, X, r, Y, s, Z, t, aa, u, ab, v, ac, ad, ae, af int32
	var ag, w, ah, e, ai, x, aj, y, ak, j, al, z, am, A, an, ao int32
	var ap, aq, ar, B, as, f, at, C, au, D, av, E, aw, F, ax, k int32
	var ay, az, aA, aB, aC, aD, aH, aR, aS, aT, aU, aV, aW, aX, aY, aE int32
	var aI, aZ, a0, a1, a2, a3, a4, a5, a6, aF, aJ, a7, a8, a9, ba, bb int32
	var bc, bd, be int32
	aK = m.G0
	c = aK + -64
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6231(m, c, l1, 64)
	a = m.M
	b = m.StepsLeft
	K = G
	L = I
	N = -16
	O = G
	P = H
	Q = I
	R = H
	T = J
	V = J
	l = K
	n = L
	g = N
	o = O
	p = P
	q = Q
	h = R
	S = T
	U = V
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[125]))))
			aG = 2
			aM = *(*int32)(unsafe.Add(a, uint32(c+aL<<(uint(aG)%32))))
			aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[126]))))
			aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[127]))))
			aP = *(*int32)(unsafe.Add(a, uint32(c+aO<<(uint(aG)%32))))
			aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[128]))))
			K = p
			L = base.I32_rotl(aP+(U+((n^h)&o^h))+1352829926, aQ)
			N = g + 1
			O = h
			P = q
			Q = base.I32_rotl(aM+(p^q^l+S), aN)
			R = n
			T = l
			V = o
			l = K
			n = L
			g = N
			o = O
			p = P
			q = Q
			h = R
			S = T
			U = V
			continue
		}
		break
		break
	}
	W = l
	X = 16
	Y = h
	Z = o
	aa = p
	ab = q
	ac = n
	ae = S
	ag = U
	i = W
	d = X
	r = Y
	s = Z
	t = aa
	u = ab
	v = ac
	ad = ae
	af = ag
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == 32 {
			break
		}
		aF = 2
		aJ = int32(uint32(d)>>(uint(aF)%32)) & 1073741820
		a7 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[129])))
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[130]))))
		a9 = *(*int32)(unsafe.Add(a, uint32(c+a8<<(uint(aF)%32))))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[131]))))
		bb = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[132])))
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))))
		bd = *(*int32)(unsafe.Add(a, uint32(c+bc<<(uint(aF)%32))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[134]))))
		W = t
		X = d + 1
		Y = v
		Z = r
		aa = u
		ab = base.I32_rotl(bb+(bd+((i^t)&u^i+ad)), be)
		ac = base.I32_rotl(a7+(a9+(v|(r^-1)^s+af)), ba)
		ae = i
		ag = s
		i = W
		d = X
		r = Y
		s = Z
		t = aa
		u = ab
		v = ac
		ad = ae
		af = ag
		continue
		break
	}
	ah = i
	ai = 32
	aj = v
	ak = r
	al = s
	am = u
	an = t
	ap = ad
	ar = af
	w = ah
	e = ai
	x = aj
	y = ak
	j = al
	z = am
	A = an
	ao = ap
	aq = ar
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 48 {
			break
		}
		aE = 2
		aI = int32(uint32(e)>>(uint(aE)%32)) & 1073741820
		aZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[129])))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))))
		a1 = *(*int32)(unsafe.Add(a, uint32(c+a0<<(uint(aE)%32))))
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))))
		a3 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[132])))
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))))
		a5 = *(*int32)(unsafe.Add(a, uint32(c+a4<<(uint(aE)%32))))
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[134]))))
		ah = A
		ai = e + 1
		aj = base.I32_rotl(aZ+(a1+((j^y)&x^j+aq)), a2)
		ak = x
		al = y
		am = base.I32_rotl(a3+(a5+(z|(A^-1)^w+ao)), a6)
		an = z
		ap = w
		ar = j
		w = ah
		e = ai
		x = aj
		y = ak
		j = al
		z = am
		A = an
		ao = ap
		aq = ar
		continue
		break
	}
	as = w
	at = 48
	au = x
	av = j
	aw = y
	ax = z
	ay = A
	aA = ao
	aC = aq
	B = as
	f = at
	C = au
	D = av
	E = aw
	F = ax
	k = ay
	az = aA
	aB = aC
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 64 {
			aD = 2
			aH = int32(uint32(f)>>(uint(aD)%32)) & 1073741820
			aR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[129])))
			aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))))
			aT = *(*int32)(unsafe.Add(a, uint32(c+aS<<(uint(aD)%32))))
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))))
			aV = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[132])))
			aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))))
			aX = *(*int32)(unsafe.Add(a, uint32(c+aW<<(uint(aD)%32))))
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))))
			as = k
			at = f + 1
			au = base.I32_rotl(aR+(aT+(E^C^D+aB)), aU)
			av = E
			aw = C
			ax = base.I32_rotl(aV+(aX+((k^F)&B^k+az)), aY)
			ay = F
			aA = B
			aC = D
			B = as
			f = at
			C = au
			D = av
			E = aw
			F = ax
			k = ay
			az = aA
			aB = aC
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + J + E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az + G + C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B + H + aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + I + D
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn4969(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, d, T, U, V, W, c, X, Y, Z, aa, ab, ac, o, ad int32
	var B, C, ae, e, af, ag, ah, ai, f, aj, l, D, ak, E, al, am int32
	var j, an, F, ao, ap, aq, p, q, r, ar, as, s, at, au, G, H int32
	var k, av, I, aw, h, ax, ay, t, J, az, K, i, L, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, u, N, aJ, aK, aL, aM, aN, aO, aP, v int32
	var w, x, aQ, aR, y, aS, aT, aU, z, O, A, P, Q, R, aV, aW int32
	var aX, aY, aZ, a0, a1, S int32
	n = 0
	g = m.G0
	d = g + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = n
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g+-32))) = g + -16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g + -8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g + -4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g + -20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g + -12
	m.StepsLeft = b - 1
	U = Fn2837(m, T, 8522356, g+-48)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	c = Fn4943(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8461777, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if o < 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto j
	}
	C = B * 255
	if o <= C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8495939, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if Y&1 != 0 {
		goto g
	}
	goto f
h:
	m.StepsLeft = b - 1
	Fn2813(m, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	e = Fn4953(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	f = Fn4609(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l != 0 {
		goto k
	}
	D = 8581403
l:
	if l != 0 {
		goto m
	}
	E = 0
n:
	m.StepsLeft = b - 1
	Fn4957(m, f, c, e, D, E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	j = Fn4609(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	Fn4958(m, j, c, e, f, F+16, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = f
	q = f
	r = aq
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4958(m, j, c, e, f, j, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if G != 0 {
		goto q
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	k = Fn4609(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	I = k + 16
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	h = Fn4609(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+44))
	t = 1
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	az = base.I32_div_u_s(ay-t, J)
	K = az + t
	i = t
	L = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(K) {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if P != 0 {
		goto u
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Q != 0 {
		goto w
	}
x:
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if R != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(I+aZ))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a1&64 != 0 {
		goto A
	}
	S = 262
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	goto c
k:
	D = l + 16
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	E = ak
	goto n
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	as = ar ^ 106
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(as)
	s = 1
	p = p + s
	q = q + s
	r = r - s
	goto o
q:
	base.MemoryFill(m, f, int32(0), G)
	goto r
t:
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4957(m, f, c, e, j, L)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32, int32))(m, e, f, aD)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 2 <= uint32(i) {
		goto C
	}
D:
	u = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if u == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if N == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32, int32, int32))(m, e, u+16, N)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32, int32))(m, e, g+-21, 1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32, int32))(m, h, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	v = f
	w = f
	x = aP
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4958(m, h, c, e, f, h, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = z * (i - 1)
	if i == K {
		goto G
	}
	A = z
H:
	if A != 0 {
		goto I
	}
J:
	i = i + 1
	L = z
	goto s
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32, int32))(m, e, h, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto D
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aR = aQ ^ 106
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aR)
	y = 1
	v = v + y
	w = w + y
	x = x - y
	goto E
G:
	A = aU - O
	goto H
I:
	base.MemoryCopy(m, O+I, h, A)
	goto J
u:
	base.MemoryFill(m, f, int32(0), P)
	goto v
w:
	base.MemoryFill(m, h, int32(0), Q)
	goto x
y:
	base.MemoryFill(m, j, int32(0), R)
	goto z
A:
	S = 6
	goto B
}
func Fn5108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ab, c, s, d, t, ac, ad, u, ae, v, af, ag, ah, w, ai int32
	var aj, ak, k, x, al, y, z, A, B, C, am, an, D, E, ao, ap int32
	var aq, F, G, H, l, I, ar, as, at, J, au, av, aw, ax, g, e int32
	var ay, K, L, n, o, N, O, az, aA, P, h, Q, i, R, aB, aC int32
	var aD, aE, aF, S, aG, T, aH, aI, aJ, U, aK, aL, aM, aN, p, aO int32
	var aP, aQ, f, V, aR, aS, q, r, W, aT, aU, aV, X, Y, Z, aa int32
	var aW int32
	var aX, aY int64
	_, _, _ = aj, av, aP
	j = 0
	ab = m.G0
	c = ab - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if d == j {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&64 != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 60
	m.StepsLeft = b - 1
	ao = Fn2837(m, k, 8470410, c+32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == -1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = 0
	G = F
	H = aq
	l = F
k:
	if H&16 != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if I == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	g = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == e {
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ay&1 != 0 {
		goto n
	}
	P = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(h == e)
	if h == e {
		i = Q
		goto e
	}
	if h != 0 {
		P = h
		goto o
	}
	i = Q
e:
	R = i
p:
	if R != 0 {
		goto d
	}
	if l2 == 0 {
		goto q
	}
r:
	aC = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	Fn2776(m, aC, 8456713, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
h:
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	if t != 0 {
		goto s
	}
t:
	u = 0
	m.StepsLeft = b - 1
	Fn4551(m, u, 8408976, u)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[135]))
	if ac == ad {
		goto b
	}
	goto t
a:
	m.StepsLeft = b
	return
i:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah + w
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ag + w
	ai = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	aj = Fn2795(m, ai, 0, 8563084, c+48)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn2807(m, X, Z, 0, Y, aa)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
j:
	if k == 0 {
		goto u
	}
	z = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 8 {
		goto v
	}
	B = z
w:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B
	C = k - 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if am&8 != 0 {
		goto x
	}
	D = 0
y:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	if C != 0 {
		goto z
	}
	E = 0
A:
	G = C
	H = v
	l = E
	goto k
u:
	x = 1
	m.StepsLeft = b - 1
	Fn2806(m, x, -1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = 0
	X = x
	Y = y
	Z = y
	aa = j
	goto f
v:
	if A == 1 {
		B = 0
		goto w
	}
	X = 9
	Y = 19
	Z = 1
	aa = z
	goto f
x:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = an
	goto y
z:
	E = l0 - -64
	goto A
d:
	m.StepsLeft = b - 1
	aE = Fn5050(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if S != 0 {
		goto B
	}
	T = 0
C:
	aH = *(*int32)(unsafe.Add(a, uint32(s-12)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4111(m, aE, T, aH, c - -64, G, l, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if U != 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, _consts[15]))
	if aK != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aN + p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aM + p
	aO = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	aP = Fn2795(m, aO, 0, 8507346, c+p)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	goto d
m:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at + J
	*(*int32)(unsafe.Add(a, uint32(c))) = as + J
	au = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	av = Fn2795(m, au, 0, 8409033, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if K == 0 {
		goto D
	}
	L = K + 1
	n = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = L - 1
	N = 0
	O = base.B2i32(o != N)
	if o == N {
		i = O
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+284))
	aA = *(*int32)(unsafe.Add(a, uint32(az+n)))
	if aA != e {
		L = o
		n = n + 4
		goto E
	}
	i = O
	goto e
D:
	R = 0
	goto p
q:
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto r
B:
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aG
	goto C
g:
	if U != 10 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+64))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V - 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	W = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = W
	aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	if W&65280 == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aU + 1
c:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aV
	aY = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aY
	goto b
F:
	aX = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aX
	m.StepsLeft = b - 1
	Fn4605(m, f)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, c, am, an, ao, ap, x, y, z, aq, ar, h, as, A, B, at int32
	var C, f, au, av, aw, ax, i, d, D, E, F, ay, G, H, az, aA int32
	var j, I, k, aB, l, aC, J, aD, K, L, N, O, aE, aF, aG, n int32
	var P, o, aH, p, aI, Q, aJ, R, S, T, U, aK, aL, aM, aN, V int32
	var aO, e, q, g, r, W, s, aP, t, aQ, X, aR, Y, Z, aa, ab int32
	var aS, aT, aU, ac, aV, u, ad, v, aW, w, aX, ae, aY, af, ag, ah int32
	var ai, aZ, a0, a1, aj, a2, ak, a3 int32
	var a4 int64
	al = m.G0
	c = al - 48
	m.G0 = c
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if am == 11 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if x&4 != 0 {
		goto h
	}
	y = 8502116
i:
	if x&1 != 0 {
		goto j
	}
	z = y
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if ar&33554431 == 0 {
		goto d
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a4
	m.StepsLeft = b - 1
	h = Fn4171(m, c+40)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	d = h
	D = 0
	E = h + 16
l:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if F != 0 {
		goto m
	}
n:
	G = 16
	*(*int32)(unsafe.Add(a, uint32(c+G))) = l1 + G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	if aq&32 != 0 {
		goto o
	}
	H = 8581403
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8569102, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch aA - 6 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	m.StepsLeft = b - 1
	V = Fn4361(m, l2)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = V
	q = V
t:
	g = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto u
	}
	t = g
v:
	m.StepsLeft = b - 1
	Fn4634(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	Z = t
	aa = aR
w:
	if g != 0 {
		goto x
	}
y:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = Z
	if e == 0 {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aT&64 != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = aU - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = ad + 3
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(aW) {
		af = ad
		ag = u
		ah = v
		goto A
	}
	w = v
B:
	m.StepsLeft = b - 1
	Fn4634(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = aY
	ag = ae
	ah = w
A:
	ai = af + ag
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(ai)+18)) = uint8(aZ)
	a0 = int32(*(*uint16)(unsafe.Add(a, _consts[137])))
	*(*uint16)(unsafe.Add(a, uint32(ai)+16)) = uint16(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ah
	if D != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aj&64 != 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto c
	}
	if aj&128 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	ao = Fn2841(m, l2, l1, an)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == -1 {
		goto c
	}
	goto g
a:
	m.StepsLeft = b
	return
h:
	y = 8480924
	goto i
j:
	z = 8514846
	goto k
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if A == 10 {
		goto D
	}
	C = l2
	f = A
E:
	if f == 0 {
		goto F
	}
	if f == 8 {
		goto G
	}
	m.StepsLeft = b - 1
	ax = Fn2802(m, f)
	a = m.M
	b = m.StepsLeft
	i = ax
e:
	d = 0
	D = 1
	E = i
	goto l
D:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	f = at
	goto E
F:
	i = 8464064
	goto e
G:
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	i = aw + 16
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F + 16
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8572788, c+32)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto n
o:
	H = 8569550
	goto p
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = 0
	q = aN
	goto t
s:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto H
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = P + 6
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(aH) {
		R = P
		S = n
		T = o
		goto I
	}
	p = o
J:
	m.StepsLeft = b - 1
	Fn4634(m, l0, p)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = aJ
	S = Q
	T = p
I:
	U = R + S
	aK = int32(*(*uint16)(unsafe.Add(a, _consts[138])))
	*(*uint16)(unsafe.Add(a, uint32(U)+20)) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = T
	goto b
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto K
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = I + 5
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(aB) {
		K = I
		L = j
		N = k
		goto L
	}
	l = k
M:
	m.StepsLeft = b - 1
	Fn4634(m, l0, l)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = aD
	L = J
	N = l
L:
	O = K + L
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	*(*uint8)(unsafe.Add(a, uint32(O)+20)) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = N
	goto b
K:
	l = 5
	goto M
H:
	p = 6
	goto J
u:
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = W + g
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(aP) {
		Y = r
		Z = s
		aa = W
		goto w
	}
	t = s
	goto v
x:
	ab = 16
	base.MemoryCopy(m, Y+aa+ab, q+ab, g)
	goto y
z:
	w = 3
	goto B
C:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn5175(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, a3, a4, a5, C, e, ae, a6, a7, af, a8, ag, l, ah, a9 int32
	var ba, D, E, bb, ai, F, aj, t, u, bc, ak, bd, be, al, G, am int32
	var H, I, J, bf, bg, bh, bi, bj, an, bk, bl, ao, bm, n, ap, bn int32
	var bo, K, L, bp, aq, N, ar, v, w, bq, as, br, bs, at, O, au int32
	var P, av, bt, bu, bv, Q, R, p, d, bw, aw, ax, x, bx, ay, y int32
	var az, by, bz, bA, bB, bC, bD, f, bE, bF, bG, bH, bI, bJ, bK, aA int32
	var bL, bM, bN, aB, bO, o, bP, aC, aD, S, T, aE, aF, bQ, bR, aG int32
	var z, aH, A, aI, bS, bT, aJ, bU, bV, bW, aK, j, aL, g, U, s int32
	var i, aM, bX, bY, bZ, b0, b1, b2, b3, b4, k, aN, q, b5, aO, V int32
	var b6, aP, W, b7, aQ, X, b8, aR, Y, b9, aS, Z, ca, aT, aU, cb int32
	var aa, aV, cc, aW, aX, B, cd, ab, ce, cf, ac, ad, cg, ch, h, ci int32
	var aY, cj, ck, aZ, cl, a0, cm, a1, a2, cn, co, cp, cq int32
	_, _, _, _, _ = a9, bn, bH, bV, cp
	r = m.G0
	c = r + -64
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r + -4
	m.StepsLeft = b - 1
	a4 = Fn2837(m, a3, 8523688, r+-16)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if e == 0 {
		goto v
	}
	ag = e + 84
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ah == 0 {
		goto w
	}
	D = ah
x:
	E = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(E+(bb|D)<<2)))
	if ai == -1 {
		goto f
	}
	F = ai + E
	aj = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if aj == l {
		H = F
		goto g
	}
	t = F
	u = aj
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(bc != D) != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ak != bd {
		goto h
	}
	m.StepsLeft = b - 1
	be = Fn6131(m, u+16, l+16, ak)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		H = t
		goto g
	}
h:
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if al == -1 {
		goto f
	}
	G = al + E
	am = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if am != l {
		t = G
		u = am
		goto y
	}
	H = G
g:
	I = H
z:
	if I != 0 {
		goto A
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C-24))))
	if bj == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(C-32)))
	bk = *(*int32)(unsafe.Add(a, uint32(an)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	m.StepsLeft = b - 1
	ao = m.T0[bl].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ap == 0 {
		goto B
	}
	K = ap
C:
	L = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(L+(bp|K)<<2)))
	if aq == -1 {
		goto i
	}
	N = aq + L
	ar = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ar == n {
		P = N
		goto j
	}
	v = N
	w = ar
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(bq != K) != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if as != br {
		goto k
	}
	m.StepsLeft = b - 1
	bs = Fn6131(m, w+16, n+16, as)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		P = v
		goto j
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if at == -1 {
		goto i
	}
	O = at + L
	au = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if au != n {
		v = O
		w = au
		goto D
	}
	P = O
j:
	av = P
E:
	if av == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn5176(m, e, bt, 0, l1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
v:
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	if ae != 0 {
		goto F
	}
G:
	af = 0
	m.StepsLeft = b - 1
	Fn4551(m, af, 8408976, af)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	a7 = *(*int32)(unsafe.Add(a, _consts[135]))
	if a6 == a7 {
		goto b
	}
	goto G
c:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Q = bv + 16
	m.StepsLeft = b - 1
	R = Fn6152(m, Q, 8550478)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto H
	}
	a1 = Q
	a2 = e
I:
	cn = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 16
	co = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	cp = Fn2795(m, co, 0, 8399179, c)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	a9 = Fn4509(m, l)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l)+8))
	D = ba
	goto x
f:
	I = 0
	goto z
A:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if bf&4 != 0 {
		goto J
	}
K:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn5176(m, e, bh, J, l1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
J:
	bg = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if bg != e {
		goto c
	}
	goto K
B:
	m.StepsLeft = b - 1
	bn = Fn4509(m, n)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	K = bo
	goto C
i:
	av = 0
	goto E
H:
	p = R - Q
	m.StepsLeft = b - 1
	d = Fn4609(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ax = 16
	x = d + ax
	bx = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ay = bx + ax
	y = aw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = ay + y
	if uint32(az) < uint32(ay+p) {
		goto M
	}
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(x+p))) = uint8(bA)
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(x+p))) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	m.StepsLeft = b - 1
	f = Fn4116(m, d)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if f == 0 {
		goto N
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bM&64 != 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = bN - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
l:
	o = R + 2
	if e == f {
		goto m
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bP&1 != 0 {
		goto O
	}
	aG = e
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = base.B2i32(z == f)
	if z == f {
		A = aH
		goto d
	}
	if z != 0 {
		aG = z
		goto P
	}
	A = aH
d:
	aI = A
Q:
	if aI != 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	aJ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bT + aJ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bS + aJ
	bU = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	bV = Fn2795(m, bU, -1, 8431841, r+-32)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
M:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(x+y))) = uint8(bz)
	y = y + 1
	goto L
N:
	bF = *(*int32)(unsafe.Add(a, _consts[15]))
	if bF == 0 {
		goto R
	}
S:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bJ&64 != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = bK - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	bG = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	bH = Fn2795(m, bG, -1, 8399538, r+-48)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto S
m:
	aK = f + 84
	j = bD - p - 2
	aL = 0
	g = 5381
	U = aL
	s = aL
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = o + U
	aM = j + s
	if 8 <= uint32(aM) {
		goto U
	}
	q = o - s
	switch aM - 1 {
	case 0:
		goto V
	case 1:
		aS = g
		Z = q
		goto n
	case 2:
		goto W
	case 3:
		aQ = g
		X = q
		goto o
	case 4:
		goto X
	case 5:
		aO = g
		V = q
		goto p
	case 6:
		goto Y
	default:
		aa = g
	}
Z:
	aV = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aW = aV + (cc|aa)<<2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == -1 {
		goto ab
	}
	B = aX + aV
	cd = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cd != aa|-2147483648 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ab == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ce != j {
		goto e
	}
	m.StepsLeft = b - 1
	cf = Fn6131(m, ab+16, o, j)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		ac = B
		goto q
	}
e:
	aW = B + 12
	goto aa
O:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if aC == 0 {
		goto ac
	}
	aD = aC + 1
	S = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = aD - 1
	aE = 0
	aF = base.B2i32(T != aE)
	if T == aE {
		A = aF
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+284))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+S)))
	if bR != f {
		aD = T
		S = S + 4
		goto ad
	}
	A = aF
	goto d
ac:
	aI = 0
	goto Q
r:
	a1 = o
	a2 = f
	goto I
ae:
	if ac == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if cg&4 != 0 {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	h = Fn4609(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aY = h + 16
	if j != 0 {
		goto ah
	}
ai:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(j+aY))) = uint8(cj)
	m.StepsLeft = b - 1
	Fn5176(m, f, h, ad, l1)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aZ&64 != 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = cl - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto b
	}
	if aZ&128 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
U:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(i+7))))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(i+6))))
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(i+5))))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(i+4))))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(i+3))))
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(i+2))))
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	k = 33
	aN = 8
	g = bX + (bY+(bZ+(b0+(b1+(b2+(b3+(b4+g*k)*k)*k)*k)*k)*k)*k)*k
	U = U + aN
	s = s - aN
	goto T
s:
	cb = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	aa = cb + aT*33
	goto Z
n:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aT = ca + aS*33
	aU = Z + 1
	goto s
t:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aS = b9 + aR*33
	Z = Y + 1
	goto n
o:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aR = b8 + aQ*33
	Y = X + 1
	goto t
u:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aQ = b7 + aP*33
	X = W + 1
	goto o
p:
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aP = b6 + aO*33
	W = V + 1
	goto u
Y:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	aO = b5 + g*33
	V = o - s + 1
	goto p
V:
	aT = g
	aU = q
	goto s
W:
	aR = g
	Y = q
	goto t
X:
	aP = g
	W = q
	goto u
q:
	goto ae
ab:
	ac = 0
	goto q
af:
	ch = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if ch != f {
		goto r
	}
	goto ag
ah:
	base.MemoryCopy(m, aY, o, j)
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn6156(m, h)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5243(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, l, B, an, C, ao, D, f, ap, E, F, G, H, aq, I, d int32
	var J, ar, as, K, at, L, g, r, h, au, N, O, s, t, P, Q int32
	var av, aw, R, n, S, o, T, U, ax, u, V, ay, W, i, az, X int32
	var Y, Z, aA, v, aa, aB, p, aC, aD, q, ab, aE, aF, ac, aG, w int32
	var j, aH, aI, aJ, ad, aK, aL, aM, aN, ae, aO, aP, aQ, c, aR, af int32
	var ag, ah, aS, x, ai, aT, aU, k, aj, aV, aW, y, z, aX, ak, aY int32
	var e, aZ, a0, a1, a2, al, a3, A, a4, a5, a6 int32
	var a7, a8, a9 int64
	_ = aL
	am = m.G0
	l = am - 16
	m.G0 = l
	B = 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an != B {
		goto i
	}
	f = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 8 {
		goto j
	}
	E = 1
	F = 9
	G = f
	H = 18
k:
	m.StepsLeft = b - 1
	Fn2807(m, F, E, 0, H, G)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(I-16)))
	if d == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(L)+16))
	r = I - 12
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if g != h {
		goto m
	}
	u = L
	V = g
n:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V != ay {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W < 16 {
		goto d
	}
	i = W + u
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if az == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X&65280 == 0 {
		p = i
		goto f
	}
	if X&255 == 10 {
		goto o
	}
	v = i
p:
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
	p = v
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l1))) = a7
	goto b
i:
	C = 1
	m.StepsLeft = b - 1
	Fn2806(m, C, C)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		D = 0
		E = D
		F = B
		G = 0
		H = D
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	if J != 0 {
		goto q
	}
r:
	K = 0
	m.StepsLeft = b - 1
	Fn4551(m, K, 8408976, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
q:
	ar = *(*int32)(unsafe.Add(a, uint32(J)+16))
	as = *(*int32)(unsafe.Add(a, _consts[135]))
	if ar == as {
		goto b
	}
	goto r
s:
	a5 = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	Fn2776(m, a5, 8456638, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
d:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aD == ab {
		w = q
		goto g
	}
	if q != 0 {
		goto t
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ac = Fn4428(m, ab+84, aF)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	w = aG
g:
	j = w
w:
	if j == 0 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aH&16 != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if ad == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aK != 0 {
		goto y
	}
h:
	aL = 11252764
	aM = *(*int32)(unsafe.Add(a, _consts[106]))
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, _consts[106])) = aN
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	m.StepsLeft = b - 1
	c = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ae, aO, 0, d+8, l)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = aM
	if c != l {
		goto z
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aU != 10 {
		e = c
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if aj == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj - 1
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if ak&65280 == 0 {
		e = c
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aY + 1
	e = c
c:
	a9 = *(*int64)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l1))) = a9
	goto b
m:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if au&1 != 0 {
		goto B
	}
	R = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(n == h)
	if n == h {
		o = S
		goto e
	}
	if n != 0 {
		R = n
		goto C
	}
	o = S
e:
	T = o
D:
	if T == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+16))
	u = U
	V = ax
	goto n
B:
	N = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if N == 0 {
		goto E
	}
	O = N + 1
	s = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = O - 1
	P = 0
	Q = base.B2i32(t != P)
	if t == P {
		o = Q
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+284))
	aw = *(*int32)(unsafe.Add(a, uint32(av+s)))
	if aw != h {
		O = t
		s = s + 4
		goto F
	}
	o = Q
	goto e
E:
	T = 0
	goto D
o:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = Y + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+17)))
	if aA == 0 {
		p = Z
		goto f
	}
	v = Z
	goto p
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	a1 = Fn2572(m, j, 0, a0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	A = 0
	m.StepsLeft = b - 1
	Fn4111(m, a1, al, a3, l1, A, A, A)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
t:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aE&4 != 0 {
		w = q
		goto g
	}
	goto u
v:
	j = 0
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	Fn2776(m, aI, 8424372, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
z:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af&65280 == 0 {
		e = c
		goto c
	}
	if af&255 == 10 {
		goto G
	}
	x = c
H:
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aT + 1
	e = x
	goto c
G:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = ag + 8
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aS == 0 {
		e = ah
		goto c
	}
	x = ah
	goto H
A:
	a8 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(c))) = a8
	m.StepsLeft = b - 1
	Fn4605(m, k)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = c
	goto c
}
func Fn5354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, R, S, g, T, U, z, V, A, W, X, q, Y, B, Z int32
	var aa, ab, ac, j, k, r, ad, ae, af, l, h, ag, C, D, s, t int32
	var E, F, ah, ai, G, n, H, o, I, J, aj, ak, d, u, al, am int32
	var v, an, ao, K, L, ap, aq, ar, as, at, au, av, N, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, O, aI, e, aJ, f, aK, w int32
	var x, P, aL, aM, aN, aO, Q, p, y, aP, aQ int32
	var aR, aS, aT int64
	_, _ = ax, aE
	i = m.G0
	c = i + -64
	m.G0 = c
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 7 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(af)+16))
	h = *(*int32)(unsafe.Add(a, _consts[142]))
	if l != h {
		goto h
	}
i:
	J = 8437677
j:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	m.StepsLeft = b - 1
	Fn5906(m, 0, 8192, 8414356, i+-32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	if ak != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if u == 11255712 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if aq == 86 {
		goto l
	}
m:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	N = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av + N
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = at + N
	aw = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	ax = Fn2795(m, aw, 0, 8431565, i+-48)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aJ&-50331649 | e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != -1 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn4337(m, i+-16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto c
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = S
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aR
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T == 1 {
		goto p
	}
	m.StepsLeft = b - 1
	A = Fn4449(m, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if X != 1 {
		e = l3
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if Y != 0 {
		goto q
	}
	j = q
	k = A
	r = 775
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if r&65280 == 0 {
		e = l3
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
	e = l3
	goto a
p:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if z&65280 == 0 {
		e = l3
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
	e = l3
	goto a
b:
	m.StepsLeft = b
	return
q:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Z - 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = ac
	k = ab
	r = aa
	goto r
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ag&1 != 0 {
		goto s
	}
	G = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(n == h)
	if n == h {
		o = H
		goto d
	}
	if n != 0 {
		G = n
		goto t
	}
	o = H
d:
	I = o
u:
	if I == 0 {
		J = 8409763
		goto j
	}
	goto i
s:
	C = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if C == 0 {
		goto v
	}
	D = C + 1
	s = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = D - 1
	E = 0
	F = base.B2i32(t != E)
	if t == E {
		o = F
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+284))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+s)))
	if ai != h {
		D = t
		s = s + 4
		goto w
	}
	o = F
	goto d
v:
	I = 0
	goto u
k:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aS
	if l4 != 0 {
		goto x
	}
	v = l3
y:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == an {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	L = v | 33554432
	if K&65280 == 0 {
		e = L
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
	e = L
	goto a
x:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d-40))))
	v = am
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = v | 16777216
	goto a
A:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+19)))
	if aA&16 != 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aT
	if O&65280 == 0 {
		e = l3
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
	e = l3
	goto a
l:
	ar = *(*int32)(unsafe.Add(a, uint32(u)+100))
	if ar == 0 {
		goto A
	}
	goto m
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 16
	aD = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	aE = Fn2795(m, aD, 0, 8431620, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto c
n:
	aK = *(*int32)(unsafe.Add(a, _consts[144]))
	w = aK + f*12
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 4294967293 < uint32(x-1) {
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x)+10)))
	if P == 255 {
		goto e
	}
	aL = P - 1
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(aL)
e:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if f != aM {
		goto C
	}
D:
	aN = *(*int32)(unsafe.Add(a, _consts[145]))
	if aN-1 == f {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = -1
	goto o
C:
	m.StepsLeft = b - 1
	Fn4447(m, f)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	aO = *(*int32)(unsafe.Add(a, _consts[144]))
	Q = 12
	p = f
	y = aO + f*Q - Q
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if aP != 0 {
		goto f
	}
	p = p - 1
	y = y - 12
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[145])) = p
	goto F
f:
	goto H
}
func Fn5691(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, u, G, H, I, J, d, K, L, N, O, v, l, P, Q int32
	var R, S, T, U, w, h, n, o, i, V, p, W, q, x, X, Y int32
	var Z, y, aa, ab, ac, ad, ae, j, af, ag, ah, z, A, ai, B, C int32
	var aj, f, ak, al, am, an, ao, ap, r, aq, D, ar, as, at, g, au int32
	var k, s, av, aw, ax, ay, e, az, aA, aB, E, t, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	_ = aR
	F = m.G0
	c = F - 80
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 76
	m.StepsLeft = b - 1
	H = Fn2837(m, G, 8435482, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if J == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d
	m.StepsLeft = b - 1
	K = Fn1267(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = K
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if N != 120 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if O != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d + 2
	v = c - -64
	m.StepsLeft = b - 1
	l = Fn1273(m, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	R = Fn1274(m, l, c+68, d+Q, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T != 4 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U - 1
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w < 0 {
		goto b
	}
	h = u + -64
	n = w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= 0 {
		goto g
	}
	o = c - -64
	m.StepsLeft = b - 1
	i = Fn1273(m, o)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+68))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if W != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = p + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if base.B2i32(base.B2i32(q == 67)|base.B2i32(q == 114) == 0)&base.B2i32(q != 79) != 0 {
		goto b
	}
	x = c + 68
	X = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Y = Fn1274(m, i, x, d+X, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aa == 44 {
		goto h
	}
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ae != 8 {
		goto d
	}
	j = c + 56
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	ag = Fn5668(m, j, h, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if z != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	B = Fn4488(m, h, ai)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto e
	}
	C = B
k:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	f = aj
l:
	m.StepsLeft = b - 1
	Fn5670(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	r = c + 40
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if aq != 0 {
		goto o
	}
	D = 0
p:
	m.StepsLeft = b - 1
	ar = Fn5666(m, h, ap, D)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	g = at + 28
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4337(m, r)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = n - 1
	goto f
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn1268(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO - aP
	aQ = *(*int32)(unsafe.Add(a, _consts[146]))
	m.StepsLeft = b - 1
	aR = Fn2795(m, aQ, 0, 8422118, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+68))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if az != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aA != 109 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e + 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aB != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e + 3
	E = c - -64
	m.StepsLeft = b - 1
	t = Fn1273(m, E)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	aE = Fn1274(m, t, c+68, d+aD, E)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aG != 7 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn2845(m, u, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn1268(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
s:
	m.StepsLeft = b - 1
	Fn4337(m, c+40)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
d:
	goto s
h:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = y + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	ac = Fn1274(m, c+40, x, d+ab, o)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto d
	}
	goto i
e:
	f = 0
	goto l
j:
	m.StepsLeft = b - 1
	A = Fn4428(m, h, z)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		C = A
		goto k
	}
	goto e
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if al != 0 {
		goto t
	}
u:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	m.StepsLeft = b - 1
	Fn1272(m, c - -64, c+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto n
t:
	m.StepsLeft = b - 1
	Fn1272(m, c - -64, f+8)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto u
o:
	D = r
	goto p
r:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	k = g + 8
	s = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(s < au) {
		aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
		g = aw
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if r == av {
		goto w
	}
x:
	k = k + 4
	s = s + 1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 8
	goto x
}
func Fn5776(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, aa, ab, ac, z, n, ad, g, o, ae, af, ag, A, h int32
	var p, q, e, ah, ai, r, B, C, s, aj, D, ak, al, E, am, an int32
	var t, ao, ap, aq, d, i, u, ar, as, F, G, H, at, I, J, K int32
	var au, v, L, av, j, N, aw, O, ax, ay, w, az, aA, aB, aC, f int32
	var k, x, P, aD, Q, R, S, aE, y, T, aF, l, U, aG, V, aH int32
	var aI, aJ, aK, W, aL, aM, X, aN, aO int32
	var aP, aQ, aR int64
	_, _, _ = ak, aI, aN
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 15
	m.StepsLeft = b - 1
	ab = Fn2837(m, aa, 8515532, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	n = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if base.B2i32(z&1 == n)|base.B2i32(o <= n) == n {
		goto h
	}
	O = 0
	if z&1|base.B2i32(o <= O) == O {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
c:
	aH = *(*int32)(unsafe.Add(a, _consts[147]))
	m.StepsLeft = b - 1
	aI = Fn2846(m, l1, aH)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = aK - 16
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aL
	aR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(W))) = aR
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	aM = *(*int32)(unsafe.Add(a, _consts[143]))
	X = 0
	m.StepsLeft = b - 1
	aN = Fn2795(m, aM, X, 8502138, X)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
h:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ae&4 != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = A + 16
	p = ag * 24
	q = A
	e = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto m
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ah != 0 {
		goto n
	}
	C = e
o:
	s = 24
	h = h + s
	p = p - s
	q = q + s
	e = C
	goto l
d:
	m.StepsLeft = b - 1
	Fn5768(m, c+16, E)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = ap
	i = 0
	u = ao
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ar&4 != 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = as
	G = i
	H = d + 24
r:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if at != 0 {
		goto s
	}
t:
	d = H
	i = G
	u = u - 1
	goto p
k:
	af = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = af
	goto d
m:
	if 2147483647 <= uint32(e) {
		goto j
	}
	E = e + 1
	goto d
u:
	aj = *(*int32)(unsafe.Add(a, _consts[143]))
	D = 0
	m.StepsLeft = b - 1
	ak = Fn2795(m, aj, D, 8411252, D)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	goto u
n:
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ai != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r < 0 {
		goto e
	}
	if uint32(e) < uint32(r) {
		goto v
	}
	B = e
w:
	C = B
	goto o
v:
	B = r
	goto w
q:
	F = i
	G = i + 1
	H = d + 16
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I&65280 == 0 {
		j = d
		goto f
	}
	if I&255 == 10 {
		goto x
	}
	v = d
y:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
	j = v
f:
	aP = *(*int64)(unsafe.Add(a, uint32(j)))
	N = aq + F<<4
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(N))) = aP
	goto t
x:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = J + 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if au == 0 {
		j = K
		goto f
	}
	v = K
	goto y
i:
	m.StepsLeft = b - 1
	Fn5768(m, c+16, o)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = aA
	k = 0
	x = aB
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto c
	}
	P = f + 8
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aD != 0 {
		goto A
	}
	V = k
B:
	f = f + (az<<1&8 ^ 24)
	k = V
	x = x - 1
	goto z
A:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q&65280 == 0 {
		l = f
		goto g
	}
	if Q&255 == 10 {
		goto C
	}
	y = f
D:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aF + 1
	l = y
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(l)))
	U = aC + k<<4
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(U))) = aQ
	V = k + 1
	goto B
C:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = R + 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(R)+17)))
	if aE == 0 {
		l = S
		goto g
	}
	y = S
	goto D
}
func Fn5865(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, c, aK, aL, aM, W, D, E, aN, X, Y, aO, e, aP, k, F int32
	var aQ, aR, Z, aa, aS, l, G, d, aT, ab, aU, f, g, r, aV, ac int32
	var s, H, t, aW, ad, u, I, v, aX, J, w, K, x, aY, ae, af int32
	var i, j, p, aZ, y, L, a0, ag, ah, ai, aj, N, ak, O, n, o int32
	var z, al, a1, am, an, A, a2, P, ao, a3, a4, a5, a6, Q, a7, ap int32
	var a8, h, aq, a9, ba, bb, bc, bd, be, q, bf, bg, ar, bh, bi, as int32
	var bj, bk, bl, bm, bn, bo, at, bp, au, bq, av, br, aw, bs, bt, ax int32
	var ay, bu, bv, R, S, bw, az, T, aA, B, C, bx, aB, by, bz, aC int32
	var U, aD, V, aE, aF, aG, aH, bA, aI, bB int32
	_ = bu
	aJ = m.G0
	c = aJ - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 32
	m.StepsLeft = b - 1
	aL = Fn2837(m, aK, 8568834, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == -1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if W != 0 {
		E = W
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	if D != 0 {
		E = D
		goto h
	}
	X = 9
	Y = 8447543
o:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	e = Fn4417(m, aO, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	k = Y
	F = X
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aQ == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, _consts[15]))
	if aR != 0 {
		goto d
	}
	Z = 44
	m.StepsLeft = b - 1
	aa = Fn6136(m, k, Z)
	a = m.M
	b = m.StepsLeft
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aS == Z {
		goto q
	}
	l = 0
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if l != 0 {
		goto s
	}
	G = F
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	m.StepsLeft = b - 1
	d = Fn4528(m, 0, 8426503, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ab = d + 16
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = ab
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = ab + aU - f
	r = 0
	if base.B2i32(f&3 == r)|base.B2i32(g == r) == r {
		goto v
	}
	i = f
	j = g
	p = base.B2i32(g != r)
e:
	if p == 0 {
		goto i
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(92 == aZ)|base.B2i32(uint32(j) < 4) == 0 {
		goto w
	}
	ak = i
	O = j
x:
	if O == 0 {
		goto i
	}
	n = ak
	o = O
c:
	z = n
	al = o
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 92 == a1 {
		goto z
	}
	am = 1
	an = al - am
	if an != 0 {
		z = z + am
		al = an
		goto y
	}
i:
	A = 0
A:
	if A != 0 {
		goto B
	}
	P = c + 56
	ao = 0
	base.MemoryFill(m, P, ao, int32(40))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a3&64 == ao {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = d
	m.StepsLeft = b - 1
	a5 = Fn5910(m, P, 129)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if Q != 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap&64 == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	h = d
	aq = ap
H:
	if aq&64 == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	m.StepsLeft = b - 1
	ba = Fn4452(m, 11252652, h, c+96)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto K
	}
	q = 0
L:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bf&64 != 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = bg - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
k:
	if q == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	bi = *(*int32)(unsafe.Add(a, _consts[149]))
	as = c + 40
	m.StepsLeft = b - 1
	Fn2987(m, q, as)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = bi
	m.StepsLeft = b - 1
	Fn2437(m, q)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, q)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, _consts[15]))
	if bm == 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn236(m, c+56)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at&64 != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	au = bp - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto g
	}
	if at&128 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
g:
	ax = *(*int32)(unsafe.Add(a, _consts[150]))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ay == 0 {
		goto P
	}
	R = ay
Q:
	S = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = *(*int32)(unsafe.Add(a, uint32(S+(bw|R)<<2)))
	if az == -1 {
		goto l
	}
	T = az + S
	aA = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aA == e {
		V = T
		goto m
	}
	B = T
	C = aA
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if base.B2i32(C == 0)|base.B2i32(bx != R) != 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aB != by {
		goto n
	}
	m.StepsLeft = b - 1
	bz = Fn6131(m, C+16, e+16, aB)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		V = B
		goto m
	}
n:
	aC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aC == -1 {
		goto l
	}
	U = aC + S
	aD = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aD != e {
		B = U
		C = aD
		goto R
	}
	V = U
m:
	aE = V
S:
	if aE != 0 {
		goto d
	}
f:
	if l != 0 {
		goto T
	}
	aF = 0
U:
	if l != 0 {
		goto V
	}
	aG = 0
W:
	k = aF
	F = aG
	goto p
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	aN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	X = aN
	Y = E + 16
	goto o
X:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aH&64 != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = bA - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto b
	}
	if aH&128 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
d:
	goto X
q:
	l = aa
	goto r
s:
	G = l - k
	goto t
v:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aV == 92 {
		goto Z
	}
	ac = 1
	s = g - ac
	H = 0
	t = f + ac
	if base.B2i32(t&3 == H)|base.B2i32(s == H) != 0 {
		i = t
		j = s
		p = base.B2i32(s != H)
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aW == 92 {
		n = t
		o = s
		goto c
	}
	ad = 2
	u = g - ad
	I = 0
	v = f + ad
	if base.B2i32(v&3 == I)|base.B2i32(u == I) != 0 {
		i = v
		j = u
		p = base.B2i32(u != I)
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aX == 92 {
		n = v
		o = u
		goto c
	}
	J = 3
	w = g - J
	K = 0
	x = f + J
	if base.B2i32(x&J == K)|base.B2i32(w == K) != 0 {
		i = x
		j = w
		p = base.B2i32(w != K)
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aY == 92 {
		n = x
		o = w
		goto c
	}
	ae = 4
	af = g - ae
	i = f + ae
	j = af
	p = base.B2i32(af != 0)
	goto e
Z:
	n = f
	o = g
	goto c
w:
	y = i
	L = j
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	ag = a0 ^ 1549556828
	ah = -2139062144
	if (16843008-ag|ag)&ah != ah {
		n = y
		o = L
		goto c
	}
	ai = 4
	aj = y + ai
	N = L - ai
	if 3 < uint32(N) {
		y = aj
		L = N
		goto aa
	}
	ak = aj
	O = N
	goto x
z:
	A = z
	goto A
B:
	a2 = 47
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(a2)
	f = A
	goto u
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
	goto D
O:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
j:
	m.StepsLeft = b - 1
	Fn236(m, c+56)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av&64 != 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = br - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto f
	}
	if av&128 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto f
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h = Q
	aq = a7
	goto H
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + 1
	goto G
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a9 + 1
	goto J
K:
	bc = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c+56, 8)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	q = bd
	goto L
M:
	m.StepsLeft = b - 1
	Fn4337(m, as)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto N
ab:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
P:
	m.StepsLeft = b - 1
	bu = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = bv
	goto Q
l:
	aE = 0
	goto S
T:
	aF = l + 1
	goto U
V:
	aG = F + (G ^ -1)
	goto W
Y:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, J, q, K, L, N, d, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, k, an, f, ao, ap, aq, ar, as, at, au, l, r, av, aw int32
	var ax, s, ay, t, az, aA, aB, aC, u, e, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, v, n, a2, o, a3, h, g, i, a4, a5, a6, a7, a8 int32
	var a9, w, ba, x, bb, bc, y, z, A, p, B, bd, be, C, bf, D int32
	var bg, bh, bi, bj, bk, E, j, F, bl, bm, G int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	_, _, _ = K, Z, aO
	H = m.G0
	c = H - 224
	m.G0 = c
	if l2&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aB&64 != 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC + 1
	u = 262
j:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = u
	e = c + 72
	aD = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aE
	aF = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	aG = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aI
	aJ = 11164580
	bu = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = bv
	m.StepsLeft = b - 1
	Fn59(m, aJ, 4)
	a = m.M
	b = m.StepsLeft
	bw = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = bw
	aK = 11164616
	bx = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = bx
	m.StepsLeft = b - 1
	Fn59(m, aK, 8)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aL
	by = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = bz
	m.StepsLeft = b - 1
	Fn225(m)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aM
	aN = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aN
	aO = 11252080
	bA = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = base.I64_rotl(bA, int64(32))
	aP = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = aP
	aQ = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = aT
	aU = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = aY
	*(*int32)(unsafe.Add(a, _consts[167])) = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn368(m, c+208, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	v = 8
	*(*int32)(unsafe.Add(a, _consts[165])) = v
	n = 0
	m.StepsLeft = b - 1
	Fn4429(m, c+v, n, n, n)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	h = 1
	g = -1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	i = Fn370(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[154]))
	a6 = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	Fn5890(m, o, i, a5, a6, h, l3, c+8)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if a8 != 0 {
		goto k
	}
l:
	if g == -1 {
		goto m
	}
	y = i - 392
	if int32(1)<<(uint(y)%32)&39 != 0 {
		goto n
	}
	z = 0
o:
	if z != 0 {
		j = g
		goto b
	}
	A = g - 1
	if A != 0 {
		j = A
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	B = *(*int32)(unsafe.Add(a, _consts[157]))
	if uint32(B) <= uint32(p) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5890(m, o, 267, p, B-p, h, l3, c+8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
e:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+217)))
	if be == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+208))
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	D = bf - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	Fn4610(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn358(m, c+72)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4476(m, c+8)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2774(m)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
c:
	m.G0 = c + 224
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if I&64 == 0 {
		goto p
	}
	q = 6
q:
	K = 11252105
	L = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	N = 1
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	d = c + 72
	O = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	P = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	Q = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	S = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	T = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	U = 11164580
	bn = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = bo
	m.StepsLeft = b - 1
	Fn59(m, U, 4)
	a = m.M
	b = m.StepsLeft
	bp = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bp
	V = 11164616
	bq = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bq
	m.StepsLeft = b - 1
	Fn59(m, V, 8)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = W
	br = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = bs
	m.StepsLeft = b - 1
	Fn225(m)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = Y
	Z = 11252080
	bt = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = base.I64_rotl(bt, int64(32))
	aa = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ae
	af = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = aj
	*(*int32)(unsafe.Add(a, _consts[167])) = 0
	ak = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn368(m, c+8, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	m.StepsLeft = b - 1
	f = Fn4601(m, 32768)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = f
	*(*int32)(unsafe.Add(a, _consts[175])) = 3730
	*(*int32)(unsafe.Add(a, _consts[165])) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 16
	*(*int32)(unsafe.Add(a, _consts[176])) = c + 56
	m.StepsLeft = b - 1
	ap = Fn348(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+208)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
s:
	as = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	Fn325(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[178]))
	l = au
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if r != 0 {
		l = r
		goto t
	}
	m.StepsLeft = b - 1
	Fn358(m, c+72)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(L)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if ax == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	t = ay - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4610(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J + 1
	q = 262
	goto q
a:
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto s
i:
	u = 6
	goto j
b:
	F = *(*int32)(unsafe.Add(a, _consts[179]))
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if bl != 1 {
		h = F
		g = j
		goto d
	}
	bm = 0
	*(*uint8)(unsafe.Add(a, _consts[180])) = uint8(bm)
	G = F + 1
	*(*int32)(unsafe.Add(a, _consts[179])) = G
	h = G
	g = j
	goto d
m:
	if i == 335 {
		goto u
	}
	E = -1
v:
	j = E
	goto b
k:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if a9 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ba - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4336(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	goto l
n:
	z = base.B2i32(uint32(y) <= 5)
	goto o
u:
	E = 3
	goto v
}
func Fn6054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, q, r, am, C, ba, D, an, E, F, bb, ao, bc, ap, h, s int32
	var aq, i, t, ar, G, bd, H, as, I, J, be, at, bf, au, j, u int32
	var av, aw, ax, v, w, ay, K, bg, L, az, N, O, bh, aA, bi, aB int32
	var k, x, aC, l, g, c, P, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, d, y, Q int32
	var n, aZ, bj, o, bk, e, R, a0, S, T, U, z, a1, V, W, X int32
	var a2, Y, Z, aa, A, a3, ab, ac, ad, bl, a4, p, ae, a5, af, ag int32
	var ah, B, a6, ai, aj, a7, f, a8, bm, bn, bo, a9, ak int32
	var bp int64
	_ = bn
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if al != 0 {
		l = l1
		g = al
		goto e
	}
	q = 8528156
	r = 0
	m.StepsLeft = b - 1
	Fn5996(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn6136(m, q, 61)
	a = m.M
	b = m.StepsLeft
	if q == am {
		goto m
	}
	C = am - q
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[181]))))
	if ba != 0 {
		h = r
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[182]))
	if D == 0 {
		h = r
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if an == 0 {
		h = r
		goto b
	}
	E = an
	F = D + 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bb = Fn6146(m, q, E, C)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto o
	}
p:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if ap != 0 {
		E = ap
		F = F + 4
		goto n
	}
	h = r
b:
	s = h
q:
	if s != 0 {
		goto r
	}
s:
	i = l0*12 + 10416816
	t = 0
	m.StepsLeft = b - 1
	Fn5996(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn6136(m, i, 61)
	a = m.M
	b = m.StepsLeft
	if i == ar {
		goto t
	}
	G = ar - i
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i+G))))
	if bd != 0 {
		j = t
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[182]))
	if H == 0 {
		j = t
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if as == 0 {
		j = t
		goto c
	}
	I = as
	J = H + 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	be = Fn6146(m, i, I, G)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto v
	}
w:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au != 0 {
		I = au
		J = J + 4
		goto u
	}
	j = t
c:
	u = j
x:
	if u != 0 {
		goto y
	}
z:
	aw = 67
	ax = 8551391
	v = 8530177
	w = 0
	m.StepsLeft = b - 1
	Fn5996(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn6136(m, v, 61)
	a = m.M
	b = m.StepsLeft
	if v == ay {
		goto A
	}
	K = ay - v
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[183]))))
	if bg != 0 {
		k = w
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[182]))
	if L == 0 {
		k = w
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if az == 0 {
		k = w
		goto d
	}
	N = az
	O = L + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bh = Fn6146(m, v, N, K)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto C
	}
D:
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if aB != 0 {
		N = aB
		O = O + 4
		goto B
	}
	k = w
d:
	x = k
E:
	if x == 0 {
		c = ax
		P = aw
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aC == 0 {
		c = ax
		P = aw
		goto g
	}
	l = x
	g = aC
e:
	if g == 47 {
		y = l
		Q = g
		n = 0
		goto F
	}
	c = l
	P = g
g:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(aD == 0)|base.B2i32(aD == 47) != 0 {
		d = 1
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if base.B2i32(aE == 0)|base.B2i32(aE == 47) != 0 {
		d = 2
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if base.B2i32(aF == 0)|base.B2i32(aF == 47) != 0 {
		d = 3
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if base.B2i32(aG == 0)|base.B2i32(aG == 47) != 0 {
		d = 4
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if base.B2i32(aH == 0)|base.B2i32(aH == 47) != 0 {
		d = 5
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if base.B2i32(aI == 0)|base.B2i32(aI == 47) != 0 {
		d = 6
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if base.B2i32(aJ == 0)|base.B2i32(aJ == 47) != 0 {
		d = 7
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(aK == 0)|base.B2i32(aK == 47) != 0 {
		d = 8
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if base.B2i32(aL == 0)|base.B2i32(aL == 47) != 0 {
		d = 9
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if base.B2i32(aM == 0)|base.B2i32(aM == 47) != 0 {
		d = 10
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if base.B2i32(aN == 0)|base.B2i32(aN == 47) != 0 {
		d = 11
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if base.B2i32(aO == 0)|base.B2i32(aO == 47) != 0 {
		d = 12
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if base.B2i32(aP == 0)|base.B2i32(aP == 47) != 0 {
		d = 13
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if base.B2i32(aQ == 0)|base.B2i32(aQ == 47) != 0 {
		d = 14
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if base.B2i32(aR == 0)|base.B2i32(aR == 47) != 0 {
		d = 15
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if base.B2i32(aS == 0)|base.B2i32(aS == 47) != 0 {
		d = 16
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if base.B2i32(aT == 0)|base.B2i32(aT == 47) != 0 {
		d = 17
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if base.B2i32(aU == 0)|base.B2i32(aU == 47) != 0 {
		d = 18
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if base.B2i32(aV == 0)|base.B2i32(aV == 47) != 0 {
		d = 19
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if base.B2i32(aW == 0)|base.B2i32(aW == 47) != 0 {
		d = 20
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if base.B2i32(aX == 0)|base.B2i32(aX == 47) != 0 {
		d = 21
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if base.B2i32(aY == 0)|base.B2i32(aY == 47) != 0 {
		d = 22
		goto a
	}
	d = 23
a:
	y = c
	Q = P
	n = d
F:
	aZ = 8551391
	if Q == 46 {
		o = aZ
		goto h
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y+n))))
	if bj != 0 {
		o = aZ
		goto h
	}
	if Q != 67 {
		e = y
		goto G
	}
	o = y
h:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bk == 0 {
		ad = o
		goto i
	}
	e = o
G:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if base.B2i32(R == 0)|base.B2i32(R != a0) != 0 {
		V = R
		W = a0
		goto j
	}
	S = e + 1
	T = 8551392
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if z == 0 {
		V = z
		W = U
		goto j
	}
	a1 = 1
	if z == U {
		S = S + a1
		T = T + a1
		goto H
	}
	V = z
	W = U
j:
	if V-W == 0 {
		ad = e
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	if base.B2i32(X == 0)|base.B2i32(X != a2) != 0 {
		ab = X
		ac = a2
		goto k
	}
	Y = e + 1
	Z = 8519841
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if A == 0 {
		ab = A
		ac = aa
		goto k
	}
	a3 = 1
	if A == aa {
		Y = Y + a3
		Z = Z + a3
		goto I
	}
	ab = A
	ac = aa
k:
	if ab-ac != 0 {
		goto J
	}
	ad = e
i:
	if l0 == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return 0
m:
	s = 0
	goto q
M:
	h = ao + 1
	goto b
o:
	ao = E + C
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bc == 61 {
		goto M
	}
	goto p
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq != 0 {
		l = s
		g = aq
		goto e
	}
	goto s
t:
	u = 0
	goto x
N:
	j = at + 1
	goto c
v:
	at = I + G
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bf == 61 {
		goto N
	}
	goto w
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if av != 0 {
		l = u
		g = av
		goto e
	}
	goto z
A:
	x = 0
	goto E
O:
	k = aA + 1
	goto d
C:
	aA = N + K
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bi == 61 {
		goto O
	}
	goto D
f:
	m.StepsLeft = b
	return ak
J:
	a4 = *(*int32)(unsafe.Add(a, _consts[186]))
	if a4 != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	f = Fn6155(m, 36)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto R
	}
S:
	if l0|f != 0 {
		goto T
	}
	a9 = 10416340
U:
	ak = a9
	goto f
K:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if bl == 46 {
		ak = 10416340
		goto f
	}
	goto L
P:
	p = a4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if base.B2i32(ae == 0)|base.B2i32(ae != a5) != 0 {
		ai = ae
		aj = a5
		goto l
	}
	af = e + 1
	ag = p + 9
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if B == 0 {
		ai = B
		aj = ah
		goto l
	}
	a6 = 1
	if B == ah {
		af = af + a6
		ag = ag + a6
		goto W
	}
	ai = B
	aj = ah
l:
	if ai-aj == 0 {
		ak = p
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if a7 != 0 {
		p = a7
		goto V
	}
	goto Q
R:
	bp = *(*int64)(unsafe.Add(a, _consts[187]))
	*(*int64)(unsafe.Add(a, uint32(f))) = bp
	a8 = f + 8
	if n != 0 {
		goto X
	}
Y:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+n))) = uint8(bm)
	bn = 28034904
	bo = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bo
	*(*int32)(unsafe.Add(a, _consts[186])) = f
	goto S
X:
	base.MemoryCopy(m, a8, e, n)
	goto Y
T:
	a9 = f
	goto U
}
func Fn6071(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, t, Q, R, S, T, U, V, W, aQ, aR, u, d, e, v, X int64
	var w, Y, x, Z, y, aa, ab, aS, aT, ac, aU, ad, z, ae, aV, i int64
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
		goto i
	}
	as = base.B2i32(uint64(Q) < uint64(t))
j:
	if as != 0 {
		av = 1
		goto k
	}
	if l3|f|(t|0) == 0 {
		goto l
	}
	if 0 <= l4&f {
		goto m
	}
	if l4 == f {
		goto n
	}
	au = base.B2i32(f < l4)
o:
	if au != 0 {
		goto p
	}
	av = base.B2i32(l3^f|(l4^f) != 0)
k:
	k = av
b:
	if k == 0 {
		goto e
	}
	R = l4 & 9223372036854775807
	S = 9223090561878065152
	if R == S {
		goto q
	}
	aw = base.B2i32(uint64(S) < uint64(R))
r:
	T = l4 & 9223372036854775807
	U = 9223090561878065152
	if T == U {
		goto s
	}
	ax = base.B2i32(uint64(U) < uint64(T))
t:
	if aw|ax != 0 {
		goto e
	}
	ay = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	az = 32767
	L = ay & az
	if L != az {
		goto u
	}
e:
	m.StepsLeft = a - 1
	Fn6168(m, b+16, l1, l2, l3, l4)
	c = m.M
	a = m.StepsLeft
	V = *(*int64)(unsafe.Add(c, uint32(b)+16))
	W = *(*int64)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn6164(m, b, V, W, V, W)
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
u:
	u = 9223372036854775807
	d = l2 & u
	e = l4 & u
	aA = 1
	v = d & u
	X = 9223090561878065152
	if v == X {
		goto v
	}
	aB = base.B2i32(uint64(X) < uint64(v))
w:
	if aB != 0 {
		N = aA
		goto f
	}
	w = e & 9223372036854775807
	Y = 9223090561878065152
	if w == Y {
		goto x
	}
	aC = base.B2i32(uint64(Y) < uint64(w))
y:
	if aC != 0 {
		N = aA
		goto f
	}
	if l1|l3|(v|w) == 0 {
		goto z
	}
	if 0 <= d&e {
		goto A
	}
	if d == e {
		goto B
	}
	aE = base.B2i32(e < d)
C:
	if aE != 0 {
		goto D
	}
	N = base.B2i32(l1^l3|(d^e) != 0)
f:
	l = N
c:
	if l <= 0 {
		goto E
	}
	aK = base.I32_wrap_i64(int64(uint64(l4)>>48)) & 32767
	if L != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn6168(m, b+96, l1, d, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ac = *(*int64)(unsafe.Add(c, uint32(b)+104))
	aU = *(*int64)(unsafe.Add(c, uint32(b)+96))
	q = base.I32_wrap_i64(int64(uint64(ac)>>48)) - 120
	ad = ac
	z = aU
G:
	if aK == 0 {
		goto H
	}
	i = l3
	r = aK
	af = e
I:
	ag = 281474976710655
	ah = 281474976710656
	ai = af&ag | ah
	aj = ad&ag | ah
	if r < q {
		goto J
	}
	o = z
	P = q
	E = aj
K:
	F = E - ai - base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(i)))
	if F < 0 {
		goto L
	}
	an = o - i
	if F|an != 0 {
		G = an
		p = F
		goto g
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn6168(m, b+48, l1, l2, ao, ao)
	c = m.M
	a = m.StepsLeft
	aY = *(*int64)(unsafe.Add(c, uint32(b)+56))
	aZ = *(*int64)(unsafe.Add(c, uint32(b)+48))
	g = aY
	h = aZ
	goto a
i:
	as = base.B2i32(l3 != f)
	goto j
l:
	k = 0
	goto b
m:
	if l4 == f {
		goto M
	}
	at = base.B2i32(l4 < f)
N:
	if at != 0 {
		goto O
	}
	k = base.B2i32(l3^f|(l4^f) != 0)
	goto b
M:
	at = base.B2i32(uint64(l3) < uint64(f))
	goto N
O:
	k = -1
	goto b
n:
	au = base.B2i32(uint64(f) < uint64(l3))
	goto o
p:
	k = -1
	goto b
q:
	aw = base.B2i32(l3 != 0)
	goto r
s:
	ax = base.B2i32(l3 != 0)
	goto t
v:
	aB = base.B2i32(l1 != 0)
	goto w
x:
	aC = base.B2i32(l3 != 0)
	goto y
z:
	l = 0
	goto c
A:
	if d == e {
		goto P
	}
	aD = base.B2i32(d < e)
Q:
	if aD != 0 {
		goto R
	}
	l = base.B2i32(l1^l3|(d^e) != 0)
	goto c
P:
	aD = base.B2i32(uint64(l1) < uint64(l3))
	goto Q
R:
	l = -1
	goto c
B:
	aE = base.B2i32(uint64(l3) < uint64(l1))
	goto C
D:
	l = -1
	goto c
E:
	aF = 1
	x = d & 9223372036854775807
	Z = 9223090561878065152
	if x == Z {
		goto S
	}
	aG = base.B2i32(uint64(Z) < uint64(x))
T:
	if aG != 0 {
		O = aF
		goto h
	}
	y = e & 9223372036854775807
	aa = 9223090561878065152
	if y == aa {
		goto U
	}
	aH = base.B2i32(uint64(aa) < uint64(y))
V:
	if aH != 0 {
		O = aF
		goto h
	}
	if l1|l3|(x|y) == 0 {
		goto W
	}
	if 0 <= d&e {
		goto X
	}
	if d == e {
		goto Y
	}
	aJ = base.B2i32(e < d)
Z:
	if aJ != 0 {
		goto aa
	}
	O = base.B2i32(l1^l3|(d^e) != 0)
h:
	n = O
d:
	if n != 0 {
		goto ab
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn6168(m, b+112, l1, l2, ab, ab)
	c = m.M
	a = m.StepsLeft
	aS = *(*int64)(unsafe.Add(c, uint32(b)+120))
	aT = *(*int64)(unsafe.Add(c, uint32(b)+112))
	g = aS
	h = aT
	goto a
S:
	aG = base.B2i32(l1 != 0)
	goto T
U:
	aH = base.B2i32(l3 != 0)
	goto V
W:
	n = 0
	goto d
X:
	if d == e {
		goto ac
	}
	aI = base.B2i32(d < e)
ad:
	if aI != 0 {
		goto ae
	}
	n = base.B2i32(l1^l3|(d^e) != 0)
	goto d
ac:
	aI = base.B2i32(uint64(l1) < uint64(l3))
	goto ad
ae:
	n = -1
	goto d
Y:
	aJ = base.B2i32(uint64(l3) < uint64(l1))
	goto Z
aa:
	n = -1
	goto d
ab:
	g = l2
	h = l1
	goto a
F:
	q = L
	ad = d
	z = l1
	goto G
H:
	m.StepsLeft = a - 1
	Fn6168(m, b+80, l3, e, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ae = *(*int64)(unsafe.Add(c, uint32(b)+88))
	aV = *(*int64)(unsafe.Add(c, uint32(b)+80))
	i = aV
	r = base.I32_wrap_i64(int64(uint64(ae)>>48)) - 120
	af = ae
	goto I
J:
	j = z
	aL = q
	A = aj
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A - ai - base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(i)))
	if 0 <= B {
		goto ag
	}
	al = j
	D = A<<1 | int64(uint64(j)>>63)
ah:
	am = al << 1
	aM = aL - 1
	if r < aM {
		j = am
		aL = aM
		A = D
		goto af
	}
	o = am
	P = r
	E = D
	goto K
ag:
	C = j - i
	if B|C != 0 {
		al = C
		D = B<<1 | int64(uint64(C)>>63)
		goto ah
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn6168(m, b+32, l1, l2, ak, ak)
	c = m.M
	a = m.StepsLeft
	aW = *(*int64)(unsafe.Add(c, uint32(b)+40))
	aX = *(*int64)(unsafe.Add(c, uint32(b)+32))
	g = aW
	h = aX
	goto a
g:
	if uint64(p) <= 281474976710655 {
		goto ai
	}
	J = G
	s = P
	K = p
aj:
	aP = ay & 32768
	if s <= 0 {
		goto ak
	}
	g = K&281474976710655 | base.I64_extend_i32_u(s|aP)<<48
	h = J
	goto a
L:
	G = o
	p = E
	goto g
ai:
	H = G
	aN = P
	ap = p
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = aN - 1
	aq = 1
	ar = H << (uint(aq) % 64)
	I = int64(uint64(H)>>63) | ap<<(uint(aq)%64)
	if uint64(I) < 281474976710656 {
		H = ar
		aN = aO
		ap = I
		goto al
	}
	J = ar
	s = aO
	K = I
	goto aj
ak:
	m.StepsLeft = a - 1
	Fn6168(m, b - -64, J, K&281474976710655|base.I64_extend_i32_u(s+120|aP)<<48, 0, 4577627546245398528)
	c = m.M
	a = m.StepsLeft
	a0 = *(*int64)(unsafe.Add(c, uint32(b)+72))
	a1 = *(*int64)(unsafe.Add(c, uint32(b)+64))
	g = a0
	h = a1
	goto a
}
func Fn6123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, au, d, i, s, S, av, f, aw, ax, T, U, ay, V, az, aA int32
	var aB, aC, t, W, E, X, F, j, G, u, Y, Z, aa, ab, e, k int32
	var g, H, l, v, ac, aD, h, aE, aF, aG, ad, aH, aI, aJ, aK, w int32
	var ae, af, ag, I, n, J, K, x, ah, ai, aj, ak, al, o, p, q int32
	var L, N, y, am, z, an, ao, c, ap, A, aL, r, O, aq, ar, P int32
	var Q, B, as, aM, at, C, D, aN int32
	R = 0
	au = m.G0
	d = au - 496
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	i = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(b, uint32(l3)))
	if base.B2i32(i == R)&base.B2i32(s == 1) != 0 {
		goto e
	}
	S = l6 + l4<<2
	av = *(*int32)(unsafe.Add(b, uint32(S)))
	f = l0 - av
	m.StepsLeft = a - 1
	aw = Fn6125(m, f, l0, l2)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw <= 0 {
		goto e
	}
	T = 0
	U = T - l1
	if l5|base.B2i32(l4 < 2) == T {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	t = base.I32_ctz(s - 1)
	if t != 0 {
		goto l
	}
	W = base.I32_ctz(i)
	if W == 0 {
		goto m
	}
	E = W + 32
n:
	F = E
	j = E - 32
	G = i
	u = R
f:
	Y = l4 + F
	Z = int32(uint32(u) >> (uint(j) % 32))
	aa = 0
	ab = int32(int64(u<<(uint(32-j)%32)) | int64(int32(uint32(G)>>(uint(j)%32))))
	if base.B2i32(Z == aa)&base.B2i32(ab == 1) == aa {
		goto o
	}
	L = Y
	N = f
	y = 2
p:
	am = d + y<<2
	*(*int32)(unsafe.Add(b, uint32(am))) = d + 240
	if l1 == 0 {
		C = L
		D = N
		goto b
	}
	z = l1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = *(*int32)(unsafe.Add(b, uint32(d)))
	ao = 256
	if uint32(ao) <= uint32(z) {
		goto r
	}
	c = z
s:
	ap = 0
	A = base.B2i32(c == ap)
	if A == ap {
		goto t
	}
u:
	r = d
	O = an
	aq = y & -2
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = r + 4
	P = *(*int32)(unsafe.Add(b, uint32(ar)))
	if A == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(b, uint32(r))) = O + c
	Q = r + 8
	B = *(*int32)(unsafe.Add(b, uint32(Q)))
	if A == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(b, uint32(ar))) = c + P
	as = aq - 2
	if as != 0 {
		r = Q
		O = B
		aq = as
		goto v
	}
	if y&1 != 0 {
		goto A
	}
B:
	at = z - c
	if at != 0 {
		z = at
		goto q
	}
	C = L
	D = N
b:
	m.StepsLeft = a - 1
	Fn6122(m, D, l1, l2, C, l6)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
C:
	m.G0 = d + 496
	m.StepsLeft = a
	return
m:
	X = 0
	F = X
	j = X
	G = s
	u = i
	goto f
c:
	C = l4
	D = l0
	goto b
e:
	if l5 != 0 {
		goto C
	}
	goto c
a:
	m.StepsLeft = a
	return
j:
	ay = *(*int32)(unsafe.Add(b, uint32(S-8)))
	V = l0 + U
	m.StepsLeft = a - 1
	az = Fn6125(m, V, f, l2)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= az {
		goto c
	}
	m.StepsLeft = a - 1
	aB = Fn6125(m, V-ay, f, l2)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		goto c
	}
	goto k
l:
	if 31 < uint32(t) {
		E = 32
		goto n
	}
	F = t
	j = t
	G = s
	u = i
	goto f
o:
	e = Y
	k = Z
	g = f
	H = d | 8
	l = 2
	v = ab
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = l6 + e<<2
	aD = *(*int32)(unsafe.Add(b, uint32(ac)))
	h = g - aD
	m.StepsLeft = a - 1
	aE = Fn6125(m, h, l0, l2)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto E
	}
	if e < 2 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(b, uint32(ac-8)))
	ad = g + U
	m.StepsLeft = a - 1
	aH = Fn6125(m, ad, h, l2)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 <= aH {
		goto F
	}
	m.StepsLeft = a - 1
	aJ = Fn6125(m, ad-aG, h, l2)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		goto g
	}
	o = e
	p = g
	q = l
d:
	if uint32(q) < 2 {
		C = o
		D = p
		goto b
	}
	L = o
	N = p
	y = q
	goto p
E:
	o = e
	p = g
	q = l
	goto d
g:
	*(*int32)(unsafe.Add(b, uint32(H))) = h
	w = base.I32_ctz(v - 1)
	if w == 0 {
		goto G
	}
	ag = 32
	if uint32(ag) <= uint32(w) {
		I = ag
		goto h
	}
	n = w
	J = v
	K = w
	x = k
i:
	ah = 1
	ai = l + ah
	aj = e + K
	ak = int32(int64(x<<(uint(32-n)%32)) | int64(int32(uint32(J)>>(uint(n)%32))))
	al = int32(uint32(x) >> (uint(n) % 32))
	if base.B2i32(ak != ah)|al != 0 {
		e = aj
		k = al
		g = h
		H = H + 4
		l = ai
		v = ak
		goto D
	}
	o = aj
	p = h
	q = ai
	goto d
F:
	o = e
	p = g
	q = l
	goto d
h:
	n = I - 32
	J = k
	K = I
	x = 0
	goto i
G:
	ae = base.I32_ctz(k)
	if ae == 0 {
		af = 0
		n = af
		J = v
		K = af
		x = k
		goto i
	}
	I = ae + 32
	goto h
r:
	c = ao
	goto s
t:
	aL = *(*int32)(unsafe.Add(b, uint32(am)))
	base.MemoryCopy(m, aL, an, c)
	goto u
w:
	base.MemoryCopy(m, O, P, c)
	goto x
y:
	base.MemoryCopy(m, P, B, c)
	goto z
A:
	if A == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(b, uint32(Q))) = B + c
	goto B
H:
	aM = *(*int32)(unsafe.Add(b, uint32(r+12)))
	base.MemoryCopy(m, B, aM, c)
	goto I
}
func Fn6124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var R, ar, a, w, n, S, as, at, T, x, au, av, U, e, V, d int32
	var o, y, i, W, X, aw, z, Y, Z, f, ax, ay, az, aa, ab, aA int32
	var ac, p, A, ad, B, j, q, C, D, E, r, F, aB, ae, af, ag int32
	var g, h, k, s, t, ah, ai, aj, ak, G, al, u, H, I, aC, am int32
	var aD, an, J, aE, aF, aG, K, L, N, l, v, ao, ap, O, P, Q int32
	var aq int32
	_ = aA
	R = 0
	ar = m.G0
	a = ar - 208
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 1
	w = l1 * l2
	if w == R {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	n = a + 16
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = n + 4
	as = *(*int32)(unsafe.Add(b, uint32(S)))
	at = *(*int32)(unsafe.Add(b, uint32(n)))
	T = as + (at + l2)
	*(*int32)(unsafe.Add(b, uint32(n+8))) = T
	if uint32(T) < uint32(w) {
		n = S
		goto f
	}
	x = w - l2
	if x <= 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(b, uint32(a)+12))
	av = *(*int32)(unsafe.Add(b, uint32(a)+8))
	U = 1
	e = U
	V = au
	d = U
	o = R
	y = x
	i = l0
	W = av
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = 3
	if e&X == X {
		goto i
	}
	Z = a + 16
	f = d - 1
	ax = *(*int32)(unsafe.Add(b, uint32(Z+f<<2)))
	if uint32(y) <= uint32(ax) {
		goto j
	}
	m.StepsLeft = c - 1
	Fn6122(m, i, l2, l3, d, a+16)
	b = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
k:
	if d == 1 {
		goto l
	}
	aA = base.B2i32(31 < uint32(f))
	if 31 < uint32(f) {
		goto m
	}
	ac = V
n:
	if 31 < uint32(f) {
		goto o
	}
	p = f
p:
	if 31 < uint32(f) {
		goto q
	}
	A = e
r:
	ad = int32(int64(ac<<(uint(p)%32)) | int64(int32(uint32(A)>>(uint(32-p)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ad
	B = A << (uint(p) % 32)
	j = ad
	q = 1
d:
	C = B | 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = C
	D = i + l2
	if uint32(D) < uint32(x+l0) {
		e = C
		V = j
		d = q
		o = j
		y = y - l2
		i = D
		W = C
		goto h
	}
	E = j
	r = q
	F = D
s:
	m.StepsLeft = c - 1
	Fn6123(m, F, l2, l3, a+8, r, 0, a+16)
	b = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ae = 1
	af = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if base.B2i32(r != ae)|base.B2i32(af != ae)|E == 0 {
		goto c
	}
	ag = 0 - l2
	g = af
	h = E
	k = r
	s = F + ag
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if k <= 1 {
		goto u
	}
	ak = int32(uint32(g) >> 30)
	G = 2
	al = ak | h<<(uint(G)%32)
	u = 1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = int32(uint32(al) >> (uint(u) % 32))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g<<(uint(u)%32)&2147483646 | ak<<31 ^ 3
	H = a + 16
	I = k - G
	aC = *(*int32)(unsafe.Add(b, uint32(H+I<<(uint(G)%32))))
	am = a + 8
	m.StepsLeft = c - 1
	Fn6123(m, s-aC, l2, l3, am, k-u, u, H)
	b = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = al&-2 | int32(uint32(an)>>31)
	J = 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = an<<(uint(J)%32) | J
	m.StepsLeft = c - 1
	Fn6123(m, s, l2, l3, am, I, J, H)
	b = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(a)+12))
	aG = *(*int32)(unsafe.Add(b, uint32(a)+8))
	O = aG
	P = aF
	Q = I
v:
	aq = 1
	if P|(base.B2i32(Q != aq)|base.B2i32(O != aq)) != 0 {
		g = O
		h = P
		k = Q
		s = s + ag
		goto t
	}
c:
	m.G0 = a + 208
	m.StepsLeft = c
	return
g:
	E = 0
	r = 1
	F = l0
	goto s
i:
	m.StepsLeft = c - 1
	Fn6122(m, i, l2, l3, d, a+16)
	b = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		z = 2
		Y = int32(uint32(o) >> (uint(z) % 32))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = Y
		B = o<<30 | int32(uint32(e)>>(uint(z)%32))
		j = Y
		q = d + z
		goto d
	}
a:
	m.StepsLeft = c
	return
j:
	m.StepsLeft = c - 1
	Fn6123(m, i, l2, l3, a+8, d, 0, Z)
	b = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto k
l:
	aa = 1
	ab = o<<(uint(aa)%32) | int32(uint32(e)>>31)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ab
	B = e << (uint(aa) % 32)
	j = ab
	q = 0
	goto d
m:
	ac = W
	goto n
o:
	p = d - 33
	goto p
q:
	A = 0
	goto r
b:
	ao = int32(uint32(v) >> (uint(l) % 32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ao
	ap = int32(int64(v<<(uint(32-l)%32)) | int64(int32(uint32(L)>>(uint(l)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = ap
	O = ap
	P = ao
	Q = k + N
	goto v
e:
	L = h
	N = K
	l = K - 32
	v = 0
	goto b
u:
	t = base.I32_ctz(g - 1)
	if t == 0 {
		goto w
	}
	aj = 32
	if uint32(aj) <= uint32(t) {
		K = aj
		goto e
	}
	L = g
	N = t
	l = t
	v = h
	goto b
w:
	ah = base.I32_ctz(h)
	if ah == 0 {
		ai = 0
		L = g
		N = ai
		l = ai
		v = h
		goto b
	}
	K = ah + 32
	goto e
}
