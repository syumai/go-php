package p39

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p33"
	"unsafe"
)

func Fn160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, c, w, e, f, g, n, o, h, p, q, x, y, L, r int32
	var z, N, O, A, B, s, C, D, E, P, Q, F, R, t, G, H int32
	var d, u, S, T, U, I, V, W, X, Y, Z, aa, J, K, v, ab int32
	var ac, ad, i, j, ae int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	Fn161(m, l0, l1, j, i, l3)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto a
n:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+60))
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
	Fn161(m, l0, l1, 4, l2+x, y)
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
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	U = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	I = 28
	V = base.I32_div_s(l-U+I, I)
	m.StepsLeft = a - 1
	Fn161(m, l0, l1, 0, V, l3)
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
	Fn161(m, l0, l1, 0, F, l3)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto u
w:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	v = 28
	ab = base.I32_div_s(l-K+v, v)
	ac = base.I32_div_s(u-K, v)
	m.StepsLeft = a - 1
	Fn161(m, l0, l1, 0, ab, ac)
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
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, s, I, ab, ac, t, u, ad, J, v, K, n, o, ae, L int32
	var af, ag, N, w, O, x, y, h, ah, ai, aj, z, ak, al, am, A int32
	var k, an, P, Q, ao, R, ap, aq, ar, as, at, S, B, au, g, C int32
	var l, T, av, U, V, D, i, aw, p, ax, W, X, E, j, ay, q int32
	var az, F, G, Y, f, aA, H, aB, Z, r, aC, aD, aE, aF, c, aG int32
	var aH, d, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	_, _ = ab, ap
	aa = m.G0
	e = aa - 48
	m.G0 = e
	s = l0 + 44
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto j
	}
	t = I
k:
	u = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	J = *(*int32)(unsafe.Add(a, uint32(u+(ad|t)<<2)))
	if J == -1 {
		goto d
	}
	v = J + u
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K == l2 {
		x = v
		goto e
	}
	n = v
	o = K
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(ae != t) != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if L != af {
		goto f
	}
	m.StepsLeft = b - 1
	ag = Fn10583(m, o+16, l2+16, L)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		x = n
		goto e
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if N == -1 {
		goto d
	}
	w = N + u
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O != l2 {
		n = w
		o = O
		goto l
	}
	x = w
e:
	y = x
m:
	if y == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if ah != ai {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if (z^ak)&7 != 0 {
		A = z
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	if am&2 != 0 {
		goto a
	}
	A = z
h:
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A&64 != 0 {
		goto o
	}
	if l0 == k {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if ar&2 == 0 {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if as&64 == 0 {
		goto p
	}
g:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if at == 1 {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	T = C - l
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if av == 1 {
		goto r
	}
	if 160 <= uint32(T) {
		goto s
	}
	W = 176
	X = C - g
	if uint32(X) <= uint32(W) {
		goto t
	}
	E = X
u:
	m.StepsLeft = b - 1
	j = Fn4978(m, E)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + E
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 176
	q = j + 16
v:
	base.MemoryCopy(m, q, l3, int32(156))
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	F = q
	G = az & -129
w:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = G
	Y = G
	f = F
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y | 1048576
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aA == 2 {
		goto y
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r == 0 {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aC&64 != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
i:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	m.StepsLeft = b - 1
	aE = Fn4537(m, s, l2, e+32)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aG != 95 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if aH != 95 {
		goto a
	}
	d = l2 + 16
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch aI - 5 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	}
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return
p:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = a3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8619737, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	ab = Fn4485(m, l2)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = ac
	goto k
d:
	y = 0
	goto m
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = aj
	goto h
o:
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if an&2 != 0 {
		goto H
	}
	P = k
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if ao&2 != 0 {
		goto J
	}
	R = Q
K:
	m.StepsLeft = b - 1
	ap = Fn362(m, h, P, l3, R, l0, 0, 68)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
H:
	P = l0
	goto I
J:
	R = l0
	goto K
b:
	m.StepsLeft = b
	return
q:
	S = 92
	m.StepsLeft = b - 1
	B = Fn10607(m, S)
	a = m.M
	b = m.StepsLeft
	base.MemoryCopy(m, B, l3, S)
	au = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Y = au
	f = B
	goto x
r:
	if 96 <= uint32(T) {
		goto L
	}
	U = 112
	V = C - g
	if uint32(V) <= uint32(U) {
		goto M
	}
	D = V
N:
	m.StepsLeft = b - 1
	i = Fn4978(m, D)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + D
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 112
	p = i + 16
O:
	base.MemoryCopy(m, p, l3, int32(92))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = p
	G = ax | 33554432
	goto w
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 96
	p = l
	goto O
M:
	D = U
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 160
	q = l
	goto v
t:
	E = W
	goto u
y:
	H = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if H != 0 {
		goto P
	}
Q:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Z
	goto z
P:
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aB + 1
	goto Q
c:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aX | 1073741824
	goto a
G:
	m.StepsLeft = b - 1
	aW = Fn10583(m, d, 8532467, 13)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = c
	goto a
R:
	m.StepsLeft = b - 1
	aU = Fn10583(m, d, 8482391, 11)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	aV = Fn10583(m, d, 8532509, 11)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = c
	goto a
T:
	m.StepsLeft = b - 1
	aT = Fn10583(m, d, 8524836, 10)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c
	goto a
F:
	m.StepsLeft = b - 1
	aS = Fn10583(m, d, 8605505, 12)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = c
	goto a
U:
	m.StepsLeft = b - 1
	aQ = Fn10583(m, d, 8421979, 7)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	aR = Fn10583(m, d, 8421802, 7)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = c
	goto c
B:
	m.StepsLeft = b - 1
	aP = Fn10583(m, d, 8510486, 6)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = c
	goto a
A:
	m.StepsLeft = b - 1
	aN = Fn10583(m, d, 8423604, 5)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	aO = Fn10583(m, d, 8422674, 5)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = c
	goto c
D:
	m.StepsLeft = b - 1
	aM = Fn10583(m, d, 8424028, 10)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c
	goto a
E:
	m.StepsLeft = b - 1
	aK = Fn10583(m, d, 8424016, 11)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL | 2097152
	goto a
C:
	m.StepsLeft = b - 1
	aJ = Fn10583(m, d, 8550133, 7)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = c
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = c
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = c
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = c
	goto c
}
func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, x, d, ah, e, ai, aj, y, ak, z, A, B, C, al, am, f int32
	var D, g, an, h, ao, ap, E, aq, F, G, H, I, ar, i, J, j int32
	var as, k, at, au, K, av, L, N, O, l, aw, n, P, o, ax, p int32
	var ay, az, Q, aA, R, S, T, U, q, V, r, aB, s, aC, aD, W int32
	var aE, X, Y, Z, aa, t, ab, u, aF, v, aG, aH, ac, aI, ad, ae int32
	var af, ag, aJ, w, aK int32
	var aL, aM, aN, aO, aP, aQ int64
	_, _, _, _, _, _ = ai, ao, at, ay, aC, aG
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
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(as) {
		L = j
		N = i
		O = J
		goto i
	}
	k = j
j:
	m.StepsLeft = b - 1
	at = Fn5011(m, l0, k, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = k
	N = K
	O = av
i:
	*(*int64)(unsafe.Add(a, uint32(N+O)+16)) = 2334399943808742000
	l = L
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = l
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
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(aF) {
		ad = u
		ae = t
		af = ab
		goto n
	}
	v = u
o:
	m.StepsLeft = b - 1
	aG = Fn5011(m, l0, v, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = v
	ae = ac
	af = aI
n:
	ag = ae + af
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = aJ
	aQ = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = aQ
	w = ad
d:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = w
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
	ai = Fn5011(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = e
	A = y
	B = ak
q:
	C = A + B
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(C)+19)) = al
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = am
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
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(an) {
		F = g
		G = f
		H = D
		goto t
	}
	h = g
u:
	m.StepsLeft = b - 1
	ao = Fn5011(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = h
	G = E
	H = aq
t:
	I = G + H
	ar = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	*(*uint16)(unsafe.Add(a, uint32(I)+24)) = uint16(ar)
	aL = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = aL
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
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(ax) {
		R = o
		S = n
		T = P
		goto w
	}
	p = o
x:
	m.StepsLeft = b - 1
	ay = Fn5011(m, l0, p, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = p
	S = Q
	T = aA
w:
	U = S + T
	aM = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(U)+21)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = aN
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
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(aB) {
		X = r
		Y = q
		Z = V
		goto z
	}
	s = r
A:
	m.StepsLeft = b - 1
	aC = Fn5011(m, l0, s, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = s
	Y = W
	Z = aE
z:
	aa = Y + Z
	aO = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(aa)+23)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = aP
	w = X
	goto d
y:
	s = 15
	goto A
m:
	v = 12
	goto o
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, Q, f, A, B, q, R, S, g, C, D, E, r, F, h, l int32
	var c, T, U, n, e, d, G, H, s, V, i, t, I, J, W, X int32
	var Y, Z, K, aa, L, N, ab, j, o, p, u, O, ac, v, ad, ae int32
	var af, ag, P, w, x, y, k int32
	z = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	A = 8465603
	B = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if B == -2 {
		e = A
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = B
	q = 1
	R = *(*int32)(unsafe.Add(b, uint32(l2)))
	S = int32(*(*int16)(unsafe.Add(b, uint32(R))))
	g = int32(*(*int16)(unsafe.Add(b, uint32(S<<(uint(q)%32))+uint32(_consts[11]))))
	if g == -953 {
		goto d
	}
	C = 185
	D = 11086 - g
	if C <= D {
		goto g
	}
	E = D
h:
	r = 0
	if r < g {
		goto i
	}
	F = r
j:
	h = (r - g) & (g >> 31)
	l = F << 1
	c = z
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h < E {
		goto l
	}
	switch c + 2 {
	case 0:
		k = c
		goto b
	default:
	case 2:
		goto d
	}
	switch c + 3 {
	case 0:
		k = -2
		goto b
	default:
		e = A
		d = c + 1
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	}
a:
	G = 0
	if G < d {
		goto q
	}
	H = G
r:
	s = 1
	m.StepsLeft = a - 1
	V = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	i = V - d<<(uint(s)%32) + s
	t = f
	I = H + s
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = I - 1
	if J == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(b, uint32(t)))
	X = *(*int32)(unsafe.Add(b, uint32(W<<2)+uint32(_consts[12])))
	m.StepsLeft = a - 1
	Y = Fn632(m, 0, X)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	K = Y + i
	if base.B2i32(K < i) == 0 {
		i = K
		t = t + 4
		I = J
		goto s
	}
	k = -2
b:
	m.G0 = f + 32
	m.StepsLeft = a
	return k
d:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = -2
	e = 8457718
	d = q
	goto a
g:
	E = C
	goto h
i:
	F = g
	goto j
l:
	if h == 1 {
		n = c
		goto c
	}
	T = int32(*(*int16)(unsafe.Add(b, uint32(l)+uint32(_consts[13]))))
	if h != T {
		n = c
		goto c
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(l)+uint32(_consts[14]))))
	if U == 64929 {
		n = c
		goto c
	}
	if c == 4 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(f|4+c<<2))) = h
	n = c + 1
c:
	h = h + 1
	l = l + 2
	c = n
	goto k
u:
	e = 8457718
	d = q
	goto a
p:
	e = 8456314
	d = 5
	goto a
o:
	e = 8456374
	d = 4
	goto a
n:
	e = 8456428
	d = 3
	goto a
m:
	e = 8457349
	d = 2
	goto a
q:
	H = d
	goto r
t:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aa < i {
		goto v
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = 0
	o = ab
	p = e
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(u)
	if u != 37 {
		goto x
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p)+1)))
	if base.B2i32(ac != 115)|base.B2i32(d <= j) == 0 {
		goto y
	}
	P = 1
	w = j
	x = P
	y = P
f:
	j = w
	o = o + y
	p = x + p
	goto w
e:
	m.StepsLeft = a
	return 0
v:
	L = i << 1
	if L < i {
		goto z
	}
	N = L
A:
	*(*int32)(unsafe.Add(b, uint32(l0))) = N
	k = -1
	goto b
z:
	N = 2147483647
	goto A
x:
	O = 1
	if u != 0 {
		w = j
		x = O
		y = O
		goto f
	}
	k = 0
	goto b
y:
	v = 2
	ad = *(*int32)(unsafe.Add(b, uint32(f+j<<(uint(v)%32))))
	ae = *(*int32)(unsafe.Add(b, uint32(ad<<(uint(v)%32))+uint32(_consts[12])))
	m.StepsLeft = a - 1
	af = Fn632(m, o, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	w = j + 1
	x = v
	y = af
	goto f
}
func Fn864(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, c, F, G, H, p, k, l, n, I, q, f, g, J, r int32
	var K, L, N, O, P, Q, R, S, h, s, t, u, T, i, U, d int32
	var j, V, v, W, X, Y, Z, aa, ab, w, x, ac, o, y, z, A int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, B, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, C, az, D, aA, aB int32
	_, _, _, _ = ag, ak, ar, aw
	e = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	if l1 == e {
		goto f
	}
g:
	m.StepsLeft = b - 1
	G = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	if p != 0 {
		goto h
	}
	if l0 == 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S == 0 {
		z = e
		goto j
	}
	h = l0
	s = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 43
	m.StepsLeft = b - 1
	u = Fn10588(m, h, t)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if T == t {
		goto l
	}
	i = 0
m:
	if i != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	U = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	d = U
o:
	m.StepsLeft = b - 1
	j = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	v = j + 16
	if d != 0 {
		goto p
	}
q:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(d+v))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Y = Fn4551(m, X, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto r
	}
c:
	w = 1
	x = s + w
	if i != 0 {
		h = i + w
		s = x
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	o = ac
	y = x
s:
	if o != 0 {
		goto t
	}
	z = y
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
d:
	if l1 == 0 {
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am != 7 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, _consts[16]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+200))
	m.StepsLeft = b - 1
	ar = Fn4537(m, ao, aq, c+32)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+204))
	m.StepsLeft = b - 1
	aw = Fn4537(m, at, av, c+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ay == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	D = az - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4646(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	if F == 0 {
		goto b
	}
	goto g
a:
	m.StepsLeft = b
	return
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+200))
	m.StepsLeft = b - 1
	ag = Fn4537(m, 12716056, af, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+204))
	m.StepsLeft = b - 1
	ak = Fn4537(m, 12716056, aj, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto d
h:
	k = 0
	l = p
	n = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l <= k {
		o = l
		y = e
		goto s
	}
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	q = *(*int32)(unsafe.Add(a, uint32(I+n)))
	m.StepsLeft = b - 1
	f = Fn10596(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	r = g + 16
	if f != 0 {
		goto v
	}
w:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(f+r))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	N = Fn4551(m, L, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto x
	}
y:
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	k = k + 1
	l = R
	n = n + 4
	goto u
v:
	base.MemoryCopy(m, r, q, f)
	goto w
x:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto y
l:
	i = u
	goto m
n:
	d = i - h
	goto o
p:
	base.MemoryCopy(m, v, h, d)
	goto q
r:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1163(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn975(m, v)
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
	Fn970(m, d, P)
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
	Fn952(m, d, t)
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
	Fn973(m, aN)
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
	Fn1133(m, aa)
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
	Fn1133(m, ad)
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
	c = Fn975(m, v)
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
	Fn970(m, c, 0)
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
	Fn952(m, c, s)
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
	g = Fn978(m, e)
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
	Fn952(m, c, p)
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
	Fn968(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn970(m, c, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn977(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
H:
	m.StepsLeft = b - 1
	Fn968(m, c)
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
	an = Fn949(m, s, am, i+12, w, w)
	a = m.M
	b = m.StepsLeft
	aP = *(*int64)(unsafe.Add(a, uint32(c)+176))
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	m.StepsLeft = b - 1
	Fn952(m, c, aP+aQ)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	m.StepsLeft = b - 1
	Fn952(m, c, base.I64_extend_i32_s(F*3600)+(s+base.I64_extend_i32_s(G)))
	a = m.M
	b = m.StepsLeft
	goto c
w:
	h = -1
	goto x
y:
	m.StepsLeft = b - 1
	Fn970(m, c, 0)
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
	Fn952(m, c, o)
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
	at = Fn949(m, o, as, j+12, x, x)
	a = m.M
	b = m.StepsLeft
	aW = *(*int64)(unsafe.Add(a, uint32(c)+176))
	aX = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
	m.StepsLeft = b - 1
	Fn952(m, c, aW+aX)
	a = m.M
	b = m.StepsLeft
	goto e
I:
	m.StepsLeft = b - 1
	Fn952(m, c, base.I64_extend_i32_s(I*3600)+(o+base.I64_extend_i32_s(J)))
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
	ay = Fn949(m, p, ax, l+12, y, y)
	a = m.M
	b = m.StepsLeft
	ba = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(l)+12)))
	m.StepsLeft = b - 1
	Fn952(m, c, ba+bb)
	a = m.M
	b = m.StepsLeft
	goto d
F:
	m.StepsLeft = b - 1
	Fn952(m, c, base.I64_extend_i32_s(L*3600)+(p+base.I64_extend_i32_s(N)))
	a = m.M
	b = m.StepsLeft
	goto d
t:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn956(m, c, aC)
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
	aM = Fn949(m, t, aL, n+12, z, z)
	a = m.M
	b = m.StepsLeft
	bl = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bm = int64(*(*int32)(unsafe.Add(a, uint32(n)+12)))
	m.StepsLeft = b - 1
	Fn952(m, d, bl+bm)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	m.StepsLeft = b - 1
	Fn952(m, d, base.I64_extend_i32_s(Q*3600)+(t+base.I64_extend_i32_s(R)))
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn1272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, c, i, h, d, v, K, L, N, O, P, Q, R, S, e, w int32
	var f, T, x, j, U, y, k, V, z, l, W, A, n, X, B, o int32
	var Y, C, D, Z, E, aa, ab, ac, ad, g, F, ae, p, q, r, G int32
	var H, I, s, J, t, af, ag int32
	u = 0
	c = 5381
	i = u
	h = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	v = l1 + h
	if 8 <= uint32(v) {
		goto j
	}
	f = l0 - h
	switch v - 1 {
	case 0:
		goto k
	case 1:
		B = c
		o = f
		goto a
	case 2:
		goto l
	case 3:
		z = c
		l = f
		goto b
	case 4:
		goto m
	case 5:
		x = c
		j = f
		goto c
	case 6:
		goto n
	default:
		E = c
	}
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = base.I32_rem_u_s(E|-2147483648, ab)
	ad = *(*int32)(unsafe.Add(a, uint32(aa+ac<<2)))
	g = ad
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == 0 {
		goto q
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if l1 != ae {
		goto d
	}
	p = 0
	if l1 == p {
		t = p
		goto e
	}
	q = l0
	r = F
	G = l1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H == I {
		goto s
	}
	t = H - I
e:
	if t != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	m.StepsLeft = b
	return 0
j:
	K = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	w = 8
	c = K + (L+(N+(O+(P+(Q+(R+(S+c*e)*e)*e)*e)*e)*e)*e)*e
	i = i + w
	h = h - w
	goto i
f:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	E = Z + C*33
	goto o
a:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	C = Y + B*33
	D = o + 1
	goto f
g:
	X = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	B = X + A*33
	o = n + 1
	goto a
b:
	W = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	A = W + z*33
	n = l + 1
	goto g
h:
	V = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	z = V + y*33
	l = k + 1
	goto b
c:
	U = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	y = U + x*33
	k = j + 1
	goto h
n:
	T = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	x = T + c*33
	j = l0 - h + 1
	goto c
k:
	C = c
	D = f
	goto f
l:
	A = c
	n = f
	goto g
m:
	y = c
	k = f
	goto h
q:
	m.StepsLeft = b
	return -1
d:
	g = g + 16
	goto p
s:
	s = 1
	J = G - s
	if J != 0 {
		q = q + s
		r = r + s
		G = J
		goto r
	}
	t = p
	goto e
}
func Fn1506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, uint32(9384816-l1<<2)))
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
	d = Fn4447(m, 0, 8402459, c+32)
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
	f = Fn4978(m, e&-8+24)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8523783
	m.StepsLeft = b - 1
	Fn4466(m, Q, 8687971, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8523783
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8687971, c+16)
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
	Fn4930(m, d)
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
func Fn1537(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ao, b, ap, d, z, A, aq, B, h, ar, C, D, as, at, E int32
	var F, G, H, au, av, aw, ax, ay, az, aA, i, I, J, aB, n, j int32
	var K, o, p, aC int32
	var q, aD, e, L, N, r, O, P, Q, R, S, T, U, aE, s, f int64
	var V, W, t, X, Y, Z, aa, ab, ac, ad, aF, u, aG, g, ae, af int64
	var v, ag, ah, ai, aj, ak, al, am, aH, an, k, w, x, y, aI int64
	_ = ay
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
	as = Fn703(m, h, b+76, b+72, D)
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
	Fn672(m, E, F, 0, H, G)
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
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aB == 16 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn679(m, 1, 8526492, 0)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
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
	aF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF + base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ac))) + 5220163216168088568
	goto b
e:
	if i != 0 {
		goto j
	}
	I = b + 72
	goto d
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = aA
	goto e
c:
	m.StepsLeft = c - 1
	av = Fn1513(m, b+48, 16, 1)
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
	aD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e = 32
	L = 1132846948
	N = int64(uint64(q) >> (uint(e) % 64))
	r = 4294967295
	O = 2681009733
	P = q & r
	Q = O * P
	R = int64(uint64(Q)>>(uint(e)%64)) + O*N
	S = P*L + R&r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q*2549297995355413924 + aD*4865540595714422341 + L*N + int64(uint64(R)>>(uint(e)%64)) + int64(uint64(S)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q&r | S<<(uint(e)%64)
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	U = T - 6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aE + base.I64_extend_i32_u(base.B2i32(uint64(U) < uint64(T))) + 5220163216168088568
	goto b
f:
	A = 1
	m.StepsLeft = c - 1
	Fn671(m, 0, A)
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
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = c - 1
	ay = Fn506(m, ax, 8595663, 0)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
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
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	w = k + 8
	y = aI<<(uint(k)%64) + x
	o = p
	k = w
	x = y
	goto o
n:
	K = b + 32
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	g = 32
	ae = 1132846948
	af = int64(uint64(u) >> (uint(g) % 64))
	v = 4294967295
	ag = 2681009733
	ah = u & v
	ai = ag * ah
	aj = int64(uint64(ai)>>(uint(g)%64)) + ag*af
	ak = ah*ae + aj&v
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = u*2549297995355413924 + aG*4865540595714422341 + ae*af + int64(uint64(aj)>>(uint(g)%64)) + int64(uint64(ak)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(K))) = ai&v | ak<<(uint(g)%64)
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	am = al - 6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	aH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aH + base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(al))) + 5220163216168088568
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b+48+j<<3))) = x
	n = n + 8
	j = j + 1
	goto m
}
func Fn1610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, c, F, bv, ah, bw, bx, by, aI, bz, G, aJ, bA, bB, H, I int32
	var J, bC, ai, bD, bE, bF, aK, bG, K, aL, bH, bI, o, x, bJ, aM int32
	var bK, bL, bM, bN, L, y, aN, z, bO, aO, A, aj, d, e, p, g int32
	var N, bP, aP, O, ak, P, bQ, aQ, Q, al, R, bR, am, S, an, T int32
	var bS, aR, aS, i, j, B, aT, bT, U, ao, bU, aU, aV, aW, aX, ap int32
	var aY, aq, q, r, V, aZ, bV, a0, a1, a2, a3, ar, a4, a5, a6, a7 int32
	var bW, f, s, h, W, bX, a8, X, as, Y, bY, a9, Z, at, aa, bZ int32
	var au, ab, av, ac, b0, ba, bb, k, l, C, bc, b1, ad, aw, b2, bd int32
	var be, bf, bg, ax, bh, ay, t, u, ae, bi, b3, bj, bk, v, b4, az int32
	var aA, aB, bl, bm, bn, aC, bo, aD, b5, D, af, ag, aE, b6, bp, bq int32
	var n, E, b7, b8, b9, ca, br, aF, aG, w, bs, bt, cb, aH, cc int32
	bu = m.G0
	c = bu - 48
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bv == 6 {
		H = l1
		I = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ah
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bw
	if ah&65280 != 0 {
		goto r
	}
	aI = ah
s:
	if aI&255 == 6 {
		goto t
	}
	G = c + 32
	m.StepsLeft = b - 1
	aJ = Fn702(m, G, 1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aJ != 0 {
		H = G
		I = aJ
		goto h
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, G)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bs = G
	bt = l2
u:
	m.StepsLeft = b - 1
	Fn4647(m, bs)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aH = bt
v:
	if c+16 == aH {
		goto w
	}
l:
	m.G0 = c + 48
	m.StepsLeft = b
	return
h:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bC == 6 {
		o = l2
		x = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bD
	if ai&65280 != 0 {
		goto x
	}
	aK = ai
y:
	if aK&255 == 6 {
		goto z
	}
	K = c + 16
	m.StepsLeft = b - 1
	aL = Fn702(m, K, 2)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aL != 0 {
		o = K
		x = aL
		goto i
	}
	m.StepsLeft = b - 1
	Fn677(m, 2, 4, K)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	w = K
d:
	if H != c+32 {
		aH = w
		goto v
	}
	bs = H
	bt = w
	goto u
r:
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bx + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aI = by
	goto s
t:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = c + 32
	I = bz
	goto h
a:
	m.StepsLeft = b
	return
i:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if bJ == 4 {
		goto A
	}
	m.StepsLeft = b - 1
	bK = Fn697(m, l3, c+12, 3)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto B
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = bN
C:
	y = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if L < 0 {
		goto D
	}
	z = L
E:
	if uint32(z) <= uint32(y) {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8691262, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	w = o
	goto d
x:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bE + 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aK = bF
	goto y
z:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = c + 16
	x = bG
	goto i
A:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	L = aM
	goto C
B:
	m.StepsLeft = b - 1
	Fn677(m, 3, 0, l3)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	w = o
	goto d
F:
	aO = 16
	A = x + aO
	aj = I + aO
	d = aj + z
	e = *(*int32)(unsafe.Add(a, uint32(x)+12))
	switch e {
	case 0:
		aG = d
		goto j
	case 1:
		goto H
	default:
	}
	a3 = y - z
	if uint32(a3) < uint32(e) {
		goto e
	}
	ar = y + aj
	if base.B2i32(8 < uint32(e))&base.B2i32(1024 <= uint32(a3)) == 0 {
		goto I
	}
	b5 = m.G0
	D = b5 - 1024
	m.G0 = D
	if uint32(ar-d) <= uint32(e-1) {
		goto k
	}
	af = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 1024 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af+D))) = e + 1
	af = af + 4
	goto J
D:
	aN = L + y
	if aN < 0 {
		goto G
	}
	z = aN
	goto E
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG - aj
	w = o
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	w = o
	goto d
m:
	if aF != 0 {
		aG = aF
		goto j
	}
	goto e
H:
	p = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	g = y - z
	N = 0
	if base.B2i32(d&3 == N)|base.B2i32(g == N) == N {
		goto L
	}
	i = d
	j = g
	B = base.B2i32(g != N)
f:
	if B == 0 {
		goto n
	}
	aT = p & 255
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(aT == bT)|base.B2i32(uint32(j) < 4) == 0 {
		goto M
	}
	aY = i
	aq = j
N:
	if aq == 0 {
		goto n
	}
	q = aY
	r = aq
b:
	V = q
	aZ = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if p&255 == bV {
		goto P
	}
	a0 = 1
	a1 = aZ - a0
	if a1 != 0 {
		V = V + a0
		aZ = a1
		goto O
	}
n:
	a2 = 0
Q:
	aF = a2
	goto m
L:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bP == p&255 {
		goto R
	}
	aP = 1
	O = g - aP
	ak = 0
	P = d + aP
	if base.B2i32(P&3 == ak)|base.B2i32(O == ak) != 0 {
		i = P
		j = O
		B = base.B2i32(O != ak)
		goto f
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bQ == p&255 {
		q = P
		r = O
		goto b
	}
	aQ = 2
	Q = g - aQ
	al = 0
	R = d + aQ
	if base.B2i32(R&3 == al)|base.B2i32(Q == al) != 0 {
		i = R
		j = Q
		B = base.B2i32(Q != al)
		goto f
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bR == p&255 {
		q = R
		r = Q
		goto b
	}
	am = 3
	S = g - am
	an = 0
	T = d + am
	if base.B2i32(T&am == an)|base.B2i32(S == an) != 0 {
		i = T
		j = S
		B = base.B2i32(S != an)
		goto f
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bS == p&255 {
		q = T
		r = S
		goto b
	}
	aR = 4
	aS = g - aR
	i = d + aR
	j = aS
	B = base.B2i32(aS != 0)
	goto f
R:
	q = d
	r = g
	goto b
M:
	U = i
	ao = j
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	aU = bU ^ aT*16843009
	aV = -2139062144
	if (16843008-aU|aU)&aV != aV {
		q = U
		r = ao
		goto b
	}
	aW = 4
	aX = U + aW
	ap = ao - aW
	if 3 < uint32(ap) {
		U = aX
		ao = ap
		goto S
	}
	aY = aX
	aq = ap
	goto N
P:
	a2 = V
	goto Q
I:
	a4 = e - 2
	a5 = ar - e
	a6 = 1
	a7 = e - a6
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(A+a7))))
	f = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a5) < uint32(f) {
		goto e
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	h = a5 + a6 - f
	W = 0
	if base.B2i32(f&3 == W)|base.B2i32(h == W) == W {
		goto U
	}
	k = f
	l = h
	C = base.B2i32(h != W)
g:
	if C == 0 {
		goto o
	}
	bc = s & 255
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(bc == b1)|base.B2i32(uint32(l) < 4) == 0 {
		goto V
	}
	bh = k
	ay = l
W:
	if ay == 0 {
		goto o
	}
	t = bh
	u = ay
c:
	ae = t
	bi = u
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if s&255 == b3 {
		goto Y
	}
	bj = 1
	bk = bi - bj
	if bk != 0 {
		ae = ae + bj
		bi = bk
		goto X
	}
o:
	v = 0
Z:
	if v == 0 {
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(v+a7))))
	if b4 == bW {
		goto aa
	}
ab:
	f = v + 1
	goto T
U:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bX == s&255 {
		goto ac
	}
	a8 = 1
	X = h - a8
	as = 0
	Y = f + a8
	if base.B2i32(Y&3 == as)|base.B2i32(X == as) != 0 {
		k = Y
		l = X
		C = base.B2i32(X != as)
		goto g
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bY == s&255 {
		t = Y
		u = X
		goto c
	}
	a9 = 2
	Z = h - a9
	at = 0
	aa = f + a9
	if base.B2i32(aa&3 == at)|base.B2i32(Z == at) != 0 {
		k = aa
		l = Z
		C = base.B2i32(Z != at)
		goto g
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bZ == s&255 {
		t = aa
		u = Z
		goto c
	}
	au = 3
	ab = h - au
	av = 0
	ac = f + au
	if base.B2i32(ac&au == av)|base.B2i32(ab == av) != 0 {
		k = ac
		l = ab
		C = base.B2i32(ab != av)
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if b0 == s&255 {
		t = ac
		u = ab
		goto c
	}
	ba = 4
	bb = h - ba
	k = f + ba
	l = bb
	C = base.B2i32(bb != 0)
	goto g
ac:
	t = f
	u = h
	goto c
V:
	ad = k
	aw = l
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	bd = b2 ^ bc*16843009
	be = -2139062144
	if (16843008-bd|bd)&be != be {
		t = ad
		u = aw
		goto c
	}
	bf = 4
	bg = ad + bf
	ax = aw - bf
	if 3 < uint32(ax) {
		ad = bg
		aw = ax
		goto ad
	}
	bh = bg
	ay = ax
	goto W
Y:
	v = ae
	goto Z
aa:
	az = 0
	if a4 == az {
		aD = az
		goto p
	}
	aA = x + 17
	aB = v + 1
	bl = a4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bm == bn {
		goto af
	}
	aD = bm - bn
p:
	if aD == 0 {
		aG = v
		goto j
	}
	goto ab
af:
	aC = 1
	bo = bl - aC
	if bo != 0 {
		aA = aA + aC
		aB = aB + aC
		bl = bo
		goto ae
	}
	aD = az
	goto p
ag:
	aF = br
	goto m
q:
	m.G0 = D + 1024
	goto ag
k:
	br = 0
	goto q
K:
	ag = e
	aE = A
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 0 {
		goto ai
	}
	bq = ar - e
	n = d
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bq) < uint32(n) {
		goto k
	}
	E = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == E {
		br = n
		goto q
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(A+E))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
	if b7 == b8 {
		E = E + 1
		goto ak
	}
	if n == bq {
		goto k
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(n+e))))
	ca = *(*int32)(unsafe.Add(a, uint32(D+b9<<2)))
	n = n + ca
	goto aj
ai:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*int32)(unsafe.Add(a, uint32(D+b6<<2))) = ag
	bp = 1
	ag = ag - bp
	aE = aE + bp
	goto ah
w:
	m.StepsLeft = b - 1
	Fn4647(m, aH)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, f, I, J, K, L, N, O, P, Q, R, S, T, c, h int32
	var i, k, q, U, V, W, r, s, j, t, l, u, X, n, v, Y int32
	var w, Z, e, x, aa, ab, ac, ad, y, ae, z, A, af, ag, ah, ai int32
	var o, aj, ak, p, g, al, am, an, B, ao, C, ap, aq, D, ar, E int32
	var as, at, F, au, G, av, aw int32
	_, _ = af, ah
	d = 0
	H = m.G0
	f = H - 16
	m.G0 = f
	if base.B2i32(l2 == d)|base.B2i32(l3 == d) == d {
		goto j
	}
	if l1 == 0 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if J&64 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
f:
	if l3 == 0 {
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if L&64 != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = N + 1
g:
	if l5 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aj = Fn1649(m, l2, l1, l4, l3, l6, l0, l8)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = aj
l:
	if l7 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l7)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if al != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4648(m, g+8)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
