package p41

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p35"
	"unsafe"
)

func Fn51(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, D, an, ao, ap, aq, ar, r, g, E, l, F, G int64
	var as, e, H, I, J, K, c, at, n, au, av, s, t, aw, ax, ay int32
	var az, aA, aB, i, L, N, aC, aD, aE, f, o, O, u, aF, v, P int32
	var w, x, aG, Q, aH, R, j, S, T, aI, aJ, aK, aL, aM, aN, U int32
	var aO, aP, aQ, aR, aS, V, W, X, aT, aU, Y, Z, aa, aV, aW, p int32
	var q, ab, y, aX, z, ac, A, B, aY, ad, aZ, ae, k, af, a0, a1 int32
	var a2, a3, a4, ag, d, ah, ai, a5, a6, aj, a7, C, ak, al, am int32
	_, _, _ = ao, aO, a4
	h = 0
	as = m.G0
	e = as - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	H = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	I = l0
	J = H
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) <= uint32(I) {
		goto f
	}
	K = 16
	c = e + K
	at = m.G0
	n = at - K
	m.G0 = n
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(av) <= uint32(au) {
		t = 0
		goto g
	}
	m.StepsLeft = b - 1
	s = Fn46(m, c, n+8)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		t = s
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(n)+8))
	an = int64(uint64(D) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(an)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(D) & 7
	t = s
g:
	m.G0 = n + 16
	if t == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch aw {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	case 5:
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aB
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	L = i
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(N) < uint32(L) {
		goto n
	}
o:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = aD
	J = aC
	goto h
p:
	aq = *(*int64)(unsafe.Add(a, _consts[0]))
	if aq != 0 {
		g = h
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if aE&1 != 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = 6081
	*(*int32)(unsafe.Add(a, _consts[4])) = 6082
	f = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = f
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(f)
	*(*int32)(unsafe.Add(a, _consts[7])) = f
	o = 8637690
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn10588(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == O {
		goto q
	}
	u = O - o
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))))
	if aF != 0 {
		j = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if v == 0 {
		j = f
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P == 0 {
		j = f
		goto c
	}
	w = P
	x = v + 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aG = Fn10598(m, o, w, u)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto s
	}
t:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if R != 0 {
		w = R
		x = x + 4
		goto r
	}
	j = f
c:
	S = j
u:
	if S != 0 {
		goto v
	}
w:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = T
	base.MemoryCopy(m, int32(12623688), int32(12619604), int32(148))
	base.MemoryFill(m, int32(12623840), T, int32(424))
	m.StepsLeft = b - 1
	Fn4504(m, 12624152, 8, 507, 1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1365(m, 8829936)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 11740016
	*(*int32)(unsafe.Add(a, _consts[10])) = 11739920
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[13])) = aK
	aL = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, 12619604)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != -1 {
		goto x
	}
	Y = -1
y:
	Z = Y
z:
	if Z != 0 {
		g = h
		goto b
	}
	aa = 0
	m.StepsLeft = b - 1
	aV = Fn746(m, aa, 11740112, aa, 2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		g = h
		goto b
	}
	p = 8637690
	q = 0
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ab = Fn10588(m, p, 61)
	a = m.M
	b = m.StepsLeft
	if p == ab {
		goto A
	}
	y = ab - p
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))))
	if aX != 0 {
		k = q
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	if z == 0 {
		k = q
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if ac == 0 {
		k = q
		goto d
	}
	A = ac
	B = z + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aY = Fn10598(m, p, A, y)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto C
	}
D:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	if ae != 0 {
		A = ae
		B = B + 4
		goto B
	}
	k = q
d:
	af = k
E:
	if af == 0 {
		goto F
	}
	a1 = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(a1)
G:
	a2 = 0
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(a2)
	a3 = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(a3)
	a4 = 12726192
	ar = *(*int64)(unsafe.Add(a, _consts[18]))
	r = ar + 1
	*(*int64)(unsafe.Add(a, _consts[18])) = r
	*(*int64)(unsafe.Add(a, _consts[0])) = r
	g = r
b:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = E
	d = e + 4
	if base.B2i32(g == E) == ag {
		goto H
	}
I:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	F = base.I64_extend_i32_u(ak) | base.I64_extend_i32_u(C)<<32
K:
	G = F
L:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am != 0 {
		goto M
	}
N:
	m.G0 = e + 32
	m.StepsLeft = b
	return G
f:
	goto p
l:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aA + 4
	goto e
k:
	m.StepsLeft = b - 1
	ap = Fn40(m, c)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	i = az + base.I32_wrap_i64(ap)
	goto e
j:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	i = ay + 8
	goto e
i:
	m.StepsLeft = b - 1
	ao = Fn40(m, c)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	L = ax
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	goto o
q:
	S = 0
	goto u
O:
	j = Q + 1
	goto c
s:
	Q = w + u
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aH == 61 {
		goto O
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, _consts[19])) = 8516898
	goto w
a:
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, _consts[20])) = 12619752
	U = 1
	*(*int32)(unsafe.Add(a, _consts[21])) = U
	aO = 12623980
	aP = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = aP | U
	m.StepsLeft = b - 1
	aQ = Fn10351(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == -1 {
		goto P
	}
	V = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(V)
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(V)
	W = 0
	X = 8686459
	m.StepsLeft = b - 1
	aT = Fn10596(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn857(m, 8640249, X, aT, W)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Y = W
	goto y
P:
	m.StepsLeft = b - 1
	Fn10363(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Z = -1
	goto z
A:
	af = 0
	goto E
Q:
	k = ad + 1
	goto d
C:
	ad = A + y
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aZ == 61 {
		goto Q
	}
	goto D
F:
	a0 = 0
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(a0)
	goto G
H:
	m.StepsLeft = b - 1
	Fn48(m, d, base.I64_extend_i32_u(int32(0))|base.I64_extend_i32_u(int32(1))<<3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn56(m, d, 10)
	a = m.M
	b = m.StepsLeft
	l = g
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = base.I32_wrap_i64(l)
	if !(128 <= uint64(l)) {
		aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aj + 1
		a7 = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*uint8)(unsafe.Add(a, uint32(aj+a7))) = uint8(ah)
		goto I
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = ah | 128
	*(*uint8)(unsafe.Add(a, uint32(ai+a5))) = uint8(a6)
	l = int64(uint64(l) >> 7)
	goto R
J:
	if C == 0 {
		F = 0
		goto K
	}
	m.StepsLeft = b - 1
	Fn10608(m, C)
	a = m.M
	b = m.StepsLeft
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	G = 0
	goto L
M:
	m.StepsLeft = b - 1
	Fn10608(m, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto N
}
func Fn178(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, Y, C, Z, i, aa, p, ab, D, j, e, ac, E, F, q int32
	var r, G, H, ad, ae, I, k, J, l, K, af, n, ag, L, ah, s int32
	var ai, aj, d, t, ak, f, al, am, u, an, v, w, ao, N, x, y int32
	var z, O, P, Q, A, R, B, ap, aq, g, ar, as, S, at, au, av int32
	var aw, o, T, ax, ay, az, h, U, aA, V, aB, W, aC, aD, aE, aF int32
	X = m.G0
	c = X - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != 1 {
		goto i
	}
	p = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab != 8 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	if j != e {
		goto j
	}
	n = D
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if L&65280 == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return
i:
	C = 1
	m.StepsLeft = b - 1
	Fn671(m, C, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = b - 1
	Fn672(m, 1, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	s = 0
	m.StepsLeft = b - 1
	ai = Fn769(m, p, s, s, s, c+108, c+12)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+108))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&262144 == 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if f == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	if al != am {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, _consts[26]))
	v = *(*int32)(unsafe.Add(a, uint32(an)+100))
	if u != v {
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn4422(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
j:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ac&1 != 0 {
		goto o
	}
	I = j
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(k == e)
	if k == e {
		l = J
		goto e
	}
	if k != 0 {
		I = k
		goto p
	}
	l = J
e:
	K = l
q:
	if K == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	n = af
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if E == 0 {
		goto r
	}
	F = E + 1
	q = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = F - 1
	G = 0
	H = base.B2i32(r != G)
	if r == G {
		l = H
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+288))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+q)))
	if ae != e {
		F = r
		q = q + 4
		goto s
	}
	l = H
	goto e
r:
	K = 0
	goto q
c:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4472(m, 8557782, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
g:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn180(m, l1, o, T, ax, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if o != c+16 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U&64 != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aA - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	if U&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
l:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = d
	T = ak
	goto g
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto c
	}
	if t&16 != 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+216))
	if as == 0 {
		goto c
	}
w:
	S = c + 16
	base.MemoryFill(m, S, int32(0), int32(92))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 72
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t & 2064
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = av
	m.StepsLeft = b - 1
	Fn4422(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	o = S
	T = g
	goto g
m:
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != ao {
		goto d
	}
	N = 16
	x = 0
	if w == x {
		B = x
		goto h
	}
	y = u + N
	z = v + N
	O = w
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if P == Q {
		goto y
	}
	B = P - Q
h:
	if B != 0 {
		goto d
	}
	goto n
y:
	A = 1
	R = O - A
	if R != 0 {
		y = y + A
		z = z + A
		O = R
		goto x
	}
	B = x
	goto h
v:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if ar != 0 {
		goto w
	}
	goto c
u:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	m.StepsLeft = b - 1
	Fn4472(m, 8459048, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4930(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn343(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, k, S, l, i, B, p, C, D, q, d, T, E, U, V int32
	var e, r, F, G, W, X, Y, Z, H, aa, f, ab, g, ac, ad, I int32
	var ae, c, h, af, J, K, L, ag, ah, s, t, ai, N, u, O, n int32
	var o, aj, P, ak, al, Q, v, R, w, x, y, am, an, ao, j, ap int32
	_ = ag
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == 0 {
		goto b
	}
	A = 2
	k = z << (uint(A) % 32)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S == A {
		goto j
	}
	m.StepsLeft = b - 1
	U = Fn4928(m, k)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	e = U
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = e
	if k != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if F == 0 {
		goto f
	}
	G = F << 2
	if G != 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if X == Z {
		goto b
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = H
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == H+aa*24 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ac != l0 {
		goto c
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ad&528 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if ae&2 == 0 {
		j = I
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if J == 0 {
		j = h
		goto a
	}
	K = J + 88
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 0 {
		goto q
	}
	s = L
r:
	t = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(t+(ai|s)<<2)))
	if N == -1 {
		goto g
	}
	u = N + t
	O = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if O == c {
		w = u
		goto h
	}
	n = u
	o = O
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aj != s) != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != ak {
		goto i
	}
	m.StepsLeft = b - 1
	al = Fn10583(m, o+16, c+16, P)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		w = n
		goto h
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Q == -1 {
		goto g
	}
	v = Q + t
	R = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if R != c {
		n = v
		o = R
		goto s
	}
	w = v
h:
	x = w
t:
	if x == 0 {
		j = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	am = *(*int32)(unsafe.Add(a, uint32(y)+32))
	an = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if am != an {
		j = h
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if ao&2 == 0 {
		h = y
		goto p
	}
	j = h
a:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ap-32)>>2)&1073741820))) = g
c:
	f = f + 24
	goto o
b:
	m.StepsLeft = b
	return
j:
	l = (k + 7) & -8
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(l) <= uint32(B-p) {
		goto u
	}
	C = l + 16
	D = B - i
	if uint32(D) < uint32(C) {
		goto v
	}
	q = D
w:
	m.StepsLeft = b - 1
	d = Fn4978(m, q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[27])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + q
	E = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = E + l
	e = E
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = p + l
	e = p
	goto e
v:
	q = C
	goto w
d:
	m.StepsLeft = b
	return
k:
	base.MemoryFill(m, e, int32(0), k)
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(r)+184))
	base.MemoryCopy(m, e, W, G)
	goto n
q:
	m.StepsLeft = b - 1
	ag = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = ah
	goto r
g:
	x = 0
	goto t
}
func Fn369(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, F, G, H, I, J, f, k, K, j, s, L, N, O, P int32
	var Q, g, t, l, u, v, n, c, R, h, S, w, T, U, i, o int32
	var V, W, X, Y, x, y, Z, aa, ab, ac, ad, z, d, p, ae, af int32
	var q, A, ag, ah, ai, aj, r, ak, B, al, C, am, an, D int32
	_ = am
	E = m.G0
	e = E - 16
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if F != 0 {
		goto e
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = I
	k = H * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto h
	}
	if J&1 != 0 {
		goto i
	}
	w = 109
j:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	i = U
	o = T * 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto l
	}
	y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn4524(m, l0+88, Z+aa, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	z = y
	d = ad
	p = ac
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn367(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn360(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	D = 24
	f = f + D
	k = k - D
	goto g
c:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ak != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	B = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.MemoryCopy(m, B, r, int32(40))
	C = B
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	m.StepsLeft = b - 1
	am = Fn4537(m, l0+132, s, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
d:
	r = j
	goto c
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if K == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(f+20)))
	m.StepsLeft = b - 1
	L = Fn358(m, l0, j, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if O != 11 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P&-16781313 | 16777216
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if Q&128 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[27]))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 40 <= uint32(t-l) {
		goto q
	}
	u = 56
	v = t - g
	if uint32(v) <= uint32(u) {
		goto r
	}
	n = v
s:
	m.StepsLeft = b - 1
	c = Fn4978(m, n)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[27])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 56
	h = c + 16
t:
	base.MemoryCopy(m, h, j, int32(40))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S | 8
	r = h
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 40
	h = l
	goto t
r:
	n = u
	goto s
i:
	w = 77
	goto j
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if V != 0 {
		goto u
	}
v:
	x = 24
	i = i + x
	o = o - x
	goto k
u:
	W = *(*int32)(unsafe.Add(a, uint32(i+20)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn359(m, W, X, l0, 1, w)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto v
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	if ae&4 != 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = af
	A = d + 24
x:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ag != 0 {
		goto y
	}
z:
	z = q
	d = A
	p = p - 1
	goto m
w:
	q = z
	A = d + 16
	goto x
y:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn357(m, ah, q, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto z
o:
	C = r
	goto p
}
func Fn745(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, d, p, g, o, G, H, I, J, K, q, k, L, N, r int32
	var O, P, Q, R, l, h, S, s, t, u, n, v, T, U, V, W int32
	var X, c, Y, w, Z, aa, ab, x, ac, y, ad, i, ae, z, A, af int32
	var ag, ah, ai, B, aj, C, ak, D, al, am, E, an, F, ao, e int32
	_ = ah
	f = 0
	j = m.G0
	d = j + -64
	m.G0 = d
	if l0 == f {
		e = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto e
	}
	g = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	if G != 2 {
		goto f
	}
	m.StepsLeft = b - 1
	H = Fn10596(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	I = Fn4500(m, 12622680, o, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto i
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = O
	m.StepsLeft = b - 1
	Fn4464(m, 32, 8596775, j+-32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = f
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return e
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	l = Fn10596(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn4928(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	s = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 150
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	t = h + 16
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = s
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u + n
	if uint32(v) < uint32(u+l) {
		goto l
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(t+l))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, _consts[28]))
	X = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	c = m.T0[X].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l0
	m.StepsLeft = b - 1
	w = Fn4536(m, 12622680, c, j+-16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if w == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, _consts[30])) = i
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+76)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = W
	z = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if z == 0 {
		goto g
	}
	A = 0
	m.StepsLeft = b - 1
	af = Fn746(m, A, z, A, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		goto g
	}
	m.StepsLeft = b - 1
	ah = Fn4559(m, 12622680, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto c
	}
	if B&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	D = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = D
	al = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	m.StepsLeft = b - 1
	Fn4464(m, 32, 8597300, j+-48)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = D
	goto b
f:
	g = g + 16
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	q = 12712716
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)))
	if k == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	N = Fn10589(m, L, K)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		q = k
		goto o
	}
	r = k + 8
q:
	if r == 0 {
		goto f
	}
	goto j
p:
	r = 0
	goto q
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(t+n))) = uint8(U)
	n = n + 1
	goto k
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	m.StepsLeft = b - 1
	Fn4464(m, 32, 8596849, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		e = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ac - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		e = f
		goto b
	}
	if x&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = f
	goto b
r:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	e = f
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E&64 != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	F = an - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto d
	}
	if E&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	e = i
	goto b
n:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, P, x, Q, y, f, z, A, B, j, k, l, n, R, S int32
	var C, D, o, T, E, F, G, p, q, r, s, U, V, H, I, t int32
	var u, i, W, X, Y, Z, aa, ab, ac, ad, ae, g, J, v, K, L int32
	var w, e, af, c, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var N, as, at, au, O, av int32
	var aw, ax int64
	_ = aa
	h = m.G0
	d = h + -64
	m.G0 = d
	if l3&1 == 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	f = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if x == f {
		goto k
	}
	E = x
l:
	if E != 9 {
		goto d
	}
	F = l1 + 16
	G = 8568822
	if F == G {
		goto m
	}
	p = F
	q = G
	r = 9
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto o
	}
	s = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[31]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[31]))))
	if H == I {
		p = p + s
		q = q + s
		r = r - s
		goto n
	}
	t = H - I
e:
	if t != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u&2 != 0 {
		goto p
	}
	if u&1 != 0 {
		goto q
	}
	if u&268435456 != 0 {
		goto r
	}
	i = 8437280
b:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8586884, h+-32)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if X != 6 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if Z&64 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aa = Fn4751(m, l2)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ac == 1 {
		goto s
	}
	g = *(*int32)(unsafe.Add(a, _consts[27]))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 40 <= uint32(J-v) {
		goto t
	}
	K = 56
	L = J - g
	if uint32(L) <= uint32(K) {
		goto u
	}
	w = L
v:
	m.StepsLeft = b - 1
	e = Fn4978(m, w)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[27])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + w
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 56
	c = e + 16
g:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ax
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ah != 11 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai&-16781313 | 16777216
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aj != 1 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if ak != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	al = Fn4476(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = al
c:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	m.StepsLeft = b - 1
	an = Fn4536(m, l0+132, l1, h+-16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		m.G0 = d - -64
		m.StepsLeft = b
		return c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	if at == 1 {
		goto w
	}
	O = 64
x:
	m.StepsLeft = b - 1
	Fn4466(m, O, 8619535, h+-48)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ar == 1 {
		goto z
	}
	N = 64
A:
	m.StepsLeft = b - 1
	Fn4466(m, N, 8528113, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8606071, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P&1 != 0 {
		goto B
	}
	goto j
k:
	z = 16
	A = l1 + z
	B = y + z
	if A == B {
		goto C
	}
	j = A
	k = B
	l = f
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto E
	}
	n = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[31]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[31]))))
	if C == D {
		j = j + n
		k = k + n
		l = l - n
		goto D
	}
	o = C - D
h:
	if o == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = T
	goto l
C:
	o = 0
	goto h
E:
	o = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto h
m:
	t = 0
	goto e
o:
	t = 0
	goto e
p:
	i = 8420911
	goto b
q:
	i = 8569652
	goto b
r:
	i = 8503436
	goto b
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	ad = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 40
	c = v
	goto g
u:
	w = K
	goto v
z:
	N = 16
	goto A
w:
	O = 16
	goto x
}
func Fn1219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, z, c, A, B, l, C, D, E, n, F, o, G, p, H, I int32
	var J, K, L, N, O, q, r, e, P, h, Q, R, S, s, T, t int32
	var U, V, f, W, i, X, Y, Z, u, aa, v, ab, ac, ad, g, ae int32
	var j, af, ag, ah, w, ai, x, aj, ak, y, al, d int32
	_, _, _, _ = D, R, Y, ag
	k = 0
	z = m.G0
	c = z - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	m.StepsLeft = b - 1
	Fn988(m, l2, l3, c+76, c+72, c+68, c - -64, c+60)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 0 < l {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(l4))) = L
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn982(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	if q < l {
		d = q
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ac != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	j = 0
	af = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	ag = Fn527(m, af, j, 8500581, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w&64 != 0 {
		d = j
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	x = ai - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		d = j
		goto b
	}
	if w&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = j
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	C = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	D = Fn527(m, C, 0, 8689490, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if n != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if o != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn977(m, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	Fn973(m, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn973(m, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
g:
	m.StepsLeft = b - 1
	e = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	h = 0
	Q = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	R = Fn527(m, Q, h, 8500808, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s&64 != 0 {
		d = h
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		d = h
		goto b
	}
	if s&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = h
	goto b
n:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	d = h
	goto b
h:
	m.StepsLeft = b - 1
	f = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	i = 0
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Y = Fn527(m, X, i, 8500714, c+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u&64 != 0 {
		d = i
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		d = i
		goto b
	}
	if u&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = i
	goto b
o:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	d = i
	goto b
d:
	m.StepsLeft = b - 1
	Fn970(m, r, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	d = 1
	goto b
i:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	d = j
	goto b
p:
	m.StepsLeft = b - 1
	Fn970(m, y, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ak, e, c, al, B, am, C, r, s, j, an, k, ao, D, E int32
	var F, G, ap, aq, ar, as, at, au, av, aw, H, f, I, J, t, K int32
	var n, L, N, ax, ay, g, O, P, u, Q, o, R, S, az, aA, h int32
	var T, U, v, V, p, W, X, aB, aC, d, w, Y, Z, aD, x, aa int32
	var aE, aF, aG, aH, aI, y, aJ, aK, z, ab, ac, aL, aM, aN, ad, ae int32
	var A, af, q, ag, ah, aO, aP, ai, aQ, l int32
	var aj int64
	i = 0
	ak = m.G0
	e = ak - 32
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = al
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l0
	if c+8 != l0 {
		l = i
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+120))
	r = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if C <= r {
		l = i
		goto b
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aj
	s = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	j = e + 24
	an = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = b - 1
	k = Fn1375(m, c, an+r, C-r, s, s)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k != D {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = G | 2048
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, l1, j, e+16, e+12, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = at&-2049 | G&2048
	au = *(*int32)(unsafe.Add(a, uint32(c)+120))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(av+aw) <= uint32(au) {
		goto l
	}
	H = 0
m:
	switch H {
	case 0:
		goto c
	case 1:
		goto n
	case 2:
		goto o
	default:
		l = i
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return l
h:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l1
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if E != 0 {
		goto p
	}
	F = j
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	goto k
p:
	F = E
	goto q
r:
	ai = 0
	m.StepsLeft = b - 1
	Fn3058(m, c, ai, 2, 1, 49, 8610274, ai)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	l = -1
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == 0 {
		l = i
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if uint32(w) <= uint32(Y-Z) {
		goto t
	}
	x = w + Y
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if aE&1 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aH = Fn4979(m, aa, x)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	y = aH
v:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = y
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = aK
	ab = aJ
	ac = y
w:
	if z != 0 {
		goto x
	}
y:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aM + aN
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad != 0 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af == 0 {
		q = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	q = A
d:
	if q == 0 {
		goto A
	}
	ah = q
B:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aO
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn1378(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto s
n:
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if h == 0 {
		l = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if T != 0 {
		goto E
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if V == 0 {
		p = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	p = v
e:
	if p == 0 {
		goto F
	}
	X = p
G:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aB
H:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	m.StepsLeft = b - 1
	Fn1378(m, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto D
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f != 0 {
		goto I
	}
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if O != 0 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Q == 0 {
		o = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	o = u
f:
	if o == 0 {
		goto L
	}
	S = o
M:
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = az
N:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	Fn1378(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto J
l:
	H = ar
	goto m
I:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I != 0 {
		goto O
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K == 0 {
		n = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	n = t
g:
	if n == 0 {
		goto P
	}
	N = n
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ax
R:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn1378(m, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
O:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	n = J
	goto g
P:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if L == 0 {
		goto R
	}
	N = L
	goto Q
K:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	o = P
	goto f
L:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R == 0 {
		goto N
	}
	S = R
	goto M
E:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	p = U
	goto e
F:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W == 0 {
		goto H
	}
	X = W
	goto G
t:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+108))
	z = w
	ab = Z
	ac = aD
	goto w
u:
	m.StepsLeft = b - 1
	aF = Fn4985(m, aa, x)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	y = aF
	goto v
x:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ab+ac, aL, z)
	goto y
z:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	q = ae
	goto d
A:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag == 0 {
		goto C
	}
	ah = ag
	goto B
}
func Fn1388(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, h, B, i, c, C, D, j, E, k, q, r, s, f, t, F int32
	var u, ac, ad, ae, af, ag, ah, G, l, v, ai, n, w, aj, ak, H int32
	var I, al, am, J, x, an, ao, y, K, ap, aq, ar, as, at, L, d int32
	var N, au, av, aw, ax, ay, O, P, z, Q, o, R, S, az, aA, e int32
	var aB, aC, aD, aE, T, aF, aG, U, V, A, W, p, X, Y, aH, aI int32
	var Z, aJ, g int32
	var aa int64
	ab = m.G0
	h = ab - 16
	m.G0 = h
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(h))) = aa
	B = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == 0 {
		g = B
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if c == 0 {
		g = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+84))
	D = c + 8
	if i == D {
		goto g
	}
	j = 4096
h:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = C | j
	E = C & j
	q = l0
	s = h
	t = h + 8
	u = 2
	k = q
	r = s
	f = t
	F = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ah&(j^-1) | E
	G = f
	l = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(G)))
	if v != 0 {
		goto l
	}
	n = 0
	if l == n {
		g = n
		goto a
	}
	if i == D {
		goto m
	}
	if i != c+24 {
		g = n
		goto a
	}
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		g = n
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.StepsLeft = b - 1
	T = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, aC)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if 0 < T {
		goto o
	}
p:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U != 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if W == 0 {
		p = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	p = A
c:
	if p == 0 {
		goto r
	}
	Y = p
s:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aH
t:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn1378(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	goto n
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
g:
	j = 2048
	goto h
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aJ&(j^-1) | E
	g = Z
	goto a
u:
	Z = 0
	goto d
v:
	Z = -1
	goto d
j:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, k, f, r, 0, F)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	switch ae {
	case 0:
		goto v
	case 1:
		goto u
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(k)+24))
	q = ag
	s = f
	t = r
	u = 0
	k = q
	r = s
	f = t
	F = u
	goto i
b:
	m.StepsLeft = b
	return 0
l:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+16))
	G = v
	l = ai + l
	goto k
m:
	w = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if w <= 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+120))
	H = ak - w
	if H != 0 {
		goto x
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+120))
	J = am - al
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = J
	x = J
z:
	an = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(an-x) < uint32(l) {
		goto A
	}
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if N != 0 {
		goto C
	}
D:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ax + ay
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O != 0 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q == 0 {
		o = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = z
	o = z
f:
	if o == 0 {
		goto F
	}
	S = o
G:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = az
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn1378(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto e
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+120))
	x = aj
	goto z
x:
	I = *(*int32)(unsafe.Add(a, uint32(c)+108))
	base.MemoryCopy(m, I, w+I, H)
	goto y
A:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+124))
	y = ao + (x + l)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = y
	K = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if ap&1 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	as = Fn4979(m, K, y)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	L = as
J:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = L
	goto e
I:
	m.StepsLeft = b - 1
	aq = Fn4985(m, K, y)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	L = aq
	goto J
B:
	g = 0
	goto a
C:
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	av = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, au+av, aw, N)
	goto D
E:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	o = P
	goto f
F:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R == 0 {
		goto H
	}
	S = R
	goto G
o:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aG + T
	goto p
q:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	p = V
	goto c
r:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == 0 {
		goto t
	}
	Y = X
	goto s
}
func Fn1443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, ad, g, J, K, ae, af, j, L, N, O, P, Q, q, c, r int32
	var ag, w, d, f, R, S, ah, T, x, k, y, ai, z, aj, l, A int32
	var s, ak, U, al, B, am, V, W, an, h, e, t, C, X, ao, D int32
	var ap, u, aq, n, i, o, ar, Y, as, v, Z, aa, at, ab, E, ac int32
	var F, G, H, p int32
	I = 0
	ad = m.G0
	g = ad - 32
	m.G0 = g
	J = 8465603
	K = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if K == -2 {
		d = I
		f = J
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = K
	ae = *(*int32)(unsafe.Add(b, uint32(l2)))
	af = int32(*(*int8)(unsafe.Add(b, uint32(ae))))
	j = int32(*(*int8)(unsafe.Add(b, uint32(af)+uint32(_consts[33]))))
	if j == -46 {
		goto f
	}
	L = 45
	N = 144 - j
	if uint32(L) <= uint32(N) {
		goto l
	}
	O = N
m:
	P = 0
	if P < j {
		goto n
	}
	Q = P
o:
	q = Q
	c = I
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = q + (0 - j)
	if r < O {
		goto q
	}
	switch c + 2 {
	case 0:
		p = c
		goto b
	default:
	case 2:
		goto f
	}
	switch c + 3 {
	case 0:
		p = -2
		goto b
	default:
		d = c + 1
		f = J
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	}
a:
	R = 0
	if R < d {
		goto v
	}
	S = R
w:
	m.StepsLeft = a - 1
	ah = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	T = 1
	x = S
	k = ah - d<<(uint(T)%32) + T
	y = g
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)))
	if am < k {
		goto z
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = 0
	e = an
	t = f
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(C)
	if C != 37 {
		goto B
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(t)+1)))
	if base.B2i32(ao != 115)|base.B2i32(d <= h) == 0 {
		goto C
	}
	ac = 1
	F = h
	G = ac
	H = ac
g:
	h = F
	e = e + H
	t = G + t
	goto A
b:
	m.G0 = g + 32
	m.StepsLeft = a
	return p
h:
	d = 1
	f = 8457718
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = -2
	goto h
l:
	O = L
	goto m
n:
	Q = j
	goto o
q:
	if r == 1 {
		w = c
		goto i
	}
	ag = int32(*(*int8)(unsafe.Add(b, uint32(q)+uint32(_consts[34]))))
	if r != ag {
		w = c
		goto i
	}
	if c == 4 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(g|4+c<<2))) = r
	w = c + 1
i:
	q = q + 1
	c = w
	goto p
u:
	d = 5
	f = 8456314
	goto a
t:
	d = 4
	f = 8456374
	goto a
s:
	d = 3
	f = 8456428
	goto a
r:
	d = 2
	f = 8457349
	goto a
v:
	S = d
	goto w
y:
	ai = *(*int32)(unsafe.Add(b, uint32(y)))
	z = *(*int32)(unsafe.Add(b, uint32(ai<<2)+uint32(_consts[35])))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aj != 34 {
		goto c
	}
	l = z
	A = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l)+1)))
	if s != 92 {
		goto E
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l)+2)))
	if ak != 92 {
		goto c
	}
	U = l + 2
F:
	l = U
	A = A + 1
	goto D
G:
	if B < 0 {
		goto H
	}
	x = x - 1
	k = k + B
	y = y + 4
	goto x
j:
	goto G
c:
	m.StepsLeft = a - 1
	al = Fn10596(m, z)
	b = m.M
	a = m.StepsLeft
	B = al
	goto j
I:
	B = A
	goto j
E:
	if s == 34 {
		goto I
	}
	if base.B2i32(s == 39)|base.B2i32(s == 44) != 0 {
		goto c
	}
	U = l + 1
	goto F
H:
	p = -2
	goto b
z:
	V = k << 1
	if V < k {
		goto J
	}
	W = V
K:
	*(*int32)(unsafe.Add(b, uint32(l0))) = W
	p = -1
	goto b
J:
	W = 2147483647
	goto K
B:
	X = 1
	if C != 0 {
		F = h
		G = X
		H = X
		goto g
	}
	p = 0
	goto b
C:
	D = 2
	ap = *(*int32)(unsafe.Add(b, uint32(g+h<<(uint(D)%32))))
	u = *(*int32)(unsafe.Add(b, uint32(ap<<(uint(D)%32))+uint32(_consts[35])))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aq != 34 {
		goto d
	}
	n = u
	i = 0
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+1)))
	if o != 92 {
		goto M
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(n)+2)))
	if ar != 92 {
		goto d
	}
	Y = n + 2
N:
	if e != 0 {
		goto O
	}
P:
	n = Y
	i = i + 1
	goto L
e:
	F = h + 1
	G = D
	H = E
	goto g
k:
	E = ab
	goto e
d:
	if e != 0 {
		goto Q
	}
	m.StepsLeft = a - 1
	at = Fn10596(m, u)
	b = m.M
	a = m.StepsLeft
	ab = at
	goto k
R:
	if e == 0 {
		ab = i
		goto k
	}
	as = 0
	*(*uint8)(unsafe.Add(b, uint32(e+i))) = uint8(as)
	E = i
	goto e
M:
	if o == 34 {
		goto R
	}
	if base.B2i32(o == 39)|base.B2i32(o == 44) != 0 {
		goto d
	}
	Y = n + 1
	goto N
O:
	*(*uint8)(unsafe.Add(b, uint32(e+i))) = uint8(o)
	goto P
Q:
	v = 0
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(u+v))))
	*(*uint8)(unsafe.Add(b, uint32(e+v))) = uint8(Z)
	aa = v + 1
	if Z != 0 {
		v = aa
		goto S
	}
	E = aa - 1
	goto e
}
func Fn1466(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, c, y, r, W, z, s, X, A, Y, Z, B, t, aa, ab int32
	var C, ac, ad, D, e, E, F, g, f, ae, G, H, u, v, I, J int32
	var af, ag, K, h, L, i, N, ah, ai, O, aj, P, ak, al, am, an int32
	var j, k, l, n, o, ao, d, ap, aq, ar, as, Q, w, at, p, R int32
	var x, S, au, av, aw, T, ax int32
	var ay, az, aA, U, aB float64
	q = 0
	V = m.G0
	c = V - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	y = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-4) <= 4294967292 {
		goto h
	}
	s = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X&254 == 4 {
		goto i
	}
	A = 1
	m.StepsLeft = b - 1
	Y = Fn700(m, s, c+12, A)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto f
	}
	j = 0
	k = s
	l = 9
	n = A
	o = 22
c:
	m.StepsLeft = b - 1
	Fn672(m, l, n, j, o, k)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(d-8)))
	Q = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	w = Q
k:
	if 8 <= uint32(w-1) {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if 1 < uint32(ap) {
		goto m
	}
	x = 0
n:
	S = 0
	if base.B2i32(R != 4)|base.B2i32(x < S) == S {
		goto o
	}
	if R == 5 {
		goto p
	}
	m.StepsLeft = b - 1
	aA = Fn4670(m, p)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = aw
	U = aA
q:
	m.StepsLeft = b - 1
	aB = Fn1462(m, U, x, T)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = aB
	goto d
h:
	m.StepsLeft = b - 1
	Fn671(m, 1, 3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		z = 0
		j = z
		k = q
		l = y
		n = q
		o = z
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	B = 0
	if r == 1 {
		d = B
		goto b
	}
	t = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 4 {
		goto r
	}
	C = 2
	m.StepsLeft = b - 1
	ac = Fn696(m, t, c+8, C)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto g
	}
	D = 0
	j = D
	k = t
	l = 9
	n = C
	o = D
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	goto f
g:
	if r != 3 {
		d = B
		goto b
	}
	e = l0 + 80
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E == 8 {
		goto s
	}
	O = E
t:
	if O&255 == 4 {
		goto u
	}
	P = 3
	m.StepsLeft = b - 1
	ak = Fn696(m, e, c+4, P)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto v
	}
w:
	d = 0
	goto b
r:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	goto g
v:
	am = *(*int32)(unsafe.Add(a, _consts[37]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	j = an + 16
	k = e
	l = 7
	n = P
	o = 0
	goto c
s:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(F)+16))
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	if g == f {
		d = F
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ae&1 != 0 {
		goto x
	}
	K = g
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(h == f)
	if h == f {
		i = L
		goto e
	}
	if h != 0 {
		K = h
		goto y
	}
	i = L
e:
	N = i
z:
	if N != 0 {
		goto A
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	O = ai
	goto t
x:
	G = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if G == 0 {
		goto B
	}
	H = G + 1
	u = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = H - 1
	I = 0
	J = base.B2i32(v != I)
	if v == I {
		i = J
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+u)))
	if ag != f {
		H = v
		u = u + 4
		goto C
	}
	i = J
	goto e
B:
	N = 0
	goto z
A:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	d = ah
	goto b
u:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	goto w
j:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = ar
	goto k
l:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8696202, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
m:
	x = aq
	goto n
o:
	m.StepsLeft = b - 1
	ay = Fn4670(m, p)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = ay
	goto d
p:
	az = *(*float64)(unsafe.Add(a, uint32(p)))
	T = w
	U = az
	goto q
}
func Fn1497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var s, t, u, v, a, j, I, w, x, h, k, y, z, J, A, K int32
	var L, N, O, P, Q, d, B, l, e, f, n, o, p, g, C, q int32
	var i, D, R, E, S, F, G int32
	var r, H float64
	s = 0
	t = l0 + 16
	u = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	v = t + u
	a = t
	j = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(a) {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	w = I - 9
	if base.B2i32(23 < uint32(w))|base.B2i32(int32(1)<<(uint(w)%32)&8388639 == 0) != 0 {
		goto c
	}
	x = 1
	a = a + x
	j = j - x
	goto h
i:
	h = v
	k = j
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(a) {
		goto d
	}
	y = 1
	z = h - y
	J = int32(*(*uint8)(unsafe.Add(c, uint32(z))))
	A = J - 9
	if base.B2i32(23 < uint32(A))|base.B2i32(y<<(uint(A)%32)&8388639 == 0) != 0 {
		goto d
	}
	h = z
	k = k - 1
	goto j
c:
	goto i
k:
	if k < 2 {
		d = a
		goto a
	}
	if l1 != 2 {
		goto l
	}
	P = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if P != 48 {
		d = a
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	if Q|32 != 98 {
		d = a
		goto a
	}
	d = a + 2
a:
	B = 2147483647
	l = base.I32_div_s(B, l1)
	e = d
	f = 0
	n = 1
	o = s
	p = s
	r = float64(0)
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(h) {
		goto m
	}
	if 0 < p {
		goto n
	}
o:
	if o != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = f
	F = 4
q:
	*(*int32)(unsafe.Add(c, uint32(l2)+8)) = F
	m.StepsLeft = b
	return
d:
	goto k
l:
	if l1 != 8 {
		goto r
	}
	N = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if N != 48 {
		d = a
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	if O|32 != 111 {
		d = a
		goto a
	}
	d = a + 2
	goto a
r:
	if l1 != 16 {
		d = a
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if K != 48 {
		d = a
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	if L|32 != 120 {
		d = a
		goto a
	}
	d = a + 2
	goto a
e:
	G = 1
	e = e + G
	p = p + G
	goto b
m:
	g = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	C = g - 48
	if uint32(C&255) < 10 {
		q = C
		goto f
	}
	if uint32((g-65)&255) <= 25 {
		goto s
	}
	if 25 < uint32((g-97)&255) {
		goto e
	}
	q = g - 87
f:
	i = q & 255
	if l1 <= i {
		goto e
	}
	if n != 0 {
		goto t
	}
	H = r
u:
	E = 1
	e = e + E
	n = 0
	o = E
	r = base.F64_add(base.F64_mul(H, base.F64_convert_i32_u(l1)), base.F64_convert_i32_u(i))
	goto b
s:
	q = g - 55
	goto f
t:
	if (base.B2i32(f != l)|base.B2i32(uint32(l*l1^B) < uint32(i)))&base.B2i32(l <= f) == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8494346, 0)
	c = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	H = base.F64_convert_i32_u(f)
	goto u
v:
	D = 1
	e = e + D
	f = l1*f + i
	n = D
	o = 0
	goto b
g:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8588788, 0)
	c = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto g
	}
	goto o
p:
	*(*float64)(unsafe.Add(c, uint32(l2))) = r
	F = 5
	goto q
}
func Fn1532(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aq, c, L, N, ar, q, as, O, P, at, Q, r, R, au, av int32
	var S, aw, T, U, V, ax, s, t, u, v, ay, w, W, i, az, x int32
	var d, aA, e, G, X, Y, aB, H, y, Z, j, I, aa, ab, aC, aD int32
	var g, aE, k, J, z, ac, ad, ae, af, ag, ah, ai, l, A, B, aF int32
	var aG, aH, aI, aJ, aK, aL, f, aM, aN, aO, h, aP, n, K, C, aj int32
	var ak, al, am, an, ao, ap, o, D, E, aQ, aR, aS, aT, aU, aV, aW int32
	var p, aX, aY int32
	var aZ, a0 int64
	_, _ = aK, aV
	F = 0
	aq = m.G0
	c = aq - 1152
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L-3) <= 4294967293 {
		goto g
	}
	q = l0 + 48
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as != 6 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if Q != 0 {
		r = Q
		goto e
	}
	S = 0
i:
	if L == 1 {
		w = 0
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aw - 2 {
	case 0:
		goto j
	case 1:
		w = 1
		goto b
	default:
	}
	T = 2
	U = l0 - -64
	m.StepsLeft = b - 1
	V = Fn693(m, U, T)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if V != 2 {
		goto k
	}
	s = 9
	t = U
	u = 2
	v = T
d:
	m.StepsLeft = b - 1
	Fn672(m, s, u, 0, v, t)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	m.G0 = c + 1152
	m.StepsLeft = b
	return
b:
	W = 0
	m.StepsLeft = b - 1
	i = Fn3160(m, S+16, 8608286, 8, W, W)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -1167088121787636991
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = c + 128
	m.StepsLeft = b - 1
	d = Fn3126(m, i, x, 1024)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 < d {
		goto n
	}
	if 0 <= d {
		goto o
	}
	h = c + 4
	aP = m.G0
	n = aP - 16
	m.G0 = n
	K = *(*int32)(unsafe.Add(a, uint32(h)+20))
	C = 16711935
	aj = 8
	ak = 24
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = base.I32_rotr(K&C, aj) | base.I32_rotr(K, ak)&C
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = base.I32_rotr(al&C, aj) | base.I32_rotr(al, ak)&C
	am = 56
	an = int32(uint32(K)>>3) & 63
	if uint32(an) < uint32(am) {
		goto p
	}
	ao = 120
q:
	m.StepsLeft = b - 1
	Fn1528(m, h, 9385152, ao-an)
	a = m.M
	b = m.StepsLeft
	ap = 8
	m.StepsLeft = b - 1
	Fn1528(m, h, n+ap, ap)
	a = m.M
	b = m.StepsLeft
	o = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 20 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10581(m, h, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + 16
	m.StepsLeft = b - 1
	aV = Fn3120(m, i, 3)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	w = base.B2i32(V != 0)
	goto b
j:
	w = 0
	goto b
g:
	N = 1
	m.StepsLeft = b - 1
	Fn671(m, N, 2)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		s = N
		t = F
		u = F
		v = F
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	R = 16
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	av = Fn10596(m, r+R)
	a = m.M
	b = m.StepsLeft
	if au == av {
		S = r
		goto i
	}
	s = 9
	t = q
	u = 1
	v = R
	goto d
h:
	O = 1
	m.StepsLeft = b - 1
	P = Fn689(m, q, O)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if P != 0 {
		r = P
		goto e
	}
	s = 9
	t = q
	u = O
	v = 16
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
n:
	e = c + 4
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	X = 3
	Y = G + d<<(uint(X)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Y
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aB + base.B2i32(uint32(Y) < uint32(G)) + int32(uint32(d)>>29)
	H = int32(uint32(G)>>(uint(X)%32)) & 63
	y = 64 - H
	if uint32(d) < uint32(y) {
		goto u
	}
	Z = c + 32
	if y != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn1531(m, e, Z)
	a = m.M
	b = m.StepsLeft
	j = y
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(j+63) {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1531(m, e, x+j)
	a = m.M
	b = m.StepsLeft
	j = j - -64
	goto x
f:
	ab = d - I
	if ab != 0 {
		goto z
	}
A:
	goto m
u:
	I = 0
	aa = H
	goto f
v:
	base.MemoryCopy(m, H+Z, x, y)
	goto w
y:
	I = j
	aa = 0
	goto f
z:
	base.MemoryCopy(m, e+aa+28, x+I, ab)
	goto A
B:
	m.StepsLeft = b - 1
	p = Fn4958(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 171798691840
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	m.StepsLeft = b - 1
	Fn4487(m, p+16, c+96, 20)
	a = m.M
	b = m.StepsLeft
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(p+56))) = uint8(aY)
	goto c
o:
	m.StepsLeft = b - 1
	aC = Fn3128(m, i)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = c + 4
	aE = m.G0
	k = aE - 16
	m.G0 = k
	J = *(*int32)(unsafe.Add(a, uint32(g)+20))
	z = 16711935
	ac = 8
	ad = 24
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = base.I32_rotr(J&z, ac) | base.I32_rotr(J, ad)&z
	ae = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = base.I32_rotr(ae&z, ac) | base.I32_rotr(ae, ad)&z
	af = 56
	ag = int32(uint32(J)>>3) & 63
	if uint32(ag) < uint32(af) {
		goto C
	}
	ah = 120
D:
	m.StepsLeft = b - 1
	Fn1528(m, g, 9385152, ah-ag)
	a = m.M
	b = m.StepsLeft
	ai = 8
	m.StepsLeft = b - 1
	Fn1528(m, g, k+ai, ai)
	a = m.M
	b = m.StepsLeft
	l = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 20 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn10581(m, g, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = k + 16
	m.StepsLeft = b - 1
	aK = Fn3120(m, i, 3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aC == 0 {
		goto t
	}
	if w == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	f = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aO
	goto c
C:
	ah = af
	goto D
F:
	A = c + 96 + l
	B = g + l
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aF)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	aI = int32(uint32(aH) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(A+2))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*uint8)(unsafe.Add(a, uint32(A+3))) = uint8(aJ)
	l = l + 4
	goto E
p:
	ao = am
	goto q
s:
	D = c + 96 + o
	E = h + o
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	aT = int32(uint32(aS) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(D+2))) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*uint8)(unsafe.Add(a, uint32(D+3))) = uint8(aU)
	o = o + 4
	goto r
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ai, c, s, aj, t, ak, al, J, K, am, u, v, an, ao, L int32
	var N, ap, w, x, y, aq, ar, O, as, at, z, au, av, P, Q, R int32
	var aw, ax, i, j, k, S, T, U, A, B, l, n, V, W, X, o int32
	var C, Y, e, ay, D, p, E, F, az, f, g, Z, aA, aB, q, h int32
	var aa, aC, aD, aE, ab, r, aF, ac, ad, G, H, I, ae, af, ag, ah int32
	var aG int32
	d = 0
	ai = m.G0
	c = ai - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-5) <= 4294967292 {
		goto j
	}
	t = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 6 {
		goto k
	}
	J = 1
	m.StepsLeft = b - 1
	K = Fn689(m, t, J)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if K == 0 {
		ac = t
		ad = J
		goto e
	}
	u = K
l:
	v = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an == 6 {
		goto m
	}
	L = 2
	m.StepsLeft = b - 1
	N = Fn689(m, v, L)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if N == 0 {
		ac = v
		ad = L
		goto e
	}
	w = N
n:
	x = 1
	if s == 2 {
		i = x
		goto b
	}
	y = l0 + 80
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aq == 4 {
		goto o
	}
	O = 3
	m.StepsLeft = b - 1
	as = Fn696(m, y, c+12, O)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto f
	}
	G = y
	H = O
	I = 0
g:
	ae = G
	af = H
	ag = I
	ah = 9
p:
	m.StepsLeft = b - 1
	Fn672(m, ah, af, 0, ag, ae)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		ae = d
		af = d
		ag = d
		ah = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
e:
	G = ac
	H = ad
	I = 4
	goto g
k:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	u = al
	goto l
m:
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ao
	goto n
b:
	j = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k < 0 {
		goto q
	}
	if uint32(k) <= uint32(j) {
		B = k
		goto r
	}
	A = j
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	B = A
r:
	l = j - B
	if i != 0 {
		o = l
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n < 0 {
		goto t
	}
	if uint32(n) <= uint32(l) {
		C = n
		goto u
	}
	o = l
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	C = o
u:
	if C == 0 {
		goto v
	}
	Y = 16
	e = w + Y
	ay = *(*int32)(unsafe.Add(a, uint32(w)+12))
	D = e + ay
	p = B + u + Y
	E = p + C
	if l2 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aF = Fn1597(m, p, e, E, D, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	goto d
f:
	if s != 4 {
		i = x
		goto b
	}
	z = l0 + 96
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch au - 1 {
	case 0:
		P = 0
		Q = x
		goto i
	default:
	case 3:
		goto x
	}
	R = 4
	m.StepsLeft = b - 1
	aw = Fn696(m, z, c+8, R)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		G = z
		H = R
		I = 1
		goto g
	}
	i = 0
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	i = Q
	goto b
x:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	P = av
	Q = 0
	goto i
q:
	S = k + j
	T = 0
	if T < S {
		goto y
	}
	U = T
z:
	A = U
	goto s
y:
	U = S
	goto z
t:
	V = n + l
	W = 0
	if W < V {
		goto A
	}
	X = W
B:
	o = X
	goto h
A:
	X = V
	goto B
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto d
w:
	F = 1
	az = m.G0
	f = az - 256
	m.G0 = f
	if D-e == F {
		goto C
	}
	base.MemoryFill(m, f, int32(0), int32(256))
	q = e
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) <= uint32(q) {
		goto E
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(f+aE))) = uint8(ab)
	q = q + ab
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto d
c:
	m.G0 = f + 256
	goto F
C:
	g = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = p + g
	if uint32(E) <= uint32(Z) {
		r = g
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F == base.B2i32(aA != aB) {
		r = g
		goto c
	}
	g = g + 1
	goto G
E:
	h = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = p + h
	if uint32(E) <= uint32(aa) {
		r = h
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f+aC))))
	if aD != F {
		r = h
		goto c
	}
	h = h + 1
	goto H
}
func Fn1660(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, d, r, s, L, j, N, O, t, u, P, k, l, Q, v int32
	var w, R, S, x, y, z, A, B, C, D, T, U, n, V, E, W int32
	var o, p, X, F, Y, q, Z, aa, G, f, g, c, H, ab, ac, I int32
	var ad, ae, af, ag, ah, e, h, ai, J, aj int32
	i = 0
	K = m.G0
	d = K - 1296
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = i
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-3) <= 4294967293 {
		goto h
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto i
	}
	t = 1
	m.StepsLeft = b - 1
	u = Fn689(m, j, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u != 0 {
		k = u
		goto d
	}
	x = j
	y = t
	z = 4
j:
	A = 9
	B = x
	C = y
	D = z
k:
	m.StepsLeft = b - 1
	Fn672(m, A, C, 0, D, B)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	m.G0 = d + 1296
	m.StepsLeft = b
	return
e:
	base.MemoryFill(m, d+272, int32(0), int32(1024))
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = W
	p = k + 16
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto m
	}
	if uint32(E) <= 2 {
		goto n
	}
o:
	G = 0
	f = G
	g = d + 272
	c = G
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if f == 256 {
		goto q
	}
	switch H {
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
	default:
		e = c
	}
b:
	f = f + 1
	g = g + 4
	c = e
	goto p
f:
	if uint32(n) < 5 {
		E = n
		goto e
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8691772, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
w:
	U = *(*int32)(unsafe.Add(a, uint32(d)+268))
	n = U
	goto f
h:
	s = 1
	m.StepsLeft = b - 1
	Fn671(m, s, 2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		A = s
		B = i
		C = i
		D = i
		goto k
	}
a:
	m.StepsLeft = b
	return
d:
	if r == 1 {
		E = 0
		goto e
	}
	l = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 4 {
		goto x
	}
	w = 2
	m.StepsLeft = b - 1
	R = Fn696(m, l, d+268, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto w
	}
	x = l
	y = w
	z = 0
	goto j
i:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	k = O
	goto d
x:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = v
	n = v
	goto f
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = d + 272 + X<<2
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + q
	o = o - q
	p = p + q
	goto l
n:
	m.StepsLeft = b - 1
	Z = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto o
q:
	if 1 < uint32(H-3) {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	J = h + 16
	if c != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(J+c))) = uint8(aj)
	goto c
g:
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(f)
	e = c + 1
	goto b
v:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah != 0 {
		e = c
		goto b
	}
	goto g
u:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if ag == 0 {
		e = c
		goto b
	}
	goto g
t:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae != 0 {
		e = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn729(m, l1, f, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = c
	goto b
s:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I == 0 {
		e = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn729(m, l1, f, I)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = c
	goto b
r:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn729(m, l1, f, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = c
	goto b
y:
	base.MemoryCopy(m, J, d, c)
	goto z
}
func Fn1764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, A, b, o, B, C, D, E, F, p, G, g, q, H, I, d int32
	var J, r, K, L, h, s, t, u, i, j, k, l, n, N, v, O int32
	var P, w, Q, x, R, f, S, T, U, V, W, X, y, Y int32
	var z, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	_, _, _ = B, C, D
	e = 0
	z = 0
	A = m.G0
	b = A - 96
	m.G0 = b
	o = 48
	base.MemoryCopy(m, b+o, int32(12711528), o)
	B = 12711576
	Z = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = z
	C = 12711584
	aa = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[39])) = z
	D = 12711592
	E = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = e
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if F != 2 {
		goto e
	}
	q = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 10 {
		goto f
	}
	d = q
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 7 {
		goto h
	}
	r = l0 - -64
	m.StepsLeft = c - 1
	K = Fn707(m, r, 12711528, 12711576, b+8)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 0 {
		goto j
	}
	s = 12
k:
	t = 2
	if h != 0 {
		goto l
	}
	u = 9
m:
	i = s
	j = t
	k = r
	l = h
	n = u
b:
	m.StepsLeft = c - 1
	Fn672(m, n, j, l, i, k)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 48
	base.MemoryCopy(m, int32(12711528), b+v, v)
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[40])) = O
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[39])) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[38])) = ac
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return
i:
	m.StepsLeft = c - 1
	Fn708(m, 12711576)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if Q == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	f = Fn4533(m, w)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(T) <= 1 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn4590(m, f, l2, l3)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	m.StepsLeft = c - 1
	Fn4647(m, b+8)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 48
	base.MemoryCopy(m, int32(12711528), b+y, y)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[40])) = Y
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[39])) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[38])) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
e:
	p = 2
	m.StepsLeft = c - 1
	Fn671(m, p, p)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		g = 0
		i = g
		j = g
		k = g
		l = e
		n = 1
		goto b
	}
a:
	m.StepsLeft = c
	return
f:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	d = I + 8
	goto g
h:
	i = 6
	j = 1
	k = d
	l = e
	n = 9
	goto b
j:
	s = 0
	goto k
l:
	u = t
	goto m
n:
	x = 48
	base.MemoryCopy(m, int32(12711528), b+x, x)
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[40])) = R
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[39])) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[38])) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
o:
	m.StepsLeft = c - 1
	Fn4588(m, f, 152, l2, l3)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1821(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, aD, c, V, aE, W, aF, X, aG, Y, Z, aa, ab, aH, aI, aJ int32
	var C, aK, aL, aM, j, D, E, ac, aN, k, ad, l, r, aO, aP, aQ int32
	var ae, aR, af, aS, ag, ah, s, aT, aU, n, aV, aW, aX, aY, aZ, e int32
	var d, F, G, a0, t, ai, o, a1, H, I, aj, ak, f, u, a2, a3 int32
	var al, g, v, a4, a5, a6, am, a7, an, a8, ao, ap, w, a9, ba, J int32
	var aq, bb, bc, K, L, bd, ar, N, as, x, y, be, at, bf, bg, au int32
	var O, av, P, aw, z, ax, p, Q, R, bh, A, ay, q, bi, S, T int32
	var az, aA, h, B, bj, bk, aB, i, bl, bm, bn, bo, bp, bq, aC, br int32
	_, _, _, _ = aX, bb, bm, bo
	U = 0
	aD = m.G0
	c = aD - 32
	m.G0 = c
	V = 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aE != V {
		goto o
	}
	X = l0 + 48
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aG == 7 {
		goto p
	}
	Y = 9
	Z = 1
	aa = X
	ab = 6
q:
	m.StepsLeft = b - 1
	Fn672(m, Y, Z, 0, ab, aa)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
r:
	m.G0 = c + 32
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	aI = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	C = *(*int32)(unsafe.Add(a, uint32(X)))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(C)+20))
	j = aL
	D = aM
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto r
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if E == 0 {
		goto b
	}
	if E == 10 {
		goto t
	}
	k = j
	ad = E
u:
	switch ad&255 - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn10345(m, aC, 2, 8589740, aC)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
b:
	j = j + (aK<<1&8 ^ 24)
	D = D - 1
	goto s
o:
	W = 1
	m.StepsLeft = b - 1
	Fn671(m, W, W)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		Y = V
		Z = U
		aa = U
		ab = 0
		goto q
	}
a:
	m.StepsLeft = b
	return
w:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < F {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F <= 47 {
		goto x
	}
y:
	t = d + 16
	ai = c + 8
	o = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	H = base.B2i32(a1 == 45)
	I = int32(*(*int8)(unsafe.Add(a, uint32(t+H))))
	if base.B2i32(I == 48)&base.B2i32(2 <= uint32(G)) != 0 {
		g = o
		goto c
	}
	aj = G - H
	ak = 10
	if base.B2i32(ak < aj)|base.B2i32(aj == ak)&base.B2i32(51 <= I) != 0 {
		g = o
		goto c
	}
	f = I - 48
	u = H + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	if G == u {
		goto A
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	al = (a3 - 48) & 255
	if 9 < uint32(al) {
		g = o
		goto c
	}
	f = f*10 + al
	u = u + 1
	goto z
v:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aO&4 != 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = af + (aS|r)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto g
	}
	s = ah + af
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if r == aT {
		goto D
	}
E:
	ag = s + 12
	goto C
t:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	k = ac + 8
	ad = aN
	goto u
F:
	if n == 0 {
		goto G
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + 1
	goto b
h:
	goto F
g:
	n = 0
	goto h
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aP) <= uint32(r) {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = aQ + r<<4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aR != 0 {
		n = ae
		goto h
	}
	goto g
D:
	aU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aU == 0 {
		n = s
		goto h
	}
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	aX = Fn4550(m, aV, aW, c+8)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
k:
	if z == 0 {
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bq + 1
	goto b
e:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq == 0 {
		goto I
	}
	K = aq
J:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(L+(bd|K)<<2)))
	if ar == -1 {
		goto l
	}
	N = ar + L
	as = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if as == d {
		P = N
		goto m
	}
	x = N
	y = as
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(be != K) != 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if at != bf {
		goto n
	}
	m.StepsLeft = b - 1
	bg = Fn10583(m, y+16, d+16, at)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		P = x
		goto m
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if au == -1 {
		goto l
	}
	O = au + L
	av = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if av != d {
		x = O
		y = av
		goto K
	}
	P = O
m:
	aw = P
L:
	z = aw
	goto k
x:
	if F != 45 {
		goto e
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((a0-58)&255) < 246 {
		goto e
	}
	goto y
M:
	if g == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a4&4 != 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = an + (a8|v)<<2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		goto i
	}
	w = ap + an
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if v == a9 {
		goto P
	}
Q:
	ao = w + 12
	goto O
c:
	goto M
A:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a2 == 45 {
		goto R
	}
	if f < 0 {
		g = o
		goto c
	}
S:
	g = 1
	goto c
R:
	if f-1 < 0 {
		g = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0 - f
	goto S
T:
	z = J
	goto k
j:
	goto T
i:
	J = 0
	goto j
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(a5) <= uint32(v) {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = a6 + v<<4
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if a7 != 0 {
		J = am
		goto j
	}
	goto i
P:
	ba = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ba == 0 {
		J = w
		goto j
	}
	goto Q
I:
	m.StepsLeft = b - 1
	bb = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = bc
	goto J
l:
	aw = 0
	goto L
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if 57 < Q {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Q <= 47 {
		goto U
	}
V:
	A = p + 16
	ay = c + 28
	q = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	S = base.B2i32(bi == 45)
	T = int32(*(*int8)(unsafe.Add(a, uint32(A+S))))
	if base.B2i32(T == 48)&base.B2i32(2 <= uint32(R)) != 0 {
		i = q
		goto d
	}
	az = R - S
	aA = 10
	if base.B2i32(aA < az)|base.B2i32(az == aA)&base.B2i32(51 <= T) != 0 {
		i = q
		goto d
	}
	h = T - 48
	B = S + 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = h
	if R == B {
		goto X
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A+B))))
	aB = (bk - 48) & 255
	if 9 < uint32(aB) {
		i = q
		goto d
	}
	h = h*10 + aB
	B = B + 1
	goto W
f:
	m.StepsLeft = b - 1
	bo = Fn4539(m, ax, p, c+8)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
U:
	if Q != 45 {
		goto f
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if uint32((bh-58)&255) < 246 {
		goto f
	}
	goto V
Y:
	if i == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bm = Fn4550(m, ax, bl, c+8)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
d:
	goto Y
X:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bj == 45 {
		goto Z
	}
	if h < 0 {
		i = q
		goto d
	}
aa:
	i = 1
	goto d
Z:
	if h-1 < 0 {
		i = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0 - h
	goto aa
}
func Fn1874(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, c, s, F, t, u, G, v, H, I, h, w, x, y, i int32
	var j, k, l, n, J, K, o, L, z, N, f, O, P, Q, R, g int32
	var p, A, S, T, U, V, W, X, B, d, C, Y, Z, q, r, aa int32
	var D, ab int32
	var ac, ad, ae int64
	_ = V
	e = 0
	E = m.G0
	c = E - 112
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	if s&-2 != 2 {
		goto f
	}
	u = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 7 {
		goto g
	}
	v = l0 - -64
	m.StepsLeft = b - 1
	H = Fn707(m, v, c+32, c+12, c+80)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if h != 0 {
		goto i
	}
	w = 12
j:
	x = 2
	if h != 0 {
		goto k
	}
	y = 9
l:
	i = w
	j = v
	k = x
	l = h
	n = y
d:
	m.StepsLeft = b - 1
	Fn672(m, n, k, l, i, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn708(m, c+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s != 2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
e:
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if O == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c + 80
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = Q
	p = R
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto c
	}
	A = g + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = T
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ad
	m.StepsLeft = b - 1
	V = Fn3203(m, c+32, c+12)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+80)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if B == 0 {
		goto o
	}
	if B != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C - 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if D&65280 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ab + 1
b:
	g = g + (P<<1&8 ^ 24)
	p = p - 1
	goto n
f:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		t = 0
		i = t
		j = e
		k = t
		l = e
		n = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	i = 6
	j = u
	k = 1
	l = e
	n = 9
	goto d
i:
	w = 0
	goto j
k:
	y = x
	goto l
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if z&65280 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
p:
	ae = *(*int64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
	m.StepsLeft = b - 1
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1908(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, F, d, r, s, G, H, t, u, v, I, w, l, x, J, k int32
	var K, L, n, N, O, e, P, Q, y, R, o, S, c, f, T, U int32
	var V, h, W, X, g, Y, z, A, B, C, Z, aa, p, ab, i, ac int32
	var D, ad, ae, af, j, ag, ah, E, ai int32
	_ = ae
	q = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-3) <= 4294967293 {
		goto g
	}
	if r == 1 {
		k = q
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch H - 2 {
	case 0:
		goto h
	case 1:
		k = 1
		goto c
	default:
	}
	t = 2
	u = l0 - -64
	m.StepsLeft = b - 1
	v = Fn693(m, u, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if v != 2 {
		goto i
	}
	w = 9
	l = t
	x = u
j:
	m.StepsLeft = b - 1
	Fn672(m, w, l, 0, l, x)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	K = Fn1907(m, l0+48, 1, d+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K == -1 {
		goto m
	}
	if k != 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	ae = Fn1306(m, e+16, ad)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ag&64 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	E = ah - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
i:
	k = base.B2i32(v != 0)
	goto c
h:
	k = 0
	goto c
g:
	s = 1
	m.StepsLeft = b - 1
	Fn671(m, s, 2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		w = s
		l = q
		x = 0
		goto j
	}
b:
	m.StepsLeft = b
	return
k:
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(n+N)+16)) = uint8(O)
	goto l
m:
	if e == 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if P&64 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
n:
	if e != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[42]))
	i = ab
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ac&64 != 0 {
		goto p
	}
	D = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto a
o:
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(e+S)+16)) = uint8(o)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c == o {
		i = o
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(T) <= uint32(f) {
		goto r
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn4983(m, c, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X & -513
	p = h
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	i = p
	goto d
r:
	i = c
	goto d
e:
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(f) < uint32(z) {
		goto s
	}
	A = z
t:
	B = A + 1
	if B != 0 {
		goto u
	}
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		p = g
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa - 1
	p = g
	goto f
s:
	A = f
	goto t
u:
	C = 16
	base.MemoryCopy(m, g+C, c+C, B)
	goto v
p:
	D = 6
	goto q
}
func Fn2300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, A, B, C, D, E, f, F, G, r, H, I, J, s, K int32
	var L, N, O, P, Q, n, R, S, T, U, V, W, h, X, t, Y int32
	var u, Z, aa, v, ab, ac, w, o, g, i, ad, ae, c, af, ag, j int32
	var ah, ai, aj, ak, al, am, p, x, an, ao, y, ap, aq, ar, k, as int32
	var at, l, au, d int32
	var av, aw, ax, z int64
	q = 0
	if base.B2i32(l0 == q)|base.B2i32(l1 == q) != 0 {
		l = 2
		goto c
	}
	e = 0
	A = *(*int32)(unsafe.Add(a, _consts[43]))
	if A == e {
		f = e
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	if B == 0 {
		f = e
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[45]))
	if C == 0 {
		f = e
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	if D == 0 {
		f = e
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[47]))
	f = base.B2i32(E != 0)
d:
	if f != 1 {
		l = 10
		goto c
	}
	if l0 != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	F = Fn2203(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		l = 3
		goto c
	}
	r = 8
	m.StepsLeft = b - 1
	H = Fn2203(m, l0+r, l1+r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto k
	}
	s = 16
	m.StepsLeft = b - 1
	K = Fn2203(m, l0+s, l1+s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if O == 0 {
		goto m
	}
	P = 9406752
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	n = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, P, 4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if n == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(n))) = T
n:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if U == 0 {
		goto o
	}
	V = 9406752
	W = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	h = m.T0[W].(func(*base.Module, int32, int32) int32)(m, V, 16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	if h == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	av = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aw
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Y != 0 {
		goto q
	}
	u = 32
	m.StepsLeft = b - 1
	Z = Fn2203(m, l0+u, l1+u)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto g
	}
f:
	m.StepsLeft = b - 1
	Fn2277(m, l0, 7)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = 3
b:
	m.StepsLeft = b
	return base.B2i32(d == 0)
c:
	d = l
	goto b
i:
	base.MemoryFill(m, l0, int32(0), int32(84))
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn2277(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = 3
	goto b
l:
	m.StepsLeft = b - 1
	Fn2277(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = 3
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto p
g:
	v = 40
	m.StepsLeft = b - 1
	ab = Fn2203(m, l0+v, l1+v)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if w == 0 {
		goto r
	}
	o = 0
	g = 71
	i = w
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		p = g
		goto h
	}
	ad = 9406752
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	c = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, ad, 16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		k = g
		goto e
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ag == 0 {
		goto t
	}
	j = g
u:
	m.StepsLeft = b - 1
	ah = Fn2203(m, c, i)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto v
	}
	if o != 0 {
		goto w
	}
x:
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	o = c
	g = j
	i = am
	goto s
q:
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ax
	goto g
y:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = at
	l = 0
	goto c
e:
	m.StepsLeft = b - 1
	Fn2277(m, l0, k)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = 3
	goto b
h:
	x = 56
	m.StepsLeft = b - 1
	an = Fn2203(m, l0+x, l1+x)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		k = p
		goto e
	}
	y = -64
	m.StepsLeft = b - 1
	ap = Fn2203(m, l0-y, l1-y)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn2277(m, l0, p|16)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 3
	goto b
r:
	p = 71
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	j = g | 8
	goto u
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aj == c {
		k = j
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int32))(m, 9406752, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = j
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	goto x
}
func Fn2367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var B, d, b, n, o, C, D, E, f, p, F, G, q, H, I, J int32
	var g, h, K, L, r, N, s, t, O, u, P, Q, R, i, e, S int32
	var T, v, U, j, k, V, w, W, X, x, Y, Z, y, aa, l, z int32
	var ab, ac, ad, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = B
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(d) {
		A = 0
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(b) <= 127 {
		goto e
	}
	if uint32(b) <= 2047 {
		goto f
	}
	if uint32(b) <= 65535 {
		goto g
	}
	if uint32(b) <= 1114111 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aa) < uint32(l+z) {
		goto j
	}
	if l != 0 {
		goto k
	}
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
a:
	d = d + 4
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = c
	return A
m:
	A = 15
	goto c
b:
	goto m
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = n + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(C) < uint32(o) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(D+n))) = uint8(b)
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(E) < uint32(f+2) {
		goto b
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + p
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(F+f))) = uint8(G)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + p
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(q+H))) = uint8(I)
	goto a
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(J) < uint32(g+3) {
		goto b
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + h
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(K+g))) = uint8(L)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + h
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 63
	t = 128
	O = int32(uint32(b)>>6)&s | t
	*(*uint8)(unsafe.Add(a, uint32(r+N))) = uint8(O)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + h
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = b&s | t
	*(*uint8)(unsafe.Add(a, uint32(u+P))) = uint8(Q)
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(R) < uint32(i+4) {
		goto b
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + e
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(S+i))) = uint8(T)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + e
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 63
	k = 128
	V = int32(uint32(b)>>12)&j | k
	*(*uint8)(unsafe.Add(a, uint32(v+U))) = uint8(V)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = int32(uint32(b)>>6)&j | k
	*(*uint8)(unsafe.Add(a, uint32(w+W))) = uint8(X)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + e
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = b&j | k
	*(*uint8)(unsafe.Add(a, uint32(x+Y))) = uint8(Z)
	goto a
i:
	m.StepsLeft = c
	return 1
j:
	m.StepsLeft = c
	return 15
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ab+z, y, l)
	goto l
}
func Fn2506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, i, l, u, v, ab, ac, J, ad, K, ae, af, ag, L, ah, f int32
	var N, O, w, n, x, y, g, P, z, ai, o, A, p, Q, B, C int32
	var aj, R, S, D, q, T, E, ak, U, al, V, d, W, j, h, k int32
	var am, c, r, s, an, X, Y, Z, t, aa, F, G, ao, H, I int32
	e = l0 + 40
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	f = ah
k:
	if 0 <= base.I32_extend8_s(f) {
		goto l
	}
	N = f & 255
	if N == 128 {
		goto m
	}
	if N == 255 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O != l2 {
		w = O
		n = f
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	m.StepsLeft = b
	return 3145727
c:
	m.StepsLeft = b
	return I
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	V = 255
	d = al + (T&V*12600 + D&V*1260 + E*10) - 1687218
	W = 0
	if base.B2i32(uint32(d-39419) < 149581)|base.B2i32(1237575 < uint32(d)) != 0 {
		H = 2097151
		goto e
	}
	if d == 7457 {
		H = 59335
		goto e
	}
	j = 207
	h = W
	k = W
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(k) {
		goto o
	}
	c = int32(uint32(j-k)>>1) + k
	r = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[48])))
	if uint32(r) < uint32(d) {
		goto p
	}
	if uint32(d) < uint32(r) {
		goto q
	}
	X = c
	Y = r
r:
	F = Y
	G = X
f:
	ao = *(*int32)(unsafe.Add(a, uint32(G<<3)+uint32(_consts[49])))
	H = ao + d - F
e:
	I = H
	goto c
b:
	m.StepsLeft = b
	return 2097151
g:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 245 < uint32((ak-58)&255) {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(D)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(U)
	goto b
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(S)
	m.StepsLeft = b
	return 3145727
i:
	Q = 1
	B = p + Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((C+Q)&255) <= 129 {
		goto s
	}
	if l2 != B {
		D = o
		q = B
		T = A
		E = C
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(C)
	R = o
	S = A
	goto h
d:
	x = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	g = base.I32_extend8_s(y)
	if uint32((y-58)&255) <= 245 {
		goto t
	}
	if l2 != x {
		o = g
		A = n
		p = x
		goto i
	}
	R = g
	S = n
	goto h
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if u != 0 {
		goto u
	}
	if l != 0 {
		goto v
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(K)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ae == K {
		goto w
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ag)
	f = i
	goto k
u:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(v)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ab != v {
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
		m.StepsLeft = b
		return l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = l
	q = ac
	T = i
	E = u
	goto g
v:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(J)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(J)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = l
	A = i
	p = ad
	goto i
w:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = af
	n = i
	goto d
l:
	m.StepsLeft = b
	return f & 255
m:
	m.StepsLeft = b
	return 8364
t:
	if base.B2i32(62 < uint32((g+-64)&255))&base.B2i32(-1 <= g) == 0 {
		goto x
	}
y:
	if g < 0 {
		I = 2097151
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai - 1
	m.StepsLeft = b
	return 2097151
x:
	if uint32(g) < 127 {
		goto z
	}
	P = -260
A:
	z = *(*int32)(unsafe.Add(a, uint32(n&255*760+P+y<<2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	if z != 2097151 {
		I = z
		goto c
	}
	goto y
z:
	P = -256
	goto A
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(o)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aj)
	goto b
q:
	Z = 0
	t = c - 1
	if t == Z {
		j = Z
		h = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[48])))
	if uint32(d) < uint32(aa) {
		j = t
		h = c
		goto a
	}
	F = aa
	G = t
	goto f
o:
	am = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[48])))
	X = h
	Y = am
	goto r
p:
	s = c + 1
	if uint32(j) <= uint32(s) {
		h = c
		k = s
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[48])))
	if uint32(an) <= uint32(d) {
		h = c
		k = s
		goto a
	}
	F = r
	G = c
	goto f
}
func Fn2716(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Q, c, o, R, p, S, T, q, r, s, t, U, d, u, V int32
	var W, X, Y, Z, aa, v, ab, ac, e, ad, ae, af, w, ag, ah, j int32
	var ai, aj, ak, x, al, y, am, z, A, h, an, ao, f, ap, aq, ar int32
	var B, as, at, C, au, av, aw, D, ax, ay, k, az, aA, aB, E, aC int32
	var aD, F, aE, G, aF, aG, H, aH, aI, aJ, aK, I, aL, aM, l, aN int32
	var aO, aP, J, aQ, K, aR, L, N, i, aS, aT, g, aU, aV, aW, O int32
	var aX, aY, aZ, a0, a1, a2, P, a3, a4 int32
	_, _, _, _, _, _, _, _ = ab, ag, as, ax, aC, aL, aX, a3
	n = 0
	Q = m.G0
	c = Q - 144
	m.G0 = c
	o = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != o {
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 7 {
		goto i
	}
	q = 9
	r = l0 + 48
	s = 6
	t = 1
j:
	m.StepsLeft = b - 1
	Fn672(m, q, t, 0, s, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = d - 4
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if V != 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ad != 2 {
		goto l
	}
	j = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ai&4 != 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = y + (am|j)<<2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == -1 {
		goto c
	}
	h = A + y
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if j == an {
		goto o
	}
p:
	z = h + 12
	goto n
h:
	p = 1
	m.StepsLeft = b - 1
	Fn671(m, p, p)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		q = o
		r = n
		s = n
		t = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = X
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8622399, c+128)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aa
	v = 0
	m.StepsLeft = b - 1
	ab = Fn527(m, v, v, 8425940, c+112)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = af
	w = 0
	m.StepsLeft = b - 1
	ag = Fn527(m, w, w, 8425940, c+96)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
q:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if au != 1 {
		goto r
	}
	m.StepsLeft = b - 1
	k = Fn4501(m, C, 8516021, 3)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto s
	}
t:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	E = 0
	m.StepsLeft = b - 1
	aC = Fn527(m, E, E, 8425940, c+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
u:
	if f != 0 {
		goto v
	}
w:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	B = 0
	m.StepsLeft = b - 1
	as = Fn527(m, B, B, 8425940, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
d:
	goto u
c:
	f = 0
	goto d
m:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aj) <= uint32(j) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = ak + 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if al != 0 {
		f = x
		goto d
	}
	goto c
o:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ao == 0 {
		f = h
		goto d
	}
	goto p
v:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ap == 7 {
		goto q
	}
	goto w
r:
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aw
	D = 0
	m.StepsLeft = b - 1
	ax = Fn527(m, D, D, 8425940, c+80)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
x:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = 0
	aF = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.StepsLeft = b - 1
	H = m.T0[aG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, F+16, aE, G, G, 1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	if H == 0 {
		goto y
	}
	l = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aN&4 != 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = K + (aR|l)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == -1 {
		goto e
	}
	i = N + K
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if l == aS {
		goto B
	}
C:
	L = i + 12
	goto A
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if az == 6 {
		goto x
	}
	goto t
y:
	aI = *(*int32)(unsafe.Add(a, _consts[51]))
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aK
	I = 0
	m.StepsLeft = b - 1
	aL = Fn527(m, I, I, 8425940, c+32)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	if a0 == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a2
	P = 0
	m.StepsLeft = b - 1
	a3 = Fn527(m, P, P, 8425940, c - -64)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
E:
	if g != 0 {
		goto F
	}
g:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aW
	O = 0
	m.StepsLeft = b - 1
	aX = Fn527(m, O, O, 8425940, c+48)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
f:
	goto E
e:
	g = 0
	goto f
z:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aO) <= uint32(l) {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = aP + 16
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if aQ != 0 {
		g = J
		goto f
	}
	goto e
B:
	aT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aT == 0 {
		g = i
		goto f
	}
	goto C
F:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aU == 7 {
		goto D
	}
	goto g
	goto g
}
func Fn2842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, O, f, r, d, i, s, l, c, t, e, P, Q, h, R, S int32
	var g, T, U, u, v, V, W, j, n, w, x, y, z, A, B, X int32
	var Y, C, D, E, o, Z, F, G, aa, H, I, p, J, K, ab, ac int32
	var q, ad, L, N int32
	k = l5
	O = m.G0
	f = O - 32
	m.G0 = f
	if uint32(l4) < uint32(l7) {
		goto g
	}
	r = l7
h:
	if l9 != 0 {
		goto i
	}
	d = l7
j:
	if uint32(d) < uint32(l3) {
		goto k
	}
	i = d
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(i) <= uint32(2147483646-s) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8523044, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = p + 1
	if K != 0 {
		goto n
	}
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + p
	if l6 != 0 {
		goto c
	}
	q = J
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + N
	*(*uint8)(unsafe.Add(a, uint32(ad+L)+16)) = uint8(k)
	q = q - N
	goto p
d:
	if uint32(d) < uint32(l3) {
		goto q
	}
	E = l3
r:
	o = E - l3
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = C
	I = aa
	p = D
	J = -1
	goto b
u:
	C = l2
	D = d
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8523044, f+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = l4
	goto h
i:
	d = r
	goto j
k:
	i = l3
	goto l
m:
	l = i + s + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l) <= uint32(t) {
		goto w
	}
	e = t
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(l) {
		goto y
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn4983(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S & -513
	j = h
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	n = j
z:
	if l6 == 0 {
		goto A
	}
	y = 0
	if base.B2i32(l8|base.B2i32(l10 != y) == y)|base.B2i32(k != 48) != 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	if l8 != 0 {
		goto B
	}
	A = 43
C:
	*(*uint8)(unsafe.Add(a, uint32(n+z)+16)) = uint8(A)
	B = 1
	C = l2 + B
	D = d - B
	goto d
w:
	n = c
	goto z
y:
	if e < 0 {
		goto v
	}
	e = e << 1
	goto x
e:
	m.StepsLeft = b - 1
	g = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = U + 1
	if u != 0 {
		goto D
	}
E:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		j = g
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = W - 1
	j = g
	goto f
a:
	m.StepsLeft = b
	return
D:
	v = 16
	base.MemoryCopy(m, g+v, c+v, u)
	goto E
A:
	w = l3 - d
	if uint32(w) <= uint32(l3) {
		goto F
	}
	x = 0
G:
	H = l2
	I = n
	p = d
	J = x
	goto b
F:
	x = w
	goto G
B:
	A = 45
	goto C
q:
	E = d
	goto r
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + G
	*(*uint8)(unsafe.Add(a, uint32(Z+F)+16)) = uint8(k)
	o = o + G
	goto s
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, I+ab+16, H, K)
	goto o
c:
	m.G0 = f + 32
	m.StepsLeft = b
	return
}
func Fn2869(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, S, c, T, q, U, d, V, r, s, W, t, e, u, X, Y int32
	var v, f, Z, w, x, aa, ab, n, ac, o, ad, y, z, A, g, h int32
	var i, j, ae, af, ag, B, C, ah, ai, D, aj, ak, al, am, an, E int32
	var ao, ap, aq, ar, as, at, k, F, G, H, I, p, au, av, aw, J int32
	var K, L, N, O, P, Q, R, ax, ay, az, aA int32
	l = 0
	S = m.G0
	c = S - 8208
	m.G0 = c
	T = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if T != 2 {
		goto f
	}
	d = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V != 6 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	if t != 0 {
		e = t
		goto d
	}
	v = 0
h:
	f = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Z != 6 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(b, uint32(f)))
	n = ab
j:
	ac = *(*int32)(unsafe.Add(b, uint32(n)+12))
	o = n + 16
	m.StepsLeft = a - 1
	ad = Fn10596(m, o)
	b = m.M
	a = m.StepsLeft
	if ac == ad {
		goto k
	}
	y = f
	z = 2
	A = 9
l:
	g = A
	h = y
	i = z
	j = 16
c:
	m.StepsLeft = a - 1
	Fn672(m, g, i, 0, j, h)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c + 8208
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	af = Fn1421(m, o, c+4112)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto m
	}
n:
	D = 0
	m.StepsLeft = a - 1
	Fn10345(m, D, 2, 8392282, D)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
f:
	q = 2
	m.StepsLeft = a - 1
	Fn671(m, q, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		g = 1
		h = l
		i = l
		j = l
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	u = 16
	X = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	Y = Fn10596(m, e+u)
	b = m.M
	a = m.StepsLeft
	if X == Y {
		v = e
		goto h
	}
	g = 9
	h = d
	i = 1
	j = u
	goto c
g:
	r = 1
	m.StepsLeft = a - 1
	s = Fn689(m, d, r)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto d
	}
	y = d
	z = r
	A = 9
	goto l
i:
	w = 2
	m.StepsLeft = a - 1
	x = Fn689(m, f, w)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x != 0 {
		n = x
		goto j
	}
	g = 9
	h = f
	i = w
	j = 16
	goto c
o:
	m.StepsLeft = a - 1
	ak = Fn3155(m, c+4112, 0, 64)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto p
	}
q:
	E = 0
	m.StepsLeft = a - 1
	Fn10345(m, E, 2, 8635182, E)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
m:
	B = 16
	C = v + B
	m.StepsLeft = a - 1
	ah = Fn1421(m, C, c+B)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto o
	}
	goto n
r:
	m.StepsLeft = a - 1
	ap = Fn1424(m, c+16)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto s
	}
	m.StepsLeft = a - 1
	ar = Fn1424(m, c+4112)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto t
	}
	at = m.G0
	k = at - 16
	m.G0 = k
	m.StepsLeft = a - 1
	F = Fn10440(m, C, k+8, 29503508, 29503512, 1)
	b = m.M
	a = m.StepsLeft
	if F == -1 {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, _consts[52]))
	m.StepsLeft = a - 1
	H = Fn10440(m, o, k+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	if H == -1 {
		goto e
	}
	I = *(*int32)(unsafe.Add(b, _consts[53]))
	p = 0
	m.StepsLeft = a - 1
	au = Fn10596(m, G)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	av = Fn10596(m, I)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aw = m.Wasi_snapshot_preview1.Path_link(m, F, p, G, au, H, I, av)
	b = m.M
	a = m.StepsLeft
	J = aw & 65535
	if J == p {
		K = p
		goto u
	}
	*(*int32)(unsafe.Add(b, _consts[54])) = J
	K = -1
u:
	L = K
v:
	m.G0 = k + 16
	if L == -1 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
p:
	m.StepsLeft = a - 1
	am = Fn3155(m, c+16, 0, 64)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto r
	}
	goto q
s:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
t:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(b, _consts[54])) = 44
	L = -1
	goto v
w:
	N = *(*int32)(unsafe.Add(b, _consts[54]))
	O = *(*int32)(unsafe.Add(b, _consts[55]))
	if O == 0 {
		goto x
	}
	Q = O
y:
	if uint32(N) <= 76 {
		goto z
	}
	R = 0
A:
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(R<<1)+uint32(_consts[56]))))
	ay = *(*int32)(unsafe.Add(b, uint32(Q)+20))
	m.StepsLeft = a - 1
	az = Fn10499(m, ax+11740984, ay)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = az
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8461360, c)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
x:
	P = 29503808
	*(*int32)(unsafe.Add(b, _consts[55])) = P
	Q = P
	goto y
z:
	R = N
	goto A
}
func Fn2887(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, K, c, g, r, L, s, N, O, h, P, Q, R, S, t, u int32
	var v, w, x, d, i, T, U, y, z, A, V, W, B, j, X, Y int32
	var C, Z, aa, D, E, F, k, l, n, o, ab, ac, ad, ae, af, e int32
	var G, f, ag, ah, ai, aj, H, ak, al, am, an, p, ao, ap, I, aq int32
	var J, ar int32
	q = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-4) <= 4294967292 {
		goto k
	}
	s = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 9 {
		goto l
	}
m:
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	if t != 0 {
		goto n
	}
	u = 14
o:
	v = 1
	if t != 0 {
		goto p
	}
	w = 9
q:
	k = w
	l = u
	n = s
	o = v
e:
	m.StepsLeft = b - 1
	Fn672(m, k, o, 0, l, n)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+104))
	G = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(e < G)|base.B2i32(f <= e) == G {
		goto r
	}
	if e <= f {
		goto c
	}
	m.StepsLeft = b - 1
	ai = Fn3139(m, d, f, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	H = ai
s:
	if H == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3053(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8507789, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -2 < ac {
		goto f
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8677920, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	goto f
d:
	if B == 0 {
		goto t
	}
	goto g
h:
	k = D
	l = 0
	n = E
	o = F
	goto e
k:
	r = 1
	m.StepsLeft = b - 1
	Fn671(m, r, 3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		D = r
		E = q
		F = q
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	x = 1
	d = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if g == x {
		goto g
	}
	i = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch T - 1 {
	case 0:
		y = 0
		z = x
		goto j
	default:
	case 3:
		goto u
	}
	A = 2
	m.StepsLeft = b - 1
	V = Fn696(m, i, c+12, A)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto v
	}
	B = 0
w:
	if g != 3 {
		goto d
	}
	j = l0 + 80
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if X == 4 {
		goto x
	}
	C = 3
	m.StepsLeft = b - 1
	Z = Fn696(m, j, c+8, C)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto d
	}
	D = 9
	E = j
	F = C
	goto h
l:
	O = *(*int32)(unsafe.Add(a, _consts[58]))
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O == P {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, _consts[59]))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Q == R {
		goto i
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	u = 0
	goto o
p:
	w = v
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	B = z
	goto w
u:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	y = U
	z = 0
	goto j
v:
	k = 9
	l = 1
	n = i
	o = A
	goto e
x:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	goto d
c:
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	p = Fn3145(m, d, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if p != 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	J = 6
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	m.StepsLeft = b - 1
	Fn3053(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	ag = Fn3139(m, d, f-e, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = ag
	goto s
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ap&64 != 0 {
		goto A
	}
	I = 262
B:
	J = I
	goto z
A:
	I = 6
	goto B
}
func Fn3103(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, T, y, U, V, o, W, X, Y, Z, z, A, B, C, D int32
	var i, aa, E, F, p, ab, ac, G, H, ad, n, I, q, ae, af, J int32
	var K, ag, ah, r, ai, s, aj, ak, L, N, al, j, t, O, P, Q int32
	var am, d, e, f, g, an, ao, k, l, ap, aq, ar, as, u, v, w int32
	var x, R, at, au, S, av, aw int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-7) <= 4294967290 {
		goto j
	}
	y = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 9 {
		goto k
	}
l:
	z = 1
	A = *(*int32)(unsafe.Add(a, _consts[57]))
	if A != 0 {
		goto m
	}
	B = 9
n:
	if A != 0 {
		goto o
	}
	C = 14
p:
	d = y
	e = z
	f = B
	g = C
b:
	m.StepsLeft = b - 1
	Fn672(m, f, e, 0, g, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	R = Fn3102(m, v, 5)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if R != -500 {
		goto q
	}
r:
	m.StepsLeft = b
	return
s:
	if ai != 1 {
		goto t
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	u = ar
	v = k
	w = l
	x = as
	goto d
e:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8470330, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	if I == 1 {
		goto s
	}
	goto e
u:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	k = j
	l = ao
	goto c
j:
	m.StepsLeft = b - 1
	Fn671(m, 2, 6)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		d = c
		e = c
		f = 1
		g = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	D = l0 - -64
	i = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa != 7 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+16))
	F = 34
	if h == 2 {
		u = F
		v = c
		w = c
		x = 44
		goto d
	}
	p = l0 + 80
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ab == 6 {
		goto w
	}
	G = 3
	m.StepsLeft = b - 1
	H = Fn689(m, p, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if H != 0 {
		n = H
		goto g
	}
	d = p
	e = G
	f = i
	g = 4
	goto b
k:
	V = *(*int32)(unsafe.Add(a, _consts[58]))
	o = *(*int32)(unsafe.Add(a, uint32(y)))
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V == W {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[59]))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if X == Y {
		goto f
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
m:
	B = z
	goto n
o:
	C = 0
	goto p
v:
	d = D
	e = 2
	f = i
	g = 6
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 4 <= uint32(h) {
		goto x
	}
	if I != 1 {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	u = F
	v = c
	w = c
	x = ah
	goto d
w:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	n = ac
	goto g
h:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if h == 4 {
		k = c
		l = c
		goto c
	}
	s = l0 + 112
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aj == 6 {
		goto y
	}
	L = 5
	m.StepsLeft = b - 1
	N = Fn689(m, s, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if N != 0 {
		j = N
		goto i
	}
	d = s
	e = L
	f = i
	g = 4
	goto b
x:
	q = l0 + 96
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ae == 6 {
		goto z
	}
	J = 4
	m.StepsLeft = b - 1
	K = Fn689(m, q, J)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if K != 0 {
		r = K
		goto h
	}
	d = q
	e = J
	f = i
	g = 4
	goto b
z:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	r = af
	goto h
i:
	if h != 6 {
		k = j
		l = c
		goto c
	}
	t = l0 + 128
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if O == 6 {
		goto u
	}
	if O == 1 {
		k = j
		l = c
		goto c
	}
	P = 6
	m.StepsLeft = b - 1
	Q = Fn689(m, t, P)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if Q != 0 {
		k = j
		l = Q
		goto c
	}
	d = t
	e = P
	f = i
	g = 5
	goto b
y:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	j = ak
	goto i
t:
	m.StepsLeft = b - 1
	Fn679(m, 4, 8470330, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn3104(m, E, D, base.I32_extend8_s(x), base.I32_extend8_s(u), R, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3053(m, E)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if !(S < 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
}
func Fn3139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, h, l, G, H, I, J, K, L, c, N, O, P, Q, R, S int32
	var n, T, U, o, V, p, W, X, Y, q, Z, aa, r, i, ab, s int32
	var ac, ad, j, ae, af, t, ag, u, v, w, x, y, f, g, k, ah int32
	var ai, z, aj, ak, al, am, A, d, B, C, D, an, ao, ap, E, aq int32
	var e int32
	_, _ = I, O
	F = m.G0
	h = F - 1024
	m.G0 = h
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if l&352 == 64 {
		goto h
	}
i:
	c = l1 | l2
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if o&2 != 0 {
		goto b
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
b:
	if o&1 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if u == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		f = l1
		g = l2
	}
f:
	m.StepsLeft = b - 1
	k = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, g, l0+104)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if k != 0 {
		goto r
	}
	z = 0
s:
	if z != 0 {
		goto g
	}
	if k == 0 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	m.StepsLeft = b - 1
	al = Fn3141(m, l0, base.B2i32(c == 0), f, g)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto v
	}
	A = k
w:
	e = A
d:
	m.G0 = h + 1024
	m.StepsLeft = b
	return e
h:
	G = l | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	I = Fn10546(m, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		L = K & 65279
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(L)
		goto i
	}
a:
	m.StepsLeft = b
	return 0
c:
	e = -1
	goto d
j:
	m.StepsLeft = b - 1
	O = Fn3137(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	R = Fn3140(m, Q, base.B2i32(c == 0), 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	goto k
l:
	m.StepsLeft = b - 1
	T = Fn3140(m, n, base.B2i32(c == 0), 1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	goto m
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l1 <= i {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ab+i-s < l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l1 - i + s
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	ad = ac & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(ad)
	j = 0
	m.StepsLeft = b - 1
	ae = Fn3141(m, l0, base.B2i32(c == j), l1, j)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto x
	}
	t = j
y:
	e = t
	goto d
o:
	if l1 <= 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if V-p < l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l1 + p
	W = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = W + l1
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	Y = X & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(Y)
	q = 0
	m.StepsLeft = b - 1
	Z = Fn3141(m, l0, base.B2i32(c == q), l1, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto z
	}
	r = q
A:
	e = r
	goto d
z:
	r = -1
	goto A
x:
	t = -1
	goto y
g:
	E = 0
	m.StepsLeft = b - 1
	Fn3058(m, l0, E, 2, 1, 6, 8527710, E)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
e:
	if base.B2i32(l2 != 1)|base.B2i32(l1 < 0) != 0 {
		goto g
	}
	d = l1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < d {
		goto C
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	ap = ao & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(ap)
	e = 0
	goto d
q:
	w = 2147483647
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if x^w < l1 {
		goto D
	}
	y = x + l1
E:
	f = y
	g = 0
	goto f
p:
	v = 0
	if v <= l1 {
		f = l1
		g = v
		goto f
	}
	goto c
D:
	y = w
	goto E
r:
	z = ai & 1
	goto s
t:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	ak = aj & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(ak)
	goto u
v:
	A = -1
	goto w
C:
	B = 1024
	if uint32(B) <= uint32(d) {
		goto F
	}
	C = d
G:
	m.StepsLeft = b - 1
	D = Fn3126(m, l0, h, C)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if 0 < D {
		d = d - D
		goto B
	}
	goto c
F:
	C = B
	goto G
}
func Fn3294(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, j, e, F, G, k, H, I, J, g, K, f, l, L, N int32
	var n, O, P, Q, o, t, p, u, R, v, S, T, w, q, U, r int32
	var V, W, c, x, X, Y, Z, y, aa, ab, ac, ad, z, ae, i, af int32
	var A, h, ag, ah, B, ai, aj, ak, al, am, an, d, s, ao, ap, aq int32
	var C, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	_, _, _, _, _ = an, as, au, ay, aA
	D = *(*int32)(unsafe.Add(a, _consts[57]))
	if D == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
i:
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	j = 0
	e = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		g = j
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if F == 8 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k != 0 {
		goto m
	}
n:
	J = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e = J
	goto k
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = R + 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S != 1 {
		goto o
	}
	w = v
p:
	q = w << 4
	U = *(*int32)(unsafe.Add(a, _consts[61]))
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	if uint32(U-r) < uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = r + q
	c = r
	x = p
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	X = *(*int32)(unsafe.Add(a, _consts[60]))
	if X != 0 {
		goto s
	}
	y = 12716056
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	aa = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != 0 {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z != 0 {
		h = z
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	i = Fn4978(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if A == 0 {
		h = i
		goto e
	}
	base.MemoryFill(m, i, int32(0), A)
	h = i
e:
	if h&1 != 0 {
		goto w
	}
	B = h
x:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, _consts[60])) = c
	ai = *(*int32)(unsafe.Add(a, _consts[63]))
	if ai != -1 {
		goto y
	}
z:
	ak = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if am&4 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = c
	goto j
B:
	if g != 0 {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, _consts[60]))
	f = K
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if L == 8 {
		goto E
	}
	if l != 0 {
		o = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n != 0 {
		goto F
	}
G:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+32))
	f = Q
	goto D
b:
	goto B
l:
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = G
	goto b
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 1 {
		g = j
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if I != 0 {
		g = j
		goto b
	}
	goto n
C:
	p = 1245960
	u = g
	goto d
g:
	p = 1245184
	u = t
	goto d
f:
	t = 0
	goto g
H:
	t = o
	goto g
c:
	goto H
E:
	N = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = N
	goto c
F:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 1 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if P != 0 {
		o = 0
		goto c
	}
	goto G
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	w = T + v
	goto p
q:
	m.StepsLeft = b - 1
	V = Fn3225(m, q)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		c = V
		x = p | 262144
		goto r
	}
a:
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Y = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = Y
	goto t
u:
	m.StepsLeft = b - 1
	Fn3222(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto v
w:
	ag = *(*int32)(unsafe.Add(a, _consts[65]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+h)))
	B = ah
	goto x
y:
	m.StepsLeft = b - 1
	Fn145(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto z
A:
	an = 12716200
	d = *(*int32)(unsafe.Add(a, _consts[66]))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, _consts[62])) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, _consts[61])) = ap
	*(*int32)(unsafe.Add(a, _consts[66])) = s
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = aq - d
	if C == 16384 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, _consts[67]))
	if 31 < uint32(aw) {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, _consts[68]))
	if C == ax {
		ay = 12717308
		az = *(*int32)(unsafe.Add(a, _consts[69]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
		*(*int32)(unsafe.Add(a, _consts[69])) = d
		aA = 12717312
		aB = *(*int32)(unsafe.Add(a, _consts[67]))
		*(*int32)(unsafe.Add(a, _consts[67])) = aB + 1
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b
	return
I:
	ar = *(*int32)(unsafe.Add(a, _consts[70]))
	if 31 < uint32(ar) {
		goto h
	}
	as = 12717316
	at = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, _consts[71])) = d
	au = 12717320
	av = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = av + 1
	m.StepsLeft = b
	return
}
func Fn3338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, i, G, d, c, h, H, n, I, J, o, K, L, p, q int32
	var N, r, O, s, t, e, P, Q, u, R, v, w, S, x, T, y int32
	var g, U, z, j, V, A, W, B, X, Y, C, Z, aa, ab, ac, k int32
	var ad, D, ae, E, af, ag, ah, ai, aj, f int32
	_ = aa
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if G == 6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	aa = Fn4694(m, l0+Z, i, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ad == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ae - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ah
b:
	m.StepsLeft = b
	return f + 28
d:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = l1
	goto b
g:
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8492072, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = q & N & 512
	if q&64 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O != 1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(-25-s) < uint32(h) {
		goto g
	}
	t = h + s
	m.StepsLeft = b - 1
	e = Fn4983(m, c, 1, t, 24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = Q & -513
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = R + 1
	if v != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u | r
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + S
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	f = l1
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + H
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
	o = 262
l:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		f = l1
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		f = l1
		goto b
	}
	goto d
k:
	o = 6
	goto l
e:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = T + h
	m.StepsLeft = b - 1
	g = Fn4978(m, y&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	z = g + 16
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto m
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = V + 1
	if A != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r | 22
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + W
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 262
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		f = l1
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	C = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto d
	}
	f = l1
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	w = 16
	base.MemoryCopy(m, e+h+w, d+w, v)
	goto j
m:
	base.MemoryCopy(m, z, c+16, j)
	goto n
o:
	base.MemoryCopy(m, z+j, d+16, A)
	goto p
}
func Fn3493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, g, p, q, P, e, r, s, Q, t, u, R, h, S, T int32
	var i, U, V, j, W, v, X, w, Y, Z, aa, ab, ac, ad, ae, x int32
	var c, af, ag, y, ah, ai, aj, z, ak, al, A, d, B, C, D, am int32
	var k, E, an, f, ao, F, ap, aq, l, ar, G, as, H, at, au, av int32
	var n, aw, I, ax, J, ay, az, aA, o, aB, K, aC, L, aD, aE, aF int32
	var aG int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + O
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p == 12 {
		goto k
	}
	e = g
	r = p
l:
	switch r&255 - 8 {
	case 0:
		t = e
		goto d
	default:
	case 2:
		goto m
	}
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3488(m, e, l0+ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto e
	}
	d = 12715888
o:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B&65280 == 0 {
		f = d
		goto f
	}
	if B&255 == 10 {
		goto p
	}
	k = d
q:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
	f = k
f:
	aG = *(*int64)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(F))) = aG
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ar == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	H = as - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aw == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ax - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aB == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aC - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aF + 56
i:
	af = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	m.StepsLeft = b - 1
	y = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, x, l0+N, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ai&64 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	A = 0
	if base.B2i32(al == A)|base.B2i32(y == A) != 0 {
		goto e
	}
	d = y
	goto o
d:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if S == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if i != 0 {
		x = i
		c = i
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if W == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if Q != 8 {
		goto n
	}
	t = s + 8
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	e = q
	r = P
	goto l
r:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	x = T
	c = 0
	goto i
a:
	m.StepsLeft = b
	return 0
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = C + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if am == 0 {
		f = D
		goto f
	}
	k = D
	goto q
}
func Fn3517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, q, H, I, J, r, K, s, t, u, v, L, N, i, O int32
	var w, P, x, Q, R, S, T, U, d, y, V, h, z, W, j, X int32
	var Y, k, Z, A, aa, B, ab, ac, ad, ae, l, af, ag, ah, ai, aj int32
	var C, ak, n, al, g, am, e, an, o, ao, ap, p, D, aq, f, ar int32
	var E, as, at, au, av, F int32
	var aw int64
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if H != 1 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch I {
	case 0:
		goto j
	case 1:
		goto e
	default:
	}
d:
	u = c + 12
	m.StepsLeft = b - 1
	v = Fn3268(m, u, q, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if v != 0 {
		d = v
		y = u
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	x = P - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 != 0 {
		goto k
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = U
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return F
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + V
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	W = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if W&33554431 != 0 {
		goto n
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ad == 0 {
		g = d
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ae == 10 {
		goto o
	}
	n = d
p:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	g = n
h:
	aw = *(*int64)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(g))) = aw
	e = g
b:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ap
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if D&65280 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ar - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if at&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = av + 56
	goto m
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = K + q
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if t == 0 {
		goto d
	}
	d = t
	y = s + 8
	goto f
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 1
	if uint32(r) < uint32(J&15-r) {
		goto d
	}
	goto e
a:
	m.StepsLeft = b
	return 0
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto l
n:
	m.StepsLeft = b - 1
	j = Fn3489(m, z, d, h, c+8, 1, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z == 0 {
		e = j
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aa - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		e = j
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = j
	goto b
o:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if af != 0 {
		goto r
	}
	C = l + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if ak == 0 {
		g = C
		goto h
	}
	n = C
	goto p
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.StepsLeft = b - 1
	ai = Fn3273(m, d, h, 2, int32(uint32(ah)>>31), c+8)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
	goto b
q:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, i, G, H, e, g, t, j, u, I, J, c, K, v, L, w int32
	var k, x, N, O, l, P, Q, h, R, y, n, z, S, T, U, V int32
	var d, o, W, X, Y, Z, aa, ab, f, ac, p, ad, ae, q, A, af int32
	var ag, ah, ai, aj, r, ak, B, al, C, am, an, ao, s, ap, D, aq int32
	var E, ar, as, at int32
	_ = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if G == 12 {
		goto j
	}
	e = i
k:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if j&6 != 0 {
		goto l
	}
	if j != 8 {
		goto m
	}
	u = l0 + g
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if I != 0 {
		c = u
		goto c
	}
	m.StepsLeft = b - 1
	Fn3270(m, g, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = 12715888
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch K - 8 {
	case 0:
		w = e
		goto f
	default:
	case 2:
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn3488(m, e, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ai&6 == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if ak == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ap == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aq - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at + 56
j:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	e = H
	goto k
l:
	c = l0 + g
	goto c
m:
	if j != 1 {
		c = 0
		goto c
	}
	c = g
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	l = N + O
	P = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	h = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, x, 2, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3540(m, k, x, l, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if L != 8 {
		goto o
	}
	w = v + 8
	goto f
p:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y != 15 {
		goto q
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto b
e:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + ae
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if A&65280 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if o == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if W&33554431 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3539(m, o, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = d
	goto e
q:
	if y != 10 {
		d = h
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	z = n + 8
	S = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if S == 0 {
		d = z
		goto h
	}
	m.StepsLeft = b - 1
	Fn3520(m, n, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = z
	goto e
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[72])))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn3545(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, E, d, v, w, F, G, h, i, k, x, H, I, c, l, J int32
	var K, n, L, N, O, o, e, P, Q, j, R, y, p, z, S, T int32
	var U, V, f, q, W, X, Y, Z, aa, ab, g, ac, r, ad, ae, s int32
	var A, af, ag, ah, ai, B, aj, ak, al, t, am, C, an, D, ao, ap int32
	var aq int32
	_ = aa
	u = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + v
	F = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if F == u {
		goto j
	}
	h = w
k:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 != 0 {
		goto l
	}
	if k != 8 {
		goto m
	}
	x = l0 + i
	H = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if H != 0 {
		c = x
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, i, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = 12715888
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	n = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		o = n
		e = n
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
b:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ak&6 == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if am == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	D = an - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aq + 56
j:
	m.StepsLeft = b - 1
	Fn3270(m, v, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		h = 12715888
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	c = l0 + i
	goto d
m:
	if k != 1 {
		c = 0
		goto d
	}
	c = i
	goto d
g:
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	j = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if j != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3540(m, l, o, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	B = ai - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	o = K
	e = 0
	goto g
o:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y != 15 {
		goto p
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto c
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + ae
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if A&65280 == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	goto c
h:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if W&33554431 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3539(m, q, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = f
	goto f
p:
	if y != 10 {
		f = j
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	z = p + 8
	S = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if S == 0 {
		f = z
		goto h
	}
	m.StepsLeft = b - 1
	Fn3520(m, p, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = z
	goto f
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[72])))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
	goto f
}
func Fn3626(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, c, g, z, A, B, C, j, D, E, F, e, G, H, I int32
	var J, f, K, k, l, h, L, n, N, O, o, P, p, Q, R, q int32
	var S, T, U, V, W, X, i, Y, Z, aa, ab, r, ac, ad, s, ae int32
	var af, ag, ah, t, ai, aj, u, ak, al int32
	var am, an, v, w, x float64
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + y
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch g - 4 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == g {
		goto i
	}
	if g == 7 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	U = Fn4362(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch W - 1 {
	case 0:
		goto b
	default:
	case 4:
		goto k
	case 6:
		goto l
	}
c:
	m.StepsLeft = b - 1
	s = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = s
	ag = *(*int32)(unsafe.Add(a, _consts[26]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+76))
	m.StepsLeft = b - 1
	t = Fn4539(m, s, ah, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aj == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ak + 1
b:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return al + 28
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	I = Fn4671(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K&64 != 0 {
		goto n
	}
	k = 262
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	goto b
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D == 5 {
		goto p
	}
	m.StepsLeft = b - 1
	an = Fn4670(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	v = an
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(d))) = v
	goto b
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z == 4 {
		goto r
	}
	m.StepsLeft = b - 1
	B = Fn4660(m, c, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	j = A
	goto s
a:
	m.StepsLeft = b
	return 0
p:
	am = *(*float64)(unsafe.Add(a, uint32(c)))
	v = am
	goto q
m:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		f = e
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	f = e
	goto d
n:
	k = 6
	goto o
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if n&65280 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	goto b
j:
	switch l - 1 {
	case 0:
		goto t
	default:
	case 4:
		goto u
	}
e:
	m.StepsLeft = b - 1
	o = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	p = Fn4550(m, o, 0, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if R == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d))) = 10397548
	goto b
u:
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(w, w) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4663(m, 7)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
k:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(x, x) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4663(m, 8)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
l:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	i = Fn4593(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Z&64 != 0 {
		goto v
	}
	r = i
w:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = r
	goto b
v:
	m.StepsLeft = b - 1
	aa = Fn4533(m, i)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = aa
	goto w
}
func Fn3660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, f, n, g, d, o, c, h, y, z, p, j, A, B, C, D int32
	var k, E, F, q, r, G, l, s, H, i, I, e, J, K, L, t int32
	var N, O, u, P, Q, R, S, v, T, w, U, V, W, X int32
	var Y, Z, aa int64
	x = m.G0
	f = x - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6|base.B2i32(g == 8) == 0 {
		goto g
	}
	d = l0 + n
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto h
	}
	c = f
i:
	if g == 8 {
		goto j
	}
	if g&3 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if base.B2i32(p&65280 == 0)|base.B2i32(A != 1) != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, _consts[74]))
	if Q == l0 {
		goto l
	}
e:
	if c != f {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if S == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	w = T - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	W = Fn3659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return W
g:
	if g != 1 {
		d = 0
		goto d
	}
	d = n
	goto d
h:
	c = o
	goto i
k:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J == 10 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aa
	goto a
n:
	if h&65280 == 0 {
		i = d
		goto f
	}
	if h&255 != 10 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = q + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if G == 0 {
		i = r
		goto f
	}
	l = r
p:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	i = l
f:
	Y = *(*int64)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Y
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
o:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if C&4097 != 0 {
		l = d
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if E&-1008 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto r
m:
	Z = *(*int64)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Z
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		goto s
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if O == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	goto a
s:
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
l:
	m.StepsLeft = b - 1
	Fn146(m, l0, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn3692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, k, d, J, v, K, L, e, N, f, q, r, O, o, w, l int32
	var P, s, t, x, y, h, p, Q, R, z, i, S, T, U, V, W int32
	var X, A, Y, B, Z, aa, ab, ac, ad, ae, n, af, ag, ah, ai, aj int32
	var ak, j, al, am, an, ao, ap, aq, C, ar, D, as, at, g, E, au int32
	var av, aw, ax, ay, F int32
	var c, G, u, H float64
	_, _ = an, aw
	I = m.G0
	k = I - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if J != 0 {
		goto i
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + L
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch N {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	default:
	case 9:
		goto s
	case 10:
		goto t
	}
	m.StepsLeft = b - 1
	Fn3718(m, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aq == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ar - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = ay + 28
u:
	m.G0 = k + 16
	m.StepsLeft = b
	return F
i:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
	goto j
f:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	m.StepsLeft = b - 1
	aw = Fn4553(m, av, E, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	E = g
	goto f
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	m.StepsLeft = b - 1
	an = Fn4537(m, am, j, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
l:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[42]))
	j = ak
	goto c
s:
	m.StepsLeft = b - 1
	Fn3261(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	g = ai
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
g:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		g = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = n
	goto b
m:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[57]))
	if W != 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, _consts[42]))
	j = ac
	goto c
t:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	e = U + 8
	goto k
p:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	g = T
	goto b
r:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < q {
		j = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q <= 47 {
		goto y
	}
z:
	o = f + 16
	w = k + 12
	l = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	s = base.B2i32(P == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(o+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = l
		goto d
	}
	x = r - s
	y = 10
	if base.B2i32(y < x)|base.B2i32(x == y)&base.B2i32(51 <= t) != 0 {
		i = l
		goto d
	}
	h = t - 48
	p = s + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	if r == p {
		goto B
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	z = (R - 48) & 255
	if 9 < uint32(z) {
		i = l
		goto d
	}
	h = h*10 + z
	p = p + 1
	goto A
y:
	if q != 45 {
		j = f
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((O-58)&255) < 246 {
		j = f
		goto c
	}
	goto z
C:
	if i == 0 {
		j = f
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = S
	goto f
d:
	goto C
B:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Q == 45 {
		goto D
	}
	if h < 0 {
		i = l
		goto d
	}
E:
	i = 1
	goto d
D:
	if h-1 < 0 {
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - h
	goto E
a:
	m.StepsLeft = b
	return 0
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if X == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	B = Y - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = ab
	goto u
v:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = 0
	goto g
w:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(u, float64(0)) != 0 {
		goto F
	}
	H = u
G:
	n = base.I32_trunc_sat_f64_u(H)
	goto g
F:
	H = base.F64_add(base.F64_ceil(u), G)
	goto G
}
func Fn3696(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, j, L, d, N, f, O, e, q, r, P, o, w, k, Q, s int32
	var t, x, y, h, p, R, S, z, i, T, U, V, W, X, A, Y int32
	var B, Z, aa, ab, ac, l, ad, ae, af, ag, ah, ai, n, aj, ak, al int32
	var am, an, ao, C, ap, D, aq, ar, g, E, as, at, au, av, aw, u int32
	var ax, F, ay, G, az, aA, aB, H int32
	var c, I, v, J float64
	_, _ = af, au
	K = m.G0
	j = K - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch O - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	case 8:
		goto p
	}
	m.StepsLeft = b - 1
	Fn3718(m, f)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ao == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ap - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ax == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ay - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = aB + 28
q:
	m.G0 = j + 16
	m.StepsLeft = b
	return H
g:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0+as)))
	m.StepsLeft = b - 1
	au = Fn4553(m, at, E, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	E = g
	goto g
p:
	m.StepsLeft = b - 1
	Fn3261(m, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	g = am
	goto b
l:
	g = 1
	goto b
k:
	g = 0
	goto b
n:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto r
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto s
	}
	n = base.I32_trunc_sat_f64_s(c)
h:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		g = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = n
	goto b
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	m.StepsLeft = b - 1
	af = Fn4537(m, ae, l, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[57]))
	if W != 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, _consts[42]))
	l = ac
	goto d
m:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	g = U
	goto b
o:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < q {
		l = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q <= 47 {
		goto u
	}
v:
	o = e + 16
	w = j + 12
	k = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	s = base.B2i32(Q == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(o+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = k
		goto c
	}
	x = r - s
	y = 10
	if base.B2i32(y < x)|base.B2i32(x == y)&base.B2i32(51 <= t) != 0 {
		i = k
		goto c
	}
	h = t - 48
	p = s + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	if r == p {
		goto x
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	z = (S - 48) & 255
	if 9 < uint32(z) {
		i = k
		goto c
	}
	h = h*10 + z
	p = p + 1
	goto w
u:
	if q != 45 {
		l = e
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((P-58)&255) < 246 {
		l = e
		goto d
	}
	goto v
y:
	if i == 0 {
		l = e
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = T
	goto g
c:
	goto y
x:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if R == 45 {
		goto z
	}
	if h < 0 {
		i = k
		goto c
	}
A:
	i = 1
	goto c
z:
	if h-1 < 0 {
		i = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - h
	goto A
a:
	m.StepsLeft = b
	return 0
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if X == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	B = Y - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ab
	goto q
r:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = 0
	goto h
s:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), I)), c)
	if base.F64_lt(v, float64(0)) != 0 {
		goto B
	}
	J = v
C:
	n = base.I32_trunc_sat_f64_u(J)
	goto h
B:
	J = base.F64_add(base.F64_ceil(v), I)
	goto C
}
func Fn3700(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, k, I, J, e, d, K, f, q, r, L, o, v, l, N, s int32
	var t, w, x, h, p, O, P, y, i, Q, R, S, T, U, V, z int32
	var W, A, X, Y, Z, aa, ab, ac, n, ad, ae, af, ag, ah, ai, j int32
	var aj, ak, al, am, an, ao, B, ap, C, aq, ar, g, D, as, at, au int32
	var av, aw, E int32
	var c, F, u, G float64
	_, _ = al, au
	H = m.G0
	k = H - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + J
	d = l0 + I
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch K {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	default:
	case 9:
		goto q
	case 10:
		goto r
	}
	m.StepsLeft = b - 1
	Fn3718(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ao == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ap - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aw + 28
s:
	m.G0 = k + 16
	m.StepsLeft = b
	return E
f:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0+as)))
	m.StepsLeft = b - 1
	au = Fn4553(m, at, D, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	D = g
	goto f
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	m.StepsLeft = b - 1
	al = Fn4537(m, ak, j, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[42]))
	j = ai
	goto c
q:
	m.StepsLeft = b - 1
	Fn3261(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	g = ag
	goto b
m:
	g = 1
	goto b
l:
	g = 0
	goto b
o:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto t
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto u
	}
	n = base.I32_trunc_sat_f64_s(c)
g:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		g = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = n
	goto b
k:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[57]))
	if U != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, _consts[42]))
	j = aa
	goto c
r:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	d = S + 8
	goto i
n:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	g = R
	goto b
p:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < q {
		j = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q <= 47 {
		goto w
	}
x:
	o = f + 16
	v = k + 12
	l = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	s = base.B2i32(N == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(o+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = l
		goto d
	}
	w = r - s
	x = 10
	if base.B2i32(x < w)|base.B2i32(w == x)&base.B2i32(51 <= t) != 0 {
		i = l
		goto d
	}
	h = t - 48
	p = s + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	if r == p {
		goto z
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	y = (P - 48) & 255
	if 9 < uint32(y) {
		i = l
		goto d
	}
	h = h*10 + y
	p = p + 1
	goto y
w:
	if q != 45 {
		j = f
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((L-58)&255) < 246 {
		j = f
		goto c
	}
	goto x
A:
	if i == 0 {
		j = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = Q
	goto f
d:
	goto A
z:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if O == 45 {
		goto B
	}
	if h < 0 {
		i = l
		goto d
	}
C:
	i = 1
	goto d
B:
	if h-1 < 0 {
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - h
	goto C
a:
	m.StepsLeft = b
	return 0
v:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if V == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	A = W - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Z
	goto s
t:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = 0
	goto g
u:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	F = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), F)), c)
	if base.F64_lt(u, float64(0)) != 0 {
		goto D
	}
	G = u
E:
	n = base.I32_trunc_sat_f64_u(G)
	goto g
D:
	G = base.F64_add(base.F64_ceil(u), F)
	goto E
}
func Fn3761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, d, aj, J, ak, t, al, e, h, am, an, f, u, v, ao, n int32
	var K, l, ap, w, x, L, N, i, o, aq, ar, O, j, as, at, au int32
	var av, aw, ax, c, P, ay, az, y, z, aA, Q, A, R, p, q, aB int32
	var S, aC, aD, T, B, U, C, D, aE, k, aF, aG, aH, V, aI, W int32
	var aJ, X, Y, r, aK, aL, E, aM, F, aN, g, Z, aa, ab, aO, G int32
	var ac, aP, s, aQ, ad, aR, aS, H, aT, ae, aU, af, aV, aW, aX, I int32
	var aY, ag, aZ, ah, a0, a1, a2 int32
	var a3 int64
	_ = ay
	ai = m.G0
	d = ai - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if al == 7 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3760(m, t, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
p:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aT == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aU - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn4646(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if aY == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4646(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return a2 + 28
d:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Z&65280 == 0 {
		s = g
		goto j
	}
	if Z&255 == 10 {
		goto q
	}
	G = g
r:
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP + 1
	s = G
j:
	a3 = *(*int64)(unsafe.Add(a, uint32(s)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(ad))) = a3
	goto p
e:
	g = 12715888
	goto d
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aF&4 != 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = W + (aJ|k)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == -1 {
		goto u
	}
	r = Y + W
	aK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if k == aK {
		goto v
	}
w:
	X = r + 12
	goto t
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P == 0 {
		goto x
	}
	y = P
y:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(z+(aA|y)<<2)))
	if Q == -1 {
		goto k
	}
	A = Q + z
	R = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if R == c {
		C = A
		goto l
	}
	p = A
	q = R
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aB != y) != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != aC {
		goto m
	}
	m.StepsLeft = b - 1
	aD = Fn10583(m, q+16, c+16, S)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		C = p
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if T == -1 {
		goto k
	}
	B = T + z
	U = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if U != c {
		p = B
		q = U
		goto z
	}
	C = B
l:
	D = C
A:
	if D != 0 {
		g = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3256(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto e
o:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	h = J
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch am - 4 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	case 6:
		goto E
	}
	m.StepsLeft = b - 1
	at = Fn3265(m, e, h, d, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	switch at - 4 {
	case 0:
		goto F
	default:
		goto e
	case 2:
		goto G
	}
E:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	h = as + 8
	goto B
D:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u <= 47 {
		goto H
	}
I:
	n = f + 16
	K = d + 12
	l = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	w = base.B2i32(ap == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(n+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		j = l
		goto b
	}
	L = v - w
	N = 10
	if base.B2i32(N < L)|base.B2i32(L == N)&base.B2i32(51 <= x) != 0 {
		j = l
		goto b
	}
	i = x - 48
	o = w + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	if v == o {
		goto K
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+o))))
	O = (ar - 48) & 255
	if 9 < uint32(O) {
		j = l
		goto b
	}
	i = i*10 + O
	o = o + 1
	goto J
C:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	goto f
H:
	if u != 45 {
		c = f
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ao-58)&255) < 246 {
		c = f
		goto c
	}
	goto I
L:
	if j != 0 {
		goto f
	}
	c = f
	goto c
b:
	goto L
K:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aq == 45 {
		goto M
	}
	if i < 0 {
		j = l
		goto b
	}
N:
	j = 1
	goto b
M:
	if i-1 < 0 {
		j = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0 - i
	goto N
F:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	goto f
G:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	c = av
	goto c
a:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b - 1
	ay = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = az
	goto y
k:
	D = 0
	goto A
g:
	m.StepsLeft = b - 1
	Fn3254(m, F)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
s:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aG) <= uint32(k) {
		F = k
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = aH + k<<4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aI == 0 {
		F = k
		goto g
	}
	g = V
	goto d
O:
	if E != 0 {
		g = E
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aM
	goto g
n:
	goto O
u:
	E = 0
	goto n
v:
	aL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aL == 0 {
		E = r
		goto n
	}
	goto w
q:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = aa + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aO == 0 {
		s = ab
		goto j
	}
	G = ab
	goto r
}
func Fn3837(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, G, p, H, q, r, I, h, J, K, i, L, N, O, s int32
	var d, P, Q, R, c, S, T, U, t, V, W, u, v, w, X, j int32
	var x, Y, f, Z, y, aa, ab, e, z, ac, ad, k, l, ae, A, af int32
	var ag, n, ah, B, ai, C, aj, ak, al, o, am, D, an, E, ao, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch G - 8 {
	case 0:
		q = g
		goto d
	default:
	case 2:
		goto i
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 1
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ah == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if am == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 28
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	c = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, s, 3, 0, l0+P)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	t = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+W != c {
		goto k
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ab != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if A&65280 == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if i != 0 {
		s = i
		d = i
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if H != 8 {
		goto j
	}
	q = p + 8
	goto d
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	s = K
	d = 0
	goto g
b:
	m.StepsLeft = b
	return 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u&65280 == 0 {
		f = c
		goto h
	}
	if u&255 == 10 {
		goto n
	}
	j = c
o:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Y + 1
	f = j
h:
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(y))) = ar
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = v + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if X == 0 {
		f = w
		goto h
	}
	j = w
	goto o
l:
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3838(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, g, H, o, I, p, q, r, s, t, J, K, h, u, L, N int32
	var O, P, Q, i, R, S, v, d, T, U, V, c, W, X, Y, w int32
	var Z, aa, x, y, z, ab, j, A, ac, f, ad, B, ae, af, e, C int32
	var ag, ah, k, l, ai, D, aj, ak, n, al, E, am, F, an, ao, ap int32
	var aq, ar int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch H - 8 {
	case 0:
		p = g
		goto d
	default:
	case 2:
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N)+8)))
	if O == 0 {
		goto j
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 1
a:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if al == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap + 28
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(q)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = b - 1
	c = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, v, 3, 0, l0+T)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+aa != c {
		goto l
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if D&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
	goto a
n:
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if i != 0 {
		v = i
		d = i
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if t != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3270(m, r, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	h = 12715888
	u = K
p:
	if u&255 != 6 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	v = L
	d = 0
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if I != 8 {
		goto i
	}
	p = o + 8
	goto d
o:
	h = s
	u = t
	goto p
b:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&65280 == 0 {
		f = c
		goto g
	}
	if x&255 == 10 {
		goto q
	}
	j = c
r:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
	f = j
g:
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(B))) = aq
	goto a
q:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if ab == 0 {
		f = z
		goto g
	}
	j = z
	goto r
m:
	ar = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3891(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, j, t, u, J, k, v, K, L, c, w, N, x, h int32
	var l, O, P, y, Q, e, n, R, S, o, T, U, V, f, W, X int32
	var i, Y, Z, aa, ab, z, A, ac, ad, B, ae, af, p, ag, C, ah int32
	var D, ai, aj, ak, E, al, q, am, F, an, g, ao, r, s, ap, G int32
	var aq, ar, as int32
	var at int64
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + I
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 12 {
		goto i
	}
	k = j
	v = t
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + L
	switch v&255 - 8 {
	case 0:
		x = k
		goto d
	default:
	case 2:
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ag == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ah - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if al == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	if F != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ao != 12 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if G&65280 == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
g:
	m.StepsLeft = b - 1
	Fn4646(m, q)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return as + 28
i:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	k = u
	v = J
	goto j
a:
	if e == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	B = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	l = l0 + K
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if O == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	y = Fn4671(m, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = y
	n = y
o:
	R = *(*int32)(unsafe.Add(a, uint32(h)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+36))
	m.StepsLeft = b - 1
	o = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, n, 5, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if o == 0 {
		goto p
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if z == 15 {
		goto m
	}
	if z != 0 {
		A = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if N != 8 {
		goto l
	}
	x = w + 8
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
n:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	e = 0
	n = P
	goto o
b:
	m.StepsLeft = b
	return 0
p:
	U = *(*int32)(unsafe.Add(a, uint32(h)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = b - 1
	f = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, n, 5, d, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if c == f {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, _consts[57]))
	if ab == 0 {
		A = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if X != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y != 1 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(f))) = at
	m.StepsLeft = b - 1
	Fn4974(m, i)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3949(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, N, O, j, p, q, P, f, g, r, s, t, u, v, w int32
	var x, Q, R, y, S, z, h, A, T, U, V, c, W, X, Y, Z int32
	var aa, ab, k, ac, ad, B, ae, af, C, ag, ah, D, l, i, ai, E int32
	var aj, ak, F, G, H, n, al, o, am, an, e, I, ao, ap, aq, J int32
	var ar, as, K int32
	L = m.G0
	d = L - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + O
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch p - 6 {
	case 0:
		f = j
		goto d
	case 1, 2, 3:
		goto c
	case 4:
		goto h
	default:
	}
	if p == 0 {
		goto i
	}
c:
	J = 0
	m.StepsLeft = b - 1
	Fn4470(m, J, 8526454, J)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = as
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return K
i:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[57]))
	if aq != 0 {
		goto b
	}
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+60))
	m.StepsLeft = b - 1
	c = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d+12, T, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab != 2 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 != 0 {
		goto l
	}
	B = k
m:
	if B != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&16 != 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = ah
	l = 2097928
o:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	E = i + ai + 3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj != 1 {
		goto p
	}
	H = E
q:
	n = H << 4
	al = *(*int32)(unsafe.Add(a, _consts[61]))
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	if uint32(al-o) < uint32(n) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = o + n
	e = o
	I = l
s:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	K = l1 + 28
	goto j
g:
	if w == 0 {
		goto t
	}
	y = x
u:
	m.StepsLeft = b - 1
	Fn3938(m, y, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
v:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = 8
	u = s + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if v == t {
		z = u
		goto e
	}
	w = v
	x = u
	goto g
d:
	g = l0 + N
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch r - 8 {
	case 0:
		z = g
		goto e
	default:
		w = r
		x = g
		goto g
	case 2:
		goto v
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if P != 6 {
		goto c
	}
	f = q + 8
	goto d
t:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[57]))
	if R != 0 {
		goto b
	}
	y = 12715888
	goto u
a:
	m.StepsLeft = b
	return 0
k:
	X = *(*int32)(unsafe.Add(a, _consts[57]))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn3257(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
l:
	ac = *(*int32)(unsafe.Add(a, _consts[65]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+k)))
	B = ad
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	D = A
	l = 0
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(F) < uint32(i) {
		goto w
	}
	G = i
x:
	H = ak + E - G
	goto q
w:
	G = F
	goto x
r:
	m.StepsLeft = b - 1
	am = Fn3225(m, n)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = am
	I = l | 262144
	goto s
}
func Fn3964(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, l, Q, R, v, S, f, d, T, U, V, W, X, n, w, Y int32
	var Z, o, p, aa, x, q, y, i, j, ab, z, ac, ad, A, r, B int32
	var s, g, ae, af, C, ag, ah, ai, aj, k, ak, D, al, am, E, c int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, F, G, t, ay, az int32
	var aA, e, h, aB, aC, H, aD, I, J, aE, K, aF, L, N, aG, aH int32
	var u, aI, O float64
	_, _ = V, Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if Q == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	v = Fn4671(m, l)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = v
	d = v
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if T&10 != 0 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if U&16 == 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = X
o:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto p
	}
	o = w
q:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	x = *(*int32)(unsafe.Add(a, uint32(p+(aa|o)<<2)))
	if x == -1 {
		goto e
	}
	q = x + p
	y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if y == d {
		s = q
		goto f
	}
	i = q
	j = y
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ab != o) != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != ac {
		goto g
	}
	m.StepsLeft = b - 1
	ad = Fn10583(m, j+16, d+16, z)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		s = i
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if A == -1 {
		goto e
	}
	r = A + p
	B = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if B != d {
		i = r
		j = B
		goto r
	}
	s = r
f:
	g = s
s:
	if f == 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ae&64 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	C = af - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
d:
	if g == 0 {
		goto t
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai == 12 {
		goto u
	}
	k = g
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ak&1 == 0 {
		goto w
	}
	c = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch an - 3 {
	case 0:
		goto c
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	default:
	}
F:
	e = 0
a:
	h = e ^ 1
h:
	aB = *(*int32)(unsafe.Add(a, _consts[57]))
	if aB != 0 {
		goto G
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H != 18 {
		goto H
	}
	if h&1 != 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if aE != 1 {
		L = J
		goto i
	}
	N = J
J:
	m.StepsLeft = b - 1
	aG = Fn3293(m, l0, N)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	m.StepsLeft = b
	return aG
j:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	f = 0
	d = R
	goto k
b:
	m.StepsLeft = b
	return 0
l:
	n = 12716056
	goto o
m:
	m.StepsLeft = b - 1
	V = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto n
p:
	m.StepsLeft = b - 1
	Y = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = Z
	goto q
e:
	g = 0
	goto s
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = ah
	goto h
u:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	k = aj
	goto v
w:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if D == 10 {
		goto K
	}
	E = D
L:
	h = base.B2i32(1 < uint32(E&255))
	goto h
K:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	E = am
	goto L
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(aA != 0)
	goto a
c:
	e = 1
	goto a
z:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(u, u) != 0 {
		goto M
	}
	O = u
N:
	if base.F64_ne(O, float64(0)) != 0 {
		goto c
	}
	goto F
A:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if 1 < uint32(G) {
		goto c
	}
	t = 0
	if G == t {
		e = t
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if ay == 48 {
		e = t
		goto a
	}
	goto c
B:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	e = base.B2i32(ax != 0)
	goto a
C:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if at == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	au = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	e = au
	goto a
D:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	e = base.B2i32(aq != 0)
	goto a
E:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	c = ao + 8
	goto x
M:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aI = *(*float64)(unsafe.Add(a, uint32(c)))
	O = aI
	goto N
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
i:
	m.StepsLeft = b
	return L
O:
	if h&1 == 0 {
		goto P
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if aF == 1 {
		N = K
		goto J
	}
	L = K
	goto i
H:
	if H == 34 {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h&1 != 0 {
		goto Q
	}
	I = 2
R:
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = I
	m.StepsLeft = b
	return l1 + 28
Q:
	I = 3
	goto R
I:
	m.StepsLeft = b
	return l1 + 56
P:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4003(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, I, v, aq, ar, c, as, w, at, J, x, K, au, g, av, aw int32
	var ax, ay, az, aA, j, aB, aC, L, aD, N, O, aE, P, aF, d, aG int32
	var k, aH, Q, R, y, z, S, T, aI, aJ, U, l, V, n, W, o int32
	var aK, aL, X, aM, Y, Z, aN, aa, aO, e, aP, p, aQ, ab, ac, A int32
	var B, ad, ae, aR, aS, af, q, ag, r, ah, C, i, aT, aU, aV, aW int32
	var h, D, aX, aY, E, aZ, a0, a1, F, f, a2, s, a3, ai, aj, G int32
	var H, ak, al, a4, a5, am, t, an, u, ao, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh int32
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	v = I - 12
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if int32(uint32(aq)>>(uint(as)%32))&1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w&29360128 == 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if at != 8 {
		goto c
	}
	J = I - 16
	if w&4194304 != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aK&32 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aa = Fn3216(m, o, 388)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aa == 0 {
		goto c
	}
	e = aa
j:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if p == e {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aQ&1 != 0 {
		goto r
	}
	af = p
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = base.B2i32(q == e)
	if q == e {
		r = ag
		goto e
	}
	if q != 0 {
		af = q
		goto s
	}
	r = ag
e:
	ah = r
t:
	if ah != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if C&4096 != 0 {
		goto u
	}
v:
	if C&32768 == 0 {
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aV != 8 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, _consts[60]))
	h = aW
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aX == 8 {
		goto x
	}
	if D != 0 {
		F = D
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E != 0 {
		goto y
	}
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = a1
	goto w
o:
	m.StepsLeft = b
	return l1 + 28
l:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn3242(m, bf, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bh
a:
	m.StepsLeft = b
	return l1 + 28
A:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	m.StepsLeft = b - 1
	bd = Fn3241(m, x, bc)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd == 0 {
		goto l
	}
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(J)))
	if w&524288 != 0 {
		goto A
	}
	K = x + 4
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	g = K
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K+au<<3) <= uint32(g) {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if av&8 != 0 {
		goto C
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aB&32 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	P = Fn3216(m, j, 388)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if P == 0 {
		goto g
	}
	d = P
m:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if k == d {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aH&1 != 0 {
		goto E
	}
	U = k
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(l == d)
	if l == d {
		n = V
		goto h
	}
	if l != 0 {
		U = l
		goto F
	}
	n = V
h:
	W = n
G:
	if W != 0 {
		goto a
	}
g:
	g = g + 8
	goto B
C:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	m.StepsLeft = b - 1
	az = Fn3241(m, aw, ay)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		goto g
	}
	goto a
b:
	m.StepsLeft = b
	return 0
D:
	aC = *(*int32)(unsafe.Add(a, _consts[77]))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(int32(uint32(L-1)>>2)) < uint32(aC) {
		goto H
	}
I:
	m.StepsLeft = b - 1
	O = Fn3209(m, j, 0, 128)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if O != 0 {
		d = O
		goto m
	}
	goto g
H:
	aD = *(*int32)(unsafe.Add(a, _consts[65]))
	N = *(*int32)(unsafe.Add(a, uint32(aD+L)))
	if N != 0 {
		d = N
		goto m
	}
	goto I
E:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if Q == 0 {
		goto J
	}
	R = Q + 1
	y = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = R - 1
	S = 0
	T = base.B2i32(z != S)
	if z == S {
		n = T
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+288))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+y)))
	if aJ != d {
		R = z
		y = y + 4
		goto K
	}
	n = T
	goto h
J:
	W = 0
	goto G
q:
	aL = *(*int32)(unsafe.Add(a, _consts[77]))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(int32(uint32(X-1)>>2)) < uint32(aL) {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Z = Fn3209(m, o, 0, 128)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if Z != 0 {
		e = Z
		goto j
	}
	goto c
L:
	aM = *(*int32)(unsafe.Add(a, _consts[65]))
	Y = *(*int32)(unsafe.Add(a, uint32(aM+X)))
	if Y != 0 {
		e = Y
		goto j
	}
	goto M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if ab == 0 {
		goto N
	}
	ac = ab + 1
	A = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = ac - 1
	ad = 0
	ae = base.B2i32(B != ad)
	if B == ad {
		r = ae
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+288))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+A)))
	if aS != e {
		ac = B
		A = A + 4
		goto O
	}
	r = ae
	goto e
N:
	ah = 0
	goto t
u:
	i = 0
	m.StepsLeft = b - 1
	aT = Fn769(m, c, i, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT != 0 {
		goto a
	}
	goto v
d:
	a6 = *(*int32)(unsafe.Add(a, _consts[60]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	m.StepsLeft = b - 1
	a9 = Fn3229(m, C, c, int32(uint32(a8)>>31), 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 0 {
		goto a
	}
	goto l
n:
	if f == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if s == f {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a3&1 != 0 {
		goto P
	}
	am = s
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = base.B2i32(t == f)
	if t == f {
		u = an
		goto i
	}
	if t != 0 {
		am = t
		goto Q
	}
	u = an
i:
	ao = u
R:
	if ao != 0 {
		goto a
	}
	goto d
k:
	f = 0
	goto n
S:
	f = F
	goto n
f:
	goto S
x:
	aY = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = aY
	goto f
y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aZ != 1 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a0 != 0 {
		F = 0
		goto f
	}
	goto z
P:
	ai = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if ai == 0 {
		goto T
	}
	aj = ai + 1
	G = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = aj - 1
	ak = 0
	al = base.B2i32(H != ak)
	if H == ak {
		u = al
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+288))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+G)))
	if a5 != f {
		aj = H
		G = G + 4
		goto U
	}
	u = al
	goto i
T:
	ao = 0
	goto R
}
func Fn4079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, F, G, H, d, n, I, J, K, u, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, v, Y, Z, o, aa, i, w, ab, ac int32
	var x, ad, ae, f, j, af, k, p, q, ag, r, ah, ai, aj, y, ak int32
	var al, s, z, A, l, e, B, C, g, am, t, an, D, ao, E, ap int32
	var aq, ar, as int32
	_, _, _, _, _ = H, N, P, T, V
	c = *(*int32)(unsafe.Add(a, _consts[78]))
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+68))
	i = base.I32_div_s(c-aa, int32(28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if base.B2i32(w != 127)&base.B2i32(w != 70) != 0 {
		f = i
		j = o
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ab&1 == 0 {
		f = i
		j = o
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = ac + i
	m.StepsLeft = b - 1
	Fn3286(m, l0, i, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x
	j = ae
e:
	af = *(*int32)(unsafe.Add(a, uint32(j)+92))
	k = 0
	p = -1
	q = 12
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == af {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+100))
	r = ag + q
	ah = *(*int32)(unsafe.Add(a, uint32(r-12)))
	if uint32(f) < uint32(ah) {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if uint32(ai) <= uint32(f) {
		goto i
	}
j:
	y = k
k:
	k = k + 1
	p = y
	q = q + 16
	goto h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto l
	}
	v = -1
	m.StepsLeft = b - 1
	Y = Fn4080(m, l0, l1, v, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return Y
l:
	F = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+26)))
	if G&4 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = h
n:
	goto c
m:
	H = 12716200
	d = *(*int32)(unsafe.Add(a, _consts[66]))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[62])) = I
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, _consts[61])) = J
	*(*int32)(unsafe.Add(a, _consts[66])) = n
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = K - d
	if u == 16384 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, _consts[67]))
	if 31 < uint32(R) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[68]))
	if u == S {
		T = 12717308
		U = *(*int32)(unsafe.Add(a, _consts[69]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
		*(*int32)(unsafe.Add(a, _consts[69])) = d
		V = 12717312
		W = *(*int32)(unsafe.Add(a, _consts[67]))
		*(*int32)(unsafe.Add(a, _consts[67])) = W + 1
		goto c
	}
g:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	L = *(*int32)(unsafe.Add(a, _consts[70]))
	if 31 < uint32(L) {
		goto g
	}
	N = 12717316
	O = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, _consts[71])) = d
	P = 12717320
	Q = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = Q + 1
	goto c
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn3285(m, l0, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if al&6 == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	z = s - 54
	if int32(1)<<(uint(z)%32)&262147 != 0 {
		goto q
	}
	A = 0
r:
	if A|(base.B2i32(s == 109)|base.B2i32(uint32(s-146) < 2)) != 0 {
		goto b
	}
	l = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if uint32(e-16) < 6 {
		g = l
		goto d
	}
	B = e - 122
	if int32(1)<<(uint(B)%32)&67174403 != 0 {
		goto s
	}
	C = 0
t:
	if base.B2i32(uint32(e-114) < 2)|C != 0 {
		g = l
		goto d
	}
	switch e - 194 {
	case 0, 2:
		g = l
		goto d
	case 1:
		goto u
	default:
	}
	if base.B2i32(e == 48)|base.B2i32(e == 154)|(base.B2i32(e == 180)|base.B2i32(e == 189)) != 0 {
		g = l
		goto d
	}
u:
	g = 0
d:
	if g != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if an == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ao - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	ar = Fn4080(m, l0, l1, p, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b
	return ar
f:
	goto p
i:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aj) < uint32(f) {
		y = p
		goto k
	}
	goto j
q:
	A = base.B2i32(uint32(z) <= 18)
	goto r
s:
	C = base.B2i32(uint32(B) <= 26)
	goto t
}
func Fn4080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, e, c, i, p, j, k, f, q, G, H, I, J, r, K, s int32
	var L, t, N, O, u, v, w, P, Q, R, S, x, T, U, V, W int32
	var X, y, Y, z, A, Z, h, B, C, aa, ab, ac, l, ad, ae, g int32
	var af, D, ag, ah, ai, aj, ak, d, al, am, an, ao, n, ap, aq, ar int32
	var as, at, o, E, au, av int32
	_ = T
	F = *(*int32)(unsafe.Add(a, _consts[57]))
	e = l2<<4 | 8
	c = F
	i = l2 + 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[63]))
	if al == -1 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[74]))
	if l0 != am {
		goto c
	}
	m.StepsLeft = b - 1
	Fn146(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3286(m, l0, l3, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ap&1 != 0 {
		goto i
	}
	if n != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	as = Fn3659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = as
d:
	m.StepsLeft = b
	return o
e:
	m.StepsLeft = b - 1
	au = Fn3293(m, l0, E)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b
	return au
h:
	p = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+100))
	f = k + e
	q = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if base.B2i32(c == p)|base.B2i32(uint32(q) <= uint32(l3)) == p {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(l3) < uint32(s) {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(z) < uint32(l3) {
		d = c
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(A+z*28)+4))
	h = l0 + Z
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B == -1 {
		goto f
	}
	C = A + B*28
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C)+26)))
	if aa&6 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	Fn4647(m, l0+ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		d = c
		goto b
	}
	if c != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = l
	d = l
b:
	e = e - 16
	c = d
	i = i - 1
	goto g
l:
	m.StepsLeft = b - 1
	Fn3286(m, l0, l3, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+68))
	J = *(*int32)(unsafe.Add(a, uint32(e+k-4)))
	r = I + J*28
	K = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if K != 1 {
		o = r
		goto d
	}
	E = r
	goto e
a:
	m.StepsLeft = b
	return 0
m:
	if c != 0 {
		goto o
	}
	u = f
	v = s
	w = j
p:
	P = *(*int32)(unsafe.Add(a, uint32(w)+68))
	Q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q*28)+4))
	m.StepsLeft = b - 1
	Fn3286(m, l0, l3, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = l0 + R
	T = 12716568
	U = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = -1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	y = W + X*28
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if Y == 1 {
		E = y
		goto e
	}
	o = y
	goto d
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L == 12621836 {
		d = c
		goto b
	}
	t = e + k
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = t
	v = N
	w = O
	goto p
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(ad == 12621836) == 0 {
		goto q
	}
r:
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	D = af - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ah&-1008 != 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = c
	goto b
t:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn497(m, c, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = c
	goto b
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(ae == 12622168) == 0 {
		goto t
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn4369(m, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = c
	goto b
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[60])) = aq
	m.StepsLeft = b - 1
	Fn198(m, n, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	goto k
}
func Fn4111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, z, A, B, C, D, f, l, E, F, G, d, n, H, I int32
	var h, J, o, K, p, L, N, e, O, P, q, Q, i, R, r, S int32
	var s, T, U, g, j, V, t, W, X, k, Y, u, Z, v, aa, ab int32
	var ac, w, ad, ae, x int32
	var af, ag int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if y&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+56)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+72)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + D
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if F&16 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 10 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = w
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	z = Fn4101(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = b
		return z
	}
a:
	m.StepsLeft = b
	return 0
e:
	if l == 12 {
		goto i
	}
	d = f
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H == 1 {
		goto k
	}
	if n != 10 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	q = N
n:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	s = S - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	d = G
	goto j
l:
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	q = e
	goto n
k:
	if n == 10 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8567243, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	if o&65280 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	if t&65280 != 0 {
		goto o
	}
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Y == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Z - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	goto p
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + ae
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1
	goto h
}
func Fn4118(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, y, z, A, B, C, n, d, g, D, E, e, F, G, H, I int32
	var f, o, h, i, J, p, K, L, N, q, O, r, P, Q, s, R int32
	var j, k, S, t, T, U, l, V, u, W, v, X, Y, Z, w, aa int32
	var ab, ac, x int32
	var ad, ae int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if y&2 != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+56)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+72)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	if E&16 != 0 {
		goto g
	}
	if g == 0 {
		goto h
	}
	f = d
	o = g
i:
	if o&255 == 10 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if N == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + R
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if t&65280 != 0 {
		goto k
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if V == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	Fn4646(m, X)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if Z != 4 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w <= aa {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
d:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
f:
	m.StepsLeft = c - 1
	z = Fn4101(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = c
		return z
	}
a:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	goto b
o:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	s = Q
	goto e
g:
	if g == 10 {
		goto o
	}
	if g == 0 {
		goto p
	}
q:
	m.StepsLeft = c - 1
	e = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	ad = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
	s = e
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto q
h:
	m.StepsLeft = c - 1
	Fn3270(m, n, l0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	f = 12715888
	o = I
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if p&65280 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	goto b
k:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1
	goto n
}
func Fn4120(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, B, C, D, E, F, o, d, g, G, H, e, I, J, K, L int32
	var f, p, i, j, N, q, O, P, Q, r, R, s, S, T, t, u int32
	var v, w, U, V, k, x, W, h, l, X, n, Y, Z, y, z, aa int32
	var ab, ac, A int32
	var ad, ae int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if B&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+56)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+72)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if H&16 != 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
	f = d
	p = g
h:
	if p&255 == 10 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if Q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if w == 0 {
		goto j
	}
	k = v
	x = w
k:
	if x&255 == 10 {
		goto l
	}
	h = k
m:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if n&65280 != 0 {
		goto n
	}
	y = n
o:
	if y&255 != 4 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z <= aa {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	C = Fn4101(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = c
		return C
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	goto b
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	t = T
	goto d
f:
	if g == 10 {
		goto r
	}
	if g == 0 {
		goto s
	}
t:
	m.StepsLeft = c - 1
	e = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	ad = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
	t = e
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto t
g:
	m.StepsLeft = c - 1
	Fn3270(m, o, l0)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	f = 12715888
	p = L
	goto h
i:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if q&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
	goto b
j:
	m.StepsLeft = c - 1
	Fn3270(m, u, l0)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	k = 12715888
	x = V
	goto k
l:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	h = W + 8
	goto m
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	y = Z
	goto o
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1
	goto q
}
func Fn4156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, o, p, H, I, q, J, K, L, i, N, r, O, s int32
	var P, Q, R, t, S, T, U, j, V, u, W, v, X, Y, Z, aa int32
	var e, w, f, ab, g, x, ac, ad, ae, y, k, af, ag, ah, l, ai int32
	var z, aj, A, ak, al, am, c, h, an, d, ao, ap, aq, ar, B, as int32
	var at, au, n, av, C, aw, D, ax, ay, az, aA int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch E {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+Z)))
	e = aa
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if f&6|base.B2i32(f == 8) == 0 {
		goto i
	}
	g = l0 + w
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x == 6 {
		goto k
	}
	if base.B2i32(f != 8)|x != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if ae == 6 {
		goto m
	}
	y = 12715888
n:
	m.StepsLeft = b - 1
	k = Fn4668(m, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if k != 0 {
		c = k
		h = k
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ag&6 == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aj - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	t = Fn3216(m, 0, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if t != 0 {
		e = t
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if T&6 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if V == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(F+G)))
	if o != 0 {
		e = o
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	q = Fn3219(m, H, I, 512)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if q != 0 {
		e = q
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if K&6 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if N == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	s = O - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
c:
	an = m.G0
	d = an - 16
	m.G0 = d
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8620952, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	m.G0 = d + 16
	if c == 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aq&64 != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ar - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
e:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if at&6 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if av == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aw - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
f:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return az + 28
i:
	if f != 1 {
		g = 0
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	c = 0
	h = ab
	goto c
k:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	h = ac
	goto c
m:
	am = *(*int32)(unsafe.Add(a, _consts[79]))
	c = 0
	h = am
	goto c
l:
	y = g
	goto n
}
func Fn4226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, v, j, k, w, x, y, z, h, A, l, B, C, D, E, n int32
	var F, G, H, I, f, J, K, o, L, p, N, O, q, e, P, r int32
	var Q, R, S, s, g, T, t, U, V, W, X, Y, Z, d, i, aa int32
	var ab, ac, u, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	_, _, _, _, _ = Z, ae, ag, ak, am
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = c + 16
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if D&8 != 0 {
		goto f
	}
	n = 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+104))
	m.StepsLeft = b - 1
	Fn559(m, l0+z, A, l, B, C, c+48, n, F, G, l1+20, h, v+j&-4, y, j&3, w)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if I&8 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if J&64 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if N&4 != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q&2097152 != 0 {
		goto j
	}
	if q&4194304 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = s - 48
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(s-44)))
	if V&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if Y&4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = c
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap + 28
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = E
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn4422(m, p)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	r = P - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn4369(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
l:
	Z = 12716200
	d = *(*int32)(unsafe.Add(a, _consts[66]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[62])) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, _consts[61])) = ab
	*(*int32)(unsafe.Add(a, _consts[66])) = i
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = ac - d
	if u == 16384 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, _consts[67]))
	if 31 < uint32(ai) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[68]))
	if u == aj {
		ak = 12717308
		al = *(*int32)(unsafe.Add(a, _consts[69]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
		*(*int32)(unsafe.Add(a, _consts[69])) = d
		am = 12717312
		an = *(*int32)(unsafe.Add(a, _consts[67]))
		*(*int32)(unsafe.Add(a, _consts[67])) = an + 1
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
n:
	ad = *(*int32)(unsafe.Add(a, _consts[70]))
	if 31 < uint32(ad) {
		goto e
	}
	ae = 12717316
	af = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	*(*int32)(unsafe.Add(a, _consts[71])) = d
	ag = 12717320
	ah = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = ah + 1
	goto d
}
func Fn4227(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, j, v, w, x, y, h, z, k, A, B, C, D, l, E int32
	var F, G, f, H, I, n, J, o, K, L, p, e, N, q, O, P int32
	var Q, r, g, R, s, S, T, U, V, W, X, d, i, Y, Z, aa int32
	var t, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	_, _, _, _, _ = X, ac, ae, ai, ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = c + 16
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if C&8 != 0 {
		goto f
	}
	l = 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+104))
	m.StepsLeft = b - 1
	Fn559(m, l0+y, z, k, A, B, c+48, l, 0, E, l1+20, h, u+j&-4, x, j&3, v)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if G&8 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if H&64 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if K&4 != 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p&2097152 != 0 {
		goto j
	}
	if p&4194304 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = r - 48
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(r-44)))
	if T&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if W&4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = c
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return an + 28
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	l = D
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn4422(m, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn4369(m, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
l:
	X = 12716200
	d = *(*int32)(unsafe.Add(a, _consts[66]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[62])) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, _consts[61])) = Z
	*(*int32)(unsafe.Add(a, _consts[66])) = i
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = aa - d
	if t == 16384 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, _consts[67]))
	if 31 < uint32(ag) {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[68]))
	if t == ah {
		ai = 12717308
		aj = *(*int32)(unsafe.Add(a, _consts[69]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
		*(*int32)(unsafe.Add(a, _consts[69])) = d
		ak = 12717312
		al = *(*int32)(unsafe.Add(a, _consts[67]))
		*(*int32)(unsafe.Add(a, _consts[67])) = al + 1
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
n:
	ab = *(*int32)(unsafe.Add(a, _consts[70]))
	if 31 < uint32(ab) {
		goto e
	}
	ac = 12717316
	ad = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	*(*int32)(unsafe.Add(a, _consts[71])) = d
	ae = 12717320
	af = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = af + 1
	goto d
}
func Fn4361(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, Q, c, R, d, S, T, n, U, s, o, p, t, V, e, W int32
	var u, v, w, x, i, g, y, X, z, Y, Z, q, A, B, aa, ab int32
	var C, ac, D, ad, E, F, ae, af, ag, ah, r, f, G, ai, H, aj int32
	var ak, j, I, al, J, K, k, L, am, h, an, N, O, ao, ap, P int32
	var aq, ar, as, at int32
	l = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(R)+192))
	if d == l {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741823 < uint32(S) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[51]))
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&6 == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	if U != 0 {
		goto g
	}
	if n&4 != 0 {
		goto h
	}
	E = 8581714
i:
	if n&1 != 0 {
		goto j
	}
	F = E
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8588717, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn4466(m, 16, 8485523, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah + 1
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	if r != 0 {
		goto m
	}
	k = 0
	L = l
n:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
	m.StepsLeft = b - 1
	Fn3205(m, d, l0, am, h, h, h, h, h)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if k == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	if N != 0 {
		goto o
	}
p:
	O = *(*int32)(unsafe.Add(a, _consts[57]))
	if O != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = k
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = ap - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	if P == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ar&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto a
g:
	s = 12716208
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(s)))
	if o == 0 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != 0 {
		goto u
	}
v:
	s = o + 32
	goto s
w:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == W {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&4 != 0 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v != 0 {
		goto y
	}
	w = d
z:
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = x
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto B
	}
	if e != i {
		goto C
	}
	z = 1
D:
	if z != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = Z
E:
	if q&4 != 0 {
		goto F
	}
	A = 8581714
G:
	if q&1 != 0 {
		goto H
	}
	B = A
I:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if e != 0 {
		goto J
	}
	C = 12714048
K:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	if e != 0 {
		goto L
	}
	D = 8549784
M:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619266, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
f:
	goto w
t:
	e = 0
	goto f
u:
	t = *(*int32)(unsafe.Add(a, uint32(p)+12))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if t|base.B2i32(V != 1) != 0 {
		e = t
		goto f
	}
	goto v
x:
	q = u
	goto E
y:
	w = v
	goto z
C:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i = Y
	goto A
B:
	g = e
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 0
	if base.B2i32(g == y)|base.B2i32(x == g) != 0 {
		z = base.B2i32(g != y)
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = X
	goto N
F:
	A = 8540116
	goto G
H:
	B = 8606182
	goto I
J:
	C = e + 4
	goto K
L:
	D = 8721650
	goto M
b:
	m.StepsLeft = b
	return
h:
	E = 8540116
	goto i
j:
	F = 8606182
	goto k
m:
	if l0 == r {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if f != 0 {
		goto O
	}
	J = r
	K = l
P:
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	k = J
	L = K
	goto n
O:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G == 0 {
		j = f
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ai == 1 {
		j = f
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+24)))
	if aj == 149 {
		j = f
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = 12716576
	ak = *(*int32)(unsafe.Add(a, _consts[60]))
	j = ak
d:
	I = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	al = *(*int32)(unsafe.Add(a, _consts[57]))
	J = al
	K = I
	goto P
o:
	*(*int32)(unsafe.Add(a, uint32(N))) = 12716576
	*(*int32)(unsafe.Add(a, _consts[78])) = L
	goto p
q:
	m.StepsLeft = b - 1
	Fn497(m, O, k)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto e
r:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, l, B, C, D, E, F, G, n, H, c, e, I, J, K int32
	var o, L, N, O, f, P, p, q, Q, R, S, g, T, r, s, U int32
	var V, W, h, X, Y, t, Z, aa, ab, i, ac, ad, j, ae, u, af int32
	var ag, d, ah, v, ai, aj, ak, k, al, am, w, x, an, ao, y, ap int32
	var aq, ar int32
	var as, at int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if A != 253 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(F) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ao != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 32
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	m.StepsLeft = b
	return 0
d:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+56))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = b
		return D
	}
a:
	m.StepsLeft = b
	return 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	n = Fn4575(m, 12716524, G)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	c = H
h:
	e = 12717112
	I = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[81])) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= J {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != 0 {
		goto l
	}
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if Y != 0 {
		goto n
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j != 0 {
		goto p
	}
q:
	u = l0 + 32
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	d = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u+ag<<4) <= uint32(d) {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if ah != 0 {
		goto s
	}
t:
	d = d + 16
	goto r
g:
	c = 0
	goto h
c:
	x = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	an = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (an - x) >> 4
	m.StepsLeft = b
	return w
b:
	w = 0
	goto c
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, _consts[81]))
	L = *(*int32)(unsafe.Add(a, _consts[82]))
	if o == L {
		goto u
	}
	f = o
v:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	P = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = P + 16
	goto b
u:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[81]))
	f = O
	goto v
j:
	q = *(*int32)(unsafe.Add(a, _consts[81]))
	Q = *(*int32)(unsafe.Add(a, _consts[82]))
	if q == Q {
		goto w
	}
	g = q
x:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	T = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = T + 16
	goto k
w:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	g = S
	goto x
l:
	s = *(*int32)(unsafe.Add(a, _consts[81]))
	U = *(*int32)(unsafe.Add(a, _consts[82]))
	if s == U {
		goto y
	}
	h = s
z:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	X = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = X + 16
	goto m
y:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[81]))
	h = W
	goto z
n:
	t = *(*int32)(unsafe.Add(a, _consts[81]))
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	if t == Z {
		goto A
	}
	i = t
B:
	as = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(i))) = as
	ad = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = ad + 16
	goto o
A:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[81]))
	i = ab
	goto B
p:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ae != 0 {
		w = j
		goto c
	}
	goto q
s:
	v = *(*int32)(unsafe.Add(a, _consts[81]))
	ai = *(*int32)(unsafe.Add(a, _consts[82]))
	if v == ai {
		goto C
	}
	k = v
D:
	at = *(*int64)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(k))) = at
	am = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = am + 16
	goto t
C:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[81]))
	k = ak
	goto D
f:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b
	return ap
}
func Fn4524(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, g, y, f, z, A, B, h, C, e, i, j, D int32
	var E, F, k, l, G, H, I, n, J, K, L, o, p, N, d, q int32
	var O, P, Q, R, S, r, s, T, t, u, U, V int32
	_ = z
	v = m.G0
	c = v - 48
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w&8 != 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) <= uint32(K) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(l1) < 9 {
		d = 8
		goto c
	}
	if 33554433 <= uint32(l1) {
		goto h
	}
	d = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
c:
	q = d << 5
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	R = Fn4978(m, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = R
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	s = r + d<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0 - d<<1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = T * 24
	if t != 0 {
		goto k
	}
l:
	u = L<<2 + o
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if U&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, u)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	Fn4519(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x) < uint32(l1) {
		goto o
	}
p:
	m.StepsLeft = b - 1
	z = Fn4513(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
o:
	if uint32(l1) < 9 {
		f = 8
		goto d
	}
	if 33554433 <= uint32(l1) {
		goto q
	}
	f = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	g = 0
	m.StepsLeft = b - 1
	Fn4925(m, g, 8688086, c+32)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		f = g
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) <= uint32(B) {
		goto b
	}
	if uint32(l1) < 9 {
		e = 8
		goto e
	}
	if 33554433 <= uint32(l1) {
		goto r
	}
	e = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if D&128 != 0 {
		goto s
	}
	k = i << 2
	l = 4
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	H = Fn4980(m, j+k, e<<(uint(l)%32)|8, G<<(uint(l)%32)-k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = H
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n - J<<2
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	h = 0
	m.StepsLeft = b - 1
	Fn4925(m, h, 8688086, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = h
	goto e
s:
	m.StepsLeft = b - 1
	E = Fn4985(m, j+i<<2, e<<4|8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = E
	goto t
h:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	p = 0
	m.StepsLeft = b - 1
	Fn4925(m, p, 8688086, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = p
	goto c
i:
	m.StepsLeft = b - 1
	P = Fn4928(m, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = P
	goto j
k:
	base.MemoryCopy(m, s, o, t)
	goto l
m:
	m.StepsLeft = b - 1
	Fn10608(m, u)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn4555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, G, o, H, I, J, c, K, L, N, O, P, d, Q, R int32
	var S, T, U, V, W, g, X, Y, p, Z, aa, q, ab, r, s, e int32
	var ac, ad, ae, af, ag, ah, t, u, v, f, ai, w, aj, ak, al, x int32
	var y, am, z, A, B, C, h, i, D, E, F, an, j, k int32
	_, _, _, _, _ = I, L, O, Z, ag
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&4 != 0 {
		goto h
	}
	if l&8 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = q + (ab|l1)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != -1 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ae) < uint32(af) {
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn4540(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = t * 24
	f = u + v
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = (ai | l1) << 2
	aj = *(*int32)(unsafe.Add(a, uint32(u+w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ak+w))) = v
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if al <= l1 {
		goto l
	}
m:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	j = f
n:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	k = j
d:
	m.StepsLeft = b
	return k
c:
	z = l1 << 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(B) {
		goto e
	}
	C = B << 4
	h = z - C
	i = C + A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	D = 16
	h = h - D
	i = i + D
	goto o
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(n) {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(K) <= uint32(int32(uint32(c)>>1)) {
		goto f
	}
	m.StepsLeft = b - 1
	L = Fn4511(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = G + l1<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if H != 0 {
		k = o
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	if uint32(c) <= uint32(n) {
		goto q
	}
r:
	m.StepsLeft = b - 1
	O = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto r
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(d) {
		goto s
	}
	m.StepsLeft = b - 1
	Z = Fn4517(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Q&128 != 0 {
		goto t
	}
	if d == 8 {
		goto u
	}
	m.StepsLeft = b - 1
	V = Fn4978(m, d<<4|8)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = V
g:
	X = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = g - Y<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(p-8))) = -1
	goto c
t:
	m.StepsLeft = b - 1
	R = Fn4928(m, d<<4|8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
	goto g
u:
	m.StepsLeft = b - 1
	T = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = T
	goto g
k:
	e = s + q
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l1 == ac {
		goto v
	}
w:
	r = e + 12
	goto j
v:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ad == 0 {
		k = e
		goto d
	}
	goto w
l:
	x = l1 + 1
	if x < l1 {
		goto x
	}
	y = x
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	goto m
x:
	y = 2147483647
	goto y
e:
	E = 1
	F = l1 + E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an + E
	j = z + A
	goto n
}
func Fn4660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, c, e, w, x, y, z, A, B, h, C, k, D, E, n int32
	var o, F, G, p, i, q, H, I, J, K, r, L, N, O, P, Q int32
	var R, S, T, U, V, W, s, X, d int32
	var f, t, l, u, g float64
	j = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	e = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch w - 3 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
	d = j
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
f:
	d = 1
	goto a
m:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	e = X + 8
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(r)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+72))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, r, c+8, 4)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == -1 {
		goto n
	}
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if W != 4 {
		goto p
	}
	s = V
q:
	d = s
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	d = base.B2i32(K != 0)
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < D {
		d = j
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = 0
	m.StepsLeft = b - 1
	o = Fn4653(m, k+16, E, c+28, c+8, 1, n, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	switch o {
	case 0:
		d = o
		goto a
	default:
	case 4:
		goto r
	}
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		i = j
		goto c
	}
	if base.F64_lt(g, float64(-2.147483648e+09))|base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto s
	}
	i = base.I32_trunc_sat_f64_s(g)
c:
	q = 0
	if base.B2i32(l1 == q)|base.F64_eq(g, base.F64_convert_i32_s(i)) == q {
		goto t
	}
u:
	d = i
	goto a
h:
	f = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		goto v
	}
	if base.F64_lt(f, float64(-2.147483648e+09))|base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto w
	}
	h = base.I32_trunc_sat_f64_s(f)
d:
	if base.B2i32(l1 == 0)|base.F64_eq(base.F64_convert_i32_s(h), f) != 0 {
		d = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn4657(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = h
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	d = z
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d = y
	goto a
v:
	m.StepsLeft = b - 1
	Fn4656(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		h = 0
		goto d
	}
b:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn4656(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	t = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), t)), f)
	if base.F64_lt(l, float64(0)) != 0 {
		goto x
	}
	u = l
y:
	h = base.I32_trunc_sat_f64_u(u)
	goto d
x:
	u = base.F64_add(base.F64_ceil(l), t)
	goto y
r:
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = G
	goto a
s:
	if base.F64_gt(g, float64(0)) != 0 {
		goto z
	}
	p = -2147483648
A:
	i = p
	goto c
z:
	p = 2147483647
	goto A
t:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4658(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto u
n:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8456687, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto o
p:
	s = 1
	goto q
}
func Fn4688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, A, g, c, B, C, D, E, h, F, G, p, q, l, H, I int32
	var i, J, f, r, K, L, N, O, s, P, Q, R, S, t, T, U int32
	var u, v, V, w, n, W, X, Y, Z, x, j, aa, e int32
	var d, y, o, z float64
	k = 0
	A = m.G0
	g = A - 16
	m.G0 = g
	c = l1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch B - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	case 4:
		goto k
	case 6:
		goto l
	}
d:
	if l0 != c {
		goto m
	}
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 10 {
		goto o
	}
	w = c
	n = u
p:
	switch n {
	case 0:
		x = 8510066
		goto e
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	Z = Fn667(m, n)
	a = m.M
	b = m.StepsLeft
	j = Z
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	m.StepsLeft = b - 1
	Fn4472(m, 8456917, g)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	e = -1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	t = *(*int32)(unsafe.Add(a, uint32(S)+92))
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	T = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, 13, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		e = k
		goto a
	}
	goto d
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	c = Q + 8
	goto g
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if l == 1 {
		goto t
	}
	m.StepsLeft = b - 1
	i = Fn4978(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	f = 16
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(f-16) < uint32(K) {
		goto v
	}
	s = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(P+f))) = uint8(s)
	e = s
	goto a
i:
	d = *(*float64)(unsafe.Add(a, uint32(c)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto w
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto x
	}
	h = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(h)) == 0 {
		goto y
	}
z:
	G = *(*int32)(unsafe.Add(a, _consts[57]))
	if G != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = h ^ -1
	e = k
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = C ^ -1
	e = k
	goto a
w:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		h = 0
		goto f
	}
b:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	y = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), y)), d)
	if base.F64_lt(o, float64(0)) != 0 {
		goto B
	}
	z = o
C:
	h = base.I32_trunc_sat_f64_u(z)
	goto f
B:
	z = base.F64_add(base.F64_ceil(o), y)
	goto C
y:
	m.StepsLeft = b - 1
	Fn4657(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto z
A:
	p = -1
	if l0 == c {
		e = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = p
	goto a
t:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	I = *(*int32)(unsafe.Add(a, uint32((H^255)<<2)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	e = 0
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+r))))
	O = N ^ -1
	*(*uint8)(unsafe.Add(a, uint32(L+f))) = uint8(O)
	f = f + 1
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = V
	goto p
e:
	j = x
	goto c
r:
	x = 8535465
	goto e
q:
	j = 8542427
	goto c
s:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j = Y + 16
	goto c
}
func Fn5205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, y, z, k, A, B, c, C, D, f, g, E, h, F, G int32
	var H, l, I, n, o, p, J, q, i, r, K, s, t, u, L, v int32
	var N, j, w, O, P, Q, R, S, T, U, V int32
	var d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if e != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	k = m.T0[z].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto e
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if D == 0 {
		goto b
	}
	f = l2 + l3
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 7 < l3 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if E&1 != 0 {
		goto l
	}
	if 3 < l3 {
		goto c
	}
	switch g - 34 {
	case 0, 5:
		goto f
	default:
	case 26:
		goto m
	}
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	o = n - 9
	if int32(1)<<(uint(o)%32)&8388611 != 0 {
		goto n
	}
	p = 0
o:
	if p == 0 {
		goto p
	}
	if base.B2i32(g != 60)|base.B2i32(59 < l3) != 0 {
		goto b
	}
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if J == 33 {
		goto b
	}
	if 2 <= l3 {
		goto r
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	v = Fn5506(m, L, l2, l3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if v != 0 {
		j = v
		goto d
	}
h:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = y - 1
	c = e
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	P = *(*int32)(unsafe.Add(a, _consts[87]))
	if P == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, _consts[88]))
	if Q == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
j:
	m.StepsLeft = b
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10465352
	m.StepsLeft = b - 1
	w = Fn5021(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	if w != 0 {
		goto i
	}
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10465352
	goto i
l:
	h = c + 44
	if l3 != 0 {
		goto s
	}
t:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+h))) = uint8(F)
	j = h
	goto d
s:
	base.MemoryCopy(m, h, l2, l3)
	goto t
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	l = Fn5506(m, H, l2, l3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l != 0 {
		j = l
		goto d
	}
	goto h
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if G == 33 {
		goto c
	}
	goto f
n:
	p = base.B2i32(uint32(o) <= 23)
	goto o
p:
	if base.B2i32(n != 13)|base.B2i32(59 < l3) != 0 {
		goto b
	}
	if g == 60 {
		goto q
	}
	goto b
r:
	q = 1
	i = l2 + q
	r = l3 - q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = K - 9
	if base.B2i32(23 < uint32(s))|base.B2i32(int32(1)<<(uint(s)%32)&8388627 == 0) != 0 {
		goto b
	}
	t = 1
	u = r - t
	if u != 0 {
		i = i + t
		r = u
		goto u
	}
	goto g
	goto g
}
func Fn5220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, f, C, v, Z, D, aa, g, l, c, o, p, ab, ac, ad, h int32
	var w, ae, af, q, ag, x, E, F, G, H, ah, ai, aj, I, ak, J int32
	var K, d, i, y, z, e, L, N, al, O, am, j, P, r, an, ao int32
	var ap, k, A, aq, ar, s, as, B, Q, R, S, T, at, au, av, aw int32
	var U, ax, ay, V, W, t, u, n int32
	var X int64
	_ = ai
	Y = m.G0
	f = Y - 128
	m.G0 = f
	if l2 != 0 {
		goto j
	}
	C = 32
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+20))
	D = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+52))
	g = D
	l = Z - D
	c = 0
	o = aa & 64
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto m
	}
	if 31 < uint32(l) {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = g
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+52)))
	if ab&64 != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if g-ac < 501 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if 499 < ad-g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = ae - af
	if uint32(q) < 81 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)+16))
	m.StepsLeft = b - 1
	x = Fn5127(m, ag, q-80)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto o
	}
	H = q
p:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+16))
	m.StepsLeft = b - 1
	Fn5139(m, ah, h, H)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	ai = Fn6020(m, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = ak - J
	d = J
	i = K
	y = base.B2i32(l == K)
g:
	if i == 0 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = base.I32_extend8_s(z)
	if c != 0 {
		goto q
	}
	if e == 0 {
		goto d
	}
	if e < 0 {
		goto r
	}
s:
	if uint32((e-65)&255) < 26 {
		goto t
	}
	V = e
u:
	*(*uint8)(unsafe.Add(a, uint32(f+16+c))) = uint8(V)
	W = 1
	u = c + W
	n = W
f:
	g = d + n
	l = i - n
	c = u
	o = y
	goto l
j:
	C = 61
	goto k
m:
	d = g
	i = l
	y = o
	goto g
n:
	d = g
	i = l
	y = o
	goto g
o:
	E = *(*int32)(unsafe.Add(a, uint32(h)+36))
	F = E + x
	if uint32(F) < uint32(E) {
		goto v
	}
	G = F
w:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = G
	H = q - x
	goto p
v:
	G = -1
	goto w
b:
	m.StepsLeft = b
	return
e:
	u = t
	n = 1
	goto f
x:
	if 99 < c {
		t = c
		goto e
	}
	goto s
d:
	U = f + 16 + c
	ax = 49135
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(ax)
	ay = 189
	*(*uint8)(unsafe.Add(a, uint32(U+2))) = uint8(ay)
	t = c + 3
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r)+52)))
	if an&64 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if d-ao < 501 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if 499 < ap-d {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = aq - ar
	if uint32(s) < 81 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	B = Fn5127(m, as, s-80)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto y
	}
	T = s
z:
	at = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	Fn5139(m, at, k, T)
	a = m.M
	b = m.StepsLeft
c:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	m.StepsLeft = b - 1
	Fn5508(m, f+8, au, f+16, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	if uint64(X) <= 4294967295 {
		goto A
	}
B:
	m.G0 = f + 128
	m.StepsLeft = b
	return
i:
	P = c + j
	if 100 < P {
		u = c
		n = j
		goto f
	}
	if j != 0 {
		goto C
	}
D:
	u = P
	n = j
	goto f
r:
	m.StepsLeft = b - 1
	O = Fn5233(m, l1, d, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if O <= 0 {
		goto d
	}
	j = O
	goto i
E:
	if 0 <= e {
		goto x
	}
	m.StepsLeft = b - 1
	N = Fn5233(m, l1, d, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if 0 < N {
		j = N
		goto i
	}
	if 97 < c {
		t = c
		goto e
	}
	goto d
q:
	L = z - 47
	if base.B2i32(L == 0)|base.B2i32(L == 15)|(base.B2i32(e != 11)&base.B2i32(uint32((e-9)&255) < 5)|(base.B2i32(e == 32)|base.B2i32(z == C))) != 0 {
		goto h
	}
	if e != 0 {
		goto E
	}
	if c <= 97 {
		goto d
	}
	t = c
	goto e
C:
	base.MemoryCopy(m, f+16+c, d, j)
	goto D
y:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+36))
	R = Q + B
	if uint32(R) < uint32(Q) {
		goto F
	}
	S = R
G:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = S
	T = s - B
	goto z
F:
	S = -1
	goto G
A:
	m.StepsLeft = b - 1
	Fn6013(m, l1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto B
t:
	V = e | 32
	goto u
}
func Fn5230(m *base.Module) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, v, b, w, j, x, k, y, g, z, l, n, c, A, h, o int32
	var B, p, C, D, q, E, F, r, G, e, H, i, I int32
	var f, s, t int64
	m.StepsLeft = d - 1
	Fn6010(m)
	a = m.M
	d = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = d - 1
	b = m.T0[v].(func(*base.Module, int32) int32)(m, 520)
	a = m.M
	d = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	m.StepsLeft = d
	return 0
a:
	m.StepsLeft = d
	return 0
d:
	base.MemoryFill(m, b, int32(0), int32(520))
	m.StepsLeft = d - 1
	j = Fn5499(m)
	a = m.M
	d = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = j
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto f
	}
	l = k
g:
	n = 0
	base.MemoryFill(m, l, n, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == n {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2833
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = f
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2835
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 2843
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2844
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 2830
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 2831
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 2846
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2847
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2848
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4294967296
	o = 2851
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 2852
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2853
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 2854
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 2855
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	B = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = d - 1
	p = m.T0[B].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = s
	D = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = d - 1
	q = m.T0[D].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	F = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = d - 1
	r = m.T0[F].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	d = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 10
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 2859
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2860
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	H = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b
	i = b + 72
	if i != 0 {
		goto h
	}
i:
	m.StepsLeft = d
	return b
b:
	m.StepsLeft = d - 1
	Fn6044(m, b)
	a = m.M
	d = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
f:
	y = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = d - 1
	g = m.T0[y].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	d = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == 0 {
		goto b
	}
	l = g
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto i
}
func Fn5429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, aH, p, aI, B, i, aJ, C, D, E, aa, aK, ab, j, ac, g int32
	var aL, F, G, H, ad, aM, ae, k, aN, q, I, J, af, aO, ag, l int32
	var ah, f, aP, ai, aj, ak, aQ, al, aR, aS, K, aT, aU, h, n, am int32
	var r, an, aV, s, ao, L, t, ap, aW, N, aq, O, P, ar, aX, as int32
	var u, at, Q, au, aY, v, R, S, av, aZ, T, a0, a1, w, aw, ax int32
	var x, ay, U, V, W, az, a2, aA, o, aB, a3, a4, X, aC, a5, y int32
	var Y, a6, a7, Z, aD, a8, z, aE, aF, A, a9, ba, bb, bc, e, bd int32
	var be, bf, aG, c int32
	_ = a0
	d = 0
	aH = m.G0
	p = aH - 16
	m.G0 = p
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		c = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aI != 1 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if B == 0 {
		goto h
	}
	if l2 == 0 {
		goto u
	}
	g = B
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = *(*int32)(unsafe.Add(b, uint32(g)+36))
	if aL == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if F == l1 {
		goto w
	}
	if F == 0 {
		goto x
	}
	if l1 == 0 {
		goto y
	}
	G = F
	H = l1
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ad != aM {
		goto A
	}
	ae = 1
	if ad != 0 {
		G = G + ae
		H = H + ae
		goto z
	}
	k = 1
d:
	if k == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(b, uint32(g)+36))
	q = *(*int32)(unsafe.Add(b, uint32(aN)+8))
	if l2 == q {
		goto B
	}
	if q == l2 {
		goto C
	}
	if q == 0 {
		goto D
	}
	if l2 == 0 {
		goto E
	}
	I = q
	J = l2
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if af != aO {
		goto G
	}
	ag = 1
	if af != 0 {
		I = I + ag
		J = J + ag
		goto F
	}
	l = 1
e:
	if l == 0 {
		goto i
	}
	c = g
a:
	m.G0 = p + 16
	m.StepsLeft = a
	return c
h:
	if l3 == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if f == 0 {
		c = d
		goto a
	}
	aP = *(*int32)(unsafe.Add(b, uint32(f)+44))
	if aP == 0 {
		c = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if ai == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(b, uint32(ai)+12))
	if aj == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	ak = Fn5022(m, aj)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if ak == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn5036(m, ak, 8665135)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if al == 0 {
		c = d
		goto a
	}
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	K = Fn5036(m, al, aS)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if K != 0 {
		h = K
		n = K
		goto m
	}
	c = d
	goto a
u:
	i = B
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(i)+36))
	if aJ != 0 {
		goto I
	}
	C = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if C == l1 {
		goto J
	}
	if C == 0 {
		goto K
	}
	if l1 == 0 {
		goto L
	}
	D = C
	E = l1
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if aa != aK {
		goto N
	}
	ab = 1
	if aa != 0 {
		D = D + ab
		E = E + ab
		goto M
	}
	j = 1
f:
	if j != 0 {
		c = i
		goto a
	}
I:
	ac = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if ac != 0 {
		i = ac
		goto H
	}
	goto h
J:
	j = 1
	goto f
K:
	j = 0
	goto f
L:
	j = 0
	goto f
N:
	j = 0
	goto f
i:
	ah = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if ah != 0 {
		g = ah
		goto v
	}
	goto h
w:
	k = 1
	goto d
x:
	k = 0
	goto d
y:
	k = 0
	goto d
A:
	k = 0
	goto d
B:
	c = g
	goto a
C:
	l = 1
	goto e
D:
	l = 0
	goto e
E:
	l = 0
	goto e
G:
	l = 0
	goto e
m:
	if l2 == 0 {
		goto O
	}
	aq = 8568525
	if l2 == aq {
		goto P
	}
	if l2 == 0 {
		goto Q
	}
	O = l2
	P = aq
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if ar != aX {
		goto S
	}
	as = 1
	if ar != 0 {
		O = O + as
		P = P + as
		goto R
	}
	u = 1
j:
	if u != 0 {
		goto T
	}
	m.StepsLeft = a - 1
	a0 = Fn5463(m, l0, p+12)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if w != 0 {
		goto U
	}
	if n == 0 {
		c = d
		goto a
	}
	bb = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	m.T0[bb].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	c = d
	goto a
l:
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = aU
	n = d
	goto m
b:
	m.StepsLeft = a
	return 0
c:
	if n != 0 {
		goto V
	}
W:
	if e == 0 {
		c = d
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, uint32(e)+48))
	if bf != 0 {
		goto X
	}
	aG = 0
Y:
	c = aG
	goto a
O:
	am = *(*int32)(unsafe.Add(b, uint32(f)+44))
	r = 0
	if am == r {
		s = r
		goto n
	}
	an = *(*int32)(unsafe.Add(b, uint32(am)+44))
	if an == 0 {
		s = r
		goto n
	}
	m.StepsLeft = a - 1
	aV = Fn5113(m, an, l1, r, h)
	b = m.M
	a = m.StepsLeft
	s = aV
n:
	if s != 0 {
		e = s
		goto c
	}
	ao = 0
	L = *(*int32)(unsafe.Add(b, uint32(f)+48))
	if L == ao {
		e = ao
		goto c
	}
	t = 0
	if L == t {
		N = t
		goto o
	}
	ap = *(*int32)(unsafe.Add(b, uint32(L)+44))
	if ap == 0 {
		N = t
		goto o
	}
	m.StepsLeft = a - 1
	aW = Fn5113(m, ap, l1, t, h)
	b = m.M
	a = m.StepsLeft
	N = aW
o:
	e = N
	goto c
P:
	u = 1
	goto j
Q:
	u = 0
	goto j
S:
	u = 0
	goto j
T:
	at = *(*int32)(unsafe.Add(b, uint32(f)+44))
	Q = 0
	if at == Q {
		v = Q
		goto p
	}
	au = *(*int32)(unsafe.Add(b, uint32(at)+44))
	if au == 0 {
		v = Q
		goto p
	}
	m.StepsLeft = a - 1
	aY = Fn5113(m, au, l1, 8509289, h)
	b = m.M
	a = m.StepsLeft
	v = aY
p:
	if v != 0 {
		e = v
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(f)+48))
	if R == 0 {
		goto Z
	}
	S = 0
	if R == S {
		T = S
		goto q
	}
	av = *(*int32)(unsafe.Add(b, uint32(R)+44))
	if av == 0 {
		T = S
		goto q
	}
	m.StepsLeft = a - 1
	aZ = Fn5113(m, av, l1, 8509289, h)
	b = m.M
	a = m.StepsLeft
	T = aZ
q:
	e = T
	goto c
Z:
	e = 0
	goto c
U:
	aw = 0
	ax = *(*int32)(unsafe.Add(b, uint32(w)))
	if ax == aw {
		A = aw
		goto k
	}
	x = w
	ay = ax
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(ay)+8))
	if U == l2 {
		goto ab
	}
	if U == 0 {
		goto ac
	}
	if l2 == 0 {
		goto ad
	}
	V = U
	W = l2
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if az != a2 {
		goto af
	}
	aA = 1
	if az != 0 {
		V = V + aA
		W = W + aA
		goto ae
	}
	o = 1
g:
	if o == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(b, uint32(f)+44))
	a3 = *(*int32)(unsafe.Add(b, uint32(x)))
	a4 = *(*int32)(unsafe.Add(b, uint32(a3)+12))
	X = 0
	if aB == X {
		y = X
		goto s
	}
	aC = *(*int32)(unsafe.Add(b, uint32(aB)+44))
	if aC == 0 {
		y = X
		goto s
	}
	m.StepsLeft = a - 1
	a5 = Fn5113(m, aC, l1, a4, h)
	b = m.M
	a = m.StepsLeft
	y = a5
s:
	if y != 0 {
		A = y
		goto k
	}
	Y = *(*int32)(unsafe.Add(b, uint32(f)+48))
	if Y == 0 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(x)))
	a7 = *(*int32)(unsafe.Add(b, uint32(a6)+12))
	Z = 0
	if Y == Z {
		z = Z
		goto t
	}
	aD = *(*int32)(unsafe.Add(b, uint32(Y)+44))
	if aD == 0 {
		z = Z
		goto t
	}
	m.StepsLeft = a - 1
	a8 = Fn5113(m, aD, l1, a7, h)
	b = m.M
	a = m.StepsLeft
	z = a8
t:
	if z != 0 {
		A = z
		goto k
	}
r:
	aE = x + 4
	aF = *(*int32)(unsafe.Add(b, uint32(aE)))
	if aF != 0 {
		x = aE
		ay = aF
		goto aa
	}
	A = 0
k:
	a9 = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	m.T0[a9].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	e = A
	goto c
ab:
	o = 1
	goto g
ac:
	o = 0
	goto g
ad:
	o = 0
	goto g
af:
	o = 0
	goto g
V:
	bd = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	m.T0[bd].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	goto W
X:
	aG = e
	goto Y
}
func Fn5450(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, n, B, o, C, p, S, h, D, q, E, r, F, s, T, i int32
	var G, t, H, u, I, v, U, j, J, w, K, x, L, y, V, z int32
	var N, A, e, f, k, l, O, W, P, Q, X, R, Y, g, b int32
	c = -1
	if base.B2i32(l0 == 0)|base.B2i32(4 < uint32(l1)) != 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if int32(1)<<(uint(n)%32)&394 != 0 {
		goto i
	}
	B = 0
j:
	if B != 0 {
		e = l0
		f = l1
		k = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 8 < uint32(C) {
		goto d
	}
	if int32(1)<<(uint(C)%32)&394 != 0 {
		h = o
		goto k
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		b = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if S != 1 {
		b = c
		goto a
	}
	h = p
k:
	D = l1 + 1
	if D == 5 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = 0
	if base.B2i32(8 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&394 == E) == E {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if r == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 8 < uint32(F) {
		goto e
	}
	if int32(1)<<(uint(F)%32)&394 != 0 {
		i = r
		goto m
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s == 0 {
		b = c
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if T != 1 {
		b = c
		goto a
	}
	i = s
m:
	G = l1 + 2
	if G == 5 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = 0
	if base.B2i32(8 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&394 == H) == H {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if u == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 8 < uint32(I) {
		goto f
	}
	if int32(1)<<(uint(I)%32)&394 != 0 {
		j = u
		goto o
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if v == 0 {
		b = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if U != 1 {
		b = c
		goto a
	}
	j = v
o:
	J = l1 + 3
	if J == 5 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = 0
	if base.B2i32(8 < uint32(w))|base.B2i32(int32(1)<<(uint(w)%32)&394 == K) == K {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if x == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if 8 < uint32(L) {
		goto g
	}
	if int32(1)<<(uint(L)%32)&394 != 0 {
		z = x
		goto q
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if y == 0 {
		b = c
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if V != 1 {
		b = c
		goto a
	}
	z = y
q:
	N = l1 + 4
	if N == 5 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.B2i32(8 < uint32(A))|base.B2i32(int32(1)<<(uint(A)%32)&394 == 0) != 0 {
		b = c
		goto a
	}
	e = z
	f = N
	k = A
b:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
	if l != 65535 {
		goto r
	}
	switch k - 1 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if Q != 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if R == 0 {
		goto v
	}
	m.StepsLeft = d - 1
	Y = Fn5450(m, R, f+1)
	a = m.M
	d = m.StepsLeft
	g = Y
c:
	if g == 65535 {
		goto w
	}
	if g != -1 {
		b = g
		goto a
	}
	m.StepsLeft = d
	return l
a:
	m.StepsLeft = d
	return b
i:
	B = base.B2i32(uint32(n) <= 8)
	goto j
l:
	e = h
	f = D
	k = q
	goto b
n:
	e = i
	f = G
	k = t
	goto b
p:
	e = j
	f = J
	k = w
	goto b
r:
	m.StepsLeft = d
	return l
t:
	P = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if P != 0 {
		g = P
		goto c
	}
	goto h
s:
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if O == 0 {
		goto h
	}
	m.StepsLeft = d - 1
	W = Fn5450(m, O, f+1)
	a = m.M
	d = m.StepsLeft
	g = W
	goto c
u:
	m.StepsLeft = d - 1
	X = Fn5450(m, Q, f+1)
	a = m.M
	d = m.StepsLeft
	g = X
	goto c
v:
	m.StepsLeft = d
	return l
w:
	m.StepsLeft = d
	return l
}
func Fn5557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, f, G, H, p, I, J, w, q, k, x, K, y, L, N int32
	var O, z, g, P, A, Q, c, R, B, l, S, d, T, C, D, U int32
	var r, n, V, W, X, e, i, Y, Z, aa, o, s, ab, E, t, ac int32
	var h, j int64
	var F float64
	u = 0
	if l1 == u {
		e = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)+200))
	if f == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch G - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
e:
	m.StepsLeft = b - 1
	D = Fn5540(m, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if D != 0 {
		e = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == r {
		e = r
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+132))
	W = *(*int32)(unsafe.Add(a, uint32(n)+128))
	m.StepsLeft = b - 1
	Fn5484(m, V, 0, W, 12, n+136)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = r
b:
	m.StepsLeft = b
	return e
f:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ac - 1
	m.StepsLeft = b
	return E
g:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	E = o
	t = s
	goto f
c:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+132))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+128))
	m.StepsLeft = b - 1
	Fn5484(m, Y, 0, Z, 12, i+136)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	F = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	d = m.T0[S].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		e = 0
		goto b
	}
	i = C
	goto c
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g != 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	c = m.T0[Q].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B == 0 {
		e = 0
		goto b
	}
	i = B
	goto c
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	N = Fn5552(m, l0, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return N
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	p = Fn5534(m, 0, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(w)+200))
	if q == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	o = k
	s = q
	goto g
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	x = Fn5536(m, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if x != 0 {
		e = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		i = y
		goto c
	}
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	P = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	A = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = base.B2i32(z != A)
	E = g
	t = f
	goto f
o:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(z != 0)
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	m.StepsLeft = b
	return c
l:
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	o = l
	s = f
	goto g
m:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	m.StepsLeft = b
	return d
}
func Fn5628(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, X, Y, Z, aa, c, n, j, o, v, ab, ac, w, x, y, z int32
	var k, ad, ae, p, af, ag, ah, A, q, r, B, C, D, E, ai, F int32
	var G, H, s, I, h, aj, d, ak, J, al, K, am, an, L, ao, ap int32
	var aq, ar, as, e, N, at, O, au, av, P, aw, ax, Q, R, t, i int32
	var ay, f, az, S, aA, T, aB, aC, U, aD, aE, aF, aG, aH, g, V int32
	var u, W int32
	l = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X <= l {
		u = l0
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = Y
	n = Z
	j = l
	o = aa
	v = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j+o)))
	if n < c {
		goto h
	}
	if c <= 0 {
		goto i
	}
	if 9999999 < uint32(c) {
		goto e
	}
	w = 10000000
	x = 1
	y = int32(uint32(c+x) >> (uint(x) % 32))
	if uint32(w-y) < uint32(c) {
		goto j
	}
	z = y + c
k:
	k = z
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	p = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, ad, k<<2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = k
	q = ag
	r = ah
	B = p
m:
	*(*int32)(unsafe.Add(a, uint32(B+q<<2))) = ab
	C = 1
	D = q + C
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(j+r))) = 0
	E = v + C
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E < ai {
		c = A
		n = D
		j = j + 4
		o = r
		v = E
		goto g
	}
	u = l0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	W = u
n:
	m.StepsLeft = b
	return W
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F != 0 {
		goto o
	}
p:
	P = 0
	aw = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q <= 0 {
		W = P
		goto n
	}
	R = 0
	t = P
	i = Q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(ay+t)))
	if f == 0 {
		g = i
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if az != 18 {
		g = i
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S == 0 {
		g = i
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aA == 18 {
		g = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if T != 0 {
		goto r
	}
s:
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if U != 0 {
		goto t
	}
f:
	aF = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = aH
b:
	V = R + 1
	if V < g {
		R = V
		t = t + 4
		i = g
		goto q
	}
	u = 0
	goto d
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = c
	q = n
	r = o
	B = ac
	goto m
i:
	k = 10
	goto l
j:
	z = w
	goto k
a:
	m.StepsLeft = b
	return 0
o:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < G {
		goto u
	}
	O = F
v:
	au = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto p
u:
	H = 0
	s = H
	I = H
	h = G
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aj+s)))
	if d == 0 {
		e = h
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak != 18 {
		e = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J == 0 {
		e = h
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if al == 18 {
		e = h
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K != 0 {
		goto x
	}
y:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != 0 {
		goto z
	}
A:
	aq = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = as
c:
	N = I + 1
	if N < e {
		s = s + 4
		I = N
		h = e
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = at
	goto v
x:
	am = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto y
z:
	ao = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto A
r:
	aB = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto s
t:
	aD = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, q, aE, W, aF, s, X, t, aG, d, u, v, w, x, Y int32
	var aH, Z, k, l, aI, aa, ab, ac, y, z, A, ad, aJ, ae, n, af int32
	var ag, aK, B, C, D, aL, c, e, ah, aM, aN, E, F, aO, aP, aQ int32
	var r, aR, ai, aj, G, aS, ak, al, H, aT, am, f, I, aU, J, an int32
	var aV, aW, aX, K, aY, o, aZ, a0, ao, L, ap, a1, aq, ar, a2, as int32
	var at, N, O, a3, a4, a5, P, a6, a7, Q, a8, au, h, a9, ba, av int32
	var R, aw, bb, ax, ay, bc, az, S, aA, T, bd, be, bf, U, p, V int32
	var aB, aC, aD, bg, bh, g int32
	i = 0
	j = -1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aE <= i {
		g = j
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF != 0 {
		goto n
	}
	if W <= 0 {
		g = j
		goto a
	}
	B = i
	C = q
	D = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)+28))
	c = *(*int32)(unsafe.Add(a, uint32(aL+B)))
	if c != 0 {
		goto p
	}
	J = C
q:
	an = D + 1
	aV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if an < aV {
		B = B + 4
		C = J
		D = an
		goto o
	}
	g = j
a:
	m.StepsLeft = b
	return g
h:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aC
	if V != 0 {
		g = V
		goto a
	}
	aD = 0
	bg = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(bg+aB<<2))) = aD
	bh = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bh - 1
	g = aD
	goto a
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Q = Fn5407(m, a6, a7, 1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	au = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = au
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Q
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if av != 0 {
		goto r
	}
	az = h
	S = Q
	aA = au
s:
	if S != 0 {
		goto t
	}
	T = Q
u:
	if T != 0 {
		goto v
	}
	U = az
w:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ba
	p = U
	V = aA
	aB = t
	aC = a9
	goto h
n:
	if W <= 0 {
		g = j
		goto a
	}
	s = i
	X = q
	t = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(X)+28))
	d = *(*int32)(unsafe.Add(a, uint32(aG+s)))
	if d == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u == v {
		goto y
	}
	if u == 0 {
		goto z
	}
	if v == 0 {
		goto A
	}
	w = u
	x = v
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Y != aH {
		goto C
	}
	Z = 1
	if Y != 0 {
		w = w + Z
		x = x + Z
		goto B
	}
	k = 1
e:
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto D
	}
E:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aa != 0 {
		ac = aa
		goto j
	}
	goto i
F:
	g = j
	goto a
d:
	af = t + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aK = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if af < aK {
		s = s + 4
		X = ag
		t = af
		goto x
	}
	goto F
y:
	k = 1
	goto e
z:
	k = 0
	goto e
A:
	k = 0
	goto e
C:
	k = 0
	goto e
j:
	y = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if l == y {
		goto G
	}
	if l == 0 {
		goto H
	}
	if y == 0 {
		goto I
	}
	z = l
	A = y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ad != aJ {
		goto K
	}
	ae = 1
	if ad != 0 {
		z = z + ae
		A = A + ae
		goto J
	}
	n = 1
f:
	if n != 0 {
		goto i
	}
	goto d
L:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ab == 0 {
		goto d
	}
	ac = ab
	goto j
D:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aI != 0 {
		goto L
	}
	goto E
G:
	n = 1
	goto f
H:
	n = 0
	goto f
I:
	n = 0
	goto f
K:
	n = 0
	goto f
M:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	K = Fn5407(m, aW, aX, 1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = K
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ao == 0 {
		goto N
	}
	L = ao
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ap = Fn5744(m, l0, L)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if ap == 0 {
		goto P
	}
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	as = ar
	at = ap
	N = a2
R:
	if N != 0 {
		goto S
	}
	O = K
T:
	if O != 0 {
		goto U
	}
	P = as
V:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a0
	p = P
	V = at
	aB = D
	aC = aZ
	goto h
p:
	e = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == e {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aN = Fn5025(m, ah, aM)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto k
	}
	I = 0
l:
	if I != 0 {
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	J = aU
	goto q
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aO == 0 {
		goto W
	}
	if F == 0 {
		f = e
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b - 1
	aQ = Fn5025(m, E, aP)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		f = e
		goto c
	}
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if r == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = aR - 2
	if ai != 0 {
		goto X
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aj == 0 {
		goto g
	}
	G = aj
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aS = Fn5743(m, G, c)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		f = e
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if ak != 0 {
		G = ak
		goto Y
	}
g:
	f = 1
c:
	I = f
	goto l
W:
	if F == 0 {
		goto m
	}
	I = 0
	goto l
Z:
	al = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if al == 0 {
		f = e
		goto c
	}
	H = al
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aT = Fn5743(m, H, c)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if am != 0 {
		H = am
		goto aa
	}
	f = e
	goto c
X:
	if ai == 15 {
		goto Z
	}
	f = e
	goto c
b:
	m.StepsLeft = b
	return 0
N:
	as = o
	at = 0
	N = K
	goto R
P:
	aq = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if aq != 0 {
		L = aq
		goto O
	}
	goto Q
S:
	O = N
	goto T
U:
	a3 = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	P = a5
	goto V
r:
	R = av
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aw = Fn5744(m, l0, R)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if aw == 0 {
		goto ac
	}
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bc = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	az = ay
	S = bc
	aA = aw
	goto s
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if ax != 0 {
		R = ax
		goto ab
	}
	goto ad
t:
	T = S
	goto u
v:
	bd = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	U = bf
	goto w
}
func Fn5823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, Q, b, R, s, S, t, u, v, l, k, w, x, T, U, V int32
	var y, W, z, A, X, B, C, D, Y, g, h, E, i, e, f, j int32
	var F, G, H, Z, aa, ab, ac, I, ad, J, n, o, ae, p, q, af int32
	var r, ag, ah, K, L, N, ai, O, P, aj, ak, al, am, an, ao, ap int32
	var aq int32
	_ = aa
	d = 0
	Q = m.G0
	b = Q - 48
	m.G0 = b
	if l0 == d {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch R - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if F != 0 {
		goto j
	}
	n = e
	o = f
k:
	if o != 0 {
		p = n
		q = o
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = n
	q = ae
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l7
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	af = m.G0
	r = af - 16
	m.G0 = r
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ag == 2 {
		goto f
	}
	if l1 != 1 {
		goto l
	}
	K = 12
m:
	L = *(*int32)(unsafe.Add(a, uint32(K+l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L|N != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, _consts[91]))
	O = ai
	P = 12717916
o:
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	m.StepsLeft = c - 1
	ak = Fn5487(m, N, O, aj, l0, i, 17, l2, l1, q, p, l6, l7, l8, 0, j, l5, b)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if 0 <= ak {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	Fn5484(m, an, ao, ap, 17, 0)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
f:
	m.G0 = r + 16
	goto d
b:
	E = 0
	i = E
	e = g
	f = h
	j = E
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	m.StepsLeft = c - 1
	Fn5839(m, l0, l3, l2, l1, l6, l7, l8, l5, b+16)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	goto d
i:
	if l4 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y != 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if z == 0 {
		g = l4
		h = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if A == 0 {
		g = l4
		h = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = 0
	C = l4
	D = X
r:
	i = B
	e = C
	f = D
	j = d
	goto a
p:
	s = 0
	if l3 != 0 {
		i = l3
		e = s
		f = d
		j = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if S < 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if t == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u != 0 {
		i = u
		e = s
		f = d
		j = d
		goto a
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v == 0 {
		goto s
	}
	l = 0
	k = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if k == l {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if x != 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+32))
	V = *(*int32)(unsafe.Add(a, uint32(k)+28))
	i = l
	e = V
	f = w
	j = U
	goto a
s:
	g = 0
	h = d
	goto b
t:
	B = l
	C = 0
	D = d
	goto r
u:
	T = *(*int32)(unsafe.Add(a, uint32(x)+8))
	g = T
	h = w
	goto b
q:
	W = *(*int32)(unsafe.Add(a, uint32(y)+72))
	g = l4
	h = W
	goto b
c:
	m.StepsLeft = c
	return
j:
	if e != 0 {
		goto v
	}
	G = 0
w:
	if G != 0 {
		p = e
		q = f
		goto e
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	m.StepsLeft = c - 1
	aa = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, Z, b+40, b+44)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f != 0 {
		goto x
	}
	I = ac
y:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e != 0 {
		goto z
	}
	J = ad
A:
	n = J
	o = I
	goto k
v:
	G = f
	goto w
x:
	I = f
	goto y
z:
	J = e
	goto A
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ah + 1
	K = 8
	goto m
n:
	O = L
	P = l0 + 4
	goto o
}
func Fn6011(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, f, K, c, g, r, s, L, N, O, h, t, P, Q, R int32
	var i, u, S, v, w, T, U, j, x, y, k, l, n, z, V, W int32
	var X, Y, Z, aa, o, p, A, ab, ac, B, ad, ae, C, af, D, ag int32
	var d, E, e, F, ah, G, ai, aj, ak, q, al, am, an, ao, ap, aq int32
	var ar, H int32
	I = *(*int32)(unsafe.Add(a, _consts[86]))
	if I == 818 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if J != 0 {
		goto d
	}
e:
	goto c
d:
	f = *(*int32)(unsafe.Add(a, _consts[93]))
	if f != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, _consts[94]))
	if j != 0 {
		goto h
	}
i:
	ad = *(*int32)(unsafe.Add(a, _consts[95]))
	if ad != 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, _consts[96]))
	if C != 0 {
		goto l
	}
m:
	D = *(*int32)(unsafe.Add(a, _consts[97]))
	if D != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[98]))
	if d != 0 {
		goto p
	}
q:
	q = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = q
	*(*int32)(unsafe.Add(a, _consts[98])) = q
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(q)
	m.StepsLeft = b - 1
	Fn5982(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5982(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if an != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn5486(m, 12717824)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = 0
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(H)
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(H)
	goto e
f:
	K = *(*int32)(unsafe.Add(a, _consts[102]))
	if 0 < K {
		goto t
	}
	v = f
u:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = w
	*(*int32)(unsafe.Add(a, _consts[102])) = w
	T = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	goto g
t:
	c = 4
	g = f
	r = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+g-4)))
	if s != 0 {
		goto w
	}
	h = g
x:
	t = *(*int32)(unsafe.Add(a, uint32(c+h)))
	if t != 0 {
		goto y
	}
	i = h
z:
	u = r + 1
	S = *(*int32)(unsafe.Add(a, _consts[102]))
	if u < S {
		c = c + 8
		g = i
		r = u
		goto v
	}
	v = i
	goto u
w:
	L = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[93]))
		h = O
		goto x
	}
a:
	m.StepsLeft = b
	return
y:
	P = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[93]))
	i = R
	goto z
h:
	x = *(*int32)(unsafe.Add(a, _consts[104]))
	if 0 < x {
		goto A
	}
	A = j
B:
	ab = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = B
	*(*int32)(unsafe.Add(a, _consts[94])) = B
	goto i
A:
	y = x
	k = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = y - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = l
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	if n != 0 {
		goto D
	}
	o = l
	p = k
E:
	if 0 < o {
		y = o
		k = p
		goto C
	}
	A = p
	goto B
D:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z != 0 {
		goto F
	}
G:
	X = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[94]))
	aa = *(*int32)(unsafe.Add(a, _consts[104]))
	o = aa
	p = Z
	goto E
F:
	V = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto G
j:
	m.StepsLeft = b - 1
	Fn5633(m, 8737197, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn5102(m, C, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn5102(m, D, 2953)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto o
p:
	E = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if E != 0 {
		goto H
	}
I:
	G = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if G != 0 {
		goto J
	}
K:
	aj = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
H:
	e = E
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5632(m, e, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if F != 0 {
		e = F
		goto L
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5102(m, G, 2954)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto K
r:
	ao = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	Fn5102(m, ao, 2964)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(aq)
	goto s
}
func Fn6070(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, i, aa, D, H, aA, aB, o, c, ab, ac, I, J, aC, aD, u int32
	var ad, ae, aE, aF, j, g, v, aG, K, L, N, w, aH, aI, aJ, aK int32
	var O, E, n, p, af, aL, ag, aM, aN, aO, d, aP, ah, aQ, F, aR int32
	var aS, ai, aj, P, Q, aT, aU, x, ak, al, aV, aW, k, t, y, f int32
	var q, aX, aY, aZ, am, an, R, a0, ao, a1, a2, a3, a4, z, ap, h int32
	var A, a5, S, T, U, B, a6, a7, a8, a9, V, G, W, r, aq, ba int32
	var ar, bb, bc, bd, e, be, as, at, X, Y, bf, bg, C, au, av, bh int32
	var bi, l, Z, aw, bj, ax, ay, bk, bl, s int32
	_, _ = aG, a5
	az = m.G0
	i = az - 128
	m.G0 = i
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if aa&524288 != 0 {
		goto q
	}
	D = 50000
r:
	H = int32(uint32(aa)>>17) & 1
	m.StepsLeft = b - 1
	aA = Fn6024(m, l0, i+12)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	o = 0
	c = aA
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto t
	}
	switch c - 47 {
	case 0, 15:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto u
	default:
	}
	if c == 32 {
		goto f
	}
u:
	if c <= 255 {
		goto v
	}
	J = 1
	m.StepsLeft = b - 1
	aC = Fn5047(m, c, 10401492)
	a = m.M
	b = m.StepsLeft
	if aC|base.B2i32(c == 12295)|(base.B2i32(uint32(c-19968) < 20902)|base.B2i32(uint32(c-12321) < 9)) != 0 {
		j = J
		goto b
	}
	m.StepsLeft = b - 1
	aD = Fn5047(m, c, 10401976)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		j = J
		goto b
	}
	u = J
w:
	ad = c - 45
	if int32(1)<<(uint(ad)%32)&8195 != 0 {
		goto x
	}
	ae = 0
y:
	if base.B2i32(c == 95)|ae != 0 {
		j = u
		goto b
	}
	if 256 <= c {
		goto z
	}
	if c == 183 {
		j = u
		goto b
	}
f:
	j = 0
b:
	if j == 0 {
		goto A
	}
	if c <= 127 {
		goto B
	}
	g = i + 16 + o
	v = 0
	if base.B2i32(g == v)|base.B2i32(c < v) != 0 {
		O = v
		goto k
	}
	if 128 <= uint32(c) {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	O = 1
k:
	E = O
i:
	n = E + o
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aL == 10 {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = aN + 1
F:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = af + aO
	m.StepsLeft = b - 1
	d = Fn6024(m, l0, i+12)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if n < 100 {
		o = n
		c = d
		goto s
	}
	ah = n << 1
	aQ = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	F = m.T0[aQ].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if F == 0 {
		goto G
	}
	if n != 0 {
		goto H
	}
I:
	if H == 0 {
		goto J
	}
	switch d - 47 {
	case 0, 15:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto K
	default:
	}
	if d == 32 {
		goto g
	}
K:
	if d <= 255 {
		goto L
	}
	Q = 1
	m.StepsLeft = b - 1
	aT = Fn5047(m, d, 10401492)
	a = m.M
	b = m.StepsLeft
	if aT|base.B2i32(d == 12295)|(base.B2i32(uint32(d-19968) < 20902)|base.B2i32(uint32(d-12321) < 9)) != 0 {
		k = Q
		goto c
	}
	m.StepsLeft = b - 1
	aU = Fn5047(m, d, 10401976)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		k = Q
		goto c
	}
	x = Q
M:
	ak = d - 45
	if int32(1)<<(uint(ak)%32)&8195 != 0 {
		goto N
	}
	al = 0
O:
	if base.B2i32(d == 95)|al != 0 {
		k = x
		goto c
	}
	if 256 <= d {
		goto P
	}
	if d == 183 {
		k = x
		goto c
	}
g:
	k = 0
c:
	if k == 0 {
		goto Q
	}
	t = n
	y = F
	f = d
	q = ah
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t+10 <= q {
		goto S
	}
	if uint32(D) <= uint32(q) {
		goto T
	}
	am = 1
	an = int32(uint32(q+am) >> (uint(am) % 32))
	if D-an < q {
		goto U
	}
	R = an + q
V:
	a0 = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	ao = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, y, R)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ao != 0 {
		z = ao
		ap = R
		goto l
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	s = 0
h:
	m.G0 = i + 128
	m.StepsLeft = b
	return s
q:
	D = 10000000
	goto r
a:
	m.StepsLeft = b
	return 0
A:
	ax = 0
	if o == ax {
		s = ax
		goto h
	}
	m.StepsLeft = b - 1
	ay = Fn5021(m, i+16, o)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if ay != 0 {
		s = ay
		goto h
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	s = 0
	goto h
t:
	switch c - 47 {
	case 0, 15:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto W
	default:
	}
	if c == 32 {
		goto f
	}
W:
	ab = 1
	ac = 2
	if base.B2i32(uint32(c-48) < 11)|base.B2i32(uint32(c&-33-65) < 26)|(base.B2i32(c == 95)|base.B2i32(uint32(c-45) < uint32(ac)))|(base.B2i32(c == 183)|base.B2i32(uint32(c-65536) < 917504)|(base.B2i32(uint32(c-65008) < 526)|base.B2i32(uint32(c-63744) < 1232)))|(base.B2i32(uint32(c-12289) < 43007)|base.B2i32(uint32(c-11264) < 1008)|(base.B2i32(uint32(c-8304) < 288)|base.B2i32(uint32(c-8255) < uint32(ac)))|(base.B2i32(c&-2 == 8204)|base.B2i32(uint32(c-895) < 7297)|(base.B2i32(uint32(c-248) < 646)|base.B2i32(uint32(c-192) < 23)))) != 0 {
		j = ab
		goto b
	}
	if 31 <= uint32(c-216) {
		goto f
	}
	j = ab
	goto b
v:
	I = 1
	if base.B2i32(uint32(c-192) < 23)|base.B2i32(uint32(c&-33-65) < 26)|(base.B2i32(uint32(c-48) < 10)|base.B2i32(247 < c)) != 0 {
		j = I
		goto b
	}
	if 31 <= uint32(c-216) {
		u = I
		goto w
	}
	j = I
	goto b
x:
	ae = base.B2i32(uint32(ad) <= 13)
	goto y
z:
	m.StepsLeft = b - 1
	aE = Fn5047(m, c, 10401900)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		j = u
		goto b
	}
	m.StepsLeft = b - 1
	aF = Fn5047(m, c, 10402040)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		j = u
		goto b
	}
	goto f
B:
	*(*uint8)(unsafe.Add(a, uint32(i+16+o))) = uint8(c)
	n = o + 1
	goto D
C:
	aG = base.B2i32(uint32(c) < 2048)
	if uint32(c) < 2048 {
		goto X
	}
	if uint32(c) < 65536 {
		goto Y
	}
	if 1114111 < uint32(c) {
		O = 0
		goto k
	}
	K = 240
	L = 18
	N = 1
	w = 12
m:
	aH = K | int32(uint32(c)>>(uint(L)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aH)
	aI = int32(uint32(c)>>(uint(w)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aI)
	if uint32(c) < 2048 {
		goto Z
	}
	aJ = int32(uint32(c)>>(uint(w-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aJ)
	if N == 0 {
		goto aa
	}
	aK = int32(uint32(c)>>(uint(w-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(aK)
	E = g + 4 - g
	goto i
X:
	K = 192
	L = 6
	N = v
	w = 0
	goto m
Y:
	K = 224
	L = 12
	N = v
	w = 6
	goto m
Z:
	E = g + 2 - g
	goto i
aa:
	E = g + 3 - g
	goto i
E:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = ag
	aM = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = aM + ag
	goto F
G:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = 0
	goto h
H:
	base.MemoryCopy(m, F, i+16, n)
	goto I
n:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+aw))) = uint8(bj)
	s = Z
	goto h
J:
	switch d - 47 {
	case 0, 15:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto ab
	default:
	}
	if d == 32 {
		goto g
	}
ab:
	ai = 1
	aj = 2
	if base.B2i32(uint32(d-48) < 11)|base.B2i32(uint32(d&-33-65) < 26)|(base.B2i32(d == 95)|base.B2i32(uint32(d-45) < uint32(aj)))|(base.B2i32(d == 183)|base.B2i32(uint32(d-65536) < 917504)|(base.B2i32(uint32(d-65008) < 526)|base.B2i32(uint32(d-63744) < 1232)))|(base.B2i32(uint32(d-12289) < 43007)|base.B2i32(uint32(d-11264) < 1008)|(base.B2i32(uint32(d-8304) < 288)|base.B2i32(uint32(d-8255) < uint32(aj)))|(base.B2i32(d&-2 == 8204)|base.B2i32(uint32(d-895) < 7297)|(base.B2i32(uint32(d-248) < 646)|base.B2i32(uint32(d-192) < 23)))) != 0 {
		k = ai
		goto c
	}
	if 31 <= uint32(d-216) {
		goto g
	}
	k = ai
	goto c
L:
	P = 1
	if base.B2i32(uint32(d-192) < 23)|base.B2i32(uint32(d&-33-65) < 26)|(base.B2i32(uint32(d-48) < 10)|base.B2i32(247 < d)) != 0 {
		k = P
		goto c
	}
	if 31 <= uint32(d-216) {
		x = P
		goto M
	}
	k = P
	goto c
N:
	al = base.B2i32(uint32(ak) <= 13)
	goto O
P:
	m.StepsLeft = b - 1
	aV = Fn5047(m, d, 10401900)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		k = x
		goto c
	}
	m.StepsLeft = b - 1
	aW = Fn5047(m, d, 10402040)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		k = x
		goto c
	}
	goto g
Q:
	Z = F
	aw = n
	goto n
ac:
	Z = z
	aw = W
	goto n
l:
	if f <= 127 {
		goto ad
	}
	h = z + t
	A = 0
	if base.B2i32(h == A)|base.B2i32(f < A) != 0 {
		V = A
		goto o
	}
	if 128 <= uint32(f) {
		goto ae
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	V = 1
o:
	G = V
j:
	W = G + t
af:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ba == 10 {
		goto ag
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = bc + 1
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aq + bd
	m.StepsLeft = b - 1
	e = Fn6024(m, l0, i+12)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if H == 0 {
		goto ai
	}
	switch e - 47 {
	case 0, 15:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto aj
	default:
	}
	if e == 32 {
		goto e
	}
aj:
	if e <= 255 {
		goto ak
	}
	Y = 1
	m.StepsLeft = b - 1
	bf = Fn5047(m, e, 10401492)
	a = m.M
	b = m.StepsLeft
	if bf|base.B2i32(e == 12295)|(base.B2i32(uint32(e-19968) < 20902)|base.B2i32(uint32(e-12321) < 9)) != 0 {
		l = Y
		goto d
	}
	m.StepsLeft = b - 1
	bg = Fn5047(m, e, 10401976)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		l = Y
		goto d
	}
	C = Y
al:
	au = e - 45
	if int32(1)<<(uint(au)%32)&8195 != 0 {
		goto am
	}
	av = 0
an:
	if base.B2i32(e == 95)|av != 0 {
		l = C
		goto d
	}
	if 256 <= e {
		goto ao
	}
	if e == 183 {
		l = C
		goto d
	}
e:
	l = 0
d:
	if l != 0 {
		t = W
		y = z
		f = e
		q = ap
		goto R
	}
	goto ac
S:
	z = y
	ap = q
	goto l
T:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 110, 8502452)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	s = 0
	goto h
U:
	R = D
	goto V
ad:
	*(*uint8)(unsafe.Add(a, uint32(z+t))) = uint8(f)
	W = t + 1
	goto af
ae:
	a5 = base.B2i32(uint32(f) < 2048)
	if uint32(f) < 2048 {
		goto ap
	}
	if uint32(f) < 65536 {
		goto aq
	}
	if 1114111 < uint32(f) {
		V = 0
		goto o
	}
	S = 240
	T = 18
	U = 1
	B = 12
p:
	a6 = S | int32(uint32(f)>>(uint(T)%32))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a6)
	a7 = int32(uint32(f)>>(uint(B)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(a7)
	if uint32(f) < 2048 {
		goto ar
	}
	a8 = int32(uint32(f)>>(uint(B-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(a8)
	if U == 0 {
		goto as
	}
	a9 = int32(uint32(f)>>(uint(B-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(a9)
	G = h + 4 - h
	goto j
ap:
	S = 192
	T = 6
	U = A
	B = 0
	goto p
aq:
	S = 224
	T = 12
	U = A
	B = 6
	goto p
ar:
	G = h + 2 - h
	goto j
as:
	G = h + 3 - h
	goto j
ag:
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = ar
	bb = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bb + ar
	goto ah
ai:
	switch e - 47 {
	case 0, 15:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto at
	default:
	}
	if e == 32 {
		goto e
	}
at:
	as = 1
	at = 2
	if base.B2i32(uint32(e-48) < 11)|base.B2i32(uint32(e&-33-65) < 26)|(base.B2i32(e == 95)|base.B2i32(uint32(e-45) < uint32(at)))|(base.B2i32(e == 183)|base.B2i32(uint32(e-65536) < 917504)|(base.B2i32(uint32(e-65008) < 526)|base.B2i32(uint32(e-63744) < 1232)))|(base.B2i32(uint32(e-12289) < 43007)|base.B2i32(uint32(e-11264) < 1008)|(base.B2i32(uint32(e-8304) < 288)|base.B2i32(uint32(e-8255) < uint32(at)))|(base.B2i32(e&-2 == 8204)|base.B2i32(uint32(e-895) < 7297)|(base.B2i32(uint32(e-248) < 646)|base.B2i32(uint32(e-192) < 23)))) != 0 {
		l = as
		goto d
	}
	if 31 <= uint32(e-216) {
		goto e
	}
	l = as
	goto d
ak:
	X = 1
	if base.B2i32(uint32(e-192) < 23)|base.B2i32(uint32(e&-33-65) < 26)|(base.B2i32(uint32(e-48) < 10)|base.B2i32(247 < e)) != 0 {
		l = X
		goto d
	}
	if 31 <= uint32(e-216) {
		C = X
		goto al
	}
	l = X
	goto d
am:
	av = base.B2i32(uint32(au) <= 13)
	goto an
ao:
	m.StepsLeft = b - 1
	bh = Fn5047(m, e, 10401900)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		l = C
		goto d
	}
	m.StepsLeft = b - 1
	bi = Fn5047(m, e, 10402040)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		l = C
		goto d
	}
	goto e
	goto e
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, c, q, d, r, e, s, f, t, g int32
	var h, u, v, w, x, y, z, i int32
	if base.B2i32(26 < uint32(l1))|l2 == 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j != 1346589253 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b&1 == 0 {
		goto f
	}
	switch l1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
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
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 18:
		goto y
	case 19:
		goto z
	case 20:
		goto A
	case 21:
		goto B
	case 22:
		goto C
	case 23:
		goto D
	case 24:
		goto E
	case 25:
		goto F
	case 26:
		goto G
	default:
		i = -34
	}
H:
	return i
c:
	return 4
d:
	return -51
e:
	return -31
f:
	return -32
b:
	return -55
a:
	i = 0
	goto H
C:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	goto a
A:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 112
	goto a
x:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	goto a
y:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	goto a
w:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+102)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	goto a
v:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h == -1 {
		goto b
	}
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>13) & 1
	goto a
r:
	if b&128 != 0 {
		goto I
	}
	g = 0
J:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>7) & 1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>10) & 1
	goto a
F:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f == -1 {
		goto b
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>11) & 1
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>22) & 1
	goto a
E:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+104)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s<<3 + 88
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = (l0 + 20) & (b << 25 >> 31)
	goto a
l:
	if b&16 != 0 {
		goto K
	}
	e = 0
L:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto a
m:
	if b&16 != 0 {
		goto M
	}
	d = int32(uint32(b)>>8) & 2
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto a
G:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	goto a
B:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if c != -1 {
		goto a
	}
	goto b
k:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+104)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	goto a
j:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+96)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto a
i:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	goto a
M:
	d = 1
	goto N
K:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = r
	goto L
I:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	g = t
	goto J
}
func Fn6282(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, U, c, g, V, h, W, X, s, t, Y, u, Z, v, w, x int32
	var aa, ab, y, z, A, B, ac, i, ad, ae, C, D, af, E, ag, F int32
	var G, k, H, ah, ai, aj, ak, I, J, l, n, al, K, L, am, an int32
	var ao, N, O, P, Q, R, o, p, q, r, ap, aq, j, e, ar, S int32
	var as, f, at, au, av int32
	var T int64
	d = 0
	U = m.G0
	c = U - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	base.MemoryFill(m, c+40, d, int32(48))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if uint32(g-7) <= 4294967291 {
		goto h
	}
	h = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch W - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn689(m, h, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if t == 0 {
		I = h
		J = s
		goto d
	}
	u = t
k:
	v = u
	w = 0
l:
	x = l0 - -64
	m.StepsLeft = b - 1
	aa = Fn707(m, x, c+40, c+16, c+12)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn708(m, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ad - 6 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	C = 3
	m.StepsLeft = b - 1
	D = Fn689(m, i, C)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if D == 0 {
		I = i
		J = C
		goto d
	}
	E = D
p:
	F = E
	G = 0
q:
	if g == 3 {
		goto e
	}
	k = l0 + 96
	H = 4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ah == H {
		goto r
	}
	m.StepsLeft = b - 1
	aj = Fn696(m, k, c+92, 4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto f
	}
	N = k
	O = H
s:
	P = N
	Q = O
	R = 0
t:
	o = 9
	p = R
	q = P
	r = Q
g:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn672(m, o, r, ap, p, q)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
c:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	S = Fn6283(m, l1, v, w, c+40, c+16, F, G, ar, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if at != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4648(m, f+8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	goto b
e:
	j = 0
	e = d
	goto c
h:
	m.StepsLeft = b - 1
	Fn671(m, 3, 6)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		o = 1
		p = 0
		q = d
		r = d
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	if uint32(g) < 5 {
		goto e
	}
	l = l0 + 112
	if g != 6 {
		goto v
	}
	n = l0 + 128
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if al == 4 {
		goto w
	}
	L = 6
	m.StepsLeft = b - 1
	am = Fn696(m, n, c+88, L)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		N = n
		O = L
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+88))
	j = ao
	e = l
	goto c
d:
	P = I
	Q = J
	R = 26
	goto t
j:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	v = d
	w = Z
	goto l
i:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	u = X
	goto k
m:
	y = 2
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto x
	}
	A = 9
y:
	if z != 0 {
		goto z
	}
	B = 12
A:
	o = A
	p = B
	q = x
	r = y
	goto g
x:
	A = y
	goto y
z:
	B = 0
	goto A
o:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	F = d
	G = ag
	goto q
n:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	E = ae
	goto p
r:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ai
	goto f
v:
	j = 0
	e = l
	goto c
w:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = K
	j = K
	e = l
	goto c
u:
	m.StepsLeft = b - 1
	Fn774(m, f, S)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, e, n, o, p, q, z, r, s, f, t, u, g, A, B, b int32
	var C, h, v, i, j, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, w, T, U, k, V, l, W, X, Y, Z, aa, ab int32
	var ac, x, ad, d int32
	_ = aa
	y = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if y != 49 {
		d = -6
		goto a
	}
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == n {
		goto d
	}
	q = o
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z == 0 {
		goto f
	}
g:
	if l3 < 0 {
		goto h
	}
	if uint32(l3) < 16 {
		goto i
	}
	r = 2
	s = l3 - 16
j:
	f = s
	t = r
	u = 1
k:
	if 4 < uint32(l5) {
		d = e
		goto a
	}
	if l1 == -1 {
		goto l
	}
	g = l1
m:
	if base.B2i32(l2 != 8)|base.B2i32(9 < uint32(g))|(base.B2i32(uint32(l4-10) < 4294967287)|base.B2i32(uint32(f-16) < 4294967288)) != 0 {
		d = e
		goto a
	}
	A = base.B2i32(f == 8)
	if A&u != 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	b = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, B, 1, 5836)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if b == 0 {
		d = -4
		goto a
	}
	base.MemoryFill(m, b+8, int32(0), int32(5828))
	if f == 8 {
		goto n
	}
	h = f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l4 + 7
	v = int32(128) << (uint(l4) % 32)
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v - i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	j = i << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	D = base.I32_div_u_s((l4+9)&255, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j - i
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, E, j, 2)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, J, 2)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, P, 2)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	w = int32(64) << (uint(l4) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = w
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	k = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, T, w, 4)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l << 2
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto c
	}
	if k != 0 {
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	Z = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	m.StepsLeft = c - 1
	aa = Fn6317(m, l0)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.StepsLeft = c
	return -4
a:
	m.StepsLeft = c
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	p = 728
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	q = p
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 729
	goto g
h:
	if uint32(l3) < 4294967281 {
		d = e
		goto a
	}
	r = 0
	s = 0 - l3
	goto j
i:
	f = l3
	t = 1
	u = 0
	goto k
l:
	g = 6
	goto m
b:
	m.StepsLeft = c
	return 0
n:
	h = 9
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	ac = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = k + l
	x = 3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = l*x - x
	m.StepsLeft = c - 1
	ad = Fn6318(m, l0)
	a = m.M
	c = m.StepsLeft
	d = ad
	goto a
}
func Fn6318(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, E, F, b, G, k, l, H, n, r, h, I, s, o, J, t int32
	var i, K, L, u, v, p, w, x, y, c, N, O, f, d, P, z int32
	var Q, q, A, R, B, S, j, T, U, V, W int32
	var C, D int64
	_ = I
	g = -2
	if l0 == 0 {
		f = g
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E == 0 {
		f = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if F == 0 {
		f = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		f = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != l0 {
		f = g
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch k - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		f = g
		goto a
	default:
	}
	if k == 666 {
		goto b
	}
	if k != 42 {
		f = g
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n < l {
		goto c
	}
	h = n
d:
	I = base.B2i32(h == 2)
	if h == 2 {
		goto e
	}
	s = 42
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if h == 2 {
		goto g
	}
	t = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = t
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	K = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if K == i {
		goto i
	}
	u = i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = 0
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = 12486952
	*(*int32)(unsafe.Add(a, uint32(b)+2864)) = b + 2684
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = 12486932
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = b + 2440
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = 12486912
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = b + 148
	p = v
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	w = b + p
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(w+152))) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(w+148))) = uint16(x)
	y = p + 8
	if y != 1144 {
		p = y
		goto k
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2756)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2752)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2748)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2744)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2740)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2732)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2728)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2724)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2720)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2716)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2708)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2704)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2700)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2696)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2692)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2688)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2684)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2556)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2552)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2548)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2540)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2536)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2532)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2528)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2524)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2516)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2512)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2508)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2504)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2500)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2496)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2492)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2488)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2484)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2476)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2472)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2468)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2464)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2460)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2452)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2448)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2444)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2440)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 0
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1172)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	f = i
a:
	if f == 0 {
		goto l
	}
m:
	m.StepsLeft = e
	return f
c:
	r = 0 - n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	h = r
	goto d
e:
	s = 57
	goto f
g:
	o = 0
	m.StepsLeft = e - 1
	J = Fn2087(m, o, o, o)
	a = m.M
	e = m.StepsLeft
	t = J
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	u = L
	goto j
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(d)+44))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = P << (uint(z) % 32)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+76))
	q = Q<<(uint(z)%32) - 2
	A = *(*int32)(unsafe.Add(a, uint32(d)+68))
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(q+A))) = uint16(R)
	if q != 0 {
		goto n
	}
o:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[112]))) = C
	D = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = B
	S = *(*int32)(unsafe.Add(a, uint32(d)+132))
	j = S * 12
	T = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[119]))))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = T
	U = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[120]))))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = U
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[121]))))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = V
	W = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[122]))))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = W
	goto m
n:
	base.MemoryFill(m, A, int32(0), q)
	goto o
}
func Fn6373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, k, l, n, B, C, ah, D, E, F, h, G, H, ai, e, I int32
	var r, aj, J, ak, s, o, K, L, t, al, am, an, ao, f, p, i int32
	var N, O, P, ap, j, aq, ar, g, as, at, Q, R, S, au, T, U int32
	var av, u, v, aw, V, ax, w, x, y, ay, az, aA, W, c, z, X int32
	var aB, Y, aC, Z, aD, aa, ab, ac, ad, aE, ae, A, aF, aG, aH, aI int32
	var af, q, aJ, d int32
	ag = m.G0
	k = ag - 16
	m.G0 = k
	l = 1
	if l0 == 0 {
		d = l
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn4501(m, l0, 8393923, 10)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if B == 12 {
		goto j
	}
	D = B
	E = n
k:
	if D&255 != 0 {
		goto l
	}
	F = 0
m:
	h = F
n:
	if h == 0 {
		d = l
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G == 10 {
		goto o
	}
	e = h
	I = G
p:
	switch I&255 - 6 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ac == 10 {
		goto s
	}
	ae = e
	A = ac
t:
	switch A {
	case 0:
		af = 8510066
		goto e
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	aI = Fn667(m, A)
	a = m.M
	b = m.StepsLeft
	q = aI
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	m.StepsLeft = b - 1
	Fn678(m, 2, 8497183, k)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return d
i:
	h = 0
	goto n
j:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	D = ah
	E = C
	goto k
l:
	F = E
	goto m
r:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if K == 0 {
		d = l
		goto b
	}
	L = 0
	m.StepsLeft = b - 1
	t = Fn4981(m, K, 4, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+20))
	f = L
	p = ao
	i = an
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = base.B2i32(p == 0)
	if p == 0 {
		u = f
		v = N
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if O != 6 {
		goto y
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aq&64 != 0 {
		g = j
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
	g = j
g:
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = g
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = as + at + Q
	R = f + Q
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if S != 0 {
		goto z
	}
	T = 8445642
A:
	U = 0
	m.StepsLeft = b - 1
	Fn679(m, 2, T, U)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = R
	v = U
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	V = Fn4978(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	w = u
	x = t
	y = V
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto C
	}
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto D
	}
E:
	X = z + y
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aB)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto d
	}
	if Y&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	aa = 1
	w = w - aa
	x = x + 4
	y = X + aa
	goto B
q:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	J = Fn4978(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	d = l
	goto b
o:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	e = H + 8
	I = ai
	goto p
a:
	m.StepsLeft = b
	return 0
G:
	base.MemoryCopy(m, J, r+16, s)
	goto H
h:
	f = ab
	p = p - 1
	i = i + (am<<1&8 ^ 24)
	goto x
y:
	if O == 0 {
		ab = f
		goto h
	}
	m.StepsLeft = b - 1
	P = Fn4668(m, i)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if P != 0 {
		g = P
		goto g
	}
	u = f
	v = N
	goto f
z:
	m.StepsLeft = b - 1
	au = Fn10596(m, g+16)
	a = m.M
	b = m.StepsLeft
	if au == S {
		ab = R
		goto h
	}
	T = 8447635
	goto A
C:
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if v != 0 {
		d = 1
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4930(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	d = W
	goto b
D:
	base.MemoryCopy(m, y, c+16, z)
	goto E
F:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	ae = ad + 8
	A = aE
	goto t
e:
	q = af
	goto c
v:
	af = 8535465
	goto e
u:
	q = 8542427
	goto c
w:
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	q = aH + 16
	goto c
}
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, C, D, ao, n int32
	var f, E, ap, F, o, aq, ar, G, H, as, p, g, I, at, J, q int32
	var r, K, au, L, N, c, s, d, O, t, P, Q, h, i, j, e int32
	var R, S, u, v, av, T, k, U, V, w, aw, W, x, y, z, ax int32
	var ay, X, Y, A, B, az, aA, Z, aa, aB, ab, l int32
	if l3 == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ac == ad {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) <= uint32(l2) {
		goto f
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 1 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah != 1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[123]))
	if am == l0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l2) < uint32(C) {
		goto i
	}
	D = C
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = ao
	f = an + D
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = base.B2i32(f == 0)
	if f == 0 {
		o = E
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ap != 0 {
		o = E
		goto c
	}
	F = 1
	n = n + F
	f = f - F
	goto k
b:
	m.StepsLeft = b
	return l
a:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB != 0 {
		goto l
	}
	ab = 1
m:
	l = ab
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r != K {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(l2) {
		goto o
	}
	c = l2
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(s) < uint32(l2) {
		goto q
	}
	d = l2
r:
	if uint32(c) < uint32(d) {
		goto s
	}
	O = d
t:
	t = r + O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = Q
	i = t
	j = P
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= 3 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != v {
		goto w
	}
	w = 4
	h = h + w
	i = i - w
	j = j + w
	goto u
f:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(af) <= uint32(l2) {
		goto a
	}
	goto g
x:
	if o == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[123]))
	if aq == l1 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l2) < uint32(G) {
		goto z
	}
	H = G
A:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = as
	g = ar + H
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = base.B2i32(g == 0)
	if g == 0 {
		q = I
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if at != 0 {
		q = I
		goto d
	}
	J = 1
	p = p + J
	g = g - J
	goto B
c:
	goto x
h:
	o = 1
	goto c
i:
	D = l2
	goto j
C:
	if q == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	goto C
y:
	q = 1
	goto d
z:
	H = l2
	goto A
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3&base.B2i32(au != 0)^base.B2i32(uint32(K) < uint32(r)) != 0 {
		goto D
	}
	L = -1
E:
	m.StepsLeft = b
	return L
D:
	L = 1
	goto E
o:
	c = N
	goto p
q:
	d = s
	goto r
s:
	O = c
	goto t
F:
	x = 0
	if c == d {
		l = x
		goto b
	}
	if uint32(s) < uint32(c) {
		goto G
	}
	A = c - d
	B = t + Q
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		l = x
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if az != 0 {
		goto I
	}
	aa = 1
	A = A + aa
	B = B + aa
	goto H
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3&base.B2i32(aw != 0)^base.B2i32(base.I32_extend8_s(S) < base.I32_extend8_s(R)) != 0 {
		goto K
	}
	W = -1
L:
	m.StepsLeft = b
	return W
v:
	e = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == e {
		goto F
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j+e))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h+e))))
	if R != S {
		goto J
	}
	e = e + 1
	goto M
w:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = 24
	k = 16711935
	U = 8
	if l3&base.B2i32(av != 0)^base.B2i32(uint32(base.I32_rotr(v, T)&k|base.I32_rotr(v&k, U)) < uint32(base.I32_rotr(u, T)&k|base.I32_rotr(u&k, U))) != 0 {
		goto N
	}
	V = -1
O:
	m.StepsLeft = b
	return V
N:
	V = 1
	goto O
K:
	W = 1
	goto L
G:
	y = d - c
	z = t + P
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		l = x
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax == 0 {
		Y = 1
		y = y + Y
		z = z + Y
		goto P
	}
	if l3 == 0 {
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 0 {
		goto R
	}
	X = 1
S:
	m.StepsLeft = b
	return X
Q:
	m.StepsLeft = b
	return 1
R:
	X = -1
	goto S
I:
	if l3 == 0 {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 0 {
		goto U
	}
	Z = -1
V:
	m.StepsLeft = b
	return Z
T:
	m.StepsLeft = b
	return -1
U:
	Z = 1
	goto V
l:
	ab = -1
	goto m
}
func Fn6464(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, S, c, q, T, h, U, V, r, s, W, t, i, X, Y, u int32
	var v, Z, w, x, j, aa, y, ab, ac, z, ad, A, ae, k, B, l int32
	var af, ag, ah, ai, aj, ak, al, f, am, an, n, ao, ap, d, o, p int32
	var C, D, E, aq, F, g, G, ar, as, at, au, av, H, aw, ax, ay int32
	var az, aA, aB, aC, aD, I, J, K, L, N, O, P, Q, R, aE int32
	e = 0
	S = m.G0
	c = S - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q&-2 != 2 {
		goto i
	}
	h = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto j
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn689(m, h, r)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if s == 0 {
		I = h
		J = r
		goto d
	}
	t = s
k:
	i = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if X == 6 {
		goto l
	}
	u = 2
	m.StepsLeft = b - 1
	v = Fn689(m, i, u)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if v == 0 {
		I = i
		J = u
		goto d
	}
	w = v
m:
	x = 12718924
	if q == 2 {
		k = x
		goto c
	}
	j = l0 + 80
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aa - 1 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
	y = 3
	m.StepsLeft = b - 1
	ab = Fn696(m, j, c+284, y)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto p
	}
	K = j
	L = y
	N = 1
q:
	O = N
	P = K
	Q = L
	R = 9
r:
	m.StepsLeft = b - 1
	Fn672(m, R, Q, 0, O, P)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		O = 0
		P = e
		Q = e
		R = 1
		goto r
	}
a:
	m.StepsLeft = b
	return
d:
	K = I
	L = J
	N = 4
	goto q
j:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	t = V
	goto k
l:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	w = Y
	goto m
c:
	*(*int32)(unsafe.Add(a, _consts[124])) = c + 16
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, _consts[123]))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = af + 1
	*(*int32)(unsafe.Add(a, uint32(c+272))) = l
	m.StepsLeft = b - 1
	ag = Fn6456(m, c+280, t)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto s
	}
	m.StepsLeft = b - 1
	aj = Fn6456(m, c+276, w)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto t
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+276))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am != 0 {
		goto u
	}
	n = 0
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = n
	o = ao
	p = ap
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aq != 0 {
		goto x
	}
	F = d
y:
	g = F
f:
	if g != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+276))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(ar) <= 1 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8560143, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn6401(m, c+280)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+276)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+272)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[124])) = 0
	goto e
h:
	if 0 <= A {
		k = c + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 3, 8604362, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
p:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+284))
	A = ad
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	k = x
	goto c
o:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	A = z
	goto h
s:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8409934, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
g:
	av = *(*int32)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	H = Fn6430(m, av, g, c+272, B)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if H != 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	az = Fn6416(m, ay, B)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	goto b
w:
	if 214748364 < d {
		g = n
		goto f
	}
	C = d * 10
	D = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if D^2147483647 < C {
		g = n
		goto f
	}
	E = 1
	d = C + D
	o = o - E
	p = p + E
	goto v
x:
	F = 0 - d
	goto y
z:
	as = *(*int32)(unsafe.Add(a, uint32(G)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at == 0 {
		goto g
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn6465(m, H, 2)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, p, q, r, s, g, t, u, v, h, w, x, y, i, z int32
	var A, e, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, j, S, k, T, l, U, V, W, X, Y, n, Z, aa, ab int32
	var o, ac, ad, f, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	c = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == l2 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 13 < uint32(d) {
		goto c
	}
	if int32(1)<<(uint(d)%32)&13824 != 0 {
		goto d
	}
	if d != 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if p == 1 {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if D&16 == 0 {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	H = Fn6732(m, F, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+28))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	m.StepsLeft = b - 1
	N = Fn6754(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, P, c, 45)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(R)+28))
	S = *(*int32)(unsafe.Add(a, uint32(j)+36))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = S | k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3431
	m.StepsLeft = b
	return c + k
j:
	m.StepsLeft = b
	return l2
b:
	goto j
d:
	c = c + 1
	goto e
c:
	if d == 32 {
		goto d
	}
	if d == 62 {
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ah&16 == 0 {
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	al = Fn6732(m, aj, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	*(*int32)(unsafe.Add(a, uint32(ap))) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3431
	m.StepsLeft = b
	return c
o:
	base.MemoryFill(m, e, int32(0), int32(48))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = T
	goto b
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, q, r, 14)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = t | 4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if u&16 == 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if w&1 != 0 {
		goto r
	}
	i = h
s:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e != 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = y
	goto s
g:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = U | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, V, c, 22)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if X&16 == 0 {
		goto t
	}
u:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+44)))
	if Z&1 != 0 {
		goto v
	}
	o = n
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto x
	}
	base.MemoryFill(m, f, int32(0), int32(48))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	m.StepsLeft = b
	return c + 1
t:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = ab
	goto w
x:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
l:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
}
func Fn6870(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, e, z, j, k, A, B, h, C, D, E, F, G, l, H int32
	var n, I, o, J, K, L, N, O, P, p, Q, R, S, T, U, V int32
	var W, X, Y, f, Z, g, q, aa, ab, r, s, t, u, ac, ad, ae int32
	var af, v, w, ag, ah, i, ai, aj, ak, al, am, x, an, ao, c int32
	_, _, _, _ = G, I, Y, am
	y = m.G0
	d = y - 48
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if z&1 != 0 {
		goto j
	}
	switch e - 1 {
	case 0:
		goto f
	case 1:
		goto k
	case 2:
		goto c
	case 3:
		goto l
	default:
	}
	if e == 40 {
		goto m
	}
	if e == 101 {
		goto f
	}
	if e == 181 {
		goto g
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w != 0 {
		goto n
	}
	i = 0
o:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ai == 41 {
		goto p
	}
h:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	x = 1
q:
	c = x
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	an = Fn6881(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	c = an
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ad == 0 {
		goto r
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+144)) = 3
	c = 1
	goto a
t:
	r = g - 18
	if int32(1)<<(uint(r)%32)&4210721 != 0 {
		goto u
	}
	s = 0
v:
	if s != 0 {
		c = f
		goto a
	}
	t = g - 168
	if int32(1)<<(uint(t)%32)&272629761 != 0 {
		goto w
	}
	u = 0
x:
	if base.B2i32(g == 55)|u != 0 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 11)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	c = f
	goto a
f:
	m.StepsLeft = b - 1
	aa = Fn6889(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	c = aa
	goto a
m:
	m.StepsLeft = b - 1
	V = Fn6907(m, l0, l1, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Y = Fn2339(m, X)
	a = m.M
	b = m.StepsLeft
	f = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if Z&2 == 0 {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	q = g - 100
	if base.B2i32(24 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&16810081 == 0) != 0 {
		goto t
	}
	c = f
	goto a
l:
	m.StepsLeft = b - 1
	T = Fn6915(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
e:
	c = 1
	goto a
j:
	switch e - 40 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if e != 181 {
		goto c
	}
	goto g
z:
	l = 1
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = l
	goto a
A:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k != 0 {
		goto B
	}
	h = 0
C:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if C == 41 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto e
F:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	G = Fn2339(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3518
	goto e
B:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+k<<2-4)))
	h = B
	goto C
D:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D == 2 {
		goto F
	}
	goto E
b:
	m.StepsLeft = b
	return 0
k:
	n = 48
	base.MemoryFill(m, d, int32(0), n)
	base.MemoryCopy(m, d, l1, n)
	m.StepsLeft = b - 1
	I = Fn6737(m, l1)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o == J {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K == o {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if O != P {
		goto H
	}
I:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if R != S {
		goto c
	}
	goto e
G:
	base.MemoryFill(m, d, int32(0), int32(48))
	goto i
H:
	m.StepsLeft = b - 1
	p = Fn6913(m, l0, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = p
	if p != 0 {
		goto d
	}
	goto I
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
u:
	s = base.B2i32(uint32(r) <= 22)
	goto v
w:
	u = base.B2i32(uint32(t) <= 28)
	goto x
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto s
J:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	am = Fn2339(m, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3518
	x = 0
	goto q
n:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+w<<2-4)))
	i = ah
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aj == 2 {
		goto J
	}
	goto h
	goto h
}
func Fn7003(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, c, D, E, d, r, F, i, G, j, H, I, J, k int32
	var K, L, N, O, l, n, P, Q, R, S, T, s, U, V, W, t int32
	var f, u, o, v, X, w, x, Y, Z, y, g, aa, ab, ac, ad, z int32
	var h, ae, af, ag, ah, ai, e, aj, ak, al, am, an, ao int32
	var p, q float64
	_ = al
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	c = Fn2358(m, C, 12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if c == 0 {
		goto h
	}
	d = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch r - 10 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto a
	case 4:
		goto m
	default:
	}
	t = 1
	if r != t {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v&223 != 78 {
		goto n
	}
	w = u
	x = t
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	m.StepsLeft = b - 1
	Y = Fn6998(m, l0, c, w, o+f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = Y
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = e
	if e != 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
h:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = 0
	goto c
a:
	e = 12
	goto c
q:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+52))
	e = W
	goto c
j:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if s != 0 {
		d = s
		goto i
	}
	goto q
e:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if P|32 != 110 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	R = Fn6998(m, l0, c, n+1, n+Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	e = R
	goto c
l:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I != 43 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if k == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if O != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	l = k
	goto e
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	q = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_gt(q, float64(2.147483647e+09)) != 0 {
		j = 2147483647
		goto f
	}
	if base.F64_lt(q, float64(-2.147483648e+09)) != 0 {
		j = -2147483647
		goto f
	}
	j = base.I32_trunc_sat_f64_s(q)
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = 0
	goto c
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if F != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_gt(p, float64(2.147483647e+09)) != 0 {
		i = 2147483647
		goto g
	}
	if base.F64_lt(p, float64(-2.147483648e+09)) != 0 {
		i = -2147483647
		goto g
	}
	i = base.I32_trunc_sat_f64_s(p)
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	l = d + 32
	goto e
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	e = N
	goto c
s:
	switch o - 3 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto a
	}
n:
	if v != 45 {
		goto s
	}
	if uint32(o) < 2 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if X&223 != 78 {
		goto a
	}
	w = f + 2
	x = -1
	goto o
u:
	z = 4
	h = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != z {
		goto w
	}
x:
	if base.B2i32(uint32(z) <= uint32(h)) == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	goto d
t:
	y = 3
	g = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != y {
		goto z
	}
A:
	if base.B2i32(uint32(y) <= uint32(g)) == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967298
	goto d
z:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[125]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[126]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[125]))))
	if ab == ad {
		g = g + 1
		goto y
	}
	goto A
w:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f+h))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[125]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[127]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[125]))))
	if af == ah {
		h = h + 1
		goto v
	}
	goto x
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.StepsLeft = b - 1
	al = Fn2361(m, ak, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn7072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ax, e, ay, I, d, c, k, J, az, aA, aB, aC, aD, aE, K, aF int32
	var aG, f, v, w, aH, L, N, O, x, P, g, Q, R, S, T, l int32
	var y, z, A, U, i, V, W, X, Y, B, Z, aa, ab, n, o, aI int32
	var aJ, aK, ac, ad, aL, aM, ae, af, C, ag, h, ah, ai, aj, ak, p int32
	var D, E, F, al, j, am, an, ao, ap, G, aq, ar, as, q, r, at int32
	var aN, aO, aP, aQ, aR, aS, aT, au, aU, aV, H, aW, aX, aY, aZ, av int32
	var a0, s, t, u, aw int32
	ax = m.G0
	e = ax - 16
	m.G0 = e
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 5
	I = l2 + 1
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = I
	d = I
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(c) < uint32(l3) {
		goto p
	}
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6730(m, aS, c, 2)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
q:
	au = c - d
	if au <= 0 {
		H = c
		goto h
	}
	m.StepsLeft = a - 1
	aU = Fn7066(m, l0, d, au)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto b
	}
	H = c
h:
	m.StepsLeft = a - 1
	aW = Fn7068(m, l0, l1, H)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aw = aW
r:
	m.G0 = e + 16
	m.StepsLeft = a
	return aw
s:
	aw = 0
	goto r
b:
	goto s
d:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = u + 1
	d = t
	goto c
e:
	t = s + 1
	u = s
	goto d
i:
	m.StepsLeft = a - 1
	av = Fn7073(m, l0, f, l3)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = av
	d = av
	goto c
t:
	m.StepsLeft = a - 1
	aY = Fn7066(m, l0, 8388622, 3)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto b
	}
	t = c + 2
	u = f
	goto d
p:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32(k-12) < 2 {
		goto j
	}
	if k == 92 {
		goto u
	}
	if k == 10 {
		goto j
	}
	if k != 0 {
		goto v
	}
	J = c - d
	if 0 < J {
		goto w
	}
x:
	m.StepsLeft = a - 1
	aB = Fn7066(m, l0, 8388622, 3)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto b
	}
	s = c
	goto e
y:
	t = c + 2
	u = f
	goto d
v:
	ac = base.I32_extend8_s(k)
	if ay == ac&255 {
		goto z
	}
	if 0 <= ac {
		t = d
		u = c
		goto d
	}
	ae = e + 12
	af = 1
	C = *(*int32)(unsafe.Add(b, uint32(ae)))
	ag = C + af
	h = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if uint32(h) <= 223 {
		goto A
	}
	if uint32(h) <= 239 {
		goto B
	}
	if 244 < uint32(h) {
		goto k
	}
	if h == 244 {
		goto C
	}
	aj = 191
D:
	if h == 240 {
		goto E
	}
	ak = 128
F:
	p = 3
	D = aj
	E = ak
	F = 7
l:
	al = F & h
	j = ag
	am = p
	an = D
	ao = E
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = 2097151
	if uint32(l3) <= uint32(j) {
		q = ap
		r = j
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(uint32(G) < uint32(ao))|base.B2i32(uint32(an) < uint32(G)) != 0 {
		q = ap
		r = j
		goto f
	}
	aq = G&63 | al<<6
	ar = 1
	as = am - ar
	if as != 0 {
		al = aq
		j = j + ar
		am = as
		an = 191
		ao = 128
		goto G
	}
	q = aq
	r = C + p + 1
f:
	*(*int32)(unsafe.Add(b, uint32(ae))) = r
	if q != 2097151 {
		goto c
	}
	at = c - d
	if 0 < at {
		goto H
	}
m:
	m.StepsLeft = a - 1
	aP = Fn7066(m, l0, 8388622, 3)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if aP == 0 {
		d = aR
		goto c
	}
	goto b
u:
	K = c - d
	if 0 < K {
		goto I
	}
J:
	f = c + 1
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	if uint32(l3) <= uint32(f) {
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch v - 10 {
	case 0, 2:
		goto y
	case 1:
		goto K
	case 3:
		goto L
	default:
	}
	if v == 0 {
		goto t
	}
K:
	if 0 <= base.I32_extend8_s(v) {
		goto i
	}
	N = e + 12
	O = 1
	x = *(*int32)(unsafe.Add(b, uint32(N)))
	P = x + O
	g = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if uint32(g) <= 223 {
		goto M
	}
	if uint32(g) <= 239 {
		goto N
	}
	if 244 < uint32(g) {
		goto n
	}
	if g == 244 {
		goto O
	}
	S = 191
P:
	if g == 240 {
		goto Q
	}
	T = 128
R:
	l = 3
	y = S
	z = T
	A = 7
o:
	U = A & g
	i = P
	V = l
	W = y
	X = z
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = 2097151
	if uint32(l3) <= uint32(i) {
		n = Y
		o = i
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(uint32(B) < uint32(X))|base.B2i32(uint32(W) < uint32(B)) != 0 {
		n = Y
		o = i
		goto g
	}
	Z = B&63 | U<<6
	aa = 1
	ab = V - aa
	if ab != 0 {
		U = Z
		i = i + aa
		V = ab
		W = 191
		X = 128
		goto S
	}
	n = Z
	o = x + l + 1
g:
	*(*int32)(unsafe.Add(b, uint32(N))) = o
	if n != 2097151 {
		d = f
		goto c
	}
	m.StepsLeft = a - 1
	aI = Fn7066(m, l0, 8388622, 3)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(b, uint32(e)+12))
	d = aK
	goto c
j:
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6730(m, aD, c, 7)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 6
	goto q
w:
	m.StepsLeft = a - 1
	az = Fn7066(m, l0, d, J)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto b
	}
	goto x
a:
	m.StepsLeft = a
	return 0
I:
	m.StepsLeft = a - 1
	aF = Fn7066(m, l0, d, K)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto b
	}
	goto J
L:
	w = c + 2
	if uint32(l3) <= uint32(w) {
		goto T
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aH == 10 {
		goto U
	}
	L = f
V:
	s = L
	goto e
T:
	s = f
	goto e
U:
	L = w
	goto V
n:
	n = 2097151
	o = P
	goto g
M:
	if uint32(g) < 194 {
		goto n
	}
	l = O
	y = 191
	z = 128
	A = 31
	goto o
N:
	if g == 237 {
		goto W
	}
	Q = 191
X:
	if g == 224 {
		goto Y
	}
	R = 128
Z:
	l = 2
	y = Q
	z = R
	A = 15
	goto o
W:
	Q = 159
	goto X
Y:
	R = 160
	goto Z
O:
	S = 143
	goto P
Q:
	T = 144
	goto R
z:
	ad = c - d
	if 0 < ad {
		goto aa
	}
ab:
	H = c + 1
	goto h
aa:
	m.StepsLeft = a - 1
	aL = Fn7066(m, l0, d, ad)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto b
	}
	goto ab
k:
	q = 2097151
	r = ag
	goto f
A:
	if uint32(h) < 194 {
		goto k
	}
	p = af
	D = 191
	E = 128
	F = 31
	goto l
B:
	if h == 237 {
		goto ac
	}
	ah = 191
ad:
	if h == 224 {
		goto ae
	}
	ai = 128
af:
	p = 2
	D = ah
	E = ai
	F = 15
	goto l
ac:
	ah = 159
	goto ad
ae:
	ai = 160
	goto af
C:
	aj = 143
	goto D
E:
	ak = 144
	goto F
H:
	m.StepsLeft = a - 1
	aN = Fn7066(m, l0, d, at)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto b
	}
	goto m
	goto m
}
func Fn7145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, T, v, U, V, W, h, j, w, X, Y, Z, aa, x, y int32
	var ab, ac, ad, e, c, z, A, ae, B, C, af, ag, D, ah, E, F int32
	var G, ai, aj, k, l, ak, al, am, an, H, ao, ap, aq, ar, f, n int32
	var I, as, o, J, at, i, au, av, aw, p, q, ax, ay, az, aA, r int32
	var aB, K, s, aC, aD, aE, g, L, N, aF, t, O, aG, P, Q, aH int32
	var u, R, aI, aJ, aK, aL, aM, aN, aO int32
	_, _, _, _ = af, aB, aC, aD
	S = m.G0
	d = S - 48
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l3 != 0 {
		goto j
	}
	v = 12720960
k:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 44
	m.StepsLeft = b - 1
	V = Fn709(m, T, 8633190, d+32)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = h - 16
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+44))
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if y == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	if l3 != 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if D == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if D == ah {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if E != 0 {
		goto o
	}
p:
	G = 10786296
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 4, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
j:
	v = 12721008
	goto k
a:
	m.StepsLeft = b
	return
l:
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, d+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
c:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if base.B2i32(l2 == k)|base.B2i32(l == k) == k {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aq = Fn5468(m, e, H)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = aq
g:
	n = 0
	I = 1
	if f == n {
		p = n
		q = I
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if as == 16 {
		p = n
		q = I
		goto f
	}
	o = 0
	if f == o {
		i = o
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == 0 {
		i = o
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(J)+8))
	i = at
h:
	if i == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av != c {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = 0
	if base.B2i32(z == A)|base.B2i32(z == e) == A {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if B == C {
		goto c
	}
	m.StepsLeft = b - 1
	af = Fn7383(m, c, j, C)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
t:
	m.StepsLeft = b - 1
	Fn6548(m, 10, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F != 0 {
		G = F
		goto q
	}
	goto p
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	am = Fn5469(m, e, ak, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = am
	goto g
s:
	m.StepsLeft = b - 1
	ao = Fn5469(m, e, H, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = ao
	goto g
f:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ax != 0 {
		goto u
	}
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if az != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aA == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if r == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aB = Fn7269(m, c, r)
	a = m.M
	b = m.StepsLeft
	K = c + 12
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	if s == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aC = Fn7269(m, s, r)
	a = m.M
	b = m.StepsLeft
	K = s + 24
	goto w
i:
	m.StepsLeft = b - 1
	Fn5434(m, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	p = f
	q = 0
	goto f
u:
	m.StepsLeft = b - 1
	Fn5434(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto v
e:
	m.StepsLeft = b - 1
	aD = Fn5432(m, e, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if l3 == 0 {
		goto x
	}
	if g != 0 {
		goto y
	}
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aI == 2 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if aK != 13 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aL != 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aN = Fn5025(m, aM, 8576377)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
d:
	if q == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
x:
	if g != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn6528(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto d
B:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = 2
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if aF == N {
		goto D
	}
	t = 3
E:
	if uint32(t) < uint32(L) {
		goto F
	}
	O = t
G:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	goto C
D:
	t = N
	goto E
F:
	O = L
	goto G
y:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if aH == Q {
		goto H
	}
	u = 3
I:
	if uint32(u) < uint32(P) {
		goto J
	}
	R = u
K:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	goto z
H:
	u = Q
	goto I
J:
	R = P
	goto K
A:
	m.StepsLeft = b - 1
	Fn7586(m, p, l1, j)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7188(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ak, i, al, L, am, j, d, an, w, k, ao, N, O, x, y int32
	var P, Q, ap, aq, R, l, S, n, T, ar, z, A, U, as, at, au int32
	var B, V, av, W, X, aw, o, p, q, r, s, ax, Y, C, D, Z int32
	var ay, az, aA, c, aB, E, aa, aC, e, ab, g, ac, aD, aE, aF, F int32
	var G, ad, H, I, ae, aG, af, t, aH, aI, aJ, aK, aL, ag, aM, aN int32
	var u, J, h, aO, ah, K, aP, ai, v, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, aj, a1 int32
	_, _, _ = aR, aV, aY
	f = 0
	ak = m.G0
	i = ak - 16
	m.G0 = i
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al != 2 {
		goto m
	}
	j = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[128]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an == 8 {
		goto n
	}
	B = d
o:
	V = 1
	if B == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)+4))
	o = j
	p = 0
	q = V
	r = av + 16
	s = 3
d:
	m.StepsLeft = b - 1
	Fn672(m, s, q, r, p, o)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = C - 16
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if Z == 0 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(Z)))
	if U&-2 == 2 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	switch aa - 9 {
	case 0, 4:
		goto i
	default:
		e = E
		ab = aa
	}
s:
	if ab == 1 {
		goto t
	}
u:
	aH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	m.StepsLeft = b - 1
	aJ = Fn6514(m, aI+8)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	ag = Fn5414(m, aL, aJ, 8396716, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ag != 0 {
		u = ag
		J = 1
		goto e
	}
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aj = 0
v:
	m.StepsLeft = b - 1
	Fn5395(m, aj)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto c
m:
	L = 2
	m.StepsLeft = b - 1
	Fn671(m, L, L)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		o = 0
		p = f
		q = f
		r = f
		s = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
w:
	W = 2
	m.StepsLeft = b - 1
	X = Fn689(m, A, W)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if X != 0 {
		Y = X
		goto h
	}
	o = A
	p = 4
	q = W
	r = f
	s = 9
	goto d
n:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		z = w
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if k == d {
		z = w
		goto j
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ao&1 != 0 {
		goto x
	}
	R = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(l == d)
	if l == d {
		n = S
		goto f
	}
	if l != 0 {
		R = l
		goto y
	}
	n = S
f:
	T = n
z:
	if T == 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	z = ar
j:
	A = l0 - -64
	U = *(*int32)(unsafe.Add(a, uint32(z-8)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if as != 6 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	Y = at
	goto h
A:
	au = *(*int32)(unsafe.Add(a, _consts[128]))
	B = au
	goto o
x:
	N = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if N == 0 {
		goto B
	}
	O = N + 1
	x = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = O - 1
	P = 0
	Q = base.B2i32(y != P)
	if y == P {
		n = Q
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+288))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+x)))
	if aq != d {
		O = y
		x = x + 4
		goto C
	}
	n = Q
	goto f
B:
	T = 0
	goto z
p:
	o = j
	p = 18
	q = V
	r = f
	s = 9
	goto d
q:
	ay = *(*int32)(unsafe.Add(a, uint32(C)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, i)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
r:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = c
	ab = aB
	goto s
i:
	m.StepsLeft = b - 1
	Fn6548(m, 7, 1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = b - 1
	h = Fn6950(m, D, u, Y)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	ah = C - 12
	K = *(*int32)(unsafe.Add(a, uint32(ah)))
	if K == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ai = aP + 1
	if ai == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ai
k:
	v = *(*int32)(unsafe.Add(a, uint32(ah)))
	switch U - 2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	aR = Fn7213(m, v, h, aQ, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	if J == 0 {
		goto c
	}
	aj = u
	goto v
t:
	g = 0
	ac = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ac == g {
		F = g
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aD != 13 {
		F = g
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	aF = Fn6526(m, e, aE)
	a = m.M
	b = m.StepsLeft
	F = aF
l:
	if F == 0 {
		u = e
		J = g
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = 8509412
	if G == ad {
		goto G
	}
	if G == 0 {
		goto H
	}
	H = G
	I = ad
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ae != aG {
		goto J
	}
	af = 1
	if ae != 0 {
		H = H + af
		I = I + af
		goto I
	}
	t = 1
g:
	if t == 0 {
		u = e
		J = g
		goto e
	}
	goto u
G:
	t = 1
	goto g
H:
	t = 0
	goto g
J:
	t = 0
	goto g
E:
	m.StepsLeft = b - 1
	Fn7217(m, v, h, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
D:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aY = Fn7213(m, v, h, c, aX)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
F:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aV = Fn7213(m, v, h, aT, aU)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, l, c, A, O, P, f, Q, B, C, g, u, R, n, e, S int32
	var D, T, U, V, W, o, h, X, Y, Z, v, p, aa, i, j, ab int32
	var E, ac, q, ad, ae, af, ag, F, G, w, d, k, x, H, y, I int32
	var ah, ai, J, aj, r, K, L, N, ak, al, am, s, an, ao, z, ap int32
	var aq, ar, as, at, au int32
	_, _, _ = V, ae, aq
	t = 0
	l = m.G0
	c = l + -64
	m.G0 = c
	A = l + -44
	m.StepsLeft = b - 1
	Fn4504(m, A, t, t, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4516(m, A)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = l2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ag != 1 {
		goto f
	}
	F = 0
	G = f + 44
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(G)))
	if w != 0 {
		F = w
		G = w + 24
		goto j
	}
	d = F
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[130]))
	H = 0
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if x == y {
		goto l
	}
	if y&1 != 0 {
		goto m
	}
	I = y
n:
	if I != 0 {
		r = H
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	ai = Fn5025(m, ah, x)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		r = H
		goto d
	}
	J = 1
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aj != 0 {
		r = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	r = J
d:
	K = r
o:
	if K == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+40))
	if N == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+36))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if al != 0 {
		goto p
	}
	s = 0
q:
	m.StepsLeft = b - 1
	an = Fn6521(m, l0, s, N)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if s != 0 {
		goto r
	}
	z = 8762000
s:
	m.StepsLeft = b - 1
	ap = Fn10596(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aq = Fn4543(m, l+-44, z, ap, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d = as
	goto k
a:
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Fn4563(m, l+-44)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	C = 24
	g = Q + B*C - C
	u = B
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto t
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if R == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	e = *(*int32)(unsafe.Add(a, uint32(g+20)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S == 0 {
		goto v
	}
w:
	U = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	V = Fn718(m, c, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = 1
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X == 0 {
		v = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Y&64 != 0 {
		v = 6
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	v = 262
g:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = v
	if n == 0 {
		q = o
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if p == 0 {
		q = o
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aa == 0 {
		q = o
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn10596(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	E = j + 16
	if i != 0 {
		goto x
	}
y:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(E+i))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = j
	q = 262
e:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = q
	m.StepsLeft = b - 1
	Fn7586(m, l2, h - -64, l3)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn4552(m, l1, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	g = g - 24
	u = u - 1
	goto u
v:
	if n == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if T == 0 {
		goto c
	}
	goto w
x:
	base.MemoryCopy(m, E, p, i)
	goto y
f:
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	f = at
	goto h
l:
	K = 1
	goto o
m:
	I = 0
	goto n
p:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = am
	goto q
r:
	z = s
	goto s
}
func Fn7298(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, ac, G, ad, ae, H, I, af, ag, ah, ai, f, r, J, aj int32
	var K, o, ak, L, N, s, p, al, d, g, t, am, u, v, w, O int32
	var an, P, h, ao, Q, e, R, ap, x, S, y, z, T, aq, U, q int32
	var ar, A, B, C, V, as, W, i, D, at, X, E, j, k, au, Y int32
	var av, aw, Z, ax, F, l, n, ay, aa, az int32
	ab = m.G0
	c = ab - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	if l2 != 0 {
		goto i
	}
	G = 8461380
j:
	m.StepsLeft = b - 1
	ad = Fn709(m, ac, G, c+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H-16)))
	if I == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ai == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(r) <= 14 {
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	s = aj
n:
	if s == 0 {
		goto a
	}
	p = s
o:
	if l2 != 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Z = Fn5466(m, p, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if Z == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if F == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn10596(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn4978(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	aa = n + 16
	if l != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l+aa))) = uint8(az)
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	G = 8718405
	goto j
b:
	m.StepsLeft = b
	return
k:
	af = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
s:
	if f == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K == 0 {
		goto h
	}
	o = K
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ak == 1 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if L != 0 {
		o = L
		goto t
	}
h:
	N = 0
v:
	s = N
	goto n
l:
	J = int32(1) << (uint(r) % 32)
	if J&23616 != 0 {
		goto a
	}
	if J&8704 != 0 {
		goto s
	}
	if r == 1 {
		p = f
		goto o
	}
	goto m
u:
	N = o
	goto v
p:
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if al != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if t == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if am == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == d {
		goto x
	}
	if u == 0 {
		goto y
	}
	if d == 0 {
		goto z
	}
	v = u
	w = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O != an {
		goto B
	}
	P = 1
	if O != 0 {
		v = v + P
		w = w + P
		goto A
	}
	h = 1
c:
	if h == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+36))
	X = ao + 12
C:
	E = *(*int32)(unsafe.Add(a, uint32(X)))
	if E == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn10596(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	Y = k + 16
	if j != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(j+Y))) = uint8(av)
	goto a
F:
	X = e + 8
	goto C
e:
	Q = g + 44
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	if e != 0 {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if D == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if at == 1 {
		g = D
		goto w
	}
	goto a
x:
	h = 1
	goto c
y:
	h = 0
	goto c
z:
	h = 0
	goto c
B:
	h = 0
	goto c
H:
	R = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if R == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ap == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = 8443007
	if x == S {
		goto I
	}
	if x == 0 {
		goto J
	}
	y = x
	z = S
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if T != aq {
		goto L
	}
	U = 1
	if T != 0 {
		y = y + U
		z = z + U
		goto K
	}
	q = 1
g:
	if q == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if A == d {
		goto M
	}
	if A == 0 {
		goto N
	}
	if d == 0 {
		goto O
	}
	B = A
	C = d
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if V != as {
		goto Q
	}
	W = 1
	if V != 0 {
		B = B + W
		C = C + W
		goto P
	}
	i = 1
d:
	if i != 0 {
		goto F
	}
f:
	Q = e + 24
	goto G
I:
	q = 1
	goto g
J:
	q = 0
	goto g
L:
	q = 0
	goto g
M:
	i = 1
	goto d
N:
	i = 0
	goto d
O:
	i = 0
	goto d
Q:
	i = 0
	goto d
D:
	base.MemoryCopy(m, Y, E, j)
	goto E
q:
	base.MemoryCopy(m, aa, F, l)
	goto r
}
func Fn7512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, b, o, p, q, f, r, N, d, g, s, h, t, u, O, v int32
	var w, i, P, Q, R, x, y, j, z, A, B, C, k, S, T, U int32
	var V, W, X, Y, l, Z, aa, ab, ac, D, ad, E, n, F, ae, af int32
	var G, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, H, as, I int32
	var at, au, av, J, aw, ax, ay, az, e int32
	var K int64
	_, _, _ = O, R, ah
	L = m.G0
	b = L - 20608
	m.G0 = b
	o = 10328920
	p = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	m.StepsLeft = c - 1
	q = Fn10596(m, p)
	a = m.M
	c = m.StepsLeft
	f = 0
	if q == f {
		d = f
		goto d
	}
	m.StepsLeft = c - 1
	r = Fn2583(m, 10329312, p, q)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		d = f
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = N
d:
	if d != 0 {
		goto h
	}
i:
	base.MemoryFill(m, b+20536, int32(0), int32(44))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = b + 32
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 65533
	s = b + 16416
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	h = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20524
	t = b + 20580
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = u
	O = base.B2i32(g == 27)
	if g == 27 {
		goto j
	}
	v = u
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = v
	if g == 27 {
		goto l
	}
	w = 8648743
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = b + 28
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	R = base.B2i32(i == 27)
	if i == 27 {
		goto n
	}
	x = 3661
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if i == 27 {
		goto p
	}
	y = 3663
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	j = -1
	z = b + 12
	A = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	B = 0
	if base.B2i32(13 < uint32(A))|base.B2i32(int32(1)<<(uint(A)%32)&10752 == B) == B {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	m.StepsLeft = c - 1
	X = Fn6633(m, z, l3, W)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = V
	l = X
e:
	if l != 0 {
		e = j
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if Z == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 8 {
		goto s
	}
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if D == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	if uint32(ad) < uint32(E+n) {
		goto b
	}
	F = n << 2
	if F != 0 {
		goto u
	}
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = af + n
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	if G != 0 {
		goto w
	}
x:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 8 {
		goto y
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	if J != 0 {
		goto A
	}
f:
	e = 0
c:
	m.G0 = b + 20608
	m.StepsLeft = c
	return e
h:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = b + 16416
	goto i
j:
	v = 3
	goto k
l:
	w = 8388622
	goto m
n:
	x = 3660
	goto o
p:
	y = 3662
	goto q
r:
	C = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if k == C {
		l = C
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = c - 1
	T = Fn6633(m, z, k, S)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		l = T
		goto e
	}
a:
	m.StepsLeft = c
	return 0
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	if ac == 0 {
		goto b
	}
	goto t
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	base.MemoryCopy(m, ae+E<<2, D, F)
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = c - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, t, b+8, G<<2+h)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, s, ak)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		e = j
		goto c
	}
	goto x
y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	if aq == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	if uint32(ar) < uint32(H+3) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	I = as + H
	at = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(at)
	au = int32(*(*uint16)(unsafe.Add(a, _consts[148])))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = av + 3
g:
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, aw, b+16416, J)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		e = j
		goto c
	}
	goto f
	goto f
}
func Fn7693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, d, s, h, E, F, G, H, e, i, I, J, j, K, t int32
	var q, k, l, L, N, O, P, n, u, f, c, g, v, Q, R, w int32
	var x, S, T, U, V, W, X, Y, y, z, Z, A, r, aa, ab, ac int32
	var ad, B, o, ae, af, ag, ah, ai, aj, ak, C, al, am, an int32
	var ao int64
	_, _, _ = V, ae, am
	p = 0
	D = m.G0
	d = D - 32
	m.G0 = d
	if l2 == p {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn4501(m, l2, 8469272, 6)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = l1
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if E == 4 {
		goto i
	}
	m.StepsLeft = b - 1
	G = Fn4660(m, h, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
e:
	m.StepsLeft = b - 1
	i = Fn4501(m, l2, 8441718, 7)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto j
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if I == 10 {
		goto k
	}
	j = i
l:
	if e == 1024 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if K == 7 {
		goto n
	}
	t = 0
o:
	q = l4
	k = t
f:
	m.StepsLeft = b - 1
	l = Fn4501(m, l2, 8446207, 5)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		f = e
		c = q
		g = k
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if L == 4 {
		goto p
	}
	m.StepsLeft = b - 1
	O = Fn4660(m, l, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = O
q:
	if n&83886080 != 0 {
		goto r
	}
	u = n | 33554432
s:
	f = e
	c = u
	g = k
c:
	v = 402653184
	if c&v == v {
		goto t
	}
	w = c & 268435456
	x = c & 134217728
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if S == 7 {
		goto u
	}
	if c&16777216 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn7689(m, l0, f, c, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c&67108864 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[57]))
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao
	m.StepsLeft = b - 1
	C = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	m.StepsLeft = b - 1
	am = Fn4551(m, C, d+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
h:
	if l1 == -1 {
		goto w
	}
	if l3&83886080 != 0 {
		goto x
	}
	s = l3 | 33554432
y:
	f = l1
	c = s
	g = p
	goto c
w:
	f = l3
	c = l4
	g = p
	goto c
x:
	s = l3
	goto y
i:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	e = F
	goto e
a:
	m.StepsLeft = b
	return
j:
	q = l4
	k = 0
	goto f
k:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	j = J + 8
	goto l
m:
	q = 0
	k = j
	goto f
n:
	t = j
	goto o
p:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N
	goto q
r:
	u = n
	goto s
t:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	m.StepsLeft = b - 1
	Fn679(m, l5, 8641941, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
u:
	if c&33554432 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn7694(m, l0, f, c, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if w != 0 {
		goto A
	}
	if x != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	U = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	V = Fn506(m, U, 8687552, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
v:
	if w != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if x != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
C:
	Y = *(*int32)(unsafe.Add(a, _consts[149]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if y == 10 {
		goto E
	}
	A = l0
	r = y
F:
	switch r {
	case 0:
		B = 8510066
		goto g
	default:
	case 2:
		goto G
	case 3:
		goto H
	case 8:
		goto I
	}
	m.StepsLeft = b - 1
	ad = Fn667(m, r)
	a = m.M
	b = m.StepsLeft
	o = ad
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	ae = Fn527(m, Y, 0, 8690043, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
E:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	r = Z
	goto F
g:
	o = B
	goto d
H:
	B = 8535465
	goto g
G:
	o = 8542427
	goto d
I:
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o = ac + 16
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
}
func Fn7857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, O, b, r, P, Q, R, S, s, t, u, T, U, V, v, W int32
	var w, x, X, y, Y, Z, z, aa, ab, A, B, l, C, n, D, ac int32
	var ad, o, ae, af, ag, E, p, F, ah, G, ai, H, aj, ak, al, I int32
	var am, an, J, K, L, ao, q, ap, aq, ar, as, N, at, f, g, h int32
	var i, j, k, au, av, e int32
	var aw int64
	_, _ = Q, T
	d = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if r == 3 {
		goto i
	}
	s = 2
	if r&s != 0 {
		goto j
	}
	t = s
k:
	u = t
l:
	if u != l2 {
		goto m
	}
	v = b + 10
	m.StepsLeft = c - 1
	Fn7833(m, l0, v, l2)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	x = 768
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if X&32 != 0 {
		goto n
	}
	y = base.B2i32(w&2048 == 0)
o:
	if y == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = c - 1
	Z = Fn2088(m, Y, v, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = Z
d:
	z = 0
	m.StepsLeft = c - 1
	aa = Fn7840(m, l0, z, z)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		e = d
		goto b
	}
	A = b + 6
	B = b + 2
	l = b + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if C == 3 {
		goto p
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if C&2 == 0 {
		goto q
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if 9 <= uint32(p) {
		goto r
	}
	if H != 0 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if al != 0 {
		goto e
	}
	I = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if am == I {
		J = I
		K = d
		goto f
	}
e:
	m.StepsLeft = c - 1
	Fn7795(m, l0, 8467518)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = d
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if P&2 != 0 {
		u = 1
		goto l
	}
	m.StepsLeft = c - 1
	Q = Fn7840(m, l0, l2, 0)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn7795(m, l0, 8569460)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		e = d
		goto b
	}
a:
	m.StepsLeft = c
	return 0
j:
	t = 6
	goto k
m:
	m.StepsLeft = c - 1
	T = Fn7840(m, l0, l2, 0)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn7795(m, l0, 8575918)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = d
	goto b
n:
	y = base.B2i32(w&x != x)
	goto o
c:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(h)
	k = 0
	if base.B2i32(b == k)|(base.B2i32(l0 == k)|base.B2i32(l1 == k)) == k {
		goto s
	}
t:
	e = 3
	goto b
p:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	if l1 == 0 {
		goto g
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if D == 0 {
		goto g
	}
	if uint32(D) <= uint32(n) {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	o = ad + n*3
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	g = A
	h = ag
	i = l
	j = 0
	goto c
g:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	g = B
	h = d
	i = l
	j = E
	goto c
u:
	m.StepsLeft = c - 1
	Fn7795(m, l0, 8399252)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = d
	goto b
h:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(at)
	f = F<<8 | N
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(f)
	g = b + 4
	h = f
	i = B
	j = f
	goto c
q:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if 9 <= uint32(p) {
		goto v
	}
	if F == 0 {
		goto w
	}
x:
	m.StepsLeft = c - 1
	Fn7795(m, l0, 8511436)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = d
	goto b
v:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	N = ah
	goto h
w:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if int32(uint32(G)>>(uint(p)%32)) == 0 {
		N = G
		goto h
	}
	goto x
f:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	q = 8
	ap = ao | H<<(uint(q)%32)
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ar = aq | J<<(uint(q)%32)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	g = A
	h = as | K<<(uint(q)%32)
	i = l
	j = L
	goto c
r:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	J = ak
	K = aj
	goto f
s:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+138)) = uint16(au)
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+130)) = aw
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av | 32
	goto t
}
func Fn8034(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aT, aU, c, aV, d, aW, k, Z, aa, ab, t, D, aX, E, ac int32
	var u, ad, ae, aY, v, aZ, a0, a1, F, i, a2, j, a3, af, a4, a5 int32
	var a6, l, G, w, ag, ah, H, a7, ai, aj, I, x, ak, al, J, a8 int32
	var am, an, n, a9, ao, ba, ap, aq, ar, bb, bc, as, at, e, au, f int32
	var av, g, aw, bd, o, ax, ay, az, y, K, be, L, aA, z, aB, N int32
	var O, bf, aC, aD, aE, h, A, P, B, C, bg, bh, aF, bi, aG, bj int32
	var aH, bk, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bl, Q int32
	var R, S, T, U, V, W, X, Y, aS, p, q, r float32
	s = 0
	if l0 == s {
		Q = s
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = Fn7712(m, aT, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if c == 0 {
		Q = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = 1
	d = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	if aW == d {
		goto f
	}
	ae = 2130706432
g:
	m.StepsLeft = b - 1
	Fn7742(m, c, d, d, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn7746(m, c, l0, v, v, v, v, aZ, a0)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[151])))
	if a1 != 0 {
		goto h
	}
	F = 4102
i:
	i = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < a2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7713(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Q = 1
e:
	m.StepsLeft = b
	return Q
a:
	m.StepsLeft = b
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = 0
	if Z < k {
		goto l
	}
	aa = Z
m:
	ab = c + 3088
	t = d
	D = ab
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != aa {
		goto o
	}
	if k == 256 {
		ad = -1
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 1
	E = k
q:
	ac = E << 2
	*(*int32)(unsafe.Add(a, uint32(ab+ac))) = 0
	u = c + ac
	*(*int32)(unsafe.Add(a, uint32(u+1040))) = d
	*(*int32)(unsafe.Add(a, uint32(u+16))) = d
	*(*int32)(unsafe.Add(a, uint32(u+2064))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[152]))) = 127
	ad = E
p:
	ae = ad
	goto g
l:
	aa = k
	goto m
o:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if aX != 0 {
		E = t
		goto q
	}
	t = t + 1
	D = D + 4
	goto n
h:
	F = 4101
	goto i
k:
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(j < a3) {
		i = i + 1
		goto j
	}
	m.StepsLeft = b - 1
	af = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, c, j, i)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	if a5 != 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+6200+af<<2)))
	l = a6
t:
	R = float32(0)
	G = l1
	w = 0
	S = R
	T = R
	U = R
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 3 {
		goto v
	}
	p = base.F32_add(l3, base.F32_div(U, l2))
	if 2139095040 <= uint32(base.I32_reinterpret_f32(p)&2147483647) {
		goto w
	}
	if base.F32_gt(p, float32(255)) != 0 {
		goto x
	}
	if base.F32_lt(p, float32(0)) != 0 {
		goto y
	}
	e = base.I32_trunc_sat_f32_s(p)
b:
	q = base.F32_add(l3, base.F32_div(S, l2))
	if 2139095040 <= uint32(base.I32_reinterpret_f32(q)&2147483647) {
		goto z
	}
	if base.F32_gt(q, float32(255)) != 0 {
		goto A
	}
	if base.F32_lt(q, float32(0)) != 0 {
		goto B
	}
	f = base.I32_trunc_sat_f32_s(q)
c:
	r = base.F32_add(l3, base.F32_div(T, l2))
	if 2139095040 <= uint32(base.I32_reinterpret_f32(r)&2147483647) {
		goto C
	}
	if base.F32_gt(r, float32(255)) != 0 {
		goto D
	}
	if base.F32_lt(r, float32(0)) != 0 {
		goto E
	}
	g = base.I32_trunc_sat_f32_s(r)
d:
	aw = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[151])))
	if bd == aw {
		goto F
	}
	N = f<<8 + e<<16 + g + l<<24
G:
	if N == -1 {
		goto H
	}
	aR = N
I:
	m.StepsLeft = b - 1
	Fn7725(m, l0, j, i, aR)
	a = m.M
	b = m.StepsLeft
	j = j + 1
	goto r
s:
	l = int32(uint32(af)>>24) & 127
	goto t
v:
	ag = w + (i - 1)
	ah = 0
	if ah < ag {
		goto J
	}
	H = ah
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = a7 - 1
	if H < ai {
		goto L
	}
	aj = ai
M:
	I = G
	x = -1
	V = S
	W = T
	X = U
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 2 {
		goto O
	}
	G = G + 12
	w = w + 1
	S = V
	T = W
	U = X
	goto u
J:
	H = ag
	goto K
L:
	aj = H
	goto M
O:
	ak = x + j
	al = 0
	if al < ak {
		goto P
	}
	J = al
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = a8 - 1
	if J < am {
		goto R
	}
	an = am
S:
	m.StepsLeft = b - 1
	n = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, c, an, aj)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Y = *(*float32)(unsafe.Add(a, uint32(I)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	if ao != 0 {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	ap = ba
U:
	if ao != 0 {
		goto V
	}
	ar = n << 2
	bb = *(*int32)(unsafe.Add(a, uint32(c+2064+ar)))
	bc = *(*int32)(unsafe.Add(a, uint32(ar+(c+1040))))
	as = bb
	aS = base.F32_convert_i32_s(bc)
W:
	I = I + 4
	x = x + 1
	V = base.F32_add(V, base.F32_mul(Y, aS))
	W = base.F32_add(W, base.F32_mul(Y, base.F32_convert_i32_s(as)))
	X = base.F32_add(X, base.F32_mul(Y, base.F32_convert_i32_s(ap)))
	goto N
P:
	J = ak
	goto Q
R:
	an = J
	goto S
T:
	ap = int32(uint32(n)>>16) & 255
	goto U
V:
	aq = 255
	as = n & aq
	aS = base.F32_convert_i32_u(int32(uint32(n)>>8) & aq)
	goto W
w:
	if base.F32_gt(p, float32(0)) != 0 {
		goto X
	}
	at = 0
Y:
	e = at
	goto b
X:
	at = 255
	goto Y
x:
	e = 255
	goto b
y:
	e = 0
	goto b
z:
	if base.F32_gt(q, float32(0)) != 0 {
		goto Z
	}
	au = 0
aa:
	f = au
	goto c
Z:
	au = 255
	goto aa
A:
	f = 255
	goto c
B:
	f = 0
	goto c
C:
	if base.F32_gt(r, float32(0)) != 0 {
		goto ab
	}
	av = 0
ac:
	g = av
	goto d
ab:
	av = 255
	goto ac
D:
	g = 255
	goto d
E:
	g = 0
	goto d
F:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = 0
	if ax < o {
		goto ad
	}
	ay = ax
ae:
	az = l0 + 3088
	y = aw
	K = az
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != ay {
		goto ag
	}
	if o == 256 {
		aB = -1
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	L = o
ai:
	aA = L << 2
	*(*int32)(unsafe.Add(a, uint32(az+aA))) = 0
	z = l0 + aA
	*(*int32)(unsafe.Add(a, uint32(z+1040))) = f
	*(*int32)(unsafe.Add(a, uint32(z+16))) = e
	*(*int32)(unsafe.Add(a, uint32(z+2064))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[152]))) = l
	aB = L
ah:
	N = aB
	goto G
ad:
	ay = o
	goto ae
ag:
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if be != 0 {
		L = y
		goto ai
	}
	y = y + 1
	K = K + 4
	goto af
H:
	O = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[151])))
	if bf == O {
		goto aj
	}
	aQ = f<<8 + e<<16 + g + l<<24
ak:
	aR = aQ
	goto I
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = 0
	if aD < aC {
		goto al
	}
	aE = aD
am:
	h = l0 + 6200
	A = -1
	P = 1
	B = O
	C = O
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == aE {
		aQ = A
		goto ak
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h-3112)))
	if bg == 0 {
		goto ao
	}
	aN = A
	aO = P
	aP = C
ap:
	h = h + 4
	A = aN
	P = aO
	B = B + 1
	C = aP
	goto an
al:
	aE = aC
	goto am
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(h-5160)))
	aF = bh - f
	bi = *(*int32)(unsafe.Add(a, uint32(h-6184)))
	aG = bi - e
	bj = *(*int32)(unsafe.Add(a, uint32(h-4136)))
	aH = bj - g
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = bk - l
	aJ = aF*aF + aG*aG + aH*aH + aI*aI
	aK = P | base.B2i32(aJ < C)
	if aK != 0 {
		goto aq
	}
	aL = C
ar:
	if aK != 0 {
		goto as
	}
	aM = A
at:
	aN = aM
	aO = 0
	aP = aL
	goto ap
aq:
	aL = aJ
	goto ar
as:
	aM = B
	goto at
}
func Fn8063(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, am, c, an, P, ao, t, f, ap, aq, u, ar, Q, R, E, F int32
	var S, T, as, at, U, v, V, w, W, au, G, X, av, H, aw, ax int32
	var Y, ay, az, I, aA, aB, Z, aC, aD, J, aa, aE, aF, aG, aH, K int32
	var aI, aJ, ab, aK, aL, g, h, i, j, k, aM, x, aN, y, aO, z int32
	var aP, A, aQ, aR, d, ac, aS, p, ad, ae, af, ag, l, n, o, q int32
	var r, aT, aU, aV, ah, aW, ai, aX, aj, aY, ak, L, N, s, al, B int32
	var C, D, O int32
	e = 0
	am = m.G0
	c = am - 80
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an != 5 {
		goto l
	}
	t = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[153]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 8 {
		goto m
	}
	G = f
n:
	X = 1
	if G == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g = 0
	h = X
	i = t
	j = av + 16
	k = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, k, h, j, g, i)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 256 <= uint32(x) {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 256 <= uint32(y) {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 256 <= uint32(z) {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if 128 <= uint32(A) {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	d = *(*int32)(unsafe.Add(a, uint32(aR-40)))
	ac = 0
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	if aS == ac {
		goto t
	}
	O = y<<8 + x<<16 + z + A<<24
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto c
l:
	P = 5
	m.StepsLeft = b - 1
	Fn671(m, P, P)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		g = 0
		h = e
		i = e
		j = e
		k = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	H = l0 - -64
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw == 4 {
		goto u
	}
	Y = 2
	m.StepsLeft = b - 1
	ay = Fn696(m, H, c+76, Y)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto i
	}
	g = 0
	h = Y
	i = H
	j = e
	k = 9
	goto b
m:
	if f == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if u == f {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ar&1 != 0 {
		goto v
	}
	U = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(v == f)
	if v == f {
		w = V
		goto f
	}
	if v != 0 {
		U = v
		goto w
	}
	w = V
f:
	W = w
x:
	if W != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, _consts[153]))
	G = au
	goto n
v:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if Q == 0 {
		goto y
	}
	R = Q + 1
	E = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = R - 1
	S = 0
	T = base.B2i32(F != S)
	if F == S {
		w = T
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)+288))
	at = *(*int32)(unsafe.Add(a, uint32(as+E)))
	if at != f {
		R = F
		E = E + 4
		goto z
	}
	w = T
	goto f
y:
	W = 0
	goto x
o:
	g = 18
	h = X
	i = t
	j = e
	k = 9
	goto b
i:
	I = l0 + 80
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aA == 4 {
		goto A
	}
	Z = 3
	m.StepsLeft = b - 1
	aC = Fn696(m, I, c+72, Z)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto j
	}
	g = 0
	h = Z
	i = I
	j = e
	k = 9
	goto b
u:
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ax
	goto i
j:
	J = l0 + 96
	aa = 4
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aE == aa {
		goto B
	}
	m.StepsLeft = b - 1
	aG = Fn696(m, J, c+68, 4)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto k
	}
	g = 0
	h = aa
	i = J
	j = e
	k = 9
	goto b
A:
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aB
	goto j
k:
	K = l0 + 112
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aI == 4 {
		goto C
	}
	ab = 5
	m.StepsLeft = b - 1
	aK = Fn696(m, K, c - -64, ab)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto g
	}
	g = 0
	h = ab
	i = K
	j = e
	k = 9
	goto b
B:
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aF
	goto k
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aJ
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = 255
	m.StepsLeft = b - 1
	Fn679(m, 2, 8691698, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 3, 8691698, c+16)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 4, 8691698, c+32)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 127
	m.StepsLeft = b - 1
	Fn679(m, 5, 8691698, c+48)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
t:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = 0
	if ad < p {
		goto D
	}
	ae = ad
E:
	af = -1
	ag = d + 6200
	l = ag
	n = ac
	o = af
	q = af
	r = 260100
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != ae {
		goto G
	}
	if o == -1 {
		goto H
	}
	N = o
I:
	s = N << 2
	*(*int32)(unsafe.Add(a, uint32(d+1040+s))) = y
	*(*int32)(unsafe.Add(a, uint32(s+(d+16)))) = x
	*(*int32)(unsafe.Add(a, uint32(s+(d+2064)))) = z
	*(*int32)(unsafe.Add(a, uint32(s+ag))) = A
	*(*int32)(unsafe.Add(a, uint32(s+(d+3088)))) = 0
	al = N
J:
	O = al
	goto h
D:
	ae = p
	goto E
d:
	l = l + 4
	n = n + 1
	o = B
	q = C
	r = D
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, uint32(l-3112)))
	if aT != 0 {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	if n == aU {
		B = o
		C = q
		D = r
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l-5160)))
	ah = aV - y
	aW = *(*int32)(unsafe.Add(a, uint32(l-6184)))
	ai = aW - x
	aX = *(*int32)(unsafe.Add(a, uint32(l-4136)))
	aj = aX - z
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = aY - A
	L = ah*ah + ai*ai + aj*aj + ak*ak
	if r <= L {
		B = o
		C = q
		D = r
		goto d
	}
	if L != 0 {
		B = o
		C = n
		D = L
		goto d
	}
	O = n
	goto h
K:
	B = n
	C = q
	D = r
	goto d
H:
	if p == 256 {
		al = q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + 1
	N = p
	goto I
}
func Fn8064(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ak, c, al, H, am, l, e, an, ao, n, ap, I, J, t, u int32
	var K, L, aq, ar, N, o, O, p, P, as, v, Q, at, w, au, av int32
	var R, aw, ax, x, ay, az, S, aA, aB, y, T, aC, aD, aE, aF, z int32
	var aG, aH, U, aI, aJ, f, g, h, i, j, aK, A, aL, B, aM, C int32
	var aN, D, aO, aP, E, F, aQ, V, W, X, k, q, G, r, s, aR int32
	var aS, Y, aT, Z, aU, aa, aV, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	d = 0
	ak = m.G0
	c = ak - 80
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al != 5 {
		goto j
	}
	l = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[153]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an == 8 {
		goto k
	}
	v = e
l:
	Q = 1
	if v == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = 0
	g = Q
	h = l
	i = at + 16
	j = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, j, g, i, f, h)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 256 <= uint32(A) {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 256 <= uint32(B) {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 256 <= uint32(C) {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if 128 <= uint32(D) {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(aP-40)))
	F = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	if aQ == F {
		goto r
	}
	aj = B<<8 + A<<16 + C + D<<24
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	goto c
j:
	H = 5
	m.StepsLeft = b - 1
	Fn671(m, H, H)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		f = 0
		g = d
		h = d
		i = d
		j = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	w = l0 - -64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au == 4 {
		goto t
	}
	R = 2
	m.StepsLeft = b - 1
	aw = Fn696(m, w, c+76, R)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto g
	}
	f = 0
	g = R
	h = w
	i = d
	j = 9
	goto b
k:
	if e == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if n == e {
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ap&1 != 0 {
		goto u
	}
	N = n
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(o == e)
	if o == e {
		p = O
		goto e
	}
	if o != 0 {
		N = o
		goto v
	}
	p = O
e:
	P = p
w:
	if P != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, _consts[153]))
	v = as
	goto l
u:
	I = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if I == 0 {
		goto x
	}
	J = I + 1
	t = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = J - 1
	K = 0
	L = base.B2i32(u != K)
	if u == K {
		p = L
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+288))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+t)))
	if ar != e {
		J = u
		t = t + 4
		goto y
	}
	p = L
	goto e
x:
	P = 0
	goto w
m:
	f = 18
	g = Q
	h = l
	i = d
	j = 9
	goto b
g:
	x = l0 + 80
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ay == 4 {
		goto z
	}
	S = 3
	m.StepsLeft = b - 1
	aA = Fn696(m, x, c+72, S)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto h
	}
	f = 0
	g = S
	h = x
	i = d
	j = 9
	goto b
t:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = av
	goto g
h:
	y = l0 + 96
	T = 4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aC == T {
		goto A
	}
	m.StepsLeft = b - 1
	aE = Fn696(m, y, c+68, 4)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto i
	}
	f = 0
	g = T
	h = y
	i = d
	j = 9
	goto b
z:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = az
	goto h
i:
	z = l0 + 112
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aG == 4 {
		goto B
	}
	U = 5
	m.StepsLeft = b - 1
	aI = Fn696(m, z, c - -64, U)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto f
	}
	f = 0
	g = U
	h = z
	i = d
	j = 9
	goto b
A:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD
	goto i
B:
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aH
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 255
	m.StepsLeft = b - 1
	Fn679(m, 2, 8691698, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 3, 8691698, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 4, 8691698, c+32)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 127
	m.StepsLeft = b - 1
	Fn679(m, 5, 8691698, c+48)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
r:
	V = *(*int32)(unsafe.Add(a, uint32(E)+12))
	W = 0
	if W < V {
		goto C
	}
	X = W
D:
	k = E + 6200
	q = -1
	G = 1
	r = F
	s = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == X {
		aj = q
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k-3112)))
	if aR == 0 {
		goto F
	}
	ag = q
	ah = G
	ai = s
G:
	k = k + 4
	q = ag
	G = ah
	r = r + 1
	s = ai
	goto E
C:
	X = V
	goto D
F:
	aS = *(*int32)(unsafe.Add(a, uint32(k-5160)))
	Y = aS - B
	aT = *(*int32)(unsafe.Add(a, uint32(k-6184)))
	Z = aT - A
	aU = *(*int32)(unsafe.Add(a, uint32(k-4136)))
	aa = aU - C
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = aV - D
	ac = Y*Y + Z*Z + aa*aa + ab*ab
	ad = G | base.B2i32(ac < s)
	if ad != 0 {
		goto H
	}
	ae = s
I:
	if ad != 0 {
		goto J
	}
	af = q
K:
	ag = af
	ah = 0
	ai = ae
	goto G
H:
	ae = ac
	goto I
J:
	af = r
	goto K
}
func Fn8065(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, X, c, Y, D, Z, l, e, aa, ab, n, ac, E, F, r, s int32
	var G, H, ad, ae, I, o, J, p, K, af, t, L, ag, u, ah, ai int32
	var N, aj, ak, v, al, am, O, an, ao, w, P, ap, aq, ar, as, x int32
	var at, au, Q, av, aw, f, g, h, i, j, ax, y, ay, z, az, A int32
	var aA, B, aB, aC, C, R, aD, S, T, U, k, q, aE, aF, aG, aH int32
	var aI, V, W int32
	d = 0
	X = m.G0
	c = X - 80
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != 5 {
		goto k
	}
	l = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[153]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 8 {
		goto l
	}
	t = e
m:
	L = 1
	if t == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = 0
	g = L
	h = l
	i = ag + 16
	j = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, j, g, i, f, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 256 <= uint32(y) {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 256 <= uint32(z) {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 256 <= uint32(A) {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if 128 <= uint32(B) {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(aC-40)))
	R = 0
	aD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	if aD == R {
		goto s
	}
	V = z<<8 + y<<16 + A + B<<24
t:
	W = V
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	goto c
k:
	D = 5
	m.StepsLeft = b - 1
	Fn671(m, D, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		f = 0
		g = d
		h = d
		i = d
		j = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	u = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 4 {
		goto v
	}
	N = 2
	m.StepsLeft = b - 1
	aj = Fn696(m, u, c+76, N)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
	f = 0
	g = N
	h = u
	i = d
	j = 9
	goto b
l:
	if e == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if n == e {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ac&1 != 0 {
		goto w
	}
	I = n
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(o == e)
	if o == e {
		p = J
		goto f
	}
	if o != 0 {
		I = o
		goto x
	}
	p = J
f:
	K = p
y:
	if K != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[153]))
	t = af
	goto m
w:
	E = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if E == 0 {
		goto z
	}
	F = E + 1
	r = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = F - 1
	G = 0
	H = base.B2i32(s != G)
	if s == G {
		p = H
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+288))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+r)))
	if ae != e {
		F = s
		r = r + 4
		goto A
	}
	p = H
	goto f
z:
	K = 0
	goto y
n:
	f = 18
	g = L
	h = l
	i = d
	j = 9
	goto b
h:
	v = l0 + 80
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if al == 4 {
		goto B
	}
	O = 3
	m.StepsLeft = b - 1
	an = Fn696(m, v, c+72, O)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto i
	}
	f = 0
	g = O
	h = v
	i = d
	j = 9
	goto b
v:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ai
	goto h
i:
	w = l0 + 96
	P = 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ap == P {
		goto C
	}
	m.StepsLeft = b - 1
	ar = Fn696(m, w, c+68, 4)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto j
	}
	f = 0
	g = P
	h = w
	i = d
	j = 9
	goto b
B:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am
	goto i
j:
	x = l0 + 112
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if at == 4 {
		goto D
	}
	Q = 5
	m.StepsLeft = b - 1
	av = Fn696(m, x, c - -64, Q)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto g
	}
	f = 0
	g = Q
	h = x
	i = d
	j = 9
	goto b
C:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aq
	goto j
D:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = au
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = 255
	m.StepsLeft = b - 1
	Fn679(m, 2, 8691698, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 3, 8691698, c+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 4, 8691698, c+32)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 127
	m.StepsLeft = b - 1
	Fn679(m, 5, 8691698, c+48)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
s:
	S = *(*int32)(unsafe.Add(a, uint32(C)+12))
	T = 0
	if T < S {
		goto E
	}
	U = T
F:
	k = C + 6200
	q = R
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == U {
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k-3112)))
	if aE != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k-6184)))
	if aF != y {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k-5160)))
	if aG != z {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k-4136)))
	if aH != A {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if aI == B {
		V = q
		goto t
	}
d:
	k = k + 4
	q = q + 1
	goto G
E:
	U = S
	goto F
H:
	W = -1
	goto u
}
func Fn8103(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, O, c, P, z, Q, l, e, R, S, n, T, A, B, s, t int32
	var C, D, U, V, E, o, F, p, G, W, u, H, X, v, Y, Z int32
	var I, aa, ab, w, ac, ad, J, ae, af, g, h, i, j, k, ag, ah int32
	var d, ai, q, K, aj, ak, x, al, am, L, an, ao, ap, aq, r, N int32
	var ar, as, y, at, au, av, aw, ax, ay int32
	f = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 3 {
		goto j
	}
	l = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[153]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto k
	}
	u = e
l:
	H = 1
	if u == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = 0
	h = l
	i = H
	j = X + 16
	k = 3
c:
	m.StepsLeft = b - 1
	Fn672(m, k, i, j, g, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(ah-40)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	if ai != 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	if r < ar {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	if as < r {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	if y < at {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	if au < y {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(N+r<<2)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+y))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	goto d
j:
	z = 3
	m.StepsLeft = b - 1
	Fn671(m, z, z)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		g = 0
		h = f
		i = f
		j = f
		k = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	v = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 4 {
		goto o
	}
	I = 2
	m.StepsLeft = b - 1
	aa = Fn696(m, v, c+28, I)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto i
	}
	g = 0
	h = v
	i = I
	j = f
	k = 9
	goto c
k:
	if e == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if n == e {
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if T&1 != 0 {
		goto p
	}
	E = n
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(o == e)
	if o == e {
		p = F
		goto g
	}
	if o != 0 {
		E = o
		goto q
	}
	p = F
g:
	G = p
r:
	if G != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, _consts[153]))
	u = W
	goto l
p:
	A = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if A == 0 {
		goto s
	}
	B = A + 1
	s = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = B - 1
	C = 0
	D = base.B2i32(t != C)
	if t == C {
		p = D
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+288))
	V = *(*int32)(unsafe.Add(a, uint32(U+s)))
	if V != e {
		B = t
		s = s + 4
		goto t
	}
	p = D
	goto g
s:
	G = 0
	goto r
m:
	g = 18
	h = l
	i = H
	j = f
	k = 9
	goto c
i:
	w = l0 + 80
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac == 4 {
		goto u
	}
	J = 3
	m.StepsLeft = b - 1
	ae = Fn696(m, w, c+24, J)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto h
	}
	g = 0
	h = w
	i = J
	j = f
	k = 9
	goto c
o:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	goto i
u:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	goto h
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	if K == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	if q < aj {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	if ak < q {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	if x < al {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	if !(am < x) {
		L = 2
		an = *(*int32)(unsafe.Add(a, uint32(K+q<<(uint(L)%32))))
		ao = *(*int32)(unsafe.Add(a, uint32(an+x<<(uint(L)%32))))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = ao
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8, 8452575, c+16)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8, 8452575, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn8568(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, f, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, j, g, G, H, I, J, K, L, N, c, k, l int32
	var d, n, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var o, ac, ad, ae, af, ag, ah, ai, aj, ak, al, e int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if i&256 == h {
		goto g
	}
	g = i
h:
	if uint32(l0) <= 1105 {
		goto i
	}
	if uint32(l0+-8192) <= 1645 {
		goto j
	}
	if uint32(l0-12032) <= 1245 {
		goto k
	}
	if uint32(l0-19712) <= 21148 {
		goto l
	}
	if uint32(l0-43776) <= 11427 {
		goto m
	}
	if uint32(l0-63488) <= 523 {
		goto n
	}
	if 230 < uint32(l0-65280) {
		c = 0
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[160]))))
	c = N
b:
	k = c & 65535
	if uint32(c&255) < 161 {
		goto o
	}
	l = k - 32896
p:
	if uint32(k) < 41216 {
		goto q
	}
	d = l
r:
	if d <= 0 {
		goto s
	}
	if base.B2i32(uint32(d-128) < 8353)|base.B2i32(32896 < uint32(d)) != 0 {
		goto e
	}
	if 127 < uint32(d) {
		goto t
	}
	n = d
u:
	if g&16 != 0 {
		goto v
	}
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, n, T)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 0 {
		goto d
	}
f:
	e = 0
c:
	m.StepsLeft = b
	return e
g:
	f = -1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, 27, p)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 0 {
		e = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, 36, t)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < 0 {
		e = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 41, x)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		e = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, 67, B)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		e = f
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = F | 256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = j
	g = j
	goto h
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return -1
e:
	m.StepsLeft = b - 1
	ak = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 0 <= ak {
		goto f
	}
	goto d
t:
	if g&16 == 0 {
		goto x
	}
y:
	o = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8), ac)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae < 0 {
		e = o
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d&255, ag)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 0 {
		e = o
		goto c
	}
	goto f
i:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[161]))))
	c = G
	goto b
j:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[162]))))
	c = H
	goto b
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[163]))))
	c = I
	goto b
l:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[164]))))
	c = J
	goto b
m:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[165]))))
	c = K
	goto b
n:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[166]))))
	c = L
	goto b
o:
	l = l0
	goto p
q:
	d = l0
	goto r
s:
	if l0 == 0 {
		n = h
		goto u
	}
	goto e
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, 15, O)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = S & -17
	goto w
x:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, 14, X)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ab | 16
	goto y
}
func Fn8575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, s, t, u, v, i, e, d, n, w, x, j, y, z, o int32
	var A, B, C, D, E, F, G, H, I, J, g, p, q, K, L, N int32
	var O, P, f, k, l, Q, R, S, T, h, U, V, W, X, Y, Z int32
	var aa, ab, ac int32
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	m.StepsLeft = c - 1
	u = Fn8421(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	i = l0
	e = l1 + 1
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e != 1 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = V
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	i = i + 4
	e = e - 1
	goto e
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = X
	m.StepsLeft = c - 1
	Fn8668(m, d, 4623, l2)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	m.StepsLeft = c - 1
	ab = Fn8421(m, l2, b+12, b+8, o)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(d) <= 127 {
		goto h
	}
	if uint32(d) <= 2047 {
		goto i
	}
	o = e - 2
	if d&-2048 == 55296 {
		goto j
	}
	if 65535 < uint32(d) {
		goto k
	}
l:
	m.StepsLeft = c - 1
	I = Fn8421(m, l2, b+12, b+8, e+1)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = 63
	q = 128
	K = d&p | q
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(K)
	L = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(L)
	N = int32(uint32(d)>>6)&p | q
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(N)
	h = g + 3
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	goto c
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(d)
	h = n + 1
	goto d
i:
	m.StepsLeft = c - 1
	w = Fn8421(m, l2, b+12, b+8, e)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(y)
	z = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(z)
	h = j + 2
	goto d
k:
	if 1114111 < uint32(d) {
		goto g
	}
	m.StepsLeft = c - 1
	O = Fn8421(m, l2, b+12, b+8, e+2)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = 63
	l = 128
	Q = d&k | l
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(Q)
	R = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(R)
	S = int32(uint32(d)>>6)&k | l
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(S)
	T = int32(uint32(d)>>12)&k | l
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(T)
	h = f + 4
	goto d
j:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if A == 4 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = C
	m.StepsLeft = c - 1
	Fn8668(m, d, 4623, l2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	m.StepsLeft = c - 1
	G = Fn8421(m, l2, b+12, b+8, o)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn8715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aa, bE, g, aO, ab, bF, bG, s, ac, ad, f, ae, h, B, bH, aP int32
	var C, af, D, bI, aQ, E, ag, F, bJ, ah, G, ai, H, bK, aR, aS int32
	var j, k, t, bL, I, aj, bM, aT, aU, aV, aW, ak, aX, al, o, p int32
	var J, aY, bN, aZ, a0, am, a1, bO, an, bP, bQ, bR, bS, u, e, v int32
	var K, ao, i, L, bT, a2, N, ap, O, bU, a3, P, aq, Q, bV, ar int32
	var R, as, S, bW, a4, a5, l, n, w, bX, T, at, bY, a6, a7, a8 int32
	var a9, au, ba, av, q, r, U, bb, bZ, bc, bd, x, V, c, aw, be int32
	var bf, d, W, bg, bh, bi, bj, ax, y, ay, z, az, bk, b0, b1, aA int32
	var bl, bm, bn, aB, aC, b2, b3, b4, b5, bo, aD, aE, X, b6, aF, aG int32
	var b7, bp, bq, b8, b9, br, ca, cb, bs, cc, cd, bt, ce, cf, bu, cg int32
	var ch, ci, cj, bv, bw, bx, by, ck, cl, aH, aI, aJ, aK, bz, aL, aM int32
	var cm, cn, aN, co, cp, A, cq, cr, cs, bA, bB, bC, Y, bD, Z int32
	aa = 0
	bE = m.G0
	g = bE - 32
	m.G0 = g
	if l1 != 0 {
		goto u
	}
	aO = aa
v:
	if aO == 0 {
		goto w
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if base.B2i32(bF != 34)|base.B2i32(uint32(l1) < 3) != 0 {
		s = l0
		ac = l1
		goto i
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l1-1))))
	if bG != 34 {
		s = l0
		ac = l1
		goto i
	}
	s = l0 + 1
	ac = l1 - 2
i:
	ad = s + ac
	f = s
	ae = 1
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = ad - f
	B = 0
	if base.B2i32(f&3 == B)|base.B2i32(h == B) == B {
		goto y
	}
	j = f
	k = h
	t = base.B2i32(h != B)
c:
	if t == 0 {
		goto j
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(44 == bL)|base.B2i32(uint32(k) < 4) == 0 {
		goto z
	}
	aX = j
	al = k
A:
	if al == 0 {
		goto j
	}
	o = aX
	p = al
a:
	J = o
	aY = p
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if 44 == bN {
		goto C
	}
	aZ = 1
	a0 = aY - aZ
	if a0 != 0 {
		J = J + aZ
		aY = a0
		goto B
	}
j:
	am = 0
D:
	if am != 0 {
		goto E
	}
	bO = *(*int32)(unsafe.Add(b, _consts[167]))
	an = bO + ae
	if l4 != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	bR = Fn4986(m, an, 4)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto d
	}
	u = bR
G:
	e = s
	v = u
	K = aa
	ao = aa
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = ad - e
	L = 0
	if base.B2i32(e&3 == L)|base.B2i32(i == L) == L {
		goto I
	}
	l = e
	n = i
	w = base.B2i32(i != L)
e:
	if w == 0 {
		goto k
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(44 == bX)|base.B2i32(uint32(n) < 4) == 0 {
		goto J
	}
	ba = l
	av = n
K:
	if av == 0 {
		goto k
	}
	q = ba
	r = av
b:
	U = q
	bb = r
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if 44 == bZ {
		goto M
	}
	bc = 1
	bd = bb - bc
	if bd != 0 {
		U = U + bc
		bb = bd
		goto L
	}
k:
	x = 0
N:
	if x != 0 {
		goto O
	}
	V = ad
P:
	c = e
	aw = V - e
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(V) <= uint32(c) {
		goto l
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(be != 32)&base.B2i32(be != 9) != 0 {
		goto l
	}
	bf = 1
	c = c + bf
	aw = aw - bf
	goto Q
f:
	m.G0 = g + 32
	m.StepsLeft = a
	return Z
u:
	aO = l0
	goto v
w:
	ab = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = ab
	*(*int32)(unsafe.Add(b, uint32(l3))) = ab
	Z = ab
	goto f
y:
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bH == 44 {
		goto R
	}
	aP = 1
	C = h - aP
	af = 0
	D = f + aP
	if base.B2i32(D&3 == af)|base.B2i32(C == af) != 0 {
		j = D
		k = C
		t = base.B2i32(C != af)
		goto c
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bI == 44 {
		o = D
		p = C
		goto a
	}
	aQ = 2
	E = h - aQ
	ag = 0
	F = f + aQ
	if base.B2i32(F&3 == ag)|base.B2i32(E == ag) != 0 {
		j = F
		k = E
		t = base.B2i32(E != ag)
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bJ == 44 {
		o = F
		p = E
		goto a
	}
	ah = 3
	G = h - ah
	ai = 0
	H = f + ah
	if base.B2i32(H&ah == ai)|base.B2i32(G == ai) != 0 {
		j = H
		k = G
		t = base.B2i32(G != ai)
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bK == 44 {
		o = H
		p = G
		goto a
	}
	aR = 4
	aS = h - aR
	j = f + aR
	k = aS
	t = base.B2i32(aS != 0)
	goto c
R:
	o = f
	p = h
	goto a
z:
	I = j
	aj = k
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bM = *(*int32)(unsafe.Add(b, uint32(I)))
	aT = bM ^ 741092396
	aU = -2139062144
	if (16843008-aT|aT)&aU != aU {
		o = I
		p = aj
		goto a
	}
	aV = 4
	aW = I + aV
	ak = aj - aV
	if 3 < uint32(ak) {
		I = aW
		aj = ak
		goto S
	}
	aX = aW
	al = ak
	goto A
C:
	am = J
	goto D
E:
	a1 = 1
	f = am + a1
	ae = ae + a1
	goto x
F:
	m.StepsLeft = a - 1
	bP = Fn5008(m, an, 4)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ == 0 {
		u = bP
		goto G
	}
d:
	m.StepsLeft = a
	return 0
T:
	*(*int32)(unsafe.Add(b, uint32(l2))) = u
	*(*int32)(unsafe.Add(b, uint32(l3))) = Y
	Z = 0
	goto f
I:
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bT == 44 {
		goto U
	}
	a2 = 1
	N = i - a2
	ap = 0
	O = e + a2
	if base.B2i32(O&3 == ap)|base.B2i32(N == ap) != 0 {
		l = O
		n = N
		w = base.B2i32(N != ap)
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bU == 44 {
		q = O
		r = N
		goto b
	}
	a3 = 2
	P = i - a3
	aq = 0
	Q = e + a3
	if base.B2i32(Q&3 == aq)|base.B2i32(P == aq) != 0 {
		l = Q
		n = P
		w = base.B2i32(P != aq)
		goto e
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bV == 44 {
		q = Q
		r = P
		goto b
	}
	ar = 3
	R = i - ar
	as = 0
	S = e + ar
	if base.B2i32(S&ar == as)|base.B2i32(R == as) != 0 {
		l = S
		n = R
		w = base.B2i32(R != as)
		goto e
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bW == 44 {
		q = S
		r = R
		goto b
	}
	a4 = 4
	a5 = i - a4
	l = e + a4
	n = a5
	w = base.B2i32(a5 != 0)
	goto e
U:
	q = e
	r = i
	goto b
J:
	T = l
	at = n
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bY = *(*int32)(unsafe.Add(b, uint32(T)))
	a6 = bY ^ 741092396
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		q = T
		r = at
		goto b
	}
	a8 = 4
	a9 = T + a8
	au = at - a8
	if 3 < uint32(au) {
		T = a9
		at = au
		goto V
	}
	ba = a9
	av = au
	goto K
M:
	x = U
	goto N
O:
	V = x
	goto P
W:
	d = aw
	W = V - 1
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(W) <= uint32(c) {
		goto m
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if base.B2i32(bg != 32)&base.B2i32(bg != 9) != 0 {
		goto m
	}
	bh = 1
	d = d - bh
	W = W - bh
	goto X
l:
	goto W
Y:
	if d != 4 {
		goto n
	}
	bi = 8481017
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bj != 0 {
		goto Z
	}
	bn = bi
aa:
	aB = bn
	aC = 0
o:
	m.StepsLeft = a - 1
	b2 = Fn10497(m, aC)
	b = m.M
	a = m.StepsLeft
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	m.StepsLeft = a - 1
	b4 = Fn10497(m, b3)
	b = m.M
	a = m.StepsLeft
	if b2-b4 != 0 {
		goto n
	}
	if ao != 0 {
		bA = v
		bB = K
		goto p
	}
	b5 = *(*int32)(unsafe.Add(b, _consts[168]))
	bo = *(*int32)(unsafe.Add(b, _consts[167]))
	aD = bo
	aE = b5
	X = v
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aD == 0 {
		goto ac
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(aE)))
	aF = 12617728
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = *(*int32)(unsafe.Add(b, uint32(aF)))
	if aG != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(b, uint32(X))) = aG
	bp = 4
	aD = aD - 1
	aE = aE + bp
	X = X + bp
	goto ab
m:
	goto Y
q:
	if x != 0 {
		goto ag
	}
r:
	goto T
p:
	bC = bA
	Y = bB
	bD = 1
	goto q
ac:
	bA = X
	bB = bo + K
	goto p
n:
	bq = d - 2
	if 21 < uint32(bq) {
		goto g
	}
	switch bq {
	case 0:
		bu = d
		goto ah
	case 1, 2:
		bt = d
		goto ai
	case 3:
		bs = d
		goto aj
	case 4:
		br = d
		goto ak
	default:
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(b8)+uint32(_consts[169]))))
	br = d + b9
ak:
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(c)+5)))
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(ca)+uint32(_consts[169]))))
	bs = br + cb
aj:
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(cc)+uint32(_consts[169]))))
	bt = bs + cd
ai:
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(ce)+uint32(_consts[169]))))
	bu = bt + cf
ah:
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(c+d-1))))
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(cg)+uint32(_consts[169]))))
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(ci)+uint32(_consts[169]))))
	bv = ch + (bu + cj)
	if 108 < uint32(bv) {
		goto g
	}
	bw = int32(*(*int8)(unsafe.Add(b, uint32(bv)+uint32(_consts[170]))))
	if bw < 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(b, uint32(bw<<2)+uint32(_consts[171])))
	by = *(*int32)(unsafe.Add(b, uint32(bx)+4))
	m.StepsLeft = a - 1
	ck = Fn10596(m, by)
	b = m.M
	a = m.StepsLeft
	if ck != d {
		goto g
	}
	m.StepsLeft = a - 1
	cl = Fn10597(m, by, c, d)
	b = m.M
	a = m.StepsLeft
	if cl == 0 {
		A = bx
		goto h
	}
g:
	aH = 12617728
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = *(*int32)(unsafe.Add(b, uint32(aH)))
	if aI == 0 {
		goto am
	}
	aN = *(*int32)(unsafe.Add(b, uint32(aI)+8))
	if aN == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	co = Fn10596(m, aN)
	b = m.M
	a = m.StepsLeft
	if co != d {
		goto s
	}
	m.StepsLeft = a - 1
	cp = Fn10597(m, aN, c, d)
	b = m.M
	a = m.StepsLeft
	if cp == 0 {
		A = aI
		goto h
	}
s:
	aH = aH + 4
	goto al
Z:
	ax = c + 1
	y = bi
	ay = 3
	z = bj
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	bk = 0
	if base.B2i32(az == bk)|base.B2i32(ay == bk) != 0 {
		aB = y
		aC = z
		goto o
	}
	if z != az {
		goto ao
	}
ap:
	aA = 1
	bl = y + aA
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if bm != 0 {
		ax = ax + aA
		y = bl
		ay = ay - aA
		z = bm
		goto an
	}
	bn = bl
	goto aa
ao:
	m.StepsLeft = a - 1
	b0 = Fn10497(m, z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b1 = Fn10497(m, az)
	b = m.M
	a = m.StepsLeft
	if b0 != b1 {
		aB = y
		aC = z
		goto o
	}
	goto ap
ae:
	b7 = *(*int32)(unsafe.Add(b, uint32(aG)))
	if b7 != b6 {
		aF = aF + 4
		goto ad
	}
	goto af
aq:
	if A == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(b, uint32(v))) = A
	bC = v + 4
	Y = K + 1
	bD = ao
	goto q
h:
	goto aq
am:
	aJ = 12617728
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = *(*int32)(unsafe.Add(b, uint32(aJ)))
	if aK == 0 {
		goto at
	}
	bz = *(*int32)(unsafe.Add(b, uint32(aK)+12))
	if bz == 0 {
		goto t
	}
	aL = bz
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = *(*int32)(unsafe.Add(b, uint32(aL)))
	if aM == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	cm = Fn10596(m, aM)
	b = m.M
	a = m.StepsLeft
	if cm == d {
		goto av
	}
aw:
	aL = aL + 4
	goto au
at:
	A = 0
	goto h
t:
	aJ = aJ + 4
	goto as
av:
	m.StepsLeft = a - 1
	cn = Fn10597(m, c, aM, d)
	b = m.M
	a = m.StepsLeft
	if cn == 0 {
		A = aK
		goto h
	}
	goto aw
ar:
	if l5 == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = d
	m.StepsLeft = a - 1
	Fn679(m, l5, 8708526, g+16)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto d
	}
ay:
	if l4 != 0 {
		goto az
	}
	m.StepsLeft = a - 1
	Fn4930(m, u)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto d
	}
	Z = -1
	goto f
ax:
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(g))) = d
	m.StepsLeft = a - 1
	Fn10345(m, 8524914, 2, 8708514, g)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto d
	}
	goto ay
az:
	m.StepsLeft = a - 1
	Fn10608(m, u)
	b = m.M
	a = m.StepsLeft
	Z = -1
	goto f
ag:
	if uint32(Y) < uint32(an) {
		e = x + 1
		v = bC
		K = Y
		ao = bD
		goto H
	}
	goto r
	goto r
}
func Fn9331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aq, ar, c, as, j, at, H, I, J, K, au, L, av, aw, N int32
	var s, ax, h, i, O, ay, t, P, Q, az, R, aA, S, T, k, l int32
	var U, u, V, aB, aC, W, X, e, Y, aD, aE, aF, Z, aG, aH, n int32
	var aa, v, ab, aI, o, aJ, ac, aK, g, ad, aL, aM, w, x, aN, ae int32
	var y, af, p, q, aO, ag, aP, aQ, ah, z, ai, A, B, aR, r, aS int32
	var aj, aT, aU, d, f, aV, aW, ak, aX, al, am, aY, C, D, aZ, a0 int32
	var a1, an, a2, E, F, a3, ao, a4 int32
	var ap, a5, a6, a7 int64
	_ = aL
	G = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, (aq-int32(uint32(ar^-1)>>30)&G)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	j = c + 16
	m.StepsLeft = b - 1
	Fn4356(m, j, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == H {
		goto b
	}
	J = c + 48
	K = I << 4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if au&2 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if L == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[65]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+L)))
	N = aw
i:
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ax != 1 {
		goto j
	}
	k = s
	l = J
	U = K
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l))) = a6
	u = 16
	V = U - u
	if V != 0 {
		k = k + u
		l = l + u
		U = V
		goto k
	}
b:
	if l1 == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aU
	d = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if l2 == 0 {
		ao = d
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aW
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aX
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = am
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aY
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	m.StepsLeft = b - 1
	D = Fn4981(m, C, al, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = a0 * a1
	if an != 0 {
		goto m
	}
n:
	E = D
	F = am
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 == 0 {
		E = E + C
		F = F - 1
		goto o
	}
a:
	m.StepsLeft = b
	return 0
c:
	N = l0 + 32
	goto i
j:
	h = s
	i = J
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	ay = *(*int32)(unsafe.Add(a, uint32(h+O)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(h+P)))
	*(*int32)(unsafe.Add(a, uint32(i+P))) = Q
	*(*int32)(unsafe.Add(a, uint32(i+O))) = ay
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if Q&65280 != 0 {
		goto r
	}
s:
	R = 12
	aA = *(*int32)(unsafe.Add(a, uint32(h+R)))
	*(*int32)(unsafe.Add(a, uint32(i+R))) = aA
	S = 16
	T = h + S
	if T != s+K {
		h = T
		i = i + S
		goto q
	}
	goto b
r:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
	goto s
l:
	aB = *(*int32)(unsafe.Add(a, _consts[172]))
	aC = *(*int32)(unsafe.Add(a, _consts[173]))
	W = *(*int32)(unsafe.Add(a, _consts[174]))
	X = *(*int32)(unsafe.Add(a, _consts[175]))
	e = l0
	Y = G
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto u
	}
	if X == e {
		goto v
	}
	aF = base.B2i32(e == W)
	if base.B2i32(aF|base.B2i32(e == aC) == 0)&base.B2i32(e != aB) != 0 {
		goto w
	}
	if e == W {
		goto x
	}
	Z = 5193
y:
	m.StepsLeft = b - 1
	aG = Fn9333(m, Z, 5194, 5195, 16)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	n = e
e:
	if Y&1 == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return j
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e = aT
	Y = 0
	goto t
u:
	n = 0
	goto e
v:
	m.StepsLeft = b - 1
	aD = Fn9333(m, 5179, 5190, 5191, 32)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	n = X
	goto e
x:
	Z = 5192
	goto y
z:
	aa = 0
	v = l0 + 44
	m.StepsLeft = b - 1
	ab = Fn4501(m, v, 8544784, 7)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto B
	}
	o = aa
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aJ != n {
		goto D
	}
	ac = 0
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aK = *(*int32)(unsafe.Add(a, _consts[26]))
	g = *(*int32)(unsafe.Add(a, uint32(aK)+304))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ad == 0 {
		goto F
	}
	w = ad
G:
	x = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(x+(aN|w)<<2)))
	if ae == -1 {
		goto f
	}
	y = ae + x
	af = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if af == g {
		A = y
		goto g
	}
	p = y
	q = af
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aO != w) != 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ag != aP {
		goto h
	}
	m.StepsLeft = b - 1
	aQ = Fn10583(m, q+16, g+16, ag)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		A = p
		goto g
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ah == -1 {
		goto f
	}
	z = ah + x
	ai = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ai != g {
		p = z
		q = ai
		goto H
	}
	A = z
g:
	B = A
I:
	if B != 0 {
		goto J
	}
	r = aa
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	aS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aS != n {
		goto L
	}
	aj = 0
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	goto A
B:
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = aI
	goto C
D:
	ac = o
	goto E
F:
	m.StepsLeft = b - 1
	aL = Fn4485(m, g)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = aM
	goto G
f:
	B = 0
	goto I
J:
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	r = aR
	goto K
L:
	aj = r
	goto M
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	a4 = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a4
	a7 = *(*int64)(unsafe.Add(a, uint32(l1-8)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	m.StepsLeft = b
	return j
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, D, a2, an)
	goto n
p:
	ao = f
	goto d
}
func Fn9404(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, c, k, t, u, v, w, x, y, z, A, B, C, h, l int32
	var D, E, f, F, n, G, H, I, o, g, J, K, L, p, N, q int32
	var O, P, Q, R, S, T, U, e, V, W, X, r, Y, Z, s, aa int32
	var ab, i, ac, ad, ae, af int32
	_, _ = S, ac
	j = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	t = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if t != k {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[178]))
	v = *(*int32)(unsafe.Add(a, _consts[179]))
	if u|v&8 == 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -17
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -4
	m.StepsLeft = b - 1
	y = Fn704(m, x, 8718574, d+-48)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if A == 1 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 <= B {
		goto d
	}
	m.StepsLeft = b - 1
	Fn679(m, 5, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
b:
	ae = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
i:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if w&8 != 0 {
		goto b
	}
	goto j
a:
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	if l == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	f = Fn9405(m, h, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n != 0 {
		goto n
	}
	o = 0
o:
	m.StepsLeft = b - 1
	g = Fn3160(m, f+16, 8608286, 8, 0, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if K&64 != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	if g == 0 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if q <= 0 {
		goto f
	}
	m.StepsLeft = b - 1
	O = Fn3139(m, g, q, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 <= O {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8507789, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn3120(m, g, 3)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = -1
	goto d
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if D == 47 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn10604(m, h+16, 8682406)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto b
	}
	goto m
n:
	G = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	H = Fn85(m, n, 8403716, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = H
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	e = Fn3145(m, g, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e == 0 {
		i = 2
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if W != 0 {
		goto q
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Y&64 != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	s = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	i = 6
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	m.StepsLeft = b - 1
	ac = Fn3120(m, g, 3)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if X&64 != 0 {
		goto r
	}
	r = 262
s:
	i = r
	goto g
r:
	r = 6
	goto s
}
func Fn9464(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, D, c, E, F, G, n, H, I, f, h, J, o, K, L, g int32
	var N, p, O, P, i, j, q, k, r, Q, R, S, s, T, U, t int32
	var d, V, u, v, W, w, e, x, X, Y, y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, z, ai, A, aj, ak, B, al, C, am, an, ao, ap int32
	var aq int32
	_, _, _, _, _, _, _ = K, O, T, ab, ae, aj, an
	l = 0
	D = m.G0
	c = D - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 72
	m.StepsLeft = b - 1
	F = Fn709(m, E, 8719278, c+48)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(n)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = n - I
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto e
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(h)+236)))
	if g&128 != 0 {
		goto f
	}
	i = g & 96
	j = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+72))
	k = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(i == j)|base.B2i32(q|k == j) == j {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	if R == 1 {
		goto h
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	if i != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	d = Fn9567(m, k, q, c+68)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if u != 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(v)+236)))
	w = v
	e = d
	x = W
k:
	if x&256 == 0 {
		A = w
		goto d
	}
	m.StepsLeft = b - 1
	X = Fn9380(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if X != -1 {
		A = y
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[184]))
	m.StepsLeft = b - 1
	ab = Fn527(m, aa, 0, 8539552, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	J = *(*int32)(unsafe.Add(a, _consts[182]))
	o = 0
	m.StepsLeft = b - 1
	K = Fn527(m, J, o, 8424986, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
f:
	N = *(*int32)(unsafe.Add(a, _consts[185]))
	if g&64 != 0 {
		goto l
	}
	p = 8535030
m:
	m.StepsLeft = b - 1
	O = Fn527(m, N, 0, p, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	p = 8534676
	goto m
g:
	if k != 0 {
		goto n
	}
	r = 2
o:
	m.StepsLeft = b - 1
	Fn679(m, r, 8499736, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
n:
	r = 1
	goto o
h:
	S = *(*int32)(unsafe.Add(a, _consts[185]))
	s = 0
	m.StepsLeft = b - 1
	T = Fn527(m, S, s, 8677290, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	aj = Fn9548(m, A, e, 1, c+68)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B&64 != 0 {
		goto c
	}
	if B&128 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if C != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	ad = *(*int32)(unsafe.Add(a, _consts[185]))
	m.StepsLeft = b - 1
	ae = Fn527(m, ad, 0, 8461360, c+32)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn4930(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&64 != 0 {
		goto b
	}
	if z&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
i:
	w = h
	e = t
	x = g
	goto k
r:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	am = *(*int32)(unsafe.Add(a, _consts[184]))
	m.StepsLeft = b - 1
	an = Fn527(m, am, 0, 8461360, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn4930(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, V, c, W, X, Y, z, Z, A, B, aa, ab, ac, ad, d, ae int32
	var af, C, e, ag, ah, ai, h, n, aj, o, ak, p, q, al, r, s int32
	var t, D, E, F, u, G, v, H, am, an, ao, ap, I, J, aq, K int32
	var ar, as, i, w, at, j, au, av, aw, f, ax, ay, L, N, x, y int32
	var O, P, az, aA, Q, k, R, l, S, T, aB, aC, aD, aE, aF, U int32
	var aG int32
	_, _ = ao, aD
	g = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	m.StepsLeft = b - 1
	X = Fn709(m, W, 8513338, c+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z&-3 != 0 {
		goto i
	}
	if z == 0 {
		d = g
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A == 0 {
		d = g
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn3210(m, A)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	d = B
f:
	if l2 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	ae = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C != 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = as
	w = ar << 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if at == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if au != l3 {
		goto c
	}
	if d == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	f = Fn3209(m, av, aw, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if f == 0 {
		goto n
	}
	if d == f {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ay&1 != 0 {
		goto o
	}
	Q = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(k == d)
	if k == d {
		l = R
		goto e
	}
	if k != 0 {
		Q = k
		goto p
	}
	l = R
e:
	S = l
q:
	if S == 0 {
		goto c
	}
g:
	T = c + 32
	m.StepsLeft = b - 1
	Fn9604(m, T, l2, j, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aD = Fn4551(m, aC, T)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	U = 16
	i = i + U
	w = w - U
	goto m
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8530163, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
j:
	ab = *(*int32)(unsafe.Add(a, _consts[57]))
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8572185, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
r:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	e = Fn4729(m, C, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	h = ai
	n = ah << 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J&64 != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto b
	}
	if J&128 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aj == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ak != l3 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if e != p {
		goto u
	}
v:
	H = c + 32
	m.StepsLeft = b - 1
	Fn9604(m, H, l2, o, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ao = Fn4551(m, an, H)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	I = 16
	h = h + I
	n = n - I
	goto s
u:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q != al {
		goto d
	}
	r = 0
	if q == r {
		v = r
		goto h
	}
	s = p + 16
	t = e + 16
	D = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if E == F {
		goto x
	}
	v = E - F
h:
	if v != 0 {
		goto d
	}
	goto v
x:
	u = 1
	G = D - u
	if G != 0 {
		s = s + u
		t = t + u
		D = G
		goto w
	}
	v = r
	goto h
n:
	aF = *(*int32)(unsafe.Add(a, _consts[57]))
	if aF != 0 {
		goto b
	}
	goto c
o:
	L = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if L == 0 {
		goto y
	}
	N = L + 1
	x = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = N - 1
	O = 0
	P = base.B2i32(y != O)
	if y == O {
		l = P
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+288))
	aA = *(*int32)(unsafe.Add(a, uint32(az+x)))
	if aA != d {
		N = y
		x = x + 4
		goto z
	}
	l = P
	goto e
y:
	S = 0
	goto q
}
func Fn9847(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, b, H, I, J, f, p, K, L, q, N, O, r, P, s, Q int32
	var t, R, u, S, v, T, i, w, j, U, k, V, W, x, X, l int32
	var y, z, Y, A, Z, d, e, aa, ab, ac, h, ad, ae, g, af, B int32
	var C, D, E, ag, ah, n, o, ai, F int32
	_ = V
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if f == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	r = b + 72
	m.StepsLeft = c - 1
	Fn5014(m, r, 8720405, b - -64)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if t != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if u != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = w + 2
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(j) < uint32(U) {
		l = j
		y = i
		z = w
		goto p
	}
	k = j
q:
	m.StepsLeft = c - 1
	V = Fn5011(m, b+72, k, 0)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = k
	y = x
	z = X
p:
	Y = 2653
	*(*uint16)(unsafe.Add(a, uint32(y+z)+16)) = uint16(Y)
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(A+l)+16)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(aa) <= uint32(e) {
		goto r
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ab&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac != 1 {
		goto c
	}
	m.StepsLeft = c - 1
	h = Fn4983(m, d, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ae & -513
	n = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	o = n
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ai&64 != 0 {
		goto t
	}
	F = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn670(m)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[57]))
	if p != 0 {
		goto v
	}
w:
	q = 0
	m.StepsLeft = c - 1
	Fn4470(m, q, 8425164, q)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
v:
	K = *(*int32)(unsafe.Add(a, uint32(p)+16))
	L = *(*int32)(unsafe.Add(a, _consts[186]))
	if K == L {
		goto b
	}
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	m.StepsLeft = c - 1
	Fn5014(m, r, 8720422, b+48)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	m.StepsLeft = c - 1
	Fn5014(m, b+72, 8720422, b+32)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	m.StepsLeft = c - 1
	Fn5014(m, b+72, 8720398, b+16)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	m.StepsLeft = c - 1
	Fn5014(m, b+72, 8723039, b)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
o:
	k = 2
	goto q
r:
	o = d
	goto s
c:
	m.StepsLeft = c - 1
	g = Fn4978(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(B) {
		goto x
	}
	C = B
y:
	D = C + 1
	if D != 0 {
		goto z
	}
A:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		n = g
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah - 1
	n = g
	goto d
x:
	C = e
	goto y
z:
	E = 16
	base.MemoryCopy(m, g+E, d+E, D)
	goto A
t:
	F = 6
	goto u
}
func Fn9921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ag, c, x, y, ah, n, z, ai, o, A, aj, p, d, B, C int32
	var D, E, F, ak, al, am, an, ao, j, ap, aq, ar, as, at, au, g int32
	var f, av, G, aw, q, k, H, I, J, K, L, N, r, l, s, t int32
	var O, P, u, Q, R, S, T, U, V, ax, W, ay, X, az, h, aA int32
	var aB, Y, aC, aD, aE, i, e, aF, Z, aG, aa, aH, ab, aI, ac, aJ int32
	var ad, ae, aK, aL, aM, aN, v int32
	var af, aO, aP, aQ, aR int64
	_, _, _, _, _ = aj, at, aA, aB, aN
	w = 0
	ag = m.G0
	c = ag - 4272
	m.G0 = c
	base.MemoryFill(m, c+4128, w, int32(144))
	x = 16
	y = l0 + x
	ah = m.G0
	n = ah - x
	m.G0 = n
	m.StepsLeft = b - 1
	z = Fn10440(m, y, n+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	if z == -1 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	o = Fn10436(m, z, ai, 67117060)
	a = m.M
	b = m.StepsLeft
	if o == -1 {
		p = 0
		goto d
	}
	m.StepsLeft = b - 1
	A = Fn10437(m, o)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		p = A
		goto d
	}
	m.StepsLeft = b - 1
	aj = Fn10426(m, o)
	a = m.M
	b = m.StepsLeft
	p = 0
d:
	d = p
h:
	m.G0 = n + 16
	if d == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 4096 <= uint32(j) {
		goto j
	}
	if j != 0 {
		goto k
	}
l:
	au = 47
	*(*uint8)(unsafe.Add(a, uint32(c+32+j))) = uint8(au)
	g = w
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	f = Fn10410(m, d)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn10608(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn10608(m, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aN = Fn10426(m, aK)
	a = m.M
	b = m.StepsLeft
	v = g
e:
	m.G0 = c + 4272
	m.StepsLeft = b
	return v
g:
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	d = 0
	goto h
i:
	B = *(*int32)(unsafe.Add(a, _consts[54]))
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	if C == 0 {
		goto n
	}
	E = C
o:
	if uint32(B) <= 76 {
		goto p
	}
	F = 0
q:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[56]))))
	al = *(*int32)(unsafe.Add(a, uint32(E)+20))
	m.StepsLeft = b - 1
	am = Fn10499(m, ak+11740984, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	an = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8, 8693293, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	v = -1
	goto e
n:
	D = 29503808
	*(*int32)(unsafe.Add(a, _consts[55])) = D
	E = D
	goto o
p:
	F = B
	goto q
b:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8, 8523072, c+16)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn10608(m, ar)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn10608(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	at = Fn10426(m, aq)
	a = m.M
	b = m.StepsLeft
	v = -1
	goto e
k:
	base.MemoryCopy(m, c+32, y, j)
	goto l
m:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if av != 46 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if G == 0 {
		goto a
	}
	if G != 46 {
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if aw == 0 {
		goto a
	}
f:
	q = f + 9
	m.StepsLeft = b - 1
	k = Fn10596(m, q)
	a = m.M
	b = m.StepsLeft
	H = k + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 4095 < uint32(H+I) {
		goto a
	}
	J = c + I + 33
	if k != 0 {
		goto r
	}
s:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(J+k))) = uint8(K)
	if l2 == K {
		goto t
	}
	Y = c + 32
	m.StepsLeft = b - 1
	aC = Fn10672(m, Y, c+4128, 1)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	if aD&61440 != 16384 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = H + aE
	m.StepsLeft = b - 1
	e = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	Z = e + 16
	if i != 0 {
		goto u
	}
v:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+i))) = uint8(aG)
	m.StepsLeft = b - 1
	aa = Fn9921(m, e, l1, l2-1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab&64 != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = aI - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto c
	}
	if ab&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
c:
	ad = 0
	if ad < aa {
		goto x
	}
	ae = ad
y:
	g = ae + g
	goto a
r:
	base.MemoryCopy(m, J, q, k)
	goto s
t:
	L = 8613759
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if N == 0 {
		goto z
	}
	r = f + 10
	l = L
	s = 4
	t = N
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(s == O)|(base.B2i32(t != P)|base.B2i32(P == O)) != 0 {
		S = l
		T = t
		goto B
	}
	u = 1
	Q = l + u
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if R != 0 {
		r = r + u
		l = Q
		s = s - u
		t = R
		goto A
	}
	S = Q
	T = 0
B:
	U = S
	V = T
C:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if V-ax != 0 {
		goto a
	}
	W = c + 32
	m.StepsLeft = b - 1
	ay = Fn10672(m, W, c+4128, 0)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto a
	}
	X = c + 24
	az = m.G0
	h = az - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	af = 1000000000
	m.StepsLeft = b - 1
	aA = Fn10427(m, 0, af, h+8)
	a = m.M
	b = m.StepsLeft
	aO = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aP = base.I64_div_u_s(aO, af)
	if X != 0 {
		goto D
	}
E:
	m.G0 = h + 16
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aR = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	if aQ-aR <= base.I64_extend_i32_s(l1) {
		goto a
	}
	m.StepsLeft = b - 1
	aB = Fn10452(m, W)
	a = m.M
	b = m.StepsLeft
	g = g + 1
	goto a
z:
	U = L
	V = 0
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(X))) = aP
	goto E
u:
	base.MemoryCopy(m, Z, Y, i)
	goto v
w:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
x:
	ae = aa
	goto y
}
func Fn10112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, j, E, e, F, k, G, H, s, t, u, g, f, v, I int32
	var l, w, x, J, y, K, z, c, L, N, i, O, n, P, A, Q int32
	var R, S, o, h, T, B, p, U, V, q, W, X, C, Y, Z, r int32
	_ = Y
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 != 0 {
		goto e
	}
	if 256 <= l1 {
		goto f
	}
	m.StepsLeft = b - 1
	q = Fn10122(m, l2, l3, l6)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if X&64 != 0 {
		goto g
	}
	C = 262
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
b:
	m.StepsLeft = b - 1
	Y = Fn4552(m, l0, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = 1
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return r
c:
	r = 0
	goto d
e:
	m.StepsLeft = b - 1
	j = Fn10122(m, l2, l3, l6)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn4362(m, l5)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = j
	k = 4
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = k
	H = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = l2 - H
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = k
	if G&64 != 0 {
		goto i
	}
	s = 262
j:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	t = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if t < 5 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	g = e + 96
	f = u - -64
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u+t<<4) <= uint32(f) {
		goto b
	}
	v = 4
	I = *(*int32)(unsafe.Add(a, uint32(f+v)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = x
	*(*int32)(unsafe.Add(a, uint32(g+v))) = I
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if x&65280 != 0 {
		goto l
	}
m:
	y = 12
	K = *(*int32)(unsafe.Add(a, uint32(f+y)))
	*(*int32)(unsafe.Add(a, uint32(g+y))) = K
	z = 16
	g = g + z
	f = f + z
	goto k
a:
	m.StepsLeft = b
	return 0
i:
	s = 6
	goto j
l:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	goto m
f:
	m.StepsLeft = b - 1
	c = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	Fn4514(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	n = Fn10122(m, l2, l3, l6)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
	o = 4
	h = O + i<<(uint(o)%32)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l4
	if T&64 != 0 {
		goto o
	}
	B = 262
p:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	p = i + 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V + (p - U)
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R + (i - Q)
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = A
	goto d
o:
	B = 6
	goto p
g:
	C = 6
	goto h
}
func Fn10182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, F, G, d, H, q, r, I, e, s, J, K int32
	var i, L, f, N, O, P, j, t, Q, R, k, S, g, T, U, V int32
	var u, W, l, n, X, v, Y, h, Z, w, aa, o, p, ab, x, ac int32
	var ad, y, ae, af, z, ag, ah, ai, aj, ak, A int32
	B = m.G0
	c = B - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	m.StepsLeft = b - 1
	E = Fn709(m, C, 8389040, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d-10))))
	if H == 1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if K == 10 {
		goto f
	}
	f = e
g:
	m.StepsLeft = b - 1
	Fn4648(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = s
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	t = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if R == 10 {
		goto h
	}
	g = j
i:
	m.StepsLeft = b - 1
	Fn4648(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = t
j:
	u = d + -64
	m.StepsLeft = b - 1
	Fn4647(m, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(d-56))) = v
	*(*int32)(unsafe.Add(a, uint32(d-60))) = X
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	if v&65280 != 0 {
		goto k
	}
l:
	h = d - 280
	Z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Z == 0 {
		goto d
	}
	w = d - 48
	m.StepsLeft = b - 1
	Fn4647(m, w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(d-40))) = x
	*(*int32)(unsafe.Add(a, uint32(d-44))) = ab
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	if x&65280 == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
d:
	*(*int32)(unsafe.Add(a, uint32(d-32))) = 0
	m.StepsLeft = b - 1
	Fn10145(m, h)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 4
	m.StepsLeft = b - 1
	ae = Fn4986(m, 255, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-16))) = ae
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 5840
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 5839
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = 5841
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	aj = Fn10181(m, h, ah, ai, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	A = y
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	q = 2
	r = 0
	m.StepsLeft = b - 1
	Fn10345(m, r, q, 8395380, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	A = q
	goto m
n:
	m.StepsLeft = b - 1
	O = Fn780(m, i, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto b
	}
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if L != 0 {
		goto n
	}
	f = i + 8
	goto g
o:
	m.StepsLeft = b - 1
	U = Fn780(m, k, t)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	goto j
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if S != 0 {
		goto o
	}
	g = k + 8
	goto i
k:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	goto l
}
func Fn10217(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, e, aw, ax, ay, az, aA, aB, d, f, aC, g, x, P, Q, i int32
	var aD, h, aE, R, aF, q, aG, r, S, y, z, T, aH, U, s, V int32
	var W, t, aI, X, j, A, B, C, Y, aJ, Z, k, aa, aK, ab, ac int32
	var D, E, ad, aL, ae, u, af, ag, v, w, F, G, ah, aM, ai, l int32
	var aj, ak, n, H, I, J, al, aN, am, o, an, K, L, N, O, ao int32
	var aO, ap, p, aq, ar, aP, aQ, as, at, au, aR, aS, c int32
	av = m.G0
	e = av - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 8
	m.StepsLeft = b - 1
	ax = Fn709(m, aw, 8461380, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == -1 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if az == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(aB-16)))
	if d == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = m.G0
	g = aC - 16
	m.G0 = g
	x = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	P = -1
	if base.B2i32(d == x)|base.B2i32(f == x) != 0 {
		c = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if Q == 0 {
		c = P
		goto a
	}
	i = 0
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aD != 1 {
		c = i
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn5385(m, f, g+12)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if h == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r == 0 {
		goto q
	}
	ac = 8443007
	if r == ac {
		goto r
	}
	if r == 0 {
		goto s
	}
	D = r
	E = ac
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ad != aL {
		goto u
	}
	ae = 1
	if ad != 0 {
		D = D + ae
		E = E + ae
		goto t
	}
	u = 1
h:
	af = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if u != 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(af)+44))
	if ak == 0 {
		goto i
	}
	n = ak
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if H == h {
		goto x
	}
	if H == 0 {
		goto y
	}
	if h == 0 {
		goto z
	}
	I = H
	J = h
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if al != aN {
		goto B
	}
	am = 1
	if al != 0 {
		I = I + am
		J = J + am
		goto A
	}
	o = 1
c:
	if o == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if an == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(an)+12))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K == L {
		goto C
	}
	if K == 0 {
		goto D
	}
	if L == 0 {
		goto E
	}
	N = K
	O = L
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ao != aO {
		goto G
	}
	ap = 1
	if ao != 0 {
		N = N + ap
		O = O + ap
		goto F
	}
	p = 1
d:
	if p != 0 {
		as = n
		goto m
	}
l:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aq != 0 {
		n = aq
		goto w
	}
i:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ar == 0 {
		c = i
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32))(m, ar)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	c = i
a:
	m.G0 = g + 16
	if c != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
g:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
p:
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if R != 0 {
		goto H
	}
	q = 0
	m.StepsLeft = b - 1
	Fn5484(m, q, q, q, 1, q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	c = -1
	goto a
H:
	m.StepsLeft = b - 1
	Fn6013(m, R)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto I
q:
	S = 8443007
	if f == S {
		goto J
	}
	if f == 0 {
		goto K
	}
	y = f
	z = S
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if T != aH {
		goto M
	}
	U = 1
	if T != 0 {
		y = y + U
		z = z + U
		goto L
	}
	s = 1
j:
	V = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if s != 0 {
		goto N
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if X == 0 {
		c = i
		goto a
	}
	j = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if A == f {
		goto P
	}
	if A == 0 {
		goto Q
	}
	if f == 0 {
		goto R
	}
	B = A
	C = f
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Y != aJ {
		goto T
	}
	Z = 1
	if Y != 0 {
		B = B + Z
		C = C + Z
		goto S
	}
	k = 1
e:
	if k == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if aa != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = j
	c = 1
	goto a
J:
	s = 1
	goto j
K:
	s = 0
	goto j
M:
	s = 0
	goto j
N:
	W = V + 48
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	if t == 0 {
		c = i
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aI != 0 {
		W = t
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = t
	c = 1
	goto a
X:
	c = i
	goto a
n:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ab != 0 {
		j = ab
		goto O
	}
	goto X
P:
	k = 1
	goto e
Q:
	k = 0
	goto e
R:
	k = 0
	goto e
T:
	k = 0
	goto e
U:
	aK = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if aK != 0 {
		goto n
	}
	goto V
r:
	u = 1
	goto h
s:
	u = 0
	goto h
u:
	u = 0
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = as
	at = 1
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if au == 0 {
		c = at
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, au)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	c = at
	goto a
v:
	ag = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if ag == 0 {
		goto i
	}
	v = ag
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		goto Z
	}
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if aj != 0 {
		v = aj
		goto Y
	}
	goto i
Z:
	if w == h {
		goto ab
	}
	if w == 0 {
		goto ac
	}
	if h == 0 {
		goto ad
	}
	F = w
	G = h
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ah != aM {
		goto af
	}
	ai = 1
	if ah != 0 {
		F = F + ai
		G = G + ai
		goto ae
	}
	l = 1
f:
	if l != 0 {
		as = v
		goto m
	}
	goto aa
ab:
	l = 1
	goto f
ac:
	l = 0
	goto f
ad:
	l = 0
	goto f
af:
	l = 0
	goto f
x:
	o = 1
	goto c
y:
	o = 0
	goto c
z:
	o = 0
	goto c
B:
	o = 0
	goto c
C:
	p = 1
	goto d
D:
	p = 0
	goto d
E:
	p = 0
	goto d
G:
	p = 0
	goto d
}
func Fn10269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, g, N, r, O, P, k, Q, l, f, R, s, S, T, n int32
	var U, o, V, t, W, u, X, v, w, Y, Z, x, aa, ab, ac, ad int32
	var ae, j, af, h, ag, ah, d, ai, aj, y, ak, al, e, am, an, ao int32
	var ap, aq, ar, as, at, z, A, B, C, D, E, p, F, G, au, av int32
	var aw, ax, H, q, I, ay, J, az, aA, aB, K, aC, c int32
	_, _, _, _ = ad, ai, am, ar
	i = 0
	L = m.G0
	g = L - 32
	m.G0 = g
	if l0 == i {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if N == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	k = P
j:
	if k == 0 {
		j = i
		goto c
	}
	if k == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = Q
l:
	if l == 0 {
		j = i
		goto c
	}
	f = -1
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch R - 1 {
	case 0:
		v = i
		goto e
	case 1:
		goto m
	default:
		j = i
	case 3, 4:
		c = f
		goto a
	}
c:
	af = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	h = m.T0[af].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if h == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	y = Fn5022(m, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ar = Fn5323(m, aq, h)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at != 0 {
		goto p
	}
	I = j
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	J = Fn5291(m, ay, 8664608)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if J < 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	K = Fn5291(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if K < 0 {
		c = -1
		goto a
	}
	c = J + I + K
a:
	m.G0 = g + 32
	m.StepsLeft = b
	return c
f:
	c = -1
	goto a
g:
	c = -1
	goto a
h:
	c = -1
	goto a
i:
	k = 0
	goto j
k:
	l = 0
	goto l
e:
	m.StepsLeft = b - 1
	w = Fn10259(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if w < 0 {
		c = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	x = Fn5291(m, Z, 8664280)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if x < 0 {
		c = f
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 3
	j = w + v + x
	goto c
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	n = T
v:
	if n == 0 {
		c = f
		goto a
	}
	if n == 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = U
x:
	if o == 0 {
		c = f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if V != 2 {
		c = f
		goto a
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	u = Fn5260(m, W, t, l0+28)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if u < 0 {
		c = f
		goto a
	}
	v = u
	goto e
u:
	n = 0
	goto v
w:
	o = 0
	goto x
b:
	m.StepsLeft = b
	return 0
s:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ad = Fn5291(m, ac, 8761975)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto t
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g))) = 8759983
	d = 0
	m.StepsLeft = b - 1
	ai = Fn5494(m, d, d, d, ah, d, 25, 2, 3, d, d, d, d, d, 8461360, g)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	c = -1
	goto a
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8759983
	e = 0
	m.StepsLeft = b - 1
	am = Fn5494(m, e, e, e, al, e, 25, 2, 3, e, e, e, e, e, 8461360, g+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	c = -1
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A
	C = -1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = C + 1
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	if E != A {
		B = E
		C = D
		goto z
	}
	p = D
A:
	if p <= 0 {
		goto B
	}
	if p == 1 {
		goto C
	}
	F = p - 1
	G = F
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	aw = Fn5291(m, au, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == -1 {
		q = -1
		goto d
	}
	H = G - 1
	if H != 0 {
		G = H
		goto D
	}
	q = F
d:
	I = q + j
	goto q
y:
	p = -1
	goto A
B:
	q = -1
	goto d
C:
	q = 0
	goto d
r:
	c = -1
	goto a
}
func Fn10386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, s, k, t, L, N, u, l, O, v, P, Q, R, S int32
	var T, U, V, W, X, Y, w, d, Z, n, g, x, aa, ab, y, ac int32
	var ad, z, ae, af, ag, ah, h, ai, A, aj, o, B, C, ak, al, i int32
	var D, p, am, E, an, ao, F, G, e, f, ap, H, aq, ar, as, q int32
	var r, at, I int32
	var au, av, j int64
	_ = an
	J = m.G0
	c = J - 8256
	m.G0 = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K == 0 {
		goto d
	}
	s = c + 48
	k = *(*int32)(unsafe.Add(a, _consts[191]))
	if s == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	L = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(L+1) {
		goto f
	}
	m.StepsLeft = b - 1
	N = Fn10590(m, s, k)
	a = m.M
	b = m.StepsLeft
	u = N
g:
	l = u
b:
	if l == 0 {
		goto h
	}
i:
	v = c + 48
	m.StepsLeft = b - 1
	P = Fn4987(m, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	m.StepsLeft = b - 1
	R = Fn10596(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = R
	m.StepsLeft = b - 1
	S = Fn1417(m, c+40, l0, 2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	V = Fn1513(m, c+4152, 8, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Y = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	w = Y + 14
	m.StepsLeft = b - 1
	d = Fn4978(m, w)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto m
	}
n:
	av = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	g = n + d
	j = av
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = g + 1
	if uint32(x) < uint32(w+d) {
		goto p
	}
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))) = j
	y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y+ac-1))))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	if ad == 47 {
		goto q
	}
	z = 8683458
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	m.StepsLeft = b - 1
	ae = Fn880(m, c+4160, 4096, 8615454, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 4096 <= ae {
		goto s
	}
	h = c + 4160
	m.StepsLeft = b - 1
	ai = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+c)+uint32(_consts[192]))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c))) = 384
	aj = m.G0
	o = aj - 16
	m.G0 = o
	m.StepsLeft = b - 1
	B = Fn10440(m, h, o+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	C = -1
	if B == C {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	al = Fn10436(m, B, ak, 335564800)
	a = m.M
	b = m.StepsLeft
	i = al
u:
	m.G0 = o + 16
	if base.B2i32(l3&8 == A)|base.B2i32(i == -1) == 0 {
		goto v
	}
w:
	F = 0
	if base.B2i32(l2 == F)|base.B2i32(i == -1) == F {
		goto x
	}
y:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4930(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = i
	r = d
c:
	m.StepsLeft = b - 1
	Fn4930(m, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	I = q
z:
	m.G0 = c + 8256
	m.StepsLeft = b
	return I
d:
	I = -1
	goto z
e:
	m.StepsLeft = b - 1
	t = Fn10592(m, k)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		u = t
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 48
	l = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, _consts[54])) = 68
	l = 0
	goto b
h:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(O)
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = -1
	r = U
	goto c
k:
	m.StepsLeft = b - 1
	au = Fn1702(m, 12628654)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))) = au
	goto l
m:
	base.MemoryCopy(m, d, l1, n)
	goto n
p:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)&31)+uint32(_consts[193]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aa)
	g = x
	j = int64(uint64(j) >> 5)
	goto o
q:
	z = 8762000
	goto r
s:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = -1
	r = ah
	goto c
t:
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	i = C
	goto u
v:
	m.StepsLeft = b - 1
	D = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn4928(m, D+5)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = D + 1
	if E != 0 {
		goto A
	}
B:
	an = 12726168
	ao = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	*(*int32)(unsafe.Add(a, _consts[194])) = p
	goto w
A:
	base.MemoryCopy(m, p+4, h, E)
	goto B
x:
	G = c + 4160
	m.StepsLeft = b - 1
	e = Fn10596(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	H = f + 16
	if e != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(e+H))) = uint8(aq)
	goto y
C:
	base.MemoryCopy(m, H, G, e)
	goto D
}
func Fn10735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, r, F, j, G, s, t, k, n, e, o, u int32
	var H, p, d, I, J, K, v, w, x, L, N, O, f, P, Q, h int32
	var R, S, g, T, y, U, V, l, W, X, q, z, Y, Z, i, aa int32
	var A int32
	_, _ = J, N
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l7
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l6 + c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5 + c
	m.StepsLeft = b - 1
	D = Fn709(m, C, l4, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(r-10) <= 4294967284 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(j == -15)|base.B2i32(j == 15)|base.B2i32(j == 31) == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k = 0
	n = m.G0
	e = n + -64
	m.G0 = e
	o = n + -56
	base.MemoryFill(m, o, k, int32(56))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 3104
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 3105
	m.StepsLeft = b - 1
	u = Fn6316(m, o, r, 8, j, 9, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	q = u
i:
	if uint32(q-3) < 4294967287 {
		goto j
	}
	z = 2 - q
k:
	Y = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8461360, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = k
c:
	m.G0 = e - -64
	if i == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aa&64 != 0 {
		goto m
	}
	A = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn679(m, l3, 8665484, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn679(m, l2, 8641526, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	p = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(t), float64(1.015))) + 23
	m.StepsLeft = b - 1
	d = Fn4990(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	v = d + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	w = n + -56
	m.StepsLeft = b - 1
	x = Fn6320(m, w, 4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn6317(m, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x == 1 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = x
	goto i
o:
	m.StepsLeft = b - 1
	J = Fn6317(m, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = k
	goto c
p:
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4983(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S & -513
	l = h
e:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l+f)+16)) = uint8(W)
	i = l
	goto c
d:
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	y = f + 1
	if y != 0 {
		goto q
	}
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		l = g
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = V - 1
	l = g
	goto e
q:
	base.MemoryCopy(m, g+16, v, y)
	goto r
j:
	z = 9
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	A = 6
	goto n
}
