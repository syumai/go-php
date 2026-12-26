package p18

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p12"
	"math"
	"unsafe"
)

func Fn83(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var h, b, D, j, f, l, n, E, ab, ac, ad, r, F, c, ae, af int32
	var s, G, i, ag, ah, H, ai, t, d, I, aj, u, ak, al, am, an int32
	var ao, ap, J, aq, ar, as, K, L, at, M, v, N, au, w, O, P int32
	var x, g, y, z, Q, R, A, B, e, av, aw, k, ax, ay, S, az int32
	var aA, T, U, aB, aC, V, C, o, W, aD, aE, aF, p, X, aG, aH int32
	var Y, q, Z, aI, aa, aJ int32
	h = 0 - l2
	b = l0
	D = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = b + l2
	f = D
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 16 < uint32(f) {
		goto i
	}
	switch f {
	case 0, 1:
		goto b
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	w = 0 - l2
	O = b + l2*6
	P = b + l2
	x = b
	g = P
	y = 0
	z = b - l2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(O) <= uint32(g) {
		goto o
	}
	m.StepsLeft = a - 1
	aE = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, g+w, g)
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto d
	}
	p = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == y {
		Y = b
		goto q
	}
	X = p - l2
	m.StepsLeft = a - 1
	aG = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, p+z, g)
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 0 < aG {
		p = X
		goto p
	}
	Y = X + g
q:
	q = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = q + l2
	if uint32(Z) <= uint32(Y) {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, Z, q)
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = q + w
	goto r
i:
	l = b + f*l2
	n = b + int32(uint32(f)>>1)*l2
	if 1024 <= uint32(f) {
		goto s
	}
	m.StepsLeft = a - 1
	Fn82(m, b, n, h+l, l3, l4)
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
t:
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, j, n)
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = h + l
	F = j + l2
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = F
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ae = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, j, c)
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 < ae {
		goto w
	}
	G = r + h
	if c == G {
		d = c
		goto c
	}
	i = G
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ag = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, i, j)
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < ag {
		goto y
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, c, i)
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = l2 + c
	if i != t {
		r = i
		F = t
		goto u
	}
	d = t
c:
	I = d + h
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, j, I)
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = l - d
	if I-b < u {
		goto z
	}
	an = base.I32_div_u_s(u, l2)
	m.StepsLeft = a - 1
	Fn83(m, d, an, l2, l3, l4)
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = base.I32_div_u_s(d-b, l2)
	f = ap - 1
	goto h
s:
	E = int32(uint32(f)>>2) * l2
	m.StepsLeft = a - 1
	Fn81(m, b, b+E, n, E+n, h+l, l3, l4)
	a = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		goto t
	}
a:
	m.StepsLeft = a
	return
w:
	s = l2 + c
	if s != r {
		c = s
		goto v
	}
	d = s
	goto c
y:
	H = i + h
	if H != c {
		i = H
		goto x
	}
	d = c
	goto c
z:
	ak = base.I32_div_u_s(d-b, l2)
	m.StepsLeft = a - 1
	Fn83(m, b, ak-1, l2, l3, l4)
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = base.I32_div_u_s(u, l2)
	b = d
	D = am
	goto g
b:
	m.StepsLeft = a
	return
k:
	aa = b + l2
	m.StepsLeft = a - 1
	Fn82(m, b, aa, aa+l2, l3, l4)
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
m:
	M = b + l2
	v = l2 << 1
	N = b + v
	m.StepsLeft = a - 1
	Fn81(m, b, M, N, v+M, N+v, l3, l4)
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
l:
	K = b + l2
	L = l2 << 1
	m.StepsLeft = a - 1
	Fn80(m, b, K, b+L, K+L, l3, l4)
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
j:
	J = b + l2
	m.StepsLeft = a - 1
	aq = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b, J)
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, b, J)
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
o:
	Q = 0
	R = l2 << 2
	A = Q
	B = b + l2*5
	e = O
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b+l2*f) <= uint32(e) {
		goto b
	}
	m.StepsLeft = a - 1
	av = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, e+w, e)
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto e
	}
	k = A
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ax = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, k+(b+l2*3), e)
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto C
	}
	if k == l2*-3 {
		C = b
		goto f
	}
	U = k - l2<<1
	if Q-R != U {
		k = U
		goto B
	}
	m.StepsLeft = a - 1
	aB = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, e, b)
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 < aB {
		goto D
	}
	V = b
E:
	C = V
f:
	o = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = o + e
	if uint32(W) <= uint32(C) {
		goto e
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, W, o+B)
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = o - l2
	goto F
e:
	A = A + l2
	B = l2 + B
	e = l2 + e
	goto A
C:
	S = k + (b + R)
	m.StepsLeft = a - 1
	az = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, S, e)
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az <= 0 {
		goto G
	}
	T = 0
H:
	C = T + S
	goto f
G:
	T = l2
	goto H
D:
	V = P
	goto E
d:
	x = x + l2
	g = l2 + g
	y = y - l2
	z = l2 + z
	goto n
}
func Fn246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aE, h, q, S, T, aF, d, aG, aH, A, B, aI, C, aJ, r int32
	var D, E, aK, U, F, V, W, aL, aM, s, G, aN, i, X, l, aO int32
	var aP, g, aQ, t, aR, u, aS, Y, v, aT, H, n, Z, aa, ab, ac int32
	var I, ad, ae, af, J, ag, ah, aU, p, o, c, aV, ai, aj, ak, aW int32
	var aX, K, L, aY, al, N, am, w, x, aZ, an, a0, a1, ao, O, ap int32
	var P, Q, a2, a3, aq, a4, ar, a5, e, a6, a7, a8, a9, ba, bb, bc int32
	var bd, as, be, bf, bg, at, bh, au, bi, av, bj, y, bk, bl, j, aw int32
	var R, bm, bn, f, ax, ay, az, aA, bo, k, bp, bq, br, bs, bt, bu int32
	var bv, bw, aB, bx, aC, by, bz, bA, bB, bC, aD, bD int32
	var bE int64
	_, _, _ = aO, aW, a9
	z = 0
	aE = m.G0
	h = aE - 32
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 == z {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if S == 0 {
		goto g
	}
	T = S + 24
n:
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	d = Fn4431(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4435(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = q
	B = z
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	C = Fn4609(m, B)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = q
	D = C
	E = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto r
	}
	U = q + 84
	F = E
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < F {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4610(m, C)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if l3 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	j = bl
	aw = 0
	R = bk
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto f
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if bm&4 != 0 {
		goto v
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+20))
	f = bn
	ax = j + 24
w:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if base.B2i32(ay == 12)|base.B2i32(ay == 0) != 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = az + 1
	bE = *(*int64)(unsafe.Add(a, uint32(j)))
	aA = az * 24
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = aA + bo
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(k))) = bE
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bq&64 != 0 {
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = br & -17
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bs&64 == 0 {
		goto y
	}
z:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bu == 0 {
		bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
		m.StepsLeft = b - 1
		bw = Fn4510(m, f+16, bv)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = bw
	}
x:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aB
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = (aB | bx) << 2
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(aC+by)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bA+aC))) = aA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bB + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if bC == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bD + 1
h:
	j = ax
	aw = f
	R = R - 1
	goto u
g:
	T = q + 20
	goto n
a:
	m.StepsLeft = b
	return 0
p:
	aI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	A = aI
	B = B + 4
	goto o
A:
	m.StepsLeft = b
	return d
r:
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	r = aK
	D = D + 4
	E = E + 1
	goto q
t:
	V = F - 1
	W = *(*int32)(unsafe.Add(a, uint32(C+V<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(W)+104))
	aM = *(*int32)(unsafe.Add(a, uint32(W)+100))
	s = aM
	G = aL * 24
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		F = V
		goto s
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if aN == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if X&16 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X&2 == 0 {
		e = l
		goto c
	}
	m.StepsLeft = b - 1
	aO = Fn4173(m, l, h+16, h+12, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if g&3 == 0 {
		n = g
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aQ == 0 {
		goto C
	}
	t = g + 1
	if t&3 == 0 {
		n = t
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR == 0 {
		p = t
		goto e
	}
	u = g + 2
	if u&3 == 0 {
		n = u
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aS == 0 {
		p = u
		goto e
	}
	Y = 3
	v = g + Y
	if v&Y == 0 {
		n = v
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aT == 0 {
		p = v
		goto e
	}
	H = g + 4
	if H&3 != 0 {
		p = H
		goto e
	}
	n = H
d:
	Z = n - 5
	aa = n - 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 4
	ac = Z + ab
	I = aa + ab
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	ae = -2139062144
	if (16843008-ad|ad)&ae == ae {
		Z = ac
		aa = I
		goto D
	}
	af = ac
	J = I
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	ah = af + ag
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aU != 0 {
		af = ah
		J = J + ag
		goto E
	}
	p = ah
e:
	o = p - g
F:
	m.StepsLeft = b - 1
	c = Fn4609(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	ai = c + 16
	if o != 0 {
		goto G
	}
H:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(o+ai))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak == aj {
		goto I
	}
	K = ak
J:
	L = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	al = *(*int32)(unsafe.Add(a, uint32(L+(aY|K)<<2)))
	if al == -1 {
		goto i
	}
	N = al + L
	am = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if am == c {
		P = N
		goto j
	}
	w = N
	x = am
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(aZ != K) != 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an != a0 {
		goto k
	}
	m.StepsLeft = b - 1
	a1 = Fn6131(m, x+16, c+16, an)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		P = w
		goto j
	}
k:
	ao = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ao == -1 {
		goto i
	}
	O = ao + L
	ap = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ap != c {
		w = O
		x = ap
		goto K
	}
	P = O
j:
	Q = P
L:
	if Q == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+4)))
	if a3&1 == 0 {
		goto l
	}
	e = c
c:
	if l1 != 0 {
		goto M
	}
N:
	if l2 == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	m.StepsLeft = b - 1
	a9 = Fn4453(m, d, e, h+16)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
m:
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e == bg {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if at&64 != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	au = bh - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto b
	}
	if at&128 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
b:
	av = 24
	s = s + av
	G = G - av
	goto B
C:
	o = 0
	goto F
G:
	base.MemoryCopy(m, ai, g, o)
	goto H
l:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq&64 != 0 {
		e = l
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		e = l
		goto c
	}
	if aq&128 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = l
	goto c
I:
	m.StepsLeft = b - 1
	aW = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = aX
	goto J
i:
	Q = 0
	goto L
R:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	e = l
	goto c
M:
	m.StepsLeft = b - 1
	a6 = Fn2544(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == -1 {
		goto m
	}
	goto N
S:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bb)+8)))
	if bc == 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	as = Fn4457(m, d, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(as))) = l0 + bf
	goto m
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if a8 == 0 {
		goto S
	}
	goto P
T:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd | 32
	goto U
Q:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	m.G0 = h + 32
	goto A
v:
	f = aw
	ax = j + 16
	goto w
y:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bt + 1
	goto z
}
func Fn343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aA, d, c, L, g, aB, h, aC, N, aD, O, P, Q, aE, R int32
	var i, aF, j, aG, S, aH, T, U, V, aI, W, k, aJ, l, aK, X int32
	var aL, Y, Z, aa, aM, ab, n, aN, o, aO, ac, aP, ad, ae, af, aQ int32
	var ag, p, aR, q, aS, ah, aT, ai, aj, ak, aU, al, r, aV, s, aW int32
	var am, aX, an, ao, ap, aY, aZ, a0, t, a1, u, a2, v, a3, a4, w int32
	var aq, a5, a6, x, a7, y, a8, z, a9, ba, A, ar, as, B, bb, C int32
	var bc, D, bd, be, E, at, bf, bg, F, bh, G, bi, H, bj, bk, I int32
	var au, av, J, bl, K, bm, aw, bn, ax, ay, az, bo, e, bp int32
	f = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(f) < uint32(aA) {
		goto d
	}
	m.StepsLeft = b
	return
b:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = e
	f = f + 1
	goto c
e:
	if c == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = av + 2
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(bl) {
		ax = J
		ay = c
		az = av
		goto g
	}
	K = J
h:
	m.StepsLeft = b - 1
	Fn4634(m, l0, K)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = K
	ay = aw
	az = bn
g:
	bo = 25948
	*(*uint16)(unsafe.Add(a, uint32(ay+az)+16)) = uint16(bo)
	e = ax
	goto b
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f+(l2+16)))))
	if uint32(d) <= 31 {
		goto i
	}
	as = 0
	if base.B2i32(base.B2i32(d == l1&255)|base.B2i32(d == 92) == as)&base.B2i32(d != 36) == as {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bh + 1
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(bi) {
		I = G
		au = F
		goto m
	}
	H = G
n:
	m.StepsLeft = b - 1
	Fn4634(m, l0, H)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = H
	au = bk
m:
	*(*uint8)(unsafe.Add(a, uint32(I+au+15))) = uint8(d)
	e = I
	goto b
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d - 9 {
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
	default:
	}
	if d == 27 {
		goto e
	}
	if c == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = al + 2
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(aV) {
		an = r
		ao = c
		ap = al
		goto u
	}
	s = r
v:
	m.StepsLeft = b - 1
	Fn4634(m, l0, s)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = s
	ao = am
	ap = aX
u:
	aY = 12380
	*(*uint16)(unsafe.Add(a, uint32(ao+ap)+16)) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = an
	a0 = int32(uint32(d&120)>>3) | 48
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = a1 + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(a2) {
		w = u
		aq = t
		goto x
	}
	v = u
y:
	m.StepsLeft = b - 1
	Fn4634(m, l0, v)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = v
	aq = a4
x:
	*(*uint8)(unsafe.Add(a, uint32(w+aq+15))) = uint8(a0)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = w
	a6 = d&7 | 48
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = a7 + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(a8) {
		A = y
		ar = x
		goto A
	}
	z = y
B:
	m.StepsLeft = b - 1
	Fn4634(m, l0, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = z
	ar = ba
A:
	*(*uint8)(unsafe.Add(a, uint32(A+ar+15))) = uint8(a6)
	e = A
	goto b
q:
	if c == 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = ag + 2
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(aR) {
		ai = p
		aj = c
		ak = ag
		goto D
	}
	q = p
E:
	m.StepsLeft = b - 1
	Fn4634(m, l0, q)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = q
	aj = ah
	ak = aT
D:
	aU = 30300
	*(*uint16)(unsafe.Add(a, uint32(aj+ak)+16)) = uint16(aU)
	e = ai
	goto b
r:
	if c == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = ab + 2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(aN) {
		ad = n
		ae = c
		af = ab
		goto G
	}
	o = n
H:
	m.StepsLeft = b - 1
	Fn4634(m, l0, o)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = o
	ae = ac
	af = aP
G:
	aQ = 26204
	*(*uint16)(unsafe.Add(a, uint32(ae+af)+16)) = uint16(aQ)
	e = ad
	goto b
o:
	if c == 0 {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = W + 2
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(aJ) {
		Y = k
		Z = c
		aa = W
		goto J
	}
	l = k
K:
	m.StepsLeft = b - 1
	Fn4634(m, l0, l)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = l
	Z = X
	aa = aL
J:
	aM = 29788
	*(*uint16)(unsafe.Add(a, uint32(Z+aa)+16)) = uint16(aM)
	e = Y
	goto b
s:
	if c == 0 {
		goto L
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = R + 2
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(aF) {
		T = i
		U = c
		V = R
		goto M
	}
	j = i
N:
	m.StepsLeft = b - 1
	Fn4634(m, l0, j)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = j
	U = S
	V = aH
M:
	aI = 29276
	*(*uint16)(unsafe.Add(a, uint32(U+V)+16)) = uint16(aI)
	e = T
	goto b
p:
	if c == 0 {
		goto O
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = L + 2
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(aB) {
		O = g
		P = c
		Q = L
		goto P
	}
	h = g
Q:
	m.StepsLeft = b - 1
	Fn4634(m, l0, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = h
	P = N
	Q = aD
P:
	aE = 28252
	*(*uint16)(unsafe.Add(a, uint32(P+Q)+16)) = uint16(aE)
	e = O
	goto b
O:
	h = 2
	goto Q
a:
	m.StepsLeft = b
	return
L:
	j = 2
	goto N
I:
	l = 2
	goto K
F:
	o = 2
	goto H
C:
	q = 2
	goto E
t:
	s = 2
	goto v
w:
	v = 1
	goto y
z:
	z = 1
	goto B
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(bc) {
		E = C
		at = B
		goto S
	}
	D = C
T:
	m.StepsLeft = b - 1
	Fn4634(m, l0, D)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = D
	at = be
S:
	bf = 92
	*(*uint8)(unsafe.Add(a, uint32(E+at+15))) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = E
	goto k
R:
	D = 1
	goto T
l:
	H = 1
	goto n
f:
	K = 2
	goto h
}
func Fn351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var by, cS, c, cT, B, cU, C, cV, bz, D, cW, aa, j, bA, bB, bC int32
	var bD, ab, bE, bF, bG, ac, bH, bI, cX, s, g, ad, bJ, bK, bL, cY int32
	var e, k, f, ae, bM, af, ag, ah, E, bN, ai, aj, bO, ak, al, bP int32
	var bQ, am, bR, an, ao, ap, F, bS, aq, ar, bT, as, at, bU, bV, au int32
	var bW, av, aw, ax, G, bX, ay, az, bY, aA, aB, bZ, b0, aC, b1, aD int32
	var aE, aF, H, b2, aG, aH, b3, aI, aJ, b4, b5, b6, aK, I, cZ, J int32
	var aL, b7, b8, c0, c1, aM, aN, b9, ca, aO, cb, aP, aQ, aR, K, cc int32
	var aS, aT, cd, aU, aV, ce, cf, aW, cg, aX, aY, aZ, L, ch, a0, a1 int32
	var ci, a2, a3, cj, ck, c2, a4, l, t, cl, cm, c3, n, o, a5, cn int32
	var a6, a7, a8, N, co, a9, ba, cp, cq, c4, c5, bb, bc, cr, cs, p int32
	var c6, ct, O, bd, P, c7, cu, Q, be, R, c8, bf, S, bg, T, c9 int32
	var cv, cw, h, i, u, da, U, bh, db, cx, cy, cz, cA, bi, cB, bj int32
	var q, r, V, cC, dc, cD, cE, bk, v, bl, cF, bm, bn, bo, W, cG int32
	var bp, bq, w, x, cH, cI, cJ, y, z, X, A, cK, cL, br, Y, bs int32
	var bt, Z, cM, dd, de, bu, bv, cN, cO, cP, df, dg, bw, bx, cQ, cR int32
	var d int32
	_, _, _, _ = c0, c4, dd, df
	by = 0
	cS = m.G0
	c = cS - 192
	m.G0 = c
	if l1&3 == by {
		j = l1
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if cT == 0 {
		goto x
	}
	B = l1 + 1
	if B&3 == 0 {
		j = B
		goto c
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if cU == 0 {
		s = B
		goto d
	}
	C = l1 + 2
	if C&3 == 0 {
		j = C
		goto c
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if cV == 0 {
		s = C
		goto d
	}
	bz = 3
	D = l1 + bz
	if D&bz == 0 {
		j = D
		goto c
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if cW == 0 {
		s = D
		goto d
	}
	aa = l1 + 4
	if aa&3 != 0 {
		s = aa
		goto d
	}
	j = aa
c:
	bA = j - 5
	bB = j - 4
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = 4
	bD = bA + bC
	ab = bB + bC
	bE = *(*int32)(unsafe.Add(b, uint32(ab)))
	bF = -2139062144
	if (16843008-bE|bE)&bF == bF {
		bA = bD
		bB = ab
		goto y
	}
	bG = bD
	ac = ab
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = 1
	bI = bG + bH
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if cX != 0 {
		bG = bI
		ac = ac + bH
		goto z
	}
	s = bI
d:
	g = s - l1
A:
	ad = int32(*(*uint8)(unsafe.Add(b, _consts[0])))
	if l0 != 0 {
		goto B
	}
C:
	if ad&1 != 0 {
		goto D
	}
	bK = ad
E:
	bL = 1
	cY = bK | bL
	*(*uint8)(unsafe.Add(b, _consts[0])) = uint8(cY)
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if k|base.B2i32(f != bL) != 0 {
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bM = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	if base.B2i32(ae == 0)|base.B2i32(ae != bM) != 0 {
		ai = ae
		aj = bM
		goto i
	}
	af = l1 + 1
	ag = 8566002
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if E == 0 {
		ai = E
		aj = ah
		goto i
	}
	bN = 1
	if E == ah {
		af = af + bN
		ag = ag + bN
		goto F
	}
	ai = E
	aj = ah
i:
	if ai-aj != 0 {
		goto h
	}
	bO = 11
	if l0 == 0 {
		d = bO
		goto a
	}
	ak = l0
	al = 8488329
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	*(*uint8)(unsafe.Add(b, uint32(ak))) = uint8(bP)
	bQ = 1
	if bP != 0 {
		ak = ak + bQ
		al = al + bQ
		goto G
	}
	d = bO
a:
	m.G0 = c + 192
	m.StepsLeft = a
	return d
x:
	g = 0
	goto A
j:
	if f != 1 {
		goto k
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	cn = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	if base.B2i32(a5 == 0)|base.B2i32(a5 != cn) != 0 {
		a9 = a5
		ba = cn
		goto l
	}
	a6 = l1 + 1
	a7 = 8565693
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if N == 0 {
		a9 = N
		ba = a8
		goto l
	}
	co = 1
	if N == a8 {
		a6 = a6 + co
		a7 = a7 + co
		goto H
	}
	a9 = N
	ba = a8
l:
	if a9-ba != 0 {
		goto k
	}
	cp = 14
	if l0 == 0 {
		d = cp
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	cq = c - -64
	m.StepsLeft = a - 1
	c4 = Fn6113(m, cq, 120, 8519794, c)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto e
	}
	bb = l0
	bc = cq
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	*(*uint8)(unsafe.Add(b, uint32(bb))) = uint8(cr)
	cs = 1
	if cr != 0 {
		bb = bb + cs
		bc = bc + cs
		goto I
	}
	d = cp
	goto a
D:
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	cb = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	if base.B2i32(aO == 0)|base.B2i32(aO != cb) != 0 {
		aS = aO
		aT = cb
		goto m
	}
	aP = l1 + 1
	aQ = 8567661
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if K == 0 {
		aS = K
		aT = aR
		goto m
	}
	cc = 1
	if K == aR {
		aP = aP + cc
		aQ = aQ + cc
		goto J
	}
	aS = K
	aT = aR
m:
	if aS-aT == 0 {
		goto K
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	cg = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	if base.B2i32(aW == 0)|base.B2i32(aW != cg) != 0 {
		a0 = aW
		a1 = cg
		goto n
	}
	aX = l1 + 1
	aY = 8565773
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if L == 0 {
		a0 = L
		a1 = aZ
		goto n
	}
	ch = 1
	if L == aZ {
		aX = aX + ch
		aY = aY + ch
		goto L
	}
	a0 = L
	a1 = aZ
n:
	if a0-a1 == 0 {
		goto M
	}
	if uint32(g) < 2 {
		a4 = l1
		l = g
		goto o
	}
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if c2 != 34 {
		a4 = l1
		l = g
		goto o
	}
	a4 = l1 + 1
	l = g - 2
o:
	if l0 == 0 {
		d = l
		goto a
	}
	t = by
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l != t {
		goto O
	}
	c3 = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+l))) = uint8(c3)
	d = l
	goto a
B:
	bJ = 2
	if uint32(ad) < uint32(bJ) {
		bK = bJ
		goto E
	}
	goto C
h:
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bR = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	if base.B2i32(am == 0)|base.B2i32(am != bR) != 0 {
		aq = am
		ar = bR
		goto p
	}
	an = l1 + 1
	ao = 8567661
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if F == 0 {
		aq = F
		ar = ap
		goto p
	}
	bS = 1
	if F == ap {
		an = an + bS
		ao = ao + bS
		goto P
	}
	aq = F
	ar = ap
p:
	if aq-ar == 0 {
		goto Q
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bW = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	if base.B2i32(au == 0)|base.B2i32(au != bW) != 0 {
		ay = au
		az = bW
		goto q
	}
	av = l1 + 1
	aw = 8565773
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if G == 0 {
		ay = G
		az = ax
		goto q
	}
	bX = 1
	if G == ax {
		av = av + bX
		aw = aw + bX
		goto R
	}
	ay = G
	az = ax
q:
	if ay-az == 0 {
		goto S
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	b1 = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if base.B2i32(aC == 0)|base.B2i32(aC != b1) != 0 {
		aG = aC
		aH = b1
		goto r
	}
	aD = l1 + 1
	aE = 8564907
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if H == 0 {
		aG = H
		aH = aF
		goto r
	}
	b2 = 1
	if H == aF {
		aD = aD + b2
		aE = aE + b2
		goto T
	}
	aG = H
	aH = aF
r:
	if aG-aH == 0 {
		goto U
	}
	if uint32(g) < 2 {
		goto V
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if b6 != 34 {
		goto W
	}
	aK = g - 2
	I = l1 + 1
X:
	if aK == 0 {
		goto Y
	}
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	J = aK
	aL = I
	b7 = cZ
Z:
	if b7&255 != 39 {
		n = J
		o = aL
		goto j
	}
	if l0 != 0 {
		goto aa
	}
ab:
	d = J + 6
	goto a
Q:
	bT = 9
	if l0 == 0 {
		d = bT
		goto a
	}
	as = l0
	at = 8566257
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bU)
	bV = 1
	if bU != 0 {
		as = as + bV
		at = at + bV
		goto ac
	}
	d = bT
	goto a
S:
	bY = 9
	if l0 == 0 {
		d = bY
		goto a
	}
	aA = l0
	aB = 8568088
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	*(*uint8)(unsafe.Add(b, uint32(aA))) = uint8(bZ)
	b0 = 1
	if bZ != 0 {
		aA = aA + b0
		aB = aB + b0
		goto ad
	}
	d = bY
	goto a
U:
	b3 = 17
	if l0 == 0 {
		d = b3
		goto a
	}
	aI = l0
	aJ = 8466705
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	*(*uint8)(unsafe.Add(b, uint32(aI))) = uint8(b4)
	b5 = 1
	if b4 != 0 {
		aI = aI + b5
		aJ = aJ + b5
		goto ae
	}
	d = b3
	goto a
V:
	aK = g
	I = l1
	goto X
W:
	J = g
	aL = l1
	b7 = b6
	goto Z
Y:
	n = 0
	o = I
	goto j
aa:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = aL + 1
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = J - 2
	b8 = c - -64
	m.StepsLeft = a - 1
	c0 = Fn6113(m, b8, 120, 8565275, c+48)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto e
	}
	aM = l0
	aN = b8
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	*(*uint8)(unsafe.Add(b, uint32(aM))) = uint8(b9)
	ca = 1
	if b9 != 0 {
		aM = aM + ca
		aN = aN + ca
		goto af
	}
	goto ab
e:
	m.StepsLeft = a
	return 0
K:
	cd = 3
	if l0 == 0 {
		d = cd
		goto a
	}
	aU = l0
	aV = 8566263
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	*(*uint8)(unsafe.Add(b, uint32(aU))) = uint8(ce)
	cf = 1
	if ce != 0 {
		aU = aU + cf
		aV = aV + cf
		goto ag
	}
	d = cd
	goto a
M:
	ci = 9
	if l0 == 0 {
		d = ci
		goto a
	}
	a2 = l0
	a3 = 8568088
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	*(*uint8)(unsafe.Add(b, uint32(a2))) = uint8(cj)
	ck = 1
	if cj != 0 {
		a2 = a2 + ck
		a3 = a3 + ck
		goto ah
	}
	d = ci
	goto a
O:
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(a4+t))))
	if cl == 39 {
		goto ai
	}
	cm = cl
aj:
	*(*uint8)(unsafe.Add(b, uint32(l0+t))) = uint8(cm)
	t = t + 1
	goto N
ai:
	cm = 34
	goto aj
k:
	p = 0
	if base.B2i32(e&3 == p)|base.B2i32(f == p) == p {
		goto ak
	}
	h = e
	i = f
	u = base.B2i32(f != p)
f:
	if u == 0 {
		goto s
	}
	da = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(10 == da)|base.B2i32(uint32(i) < 4) == 0 {
		goto al
	}
	cB = h
	bj = i
am:
	if bj == 0 {
		goto s
	}
	q = cB
	r = bj
b:
	V = q
	cC = r
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if 10 == dc {
		goto ao
	}
	cD = 1
	cE = cC - cD
	if cE != 0 {
		V = V + cD
		cC = cE
		goto an
	}
s:
	bk = 0
ap:
	if bk != 0 {
		goto aq
	}
	v = f
ar:
	if v == 0 {
		Y = n
		bs = o
		bt = e
		Z = p
		goto t
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	cF = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	if base.B2i32(bl == 0)|base.B2i32(bl != cF) != 0 {
		bp = bl
		bq = cF
		goto u
	}
	bm = l1 + 1
	bn = 8565860
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if W == 0 {
		bp = W
		bq = bo
		goto u
	}
	cG = 1
	if W == bo {
		bm = bm + cG
		bn = bn + cG
		goto as
	}
	bp = W
	bq = bo
u:
	if bp-bq == 0 {
		goto at
	}
	if k == 39 {
		w = n
		x = o
		goto g
	}
	if k != 34 {
		y = n
		z = v
		X = o
		A = e
		goto v
	}
	w = n
	x = o
g:
	cH = 1
	cI = e + cH
	cJ = v - cH
	if cJ == 0 {
		Y = w
		bs = x
		bt = cI
		Z = p
		goto t
	}
	y = w
	z = cJ
	X = x
	A = cI
v:
	cK = 1
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(z+A-cK))))
	if base.B2i32(cL != 39)&base.B2i32(cL != 34) != 0 {
		goto au
	}
	br = z - cK
av:
	if 34 <= uint32(br) {
		goto aw
	}
	Y = y
	bs = X
	bt = A
	Z = br
t:
	if l0 != 0 {
		goto ax
	}
ay:
	d = Y + Z + 3
	goto a
aw:
	if l0 != 0 {
		goto az
	}
w:
	d = y + 36
	goto a
ak:
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if c6 == 10 {
		goto aA
	}
	ct = 1
	O = f - ct
	bd = 0
	P = e + ct
	if base.B2i32(P&3 == bd)|base.B2i32(O == bd) != 0 {
		h = P
		i = O
		u = base.B2i32(O != bd)
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if c7 == 10 {
		q = P
		r = O
		goto b
	}
	cu = 2
	Q = f - cu
	be = 0
	R = e + cu
	if base.B2i32(R&3 == be)|base.B2i32(Q == be) != 0 {
		h = R
		i = Q
		u = base.B2i32(Q != be)
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if c8 == 10 {
		q = R
		r = Q
		goto b
	}
	bf = 3
	S = f - bf
	bg = 0
	T = e + bf
	if base.B2i32(T&bf == bg)|base.B2i32(S == bg) != 0 {
		h = T
		i = S
		u = base.B2i32(S != bg)
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if c9 == 10 {
		q = T
		r = S
		goto b
	}
	cv = 4
	cw = f - cv
	h = e + cv
	i = cw
	u = base.B2i32(cw != 0)
	goto f
aA:
	q = e
	r = f
	goto b
al:
	U = h
	bh = i
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	db = *(*int32)(unsafe.Add(b, uint32(U)))
	cx = db ^ 168430090
	cy = -2139062144
	if (16843008-cx|cx)&cy != cy {
		q = U
		r = bh
		goto b
	}
	cz = 4
	cA = U + cz
	bi = bh - cz
	if 3 < uint32(bi) {
		U = cA
		bh = bi
		goto aB
	}
	cB = cA
	bj = bi
	goto am
ao:
	bk = V
	goto ap
aq:
	v = bk - e
	goto ar
at:
	if k == 34 {
		goto aC
	}
	if k != 39 {
		y = n
		z = v
		X = o
		A = e
		goto v
	}
	w = 20
	x = 8472295
	goto g
aC:
	w = 20
	x = 8472316
	goto g
au:
	br = z
	goto av
ax:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = bt
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bs
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = Y
	cM = c - -64
	m.StepsLeft = a - 1
	dd = Fn6113(m, cM, 120, 8565263, c+16)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto e
	}
	bu = l0
	bv = cM
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	*(*uint8)(unsafe.Add(b, uint32(bu))) = uint8(cN)
	cO = 1
	if cN != 0 {
		bu = bu + cO
		bv = bv + cO
		goto aD
	}
	goto ay
az:
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = A
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 30
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = X
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = y
	cP = c - -64
	m.StepsLeft = a - 1
	df = Fn6113(m, cP, 120, 8566707, c+32)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto e
	}
	bw = l0
	bx = cP
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	*(*uint8)(unsafe.Add(b, uint32(bw))) = uint8(cQ)
	cR = 1
	if cQ != 0 {
		bw = bw + cR
		bx = bx + cR
		goto aE
	}
	goto w
	goto w
}
func Fn515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, aw, g, S, T, ax, ay, k, U, V, W, X, Y, s, d, t int32
	var az, B, e, c, Z, aa, aA, u, aB, v, aC, ab, w, aD, C, h int32
	var ac, ad, ae, af, D, ag, ah, ai, E, aj, ak, aE, l, al, am, F int32
	var n, G, aF, H, aG, o, I, x, aH, an, aI, J, aJ, ao, ap, aK int32
	var i, f, y, K, aq, aL, L, aM, z, aN, p, j, q, aO, ar, aP int32
	var A, as, at, aQ, au, N, av, O, P, Q, r int32
	R = 0
	aw = m.G0
	g = aw - 32
	m.G0 = g
	S = 8439040
	T = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if T == -2 {
		e = R
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = T
	ax = *(*int32)(unsafe.Add(b, uint32(l2)))
	ay = int32(*(*int8)(unsafe.Add(b, uint32(ax))))
	k = int32(*(*int8)(unsafe.Add(b, uint32(ay)+uint32(_consts[9]))))
	if k == -46 {
		goto h
	}
	U = 45
	V = 144 - k
	if uint32(U) <= uint32(V) {
		goto n
	}
	W = V
o:
	X = 0
	if X < k {
		goto p
	}
	Y = X
q:
	s = Y
	d = R
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = s + (0 - k)
	if t < W {
		goto s
	}
	switch d + 2 {
	case 0:
		r = d
		goto b
	default:
	case 2:
		goto h
	}
	switch d + 3 {
	case 0:
		r = -2
		goto b
	default:
		e = d + 1
		c = S
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	}
a:
	Z = 0
	if Z < e {
		goto x
	}
	aa = Z
y:
	if c&3 == 0 {
		h = c
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aA == 0 {
		goto z
	}
	u = c + 1
	if u&3 == 0 {
		h = u
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aB == 0 {
		l = u
		goto d
	}
	v = c + 2
	if v&3 == 0 {
		h = v
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aC == 0 {
		l = v
		goto d
	}
	ab = 3
	w = c + ab
	if w&ab == 0 {
		h = w
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aD == 0 {
		l = w
		goto d
	}
	C = c + 4
	if C&3 != 0 {
		l = C
		goto d
	}
	h = C
c:
	ac = h - 5
	ad = h - 4
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 4
	af = ac + ae
	D = ad + ae
	ag = *(*int32)(unsafe.Add(b, uint32(D)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = D
		goto A
	}
	ai = af
	E = D
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 1
	ak = ai + aj
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if aE != 0 {
		ai = ak
		E = E + aj
		goto B
	}
	l = ak
d:
	al = l - c
C:
	am = 1
	F = aa
	n = al - e<<(uint(am)%32) + am
	G = g
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F != 0 {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aJ < n {
		goto F
	}
	aK = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = 0
	f = aK
	y = c
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(K)
	if K != 37 {
		goto H
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(y)+1)))
	if base.B2i32(aL != 115)|base.B2i32(e <= i) == 0 {
		goto I
	}
	av = 1
	O = i
	P = av
	Q = av
i:
	i = O
	f = f + Q
	y = P + y
	goto G
b:
	m.G0 = g + 32
	m.StepsLeft = a
	return r
j:
	e = 1
	c = 8433746
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = -2
	goto j
n:
	W = U
	goto o
p:
	Y = k
	goto q
s:
	if t == 1 {
		B = d
		goto k
	}
	az = int32(*(*int8)(unsafe.Add(b, uint32(s)+uint32(_consts[10]))))
	if t != az {
		B = d
		goto k
	}
	if d == 4 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(g|4+d<<2))) = t
	B = d + 1
k:
	s = s + 1
	d = B
	goto r
w:
	e = 5
	c = 8430330
	goto a
v:
	e = 4
	c = 8430390
	goto a
u:
	e = 3
	c = 8430505
	goto a
t:
	e = 2
	c = 8431698
	goto a
x:
	aa = e
	goto y
z:
	al = 0
	goto C
E:
	aF = *(*int32)(unsafe.Add(b, uint32(G)))
	H = *(*int32)(unsafe.Add(b, uint32(aF<<2)+uint32(_consts[11])))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if aG != 34 {
		goto e
	}
	o = H
	I = 0
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(o)+1)))
	if x != 92 {
		goto K
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(o)+2)))
	if aH != 92 {
		goto e
	}
	an = o + 2
L:
	o = an
	I = I + 1
	goto J
M:
	if J < 0 {
		goto N
	}
	F = F - 1
	n = n + J
	G = G + 4
	goto D
l:
	goto M
e:
	m.StepsLeft = a - 1
	aI = Fn6144(m, H)
	b = m.M
	a = m.StepsLeft
	J = aI
	goto l
O:
	J = I
	goto l
K:
	if x == 34 {
		goto O
	}
	if base.B2i32(x == 39)|base.B2i32(x == 44) != 0 {
		goto e
	}
	an = o + 1
	goto L
N:
	r = -2
	goto b
F:
	ao = n << 1
	if ao < n {
		goto P
	}
	ap = ao
Q:
	*(*int32)(unsafe.Add(b, uint32(l0))) = ap
	r = -1
	goto b
P:
	ap = 2147483647
	goto Q
H:
	aq = 1
	if K != 0 {
		O = i
		P = aq
		Q = aq
		goto i
	}
	r = 0
	goto b
I:
	L = 2
	aM = *(*int32)(unsafe.Add(b, uint32(g+i<<(uint(L)%32))))
	z = *(*int32)(unsafe.Add(b, uint32(aM<<(uint(L)%32))+uint32(_consts[11])))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aN != 34 {
		goto f
	}
	p = z
	j = 0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p)+1)))
	if q != 92 {
		goto S
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(p)+2)))
	if aO != 92 {
		goto f
	}
	ar = p + 2
T:
	if f != 0 {
		goto U
	}
V:
	p = ar
	j = j + 1
	goto R
g:
	O = i + 1
	P = L
	Q = N
	goto i
m:
	N = au
	goto g
f:
	if f != 0 {
		goto W
	}
	m.StepsLeft = a - 1
	aQ = Fn6144(m, z)
	b = m.M
	a = m.StepsLeft
	au = aQ
	goto m
X:
	if f == 0 {
		au = j
		goto m
	}
	aP = 0
	*(*uint8)(unsafe.Add(b, uint32(f+j))) = uint8(aP)
	N = j
	goto g
S:
	if q == 34 {
		goto X
	}
	if base.B2i32(q == 39)|base.B2i32(q == 44) != 0 {
		goto f
	}
	ar = p + 1
	goto T
U:
	*(*uint8)(unsafe.Add(b, uint32(f+j))) = uint8(q)
	goto V
W:
	A = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(z+A))))
	*(*uint8)(unsafe.Add(b, uint32(f+A))) = uint8(as)
	at = A + 1
	if as != 0 {
		A = at
		goto Y
	}
	N = at - 1
	goto g
}
func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, U, V, b, W, d, X, i, Y, Z, j, aa, f, k, ab, ac int32
	var l, ad, ae, n, af, ag, o, ah, p, ai, q, aj, ak, r, al, s int32
	var am, an, g, ao, t, u, ap, v, w, aq, x, ar, as, y, at, z int32
	var e, A, au, av, aw, ax, ay, az, aA, B, C, D, E, aB, F, G int64
	var aC, H, I, aD, J, K, aE, L, N, aF, O, P, aG, aH, aI, aJ int64
	var aK, aL, h, Q, aM, aN, R, S int64
	if l2&1 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if T == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if U != 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	if A != -9999999 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if au != -9999999 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if av != -9999999 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aw != -9999999 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if ax != -9999999 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if ay == -9999999 {
		goto i
	}
b:
	az = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if az == -9999999 {
		goto j
	}
k:
	if A == -9999999 {
		goto d
	}
l:
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aB == -9999999 {
		goto m
	}
n:
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if aC == -9999999 {
		goto o
	}
p:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aD == -9999999 {
		goto q
	}
r:
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if aE == -9999999 {
		goto s
	}
t:
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if aF == -9999999 {
		goto u
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if V != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b == 0 {
		goto w
	}
	if l2&2 != 0 {
		g = b
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	d = Fn475(m, W)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aL
	h = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Q
	aM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aM
	if h == 0 {
		goto x
	}
	m.StepsLeft = c - 1
	i = Fn4609(m, base.I32_wrap_i64(h)<<3)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = i
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.StepsLeft = c - 1
	j = Fn4609(m, Z)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = j
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = f << 3
	if k != 0 {
		goto y
	}
z:
	if f != 0 {
		goto A
	}
B:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	R = aN
C:
	m.StepsLeft = c - 1
	l = Fn4609(m, base.I32_wrap_i64(R)*20)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = ae * 20
	if n != 0 {
		goto D
	}
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c - 1
	o = Fn4609(m, ag)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p != 0 {
		goto F
	}
G:
	S = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if S == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	q = Fn4609(m, base.I32_wrap_i64(S)<<4)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = q
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	r = ak << 4
	if r == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	base.MemoryCopy(m, q, al, r)
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto H
	}
I:
	g = d
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ao == -9999999 {
		goto J
	}
K:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ap == -9999999 {
		goto L
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aq != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if x != 0 {
		goto N
	}
	y = 0
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = y
e:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if at != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = z
h:
	m.StepsLeft = c
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	if D != -9999999 {
		goto P
	}
	E = 0
Q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto l
i:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aA != -9999999 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if B != -9999999 {
		goto R
	}
	C = 0
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = C
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto k
R:
	C = B
	goto S
P:
	E = D
	goto Q
m:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F != -9999999 {
		goto T
	}
	G = 0
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	goto n
T:
	G = F
	goto U
o:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if H != -9999999 {
		goto V
	}
	I = 0
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	goto p
V:
	I = H
	goto W
q:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if J != -9999999 {
		goto X
	}
	K = 0
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	goto r
X:
	K = J
	goto Y
s:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if L != -9999999 {
		goto Z
	}
	N = 0
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	goto t
Z:
	N = L
	goto aa
u:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if O != -9999999 {
		goto ab
	}
	P = 0
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = P
	goto v
ab:
	P = O
	goto ac
w:
	g = 0
	goto f
a:
	m.StepsLeft = c
	return
x:
	R = Q
	goto C
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	base.MemoryCopy(m, i, ab, k)
	goto z
A:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	base.MemoryCopy(m, j, ac, f)
	goto B
D:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	base.MemoryCopy(m, l, af, n)
	goto E
F:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, o, ai, p)
	goto G
H:
	m.StepsLeft = c - 1
	am = Fn4619(m, s)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = am
	goto I
J:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if t != -9999999 {
		goto ad
	}
	u = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = u
	goto K
ad:
	u = t
	goto ae
L:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if v != -9999999 {
		goto af
	}
	w = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w
	goto M
af:
	w = v
	goto ag
N:
	m.StepsLeft = c - 1
	ar = Fn4619(m, x)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = ar
	goto O
}
func Fn620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cb, g, cc, cd, ce, aB, cf, aC, T, aD, aE, U, V, W, D, aF int32
	var X, Y, c, cg, aG, aH, h, i, ch, ci, cj, ck, cl, cm, cn, e int32
	var co, d, cp, Z, cq, p, aI, cr, cs, ct, aJ, cu, cv, cw, cx, cy int32
	var cz, cA, E, aK, aa, cB, t, cC, cD, cE, cF, u, cG, cH, cI, cJ int32
	var aL, aM, ab, aN, aO, cK, aP, aQ, aR, v, aS, aT, aU, ac, aV, q int32
	var cL, aW, cM, cN, aX, cO, cP, cQ, cR, ad, aY, aZ, ae, cS, F, a0 int32
	var cT, a1, G, a2, a3, a4, af, cU, H, a5, cV, a6, I, cW, cX, f int32
	var cY, a7, j, k, cZ, c0, c1, c2, c3, c4, c5, l, n, c6, c7, ag int32
	var c8, r, a8, c9, da, db, a9, dc, dd, de, df, dg, dh, di, J, ba int32
	var ah, dj, w, dk, dl, dm, dn, x, do, dp, dq, dr, bb, bc, ds, y int32
	var bd, be, bf, ai, bg, s, dt, bh, du, dv, bi, o int32
	var bj, bk, bl, bm, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, bn, bo, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, bp, bq, ei, ej, K, ek, el, em, en, aj int64
	var br, bs, ak, eo, bt, ep, bu, bv, z, bw, L, bx, al, by, bz, bA int64
	var N, A, am, eq, er, bB, es, et, bC, an, bD, ao, bE, ap, eu, bF int64
	var aq, ar, O, ev, bG, ew, ex, bH, bI, ey, ez, eA, eB, eC, eD, bJ int64
	var bK, P, as, eE, eF, eG, bL, eH, eI, eJ, bM, bN, eK, bO, bP, bQ int64
	var bR, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, bS int64
	var bT, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, at, fp, bU, bV, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, bW, bX, fB, fC, B, bY int64
	var Q, bZ, au, b0, b1, b2, R, C, av, fD, fE, b3, fF, fG, b4, aw int64
	var b5, ax, b6, ay, fH, b7, az, aA, S, fI, b8, fJ, fK, b9, ca int64
	var fL, fM, fN, fO float64
	_, _ = cB, dj
	cb = m.G0
	g = cb - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if cc != 3 {
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if cd != 3 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aC = *(*int32)(unsafe.Add(a, uint32(cf)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if base.B2i32(T == 0)|base.B2i32(T != aD) != 0 {
		X = T
		Y = aD
		goto o
	}
	aE = 1
	U = aB + aE
	V = aC + aE
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if D == 0 {
		X = D
		Y = W
		goto o
	}
	aF = 1
	if D == W {
		U = U + aF
		V = V + aF
		goto w
	}
	X = D
	Y = W
o:
	if X-Y != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l1
	m.StepsLeft = b - 1
	c = Fn491(m)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	aG = g + 28
	aH = g + 24
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+216))
	if ch != 3 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)+216))
	if ci != 3 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+64))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+64))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.StepsLeft = b - 1
	cn = Fn6137(m, ck, cm)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto g
	}
	bj = *(*int64)(unsafe.Add(a, uint32(i)))
	bk = *(*int64)(unsafe.Add(a, uint32(h)))
	if bk < bj {
		goto b
	}
	if bj != bk {
		goto c
	}
	bl = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if bm < bl {
		goto b
	}
	if bl != bm {
		goto c
	}
	dw = *(*int64)(unsafe.Add(a, uint32(i)+16))
	dx = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if dx < dw {
		goto b
	}
	dy = *(*int64)(unsafe.Add(a, uint32(i)+16))
	dz = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if dy == dz {
		goto x
	}
y:
	dC = *(*int64)(unsafe.Add(a, uint32(i)+16))
	dD = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if dC != dD {
		goto q
	}
	dE = *(*int64)(unsafe.Add(a, uint32(i)+24))
	dF = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if dE != dF {
		goto q
	}
	dG = *(*int64)(unsafe.Add(a, uint32(i)+32))
	dH = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if dH < dG {
		goto b
	}
q:
	dI = *(*int64)(unsafe.Add(a, uint32(i)+16))
	dJ = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if dI != dJ {
		goto h
	}
	dK = *(*int64)(unsafe.Add(a, uint32(i)+24))
	dL = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if dK != dL {
		goto h
	}
	dM = *(*int64)(unsafe.Add(a, uint32(i)+32))
	dN = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if dM != dN {
		goto h
	}
	dO = *(*int64)(unsafe.Add(a, uint32(i)+40))
	dP = *(*int64)(unsafe.Add(a, uint32(h)+40))
	if dP < dO {
		goto b
	}
h:
	dQ = *(*int64)(unsafe.Add(a, uint32(i)+16))
	dR = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if dQ != dR {
		goto c
	}
	dS = *(*int64)(unsafe.Add(a, uint32(i)+24))
	dT = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if dS != dT {
		goto c
	}
	dU = *(*int64)(unsafe.Add(a, uint32(i)+32))
	dV = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if dU != dV {
		goto c
	}
	dW = *(*int64)(unsafe.Add(a, uint32(i)+40))
	dX = *(*int64)(unsafe.Add(a, uint32(h)+40))
	if dW != dX {
		goto c
	}
	dY = *(*int64)(unsafe.Add(a, uint32(i)+48))
	dZ = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if dZ < dY {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(g)+28))
	co = *(*int32)(unsafe.Add(a, uint32(e)+56))
	d = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	d2 = *(*int64)(unsafe.Add(a, uint32(d)))
	d3 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = d2 - d3
	d4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	d5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d4 - d5
	d6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	d7 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d6 - d7
	d8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	d9 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d8 - d9
	ea = *(*int64)(unsafe.Add(a, uint32(d)+32))
	eb = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ea - eb
	ec = *(*int64)(unsafe.Add(a, uint32(d)+40))
	ed = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ec - ed
	ee = *(*int64)(unsafe.Add(a, uint32(d)+48))
	ef = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ee - ef
	Z = 0
	cq = m.G0
	p = cq - 16
	m.G0 = p
	aI = *(*int32)(unsafe.Add(a, uint32(e)+216))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+216))
	if aI != cr {
		E = Z
		goto i
	}
	switch aI - 1 {
	case 0, 1:
		goto z
	case 2:
		goto A
	default:
		E = Z
	}
i:
	aK = E
B:
	if aK != 0 {
		goto C
	}
	ei = *(*int64)(unsafe.Add(a, uint32(e)+176))
	ej = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aM = base.I32_trunc_sat_f64_s(base.F64_abs(base.F64_div(base.F64_convert_i64_s(ei-ej), float64(86400))))
D:
	m.G0 = p + 16
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_s(aM)
	ab = cp - co
	aN = 3600
	aO = base.I32_div_s(ab, aN)
	cK = base.I32_div_s(base.I32_extend16_s(ab-aO*aN), int32(60))
	K = base.I64_extend_i32_s(ab)
	aP = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ek = *(*int64)(unsafe.Add(a, uint32(d)+176))
	el = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if ek < el {
		goto E
	}
	aR = aP
F:
	bu = base.I64_extend16_s(base.I64_extend_i32_u(cK))
	bv = base.I64_extend_i32_s(aO)
	if aR != 0 {
		goto G
	}
	v = d
H:
	z = 0
	bw = 1000000
	aS = c + 40
	m.StepsLeft = b - 1
	Fn483(m, z, bw, bw, c+48, aS)
	a = m.M
	b = m.StepsLeft
	L = 60
	aT = c + 32
	m.StepsLeft = b - 1
	Fn483(m, z, L, L, aS, aT)
	a = m.M
	b = m.StepsLeft
	aU = c + 24
	m.StepsLeft = b - 1
	Fn483(m, z, L, L, aT, aU)
	a = m.M
	b = m.StepsLeft
	bx = 24
	ac = c + 16
	m.StepsLeft = b - 1
	Fn483(m, z, bx, bx, aU, ac)
	a = m.M
	b = m.StepsLeft
	al = 12
	aV = 8
	q = c + aV
	m.StepsLeft = b - 1
	Fn483(m, z, al, al, q, c)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn483(m, 1, 13, al, v+aV, v)
	a = m.M
	b = m.StepsLeft
	by = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(v)))
	if cL != 0 {
		goto I
	}
	ao = bz
	bE = bA
	ap = by
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= ap {
		goto r
	}
	eu = *(*int64)(unsafe.Add(a, uint32(q)))
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(q))) = eu - bF
	aq = ao - bF
	cN = base.B2i32(aq <= 0)
	if aq <= 0 {
		goto K
	}
	ar = aq
L:
	O = bE - base.I64_extend_i32_u(cN)
	if O&3 == 0 {
		goto M
	}
N:
	aX = 9004384
O:
	ex = int64(*(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ar)<<2+aX))))
	bH = ap + ex
	*(*int64)(unsafe.Add(a, uint32(ac))) = bH
	ao = ar
	bE = O
	ap = bH
	goto J
a:
	m.G0 = g + 32
	m.StepsLeft = b
	return o
f:
	m.StepsLeft = b - 1
	f = Fn491(m)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 0
	a7 = g + 4
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+216))
	if cZ != 3 {
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+216))
	if c0 != 3 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+64))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+64))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	m.StepsLeft = b - 1
	c5 = Fn6137(m, c2, c4)
	a = m.M
	b = m.StepsLeft
	if c5 != 0 {
		goto j
	}
	bO = *(*int64)(unsafe.Add(a, uint32(k)))
	bP = *(*int64)(unsafe.Add(a, uint32(j)))
	if bP < bO {
		goto d
	}
	if bO != bP {
		goto e
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if bR < bQ {
		goto d
	}
	if bQ != bR {
		goto e
	}
	eL = *(*int64)(unsafe.Add(a, uint32(k)+16))
	eM = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if eM < eL {
		goto d
	}
	eN = *(*int64)(unsafe.Add(a, uint32(k)+16))
	eO = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if eN == eO {
		goto P
	}
Q:
	eR = *(*int64)(unsafe.Add(a, uint32(k)+16))
	eS = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if eR != eS {
		goto s
	}
	eT = *(*int64)(unsafe.Add(a, uint32(k)+24))
	eU = *(*int64)(unsafe.Add(a, uint32(j)+24))
	if eT != eU {
		goto s
	}
	eV = *(*int64)(unsafe.Add(a, uint32(k)+32))
	eW = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if eW < eV {
		goto d
	}
s:
	eX = *(*int64)(unsafe.Add(a, uint32(k)+16))
	eY = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if eX != eY {
		goto k
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(k)+24))
	e0 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	if eZ != e0 {
		goto k
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	e2 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if e1 != e2 {
		goto k
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(k)+40))
	e4 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	if e4 < e3 {
		goto d
	}
k:
	e5 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	e6 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if e5 != e6 {
		goto e
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	e8 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	if e7 != e8 {
		goto e
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	fa = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if e9 != fa {
		goto e
	}
	fb = *(*int64)(unsafe.Add(a, uint32(k)+40))
	fc = *(*int64)(unsafe.Add(a, uint32(j)+40))
	if fb != fc {
		goto e
	}
	fd = *(*int64)(unsafe.Add(a, uint32(k)+48))
	fe = *(*int64)(unsafe.Add(a, uint32(j)+48))
	if fe < fd {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	fh = *(*int64)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fi = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f))) = fh - fi
	fj = *(*int64)(unsafe.Add(a, uint32(l)+8))
	fk = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fj - fk
	fl = *(*int64)(unsafe.Add(a, uint32(l)+16))
	fm = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fl - fm
	fn = *(*int64)(unsafe.Add(a, uint32(l)+24))
	fo = *(*int64)(unsafe.Add(a, uint32(n)+24))
	at = fn - fo
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = at
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+216))
	if c6 != 3 {
		goto R
	}
	bV = at
S:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+216))
	if c7 != 3 {
		goto T
	}
U:
	fr = *(*int64)(unsafe.Add(a, uint32(l)+32))
	fs = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = fr - fs
	ft = int64(*(*int32)(unsafe.Add(a, uint32(n)+56)))
	fu = *(*int64)(unsafe.Add(a, uint32(l)+40))
	fv = *(*int64)(unsafe.Add(a, uint32(n)+40))
	fw = int64(*(*int32)(unsafe.Add(a, uint32(l)+56)))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ft + (fu - (fv + fw))
	fx = *(*int64)(unsafe.Add(a, uint32(l)+48))
	fy = *(*int64)(unsafe.Add(a, uint32(n)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = fx - fy
	ag = 0
	c8 = m.G0
	r = c8 - 16
	m.G0 = r
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+216))
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+216))
	if a8 != c9 {
		J = ag
		goto l
	}
	switch a8 - 1 {
	case 0, 1:
		goto V
	case 2:
		goto W
	default:
		J = ag
	}
l:
	ba = J
X:
	if ba != 0 {
		goto Y
	}
	fB = *(*int64)(unsafe.Add(a, uint32(n)+176))
	fC = *(*int64)(unsafe.Add(a, uint32(l)+176))
	bc = base.I32_trunc_sat_f64_s(base.F64_abs(base.F64_div(base.F64_convert_i64_s(fB-fC), float64(86400))))
Z:
	m.G0 = r + 16
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = base.I64_extend_i32_s(bc)
	ds = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if ds != 0 {
		goto aa
	}
	y = l
ab:
	B = 0
	bY = 1000000
	bd = f + 40
	m.StepsLeft = b - 1
	Fn483(m, B, bY, bY, f+48, bd)
	a = m.M
	b = m.StepsLeft
	Q = 60
	be = f + 32
	m.StepsLeft = b - 1
	Fn483(m, B, Q, Q, bd, be)
	a = m.M
	b = m.StepsLeft
	bf = f + 24
	m.StepsLeft = b - 1
	Fn483(m, B, Q, Q, be, bf)
	a = m.M
	b = m.StepsLeft
	bZ = 24
	ai = f + 16
	m.StepsLeft = b - 1
	Fn483(m, B, bZ, bZ, bf, ai)
	a = m.M
	b = m.StepsLeft
	au = 12
	bg = 8
	s = f + bg
	m.StepsLeft = b - 1
	Fn483(m, B, au, au, s, f)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(f)+68))
	m.StepsLeft = b - 1
	Fn483(m, 1, 13, au, y+bg, y)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	b1 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(y)))
	if dt != 0 {
		goto ac
	}
	ax = b1
	b6 = b2
	ay = b0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= ay {
		goto t
	}
	fH = *(*int64)(unsafe.Add(a, uint32(s)))
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(s))) = fH - b7
	az = ax - b7
	dv = base.B2i32(az <= 0)
	if az <= 0 {
		goto ae
	}
	aA = az
af:
	S = b6 - base.I64_extend_i32_u(dv)
	if S&3 == 0 {
		goto ag
	}
u:
	bi = 9004384
ah:
	fK = int64(*(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aA)<<2+bi))))
	b9 = ay + fK
	*(*int64)(unsafe.Add(a, uint32(ai))) = b9
	ax = aA
	b6 = S
	ay = b9
	goto ad
p:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(aH))) = i
	*(*int32)(unsafe.Add(a, uint32(aG))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto c
g:
	bn = *(*int64)(unsafe.Add(a, uint32(i)+176))
	bo = *(*int64)(unsafe.Add(a, uint32(h)+176))
	if bo < bn {
		goto b
	}
	if bn != bo {
		goto c
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(i)+48))
	d1 = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if d0 <= d1 {
		goto c
	}
	goto b
x:
	dA = *(*int64)(unsafe.Add(a, uint32(i)+24))
	dB = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if dB < dA {
		goto b
	}
	goto y
A:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.StepsLeft = b - 1
	cA = Fn6137(m, cx, cz)
	a = m.M
	b = m.StepsLeft
	if cA != 0 {
		E = Z
		goto i
	}
	E = 1
	goto i
z:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aJ = 3600
	cu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aK = base.B2i32(cs+ct*aJ == cu+cv*aJ)
	goto B
C:
	m.StepsLeft = b - 1
	aa = Fn489(m, e, d)
	a = m.M
	b = m.StepsLeft
	cB = base.B2i32(aa < 0)
	if aa < 0 {
		goto ai
	}
	t = d
aj:
	cC = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+40))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+48))
	m.StepsLeft = b - 1
	Fn499(m, cC, cD, cE, cF, p+8)
	a = m.M
	b = m.StepsLeft
	if aa < 0 {
		goto ak
	}
	u = e
al:
	cG = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+40))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+48))
	m.StepsLeft = b - 1
	Fn499(m, cG, cH, cI, cJ, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eg = Fn485(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eh = Fn485(m, d)
	a = m.M
	b = m.StepsLeft
	bp = eg - eh
	bq = bp >> 63
	aL = base.I32_wrap_i64(bp ^ bq - bq)
	fL = *(*float64)(unsafe.Add(a, uint32(p)))
	fM = *(*float64)(unsafe.Add(a, uint32(p)+8))
	aM = aL - base.B2i32(0 < aL)&base.F64_lt(fL, fM)
	goto D
ai:
	t = e
	goto aj
ak:
	u = d
	goto al
E:
	aQ = 1 - aP
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aQ
	em = *(*int64)(unsafe.Add(a, uint32(c)+40))
	en = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aj = 60
	br = em - K + en*aj
	bs = br >> 63
	ak = br ^ bs - bs
	eo = base.I64_rem_s(ak, aj)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eo
	bt = base.I64_div_s(ak, int64(3600))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bt
	ep = base.I64_div_s(bt*-3600+ak, aj)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ep
	aR = aQ
	goto F
G:
	v = e
	goto H
am:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+68))
	switch cO {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
v:
	bL = *(*int64)(unsafe.Add(a, uint32(d)+176))
	eH = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if bL-eH < 86400 {
		o = c
		goto a
	}
	eI = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	a3 = g + 20
	a4 = g + 8
	af = 0
	cU = m.G0
	H = cU - 16
	m.G0 = H
	if a2 == af {
		I = af
		goto m
	}
	m.StepsLeft = b - 1
	a5 = Fn479(m, a2, bL-eI, H+8)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		I = af
		goto m
	}
	if a3 != 0 {
		goto ap
	}
aq:
	a6 = 1
	if a4 == 0 {
		I = a6
		goto m
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(a4))) = eJ
	I = a6
m:
	m.G0 = H + 16
	if I == 0 {
		o = c
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if bN <= bM {
		o = c
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bM < bN-base.I64_extend_i32_s(cW-cX) {
		o = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 24
	eK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eK - 1
	o = c
	goto a
r:
	bI = 12
	m.StepsLeft = b - 1
	Fn483(m, 0, bI, bI, q, c)
	a = m.M
	b = m.StepsLeft
	goto am
I:
	N = bz
	A = bA
	am = by
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= am {
		goto r
	}
	eq = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = eq - 1
	if A&3 == 0 {
		goto as
	}
at:
	aW = 9004384
au:
	et = int64(*(*int32)(unsafe.Add(a, uint32(aW+base.I32_wrap_i64(N)<<2))))
	bC = am + et
	*(*int64)(unsafe.Add(a, uint32(ac))) = bC
	an = N + 1
	cM = base.B2i32(12 < an)
	if 12 < an {
		goto av
	}
	bD = an
aw:
	N = bD
	A = A + base.I64_extend_i32_u(cM)
	am = bC
	goto ar
as:
	er = base.I64_rem_s(A, int64(400))
	bB = 0
	es = base.I64_rem_s(A, int64(100))
	if base.B2i32(er == bB)|base.B2i32(es != bB) != 0 {
		aW = 9004320
		goto au
	}
	goto at
av:
	bD = N - 11
	goto aw
K:
	ar = ao + 11
	goto L
M:
	ev = base.I64_rem_s(O, int64(400))
	bG = 0
	ew = base.I64_rem_s(O, int64(100))
	if base.B2i32(ev == bG)|base.B2i32(ew != bG) != 0 {
		aX = 9004320
		goto O
	}
	goto N
an:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cR != 1 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if ad == 0 {
		o = c
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aY = g + 20
	aZ = g + 8
	ae = 0
	cS = m.G0
	F = cS - 16
	m.G0 = F
	if ad == ae {
		G = ae
		goto n
	}
	m.StepsLeft = b - 1
	a0 = Fn479(m, ad, eC, F+8)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		G = ae
		goto n
	}
	if aY != 0 {
		goto ax
	}
ay:
	a1 = 1
	if aZ == 0 {
		G = a1
		goto n
	}
	eD = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = eD
	G = a1
n:
	m.G0 = F + 16
	if G == 0 {
		o = c
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+176))
	bK = bJ + 86400
	P = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(P < bK)&base.B2i32(bK <= K+P) != 0 {
		o = c
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(d)+176))
	eE = base.I64_rem_s(K-bJ+as, int64(86400))
	if base.B2i32(as < P)|base.B2i32(eE <= as-P) != 0 {
		o = c
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eF - bv
	eG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eG - bu
	o = c
	goto a
ao:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cP != 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cQ == 0 {
		o = c
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(d)+176))
	ez = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if 86399 < ey+K-ez {
		o = c
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eA - bv
	eB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eB - bu
	o = c
	goto a
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cT
	goto ay
ap:
	cV = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cV
	goto aq
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(a7))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 1
	goto e
j:
	bS = *(*int64)(unsafe.Add(a, uint32(k)+176))
	bT = *(*int64)(unsafe.Add(a, uint32(j)+176))
	if bT < bS {
		goto d
	}
	if bS != bT {
		goto e
	}
	ff = *(*int64)(unsafe.Add(a, uint32(k)+48))
	fg = *(*int64)(unsafe.Add(a, uint32(j)+48))
	if ff <= fg {
		goto e
	}
	goto d
P:
	eP = *(*int64)(unsafe.Add(a, uint32(k)+24))
	eQ = *(*int64)(unsafe.Add(a, uint32(j)+24))
	if eQ < eP {
		goto d
	}
	goto Q
R:
	fp = int64(*(*int32)(unsafe.Add(a, uint32(n)+68)))
	bU = at + fp
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bU
	bV = bU
	goto S
T:
	fq = int64(*(*int32)(unsafe.Add(a, uint32(l)+68)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bV - fq
	goto U
W:
	de = *(*int32)(unsafe.Add(a, uint32(n)+64))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(l)+64))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.StepsLeft = b - 1
	di = Fn6137(m, df, dh)
	a = m.M
	b = m.StepsLeft
	if di != 0 {
		J = ag
		goto l
	}
	J = 1
	goto l
V:
	da = *(*int32)(unsafe.Add(a, uint32(n)+56))
	db = *(*int32)(unsafe.Add(a, uint32(n)+68))
	a9 = 3600
	dc = *(*int32)(unsafe.Add(a, uint32(l)+56))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+68))
	ba = base.B2i32(da+db*a9 == dc+dd*a9)
	goto X
Y:
	m.StepsLeft = b - 1
	ah = Fn489(m, n, l)
	a = m.M
	b = m.StepsLeft
	dj = base.B2i32(ah < 0)
	if ah < 0 {
		goto az
	}
	w = l
aA:
	dk = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(w)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(w)+40))
	dn = *(*int32)(unsafe.Add(a, uint32(w)+48))
	m.StepsLeft = b - 1
	Fn499(m, dk, dl, dm, dn, r+8)
	a = m.M
	b = m.StepsLeft
	if ah < 0 {
		goto aB
	}
	x = n
aC:
	do = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+40))
	dr = *(*int32)(unsafe.Add(a, uint32(x)+48))
	m.StepsLeft = b - 1
	Fn499(m, do, dp, dq, dr, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fz = Fn485(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fA = Fn485(m, l)
	a = m.M
	b = m.StepsLeft
	bW = fz - fA
	bX = bW >> 63
	bb = base.I32_wrap_i64(bW ^ bX - bX)
	fN = *(*float64)(unsafe.Add(a, uint32(r)))
	fO = *(*float64)(unsafe.Add(a, uint32(r)+8))
	bc = bb - base.B2i32(0 < bb)&base.F64_lt(fN, fO)
	goto Z
az:
	w = n
	goto aA
aB:
	x = l
	goto aC
aa:
	y = n
	goto ab
aD:
	o = f
	goto a
t:
	ca = 12
	m.StepsLeft = b - 1
	Fn483(m, 0, ca, ca, s, f)
	a = m.M
	b = m.StepsLeft
	goto aD
ac:
	R = b1
	C = b2
	av = b0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= av {
		goto t
	}
	fD = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = fD - 1
	if C&3 == 0 {
		goto aF
	}
aG:
	bh = 9004384
aH:
	fG = int64(*(*int32)(unsafe.Add(a, uint32(bh+base.I32_wrap_i64(R)<<2))))
	b4 = av + fG
	*(*int64)(unsafe.Add(a, uint32(ai))) = b4
	aw = R + 1
	du = base.B2i32(12 < aw)
	if 12 < aw {
		goto aI
	}
	b5 = aw
aJ:
	R = b5
	C = C + base.I64_extend_i32_u(du)
	av = b4
	goto aE
aF:
	fE = base.I64_rem_s(C, int64(400))
	b3 = 0
	fF = base.I64_rem_s(C, int64(100))
	if base.B2i32(fE == b3)|base.B2i32(fF != b3) != 0 {
		bh = 9004320
		goto aH
	}
	goto aG
aI:
	b5 = R - 11
	goto aJ
ae:
	aA = ax + 11
	goto af
ag:
	fI = base.I64_rem_s(S, int64(400))
	b8 = 0
	fJ = base.I64_rem_s(S, int64(100))
	if base.B2i32(fI == b8)|base.B2i32(fJ != b8) != 0 {
		bi = 9004320
		goto ah
	}
	goto u
	goto u
}
func Fn628(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bj, bT, bU, bV, bW, aR, bX, bk, aS, bl, aT, bm, aU, bY, bn, bZ int64
	var bo, b0, ai, b1, b2 int64
	var b3, c, b4, b5, b6, K, aV, b7, b8, L, aW, b9, ca, N, aX, cb int32
	var cc, O, aY, cd, aZ, bp, bq, aj, P, ak, ce, Q, a0, cf, cg, R int32
	var a1, ch, ci, S, a2, cj, a3, br, bs, al, T, am, ck, U, a4, cl int32
	var a5, bt, bu, an, V, ao, cm, W, a6, cn, co, X, a7, cp, cq, Y int32
	var a8, cr, cs, Z, a9, ct, cu, aa, ba, cv, ap, bb, cw int32
	var bv, bw, ab, bx, by, ac, e, cx, aq, ar, cy, cz, cA, cB, u, cC float64
	var as, at, cD, cE, cF, cG, v, f, cH, au, av, cI, cJ, cK, cL, w float64
	var cM, aw, ax, cN, cO, cP, cQ, x, g, y, cR, cS, cT, ad, cU, bc float64
	var h, bd, bz, i, cV, ay, az, cW, cX, cY, cZ, z, c0, aA, aB, c1 float64
	var c2, c3, c4, A, bA, bB, bC, bD, j, c5, aC, aD, c6, c7, c8, c9 float64
	var B, be, bE, k, C, da, db, dc, ae, dd, bf, l, bF, bg, de, aE float64
	var aF, df, dg, dh, di, D, t, af, dj, dk, dl, ag, dm, bh, n, bG float64
	var bH, o, dn, aG, aH, do, dp, dq, dr, E, p, ds, aI, aJ, dt, du float64
	var dv, dw, F, dx, aK, aL, dy, dz, dA, dB, G, dC, aM, aN, dD, dE float64
	var dF, dG, H, J, dH, aO, aP, dI, dJ, dK, dL, I, q, bI, s, bJ float64
	var r, bK, bL, bM, d, bi, aQ, bN, bO, ah, bP, bQ, bR, bS float64
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = bj
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 12
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = bj
	bT = *(*int64)(unsafe.Add(b, uint32(l0)+176))
	m.StepsLeft = a - 1
	Fn486(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	c = Fn487(m)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto r
	}
	bU = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(c))) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = aR
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = bW
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = aR
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = aR
	m.StepsLeft = a - 1
	Fn486(m, c, 0)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto r
	}
	bX = *(*int64)(unsafe.Add(b, uint32(c)+176))
	bv = base.F64_convert_i64_s(bX)
	bw = float64(-360)
	ab = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_div(bv, float64(86400)), float64(2.4405875e+06)), float64(-2.451545e+06)), float64(2)), base.F64_div(l1, bw))
	bx = base.F64_add(base.F64_mul(ab, float64(0.9856002585)), float64(356.047))
	by = base.F64_add(bx, base.F64_mul(base.F64_floor(base.F64_mul(bx, float64(0.002777777777777778))), bw))
	ac = base.F64_add(base.F64_mul(ab, float64(-1.151e-09)), float64(0.016709))
	e = base.F64_mul(by, float64(0.017453292519943295))
	b6 = m.G0
	K = b6 - 16
	m.G0 = K
	aV = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(aV) <= 1072243195 {
		goto w
	}
	if 2146435072 <= uint32(aV) {
		goto x
	}
	m.StepsLeft = a - 1
	b7 = Fn6061(m, e, K)
	b = m.M
	a = m.StepsLeft
	aq = *(*float64)(unsafe.Add(b, uint32(K)+8))
	ar = *(*float64)(unsafe.Add(b, uint32(K)))
	switch b7&3 - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	m.StepsLeft = a - 1
	cy = Fn6062(m, ar, aq, 1)
	b = m.M
	a = m.StepsLeft
	u = cy
d:
	m.G0 = K + 16
	b8 = m.G0
	L = b8 - 16
	m.G0 = L
	aW = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(aW) <= 1072243195 {
		goto B
	}
	if 2146435072 <= uint32(aW) {
		v = base.F64_sub(e, e)
		goto e
	}
	m.StepsLeft = a - 1
	b9 = Fn6061(m, e, L)
	b = m.M
	a = m.StepsLeft
	as = *(*float64)(unsafe.Add(b, uint32(L)+8))
	at = *(*float64)(unsafe.Add(b, uint32(L)))
	switch b9&3 - 1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	m.StepsLeft = a - 1
	cD = Fn6060(m, at, as)
	b = m.M
	a = m.StepsLeft
	v = cD
e:
	m.G0 = L + 16
	f = base.F64_mul(base.F64_add(by, base.F64_mul(base.F64_mul(base.F64_mul(ac, float64(57.29577951308232)), u), base.F64_add(base.F64_mul(ac, v), float64(1)))), float64(0.017453292519943295))
	ca = m.G0
	N = ca - 16
	m.G0 = N
	aX = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(aX) <= 1072243195 {
		goto F
	}
	if 2146435072 <= uint32(aX) {
		w = base.F64_sub(f, f)
		goto f
	}
	m.StepsLeft = a - 1
	cb = Fn6061(m, f, N)
	b = m.M
	a = m.StepsLeft
	au = *(*float64)(unsafe.Add(b, uint32(N)+8))
	av = *(*float64)(unsafe.Add(b, uint32(N)))
	switch cb&3 - 1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	m.StepsLeft = a - 1
	cI = Fn6060(m, av, au)
	b = m.M
	a = m.StepsLeft
	w = cI
f:
	m.G0 = N + 16
	cc = m.G0
	O = cc - 16
	m.G0 = O
	aY = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(aY) <= 1072243195 {
		goto J
	}
	if 2146435072 <= uint32(aY) {
		goto K
	}
	m.StepsLeft = a - 1
	cd = Fn6061(m, f, O)
	b = m.M
	a = m.StepsLeft
	aw = *(*float64)(unsafe.Add(b, uint32(O)+8))
	ax = *(*float64)(unsafe.Add(b, uint32(O)))
	switch cd&3 - 1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	m.StepsLeft = a - 1
	cN = Fn6062(m, ax, aw, 1)
	b = m.M
	a = m.StepsLeft
	x = cN
g:
	m.G0 = O + 16
	g = base.F64_mul(base.F64_sqrt(base.F64_sub(float64(1), base.F64_mul(ac, ac))), x)
	y = base.F64_sub(w, ac)
	if base.F64_eq(y, y)&base.F64_eq(g, g) == 0 {
		goto O
	}
	bk = base.I64_reinterpret_f64(y)
	aZ = base.I32_wrap_i64(int64(uint64(bk) >> 32))
	bp = base.I32_wrap_i64(bk)
	if aZ-1072693248|bp == 0 {
		goto P
	}
	bq = int32(uint32(aZ)>>30) & 2
	aS = base.I64_reinterpret_f64(g)
	aj = bq | base.I32_wrap_i64(int64(uint64(aS)>>63))
	P = base.I32_wrap_i64(int64(uint64(aS)>>32)) & 2147483647
	if P|base.I32_wrap_i64(aS) == 0 {
		goto Q
	}
	ak = aZ & 2147483647
	if ak|bp == 0 {
		goto R
	}
	if ak == 2146435072 {
		goto S
	}
	if base.B2i32(P != 2146435072)&base.B2i32(uint32(P) <= uint32(ak+67108864)) == 0 {
		goto T
	}
	if bq != 0 {
		goto U
	}
V:
	m.StepsLeft = a - 1
	cT = Fn6058(m, base.F64_abs(base.F64_div(g, y)))
	b = m.M
	a = m.StepsLeft
	ad = cT
W:
	switch aj - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
		bc = ad
	}
s:
	h = bc
a:
	bd = base.F64_add(base.F64_add(base.F64_mul(ab, float64(4.70935e-05)), float64(282.9404)), base.F64_mul(h, float64(57.29577951308232)))
	if base.F64_ge(bd, float64(360)) != 0 {
		goto aa
	}
	bz = bd
ab:
	i = base.F64_mul(bz, float64(0.017453292519943295))
	ce = m.G0
	Q = ce - 16
	m.G0 = Q
	a0 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(a0) <= 1072243195 {
		goto ac
	}
	if 2146435072 <= uint32(a0) {
		z = base.F64_sub(i, i)
		goto h
	}
	m.StepsLeft = a - 1
	cf = Fn6061(m, i, Q)
	b = m.M
	a = m.StepsLeft
	ay = *(*float64)(unsafe.Add(b, uint32(Q)+8))
	az = *(*float64)(unsafe.Add(b, uint32(Q)))
	switch cf&3 - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
	}
	m.StepsLeft = a - 1
	cW = Fn6060(m, az, ay)
	b = m.M
	a = m.StepsLeft
	z = cW
h:
	m.G0 = Q + 16
	cg = m.G0
	R = cg - 16
	m.G0 = R
	a1 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(a1) <= 1072243195 {
		goto ag
	}
	if 2146435072 <= uint32(a1) {
		goto ah
	}
	m.StepsLeft = a - 1
	ch = Fn6061(m, i, R)
	b = m.M
	a = m.StepsLeft
	aA = *(*float64)(unsafe.Add(b, uint32(R)+8))
	aB = *(*float64)(unsafe.Add(b, uint32(R)))
	switch ch&3 - 1 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
	}
	m.StepsLeft = a - 1
	c1 = Fn6062(m, aB, aA, 1)
	b = m.M
	a = m.StepsLeft
	A = c1
i:
	m.G0 = R + 16
	bA = base.F64_add(base.F64_mul(ab, float64(0.985647352)), float64(818.9874))
	bB = float64(0.002777777777777778)
	bC = float64(-360)
	bD = base.F64_add(l1, base.F64_add(base.F64_add(bA, base.F64_mul(base.F64_floor(base.F64_mul(bA, bB)), bC)), float64(180)))
	j = base.F64_mul(base.F64_add(base.F64_mul(ab, float64(-3.563e-07)), float64(23.4393)), float64(0.017453292519943295))
	ci = m.G0
	S = ci - 16
	m.G0 = S
	a2 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32)) & 2147483647
	if uint32(a2) <= 1072243195 {
		goto al
	}
	if 2146435072 <= uint32(a2) {
		B = base.F64_sub(j, j)
		goto j
	}
	m.StepsLeft = a - 1
	cj = Fn6061(m, j, S)
	b = m.M
	a = m.StepsLeft
	aC = *(*float64)(unsafe.Add(b, uint32(S)+8))
	aD = *(*float64)(unsafe.Add(b, uint32(S)))
	switch cj&3 - 1 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	m.StepsLeft = a - 1
	c6 = Fn6060(m, aD, aC)
	b = m.M
	a = m.StepsLeft
	B = c6
j:
	m.G0 = S + 16
	be = base.F64_sqrt(base.F64_add(base.F64_mul(y, y), base.F64_mul(g, g)))
	bE = base.F64_mul(A, be)
	k = base.F64_mul(B, bE)
	C = base.F64_mul(be, z)
	if base.F64_eq(C, C)&base.F64_eq(k, k) == 0 {
		goto ap
	}
	bl = base.I64_reinterpret_f64(C)
	a3 = base.I32_wrap_i64(int64(uint64(bl) >> 32))
	br = base.I32_wrap_i64(bl)
	if a3-1072693248|br == 0 {
		goto aq
	}
	bs = int32(uint32(a3)>>30) & 2
	aT = base.I64_reinterpret_f64(k)
	al = bs | base.I32_wrap_i64(int64(uint64(aT)>>63))
	T = base.I32_wrap_i64(int64(uint64(aT)>>32)) & 2147483647
	if T|base.I32_wrap_i64(aT) == 0 {
		goto ar
	}
	am = a3 & 2147483647
	if am|br == 0 {
		goto as
	}
	if am == 2146435072 {
		goto at
	}
	if base.B2i32(T != 2146435072)&base.B2i32(uint32(T) <= uint32(am+67108864)) == 0 {
		goto au
	}
	if bs != 0 {
		goto av
	}
aw:
	m.StepsLeft = a - 1
	dc = Fn6058(m, base.F64_abs(base.F64_div(k, C)))
	b = m.M
	a = m.StepsLeft
	ae = dc
ax:
	switch al - 1 {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
		bf = ae
	}
t:
	l = bf
b:
	bF = base.F64_sub(base.F64_add(bD, base.F64_mul(base.F64_floor(base.F64_mul(bD, bB)), bC)), base.F64_mul(l, float64(57.29577951308232)))
	bg = base.F64_add(base.F64_div(base.F64_add(bF, base.F64_mul(base.F64_floor(base.F64_add(base.F64_mul(bF, float64(0.002777777777777778)), float64(0.5))), float64(-360))), float64(-15)), float64(12))
	ck = m.G0
	U = ck - 16
	m.G0 = U
	a4 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32)) & 2147483647
	if uint32(a4) <= 1072243195 {
		goto aB
	}
	if 2146435072 <= uint32(a4) {
		goto aC
	}
	m.StepsLeft = a - 1
	cl = Fn6061(m, j, U)
	b = m.M
	a = m.StepsLeft
	aE = *(*float64)(unsafe.Add(b, uint32(U)+8))
	aF = *(*float64)(unsafe.Add(b, uint32(U)))
	switch cl&3 - 1 {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	m.StepsLeft = a - 1
	df = Fn6062(m, aF, aE, 1)
	b = m.M
	a = m.StepsLeft
	D = df
k:
	m.G0 = U + 16
	t = base.F64_mul(D, bE)
	af = base.F64_sqrt(base.F64_add(base.F64_mul(C, C), base.F64_mul(k, k)))
	if base.F64_eq(af, af)&base.F64_eq(t, t) == 0 {
		goto aG
	}
	bm = base.I64_reinterpret_f64(af)
	a5 = base.I32_wrap_i64(int64(uint64(bm) >> 32))
	bt = base.I32_wrap_i64(bm)
	if a5-1072693248|bt == 0 {
		goto aH
	}
	bu = int32(uint32(a5)>>30) & 2
	aU = base.I64_reinterpret_f64(t)
	an = bu | base.I32_wrap_i64(int64(uint64(aU)>>63))
	V = base.I32_wrap_i64(int64(uint64(aU)>>32)) & 2147483647
	if V|base.I32_wrap_i64(aU) == 0 {
		goto aI
	}
	ao = a5 & 2147483647
	if ao|bt == 0 {
		goto aJ
	}
	if ao == 2146435072 {
		goto aK
	}
	if base.B2i32(V != 2146435072)&base.B2i32(uint32(V) <= uint32(ao+67108864)) == 0 {
		goto aL
	}
	if bu != 0 {
		goto aM
	}
aN:
	m.StepsLeft = a - 1
	dl = Fn6058(m, base.F64_abs(base.F64_div(t, af)))
	b = m.M
	a = m.StepsLeft
	ag = dl
aO:
	switch an - 1 {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	default:
		bh = ag
	}
u:
	n = bh
c:
	if l4 != 0 {
		goto aS
	}
	bG = l3
aT:
	bH = base.F64_mul(bg, float64(3600))
	*(*int64)(unsafe.Add(b, uint32(l9))) = base.I64_trunc_sat_f64_s(base.F64_add(bH, bv))
	o = base.F64_mul(l2, float64(0.017453292519943295))
	cm = m.G0
	W = cm - 16
	m.G0 = W
	a6 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if uint32(a6) <= 1072243195 {
		goto aU
	}
	if 2146435072 <= uint32(a6) {
		E = base.F64_sub(o, o)
		goto l
	}
	m.StepsLeft = a - 1
	cn = Fn6061(m, o, W)
	b = m.M
	a = m.StepsLeft
	aG = *(*float64)(unsafe.Add(b, uint32(W)+8))
	aH = *(*float64)(unsafe.Add(b, uint32(W)))
	switch cn&3 - 1 {
	case 0:
		goto aV
	case 1:
		goto aW
	case 2:
		goto aX
	default:
	}
	m.StepsLeft = a - 1
	do = Fn6060(m, aH, aG)
	b = m.M
	a = m.StepsLeft
	E = do
l:
	m.G0 = W + 16
	p = base.F64_mul(base.F64_mul(n, float64(57.29577951308232)), float64(0.017453292519943295))
	co = m.G0
	X = co - 16
	m.G0 = X
	a7 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(p))>>32)) & 2147483647
	if uint32(a7) <= 1072243195 {
		goto aY
	}
	if 2146435072 <= uint32(a7) {
		F = base.F64_sub(p, p)
		goto m
	}
	m.StepsLeft = a - 1
	cp = Fn6061(m, p, X)
	b = m.M
	a = m.StepsLeft
	aI = *(*float64)(unsafe.Add(b, uint32(X)+8))
	aJ = *(*float64)(unsafe.Add(b, uint32(X)))
	switch cp&3 - 1 {
	case 0:
		goto aZ
	case 1:
		goto a0
	case 2:
		goto a1
	default:
	}
	m.StepsLeft = a - 1
	dt = Fn6060(m, aJ, aI)
	b = m.M
	a = m.StepsLeft
	F = dt
m:
	m.G0 = X + 16
	cq = m.G0
	Y = cq - 16
	m.G0 = Y
	a8 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if uint32(a8) <= 1072243195 {
		goto a2
	}
	if 2146435072 <= uint32(a8) {
		goto a3
	}
	m.StepsLeft = a - 1
	cr = Fn6061(m, o, Y)
	b = m.M
	a = m.StepsLeft
	aK = *(*float64)(unsafe.Add(b, uint32(Y)+8))
	aL = *(*float64)(unsafe.Add(b, uint32(Y)))
	switch cr&3 - 1 {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	default:
	}
	m.StepsLeft = a - 1
	dy = Fn6062(m, aL, aK, 1)
	b = m.M
	a = m.StepsLeft
	G = dy
n:
	m.G0 = Y + 16
	cs = m.G0
	Z = cs - 16
	m.G0 = Z
	a9 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(p))>>32)) & 2147483647
	if uint32(a9) <= 1072243195 {
		goto a7
	}
	if 2146435072 <= uint32(a9) {
		goto a8
	}
	m.StepsLeft = a - 1
	ct = Fn6061(m, p, Z)
	b = m.M
	a = m.StepsLeft
	aM = *(*float64)(unsafe.Add(b, uint32(Z)+8))
	aN = *(*float64)(unsafe.Add(b, uint32(Z)))
	switch ct&3 - 1 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	default:
	}
	m.StepsLeft = a - 1
	dD = Fn6062(m, aN, aM, 1)
	b = m.M
	a = m.StepsLeft
	H = dD
o:
	m.G0 = Z + 16
	J = base.F64_mul(bG, float64(0.017453292519943295))
	cu = m.G0
	aa = cu - 16
	m.G0 = aa
	ba = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(J))>>32)) & 2147483647
	if uint32(ba) <= 1072243195 {
		goto bc
	}
	if 2146435072 <= uint32(ba) {
		goto bd
	}
	m.StepsLeft = a - 1
	cv = Fn6061(m, J, aa)
	b = m.M
	a = m.StepsLeft
	aO = *(*float64)(unsafe.Add(b, uint32(aa)+8))
	aP = *(*float64)(unsafe.Add(b, uint32(aa)))
	switch cv&3 - 1 {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto bg
	default:
	}
	m.StepsLeft = a - 1
	dI = Fn6062(m, aP, aO, 1)
	b = m.M
	a = m.StepsLeft
	I = dI
p:
	m.G0 = aa + 16
	q = base.F64_div(base.F64_sub(I, base.F64_mul(G, H)), base.F64_mul(E, F))
	if base.F64_ge(q, float64(1)) != 0 {
		goto bh
	}
	if base.F64_le(q, float64(-1)) != 0 {
		goto bi
	}
	ai = base.I64_reinterpret_f64(q)
	ap = base.I32_wrap_i64(int64(uint64(ai)>>32)) & 2147483647
	if 1072693248 <= uint32(ap) {
		goto bj
	}
	if uint32(ap) <= 1071644671 {
		goto bk
	}
	if ai < 0 {
		goto bl
	}
	bM = float64(1)
	d = base.F64_mul(base.F64_sub(bM, q), float64(0.5))
	bi = base.F64_sqrt(d)
	aQ = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bi) & -4294967296)
	bN = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bM)), bi), base.F64_div(base.F64_sub(d, base.F64_mul(aQ, aQ)), base.F64_add(bi, aQ))), aQ)
	bO = base.F64_add(bN, bN)
bm:
	ah = bO
q:
	bP = base.F64_div(base.F64_mul(ah, float64(57.29577951308232)), float64(15))
	bQ = base.F64_sub(bg, bP)
	bR = float64(3600)
	b1 = *(*int64)(unsafe.Add(b, uint32(c)+176))
	*(*int64)(unsafe.Add(b, uint32(l7))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bQ, bR), base.F64_convert_i64_s(b1)))
	bS = base.F64_add(bg, bP)
	b2 = *(*int64)(unsafe.Add(b, uint32(c)+176))
	*(*int64)(unsafe.Add(b, uint32(l8))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bS, bR), base.F64_convert_i64_s(b2)))
	*(*float64)(unsafe.Add(b, uint32(l5))) = bQ
	*(*float64)(unsafe.Add(b, uint32(l6))) = bS
	bb = 0
v:
	m.StepsLeft = a - 1
	Fn488(m, c)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0)+176)) = bT
		m.StepsLeft = a
		return bb
	}
r:
	m.StepsLeft = a
	return 0
w:
	if uint32(aV) < 1045430272 {
		u = e
		goto d
	}
	m.StepsLeft = a - 1
	cx = Fn6062(m, e, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	u = cx
	goto d
x:
	u = base.F64_sub(e, e)
	goto d
A:
	m.StepsLeft = a - 1
	cB = Fn6060(m, ar, aq)
	b = m.M
	a = m.StepsLeft
	u = base.F64_neg(cB)
	goto d
z:
	m.StepsLeft = a - 1
	cA = Fn6062(m, ar, aq, 1)
	b = m.M
	a = m.StepsLeft
	u = base.F64_neg(cA)
	goto d
y:
	m.StepsLeft = a - 1
	cz = Fn6060(m, ar, aq)
	b = m.M
	a = m.StepsLeft
	u = cz
	goto d
B:
	if uint32(aW) < 1044816030 {
		v = float64(1)
		goto e
	}
	m.StepsLeft = a - 1
	cC = Fn6060(m, e, float64(0))
	b = m.M
	a = m.StepsLeft
	v = cC
	goto e
E:
	m.StepsLeft = a - 1
	cG = Fn6062(m, at, as, 1)
	b = m.M
	a = m.StepsLeft
	v = cG
	goto e
D:
	m.StepsLeft = a - 1
	cF = Fn6060(m, at, as)
	b = m.M
	a = m.StepsLeft
	v = base.F64_neg(cF)
	goto e
C:
	m.StepsLeft = a - 1
	cE = Fn6062(m, at, as, 1)
	b = m.M
	a = m.StepsLeft
	v = base.F64_neg(cE)
	goto e
F:
	if uint32(aX) < 1044816030 {
		w = float64(1)
		goto f
	}
	m.StepsLeft = a - 1
	cH = Fn6060(m, f, float64(0))
	b = m.M
	a = m.StepsLeft
	w = cH
	goto f
I:
	m.StepsLeft = a - 1
	cL = Fn6062(m, av, au, 1)
	b = m.M
	a = m.StepsLeft
	w = cL
	goto f
H:
	m.StepsLeft = a - 1
	cK = Fn6060(m, av, au)
	b = m.M
	a = m.StepsLeft
	w = base.F64_neg(cK)
	goto f
G:
	m.StepsLeft = a - 1
	cJ = Fn6062(m, av, au, 1)
	b = m.M
	a = m.StepsLeft
	w = base.F64_neg(cJ)
	goto f
J:
	if uint32(aY) < 1045430272 {
		x = f
		goto g
	}
	m.StepsLeft = a - 1
	cM = Fn6062(m, f, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	x = cM
	goto g
K:
	x = base.F64_sub(f, f)
	goto g
N:
	m.StepsLeft = a - 1
	cQ = Fn6060(m, ax, aw)
	b = m.M
	a = m.StepsLeft
	x = base.F64_neg(cQ)
	goto g
M:
	m.StepsLeft = a - 1
	cP = Fn6062(m, ax, aw, 1)
	b = m.M
	a = m.StepsLeft
	x = base.F64_neg(cP)
	goto g
L:
	m.StepsLeft = a - 1
	cO = Fn6060(m, ax, aw)
	b = m.M
	a = m.StepsLeft
	x = cO
	goto g
O:
	h = base.F64_add(g, y)
	goto a
P:
	m.StepsLeft = a - 1
	cR = Fn6058(m, g)
	b = m.M
	a = m.StepsLeft
	h = cR
	goto a
Q:
	switch aj - 2 {
	case 0:
		goto bn
	case 1:
	default:
		bc = g
		goto s
	}
	h = float64(-3.141592653589793)
	goto a
bn:
	h = float64(3.141592653589793)
	goto a
R:
	h = base.F64_copysign(float64(1.5707963267948966), g)
	goto a
bo:
	cU = *(*float64)(unsafe.Add(b, uint32(aj<<3)+uint32(_consts[12])))
	bc = cU
	goto s
S:
	if P != 2146435072 {
		goto bo
	}
	cS = *(*float64)(unsafe.Add(b, uint32(aj<<3)+uint32(_consts[13])))
	h = cS
	goto a
T:
	h = base.F64_copysign(float64(1.5707963267948966), g)
	goto a
U:
	if uint32(P+67108864) < uint32(ak) {
		ad = float64(0)
		goto W
	}
	goto V
Z:
	h = base.F64_add(base.F64_add(ad, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
Y:
	h = base.F64_sub(float64(3.141592653589793), base.F64_add(ad, float64(-1.2246467991473532e-16)))
	goto a
X:
	h = base.F64_neg(ad)
	goto a
aa:
	bz = base.F64_add(bd, float64(-360))
	goto ab
ac:
	if uint32(a0) < 1044816030 {
		z = float64(1)
		goto h
	}
	m.StepsLeft = a - 1
	cV = Fn6060(m, i, float64(0))
	b = m.M
	a = m.StepsLeft
	z = cV
	goto h
af:
	m.StepsLeft = a - 1
	cZ = Fn6062(m, az, ay, 1)
	b = m.M
	a = m.StepsLeft
	z = cZ
	goto h
ae:
	m.StepsLeft = a - 1
	cY = Fn6060(m, az, ay)
	b = m.M
	a = m.StepsLeft
	z = base.F64_neg(cY)
	goto h
ad:
	m.StepsLeft = a - 1
	cX = Fn6062(m, az, ay, 1)
	b = m.M
	a = m.StepsLeft
	z = base.F64_neg(cX)
	goto h
ag:
	if uint32(a1) < 1045430272 {
		A = i
		goto i
	}
	m.StepsLeft = a - 1
	c0 = Fn6062(m, i, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	A = c0
	goto i
ah:
	A = base.F64_sub(i, i)
	goto i
ak:
	m.StepsLeft = a - 1
	c4 = Fn6060(m, aB, aA)
	b = m.M
	a = m.StepsLeft
	A = base.F64_neg(c4)
	goto i
aj:
	m.StepsLeft = a - 1
	c3 = Fn6062(m, aB, aA, 1)
	b = m.M
	a = m.StepsLeft
	A = base.F64_neg(c3)
	goto i
ai:
	m.StepsLeft = a - 1
	c2 = Fn6060(m, aB, aA)
	b = m.M
	a = m.StepsLeft
	A = c2
	goto i
al:
	if uint32(a2) < 1044816030 {
		B = float64(1)
		goto j
	}
	m.StepsLeft = a - 1
	c5 = Fn6060(m, j, float64(0))
	b = m.M
	a = m.StepsLeft
	B = c5
	goto j
ao:
	m.StepsLeft = a - 1
	c9 = Fn6062(m, aD, aC, 1)
	b = m.M
	a = m.StepsLeft
	B = c9
	goto j
an:
	m.StepsLeft = a - 1
	c8 = Fn6060(m, aD, aC)
	b = m.M
	a = m.StepsLeft
	B = base.F64_neg(c8)
	goto j
am:
	m.StepsLeft = a - 1
	c7 = Fn6062(m, aD, aC, 1)
	b = m.M
	a = m.StepsLeft
	B = base.F64_neg(c7)
	goto j
ap:
	l = base.F64_add(k, C)
	goto b
aq:
	m.StepsLeft = a - 1
	da = Fn6058(m, k)
	b = m.M
	a = m.StepsLeft
	l = da
	goto b
ar:
	switch al - 2 {
	case 0:
		goto bp
	case 1:
	default:
		bf = k
		goto t
	}
	l = float64(-3.141592653589793)
	goto b
bp:
	l = float64(3.141592653589793)
	goto b
as:
	l = base.F64_copysign(float64(1.5707963267948966), k)
	goto b
bq:
	dd = *(*float64)(unsafe.Add(b, uint32(al<<3)+uint32(_consts[12])))
	bf = dd
	goto t
at:
	if T != 2146435072 {
		goto bq
	}
	db = *(*float64)(unsafe.Add(b, uint32(al<<3)+uint32(_consts[13])))
	l = db
	goto b
au:
	l = base.F64_copysign(float64(1.5707963267948966), k)
	goto b
av:
	if uint32(T+67108864) < uint32(am) {
		ae = float64(0)
		goto ax
	}
	goto aw
aA:
	l = base.F64_add(base.F64_add(ae, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
az:
	l = base.F64_sub(float64(3.141592653589793), base.F64_add(ae, float64(-1.2246467991473532e-16)))
	goto b
ay:
	l = base.F64_neg(ae)
	goto b
aB:
	if uint32(a4) < 1045430272 {
		D = j
		goto k
	}
	m.StepsLeft = a - 1
	de = Fn6062(m, j, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	D = de
	goto k
aC:
	D = base.F64_sub(j, j)
	goto k
aF:
	m.StepsLeft = a - 1
	di = Fn6060(m, aF, aE)
	b = m.M
	a = m.StepsLeft
	D = base.F64_neg(di)
	goto k
aE:
	m.StepsLeft = a - 1
	dh = Fn6062(m, aF, aE, 1)
	b = m.M
	a = m.StepsLeft
	D = base.F64_neg(dh)
	goto k
aD:
	m.StepsLeft = a - 1
	dg = Fn6060(m, aF, aE)
	b = m.M
	a = m.StepsLeft
	D = dg
	goto k
aG:
	n = base.F64_add(t, af)
	goto c
aH:
	m.StepsLeft = a - 1
	dj = Fn6058(m, t)
	b = m.M
	a = m.StepsLeft
	n = dj
	goto c
aI:
	switch an - 2 {
	case 0:
		goto br
	case 1:
	default:
		bh = t
		goto u
	}
	n = float64(-3.141592653589793)
	goto c
br:
	n = float64(3.141592653589793)
	goto c
aJ:
	n = base.F64_copysign(float64(1.5707963267948966), t)
	goto c
bs:
	dm = *(*float64)(unsafe.Add(b, uint32(an<<3)+uint32(_consts[12])))
	bh = dm
	goto u
aK:
	if V != 2146435072 {
		goto bs
	}
	dk = *(*float64)(unsafe.Add(b, uint32(an<<3)+uint32(_consts[13])))
	n = dk
	goto c
aL:
	n = base.F64_copysign(float64(1.5707963267948966), t)
	goto c
aM:
	if uint32(V+67108864) < uint32(ao) {
		ag = float64(0)
		goto aO
	}
	goto aN
aR:
	n = base.F64_add(base.F64_add(ag, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto c
aQ:
	n = base.F64_sub(float64(3.141592653589793), base.F64_add(ag, float64(-1.2246467991473532e-16)))
	goto c
aP:
	n = base.F64_neg(ag)
	goto c
aS:
	bG = base.F64_add(l3, base.F64_div(float64(-0.2666), be))
	goto aT
aU:
	if uint32(a6) < 1044816030 {
		E = float64(1)
		goto l
	}
	m.StepsLeft = a - 1
	dn = Fn6060(m, o, float64(0))
	b = m.M
	a = m.StepsLeft
	E = dn
	goto l
aX:
	m.StepsLeft = a - 1
	dr = Fn6062(m, aH, aG, 1)
	b = m.M
	a = m.StepsLeft
	E = dr
	goto l
aW:
	m.StepsLeft = a - 1
	dq = Fn6060(m, aH, aG)
	b = m.M
	a = m.StepsLeft
	E = base.F64_neg(dq)
	goto l
aV:
	m.StepsLeft = a - 1
	dp = Fn6062(m, aH, aG, 1)
	b = m.M
	a = m.StepsLeft
	E = base.F64_neg(dp)
	goto l
aY:
	if uint32(a7) < 1044816030 {
		F = float64(1)
		goto m
	}
	m.StepsLeft = a - 1
	ds = Fn6060(m, p, float64(0))
	b = m.M
	a = m.StepsLeft
	F = ds
	goto m
a1:
	m.StepsLeft = a - 1
	dw = Fn6062(m, aJ, aI, 1)
	b = m.M
	a = m.StepsLeft
	F = dw
	goto m
a0:
	m.StepsLeft = a - 1
	dv = Fn6060(m, aJ, aI)
	b = m.M
	a = m.StepsLeft
	F = base.F64_neg(dv)
	goto m
aZ:
	m.StepsLeft = a - 1
	du = Fn6062(m, aJ, aI, 1)
	b = m.M
	a = m.StepsLeft
	F = base.F64_neg(du)
	goto m
a2:
	if uint32(a8) < 1045430272 {
		G = o
		goto n
	}
	m.StepsLeft = a - 1
	dx = Fn6062(m, o, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	G = dx
	goto n
a3:
	G = base.F64_sub(o, o)
	goto n
a6:
	m.StepsLeft = a - 1
	dB = Fn6060(m, aL, aK)
	b = m.M
	a = m.StepsLeft
	G = base.F64_neg(dB)
	goto n
a5:
	m.StepsLeft = a - 1
	dA = Fn6062(m, aL, aK, 1)
	b = m.M
	a = m.StepsLeft
	G = base.F64_neg(dA)
	goto n
a4:
	m.StepsLeft = a - 1
	dz = Fn6060(m, aL, aK)
	b = m.M
	a = m.StepsLeft
	G = dz
	goto n
a7:
	if uint32(a9) < 1045430272 {
		H = p
		goto o
	}
	m.StepsLeft = a - 1
	dC = Fn6062(m, p, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	H = dC
	goto o
a8:
	H = base.F64_sub(p, p)
	goto o
bb:
	m.StepsLeft = a - 1
	dG = Fn6060(m, aN, aM)
	b = m.M
	a = m.StepsLeft
	H = base.F64_neg(dG)
	goto o
ba:
	m.StepsLeft = a - 1
	dF = Fn6062(m, aN, aM, 1)
	b = m.M
	a = m.StepsLeft
	H = base.F64_neg(dF)
	goto o
a9:
	m.StepsLeft = a - 1
	dE = Fn6060(m, aN, aM)
	b = m.M
	a = m.StepsLeft
	H = dE
	goto o
bc:
	if uint32(ba) < 1045430272 {
		I = J
		goto p
	}
	m.StepsLeft = a - 1
	dH = Fn6062(m, J, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	I = dH
	goto p
bd:
	I = base.F64_sub(J, J)
	goto p
bg:
	m.StepsLeft = a - 1
	dL = Fn6060(m, aP, aO)
	b = m.M
	a = m.StepsLeft
	I = base.F64_neg(dL)
	goto p
bf:
	m.StepsLeft = a - 1
	dK = Fn6062(m, aP, aO, 1)
	b = m.M
	a = m.StepsLeft
	I = base.F64_neg(dK)
	goto p
be:
	m.StepsLeft = a - 1
	dJ = Fn6060(m, aP, aO)
	b = m.M
	a = m.StepsLeft
	I = dJ
	goto p
bh:
	bY = *(*int64)(unsafe.Add(b, uint32(c)+176))
	bn = base.I64_trunc_sat_f64_s(base.F64_add(bH, base.F64_convert_i64_s(bY)))
	*(*int64)(unsafe.Add(b, uint32(l8))) = bn
	*(*int64)(unsafe.Add(b, uint32(l7))) = bn
	bb = -1
	goto v
bi:
	bZ = *(*int64)(unsafe.Add(b, uint32(l0)+176))
	bo = 43200
	*(*int64)(unsafe.Add(b, uint32(l7))) = bZ - bo
	b0 = *(*int64)(unsafe.Add(b, uint32(l0)+176))
	*(*int64)(unsafe.Add(b, uint32(l8))) = b0 + bo
	bb = 1
	goto v
bj:
	if base.I32_wrap_i64(ai)|(ap-1072693248) != 0 {
		ah = base.F64_div(float64(0), base.F64_sub(q, q))
		goto q
	}
	if 0 <= ai {
		goto bt
	}
	bI = float64(3.141592653589793)
bu:
	ah = bI
	goto q
bt:
	bI = float64(0)
	goto bu
bk:
	if uint32(ap) < 1012924417 {
		bO = float64(1.5707963267948966)
		goto bm
	}
	s = base.F64_mul(q, q)
	ah = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(q, base.F64_div(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), q), float64(1.5707963267948966))
	goto q
bl:
	bJ = float64(1)
	r = base.F64_mul(base.F64_add(q, bJ), float64(0.5))
	bK = base.F64_sqrt(r)
	bL = base.F64_sub(float64(1.5707963267948966), base.F64_add(bK, base.F64_add(base.F64_mul(bK, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bJ))), float64(-6.123233995736766e-17))))
	ah = base.F64_add(bL, bL)
	goto q
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, d, C, D, ap, s, aq, ar, E, as, at, t, u, au, av int32
	var F, G, H, aw, ax, ay, q, az, I, aA, aB, J, K, L, N, O int32
	var P, Q, aC, aD, aE, c, aF, v, R, S, aG, aH, aI, w, aJ, aK int32
	var T, aL, aM, U, r, aN, aO, aP, aQ, V, W, x, aR, e, j, X int32
	var Y, Z, aS, aa, ab, ac, f, aT, h, aU, aV, k, aW, aX, l, aY int32
	var aZ, ad, a0, a1, y, ae, g, af, a2, a3, ag, a4, a5, n, a6, a7 int32
	var i, a8, ah, ai, a9, ba, z, bb int32
	var bc, bd, aj, A, ak, al, am, an, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, B, bn, bo, bp, ao, bq, br, bs, bt int64
	o = 0
	p = m.G0
	d = p + -64
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-3) <= 4294967293 {
		goto i
	}
	s = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 6 {
		goto j
	}
	E = 1
	m.StepsLeft = b - 1
	as = Fn2829(m, s, p+-4, E)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto d
	}
	J = s
	K = E
	L = 4
k:
	N = 9
	O = J
	P = L
	Q = K
l:
	m.StepsLeft = b - 1
	Fn2807(m, N, Q, 0, P, O)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	c = Fn487(m)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	w = Fn670(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = w
	be = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	m.StepsLeft = b - 1
	Fn462(m, c, be)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	T = w
n:
	bf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(bf)
	bg = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(bg)
	bh = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(bh)
	bi = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(bi)
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aL - 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aM - 1900
	bj = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bm = Fn451(m, bj, bk, bl, 0)
	a = m.M
	b = m.StepsLeft
	*(*uint32)(unsafe.Add(a, uint32(d)+32)) = uint32(bm)
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	bn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if B&3 == 0 {
		goto o
	}
p:
	U = 8643488
q:
	br = int64(*(*int32)(unsafe.Add(a, uint32(U+base.I32_wrap_i64(bn)<<2))))
	bs = bo + br - 1
	*(*uint32)(unsafe.Add(a, uint32(d)+36)) = uint32(bs)
	if l2 != 0 {
		goto r
	}
	bt = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	m.StepsLeft = b - 1
	r = Fn480(m, bt, T)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	V = r
	W = aQ
s:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = W
	m.StepsLeft = b - 1
	x = Fn4600(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	e = x
	j = 256
	X = -5
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 16
	Z = e + Y
	aS = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	if aa != 0 {
		goto u
	}
	ab = 28034768
	*(*int32)(unsafe.Add(a, _consts[14])) = ab
	ac = ab
v:
	m.StepsLeft = b - 1
	f = Fn6033(m, Z, j, aS+Y, p+-56, ac)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if f&j == f {
		goto w
	}
	g = e
	af = j
x:
	m.StepsLeft = b - 1
	Fn488(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l2 == 0 {
		goto y
	}
z:
	ag = 0
	if base.B2i32(f == ag)|base.B2i32(af == f) == ag {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if aE != 0 {
		goto c
	}
	goto e
i:
	D = 1
	m.StepsLeft = b - 1
	Fn2806(m, D, 2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		N = D
		O = o
		P = o
		Q = o
		goto l
	}
a:
	m.StepsLeft = b
	return
d:
	t = 1
	if C != t {
		goto C
	}
	H = t
D:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if ax == 0 {
		goto e
	}
	if H == 0 {
		goto c
	}
	ay = m.G0
	q = ay - 16
	m.G0 = q
	m.StepsLeft = b - 1
	az = Fn5974(m, q)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto E
	}
	bd = *(*int64)(unsafe.Add(a, uint32(q)))
	aj = bd
F:
	m.G0 = q + 16
	*(*uint32)(unsafe.Add(a, uint32(d)+56)) = uint32(aj)
	goto c
j:
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ar
	goto d
G:
	I = 2
	m.StepsLeft = b - 1
	aA = Fn2822(m, u, p+-8, I)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto B
	}
	J = u
	K = I
	L = 1
	goto k
C:
	u = l0 - -64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch au - 1 {
	case 0:
		F = 0
		G = t
	default:
		goto G
	case 3:
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = F
	H = G
	goto D
H:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	F = av
	G = 0
	goto I
E:
	m.StepsLeft = b - 1
	bc = Fn5978(m, 0)
	a = m.M
	b = m.StepsLeft
	aj = bc
	goto F
m:
	A = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	v = 0
	m.StepsLeft = b - 1
	Fn459(m, A, c, c+8, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	ak = 86400
	al = base.I64_rem_s(A, ak)
	am = al>>63&ak + al
	R = base.I32_wrap_i64(am)
	S = 60
	aG = base.I32_rem_u_s(R, S)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(aG)
	aH = base.I32_div_u_s(R, int32(3600))
	an = base.I64_extend_i32_u(aH)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	aI = base.I32_div_s(base.I32_wrap_i64(an*4294963696+am), S)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(aI)
	T = 0
	goto n
o:
	bp = base.I64_rem_s(B, int64(400))
	ao = 0
	bq = base.I64_rem_s(B, int64(100))
	if base.B2i32(bp == ao)|base.B2i32(bq != ao) != 0 {
		U = 8643424
		goto q
	}
	goto p
r:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	V = o
	W = 8521336
	goto s
u:
	ac = aa
	goto v
w:
	h = j << 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aU&64 != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	k = Fn4611(m, e, h|24)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aX & -513
	y = k
J:
	ae = X + 1
	if ae != 0 {
		e = y
		j = h
		X = ae
		goto t
	}
	g = y
	af = h
	goto x
f:
	m.StepsLeft = b - 1
	l = Fn4609(m, h|24)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = aZ + 1
	if ad != 0 {
		goto K
	}
L:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a0&64 == 0 {
		goto M
	}
N:
	y = l
	goto J
K:
	base.MemoryCopy(m, l+16, Z, ad)
	goto L
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 - 1
	goto N
y:
	m.StepsLeft = b - 1
	Fn496(m, V)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto z
A:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a4&64 != 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a5 != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn4611(m, g, f&-8+24)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a7 & -513
	z = n
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
g:
	m.StepsLeft = b - 1
	i = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ah = f + 1
	if ah != 0 {
		goto O
	}
P:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a9&64 != 0 {
		z = i
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ba - 1
	z = i
	goto h
O:
	ai = 16
	base.MemoryCopy(m, i+ai, g+ai, ah)
	goto P
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	l = *(*int64)(unsafe.Add(b, uint32(l1)))
	if l == -9999999 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8445640, 4, base.I32_wrap_i64(l))
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if n == -9999999 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8469075, 5, base.I32_wrap_i64(n))
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if o == -9999999 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8394463, 3, base.I32_wrap_i64(o))
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	p = *(*int64)(unsafe.Add(b, uint32(l1)+24))
	if p == -9999999 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8435538, 4, base.I32_wrap_i64(p))
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
k:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+32))
	if q == -9999999 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8479845, 6, base.I32_wrap_i64(q))
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
m:
	r = *(*int64)(unsafe.Add(b, uint32(l1)+40))
	if r == -9999999 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8498132, 6, base.I32_wrap_i64(r))
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
o:
	s = *(*int64)(unsafe.Add(b, uint32(l1)+48))
	if s == -9999999 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn2852(m, l0, 8453054, 8, base.F64_div(base.F64_convert_i64_s(s), float64(1e+06)))
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
q:
	m.StepsLeft = a - 1
	Fn721(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn497(m, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(l1)+212))
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8485847, 12, base.B2i32(N != 0))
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
	if e == -9999999 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8483239, 9, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
s:
	S = *(*int32)(unsafe.Add(b, uint32(l1)+216))
	switch S - 1 {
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
	if ag != 0 {
		goto w
	}
x:
	m.StepsLeft = a - 1
	Fn488(m, l1)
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
	Fn2851(m, l0, 8445640, 4, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8469075, 5, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8394463, 3, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8435538, 4, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8479845, 6, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8498132, 6, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8453054, 8, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8483239, 9, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto s
u:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if i == -9999999 {
		goto y
	}
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8485058, 4, i)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8400757, 6, base.B2i32(ac != 0))
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	m.StepsLeft = a - 1
	Fn2854(m, l0, 8445025, 7, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
v:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	if g != 0 {
		goto A
	}
B:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	if h == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn2854(m, l0, 8499178, 5, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
t:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if f == -9999999 {
		goto C
	}
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8485058, 4, f)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
D:
	V = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8400757, 6, base.B2i32(V != 0))
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8485058, 4, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto D
A:
	m.StepsLeft = a - 1
	Fn2854(m, l0, 8445025, 7, g)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto B
y:
	m.StepsLeft = a - 1
	Fn2851(m, l0, 8485058, 4, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto z
w:
	m.StepsLeft = a - 1
	ah = Fn4430(m)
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
	Fn2849(m, c, 8445640, 4, aj)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	m.StepsLeft = a - 1
	Fn2849(m, c, 8469075, 5, al)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	m.StepsLeft = a - 1
	Fn2849(m, c, 8394463, 3, an)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l1)+96))
	m.StepsLeft = a - 1
	Fn2849(m, c, 8435538, 4, ap)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l1)+104))
	m.StepsLeft = a - 1
	Fn2849(m, c, 8479845, 6, ar)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)+112))
	m.StepsLeft = a - 1
	Fn2849(m, c, 8498132, 6, at)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(l1)+168))
	if av != 0 {
		goto E
	}
F:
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
	Fn2849(m, c, 8411488, 8, aA)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	if d != 0 {
		goto G
	}
H:
	m.StepsLeft = a - 1
	Fn2856(m, l0, 8477519, 8, c)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto x
E:
	aw = *(*int32)(unsafe.Add(b, uint32(l1)+128))
	m.StepsLeft = a - 1
	Fn2849(m, c, 8394432, 7, aw)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto F
G:
	aC = base.B2i32(d == 1)
	if d == 1 {
		goto I
	}
	j = 8469063
J:
	if d == 1 {
		goto K
	}
	k = 17
L:
	m.StepsLeft = a - 1
	Fn2851(m, c, j, k, 1)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto H
I:
	j = 8469044
	goto J
K:
	k = 18
	goto L
}
func Fn876(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ap, c, E, F, aq, s, ar, G, as, at, t, au, H, av, aw int32
	var I, J, K, L, N, O, ax, ay, P, Q, o, R, u, v, S, az int32
	var aA, aB, aC, aD, k, g, T, d, U, V, l, aE, aF, W, X, Y float64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, Z, aP, aa, ab, aQ, aR, aS float64
	var e, ac, ad, ae, p, aT, aU, aV, aW, aX, aY, aZ, af, q, f, ag float64
	var ah, i, w, x, ai, aj, ak, y, z, j, al, am, r, a0, a1, a2 float64
	var n, A, B, h, an, ao, C int64
	D = 0
	ap = m.G0
	c = ap - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto h
	}
	s = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar == 5 {
		goto i
	}
	G = 1
	m.StepsLeft = b - 1
	as = Fn2825(m, s, c+8, G)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as == 0 {
		I = s
		J = G
		goto j
	}
k:
	if E == 1 {
		goto c
	}
	t = l0 - -64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au == 5 {
		goto l
	}
	H = 2
	m.StepsLeft = b - 1
	av = Fn2825(m, t, c, H)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		goto c
	}
	I = t
	J = H
j:
	K = 9
	L = I
	N = J
	O = 20
m:
	m.StepsLeft = b - 1
	Fn2807(m, K, N, 0, O, L)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ay == 1 {
		goto n
	}
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(k, float64(2)) != 0 {
		goto o
	}
	if base.F64_eq(k, float64(10)) != 0 {
		goto p
	}
	if base.F64_eq(k, float64(1)) != 0 {
		goto q
	}
	if base.F64_le(k, float64(0)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	a1 = Fn6074(m, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a2 = Fn6074(m, k)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_div(a1, a2)
	goto a
h:
	F = 1
	m.StepsLeft = b - 1
	Fn2806(m, F, 2)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		K = F
		L = D
		N = D
		O = 0
		goto m
	}
b:
	m.StepsLeft = b
	return
i:
	aA = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aA
	goto k
l:
	aB = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(c))) = aB
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	aC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aD = Fn6074(m, aC)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l1))) = aD
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	n = base.I64_reinterpret_f64(g)
	if uint64(n-4606800540372828160) <= 581272283906047 {
		goto s
	}
	P = base.I32_wrap_i64(int64(uint64(n) >> 48))
	if uint32(P-32752) <= 4294934559 {
		goto t
	}
	A = n
u:
	B = A - 4604367669032910848
	o = base.I32_wrap_i64(int64(uint64(B)>>46)) & 63 << 4
	aP = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	aa = base.F64_add(aP, base.F64_convert_i64_s(B>>52))
	ab = *(*float64)(unsafe.Add(a, _consts[16]))
	aQ = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	aR = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	aS = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	e = base.F64_mul(aQ, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(A-B&-4503599627370496), aR), aS))
	ac = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & -4294967296)
	ad = base.F64_mul(ab, ac)
	ae = base.F64_add(aa, ad)
	p = base.F64_mul(e, e)
	aT = *(*float64)(unsafe.Add(a, _consts[20]))
	aU = *(*float64)(unsafe.Add(a, _consts[21]))
	aV = *(*float64)(unsafe.Add(a, _consts[22]))
	aW = *(*float64)(unsafe.Add(a, _consts[23]))
	aX = *(*float64)(unsafe.Add(a, _consts[24]))
	aY = *(*float64)(unsafe.Add(a, _consts[25]))
	aZ = *(*float64)(unsafe.Add(a, _consts[26]))
	af = base.F64_add(ae, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(base.F64_mul(p, p), base.F64_add(base.F64_mul(e, aT), aU)), base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(e, aV), aW)), base.F64_add(base.F64_mul(e, aX), aY)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(e, ac), ab), base.F64_mul(aZ, e)), base.F64_add(ad, base.F64_sub(aa, ae)))))
v:
	q = af
d:
	*(*float64)(unsafe.Add(a, uint32(l1))) = q
	goto a
s:
	T = *(*float64)(unsafe.Add(a, _consts[16]))
	d = base.F64_add(g, float64(-1))
	U = base.F64_reinterpret_i64(base.I64_reinterpret_f64(d) & -4294967296)
	V = base.F64_mul(T, U)
	l = base.F64_mul(d, d)
	aE = *(*float64)(unsafe.Add(a, _consts[27]))
	aF = *(*float64)(unsafe.Add(a, _consts[28]))
	W = base.F64_mul(l, base.F64_add(base.F64_mul(d, aE), aF))
	X = base.F64_add(V, W)
	Y = base.F64_mul(l, l)
	aG = *(*float64)(unsafe.Add(a, _consts[29]))
	aH = *(*float64)(unsafe.Add(a, _consts[30]))
	aI = *(*float64)(unsafe.Add(a, _consts[31]))
	aJ = *(*float64)(unsafe.Add(a, _consts[32]))
	aK = *(*float64)(unsafe.Add(a, _consts[33]))
	aL = *(*float64)(unsafe.Add(a, _consts[34]))
	aM = *(*float64)(unsafe.Add(a, _consts[35]))
	aN = *(*float64)(unsafe.Add(a, _consts[36]))
	aO = *(*float64)(unsafe.Add(a, _consts[26]))
	q = base.F64_add(X, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(d, aG), aH)), base.F64_add(base.F64_mul(d, aI), aJ))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(d, aK), aL)), base.F64_add(base.F64_mul(d, aM), aN)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(d, U), T), base.F64_mul(d, aO)), base.F64_add(W, base.F64_sub(V, X)))))
	goto d
t:
	if base.F64_eq(g, float64(0)) != 0 {
		q = math.Float64frombits(uint64(0xfff0000000000000))
		goto d
	}
	if n == 9218868437227405312 {
		af = g
		goto v
	}
	Q = 32752
	if base.B2i32(P&Q != Q)&base.B2i32(0 <= n) != 0 {
		A = base.I64_reinterpret_f64(base.F64_mul(g, float64(4.503599627370496e+15))) - 234187180623265792
		goto u
	}
	Z = base.F64_sub(g, g)
	q = base.F64_div(Z, Z)
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	f = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h = base.I64_reinterpret_f64(f)
	if h <= 4503599627370495 {
		goto w
	}
	if 9218868437227405311 < uint64(h) {
		am = f
		goto g
	}
	R = -1023
	an = int64(uint64(h) >> 32)
	if an != 1072693248 {
		goto x
	}
	if base.I32_wrap_i64(h) != 0 {
		C = h
		u = R
		v = 1072693248
		goto e
	}
	r = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(l1))) = r
	goto a
g:
	r = am
	goto f
e:
	S = v + 614242
	ag = base.F64_convert_i32_s(int32(uint32(S)>>20) + u)
	ah = base.F64_mul(ag, float64(0.30102999566361177))
	i = base.F64_add(base.F64_reinterpret_i64(C&4294967295|base.I64_extend_i32_u(S&1048575+1072079006)<<32), float64(-1))
	w = base.F64_mul(i, base.F64_mul(i, float64(0.5)))
	x = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(i, w)) & -4294967296)
	ai = float64(0.4342944818781689)
	aj = base.F64_mul(x, ai)
	ak = base.F64_add(ah, aj)
	y = base.F64_div(i, base.F64_add(i, float64(2)))
	z = base.F64_mul(y, y)
	j = base.F64_mul(z, z)
	al = base.F64_add(base.F64_mul(y, base.F64_add(w, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(z, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(i, x), w))
	am = base.F64_add(ak, base.F64_add(base.F64_add(aj, base.F64_sub(ah, ak)), base.F64_add(base.F64_mul(al, ai), base.F64_add(base.F64_mul(ag, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(al, x), float64(2.5082946711645275e-11))))))
	goto g
y:
	ao = base.I64_reinterpret_f64(base.F64_mul(f, float64(1.8014398509481984e+16)))
	C = ao
	u = -1077
	v = base.I32_wrap_i64(int64(uint64(ao) >> 32))
	goto e
w:
	if base.F64_eq(f, float64(0)) != 0 {
		goto z
	}
	if 0 <= h {
		goto y
	}
	r = base.F64_div(base.F64_sub(f, f), float64(0))
	goto f
z:
	r = base.F64_div(float64(-1), base.F64_mul(f, f))
	goto f
x:
	C = h
	u = R
	v = base.I32_wrap_i64(an)
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 9221120237041090560
	goto a
r:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1023(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, V, n, i, W, o, aM, aN, j, k, X, p, aO, aP int64
	var c, d, Y, Z, z, aQ, aR, q, A, e, aa, aS, ab, aT, aU, aV int32
	var ac, ad, aW, B, r, ae, s, aX, af, aY, aZ, C, a0, a1, ag, ah int32
	var D, E, a2, ai, a3, a4, aj, F, a5, ak, al, a6, am, a7, an, ao int32
	var a8, a9, ba, f, t, G, bb, H, ap, aq, ar, as, at, bc, I, J int32
	var K, g, au, u, bd, av, be, bf, aw, L, bg, bh, bi, bj, v, N int32
	var bk, ax, bl, ay, bm, bn, bo, h, w, O, bp, P, az, aA, aB, aC int32
	var Q, bq, aD, aE, x, R, br, S, bs, bt, aF, T, bu, aG, aH, bv int32
	var aI, bw, aJ, bx, by, bz, y, U, bA, aK, bB, aL int32
	l = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z&4 != 0 {
		goto m
	}
	if z&16 != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = aQ + 20
	A = aR
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	if e != 0 {
		goto o
	}
p:
	q = q + 24
	A = A - 1
	goto n
a:
	m.StepsLeft = b
	return
e:
	V = base.I64_extend_i32_u(d)
	if ac&255 == 0 {
		goto q
	}
	ao = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[37]))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = *(*int32)(unsafe.Add(a, _consts[38]))
	f = a9
	t = ba
	G = a8 * 12
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if at == bc {
		goto f
	}
	I = 8
	J = at
	K = ao
	g = f
	j = l
	k = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(J)) <= uint64(j) {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = au + I
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bd != 0 {
		goto u
	}
	aD = J
	aE = g
	X = k
v:
	I = I + 16
	J = aD
	K = K + 1
	g = aE
	j = j + 1
	k = X
	goto t
m:
	ac = int32(uint32(z) >> 16)
	goto e
d:
	m.StepsLeft = b - 1
	Fn4440(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	ac = aV
	goto e
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&64 != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = aS - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto c
	}
	if aa&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto p
w:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	goto a
q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ad == aW {
		goto h
	}
	B = 8
	r = ad
	n = l
	i = l
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(r)) <= uint64(n) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = ae + B
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX != 0 {
		goto y
	}
	ah = r
	W = i
z:
	B = B + 16
	r = ah
	n = n + 1
	i = W
	goto x
h:
	D = d - 1
	E = d<<4 - 8
	o = V - 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	ai = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, Y, 0, D)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[39]))
	if a4 != 0 {
		goto a
	}
	if base.I64_extend_i32_s(ai) != o {
		goto B
	}
C:
	D = D - 1
	E = E - 16
	o = o - 1
	goto A
y:
	if n != i {
		goto D
	}
	ag = r
E:
	ah = ag
	W = i + 1
	goto z
D:
	af = 4
	aY = *(*int32)(unsafe.Add(a, uint32(s-af)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s-8)))
	C = ae + base.I32_wrap_i64(i)<<(uint(af)%32)
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = a1
	goto E
B:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = aj + E
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = ai << 4
	al = aj + ak
	aM = *(*int64)(unsafe.Add(a, uint32(al)))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	am = F - 8
	aN = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(am))) = aM
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = a7 + ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(an))) = aN
	goto C
s:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if c == bb {
		goto F
	}
	ar = f
G:
	as = 12
	f = ar
	t = t + as
	G = G - as
	goto r
F:
	H = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if uint32(H) < uint32(f) {
		goto H
	}
	ap = f
I:
	if uint32(H) < uint32(ao) {
		goto J
	}
	aq = ap
K:
	ar = aq
	goto G
H:
	ap = H
	goto I
J:
	aq = f
	goto K
f:
	x = d - 1
	R = d<<4 - 8
	p = V - 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	S = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, Y, 0, x)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, _consts[39]))
	if bt != 0 {
		goto a
	}
	if p == base.I64_extend_i32_s(S) {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = aF + R
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	aG = S << 4
	aH = aF + aG
	aO = *(*int64)(unsafe.Add(a, uint32(aH)))
	bv = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = bv
	aI = T - 8
	aP = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = aO
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = bw + aG
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(aJ))) = aP
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if bx == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, _consts[37]))
	bz = *(*int32)(unsafe.Add(a, _consts[38]))
	y = bz
	U = by * 12
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U != 0 {
		goto N
	}
i:
	x = x - 1
	R = R - 16
	p = p - 1
	goto L
u:
	if j == k {
		Q = g
		goto j
	}
	av = 4
	be = *(*int32)(unsafe.Add(a, uint32(u-av)))
	bf = *(*int32)(unsafe.Add(a, uint32(u-8)))
	aw = base.I32_wrap_i64(k)
	L = au + aw<<(uint(av)%32)
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if j != base.I64_extend_i32_s(g) {
		Q = g
		goto j
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if bh != 0 {
		goto O
	}
P:
	bm = *(*int32)(unsafe.Add(a, _consts[37]))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = *(*int32)(unsafe.Add(a, _consts[38]))
	h = bn
	w = bo
	O = bm * 12
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto R
	}
	Q = h
j:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = bq
	aE = Q
	X = k + 1
	goto v
O:
	bi = *(*int32)(unsafe.Add(a, _consts[37]))
	bj = *(*int32)(unsafe.Add(a, _consts[38]))
	v = bj
	N = bi * 12
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if bk != c {
		goto k
	}
	ax = v + 4
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bl != K {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
k:
	ay = 12
	v = v + ay
	N = N - ay
	goto S
R:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if c == bp {
		goto T
	}
	aB = h
U:
	aC = 12
	h = aB
	w = w + aC
	O = O - aC
	goto Q
T:
	P = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(P) < uint32(h) {
		goto V
	}
	az = h
W:
	if uint32(P) < uint32(g+1) {
		goto X
	}
	aA = az
Y:
	aB = aA
	goto U
V:
	az = P
	goto W
X:
	aA = h
	goto Y
N:
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if bA != c {
		goto l
	}
	aK = y + 4
	bB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bB != S {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = x
l:
	aL = 12
	y = y + aL
	U = U - aL
	goto M
}
func Fn1045(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, W, c, B, X, C, Y, o, d, Z, D, aa, E, ab, ac, ad int32
	var p, q, ae, af, F, ag, ah, G, H, s, t, u, v, ai, I, aj int32
	var J, ak, al, am, e, an, K, ao, ap, w, k, i, f, L, aq, j int32
	var ar, N, as, at, au, O, av, r, aw, x, y, ax, P, ay, az, aA int32
	var aB, aC, aD, l, z, Q, aE, g, aF, R, aG, aH, aI, S, aJ, n int32
	var aK, aL, A, aM, T, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var U, aV, V int64
	_, _ = aN, aR
	h = 0
	W = m.G0
	c = W - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto l
	}
	C = 9
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y != 7 {
		goto m
	}
	o = l0 - -64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch Z - 1 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	case 5:
		goto p
	}
	E = 2
	m.StepsLeft = b - 1
	ab = Fn2831(m, o, c+60, c+56, E)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto e
	}
	G = o
	H = E
q:
	s = G
	t = H
	u = C
	v = 29
f:
	m.StepsLeft = b - 1
	Fn2807(m, u, t, 0, v, s)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	m.G0 = c + 80
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aU + (f - aT)
	goto g
c:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	az = Fn4431(m, ay)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = aC
	z = aD
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if Q == 0 {
		goto b
	}
	if Q == 10 {
		goto t
	}
	g = l
u:
	if p != 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	S = Fn1046(m, g, aH, aI, c+32, c - -64)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	n = S
h:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	A = Fn1046(m, g, aK, aL, c+16, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aR = Fn4465(m, T, n)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	l = l + (aB<<1&8 ^ 24)
	z = z - 1
	goto s
x:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax
	goto c
i:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	J = Fn4431(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	m.StepsLeft = b - 1
	Fn4434(m, J)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = ap
	k = ao
	i = an + K<<4
	f = K
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto r
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if L == 0 {
		x = i
		y = f
		goto j
	}
	if L == 10 {
		goto z
	}
	j = k
A:
	if p != 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+60))
	au = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	O = Fn1046(m, j, at, au, c+32, c - -64)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if O == 0 {
		x = i
		y = f
		goto j
	}
	r = O
k:
	aV = *(*int64)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(i))) = aV
	x = i + 16
	y = f + 1
j:
	w = w - 1
	k = k + (am<<1&8 ^ 24)
	i = x
	f = y
	goto y
C:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	goto i
l:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		s = h
		t = h
		u = 1
		v = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
m:
	s = l0 + 48
	t = 1
	u = C
	v = 6
	goto f
d:
	if B == 2 {
		goto i
	}
	q = l0 + 80
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ae - 1 {
	case 0:
		goto C
	default:
	case 3:
		goto D
	case 5:
		goto x
	}
	F = 3
	m.StepsLeft = b - 1
	ag = Fn2831(m, q, c+52, c+48, F)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto c
	}
	G = q
	H = F
	goto q
e:
	p = 0
	goto d
p:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ad
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	p = 1
	goto d
o:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aa
	p = D
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = af
	goto c
z:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	j = aq + 8
	goto A
B:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ar == 0 {
		r = j
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
	r = j
	goto k
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	g = aE + 8
	goto u
v:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aF == 0 {
		n = g
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
	n = g
	goto h
w:
	m.StepsLeft = b - 1
	aN = Fn2865(m, T, A, n)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, n)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, A)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, f, F, ad, ae, af, ag, s, G, t, H, d, g, I, ah int32
	var ai, aj, u, J, v, w, ak, al, am, i, an, K, L, N, ao, ap int32
	var aq, ar, x, y, as, at, au, av, z, aw, ax, o, p, ay, O, P int32
	var e, h, az, A, Q, aA, R, aB, aC, aD, aE, S, B, q, aF, j int32
	var aG, T, U, V, aH, aI, aJ, aK, C, D, aL, aM, aN, aO, E, aP int32
	var aQ, aR, W, k, aS, X, Y, Z, aT, aU, aV, aa, l, n, aW, aX int32
	var r, aY, ab int32
	ac = m.G0
	c = ac - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	if l3 != 0 {
		goto h
	}
	f = 64
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l3 != 0 {
		goto j
	}
	F = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	if l6 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	af = Fn4609(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = af
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if G == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	H = 1
	d = s
	g = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	O = d
	P = g
q:
	e = O
	h = P
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if az != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(W) < uint32(h) {
		goto s
	}
	if l6 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l5)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aU + (l4 - aV)
	ab = 0
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
h:
	f = l4
	goto i
j:
	F = l4
	goto k
l:
	m.StepsLeft = b - 1
	ad = Fn4614(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		s = ad
		goto m
	}
a:
	m.StepsLeft = b
	return 0
e:
	if l6 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4610(m, r)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
w:
	ab = -1
	goto u
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, l, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	r = n
	goto e
g:
	l = 8443416
	n = aa
	goto b
x:
	l = 8462409
	n = d
	goto b
y:
	l = 8439075
	n = e
	goto b
z:
	l = 8493538
	n = d
	goto b
n:
	O = s
	P = f
	goto q
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, I, c+20, c+8, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	switch ai - 1 {
	case 0:
		l = 8439075
		n = d
		goto b
	case 1:
		goto A
	case 2:
		goto z
	case 3:
		goto x
	default:
		o = d
		p = g
	case 5:
		goto B
	}
c:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = ay
	d = o
	g = p
	goto o
A:
	if g < 0 {
		goto C
	}
	y = g << 1
	if l6 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	au = Fn4611(m, d, y)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	z = au
E:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + g
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + (ax - d)
	o = z
	p = y
	goto c
B:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if u == 0 {
		o = d
		p = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		o = d
		p = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if 127 < uint32(v) {
		aa = d
		goto g
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u + w
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = v + w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*uint8)(unsafe.Add(a, uint32(v+t))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J - w
	al = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	o = d
	p = g
	goto c
C:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	i = Fn532(m, l1, d, g-am, 1, l6)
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
	if i != K {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l6 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	aq = Fn4609(m, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = aq
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	o = x
	p = f
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if L != 0 {
		goto J
	}
	N = l2
K:
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	goto G
J:
	N = L
	goto K
H:
	m.StepsLeft = b - 1
	ao = Fn4614(m, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = ao
	goto I
D:
	m.StepsLeft = b - 1
	as = Fn4617(m, d, y)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = as
	goto E
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	aD = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, A, c+28, c+12, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = aD
M:
	switch S - 1 {
	case 0:
		goto y
	case 1:
		goto N
	case 2:
		l = 8493538
		n = e
		goto b
	default:
	case 5:
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aR != 0 {
		goto d
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
L:
	R = 0
	m.StepsLeft = b - 1
	aB = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, A, R, R, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = aB
	goto M
N:
	if h < 0 {
		goto Q
	}
	D = h << 1
	if l6 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	aN = Fn4611(m, e, D)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	E = aN
S:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP + h
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E + (aQ - e)
	e = E
	h = D
	goto d
O:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B == 0 {
		goto T
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 128 < uint32(q) {
		aa = e
		goto g
	}
	if q != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q + B
	goto P
T:
	l = 8421718
	n = e
	goto b
U:
	base.MemoryCopy(m, l0+12, B, q)
	goto V
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	j = Fn532(m, l1, e, h-aF, 1, l6)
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
	if j != T {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l6 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	aJ = Fn4609(m, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	C = aJ
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	e = C
	h = f
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if U != 0 {
		goto aa
	}
	V = l2
ab:
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l2
	goto X
aa:
	V = U
	goto ab
Y:
	m.StepsLeft = b - 1
	aH = Fn4614(m, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	C = aH
	goto Z
R:
	m.StepsLeft = b - 1
	aL = Fn4617(m, e, D)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	E = aL
	goto S
s:
	m.StepsLeft = b - 1
	k = Fn532(m, l1, e, h-W, 1, l6)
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
	if k != X {
		goto ac
	}
ad:
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Y != 0 {
		goto ae
	}
	Z = l2
af:
	*(*int32)(unsafe.Add(a, uint32(Z))) = k
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l2
	goto ad
ae:
	Z = Y
	goto af
t:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
v:
	m.StepsLeft = b - 1
	Fn6156(m, r)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn1329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	k := m.StepsLeft
	a := m.M
	var O, aB, P, aC, aD, aE, aF, aG, aH, aI, aJ, i, e, c, b, d int32
	var f, g, h, Q, R, S, T, U, V, W, j, X, Y, v, Z, w int32
	var aa, aK, aL, aM, x, l, ab, ac, ad, ae, af, ag, y, z, n, ah int32
	var A, aN, aO, aP, ai, B, aQ, C, aj, ak, aR, aS, aT, D, aU, aV int32
	var E, al, am, an, ao, ap, aq, ar, as, F, at, G, au, av, aw, o int32
	var ax, H, I, J, K, L, N, ay, az, aA, p, q, r, s, t, u int32
	if l2 != 0 {
		goto p
	}
	O = 0
q:
	if O == 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l4)))
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = aI
	e = aD
	c = aG
	b = aH
	d = aJ
	f = aE
	g = aF
	h = aC
a:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	switch e {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		y = c
		z = b
		n = h
		goto f
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	default:
		goto a
	}
p:
	O = l1
	goto q
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB != 0 {
		goto y
	}
	P = 0
z:
	m.StepsLeft = k
	return P
y:
	P = 4
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	m.StepsLeft = k
	return p
A:
	p = ay
	q = 0
	r = az
	s = b
	t = aA
	u = h
	goto b
g:
	goto A
d:
	e = H
	c = I
	b = J
	f = K
	g = L
	h = N
	goto a
c:
	ax = 0
	p = ax
	q = o
	r = ax
	s = b
	t = f
	u = h
	goto b
h:
	e = 5
	c = au
	b = av
	d = aw
	goto a
i:
	at = 1
	G = 0
	i = G
	e = G
	c = c - at
	b = b + at
	d = G
	goto a
j:
	F = 1
	au = c - F
	av = b + F
	aw = d + F
	goto h
k:
	p = 3
	q = as
	r = c
	s = b
	t = f
	u = h
	goto b
l:
	p = 2
	q = ao
	r = ap
	s = aq
	t = 0
	u = ar
	goto b
m:
	an = 1
	e = al
	c = c - an
	b = b + an
	d = am
	goto a
n:
	al = ai
	am = d
	goto m
x:
	D = 0
	if uint32(d) <= uint32(i) {
		i = D
		e = D
		d = D
		goto a
	}
	if f == 0 {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+i))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aV)
	E = 1
	i = i + E
	e = 6
	f = f - E
	g = g + E
	goto a
w:
	if c == 0 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B|base.B2i32(d != 1) == 0 {
		goto D
	}
E:
	C = 0
	if B == C {
		goto F
	}
G:
	ak = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aR) <= uint32(d) {
		i = ak
		e = C
		d = ak
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d+B))))
	if aS != aT {
		e = 6
		goto a
	}
	goto j
v:
	if c == 0 {
		goto H
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aN) <= uint32(d) {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+d))))
	if A != aP {
		goto o
	}
	al = 5
	am = d + 1
	goto m
f:
	if f == 0 {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(n)
	ah = 1
	H = 0
	I = y
	J = z
	K = f - ah
	L = g + ah
	N = n
	goto d
e:
	l = x & 255
	if base.B2i32(uint32(l-48) < 10)|base.B2i32(uint32(l|32-97) < 6) == 0 {
		as = e
		goto k
	}
	if 64 < uint32(l) {
		goto J
	}
	ab = -48
K:
	ac = ab + l | h<<4
	ad = 1
	ae = c - ad
	af = b + ad
	ag = 2
	if e != ag {
		e = ag
		c = ae
		b = af
		h = ac
		goto a
	}
	y = ae
	z = af
	n = ac
	goto f
u:
	if c == 0 {
		goto L
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = aM
	goto e
t:
	if c == 0 {
		goto M
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(j != 32)&base.B2i32(j != 9) == 0 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 0
	Z = base.B2i32(Y|d == v)
	if base.B2i32(Z == v)|base.B2i32(j != 13) == v {
		goto O
	}
	aa = 0
	if base.B2i32(Z == aa)|base.B2i32(j != 10) == aa {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aK) <= uint32(d) {
		x = j
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+Y))))
	if j != aL {
		x = j
		goto e
	}
	goto j
s:
	if c == 0 {
		goto P
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 61 {
		goto Q
	}
	T = 1
	U = f
	V = g
R:
	W = 1
	H = T
	I = c - W
	J = b + W
	K = U
	L = V
	N = h
	goto d
P:
	Q = 0
	ay = Q
	az = Q
	aA = f
	goto g
Q:
	if f != 0 {
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(R)
		S = 1
		T = 0
		U = f - S
		V = g + S
		goto R
	}
	ay = 2
	az = c
	aA = 0
	goto g
M:
	o = 1
	goto c
N:
	X = 1
	H = 4
	I = c - X
	J = b + X
	K = f
	L = g
	N = h
	goto d
O:
	w = 1
	au = c - w
	av = b + w
	aw = w
	goto h
L:
	o = 2
	goto c
J:
	ab = -55
	goto K
I:
	ao = 3
	ap = y
	aq = z
	ar = n
	goto l
H:
	o = 4
	goto c
o:
	ai = 4
	if A == 32 {
		goto n
	}
	if A != 9 {
		as = ai
		goto k
	}
	goto n
C:
	o = 5
	goto c
D:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aQ == 10 {
		goto i
	}
	goto E
F:
	aj = 0
	if d != 0 {
		i = aj
		e = C
		d = aj
		goto a
	}
	goto G
B:
	ao = 6
	ap = c
	aq = b
	ar = h
	goto l
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, q, A, B, R, S, C, D, E, r, T, F, G, U, aA int32
	var V, aB, aC, aD, d, aE, W, aF, H, aG, aH, aI, s, aJ, t, aK int32
	var X, u, aL, I, f, Y, Z, aa, ab, J, ac, ad, ae, K, af, ag int32
	var aM, j, g, k, aN, ah, ai, aO, v, aP, w, aQ, aj, x, aR, L int32
	var h, ak, al, am, an, N, ao, ap, aq, O, ar, as, aS, l, i, n int32
	var aT, at, aU, o, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, au int32
	var a5, av, a6, a7, a8, a9, ba, bb, bc, bd, be, p, bf, bg, aw, bh int32
	var y, bi, bj, P, bk, ax, bl, bm, bn, bo, ay, bp, z, bq, br, bs int32
	var bt, bu, bv, bw, bx, Q int32
	var by, bz int64
	az = m.G0
	c = az - 112
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, _consts[40]))
	if A == 0 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(B == 0)|base.B2i32(B != R) != 0 {
		F = B
		G = R
		goto g
	}
	S = 1
	C = l1 + S
	D = A + S
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if r == 0 {
		F = r
		G = E
		goto g
	}
	T = 1
	if r == E {
		C = C + T
		D = D + T
		goto n
	}
	F = r
	G = E
g:
	if F-G != 0 {
		goto f
	}
	U = 0
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8501937, U)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = U
h:
	m.G0 = c + 112
	m.StepsLeft = b
	return Q
f:
	*(*int32)(unsafe.Add(a, _consts[40])) = l1
	V = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aB|base.B2i32(l3&128 == 0) != 0 {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if aC&1 != 0 {
		goto i
	}
	aD = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(aD)
i:
	m.StepsLeft = b - 1
	d = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	W = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
	H = d + 8
	m.StepsLeft = b - 1
	Fn1459(m, q, l5, H)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aH != 0 {
		goto o
	}
p:
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
q:
	m.StepsLeft = b - 1
	Fn4337(m, H)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	m.StepsLeft = b - 1
	Fn4129(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx == 0 {
		Q = 0
		goto h
	}
a:
	m.StepsLeft = b
	return 0
o:
	if l1&3 == 0 {
		f = l1
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aI == 0 {
		goto r
	}
	s = l1 + 1
	if s&3 == 0 {
		f = s
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aJ == 0 {
		j = s
		goto c
	}
	t = l1 + 2
	if t&3 == 0 {
		f = t
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aK == 0 {
		j = t
		goto c
	}
	X = 3
	u = l1 + X
	if u&X == 0 {
		f = u
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aL == 0 {
		j = u
		goto c
	}
	I = l1 + 4
	if I&3 != 0 {
		j = I
		goto c
	}
	f = I
b:
	Y = f - 5
	Z = f - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	J = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = J
		goto s
	}
	ae = ab
	K = J
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aM != 0 {
		ae = ag
		K = K + af
		goto t
	}
	j = ag
c:
	g = j - l1
u:
	m.StepsLeft = b - 1
	k = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ah = k + 16
	if g != 0 {
		goto v
	}
w:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(g+ah))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	if l2&3 == ai {
		h = l2
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aO == 0 {
		goto x
	}
	v = l2 + 1
	if v&3 == 0 {
		h = v
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aP == 0 {
		l = v
		goto e
	}
	w = l2 + 2
	if w&3 == 0 {
		h = w
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aQ == 0 {
		l = w
		goto e
	}
	aj = 3
	x = l2 + aj
	if x&aj == 0 {
		h = x
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aR == 0 {
		l = x
		goto e
	}
	L = l2 + 4
	if L&3 != 0 {
		l = L
		goto e
	}
	h = L
d:
	ak = h - 5
	al = h - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 4
	an = ak + am
	N = al + am
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = N
		goto y
	}
	aq = an
	O = N
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	as = aq + ar
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aS != 0 {
		aq = as
		O = O + ar
		goto z
	}
	l = as
e:
	i = l - l2
A:
	m.StepsLeft = b - 1
	n = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	at = n + 16
	if i != 0 {
		goto B
	}
C:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(i+at))) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	m.StepsLeft = b - 1
	o = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	aW = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aW
	by = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = o
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(aY)
	bz = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bz
	aZ = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	a1 = Fn4113(m, a0, e, c+96, 4, c+32)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a3&64 != 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	au = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
j:
	av = c + 80
	m.StepsLeft = b - 1
	Fn4337(m, c+48)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+32)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a1 == -1 {
		goto D
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if bc == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bd = Fn4375(m, c+96)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ay = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo + ay
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8507187, c+ay)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	z = 0
l:
	m.StepsLeft = b - 1
	Fn4337(m, c+96)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, av)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	if z != 0 {
		Q = z
		goto h
	}
	goto q
r:
	g = 0
	goto u
v:
	base.MemoryCopy(m, ah, l1, g)
	goto w
x:
	i = 0
	goto A
B:
	base.MemoryCopy(m, at, l2, i)
	goto C
k:
	m.StepsLeft = b - 1
	Fn4337(m, av)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto p
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 16
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8502003, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto k
E:
	m.StepsLeft = b - 1
	p = Fn2377(m, 9205580, d, 0, l2)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if base.B2i32(l4 == 0)|base.B2i32(bg != 10) != 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if bh != 6 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bi&64 == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
m:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = bk
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = P
	if ax&65280 == 0 {
		z = p
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bl + 1
	z = p
	goto l
F:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bj + 1
	goto G
}
func Fn1555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, c, t, g, E, F, G, H, I, h, o, i, J, K, L int32
	var N, O, j, p, u, P, Q, d, R, S, T, v, U, V, W, X int32
	var Y, w, q, Z, aa, ab, ac, ad, ae, af, ag, x, ah, ai, aj, k int32
	var ak, r, al, am, an, ao, ap, y, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, z, aA, aB, aC, aD, A, aE, aF, aG, aH, aI, aJ, aK, s int32
	var aL, B, aM, aN, e, C, aO, aP, aQ, aR, f, aS, l int32
	n = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	t = 2
	if base.B2i32(l2 == n)|(base.B2i32(l0 == n)|base.B2i32(l1 == n)) != 0 {
		l = t
		goto h
	}
	g = 0
	E = *(*int32)(unsafe.Add(a, _consts[47]))
	if E == g {
		h = g
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[48]))
	if F == 0 {
		h = g
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[49]))
	if G == 0 {
		h = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[50]))
	if H == 0 {
		h = g
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[51]))
	h = base.B2i32(I != 0)
d:
	if h != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	o = 0
	if base.B2i32(l2 == o)|(base.B2i32(c == o)|base.B2i32(l1 == o)) != 0 {
		f = t
		goto e
	}
	i = 0
	J = *(*int32)(unsafe.Add(a, _consts[47]))
	if J == i {
		j = i
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[48]))
	if K == 0 {
		j = i
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[49]))
	if L == 0 {
		j = i
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[50]))
	if N == 0 {
		j = i
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[51]))
	j = base.B2i32(O != 0)
f:
	if j != 1 {
		f = 10
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 0 {
		goto m
	}
n:
	if uint32(l2) <= uint32(l1) {
		f = p
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch P - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 31, 62, 93:
		goto o
	default:
	case 4:
		goto p
	case 14:
		goto q
	case 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
		goto r
	}
	m.StepsLeft = b - 1
	aH = Fn1550(m, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = aH
b:
	if e == 0 {
		goto c
	}
	if e == l2 {
		f = p
		goto e
	}
	if uint32(e) < uint32(l2) {
		goto s
	}
	C = l2
t:
	m.StepsLeft = b - 1
	Fn1554(m, c, C)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
i:
	aR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = aR
e:
	if f == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1556(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	l = f
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return l
l:
	l = 10
	goto h
m:
	base.MemoryFill(m, u, int32(0), int32(84))
	goto n
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aQ) <= uint32(l2) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	goto i
g:
	m.StepsLeft = b - 1
	Fn1552(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	aM = Fn1550(m, c, B, l2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = aM
	goto b
k:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = d
	if s == 0 {
		goto c
	}
	B = s
	goto j
v:
	m.StepsLeft = b - 1
	aJ = Fn1553(m, c, d+2, l2)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = aJ
	goto k
q:
	m.StepsLeft = b - 1
	A = Fn1553(m, c, l1+1, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aF = Fn1550(m, c, A, l2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = aF
	goto b
p:
	m.StepsLeft = b - 1
	z = Fn1545(m, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = l1
	m.StepsLeft = b - 1
	aC = Fn1546(m, c, z, l2)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
	goto b
o:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = l1
	m.StepsLeft = b - 1
	ay = Fn1546(m, c, l1+1, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = ay
	goto b
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l1
	d = l1 + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch T - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 11, 26, 28, 31, 62, 93:
		goto y
	default:
	case 4:
		goto z
	case 10, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
		goto A
	case 14:
		goto B
	case 25:
		goto C
	}
	m.StepsLeft = b - 1
	at = Fn1544(m, c, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	av = Fn1550(m, c, d, l2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = av
	goto b
C:
	k = d + 1
	if uint32(k) < uint32(l2) {
		goto D
	}
	y = l2
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = d
	B = y
	goto j
B:
	w = d + 1
	m.StepsLeft = b - 1
	q = Fn1547(m, c, w, l2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	ac = Fn1548(m, c, ab, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	m.StepsLeft = b - 1
	af = Fn1548(m, c, w, q)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	x = Fn1549(m, c, q, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ai = Fn1550(m, c, x, l2)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
	goto b
y:
	m.StepsLeft = b - 1
	X = Fn1546(m, c, d+1, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	goto b
z:
	m.StepsLeft = b - 1
	v = Fn1545(m, c, d, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	V = Fn1546(m, c, v, l2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = V
	goto b
x:
	m.StepsLeft = b - 1
	R = Fn1544(m, c, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		e = l2
		goto b
	}
	goto g
a:
	m.StepsLeft = b
	return 0
A:
	d = d + 1
	goto w
F:
	m.StepsLeft = b - 1
	ar = Fn1549(m, c, r, l2)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = ar
	goto k
D:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ak - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto G
	default:
	case 14:
		goto v
	}
	y = k
	goto E
G:
	m.StepsLeft = b - 1
	r = Fn1551(m, c, k, l2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if r != 0 {
		goto H
	}
I:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = d
	goto c
H:
	m.StepsLeft = b - 1
	am = Fn1548(m, c, k, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1552(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto I
s:
	C = e
	goto t
u:
	l = 0
	goto h
}
func Fn1580(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ah, c, ai, j, aj, ak, al, am, an, k, ao, d, K, w, L int32
	var ap, N, l, O, aq, ar, as, at, P, n, x, Q, au, R, o, S int32
	var av, aw, ax, r, ay, y, az, T, aA, aB, z, A, e, B, aC, C int32
	var f, g, aD, h, aE, D, E, U, aF, i, aG, s, F, aH, V, aI int32
	var aJ, W, aK, X, aL, aM, Y, Z, aN, p, G, aa, ab, aO, q, aP int32
	var aQ, aR, aS, aT, aU, ac, aV, H, aW, aX, aY, aZ, a0, t, I, a1 int32
	var ad, a2, a3, ae, a4, u, J, a5, af, a6, a7, ag, a8, a9, ba, bb int32
	var bc, bd, be, bf int32
	var bg int64
	v = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if ah == v {
		goto v
	}
w:
	m.StepsLeft = b
	return l0 + 84
v:
	c = l0 + 84
	m.StepsLeft = b - 1
	Fn1585(m, c, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = 0
	aj = *(*int32)(unsafe.Add(a, _consts[47]))
	if aj == j {
		k = j
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[48]))
	if ak == 0 {
		k = j
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[49]))
	if al == 0 {
		k = j
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[50]))
	if am == 0 {
		k = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[51]))
	k = base.B2i32(an != 0)
e:
	if k == 1 {
		goto x
	}
y:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(bf)
	goto w
a:
	m.StepsLeft = b
	return 0
x:
	ao = m.G0
	d = ao - 16
	m.G0 = d
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	if c == K {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 0 {
		n = v
		goto f
	}
	L = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ap != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	ar = Fn1528(m, c, L)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto A
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	n = P
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if x != 0 {
		goto B
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ay != 0 {
		goto c
	}
	y = l0 + 104
	az = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if az != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aA = Fn1530(m, l0+100, y)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n | 4
D:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(A) <= uint32(z) {
		goto c
	}
	e = z
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(A) <= uint32(e) {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((B-65)&255) <= 25 {
		goto F
	}
	if B != 37 {
		C = e
		goto h
	}
	if uint32(A) <= uint32(e+3) {
		goto c
	}
	C = e + 2
h:
	e = C + 1
	goto E
b:
	m.G0 = d + 16
	goto y
z:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) <= uint32(w) {
		goto i
	}
	l = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(N) <= uint32(l) {
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((O-65)&255) <= 25 {
		goto H
	}
I:
	l = l + 1
	goto G
J:
	n = v
	goto f
i:
	goto J
H:
	aq = O | 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aq)
	goto I
A:
	m.StepsLeft = b - 1
	Fn1526(m, c, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn1526(m, c, n)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aD != 0 {
		goto K
	}
	if f == g {
		goto d
	}
	i = f
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(i) {
		goto j
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aG != 48 {
		goto j
	}
	i = i + 1
	goto L
B:
	Q = l0 + 120
	au = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if au != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aw = Fn1528(m, l0+116, Q)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n | 4
N:
	bg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bg
	goto c
M:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(R) <= uint32(x) {
		goto k
	}
	o = x
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(o) {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((S-65)&255) <= 25 {
		goto P
	}
Q:
	o = o + 1
	goto O
k:
	goto N
P:
	av = S | 32
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(av)
	goto Q
C:
	if r == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if T == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1535(m, r, T, r, y)
	a = m.M
	b = m.StepsLeft
l:
	goto D
F:
	aC = B | 32
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aC)
	C = e
	goto h
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto m
	}
	F = l0 + 96
	aH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aH != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	aI = Fn1530(m, l0+92, F)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aI == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W | 2
m:
	X = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL == X {
		goto T
	}
	Y = X
U:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aN != 0 {
		goto V
	}
	q = Z
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	aP = Fn1530(m, q, q+4)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn1526(m, c, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
K:
	if f == g {
		goto d
	}
	h = f
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(h) {
		goto n
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aE != 48 {
		goto n
	}
	h = h + 1
	goto Z
aa:
	if uint32(D) <= uint32(f) {
		goto d
	}
	E = g - D
	if E != 0 {
		goto ab
	}
ac:
	U = f + E
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	goto d
ad:
	D = h - base.B2i32(h == g)
	goto aa
n:
	goto ad
ab:
	base.MemoryCopy(m, f, D, E)
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i - base.B2i32(i == g)
	goto d
j:
	goto ae
R:
	if s == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if V == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1535(m, s, V, s, F)
	a = m.M
	b = m.StepsLeft
o:
	goto m
S:
	m.StepsLeft = b - 1
	Fn1526(m, c, W)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
T:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	Y = base.B2i32(aM == 0)
	goto U
p:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	aX = Fn1515(m, c, Y, int32(uint32(H&8)>>3)|base.B2i32(aW == 1))
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1525(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto q
	}
	I = l0 + 144
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a1 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	a2 = Fn1530(m, l0+140, I)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a2 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae | 16
q:
	u = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if u == 0 {
		goto r
	}
	J = l0 + 152
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a5 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	a6 = Fn1530(m, c - -64, J)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a6 == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag | 32
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a9 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ba = Fn1532(m, c, d+12)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 1
	goto b
al:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = aV
	goto p
V:
	p = Z
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto al
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = p + 4
	if G == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1535(m, G, ab, G, aa)
	a = m.M
	b = m.StepsLeft
s:
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	p = aO
	goto am
X:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = aU | 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	H = ac
	goto p
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	q = aR
	goto W
af:
	m.StepsLeft = b - 1
	Fn1526(m, c, H)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
ag:
	if t == 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if ad == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1535(m, t, ad, t, I)
	a = m.M
	b = m.StepsLeft
t:
	goto q
ah:
	m.StepsLeft = b - 1
	Fn1526(m, c, ae)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
ai:
	if u == 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if af == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1535(m, u, af, u, J)
	a = m.M
	b = m.StepsLeft
u:
	goto r
aj:
	m.StepsLeft = b - 1
	Fn1526(m, c, ag)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn1526(m, c, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, o, p, Z, e, q, aa, r, s, t, u, ab, ac, ad, ae, v int32
	var af, ag, ah, w, x, f, d, y, c, ai, aj, g, h, z, ak, A int32
	var al, B, C, D, am, an, ao, E, F, G, i, H, I, ap, J, K int32
	var L, N, aq, ar, as, j, at, O, au, P, Q, R, S, av, aw, ax int32
	var k, ay, T, az, U, V, W, X, aA, aB, aC, Y, aD, l int32
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o != 0 {
		goto g
	}
h:
	w = n
	x = 0
i:
	f = x
	d = w
	y = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = base.I32_extend8_s(G)
	H = G - 65
	if 190 <= uint32(H) {
		goto j
	}
	j = y&255*190 + H - 24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	if 23750 <= uint32(j) {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	if k == 2097151 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aD+Y<<2))) = k
d:
	f = 0
	goto f
e:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 15
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(ae) {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ag) <= uint32(af) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = ah
	x = 1
	goto i
g:
	p = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if Z != p {
		goto m
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(e)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == e {
		l = p
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aa) < uint32(r+s) {
		goto o
	}
	u = r << 2
	if u != 0 {
		goto p
	}
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
	goto h
o:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(t)
	goto a
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ab+s<<2, q, u)
	goto q
n:
	v = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v
	l = v
	goto e
r:
	m.StepsLeft = b
	return 1
b:
	goto r
s:
	f = 1
	d = E
	y = h
	goto f
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(c) {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aj) <= uint32(ai) {
		l = 15
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		goto u
	}
	if uint32((h+1)&255) <= 129 {
		goto v
	}
	E = c + 1
	if E != l2 {
		goto s
	}
	F = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	m.StepsLeft = b
	return F
t:
	m.StepsLeft = b
	return 0
u:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ak+z<<2))) = g
	goto c
v:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(al) < uint32(B+C) {
		goto w
	}
	D = B << 2
	if D != 0 {
		goto x
	}
y:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an + ao
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 15
x:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, am+C<<2, A, D)
	goto y
j:
	if 0 <= i {
		goto z
	}
A:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ap) < uint32(J+K) {
		goto B
	}
	N = J << 2
	if N != 0 {
		goto C
	}
D:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar + as
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto A
B:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(L)
	goto a
C:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aq+K<<2, I, N)
	goto D
k:
	if 0 <= i {
		goto E
	}
F:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(au) < uint32(P+Q) {
		goto G
	}
	S = P << 2
	if S != 0 {
		goto H
	}
I:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + ax
	goto d
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at - 1
	goto F
G:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(R)
	goto a
H:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, av+Q<<2, O, S)
	goto I
l:
	if 0 <= i {
		goto J
	}
K:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(az) < uint32(U+V) {
		goto L
	}
	X = U << 2
	if X != 0 {
		goto M
	}
N:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + aC
	goto d
J:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay - 1
	goto K
L:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(W)
	goto a
M:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aA+V<<2, T, X)
	goto N
}
func Fn2022(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, d, e, h, aB, t, aC, L, u, f, N, o, O, aD int32
	var P, Q, R, aE, aF, aG, aH, v, S, w, aI, x, aJ, T, aK, U int32
	var V, W, aL, y, X, z, aM, A, aN, Y, aO, Z, aa, ab, aP, aQ int32
	var i, j, aR, p, aS, q, aT, r, aU, B, g, ac, ad, ae, af, C int32
	var ag, ah, ai, D, aj, ak, aV, k, l, E, al, F, aW, G, aX, am int32
	var aY, an, ao, ap, aZ, H, aq, I, a0, J, a1, ar, a2, as, at, au int32
	var a3, a4, n, av, aw, a5, ax, K, a6, a7, a8, a9, ay, s, ba, bb int32
	az = m.G0
	c = az - 96
	m.G0 = c
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch aA - 6 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if av == 10 {
		goto l
	}
	ax = l2
	K = av
m:
	switch K {
	case 0:
		ay = 8464064
		goto g
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 8:
		goto p
	}
	m.StepsLeft = b - 1
	a9 = Fn2802(m, K)
	a = m.M
	b = m.StepsLeft
	s = a9
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + 16
	m.StepsLeft = b - 1
	Fn4553(m, 8458579, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn2023(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
j:
	d = l1 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == e {
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h+d))))
	t = base.I32_extend8_s(aB)
	if base.B2i32(t < 33)|base.B2i32(t == 58)|base.B2i32(t&255 == 127) == 0 {
		goto r
	}
	if uint32(e) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	m.StepsLeft = b - 1
	Fn4555(m, 8416958, c+80)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(L)+12))
	f = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(u) {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		goto u
	}
	x = e
v:
	m.StepsLeft = b - 1
	Fn4634(m, l0, x)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = x
	V = T
	W = aK
w:
	if e != 0 {
		goto x
	}
y:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = U
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = X + 2
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(aM) {
		Z = y
		aa = z
		ab = X
		goto A
	}
	A = z
B:
	m.StepsLeft = b - 1
	Fn4634(m, l0, A)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = Y
	aa = A
	ab = aO
A:
	aP = 8250
	*(*uint16)(unsafe.Add(a, uint32(Z+ab)+16)) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aa
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = i + 16
	if j&3 == 0 {
		g = j
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aR == 0 {
		goto C
	}
	p = i + 17
	if p&3 == 0 {
		g = p
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aS == 0 {
		k = p
		goto e
	}
	q = i + 18
	if q&3 == 0 {
		g = q
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aT == 0 {
		k = q
		goto e
	}
	r = i + 19
	if r&3 == 0 {
		g = r
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aU == 0 {
		k = r
		goto e
	}
	B = i + 20
	if B&3 != 0 {
		k = B
		goto e
	}
	g = B
d:
	ac = g - 5
	ad = g - 4
D:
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
		goto D
	}
	ai = af
	D = C
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aV != 0 {
		ai = ak
		D = D + aj
		goto E
	}
	k = ak
e:
	l = k - j
F:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto G
	}
	G = l
H:
	m.StepsLeft = b - 1
	Fn4634(m, l0, G)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = aY
	ao = G
	ap = am
I:
	if l != 0 {
		goto J
	}
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ao
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto L
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = aq + 2
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(a0) {
		as = H
		at = I
		au = aq
		goto M
	}
	J = I
N:
	m.StepsLeft = b - 1
	Fn4634(m, l0, J)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = ar
	at = J
	au = a2
M:
	a3 = 2573
	*(*uint16)(unsafe.Add(a, uint32(as+au)+16)) = uint16(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = at
	goto b
r:
	h = h + 1
	goto q
a:
	m.StepsLeft = b
	return
c:
	f = f + n
	goto s
t:
	N = 1
	o = f + (L + 16)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch O - 10 {
	case 0:
		goto O
	case 1, 2:
		n = N
		goto c
	case 3:
		goto P
	default:
	}
	if O != 0 {
		n = N
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	m.StepsLeft = b - 1
	Fn4555(m, 8443804, c - -64)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn4555(m, 8443942, c+16)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	Fn4555(m, 8443736, c+32)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
O:
	if 2 <= uint32(u-f) {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	m.StepsLeft = b - 1
	Fn4555(m, 8443874, c+48)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
P:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if aD != 10 {
		goto Q
	}
	if uint32(u-f) < 3 {
		goto i
	}
	P = 3
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if Q == 32 {
		n = P
		goto c
	}
	if Q != 9 {
		goto i
	}
	n = P
	goto c
R:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if base.B2i32(R == 9)|base.B2i32(R == 32) != 0 {
		n = 2
		goto c
	}
	goto S
u:
	S = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = S + e
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) < uint32(aI) {
		U = w
		V = v
		W = S
		goto w
	}
	x = w
	goto v
x:
	base.MemoryCopy(m, V+W+16, d, e)
	goto y
z:
	A = 2
	goto B
C:
	l = 0
	goto F
G:
	al = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = al + l
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(aW) {
		an = al
		ao = F
		ap = E
		goto I
	}
	G = F
	goto H
J:
	base.MemoryCopy(m, an+ap+16, j, l)
	goto K
L:
	J = 2
	goto N
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	ax = aw + 8
	K = a5
	goto m
g:
	s = ay
	goto f
o:
	ay = 8477836
	goto g
n:
	s = 8481809
	goto f
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	s = a8 + 16
	goto f
}
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, h, w, x, d, i, n, y, z, f, o, j, k, A, p int32
	var B, e, q, r, s, C, t, l, D, E, F, G, u, g, H, I int32
	v = m.G0
	c = v - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+20))
	x = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = x
	i = w
	n = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y&4 != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = z
	o = d + 24
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != 0 {
		goto h
	}
i:
	d = o
	i = i - 1
	n = f
	goto e
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	goto j
f:
	f = n
	o = d + 16
	goto g
h:
	if f != 0 {
		goto k
	}
	if j == 10 {
		goto l
	}
	e = d
	q = j
m:
	if q != 6 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2022(m, l0, l1, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	goto i
k:
	k = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f + k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + k
	m.StepsLeft = b - 1
	Fn4553(m, 8498011, c+k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
l:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	e = p + 8
	q = B
	goto m
n:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if r == 10 {
		goto o
	}
	t = e
	l = r
p:
	switch l {
	case 0:
		u = 8464064
		goto d
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	G = Fn2802(m, l)
	a = m.M
	b = m.StepsLeft
	g = G
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + 16
	m.StepsLeft = b - 1
	Fn4553(m, 8496799, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	t = s + 8
	l = C
	goto p
d:
	g = u
	goto b
r:
	u = 8477836
	goto d
q:
	g = 8481809
	goto b
s:
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g = F + 16
	goto b
}
func Fn2150(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, l, B, as, C, at, D, t, au, E, F, av, aw, G, H, I int32
	var J, ax, ay, u, K, L, N, d, az, k, v, f, c, g, O, q int32
	var aA, h, w, P, i, e, x, aB, Q, R, aC, S, T, aD, U, V int32
	var aE, W, X, aF, Y, Z, aG, aa, ab, aH, y, ac, aI, j, ad, aJ int32
	var ae, af, aK, ag, aL, ah, ai, aM, aN, aO, aj, ak, aP, al, am, z int32
	var r, an, aQ, s, aR, aS, n, aT, aU, o, aV, aW, p, aX, ao, aY int32
	var aZ, A, a0, ap int32
	var aq float64
	ar = m.G0
	l = ar - 16
	m.G0 = l
	B = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as != B {
		goto g
	}
	t = l0 + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au == 6 {
		goto h
	}
	F = 1
	m.StepsLeft = b - 1
	av = Fn2829(m, t, l+12, F)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto i
	}
	G = F
	H = t
	I = 9
	J = 4
j:
	m.StepsLeft = b - 1
	Fn2807(m, I, G, 0, J, H)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
k:
	m.G0 = l + 16
	m.StepsLeft = b
	return
b:
	K = u + 16
	L = *(*int32)(unsafe.Add(a, uint32(u)+12))
	N = int32(uint32(L) >> 1)
	m.StepsLeft = b - 1
	d = Fn4613(m, N, 3, 64)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N*3 + 46
	k = L + K
	v = d + 16
	f = v
	c = K
	g = 45
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c+3) < uint32(k) {
		goto l
	}
	if uint32(c) < uint32(k) {
		goto m
	}
	r = f
	an = g
n:
	if uint32(an) <= 44 {
		goto o
	}
	s = r
p:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(aR)
	aS = 2656
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aS)
	n = s + 2 - v
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aT&64 != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn4611(m, d, n&-8+24)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aW & -513
	A = o
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if a0&64 != 0 {
		goto r
	}
	ap = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ap
	goto k
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = ay
	goto b
g:
	C = 1
	m.StepsLeft = b - 1
	Fn2806(m, C, C)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		D = 0
		G = D
		H = 0
		I = B
		J = D
		goto j
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	u = E
	goto b
l:
	O = c + g
	if uint32(O) <= uint32(k) {
		h = g
		w = O
		goto e
	}
	q = k - c
	aA = base.I32_rem_u_s(q, int32(3))
	if aA == 0 {
		goto t
	}
	aq = float64(3)
	h = q
	w = c + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_floor(base.F64_div(base.F64_convert_i32_u(q), aq)), aq))
e:
	if h != 0 {
		goto u
	}
	P = 96
v:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(P)
	i = f + 2
	e = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = i - 1
	if uint32(e) < uint32(w) {
		goto x
	}
	if h != 45 {
		f = x
		c = e
		g = h
		goto c
	}
	aH = 10
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aH)
	f = i
	c = e
	g = h
	goto c
t:
	h = q
	w = k
	goto e
u:
	P = h&63 + 32
	goto v
x:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Q = int32(uint32(aB) >> 2)
	if Q != 0 {
		goto y
	}
	R = 96
z:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(R)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	S = 4
	T = e + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = aC<<(uint(S)%32)&48 | int32(uint32(aD)>>(uint(S)%32))
	if U != 0 {
		goto A
	}
	V = 96
B:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(V)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	W = 2
	X = e + W
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = aE<<(uint(W)%32)&60 | int32(uint32(aF)>>6)
	if Y != 0 {
		goto C
	}
	Z = 96
D:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(Z)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aa = aG & 63
	if aa != 0 {
		goto E
	}
	ab = 96
F:
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(ab)
	i = i + 4
	e = e + 3
	goto w
y:
	R = Q + 32
	goto z
A:
	V = U + 32
	goto B
C:
	Z = Y + 32
	goto D
E:
	ab = aa + 32
	goto F
m:
	y = k - c
	ac = 96
	if g == 45 {
		goto G
	}
	j = f
	ad = g
H:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ae = int32(uint32(aJ) >> 2)
	if ae != 0 {
		goto I
	}
	af = 96
J:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(af)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ag = 4
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ah = aK<<(uint(ag)%32)&48 | int32(uint32(aL)>>(uint(ag)%32))
	if ah != 0 {
		goto K
	}
	ai = 96
L:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ai)
	if y <= 1 {
		goto M
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aj = aN<<2&60 | int32(uint32(aO)>>6)
	if aj != 0 {
		goto N
	}
	ak = 96
O:
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(ak)
	if y == 2 {
		z = ac
		goto f
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	al = aP & 63
	if al != 0 {
		goto P
	}
	am = 96
Q:
	z = am
f:
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(z)
	r = j + 4
	an = ad
	goto n
G:
	aI = y&63 + 32
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aI)
	j = f + 1
	ad = 0
	goto H
I:
	af = ae + 32
	goto J
K:
	ai = ah + 32
	goto L
M:
	aM = 96
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(aM)
	z = ac
	goto f
N:
	ak = aj + 32
	goto O
P:
	am = al + 32
	goto Q
o:
	aQ = 10
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aQ)
	s = r + 1
	goto p
d:
	m.StepsLeft = b - 1
	p = Fn4609(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	ao = n + 1
	if ao != 0 {
		goto R
	}
S:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aY&64 == 0 {
		goto T
	}
U:
	A = p
	goto q
R:
	base.MemoryCopy(m, p+16, v, ao)
	goto S
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ - 1
	goto U
r:
	ap = 6
	goto s
}
func Fn2156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, L, s, N, O, P, Q, t, R, S, u, v, w, T, l int32
	var U, V, n, o, W, X, Y, Z, f, aa, ab, x, ac, d, y, ad int32
	var z, ae, e, A, af, B, ag, ah, ai, aj, ak, g, al, am, C, an int32
	var h, ao, ap, D, aq, ar, as, i, at, au, E, av, j, aw, ax, F int32
	var ay, az, aA, aB, k, p, aC, G, aD, aE, q, H, I, aF, J, aG int32
	var aH, aI, K, aJ, aK, aL, aM, aN, aO int32
	_, _ = Q, S
	c = *(*int32)(unsafe.Add(a, _consts[53]))
	if c != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn4476(m, 11247348)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if P != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn6055(m, 6, 8533991)
	a = m.M
	b = m.StepsLeft
	t = 0
	m.StepsLeft = b - 1
	R = Fn6055(m, t, 8551391)
	a = m.M
	b = m.StepsLeft
	if R == t {
		goto p
	}
q:
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	if u != 0 {
		goto r
	}
	v = 28034768
	*(*int32)(unsafe.Add(a, _consts[14])) = v
	w = v
s:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if T != 0 {
		goto t
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(Y)
u:
	Z = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(Z)
g:
	f = *(*int32)(unsafe.Add(a, _consts[57]))
	if f == 0 {
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aa&64 != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	x = ab - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
f:
	d = *(*int32)(unsafe.Add(a, _consts[58]))
	if d != 0 {
		goto v
	}
w:
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e != 0 {
		goto x
	}
y:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if ah != 0 {
		goto z
	}
A:
	aj = *(*int32)(unsafe.Add(a, _consts[61]))
	if aj != 0 {
		goto B
	}
C:
	g = *(*int32)(unsafe.Add(a, _consts[62]))
	if g != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[64]))
	if h != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	ar = *(*int32)(unsafe.Add(a, _consts[66]))
	if ar != 0 {
		goto H
	}
I:
	i = *(*int32)(unsafe.Add(a, _consts[67]))
	if i != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	j = *(*int32)(unsafe.Add(a, _consts[69]))
	if j != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	az = *(*int32)(unsafe.Add(a, _consts[71]))
	aA = *(*int32)(unsafe.Add(a, _consts[72]))
	aB = *(*int32)(unsafe.Add(a, _consts[73]))
	k = aA
	p = aB
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, _consts[74]))
	if J != 0 {
		goto P
	}
Q:
	K = *(*int32)(unsafe.Add(a, _consts[75]))
	if K != 0 {
		goto R
	}
S:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if aM != 0 {
		goto T
	}
i:
	m.StepsLeft = b - 1
	Fn4337(m, 11247760)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[77])) = -1
	m.StepsLeft = b
	return 0
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r&64 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	s = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	if r&128 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
	goto o
U:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	S = Fn6055(m, 0, 8533991)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	w = u
	goto s
t:
	m.StepsLeft = b - 1
	l = Fn6053(m, 14)
	a = m.M
	b = m.StepsLeft
	U = 1
	*(*uint16)(unsafe.Add(a, _consts[55])) = uint16(U)
	if l == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	V = Fn6144(m, l)
	a = m.M
	b = m.StepsLeft
	n = 10170656
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	W = Fn6144(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn4385(m, l, V, o, W)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		n = n + 4
		goto V
	}
	goto u
v:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto c
	}
	if y&128 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	goto w
W:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
x:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&64 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto d
	}
	if A&128 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	goto y
X:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
z:
	m.StepsLeft = b - 1
	Fn4337(m, 11165576)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	goto A
B:
	m.StepsLeft = b - 1
	Fn2213(m, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	goto C
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if al&64 != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	C = am - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	goto E
F:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ao&64 != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	D = ap - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	goto G
H:
	m.StepsLeft = b - 1
	Fn2213(m, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	goto I
J:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if at&64 != 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	E = au - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	goto K
L:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aw&64 != 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	F = ax - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	goto M
O:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if aC == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aE = *(*int32)(unsafe.Add(a, _consts[80]))
	if aD != aE {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(q)+92))
	if I == H {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4129(m, I)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = 0
e:
	k = k + (az<<1&8 ^ 24)
	p = p - 1
	goto N
P:
	m.StepsLeft = b - 1
	Fn87(m, J)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	Fn4610(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4476(m, K)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	Fn4610(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	goto S
T:
	m.StepsLeft = b - 1
	Fn1305(m, 11168716, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn2437(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, j, U, w, V, f, W, X, x, Y, o, Z, y, aa, ab, ac int32
	var z, p, q, ad, k, ae, af, A, ag, ah, ai, aj, ak, B, al, g int32
	var am, an, d, ao, ap, C, aq, ar, as, r, at, e, au, D, av, E int32
	var aw, ax, ay, az, aA, aB, l, aC, aD, F, aE, h, aF, aG, G, aH int32
	var c, aI, aJ, H, aK, aL, aM, I, aN, J, aO, aP, aQ, aR, K, aS int32
	var s, L, n, t, i, aT, aU, N, aV, aW, aX, O, aY, P, Q, u int32
	var v, R, S, aZ, a0, a1, a2 int32
	var a3 int64
	T = m.G0
	j = T - 16
	m.G0 = j
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if U&4 == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if w == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4610(m, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if W&64 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	x = X - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	y = Z - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	if y != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn4604(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ac == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = z
	q = z<<2 - 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	Fn4610(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aj&16 == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = B
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B+al*28) <= uint32(g) {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g+24))))
	if am != 210 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+32)))
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ao&64 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4476(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ar&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	g = g + 28
	goto r
a:
	m.StepsLeft = b
	return
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return
g:
	p = p - 1
	q = q - 4
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = *(*int32)(unsafe.Add(a, uint32(ad+q)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ae&64 != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if r != 0 {
		goto t
	}
u:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn4610(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aC&64 != 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	F = aD - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aF&64 != 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	G = aG - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aI&64 != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	H = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4476(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aL&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if I != 0 {
		goto w
	}
x:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if J != 0 {
		goto y
	}
z:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if aP&2 == 0 {
		goto l
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aQ&2 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn89(m, 11249468, 1431, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != 0 {
		goto A
	}
B:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if O != 0 {
		goto C
	}
D:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if P == 0 {
		goto b
	}
	Q = 0
	u = Q
	v = Q
	R = P
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(R) <= uint32(u) {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v+S)))
	m.StepsLeft = b - 1
	Fn2437(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	u = u + 1
	v = v + 4
	R = a1
	goto E
s:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
t:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e = r
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(r+at<<4) {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	Fn4610(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto u
G:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if au == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	E = av - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
n:
	e = e + 16
	goto F
v:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
w:
	m.StepsLeft = b - 1
	Fn4610(m, I)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn4610(m, J)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto z
A:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = K + s<<18>>31&-16
	n = L
	t = aS + int32(uint32(s&8192)>>13) + int32(uint32(s)>>14)&1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4610(m, L)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto B
I:
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if i == 0 {
		goto i
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	N = aU - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
i:
	a3 = *(*int64)(unsafe.Add(a, uint32(n+4)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a3
	m.StepsLeft = b - 1
	Fn2439(m, j+8, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = n + 16
	t = t - 1
	goto H
C:
	m.StepsLeft = b - 1
	Fn4478(m, O)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto D
m:
	m.StepsLeft = b - 1
	Fn4610(m, S)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
	goto m
}
func Fn2474(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, P, Q, t, u, e, R, S, v, w, x, T, y, U, z int32
	var V, W, A, h, X, Y, o, i, Z, aa, B, ab, ac, ad, ae, j int32
	var af, ag, C, ah, ai, aj, ak, D, al, E, am, an, ao, ap, aq, ar int32
	var p, as, at, q, au, av, aw, ax, f, r, F, ay, G, az, H, k int32
	var s, aA, I, aB, aC, aD, aE, J, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var K, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, l, n, aZ int32
	var a0, L, g, a1, N, a2, a3, a4, a5, a6, a7, a8, O, a9, ba, bb int32
	_, _, _, _, _, _, _, _ = ad, aj, ao, aD, aJ, aQ, a5, ba
	d = m.G0
	c = d + -64
	m.G0 = c
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if P != 2 {
		goto f
	}
	t = 16
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	e = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if S&128 != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Z&64 != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	B = 262
j:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	ab = *(*int32)(unsafe.Add(a, _consts[82]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+192))
	m.StepsLeft = b - 1
	ad = Fn4453(m, e, ac, d+-16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if af&64 != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
	C = 262
l:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	ah = *(*int32)(unsafe.Add(a, _consts[82]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	aj = Fn4453(m, e, ai, d+-16)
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
m:
	am = *(*int32)(unsafe.Add(a, _consts[82]))
	an = *(*int32)(unsafe.Add(a, uint32(E+am)))
	m.StepsLeft = b - 1
	ao = Fn4453(m, e, an, d+-16)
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if p&1 != 0 {
		goto n
	}
	q = p
o:
	m.StepsLeft = b - 1
	au = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+16))
	f = ax
	r = aw * 24
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if aG != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4337(m, d+-16)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if aM != 0 {
		goto s
	}
t:
	if u == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aS == 0 {
		goto u
	}
v:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	aV = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aV
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = 0
	n = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != aX+int32(uint32(aY)>>14)&1 {
		goto x
	}
	m.StepsLeft = b - 1
	ba = Fn4459(m, e, 8441665, 9, d+-16)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = int32(uint32(Q)>>22) & 16
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if v != 0 {
		goto y
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if X&64 != 0 {
		o = 6
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
	o = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	E = 8
	goto m
y:
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = 16
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	U = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	z = Fn4521(m, w+x, T, 8550478, 2, y+x, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if W&64 != 0 {
		goto z
	}
	A = 262
A:
	o = A
	goto d
z:
	A = 6
	goto A
i:
	B = 6
	goto j
k:
	C = 6
	goto l
n:
	as = *(*int32)(unsafe.Add(a, _consts[83]))
	at = *(*int32)(unsafe.Add(a, uint32(as+p)))
	q = at
	goto o
q:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if F != 0 {
		goto B
	}
C:
	J = 24
	f = f + J
	r = r - J
	goto p
B:
	ay = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if F == 10 {
		goto D
	}
	k = f
E:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	if I&65280 != 0 {
		goto F
	}
G:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	aD = Fn4455(m, aC, ay, d+-32)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto C
D:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if az == 1 {
		goto H
	}
	H = f
I:
	k = H
	goto E
H:
	H = G + 8
	goto I
F:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	goto G
r:
	aH = *(*int32)(unsafe.Add(a, _consts[82]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+80))
	m.StepsLeft = b - 1
	aJ = Fn4453(m, e, aI, d+-16)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aN + 1
	aO = *(*int32)(unsafe.Add(a, _consts[82]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	m.StepsLeft = b - 1
	aQ = Fn4453(m, e, aP, l0+200)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto t
u:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if aT&64 == 0 {
		goto c
	}
	goto v
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0 + t
	if aZ&100663296 != 0 {
		goto J
	}
	L = 8581403
K:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	m.StepsLeft = b - 1
	g = Fn4528(m, 0, 8427669, d+-48)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if uint32(l) < uint32(aU) {
		goto L
	}
	N = 8534786
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	m.StepsLeft = b - 1
	a2 = Fn4528(m, 0, 8435481, c)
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
	a5 = Fn4453(m, a4, g, d+-32)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	O = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	l = l + 1
	n = n + 16
	goto w
J:
	L = 8564927
	goto K
L:
	N = 8535219
	goto M
}
func Fn2631(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c, B, o, C, p, q, d, ak, g, al, D, am, E, an, F int32
	var ao, G, H, ap, I, aq, ar, j, J, s, as, K, at, L, N, O int32
	var au, av, aw, ax, ay, az, P, aA, t, aB, aC, aD, Q, aE, h, aF int32
	var aG, aH, aI, R, u, S, v, w, T, aJ, aK, aL, aM, U, aN, aO int32
	var aP, x, V, aQ, aR, i, y, W, e, aS, X, aT, aU, k, Y, z int32
	var aV, Z, aW, aa, ab, aX, f, ac, ad, aY, l, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, ae, a7, af, a8, a9, ba, bb, bc, bd, ag, n, ah, be int32
	var bf, ai, bg, r, A, bh, bi int32
	var bj, bk, bl, bm int64
	_ = bc
	aj = m.G0
	c = aj - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(B)+192))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if C != 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if base.B2i32(h == 0)|o != 0 {
		u = h
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aF != 10147600 {
		S = h
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aG&64 != 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aH + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = aI
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if o == 0 {
		goto c
	}
	n = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = *(*int32)(unsafe.Add(a, uint32(ah)+192))
	m.StepsLeft = b - 1
	Fn4111(m, be, l0, ah, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+18)))
	if bg&32 == 0 {
		goto c
	}
	r = l0 + 44
	A = n
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if uint32(bh) <= uint32(A) {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bi & -3
	r = r + 16
	A = A + 1
	goto n
h:
	v = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	Fn4441(m, w, aL+v, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	x = 32
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aN | aP&x
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(V)+16))
	i = aR
	y = aQ * 24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if W == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aS = *(*int32)(unsafe.Add(a, uint32(i+16)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if W == 12 {
		goto r
	}
	bl = *(*int64)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aT == 0 {
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(aU != 10)|base.B2i32(Y != 1) == 0 {
		goto s
	}
	aa = Y
	ab = k
t:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
e:
	if o != 0 {
		goto u
	}
v:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bc = Fn4464(m, f, aS, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
i:
	ag = 24
	i = i + ag
	y = y - ag
	goto q
g:
	if u == 0 {
		goto d
	}
	S = u
	goto h
k:
	p = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = l0 + p
	d = q + 32
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q+41))))
	if ak == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	D = al - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E == 26 {
		goto z
	}
	G = g
	H = E
A:
	if H&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, G)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	I = p + (l1 + 32)
	bj = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bk
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aq == 0 {
		goto j
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(ar != 10)|base.B2i32(J != 1) == 0 {
		goto B
	}
	L = J
	N = j
C:
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
j:
	if o != 0 {
		goto D
	}
E:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q+40))))
	if av != 10 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if ax == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+180))
	P = *(*int32)(unsafe.Add(a, uint32(az+(d-l0-32)>>2)))
	if P != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aA = Fn2637(m, l0, d)
	a = m.M
	b = m.StepsLeft
	t = aA
G:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if aB&33554431 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2964(m, aC+24, t)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
f:
	Q = p + 16
	if C<<4 != Q {
		p = Q
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	u = aE
	goto g
y:
	m.StepsLeft = b - 1
	Fn4336(m, g)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if an&2 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = F
	H = ao
	goto A
B:
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	K = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if K&65280 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	L = at
	N = s
	goto C
D:
	O = q + 44
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = au | 2
	goto E
F:
	t = P
	goto G
l:
	R = h
	goto m
o:
	m.StepsLeft = b - 1
	T = Fn4431(m, v)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	m.StepsLeft = b - 1
	Fn4435(m, T)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + x + (X - (l1 + x))
	goto e
s:
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if Z&65280 == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = aW
	ab = z
	goto t
u:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX | 2
	goto v
w:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac + 1
	bm = *(*int64)(unsafe.Add(a, uint32(c)))
	ad = ac * 24
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = ad + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l))) = bm
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a0&64 != 0 {
		goto H
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a1 & -17
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a2&64 == 0 {
		goto I
	}
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a4 == 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		a6 = Fn4510(m, e+16, a5)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ae
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = (ae | a7) << 2
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(af+a8)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ba+af))) = ad
	bb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bb + 1
	goto i
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
	goto J
}
func Fn2723(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aA, c, O, aB, P, aC, Q, aD, R, S, T, U, aE, j, d int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, f, V, A int32
	var s, aS, aT, aU, e, W, X, Y, aV, B, Z, aa, p, ab, C, aW int32
	var aX, aY, D, ac, aZ, E, a0, F, ad, t, a1, a2, a3, a4, a5, a6 int32
	var g, a7, u, a8, v, a9, ae, w, ba, G, k, af, ag, ah, ai, H int32
	var aj, ak, al, I, am, an, bb, q, l, h, bc, ao, bd, be, bf, bg int32
	var bh, bi, ap, bj, bk, bl, bm, aq, bn, bo, i, bp, ar, bq, br, bs int32
	var bt, bu, as, bv, bw, bx, by, bz, bA, J, at, au, K, bB, x, av int32
	var r, bC, L, N, aw, ax, n, y, bD, bE, ay, o, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, az, bN int32
	_, _, _, _, _ = a5, bs, bv, bG, bI
	z = 0
	aA = m.G0
	c = aA - 48
	m.G0 = c
	O = 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aB != O {
		goto n
	}
	Q = l0 + 48
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aD == 8 {
		goto o
	}
	R = Q
	S = 9
	T = 18
	U = 1
p:
	m.StepsLeft = b - 1
	Fn2807(m, S, U, 0, T, R)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
o:
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	m.StepsLeft = b - 1
	d = Fn2589(m, c+24, 5)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if aH != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if d != aI {
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aJ&32 != 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	aL = Fn4508(m, d, base.B2i32(aK != 10147600))
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL
r:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bL&64 != 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	az = bM - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
n:
	P = 1
	m.StepsLeft = b - 1
	Fn2806(m, P, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		R = z
		S = O
		T = z
		U = 0
		goto p
	}
a:
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto c
h:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aO = Fn4431(m, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = aR
	V = 0
	A = aQ
	s = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto r
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aS&4 != 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = aT
	W = aU
	X = s
	Y = f + 24
u:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aV == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B == 12 {
		goto v
	}
	p = f
	ab = B
	C = base.B2i32(B != 13)
w:
	if e != 0 {
		goto x
	}
	D = ab
y:
	if D&255 == 10 {
		goto z
	}
	F = p
	ad = D
A:
	if ad&255 != 13 {
		i = F
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if a1&2 != 0 {
		goto B
	}
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	a5 = Fn4173(m, a4, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g&3 == 0 {
		k = g
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a7 == 0 {
		goto D
	}
	u = g + 1
	if u&3 == 0 {
		k = u
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a8 == 0 {
		q = u
		goto f
	}
	v = g + 2
	if v&3 == 0 {
		k = v
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a9 == 0 {
		q = v
		goto f
	}
	ae = 3
	w = g + ae
	if w&ae == 0 {
		k = w
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ba == 0 {
		q = w
		goto f
	}
	G = g + 4
	if G&3 != 0 {
		q = G
		goto f
	}
	k = G
e:
	af = k - 5
	ag = k - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 4
	ai = af + ah
	H = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = H
		goto E
	}
	al = ai
	I = H
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = al + am
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bb != 0 {
		al = an
		I = I + am
		goto F
	}
	q = an
f:
	l = q - g
G:
	m.StepsLeft = b - 1
	h = Fn4609(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ao = h + 16
	if l != 0 {
		goto H
	}
I:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(l+ao))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	bf = Fn2912(m, be, j, h, 1, c+8)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bh&64 != 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = bi - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
k:
	bk = *(*int32)(unsafe.Add(a, _consts[39]))
	if bk == 0 {
		i = bf
		goto j
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bl&64 != 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = bm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn4337(m, l1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto c
t:
	e = V
	W = s
	X = s + 1
	Y = f + 16
	goto u
d:
	f = Y
	V = e
	A = A - 1
	s = X
	goto s
v:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if aa != 0 {
		p = Z
		ab = aa
		C = 0
		goto w
	}
	goto d
x:
	m.StepsLeft = b - 1
	aW = Fn2544(m, j, e, C)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == -1 {
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	D = aY
	goto y
j:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if bp != 0 {
		goto J
	}
K:
	if e == 0 {
		goto L
	}
	if C != 0 {
		goto M
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if as != 0 {
		J = as
		goto m
	}
	m.StepsLeft = b - 1
	bv = Fn4173(m, e, c+40, c+44, c+4)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn4461(m, bx, by, bz, i)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto d
z:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aZ == 1 {
		goto N
	}
	E = p
O:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	F = E
	ad = a0
	goto A
N:
	E = ac + 8
	goto O
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto d
	}
	goto C
D:
	l = 0
	goto G
H:
	base.MemoryCopy(m, ao, g, l)
	goto I
J:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bq + 1
	goto K
L:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bs = Fn4462(m, br, W, i)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto i
m:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = base.I32_extend8_s(J)
	if 57 < au {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if au <= 47 {
		goto P
	}
Q:
	x = e + 16
	av = c + 44
	r = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	L = base.B2i32(bC == 45)
	N = int32(*(*int8)(unsafe.Add(a, uint32(x+L))))
	if base.B2i32(N == 48)&base.B2i32(2 <= uint32(K)) != 0 {
		o = r
		goto b
	}
	aw = K - L
	ax = 10
	if base.B2i32(ax < aw)|base.B2i32(aw == ax)&base.B2i32(51 <= N) != 0 {
		o = r
		goto b
	}
	n = N - 48
	y = L + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = n
	if K == y {
		goto S
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	ay = (bE - 48) & 255
	if 9 < uint32(ay) {
		o = r
		goto b
	}
	n = n*10 + ay
	y = y + 1
	goto R
M:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	J = bu
	goto m
g:
	m.StepsLeft = b - 1
	bI = Fn4455(m, at, e, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto i
P:
	if J&255 != 45 {
		goto g
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((bB-58)&255) < 246 {
		goto g
	}
	goto Q
T:
	if o == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bG = Fn4464(m, at, bF, i)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto i
b:
	goto T
S:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bD == 45 {
		goto U
	}
	if n < 0 {
		o = r
		goto b
	}
V:
	o = 1
	goto b
U:
	if n-1 < 0 {
		o = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 0 - n
	goto V
}
func Fn2918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, h, c, aT, u, aU, v, aV, V, w, aW, D, j, W, X, Y int32
	var Z, E, aa, ab, ac, F, ad, ae, aX, q, e, aY, aZ, G, H, af int32
	var ag, ah, I, ai, aj, a0, k, a1, i, ak, J, K, al, am, r, a2 int32
	var an, a3, ao, L, a4, ap, a5, x, aq, a6, ar, s, a7, N, O, as int32
	var at, l, y, a8, a9, au, n, ba, bb, z, bc, A, bd, av, B, be int32
	var P, o, aw, ax, ay, az, Q, aA, aB, aC, R, aD, aE, bf, t, aF int32
	var f, bg, bh, bi, g, bj, bk, aG, bl, bm, bn, aH, d, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, p, bM, bN, bO, aI, bP, bQ, S, aJ, bR, aK int32
	var C, bS, bT, bU, T, bV, aL, bW, aM, bX, aN, bY, bZ, b0, b1, b2 int32
	var aO, aP, b3, b4, b5, b6, b7, U, aQ, b8, aR int32
	var b9, ca, cb, cc, cd, ce, cf int64
	_, _, _, _ = bl, bz, bZ, b2
	aS = m.G0
	h = aS - 80
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto k
	}
	if c&3 == 0 {
		j = c
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aT == 0 {
		goto p
	}
	u = c + 1
	if u&3 == 0 {
		j = u
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU == 0 {
		q = u
		goto f
	}
	v = c + 2
	if v&3 == 0 {
		j = v
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aV == 0 {
		q = v
		goto f
	}
	V = 3
	w = c + V
	if w&V == 0 {
		j = w
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aW == 0 {
		q = w
		goto f
	}
	D = c + 4
	if D&3 != 0 {
		q = D
		goto f
	}
	j = D
e:
	W = j - 5
	X = j - 4
q:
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
		goto q
	}
	ac = Z
	F = E
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = ac + ad
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aX != 0 {
		ac = ae
		F = F + ad
		goto r
	}
	q = ae
f:
	e = q - c
s:
	switch e - 4 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if 1 < uint32(e) {
		goto i
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	x = a0
l:
	aq = base.I32_extend8_s(x)
	if 57 < aq {
		goto b
	}
	if aq <= 47 {
		goto v
	}
w:
	ar = h + 4
	s = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	N = base.B2i32(a7 == 45)
	O = int32(*(*int8)(unsafe.Add(a, uint32(c+N))))
	if base.B2i32(O == 48)&base.B2i32(2 <= uint32(e)) != 0 {
		n = s
		goto d
	}
	as = e - N
	at = 10
	if base.B2i32(at < as)|base.B2i32(as == at)&base.B2i32(51 <= O) != 0 {
		n = s
		goto d
	}
	l = O - 48
	y = N + 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = l
	if e == y {
		goto y
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+y))))
	au = (a9 - 48) & 255
	if 9 < uint32(au) {
		n = s
		goto d
	}
	l = l*10 + au
	y = y + 1
	goto x
m:
	m.G0 = h + 80
	m.StepsLeft = b
	return aR
k:
	aR = -1
	goto m
c:
	aR = 0
	goto m
b:
	if c&3 == 0 {
		o = c
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bb == 0 {
		goto z
	}
	z = c + 1
	if z&3 == 0 {
		o = z
		goto g
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bc == 0 {
		t = z
		goto h
	}
	A = c + 2
	if A&3 == 0 {
		o = A
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bd == 0 {
		t = A
		goto h
	}
	av = 3
	B = c + av
	if B&av == 0 {
		o = B
		goto g
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if be == 0 {
		t = B
		goto h
	}
	P = c + 4
	if P&3 != 0 {
		t = P
		goto h
	}
	o = P
g:
	aw = o - 5
	ax = o - 4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 4
	az = aw + ay
	Q = ax + ay
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = -2139062144
	if (16843008-aA|aA)&aB == aB {
		aw = az
		ax = Q
		goto A
	}
	aC = az
	R = Q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	aE = aC + aD
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bf != 0 {
		aC = aE
		R = R + aD
		goto B
	}
	t = aE
h:
	aF = t - c
C:
	m.StepsLeft = b - 1
	f = Fn4521(m, 8569488, 6, c, aF, 8550229, 1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[84]))
	bi = m.G0
	g = bi - 160
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = f
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bj&64 == 0 {
		goto D
	}
	aG = 6
E:
	bl = 11252105
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	bn = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = aG
	aH = 8
	d = g + aH
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	bp = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bp
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bq
	br = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = br
	bs = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bs
	bt = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bt
	bu = 11164580
	b9 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = b9
	ca = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = ca
	m.StepsLeft = b - 1
	Fn59(m, bu, 4)
	a = m.M
	b = m.StepsLeft
	cb = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cb
	bv = 11164616
	cc = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cc
	m.StepsLeft = b - 1
	Fn59(m, bv, aH)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bw
	cd = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = cd
	ce = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = ce
	m.StepsLeft = b - 1
	Fn225(m)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bx
	by = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = by
	bz = 11252080
	cf = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = base.I64_rotl(cf, int64(32))
	bA = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bA
	bB = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bC
	bD = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bD
	bE = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bE
	bF = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bF
	bG = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = bG
	bH = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = bH
	bI = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bJ
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
	bK = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = bK
	m.StepsLeft = b - 1
	Fn368(m, g+144, bh)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 0
	m.StepsLeft = b - 1
	p = Fn4601(m, 32768)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = p
	*(*int32)(unsafe.Add(a, _consts[97])) = 8
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 32768
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 16
	m.StepsLeft = b - 1
	bN = Fn348(m)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[109]))
	if bN != 0 {
		goto F
	}
	C = aI
G:
	bS = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(h+76))) = bS
	m.StepsLeft = b - 1
	Fn358(m, g+8)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(bm)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+153)))
	if bU == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+144))
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	aL = bV - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aL
	if aL != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, T)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
n:
	m.G0 = g + 160
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aM&64 != 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = bX - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto j
	}
	if aM&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
j:
	if C == 0 {
		goto k
	}
	bZ = 11252348
	b0 = *(*int32)(unsafe.Add(a, _consts[110]))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+76))
	*(*int32)(unsafe.Add(a, _consts[110])) = b1
	b2 = 11252156
	aO = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = aO | 320
	aP = h + 8
	m.StepsLeft = b - 1
	Fn4149(m, aP)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4190(m, l0, C+12, 1)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = aO
	*(*int32)(unsafe.Add(a, _consts[110])) = b0
	m.StepsLeft = b - 1
	Fn4150(m, aP)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn325(m, C)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+76))
	U = b7
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	m.StepsLeft = b - 1
	Fn4610(m, U)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aQ != 0 {
		U = aQ
		goto I
	}
	goto c
i:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(k != 39)&base.B2i32(k != 34) != 0 {
		goto o
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+c-1))))
	if a1 != k {
		goto o
	}
	i = e - 2
	if i != 0 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, _consts[84]))
	if ao == 0 {
		goto b
	}
	L = ao
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if a4&64 != 0 {
		goto L
	}
	ap = 262
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	goto c
u:
	G = c
	H = 8481809
	af = 5
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ag == ah {
		goto O
	}
	aj = ag - ah
P:
	if aj != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
t:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY == 1819047278 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ != 1702195828 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto c
p:
	e = 0
	goto s
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
O:
	I = 1
	ai = af - I
	if ai != 0 {
		G = G + I
		H = H + I
		af = ai
		goto N
	}
	aj = 0
	goto P
o:
	if e != 2 {
		x = k
		goto l
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if a5 != 23899 {
		x = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	goto c
J:
	ak = c + 1
	J = i
	K = ak
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	r = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	an = r + 16
	if i != 0 {
		goto T
	}
U:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(an+i))) = uint8(a3)
	L = r
	goto K
S:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if al == 92 {
		goto b
	}
	am = 1
	if k != al {
		J = J - am
		K = K + am
		goto R
	}
	goto b
a:
	m.StepsLeft = b
	return 0
T:
	base.MemoryCopy(m, an, ak, i)
	goto U
L:
	ap = 6
	goto M
v:
	if x != 45 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((a6-58)&255) < 246 {
		goto b
	}
	goto w
V:
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba
	goto c
d:
	goto V
y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a8 == 45 {
		goto W
	}
	if l < 0 {
		n = s
		goto d
	}
X:
	n = 1
	goto d
W:
	if l-1 < 0 {
		n = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0 - l
	goto X
z:
	aF = 0
	goto C
D:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bk + 1
	aG = 262
	goto E
F:
	m.StepsLeft = b - 1
	Fn325(m, aI)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[110]))
	S = bQ
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	m.StepsLeft = b - 1
	Fn4610(m, S)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if aJ != 0 {
		S = aJ
		goto Y
	}
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = aK
	C = aK
	goto G
H:
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	goto j
}
func Fn2968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, d, D, i, f, ad, v, o, p, E, ae, af, ag, ah, ai, F int32
	var aj, w, q, r, x, ak, al, am, an, ao, ap, G, aq, ar, y, H int32
	var as, at, au, I, av, aw, J, K, L, z, g, e, j, ax, k, ay int32
	var N, O, az, P, s, aA, aB, aC, aD, A, aE, aF, aG, Q, R, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, t, aP, aQ, S, aR, T, aS, U, aT int32
	var V, aU, aV, aW, h, aX, aY, c, aZ, l, a0, W, X, a1, Y, u int32
	var a2, a3, a4, a5, B, a6, a7, a8, a9, ba, C, Z, bb, bc, aa, bd int32
	var ab, be, n int32
	var bf, bg, bh, bi, bj int64
	_, _, _ = aH, aN, a9
	ac = m.G0
	d = ac - 32
	m.G0 = d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D != 10 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = i + 8
	ad = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ad != 0 {
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	w = aj
	q = f
n:
	r = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if int32(uint32(x)>>(uint(w)%32))&r != 0 {
		n = r
		goto b
	}
	if base.B2i32(x&29360128 == 0)|base.B2i32(w != 8) != 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bg = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	m.StepsLeft = b - 1
	an = Fn2933(m, ak, d, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		n = r
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = ap
p:
	m.StepsLeft = b - 1
	aq = Fn2923(m, G, q, l2)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		n = r
		goto b
	}
	h = q
c:
	if l3 == 0 {
		goto q
	}
	aY = m.G0
	c = aY - 48
	m.G0 = c
	aZ = *(*int32)(unsafe.Add(a, _consts[39]))
	if aZ != 0 {
		goto d
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bj
	m.StepsLeft = b - 1
	l = Fn4171(m, c+32)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if W == 10 {
		goto r
	}
	Y = h
	u = W
s:
	if u == 0 {
		goto t
	}
	if u == 8 {
		goto u
	}
	m.StepsLeft = b - 1
	a5 = Fn2802(m, u)
	a = m.M
	b = m.StepsLeft
	B = a5
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	a9 = Fn4173(m, a8, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	C = 16
	*(*int32)(unsafe.Add(a, uint32(c+C))) = l + C
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	Z = a7 + C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	bb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	m.StepsLeft = b - 1
	Fn4553(m, 8432534, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aa&64 != 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = bd - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto d
	}
	if aa&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
d:
	m.G0 = c + 48
i:
	n = 0
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return n
e:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if H&65280 != 0 {
		goto w
	}
x:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = d + 16
	m.StepsLeft = b - 1
	av = Fn2924(m, au, I)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4337(m, d+16)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	h = f
	goto c
j:
	if base.B2i32(o&32 == 0)|base.B2i32(p != 4) != 0 {
		h = f
		goto c
	}
	goto e
l:
	w = D
	q = l1
	goto n
m:
	v = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if int32(uint32(o)>>(uint(p)%32))&v != 0 {
		n = v
		goto b
	}
	E = 0
	if base.B2i32(o&29360128 == E)|base.B2i32(p != 8) == E {
		goto z
	}
	if l2 != 0 {
		goto j
	}
	if p == 1 {
		h = f
		goto c
	}
A:
	if o&112 != 0 {
		goto e
	}
	F = 12
	if o&F != F {
		h = f
		goto c
	}
	goto e
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	bf = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bf
	m.StepsLeft = b - 1
	ah = Fn2933(m, ae, d+8, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		n = v
		goto b
	}
	if l2 == 0 {
		goto A
	}
	goto j
a:
	m.StepsLeft = b
	return 0
o:
	G = x
	goto p
w:
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
	goto x
y:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if K&1 != 0 {
		goto B
	}
	L = J + 24
C:
	z = *(*int32)(unsafe.Add(a, uint32(L)))
	g = m.G0
	e = g + -64
	m.G0 = e
	bh = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bh
	m.StepsLeft = b - 1
	j = Fn4171(m, g+-16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bi
	m.StepsLeft = b - 1
	k = Fn4171(m, g+-24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N == 10 {
		goto D
	}
	P = f
	s = N
E:
	if s == 0 {
		goto F
	}
	if s == 8 {
		goto G
	}
	m.StepsLeft = b - 1
	aD = Fn2802(m, s)
	a = m.M
	b = m.StepsLeft
	A = aD
k:
	aE = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Q = g + -4
	R = g + -8
	m.StepsLeft = b - 1
	aH = Fn4173(m, aG, Q, R, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aN = Fn4173(m, aM, Q, R, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	t = 16
	*(*int32)(unsafe.Add(a, uint32(g+-48))) = aL + t
	*(*int32)(unsafe.Add(a, uint32(g+-40))) = k + t
	aP = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(g+-44))) = aP
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF + t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j + t
	m.StepsLeft = b - 1
	Fn4553(m, 8432746, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if S&64 != 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	T = aR - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto f
	}
	if S&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if U&64 != 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto g
	}
	if U&128 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	m.G0 = e - -64
	m.StepsLeft = b - 1
	Fn4337(m, I)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto i
B:
	L = K&-2 + 8
	goto C
D:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	s = az
	goto E
F:
	A = 8464064
	goto k
G:
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	A = aC + 16
	goto k
H:
	m.StepsLeft = b - 1
	Fn6156(m, j)
	a = m.M
	b = m.StepsLeft
	goto f
I:
	m.StepsLeft = b - 1
	Fn6156(m, k)
	a = m.M
	b = m.StepsLeft
	goto g
q:
	m.StepsLeft = b - 1
	Fn2925(m, l0, h)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
r:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	Y = X + 8
	u = a1
	goto s
t:
	B = 8464064
	goto h
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	B = a4 + 16
	goto h
v:
	m.StepsLeft = b - 1
	Fn6156(m, l)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn2978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, W, X, k, l, z, A, r, B, c, g, s, t, d, e, u int32
	var C, Y, Z, D, E, aa, n, h, f, v, w, F, G, H, i, I int32
	var ab, J, ac, K, ad, ae, L, af, j, ag, N, ah, ai, aj, ak, al int32
	var am, o, O, p, an, P, ao, ap, aq, q, ar, as, Q, at, R, S int32
	var au, av, aw, ax, T, x, ay, az, aA, U, V int32
	_ = ax
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W)+64))
	k = X + l1*28
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if uint32(l-68) < 2 {
		goto d
	}
	z = l - 112
	if int32(1)<<(uint(z)%32)&65603 != 0 {
		goto t
	}
	A = 0
u:
	if A != 0 {
		goto d
	}
	switch l - 59 {
	case 0, 2:
		goto d
	case 1:
		r = k
		goto j
	default:
	}
	if l != 209 {
		r = k
		goto j
	}
d:
	r = k - 28
j:
	B = r
	c = y
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	s = B
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s + 24
	d = s
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	switch e - 106 {
	case 0, 10, 11, 14:
		goto e
	case 1, 2, 3, 4, 5, 8, 9, 15, 16, 17, 18, 19, 20, 21:
		goto b
	case 6, 7, 12, 22:
		goto k
	case 13:
		goto f
	case 23, 24, 25:
		goto g
	default:
	}
	u = e - 50
	if uint32(u) <= 19 {
		goto y
	}
z:
	switch e - 199 {
	case 0:
		goto f
	case 1, 2:
		goto b
	case 3:
		goto g
	default:
	}
	if e == 165 {
		goto f
	}
	if e == 185 {
		goto e
	}
	if e != 209 {
		goto b
	}
k:
	if g != 0 {
		V = -1
		goto l
	}
	D = 0
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aa != 0 {
		goto B
	}
	F = d
C:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if H != 0 {
		goto D
	}
E:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if af&32 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	N = ag - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N == 0 {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ai&-1008 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4321(m, j)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if ak&8 != 0 {
		goto G
	}
H:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if O&4194304 != 0 {
		goto I
	}
	if O&262144 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ar&64 != 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = as - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, q)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 11253396 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4610(m, R)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aw&4 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = c
o:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U != 0 {
		B = F
		c = U
		goto v
	}
s:
	m.StepsLeft = b
	return
t:
	A = base.B2i32(uint32(z) <= 16)
	goto u
l:
	g = g + V
	s = d - 28
	goto w
b:
	E = 28
	t = t - E
	d = d - E
	goto x
f:
	if g == 0 {
		goto m
	}
	goto b
e:
	if g != 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d+26))))
	if Y == 1 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	D = Z
	goto A
g:
	V = 1
	goto l
y:
	C = int32(1) << (uint(u) % 32)
	if C&229377 != 0 {
		goto e
	}
	if C&788992 != 0 {
		goto k
	}
	if u == 10 {
		goto g
	}
	goto z
B:
	n = t
	h = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	v = f - 59
	if uint32(v) <= 10 {
		goto M
	}
N:
	switch f - 128 {
	case 0:
		goto i
	case 1, 2, 3:
		goto p
	default:
	}
	if base.B2i32(f == 118)|base.B2i32(uint32(f-112) < 2)|base.B2i32(f == 209) != 0 {
		goto i
	}
	if f != 202 {
		w = h
		goto q
	}
p:
	w = h + 1
q:
	n = n - 28
	h = w
	goto L
O:
	F = n - 52
	goto C
i:
	if h == 0 {
		goto O
	}
	w = h - 1
	goto q
M:
	if int32(1)<<(uint(v)%32)&1541 != 0 {
		goto i
	}
	if v == 1 {
		goto p
	}
	goto N
D:
	i = G + 48
	I = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if ab == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ac - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
r:
	L = I - 1
	if L != 0 {
		i = i + 16
		I = L
		goto P
	}
	goto E
a:
	m.StepsLeft = b
	return
F:
	m.StepsLeft = b - 1
	Fn2636(m, j)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
G:
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn2980(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto H
I:
	p = o - 48
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	P = an - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P == 0 {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o-44)))
	if ap&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, p)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
Q:
	m.StepsLeft = b - 1
	Fn2636(m, p)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
J:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = S
	*(*int32)(unsafe.Add(a, _consts[114])) = S
	goto c
K:
	ax = 11252752
	T = *(*int32)(unsafe.Add(a, _consts[115]))
	x = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[112])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[116])) = az
	*(*int32)(unsafe.Add(a, _consts[115])) = x
	m.StepsLeft = b - 1
	Fn4610(m, T)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn3169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, g, ac, r, B, C, ad, p, l, D, E, F, G, c, H, I int32
	var h, ae, J, K, af, L, N, s, O, ag, ah, ai, aj, P, ak, al int32
	var am, an, ao, i, ap, aq, ar, as, at, Q, au, av, aw, t, ax, ay int32
	var R, az, d, j, aA, S, aB, aC, aD, aE, u, aF, e, aG, T, U int32
	var aH, aI, n, aJ, aK, v, aL, aM, aN, aO, aP, V, aQ, w, aR, f int32
	var aS, aT, q, x, aU, W, aV, o, aW, y, aX, aY, z, X, aZ, k int32
	var a0, Y, a1, a2, a3, a4, a5, a6, A, a7, Z, a8, aa, a9, ba, bb int32
	ab = m.G0
	g = ab - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ac
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if B == 12 {
		goto l
	}
	p = B
	l = r
m:
	D = p & 255
	if D == 7 {
		goto n
	}
	if D == 10 {
		goto o
	}
	c = l
	H = p
p:
	I = H & 255
	switch I - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if uint32(I) <= 2 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = 1
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if a7 == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4336(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bb + 56
l:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	p = ad
	l = C
	goto m
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aA) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	S = Fn4449(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aC&64 != 0 {
		u = S
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD - 1
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aE
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3166(m, u, aF, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aH == 0 {
		goto u
	}
	n = U
v:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aJ == 0 {
		f = e
		goto i
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK == 10 {
		goto w
	}
	w = e
x:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	f = w
i:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aS == 10 {
		goto y
	}
	q = n
z:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if W&65280 == 0 {
		o = f
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
	o = f
j:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aW == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aY
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if X&65280 == 0 {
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
	Y = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a2&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, k)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
n:
	d = l
	goto c
o:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto p
d:
	m.StepsLeft = b - 1
	Fn3163(m, h, K+L, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	R = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn2963(m, N, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = 11252440
	goto d
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, ah, l0+ai, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
r:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if af == J {
		goto C
	}
	L = 0
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if O == 0 {
		goto B
	}
	if O != 10 {
		t = s
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	t = ag + 8
	goto d
C:
	L = 16
	goto D
a:
	m.StepsLeft = b
	return 0
s:
	if p&255 != 10 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if ak == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	al = Fn2960(m, P)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an&6 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4430(m)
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
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = at - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
t:
	u = j
	goto h
u:
	m.StepsLeft = b - 1
	Fn2963(m, T, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = 11252440
	goto v
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aL != 0 {
		goto E
	}
	V = v + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aQ == 0 {
		f = V
		goto i
	}
	w = V
	goto x
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	aO = Fn2966(m, e, n, 8, int32(uint32(aN)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = aO
	goto j
y:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aT + 8
	goto z
A:
	m.StepsLeft = b - 1
	Fn4336(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3174(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, g, ac, r, C, D, ad, p, l, E, F, G, H, c, I, J int32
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
	if C == 12 {
		goto m
	}
	p = C
	l = r
n:
	E = p & 255
	if E == 7 {
		goto o
	}
	if E == 10 {
		goto p
	}
	c = l
	I = p
q:
	J = I & 255
	switch J - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(J) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = 1
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if a7 == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4336(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + bb
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bc == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bd - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4336(m, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
h:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bg + 56
m:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	p = ad
	l = D
	goto n
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aA) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	Q = Fn4449(m, j)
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
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD - 1
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aE
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3171(m, u, l0+aF, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	S = l0 + R
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aH == 0 {
		goto v
	}
	n = S
w:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aJ == 0 {
		f = e
		goto j
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK == 10 {
		goto x
	}
	w = e
y:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	f = w
j:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aS == 10 {
		goto z
	}
	q = n
A:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	U = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if U&65280 == 0 {
		o = f
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
	o = f
k:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aW == 0 {
		goto l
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
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
l:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	W = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W == 0 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a2&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, k)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
o:
	d = l
	goto c
p:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		d = G
		goto c
	}
	c = G
	I = H
	goto q
d:
	m.StepsLeft = b - 1
	Fn3163(m, h, l0+af, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	P = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = b - 1
	Fn2963(m, K, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = 11252440
	goto d
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, l0+ah, l0+ai, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if L == 0 {
		goto C
	}
	if L != 10 {
		t = s
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	t = ag + 8
	goto d
a:
	m.StepsLeft = b
	return 0
t:
	if p&255 != 10 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if ak == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	al = Fn2960(m, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an&6 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4430(m)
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
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
u:
	u = j
	goto i
v:
	m.StepsLeft = b - 1
	Fn2963(m, R, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = 11252440
	goto w
x:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aL != 0 {
		goto D
	}
	T = v + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aQ == 0 {
		f = T
		goto j
	}
	w = T
	goto y
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	aO = Fn2966(m, e, n, 8, int32(uint32(aN)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = aO
	goto k
z:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aT + 8
	goto A
B:
	m.StepsLeft = b - 1
	Fn4336(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, l, w, x, Y, h, i, y, z, A, c, B, C, e, Z, aa int32
	var n, ab, ac, D, ad, ae, o, af, E, ag, F, ah, ai, aj, G, ak int32
	var al, am, p, an, H, ao, I, ap, aq, ar, as, J, at, au, av, aw int32
	var q, ax, K, ay, L, az, aA, aB, aC, f, aD, aE, aF, aG, aH, N int32
	var aI, aJ, d, j, aK, aL, aM, aN, aO, aP, aQ, r, aR, aS, O, g int32
	var aT, aU, aV, k, aW, aX, P, aY, aZ, Q, a0, R, a1, a2, a3, s int32
	var a4, a5, t, S, a6, a7, u, a8, T, a9, U, ba, bb, bc, bd, be int32
	var v, bf, V, bg, W, bh, bi, bj int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + X
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if w == 12 {
		goto m
	}
	h = l
	i = w
n:
	if i == 7 {
		goto o
	}
	if i == 10 {
		goto p
	}
	c = h
	B = i
q:
	C = B & 255
	switch C - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(C) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a8 == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, ba)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
g:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bc == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bd)+8)) = 1
b:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bf == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bg - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4336(m, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
h:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bj + 56
m:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	h = x
	i = Y
	goto n
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aK) < 2 {
		goto i
	}
	m.StepsLeft = b - 1
	aL = Fn4449(m, j)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aN&64 != 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aO - 1
i:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aR == 10 {
		goto u
	}
	O = r
v:
	m.StepsLeft = b - 1
	g = Fn4465(m, aP, O)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if g == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aW != 10 {
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aX != 0 {
		goto x
	}
y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aZ == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
d:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a3 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + a5
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if S&65280 == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a6 + 1
	goto b
o:
	d = h
	goto c
p:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = y + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if A == 7 {
		d = z
		goto c
	}
	c = z
	B = A
	goto q
r:
	m.StepsLeft = b - 1
	Fn3176(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if an == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
j:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar&6 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	goto b
s:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ab == 10 {
		goto z
	}
	D = n
A:
	m.StepsLeft = b - 1
	Fn3163(m, e, 0, D, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if af == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ag - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	G = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
z:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	D = ac + 8
	goto A
a:
	m.StepsLeft = b
	return 0
t:
	if i != 10 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if at == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	au = Fn2960(m, J)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ax == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ay - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
l:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB&6 == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aC)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	f = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aE != 2 {
		d = c
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	N = aH - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
u:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	O = aS + 8
	goto v
w:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto f
x:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
	goto y
}
func Fn3185(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, f, X, k, n, A, B, C, c, p, g, Y, D, E, Z, F int32
	var aa, ab, ac, q, ad, G, ae, H, af, ag, ah, I, ai, aj, ak, al int32
	var am, r, an, J, ao, K, ap, aq, L, ar, as, at, au, s, av, N int32
	var aw, O, ax, ay, az, aA, h, aB, aC, aD, aE, aF, P, aG, aH, d int32
	var i, aI, Q, aJ, aK, aL, aM, t, aN, e, aO, aP, u, aQ, aR, v int32
	var aS, aT, aU, aV, aW, R, aX, w, aY, l, aZ, o, a0, x, a1, a2 int32
	var y, S, a3, j, a4, T, a5, a6, a7, a8, z, a9, U, ba, V, bb int32
	var bc, bd, be, bf int32
	var bg int64
	W = m.G0
	f = W - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n == 7 {
		goto l
	}
	if n == 10 {
		goto m
	}
	c = k
	p = n
n:
	switch p - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if uint32(p) <= 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if a9 == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	V = ba - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4336(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
f:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = 1
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bf + 56
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aI) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Q = Fn4449(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aK&64 != 0 {
		t = Q
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL - 1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aM
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3166(m, t, aN, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		l = e
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR == 10 {
		goto s
	}
	w = e
t:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	l = w
h:
	bg = *(*int64)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l))) = bg
	o = l
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + a2
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if S&65280 == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a3 + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	T = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T == 0 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a6&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, j)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
l:
	d = k
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto c
	}
	c = B
	p = C
	goto n
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, aj, l0+ak, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if an == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ao - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
p:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if Z == D {
		goto w
	}
	F = 0
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, g, E+F, l0+aa, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ad == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ae - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
j:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	I = ah - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
w:
	F = 16
	goto x
a:
	m.StepsLeft = b
	return 0
q:
	if n != 10 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if ar == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	as = Fn2960(m, L)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if av == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aw - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az&6 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aC != 2 {
		d = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
r:
	t = i
	goto g
s:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS != 0 {
		goto y
	}
	R = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		l = R
		goto h
	}
	w = R
	goto t
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn2966(m, e, u, 2, int32(uint32(aU)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto u
v:
	m.StepsLeft = b - 1
	Fn4336(m, j)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3189(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, f, X, k, n, B, C, D, c, p, g, Y, Z, aa, ab, ac int32
	var q, ad, E, ae, F, af, ag, ah, G, ai, aj, ak, al, am, r, an int32
	var H, ao, I, ap, aq, J, ar, as, at, au, s, av, K, aw, L, ax int32
	var ay, az, aA, h, aB, aC, aD, aE, aF, N, aG, aH, d, i, aI, O int32
	var aJ, aK, aL, aM, t, aN, e, aO, aP, u, aQ, aR, v, aS, aT, aU int32
	var aV, aW, P, aX, w, aY, l, aZ, o, a0, x, a1, a2, y, Q, a3 int32
	var j, a4, R, a5, a6, a7, a8, z, a9, S, ba, T, bb, bc, bd, be int32
	var bf, A, bg, U, bh, V, bi, bj, bk int32
	var bl int64
	W = m.G0
	f = W - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n == 7 {
		goto m
	}
	if n == 10 {
		goto n
	}
	c = k
	p = n
o:
	switch p - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if uint32(p) <= 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if a9 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	T = ba - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4336(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
f:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = 1
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bg == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bh - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4336(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bk + 56
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aI) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	O = Fn4449(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aK&64 != 0 {
		t = O
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL - 1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aM
h:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3171(m, t, l0+aN, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		l = e
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR == 10 {
		goto t
	}
	w = e
u:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	l = w
i:
	bl = *(*int64)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l))) = bl
	o = l
v:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + a2
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Q&65280 == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a3 + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	R = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a6&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, j)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
m:
	d = k
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto c
	}
	c = C
	p = D
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, l0+aj, l0+ak, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if an == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, g, l0+Z, l0+aa, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ad == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ae - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
r:
	if n != 10 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if ar == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	as = Fn2960(m, J)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if av == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aw - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
l:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az&6 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aC != 2 {
		d = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	N = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
s:
	t = i
	goto h
t:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS != 0 {
		goto x
	}
	P = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		l = P
		goto i
	}
	w = P
	goto u
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn2966(m, e, u, 2, int32(uint32(aU)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto v
w:
	m.StepsLeft = b - 1
	Fn4336(m, j)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3191(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, g, U, l, p, B, C, D, c, r, h, V, W, E, s, F int32
	var X, Y, Z, aa, G, ab, ac, ad, ae, af, i, ag, ah, ai, aj, ak int32
	var H, al, am, an, t, ao, ap, I, aq, d, j, ar, J, as, at, au int32
	var av, u, aw, e, ax, K, L, ay, az, n, aA, aB, v, aC, aD, aE int32
	var aF, aG, N, aH, w, aI, f, aJ, aK, q, x, aL, O, aM, o, aN int32
	var y, aO, aP, z, P, aQ, k, aR, Q, aS, aT, aU, aV, aW, aX, A int32
	var aY, R, aZ, S, a0, a1, a2 int32
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + U
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if p == 7 {
		goto l
	}
	if p == 10 {
		goto m
	}
	c = l
	r = p
n:
	switch r - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if uint32(r) <= 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aW)+8)) = 1
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if aY == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4336(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a2 + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ar) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	J = Fn4449(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		u = J
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au - 1
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	u = av
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3171(m, u, l0+aw, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	L = l0 + K
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if ay == 0 {
		goto s
	}
	n = L
t:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aA == 0 {
		f = e
		goto i
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aB == 10 {
		goto u
	}
	w = e
v:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	f = w
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aJ == 10 {
		goto w
	}
	q = n
x:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if O&65280 == 0 {
		o = f
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	o = f
j:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aP
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if P&65280 == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = aR - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aT&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, k)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
l:
	d = l
	goto c
m:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto c
	}
	c = C
	r = D
	goto n
d:
	m.StepsLeft = b - 1
	Fn3163(m, h, l0+W, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ap - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn2963(m, E, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = 11252440
	goto d
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, l0+Y, l0+Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if F == 0 {
		goto z
	}
	if F != 10 {
		t = s
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	t = X + 8
	goto d
a:
	m.StepsLeft = b
	return 0
q:
	if p != 10 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if ab == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn2960(m, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ah != 2 {
		d = c
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ai + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	H = ak - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
r:
	u = j
	goto h
s:
	m.StepsLeft = b - 1
	Fn2963(m, K, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = 11252440
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aC != 0 {
		goto A
	}
	N = v + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aH == 0 {
		f = N
		goto i
	}
	w = N
	goto v
A:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	aF = Fn2966(m, e, n, 8, int32(uint32(aE)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = aF
	goto j
w:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aK + 8
	goto x
y:
	m.StepsLeft = b - 1
	Fn4336(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3197(m *base.Module, l0 int32, l1 int32) int32 {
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
	if n == 7 {
		goto l
	}
	if n == 10 {
		goto m
	}
	c = k
	p = n
n:
	switch p - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if uint32(p) <= 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q)+8)))
	if aN != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, Q, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bg == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bh - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4336(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
f:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bk == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bl)+8)) = 1
b:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bm + 56
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aP) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	R = Fn4449(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = aS - 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aT
g:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3171(m, t, l0+aU, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aX == 0 {
		l = e
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aY == 10 {
		goto s
	}
	w = e
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	l = w
h:
	bn = *(*int64)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(l))) = bn
	o = l
u:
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
	U = bb - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bd&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
l:
	d = k
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto c
	}
	c = B
	p = C
	goto n
o:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, l0+am, l0+an, l1, l0)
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
	J = ar - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ab != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = 11252440
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, g, E, l0+ad, l1, l0)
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
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	H = ak - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
w:
	E = D
	goto x
a:
	m.StepsLeft = b
	return 0
q:
	if n != 10 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if au == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	av = Fn2960(m, K)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+L)+8)))
	if ax == 0 {
		goto y
	}
z:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aA == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aB - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, aC)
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
e:
	m.StepsLeft = b - 1
	h = Fn4430(m)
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
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aK - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, h)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
y:
	m.StepsLeft = b - 1
	Fn2963(m, L, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto z
r:
	t = i
	goto g
s:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aZ != 0 {
		goto A
	}
	S = v + 8
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a4 == 0 {
		l = S
		goto h
	}
	w = S
	goto t
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	m.StepsLeft = b - 1
	a2 = Fn2966(m, e, u, 2, int32(uint32(a1)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	o = a2
	goto u
v:
	m.StepsLeft = b - 1
	Fn4336(m, j)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, V, l, p, A, B, C, c, r, h, W, X, D, Y, Z int32
	var E, F, s, G, aa, ab, ac, ad, H, ae, af, ag, I, ah, ai, aj int32
	var ak, i, al, am, an, ao, ap, J, aq, ar, K, as, at, au, t, av int32
	var aw, L, ax, d, j, ay, N, az, aA, aB, aC, u, aD, e, aE, O int32
	var P, aF, aG, n, aH, aI, v, aJ, aK, aL, aM, aN, Q, aO, w, aP int32
	var f, aQ, aR, q, x, aS, R, aT, o, aU, y, aV, aW, z, S, aX int32
	var k, aY, T, aZ, a0, a1, a2, a3, a4 int32
	U = m.G0
	g = U - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + V
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if p == 7 {
		goto k
	}
	if p == 10 {
		goto l
	}
	c = l
	r = p
m:
	switch r - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if uint32(r) <= 2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K)+8)))
	if as != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, K, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a3)+8)) = 1
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a4 + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ay) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	N = Fn4449(m, j)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aA&64 != 0 {
		u = N
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aB - 1
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aC
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3171(m, u, l0+aD, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	P = l0 + O
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aF == 0 {
		goto r
	}
	n = P
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aH == 0 {
		f = e
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aI == 10 {
		goto t
	}
	w = e
u:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	f = w
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aQ == 10 {
		goto v
	}
	q = n
w:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if R&65280 == 0 {
		o = f
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
	o = f
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aW
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if S&65280 == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	T = aY - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a0&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
k:
	d = l
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto c
	}
	c = B
	r = C
	goto m
e:
	m.StepsLeft = b - 1
	Fn3163(m, h, E, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	L = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn2963(m, F, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = 11252440
	goto e
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3164(m, c, l0+ab, l0+ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if Y == 0 {
		goto z
	}
	E = D
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if G == 0 {
		goto y
	}
	if G != 10 {
		t = s
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aa + 8
	goto e
z:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		E = 11252440
		goto A
	}
a:
	m.StepsLeft = b
	return 0
p:
	if p != 10 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if ae == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn2960(m, H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+I)+8)))
	if ah == 0 {
		goto B
	}
C:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
f:
	m.StepsLeft = b - 1
	i = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if am != 2 {
		d = c
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	J = ap - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
B:
	m.StepsLeft = b - 1
	Fn2963(m, I, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto C
q:
	u = j
	goto g
r:
	m.StepsLeft = b - 1
	Fn2963(m, O, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = 11252440
	goto s
t:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aJ != 0 {
		goto D
	}
	Q = v + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aO == 0 {
		f = Q
		goto h
	}
	w = Q
	goto u
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.StepsLeft = b - 1
	aM = Fn2966(m, e, n, 8, int32(uint32(aL)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	o = aM
	goto i
v:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aR + 8
	goto w
x:
	m.StepsLeft = b - 1
	Fn4336(m, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3214(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, f, c, e, P, ap, aq, p, ar, q, as, at, i, au, u, av int32
	var aw, d, v, ax, ay, az, aA, j, Q, aB, aC, R, S, aD, w, x int32
	var T, aE, U, y, V, r, s, aF, W, aG, aH, X, z, Y, A, B int32
	var Z, aI, aJ, aK, aa, aL, aM, aN, aO, aP, C, aQ, aR, D, ab, aS int32
	var E, aT, ac, aU, aV, ad, F, G, aW, aX, aY, g, aZ, a0, H, a1 int32
	var a2, a3, a4, a5, ae, a6, I, a7, h, J, a8, af, a9, n, ba, K int32
	var bb, bc, L, ag, bd, k, be, bf, bg, bh, bi, bj, bk, bl, N, bm int32
	var ah, o, ai, aj, ak, bn, O, al, bo, t, bp, am, bq, l, br, an int32
	var bs, bt, bu, bv int32
	var bw int64
	_, _ = az, aN
	ao = m.G0
	f = ao - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = ap + aq
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if P != ar {
		k = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 16 <= q {
		goto m
	}
	if q < 0 {
		goto n
	}
	if q&4 == 0 {
		k = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aT&33554431 != 0 {
		goto o
	}
	ac = 0
p:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = aU
	F = ac
q:
	G = ad + e
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aW == 0 {
		k = e
		goto c
	}
	if F == 0 {
		g = G
		goto e
	}
	m.StepsLeft = b - 1
	aX = Fn3202(m, F, G, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	N = aX
r:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	ah = 0
	if base.B2i32(bm == ah)|base.B2i32(N == ah) != 0 {
		goto b
	}
	o = N
s:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ai&65280 == 0 {
		t = o
		goto f
	}
	if ai&255 == 10 {
		goto t
	}
	O = o
u:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bo + 1
	t = O
f:
	bw = *(*int64)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = l0 + bp
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(am))) = bw
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	an = br - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bt&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, l)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
d:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bv + 56
c:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bf, c, bg+bh)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	N = bk
	goto r
e:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aZ == 0 {
		h = g
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a0 == 10 {
		goto w
	}
	I = g
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	h = I
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if af&65280 == 0 {
		n = h
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
	n = h
h:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ba == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + bc
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if ag&65280 == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bd + 1
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ad = q
	F = as
	goto q
y:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto b
	}
	o = 11252440
	goto s
n:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(au) {
		goto z
	}
	d = e
	v = P
A:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+200))
	if ax != 0 {
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if ay&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	az = Fn2533(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto B
	}
C:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+200))
	if aI != 0 {
		k = d
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aJ&128 == 0 {
		k = d
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aK != 0 {
		goto D
	}
E:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aN = Fn4455(m, aM, i, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + aR
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if ab&65280 == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aS + 1
	goto b
z:
	m.StepsLeft = b - 1
	u = Fn75(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if u == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = aw
	goto A
a:
	m.StepsLeft = b
	return 0
B:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(Q) {
		goto F
	}
	w = j
G:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x+(T|aE)<<2)))
	if U == -1 {
		goto j
	}
	y = U + x
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == i {
		A = y
		goto k
	}
	r = y
	s = V
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if base.B2i32(s == 0)|base.B2i32(aF != T) != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W != aG {
		goto l
	}
	m.StepsLeft = b - 1
	aH = Fn6131(m, s+16, i+16, W)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		A = r
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if X == -1 {
		goto j
	}
	z = X + x
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != i {
		r = z
		s = Y
		goto H
	}
	A = z
k:
	B = A
I:
	if B != 0 {
		g = B
		goto e
	}
	goto C
F:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aB&64 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q - 1
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	R = aC
K:
	m.StepsLeft = b - 1
	S = Fn4449(m, R)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	w = S
	goto G
J:
	R = j
	goto K
j:
	B = 0
	goto I
D:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
	goto E
o:
	ac = E
	goto p
w:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if a1 != 0 {
		goto L
	}
	ae = H + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if a6 == 0 {
		h = ae
		goto g
	}
	I = ae
	goto x
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn2966(m, g, c, 1, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	n = a4
	goto h
t:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = aj + 8
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if bn == 0 {
		t = ak
		goto f
	}
	O = ak
	goto u
v:
	m.StepsLeft = b - 1
	Fn4336(m, l)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, f, ap, c, e, P, aq, ar, o, as, p, at, au, h, av, u int32
	var aw, ax, d, v, ay, az, aA, aB, i, Q, aC, aD, R, S, aE, w int32
	var x, T, aF, U, y, V, q, r, aG, W, aH, aI, X, z, Y, A int32
	var B, Z, aJ, aK, aL, aM, aN, aO, C, aP, aQ, D, aa, aR, E, aS int32
	var ab, aT, aU, ac, F, G, aV, aW, aX, g, aY, aZ, H, a0, a1, a2 int32
	var a3, a4, ad, a5, I, a6, l, a7, s, a8, J, a9, ba, K, ae, bb int32
	var j, bc, bd, be, bf, bg, bh, bi, bj, L, bk, af, n, ag, ah, ai int32
	var bl, N, aj, bm, t, bn, ak, bo, bp, O, bq, al, br, am, bs, bt int32
	var k, bu, an, bv, bw, bx, by int32
	var bz, bA int64
	_, _ = aA, aM
	ao = m.G0
	f = ao - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + ap
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = aq + ar
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != as {
		j = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 16 <= p {
		goto m
	}
	if p < 0 {
		goto n
	}
	if p&4 == 0 {
		j = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aS&33554431 != 0 {
		goto o
	}
	ab = 0
p:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	ac = aT
	F = ab
q:
	G = ac + e
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aV == 0 {
		j = e
		goto c
	}
	if F == 0 {
		g = G
		goto e
	}
	m.StepsLeft = b - 1
	aW = Fn3202(m, F, G, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	L = aW
r:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	af = 0
	if base.B2i32(bk == af)|base.B2i32(L == af) != 0 {
		goto f
	}
	n = L
s:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ag&65280 == 0 {
		t = n
		goto g
	}
	if ag&255 == 10 {
		goto t
	}
	N = n
u:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm + 1
	t = N
g:
	bA = *(*int64)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = l0 + bn
	bo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(ak))) = bA
f:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = l0 + bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if bq == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	am = br - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4336(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	an = bu - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bw&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, k)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
d:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return by + 56
c:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, bd, c, be+bf)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	L = bi
	goto r
e:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aY == 0 {
		l = g
		goto h
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aZ == 10 {
		goto w
	}
	I = g
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a6
	l = I
h:
	bz = *(*int64)(unsafe.Add(a, uint32(c)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l))) = bz
	s = l
y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + ba
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	if ae&65280 == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	goto b
m:
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = p
	F = at
	goto q
z:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto f
	}
	n = 11252440
	goto s
n:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(av) {
		goto A
	}
	d = e
	v = P
B:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+200))
	if ay != 0 {
		goto i
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if az&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aA = Fn2533(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		goto C
	}
D:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+200))
	if aJ != 0 {
		j = d
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aK&128 == 0 {
		j = d
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aM = Fn4455(m, aL, h, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aO == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + aQ
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if aa&65280 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
	goto b
A:
	m.StepsLeft = b - 1
	u = Fn75(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if u == 0 {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = ax
	goto B
a:
	m.StepsLeft = b
	return 0
C:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(Q) {
		goto E
	}
	w = i
F:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x+(T|aF)<<2)))
	if U == -1 {
		goto j
	}
	y = U + x
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == h {
		A = y
		goto k
	}
	q = y
	r = V
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aG != T) != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if W != aH {
		goto l
	}
	m.StepsLeft = b - 1
	aI = Fn6131(m, r+16, h+16, W)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		A = q
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if X == -1 {
		goto j
	}
	z = X + x
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != h {
		q = z
		r = Y
		goto G
	}
	A = z
k:
	B = A
H:
	if B != 0 {
		g = B
		goto e
	}
	goto D
E:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aC&64 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q - 1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	R = aD
J:
	m.StepsLeft = b - 1
	S = Fn4449(m, R)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	w = S
	goto F
I:
	R = i
	goto J
j:
	B = 0
	goto H
o:
	ab = E
	goto p
w:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if a0 != 0 {
		goto K
	}
	ad = H + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if a5 == 0 {
		l = ad
		goto h
	}
	I = ad
	goto x
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	a3 = Fn2966(m, g, c, 2, int32(uint32(a2)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	s = a3
	goto y
t:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = ah + 8
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if bl == 0 {
		t = ai
		goto g
	}
	N = ai
	goto u
v:
	m.StepsLeft = b - 1
	Fn4336(m, k)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, c, ar, p, as, P, at, Q, e, R, au, av, q, aw, r int32
	var ax, ay, j, az, v, aA, aB, d, w, aC, aD, aE, aF, k, S, aG int32
	var aH, T, U, aI, x, y, V, aJ, W, z, X, s, t, aK, Y, aL int32
	var aM, Z, A, aa, B, C, ab, aN, aO, aP, ac, aQ, aR, aS, aT, aU int32
	var D, aV, aW, E, ad, aX, F, aY, ae, aZ, a0, a1, af, G, H, a2 int32
	var a3, a4, g, a5, a6, I, a7, a8, a9, ba, bb, ag, bc, J, bd, h int32
	var K, be, ah, bf, o, bg, L, bh, bi, N, ai, bj, l, bk, bl, bm int32
	var bn, bo, bp, bq, br, i, bs, aj, ak, al, am, bt, O, an, bu, u int32
	var bv, ao, bw, n, bx, ap, by, bz, bA, bB int32
	var bC int64
	_, _ = aE, aS
	aq = m.G0
	f = aq - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch as - 8 {
	case 0:
		Q = p
		goto e
	default:
	case 2:
		goto p
	}
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3201(m, p, a0, l1, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
r:
	i = 11252440
f:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	aj = 0
	if base.B2i32(bs == aj)|base.B2i32(i == aj) != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ak&65280 == 0 {
		u = i
		goto g
	}
	if ak&255 == 10 {
		goto s
	}
	O = i
t:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bu + 1
	u = O
g:
	bC = *(*int64)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = l0 + bv
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(ao))) = bC
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = bx - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bz&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, n)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
d:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bB + 56
c:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bl, c, bm+bn)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	i = bq
	goto f
h:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a5 == 0 {
		h = g
		goto i
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a6 == 10 {
		goto v
	}
	J = g
w:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bd
	h = J
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if ah&65280 == 0 {
		o = h
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bf + 1
	o = h
j:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bg == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + bi
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if ai&65280 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bj + 1
	goto b
k:
	H = af + e
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a2 == 0 {
		l = e
		goto c
	}
	if G == 0 {
		g = H
		goto h
	}
	m.StepsLeft = b - 1
	a3 = Fn3202(m, G, H, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	i = a3
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = au + av
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if R != aw {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto x
	}
	if r < 0 {
		goto y
	}
	if r&4 == 0 {
		l = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if aY&33554431 != 0 {
		goto z
	}
	ae = 0
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	af = aZ
	G = ae
	goto k
p:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if at != 8 {
		goto q
	}
	Q = P + 8
	goto e
x:
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = r
	G = ax
	goto k
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(az) {
		goto B
	}
	d = e
	w = R
C:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+200))
	if aC != 0 {
		goto l
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if aD&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aE = Fn2533(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto D
	}
E:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+200))
	if aN != 0 {
		l = d
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	if aO&128 == 0 {
		l = d
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aP != 0 {
		goto F
	}
G:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aS = Fn4455(m, aR, j, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aW
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if ad&65280 == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aX + 1
	goto b
B:
	m.StepsLeft = b - 1
	v = Fn75(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if v == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = v
	w = aB
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(S) {
		goto H
	}
	x = k
I:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y+(V|aJ)<<2)))
	if W == -1 {
		goto m
	}
	z = W + y
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X == j {
		B = z
		goto n
	}
	s = z
	t = X
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aK != V) != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Y != aL {
		goto o
	}
	m.StepsLeft = b - 1
	aM = Fn6131(m, t+16, j+16, Y)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		B = s
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Z == -1 {
		goto m
	}
	A = Z + y
	aa = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aa != j {
		s = A
		t = aa
		goto J
	}
	B = A
n:
	C = B
K:
	if C != 0 {
		g = C
		goto h
	}
	goto E
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aG&64 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S - 1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	T = aH
M:
	m.StepsLeft = b - 1
	U = Fn4449(m, T)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	x = U
	goto I
L:
	T = k
	goto M
m:
	C = 0
	goto K
F:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
	goto G
z:
	ae = F
	goto A
v:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if a7 != 0 {
		goto N
	}
	ag = I + 8
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if bc == 0 {
		h = ag
		goto i
	}
	J = ag
	goto w
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.StepsLeft = b - 1
	ba = Fn2966(m, g, c, 1, int32(uint32(a9)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	o = ba
	goto j
s:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = al + 8
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if bt == 0 {
		u = am
		goto g
	}
	O = am
	goto t
u:
	m.StepsLeft = b - 1
	Fn4336(m, n)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3227(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, ar, as, o, at, Q, au, R, c, e, S, av, aw, p, ax int32
	var q, ay, az, i, aA, v, aB, aC, d, w, aD, aE, aF, aG, j, T int32
	var aH, aI, U, V, aJ, x, y, W, aK, X, z, Y, r, s, aL, Z int32
	var aM, aN, aa, A, ab, B, C, ac, aO, aP, aQ, aR, aS, aT, D, aU int32
	var aV, E, ad, aW, F, aX, ae, aY, aZ, a0, af, G, H, a1, a2, a3 int32
	var g, a4, a5, I, a6, a7, a8, a9, ba, ag, bb, J, bc, n, bd, t int32
	var be, K, bf, bg, L, ah, bh, k, bi, bj, bk, bl, bm, bn, bo, bp int32
	var h, bq, N, ai, aj, ak, br, O, al, bs, u, bt, am, bu, bv, P int32
	var bw, an, bx, ao, by, bz, l, bA, ap, bB, bC, bD, bE int32
	var bF, bG int64
	_, _ = aF, aR
	aq = m.G0
	f = aq - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch at - 8 {
	case 0:
		R = o
		goto e
	default:
	case 2:
		goto o
	}
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3201(m, o, aZ, l1, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
q:
	h = 11252440
f:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	N = 0
	if base.B2i32(bq == N)|base.B2i32(h == N) == N {
		goto r
	}
s:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	P = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if bw == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bx - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn4336(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = bA - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap == 0 {
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bC&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, l)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
d:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bE + 56
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bj, c, bk+bl)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	h = bo
	goto f
g:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a4 == 0 {
		n = g
		goto h
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a5 == 10 {
		goto u
	}
	J = g
v:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bc
	n = J
h:
	bF = *(*int64)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(n))) = bF
	t = n
w:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if be == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + bg
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if ah&65280 == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
	goto b
i:
	H = af + e
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a1 == 0 {
		k = e
		goto c
	}
	if G == 0 {
		g = H
		goto g
	}
	m.StepsLeft = b - 1
	a2 = Fn3202(m, G, H, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = a2
	goto f
e:
	c = l0 + ar
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = av + aw
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if S != ax {
		k = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 16 <= q {
		goto x
	}
	if q < 0 {
		goto y
	}
	if q&4 == 0 {
		k = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if aX&33554431 != 0 {
		goto z
	}
	ae = 0
A:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	af = aY
	G = ae
	goto i
o:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if au != 8 {
		goto p
	}
	R = Q + 8
	goto e
x:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+8))
	af = q
	G = ay
	goto i
y:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aA) {
		goto B
	}
	d = e
	w = S
C:
	aD = *(*int32)(unsafe.Add(a, uint32(w)+200))
	if aD != 0 {
		goto j
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if aE&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aF = Fn2533(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto D
	}
E:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(ac)+200))
	if aO != 0 {
		k = d
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if aP&128 == 0 {
		k = d
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aR = Fn4455(m, aQ, i, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aT == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aV
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if ad&65280 == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aW + 1
	goto b
B:
	m.StepsLeft = b - 1
	v = Fn75(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if v == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = v
	w = aC
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(T) {
		goto F
	}
	x = j
G:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	X = *(*int32)(unsafe.Add(a, uint32(y+(W|aK)<<2)))
	if X == -1 {
		goto k
	}
	z = X + y
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y == i {
		B = z
		goto l
	}
	r = z
	s = Y
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if base.B2i32(s == 0)|base.B2i32(aL != W) != 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Z != aM {
		goto m
	}
	m.StepsLeft = b - 1
	aN = Fn6131(m, s+16, i+16, Z)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		B = r
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aa == -1 {
		goto k
	}
	A = aa + y
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab != i {
		r = A
		s = ab
		goto H
	}
	B = A
l:
	C = B
I:
	if C != 0 {
		g = C
		goto g
	}
	goto E
F:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aH&64 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T - 1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	U = aI
K:
	m.StepsLeft = b - 1
	V = Fn4449(m, U)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	x = V
	goto G
J:
	U = j
	goto K
k:
	C = 0
	goto I
z:
	ae = F
	goto A
u:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if a6 != 0 {
		goto L
	}
	ag = I + 8
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if bb == 0 {
		n = ag
		goto h
	}
	J = ag
	goto v
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	m.StepsLeft = b - 1
	a9 = Fn2966(m, g, c, 2, int32(uint32(a8)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	t = a9
	goto w
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ai&65280 == 0 {
		u = h
		goto n
	}
	if ai&255 == 10 {
		goto M
	}
	O = h
N:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bs + 1
	u = O
n:
	bG = *(*int64)(unsafe.Add(a, uint32(u)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = l0 + bt
	bu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(am))) = bG
	goto s
M:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = aj + 8
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if br == 0 {
		u = ak
		goto n
	}
	O = ak
	goto N
t:
	m.StepsLeft = b - 1
	Fn4336(m, l)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ag, c, ah, ai, aj, G, ak, H, d, al, f, am, e, t, i int32
	var an, I, J, ao, u, ap, aq, ar, as, at, v, au, w, av, K, aw int32
	var ax, ay, az, j, L, aA, aB, N, O, aC, x, n, y, P, aD, Q int32
	var z, R, o, p, aE, S, aF, aG, T, A, U, B, C, V, aH, aI int32
	var D, aJ, W, aK, aL, k, aM, aN, q, aO, aP, aQ, aR, aS, X, aT int32
	var aU, l, Y, aV, r, aW, aX, aY, aZ, a0, a1, a2, a3, Z, a4, a5 int32
	var h, a6, E, a7, a8, F, aa, a9, g, ba, ab, bb, ac, bc, ad, bd int32
	var ae, af, be int32
	var bf int64
	s = 0
	ag = m.G0
	c = ag - 32
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aj - 8 {
	case 0:
		H = l0
		goto h
	default:
	case 2:
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn3201(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	l = s
g:
	Y = 11252440
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aV - 12 {
	case 0:
		goto s
	default:
	case 3:
		h = Y
		goto d
	}
	Z = 0
	m.StepsLeft = b - 1
	Fn4551(m, Z, 8409668, Z)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	h = Y
d:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a6 == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = l4 + a8
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if aa&65280 == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = ba - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac == 26 {
		goto u
	}
	ae = g
	af = ac
v:
	if af&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4321(m, ae)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	l = e
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ah + ai&-2
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if al == am {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+36))
	m.StepsLeft = b - 1
	D = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, V, 1, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if D == 0 {
		goto x
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aS != 15 {
		X = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
c:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = aT
	goto g
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ak != 8 {
		goto r
	}
	H = G + 8
	goto h
w:
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= t {
		goto y
	}
	if 0 < t {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(L) {
		goto z
	}
	x = j
A:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y+(P|aD)<<2)))
	if Q == -1 {
		goto k
	}
	z = Q + y
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if R == n {
		B = z
		goto l
	}
	o = z
	p = R
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(aE != P) != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S != aF {
		goto m
	}
	m.StepsLeft = b - 1
	aG = Fn6131(m, p+16, n+16, S)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		B = o
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if T == -1 {
		goto k
	}
	A = T + y
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U != n {
		o = A
		p = U
		goto B
	}
	B = A
l:
	C = B
C:
	if C == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	goto b
y:
	i = t + d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if an == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if e == 0 {
		l = s
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I&7296 == 0 {
		goto b
	}
	if I&128 == 0 {
		goto D
	}
E:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if au == 8 {
		goto F
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ax&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn2931(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
D:
	J = *(*int32)(unsafe.Add(a, _consts[117]))
	if J == 0 {
		goto I
	}
	u = J
J:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if u == ap {
		goto K
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aq&8 == 0 {
		goto L
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+32))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	at = Fn2542(m, as, u)
	a = m.M
	b = m.StepsLeft
	v = at
n:
	if v != 0 {
		goto b
	}
	goto E
I:
	m.StepsLeft = b - 1
	ao = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	u = ao
	goto J
K:
	v = 1
	goto n
L:
	v = 0
	goto n
F:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if K&65280 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
	goto b
G:
	m.StepsLeft = b - 1
	Fn2929(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		goto H
	}
a:
	m.StepsLeft = b
	return
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aA&64 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L - 1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	N = aB
N:
	m.StepsLeft = b - 1
	O = Fn4449(m, N)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	x = O
	goto A
M:
	N = j
	goto N
k:
	C = 0
	goto C
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	goto c
x:
	W = c + 16
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	m.StepsLeft = b - 1
	k = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, V, 1, f, W)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if k == W {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, _consts[39]))
	if aR == 0 {
		X = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto c
O:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aN != 10 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if aO != 1 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(k))) = bf
	m.StepsLeft = b - 1
	Fn4605(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
s:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aW&1 == 0 {
		goto o
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aX == 10 {
		goto o
	}
	m.StepsLeft = b - 1
	aY = Fn3274(m, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = aY
	goto d
o:
	if l == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if a0&33554431 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	a1 = Fn3307(m, l, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = a1
	goto d
p:
	m.StepsLeft = b - 1
	Fn3275(m, r, l2, c+12)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = r
	goto d
t:
	m.StepsLeft = b - 1
	Fn4336(m, g)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto e
u:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if bc&2 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = ad
	af = bd
	goto v
}
func Fn3351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, e, k, S, T, U, V, s, W, X, Y, g, Z, aa int32
	var ab, ac, i, ad, t, u, v, ae, d, j, l, af, w, ag, ah, n int32
	var ai, x, aj, y, ak, h, al, am, an, z, ao, ap, aq, ar, as, o int32
	var f, at, A, au, av, aw, ax, p, ay, az, aA, aB, B, aC, aD, aE int32
	var aF, aG, aH, q, aI, aJ, aK, aL, C, aM, aN, D, aO, aP, aQ, aR int32
	var E, aS, aT, F, aU, G, aV, H, aW, aX, I, aY, aZ, r, a0, J int32
	var a1, K, L, a2, a3, a4 int32
	var a5, a6, N, O, P float64
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + R
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch k - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto l
	}
	d = e
	j = u
m:
	if j == k {
		goto n
	}
	if k == 7 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	aE = Fn2630(m, aD)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aG - 1 {
	case 0:
		goto b
	default:
	case 4:
		goto p
	case 6:
		goto q
	}
f:
	m.StepsLeft = b - 1
	D = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = D
	aQ = *(*int32)(unsafe.Add(a, _consts[82]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	m.StepsLeft = b - 1
	E = Fn4455(m, D, aR, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if aT == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aU + 1
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if a0 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	K = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto d
	}
	L = r
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4336(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a4 + 28
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Y == 6 {
		goto s
	}
	m.StepsLeft = b - 1
	ab = Fn4361(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = ab
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ad&64 != 0 {
		goto t
	}
	t = 262
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	goto b
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if W == 5 {
		goto v
	}
	m.StepsLeft = b - 1
	a6 = Fn4360(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	N = a6
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = N
	goto b
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if S == 4 {
		goto x
	}
	m.StepsLeft = b - 1
	U = Fn4350(m, e, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = U
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto b
x:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	s = T
	goto y
a:
	m.StepsLeft = b
	return 0
v:
	a5 = *(*float64)(unsafe.Add(a, uint32(e)))
	N = a5
	goto w
s:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Z&64 != 0 {
		i = g
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
	i = g
	goto g
t:
	t = 6
	goto u
l:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	d = v + 8
	j = ae
	goto m
n:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if w&65280 != 0 {
		goto z
	}
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ai == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y == 0 {
		L = n
		goto r
	}
	goto d
z:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	goto A
c:
	m.StepsLeft = b - 1
	G = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	H = Fn4464(m, G, 0, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aX == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aY + 1
	goto b
o:
	switch j - 5 {
	case 0:
		goto B
	case 1, 2:
		goto c
	case 3:
		goto C
	default:
	}
	if j != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
	goto b
C:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = *(*int32)(unsafe.Add(a, _consts[119]))
	if al == am {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if an != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if ao != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if ap != 86 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aq&-1073741824 == 1073741824 {
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn2534(m, h)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	goto b
B:
	O = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(O, O) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4353(m, 7)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
e:
	o = 1
	m.StepsLeft = b - 1
	f = Fn2589(m, d, o)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(A)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if av != 0 {
		p = o
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aw != 10147600 {
		p = o
		goto h
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	p = int32(uint32(ax&32) >> 5)
h:
	m.StepsLeft = b - 1
	ay = Fn4508(m, f, p)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aA&64 != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	B = aB - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4478(m, f)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
p:
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(P, P) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4353(m, 8)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto f
q:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	q = Fn4507(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aJ&64 != 0 {
		goto D
	}
	C = q
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = C
	goto b
D:
	m.StepsLeft = b - 1
	aK = Fn4449(m, q)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	C = aK
	goto E
}
func Fn3363(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, j, X, k, Y, Z, e, f, s, aa, t, ab, u, v, ac, w int32
	var ad, ae, x, af, ag, y, ah, ai, z, h, aj, A, o, ak, B, al int32
	var C, am, an, D, E, ao, ap, aq, l, ar, as, c, at, n, au, av int32
	var aw, ax, d, F, ay, G, az, H, aA, aB, I, J, aC, K, aD, L int32
	var aE, aF, N, O, i, aG, P, p, aH, Q, aI, aJ, aK, R, aL, aM int32
	var S, aN, aO, aP, T, q, aQ, aR, r, aS, U, aT, V, aU, aV, aW int32
	var aX, g int32
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Y != 6 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Z != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = v + s
	m.StepsLeft = b - 1
	h = Fn4609(m, z&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	A = h + 16
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto m
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = ak + 1
	if B != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah&ai&512 | 22
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + al
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 262
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&64 != 0 {
		g = l1
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	D = an - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D == 0 {
		goto e
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
e:
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	g = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if E != 6 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ar&64 != 0 {
		c = l
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	c = l
f:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if at == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	aw = Fn4361(m, j)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = aw
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J == 0 {
		goto t
	}
	O = J + F
	m.StepsLeft = b - 1
	i = Fn4609(m, O&-8+24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	P = i + 16
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto u
	}
v:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = aH + 1
	if Q != 0 {
		goto w
	}
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aK
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aI&aJ&512 | 22
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aL&64 != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	S = aM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&64 != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto c
	}
	q = d
i:
	m.StepsLeft = b - 1
	Fn4610(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aS == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
j:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aW
	goto b
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + aa
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab&64 != 0 {
		goto y
	}
	u = 262
z:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	g = l1
	goto b
y:
	u = 6
	goto z
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ad&64 != 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
	x = 262
B:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if af&64 != 0 {
		g = l1
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ag - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		g = l1
		goto b
	}
	goto e
A:
	x = 6
	goto B
a:
	m.StepsLeft = b
	return 0
m:
	base.MemoryCopy(m, A, f+16, o)
	goto n
o:
	base.MemoryCopy(m, o+A, e+16, B)
	goto p
q:
	if E == 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	ap = Fn4361(m, k)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = ap
	goto f
C:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto D
r:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if au&64 != 0 {
		d = n
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
	d = n
	goto g
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + ay
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az&64 != 0 {
		goto E
	}
	H = 262
F:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aA&64 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aB - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		q = c
		goto i
	}
	goto c
E:
	H = 6
	goto F
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + aC
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD&64 != 0 {
		goto G
	}
	L = 262
H:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = L
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aE&64 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	N = aF - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		q = d
		goto i
	}
	goto c
G:
	L = 6
	goto H
u:
	base.MemoryCopy(m, P, c+16, p)
	goto v
w:
	base.MemoryCopy(m, P+p, d+16, Q)
	goto x
}
func Fn3378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, e, c, d, ap, r, aq, ar, y, z, as, at, A, au, B, o int32
	var av, C, aw, ax, ay, az, aA, aB, D, E, i, aC, s, p, j, aD int32
	var aE, F, aF, aG, G, t, H, aH, I, k, J, K, L, N, O, P int32
	var Q, R, S, aI, T, u, U, V, v, aJ, aK, W, X, aL, Y, aM int32
	var aN, aO, Z, aP, aa, aQ, aR, aS, ab, l, ac, aT, ad, aU, ae, aV int32
	var aW, af, aX, aY, aZ, a0, f, a1, ag, a2, ah, a3, ai, a4, aj, ak int32
	var a5, g, h, a6, n, a7, al, a8, a9, ba, bb, bc, am, w, bd, be int32
	var bf, bg, x, bh, an, q int32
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
	if r&2048 != 0 {
		goto j
	}
	y = r
k:
	z = *(*int32)(unsafe.Add(a, _consts[39]))
	if z|base.B2i32(y&536870912 == 0) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn2942(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[39]))
	A = at
m:
	if A == 0 {
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if au&64 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = B - 48
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	C = av - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(B-44)))
	if ax&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, o)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az&6 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
q:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ab != 0 {
		goto r
	}
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aX&8 != 0 {
		goto t
	}
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a0 == 0 {
		g = l0
		h = l1
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ah == 26 {
		goto w
	}
	aj = f
	ak = ah
x:
	if ak&-1008 != 0 {
		g = l0
		h = l1
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, aj)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = l0
	h = l1
b:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if a6&32 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	al = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a9&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, n)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
d:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if bb&4 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = c
A:
	bg = *(*int32)(unsafe.Add(a, _consts[39]))
	if bg != 0 {
		goto B
	}
	q = h + 28
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
g:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB == 2 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[120])) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	Z = *(*int32)(unsafe.Add(a, _consts[121]))
	if Z != 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aa = aP
E:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aR == 1 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[120])) = l0
	goto q
j:
	m.StepsLeft = b - 1
	Fn2940(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
		y = ar
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	A = z
	goto m
n:
	m.StepsLeft = b - 1
	Fn2636(m, o)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
o:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	goto p
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	D = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aC) < uint32(i) {
		goto H
	}
	if E&256 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + i*28
f:
	T = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(i) < uint32(T) {
		goto I
	}
J:
	v = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if v&1 != 0 {
		goto K
	}
	W = v
L:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int32)(unsafe.Add(a, _consts[120])) = c
	X = *(*int32)(unsafe.Add(a, _consts[123]))
	if X == 1426 {
		goto M
	}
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
H:
	if E&262144 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if aD&1 == 0 {
		goto N
	}
O:
	F = s << 4
	aF = *(*int32)(unsafe.Add(a, uint32(p)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+56))
	G = aF + aG
	if j == G {
		goto P
	}
	k = c + F
	J = 0
	K = j - s
Q:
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
	R = J | P
	S = K + 1
	if S != 0 {
		k = k - 16
		J = R
		K = S
		goto Q
	}
	if R&65280 == 0 {
		goto h
	}
R:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI | 524288
h:
	goto f
N:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + j*28
	goto O
P:
	t = c + F + 41
	H = j - s
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aH != 0 {
		goto R
	}
	I = H + 1
	if I != 0 {
		t = t - 16
		H = I
		goto S
	}
	goto h
I:
	u = i<<4 + c + 56
	U = i - T
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	V = U + 1
	if V != 0 {
		u = u + 16
		U = V
		goto T
	}
	goto J
K:
	aJ = *(*int32)(unsafe.Add(a, _consts[83]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+v)))
	W = aK
	goto L
M:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	q = aL | 1
	goto e
D:
	aa = Z
	goto E
F:
	m.StepsLeft = b - 1
	Fn2972(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto G
r:
	l = c + 48
	ac = ab
U:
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
	ae = aU - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
i:
	af = ac - 1
	if af != 0 {
		l = l + 16
		ac = af
		goto U
	}
	goto s
t:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn2980(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = l0
	h = l1
	goto b
w:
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
	goto x
y:
	m.StepsLeft = b - 1
	Fn2636(m, n)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
z:
	bc = 11252752
	am = *(*int32)(unsafe.Add(a, _consts[115]))
	w = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, _consts[112])) = bd
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, _consts[116])) = be
	*(*int32)(unsafe.Add(a, _consts[115])) = w
	m.StepsLeft = b - 1
	Fn4610(m, am)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto A
B:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	if bh == 149 {
		q = x
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = x
	an = 11253092
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	q = an
	goto e
}
func Fn3429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, g, ab, n, v, ac, F, ad, e, G, H, ae, o, af, ag, ah int32
	var w, ai, I, aj, J, ak, al, i, am, K, an, ao, x, ap, L, aq int32
	var c, ar, f, as, h, y, z, at, t, N, p, au, A, B, O, P int32
	var k, u, av, aw, Q, l, ax, ay, az, aA, q, C, aB, aC, aD, aE int32
	var aF, R, aG, aH, aI, aJ, r, aK, aL, aM, aN, aO, aP, s, aQ, aR int32
	var aS, aT, aU, aV, S, aW, T, aX, aY, j, U, aZ, a0, a1, a2, a3 int32
	var D, a4, V, a5, W, a6, a7, a8, X int32
	var a9, ba int64
	var d, Y, E, Z float64
	_, _ = aM, a1
	aa = m.G0
	g = aa - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ab
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ac&1 != 0 {
		goto k
	}
	if v != 10 {
		c = n
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	K = am - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K == 0 {
		goto l
	}
	x = i + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if ap == 0 {
		c = x
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
	c = x
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ar
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch as - 1 {
	case 0:
		goto n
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
	default:
	case 8:
		goto t
	case 9:
		goto u
	}
	m.StepsLeft = b - 1
	Fn3443(m, f)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aV == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aW - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if a4 == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn4336(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = a8 + 28
v:
	m.G0 = g + 32
	m.StepsLeft = b
	return X
k:
	if v == 12 {
		goto w
	}
	e = n
	G = v
x:
	if G&255 == 10 {
		goto y
	}
	m.StepsLeft = b - 1
	o = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 111669149698
	a9 = *(*int64)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = o
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if ai == 0 {
		c = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aj - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		c = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4336(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = e
	goto b
w:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	e = F
	G = ad
	goto x
y:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	goto z
a:
	m.StepsLeft = b
	return 0
l:
	ba = *(*int64)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ba
	m.StepsLeft = b - 1
	Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = g + 16
	goto b
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+aZ)))
	m.StepsLeft = b - 1
	a1 = Fn4467(m, a0, U, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	U = j
	goto h
t:
	m.StepsLeft = b - 1
	Fn2954(m, f)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	j = aT
	goto c
p:
	j = 1
	goto c
o:
	j = 0
	goto c
r:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto A
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto B
	}
	s = base.I32_trunc_sat_f64_s(d)
i:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(s)) != 0 {
		j = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn4346(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	j = s
	goto c
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	m.StepsLeft = b - 1
	aM = Fn4453(m, aL, r, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto f
n:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C&65280 != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	aE = *(*int32)(unsafe.Add(a, _consts[39]))
	if aE != 0 {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[84]))
	r = aJ
	goto e
u:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	f = az + 8
	goto m
q:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	j = ay
	goto c
s:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < y {
		r = h
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if y <= 47 {
		goto F
	}
G:
	t = h + 16
	N = g + 12
	p = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	A = base.B2i32(au == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(t+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		l = p
		goto d
	}
	O = z - A
	P = 10
	if base.B2i32(P < O)|base.B2i32(O == P)&base.B2i32(51 <= B) != 0 {
		l = p
		goto d
	}
	k = B - 48
	u = A + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	if z == u {
		goto I
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	Q = (aw - 48) & 255
	if 9 < uint32(Q) {
		l = p
		goto d
	}
	k = k*10 + Q
	u = u + 1
	goto H
F:
	if y != 45 {
		r = h
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((at-58)&255) < 246 {
		r = h
		goto e
	}
	goto G
J:
	if l == 0 {
		r = h
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = ax
	goto h
d:
	goto J
I:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if av == 45 {
		goto K
	}
	if k < 0 {
		l = p
		goto d
	}
L:
	l = 1
	goto d
K:
	if k-1 < 0 {
		l = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - k
	goto L
C:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
	goto D
E:
	if C&65280 == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	R = aF - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if R != 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
j:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = aI
	goto v
A:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	s = 0
	goto i
B:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), Y)), d)
	if base.F64_lt(E, float64(0)) != 0 {
		goto M
	}
	Z = E
N:
	s = base.I32_trunc_sat_f64_u(Z)
	goto i
M:
	Z = base.F64_add(base.F64_ceil(E), Y)
	goto N
}
func Fn3433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, g, Y, o, v, Z, E, aa, e, F, G, ab, p, ac, ad, ae int32
	var w, af, H, ag, I, ah, ai, i, aj, J, ak, al, x, am, K, an int32
	var c, ao, f, ap, h, y, z, aq, t, L, q, ar, A, B, N, O int32
	var k, u, as, at, P, l, au, av, aw, ax, r, C, ay, az, aA, aB int32
	var aC, Q, aD, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, aN, aO, n int32
	var aP, aQ, aR, aS, aT, aU, R, aV, S, aW, aX, j, T, aY, aZ, a0 int32
	var a1, a2, U int32
	var a3, a4 int64
	var d, V, D, W float64
	_, _ = aR, a0
	X = m.G0
	g = X - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + Y
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if Z&1 != 0 {
		goto j
	}
	if v != 10 {
		c = o
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	J = aj - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J == 0 {
		goto k
	}
	x = i + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if am == 0 {
		c = x
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = an + 1
	c = x
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ao
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch ap {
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
	default:
	case 9:
		goto t
	case 10:
		goto u
	}
	m.StepsLeft = b - 1
	Fn3443(m, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aU == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aV - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = a2 + 28
v:
	m.G0 = g + 32
	m.StepsLeft = b
	return U
j:
	if v == 12 {
		goto w
	}
	e = o
	F = v
x:
	if F&255 == 10 {
		goto y
	}
	m.StepsLeft = b - 1
	p = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 111669149698
	a3 = *(*int64)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = p
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if af == 0 {
		c = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ag - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		c = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4336(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = e
	goto b
w:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	e = E
	F = aa
	goto x
y:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
	goto z
a:
	m.StepsLeft = b
	return 0
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a4
	m.StepsLeft = b - 1
	Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = g + 16
	goto b
g:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	m.StepsLeft = b - 1
	a0 = Fn4467(m, aZ, T, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	T = j
	goto g
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	m.StepsLeft = b - 1
	aR = Fn4453(m, aQ, n, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[84]))
	n = aO
	goto d
t:
	m.StepsLeft = b - 1
	Fn2954(m, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	j = aM
	goto c
p:
	j = 1
	goto c
o:
	j = 0
	goto c
r:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto A
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto B
	}
	s = base.I32_trunc_sat_f64_s(d)
h:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(s)) != 0 {
		j = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn4346(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = s
	goto c
n:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C&65280 != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	aB = *(*int32)(unsafe.Add(a, _consts[39]))
	if aB != 0 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[84]))
	n = aG
	goto d
u:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aw + 8
	goto l
q:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	j = av
	goto c
s:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < y {
		n = h
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if y <= 47 {
		goto F
	}
G:
	t = h + 16
	L = g + 12
	q = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	A = base.B2i32(ar == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(t+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		l = q
		goto e
	}
	N = z - A
	O = 10
	if base.B2i32(O < N)|base.B2i32(N == O)&base.B2i32(51 <= B) != 0 {
		l = q
		goto e
	}
	k = B - 48
	u = A + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	if z == u {
		goto I
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	P = (at - 48) & 255
	if 9 < uint32(P) {
		l = q
		goto e
	}
	k = k*10 + P
	u = u + 1
	goto H
F:
	if y != 45 {
		n = h
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((aq-58)&255) < 246 {
		n = h
		goto d
	}
	goto G
J:
	if l == 0 {
		n = h
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = au
	goto g
e:
	goto J
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if as == 45 {
		goto K
	}
	if k < 0 {
		l = q
		goto e
	}
L:
	l = 1
	goto e
K:
	if k-1 < 0 {
		l = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - k
	goto L
C:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	goto D
E:
	if C&65280 == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = aC - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = aF
	goto v
A:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	s = 0
	goto h
B:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), V)), d)
	if base.F64_lt(D, float64(0)) != 0 {
		goto M
	}
	W = D
N:
	s = base.I32_trunc_sat_f64_u(W)
	goto h
M:
	W = base.F64_add(base.F64_ceil(D), V)
	goto N
}
func Fn3495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, l, az, O, P, Q, aA, R, aB, aC, aD, S, f, aE, aF, aG int32
	var i, aH, h, T, aI, j, aJ, aK, u, aL, v, aM, aN, c, U, V int32
	var aO, w, aP, aQ, W, X, x, Y, Z, aa, aR, n, aS, e, ab, aT int32
	var aU, o, p, aV, aW, y, aX, ac, z, A, B, ad, ae, af, C, ag int32
	var D, aY, E, F, ah, aZ, ai, G, aj, q, r, a0, ak, a1, a2, al int32
	var H, am, I, s, a3, a4, an, ao, a5, a6, a7, a8, a9, ba, d, bb int32
	var bc, bd, k, ap, be, bf, g, aq, ar, as, bg, J, at, bh, t, bi int32
	var au, bj, K, L, bk, av, bl, bm, N, bn, aw, bo, ax, bp, bq, br int32
	var bs, bt int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch az - 8 {
	case 0:
		S = l
		goto f
	default:
		R = l
	case 2:
		goto n
	}
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn2800(m, R, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 1
b:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = l0 + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bn == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	bo = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bo - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4336(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return br + 28
f:
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = aF + aG&-2
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aE != aH {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 16 <= h {
		an = h
		goto h
	}
	if 0 < h {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if n == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	if h != -1 {
		goto q
	}
	E = n
r:
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(F+(ah|aZ)<<2)))
	if ai == -1 {
		goto i
	}
	G = ai + F
	aj = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aj == e {
		I = G
		goto j
	}
	q = G
	r = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(a0 != ah) != 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak != a1 {
		goto k
	}
	m.StepsLeft = b - 1
	a2 = Fn6131(m, r+16, e+16, ak)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		I = q
		goto j
	}
k:
	al = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if al == -1 {
		goto i
	}
	H = al + F
	am = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if am != e {
		q = H
		r = am
		goto s
	}
	I = H
j:
	s = I
t:
	if s == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a4 - s - 2
	g = s
d:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aq&65280 == 0 {
		t = g
		goto l
	}
	if aq&255 == 10 {
		goto u
	}
	J = g
v:
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bh + 1
	t = J
l:
	bt = *(*int64)(unsafe.Add(a, uint32(t)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = l0 + bi
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(au))) = bt
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = 8
	Q = O + P
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if aA == P {
		S = Q
		goto f
	}
	R = Q
	goto o
a:
	m.StepsLeft = b
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = ap - 1
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	av = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if av&65280 == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	goto b
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	m.StepsLeft = b - 1
	d = m.T0[ba].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, a7, 0, i, l0+a8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != l0+bc {
		g = d
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bd != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if ap != 1 {
		goto w
	}
	bs = *(*int64)(unsafe.Add(a, uint32(k)+8))
	be = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	m.StepsLeft = b - 1
	Fn4605(m, k)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
h:
	ao = an + f
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if a5 != 0 {
		g = ao
		goto d
	}
	goto c
p:
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h&2 != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(T)))
		an = aR
		goto h
	}
	if h&8 == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(T)+36))
	j = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+44))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+56))
	u = (aJ+aK)<<4 + 48
	aL = *(*int32)(unsafe.Add(a, _consts[116]))
	v = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(aL-v) < uint32(u) {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = v + u
	c = v
	U = 2097928
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + aO
	w = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if w&1 != 0 {
		goto z
	}
	W = w
A:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int32)(unsafe.Add(a, _consts[120])) = c
	X = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if X != 0 {
		goto B
	}
C:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	m.StepsLeft = b
	return aa | 1
x:
	m.StepsLeft = b - 1
	aM = Fn2920(m, u)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = aM
	U = 2360072
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, _consts[83]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+w)))
	W = aQ
	goto A
B:
	x = c + 56
	Y = X
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	Z = Y - 1
	if Z != 0 {
		x = x + 16
		Y = Z
		goto D
	}
	goto C
q:
	ab = -2 - h
	aT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(aT*24) <= uint32(ab) {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = aU + ab
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == e {
		g = o
		goto d
	}
	if p == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aV != aW {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != aX {
		goto e
	}
	ac = 16
	z = 0
	if y == z {
		D = z
		goto m
	}
	A = p + ac
	B = e + ac
	ad = y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ae == af {
		goto F
	}
	D = ae - af
m:
	if D == 0 {
		g = o
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = -1
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = aY
	goto r
F:
	C = 1
	ag = ad - C
	if ag != 0 {
		A = A + C
		B = B + C
		ad = ag
		goto E
	}
	D = z
	goto m
i:
	s = 0
	goto t
u:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = ar + 8
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+17)))
	if bg == 0 {
		t = as
		goto l
	}
	J = as
	goto v
}
func Fn3667(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, ae, af, k, ag, z, ah, h, i, ai, A, aj, ak, l, al int32
	var B, am, C, an, ao, ap, n, aq, D, ar, E, as, at, g, au, F int32
	var av, aw, o, ax, G, ay, H, az, aA, aB, p, aC, I, aD, J, aE int32
	var aF, q, aG, K, aH, aI, aJ, d, L, aK, aL, aM, e, aN, aO, aP int32
	var aQ, aR, aS, r, aT, N, aU, O, aV, aW, aX, P, aY, s, aZ, Q int32
	var a0, R, a1, a2, t, a3, a4, S, a5, a6, u, a7, T, a8, U, a9 int32
	var ba, v, bb, bc, V, bd, be, bf, W, w, j, bg, X, bh, bi, Y int32
	var Z, aa, x, bj, y, bk, bl, f, ab, bm, bn, ac int32
	ad = m.G0
	c = ad - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch ag - 6 {
	case 0:
		h = k
		goto d
	default:
	case 4:
		goto l
	}
m:
	A = 0
	m.StepsLeft = b - 1
	Fn4551(m, A, 8472805, A)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if al == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	C = am - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aq == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ar - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = bn
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return ac
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+60))
	m.StepsLeft = b - 1
	e = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c+12, aK, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == d {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ + Q
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	R = a0 - Q
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2636(m, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
f:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a2 != 2 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if t&1 != 0 {
		goto p
	}
	S = t
q:
	if S != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2975(m, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a7 == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bb&16 == 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	V = bc - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	if V == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	W = L
	w = 0
u:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	X = j + bg + 3
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bh != 1 {
		goto v
	}
	aa = X
w:
	x = aa << 4
	bj = *(*int32)(unsafe.Add(a, _consts[116]))
	y = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(bj-y) < uint32(x) {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = y + x
	f = y
	ab = w
y:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	ac = l1 + 28
	goto n
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	goto c
A:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	K = aG - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K == 0 {
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aI + 1
	goto c
i:
	m.StepsLeft = b - 1
	Fn3663(m, F, h)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ax == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ay - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aC == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aD - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
C:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if au == 8 {
		goto A
	}
	F = g + 8
	goto i
d:
	i = l0 + ae
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch ai - 8 {
	case 0:
		goto z
	default:
		F = i
		goto i
	case 2:
		goto C
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if ah != 6 {
		goto m
	}
	h = z + 8
	goto d
a:
	m.StepsLeft = b
	return 0
B:
	m.StepsLeft = b - 1
	Fn4605(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
o:
	aO = *(*int32)(unsafe.Add(a, _consts[39]))
	if aO == 0 {
		goto D
	}
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aT == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aU - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
k:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	P = aX - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
D:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn2950(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto E
p:
	a3 = *(*int32)(unsafe.Add(a, _consts[83]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+t)))
	S = a4
	goto q
r:
	W = v
	w = 2097928
	goto u
s:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2636(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[39]))
	if bf != 0 {
		goto b
	}
	goto t
v:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(Y) < uint32(j) {
		goto F
	}
	Z = j
G:
	aa = bi + X - Z
	goto w
F:
	Z = Y
	goto G
x:
	m.StepsLeft = b - 1
	bk = Fn2920(m, x)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	f = bk
	ab = w | 262144
	goto y
}
func Fn3694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, o, ax, y, r, ay, f, j, az, d, z, A, aA, s, P, p int32
	var aB, B, C, Q, R, k, t, aC, aD, S, l, aE, T, q, aF, aG int32
	var aH, U, aI, V, aJ, W, X, u, aK, aL, D, aM, aN, aO, aP, Y int32
	var aQ, aR, E, F, aS, Z, G, aa, v, w, aT, ab, aU, aV, ac, H int32
	var ad, I, ae, h, af, aW, J, ag, aX, aY, n, aZ, K, a0, ah, a1 int32
	var ai, a2, a3, aj, a4, ak, al, a5, am, a6, e, a7, a8, a9, an, ao int32
	var L, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, g, i, bq, N, br, ap, bs, aq, bt, bu, bv, bw, ar, bx, as int32
	var at, by, au, bz, x, bA, bB, c int32
	var O, bC, av float64
	_ = aQ
	aw = m.G0
	o = aw - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + ax
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ay == 7 {
		goto s
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bl&1 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bo = Fn3693(m, r, y, l0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	i = bo
f:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if br == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bs - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4336(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
m:
	bv = *(*int32)(unsafe.Add(a, _consts[39]))
	if bv != 0 {
		goto u
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 18 {
		goto v
	}
	if i != 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	by = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if by == 1 {
		x = at
		goto g
	}
	c = at
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	bA = Fn2986(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	c = bA
	goto a
c:
	i = g ^ 1
	goto f
e:
	g = 1
	goto c
s:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	j = y
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch az - 4 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	case 6:
		goto A
	}
	m.StepsLeft = b - 1
	aN = Fn3691(m, f, j, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[39]))
	if aP == 0 {
		h = aN
		goto i
	}
	i = 0
	goto f
i:
	af = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aW&af == 0 {
		goto B
	}
	if h == 0 {
		i = af
		goto f
	}
	e = h
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch a7 - 3 {
	case 0:
		goto e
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
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y == 0 {
		goto L
	}
	E = Y
M:
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(F+(aS|E)<<2)))
	if Z == -1 {
		goto n
	}
	G = Z + F
	aa = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aa == d {
		I = G
		goto o
	}
	v = G
	w = aa
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(aT != E) != 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab != aU {
		goto p
	}
	m.StepsLeft = b - 1
	aV = Fn6131(m, w+16, d+16, ab)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		I = v
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ac == -1 {
		goto n
	}
	H = ac + F
	ad = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ad != d {
		v = H
		w = ad
		goto N
	}
	I = H
o:
	ae = I
O:
	h = ae
	goto i
A:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	j = aM + 8
	goto x
q:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aF&4 != 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = V + (aJ|q)<<2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == -1 {
		goto j
	}
	u = X + V
	aK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if q == aK {
		goto R
	}
S:
	W = u + 12
	goto Q
y:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	q = T
	goto q
z:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < z {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z <= 47 {
		goto T
	}
U:
	s = d + 16
	P = o + 12
	p = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	B = base.B2i32(aB == 45)
	C = int32(*(*int8)(unsafe.Add(a, uint32(s+B))))
	if base.B2i32(C == 48)&base.B2i32(2 <= uint32(A)) != 0 {
		l = p
		goto d
	}
	Q = A - B
	R = 10
	if base.B2i32(R < Q)|base.B2i32(Q == R)&base.B2i32(51 <= C) != 0 {
		l = p
		goto d
	}
	k = C - 48
	t = B + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = k
	if A == t {
		goto W
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	S = (aD - 48) & 255
	if 9 < uint32(S) {
		l = p
		goto d
	}
	k = k*10 + S
	t = t + 1
	goto V
T:
	if z != 45 {
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aA-58)&255) < 246 {
		goto h
	}
	goto U
X:
	if l == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = aE
	goto q
d:
	goto X
W:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aC == 45 {
		goto Y
	}
	if k < 0 {
		l = p
		goto d
	}
Z:
	l = 1
	goto d
Y:
	if k-1 < 0 {
		l = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - k
	goto Z
aa:
	h = D
	goto i
k:
	goto aa
j:
	D = 0
	goto k
P:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aG) <= uint32(q) {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = aH + q<<4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aI != 0 {
		D = U
		goto k
	}
	goto j
R:
	aL = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aL == 0 {
		D = u
		goto k
	}
	goto S
b:
	m.StepsLeft = b
	return 0
L:
	m.StepsLeft = b - 1
	aQ = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = aR
	goto M
n:
	ae = 0
	goto O
B:
	J = 0
	if h == J {
		n = J
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ag) < 2 {
		n = J
		goto l
	}
	if ag != 10 {
		n = 1
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+16)))
	n = base.B2i32(aY != 1)
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if a0 == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4336(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
r:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj != 18 {
		goto ab
	}
	if n != 0 {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if a5 != 1 {
		c = al
		goto a
	}
	x = al
	goto g
ad:
	if n == 0 {
		goto ae
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if a6 == 1 {
		x = am
		goto g
	}
	c = am
	goto a
ab:
	if aj == 34 {
		goto ad
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto af
	}
	ak = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = ak
	c = l1 + 28
	goto a
af:
	ak = 3
	goto ag
ac:
	c = l1 + 56
	goto a
ae:
	c = l1 + 56
	goto a
J:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bk + 8
	goto C
I:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	g = base.B2i32(bj != 0)
	goto c
H:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if bf == 50 {
		goto e
	}
	m.StepsLeft = b - 1
	bg = Fn4376(m, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	g = bg
	goto c
G:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	g = base.B2i32(bc != 0)
	goto c
F:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if 1 < uint32(ao) {
		goto e
	}
	L = 0
	if ao == L {
		g = L
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if ba == 48 {
		g = L
		goto c
	}
	goto e
E:
	O = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(O, O) != 0 {
		goto ah
	}
	av = O
ai:
	if base.F64_ne(av, float64(0)) != 0 {
		goto e
	}
	goto K
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(a8 != 0)
	goto c
ah:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	bC = *(*float64)(unsafe.Add(a, uint32(e)))
	av = bC
	goto ai
t:
	m.StepsLeft = b - 1
	bm = Fn3692(m, r, y, l0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	i = bm
	goto f
u:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bw
	goto a
aj:
	if i == 0 {
		goto ak
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bz != 1 {
		c = au
		goto a
	}
	x = au
	goto g
v:
	if ar == 34 {
		goto aj
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto al
	}
	as = 2
am:
	*(*int32)(unsafe.Add(a, uint32(l0+bx)+8)) = as
	c = l1 + 28
	goto a
al:
	as = 3
	goto am
w:
	c = l1 + 56
	goto a
ak:
	c = l1 + 56
	goto a
}
func Fn3700(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, o, aB, y, aC, r, aD, Q, R, aE, z, aF, aG, aH, aI, aJ int32
	var S, f, j, aK, d, A, B, aL, s, T, p, aM, C, D, U, V int32
	var k, t, aN, aO, W, l, aP, X, q, aQ, aR, aS, Y, aT, Z, aU int32
	var aa, ab, u, aV, aW, E, aX, aY, aZ, a0, ac, a1, a2, F, G, a3 int32
	var ad, H, ae, v, w, a4, af, a5, a6, ag, I, ah, J, ai, h, aj int32
	var a7, K, ak, a8, a9, n, ba, L, bb, al, bc, am, bd, be, an, bf int32
	var ao, ap, bg, aq, bh, e, bi, bj, bk, ar, as, N, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, g, i, bw, O, bx, at, by, au, bz int32
	var bA, bB, bC, av, bD, aw, ax, bE, ay, bF, x, bG, bH, c int32
	var P, bI, az float64
	_ = a1
	aA = m.G0
	o = aA - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch aD - 7 {
	case 0:
		S = r
		goto m
	default:
		z = r
	case 3:
		goto t
	}
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aF&1 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aI = Fn3693(m, z, y, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	i = aI
f:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if bx == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	au = by - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4336(m, bz)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
n:
	bB = *(*int32)(unsafe.Add(a, _consts[39]))
	if bB != 0 {
		goto w
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av != 18 {
		goto x
	}
	if i != 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bE == 1 {
		x = ax
		goto g
	}
	c = ax
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	bG = Fn2986(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	c = bG
	goto a
m:
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	j = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch aK - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	m.StepsLeft = b - 1
	aY = Fn3691(m, f, j, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[39]))
	if a0 == 0 {
		h = aY
		goto i
	}
	i = 0
	goto f
t:
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = Q + 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if aE == 7 {
		S = R
		goto m
	}
	z = R
	goto u
v:
	m.StepsLeft = b - 1
	aG = Fn3692(m, z, y, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		i = aG
		goto f
	}
b:
	m.StepsLeft = b
	return 0
i:
	aj = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a7&aj == 0 {
		goto D
	}
	if h == 0 {
		i = aj
		goto f
	}
	e = h
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch bi - 3 {
	case 0:
		goto e
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	default:
	}
M:
	g = 0
c:
	i = g ^ 1
	goto f
h:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac == 0 {
		goto N
	}
	F = ac
O:
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G+(a3|F)<<2)))
	if ad == -1 {
		goto o
	}
	H = ad + G
	ae = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ae == d {
		J = H
		goto p
	}
	v = H
	w = ae
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(a4 != F) != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af != a5 {
		goto q
	}
	m.StepsLeft = b - 1
	a6 = Fn6131(m, w+16, d+16, af)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		J = v
		goto p
	}
q:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ag == -1 {
		goto o
	}
	I = ag + G
	ah = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ah != d {
		v = I
		w = ah
		goto P
	}
	J = I
p:
	ai = J
Q:
	h = ai
	goto i
C:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	j = aX + 8
	goto z
r:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aQ&4 != 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = Z + (aU|q)<<2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == -1 {
		goto j
	}
	u = ab + Z
	aV = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if q == aV {
		goto T
	}
U:
	aa = u + 12
	goto S
A:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	q = X
	goto r
B:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < A {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A <= 47 {
		goto V
	}
W:
	s = d + 16
	T = o + 12
	p = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = base.B2i32(aM == 45)
	D = int32(*(*int8)(unsafe.Add(a, uint32(s+C))))
	if base.B2i32(D == 48)&base.B2i32(2 <= uint32(B)) != 0 {
		l = p
		goto d
	}
	U = B - C
	V = 10
	if base.B2i32(V < U)|base.B2i32(U == V)&base.B2i32(51 <= D) != 0 {
		l = p
		goto d
	}
	k = D - 48
	t = C + 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	if B == t {
		goto Y
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	W = (aO - 48) & 255
	if 9 < uint32(W) {
		l = p
		goto d
	}
	k = k*10 + W
	t = t + 1
	goto X
V:
	if A != 45 {
		goto h
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aL-58)&255) < 246 {
		goto h
	}
	goto W
Z:
	if l == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = aP
	goto r
d:
	goto Z
Y:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aN == 45 {
		goto aa
	}
	if k < 0 {
		l = p
		goto d
	}
ab:
	l = 1
	goto d
aa:
	if k-1 < 0 {
		l = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0 - k
	goto ab
ac:
	h = E
	goto i
k:
	goto ac
j:
	E = 0
	goto k
R:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aR) <= uint32(q) {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = aS + q<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aT != 0 {
		E = Y
		goto k
	}
	goto j
T:
	aW = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aW == 0 {
		E = u
		goto k
	}
	goto U
N:
	m.StepsLeft = b - 1
	a1 = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = a2
	goto O
o:
	ai = 0
	goto Q
D:
	K = 0
	if h == K {
		n = K
		goto l
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ak) < 2 {
		n = K
		goto l
	}
	if ak != 10 {
		n = 1
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+16)))
	n = base.B2i32(a9 != 1)
l:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if bb == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bc - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4336(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an != 18 {
		goto ad
	}
	if n != 0 {
		goto ae
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bg != 1 {
		c = ap
		goto a
	}
	x = ap
	goto g
af:
	if n == 0 {
		goto ag
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bh == 1 {
		x = aq
		goto g
	}
	c = aq
	goto a
ad:
	if an == 34 {
		goto af
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto ah
	}
	ao = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+bf)+8)) = ao
	c = l1 + 28
	goto a
ah:
	ao = 3
	goto ai
ae:
	c = l1 + 56
	goto a
ag:
	c = l1 + 56
	goto a
aj:
	g = 1
	goto c
e:
	goto aj
L:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bv + 8
	goto E
K:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	g = base.B2i32(bu != 0)
	goto c
J:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if bq == 50 {
		goto e
	}
	m.StepsLeft = b - 1
	br = Fn4376(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	g = br
	goto c
I:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	g = base.B2i32(bn != 0)
	goto c
H:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if 1 < uint32(as) {
		goto e
	}
	N = 0
	if as == N {
		g = N
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	if bl == 48 {
		g = N
		goto c
	}
	goto e
G:
	P = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(P, P) != 0 {
		goto ak
	}
	az = P
al:
	if base.F64_ne(az, float64(0)) != 0 {
		goto e
	}
	goto M
F:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(bj != 0)
	goto c
ak:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bI = *(*float64)(unsafe.Add(a, uint32(e)))
	az = bI
	goto al
w:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bC
	goto a
am:
	if i == 0 {
		goto an
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bF != 1 {
		c = ay
		goto a
	}
	x = ay
	goto g
x:
	if av == 34 {
		goto am
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto ao
	}
	aw = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(l0+bD)+8)) = aw
	c = l1 + 28
	goto a
ao:
	aw = 3
	goto ap
y:
	c = l1 + 56
	goto a
an:
	c = l1 + 56
	goto a
}
func Fn3736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, l, v, w, x, V, W, c, p, y, X, d, z, A, Y, f int32
	var Z, aa, B, i, C, ab, D, ac, h, ad, E, ae, af, ag, ah, q int32
	var ai, aj, ak, r, al, am, an, ao, ap, aq, ar, as, F, at, g, au int32
	var av, G, j, H, aw, I, ax, s, k, J, ay, az, aA, K, aB, aC int32
	var aD, aE, n, aF, aG, L, aH, aI, aJ, aK, N, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, O, aT, P, Q, aU, R, t, aV, aW, aX, aY, S, o int32
	var aZ, a0, a1, a2, T, a3, u, a4, a5, a6, e int32
	var a7, a8, a9, ba int64
	_ = ao
	U = m.G0
	l = U - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x == 0 {
		goto j
	}
	c = w
	p = x
k:
	if p&255 == 10 {
		goto l
	}
	d = c
	z = p
m:
	switch z&255 - 7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P == 10 {
		goto p
	}
	R = d
	t = P
q:
	switch t {
	case 0:
		S = 8464064
		goto e
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	aY = Fn2802(m, t)
	a = m.M
	b = m.StepsLeft
	o = aY
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8457563, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a0)+8)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+12)) = -1
	a2 = *(*int32)(unsafe.Add(a, _consts[39]))
	if a2 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if a3 != 1 {
		e = T
		goto b
	}
	u = T
f:
	m.StepsLeft = b - 1
	a4 = Fn2986(m, l0, u)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = a4
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return e
j:
	m.StepsLeft = b - 1
	Fn2963(m, v, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		W = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
		c = 11252440
		p = W
		goto k
	}
a:
	m.StepsLeft = b
	return 0
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = a6
	goto b
o:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(r)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+252))
	if am == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aQ = Fn3471(m, d, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[39]))
	if aS != 0 {
		goto c
	}
	if aQ != 0 {
		goto v
	}
	e = l1 + 28
	goto b
n:
	if c != d {
		goto w
	}
	m.StepsLeft = b - 1
	f = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	a7 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a7
	B = f
	i = f + 8
	C = 2
x:
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	a8 = *(*int64)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(D))) = a8
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ad) < 2 {
		goto y
	}
	m.StepsLeft = b - 1
	E = Fn4449(m, h)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if af&64 != 0 {
		q = E
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	q = ah
g:
	m.StepsLeft = b - 1
	ai = Fn4445(m, q, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+12)) = ai
	e = l1 + 28
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	d = y + 8
	z = X
	goto m
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	B = A
	i = d
	C = Y + 1
	goto x
y:
	q = h
	goto g
u:
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(an) < 1073741824 {
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn75(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[39]))
	if aq == 0 {
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar&6 == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	goto c
h:
	if c != d {
		goto z
	}
	m.StepsLeft = b - 1
	g = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a9
	G = g
	j = g + 8
	H = 2
A:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	ba = *(*int64)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(I))) = ba
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if k == 0 {
		n = s
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(J) < 2 {
		n = s
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ay&64 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J - 1
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+24))
	K = aA
C:
	m.StepsLeft = b - 1
	aB = Fn4449(m, K)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = aB
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	n = aE
i:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	m.StepsLeft = b - 1
	L = m.T0[aG].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if aI == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aM = Fn4445(m, L, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+12)) = aM
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aP + 28
	goto b
z:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	G = F
	j = d
	H = at + 1
	goto A
B:
	K = k
	goto C
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+12)) = -1
	aK = *(*int32)(unsafe.Add(a, _consts[39]))
	if aK != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aL == 1 {
		u = N
		goto f
	}
	e = N
	goto b
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aT == 1 {
		u = O
		goto f
	}
	e = O
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	t = aU
	goto q
e:
	o = S
	goto d
s:
	S = 8477836
	goto e
r:
	o = 8481809
	goto d
t:
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	o = aX + 16
	goto d
}
func Fn3893(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, w, n, aa, ab, o, ac, k, ad, x, y, ae, p, c, af, z int32
	var d, ag, e, ah, l, ai, j, q, aj, ak, r, A, al, am, f, s int32
	var an, B, ao, ap, aq, t, ar, C, as, D, at, au, E, av, g, aw int32
	var F, ax, G, ay, H, az, I, J, aA, K, aB, aC, h, aD, L, aE int32
	var N, aF, O, aG, P, Q, aH, aI, aJ, aK, u, aL, R, aM, S, aN int32
	var aO, aP, i, aQ, T, aR, U, aS, V, aT, W, X, aU, v, aV, Y int32
	var aW, aX int32
	var aY int64
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if n&1 != 0 {
		goto i
	}
	o = n
j:
	if o != 0 {
		p = o
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+72))
	m.StepsLeft = b - 1
	k = Fn4449(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if y&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = k
	p = k
h:
	c = l0 + Z
	af = *(*int32)(unsafe.Add(a, uint32(p)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = af + z&-8
	if z&1 != 0 {
		goto l
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aP == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	T = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if U == 26 {
		goto n
	}
	W = i
	X = U
o:
	if X&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, W)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if Y&65280 == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aX + 28
i:
	aa = *(*int32)(unsafe.Add(a, _consts[83]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+n)))
	o = ab
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	ae = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(ae+y))) = k
	p = k
	goto h
l:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ag != 10 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aC == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	L = aD - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N == 26 {
		goto r
	}
	P = h
	Q = N
s:
	if Q&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4321(m, P)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aJ&6 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aL == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aM - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if l == 0 {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l&6 != 0 {
		goto u
	}
	if l == 1 {
		f = j
		goto c
	}
	r = l0 + j
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if A != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3447(m, j, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = 11252440
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	if B&65280 != 0 {
		goto w
	}
x:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ap&6 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ar == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	D = as - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if av == E {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	F = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F == 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G == 26 {
		goto z
	}
	I = g
	J = G
A:
	if J&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4321(m, I)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto b
t:
	aY = *(*int64)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aY
	goto f
u:
	if l == 2 {
		goto B
	}
	q = l0 + j
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aj != 10 {
		f = q
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	f = ak + 8
	goto c
B:
	f = l0 + j
	goto c
C:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	f = am + 8
	goto c
v:
	if A == 10 {
		goto C
	}
	f = r
	goto c
w:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
	goto x
y:
	m.StepsLeft = b - 1
	Fn4336(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto g
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if ay&2 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	J = az
	goto A
q:
	m.StepsLeft = b - 1
	Fn4336(m, h)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto e
r:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if aF&2 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = O
	Q = aG
	goto s
m:
	m.StepsLeft = b - 1
	Fn4336(m, i)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto d
n:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if aS&2 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = V
	X = aT
	goto o
}
func Fn3903(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, h, aA, d, aB, f, t, g, J, aC, aD, u, v, aE, K, w int32
	var L, k, l, aF, N, aG, aH, O, x, P, y, n, aI, Q, aJ, R int32
	var aK, aL, S, aM, T, U, aN, V, aO, aP, o, aQ, aR, aS, W, aT int32
	var X, aU, Y, Z, p, aV, aW, i, aa, aX, ab, ac, aY, ad, aZ, j int32
	var z, ae, a0, af, A, ag, q, r, a1, ah, a2, a3, ai, B, aj, C int32
	var s, ak, a4, al, am, a5, an, a6, a7, ao, D, E, F, a8, ap, a9 int32
	var aq, ba, bb, bc, G, bd, ar, be, as, bf, bg, bh, at, au, bi, bj int32
	var H, bk, I, bl, av, bm, aw, bn, bo, bp, ax, ay, bq, br, bs, e int32
	var bt, bu, c int32
	_ = aC
	az = m.G0
	h = az - 16
	m.G0 = h
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + aB
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t == 6 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aP != 0 {
		goto s
	}
	if uint32(t) <= 2 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = ao
	E = a7 * 24
	F = ao + 20
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if a8 == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if a9&64 != 0 {
		goto v
	}
	aq = 262
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	m.StepsLeft = b - 1
	ba = Fn4392(m, f, h)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	if ba != 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = l0 + bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bd == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = be - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn4336(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
h:
	bh = *(*int32)(unsafe.Add(a, _consts[39]))
	if bh != 0 {
		goto i
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at == 18 {
		goto x
	}
	if at == 34 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bj)+8)) = 3
	c = l1 + 28
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	bt = Fn2986(m, l0, e)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	c = bt
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if J == 0 {
		goto z
	}
	u = J
A:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(v+(aE|u)<<2)))
	if K == -1 {
		goto j
	}
	w = K + v
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if L == g {
		y = w
		goto k
	}
	k = w
	l = L
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aF != u) != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if N != aG {
		goto l
	}
	m.StepsLeft = b - 1
	aH = Fn6131(m, l+16, g+16, N)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		y = k
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O == -1 {
		goto j
	}
	x = O + v
	P = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if P != g {
		k = x
		l = P
		goto B
	}
	y = x
k:
	n = y
C:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aI == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4610(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S != 18 {
		goto D
	}
	if n != 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aN != 1 {
		c = U
		goto a
	}
	e = U
	goto b
z:
	m.StepsLeft = b - 1
	aC = Fn4509(m, g)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = aD
	goto A
j:
	n = 0
	goto C
c:
	m.StepsLeft = b
	return 0
F:
	if n == 0 {
		goto G
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aO == 1 {
		e = V
		goto b
	}
	c = V
	goto a
D:
	if S == 34 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto H
	}
	T = 2
I:
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = T
	c = l1 + 28
	goto a
H:
	T = 3
	goto I
E:
	c = l1 + 56
	goto a
G:
	c = l1 + 56
	goto a
i:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bs
	goto a
f:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = l0 + bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if bl == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bm - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4336(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
n:
	bp = *(*int32)(unsafe.Add(a, _consts[39]))
	if bp != 0 {
		goto i
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax != 18 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bq == 1 {
		e = ay
		goto b
	}
	c = ay
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto f
s:
	if t != 4 {
		goto K
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ&4 != 0 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = X + (aU|o)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == -1 {
		goto d
	}
	p = Z + X
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aV {
		goto N
	}
O:
	Y = p + 12
	goto M
P:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa != 18 {
		goto Q
	}
	if i != 0 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aY == 1 {
		e = ac
		goto b
	}
	c = ac
	goto a
e:
	goto P
d:
	i = 0
	goto e
L:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aR) <= uint32(o) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = aS + o<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aT != 0 {
		i = W
		goto e
	}
	goto d
N:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aW == 0 {
		i = p
		goto e
	}
	goto O
S:
	if i == 0 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aZ == 1 {
		e = ad
		goto b
	}
	c = ad
	goto a
Q:
	if aa == 34 {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto U
	}
	ab = 2
V:
	*(*int32)(unsafe.Add(a, uint32(l0+aX)+8)) = ab
	c = l1 + 28
	goto a
U:
	ab = 3
	goto V
R:
	c = l1 + 56
	goto a
T:
	c = l1 + 56
	goto a
t:
	j = *(*int32)(unsafe.Add(a, _consts[84]))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(z+(ae|a0)<<2)))
	if af == -1 {
		goto o
	}
	A = af + z
	ag = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ag == j {
		C = A
		goto p
	}
	q = A
	r = ag
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(a1 != ae) != 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ah != a2 {
		goto q
	}
	m.StepsLeft = b - 1
	a3 = Fn6131(m, r+16, j+16, ah)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		C = q
		goto p
	}
q:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ai == -1 {
		goto o
	}
	B = ai + z
	aj = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aj != j {
		q = B
		r = aj
		goto W
	}
	C = B
p:
	s = C
X:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak != 18 {
		goto Y
	}
	if s != 0 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if a5 == 1 {
		e = am
		goto b
	}
	c = am
	goto a
o:
	s = 0
	goto X
aa:
	if s == 0 {
		goto ab
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if a6 == 1 {
		e = an
		goto b
	}
	c = an
	goto a
Y:
	if ak == 34 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto ac
	}
	al = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = al
	c = l1 + 28
	goto a
ac:
	al = 3
	goto ad
Z:
	c = l1 + 56
	goto a
ab:
	c = l1 + 56
	goto a
x:
	c = l1 + 56
	goto a
g:
	H = 24
	D = D + H
	E = E - H
	F = F + H
	goto u
v:
	aq = 6
	goto w
y:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bi == 1 {
		e = au
		goto b
	}
	c = au
	goto a
ae:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+br)+8)) = 2
	c = l1 + 28
	goto a
J:
	if ax != 34 {
		goto ae
	}
	c = l1 + 56
	goto a
}
func Fn3957(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, V, A, f, i, l, W, X, n, B, Y, Z, c, g, j, o int32
	var aa, ab, p, C, ac, ad, d, h, k, q, ae, af, r, D, ag, ah int32
	var e, ai, aj, ak, s, al, E, am, F, an, ao, ap, aq, t, ar, G int32
	var as, H, at, au, av, aw, u, ax, I, ay, J, az, aA, aB, aC, K int32
	var L, v, aD, aE, N, aF, O, aG, aH, aI, aJ, aK, aL, aM, aN, w int32
	var aO, P, aP, Q, aQ, aR, aS, aT, aU, aV, x, aW, R, aX, S, aY int32
	var aZ, a0, a1, a2, a3, y, a4, T, a5, U, a6, a7, a8 int32
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + V
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto k
	}
	if i != 8 {
		goto l
	}
	n = l0 + f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if B != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3447(m, f, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = 11252440
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 != 0 {
		goto n
	}
	if j != 8 {
		goto o
	}
	p = l0 + g
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3447(m, g, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = 11252440
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 != 0 {
		goto q
	}
	if k != 8 {
		goto r
	}
	r = l0 + h
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if D != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn2963(m, h, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = 11252440
d:
	ai = *(*int32)(unsafe.Add(a, _consts[39]))
	if ai != 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, _consts[125]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(aC+K<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if v&1 != 0 {
		goto u
	}
	N = v
v:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aF == 1 {
		goto w
	}
	O = 11164416
x:
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	aH = *(*int32)(unsafe.Add(a, uint32(N+aG<<2)))
	if aH != 3 {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[126]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+K<<2)))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32))(m, A, c, d, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
z:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aM&6 == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aO == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aP - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4336(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
e:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aS&6 != 0 {
		goto A
	}
B:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aU&6 == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aW == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aX - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4336(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a0&6 != 0 {
		goto C
	}
D:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if a2&6 == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if a4 == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4336(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a8 + 56
k:
	if i == 2 {
		goto E
	}
	l = l0 + f
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if W != 10 {
		c = l
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	c = X + 8
	goto b
E:
	c = l0 + f
	goto b
l:
	if i != 1 {
		c = z
		goto b
	}
	c = f
	goto b
m:
	if B != 10 {
		c = n
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	c = Y + 8
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	if j == 2 {
		goto F
	}
	o = l0 + g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aa != 10 {
		d = o
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	d = ab + 8
	goto c
F:
	d = l0 + g
	goto c
o:
	if j != 1 {
		d = z
		goto c
	}
	d = g
	goto c
p:
	if C != 10 {
		d = p
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	d = ac + 8
	goto c
q:
	if k == 2 {
		goto G
	}
	q = l0 + h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ae != 10 {
		e = q
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	e = af + 8
	goto d
G:
	e = l0 + h
	goto d
r:
	if k != 1 {
		e = 0
		goto d
	}
	e = h
	goto d
s:
	if D != 10 {
		e = r
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	e = ag + 8
	goto d
t:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aj&6 == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if al == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ap&6 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ar == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	H = as - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if av&6 == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ax == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aB
u:
	aD = *(*int32)(unsafe.Add(a, _consts[83]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+v)))
	N = aE
	goto v
w:
	O = 11164420
	goto x
y:
	m.StepsLeft = b - 1
	Fn2936(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto z
A:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
	goto B
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
	goto D
}
func Fn4115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, am, an, t, ao, E, f, F, ap, G, h, aq, H, I, J, ar int32
	var K, l, L, as, at, au, av, aw, c, N, O, ax, ay, u, v, az int32
	var P, w, Q, n, o, aA, R, aB, aC, S, x, T, y, z, aD, aE int32
	var U, aF, p, A, B, V, W, aG, C, aH, aI, X, aJ, q, aK, aL int32
	var aM, aN, aO, D, aP, aQ, Y, e, aR, aS, aT, Z, aU, aa, i, ab int32
	var ac, aV, aW, aX, ad, ae, af, aY, ag, aZ, a0, ah, a1, a2, a3, a4 int32
	var ai, a5, a6, j, k, a7, aj, a8, a9, ba, g, bb, bc, bd, r, be int32
	var bf, bg, bh, ak, bi, bj, bk, bl, bm, bn, al, bo, bp, d, bq int32
	var br int64
	_, _, _, _ = ax, aK, bb, bk
	s = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if am&32 == s {
		f = s
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[127]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(an) <= uint32(int32(uint32(t-1)>>2)) {
		f = s
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[83]))
	E = *(*int32)(unsafe.Add(a, uint32(t+ao)))
	if E != 0 {
		d = E
		goto b
	}
	f = t
h:
	if l1 != 0 {
		c = l1
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto j
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ap == 92 {
		goto o
	}
	m.StepsLeft = b - 1
	av = Fn4417(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = av
i:
	N = *(*int32)(unsafe.Add(a, _consts[128]))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto p
	}
	u = O
q:
	v = *(*int32)(unsafe.Add(a, uint32(N)+16))
	az = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(v+(az|u)<<2)))
	if P == -1 {
		goto k
	}
	w = P + v
	Q = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Q == c {
		y = w
		goto l
	}
	n = w
	o = Q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aA != u) != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != aB {
		goto m
	}
	m.StepsLeft = b - 1
	aC = Fn6131(m, o+16, c+16, R)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		y = n
		goto l
	}
m:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S == -1 {
		goto k
	}
	x = S + v
	T = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if T != c {
		n = x
		o = T
		goto r
	}
	y = x
l:
	z = y
s:
	if z != 0 {
		goto t
	}
	if l2&128 == 0 {
		goto u
	}
v:
	D = 0
	if l1 != 0 {
		d = D
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aP&64 != 0 {
		d = D
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		d = D
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return p
b:
	m.StepsLeft = b
	return d
o:
	G = F - 1
	m.StepsLeft = b - 1
	h = Fn4609(m, G&-8+24)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	I = h + 16
	J = l0 + 17
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = ar - 1
	l = H
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = J + l
	if uint32(L) < uint32(J+K) {
		goto x
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(au)
	c = h
	goto i
a:
	m.StepsLeft = b
	return 0
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(I+l))) = uint8(at)
	l = l + 1
	goto w
p:
	m.StepsLeft = b - 1
	ax = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = ay
	goto q
k:
	z = 0
	goto s
t:
	if l1 != 0 {
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aD&64 != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	U = aE - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if A&8 == 0 {
		goto y
	}
	if f == 0 {
		goto c
	}
	if A&128 == 0 {
		goto z
	}
A:
	aN = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(aN+f))) = p
	goto c
y:
	if l2&1024 == 0 {
		goto B
	}
C:
	V = *(*int32)(unsafe.Add(a, _consts[130]))
	if V == 0 {
		goto D
	}
	X = V
E:
	aJ = m.G0
	q = aJ - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	m.StepsLeft = b - 1
	aK = Fn4462(m, X, p, q)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.G0 = q + 16
	goto c
B:
	B = 0
	if base.B2i32(l2&2048 == B)|base.B2i32(A&1048576 == B) != 0 {
		d = B
		goto b
	}
	goto C
D:
	m.StepsLeft = b - 1
	W = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = W
	C = 0
	m.StepsLeft = b - 1
	Fn4429(m, W, C, C, C)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[130]))
	X = aI
	goto E
z:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if aM&1 != 0 {
		goto c
	}
	goto A
F:
	e = 0
	aR = *(*int32)(unsafe.Add(a, _consts[131]))
	if aR == e {
		goto G
	}
	if l1 != 0 {
		goto f
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aU&32 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != aa {
		goto I
	}
J:
	if uint32(aa) <= uint32(i) {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aW&64 != 0 {
		d = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = aX - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		goto d
	}
	d = e
	goto b
u:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if aO == 0 {
		goto F
	}
	goto v
G:
	if l1 != 0 {
		d = e
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aS&64 != 0 {
		d = e
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aT - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z == 0 {
		goto d
	}
	d = e
	goto b
f:
	ae = *(*int32)(unsafe.Add(a, _consts[132]))
	if ae != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	af = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = af
	ag = 0
	m.StepsLeft = b - 1
	Fn4429(m, af, 8, ag, ag)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[132]))
	ah = a0
L:
	m.StepsLeft = b - 1
	a1 = Fn4463(m, ah, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto M
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a5 == 92 {
		goto N
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if a9&64 == 0 {
		goto O
	}
P:
	g = l0
Q:
	bb = 11253664
	br = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, _consts[133])) = -4294967296
	m.StepsLeft = b - 1
	Fn2768(m)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	r = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2769(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[133])) = br
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bg&64 != 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = bh - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
n:
	bj = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	bk = Fn4472(m, bj, c)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bm&64 != 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	al = bn - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
g:
	if r == 0 {
		goto j
	}
	if f == 0 {
		d = r
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(bp+f))) = r
	d = r
	goto b
I:
	ab = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i+(l0+16)))))
	aV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>3)&28)+uint32(_consts[134])))
	if int32(uint32(aV)>>(uint(ac)%32))&ab != 0 {
		i = i + ab
		goto H
	}
	goto J
K:
	ah = ae
	goto L
M:
	if l1 != 0 {
		d = e
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a3&64 != 0 {
		d = e
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		goto d
	}
	d = e
	goto b
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = a6 - 1
	m.StepsLeft = b - 1
	k = Fn4609(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	aj = k + 16
	if j != 0 {
		goto R
	}
S:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+aj))) = uint8(a8)
	g = k
	goto Q
R:
	base.MemoryCopy(m, aj, l0+17, j)
	goto S
O:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba + 1
	goto P
}
func Fn4196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, al, f, am, an, O, o, y, z, k, A, g, ao, P, ap, aq int32
	var ar, B, as, Q, at, au, av, aw, R, ax, ay, az, p, S, aA, aB int32
	var q, aC, C, r, c, aD, aE, D, aF, aG, d, T, E, aH, aI, s int32
	var U, aJ, V, aK, aL, aM, aN, aO, W, aP, X, Y, aQ, Z, F, aR int32
	var aS, aT, aU, aa, t, aV, aW, ab, aX, h, aY, ac, l, G, H, aZ int32
	var u, ad, n, a0, I, J, ae, af, i, v, a1, a2, ag, j, a3, a4 int32
	var a5, a6, a7, w, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, ah, bm, ai, bn, bo, bp, bq, br, bs, bt, x int32
	var e, aj, K, ak, bu, L float64
	_, _, _, _, _, _, _ = aK, a4, a6, a9, bc, bf, bs
	N = 0
	al = m.G0
	f = al - 16
	m.G0 = f
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if am == 1 {
		goto n
	}
o:
	O = l1 + 12
	o = N
	y = O
	z = N
	k = 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(z) < uint32(A) {
		goto q
	}
	S = 0
	if k == S {
		x = S
		goto e
	}
	if A == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aA = Fn4431(m, A)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	q = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aC) <= uint32(q) {
		x = 1
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(O+q<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = r + 8
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aD == 258 {
		goto t
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aW != 0 {
		goto u
	}
v:
	h = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if h != 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bj = Fn4465(m, bi, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto b
	}
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if bl == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bm - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	x = 0
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
n:
	m.StepsLeft = b - 1
	Fn4545(m, 64, 8454988, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return 0
q:
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
		goto x
	}
y:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	B = g + 8
	m.StepsLeft = b - 1
	Fn4191(m, B)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 258 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	p = base.B2i32(az == 64) & k
g:
	o = g
	y = y + 4
	z = z + 1
	k = p
	goto p
x:
	if o != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn4545(m, 64, 8411390, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto y
A:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ao&65534 == 64 {
		goto C
	}
	P = 4
D:
	ap = *(*int32)(unsafe.Add(a, uint32(o+P)))
	*(*int32)(unsafe.Add(a, _consts[135])) = ap
	goto B
C:
	P = 20
	goto D
z:
	Q = g + 12
	m.StepsLeft = b - 1
	Fn4191(m, Q)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if au != 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if aw != 64 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		p = k
		goto g
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if ax == 64 {
		p = k
		goto g
	}
j:
	p = 0
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	x = 1
	goto e
b:
	q = q + 1
	goto s
E:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	bs = Fn4467(m, bq, br, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
t:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if aE == 7 {
		goto F
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X == 10 {
		goto G
	}
	Z = c
	F = X
H:
	switch F {
	case 0:
		aa = 8464064
		goto k
	default:
	case 2:
		goto I
	case 3:
		goto J
	case 8:
		goto K
	}
	m.StepsLeft = b - 1
	aU = Fn2802(m, F)
	a = m.M
	b = m.StepsLeft
	t = aU
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8458858, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d = aG
	T = 0
	E = aF
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aH&4 != 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = aI
	U = d + 24
N:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	aM = Fn4465(m, V, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto f
	}
P:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aO == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
l:
	d = U
	T = s
	E = E - 1
	goto L
M:
	s = T
	U = d + 16
	goto N
O:
	m.StepsLeft = b - 1
	aK = Fn4453(m, V, s, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto P
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	Z = Y + 8
	F = aQ
	goto H
k:
	t = aa
	goto h
J:
	aa = 8477836
	goto k
I:
	t = 8481809
	goto h
K:
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	t = aT + 16
	goto h
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX + 1
	goto v
w:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	switch aY - 1 {
	case 0:
		goto i
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto E
	case 4:
		goto S
	case 5:
		goto T
	default:
	}
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8483479, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bf = Fn4467(m, be, 1, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bc = Fn4467(m, bb, 0, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
S:
	e = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(e)&9223372036854775807) {
		goto U
	}
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto V
	}
	w = base.I32_trunc_sat_f64_s(e)
	L = e
m:
	if base.F64_ne(L, base.F64_convert_i32_s(w)) != 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a9 = Fn4467(m, a8, w, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < G {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if G <= 47 {
		goto W
	}
X:
	u = l + 16
	ad = f + 12
	n = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = base.B2i32(a0 == 45)
	J = int32(*(*int8)(unsafe.Add(a, uint32(u+I))))
	if base.B2i32(J == 48)&base.B2i32(2 <= uint32(H)) != 0 {
		j = n
		goto c
	}
	ae = H - I
	af = 10
	if base.B2i32(af < ae)|base.B2i32(ae == af)&base.B2i32(51 <= J) != 0 {
		j = n
		goto c
	}
	i = J - 48
	v = I + 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = i
	if H == v {
		goto Z
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+v))))
	ag = (a2 - 48) & 255
	if 9 < uint32(ag) {
		j = n
		goto c
	}
	i = i*10 + ag
	v = v + 1
	goto Y
d:
	m.StepsLeft = b - 1
	a6 = Fn4453(m, ac, l, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
W:
	if G != 45 {
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((aZ-58)&255) < 246 {
		goto d
	}
	goto X
aa:
	if j == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	a4 = Fn4467(m, ac, a3, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
c:
	goto aa
Z:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a1 == 45 {
		goto ab
	}
	if i < 0 {
		j = n
		goto c
	}
ac:
	j = 1
	goto c
ab:
	if i-1 < 0 {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0 - i
	goto ac
U:
	w = 0
	L = e
	goto m
V:
	aj = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aj)), e)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ad
	}
	ak = K
ae:
	bu = *(*float64)(unsafe.Add(a, uint32(h)+8))
	w = base.I32_trunc_sat_f64_u(ak)
	L = bu
	goto m
ad:
	ak = base.F64_add(base.F64_ceil(K), aj)
	goto ae
}
func Fn4366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, s, g, h, t, H, I, J, c, K, L, d, u, v, N int32
	var e, i, w, x, j, k, l, y, O, P, Q, R, z, S, T, U int32
	var V, A, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, B, ah, ai int32
	var aj, C, n, o, p, D, ak, al, E, q, r, f int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax float64
	var ay, az int64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	s = F | G<<4&240
	switch s - 68 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	switch s - 84 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	J = m.G0
	c = J - 32
	m.G0 = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 10 {
		goto m
	}
	d = l1
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if u == 10 {
		goto o
	}
	e = l2
	i = u
p:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = (w<<4 | i) & 255
	switch x - 68 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	switch x - 84 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if w != 8 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	z = *(*int32)(unsafe.Add(a, uint32(R)+92))
	if z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	S = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, d, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	f = 0
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
k:
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(ap, base.F64_convert_i32_s(I))
	m.StepsLeft = b
	return 0
j:
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(H), ao)
	m.StepsLeft = b
	return 0
l:
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(an, am)
	m.StepsLeft = b
	return 0
i:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = h - g
	if base.B2i32(0 < g) == base.B2i32(t < h) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = t
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(h), base.F64_convert_i32_s(g))
	m.StepsLeft = b
	return 0
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = L + 8
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	e = v + 8
	i = N
	goto p
s:
	at = *(*float64)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(at, base.F64_convert_i32_s(P))
	goto c
r:
	as = *(*float64)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(O), as)
	goto c
t:
	aq = *(*float64)(unsafe.Add(a, uint32(e)))
	ar = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(ar, aq)
	goto c
q:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	y = l - k
	if base.B2i32(j < k) == base.B2i32(y < l) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = y
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(l), base.F64_convert_i32_s(k))
	f = j
	goto d
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y&254 == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	aa = Fn4364(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto v
	}
w:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ac&254 == 4 {
		goto x
	}
	m.StepsLeft = b - 1
	ae = Fn4364(m, e, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto g
	}
v:
	m.StepsLeft = b - 1
	Fn4365(m, 8558088, d, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = -1
	if l0 != d {
		q = B
		r = 0
		goto e
	}
	f = B
	goto d
f:
	if i&255 != 8 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	A = *(*int32)(unsafe.Add(a, uint32(V)+92))
	if A == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	W = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, d, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	f = q
	goto d
g:
	if l0 == d {
		goto y
	}
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	C = ai | aj<<4&240
	switch C - 68 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	if C-85 != 0 {
		goto C
	}
	au = *(*float64)(unsafe.Add(a, uint32(c)+16))
	av = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(au, av)
h:
	E = 0
D:
	q = E
	r = 5
	goto e
u:
	ay = *(*int64)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	goto w
x:
	az = *(*int64)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	goto g
y:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto z
C:
	ax = *(*float64)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(ax, base.F64_convert_i32_s(al))
	goto h
B:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(ak), aw)
	goto h
A:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = p - o
	if base.B2i32(n < o) == base.B2i32(D < p) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
		q = n
		r = 4
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(p), base.F64_convert_i32_s(o))
	E = n
	goto D
}
func Fn4367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, j, k, l, n, o, L, N, O, c, P, Q, d, p, q int32
	var R, e, f, r, s, t, u, v, w, S, T, U, V, x, W, X int32
	var Y, Z, y, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, z, al int32
	var am, an, A, B, C, D, ao, ap, g, h, i, E int32
	var F, G, aq, ar, H int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, I float64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	j = J | K<<4&240
	switch j - 68 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	switch j - 84 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	O = m.G0
	c = O - 32
	m.G0 = c
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P == 10 {
		goto n
	}
	d = l1
o:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p == 10 {
		goto p
	}
	e = l2
	f = p
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	s = (r<<4 | f) & 255
	switch s - 68 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	switch s - 84 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if r != 8 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	x = *(*int32)(unsafe.Add(a, uint32(V)+92))
	if x == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	W = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, d, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
b:
	i = 0
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(I, base.F64_convert_i32_s(E))
	m.StepsLeft = b
	return 0
l:
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = N
	I = av
	goto h
k:
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = L
	I = au
	goto h
m:
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(at, as)
	m.StepsLeft = b
	return 0
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = base.I64_extend_i32_s(k) * base.I64_extend_i32_s(l)
	n = base.I32_wrap_i64(F)
	if base.I32_wrap_i64(int64(uint64(F)>>32)) != n>>31 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = 4
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	m.StepsLeft = b
	return 0
v:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(k), base.F64_convert_i32_s(l))
	o = 5
	goto w
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Q + 8
	goto o
p:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	e = q + 8
	f = R
	goto q
t:
	az = *(*float64)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(az, base.F64_convert_i32_s(T))
	goto b
s:
	ay = *(*float64)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(ay, base.F64_convert_i32_s(S))
	goto b
u:
	aw = *(*float64)(unsafe.Add(a, uint32(e)))
	ax = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(ax, aw)
	goto b
r:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	G = base.I64_extend_i32_s(t) * base.I64_extend_i32_s(u)
	v = base.I32_wrap_i64(G)
	if base.I32_wrap_i64(int64(uint64(G)>>32)) != v>>31 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	w = 4
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	goto b
x:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(t), base.F64_convert_i32_s(u))
	w = 5
	goto y
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ac&254 == 4 {
		goto z
	}
	m.StepsLeft = b - 1
	ae = Fn4364(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto A
	}
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ag&254 == 4 {
		goto C
	}
	m.StepsLeft = b - 1
	ai = Fn4364(m, e, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		goto i
	}
A:
	m.StepsLeft = b - 1
	Fn4365(m, 8558153, d, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = -1
	if l0 != d {
		g = 0
		h = z
		goto d
	}
	i = z
	goto g
f:
	if f != 8 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	y = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	if y == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aa = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, d, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	i = h
	goto g
i:
	if l0 == d {
		goto D
	}
E:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	A = am | an<<4&240
	switch A - 68 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if A-85 != 0 {
		goto H
	}
	aA = *(*float64)(unsafe.Add(a, uint32(c)+16))
	aB = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aA, aB)
e:
	g = 5
	h = 0
	goto d
z:
	aq = *(*int64)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	goto B
C:
	ar = *(*int64)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	goto i
D:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto E
H:
	aD = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aD, base.F64_convert_i32_s(ap))
	goto e
G:
	aC = *(*float64)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aC, base.F64_convert_i32_s(ao))
	goto e
F:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	H = base.I64_extend_i32_s(B) * base.I64_extend_i32_s(C)
	D = base.I32_wrap_i64(H)
	if base.I32_wrap_i64(int64(uint64(H)>>32)) == D>>31 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
		g = 4
		h = 0
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(B), base.F64_convert_i32_s(C))
	goto e
}
func Fn4392(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, g, c, j, k, f, d, h, i, q, r, S, s, t, T, u int32
	var v, w, x, U, V, W, X, y, z, Y, Z, aa, ab, A, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var B, au, l, n, av, C, aw, D, ax, ay, az, aA, E, aB, aC, aD int32
	var aE, aF, F, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, G, a0, H, e int32
	var I, J, K, L, N, O, o, p, P, Q float64
	_ = au
	R = m.G0
	g = R - 48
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
	switch i - 17 {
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
	switch i - 97 {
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
	switch i - 68 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	switch i - 84 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if uint32(i-33) < 2 {
		goto c
	}
	switch i - 49 {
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
	H = -1
x:
	e = H
	goto a
h:
	if uint32(f) <= 2 {
		goto y
	}
	if f == 3 {
		goto z
	}
	if uint32(h) <= 2 {
		goto A
	}
	if h == 3 {
		goto B
	}
	m.StepsLeft = b - 1
	aW = Fn4396(m, c, g+32)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aY = Fn4396(m, d, g+16)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	G = 1
	a0 = *(*int32)(unsafe.Add(a, _consts[39]))
	if a0 == 0 {
		c = aW
		j = aY
		k = G
		goto d
	}
	e = G
	goto a
C:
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
	aM = Fn4396(m, d, g+16)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	j = aM
	k = 1
	goto d
D:
	if f == 3 {
		goto c
	}
	if f == 5 {
		j = d
		k = 0
		goto d
	}
	m.StepsLeft = b - 1
	aK = Fn4396(m, c, g+32)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	c = aK
	j = d
	k = 1
	goto d
g:
	e = -1
	goto a
E:
	B = 8
	if base.B2i32(f != B)&base.B2i32(h != B) == 0 {
		goto F
	}
	if k&1 != 0 {
		goto v
	}
	if f == 5 {
		goto G
	}
H:
	if h != 5 {
		goto h
	}
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(Q, Q) != 0 {
		goto h
	}
	if 3 <= uint32(f) {
		goto D
	}
	goto g
e:
	if base.B2i32(f != 10) == 0 {
		goto I
	}
	if h == 10 {
		goto J
	}
	goto E
m:
	p = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(p, p) != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aq = Fn4395(m, p, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	e = 0 - aq
	goto a
t:
	o = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(o, o) != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	an = Fn4395(m, o, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	e = an
	goto a
l:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ak = Fn4394(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = 0 - ak
	goto a
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ag = Fn4394(m, ae, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	e = ag
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	e = base.B2i32(ad != 0)
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != 0 {
		goto K
	}
	A = 0
L:
	e = A
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == z {
		goto c
	}
	m.StepsLeft = b - 1
	Y = Fn4393(m, y, z)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = Y
	goto a
u:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	W = Fn4397(m, U, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	e = W
	goto a
s:
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	O = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(N, O) != 0 {
		goto M
	}
	w = 1
N:
	if base.F64_ne(N, O) != 0 {
		goto O
	}
	x = 0
P:
	e = x
	goto a
p:
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	L = base.F64_convert_i32_s(T)
	if base.F64_gt(K, L) != 0 {
		goto Q
	}
	u = 1
R:
	if base.F64_ne(K, L) != 0 {
		goto S
	}
	v = 0
T:
	e = v
	goto a
r:
	I = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	J = base.F64_convert_i32_s(S)
	if base.F64_lt(I, J) != 0 {
		goto U
	}
	s = 1
V:
	if base.F64_ne(I, J) != 0 {
		goto W
	}
	t = 0
X:
	e = t
	goto a
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = base.B2i32(r < q) - base.B2i32(q < r)
	goto a
U:
	s = -1
	goto V
W:
	t = s
	goto X
Q:
	u = -1
	goto R
S:
	v = u
	goto T
M:
	w = -1
	goto N
O:
	x = w
	goto P
b:
	m.StepsLeft = b
	return 0
K:
	A = -1
	goto L
I:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	c = as + 8
	goto d
J:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	d = at + 8
	goto i
F:
	au = base.B2i32(f == 8)
	if f == 8 {
		goto Y
	}
	l = d
Z:
	if f == 8 {
		goto aa
	}
	n = c
ab:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch av - 2 {
	case 0, 1:
		goto ac
	default:
	case 6:
		goto ad
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	F = aF
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+96))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	e = aI
	goto a
Y:
	l = c
	goto Z
ac:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, D, g, 18)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == -1 {
		goto af
	}
	if c == l {
		goto ag
	}
	m.StepsLeft = b - 1
	aD = Fn4392(m, n, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	e = aD
	goto a
ad:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if C == aw {
		goto c
	}
	F = C
	goto ae
aa:
	n = d
	goto ab
af:
	if c == l {
		goto ah
	}
	E = -1
ai:
	e = E
	goto a
ah:
	E = 1
	goto ai
ag:
	m.StepsLeft = b - 1
	aB = Fn4392(m, g, n)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	e = aB
	goto a
G:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(P, P) != 0 {
		goto C
	}
	goto H
y:
	m.StepsLeft = b - 1
	aO = Fn4375(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	e = 0 - aO
	goto a
z:
	m.StepsLeft = b - 1
	aQ = Fn4375(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	e = aQ ^ 1
	goto a
A:
	m.StepsLeft = b - 1
	aS = Fn4375(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	e = aS
	goto a
B:
	m.StepsLeft = b - 1
	aU = Fn4375(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	e = aU - 1
	goto a
w:
	H = 1
	goto x
}
func Fn4480(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, A, i, ah, j, h, q, r, k, ai, aj, B, C, D, E int32
	var ak, d, s, al, am, F, G, an, ao, ap, t, l, aq, H, I, J int32
	var K, ar, as, at, au, av, aw, n, e, u, v, o, ax, L, ay, N int32
	var az, O, w, P, Q, R, x, S, g, T, aA, U, aB, V, aC, aD int32
	var aE, aF, W, X, Y, aG, f, y, aH, aI, Z, aa, aJ, aK, aL, z int32
	var p, aM, ab, ac, ad, ae, aN, aO, aP, aQ, aR, aS, aT, aU, aV, af int32
	var aW, aX int32
	ag = m.G0
	c = ag - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ah&4 != 0 {
		goto i
	}
	n = i
	e = A + i*24
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto f
	}
	u = e - 24
	v = n - 1
	o = e - 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ax == 0 {
		n = v
		e = u
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = e - 8
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(L+(ay|az)<<2)))
	w = v * 24
	if O != w {
		goto j
	}
	x = 0
k:
	S = e - 4
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	if g != 0 {
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if x != 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(aC+(aD|aE)<<2))) = V
o:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aF - W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = X - W
	aG = base.I32_div_u_s(w, int32(24))
	if Y != aG {
		goto a
	}
	f = Y
	y = X*24 - 40
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+y))))
	if aI == 0 {
		f = f - 1
		y = y - 24
		goto p
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(Z) < uint32(f) {
		goto r
	}
	aa = f
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aJ == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[37]))
	aL = *(*int32)(unsafe.Add(a, _consts[38]))
	z = aK * 12
	p = aL
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == aM {
		goto u
	}
v:
	ae = 12
	z = z - ae
	p = p + ae
	goto t
f:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aT&8 != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = aU + aV<<2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aW&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4610(m, af)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	j = i
	h = A + i<<4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto f
	}
	q = h - 16
	r = j - 1
	k = h - 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ai == 0 {
		j = r
		h = q
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj - B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = C - B
	E = 24
	ak = base.I32_div_u_s(r*E, E)
	if D != ak {
		goto c
	}
	d = D
	s = C<<4 - 24
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	if d == 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+s))))
	if am == 0 {
		d = d - 1
		s = s - 16
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(F) < uint32(d) {
		goto z
	}
	G = d
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if an == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[37]))
	ap = *(*int32)(unsafe.Add(a, _consts[38]))
	t = ao * 12
	l = ap
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == aq {
		goto C
	}
D:
	K = 12
	t = t - K
	l = l + K
	goto B
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ar != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
F:
	j = r
	h = q
	goto h
z:
	G = F
	goto A
C:
	H = l + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(I) < uint32(d) {
		goto G
	}
	J = d
H:
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	goto D
G:
	J = I
	goto H
E:
	as = *(*int32)(unsafe.Add(a, uint32(h-12)))
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		goto F
	}
b:
	m.StepsLeft = b
	return
j:
	P = O
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + L
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R != w {
		P = R
		goto I
	}
	x = Q
	goto k
l:
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T&64 != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	U = aA - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto d
	}
	if T&128 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	goto m
J:
	m.StepsLeft = b - 1
	Fn6156(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = V
	goto o
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aN != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
L:
	n = v
	e = u
	goto e
r:
	aa = Z
	goto s
u:
	ab = p + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ac) < uint32(f) {
		goto M
	}
	ad = f
N:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	goto v
M:
	ad = ac
	goto N
K:
	aO = *(*int32)(unsafe.Add(a, uint32(e-20)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto L
w:
	m.StepsLeft = b - 1
	Fn6156(m, af)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn4698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, x, S, T, U, d, y, k, f, V, n, W, X, z, Y, Z int32
	var q, A, aa, B, ab, C, ac, D, h, l, ad, ae, r, af, i, E int32
	var F, G, s, ag, H, p, t, I, c, e, ah, o, ai, aj, J, ak int32
	var K, al, u, L, am, N, an, O, ao, P, ap, j, g, aq, ar, as int32
	var v, at, Q, R int32
	w = base.I32_div_s(l0, int32(128))
	x = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(x)%32))+uint32(_consts[136]))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<8+10226128+(l0-w<<7)<<(uint(x)%32)))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T*12)+uint32(_consts[137]))))
	d = l1
	y = 0
	k = U
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(d) {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(l4 == 0)|base.B2i32(uint32(f) < 192) != 0 {
		h = f
		l = 1
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	n = V & 63
	if f&32 == 0 {
		goto f
	}
	if f&16 == 0 {
		goto g
	}
	if f&8 == 0 {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	q = 63
	A = Z & q
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	B = aa & q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	C = ab & q
	if f&4 == 0 {
		goto i
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	D = 6
	h = ac&63 | (f<<30&1073741824 | n<<24 | C<<18 | B<<12 | A<<(uint(D)%32))
	l = D
b:
	ad = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[138])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&33554430)+uint32(_consts[136]))))
	r = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<8+10226128+h&127<<(uint(r)%32)))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(af*12)+uint32(_consts[137]))))
	E = 0
	if base.B2i32(int32(uint32(ad)>>(uint(i)%32))&r == E)|base.B2i32((base.B2i32(k != 13)|base.B2i32(i != 14)|y)&r == E) != 0 {
		goto c
	}
	F = 11
	if base.B2i32(k != F)|base.B2i32(i != F) == 0 {
		goto j
	}
k:
	v = 14
	at = base.B2i32(k == v)
	if k == v {
		goto l
	}
	Q = i
m:
	if i != 3 {
		goto n
	}
	R = Q
o:
	d = d + l
	y = at & base.B2i32(i == 13)
	k = R
	goto e
p:
	m.StepsLeft = b
	return d
c:
	goto p
f:
	h = f<<6&1984 | n
	l = 2
	goto b
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h = W&63 | (f<<12&61440 | n<<6)
	l = 3
	goto b
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	z = 63
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h = X&z | (f<<18&1835008 | n<<12 | Y&z<<6)
	l = 4
	goto b
i:
	h = f<<24&50331648 | n<<18 | C<<12 | B<<6 | A
	l = 5
	goto b
j:
	if l4 == 0 {
		goto q
	}
	G = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = G - 1
	ag = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if ag < -64 {
		G = s
		goto r
	}
	H = s
s:
	p = H
	t = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(l2) {
		goto d
	}
	if l4 != 0 {
		goto u
	}
	P = p - 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	j = P
	g = ap
a:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&33554430)+uint32(_consts[136]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<8+10226128+g&127<<1))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar*12)+uint32(_consts[137]))))
	if as != 11 {
		goto d
	}
	p = j
	t = t + 1
	goto t
q:
	H = d - 1
	goto s
v:
	if t&1 != 0 {
		goto c
	}
	goto k
d:
	goto v
u:
	I = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = I - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e&192 == 128 {
		I = c
		goto w
	}
	if uint32(e) < 192 {
		j = c
		g = e
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	o = ah & 63
	if e&32 == 0 {
		goto x
	}
	if e&16 == 0 {
		goto y
	}
	if e&8 == 0 {
		goto z
	}
	K = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	u = 63
	L = al & u
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	N = am & u
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	O = an & u
	if e&K == 0 {
		goto A
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	j = c
	g = ao&63 | (e<<30&1073741824 | o<<24 | O<<18 | N<<12 | L<<6)
	goto a
x:
	j = c
	g = e<<6&1984 | o
	goto a
y:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	j = c
	g = ai&63 | (e<<12&61440 | o<<6)
	goto a
z:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	J = 63
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	j = c
	g = aj&J | (e<<18&1835008 | o<<12 | ak&J<<6)
	goto a
A:
	j = c
	g = e<<24&50331648 | o<<18 | O<<12 | N<<6 | L
	goto a
l:
	Q = v
	goto m
n:
	R = i
	goto o
}
func Fn4919(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, n, f, q, r, j, i, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, x, Y, Z, aa, y, d, s, t, k, z, g, ab int32
	var ac, ad, ae, af, ag, p, ah, A, ai, B, aj, C, ak, D, E, al int32
	var am, an, F, e, u, v, l, h, ao, ap, aq, ar, G, as, at, au int32
	var w, av, H, aw, ax, ay, az, aA, I, aB, aC, o, J, aD, aE, aF int32
	K = m.G0
	c = K - 160
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6231(m, c, l1, 128)
	a = m.M
	b = m.StepsLeft
	n = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if n == 32 {
			break
		}
		aF = *(*int32)(unsafe.Add(a, uint32(l0+n)))
		*(*int32)(unsafe.Add(a, uint32(c+128+n))) = aF
		n = n + 4
		continue
		break
	}
	f = -64
	q = c
	r = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 0 {
			j = c + 128
			i = 2
			L = *(*int32)(unsafe.Add(a, uint32(q)))
			N = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))))
			O = *(*int32)(unsafe.Add(a, uint32(N<<(uint(i)%32)+j)))
			P = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))))
			Q = *(*int32)(unsafe.Add(a, uint32(P<<(uint(i)%32)+j)))
			R = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))))
			S = *(*int32)(unsafe.Add(a, uint32(R<<(uint(i)%32)+j)))
			T = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))))
			U = *(*int32)(unsafe.Add(a, uint32(T<<(uint(i)%32)+j)))
			V = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))))
			W = *(*int32)(unsafe.Add(a, uint32(V<<(uint(i)%32)+j)))
			X = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))))
			x = *(*int32)(unsafe.Add(a, uint32(X<<(uint(i)%32)+j)))
			Y = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))))
			Z = *(*int32)(unsafe.Add(a, uint32(Y<<(uint(i)%32)+j)))
			aa = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))))
			y = *(*int32)(unsafe.Add(a, uint32(aa<<(uint(i)%32)+j)))
			*(*int32)(unsafe.Add(a, uint32(j+(r^-1)&7<<(uint(i)%32)))) = L + base.I32_rotl(O, int32(21)) + base.I32_rotl(Q&S^(U&W^x&Z)^x&y^y, int32(25))
			f = f + i
			q = q + 4
			r = r + 1
			continue
		}
		break
		break
	}
	d = -64
	s = 0
	t = 10374064
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			k = c + 128
			z = -1
			g = 2
			ab = *(*int32)(unsafe.Add(a, uint32(t)))
			ac = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))))
			ad = *(*int32)(unsafe.Add(a, uint32(c+ac<<(uint(g)%32))))
			ae = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[139]))))
			af = *(*int32)(unsafe.Add(a, uint32(ae<<(uint(g)%32)+k)))
			ag = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))))
			p = *(*int32)(unsafe.Add(a, uint32(ag<<(uint(g)%32)+k)))
			ah = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))))
			A = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(g)%32)+k)))
			ai = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))))
			B = *(*int32)(unsafe.Add(a, uint32(ai<<(uint(g)%32)+k)))
			aj = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))))
			C = *(*int32)(unsafe.Add(a, uint32(aj<<(uint(g)%32)+k)))
			ak = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))))
			D = *(*int32)(unsafe.Add(a, uint32(ak<<(uint(g)%32)+k)))
			E = C & D
			al = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
			am = *(*int32)(unsafe.Add(a, uint32(al<<(uint(g)%32)+k)))
			an = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))))
			F = *(*int32)(unsafe.Add(a, uint32(an<<(uint(g)%32)+k)))
			*(*int32)(unsafe.Add(a, uint32(k+(s^z)&7<<(uint(g)%32)))) = ab + (ad + base.I32_rotl(af, int32(21))) + base.I32_rotl(p&(A&(B^z))^A&C^E&p^D&B^am&p^F&p^E^F, int32(25))
			d = d + g
			s = s + 1
			t = t + 4
			continue
		}
		break
		break
	}
	e = -64
	u = 10374256
	v = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			l = c + 128
			h = 2
			ao = *(*int32)(unsafe.Add(a, uint32(u)))
			ap = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))))
			aq = *(*int32)(unsafe.Add(a, uint32(c+ap<<(uint(h)%32))))
			ar = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[141]))))
			G = *(*int32)(unsafe.Add(a, uint32(ar<<(uint(h)%32)+l)))
			as = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))))
			at = *(*int32)(unsafe.Add(a, uint32(as<<(uint(h)%32)+l)))
			au = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))))
			w = *(*int32)(unsafe.Add(a, uint32(au<<(uint(h)%32)+l)))
			av = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))))
			H = *(*int32)(unsafe.Add(a, uint32(av<<(uint(h)%32)+l)))
			aw = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))))
			ax = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(h)%32)+l)))
			ay = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))))
			az = *(*int32)(unsafe.Add(a, uint32(ay<<(uint(h)%32)+l)))
			aA = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))))
			I = *(*int32)(unsafe.Add(a, uint32(aA<<(uint(h)%32)+l)))
			aB = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))))
			aC = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(h)%32)+l)))
			*(*int32)(unsafe.Add(a, uint32(l+(v^-1)&7<<(uint(h)%32)))) = ao + (aq + (base.I32_rotl(G&at^w&(G&H)^ax&H^az&w^I&w^I, int32(25)) + base.I32_rotl(aC, int32(21))))
			e = e + h
			u = u + 4
			v = v + 1
			continue
		}
		break
		break
	}
	o = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if o != 32 {
			J = l0 + o
			aD = *(*int32)(unsafe.Add(a, uint32(J)))
			aE = *(*int32)(unsafe.Add(a, uint32(c+128+o)))
			*(*int32)(unsafe.Add(a, uint32(J))) = aD + aE
			o = o + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	m.G0 = c + 160
	m.StepsLeft = b
	return
}
func Fn4970(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aa, c, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am int32
	var an, f, ao, ap, aq, ar, as, g, at, au, k, av, aw, e, ax, ay int32
	var n, az, aA, aB, aC, aD, u, v, w, aE, aF, x, J, y, z, K int32
	var L, o, N, A, p, aG, aH, l, aI, O, aJ, P, Q, R, h, S int32
	var T, aK, aL, aM, U, B, aN, aO, aP, aQ, aR, aS, q, C, D, aT int32
	var aU, aV, E, F, V, W, aW, X, aX, aY, aZ, a0, a1, a2, Y, i int32
	var a3, Z, a4, r, s, t, G, a5, a6, H, a7, a8, a9, I, ba, bb int32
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
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c+24))) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c + 51
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 72
	m.StepsLeft = b - 1
	ac = Fn2837(m, ab, 8470352, c)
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
	d = Fn4943(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8461777, 0)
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
g:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if 2147483644 <= uint32(ai) {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ak <= 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if am < 0 {
		goto j
	}
	m.StepsLeft = b - 1
	f = Fn4953(m, d)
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
	g = Fn4609(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	k = Fn4609(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	e = Fn4609(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	n = Fn4609(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4957(m, g, d, f, aA, aB)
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
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto l
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if y == 0 {
		goto m
	}
	if J&1 != 0 {
		o = y
		goto c
	}
	L = y
n:
	o = base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_promote_f32(base.F32_convert_i32_s(L)), float64(0.5))))
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	A = base.I32_trunc_sat_f32_s(base.F32_ceil(base.F32_div(base.F32_convert_i32_s(o), base.F32_convert_i32_u(N))))
	m.StepsLeft = b - 1
	p = Fn4613(m, A, N, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	l = Fn4613(m, aH, 1, 4)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if O != 0 {
		goto o
	}
p:
	P = 0
	if P < A {
		goto q
	}
	Q = P
r:
	R = 1
	h = R
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != Q+R {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if V != 0 {
		goto u
	}
v:
	W = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if W != 0 {
		goto w
	}
x:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	X = aW + 4
	if X != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	i = Fn4609(m, Y&-8+24)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Z = i + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	if a4 == 1 {
		goto A
	}
	s = Z
	t = p
	G = o
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = a9
d:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(i+I+16))) = uint8(ba)
	m.StepsLeft = b - 1
	Fn4610(m, p)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
e:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if ag&1 != 0 {
		goto g
	}
	goto f
h:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8422529, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn2810(m, 4, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn2810(m, 5, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
l:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aF = aE ^ 106
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aF)
	x = 1
	u = u + x
	v = v + x
	w = w - x
	goto k
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	if J&1 != 0 {
		o = z
		goto c
	}
	K = z << 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	L = K
	goto n
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	base.MemoryCopy(m, l, aJ, O)
	goto p
q:
	Q = A
	goto r
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+52))
	T = 16711935
	*(*int32)(unsafe.Add(a, uint32(l+S))) = base.I32_rotr(h, int32(24))&T | base.I32_rotr(h&T, int32(8))
	m.StepsLeft = b - 1
	Fn4958(m, e, d, f, g, l, S+4)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn4958(m, e, d, f, k, e, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if U != 0 {
		goto D
	}
E:
	B = 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if B < aN {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if F != 0 {
		goto H
	}
I:
	h = h + 1
	goto s
D:
	base.MemoryCopy(m, n, e, U)
	goto E
G:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn4958(m, e, d, f, g, e, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn4958(m, e, d, f, k, e, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	q = n
	C = e
	D = aS
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		B = B + 1
		goto F
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aV)
	E = 1
	q = q + E
	C = C + E
	D = D - E
	goto J
H:
	base.MemoryCopy(m, p+F*(h-1), n, F)
	goto I
u:
	base.MemoryFill(m, g, int32(0), V)
	goto v
w:
	base.MemoryFill(m, k, int32(0), W)
	goto x
y:
	base.MemoryFill(m, l, int32(0), X)
	goto z
A:
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if r == 0 {
		I = r
		goto d
	}
	base.MemoryCopy(m, Z, p, r)
	I = r
	goto d
C:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a5)>>4))+uint32(_consts[149]))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a6)
	H = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7&15)+uint32(_consts[149]))))
	*(*uint8)(unsafe.Add(a, uint32(s+H))) = uint8(a8)
	s = s + 2
	t = t + H
	G = G - H
	goto B
}
func Fn5242(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, p, k, t, P, Q, u, R, v, S, T, w, U, V, W int32
	var X, Y, Z, x, h, aa, ab, y, ac, z, ad, ae, i, af, ag, A int32
	var ah, B, ai, aj, n, ak, d, al, e, am, an, ao, ap, aq, f, ar int32
	var as, C, at, D, au, av, E, aw, ax, ay, F, az, j, aA, aB, q int32
	var aC, aD, G, aE, o, aF, l, aG, H, aH, aI, aJ, r, aK, aL, I int32
	var aM, s, aN, J, K, L, N, aO, aP, aQ, O, aR, aS, aT, aU, aV int32
	var aW int32
	var aX, aY, aZ int64
	_, _, _ = ap, aP, aV
	g = m.G0
	c = g + -64
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if k == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v == 0 {
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if S&16 == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = g + -4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w
	m.StepsLeft = b - 1
	U = Fn2834(m, T, 8389030, g+-16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto m
	}
	m.StepsLeft = b - 1
	i = Fn4098(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8502994, g+-32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if A&64 != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	B = ah - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto d
	}
	if A&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	aj = *(*int32)(unsafe.Add(a, _consts[39]))
	if aj != 0 {
		goto b
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(p-12)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	al = m.G0
	e = al - 32
	m.G0 = e
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if am&16 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	an = Fn2842(m, n)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto h
	}
c:
	m.G0 = e + 32
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
l:
	t = *(*int32)(unsafe.Add(a, _consts[39]))
	if t != 0 {
		goto o
	}
p:
	u = 0
	m.StepsLeft = b - 1
	Fn4551(m, u, 8408976, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Q = *(*int32)(unsafe.Add(a, _consts[150]))
	if P == Q {
		goto b
	}
	goto p
a:
	m.StepsLeft = b
	return
f:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aL != 2 {
		goto q
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 8 {
		goto r
	}
	J = 18
	K = 1
	L = l0 + 48
	N = 9
s:
	m.StepsLeft = b - 1
	Fn2807(m, N, K, 0, J, L)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + -8
	m.StepsLeft = b - 1
	X = Fn2837(m, W, 8388922, g+-48)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if base.B2i32(x == 1)|base.B2i32(x == 8) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	h = Fn4098(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8503044, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if y&64 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	z = ac - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto e
	}
	if y&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = *(*int32)(unsafe.Add(a, _consts[39]))
	if ae == 0 {
		goto g
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn6156(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
n:
	m.StepsLeft = b - 1
	Fn6156(m, i)
	a = m.M
	b = m.StepsLeft
	goto d
h:
	ap = 11252764
	aq = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = n
	m.StepsLeft = b - 1
	f = Fn2580(m, n, ak, 1, e+12)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = aq
	if f == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if as != 0 {
		goto u
	}
v:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if au&33554431 == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX
	E = e + 16
	m.StepsLeft = b - 1
	aw = Fn2932(m, D, E, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		j = E
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ay == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = az - 1
	goto c
u:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
	goto v
i:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aA == 0 {
		r = f
		goto j
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aB == 10 {
		goto x
	}
	o = f
y:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = aY
	l = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	H = aG - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H == 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aI&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, l)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
w:
	j = d
	goto i
k:
	goto c
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(j)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(r))) = aZ
	goto k
x:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aC != 0 {
		goto A
	}
	G = q + 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if aE == 0 {
		r = G
		goto j
	}
	o = G
	goto y
A:
	m.StepsLeft = b - 1
	Fn2967(m, f, j, 2, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
z:
	m.StepsLeft = b - 1
	Fn4336(m, l)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto k
r:
	aP = 11252764
	aQ = *(*int32)(unsafe.Add(a, _consts[117]))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(p-12)))
	*(*int32)(unsafe.Add(a, _consts[117])) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(O)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, O, aS, l0 - -64, k+8)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = aQ
	goto b
q:
	I = 2
	m.StepsLeft = b - 1
	Fn2806(m, I, I)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	s = 0
	J = s
	K = s
	L = s
	N = 1
	goto s
}
func Fn5690(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, am, aR, aS, aT, aU, an, aV, ao, aW, aX, aY, aZ, a0, d int32
	var ap, q, a1, G, r, a2, a3, H, s, a4, a5, t, aq, u, h, I int32
	var a6, ar, v, J, a7, a8, w, K, a9, ba, x, bb, as, bc, bd, at int32
	var au, av, L, i, N, be, aw, y, O, bf, bg, z, P, bh, bi, A int32
	var ax, B, o, bj, bk, ay, bl, bm, bn, C, bo, Q, az, bp, bq, br int32
	var R, bs, S, bt, T, bu, bv, U, aA, bw, bx, by, V, bz, W, bA int32
	var X, bB, bC, Y, aB, bD, bE, aC, j, k, Z, bF, aD, D, aa, bG int32
	var bH, E, ab, bI, bJ, l, ac, ad, aE, bK, bL, ae, af, aF, bM, bN int32
	var ag, bO, ah, aG, ai, bP, aj, bQ, aH, bR, aI, aJ, aK, bS, bT, bU int32
	var bV, bW, bX, bY, aL, bZ, b0, b1, b2, ak, b3, b4, f, g, b5, b6 int32
	var b7, p, b8, b9, n, ca, aM, aN, aO, aP, cb, cc, al, cd, F, ce int32
	var aQ int32
	e = m.G0
	c = e + -64
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aR != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aT = Fn1297(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aT
	an = e + -48
	m.StepsLeft = b - 1
	Fn4634(m, an, 2)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aX = 14968
	*(*uint16)(unsafe.Add(a, uint32(ao+aW)+16)) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(am-40)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	m.StepsLeft = b - 1
	Fn1289(m, an, e+-32, e+-40)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = am + -64
	ap = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a1&4 != 0 {
		goto u
	}
	H = 8
	s = ap
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == q {
		t = q
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+H))))
	if a5 != 0 {
		goto w
	}
	H = H + 24
	s = s + 1
	goto v
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = e + -36
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(h) < uint32(u) {
		goto x
	}
	I = h
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = a6 & 4
	if ar == 0 {
		goto z
	}
	w = h
	K = h<<4 | 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == I {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+K))))
	if ba != 0 {
		x = w
		goto i
	}
	w = w + 1
	K = K + 16
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(e+-36))) = t
	goto g
u:
	G = 8
	r = ap
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == q {
		t = q
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+G))))
	if a3 == 0 {
		G = G + 16
		r = r + 1
		goto B
	}
	t = r
	goto b
w:
	t = s
	goto b
C:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ah == 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = aG + 2
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ai) < uint32(bP) {
		aI = ah
		aJ = ai
		aK = aG
		goto E
	}
	aj = ai
F:
	m.StepsLeft = b - 1
	Fn4634(m, e+-48, aj)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = aH
	aJ = aj
	aK = bR
E:
	bS = 14957
	*(*uint16)(unsafe.Add(a, uint32(aI+aK)+16)) = uint16(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = aJ
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bV = Fn2535(m, bU)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bX = Fn4449(m, bV)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bX
	aL = e + -16
	m.StepsLeft = b - 1
	Fn1289(m, e+-48, aL, e+-40)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, aL)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1298(m, b1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ak != 0 {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, _consts[84]))
	F = cd
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	ce = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ce&64 != 0 {
		goto H
	}
	aQ = 262
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	goto c
k:
	if av != 3 {
		goto J
	}
	goto C
x:
	I = u
	goto y
h:
	av = 3
	goto k
i:
	bb = base.B2i32(uint32(u) <= uint32(x))
	if uint32(u) <= uint32(x) {
		goto K
	}
	as = 2
L:
	if bb|ar != 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+x*24)+20))
	if bd != 0 {
		goto N
	}
	at = 2
O:
	au = at
P:
	av = au
	goto k
z:
	v = h
	J = h*24 + 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == I {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+J))))
	if a8 != 0 {
		x = v
		goto i
	}
	v = v + 1
	J = J + 24
	goto Q
K:
	as = 3
	goto L
M:
	au = as
	goto P
N:
	at = 1
	goto O
J:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(i) < uint32(L) {
		goto R
	}
	N = i
S:
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = be & 4
	if aw != 0 {
		goto T
	}
	z = i
	P = i*24 + 8
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == N {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+P))))
	if bi != 0 {
		A = z
		goto l
	}
	z = z + 1
	P = P + 24
	goto U
e:
	if B == 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bo
	Q = *(*int32)(unsafe.Add(a, uint32(C)+8))
	az = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	bp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if az&65280 != 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn1289(m, e+-48, e+-16, e+-40)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R == 0 {
		goto Y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = bs + 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(S) < uint32(bt) {
		U = S
		aA = R
		goto Z
	}
	T = S
aa:
	m.StepsLeft = b - 1
	Fn4634(m, e+-48, T)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T
	aA = bv
Z:
	bw = 44
	*(*uint8)(unsafe.Add(a, uint32(U+aA+15))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = U
	m.StepsLeft = b - 1
	Fn1289(m, e+-48, c, e+-40)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if V == 0 {
		goto ab
	}
	bz = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = bz + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(W) < uint32(bA) {
		Y = W
		aB = V
		goto ac
	}
	X = W
ad:
	m.StepsLeft = b - 1
	Fn4634(m, e+-48, X)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = X
	aB = bC
ac:
	bD = 59
	*(*uint8)(unsafe.Add(a, uint32(Y+aB+15))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = Y
	aC = e + -36
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(k) < uint32(j) {
		goto ae
	}
	Z = k
af:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = bF & 4
	if aD != 0 {
		goto ag
	}
	E = k
	ab = k*24 + 8
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == Z {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+ab))))
	if bJ != 0 {
		l = E
		goto m
	}
	E = E + 1
	ab = ab + 24
	goto ah
R:
	N = L
	goto S
d:
	B = 0
	goto e
l:
	if uint32(L) <= uint32(A) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aw != 0 {
		goto ai
	}
	B = ax + A*24
	goto e
T:
	y = i
	O = i<<4 | 8
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == N {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+O))))
	if bg != 0 {
		A = y
		goto l
	}
	y = y + 1
	O = O + 16
	goto aj
ai:
	B = ax + A<<4
	goto e
V:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1298(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
ak:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bj&64 != 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = bk - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto al
W:
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bq + 1
	goto X
Y:
	T = 1
	goto aa
ab:
	X = 1
	goto ad
o:
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto g
ae:
	Z = j
	goto af
f:
	goto o
m:
	if uint32(j) <= uint32(l) {
		goto f
	}
	if aD != 0 {
		goto am
	}
	ae = l
	af = l*24 + 32
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == j-1 {
		goto p
	}
	aF = ae + 1
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+af))))
	if bN == 0 {
		ae = aF
		af = af + 24
		goto an
	}
	ag = aF
q:
	*(*int32)(unsafe.Add(a, uint32(aC))) = ag
	goto o
ag:
	D = k
	aa = k<<4 | 8
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == Z {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+aa))))
	if bH != 0 {
		l = D
		goto m
	}
	D = D + 1
	aa = aa + 16
	goto ao
p:
	ag = j
	goto q
am:
	ac = l
	ad = l<<4 + 24
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == j-1 {
		goto p
	}
	aE = ac + 1
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+ad))))
	if bL == 0 {
		ac = aE
		ad = ad + 16
		goto ap
	}
	ag = aE
	goto q
D:
	aj = 2
	goto F
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+b3)+16)) = uint8(b4)
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b5) <= uint32(g) {
		goto aq
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b6&64 != 0 {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b7 != 1 {
		goto r
	}
	m.StepsLeft = b - 1
	p = Fn4611(m, f, g&-8+24)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b9 & -513
	al = p
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	F = al
	goto j
aq:
	F = f
	goto j
r:
	m.StepsLeft = b - 1
	n = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(g) < uint32(aM) {
		goto ar
	}
	aN = aM
as:
	aO = aN + 1
	if aO != 0 {
		goto at
	}
au:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cb&64 != 0 {
		al = n
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cc - 1
	al = n
	goto s
ar:
	aN = g
	goto as
at:
	aP = 16
	base.MemoryCopy(m, n+aP, f+aP, aO)
	goto au
H:
	aQ = 6
	goto I
}
func Fn5926(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, z, i, A, B, C, D, E, F, j, G, H, I, J, c int32
	var k, K, d, L, N, O, P, Q, R, e, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, f, g, ah, l, h, ai, aj int32
	var n, o, ak, p, q, r, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, s, t, aw, u, ax, ay, az, aA, aB, aC, aD, aE, aF, v, aG int32
	var aH, aI, aJ, w, aK, aL, aM, aN, aO, aP, aQ int32
	_, _, _, _, _, _, _ = B, E, G, S, U, am, aE
	x = 1
	*(*uint8)(unsafe.Add(b, _consts[151])) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(b, _consts[152])))
	if y != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, _consts[153])) = 2705
	*(*int32)(unsafe.Add(b, _consts[154])) = 2704
	*(*int32)(unsafe.Add(b, _consts[155])) = 2706
	m.StepsLeft = a - 1
	Fn2280(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[156]))
	if i != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn4480(m, 11252860)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 11250956
	F = *(*int32)(unsafe.Add(b, _consts[157]))
	m.StepsLeft = a - 1
	Fn6156(m, F)
	b = m.M
	a = m.StepsLeft
	j = 0
	*(*int32)(unsafe.Add(b, _consts[157])) = j
	G = 11250940
	H = *(*int32)(unsafe.Add(b, _consts[158]))
	m.StepsLeft = a - 1
	Fn6156(m, H)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[158])) = j
	m.StepsLeft = a - 1
	Fn4480(m, 11250896)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn181(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 1024 {
		goto h
	}
	*(*int32)(unsafe.Add(b, _consts[159])) = 0
	N = *(*int32)(unsafe.Add(b, _consts[160]))
	m.StepsLeft = a - 1
	Fn6156(m, N)
	b = m.M
	a = m.StepsLeft
	O = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	Fn4476(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	Fn4480(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, _consts[163])) = e
	*(*int32)(unsafe.Add(b, _consts[164])) = e
	S = 11250076
	T = *(*int32)(unsafe.Add(b, _consts[125]))
	m.StepsLeft = a - 1
	Fn6156(m, T)
	b = m.M
	a = m.StepsLeft
	U = 11250072
	V = *(*int32)(unsafe.Add(b, _consts[126]))
	m.StepsLeft = a - 1
	Fn6156(m, V)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[126])) = e
	*(*int32)(unsafe.Add(b, _consts[125])) = e
	W = *(*int32)(unsafe.Add(b, _consts[165]))
	m.StepsLeft = a - 1
	Fn4476(m, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, _consts[165]))
	m.StepsLeft = a - 1
	Fn6156(m, Y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn88(m, 11249468, 1429)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn87(m, 11249468)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, _consts[166]))
	m.StepsLeft = a - 1
	Fn6156(m, ab)
	b = m.M
	a = m.StepsLeft
	ac = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	Fn6156(m, ac)
	b = m.M
	a = m.StepsLeft
	ad = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	Fn6156(m, ad)
	b = m.M
	a = m.StepsLeft
	ae = *(*int32)(unsafe.Add(b, _consts[167]))
	m.StepsLeft = a - 1
	Fn4476(m, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, _consts[167]))
	m.StepsLeft = a - 1
	Fn6156(m, ag)
	b = m.M
	a = m.StepsLeft
	f = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 8 {
		goto b
	}
	l = f << 2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[168])))
	if h != 0 {
		goto k
	}
	f = f + 1
	goto i
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn4476(m, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 11250972
	C = *(*int32)(unsafe.Add(b, _consts[156]))
	m.StepsLeft = a - 1
	Fn6156(m, C)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[156])) = 0
	goto f
h:
	k = c << 2
	K = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[169])))
	d = K
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		*(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[169]))) = 0
		c = c + 1
		goto g
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	d = L
	goto l
m:
	m.StepsLeft = a - 1
	Fn4476(m, 11159452)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[170]))
	if n != 0 {
		goto n
	}
o:
	p = *(*int32)(unsafe.Add(b, _consts[171]))
	if p != 0 {
		goto p
	}
q:
	q = *(*int32)(unsafe.Add(b, _consts[172]))
	if q != 0 {
		goto r
	}
s:
	r = 0
	*(*int32)(unsafe.Add(b, _consts[173])) = r
	*(*int32)(unsafe.Add(b, _consts[174])) = r
	m.StepsLeft = a - 1
	Fn4476(m, 11252012)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 11250952
	an = *(*int32)(unsafe.Add(b, _consts[175]))
	m.StepsLeft = a - 1
	Fn6156(m, an)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[175])) = 0
	ao = *(*int32)(unsafe.Add(b, _consts[176]))
	if ao != -1 {
		goto t
	}
u:
	aq = 0
	*(*uint8)(unsafe.Add(b, _consts[177])) = uint8(aq)
	m.StepsLeft = a - 1
	Fn4476(m, 11249224)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4476(m, 11164924)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4476(m, 11164880)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn120(m, 0, 1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4476(m, 11164772)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[178]))
	if s != 0 {
		goto v
	}
w:
	t = *(*int32)(unsafe.Add(b, _consts[179]))
	if t != 0 {
		goto x
	}
y:
	m.StepsLeft = a - 1
	Fn5916(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[180]))
	m.StepsLeft = a - 1
	Fn4476(m, u)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6156(m, u)
	b = m.M
	a = m.StepsLeft
	ay = int32(*(*uint8)(unsafe.Add(b, _consts[181])))
	m.StepsLeft = a - 1
	Fn4624(m, ay, 1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[182])) = 1389
	m.StepsLeft = a - 1
	Fn4476(m, 11248444)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4476(m, 11248488)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4476(m, 11248532)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4476(m, 11253844)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 11253840
	aF = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a - 1
	Fn6156(m, aF)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[82])) = 0
	v = *(*int32)(unsafe.Add(b, _consts[183]))
	if v != 0 {
		goto z
	}
A:
	aH = 0
	*(*uint8)(unsafe.Add(b, _consts[152])) = uint8(aH)
	aI = *(*int32)(unsafe.Add(b, _consts[184]))
	m.StepsLeft = a - 1
	Fn6156(m, aI)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn87(m, 11257200)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, _consts[185]))
	if w != 0 {
		goto B
	}
C:
	m.StepsLeft = a - 1
	Fn87(m, 11164220)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn87(m, 11164248)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn87(m, 11164276)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn87(m, 11164304)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn87(m, 11164332)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn87(m, 11164360)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn87(m, 11164388)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, _consts[186]))
	if g == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, _consts[186])) = ah
	m.StepsLeft = a - 1
	Fn6156(m, g)
	b = m.M
	a = m.StepsLeft
	goto b
k:
	ai = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[168]))) = ai
	m.StepsLeft = a - 1
	Fn6156(m, h)
	b = m.M
	a = m.StepsLeft
	goto j
n:
	m.StepsLeft = a - 1
	Fn6156(m, n)
	b = m.M
	a = m.StepsLeft
	o = 0
	*(*int32)(unsafe.Add(b, _consts[170])) = o
	*(*int32)(unsafe.Add(b, _consts[187])) = o
	ak = *(*int32)(unsafe.Add(b, _consts[173]))
	*(*int32)(unsafe.Add(b, _consts[83])) = ak<<2 - 1
	goto o
p:
	m.StepsLeft = a - 1
	Fn6156(m, p)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, _consts[171])) = 0
	goto q
r:
	m.StepsLeft = a - 1
	Fn6156(m, q)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[172])) = 0
	goto s
t:
	m.StepsLeft = a - 1
	Fn4476(m, 11254932)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[176])) = -1
	goto u
v:
	m.StepsLeft = a - 1
	Fn6156(m, s)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[178])) = 0
	goto w
x:
	m.StepsLeft = a - 1
	Fn6156(m, t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[179])) = 0
	goto y
z:
	*(*int32)(unsafe.Add(b, _consts[183])) = 0
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = a - 1
	Fn6156(m, w)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[185])) = 0
	goto C
}