h:
	if l1 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B&64 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = ao - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	if C == 0 {
		goto n
	}
	if B&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, l1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	if l3 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if D&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = ar - 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	if E == 0 {
		goto o
	}
	if D&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, l3)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	if l5 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if F&64 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l5)))
	G = au - 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
	if G == 0 {
		goto p
	}
	if F&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, l5)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn678(m, 2, 8526159, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if O&64 == 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Q = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	S = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	T = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	c = T
	h = d
	i = d
	k = S
	q = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		p = i
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if U&4 != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = W
	s = h
	j = V
	t = c + 24
u:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 0 {
		o = i
		goto i
	}
	if l == 10 {
		goto v
	}
	n = c
	v = l
w:
	if v&255 == 6 {
		goto x
	}
	m.StepsLeft = b - 1
	w = Fn4671(m, n)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = w
	x = w
y:
	m.StepsLeft = b - 1
	aa = Fn1649(m, l2, l1, l4, l3, x, f, l8)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	z = aa + i
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	ah = Fn4550(m, A, r, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = z
i:
	c = t
	h = s
	i = o
	k = k - 1
	q = j
	goto s
q:
	P = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = P + 1
	goto r
t:
	r = h
	s = h + 1
	j = q
	t = c + 16
	goto u
v:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	n = u + 8
	v = X
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	e = 0
	x = Y
	goto y
z:
	m.StepsLeft = b - 1
	af = Fn4539(m, A, j, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = z
	goto i
m:
	m.StepsLeft = b - 1
	Fn774(m, g, p)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto h
n:
	m.StepsLeft = b - 1
	Fn4646(m, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = b - 1
	Fn4646(m, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = b - 1
	Fn4646(m, l5)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1666(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ar, d, L, v, as, w, at, au, N, O, av, g, x, aw, ax int32
	var P, ay, az, y, aA, aB, Q, R, aC, z, A, B, C, aD, aE, S int32
	var aF, aG, T, U, e, i, D, E, aH, aI, aJ, aK, aL, o, c, aM int32
	var p, V, W, h, X, F, j, aN, q, Y, k, Z, aa, r, aO, G int32
	var aP, ab, f, s, ac, H, ad, I, l, aQ, t, ae, n, af, ag, u int32
	var aR, J, aS, ah, aT, ai, aj, ak, al, am, an, ao, ap, aq, aU int32
	K = 0
	ar = m.G0
	d = ar - 16
	m.G0 = d
	L = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-5) <= 4294967292 {
		goto i
	}
	w = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 6 {
		goto j
	}
	N = 1
	m.StepsLeft = b - 1
	O = Fn689(m, w, N)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if O == 0 {
		ai = w
		aj = N
		goto d
	}
	g = O
k:
	x = l0 - -64
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw == 4 {
		goto l
	}
	P = 2
	m.StepsLeft = b - 1
	ay = Fn696(m, x, d+12, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		T = x
		U = P
		goto m
	}
n:
	if v == 2 {
		goto o
	}
	y = l0 + 80
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aA == 6 {
		goto p
	}
	Q = 3
	m.StepsLeft = b - 1
	R = Fn689(m, y, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if R == 0 {
		ai = y
		aj = Q
		goto d
	}
	z = R
q:
	A = z + 16
	B = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if v != 4 {
		e = B
		i = A
		goto c
	}
	C = l0 + 96
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aD == 4 {
		goto r
	}
	S = 4
	m.StepsLeft = b - 1
	aF = Fn696(m, C, d+8, S)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		e = B
		i = A
		goto c
	}
	T = C
	U = S
m:
	ak = T
	al = U
	am = 0
s:
	an = am
	ao = ak
	ap = 9
	aq = al
t:
	m.StepsLeft = b - 1
	Fn672(m, ap, aq, 0, an, ao)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		an = 0
		ao = K
		ap = L
		aq = K
		goto t
	}
a:
	m.StepsLeft = b
	return
d:
	ak = ai
	al = aj
	am = 4
	goto s
j:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	g = au
	goto k
c:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= D {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aH&64 != 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
l:
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax
	goto n
o:
	e = 1
	i = 8724185
	goto c
p:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aB
	goto q
r:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	e = B
	i = A
	goto c
x:
	if e == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 <= uint32(aK) {
		goto z
	}
	o = D - E
	m.StepsLeft = b - 1
	c = Fn4992(m, 1, E, o&-8+24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = 0
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch V {
	case 0:
		h = o
		X = V
		goto e
	case 1:
		goto A
	case 2:
		goto B
	default:
		f = p
		s = p
	}
f:
	ac = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H != 0 {
		goto C
	}
D:
	ad = s + H
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	if f != 0 {
		goto E
	}
	ah = ad
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+ah))) = uint8(aT)
	goto b
u:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(E) < uint32(D) {
		goto x
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
y:
	m.StepsLeft = b - 1
	Fn684(m, 3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn679(m, 4, 8638115, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
e:
	if h != 0 {
		goto G
	}
	ab = p
H:
	f = X
	s = ab
	goto f
B:
	W = int32(uint32(o) >> 1)
	h = W
	X = o - W
	goto e
A:
	f = o
	s = p
	goto f
G:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = c + F + 16
	if e == 1 {
		goto I
	}
	if uint32(e) < uint32(h) {
		goto J
	}
	q = h
K:
	if q != 0 {
		goto L
	}
M:
	Y = h + j
	k = q + j
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(Y) {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = aO
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + G
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = aP
	goto H
I:
	if h == 0 {
		G = F
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	base.MemoryFill(m, j, aN, h)
	G = F
	goto g
J:
	q = e
	goto K
L:
	base.MemoryCopy(m, j, i, q)
	goto M
O:
	Z = k - j
	aa = Y - k
	if Z < aa {
		goto P
	}
	r = aa
Q:
	if r != 0 {
		goto R
	}
S:
	k = k + r
	goto N
P:
	r = Z
	goto Q
R:
	base.MemoryCopy(m, k, j, r)
	goto S
C:
	base.MemoryCopy(m, ac+s, g+16, H)
	goto D
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = c + I + 16
	if e == 1 {
		goto T
	}
	if uint32(e) < uint32(f) {
		goto U
	}
	t = f
V:
	if t != 0 {
		goto W
	}
X:
	ae = f + l
	n = t + l
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(ae) {
		goto Z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = aR
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + J
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = aS
	goto F
T:
	if f == 0 {
		J = I
		goto h
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	base.MemoryFill(m, l, aQ, f)
	J = I
	goto h
U:
	t = e
	goto V
W:
	base.MemoryCopy(m, l, i, t)
	goto X
Z:
	af = n - l
	ag = ae - n
	if af < ag {
		goto aa
	}
	u = ag
ab:
	if u != 0 {
		goto ac
	}
ad:
	n = n + u
	goto Y
aa:
	u = af
	goto ab
ac:
	base.MemoryCopy(m, n, l, u)
	goto ad
}
func Fn1675(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, av, d, s, aw, t, ax, ay, L, N, az, u, v, aA, aB, O int32
	var P, aC, n, w, aD, aE, Q, aF, aG, x, R, aH, aI, S, T, U int32
	var aJ, aK, V, aL, W, X, Y, aM, o, y, aN, z, Z, p, A, aa int32
	var ab, B, h, aO, ac, ad, ae, c, af, q, e, r, f, C, ag, ah int32
	var D, ai, aj, ak, al, am, E, an, F, G, H, I, aP, aQ, ao, ap int32
	var J, aq, ar, as, K, at, au, i, j, k, l, aR int32
	g = 0
	av = m.G0
	d = av - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-6) <= 4294967292 {
		goto j
	}
	t = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax == 6 {
		goto k
	}
	L = 1
	m.StepsLeft = b - 1
	N = Fn689(m, t, L)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if N == 0 {
		at = t
		au = L
		goto e
	}
	u = N
l:
	v = l0 - -64
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aA == 6 {
		goto m
	}
	O = 2
	m.StepsLeft = b - 1
	P = Fn689(m, v, O)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if P == 0 {
		at = v
		au = O
		goto e
	}
	n = P
n:
	w = l0 + 80
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aD == 4 {
		goto o
	}
	Q = 3
	m.StepsLeft = b - 1
	aF = Fn696(m, w, d+12, Q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto f
	}
	i = w
	j = Q
	k = g
	l = 9
c:
	m.StepsLeft = b - 1
	Fn672(m, l, j, 0, k, i)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn671(m, 3, 5)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		i = g
		j = g
		k = g
		l = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	i = at
	j = au
	k = 4
	l = 9
	goto c
k:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ay
	goto l
m:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	n = aB
	goto n
f:
	if s == 3 {
		goto p
	}
	x = l0 + 96
	R = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aH - R {
	case 0:
		S = g
		T = R
		goto g
	default:
	case 3:
		goto q
	}
	U = 4
	m.StepsLeft = b - 1
	aJ = Fn696(m, x, d+8, U)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto r
	}
	V = 0
s:
	if s != 5 {
		o = 0
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aL - 2 {
	case 0:
		goto t
	case 1:
		o = 1
		goto d
	default:
	}
	W = 5
	X = l0 + 112
	m.StepsLeft = b - 1
	Y = Fn693(m, X, W)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if Y != 2 {
		goto u
	}
	i = X
	j = W
	k = 2
	l = 9
	goto c
o:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aE
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(u)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A < 0 {
		goto v
	}
	h = A
w:
	if uint32(p) < uint32(h) {
		goto x
	}
	if z == 0 {
		goto y
	}
	c = z
z:
	af = 16
	q = n + af
	e = p - h
	r = h + u + af
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Z == 0 {
		goto A
	}
	if r == q {
		goto B
	}
	if uint32(e) < uint32(f) {
		goto C
	}
	E = f
D:
	if uint32(c) < uint32(E) {
		goto E
	}
	an = E
F:
	F = r
	G = q
	H = an
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto H
	}
	I = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[19]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[19]))))
	if ao == ap {
		F = F + I
		G = G + I
		H = H - I
		goto G
	}
	K = ao - ap
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto b
p:
	z = 0
	Z = g
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	V = T
	goto s
q:
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	S = aI
	T = 0
	goto g
r:
	i = x
	j = U
	k = 1
	l = 9
	goto c
d:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V|base.B2i32(0 < y) != 0 {
		z = y
		Z = o
		goto h
	}
	if y == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn679(m, 4, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
u:
	o = base.B2i32(Y != 0)
	goto d
t:
	o = 0
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
v:
	aa = A + p
	ab = 0
	if ab < aa {
		goto J
	}
	B = ab
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	h = B
	goto w
J:
	B = aa
	goto K
x:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8691262, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
y:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ad = p - h
	if uint32(ad) < uint32(ac) {
		goto L
	}
	ae = ad
M:
	c = ae
	goto z
L:
	ae = ac
	goto M
A:
	if r == q {
		goto N
	}
	if uint32(e) < uint32(f) {
		goto O
	}
	C = f
P:
	if uint32(c) < uint32(C) {
		goto Q
	}
	ag = C
R:
	m.StepsLeft = b - 1
	ah = Fn10583(m, r, q, ag)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto S
	}
	if uint32(c) < uint32(f) {
		goto T
	}
	D = f
U:
	if uint32(e) < uint32(D) {
		goto V
	}
	ai = 1
W:
	if uint32(c) < uint32(e) {
		goto X
	}
	aj = e
Y:
	if aj != D {
		goto Z
	}
	ak = 0
aa:
	al = ak
ab:
	am = al
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	goto b
N:
	am = 0
	goto ac
O:
	C = e
	goto P
Q:
	ag = c
	goto R
S:
	al = ah
	goto ab
T:
	D = c
	goto U
V:
	ai = -1
	goto W
X:
	aj = c
	goto Y
Z:
	ak = ai
	goto aa
B:
	K = 0
	goto i
C:
	E = e
	goto D
E:
	an = c
	goto F
H:
	if uint32(c) < uint32(f) {
		goto ad
	}
	J = f
ae:
	if uint32(e) < uint32(J) {
		goto af
	}
	aq = 1
ag:
	if uint32(c) < uint32(e) {
		goto ah
	}
	ar = e
ai:
	if ar != J {
		goto aj
	}
	as = 0
ak:
	K = as
	goto i
ad:
	J = c
	goto ae
af:
	aq = -1
	goto ag
ah:
	ar = c
	goto ai
aj:
	as = aq
	goto ak
}
func Fn1796(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, K, c, L, q, N, j, O, P, r, Q, R, k, S, s, t int32
	var T, U, V, d, l, u, W, g, e, X, v, Y, Z, aa, n, w int32
	var x, ab, ac, ad, y, ae, af, z, ag, ah, h, o, i, A, ai, aj int32
	var f, ak, al, am, an, ao, B, ap, aq, ar, C, as, at, au, av, D int32
	var aw, ax, ay, az, E, F, G, H, I, J, aA int32
	var aB int64
	_, _ = at, ax
	p = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 3 {
		goto e
	}
	j = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 4 {
		goto f
	}
	r = 1
	m.StepsLeft = b - 1
	Q = Fn696(m, j, c+12, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		E = j
		F = r
		goto c
	}
g:
	k = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto h
	}
	t = 2
	m.StepsLeft = b - 1
	T = Fn696(m, k, c+8, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		E = k
		F = t
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = V
i:
	if 0 < d {
		goto j
	}
	if d == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680064, 0)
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
d:
	J = 0
	m.StepsLeft = b - 1
	Fn672(m, I, H, J, J, G)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
e:
	q = 3
	m.StepsLeft = b - 1
	Fn671(m, q, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		G = p
		H = p
		I = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	G = E
	H = F
	I = 9
	goto d
f:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	d = s
	goto i
l:
	m.StepsLeft = b - 1
	f = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	al = Fn4513(m, f, 0, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if ao != 0 {
		goto o
	}
	C = f
p:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	at = Fn4550(m, C, as, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = av - 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	if D == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ax = Fn4552(m, aw, g)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az + 1
	goto q
j:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -2147483648-d < l {
		goto r
	}
	g = l0 + 80
	if uint32(d) <= uint32(l) {
		goto l
	}
	m.StepsLeft = b - 1
	e = Fn4509(m, d+l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto s
	}
	v = 1
	m.StepsLeft = b - 1
	Y = Fn4513(m, e, v, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = n + w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = x
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if ad != 0 {
		goto u
	}
	z = w
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	h = ah
	o = z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto x
	}
	i = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A - 1
	if A == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ai
	*(*int64)(unsafe.Add(a, uint32(i))) = aB
	i = i + 16
	goto y
r:
	u = 0
	m.StepsLeft = b - 1
	Fn4470(m, u, 8594365, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
t:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ae + n
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = af
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	h = h + 16
	o = o - 1
	goto w
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
n:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = ap + aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = ar
	goto p
}
func Fn1804(m *base.Module, l0 int32, l1 int32) {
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
	Fn4558(m, u, W)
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
	Fn672(m, A, C, 0, z, B)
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
	Fn671(m, F, F)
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
	K = Fn4533(m, e)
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
	Fn4557(m, R, P)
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
	Fn4974(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn2045(m *base.Module, l0 int32, l1 int32) {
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
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	A = p << (uint(b) % 32) & c
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	B = r << (uint(b) % 32) & c
	ah = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	C = t << (uint(b) % 32) & c
	ai = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[23])))
	D = v << (uint(b) % 32) & c
	aj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	E = w << (uint(b) % 32) & c
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	F = x << (uint(b) % 32) & c
	al = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[26])))
	G = y << (uint(b) % 32) & c
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	H = af | (ag | (ah | (ai | (aj | (ak | (al | am))))))
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28])))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[29])))
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31])))
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[33])))
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	au = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35])))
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
		av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))))
		i = J + av
		L = 28 - i
		j = int32(int64(int32(uint32(I)>>(uint(L)%32))) | int64(I<<(uint(i)%32)))
		N = 12
		d = 508
		O = int32(uint32(j)>>(uint(N)%32)) & d
		aw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[37])))
		P = 19
		Q = int32(uint32(j)>>(uint(P)%32)) & d
		ax = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[38])))
		R = 5
		S = int32(uint32(j)>>(uint(R)%32)) & d
		ay = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[39])))
		T = 127
		U = 2
		V = j & T << (uint(U) % 32)
		az = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
		k = int32(int64(H<<(uint(i)%32)) | int64(int32(uint32(H)>>(uint(L)%32))))
		W = int32(uint32(k)>>(uint(P)%32)) & d
		aA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41])))
		X = int32(uint32(k)>>(uint(N)%32)) & d
		aB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[42])))
		Y = int32(uint32(k)>>(uint(R)%32)) & d
		aC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
		Z = k & T << (uint(U) % 32)
		aD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[44])))
		aa = aw | ax | ay | az | aA | aB | aC | aD
		*(*int32)(unsafe.Add(a, uint32(g+K))) = aa
		*(*int32)(unsafe.Add(a, uint32(h+K))) = aa
		aE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[45])))
		aF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[46])))
		aG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[47])))
		aH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[48])))
		aI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[49])))
		aJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[50])))
		aK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[51])))
		aL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[52])))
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
func Fn2055(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
					ak = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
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
func Fn2078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, e, E, ac, F, k, l, g, G, ad, ae, H, I, af, J, n int32
	var o, p, K, ag, L, q, r, s, N, ah, O, t, h, i, c, ai int32
	var aj, ak, al, am, an, ao, ap, P, u, v, Q, R, S, w, T, x int32
	var U, y, V, aq, ar, W, X, as, Y, z, A, d, Z, at, B, C int32
	var D, aa, au, av, j, aw, ax, ay, az, aA, aB, aC, aD, f int32
	ab = m.G0
	e = ab - 16
	m.G0 = e
	if uint32(l2) < 8 {
		goto d
	}
	m.StepsLeft = b - 1
	E = Fn2082(m, l1, 8, e+12)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	if E != 0 {
		f = E
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = F
	l = 4
	g = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	ae = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ae
	H = 8
	switch g {
	case 0:
		goto j
	case 1:
		goto k
	default:
		h = H
		i = g
	}
l:
	if base.B2i32(uint32(l2) < uint32(i))|base.B2i32(uint32(i) < uint32(h)) != 0 {
		goto d
	}
	c = l4 + 4
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai == 1635018093 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj == 1836345712 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 1634562153 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al == 1701868393 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 1769498992 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an == 1717924457 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao == 1131967841 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != 1718511977 {
		goto m
	}
b:
	y = h | 4
	V = 1
n:
	if uint32(i) < uint32(y) {
		f = 4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = i - y
	if l0 == 0 {
		goto o
	}
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = ar + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = W
	if 4095 < uint32(W) {
		goto f
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 0
	if V == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn2082(m, l1, 4, e+12)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	if X != 0 {
		f = X
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = Y
	A = 1
	d = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = d
	B = Y + 1
	C = 3
	D = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = D
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if d|base.B2i32(av != 1635018093) == 0 {
		goto a
	}
	j = base.B2i32(uint32(d) < 2)
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if j&base.B2i32(aw == 1836345712) != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(ax == 1634562153)&j != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(ay != 1701868393)|d == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(az != 1769498992)|d == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(aA == 1717924457)&j != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(aB != 1131967841)|d == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(aC == 1718511977)&j != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(aD == 1701211753)&base.B2i32(d&-2 == 2) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1885956979
a:
	f = 0
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
d:
	f = 4
	goto c
e:
	m.StepsLeft = b
	return 0
i:
	G = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	k = k + G
	l = l - G
	g = ad | g<<8
	goto h
f:
	f = 3
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	h = O
	i = t
	goto l
j:
	if l0 != 0 {
		goto d
	}
	O = H
	t = l2
	goto g
k:
	if uint32(l2) < 16 {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn2082(m, l1, 8, e+12)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	if I != 0 {
		f = I
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = J
	o = 4
	p = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto w
	}
	if p != 0 {
		goto f
	}
	L = 4
	q = J + L
	r = L
	s = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto y
	}
	O = 16
	t = s
	goto g
w:
	K = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	n = n + K
	o = o - K
	p = ag | p<<8
	goto v
y:
	N = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	q = q + N
	r = r - N
	s = ah | s<<8
	goto x
m:
	P = 4
	u = c
	v = 8561643
	Q = P
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if R == S {
		goto A
	}
	x = R - S
B:
	if x != 0 {
		goto C
	}
	U = h | P
D:
	y = U
	V = base.B2i32(x == 0)
	goto n
A:
	w = 1
	T = Q - w
	if T != 0 {
		u = u + w
		v = v + w
		Q = T
		goto z
	}
	x = 0
	goto B
C:
	U = h
	goto D
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 1887007846 {
		goto q
	}
	goto p
s:
	Z = 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	z = z + Z
	A = A - Z
	d = at | d<<8
	goto r
u:
	aa = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	B = B + aa
	C = C - aa
	D = au | D<<8
	goto t
}
func Fn2162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, n, f, d, z, A, B, C, D, E, F, G, o, H, p int32
	var j, I, J, K, L, q, N, O, P, r, s, g, Q, R, S, t int32
	var T, U, u, h, k, v, V, e, W, l, X, Y, Z, aa, ab, ac int32
	var w, ad, ae, af, ag, x, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, i, as int32
	var at, au int64
	y = m.G0
	c = y - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = n | 128
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(A)
	at = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = at
	B = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	D = Fn3207(m, C, d, c - -64, 1, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if p == 0 {
		goto c
	}
	j = -1
	if D == j {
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
	N = Fn4667(m, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4647(m, q)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = j
b:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = as&-129 | n&128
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
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 16
	m.StepsLeft = b - 1
	Fn3058(m, l0, 0, 2, 1, 39, 8719136, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g - l2
	t = 0
	m.StepsLeft = b - 1
	Fn3058(m, l0, t, 2, t, 77, 8404644, c+32)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+64))
	u = U
	h = l2
j:
	if h == 0 {
		k = h
		goto f
	}
	base.MemoryCopy(m, l1, u+16, h)
	k = h
f:
	v = c - -64
	m.StepsLeft = b - 1
	Fn4647(m, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(l)
	au = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = au
	X = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Z = Fn3207(m, Y, e, v, l, l)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ab&64 != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	w = ac - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	if Z == -1 {
		goto k
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ak == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	an = Fn4685(m, c - -64)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4647(m, c - -64)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = k
	goto b
i:
	u = s
	h = g
	goto j
k:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	x = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag + x
	m.StepsLeft = b - 1
	Fn3058(m, l0, 0, 2, 1, 39, 8640150, c+x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	aj = ai | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aj)
	goto c
l:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	am = al | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(am)
	goto c
m:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	aq = ap | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aq)
	goto n
}
func Fn2168(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, D, E, F, G, q, d, H, I, J, K, r, e, L, N, O int32
	var P, s, f, Q, R, S, T, t, g, U, V, W, X, u, h, Y int32
	var Z, aa, ab, v, i, ac, ad, ae, af, w, j, ag, ah, ai, aj, x int32
	var k, ak, al, am, an, y, l, ao, ap, aq, ar, z, n, as, at, au int32
	var av, A, o, aw, ax, ay, az, B, p, aA, aB, aC, aD, C int32
	base.MemoryFill(m, l1, int32(0), int32(144))
	m.StepsLeft = b - 1
	c = Fn4501(m, l0, 8401530, 3)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	d = Fn4501(m, l0, 8481847, 3)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	e = Fn4501(m, l0, 8563585, 4)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	f = Fn4501(m, l0, 8514462, 5)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	g = Fn4501(m, l0, 8575442, 3)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	h = Fn4501(m, l0, 8576199, 3)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	i = Fn4501(m, l0, 8401529, 4)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	j = Fn4501(m, l0, 8532417, 4)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	k = Fn4501(m, l0, 8551367, 5)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	l = Fn4501(m, l0, 8551203, 5)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	n = Fn4501(m, l0, 8551357, 5)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	o = Fn4501(m, l0, 8532199, 7)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	p = Fn4501(m, l0, 8444601, 6)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D == 4 {
		goto B
	}
	m.StepsLeft = b - 1
	F = Fn4660(m, c, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = F
C:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_s(q)
	goto c
B:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	q = E
	goto C
a:
	m.StepsLeft = b
	return
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 4 {
		goto D
	}
	m.StepsLeft = b - 1
	J = Fn4660(m, d, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = J
E:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_s(r)
	goto e
D:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	r = I
	goto E
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L == 4 {
		goto F
	}
	m.StepsLeft = b - 1
	O = Fn4660(m, e, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = O
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = s
	goto g
F:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	s = N
	goto G
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Q == 4 {
		goto H
	}
	m.StepsLeft = b - 1
	S = Fn4660(m, f, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = S
I:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = base.I64_extend_i32_s(t)
	goto i
H:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	t = R
	goto I
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if U == 4 {
		goto J
	}
	m.StepsLeft = b - 1
	W = Fn4660(m, g, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = W
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = u
	goto k
J:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	u = V
	goto K
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Y == 4 {
		goto L
	}
	m.StepsLeft = b - 1
	aa = Fn4660(m, h, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = aa
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = v
	goto m
L:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	v = Z
	goto M
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ac == 4 {
		goto N
	}
	m.StepsLeft = b - 1
	ae = Fn4660(m, i, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = ae
O:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = base.I64_extend_i32_s(w)
	goto o
N:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	w = ad
	goto O
p:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ag == 4 {
		goto P
	}
	m.StepsLeft = b - 1
	ai = Fn4660(m, j, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = ai
Q:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = base.I64_extend_i32_s(x)
	goto q
P:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	x = ah
	goto Q
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ak == 4 {
		goto R
	}
	m.StepsLeft = b - 1
	am = Fn4660(m, k, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = am
S:
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = base.I64_extend_i32_s(y)
	goto s
R:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	y = al
	goto S
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ao == 4 {
		goto T
	}
	m.StepsLeft = b - 1
	aq = Fn4660(m, l, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = aq
U:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = base.I64_extend_i32_s(z)
	goto u
T:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	z = ap
	goto U
v:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if as == 4 {
		goto V
	}
	m.StepsLeft = b - 1
	au = Fn4660(m, n, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = au
W:
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = base.I64_extend_i32_s(A)
	goto w
V:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	A = at
	goto W
x:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aw == 4 {
		goto X
	}
	m.StepsLeft = b - 1
	ay = Fn4660(m, o, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	B = ay
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = B
	goto y
X:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	B = ax
	goto Y
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aA == 4 {
		goto Z
	}
	m.StepsLeft = b - 1
	aC = Fn4660(m, p, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	C = aC
aa:
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = base.I64_extend_i32_s(C)
	goto A
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	C = aB
	goto aa
}
func Fn2182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, k, l, u, v, n, w, x, y, z, e, f, A, o, B int32
	var C, D, E, F, G, g, h, H, p, I, d, J, K, L, N, O int32
	var P, Q, q, R, S, T, U, V, W, r, X, s, i, Y, j int32
	var Z, aa int64
	t = m.G0
	c = t - 112
	m.G0 = c
	if 6 < uint32(l2) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = int32(1) << (uint(l2) % 32)
	if l&104 != 0 {
		goto g
	}
	if l&20 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn10596(m, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = f + 16
	if e != 0 {
		goto i
	}
j:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
b:
	m.StepsLeft = b - 1
	Fn2174(m, k, l4, c+32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if F == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	g = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	p = h + 16
	if g != 0 {
		goto l
	}
m:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(K)
	Z = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(d)+23)) = aa
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	N = Fn3207(m, L, d, c+96, 3, c+48)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	q = Q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4647(m, c+80)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+48)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if N == -1 {
		goto n
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if s&254 != 2 {
		i = 0
		goto e
	}
	i = base.B2i32(s == 3)
e:
	m.StepsLeft = b - 1
	Fn4647(m, c+96)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = i
f:
	m.G0 = c + 112
	m.StepsLeft = b
	return j
g:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 4
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = D
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, 8, 2, 1, 35, 8609205, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	goto f
h:
	if l2 != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	u = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = u
	if l3 == 0 {
		goto b
	}
	n = c + 80
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = b - 1
	Fn729(m, n, 0, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn729(m, n, 1, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
i:
	base.MemoryCopy(m, o, l3, e)
	goto j
k:
	m.StepsLeft = b - 1
	Fn4647(m, c+80)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	goto f
l:
	base.MemoryCopy(m, p, l1, g)
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	r = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W + r
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, 8, 2, 1, 39, 8719172, c+r)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = 0
	goto e
}
func Fn2628(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, b, l, N, e, f, d, n, o, p, O, P, Q, g, q, r int32
	var s, R, t, S, T, u, U, v, w, x, y, V, W, X, h, z int32
	var A, B, Y, C, Z, aa, D, ab, i, E, ac, ad, ae, j, F, G int32
	var H, af, I, ag, ah, J, ai, k, aj, K int32
	_, _, _ = P, W, ad
	L = m.G0
	b = L - 80
	m.G0 = b
	l = l0 + 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	f = l
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) < uint32(l+N) {
		goto e
	}
	if e != 0 {
		K = 0
		goto f
	}
	m.StepsLeft = c - 1
	E = Fn4505(m)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	m.StepsLeft = c - 1
	ad = Fn2629(m, E, 21, 8762000, b+60)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8551843
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j != 0 {
		goto g
	}
	F = 8762000
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	if j != 0 {
		goto i
	}
	G = 8762000
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	if j != 0 {
		goto k
	}
	H = 8762000
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	af = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = c - 1
	I = Fn527(m, af, 0, 8454355, b+32)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(I)+16))
	J = b - -64
	m.StepsLeft = c - 1
	Fn785(m, ah, I, 8438180, 6, J)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = J
c:
	m.StepsLeft = c - 1
	Fn4647(m, k)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	K = -1
f:
	m.G0 = b + 80
	m.StepsLeft = c
	return K
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto m
	}
	n = 0
n:
	if n != 0 {
		i = e
		goto b
	}
	o = d & 223
	if e == 0 {
		goto o
	}
	v = 1
	w = 255
	if base.B2i32(245 < uint32((d-58)&w))|base.B2i32(229 < uint32((o-91)&w)) != 0 {
		i = v
		goto b
	}
	x = d - 43
	if base.B2i32(uint32(x) <= 3)&base.B2i32(x != 1) != 0 {
		i = v
		goto b
	}
	m.StepsLeft = c - 1
	y = Fn4505(m)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	m.StepsLeft = c - 1
	W = Fn2629(m, y, 21, 8762000, b+60)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8551843
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h != 0 {
		goto p
	}
	z = 8762000
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if h != 0 {
		goto r
	}
	A = 8762000
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	if h != 0 {
		goto t
	}
	B = 8762000
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = c - 1
	C = Fn527(m, Y, 0, 8454355, b)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = b - -64
	m.StepsLeft = c - 1
	Fn785(m, aa, C, 8438180, 6, D)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = D
	goto c
b:
	e = i
	f = f + 1
	goto d
m:
	n = base.B2i32(uint32(d) <= 13)
	goto n
o:
	if uint32((o-65)&255) < 26 {
		i = 1
		goto b
	}
	m.StepsLeft = c - 1
	p = Fn4505(m)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	m.StepsLeft = c - 1
	P = Fn2629(m, p, 21, 8762000, b+60)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8551843
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g != 0 {
		goto v
	}
	q = 8762000
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if g != 0 {
		goto x
	}
	r = 8762000
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if g != 0 {
		goto z
	}
	s = 8762000
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	R = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = c - 1
	t = Fn527(m, R, 0, 8454355, b+16)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = b - -64
	m.StepsLeft = c - 1
	Fn785(m, T, t, 8438180, 6, u)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		k = u
		goto c
	}
a:
	m.StepsLeft = c
	return 0
v:
	q = 8702574
	goto w
x:
	r = g
	goto y
z:
	s = 8702443
	goto A
p:
	z = 8702574
	goto q
r:
	A = h
	goto s
t:
	B = 8702443
	goto u
g:
	F = 8702574
	goto h
i:
	G = j
	goto j
k:
	H = 8702443
	goto l
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, P, h, f, Q, z, R, A, S, T, o, U, V, r, W, B int32
	var X, C, Y, Z, aa, ab, D, ac, ad, s, ae, E, af, F, ag, ah int32
	var ai, aj, p, ak, t, al, am, an, u, ao, ap, aq, ar, g, v, w int32
	var i, G, as, at, H, au, av, j, I, q, aw, ax, ay, J, az, k int32
	var aA, x, aB, K, aC, L, aD, aE, e, l, n, y, aF, N, aG, aH int32
	var aI, O, aJ, aK, c int32
	d = 0
	P = m.G0
	h = P - 16
	m.G0 = h
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+26)))
	switch Q {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l4+ai)))
	p = aj
m:
	if f != 1 {
		g = p
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	t = ak + l1
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if al != p {
		u = p
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t+4)))
	an = *(*int32)(unsafe.Add(a, uint32(t+8)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	c = am
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
c:
	y = 0
	if e == y {
		c = y
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aF != 0 {
		goto n
	}
	switch l2 - 3 {
	case 0, 2:
		c = y
		goto a
	default:
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	if n == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if aH&2 != 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	O = aI + l1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ+l1+8))) = aK
g:
	c = e
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if w&6|base.B2i32(w == 8) == 0 {
		goto o
	}
	i = l4 + v
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if G == 6 {
		goto i
	}
	if base.B2i32(f != 8)|G == 0 {
		goto p
	}
j:
	m.StepsLeft = b - 1
	H = Fn4671(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	j = H
	I = H
q:
	m.StepsLeft = b - 1
	q = Fn4431(m, g, I, l2, h+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if j == 0 {
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ax&64 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
e:
	k = 0
	if f&6 == k {
		e = q
		l = g
		n = k
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	x = l4 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aB == 0 {
		e = q
		l = g
		n = k
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aC - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		e = q
		l = g
		n = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4646(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	e = q
	l = g
	n = k
	goto c
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	aq = Fn4431(m, u, ap, l2, h+12)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	e = aq
	l = u
	n = 1
	goto c
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = b - 1
	D = Fn3216(m, 0, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if D != 0 {
		p = D
		goto m
	}
	if f&6 == 0 {
		c = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = l4 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ae == 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	F = af - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		c = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	c = d
	goto a
l:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 1 {
		goto r
	}
s:
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	T = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	o = Fn3219(m, S, T, 512)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if o == 0 {
		goto t
	}
	if f == 1 {
		u = o
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	*(*int32)(unsafe.Add(a, uint32(aa+l1))) = o
	g = o
	goto d
r:
	R = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	A = *(*int32)(unsafe.Add(a, uint32(R+l1)))
	if A != 0 {
		g = A
		goto d
	}
	goto s
b:
	m.StepsLeft = b
	return 0
t:
	if f&6 == 0 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = l4 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if W == 0 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	C = X - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		c = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = d
	goto a
i:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	j = 0
	I = av
	goto q
o:
	if w != 1 {
		i = 0
		goto h
	}
	i = v
	goto h
p:
	m.StepsLeft = b - 1
	Fn3270(m, v, l4)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if at == 6 {
		goto i
	}
	goto j
	goto j
}
func Fn3278(m *base.Module, l0 int32) {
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
	Fn4630(m, K)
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
	Fn4930(m, h)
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
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	av = *(*int32)(unsafe.Add(a, _consts[62]))
	if uint32(av) <= uint32(n) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = n + 4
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
	Fn4630(m, s)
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
	Fn4646(m, c)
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
	Fn4630(m, A)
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
	Fn4930(m, g)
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
	Fn4646(m, d)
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
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	m.StepsLeft = b - 1
	Fn4646(m, e)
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
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
p:
	m.StepsLeft = b - 1
	Fn4565(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn3340(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn4983(m, c, 1, v, 24)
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
	Fn4930(m, c)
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
	Fn4466(m, 1, 8492072, 0)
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
	ai = Fn4694(m, l0+ah, k, F)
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
	Fn4646(m, an)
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
	g = Fn4978(m, A&-8+24)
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
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 12715888
	goto m
}
func Fn3728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, H, l, q, r, I, n, i, s, t, u, j, v, w, J, x int32
	var K, L, N, y, O, z, P, Q, g, f, R, A, S, T, U, V int32
	var d, W, X, Y, Z, aa, ab, k, ac, ad, ae, B, af, ag, C, ah int32
	var ai, aj, ak, al, am, an, h, ao, ap, aq, o, ar, D, as, E, at int32
	var au, av int32
	var c, F, p, G float64
	_, _ = ai, ao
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
	Fn3252(m)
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
	Fn4646(m, at)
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
	A = Fn4533(m, f)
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
		C = e
		goto g
	default:
	case 8:
		goto v
	}
	m.StepsLeft = b - 1
	Fn3729(m, e)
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
	Fn4470(m, y, 8434307, y)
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
	Fn4470(m, z, 8558634, z)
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
	ao = Fn4562(m, d, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn3261(m, e)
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
g:
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	ai = Fn4559(m, d, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
r:
	C = 12714048
	goto g
u:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 == 0 {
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
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	h = 1
	goto c
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	h = X
	goto c
y:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	goto z
A:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = 0
	goto h
B:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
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
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto D
i:
	ag = *(*int32)(unsafe.Add(a, _consts[63]))
	if ag == 0 {
		h = k
		goto c
	}
	goto b
	goto b
}
func Fn3791(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3488(m, h, i, l1, l0)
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
	Fn4646(m, ao)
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
	Fn4646(m, s)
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
	A = Fn4671(m, i)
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
	Fn4930(m, e)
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
	Fn3269(m, c, p, q, B)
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
	ad = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn4974(m, k)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3817(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn3488(m, k, p, l1, l0)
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
	av = Fn10583(m, n+16, j+16, O)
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
	Fn3236(m, e, 8395837)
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
	F = *(*int32)(unsafe.Add(a, _consts[64]))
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
	ag = Fn4392(m, af, r)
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
	ab = Fn3199(m)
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
	Fn3234(m, e)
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
	J = Fn4533(m, I)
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
	aG = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn4974(m, o)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, r, ai, H, aj, I, f, ak, al, am, g, an, h, ao, ap, j int32
	var aq, d, J, ar, as, k, l, at, au, s, av, K, t, u, v, L int32
	var N, O, w, P, x, aw, y, z, Q, ax, R, A, S, n, o, ay int32
	var T, az, aA, U, B, V, C, p, aB, aC, aD, W, X, aE, aF, aG int32
	var aH, aI, aJ, c, aK, aL, aM, i, Y, aN, aO, e, Z, aa, ab, aP int32
	var D, ac, aQ, q, aR, ad, aS, E, F, aT, ae, aU, aV, G, aW, af int32
	var aX, ag, aY, aZ, a0 int32
	var a1, a2 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch ai - 8 {
	case 0:
		I = r
		goto f
	default:
	case 2:
		goto n
	}
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 1
a:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if aW == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = aX - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn4646(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a0 + 28
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = Y - 1
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if ae&65280 == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aU + 1
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z&65280 == 0 {
		q = e
		goto h
	}
	if Z&255 == 10 {
		goto q
	}
	D = e
r:
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
	q = D
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(ad))) = a2
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	c = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, aG, 3, g, l0+aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != l0+aL {
		e = c
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aM != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y != 1 {
		goto p
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(c))) = a1
	m.StepsLeft = b - 1
	Fn4974(m, i)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	goto a
i:
	X = W + f
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aE != 0 {
		e = X
		goto b
	}
	goto c
f:
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = al + am
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak != an {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= h {
		W = h
		goto i
	}
	if 0 < h {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if j == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if h != -1 {
		goto t
	}
	y = j
u:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	R = *(*int32)(unsafe.Add(a, uint32(z+(Q|ax)<<2)))
	if R == -1 {
		goto j
	}
	A = R + z
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S == d {
		C = A
		goto k
	}
	n = A
	o = S
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(ay != Q) != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != az {
		goto l
	}
	m.StepsLeft = b - 1
	aA = Fn10583(m, o+16, d+16, T)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		C = n
		goto k
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == -1 {
		goto j
	}
	B = U + z
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V != d {
		n = B
		o = V
		goto v
	}
	C = B
k:
	p = C
w:
	if p == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC - p - 2
	e = p
	goto b
n:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if aj != 8 {
		goto o
	}
	I = H + 8
	goto f
s:
	if h&2 == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	W = ap
	goto i
t:
	J = -2 - h
	ar = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(ar*24) <= uint32(J) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = as + J
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == d {
		e = k
		goto b
	}
	if l == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at != au {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != av {
		goto d
	}
	K = 16
	t = 0
	if s == t {
		x = t
		goto m
	}
	u = l + K
	v = d + K
	L = s
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if N == O {
		goto y
	}
	x = N - O
m:
	if x == 0 {
		e = k
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	y = aw
	goto u
y:
	w = 1
	P = L - w
	if P != 0 {
		u = u + w
		v = v + w
		L = P
		goto x
	}
	x = t
	goto m
j:
	p = 0
	goto w
e:
	m.StepsLeft = b
	return 0
q:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = aa + 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aP == 0 {
		q = ab
		goto h
	}
	D = ab
	goto r
}
func Fn3839(m *base.Module, l0 int32, l1 int32) int32 {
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
	az = Fn10583(m, o+16, d+16, R)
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
	Fn4974(m, i)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn3896(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, c, A, X, o, B, C, Y, D, d, Z, f, aa, p int32
	var g, ab, e, E, F, ac, q, ad, ae, af, ag, ah, r, ai, s, aj int32
	var G, ak, al, am, an, ao, h, H, ap, aq, I, J, ar, t, j, u int32
	var K, as, L, v, N, k, l, at, O, au, av, P, w, Q, x, y int32
	var R, aw, ax, z, ay, az, aA, i, aB, aC, n, aD, aE, aF, aG, S int32
	var T, aH int32
	var aI int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + W
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + X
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
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	m.StepsLeft = b - 1
	z = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, R, 5, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if z == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if S == 15 {
		goto m
	}
	if S != 0 {
		T = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
o:
	if 0 < p {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(H) {
		goto p
	}
	t = h
q:
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = *(*int32)(unsafe.Add(a, uint32(u+(K|as)<<2)))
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
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(at != K) != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != au {
		goto i
	}
	m.StepsLeft = b - 1
	av = Fn10583(m, l+16, j+16, O)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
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
		goto r
	}
	x = w
h:
	y = x
s:
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto a
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3236(m, e, 8395837)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = U + V
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z != aa {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p < 16 {
		goto o
	}
	g = p + d
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab == 0 {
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
		goto w
	}
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai != 8 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if G&65280 == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if Y != 8 {
		goto d
	}
	D = C + 8
	goto e
w:
	F = *(*int32)(unsafe.Add(a, _consts[64]))
	if F == 0 {
		goto y
	}
	q = F
z:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if q == ad {
		goto A
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ae&8 == 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	m.StepsLeft = b - 1
	ah = Fn4392(m, ag, q)
	a = m.M
	b = m.StepsLeft
	r = ah
j:
	if r != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	ac = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	q = ac
	goto z
A:
	r = 1
	goto j
B:
	r = 0
	goto j
b:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn3234(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto v
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H - 1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = aq
D:
	m.StepsLeft = b - 1
	J = Fn4533(m, I)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	t = J
	goto q
C:
	I = h
	goto D
g:
	y = 0
	goto s
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto a
l:
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	m.StepsLeft = b - 1
	i = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, R, 5, f, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if c == i {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[63]))
	if aG == 0 {
		T = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
E:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aC != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if aD != 1 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(i))) = aI
	m.StepsLeft = b - 1
	Fn4974(m, n)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3941(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, d, L, k, N, c, h, O, P, t, Q, R, S, T, U, l int32
	var V, u, W, v, X, Y, n, Z, aa, ab, e, ac, ad, ae, af, ag int32
	var ah, w, ai, aj, x, ak, al, y, am, i, an, z, ao, A, ap, aq int32
	var o, ar, as, B, at, f, p, au, av, C, aw, ax, ay, q, D, j int32
	var az, E, aA, aB, F, G, H, r, aC, s, aD, aE, g, I, aF, aG int32
	var J int32
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N == 8 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3938(m, k, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if V == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aG
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if au&16 == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	C = av - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	if C == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	q = 0
	D = h
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(f)+44))
	E = j + az + 3
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aA != 1 {
		goto k
	}
	H = E
l:
	r = H << 4
	aC = *(*int32)(unsafe.Add(a, _consts[65]))
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(aC-s) < uint32(r) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = s + r
	g = s
	I = q
n:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	J = l1 + 28
	goto f
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	m.StepsLeft = b - 1
	e = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d+12, Z, n+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj&12|base.B2i32(c != x) == 0 {
		goto q
	}
	i = x
r:
	if c == i {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = an + z
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ao - z
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aq != 2 {
		f = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if o&1 != 0 {
		goto s
	}
	B = o
t:
	if B != 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3282(m, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = e
	goto c
e:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = O + P
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if h != Q {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = R
	goto c
a:
	m.StepsLeft = b
	return 0
p:
	ad = *(*int32)(unsafe.Add(a, _consts[63]))
	if ad == 0 {
		goto u
	}
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
u:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3257(m, ae, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto v
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = ak + al
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = am
	goto r
s:
	ar = *(*int32)(unsafe.Add(a, _consts[67]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+o)))
	B = as
	goto t
g:
	q = 2097928
	D = p
	goto j
h:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4369(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[63]))
	if ay != 0 {
		goto b
	}
	goto i
k:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+60))
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(F) < uint32(j) {
		goto w
	}
	G = j
x:
	H = aB + E - G
	goto l
w:
	G = F
	goto x
m:
	m.StepsLeft = b - 1
	aD = Fn3225(m, r)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = aD
	I = q | 262144
	goto n
}
func Fn3951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, x, y, ac, ad, k, ae, af, l, ag, z, ah, A, ai, aj int32
	var ak, al, d, am, n, an, B, ao, ap, o, aq, C, ar, D, as, at int32
	var E, F, au, av, aw, ax, c, ay, az, aA, aB, p, aC, G, aD, H int32
	var aE, aF, aG, q, aH, aI, I, aJ, aK, r, aL, J, aM, K, aN, aO int32
	var aP, aQ, L, N, f, aR, O, P, s, t, Q, R, aS, aT, S, g int32
	var T, h, U, aU, u, i, j, aV, V, aW, aX, W, X, Y, v, aY int32
	var w, aZ, a0, e, Z, a1, a2, a3 int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aa+ab)))
	if x == 0 {
		goto h
	}
	d = x
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if an != 6 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if F != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aw = Fn4429(m, d, E, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = aw
l:
	if c == 0 {
		goto m
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aG != 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 != 0 {
		goto n
	}
	I = q
o:
	if I != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
d:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aL == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aM - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
e:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aP&16 != 0 {
		u = d
		i = 0
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aQ != 8 {
		goto g
	}
	L = 776
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if d == f {
		goto p
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aR&1 != 0 {
		goto q
	}
	S = f
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(g == d)
	if g == d {
		h = T
		goto c
	}
	if g != 0 {
		S = g
		goto r
	}
	h = T
c:
	U = h
s:
	if U == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = aU
	i = L
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = j + aV + 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aW != 1 {
		goto t
	}
	Y = V
u:
	v = Y << 4
	aY = *(*int32)(unsafe.Add(a, _consts[65]))
	w = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(aY-w) < uint32(v) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = v + w
	e = w
	Z = i
w:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a3
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = *(*int32)(unsafe.Add(a, uint32(y)+16))
	m.StepsLeft = b - 1
	k = Fn3219(m, ac, ad, 512)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k == 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(ak+al))) = k
	d = k
	goto i
a:
	m.StepsLeft = b
	return 0
x:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ag == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
j:
	B = 0
	m.StepsLeft = b - 1
	Fn4470(m, B, 8526454, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aq == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ar - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	au = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = au
	goto l
m:
	ay = *(*int32)(unsafe.Add(a, _consts[63]))
	if ay == 0 {
		goto y
	}
z:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aC == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aD - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
y:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3257(m, d, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto z
n:
	aH = *(*int32)(unsafe.Add(a, _consts[67]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+q)))
	I = aI
	goto o
g:
	m.StepsLeft = b - 1
	Fn3258(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
p:
	u = N
	i = L
	goto f
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if O == 0 {
		goto A
	}
	P = O + 1
	s = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = P - 1
	Q = 0
	R = base.B2i32(t != Q)
	if t == Q {
		h = R
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+288))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+s)))
	if aT != d {
		P = t
		s = s + 4
		goto B
	}
	h = R
	goto c
A:
	U = 0
	goto s
t:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(W) < uint32(j) {
		goto C
	}
	X = j
D:
	Y = aX + V - X
	goto u
C:
	X = W
	goto D
v:
	m.StepsLeft = b - 1
	aZ = Fn3225(m, v)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = aZ
	Z = i | 262144
	goto w
}
func Fn3959(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, d, aa, ab, f, ac, w, ad, x, ae, af, ag, y, ah, ai, n int32
	var aj, z, ak, A, al, am, B, C, an, ao, ap, aq, c, ar, as, at int32
	var au, o, av, D, aw, E, ax, ay, az, p, aA, aB, F, aC, aD, q int32
	var aE, G, aF, H, aG, aH, aI, aJ, I, J, i, aK, K, L, r, s int32
	var N, O, aL, aM, P, j, Q, k, R, aN, aO, t, aP, S, T, aQ int32
	var aR, h, g, l, aS, U, aT, aU, V, W, X, u, aV, v, aW, aX int32
	var Y, e, aY, aZ int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn3216(m, 0, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ab
	if d == 0 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ag != 6 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if C != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ap = Fn4429(m, d, B, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = ap
j:
	if c == 0 {
		goto k
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if az != 2 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&1 != 0 {
		goto l
	}
	F = p
m:
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aE == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aF - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aI&16 == 0 {
		goto n
	}
	t = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = 1
	if uint32(S) < uint32(aP&15-S) {
		h = d
		g = t
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aQ != 8 {
		h = T
		g = t
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(T)+16))
	h = aR
	g = t
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = l + aS + 3
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aT != 1 {
		goto o
	}
	X = U
p:
	u = X << 4
	aV = *(*int32)(unsafe.Add(a, _consts[65]))
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(aV-v) < uint32(u) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = u + v
	Y = g
	e = v
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
a:
	m.StepsLeft = b
	return 0
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aZ
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ac == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ad - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
h:
	y = 0
	m.StepsLeft = b - 1
	Fn4470(m, y, 8526454, y)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aj == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ak - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	an = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = an
	goto j
k:
	ar = *(*int32)(unsafe.Add(a, _consts[63]))
	if ar == 0 {
		goto s
	}
t:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if av == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aw - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
s:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn3257(m, d, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto t
l:
	aA = *(*int32)(unsafe.Add(a, _consts[67]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+p)))
	F = aB
	goto m
n:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aJ != 8 {
		goto u
	}
	I = 776
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if d == i {
		goto v
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aK&1 != 0 {
		goto w
	}
	P = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(j == d)
	if j == d {
		k = Q
		goto d
	}
	if j != 0 {
		P = j
		goto x
	}
	k = Q
d:
	R = k
y:
	if R != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = aN
		g = I
		goto c
	}
u:
	m.StepsLeft = b - 1
	Fn3258(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
v:
	h = J
	g = I
	goto c
w:
	K = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if K == 0 {
		goto z
	}
	L = K + 1
	r = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = L - 1
	N = 0
	O = base.B2i32(s != N)
	if s == N {
		k = O
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+288))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+r)))
	if aM != d {
		L = s
		r = r + 4
		goto A
	}
	k = O
	goto d
z:
	R = 0
	goto y
o:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(V) < uint32(l) {
		goto B
	}
	W = l
C:
	X = aU + U - W
	goto p
B:
	W = V
	goto C
q:
	m.StepsLeft = b - 1
	aW = Fn3225(m, u)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Y = g | 262144
	e = aW
	goto r
}
func Fn3965(m *base.Module, l0 int32, l1 int32) int32 {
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
	aO = Fn3968(m, k, U, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	i = aO
g:
	aQ = *(*int32)(unsafe.Add(a, _consts[63]))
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
	aU = Fn3293(m, l0, r)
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
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	ao = Fn3966(m, d, g, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[63]))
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
	ag = Fn10583(m, n+16, j+16, D)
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	av = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	if aE == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	aF = Fn4686(m, c)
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
	Fn4663(m, 18)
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
	aM = Fn3967(m, k, U, l0)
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
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
func Fn3971(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Z, j, aa, e, ab, k, ac, ad, ae, y, af, z, ag, A, B int32
	var l, ah, ai, p, aj, ak, al, i, q, C, am, D, r, E, n, o int32
	var an, F, ao, ap, G, s, H, t, I, g, J, aq, u, K, ar, as int32
	var c, at, au, av, L, N, v, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, O, P, aI, aJ, aK, aL, aM, f, d, aN, w, aO, Q int32
	var aP, R, aQ, aR, aS, aT, S, aU, T, U, aV, V, aW, W, X, aX int32
	var aY int32
	var x, aZ, Y float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aa == 7 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aH == 1 {
		goto n
	}
	O = 0
o:
	P = h + O
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aI&1 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aL = Fn3968(m, j, P, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	d = aL
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aO == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aP - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4646(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
h:
	aS = *(*int32)(unsafe.Add(a, _consts[63]))
	if aS != 0 {
		goto q
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S != 18 {
		goto r
	}
	if d != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if aV != 1 {
		W = U
		goto i
	}
	X = U
t:
	m.StepsLeft = b - 1
	aX = Fn3293(m, l0, X)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	m.StepsLeft = b
	return aX
b:
	d = f ^ 1
	goto a
d:
	f = 1
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch ab - 4 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	m.StepsLeft = b - 1
	aj = Fn3966(m, e, h, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[63]))
	if al == 0 {
		g = aj
		goto e
	}
	d = 0
	goto a
e:
	J = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aq&J == 0 {
		goto w
	}
	if g == 0 {
		d = J
		goto a
	}
	c = g
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch at - 3 {
	case 0:
		goto d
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
	f = 0
	goto b
v:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(q+(C|am)<<2)))
	if D == -1 {
		goto j
	}
	r = D + q
	E = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if E == i {
		t = r
		goto k
	}
	n = r
	o = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(an != C) != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F != ao {
		goto l
	}
	m.StepsLeft = b - 1
	ap = Fn10583(m, o+16, i+16, F)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		t = n
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if G == -1 {
		goto j
	}
	s = G + q
	H = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if H != i {
		n = s
		o = H
		goto G
	}
	t = s
k:
	I = t
H:
	g = I
	goto e
u:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ac&4 != 0 {
		goto I
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = z + (ag|k)<<2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto f
	}
	l = B + z
	ah = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if k == ah {
		goto K
	}
L:
	A = l + 12
	goto J
M:
	g = p
	goto e
g:
	goto M
f:
	p = 0
	goto g
I:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ad) <= uint32(k) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = ae + k<<4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if af != 0 {
		p = y
		goto g
	}
	goto f
K:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ai == 0 {
		p = l
		goto g
	}
	goto L
c:
	m.StepsLeft = b
	return 0
j:
	I = 0
	goto H
w:
	u = 0
	if g == u {
		d = u
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if uint32(K) < 2 {
		d = u
		goto a
	}
	if K != 10 {
		d = 1
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	d = base.B2i32(as != 1)
	goto a
E:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aG + 8
	goto x
D:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	f = base.B2i32(aF != 0)
	goto b
C:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if aB == 17 {
		goto d
	}
	m.StepsLeft = b - 1
	aC = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	f = aC
	goto b
B:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	f = base.B2i32(ay != 0)
	goto b
A:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 1 < uint32(N) {
		goto d
	}
	v = 0
	if N == v {
		f = v
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if aw == 48 {
		f = v
		goto b
	}
	goto d
z:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(x, x) != 0 {
		goto N
	}
	Y = x
O:
	if base.F64_ne(Y, float64(0)) != 0 {
		goto d
	}
	goto F
y:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	f = base.B2i32(au != 0)
	goto b
N:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(c)))
	Y = aZ
	goto O
n:
	O = 16
	goto o
p:
	m.StepsLeft = b - 1
	aJ = Fn3967(m, j, P, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	d = aJ
	goto a
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aT
i:
	m.StepsLeft = b
	return W
P:
	if d == 0 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if aW == 1 {
		X = V
		goto t
	}
	W = V
	goto i
r:
	if S == 34 {
		goto P
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto R
	}
	T = 2
S:
	*(*int32)(unsafe.Add(a, uint32(l0+aU)+8)) = T
	m.StepsLeft = b
	return l1 + 28
R:
	T = 3
	goto S
s:
	m.StepsLeft = b
	return l1 + 56
Q:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4002(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, L, v, w, au, av, x, N, aw, y, ax, ay, c, az, z, aA int32
	var O, A, P, aB, g, aC, aD, aE, aF, aG, aH, j, aI, aJ, Q, aK int32
	var R, S, aL, T, aM, d, aN, k, aO, U, V, B, C, W, X, aP int32
	var aQ, Y, l, Z, n, aa, o, aR, aS, ab, aT, ac, ad, aU, ae, aV int32
	var e, aW, p, aX, af, ag, D, E, ah, ai, aY, aZ, aj, q, ak, r int32
	var al, F, i, a0, a1, a2, a3, h, G, a4, a5, H, a6, a7, a8, I int32
	var f, a9, s, ba, am, an, J, K, ao, ap, bb, bc, aq, t, ar, u int32
	var as, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(at)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	au = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + av
	N = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if N&65280 != 0 {
		goto o
	}
p:
	y = L - 12
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if int32(uint32(ax)>>(uint(az)%32))&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z&29360128 == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aA != 8 {
		goto c
	}
	O = L - 16
	if z&4194304 != 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(O)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aR&32 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ae = Fn3216(m, o, 388)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if ae == 0 {
		goto c
	}
	e = ae
j:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if p == e {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aX&1 != 0 {
		goto t
	}
	aj = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(q == e)
	if q == e {
		r = ak
		goto e
	}
	if q != 0 {
		aj = q
		goto u
	}
	r = ak
e:
	al = r
v:
	if al != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if F&4096 != 0 {
		goto w
	}
x:
	if F&32768 == 0 {
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a2 != 8 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[69]))
	h = a3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if a4 == 8 {
		goto z
	}
	if G != 0 {
		I = G
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H != 0 {
		goto A
	}
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = a8
	goto y
o:
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
	goto p
q:
	m.StepsLeft = b
	return l1 + 28
l:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn3242(m, bm, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bo
a:
	m.StepsLeft = b
	return l1 + 28
C:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	m.StepsLeft = b - 1
	bk = Fn3241(m, A, bj)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk == 0 {
		goto l
	}
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(O)))
	if z&524288 != 0 {
		goto C
	}
	P = A + 4
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	g = P
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P+aB<<3) <= uint32(g) {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if aC&8 != 0 {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aI&32 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	T = Fn3216(m, j, 388)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if T == 0 {
		goto g
	}
	d = T
m:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if k == d {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aO&1 != 0 {
		goto G
	}
	Y = k
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = base.B2i32(l == d)
	if l == d {
		n = Z
		goto h
	}
	if l != 0 {
		Y = l
		goto H
	}
	n = Z
h:
	aa = n
I:
	if aa != 0 {
		goto a
	}
g:
	g = g + 8
	goto D
E:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	m.StepsLeft = b - 1
	aG = Fn3241(m, aD, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG == 0 {
		goto g
	}
	goto a
b:
	m.StepsLeft = b
	return 0
F:
	aJ = *(*int32)(unsafe.Add(a, _consts[70]))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(int32(uint32(Q-1)>>2)) < uint32(aJ) {
		goto J
	}
K:
	m.StepsLeft = b - 1
	S = Fn3209(m, j, 0, 128)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if S != 0 {
		d = S
		goto m
	}
	goto g
J:
	aK = *(*int32)(unsafe.Add(a, _consts[67]))
	R = *(*int32)(unsafe.Add(a, uint32(aK+Q)))
	if R != 0 {
		d = R
		goto m
	}
	goto K
G:
	U = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if U == 0 {
		goto L
	}
	V = U + 1
	B = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = V - 1
	W = 0
	X = base.B2i32(C != W)
	if C == W {
		n = X
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+288))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+B)))
	if aQ != d {
		V = C
		B = B + 4
		goto M
	}
	n = X
	goto h
L:
	aa = 0
	goto I
s:
	aS = *(*int32)(unsafe.Add(a, _consts[70]))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(int32(uint32(ab-1)>>2)) < uint32(aS) {
		goto N
	}
O:
	m.StepsLeft = b - 1
	ad = Fn3209(m, o, 0, 128)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if ad != 0 {
		e = ad
		goto j
	}
	goto c
N:
	aT = *(*int32)(unsafe.Add(a, _consts[67]))
	ac = *(*int32)(unsafe.Add(a, uint32(aT+ab)))
	if ac != 0 {
		e = ac
		goto j
	}
	goto O
t:
	af = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if af == 0 {
		goto P
	}
	ag = af + 1
	D = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = ag - 1
	ah = 0
	ai = base.B2i32(E != ah)
	if E == ah {
		r = ai
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+288))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+D)))
	if aZ != e {
		ag = E
		D = D + 4
		goto Q
	}
	r = ai
	goto e
P:
	al = 0
	goto v
w:
	i = 0
	m.StepsLeft = b - 1
	a0 = Fn769(m, c, i, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 != 0 {
		goto a
	}
	goto x
d:
	bd = *(*int32)(unsafe.Add(a, _consts[69]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	bg = Fn3229(m, F, c, int32(uint32(bf)>>31), 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto a
	}
	goto l
n:
	if f == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if s == f {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ba&1 != 0 {
		goto R
	}
	aq = s
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(t == f)
	if t == f {
		u = ar
		goto i
	}
	if t != 0 {
		aq = t
		goto S
	}
	u = ar
i:
	as = u
T:
	if as != 0 {
		goto a
	}
	goto d
k:
	f = 0
	goto n
U:
	f = I
	goto n
f:
	goto U
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = a5
	goto f
A:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a6 != 1 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if a7 != 0 {
		I = 0
		goto f
	}
	goto B
R:
	am = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if am == 0 {
		goto V
	}
	an = am + 1
	J = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = an - 1
	ao = 0
	ap = base.B2i32(K != ao)
	if K == ao {
		u = ap
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)+288))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+J)))
	if bc != f {
		an = K
		J = J + 4
		goto W
	}
	u = ap
	goto i
V:
	as = 0
	goto T
}
func Fn4109(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4647(m, b+56)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+72)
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
	D = Fn4101(m, l0, l1)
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
	Fn4646(m, X)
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
	e = Fn4954(m)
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
	Fn4464(m, 8, 8567243, 0)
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
	Fn4646(m, ae)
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
func Fn4346(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4630(m, k)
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
	at = Fn3293(m, l0, J)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	S = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	Fn3274(m, f, c, 8, int32(uint32(ad)>>31))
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
	Fn4646(m, k)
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
func Fn4489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[71]))
	az = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[73]))
	aC = *(*int32)(unsafe.Add(a, _consts[74]))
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
	aH = Fn4978(m, ag)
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
	aK = Fn4539(m, 12715676, e, h)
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
	aF = Fn4928(m, ag)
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
func Fn4490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, j, c, h, d, H, ag, ah, ai, aj, ak, al, am, an, e, I int32
	var g, ao, k, J, ap, K, l, aq, n, L, ar, N, o, as, p, O int32
	var at, P, Q, au, q, i, R, av, S, T, r, aw, s, ax, t, u int32
	var v, U, V, W, w, X, x, Y, ay, Z, aa, y, az, z, aA, A int32
	var B, C, ab, ac, ad, D, ae, E, aB, aC, aD, aE, aF, f, af, aG int32
	var F int32
	G = 0
	j = G
	c = 5381
	h = G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + j
	H = l1 + h
	if 8 <= uint32(H) {
		goto m
	}
	g = l0 - h
	switch H - 1 {
	case 0:
		goto n
	case 1:
		p = g
		O = c
		goto a
	case 2:
		goto o
	case 3:
		n = g
		L = c
		goto b
	case 4:
		goto p
	case 5:
		k = g
		J = c
		goto c
	case 6:
		goto q
	default:
		q = c
	}
r:
	i = q | -2147483648
	R = *(*int32)(unsafe.Add(a, _consts[71]))
	av = *(*int32)(unsafe.Add(a, _consts[72]))
	S = R + (q|av)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != -1 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, _consts[73]))
	ay = *(*int32)(unsafe.Add(a, _consts[74]))
	Z = Y + (ay|i)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != -1 {
		goto v
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if aB == 1 {
		goto w
	}
	m.StepsLeft = b - 1
	aE = Fn4981(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto x
	}
	f = aE
y:
	if f == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	af = f + 16
	if l1 != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+af))) = uint8(aG)
	F = f
d:
	m.StepsLeft = b
	return F
m:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	I = 8
	j = j + I
	c = ag + (ah+(ai+(aj+(ak+(al+(am+(an+c*e)*e)*e)*e)*e)*e)*e)*e
	h = h - I
	goto l
e:
	au = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	q = au + P*33
	goto r
a:
	at = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	P = at + O*33
	Q = p + 1
	goto e
f:
	as = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	O = as + N*33
	goto a
b:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	N = ar + L*33
	o = n + 1
	goto f
g:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	L = aq + K*33
	goto b
c:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	K = ap + J*33
	l = k + 1
	goto g
q:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	k = l0 - h + 1
	J = ao + c*33
	goto c
n:
	P = c
	Q = g
	goto e
o:
	N = c
	o = g
	goto f
p:
	K = c
	l = g
	goto g
t:
	r = T + R
	aw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aw != i {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ax != l1 {
		goto h
	}
	t = 0
	if l1 == t {
		x = t
		goto i
	}
	u = s + 16
	v = l0
	U = l1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if V == W {
		goto D
	}
	x = V - W
i:
	if x == 0 {
		F = s
		goto d
	}
h:
	S = r + 12
	goto s
D:
	w = 1
	X = U - w
	if X != 0 {
		u = u + w
		v = v + w
		U = X
		goto C
	}
	x = t
	goto i
v:
	y = aa + Y
	az = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if az != i {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aA != l1 {
		goto j
	}
	A = 0
	if l1 == A {
		E = A
		goto k
	}
	B = z + 16
	C = l0
	ab = l1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ac == ad {
		goto F
	}
	E = ac - ad
k:
	if E == 0 {
		F = z
		goto d
	}
j:
	Z = y + 12
	goto u
F:
	D = 1
	ae = ab - D
	if ae != 0 {
		B = B + D
		C = C + D
		ab = ae
		goto E
	}
	E = A
	goto k
w:
	m.StepsLeft = b - 1
	aC = Fn4992(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		f = aC
		goto y
	}
x:
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b
	return 0
A:
	base.MemoryCopy(m, af, l0, l1)
	goto B
}
func Fn4551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, G, H, I, J, d, K, L, N, O, P, f, Q int32
	var R, S, T, U, V, W, h, X, Y, p, Z, aa, q, ab, r, s int32
	var i, ac, ad, ae, af, ag, ah, t, u, v, g, ai, w, aj, ak, al int32
	var x, y, am, z, A, B, C, j, k, D, E, F, an, e, ao, ap int32
	var aq int32
	_, _, _, _, _ = I, L, O, Z, ag
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != -2147483648 {
		goto h
	}
	c = 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&4 != 0 {
		goto j
	}
	if n&8 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = q + (ab|c)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != -1 {
		goto m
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
	g = u + v
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = (ai | c) << 2
	aj = *(*int32)(unsafe.Add(a, uint32(u+w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ak+w))) = v
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if al <= c {
		goto n
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	e = g
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ao
	m.StepsLeft = b
	return e
h:
	c = l
	goto i
d:
	m.StepsLeft = b
	return 0
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = c << 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) <= uint32(B) {
		goto e
	}
	C = B << 4
	j = A - C
	k = z + C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	D = 16
	j = j - D
	k = k + D
	goto q
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) < uint32(o) {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(d) {
		goto c
	}
	if uint32(d) <= uint32(int32(uint32(c)>>1)) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(K) <= uint32(int32(uint32(d)>>1)) {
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
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+c<<4)+8)))
	if H != 0 {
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
	if uint32(d) <= uint32(o) {
		goto s
	}
t:
	m.StepsLeft = b - 1
	O = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto t
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(f) {
		goto u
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
u:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Q&128 != 0 {
		goto v
	}
	if f == 8 {
		goto w
	}
	m.StepsLeft = b - 1
	V = Fn4978(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
g:
	X = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = h - Y<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(p-8))) = -1
	goto c
v:
	m.StepsLeft = b - 1
	R = Fn4928(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = R
	goto g
w:
	m.StepsLeft = b - 1
	T = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = T
	goto g
m:
	i = s + q
	ac = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c == ac {
		goto x
	}
y:
	r = i + 12
	goto l
x:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ad == 0 {
		goto d
	}
	goto y
n:
	x = c + 1
	if x < c {
		goto z
	}
	y = x
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	goto o
z:
	y = 2147483647
	goto A
e:
	E = 1
	F = c + E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an + E
	e = z + A
	goto p
}
func Fn4553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, H, o, I, J, K, d, L, N, O, P, Q, e, R, S int32
	var T, U, V, W, X, h, Y, Z, p, aa, ab, q, ac, r, s, f int32
	var ad, ae, af, ag, ah, ai, t, u, v, g, aj, w, ak, al, am, x int32
	var y, an, z, A, B, C, i, j, D, E, F, ao, k, G, ap, c int32
	var aq, ar, as int32
	_, _, _, _, _ = J, N, P, aa, ah
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&4 != 0 {
		goto j
	}
	if l&8 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = q + (ac|l1)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != -1 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(af) < uint32(ag) {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn4540(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = t * 24
	g = u + v
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = (aj | l1) << 2
	ak = *(*int32)(unsafe.Add(a, uint32(u+w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(al+w))) = v
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if am <= l1 {
		goto n
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l1
	c = g
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	m.StepsLeft = b
	return c
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G != 0 {
		goto p
	}
f:
	c = k
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = l1 << 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(B) {
		goto g
	}
	C = B << 4
	i = A - C
	j = z + C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	D = 16
	i = i - D
	j = j + D
	goto q
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(n) {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(d) {
		goto c
	}
	if uint32(d) <= uint32(int32(uint32(l1)>>1)) {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(L) <= uint32(int32(uint32(d)>>1)) {
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn4511(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = H + l1<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if I != 0 {
		k = o
		goto e
	}
	m.StepsLeft = b - 1
	J = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	if uint32(d) <= uint32(n) {
		goto s
	}
t:
	m.StepsLeft = b - 1
	P = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto t
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto u
	}
	m.StepsLeft = b - 1
	aa = Fn4517(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if R&128 != 0 {
		goto v
	}
	if e == 8 {
		goto w
	}
	m.StepsLeft = b - 1
	W = Fn4978(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = W
i:
	Y = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = h - Z<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(p-8))) = -1
	goto c
v:
	m.StepsLeft = b - 1
	S = Fn4928(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
	goto i
w:
	m.StepsLeft = b - 1
	U = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = U
	goto i
m:
	f = s + q
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l1 == ad {
		goto x
	}
y:
	r = f + 12
	goto l
x:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ae == 0 {
		k = f
		goto e
	}
	goto y
n:
	x = l1 + 1
	if x < l1 {
		goto z
	}
	y = x
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	goto o
z:
	y = 2147483647
	goto A
g:
	E = 1
	F = l1 + E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao + E
	c = z + A
	goto d
p:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4563(m *base.Module, l0 int32) {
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
	Fn4930(m, W)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
g:
	ax = *(*int32)(unsafe.Add(b, _consts[76]))
	ay = *(*int32)(unsafe.Add(b, _consts[77]))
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
	Fn4930(m, g)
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
	Fn4930(m, f)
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
	Fn4930(m, e)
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
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
t:
	m.StepsLeft = a - 1
	Fn10608(m, f)
	b = m.M
	a = m.StepsLeft
	goto f
p:
	m.StepsLeft = a - 1
	Fn10608(m, g)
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
	Fn10608(m, W)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4566(m *base.Module, l0 int32) {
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
	Fn4930(m, f)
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
	Fn4930(m, g)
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
	Fn4930(m, e)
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
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
j:
	m.StepsLeft = a - 1
	Fn10608(m, f)
	b = m.M
	a = m.StepsLeft
	goto e
r:
	m.StepsLeft = a - 1
	Fn10608(m, g)
	b = m.M
	a = m.StepsLeft
	goto f
}
func Fn4843(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, j, w, x, d, c, y, z, A, h, k, l, B, n, e, g int32
	var o, C, D, E, F, G, f, i, H, I, J, K, L, N, O, p int32
	var P, q, Q, R, r, s, S, T, U, t, V, W, u, X, Y int32
	_, _ = V, X
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch v - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	case 3:
		goto l
	}
a:
	m.StepsLeft = b
	return
c:
	u = 0
	m.StepsLeft = b - 1
	X = Fn4776(m, u, 70, l0, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	m.StepsLeft = b
	return
e:
	t = 0
	m.StepsLeft = b - 1
	V = Fn4776(m, t, 70, l0, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d+15))) = uint8(T)
	U = c - 2
	*(*uint8)(unsafe.Add(a, uint32(d+12))) = uint8(U)
	m.StepsLeft = b
	return
g:
	if uint32(c-134) < 2 {
		goto f
	}
	if c == 14 {
		goto a
	}
	r = c - 22
	if int32(1)<<(uint(r)%32)&209151 != 0 {
		goto m
	}
	s = 0
n:
	if base.B2i32(c == 60)|base.B2i32(uint32(c-129) < 5)|s|(base.B2i32(c == 73)|base.B2i32(c == 160)|base.B2i32(c == 166)) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d+15))) = uint8(S)
	m.StepsLeft = b
	return
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if O == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4646(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto a
l:
	k = *(*int32)(unsafe.Add(a, _consts[78]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+68))
	B = *(*int32)(unsafe.Add(a, uint32(k)+64))
	n = 28
	e = l + B*n - n
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	o = 0
	if base.B2i32(base.B2i32(g == 58)|base.B2i32(g == 137) == o)&base.B2i32(g != 103) == o {
		goto p
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+27))))
	if C != 4 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D != E {
		goto h
	}
	if g == 184 {
		goto q
	}
	if g&252 == 204 {
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+27))) = uint8(G)
	m.StepsLeft = b
	return
k:
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	w = *(*int32)(unsafe.Add(a, uint32(j)+64))
	x = *(*int32)(unsafe.Add(a, uint32(j)+68))
	d = w*28 + x - 16
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if base.B2i32(c != 137)&base.B2i32(c != 58) == 0 {
		goto t
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	if y != 2 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != A {
		goto e
	}
	h = c - 36
	if 16 < uint32(h) {
		goto g
	}
	if int32(1)<<(uint(h)%32)&51 != 0 {
		goto f
	}
	if h != 16 {
		goto g
	}
	goto a
t:
	d = d - 28
	goto s
p:
	e = e - 28
	goto o
h:
	f = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(l) {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	switch i - 98 {
	case 0, 3:
		goto v
	case 1, 2:
		goto b
	default:
	}
	if i != 155 {
		goto b
	}
v:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+25))))
	if H != 4 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+4)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != J {
		goto b
	}
	goto c
q:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+24))) = uint8(F)
	goto r
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+27))))
	if K != 4 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+12)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if L != N {
		goto i
	}
	if i != 68 {
		goto a
	}
	goto c
i:
	f = f - 28
	goto u
d:
	m.StepsLeft = b
	return
m:
	s = base.B2i32(uint32(r) <= 17)
	goto n
}
func Fn5196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, F, d, r, i, G, H, j, I, s, e, k, f, J, l, t int32
	var u, K, v, q, L, w, N, c, O, x, P, y, Q, z, R, A int32
	var S, T, n, U, V, W, g, X, Y, Z, B, aa, ab, ac, o, ad int32
	var C, ae, af, D, ag, ah, E, ai, aj, ak, al, h, am, an, ao, ap int32
	var aq int32
	_ = U
	p = 0
	F = m.G0
	d = F - 32
	m.G0 = d
	if l0 == p {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto b
	}
	if l2|l3 == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch H - 1 {
	case 0:
		s = 44
		goto f
	case 1:
		goto j
	default:
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 105, 3, l1, j, j, j, 8729472, d+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
i:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 105, 3, l1, i, i, i, 8739093, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	e = l0 + 108
	k = *(*int32)(unsafe.Add(a, uint32(s+r)))
	f = 0
	J = m.G0
	l = J - 16
	m.G0 = l
	if base.B2i32(l2|l3 == f)|(base.B2i32(k == f)|base.B2i32(l1 == f)) != 0 {
		h = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if t == 0 {
		goto k
	}
	w = t
l:
	N = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	c = m.T0[N].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	x = Fn5022(m, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x == 0 {
		goto d
	}
	if l3 != 0 {
		goto m
	}
n:
	if l2 != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	A = Fn5104(m, w, l1, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 < A {
		goto q
	}
	if A < 0 {
		goto d
	}
	if e == 0 {
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if T&4 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	n = 0
	m.StepsLeft = b - 1
	U = Fn5330(m, e, n, 526, 2, l1, n, n, n, 8744312, l)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn5343(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = f
c:
	m.G0 = l + 16
	if h == 0 {
		goto r
	}
s:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if am == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if an == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+44))
	if ap == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aq & 1
	goto b
j:
	s = 48
	goto f
e:
	if e != 0 {
		goto t
	}
	o = 0
	m.StepsLeft = b - 1
	Fn5484(m, o, o, o, 23, o)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	if g == 0 {
		h = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C != 0 {
		goto u
	}
v:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D != 0 {
		goto w
	}
x:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E != 0 {
		goto y
	}
z:
	ak = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = f
	goto c
k:
	u = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if u != 0 {
		goto A
	}
	v = 0
B:
	m.StepsLeft = b - 1
	q = Fn5101(m, 0, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = q
	if q == 0 {
		g = p
		goto e
	}
	w = q
	goto l
A:
	K = *(*int32)(unsafe.Add(a, uint32(u)+80))
	v = K
	goto B
d:
	g = c
	goto e
m:
	m.StepsLeft = b - 1
	y = Fn5022(m, l3)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if y == 0 {
		goto d
	}
	goto n
o:
	m.StepsLeft = b - 1
	z = Fn5022(m, l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	if z == 0 {
		goto d
	}
	goto p
q:
	h = c
	goto c
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if X&2 != 0 {
		goto C
	}
	B = 0
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5484(m, B, aa, ab, 23, B)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto h
C:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn6013(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto h
u:
	ae = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto v
w:
	ag = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto x
y:
	ai = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto z
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto s
}
func Fn5239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aj, e, G, p, H, h, q, r, I, J, K, L, N, O, l int32
	var P, s, Q, R, t, u, v, n, S, w, x, T, ak, i, f, U int32
	var al, j, k, V, W, X, y, Y, am, c, an, ao, Z, ap, aq, ar int32
	var aa, ab, as, at, z, au, av, ac, A, ad, aw, o, B, C, D, ax int32
	var ay, ae, az, af, ag, ah, E, aA, aB, ai, aC, d int32
	var F, aD, aE int64
	g = 0
	aj = m.G0
	e = aj - 112
	m.G0 = e
	G = 115
	if l4 == g {
		d = G
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	if base.B2i32(l0 == p)|base.B2i32(l1 == p) != 0 {
		d = G
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[81]))
	if H == 0 {
		i = g
		goto d
	}
	h = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if uint32(q-97) < 26 {
		goto l
	}
	r = q
m:
	*(*uint8)(unsafe.Add(a, uint32(h+e))) = uint8(r)
	if r&255 == 0 {
		goto n
	}
	I = 99
	J = h + 1
	if J != I {
		h = J
		goto k
	}
	K = I
o:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(K+e))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	if N <= L {
		i = g
		goto d
	}
	O = N
	l = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(s == 0)|base.B2i32(s != Q) != 0 {
		w = s
		x = Q
		goto f
	}
	R = 1
	t = P + R
	u = e + R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if n == 0 {
		w = n
		x = v
		goto f
	}
	S = 1
	if n == v {
		t = t + S
		u = u + S
		goto q
	}
	w = n
	x = v
f:
	if w-x != 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	i = ak
d:
	if i != 0 {
		goto s
	}
	f = l0
t:
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	U = Fn10573(m, f, 10452192, 157, 8, 2861)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if U == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if j == 1 {
		d = 0
		goto a
	}
	if 30 < uint32(j-1) {
		goto b
	}
	if l1&4 == 0 {
		k = j
		goto e
	}
	switch j - 9 {
	case 0, 14:
		goto u
	case 1, 13:
		goto v
	default:
		k = j
	}
e:
	V = 1
	W = V << (uint(k) % 32)
	if W&20448241 != 0 {
		goto w
	}
	X = 0
x:
	if X != 0 {
		goto b
	}
	y = 2
	if W&3671025 != 0 {
		goto y
	}
	Y = 0
z:
	if Y != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	c = m.T0[am].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if c == 0 {
		d = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	ao = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	Z = m.T0[ao].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z == 0 {
		goto A
	}
	aa = k * 28
	aD = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aD
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	aE = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	d = ab
a:
	m.G0 = e + 112
	m.StepsLeft = b
	return d
l:
	r = q & 95
	goto m
n:
	K = h
	goto o
r:
	T = O - 1
	if T != 0 {
		O = T
		l = l + 8
		goto p
	}
	i = g
	goto d
b:
	if l2 != 0 {
		goto B
	}
	z = 32
	au = *(*int32)(unsafe.Add(a, _consts[86]))
	if au == 0 {
		d = z
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[87]))
	if av <= 0 {
		d = z
		goto a
	}
	ac = 0
	A = ac
	ad = ac
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, _consts[86]))
	o = *(*int32)(unsafe.Add(a, uint32(aw+A)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if f != B {
		goto D
	}
E:
	ah = 0
F:
	E = ah
g:
	if E != 0 {
		goto h
	}
	if l1&1 != 0 {
		goto G
	}
i:
	if l1&2 == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aB != 0 {
		goto j
	}
h:
	ai = ad + 1
	aC = *(*int32)(unsafe.Add(a, _consts[87]))
	if ai < aC {
		A = A + 4
		ad = ai
		goto C
	}
	d = z
	goto a
s:
	f = i
	goto t
c:
	m.StepsLeft = b
	return 0
u:
	k = 2
	goto e
v:
	k = 31
	goto e
w:
	X = l1 & V
	goto x
y:
	Y = l1 & y
	goto z
A:
	aq = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	d = y
	goto a
B:
	m.StepsLeft = b - 1
	as = m.T0[l2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	d = as
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	d = 0
	goto a
j:
	goto H
D:
	if f == 0 {
		goto I
	}
	if B == 0 {
		goto J
	}
	C = f
	D = B
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[88]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[88]))))
	af = ay - az
	if af != 0 {
		ah = af
		goto F
	}
	ag = 1
	if ae != 0 {
		C = C + ag
		D = D + ag
		goto K
	}
	goto E
I:
	E = -1
	goto g
J:
	E = 1
	goto g
G:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aA == 0 {
		goto h
	}
	goto i
	goto i
}
func Fn5329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, l, I, J, K, L, n, o, p, q, h, i, r, s, t int32
	var u, v, w, N, O, P, Q, x, R, S, T, y, U, V, z, W int32
	var j, A, B, X, c, C, Y, D, Z, k, E, F, aa, d, G, ab int32
	var H, ac, ad, ae, af, ag, ah, ai, aj, e, ak, al int32
	_, _ = O, S
	if l2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	g = l1 - f
	if g <= 49 {
		goto f
	}
	if l3 != 0 {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch K - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
b:
	m.StepsLeft = b - 1
	H = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	if uint32(l1-H) < 3 {
		goto a
	}
	if l3 != 0 {
		goto m
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch ad - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
a:
	m.StepsLeft = b
	return
c:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	m.StepsLeft = b
	return
f:
	if g < 5 {
		goto a
	}
	l = l0 + f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	if I == 46 {
		goto a
	}
	e = l
	goto c
g:
	J = 40
	*(*uint16)(unsafe.Add(a, uint32(l0+f))) = uint16(J)
	goto h
l:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn5329(m, l0, l1, D, base.B2i32(uint32(Z-3) < 2))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	E = l1 - k
	if E <= 49 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+k))) = 2128928
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G != 3 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn5329(m, l0, l1, d, 1)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5329(m, l0, l1, z, base.B2i32(uint32(W-3) < 2))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	A = l1 - j
	if A <= 49 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = 2108448
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 4 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn5329(m, l0, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	o = Fn10596(m, n)
	a = m.M
	b = m.StepsLeft
	p = 0
	if p < o {
		goto y
	}
	q = p
z:
	h = q
A:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if i != 0 {
		goto B
	}
	v = h
C:
	if v+10 <= g {
		goto D
	}
	m.StepsLeft = b - 1
	T = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	y = T + l0
	U = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	L = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(L+l0))) = 18388512781062179
	goto b
x:
	h = 0
	goto A
y:
	q = o
	goto z
B:
	if i == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	r = Fn10596(m, i)
	a = m.M
	b = m.StepsLeft
	s = 0
	if s < r {
		goto F
	}
	t = s
G:
	u = t
H:
	v = u + h + 1
	goto C
E:
	u = 0
	goto H
F:
	t = r
	goto G
D:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if w != 0 {
		goto I
	}
J:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	R = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	S = Fn10590(m, R+l0, x)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	m.StepsLeft = b - 1
	N = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn10590(m, N+l0, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = 58
	*(*uint16)(unsafe.Add(a, uint32(P+l0))) = uint16(Q)
	goto J
u:
	if A < 5 {
		goto a
	}
	B = l0 + j
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B-1))))
	if X == 46 {
		goto a
	}
	e = B
	goto c
d:
	m.StepsLeft = b - 1
	Fn5329(m, l0, l1, c, 0)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	if C == 2 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y == 1 {
		goto d
	}
	goto w
r:
	if E < 5 {
		goto a
	}
	F = l0 + k
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(F-1))))
	if aa == 46 {
		goto a
	}
	e = F
	goto c
