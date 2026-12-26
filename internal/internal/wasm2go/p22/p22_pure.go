package p22

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p16"
	"unsafe"
)

func Fn215(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aq, c, ar, as, at, G, w, x, y, au, e, av, q, aw, r int32
	var ax, H, s, ay, z, f, I, J, K, L, A, N, O, P, B, Q int32
	var R, az, k, g, l, aA, S, aB, aC, aD, aE, aF, aG, aH, aI, d int32
	var T, U, V, aJ, n, aK, t, aL, u, aM, W, v, aN, C, h, X int32
	var Y, Z, aa, D, ab, ac, ad, E, ae, af, aO, o, ag, i, p, aP int32
	var ah, aQ, aR, aS, aT, aU, aV, ai, aj, aW, F, ak, al, am, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, an, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, ao, bj, ap, bk, bl int32
	_, _, _, _ = a0, a4, bb, bg
	j = 0
	aq = m.G0
	c = aq - 48
	m.G0 = c
	if l1 == j {
		goto j
	}
k:
	m.StepsLeft = b - 1
	as = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if G != 0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aI == 0 {
		al = j
		goto n
	}
	d = l0
	T = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 43
	m.StepsLeft = b - 1
	V = Fn6136(m, d, U)
	a = m.M
	b = m.StepsLeft
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aJ == U {
		goto p
	}
	n = 0
q:
	if n != 0 {
		goto r
	}
	if d&3 == 0 {
		h = d
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aK == 0 {
		goto s
	}
	t = d + 1
	if t&3 == 0 {
		h = t
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aL == 0 {
		o = t
		goto c
	}
	u = d + 2
	if u&3 == 0 {
		h = u
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aM == 0 {
		o = u
		goto c
	}
	W = 3
	v = d + W
	if v&W == 0 {
		h = v
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aN == 0 {
		o = v
		goto c
	}
	C = d + 4
	if C&3 != 0 {
		o = C
		goto c
	}
	h = C
b:
	X = h - 5
	Y = h - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	D = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = D
		goto t
	}
	ad = aa
	E = D
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aO != 0 {
		ad = af
		E = E + ae
		goto u
	}
	o = af
c:
	ag = o - d
v:
	i = ag
w:
	m.StepsLeft = b - 1
	p = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	ah = p + 16
	if i != 0 {
		goto x
	}
y:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ah))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	aS = Fn4465(m, aR, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto z
	}
g:
	ai = 1
	aj = T + ai
	if n != 0 {
		d = n + ai
		T = aj
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aW
	ak = aj
A:
	if F != 0 {
		goto B
	}
	al = ak
n:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
h:
	if l1 == 0 {
		goto i
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a6 != 7 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+196))
	m.StepsLeft = b - 1
	bb = Fn4453(m, a8, ba, c+32)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+200))
	m.StepsLeft = b - 1
	bg = Fn4453(m, bd, bf, c+16)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
i:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if bi == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bj - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4336(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	if ar == 0 {
		goto f
	}
	goto k
a:
	m.StepsLeft = b
	return
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aX + 1
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+196))
	m.StepsLeft = b - 1
	a0 = Fn4453(m, 11252608, aZ, c+32)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+200))
	m.StepsLeft = b - 1
	a4 = Fn4453(m, 11252608, a3, c+16)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto h
l:
	w = 0
	x = G
	y = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x <= w {
		F = x
		ak = j
		goto A
	}
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(au+y)))
	if e&3 == 0 {
		f = e
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av == 0 {
		goto D
	}
	q = e + 1
	if q&3 == 0 {
		f = q
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aw == 0 {
		k = q
		goto e
	}
	r = e + 2
	if r&3 == 0 {
		f = r
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ax == 0 {
		k = r
		goto e
	}
	H = 3
	s = e + H
	if s&H == 0 {
		f = s
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ay == 0 {
		k = s
		goto e
	}
	z = e + 4
	if z&3 != 0 {
		k = z
		goto e
	}
	f = z
d:
	I = f - 5
	J = f - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	L = I + K
	A = J + K
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = A
		goto E
	}
	P = L
	B = A
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P + Q
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if az != 0 {
		P = R
		B = B + Q
		goto F
	}
	k = R
e:
	g = k - e
G:
	m.StepsLeft = b - 1
	l = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	S = l + 16
	if g != 0 {
		goto H
	}
I:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(g+S))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	aC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	aD = Fn4465(m, aC, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto J
	}
K:
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	w = w + 1
	x = aH
	y = y + 4
	goto C
D:
	g = 0
	goto G
H:
	base.MemoryCopy(m, S, e, g)
	goto I
J:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4610(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto K
p:
	n = V
	goto q
r:
	i = n - d
	goto w
s:
	ag = 0
	goto v
x:
	base.MemoryCopy(m, ah, d, i)
	goto y
z:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4610(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, X, f, G, g, Y, h, Z, H, aa, I, J, K, ab, ac, L int32
	var e, i, ad, j, k, N, l, ae, n, af, O, ag, P, Q, R, ah int32
	var ai, aj, ak, al, o, am, p, an, q, ao, ap, S, r, aq, ar, as int32
	var at, s, au, t, av, u, aw, ax, v, T, ay, az, w, aA, x, aB int32
	var y, aC, aD, U, z, aE, aF, c, aG, A, aH, B, aI, aJ, C, V int32
	var aK, aL, aM, aN, D, aO, E, aP, aQ, F, W, aR, aS int32
	d = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(uint32(d) < uint32(X)) {
		m.StepsLeft = b
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = G + 2
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(Y) {
		I = g
		J = f
		K = G
		goto d
	}
	h = g
e:
	m.StepsLeft = b - 1
	Fn4634(m, l0, h)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = h
	J = H
	K = aa
d:
	ab = 23331
	*(*uint16)(unsafe.Add(a, uint32(J+K)+16)) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = I
	L = *(*int32)(unsafe.Add(a, uint32(l1+12+d<<2)))
	e = 0
	i = L + 12
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(e) < uint32(ad) {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(aB) {
		U = w
		z = x
		goto i
	}
	y = x
j:
	m.StepsLeft = b - 1
	Fn4634(m, l0, y)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = aD
	z = y
i:
	aE = 93
	*(*uint8)(unsafe.Add(a, uint32(U+z+15))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = z
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 != 0 {
		goto k
	}
	if c == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = aN + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(aO) {
		F = D
		W = c
		goto m
	}
	E = D
n:
	m.StepsLeft = b - 1
	Fn4634(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = E
	W = aQ
m:
	aR = 32
	*(*uint8)(unsafe.Add(a, uint32(F+W+15))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = F
o:
	d = d + 1
	goto b
c:
	h = 2
	goto e
a:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if e != 0 {
		goto p
	}
q:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	Fn342(m, l0, aj, l2)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if al != 0 {
		goto r
	}
s:
	e = e + 1
	i = i + 4
	goto f
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = N + 2
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(ae) {
		P = l
		Q = k
		R = N
		goto u
	}
	n = l
v:
	m.StepsLeft = b - 1
	Fn4634(m, l0, n)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = n
	Q = O
	R = ag
u:
	ah = 8236
	*(*uint16)(unsafe.Add(a, uint32(Q+R)+16)) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = P
	goto q
t:
	n = 2
	goto v
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(an) {
		S = o
		r = p
		goto x
	}
	q = p
y:
	m.StepsLeft = b - 1
	Fn4634(m, l0, q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = ap
	r = q
x:
	aq = 40
	*(*uint8)(unsafe.Add(a, uint32(S+r+15))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = r
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn329(m, l0, as, 0, l2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(av) {
		v = t
		T = s
		goto A
	}
	u = t
B:
	m.StepsLeft = b - 1
	Fn4634(m, l0, u)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = u
	T = ax
A:
	ay = 41
	*(*uint8)(unsafe.Add(a, uint32(v+T+15))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = v
	goto s
w:
	q = 1
	goto y
z:
	u = 1
	goto B
h:
	y = 1
	goto j
k:
	if c == 0 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aG + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(aH) {
		C = A
		V = c
		goto D
	}
	B = A
E:
	m.StepsLeft = b - 1
	Fn4634(m, l0, B)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = B
	V = aJ
D:
	aK = 10
	*(*uint8)(unsafe.Add(a, uint32(C+V+15))) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = C
	m.StepsLeft = b - 1
	Fn334(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto o
C:
	B = 1
	goto E
l:
	E = 1
	goto n
}
func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, x, d, ah, e, ai, y, aj, z, A, B, C, ak, al, f, D int32
	var g, am, h, an, E, ao, F, G, H, I, ap, i, J, j, aq, k int32
	var ar, K, as, L, N, O, l, at, n, P, o, au, p, av, Q, aw int32
	var R, S, T, U, q, V, r, ax, s, ay, W, az, X, Y, Z, aa int32
	var t, ab, u, aA, v, aB, ac, aC, ad, ae, af, ag, aD, w, aE int32
	var aF, aG, aH, aI, aJ, aK int64
	if l1&1 != 0 {
		goto e
	}
	if l1&2 != 0 {
		goto f
	}
	if l1&4 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = J + 8
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(aq) {
		L = j
		N = i
		O = J
		goto i
	}
	k = j
j:
	m.StepsLeft = b - 1
	Fn4634(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = k
	N = K
	O = as
i:
	*(*int64)(unsafe.Add(a, uint32(N+O)+16)) = 2334399943808742000
	l = L
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = l
g:
	if uint32(l2-1) < 2 {
		goto c
	}
	if l1&4096 != 0 {
		goto k
	}
	if l1&2048 != 0 {
		goto l
	}
	if l1&1024 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = ab + 12
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(aA) {
		ad = u
		ae = t
		af = ab
		goto n
	}
	v = u
o:
	m.StepsLeft = b - 1
	Fn4634(m, l0, v)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = v
	ae = ac
	af = aC
n:
	ag = ae + af
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = aD
	aK = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = aK
	w = ad
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = w
c:
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x + 7
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(ah) {
		z = d
		A = c
		B = x
		goto q
	}
	e = d
r:
	m.StepsLeft = b - 1
	Fn4634(m, l0, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = e
	A = y
	B = aj
q:
	C = A + B
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(C)+19)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = al
	l = z
	goto b
p:
	e = 7
	goto r
a:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = D + 10
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(am) {
		F = g
		G = f
		H = D
		goto t
	}
	h = g
u:
	m.StepsLeft = b - 1
	Fn4634(m, l0, h)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = h
	G = E
	H = ao
t:
	I = G + H
	ap = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(I)+24)) = uint16(ap)
	aF = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = aF
	l = F
	goto b
s:
	h = 10
	goto u
h:
	k = 8
	goto j
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = P + 13
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(au) {
		R = o
		S = n
		T = P
		goto w
	}
	p = o
x:
	m.StepsLeft = b - 1
	Fn4634(m, l0, p)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = p
	S = Q
	T = aw
w:
	U = S + T
	aG = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(U)+21)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = aH
	w = R
	goto d
v:
	p = 13
	goto x
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = V + 15
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(ax) {
		X = r
		Y = q
		Z = V
		goto z
	}
	s = r
A:
	m.StepsLeft = b - 1
	Fn4634(m, l0, s)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = s
	Y = W
	Z = az
z:
	aa = Y + Z
	aI = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(aa)+23)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = aJ
	w = X
	goto d
y:
	s = 15
	goto A
m:
	v = 12
	goto o
}
func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, al, r, am, d, s, j, F, G, H, an, ao, k, ap, aq, t int32
	var I, ar, as, J, at, au, K, e, L, l, N, O, P, Q, c, av int32
	var R, S, n, T, aw, ax, U, h, o, f, V, ay, W, X, Y, g int32
	var az, aA, i, p, Z, aB, aC, aa, ab, u, ac, v, w, x, q, ad int32
	var y, z, A, B, ae, aD, af, ag, ah, aE, C, D, ai, aF, aj int32
	var ak, aG, aH, aI float32
	E = 0
	al = m.G0
	r = al - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = am
	s = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	F = j - 9
	G = 0
	if base.B2i32(31 < uint32(F))|base.B2i32(int32(1)<<(uint(F)%32)&-2139095039 == G) == G {
		goto l
	}
	if j == 71 {
		goto m
	}
	t = d
	I = j
n:
	switch I - 43 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+212)) = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = e + K
	l = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 255
	if base.B2i32(uint32((l-48)&N) < 10)|base.B2i32(uint32((l&223-65)&N) < 26) != 0 {
		goto d
	}
	O = l - 43
	if int32(1)<<(uint(O)%32)&21 != 0 {
		goto r
	}
	P = 0
s:
	if base.B2i32(l == 95)|P != 0 {
		goto d
	}
	Q = 1
	m.StepsLeft = b - 1
	c = Fn4618(m, Q, e+Q)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if e != 0 {
		goto t
	}
u:
	if e <= 5 {
		goto v
	}
	R = 0
	A = R
	B = R
e:
	m.StepsLeft = b - 1
	ae = Fn681(m, c, l4, r+12)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if ae != 0 {
		goto w
	}
	af = A
x:
	ag = base.B2i32(af == 0)
	ah = B
y:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	C = ah
f:
	D = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aF != 41 {
		goto g
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai + aj
	D = D - aj
	goto z
l:
	H = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	d = H
	s = s + base.B2i32(j == 40)
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = J
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	m.StepsLeft = b - 1
	at = Fn594(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = J - at
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	m.StepsLeft = b - 1
	ar = Fn594(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = ar
	goto f
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if an != 77 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ao != 84 {
		goto c
	}
	k = d + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ap - 43 {
	case 0, 2:
	default:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = k
	I = aq
	goto n
a:
	m.StepsLeft = b
	return 0
v:
	n = 0
	T = 9184304
	m.StepsLeft = b - 1
	aw = Fn501(m, 8513777, c)
	a = m.M
	b = m.StepsLeft
	if aw == n {
		i = T
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn501(m, 8405533, c)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		i = T
		goto b
	}
	ak = base.F32_convert_i32_s(int32(-1))
	U = 0
	h = U
	o = U
	f = 9164224
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != 0 {
		goto B
	}
	if h != 0 {
		i = o
		goto b
	}
	g = 9184320
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az == 0 {
		goto D
	}
	aH = *(*float32)(unsafe.Add(a, uint32(g+8)))
	if base.F32_eq(ak, aH) != 0 {
		goto E
	}
F:
	g = g + 16
	goto C
d:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + S
	e = e + S
	goto q
r:
	P = base.B2i32(uint32(O) <= 4)
	goto s
t:
	base.MemoryCopy(m, c, K, e)
	goto u
h:
	if p == 0 {
		A = n
		B = n
		goto e
	}
	aI = *(*float32)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 2
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = aB
	m.StepsLeft = b - 1
	Fn494(m, l2, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aa = base.I32_trunc_sat_f32_s(aI) + Z*-3600
	ab = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(u == ab)|base.B2i32(u != ac) != 0 {
		y = u
		z = ac
		goto i
	}
	v = 8533577
	w = c + 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if q == 0 {
		y = q
		z = x
		goto i
	}
	ad = 1
	if q == x {
		v = v + ad
		w = w + ad
		goto G
	}
	y = q
	z = x
i:
	if y-z != 0 {
		ag = ab
		ah = aa
		goto y
	}
	A = 1
	B = aa
	goto e
j:
	p = f
	goto h
b:
	p = i
	goto h
B:
	m.StepsLeft = b - 1
	ay = Fn501(m, c, V)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto H
	}
	X = h
	Y = o
I:
	h = X
	o = Y
	f = f + 16
	goto A
H:
	if 1&base.B2i32(h == 0) != 0 {
		goto j
	}
	aG = *(*float32)(unsafe.Add(a, uint32(f+8)))
	if base.F32_eq(aG, ak) != 0 {
		goto j
	}
	if h != 0 {
		goto J
	}
	W = f
K:
	X = 1
	Y = W
	goto I
J:
	W = o
	goto K
D:
	i = 0
	goto b
E:
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aA == n {
		i = g
		goto b
	}
	goto F
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ae
	af = 1
	goto x
L:
	m.G0 = r + 16
	m.StepsLeft = b
	return C
g:
	goto L
}
func Fn691(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, F, d, g, G, h, l, H, I, n, o, p, J, K, q, L int32
	var r, s, t, N, O, u, v, w, i, x, P, Q, f, R, y, S int32
	var c, T, U, z, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, A, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, B, aB, aC, aD, aE int32
	var aF, aG, C, aH, aI, aJ, aK, aL, j, aM, aN, aO, D, aP, aQ, aR int64
	var aS, aT, aU, k, aV, aW, aX, E, aY, aZ int64
	e = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(e)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto i
	}
	if g == 0 {
		goto c
	}
	h = l0 + 48
	l = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch H - l {
	case 0:
		n = e
		o = l
		goto d
	default:
	case 3:
		goto j
	}
	p = 1
	m.StepsLeft = b - 1
	J = Fn2822(m, h, d+12, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		u = h
		v = p
		goto k
	}
	q = 0
l:
	if g != 2 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch L - 2 {
	case 0:
		goto m
	case 1:
		r = 1
		goto e
	default:
	}
	s = 2
	t = l0 - -64
	m.StepsLeft = b - 1
	N = Fn2819(m, t, d+11, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	u = t
	v = s
k:
	w = u
	i = v
	x = 9
n:
	m.StepsLeft = b - 1
	Fn2807(m, x, i, 0, i, w)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	y = Fn670(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn487(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = y
	aH = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	Fn462(m, c, aH)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn4431(m, 9)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if W == 1 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4434(m, z)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn2860(m, l1, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn2860(m, l1, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2860(m, l1, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn2860(m, l1, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn2860(m, l1, aw-1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn2860(m, l1, ay-1900)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(c)))
	aS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aU = Fn451(m, aR, aS, aT, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2860(m, l1, base.I32_wrap_i64(aU))
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)))
	aV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if k&3 == 0 {
		goto p
	}
h:
	B = 8643488
q:
	aZ = int64(*(*int32)(unsafe.Add(a, uint32(B+base.I32_wrap_i64(aV)<<2))))
	m.StepsLeft = b - 1
	Fn2860(m, l1, base.I32_wrap_i64(aW+aZ-1))
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn2860(m, l1, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
r:
	m.StepsLeft = b - 1
	Fn488(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
c:
	Q = m.G0
	f = Q - 16
	m.G0 = f
	m.StepsLeft = b - 1
	R = Fn5974(m, f)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto s
	}
	aG = *(*int64)(unsafe.Add(a, uint32(f)))
	C = aG
t:
	m.G0 = f + 16
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(C)
	goto g
b:
	if q == 0 {
		goto g
	}
	goto c
i:
	m.StepsLeft = b - 1
	Fn2806(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		w = e
		i = e
		x = 1
		goto n
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	q = o
	goto l
j:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	n = I
	o = 0
	goto d
e:
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(r)
	goto b
m:
	r = 0
	goto e
s:
	m.StepsLeft = b - 1
	aF = Fn5978(m, 0)
	a = m.M
	b = m.StepsLeft
	C = aF
	goto t
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8515058, 6, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8456137, 6, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8435535, 7, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8394424, 7, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8450925, 6, af-1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8445637, 7, ah-1900)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aL = Fn451(m, aI, aJ, aK, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8394316, 7, base.I32_wrap_i64(aL))
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)))
	aM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if j&3 == 0 {
		goto u
	}
v:
	A = 8643488
w:
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(aM)<<2))))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8394308, 7, base.I32_wrap_i64(aN+aQ-1))
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8400738, 8, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto r
u:
	aO = base.I64_rem_s(j, int64(400))
	D = 0
	aP = base.I64_rem_s(j, int64(100))
	if base.B2i32(aO == D)|base.B2i32(aP != D) != 0 {
		A = 8643424
		goto w
	}
	goto v
p:
	aX = base.I64_rem_s(k, int64(400))
	E = 0
	aY = base.I64_rem_s(k, int64(100))
	if base.B2i32(aX == E)|base.B2i32(aY != E) != 0 {
		B = 8643424
		goto q
	}
	goto h
	goto h
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, f, o, d, L, N, O, p, q, r, c, P, Q, j, R int32
	var k, s, S, T, t, u, U, V, W, v, X, Y, Z, aa, ab, ac int32
	var ad, w, x, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, e, ap int32
	var g, y, z, aq, l, ar, as, A, at, B, au, n int32
	var C, D, E, F, G, H, I, J, av, aw, ax, ay, az, aA, aB, h int64
	var aC, aD int64
	_ = as
	i = 0
	K = m.G0
	f = K - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = o - 8
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L == i {
		goto g
	}
	p = f + 28
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	if q != 0 {
		goto h
	}
	r = 9004296
i:
	m.StepsLeft = b - 1
	c = Fn596(m, l1, l2, p, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn694(m, p)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if j == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(k)+8)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	if s != 0 {
		goto j
	}
	t = 32
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = base.I32_extend8_s(t)
	u = 0
	m.StepsLeft = b - 1
	Fn5906(m, u, 2, 8434820, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn488(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	n = u
e:
	m.G0 = f + 32
	m.StepsLeft = b
	return n
g:
	N = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn702(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		n = i
		goto e
	}
b:
	m.StepsLeft = b
	return 0
h:
	r = q
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 72
	base.MemoryCopy(m, W+v, c+v, int32(104))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(X)+196)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(Z)+204)) = 0
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	if C != -9999999 {
		goto l
	}
m:
	D = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if D != -9999999 {
		goto n
	}
o:
	E = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if E != -9999999 {
		goto p
	}
q:
	F = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if F == -9999999 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = F
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if G != -9999999 {
		goto r
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = I
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ae)+40)) = I
c:
	J = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if J != -9999999 {
		goto s
	}
t:
	av = *(*int64)(unsafe.Add(a, uint32(c)))
	if av != 1970 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aw != 1 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if ax != 1 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if ay != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if az != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if aA != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if aB != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if ah != 1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn463(m, ak, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn488(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn486(m, an, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = m.G0
	g = ap - 16
	m.G0 = g
	h = *(*int64)(unsafe.Add(a, uint32(e)+176))
	y = *(*int32)(unsafe.Add(a, uint32(e)+68))
	z = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+216))
	switch aq - 1 {
	case 0, 1:
		goto u
	case 2:
		goto v
	default:
	}
	m.StepsLeft = b - 1
	Fn460(m, e, h)
	a = m.M
	b = m.StepsLeft
f:
	A = 1
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = z
	m.G0 = g + 16
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(at)+196)) = B
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, au+72, B, int32(104))
	n = 1
	goto e
j:
	t = s
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = C
	goto m
n:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = D
	goto o
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = E
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = G
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if H == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(x)+40)) = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = H
	goto c
s:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(af)+48)) = J
	goto t
v:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	ar = *(*int32)(unsafe.Add(a, uint32(e)+64))
	m.StepsLeft = b - 1
	as = Fn481(m, h, ar, g+12, l, l)
	a = m.M
	b = m.StepsLeft
	aC = *(*int64)(unsafe.Add(a, uint32(e)+176))
	aD = int64(*(*int32)(unsafe.Add(a, uint32(g)+12)))
	m.StepsLeft = b - 1
	Fn460(m, e, aC+aD)
	a = m.M
	b = m.StepsLeft
	goto f
u:
	m.StepsLeft = b - 1
	Fn460(m, e, base.I64_extend_i32_s(y*3600)+(h+base.I64_extend_i32_s(z)))
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn731(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, u, v, aa, ab, q, ac, ad, ae, e, af, c, ag, E, ah, ai int32
	var aj, ak, i, F, G, al, w, am, an, H, ao, ap, aq, j, I, J int32
	var ar, x, as, at, K, g, au, k, r, av, l, L, N, aw, y, ax int32
	var ay, O, az, aA, aB, aC, aD, d, aE, aF, aG, aH, P, aI, aJ, n int32
	var Q, R, aK, z, aL, aM, S, T, aN, aO int32
	var s, aP, aQ, U, h, V, W, aR, aS, aT, aU, aV, o, aW, aX, A int64
	var aY, B, X, aZ, a0, a1, Y, C, a2, Z, a3, a4, a5, a6, a7, a8 int64
	var a9, p, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, bk, t, bl int64
	var bm int64
	_, _, _, _ = an, at, ay, aM
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = D - 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q-8))))
	if ac == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(q-16)))
	af = *(*int32)(unsafe.Add(a, uint32(q-12)))
	if af == 2 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn490(m, v)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aF == 0 {
		goto i
	}
j:
	base.MemoryCopy(m, d+72, e, int32(104))
k:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	m.StepsLeft = b - 1
	Fn486(m, d, P)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = m.G0
	n = aJ - 16
	m.G0 = n
	t = *(*int64)(unsafe.Add(a, uint32(d)+176))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+68))
	R = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+216))
	switch aK - 1 {
	case 0, 1:
		goto l
	case 2:
		goto m
	default:
	}
	m.StepsLeft = b - 1
	Fn460(m, d, t)
	a = m.M
	b = m.StepsLeft
b:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = R
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 0
	T = d
n:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn488(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	m.StepsLeft = b
	return
f:
	aa = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	Fn702(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
g:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn702(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	c = Fn490(m, v)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	ah = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if ah == E {
		goto o
	}
p:
	base.MemoryCopy(m, c+72, e, int32(104))
	m.StepsLeft = b - 1
	Fn486(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = m.G0
	i = ak - 16
	m.G0 = i
	s = *(*int64)(unsafe.Add(a, uint32(c)+176))
	F = *(*int32)(unsafe.Add(a, uint32(c)+68))
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	al = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch al - 1 {
	case 0, 1:
		goto q
	case 2:
		goto r
	default:
	}
	m.StepsLeft = b - 1
	Fn460(m, c, s)
	a = m.M
	b = m.StepsLeft
c:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	m.G0 = i + 16
s:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if aB == 3 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	T = c
	goto n
v:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+68))
	base.MemoryFill(m, c+72, int32(0), int32(104))
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	if ao != 0 {
		goto w
	}
	h = 1
x:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = U * h
	V = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = V * h
	W = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = W * h
	if base.B2i32(U|(V|W) == 0) == 0 {
		goto y
	}
z:
	aR = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if aR == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	g = Fn493(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = g + 48
	r = g + 40
	A = *(*int64)(unsafe.Add(a, uint32(k)))
	if A < 0 {
		goto B
	}
	C = A
C:
	if 1000000 <= uint64(C) {
		goto D
	}
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	a7 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	a8 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	p = a9 + h*(a7*60+a6*3600+a8)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = p
	av = m.G0
	l = av - 16
	m.G0 = l
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	N = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch aw - 1 {
	case 0, 1:
		goto F
	case 2:
		goto G
	default:
	}
	m.StepsLeft = b - 1
	Fn460(m, c, p)
	a = m.M
	b = m.StepsLeft
d:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = N
	m.G0 = l + 16
	bc = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bd = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bc + bd*h
	m.StepsLeft = b - 1
	Fn484(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn486(m, c, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn492(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
H:
	m.StepsLeft = b - 1
	Fn484(m, c)
	a = m.M
	b = m.StepsLeft
	goto s
o:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if ai == 0 {
		goto v
	}
	goto p
r:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	am = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	an = Fn481(m, s, am, i+12, w, w)
	a = m.M
	b = m.StepsLeft
	aP = *(*int64)(unsafe.Add(a, uint32(c)+176))
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	m.StepsLeft = b - 1
	Fn460(m, c, aP+aQ)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	m.StepsLeft = b - 1
	Fn460(m, c, base.I64_extend_i32_s(F*3600)+(s+base.I64_extend_i32_s(G)))
	a = m.M
	b = m.StepsLeft
	goto c
w:
	h = -1
	goto x
y:
	m.StepsLeft = b - 1
	Fn486(m, c, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto z
A:
	aS = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	aU = *(*int64)(unsafe.Add(a, uint32(e)+40))
	aV = *(*int64)(unsafe.Add(a, uint32(c)+176))
	o = aV + h*(aT*60+aS*3600+aU)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = o
	aq = m.G0
	j = aq - 16
	m.G0 = j
	I = *(*int32)(unsafe.Add(a, uint32(c)+68))
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch ar - 1 {
	case 0, 1:
		goto I
	case 2:
		goto J
	default:
	}
	m.StepsLeft = b - 1
	Fn460(m, c, o)
	a = m.M
	b = m.StepsLeft
e:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = J
	m.G0 = j + 16
	goto H
J:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	as = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	at = Fn481(m, o, as, j+12, x, x)
	a = m.M
	b = m.StepsLeft
	aW = *(*int64)(unsafe.Add(a, uint32(c)+176))
	aX = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
	m.StepsLeft = b - 1
	Fn460(m, c, aW+aX)
	a = m.M
	b = m.StepsLeft
	goto e
I:
	m.StepsLeft = b - 1
	Fn460(m, c, base.I64_extend_i32_s(I*3600)+(o+base.I64_extend_i32_s(J)))
	a = m.M
	b = m.StepsLeft
	goto e
B:
	aY = *(*int64)(unsafe.Add(a, uint32(r)))
	B = -1
	X = 1000000
	aZ = base.I64_div_u_s(A^B, X)
	*(*int64)(unsafe.Add(a, uint32(r))) = aY + (aZ ^ B)
	a0 = *(*int64)(unsafe.Add(a, uint32(k)))
	a1 = base.I64_rem_s(a0^B, X)
	Y = 999999 - a1
	*(*int64)(unsafe.Add(a, uint32(k))) = Y
	C = Y
	goto C
D:
	a2 = *(*int64)(unsafe.Add(a, uint32(r)))
	Z = 1000000
	a3 = base.I64_div_u_s(C, Z)
	*(*int64)(unsafe.Add(a, uint32(r))) = a2 + a3
	a4 = *(*int64)(unsafe.Add(a, uint32(k)))
	a5 = base.I64_rem_s(a4, Z)
	*(*int64)(unsafe.Add(a, uint32(k))) = a5
	goto E
G:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	ax = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	ay = Fn481(m, p, ax, l+12, y, y)
	a = m.M
	b = m.StepsLeft
	ba = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(l)+12)))
	m.StepsLeft = b - 1
	Fn460(m, c, ba+bb)
	a = m.M
	b = m.StepsLeft
	goto d
F:
	m.StepsLeft = b - 1
	Fn460(m, c, base.I64_extend_i32_s(L*3600)+(p+base.I64_extend_i32_s(N)))
	a = m.M
	b = m.StepsLeft
	goto d
t:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn464(m, c, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto u
K:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+68))
	base.MemoryFill(m, d+72, int32(0), int32(104))
	if aH != 0 {
		goto L
	}
	f = 1
M:
	be = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = f * be
	bf = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = bf * f
	bg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = bg * f
	bh = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = bh * f
	bi = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = bi * f
	bj = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = bj * f
	bk = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = bk * f
	goto k
i:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aG == 0 {
		goto K
	}
	goto j
L:
	f = -1
	goto M
m:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	aL = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	aM = Fn481(m, t, aL, n+12, z, z)
	a = m.M
	b = m.StepsLeft
	bl = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bm = int64(*(*int32)(unsafe.Add(a, uint32(n)+12)))
	m.StepsLeft = b - 1
	Fn460(m, d, bl+bm)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	m.StepsLeft = b - 1
	Fn460(m, d, base.I64_extend_i32_s(Q*3600)+(t+base.I64_extend_i32_s(R)))
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn789(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, u, b, v, h, w, x, j, k, y, z, A, l, B, C, D int32
	var E, F, G, H, e, i, I, J, K, L, N, O, P, Q, R, S int32
	var f, T, U, V, n, W, X, Y, Z, aa, ab, g, ac, ad, o, p int32
	var ae, af, ag, q, r, ah, ai, aj, s, ak, al, am, t, an, ao, ap int32
	var aq, ar, as, at int32
	d = 0
	u = m.G0
	b = u - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+68))) = h
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 96
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	j = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	k = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	m.StepsLeft = c - 1
	y = Fn2834(m, v, 8462878, b+48)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+40))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	m.StepsLeft = c - 1
	C = Fn2834(m, A, 8462892, b+16)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	m.StepsLeft = c - 1
	F = Fn2834(m, E, 8462868, b)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4553(m, 8413390, 0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e-24))) = 0
	i = e - 32
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	f = S - 8
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(W-8)))
	if X != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = c - 1
	Fn702(m, Y)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	Fn788(m, i, ar, as)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = c - 1
	Fn4545(m, 8192, 8511892, 0)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.StepsLeft = c - 1
	P = Fn787(m, i, L, N, O, b+96)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
	goto b
g:
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = c - 1
	Fn702(m, U)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = c - 1
	g = Fn487(m)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, g, ad, int32(224))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p != 0 {
		goto h
	}
	q = o
i:
	r = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if r != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	*(*int32)(unsafe.Add(a, uint32(e-28))) = aj
	s = 16
	ak = *(*int32)(unsafe.Add(a, uint32(ab-s)))
	m.StepsLeft = c - 1
	al = Fn493(m, ak)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e-s))) = al
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	ao = *(*int32)(unsafe.Add(a, uint32(an-8)))
	m.StepsLeft = c - 1
	ap = Fn490(m, ao)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e-20))) = ap
	goto d
h:
	m.StepsLeft = c - 1
	ae = Fn4619(m, p)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = ae
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	q = ag
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = r
	goto k
}
func Fn805(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bx, an, ao, k, d, K, by, dO, dP, dQ, dR, dS, dT, dU, dV, t int32
	var bz, B, dW, bA, ap, dX, bB, aq, dY, bC, ar, dZ, bD, as, d0, bE int32
	var at, d1, bF, bG, d2, au, bH, d3, bI, bJ, V, d4, av, d5, d6, A int32
	var bK, bL, W, L, d7, bM, bN, aw, ax, bO, bP, d8, d9, bQ, X, bR int32
	var Y, bS, ea, bT, bU, bV, bW, eb, ec, bX, ed, ee, ef, eg, eh, bY int32
	var ay, az, bZ, l, e, N, b0, ei, ej, ek, el, em, en, eo, ep, u int32
	var b1, C, eq, b2, aA, er, b3, aB, es, b4, aC, et, b5, aD, eu, b6 int32
	var aE, ev, b7, b8, ew, aF, b9, ex, ca, cb, Z, ey, aG, ez, eA, D int32
	var cc, cd, aa, O, eB, ce, cf, aH, aI, cg, ch, eC, eD, ci, ab, cj int32
	var ac, ck, eE, cl, cm, cn, co, eF, eG, cp, eH, eI, eJ, cq, aJ, aK int32
	var cr, n, f, P, cs, eK, eL, eM, eN, eO, eP, eQ, eR, v, ct, E int32
	var eS, cu, aL, eT, cv, aM, eU, cw, aN, eV, cx, aO, eW, cy, aP, eX int32
	var cz, cA, eY, aQ, cB, eZ, cC, cD, ad, e0, aR, e1, e2, F, cE, cF int32
	var ae, Q, e3, cG, cH, aS, aT, cI, cJ, e4, e5, cK, af, cL, ag, cM int32
	var e6, cN, cO, cP, cQ, e7, e8, cR, e9, fa, fb, cS, aU, aV, cT, o int32
	var g, R, cU, fc, fd, fe, ff, fg, fh, fi, fj, w, cV, G, fk, cW int32
	var aW, fl, cX, aX, fm, cY, aY, fn, cZ, aZ, fo, c0, a0, fp, c1, c2 int32
	var fq, a1, c3, fr, c4, c5, ah, fs, a2, ft, fu, ai, p, fv, a3, fw int32
	var fx, fy, c6, fz, fA, fB, fC, a4, a5, c7, q, h, S, c8, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, x, c9, H, fL, da, a6, fM, db, a7, fN int32
	var dc, a8, fO, dd, a9, fP, de, ba, fQ, df, dg, fR, bb, dh, fS, di int32
	var dj, aj, fT, bc, fU, fV, ak, fW, dk, bd, be, dl, r, i, T, dm int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, y, dn, I, f5, do, bf, f6, dp int32
	var bg, f7, dq, bh, f8, dr, bi, f9, ds, bj, ga, dt, du, gb, bk, dv int32
	var gc, dw, dx, al, gd, bl, ge, gf, bm, dy, bn, bo, dz, s, j, U int32
	var dA, gg, gh, gi, gj, gk, gl, gm, gn, z, dB, J, gp, dC, bp, gq int32
	var dD, bq, gr, dE, br, gs, dF, bs, gt, dG, bt, gu, dH, dI, gv, bu int32
	var dJ, gw, dK, dL, am, gx, bv, gy, gz, bw, dM, dN, c int32
	bx = 0
	an = 8401593
	ao = 5
	k = 5381
	d = bx
	K = bx
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = ao + K
	if 8 <= uint32(by) {
		goto al
	}
	B = an - K
	switch by - 1 {
	case 0:
		goto am
	case 1:
		bE = k
		at = B
		goto n
	case 2:
		goto an
	case 3:
		bC = k
		ar = B
		goto o
	case 4:
		goto ao
	case 5:
		bA = k
		ap = B
		goto p
	case 6:
		goto ap
	default:
		au = k
	}
aq:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bI = bH + (d3|au)<<2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ == -1 {
		goto as
	}
	V = bJ + bH
	d4 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if d4 != au|-2147483648 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if av == 0 {
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if d5 != ao {
		goto d
	}
	m.StepsLeft = b - 1
	d6 = Fn6131(m, av+16, an, ao)
	a = m.M
	b = m.StepsLeft
	if d6 == 0 {
		A = V
		goto q
	}
d:
	bI = V + 12
	goto ar
b:
	m.StepsLeft = b
	return 0
at:
	if A == 0 {
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bK == 8 {
		goto au
	}
	bY = bK
av:
	if bY != 1 {
		goto b
	}
aw:
	ay = 8498334
	az = 3
	bZ = 0
	l = 5381
	e = bZ
	N = bZ
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = az + N
	if 8 <= uint32(b0) {
		goto ay
	}
	C = ay - N
	switch b0 - 1 {
	case 0:
		goto az
	case 1:
		b6 = l
		aE = C
		goto r
	case 2:
		goto aA
	case 3:
		b4 = l
		aC = C
		goto s
	case 4:
		goto aB
	case 5:
		b2 = l
		aA = C
		goto t
	case 6:
		goto aC
	default:
		aF = l
	}
aD:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ca = b9 + (ex|aF)<<2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb == -1 {
		goto aF
	}
	Z = cb + b9
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if ey != aF|-2147483648 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if aG == 0 {
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if ez != az {
		goto e
	}
	m.StepsLeft = b - 1
	eA = Fn6131(m, aG+16, ay, az)
	a = m.M
	b = m.StepsLeft
	if eA == 0 {
		D = Z
		goto u
	}
e:
	ca = Z + 12
	goto aE
al:
	dO = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	dP = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	dR = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))))
	dS = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	dT = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	dU = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	dV = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	t = 33
	bz = 8
	k = dO + (dP+(dQ+(dR+(dS+(dT+(dU+(dV+k*t)*t)*t)*t)*t)*t)*t)*t
	d = d + bz
	K = K - bz
	goto ak
v:
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	au = d2 + bF*33
	goto aq
n:
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bF = d1 + bE*33
	bG = at + 1
	goto v
w:
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bE = d0 + bD*33
	at = as + 1
	goto n
o:
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bD = dZ + bC*33
	as = ar + 1
	goto w
x:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bC = dY + bB*33
	ar = aq + 1
	goto o
p:
	dX = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bB = dX + bA*33
	aq = ap + 1
	goto x
ap:
	dW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	bA = dW + k*33
	ap = an - K + 1
	goto p
am:
	bF = k
	bG = B
	goto v
an:
	bD = k
	as = B
	goto w
ao:
	bB = k
	aq = B
	goto x
q:
	goto at
as:
	A = 0
	goto q
a:
	m.StepsLeft = b
	return c
au:
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	W = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	if W != L {
		goto aG
	}
	bT = bL
aH:
	bU = bT - 8
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV == 0 {
		c = 0
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bW != 0 {
		goto aI
	}
	bX = bV
aJ:
	m.StepsLeft = b - 1
	ed = Fn490(m, bX)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ed
	ef = *(*int32)(unsafe.Add(a, uint32(A)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eg
	goto aw
aK:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	bY = eh
	goto av
aG:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if d7&1 != 0 {
		goto aL
	}
	bQ = W
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	bR = base.B2i32(X == L)
	if X == L {
		Y = bR
		goto f
	}
	if X != 0 {
		bQ = X
		goto aM
	}
	Y = bR
f:
	bS = Y
aN:
	if bS == 0 {
		goto aK
	}
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	bT = ea
	goto aH
aL:
	bM = *(*int32)(unsafe.Add(a, uint32(W)+268))
	if bM == 0 {
		goto aO
	}
	bN = bM + 1
	aw = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = bN - 1
	bO = 0
	bP = base.B2i32(ax != bO)
	if ax == bO {
		Y = bP
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(W)+284))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+aw)))
	if d9 != L {
		bN = ax
		aw = aw + 4
		goto aP
	}
	Y = bP
	goto f
aO:
	bS = 0
	goto aN
aI:
	m.StepsLeft = b - 1
	Fn488(m, bW)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb == 0 {
		ec = *(*int32)(unsafe.Add(a, uint32(bU)))
		bX = ec
		goto aJ
	}
c:
	m.StepsLeft = b
	return 0
aQ:
	if D == 0 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if cc == 8 {
		goto aR
	}
	cq = cc
aS:
	if cq != 1 {
		goto b
	}
aT:
	aJ = 8403488
	aK = 7
	cr = 0
	n = 5381
	f = cr
	P = cr
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = aK + P
	if 8 <= uint32(cs) {
		goto aV
	}
	E = aJ - P
	switch cs - 1 {
	case 0:
		goto aW
	case 1:
		cy = n
		aP = E
		goto y
	case 2:
		goto aX
	case 3:
		cw = n
		aN = E
		goto z
	case 4:
		goto aY
	case 5:
		cu = n
		aL = E
		goto A
	case 6:
		goto aZ
	default:
		aQ = n
	}
a0:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = cB + (eZ|aQ)<<2
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cD == -1 {
		goto a2
	}
	ad = cD + cB
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if e0 != aQ|-2147483648 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if aR == 0 {
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if e1 != aK {
		goto g
	}
	m.StepsLeft = b - 1
	e2 = Fn6131(m, aR+16, aJ, aK)
	a = m.M
	b = m.StepsLeft
	if e2 == 0 {
		F = ad
		goto B
	}
g:
	cC = ad + 12
	goto a1
ay:
	ei = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))))
	ej = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))))
	ek = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	el = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	em = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	en = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))))
	eo = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	ep = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	u = 33
	b1 = 8
	l = ei + (ej+(ek+(el+(em+(en+(eo+(ep+l*u)*u)*u)*u)*u)*u)*u)*u
	e = e + b1
	N = N - b1
	goto ax
C:
	ew = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	aF = ew + b7*33
	goto aD
r:
	ev = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	b7 = ev + b6*33
	b8 = aE + 1
	goto C
D:
	eu = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	b6 = eu + b5*33
	aE = aD + 1
	goto r
s:
	et = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	b5 = et + b4*33
	aD = aC + 1
	goto D
E:
	es = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	b4 = es + b3*33
	aC = aB + 1
	goto s
t:
	er = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	b3 = er + b2*33
	aB = aA + 1
	goto E
aC:
	eq = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	b2 = eq + l*33
	aA = ay - N + 1
	goto t
az:
	b7 = l
	b8 = C
	goto C
aA:
	b5 = l
	aD = C
	goto D
aB:
	b3 = l
	aB = C
	goto E
u:
	goto aQ
aF:
	D = 0
	goto u
aR:
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	if aa != O {
		goto a3
	}
	cl = cd
a4:
	cm = cl - 8
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if cn == 0 {
		c = 0
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if co != 0 {
		goto a5
	}
	cp = cn
a6:
	m.StepsLeft = b - 1
	eH = Fn490(m, cp)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eH
	goto aT
a7:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	cq = eJ
	goto aS
a3:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if eB&1 != 0 {
		goto a8
	}
	ci = aa
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	cj = base.B2i32(ab == O)
	if ab == O {
		ac = cj
		goto h
	}
	if ab != 0 {
		ci = ab
		goto a9
	}
	ac = cj
h:
	ck = ac
ba:
	if ck == 0 {
		goto a7
	}
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	cl = eE
	goto a4
a8:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+268))
	if ce == 0 {
		goto bb
	}
	cf = ce + 1
	aH = 0
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = cf - 1
	cg = 0
	ch = base.B2i32(aI != cg)
	if aI == cg {
		ac = ch
		goto h
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+284))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+aH)))
	if eD != O {
		cf = aI
		aH = aH + 4
		goto bc
	}
	ac = ch
	goto h
bb:
	ck = 0
	goto ba
a5:
	m.StepsLeft = b - 1
	Fn488(m, co)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cm)))
	cp = eG
	goto a6
bd:
	if F == 0 {
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if cE == 8 {
		goto be
	}
	cS = cE
bf:
	if cS != 1 {
		goto b
	}
bg:
	aU = 8465268
	aV = 8
	cT = 0
	o = 5381
	g = cT
	R = cT
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = aV + R
	if 8 <= uint32(cU) {
		goto bi
	}
	G = aU - R
	switch cU - 1 {
	case 0:
		goto bj
	case 1:
		c0 = o
		a0 = G
		goto F
	case 2:
		goto bk
	case 3:
		cY = o
		aY = G
		goto G
	case 4:
		goto bl
	case 5:
		cW = o
		aW = G
		goto H
	case 6:
		goto bm
	default:
		a1 = o
	}
bn:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c4 = c3 + (fr|a1)<<2
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if c5 == -1 {
		goto bp
	}
	ah = c5 + c3
	fs = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if fs != a1|-2147483648 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if a2 == 0 {
		goto i
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if ft != aV {
		goto i
	}
	m.StepsLeft = b - 1
	fu = Fn6131(m, a2+16, aU, aV)
	a = m.M
	b = m.StepsLeft
	if fu == 0 {
		ai = ah
		goto I
	}
i:
	c4 = ah + 12
	goto bo
aV:
	eK = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))))
	eL = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))))
	eM = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
	eN = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))))
	eO = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	eP = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))))
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	eR = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))))
	v = 33
	ct = 8
	n = eK + (eL+(eM+(eN+(eO+(eP+(eQ+(eR+n*v)*v)*v)*v)*v)*v)*v)*v
	f = f + ct
	P = P - ct
	goto aU
J:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	aQ = eY + cz*33
	goto a0
y:
	eX = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	cz = eX + cy*33
	cA = aP + 1
	goto J
K:
	eW = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	cy = eW + cx*33
	aP = aO + 1
	goto y
z:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	cx = eV + cw*33
	aO = aN + 1
	goto K
L:
	eU = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	cw = eU + cv*33
	aN = aM + 1
	goto z
A:
	eT = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	cv = eT + cu*33
	aM = aL + 1
	goto L
aZ:
	eS = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))))
	cu = eS + n*33
	aL = aJ - P + 1
	goto A
aW:
	cz = n
	cA = E
	goto J
aX:
	cx = n
	aO = E
	goto K
aY:
	cv = n
	aM = E
	goto L
B:
	goto bd
a2:
	F = 0
	goto B
be:
	cF = *(*int32)(unsafe.Add(a, uint32(F)))
	ae = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	if ae != Q {
		goto bq
	}
	cN = cF
br:
	cO = cN - 8
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP == 0 {
		c = 0
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cQ != 0 {
		goto bs
	}
	cR = cP
bt:
	m.StepsLeft = b - 1
	e9 = Fn490(m, cR)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e9
	goto bg
bu:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	cS = fb
	goto bf
bq:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if e3&1 != 0 {
		goto bv
	}
	cK = ae
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	cL = base.B2i32(af == Q)
	if af == Q {
		ag = cL
		goto j
	}
	if af != 0 {
		cK = af
		goto bw
	}
	ag = cL
j:
	cM = ag
bx:
	if cM == 0 {
		goto bu
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(F)))
	cN = e6
	goto br
bv:
	cG = *(*int32)(unsafe.Add(a, uint32(ae)+268))
	if cG == 0 {
		goto by
	}
	cH = cG + 1
	aS = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = cH - 1
	cI = 0
	cJ = base.B2i32(aT != cI)
	if aT == cI {
		ag = cJ
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+284))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+aS)))
	if e5 != Q {
		cH = aT
		aS = aS + 4
		goto bz
	}
	ag = cJ
	goto j
by:
	cM = 0
	goto bx
bs:
	m.StepsLeft = b - 1
	Fn488(m, cQ)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cR = e8
	goto bt
bA:
	if ai == 0 {
		goto b
	}
	p = 0
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if fv != 8 {
		c = p
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	fw = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	fx = *(*int32)(unsafe.Add(a, _consts[15]))
	if fw != fx {
		c = p
		goto a
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(a3-8))))
	if fy != 1 {
		c = p
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c6 != 0 {
		goto bB
	}
bC:
	fA = *(*int32)(unsafe.Add(a, uint32(a3-16)))
	m.StepsLeft = b - 1
	fB = Fn493(m, fA)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fB
	a4 = 8424945
	a5 = 11
	c7 = 0
	q = 5381
	h = c7
	S = c7
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = a5 + S
	if 8 <= uint32(c8) {
		goto bE
	}
	H = a4 - S
	switch c8 - 1 {
	case 0:
		goto bF
	case 1:
		de = q
		ba = H
		goto M
	case 2:
		goto bG
	case 3:
		dc = q
		a8 = H
		goto N
	case 4:
		goto bH
	case 5:
		da = q
		a6 = H
		goto O
	case 6:
		goto bI
	default:
		bb = q
	}
bJ:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	di = dh + (fS|bb)<<2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj == -1 {
		goto bL
	}
	aj = dj + dh
	fT = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if fT != bb|-2147483648 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if bc == 0 {
		goto k
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if fU != a5 {
		goto k
	}
	m.StepsLeft = b - 1
	fV = Fn6131(m, bc+16, a4, a5)
	a = m.M
	b = m.StepsLeft
	if fV == 0 {
		ak = aj
		goto P
	}
k:
	di = aj + 12
	goto bK
bi:
	fc = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))))
	fd = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))))
	fe = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
	ff = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))))
	fg = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	fh = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))))
	fi = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))))
	fj = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))))
	w = 33
	cV = 8
	o = fc + (fd+(fe+(ff+(fg+(fh+(fi+(fj+o*w)*w)*w)*w)*w)*w)*w)*w
	g = g + cV
	R = R - cV
	goto bh
Q:
	fq = int32(*(*int8)(unsafe.Add(a, uint32(c2))))
	a1 = fq + c1*33
	goto bn
F:
	fp = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	c1 = fp + c0*33
	c2 = a0 + 1
	goto Q
R:
	fo = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	c0 = fo + cZ*33
	a0 = aZ + 1
	goto F
G:
	fn = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	cZ = fn + cY*33
	aZ = aY + 1
	goto R
S:
	fm = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	cY = fm + cX*33
	aY = aX + 1
	goto G
H:
	fl = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	cX = fl + cW*33
	aX = aW + 1
	goto S
bm:
	fk = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))))
	cW = fk + o*33
	aW = aU - R + 1
	goto H
bj:
	c1 = o
	c2 = G
	goto Q
bk:
	cZ = o
	aZ = G
	goto R
bl:
	cX = o
	aX = G
	goto S
I:
	goto bA
bp:
	ai = 0
	goto I
bB:
	m.StepsLeft = b - 1
	Fn492(m, c6)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto c
	}
	goto bC
bM:
	if ak == 0 {
		c = p
		goto a
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if fW != 4 {
		c = p
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if dk < 0 {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dk
	bd = 8481320
	be = 18
	dl = 0
	r = 5381
	i = dl
	T = dl
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = be + T
	if 8 <= uint32(dm) {
		goto bO
	}
	I = bd - T
	switch dm - 1 {
	case 0:
		goto bP
	case 1:
		ds = r
		bj = I
		goto T
	case 2:
		goto bQ
	case 3:
		dq = r
		bh = I
		goto U
	case 4:
		goto bR
	case 5:
		do = r
		bf = I
		goto V
	case 6:
		goto bS
	default:
		bk = r
	}
bT:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = dv + (gc|bk)<<2
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == -1 {
		goto bV
	}
	al = dx + dv
	gd = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if gd != bk|-2147483648 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if bl == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if ge != be {
		goto l
	}
	m.StepsLeft = b - 1
	gf = Fn6131(m, bl+16, bd, be)
	a = m.M
	b = m.StepsLeft
	if gf == 0 {
		bm = al
		goto W
	}
l:
	dw = al + 12
	goto bU
bE:
	fD = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))))
	fE = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[52]))))
	fF = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[53]))))
	fG = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))))
	fH = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))))
	fI = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[56]))))
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[57]))))
	fK = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))))
	x = 33
	c9 = 8
	q = fD + (fE+(fF+(fG+(fH+(fI+(fJ+(fK+q*x)*x)*x)*x)*x)*x)*x)*x
	h = h + c9
	S = S - c9
	goto bD
X:
	fR = int32(*(*int8)(unsafe.Add(a, uint32(dg))))
	bb = fR + df*33
	goto bJ
M:
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	df = fQ + de*33
	dg = ba + 1
	goto X
Y:
	fP = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	de = fP + dd*33
	ba = a9 + 1
	goto M
N:
	fO = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	dd = fO + dc*33
	a9 = a8 + 1
	goto Y
Z:
	fN = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	dc = fN + db*33
	a8 = a7 + 1
	goto N
O:
	fM = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	db = fM + da*33
	a7 = a6 + 1
	goto Z
bI:
	fL = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))))
	da = fL + q*33
	a6 = a4 - S + 1
	goto O
bF:
	df = q
	dg = H
	goto X
bG:
	dd = q
	a9 = H
	goto Y
bH:
	db = q
	a7 = H
	goto Z
P:
	goto bM
bL:
	ak = 0
	goto P
bW:
	if bm == 0 {
		c = p
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+8)))
	if dy&254 != 2 {
		c = p
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(base.B2i32(dy == 3))
	bn = 8481339
	bo = 16
	dz = 0
	s = 5381
	j = dz
	U = dz
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = bo + U
	if 8 <= uint32(dA) {
		goto bY
	}
	J = bn - U
	switch dA - 1 {
	case 0:
		goto bZ
	case 1:
		dG = s
		bt = J
		goto aa
	case 2:
		goto b0
	case 3:
		dE = s
		br = J
		goto ab
	case 4:
		goto b1
	case 5:
		dC = s
		bp = J
		goto ac
	case 6:
		goto b2
	default:
		bu = s
	}
b3:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dK = dJ + (gw|bu)<<2
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if dL == -1 {
		goto b5
	}
	am = dL + dJ
	gx = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if gx != bu|-2147483648 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bv == 0 {
		goto m
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if gy != bo {
		goto m
	}
	m.StepsLeft = b - 1
	gz = Fn6131(m, bv+16, bn, bo)
	a = m.M
	b = m.StepsLeft
	if gz == 0 {
		bw = am
		goto ad
	}
m:
	dK = am + 12
	goto b4
bO:
	fX = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[59]))))
	fY = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[60]))))
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[61]))))
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[62]))))
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[63]))))
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[64]))))
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[65]))))
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[66]))))
	y = 33
	dn = 8
	r = fX + (fY+(fZ+(f0+(f1+(f2+(f3+(f4+r*y)*y)*y)*y)*y)*y)*y)*y
	i = i + dn
	T = T - dn
	goto bN
ae:
	gb = int32(*(*int8)(unsafe.Add(a, uint32(du))))
	bk = gb + dt*33
	goto bT
T:
	ga = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	dt = ga + ds*33
	du = bj + 1
	goto ae
af:
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	ds = f9 + dr*33
	bj = bi + 1
	goto T
U:
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	dr = f8 + dq*33
	bi = bh + 1
	goto af
ag:
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	dq = f7 + dp*33
	bh = bg + 1
	goto U
V:
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	dp = f6 + do*33
	bg = bf + 1
	goto ag
bS:
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[66]))))
	do = f5 + r*33
	bf = bd - T + 1
	goto V
bP:
	dt = r
	du = I
	goto ae
bQ:
	dr = r
	bi = I
	goto af
bR:
	dp = r
	bg = I
	goto ag
W:
	goto bW
bV:
	bm = 0
	goto W
b6:
	if bw == 0 {
		c = p
		goto a
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+8)))
	if dM&254 != 2 {
		c = p
		goto a
	}
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(dN)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(base.B2i32(dM == 3))
	c = dN
	goto a
bY:
	gg = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[67]))))
	gh = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[68]))))
	gi = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[69]))))
	gj = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[70]))))
	gk = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[71]))))
	gl = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[72]))))
	gm = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[73]))))
	gn = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))))
	z = 33
	dB = 8
	s = gg + (gh+(gi+(gj+(gk+(gl+(gm+(gn+s*z)*z)*z)*z)*z)*z)*z)*z
	j = j + dB
	U = U - dB
	goto bX
ah:
	gv = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	bu = gv + dH*33
	goto b3
aa:
	gu = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	dH = gu + dG*33
	dI = bt + 1
	goto ah
ai:
	gt = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	dG = gt + dF*33
	bt = bs + 1
	goto aa
ab:
	gs = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	dF = gs + dE*33
	bs = br + 1
	goto ai
aj:
	gr = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	dE = gr + dD*33
	br = bq + 1
	goto ab
ac:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	dD = gq + dC*33
	bq = bp + 1
	goto aj
b2:
	gp = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))))
	dC = gp + s*33
	bp = bn - U + 1
	goto ac
bZ:
	dH = s
	dI = J
	goto ah
b0:
	dF = s
	bs = J
	goto ai
b1:
	dD = s
	bq = J
	goto aj
ad:
	goto b6
b5:
	bw = 0
	goto ad
}
func Fn854(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, Y, c, A, s, Z, B, t, aa, C, ab, ac, D, u, ad, ae int32
	var E, af, ag, F, f, G, H, h, g, ah, I, J, v, w, K, L int32
	var ai, aj, N, i, O, j, P, ak, al, Q, am, R, an, ao, ap, aq int32
	var k, l, n, o, p, ar, e, as, at, au, S, av, aw, x, T, d int32
	var y, ax, q, U, z, V, ay, az, aA, W, aB int32
	var aC, aD, aE, X, aF float64
	r = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	A = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-4) <= 4294967292 {
		goto k
	}
	t = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa&254 == 4 {
		goto l
	}
	C = 1
	m.StepsLeft = b - 1
	ab = Fn2826(m, t, c+12, C)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto g
	}
	k = 0
	l = t
	n = 9
	o = C
	p = 22
d:
	m.StepsLeft = b - 1
	Fn2807(m, n, o, k, p, l)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+32))
	av = int32(*(*int8)(unsafe.Add(a, uint32(S)+20)))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(S)+16)))
	x = av + aw
	switch x - 135 {
	case 0:
		goto n
	case 1, 3, 4, 5:
		goto h
	case 2:
		T = 1
		goto i
	case 6:
		goto o
	default:
	}
	switch x - 194 {
	case 0:
		goto p
	case 1, 3:
		goto h
	case 2:
		goto q
	case 4:
		goto r
	default:
	}
	if x != 151 {
		d = 2
		goto b
	}
	d = 4
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	y = d
s:
	if 8 <= uint32(y-1) {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if 1 < uint32(as) {
		goto u
	}
	z = 0
v:
	V = 0
	if base.B2i32(U != 4)|base.B2i32(z < V) == V {
		goto w
	}
	if U == 5 {
		goto x
	}
	m.StepsLeft = b - 1
	aE = Fn4360(m, q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = aA
	X = aE
y:
	m.StepsLeft = b - 1
	aF = Fn850(m, X, z, W)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = aF
	goto e
k:
	m.StepsLeft = b - 1
	Fn2806(m, 1, 3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		B = 0
		k = B
		l = r
		n = A
		o = r
		p = B
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	D = 0
	if s == 1 {
		e = D
		goto c
	}
	u = l0 - -64
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ad == 4 {
		goto z
	}
	E = 2
	m.StepsLeft = b - 1
	af = Fn2822(m, u, c+8, E)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto j
	}
	F = 0
	k = F
	l = u
	n = 9
	o = E
	p = F
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	goto g
j:
	if s != 3 {
		e = D
		goto c
	}
	f = l0 + 80
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G == 8 {
		goto A
	}
	Q = G
B:
	if Q&255 == 4 {
		goto C
	}
	R = 3
	m.StepsLeft = b - 1
	an = Fn2822(m, f, c+4, R)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto D
	}
E:
	e = 0
	goto c
z:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	goto j
D:
	ap = *(*int32)(unsafe.Add(a, _consts[75]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	k = aq + 16
	l = f
	n = 7
	o = R
	p = 0
	goto d
A:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(H)+16))
	g = *(*int32)(unsafe.Add(a, _consts[75]))
	if h == g {
		e = H
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ah&1 != 0 {
		goto F
	}
	N = h
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(i == g)
	if i == g {
		j = O
		goto f
	}
	if i != 0 {
		N = i
		goto G
	}
	j = O
f:
	P = j
H:
	if P != 0 {
		goto I
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	Q = al
	goto B
F:
	I = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if I == 0 {
		goto J
	}
	J = I + 1
	v = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = J - 1
	K = 0
	L = base.B2i32(w != K)
	if w == K {
		j = L
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+284))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+v)))
	if aj != g {
		J = w
		v = v + 4
		goto K
	}
	j = L
	goto f
J:
	P = 0
	goto H
I:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	e = ak
	goto c
C:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	goto E
m:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = au
	goto s
i:
	d = T
	goto b
o:
	T = 3
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d = 5
	goto b
p:
	d = 6
	goto b
n:
	d = 8
	goto b
r:
	d = 7
	goto b
t:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8562472, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
u:
	z = at
	goto v
w:
	m.StepsLeft = b - 1
	aC = Fn4360(m, q)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = aC
	goto e
x:
	aD = *(*float64)(unsafe.Add(a, uint32(q)))
	W = y
	X = aD
	goto y
}
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, T, c, z, A, s, B, C, k, D, E, F, t, l, d, U int32
	var n, G, H, I, V, u, e, f, W, J, v, X, K, i, L, Y int32
	var N, w, g, h, o, j, O, Z, p, q, aa, r, x, ab, ac, ad int32
	var P, ae, af, Q, ag int32
	var R, S int64
	_ = V
	y = 0
	T = m.G0
	c = T - 48
	m.G0 = c
	z = 31
	A = l0 >> (uint(z) % 32)
	s = l0 ^ A - A
	B = int32(uint32(l0) >> (uint(z) % 32))
	if y <= l1 {
		goto g
	}
	C = 0
	if uint32(l1) < 4294967287 {
		t = C
		l = C
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(9193584-l1<<2)))
	D = base.I32_div_u_s(s, k)
	E = (D + base.B2i32(uint32(int32(uint32(k)>>1)) <= uint32(s-k*D))) * k
	if E != 0 {
		goto h
	}
	F = 0
i:
	t = E
	l = F
c:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	m.StepsLeft = b - 1
	d = Fn4528(m, 0, 8397432, c+32)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l4 != 0 {
		goto j
	}
	H = n
k:
	I = H + l
	V = base.B2i32(l1 <= 0)
	if l1 <= 0 {
		e = I
		goto d
	}
	u = l1 + I
	if l2 == 0 {
		e = u
		goto d
	}
	S = base.I64_extend_i32_u(u) + base.I64_extend_i32_u(l3)
	if 4294967296 <= uint64(S) {
		goto l
	}
	e = base.I32_wrap_i64(S)
d:
	m.StepsLeft = b - 1
	f = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = e + f
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(J)
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l1 <= 0 {
		w = v + 15
		goto e
	}
	K = 0
	i = K
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = i + v
	if i != K-l1 {
		goto n
	}
	if l2 == 0 {
		w = L + 15
		goto e
	}
	N = f + (e - l3) + i
	if l3 != 0 {
		goto o
	}
p:
	w = N + 15
e:
	g = w
	h = X + 15
	o = y
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = j + g
	if j+h < 16 {
		goto r
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j+(h+d)))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(Z)
	p = j - 1
	if l4 == 0 {
		j = p
		goto q
	}
	q = o + 1
	aa = base.I32_rem_u_s(q, int32(3))
	r = p + h
	if aa|base.B2i32(r == 15) != 0 {
		g = p + g
		h = r
		o = q
		goto b
	}
	x = g + (0 - l5) + p
	if l5 == 0 {
		g = x
		h = r
		o = q
		goto b
	}
	base.MemoryCopy(m, x+1, l4, l5)
	g = x
	h = r
	o = q
	goto b
g:
	t = s
	l = B
	goto c
h:
	F = B
	goto i
a:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 8471129
	m.StepsLeft = b - 1
	Fn4547(m, Q, 8558695, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8471129
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8558695, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = base.I32_div_u_s(n-1, int32(3))
	R = base.I64_extend_i32_u(n) + base.I64_extend_i32_u(G)*base.I64_extend_i32_u(l5)
	if 4294967296 <= uint64(R) {
		goto s
	}
	H = base.I32_wrap_i64(R)
	goto k
n:
	Y = 48
	*(*uint8)(unsafe.Add(a, uint32(L+15))) = uint8(Y)
	i = i - 1
	goto m
o:
	base.MemoryCopy(m, N+16, l2, l3)
	goto p
r:
	if l != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	P = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
t:
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ab)
	goto u
}
func Fn925(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ao, b, ap, d, z, A, aq, B, h, ar, C, D, as, at, E int32
	var F, G, H, au, av, aw, ax, ay, az, i, I, J, aA, n, j, K int32
	var o, p, aB int32
	var q, aC, e, L, N, r, O, P, Q, R, S, T, U, aD, s, f int64
	var V, W, t, X, Y, Z, aa, ab, ac, ad, aE, u, aF, g, ae, af int64
	var v, ag, ah, ai, aj, ak, al, am, aG, an, k, w, x, y, aH int64
	l = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(z) {
		goto f
	}
	if z == 0 {
		goto c
	}
	h = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ar - 1 {
	case 0:
		goto c
	default:
	case 3:
		I = h
		goto d
	case 5:
		goto g
	}
	D = 1
	m.StepsLeft = c - 1
	as = Fn2831(m, h, b+76, b+72, D)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto h
	}
	E = 9
	F = D
	G = h
	H = 29
i:
	m.StepsLeft = c - 1
	Fn2807(m, E, F, 0, H, G)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
j:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aA == 16 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn2810(m, 1, 8472843, 0)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
d:
	J = b + 16
	s = int64(*(*int32)(unsafe.Add(a, uint32(I))))
	f = 32
	V = 1132846948
	W = int64(uint64(s) >> (uint(f) % 64))
	t = 4294967295
	X = 2681009733
	Y = s & t
	Z = X * Y
	aa = int64(uint64(Z)>>(uint(f)%64)) + X*W
	ab = Y*V + aa&t
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = s*2549297995355413924 + 0 + V*W + int64(uint64(aa)>>(uint(f)%64)) + int64(uint64(ab)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(J))) = Z&t | ab<<(uint(f)%64)
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ad = ac - 6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(d))) = ad
	aE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aE + base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ac))) + 5220163216168088568
	goto b
e:
	if i != 0 {
		goto j
	}
	I = b + 72
	goto d
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = az
	goto e
c:
	m.StepsLeft = c - 1
	av = Fn901(m, b+48, 16, 1)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == -1 {
		goto l
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e = 32
	L = 1132846948
	N = int64(uint64(q) >> (uint(e) % 64))
	r = 4294967295
	O = 2681009733
	P = q & r
	Q = O * P
	R = int64(uint64(Q)>>(uint(e)%64)) + O*N
	S = P*L + R&r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q*2549297995355413924 + aC*4865540595714422341 + L*N + int64(uint64(R)>>(uint(e)%64)) + int64(uint64(S)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q&r | S<<(uint(e)%64)
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	U = T - 6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aD + base.I64_extend_i32_u(base.B2i32(uint64(U) < uint64(T))) + 5220163216168088568
	goto b
f:
	A = 1
	m.StepsLeft = c - 1
	Fn2806(m, 0, A)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		B = 0
		E = A
		F = l
		G = B
		H = B
		goto i
	}
a:
	m.StepsLeft = c
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	i = C
	goto e
l:
	ax = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = c - 1
	Fn2776(m, ax, 8508147, 0)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
k:
	n = i + 16
	j = 0
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j == 2 {
		goto n
	}
	an = 0
	p = n
	w = an
	y = an
	o = p
	k = w
	x = y
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if k == 64 {
		goto p
	}
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	w = k + 8
	y = aH<<(uint(k)%64) + x
	o = p
	k = w
	x = y
	goto o
n:
	K = b + 32
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	g = 32
	ae = 1132846948
	af = int64(uint64(u) >> (uint(g) % 64))
	v = 4294967295
	ag = 2681009733
	ah = u & v
	ai = ag * ah
	aj = int64(uint64(ai)>>(uint(g)%64)) + ag*af
	ak = ah*ae + aj&v
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = u*2549297995355413924 + aF*4865540595714422341 + ae*af + int64(uint64(aj)>>(uint(g)%64)) + int64(uint64(ak)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(K))) = ai&v | ak<<(uint(g)%64)
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	am = al - 6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	aG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG + base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(al))) + 5220163216168088568
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b+48+j<<3))) = x
	n = n + 8
	j = j + 1
	goto m
}
func Fn1001(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, l, d, C, aq, ar, D, u, as, c, n, E, F, G, at, H int32
	var v, au, av, aw, ax, I, o, ay, az, g, aA, J, K, L, aB, w int32
	var N, aC, p, aD, aE, aF, e, h, i, q, aG, x, O, P, Q, R int32
	var S, f, y, j, T, z, aH, U, V, W, aI, X, Y, Z, aa, ab int32
	var ac, ad, ae, r, A, s, af, aJ, aK, ag, ah, t, B, aL, ai, aM int32
	var aN int64
	var aO, aj, k, ak, al, am, an, ao float64
	ap = m.G0
	l = ap - 16
	m.G0 = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto k
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ar&8 == 0 {
		goto l
	}
	D = 11
m:
	u = 0
	m.StepsLeft = b - 1
	Fn2807(m, D, d, u, u, u)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return
l:
	c = l0 + 48
	n = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d == n {
		goto n
	}
	switch E - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	ac = n
	ad = c
	ae = 1
q:
	r = ac
	A = ae
	s = ad
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto r
	}
	if uint32(d) <= uint32(r) {
		t = s
		goto e
	}
	A = 0
	goto d
k:
	C = 1
	m.StepsLeft = b - 1
	Fn2806(m, C, -1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		D = C
		goto m
	}
b:
	m.StepsLeft = b
	return
n:
	if E != 7 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	g = Fn4505(m, az, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if g != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8404891, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
s:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F == 10 {
		goto u
	}
	H = c
	v = F
v:
	switch v {
	case 0:
		I = 8464064
		goto f
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	ax = Fn2802(m, v)
	a = m.M
	b = m.StepsLeft
	o = ax
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8457245, l)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
u:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	v = at
	goto v
f:
	o = I
	goto c
x:
	I = 8477836
	goto f
w:
	o = 8481809
	goto c
y:
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	o = aw + 16
	goto c
t:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if J&65280 == 0 {
		p = g
		goto g
	}
	if J&255 == 10 {
		goto z
	}
	w = g
A:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
	p = w
g:
	aN = *(*int64)(unsafe.Add(a, uint32(p)))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l1))) = aN
	goto a
z:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = K + 8
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if aB == 0 {
		p = L
		goto g
	}
	w = L
	goto A
e:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if ai&65280 == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + 1
	goto a
h:
	ac = aa
	ad = ab
	ae = 0
	goto q
i:
	f = Q
	y = S
	j = R
	k = aj
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto B
	}
	U = c + f<<4
	ak = *(*float64)(unsafe.Add(a, uint32(U)))
	V = base.F64_gt(k, ak)
	if V != 0 {
		goto C
	}
	al = k
D:
	if V != 0 {
		goto E
	}
	W = j
F:
	ao = al
	Z = W
G:
	f = f + 1
	y = 0
	j = Z
	k = ao
	goto j
H:
	Q = h
	R = q
	aj = base.F64_convert_i32_s(e)
	S = 1
	goto i
p:
	aO = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = n
	R = c
	aj = aO
	S = 0
	goto i
o:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = aF
	h = n
	i = l0 - -64
	q = c
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == d {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch aG - 4 {
	case 0:
	case 1:
		goto H
	default:
		aa = h
		ab = q
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x < e {
		goto J
	}
	O = q
K:
	if e < x {
		goto L
	}
	P = x
M:
	e = P
	h = h + 1
	i = i + 16
	q = O
	goto I
J:
	O = i
	goto K
L:
	P = e
	goto M
N:
	y = 1
	goto j
O:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	am = base.F64_convert_i32_s(aI)
	X = base.F64_gt(k, am)
	if X != 0 {
		goto P
	}
	an = k
Q:
	if X != 0 {
		goto R
	}
	Y = j
S:
	ao = an
	Z = Y
	goto G
B:
	if uint32(d) <= uint32(f) {
		t = j
		goto e
	}
	T = 4
	z = c + f<<(uint(T)%32)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	switch aH - T {
	case 0:
		goto O
	case 1:
		goto N
	default:
		aa = f
		ab = j
		goto h
	}
C:
	al = ak
	goto D
E:
	W = U
	goto F
P:
	an = am
	goto Q
R:
	Y = z
	goto S
r:
	af = c + r<<4
	m.StepsLeft = b - 1
	aJ = Fn4392(m, af, s)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ < 0 {
		goto T
	}
	ag = s
U:
	ah = 1
	r = r + ah
	A = ah
	s = ag
	goto d
T:
	ag = af
	goto U
}
func Fn1004(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, l, d, C, aq, ar, D, u, as, c, n, E, F, G, at, H int32
	var v, au, av, aw, ax, I, o, ay, az, g, aA, J, K, L, aB, w int32
	var N, aC, p, aD, aE, aF, e, h, i, q, aG, x, O, P, Q, R int32
	var S, f, y, j, T, z, aH, U, V, W, aI, X, Y, Z, aa, ab int32
	var ac, ad, ae, r, A, s, af, aJ, aK, ag, ah, t, B, aL, ai, aM int32
	var aN int64
	var aO, aj, k, ak, al, am, an, ao float64
	ap = m.G0
	l = ap - 16
	m.G0 = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto k
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ar&8 == 0 {
		goto l
	}
	D = 11
m:
	u = 0
	m.StepsLeft = b - 1
	Fn2807(m, D, d, u, u, u)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return
l:
	c = l0 + 48
	n = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d == n {
		goto n
	}
	switch E - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	ac = n
	ad = c
	ae = 1
q:
	r = ac
	A = ae
	s = ad
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto r
	}
	if uint32(d) <= uint32(r) {
		t = s
		goto e
	}
	A = 0
	goto d
k:
	C = 1
	m.StepsLeft = b - 1
	Fn2806(m, C, -1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		D = C
		goto m
	}
b:
	m.StepsLeft = b
	return
n:
	if E != 7 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	g = Fn4505(m, az, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if g != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8404891, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
s:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F == 10 {
		goto u
	}
	H = c
	v = F
v:
	switch v {
	case 0:
		I = 8464064
		goto f
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	ax = Fn2802(m, v)
	a = m.M
	b = m.StepsLeft
	o = ax
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8457245, l)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
u:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	v = at
	goto v
f:
	o = I
	goto c
x:
	I = 8477836
	goto f
w:
	o = 8481809
	goto c
y:
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	o = aw + 16
	goto c
t:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if J&65280 == 0 {
		p = g
		goto g
	}
	if J&255 == 10 {
		goto z
	}
	w = g
A:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
	p = w
g:
	aN = *(*int64)(unsafe.Add(a, uint32(p)))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l1))) = aN
	goto a
z:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = K + 8
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if aB == 0 {
		p = L
		goto g
	}
	w = L
	goto A
e:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if ai&65280 == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + 1
	goto a
h:
	ac = aa
	ad = ab
	ae = 0
	goto q
i:
	f = Q
	y = S
	j = R
	k = aj
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto B
	}
	U = c + f<<4
	ak = *(*float64)(unsafe.Add(a, uint32(U)))
	V = base.F64_lt(k, ak)
	if V != 0 {
		goto C
	}
	al = k
D:
	if V != 0 {
		goto E
	}
	W = j
F:
	ao = al
	Z = W
G:
	f = f + 1
	y = 0
	j = Z
	k = ao
	goto j
H:
	Q = h
	R = q
	aj = base.F64_convert_i32_s(e)
	S = 1
	goto i
p:
	aO = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = n
	R = c
	aj = aO
	S = 0
	goto i
o:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = aF
	h = n
	i = l0 - -64
	q = c
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == d {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch aG - 4 {
	case 0:
	case 1:
		goto H
	default:
		aa = h
		ab = q
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if e < x {
		goto J
	}
	O = q
K:
	if x < e {
		goto L
	}
	P = x
M:
	e = P
	h = h + 1
	i = i + 16
	q = O
	goto I
J:
	O = i
	goto K
L:
	P = e
	goto M
N:
	y = 1
	goto j
O:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	am = base.F64_convert_i32_s(aI)
	X = base.F64_lt(k, am)
	if X != 0 {
		goto P
	}
	an = k
Q:
	if X != 0 {
		goto R
	}
	Y = j
S:
	ao = an
	Z = Y
	goto G
B:
	if uint32(d) <= uint32(f) {
		t = j
		goto e
	}
	T = 4
	z = c + f<<(uint(T)%32)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	switch aH - T {
	case 0:
		goto O
	case 1:
		goto N
	default:
		aa = f
		ab = j
		goto h
	}
C:
	al = ak
	goto D
E:
	W = U
	goto F
P:
	an = am
	goto Q
R:
	Y = z
	goto S
r:
	af = c + r<<4
	m.StepsLeft = b - 1
	aJ = Fn4392(m, af, s)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if 0 < aJ {
		goto T
	}
	ag = s
U:
	ah = 1
	r = r + ah
	A = ah
	s = ag
	goto d
T:
	ag = af
	goto U
}
func Fn1027(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, ac, F, ad, G, ae, af, c, H, I, J, ag, e, ah, K int32
	var ai, aj, ak, al, am, d, an, h, ao, p, q, r, L, N, ap, O int32
	var P, Q, aq, s, ar, as, R, at, t, S, T, U, V, au, i, W int32
	var X, av, j, aw, Y, ax, ay, u, az, f, Z, k, aA, v, l, aB int32
	var aC, w, n, aD, aE, o, aF, g, aa, aG, aH, x, y, aI, ab, aJ int32
	var z, A, B, C, aK int32
	var aL, aM, aN int64
	D = 0
	E = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != E {
		goto f
	}
	G = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 10 {
		goto g
	}
	c = G
h:
	H = 1
	I = 6
	J = 9
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag != 7 {
		z = I
		A = J
		B = c
		C = H
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(ah) {
		goto i
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	d = am
k:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if an == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ao&4 != 0 {
		goto l
	}
	t = h*24 - 16
	S = h + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S - 1
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = t - 24
	au = int32(*(*uint8)(unsafe.Add(a, uint32(U+t))))
	if au == 0 {
		t = V
		S = T
		goto m
	}
	i = V + U
	W = i + 16
	aM = *(*int64)(unsafe.Add(a, uint32(W)))
	X = i + 24
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l1))) = aM
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(i+36)))
	if aw != 0 {
		u = j
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+32)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if Y != ax-1 {
		u = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = Y
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	u = ay
e:
	m.StepsLeft = b - 1
	Fn4471(m, u, W)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = 0
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aA&4 != 0 {
		goto o
	}
	w = 8
	n = Z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == k {
		o = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+w))))
	if aE != 0 {
		goto q
	}
	w = w + 24
	n = n + 1
	goto p
d:
	m.StepsLeft = b - 1
	Fn2807(m, A, C, 0, z, B)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	m.StepsLeft = b
	return
f:
	F = 1
	m.StepsLeft = b - 1
	Fn2806(m, F, F)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		z = 0
		A = E
		B = D
		C = D
		goto d
	}
b:
	m.StepsLeft = b
	return
g:
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	c = af + 8
	goto h
i:
	m.StepsLeft = b - 1
	K = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aj&64 != 0 {
		d = K
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ak - 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if al != 7 {
		z = I
		A = J
		B = c
		C = H
		goto d
	}
	goto j
a:
	m.StepsLeft = b
	return
l:
	p = h
	q = h<<4 - 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto a
	}
	r = p - 1
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = q - 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L+q))))
	if ap == 0 {
		p = r
		q = N
		goto r
	}
	O = N + L
	P = O + 8
	aL = *(*int64)(unsafe.Add(a, uint32(P)))
	Q = O + 16
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l1))) = aL
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if r == ar-1 {
		goto s
	}
	R = s
t:
	m.StepsLeft = b - 1
	Fn4470(m, R, P)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = r
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	R = as
	goto t
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aF != 10 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if aa == 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa - 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if ab&65280 == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(f+32))) = o
	goto u
o:
	v = 8
	l = Z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == k {
		o = k
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+v))))
	if aC == 0 {
		v = v + 16
		l = l + 1
		goto w
	}
	o = l
	goto c
q:
	o = n
	goto c
v:
	aN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l1))) = aN
	m.StepsLeft = b - 1
	Fn4605(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn1047(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ae, e, B, C, af, l, D, ag, E, ah, F, s, G, ai, aj int32
	var t, u, v, w, ak, al, am, H, an, n, I, ao, ap, J, aq, K int32
	var L, c, ar, N, O, P, h, o, x, Q, R, y, i, S, T, as int32
	var f, z, at, au, av, U, V, W, aw, j, p, X, ax, ay, az, Y int32
	var q, g, aA, aB, aC, aD, Z, aE, aF, aG, aH, aI, d, aJ, aK, k int32
	var aa, A, aL, ab, aM, ac, ad, aN, aO int32
	var aP int64
	r = 0
	ae = m.G0
	e = ae - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(r)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(B-3) <= 4294967293 {
		goto j
	}
	l = l0 + 48
	D = 9
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag != 7 {
		goto k
	}
	E = 1
	if B == E {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ah - 2 {
	case 0:
		goto l
	case 1:
		F = E
		goto c
	default:
	}
	s = 2
	G = l0 - -64
	m.StepsLeft = b - 1
	ai = Fn2819(m, G, e+15, s)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	t = G
	u = s
	v = D
	w = s
d:
	m.StepsLeft = b - 1
	Fn2807(m, v, u, 0, w, t)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+24))
	m.StepsLeft = b - 1
	H = Fn4431(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if I&4 == 0 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if ao&1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4434(m, H)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	L = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = aq + K<<(uint(L)%32)
	P = K
	h = N
	o = ar + N<<(uint(L)%32)
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = O
	Q = 0 - P
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	y = Q + R
	if y == R {
		goto o
	}
	i = x - 16
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x-8))))
	if S == 10 {
		goto p
	}
	if S == 0 {
		x = i
		Q = y
		goto n
	}
	f = i
g:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if at != 0 {
		goto q
	}
	U = z
r:
	aP = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	O = i
	P = 0 - y
	h = h + 1
	o = o + 16
	goto m
j:
	C = 1
	m.StepsLeft = b - 1
	Fn2806(m, C, 2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		t = 0
		u = r
		v = C
		w = r
		goto d
	}
a:
	m.StepsLeft = b
	return
k:
	t = l
	u = 1
	v = D
	w = 6
	goto d
c:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(F)
	goto b
l:
	F = 0
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO + (h - aN)
	goto e
f:
	V = *(*int32)(unsafe.Add(a, uint32(n)+20))
	W = 1
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	j = aw + V*(I<<(uint(W)%32)&8^24)
	p = V - W
	X = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == -1 {
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ax&4 != 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j-4)))
	az = *(*int32)(unsafe.Add(a, uint32(j-8)))
	Y = az
	q = ay
	g = j - 24
u:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aA != 0 {
		goto v
	}
w:
	j = g
	p = p - 1
	X = q
	goto s
p:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if as != 1 {
		f = i
		goto g
	}
	f = T + 8
	goto g
q:
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	U = av
	goto r
t:
	Y = p
	q = X
	g = j - 16
	goto u
v:
	if q != 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if aE == 1 {
		goto y
	}
	m.StepsLeft = b - 1
	aH = Fn4466(m, Z, g)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = aH
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aJ == 0 {
		goto i
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(aK != 10)|base.B2i32(aa != 1) == 0 {
		goto z
	}
	ac = aa
	ad = k
A:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
i:
	goto w
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aC = Fn4455(m, aB, q, g)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
	goto h
y:
	m.StepsLeft = b - 1
	aF = Fn4464(m, Z, Y, g)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto h
z:
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if ab&65280 == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = aM
	ad = A
	goto A
}
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, c, q, al, am, an, ao, I, J, r, s, ap, aq, t, u int32
	var K, ar, L, v, N, O, as, P, w, at, au, av, aw, Q, i, ax int32
	var ay, az, aA, x, aB, aC, y, R, d, j, aD, aE, aF, g, e, S int32
	var T, U, V, aG, W, f, z, A, aH, aI, X, B, Y, aJ, Z, C int32
	var aa, k, l, aK, ab, aL, aM, ac, D, ad, E, F, aN, aO, G, H int32
	var aP, aQ, h, aR, aS, aT, ae, aU, af, aV, ag, ah, n, aW, aX, o int32
	var aY, aZ, a0, ai, a1, a2, a3, a4, a5, aj, a6, a7, a8, a9 int32
	_, _ = a3, a8
	p = 0
	ak = m.G0
	c = ak - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if l2 == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	an = Fn2837(m, q, 8558109, c+32)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto c
	}
	I = 0
	if l2 != 0 {
		goto l
	}
	J = 372
m:
	r = base.B2i32(l2 != I)
	s = J
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = ap + 8
	u = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == aq {
		goto p
	}
	K = u + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = t + 16
	if ar == 7 {
		t = L
		u = K
		goto o
	}
	v = L - 24
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if N == 10 {
		goto q
	}
	P = v
	w = N
r:
	switch w {
	case 0:
		Q = 8464064
		goto g
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	aw = Fn2802(m, w)
	a = m.M
	b = m.StepsLeft
	i = aw
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn2809(m, K, 8457245, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 11247720
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 11247672
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	al = Fn2837(m, q, 8476362, c+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto c
	}
	r = p
	s = 371
	goto n
a:
	m.StepsLeft = b
	return
l:
	J = I
	goto m
p:
	m.StepsLeft = b - 1
	ay = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = aB
	R = p
	d = aC
	j = p
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aD&4 != 0 {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = aF
	e = aE
	S = j
	T = d + 24
x:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U != 10 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if aG == 1 {
		goto z
	}
	W = d
A:
	f = W
B:
	if e != 0 {
		goto C
	}
	G = 16
	H = 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(H) < uint32(aP) {
		goto E
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a0 != 0 {
		goto F
	}
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a3 = Fn4464(m, a2, g, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	y = y - 1
	R = e
	d = T
	j = S
	goto v
q:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	w = as
	goto r
g:
	i = Q
	goto d
t:
	Q = 8477836
	goto g
s:
	i = 8481809
	goto d
u:
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	i = av + 16
	goto d
w:
	g = j
	e = R
	S = j + 1
	T = d + 16
	goto x
y:
	if U != 0 {
		f = d
		goto B
	}
	goto b
z:
	W = V + 8
	goto A
H:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a5 != 0 {
		goto I
	}
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a8 = Fn4455(m, a7, e, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
C:
	z = 16
	A = 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aH) <= uint32(A) {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = *(*int32)(unsafe.Add(a, uint32(aI+z)))
	B = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(B+(Y|aJ)<<2)))
	if Z == -1 {
		goto h
	}
	C = Z + B
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa == e {
		E = C
		goto i
	}
	k = C
	l = aa
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aK != Y) != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ab != aL {
		goto j
	}
	m.StepsLeft = b - 1
	aM = Fn6131(m, l+16, e+16, ab)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		E = k
		goto i
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ac == -1 {
		goto h
	}
	D = ac + B
	ad = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ad != e {
		k = D
		l = ad
		goto L
	}
	E = D
i:
	F = E
M:
	if F != 0 {
		goto N
	}
O:
	z = z + 16
	A = A + 1
	goto K
h:
	F = 0
	goto M
N:
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aN = m.T0[s].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto b
	}
	goto O
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(aQ+G)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aR&4 != 0 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = af + (aV|g)<<2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto e
	}
	n = ah + af
	aW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if g == aW {
		goto R
	}
S:
	ag = n + 12
	goto Q
T:
	if o != 0 {
		goto U
	}
V:
	G = G + 16
	H = H + 1
	goto D
f:
	goto T
e:
	o = 0
	goto f
P:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aS) <= uint32(g) {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = aT + g<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aU != 0 {
		o = ae
		goto f
	}
	goto e
R:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aX == 0 {
		o = n
		goto f
	}
	goto S
U:
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aY = m.T0[s].(func(*base.Module, int32, int32) int32)(m, f, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto V
F:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a1 + 1
	goto G
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a6 + 1
	goto J
}
func Fn1108(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, T, c, z, U, q, r, V, s, W, X, A, Y, Z, aa, B int32
	var C, D, ab, ac, h, i, j, k, ad, t, ae, af, f, E, F, ag int32
	var G, ah, ai, l, u, aj, ak, d, v, H, n, w, al, am, an, o int32
	var I, J, K, ao, ap, aq, ar, as, at, L, au, av, aw, ax, ay, az int32
	var aA, e, aB, aC, g, N, x, aD, O, aE, P, Q, R, aF, aG, aH int32
	var aI, S, y, aJ, aK, aL, aM int32
	_, _ = aH, aL
	p = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(p)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z&-2 != 2 {
		goto j
	}
	q = l0 + 48
	r = 9
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V != 7 {
		goto k
	}
	s = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 4 {
		goto l
	}
	A = 2
	m.StepsLeft = b - 1
	Y = Fn2822(m, s, c+28, A)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	h = s
	i = r
	j = A
	k = 0
c:
	m.StepsLeft = b - 1
	Fn2807(m, i, j, 0, k, h)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if t <= 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if f < t {
		goto n
	}
	E = t
o:
	F = 1
	ag = base.I32_div_s(f-F, E)
	m.StepsLeft = b - 1
	G = Fn4431(m, ag+F)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	m.StepsLeft = b - 1
	Fn4434(m, G)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = ak
	v = aj
	H = l
	n = l
	w = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto q
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aL = Fn4465(m, aK, c+8)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		h = p
		i = 1
		j = p
		k = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
k:
	h = q
	i = r
	j = 1
	k = 6
	goto c
e:
	if z == 2 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aa - 2 {
	case 0:
		goto r
	case 1:
		B = 1
		goto f
	default:
	}
	C = 3
	D = l0 + 80
	m.StepsLeft = b - 1
	ab = Fn2819(m, D, c+27, C)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto d
	}
	h = D
	i = r
	j = C
	k = 2
	goto c
l:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	goto e
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(B)
	goto d
r:
	B = 0
	goto f
m:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
n:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
		E = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if al&4 != 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = am
	I = n
	J = an
	K = d + 24
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ao == 0 {
		y = w
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ap == 0 {
		goto u
	}
v:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if at == 1 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	az = Fn4465(m, ay, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = az
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aB == 0 {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(aC != 10)|base.B2i32(N != 1) == 0 {
		goto x
	}
	P = N
	Q = g
y:
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
i:
	R = w + 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if R != aF {
		y = R
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aH = Fn4465(m, aG, c+8)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	y = S
g:
	d = K
	v = v - 1
	H = o
	n = I
	w = y
	goto p
s:
	o = H
	I = n + 1
	J = n
	K = d + 16
	goto t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ar = Fn4431(m, aq)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	goto v
w:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	aw = Fn4464(m, L, J, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = aw
	goto h
z:
	m.StepsLeft = b - 1
	au = Fn4455(m, L, o, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	goto h
x:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if O&65280 == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	P = aE
	Q = x
	goto y
}
func Fn1122(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, P, c, Q, t, R, u, v, w, j, S, T, x, U, V, k int32
	var W, X, y, Y, Z, z, A, B, C, D, E, F, aa, ab, G, ac int32
	var e, ad, d, ae, l, g, af, ag, ah, ai, aj, ak, H, n, h, al int32
	var am, an, ao, ap, o, i, f, aq, ar, as, at, I, p, J, K, au int32
	var av int32
	var q, L, N, aw, r, O int64
	s = 0
	P = m.G0
	c = P - 32
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != 2 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u-12)))
	w = *(*int32)(unsafe.Add(a, uint32(u-16)))
	j = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto j
	}
	x = 1
	m.StepsLeft = b - 1
	U = Fn2829(m, j, c+24, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto c
	}
	C = 9
	D = j
	E = x
	F = 4
k:
	m.StepsLeft = b - 1
	Fn2807(m, C, E, 0, F, D)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if G == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if e <= 0 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn4609(m, e&2147483640+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = G - 1
	if 256 <= uint32(l) {
		goto n
	}
	q = base.I64_extend_i32_u(l)
	L = int64(uint64(q)>>1) | q
	N = int64(uint64(L)>>2) | L
	H = 0
	n = H
	h = H
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(h) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, c+8, v)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[17]))
	if an != 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ap
	i = n
	f = h
	r = aw & ((int64(uint64(N)>>4) | N) * 72340172838076673)
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		n = i
		h = f
		goto e
	}
	O = r & 255
	if uint64(q) < uint64(O) {
		goto p
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16+base.I32_wrap_i64(O)))))
	*(*uint8)(unsafe.Add(a, uint32(f+(d+16)))) = uint8(at)
	I = 0
	p = f + 1
	if uint32(e) <= uint32(p) {
		n = I
		h = p
		goto e
	}
	J = I
	K = p
q:
	o = o - 1
	i = J
	f = K
	r = int64(uint64(r) >> 8)
	goto o
h:
	C = B
	D = z
	E = A
	F = 0
	goto k
i:
	t = 2
	m.StepsLeft = b - 1
	Fn2806(m, t, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		z = s
		A = s
		B = 1
		goto h
	}
a:
	m.StepsLeft = b
	return
c:
	k = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 4 {
		goto r
	}
	y = 2
	m.StepsLeft = b - 1
	Y = Fn2822(m, k, c+28, y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	z = k
	A = y
	B = 9
	goto h
j:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	goto c
r:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	goto d
l:
	m.StepsLeft = b - 1
	Fn2813(m, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(d+e)+16)) = uint8(au)
	goto b
n:
	g = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == e {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, v, 0, l)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[17]))
	if ai != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ag)+16)))
	*(*uint8)(unsafe.Add(a, uint32(g+d+16))) = uint8(ak)
	g = g + 1
	goto s
p:
	if i < 50 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 50
	ar = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	Fn4551(m, ar, 8413147, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
t:
	J = i + 1
	K = f
	goto q
}
func Fn1166(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, P, c, v, w, Q, s, R, S, x, T, U, t, V, y, z int32
	var W, X, A, B, C, D, E, F, Y, Z, l, d, G, n, H, aa int32
	var o, I, ab, g, h, u, p, J, K, ac, i, ad, ae, af, L, e int32
	var j, k, ag, ah, ai, f, aj, N, ak, q, al, O int32
	r = 0
	P = m.G0
	c = P - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto i
	}
	s = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto j
	}
	x = 1
	m.StepsLeft = b - 1
	T = Fn2829(m, s, c+12, x)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		A = s
		B = x
		goto k
	}
l:
	if v == 1 {
		goto d
	}
	t = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 6 {
		goto m
	}
	z = 2
	m.StepsLeft = b - 1
	W = Fn2829(m, t, c+8, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	A = t
	B = z
k:
	C = 9
	D = A
	E = B
	F = 4
n:
	m.StepsLeft = b - 1
	Fn2807(m, C, E, 0, F, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
o:
	m.G0 = c + 272
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = g
	u = g + 16
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		L = g
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h+(d+15)))))
	if uint32(p) <= 32 {
		goto r
	}
	e = h + 16
	j = g
b:
	k = e - 16
	if j == k {
		goto s
	}
	if e == 16 {
		goto t
	}
	m.StepsLeft = b - 1
	f = Fn4609(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if k != 0 {
		goto u
	}
v:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e))) = uint8(ak)
	q = f
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if al&64 != 0 {
		goto w
	}
	O = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto o
d:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = Z
	goto e
i:
	w = 1
	m.StepsLeft = b - 1
	Fn2806(m, w, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		C = w
		D = r
		E = r
		F = 0
		goto n
	}
a:
	m.StepsLeft = b
	return
j:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	l = y
	goto e
f:
	e = 16
	j = L
	goto b
y:
	m.StepsLeft = b - 1
	Fn1162(m, G, H, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = n
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto A
	}
B:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = i + 16
	j = af
	goto b
p:
	G = l + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if H != 1 {
		goto y
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	o = n
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		L = n
		goto f
	}
	I = o - 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o+(d+15)))))
	if ab == aa {
		o = I
		goto C
	}
	e = I + 17
	j = n
	goto b
c:
	K = 1
	h = h - K
	u = u - K
	goto q
D:
	if p != 0 {
		e = u
		j = g
		goto b
	}
	goto c
r:
	if p&59 == 9 {
		goto c
	}
	J = p - 10
	if base.B2i32(22 < uint32(J))|base.B2i32(int32(1)<<(uint(J)%32)&4194307 == 0) != 0 {
		goto D
	}
	goto c
A:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i+(d+15)))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(c+16)))))
	if ae != 0 {
		i = i - 1
		goto z
	}
	goto B
h:
	q = d
	goto g
s:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + 1
	goto h
t:
	ai = *(*int32)(unsafe.Add(a, _consts[78]))
	q = ai
	goto g
u:
	N = 16
	base.MemoryCopy(m, f+N, d+N, k)
	goto v
w:
	O = 6
	goto x
}
func Fn1167(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ab, c, C, D, ac, u, ad, ae, E, af, ag, v, ah, F, G int32
	var ai, aj, H, I, J, K, L, N, ak, al, n, d, O, P, w, h int32
	var o, Q, am, p, R, an, ao, x, q, ap, aq, S, y, i, z, A int32
	var r, T, s, U, V, W, X, ar, Y, B, j, e, f, g, as, at int32
	var au, k, av, Z, aw, l, ax, aa int32
	t = 0
	ab = m.G0
	c = ab - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-3) <= 4294967293 {
		goto i
	}
	u = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 6 {
		goto j
	}
	E = 1
	m.StepsLeft = b - 1
	af = Fn2829(m, u, c+12, E)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		H = u
		I = E
		goto k
	}
l:
	if C == 1 {
		goto d
	}
	v = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 6 {
		goto m
	}
	G = 2
	m.StepsLeft = b - 1
	ai = Fn2829(m, v, c+8, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto d
	}
	H = v
	I = G
k:
	J = 9
	K = H
	L = I
	N = 4
n:
	m.StepsLeft = b - 1
	Fn2807(m, J, L, 0, N, K)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
o:
	m.G0 = c + 272
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto p
	}
	y = d + 16
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = y + i
	A = y
	r = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == r {
		Y = i
		B = z
		goto f
	}
	T = r + y
	s = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 32 < uint32(s) {
		goto r
	}
	if s&59 == 9 {
		goto g
	}
	U = s - 10
	if int32(1)<<(uint(U)%32)&4194307 != 0 {
		goto s
	}
	V = 0
t:
	if V != 0 {
		goto g
	}
	if s != 0 {
		j = i
		e = T
		f = z
		goto b
	}
g:
	W = 1
	A = A + W
	r = r + W
	goto q
d:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = al
	goto e
i:
	D = 1
	m.StepsLeft = b - 1
	Fn2806(m, D, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		J = D
		K = t
		L = t
		N = 0
		goto n
	}
a:
	m.StepsLeft = b
	return
j:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	n = F
	goto e
b:
	g = f - e
	if j == g {
		goto u
	}
	if e == f {
		goto v
	}
	m.StepsLeft = b - 1
	k = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	Z = k + 16
	if g != 0 {
		goto w
	}
x:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+g))) = uint8(aw)
	l = k
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ax&64 != 0 {
		goto y
	}
	aa = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	goto o
f:
	j = Y
	e = B
	f = B
	goto b
h:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = ar
	e = X
	f = o
	goto b
p:
	O = 16
	P = n + O
	w = d + O
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = w + h
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Q == 1 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1162(m, P, Q, c+16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = h
	q = w
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto C
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+(c+16)))))
	if aq != 0 {
		goto D
	}
	X = q
	goto h
A:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	p = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == p {
		Y = h
		B = o
		goto f
	}
	R = p + w
	an = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if an != am {
		j = h
		e = R
		f = o
		goto b
	}
	p = p + 1
	goto E
C:
	X = o
	goto h
D:
	S = 1
	x = x - S
	q = q + S
	goto B
r:
	j = i
	e = A
	f = z
	goto b
s:
	V = base.B2i32(uint32(U) <= 22)
	goto t
u:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		l = d
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
	l = d
	goto c
v:
	au = *(*int32)(unsafe.Add(a, _consts[78]))
	l = au
	goto c
w:
	base.MemoryCopy(m, Z, e, g)
	goto x
y:
	aa = 6
	goto z
}
func Fn1202(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, aG, c, R, aH, v, aI, aJ, S, aK, aL, w, aM, aN, T, aO int32
	var aP, U, aQ, x, aR, V, W, aS, aT, aU, g, X, Y, aV, n, Z int32
	var aa, aW, y, ab, z, o, ac, ad, A, ae, af, aX, f, d, e, p int32
	var j, q, aY, B, ag, ah, aZ, ai, C, aj, ak, al, a0, am, a1, an int32
	var D, ao, ap, a2, h, a3, E, F, G, aq, ar, as, H, at, I, r int32
	var a4, k, s, t, au, av, aw, i, J, K, L, N, a5, a6, a7, a8 int32
	var a9, u, O, ba, P, Q, ax, ay, az, aA, aB, aC, aD, aE, aF, bb int32
	l = 0
	aG = m.G0
	c = aG - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	R = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if R&-2 != 2 {
		goto m
	}
	v = l0 + 48
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aI == 6 {
		goto n
	}
	S = 1
	m.StepsLeft = a - 1
	aK = Fn2829(m, v, c+8, S)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		ax = v
		ay = S
		goto g
	}
o:
	w = l0 - -64
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aM == 6 {
		goto p
	}
	T = 2
	m.StepsLeft = a - 1
	aO = Fn2829(m, w, c+12, T)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		ax = w
		ay = T
		goto g
	}
q:
	if R == 2 {
		goto r
	}
	x = l0 + 80
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if aR == 4 {
		goto s
	}
	W = 3
	m.StepsLeft = a - 1
	aS = Fn2822(m, x, c+4, W)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		az = x
		aA = W
		aB = 0
		goto h
	}
	aU = *(*int32)(unsafe.Add(b, uint32(c)+4))
	g = aU
t:
	if 0 <= g {
		goto u
	}
	if g != -2147483648 {
		goto v
	}
w:
	m.StepsLeft = a - 1
	Fn2810(m, 3, 8560744, 0)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn2807(m, aF, aD, 0, aE, aC)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn2806(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		aC = l
		aD = l
		aE = l
		aF = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
h:
	aC = az
	aD = aA
	aE = aB
	aF = 9
	goto i
g:
	az = ax
	aA = ay
	aB = 4
	goto h
n:
	aJ = *(*int32)(unsafe.Add(b, uint32(v)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aJ
	goto o
p:
	aN = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aN
	goto q
e:
	q = j + 16
	switch d {
	case 0:
		P = f
		Q = p
		goto f
	case 1:
		goto x
	default:
	}
	C = f - e
	aj = 0
	if aj < C {
		goto y
	}
	ak = aj
z:
	if uint32(ak) < uint32(d) {
		goto c
	}
	if base.B2i32(2 < uint32(d))&base.B2i32(1024 <= C) == 0 {
		goto A
	}
	r = 0
	a4 = m.G0
	k = a4 - 1024
	m.G0 = k
	if uint32(f-e) <= uint32(d-1) {
		u = r
		goto d
	}
	s = r
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == 1024 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(s+k))) = d + 1
	s = s + 4
	goto B
j:
	ae = A + 16
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(b, uint32(af)+12))
	f = ae + ac
	d = aX
	e = ad + ae
	p = A
	j = af
	goto e
r:
	U = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(b, uint32(U)+12))
	ac = aQ
	ad = 0
	A = U
	goto j
s:
	V = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = V
	g = V
	goto t
u:
	X = *(*int32)(unsafe.Add(b, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(b, uint32(X)+12))
	if uint32(g) <= uint32(Y) {
		ac = Y
		ad = g
		A = X
		goto j
	}
	m.StepsLeft = a - 1
	Fn2810(m, 3, 8560744, 0)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
D:
	y = n + 16
	ab = y + Z
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if uint32(aa) < uint32(o) {
		f = ab
		d = o
		e = y
		p = n
		j = z
		goto e
	}
	f = ab + g + o
	d = o
	e = y
	p = n
	j = z
	goto e
v:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(b, uint32(n)+12))
	aa = 0 - g
	if uint32(aa) <= uint32(Z) {
		goto D
	}
	goto w
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = P - Q - 16
	goto b
k:
	if O == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(b, uint32(c)+8))
	P = O
	Q = ba
	goto f
x:
	aY = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	B = f - e
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto F
	}
	ag = B - 1
	ah = ag + e
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if aZ != aY&255 {
		B = ag
		goto E
	}
	ai = ah
G:
	O = ai
	goto k
F:
	ai = 0
	goto G
y:
	ak = C
	goto z
A:
	al = d - 2
	a0 = int32(*(*int8)(unsafe.Add(b, uint32(j)+16)))
	am = d - 1
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(q+am))))
	an = f - d
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = an - e + 1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D == 0 {
		goto J
	}
	ao = D - 1
	ap = ao + e
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if a2 != a0&255 {
		D = ao
		goto I
	}
	h = ap
K:
	if h == 0 {
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(h+am))))
	if a3 == a1 {
		goto L
	}
M:
	if uint32(e) <= uint32(h) {
		an = h - 1
		goto H
	}
	goto c
J:
	h = 0
	goto K
L:
	E = 0
	if al == E {
		I = E
		goto l
	}
	F = j + 17
	G = h + 1
	aq = al
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ar == as {
		goto O
	}
	I = ar - as
l:
	if I == 0 {
		P = h
		Q = p
		goto f
	}
	goto M
O:
	H = 1
	at = aq - H
	if at != 0 {
		F = F + H
		G = G + H
		aq = at
		goto N
	}
	I = E
	goto l
P:
	O = u
	goto k
d:
	m.G0 = k + 1024
	goto P
C:
	t = d
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = t - 1
	if !(au < 0) {
		a9 = int32(*(*uint8)(unsafe.Add(b, uint32(t+(q-1)))))
		*(*int32)(unsafe.Add(b, uint32(k+a9<<2))) = t
		t = au
		goto Q
	}
	av = f
	aw = d
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = av - aw
	if uint32(i) < uint32(e) {
		u = r
		goto d
	}
	J = d
	K = i
	L = q
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if J == 0 {
		goto T
	}
	N = 1
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if a5 == a6 {
		J = J - N
		K = K + N
		L = L + N
		goto S
	}
	if e == i {
		u = r
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(i-1))))
	a8 = *(*int32)(unsafe.Add(b, uint32(k+a7<<2)))
	av = i
	aw = a8
	goto R
T:
	u = i
	goto d
}
func Fn1242(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Q, d, y, z, R, o, S, T, A, U, V, B, W, C, D int32
	var E, X, Y, p, q, r, s, Z, g, F, t, G, f, h, H, aa int32
	var I, ab, J, K, L, ac, ad, ae, u, j, af, N, ag, e, c, O int32
	var ah, ai, aj, ak, k, al, v, w, am, an, ao, i, l, n, P, ap int32
	x = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-3) <= 4294967293 {
		goto j
	}
	o = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto k
	}
	A = 1
	m.StepsLeft = b - 1
	U = Fn2829(m, o, d+12, A)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto e
	}
	p = o
	q = A
	r = 9
	s = 4
f:
	m.StepsLeft = b - 1
	Fn2807(m, r, q, 0, s, p)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = g + 16
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = F + t
	f = F
	h = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(G) {
		goto m
	}
	if h == 0 {
		goto n
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if ae != 0 {
		goto o
	}
	u = 4
p:
	m.StepsLeft = b - 1
	j = Fn4613(m, h, u, t&-8+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u*h + t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	N = 16
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = j + N
	c = ag + N
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(G) {
		goto r
	}
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto c
j:
	m.StepsLeft = b - 1
	Fn2806(m, 1, 2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		p = x
		q = x
		r = y
		s = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	B = 1
	if z == B {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch W - 2 {
	case 0:
		goto s
	case 1:
		C = B
		goto g
	default:
	}
	D = 2
	E = l0 - -64
	m.StepsLeft = b - 1
	X = Fn2819(m, E, d+11, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto d
	}
	p = E
	q = D
	r = 9
	s = 2
	goto f
k:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	goto e
g:
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(C)
	goto d
s:
	C = 0
	goto g
m:
	H = 10
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch aa - H {
	case 0:
		goto t
	default:
		K = f
		L = h
	case 3:
		I = H
		goto h
	}
u:
	f = K + 1
	h = L
	goto l
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ab == I {
		goto v
	}
	J = f
w:
	K = J
	L = h + 1
	goto u
t:
	I = 13
	goto h
v:
	J = f + 1
	goto w
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ac&64 == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto c
o:
	u = 6
	goto p
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 10 {
	case 0, 3:
		goto x
	default:
		i = e
		l = c
		n = O
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(n)
	P = 1
	e = i + P
	c = l + P
	goto q
x:
	ah = 114
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ah)
	ai = 25148
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if aj != 1 {
		goto y
	}
	ak = 12064
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(ak)
	k = e + 5
z:
	al = 62
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(al)
	v = k + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch w - 10 {
	case 0:
		goto A
	default:
		i = v
		l = c
		n = w
		goto b
	case 3:
		goto B
	}
y:
	k = e + 3
	goto z
i:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(w)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = k + 2
	l = c + 1
	n = ao
	goto b
A:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if an == 13 {
		goto i
	}
	i = v
	l = c
	n = 10
	goto b
B:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if am == 10 {
		goto i
	}
	i = v
	l = c
	n = 13
	goto b
}
func Fn1350(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var o, p, q, r, s, t, u, l, v, w, x, y, n, ad, ae, b int32
	var c, z, af, A, ag, B, ah, C, ai, D, aj, E, ak, F, al, G int32
	var am, H, an, ao, ap, aq, ar, as, at, au, I, f, g, h, J, K int32
	var av, i, L, j, N, d, O, aw, P, Q, ax, R, S, ay, T, U int32
	var V, az, k, W, aA, X, aB, Y, aC, Z, aD, aa, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, ab, ac int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	q = 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	s = 16
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	u = 24
	l = o | (p<<(uint(q)%32) | r<<(uint(s)%32) | t<<(uint(u)%32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	n = v | (w<<(uint(q)%32) | x<<(uint(s)%32) | y<<(uint(u)%32))
	if l|n == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if n != ad {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if l == ae {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+272)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = n
	b = 1
	c = 508
	z = o << (uint(b) % 32) & c
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
	A = p << (uint(b) % 32) & c
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	B = r << (uint(b) % 32) & c
	ah = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	C = t << (uint(b) % 32) & c
	ai = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[82])))
	D = v << (uint(b) % 32) & c
	aj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[83])))
	E = w << (uint(b) % 32) & c
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[84])))
	F = x << (uint(b) % 32) & c
	al = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
	G = y << (uint(b) % 32) & c
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[86])))
	H = af | (ag | (ah | (ai | (aj | (ak | (al | am))))))
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[88])))
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90])))
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93])))
	au = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[94])))
	I = an | (ao | (ap | (aq | (ar | (as | (at | au))))))
	f = -16
	g = l1 + 76
	h = l1 + 264
	J = 0
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if f != 0 {
		K = -64
		av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))))
		i = J + av
		L = 28 - i
		j = int32(int64(int32(uint32(I)>>(uint(L)%32))) | int64(I<<(uint(i)%32)))
		N = 12
		d = 508
		O = int32(uint32(j)>>(uint(N)%32)) & d
		aw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[96])))
		P = 19
		Q = int32(uint32(j)>>(uint(P)%32)) & d
		ax = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[97])))
		R = 5
		S = int32(uint32(j)>>(uint(R)%32)) & d
		ay = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[98])))
		T = 127
		U = 2
		V = j & T << (uint(U) % 32)
		az = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
		k = int32(int64(H<<(uint(i)%32)) | int64(int32(uint32(H)>>(uint(L)%32))))
		W = int32(uint32(k)>>(uint(P)%32)) & d
		aA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[100])))
		X = int32(uint32(k)>>(uint(N)%32)) & d
		aB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[101])))
		Y = int32(uint32(k)>>(uint(R)%32)) & d
		aC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
		Z = k & T << (uint(U) % 32)
		aD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[103])))
		aa = aw | ax | ay | az | aA | aB | aC | aD
		*(*int32)(unsafe.Add(a, uint32(g+K))) = aa
		*(*int32)(unsafe.Add(a, uint32(h+K))) = aa
		aE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[104])))
		aF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105])))
		aG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[106])))
		aH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[107])))
		aI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[108])))
		aJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[109])))
		aK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[110])))
		aL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[111])))
		ab = aE | (aF | (aG | (aH | (aI | (aJ | (aK | aL))))))
		*(*int32)(unsafe.Add(a, uint32(g))) = ab
		*(*int32)(unsafe.Add(a, uint32(h))) = ab
		ac = 4
		f = f + 1
		g = g + ac
		h = h - ac
		J = i
		goto c
	}
b:
	m.StepsLeft = e
	return
}
func Fn1360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var Z, f, L, x, g, N, n, h, y, i, O int32
	var P, Q, aa, ab, ac, ad, ae, af, ag, ah, ai, o, p, q, r, s int64
	var t, u, v, j, z, k, A, l, B, w, C, d, D, E, F, G int64
	var H, e, I, aj, ak, R, al, am, J, K, c, S, T, U, V, W int64
	var X, Y int64
	Z = m.G0
	f = Z - 640
	m.G0 = f
	P = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	Q = P + base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = Q
	if uint64(Q) < uint64(P) {
		aa = *(*int64)(unsafe.Add(a, uint32(l2)+72))
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = aa + 1
	} else {
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	L = l0
	o = ab
	p = ac
	q = ad
	r = ae
	s = af
	t = ag
	u = ah
	v = ai
	x = int32(uint32(l1) >> 3)
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if x != 0 {
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				N = L + g
				if g == 128 {
					break
				}
				c = *(*int64)(unsafe.Add(a, uint32(N)))
				S = 56
				T = 65280
				U = 40
				V = 16711680
				W = 24
				X = 4278190080
				Y = 8
				*(*int64)(unsafe.Add(a, uint32(g+f))) = c<<(uint(S)%64) | c&T<<(uint(U)%64) | (c&V<<(uint(W)%64) | c&X<<(uint(Y)%64)) | (int64(uint64(c)>>(uint(Y)%64))&X | int64(uint64(c)>>(uint(W)%64))&V | (int64(uint64(c)>>(uint(U)%64))&T | int64(uint64(c)>>(uint(S)%64))))
				g = g + 8
				continue
				break
			}
			n = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if n == 512 {
					break
				}
				i = n + f
				al = *(*int64)(unsafe.Add(a, uint32(i)))
				am = *(*int64)(unsafe.Add(a, uint32(i+72)))
				J = *(*int64)(unsafe.Add(a, uint32(i+112)))
				O = 8
				K = *(*int64)(unsafe.Add(a, uint32(i+O)))
				*(*int64)(unsafe.Add(a, uint32(i+128))) = al + (am + (base.I64_rotl(J, int64(45)) ^ base.I64_rotl(J, int64(3)) ^ int64(uint64(J)>>6))) + (base.I64_rotl(K, int64(63)) ^ base.I64_rotl(K, int64(56)) ^ int64(uint64(K)>>7))
				n = n + O
				continue
				break
			}
			y = 0
			z = t
			A = u
			B = p
			C = q
			D = r
			F = o
			H = s
			I = v
			h = y
			j = z
			k = A
			l = B
			w = C
			d = D
			E = F
			G = H
			e = I
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h != 640 {
					aj = *(*int64)(unsafe.Add(a, uint32(h+f)))
					ak = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
					R = aj + (ak + ((l^w)&d ^ l + E + (base.I64_rotl(d, int64(50)) ^ base.I64_rotl(d, int64(46)) ^ base.I64_rotl(d, int64(23)))))
					y = h + 8
					z = k
					A = e
					B = w
					C = d
					D = R + G
					F = l
					H = j
					I = base.I64_rotl(e, int64(36)) ^ base.I64_rotl(e, int64(30)) ^ base.I64_rotl(e, int64(25)) + (j&k ^ e&(j^k)) + R
					h = y
					j = z
					k = A
					l = B
					w = C
					d = D
					E = F
					G = H
					e = I
					continue
				}
				break
				break
			}
			L = N
			o = o + E
			p = l + p
			q = w + q
			r = r + d
			s = s + G
			t = j + t
			u = k + u
			v = v + e
			x = x - 16
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
	m.G0 = f + 640
	m.StepsLeft = b
	return
}
func Fn1447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, n, f, d, y, z, A, B, C, D, E, F, o, G, p int32
	var j, H, I, J, K, q, L, N, O, r, s, g, P, Q, R, S int32
	var T, t, h, k, u, U, e, V, l, W, X, Y, Z, aa, ab, v int32
	var ac, ad, ae, af, w, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var i, ar int32
	var as, at int64
	x = m.G0
	c = x - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = n | 128
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(z)
	as = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = as
	A = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	C = Fn4113(m, B, d, c - -64, 1, c+48)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if p == 0 {
		goto c
	}
	j = -1
	if C == j {
		goto h
	}
	switch p - 2 {
	case 0:
		i = j
		goto b
	default:
	case 4:
		goto e
	}
	q = c - -64
	m.StepsLeft = b - 1
	L = Fn4357(m, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4337(m, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = j
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ar&-129 | n&128
	m.G0 = c + 80
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	i = -1
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 16
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8568737, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = j
	goto b
e:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if g == r {
		k = r
		goto f
	}
	if uint32(g) <= uint32(l2) {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g - l2
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8398612, c+32)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+64))
	t = T
	h = l2
j:
	if h == 0 {
		k = h
		goto f
	}
	base.MemoryCopy(m, l1, t+16, h)
	k = h
f:
	u = c - -64
	m.StepsLeft = b - 1
	Fn4337(m, u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(l)
	at = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = at
	W = int32(*(*uint16)(unsafe.Add(a, _consts[116])))
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Y = Fn4113(m, X, e, u, l, l)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aa&64 != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	v = ab - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	if Y == -1 {
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aj == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	am = Fn4375(m, c - -64)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4337(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = k
	goto b
i:
	t = s
	h = g
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	w = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + w
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8530292, c+w)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	ai = ah | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(ai)
	goto c
l:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	al = ak | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(al)
	goto c
m:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	ap = ao | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(ap)
	goto n
}
func Fn1453(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, aS, aT, q, c, ae, cL, fG, fH, fI, fJ, fK, fL, fM, fN, D int32
	var cM, R, fO, cN, aU, fP, cO, aV, fQ, cP, aW, fR, cQ, aX, fS, cR int32
	var aY, fT, cS, cT, fU, aZ, cU, fV, cV, cW, aE, fW, a0, fX, fY, af int32
	var fZ, f0, f1, f2, cX, a1, a2, cY, r, d, ag, cZ, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, E, c0, S, gb, c1, a3, gc, c2, a4, gd, c3, a5 int32
	var ge, c4, a6, gf, c5, a7, gg, c6, c7, gh, a8, c8, gi, c9, da, aF int32
	var gj, a9, gk, gl, ah, gm, gn, gp, gq, db, ba, bb, dc, s, e, ai int32
	var dd, gr, gs, gt, gu, gv, gw, gx, gy, F, de, T, gz, df, bc, gA int32
	var dg, bd, gB, dh, be, gC, di, bf, gD, dj, bg, gE, dk, dl, gF, bh int32
	var dm, gG, dn, do, aG, gH, bi, gI, gJ, aj, gK, gL, gM, gN, dp, bj int32
	var bk, dq, t, f, ak, dr, gO, gP, gQ, gR, gS, gT, gU, gV, G, ds int32
	var U, gW, dt, bl, gX, du, bm, gY, dv, bn, gZ, dw, bo, g0, dx, bp int32
	var g1, dy, dz, g2, bq, dA, g3, dB, dC, aH, g4, br, g5, g6, al, g7 int32
	var g8, g9, ha, dD, bs, bt, dE, u, g, am, dF, hb, hc, hd, he, hf int32
	var hg, hh, hi, H, dG, V, hj, dH, bu, hk, dI, bv, hl, dJ, bw, hm int32
	var dK, bx, hn, dL, by, ho, dM, dN, hp, bz, dO, hq, dP, dQ, aI, hr int32
	var bA, hs, ht, an, hu, hv, hw, hx, dR, bB, bC, dS, v, h, ao, dT int32
	var hy, hz, hA, hB, hC, hD, hE, hF, I, dU, W, hG, dV, bD, hH, dW int32
	var bE, hI, dX, bF, hJ, dY, bG, hK, dZ, bH, hL, d0, d1, hM, bI, d2 int32
	var hN, d3, d4, aJ, hO, bJ, hP, hQ, ap, hR, hS, hT, hU, d5, bK, bL int32
	var d6, w, i, aq, d7, hV, hW, hX, hY, hZ, h0, h1, h2, J, d8, X int32
	var h3, d9, bM, h4, ea, bN, h5, eb, bO, h6, ec, bP, h7, ed, bQ, h8 int32
	var ee, ef, h9, bR, eg, ia, eh, ei, aK, ib, bS, ic, id, ar, ie, ig int32
	var ih, ii, ej, bT, bU, ek, x, j, as, el, ij, ik, il, im, in, io int32
	var ip, iq, K, em, Y, ir, en, bV, is, eo, bW, it, ep, bX, iu, eq int32
	var bY, iv, er, bZ, iw, es, et, ix, b0, eu, iy, ev, ew, aL, iz, b1 int32
	var iA, iB, at, iC, iD, iE, iF, ex, b2, b3, ey, y, k, au, ez, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, L, eA, Z, iO, eB, b4, iP, eC, b5 int32
	var iQ, eD, b6, iR, eE, b7, iS, eF, b8, iT, eG, eH, iU, b9, eI, iV int32
	var eJ, eK, aM, iW, ca, iX, iY, av, iZ, i0, i1, i2, eL, cb, cc, eM int32
	var z, l, aw, eN, i3, i4, i5, i6, i7, i8, i9, ja, N, eO, aa, jb int32
	var eP, cd, jc, eQ, ce, jd, eR, cf, je, eS, cg, jf, eT, ch, jg, eU int32
	var eV, jh, ci, eW, ji, eX, eY, aN, jj, cj, jk, jl, ax, jm, jn, jo int32
	var jp, eZ, ck, cl, e0, A, n, ay, e1, jq, jr, js, jt, ju, jv, jw int32
	var jx, O, e2, ab, jy, e3, cm, jz, e4, cn, jA, e5, co, jB, e6, cp int32
	var jC, e7, cq, jD, e8, e9, jE, cr, fa, jF, fb, fc, aO, jG, cs, jH int32
	var jI, az, jJ, jK, jL, jM, fd, ct, cu, fe, B, o, aA, ff, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, P, fg, ac, jV, fh, cv, jW, fi, cw, jX int32
	var fj, cx, jY, fk, cy, jZ, fl, cz, j0, fm, fn, j1, cA, fo, j2, fp int32
	var fq, aP, j3, cB, j4, j5, aB, j6, j7, j8, j9, fr, cC, cD, fs, C int32
	var p, aC, ft, ka, kb, kc, kd, ke, kf, kg, kh, Q, fu, ad, ki, fv int32
	var cE, kj, fw, cF, kk, fx, cG, kl, fy, cH, km, fz, cI, kn, fA, fB int32
	var ko, cJ, fC, kp, fD, fE, aQ, kq, cK, kr, ks, aD, kt, ku, kv, kw int32
	var fF int32
	aR = 0
	base.MemoryFill(m, l1, aR, int32(144))
	aS = 8396797
	aT = 3
	q = 5381
	c = aR
	ae = aR
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = aT + ae
	if 8 <= uint32(cL) {
		goto a2
	}
	R = aS - ae
	switch cL - 1 {
	case 0:
		goto a3
	case 1:
		cR = q
		aY = R
		goto o
	case 2:
		goto a4
	case 3:
		cP = q
		aW = R
		goto p
	case 4:
		goto a5
	case 5:
		cN = q
		aU = R
		goto q
	case 6:
		goto a6
	default:
		aZ = q
	}
a7:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cV = cU + (fV|aZ)<<2
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cW == -1 {
		goto a9
	}
	aE = cW + cU
	fW = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if fW != aZ|-2147483648 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if a0 == 0 {
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if fX != aT {
		goto b
	}
	m.StepsLeft = b - 1
	fY = Fn6131(m, a0+16, aS, aT)
	a = m.M
	b = m.StepsLeft
	if fY == 0 {
		af = aE
		goto r
	}
b:
	cV = aE + 12
	goto a8
ba:
	if af != 0 {
		goto bb
	}
bc:
	a1 = 8448629
	a2 = 3
	cY = 0
	r = 5381
	d = cY
	ag = cY
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = a2 + ag
	if 8 <= uint32(cZ) {
		goto be
	}
	S = a1 - ag
	switch cZ - 1 {
	case 0:
		goto bf
	case 1:
		c5 = r
		a7 = S
		goto s
	case 2:
		goto bg
	case 3:
		c3 = r
		a5 = S
		goto t
	case 4:
		goto bh
	case 5:
		c1 = r
		a3 = S
		goto u
	case 6:
		goto bi
	default:
		a8 = r
	}
bj:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c9 = c8 + (gi|a8)<<2
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da == -1 {
		goto bl
	}
	aF = da + c8
	gj = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if gj != a8|-2147483648 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if a9 == 0 {
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if gk != a2 {
		goto c
	}
	m.StepsLeft = b - 1
	gl = Fn6131(m, a9+16, a1, a2)
	a = m.M
	b = m.StepsLeft
	if gl == 0 {
		ah = aF
		goto v
	}
c:
	c9 = aF + 12
	goto bk
a2:
	fG = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))))
	fH = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))))
	fI = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))))
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))))
	fK = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))))
	fL = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))))
	fM = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))))
	fN = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))))
	D = 33
	cM = 8
	q = fG + (fH+(fI+(fJ+(fK+(fL+(fM+(fN+q*D)*D)*D)*D)*D)*D)*D)*D
	c = c + cM
	ae = ae - cM
	goto a1
w:
	fU = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	aZ = fU + cS*33
	goto a7
o:
	fT = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	cS = fT + cR*33
	cT = aY + 1
	goto w
x:
	fS = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	cR = fS + cQ*33
	aY = aX + 1
	goto o
p:
	fR = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	cQ = fR + cP*33
	aX = aW + 1
	goto x
y:
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	cP = fQ + cO*33
	aW = aV + 1
	goto p
q:
	fP = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	cO = fP + cN*33
	aV = aU + 1
	goto y
a6:
	fO = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))))
	cN = fO + q*33
	aU = aS - ae + 1
	goto q
a3:
	cS = q
	cT = R
	goto w
a4:
	cQ = q
	aX = R
	goto x
a5:
	cO = q
	aV = R
	goto y
r:
	goto ba
a9:
	af = 0
	goto r
bb:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if fZ == 4 {
		goto bm
	}
	m.StepsLeft = b - 1
	f1 = Fn4350(m, af, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	cX = f1
bn:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_s(cX)
	goto bc
bm:
	f0 = *(*int32)(unsafe.Add(a, uint32(af)))
	cX = f0
	goto bn
a:
	m.StepsLeft = b
	return
bo:
	if ah != 0 {
		goto bp
	}
bq:
	ba = 8491970
	bb = 4
	dc = 0
	s = 5381
	e = dc
	ai = dc
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = bb + ai
	if 8 <= uint32(dd) {
		goto bs
	}
	T = ba - ai
	switch dd - 1 {
	case 0:
		goto bt
	case 1:
		dj = s
		bg = T
		goto z
	case 2:
		goto bu
	case 3:
		dh = s
		be = T
		goto A
	case 4:
		goto bv
	case 5:
		df = s
		bc = T
		goto B
	case 6:
		goto bw
	default:
		bh = s
	}
bx:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dn = dm + (gG|bh)<<2
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if do == -1 {
		goto bz
	}
	aG = do + dm
	gH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if gH != bh|-2147483648 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if bi == 0 {
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if gI != bb {
		goto d
	}
	m.StepsLeft = b - 1
	gJ = Fn6131(m, bi+16, ba, bb)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		aj = aG
		goto C
	}
d:
	dn = aG + 12
	goto by
be:
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[125]))))
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))))
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[127]))))
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[128]))))
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[129]))))
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[130]))))
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[131]))))
	ga = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[132]))))
	E = 33
	c0 = 8
	r = f3 + (f4+(f5+(f6+(f7+(f8+(f9+(ga+r*E)*E)*E)*E)*E)*E)*E)*E
	d = d + c0
	ag = ag - c0
	goto bd
D:
	gh = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	a8 = gh + c6*33
	goto bj
s:
	gg = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	c6 = gg + c5*33
	c7 = a7 + 1
	goto D
E:
	gf = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	c5 = gf + c4*33
	a7 = a6 + 1
	goto s
t:
	ge = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	c4 = ge + c3*33
	a6 = a5 + 1
	goto E
F:
	gd = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	c3 = gd + c2*33
	a5 = a4 + 1
	goto t
u:
	gc = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	c2 = gc + c1*33
	a4 = a3 + 1
	goto F
bi:
	gb = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[132]))))
	c1 = gb + r*33
	a3 = a1 - ag + 1
	goto u
bf:
	c6 = r
	c7 = S
	goto D
bg:
	c4 = r
	a6 = S
	goto E
bh:
	c2 = r
	a4 = S
	goto F
v:
	goto bo
bl:
	ah = 0
	goto v
bp:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if gm == 4 {
		goto bA
	}
	m.StepsLeft = b - 1
	gp = Fn4350(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	db = gp
bB:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_s(db)
	goto bq
bA:
	gn = *(*int32)(unsafe.Add(a, uint32(ah)))
	db = gn
	goto bB
bC:
	if aj != 0 {
		goto bD
	}
bE:
	bj = 8467006
	bk = 5
	dq = 0
	t = 5381
	f = dq
	ak = dq
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = bk + ak
	if 8 <= uint32(dr) {
		goto bG
	}
	U = bj - ak
	switch dr - 1 {
	case 0:
		goto bH
	case 1:
		dx = t
		bp = U
		goto G
	case 2:
		goto bI
	case 3:
		dv = t
		bn = U
		goto H
	case 4:
		goto bJ
	case 5:
		dt = t
		bl = U
		goto I
	case 6:
		goto bK
	default:
		bq = t
	}
bL:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dB = dA + (g3|bq)<<2
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC == -1 {
		goto bN
	}
	aH = dC + dA
	g4 = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if g4 != bq|-2147483648 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if br == 0 {
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if g5 != bk {
		goto e
	}
	m.StepsLeft = b - 1
	g6 = Fn6131(m, br+16, bj, bk)
	a = m.M
	b = m.StepsLeft
	if g6 == 0 {
		al = aH
		goto J
	}
e:
	dB = aH + 12
	goto bM
bs:
	gr = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))))
	gs = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[134]))))
	gt = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[135]))))
	gu = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))))
	gv = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))))
	gw = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))))
	gx = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))))
	gy = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))))
	F = 33
	de = 8
	s = gr + (gs+(gt+(gu+(gv+(gw+(gx+(gy+s*F)*F)*F)*F)*F)*F)*F)*F
	e = e + de
	ai = ai - de
	goto br
K:
	gF = int32(*(*int8)(unsafe.Add(a, uint32(dl))))
	bh = gF + dk*33
	goto bx
z:
	gE = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	dk = gE + dj*33
	dl = bg + 1
	goto K
L:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	dj = gD + di*33
	bg = bf + 1
	goto z
A:
	gC = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	di = gC + dh*33
	bf = be + 1
	goto L
M:
	gB = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	dh = gB + dg*33
	be = bd + 1
	goto A
B:
	gA = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	dg = gA + df*33
	bd = bc + 1
	goto M
bw:
	gz = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))))
	df = gz + s*33
	bc = ba - ai + 1
	goto B
bt:
	dk = s
	dl = T
	goto K
bu:
	di = s
	bf = T
	goto L
bv:
	dg = s
	bd = T
	goto M
C:
	goto bC
bz:
	aj = 0
	goto C
bD:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if gK == 4 {
		goto bO
	}
	m.StepsLeft = b - 1
	gM = Fn4350(m, aj, 0)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dp = gM
bP:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = dp
	goto bE
bO:
	gL = *(*int32)(unsafe.Add(a, uint32(aj)))
	dp = gL
	goto bP
bQ:
	if al != 0 {
		goto bR
	}
bS:
	bs = 8498846
	bt = 3
	dE = 0
	u = 5381
	g = dE
	am = dE
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = bt + am
	if 8 <= uint32(dF) {
		goto bU
	}
	V = bs - am
	switch dF - 1 {
	case 0:
		goto bV
	case 1:
		dL = u
		by = V
		goto N
	case 2:
		goto bW
	case 3:
		dJ = u
		bw = V
		goto O
	case 4:
		goto bX
	case 5:
		dH = u
		bu = V
		goto P
	case 6:
		goto bY
	default:
		bz = u
	}
bZ:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dP = dO + (hq|bz)<<2
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if dQ == -1 {
		goto b1
	}
	aI = dQ + dO
	hr = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if hr != bz|-2147483648 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if bA == 0 {
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if hs != bt {
		goto f
	}
	m.StepsLeft = b - 1
	ht = Fn6131(m, bA+16, bs, bt)
	a = m.M
	b = m.StepsLeft
	if ht == 0 {
		an = aI
		goto Q
	}
f:
	dP = aI + 12
	goto b0
bG:
	gO = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))))
	gP = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))))
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))))
	gR = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))))
	gS = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))))
	gT = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))))
	gU = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))))
	gV = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))))
	G = 33
	ds = 8
	t = gO + (gP+(gQ+(gR+(gS+(gT+(gU+(gV+t*G)*G)*G)*G)*G)*G)*G)*G
	f = f + ds
	ak = ak - ds
	goto bF
R:
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	bq = g2 + dy*33
	goto bL
G:
	g1 = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	dy = g1 + dx*33
	dz = bp + 1
	goto R
S:
	g0 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	dx = g0 + dw*33
	bp = bo + 1
	goto G
H:
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	dw = gZ + dv*33
	bo = bn + 1
	goto S
T:
	gY = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	dv = gY + du*33
	bn = bm + 1
	goto H
I:
	gX = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	du = gX + dt*33
	bm = bl + 1
	goto T
bK:
	gW = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))))
	dt = gW + t*33
	bl = bj - ak + 1
	goto I
bH:
	dy = t
	dz = U
	goto R
bI:
	dw = t
	bo = U
	goto S
bJ:
	du = t
	bm = U
	goto T
J:
	goto bQ
bN:
	al = 0
	goto J
bR:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if g7 == 4 {
		goto b2
	}
	m.StepsLeft = b - 1
	g9 = Fn4350(m, al, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dD = g9
b3:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = base.I64_extend_i32_s(dD)
	goto bS
b2:
	g8 = *(*int32)(unsafe.Add(a, uint32(al)))
	dD = g8
	goto b3
b4:
	if an != 0 {
		goto b5
	}
b6:
	bB = 8499174
	bC = 3
	dS = 0
	v = 5381
	h = dS
	ao = dS
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = bC + ao
	if 8 <= uint32(dT) {
		goto b8
	}
	W = bB - ao
	switch dT - 1 {
	case 0:
		goto b9
	case 1:
		dZ = v
		bH = W
		goto U
	case 2:
		goto ca
	case 3:
		dX = v
		bF = W
		goto V
	case 4:
		goto cb
	case 5:
		dV = v
		bD = W
		goto W
	case 6:
		goto cc
	default:
		bI = v
	}
cd:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d3 = d2 + (hN|bI)<<2
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d4 == -1 {
		goto cf
	}
	aJ = d4 + d2
	hO = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if hO != bI|-2147483648 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if bJ == 0 {
		goto g
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if hP != bC {
		goto g
	}
	m.StepsLeft = b - 1
	hQ = Fn6131(m, bJ+16, bB, bC)
	a = m.M
	b = m.StepsLeft
	if hQ == 0 {
		ap = aJ
		goto X
	}
g:
	d3 = aJ + 12
	goto ce
bU:
	hb = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[149]))))
	hc = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[150]))))
	hd = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[151]))))
	he = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[152]))))
	hf = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[153]))))
	hg = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[154]))))
	hh = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[155]))))
	hi = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[156]))))
	H = 33
	dG = 8
	u = hb + (hc+(hd+(he+(hf+(hg+(hh+(hi+u*H)*H)*H)*H)*H)*H)*H)*H
	g = g + dG
	am = am - dG
	goto bT
Y:
	hp = int32(*(*int8)(unsafe.Add(a, uint32(dN))))
	bz = hp + dM*33
	goto bZ
N:
	ho = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	dM = ho + dL*33
	dN = by + 1
	goto Y
Z:
	hn = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	dL = hn + dK*33
	by = bx + 1
	goto N
O:
	hm = int32(*(*int8)(unsafe.Add(a, uint32(bw))))
	dK = hm + dJ*33
	bx = bw + 1
	goto Z
aa:
	hl = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	dJ = hl + dI*33
	bw = bv + 1
	goto O
P:
	hk = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	dI = hk + dH*33
	bv = bu + 1
	goto aa
bY:
	hj = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[156]))))
	dH = hj + u*33
	bu = bs - am + 1
	goto P
bV:
	dM = u
	dN = V
	goto Y
bW:
	dK = u
	bx = V
	goto Z
bX:
	dI = u
	bv = V
	goto aa
Q:
	goto b4
b1:
	an = 0
	goto Q
b5:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if hu == 4 {
		goto cg
	}
	m.StepsLeft = b - 1
	hw = Fn4350(m, an, 0)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dR = hw
ch:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = dR
	goto b6
cg:
	hv = *(*int32)(unsafe.Add(a, uint32(an)))
	dR = hv
	goto ch
ci:
	if ap != 0 {
		goto cj
	}
ck:
	bK = 8396796
	bL = 4
	d6 = 0
	w = 5381
	i = d6
	aq = d6
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = bL + aq
	if 8 <= uint32(d7) {
		goto cm
	}
	X = bK - aq
	switch d7 - 1 {
	case 0:
		goto cn
	case 1:
		ed = w
		bQ = X
		goto ab
	case 2:
		goto co
	case 3:
		eb = w
		bO = X
		goto ac
	case 4:
		goto cp
	case 5:
		d9 = w
		bM = X
		goto ad
	case 6:
		goto cq
	default:
		bR = w
	}
cr:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eh = eg + (ia|bR)<<2
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ei == -1 {
		goto ct
	}
	aK = ei + eg
	ib = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if ib != bR|-2147483648 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if bS == 0 {
		goto h
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if ic != bL {
		goto h
	}
	m.StepsLeft = b - 1
	id = Fn6131(m, bS+16, bK, bL)
	a = m.M
	b = m.StepsLeft
	if id == 0 {
		ar = aK
		goto ae
	}
h:
	eh = aK + 12
	goto cs
b8:
	hy = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[157]))))
	hz = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[158]))))
	hA = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[159]))))
	hB = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[160]))))
	hC = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))))
	hD = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[162]))))
	hE = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[163]))))
	hF = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[164]))))
	I = 33
	dU = 8
	v = hy + (hz+(hA+(hB+(hC+(hD+(hE+(hF+v*I)*I)*I)*I)*I)*I)*I)*I
	h = h + dU
	ao = ao - dU
	goto b7
af:
	hM = int32(*(*int8)(unsafe.Add(a, uint32(d1))))
	bI = hM + d0*33
	goto cd
U:
	hL = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	d0 = hL + dZ*33
	d1 = bH + 1
	goto af
ag:
	hK = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	dZ = hK + dY*33
	bH = bG + 1
	goto U
V:
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	dY = hJ + dX*33
	bG = bF + 1
	goto ag
ah:
	hI = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	dX = hI + dW*33
	bF = bE + 1
	goto V
W:
	hH = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	dW = hH + dV*33
	bE = bD + 1
	goto ah
cc:
	hG = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[164]))))
	dV = hG + v*33
	bD = bB - ao + 1
	goto W
b9:
	d0 = v
	d1 = W
	goto af
ca:
	dY = v
	bG = W
	goto ag
cb:
	dW = v
	bE = W
	goto ah
X:
	goto ci
cf:
	ap = 0
	goto X
cj:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if hR == 4 {
		goto cu
	}
	m.StepsLeft = b - 1
	hT = Fn4350(m, ap, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	d5 = hT
cv:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d5
	goto ck
cu:
	hS = *(*int32)(unsafe.Add(a, uint32(ap)))
	d5 = hS
	goto cv
cw:
	if ar != 0 {
		goto cx
	}
cy:
	bT = 8476533
	bU = 4
	ek = 0
	x = 5381
	j = ek
	as = ek
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = bU + as
	if 8 <= uint32(el) {
		goto cA
	}
	Y = bT - as
	switch el - 1 {
	case 0:
		goto cB
	case 1:
		er = x
		bZ = Y
		goto ai
	case 2:
		goto cC
	case 3:
		ep = x
		bX = Y
		goto aj
	case 4:
		goto cD
	case 5:
		en = x
		bV = Y
		goto ak
	case 6:
		goto cE
	default:
		b0 = x
	}
cF:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ev = eu + (iy|b0)<<2
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew == -1 {
		goto cH
	}
	aL = ew + eu
	iz = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if iz != b0|-2147483648 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if b1 == 0 {
		goto i
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if iA != bU {
		goto i
	}
	m.StepsLeft = b - 1
	iB = Fn6131(m, b1+16, bT, bU)
	a = m.M
	b = m.StepsLeft
	if iB == 0 {
		at = aL
		goto al
	}
i:
	ev = aL + 12
	goto cG
cm:
	hV = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[118]))))
	hW = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[119]))))
	hX = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[120]))))
	hY = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[121]))))
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[122]))))
	h0 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[123]))))
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[124]))))
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[165]))))
	J = 33
	d8 = 8
	w = hV + (hW+(hX+(hY+(hZ+(h0+(h1+(h2+w*J)*J)*J)*J)*J)*J)*J)*J
	i = i + d8
	aq = aq - d8
	goto cl
am:
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(ef))))
	bR = h9 + ee*33
	goto cr
ab:
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	ee = h8 + ed*33
	ef = bQ + 1
	goto am
an:
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	ed = h7 + ec*33
	bQ = bP + 1
	goto ab
ac:
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	ec = h6 + eb*33
	bP = bO + 1
	goto an
ao:
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	eb = h5 + ea*33
	bO = bN + 1
	goto ac
ad:
	h4 = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	ea = h4 + d9*33
	bN = bM + 1
	goto ao
cq:
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[165]))))
	d9 = h3 + w*33
	bM = bK - aq + 1
	goto ad
cn:
	ee = w
	ef = X
	goto am
co:
	ec = w
	bP = X
	goto an
cp:
	ea = w
	bN = X
	goto ao
ae:
	goto cw
ct:
	ar = 0
	goto ae
cx:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if ie == 4 {
		goto cI
	}
	m.StepsLeft = b - 1
	ih = Fn4350(m, ar, 0)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ej = ih
cJ:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = base.I64_extend_i32_s(ej)
	goto cy
cI:
	ig = *(*int32)(unsafe.Add(a, uint32(ar)))
	ej = ig
	goto cJ
cK:
	if at != 0 {
		goto cL
	}
cM:
	b2 = 8485911
	b3 = 5
	ey = 0
	y = 5381
	k = ey
	au = ey
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = b3 + au
	if 8 <= uint32(ez) {
		goto cO
	}
	Z = b2 - au
	switch ez - 1 {
	case 0:
		goto cP
	case 1:
		eF = y
		b8 = Z
		goto ap
	case 2:
		goto cQ
	case 3:
		eD = y
		b6 = Z
		goto aq
	case 4:
		goto cR
	case 5:
		eB = y
		b4 = Z
		goto ar
	case 6:
		goto cS
	default:
		b9 = y
	}
cT:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eJ = eI + (iV|b9)<<2
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if eK == -1 {
		goto cV
	}
	aM = eK + eI
	iW = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if iW != b9|-2147483648 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if ca == 0 {
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if iX != b3 {
		goto j
	}
	m.StepsLeft = b - 1
	iY = Fn6131(m, ca+16, b2, b3)
	a = m.M
	b = m.StepsLeft
	if iY == 0 {
		av = aM
		goto as
	}
j:
	eJ = aM + 12
	goto cU
cA:
	ij = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[166]))))
	ik = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[167]))))
	il = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[168]))))
	im = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[169]))))
	in = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[170]))))
	io = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[171]))))
	ip = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[172]))))
	iq = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))))
	K = 33
	em = 8
	x = ij + (ik+(il+(im+(in+(io+(ip+(iq+x*K)*K)*K)*K)*K)*K)*K)*K
	j = j + em
	as = as - em
	goto cz
at:
	ix = int32(*(*int8)(unsafe.Add(a, uint32(et))))
	b0 = ix + es*33
	goto cF
ai:
	iw = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	es = iw + er*33
	et = bZ + 1
	goto at
au:
	iv = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	er = iv + eq*33
	bZ = bY + 1
	goto ai
aj:
	iu = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	eq = iu + ep*33
	bY = bX + 1
	goto au
av:
	it = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	ep = it + eo*33
	bX = bW + 1
	goto aj
ak:
	is = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	eo = is + en*33
	bW = bV + 1
	goto av
cE:
	ir = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))))
	en = ir + x*33
	bV = bT - as + 1
	goto ak
cB:
	es = x
	et = Y
	goto at
cC:
	eq = x
	bY = Y
	goto au
cD:
	eo = x
	bW = Y
	goto av
al:
	goto cK
cH:
	at = 0
	goto al
cL:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if iC == 4 {
		goto cW
	}
	m.StepsLeft = b - 1
	iE = Fn4350(m, at, 0)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	ex = iE
cX:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = base.I64_extend_i32_s(ex)
	goto cM
cW:
	iD = *(*int32)(unsafe.Add(a, uint32(at)))
	ex = iD
	goto cX
cY:
	if av != 0 {
		goto cZ
	}
c0:
	cb = 8485823
	cc = 5
	eM = 0
	z = 5381
	l = eM
	aw = eM
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = cc + aw
	if 8 <= uint32(eN) {
		goto c2
	}
	aa = cb - aw
	switch eN - 1 {
	case 0:
		goto c3
	case 1:
		eT = z
		ch = aa
		goto aw
	case 2:
		goto c4
	case 3:
		eR = z
		cf = aa
		goto ax
	case 4:
		goto c5
	case 5:
		eP = z
		cd = aa
		goto ay
	case 6:
		goto c6
	default:
		ci = z
	}
c7:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eX = eW + (ji|ci)<<2
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	if eY == -1 {
		goto c9
	}
	aN = eY + eW
	jj = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if jj != ci|-2147483648 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if cj == 0 {
		goto k
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if jk != cc {
		goto k
	}
	m.StepsLeft = b - 1
	jl = Fn6131(m, cj+16, cb, cc)
	a = m.M
	b = m.StepsLeft
	if jl == 0 {
		ax = aN
		goto az
	}
k:
	eX = aN + 12
	goto c8
cO:
	iG = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[174]))))
	iH = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[175]))))
	iI = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[176]))))
	iJ = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[177]))))
	iK = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[178]))))
	iL = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[179]))))
	iM = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[180]))))
	iN = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[181]))))
	L = 33
	eA = 8
	y = iG + (iH+(iI+(iJ+(iK+(iL+(iM+(iN+y*L)*L)*L)*L)*L)*L)*L)*L
	k = k + eA
	au = au - eA
	goto cN
aA:
	iU = int32(*(*int8)(unsafe.Add(a, uint32(eH))))
	b9 = iU + eG*33
	goto cT
ap:
	iT = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	eG = iT + eF*33
	eH = b8 + 1
	goto aA
aB:
	iS = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	eF = iS + eE*33
	b8 = b7 + 1
	goto ap
aq:
	iR = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	eE = iR + eD*33
	b7 = b6 + 1
	goto aB
aC:
	iQ = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	eD = iQ + eC*33
	b6 = b5 + 1
	goto aq
ar:
	iP = int32(*(*int8)(unsafe.Add(a, uint32(b4))))
	eC = iP + eB*33
	b5 = b4 + 1
	goto aC
cS:
	iO = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[181]))))
	eB = iO + y*33
	b4 = b2 - au + 1
	goto ar
cP:
	eG = y
	eH = Z
	goto aA
cQ:
	eE = y
	b7 = Z
	goto aB
cR:
	eC = y
	b5 = Z
	goto aC
as:
	goto cY
cV:
	av = 0
	goto as
cZ:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if iZ == 4 {
		goto da
	}
	m.StepsLeft = b - 1
	i1 = Fn4350(m, av, 0)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	eL = i1
db:
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = base.I64_extend_i32_s(eL)
	goto c0
da:
	i0 = *(*int32)(unsafe.Add(a, uint32(av)))
	eL = i0
	goto db
dc:
	if ax != 0 {
		goto dd
	}
de:
	ck = 8485901
	cl = 5
	e0 = 0
	A = 5381
	n = e0
	ay = e0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = cl + ay
	if 8 <= uint32(e1) {
		goto dg
	}
	ab = ck - ay
	switch e1 - 1 {
	case 0:
		goto dh
	case 1:
		e7 = A
		cq = ab
		goto aD
	case 2:
		goto di
	case 3:
		e5 = A
		co = ab
		goto aE
	case 4:
		goto dj
	case 5:
		e3 = A
		cm = ab
		goto aF
	case 6:
		goto dk
	default:
		cr = A
	}
dl:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fb = fa + (jF|cr)<<2
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if fc == -1 {
		goto dn
	}
	aO = fc + fa
	jG = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if jG != cr|-2147483648 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if cs == 0 {
		goto l
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if jH != cl {
		goto l
	}
	m.StepsLeft = b - 1
	jI = Fn6131(m, cs+16, ck, cl)
	a = m.M
	b = m.StepsLeft
	if jI == 0 {
		az = aO
		goto aG
	}
l:
	fb = aO + 12
	goto dm
c2:
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[182]))))
	i4 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[183]))))
	i5 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[184]))))
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[185]))))
	i7 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[186]))))
	i8 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[187]))))
	i9 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[188]))))
	ja = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[189]))))
	N = 33
	eO = 8
	z = i3 + (i4+(i5+(i6+(i7+(i8+(i9+(ja+z*N)*N)*N)*N)*N)*N)*N)*N
	l = l + eO
	aw = aw - eO
	goto c1
aH:
	jh = int32(*(*int8)(unsafe.Add(a, uint32(eV))))
	ci = jh + eU*33
	goto c7
aw:
	jg = int32(*(*int8)(unsafe.Add(a, uint32(ch))))
	eU = jg + eT*33
	eV = ch + 1
	goto aH
aI:
	jf = int32(*(*int8)(unsafe.Add(a, uint32(cg))))
	eT = jf + eS*33
	ch = cg + 1
	goto aw
ax:
	je = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	eS = je + eR*33
	cg = cf + 1
	goto aI
aJ:
	jd = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	eR = jd + eQ*33
	cf = ce + 1
	goto ax
ay:
	jc = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	eQ = jc + eP*33
	ce = cd + 1
	goto aJ
c6:
	jb = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[189]))))
	eP = jb + z*33
	cd = cb - aw + 1
	goto ay
c3:
	eU = z
	eV = aa
	goto aH
c4:
	eS = z
	cg = aa
	goto aI
c5:
	eQ = z
	ce = aa
	goto aJ
az:
	goto dc
c9:
	ax = 0
	goto az
dd:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if jm == 4 {
		goto do
	}
	m.StepsLeft = b - 1
	jo = Fn4350(m, ax, 0)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	eZ = jo
dp:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = base.I64_extend_i32_s(eZ)
	goto de
do:
	jn = *(*int32)(unsafe.Add(a, uint32(ax)))
	eZ = jn
	goto dp
dq:
	if az != 0 {
		goto dr
	}
ds:
	ct = 8476365
	cu = 7
	fe = 0
	B = 5381
	o = fe
	aA = fe
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = cu + aA
	if 8 <= uint32(ff) {
		goto du
	}
	ac = ct - aA
	switch ff - 1 {
	case 0:
		goto dv
	case 1:
		fl = B
		cz = ac
		goto aK
	case 2:
		goto dw
	case 3:
		fj = B
		cx = ac
		goto aL
	case 4:
		goto dx
	case 5:
		fh = B
		cv = ac
		goto aM
	case 6:
		goto dy
	default:
		cA = B
	}
dz:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fp = fo + (j2|cA)<<2
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if fq == -1 {
		goto dB
	}
	aP = fq + fo
	j3 = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if j3 != cA|-2147483648 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if cB == 0 {
		goto m
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	if j4 != cu {
		goto m
	}
	m.StepsLeft = b - 1
	j5 = Fn6131(m, cB+16, ct, cu)
	a = m.M
	b = m.StepsLeft
	if j5 == 0 {
		aB = aP
		goto aN
	}
m:
	fp = aP + 12
	goto dA
dg:
	jq = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[190]))))
	jr = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[191]))))
	js = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[192]))))
	jt = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[193]))))
	ju = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[194]))))
	jv = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[195]))))
	jw = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[196]))))
	jx = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[197]))))
	O = 33
	e2 = 8
	A = jq + (jr+(js+(jt+(ju+(jv+(jw+(jx+A*O)*O)*O)*O)*O)*O)*O)*O
	n = n + e2
	ay = ay - e2
	goto df
aO:
	jE = int32(*(*int8)(unsafe.Add(a, uint32(e9))))
	cr = jE + e8*33
	goto dl
aD:
	jD = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	e8 = jD + e7*33
	e9 = cq + 1
	goto aO
aP:
	jC = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	e7 = jC + e6*33
	cq = cp + 1
	goto aD
aE:
	jB = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	e6 = jB + e5*33
	cp = co + 1
	goto aP
aQ:
	jA = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	e5 = jA + e4*33
	co = cn + 1
	goto aE
aF:
	jz = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	e4 = jz + e3*33
	cn = cm + 1
	goto aQ
dk:
	jy = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[197]))))
	e3 = jy + A*33
	cm = ck - ay + 1
	goto aF
dh:
	e8 = A
	e9 = ab
	goto aO
di:
	e6 = A
	cp = ab
	goto aP
dj:
	e4 = A
	cn = ab
	goto aQ
aG:
	goto dq
dn:
	az = 0
	goto aG
dr:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if jJ == 4 {
		goto dC
	}
	m.StepsLeft = b - 1
	jL = Fn4350(m, az, 0)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	fd = jL
dD:
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = base.I64_extend_i32_s(fd)
	goto ds
dC:
	jK = *(*int32)(unsafe.Add(a, uint32(az)))
	fd = jK
	goto dD
dE:
	if aB != 0 {
		goto dF
	}
dG:
	cC = 8420455
	cD = 6
	fs = 0
	C = 5381
	p = fs
	aC = fs
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = cD + aC
	if 8 <= uint32(ft) {
		goto dI
	}
	ad = cC - aC
	switch ft - 1 {
	case 0:
		goto dJ
	case 1:
		fz = C
		cI = ad
		goto aR
	case 2:
		goto dK
	case 3:
		fx = C
		cG = ad
		goto aS
	case 4:
		goto dL
	case 5:
		fv = C
		cE = ad
		goto aT
	case 6:
		goto dM
	default:
		cJ = C
	}
dN:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fD = fC + (kp|cJ)<<2
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	if fE == -1 {
		goto dP
	}
	aQ = fE + fC
	kq = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if kq != cJ|-2147483648 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if cK == 0 {
		goto n
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if kr != cD {
		goto n
	}
	m.StepsLeft = b - 1
	ks = Fn6131(m, cK+16, cC, cD)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		aD = aQ
		goto aU
	}
n:
	fD = aQ + 12
	goto dO
du:
	jN = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[198]))))
	jO = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[199]))))
	jP = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[200]))))
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[201]))))
	jR = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[202]))))
	jS = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[203]))))
	jT = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[204]))))
	jU = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[205]))))
	P = 33
	fg = 8
	B = jN + (jO+(jP+(jQ+(jR+(jS+(jT+(jU+B*P)*P)*P)*P)*P)*P)*P)*P
	o = o + fg
	aA = aA - fg
	goto dt
aV:
	j1 = int32(*(*int8)(unsafe.Add(a, uint32(fn))))
	cA = j1 + fm*33
	goto dz
aK:
	j0 = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	fm = j0 + fl*33
	fn = cz + 1
	goto aV
aW:
	jZ = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	fl = jZ + fk*33
	cz = cy + 1
	goto aK
aL:
	jY = int32(*(*int8)(unsafe.Add(a, uint32(cx))))
	fk = jY + fj*33
	cy = cx + 1
	goto aW
aX:
	jX = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	fj = jX + fi*33
	cx = cw + 1
	goto aL
aM:
	jW = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	fi = jW + fh*33
	cw = cv + 1
	goto aX
dy:
	jV = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[205]))))
	fh = jV + B*33
	cv = ct - aA + 1
	goto aM
dv:
	fm = B
	fn = ac
	goto aV
dw:
	fk = B
	cy = ac
	goto aW
dx:
	fi = B
	cw = ac
	goto aX
aN:
	goto dE
dB:
	aB = 0
	goto aN
dF:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if j6 == 4 {
		goto dQ
	}
	m.StepsLeft = b - 1
	j8 = Fn4350(m, aB, 0)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	fr = j8
dR:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = fr
	goto dG
dQ:
	j7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	fr = j7
	goto dR
dS:
	if aD != 0 {
		goto dT
	}
dU:
	m.StepsLeft = b
	return
dI:
	ka = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[206]))))
	kb = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[207]))))
	kc = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[208]))))
	kd = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[209]))))
	ke = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[210]))))
	kf = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[211]))))
	kg = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[212]))))
	kh = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[213]))))
	Q = 33
	fu = 8
	C = ka + (kb+(kc+(kd+(ke+(kf+(kg+(kh+C*Q)*Q)*Q)*Q)*Q)*Q)*Q)*Q
	p = p + fu
	aC = aC - fu
	goto dH
aY:
	ko = int32(*(*int8)(unsafe.Add(a, uint32(fB))))
	cJ = ko + fA*33
	goto dN
aR:
	kn = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	fA = kn + fz*33
	fB = cI + 1
	goto aY
aZ:
	km = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	fz = km + fy*33
	cI = cH + 1
	goto aR
aS:
	kl = int32(*(*int8)(unsafe.Add(a, uint32(cG))))
	fy = kl + fx*33
	cH = cG + 1
	goto aZ
a0:
	kk = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	fx = kk + fw*33
	cG = cF + 1
	goto aS
aT:
	kj = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	fw = kj + fv*33
	cF = cE + 1
	goto a0
dM:
	ki = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[213]))))
	fv = ki + C*33
	cE = cC - aC + 1
	goto aT
dJ:
	fA = C
	fB = ad
	goto aY
dK:
	fy = C
	cH = ad
	goto aZ
dL:
	fw = C
	cF = ad
	goto a0
aU:
	goto dS
dP:
	aD = 0
	goto aU
dT:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if kt == 4 {
		goto dV
	}
	m.StepsLeft = b - 1
	kv = Fn4350(m, aD, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	fF = kv
dW:
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = base.I64_extend_i32_s(fF)
	goto dU
dV:
	ku = *(*int32)(unsafe.Add(a, uint32(aD)))
	fF = ku
	goto dW
}
func Fn1467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, B, C, ah, ai, D, aj, ak, al, am, an, n, ao, o, ap int32
	var E, p, aq, t, e, F, G, H, I, u, J, K, L, v, N, O int32
	var ar, i, f, j, as, P, at, Q, au, av, aw, ax, ay, az, q, aA int32
	var r, aB, R, s, aC, w, g, S, T, U, V, x, W, X, Y, y int32
	var Z, aa, aD, k, h, l, aE, ab, aF, d, aG, aH, aI, aJ, aK, aL int32
	var aM, ac, aN, aO, aP, aQ, aR, aS, ad, ae, aT, af, z, aU, A int32
	var aV, aW int64
	ag = m.G0
	c = ag - 112
	m.G0 = c
	if 6 < uint32(l2) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(1) << (uint(l2) % 32)
	if C&104 != 0 {
		goto k
	}
	if C&20 == 0 {
		goto l
	}
	if l3&3 == 0 {
		e = l3
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if an == 0 {
		goto m
	}
	n = l3 + 1
	if n&3 == 0 {
		e = n
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ao == 0 {
		i = n
		goto c
	}
	o = l3 + 2
	if o&3 == 0 {
		e = o
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ap == 0 {
		i = o
		goto c
	}
	E = 3
	p = l3 + E
	if p&E == 0 {
		e = p
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aq == 0 {
		i = p
		goto c
	}
	t = l3 + 4
	if t&3 != 0 {
		i = t
		goto c
	}
	e = t
b:
	F = e - 5
	G = e - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 4
	I = F + H
	u = G + H
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = u
		goto n
	}
	L = I
	v = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	O = L + N
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ar != 0 {
		L = O
		v = v + N
		goto o
	}
	i = O
c:
	f = i - l3
p:
	m.StepsLeft = b - 1
	j = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	P = j + 16
	if f != 0 {
		goto q
	}
r:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(f+P))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j
f:
	m.StepsLeft = b - 1
	Fn1459(m, B, l4, c+32)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ax == 0 {
		goto s
	}
	if l1&3 == 0 {
		g = l1
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if az == 0 {
		goto t
	}
	q = l1 + 1
	if q&3 == 0 {
		g = q
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aA == 0 {
		k = q
		goto e
	}
	r = l1 + 2
	if r&3 == 0 {
		g = r
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aB == 0 {
		k = r
		goto e
	}
	R = 3
	s = l1 + R
	if s&R == 0 {
		g = s
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aC == 0 {
		k = s
		goto e
	}
	w = l1 + 4
	if w&3 != 0 {
		k = w
		goto e
	}
	g = w
d:
	S = g - 5
	T = g - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	x = T + U
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = x
		goto u
	}
	Y = V
	y = x
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aD != 0 {
		Y = aa
		y = y + Z
		goto v
	}
	k = aa
e:
	h = k - l1
w:
	m.StepsLeft = b - 1
	l = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ab = l + 16
	if h != 0 {
		goto x
	}
y:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(h+ab))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	d = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(aH)
	aV = *(*int64)(unsafe.Add(a, _consts[214]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[215]))
	*(*int64)(unsafe.Add(a, uint32(d)+23)) = aW
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	aJ = Fn4113(m, aI, d, c+96, 3, c+48)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aL&64 != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = aM - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4337(m, c+80)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+48)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+32)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aJ == -1 {
		goto z
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if af&254 != 2 {
		z = 0
		goto i
	}
	z = base.B2i32(af == 3)
i:
	m.StepsLeft = b - 1
	Fn4337(m, c+96)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	A = z
j:
	m.G0 = c + 112
	m.StepsLeft = b
	return A
k:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 4
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = av
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	Q = 0
	m.StepsLeft = b - 1
	Fn5906(m, Q, 2, 8516287, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = Q
	goto j
l:
	if l2 != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	ah = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ah
	if l3 == 0 {
		goto f
	}
	D = c + 80
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = b - 1
	Fn2857(m, D, 0, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn2857(m, D, 1, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
m:
	f = 0
	goto p
q:
	base.MemoryCopy(m, P, l3, f)
	goto r
s:
	m.StepsLeft = b - 1
	Fn4337(m, c+80)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = 0
	goto j
t:
	h = 0
	goto w
x:
	base.MemoryCopy(m, ab, l1, h)
	goto y
z:
	aR = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ad = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aS + ad
	ae = 0
	m.StepsLeft = b - 1
	Fn5906(m, ae, 2, 8568773, c+ad)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	z = ae
	goto i
}
func Fn2094(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aj, bE, c, bF, ak, bG, P, bH, al, bI, bJ, bK, e, bL, u, bM int32
	var v, bN, w, bO, x, bP, Q, h, am, an, ao, ap, R, aq, ar, as int32
	var S, at, au, bQ, o, av, T, bR, aw, bS, bT, bU, f, bV, y, bW int32
	var z, bX, A, bY, B, bZ, U, i, ax, ay, az, aA, V, aB, aC, aD int32
	var W, aE, aF, b0, p, aG, aH, aI, aJ, aK, aL, aM, aN, b1, b2, b3 int32
	var aO, b4, aP, d, j, b5, C, b6, D, b7, E, b8, X, k, aQ, aR int32
	var aS, aT, Y, aU, aV, aW, Z, aX, aY, b9, q, F, aZ, aa, ab, a0 int32
	var a1, ca, G, a2, cb, H, a3, cc, cd, ce, a4, a5, cf, cg, r, ch int32
	var ci, a6, cj, ck, cl, cm, cn, a7, co, cp, cq, cr, cs, ct, ac, a8 int32
	var a9, g, ba, cu, I, cv, J, cw, K, cx, ad, l, bb, bc, bd, be int32
	var ae, bf, bg, bh, af, bi, bj, cy, s, bk, cz, L, cA, N, cB, bl int32
	var O, cC, ag, n, bm, bn, bo, bp, ah, bq, br, bs, ai, bt, bu, cD int32
	var t, bv, cE, bw, bx, by, bz, bA, bB, bC, bD, cF, cG, cH, cI int32
	aj = 0
	bE = m.G0
	c = bE - 12304
	m.G0 = c
	bF = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if bF != 2 {
		goto p
	}
	P = l0 + 48
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bH == 6 {
		goto q
	}
	m.StepsLeft = a - 1
	bI = Fn2829(m, P, c+8208, 1)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[216])))
	e = bK
s:
	if e == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(b, uint32(e)+12))
	u = e + 16
	if u&3 == 0 {
		h = u
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if bM == 0 {
		goto t
	}
	v = e + 17
	if v&3 == 0 {
		h = v
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bN == 0 {
		o = v
		goto d
	}
	w = e + 18
	if w&3 == 0 {
		h = w
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bO == 0 {
		o = w
		goto d
	}
	x = e + 19
	if x&3 == 0 {
		h = x
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bP == 0 {
		o = x
		goto d
	}
	Q = e + 20
	if Q&3 != 0 {
		o = Q
		goto d
	}
	h = Q
c:
	am = h - 5
	an = h - 4
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = 4
	ap = am + ao
	R = an + ao
	aq = *(*int32)(unsafe.Add(b, uint32(R)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = R
		goto u
	}
	as = ap
	S = R
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = 1
	au = as + at
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bQ != 0 {
		as = au
		S = S + at
		goto v
	}
	o = au
d:
	av = o - u
w:
	if bL == av {
		goto n
	}
r:
	aH = 1
	aI = P
	aJ = 9
x:
	aK = aJ
	aL = aH
	aM = aI
	aN = 16
y:
	m.StepsLeft = a - 1
	Fn2807(m, aK, aL, 0, aN, aM)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
b:
	m.G0 = c + 12304
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	b2 = Fn2284(m, f+16, c+8208)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto z
	}
	aP = 16
	d = c + aP
	base.MemoryCopy(m, d, c+8208, int32(4096))
	j = e + aP
	if d&3 == 0 {
		k = d
		goto e
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if b5 == 0 {
		goto A
	}
	C = c + 17
	if C&3 == 0 {
		k = C
		goto e
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if b6 == 0 {
		q = C
		goto f
	}
	D = c + 18
	if D&3 == 0 {
		k = D
		goto e
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if b7 == 0 {
		q = D
		goto f
	}
	E = c + 19
	if E&3 == 0 {
		k = E
		goto e
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if b8 == 0 {
		q = E
		goto f
	}
	X = c + 20
	if X&3 != 0 {
		q = X
		goto f
	}
	k = X
e:
	aQ = k - 5
	aR = k - 4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = 4
	aT = aQ + aS
	Y = aR + aS
	aU = *(*int32)(unsafe.Add(b, uint32(Y)))
	aV = -2139062144
	if (16843008-aU|aU)&aV == aV {
		aQ = aT
		aR = Y
		goto B
	}
	aW = aT
	Z = Y
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = 1
	aY = aW + aX
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if b9 != 0 {
		aW = aY
		Z = Z + aX
		goto C
	}
	q = aY
f:
	F = q - d
D:
	aZ = 0
	if F == aZ {
		goto E
	}
	aa = d + F
	ab = aZ
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = ab + (aa - 1)
	if uint32(a0) < uint32(d) {
		goto G
	}
	a1 = ab - 1
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if ca == 47 {
		ab = a1
		goto F
	}
	G = a1
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = G + aa
	if uint32(d) <= uint32(a2) {
		goto I
	}
	cd = 46
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(cd)
	r = 1
g:
	m.StepsLeft = a - 1
	ch = Fn2286(m, j, c+4112, d, r)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto J
	}
	m.StepsLeft = a - 1
	ck = Fn2409(m, c+8208, 0, 64)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto K
	}
L:
	a7 = 0
	m.StepsLeft = a - 1
	Fn5906(m, a7, 2, 8527799, a7)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
p:
	ak = 2
	m.StepsLeft = a - 1
	Fn2806(m, ak, ak)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG == 0 {
		aK = 1
		aL = aj
		aM = aj
		aN = 0
		goto y
	}
a:
	m.StepsLeft = a
	return
n:
	T = l0 - -64
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bR == 6 {
		goto M
	}
	m.StepsLeft = a - 1
	bS = Fn2829(m, T, c+8208, 2)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		goto N
	}
	bU = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[216])))
	f = bU
O:
	if f == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(b, uint32(f)+12))
	y = f + 16
	if y&3 == 0 {
		i = y
		goto h
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bW == 0 {
		goto P
	}
	z = f + 17
	if z&3 == 0 {
		i = z
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bX == 0 {
		p = z
		goto i
	}
	A = f + 18
	if A&3 == 0 {
		i = A
		goto h
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bY == 0 {
		p = A
		goto i
	}
	B = f + 19
	if B&3 == 0 {
		i = B
		goto h
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bZ == 0 {
		p = B
		goto i
	}
	U = f + 20
	if U&3 != 0 {
		p = U
		goto i
	}
	i = U
h:
	ax = i - 5
	ay = i - 4
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = 4
	aA = ax + az
	V = ay + az
	aB = *(*int32)(unsafe.Add(b, uint32(V)))
	aC = -2139062144
	if (16843008-aB|aB)&aC == aC {
		ax = aA
		ay = V
		goto Q
	}
	aD = aA
	W = V
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 1
	aF = aD + aE
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if b0 != 0 {
		aD = aF
		W = W + aE
		goto R
	}
	p = aF
i:
	aG = p - y
S:
	if bV == aG {
		goto o
	}
N:
	aH = 2
	aI = T
	aJ = 9
	goto x
q:
	al = *(*int32)(unsafe.Add(b, uint32(P)))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[216]))) = al
	e = al
	goto s
t:
	av = 0
	goto w
M:
	aw = *(*int32)(unsafe.Add(b, uint32(T)))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[216]))) = aw
	f = aw
	goto O
P:
	aG = 0
	goto S
z:
	aO = 0
	m.StepsLeft = a - 1
	Fn5906(m, aO, 2, 8390781, aO)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
A:
	F = 0
	goto D
E:
	r = 0
	goto g
G:
	cg = 47
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(cg)
	r = 1
	goto g
T:
	a4 = F + H
	a5 = 1
	cf = 0
	*(*uint8)(unsafe.Add(b, uint32(d+a4+a5))) = uint8(cf)
	r = a4 + a5
	goto g
U:
	ce = 47
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(ce)
	r = 1
	goto g
I:
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if cb != 47 {
		G = G - 1
		goto H
	}
	H = G
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = H + aa
	if uint32(a3) < uint32(d) {
		goto U
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if cc != 47 {
		goto T
	}
	H = H - 1
	goto V
J:
	a6 = 0
	m.StepsLeft = a - 1
	Fn5906(m, a6, 2, 8390781, a6)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
W:
	m.StepsLeft = a - 1
	cp = Fn2287(m, c+4112)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto X
	}
	m.StepsLeft = a - 1
	cr = Fn2287(m, c+8208)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto Y
	}
	ct = m.G0
	ac = ct - 16
	m.G0 = ac
	m.StepsLeft = a - 1
	a8 = Fn5994(m, c+8208, ac+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	a9 = -1
	if a8 == a9 {
		goto Z
	}
	g = *(*int32)(unsafe.Add(b, _consts[217]))
	ba = 0
	if j&3 == ba {
		l = j
		goto j
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if cu == 0 {
		goto aa
	}
	I = e + 17
	if I&3 == 0 {
		l = I
		goto j
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if cv == 0 {
		s = I
		goto k
	}
	J = e + 18
	if J&3 == 0 {
		l = J
		goto j
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if cw == 0 {
		s = J
		goto k
	}
	K = e + 19
	if K&3 == 0 {
		l = K
		goto j
	}
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if cx == 0 {
		s = K
		goto k
	}
	ad = e + 20
	if ad&3 != 0 {
		s = ad
		goto k
	}
	l = ad
j:
	bb = l - 5
	bc = l - 4
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = 4
	be = bb + bd
	ae = bc + bd
	bf = *(*int32)(unsafe.Add(b, uint32(ae)))
	bg = -2139062144
	if (16843008-bf|bf)&bg == bg {
		bb = be
		bc = ae
		goto ab
	}
	bh = be
	af = ae
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = 1
	bj = bh + bi
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if cy != 0 {
		bh = bj
		af = af + bi
		goto ac
	}
	s = bj
k:
	bk = s - j
ad:
	if g&3 == 0 {
		n = g
		goto l
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if cz == 0 {
		goto ae
	}
	L = g + 1
	if L&3 == 0 {
		n = L
		goto l
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if cA == 0 {
		t = L
		goto m
	}
	N = g + 2
	if N&3 == 0 {
		n = N
		goto l
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if cB == 0 {
		t = N
		goto m
	}
	bl = 3
	O = g + bl
	if O&bl == 0 {
		n = O
		goto l
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if cC == 0 {
		t = O
		goto m
	}
	ag = g + 4
	if ag&3 != 0 {
		t = ag
		goto m
	}
	n = ag
l:
	bm = n - 5
	bn = n - 4
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = 4
	bp = bm + bo
	ah = bn + bo
	bq = *(*int32)(unsafe.Add(b, uint32(ah)))
	br = -2139062144
	if (16843008-bq|bq)&br == br {
		bm = bp
		bn = ah
		goto af
	}
	bs = bp
	ai = ah
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = 1
	bu = bs + bt
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if cD != 0 {
		bs = bu
		ai = ai + bt
		goto ag
	}
	t = bu
m:
	bv = t - g
ah:
	m.StepsLeft = a - 1
	cE = m.Wasi_snapshot_preview1.Path_symlink(m, j, bk, a8, g, bv)
	b = m.M
	a = m.StepsLeft
	bw = cE & 65535
	if bw == 0 {
		bx = ba
		goto ai
	}
	*(*int32)(unsafe.Add(b, _consts[218])) = bw
	bx = -1
ai:
	by = bx
aj:
	m.G0 = ac + 16
	if by == -1 {
		goto ak
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
K:
	m.StepsLeft = a - 1
	cm = Fn2409(m, c+4112, 0, 64)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto W
	}
	goto L
X:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
Y:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
Z:
	*(*int32)(unsafe.Add(b, _consts[218])) = 44
	by = a9
	goto aj
aa:
	bk = 0
	goto ad
ae:
	bv = 0
	goto ah
ak:
	bz = *(*int32)(unsafe.Add(b, _consts[218]))
	bA = *(*int32)(unsafe.Add(b, _consts[219]))
	if bA == 0 {
		goto al
	}
	bC = bA
am:
	if uint32(bz) <= 76 {
		goto an
	}
	bD = 0
ao:
	cF = int32(*(*uint16)(unsafe.Add(b, uint32(bD<<1)+uint32(_consts[220]))))
	cG = *(*int32)(unsafe.Add(b, uint32(bC)+20))
	m.StepsLeft = a - 1
	cH = Fn6051(m, cF+10414028, cG)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = cH
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8435481, c)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
al:
	bB = 28034768
	*(*int32)(unsafe.Add(b, _consts[219])) = bB
	bC = bB
	goto am
an:
	bD = bz
	goto ao
}
func Fn2095(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, bb, c, bc, W, bd, F, be, X, bf, bg, bh, d, bi, q, bj int32
	var r, bk, s, bl, t, bm, G, h, Y, Z, aa, ab, H, ac, ad, ae int32
	var I, af, ag, bn, l, ah, J, bo, ai, bp, bq, br, e, bs, u, bt int32
	var v, bu, w, bv, x, bw, K, i, aj, ak, al, am, L, an, ao, ap int32
	var N, aq, ar, bx, n, as, at, au, av, aw, ax, ay, az, by, aA, bz int32
	var bA, aB, aC, bB, bC, aD, bD, bE, bF, bG, bH, aE, bI, bJ, bK, bL int32
	var bM, bN, y, aF, f, aG, g, O, bO, z, bP, A, bQ, aH, B, bR int32
	var P, j, aI, aJ, aK, aL, Q, aM, aN, aO, R, aP, aQ, bS, o, aR int32
	var bT, C, bU, D, bV, aS, E, bW, S, k, aT, aU, aV, aW, T, aX int32
	var aY, aZ, U, a0, a1, bX, p, a2, bY, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bZ, b0, b1, b2 int32
	V = 0
	bb = m.G0
	c = bb - 8208
	m.G0 = c
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if bc != 2 {
		goto n
	}
	F = l0 + 48
	be = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if be == 6 {
		goto o
	}
	m.StepsLeft = a - 1
	bf = Fn2829(m, F, c+4112, 1)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[221])))
	d = bh
q:
	if d == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(b, uint32(d)+12))
	q = d + 16
	if q&3 == 0 {
		h = q
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if bj == 0 {
		goto r
	}
	r = d + 17
	if r&3 == 0 {
		h = r
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if bk == 0 {
		l = r
		goto d
	}
	s = d + 18
	if s&3 == 0 {
		h = s
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if bl == 0 {
		l = s
		goto d
	}
	t = d + 19
	if t&3 == 0 {
		h = t
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if bm == 0 {
		l = t
		goto d
	}
	G = d + 20
	if G&3 != 0 {
		l = G
		goto d
	}
	h = G
c:
	Y = h - 5
	Z = h - 4
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 4
	ab = Y + aa
	H = Z + aa
	ac = *(*int32)(unsafe.Add(b, uint32(H)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = H
		goto s
	}
	ae = ab
	I = H
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 1
	ag = ae + af
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bn != 0 {
		ae = ag
		I = I + af
		goto t
	}
	l = ag
d:
	ah = l - q
u:
	if bi == ah {
		goto k
	}
p:
	at = 1
	au = F
	av = 9
v:
	aw = av
	ax = at
	ay = au
	az = 16
w:
	m.StepsLeft = a - 1
	Fn2807(m, aw, ax, 0, az, ay)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
b:
	m.G0 = c + 8208
	m.StepsLeft = a
	return
l:
	aA = e + 16
	m.StepsLeft = a - 1
	bz = Fn2284(m, aA, c+4112)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto x
	}
y:
	aD = 0
	m.StepsLeft = a - 1
	Fn5906(m, aD, 2, 8390781, aD)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
n:
	W = 2
	m.StepsLeft = a - 1
	Fn2806(m, W, W)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd == 0 {
		aw = 1
		ax = V
		ay = V
		az = 0
		goto w
	}
a:
	m.StepsLeft = a
	return
k:
	J = l0 - -64
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bo == 6 {
		goto z
	}
	m.StepsLeft = a - 1
	bp = Fn2829(m, J, c+4112, 2)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto A
	}
	br = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[221])))
	e = br
B:
	if e == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(b, uint32(e)+12))
	u = e + 16
	if u&3 == 0 {
		i = u
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if bt == 0 {
		goto C
	}
	v = e + 17
	if v&3 == 0 {
		i = v
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bu == 0 {
		n = v
		goto f
	}
	w = e + 18
	if w&3 == 0 {
		i = w
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bv == 0 {
		n = w
		goto f
	}
	x = e + 19
	if x&3 == 0 {
		i = x
		goto e
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bw == 0 {
		n = x
		goto f
	}
	K = e + 20
	if K&3 != 0 {
		n = K
		goto f
	}
	i = K
e:
	aj = i - 5
	ak = i - 4
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 4
	am = aj + al
	L = ak + al
	an = *(*int32)(unsafe.Add(b, uint32(L)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = L
		goto D
	}
	ap = am
	N = L
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = 1
	ar = ap + aq
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bx != 0 {
		ap = ar
		N = N + aq
		goto E
	}
	n = ar
f:
	as = n - u
F:
	if bs == as {
		goto l
	}
A:
	at = 2
	au = J
	av = 9
	goto v
o:
	X = *(*int32)(unsafe.Add(b, uint32(F)))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[221]))) = X
	d = X
	goto q
r:
	ah = 0
	goto u
z:
	ai = *(*int32)(unsafe.Add(b, uint32(J)))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[221]))) = ai
	e = ai
	goto B
C:
	as = 0
	goto F
G:
	m.StepsLeft = a - 1
	bE = Fn2409(m, c+4112, 0, 64)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto H
	}
I:
	aE = 0
	m.StepsLeft = a - 1
	Fn5906(m, aE, 2, 8527826, aE)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
x:
	aB = 16
	aC = d + aB
	m.StepsLeft = a - 1
	bB = Fn2284(m, aC, c+aB)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto G
	}
	goto y
J:
	m.StepsLeft = a - 1
	bJ = Fn2287(m, c+16)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto K
	}
	m.StepsLeft = a - 1
	bL = Fn2287(m, c+4112)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto L
	}
	bN = m.G0
	y = bN - 16
	m.G0 = y
	m.StepsLeft = a - 1
	aF = Fn5994(m, aC, y+8, 28034736, 28034740, 1)
	b = m.M
	a = m.StepsLeft
	if aF == -1 {
		goto m
	}
	f = *(*int32)(unsafe.Add(b, _consts[222]))
	m.StepsLeft = a - 1
	aG = Fn5994(m, aA, y+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	if aG == -1 {
		goto m
	}
	g = *(*int32)(unsafe.Add(b, _consts[217]))
	O = 0
	if f&3 == O {
		j = f
		goto g
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bO == 0 {
		goto M
	}
	z = f + 1
	if z&3 == 0 {
		j = z
		goto g
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bP == 0 {
		o = z
		goto h
	}
	A = f + 2
	if A&3 == 0 {
		j = A
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bQ == 0 {
		o = A
		goto h
	}
	aH = 3
	B = f + aH
	if B&aH == 0 {
		j = B
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bR == 0 {
		o = B
		goto h
	}
	P = f + 4
	if P&3 != 0 {
		o = P
		goto h
	}
	j = P
g:
	aI = j - 5
	aJ = j - 4
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = 4
	aL = aI + aK
	Q = aJ + aK
	aM = *(*int32)(unsafe.Add(b, uint32(Q)))
	aN = -2139062144
	if (16843008-aM|aM)&aN == aN {
		aI = aL
		aJ = Q
		goto N
	}
	aO = aL
	R = Q
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = 1
	aQ = aO + aP
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if bS != 0 {
		aO = aQ
		R = R + aP
		goto O
	}
	o = aQ
h:
	aR = o - f
P:
	if g&3 == 0 {
		k = g
		goto i
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if bT == 0 {
		goto Q
	}
	C = g + 1
	if C&3 == 0 {
		k = C
		goto i
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bU == 0 {
		p = C
		goto j
	}
	D = g + 2
	if D&3 == 0 {
		k = D
		goto i
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bV == 0 {
		p = D
		goto j
	}
	aS = 3
	E = g + aS
	if E&aS == 0 {
		k = E
		goto i
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bW == 0 {
		p = E
		goto j
	}
	S = g + 4
	if S&3 != 0 {
		p = S
		goto j
	}
	k = S
i:
	aT = k - 5
	aU = k - 4
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = 4
	aW = aT + aV
	T = aU + aV
	aX = *(*int32)(unsafe.Add(b, uint32(T)))
	aY = -2139062144
	if (16843008-aX|aX)&aY == aY {
		aT = aW
		aU = T
		goto R
	}
	aZ = aW
	U = T
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = 1
	a1 = aZ + a0
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if bX != 0 {
		aZ = a1
		U = U + a0
		goto S
	}
	p = a1
j:
	a2 = p - g
T:
	m.StepsLeft = a - 1
	bY = m.Wasi_snapshot_preview1.Path_link(m, aF, O, f, aR, aG, g, a2)
	b = m.M
	a = m.StepsLeft
	a3 = bY & 65535
	if a3 == 0 {
		a4 = O
		goto U
	}
	*(*int32)(unsafe.Add(b, _consts[218])) = a3
	a4 = -1
U:
	a5 = a4
V:
	m.G0 = y + 16
	if a5 == -1 {
		goto W
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
H:
	m.StepsLeft = a - 1
	bG = Fn2409(m, c+16, 0, 64)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto J
	}
	goto I
K:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
L:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
m:
	*(*int32)(unsafe.Add(b, _consts[218])) = 44
	a5 = -1
	goto V
M:
	aR = 0
	goto P
Q:
	a2 = 0
	goto T
W:
	a6 = *(*int32)(unsafe.Add(b, _consts[218]))
	a7 = *(*int32)(unsafe.Add(b, _consts[219]))
	if a7 == 0 {
		goto X
	}
	a9 = a7
Y:
	if uint32(a6) <= 76 {
		goto Z
	}
	ba = 0
aa:
	bZ = int32(*(*uint16)(unsafe.Add(b, uint32(ba<<1)+uint32(_consts[220]))))
	b0 = *(*int32)(unsafe.Add(b, uint32(a9)+20))
	m.StepsLeft = a - 1
	b1 = Fn6051(m, bZ+10414028, b0)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = b1
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8435481, c)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
X:
	a8 = 28034768
	*(*int32)(unsafe.Add(b, _consts[219])) = a8
	a9 = a8
	goto Y
Z:
	ba = a6
	goto aa
}
func Fn2136(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ag, C, ah, D, q, E, ai, F, G, H, I, aj, ak, al, l int32
	var am, an, h, r, n, c, g, s, t, u, i, v, J, w, j, K int32
	var x, ao, ap, aq, ar, as, at, k, y, au, L, N, av, O, aw, P int32
	var Q, ax, ay, az, aA, aB, R, d, S, aC, aD, aE, aF, aG, T, U int32
	var z, V, o, W, X, aH, aI, e, aJ, aK, aL, aM, Y, aN, aO, Z int32
	var aa, A, ab, p, ac, ad, aP, aQ, f, ae, aR, aS, aT, aU int32
	var af int64
	B = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag != B {
		goto f
	}
	q = l0 + 48
	E = 9
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == E {
		goto g
	}
	F = 1
	G = E
	H = q
	I = 14
h:
	m.StepsLeft = b - 1
	Fn2807(m, G, F, 0, I, H)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, _consts[223]))
	m.StepsLeft = b - 1
	l = Fn4135(m, ak, 8441137, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
f:
	C = 1
	m.StepsLeft = b - 1
	Fn2806(m, C, C)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		D = 0
		F = D
		G = B
		H = 0
		I = D
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	an = m.G0
	h = an - 16
	m.G0 = h
	af = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(h))) = af
	r = -1
	n = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if n == 0 {
		f = r
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c == 0 {
		f = r
		goto b
	}
	s = h + 8
	u = h
	v = l
	w = 2
	g = s
	t = u
	i = v
	J = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, i, g, t, 0, J)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	switch ar {
	case 0:
		f = r
		goto b
	case 1:
		goto m
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(i)+24))
	s = t
	u = g
	v = at
	w = 0
	g = s
	t = u
	i = v
	J = w
	goto k
b:
	m.G0 = h + 16
	if f == -1 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4131(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn543(m, l)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto j
m:
	f = 0
	goto b
o:
	k = 0
	if j == k {
		f = k
		goto b
	}
	if c+8 == n {
		goto p
	}
	if n != c+20 {
		f = k
		goto b
	}
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		f = k
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = b - 1
	Y = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, aK)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if 0 < Y {
		goto r
	}
s:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Z != 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab == 0 {
		p = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = A
	p = A
c:
	if p == 0 {
		goto u
	}
	ad = p
v:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aP
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn535(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto q
l:
	j = 0
	K = g
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(K)))
	if x == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)+16))
	j = ao + j
	K = x
	goto x
p:
	y = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < y {
		goto y
	}
z:
	av = *(*int32)(unsafe.Add(a, uint32(c)+104))
	O = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(av-O) < uint32(j) {
		goto A
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		f = k
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if S != 0 {
		goto B
	}
C:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aF + aG
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T != 0 {
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V == 0 {
		o = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	o = z
e:
	if o == 0 {
		goto E
	}
	X = o
F:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aH
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn535(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
y:
	au = *(*int32)(unsafe.Add(a, uint32(c)+112))
	L = au - y
	if L != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	goto z
H:
	N = *(*int32)(unsafe.Add(a, uint32(c)+100))
	base.MemoryCopy(m, N, y+N, L)
	goto I
A:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+116))
	P = aw + (j + O)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if ax&1 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aA = Fn4611(m, Q, P)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	R = aA
K:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = R
	goto d
J:
	m.StepsLeft = b - 1
	ay = Fn4617(m, Q, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = ay
	goto K
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, aC+aD, aE, S)
	goto C
D:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	o = U
	goto e
E:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W == 0 {
		goto G
	}
	X = W
	goto F
r:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aO + Y
	goto s
t:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	p = aa
	goto c
u:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ac == 0 {
		goto w
	}
	ad = ac
	goto v
n:
	ae = 0
	m.StepsLeft = b - 1
	Fn5906(m, ae, 2, 8470921, ae)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
}
func Fn2151(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, W, j, y, X, z, Y, A, r, Z, B, C, aa, ab, D, E int32
	var F, G, ac, ad, s, H, k, I, e, ae, t, u, h, l, n, J int32
	var af, v, o, K, L, N, c, f, O, ag, w, P, ah, p, ai, Q int32
	var R, aj, ak, al, am, an, ao, d, i, g, ap, aq, S, ar, as, T int32
	var at, au, av, aw, ax, ay, az, q, U, aA, aB, V int32
	x = 0
	W = m.G0
	j = W - 16
	m.G0 = j
	y = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != y {
		goto g
	}
	r = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto h
	}
	C = 1
	m.StepsLeft = b - 1
	aa = Fn2829(m, r, j+12, C)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto i
	}
	D = C
	E = r
	F = 9
	G = 4
j:
	m.StepsLeft = b - 1
	Fn2807(m, F, D, 0, G, E)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	m.G0 = j + 16
	m.StepsLeft = b
	return
e:
	H = s + 16
	k = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if k != 0 {
		goto k
	}
l:
	q = 0
m:
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aB&64 != 0 {
		goto o
	}
	V = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	goto d
i:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = ad
	goto e
g:
	z = 1
	m.StepsLeft = b - 1
	Fn2806(m, z, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		A = 0
		D = A
		E = x
		F = y
		G = A
		goto j
	}
a:
	m.StepsLeft = b
	return
h:
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	s = B
	goto e
k:
	I = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_mul(base.F64_convert_i32_u(k), float64(0.75))))
	m.StepsLeft = b - 1
	e = Fn4609(m, I&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = H + k
	u = e + 16
	h = H
	l = u
	n = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(h) {
		d = h
		i = l
		g = n
		goto f
	}
	J = h + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = af & 63
	if v == 32 {
		goto r
	}
	o = v ^ 32
	if uint32(k) < uint32(o) {
		goto b
	}
	if v == 13 {
		goto s
	}
	K = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(base.F64_convert_i32_u(o), float64(1.33))))
t:
	L = J + K
	if uint32(t) < uint32(L) {
		goto b
	}
	N = n + o
	c = h + 2
	f = l
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = c - 1
	if uint32(O) < uint32(L) {
		goto v
	}
	if 44 < uint32(o) {
		h = c
		l = f
		n = N
		goto q
	}
	d = c - 1
	i = f
	g = N
f:
	if uint32(g) <= uint32(i-u) {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	S = 2
	ar = int32(uint32(ap)>>4)&3 | aq<<(uint(S)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ar)
	if uint32(g) < uint32(S) {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	T = 2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	au = int32(uint32(as)>>(uint(T)%32))&15 | at<<4 ^ 8
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(au)
	if g == T {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ax = av&63 | aw<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(ax)
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(ay)
	q = e
	goto m
b:
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto l
r:
	d = J
	i = l
	g = n
	goto f
s:
	K = 60
	goto t
v:
	if uint32(t) < uint32(c+3) {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	w = 4
	P = 3
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	p = 2
	ai = int32(uint32(ag)>>(uint(w)%32))&P | ah<<(uint(p)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ai)
	Q = 1
	R = c + Q
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	al = int32(uint32(aj)>>(uint(p)%32))&15 | ak<<(uint(w)%32) ^ 8
	*(*uint8)(unsafe.Add(a, uint32(f+Q))) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+p))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ao = am&63 | an<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(ao)
	c = c + w
	f = f + P
	goto u
n:
	U = 0
	m.StepsLeft = b - 1
	Fn5906(m, U, 2, 8472337, U)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	V = 6
	goto p
}
func Fn2174(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, ak, c, j, H, al, x, am, I, J, an, ao, K, L, N, k int32
	var y, ap, aq, O, ar, as, z, P, at, au, av, aw, A, d, ax, l int32
	var ay, n, az, o, aA, p, aB, B, e, Q, R, S, T, C, U, V int32
	var W, D, X, Y, aC, f, Z, E, F, aa, ab, aD, aE, aF, aG, q int32
	var r, s, ac, ad, ae, af, aH, t, ag, g, u, v, w, aI, aJ, aK int32
	var aL, ah, G, aM, aN, aO, aP, aQ, ai, aR, aS, h, aj int32
	_ = aP
	i = 0
	ak = m.G0
	c = ak - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j-5) <= 4294967291 {
		goto m
	}
	x = l0 + 48
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if am == 6 {
		goto n
	}
	I = 1
	J = c + 12
	m.StepsLeft = a - 1
	an = Fn2829(m, x, J, I)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		K = J
		goto i
	}
	q = 4
	r = x
	s = I
f:
	ac = 9
	ad = q
	ae = r
	af = s
o:
	m.StepsLeft = a - 1
	Fn2807(m, ac, af, 0, ad, ae)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	v = L + 16
	w = -1
	aI = *(*int32)(unsafe.Add(b, uint32(c)+8))
	switch aI - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
	m.StepsLeft = a - 1
	Fn5903(m, v, 5)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	h = 0
c:
	aj = h
t:
	if aj == -1 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto j
h:
	if t != 0 {
		goto v
	}
	ag = 0
w:
	g = E
	u = ag
	goto b
m:
	H = 1
	m.StepsLeft = a - 1
	Fn2806(m, H, 4)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		ac = H
		ad = i
		ae = i
		af = i
		goto o
	}
a:
	m.StepsLeft = a
	return
i:
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	N = *(*int32)(unsafe.Add(b, uint32(L)+12))
	k = 0
	if j == 1 {
		g = k
		u = k
		goto b
	}
	y = l0 - -64
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if ap == 4 {
		goto x
	}
	O = 2
	m.StepsLeft = a - 1
	ar = Fn2822(m, y, c+8, O)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto k
	}
	q = k
	r = y
	s = O
	goto f
n:
	K = x
	goto i
k:
	if uint32(j) < 3 {
		g = k
		u = 0
		goto b
	}
	z = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if P != 6 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(b, uint32(z)))
	A = aw
z:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = A
	d = A
A:
	if d != 0 {
		goto B
	}
C:
	if d != 0 {
		goto D
	}
	E = 0
E:
	if j != 4 {
		g = E
		u = 0
		goto b
	}
	F = l0 + 96
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if aa == 6 {
		goto F
	}
	if aa == 1 {
		t = 0
		goto h
	}
	ab = 4
	m.StepsLeft = a - 1
	aD = Fn2829(m, F, c+12, ab)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto G
	}
	q = 5
	r = F
	s = ab
	goto f
x:
	aq = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aq
	goto k
F:
	aG = *(*int32)(unsafe.Add(b, uint32(F)))
	t = aG
	goto h
l:
	q = 17
	r = z
	s = 3
	goto f
y:
	if P == 1 {
		A = 0
		goto z
	}
	m.StepsLeft = a - 1
	at = Fn2829(m, z, c+12, 3)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = av
	goto A
B:
	ax = *(*int32)(unsafe.Add(b, uint32(d)+12))
	l = d + 16
	if l&3 == 0 {
		e = l
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ay == 0 {
		goto H
	}
	n = d + 17
	if n&3 == 0 {
		e = n
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if az == 0 {
		f = n
		goto e
	}
	o = d + 18
	if o&3 == 0 {
		e = o
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aA == 0 {
		f = o
		goto e
	}
	p = d + 19
	if p&3 == 0 {
		e = p
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aB == 0 {
		f = p
		goto e
	}
	B = d + 20
	if B&3 != 0 {
		f = B
		goto e
	}
	e = B
d:
	Q = e - 5
	R = e - 4
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 4
	T = Q + S
	C = R + S
	U = *(*int32)(unsafe.Add(b, uint32(C)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = C
		goto I
	}
	W = T
	D = C
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 1
	Y = W + X
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aC != 0 {
		W = Y
		D = D + X
		goto J
	}
	f = Y
e:
	Z = f - l
K:
	if ax != Z {
		goto l
	}
	goto C
H:
	Z = 0
	goto K
D:
	E = d + 16
	goto E
G:
	aF = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = aF
	goto h
v:
	ag = t + 16
	goto w
s:
	ai = *(*int32)(unsafe.Add(b, _consts[224]))
	if ai == 0 {
		h = w
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[ai].(func(*base.Module, int32, int32))(m, v, -1)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto g
r:
	ah = 0
	m.StepsLeft = a - 1
	G = Fn2415(m, g, 8518471, 8, ah, ah)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if G == 0 {
		h = w
		goto c
	}
	m.StepsLeft = a - 1
	aN = Fn2389(m, G, v, N)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aP = Fn2379(m, G, 3)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aN == N {
		goto g
	}
	h = w
	goto c
q:
	m.StepsLeft = a - 1
	Fn4555(m, 8473912, 0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aj = -1
	goto t
p:
	m.StepsLeft = a - 1
	aJ = Fn2025(m, g, 8491296, v, u, 0)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto g
	}
	h = w
	goto c
u:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto j
}
func Fn2361(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Q, c, i, R, u, S, T, k, U, V, W, X, v, w, x int32
	var y, z, j, Y, Z, A, l, aa, B, C, ab, ac, D, n, E, o int32
	var ad, F, G, ae, af, ag, H, I, ah, p, ai, aj, J, ak, al, q int32
	var K, L, am, an, ao, N, ap, aq, ar, as, at, r, s, t, O, au int32
	var av, P, aw, d, e, f, g, ax int32
	h = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-7) <= 4294967290 {
		goto k
	}
	u = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 9 {
		goto l
	}
m:
	v = 1
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	if w != 0 {
		goto n
	}
	x = 9
o:
	if w != 0 {
		goto p
	}
	y = 14
q:
	d = y
	e = u
	f = v
	g = x
b:
	m.StepsLeft = b - 1
	Fn2807(m, g, f, 0, d, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 6)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		d = 0
		e = h
		f = h
		g = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	z = l0 - -64
	j = 9
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y != 7 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = 34
	if i == 2 {
		r = h
		s = A
		t = 44
		goto e
	}
	l = l0 + 80
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa == 6 {
		goto s
	}
	B = 3
	C = c + 12
	m.StepsLeft = b - 1
	ab = Fn2829(m, l, C, B)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		D = C
		goto g
	}
	d = 4
	e = l
	f = B
	g = j
	goto b
l:
	T = *(*int32)(unsafe.Add(a, _consts[225]))
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if T == U {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[226]))
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V == W {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto m
n:
	x = v
	goto o
p:
	y = 0
	goto q
r:
	d = 6
	e = z
	f = 2
	g = j
	goto b
e:
	m.StepsLeft = b - 1
	O = Fn2360(m, r, 5)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if O == -500 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	P = Fn2362(m, Z, z, base.I32_extend8_s(t), base.I32_extend8_s(s), O, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if P < 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 4 <= uint32(i) {
		goto u
	}
	if E != 1 {
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	r = h
	s = A
	t = ag
	goto e
s:
	D = l
	goto g
v:
	if ah != 1 {
		goto w
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	r = as
	s = ar
	t = at
	goto e
h:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8441848, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if i == 4 {
		goto d
	}
	p = l0 + 112
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ai == 6 {
		goto x
	}
	J = 5
	m.StepsLeft = b - 1
	ak = Fn2829(m, p, c+8, J)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto j
	}
	d = 4
	e = p
	f = J
	g = j
	goto b
u:
	o = l0 + 96
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ad == 6 {
		goto y
	}
	F = 4
	G = c + 12
	m.StepsLeft = b - 1
	ae = Fn2829(m, o, G, F)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		H = G
		goto i
	}
	d = 4
	e = o
	f = F
	g = j
	goto b
y:
	H = o
	goto i
d:
	if E == 1 {
		goto v
	}
	goto h
j:
	if i != 6 {
		goto d
	}
	q = l0 + 128
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if K != 6 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	N = ao
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	goto d
x:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	goto j
z:
	if K == 1 {
		N = 0
		goto A
	}
	L = 6
	m.StepsLeft = b - 1
	am = Fn2829(m, q, c+4, L)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto d
	}
	d = 5
	e = q
	f = L
	g = j
	goto b
w:
	m.StepsLeft = b - 1
	Fn2810(m, 4, 8441848, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, c, w, e, f, g, n, o, h, p, q, x, y, L, r int32
	var z, N, O, A, B, s, C, D, E, P, Q, F, R, t, G, H int32
	var d, u, S, T, U, I, V, W, X, Y, Z, aa, J, K, v, ab int32
	var ac, ad, i, j, ae int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	l = k + l2*28
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l)+24)))
	switch c - 46 {
	case 0, 1, 6:
		goto a
	case 2, 3, 4, 5, 7, 9, 10:
		r = l2
		goto d
	case 8:
		i = l2
		j = 3
		goto b
	case 11:
		goto m
	default:
	}
	if c == 14 {
		goto a
	}
	w = k + l3*28
	if c == 167 {
		goto n
	}
	if c == 77 {
		goto g
	}
	if c == 109 {
		goto a
	}
	if c == 125 {
		goto g
	}
	if base.B2i32(c == 146)|base.B2i32(c == 162) != 0 {
		goto a
	}
	if c != 68 {
		r = l2
		goto d
	}
	e = l
	f = l2
	g = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = e + 28
	if uint32(w) <= uint32(n) {
		q = f
		goto h
	}
	o = f + 1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e+52))))
	p = h - 59
	if uint32(p) <= 10 {
		goto o
	}
p:
	switch h - 128 {
	case 0:
		goto f
	case 1, 2, 3:
		goto i
	default:
	}
	if base.B2i32(h == 209)|base.B2i32(uint32(h-112) < 2) != 0 {
		goto f
	}
	if h != 118 {
		e = n
		f = o
		goto e
	}
f:
	e = n
	f = o
	g = g + 1
	goto e
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn2451(m, l0, l1, j, i, l3)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto a
n:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(w)+24)))
	if O == 70 {
		goto q
	}
	i = l2 + 1
	j = 0
	goto b
m:
	i = l2 + 1
	j = 2
	goto b
g:
	z = 1
	i = l2 + z
	j = z
	goto b
d:
	i = r + 1
	j = 0
	goto b
r:
	x = 1
	y = q + x
	m.StepsLeft = a - 1
	Fn2451(m, l0, l1, 4, l2+x, y)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if l3 == y {
		goto a
	}
	r = q
	goto d
h:
	goto r
i:
	if g == 0 {
		q = o
		goto h
	}
	e = n
	f = o
	g = g - 1
	goto e
o:
	if int32(1)<<(uint(p)%32)&1541 != 0 {
		goto f
	}
	if p == 1 {
		goto i
	}
	goto p
c:
	m.StepsLeft = a
	return
q:
	A = 28
	B = k + l3*A
	s = B - 4
	C = B + A
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 28
	E = C - D
	P = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if P == 70 {
		s = s - D
		C = E
		goto s
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	F = base.I32_div_s(E-Q, int32(28))
	if l3 != F {
		goto t
	}
u:
	t = (l1+N)<<4 + 48
	G = 28
	H = k + l3*G
	d = H - 24
	u = H - G
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(d+20))))
	if S != 167 {
		goto j
	}
	T = *(*int32)(unsafe.Add(b, uint32(d+8)))
	if T != t {
		goto j
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	I = 28
	V = base.I32_div_s(l-U+I, I)
	m.StepsLeft = a - 1
	Fn2451(m, l0, l1, 0, V, l3)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	m.StepsLeft = a
	return
t:
	m.StepsLeft = a - 1
	Fn2451(m, l0, l1, 0, F, l3)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto u
w:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	v = 28
	ab = base.I32_div_s(l-K+v, v)
	ac = base.I32_div_s(u-K, v)
	m.StepsLeft = a - 1
	Fn2451(m, l0, l1, 0, ab, ac)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	m.StepsLeft = a
	return
j:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(d+21))))
	if X&6 != 0 {
		goto x
	}
y:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d+22))))
	if Z&6 != 0 {
		goto z
	}
k:
	J = 28
	d = d - J
	u = u - J
	goto v
l:
	goto w
x:
	Y = *(*int32)(unsafe.Add(b, uint32(d)))
	if Y == t {
		goto l
	}
	goto y
z:
	aa = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if aa == t {
		goto l
	}
	goto k
	goto k
}
func Fn2532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, t, H, Y, Z, u, v, aa, I, w, J, o, p, ab, K int32
	var ac, ad, L, x, N, y, z, h, ae, af, ag, A, ah, ai, aj, B int32
	var l, ak, O, P, al, Q, am, an, ao, ap, g, C, n, R, aq, S int32
	var T, D, i, ar, q, as, U, V, E, j, at, r, au, f, F, av int32
	var G, aw, W, s, ax, ay, az, aA, c, aB, aC, d, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, k, aZ int32
	_, _ = Y, am
	X = m.G0
	e = X - 48
	m.G0 = e
	t = l0 + 40
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto j
	}
	u = H
k:
	v = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v+(aa|u)<<2)))
	if I == -1 {
		goto d
	}
	w = I + v
	J = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if J == l2 {
		y = w
		goto e
	}
	o = w
	p = J
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(ab != u) != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if K != ac {
		goto f
	}
	m.StepsLeft = b - 1
	ad = Fn6131(m, p+16, l2+16, K)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		y = o
		goto e
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if L == -1 {
		goto d
	}
	x = L + v
	N = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if N != l2 {
		o = x
		p = N
		goto l
	}
	y = x
e:
	z = y
m:
	if z == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+64))
	af = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if ae != af {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if (A^ah)&7 != 0 {
		B = A
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if aj&2 != 0 {
		goto a
	}
	B = A
h:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B&64 != 0 {
		goto o
	}
	if l0 == l {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if ao&2 == 0 {
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 == 0 {
		goto p
	}
g:
	g = *(*int32)(unsafe.Add(a, _consts[227]))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	R = C - n
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aq == 1 {
		goto q
	}
	if 152 <= uint32(R) {
		goto r
	}
	U = 168
	V = C - g
	if uint32(V) <= uint32(U) {
		goto s
	}
	E = V
t:
	m.StepsLeft = b - 1
	j = Fn4609(m, E)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[227])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + E
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 168
	r = j + 16
u:
	base.MemoryCopy(m, r, l3, int32(152))
	au = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = r
	F = au & -129
v:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F | 1048576
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if av == 2 {
		goto w
	}
x:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s == 0 {
		goto i
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ax&64 != 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
i:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	m.StepsLeft = b - 1
	az = Fn4453(m, t, l2, e+32)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aB != 95 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if aC != 95 {
		goto a
	}
	d = l2 + 16
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch aD - 5 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	}
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return
p:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = 16
	*(*int32)(unsafe.Add(a, uint32(e+20))) = aY + k
	*(*int32)(unsafe.Add(a, uint32(e+k))) = aX + k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1 + k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW + k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aV + k
	*(*int32)(unsafe.Add(a, uint32(e))) = aU + k
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8427274, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Y = Fn4509(m, l2)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = Z
	goto k
d:
	z = 0
	goto m
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	B = ag
	goto h
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ak&2 != 0 {
		goto F
	}
	O = l
G:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if al&2 != 0 {
		goto H
	}
	Q = P
I:
	m.StepsLeft = b - 1
	am = Fn2499(m, h, O, l3, Q, l0, 0, 68)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
F:
	O = l0
	goto G
H:
	Q = l0
	goto I
b:
	m.StepsLeft = b
	return
q:
	if 88 <= uint32(R) {
		goto J
	}
	S = 104
	T = C - g
	if uint32(T) <= uint32(S) {
		goto K
	}
	D = T
L:
	m.StepsLeft = b - 1
	i = Fn4609(m, D)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[227])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + D
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 104
	q = i + 16
M:
	base.MemoryCopy(m, q, l3, int32(88))
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = q
	F = as | 33554432
	goto v
J:
	*(*int32)(unsafe.Add(a, uint32(g))) = n + 88
	q = n
	goto M
K:
	D = S
	goto L
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = n + 152
	r = n
	goto u
s:
	E = U
	goto t
w:
	G = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if G != 0 {
		goto N
	}
O:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = W
	goto x
N:
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aw + 1
	goto O
c:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aS | 1073741824
	goto a
E:
	m.StepsLeft = b - 1
	aR = Fn6131(m, d, 8476573, 13)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = c
	goto a
P:
	m.StepsLeft = b - 1
	aP = Fn6131(m, d, 8449049, 11)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	aQ = Fn6131(m, d, 8476601, 11)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = c
	goto a
R:
	m.StepsLeft = b - 1
	aO = Fn6131(m, d, 8471418, 10)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = c
	goto a
D:
	m.StepsLeft = b - 1
	aN = Fn6131(m, d, 8514326, 12)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = c
	goto a
S:
	m.StepsLeft = b - 1
	aL = Fn6131(m, d, 8407109, 7)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	aM = Fn6131(m, d, 8406988, 7)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = c
	goto c
z:
	m.StepsLeft = b - 1
	aK = Fn6131(m, d, 8464400, 6)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = c
	goto a
y:
	m.StepsLeft = b - 1
	aI = Fn6131(m, d, 8408094, 5)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	aJ = Fn6131(m, d, 8407474, 5)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = c
	goto c
B:
	m.StepsLeft = b - 1
	aH = Fn6131(m, d, 8408299, 10)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = c
	goto a
C:
	m.StepsLeft = b - 1
	aF = Fn6131(m, d, 8408287, 11)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = c
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG | 2097152
	goto a
A:
	m.StepsLeft = b - 1
	aE = Fn6131(m, d, 8485098, 7)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = c
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = c
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c
	goto c
}
func Fn2739(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, W, c, w, x, X, p, Y, Z, y, aa, ab, q, ac, ad, z int32
	var ae, af, ag, ah, A, B, ai, aj, ak, al, C, j, am, g, an, r int32
	var D, s, h, ao, i, ap, k, d, aq, E, F, G, l, H, ar, as int32
	var at, e, au, I, J, n, K, av, aw, ax, t, ay, az, f, aA, aB int32
	var aC, aD, aE, aF, L, aG, u, aH, aI, aJ, o, aK, aL, aM, aN, N int32
	var O, P, Q, R, S, T, U, V, aO int32
	v = 0
	W = m.G0
	c = W - 16
	m.G0 = c
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x&-2 != 2 {
		goto g
	}
	p = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto h
	}
	y = 1
	m.StepsLeft = b - 1
	aa = Fn2829(m, p, c+12, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		N = p
		O = y
		goto e
	}
i:
	q = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 6 {
		goto j
	}
	z = 2
	m.StepsLeft = b - 1
	ae = Fn2829(m, q, c+8, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		N = q
		O = z
		goto e
	}
k:
	if x == 2 {
		j = 0
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ag - 2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	A = 3
	B = l0 + 80
	m.StepsLeft = b - 1
	ai = Fn2819(m, B, c+7, A)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto n
	}
	P = B
	Q = A
	R = 2
o:
	S = R
	T = P
	U = Q
	V = 9
p:
	m.StepsLeft = b - 1
	Fn2807(m, V, U, 0, S, T)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		S = 0
		T = v
		U = v
		V = w
		goto p
	}
a:
	m.StepsLeft = b
	return
e:
	P = N
	Q = O
	R = 4
	goto o
h:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	goto i
j:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	goto k
b:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	g = Fn4115(m, am, 0, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8496753, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if al&1 != 0 {
		goto r
	}
	C = 128
s:
	j = C
	goto b
l:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ak)
	j = 128
	goto b
m:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ah)
	j = 0
	goto b
r:
	C = 0
	goto s
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = 16
	s = r + D
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = m.G0
	i = ao - D
	m.G0 = i
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ap == 92 {
		goto t
	}
	m.StepsLeft = b - 1
	e = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	I = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	J = e + 16
	n = I
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = s + n
	if uint32(K) < uint32(s+h) {
		goto v
	}
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(J+h))) = uint8(ax)
	t = e
w:
	m.StepsLeft = b - 1
	Fn4144(m, t, 8426350)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[228]))
	m.StepsLeft = b - 1
	f = m.T0[az].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 14
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	aB = *(*int32)(unsafe.Add(a, _consts[229]))
	m.StepsLeft = b - 1
	aC = Fn4452(m, aB, f, i)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aE&64 != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	L = aF - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	if aC == 0 {
		goto x
	}
	u = 0
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aH != 2 {
		o = u
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[230])))
	if aI&1 == 0 {
		o = u
		goto d
	}
	m.StepsLeft = b - 1
	Fn291(m, g, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	o = u
d:
	m.G0 = i + 16
	if o == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn2814(m, 2, aK, g)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
t:
	k = h - 1
	m.StepsLeft = b - 1
	d = Fn4609(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	E = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	F = d + 16
	G = r + 17
	l = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G + l
	if !(uint32(H) < uint32(G+k)) {
		at = 0
		*(*uint8)(unsafe.Add(a, uint32(F+k))) = uint8(at)
		t = d
		goto w
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[231]))))
	*(*uint8)(unsafe.Add(a, uint32(F+l))) = uint8(as)
	l = l + 1
	goto z
v:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[231]))))
	*(*uint8)(unsafe.Add(a, uint32(J+n))) = uint8(aw)
	n = n + 1
	goto u
x:
	o = -1
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn2847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, i, W, y, p, X, Y, Z, z, A, aa, B, C, D, ab int32
	var E, ac, ad, F, q, ae, f, g, G, af, r, H, I, ag, J, ah int32
	var K, L, j, k, N, s, O, ai, aj, d, ak, al, P, am, an, ao int32
	var t, ap, aq, Q, u, h, v, ar, R, l, w, as, at, n, x, au int32
	var av, o, aw, S, T, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, U int32
	var e int32
	var aH, aI int64
	V = m.G0
	c = V - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&268435539 != 0 {
		goto j
	}
	if i&4096 == 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	if z == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	ai = m.T0[z].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+64))
	m.StepsLeft = b - 1
	P = m.T0[al].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if P == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4111(m, P, d, l1, c+32, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aD == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+32)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
f:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	e = -1
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W + 16
	if i&1 != 0 {
		p = 8433487
		goto g
	}
	if i&2 != 0 {
		p = 8429149
		goto g
	}
	if i&268435456 != 0 {
		goto p
	}
	y = 8429411
q:
	p = y
g:
	m.StepsLeft = b - 1
	Fn4551(m, 0, p, c+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
p:
	y = 8431507
	goto q
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Y = Fn2842(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto f
	}
	goto l
m:
	m.StepsLeft = b - 1
	A = Fn2630(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if B == 0 {
		goto c
	}
	C = A + 32
	D = B << 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if ab&2 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[232]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+E)))
	F = ad
r:
	q = *(*int32)(unsafe.Add(a, uint32(F)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ae != 1 {
		goto s
	}
	j = C
	k = q
	N = D
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aI
	s = 16
	O = N - s
	if O != 0 {
		j = j + s
		k = k + s
		N = O
		goto t
	}
	goto c
h:
	F = l1 + 28
	goto r
s:
	f = C
	g = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	af = *(*int32)(unsafe.Add(a, uint32(g+G)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	H = 8
	I = *(*int32)(unsafe.Add(a, uint32(g+H)))
	*(*int32)(unsafe.Add(a, uint32(f+H))) = I
	*(*int32)(unsafe.Add(a, uint32(f+G))) = af
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if I&65280 != 0 {
		goto v
	}
w:
	J = 12
	ah = *(*int32)(unsafe.Add(a, uint32(g+J)))
	*(*int32)(unsafe.Add(a, uint32(f+J))) = ah
	K = 16
	L = g + K
	if L != q+D {
		f = f + K
		g = L
		goto u
	}
	goto c
v:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
	goto w
n:
	an = *(*int32)(unsafe.Add(a, _consts[17]))
	if an != 0 {
		goto x
	}
	t = 0
	if l4 == t {
		e = t
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if ap == 0 {
		e = t
		goto b
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	Q = 32
	u = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l4+Q)))
	if uint32(h) < uint32(u) {
		goto y
	}
	v = h
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	R = ar & 4
	if R != 0 {
		goto A
	}
	n = h
	x = h*24 + 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == v {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+x))))
	if av != 0 {
		o = n
		goto i
	}
	n = n + 1
	x = x + 24
	goto B
x:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = -1
	goto b
e:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8428849, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aA | 256
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = -1
	goto b
y:
	v = u
	goto z
d:
	goto e
i:
	if uint32(u) <= uint32(o) {
		goto d
	}
	if R != 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	S = aw + o*24
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if T != 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, 0)) = ax
E:
	goto e
A:
	l = h
	w = h<<4 | 8
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == v {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+w))))
	if at != 0 {
		o = l
		goto i
	}
	l = l + 1
	w = w + 16
	goto F
C:
	*(*int32)(unsafe.Add(a, 0)) = o
	goto E
D:
	*(*int32)(unsafe.Add(a, uint32(c+Q))) = T
	goto e
o:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE | 256
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = -1
	goto b
}
func Fn2870(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, R, h, f, aM, aN, u, aO, v, aP, S, w, aQ, F, j int32
	var T, U, V, W, G, X, Y, Z, H, aa, ab, aR, p, q, d, aS int32
	var ac, ad, ae, x, af, aT, aU, aV, aW, ag, aX, aY, I, J, aZ, ah int32
	var K, ai, y, z, a0, aj, a1, a2, ak, L, al, N, am, a3, an, A int32
	var a4, a5, ao, a6, a7, a8, a9, ba, g, bb, B, bc, C, bd, ap, D int32
	var be, O, k, aq, ar, as, at, P, au, av, aw, Q, ax, ay, bf, r int32
	var s, l, bg, n, az, aA, E, aB, bh, bi, bj, bk, bl, c, bm, aC int32
	var bn, bo, bp, aD, bq, aE, br, o, bs, aF, aG, bt, bu, bv, bw, aH int32
	var bx, aI, by, aJ, bz, bA, aK, bB, aL, bC, i int32
	_, _, _ = aW, aX, bv
	t = m.G0
	e = t + -64
	m.G0 = e
	if l0 == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto j
	}
	h = R
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto j
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	if aM == 2 {
		goto p
	}
q:
	h = h + 16
	goto o
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return i
i:
	i = 0
	goto b
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g&3 == 0 {
		k = g
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bb == 0 {
		goto r
	}
	B = g + 1
	if B&3 == 0 {
		k = B
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bc == 0 {
		r = B
		goto d
	}
	C = g + 2
	if C&3 == 0 {
		k = C
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bd == 0 {
		r = C
		goto d
	}
	ap = 3
	D = g + ap
	if D&ap == 0 {
		k = D
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if be == 0 {
		r = D
		goto d
	}
	O = g + 4
	if O&3 != 0 {
		r = O
		goto d
	}
	k = O
c:
	aq = k - 5
	ar = k - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 4
	at = aq + as
	P = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	av = -2139062144
	if (16843008-au|au)&av == av {
		aq = at
		ar = P
		goto s
	}
	aw = at
	Q = P
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	ay = aw + ax
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bf != 0 {
		aw = ay
		Q = Q + ax
		goto t
	}
	r = ay
d:
	s = r - g
u:
	m.StepsLeft = b - 1
	l = Fn4614(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 150
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	az = l + 16
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = n
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = aA + E
	if uint32(aB) < uint32(aA+s) {
		goto w
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(az+s))) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, _consts[233]))
	bl = *(*int32)(unsafe.Add(a, _consts[228]))
	m.StepsLeft = b - 1
	c = m.T0[bl].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	m.StepsLeft = b - 1
	aC = Fn4452(m, 11250896, c, t+-16)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if aC == 0 {
		goto x
	}
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, _consts[234])) = o
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+76)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = bk
	aF = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aF == 0 {
		goto k
	}
	aG = 0
	m.StepsLeft = b - 1
	bt = Fn2871(m, aG, aF, aG, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != -1 {
		goto k
	}
	m.StepsLeft = b - 1
	bv = Fn4472(m, 11250896, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH&64 != 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = bx - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto g
	}
	if aH&128 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
g:
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[234])) = aJ
	bz = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bz
	m.StepsLeft = b - 1
	Fn4545(m, 32, 8509291, t+-48)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	i = aJ
	goto b
p:
	if f&3 == 0 {
		j = f
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aN == 0 {
		goto z
	}
	u = f + 1
	if u&3 == 0 {
		j = u
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aO == 0 {
		p = u
		goto f
	}
	v = f + 2
	if v&3 == 0 {
		j = v
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aP == 0 {
		p = v
		goto f
	}
	S = 3
	w = f + S
	if w&S == 0 {
		j = w
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aQ == 0 {
		p = w
		goto f
	}
	F = f + 4
	if F&3 != 0 {
		p = F
		goto f
	}
	j = F
e:
	T = j - 5
	U = j - 4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	G = U + V
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = G
		goto A
	}
	Z = W
	H = G
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aR != 0 {
		Z = ab
		H = H + aa
		goto B
	}
	p = ab
f:
	q = p - f
C:
	m.StepsLeft = b - 1
	d = Fn4609(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ad = d + 16
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	x = ac
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = ae + x
	if uint32(af) < uint32(ae+q) {
		goto E
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+q))) = uint8(aV)
	aW = 11250896
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag == 0 {
		goto F
	}
	I = ag
G:
	J = *(*int32)(unsafe.Add(a, _consts[235]))
	aZ = *(*int32)(unsafe.Add(a, _consts[236]))
	ah = *(*int32)(unsafe.Add(a, uint32(J+(aZ|I)<<2)))
	if ah == -1 {
		goto l
	}
	K = ah + J
	ai = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ai == d {
		N = K
		goto m
	}
	y = K
	z = ai
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if base.B2i32(z == 0)|base.B2i32(a0 != I) != 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj != a1 {
		goto n
	}
	m.StepsLeft = b - 1
	a2 = Fn6131(m, z+16, d+16, aj)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		N = y
		goto m
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ak == -1 {
		goto l
	}
	L = ak + J
	al = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if al != d {
		y = L
		z = al
		goto H
	}
	N = L
m:
	am = N
I:
	if am == 0 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a7
	m.StepsLeft = b - 1
	Fn4545(m, 32, 8508948, t+-32)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto i
z:
	q = 0
	goto C
a:
	m.StepsLeft = b
	return 0
E:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[231]))))
	*(*uint8)(unsafe.Add(a, uint32(ad+x))) = uint8(aU)
	x = x + 1
	goto D
L:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto q
F:
	m.StepsLeft = b - 1
	aX = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = aY
	goto G
l:
	am = 0
	goto I
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	an = 11249468
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(an)))
	if A == 0 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	m.StepsLeft = b - 1
	a5 = Fn6137(m, a4, a3)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		an = A
		goto M
	}
	ao = A + 8
O:
	if ao == 0 {
		goto L
	}
	goto K
N:
	ao = 0
	goto O
r:
	s = 0
	goto u
w:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[231]))))
	*(*uint8)(unsafe.Add(a, uint32(az+E))) = uint8(bi)
	E = E + 1
	goto v
x:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	m.StepsLeft = b - 1
	Fn4545(m, 32, 8509022, e)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD&64 != 0 {
		i = n
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = bq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		i = n
		goto b
	}
	if aD&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	i = n
	goto b
P:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	i = n
	goto b
k:
	*(*int32)(unsafe.Add(a, _consts[234])) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK&64 != 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = bB - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto h
	}
	if aK&128 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
h:
	i = o
	goto b
y:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto g
Q:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn2883(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, ab, b, F, k, l, n, o, p, q, r, s, t, ac, ad, G int32
	var ae, H, I, u, h, g, J, v, K, af, ag, w, L, N, ah, ai int32
	var aj, ak, al, O, P, Q, x, f, i, e, R, y, z, A, am, j int32
	var an, S, ao, ap, B, T, U, aq, ar, as, at, au, V, W, av, X int32
	var Y, C, Z, D, aa, aw, E, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG int64
	_, _, _, _ = af, ak, ao, at
	d = 0
	ab = m.G0
	b = ab - 400
	m.G0 = b
	F = -1
	k = d
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
	s = d
	t = d
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch F - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[237])) = 0
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[238])))
	if ac == 1 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, _consts[239]))
	H = ae
	I = 0
j:
	u = I
	h = H
	g = o
	J = q
	v = r
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if u == 0 {
		goto k
	}
	if J == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[240])) = v
	u = 0
	h = h + 4
	goto a
n:
	m.G0 = b + 400
	m.StepsLeft = c
	return
b:
	av = int32(m.ExcTag)
	aG = int64(m.ExcVals[0])
	m.ExcPending = 0
	if av == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	m.StepsLeft = c
	return
c:
	goto n
d:
	x = O
	f = P
	i = Q
	e = p
	R = q
	y = s
	z = t
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if x == 0 {
		goto q
	}
	if R == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[240])) = y
	V = f
	W = e
t:
	x = 0
	f = V
	i = i - 1
	e = W
	goto e
g:
	H = n
	I = 1
	goto j
h:
	O = 1
	P = k
	Q = l
	goto d
i:
	ad = *(*int32)(unsafe.Add(a, _consts[235]))
	G = *(*int32)(unsafe.Add(a, _consts[241]))
	O = 0
	P = ad + G*24
	Q = G
	goto d
k:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == 0 {
		goto c
	}
	af = 11252696
	ag = *(*int32)(unsafe.Add(a, _consts[240]))
	w = b + 16
	*(*int32)(unsafe.Add(a, _consts[240])) = w
	L = b + 12
	N = 0
	if 0|base.B2i32(L == N) == N {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	u = 1
	g = K
	J = 0
	v = ag
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	goto v
l:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = g
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+76)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = c - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, ah, ai)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto m
q:
	if i == 0 {
		goto c
	}
	A = f - 24
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f-16))))
	if am != 0 {
		goto w
	}
	S = e
x:
	V = A
	W = S
	goto t
y:
	ao = 11252696
	ap = *(*int32)(unsafe.Add(a, _consts[240]))
	B = b + 192
	*(*int32)(unsafe.Add(a, _consts[240])) = B
	T = b + 12
	U = 0
	if 0|base.B2i32(T == U) == U {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if an != 0 {
		goto y
	}
	S = j
	goto x
A:
	x = 1
	f = A
	e = j
	R = 0
	y = ap
	z = j + 40
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	goto A
r:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = e
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+84))
	m.StepsLeft = c - 1
	at = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, ar, as)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto s
o:
	X = int32(aG)
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(X+4)))
	C = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = b + 12
	D = 0
	aa = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if base.B2i32(aa == D)|base.B2i32(Z == D) == D {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if E != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	Fn5958(m, C, Y)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw == Z {
		goto E
	}
	E = 0
F:
	goto C
E:
	E = aa
	goto F
D:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+392))
	az = *(*int32)(unsafe.Add(a, uint32(b)+388))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+380))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+376))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+368))
	F = E
	k = ay
	l = ax
	n = aC
	o = aD
	p = az
	q = Y
	r = aE
	s = aB
	t = aA
	goto f
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, d, e, N, v, O, w, P, Q, j, R, h, S, n, T int32
	var x, U, y, V, W, X, Y, z, Z, aa, o, ab, A, ac, B, ad int32
	var ae, af, ag, k, ah, p, ai, aj, ak, q, al, am, l, an, C, ao int32
	var ap, aq, D, ar, as, r, s, t, f, E, at, au, F, av, aw, g int32
	var G, H, ax, ay, az, I, aA, aB, u, aC, J, aD, K, aE, aF, aG int32
	var c int32
	i = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+26)))
	switch N {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l4+af)))
	k = ag
m:
	if e != 1 {
		r = k
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	p = ah + l1
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if ai != k {
		q = k
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(p+8)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	c = aj
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
n:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	c = H
	goto a
g:
	c = 0
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if t&6|base.B2i32(t == 8) == 0 {
		goto o
	}
	f = s + l4
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E == 6 {
		goto i
	}
	if base.B2i32(e != 8)|E == 0 {
		goto p
	}
j:
	m.StepsLeft = b - 1
	F = Fn4361(m, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	g = F
	G = F
q:
	m.StepsLeft = b - 1
	H = Fn2580(m, r, G, l2, d+12)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if g == 0 {
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ay&64 != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	I = az - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
d:
	if e&6 == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = l4 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aC == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aD - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
e:
	if H != 0 {
		goto n
	}
	goto g
f:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	l = Fn2580(m, q, am, l2, d+12)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	ao = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if ap&2 != 0 {
		c = l
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	D = aq + l1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	ar = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ar+l1+8))) = as
	c = l
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = b - 1
	z = Fn4122(m, 0, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if z != 0 {
		k = z
		goto m
	}
	if e&6 == 0 {
		c = i
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	o = l4 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ab == 0 {
		c = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ac - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		c = i
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	c = i
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e != 1 {
		goto r
	}
s:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	j = Fn4125(m, P, Q, 512)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if j == 0 {
		goto t
	}
	if e == 1 {
		q = j
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	*(*int32)(unsafe.Add(a, uint32(X+l1))) = j
	r = j
	goto c
r:
	O = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	w = *(*int32)(unsafe.Add(a, uint32(O+l1)))
	if w != 0 {
		r = w
		goto c
	}
	goto s
b:
	m.StepsLeft = b
	return 0
t:
	h = 0
	if e&6 == h {
		c = h
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	n = l4 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if T == 0 {
		c = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	y = U - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		c = h
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = h
	goto a
i:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	G = aw
	goto q
o:
	if t != 1 {
		f = 0
		goto h
	}
	f = s
	goto h
p:
	m.StepsLeft = b - 1
	Fn2963(m, s, l4)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if au == 6 {
		goto i
	}
	goto j
	goto j
}
func Fn2971(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, U, k, o, V, c, W, p, X, q, Y, r, Z, s, t int32
	var aa, u, v, ab, f, w, ac, ad, d, ae, x, af, y, ag, z, ah int32
	var A, B, ai, g, C, aj, D, ak, E, F, j, G, al, e, am, H int32
	var an, I, ao, J, ap, K, L, aq, h, N, ar, O, as, P, Q, R int32
	var at, S, T, au, n, av, aw int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if U&16 != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab != i {
		goto j
	}
	j = l
	G = i * 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if al == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	H = am - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == 26 {
		goto m
	}
	K = e
	L = I
n:
	if L&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, K)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if h == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	O = ar - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto d
	}
	if N&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	P = 24
	Q = G - P
	if Q != 0 {
		j = j + P
		G = Q
		goto k
	}
h:
	R = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = at << 2
	T = R - S
	if T == R {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, au+S, int32(255), T)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	n = *(*int32)(unsafe.Add(a, _consts[242]))
	av = *(*int32)(unsafe.Add(a, _consts[243]))
	if uint32(av) <= uint32(n) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[242])) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	m.StepsLeft = b
	return
i:
	k = l
	o = i * 24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if V == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	p = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p == 0 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 26 {
		goto s
	}
	s = c
	t = q
t:
	if t&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4321(m, s)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	u = 24
	v = o - u
	if v != 0 {
		k = k + u
		o = v
		goto q
	}
	goto h
r:
	m.StepsLeft = b - 1
	Fn4336(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
s:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if Y&2 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = r
	t = Z
	goto t
j:
	f = l
	w = i * 24
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ac == 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if ad == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	x = ae - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x == 0 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == 26 {
		goto w
	}
	A = d
	B = y
x:
	if B&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4321(m, A)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if C&64 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	D = aj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	if C&128 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	E = 24
	F = w - E
	if F != 0 {
		f = f + E
		w = F
		goto u
	}
	goto h
v:
	m.StepsLeft = b - 1
	Fn4336(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
w:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ag&2 == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = z
	B = ah
	goto x
y:
	m.StepsLeft = b - 1
	Fn6156(m, g)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	m.StepsLeft = b - 1
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
m:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if ao&2 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = J
	L = ap
	goto n
o:
	m.StepsLeft = b - 1
	Fn6156(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
p:
	m.StepsLeft = b - 1
	Fn4478(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn3033(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, i, J, k, K, L, d, c, h, N, o, O, P, p, Q, R int32
	var q, j, S, r, T, s, t, U, u, V, v, f, W, X, w, Y int32
	var x, y, Z, z, A, g, aa, B, l, ab, C, ac, D, ad, ae, E int32
	var af, ag, F, ah, ai, aj, ak, n, al, G, am, H, an, ao, ap, aq int32
	var ar, e int32
	_ = ai
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K != 6 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if L != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = t & U & 512
	if t&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V != 1 {
		goto d
	}
	if uint32(-25-j) < uint32(h) {
		goto i
	}
	v = h + j
	m.StepsLeft = b - 1
	f = Fn4611(m, c, v&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = X & -513
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = Y + 1
	if x != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w | u
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + Z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	e = l1
b:
	m.StepsLeft = b
	return e + 28
e:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = l1
	goto b
i:
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8454345, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if af == 0 {
		goto l
	}
	F = i
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ai = Fn4384(m, l0+ah, k, F)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if al == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	H = am - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ap
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + N
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&64 != 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	p = 262
o:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		e = l1
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	q = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		e = l1
		goto b
	}
	goto e
n:
	p = 6
	goto o
h:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + S
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if T&64 != 0 {
		goto p
	}
	s = 262
q:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	e = l1
	goto b
p:
	s = 6
	goto q
d:
	A = h + j
	m.StepsLeft = b - 1
	g = Fn4609(m, A&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	B = g + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto r
	}
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = ab + 1
	if C != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u | 22
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 262
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		e = l1
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		goto e
	}
	e = l1
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	y = 16
	base.MemoryCopy(m, f+h+y, d+y, x)
	goto k
r:
	base.MemoryCopy(m, B, c+16, l)
	goto s
t:
	base.MemoryCopy(m, B+l, d+16, C)
	goto u
l:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 11252440
	goto m
}
func Fn3175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, k, q, r, H, i, j, s, t, u, v, c, w, x, e, I int32
	var J, K, L, y, N, O, P, Q, z, R, S, T, U, V, f, W int32
	var X, Y, Z, aa, A, ab, ac, d, g, ad, B, ae, af, ag, ah, l int32
	var ai, h, aj, ak, al, C, am, an, n, ao, ap, o, D, aq, ar, as int32
	var at, p, au, E, av, F, aw, ax, ay int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + G
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q == 12 {
		goto h
	}
	i = k
	j = q
i:
	s = j & 255
	if s == 7 {
		goto j
	}
	if s == 10 {
		goto k
	}
	c = i
	w = j
l:
	x = w & 255
	switch x - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if uint32(x) <= 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3165(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 1
b:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if au == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ay + 56
h:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	i = r
	j = H
	goto i
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ad) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	B = Fn4449(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if af&64 != 0 {
		l = B
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ah
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	h = Fn4465(m, l, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto q
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if al != 0 {
		goto r
	}
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ap
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if D&65280 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	goto b
j:
	d = i
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		d = u
		goto c
	}
	c = u
	w = v
	goto l
m:
	m.StepsLeft = b - 1
	Fn3176(m)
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
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3163(m, e, 0, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	y = L - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2636(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
o:
	if j&255 != 10 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if R == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn2960(m, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	f = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if X != 2 {
		d = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
p:
	l = g
	goto g
q:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
r:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
	goto s
}
func Fn3212(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, g, p, q, V, e, r, s, W, t, u, v, w, x, X int32
	var Y, h, y, Z, z, A, aa, ab, B, ac, ad, i, ae, af, j, ag int32
	var C, ah, D, ai, aj, ak, al, E, c, k, am, an, F, ao, ap, G int32
	var aq, ar, as, H, at, au, I, d, J, K, L, av, l, N, aw, f int32
	var ax, O, ay, az, n, aA, P, aB, Q, aC, aD, aE, o, aF, R, aG int32
	var S, aH, aI, aJ int32
	var aK int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + U
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p == 12 {
		goto j
	}
	e = g
	r = p
k:
	switch r&255 - 8 {
	case 0:
		t = e
		goto d
	default:
	case 2:
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aa != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2963(m, z, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = 11252440
o:
	m.StepsLeft = b - 1
	Fn3201(m, e, B, l1, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad == 0 {
		goto e
	}
	d = 11252440
p:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J&65280 == 0 {
		f = d
		goto f
	}
	if J&255 == 10 {
		goto q
	}
	l = d
r:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
	f = l
f:
	aK = *(*int64)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(O))) = aK
e:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aA == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aB - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aF == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aG - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aJ + 56
h:
	k = l0 + T
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if am == 10 {
		goto s
	}
	F = k
t:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	m.StepsLeft = b - 1
	G = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, E, F, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ar&64 != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	H = as - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	I = 0
	if base.B2i32(au == I)|base.B2i32(G == I) != 0 {
		goto e
	}
	d = G
	goto p
u:
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if i != 0 {
		E = i
		c = i
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ag == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ah - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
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
d:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn2963(m, v, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[244])))
	h = 11252440
	y = Y
w:
	if y&255 != 6 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	E = Z
	c = 0
	goto h
l:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if W != 8 {
		goto m
	}
	t = s + 8
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	e = q
	r = V
	goto k
v:
	h = w
	y = x
	goto w
a:
	m.StepsLeft = b
	return 0
n:
	B = A
	goto o
s:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	F = an + 8
	goto t
q:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = K + 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if av == 0 {
		f = L
		goto f
	}
	l = L
	goto r
}
func Fn3240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, e, s, N, O, P, t, Q, u, v, w, x, R, S, j, T int32
	var y, U, z, V, W, X, Y, Z, A, f, aa, h, B, ab, k, ac int32
	var ad, l, ae, C, af, D, ag, ah, ai, aj, n, ak, al, am, an, ao int32
	var E, ap, o, aq, c, ar, F, i, p, as, at, G, au, av, H, aw int32
	var d, ax, q, ay, az, r, I, aA, g, aB, J, aC, aD, aE, aF, K int32
	var aG int64
	L = m.G0
	e = L - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if N != 1 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch O {
	case 0:
		goto j
	case 1:
		goto e
	default:
	}
d:
	w = e + 12
	m.StepsLeft = b - 1
	x = Fn2961(m, w, s, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != 0 {
		A = w
		f = x
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if T == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	z = U - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X&6 != 0 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = Z
m:
	m.G0 = e + 16
	m.StepsLeft = b
	return K
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + aa
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if ab&33554431 != 0 {
		goto n
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ai == 0 {
		c = f
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aj == 10 {
		goto o
	}
	o = f
p:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	c = o
h:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ar == 10 {
		goto q
	}
	i = 0
	p = h
r:
	aG = *(*int64)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(c))) = aG
	if i == 0 {
		d = c
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	G = at - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G == 0 {
		goto s
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if av == 0 {
		d = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
	d = c
b:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + az
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if I&65280 == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	J = aB - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aD&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = aF + 56
	goto m
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = Q + s
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if v == 0 {
		goto d
	}
	A = u + 8
	f = v
	goto f
j:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = 1
	if uint32(t) < uint32(P&15-t) {
		goto d
	}
	goto e
a:
	m.StepsLeft = b
	return 0
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
	goto l
n:
	m.StepsLeft = b - 1
	k = Fn3202(m, B, f, h, e+8, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ae == 0 {
		d = k
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		d = k
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = k
	goto b
o:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ak != 0 {
		goto u
	}
	E = n + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if ap == 0 {
		c = E
		goto h
	}
	o = E
	goto p
u:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.StepsLeft = b - 1
	an = Fn2966(m, f, h, 4, int32(uint32(am)>>31), e+8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
	goto b
q:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	i = F
	p = F + 8
	goto r
s:
	m.StepsLeft = b - 1
	Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = c
	goto b
t:
	m.StepsLeft = b - 1
	Fn4336(m, g)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3259(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, j, s, t, u, v, l, d, F, G, H, I, c, J, K, L int32
	var N, O, w, P, Q, g, e, R, x, S, T, U, V, h, f, W int32
	var X, k, n, y, Y, Z, i, aa, ab, ac, ad, ae, o, af, ag, p int32
	var z, ah, ai, aj, q, ak, A, al, B, am, an, ao, ap, r, aq, C int32
	var ar, D, as, at, au, av, aw int32
	_ = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + E
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch s - 7 {
	case 0:
		g = j
		goto f
	default:
		l = s
		d = j
	case 3:
		goto i
	}
j:
	if l == 8 {
		goto k
	}
	if uint32(l) <= 2 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3251(m, d, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ao&6 == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aq == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ar - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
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
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 1
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
c:
	m.StepsLeft = b - 1
	f = Fn4465(m, h, 11252440)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if n&6 != 0 {
		goto n
	}
	if n != 8 {
		goto o
	}
	y = l0 + k
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if Y != 0 {
		i = y
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, k, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = 11252440
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[245])))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, f, f, i)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ag
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if z&65280 == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ak == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	B = al - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(R) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	x = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		h = x
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U - 1
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	h = V
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		g = u
		goto f
	}
	l = v
	d = u
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3250(m, F, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	c = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if K != 2 {
		h = c
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	w = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4478(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
q:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto r
p:
	h = e
	goto c
m:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
n:
	i = l0 + k
	goto d
o:
	if n != 1 {
		i = 0
		goto d
	}
	i = k
	goto d
}
func Fn3271(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, I, d, J, v, w, K, L, g, i, j, l, x, N, O, c int32
	var y, z, P, A, n, Q, R, S, T, o, U, V, W, p, e, X int32
	var Y, k, Z, B, q, C, aa, ab, ac, ad, f, D, ae, af, ag, ah int32
	var ai, h, aj, r, ak, al, s, E, am, an, ao, ap, F, aq, ar, as int32
	var t, at, G, au, H, av, aw, ax int32
	_ = ah
	u = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + v
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if K == u {
		goto k
	}
	g = w
l:
	i = l0 + J
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if l&6 != 0 {
		goto m
	}
	if l != 8 {
		goto n
	}
	x = l0 + j
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if N != 0 {
		c = x
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, j, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = 11252440
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch y - 8 {
	case 0:
		A = i
		goto h
	case 1:
		goto e
	case 2:
		goto o
	default:
	}
	if y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn3201(m, i, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ar&6 == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if at == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	H = au - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return ax + 56
k:
	m.StepsLeft = b - 1
	Fn2963(m, v, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		g = 11252440
		goto l
	}
a:
	m.StepsLeft = b
	return 0
m:
	c = l0 + j
	goto d
n:
	if l != 1 {
		c = 0
		goto d
	}
	c = j
	goto d
i:
	X = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	m.StepsLeft = b - 1
	k = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, p, 2, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if k != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3263(m, n, p, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ao&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	F = ap - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	o = Fn4358(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if o != 0 {
		p = o
		e = o
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q != 6 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	p = R
	e = 0
	goto i
o:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if P != 8 {
		goto e
	}
	A = z + 8
	goto h
p:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if B != 15 {
		goto r
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 1
	goto c
g:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + al
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if E&65280 == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
	goto c
j:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D != 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[245])))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = f
	goto g
r:
	if B != 10 {
		f = k
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	C = q + 8
	aa = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aa == 0 {
		f = C
		goto j
	}
	m.StepsLeft = b - 1
	Fn3243(m, q, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = C
	goto g
s:
	m.StepsLeft = b - 1
	Fn3262(m, D, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = f
	goto g
}
func Fn3287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, H, c, I, s, J, t, i, K, L, u, N, g, o, v, O int32
	var P, p, Q, w, R, S, h, T, U, j, V, W, X, Y, Z, x int32
	var k, aa, ab, y, ac, ad, e, z, ae, l, af, ag, ah, ai, aj, ak int32
	var al, am, A, an, ao, f, ap, q, aq, ar, r, B, as, d, at, C int32
	var au, D, av, E, aw, F, G, ax int32
	var ay int64
	n = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch I - 8 {
	case 0:
		t = l0
		goto f
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3201(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	e = n
c:
	z = 11252440
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch ae - 12 {
	case 0:
		goto m
	default:
	case 3:
		f = z
		goto d
	}
	A = 0
	m.StepsLeft = b - 1
	Fn4551(m, A, 8409668, A)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = z
d:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ap == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	r = l4 + ar
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if B&65280 == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	C = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D == 26 {
		goto o
	}
	F = d
	G = D
p:
	if G&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4321(m, F)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 6 {
		goto q
	}
	m.StepsLeft = b - 1
	u = Fn4361(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = u
	o = u
r:
	v = c + 32
	O = *(*int32)(unsafe.Add(a, uint32(i)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	m.StepsLeft = b - 1
	p = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, o, 1, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if p == 0 {
		goto s
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if Z != 15 {
		x = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g == 0 {
		e = k
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aa&64 != 0 {
		e = k
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		e = k
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = k
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if J != 8 {
		goto l
	}
	t = s + 8
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 0
	o = L
	goto r
a:
	m.StepsLeft = b
	return
s:
	w = c + 16
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	h = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, o, 1, v, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if h == w {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	if Y == 0 {
		x = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if U != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V != 1 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(h))) = ay
	m.StepsLeft = b - 1
	Fn4605(m, j)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if af&1 == 0 {
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ag == 10 {
		goto i
	}
	m.StepsLeft = b - 1
	ah = Fn3274(m, l, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = ah
	goto d
i:
	if e == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aj&33554431 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ak = Fn3307(m, e, l, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = ak
	goto d
j:
	m.StepsLeft = b - 1
	Fn3275(m, l, l2, c+12)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = l
	goto d
n:
	m.StepsLeft = b - 1
	Fn4336(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if av&2 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = E
	G = aw
	goto p
}
func Fn3346(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, g, h, D, E, F, G, b, H, I, k, J, r, K, s, L int32
	var N, O, P, i, l, Q, t, R, n, S, T, U, V, W, j, u int32
	var X, v, Y, Z, aa, o, ab, ac, ad, p, w, ae, x, af, y, ag int32
	var e, ah, ai, z, aj, ak, al, q, d, am, an, ao, A, ap, aq, B int32
	var ar, f int32
	var as, at, au, av, aw int64
	C = m.G0
	g = C - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = l0 + 4
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = c - 1
	b = Fn2982(m, h, E, g+12, F+G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(l) <= 12 {
		goto h
	}
	j = l - 1
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(u) <= uint32(j) {
		goto i
	}
	v = j
j:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+v<<4)+11)))
	if Z&6 == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aa
	at = *(*int64)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ac != 10 {
		goto k
	}
l:
	f = l1 + 28
b:
	m.G0 = g + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if J == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	s = K - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	Fn4336(m, L)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = O
	goto b
d:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + al
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if am == 10 {
		goto m
	}
	aw = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = d
c:
	f = l1 + 28
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	e = Fn4588(m)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	Fn4545(m, 8, 8494179, z)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ak + 28
	goto b
h:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	t = l << 1
	if int32(uint32(Q)>>(uint(t)%32))&192 == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + R
	as = *(*int64)(unsafe.Add(a, uint32(n)))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if T != 10 {
		goto n
	}
o:
	f = l1 + 28
	goto b
n:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if int32(uint32(W)>>(uint(t)%32))&128 == 0 {
		goto e
	}
	goto o
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if X&64 == 0 {
		goto d
	}
	v = u
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(w) <= uint32(j) {
		goto p
	}
	x = j
q:
	af = *(*int32)(unsafe.Add(a, uint32(p)+28))
	y = 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+x<<(uint(y)%32))+11)))
	if ag&y == 0 {
		goto e
	}
	goto l
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if ae&64 == 0 {
		goto e
	}
	x = w
	goto q
m:
	av = *(*int64)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ao - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		goto r
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aq == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ar + 1
	goto c
r:
	m.StepsLeft = c - 1
	Fn4605(m, d)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3358(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, h, J, d, j, p, K, l, L, N, O, P, Q, q, f int32
	var R, r, n, S, s, T, t, u, v, w, e, x, U, V, W, i int32
	var X, Y, c, y, Z, aa, ab, z, ac, A, ad, ae, B, af, C, g int32
	var ag, D, o, ah, E, ai, aj, ak, F, al, am, G, an, ao, H int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 6 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if X&64 != 0 {
		c = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = af + y
	m.StepsLeft = b - 1
	g = Fn4609(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		goto g
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = ah + 1
	if E != 0 {
		goto i
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj&ai&512 | 22
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto b
	}
k:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ao
l:
	m.StepsLeft = b
	return H + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = Q + p
	m.StepsLeft = b - 1
	f = Fn4609(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	r = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto n
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = S + 1
	if s != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O&P&512 | 22
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + T
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	u = t
r:
	v = u
	w = 262
s:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	H = l1
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + K
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		v = l
		w = 6
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	u = l
	goto r
a:
	m.StepsLeft = b
	return 0
n:
	base.MemoryCopy(m, r, d+16, n)
	goto o
p:
	base.MemoryCopy(m, r+n, j+16, s)
	goto q
e:
	if x == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	V = Fn4361(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto c
t:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto u
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto k
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	goto w
x:
	A = 6
	goto y
g:
	base.MemoryCopy(m, D, e+16, o)
	goto h
i:
	base.MemoryCopy(m, D+o, c+16, E)
	goto j
}
func Fn3362(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, h, J, d, j, p, K, l, L, N, O, P, Q, q, f int32
	var R, r, n, S, s, T, t, u, v, w, x, U, V, W, i, X int32
	var Y, c, e, y, Z, aa, ab, z, ac, A, ad, ae, B, af, C, g int32
	var ag, D, o, ah, E, ai, aj, ak, F, al, am, G, an, ao, H int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 6 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if X&64 != 0 {
		c = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
c:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = af + y
	m.StepsLeft = b - 1
	g = Fn4609(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto g
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = ah + 1
	if E != 0 {
		goto i
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai&aj&512 | 22
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto b
	}
k:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ao
l:
	m.StepsLeft = b
	return H + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = Q + p
	m.StepsLeft = b - 1
	f = Fn4609(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	r = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if n != 0 {
		goto n
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = S + 1
	if s != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O&P&512 | 22
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + T
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	u = t
r:
	v = u
	w = 262
s:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	H = l1
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + K
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		v = l
		w = 6
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	u = l
	goto r
a:
	m.StepsLeft = b
	return 0
n:
	base.MemoryCopy(m, r, j+16, n)
	goto o
p:
	base.MemoryCopy(m, r+n, d+16, s)
	goto q
e:
	if x == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	V = Fn4361(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto c
t:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto u
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto k
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	goto w
x:
	A = 6
	goto y
g:
	base.MemoryCopy(m, D, c+16, o)
	goto h
i:
	base.MemoryCopy(m, D+o, e+16, E)
	goto j
}
func Fn3413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, j, d, N, w, O, P, e, Q, f, q, r, R, o, x, k int32
	var S, s, t, y, z, h, p, T, U, A, i, V, W, X, Y, Z int32
	var aa, B, ab, C, ac, ad, ae, af, l, ag, ah, ai, aj, ak, al, n int32
	var am, an, ao, ap, aq, ar, D, as, E, at, au, g, F, av, aw, ax int32
	var ay, az, u, aA, G, aB, H, aC, aD, aE, I int32
	var c, J, v, K float64
	_, _ = ai, ax
	L = m.G0
	j = L - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N != 0 {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + P
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch Q - 1 {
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
	default:
	case 8:
		goto s
	case 9:
		goto t
	}
	m.StepsLeft = b - 1
	Fn3443(m, e)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ar == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aA == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aB - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
f:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = aE + 28
u:
	m.G0 = j + 16
	m.StepsLeft = b
	return I
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	goto k
g:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	m.StepsLeft = b - 1
	ax = Fn4467(m, aw, F, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	F = g
	goto g
s:
	m.StepsLeft = b - 1
	Fn2954(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	g = ap
	goto b
o:
	g = 1
	goto b
n:
	g = 0
	goto b
q:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto v
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto w
	}
	n = base.I32_trunc_sat_f64_s(c)
h:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		g = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = n
	goto b
d:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	m.StepsLeft = b - 1
	ai = Fn4453(m, ah, l, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
m:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	if Z != 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, _consts[78]))
	l = af
	goto d
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	e = X + 8
	goto l
p:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	g = W
	goto b
r:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < q {
		l = f
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q <= 47 {
		goto y
	}
z:
	o = f + 16
	x = j + 12
	k = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	s = base.B2i32(S == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(o+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = k
		goto c
	}
	y = r - s
	z = 10
	if base.B2i32(z < y)|base.B2i32(y == z)&base.B2i32(51 <= t) != 0 {
		i = k
		goto c
	}
	h = t - 48
	p = s + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	if r == p {
		goto B
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	A = (U - 48) & 255
	if 9 < uint32(A) {
		i = k
		goto c
	}
	h = h*10 + A
	p = p + 1
	goto A
y:
	if q != 45 {
		l = f
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((R-58)&255) < 246 {
		l = f
		goto d
	}
	goto z
C:
	if i == 0 {
		l = f
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = V
	goto g
c:
	goto C
B:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if T == 45 {
		goto D
	}
	if h < 0 {
		i = k
		goto c
	}
E:
	i = 1
	goto c
D:
	if h-1 < 0 {
		i = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0 - h
	goto E
a:
	m.StepsLeft = b
	return 0
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aa == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ab - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = ae
	goto u
v:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = 0
	goto h
w:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	J = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), J)), c)
	if base.F64_lt(v, float64(0)) != 0 {
		goto F
	}
	K = v
G:
	n = base.I32_trunc_sat_f64_u(K)
	goto h
F:
	K = base.F64_add(base.F64_ceil(v), J)
	goto G
}
func Fn3436(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, l, A, h, B, C, D, E, n, r, F, i, G, s, H int32
	var t, I, c, f, J, K, L, j, o, N, O, P, Q, R, u, S int32
	var T, U, V, W, k, X, Y, Z, aa, ab, ac, v, ad, w, ae, af int32
	var x, ag, ah, ai, aj, ak, g, al, am, an, ao, ap int32
	var aq int64
	var d, y, p, z float64
	_, _ = aj, an
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if A&1 != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
	n = e
	r = l
j:
	if r&255 == 10 {
		goto k
	}
	i = n
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if G == 0 {
		c = i
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	c = i
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch J - 1 {
	case 0:
		goto m
	case 1:
		g = 0
		goto b
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		x = f
		goto e
	default:
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	Fn3443(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ac == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap + 28
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	c = e
	goto d
h:
	if l == 10 {
		goto r
	}
	if l == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	h = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	aq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aq
	c = e
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto t
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn2963(m, q, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[244])))
	n = 11252440
	r = E
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	i = F + 8
	goto l
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	m.StepsLeft = b - 1
	an = Fn4467(m, am, g, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	aj = Fn4453(m, ah, ai, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	Fn2954(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	g = aa
	goto b
p:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto u
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto v
	}
	k = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(k)) != 0 {
		g = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn4346(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = k
	goto b
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&65280 != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Q = *(*int32)(unsafe.Add(a, _consts[17]))
	if Q == 0 {
		x = 11253836
		goto e
	}
	if o&65280 == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U
n:
	g = 1
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
	goto b
w:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	goto x
u:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = 0
	goto f
v:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), y)), d)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	z = p
z:
	k = base.I32_trunc_sat_f64_u(z)
	goto f
y:
	z = base.F64_add(base.F64_ceil(p), y)
	goto z
}
func Fn3453(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, H, l, q, r, I, n, i, s, t, u, j, v, w, J, x int32
	var K, L, N, y, O, z, P, Q, g, f, R, A, S, T, U, V int32
	var d, W, B, X, Y, Z, aa, ab, ac, ad, ae, k, af, ag, ah, C int32
	var ai, aj, ak, al, am, an, h, ao, ap, aq, o, ar, D, as, E, at int32
	var au, av int32
	var c, F, p, G float64
	_, _ = Y, ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + H
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if q == 12 {
		goto j
	}
	n = q
	i = l
k:
	switch n - 7 {
	case 0:
		g = i
		goto d
	default:
		j = n
		v = i
	case 3:
		goto l
	}
m:
	switch j - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if 3 <= uint32(j) {
		goto p
	}
	if j != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ar == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return av + 28
j:
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	n = I
	i = r
	goto k
d:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(R) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	A = Fn4449(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 != 0 {
		d = A
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U - 1
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	d = V
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch W - 1 {
	case 0:
		goto r
	case 1:
		h = 0
		goto c
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		B = e
		goto g
	default:
	case 8:
		goto v
	}
	m.StepsLeft = b - 1
	Fn3454(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 7 {
		g = t
		goto d
	}
	j = u
	v = t
	goto m
n:
	y = 0
	m.StepsLeft = b - 1
	Fn4551(m, y, 8414674, y)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == 1 {
		goto w
	}
	x = 0
x:
	K = *(*int32)(unsafe.Add(a, uint32(w)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+52))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, w, e+x)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
w:
	x = 16
	goto x
a:
	m.StepsLeft = b
	return 0
p:
	z = 0
	m.StepsLeft = b - 1
	Fn4551(m, z, 8489875, z)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
q:
	d = f
	goto f
c:
	m.StepsLeft = b - 1
	ao = Fn4475(m, d, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn2954(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	h = am
	goto c
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ab&64 == 0 {
		goto y
	}
z:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto A
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto B
	}
	k = base.I32_trunc_sat_f64_s(c)
h:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(k)) == 0 {
		goto C
	}
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	h = 1
	goto c
t:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	h = aa
	goto c
g:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Y = Fn4472(m, d, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
r:
	B = 11253836
	goto g
y:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
	goto z
A:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = 0
	goto h
B:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), F)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto E
	}
	G = p
F:
	k = base.I32_trunc_sat_f64_u(G)
	goto h
E:
	G = base.F64_add(base.F64_ceil(p), F)
	goto F
C:
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto D
i:
	aj = *(*int32)(unsafe.Add(a, _consts[17]))
	if aj == 0 {
		h = k
		goto c
	}
	goto b
	goto b
}
func Fn3476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, ah, c, ai, aj, ak, al, am, g, n, I, an, J, o, K int32
	var j, k, ao, L, ap, aq, N, p, O, q, h, ar, r, s, as, P int32
	var t, u, v, Q, R, S, w, T, x, y, at, U, au, av, aw, ax int32
	var ay, f, az, aA, z, A, aB, V, B, C, D, W, X, Y, E, Z int32
	var F, G, aC, aa, aD, aE, aF, aG, d, ab, ac, ad, aH, H, ae, aI int32
	var l, aJ, af, aK, i, aL, aM, aN, aO int32
	var aP int64
	_ = ak
	ag = m.G0
	e = ag - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ai&10 != 0 {
		goto l
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aj&16 == 0 {
		goto m
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = am
o:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(n+(I|an)<<2)))
	if J == -1 {
		goto e
	}
	o = J + n
	K = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if K == c {
		q = o
		goto f
	}
	j = o
	k = K
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(ao != I) != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != ap {
		goto g
	}
	m.StepsLeft = b - 1
	aq = Fn6131(m, k+16, c+16, L)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		q = j
		goto f
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto e
	}
	p = N + n
	O = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if O != c {
		j = p
		k = O
		goto p
	}
	q = p
f:
	h = q
q:
	if h == 0 {
		goto r
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ay != 12 {
		d = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if az != 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if c == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == aB {
		goto t
	}
u:
	G = 11252440
	switch l2 - 1 {
	case 0:
		goto v
	default:
	case 2, 4:
		d = G
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	if aC&2 != 0 {
		goto w
	}
	aa = 8581403
x:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8523541, e+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if l2 != 2 {
		d = G
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[17]))
	if aE != 0 {
		d = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	i = f
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL))) = i
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 12
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 32
	m.StepsLeft = b
	return aO + 28
c:
	m.StepsLeft = b - 1
	Fn4086(m, l2, l1, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto h
a:
	switch l2 {
	case 0, 3:
		goto y
	default:
		i = d
		goto d
	}
z:
	m.StepsLeft = b - 1
	aF = Fn4455(m, g, c, 11252440)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	i = aF
	goto d
l:
	g = 11252608
	goto o
m:
	m.StepsLeft = b - 1
	ak = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		goto n
	}
b:
	m.StepsLeft = b
	return 0
e:
	h = 0
	goto q
r:
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if c == r {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s == as {
		goto A
	}
B:
	y = 11252440
	switch l2 - 1 {
	case 0:
		goto z
	default:
	case 2, 4:
		d = y
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	if at&2 != 0 {
		goto C
	}
	U = 8581403
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8523541, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if l2 != 2 {
		d = y
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	if av != 0 {
		d = y
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn4453(m, g, c, 11252440)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	i = aw
	goto d
A:
	P = 16
	t = 0
	if s == t {
		x = t
		goto i
	}
	u = c + P
	v = r + P
	Q = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if R == S {
		goto F
	}
	x = R - S
i:
	if x == 0 {
		goto c
	}
	goto B
F:
	w = 1
	T = Q - w
	if T != 0 {
		u = u + w
		v = v + w
		Q = T
		goto E
	}
	x = t
	goto i
C:
	U = 8569557
	goto D
s:
	d = f
	goto a
t:
	V = 16
	B = 0
	if A == B {
		F = B
		goto j
	}
	C = c + V
	D = z + V
	W = A
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if X == Y {
		goto H
	}
	F = X - Y
j:
	if F == 0 {
		goto c
	}
	goto u
H:
	E = 1
	Z = W - E
	if Z != 0 {
		C = C + E
		D = D + E
		W = Z
		goto G
	}
	F = B
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	i = f
	goto d
w:
	aa = 8569557
	goto x
y:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab&65280 == 0 {
		l = d
		goto k
	}
	if ab&255 == 10 {
		goto I
	}
	H = d
J:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
	l = H
k:
	aP = *(*int64)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = l0 + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(af))) = aP
	goto h
I:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = ac + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if aH == 0 {
		l = ad
		goto k
	}
	H = ad
	goto J
}
func Fn3517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, l, v, w, K, h, x, L, N, O, c, i, y, P int32
	var z, j, Q, R, A, S, n, e, T, U, o, V, W, X, f, Y int32
	var Z, k, aa, ab, ac, ad, ae, p, B, q, af, ag, ah, ai, C, aj int32
	var ak, al, r, am, D, an, E, ao, ap, aq, F, ar, s, as, G, at int32
	var g, au, t, u, av, H, aw, ax, ay int32
	var az int64
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + J
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if v == 12 {
		goto i
	}
	h = l
	x = v
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + O
	i = l0 + N
	switch x&255 - 8 {
	case 0:
		z = h
		goto d
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3201(m, h, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if am == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if ar == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	G = as - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	if G != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if au != 12 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if H&65280 == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
g:
	m.StepsLeft = b - 1
	Fn4336(m, s)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return ay + 28
i:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	h = w
	x = K
	goto j
d:
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if Q == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	A = Fn4361(m, i)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = A
	e = A
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+36))
	m.StepsLeft = b - 1
	o = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 1, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o == 0 {
		goto o
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ae != 15 {
		p = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
b:
	if e == 0 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
k:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if P != 8 {
		goto l
	}
	z = y + 8
	goto d
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	n = R
	e = 0
	goto n
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	B = L & 3
	if B == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if af&33554431 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2962(m, c, p, q, B)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(j)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	m.StepsLeft = b - 1
	f = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 1, d, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == f {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
	if ad == 0 {
		p = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
p:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Z != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa != 1 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(k)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(f))) = az
	m.StepsLeft = b - 1
	Fn4605(m, k)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3543(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, c, p, W, k, B, C, X, D, d, Y, f, Z, q int32
	var g, aa, e, E, F, ab, r, ac, ad, ae, af, ag, s, ah, t, ai int32
	var G, aj, ak, al, am, an, ao, h, H, ap, aq, I, J, ar, u, j int32
	var v, K, as, L, w, N, l, n, at, O, au, av, P, x, Q, y int32
	var z, R, aw, ax, A, ay, az, aA, i, aB, aC, o, aD, aE, aF, aG int32
	var aH, S, aI int32
	var aJ int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + V
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + W
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch B - 8 {
	case 0:
		D = k
		goto e
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
	if B != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn3201(m, k, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aI + 28
c:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	m.StepsLeft = b - 1
	A = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, R, 2, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if A == 0 {
		goto l
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aH != 15 {
		S = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
n:
	if 0 < q {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(H) {
		goto o
	}
	u = h
p:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	L = *(*int32)(unsafe.Add(a, uint32(v+(K|as)<<2)))
	if L == -1 {
		goto g
	}
	w = L + v
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if N == j {
		y = w
		goto h
	}
	l = w
	n = N
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(at != K) != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != au {
		goto i
	}
	m.StepsLeft = b - 1
	av = Fn6131(m, n+16, j+16, O)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		y = l
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if P == -1 {
		goto g
	}
	x = P + v
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q != j {
		l = x
		n = Q
		goto q
	}
	y = x
h:
	z = y
r:
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto a
s:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn2931(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = T + U
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y != Z {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q < 16 {
		goto n
	}
	g = q + d
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aa == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&7296 == 0 {
		goto a
	}
	if E&128 == 0 {
		goto v
	}
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ah != 8 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if G&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if X != 8 {
		goto d
	}
	D = C + 8
	goto e
v:
	F = *(*int32)(unsafe.Add(a, _consts[246]))
	if F == 0 {
		goto x
	}
	r = F
y:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == ac {
		goto z
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ad&8 == 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	m.StepsLeft = b - 1
	ag = Fn2542(m, af, r)
	a = m.M
	b = m.StepsLeft
	s = ag
j:
	if s != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	ab = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	r = ab
	goto y
z:
	s = 1
	goto j
A:
	s = 0
	goto j
b:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn2929(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto u
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H - 1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = aq
C:
	m.StepsLeft = b - 1
	J = Fn4449(m, I)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	u = J
	goto p
B:
	I = h
	goto C
g:
	z = 0
	goto r
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	goto a
l:
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	m.StepsLeft = b - 1
	i = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, R, 2, f, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if c == i {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, _consts[17]))
	if aG == 0 {
		S = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
D:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aC != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD != 1 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(i))) = aJ
	m.StepsLeft = b - 1
	Fn4605(m, o)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3565(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aj, ak, al, g, am, h, an, ao, j, ap, d, H, aq, ar, k int32
	var l, as, at, s, au, I, t, u, v, J, K, L, w, N, x, av int32
	var y, z, O, aw, P, A, Q, n, o, ax, R, ay, az, S, B, T int32
	var C, p, aA, aB, U, V, aC, f, W, X, Y, aD, D, Z, aE, q int32
	var aF, aa, aG, aH, aI, aJ, aK, aL, c, aM, aN, ab, ac, ad, aO, E int32
	var ae, aP, r, aQ, af, aR, aS, i, ag, aT, aU, F, G, aV, ah, aW int32
	var aX, ai int32
	var aY, aZ, a0 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = ak + al
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj != am {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= h {
		U = h
		goto e
	}
	if 0 < h {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if h != -1 {
		goto n
	}
	y = j
o:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	P = *(*int32)(unsafe.Add(a, uint32(z+(O|aw)<<2)))
	if P == -1 {
		goto f
	}
	A = P + z
	Q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Q == d {
		C = A
		goto g
	}
	n = A
	o = Q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(ax != O) != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R != ay {
		goto h
	}
	m.StepsLeft = b - 1
	az = Fn6131(m, o+16, d+16, R)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		C = n
		goto g
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S == -1 {
		goto f
	}
	B = S + z
	T = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if T != d {
		n = B
		o = T
		goto p
	}
	C = B
g:
	p = C
q:
	if p == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aB - p - 2
	f = p
d:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W&65280 == 0 {
		q = f
		goto i
	}
	if W&255 == 10 {
		goto r
	}
	D = f
s:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
	q = D
i:
	aY = *(*int64)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = l0 + aF
	aG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(aa))) = aY
	ai = l1
t:
	m.StepsLeft = b
	return ai + 28
a:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	m.StepsLeft = b - 1
	c = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, aI, 3, g, l0+aJ)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != l0+aN {
		goto u
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aS != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag == 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag - 1
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if ah&65280 == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aW + 1
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = aX
	goto t
e:
	V = U + e
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aC == 0 {
		goto a
	}
	f = V
	goto d
m:
	if h&2 == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	U = ao
	goto e
n:
	H = -2 - h
	aq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(aq*24) <= uint32(H) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = ar + H
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == d {
		f = k
		goto d
	}
	if l == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as != at {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != au {
		goto c
	}
	I = 16
	t = 0
	if s == t {
		x = t
		goto k
	}
	u = l + I
	v = d + I
	J = s
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K == L {
		goto x
	}
	x = K - L
k:
	if x == 0 {
		f = k
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	y = av
	goto o
x:
	w = 1
	N = J - w
	if N != 0 {
		u = u + w
		v = v + w
		J = N
		goto w
	}
	x = t
	goto k
f:
	p = 0
	goto q
r:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = X + 8
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if aD == 0 {
		q = Y
		goto i
	}
	D = Y
	goto s
j:
	m.StepsLeft = b
	return 0
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab&65280 == 0 {
		r = c
		goto l
	}
	if ab&255 == 10 {
		goto y
	}
	E = c
z:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP + 1
	r = E
l:
	aZ = *(*int64)(unsafe.Add(a, uint32(r)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = l0 + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(af))) = aZ
	goto b
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = ac + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if aO == 0 {
		r = ad
		goto l
	}
	E = ad
	goto z
v:
	a0 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(c))) = a0
	m.StepsLeft = b - 1
	Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn3622(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, c, A, W, o, B, C, X, D, d, Y, f, Z, p int32
	var g, aa, e, E, F, ab, q, ac, ad, ae, af, ag, r, ah, s, ai int32
	var G, aj, ak, al, am, an, h, H, ao, ap, I, J, aq, t, j, u int32
	var K, ar, L, v, N, k, l, as, O, at, au, P, w, Q, x, y int32
	var R, av, aw, z, ax, ay, az, i, aA, aB, n, aC, aD, aE, aF, aG int32
	var S, aH int32
	var aI int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + V
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + W
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch B - 8 {
	case 0:
		D = o
		goto e
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
	if B != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aH + 28
c:
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+36))
	m.StepsLeft = b - 1
	z = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, R, 5, f)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if z == 0 {
		goto l
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aG != 15 {
		S = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
n:
	if 0 < p {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(H) {
		goto o
	}
	t = h
p:
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = *(*int32)(unsafe.Add(a, uint32(u+(K|ar)<<2)))
	if L == -1 {
		goto g
	}
	v = L + u
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N == j {
		x = v
		goto h
	}
	k = v
	l = N
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(as != K) != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != at {
		goto i
	}
	m.StepsLeft = b - 1
	au = Fn6131(m, l+16, j+16, O)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		x = k
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if P == -1 {
		goto g
	}
	w = P + u
	Q = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Q != j {
		k = w
		l = Q
		goto q
	}
	x = w
h:
	y = x
r:
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto a
s:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn2931(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = T + U
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y != Z {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p < 16 {
		goto n
	}
	g = p + d
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aa == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&7296 == 0 {
		goto a
	}
	if E&128 == 0 {
		goto v
	}
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ah != 8 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if G&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if X != 8 {
		goto d
	}
	D = C + 8
	goto e
v:
	F = *(*int32)(unsafe.Add(a, _consts[246]))
	if F == 0 {
		goto x
	}
	q = F
y:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if q == ac {
		goto z
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ad&8 == 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	m.StepsLeft = b - 1
	ag = Fn2542(m, af, q)
	a = m.M
	b = m.StepsLeft
	r = ag
j:
	if r != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	ab = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	q = ab
	goto y
z:
	r = 1
	goto j
A:
	r = 0
	goto j
b:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn2929(m, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto u
o:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ao&64 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H - 1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = ap
C:
	m.StepsLeft = b - 1
	J = Fn4449(m, I)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	t = J
	goto p
B:
	I = h
	goto C
g:
	y = 0
	goto r
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	goto a
l:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	m.StepsLeft = b - 1
	i = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, R, 5, f, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if c == i {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, _consts[17]))
	if aF == 0 {
		S = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
D:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aB != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if aC != 1 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(i))) = aI
	m.StepsLeft = b - 1
	Fn4605(m, n)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, l, T, U, w, V, f, d, W, X, Y, Z, aa, n, x, ab int32
	var ac, o, p, ad, y, q, z, i, j, ae, A, af, ag, B, r, C int32
	var s, g, ah, ai, D, aj, ak, t, al, E, am, F, an, ao, ap, aq int32
	var ar, k, as, G, at, au, H, c, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, I, J, u, aG, aH, aI, e, h, aJ, aK, K, aL, L int32
	var N, aM, O, aN, P, Q, aO, aP int32
	var v, aQ, R float64
	_, _ = Y, ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T == 6 {
		goto k
	}
	m.StepsLeft = b - 1
	w = Fn4361(m, l)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = w
	d = w
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if W&10 != 0 {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if X&16 == 0 {
		goto n
	}
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = aa
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		goto q
	}
	o = x
r:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y = *(*int32)(unsafe.Add(a, uint32(p+(ad|o)<<2)))
	if y == -1 {
		goto e
	}
	q = y + p
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if z == d {
		s = q
		goto f
	}
	i = q
	j = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ae != o) != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != af {
		goto g
	}
	m.StepsLeft = b - 1
	ag = Fn6131(m, j+16, d+16, A)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		s = i
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == -1 {
		goto e
	}
	r = B + p
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C != d {
		i = r
		j = C
		goto s
	}
	s = r
f:
	g = s
t:
	if f == 0 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ah&64 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if al == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	if g == 0 {
		goto u
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 12 {
		goto v
	}
	k = g
w:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if as&1 == 0 {
		goto x
	}
	c = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch av - 3 {
	case 0:
		goto c
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	default:
	}
G:
	e = 0
b:
	h = e ^ 1
i:
	aJ = *(*int32)(unsafe.Add(a, _consts[17]))
	if aJ != 0 {
		goto H
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K != 18 {
		goto I
	}
	if h&1 != 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[247])))
	if aM != 1 {
		P = N
		goto j
	}
	Q = N
K:
	m.StepsLeft = b - 1
	aO = Fn2986(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b
	return aO
k:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	f = 0
	d = U
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	n = 11252608
	goto p
n:
	m.StepsLeft = b - 1
	Y = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
q:
	m.StepsLeft = b - 1
	ab = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = ac
	goto r
e:
	g = 0
	goto t
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = ap
	goto i
v:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	k = ar
	goto w
x:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if G == 10 {
		goto L
	}
	H = G
M:
	h = base.B2i32(1 < uint32(H&255))
	goto i
L:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	H = au
	goto M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(aI != 0)
	goto b
c:
	e = 1
	goto b
A:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(v, v) != 0 {
		goto N
	}
	R = v
O:
	if base.F64_ne(R, float64(0)) != 0 {
		goto c
	}
	goto G
B:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 1 < uint32(J) {
		goto c
	}
	u = 0
	if J == u {
		e = u
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if aG == 48 {
		e = u
		goto b
	}
	goto c
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	e = base.B2i32(aF != 0)
	goto b
D:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if aB == 50 {
		goto c
	}
	m.StepsLeft = b - 1
	aC = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
	goto b
E:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	e = base.B2i32(ay != 0)
	goto b
F:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aw + 8
	goto y
N:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(c)))
	R = aQ
	goto O
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aK
j:
	m.StepsLeft = b
	return P
P:
	if h&1 == 0 {
		goto Q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[247])))
	if aN == 1 {
		Q = O
		goto K
	}
	P = O
	goto j
I:
	if K == 34 {
		goto P
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h&1 != 0 {
		goto R
	}
	L = 2
S:
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = L
	m.StepsLeft = b
	return l1 + 28
R:
	L = 3
	goto S
J:
	m.StepsLeft = b
	return l1 + 56
Q:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3690(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, ab, d, ac, j, s, A, ad, B, t, C, l, n, ae, D int32
	var af, ag, E, u, F, v, G, o, ah, ai, aj, H, ak, I, al, J int32
	var K, p, am, an, w, ao, ap, aq, f, L, ar, x, N, as, at, h int32
	var O, P, au, Q, av, c, aw, ax, ay, R, S, y, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, T, U, aL, aM, aN, aO, aP, e int32
	var i, aQ, aR, V, W, aS, X, aT, q, r, aU, aV, Y, aW, Z int32
	var z, aX, aa float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ab == 7 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aK == 1 {
		goto q
	}
	T = 0
r:
	U = g + T
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aL&1 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aO = Fn3693(m, k, U, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	i = aO
g:
	aQ = *(*int32)(unsafe.Add(a, _consts[17]))
	if aQ == 0 {
		goto t
	}
u:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aR
d:
	m.StepsLeft = b
	return l1 + 56
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Y != 0 {
		goto v
	}
	Z = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l0+aW)+8)) = Z
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	aU = Fn2986(m, l0, r)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	m.StepsLeft = b
	return aU
f:
	m.StepsLeft = b
	return q
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V != 18 {
		goto x
	}
	if i != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[247])))
	if aS == 1 {
		r = W
		goto e
	}
	q = W
	goto f
a:
	i = e ^ 1
	goto g
c:
	e = 1
	goto a
p:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch ac - 4 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	m.StepsLeft = b - 1
	ao = Fn3691(m, d, g, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[17]))
	if aq != 0 {
		goto u
	}
	f = ao
l:
	L = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ar&L == 0 {
		goto A
	}
	if f == 0 {
		i = L
		goto g
	}
	c = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aw - 3 {
	case 0:
		goto c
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
	e = 0
	goto a
y:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ah&4 != 0 {
		goto K
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = I + (al|o)<<2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto h
	}
	p = K + I
	am = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == am {
		goto M
	}
N:
	J = p + 12
	goto L
z:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(s+(A|ad)<<2)))
	if B == -1 {
		goto m
	}
	t = B + s
	C = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if C == j {
		v = t
		goto n
	}
	l = t
	n = C
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(ae != A) != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D != af {
		goto o
	}
	m.StepsLeft = b - 1
	ag = Fn6131(m, n+16, j+16, D)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		v = l
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if E == -1 {
		goto m
	}
	u = E + s
	F = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if F != j {
		l = u
		n = F
		goto O
	}
	v = u
n:
	G = v
P:
	f = G
	goto l
m:
	G = 0
	goto P
Q:
	f = w
	goto l
i:
	goto Q
h:
	w = 0
	goto i
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ai) <= uint32(o) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = aj + o<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if ak != 0 {
		w = H
		goto i
	}
	goto h
M:
	an = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if an == 0 {
		w = p
		goto i
	}
	goto N
b:
	m.StepsLeft = b
	return 0
A:
	x = 0
	if f == x {
		h = x
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(N) < 2 {
		h = x
		goto j
	}
	if N != 10 {
		h = 1
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	h = base.B2i32(at != 1)
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O != 18 {
		goto R
	}
	if h != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[247])))
	if au != 1 {
		q = P
		goto f
	}
	r = P
	goto e
S:
	if h == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[247])))
	if av == 1 {
		r = Q
		goto e
	}
	q = Q
	goto f
R:
	if O == 34 {
		goto S
	}
	Y = h
	goto k
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aJ + 8
	goto B
H:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	e = base.B2i32(aI != 0)
	goto a
G:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if aE == 50 {
		goto c
	}
	m.StepsLeft = b - 1
	aF = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	e = aF
	goto a
F:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	e = base.B2i32(aB != 0)
	goto a
E:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if 1 < uint32(S) {
		goto c
	}
	y = 0
	if S == y {
		e = y
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if az == 48 {
		e = y
		goto a
	}
	goto c
D:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(z, z) != 0 {
		goto T
	}
	aa = z
U:
	if base.F64_ne(aa, float64(0)) != 0 {
		goto c
	}
	goto J
C:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(ax != 0)
	goto a
T:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	aX = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = aX
	goto U
q:
	T = 16
	goto r
s:
	m.StepsLeft = b - 1
	aM = Fn3692(m, k, U, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	i = aM
	goto g
V:
	if i == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[247])))
	if aT == 1 {
		r = X
		goto e
	}
	q = X
	goto f
x:
	if V == 34 {
		goto V
	}
	Y = i
	goto k
v:
	Z = 3
	goto w
}
func Fn3728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, K, u, v, at, au, w, L, av, x, aw, ax, c, ay, y, az int32
	var N, z, O, aA, g, aB, aC, aD, aE, aF, aG, i, aH, aI, P, aJ int32
	var Q, R, aK, S, aL, d, aM, j, aN, T, U, A, B, V, W, aO int32
	var aP, X, k, Y, l, Z, n, aQ, aR, aa, aS, ab, ac, aT, ad, aU int32
	var e, aV, o, aW, ae, af, C, D, ag, ah, aX, aY, ai, p, aj, q int32
	var ak, E, aZ, a0, a1, a2, h, F, a3, a4, G, a5, a6, a7, H, f int32
	var a8, r, a9, al, am, I, J, an, ao, ba, bb, ap, s, aq, t, ar int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(as)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + au
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if L&65280 != 0 {
		goto o
	}
p:
	x = K - 8
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if int32(uint32(aw)>>(uint(ay)%32))&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y&29360128 == 0 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if az != 8 {
		goto c
	}
	N = K - 12
	if y&4194304 != 0 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aQ&32 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ad = Fn4122(m, n, 388)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if ad == 0 {
		goto c
	}
	e = ad
j:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if o == e {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aW&1 != 0 {
		goto t
	}
	ai = o
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(p == e)
	if p == e {
		q = aj
		goto e
	}
	if p != 0 {
		ai = p
		goto u
	}
	q = aj
e:
	ak = q
v:
	if ak != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if E&4096 != 0 {
		goto w
	}
x:
	if E&32768 == 0 {
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a1 != 8 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[237]))
	h = a2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if a3 == 8 {
		goto z
	}
	if F != 0 {
		H = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G != 0 {
		goto A
	}
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = a7
	goto y
o:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
	goto p
q:
	m.StepsLeft = b
	return l1 + 28
l:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn2935(m, bl, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bn
a:
	m.StepsLeft = b
	return l1 + 28
C:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	m.StepsLeft = b - 1
	bj = Fn2934(m, z, bi)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if bj == 0 {
		goto l
	}
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(N)))
	if y&524288 != 0 {
		goto C
	}
	O = z + 4
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	g = O
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(O+aA<<3) <= uint32(g) {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if aB&8 != 0 {
		goto E
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aH&32 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	S = Fn4122(m, i, 388)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if S == 0 {
		goto g
	}
	d = S
m:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if j == d {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aN&1 != 0 {
		goto G
	}
	X = j
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(k == d)
	if k == d {
		l = Y
		goto h
	}
	if k != 0 {
		X = k
		goto H
	}
	l = Y
h:
	Z = l
I:
	if Z != 0 {
		goto a
	}
g:
	g = g + 8
	goto D
E:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	m.StepsLeft = b - 1
	aF = Fn2934(m, aC, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF == 0 {
		goto g
	}
	goto a
b:
	m.StepsLeft = b
	return 0
F:
	aI = *(*int32)(unsafe.Add(a, _consts[248]))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(int32(uint32(P-1)>>2)) < uint32(aI) {
		goto J
	}
K:
	m.StepsLeft = b - 1
	R = Fn4115(m, i, 0, 128)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if R != 0 {
		d = R
		goto m
	}
	goto g
J:
	aJ = *(*int32)(unsafe.Add(a, _consts[232]))
	Q = *(*int32)(unsafe.Add(a, uint32(aJ+P)))
	if Q != 0 {
		d = Q
		goto m
	}
	goto K
G:
	T = *(*int32)(unsafe.Add(a, uint32(j)+268))
	if T == 0 {
		goto L
	}
	U = T + 1
	A = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = U - 1
	V = 0
	W = base.B2i32(B != V)
	if B == V {
		l = W
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)+284))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+A)))
	if aP != d {
		U = B
		A = A + 4
		goto M
	}
	l = W
	goto h
L:
	Z = 0
	goto I
s:
	aR = *(*int32)(unsafe.Add(a, _consts[248]))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(int32(uint32(aa-1)>>2)) < uint32(aR) {
		goto N
	}
O:
	m.StepsLeft = b - 1
	ac = Fn4115(m, n, 0, 128)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if ac != 0 {
		e = ac
		goto j
	}
	goto c
N:
	aS = *(*int32)(unsafe.Add(a, _consts[232]))
	ab = *(*int32)(unsafe.Add(a, uint32(aS+aa)))
	if ab != 0 {
		e = ab
		goto j
	}
	goto O
t:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+268))
	if ae == 0 {
		goto P
	}
	af = ae + 1
	C = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = af - 1
	ag = 0
	ah = base.B2i32(D != ag)
	if D == ag {
		q = ah
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)+284))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+C)))
	if aY != e {
		af = D
		C = C + 4
		goto Q
	}
	q = ah
	goto e
P:
	ak = 0
	goto v
w:
	m.StepsLeft = b - 1
	aZ = Fn2892(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		goto a
	}
	goto x
d:
	bc = *(*int32)(unsafe.Add(a, _consts[237]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.StepsLeft = b - 1
	bf = Fn2923(m, E, c, int32(uint32(be)>>31))
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf != 0 {
		goto a
	}
	goto l
n:
	if f == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if r == f {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a9&1 != 0 {
		goto R
	}
	ap = r
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(s == f)
	if s == f {
		t = aq
		goto i
	}
	if s != 0 {
		ap = s
		goto S
	}
	t = aq
i:
	ar = t
T:
	if ar != 0 {
		goto a
	}
	goto d
k:
	f = 0
	goto n
U:
	f = H
	goto n
f:
	goto U
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = a4
	goto f
A:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a5 != 1 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if a6 != 0 {
		H = 0
		goto f
	}
	goto B
R:
	al = *(*int32)(unsafe.Add(a, uint32(r)+268))
	if al == 0 {
		goto V
	}
	am = al + 1
	I = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = am - 1
	an = 0
	ao = base.B2i32(J != an)
	if J == an {
		t = ao
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)+284))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+I)))
	if bb != f {
		am = J
		I = I + 4
		goto W
	}
	t = ao
	goto i
V:
	ar = 0
	goto T
}
func Fn3752(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, T, U, V, W, X, Y, Z, aa, r, e, ab, j, i, f int32
	var ac, ad, s, ae, af, t, k, u, ag, v, g, w, x, y, z, A int32
	var B, C, D, E, ah, ai, F, l, G, H, n, aj, ak, I, al, am int32
	var J, an, ao, ap, aq, K, h, L, ar, N, as, O, at, au, P, o int32
	var av, aw, ax, Q, p, ay, az, aA, aB, q, aC, R, S int32
	var aD int64
	_ = ax
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if U&8 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2940(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	if W == 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X&6 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K != 0 {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o&134479872 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[249])) = c
d:
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	if aB != 0 {
		goto k
	}
	S = l1 + 28
l:
	m.StepsLeft = b
	return S
b:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z == 2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[237])) = c
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + am
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 1
	an = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32, int32))(m, c, J)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[247])))
	if ap == 1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[237])) = l0
	goto c
a:
	m.StepsLeft = b
	return 0
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ab) < uint32(e) {
		goto p
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ai&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + e*28
e:
	F = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(e) < uint32(F) {
		goto q
	}
r:
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto s
	}
	I = n
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int32)(unsafe.Add(a, _consts[237])) = c
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return al | 1
p:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if ac&1 == 0 {
		goto u
	}
v:
	s = j << 4
	ae = *(*int32)(unsafe.Add(a, uint32(i)+44))
	af = *(*int32)(unsafe.Add(a, uint32(i)+56))
	t = ae + af
	if f == t {
		goto w
	}
	g = c + s
	w = 0
	x = f - j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = g + (t-f)<<4
	z = 40
	A = g + z
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(y+z))) = B
	C = 32
	aD = *(*int64)(unsafe.Add(a, uint32(g+C)))
	*(*int64)(unsafe.Add(a, uint32(y+C))) = aD
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	D = w | B
	E = x + 1
	if E != 0 {
		g = g - 16
		w = D
		x = E
		goto x
	}
	if D&65280 == 0 {
		goto f
	}
y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah | 524288
f:
	goto e
u:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + f*28
	goto v
w:
	k = c + s + 41
	u = f - j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ag != 0 {
		goto y
	}
	v = u + 1
	if v != 0 {
		k = k - 16
		u = v
		goto z
	}
	goto f
q:
	l = e<<4 + c + 56
	G = e - F
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	H = G + 1
	if H != 0 {
		l = l + 16
		G = H
		goto A
	}
	goto r
s:
	aj = *(*int32)(unsafe.Add(a, _consts[232]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+n)))
	I = ak
	goto t
n:
	m.StepsLeft = b - 1
	Fn2972(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
h:
	h = c + 48
	L = K
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if ar == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	O = as - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	P = L - 1
	if P != 0 {
		h = h + 16
		L = P
		goto B
	}
	goto i
j:
	if o&134217728 != 0 {
		goto C
	}
D:
	if o&262144 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[249])) = c
	goto d
C:
	av = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn2980(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto D
E:
	ax = 11252752
	Q = *(*int32)(unsafe.Add(a, _consts[250]))
	p = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, _consts[249])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, _consts[251])) = az
	*(*int32)(unsafe.Add(a, _consts[250])) = p
	m.StepsLeft = b - 1
	Fn4610(m, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if aC == 149 {
		S = q
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[252])) = q
	R = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	m.StepsLeft = b
	return R
}
func Fn3836(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, C, D, E, F, G, H, f, p, I, J, K, d, q, L, N int32
	var h, O, r, P, s, Q, R, e, S, T, t, U, i, V, u, W int32
	var v, X, Y, g, j, Z, w, aa, ab, k, ac, x, ad, y, ae, af int32
	var l, n, ag, o, ah, ai, z, A, aj, ak, al, B int32
	var am, an int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if C&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+56)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+72)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + H
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if J&16 != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 10 {
		goto g
	}
	an = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	if o&65280 != 0 {
		goto h
	}
	z = o
i:
	if z&255 != 4 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A <= aj {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
c:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	D = Fn3828(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = c
		return D
	}
a:
	m.StepsLeft = c
	return 0
f:
	if p == 12 {
		goto l
	}
	d = f
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if L == 1 {
		goto n
	}
	if q != 10 {
		goto o
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	t = R
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
d:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if V == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	Fn4336(m, X)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
l:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	d = K
	goto m
o:
	m.StepsLeft = c - 1
	e = Fn4588(m)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	t = e
	goto q
n:
	if q == 10 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn4545(m, 8, 8494328, 0)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if r&65280 == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if w&65280 != 0 {
		goto r
	}
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ac == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ad - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	Fn4336(m, ae)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
r:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	goto s
h:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	z = ai
	goto i
j:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + al
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 1
	goto k
}
func Fn3876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ad, c, ae, i, z, n, d, af, ag, A, ah, B, C, ai, o int32
	var D, p, j, q, r, k, E, s, F, G, aj, t, f, H, ak, al int32
	var I, am, an, J, K, L, ao, N, ap, O, P, u, Q, R, S, T int32
	var U, V, g, v, l, w, x, W, X, aq, y, h, Y, ar, as, Z int32
	var at, au, aa, ab, av, ac int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(c) < uint32(e) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = l0 + av
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(ac))) = 10170688
c:
	m.StepsLeft = b
	return l1 + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	z = e - c
	if uint32(z) <= uint32(e) {
		goto d
	}
	n = 0
e:
	m.StepsLeft = b - 1
	d = Fn4431(m, n)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	m.StepsLeft = b - 1
	Fn4434(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = 4
	C = l0 + c<<(uint(B)%32)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = ai + o<<(uint(B)%32)
	if uint32(e) <= uint32(i) {
		goto f
	}
	if uint32(c) < uint32(i) {
		goto g
	}
	p = c
h:
	j = 0
	q = p - c
	r = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j + D
	if q != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)+56))
	N = 4
	ap = *(*int32)(unsafe.Add(a, uint32(L)+44))
	O = c - i
	if uint32(O) <= uint32(c) {
		goto k
	}
	P = 0
l:
	u = l0 + ao<<(uint(N)%32) + ap<<(uint(N)%32) + P<<4 + 48
	Q = p
	R = r
	S = k
m:
	T = 0
	U = e - Q
	if uint32(U) <= uint32(e) {
		goto n
	}
	V = T
o:
	g = T
	v = V
	l = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	goto c
d:
	n = z
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	u = C + 48
	Q = c
	R = o
	S = D
	goto m
g:
	p = i
	goto h
j:
	E = j + C
	s = *(*int32)(unsafe.Add(a, uint32(E+56)))
	if s == 0 {
		goto r
	}
	F = E + 48
	if s&255 == 10 {
		goto s
	}
	t = s
	f = F
t:
	if t&65280 != 0 {
		goto u
	}
	I = t
v:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	*(*int32)(unsafe.Add(a, uint32(k+4))) = am
	J = I
w:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = J
	K = 1
	j = j + 16
	q = q - K
	r = r + K
	goto i
r:
	J = 1
	goto w
s:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+16))
	t = aj
	f = G + 8
	goto t
u:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = al
	goto v
k:
	P = O
	goto l
n:
	V = U
	goto o
q:
	w = g + S
	x = *(*int32)(unsafe.Add(a, uint32(u+g+8)))
	if x == 0 {
		goto x
	}
	W = u + g
	if x&255 == 10 {
		goto y
	}
	y = x
	h = W
z:
	if y&65280 != 0 {
		goto A
	}
	Z = y
B:
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	*(*int32)(unsafe.Add(a, uint32(w+4))) = at
	aa = Z
C:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = aa
	ab = 1
	g = g + 16
	v = v - ab
	l = l + ab
	goto p
x:
	aa = 1
	goto C
y:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)+16))
	y = aq
	h = X + 8
	goto z
A:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = as
	goto B
}
func Fn3948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, g, d, J, c, e, v, j, K, L, N, k, O, l, n, P int32
	var w, o, p, q, x, y, z, r, A, s, B, Q, t, R, S, T int32
	var C, U, f, V, D, W, X, Y, Z, aa, ab, h, E, ac, F, ad int32
	var ae, i, af, G, ag, ah, ai, aj, ak, al, H, u, am, an, ao int32
	var ap int64
	_ = al
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + I
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G0
	c = J - 112
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if v&4194304 != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j&262144 == 0 {
		f = e
		goto d
	}
	if v&776 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	N = *(*int32)(unsafe.Add(a, _consts[253]))
	if L != N {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(O)+96))
	if k != l {
		goto i
	}
j:
	if e == 11253396 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = t
b:
	m.G0 = c + 112
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if ae&32 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	G = af - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ah&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4321(m, i)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if ak&4 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[249])) = d
f:
	m.StepsLeft = b
	return l1 + 28
h:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = e - 48
	goto b
d:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if V&776 != 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn2463(m, g, f, Z, aa, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
p:
	if f != c+8 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if E&64 != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	F = ac - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto b
	}
	if E&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
c:
	base.MemoryFill(m, c+8, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1454
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j & 22544
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(S)
	ap = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	if j&16384 != 0 {
		goto r
	}
s:
	T = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = T
	if e == 11253396 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = c + 8
	goto d
i:
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != P {
		goto c
	}
	w = 16
	o = 0
	if n == o {
		s = o
		goto g
	}
	p = k + w
	q = l + w
	x = n
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if y == z {
		goto v
	}
	s = y - z
g:
	if s != 0 {
		goto c
	}
	goto j
v:
	r = 1
	A = x - r
	if A != 0 {
		p = p + r
		q = q + r
		x = A
		goto u
	}
	s = o
	goto g
k:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[254])) = B
	*(*int32)(unsafe.Add(a, _consts[255])) = B
	goto l
a:
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 11157680
	goto s
t:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[254])) = C
	*(*int32)(unsafe.Add(a, _consts[255])) = C
	f = c + 8
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 776
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	Fn2463(m, g, f, W, X, c+96)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn6156(m, h)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	m.StepsLeft = b - 1
	Fn2636(m, i)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
n:
	al = 11252752
	H = *(*int32)(unsafe.Add(a, _consts[250]))
	u = *(*int32)(unsafe.Add(a, uint32(H)+8))
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, _consts[249])) = am
	an = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, _consts[251])) = an
	*(*int32)(unsafe.Add(a, _consts[250])) = u
	m.StepsLeft = b - 1
	Fn4610(m, H)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4077(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, l, e, u, A, v, B, L, n, g, N, C, O, P, Q, D int32
	var d, o, R, E, S, T, U, h, i, V, W, X, c, p, q, Y int32
	var f, Z, aa, w, ab, ac, ad, ae, F, af, j, k, ag, ah, r, x int32
	var ai, G, aj, ak, H, al, am, an, s, ao, ap, t, y, aq, I, ar int32
	var as, z, J, at, au int32
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = l0 + K
	e = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(A) < uint32(e) {
		goto g
	}
	v = A
h:
	B = *(*int32)(unsafe.Add(a, uint32(u)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if L&4 != 0 {
		goto i
	}
	d = B + e*24
	o = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == v {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if T == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = o + 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + U
	i = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if W&64 != 0 {
		c = d
		p = h
		q = 6
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
	c = d
	p = h
	q = 262
b:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if Z == 0 {
		s = f
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 10 {
		goto n
	}
	j = f
o:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag == 10 {
		goto p
	}
	r = c
q:
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if G&65280 != 0 {
		goto r
	}
s:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	H = ak - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H == 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if am&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, k)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
a:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = as + 28
e:
	m.StepsLeft = b
	return z
g:
	v = e
	goto h
f:
	m.StepsLeft = b - 1
	at = Fn2986(m, l0, J)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	m.StepsLeft = b
	return at
i:
	n = B + e<<4
	g = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == v {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if P == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	c = n
	p = D
	q = 4
	goto b
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = l1 + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[247])))
	if O != 1 {
		z = C
		goto e
	}
	J = C
	goto f
w:
	n = n + 16
	g = g + 1
	goto u
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = l1 + R
	S = int32(*(*uint8)(unsafe.Add(a, _consts[247])))
	if S == 1 {
		J = E
		goto f
	}
	z = E
	goto e
l:
	d = d + 24
	o = o + 1
	goto j
m:
	V = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	c = d
	p = h
	q = 4
	goto b
d:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ao == 10 {
		goto x
	}
	t = c
y:
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	if I&65280 == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if ab != 0 {
		goto z
	}
	F = w + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if af == 0 {
		s = F
		goto d
	}
	j = F
	goto o
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	Fn2967(m, f, c, 8, int32(uint32(ad)>>31))
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
p:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	r = ah + 8
	goto q
r:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aj + 1
	goto s
t:
	m.StepsLeft = b - 1
	Fn4336(m, k)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	goto a
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	t = ap + 8
	goto y
}
func Fn4083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, n, F, d, p, G, h, H, I, J, K, L, o, q, r int32
	var N, s, t, i, j, O, f, P, u, v, Q, R, w, x, S, T int32
	var U, V, W, k, y, X, z, Y, Z, aa, ab, l, A, ac, B, C int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, D, am, E, g int32
	var an int64
	_, _ = T, Y
	e = m.G0
	c = e + -64
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != 0 {
		goto f
	}
	d = e + -24
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if p&65280 != 0 {
		goto h
	}
i:
	h = l0 + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if H&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4411(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if K != 5 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L != 4 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto b
	}
	if o&1 != 0 {
		goto l
	}
	s = l0 + 24
	t = l0 + 28
m:
	i = s
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(i) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if O&32 != 0 {
		i = i + 4
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = an
	m.StepsLeft = b - 1
	f = Fn4171(m, e+-32)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 16
	v = f + u
	Q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	w = R + u
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if S&1 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Y = Fn4173(m, x, e+-4, e+-8, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	aa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa
	m.StepsLeft = b - 1
	Fn4553(m, 8478903, e+-48)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = -2147483648
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if A&64 != 0 {
		g = l
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	B = ac - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		g = l
		goto c
	}
	if A&128 != 0 {
		E = l
		goto e
	}
	C = l
p:
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
f:
	d = l1
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
	goto i
j:
	m.StepsLeft = b - 1
	Fn4409(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	g = E
	goto c
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	ag = Fn2965(m, l0, h, int32(uint32(af)>>31))
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto q
	}
	D = e + -24
	if d != D {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, D)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
l:
	q = o & -2
	r = q + 8
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	s = r
	t = r + N<<2
	goto m
o:
	m.StepsLeft = b - 1
	T = Fn4173(m, x, e+-4, e+-8, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	m.StepsLeft = b - 1
	Fn4553(m, 8478747, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = 2147483647
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y&64 != 0 {
		g = k
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	z = X - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		g = k
		goto c
	}
	if y&128 == 0 {
		C = k
		goto p
	}
	E = k
	goto e
q:
	m.StepsLeft = b - 1
	Fn4337(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto b
}
func Fn4250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, B, c, p, q, r, i, s, j, C, D, g, E, F, G, H int32
	var t, k, h, l, I, e, J, K, L, n, d, N, O, P, Q, R int32
	var S, u, T, U, v, V, f, W, X, Y, Z, w, aa, ab, x, y int32
	var ac, ad, ae, af, ag, z, ah, ai, aj, ak, al, am, an, ao, A, ap int32
	var aq, ar, as int32
	var at, au, av int64
	_, _ = G, ah
	o = 0
	B = m.G0
	c = B - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	q = l1 + 12
	r = -1
	i = q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = r + 1
	if p == s {
		g = o
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j == 0 {
		r = s
		i = i + 4
		goto f
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if C != 526 {
		g = o
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(j)+12))
	g = base.B2i32(D != 0)
c:
	if p == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if E != 1 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if F != 6 {
		goto b
	}
	m.StepsLeft = a - 1
	G = Fn4157(m, l2+8)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	t = 0
	k = t
	h = t
	l = q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(h) < uint32(I) {
		goto h
	}
	if k&1 == 0 {
		goto i
	}
	if l0 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4246(m, l2)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn4547(m, 64, 8400322, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = a - 1
	Fn4547(m, 64, 8421762, 0)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = a - 1
	Fn4547(m, 64, 8510600, 0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l)))
	if e == 0 {
		goto n
	}
o:
	K = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if K == 258 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(b, uint32(e)+12))
	d = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if g != 0 {
		goto r
	}
	if n != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	Q = 1
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(Q)
u:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if R != 1 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+17)))
	if S == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	T = *(*int32)(unsafe.Add(b, uint32(u)))
	*(*int32)(unsafe.Add(b, uint32(u))) = T + 1
d:
	U = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if U == 129 {
		goto v
	}
	f = d
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if W&65534 == 512 {
		goto x
	}
	m.StepsLeft = a - 1
	Y = Fn4288(m, f)
	b = m.M
	a = m.StepsLeft
	if Y != 0 {
		goto y
	}
	w = 0
z:
	if w == 0 {
		goto l
	}
A:
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
	if aa != 0 {
		goto B
	}
	y = 98
C:
	m.StepsLeft = a - 1
	ac = Fn4182(m, c+24, y&255, l2, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ae == 1 {
		goto D
	}
E:
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
	if ag != 0 {
		goto F
	}
G:
	aj = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if aj == 129 {
		goto H
	}
	am = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
	if am != 0 {
		goto I
	}
	m.StepsLeft = a - 1
	Fn4251(m, d, c+24)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	A = 1
J:
	k = A
	h = h + 1
	l = l + 4
	goto g
n:
	if g == 0 {
		A = k
		goto J
	}
	m.StepsLeft = a - 1
	Fn4545(m, 64, 8404166, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn4545(m, 64, 8413835, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto q
r:
	if n == 0 {
		goto K
	}
L:
	m.StepsLeft = a - 1
	Fn4219(m, c, n)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto u
K:
	m.StepsLeft = a - 1
	Fn4545(m, 64, 8413777, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto L
s:
	m.StepsLeft = a - 1
	Fn4545(m, 64, 8413777, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto t
v:
	v = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	if v == 2 {
		goto m
	}
	if l3 == v {
		goto A
	}
	m.StepsLeft = a - 1
	Fn4547(m, 64, 8562520, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	X = *(*int32)(unsafe.Add(b, uint32(f)+8))
	f = X
	goto w
y:
	m.StepsLeft = a - 1
	Z = Fn4238(m, f)
	b = m.M
	a = m.StepsLeft
	w = Z ^ 1
	goto z
B:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if ab == 8 {
		goto M
	}
	x = -101
N:
	y = x
	goto C
M:
	x = 84
	goto N
D:
	m.StepsLeft = a - 1
	Fn4303(m, ac, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto E
F:
	z = c + 24
	m.StepsLeft = a - 1
	ah = Fn4182(m, z, 140, z, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto G
H:
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	m.StepsLeft = a - 1
	Fn4250(m, 0, d, c+24, ak)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
I:
	m.StepsLeft = a - 1
	Fn4222(m, d, c+24)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
j:
	at = *(*int64)(unsafe.Add(b, uint32(l2)+16))
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = av
	goto k
}
func Fn4287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aa, d, ab, ac, e, ad, t, ae, af, u, ag, v, B, ah, C int32
	var ai, j, D, w, p, E, F, aj, ak, q, al, G, am, an, H, ao int32
	var ap, aq, ar, as, x, at, I, au, av, aw, J, r, f, g, K, ax int32
	var ay, az, aA, k, L, N, h, y, z, aB, l, aC, aD, O, aE, aF int32
	var aG, aH, aI, aJ, c, aK, aL, P, Q, R, S, aM, aN, T, aO, aP int32
	var U, V, W, s, aQ, aR, aS, aT, A, X, n, i, Y, aU, aV, Z int32
	var aW, aX, aY, aZ int32
	var a0, a1, a2 int64
	_ = am
	o = 0
	aa = m.G0
	d = aa - 48
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ad != 256 {
		j = o
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if ae != 64 {
		j = o
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if af != 6 {
		j = o
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if u == v {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if B != ah {
		j = o
		goto c
	}
	C = 16
	m.StepsLeft = b - 1
	ai = Fn6131(m, u+C, v+C, B)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(ai == 0)
c:
	D = j
l:
	if D != 0 {
		goto m
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	aq = Fn4304(m, ap)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	x = Fn4283(m, d+24, e, l2, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	switch I - 84 {
	case 0, 3:
		goto h
	case 1, 2:
		goto e
	default:
	}
	switch I - 93 {
	case 0, 3:
		goto h
	default:
	}
e:
	m.StepsLeft = b - 1
	Fn4249(m, d+24, e, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if ac != 514 {
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if av != 2 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	J = *(*int32)(unsafe.Add(a, _consts[256]))
	r = *(*int32)(unsafe.Add(a, _consts[257]))
	f = J + r*28 - 24
	g = r
	K = aw
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto q
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+23))))
	if ax != 2 {
		k = g
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ay != K {
		k = g
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f+21))))
	if az == 2 {
		goto r
	}
	k = g - 1
g:
	L = r - k
	if uint32(L) <= uint32(r) {
		goto s
	}
	N = 0
t:
	h = J + k*28
	y = N
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto i
	}
	z = h + 24
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aB != 0 {
		goto v
	}
w:
	h = h + 28
	y = y - 1
	goto u
f:
	m.StepsLeft = b - 1
	Fn4219(m, d, ab)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4301(m, l0, 82, d+24, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aL == 1 {
		goto x
	}
y:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if n == 173 {
		goto z
	}
	i = 3
A:
	switch l2 - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	default:
	}
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Y)
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
k:
	D = 1
	goto l
m:
	w = 0
	p = 11252160
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		q = w
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F&16 != 0 {
		q = w
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aj != 0 {
		goto H
	}
	if F&4194304 == 0 {
		q = w
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	p = ak
	goto G
j:
	H = *(*int32)(unsafe.Add(a, _consts[258]))
	ao = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ao | 131072
	goto f
I:
	if q != 0 {
		goto J
	}
	G = 0
	m.StepsLeft = b - 1
	am = Fn4182(m, d+24, 184, G, G)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto j
d:
	goto I
H:
	q = 1
	goto d
J:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(al)
	goto j
a:
	m.StepsLeft = b
	return 0
n:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	as = ar | 32768
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(as)
	goto o
h:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 3
	goto e
i:
	m.StepsLeft = b - 1
	Fn4307(m, d+24, l2)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
q:
	k = 0
	goto g
r:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	f = f - 28
	g = g - 1
	K = aA
	goto p
s:
	N = L
	goto t
v:
	m.StepsLeft = b - 1
	l = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l))) = a1
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aD
	O = h + 16
	a2 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a2
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, _consts[258]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	aH = base.I32_div_s(l-aG, int32(28))
	*(*int32)(unsafe.Add(a, uint32(O))) = aH
	goto w
x:
	P = *(*int32)(unsafe.Add(a, _consts[258]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+120))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = Q + R<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aM != 6 {
		goto K
	}
	U = P
	V = Q
	W = R
L:
	s = *(*int32)(unsafe.Add(a, uint32(W<<4+V)))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aQ == 0 {
		goto M
	}
	A = U
N:
	X = *(*int32)(unsafe.Add(a, uint32(A)+52))
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = X + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	goto y
K:
	m.StepsLeft = b - 1
	Fn4354(m, S)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[258]))
	aO = *(*int32)(unsafe.Add(a, uint32(T)+120))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = T
	V = aO
	W = aP
	goto L
M:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	aS = Fn4510(m, s+16, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[258]))
	A = aT
	goto N
z:
	i = 1
	goto A
F:
	aZ = i*5 + n
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aZ)
	goto b
E:
	aY = i<<2 + n
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aY)
	goto b
D:
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aX = aW + i*3
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aX)
	goto b
C:
	aV = i<<1 + n
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aV)
	goto b
B:
	aU = i + n
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aU)
	goto b
}
func Fn4318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, n, aO, aP, z, aQ, aR, g, j, r, V, W, aS, X int32
	var aT, aU, aV, o, A, Y, aW, Z, aX, aY, aZ, s, aa, ab, a0, ac int32
	var a1, t, a2, a3, a4, a5, ad, a6, ae, af, B, C, D, E, a7, a8 int32
	var ag, ah, F, ai, a9, aj, ak, G, H, I, J, ba, bb, al, am, K int32
	var bc, an, bd, ao, ap, be, p, bf, bg, bh, bi, h, k, bj, aq, ar int32
	var bk, bl, as, bm, u, at, bn, bo, bp, f, bq, v, br, w, bs, au int32
	var x, bt, L, l, av, aw, ax, ay, N, az, aA, aB, O, aC, aD, bu int32
	var q, y, aE, P, Q, R, aF, aG, aH, S, aI, T, aJ, U, bv, bw int32
	var bx, by, bz, aK, bA, bB, bC, d, bD, bE, aL, bF, aM, bG, aN, bH int32
	_, _ = bn, bB
	e = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if aO != 515 {
		d = e
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if aP&1 != 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aQ != 64 {
		d = e
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if aR != 6 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(z)+8))
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+256))
	aS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if r == aS {
		goto n
	}
	o = r
	A = V
o:
	Y = *(*int32)(unsafe.Add(a, uint32(A)+260))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aW == o {
		goto p
	}
	s = o
	aa = A
q:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if s != a0 {
		goto g
	}
	ac = 16
	m.StepsLeft = b - 1
	a1 = Fn4385(m, j+ac, s, ab+ac, s)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto g
	}
	t = 3
e:
	if t != 2 {
		d = e
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if a3 != 64 {
		d = e
		goto a
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if a4 != 64 {
		d = e
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if a5 != 6 {
		d = e
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if a6 != 3 {
		d = e
		goto a
	}
	ae = ad + 16
	af = 8408102
	if ae == af {
		goto r
	}
	B = ae
	C = af
	D = 3
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto t
	}
	E = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[231]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[231]))))
	if ag == ah {
		B = B + E
		C = C + E
		D = D - E
		goto s
	}
	F = ag - ah
h:
	if F != 0 {
		goto u
	}
v:
	bc = *(*int32)(unsafe.Add(a, _consts[259]))
	if bc == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if bd == 3 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ap = ao + 8
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if be == 6 {
		goto y
	}
	m.StepsLeft = b - 1
	bh = Fn4361(m, ap)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	h = bh
i:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bj != 3 {
		goto f
	}
	aq = k + 16
	ar = 3
	m.StepsLeft = b - 1
	bk = Fn4385(m, aq, ar, 8408102, ar)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bl != 3 {
		goto f
	}
	as = 3
	m.StepsLeft = b - 1
	bm = Fn4385(m, aq, as, 8407513, as)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto f
	}
	u = 1
j:
	at = *(*int32)(unsafe.Add(a, _consts[260]))
	if at == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bn = Fn4173(m, at, i+-4, i+-8, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if f&3 == 0 {
		l = f
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bq == 0 {
		goto B
	}
	v = f + 1
	if v&3 == 0 {
		l = v
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if br == 0 {
		q = v
		goto d
	}
	w = f + 2
	if w&3 == 0 {
		l = w
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bs == 0 {
		q = w
		goto d
	}
	au = 3
	x = f + au
	if x&au == 0 {
		l = x
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bt == 0 {
		q = x
		goto d
	}
	L = f + 4
	if L&3 != 0 {
		q = L
		goto d
	}
	l = L
c:
	av = l - 5
	aw = l - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 4
	ay = av + ax
	N = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = N
		goto C
	}
	aB = ay
	O = N
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	aD = aB + aC
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bu != 0 {
		aB = aD
		O = O + aC
		goto D
	}
	q = aD
d:
	y = q - f
E:
	if bp != y {
		goto k
	}
	aE = h + 16
	P = 0
	if y == P {
		T = P
		goto l
	}
	Q = aE
	R = f
	aF = y
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aG == aH {
		goto G
	}
	T = aG - aH
l:
	if T != 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[261]))
	if u != aJ {
		goto H
	}
	m.StepsLeft = b - 1
	U = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	bw = 465
	*(*uint16)(unsafe.Add(a, uint32(U)+24)) = uint16(bw)
	m.StepsLeft = b - 1
	bx = Fn4216(m, i+-12)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bx
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bz&65534 == 64 {
		goto I
	}
	aK = 4
J:
	bA = *(*int32)(unsafe.Add(a, uint32(g+aK)))
	m.StepsLeft = b - 1
	bB = Fn4291(m, l0, an, 0, bA)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	d = 1
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	if aJ != 0 {
		goto K
	}
	aN = 8408102
L:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8559947, i+-48)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	aM = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k + aM
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h + aM
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8560274, i+-32)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k + aL
	*(*int32)(unsafe.Add(a, uint32(c))) = h + aL
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8466835, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8464435, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8477082, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	X = 16
	m.StepsLeft = b - 1
	aT = Fn4385(m, j+X, r, W+X, r)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[1]))
		aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
		o = aV
		A = aU
		goto o
	}
	t = 1
	goto e
p:
	Z = 16
	m.StepsLeft = b - 1
	aX = Fn4385(m, j+Z, o, Y+Z, o)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[1]))
		aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
		s = aZ
		aa = aY
		goto q
	}
	t = 2
	goto e
g:
	t = 0
	goto e
r:
	F = 0
	goto h
t:
	F = 0
	goto h
u:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if a9 != 3 {
		d = e
		goto a
	}
	aj = ai + 16
	ak = 8407513
	if aj == ak {
		goto M
	}
	G = aj
	H = ak
	I = 3
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto O
	}
	J = 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[231]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[231]))))
	if al == am {
		G = G + J
		H = H + J
		I = I - J
		goto N
	}
	K = al - am
m:
	if K != 0 {
		d = e
		goto a
	}
	goto v
M:
	K = 0
	goto m
O:
	K = 0
	goto m
y:
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bf&64 != 0 {
		h = p
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bg + 1
	h = p
	goto i
b:
	m.StepsLeft = b
	return 0
f:
	u = -1
	goto j
z:
	u = 0
	goto j
B:
	y = 0
	goto E
G:
	S = 1
	aI = aF - S
	if aI != 0 {
		Q = Q + S
		R = R + S
		aF = aI
		goto F
	}
	T = P
	goto l
I:
	aK = 20
	goto J
K:
	aN = 8407513
	goto L
}
func Fn4321(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, h, o, p, D, i, E, F, d, q, G, r, s, H, I, J int32
	var K, L, N, O, P, e, Q, t, u, v, R, f, w, x, g, S int32
	var T, U, j, V, y, W, X, k, Y, z, Z, l, aa, ab, n, ac int32
	var c, ad, ae, A, B, af, ag int32
	_, _ = H, af
	C = int32(*(*uint8)(unsafe.Add(a, _consts[262])))
	if C == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
i:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[268])))
	if J != 1 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[270])))
	if K&1 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
	N = *(*int32)(unsafe.Add(a, _consts[271]))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 100 <= O {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[267]))
	f = R
k:
	if 999999999 < uint32(f) {
		goto b
	}
	w = 999990000
	if uint32(w) <= uint32(f) {
		goto l
	}
	x = f
m:
	g = x + 10000
	S = *(*int32)(unsafe.Add(a, _consts[269]))
	if uint32(g) <= uint32(S) {
		j = g
		goto e
	}
	m.StepsLeft = b - 1
	Fn4322(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[269]))
	if uint32(U) < uint32(g) {
		goto b
	}
	j = g
e:
	*(*int32)(unsafe.Add(a, _consts[267])) = j
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1023 < uint32(X) {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[263]))
	if k != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, _consts[266]))
	aa = *(*int32)(unsafe.Add(a, _consts[269]))
	if l != aa {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4322(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[266]))
	ac = *(*int32)(unsafe.Add(a, _consts[269]))
	if n == ac {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[266])) = n + 1
	c = n
f:
	ad = *(*int32)(unsafe.Add(a, _consts[264]))
	*(*int32)(unsafe.Add(a, uint32(ad+c<<2))) = l0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 524288
	if uint32(A) <= uint32(c) {
		goto q
	}
	B = c
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae&1023 | B<<10 - 1073741824
	af = 11253768
	ag = *(*int32)(unsafe.Add(a, _consts[265]))
	*(*int32)(unsafe.Add(a, _consts[265])) = ag + 1
c:
	m.StepsLeft = b
	return
g:
	h = *(*int32)(unsafe.Add(a, _consts[263]))
	if h != 0 {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, _consts[266]))
	E = *(*int32)(unsafe.Add(a, _consts[267]))
	if uint32(E) <= uint32(i) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[266])) = i + 1
	F = *(*int32)(unsafe.Add(a, _consts[264]))
	d = i
	q = F
t:
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = l0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 524288
	if uint32(r) <= uint32(d) {
		goto u
	}
	s = d
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G&1023 | s<<10 - 1073741824
	H = 11253768
	I = *(*int32)(unsafe.Add(a, _consts[265]))
	*(*int32)(unsafe.Add(a, _consts[265])) = I + 1
	goto h
s:
	o = *(*int32)(unsafe.Add(a, _consts[264]))
	p = 2
	D = *(*int32)(unsafe.Add(a, uint32(o+h<<(uint(p)%32))))
	*(*int32)(unsafe.Add(a, _consts[263])) = int32(uint32(D) >> (uint(p) % 32))
	d = h
	q = o
	goto t
u:
	s = d&524287 | r
	goto v
a:
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, _consts[267]))
	Q = *(*int32)(unsafe.Add(a, _consts[265]))
	if uint32(e) <= uint32(Q) {
		f = e
		goto k
	}
	if uint32(e) < 10002 {
		goto b
	}
	t = 10001
	u = e - 10000
	if uint32(u) <= uint32(t) {
		goto w
	}
	v = u
x:
	j = v
	goto e
w:
	v = t
	goto x
l:
	x = w
	goto m
n:
	m.StepsLeft = b - 1
	Fn4336(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
o:
	Y = *(*int32)(unsafe.Add(a, _consts[264]))
	z = 2
	Z = *(*int32)(unsafe.Add(a, uint32(Y+k<<(uint(z)%32))))
	*(*int32)(unsafe.Add(a, _consts[263])) = int32(uint32(Z) >> (uint(z) % 32))
	c = k
	goto f
p:
	*(*int32)(unsafe.Add(a, _consts[266])) = l + 1
	c = l
	goto f
q:
	B = c&524287 | A
	goto r
}
func Fn4349(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, g, A, f, B, C, D, E, k int32
	var F, G, H, I, l, J, K, L, N, O, P, Q, R, S, T, n int32
	var U, V, o, e, p, W, X, h, i, Y, q, Z int32
	var d, r, j, s float64
	var aa int64
	t = m.G0
	c = t - 32
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch u - 3 {
	case 0:
		goto e
	case 1:
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p - 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if q&65280 == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l, c+16, 4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if V != n {
		goto o
	}
	o = U
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.B2i32(H != 0)
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	B = Fn4350(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	k = E - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto q
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto r
	}
	g = base.I32_trunc_sat_f64_s(d)
d:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
a:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto d
r:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto s
	}
	s = j
t:
	g = base.I32_trunc_sat_f64_u(s)
	goto d
s:
	s = base.F64_add(base.F64_ceil(j), r)
	goto t
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = *(*int32)(unsafe.Add(a, _consts[272]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8430646, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
o:
	o = 1
	goto p
l:
	aa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4465(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, G, H, d, I, J, K, f, L, N, O, P, Q int32
	var R, S, h, T, U, p, V, q, W, r, s, i, X, Y, Z, aa int32
	var ab, t, u, v, g, ac, w, ad, ae, af, x, y, ag, z, A, B int32
	var C, j, k, D, E, F, ah, e, ai, aj, ak int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != -2147483648 {
		goto i
	}
	c = 0
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&4 != 0 {
		goto k
	}
	if n&8 != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = q + (W|c)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != -1 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Z) < uint32(aa) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4456(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = t * 24
	g = u + v
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = (ac | c) << 2
	ad = *(*int32)(unsafe.Add(a, uint32(u+w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ae+w))) = v
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if af <= c {
		goto o
	}
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	e = g
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	m.StepsLeft = b
	return e
i:
	c = l
	goto j
e:
	m.StepsLeft = b
	return 0
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = c << 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) <= uint32(B) {
		goto f
	}
	C = B << 4
	j = A - C
	k = z + C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	D = 16
	j = j - D
	k = k + D
	goto r
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) < uint32(o) {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(d) {
		goto c
	}
	if uint32(d) <= uint32(int32(uint32(c)>>1)) {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(I) <= uint32(int32(uint32(d)>>1)) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4433(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+c<<4)+8)))
	if H == 0 {
		goto d
	}
	goto e
g:
	if uint32(o) < uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(f) {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4435(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
t:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&128 != 0 {
		goto u
	}
	if f == 8 {
		goto v
	}
	m.StepsLeft = b - 1
	R = Fn4609(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = R
h:
	T = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = h - U<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(p-8))) = -1
	goto c
u:
	m.StepsLeft = b - 1
	N = Fn4614(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = N
	goto h
v:
	m.StepsLeft = b - 1
	P = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
	goto h
n:
	i = s + q
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c == X {
		goto w
	}
x:
	r = i + 12
	goto m
w:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if Y == 0 {
		goto e
	}
	goto x
o:
	x = c + 1
	if x < c {
		goto y
	}
	y = x
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	goto p
y:
	y = 2147483647
	goto z
f:
	E = 1
	F = c + E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah + E
	e = z + A
	goto q
}
func Fn4467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, H, o, I, d, J, K, L, e, N, O, P, Q, R, S int32
	var T, h, U, V, p, W, q, X, r, s, f, Y, Z, aa, ab, ac int32
	var t, u, v, g, ad, w, ae, af, ag, x, y, ah, z, A, B, C int32
	var i, j, D, E, F, ai, k, G, aj, c, ak, al, am int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&4 != 0 {
		goto k
	}
	if l&8 != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = q + (X|l1)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != -1 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aa) < uint32(ab) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4456(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = t * 24
	g = u + v
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = (ad | l1) << 2
	ae = *(*int32)(unsafe.Add(a, uint32(u+w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(af+w))) = v
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ag <= l1 {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l1
	c = g
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	m.StepsLeft = b
	return c
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G != 0 {
		goto q
	}
g:
	c = k
	goto e
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = l1 << 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(B) {
		goto h
	}
	C = B << 4
	i = A - C
	j = z + C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	D = 16
	i = i - D
	j = j + D
	goto r
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(n) {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(d) {
		goto c
	}
	if uint32(d) <= uint32(int32(uint32(l1)>>1)) {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(J) <= uint32(int32(uint32(d)>>1)) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4433(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = H + l1<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if I == 0 {
		goto d
	}
	k = o
	goto f
i:
	if uint32(n) < uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4435(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if N&128 != 0 {
		goto u
	}
	if e == 8 {
		goto v
	}
	m.StepsLeft = b - 1
	S = Fn4609(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
j:
	U = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = h - V<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(p-8))) = -1
	goto c
u:
	m.StepsLeft = b - 1
	O = Fn4614(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = O
	goto j
v:
	m.StepsLeft = b - 1
	Q = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Q
	goto j
n:
	f = s + q
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l1 == Y {
		goto w
	}
x:
	r = f + 12
	goto m
w:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if Z == 0 {
		k = f
		goto f
	}
	goto x
o:
	x = l1 + 1
	if x < l1 {
		goto y
	}
	y = x
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	goto p
y:
	y = 2147483647
	goto z
h:
	E = 1
	F = l1 + E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai + E
	c = z + A
	goto e
q:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4473(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Q, d, v, R, w, i, x, S, j, y, k, c, e, T, l int32
	var U, n, o, p, z, A, B, q, C, r, V, g, W, X, Y, Z int32
	var aa, ab, ac, ad, D, ae, E, af, F, ag, ah, ai, aj, G, H, I int32
	var ak, f, s, al, am, J, K, an, ao, ap, t, h, aq, L, N, O int32
	var P, ar, as, at, au int32
	var av int64
	u = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == u {
		goto g
	}
	i = v
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = u
	y = x + (S|i)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if k == -1 {
		goto a
	}
	c = x + k
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l1 != e {
		goto j
	}
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if V == 12 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&64 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ae - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto c
	}
	if D&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ag+(ah|ai)<<2))) = F
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj - G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = H - G
	ak = base.I32_div_u_s(k, int32(24))
	if I != ak {
		goto d
	}
	f = I
	s = H*24 - 40
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+s))))
	if am == 0 {
		f = f - 1
		s = s - 24
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(J) < uint32(f) {
		goto r
	}
	K = f
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if an == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[273]))
	ap = *(*int32)(unsafe.Add(a, _consts[274]))
	t = ao * 12
	h = ap
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aq {
		goto u
	}
v:
	P = 12
	t = t - P
	h = h + P
	goto t
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	w = Fn4510(m, l1+16, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	i = w
	goto h
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto a
b:
	j = c
	y = c + 12
	goto i
j:
	if e == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T != i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != U {
		goto b
	}
	n = 0
	if l == n {
		r = n
		goto f
	}
	o = e + 16
	p = l1 + 16
	z = l
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if A == B {
		goto y
	}
	r = A - B
f:
	if r != 0 {
		goto b
	}
	goto k
y:
	q = 1
	C = z - q
	if C != 0 {
		o = o + q
		p = p + q
		z = C
		goto x
	}
	r = n
	goto f
l:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if X != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad | 32
	goto a
z:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto A
	}
e:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	goto o
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ar == 0 {
		goto w
	}
	av = *(*int64)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	goto a
r:
	K = J
	goto s
u:
	L = h + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) < uint32(f) {
		goto B
	}
	O = f
C:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	goto v
B:
	O = N
	goto C
}
func Fn4476(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, X, s, Y, i, t, Z, aa, ab, u, v, o, w, ac, ad int32
	var x, y, ae, z, d, af, A, j, B, ag, ah, ai, C, D, p, E int32
	var aj, ak, F, G, h, H, al, am, an, e, I, ao, J, ap, K, L int32
	var q, N, f, O, aq, P, ar, Q, R, k, as, at, g, S, au, T int32
	var av, U, aw, ax, ay, l, r, az, V, aA, aB, W, aC, aD int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto i
	}
	if n&8 == 0 {
		goto d
	}
j:
	m.StepsLeft = a
	return
d:
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	W = aA + aB<<2
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if aC&128 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4610(m, W)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
g:
	ax = *(*int32)(unsafe.Add(b, _consts[273]))
	ay = *(*int32)(unsafe.Add(b, _consts[274]))
	l = ay
	r = ax * 12
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r != 0 {
		goto m
	}
	goto d
b:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+10)))
	if aw == 0 {
		goto d
	}
	goto g
n:
	k = d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[as].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(k+20)))
	if g == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if S&64 != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(b, uint32(g)))
	T = au - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = T
	if T != 0 {
		goto e
	}
	if S&128 != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn4610(m, g)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	U = k + 24
	if U != d+c*24 {
		k = U
		goto o
	}
	goto b
i:
	if n&4 != 0 {
		goto q
	}
	z = n & 16
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if af != 0 {
		goto r
	}
	if z != 0 {
		goto b
	}
	q = d + 20
	N = c * 24
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(q)))
	if f == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if O&64 != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(b, uint32(f)))
	P = aq - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = P
	if P != 0 {
		goto f
	}
	if O&128 != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	Q = 24
	R = N - Q
	if R != 0 {
		q = q + Q
		N = R
		goto s
	}
	goto b
q:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if X == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if Y != c {
		goto u
	}
	o = s
	w = c << 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = 16
	y = w - x
	if y != 0 {
		o = o + x
		w = y
		goto v
	}
h:
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+10)))
	if ae != 0 {
		goto g
	}
	goto d
u:
	i = s
	t = c << 4
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(i+8))))
	if Z != 0 {
		goto x
	}
y:
	u = 16
	v = t - u
	if v != 0 {
		i = i + u
		t = v
		goto w
	}
	goto h
x:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		goto y
	}
a:
	m.StepsLeft = a
	return
r:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if z != 0 {
		goto z
	}
	if c == A {
		goto n
	}
	h = d
	H = c * 24
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if al == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[am].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(h+20)))
	if e == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if I&64 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(b, uint32(e)))
	J = ao - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = J
	if J != 0 {
		goto c
	}
	if I&128 != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	K = 24
	L = H - K
	if L != 0 {
		h = h + K
		H = L
		goto A
	}
	goto b
z:
	if c != A {
		goto C
	}
	p = d
	E = c * 24
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[aj].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = 24
	G = E - F
	if G != 0 {
		p = p + F
		E = G
		goto D
	}
	goto b
C:
	j = d
	B = c * 24
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(j+8))))
	if ag != 0 {
		goto F
	}
G:
	C = 24
	D = B - C
	if D != 0 {
		j = j + C
		B = D
		goto E
	}
	goto b
F:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[ah].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto G
B:
	m.StepsLeft = a - 1
	Fn6156(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
t:
	m.StepsLeft = a - 1
	Fn6156(m, f)
	b = m.M
	a = m.StepsLeft
	goto f
p:
	m.StepsLeft = a - 1
	Fn6156(m, g)
	b = m.M
	a = m.StepsLeft
	goto e
m:
	az = *(*int32)(unsafe.Add(b, uint32(l)))
	if l0 == az {
		goto H
	}
I:
	V = 12
	l = l + V
	r = r - V
	goto l
H:
	*(*int32)(unsafe.Add(b, uint32(l))) = -1
	goto I
k:
	m.StepsLeft = a - 1
	Fn6156(m, W)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4479(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, d, q, W, r, i, X, Y, Z, s, t, u, l, aa, ab int32
	var v, w, x, y, z, j, ac, ad, ae, A, B, C, n, af, ag, D int32
	var E, h, F, ah, ai, aj, e, G, ak, H, al, I, J, o, K, f int32
	var L, am, N, an, O, P, k, ao, ap, g, Q, aq, R, ar, S, T int32
	var as, U, V, at int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if q&4 != 0 {
		goto g
	}
	x = q & 16
	if p != 0 {
		goto h
	}
	if x != 0 {
		goto c
	}
	o = d + 20
	K = c * 24
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	if f == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if L&64 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(f)))
	N = am - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = N
	if N != 0 {
		goto e
	}
	if L&128 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	O = 24
	P = K - O
	if P != 0 {
		o = o + O
		K = P
		goto i
	}
c:
	T = 0
	as = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	U = as << 2
	V = T - U
	if V == T {
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	base.MemoryFill(m, at+U, int32(255), V)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	m.StepsLeft = a
	return
g:
	if p == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if W != c {
		goto k
	}
	u = c << 4
	l = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = 16
	w = u - v
	if w != 0 {
		u = w
		l = l + v
		goto l
	}
	goto b
k:
	r = c << 4
	i = d
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(i+8))))
	if X != 0 {
		goto n
	}
o:
	s = 16
	t = r - s
	if t != 0 {
		r = t
		i = i + s
		goto m
	}
	goto b
n:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[Y].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		goto o
	}
a:
	m.StepsLeft = a
	return
p:
	k = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[ao].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(k+20)))
	if g == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if Q&64 != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(b, uint32(g)))
	R = aq - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = R
	if R != 0 {
		goto f
	}
	if Q&128 != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn4610(m, g)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	S = k + 24
	if S != d+c*24 {
		k = S
		goto q
	}
	goto c
h:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if x != 0 {
		goto s
	}
	if y == c {
		goto p
	}
	h = d
	F = c * 24
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if ah == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[ai].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(h+20)))
	if e == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if G&64 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(b, uint32(e)))
	H = ak - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = H
	if H != 0 {
		goto d
	}
	if G&128 != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	I = 24
	J = F - I
	if J != 0 {
		h = h + I
		F = J
		goto t
	}
	goto c
s:
	if y != c {
		goto v
	}
	C = c * 24
	n = d
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[af].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = 24
	E = C - D
	if E != 0 {
		C = E
		n = n + D
		goto w
	}
	goto c
v:
	z = c * 24
	j = d
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(j+8))))
	if ac != 0 {
		goto y
	}
z:
	A = 24
	B = z - A
	if B != 0 {
		z = B
		j = j + A
		goto x
	}
	goto c
y:
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[ad].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto z
u:
	m.StepsLeft = a - 1
	Fn6156(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
j:
	m.StepsLeft = a - 1
	Fn6156(m, f)
	b = m.M
	a = m.StepsLeft
	goto e
r:
	m.StepsLeft = a - 1
	Fn6156(m, g)
	b = m.M
	a = m.StepsLeft
	goto f
}
func Fn4512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aj, h, k, c, i, d, I, ak, al, am, an, ao, ap, aq, ar int32
	var f, J, g, as, l, K, at, L, n, au, o, N, av, O, p, aw int32
	var q, P, ax, Q, R, ay, r, j, S, az, T, U, s, aA, t, aB int32
	var u, v, w, V, W, X, x, Y, y, Z, aC, aa, ab, z, aD, A int32
	var aE, B, C, D, ac, ad, ae, E, af, F, ag, aF, aG, aH, aI, ah int32
	var e, ai, aJ, aK, aL, G int32
	_ = aK
	H = 0
	aj = m.G0
	h = aj - 16
	m.G0 = h
	k = H
	c = 5381
	i = H
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + k
	I = l1 + i
	if 8 <= uint32(I) {
		goto n
	}
	g = l0 - i
	switch I - 1 {
	case 0:
		goto o
	case 1:
		q = g
		P = c
		goto a
	case 2:
		goto p
	case 3:
		o = g
		N = c
		goto b
	case 4:
		goto q
	case 5:
		l = g
		K = c
		goto c
	case 6:
		goto r
	default:
		r = c
	}
s:
	j = r | -2147483648
	S = *(*int32)(unsafe.Add(a, _consts[275]))
	az = *(*int32)(unsafe.Add(a, _consts[276]))
	T = S + (r|az)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != -1 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, _consts[277]))
	aC = *(*int32)(unsafe.Add(a, _consts[278]))
	aa = Z + (aC|j)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != -1 {
		goto w
	}
	ag = l1&-8 + 24
	if l2 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aH = Fn4609(m, ag)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	ah = 86
	e = aH
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	ai = e + 16
	if l1 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+ai))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	m.StepsLeft = b - 1
	aK = Fn4455(m, 11252288, e, h)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	G = e
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return G
n:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	f = 33
	J = 8
	k = k + J
	c = ak + (al+(am+(an+(ao+(ap+(aq+(ar+c*f)*f)*f)*f)*f)*f)*f)*f
	i = i - J
	goto m
f:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	r = ay + Q*33
	goto s
a:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	Q = ax + P*33
	R = q + 1
	goto f
g:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	P = aw + O*33
	goto a
b:
	av = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	O = av + N*33
	p = o + 1
	goto g
h:
	au = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	N = au + L*33
	goto b
c:
	at = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	L = at + K*33
	n = l + 1
	goto h
r:
	as = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	l = l0 - i + 1
	K = as + c*33
	goto c
o:
	Q = c
	R = g
	goto f
p:
	O = c
	p = g
	goto g
q:
	L = c
	n = g
	goto h
u:
	s = U + S
	aA = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aA != j {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aB != l1 {
		goto i
	}
	u = 0
	if l1 == u {
		y = u
		goto j
	}
	v = t + 16
	w = l0
	V = l1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if W == X {
		goto C
	}
	y = W - X
j:
	if y == 0 {
		G = t
		goto e
	}
i:
	T = s + 12
	goto t
C:
	x = 1
	Y = V - x
	if Y != 0 {
		v = v + x
		w = w + x
		V = Y
		goto B
	}
	y = u
	goto j
w:
	z = ab + Z
	aD = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aD != j {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aE != l1 {
		goto k
	}
	B = 0
	if l1 == B {
		F = B
		goto l
	}
	C = A + 16
	D = l0
	ac = l1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ad == ae {
		goto E
	}
	F = ad - ae
l:
	if F == 0 {
		G = A
		goto e
	}
k:
	aa = z + 12
	goto v
E:
	E = 1
	af = ac - E
	if af != 0 {
		C = C + E
		D = D + E
		ac = af
		goto D
	}
	F = B
	goto l
x:
	m.StepsLeft = b - 1
	aF = Fn4614(m, ag)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		ah = 214
		e = aF
		goto y
	}
d:
	m.StepsLeft = b
	return 0
z:
	base.MemoryCopy(m, ai, l0, l1)
	goto A
}
func Fn4526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	m.StepsLeft = a - 1
	e = Fn4525(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn4722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, A, c, B, C, D, E, F, G, d, H, I, p, J, K, q int32
	var L, N, n, O, P, Q, o, e, r, k, R, S, T, s, l, t int32
	var u, v, U, V, w, W, g, i, X, Y, Z, aa, ab, f, ac, ad int32
	var x, ae, af, ag, ah, ai, aj, y, ak, al, am, z, an, j, ao, ap int32
	var aq, ar, as int32
	_, _ = ae, ag
	h = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if l1|base.B2i32(l3 == h) == h {
		goto g
	}
	if l6 != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	m.StepsLeft = b - 1
	n = Fn4431(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	P = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	o = P
	e = Q
	r = h
	k = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if R&4 != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = T
	l = S
	t = k
	u = e + 24
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	w = Fn4361(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = w
	i = w
m:
	if l2 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aa = Fn4724(m, l1, l4, l3, i, l7, c+28)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = aa
o:
	if f == 0 {
		goto b
	}
	if l9 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&64 != 0 {
		goto r
	}
	x = 262
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	if l != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ag = Fn4464(m, n, s, c+8)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	if g == 0 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if al&64 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	z = am - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	o = o - 1
	e = u
	r = l
	k = t
	goto i
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8459046, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	if l8 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l8)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ao != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4338(m, j+8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 4
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	goto c
h:
	if l2 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	F = Fn4724(m, l1, l4, l3, l6, l7, c+28)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
w:
	if d != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
v:
	C = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	m.StepsLeft = b - 1
	D = Fn4717(m, l2, l6, l6+16, C, l4, l7, c+28)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto w
x:
	if l9 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I&64 != 0 {
		goto A
	}
	p = 262
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	goto d
C:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if H == 0 {
		goto C
	}
	goto z
A:
	p = 6
	goto B
j:
	s = k
	l = r
	t = k + 1
	u = e + 16
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
	i = V
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Y = Fn4717(m, l2, i, i+16, X, l4, l7, c+28)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	goto o
D:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(ac) <= uint32(U) {
		goto D
	}
	goto q
r:
	x = 6
	goto s
t:
	m.StepsLeft = b - 1
	ae = Fn4455(m, n, l, c+8)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
u:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn2897(m, j, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, R, S, T, U, V, k, c, l, h, r, W, s, X, e, t int32
	var u, j, Y, Z, v, w, aa, n, x, ab, y, ac, z, A, f, B int32
	var C, ad, D, ae, af, ag, E, ah, ai, aj, F, ak, al, am, G, an int32
	var H, I, ao, ap, aq, o, d, i, J, ar, K, as, g, L, at, N int32
	var au, av, aw, O, ax, ay, az, P, aA, Q, p int32
	q = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if R&64 == q {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = aq
	d = l3
	i = ap
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		p = d
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if J != 6 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	g = 0
	L = ar
n:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	N = Fn4717(m, L, d, d+16, at, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if av&64 != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	O = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 != 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	P = az - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	if N == 0 {
		goto g
	}
	Q = N
o:
	o = o - 1
	d = Q
	i = ao<<1&8 ^ 24 + i
	goto l
i:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = S + 1
	goto j
b:
	m.StepsLeft = b
	return p
g:
	p = 0
	goto b
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = V
	c = l3
	l = q
	h = U
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		p = c
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if r != 6 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	t = W
r:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == j {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = 1
	w = j + v
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = (Z<<(uint(v)%32)&8^24)*j + aa
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if x == 0 {
		j = w
		goto s
	}
	if x == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	y = Fn4361(m, n)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = y
	A = y
v:
	f = z
	B = w
	C = A
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	D = Fn4717(m, t, c, c+16, ad, C, l4, l5)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if af&64 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ag - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	if e == 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	F = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	if D == 0 {
		goto g
	}
	H = D
	I = B
x:
	k = k - 1
	c = H
	l = I
	h = h + (T<<1&8 ^ 24)
	goto p
y:
	m.StepsLeft = b - 1
	s = Fn4361(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = s
	t = s
	goto r
q:
	if r != 0 {
		goto y
	}
	H = c
	I = l
	goto x
a:
	m.StepsLeft = b
	return 0
t:
	Y = *(*int32)(unsafe.Add(a, _consts[78]))
	f = 0
	B = u
	C = Y
	goto w
u:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	z = 0
	A = ab
	goto v
z:
	m.StepsLeft = b - 1
	K = Fn4361(m, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = K
	L = K
	goto n
m:
	if J != 0 {
		goto z
	}
	Q = d
	goto o
}
func Fn4732(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, S, c, u, v, T, o, U, V, w, W, X, p, x, y, Y int32
	var Z, z, A, B, aa, C, e, g, ab, D, ac, q, r, E, h, F int32
	var G, i, l, H, ad, ae, j, af, d, I, s, f, J, K, ag, ah int32
	var t, n, L, N, ai, O, P, Q, R, aj int32
	k = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-3) <= 4294967293 {
		goto h
	}
	o = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto i
	}
	w = 1
	m.StepsLeft = b - 1
	W = Fn2829(m, o, c+12, w)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto e
	}
	z = w
	A = o
	B = 4
j:
	O = 9
	P = B
	Q = z
	R = A
k:
	m.StepsLeft = b - 1
	Fn2807(m, O, Q, 0, P, R)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	v = 1
	m.StepsLeft = b - 1
	Fn2806(m, v, 2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		O = v
		P = 0
		Q = k
		R = k
		goto k
	}
a:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D != 0 {
		goto m
	}
	q = k
n:
	r = 0
	E = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(r+e+16))))
	F = h - 33
	if uint32(F) <= 30 {
		goto p
	}
q:
	if uint32(h-91) < 4 {
		i = 1
		goto c
	}
	if uint32(h-123) < 3 {
		i = 1
		goto c
	}
	if h == 0 {
		i = 3
		goto c
	}
	i = base.B2i32(q == base.I32_extend8_s(h))
c:
	l = i + E
	H = r + 1
	if g != H {
		r = H
		E = l
		goto o
	}
	if l == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	j = Fn4613(m, 1, g, l&-8+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l + g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	d = j + 16
	I = g
	s = e + 16
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	J = f - 33
	if int32(1)<<(uint(J)%32)&2046834573 != 0 {
		goto t
	}
	K = 0
u:
	if K|(base.B2i32(uint32(f-91) < 4)|base.B2i32(uint32(f-123) < 3)) == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(f)
	ag = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ag)
	n = d + 2
f:
	L = 1
	N = I - L
	if N != 0 {
		d = n
		I = N
		s = s + L
		goto s
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	goto d
w:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	C = aa
	goto g
e:
	if u == 1 {
		goto d
	}
	p = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 6 {
		goto w
	}
	if x == 1 {
		C = 0
		goto g
	}
	y = 2
	m.StepsLeft = b - 1
	Y = Fn2829(m, p, c+8, y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	z = y
	A = p
	B = 5
	goto j
i:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ab = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	goto b
m:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(D)+16)))
	q = ac
	goto n
p:
	G = 1
	if G<<(uint(F)%32)&2046834573 != 0 {
		i = G
		goto c
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ad&64 == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
x:
	if base.I32_extend8_s(f) == q {
		goto y
	}
	t = d
z:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(f)
	n = t + 1
	goto f
t:
	K = base.B2i32(uint32(J) <= 30)
	goto u
v:
	if f != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 808464476
	n = d + 4
	goto f
y:
	ah = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	t = d + 1
	goto z
}
func Fn4783(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var V, c, g, h, o, i, q, j, D int32
	var E, F, G, H, I, J, K, L, d, N, O, P, Q, R, S, T int64
	var k, r, p, s, l, t, u, v, w, x, e, y, n, z, f, A int64
	var W, X, U, Y, Z, B, C, aa int64
	V = m.G0
	c = V - 768
	m.G0 = c
	E = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = -128
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			d = *(*int64)(unsafe.Add(a, uint32(l1+g+128)))
			N = 56
			O = 65280
			P = 40
			Q = 16711680
			R = 24
			S = 4278190080
			T = 8
			*(*int64)(unsafe.Add(a, uint32(g+c+768))) = d<<(uint(N)%64) | d&O<<(uint(P)%64) | (d&Q<<(uint(R)%64) | d&S<<(uint(T)%64)) | (int64(uint64(d)>>(uint(T)%64))&S | int64(uint64(d)>>(uint(R)%64))&Q | (int64(uint64(d)>>(uint(P)%64))&O | int64(uint64(d)>>(uint(N)%64))))
			g = g + 8
			continue
		}
		break
		break
	}
	h = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h == 128 {
			break
		}
		aa = *(*int64)(unsafe.Add(a, uint32(c+640+h)))
		*(*int64)(unsafe.Add(a, uint32(h+c))) = aa
		h = h + 8
		continue
		break
	}
	o = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if o == 512 {
			break
		}
		j = o + c
		Y = *(*int64)(unsafe.Add(a, uint32(j)))
		Z = *(*int64)(unsafe.Add(a, uint32(j+72)))
		B = *(*int64)(unsafe.Add(a, uint32(j+112)))
		D = 8
		C = *(*int64)(unsafe.Add(a, uint32(j+D)))
		*(*int64)(unsafe.Add(a, uint32(j+128))) = Y + (Z + (base.I64_rotl(B, int64(45)) ^ base.I64_rotl(B, int64(3)) ^ int64(uint64(B)>>6))) + (base.I64_rotl(C, int64(63)) ^ base.I64_rotl(C, int64(56)) ^ int64(uint64(C)>>7))
		o = o + D
		continue
		break
	}
	q = 0
	r = K
	s = G
	t = F
	v = I
	x = E
	y = L
	z = J
	A = H
	i = q
	k = r
	p = s
	l = t
	u = v
	w = x
	e = y
	n = z
	f = A
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 640 {
			W = *(*int64)(unsafe.Add(a, uint32(i+c)))
			X = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
			U = W + (X + (w + (base.I64_rotl(f, int64(50)) ^ base.I64_rotl(f, int64(46)) ^ base.I64_rotl(f, int64(23))) + ((p^l)&f ^ l)))
			q = i + 8
			r = e
			s = f
			t = p
			v = n
			x = l
			y = base.I64_rotl(e, int64(36)) ^ base.I64_rotl(e, int64(30)) ^ base.I64_rotl(e, int64(25)) + (k&n ^ e&(k^n)) + U
			z = k
			A = U + u
			i = q
			k = r
			p = s
			l = t
			u = v
			w = x
			e = y
			n = z
			f = A
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = w + E
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l + F
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = p + G
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f + H
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u + I
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n + J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k + K
	*(*int64)(unsafe.Add(a, uint32(l0))) = e + L
	base.MemoryFill(m, c+640, int32(0), int32(128))
	m.G0 = c + 768
	m.StepsLeft = b
	return
}
func Fn4874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var x, aj, P, y, Q, R, S, d, k, l, z, n, o, ak, A, B int32
	var T, U, V, W, c, C, e, f, D, p, g, E, X, h, F, G int32
	var Y, Z, i, H, I, aa, ab, ac, j, J, K, ad, ae, q, r, s int32
	var t, u, v, L, w, al, N, O, af, ag, ah, ai int32
	x = 0
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = aj + l2
	P = l0 + 4
	y = *(*int32)(unsafe.Add(b, uint32(P)))
	Q = 3
	R = y & Q
	S = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = (x - l1) & Q
	if base.B2i32(d == x)|base.B2i32(l2 < d) == x {
		k = d
		l = y
		z = S
		n = R
		o = l1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if k != 0 {
				ak = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
				A = ak<<24 | int32(uint32(l)>>8)
				B = 1
				T = o + B
				U = k - B
				V = n + B
				if V != 4 {
					k = U
					l = A
					n = V
					o = T
					continue
				}
				W = (A*380141568 | int32(uint32(A*-862048943)>>17)) * 461845907
				k = U
				l = W
				z = base.I32_rotl(W^z, int32(13))*5 - 430675100
				n = 0
				o = T
				continue
				continue
			}
			break
			break
		}
		c = l1 + d
		C = l2 - d
		e = l
		f = z
		D = n
	} else {
		c = l1
		C = l2
		e = y
		f = S
		D = R
	}
	p = c + C&-4
	switch D - 1 {
	case 0:
		h = c
		F = e
		G = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(p) <= uint32(h) {
				q = h
				r = F
				s = G
				break
			}
			Y = *(*int32)(unsafe.Add(b, uint32(h)))
			Z = int32(uint32(F)>>24) | Y<<8
			h = h + 4
			F = Y
			G = base.I32_rotl((int32(uint32(Z*-862048943)>>17)|Z*380141568)*461845907^G, int32(13))*5 - 430675100
			continue
			break
		}
	case 1:
		i = c
		H = e
		I = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(p) <= uint32(i) {
				q = i
				r = H
				s = I
				break
			}
			aa = 16
			ab = *(*int32)(unsafe.Add(b, uint32(i)))
			ac = int32(uint32(H)>>(uint(aa)%32)) | ab<<(uint(aa)%32)
			i = i + 4
			H = ab
			I = base.I32_rotl((int32(uint32(ac*-862048943)>>17)|ac*380141568)*461845907^I, int32(13))*5 - 430675100
			continue
			break
		}
	case 2:
		j = c
		J = e
		K = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(p) <= uint32(j) {
				q = j
				r = J
				s = K
				break
			}
			ad = *(*int32)(unsafe.Add(b, uint32(j)))
			ae = int32(uint32(J)>>8) | ad<<24
			j = j + 4
			J = ad
			K = base.I32_rotl((int32(uint32(ae*-862048943)>>17)|ae*380141568)*461845907^K, int32(13))*5 - 430675100
			continue
			break
		}
	default:
		g = c
		E = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(p) <= uint32(g) {
				q = g
				r = e
				s = E
				break
			}
			X = *(*int32)(unsafe.Add(b, uint32(g)))
			g = g + 4
			E = base.I32_rotl((int32(uint32(X*-862048943)>>17)|X*380141568)*461845907^E, int32(13))*5 - 430675100
			continue
			break
		}
	}
	t = C & 3
	u = q
	v = r
	L = s
	w = D
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if t != 0 {
			al = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
			N = al<<24 | int32(uint32(v)>>8)
			O = 1
			af = u + O
			ag = t - O
			ah = w + O
			if ah != 4 {
				t = ag
				u = af
				v = N
				w = ah
				continue
			}
			ai = (N*380141568 | int32(uint32(N*-862048943)>>17)) * 461845907
			t = ag
			u = af
			v = ai
			L = base.I32_rotl(ai^L, int32(13))*5 - 430675100
			w = 0
			continue
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = L
	*(*int32)(unsafe.Add(b, uint32(P))) = v&-256 | w
	m.StepsLeft = a
	return
}
func Fn4892(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, s, t, u, v, e, f, c, g, P, w, h, Q, x, R, y int64
	var i, S, z, A, d, B, C, D, E, F, G, H int64
	var k, I, l, n, J, o, p, K, L, N, q, r, O int32
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 32 <= uint64(j) {
		s = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		u = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		v = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		e = -4417276706812531889
		f = 31
		c = -7046029288634856825
		g = 8796714831421723037
		w = ((((base.I64_rotl(s, int64(7))+base.I64_rotl(t, int64(1))+base.I64_rotl(u, int64(12))+base.I64_rotl(v, int64(18))^base.I64_rotl(t*e, f)*c)*c-g^base.I64_rotl(s*e, f)*c)*c-g^base.I64_rotl(u*e, f)*c)*c-g^base.I64_rotl(v*e, f)*c)*c - g
	} else {
		P = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		w = P + 2870177450012600261
	}
	k = base.I32_wrap_i64(j)
	I = l1 + 40
	l = I
	h = w + j
	n = k & 31
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 8 <= uint32(n) {
			J = 8
			Q = *(*int64)(unsafe.Add(a, uint32(l)))
			x = -7046029288634856825
			l = l + J
			h = base.I64_rotl(base.I64_rotl(Q*-4417276706812531889, int64(31))*x^h, int64(27))*x - 8796714831421723037
			n = n - J
			continue
		}
		break
		break
	}
	o = I + k&24
	p = k & 7
	if 4 <= uint32(p) {
		K = 4
		R = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
		L = o + K
		y = base.I64_rotl(R*-7046029288634856825^h, int64(23))*-4417276706812531889 + 1609587929392839161
		N = p - K
	} else {
		L = o
		y = h
		N = p
	}
	q = L
	i = y
	r = N
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if r != 0 {
			O = 1
			S = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
			q = q + O
			i = base.I64_rotl(S*2870177450012600261^i, int64(11)) * -7046029288634856825
			r = r - O
			continue
		}
		break
		break
	}
	z = (int64(uint64(i)>>33) ^ i) * -4417276706812531889
	A = (int64(uint64(z)>>29) ^ z) * 1609587929392839161
	d = int64(uint64(A)>>32) ^ A
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = d<<(uint(B)%64) | d&C<<(uint(D)%64) | (d&E<<(uint(F)%64) | d&G<<(uint(H)%64)) | (int64(uint64(d)>>(uint(H)%64))&G | int64(uint64(d)>>(uint(F)%64))&E | (int64(uint64(d)>>(uint(D)%64))&C | int64(uint64(d)>>(uint(B)%64))))
	m.StepsLeft = b
	return
}
func Fn4997(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, d, L, e, N, f, O, g, P, h, Q, i, R, j int32
	var S, k, T, l, U, n, V, o, W, p, X, q, Y, r, Z, s int32
	var aa, t, ab, u, ac, v, ad, w, ae, x, af, y, ag, z, ah, A int32
	var ai, B, aj, C, ak, D, al, E, am, F, an, G, ao, H, ap, I int32
	var aq, ar int32
	switch l0 - 3 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	case 16:
		goto j
	case 17:
		goto k
	case 20:
		goto l
	case 21:
		goto m
	case 22:
		goto n
	case 25:
		goto o
	case 26:
		goto p
	case 27:
		goto q
	case 28:
		goto r
	}
a:
	m.StepsLeft = b
	return
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4336(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto s
	}
	goto a
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ao == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ap - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto a
	}
	goto b
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if am == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G == 0 {
		goto b
	}
	goto a
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ak == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	E = al - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E == 0 {
		goto b
	}
	goto a
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ai == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C == 0 {
		goto b
	}
	goto a
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ag == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A == 0 {
		goto b
	}
	goto a
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ae == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y == 0 {
		goto b
	}
	goto a
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ac == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w == 0 {
		goto b
	}
	goto a
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aa == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ab - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u == 0 {
		goto b
	}
	goto a
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Y == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Z - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s == 0 {
		goto b
	}
	goto a
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if W == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	q = X - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q == 0 {
		goto b
	}
	goto a
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if U == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	o = V - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o == 0 {
		goto b
	}
	goto a
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if S == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	l = T - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l == 0 {
		goto b
	}
	goto a
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Q == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	j = R - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j == 0 {
		goto b
	}
	goto a
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if O == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	h = P - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		goto b
	}
	goto a
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if L == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = N - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto b
	}
	goto a
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if J == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto b
	}
	goto a
s:
	m.StepsLeft = b
	return
}
func Fn5008(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, X, c, f, x, Y, k, Z, y, z, aa, ab, A, B, C, l int32
	var D, ac, E, F, G, H, ad, ae, af, g, n, ag, ah, I, ai, aj int32
	var o, ak, J, K, al, am, an, h, ao, ap, L, N, p, q, i, O int32
	var P, aq, ar, r, s, as, t, d, Q, at, R, au, av, j, aw, ax int32
	var S, ay, u, v, w, T, U, V, W, az int32
	var aA, aB, aC, aD int64
	_ = at
	e = 0
	X = m.G0
	c = X - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967291 {
		goto i
	}
	k = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto j
	}
	y = 1
	z = c + 12
	m.StepsLeft = b - 1
	aa = Fn2829(m, k, z, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		A = z
		goto d
	}
	u = k
	v = 4
	w = y
e:
	T = 9
	U = u
	V = v
	W = w
k:
	m.StepsLeft = b - 1
	Fn2807(m, T, W, 0, V, U)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	x = 1
	m.StepsLeft = b - 1
	Fn2806(m, x, 4)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		T = x
		U = e
		V = e
		W = e
		goto k
	}
a:
	m.StepsLeft = b
	return
d:
	B = 1
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	l = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if f == B {
		p = 0
		q = B
		goto c
	}
	D = 3
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	E = ac - 1
	F = E & 255
	if uint32(D) <= uint32(F) {
		goto l
	}
	af = int32(base.Ui32(int32(65536)) >> (uint(E<<3&248) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(af)
	g = base.B2i32(F == 0)
m:
	if uint32(f) < 3 {
		goto f
	}
	n = l0 + 80
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ag == 4 {
		goto n
	}
	I = 3
	m.StepsLeft = b - 1
	ai = Fn2822(m, n, c+4, I)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		L = n
		N = I
		goto g
	}
o:
	if f != 4 {
		goto f
	}
	o = l0 + 96
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ak == 4 {
		goto p
	}
	K = 4
	m.StepsLeft = b - 1
	al = Fn2822(m, o, c, K)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		L = o
		N = K
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	h = an
q:
	if h&4194304 == 0 {
		p = h
		q = g
		goto c
	}
	if l != 0 {
		i = h
		O = g
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[280]))
	m.StepsLeft = b - 1
	Fn2776(m, ao, 8439053, 4)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
j:
	A = k
	goto d
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P <= 0 {
		goto s
	}
	if O == 0 {
		goto t
	}
	s = i
u:
	as = m.G0
	t = as - 128
	m.G0 = t
	d = t + 8
	Q = C + 16
	at = 10377400
	R = 0
	base.MemoryFill(m, d, R, int32(120))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q + l
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = l1
	aA = *(*int64)(unsafe.Add(a, _consts[281]))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[282]))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[283]))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[284]))
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = aD
	m.StepsLeft = b - 1
	au = Fn4992(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto v
	}
w:
	m.G0 = t + 128
	goto b
c:
	*(*int32)(unsafe.Add(a, _consts[285])) = 0
	if l != 0 {
		i = p
		O = q
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[285])) = 4
	goto r
l:
	G = 2
	H = l0 - -64
	m.StepsLeft = b - 1
	ad = Fn2819(m, H, c+11, G)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		u = H
		v = D
		w = G
		goto e
	}
	g = 0
	goto m
f:
	p = 0
	q = g
	goto c
g:
	u = L
	v = 0
	w = N
	goto e
n:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	h = J
	goto q
s:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if ar != 0 {
		goto x
	}
	r = i & -2
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = r
	goto u
x:
	r = i | 1
	goto y
v:
	j = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if s&4194304 == 0 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, _consts[280]))
	if uint32(j) <= 11 {
		goto A
	}
	S = 8439109
B:
	m.StepsLeft = b - 1
	Fn2776(m, aw, S, j)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto w
z:
	*(*int32)(unsafe.Add(a, _consts[285])) = j
	goto C
A:
	ax = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[286])))
	S = ax
	goto B
}
func Fn5222(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aq, c, ar, R, as, j, at, au, S, av, aw, ax, T, U, f int32
	var u, ay, az, V, aA, aB, v, w, x, y, aC, z, aD, aE, W, aF int32
	var aG, aH, aI, aJ, g, X, d, Y, aK, aL, A, B, aM, Z, C, aa int32
	var k, l, aN, ab, aO, aP, ac, D, ad, E, n, o, aQ, aR, aS, aT int32
	var ae, aU, e, af, aV, aW, F, G, aX, ag, H, ah, p, q, aY, ai int32
	var aZ, a0, aj, I, ak, J, al, a1, a2, K, a3, a4, a5, r, L, a6 int32
	var s, a7, a8, am, N, a9, O, ba, P, bb, Q, bc, an, ao, ap, bd int32
	var h, be, t, bf, bg int32
	_, _, _, _ = aI, aK, aV, a4
	i = 0
	aq = m.G0
	c = aq - 32
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != 2 {
		goto p
	}
	j = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch at - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	S = 1
	m.StepsLeft = b - 1
	av = Fn2829(m, j, c+28, S)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto s
	}
	f = i
t:
	u = l0 - -64
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ay == 6 {
		goto u
	}
	V = 2
	m.StepsLeft = b - 1
	aA = Fn2829(m, u, c+24, V)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto d
	}
	v = u
	w = 4
	x = V
	y = 9
e:
	m.StepsLeft = b - 1
	Fn2807(m, y, x, 0, w, v)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	W = Fn4116(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if W != 0 {
		g = W
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 16
	aH = *(*int32)(unsafe.Add(a, _consts[287]))
	m.StepsLeft = b - 1
	aI = Fn2795(m, aH, 0, 8399538, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
p:
	R = 2
	m.StepsLeft = b - 1
	Fn2806(m, R, R)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		v = 0
		w = i
		x = i
		y = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	f = T
	goto t
r:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	T = ax
	U = 0
	goto g
q:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	T = i
	U = au
	goto g
s:
	v = j
	w = 32
	x = S
	y = 9
	goto e
u:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	goto d
f:
	X = g + 84
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y == 0 {
		goto w
	}
	A = Y
x:
	B = *(*int32)(unsafe.Add(a, uint32(X)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(B+(aM|A)<<2)))
	if Z == -1 {
		goto h
	}
	C = Z + B
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa == d {
		E = C
		goto i
	}
	k = C
	l = aa
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aN != A) != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab != aO {
		goto j
	}
	m.StepsLeft = b - 1
	aP = Fn6131(m, l+16, d+16, ab)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		E = k
		goto i
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ac == -1 {
		goto h
	}
	D = ac + B
	ad = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ad != d {
		k = D
		l = ad
		goto y
	}
	E = D
i:
	n = E
z:
	if n != 0 {
		goto A
	}
	if f == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	m.StepsLeft = b - 1
	ae = m.T0[aT].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if af == 0 {
		goto B
	}
	F = af
C:
	G = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(G+(aX|F)<<2)))
	if ag == -1 {
		goto l
	}
	H = ag + G
	ah = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ah == e {
		J = H
		goto m
	}
	p = H
	q = ah
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aY != F) != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ai != aZ {
		goto n
	}
	m.StepsLeft = b - 1
	a0 = Fn6131(m, q+16, e+16, ai)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		J = p
		goto m
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aj == -1 {
		goto l
	}
	I = aj + G
	ak = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ak != e {
		p = I
		q = ak
		goto D
	}
	J = I
m:
	al = J
E:
	if al != 0 {
		r = 0
		goto c
	}
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a2 + K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1 + K
	a3 = *(*int32)(unsafe.Add(a, _consts[287]))
	m.StepsLeft = b - 1
	a4 = Fn2795(m, a3, 0, 8399179, c+K)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
v:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = aD
	goto f
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4337(m, L+32)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = s
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if a7&64 != 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a8 + 1
	am = 262
G:
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = am
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 0 {
		goto H
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = P
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if bb&64 != 0 {
		goto o
	}
	Q = P
I:
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc + 1
	an = 262
J:
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = an
	ao = z - 16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	h = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bf&64 == 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z-8))) = 6
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(z-12))) = g
	goto b
w:
	m.StepsLeft = b - 1
	aK = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = aL
	goto x
h:
	n = 0
	goto z
A:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aQ&4 == 0 {
		r = o
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aR != g {
		goto k
	}
	r = o
	goto c
B:
	m.StepsLeft = b - 1
	aV = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = aW
	goto C
l:
	al = 0
	goto E
F:
	am = 6
	goto G
o:
	an = 6
	goto J
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	O = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = O
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if ba&64 == 0 {
		Q = O
		goto I
	}
	goto o
K:
	m.StepsLeft = b - 1
	Fn5223(m, ap)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto L
M:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bg + 1
	goto N
}
func Fn5295(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, S, c, T, U, V, d, x, W, X, y, Y, Z, aa, i, ab int32
	var ac, ad, ae, af, p, ag, ah, z, ai, aj, e, ak, j, al, am, an int32
	var A, B, ao, C, q, ap, aq, ar, as, D, l, at, au, E, r, av int32
	var f, aw, F, g, ax, h, ay, az, aA, s, aB, G, aC, H, aD, I int32
	var aE, J, aF, k, K, aG, aH, aI, L, aJ, aK, n, o, aL, t, aM int32
	var aN, u, v, N, aO, O, aP, P, Q, aQ, aR, R, aS, aT, aU, aV int32
	var aW int32
	var aX int64
	w = 0
	S = m.G0
	c = S - 80
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(V-16)))
	if d == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	i = Fn4116(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+300))
	m.StepsLeft = b - 1
	p = Fn152(m, af, 8480243, 9, 0)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto m
	}
	aj = m.G0
	e = aj - 32
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ak == 0 {
		goto n
	}
	j = e + 16
	m.StepsLeft = b - 1
	al = Fn143(m, j, p, 0, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		f = w
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if an != 4 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(E) < 256 {
		f = E
		goto c
	}
	r = 0
	m.StepsLeft = b - 1
	Fn4551(m, r, 8507990, r)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = r
c:
	m.G0 = e + 32
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	if aw != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F&f == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if K != 0 {
		goto q
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f&128|base.B2i32(aI != 2) != 0 {
		R = k
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(L)+16))
	n = aK
	o = aJ << 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if aL == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t == k {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aM != aN {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if u == v {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if N != aO {
		goto d
	}
	O = 16
	m.StepsLeft = b - 1
	aP = Fn6131(m, u+O, v+O, N)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto e
	}
d:
	P = 16
	n = n + P
	o = o - P
	goto r
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	x = *(*int32)(unsafe.Add(a, _consts[17]))
	if x != 0 {
		goto s
	}
t:
	y = 0
	m.StepsLeft = b - 1
	Fn4551(m, y, 8408976, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
s:
	W = *(*int32)(unsafe.Add(a, uint32(x)+16))
	X = *(*int32)(unsafe.Add(a, _consts[287]))
	if W == X {
		goto b
	}
	goto t
l:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8496722, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
m:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah + z
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8480135, c+z)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
n:
	f = 127
	goto c
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A == 10 {
		goto u
	}
	C = j
	q = A
v:
	switch q {
	case 0:
		D = 8464064
		goto i
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	as = Fn2802(m, q)
	a = m.M
	b = m.StepsLeft
	l = as
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8457431, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, j)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = w
	goto c
u:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	q = ao
	goto v
i:
	l = D
	goto f
x:
	D = 8477836
	goto i
w:
	l = 8481809
	goto f
y:
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	l = ar + 16
	goto f
p:
	m.StepsLeft = b - 1
	g = Fn155(m, F)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn155(m, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h + s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g + s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aA + s
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8560533, c+32)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G&64 != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	H = aC - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto g
	}
	if G&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if I&64 != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	J = aE - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto b
	}
	if I&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn6156(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
A:
	m.StepsLeft = b - 1
	Fn6156(m, h)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	aG = *(*int32)(unsafe.Add(a, _consts[288]))
	m.StepsLeft = b - 1
	Fn2776(m, aG, K+16, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
h:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aU = Fn154(m, c - -64, i, R, aS, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aX
	goto b
B:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(o != 0) == 0 {
		R = Q
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aQ + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8502763, c+48)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
e:
	goto B
}
func Fn5333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, P, c, x, Q, R, h, S, T, U, V, W, X, y, Y, z int32
	var e, Z, aa, ab, ac, ad, ae, d, A, af, ag, o, p, ah, B, q int32
	var C, i, j, ai, D, aj, ak, E, r, F, s, G, al, k, am, an int32
	var ao, H, ap, I, aq, J, K, l, ar, as, t, n, L, at, au, av int32
	var g, u, aw, ax, ay, N, v, O, az, f int32
	_, _ = S, af
	w = 0
	P = m.G0
	c = P - 32
	m.G0 = c
	if l0 == w {
		goto c
	}
	x = l1 - 20
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = c + 16
	m.StepsLeft = b - 1
	S = Fn256(m, l1, R, x, 8413016, 12, h, 1, l2, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn4375(m, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if U == 0 {
		f = w
		goto b
	}
	if l3 == 0 {
		f = 1
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1-28)))
	if X == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn5334(m, 1, l1, l2, 0, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y != 0 {
		u = y
		goto f
	}
c:
	z = l1 + -64
	m.StepsLeft = b - 1
	e = Fn5335(m, z)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn5336(m, c+4, z, l2)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if am&4 != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = I + (aq|k)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto d
	}
	l = K + I
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if k == ar {
		goto r
	}
s:
	J = l + 12
	goto q
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
g:
	O = c + 16
	if N != O {
		f = v
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, O)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = v
	goto b
t:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	N = g
	v = base.B2i32(ay != 1)
	goto g
f:
	m.StepsLeft = b - 1
	aw = Fn4375(m, u)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		N = u
		v = aw
		goto g
	}
a:
	m.StepsLeft = b
	return 0
u:
	if l3 == 2 {
		goto v
	}
	L = 0
	if base.B2i32(l0 == L)|base.B2i32(l3 == L) != 0 {
		g = n
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1-28)))
	if at == 0 {
		g = n
		goto h
	}
	m.StepsLeft = b - 1
	au = Fn5334(m, 1, l1, l2, 0, c+16)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = au
h:
	if l3 == 0 {
		goto t
	}
	u = g
	goto f
i:
	f = 0
	goto b
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	Fn4552(m, ad, l2, 3)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto i
j:
	if n != 0 {
		goto u
	}
	goto i
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		goto w
	}
	o = A
x:
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(p+(ah|o)<<2)))
	if B == -1 {
		goto k
	}
	q = B + p
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if C == d {
		s = q
		goto l
	}
	i = q
	j = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ai != o) != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != aj {
		goto m
	}
	m.StepsLeft = b - 1
	ak = Fn6131(m, j+16, d+16, D)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		s = i
		goto l
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if E == -1 {
		goto k
	}
	r = E + p
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F != d {
		i = r
		j = F
		goto y
	}
	s = r
l:
	G = s
z:
	m.StepsLeft = b - 1
	Fn5337(m, c+4)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = G
	goto j
w:
	m.StepsLeft = b - 1
	af = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = ag
	goto x
k:
	G = 0
	goto z
A:
	n = t
	goto j
e:
	goto A
d:
	t = 0
	goto e
p:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(an) <= uint32(k) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = ao + k<<4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if ap != 0 {
		t = H
		goto e
	}
	goto d
r:
	as = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if as == 0 {
		t = l
		goto e
	}
	goto s
v:
	f = 1
	goto b
}
func Fn5334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, h, g, l, n, o, p, q, i, r, s, t, u, j, v int32
	var w, c, x, y, e, z, A, B, C, D, E, d int32
	var F int64
	_ = s
	k = m.G0
	f = k - 16
	m.G0 = f
	h = l1 + -64
	if l0 == 0 {
		goto c
	}
	g = l1 - 28
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto e
	}
	if l3 != 3 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	o = Fn5339(m, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		goto d
	}
f:
	if l2 == 0 {
		goto i
	}
	i = l2
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	s = Fn256(m, l1, r, g, 8408165, 9, l4, 1, i, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if u != 0 {
		goto k
	}
	j = 11252440
l:
	d = j
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
d:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	D = Fn5340(m, h, C, l2, l3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	c = Fn5340(m, h, w, l2, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if base.B2i32(int32(1)<<(uint(l3)%32)&38 == 0)|base.B2i32(5 < uint32(l3)) != 0 {
		d = c
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(y == 10)|base.B2i32(c == 11252440) != 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	d = c
	goto b
e:
	if l3 != 3 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1-20)))
	if n != 0 {
		goto g
	}
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	d = 11252440
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	i = f
	goto j
k:
	j = l4
	goto l
}
func Fn5339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5333(m, 1, l0, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5371(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, b, f, P, Q, R, S, v, T, w, U, x, V, W, X, y int32
	var Y, z, Z, aa, k, ab, l, ac, n, ad, ae, i, A, af, B, o int32
	var ag, p, C, q, ah, r, ai, D, aj, E, F, G, ak, al, am, an int32
	var ao, H, ap, aq, s, ar, as, at, t, au, av, d, e, aw, ax, ay int32
	var h, az, aA, g, aB, I, J, K, L, aC, aD, u, aE, j, aF, N int32
	O = m.G0
	b = O - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	R = Fn1297(m)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	v = f - 40
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T & 16842751
	w = 2
	m.StepsLeft = c - 1
	Fn4634(m, b, w)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(x)+12))
	W = 14968
	*(*uint16)(unsafe.Add(a, uint32(x+V)+16)) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 2
	y = b + 12
	m.StepsLeft = c - 1
	Fn1289(m, b, b+16, y)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	if Z&z == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		r = w
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = ag
	C = o
i:
	q = p + 2
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(q) < uint32(ah) {
		E = p
		F = q
		G = C
		goto j
	}
	r = q
h:
	m.StepsLeft = c - 1
	Fn4634(m, b, r)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = aj
	F = r
	G = D
j:
	ak = 14957
	*(*uint16)(unsafe.Add(a, uint32(E+G)+16)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = F
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 1073741824 <= uint32(am) {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if H != 0 {
		s = H
		goto b
	}
	m.StepsLeft = c - 1
	ap = Fn2533(m, f)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = ap
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	m.StepsLeft = c - 1
	Fn1289(m, b, b+32, b+12)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1298(m, as)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, _consts[78]))
	j = aE
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aF&64 != 0 {
		goto m
	}
	N = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
o:
	m.G0 = b + 48
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Fn2805(m)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto o
	}
a:
	m.StepsLeft = c
	return
g:
	m.StepsLeft = c - 1
	Fn1289(m, b, f+-64, y)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto p
	}
	n = z
q:
	m.StepsLeft = c - 1
	Fn4634(m, b, n)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	i = n
	A = ae
r:
	af = 59
	*(*uint8)(unsafe.Add(a, uint32(i+A+15))) = uint8(af)
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	p = i
	C = B
	goto i
p:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l) < uint32(ac) {
		i = l
		A = k
		goto r
	}
	n = l
	goto q
k:
	m.StepsLeft = c - 1
	an = Fn78(m, f)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = an
	goto b
l:
	au = *(*int32)(unsafe.Add(a, uint32(t)+12))
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(t+au)+16)) = uint8(av)
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aw) <= uint32(e) {
		goto s
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ax&64 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	h = Fn4611(m, d, e&-8+24)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aA & -513
	u = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	j = u
	goto c
s:
	j = d
	goto c
d:
	m.StepsLeft = c - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(I) {
		goto t
	}
	J = I
u:
	K = J + 1
	if K != 0 {
		goto v
	}
w:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aC&64 != 0 {
		u = g
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aD - 1
	u = g
	goto e
t:
	J = e
	goto u
v:
	L = 16
	base.MemoryCopy(m, g+L, d+L, K)
	goto w
m:
	N = 6
	goto n
}
func Fn5759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ci, cj, c, ck, aV, W, cl, aW, aX, aY, aZ, cm, a0, cn, co, a1 int32
	var X, cp, s, t, a2, cq, Y, a3, a4, cr, a5, cs, a6, a7, F, G int32
	var a8, Z, a9, ct, ba, bb, cu, cv, cw, H, cx, cy, cz, cA, bc, cB int32
	var A, cC, cD, bd, cE, I, cF, be, cG, cH, u, bf, bg, cI, v, J int32
	var h, aa, ab, i, d, B, bh, cJ, cK, cL, cM, cN, cO, cP, cQ, n int32
	var bi, w, cR, bj, ac, cS, bk, ad, cT, bl, ae, cU, bm, af, cV, bn int32
	var ag, cW, bo, bp, cX, ah, bq, cY, br, bs, K, cZ, ai, c0, c1, aj int32
	var c2, L, c3, bt, ak, al, bu, j, e, C, bv, c4, c5, c6, c7, c8 int32
	var c9, da, db, o, bw, x, dc, bx, am, dd, by, an, de, bz, ao, df int32
	var bA, ap, dg, bB, aq, dh, bC, bD, di, ar, bE, dj, bF, bG, N, dk int32
	var as, dl, dm, at, dn, O, bH, do, bI, au, av, aw, k, f, D, bJ int32
	var dp, dq, dr, ds, dt, du, dv, dw, p, bK, y, dx, bL, ax, dy, bM int32
	var ay, dz, bN, az, dA, bO, aA, dB, bP, aB, dC, bQ, bR, dD, aC, bS int32
	var dE, bT, bU, P, dF, aD, dG, dH, aE, dI, Q, dJ, bV, aF, aG, bW int32
	var l, g, E, bX, dK, dL, dM, dN, dO, dP, dQ, dR, q, bY, z, dS int32
	var bZ, aH, dT, b0, aI, dU, b1, aJ, dV, b2, aK, dW, b3, aL, dX, b4 int32
	var b5, dY, aM, b6, dZ, b7, b8, R, d0, aN, d1, d2, aO, d3, S, d4 int32
	var b9, ca, d5, r, cb, d6, d7, aP, aQ, d8, cc, aR, cd, T, U, d9 int32
	var ce, ea, eb, cf, aS, cg, aT, aU, ec, V, ed, ch, ee int32
	var ef, eg int64
	_ = d6
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4609(m, (ci-int32(uint32(cj^-1)>>30)&1)<<4+88)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aV = 40
	base.MemoryFill(m, c, int32(0), aV)
	W = c + aV
	m.StepsLeft = b - 1
	Fn2624(m, W, l0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aX == aW {
		goto f
	}
	aY = c + 72
	aZ = aX << 4
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if cm&2 == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if a0 == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, _consts[232]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+a0)))
	a1 = co
N:
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cp != 1 {
		goto O
	}
	F = X
	G = aY
	a8 = aZ
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(G))) = eg
	Z = 16
	a9 = a8 - Z
	if a9 != 0 {
		F = F + Z
		G = G + Z
		a8 = a9
		goto P
	}
f:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l1 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bd = Fn5760(m)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	I = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	if I == 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cF + 1
h:
	be = *(*int32)(unsafe.Add(a, _consts[289]))
	cG = *(*int32)(unsafe.Add(a, _consts[290]))
	cH = *(*int32)(unsafe.Add(a, _consts[291]))
	u = l0
	bf = 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto S
	}
	v = 0
T:
	if bf&1 == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return W
a:
	m.StepsLeft = b
	return 0
g:
	a1 = l0 + 28
	goto N
O:
	s = X
	t = aY
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 4
	cq = *(*int32)(unsafe.Add(a, uint32(s+a2)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	a3 = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(s+a3)))
	*(*int32)(unsafe.Add(a, uint32(t+a3))) = a4
	*(*int32)(unsafe.Add(a, uint32(t+a2))) = cq
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if a4&65280 != 0 {
		goto X
	}
Y:
	a5 = 12
	cs = *(*int32)(unsafe.Add(a, uint32(s+a5)))
	*(*int32)(unsafe.Add(a, uint32(t+a5))) = cs
	a6 = 16
	a7 = s + a6
	if a7 != X+aZ {
		s = a7
		t = t + a6
		goto W
	}
	goto f
X:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr + 1
	goto Y
Q:
	ct = *(*int32)(unsafe.Add(a, uint32(l1-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ct
	ba = l1 - 40
	if l2 != 0 {
		goto Z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	cB = *(*int32)(unsafe.Add(a, uint32(bc)))
	A = cB
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	if A != 0 {
		goto ab
	}
ac:
	cD = *(*int32)(unsafe.Add(a, uint32(l1-28)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cD
	goto h
Z:
	m.StepsLeft = b - 1
	bb = Fn5760(m)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	cv = *(*int32)(unsafe.Add(a, uint32(ba)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	H = cw
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		cz = *(*int32)(unsafe.Add(a, uint32(c)))
		cA = *(*int32)(unsafe.Add(a, uint32(cz)))
		A = cA
		goto aa
	}
	cx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	Fn5722(m, bb, H+8)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	H = cx
	goto ad
ab:
	cC = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = cC + 1
	goto ac
ae:
	ee = *(*int32)(unsafe.Add(a, uint32(u)+8))
	u = ee
	bf = 0
	goto R
S:
	if u == cH {
		goto af
	}
	if u != cG {
		goto ag
	}
	bg = 4
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bg | cI
ag:
	if u != be {
		goto ae
	}
	v = be
	goto T
af:
	bg = 6
	goto ah
U:
	J = 0
	h = l0 + 40
	aa = 8407841
	ab = 9
	i = 5381
	d = J
	B = J
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = ab + B
	if 8 <= uint32(bh) {
		goto aj
	}
	w = aa - B
	switch bh - 1 {
	case 0:
		goto ak
	case 1:
		bn = i
		ag = w
		goto i
	case 2:
		goto al
	case 3:
		bl = i
		ae = w
		goto j
	case 4:
		goto am
	case 5:
		bj = i
		ac = w
		goto k
	case 6:
		goto an
	default:
		ah = i
	}
ao:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = bq + (cY|ah)<<2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == -1 {
		goto aq
	}
	K = bs + bq
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cZ != ah|-2147483648 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ai == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if c0 != ab {
		goto b
	}
	m.StepsLeft = b - 1
	c1 = Fn6131(m, ai+16, aa, ab)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		aj = K
		goto l
	}
b:
	br = K + 12
	goto ap
ar:
	if aj != 0 {
		goto as
	}
	L = J
at:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if c3 != v {
		goto au
	}
	bt = 0
av:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bt
	ak = 8406978
	al = 9
	bu = 0
	j = 5381
	e = bu
	C = bu
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = al + C
	if 8 <= uint32(bv) {
		goto ax
	}
	x = ak - C
	switch bv - 1 {
	case 0:
		goto ay
	case 1:
		bB = j
		aq = x
		goto m
	case 2:
		goto az
	case 3:
		bz = j
		ao = x
		goto n
	case 4:
		goto aA
	case 5:
		bx = j
		am = x
		goto o
	case 6:
		goto aB
	default:
		ar = j
	}
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = bE + (dj|ar)<<2
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bG == -1 {
		goto aE
	}
	N = bG + bE
	dk = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dk != ar|-2147483648 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if as == 0 {
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if dl != al {
		goto c
	}
	m.StepsLeft = b - 1
	dm = Fn6131(m, as+16, ak, al)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		at = N
		goto p
	}
c:
	bF = N + 12
	goto aD
aj:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[292]))))
	cK = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[293]))))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[294]))))
	cM = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[295]))))
	cN = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[296]))))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[297]))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[298]))))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[299]))))
	n = 33
	bi = 8
	i = cJ + (cK+(cL+(cM+(cN+(cO+(cP+(cQ+i*n)*n)*n)*n)*n)*n)*n)*n
	d = d + bi
	B = B - bi
	goto ai
q:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	ah = cX + bo*33
	goto ao
i:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	bo = cW + bn*33
	bp = ag + 1
	goto q
r:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bn = cV + bm*33
	ag = af + 1
	goto i
j:
	cU = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	bm = cU + bl*33
	af = ae + 1
	goto r
s:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bl = cT + bk*33
	ae = ad + 1
	goto j
k:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	bk = cS + bj*33
	ad = ac + 1
	goto s
an:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[299]))))
	bj = cR + i*33
	ac = aa - B + 1
	goto k
ak:
	bo = i
	bp = w
	goto q
al:
	bm = i
	af = w
	goto r
am:
	bk = i
	ad = w
	goto s
l:
	goto ar
aq:
	aj = 0
	goto l
as:
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	L = c2
	goto at
au:
	bt = L
	goto av
aF:
	if at != 0 {
		goto aG
	}
	O = J
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	bH = 0
	do = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if do != v {
		goto aI
	}
	bI = bH
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bI
	au = 0
	av = 8412316
	aw = 12
	k = 5381
	f = au
	D = au
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = aw + D
	if 8 <= uint32(bJ) {
		goto aL
	}
	y = av - D
	switch bJ - 1 {
	case 0:
		goto aM
	case 1:
		bP = k
		aB = y
		goto t
	case 2:
		goto aN
	case 3:
		bN = k
		az = y
		goto u
	case 4:
		goto aO
	case 5:
		bL = k
		ax = y
		goto v
	case 6:
		goto aP
	default:
		aC = k
	}
aQ:
	bS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = bS + (dE|aC)<<2
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU == -1 {
		goto aS
	}
	P = bU + bS
	dF = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if dF != aC|-2147483648 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aD == 0 {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if dG != aw {
		goto d
	}
	m.StepsLeft = b - 1
	dH = Fn6131(m, aD+16, av, aw)
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		aE = P
		goto w
	}
d:
	bT = P + 12
	goto aR
ax:
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[300]))))
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[301]))))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[302]))))
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[303]))))
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[304]))))
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[305]))))
	da = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[306]))))
	db = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[307]))))
	o = 33
	bw = 8
	j = c4 + (c5+(c6+(c7+(c8+(c9+(da+(db+j*o)*o)*o)*o)*o)*o)*o)*o
	e = e + bw
	C = C - bw
	goto aw
x:
	di = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	ar = di + bC*33
	goto aC
m:
	dh = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bC = dh + bB*33
	bD = aq + 1
	goto x
y:
	dg = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bB = dg + bA*33
	aq = ap + 1
	goto m
n:
	df = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	bA = df + bz*33
	ap = ao + 1
	goto y
z:
	de = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	bz = de + by*33
	ao = an + 1
	goto n
o:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	by = dd + bx*33
	an = am + 1
	goto z
aB:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[307]))))
	bx = dc + j*33
	am = ak - C + 1
	goto o
ay:
	bC = j
	bD = x
	goto x
az:
	bA = j
	ap = x
	goto y
aA:
	by = j
	an = x
	goto z
p:
	goto aF
aE:
	at = 0
	goto p
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(at)))
	O = dn
	goto aH
aI:
	bI = O
	goto aJ
aT:
	if aE != 0 {
		goto aU
	}
	Q = au
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if dJ != v {
		goto aW
	}
	bV = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bV
	aF = 8407085
	aG = 11
	bW = 0
	l = 5381
	g = bW
	E = bW
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = aG + E
	if 8 <= uint32(bX) {
		goto aZ
	}
	z = aF - E
	switch bX - 1 {
	case 0:
		goto a0
	case 1:
		b3 = l
		aL = z
		goto A
	case 2:
		goto a1
	case 3:
		b1 = l
		aJ = z
		goto B
	case 4:
		goto a2
	case 5:
		bZ = l
		aH = z
		goto C
	case 6:
		goto a3
	default:
		aM = l
	}
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b7 = b6 + (dZ|aM)<<2
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 == -1 {
		goto a6
	}
	R = b8 + b6
	d0 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if d0 != aM|-2147483648 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aN == 0 {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if d1 != aG {
		goto e
	}
	m.StepsLeft = b - 1
	d2 = Fn6131(m, aN+16, aF, aG)
	a = m.M
	b = m.StepsLeft
	if d2 == 0 {
		aO = R
		goto D
	}
e:
	b7 = R + 12
	goto a5
aL:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[308]))))
	dq = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[309]))))
	dr = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[310]))))
	ds = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[311]))))
	dt = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[312]))))
	du = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[313]))))
	dv = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[314]))))
	dw = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[315]))))
	p = 33
	bK = 8
	k = dp + (dq+(dr+(ds+(dt+(du+(dv+(dw+k*p)*p)*p)*p)*p)*p)*p)*p
	f = f + bK
	D = D - bK
	goto aK
E:
	dD = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	aC = dD + bQ*33
	goto aQ
t:
	dC = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	bQ = dC + bP*33
	bR = aB + 1
	goto E
F:
	dB = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	bP = dB + bO*33
	aB = aA + 1
	goto t
u:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	bO = dA + bN*33
	aA = az + 1
	goto F
G:
	dz = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	bN = dz + bM*33
	az = ay + 1
	goto u
v:
	dy = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	bM = dy + bL*33
	ay = ax + 1
	goto G
aP:
	dx = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[315]))))
	bL = dx + k*33
	ax = av - D + 1
	goto v
aM:
	bQ = k
	bR = y
	goto E
aN:
	bO = k
	aA = y
	goto F
aO:
	bM = k
	ay = y
	goto G
w:
	goto aT
aS:
	aE = 0
	goto w
aU:
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	Q = dI
	goto aV
aW:
	bV = Q
	goto aX
a7:
	if aO != 0 {
		goto a8
	}
	S = bH
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	d4 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if d4 != v {
		goto ba
	}
	b9 = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b9
	ca = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(d5)+300))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cb == ca {
		goto bc
	}
	aP = cb
bd:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aQ+(d8|aP)<<2)))
	if cc == -1 {
		goto H
	}
	aR = cc + aQ
	cd = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if cd == r {
		aT = aR
		goto I
	}
	T = aR
	U = cd
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if base.B2i32(U == 0)|base.B2i32(d9 != aP) != 0 {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ce != ea {
		goto J
	}
	m.StepsLeft = b - 1
	eb = Fn6131(m, U+16, r+16, ce)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		aT = T
		goto I
	}
J:
	cf = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if cf == -1 {
		goto H
	}
	aS = cf + aQ
	cg = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if cg != r {
		T = aS
		U = cg
		goto be
	}
	aT = aS
I:
	aU = aT
bf:
	if aU != 0 {
		goto bg
	}
	V = ca
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	ed = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if ed != v {
		goto bi
	}
	ch = 0
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ch
	goto V
aZ:
	dK = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[316]))))
	dL = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[317]))))
	dM = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[318]))))
	dN = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[319]))))
	dO = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[320]))))
	dP = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[321]))))
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[322]))))
	dR = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[323]))))
	q = 33
	bY = 8
	l = dK + (dL+(dM+(dN+(dO+(dP+(dQ+(dR+l*q)*q)*q)*q)*q)*q)*q)*q
	g = g + bY
	E = E - bY
	goto aY
K:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	aM = dY + b4*33
	goto a4
A:
	dX = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	b4 = dX + b3*33
	b5 = aL + 1
	goto K
L:
	dW = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	b3 = dW + b2*33
	aL = aK + 1
	goto A
B:
	dV = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	b2 = dV + b1*33
	aK = aJ + 1
	goto L
M:
	dU = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	b1 = dU + b0*33
	aJ = aI + 1
	goto B
C:
	dT = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	b0 = dT + bZ*33
	aI = aH + 1
	goto M
a3:
	dS = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[323]))))
	bZ = dS + l*33
	aH = aF - E + 1
	goto C
a0:
	b4 = l
	b5 = z
	goto K
a1:
	b2 = l
	aK = z
	goto L
a2:
	b0 = l
	aI = z
	goto M
D:
	goto a7
a6:
	aO = 0
	goto D
a8:
	d3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	S = d3
	goto a9
ba:
	b9 = S
	goto bb
bc:
	m.StepsLeft = b - 1
	d6 = Fn4509(m, r)
	a = m.M
	b = m.StepsLeft
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = d7
	goto bd
H:
	aU = 0
	goto bf
bg:
	ec = *(*int32)(unsafe.Add(a, uint32(aU)))
	V = ec
	goto bh
bi:
	ch = V
	goto bj
}
func Fn5964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var G, c, l, H, n, o, p, q, I, r, s, t, u, v, J, w int32
	var x, K, y, L, z, A, B, N, C, O, e, D, P, i int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, E int64
	var j, b, k, F, af, ag, f, g, h, ah, ai, aj, ak int64
	var al float64
	G = m.G0
	c = G - 16
	m.G0 = c
	switch l1 - 9 {
	case 0:
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
		H = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = H
	case 1:
		n = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = n + 4
		Q = int64(*(*int32)(unsafe.Add(a, uint32(n))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	case 2:
		o = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
		R = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
	case 3:
		I = *(*int32)(unsafe.Add(a, uint32(l2)))
		r = (I + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 8
		U = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 4:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		S = int64(*(*int32)(unsafe.Add(a, uint32(p))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
	case 5:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		T = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
	case 6:
		s = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 4
		V = int64(*(*int16)(unsafe.Add(a, uint32(s))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 7:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		W = int64(*(*uint16)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 8:
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 4
		X = int64(*(*int8)(unsafe.Add(a, uint32(u))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 9:
		v = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 4
		Y = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 10:
		J = *(*int32)(unsafe.Add(a, uint32(l2)))
		w = (J + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 8
		Z = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 11:
		x = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 4
		aa = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 12:
		K = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = (K + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 8
		ab = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	case 13:
		L = *(*int32)(unsafe.Add(a, uint32(l2)))
		z = (L + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = z + 8
		ac = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	case 14:
		A = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = A + 4
		ad = int64(*(*int32)(unsafe.Add(a, uint32(A))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	case 15:
		B = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = B + 4
		ae = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	case 16:
		N = *(*int32)(unsafe.Add(a, uint32(l2)))
		C = (N + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = C + 8
		al = *(*float64)(unsafe.Add(a, uint32(C)))
		E = 0
		O = m.G0
		e = O - 16
		m.G0 = e
		j = base.I64_reinterpret_f64(al)
		b = j & 4503599627370495
		k = int64(uint64(j)>>52) & 2047
		if base.B2i32(k == E) == 0 {
			if k != 2047 {
				f = k + 15360
				g = int64(uint64(b) >> 4)
				h = b << 60
			} else {
				f = 32767
				g = int64(uint64(b) >> 4)
				h = b << 60
			}
		} else {
			if b == 0 {
				F = 0
				f = F
				g = E
				h = F
			} else {
				D = base.I32_wrap_i64(base.I64_clz(b))
				m.StepsLeft = d - 1
				Fn6171(m, e, b, 0, D+49)
				a = m.M
				d = m.StepsLeft
				af = *(*int64)(unsafe.Add(a, uint32(e)+8))
				ag = *(*int64)(unsafe.Add(a, uint32(e)))
				f = base.I64_extend_i32_u(15372 - D)
				g = af ^ 281474976710656
				h = ag
			}
		}
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = j&int64(-9223372036854775807-1) | f<<48 | g
		m.G0 = e + 16
		ah = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	case 17:
		P = *(*int32)(unsafe.Add(a, uint32(l2)))
		i = (P + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = i + 16
		aj = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	default:
	}
	m.G0 = c + 16
	m.StepsLeft = d
	return
}
func Fn5968(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, i, T, C, U, V, D, d, c, j, E, k, F, G, p, t int32
	var ay, u, H, v, az, w, I, x, aA, W, y, J, z, aB, X, f int32
	var g, q, Y, aC, A, K, aD, Z, aa, ab, ac, L, ad, N, l, n int32
	var B, ae, aE, af, ag, ah, ai, aj, r, aF, O, ak, aG, P, s, al int32
	var aH, am, e, o, aI, aJ, aK, aL, an, ao, aM, aN, Q, ap, aq, aO int32
	var aP, ar, aQ, as, aR, aS, aT, at, aU, au, R, aV, h, av int32
	var aw, aW, aX, aY, S int64
	ax = m.G0
	i = ax - 144
	m.G0 = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = T - C
	if uint32(U) <= 23 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = D + C
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = c + 24
	if c != 0 {
		goto k
	}
l:
	av = C + j
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av
	goto f
a:
	m.G0 = i + 144
	m.StepsLeft = b
	return h
g:
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(G)
	o = e + 9
	if c != 0 {
		goto n
	}
o:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(aI)
	if aw != 0 {
		R = G
		S = aw
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aJ != 46 {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if aK != 46 {
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if aL != 0 {
		goto d
	}
	R = G
	S = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aV + j
	h = e
	goto a
p:
	*(*int32)(unsafe.Add(a, _consts[218])) = 48
	h = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	al = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	am = Fn5986(m, aH, P, s, aX, l0+28)
	a = m.M
	b = m.StepsLeft
	if am == al {
		av = al
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[218])) = am
	h = 0
	goto a
q:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = aG
	s = V
	goto e
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(V) <= uint32(T) {
		goto q
	}
	h = 0
	goto a
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = c + 10
	if uint32(ai) < uint32(aj) {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ak != 0 {
		e = ak
		goto g
	}
	h = 0
	goto a
k:
	if uint32(U) < uint32(j) {
		goto t
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	aw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(d)))
	p = d + 24
	t = 0
	if base.B2i32(p&3 == t)|base.B2i32(c == t) == t {
		goto u
	}
	f = p
	g = c
	q = base.B2i32(c != t)
c:
	if q == 0 {
		goto i
	}
	Y = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(Y == aC)|base.B2i32(uint32(g) < 4) == Y {
		goto v
	}
	ad = f
	N = g
w:
	if N == 0 {
		goto i
	}
	l = ad
	n = N
b:
	B = l
	ae = n
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 0 == aE {
		goto y
	}
	af = 1
	ag = ae - af
	if ag != 0 {
		B = B + af
		ae = ag
		goto x
	}
i:
	ah = 0
z:
	if ah == 0 {
		goto r
	}
	goto l
t:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(j) <= uint32(E) {
		goto A
	}
	k = E
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(j) {
		k = k << 1
		goto B
	}
	m.StepsLeft = b - 1
	F = Fn6158(m, D, k)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	P = F
	s = k
	goto e
A:
	P = D
	s = E
	goto e
u:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ay == 0 {
		goto C
	}
	u = c - 1
	H = 0
	v = d + 25
	if base.B2i32(v&3 == H)|base.B2i32(u == H) != 0 {
		f = v
		g = u
		q = base.B2i32(u != H)
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if az == 0 {
		l = v
		n = u
		goto b
	}
	w = c - 2
	I = 0
	x = d + 26
	if base.B2i32(x&3 == I)|base.B2i32(w == I) != 0 {
		f = x
		g = w
		q = base.B2i32(w != I)
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aA == 0 {
		l = x
		n = w
		goto b
	}
	W = 3
	y = c - W
	J = 0
	z = d + 27
	if base.B2i32(z&W == J)|base.B2i32(y == J) != 0 {
		f = z
		g = y
		q = base.B2i32(y != J)
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aB == 0 {
		l = z
		n = y
		goto b
	}
	X = c - 4
	f = d + 28
	g = X
	q = base.B2i32(X != 0)
	goto c
C:
	l = p
	n = c
	goto b
v:
	A = f
	K = g
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = aD ^ 0
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		l = A
		n = K
		goto b
	}
	ab = 4
	ac = A + ab
	L = K - ab
	if 3 < uint32(L) {
		A = ac
		K = L
		goto D
	}
	ad = ac
	N = L
	goto w
y:
	ah = B
	goto z
s:
	r = ai
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) < uint32(aj) {
		r = r << 1
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	O = Fn6158(m, aF, r)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		*(*int32)(unsafe.Add(a, _consts[218])) = 48
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = O
	goto g
n:
	base.MemoryCopy(m, o, p, c)
	goto o
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = 1
	if an != -2 {
		goto F
	}
G:
	aN = m.G0
	Q = aN - 16
	m.G0 = Q
	m.StepsLeft = b - 1
	ap = Fn5994(m, o, Q+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	aq = -1
	if ap == aq {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, _consts[217]))
	m.StepsLeft = b - 1
	aP = Fn5992(m, ap, aO, i, ao)
	a = m.M
	b = m.StepsLeft
	ar = aP
I:
	m.G0 = Q + 16
	as = ar
J:
	if as != 0 {
		goto K
	}
	aY = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+24))
	at = base.I32_rotl(aT&61440-4096, int32(20))
	if uint32(at) <= 11 {
		goto L
	}
	au = 0
M:
	R = au
	S = aY
	goto h
N:
	m.StepsLeft = b - 1
	aQ = Fn5992(m, an, o, i, ao)
	a = m.M
	b = m.StepsLeft
	as = aQ
	goto J
F:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aM != 47 {
		goto N
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[218])) = 44
	ar = aq
	goto I
K:
	aR = *(*int32)(unsafe.Add(a, _consts[218]))
	if aR == 44 {
		aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aS + j
		goto f
	}
	h = 0
	goto a
L:
	aU = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[324])))
	au = aU
	goto M
}
func Fn6069(m *base.Module, l0 float64) float64 {
	var h int64
	var e, n, i, b int32
	var o, f, g, p, a, j, q, c, r, s, t, d, u, v, k, w float64
	var x, y, z, l float64
	h = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1078159482 <= uint32(e) {
		goto d
	}
	if uint32(e) < 1071001155 {
		goto e
	}
	if 1072734897 < uint32(e) {
		goto a
	}
	if 0 <= h {
		goto f
	}
	i = -1
	f = float64(-1.9082149292705877e-10)
	g = base.F64_add(l0, float64(0.6931471803691238))
b:
	p = base.F64_sub(g, f)
	a = p
	b = i
	j = base.F64_sub(base.F64_sub(g, p), f)
g:
	q = base.F64_mul(a, float64(0.5))
	c = base.F64_mul(a, q)
	r = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	s = base.F64_sub(float64(3), base.F64_mul(r, q))
	t = base.F64_mul(c, base.F64_div(base.F64_sub(r, s), base.F64_sub(float64(6), base.F64_mul(a, s))))
	if b == 0 {
		goto h
	}
	d = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(t, j)), j), c)
	switch b + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	v = base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023) << 52)
	if 57 <= uint32(b) {
		goto k
	}
	x = float64(1)
	y = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-b) << 52)
	if uint32(b) <= 19 {
		goto l
	}
	z = base.F64_add(base.F64_sub(a, base.F64_add(d, y)), x)
m:
	l = base.F64_mul(z, v)
c:
	return l
e:
	if uint32(e) < 1016070144 {
		l = l0
		goto c
	}
	a = l0
	b = 0
	j = float64(0)
	goto g
a:
	n = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	o = base.F64_convert_i32_s(n)
	i = n
	f = base.F64_mul(o, float64(1.9082149292705877e-10))
	g = base.F64_add(l0, base.F64_mul(o, float64(-0.6931471803691238)))
	goto b
d:
	if base.F64_ne(l0, l0) != 0 {
		l = l0
		goto c
	}
	if h < 0 {
		goto n
	}
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto a
	}
	return base.F64_mul(l0, float64(8.98846567431158e+307))
n:
	return float64(-1)
f:
	i = 1
	f = float64(1.9082149292705877e-10)
	g = base.F64_add(l0, float64(-0.6931471803691238))
	goto b
h:
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, t), c))
j:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto o
	}
	u = base.F64_sub(a, d)
	return base.F64_add(base.F64_add(u, u), float64(1))
i:
	return base.F64_add(base.F64_mul(base.F64_sub(a, d), float64(0.5)), float64(-0.5))
o:
	return base.F64_mul(base.F64_sub(d, base.F64_add(a, float64(0.5))), float64(-2))
k:
	k = base.F64_add(base.F64_sub(a, d), float64(1))
	if b == 1024 {
		goto p
	}
	w = base.F64_mul(k, v)
q:
	return base.F64_add(w, float64(-1))
p:
	w = base.F64_mul(base.F64_add(k, k), float64(8.98846567431158e+307))
	goto q
l:
	z = base.F64_add(base.F64_sub(x, y), base.F64_sub(a, d))
	goto m
}
func Fn6234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, Y, c, Z, aa, ab, ac, e, G, ad, ae, af, ag, l, d, ah int32
	var ai, aj, ak, n, al, o, am, H, p, an, t, i, I, J, K, L int32
	var u, N, O, P, v, Q, R, ao, j, S, ap, aq, T, ar, w, f int32
	var as, at, g, au, U, h, av, aw, ax, ay, az, aA, aB, x, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, y, z, A, aO, aP, B int32
	var q, aQ, aR, V, aS, aT, C, aU, k, aV, W, X, r, s, D, aW int32
	var aX, E, aY, aZ, a0, a1 int32
	_ = aF
	F = 0
	Y = m.G0
	c = Y - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(F)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 36
	m.StepsLeft = b - 1
	aa = Fn2837(m, Z, 8515526, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != -1 {
		goto f
	}
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	ag = m.G0
	l = ag - 1024
	m.G0 = l
	m.StepsLeft = b - 1
	d = Fn4943(m, ac)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8461777, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = l + 1024
	goto g
j:
	if l2 == 0 {
		w = F
		goto e
	}
	if e&3 == 0 {
		i = e
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ak == 0 {
		goto k
	}
	n = e + 1
	if n&3 == 0 {
		i = n
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if al == 0 {
		j = n
		goto d
	}
	o = e + 2
	if o&3 == 0 {
		i = o
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if am == 0 {
		j = o
		goto d
	}
	H = 3
	p = e + H
	if p&H == 0 {
		i = p
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if an == 0 {
		j = p
		goto d
	}
	t = e + 4
	if t&3 != 0 {
		j = t
		goto d
	}
	i = t
c:
	I = i - 5
	J = i - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	L = I + K
	u = J + K
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = u
		goto l
	}
	P = L
	v = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P + Q
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ao != 0 {
		P = R
		v = v + Q
		goto m
	}
	j = R
d:
	S = j - e
n:
	if S != G {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, _consts[325]))
	m.StepsLeft = b - 1
	T = Fn2415(m, e, 8515694, 8, 0, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if T != 0 {
		w = T
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if ai&1 != 0 {
		goto j
	}
	goto i
e:
	m.StepsLeft = b - 1
	f = Fn4953(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	g = Fn4609(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	h = Fn4609(m, U&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	m.StepsLeft = b - 1
	Fn4957(m, g, d, f, ad, ae)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l2 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4958(m, h+16, d, f, g, e, G)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
q:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	y = g
	z = g
	A = aN
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto s
	}
	q = h + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn4958(m, q, d, f, g, q, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if V != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if af != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	k = Fn4613(m, C, 2, 24)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C << 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	W = k + 16
	X = *(*int32)(unsafe.Add(a, uint32(d)+32))
	r = W
	s = q
	D = X
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != 0 {
		goto x
	}
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(W+X<<1))) = uint8(a0)
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
k:
	S = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8422045, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
p:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, f, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32, int32, int32))(m, f, g, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	x = Fn2385(m, w, l, 1024)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 < x {
		goto z
	}
	m.StepsLeft = b - 1
	aF = Fn2379(m, w, 3)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 <= x {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32, int32, int32))(m, f, l, x)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto y
A:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32))(m, h+16, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto q
s:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aP = aO ^ 106
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aP)
	B = 1
	y = y + B
	z = z + B
	A = A - B
	goto r
t:
	base.MemoryFill(m, g, int32(0), V)
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(C+q))) = uint8(aU)
	goto b
x:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aW)>>4))+uint32(_consts[326]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aX)
	E = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY&15)+uint32(_consts[326]))))
	*(*uint8)(unsafe.Add(a, uint32(r+E))) = uint8(aZ)
	r = r + 2
	s = s + E
	D = D - E
	goto w
}
func Fn6257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, L, c, t, N, u, O, n, P, v, Q, R, w, x, y, z int32
	var S, A, T, B, U, V, W, C, o, X, Y, Z, aa, d, ab, ac int32
	var h, D, e, E, F, ad, ae, p, q, af, r, ag, ah int32
	var g, f, i, j, k, G, l, H, I, J float64
	var K int64
	_ = U
	s = 0
	L = m.G0
	c = L - 32
	m.G0 = c
	t = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != t {
		goto h
	}
	n = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P&254 == 4 {
		goto i
	}
	v = 1
	m.StepsLeft = b - 1
	Q = Fn2826(m, n, c+28, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	w = 9
	x = n
	y = v
	z = 22
j:
	m.StepsLeft = b - 1
	Fn2807(m, w, y, 0, z, x)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A != 0 {
		goto k
	}
	B = T
l:
	m.StepsLeft = b - 1
	U = Fn2846(m, c+8, B)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = W - 8
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if X == 4 {
		goto m
	}
	g = *(*float64)(unsafe.Add(a, uint32(o)))
	aa = m.G0
	d = aa - 32
	m.G0 = d
	f = base.F64_trunc(g)
	if base.F64_ne(f, f)|base.F64_gt(f, float64(2.147483647e+09))|base.F64_lt(f, float64(-2.147483648e+09)) != 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_s(f)
	i = base.F64_mul(base.F64_copysign(base.F64_sub(g, f), g), float64(1e+06))
	K = base.I64_reinterpret_f64(i)
	D = base.I32_wrap_i64(int64(uint64(K)>>52)) & 2047
	if uint32(D) <= 1074 {
		goto o
	}
	J = i
p:
	e = base.I32_trunc_sat_f64_s(J)
	E = e >> 31
	if e^E-E == 1000000 {
		goto q
	}
	if 0 <= e {
		p = e
		q = h
		goto d
	}
	if h == -2147483648 {
		goto r
	}
	p = e + 1000000
	q = h - 1
d:
	m.StepsLeft = b - 1
	Fn695(m, C, q, p)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = 1
e:
	m.G0 = d + 32
	if r != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
h:
	u = 1
	m.StepsLeft = b - 1
	Fn2806(m, u, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		w = t
		x = s
		y = s
		z = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	goto b
k:
	B = A
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn695(m, C, Y, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = 9223372034707292160
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = g
	ab = *(*int32)(unsafe.Add(a, _consts[327]))
	m.StepsLeft = b - 1
	Fn2812(m, ab, 1, 8459126, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = 0
	goto e
o:
	if uint32(D) <= 1021 {
		goto s
	}
	j = base.F64_abs(i)
	k = base.F64_sub(base.F64_add(base.F64_add(j, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), j)
	if base.F64_gt(k, float64(0.5)) != 0 {
		goto t
	}
	G = base.F64_add(j, k)
	if base.F64_le(k, float64(-0.5)) == 0 {
		l = G
		goto g
	}
	l = base.F64_add(G, float64(1))
g:
	if K < 0 {
		goto u
	}
	H = l
v:
	I = H
w:
	J = I
	goto p
s:
	I = base.F64_mul(i, float64(0))
	goto w
t:
	l = base.F64_add(base.F64_add(j, k), float64(-1))
	goto g
u:
	H = base.F64_neg(l)
	goto v
q:
	if e <= 0 {
		goto x
	}
	F = 1
y:
	p = 0
	q = F + h
	goto d
x:
	F = -1
	goto y
r:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 9223372034707292160
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = g
	ad = *(*int32)(unsafe.Add(a, _consts[327]))
	m.StepsLeft = b - 1
	Fn2812(m, ad, 1, 8459126, d+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = 0
	goto e
}