e:
	m.StepsLeft = b - 1
	Fn5329(m, l0, l1, d, 0)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	if G == 2 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab == 1 {
		goto e
	}
	goto t
m:
	ac = 41
	*(*uint16)(unsafe.Add(a, uint32(l0+H))) = uint16(ac)
	goto n
q:
	m.StepsLeft = b - 1
	ai = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = 43
	*(*uint16)(unsafe.Add(a, uint32(ai+l0))) = uint16(aj)
	goto a
p:
	m.StepsLeft = b - 1
	ag = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = 42
	*(*uint16)(unsafe.Add(a, uint32(ag+l0))) = uint16(ah)
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	ae = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	af = 63
	*(*uint16)(unsafe.Add(a, uint32(ae+l0))) = uint16(af)
	m.StepsLeft = b
	return
}
func Fn5488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, J, h, K, r, L, N, s, O, P, t, Q, R, u, S, T int32
	var v, U, V, W, X, Y, Z, aa, ab, d, w, ac, f, x, ad, j int32
	var k, i, y, ae, l, z, af, A, ag, B, ah, ai, C, aj, ak, D int32
	var al, am, E, an, ao, F, ap, aq, G, H, I, n, o, p, q, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, g int32
	var e int64
	c = 0
	J = m.G0
	h = J - 16
	m.G0 = h
	if l4 == c {
		goto i
	}
	if l13 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Z = Fn5037(m, h+12, l13, l14)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		n = c
		o = c
		p = c
		q = c
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = ab
k:
	if d == 0 {
		goto l
	}
	if l6 == 0 {
		f = c
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn5022(m, l6)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto e
	}
	j = d
	k = 0
f:
	G = j
	H = k
	I = 0
m:
	n = G
	o = H
	p = I
	q = 0
d:
	ar = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
i:
	if l0 == 0 {
		g = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		g = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t != 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto t
	}
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	g = c
	goto b
n:
	L = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return 0
p:
	O = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
r:
	Q = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto s
t:
	S = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto u
v:
	U = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto w
g:
	if l9 != 0 {
		goto x
	}
	l = c
y:
	if l10 != 0 {
		goto z
	}
	A = 0
A:
	if l0 == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != 0 {
		goto B
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 0 {
		goto D
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D != 0 {
		goto F
	}
G:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto H
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l12
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l11
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	g = 0
	goto b
j:
	W = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, 8596189)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto k
l:
	j = 0
	k = c
	goto f
e:
	if l8 == 0 {
		i = c
		goto g
	}
	m.StepsLeft = b - 1
	x = Fn5022(m, l8)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x != 0 {
		i = x
		goto g
	}
	j = d
	k = f
	goto f
x:
	m.StepsLeft = b - 1
	y = Fn5022(m, l9)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y == 0 {
		G = d
		H = f
		I = i
		goto m
	}
	l = y
	goto y
z:
	m.StepsLeft = b - 1
	z = Fn5022(m, l10)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if z == 0 {
		n = d
		o = f
		p = i
		q = l
		goto d
	}
	A = z
	goto A
B:
	ah = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto C
D:
	aj = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto E
F:
	al = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto G
H:
	an = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, I, J, h, K, i, y, L, q, N, O, j, r, z, s, t int32
	var P, A, u, Q, k, R, S, T, U, V, W, B, v, C, l, X int32
	var D, w, Y, n, Z, aa, ab, ac, ad, E, F, ae, x, G, af, g int32
	var ag, ah, o, ai, aj, ak, d, al, H, am int32
	var an, ao, ap, e, aq, ar, as, at, p, f float64
	c = 0
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch I - 1 {
	case 0, 8:
		goto h
	default:
		H = c
	}
i:
	m.StepsLeft = b - 1
	Fn5523(m, l4)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return H
h:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch J - 1 {
	case 0, 8:
		goto j
	default:
		d = c
	}
b:
	m.StepsLeft = b - 1
	Fn5523(m, l3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	H = d
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if h == 0 {
		d = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K <= 0 {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if i == 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y <= 0 {
		d = c
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	q = m.T0[L].(func(*base.Module, int32) int32)(m, y<<3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		d = c
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+132))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+128))
	m.StepsLeft = b - 1
	Fn5484(m, ai, 0, aj, 12, o+136)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		d = c
		goto b
	}
a:
	m.StepsLeft = b
	return 0
k:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O <= 0 {
		g = c
		goto c
	}
	j = 0
	r = base.B2i32(l2 != j)
	z = base.B2i32(l1 == j)
	s = j
	t = c
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	A = *(*int32)(unsafe.Add(a, uint32(P+t<<2)))
	if A == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	u = Fn5441(m, A)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ap = Fn5528(m, u)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = ap
f:
	if base.F64_ne(e, e) != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W <= 0 {
		x = 1
		goto e
	}
	B = 0
	v = B
	C = B
	l = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	D = *(*int32)(unsafe.Add(a, uint32(X+v)))
	if D == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	w = Fn5441(m, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if w == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	at = Fn5528(m, w)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = at
g:
	*(*float64)(unsafe.Add(a, uint32(l))) = p
	f = p
t:
	if base.F64_ne(f, f) != 0 {
		goto d
	}
	if r&base.B2i32(l1 != j) != 0 {
		goto u
	}
	if z|r == 0 {
		goto v
	}
	if z&r == 0 {
		goto w
	}
	if base.F64_lt(f, e) == 0 {
		goto d
	}
	g = 1
c:
	ag = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = g
	goto b
x:
	g = 0
	goto c
m:
	an = *(*float64)(unsafe.Add(a, _consts[91]))
	e = an
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto y
	}
z:
	ao = *(*float64)(unsafe.Add(a, _consts[91]))
	e = ao
	goto f
y:
	R = *(*int32)(unsafe.Add(a, uint32(k)+132))
	S = *(*int32)(unsafe.Add(a, uint32(k)+128))
	m.StepsLeft = b - 1
	Fn5484(m, R, 0, S, 12, k+136)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto z
e:
	G = t + 1
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if G < af {
		s = x
		t = G
		goto l
	}
	goto x
o:
	x = s
	goto e
A:
	x = E
	goto e
q:
	aq = *(*float64)(unsafe.Add(a, uint32(l)))
	f = aq
	goto t
r:
	ar = *(*float64)(unsafe.Add(a, _consts[91]))
	p = ar
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto B
	}
C:
	as = *(*float64)(unsafe.Add(a, _consts[91]))
	p = as
	goto g
B:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+132))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+128))
	m.StepsLeft = b - 1
	Fn5484(m, Z, 0, aa, 12, n+136)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto C
d:
	E = 1
	F = C + E
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if F < ae {
		v = v + 4
		C = F
		l = l + 8
		goto p
	}
	goto A
u:
	if base.F64_gt(f, e) == 0 {
		goto d
	}
	g = 1
	goto c
v:
	if base.F64_ge(f, e) == 0 {
		goto d
	}
	g = 1
	goto c
w:
	if l1|l2|base.B2i32(base.F64_le(f, e) == 0) != 0 {
		goto d
	}
	g = 1
	goto c
}
func Fn5575(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, e, E, n, F, r, G, H, s, t, u, I, v, w, q, x int32
	var y, j, g, J, K, z, L, c, N, o, O, P, Q, R, A, k int32
	var h, S, T, B, U, d, V, p, W, X, Y, f, Z, aa, ab int32
	var i, l int64
	var C float64
	D = m.G0
	e = D - 48
	m.G0 = e
	if l0 == 0 {
		goto c
	}
	if l1 != 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	switch G - 1 {
	case 0, 8:
		goto i
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, e+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = e + 48
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, e+32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
i:
	s = 1
	t = n - s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != s {
		goto j
	}
	v = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	w = u + t<<2
	q = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	if q != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if j == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if g == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	J = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K - 1
	f = g
b:
	m.StepsLeft = b - 1
	Fn5525(m, l0, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aa, q)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
j:
	I = *(*int32)(unsafe.Add(a, uint32(u+n<<2-8)))
	v = I
	goto k
n:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	C = base.F64_convert_i32_s(R)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(A)+200))
	if k == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if h == 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	S = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = T - 1
	f = h
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if x != 0 {
		goto n
	}
	goto m
d:
	z = 0
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	c = m.T0[L].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		f = z
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)+132))
	P = *(*int32)(unsafe.Add(a, uint32(o)+128))
	m.StepsLeft = b - 1
	Fn5484(m, O, 0, P, 12, o+136)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = z
	goto b
o:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	f = c
	goto b
e:
	B = 0
	U = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	d = m.T0[U].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		f = B
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)+132))
	X = *(*int32)(unsafe.Add(a, uint32(p)+128))
	m.StepsLeft = b - 1
	Fn5484(m, W, 0, X, 12, p+136)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = B
	goto b
p:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	f = d
	goto b
}
func Fn5590(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, d, G, H, i, I, j, J, K, L, u, g, h, N, O, v int32
	var P, c, Q, R, S, k, T, U, V, l, W, X, Y, o, Z, aa int32
	var p, ab, ac, w, q, n, x, y, z, r, s, e, A, ad, ae, B int32
	var t, C, D, E, af, ag, ah int32
	var f int64
	F = m.G0
	d = F - 48
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	switch l1 {
	case 0:
		goto h
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X <= 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z == 4 {
		w = o
		goto g
	}
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if ab == 4 {
		w = p
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, d+32)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.StepsLeft = b - 1
	i = Fn5441(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+200))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 4
	N = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O - 1
	l = h
d:
	m.StepsLeft = b - 1
	Fn5525(m, l0, l)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
c:
	v = 0
	P = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	c = m.T0[P].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		l = v
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+132))
	U = *(*int32)(unsafe.Add(a, uint32(k)+128))
	m.StepsLeft = b - 1
	Fn5484(m, T, 0, U, 12, k+136)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		l = v
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+132))
	K = *(*int32)(unsafe.Add(a, uint32(j)+128))
	m.StepsLeft = b - 1
	Fn5484(m, J, 0, K, 12, j+136)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
l:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	l = c
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, d+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if q == 0 {
		goto b
	}
	n = q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	y = x - 9
	if int32(1)<<(uint(y)%32)&8388627 != 0 {
		goto n
	}
	z = 0
o:
	if z != 0 {
		goto p
	}
	r = n
	s = x
	e = q
	A = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch s & 255 {
	case 0:
		goto r
	default:
	case 9, 10, 13, 32:
		C = 1
		D = e
		goto s
	}
	if A != 0 {
		goto t
	}
	B = s
	t = e
u:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(B)
	C = 0
	D = t + 1
s:
	E = r + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	r = E
	s = af
	e = D
	A = C
	goto q
n:
	z = base.B2i32(uint32(y) <= 23)
	goto o
p:
	n = n + 1
	goto m
r:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ag)
	goto b
t:
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	B = ae
	t = e + 1
	goto u
}
func Fn5699(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aq, z, A, ar, as, B, C, D, E, F, k, G, H, I, J int32
	var K, d, at, c, au, L, l, n, N, av, aw, O, P, Q, R, o int32
	var p, ax, ay, S, g, T, az, q, r, i, s, aA, t, U, V, e int32
	var u, v, h, aB, W, w, aC, aD, aE, x, X, Y, Z, aa, aF, ab int32
	var aG, ac, ad, ae, af, ag, ah, j, ai, aj, aH, aI, ak, aJ, aK, y int32
	var al, am, aL, aM, aN, aO, aP, aQ, an, ao, aR, ap, aS, aT, aU int32
	f = 0
	if l1 == f {
		goto c
	}
	aq = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = aq - 4
	if z != 14 {
		goto g
	}
	A = 0
h:
	if A != 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+50)))
	if ar&32 != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if as != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if B != 0 {
		goto i
	}
	k = f
j:
	G = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if G != 0 {
		goto k
	}
	d = k
l:
	at = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	c = m.T0[at].(func(*base.Module, int32) int32)(m, d<<2)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if L != 0 {
		goto n
	}
	Q = f
o:
	R = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if R != 0 {
		goto p
	}
q:
	if d == 0 {
		goto d
	}
	g = f
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = c + g<<2
	az = *(*int32)(unsafe.Add(b, uint32(T)))
	q = 0
	if base.B2i32(az == q)|base.B2i32(g == q) == q {
		goto s
	}
t:
	ag = g + 1
	if ag != d {
		g = ag
		goto r
	}
	ah = 0
	if d != 1 {
		goto u
	}
	al = ah
v:
	am = *(*int32)(unsafe.Add(b, uint32(c+al<<2)))
	if am == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	m.T0[aL].(func(*base.Module, int32))(m, am)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	aN = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	m.T0[aN].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+50)))
	aQ = aP | 32
	*(*uint16)(unsafe.Add(b, uint32(l1)+50)) = uint16(aQ)
c:
	m.StepsLeft = a
	return
m:
	an = 0
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if ao == an {
		goto w
	}
	ap = an
x:
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = aS + 1
	aT = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5484(m, ao, ap, aT, 18, 0)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	A = z
	goto h
i:
	C = B
	D = f
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = D + 1
	F = *(*int32)(unsafe.Add(b, uint32(C)+32))
	if F != 0 {
		C = F
		D = E
		goto y
	}
	k = E
	goto j
k:
	H = G
	I = k
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = I + 1
	K = *(*int32)(unsafe.Add(b, uint32(H)+32))
	if K != 0 {
		H = K
		I = J
		goto z
	}
	d = J
	goto l
a:
	m.StepsLeft = a
	return
n:
	l = L
	n = c
	N = f
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	av = Fn5702(m, l0, l, 1)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = av
	O = N + 1
	P = *(*int32)(unsafe.Add(b, uint32(l)+32))
	if P != 0 {
		l = P
		n = n + 4
		N = O
		goto A
	}
	Q = O
	goto o
p:
	o = R
	p = c + Q<<2
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ax = Fn5702(m, l0, o, 1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = ax
	S = *(*int32)(unsafe.Add(b, uint32(o)+32))
	if S != 0 {
		o = S
		p = p + 4
		goto B
	}
	goto q
s:
	r = 0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c+r<<2)))
	if i == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(T)))
	if s == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(b, uint32(s)))
	if aA == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(i)))
	if t == 0 {
		goto b
	}
	U = i + 4
	V = 0
	e = s
	u = t
	v = base.B2i32(base.B2i32(t == V) == V)
	h = U
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == 0 {
		goto D
	}
	aC = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	aD = Fn5703(m, aC, u)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto E
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	X = h + 4
	if x == 0 {
		ac = e
		ad = x
		ae = X
		goto f
	}
	Y = e
	Z = x
	aa = X
F:
	e = Y
	u = Z
	v = 1
	h = aa
	goto e
b:
	af = r + 1
	if af != g {
		r = af
		goto C
	}
	goto t
f:
	e = ac
	u = ad
	v = 0
	h = ae
	goto e
E:
	aF = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	ab = 0
	m.StepsLeft = a - 1
	Fn5687(m, l0, aF, 1040, 8737166, ab, ab)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
D:
	aB = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if aB == 0 {
		goto b
	}
	W = e + 4
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	if w == 0 {
		ac = W
		ad = w
		ae = h
		goto f
	}
	Y = W
	Z = w
	aa = U
	goto F
u:
	j = c
	ai = ah
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = *(*int32)(unsafe.Add(b, uint32(j)))
	if aj != 0 {
		goto H
	}
I:
	ak = *(*int32)(unsafe.Add(b, uint32(j+4)))
	if ak != 0 {
		goto J
	}
K:
	y = ai + 2
	if d&-2 != y {
		j = j + 8
		ai = y
		goto G
	}
	if d&1 == 0 {
		goto d
	}
	al = y
	goto v
H:
	aH = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	m.T0[aH].(func(*base.Module, int32))(m, aj)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto I
J:
	aJ = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	m.T0[aJ].(func(*base.Module, int32))(m, ak)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto K
w:
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ap = aR
	goto x
}
func Fn5803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, l, W, s, X, t, Y, n, Z, b, u, v, d, aa, ab, ac int32
	var w, x, y, ad, ae, i, j, k, af, z, ag, A, ah, B, C, D int32
	var h, E, ai, F, G, f, H, I, J, o, p, K, aj, L, N, q int32
	var O, e, ak, g, P, al, Q, R, am, an, ao, S, ap, T, aq, ar int32
	var as, U, V int32
	var at int64
	r = 0
	if l0 != 0 {
		goto h
	}
	V = -1
i:
	m.StepsLeft = c
	return V
c:
	m.StepsLeft = c
	return -1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	l = l3 | 65536
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l
	W = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if W != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	s = Fn5123(m, 50)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = s
	if s == 0 {
		goto c
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t != 0 {
		b = t
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = c - 1
	n = m.T0[Y].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if n != 0 {
		b = n
		goto e
	}
	goto c
a:
	m.StepsLeft = c
	return 0
e:
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2828
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 2829
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2830
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2831
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2832
	*(*int32)(unsafe.Add(a, uint32(b))) = 2833
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2834
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2835
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2836
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2837
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2838
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2839
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2840
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2841
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2842
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 2843
	u = 2844
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2845
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2846
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2847
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2848
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2849
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2850
	v = 2851
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 2852
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2853
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 2854
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	at = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 2972
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 2973
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = at
	aa = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if aa == -554844497 {
		goto l
	}
	w = r
	x = r
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	y = 2976
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 2977
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ae
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(i)+296))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if k != 0 {
		goto n
	}
	if j == 0 {
		goto o
	}
	C = i
	D = j
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = D
	h = C
d:
	*(*int32)(unsafe.Add(a, uint32(h)+436)) = 5
	*(*int32)(unsafe.Add(a, uint32(h)+364)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+272)) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if E != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	F = 1024
	G = l3 & F
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = int32(uint32(G) >> 10)
	if G != 0 {
		goto s
	}
	f = l
t:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if H == 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if I <= 0 {
		goto f
	}
	J = I
	o = H
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = p
	K = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
	if K != 0 {
		goto w
	}
	q = p
	O = o
x:
	if 0 < q {
		J = q
		o = O
		goto v
	}
f:
	if f&16 != 0 {
		goto y
	}
z:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ak != 0 {
		goto A
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = f & g
	P = int32(uint32(f) >> (uint(g) % 32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P & g
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = int32(uint32(f)>>7) & g
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = int32(uint32(f)>>4) & g
	al = *(*int32)(unsafe.Add(a, uint32(e)+360))
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = al&8087648 | f&133921791
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = P&6 | int32(uint32(f)>>24)&Q
	R = f ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = int32(uint32(R)>>12) & g
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = int32(uint32(R)>>(uint(Q)%32)) & g
g:
	if l2 != 0 {
		goto B
	}
C:
	if l1 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	if S == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ap != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	T = Fn5022(m, l1)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+36))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = T
	if T != 0 {
		goto b
	}
	goto c
l:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 2974
	ac = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 2975
	w = ab
	x = ac
	goto m
n:
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+296)) = k
		h = i
		goto d
	}
	if j == k {
		h = i
		goto d
	}
	m.StepsLeft = c - 1
	Fn5501(m, k)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(z)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ag
	h = z
	goto d
o:
	m.StepsLeft = c - 1
	A = Fn5499(m)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(B)+296)) = A
	C = B
	D = A
	goto p
q:
	m.StepsLeft = c - 1
	Fn5659(m, E)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	goto r
s:
	f = l - F
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 0
	goto f
w:
	m.StepsLeft = c - 1
	Fn5649(m, K)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(L+N<<2))) = 0
	q = N
	O = L
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto z
A:
	m.StepsLeft = c - 1
	Fn5232(m, e, f)
	a = m.M
	c = m.StepsLeft
	goto g
B:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn6029(m, am, l2)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto C
b:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	V = U
	goto i
}
func Fn5817(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, n, S, T, o, U, V, W, p, X, Y, q, Z, r, c, s int32
	var t, u, v, f, w, h, x, y, aa, ab, z, ac, A, i, B, d int32
	var ad, ae, C, j, D, E, af, F, ag, ah, ai, aj, ak, G, k, al int32
	var g, H, am, an, ao, ap, I, aq, J, K, e, L, N, ar, as, l int32
	var O, at, au, av, aw, ax, ay, P, az, Q, aA, aB int32
	*(*int64)(unsafe.Add(a, uint32(l1)+76)) = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if R&1 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
b:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if W&2 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if q != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if r != 0 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if K != 0 {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if P != 0 {
		goto o
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if Q != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto s
	}
t:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto b
s:
	S = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
		goto t
	}
a:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto g
i:
	m.StepsLeft = b - 1
	Fn5987(m, q)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto j
k:
	c = r
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if u <= 0 {
		goto c
	}
	v = 0
	f = v
	w = v
	h = t
	x = u
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+h)))
	if y != 0 {
		goto w
	}
	A = h
	i = x
x:
	B = w + 1
	if B < i {
		f = f + 4
		w = B
		h = A
		x = i
		goto v
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d != 0 {
		goto y
	}
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if I != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if J != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = c
	if s != 0 {
		c = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	goto l
w:
	aa = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(z+f))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = z
	i = ac
	goto x
y:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ad != 24 {
		g = d
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ae <= 0 {
		g = d
		goto d
	}
	C = 0
	j = C
	D = d
	E = C
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(af+j)))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ah = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	G = E + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G < al {
		j = j + 4
		D = k
		E = G
		goto E
	}
	g = k
d:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H != 0 {
		goto F
	}
G:
	ao = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto z
F:
	am = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto G
A:
	m.StepsLeft = b - 1
	Fn5102(m, I, 2981)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	goto D
m:
	e = K
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N != 0 {
		goto I
	}
J:
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if l != 0 {
		goto K
	}
L:
	ax = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if L != 0 {
		e = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
	goto n
I:
	ar = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto J
K:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O != 0 {
		goto M
	}
N:
	av = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto L
M:
	at = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto N
o:
	m.StepsLeft = b - 1
	Fn5049(m, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = 0
	goto p
q:
	aA = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = 0
	goto r
}
func Fn5931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aS, c, Z, g, aT, v, aa, w, x, ab, aU, ac, j, ad, ae int32
	var aV, aW, af, ag, aX, ah, aY, aZ, a0, a1, ai, a2, a3, y, a4, z int32
	var a5, aj, e, ak, A, al, B, C, am, a6, an, k, D, ao, E, F int32
	var ap, a7, aq, l, G, ar, H, I, as, a8, at, n, J, au, K, L int32
	var av, a9, aw, o, N, ax, O, P, ay, ba, az, p, bb, aA, aB, i int32
	var bc, Q, aC, R, S, aD, bd, aE, q, aF, be, bf, r, bg, bh, bi int32
	var bj, bk, d, bl, T, aG, U, V, aH, bm, aI, s, bn, W, aJ, X int32
	var Y, aK, bo, aL, t, bp, bq, aM, u, aN, br, bs, aO, aP, bt, aQ int32
	var bu, bv, aR, h int32
	_, _, _, _ = aV, a2, be, br
	f = 0
	aS = m.G0
	c = aS - 48
	m.G0 = c
	if l2 == f {
		h = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l2)+44))
	if Z != 0 {
		goto p
	}
q:
	ae = 0
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = ae
	m.StepsLeft = a - 1
	aV = Fn5831(m, c+44, ae, l2)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	af = 8531931
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = af
	ag = *(*int32)(unsafe.Add(b, uint32(c)+44))
	*(*int32)(unsafe.Add(b, uint32(c))) = ag
	m.StepsLeft = a - 1
	Fn5839(m, l0, l2, 3036, 2, ag, af, 0, 8755231, c)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if ah == 0 {
		h = f
		goto b
	}
	aY = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	m.T0[aY].(func(*base.Module, int32))(m, ah)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = f
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return h
r:
	m.StepsLeft = a - 1
	a0 = Fn5855(m, l0, l1, g, c+36, c+40)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		h = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	a2 = Fn5939(m, l0, l2, g, ai)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn5935(m, l0, l2, -1, 8473018)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn5936(m, l0, l2, 0, 1073741824, 8692703)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l2)+44))
	if aj == 0 {
		goto d
	}
	e = aj
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if ak == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	ax = 8611803
	if N == ax {
		goto u
	}
	if N == 0 {
		goto v
	}
	O = N
	P = ax
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if ay != ba {
		goto x
	}
	az = 1
	if ay != 0 {
		O = O + az
		P = P + az
		goto w
	}
	p = 1
e:
	if p == 0 {
		goto c
	}
y:
	m.StepsLeft = a - 1
	Fn5846(m, l0, e)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
c:
	aA = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if aA != 0 {
		e = aA
		goto s
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l2)+44))
	if aB == 0 {
		goto d
	}
	i = aB
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = *(*int32)(unsafe.Add(b, uint32(i)+36))
	if bc == 0 {
		goto A
	}
B:
	aF = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if aF != 0 {
		i = aF
		goto z
	}
d:
	m.StepsLeft = a - 1
	r = Fn5938(m, l0, l2, y, z)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if r == 0 {
		h = f
		goto b
	}
	bh = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	bi = Fn5940(m, l0, 17, bh, ai)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = bi
	m.StepsLeft = a - 1
	Fn5937(m, l0, l2, y, z)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if d == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if bl == 0 {
		u = d
		goto g
	}
	T = *(*int32)(unsafe.Add(b, uint32(d)+8))
	aG = 8490473
	if T == aG {
		goto C
	}
	if T == 0 {
		goto D
	}
	U = T
	V = aG
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if aH != bm {
		goto F
	}
	aI = 1
	if aH != 0 {
		U = U + aI
		V = V + aI
		goto E
	}
	s = 1
h:
	if s == 0 {
		u = d
		goto g
	}
	bn = *(*int32)(unsafe.Add(b, uint32(d)+36))
	W = *(*int32)(unsafe.Add(b, uint32(bn)+8))
	aJ = 8611803
	if W == aJ {
		goto G
	}
	if W == 0 {
		goto H
	}
	X = W
	Y = aJ
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if aK != bo {
		goto J
	}
	aL = 1
	if aK != 0 {
		X = X + aL
		Y = Y + aL
		goto I
	}
	t = 1
i:
	if t == 0 {
		u = d
		goto g
	}
	m.StepsLeft = a - 1
	bp = Fn5845(m, l0, d, 1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = bp
	aM = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if aM == 0 {
		goto f
	}
	u = aM
g:
	aN = 0
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = aN
	m.StepsLeft = a - 1
	br = Fn5831(m, c+44, aN, l2)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aO = 8695456
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = aO
	aP = *(*int32)(unsafe.Add(b, uint32(c)+44))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aP
	m.StepsLeft = a - 1
	Fn5839(m, l0, u, 3033, 2, aP, aO, 0, 8754587, c+16)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if aQ == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	m.T0[bu].(func(*base.Module, int32))(m, aQ)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
f:
	if y|z != 0 {
		goto K
	}
	aR = 0
L:
	h = aR
	goto b
p:
	g = Z
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = *(*int32)(unsafe.Add(b, uint32(g)+36))
	if aT == 0 {
		goto N
	}
O:
	ad = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if ad != 0 {
		g = ad
		goto M
	}
	goto q
N:
	v = *(*int32)(unsafe.Add(b, uint32(g)+8))
	aa = 8531931
	if v == aa {
		goto P
	}
	if v == 0 {
		goto Q
	}
	w = v
	x = aa
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ab != aU {
		goto S
	}
	ac = 1
	if ab != 0 {
		w = w + ac
		x = x + ac
		goto R
	}
	j = 1
j:
	if j != 0 {
		goto r
	}
	goto O
P:
	j = 1
	goto j
Q:
	j = 0
	goto j
S:
	j = 0
	goto j
a:
	m.StepsLeft = a
	return 0
t:
	A = *(*int32)(unsafe.Add(b, uint32(e)+8))
	al = 8531931
	if A == al {
		goto T
	}
	if A == 0 {
		goto U
	}
	B = A
	C = al
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if am != a6 {
		goto W
	}
	an = 1
	if am != 0 {
		B = B + an
		C = C + an
		goto V
	}
	k = 1
k:
	if k != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)+8))
	ao = 8576377
	if D == ao {
		goto X
	}
	if D == 0 {
		goto Y
	}
	E = D
	F = ao
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ap != a7 {
		goto aa
	}
	aq = 1
	if ap != 0 {
		E = E + aq
		F = F + aq
		goto Z
	}
	l = 1
l:
	if l != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+8))
	ar = 8437612
	if G == ar {
		goto ab
	}
	if G == 0 {
		goto ac
	}
	H = G
	I = ar
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if as != a8 {
		goto ae
	}
	at = 1
	if as != 0 {
		H = H + at
		I = I + at
		goto ad
	}
	n = 1
m:
	if n != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(e)+8))
	au = 8437602
	if J == au {
		goto af
	}
	if J == 0 {
		goto ag
	}
	K = J
	L = au
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if av != a9 {
		goto ai
	}
	aw = 1
	if av != 0 {
		K = K + aw
		L = L + aw
		goto ah
	}
	o = 1
n:
	if o == 0 {
		goto y
	}
	goto c
T:
	k = 1
	goto k
U:
	k = 0
	goto k
W:
	k = 0
	goto k
X:
	l = 1
	goto l
Y:
	l = 0
	goto l
aa:
	l = 0
	goto l
ab:
	n = 1
	goto m
ac:
	n = 0
	goto m
ae:
	n = 0
	goto m
af:
	o = 1
	goto n
ag:
	o = 0
	goto n
ai:
	o = 0
	goto n
u:
	p = 1
	goto e
v:
	p = 0
	goto e
x:
	p = 0
	goto e
aj:
	m.StepsLeft = a - 1
	be = Fn5841(m, l0, i)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto d
A:
	Q = *(*int32)(unsafe.Add(b, uint32(i)+8))
	aC = 8576377
	if Q == aC {
		goto ak
	}
	if Q == 0 {
		goto al
	}
	R = Q
	S = aC
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if aD != bd {
		goto an
	}
	aE = 1
	if aD != 0 {
		R = R + aE
		S = S + aE
		goto am
	}
	q = 1
o:
	if q != 0 {
		goto aj
	}
	goto B
ak:
	q = 1
	goto o
al:
	q = 0
	goto o
an:
	q = 0
	goto o
C:
	s = 1
	goto h
D:
	s = 0
	goto h
F:
	s = 0
	goto h
G:
	t = 1
	goto i
H:
	t = 0
	goto i
J:
	t = 0
	goto i
K:
	aR = r
	goto L
}
func Fn5962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aM, h, f, c, aN, aO, aP, e, aQ, i, j, k, l, aR, n int32
	var aS, L, N, O, P, Q, R, S, s, t, T, U, V, W, o, u int32
	var X, Y, Z, aa, v, w, ab, ac, x, y, z, ad, ae, A, B, C int32
	var af, aT, aU, aV, d, ag, ah, g, aW, D, ai, p, aX, aY, aj, aZ int32
	var a0, a1, a2, a3, a4, ak, a5, al, am, E, an, a6, a7, F, a8, a9 int32
	var ba, bb, ao, ap, bc, q, aq, bd, be, bf, bg, bh, bi, ar, bj, as int32
	var at, G, au, bk, bl, H, bm, bn, bo, bp, bq, br, bs, av, aw, bt int32
	var ax, bu, ay, az, aA, aB, bv, bw, r, bx, aC, by, bz, bA, bB, bC int32
	var bD, aD, bE, I, aE, aF, aG, bF, J, bG, bH, bI, bJ, bK, bL, aH int32
	var aI, bM, bN, bO, bP, bQ, bR, bS, aJ, bT, bU, bV, bW, aK, aL int32
	_, _, _, _, _, _, _, _, _ = a3, ba, bh, br, bC, bK, bO, bR, bV
	K = 0
	aM = m.G0
	h = aM - 16
	m.G0 = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l3 == K {
		goto g
	}
	e = l3
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	if i != 0 {
		goto i
	}
j:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ah - 2 {
	case 0, 19, 20, 21, 22:
		goto k
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		D = ag
		goto e
	case 2, 3, 12:
		g = 36
		goto b
	case 4, 5, 6:
		goto l
	case 13:
		goto m
	case 14:
		goto n
	case 15, 23:
		goto o
	case 24:
		goto p
	default:
	}
	if ah != 2000 {
		D = ag
		goto e
	}
p:
	g = 20
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	D = aW
e:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	m.StepsLeft = b - 1
	Fn5839(m, l0, D, 3069, 2, ai, p, p, 8755519, h)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aL = p
q:
	m.G0 = h + 16
	m.StepsLeft = b
	return aL
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	aO = Fn5084(m, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		e = aO
		goto h
	}
a:
	m.StepsLeft = b
	return 0
r:
	if 0 <= l2 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q != 1073741824 {
		goto t
	}
	ax = q
u:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ay = 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az <= ay {
		goto v
	}
	aA = az
w:
	m.StepsLeft = b - 1
	aB = Fn5086(m, bu, aA-1, ax)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	r = Fn5084(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	bA = Fn5082(m, aC, f, 0, by, bz, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bC = Fn5085(m, aC, bA, r)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if 0 < bE {
		goto x
	}
y:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	bO = Fn5087(m, bN, r, f, aB)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	bR = Fn5088(m, bQ, r, e, aB)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
c:
	aJ = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bT == aJ {
		goto z
	}
	aK = aJ
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = e
	aL = aK
	goto q
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	l = 0
	aR = m.G0
	n = aR - 16
	m.G0 = n
	if base.B2i32(i == l)|base.B2i32(j == l) != 0 {
		d = l
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aS == 0 {
		d = l
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	N = base.I32_rotl(L, int32(15))
	O = L ^ 15104
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P != 0 {
		goto B
	}
	V = N
	W = O
C:
	o = W * 9
	u = base.I32_rotl(V+o, int32(7)) * 5
	if k == 0 {
		x = u
		y = o
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		x = u
		y = o
		goto f
	}
	Y = X
	Z = u
	aa = o
	v = k + 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = (aa + Y&255) * 9
	ab = base.I32_rotl(w+Z, int32(7)) * 5
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ac != 0 {
		Y = ac
		Z = ab
		aa = w
		v = v + 1
		goto D
	}
	x = ab
	y = w
f:
	z = 0
	ad = y * 9
	ae = 5
	A = base.I32_rotl(x+ad, int32(7)) * ae
	B = A ^ ad + base.I32_rotl(A, int32(14))
	C = B ^ A + base.I32_rotl(B, int32(26))
	af = C ^ B + base.I32_rotl(C, ae)
	m.StepsLeft = b - 1
	aT = Fn5107(m, i, j, k, z, af^C+base.I32_rotl(af, int32(24)), n+12)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aU == z {
		d = z
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	d = aV
d:
	m.G0 = n + 16
	if d != 0 {
		goto r
	}
	goto j
B:
	Q = P
	R = N
	S = O
	s = j + 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = (S + Q&255) * 9
	T = base.I32_rotl(t+R, int32(7)) * 5
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if U != 0 {
		Q = U
		R = T
		S = t
		s = s + 1
		goto E
	}
	V = T
	W = t
	goto C
n:
	g = 32
	goto b
l:
	g = 16
	goto b
o:
	g = 24
	goto b
k:
	g = 12
	goto b
m:
	g = 52
	goto b
s:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	aj = Fn5087(m, aY, f, 0, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	a3 = Fn5082(m, a0, aj, e, a1, a2, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if a5 <= 0 {
		goto c
	}
	al = 0
	am = ak
	E = al
	an = al
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	F = *(*int32)(unsafe.Add(a, uint32(a7+E)))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+52))
	m.StepsLeft = b - 1
	ba = Fn5082(m, a6, aj, e, a8, a9, F)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ao = an + 1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if ao < bc {
		am = ap
		E = E + 4
		an = ao
		goto F
	}
	goto c
t:
	if q != 1 {
		ax = q - 1
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	bf = Fn5082(m, aq, f, 0, bd, be, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bh = Fn5085(m, aq, bf, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bj <= 0 {
		goto c
	}
	as = 0
	at = ar
	G = as
	au = as
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bl = *(*int32)(unsafe.Add(a, uint32(at)))
	H = *(*int32)(unsafe.Add(a, uint32(bl+G)))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+52))
	m.StepsLeft = b - 1
	bo = Fn5082(m, bk, f, 0, bm, bn, H)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	br = Fn5085(m, bq, bo, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = au + 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if av < bt {
		at = aw
		G = G + 4
		au = av
		goto G
	}
	goto c
v:
	aA = ay
	goto w
x:
	I = 0
	aE = aD
	aF = K
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bF = *(*int32)(unsafe.Add(a, uint32(aE)))
	J = *(*int32)(unsafe.Add(a, uint32(bF+I)))
	bG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(J)+52))
	m.StepsLeft = b - 1
	bI = Fn5082(m, aG, f, 0, bG, bH, J)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bK = Fn5085(m, aG, bI, r)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aH = aF + 1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aH < bM {
		I = I + 4
		aE = aI
		aF = aH
		goto H
	}
	goto y
z:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	bV = Fn5085(m, bU, f, e)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aK = 1
	goto A
}
func Fn6016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, v, h, w, i, X, x, Y, y, z, A, B, C, Z, aa, d int32
	var ab, ac, ad, ae, j, D, E, k, F, af, G, H, l, ag, ah, ai int32
	var aj, ak, I, J, n, al, K, L, N, am, O, an, P, Q, o, p int32
	var q, ao, r, s, t, e, R, S, ap, T, aq, f, u, ar, as, U int32
	var V, W, at, au, av, g, aw int32
	c = 0
	if l3 == 2 {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < ad {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ae != 3 {
		k = 0
		goto c
	}
	D = 1
	E = 2
	if base.B2i32(uint32(j-D) < uint32(E))|base.B2i32(uint32(j-115) < uint32(E)) != 0 {
		k = D
		goto c
	}
	k = base.B2i32(uint32(j-1500) < 100)
c:
	if k != 0 {
		goto a
	}
	if l4 == 1 {
		goto m
	}
	if l4 != 3 {
		l = 0
		goto d
	}
	G = 1
	H = 2
	if base.B2i32(uint32(l3-G) < uint32(H))|base.B2i32(uint32(l3-115) < uint32(H)) != 0 {
		l = G
		goto d
	}
	l = base.B2i32(uint32(l3-1500) < 100)
d:
	if l|base.B2i32(l3 == 89)|base.B2i32(l3 == 114) == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 2
	if l4 != 3 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l3
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+476)))
	ak = aj + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+476)) = uint16(ak)
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if I&32 != 0 {
		r = c
		s = c
		t = 0
		goto g
	}
	if l4 == 1 {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if J != 0 {
		o = J
		p = c
		q = 500
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if al == -554844497 {
		goto r
	}
s:
	L = l2 - 4
	if base.B2i32(L == 0)|base.B2i32(L == 19) != 0 {
		goto t
	}
	if l4 == 1 {
		goto u
	}
	O = 88
v:
	an = *(*int32)(unsafe.Add(a, uint32(n+O)))
	P = 0
	Q = an
w:
	o = P
	p = Q
	q = 4
h:
	ao = *(*int32)(unsafe.Add(a, uint32(q+l0)))
	r = o
	s = p
	t = ao
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e != 0 {
		goto x
	}
	U = c
	V = c
	W = 0
y:
	m.StepsLeft = b - 1
	at = Fn5487(m, r, s, t, l0, l1, l2, l3, l4, U, W, l5, l6, l7, l8, V, l9, l10)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if 0 <= at {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	g = 0
	m.StepsLeft = b - 1
	Fn5484(m, g, g, g, 1, g)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	m.StepsLeft = b
	return
k:
	if l0 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	v = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = v
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if w != 0 {
		goto z
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if X == -554844497 {
		goto A
	}
B:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+88))
	y = 0
	z = Y
C:
	A = y
	B = z
	C = 4
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	m.StepsLeft = b - 1
	Fn5484(m, A, B, Z, 1, l0+384)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	m.StepsLeft = b
	return
z:
	A = w
	B = h
	C = 500
	goto D
A:
	x = *(*int32)(unsafe.Add(a, uint32(i)+124))
	if x != 0 {
		y = x
		z = h
		goto C
	}
	goto B
b:
	m.StepsLeft = b
	return
l:
	d = 0
	m.StepsLeft = b - 1
	ab = Fn5487(m, d, d, d, d, l1, l2, l3, l4, d, d, l5, l6, l7, l8, d, l9, l10)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if 0 <= ab {
		goto a
	}
	goto i
m:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+478)))
	if 99 < uint32(F) {
		goto a
	}
	af = F + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+478)) = uint16(af)
	goto o
n:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+476)))
	if 100 <= uint32(ag) {
		goto E
	}
F:
	if l4 != 3 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if ai != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	goto f
E:
	if uint32(l4) < 3 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ah == 0 {
		goto a
	}
	goto F
p:
	if I&64 != 0 {
		r = c
		s = c
		t = 0
		goto g
	}
	goto q
r:
	K = *(*int32)(unsafe.Add(a, uint32(n)+124))
	if K != 0 {
		P = K
		Q = c
		goto w
	}
	goto s
t:
	if l4 == 1 {
		goto G
	}
	N = 112
H:
	am = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	o = 0
	p = am
	q = 108
	goto h
G:
	N = 116
	goto H
u:
	O = 84
	goto v
x:
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R != 0 {
		f = e
		u = R
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if S < 2 {
		f = e
		u = 0
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	T = *(*int32)(unsafe.Add(a, uint32(ap+S<<2-8)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f = T
	u = aq
j:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+32))
	as = *(*int32)(unsafe.Add(a, uint32(f)+28))
	U = u
	V = ar
	W = as
	goto y
}
func Fn6132(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, f, w, p, q, o, g, x, i, r, j, y, z, A, B, Q int32
	var R, S, C, T, s, U, V, W, d, X, D, E, Y, k, F, b int32
	var l, G, H, t, u, Z, aa, n, I, J, ab, ac, e, v, K, h int32
	var L, ad, N, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var O int64
	P = m.G0
	f = P - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	if w&524288 != 0 {
		goto i
	}
	p = 50000
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	o = *(*int32)(unsafe.Add(a, uint32(q)+20))
	g = *(*int32)(unsafe.Add(a, uint32(q)+16))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 26 <= uint32((x&223-65)&255) {
		goto k
	}
	if uint32(o) <= uint32(g) {
		goto f
	}
l:
	i = 1
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = g + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = 255
	z = 0
	if base.B2i32(base.B2i32(uint32((j-48)&y) < 10)|base.B2i32(uint32((j&223-65)&y) < 26)|base.B2i32(uint32(j-45) < 2) == z)&base.B2i32(j != 95) == z {
		goto n
	}
o:
	if base.B2i32(base.I32_extend8_s(j) <= 0)|base.B2i32(uint32(o) <= uint32(r)) != 0 {
		goto f
	}
	if uint32(p) < uint32(i) {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	m.StepsLeft = c - 1
	Fn5508(m, f, R, g, i)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = r
	U = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = U + i
	if C == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
b:
	m.G0 = f + 16
	m.StepsLeft = c
	return
i:
	p = 10000000
	goto j
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = c - 1
	d = Fn6024(m, l1, f+12)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	switch d - 47 {
	case 0, 15:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto s
	default:
	}
	if d == 32 {
		goto b
	}
s:
	D = int32(uint32(w)>>17) & 1
	if D == 0 {
		goto t
	}
	switch d - 47 {
	case 0, 15:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto u
	default:
	}
	if d == 32 {
		goto e
	}
u:
	if d <= 255 {
		goto v
	}
	m.StepsLeft = c - 1
	Y = Fn5047(m, d, 10401492)
	a = m.M
	c = m.StepsLeft
	if Y|base.B2i32(d == 12295)|(base.B2i32(uint32(d-19968) < 20902)|base.B2i32(uint32(d-12321) < 9)) != 0 {
		k = 1
		goto g
	}
e:
	k = 0
g:
	F = k
w:
	if base.B2i32(F == 0)|base.B2i32(d == 58) != 0 {
		goto b
	}
	b = d
	l = 0
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch b - 47 {
	case 0, 15:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto y
	default:
	}
	if b == 32 {
		goto h
	}
y:
	if D == 0 {
		goto z
	}
	switch b - 47 {
	case 0, 15:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto A
	default:
	}
	if b == 32 {
		goto d
	}
A:
	if b <= 255 {
		goto B
	}
	u = 1
	m.StepsLeft = c - 1
	Z = Fn5047(m, b, 10401492)
	a = m.M
	c = m.StepsLeft
	if Z|base.B2i32(b == 12295)|(base.B2i32(uint32(b-19968) < 20902)|base.B2i32(uint32(b-12321) < 9)) != 0 {
		e = u
		goto a
	}
	m.StepsLeft = c - 1
	aa = Fn5047(m, b, 10401976)
	a = m.M
	c = m.StepsLeft
	if aa != 0 {
		e = u
		goto a
	}
	n = u
C:
	I = b - 45
	if int32(1)<<(uint(I)%32)&8195 != 0 {
		goto D
	}
	J = 0
E:
	if base.B2i32(b == 95)|J != 0 {
		e = n
		goto a
	}
	if 256 <= b {
		goto F
	}
	if b == 183 {
		e = n
		goto a
	}
d:
	e = 0
a:
	if base.B2i32(e == 0)|base.B2i32(b == 58) != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l <= v^2147483647 {
		goto G
	}
	K = 0
H:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ad == 10 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = af + 1
J:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v + L
	m.StepsLeft = c - 1
	ag = Fn6024(m, l1, f+12)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	b = ag
	l = l + K
	goto x
k:
	if x != 95 {
		goto f
	}
	if uint32(g) < uint32(o) {
		goto l
	}
	goto f
n:
	A = 1
	B = i + A
	if uint32(g+B-A) < uint32(o) {
		i = B
		goto m
	}
	goto o
p:
	m.StepsLeft = c - 1
	Fn6018(m, l1, 110, 8554245)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
		goto b
	}
c:
	m.StepsLeft = c
	return
q:
	m.StepsLeft = c - 1
	Fn6013(m, l1)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto r
t:
	switch d - 47 {
	case 0, 15:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto K
	default:
	}
	if d == 32 {
		goto e
	}
K:
	E = 1
	if base.B2i32(d == 58)|base.B2i32(uint32(d&-33-65) < 26)|(base.B2i32(d == 95)|base.B2i32(uint32(d-65536) < 917504))|(base.B2i32(uint32(d-65008) < 526)|base.B2i32(uint32(d-63744) < 1232)|(base.B2i32(uint32(d-12289) < 43007)|base.B2i32(uint32(d-11264) < 1008)))|(base.B2i32(d&-2 == 8204)|base.B2i32(uint32(d-8304) < 288)|(base.B2i32(uint32(d-895) < 7297)|base.B2i32(uint32(d-880) < 14))|(base.B2i32(uint32(d-248) < 520)|base.B2i32(uint32(d-192) < 23))) != 0 {
		k = E
		goto g
	}
	if 31 <= uint32(d-216) {
		goto e
	}
	k = E
	goto g
v:
	if base.B2i32(uint32(d-192) < 23)|base.B2i32(uint32(d&-33-65) < 26)|(base.B2i32(uint32(d-216) < 31)|base.B2i32(247 < d)) != 0 {
		k = 1
		goto g
	}
	F = base.B2i32(d == 95) | base.B2i32(d == 58)
	goto w
L:
	if p < l {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.StepsLeft = c - 1
	Fn5508(m, f, aj, al+(g-W), l)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	if 4294967295 < uint64(O) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn6013(m, l1)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto b
h:
	goto L
z:
	switch b - 47 {
	case 0, 15:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto N
	default:
	}
	if b == 32 {
		goto d
	}
N:
	G = 1
	H = 2
	if base.B2i32(uint32(b-48) < 11)|base.B2i32(uint32(b&-33-65) < 26)|(base.B2i32(b == 95)|base.B2i32(uint32(b-45) < uint32(H)))|(base.B2i32(b == 183)|base.B2i32(uint32(b-65536) < 917504)|(base.B2i32(uint32(b-65008) < 526)|base.B2i32(uint32(b-63744) < 1232)))|(base.B2i32(uint32(b-12289) < 43007)|base.B2i32(uint32(b-11264) < 1008)|(base.B2i32(uint32(b-8304) < 288)|base.B2i32(uint32(b-8255) < uint32(H)))|(base.B2i32(b&-2 == 8204)|base.B2i32(uint32(b-895) < 7297)|(base.B2i32(uint32(b-248) < 646)|base.B2i32(uint32(b-192) < 23)))) != 0 {
		e = G
		goto a
	}
	if 31 <= uint32(b-216) {
		goto d
	}
	e = G
	goto a
B:
	t = 1
	if base.B2i32(uint32(b-192) < 23)|base.B2i32(uint32(b&-33-65) < 26)|(base.B2i32(uint32(b-48) < 10)|base.B2i32(247 < b)) != 0 {
		e = t
		goto a
	}
	if 31 <= uint32(b-216) {
		n = t
		goto C
	}
	e = t
	goto a
D:
	J = base.B2i32(uint32(I) <= 13)
	goto E
F:
	m.StepsLeft = c - 1
	ab = Fn5047(m, b, 10401900)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		e = n
		goto a
	}
	m.StepsLeft = c - 1
	ac = Fn5047(m, b, 10402040)
	a = m.M
	c = m.StepsLeft
	if ac != 0 {
		e = n
		goto a
	}
	goto d
G:
	K = v
	goto H
I:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = N
	ae = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ae + N
	goto J
M:
	m.StepsLeft = c - 1
	Fn6018(m, l1, 110, 8554245)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn6340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, N, r, O, P, b, l, Q, R, S, T, s, U, t, u, h int32
	var V, W, X, v, Y, w, x, y, z, A, Z, B, g, aa, C, D int32
	var ab int32
	var n, e, ac, ad, E, i, f, j, ae, af, F, G, ag, ah, H, I int64
	var J, k, K, o, L, p, d int64
	if l2 == 2 {
		goto e
	}
	n = base.I64_extend_i32_s(l1)
	e = -1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(P)))
	if b == 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(l != 31153)&base.B2i32(l != 7247) != 0 {
		d = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch Q + 5 {
	case 0, 5:
		goto f
	default:
		d = e
	}
a:
	if 0 <= d {
		goto g
	}
h:
	m.StepsLeft = c
	return -1
g:
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(d)
	m.StepsLeft = c
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if q != 0 {
		goto i
	}
	r = 0
j:
	m.StepsLeft = c - 1
	Fn3057(m, 0, r, 8, 2, 1, 6, 8579817, 0)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto k
	}
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = N
	goto j
k:
	m.StepsLeft = c
	return 0
f:
	if 1 < uint32(l2) {
		d = e
		goto a
	}
	if l2 != 0 {
		goto l
	}
	i = 0
m:
	if base.B2i32(n < 0-i)|base.B2i32(i^9223372036854775807 < n) != 0 {
		d = e
		goto a
	}
	f = i + n
	if l == 7247 {
		goto n
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if f < G {
		d = e
		goto a
	}
	p = f - G
c:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
o:
	d = f
	goto a
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		goto p
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+96))
	E = ad
q:
	i = E + ac
	goto m
p:
	E = 0
	goto q
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	K = base.I64_extend_i32_u(C)
	if k < K {
		goto r
	}
	o = K
s:
	D = base.I32_wrap_i64(o)
	*(*int32)(unsafe.Add(a, uint32(b))) = C - D
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + D
	L = o & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J + L
	p = k - L
	goto c
t:
	u = 0
	h = -1
	if b == u {
		g = h
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V != 7247 {
		g = h
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch W + 5 {
	case 0, 5:
		goto u
	default:
		g = h
	}
b:
	if g == -1 {
		d = e
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	I = f - H
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa != 7247 {
		p = I
		goto c
	}
	J = H
	k = I
	goto d
n:
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 1 {
		goto v
	}
	if f < j {
		goto t
	}
	J = j
	k = f - j
	goto d
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c - 1
	af = Fn10423(m, T, f-(j+ae), 1)
	a = m.M
	c = m.StepsLeft
	if af == -1 {
		d = e
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s != 0 {
		goto w
	}
x:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	goto o
w:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U != -4 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto x
y:
	m.StepsLeft = c - 1
	Fn10608(m, s)
	a = m.M
	c = m.StepsLeft
	goto z
u:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	ah = Fn10423(m, X, ag, 0)
	a = m.M
	c = m.StepsLeft
	if ah == -1 {
		g = h
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Y == 7247 {
		goto A
	}
	x = u
	y = 88
B:
	*(*int32)(unsafe.Add(a, uint32(y+b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A != 0 {
		goto C
	}
D:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	g = z
	goto b
A:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = -1
	y = 48
	goto B
C:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != -4 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto D
E:
	m.StepsLeft = c - 1
	Fn10608(m, A)
	a = m.M
	c = m.StepsLeft
	goto F
r:
	o = k
	goto s
}
func Fn6407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, g, h, i, x, y, j, o, c, at, T, U, au, av, V int32
	var W, z, aw, ax, X, Y, d, Z, ay, aa, ab, A, e, ac, B, az int32
	var C, aA, ad, aB, D, E, F, G, H, p, I, q, r, ae, J, af int32
	var f, K, L, ag, N, ah, O, ai, aj, ak, al, am, P, s, Q, R int32
	var t, aC, aD, u, an, v, ao, k, aE, w, ap, aF, S, aG, aq, ar int32
	var as int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(l) < uint32(n) {
		g = l
	} else {
		g = n
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(h) < uint32(i) {
		x = h
	} else {
		x = i
	}
	y = g + x
	if uint32(i) < uint32(h) {
		j = h
	} else {
		j = i
	}
	if uint32(n) < uint32(l) {
		o = l
	} else {
		o = n
	}
	m.StepsLeft = a - 1
	c = Fn6400(m, j, o)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		m.StepsLeft = a
		return 0
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+8))
	U = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(b, uint32(l1)))
	V = 1
	W = U + (au + av) - V
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(b, uint32(l0)))
	X = z + (aw + ax) - V
	if g != z {
		Y = o + j + T
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			Z = X + d
			if g-z == d {
				break
			}
			ay = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
			*(*uint8)(unsafe.Add(b, uint32(d+(Y-1)))) = uint8(ay)
			d = d - 1
			continue
			break
		}
		D = 0
		E = Z
		F = W
		G = d + Y - 1
	} else {
		aa = o + j + T
		ab = 0
		A = ab
		e = ab
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			ac = W + e
			if e != g-U {
				B = 0
				az = int32(*(*int8)(unsafe.Add(b, uint32(ac))))
				C = A + az
				aA = base.B2i32(B < C)
				if B < C {
					ad = 10
				} else {
					ad = B
				}
				aB = ad - C
				*(*uint8)(unsafe.Add(b, uint32(e+(aa-1)))) = uint8(aB)
				A = aA
				e = e - 1
				continue
			}
			break
			break
		}
		D = A
		E = X
		F = ac
		G = e + aa - 1
	}
	if uint32(y) < 4 {
		ai = D
		aj = E
		ak = 0
		al = F
		am = G
	} else {
		H = D
		p = E
		I = 0
		q = F
		r = G
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			ae = I + 4
			if uint32(y) < uint32(ae) {
				ai = H
				aj = p
				ak = I
				al = q
				am = r
				break
			}
			J = 3
			af = *(*int32)(unsafe.Add(b, uint32(p-J)))
			f = 16711935
			K = 8
			L = 24
			ag = *(*int32)(unsafe.Add(b, uint32(q-J)))
			N = base.I32_rotr(af&f, K) | base.I32_rotr(af, L)&f - (H + (base.I32_rotr(ag&f, K) | base.I32_rotr(ag, L)&f))
			ah = int32(uint32(N)>>7)&16843009*-6 + N&252645135
			*(*int32)(unsafe.Add(b, uint32(r-J))) = base.I32_rotr(ah&f, K) | base.I32_rotr(ah, L)&f
			O = 4
			H = int32(uint32(N) >> 31)
			p = p - O
			I = ae
			q = q - O
			r = r - O
			continue
			break
		}
	}
	P = ai
	s = aj
	Q = y - ak
	R = al
	t = am
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if Q != 0 {
			aC = int32(*(*int8)(unsafe.Add(b, uint32(s))))
			aD = int32(*(*int8)(unsafe.Add(b, uint32(R))))
			u = aC - (P + aD)
			if u < 0 {
				an = u + 10
			} else {
				an = u
			}
			*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(an)
			v = 1
			P = int32(uint32(u) >> 31)
			s = s - v
			Q = Q - v
			R = R - v
			t = t - v
			continue
		}
		break
		break
	}
	if h == i {
	} else {
		ao = P
		k = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if x-j == k {
				break
			}
			aE = int32(*(*int8)(unsafe.Add(b, uint32(s+k))))
			w = aE - ao
			if w < 0 {
				ap = w + 10
			} else {
				ap = w
			}
			*(*uint8)(unsafe.Add(b, uint32(k+t))) = uint8(ap)
			ao = int32(uint32(w) >> 31)
			k = k - 1
			continue
			break
		}
	}
	aF = *(*int32)(unsafe.Add(b, uint32(c)+8))
	S = aF
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		aG = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
		if aG != 0 {
			break
		}
		aq = *(*int32)(unsafe.Add(b, uint32(c)))
		if uint32(aq) < 2 {
			break
		}
		ar = 1
		*(*int32)(unsafe.Add(b, uint32(c))) = aq - ar
		as = S + ar
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = as
		S = as
		continue
		break
	}
	m.StepsLeft = a
	return c
}
func Fn6434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, d, D, Y, Z, aa, ab, n, ac, ad, ae, E, af, o, ag int32
	var F, p, ah, q, ai, G, h, aj, ak, al, r, s, am, an, t, u int32
	var ao, ap, v, aq, ar, as, f, at, au, i, av, aw, ax, g, w, x int32
	var H, I, J, ay, K, y, az, aA, aB, L, z, e, N, aC, j, aD int32
	var aE, A, aF, aG, aH, aI, O, aJ, aK, P, aL, aM, aN, k, aO, aP int32
	var aQ, Q, R, aR, B, l, S, T, U, C, V, W, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0 int32
	_, _, _ = az, aF, aV
	X = m.G0
	c = X - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = base.B2i32(D == 1)
	if D == 1 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	aa = Fn6408(m, d, Z)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[92]))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	E = Fn6410(m, d, ad, ae, 1)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	q = *(*int32)(unsafe.Add(a, _consts[93]))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	G = 1
	m.StepsLeft = b - 1
	h = Fn6398(m, G, G, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = 5
	*(*uint8)(unsafe.Add(a, uint32(ak)+1)) = uint8(al)
	if uint32(F) < uint32(l1) {
		goto f
	}
	r = F
g:
	if E == -1 {
		goto h
	}
	t = c + 12
	u = *(*int32)(unsafe.Add(a, _consts[93]))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	m.StepsLeft = b - 1
	Fn6433(m, t, 10)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	v = c + 8
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn6433(m, v, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	f = Fn6418(m, as, h, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, v)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = i
	w = aw
	x = ax
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ay != 0 {
		goto k
	}
	K = g
l:
	y = K
c:
	m.StepsLeft = b - 1
	az = Fn6430(m, av, y, t, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, v)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	L = 3
m:
	z = r + 1
	e = L
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N&1 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+8)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = c + 12
	m.StepsLeft = b - 1
	aF = Fn6423(m, aE, j, A, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	O = Fn6412(m, aH, aI, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, A)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	m.StepsLeft = b - 1
	P = Fn6418(m, O, h, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, A)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	k = Fn6417(m, P, aN, e+1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(e) < uint32(Q) {
		goto q
	}
	R = Q
r:
	aR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	B = aR
	l = aQ + R
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		C = 1
		goto t
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if S == 0 {
		goto u
	}
	U = 1
	C = base.B2i32(l == U) & base.B2i32(S == U)
t:
	if base.B2i32(C == 0)|base.B2i32(uint32(z) <= uint32(e)) != 0 {
		N = C
		goto o
	}
	V = e * 3
	if uint32(V) < uint32(z) {
		goto v
	}
	W = z
w:
	e = W
	goto n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return Y ^ 1
d:
	m.StepsLeft = b - 1
	Fn6401(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[93]))
		ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = ac + 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = n
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn6401(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto b
f:
	r = l1
	goto g
h:
	s = *(*int32)(unsafe.Add(a, _consts[92]))
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = am + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = an
	goto m
j:
	if 214748364 < g {
		y = i
		goto c
	}
	H = g * 10
	I = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if I^2147483647 < H {
		y = i
		goto c
	}
	J = 1
	g = H + I
	w = w - J
	x = x + J
	goto i
k:
	K = 0 - g
	goto l
p:
	m.StepsLeft = b - 1
	Fn6401(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	aV = Fn6423(m, aT, aU, l0, r)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+12)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+8)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+4)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
q:
	R = e
	goto r
u:
	T = 1
	B = B + T
	l = l - T
	goto s
v:
	W = V
	goto w
}
func Fn6486(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, y, z, ac, e, A, n, h, i, ad, B, C, o, p int32
	var D, E, ae, af, F, j, G, k, H, ag, ah, I, ai, J, aj, ak int32
	var K, al, f, q, r, am, an, L, N, O, ao, ap, aq, ar, P, Q int32
	var as, R, s, at, au, av, aw, S, l, ax, t, u, v, w, ay, x int32
	var T, az, aA, aB, aC, aD, aE, aF, U, aG, aH, aI, V, W, X, Y int32
	var Z, aJ, aa, ab, aK, aL int32
	g = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y-3) <= 4294967293 {
		goto l
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto m
	}
	I = A
n:
	switch I&255 - 4 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	J = 1
	m.StepsLeft = b - 1
	aj = Fn703(m, e, d+-8, d+-12, J)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto q
	}
r:
	f = 0
b:
	q = 1
	if y == q {
		x = q
		goto c
	}
	r = l0 - -64
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch am - 1 {
	case 0:
		L = q
		N = 0
		goto g
	default:
	case 3:
		goto s
	}
	O = 2
	m.StepsLeft = b - 1
	ao = Fn696(m, r, d+-16, O)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto t
	}
	t = 9
	u = r
	v = 1
	w = O
h:
	m.StepsLeft = b - 1
	Fn672(m, t, w, 0, v, u)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	az = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	m.StepsLeft = b - 1
	aB = Fn6474(m, d+-20, d+-4, f, az, aA)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aE < 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 <= U {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 2, 8604362, d+-48)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	if f != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6401(m, d+-20)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
t:
	x = 0
	goto c
l:
	z = 1
	m.StepsLeft = b - 1
	Fn671(m, z, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		t = z
		u = g
		v = g
		w = g
		goto h
	}
a:
	m.StepsLeft = b
	return
q:
	aq = *(*int32)(unsafe.Add(a, _consts[94]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P == 10 {
		goto x
	}
	R = e
	s = P
y:
	switch s {
	case 0:
		S = 8510066
		goto j
	default:
	case 2:
		goto z
	case 3:
		goto A
	case 8:
		goto B
	}
	m.StepsLeft = b - 1
	aw = Fn667(m, s)
	a = m.M
	b = m.StepsLeft
	l = aw
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	m.StepsLeft = b - 1
	Fn678(m, 1, 8499447, d+-32)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	t = 1
	u = e
	v = 0
	w = J
	goto h
o:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = K
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = al
	f = K
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ai
	goto r
m:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, _consts[94]))
	if h == 0 {
		f = n
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if i == h {
		f = n
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ad&1 != 0 {
		goto C
	}
	F = i
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == h)
	if j == h {
		k = G
		goto f
	}
	if j != 0 {
		F = j
		goto D
	}
	k = G
f:
	H = k
E:
	if H != 0 {
		goto F
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	I = ah
	goto n
C:
	B = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if B == 0 {
		goto G
	}
	C = B + 1
	o = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = C - 1
	D = 0
	E = base.B2i32(p != D)
	if p == D {
		k = E
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+288))
	af = *(*int32)(unsafe.Add(a, uint32(ae+o)))
	if af != h {
		C = p
		o = o + 4
		goto H
	}
	k = E
	goto f
G:
	H = 0
	goto E
F:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	f = ag
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = N
	x = L
	goto c
s:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	L = 0
	N = an
	goto g
x:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	s = as
	goto y
j:
	l = S
	goto e
A:
	S = 8535465
	goto j
z:
	l = 8542427
	goto e
B:
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	l = av + 16
	goto e
w:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(aI-8)))
	if x != 0 {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aa = U
	ab = aJ
J:
	m.StepsLeft = b - 1
	aK = Fn6410(m, V, ab, aa, 1)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto K
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	goto d
u:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 1, 8604362, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
I:
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if uint32(Y) < uint32(W) {
		goto L
	}
	Z = Y
M:
	aa = Z
	ab = X
	goto J
L:
	Z = W
	goto M
K:
	m.StepsLeft = b - 1
	Fn6401(m, d+-20)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn6755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, v, w, x, y, z, A, B, C, D, E, F, h, G, H int32
	var i, I, j, J, K, L, N, O, k, P, Q, R, l, S, T, f int32
	var U, V, W, X, Y, Z, aa, ab, n, ac, ad, ae, o, af, ag, ah int32
	var p, ai, q, aj, ak, al, am, an, ao, ap, aq, r, ar, s, as, at int32
	var au, av, aw, ax, ay, t, az, aA, aB, u, aC, aD, g, aE, aF, aG int32
	var d int32
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto h
	}
	m.StepsLeft = b - 1
	ad = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto i
	}
	o = c
j:
	d = o
b:
	m.StepsLeft = b
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
d:
	c = c + 1
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	m.StepsLeft = b - 1
	ao = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		d = l2
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	s = Fn6665(m, aq, r, ar-r)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	au = *(*int32)(unsafe.Add(a, uint32(at)+28))
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = s
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+28))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = c
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ax&16 == 0 {
		goto l
	}
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t)+44)))
	if az&1 != 0 {
		goto n
	}
	u = t
o:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l0, u, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	if g == 0 {
		goto p
	}
	base.MemoryFill(m, g, int32(0), int32(48))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	m.StepsLeft = b
	return c + 1
e:
	m.StepsLeft = b - 1
	af = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = l2
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	q = Fn6665(m, ah, p, ai-p)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = q
	am = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	an = *(*int32)(unsafe.Add(a, uint32(am)+28))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3432
	m.StepsLeft = b
	return c + 1
f:
	if e == 62 {
		goto k
	}
	if e != 32 {
		goto d
	}
	goto e
h:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 13 < uint32(e) {
		goto f
	}
	if e != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	v = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		d = l2
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if x == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	X = Fn6754(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		d = l2
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, Z, c, 45)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ac | 1
	goto d
q:
	if int32(1)<<(uint(e)%32)&13824 == 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
r:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = b - 1
	Fn6730(m, B, E, 14)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = G | 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	j = Fn6665(m, H, i, I-i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+28))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = j
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if N&16 == 0 {
		goto s
	}
t:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if P&1 != 0 {
		goto u
	}
	l = k
v:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto w
	}
	base.MemoryFill(m, f, int32(0), int32(48))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	m.StepsLeft = b
	return l2
s:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = R
	goto v
w:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if V != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
i:
	o = l2
	goto j
l:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = aB
	goto o
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aF != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn6885(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, d, e, K, n, o, p, L, N, O, P, Q, q, r, R, S int32
	var k, l, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, f, ak, i, s, t, u, v, al, am, an, ao, g, ap int32
	var aq, w, ar, as, x, y, h, j, at, z, A, B, C, au, D, av int32
	var aw, E, ax, F, G, H, I, ay, az, aA, aB, c int32
	_, _ = Q, aj
	J = m.G0
	d = J - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if K&1 != 0 {
		goto g
	}
	switch e - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto e
	case 3:
		goto j
	case 4:
		goto k
	default:
	}
	switch e - 88 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if e == 101 {
		goto n
	}
	if e != 138 {
		goto e
	}
	m.StepsLeft = b - 1
	X = Fn6881(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
d:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if az == 0 {
		goto o
	}
p:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+144)) = 3
	c = 1
	goto b
q:
	F = i - 18
	if int32(1)<<(uint(F)%32)&4210721 != 0 {
		goto r
	}
	G = 0
s:
	if G != 0 {
		c = f
		goto b
	}
	H = i - 168
	if int32(1)<<(uint(H)%32)&272629761 != 0 {
		goto t
	}
	I = 0
u:
	if base.B2i32(i == 55)|I != 0 {
		c = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 11)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = f
	goto b
c:
	c = 1
	goto b
g:
	if e == 89 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
v:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
y:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Q = Fn2339(m, P)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r != 0 {
		goto z
	}
	k = 0
A:
	l = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		c = l
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if U == 89 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3530
	c = l
	goto b
w:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	L = *(*int32)(unsafe.Add(a, uint32(p+o<<2-4)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if L != N {
		goto y
	}
	goto x
a:
	m.StepsLeft = b
	return 0
z:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = *(*int32)(unsafe.Add(a, uint32(R+r<<2-4)))
	k = S
	goto A
B:
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V == 2 {
		c = l
		goto b
	}
	goto C
e:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
i:
	g = d + 8
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	m.StepsLeft = b - 1
	w = Fn6735(m, l1, g, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w
	if w != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x
	j = x
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(j) < uint32(at) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != 0 {
		goto F
	}
	E = 0
G:
	if E == as {
		goto c
	}
	goto e
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	al = *(*int32)(unsafe.Add(a, uint32(v+u<<2-4)))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == am {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ao)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
l:
	m.StepsLeft = b - 1
	ag = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
m:
	m.StepsLeft = b - 1
	ae = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
n:
	m.StepsLeft = b - 1
	ac = Fn6889(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
	goto b
k:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 33)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	Z = Fn6915(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	goto d
H:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aj = Fn2339(m, ai)
	a = m.M
	b = m.StepsLeft
	f = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if ak&2 == 0 {
		c = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	s = i - 100
	if base.B2i32(24 < uint32(s))|base.B2i32(int32(1)<<(uint(s)%32)&16810081 == 0) != 0 {
		goto q
	}
	c = f
	goto b
E:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j+y))))
	A = z - 9
	B = 0
	if base.B2i32(23 < uint32(A))|base.B2i32(int32(1)<<(uint(A)%32)&8388635 == B) == B {
		goto I
	}
	C = h
J:
	h = C
	j = j + 1
	goto D
I:
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(z)
	C = h + 1
	goto J
F:
	m.StepsLeft = b - 1
	D = Fn6914(m, l0, g)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = D
	if D != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = aw
	goto G
r:
	G = base.B2i32(uint32(F) <= 22)
	goto s
t:
	I = base.B2i32(uint32(H) <= 28)
	goto u
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto p
}
func Fn6965(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, aU, aV, aW, f, g, aX, aY, aZ, h, i, a0, a1, a2, j int32
	var k, a3, a4, a5, l, n, a6, a7, a8, o, p, a9, ba, bb, q, r int32
	var bc, bd, be, s, t, bf, bg, bh, u, v, bi, bj, bk, w, x, bl int32
	var bm, bn, y, z, bo, bp, bq, A, B, br, bs, bt, C, D, bu, bv int32
	var bw, E, F, bx, by, bz, G, H, bA, bB, bC, I, J, bD, bE, bF int32
	var K, L, bG, bH, bI, N, O, bJ, bK, bL, P, Q, bM, bN, bO, R int32
	var S, bP, bQ, bR, T, U, bS, bT, bU, V, W, bV, bW, bX, X, Y int32
	var bY, bZ, b0, Z, aa, b1, b2, b3, ab, ac, b4, b5, b6, ad, ae, b7 int32
	var b8, b9, af, ag, ca, cb, cc, ah, ai, cd, ce, cf, aj, ak, cg, ch int32
	var ci, al, am, cj, ck, cl, an, ao, cm, cn, co, ap, aq, cp, cq, cr int32
	var ar, as, cs, ct, cu, at, au, cv, cw, cx, av, aw, cy, cz, cA, ax int32
	var ay, cB, cC, cD, az, aA, cE, cF, cG, aB, aC, cH, cI, cJ, aD, aE int32
	var cK, cL, cM, aF, aG, cN, cO, cP, aH, aI, cQ, cR, cS, aJ, aK, cT int32
	var cU, cV, aL, aM, cW, cX, cY, aN, aO, cZ, c0, c1, aP, aQ, c2, c3 int32
	var c4, aR, aS, c5, c6, c7, aT, c, c8 int32
	d = 1
	e = 6
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == aU {
		aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		m.StepsLeft = b - 1
		aW = Fn2579(m, 8410669, aV, e)
		a = m.M
		b = m.StepsLeft
		f = aW
	} else {
		f = 0
	}
	if f != 0 {
		c = d
	} else {
		g = 14
		aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		if g == aX {
			aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			m.StepsLeft = b - 1
			aZ = Fn2579(m, 8421902, aY, g)
			a = m.M
			b = m.StepsLeft
			h = aZ
		} else {
			h = 0
		}
		if h != 0 {
			c = d
		} else {
			i = 5
			a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			if i == a0 {
				a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				m.StepsLeft = b - 1
				a2 = Fn2579(m, 8496838, a1, i)
				a = m.M
				b = m.StepsLeft
				j = a2
			} else {
				j = 0
			}
			if j != 0 {
				c = d
			} else {
				k = 5
				a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				if k == a3 {
					a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
					m.StepsLeft = b - 1
					a5 = Fn2579(m, 8514491, a4, k)
					a = m.M
					b = m.StepsLeft
					l = a5
				} else {
					l = 0
				}
				if l != 0 {
					c = d
				} else {
					n = 4
					a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
					if n == a6 {
						a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
						m.StepsLeft = b - 1
						a8 = Fn2579(m, 8444667, a7, n)
						a = m.M
						b = m.StepsLeft
						o = a8
					} else {
						o = 0
					}
					if o != 0 {
						c = d
					} else {
						p = 7
						a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
						if p == a9 {
							ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
							m.StepsLeft = b - 1
							bb = Fn2579(m, 8467339, ba, p)
							a = m.M
							b = m.StepsLeft
							q = bb
						} else {
							q = 0
						}
						if q != 0 {
							c = d
						} else {
							r = 7
							bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
							if r == bc {
								bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
								m.StepsLeft = b - 1
								be = Fn2579(m, 8421909, bd, r)
								a = m.M
								b = m.StepsLeft
								s = be
							} else {
								s = 0
							}
							if s != 0 {
								c = d
							} else {
								t = 7
								bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
								if t == bf {
									bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
									m.StepsLeft = b - 1
									bh = Fn2579(m, 8594335, bg, t)
									a = m.M
									b = m.StepsLeft
									u = bh
								} else {
									u = 0
								}
								if u != 0 {
									c = d
								} else {
									v = 5
									bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
									if v == bi {
										bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
										m.StepsLeft = b - 1
										bk = Fn2579(m, 8476913, bj, v)
										a = m.M
										b = m.StepsLeft
										w = bk
									} else {
										w = 0
									}
									if w != 0 {
										c = d
									} else {
										x = 8
										bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
										if x == bl {
											bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
											m.StepsLeft = b - 1
											bn = Fn2579(m, 8544969, bm, x)
											a = m.M
											b = m.StepsLeft
											y = bn
										} else {
											y = 0
										}
										if y != 0 {
											c = d
										} else {
											z = 5
											bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
											if z == bo {
												bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
												m.StepsLeft = b - 1
												bq = Fn2579(m, 8467526, bp, z)
												a = m.M
												b = m.StepsLeft
												A = bq
											} else {
												A = 0
											}
											if A != 0 {
												c = d
											} else {
												B = 7
												br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
												if B == br {
													bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
													m.StepsLeft = b - 1
													bt = Fn2579(m, 8427024, bs, B)
													a = m.M
													b = m.StepsLeft
													C = bt
												} else {
													C = 0
												}
												if C != 0 {
													c = d
												} else {
													D = 7
													bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
													if D == bu {
														bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
														m.StepsLeft = b - 1
														bw = Fn2579(m, 8544818, bv, D)
														a = m.M
														b = m.StepsLeft
														E = bw
													} else {
														E = 0
													}
													if E != 0 {
														c = d
													} else {
														F = 5
														bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
														if F == bx {
															by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
															m.StepsLeft = b - 1
															bz = Fn2579(m, 8473520, by, F)
															a = m.M
															b = m.StepsLeft
															G = bz
														} else {
															G = 0
														}
														if G != 0 {
															c = d
														} else {
															H = 3
															bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
															if H == bA {
																bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																m.StepsLeft = b - 1
																bC = Fn2579(m, 8467949, bB, H)
																a = m.M
																b = m.StepsLeft
																I = bC
															} else {
																I = 0
															}
															if I != 0 {
																c = d
															} else {
																J = 9
																bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																if J == bD {
																	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																	m.StepsLeft = b - 1
																	bF = Fn2579(m, 8489320, bE, J)
																	a = m.M
																	b = m.StepsLeft
																	K = bF
																} else {
																	K = 0
																}
																if K != 0 {
																	c = d
																} else {
																	L = 8
																	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																	if L == bG {
																		bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																		m.StepsLeft = b - 1
																		bI = Fn2579(m, 8593894, bH, L)
																		a = m.M
																		b = m.StepsLeft
																		N = bI
																	} else {
																		N = 0
																	}
																	if N != 0 {
																		c = d
																	} else {
																		O = 7
																		bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																		if O == bJ {
																			bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																			m.StepsLeft = b - 1
																			bL = Fn2579(m, 8545002, bK, O)
																			a = m.M
																			b = m.StepsLeft
																			P = bL
																		} else {
																			P = 0
																		}
																		if P != 0 {
																			c = d
																		} else {
																			Q = 4
																			bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																			if Q == bM {
																				bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																				m.StepsLeft = b - 1
																				bO = Fn2579(m, 8569809, bN, Q)
																				a = m.M
																				b = m.StepsLeft
																				R = bO
																			} else {
																				R = 0
																			}
																			if R != 0 {
																				c = d
																			} else {
																				S = 5
																				bP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																				if S == bP {
																					bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																					m.StepsLeft = b - 1
																					bR = Fn2579(m, 8551950, bQ, S)
																					a = m.M
																					b = m.StepsLeft
																					T = bR
																				} else {
																					T = 0
																				}
																				if T != 0 {
																					c = d
																				} else {
																					U = 8
																					bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																					if U == bS {
																						bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																						m.StepsLeft = b - 1
																						bU = Fn2579(m, 8529683, bT, U)
																						a = m.M
																						b = m.StepsLeft
																						V = bU
																					} else {
																						V = 0
																					}
																					if V != 0 {
																						c = d
																					} else {
																						W = 10
																						bV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																						if W == bV {
																							bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																							m.StepsLeft = b - 1
																							bX = Fn2579(m, 8401395, bW, W)
																							a = m.M
																							b = m.StepsLeft
																							X = bX
																						} else {
																							X = 0
																						}
																						if X != 0 {
																							c = d
																						} else {
																							Y = 4
																							bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																							if Y == bY {
																								bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																								m.StepsLeft = b - 1
																								b0 = Fn2579(m, 8529696, bZ, Y)
																								a = m.M
																								b = m.StepsLeft
																								Z = b0
																							} else {
																								Z = 0
																							}
																							if Z != 0 {
																								c = d
																							} else {
																								aa = 8
																								b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																								if aa == b1 {
																									b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																									m.StepsLeft = b - 1
																									b3 = Fn2579(m, 8561059, b2, aa)
																									a = m.M
																									b = m.StepsLeft
																									ab = b3
																								} else {
																									ab = 0
																								}
																								if ab != 0 {
																									c = d
																								} else {
																									ac = 4
																									b4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																									if ac == b4 {
																										b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																										m.StepsLeft = b - 1
																										b6 = Fn2579(m, 8514534, b5, ac)
																										a = m.M
																										b = m.StepsLeft
																										ad = b6
																									} else {
																										ad = 0
																									}
																									if ad != 0 {
																										c = d
																									} else {
																										ae = 5
																										b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																										if ae == b7 {
																											b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																											m.StepsLeft = b - 1
																											b9 = Fn2579(m, 8612318, b8, ae)
																											a = m.M
																											b = m.StepsLeft
																											af = b9
																										} else {
																											af = 0
																										}
																										if af != 0 {
																											c = d
																										} else {
																											ag = 6
																											ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																											if ag == ca {
																												cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																												m.StepsLeft = b - 1
																												cc = Fn2579(m, 8571824, cb, ag)
																												a = m.M
																												b = m.StepsLeft
																												ah = cc
																											} else {
																												ah = 0
																											}
																											if ah != 0 {
																												c = d
																											} else {
																												ai = 8
																												cd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																												if ai == cd {
																													ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																													m.StepsLeft = b - 1
																													cf = Fn2579(m, 8554600, ce, ai)
																													a = m.M
																													b = m.StepsLeft
																													aj = cf
																												} else {
																													aj = 0
																												}
																												if aj != 0 {
																													c = d
																												} else {
																													ak = 6
																													cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																													if ak == cg {
																														ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																														m.StepsLeft = b - 1
																														ci = Fn2579(m, 8531893, ch, ak)
																														a = m.M
																														b = m.StepsLeft
																														al = ci
																													} else {
																														al = 0
																													}
																													if al != 0 {
																														c = d
																													} else {
																														am = 8
																														cj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																														if am == cj {
																															ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																															m.StepsLeft = b - 1
																															cl = Fn2579(m, 8532207, ck, am)
																															a = m.M
																															b = m.StepsLeft
																															an = cl
																														} else {
																															an = 0
																														}
																														if an != 0 {
																															c = d
																														} else {
																															ao = 7
																															cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																															if ao == cm {
																																cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																m.StepsLeft = b - 1
																																co = Fn2579(m, 8565332, cn, ao)
																																a = m.M
																																b = m.StepsLeft
																																ap = co
																															} else {
																																ap = 0
																															}
																															if ap != 0 {
																																c = d
																															} else {
																																aq = 6
																																cp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																if aq == cp {
																																	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																	m.StepsLeft = b - 1
																																	cr = Fn2579(m, 8480352, cq, aq)
																																	a = m.M
																																	b = m.StepsLeft
																																	ar = cr
																																} else {
																																	ar = 0
																																}
																																if ar != 0 {
																																	c = d
																																} else {
																																	as = 8
																																	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																	if as == cs {
																																		ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																		m.StepsLeft = b - 1
																																		cu = Fn2579(m, 8394710, ct, as)
																																		a = m.M
																																		b = m.StepsLeft
																																		at = cu
																																	} else {
																																		at = 0
																																	}
																																	if at != 0 {
																																		c = d
																																	} else {
																																		au = 3
																																		cv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																		if au == cv {
																																			cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																			m.StepsLeft = b - 1
																																			cx = Fn2579(m, 8511533, cw, au)
																																			a = m.M
																																			b = m.StepsLeft
																																			av = cx
																																		} else {
																																			av = 0
																																		}
																																		if av != 0 {
																																			c = d
																																		} else {
																																			aw = 3
																																			cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																			if aw == cy {
																																				cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																				m.StepsLeft = b - 1
																																				cA = Fn2579(m, 8401494, cz, aw)
																																				a = m.M
																																				b = m.StepsLeft
																																				ax = cA
																																			} else {
																																				ax = 0
																																			}
																																			if ax != 0 {
																																				c = d
																																			} else {
																																				ay = 5
																																				cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																				if ay == cB {
																																					cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																					m.StepsLeft = b - 1
																																					cD = Fn2579(m, 8450025, cC, ay)
																																					a = m.M
																																					b = m.StepsLeft
																																					az = cD
																																				} else {
																																					az = 0
																																				}
																																				if az != 0 {
																																					c = d
																																				} else {
																																					aA = 5
																																					cE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																					if aA == cE {
																																						cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																						m.StepsLeft = b - 1
																																						cG = Fn2579(m, 8549791, cF, aA)
																																						a = m.M
																																						b = m.StepsLeft
																																						aB = cG
																																					} else {
																																						aB = 0
																																					}
																																					if aB != 0 {
																																						c = d
																																					} else {
																																						aC = 9
																																						cH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																						if aC == cH {
																																							cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																							m.StepsLeft = b - 1
																																							cJ = Fn2579(m, 8527470, cI, aC)
																																							a = m.M
																																							b = m.StepsLeft
																																							aD = cJ
																																						} else {
																																							aD = 0
																																						}
																																						if aD != 0 {
																																							c = d
																																						} else {
																																							aE = 8
																																							cK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																							if aE == cK {
																																								cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																								m.StepsLeft = b - 1
																																								cM = Fn2579(m, 8582656, cL, aE)
																																								a = m.M
																																								b = m.StepsLeft
																																								aF = cM
																																							} else {
																																								aF = 0
																																							}
																																							if aF != 0 {
																																								c = d
																																							} else {
																																								aG = 5
																																								cN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																								if aG == cN {
																																									cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																									m.StepsLeft = b - 1
																																									cP = Fn2579(m, 8549861, cO, aG)
																																									a = m.M
																																									b = m.StepsLeft
																																									aH = cP
																																								} else {
																																									aH = 0
																																								}
																																								if aH != 0 {
																																									c = d
																																								} else {
																																									aI = 6
																																									cQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																									if aI == cQ {
																																										cR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																										m.StepsLeft = b - 1
																																										cS = Fn2579(m, 8423350, cR, aI)
																																										a = m.M
																																										b = m.StepsLeft
																																										aJ = cS
																																									} else {
																																										aJ = 0
																																									}
																																									if aJ != 0 {
																																										c = d
																																									} else {
																																										aK = 4
																																										cT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																										if aK == cT {
																																											cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																											m.StepsLeft = b - 1
																																											cV = Fn2579(m, 8403975, cU, aK)
																																											a = m.M
																																											b = m.StepsLeft
																																											aL = cV
																																										} else {
																																											aL = 0
																																										}
																																										if aL != 0 {
																																											c = d
																																										} else {
																																											aM = 4
																																											cW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																											if aM == cW {
																																												cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																												m.StepsLeft = b - 1
																																												cY = Fn2579(m, 8548588, cX, aM)
																																												a = m.M
																																												b = m.StepsLeft
																																												aN = cY
																																											} else {
																																												aN = 0
																																											}
																																											if aN != 0 {
																																												c = d
																																											} else {
																																												aO = 6
																																												cZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																												if aO == cZ {
																																													c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																													m.StepsLeft = b - 1
																																													c1 = Fn2579(m, 8496837, c0, aO)
																																													a = m.M
																																													b = m.StepsLeft
																																													aP = c1
																																												} else {
																																													aP = 0
																																												}
																																												if aP != 0 {
																																													c = d
																																												} else {
																																													aQ = 9
																																													c2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																													if aQ == c2 {
																																														c3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																														m.StepsLeft = b - 1
																																														c4 = Fn2579(m, 8544919, c3, aQ)
																																														a = m.M
																																														b = m.StepsLeft
																																														aR = c4
																																													} else {
																																														aR = 0
																																													}
																																													if aR != 0 {
																																														c = d
																																													} else {
																																														aS = 5
																																														c5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
																																														if aS == c5 {
																																															c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
																																															m.StepsLeft = b - 1
																																															c7 = Fn2579(m, 8514392, c6, aS)
																																															a = m.M
																																															b = m.StepsLeft
																																															aT = c7
																																														} else {
																																															aT = 0
																																														}
																																														c = aT
																																													}
																																												}
																																											}
																																										}
																																									}
																																								}
																																							}
																																						}
																																					}
																																				}
																																			}
																																		}
																																	}
																																}
																															}
																														}
																													}
																												}
																											}
																										}
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(c)
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c8
	m.StepsLeft = b
	return
}
func Fn6998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, f, L, n, N, O, P, y, Q, o, R, S, h, z, T int32
	var U, p, V, q, W, X, Y, Z, aa, A, ab, ac, ad, r, s, ae int32
	var B, C, i, af, D, E, F, j, e, G, H, t, u, ag, ah, v int32
	var ai, aj, ak, I, al, am, J, an, ao, ap, d, g, w, aq, ar, as int32
	var k, at, au, av, c int32
	var x float64
	l = 0
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		goto k
	}
	r = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	s = 12
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ae != 45 {
		c = s
		goto a
	}
	if uint32(r) < uint32(l3) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	I = 1
	al = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if al != 10 {
		d = v
		g = I
		goto c
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if J != 0 {
		d = J
		g = I
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	c = ap
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	c = l
	goto a
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	c = av
	goto a
e:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	c = 0
	goto a
c:
	w = 12
	aq = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aq != 14 {
		c = w
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if ar != 0 {
		c = w
		goto a
	}
	if g != 0 {
		goto o
	}
f:
	x = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_gt(x, float64(2.147483647e+09)) != 0 {
		k = 2147483647
		goto g
	}
	if base.F64_lt(x, float64(-2.147483648e+09)) != 0 {
		k = -2147483647
		goto g
	}
	k = base.I32_trunc_sat_f64_s(x)
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	if g != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0 - k
	goto e
k:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if y == 10 {
		goto q
	}
	h = n
	z = y
r:
	switch z - 12 {
	case 0:
		goto s
	case 1:
		goto d
	case 2:
		goto t
	default:
	}
	goto d
b:
	m.StepsLeft = b
	return 0
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+52))
	c = P
	goto a
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	switch U - 43 {
	case 0:
		goto u
	default:
		goto d
	case 2:
		p = 1
		goto h
	}
t:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if T != 0 {
		d = h
		g = 0
		goto c
	}
	goto d
q:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if o == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+56))
	h = o
	z = S
	goto r
h:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if q == 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if Z != 10 {
		d = q
		g = p
		goto c
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	A = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if A != 0 {
		d = A
		g = p
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	c = ad
	goto a
u:
	p = 2
	goto h
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+52))
	c = Y
	goto a
l:
	B = 0
	C = f + 12
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch af - 43 {
	case 0:
		D = l
		goto i
	default:
		E = i
		F = l
	case 2:
		goto w
	}
x:
	j = B
	e = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i+(l3-r)) <= uint32(e) {
		t = e
		goto j
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((G-58)&255) < 246 {
		t = e
		goto j
	}
	H = j*10 + G - 48
	if 0 <= H {
		goto z
	}
	t = e - 1
j:
	*(*int32)(unsafe.Add(a, uint32(C))) = t
	if F != 0 {
		goto A
	}
	u = j
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B - u
	if u < 0 {
		c = s
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(l3) <= uint32(ag) {
		goto e
	}
	c = s
	goto a
i:
	E = i + 1
	F = D
	goto x
w:
	D = 1
	goto i
z:
	j = H
	e = e + 1
	goto y
A:
	u = 0 - j
	goto B
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	c = ak
	goto a
o:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if as != 0 {
		c = w
		goto a
	}
	goto f
	goto f
}
func Fn7065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var an, f, r, ao, D, s, c, d, e, j, k, E, F, G, H, I int32
	var ap, aq, t, ar, J, as, at, u, K, au, av, aw, L, ax, v, ay int32
	var N, w, O, az, aA, P, aB, Q, aC, R, S, T, x, U, g, V int32
	var W, X, Y, l, y, z, A, Z, h, aa, ab, ac, ad, B, ae, af int32
	var ag, n, o, aD, ah, aE, aF, aG, aH, aI, ai, aJ, aK, i, aL, aM int32
	var aj, aN, aO, ak, aP, aQ, aR, aS, al, p, q, am, C int32
	an = m.G0
	f = an - 16
	m.G0 = f
	r = l2 + 1
	if uint32(r) < uint32(l3) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = 47
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = 1
	C = r
f:
	m.G0 = f + 16
	m.StepsLeft = a
	return C
m:
	D = l2 + 2
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = D
	s = D
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = s
	d = s
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = c + e
	if uint32(l3) <= uint32(j) {
		goto p
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if k != 42 {
		goto q
	}
	E = c + e
	F = E + 1
	if uint32(l3) <= uint32(F) {
		goto r
	}
	t = e + 1
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ar != 47 {
		e = t
		goto o
	}
	J = c - d + t - 1
	if 0 < J {
		goto s
	}
t:
	aj = c + t + 1
u:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 9
	m.StepsLeft = a - 1
	aN = Fn7068(m, l0, l1, aj)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	C = aN
	goto f
k:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ao == 42 {
		goto m
	}
	goto l
v:
	C = 0
	goto f
b:
	goto v
c:
	am = p + 1
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = am
	c = am
	d = q
	goto g
w:
	ak = c - d + e
	if 0 < ak {
		goto x
	}
h:
	m.StepsLeft = a - 1
	aR = Fn7066(m, l0, 8388622, 3)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto b
	}
	al = c + e
	p = al
	q = al + 1
	goto c
d:
	aL = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6730(m, aL, i, 1)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aj = i
	goto u
p:
	ai = c - d + e
	if ai <= 0 {
		i = j
		goto d
	}
	m.StepsLeft = a - 1
	aJ = Fn7066(m, l0, d, ai)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto b
	}
	i = j
	goto d
y:
	if k == 0 {
		goto w
	}
	R = c + e
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = R
	if 0 <= base.I32_extend8_s(k) {
		p = R
		q = d
		goto c
	}
	S = f + 12
	T = 1
	x = *(*int32)(unsafe.Add(b, uint32(S)))
	U = x + T
	g = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if uint32(g) <= 223 {
		goto z
	}
	if uint32(g) <= 239 {
		goto A
	}
	if 244 < uint32(g) {
		goto i
	}
	if g == 244 {
		goto B
	}
	X = 191
C:
	if g == 240 {
		goto D
	}
	Y = 128
E:
	l = 3
	y = X
	z = Y
	A = 7
j:
	Z = A & g
	h = U
	aa = l
	ab = y
	ac = z
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 2097151
	if uint32(l3) <= uint32(h) {
		n = ad
		o = h
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(uint32(B) < uint32(ac))|base.B2i32(uint32(ab) < uint32(B)) != 0 {
		n = ad
		o = h
		goto e
	}
	ae = B&63 | Z<<6
	af = 1
	ag = aa - af
	if ag != 0 {
		Z = ae
		h = h + af
		aa = ag
		ab = 191
		ac = 128
		goto F
	}
	n = ae
	o = x + l + 1
e:
	*(*int32)(unsafe.Add(b, uint32(S))) = o
	if n != 2097151 {
		goto G
	}
	ah = c - d + e
	if 0 < ah {
		goto H
	}
I:
	m.StepsLeft = a - 1
	aG = Fn7066(m, l0, 8388622, 3)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(b, uint32(f)+12))
	s = aI
	goto n
J:
	O = c - d + e
	if 0 <= O {
		goto K
	}
L:
	P = c + e
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	Q = 1
	aC = 10
	*(*uint8)(unsafe.Add(b, uint32(aB-Q))) = uint8(aC)
	p = P
	q = P + Q
	goto c
M:
	u = c + e
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = u
	K = c - d + e
	if 0 <= K {
		goto N
	}
O:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	L = 1
	ax = 10
	*(*uint8)(unsafe.Add(b, uint32(aw-L))) = uint8(ax)
	v = c + e + L
	if uint32(v) < uint32(l3) {
		goto P
	}
	w = u
Q:
	p = w
	q = w + 1
	goto c
q:
	switch k - 12 {
	case 0:
		goto J
	case 1:
		goto M
	default:
		goto y
	}
r:
	G = 1
	H = E + G
	I = c - d + e + G
	if I <= 0 {
		i = H
		goto d
	}
	m.StepsLeft = a - 1
	ap = Fn7066(m, l0, d, I)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		i = H
		goto d
	}
	goto b
a:
	m.StepsLeft = a
	return 0
s:
	m.StepsLeft = a - 1
	as = Fn7066(m, l0, d, J)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto b
	}
	goto t
N:
	m.StepsLeft = a - 1
	au = Fn7066(m, l0, d, K+1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	goto O
P:
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ay == 10 {
		goto R
	}
	N = u
S:
	w = N
	goto Q
R:
	N = v
	goto S
K:
	m.StepsLeft = a - 1
	az = Fn7066(m, l0, d, O+1)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto b
	}
	goto L
i:
	n = 2097151
	o = U
	goto e
z:
	if uint32(g) < 194 {
		goto i
	}
	l = T
	y = 191
	z = 128
	A = 31
	goto j
A:
	if g == 237 {
		goto T
	}
	V = 191
U:
	if g == 224 {
		goto V
	}
	W = 128
W:
	l = 2
	y = V
	z = W
	A = 15
	goto j
T:
	V = 159
	goto U
V:
	W = 160
	goto W
B:
	X = 143
	goto C
D:
	Y = 144
	goto E
G:
	aD = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = aD
	goto g
H:
	m.StepsLeft = a - 1
	aE = Fn7066(m, l0, d, ah)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	goto I
x:
	m.StepsLeft = a - 1
	aP = Fn7066(m, l0, d, ak)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn7200(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, au, c, av, I, aw, l, J, K, L, ax, ay, e, n, az, aA int32
	var N, O, aB, o, p, q, r, aC, P, s, Q, R, aD, aE, aF, d int32
	var S, T, aG, aH, aI, aJ, aK, aL, U, V, W, aM, aN, t, aO, X int32
	var aP, g, aQ, u, v, Y, Z, aa, w, ab, ac, x, aR, aS, y, ad int32
	var z, A, ae, aT, af, h, B, ag, C, D, ah, aU, ai, i, aV, E int32
	var aW, aj, aX, aY, F, ak, al, am, an, aZ, a0, a1, a2, G, ao, j int32
	var ap, k, a3, aq, ar, H, as, a4, a5, a6, a7, a8, a9, at, ba, bb int32
	var bc, bd, be, bf, bg, bh int32
	f = 0
	au = m.G0
	c = au - 16
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != 2 {
		goto m
	}
	l = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	e = ay
f:
	n = l0 - -64
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if az == 6 {
		goto o
	}
	N = 2
	m.StepsLeft = b - 1
	O = Fn689(m, n, N)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if O != 0 {
		P = O
		goto g
	}
	o = n
	p = 4
	q = N
	r = 9
h:
	m.StepsLeft = b - 1
	Fn672(m, r, q, 0, p, o)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = s - 16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	m.StepsLeft = b - 1
	T = Fn7639(m, e, P, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if T != 0 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI == 2 {
		goto r
	}
	t = 0
	aO = *(*int32)(unsafe.Add(a, _consts[95]))
	X = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if X == t {
		goto s
	}
	m.StepsLeft = b - 1
	aP = Fn6525(m, X, aO)
	a = m.M
	b = m.StepsLeft
	g = aP
t:
	if e == 0 {
		x = t
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aQ != 28 {
		x = t
		goto j
	}
	u = e + 16
	v = 8509363
	Y = 28
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if Z == aa {
		goto v
	}
	ac = Z - aa
w:
	x = base.B2i32(ac == 0)
j:
	if g != x {
		goto x
	}
	if g == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = 8540506
	if y == ad {
		goto y
	}
	if y == 0 {
		goto z
	}
	z = y
	A = ad
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ae != aT {
		goto B
	}
	af = 1
	if ae != 0 {
		z = z + af
		A = A + af
		goto A
	}
	h = 1
d:
	if h == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = 8540506
	if B == ag {
		goto C
	}
	if B == 0 {
		goto D
	}
	C = B
	D = ag
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ah != aU {
		goto F
	}
	ai = 1
	if ah != 0 {
		C = C + ai
		D = D + ai
		goto E
	}
	i = 1
e:
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6547(m, 13, 8416556, 1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
b:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, bc)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32))(m, bf)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto i
m:
	I = 2
	m.StepsLeft = b - 1
	Fn671(m, I, I)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		o = f
		p = f
		q = f
		r = 1
		goto h
	}
a:
	m.StepsLeft = b
	return
n:
	K = 1
	if J == K {
		e = f
		goto f
	}
	m.StepsLeft = b - 1
	L = Fn689(m, l, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if L != 0 {
		e = L
		goto f
	}
	o = l
	p = 5
	q = K
	r = 9
	goto h
o:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	P = aA
	goto g
p:
	aD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
q:
	m.StepsLeft = b - 1
	Fn6548(m, T, 1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
c:
	E = *(*int32)(unsafe.Add(a, uint32(s-12)))
	if E == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aj = aW + 1
	if aj == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aj
k:
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	ak = Fn10596(m, F)
	a = m.M
	b = m.StepsLeft
	al = 0
	if al < ak {
		goto H
	}
	am = al
I:
	an = am
J:
	m.StepsLeft = b - 1
	aZ = Fn6520(m, aY+8, F, an, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = -1
	if G == 0 {
		H = ao
		goto l
	}
	j = a2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		H = ao
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ap != 0 {
		goto L
	}
M:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ar != 0 {
		j = ar
		goto K
	}
	H = 0
l:
	as = H
N:
	if as != 1 {
		goto O
	}
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	at = Fn5506(m, a8, a9, -1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if at != 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto R
	}
	V = 0
S:
	m.StepsLeft = b - 1
	W = Fn5469(m, aJ, aK, V)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if base.B2i32(W == 0)|base.B2i32(d == W) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6547(m, 13, 8430502, 1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
R:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aL != 0 {
		goto T
	}
	U = 0
U:
	V = U
	goto S
T:
	U = e + 16
	goto U
s:
	g = 0
	goto t
v:
	w = 1
	ab = Y - w
	if ab != 0 {
		u = u + w
		v = v + w
		Y = ab
		goto u
	}
	ac = 0
	goto w
x:
	if g != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn6547(m, 13, 8436492, 1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
V:
	m.StepsLeft = b - 1
	Fn6547(m, 13, 8436614, 1)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
y:
	h = 1
	goto d
z:
	h = 0
	goto d
B:
	h = 0
	goto d
C:
	i = 1
	goto e
D:
	i = 0
	goto e
F:
	i = 0
	goto e
G:
	an = 0
	goto J
H:
	am = ak
	goto I
L:
	k = ap
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(G) < uint32(k+20) {
		goto X
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(a3) < uint32(G)) {
		as = 1
		goto N
	}
X:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if aq != 0 {
		k = aq
		goto W
	}
	goto M
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	goto b
}
func Fn7428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, c, T, U, V, k, W, X, Y, Z, aa, s, ab, t, u int32
	var ac, ad, ae, v, af, w, x, y, ag, d, ah, ai, aj, ak, z, al int32
	var am, an, ao, A, B, ap, aq, f, g, l, h, C, D, ar, as, E int32
	var F, n, i, o, p, G, H, q, I, J, K, L, N, O, at, r int32
	var au, av, P, aw, Q, ax, ay, az, aA, R, aB, S, aC, aD, aE int32
	_ = al
	j = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e+-32))) = e + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + -4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e + -20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e + -8
	m.StepsLeft = b - 1
	U = Fn709(m, T, 8718444, e+-48)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if k == 0 {
		goto f
	}
	if k < 0 {
		goto g
	}
	if l2 == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Z = Fn10604(m, Y, 8679189)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8448162, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8523107, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if s&-13199872 != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t != 0 {
		goto i
	}
	w = k
	x = s
	y = j
j:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	d = Fn7391(m, 0, l2, ag, w, x, y)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 4294967294 <= uint32(d-1) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ao == 0 {
		goto l
	}
m:
	if l2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if f == 0 {
		goto c
	}
	g = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = g + f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = 255
	if base.B2i32(uint32((h-48)&C) < 10)|base.B2i32(uint32((h&223-65)&C) < 26) == 0 {
		goto o
	}
p:
	g = g + 1
	goto n
h:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8694912, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	u = Fn5241(m, t)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if u != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
		v = ae | 2097152
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
		af = *(*int32)(unsafe.Add(a, uint32(c)+52))
		w = af
		x = v
		y = u
		goto j
	}
	m.StepsLeft = b - 1
	Fn679(m, 3, 8528602, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, _consts[63]))
	if ai != 0 {
		goto b
	}
	if d == -1 {
		goto q
	}
	if l2 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn6547(m, 12, 8591395, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	z = 0
	m.StepsLeft = b - 1
	al = Fn527(m, z, z, 8704805, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if A != 0 {
		goto s
	}
	B = 8666661
t:
	m.StepsLeft = b - 1
	ap = Fn5022(m, B)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ap
	goto m
s:
	B = A
	goto t
c:
	aA = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	R = Fn7626(m, l1, aA, d, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 10784316
	aC = 2
	*(*uint8)(unsafe.Add(a, uint32(S)+24)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = b - 1
	Fn7426(m, aD, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
u:
	if base.B2i32(g == 0)|base.B2i32(h != 58) != 0 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if ar != 47 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if as == 47 {
		goto c
	}
e:
	E = 8680984
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if F == 0 {
		goto v
	}
	n = f + 1
	i = E
	o = 5
	p = F
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(o == G)|(base.B2i32(p != H)|base.B2i32(H == G)) != 0 {
		K = i
		L = p
		goto x
	}
	q = 1
	I = i + q
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if J != 0 {
		n = n + q
		i = I
		o = o - q
		p = J
		goto w
	}
	K = I
	L = 0
x:
	N = K
	O = L
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O-at == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn5022(m, 8682370)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+72))
	m.StepsLeft = b - 1
	P = Fn5036(m, r, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[80]))
	if P != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
o:
	D = h - 43
	if base.B2i32(3 < uint32(D))|base.B2i32(D == 1) != 0 {
		goto u
	}
	goto p
v:
	N = E
	O = 0
	goto y
z:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+72))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = P
	goto c
}
func Fn7790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	a := m.M
	var b, i, F, G, H, u, f, o, v, j, I, J, w, K, L, g int32
	var p, x, k, N, O, y, P, Q, h, z, l, R, S, A, T, B int32
	var U, d, q, V, W, c, r, C, s, D, E, t, n, X int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	i = int32(uint32(b) >> 24)
	if base.B2i32(4294967238 <= uint32(i-123))&base.B2i32(5 < uint32(i-91)) == 0 {
		goto b
	}
	u = i
	f = 1
c:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(u)
	o = int32(uint32(b) >> 16)
	v = o & 255
	if base.B2i32(uint32(v-123) < 4294967238)|base.B2i32(uint32(v-91) < 6) == 0 {
		goto d
	}
	j = l1 + f
	I = 91
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(I)
	J = 93
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(J)
	w = 15
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o&w)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>20)&w)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(L)
	g = f + 4
e:
	p = int32(uint32(b) >> 8)
	x = p & 255
	if base.B2i32(uint32(x-123) < 4294967238)|base.B2i32(uint32(x-91) < 6) == 0 {
		goto f
	}
	k = g + l1
	N = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(N)
	O = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(O)
	y = 15
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p&y)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>12)&y)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(Q)
	h = g + 4
g:
	z = b & 255
	if base.B2i32(uint32(z-123) < 4294967238)|base.B2i32(uint32(z-91) < 6) == 0 {
		goto h
	}
	l = h + l1
	R = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(R)
	S = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(S)
	A = 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b&A)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(T)
	B = 4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>(uint(B)%32))&A)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(U)
	d = h + B
i:
	q = d + l1
	if l2 == 0 {
		goto j
	}
	W = 8250
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(W)
	c = -195
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = c + l2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r+195))))
	if C == 0 {
		goto l
	}
	s = c + q
	*(*uint8)(unsafe.Add(a, uint32(s+197))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r+196))))
	if D == 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(s+198))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r+197))))
	if E == 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(s+199))) = uint8(E)
	t = c + 3
	if t != 0 {
		c = t
		goto k
	}
	n = t + d + 197
a:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(n+l1))) = uint8(X)
	m.StepsLeft = e
	return
b:
	F = 93
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>28))+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(H)
	u = 91
	f = 4
	goto c
d:
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(o)
	g = f + 1
	goto e
f:
	*(*uint8)(unsafe.Add(a, uint32(g+l1))) = uint8(p)
	h = g + 1
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(h+l1))) = uint8(b)
	d = h + 1
	goto i
j:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(V)
	m.StepsLeft = e
	return
l:
	n = c + d + 197
	goto a
n:
	n = c + d + 199
	goto a
m:
	n = c + d + 198
	goto a
}
func Fn7804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, V, f, z, A, p, B, W, X, Y, q, Z, c, j, C, D int32
	var E, k, aa, n, ab, F, G, H, ac, r, I, ad, g, h, d, J int32
	var s, ae, K, af, L, e, o, ag, ah, t, N, ai, u, aj, O, ak int32
	var v, al, P, am, Q, w, an, l, R, x, ao, S, T, y, U, ap int32
	var aq, ar int32
	_, _ = ab, ao
	i = 0
	if base.B2i32(l1 == i)|(base.B2i32(l2 == i)|base.B2i32(l0 == i)) == i {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn7796(m, l0, 8393273)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7779(m, l0, q)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if V-f <= 0 {
		goto g
	}
	q = i
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	c = l2
	j = f
	C = 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = c + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		y = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(k-3) <= 4294967291 {
		goto j
	}
	m.StepsLeft = b - 1
	n = Fn10596(m, E)
	a = m.M
	b = m.StepsLeft
	ab = base.B2i32(k <= 0)
	if k <= 0 {
		goto k
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if H != 0 {
		goto l
	}
	r = G
m:
	I = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if I == 0 {
		g = r
		h = G
		goto c
	}
	m.StepsLeft = b - 1
	ad = Fn10596(m, I)
	a = m.M
	b = m.StepsLeft
	g = r
	h = ad
c:
	d = Z + j*28
	J = c + 8
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	if s != 0 {
		goto n
	}
o:
	if k <= 0 {
		goto p
	}
	K = 1
q:
	L = K
	e = 0
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	m.StepsLeft = b - 1
	o = Fn7782(m, l0, g+n+h+e+4)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	if o == 0 {
		goto f
	}
	if n != 0 {
		goto s
	}
t:
	t = o + n
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(N)
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if N < ai {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	Q = t
v:
	w = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	if e != 0 {
		goto w
	}
x:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(w+e))) = uint8(l)
	R = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = R
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = base.B2i32(l < x)
	if l < x {
		goto y
	}
	S = l
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	if l < x {
		goto A
	}
	T = e
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	y = R
b:
	U = C - 1
	if U != 0 {
		c = c + 28
		j = y
		C = U
		goto i
	}
	m.StepsLeft = b - 1
	Fn7779(m, l0, q)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
g:
	if f^2147483647 != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn7796(m, l0, 8444503)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = p
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = Y | 16384
	q = z
	goto h
C:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	A = f + 1
	if 2147483639 <= A {
		goto F
	}
	p = A&-8 + 8
G:
	m.StepsLeft = b - 1
	B = Fn7783(m, l0, z, f, p-f, 28)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if B != 0 {
		goto E
	}
	goto D
F:
	p = 2147483647
	goto G
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn7796(m, l0, 8560496)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = j
	goto b
k:
	F = 0
	g = F
	h = F
	goto c
l:
	m.StepsLeft = b - 1
	ac = Fn10596(m, H)
	a = m.M
	b = m.StepsLeft
	r = ac
	goto m
H:
	m.StepsLeft = b - 1
	af = Fn10596(m, s)
	a = m.M
	b = m.StepsLeft
	L = k
	e = af
	goto r
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae != 0 {
		goto H
	}
	goto o
p:
	K = -1
	goto q
s:
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	base.MemoryCopy(m, o, ah, n)
	goto t
u:
	u = t + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	if g != 0 {
		goto I
	}
J:
	O = u + g
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ak)
	v = O + 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	if h != 0 {
		goto K
	}
L:
	P = v + h
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(am)
	Q = P
	goto v
I:
	aj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	base.MemoryCopy(m, u, aj, g)
	goto J
K:
	al = *(*int32)(unsafe.Add(a, uint32(c+24)))
	base.MemoryCopy(m, v, al, h)
	goto L
w:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	base.MemoryCopy(m, w, an, e)
	goto x
y:
	S = e
	goto z
A:
	T = 0
	goto B
}
func Fn7866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, N, c, w, O, P, x, y, Q, R, S, h, T, t, U, V int32
	var l, W, d, X, z, A, Y, B, Z, aa, C, ab, ac, D, n, ad int32
	var E, j, ae, F, G, o, af, p, q, ag, H, u, r, s, ah, I int32
	var v, k, ai, aj, ak, J, i, K, al, am, L, an, ao, ap, e, aq int32
	var ar, as, at, f int32
	_, _, _ = O, Q, ar
	g = 0
	N = m.G0
	c = N - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l0)+788))
	switch w {
	case 0:
		goto d
	case 1:
		goto k
	default:
	}
	x = 1
	y = w - x
	*(*int32)(unsafe.Add(b, uint32(l0)+788)) = y
	if y != x {
		goto d
	}
	m.StepsLeft = a - 1
	Q = Fn7840(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8559890)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
d:
	h = l2 + 1
	T = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if uint32(T) < uint32(h) {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if t != 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	l = Fn7782(m, l0, h)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	if h != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = h
	*(*int32)(unsafe.Add(b, uint32(l0)+820)) = l
	d = l
p:
	m.StepsLeft = a - 1
	Fn7833(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	A = 768
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if Y&32 != 0 {
		goto q
	}
	B = base.B2i32(z&2048 == 0)
r:
	if B == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	aa = Fn2088(m, Z, d, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = aa
f:
	C = 0
	m.StepsLeft = a - 1
	ab = Fn7840(m, l0, C, C)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		f = g
		goto b
	}
	D = 8570795
	if l2 == 0 {
		e = D
		goto c
	}
	n = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(n+d))))
	if ad == 0 {
		j = n
		goto t
	}
	E = n + 1
	if l2 != E {
		n = E
		goto s
	}
	j = l2
t:
	if uint32(j-80) < 4294967217 {
		e = D
		goto c
	}
	if uint32(l2) < uint32(j+5) {
		goto u
	}
	F = 8482634
	G = j + d
	o = int32(*(*uint8)(unsafe.Add(b, uint32(G)+1)))
	switch o {
	case 0:
		goto g
	case 1:
		goto v
	default:
		e = F
	}
c:
	m.StepsLeft = a - 1
	Fn7795(m, l0, e)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = g
	goto b
k:
	m.StepsLeft = a - 1
	O = Fn7840(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		f = g
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	ar = Fn7840(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8393314)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = g
	goto b
l:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+824))
	if uint32(h) <= uint32(U) {
		d = t
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+820)) = 0
	m.StepsLeft = a - 1
	Fn7779(m, l0, t)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto m
n:
	base.MemoryFill(m, l, int32(0), h)
	goto o
q:
	B = base.B2i32(z&A != A)
	goto r
w:
	f = 3
	goto b
u:
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8583625)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = g
	goto b
g:
	p = j + 3
	if uint32(l2) <= uint32(p) {
		u = p
		goto h
	}
	q = p
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(q+d))))
	if ag == 0 {
		u = q
		goto h
	}
	H = q + 1
	if l2 != H {
		q = H
		goto x
	}
	u = l2
h:
	r = u + 1
	if uint32(l2) <= uint32(r) {
		v = r
		goto i
	}
	s = r
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(s+d))))
	if ah == 0 {
		v = s
		goto i
	}
	I = s + 1
	if l2 != I {
		s = I
		goto y
	}
	v = l2
i:
	k = v + 1
	if o|base.B2i32(uint32(l2) < uint32(k)) == 0 {
		goto z
	}
	if base.B2i32(o == 0)|base.B2i32(uint32(l2) <= uint32(k)) != 0 {
		e = 8583625
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = -1
	m.StepsLeft = a - 1
	ai = Fn7867(m, l0, l2, k, c+28)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 1 {
		goto A
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+256))
	if J != 0 {
		e = J
		goto c
	}
	i = d
j:
	K = k + i
	al = *(*int32)(unsafe.Add(b, uint32(c)+28))
	am = 0
	*(*uint8)(unsafe.Add(b, uint32(K+al))) = uint8(am)
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = i + r
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = i + p
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	if o != 0 {
		goto B
	}
	L = 1
C:
	*(*int32)(unsafe.Add(b, uint32(c))) = L
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = K
	an = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = an
	m.StepsLeft = a - 1
	ao = Fn7804(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto w
	}
	e = 8393314
	goto c
v:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(G)+2)))
	if af != 0 {
		e = F
		goto c
	}
	goto g
z:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l2 - k
	i = d
	goto j
A:
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	i = ak
	goto j
B:
	L = 2
	goto C
}
func Fn8282(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	q := m.StepsLeft
	a := m.M
	var I, n, u, J, r, b, k, s, l, v, w, t, K, h, x, L int32
	var N, c, g, y, O, z, P, o, A, B, p, C, D, E, d, F int32
	var Q, R, S, T, i, j, G, H, e, f int32
	I = m.G0
	n = I - 16
	m.G0 = n
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = u + J
	b = l2
	k = u
e:
	q--
	if q < 0 {
		q = base.StepsOut(m, q)
	}
	if base.B2i32(uint32(r) <= uint32(k))|base.B2i32(uint32(l2+l3<<2-4) <= uint32(b)) == 0 {
		goto f
	}
	w = b
	t = k
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r - t
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = n + 16
	m.StepsLeft = q
	return (w - l2) >> 2
a:
	b = e + 4
	k = f
	goto e
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	h = k + 2
	x = 1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<(uint(x)%32))+uint32(_consts[98]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l<<(uint(x)%32))+uint32(_consts[99]))))
	c = L + N
	if uint32(c) <= 137 {
		goto i
	}
	if uint32(c-9400) <= 939 {
		goto j
	}
	if uint32(c-1128) <= 93 {
		goto k
	}
	if 7807 < uint32(c) {
		goto l
	}
m:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[100]))))
	i = b
	j = R
c:
	if j != 0 {
		goto n
	}
	G = -1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	e = i
	f = h
	goto a
f:
	s = k + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = base.I32_extend8_s(l)
	if 0 <= v {
		goto p
	}
	if uint32((v+95)&255) <= 62 {
		goto q
	}
	if s != r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	w = b + 4
	t = r
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = b
	f = s
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 65216
	e = b
	f = s
	goto a
r:
	if base.B2i32(base.B2i32(l == 160)|base.B2i32(uint32(l-253) < 3) == 0)&base.B2i32(l != 128) != 0 {
		goto s
	}
	H = s
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	e = b
	f = H
	goto a
d:
	i = b
	j = c + 48508
	goto c
l:
	if uint32(c-8272) <= 375 {
		goto u
	}
	if uint32(c-10716) <= 387 {
		goto v
	}
	if 1879 < uint32(c-8836) {
		goto r
	}
	goto d
i:
	switch c - 31 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	switch c - 80 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if c == 60 {
		goto B
	}
	if c != 137 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 65506
	e = b
	f = h
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = 65505
	e = b
	f = h
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = 65504
	e = b
	f = h
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = 65293
	e = b
	f = h
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8741
	e = b
	f = h
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = 65374
	e = b
	f = h
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 65340
	e = b
	f = h
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	g = n + 12
	if uint32(c-9400) <= 270 {
		goto C
	}
	if uint32(c-9964) <= 375 {
		goto D
	}
	E = 0
E:
	d = E
b:
	if d == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if F == 0 {
		i = b
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	i = b + 4
	j = d
	goto c
C:
	switch c - 9408 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if uint32(c-9541) <= 5 {
		goto H
	}
	if c == 9660 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[101]))))
	if 57344 < uint32(o) {
		goto J
	}
	A = o
K:
	if 61440 < uint32(o) {
		goto L
	}
	B = A
M:
	d = B
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = 127479
	d = 127482
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = 127466
	d = 127480
	goto b
H:
	y = c << 1
	O = int32(*(*int8)(unsafe.Add(a, uint32(y)+uint32(_consts[102]))))
	z = 127397
	*(*int32)(unsafe.Add(a, uint32(g))) = O + z
	P = int32(*(*int8)(unsafe.Add(a, uint32(y)+uint32(_consts[103]))))
	d = P + z
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(g))) = 35
	d = 8419
	goto b
J:
	A = o | 983040
	goto K
L:
	B = o | 65536
	goto M
D:
	if c == 10064 {
		goto N
	}
	if uint32(c-10150) <= 8 {
		goto O
	}
	if c != 10288 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 48
	d = 8419
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = 127471
	d = 127477
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(g))) = c - 10101
	d = 8419
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[104]))))
	if 57344 < uint32(p) {
		goto R
	}
	C = p
S:
	if 61440 < uint32(p) {
		goto T
	}
	D = C
U:
	E = D
	goto E
P:
	if c != 10231 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 127482
	d = 127480
	goto b
R:
	C = p | 983040
	goto S
T:
	D = p | 65536
	goto U
k:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[105]))))
	i = b
	j = Q
	goto c
u:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[106]))))
	i = b
	j = S
	goto c
v:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[107]))))
	i = b
	j = T
	goto c
n:
	G = j
	goto o
s:
	H = h
	goto t
}
func Fn8517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, y, z, r, A, B, k, l, h, d, n, s, C, i, e int32
	var t, D, E, F, G, H, I, J, K, u, o, L, f, p, v, N int32
	var O, q, P, Q, j, R, w, S, T, g, U, V int32
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	r = l1 << 1
	m.StepsLeft = c - 1
	A = Fn8421(m, l2, b+12, b+8, r)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto d
	}
	k = l0
	l = l1
	h = r | 1
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = V
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
i:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 175 {
		q = 41652
		goto f
	}
	n = d << 1
	if uint32(d) <= 1119 {
		i = n + 10919376
		goto e
	}
	if uint32(d+-8192) <= 4351 {
		i = n + 10905232
		goto e
	}
	if uint32(d-19968) <= 20991 {
		i = n + 10890384
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(d) < uint32(s) {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(C) <= uint32(d) {
		goto g
	}
	i = (d-s)<<1 + 10972304
e:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if e != 0 {
		goto j
	}
g:
	switch d - 65504 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	if d == 0 {
		goto n
	}
	if d == 65340 {
		goto o
	}
	if d != 65293 {
		goto p
	}
	f = 8541
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = 128
	N = f | v
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(N)
	O = int32(uint32(f)>>8) | v
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(O)
	g = p + 2
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
q:
	k = k + 4
	l = l - 1
	h = h - 2
	goto h
f:
	m.StepsLeft = c - 1
	P = Fn8421(m, l2, b+12, b+8, h)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = 143
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(R)
	w = 128
	S = q | w
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(S)
	T = int32(uint32(q)>>8) | w
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(T)
	g = j + 3
	goto c
j:
	if uint32(e) <= 127 {
		goto r
	}
	if uint32(e) <= 255 {
		goto s
	}
	if 32895 < uint32(e) {
		q = e
		goto f
	}
	f = e
	goto a
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = F
	m.StepsLeft = c - 1
	Fn8668(m, d, 4544, l2)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	m.StepsLeft = c - 1
	J = Fn8421(m, l2, b+12, b+8, h-3)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		goto q
	}
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(D)
	g = t + 1
	goto c
m:
	f = 8780
	goto a
l:
	f = 8562
	goto a
k:
	f = 8561
	goto a
o:
	f = 8512
	goto a
p:
	if d != 8741 {
		goto t
	}
	f = 8514
	goto a
r:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(e)
	g = u + 1
	goto c
s:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(e)
	L = 142
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(L)
	g = o + 2
	goto c
}
func Fn8549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, o, f, e, l, p, h, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, d, G, i, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, n, U, V, W, X, Y, Z, aa, ab int32
	var ac, j, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, c int32
	g = l0 << 1
	if uint32(l0) <= 1119 {
		f = g + 10919376
		goto e
	}
	if uint32(l0+-8192) <= 4351 {
		f = g + 10905232
		goto e
	}
	if uint32(l0-19968) <= 20991 {
		f = g + 10890384
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[108]))
	if l0 < k {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	if o <= l0 {
		goto f
	}
	f = (l0-k)<<1 + 10972304
e:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if e != 0 {
		goto j
	}
f:
	switch l0 - 65504 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	if l0 == 0 {
		goto n
	}
	if l0 == 165 {
		goto o
	}
	if l0 == 65340 {
		goto p
	}
	if l0 == 65293 {
		goto q
	}
	if l0 != 8741 {
		goto d
	}
	d = 8514
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if G<<8 != 512 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	n = -1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8)&127, U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		c = n
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d&127, Y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 <= aa {
		goto d
	}
	c = n
b:
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b
	return -1
d:
	c = 0
	goto b
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ac<<8 != 1024 {
		goto t
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1024
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, 92, ap)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		goto g
	}
	goto d
q:
	d = 8541
	goto c
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if p != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l, C)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 <= E {
		goto d
	}
	goto g
j:
	if base.B2i32(uint32((e-128)&65535) < 8353)|base.B2i32(32896 < uint32(e)) != 0 {
		goto d
	}
	if 127 < uint32(e) {
		d = e
		goto c
	}
	l = e
	goto i
m:
	d = 8780
	goto c
l:
	d = 8562
	goto c
k:
	d = 8561
	goto c
n:
	l = l0
	goto i
p:
	d = 8512
	goto c
u:
	h = -1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 27, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		c = h
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, 40, u)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		c = h
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 66, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		c = h
		goto b
	}
	goto v
a:
	m.StepsLeft = b
	return 0
r:
	i = -1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, 27, H)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 0 {
		c = i
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, 36, L)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		c = i
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, 66, Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S < 0 {
		c = i
		goto b
	}
	goto s
t:
	j = -1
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
		c = j
		goto b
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
		c = j
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 74, al)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		c = j
		goto b
	}
	goto h
	goto h
}
func Fn8574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	i := m.StepsLeft
	b := m.M
	var q, B, h, f, c, a, e, j, r, l, s, t, o, p, C, u int32
	var n, v, w, x, D, y, z, A, k, E, g, d int32
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = q + B
	f = l2
	c = q
e:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if base.B2i32(uint32(h) <= uint32(c))|base.B2i32(uint32(l2+l3<<2) <= uint32(f)) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = h - c
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = i
	return (f - l2) >> 2
a:
	f = f + 4
	c = d
	goto e
b:
	*(*int32)(unsafe.Add(b, uint32(f))) = -1
	d = g
	goto a
d:
	g = c + 2
	goto b
f:
	a = c + 1
	e = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	j = e & 255
	if 0 <= e {
		goto g
	}
	if uint32(e) <= 4294967233 {
		g = a
		goto b
	}
	if uint32(e) <= 4294967263 {
		goto h
	}
	if uint32(e) <= 4294967279 {
		goto i
	}
	if 4294967284 < uint32(e) {
		g = a
		goto b
	}
	if 3 <= h-a {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = -1
	if uint32(h) <= uint32(a) {
		d = a
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	y = base.B2i32(143 < uint32(D))
	z = -16
	if y|base.B2i32(e != -12) != 0 {
		goto k
	}
	A = 1
l:
	if A == 0 {
		d = a
		goto a
	}
	k = a
m:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if uint32(h) <= uint32(k) {
		d = k
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	if -65 < E {
		d = k
		goto a
	}
	k = k + 1
	goto m
g:
	*(*int32)(unsafe.Add(b, uint32(f))) = j
	d = a
	goto a
h:
	if uint32(h) <= uint32(a) {
		g = a
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if r&192 != 128 {
		g = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = r&63 | j<<6&1984
	d = c + 2
	goto a
i:
	if 2 <= h-a {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = -1
	if uint32(h) <= uint32(a) {
		d = a
		goto a
	}
	o = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	if j != 237 {
		goto o
	}
	if o < -96 {
		goto c
	}
	d = a
	goto a
n:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if l&192 != 128 {
		g = a
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	t = 160
	if base.B2i32(e == -32)&base.B2i32(uint32(l) < uint32(t))|base.B2i32(e == -19)&base.B2i32(uint32(t) <= uint32(l)) != 0 {
		g = a
		goto b
	}
	if s&192 != 128 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = s&63 | (l<<6&4032 | j<<12&61440)
	d = c + 3
	goto a
c:
	p = c + 2
	if uint32(h) <= uint32(p) {
		d = p
		goto a
	}
	C = int32(*(*int8)(unsafe.Add(b, uint32(c)+2)))
	if C < -64 {
		goto p
	}
	u = p
q:
	d = u
	goto a
r:
	if -65 < o {
		d = a
		goto a
	}
	goto c
o:
	if j != 224 {
		goto r
	}
	if o&-32 == -96 {
		goto c
	}
	d = a
	goto a
p:
	u = c + 3
	goto q
j:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if n&192 != 128 {
		g = a
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	x = 144
	if base.B2i32(e == -16)&base.B2i32(uint32(n) < uint32(x))|base.B2i32(e == -12)&base.B2i32(uint32(x) <= uint32(n)) != 0 {
		g = a
		goto b
	}
	if w&192 != 128 {
		goto d
	}
	if v&192 == 128 {
		*(*int32)(unsafe.Add(b, uint32(f))) = w<<6&4032 | v&63 | (n<<12&258048 | j<<18&1835008)
		d = c + 4
		goto a
	}
	g = c + 3
	goto b
k:
	A = y&base.B2i32(e == z) | base.B2i32(e&-5 != z)
	goto l
}
func Fn8815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Q, c, x, R, h, y, S, T, U, V, W, z, X, A, e int32
	var Y, Z, aa, ab, ac, ad, d, B, ae, af, o, p, ag, C, q, D int32
	var i, j, ah, E, ai, aj, F, r, G, s, H, ak, k, al, am, an int32
	var I, ao, J, ap, K, L, l, aq, ar, t, n, N, as, at, au, g int32
	var u, av, aw, ax, O, v, P, ay, f int32
	_ = ae
	w = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	if l0 == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if x == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = c + 16
	y = 0
	m.StepsLeft = b - 1
	Fn3205(m, x, l1, R, h, 1, l2, y, y)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn4685(m, h)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if T == 0 {
		f = w
		goto b
	}
	if l3 == 0 {
		f = 1
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1-24)))
	if W == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	z = Fn8816(m, 1, l1, l2, 0, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if z != 0 {
		u = z
		goto f
	}
c:
	A = l1 - 56
	m.StepsLeft = b - 1
	e = Fn8817(m, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn8818(m, c+4, A, l2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if al&4 != 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = J + (ap|k)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == -1 {
		goto d
	}
	l = L + J
	aq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if k == aq {
		goto r
	}
s:
	K = l + 12
	goto q
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
g:
	P = c + 16
	if O != P {
		f = v
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, P)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = v
	goto b
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	O = g
	v = base.B2i32(ax != 1)
	goto g
f:
	m.StepsLeft = b - 1
	av = Fn4685(m, u)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		O = u
		v = av
		goto g
	}
a:
	m.StepsLeft = b
	return 0
u:
	if l3 == 2 {
		goto v
	}
	N = 0
	if base.B2i32(l0 == N)|base.B2i32(l3 == N) != 0 {
		g = n
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1-24)))
	if as == 0 {
		g = n
		goto h
	}
	m.StepsLeft = b - 1
	at = Fn8816(m, 1, l1, l2, 0, c+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = at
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
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	Fn4471(m, ac, l2, 3)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
j:
	if n != 0 {
		goto u
	}
	goto i
o:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B == 0 {
		goto w
	}
	o = B
x:
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p+(ag|o)<<2)))
	if C == -1 {
		goto k
	}
	q = C + p
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if D == d {
		s = q
		goto l
	}
	i = q
	j = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ah != o) != 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != ai {
		goto m
	}
	m.StepsLeft = b - 1
	aj = Fn10583(m, j+16, d+16, E)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		s = i
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == -1 {
		goto k
	}
	r = F + p
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G != d {
		i = r
		j = G
		goto y
	}
	s = r
l:
	H = s
z:
	m.StepsLeft = b - 1
	Fn8819(m, c+4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = H
	goto j
w:
	m.StepsLeft = b - 1
	ae = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = af
	goto x
k:
	H = 0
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
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(am) <= uint32(k) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = an + k<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ao != 0 {
		t = I
		goto e
	}
	goto d
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ar == 0 {
		t = l
		goto e
	}
	goto s
v:
	f = 1
	goto b
}
func Fn8816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, g, h, i, q, r, s, j, k, l, t, n, u, v, o int32
	var w, x, c, y, z, e, A, B, C, D, E, F, d int32
	var G int64
	p = m.G0
	f = p - 16
	m.G0 = f
	g = l1 - 56
	if l0 == 0 {
		goto c
	}
	h = l1 - 24
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto e
	}
	if l3 != 3 {
		k = i
		goto f
	}
g:
	m.StepsLeft = b - 1
	r = Fn8821(m, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto d
	}
	k = j
f:
	if l2 == 0 {
		goto i
	}
	l = l2
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = 0
	m.StepsLeft = b - 1
	Fn3205(m, k, l1, t, l4, 1, l, n, n)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if v != 0 {
		goto k
	}
	o = 12715888
l:
	d = o
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	E = Fn8822(m, g, D, l2, l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	goto b
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	c = Fn8822(m, g, x, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if base.B2i32(int32(1)<<(uint(l3)%32)&38 == 0)|base.B2i32(5 < uint32(l3)) != 0 {
		d = c
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(z == 10)|base.B2i32(c == 12715888) != 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	d = c
	goto b
e:
	if l3 != 3 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if q != 0 {
		goto g
	}
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	d = 12715888
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	l = f
	goto j
k:
	o = l4
	goto l
}
func Fn8821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn8815(m, 1, l0, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn8836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, K, v, L, N, O, g, P, Q, w, R, S, T, U, j int32
	var h, V, x, y, o, p, z, A, W, X, B, k, C, l, D, E int32
	var Y, Z, d, q, aa, ab, r, ac, ad, F, G, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, H, ax int32
	var e, ay, f, az, s, t, I, aA, aB, aC, aD, J, n, u, aE, aF int32
	var aG, aH, aI int64
	_, _ = am, at
	i = m.G0
	c = i + -64
	m.G0 = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if K != 0 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if N == 7 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(U)+16))
	h = *(*int32)(unsafe.Add(a, _consts[110]))
	if j != h {
		goto i
	}
j:
	E = 8464105
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8192, 8433619, i+-32)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[63]))
	if Z != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q == 12722644 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if af == 253 {
		goto m
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	al = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	am = Fn527(m, al, 0, 8623753, i+-48)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
g:
	v = 0
	m.StepsLeft = b - 1
	Fn4470(m, v, 8581254, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
a:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ay&-50331649 | e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != -1 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn4647(m, i+-16)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto c
h:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aG
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 1 {
		goto q
	}
	m.StepsLeft = b - 1
	S = Fn4533(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	e = l3
	goto a
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if w&65280 == 0 {
		e = l3
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	e = l3
	goto a
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if V&1 != 0 {
		goto r
	}
	B = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(k == h)
	if k == h {
		l = C
		goto d
	}
	if k != 0 {
		B = k
		goto s
	}
	l = C
d:
	D = l
t:
	if D == 0 {
		E = 8426029
		goto k
	}
	goto j
r:
	x = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if x == 0 {
		goto u
	}
	y = x + 1
	o = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = y - 1
	z = 0
	A = base.B2i32(p != z)
	if p == z {
		l = A
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+288))
	X = *(*int32)(unsafe.Add(a, uint32(W+o)))
	if X != h {
		y = p
		o = o + 4
		goto v
	}
	l = A
	goto d
u:
	D = 0
	goto t
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aa
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aH
	if l4 != 0 {
		goto w
	}
	r = l3
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == ac {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	G = r | 33554432
	if F&65280 == 0 {
		e = G
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
	e = G
	goto a
w:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d-32))))
	r = ab
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = r | 16777216
	goto a
z:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+19)))
	if ap&16 != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aI
	if H&65280 == 0 {
		e = l3
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + 1
	e = l3
	goto a
m:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if ag == 0 {
		goto z
	}
	goto n
A:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	at = Fn527(m, as, 0, 8623810, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto c
o:
	az = *(*int32)(unsafe.Add(a, _consts[77]))
	s = az + f*12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 4294967293 < uint32(t-1) {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+10)))
	if I == 255 {
		goto e
	}
	aA = I - 1
	*(*uint8)(unsafe.Add(a, uint32(t)+10)) = uint8(aA)
e:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if f != aB {
		goto B
	}
C:
	aC = *(*int32)(unsafe.Add(a, _consts[76]))
	if aC-1 == f {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = -1
	goto p
B:
	m.StepsLeft = b - 1
	Fn4531(m, f)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	aD = *(*int32)(unsafe.Add(a, _consts[77]))
	J = 12
	n = f
	u = aD + f*J - J
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE != 0 {
		goto f
	}
	n = n - 1
	u = u - 12
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[76])) = n
	goto E
f:
	goto G
}
func Fn8843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, aB, c, aC, H, v, aD, I, J, K, L, aE, N, aF, aG, O int32
	var w, aH, f, g, P, aI, x, Q, R, aJ, S, aK, T, U, j, k int32
	var V, y, W, aL, aM, X, Y, i, aN, Z, aa, z, A, ab, ac, aO int32
	var aP, ad, l, ae, n, af, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, d, ag, ah, a2, ai, h, aj, a3, o, a4, ak, al, a5, p int32
	var am, a6, an, ao, a7, q, a8, ap, aq, a9, r, ba, ar, as, bb, e int32
	var at, bc, bd, B, C, be, au, D, av, s, t, bf, aw, bg, bh, ax int32
	var E, ay, F, G, bi, u, bj, az int32
	var bk, bl int64
	_ = bc
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, (aA-int32(uint32(aB^-1)>>30)&1)<<4+104)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	H = 56
	base.MemoryFill(m, c, int32(0), H)
	v = c + H
	m.StepsLeft = b - 1
	Fn4356(m, v, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == I {
		goto d
	}
	K = c + 88
	L = J << 4
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aE&2 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if N == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, _consts[67]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+N)))
	O = aG
i:
	w = *(*int32)(unsafe.Add(a, uint32(O)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aH != 1 {
		goto j
	}
	j = w
	k = K
	V = L
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bl
	y = 16
	W = V - y
	if W != 0 {
		j = j + y
		k = k + y
		V = W
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	aL = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aX = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
b:
	aZ = *(*int32)(unsafe.Add(a, _consts[112]))
	a0 = *(*int32)(unsafe.Add(a, _consts[113]))
	a1 = *(*int32)(unsafe.Add(a, _consts[110]))
	d = l0
	ag = 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 0
	if base.B2i32(d == ah)|base.B2i32(d == a1)|(base.B2i32(d == a0)|base.B2i32(d == aZ)) == ah {
		goto n
	}
	if ag&1 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return 0
e:
	O = l0 + 32
	goto i
j:
	f = w
	g = K
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 4
	aI = *(*int32)(unsafe.Add(a, uint32(f+P)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(f+Q)))
	*(*int32)(unsafe.Add(a, uint32(g+Q))) = R
	*(*int32)(unsafe.Add(a, uint32(g+P))) = aI
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if R&65280 != 0 {
		goto r
	}
s:
	S = 12
	aK = *(*int32)(unsafe.Add(a, uint32(f+S)))
	*(*int32)(unsafe.Add(a, uint32(g+S))) = aK
	T = 16
	U = f + T
	if U != w+L {
		f = U
		g = g + T
		goto q
	}
	goto d
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ + 1
	goto s
l:
	aM = *(*int32)(unsafe.Add(a, uint32(l1-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
	X = *(*int32)(unsafe.Add(a, uint32(l1-32)))
	Y = X & 16842751
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y | 33554432
		aW = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = aW + 1
		goto b
	}
	if X&16777216 != 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	if i != l0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	aQ = Fn8817(m, l1-56)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn4533(m, aQ)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU + 1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aV | 33554432
	goto b
u:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aN&1 != 0 {
		goto x
	}
	ad = l0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = base.B2i32(l == i)
	if l == i {
		n = ae
		goto c
	}
	if l != 0 {
		ad = l
		goto y
	}
	n = ae
c:
	af = n
z:
	if af == 0 {
		goto w
	}
	goto v
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if Z == 0 {
		goto A
	}
	aa = Z + 1
	z = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = aa - 1
	ab = 0
	ac = base.B2i32(A != ab)
	if A == ab {
		n = ac
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+z)))
	if aP != i {
		aa = A
		z = z + 4
		goto B
	}
	n = ac
	goto c
A:
	af = 0
	goto z
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d = a2
	ag = 0
	goto m
o:
	ai = 0
	h = l0 + 44
	m.StepsLeft = b - 1
	aj = Fn4501(m, h, 8423326, 9)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto C
	}
	o = ai
D:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if a4 != d {
		goto E
	}
	ak = 0
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak
	m.StepsLeft = b - 1
	al = Fn4501(m, h, 8421792, 9)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto G
	}
	p = ai
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	am = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if a6 != d {
		goto I
	}
	an = am
J:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	m.StepsLeft = b - 1
	ao = Fn4501(m, h, 8429944, 12)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto K
	}
	q = 0
L:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if a8 != d {
		goto M
	}
	ap = 0
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ap
	m.StepsLeft = b - 1
	aq = Fn4501(m, h, 8421941, 11)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto O
	}
	r = am
P:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	ba = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ba != d {
		goto Q
	}
	ar = 0
R:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	as = 0
	bb = *(*int32)(unsafe.Add(a, _consts[16]))
	e = *(*int32)(unsafe.Add(a, uint32(bb)+304))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if at == as {
		goto S
	}
	B = at
T:
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(C+(be|B)<<2)))
	if au == -1 {
		goto f
	}
	D = au + C
	av = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if av == e {
		F = D
		goto g
	}
	s = D
	t = av
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(bf != B) != 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw != bg {
		goto h
	}
	m.StepsLeft = b - 1
	bh = Fn10583(m, t+16, e+16, aw)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		F = s
		goto g
	}
h:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ax == -1 {
		goto f
	}
	E = ax + C
	ay = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ay != e {
		s = E
		t = ay
		goto U
	}
	F = E
g:
	G = F
V:
	if G != 0 {
		goto W
	}
	u = as
X:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bj != d {
		goto Y
	}
	az = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = az
	goto p
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	o = a3
	goto D
E:
	ak = o
	goto F
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	p = a5
	goto H
I:
	an = p
	goto J
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	q = a7
	goto L
M:
	ap = q
	goto N
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	r = a9
	goto P
Q:
	ar = r
	goto R
S:
	m.StepsLeft = b - 1
	bc = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = bd
	goto T
f:
	G = 0
	goto V
W:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	u = bi
	goto X
Y:
	az = u
	goto Z
}
func Fn8853(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, b, f, P, Q, R, S, v, T, w, U, V, x, W, X, Y int32
	var y, Z, z, aa, ab, k, ac, l, ad, n, ae, af, ag, i, A, ah int32
	var B, o, ai, p, C, q, aj, r, ak, al, D, am, E, F, G, an int32
	var ao, ap, aq, ar, H, as, at, s, au, av, aw, t, ax, ay, d, e int32
	var az, aA, aB, h, aC, aD, g, aE, I, J, K, L, aF, aG, u, aH int32
	var j, aI, N int32
	_, _, _ = U, ae, ak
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
	R = Fn1917(m)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	v = f - 32
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T & 16842751
	w = 2
	m.StepsLeft = c - 1
	U = Fn5011(m, b, w, 0)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(x)+12))
	X = 14968
	*(*uint16)(unsafe.Add(a, uint32(x+W)+16)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 2
	y = b + 12
	m.StepsLeft = c - 1
	Fn1909(m, b, b+16, y)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	if aa&z == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		r = w
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = ai
	C = o
i:
	q = p + 2
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(q) < uint32(aj) {
		E = p
		F = q
		G = C
		goto j
	}
	r = q
h:
	m.StepsLeft = c - 1
	ak = Fn5011(m, b, r, 0)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = am
	F = r
	G = D
j:
	an = 14957
	*(*uint16)(unsafe.Add(a, uint32(E+G)+16)) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = F
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 1073741824 <= uint32(ap) {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if H != 0 {
		s = H
		goto b
	}
	m.StepsLeft = c - 1
	as = Fn4383(m, f)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = as
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	m.StepsLeft = c - 1
	Fn1909(m, b, b+32, b+12)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1918(m, av)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, _consts[114]))
	j = aH
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aI&64 != 0 {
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
	Fn670(m)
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
	Fn1909(m, b, f-56, y)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto p
	}
	n = z
q:
	m.StepsLeft = c - 1
	ae = Fn5011(m, b, n, 0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	i = n
	A = ag
r:
	ah = 59
	*(*uint8)(unsafe.Add(a, uint32(i+A+15))) = uint8(ah)
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	p = i
	C = B
	goto i
p:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = ac + 1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l) < uint32(ad) {
		i = l
		A = k
		goto r
	}
	n = l
	goto q
k:
	m.StepsLeft = c - 1
	aq = Fn4381(m, f)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = aq
	goto b
l:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(t+ax)+16)) = uint8(ay)
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(az) <= uint32(e) {
		goto s
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aA&64 != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	h = Fn4983(m, d, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aD & -513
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
	g = Fn4978(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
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
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aF&64 != 0 {
		u = g
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aG - 1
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
func Fn9051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, c, w, x, y, o, z, A, B, i, k, C, D, E, e int32
	var p, F, G, H, q, I, l, J, K, L, N, O, P, g, Q, R int32
	var S, f, T, U, V, n, W, X, Y, Z, r, s, aa, t, ab, ac int32
	var ad, ae, af, j, ag, ah, ai, aj, h, ak, al, am, an, ao, ap, aq int32
	var ar, as, u, at, au int32
	_, _, _ = z, ac, at
	v = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if w != 1 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	o = 0
	m.StepsLeft = b - 1
	z = Fn527(m, y, o, 8555727, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	switch l2 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if l3 == 0 {
		goto f
	}
	i = l3
g:
	m.StepsLeft = b - 1
	k = Fn9052(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	m.StepsLeft = b - 1
	D = Fn9048(m, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(i)+188))
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	G = *(*int32)(unsafe.Add(a, _consts[117]))
	if F != G {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if K&64 == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(k-4152))) = e
	m.StepsLeft = b - 1
	N = Fn9027(m, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(k-4160))) = N
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	as = *(*int32)(unsafe.Add(a, _consts[115]))
	u = 0
	m.StepsLeft = b - 1
	at = Fn527(m, as, u, 8579878, u)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
e:
	if l3 == 0 {
		goto k
	}
	g = l3
l:
	Q = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + -48
	m.StepsLeft = b - 1
	R = Fn709(m, l0, 8718433, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn9052(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	m.StepsLeft = b - 1
	U = Fn9048(m, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(g)+188))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, _consts[118]))
	if X != Y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f-4152))) = n
	m.StepsLeft = b - 1
	ae = Fn9027(m, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-4160))) = ae
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ag&64 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f-4116))) = j
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(f-4120))) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[115]))
	h = d + -24
	if h != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[119])) = aj
	*(*int32)(unsafe.Add(a, _consts[120])) = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	m.StepsLeft = b - 1
	an = Fn9053(m, f-4168, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[120])) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, _consts[119])) = aq
	if an != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, l4)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	goto b
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = B
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H&64 != 0 {
		goto r
	}
	q = 262
s:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = 0
	m.StepsLeft = b - 1
	Fn3205(m, p, I, i, l, 1, d+-24, l, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
r:
	q = 6
	goto s
i:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = P
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if Z&64 != 0 {
		goto t
	}
	r = 262
u:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aa&64 != 0 {
		goto v
	}
	t = 262
w:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	ac = Fn114(m, ab, g, g+188, 8424016, 11, 0, 2, d+-24, d+-40)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	r = 6
	goto u
v:
	t = 6
	goto w
n:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	al = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = al
	goto q
}
func Fn9443(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, ae, af, ag, A, B, ah, C, ai, aj, ak, al, D, E, F int32
	var am, an, ao, ap, aq, ar, G, H, k, l, as, at, I, e, J, K int32
	var L, N, n, f, o, g, p, O, au, av, q, P, Q, R, r, s int32
	var aw, ax, ay, S, d, az, t, u, aA, T, v, w, x, U, V, W int32
	var y, X, z, aB, aC, Y, aD, aE, aF, aG, aH, aI, aJ, Z, aK, i int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, j, aV, aW, aX, aa, aY int32
	var aZ, a0, h, ab, a1, ac, a2 int32
	_, _, _, _, _, _, _ = ai, am, aq, aG, aO, aT, a0
	ad = m.G0
	c = ad - 96
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 88
	m.StepsLeft = b - 1
	af = Fn709(m, ae, 8632701, c+80)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+88))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ak = Fn9537(m, A+16, B, 0, 8, c+84, c+92)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, _consts[121]))
	if G != 0 {
		goto l
	}
	H = 12716208
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	if k == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto o
	}
p:
	H = k + 32
	goto m
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	ah = *(*int32)(unsafe.Add(a, _consts[122]))
	C = 0
	m.StepsLeft = b - 1
	ai = Fn527(m, ah, C, 8718215, C)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
k:
	D = *(*int32)(unsafe.Add(a, _consts[122]))
	E = *(*int32)(unsafe.Add(a, uint32(c)+88))
	F = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if F != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	aq = Fn527(m, D, 0, 8715969, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	m.StepsLeft = b - 1
	am = Fn527(m, D, 0, 8460539, c+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn4930(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+237)))
	if aL&1 != 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if aQ != 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aV&64 == 0 {
		goto t
	}
	aa = i
u:
	*(*int64)(unsafe.Add(a, _consts[123])) = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = j
	m.StepsLeft = b - 1
	Fn9540(m, aa)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	a0 = Fn10452(m, aZ+16)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ab&64 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto d
	}
	if ab&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	if e == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(J) < 7 {
		goto c
	}
	K = e + 16
	L = 8682340
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if N != 0 {
		goto w
	}
	R = L
x:
	r = R
	s = 0
f:
	m.StepsLeft = b - 1
	aw = Fn10497(m, s)
	a = m.M
	b = m.StepsLeft
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	ay = Fn10497(m, ax)
	a = m.M
	b = m.StepsLeft
	if aw-ay != 0 {
		goto c
	}
	S = 0
	m.StepsLeft = b - 1
	d = Fn9564(m, K, J, S, 2, S)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if t != d {
		goto y
	}
z:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aB&64 != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = aC - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	aG = Fn527(m, aF, 0, 8531386, c - -64)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
l:
	I = G
A:
	e = I
	goto e
B:
	at = *(*int32)(unsafe.Add(a, uint32(l)+104))
	I = at
	goto A
n:
	e = 0
	goto e
o:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if as != 1 {
		goto B
	}
	goto p
w:
	n = e + 17
	f = L
	o = 6
	g = N
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	O = 0
	if base.B2i32(p == O)|base.B2i32(o == O) != 0 {
		r = f
		s = g
		goto f
	}
	if g != p {
		goto D
	}
E:
	q = 1
	P = f + q
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Q != 0 {
		n = n + q
		f = P
		o = o - q
		g = Q
		goto C
	}
	R = P
	goto x
D:
	m.StepsLeft = b - 1
	au = Fn10497(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	av = Fn10497(m, p)
	a = m.M
	b = m.StepsLeft
	if au != av {
		r = f
		s = g
		goto f
	}
	goto E
h:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aI&64 != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
y:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != aA {
		goto h
	}
	T = 16
	v = 0
	if u == v {
		z = v
		goto i
	}
	w = d + T
	x = t + T
	U = u
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V == W {
		goto G
	}
	z = V - W
i:
	if z != 0 {
		goto h
	}
	goto z
G:
	y = 1
	X = U - y
	if X != 0 {
		w = w + y
		x = x + y
		U = X
		goto F
	}
	z = v
	goto i
r:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	aO = Fn527(m, aN, 0, 8700541, c+48)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
s:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aR
	aS = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	aT = Fn527(m, aS, 0, 8700606, c+32)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
t:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aa = aX
	goto u
v:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn9450(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, D, b, n, E, F, G, o, H, I, d, h, J, p, K, L int32
	var N, O, q, P, Q, R, S, i, j, r, s, k, f, T, e, U int32
	var t, V, W, X, Y, u, Z, aa, ab, v, ac, ad, ae, af, w, ag int32
	var ah, ai, x, aj, ak, al, am, g, y, z, an, ao, ap, A, aq, B int32
	var ar, as, at, C, au, av int32
	_, _, _, _, _, _, _, _ = K, P, V, Z, ac, ag, aj, au
	l = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(n)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 30
	m.StepsLeft = c - 1
	F = Fn709(m, E, 8718400, b)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(o)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = o - I
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if N == 1 {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if R == 1 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch i {
	case 0:
		j = h
		goto d
	case 1, 2, 3:
		f = i
		goto i
	default:
	}
	if i != 9021976 {
		goto j
	}
	j = h
d:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(j)+236)))
	if r&32 != 0 {
		goto k
	}
	s = 1
l:
	if r&64 != 0 {
		goto m
	}
	k = s
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	f = k
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	if T != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e == 0 {
		g = e
		goto c
	}
	if e == 9021976 {
		goto e
	}
	if e != 8192 {
		goto o
	}
	if f == 3 {
		goto p
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if ae != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, _consts[125]))
	w = 0
	m.StepsLeft = c - 1
	ag = Fn527(m, af, w, 8516755, w)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
f:
	J = *(*int32)(unsafe.Add(a, _consts[125]))
	p = 0
	m.StepsLeft = c - 1
	K = Fn527(m, J, p, 8424986, p)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	O = *(*int32)(unsafe.Add(a, _consts[128]))
	q = 0
	m.StepsLeft = c - 1
	P = Fn527(m, O, q, 8394978, q)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
j:
	at = *(*int32)(unsafe.Add(a, _consts[125]))
	C = 0
	m.StepsLeft = c - 1
	au = Fn527(m, at, C, 8631898, C)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	j = S
	goto d
k:
	s = 3
	goto l
m:
	k = 2
	goto n
c:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y)+236)))
	an = z & 65407
	*(*uint16)(unsafe.Add(a, uint32(y)+236)) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	A = Fn9451(m, ao, f, ap, g)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(B)+236)))
	as = ar&65407 | z&128
	*(*uint16)(unsafe.Add(a, uint32(B)+236)) = uint16(as)
	if A != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+168))
	g = am & 15728640
	goto c
s:
	ai = *(*int32)(unsafe.Add(a, _consts[125]))
	x = 0
	m.StepsLeft = c - 1
	aj = Fn527(m, ai, x, 8672947, x)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
o:
	if e != 4096 {
		goto s
	}
	if f == 3 {
		goto t
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if X != 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, _consts[125]))
	u = 0
	m.StepsLeft = c - 1
	Z = Fn527(m, Y, u, 8516613, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
t:
	U = *(*int32)(unsafe.Add(a, _consts[125]))
	t = 0
	m.StepsLeft = c - 1
	V = Fn527(m, U, t, 8493720, t)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
u:
	g = 1048576
	goto c
p:
	ab = *(*int32)(unsafe.Add(a, _consts[125]))
	v = 0
	m.StepsLeft = c - 1
	ac = Fn527(m, ab, v, 8493816, v)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
q:
	g = 2097152
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
}
func Fn9487(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, L, d, N, O, v, P, Q, f, g, R, w, S, T, x, y int32
	var h, o, z, U, V, W, p, j, X, Y, Z, aa, ab, ac, ad, ae int32
	var A, af, B, C, q, ag, r, ah, ai, aj, ak, al, am, an, k, s int32
	var ao, ap, aq, ar, as, at, D, au, t, E, av, aw, F, ax, ay, u int32
	var G, az, aA, i, e, l, c, aB, H, aC, aD, aE, aF, aG, aH, aI int32
	var I, aJ, aK, aL, aM, J, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var K int32
	_, _, _, _, _, _, _, _, _, _ = S, ab, al, ap, ax, az, aG, aJ, aO, aT
	n = 0
	L = m.G0
	d = L - 32
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(v)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	f = v - Q
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto h
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(g)+236)))
	if x&96 != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if x&8 == 0 {
		goto j
	}
k:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	t = 0
	m.StepsLeft = b - 1
	E = Fn3160(m, au+16, 8608286, t, t, t)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if E != 0 {
		u = E
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, _consts[115]))
	F = 0
	m.StepsLeft = b - 1
	ax = Fn527(m, aw, F, 8607265, F)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	R = *(*int32)(unsafe.Add(a, _consts[125]))
	w = 0
	m.StepsLeft = b - 1
	S = Fn527(m, R, w, 8424986, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	c = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	H = c + 16
	m.StepsLeft = b - 1
	aC = Fn3126(m, i, H, e)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != e {
		goto l
	}
	if l != 0 {
		goto m
	}
n:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+180))
	if aS != i {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(e+H))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW&64 != 0 {
		goto q
	}
	K = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	goto b
i:
	m.StepsLeft = b - 1
	y = Fn4501(m, g+36, 8480220, 14)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		as = *(*int32)(unsafe.Add(a, _consts[114]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = as
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if z == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o)+236)))
	if U&8 != 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if V&240 != 0 {
		goto c
	}
	k = z
	s = n
f:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+52))
	m.StepsLeft = b - 1
	ap = Fn3139(m, k, ao, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	i = k
	e = ar
	l = s
	goto e
c:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 0
	m.StepsLeft = b - 1
	j = Fn3160(m, W+16, 8608286, p, p, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j == 0 {
		goto s
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if ad&240 == 0 {
		k = j
		s = n
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+106)))
	if ae&2 != 0 {
		goto t
	}
	A = 16
u:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(h+A))))
	B = af & 61440
	if B == 8192 {
		goto v
	}
	C = 0
w:
	if B == 4096 {
		goto x
	}
	q = C
y:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(j)+64)))
	m.StepsLeft = b - 1
	r = Fn1381(m, q, 0, ag&1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if r == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1387(m, j+8, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = j
	s = r
	goto f
s:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	ab = Fn527(m, aa, 0, 8715778, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
t:
	A = 20
	goto u
v:
	C = 8434941
	goto w
x:
	q = 8540525
	goto y
z:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	ak = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	al = Fn527(m, ak, 0, 8690229, d+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
d:
	G = 0
	m.StepsLeft = b - 1
	az = Fn3139(m, u, G, G)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = u
	e = at
	l = n
	goto e
j:
	D = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if D != 0 {
		u = D
		goto d
	}
	goto k
l:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+180))
	if aF != i {
		goto A
	}
B:
	aI = *(*int32)(unsafe.Add(a, _consts[115]))
	I = 0
	m.StepsLeft = b - 1
	aJ = Fn527(m, aI, I, 8607265, I)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aL&64 != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
A:
	m.StepsLeft = b - 1
	aG = Fn3120(m, i, 3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto B
m:
	m.StepsLeft = b - 1
	aO = Fn1388(m, l)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1389(m, l)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	aT = Fn3120(m, i, 3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto p
q:
	K = 6
	goto r
}
func Fn9503(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, S, T, t, U, V, d, e, W, u, X, Y, v, Z int32
	var aa, ab, ac, ad, w, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, x, at, f, y, au, av, k, l, aw, z, n, A int32
	var i, j, ax, B, ay, az, C, o, D, p, q, aA, r, s, aB, aC int32
	var E, F, aD, G, aE, aF, H, aG, I, aH, J, aI, aJ, g, K, aK int32
	var L, aL, h, N, aM, O, aN, aO, aP, aQ, aR, P, aS, aT, aU, aV int32
	var aW int32
	_, _, _, _, _, _, _ = X, ab, ai, aq, au, aQ, aT
	Q = m.G0
	c = Q - 80
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 72
	m.StepsLeft = b - 1
	S = Fn709(m, R, 8513353, c - -64)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(t)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	d = t - V
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto i
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	if v&32 != 0 {
		goto j
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if ad != 1 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+88))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w)+236)))
	if ae&128 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	ah = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	ai = Fn527(m, ah, 0, 8581375, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	W = *(*int32)(unsafe.Add(a, _consts[125]))
	u = 0
	m.StepsLeft = b - 1
	X = Fn527(m, W, u, 8425037, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
j:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	ab = Fn527(m, aa, 0, 8571265, c+48)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	if v&256 != 0 {
		goto k
	}
	s = e
l:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aB & -512
	aC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	E = aC & 511
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aD | E
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(H)+236)))
	I = 2
	aH = aG | I
	*(*uint16)(unsafe.Add(a, uint32(H)+236)) = uint16(aH)
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(J)+106)))
	aJ = aI | I
	*(*uint16)(unsafe.Add(a, uint32(J)+106)) = uint16(aJ)
	g = *(*int32)(unsafe.Add(a, _consts[130]))
	if g == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K&64 != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	L = aK - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto c
	}
	if K&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, _consts[131]))
	if h == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N&64 != 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	O = aM - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto d
	}
	if N&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, _consts[131])) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	m.StepsLeft = b - 1
	aQ = Fn9547(m, aP, c+76)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if P == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	aS = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	aT = Fn527(m, aS, 0, 8461360, c+16)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn4930(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
k:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ak
	m.StepsLeft = b - 1
	al = Fn9380(m, c+76)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+76))
	x = as + 36
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(at)+48))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y == 0 {
		goto p
	}
	k = y
q:
	l = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l+(aw|k)<<2)))
	if z == -1 {
		goto f
	}
	n = z + l
	A = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if A == f {
		p = n
		goto g
	}
	i = n
	j = A
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ax != k) != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B != ay {
		goto h
	}
	m.StepsLeft = b - 1
	az = Fn10583(m, j+16, f+16, B)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		p = i
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if C == -1 {
		goto f
	}
	o = C + l
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D != f {
		i = o
		j = D
		goto r
	}
	p = o
g:
	q = p
s:
	if q != 0 {
		goto t
	}
	r = 0
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	s = r
	goto l
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	aq = Fn527(m, ap, 0, 8539552, c+32)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	au = Fn4485(m, f)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = av
	goto q
f:
	q = 0
	goto s
t:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	r = aA
	goto u
m:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn9513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var af, c, d, ag, ah, i, j, ai, aj, H, I, k, l, n, o, ak int32
	var al, J, K, p, am, an, ao, ap, aq, ar, as, L, at, N, e, au int32
	var O, av, aw, ax, ay, az, g, q, h, aA, P, r, s, t, Q, R int32
	var S, u, T, v, aB, aC, aD, aE, U, w, f, V, W, X, aF, aG int32
	var aH, aI, Y, x, y, z, aJ, Z, aK, A, B, C, aa, ab, ac, D int32
	var ad, E, F, aL, aM, ae, aN, aO, G int32
	af = m.G0
	c = af - 96
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn9521(m, l0, l5, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	if j != 0 {
		goto n
	}
	if i == 0 {
		goto c
	}
o:
	ao = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if ao != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l1
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 19, 8690625, c+32)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn836(m, d)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	G = 0
e:
	m.G0 = c + 96
	m.StepsLeft = a
	return G
a:
	m.StepsLeft = a
	return 0
m:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 61, 8483297, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = a - 1
	Fn9559(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)+12))
	at = *(*int32)(unsafe.Add(b, uint32(L)+12))
	N = 0
	m.StepsLeft = a - 1
	e = Fn9375(m, L+16, at, N, N, c+92)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto q
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	q = *(*int32)(unsafe.Add(b, _consts[132]))
	if g != q {
		goto r
	}
s:
	m.StepsLeft = a - 1
	Fn836(m, d)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aC = Fn9514(m, 8683458, 1, e+36)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	G = aC
	goto e
c:
	m.StepsLeft = a - 1
	Fn836(m, d)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 61, 8680811, c+16)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
n:
	if i == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if aj == 4 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	Fn836(m, d)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = l1
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 44, 8712790, c+80)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
t:
	H = j + 16
	I = 8476768
	if H == I {
		goto v
	}
	k = H
	l = I
	n = 4
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto x
	}
	o = 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[19]))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(ak)+uint32(_consts[19]))))
	if J == K {
		k = k + o
		l = l + o
		n = n - o
		goto w
	}
	p = J - K
f:
	if p == 0 {
		goto p
	}
	goto u
v:
	p = 0
	goto f
x:
	p = 0
	goto f
q:
	O = *(*int32)(unsafe.Add(b, uint32(c)+92))
	if O != 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = ay
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 16, 8483322, c+48)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = O
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 16, 8461360, c - -64)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+92))
	m.StepsLeft = a - 1
	Fn4930(m, aw)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
g:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(e)+44)))
	if aE&8 != 0 {
		goto b
	}
	U = e + 36
	w = g + 17
	f = h - 1
	m.StepsLeft = a - 1
	V = Fn4501(m, U, w, f)
	b = m.M
	a = m.StepsLeft
	if V != 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(b, uint32(e)+56))
	Y = *(*int32)(unsafe.Add(b, uint32(e)+52))
	x = aI * 24
	y = Y + 20
	z = Y
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(z)+8)))
	if aJ == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(b, uint32(y)))
	aK = *(*int32)(unsafe.Add(b, uint32(Z)+12))
	if uint32(aK) < uint32(f) {
		goto h
	}
	A = 0
	if f == A {
		E = A
		goto i
	}
	B = Z + 16
	C = w
	aa = f
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if ab == ac {
		goto C
	}
	E = ab - ac
i:
	if E == 0 {
		goto j
	}
h:
	F = 24
	x = x - F
	y = y + F
	z = z + F
	goto A
r:
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if h != aA {
		goto g
	}
	P = 16
	r = 0
	if h == r {
		v = r
		goto k
	}
	s = g + P
	t = q + P
	Q = h
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if R == S {
		goto E
	}
	v = R - S
k:
	if v != 0 {
		goto g
	}
	goto s
E:
	u = 1
	T = Q - u
	if T != 0 {
		s = s + u
		t = t + u
		Q = T
		goto D
	}
	v = r
	goto k
l:
	m.StepsLeft = a - 1
	Fn836(m, d)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	G = ae
	goto e
j:
	m.StepsLeft = a - 1
	aL = Fn9514(m, w, f, U)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ae = aL
	goto l
z:
	W = *(*int32)(unsafe.Add(b, uint32(V)))
	X = int32(*(*uint16)(unsafe.Add(b, uint32(W)+106)))
	if X&8 == 0 {
		goto b
	}
	if X&16 == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(b, uint32(W)+84))
	m.StepsLeft = a - 1
	aG = Fn3158(m, aF, l3, l5)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ae = aG
	goto l
C:
	D = 1
	ad = aa - D
	if ad != 0 {
		B = B + D
		C = C + D
		aa = ad
		goto B
	}
	E = A
	goto i
}
func Fn9865(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, Q, c, R, S, T, d, w, U, V, x, W, X, Y, i, Z int32
	var aa, ab, ac, ad, p, ae, af, ag, ah, e, ai, j, aj, ak, al, y int32
	var z, am, A, q, an, ao, ap, aq, B, l, ar, as, C, r, at, f int32
	var au, D, g, av, h, aw, ax, ay, az, E, aA, F, aB, G, aC, H int32
	var aD, k, I, aE, aF, aG, aH, J, aI, aJ, n, o, aK, s, aL, aM int32
	var t, u, K, aN, L, aO, N, O, aP, aQ, P, aR, aS, aT, aU, aV int32
	var aW int64
	_ = aF
	v = 0
	Q = m.G0
	c = Q - 80
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(T-16)))
	if d == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	i = Fn3210(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+304))
	m.StepsLeft = b - 1
	p = Fn244(m, ad, 8538757, 9, 0)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto m
	}
	ah = m.G0
	e = ah - 32
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ai == 0 {
		goto n
	}
	j = e + 16
	m.StepsLeft = b - 1
	aj = Fn234(m, j, p, 0, i)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		f = v
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if al != 4 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(C) < 256 {
		f = C
		goto c
	}
	r = 0
	m.StepsLeft = b - 1
	Fn4470(m, r, 8594883, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = r
c:
	m.G0 = e + 32
	au = *(*int32)(unsafe.Add(a, _consts[63]))
	if au != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D&f == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if I != 0 {
		goto q
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f&128|base.B2i32(aH != 2) != 0 {
		P = k
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	n = aJ
	o = aI << 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if aK == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s == k {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aL != aM {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if t == u {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if K != aN {
		goto d
	}
	L = 16
	m.StepsLeft = b - 1
	aO = Fn10583(m, t+L, u+L, K)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto e
	}
d:
	N = 16
	n = n + N
	o = o - N
	goto r
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	if w != 0 {
		goto s
	}
t:
	x = 0
	m.StepsLeft = b - 1
	Fn4470(m, x, 8425164, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(w)+16))
	V = *(*int32)(unsafe.Add(a, _consts[133]))
	if U == V {
		goto b
	}
	goto t
l:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8572153, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
m:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8538477, c+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	f = 127
	goto c
o:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y == 10 {
		goto u
	}
	A = j
	q = y
v:
	switch q {
	case 0:
		B = 8510066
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
	aq = Fn667(m, q)
	a = m.M
	b = m.StepsLeft
	l = aq
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8497687, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = v
	goto c
u:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	q = am
	goto v
i:
	l = B
	goto f
x:
	B = 8535465
	goto i
w:
	l = 8542427
	goto f
y:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	l = ap + 16
	goto f
p:
	m.StepsLeft = b - 1
	g = Fn247(m, D)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn247(m, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8694190, c+32)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E&64 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	F = aA - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto g
	}
	if E&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if G&64 != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aC - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto b
	}
	if G&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
A:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	aE = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	aF = Fn506(m, aE, I+16, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
h:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aT = Fn246(m, c - -64, i, P, aR, aS)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aW
	goto b
B:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(o != 0) == 0 {
		P = O
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aP
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8583141, c+48)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
e:
	goto B
}
func Fn9946(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, S, c, T, p, g, z, U, V, W, X, h, A, q, n, Y int32
	var Z, aa, B, e, C, D, ab, ac, E, ad, F, ae, af, ag, o, G int32
	var r, ah, s, ai, t, aj, ak, al, k, H, I, u, v, am, an, ao int32
	var J, ap, K, L, N, aq, ar, as, at, au, w, x, av, d, f, aw int32
	var ax, ay, l, az, aA, i, aB, O, P, Q, R, aC, aD, aE, j int32
	_, _ = aj, an
	y = 0
	S = m.G0
	c = S - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	m.StepsLeft = b - 1
	Fn9943(m, c+36)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[135]))
	g = *(*int32)(unsafe.Add(a, uint32(p)+8))
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if z&65280 != 0 {
		goto f
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = X
	A = y
	q = W
	n = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn1918(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if w != 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, _consts[114]))
	j = aE
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
f:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
	goto g
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Y&4 != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = aa
	e = Z
	C = n
	D = h + 24
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ab == 0 {
		goto c
	}
	if e == 0 {
		goto m
	}
	E = 0
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if ad != 10 {
		o = E
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[135]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if ae != 7 {
		o = E
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b - 1
	ag = Fn4503(m, af, e)
	a = m.M
	b = m.StepsLeft
	o = ag
d:
	if o == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 127 < uint32(G) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(s) < uint32(ai) {
		k = s
		H = r
		goto o
	}
	t = s
p:
	m.StepsLeft = b - 1
	aj = Fn5011(m, c+40, t, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k = t
	H = al
o:
	*(*uint8)(unsafe.Add(a, uint32(k+H+15))) = uint8(G)
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = u + k
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(am) <= uint32(v) {
		goto q
	}
	K = k
	L = I
r:
	if u != 0 {
		goto s
	}
t:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = v
	m.StepsLeft = b - 1
	Fn1909(m, c+40, o, c+36)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	h = D
	A = e
	q = q - 1
	n = C
	goto h
k:
	B = n
	e = A
	C = n + 1
	D = h + 16
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8603306, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
n:
	t = 1
	goto p
q:
	m.StepsLeft = b - 1
	an = Fn5011(m, c+40, v, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = ap
	L = J
	goto r
s:
	N = 16
	base.MemoryCopy(m, K+L+N, e+N, u)
	goto t
j:
	x = 0
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(w+av)+16)) = uint8(x)
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == x {
		j = x
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aw) <= uint32(f) {
		goto u
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ax&64 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn4983(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aA & -513
	j = l
	goto b
u:
	j = d
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(O) {
		goto v
	}
	P = O
w:
	Q = P + 1
	if Q != 0 {
		goto x
	}
y:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aC&64 != 0 {
		j = i
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aD - 1
	j = i
	goto b
v:
	P = f
	goto w
x:
	R = 16
	base.MemoryCopy(m, i+R, d+R, Q)
	goto y
}
func Fn10226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, c, y, z, A, o, B, p, C, q, D, E, F, G, H int32
	var I, J, g, K, L, N, k, O, P, Q, R, S, T, U, r, V int32
	var W, X, d, Y, Z, l, aa, ab, s, ac, ad, t, j, ae, i, af int32
	var ag, ah, ai, aj, f, u, ak, al, am, h, v, an, w, ao, n, ap int32
	var aq, ar, as int32
	_, _, _, _, _ = L, O, Q, S, U
	e = 0
	x = m.G0
	c = x - 4160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 4148
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 4140
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 4156
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 4144
	m.StepsLeft = b - 1
	z = Fn709(m, y, 8513332, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if o == 8 {
		goto e
	}
	q = e
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	if D == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	m.StepsLeft = b - 1
	G = Fn10227(m, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	m.StepsLeft = b - 1
	g = Fn7390(m, J, c+32)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
j:
	if l3 != 0 {
		goto k
	}
	w = 0
	m.StepsLeft = b - 1
	Fn10345(m, w, 2, 8610032, w)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 4160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = B - 16
	m.StepsLeft = b - 1
	Fn10207(m, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = p
	goto f
g:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8528769, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
l:
	if o != 8 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	L = 12717888
	N = *(*int32)(unsafe.Add(a, _consts[142]))
	k = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = k
	O = 12717876
	P = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = k
	Q = 12717892
	R = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = k
	S = 12717896
	T = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = 0
	U = 12717884
	r = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	X = m.G0
	d = X - 32
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, _consts[147]))
	if Y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	s = Fn5269(m, g, 0, d+28)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if s != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = ad
p:
	m.StepsLeft = b - 1
	j = Fn5770(m, t, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if j == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ai | 1
	f = j
c:
	m.G0 = d + 32
	u = 0
	if f == u {
		h = u
		goto d
	}
	m.StepsLeft = b - 1
	ak = Fn5803(m, f, 0, V, W)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 0 <= ak {
		h = f
		goto d
	}
	m.StepsLeft = b - 1
	Fn5778(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 0
d:
	*(*int32)(unsafe.Add(a, _consts[142])) = N
	*(*int32)(unsafe.Add(a, _consts[143])) = P
	*(*int32)(unsafe.Add(a, _consts[144])) = R
	*(*int32)(unsafe.Add(a, _consts[145])) = T
	*(*int32)(unsafe.Add(a, _consts[146])) = r
	if r == 0 {
		goto r
	}
s:
	if h != 0 {
		goto l
	}
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = b - 1
	Fn5777(m, s, 8457313, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = e
	goto c
n:
	Z = *(*int32)(unsafe.Add(a, _consts[147]))
	m.StepsLeft = b - 1
	l = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	if l != 0 {
		t = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	m.StepsLeft = b - 1
	Fn5777(m, 1524, 8457331, d+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = e
	goto c
q:
	i = 0
	m.StepsLeft = b - 1
	Fn5484(m, i, i, i, 1, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	Fn5265(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = i
	goto c
r:
	*(*int32)(unsafe.Add(a, _consts[148])) = 1
	goto s
k:
	v = 0
	m.StepsLeft = b - 1
	Fn4470(m, v, 8610032, v)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
m:
	n = 0
	m.StepsLeft = b - 1
	ap = Fn719(m, l1, l2, n, n, n)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		as = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(as-16))) = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn5778(m, h)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10337(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, G, H, I, s, J, K, L, t, n, u, N, e, v int32
	var O, w, x, P, Q, o, g, R, S, p, d, f, T, U, V, k int32
	var W, X, h, Y, y, z, A, B, Z, aa, l, ab, q, ac, r, ad int32
	var C, i, j, ae, D, af, ag int32
	E = m.G0
	c = E - 32
	m.G0 = c
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	I = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 31
	if H == 8 {
		goto h
	}
	s = 0
i:
	m.StepsLeft = b - 1
	J = Fn710(m, G, s, 8607211, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == -1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	n = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if n == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(t-4)))
	v = 0
	if e|base.B2i32(l2 == v) == v {
		goto k
	}
	if n == 0 {
		o = -1
		goto c
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x == w {
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	P = Fn5268(m, x)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	o = P
c:
	if e != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	s = l0 + 16
	goto i
b:
	m.StepsLeft = b
	return
j:
	u = 0
	m.StepsLeft = b - 1
	Fn4470(m, u, 8424944, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	O = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto a
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	if R == 1 {
		goto m
	}
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn4992(m, i, 1, 24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	D = j + 16
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(i+D))) = uint8(af)
	goto a
m:
	if g != 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, _consts[114]))
	r = ac
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ad&64 != 0 {
		goto r
	}
	C = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	goto a
p:
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(g+S)+16)) = uint8(p)
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == p {
		q = p
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(T) <= uint32(f) {
		goto t
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	k = Fn4983(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X & -513
	l = k
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	q = l
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	r = q
	goto q
t:
	q = d
	goto e
f:
	m.StepsLeft = b - 1
	h = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(y) {
		goto u
	}
	z = y
v:
	A = z + 1
	if A != 0 {
		goto w
	}
x:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		l = h
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aa - 1
	l = h
	goto g
u:
	z = f
	goto v
w:
	B = 16
	base.MemoryCopy(m, h+B, d+B, A)
	goto x
r:
	C = 6
	goto s
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ag = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto a
n:
	base.MemoryCopy(m, D, g+16, i)
	goto o
}
func Fn10517(m *base.Module, l0 float64) float64 {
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
func Fn10633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, D, c, E, F, G, H, n, y, I, J, K, L, i, d, N int32
	var O, P, Q, R, S, z, T, o, e, U, V, f, W, A, g, X int32
	var Y, Z, aa, ab, ac, ad, p, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, q, r, s, aq, ar, t, j, as, at, B, au, av, u int32
	var aw, h, ax, C, ay, k, l, v, az, aA, w, aB, aC, aD, aE, aF int32
	_ = ah
	x = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(x)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 36
	m.StepsLeft = b - 1
	F = Fn709(m, E, 8607186, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto d
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	L = m.G0
	i = L - 1024
	m.G0 = i
	m.StepsLeft = b - 1
	d = Fn8350(m, H)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8506266, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = i + 1024
	goto e
h:
	if l2 == 0 {
		o = x
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn10596(m, n)
	a = m.M
	b = m.StepsLeft
	if Q != y {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	z = Fn3160(m, n, 8608286, 8, 0, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z != 0 {
		o = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if O&1 != 0 {
		goto h
	}
	goto g
c:
	m.StepsLeft = b - 1
	e = Fn8360(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	f = Fn4978(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	g = Fn4978(m, A&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	m.StepsLeft = b - 1
	Fn8364(m, f, d, e, I, J)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l2 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn8365(m, g+16, d, e, f, n, y)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
k:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+36))
	q = f
	r = f
	s = ap
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto m
	}
	j = g + 16
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn8365(m, j, d, e, f, j, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if B != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8361(m, d, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if K != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	h = Fn4981(m, u, 2, 24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u << 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	C = h + 16
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	k = C
	l = j
	v = ay
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(C+aD<<1))) = uint8(aE)
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto b
i:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8447528, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
j:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, e, f, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	p = Fn3126(m, o, i, 1024)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < p {
		goto t
	}
	m.StepsLeft = b - 1
	ah = Fn3120(m, o, 3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 <= p {
		goto u
	}
	m.StepsLeft = b - 1
	Fn8361(m, d, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32, int32))(m, e, i, p)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto s
u:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32, int32))(m, g+16, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto k
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ar = aq ^ 106
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ar)
	t = 1
	q = q + t
	r = r + t
	s = s - t
	goto l
n:
	base.MemoryFill(m, f, int32(0), B)
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(u+j))) = uint8(aw)
	goto b
r:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>4))+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aA)
	w = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB&15)+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(k+w))) = uint8(aC)
	k = k + 2
	l = l + w
	v = v - w
	goto q
}
func Fn10677(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Q = Fn700(m, n, c+28, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	w = 9
	x = n
	y = v
	z = 22
j:
	m.StepsLeft = b - 1
	Fn672(m, w, y, 0, z, x)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A != 0 {
		goto k
	}
	B = T
l:
	m.StepsLeft = b - 1
	U = Fn718(m, c+8, B)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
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
	Fn1126(m, C, q, p)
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
	Fn4647(m, c+8)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
h:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, u)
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
	goto c
k:
	B = A
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto b
m:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn1126(m, C, Y, 0)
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
	ab = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	Fn682(m, ab, 1, 8499797, d)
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
	ad = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	Fn682(m, ad, 1, 8499797, d+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = 0
	goto e
}
func Fn10699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ab, ac, a2, k, e, a3, A, l, a4, ad, ae, B, C, af, ag int32
	var a5, a6, ah, n, ai, o, aj, a7, D, a8, E, ak, a9, p, f, ba int32
	var F, q, bb, al, am, G, H, an, ao, bc, bd, ap, r, aq, s, ar int32
	var be, I, bf, as, t, u, g, h, bg, at, au, J, K, av, aw, bh int32
	var bi, ax, v, ay, w, az, x, i, bj, aA, aB, L, N, aC, aD, bk int32
	var bl, aE, y, aF, z, aG, bm, aH, aI, aJ, bn, bo, c, bp, bq, br int32
	var bs, bt, d, bu, aK, bv, aL, bw, bx, aM, O, by, aN, P, Q, R int32
	var aO, aP, aQ, S, aR, T, U, aS, bz, aT, bA, aU, bB, aV, bC, bD int32
	var V, aW, bE, aX, aY, aZ, a0, a1, W, X, Y, Z, aa, bF int32
	j = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ab-3) <= 4294967293 {
		goto s
	}
	k = l0 + 48
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a3 == 8 {
		goto t
	}
	E = e
u:
	ak = 1
	if E == 0 {
		a0 = k
		a1 = ak
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aX = k
	aY = ak
	aZ = a9 + 16
v:
	W = 3
	X = aX
	Y = aY
	Z = aZ
	aa = 0
k:
	m.StepsLeft = b - 1
	Fn672(m, W, Y, Z, aa, X)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b
	return
s:
	ac = 1
	m.StepsLeft = b - 1
	Fn671(m, ac, 2)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		W = ac
		X = j
		Y = j
		Z = j
		aa = 0
		goto k
	}
a:
	m.StepsLeft = b
	return
j:
	W = 9
	X = a0
	Y = a1
	Z = j
	aa = 18
	goto k
l:
	aW = 2
	if V == 0 {
		a0 = p
		a1 = aW
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aX = p
	aY = aW
	aZ = bE + 16
	goto v
w:
	bD = *(*int32)(unsafe.Add(a, _consts[153]))
	V = bD
	goto l
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	g = D - 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if u == h {
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bg&1 != 0 {
		goto x
	}
	ax = u
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = base.B2i32(v == h)
	if v == h {
		w = ay
		goto d
	}
	if v != 0 {
		ax = v
		goto y
	}
	w = ay
d:
	az = w
z:
	if az != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+24))
	i = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if x == i {
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bj&1 != 0 {
		goto A
	}
	aE = x
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = base.B2i32(y == i)
	if y == i {
		z = aF
		goto e
	}
	if y != 0 {
		aE = y
		goto B
	}
	z = aF
e:
	aG = z
C:
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.StepsLeft = b
	return
D:
	p = l0 - -64
	f = *(*int32)(unsafe.Add(a, _consts[153]))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ba != 8 {
		V = f
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if f == 0 {
		I = F
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if q == f {
		I = F
		goto n
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bb&1 != 0 {
		goto E
	}
	ap = q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(r == f)
	if r == f {
		s = aq
		goto f
	}
	if r != 0 {
		ap = r
		goto F
	}
	s = aq
f:
	ar = s
G:
	if ar == 0 {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	I = be
n:
	bf = *(*int32)(unsafe.Add(a, uint32(I-8)))
	as = bf
	goto m
t:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		D = A
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if l == e {
		D = A
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a4&1 != 0 {
		goto H
	}
	ah = l
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(n == e)
	if n == e {
		o = ai
		goto g
	}
	if n != 0 {
		ah = n
		goto I
	}
	o = ai
g:
	aj = o
J:
	if aj == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	D = a7
o:
	if ab != 1 {
		goto D
	}
	as = 2
	goto m
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = a8
	goto u
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if ad == 0 {
		goto L
	}
	ae = ad + 1
	B = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = ae - 1
	af = 0
	ag = base.B2i32(C != af)
	if C == af {
		o = ag
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+288))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+B)))
	if a6 != e {
		ae = C
		B = B + 4
		goto M
	}
	o = ag
	goto g
L:
	aj = 0
	goto J
E:
	al = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if al == 0 {
		goto N
	}
	am = al + 1
	G = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = am - 1
	an = 0
	ao = base.B2i32(H != an)
	if H == an {
		s = ao
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)+288))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+G)))
	if bd != f {
		am = H
		G = G + 4
		goto O
	}
	s = ao
	goto f
N:
	ar = 0
	goto G
b:
	bm = *(*int32)(unsafe.Add(a, uint32(t-4)))
	aH = 2
	aI = base.B2i32(as == aH)
	aJ = t - 8
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	m.StepsLeft = b - 1
	c = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, bm, aH, aI)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if c == 0 {
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	m.StepsLeft = b - 1
	d = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, br, 2, aI)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if d == 0 {
		goto Q
	}
	if c != d {
		goto R
	}
S:
	U = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aS&64 != 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = bz - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto h
	}
	if aS&128 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
h:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU&64 != 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = bB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto q
	}
	if aU&128 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
q:
	goto c
x:
	at = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if at == 0 {
		goto V
	}
	au = at + 1
	J = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = au - 1
	av = 0
	aw = base.B2i32(K != av)
	if K == av {
		w = aw
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)+288))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+J)))
	if bi != h {
		au = K
		J = J + 4
		goto W
	}
	w = aw
	goto d
V:
	az = 0
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if aA == 0 {
		goto X
	}
	aB = aA + 1
	L = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = aB - 1
	aC = 0
	aD = base.B2i32(N != aC)
	if N == aC {
		z = aD
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)+288))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+L)))
	if bl != i {
		aB = N
		L = L + 4
		goto Y
	}
	z = aD
	goto e
X:
	aG = 0
	goto C
P:
	m.StepsLeft = b - 1
	Fn2711(m, aJ)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK&64 != 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = bv - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto i
	}
	if aK&128 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn2711(m, g)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
Z:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto i
R:
	aM = 2
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != by {
		U = aM
		goto p
	}
	aN = 16
	P = 0
	if O == P {
		T = P
		goto r
	}
	Q = c + aN
	R = d + aN
	aO = O
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aP == aQ {
		goto ab
	}
	T = aP - aQ
r:
	if T != 0 {
		U = aM
		goto p
	}
	goto S
ab:
	S = 1
	aR = aO - S
	if aR != 0 {
		Q = Q + S
		R = R + S
		aO = aR
		goto aa
	}
	T = P
	goto r
T:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
U:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
