package p67

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p61"
	"unsafe"
)

func Fn161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn162(m, l0, l1, j, i, l3)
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
	Fn162(m, l0, l1, 4, l2+x, y)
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
	Fn162(m, l0, l1, 0, V, l3)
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
	Fn162(m, l0, l1, 0, F, l3)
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
	Fn162(m, l0, l1, 0, ab, ac)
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
func Fn398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ag = Fn18572(m, o+16, l2+16, L)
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
	j = Fn5014(m, E)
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
	aE = Fn4572(m, s, l2, e+32)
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
	Fn4501(m, 64, 8788954, e)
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
	ab = Fn4520(m, l2)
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
	ap = Fn363(m, h, P, l3, R, l0, 0, 68)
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
	B = Fn18597(m, S)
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
	i = Fn5014(m, D)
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
	aW = Fn18572(m, d, 8637254, 13)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = c
	goto a
R:
	m.StepsLeft = b - 1
	aU = Fn18572(m, d, 8551013, 11)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	aV = Fn18572(m, d, 8637296, 11)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = c
	goto a
T:
	m.StepsLeft = b - 1
	aT = Fn18572(m, d, 8624667, 10)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c
	goto a
F:
	m.StepsLeft = b - 1
	aS = Fn18572(m, d, 8761680, 12)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = c
	goto a
U:
	m.StepsLeft = b - 1
	aQ = Fn18572(m, d, 8449369, 7)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	aR = Fn18572(m, d, 8449192, 7)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = c
	goto c
B:
	m.StepsLeft = b - 1
	aP = Fn18572(m, d, 8600160, 6)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = c
	goto a
A:
	m.StepsLeft = b - 1
	aN = Fn18572(m, d, 8452180, 5)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	aO = Fn18572(m, d, 8450239, 5)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = c
	goto c
D:
	m.StepsLeft = b - 1
	aM = Fn18572(m, d, 8453658, 10)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c
	goto a
E:
	m.StepsLeft = b - 1
	aK = Fn18572(m, d, 8453646, 11)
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
	aJ = Fn18572(m, d, 8667901, 7)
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
func Fn869(m *base.Module, l0 int32, l1 int32) {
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
	G = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	p = *(*int32)(unsafe.Add(a, _consts[1]))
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
	u = Fn18577(m, h, t)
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
	U = Fn18585(m, h)
	a = m.M
	b = m.StepsLeft
	d = U
o:
	m.StepsLeft = b - 1
	j = Fn5014(m, d&-8+24)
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
	Y = Fn4586(m, X, c)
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
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+200))
	m.StepsLeft = b - 1
	ar = Fn4572(m, ao, aq, c+32)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+204))
	m.StepsLeft = b - 1
	aw = Fn4572(m, at, av, c+16)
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
	Fn4681(m, aA)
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
	F = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+200))
	m.StepsLeft = b - 1
	ag = Fn4572(m, 13689448, af, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+204))
	m.StepsLeft = b - 1
	ak = Fn4572(m, 13689448, aj, c+16)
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
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(I+n)))
	m.StepsLeft = b - 1
	f = Fn18585(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5014(m, f&-8+24)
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
	N = Fn4586(m, L, c)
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
	R = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4966(m, P)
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
	Fn4966(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1542(m *base.Module, l0 int32, l1 int32) {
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
	as = Fn704(m, h, b+76, b+72, D)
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
	Fn673(m, E, F, 0, H, G)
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
	Fn680(m, 1, 8626783, 0)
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
	av = Fn1518(m, b+48, 16, 1)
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
	Fn672(m, 0, A)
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
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = c - 1
	ay = Fn507(m, ax, 8747103, 0)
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
func Fn1615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aJ = Fn703(m, G, 1)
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
	Fn678(m, 1, 4, G)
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
	Fn4682(m, bs)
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
	aL = Fn703(m, K, 2)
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
	Fn678(m, 2, 4, K)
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
	bK = Fn698(m, l3, c+12, 3)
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
	Fn680(m, 3, 8909336, 0)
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
	Fn678(m, 3, 0, l3)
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
	Fn4682(m, aH)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	aj = Fn1654(m, l2, l1, l4, l3, l6, l0, l8)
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
	Fn4683(m, g+8)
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
	Fn4665(m, l1)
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
	Fn4665(m, l3)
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
	Fn4665(m, l5)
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
	Fn679(m, 2, 8626431, 0)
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
	Q = Fn4540(m)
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
	w = Fn4707(m, n)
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
	aa = Fn1654(m, l2, l1, l4, l3, x, f, l8)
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
	Fn4966(m, e)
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
	ah = Fn4585(m, A, r, f)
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
	af = Fn4574(m, A, j, f)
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
	Fn779(m, g, p)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto h
n:
	m.StepsLeft = b - 1
	Fn4681(m, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = b - 1
	Fn4681(m, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = b - 1
	Fn4681(m, l5)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1671(m *base.Module, l0 int32, l1 int32) {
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
	O = Fn690(m, w, N)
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
	ay = Fn697(m, x, d+12, P)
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
	R = Fn690(m, y, Q)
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
	aF = Fn697(m, C, d+8, S)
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
	Fn673(m, ap, aq, 0, an, ao)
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
	Fn672(m, 2, 4)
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
	i = 8952340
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
	c = Fn5028(m, 1, E, o&-8+24)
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
	Fn685(m, 3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn680(m, 4, 8814670, 0)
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
func Fn1801(m *base.Module, l0 int32, l1 int32) {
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
	Q = Fn697(m, j, c+12, r)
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
	T = Fn697(m, k, c+8, t)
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
	Fn680(m, 2, 8896230, 0)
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
	Fn673(m, I, H, J, J, G)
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
	Fn672(m, q, q)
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
	f = Fn4544(m, d)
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
	al = Fn4548(m, f, 0, 1)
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
	at = Fn4585(m, C, as, g)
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
	ax = Fn4587(m, aw, g)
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
	e = Fn4544(m, d+l)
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
	Y = Fn4548(m, e, v, v)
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
	Fn4505(m, u, 8744577, u)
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
	Fn4966(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
n:
	m.StepsLeft = b - 1
	Fn4966(m, f)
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
func Fn2050(m *base.Module, l0 int32, l1 int32) {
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
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	A = p << (uint(b) % 32) & c
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	B = r << (uint(b) % 32) & c
	ah = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	C = t << (uint(b) % 32) & c
	ai = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	D = v << (uint(b) % 32) & c
	aj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9])))
	E = w << (uint(b) % 32) & c
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	F = x << (uint(b) % 32) & c
	al = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11])))
	G = y << (uint(b) % 32) & c
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[12])))
	H = af | (ag | (ah | (ai | (aj | (ak | (al | am))))))
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16])))
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	au = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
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
		av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))))
		i = J + av
		L = 28 - i
		j = int32(int64(int32(uint32(I)>>(uint(L)%32))) | int64(I<<(uint(i)%32)))
		N = 12
		d = 508
		O = int32(uint32(j)>>(uint(N)%32)) & d
		aw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[22])))
		P = 19
		Q = int32(uint32(j)>>(uint(P)%32)) & d
		ax = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[23])))
		R = 5
		S = int32(uint32(j)>>(uint(R)%32)) & d
		ay = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
		T = 127
		U = 2
		V = j & T << (uint(U) % 32)
		az = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[25])))
		k = int32(int64(H<<(uint(i)%32)) | int64(int32(uint32(H)>>(uint(L)%32))))
		W = int32(uint32(k)>>(uint(P)%32)) & d
		aA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[26])))
		X = int32(uint32(k)>>(uint(N)%32)) & d
		aB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[27])))
		Y = int32(uint32(k)>>(uint(R)%32)) & d
		aC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[28])))
		Z = k & T << (uint(U) % 32)
		aD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[29])))
		aa = aw | ax | ay | az | aA | aB | aC | aD
		*(*int32)(unsafe.Add(a, uint32(g+K))) = aa
		*(*int32)(unsafe.Add(a, uint32(h+K))) = aa
		aE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[30])))
		aF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
		aG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
		aH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[33])))
		aI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
		aJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
		aK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
		aL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[37])))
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
func Fn2060(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
					ak = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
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
func Fn2113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	E = Fn2117(m, l1, 8, e+12)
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
	X = Fn2117(m, l1, 4, e+12)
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
	I = Fn2117(m, l1, 8, e+12)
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
	v = 8686647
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
func Fn2197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn4990(m)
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
	at = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = at
	B = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	D = Fn3242(m, C, d, c - -64, 1, c+48)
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
	Fn4966(m, d)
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
	N = Fn4703(m, q)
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
	Fn4682(m, q)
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
	Fn3093(m, l0, 0, 2, 1, 39, 8944666, c)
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
	Fn3093(m, l0, t, 2, t, 77, 8421430, c+32)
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
	Fn4682(m, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	m.StepsLeft = b - 1
	e = Fn4990(m)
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
	au = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = au
	X = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Z = Fn3242(m, Y, e, v, l, l)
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
	Fn4966(m, e)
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
	an = Fn4721(m, c - -64)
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
	Fn4682(m, c - -64)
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
	Fn3093(m, l0, 0, 2, 1, 39, 8818509, c+x)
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
func Fn2203(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4536(m, l0, 8415957, 3)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	d = Fn4536(m, l0, 8549981, 3)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	e = Fn4536(m, l0, 8689353, 4)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	f = Fn4536(m, l0, 8606552, 5)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	g = Fn4536(m, l0, 8717570, 3)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	h = Fn4536(m, l0, 8718971, 3)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	i = Fn4536(m, l0, 8415956, 4)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	j = Fn4536(m, l0, 8637126, 4)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	k = Fn4536(m, l0, 8669437, 5)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	l = Fn4536(m, l0, 8669273, 5)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	n = Fn4536(m, l0, 8669427, 5)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	o = Fn4536(m, l0, 8636250, 7)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	p = Fn4536(m, l0, 8487027, 6)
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
	F = Fn4695(m, c, 0)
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
	J = Fn4695(m, d, 0)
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
	O = Fn4695(m, e, 0)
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
	S = Fn4695(m, f, 0)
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
	W = Fn4695(m, g, 0)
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
	aa = Fn4695(m, h, 0)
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
	ae = Fn4695(m, i, 0)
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
	ai = Fn4695(m, j, 0)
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
	am = Fn4695(m, k, 0)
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
	aq = Fn4695(m, l, 0)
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
	au = Fn4695(m, n, 0)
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
	ay = Fn4695(m, o, 0)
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
	aC = Fn4695(m, p, 0)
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
func Fn3303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	H = Fn4707(m, i)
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
	q = Fn4466(m, g, I, l2, h+12)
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
	Fn4966(m, j)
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
	Fn4681(m, aD)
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
	aq = Fn4466(m, u, ap, l2, h+12)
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
	D = Fn3251(m, 0, ab)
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
	Fn4681(m, ag)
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
	o = Fn3254(m, S, T, 512)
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
	Fn4681(m, Y)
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
	Fn3305(m, v, l4)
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
func Fn3313(m *base.Module, l0 int32) {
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
	Fn4665(m, K)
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
	Fn4966(m, h)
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
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	av = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(av) <= uint32(n) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = n + 4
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
	Fn4665(m, s)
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
	Fn4681(m, c)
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
	Fn4665(m, A)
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
	Fn4966(m, g)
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
	Fn4681(m, d)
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
	Fn18598(m, g)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	m.StepsLeft = b - 1
	Fn4681(m, e)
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
	Fn18598(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
p:
	m.StepsLeft = b - 1
	Fn4600(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn3826(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3523(m, h, i, l1, l0)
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
	Fn4681(m, ao)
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
	Fn4681(m, s)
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
	A = Fn4707(m, i)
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
	Fn4966(m, e)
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
	Fn3304(m, c, p, q, B)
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
	ad = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn5010(m, k)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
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
	Fn4681(m, aY)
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
	Fn5010(m, i)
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
	aA = Fn18572(m, o+16, d+16, T)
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
func Fn3874(m *base.Module, l0 int32, l1 int32) int32 {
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
	az = Fn18572(m, o+16, d+16, R)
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
	Fn5010(m, i)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn3986(m *base.Module, l0 int32, l1 int32) int32 {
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
	aw = Fn4464(m, d, E, 0)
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
	Fn3317(m, c)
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
	Fn4681(m, aN)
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
	aY = *(*int32)(unsafe.Add(a, _consts[46]))
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(aY-w) < uint32(v) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = v + w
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
	k = Fn3254(m, ac, ad, 512)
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
	Fn4681(m, ai)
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
	Fn4505(m, B, 8626726, B)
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
	Fn4681(m, as)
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
	ay = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn4681(m, aE)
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
	Fn3292(m, d, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto z
n:
	aH = *(*int32)(unsafe.Add(a, _consts[48]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+q)))
	I = aI
	goto o
g:
	m.StepsLeft = b - 1
	Fn3293(m, c)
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
	aZ = Fn3260(m, v)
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
func Fn3994(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3251(m, 0, Z)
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
	ap = Fn4464(m, d, B, 0)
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
	Fn3317(m, c)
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
	Fn4681(m, aG)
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
	aV = *(*int32)(unsafe.Add(a, _consts[46]))
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(aV-v) < uint32(u) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = u + v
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
	Fn4681(m, ae)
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
	Fn4505(m, y, 8626726, y)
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
	Fn4681(m, al)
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
	ar = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn4681(m, ax)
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
	Fn3292(m, d, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto t
l:
	aA = *(*int32)(unsafe.Add(a, _consts[48]))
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
	Fn3293(m, c)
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
	aW = Fn3260(m, u)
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
func Fn4006(m *base.Module, l0 int32, l1 int32) int32 {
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
	aL = Fn4003(m, j, P, l0)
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
	Fn4681(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
h:
	aS = *(*int32)(unsafe.Add(a, _consts[45]))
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
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if aV != 1 {
		W = U
		goto i
	}
	X = U
t:
	m.StepsLeft = b - 1
	aX = Fn3328(m, l0, X)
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
	aj = Fn4001(m, e, h, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[45]))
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
	ap = Fn18572(m, o+16, i+16, F)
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
	aC = Fn4722(m, c)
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
	Fn4698(m, 18)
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
	aJ = Fn4002(m, j, P, l0)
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
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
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
func Fn4144(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4682(m, b+56)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4682(m, b+72)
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
	D = Fn4136(m, l0, l1)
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
	Fn4681(m, X)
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
	e = Fn4990(m)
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
	Fn4499(m, 8, 8703744, 0)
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
	Fn4681(m, ae)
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
func Fn4381(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4665(m, k)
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
	at = Fn3328(m, l0, J)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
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
	S = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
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
	Fn3309(m, f, c, 8, int32(uint32(ad)>>31))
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
	Fn4681(m, k)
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
func Fn4525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[50]))
	av = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[52]))
	ay = *(*int32)(unsafe.Add(a, _consts[53]))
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
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if aB == 1 {
		goto w
	}
	m.StepsLeft = b - 1
	aE = Fn5017(m, l1, 1, 24)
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
	aC = Fn5028(m, l1, 1, 24)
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
func Fn4598(m *base.Module, l0 int32) {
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
	Fn4966(m, W)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
g:
	ax = *(*int32)(unsafe.Add(b, _consts[55]))
	ay = *(*int32)(unsafe.Add(b, _consts[56]))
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
	Fn4966(m, g)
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
	Fn4966(m, f)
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
	Fn4966(m, e)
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
	Fn18598(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
t:
	m.StepsLeft = a - 1
	Fn18598(m, f)
	b = m.M
	a = m.StepsLeft
	goto f
p:
	m.StepsLeft = a - 1
	Fn18598(m, g)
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
	Fn18598(m, W)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, h, N, O, P, i, j, Q, l, R, x, S, e, T, U, V int32
	var W, c, y, z, X, f, Y, Z, aa, ab, d, n, ac, A, o, p int32
	var q, B, C, D, r, E, s, t, ad, ae, F, af, ag, ah, G, ai int32
	var k, aj, u, ak, al, v, am, w, H, an, I, ao, g, J, ap, aq int32
	var K, ar, as, at, au, av int32
	_, _ = ar, at
	L = m.G0
	h = L - 32
	m.G0 = h
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if N != 256 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if P != 64 {
		goto b
	}
	i = l2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if base.B2i32(uint32(j-512) < 4)|base.B2i32(j == 256) == 0 {
		goto m
	}
	if j == 256 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i = Q
	goto l
c:
	m.G0 = h + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn4850(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if R != 64 {
		goto b
	}
	x = l + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if S == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	V = Fn4707(m, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = y + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if X == 6 {
		goto o
	}
	m.StepsLeft = b - 1
	aa = Fn4707(m, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
g:
	if c == d {
		t = 1
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != ac {
		t = 0
		goto h
	}
	A = 16
	o = 0
	if n == o {
		s = o
		goto i
	}
	p = c + A
	q = d + A
	B = n
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C == D {
		goto q
	}
	s = C - D
i:
	t = base.B2i32(s == 0)
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	if t == 0 {
		goto b
	}
	k = 0
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if aj != 256 {
		g = k
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if ak != 64 {
		g = k
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if al != 6 {
		g = k
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if v == w {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)+12))
	an = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if H != an {
		g = k
		goto d
	}
	I = 16
	m.StepsLeft = b - 1
	ao = Fn18572(m, v+I, w+I, H)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(ao == 0)
d:
	J = g
s:
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ap = Fn4852(m, h+8, l1, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto t
	}
	m.StepsLeft = b - 1
	at = Fn4867(m, l0, 31, h+8, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
m:
	if j != 256 {
		goto b
	}
	goto e
n:
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		c = e
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	c = e
	goto f
a:
	m.StepsLeft = b
	return
o:
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Y&64 != 0 {
		d = f
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
	d = f
	goto g
q:
	r = 1
	E = B - r
	if E != 0 {
		p = p + r
		q = q + r
		B = E
		goto p
	}
	s = o
	goto i
r:
	J = 1
	goto s
t:
	K = 0
	m.StepsLeft = b - 1
	ar = Fn4859(m, l0, l1, K, K)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = Fn18585(m, l0)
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
	H = Fn18585(m, l0)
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
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn5365(m, l0, l1, D, base.B2i32(uint32(Z-3) < 2))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn18585(m, l0)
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
	Fn5365(m, l0, l1, d, 1)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5365(m, l0, l1, z, base.B2i32(uint32(W-3) < 2))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn18585(m, l0)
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
	Fn5365(m, l0, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	o = Fn18585(m, n)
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
	T = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	y = T + l0
	U = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	L = Fn18585(m, l0)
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
	r = Fn18585(m, i)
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
	R = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	S = Fn18579(m, R+l0, x)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	m.StepsLeft = b - 1
	N = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn18579(m, N+l0, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn18585(m, l0)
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
	Fn5365(m, l0, l1, c, 0)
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
	Fn5365(m, l0, l1, d, 0)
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
	ai = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = 43
	*(*uint16)(unsafe.Add(a, uint32(ai+l0))) = uint16(aj)
	goto a
p:
	m.StepsLeft = b - 1
	ag = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = 42
	*(*uint16)(unsafe.Add(a, uint32(ag+l0))) = uint16(ah)
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	ae = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	af = 63
	*(*uint16)(unsafe.Add(a, uint32(ae+l0))) = uint16(af)
	m.StepsLeft = b
	return
}
func Fn5591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn5559(m, l4)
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
	Fn5559(m, l3)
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
	L = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn5520(m, ai, 0, aj, 12, o+136)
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
	u = Fn5477(m, A)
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
	ap = Fn5564(m, u)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, _consts[60]))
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
	w = Fn5477(m, D)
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
	at = Fn5564(m, w)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, _consts[60]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[60]))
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
	an = *(*float64)(unsafe.Add(a, _consts[61]))
	e = an
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto y
	}
z:
	ao = *(*float64)(unsafe.Add(a, _consts[61]))
	e = ao
	goto f
y:
	R = *(*int32)(unsafe.Add(a, uint32(k)+132))
	S = *(*int32)(unsafe.Add(a, uint32(k)+128))
	m.StepsLeft = b - 1
	Fn5520(m, R, 0, S, 12, k+136)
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
	ar = *(*float64)(unsafe.Add(a, _consts[61]))
	p = ar
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto B
	}
C:
	as = *(*float64)(unsafe.Add(a, _consts[61]))
	p = as
	goto g
B:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+132))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+128))
	m.StepsLeft = b - 1
	Fn5520(m, Z, 0, aa, 12, n+136)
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
func Fn5611(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8665353
	m.StepsLeft = b - 1
	Fn5557(m, l0, 11, 8965463, e+16)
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
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 8465204
	m.StepsLeft = b - 1
	Fn5557(m, l0, 12, 8965463, e+32)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 8524777
	m.StepsLeft = b - 1
	Fn5557(m, l0, 23, 8965463, e)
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
	Fn5561(m, l0, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, aa, q)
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
	L = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn5520(m, O, 0, P, 12, o+136)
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
	U = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn5520(m, W, 0, X, 12, p+136)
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
func Fn5735(m *base.Module, l0 int32, l1 int32) {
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
	at = *(*int32)(unsafe.Add(b, _consts[59]))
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
	aL = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	m.T0[aL].(func(*base.Module, int32))(m, am)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	aN = *(*int32)(unsafe.Add(b, _consts[60]))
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
	Fn5520(m, ao, ap, aT, 18, 0)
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
	av = Fn5738(m, l0, l, 1)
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
	ax = Fn5738(m, l0, o, 1)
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
	aD = Fn5739(m, aC, u)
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
	Fn5723(m, l0, aF, 1040, 8966265, ab, ab)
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
	aH = *(*int32)(unsafe.Add(b, _consts[60]))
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
	aJ = *(*int32)(unsafe.Add(b, _consts[60]))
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
func Fn5839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn5159(m, 50)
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
	Y = *(*int32)(unsafe.Add(a, _consts[59]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2835
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 2836
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2837
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2838
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2839
	*(*int32)(unsafe.Add(a, uint32(b))) = 2840
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2841
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2842
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2843
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2844
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2847
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2848
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2849
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 2850
	u = 2851
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2852
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2853
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2854
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2855
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2856
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2857
	v = 2858
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 2859
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2860
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 2861
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	at = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 2979
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 2980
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
	y = 2983
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 2984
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
	T = Fn5058(m, l1)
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
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 2981
	ac = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 2982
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
	Fn5537(m, k)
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
	A = Fn5535(m)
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
	Fn5695(m, E)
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
	Fn5685(m, K)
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
	Fn5268(m, e, f)
	a = m.M
	c = m.StepsLeft
	goto g
B:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	Fn6065(m, am, l2)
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
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aV = Fn5867(m, c+44, ae, l2)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	af = 8635511
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = af
	ag = *(*int32)(unsafe.Add(b, uint32(c)+44))
	*(*int32)(unsafe.Add(b, uint32(c))) = ag
	m.StepsLeft = a - 1
	Fn5875(m, l0, l2, 3036, 2, ag, af, 0, 8985854, c)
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
	aY = *(*int32)(unsafe.Add(b, _consts[60]))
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
	a0 = Fn5891(m, l0, l1, g, c+36, c+40)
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
	a2 = Fn5975(m, l0, l2, g, ai)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn5971(m, l0, l2, -1, 8536283)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn5972(m, l0, l2, 0, 1073741824, 8911668)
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
	ax = 8775412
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
	Fn5882(m, l0, e)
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
	r = Fn5974(m, l0, l2, y, z)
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
	bi = Fn5976(m, l0, 17, bh, ai)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = bi
	m.StepsLeft = a - 1
	Fn5973(m, l0, l2, y, z)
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
	aG = 8566134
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
	aJ = 8775412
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
	bp = Fn5881(m, l0, d, 1)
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
	br = Fn5867(m, c+44, aN, l2)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aO = 8915374
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = aO
	aP = *(*int32)(unsafe.Add(b, uint32(c)+44))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aP
	m.StepsLeft = a - 1
	Fn5875(m, l0, u, 3033, 2, aP, aO, 0, 8985210, c+16)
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
	bu = *(*int32)(unsafe.Add(b, _consts[60]))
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
	aa = 8635511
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
	al = 8635511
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
	ao = 8719583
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
	ar = 8473341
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
	au = 8473331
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
	be = Fn5877(m, l0, i)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto d
A:
	Q = *(*int32)(unsafe.Add(b, uint32(i)+8))
	aC = 8719583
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
func Fn5998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5875(m, l0, D, 3069, 2, ai, p, p, 8986142, h)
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
	aO = Fn5120(m, aN)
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
	aB = Fn5122(m, bu, aA-1, ax)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	r = Fn5120(m, bw)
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
	bA = Fn5118(m, aC, f, 0, by, bz, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bC = Fn5121(m, aC, bA, r)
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
	bO = Fn5123(m, bN, r, f, aB)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	bR = Fn5124(m, bQ, r, e, aB)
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
	aT = Fn5143(m, i, j, k, z, af^C+base.I32_rotl(af, int32(24)), n+12)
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
	aj = Fn5123(m, aY, f, 0, l2)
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
	a3 = Fn5118(m, a0, aj, e, a1, a2, c)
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
	ba = Fn5118(m, a6, aj, e, a8, a9, F)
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
	bf = Fn5118(m, aq, f, 0, bd, be, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bh = Fn5121(m, aq, bf, e)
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
	bo = Fn5118(m, bk, f, 0, bm, bn, H)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	br = Fn5121(m, bq, bo, e)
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
	bI = Fn5118(m, aG, f, 0, bG, bH, J)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bK = Fn5121(m, aG, bI, r)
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
	bV = Fn5121(m, bU, f, e)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aK = 1
	goto A
}
func Fn6052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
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
	at = Fn5523(m, r, s, t, l0, l1, l2, l3, l4, U, W, l5, l6, l7, l8, V, l9, l10)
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
	Fn6049(m, l0)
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
	Fn5520(m, g, g, g, 1, g)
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
	Fn5520(m, A, B, Z, 1, l0+384)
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
	ab = Fn5523(m, d, d, d, d, l1, l2, l3, l4, d, d, l5, l6, l7, l8, d, l9, l10)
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
func Fn6168(m *base.Module, l0 int32, l1 int32) {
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
	Fn5544(m, f, R, g, i)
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
	d = Fn6060(m, l1, f+12)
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
	Y = Fn5083(m, d, 10633524)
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
	Z = Fn5083(m, b, 10633524)
	a = m.M
	c = m.StepsLeft
	if Z|base.B2i32(b == 12295)|(base.B2i32(uint32(b-19968) < 20902)|base.B2i32(uint32(b-12321) < 9)) != 0 {
		e = u
		goto a
	}
	m.StepsLeft = c - 1
	aa = Fn5083(m, b, 10634008)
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
	ag = Fn6060(m, l1, f+12)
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
	Fn6054(m, l1, 110, 8675293)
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
	Fn6049(m, l1)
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
	Fn5544(m, f, aj, al+(g-W), l)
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
	Fn6049(m, l1)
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
	ab = Fn5083(m, b, 10633932)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		e = n
		goto a
	}
	m.StepsLeft = c - 1
	ac = Fn5083(m, b, 10634072)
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
	Fn6054(m, l1, 110, 8675293)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn6640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, u, k, c, l, v, w, x, y, z, A, e, B, C, n int32
	var D, E, F, G, H, I, J, o, K, L, N, O, P, p, f, Q int32
	var R, g, S, T, q, U, r, h, s, V, i, W, X, Y, Z, t int32
	var aa, ab, ac, ad, ae, af int32
	_, _ = G, ab
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 0 {
		goto g
	}
h:
	if d != 0 {
		goto i
	}
j:
	c = 0
k:
	switch j {
	case 0:
		goto l
	case 1, 6:
		goto m
	case 2:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto d
	}
b:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn6638(m, 8896942)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto b
	}
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k != 0 {
		c = k
		goto k
	}
	goto j
m:
	m.StepsLeft = b - 1
	L = Fn6635(m, l0, -1, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto q
	}
	if c != 0 {
		goto r
	}
s:
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Q&2 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = p + R
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn11740(m, S, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < q {
		goto t
	}
u:
	if c != 0 {
		goto v
	}
e:
	if l2 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn11740(m, ad, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
o:
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	if c != 0 {
		goto w
	}
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(z+A)))
	if e < 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B <= e {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = C + e*20
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn6641(m, D+E, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	if c != 0 {
		goto y
	}
z:
	if l2 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn11740(m, I, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6642(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6641(m, l0, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
w:
	m.StepsLeft = b - 1
	x = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 2 {
		goto b
	}
	goto x
y:
	m.StepsLeft = b - 1
	G = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto z
q:
	if l2 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	O = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 2 {
		goto b
	}
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 20
	h = U + q*r - r
	s = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn6637(m, V, h, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if i != 0 {
		goto B
	}
C:
	t = s + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t < aa {
		h = h - 20
		s = t
		goto A
	}
	goto u
B:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	Fn6641(m, X+Y, i)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto C
v:
	m.StepsLeft = b - 1
	ab = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6641(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, j, g, f, c, p, k, e, h, q, r, s, i, t, u int32
	var v, w, l, x, n, y, z, A, B, C int32
	o = m.G0
	d = o - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = j & 4096
	if g != 0 {
		goto c
	}
	f = l0
d:
	if j&6 != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	A = m.T0[z].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6640(m, f, A, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0
	f = d + 12
	goto d
e:
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	k = p
h:
	if 0 < k {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn6249(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	goto f
g:
	k = -1
	goto h
i:
	e = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	if base.B2i32(c == h)|base.B2i32(e < h) != 0 {
		i = h
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if q <= e {
		i = 0
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+e<<2)))
	i = s
b:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = i
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6640(m, d+8, u, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = e + 1
	if c == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	n = x
m:
	if l < n {
		e = l
		goto k
	}
	goto j
a:
	m.StepsLeft = a
	return
l:
	n = -1
	goto m
}
func Fn7043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, L, N, y, z, h, A, i, l, O, p, P, c, B, Q, f int32
	var R, g, S, j, T, k, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, C, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, D, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, e, E, bn, F, q, bo, n int32
	var r, o, s, G, t, H, bp, bq, u, v, I, w, br, bs, x, bt int32
	var bu, J, K, bv int32
	d = 0
	m.StepsLeft = a - 1
	L = Fn8067(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(A)+132))
	l = *(*int32)(unsafe.Add(b, uint32(A)+128))
	if l3 != 0 {
		c = l3
		B = d
		goto c
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	p = Fn6427(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p != 0 {
		c = p
		B = p
		goto c
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
h:
	y = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	z = 0
	*(*int32)(unsafe.Add(b, uint32(y)+4)) = z
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = z
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = 0
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn6432(m, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn6434(m, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6434(m, c)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn6434(m, c)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn6434(m, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if k == 0 {
		e = d
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	if V != 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if ag != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	ax = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, aw, c)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	az = Fn6473(m, g, f, h)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	aB = Fn6468(m, f, f, g, h)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		e = d
		goto b
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	aE = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, aD, c)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	aG = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, g, c)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		e = d
		goto b
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	aJ = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, g, aI, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	aL = Fn6468(m, g, g, f, h)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		e = d
		goto b
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	aN = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	if aN != 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	aR = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, C, aQ, c)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		e = d
		goto b
	}
l:
	aT = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	aU = Fn6473(m, aT, f, h)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = 0
	aW = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	m.StepsLeft = a - 1
	aX = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, aW, c)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		e = d
		goto b
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	a0 = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, aZ, k, c)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	a2 = Fn6474(m, j, j, 2, h)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	a4 = Fn6473(m, f, j, h)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		e = d
		goto b
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	a7 = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a6, g, c)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		e = d
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	a9 = Fn6470(m, D, D, f, h)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	bb = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, k, c)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	bd = Fn6474(m, k, f, 3, h)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		e = d
		goto b
	}
	bf = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	bg = Fn6470(m, f, j, bf, h)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	bi = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, g, f, c)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		e = d
		goto b
	}
	bk = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	bl = Fn6470(m, bk, f, k, h)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = base.B2i32(bl != 0)
b:
	if c != 0 {
		goto m
	}
e:
	m.StepsLeft = a - 1
	Fn6431(m, B)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
i:
	W = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	X = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, W, c)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	Z = Fn6473(m, g, f, h)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	ab = Fn6468(m, f, f, g, h)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		e = d
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	ae = Fn6468(m, g, f, ad, h)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	e = d
	goto b
j:
	ah = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	ai = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, ah, c)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		e = d
		goto b
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	al = Fn6468(m, f, ak, g, h)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = d
		goto b
	}
	an = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	ao = Fn6470(m, j, an, g, h)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	aq = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, f, j, c)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	as = Fn6473(m, f, g, h)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	au = Fn6468(m, g, f, g, h)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto d
	}
	e = d
	goto b
k:
	m.StepsLeft = a - 1
	aO = Fn6501(m, f, C)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto l
	}
	e = d
	goto b
m:
	E = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if E != 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(b, uint32(c)+24))
	F = bn - 1
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = F
	q = *(*int32)(unsafe.Add(b, uint32(c)+32))
	bo = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(bo+F<<2)))
	if uint32(q) <= uint32(n) {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = q - n
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = r - o
	s = 1
	G = (r - s) & 15
	if o&s == 0 {
		u = o
		v = G
		goto g
	}
	t = 1
	H = o - t
	if r&15 != t {
		u = H
		v = G - t
		goto g
	}
	bp = *(*int32)(unsafe.Add(b, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(b, uint32(bp)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = bq
	u = H
	v = 15
g:
	if q == n+s {
		goto f
	}
	I = u
	w = v
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		goto p
	}
	x = w - 1
q:
	if x != 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(b, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(b, uint32(bt)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = bu
	J = 15
s:
	K = I - 2
	if K != 0 {
		I = K
		w = J
		goto o
	}
f:
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = n
	goto e
n:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = E - 1
	goto e
p:
	br = *(*int32)(unsafe.Add(b, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(b, uint32(br)+320))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = bs
	x = 15
	goto q
r:
	J = x - 1
	goto s
}
func Fn7271(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, ac, ad, hb, cT, hc, ae, u, cU, cV, cW, af, cX, cY, ag int32
	var ah, cZ, c0, ai, aj, c1, ak, al, c2, am, an, c3, c4, c5, c6, c7 int32
	var c8, c9, da, hd, ao, db, dc, ap, dd, aq, ar, de, as, at, df, au int32
	var av, dg, dh, aw, he, hf, di, hg, j, ax, ay, az, hh, dj, hi, aA int32
	var v, dk, dl, dm, aB, dn, do, aC, aD, dp, dq, aE, aF, dr, aG, aH int32
	var ds, aI, aJ, dt, du, dv, dw, dx, dy, dz, dA, hj, aK, dB, dC, aL int32
	var dD, aM, aN, dE, aO, aP, dF, aQ, aR, dG, dH, aS, hk, hl, dI, hm int32
	var o, p, aT, aU, aV, hn, dJ, ho, aW, w, dK, dL, dM, aX, dN, dO int32
	var aY, aZ, dP, dQ, a0, a1, dR, a2, a3, dS, a4, a5, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, hp, a6, d1, d2, a7, d3, a8, a9, d4, ba, bb, d5 int32
	var bc, bd, d6, d7, be, hq, hr, d8, hs, ht, k, hu, bf, d9, hv, d int32
	var ea, eb, hw, e, hx, ec, q, bg, bh, bi, hy, ed, hz, bj, x, ee int32
	var ef, eg, bk, eh, ei, bl, bm, ej, ek, bn, bo, el, bp, bq, em, br int32
	var bs, en, eo, ep, eq, er, es, et, eu, hA, bt, ev, ew, bu, ex, bv int32
	var bw, ey, bx, by, ez, bz, bA, eA, eB, c, eC, eD, hB, eE, hC, eF int32
	var hD, eG, hE, eH, hF, eI, hG, eJ, hH, eK, hI, eL, hJ, eM, hK, eN int32
	var hL, eO, hM, eP, hN, eQ, hO, eR, hP, eS, hQ, eT, hR, eU, hS, hT int32
	var eV, eW, bB, eX, f, l, hU, bC, bD, bE, hV, eY, hW, bF, y, eZ int32
	var e0, e1, bG, e2, e3, bH, bI, e4, e5, bJ, bK, e6, bL, bM, e7, bN int32
	var bO, e8, e9, fa, fb, fc, fd, fe, ff, hX, bP, fg, fh, bQ, fi, bR int32
	var bS, fj, bT, bU, fk, bV, bW, fl, fm, bX, hY, hZ, h0, h1, r, bY int32
	var bZ, b0, h2, fn, h3, b1, z, fo, fp, fq, b2, fr, fs, b3, b4, ft int32
	var fu, b5, b6, fv, b7, b8, fw, b9, ca, fx, fy, fz, fA, fB, fC, fD int32
	var fE, h4, cb, fF, fG, cc, fH, cd, ce, fI, cf, cg, fJ, ch, ci, fK int32
	var fL, A, B, cj, fM, fN, fO, h5, h6, ck, fP, fQ, h7, h8, h9, fR int32
	var fS, ia, ib, ic, fT, fU, id, cl, ie, fV, C, D, cm, ig, fW, cn int32
	var fX, co, ih, ii, ij, s, cp, cq, cr, ik, fY, il, cs, E, fZ, f0 int32
	var f1, ct, f2, f3, cu, cv, f4, f5, cw, cx, f6, cy, cz, f7, cA, cB int32
	var f8, f9, ga, gb, gc, gd, ge, gf, im, cC, gg, gh, cD, gi, cE, cF int32
	var gj, cG, cH, gk, cI, cJ, gl, gm, cK, in, io, ip, iq, g, cL, F int32
	var ir, is, gn, it, iu, iv, gp, iw, cM, gq, ix, iy, iz int32
	var gr, cN, cO, G, gs, gt, H, gu, gv, I, gw, gx, J, gy, gz, K int64
	var gA, gB, L, gC, gD, N, gE, gF, O, gG, gH, P, gI, gJ, Q, gK int64
	var gL, R, gM, gN, S, gO, gP, T, gQ, gR, U, gS, gT, V, gU, gV int64
	var W, gW, gX, X, gY, gZ, cP, g0, i, cQ, t, g1, g2, g3, Y, cR int64
	var g4, g5, g6, Z, g7, aa, g8, g9, ab, ha, cS, iA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ
	_, _, _ = hR, hS, hT
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = ac - 1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if hb&4 != 0 {
		goto r
	}
	if ac == 0 {
		goto s
	}
	hd = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(hd+ad<<2)))
	db = 0
	dc = 16
	ap = int32(uint32(ao) >> (uint(dc) % 32))
	if ap != 0 {
		goto t
	}
	dd = db
u:
	if ap != 0 {
		goto v
	}
	aq = ao
w:
	ar = int32(uint32(aq) >> 8)
	if ar != 0 {
		goto x
	}
	de = 0
y:
	if ar != 0 {
		goto z
	}
	as = aq
A:
	at = int32(uint32(as) >> 4)
	if at != 0 {
		goto B
	}
	df = 0
C:
	if at != 0 {
		goto D
	}
	au = as
E:
	av = int32(uint32(au) >> 2)
	if av != 0 {
		goto F
	}
	dg = 0
G:
	if av != 0 {
		goto H
	}
	dh = au
I:
	aw = ad<<5 | base.B2i32(ao != db) | dd | de | df | dg + base.B2i32(1 < uint32(dh))
f:
	if 10001 <= aw {
		goto J
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto g
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = ay - 1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if hh&4 != 0 {
		goto K
	}
	if ay == 0 {
		goto L
	}
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = *(*int32)(unsafe.Add(a, uint32(hj+az<<2)))
	dB = 0
	dC = 16
	aL = int32(uint32(aK) >> (uint(dC) % 32))
	if aL != 0 {
		goto M
	}
	dD = dB
N:
	if aL != 0 {
		goto O
	}
	aM = aK
P:
	aN = int32(uint32(aM) >> 8)
	if aN != 0 {
		goto Q
	}
	dE = 0
R:
	if aN != 0 {
		goto S
	}
	aO = aM
T:
	aP = int32(uint32(aO) >> 4)
	if aP != 0 {
		goto U
	}
	dF = 0
V:
	if aP != 0 {
		goto W
	}
	aQ = aO
X:
	aR = int32(uint32(aQ) >> 2)
	if aR != 0 {
		goto Y
	}
	dG = 0
Z:
	if aR != 0 {
		goto aa
	}
	dH = aQ
ab:
	aS = az<<5 | base.B2i32(aK != dB) | dD | dE | dF | dG + base.B2i32(1 < uint32(dH))
h:
	if aS < 10001 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8402572)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dI = 0
	m.StepsLeft = b - 1
	Fn11734(m, 5, 130, dI, dI)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
r:
	cT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < cT {
		goto ac
	}
	c9 = h
ad:
	if ac != 0 {
		goto ae
	}
	da = 0
af:
	aw = da
	goto f
ac:
	hc = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = hc
	u = ad
	cU = h
	cV = cT
	cW = h
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto ah
	}
	af = -1
ai:
	cX = 0
	cY = 16
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	ah = int32(uint32(ag) >> (uint(cY) % 32))
	if ah != 0 {
		goto aj
	}
	cZ = cX
ak:
	c0 = 0
	if ah != 0 {
		goto al
	}
	ai = ag
am:
	aj = int32(uint32(ai) >> 8)
	if aj != 0 {
		goto an
	}
	c1 = c0
ao:
	if aj != 0 {
		goto ap
	}
	ak = ai
aq:
	al = int32(uint32(ak) >> 4)
	if al != 0 {
		goto ar
	}
	c2 = 0
as:
	if al != 0 {
		goto at
	}
	am = ak
au:
	an = int32(uint32(am) >> 2)
	if an != 0 {
		goto av
	}
	c3 = 0
aw:
	if an != 0 {
		goto ax
	}
	c4 = am
ay:
	if u != 0 {
		goto az
	}
	c5 = cZ | base.B2i32(ag != c0) | c1 | c2 | c3 + base.B2i32(1 < uint32(c4))
aA:
	c6 = (af^-1)&32 + cU + c5
	c7 = 1
	c8 = cV - c7
	if c8 != 0 {
		ae = ae + 4
		u = u - c7
		cU = c6
		cV = c8
		cW = af
		goto ag
	}
	c9 = c6
	goto ad
ah:
	af = cW
	goto ai
aj:
	cZ = cY
	goto ak
al:
	ai = ah
	goto am
an:
	c1 = 8
	goto ao
ap:
	ak = aj
	goto aq
ar:
	c2 = 4
	goto as
at:
	am = al
	goto au
av:
	c3 = 2
	goto aw
ax:
	c4 = an
	goto ay
az:
	c5 = cX
	goto aA
ae:
	da = c9
	goto af
s:
	aw = 0
	goto f
t:
	dd = dc
	goto u
v:
	aq = ap
	goto w
x:
	de = 8
	goto y
z:
	as = ar
	goto A
B:
	df = 4
	goto C
D:
	au = at
	goto E
F:
	dg = 2
	goto G
H:
	dh = av
	goto I
J:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8402572)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	di = 0
	m.StepsLeft = b - 1
	Fn11734(m, 5, 103, di, di)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
g:
	o = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = aU - 1
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if hn&4 != 0 {
		goto aB
	}
	if aU == 0 {
		goto aC
	}
	hp = *(*int32)(unsafe.Add(a, uint32(p)))
	a6 = *(*int32)(unsafe.Add(a, uint32(hp+aV<<2)))
	d1 = 0
	d2 = 16
	a7 = int32(uint32(a6) >> (uint(d2) % 32))
	if a7 != 0 {
		goto aD
	}
	d3 = d1
aE:
	if a7 != 0 {
		goto aF
	}
	a8 = a6
aG:
	a9 = int32(uint32(a8) >> 8)
	if a9 != 0 {
		goto aH
	}
	d4 = 0
aI:
	if a9 != 0 {
		goto aJ
	}
	ba = a8
aK:
	bb = int32(uint32(ba) >> 4)
	if bb != 0 {
		goto aL
	}
	d5 = 0
aM:
	if bb != 0 {
		goto aN
	}
	bc = ba
aO:
	bd = int32(uint32(bc) >> 2)
	if bd != 0 {
		goto aP
	}
	d6 = 0
aQ:
	if bd != 0 {
		goto aR
	}
	d7 = bc
aS:
	be = aV<<5 | base.B2i32(a6 != d1) | d3 | d4 | d5 | d6 + base.B2i32(1 < uint32(d7))
i:
	if be <= 511 {
		goto aT
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	k = Fn6427(m, ht)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if k == 0 {
		cL = h
		F = h
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bf == 0 {
		goto aU
	}
	d = bf
aV:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ea != 0 {
		e = ea
		goto k
	}
	m.StepsLeft = b - 1
	eb = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if eb != 0 {
		e = eb
		goto k
	}
	g = 0
b:
	cL = d
	F = g
j:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8402572)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	gn = 0
	m.StepsLeft = b - 1
	Fn11734(m, 5, 524291, gn, gn)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if iu != F {
		goto aW
	}
aX:
	cM = cL
	gq = h
aY:
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ix != cM {
		goto aZ
	}
l:
	m.StepsLeft = b - 1
	Fn6431(m, k)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	m.StepsLeft = b
	return gq
K:
	dj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < dj {
		goto a0
	}
	dz = ax
a1:
	if ay != 0 {
		goto a2
	}
	dA = 0
a3:
	aS = dA
	goto h
a0:
	hi = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = hi
	v = az
	dk = ax
	dl = dj
	dm = ax
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto a5
	}
	aB = -1
a6:
	dn = 0
	do = 16
	aC = *(*int32)(unsafe.Add(a, uint32(aA)))
	aD = int32(uint32(aC) >> (uint(do) % 32))
	if aD != 0 {
		goto a7
	}
	dp = dn
a8:
	dq = 0
	if aD != 0 {
		goto a9
	}
	aE = aC
ba:
	aF = int32(uint32(aE) >> 8)
	if aF != 0 {
		goto bb
	}
	dr = dq
bc:
	if aF != 0 {
		goto bd
	}
	aG = aE
be:
	aH = int32(uint32(aG) >> 4)
	if aH != 0 {
		goto bf
	}
	ds = 0
bg:
	if aH != 0 {
		goto bh
	}
	aI = aG
bi:
	aJ = int32(uint32(aI) >> 2)
	if aJ != 0 {
		goto bj
	}
	dt = 0
bk:
	if aJ != 0 {
		goto bl
	}
	du = aI
bm:
	if v != 0 {
		goto bn
	}
	dv = dp | base.B2i32(aC != dq) | dr | ds | dt + base.B2i32(1 < uint32(du))
bo:
	dw = (aB^-1)&32 + dk + dv
	dx = 1
	dy = dl - dx
	if dy != 0 {
		aA = aA + 4
		v = v - dx
		dk = dw
		dl = dy
		dm = aB
		goto a4
	}
	dz = dw
	goto a1
a5:
	aB = dm
	goto a6
a7:
	dp = do
	goto a8
a9:
	aE = aD
	goto ba
bb:
	dr = 8
	goto bc
bd:
	aG = aF
	goto be
bf:
	ds = 4
	goto bg
bh:
	aI = aH
	goto bi
bj:
	dt = 2
	goto bk
bl:
	du = aJ
	goto bm
bn:
	dv = dn
	goto bo
a2:
	dA = dz
	goto a3
L:
	aS = 0
	goto h
M:
	dD = dC
	goto N
O:
	aM = aL
	goto P
Q:
	dE = 8
	goto R
S:
	aO = aN
	goto T
U:
	dF = 4
	goto V
W:
	aQ = aP
	goto X
Y:
	dG = 2
	goto Z
aa:
	dH = aR
	goto ab
aB:
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < dJ {
		goto bp
	}
	dZ = aT
bq:
	if aU != 0 {
		goto br
	}
	d0 = 0
bs:
	be = d0
	goto i
bp:
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = ho
	w = aV
	dK = aT
	dL = dJ
	dM = aT
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto bu
	}
	aX = -1
bv:
	dN = 0
	dO = 16
	aY = *(*int32)(unsafe.Add(a, uint32(aW)))
	aZ = int32(uint32(aY) >> (uint(dO) % 32))
	if aZ != 0 {
		goto bw
	}
	dP = dN
bx:
	dQ = 0
	if aZ != 0 {
		goto by
	}
	a0 = aY
bz:
	a1 = int32(uint32(a0) >> 8)
	if a1 != 0 {
		goto bA
	}
	dR = dQ
bB:
	if a1 != 0 {
		goto bC
	}
	a2 = a0
bD:
	a3 = int32(uint32(a2) >> 4)
	if a3 != 0 {
		goto bE
	}
	dS = 0
bF:
	if a3 != 0 {
		goto bG
	}
	a4 = a2
bH:
	a5 = int32(uint32(a4) >> 2)
	if a5 != 0 {
		goto bI
	}
	dT = 0
bJ:
	if a5 != 0 {
		goto bK
	}
	dU = a4
bL:
	if w != 0 {
		goto bM
	}
	dV = dP | base.B2i32(aY != dQ) | dR | dS | dT + base.B2i32(1 < uint32(dU))
bN:
	dW = (aX^-1)&32 + dK + dV
	dX = 1
	dY = dL - dX
	if dY != 0 {
		aW = aW + 4
		w = w - dX
		dK = dW
		dL = dY
		dM = aX
		goto bt
	}
	dZ = dW
	goto bq
bu:
	aX = dM
	goto bv
bw:
	dP = dO
	goto bx
by:
	a0 = aZ
	goto bz
bA:
	dR = 8
	goto bB
bC:
	a2 = a1
	goto bD
bE:
	dS = 4
	goto bF
bG:
	a4 = a3
	goto bH
bI:
	dT = 2
	goto bJ
bK:
	dU = a5
	goto bL
bM:
	dV = dN
	goto bN
br:
	d0 = dZ
	goto bs
aC:
	be = 0
	goto i
aD:
	d3 = d2
	goto aE
aF:
	a8 = a7
	goto aG
aH:
	d4 = 8
	goto aI
aJ:
	ba = a9
	goto aK
aL:
	d5 = 4
	goto aM
aN:
	bc = bb
	goto aO
aP:
	d6 = 2
	goto aQ
aR:
	d7 = bd
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8402572)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	d8 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 5, 126, d8, d8)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
bO:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	gp = 1
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = iw + gp
	cM = d
	gq = gp
	goto aY
aU:
	m.StepsLeft = b - 1
	d9 = Fn6253(m, 9)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if d9 == 0 {
		cL = h
		F = h
		goto j
	}
	d = d9
	goto aV
k:
	if bf != 0 {
		goto d
	}
	if l0 == 0 {
		goto bP
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ec = hx
bQ:
	if ec != 0 {
		goto bR
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h1 == 0 {
		goto bS
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	ii = Fn7263(m, ih, o, 1, 0)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	if ii == 0 {
		g = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cp = 0
	cq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cr = cq - 1
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ik&4 != 0 {
		goto bT
	}
	if cq == 0 {
		goto bU
	}
	im = *(*int32)(unsafe.Add(a, uint32(s)))
	cC = *(*int32)(unsafe.Add(a, uint32(im+cr<<2)))
	gg = 0
	gh = 16
	cD = int32(uint32(cC) >> (uint(gh) % 32))
	if cD != 0 {
		goto bV
	}
	gi = gg
bW:
	if cD != 0 {
		goto bX
	}
	cE = cC
bY:
	cF = int32(uint32(cE) >> 8)
	if cF != 0 {
		goto bZ
	}
	gj = 0
b0:
	if cF != 0 {
		goto b1
	}
	cG = cE
b2:
	cH = int32(uint32(cG) >> 4)
	if cH != 0 {
		goto b3
	}
	gk = 0
b4:
	if cH != 0 {
		goto b5
	}
	cI = cG
b6:
	cJ = int32(uint32(cI) >> 2)
	if cJ != 0 {
		goto b7
	}
	gl = 0
b8:
	if cJ != 0 {
		goto b9
	}
	gm = cI
ca:
	cK = cr<<5 | base.B2i32(cC != gg) | gi | gj | gk | gl + base.B2i32(1 < uint32(gm))
m:
	m.StepsLeft = b - 1
	in = Fn7255(m, k, o, cK, 80, d)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if in == 0 {
		g = e
		goto b
	}
d:
	m.StepsLeft = b - 1
	ip = Fn7268(m, k, l0, d, e)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip != 0 {
		goto bO
	}
	g = e
	goto b
bP:
	ec = 0
	goto bQ
bR:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = bh - 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if hy&4 != 0 {
		goto cb
	}
	if bh == 0 {
		goto cc
	}
	hA = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = *(*int32)(unsafe.Add(a, uint32(hA+bi<<2)))
	ev = 0
	ew = 16
	bu = int32(uint32(bt) >> (uint(ew) % 32))
	if bu != 0 {
		goto cd
	}
	ex = ev
ce:
	if bu != 0 {
		goto cf
	}
	bv = bt
cg:
	bw = int32(uint32(bv) >> 8)
	if bw != 0 {
		goto ch
	}
	ey = 0
ci:
	if bw != 0 {
		goto cj
	}
	bx = bv
ck:
	by = int32(uint32(bx) >> 4)
	if by != 0 {
		goto cl
	}
	ez = 0
cm:
	if by != 0 {
		goto cn
	}
	bz = bx
co:
	bA = int32(uint32(bz) >> 2)
	if bA != 0 {
		goto cp
	}
	eA = 0
cq:
	if bA != 0 {
		goto cr
	}
	eB = bz
cs:
	c = bi<<5 | base.B2i32(bt != ev) | ex | ey | ez | eA + base.B2i32(1 < uint32(eB))
n:
	if c <= 6143 {
		goto ct
	}
	if c <= 8191 {
		goto cu
	}
	if c == 8192 {
		goto cv
	}
	if c != 15360 {
		goto e
	}
	f = 256
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		g = e
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = bD - 1
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if hV&4 != 0 {
		goto cw
	}
	if bD == 0 {
		goto cx
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l)))
	bP = *(*int32)(unsafe.Add(a, uint32(hX+bE<<2)))
	fg = 0
	fh = 16
	bQ = int32(uint32(bP) >> (uint(fh) % 32))
	if bQ != 0 {
		goto cy
	}
	fi = fg
cz:
	if bQ != 0 {
		goto cA
	}
	bR = bP
cB:
	bS = int32(uint32(bR) >> 8)
	if bS != 0 {
		goto cC
	}
	fj = 0
cD:
	if bS != 0 {
		goto cE
	}
	bT = bR
cF:
	bU = int32(uint32(bT) >> 4)
	if bU != 0 {
		goto cG
	}
	fk = 0
cH:
	if bU != 0 {
		goto cI
	}
	bV = bT
cJ:
	bW = int32(uint32(bV) >> 2)
	if bW != 0 {
		goto cK
	}
	fl = 0
cL:
	if bW != 0 {
		goto cM
	}
	fm = bV
cN:
	bX = bE<<5 | base.B2i32(bP != fg) | fi | fj | fk | fl + base.B2i32(1 < uint32(fm))
o:
	if bX < hU {
		g = e
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	hZ = Fn7255(m, k, o, hY, f, d)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if hZ != 0 {
		goto d
	}
	g = e
	goto b
cb:
	ed = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < ed {
		goto cO
	}
	et = bg
cP:
	if bh != 0 {
		goto cQ
	}
	eu = 0
cR:
	c = eu
	goto n
cO:
	hz = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = hz
	x = bi
	ee = bg
	ef = ed
	eg = bg
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto cT
	}
	bk = -1
cU:
	eh = 0
	ei = 16
	bl = *(*int32)(unsafe.Add(a, uint32(bj)))
	bm = int32(uint32(bl) >> (uint(ei) % 32))
	if bm != 0 {
		goto cV
	}
	ej = eh
cW:
	ek = 0
	if bm != 0 {
		goto cX
	}
	bn = bl
cY:
	bo = int32(uint32(bn) >> 8)
	if bo != 0 {
		goto cZ
	}
	el = ek
c0:
	if bo != 0 {
		goto c1
	}
	bp = bn
c2:
	bq = int32(uint32(bp) >> 4)
	if bq != 0 {
		goto c3
	}
	em = 0
c4:
	if bq != 0 {
		goto c5
	}
	br = bp
c6:
	bs = int32(uint32(br) >> 2)
	if bs != 0 {
		goto c7
	}
	en = 0
c8:
	if bs != 0 {
		goto c9
	}
	eo = br
da:
	if x != 0 {
		goto db
	}
	ep = ej | base.B2i32(bl != ek) | el | em | en + base.B2i32(1 < uint32(eo))
dc:
	eq = (bk^-1)&32 + ee + ep
	er = 1
	es = ef - er
	if es != 0 {
		bj = bj + 4
		x = x - er
		ee = eq
		ef = es
		eg = bk
		goto cS
	}
	et = eq
	goto cP
cT:
	bk = eg
	goto cU
cV:
	ej = ei
	goto cW
cX:
	bn = bm
	goto cY
cZ:
	el = 8
	goto c0
c1:
	bp = bo
	goto c2
c3:
	em = 4
	goto c4
c5:
	br = bq
	goto c6
c7:
	en = 2
	goto c8
c9:
	eo = bs
	goto da
db:
	ep = eh
	goto dc
cQ:
	eu = et
	goto cR
cc:
	c = 0
	goto n
cd:
	ex = ew
	goto ce
cf:
	bv = bu
	goto cg
ch:
	ey = 8
	goto ci
cj:
	bx = bw
	goto ck
cl:
	ez = 4
	goto cm
cn:
	bz = by
	goto co
cp:
	eA = 2
	goto cq
cr:
	eB = bA
	goto cs
e:
	if 687736 < c {
		goto dd
	}
	if c < 8 {
		goto de
	}
	gr = base.I64_extend_i32_u(c) * 181704
	cN = gr
	eC = 0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = eC + 262144
	cO = int64(uint64(cN) >> 1)
	if 1048575 < uint64(cN) {
		cN = cO
		eC = eD
		goto df
	}
	G = cO * cO
	hB = base.B2i32(137438953471 < uint64(G))
	if 137438953471 < uint64(G) {
		goto dg
	}
	eE = 0
dh:
	if 137438953471 < uint64(G) {
		goto di
	}
	gs = 18
dj:
	gt = int64(uint64(G) >> (uint(gs) % 64))
	H = gt * gt
	hC = base.B2i32(137438953471 < uint64(H))
	if 137438953471 < uint64(H) {
		goto dk
	}
	eF = 0
dl:
	if 137438953471 < uint64(H) {
		goto dm
	}
	gu = 18
dn:
	gv = int64(uint64(H) >> (uint(gu) % 64))
	I = gv * gv
	hD = base.B2i32(137438953471 < uint64(I))
	if 137438953471 < uint64(I) {
		goto do
	}
	eG = 0
dp:
	if 137438953471 < uint64(I) {
		goto dq
	}
	gw = 18
dr:
	gx = int64(uint64(I) >> (uint(gw) % 64))
	J = gx * gx
	hE = base.B2i32(137438953471 < uint64(J))
	if 137438953471 < uint64(J) {
		goto ds
	}
	eH = 0
dt:
	if 137438953471 < uint64(J) {
		goto du
	}
	gy = 18
dv:
	gz = int64(uint64(J) >> (uint(gy) % 64))
	K = gz * gz
	hF = base.B2i32(137438953471 < uint64(K))
	if 137438953471 < uint64(K) {
		goto dw
	}
	eI = 0
dx:
	if 137438953471 < uint64(K) {
		goto dy
	}
	gA = 18
dz:
	gB = int64(uint64(K) >> (uint(gA) % 64))
	L = gB * gB
	hG = base.B2i32(137438953471 < uint64(L))
	if 137438953471 < uint64(L) {
		goto dA
	}
	eJ = 0
dB:
	if 137438953471 < uint64(L) {
		goto dC
	}
	gC = 18
dD:
	gD = int64(uint64(L) >> (uint(gC) % 64))
	N = gD * gD
	hH = base.B2i32(137438953471 < uint64(N))
	if 137438953471 < uint64(N) {
		goto dE
	}
	eK = 0
dF:
	if 137438953471 < uint64(N) {
		goto dG
	}
	gE = 18
dH:
	gF = int64(uint64(N) >> (uint(gE) % 64))
	O = gF * gF
	hI = base.B2i32(137438953471 < uint64(O))
	if 137438953471 < uint64(O) {
		goto dI
	}
	eL = 0
dJ:
	if 137438953471 < uint64(O) {
		goto dK
	}
	gG = 18
dL:
	gH = int64(uint64(O) >> (uint(gG) % 64))
	P = gH * gH
	hJ = base.B2i32(137438953471 < uint64(P))
	if 137438953471 < uint64(P) {
		goto dM
	}
	eM = 0
dN:
	if 137438953471 < uint64(P) {
		goto dO
	}
	gI = 18
dP:
	gJ = int64(uint64(P) >> (uint(gI) % 64))
	Q = gJ * gJ
	hK = base.B2i32(137438953471 < uint64(Q))
	if 137438953471 < uint64(Q) {
		goto dQ
	}
	eN = 0
dR:
	if 137438953471 < uint64(Q) {
		goto dS
	}
	gK = 18
dT:
	gL = int64(uint64(Q) >> (uint(gK) % 64))
	R = gL * gL
	hL = base.B2i32(137438953471 < uint64(R))
	if 137438953471 < uint64(R) {
		goto dU
	}
	eO = 0
dV:
	if 137438953471 < uint64(R) {
		goto dW
	}
	gM = 18
dX:
	gN = int64(uint64(R) >> (uint(gM) % 64))
	S = gN * gN
	hM = base.B2i32(137438953471 < uint64(S))
	if 137438953471 < uint64(S) {
		goto dY
	}
	eP = 0
dZ:
	if 137438953471 < uint64(S) {
		goto d0
	}
	gO = 18
d1:
	gP = int64(uint64(S) >> (uint(gO) % 64))
	T = gP * gP
	hN = base.B2i32(137438953471 < uint64(T))
	if 137438953471 < uint64(T) {
		goto d2
	}
	eQ = 0
d3:
	if 137438953471 < uint64(T) {
		goto d4
	}
	gQ = 18
d5:
	gR = int64(uint64(T) >> (uint(gQ) % 64))
	U = gR * gR
	hO = base.B2i32(137438953471 < uint64(U))
	if 137438953471 < uint64(U) {
		goto d6
	}
	eR = 0
d7:
	if 137438953471 < uint64(U) {
		goto d8
	}
	gS = 18
d9:
	gT = int64(uint64(U) >> (uint(gS) % 64))
	V = gT * gT
	hP = base.B2i32(137438953471 < uint64(V))
	if 137438953471 < uint64(V) {
		goto ea
	}
	eS = 0
eb:
	if 137438953471 < uint64(V) {
		goto ec
	}
	gU = 18
ed:
	gV = int64(uint64(V) >> (uint(gU) % 64))
	W = gV * gV
	hQ = base.B2i32(137438953471 < uint64(W))
	if 137438953471 < uint64(W) {
		goto ee
	}
	eT = 0
ef:
	if 137438953471 < uint64(W) {
		goto eg
	}
	gW = 18
eh:
	gX = int64(uint64(W) >> (uint(gW) % 64))
	X = gX * gX
	hR = base.B2i32(137438953471 < uint64(X))
	if 137438953471 < uint64(X) {
		goto ei
	}
	eU = 0
ej:
	if 137438953471 < uint64(X) {
		goto ek
	}
	gY = 18
el:
	gZ = int64(uint64(X) >> (uint(gY) % 64))
	cP = 18
	g0 = base.I64_div_u_s(base.I64_extend_i32_u(eD|(eE|eF|eG|eH|eI|eJ)+eK+eL+eM+eN+eO+eP+eQ+eR+eS+eT+eU+base.B2i32(137438953471 < uint64(gZ*gZ)))<<(uint(cP)%64), int64(378193))
	i = 63
	cQ = 0
	t = int64(uint64(int64(uint64(g0*gr)>>(uint(cP)%64))*g0) >> (uint(cP) % 64))
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = 1
	g2 = cQ << (uint(g1) % 64)
	g3 = g2 | g1
	Y = cQ * g3 * 6
	hS = base.B2i32(uint64(Y) < uint64(int64(uint64(t)>>(uint(i)%64))))
	if uint64(Y) < uint64(int64(uint64(t)>>(uint(i)%64))) {
		goto en
	}
	cR = g2
eo:
	g4 = 1
	g5 = cR << (uint(g4) % 64)
	g6 = g5 | g4
	Z = cR * g6 * 6
	g7 = -1
	aa = i - 3
	g8 = 0
	if uint64(Y) < uint64(int64(uint64(t)>>(uint(i)%64))) {
		goto ep
	}
	g9 = g8
eq:
	ab = g9 + t
	hT = base.B2i32(uint64(Z) < uint64(int64(uint64(ab)>>(uint(aa)%64))))
	if uint64(Z) < uint64(int64(uint64(ab)>>(uint(aa)%64))) {
		goto er
	}
	ha = g8
es:
	if uint64(Z) < uint64(int64(uint64(ab)>>(uint(aa)%64))) {
		goto et
	}
	cS = g5
eu:
	if 5 < i {
		i = i - 6
		cQ = cS
		t = ha + ab
		goto em
	}
	iA = base.I64_div_u_s(int64(uint64(cS*2064801792)>>18)-1229455, int64(181704))
	eV = (base.I32_wrap_i64(iA) + 4) & 65528
	if uint32(c) < 15361 {
		goto ev
	}
	eW = 1200
ew:
	if uint32(c) < 7681 {
		goto ex
	}
	bB = eW
ey:
	if uint32(eV) < uint32(bB) {
		goto ez
	}
	eX = bB
eA:
	f = eX
	goto c
cv:
	f = 200
	goto c
eB:
	f = 176
	goto c
eC:
	f = 128
	goto c
ct:
	if c == 2048 {
		goto eD
	}
	if c == 3072 {
		goto eC
	}
	if c != 4096 {
		goto e
	}
	f = 152
	goto c
eD:
	f = 112
	goto c
cu:
	if c == 6144 {
		goto eB
	}
	if c != 7680 {
		goto e
	}
	f = 192
	goto c
dd:
	f = 1200
	goto c
de:
	f = 0
	goto c
dg:
	eE = 131072
	goto dh
di:
	gs = 19
	goto dj
dk:
	eF = 65536
	goto dl
dm:
	gu = 19
	goto dn
do:
	eG = 32768
	goto dp
dq:
	gw = 19
	goto dr
ds:
	eH = 16384
	goto dt
du:
	gy = 19
	goto dv
dw:
	eI = 8192
	goto dx
dy:
	gA = 19
	goto dz
dA:
	eJ = 4096
	goto dB
dC:
	gC = 19
	goto dD
dE:
	eK = 2048
	goto dF
dG:
	gE = 19
	goto dH
dI:
	eL = 1024
	goto dJ
dK:
	gG = 19
	goto dL
dM:
	eM = 512
	goto dN
dO:
	gI = 19
	goto dP
dQ:
	eN = 256
	goto dR
dS:
	gK = 19
	goto dT
dU:
	eO = 128
	goto dV
dW:
	gM = 19
	goto dX
dY:
	eP = 64
	goto dZ
d0:
	gO = 19
	goto d1
d2:
	eQ = 32
	goto d3
d4:
	gQ = 19
	goto d5
d6:
	eR = 16
	goto d7
d8:
	gS = 19
	goto d9
ea:
	eS = 8
	goto eb
ec:
	gU = 19
	goto ed
ee:
	eT = 4
	goto ef
eg:
	gW = 19
	goto eh
ei:
	eU = 2
	goto ej
ek:
	gY = 19
	goto el
en:
	cR = g3
	goto eo
ep:
	g9 = (Y ^ g7) << (uint(i) % 64)
	goto eq
er:
	ha = (Z ^ g7) << (uint(aa) % 64)
	goto es
et:
	cS = g6
	goto eu
ev:
	eW = 256
	goto ew
ex:
	bB = 192
	goto ey
ez:
	eX = eV
	goto eA
cw:
	eY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < eY {
		goto eE
	}
	fe = bC
eF:
	if bD != 0 {
		goto eG
	}
	ff = 0
eH:
	bX = ff
	goto o
eE:
	hW = *(*int32)(unsafe.Add(a, uint32(l)))
	bF = hW
	y = bE
	eZ = bC
	e0 = eY
	e1 = bC
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != 0 {
		goto eJ
	}
	bG = -1
eK:
	e2 = 0
	e3 = 16
	bH = *(*int32)(unsafe.Add(a, uint32(bF)))
	bI = int32(uint32(bH) >> (uint(e3) % 32))
	if bI != 0 {
		goto eL
	}
	e4 = e2
eM:
	e5 = 0
	if bI != 0 {
		goto eN
	}
	bJ = bH
eO:
	bK = int32(uint32(bJ) >> 8)
	if bK != 0 {
		goto eP
	}
	e6 = e5
eQ:
	if bK != 0 {
		goto eR
	}
	bL = bJ
eS:
	bM = int32(uint32(bL) >> 4)
	if bM != 0 {
		goto eT
	}
	e7 = 0
eU:
	if bM != 0 {
		goto eV
	}
	bN = bL
eW:
	bO = int32(uint32(bN) >> 2)
	if bO != 0 {
		goto eX
	}
	e8 = 0
eY:
	if bO != 0 {
		goto eZ
	}
	e9 = bN
e0:
	if y != 0 {
		goto e1
	}
	fa = e4 | base.B2i32(bH != e5) | e6 | e7 | e8 + base.B2i32(1 < uint32(e9))
e2:
	fb = (bG^-1)&32 + eZ + fa
	fc = 1
	fd = e0 - fc
	if fd != 0 {
		bF = bF + 4
		y = y - fc
		eZ = fb
		e0 = fd
		e1 = bG
		goto eI
	}
	fe = fb
	goto eF
eJ:
	bG = e1
	goto eK
eL:
	e4 = e3
	goto eM
eN:
	bJ = bI
	goto eO
eP:
	e6 = 8
	goto eQ
eR:
	bL = bK
	goto eS
eT:
	e7 = 4
	goto eU
eV:
	bN = bM
	goto eW
eX:
	e8 = 2
	goto eY
eZ:
	e9 = bO
	goto e0
e1:
	fa = e2
	goto e2
eG:
	ff = fe
	goto eH
cx:
	bX = 0
	goto o
cy:
	fi = fh
	goto cz
cA:
	bR = bQ
	goto cB
cC:
	fj = 8
	goto cD
cE:
	bT = bS
	goto cF
cG:
	fk = 4
	goto cH
cI:
	bV = bU
	goto cJ
cK:
	fl = 2
	goto cL
cM:
	fm = bW
	goto cN
bS:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b0 = bZ - 1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if h2&4 != 0 {
		goto e3
	}
	if bZ == 0 {
		goto e4
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(r)))
	cb = *(*int32)(unsafe.Add(a, uint32(h4+b0<<2)))
	fF = 0
	fG = 16
	cc = int32(uint32(cb) >> (uint(fG) % 32))
	if cc != 0 {
		goto e5
	}
	fH = fF
e6:
	if cc != 0 {
		goto e7
	}
	cd = cb
e8:
	ce = int32(uint32(cd) >> 8)
	if ce != 0 {
		goto e9
	}
	fI = 0
fa:
	if ce != 0 {
		goto fb
	}
	cf = cd
fc:
	cg = int32(uint32(cf) >> 4)
	if cg != 0 {
		goto fd
	}
	fJ = 0
fe:
	if cg != 0 {
		goto ff
	}
	ch = cf
fg:
	ci = int32(uint32(ch) >> 2)
	if ci != 0 {
		goto fh
	}
	fK = 0
fi:
	if ci != 0 {
		goto fj
	}
	fL = ch
fk:
	A = b0<<5 | base.B2i32(cb != fF) | fH | fI | fJ | fK + base.B2i32(1 < uint32(fL))
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if A <= B {
		g = e
		goto b
	}
	cj = A - 2
	if B < cj {
		goto fl
	}
	fM = cj
fm:
	if B != 0 {
		goto fn
	}
	fN = cj
fo:
	fO = 0
	m.StepsLeft = b - 1
	h5 = Fn6907(m, d, fN, fO, fO, k)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if h5 == 0 {
		g = e
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fP = 2
	fQ = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if fQ == 1 {
		goto fp
	}
fq:
	fR = base.B2i32(fP|fQ == 0)
fr:
	if fR == 0 {
		goto d
	}
	fS = *(*int32)(unsafe.Add(a, uint32(o)))
	ia = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	if ia <= 0 {
		fT = 0
		goto fs
	}
	ib = *(*int32)(unsafe.Add(a, uint32(fS)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib+0)))
	fT = int32(uint32(ic)>>2) & 1
fs:
	if fT != 0 {
		goto d
	}
	fU = 0
	id = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if id <= fU {
		co = fU
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	ie = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ie & -2
	fV = 1
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < C {
		goto ft
	}
	fX = C
fu:
	if fX != 0 {
		co = fV
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	co = fV
q:
	if co != 0 {
		goto d
	}
	g = e
	goto b
e3:
	fn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < fn {
		goto fv
	}
	fD = bY
fw:
	if bZ != 0 {
		goto fx
	}
	fE = 0
fy:
	A = fE
	goto p
fv:
	h3 = *(*int32)(unsafe.Add(a, uint32(r)))
	b1 = h3
	z = b0
	fo = bY
	fp = fn
	fq = bY
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto fA
	}
	b2 = -1
fB:
	fr = 0
	fs = 16
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b4 = int32(uint32(b3) >> (uint(fs) % 32))
	if b4 != 0 {
		goto fC
	}
	ft = fr
fD:
	fu = 0
	if b4 != 0 {
		goto fE
	}
	b5 = b3
fF:
	b6 = int32(uint32(b5) >> 8)
	if b6 != 0 {
		goto fG
	}
	fv = fu
fH:
	if b6 != 0 {
		goto fI
	}
	b7 = b5
fJ:
	b8 = int32(uint32(b7) >> 4)
	if b8 != 0 {
		goto fK
	}
	fw = 0
fL:
	if b8 != 0 {
		goto fM
	}
	b9 = b7
fN:
	ca = int32(uint32(b9) >> 2)
	if ca != 0 {
		goto fO
	}
	fx = 0
fP:
	if ca != 0 {
		goto fQ
	}
	fy = b9
fR:
	if z != 0 {
		goto fS
	}
	fz = ft | base.B2i32(b3 != fu) | fv | fw | fx + base.B2i32(1 < uint32(fy))
fT:
	fA = (b2^-1)&32 + fo + fz
	fB = 1
	fC = fp - fB
	if fC != 0 {
		b1 = b1 + 4
		z = z - fB
		fo = fA
		fp = fC
		fq = b2
		goto fz
	}
	fD = fA
	goto fw
fA:
	b2 = fq
	goto fB
fC:
	ft = fs
	goto fD
fE:
	b5 = b4
	goto fF
fG:
	fv = 8
	goto fH
fI:
	b7 = b6
	goto fJ
fK:
	fw = 4
	goto fL
fM:
	b9 = b8
	goto fN
fO:
	fx = 2
	goto fP
fQ:
	fy = ca
	goto fR
fS:
	fz = fr
	goto fT
fx:
	fE = fD
	goto fy
e4:
	A = 0
	goto p
e5:
	fH = fG
	goto e6
e7:
	cd = cc
	goto e8
e9:
	fI = 8
	goto fa
fb:
	cf = ce
	goto fc
fd:
	fJ = 4
	goto fe
ff:
	ch = cg
	goto fg
fh:
	fK = 2
	goto fi
fj:
	fL = ci
	goto fk
fl:
	fM = B
	goto fm
fn:
	fN = fM
	goto fo
fU:
	h9 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	fR = base.B2i32(h9 == 0)
	goto fr
fp:
	h7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if h8 == fP {
		goto fU
	}
	goto fq
ft:
	D = C
	cm = C<<2 + cl - 4
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cm)))
	if ig != 0 {
		cn = D
		goto fW
	}
	fW = 1
	if fW < D {
		D = D - fW
		cm = cm - 4
		goto fV
	}
	cn = 0
fW:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cn
	fX = cn
	goto fu
bT:
	fY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 0 < fY {
		goto fX
	}
	ge = cp
fY:
	if cq != 0 {
		goto fZ
	}
	gf = 0
f0:
	cK = gf
	goto m
fX:
	il = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = il
	E = cr
	fZ = cp
	f0 = fY
	f1 = cp
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto f2
	}
	ct = -1
f3:
	f2 = 0
	f3 = 16
	cu = *(*int32)(unsafe.Add(a, uint32(cs)))
	cv = int32(uint32(cu) >> (uint(f3) % 32))
	if cv != 0 {
		goto f4
	}
	f4 = f2
f5:
	f5 = 0
	if cv != 0 {
		goto f6
	}
	cw = cu
f7:
	cx = int32(uint32(cw) >> 8)
	if cx != 0 {
		goto f8
	}
	f6 = f5
f9:
	if cx != 0 {
		goto ga
	}
	cy = cw
gb:
	cz = int32(uint32(cy) >> 4)
	if cz != 0 {
		goto gc
	}
	f7 = 0
gd:
	if cz != 0 {
		goto ge
	}
	cA = cy
gf:
	cB = int32(uint32(cA) >> 2)
	if cB != 0 {
		goto gg
	}
	f8 = 0
gh:
	if cB != 0 {
		goto gi
	}
	f9 = cA
gj:
	if E != 0 {
		goto gk
	}
	ga = f4 | base.B2i32(cu != f5) | f6 | f7 | f8 + base.B2i32(1 < uint32(f9))
gl:
	gb = (ct^-1)&32 + fZ + ga
	gc = 1
	gd = f0 - gc
	if gd != 0 {
		cs = cs + 4
		E = E - gc
		fZ = gb
		f0 = gd
		f1 = ct
		goto f1
	}
	ge = gb
	goto fY
f2:
	ct = f1
	goto f3
f4:
	f4 = f3
	goto f5
f6:
	cw = cv
	goto f7
f8:
	f6 = 8
	goto f9
ga:
	cy = cx
	goto gb
gc:
	f7 = 4
	goto gd
ge:
	cA = cz
	goto gf
gg:
	f8 = 2
	goto gh
gi:
	f9 = cB
	goto gj
gk:
	ga = f2
	goto gl
fZ:
	gf = ge
	goto f0
bU:
	cK = 0
	goto m
bV:
	gi = gh
	goto bW
bX:
	cE = cD
	goto bY
bZ:
	gj = 8
	goto b0
b1:
	cG = cF
	goto b2
b3:
	gk = 4
	goto b4
b5:
	cI = cH
	goto b6
b7:
	gl = 2
	goto b8
b9:
	gm = cJ
	goto ca
aW:
	m.StepsLeft = b - 1
	Fn6498(m, F)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn6498(m, cM)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn7328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, z, c, f, T, U, q, V, W, X, Y, Z, A, aa, g, ab int64
	var ac, r, ad, ae, af, ag, ah, B, ai, h, aj, ak, s, al, am, an int64
	var ao, ap, C, aq, i, ar, as, t, at, au, av, aw, ax, D, ay, j int64
	var az, aA, u, aB, aC, aD, aE, aF, E, aG, k, aH, aI, v, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, w, aR, l, F, bu, aS, G, aT, aU, aV int64
	var aW, aX, H, bv, aY, I, J, aZ, n, a0, a1, x, a2, a3, a4, a5 int64
	var a6, K, a7, o, a8, a9, y, ba, bb, bc, bd, be, bf, bw, d, bg int64
	var p, L, e, bh, bx, bi, N, by, bj, O, P, bz, bk, bl, Q, R int64
	var bm int64
	var bA, b, bn, bo, bp, bq, br, bs, bt int32
	S = 0
	bA = m.G0
	b = bA - 128
	m.G0 = b
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = base.I64_extend_i32_u(l2)
	f = 32
	T = int64(uint64(c) >> (uint(f) % 64))
	U = int64(uint64(z) >> (uint(f) % 64))
	q = 4294967295
	V = c & q
	W = z & q
	X = V * W
	Y = int64(uint64(X)>>(uint(f)%64)) + V*U
	Z = W*T + Y&q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z*S + S*c + T*U + int64(uint64(Y)>>(uint(f)%64)) + int64(uint64(Z)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = X&q | Z<<(uint(f)%64)
	bn = b + 16
	A = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	aa = 0
	g = 32
	ab = int64(uint64(c) >> (uint(g) % 64))
	ac = int64(uint64(A) >> (uint(g) % 64))
	r = 4294967295
	ad = c & r
	ae = A & r
	af = ad * ae
	ag = int64(uint64(af)>>(uint(g)%64)) + ad*ac
	ah = ae*ab + ag&r
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = A*aa + aa*c + ab*ac + int64(uint64(ag)>>(uint(g)%64)) + int64(uint64(ah)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(bn))) = af&r | ah<<(uint(g)%64)
	bo = b + 32
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ai = 0
	h = 32
	aj = int64(uint64(c) >> (uint(h) % 64))
	ak = int64(uint64(B) >> (uint(h) % 64))
	s = 4294967295
	al = c & s
	am = B & s
	an = al * am
	ao = int64(uint64(an)>>(uint(h)%64)) + al*ak
	ap = am*aj + ao&s
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = B*ai + ai*c + aj*ak + int64(uint64(ao)>>(uint(h)%64)) + int64(uint64(ap)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(bo))) = an&s | ap<<(uint(h)%64)
	bp = b + 48
	C = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	aq = 0
	i = 32
	ar = int64(uint64(c) >> (uint(i) % 64))
	as = int64(uint64(C) >> (uint(i) % 64))
	t = 4294967295
	at = c & t
	au = C & t
	av = at * au
	aw = int64(uint64(av)>>(uint(i)%64)) + at*as
	ax = au*ar + aw&t
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = C*aq + aq*c + ar*as + int64(uint64(aw)>>(uint(i)%64)) + int64(uint64(ax)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(bp))) = av&t | ax<<(uint(i)%64)
	bq = b - -64
	D = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ay = 0
	j = 32
	az = int64(uint64(c) >> (uint(j) % 64))
	aA = int64(uint64(D) >> (uint(j) % 64))
	u = 4294967295
	aB = c & u
	aC = D & u
	aD = aB * aC
	aE = int64(uint64(aD)>>(uint(j)%64)) + aB*aA
	aF = aC*az + aE&u
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = D*ay + ay*c + az*aA + int64(uint64(aE)>>(uint(j)%64)) + int64(uint64(aF)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(bq))) = aD&u | aF<<(uint(j)%64)
	br = b + 80
	E = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	aG = 0
	k = 32
	aH = int64(uint64(c) >> (uint(k) % 64))
	aI = int64(uint64(E) >> (uint(k) % 64))
	v = 4294967295
	aJ = c & v
	aK = E & v
	aL = aJ * aK
	aM = int64(uint64(aL)>>(uint(k)%64)) + aJ*aI
	aN = aK*aH + aM&v
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = E*aG + aG*c + aH*aI + int64(uint64(aM)>>(uint(k)%64)) + int64(uint64(aN)>>(uint(k)%64))
	*(*int64)(unsafe.Add(a, uint32(br))) = aL&v | aN<<(uint(k)%64)
	aO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w = 8
	aR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	l = 56
	F = aP + (aQ<<(uint(w)%64) | int64(uint64(aR)>>(uint(l)%64)))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aS = base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(aP))) + (bu + int64(uint64(aQ)>>(uint(l)%64)))
	G = aO + (int64(uint64(F)>>(uint(l)%64)) | aS<<(uint(w)%64))
	aT = 72057594037927935
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = G & aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(b)))
	H = aV + (aW<<(uint(w)%64) | int64(uint64(aX)>>(uint(l)%64)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aY = base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(aV))) + (bv + int64(uint64(aW)>>(uint(l)%64)))
	I = aU + (int64(uint64(H)>>(uint(l)%64)) | aY<<(uint(w)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I & aT
	bs = b + 96
	J = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aZ = 0
	n = 32
	a0 = int64(uint64(c) >> (uint(n) % 64))
	a1 = int64(uint64(J) >> (uint(n) % 64))
	x = 4294967295
	a2 = c & x
	a3 = J & x
	a4 = a2 * a3
	a5 = int64(uint64(a4)>>(uint(n)%64)) + a2*a1
	a6 = a3*a0 + a5&x
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = J*aZ + aZ*c + a0*a1 + int64(uint64(a5)>>(uint(n)%64)) + int64(uint64(a6)>>(uint(n)%64))
	*(*int64)(unsafe.Add(a, uint32(bs))) = a4&x | a6<<(uint(n)%64)
	bt = b + 112
	K = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	a7 = 0
	o = 32
	a8 = int64(uint64(c) >> (uint(o) % 64))
	a9 = int64(uint64(K) >> (uint(o) % 64))
	y = 4294967295
	ba = c & y
	bb = K & y
	bc = ba * bb
	bd = int64(uint64(bc)>>(uint(o)%64)) + ba*a9
	be = bb*a8 + bd&y
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = K*a7 + a7*c + a8*a9 + int64(uint64(bd)>>(uint(o)%64)) + int64(uint64(be)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(bt))) = bc&y | be<<(uint(o)%64)
	bf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	d = 56
	bg = base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(aO))) + (bw + int64(uint64(aS)>>(uint(d)%64)))
	p = 8
	L = bf + (bg<<(uint(p)%64) | int64(uint64(G)>>(uint(d)%64)))
	e = 72057594037927935
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = L & e
	bh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bi = base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(aU))) + (bx + int64(uint64(aY)>>(uint(d)%64)))
	N = bh + (bi<<(uint(p)%64) | int64(uint64(I)>>(uint(d)%64)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N & e
	by = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bj = base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(bf))) + (by + int64(uint64(bg)>>(uint(d)%64)))
	O = bj<<(uint(p)%64) | int64(uint64(L)>>(uint(d)%64))
	P = O + aX&e
	*(*int64)(unsafe.Add(a, uint32(l0))) = P & e
	bz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bk = base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(bh))) + (bz + int64(uint64(bi)>>(uint(d)%64)))
	bl = bk<<(uint(p)%64) | int64(uint64(N)>>(uint(d)%64))
	Q = bl + O
	R = Q + aR&e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R & e
	bm = int64(uint64(bj) >> (uint(d) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H&e + ((bm+base.I64_extend_i32_u(base.B2i32(uint64(P) < uint64(O))))<<(uint(p)%64) | int64(uint64(P)>>(uint(d)%64)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = F&e + ((base.I64_extend_i32_u(base.B2i32(uint64(R) < uint64(Q)))+(base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(bl)))+(int64(uint64(bk)>>(uint(d)%64))+bm)))<<(uint(p)%64) | int64(uint64(R)>>(uint(d)%64)))
	m.G0 = b + 128
	return
}
func Fn7490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, L, c, N, v, h, e, O, P, k, Q, R, S, f, T, U int32
	var V, w, W, X, Y, Z, aa, ab, l, d, x, ac, ad, ae, af, y int32
	var ag, z, A, B, ah, ai, C, aj, D, n, o, ak, al, am, i, p int32
	var an, ao, ap, aq, ar, as, E, at, F, g, q, r, au, av, aw, j int32
	var ax, ay, az, aA, s, aB, aC, aD, aE, G, H, aF, I, aG, aH, aI int32
	var t, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, J, aS, K int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = O, Y, aa, ae, ah, ao, ar, ax, az, aC, aH, aL, aN, aQ
	u = 0
	L = m.G0
	c = L - 96
	m.G0 = c
	if l1 == u {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = N
i:
	if 0 < v {
		goto j
	}
k:
	m.G0 = c + 96
	m.StepsLeft = b
	return
h:
	v = -1
	goto i
j:
	h = l2 + 2
	e = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto m
	}
n:
	k = 0
	if base.B2i32(l1 == k)|base.B2i32(e < k) != 0 {
		f = k
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q <= e {
		f = 0
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+e<<2)))
	f = S
c:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	U = Fn6568(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	switch U - 164 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8993003
	m.StepsLeft = b - 1
	aN = Fn6342(m, l0, 8950523, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aQ = Fn6545(m, l0, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	J = e + 1
	if l1 == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = aS
r:
	if J < K {
		e = J
		goto l
	}
	goto k
m:
	m.StepsLeft = b - 1
	O = Fn6330(m, l0, 8992977)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto n
	}
a:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8993003
	m.StepsLeft = b - 1
	aa = Fn6342(m, l0, 8984433, c+80)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	m.StepsLeft = b - 1
	ae = Fn6342(m, l0, 8960680, c - -64)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ag
t:
	A = 8993003
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	if 1 < z {
		goto u
	}
	B = A
v:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	m.StepsLeft = b - 1
	ah = Fn6342(m, l0, 8950357, c+48)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aj
x:
	if D <= 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = 0
	if base.B2i32(n == o)|0 != 0 {
		i = o
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if ak <= o {
		i = 0
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+0)))
	i = am
f:
	if i != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	ar = Fn6330(m, l0, 8909223)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
z:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E == 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	F = at
B:
	if F < 2 {
		goto e
	}
	g = 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = 0
	if base.B2i32(q == r)|base.B2i32(g < r) != 0 {
		j = r
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if au <= g {
		j = 0
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+g<<2)))
	j = aw
g:
	m.StepsLeft = b - 1
	ax = Fn6330(m, l0, 8951942)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if j == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	s = Fn8480(m, 0, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aC = Fn6330(m, l0, s)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, s, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
E:
	G = g + 1
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H == 0 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aF
G:
	if G < I {
		g = G
		goto C
	}
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aG == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aH = Fn6330(m, l0, 8992977)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if t == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	m.StepsLeft = b - 1
	aL = Fn6342(m, l0, 8503536, c+32)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	m.StepsLeft = b - 1
	Y = Fn6342(m, l0, 8503586, c+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
s:
	z = -1
	goto t
u:
	B = 8515951
	goto v
w:
	D = -1
	goto x
y:
	m.StepsLeft = b - 1
	p = Fn8480(m, 0, i)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn6330(m, l0, p)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, p, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto z
A:
	F = -1
	goto B
D:
	m.StepsLeft = b - 1
	az = Fn6330(m, l0, 8909223)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto E
F:
	I = -1
	goto G
q:
	K = -1
	goto r
}
func Fn7527(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var F, g, r, C, de, bA, df, bB, G, aF, dg, dh, di, H, bC, Z int32
	var bD, aG, dj, dk, dl, bE, bF, bG, c, aH, f, dm, dn, e, do, bH int32
	var dp, bI, I, aI, dq, dr, ds, j, J, aJ, dt, du, dv, k, l, K int32
	var s, dw, L, aa, bJ, dx, bK, dy, bL, bM, dz, dA, dB, ab, bN, ac int32
	var ad, bO, dC, dD, dE, N, ae, bP, dF, bQ, dG, bR, bS, dH, dI, dJ int32
	var af, bT, dK, ag, ah, bU, dL, dM, aK, aL, bV, bW, dN, dO, dP, O int32
	var bX, t, n, u, dQ, P, ai, bY, dR, bZ, dS, b0, b1, dT, dU, dV int32
	var aj, b2, ak, al, b3, dW, dX, dY, Q, am, b4, dZ, b5, d0, b6, b7 int32
	var d1, d2, d3, an, b8, d4, ao, ap, b9, d5, d6, aM, aN, ca, cb, d7 int32
	var d8, d9, R, cc, v, aO, aP, aQ, cd, ce, cf, aR, cg, aS, aT, aU int32
	var aV, ch, ci, cj, aW, ck, aX, aY, aZ, a0, cl, cm, cn, a1, co, a2 int32
	var a3, cp, cq, cr, cs, ea, aq, a4, a5, a6, ct, cu, cv, a7, cw, a8 int32
	var eb, a9, ba, S, ec, ed, cx, o, bb, w, ee, cy, cz, ef, bc, bd int32
	var ar, cA, cB, D, x, T, cC, eg, cD, eh, cE, be, bf, ei, ej, ek int32
	var h, el, i, p, y, em, U, as, cF, en, cG, eo, cH, cI, ep, eq int32
	var er, at, cJ, au, av, cK, es, et, eu, V, aw, cL, ev, cM, ew, cN int32
	var cO, ex, ey, ez, ax, cP, eA, ay, az, cQ, eB, eC, bg, bh, cR, cS int32
	var eD, eE, eF, W, cT, z, bi, bj, bk, cU, cV, cW, bl, cX, bm, bn int32
	var X, eG, eH, cY, q, bo, A, eI, cZ, c0, eJ, bp, bq, aA, c1, c2 int32
	var E, B, Y, c3, c4, c5, eK, c6, br, eL, eM, eN, bs, aB, bt, eO int32
	var eP, eQ, bu, c7, aC, c8, aD, eR, eS, bv, bw, bx, by, c9, da, db int32
	var bz, dc, aE, dd, d int32
	F = 0
	g = m.G0
	r = g + -64
	m.G0 = r
	if l0 == F {
		goto M
	}
	C = F
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 == 0 {
		goto O
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = de
P:
	if bA-1 <= C {
		goto Q
	}
	br = 0
	if base.B2i32(l0 == br)|base.B2i32(C < br) != 0 {
		bs = br
		goto n
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eL <= C {
		bs = 0
		goto n
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+C<<2)))
	bs = eN
n:
	aB = C + 1
	bt = 0
	if base.B2i32(l0 == bt)|base.B2i32(aB < bt) != 0 {
		bu = bt
		goto o
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eO <= aB {
		bu = 0
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+aB<<2)))
	bu = eQ
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	aC = *(*int32)(unsafe.Add(a, uint32(c7)))
	if aC&-2 != 2 {
		d = F
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	aD = *(*int32)(unsafe.Add(a, uint32(c8)))
	if aD&-2 != 2 {
		d = F
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if uint32(aC) < uint32(aD) {
		goto R
	}
	bv = aD
S:
	bw = 0
	if bv == bw {
		aE = bw
		goto p
	}
	bx = eR
	by = eS
	c9 = bv
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if da == db {
		goto U
	}
	aE = da - db
p:
	if aE != 0 {
		goto V
	}
	dd = aC - aD
W:
	if dd < 0 {
		C = aB
		goto N
	}
	d = F
a:
	m.G0 = r - -64
	m.StepsLeft = b
	return d
M:
	d = 1
	goto a
O:
	bA = -1
	goto P
Q:
	if l0 == 0 {
		goto X
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = df
Y:
	if bB <= 0 {
		d = 1
		goto a
	}
	G = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 0
	if base.B2i32(l0 == aF)|base.B2i32(G < aF) != 0 {
		H = aF
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dg <= G {
		H = 0
		goto q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh+G<<2)))
	H = di
q:
	if H == 0 {
		goto aa
	}
	bC = 0
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if Z == bC {
		c = bC
		goto m
	}
	bD = 0
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aG == bD {
		c = bD
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dj < 2 {
		c = 0
		goto m
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bE = dk | dl<<8
	if bE == 2 {
		goto ab
	}
	bF = 0
ac:
	if bE == 1 {
		goto ad
	}
	bG = bF
ae:
	c = bG
m:
	aH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aH == 0 {
		goto af
	}
	f = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	switch dm {
	case 0:
		goto g
	case 1:
		goto ag
	default:
		d = f
		goto a
	}
X:
	bB = -1
	goto Y
ah:
	d = c4
	goto a
aa:
	d = 0
	goto a
ab:
	bF = 16
	goto ac
ad:
	bG = 4
	goto ae
af:
	d = 0
	goto a
g:
	c4 = 1
	c5 = G + c4
	if l0 == 0 {
		goto ai
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	c6 = eK
aj:
	if c5 < c6 {
		G = c5
		goto Z
	}
	goto ah
ag:
	dn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dn&-2 != 2 {
		d = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if e == 0 {
		goto ak
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = do
al:
	if bH == 0 {
		d = f
		goto a
	}
	if e == 0 {
		goto am
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = dp
an:
	if 2 <= bI {
		goto ao
	}
ap:
	if e == 0 {
		goto aq
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	cE = eh
ar:
	be = cE - 1
	bf = 0
	if base.B2i32(e == bf)|base.B2i32(be < bf) != 0 {
		h = bf
		goto r
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	if ei <= be {
		h = 0
		goto r
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+be<<2)))
	h = ek
r:
	if h == 0 {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if el != 1 {
		goto g
	}
	i = g + -16
	p = g + -32
	y = 0
	if h == y {
		z = y
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(h)))
	switch em {
	case 0:
		goto as
	case 1:
		goto at
	default:
		z = y
	}
b:
	if z == 0 {
		d = f
		goto a
	}
	bi = 0
	if c == bi {
		bm = bi
		goto s
	}
	bj = i
	bk = p
	cU = c
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if cV == cW {
		goto av
	}
	bm = cV - cW
s:
	if 0 < bm {
		d = f
		goto a
	}
	bn = 0
	if c == bn {
		q = bn
		goto t
	}
	X = bn
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(i+X))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(p+X))))
	if eG != eH {
		q = X
		goto t
	}
	cY = X + 1
	if c != cY {
		X = cY
		goto aw
	}
	q = c
t:
	bo = c
	A = c - 1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A+1 <= 0 {
		goto ay
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(i+A))))
	if eI == 0 {
		goto az
	}
	bp = A
	bq = A + 1
u:
	aA = -1
	if q < bp {
		Y = aA
		goto h
	}
	if bq <= q {
		goto aA
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+q))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+q))))
	E = c1 ^ c2
	switch E - 1 {
	case 0:
		B = 7
		goto c
	case 1, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29:
		Y = aA
		goto h
	case 2:
		goto aB
	case 6:
		goto aC
	case 14:
		goto aD
	case 30:
		goto aE
	default:
	}
	if E == 63 {
		goto aF
	}
	if E != 127 {
		Y = aA
		goto h
	}
	B = 1
c:
	if E&c2|base.B2i32(E&c1 != E) != 0 {
		Y = aA
		goto h
	}
	Y = B | q<<3
h:
	c3 = Y
aG:
	if 0 <= c3 {
		d = f
		goto a
	}
	goto g
ak:
	bH = -1
	goto al
am:
	bI = -1
	goto an
ao:
	I = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 0
	if base.B2i32(e == aI)|base.B2i32(I < aI) != 0 {
		j = aI
		goto v
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if dq <= I {
		j = 0
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+I<<2)))
	j = ds
v:
	J = I + 1
	aJ = 0
	if base.B2i32(e == aJ)|base.B2i32(J < aJ) != 0 {
		k = aJ
		goto w
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if dt <= J {
		k = 0
		goto w
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du+J<<2)))
	k = dv
w:
	l = g + -16
	K = g + -32
	s = 0
	if j == s {
		t = s
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	switch dw {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
		t = s
	}
d:
	if t == 0 {
		d = f
		goto a
	}
	n = g + -48
	u = 0
	if k == u {
		v = u
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)))
	switch dQ {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
		v = u
	}
e:
	if v == 0 {
		d = f
		goto a
	}
	aO = 0
	if c == aO {
		aS = aO
		goto x
	}
	aP = l
	aQ = n
	cd = c
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ce == cf {
		goto aN
	}
	aS = ce - cf
x:
	if 0 <= aS {
		d = f
		goto a
	}
	aT = 0
	if c == aT {
		aX = aT
		goto y
	}
	aU = l
	aV = K
	ch = c
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if ci == cj {
		goto aP
	}
	aX = ci - cj
y:
	if 0 < aX {
		d = f
		goto a
	}
	aY = 0
	if c == aY {
		a2 = aY
		goto z
	}
	aZ = n
	a0 = r
	cl = c
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if cm == cn {
		goto aR
	}
	a2 = cm - cn
z:
	if 0 < a2 {
		d = f
		goto a
	}
	a3 = c
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < a3 {
		goto aT
	}
aU:
	aq = g + -32
	a4 = 0
	if c == a4 {
		a8 = a4
		goto A
	}
	a5 = aq
	a6 = g + -48
	ct = c
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cu == cv {
		goto aW
	}
	a8 = cu - cv
A:
	if 0 <= a8 {
		d = f
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	if eb == 1 {
		goto aX
	}
aY:
	if e == 0 {
		goto aZ
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)))
	cD = eg
a0:
	if J < cD-1 {
		I = J
		goto aH
	}
	goto ap
i:
	bX = c - O
	if bX != 0 {
		goto a1
	}
a2:
	t = 1
	goto d
B:
	bV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == 0 {
		O = bV
		goto i
	}
	bW = K + bV - 1
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	dO = dN | int32(base.Ui32(int32(255))>>(uint(8-aL)%32))
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(dO)
	dP = *(*int32)(unsafe.Add(a, uint32(aK)))
	O = dP
	goto i
aJ:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(dE)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(c) < uint32(ae) {
		t = s
		goto d
	}
	bP = 0
	if ae == bP {
		af = bP
		goto C
	}
	if ae != 0 {
		goto a3
	}
a4:
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	dG = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bR = dG & 7
	if bR == 0 {
		af = bQ
		goto C
	}
	bS = l + bQ - 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	dI = dH & (int32(-256) >> (uint(8-bR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(N)))
	af = dJ
C:
	bT = c - af
	if bT != 0 {
		goto a5
	}
a6:
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(c) < uint32(ah) {
		t = s
		goto d
	}
	bU = 0
	if ah == bU {
		O = bU
		goto i
	}
	if ah != 0 {
		goto a7
	}
a8:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aK = ag
	aL = dM & 7
	goto B
aI:
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(c) < uint32(aa) {
		t = s
		goto d
	}
	bJ = 0
	if aa == bJ {
		ab = bJ
		goto D
	}
	if aa != 0 {
		goto a9
	}
ba:
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	dy = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bL = dy & 7
	if bL == 0 {
		ab = bK
		goto D
	}
	bM = l + bK - 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dA = dz & (int32(-256) >> (uint(8-bL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(L)))
	ab = dB
D:
	bN = c - ab
	if bN != 0 {
		goto bb
	}
bc:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(c) < uint32(ad) {
		t = s
		goto d
	}
	bO = 0
	if ad == bO {
		O = bO
		goto i
	}
	if ad != 0 {
		goto bd
	}
be:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aK = ac
	aL = dD & 7
	goto B
a9:
	dx = *(*int32)(unsafe.Add(a, uint32(L)+8))
	base.MemoryCopy(m, l, dx, aa)
	goto ba
bb:
	base.MemoryFill(m, l+ab, int32(0), bN)
	goto bc
bd:
	dC = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	base.MemoryCopy(m, K, dC, ad)
	goto be
a3:
	dF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	base.MemoryCopy(m, l, dF, ae)
	goto a4
a5:
	base.MemoryFill(m, l+af, int32(0), bT)
	goto a6
a7:
	dL = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	base.MemoryCopy(m, K, dL, ah)
	goto a8
a1:
	base.MemoryFill(m, O+K, int32(255), bX)
	goto a2
j:
	cc = c - R
	if cc != 0 {
		goto bf
	}
bg:
	v = 1
	goto e
E:
	ca = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		R = ca
		goto j
	}
	cb = r + ca - 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	d8 = d7 | int32(base.Ui32(int32(255))>>(uint(8-aN)%32))
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(d8)
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = d9
	goto j
aL:
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(dY)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(c) < uint32(am) {
		v = u
		goto e
	}
	b4 = 0
	if am == b4 {
		an = b4
		goto F
	}
	if am != 0 {
		goto bh
	}
bi:
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	b6 = d0 & 7
	if b6 == 0 {
		an = b5
		goto F
	}
	b7 = n + b5 - 1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	d2 = d1 & (int32(-256) >> (uint(8-b6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	an = d3
F:
	b8 = c - an
	if b8 != 0 {
		goto bj
	}
bk:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(c) < uint32(ap) {
		v = u
		goto e
	}
	b9 = 0
	if ap == b9 {
		R = b9
		goto j
	}
	if ap != 0 {
		goto bl
	}
bm:
	d6 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aM = ao
	aN = d6 & 7
	goto E
aK:
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(c) < uint32(ai) {
		v = u
		goto e
	}
	bY = 0
	if ai == bY {
		aj = bY
		goto G
	}
	if ai != 0 {
		goto bn
	}
bo:
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	dS = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b0 = dS & 7
	if b0 == 0 {
		aj = bZ
		goto G
	}
	b1 = n + bZ - 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	dU = dT & (int32(-256) >> (uint(8-b0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(P)))
	aj = dV
G:
	b2 = c - aj
	if b2 != 0 {
		goto bp
	}
bq:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(c) < uint32(al) {
		v = u
		goto e
	}
	b3 = 0
	if al == b3 {
		R = b3
		goto j
	}
	if al != 0 {
		goto br
	}
bs:
	dX = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	aM = ak
	aN = dX & 7
	goto E
bn:
	dR = *(*int32)(unsafe.Add(a, uint32(P)+8))
	base.MemoryCopy(m, n, dR, ai)
	goto bo
bp:
	base.MemoryFill(m, n+aj, int32(0), b2)
	goto bq
br:
	dW = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	base.MemoryCopy(m, r, dW, al)
	goto bs
bh:
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	base.MemoryCopy(m, n, dZ, am)
	goto bi
bj:
	base.MemoryFill(m, n+an, int32(0), b8)
	goto bk
bl:
	d5 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	base.MemoryCopy(m, r, d5, ap)
	goto bm
bf:
	base.MemoryFill(m, R+r, int32(255), cc)
	goto bg
aN:
	aR = 1
	cg = cd - aR
	if cg != 0 {
		aP = aP + aR
		aQ = aQ + aR
		cd = cg
		goto aM
	}
	aS = aO
	goto x
aP:
	aW = 1
	ck = ch - aW
	if ck != 0 {
		aU = aU + aW
		aV = aV + aW
		ch = ck
		goto aO
	}
	aX = aT
	goto y
aR:
	a1 = 1
	co = cl - a1
	if co != 0 {
		aZ = aZ + a1
		a0 = a0 + a1
		cl = co
		goto aQ
	}
	a2 = aY
	goto z
aT:
	cp = 1
	cq = a3 - cp
	cr = cq + (g + -48)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	ea = cs - cp
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(ea)
	if cs == 0 {
		a3 = cq
		goto aS
	}
	goto aU
aW:
	a7 = 1
	cw = ct - a7
	if cw != 0 {
		a5 = a5 + a7
		a6 = a6 + a7
		ct = cw
		goto aV
	}
	a8 = a4
	goto A
aX:
	a9 = g + -16
	ba = 0
	if c == ba {
		o = ba
		goto H
	}
	S = ba
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(a9+S))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aq+S))))
	if ec != ed {
		o = S
		goto H
	}
	cx = S + 1
	if c != cx {
		S = cx
		goto bt
	}
	o = c
H:
	bb = c
	w = c - 1
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w+1 <= 0 {
		goto bv
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(a9+w))))
	if ee == 0 {
		goto bw
	}
	bc = w
	bd = w + 1
I:
	ar = -1
	if o < bc {
		T = ar
		goto k
	}
	if bd <= o {
		goto bx
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aq+o))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a9+o))))
	D = cA ^ cB
	switch D - 1 {
	case 0:
		x = 7
		goto f
	case 1, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29:
		T = ar
		goto k
	case 2:
		goto by
	case 6:
		goto bz
	case 14:
		goto bA
	case 30:
		goto bB
	default:
	}
	if D == 63 {
		goto bC
	}
	if D != 127 {
		T = ar
		goto k
	}
	x = 1
f:
	if D&cB|base.B2i32(D&cA != D) != 0 {
		T = ar
		goto k
	}
	T = x | o<<3
k:
	cC = T
bD:
	if 0 <= cC {
		d = f
		goto a
	}
	goto aY
bv:
	bc = -1
	bd = 0
	goto I
bw:
	cy = 1
	cz = bb - cy
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aq+w))))
	if ef == 255 {
		bb = cz
		w = w - cy
		goto bu
	}
	bc = cz
	bd = bb
	goto I
bx:
	cC = o << 3
	goto bD
bC:
	x = 2
	goto f
bB:
	x = 3
	goto f
bA:
	x = 4
	goto f
bz:
	x = 5
	goto f
by:
	x = 6
	goto f
aZ:
	cD = -1
	goto a0
aq:
	cE = -1
	goto ar
l:
	cT = c - W
	if cT != 0 {
		goto bE
	}
bF:
	z = 1
	goto b
J:
	cR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh == 0 {
		W = cR
		goto l
	}
	cS = p + cR - 1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	eE = eD | int32(base.Ui32(int32(255))>>(uint(8-bh)%32))
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(bg)))
	W = eF
	goto l
at:
	eu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(eu)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(c) < uint32(aw) {
		z = y
		goto b
	}
	cL = 0
	if aw == cL {
		ax = cL
		goto K
	}
	if aw != 0 {
		goto bG
	}
bH:
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	ew = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cN = ew & 7
	if cN == 0 {
		ax = cM
		goto K
	}
	cO = i + cM - 1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	ey = ex & (int32(-256) >> (uint(8-cN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(V)))
	ax = ez
K:
	cP = c - ax
	if cP != 0 {
		goto bI
	}
bJ:
	eA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(c) < uint32(az) {
		z = y
		goto b
	}
	cQ = 0
	if az == cQ {
		W = cQ
		goto l
	}
	if az != 0 {
		goto bK
	}
bL:
	eC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bg = ay
	bh = eC & 7
	goto J
as:
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(c) < uint32(as) {
		z = y
		goto b
	}
	cF = 0
	if as == cF {
		at = cF
		goto L
	}
	if as != 0 {
		goto bM
	}
bN:
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	eo = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cH = eo & 7
	if cH == 0 {
		at = cG
		goto L
	}
	cI = i + cG - 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	eq = ep & (int32(-256) >> (uint(8-cH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(U)))
	at = er
L:
	cJ = c - at
	if cJ != 0 {
		goto bO
	}
bP:
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(c) < uint32(av) {
		z = y
		goto b
	}
	cK = 0
	if av == cK {
		W = cK
		goto l
	}
	if av != 0 {
		goto bQ
	}
bR:
	et = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bg = au
	bh = et & 7
	goto J
bM:
	en = *(*int32)(unsafe.Add(a, uint32(U)+8))
	base.MemoryCopy(m, i, en, as)
	goto bN
bO:
	base.MemoryFill(m, i+at, int32(0), cJ)
	goto bP
bQ:
	es = *(*int32)(unsafe.Add(a, uint32(au)+8))
	base.MemoryCopy(m, p, es, av)
	goto bR
bG:
	ev = *(*int32)(unsafe.Add(a, uint32(V)+8))
	base.MemoryCopy(m, i, ev, aw)
	goto bH
bI:
	base.MemoryFill(m, i+ax, int32(0), cP)
	goto bJ
bK:
	eB = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	base.MemoryCopy(m, p, eB, az)
	goto bL
bE:
	base.MemoryFill(m, W+p, int32(255), cT)
	goto bF
av:
	bl = 1
	cX = cU - bl
	if cX != 0 {
		bj = bj + bl
		bk = bk + bl
		cU = cX
		goto au
	}
	bm = bi
	goto s
ay:
	bp = -1
	bq = 0
	goto u
az:
	cZ = 1
	c0 = bo - cZ
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(p+A))))
	if eJ == 255 {
		bo = c0
		A = A - cZ
		goto ax
	}
	bp = c0
	bq = bo
	goto u
aA:
	c3 = q << 3
	goto aG
aF:
	B = 2
	goto c
aE:
	B = 3
	goto c
aD:
	B = 4
	goto c
aC:
	B = 5
	goto c
aB:
	B = 6
	goto c
ai:
	c6 = -1
	goto aj
R:
	bv = aC
	goto S
U:
	bz = 1
	dc = c9 - bz
	if dc != 0 {
		bx = bx + bz
		by = by + bz
		c9 = dc
		goto T
	}
	aE = bw
	goto p
V:
	dd = aE
	goto W
}
func Fn7844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, D, f, d, E, i, F, G, H, j, I, J, k, K, L, l int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, g, c, Z, n int32
	var aa, ab, o, ac, p, ad, q, ae, r, af, ag, ah, ai, s, aj, ak int32
	var al, am, an, ao, t, ap, aq, u, ar, v, w, x, as, at, au, av int32
	var y, aw, ax, ay, az, z, A, aA, aB, B, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, C, aT, e int32
	h = 0
	D = m.G0
	f = D - 16
	m.G0 = f
	if l0 == h {
		goto h
	}
	c = l0
i:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z == 0 {
		goto j
	}
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab == 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 != 0 {
		goto n
	}
	r = p
o:
	if r == 0 {
		goto b
	}
	if l4 != 0 {
		goto p
	}
q:
	if l5 != 0 {
		goto r
	}
s:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ah = Fn6908(m, af, ag, l3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
	s = -33
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	am = Fn6480(m, aj, ak, al, l3, f+12)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	au = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, x, x, as, at, l3, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto e
	}
b:
	if l0 == 0 {
		goto f
	}
	e = c
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
h:
	m.StepsLeft = b - 1
	d = Fn11737(m, 40, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto v
	}
w:
	g = 0
g:
	if g == 0 {
		e = h
		goto c
	}
	c = g
	goto i
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	i = Fn11748(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	if i == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	m.StepsLeft = b - 1
	k = Fn6500(m, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	if k != 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn6498(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn6498(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn6498(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn6498(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	Fn11750(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, d, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8414752)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 524303, j, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, d, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = 0
	goto g
y:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if L&4 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = -1
	g = d
	goto g
z:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N | 4
	goto A
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn6498(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn6498(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6498(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn6498(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn11750(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, C)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = C
	goto c
j:
	m.StepsLeft = b - 1
	n = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	o = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	if o == 0 {
		goto b
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn6498(m, p)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn6500(m, l1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	r = q
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l5
	goto s
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aH = Fn6908(m, aF, aG, l3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		s = t
		goto t
	}
	goto b
u:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ao == 0 {
		goto b
	}
	t = s + 1
	if t != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8594734)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 113, u, u)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if z == 0 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	aA = Fn6488(m, A, A, z, l3)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	aD = Fn6488(m, B, B, aC, l3)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if l0 != 0 {
		goto D
	}
	if aD == 0 {
		goto f
	}
	e = c
	goto c
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ay = Fn6913(m, y, y, aw, ax, l3)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto e
C:
	e = c
	goto c
D:
	e = c
	goto c
}
func Fn7940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, an, o, b, Q, ao, p, R, S, T, d, ap, U, V, W, aq int32
	var x, q, r, X, y, Y, ar, j, Z, z, A, k, h, f, as, B int32
	var aa, s, at, au, av, C, D, aw, ax, ay, az, aA, ab, l, E, aB int32
	var t, ac, aC, aD, aE, F, ad, ae, af, ag, aF, ah, G, H, I, ai int32
	var J, aG, aj, K, aH, aI, aJ, ak, aK, al, L, u, N, O, e, aL int32
	var P, v, w, i, aM, am, aN, aO, aP, aQ, g int32
	n = 0
	an = m.G0
	o = an - 16
	m.G0 = o
	if l1 == n {
		g = n
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = 0
	if l0 == Q {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = ao
j:
	if base.B2i32(b == Q)|base.B2i32(p == 0) != 0 {
		g = n
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R <= 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = R - S
	if T < l2 {
		goto l
	}
	d = l2
m:
	if d != 0 {
		goto n
	}
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = ap + d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = l2 - d
	W = l1 + d
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != U {
		x = W
		q = V
		r = d
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	x = W
	q = V
	r = d
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	if X == y {
		j = y
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 0 {
		j = y
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	j = ar
f:
	if j == 0 {
		g = n
		goto a
	}
	if q <= 0 {
		goto p
	}
	if j != 1 {
		goto q
	}
	Z = 0
r:
	z = b + 32
	A = b + 320
	k = x
	h = q
	f = r
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as <= 0 {
		i = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == aa {
		goto t
	}
	C = aa - B
	if 0 < C {
		l = C
		E = B
		goto g
	}
	D = C
u:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if aw&8 == 0 {
		goto v
	}
	if f != 0 {
		goto w
	}
	ab = D
x:
	i = ab
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aM & -16
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(am)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(am)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aO | aP&15
	if i != 0 {
		g = i
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = aQ
a:
	m.G0 = o + 16
	m.StepsLeft = c
	return g
i:
	p = 0
	goto j
k:
	x = l1
	q = l2
	r = 0
	goto e
l:
	d = T
	goto m
n:
	base.MemoryCopy(m, l1, b+S+32, d)
	goto o
p:
	i = r
	goto b
q:
	Z = j
	goto r
y:
	i = w
	goto b
d:
	if 0 < v {
		k = P
		h = v
		f = w
		goto s
	}
	goto y
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	P = ae
	v = ad
	w = af
	goto d
h:
	if N < u {
		goto A
	}
	e = u
B:
	if e <= 0 {
		i = O
		goto b
	}
	if e != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	P = L + e
	v = u - e
	w = e + O
	goto d
g:
	if 257 <= uint32(h) {
		goto E
	}
	G = k
	H = h
	I = l
	ai = E
	J = f
F:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = 256
	if uint32(aj) <= uint32(I) {
		goto G
	}
	K = I
H:
	m.StepsLeft = c - 1
	aH = Fn8538(m, aG, z, b, ai, K)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if aH == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK + K
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al == 0 {
		P = G
		v = H
		w = J
		goto d
	}
	L = G
	u = H
	N = al
	O = J
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	m.StepsLeft = c - 1
	s = Fn6323(m, p, A, 4096)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if s <= 0 {
		D = s
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au + s
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = s
	E = av
	goto g
c:
	m.StepsLeft = c
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	ay = Fn8542(m, ax, z, b)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	L = k
	u = h
	N = aA
	O = f
	goto h
w:
	ab = f
	goto x
E:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = h - Z
	if l < t {
		goto J
	}
	ac = t
K:
	m.StepsLeft = c - 1
	aC = Fn8538(m, aB, k, o+12, E, ac)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if aC == 0 {
		goto L
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ad = h - F
	ae = k + F
	af = f + F
	ag = l - t
	if ag <= 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ah = aF + t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	G = ae
	H = ad
	I = ag
	ai = ah
	J = af
	goto F
J:
	ac = l
	goto K
L:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aE & -16
	g = 0
	goto a
G:
	K = aj
	goto H
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aJ & -16
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	g = ak
	goto a
A:
	e = N
	goto B
C:
	base.MemoryCopy(m, L, z, e)
	goto D
}
func Fn8053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d5, d6, bD, d7, bE, d8, d9, ea, eb, ec, bF, ed, ee, ef, v int32
	var w, x, eg, bG, eh, y, l, bH, bI, bJ, z, bK, bL, A, B, bM int32
	var bN, C, D, bO, E, F, bP, G, H, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, ei, I, bY, bZ, J, b0, K, L, b1, N, O, b2, P, Q, b3 int32
	var b4, R, g, S, T, U, ej, b5, ek, V, n, b6, b7, b8, W, b9 int32
	var ca, X, Y, cb, cc, Z, aa, cd, ab, ac, ce, ad, ae, cf, cg, ch int32
	var ci, cj, ck, cl, cm, el, af, cn, co, ag, cp, ah, ai, cq, aj, ak int32
	var cr, al, am, cs, ct, an, em, en, cu, eo, ep, eq, er, cv, es, cw int32
	var ao, et, cx, eu, ev, ew, ex, ey, ez, eA, eB, eC, d, h, ap, aq int32
	var eD, cy, eE, ar, o, cz, cA, cB, as, cC, cD, at, au, cE, cF, av int32
	var aw, cG, ax, ay, cH, az, aA, cI, cJ, cK, cL, cM, cN, cO, cP, eF int32
	var aB, cQ, cR, aC, cS, aD, aE, cT, aF, aG, cU, aH, aI, cV, cW, aJ int32
	var i, aK, aL, aM, eG, cX, eH, aN, p, cY, cZ, c0, aO, c1, c2, aP int32
	var aQ, c3, c4, aR, aS, c5, aT, aU, c6, aV, aW, c7, c8, c9, da, db int32
	var dc, dd, de, eI, aX, df, dg, aY, dh, aZ, a0, di, a1, a2, dj, a3 int32
	var a4, dk, dl, a5, eJ, dm, dn, eK, c, eL, eM, f, eN, eO, eP, do int32
	var j, a6, a7, a8, eQ, dp, eR, a9, q, dq, dr, ds, ba, dt, du, bb int32
	var bc, dv, dw, bd, be, dx, bf, bg, dy, bh, bi, dz, dA, dB, dC, dD int32
	var dE, dF, dG, eS, bj, dH, dI, bk, dJ, bl, bm, dK, bn, bo, dL, bp int32
	var bq, dM, dN, br, eT, eU, eV, eW, eX, eY, eZ, e0, e1, dO, e2, e3 int32
	var dP, e4, e5, dQ, e6, e7, e8, e, dR, e9, dS, bs, fa, r, bt, s int32
	var bu, dT, bv, dU, fb, fc, bw, bx, dV, by, fd, fe, bz, ff, fg, dW int32
	var dX, fh, bA, dY, dZ, d0, fi, fj, fk, d1, d2, fl, bB, fm, fn, fo int32
	var d3, bC, fp, fq, fr, fs, ft, fu, d4, t, fv, fw, fx, u int32
	k = 0
	if l1 == k {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bE == 0 {
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if d8 == 0 {
		goto g
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	if base.B2i32(ea != 0) == 0 {
		goto u
	}
g:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8520834)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bF = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 103, bF, bF)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8520834)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bD = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 786690, bD, bD)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
u:
	if l2 == 0 {
		goto d
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ee == 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ef != 0 {
		goto d
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = w - 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if eg&4 != 0 {
		goto v
	}
	if w == 0 {
		goto w
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(ei+x<<2)))
	bY = 0
	bZ = 16
	J = int32(uint32(I) >> (uint(bZ) % 32))
	if J != 0 {
		goto x
	}
	b0 = bY
y:
	if J != 0 {
		goto z
	}
	K = I
A:
	L = int32(uint32(K) >> 8)
	if L != 0 {
		goto B
	}
	b1 = 0
C:
	if L != 0 {
		goto D
	}
	N = K
E:
	O = int32(uint32(N) >> 4)
	if O != 0 {
		goto F
	}
	b2 = 0
G:
	if O != 0 {
		goto H
	}
	P = N
I:
	Q = int32(uint32(P) >> 2)
	if Q != 0 {
		goto J
	}
	b3 = 0
K:
	if Q != 0 {
		goto L
	}
	b4 = P
M:
	R = x<<5 | base.B2i32(I != bY) | b0 | b1 | b2 | b3 + base.B2i32(1 < uint32(b4))
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = T - 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ej&4 != 0 {
		goto N
	}
	if T == 0 {
		goto O
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(el+U<<2)))
	cn = 0
	co = 16
	ag = int32(uint32(af) >> (uint(co) % 32))
	if ag != 0 {
		goto P
	}
	cp = cn
Q:
	if ag != 0 {
		goto R
	}
	ah = af
S:
	ai = int32(uint32(ah) >> 8)
	if ai != 0 {
		goto T
	}
	cq = 0
U:
	if ai != 0 {
		goto V
	}
	aj = ah
W:
	ak = int32(uint32(aj) >> 4)
	if ak != 0 {
		goto X
	}
	cr = 0
Y:
	if ak != 0 {
		goto Z
	}
	al = aj
aa:
	am = int32(uint32(al) >> 2)
	if am != 0 {
		goto ab
	}
	cs = 0
ac:
	if am != 0 {
		goto ad
	}
	ct = al
ae:
	an = U<<5 | base.B2i32(af != cn) | cp | cq | cr | cs + base.B2i32(1 < uint32(ct))
i:
	if R <= an+1 {
		goto af
	}
d:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8520834)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cu = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 122, cu, cu)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto c
af:
	if l3 == 0 {
		goto j
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if base.B2i32(ep != 0) == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8520834)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	cv = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 164, cv, cv)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto c
v:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < bG {
		goto ag
	}
	bW = v
ah:
	if w != 0 {
		goto ai
	}
	bX = 0
aj:
	R = bX
	goto h
ag:
	eh = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = eh
	l = x
	bH = v
	bI = bG
	bJ = v
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto al
	}
	z = -1
am:
	bK = 0
	bL = 16
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	B = int32(uint32(A) >> (uint(bL) % 32))
	if B != 0 {
		goto an
	}
	bM = bK
ao:
	bN = 0
	if B != 0 {
		goto ap
	}
	C = A
aq:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto ar
	}
	bO = bN
as:
	if D != 0 {
		goto at
	}
	E = C
au:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto av
	}
	bP = 0
aw:
	if F != 0 {
		goto ax
	}
	G = E
ay:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto az
	}
	bQ = 0
aA:
	if H != 0 {
		goto aB
	}
	bR = G
aC:
	if l != 0 {
		goto aD
	}
	bS = bM | base.B2i32(A != bN) | bO | bP | bQ + base.B2i32(1 < uint32(bR))
aE:
	bT = (z^-1)&32 + bH + bS
	bU = 1
	bV = bI - bU
	if bV != 0 {
		y = y + 4
		l = l - bU
		bH = bT
		bI = bV
		bJ = z
		goto ak
	}
	bW = bT
	goto ah
al:
	z = bJ
	goto am
an:
	bM = bL
	goto ao
ap:
	C = B
	goto aq
ar:
	bO = 8
	goto as
at:
	E = D
	goto au
av:
	bP = 4
	goto aw
ax:
	G = F
	goto ay
az:
	bQ = 2
	goto aA
aB:
	bR = H
	goto aC
aD:
	bS = bK
	goto aE
ai:
	bX = bW
	goto aj
w:
	R = 0
	goto h
x:
	b0 = bZ
	goto y
z:
	K = J
	goto A
B:
	b1 = 8
	goto C
D:
	N = L
	goto E
F:
	b2 = 4
	goto G
H:
	P = O
	goto I
J:
	b3 = 2
	goto K
L:
	b4 = Q
	goto M
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < b5 {
		goto aF
	}
	cl = S
aG:
	if T != 0 {
		goto aH
	}
	cm = 0
aI:
	an = cm
	goto i
aF:
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	V = ek
	n = U
	b6 = S
	b7 = b5
	b8 = S
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto aK
	}
	W = -1
aL:
	b9 = 0
	ca = 16
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	Y = int32(uint32(X) >> (uint(ca) % 32))
	if Y != 0 {
		goto aM
	}
	cb = b9
aN:
	cc = 0
	if Y != 0 {
		goto aO
	}
	Z = X
aP:
	aa = int32(uint32(Z) >> 8)
	if aa != 0 {
		goto aQ
	}
	cd = cc
aR:
	if aa != 0 {
		goto aS
	}
	ab = Z
aT:
	ac = int32(uint32(ab) >> 4)
	if ac != 0 {
		goto aU
	}
	ce = 0
aV:
	if ac != 0 {
		goto aW
	}
	ad = ab
aX:
	ae = int32(uint32(ad) >> 2)
	if ae != 0 {
		goto aY
	}
	cf = 0
aZ:
	if ae != 0 {
		goto a0
	}
	cg = ad
a1:
	if n != 0 {
		goto a2
	}
	ch = cb | base.B2i32(X != cc) | cd | ce | cf + base.B2i32(1 < uint32(cg))
a3:
	ci = (W^-1)&32 + b6 + ch
	cj = 1
	ck = b7 - cj
	if ck != 0 {
		V = V + 4
		n = n - cj
		b6 = ci
		b7 = ck
		b8 = W
		goto aJ
	}
	cl = ci
	goto aG
aK:
	W = b8
	goto aL
aM:
	cb = ca
	goto aN
aO:
	Z = Y
	goto aP
aQ:
	cd = 8
	goto aR
aS:
	ab = aa
	goto aT
aU:
	ce = 4
	goto aV
aW:
	ad = ac
	goto aX
aY:
	cf = 2
	goto aZ
a0:
	cg = ae
	goto a1
a2:
	ch = b9
	goto a3
aH:
	cm = cl
	goto aI
O:
	an = 0
	goto i
P:
	cp = co
	goto Q
R:
	ah = ag
	goto S
T:
	cq = 8
	goto U
V:
	aj = ai
	goto W
X:
	cr = 4
	goto Y
Z:
	al = ak
	goto aa
ab:
	cs = 2
	goto ac
ad:
	ct = am
	goto ae
j:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cw != 0 {
		cx = cw
		goto k
	}
	m.StepsLeft = b - 1
	ao = Fn8050(m, l0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	if ao != 0 {
		cx = ao
		goto k
	}
	goto c
k:
	m.StepsLeft = b - 1
	eu = Fn8051(m, cx, l1)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 0 {
		u = k
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ex = Fn6501(m, ew, l2)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex == 0 {
		u = k
		goto e
	}
	if l3 == 0 {
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ez == 0 {
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	eB = Fn6501(m, eA, l3)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == 0 {
		u = k
		goto e
	}
a4:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if fi <= 0 {
		goto a5
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d0)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	d1 = fk & 1
a6:
	if d1 != 0 {
		goto a7
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn6490(m, fw)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	u = 1
e:
	m.StepsLeft = b
	return u
l:
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = ap - 1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if eD&4 != 0 {
		goto a8
	}
	if ap == 0 {
		goto a9
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(eF+aq<<2)))
	cQ = 0
	cR = 16
	aC = int32(uint32(aB) >> (uint(cR) % 32))
	if aC != 0 {
		goto ba
	}
	cS = cQ
bb:
	if aC != 0 {
		goto bc
	}
	aD = aB
bd:
	aE = int32(uint32(aD) >> 8)
	if aE != 0 {
		goto be
	}
	cT = 0
bf:
	if aE != 0 {
		goto bg
	}
	aF = aD
bh:
	aG = int32(uint32(aF) >> 4)
	if aG != 0 {
		goto bi
	}
	cU = 0
bj:
	if aG != 0 {
		goto bk
	}
	aH = aF
bl:
	aI = int32(uint32(aH) >> 2)
	if aI != 0 {
		goto bm
	}
	cV = 0
bn:
	if aI != 0 {
		goto bo
	}
	cW = aH
bp:
	aJ = aq<<5 | base.B2i32(aB != cQ) | cS | cT | cU | cV + base.B2i32(1 < uint32(cW))
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = aL - 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if eG&4 != 0 {
		goto bq
	}
	if aL == 0 {
		goto br
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(eI+aM<<2)))
	df = 0
	dg = 16
	aY = int32(uint32(aX) >> (uint(dg) % 32))
	if aY != 0 {
		goto bs
	}
	dh = df
bt:
	if aY != 0 {
		goto bu
	}
	aZ = aX
bv:
	a0 = int32(uint32(aZ) >> 8)
	if a0 != 0 {
		goto bw
	}
	di = 0
bx:
	if a0 != 0 {
		goto by
	}
	a1 = aZ
bz:
	a2 = int32(uint32(a1) >> 4)
	if a2 != 0 {
		goto bA
	}
	dj = 0
bB:
	if a2 != 0 {
		goto bC
	}
	a3 = a1
bD:
	a4 = int32(uint32(a3) >> 2)
	if a4 != 0 {
		goto bE
	}
	dk = 0
bF:
	if a4 != 0 {
		goto bG
	}
	dl = a3
bH:
	a5 = aM<<5 | base.B2i32(aX != df) | dh | di | dj | dk + base.B2i32(1 < uint32(dl))
n:
	eJ = base.I32_div_s(a5+1, int32(2))
	if aJ <= eJ+3 {
		goto bI
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	c = Fn6427(m, eK)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if c == 0 {
		bA = 0
		goto o
	}
	m.StepsLeft = b - 1
	Fn6432(m, c)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if eP == 407 {
		goto bJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	eW = Fn6501(m, f, eV)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		e = d
		goto b
	}
bK:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e0 = Fn6455(m, eY, eZ)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		e = d
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	e2 = Fn6461(m, dO, dO, f)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		e = d
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	e4 = Fn6461(m, dP, dP, 13188376)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 == 0 {
		e = d
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e7 = Fn6460(m, dQ, 0, dQ, e6, c)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e = base.B2i32(e7 != 0)
b:
	if c != 0 {
		goto bL
	}
p:
	m.StepsLeft = b - 1
	Fn6431(m, c)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bA = e
o:
	if bA != 0 {
		goto a4
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = dZ
	goto c
a8:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < cy {
		goto bM
	}
	cO = d
bN:
	if ap != 0 {
		goto bO
	}
	cP = 0
bP:
	aJ = cP
	goto m
bM:
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = eE
	o = aq
	cz = d
	cA = cy
	cB = d
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto bR
	}
	as = -1
bS:
	cC = 0
	cD = 16
	at = *(*int32)(unsafe.Add(a, uint32(ar)))
	au = int32(uint32(at) >> (uint(cD) % 32))
	if au != 0 {
		goto bT
	}
	cE = cC
bU:
	cF = 0
	if au != 0 {
		goto bV
	}
	av = at
bW:
	aw = int32(uint32(av) >> 8)
	if aw != 0 {
		goto bX
	}
	cG = cF
bY:
	if aw != 0 {
		goto bZ
	}
	ax = av
b0:
	ay = int32(uint32(ax) >> 4)
	if ay != 0 {
		goto b1
	}
	cH = 0
b2:
	if ay != 0 {
		goto b3
	}
	az = ax
b4:
	aA = int32(uint32(az) >> 2)
	if aA != 0 {
		goto b5
	}
	cI = 0
b6:
	if aA != 0 {
		goto b7
	}
	cJ = az
b8:
	if o != 0 {
		goto b9
	}
	cK = cE | base.B2i32(at != cF) | cG | cH | cI + base.B2i32(1 < uint32(cJ))
ca:
	cL = (as^-1)&32 + cz + cK
	cM = 1
	cN = cA - cM
	if cN != 0 {
		ar = ar + 4
		o = o - cM
		cz = cL
		cA = cN
		cB = as
		goto bQ
	}
	cO = cL
	goto bN
bR:
	as = cB
	goto bS
bT:
	cE = cD
	goto bU
bV:
	av = au
	goto bW
bX:
	cG = 8
	goto bY
bZ:
	ax = aw
	goto b0
b1:
	cH = 4
	goto b2
b3:
	az = ay
	goto b4
b5:
	cI = 2
	goto b6
b7:
	cJ = aA
	goto b8
b9:
	cK = cC
	goto ca
bO:
	cP = cO
	goto bP
a9:
	aJ = 0
	goto m
ba:
	cS = cR
	goto bb
bc:
	aD = aC
	goto bd
be:
	cT = 8
	goto bf
bg:
	aF = aE
	goto bh
bi:
	cU = 4
	goto bj
bk:
	aH = aG
	goto bl
bm:
	cV = 2
	goto bn
bo:
	cW = aI
	goto bp
bq:
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < cX {
		goto cb
	}
	dd = aK
cc:
	if aL != 0 {
		goto cd
	}
	de = 0
ce:
	a5 = de
	goto n
cb:
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = eH
	p = aM
	cY = aK
	cZ = cX
	c0 = aK
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto cg
	}
	aO = -1
ch:
	c1 = 0
	c2 = 16
	aP = *(*int32)(unsafe.Add(a, uint32(aN)))
	aQ = int32(uint32(aP) >> (uint(c2) % 32))
	if aQ != 0 {
		goto ci
	}
	c3 = c1
cj:
	c4 = 0
	if aQ != 0 {
		goto ck
	}
	aR = aP
cl:
	aS = int32(uint32(aR) >> 8)
	if aS != 0 {
		goto cm
	}
	c5 = c4
cn:
	if aS != 0 {
		goto co
	}
	aT = aR
cp:
	aU = int32(uint32(aT) >> 4)
	if aU != 0 {
		goto cq
	}
	c6 = 0
cr:
	if aU != 0 {
		goto cs
	}
	aV = aT
ct:
	aW = int32(uint32(aV) >> 2)
	if aW != 0 {
		goto cu
	}
	c7 = 0
cv:
	if aW != 0 {
		goto cw
	}
	c8 = aV
cx:
	if p != 0 {
		goto cy
	}
	c9 = c3 | base.B2i32(aP != c4) | c5 | c6 | c7 + base.B2i32(1 < uint32(c8))
cz:
	da = (aO^-1)&32 + cY + c9
	db = 1
	dc = cZ - db
	if dc != 0 {
		aN = aN + 4
		p = p - db
		cY = da
		cZ = dc
		c0 = aO
		goto cf
	}
	dd = da
	goto cc
cg:
	aO = c0
	goto ch
ci:
	c3 = c2
	goto cj
ck:
	aR = aQ
	goto cl
cm:
	c5 = 8
	goto cn
co:
	aT = aS
	goto cp
cq:
	c6 = 4
	goto cr
cs:
	aV = aU
	goto ct
cu:
	c7 = 2
	goto cv
cw:
	c8 = aW
	goto cx
cy:
	c9 = c1
	goto cz
cd:
	de = dd
	goto ce
br:
	a5 = 0
	goto n
bs:
	dh = dg
	goto bt
bu:
	aZ = aY
	goto bv
bw:
	di = 8
	goto bx
by:
	a1 = a0
	goto bz
bA:
	dj = 4
	goto bB
bC:
	a3 = a2
	goto bD
bE:
	dk = 2
	goto bF
bG:
	dl = a4
	goto bH
bI:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = dn
	bA = 1
	goto o
bJ:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = do
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = a7 - 1
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if eQ&4 != 0 {
		goto cA
	}
	if a7 == 0 {
		goto cB
	}
	eS = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(eS+a8<<2)))
	dH = 0
	dI = 16
	bk = int32(uint32(bj) >> (uint(dI) % 32))
	if bk != 0 {
		goto cC
	}
	dJ = dH
cD:
	if bk != 0 {
		goto cE
	}
	bl = bj
cF:
	bm = int32(uint32(bl) >> 8)
	if bm != 0 {
		goto cG
	}
	dK = 0
cH:
	if bm != 0 {
		goto cI
	}
	bn = bl
cJ:
	bo = int32(uint32(bn) >> 4)
	if bo != 0 {
		goto cK
	}
	dL = 0
cL:
	if bo != 0 {
		goto cM
	}
	bp = bn
cN:
	bq = int32(uint32(bp) >> 2)
	if bq != 0 {
		goto cO
	}
	dM = 0
cP:
	if bq != 0 {
		goto cQ
	}
	dN = bp
cR:
	br = a8<<5 | base.B2i32(bj != dH) | dJ | dK | dL | dM + base.B2i32(1 < uint32(dN))
q:
	m.StepsLeft = b - 1
	eT = Fn6516(m, f, br-1)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto bK
	}
	e = d
	goto b
cA:
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < dp {
		goto cS
	}
	dF = a6
cT:
	if a7 != 0 {
		goto cU
	}
	dG = 0
cV:
	br = dG
	goto q
cS:
	eR = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = eR
	q = a8
	dq = a6
	dr = dp
	ds = a6
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto cX
	}
	ba = -1
cY:
	dt = 0
	du = 16
	bb = *(*int32)(unsafe.Add(a, uint32(a9)))
	bc = int32(uint32(bb) >> (uint(du) % 32))
	if bc != 0 {
		goto cZ
	}
	dv = dt
c0:
	dw = 0
	if bc != 0 {
		goto c1
	}
	bd = bb
c2:
	be = int32(uint32(bd) >> 8)
	if be != 0 {
		goto c3
	}
	dx = dw
c4:
	if be != 0 {
		goto c5
	}
	bf = bd
c6:
	bg = int32(uint32(bf) >> 4)
	if bg != 0 {
		goto c7
	}
	dy = 0
c8:
	if bg != 0 {
		goto c9
	}
	bh = bf
da:
	bi = int32(uint32(bh) >> 2)
	if bi != 0 {
		goto db
	}
	dz = 0
dc:
	if bi != 0 {
		goto dd
	}
	dA = bh
de:
	if q != 0 {
		goto df
	}
	dB = dv | base.B2i32(bb != dw) | dx | dy | dz + base.B2i32(1 < uint32(dA))
dg:
	dC = (ba^-1)&32 + dq + dB
	dD = 1
	dE = dr - dD
	if dE != 0 {
		a9 = a9 + 4
		q = q - dD
		dq = dC
		dr = dE
		ds = ba
		goto cW
	}
	dF = dC
	goto cT
cX:
	ba = ds
	goto cY
cZ:
	dv = du
	goto c0
c1:
	bd = bc
	goto c2
c3:
	dx = 8
	goto c4
c5:
	bf = be
	goto c6
c7:
	dy = 4
	goto c8
c9:
	bh = bg
	goto da
db:
	dz = 2
	goto dc
dd:
	dA = bi
	goto de
df:
	dB = dt
	goto dg
cU:
	dG = dF
	goto cV
cB:
	br = 0
	goto q
cC:
	dJ = dI
	goto cD
cE:
	bl = bk
	goto cF
cG:
	dK = 8
	goto cH
cI:
	bn = bm
	goto cJ
cK:
	dL = 4
	goto cL
cM:
	bp = bo
	goto cN
cO:
	dM = 2
	goto cP
cQ:
	dN = bq
	goto cR
bL:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dR != 0 {
		goto dh
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dS = e9 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dS
	bs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(fa+dS<<2)))
	if uint32(bs) <= uint32(r) {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = bs - r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt - s
	bu = 1
	dT = (bt - bu) & 15
	if s&bu == 0 {
		bw = s
		bx = dT
		goto s
	}
	bv = 1
	dU = s - bv
	if bt&15 != bv {
		bw = dU
		bx = dT - bv
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fc
	bw = dU
	bx = 15
s:
	if bs == r+bu {
		goto r
	}
	dV = bw
	by = bx
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by == 0 {
		goto dj
	}
	bz = by - 1
dk:
	if bz != 0 {
		goto dl
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fg
	dW = 15
dm:
	dX = dV - 2
	if dX != 0 {
		dV = dX
		by = dW
		goto di
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	goto p
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dR - 1
	goto p
dj:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fe
	bz = 15
	goto dk
dl:
	dW = bz - 1
	goto dm
a5:
	d1 = 0
	goto a6
a7:
	d2 = 0
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	bB = Fn6427(m, fl)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn6490(m, fn)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d3
	if bB == d3 {
		t = d2
		goto f
	}
	m.StepsLeft = b - 1
	bC = Fn6489(m)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bC
	if bC == 0 {
		t = d2
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	fr = Fn6491(m, bC, fq, bB)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr != 0 {
		t = 1
		goto f
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn6490(m, ft)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d4
	t = d4
f:
	m.StepsLeft = b - 1
	Fn6431(m, bB)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn8117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, s, V, f, W, c, t, z, X, A, d, Y, k, e, Z, aa int32
	var ab, ac, h, ad, ae, af, B, ag, ah, ai, C, D, aj, i, E, ak int32
	var F, al, am, an, j, ao, ap, aq, ar, as, at, au, av, aw, ax, G int32
	var ay, az, H, aA, aB, aC, I, J, u, l, aD, n, K, o, L, N int32
	var aE, O, aF, P, Q, p, v, aG, aH, aI, aJ, g, aK, aL, aM, q int32
	var aN, aO, R, aP, aQ, w, aR, aS, aT, aU, S, aV, aW, aX, aY, T int32
	var aZ, a0, r, U, a1, a2, a3, x int32
	_ = a2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == 0 {
		goto k
	}
	f = y
l:
	W = m.G0
	c = W - 176
	m.G0 = c
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(t)
	z = -2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(X)+16))
	switch A - 713 {
	case 0:
		goto m
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		k = t
		goto g
	case 2:
		goto n
	case 3:
		goto o
	case 8:
		goto p
	case 10:
		d = 13227296
		goto b
	case 13:
		goto q
	case 14:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 21:
		goto x
	default:
	}
	switch A - 409 {
	case 0:
		goto y
	default:
		k = t
	case 6:
		goto z
	}
g:
	if k == 0 {
		q = z
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn8083(m, k)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if e == 0 {
		q = z
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	h = Fn8087(m, 8819080, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if h == 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(l2) < uint32(ae) {
		goto B
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	D = 8
	aj = C<<(uint(D)%32) | int32(uint32(C)>>(uint(D)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+174)) = uint16(aj)
	i = 0
	E = c + 96
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = c + 174
	m.StepsLeft = b - 1
	al = Fn8085(m, h, E, ak, 10818760, F, 8605582, l1, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		g = i
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	aq = Fn8086(m, h, c+16, ao, E, ap, 10818760, F, 8650100, c+15, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		g = i
		goto c
	}
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	au = as & at
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	aw = Fn6506(m, c+16, av, f)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		g = i
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if G == 255 {
		goto D
	}
	aB = G + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aC == 0 {
		goto h
	}
	if j != 0 {
		goto E
	}
	I = 0
F:
	if I == 0 {
		goto G
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u != 0 {
		goto H
	}
	l = 1
I:
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if u != aD {
		p = l
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if K < n {
		p = l
		goto f
	}
	if K <= n {
		goto J
	}
K:
	if u != 0 {
		goto L
	}
	Q = -1
M:
	p = Q
f:
	v = p
i:
	if 0 <= v {
		goto h
	}
	g = 1
c:
	m.StepsLeft = b - 1
	Fn6408(m, c+96, 64)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, c+16, 66)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7015(m, h)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	q = g
e:
	m.G0 = c + 176
	if q <= 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto N
	}
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	w = Fn6427(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = 0
	m.StepsLeft = b - 1
	aV = Fn8071(m, aS, aT, aU, S, S, w)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6431(m, w)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	switch aV {
	case 0:
		goto d
	case 1:
		goto P
	default:
		x = 1
	}
j:
	m.StepsLeft = b
	return x
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn6496(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U == r {
		x = r
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	a2 = Fn8063(m, a1, U)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	x = r
	goto j
k:
	m.StepsLeft = b - 1
	s = Fn6253(m, 9)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	if s == 0 {
		goto d
	}
	f = s
	goto l
a:
	m.StepsLeft = b
	return 0
b:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = Y
	goto g
o:
	d = 13227408
	goto b
n:
	d = 13227400
	goto b
z:
	d = 13227392
	goto b
m:
	d = 13227384
	goto b
y:
	d = 13227376
	goto b
w:
	d = 13227368
	goto b
u:
	d = 13227360
	goto b
s:
	d = 13227352
	goto b
q:
	d = 13227344
	goto b
p:
	d = 13227336
	goto b
x:
	d = 13227328
	goto b
v:
	d = 13227320
	goto b
t:
	d = 13227312
	goto b
r:
	d = 13227304
	goto b
A:
	q = 0
	goto e
B:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, B, 8647334)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn11734(m, 57, 230, 8416109, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = B
	goto c
Q:
	g = i
	goto c
D:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8647334)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 121, H, H)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = i
	goto c
h:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	aI = Fn8086(m, h, c+16, aG, c+96, aH, 10818760, c+174, 8650100, c+15, 1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto C
	}
	goto Q
E:
	I = f
	goto F
G:
	if f != 0 {
		goto R
	}
	J = base.B2i32(j != 0)
S:
	v = J
	goto i
R:
	J = -1
	goto S
H:
	l = -1
	goto I
J:
	o = n<<2 - 4
	L = n + 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = L - 1
	if N <= 0 {
		goto U
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(aE+o)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(aF+o)))
	if uint32(P) < uint32(O) {
		p = l
		goto f
	}
	if uint32(P) <= uint32(O) {
		o = o - 4
		L = N
		goto T
	}
	goto K
U:
	v = 0
	goto i
L:
	Q = 1
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	R = Fn8050(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	if R == 0 {
		goto d
	}
	goto O
P:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aY + T
	m.StepsLeft = b
	return T
}
func Fn8348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, d, l, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, y int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, u, a6, a7, c, z, a8, a9, v int32
	var o, A, ba, B, C, bb, D, E, g, bc, h, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, bd, be, w, p, x, bf, T, bg int32
	var U, V, i, bh, j, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, bi, bj, ai, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, e, bx, by, aj, f, ak, bz, al, bA, bB, q, r, s, bC, bD int32
	var bE, bF, bG, am, bH, bI, bJ, t, bK, an int32
	var n, ao, bL, ap, bM, aq, ar, as, at, bN, au, bO, av, aw, ax, bP int64
	var bQ, ay, bR, bS, k, az, bT, bU, aA, bV, bW, aB, bX, bY, aC, bZ int64
	var b0, aD, b1, b2, aE, b3, b4, aF, b5, b6, aG, b7, b8, aH, b9, ca int64
	var aI, cb, cc, aJ, cd, ce, aK, cf, cg, ch, ci, cj, ck, cl int64
	aL = m.G0
	d = aL - 512
	m.G0 = d
	m.StepsLeft = b - 1
	l = Fn8429(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+376)) = uint8(aN)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = n
	if l != 0 {
		goto e
	}
	an = 0
f:
	m.G0 = d + 512
	m.StepsLeft = b
	return base.B2i32(an == -1)
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	aO = Fn8346(m, l0, d, 114, l5, l9)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto g
	}
h:
	t = 0
c:
	m.StepsLeft = b - 1
	Fn8430(m, l)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	an = t
	goto f
i:
	m.StepsLeft = b - 1
	Fn6408(m, d, 114)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a4 = Fn8440(m, l, d, 114)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		t = 0
		goto c
	}
	u = d + 384
	m.StepsLeft = b - 1
	Fn7342(m, u, d, 114)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, d, 114)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	c = d + 256
	z = 0
	a8 = m.G0
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	v = z - a9&1
	*(*int32)(unsafe.Add(a, uint32(a8-16)+12)) = v
	o = z
	ao = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = c + o
	ba = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	B = u + o
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	ap = base.I64_extend_i32_u(ba&v) + (ao + bL)
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(ap)
	C = 4
	bb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(B+C))))
	aq = 32
	ar = base.I64_extend_i32_u(bb&v) + (bM + int64(uint64(ap)>>(uint(aq)%64)))
	*(*uint32)(unsafe.Add(a, uint32(A+C))) = uint32(ar)
	as = int64(uint64(ar) >> (uint(aq) % 64))
	D = o + 8
	if D != 56 {
		o = D
		ao = as
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = 31
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E<<(uint(g)%32) | int32(uint32(bc)>>(uint(h)%32))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F<<(uint(g)%32) | int32(uint32(G)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G<<(uint(g)%32) | int32(uint32(E)>>(uint(h)%32))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H<<(uint(g)%32) | int32(uint32(F)>>(uint(h)%32))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I<<(uint(g)%32) | int32(uint32(H)>>(uint(h)%32))
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J<<(uint(g)%32) | int32(uint32(I)>>(uint(h)%32))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K<<(uint(g)%32) | int32(uint32(J)>>(uint(h)%32))
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L<<(uint(g)%32) | int32(uint32(K)>>(uint(h)%32))
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N<<(uint(g)%32) | int32(uint32(L)>>(uint(h)%32))
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O<<(uint(g)%32) | int32(uint32(N)>>(uint(h)%32))
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P<<(uint(g)%32) | int32(uint32(O)>>(uint(h)%32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q<<(uint(g)%32) | int32(uint32(P)>>(uint(h)%32))
	R = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = base.I32_wrap_i64(as)<<(uint(g)%32) | int32(uint32(R)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R<<(uint(g)%32) | int32(uint32(Q)>>(uint(h)%32))
	S = 0
	bd = m.G0
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	w = S - be&1
	*(*int32)(unsafe.Add(a, uint32(bd-16)+12)) = w
	p = S
	at = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = c + p
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	au = base.I64_extend_i32_u(bf&w) + (at + bN)
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(au)
	T = x + 4
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	av = 32
	aw = base.I64_extend_i32_u(bg&w) + (bO + int64(uint64(au)>>(uint(av)%64)))
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(aw)
	ax = int64(uint64(aw) >> (uint(av) % 64))
	U = p + 8
	if U != 56 {
		p = U
		at = ax
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = 31
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V<<(uint(i)%32) | int32(uint32(bh)>>(uint(j)%32))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W<<(uint(i)%32) | int32(uint32(X)>>(uint(j)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X<<(uint(i)%32) | int32(uint32(V)>>(uint(j)%32))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y<<(uint(i)%32) | int32(uint32(W)>>(uint(j)%32))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z<<(uint(i)%32) | int32(uint32(Y)>>(uint(j)%32))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa<<(uint(i)%32) | int32(uint32(Z)>>(uint(j)%32))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab<<(uint(i)%32) | int32(uint32(aa)>>(uint(j)%32))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac<<(uint(i)%32) | int32(uint32(ab)>>(uint(j)%32))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad<<(uint(i)%32) | int32(uint32(ac)>>(uint(j)%32))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae<<(uint(i)%32) | int32(uint32(ad)>>(uint(j)%32))
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = af<<(uint(i)%32) | int32(uint32(ae)>>(uint(j)%32))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag<<(uint(i)%32) | int32(uint32(af)>>(uint(j)%32))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = base.I32_wrap_i64(ax)<<(uint(i)%32) | int32(uint32(ah)>>(uint(j)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah<<(uint(i)%32) | int32(uint32(ag)>>(uint(j)%32))
	bi = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	Fn7345(m, d, bi, c)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ai = d + 320
	m.StepsLeft = b - 1
	Fn7347(m, ai, d)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7348(m, d)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7341(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bn = Fn8347(m, l0, l, l8, l6, l7, l9)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bp = Fn8437(m, l, ai, 57)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	br = Fn8437(m, l, l4, 57)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bt = Fn8437(m, l, l2, l3)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bv = Fn8440(m, l, d, 114)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto l
	}
b:
	t = 0
	goto c
g:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aS = aR & 252
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aS)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	aU = aT | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+55)) = uint8(aU)
	m.StepsLeft = b - 1
	Fn7342(m, d+448, d, 57)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aW = Fn8347(m, l0, l, l8, l6, l7, l9)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto d
	}
	y = 57
	m.StepsLeft = b - 1
	aY = Fn8437(m, l, d+y, y)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	a0 = Fn8437(m, l, l2, l3)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn6408(m, d, 114)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto h
l:
	e = d + 256
	m.StepsLeft = b - 1
	Fn7342(m, e, d, 114)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6408(m, d, 114)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aj = d + 448
	m.StepsLeft = b - 1
	Fn7338(m, e, e, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7338(m, e, e, 10795456)
	a = m.M
	b = m.StepsLeft
	f = d + 384
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	al = ak + bz
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(f)+4)))
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	ay = bP + (bQ + base.I64_extend_i32_u(base.B2i32(uint32(al) < uint32(ak))))
	*(*uint32)(unsafe.Add(a, uint32(e)+4)) = uint32(ay)
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	k = 32
	az = bR + (bS + int64(uint64(ay)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(az)
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	aA = bT + (bU + int64(uint64(az)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+12)) = uint32(aA)
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	aB = bV + (bW + int64(uint64(aA)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+16)) = uint32(aB)
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(f)+20)))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(e)+20)))
	aC = bX + (bY + int64(uint64(aB)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+20)) = uint32(aC)
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(f)+24)))
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+24)))
	aD = bZ + (b0 + int64(uint64(aC)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+24)) = uint32(aD)
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+28)))
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	aE = b1 + (b2 + int64(uint64(aD)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+28)) = uint32(aE)
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+32)))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+32)))
	aF = b3 + (b4 + int64(uint64(aE)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+32)) = uint32(aF)
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+36)))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+36)))
	aG = b5 + (b6 + int64(uint64(aF)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+36)) = uint32(aG)
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+40)))
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+40)))
	aH = b7 + (b8 + int64(uint64(aG)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+40)) = uint32(aH)
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+44)))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(e)+44)))
	aI = b9 + (ca + int64(uint64(aH)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+44)) = uint32(aI)
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(f)+48)))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(e)+48)))
	aJ = cb + (cc + int64(uint64(aI)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+48)) = uint32(aJ)
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(f)+52)))
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(e)+52)))
	aK = cd + (ce + int64(uint64(aJ)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e)+52)) = uint32(aK)
	m.StepsLeft = b - 1
	Fn7339(m, e, e, 10795520, base.I32_wrap_i64(int64(uint64(aK)>>(uint(k)%64))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6408(m, l1, 114)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+376)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(bB)
	cf = *(*int64)(unsafe.Add(a, uint32(d)+368))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(d)+360))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(d)+352))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(d)+344))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(d)+336))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(d)+328))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)+320))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cl
	q = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + (l1 + 57)
	s = e + q
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = int32(uint32(bD) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(r+1))) = uint8(bE)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	*(*uint8)(unsafe.Add(a, uint32(r+2))) = uint8(bF)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	*(*uint8)(unsafe.Add(a, uint32(r+3))) = uint8(bG)
	am = q + 4
	if am != 56 {
		q = am
		goto m
	}
	m.StepsLeft = b - 1
	Fn7341(m, aj)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7341(m, f)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7341(m, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	t = -1
	goto c
}
func Fn8422(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, i, h, j, ai, aj, ak, al, am, an, c, B, C, D, E, e int32
	var o, F, p, d, q, r, ao, G, H, ap, aq, ar, I, J, as, K int32
	var at, L, au, av, N, aw, ax, ay, O, P, Q, R, az, S, aA, T int32
	var s, f, aB, aC, U, V, W, t, aD, u, aE, aF, aG, aH, aI, l int32
	var aJ, aK, X, Y, aL, Z, aa, v, ab, w, x, y, n, ac, z, A int32
	var ad, aM, aN, aO, ae, aP, aQ, aR, aS, aT, aU, aV, af, aW, k, aX int32
	var aY, aZ, a0, ag int32
	var g int64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ah&1 != 0 {
		goto n
	}
	ag = 1
o:
	m.StepsLeft = b
	return ag
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	aZ = Fn8418(m, l0, -1, aX, 15, aY, i)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ag = aZ
	goto o
p:
	if l0 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto e
	}
	if j&2048 != 0 {
		goto q
	}
r:
	if j&49648 != 0 {
		goto s
	}
t:
	if j&1536 != 0 {
		goto u
	}
v:
	if j&6 != 0 {
		goto w
	}
x:
	if j&12288 == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if am == 0 {
		goto e
	}
c:
	an = m.G0
	c = an - 192
	m.G0 = c
	base.MemoryFill(m, c+88, int32(0), int32(104))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = g
	B = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		goto y
	}
	E = -1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	e = c + 48
	o = 13252832
	F = 0
	p = F
	d = F
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	r = -1
	ao = base.B2i32(q == r)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	if ao == base.B2i32(G != r) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	if H != -1 {
		goto B
	}
C:
	if q == r {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aq == q {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar != G {
		goto b
	}
i:
	I = o + p*40
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J != 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if K != 0 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if Q == 0 {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	if R != 0 {
		goto G
	}
H:
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if S == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aA = Fn6306(m, Q, S)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		s = I
		goto f
	}
b:
	T = d + 40
	if 3440 != T {
		p = p + 1
		d = T
		goto A
	}
	f = 0
g:
	if f != 0 {
		goto J
	}
	W = B
	t = 3824
K:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = W
	m.StepsLeft = b - 1
	aD = Fn18585(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, 4, f, c+88)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if u <= 0 {
		l = u
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aF != 2 {
		l = u
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	aH = Fn8415(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = aH
j:
	if 0 < l {
		goto L
	}
	X = l
M:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if Y != 0 {
		goto N
	}
O:
	m.G0 = c + 192
	k = X
d:
	m.StepsLeft = b
	return k
h:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8435140)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 147, af, af)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	k = -2
	goto d
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if Z != 0 {
		goto P
	}
Q:
	goto h
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai != 0 {
		goto c
	}
	goto r
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		goto c
	}
	goto t
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ak != 0 {
		goto c
	}
	goto v
w:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if al != 0 {
		goto c
	}
	goto x
y:
	E = D
	goto z
f:
	f = s
	goto g
I:
	s = o + d
	goto f
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ap&H == 0 {
		goto b
	}
	goto C
D:
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if J != as {
		goto b
	}
	s = I
	goto f
E:
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	switch at {
	case 0, 2:
	default:
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	if L == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	au = Fn6306(m, K, L)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	O = 0
	P = av
R:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	f = o + d
	goto g
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	if N == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	ax = Fn6306(m, aw, N)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+24))
	O = ay
	P = 0
	goto R
F:
	f = 0
	goto g
G:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if az != R {
		goto b
	}
	goto H
J:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = base.B2i32(aB != 0)
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if U != 0 {
		goto S
	}
	V = 3824
T:
	W = aC
	t = V
	goto K
S:
	V = U
	goto T
a:
	m.StepsLeft = b
	return 0
L:
	m.StepsLeft = b - 1
	aJ = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, 5, f, c+88)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = aJ
	goto M
N:
	m.StepsLeft = b - 1
	Fn11740(m, Y, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto O
U:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if base.B2i32(v == 0)|base.B2i32(v != ab) != 0 {
		z = v
		A = ab
		goto l
	}
	w = h + 1
	x = 8426844
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if n == 0 {
		z = n
		A = y
		goto l
	}
	ac = 1
	if n == y {
		w = w + ac
		x = x + ac
		goto V
	}
	z = n
	A = y
l:
	if z-A == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	aS = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, i)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	k = aS
	goto d
P:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+104))
	if aa != 0 {
		goto U
	}
	goto Q
W:
	if i != 0 {
		goto X
	}
m:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8714109)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 152, ae, ae)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	k = 0
	goto d
Y:
	m.StepsLeft = b - 1
	aQ = Fn8419(m, l0, -1, 51184, 1, 0, ad)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	k = aQ
	goto d
X:
	m.StepsLeft = b - 1
	ad = Fn8018(m, i)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ad != 0 {
		goto Y
	}
	goto m
	goto m
}
func Fn8663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, E, F, o, G, p, H, d, I, J, q, c, K, L, r int32
	var N, s, O, P, Q, t, i, j, k, l, R, S, T, U, u, V int32
	var v, W, X, Y, Z, aa, w, ab, ac, ad, ae, af, x, ag, ah, ai int32
	var aj, ak, y, al, z, n, am, an, ao, ap, A, aq, ar, as, at, au int32
	var B, av, aw, ax, C, ay, e, f, az, aA, D int32
	g = m.G0
	h = g + -64
	m.G0 = h
	if l6 != l2<<3 {
		goto d
	}
	p = 8
	H = l6<<(uint(p)%32) | int32(uint32(l6)>>(uint(p)%32))
	*(*uint16)(unsafe.Add(b, uint32(h)+60)) = uint16(H)
	m.StepsLeft = a - 1
	d = Fn8660(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	q = 0
	m.StepsLeft = a - 1
	c = Fn8447(m, l0, 8860868, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = q
g:
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633457)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 786691, s, s)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = r
	f = -1
b:
	m.StepsLeft = a - 1
	Fn8661(m, d)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8425(m, e)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	D = f
h:
	m.G0 = h - -64
	m.StepsLeft = a
	return D
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633457)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 786691, o, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		D = -1
		goto h
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	P = Fn8657(m, d, l5, 32, c, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < P {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633457)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 786691, C, C)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = c
	f = -1
	goto b
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	goto g
i:
	t = 0
	i = t
	j = t
	k = l2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	m.StepsLeft = a - 1
	R = Fn8657(m, d, l, l, l, l)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= 0 {
		goto k
	}
	v = 8
	W = i<<(uint(v)%32) | int32(uint32(i&65280)>>(uint(v)%32))
	*(*uint16)(unsafe.Add(b, uint32(h)+62)) = uint16(W)
	m.StepsLeft = a - 1
	X = Fn8658(m, d, g+-2, 2)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		goto l
	}
	m.StepsLeft = a - 1
	ac = Fn8658(m, d, l3, l4)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		goto m
	}
	m.StepsLeft = a - 1
	ah = Fn8658(m, d, g+-4, 2)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah <= 0 {
		goto n
	}
	z = 32
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = z
	n = j + z
	if uint32(l2) < uint32(n) {
		goto o
	}
	m.StepsLeft = a - 1
	ar = Fn8659(m, d, l1+j, g+-52)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 < ar {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633457)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 786691, B, B)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = c
	f = -1
	goto b
p:
	e = c
	f = 0
	goto b
k:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633457)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 786691, u, u)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = c
	f = -1
	goto b
l:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633457)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 786691, w, w)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = c
	f = -1
	goto b
m:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633457)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 786691, x, x)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = c
	f = -1
	goto b
n:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633457)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 786691, y, y)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = c
	f = -1
	goto b
c:
	if uint32(n) < uint32(l2) {
		i = i + 1
		j = n
		k = k - 32
		goto j
	}
	goto p
o:
	m.StepsLeft = a - 1
	am = Fn8659(m, d, g+-48, g+-52)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am <= 0 {
		goto q
	}
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, l1+j, g+-48, k)
	goto c
q:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633457)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 786691, A, A)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = c
	f = -1
	goto b
}
func Fn8720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ay, d, e, h, n, o, p, az, O, aA, q, k, P, Q, R int32
	var r, S, T, s, t, U, V, u, v, W, w, x, X, y, z, Y int32
	var Z, aa, ab, ac, ad, ae, af, aB, A, ag, ah, B, ai, C, D, aj int32
	var E, F, ak, G, H, al, am, I, J, an, aC, K, aD, aE, aF, aG int32
	var ao, aH, aI, aJ, ap, aq, aK, aL, aM, aN, ar, as, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, at, bc, au, i, L, N, bd, be, bf, j, bg, bh int32
	var l, bi, bj, g, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, av, aw, bB, ax, bC, bD, bE, bF, bG, c int32
	f = 0
	ay = m.G0
	d = ay - 96
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h != 0 {
		goto h
	}
	J = f
i:
	an = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if an == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(an)))
	K = aC
k:
	m.StepsLeft = b - 1
	aD = Fn6333(m, l0, l2, 128)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		c = f
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 912 {
		goto l
	}
	ao = 8832266
m:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ao
	m.StepsLeft = b - 1
	aH = Fn6342(m, l0, 8946252, d+80)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH <= 0 {
		c = f
		goto b
	}
	if l3 == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aJ == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = J
	ap = 0
	if ap < K {
		goto n
	}
	aq = ap
o:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aq + 2
	m.StepsLeft = b - 1
	aK = Fn6342(m, l0, 8987683, d - -64)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK <= 0 {
		c = f
		goto b
	}
	ar = 8852723
	as = 8852617
p:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	aP = Fn7182(m, l0, ar, aO, l2)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		c = f
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	aS = Fn7182(m, l0, as, aR, l2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		c = f
		goto b
	}
	if l3 == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	aV = Fn7182(m, l0, 8852600, aU, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		c = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	aY = Fn7182(m, l0, 8853532, aX, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		c = f
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = b - 1
	a1 = Fn7182(m, l0, 8853513, a0, l2)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		c = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	m.StepsLeft = b - 1
	a4 = Fn7182(m, l0, 8853521, a3, l2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		c = f
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	m.StepsLeft = b - 1
	a7 = Fn7182(m, l0, 8853502, a6, l2)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		c = f
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	m.StepsLeft = b - 1
	ba = Fn7182(m, l0, 8852633, a9, l2)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		c = f
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if at == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bc
r:
	if au <= 0 {
		goto d
	}
	i = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+76))
	N = 0
	if base.B2i32(L == N)|base.B2i32(i < N) != 0 {
		j = N
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if bd <= i {
		j = 0
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be+i<<2)))
	j = bf
e:
	m.StepsLeft = b - 1
	bg = Fn6333(m, l0, l2, 128)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto t
	}
	l = i + 3
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	m.StepsLeft = b - 1
	bi = Fn6342(m, l0, 8853352, d+32)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi <= 0 {
		goto u
	}
	g = 0
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	bl = Fn7182(m, l0, 8993003, bk, l2)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		c = g
		goto b
	}
	m.StepsLeft = b - 1
	bn = Fn6333(m, l0, l2, 128)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	m.StepsLeft = b - 1
	bp = Fn6342(m, l0, 8853325, d+16)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp <= 0 {
		c = g
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	bs = Fn7182(m, l0, 8993003, br, l2)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		c = g
		goto b
	}
	m.StepsLeft = b - 1
	bu = Fn6333(m, l0, l2, 128)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	bw = Fn6342(m, l0, 8853337, d)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw <= 0 {
		c = g
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	bz = Fn7182(m, l0, 8993003, by, l2)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		c = g
		goto b
	}
	av = l - 2
	aw = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if aw == 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bB
w:
	if av < ax {
		i = av
		goto s
	}
d:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD == 912 {
		goto x
	}
f:
	c = 1
b:
	m.G0 = d + 96
	m.StepsLeft = b
	return c
h:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = o - 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if az&4 != 0 {
		goto y
	}
	if o == 0 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(aB+p<<2)))
	ag = 0
	ah = 16
	B = int32(uint32(A) >> (uint(ah) % 32))
	if B != 0 {
		goto A
	}
	ai = ag
B:
	if B != 0 {
		goto C
	}
	C = A
D:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto E
	}
	aj = 0
F:
	if D != 0 {
		goto G
	}
	E = C
H:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto I
	}
	ak = 0
J:
	if F != 0 {
		goto K
	}
	G = E
L:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto M
	}
	al = 0
N:
	if H != 0 {
		goto O
	}
	am = G
P:
	I = p<<5 | base.B2i32(A != ag) | ai | aj | ak | al + base.B2i32(1 < uint32(am))
g:
	J = I
	goto i
y:
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < O {
		goto Q
	}
	ae = n
R:
	if o != 0 {
		goto S
	}
	af = 0
T:
	I = af
	goto g
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	q = aA
	k = p
	P = n
	Q = O
	R = n
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto V
	}
	r = -1
W:
	S = 0
	T = 16
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = int32(uint32(s) >> (uint(T) % 32))
	if t != 0 {
		goto X
	}
	U = S
Y:
	V = 0
	if t != 0 {
		goto Z
	}
	u = s
aa:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto ab
	}
	W = V
ac:
	if v != 0 {
		goto ad
	}
	w = u
ae:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto af
	}
	X = 0
ag:
	if x != 0 {
		goto ah
	}
	y = w
ai:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto aj
	}
	Y = 0
ak:
	if z != 0 {
		goto al
	}
	Z = y
am:
	if k != 0 {
		goto an
	}
	aa = U | base.B2i32(s != V) | W | X | Y + base.B2i32(1 < uint32(Z))
ao:
	ab = (r^-1)&32 + P + aa
	ac = 1
	ad = Q - ac
	if ad != 0 {
		q = q + 4
		k = k - ac
		P = ab
		Q = ad
		R = r
		goto U
	}
	ae = ab
	goto R
V:
	r = R
	goto W
X:
	U = T
	goto Y
Z:
	u = t
	goto aa
ab:
	W = 8
	goto ac
ad:
	w = v
	goto ae
af:
	X = 4
	goto ag
ah:
	y = x
	goto ai
aj:
	Y = 2
	goto ak
al:
	Z = z
	goto am
an:
	aa = S
	goto ao
S:
	af = ae
	goto T
z:
	I = 0
	goto g
A:
	ai = ah
	goto B
C:
	C = B
	goto D
E:
	aj = 8
	goto F
G:
	E = D
	goto H
I:
	ak = 4
	goto J
K:
	G = F
	goto L
M:
	al = 2
	goto N
O:
	am = H
	goto P
j:
	K = -1
	goto k
a:
	m.StepsLeft = b
	return 0
l:
	ao = 8795922
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = J
	m.StepsLeft = b - 1
	aM = Fn6342(m, l0, 8987627, d+48)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM <= 0 {
		c = f
		goto b
	}
	ar = 8852732
	as = 8852623
	goto p
n:
	aq = K
	goto o
q:
	au = -1
	goto r
t:
	c = 0
	goto b
u:
	c = 0
	goto b
v:
	ax = -1
	goto w
x:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+72))
	m.StepsLeft = b - 1
	bF = Fn8728(m, l0, 1, bE, l2)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		c = 0
		goto b
	}
	goto f
	goto f
}
func Fn8841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, K, c, L, N, x, O, f, P, Q, R, S, T, d, n, g int32
	var y, z, U, o, V, A, W, k, p, t, B, u, X, C, Y, D int32
	var Z, E, aa, F, ab, l, ac, G, ad, ae, af, H, ag, I, ah, q int32
	var ai, r, i, aj, v, ak, al, am, an, w, J, j, ao, s int32
	var e int64
	h = 0
	K = m.G0
	c = K - 112
	m.G0 = c
	if l0 == h {
		goto g
	}
	m.StepsLeft = a - 1
	f = Fn6295(m, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if f == 0 {
		s = h
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(b, uint32(Q)))
	if R == 1 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = h
c:
	m.G0 = c + 112
	m.StepsLeft = a
	return s
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8496185)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786690, x, x)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		s = h
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = j
	goto c
i:
	d = c + 48
	n = h
	g = f
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 58
	m.StepsLeft = a - 1
	z = Fn18577(m, g, y)
	b = m.M
	a = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if U == y {
		goto k
	}
	o = 0
l:
	if o == 0 {
		goto m
	}
	A = 0
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(A)
	W = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if W == A {
		goto n
	}
	k = o + 1
o:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(d)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(d))) = e
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 64
	p = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = p + g
	B = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if B == 0 {
		goto d
	}
	u = c + 40 + p
	X = B & 223
	*(*uint8)(unsafe.Add(b, uint32(u+8))) = uint8(X)
	C = int32(*(*uint8)(unsafe.Add(b, uint32(t+1))))
	if C == 0 {
		goto d
	}
	Y = C & 223
	*(*uint8)(unsafe.Add(b, uint32(u+9))) = uint8(Y)
	D = int32(*(*uint8)(unsafe.Add(b, uint32(t+2))))
	if D == 0 {
		goto d
	}
	Z = D & 223
	*(*uint8)(unsafe.Add(b, uint32(u+10))) = uint8(Z)
	E = p + 3
	if E != 63 {
		p = E
		goto p
	}
d:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	F = Fn6396(m, aa, c+40)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto q
	}
	l = 0
r:
	if n == 0 {
		goto s
	}
	if base.B2i32(l == 0)|base.B2i32(l == n) != 0 {
		q = n
		goto e
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, G, 8496185)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	m.StepsLeft = a - 1
	Fn11734(m, 15, 118, 8923882, c+16)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = G
	goto b
h:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if S != 0 {
		goto i
	}
	j = h
	goto b
t:
	if uint32(k) <= uint32(f) {
		j = q
		goto b
	}
	r = f
	i = q
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aj = Fn18585(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	v = Fn8840(m, l0, i, r)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if i == 0 {
		goto v
	}
	if v == i {
		w = i
		goto f
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8496185)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786691, 8758917, c)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = 0
	goto b
e:
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ai != 0 {
		n = q
		g = k
		goto j
	}
	goto t
n:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, H, 8496185)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	I = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 117, I, I)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = H
	goto b
k:
	o = z
	goto l
m:
	m.StepsLeft = a - 1
	V = Fn18585(m, g)
	b = m.M
	a = m.StepsLeft
	k = V + g
	goto o
q:
	ab = *(*int32)(unsafe.Add(b, uint32(F)))
	l = ab
	goto r
s:
	q = l
	goto e
w:
	j = w
	goto b
f:
	J = r + aj + 1
	if uint32(J) < uint32(k) {
		r = J
		i = w
		goto u
	}
	goto w
v:
	w = v
	goto f
}
func Fn9069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var u, G int32
	var v, H, k, I, l, J, K, L, N, n, w, O, b, x, P, Q int64
	var R, S, T, U, V, c, i, q, d, e, y, r, g, h, z, j int64
	var A, o, B, C, s, D, p, E, t, F int64
	base.MemoryFill(m, l0, int32(0), int32(432))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = l2
	u = l0 + 80
	m.StepsLeft = f - 1
	m.T0[l2].(func(*base.Module, int32, int32, int32))(m, u, u, l1)
	a = m.M
	f = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		m.StepsLeft = f
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 4335
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 4336
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+95)))
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	k = 16
	I = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	l = 24
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+91)))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+90)))
	n = 8
	w = 32
	O = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	b = v | (H<<(uint(k)%64) | I<<(uint(l)%64) | (J|(K<<(uint(k)%64)|L<<(uint(l)%64)|N<<(uint(n)%64)))<<(uint(w)%64) | O<<(uint(n)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	x = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	c = x | (P<<(uint(k)%64) | Q<<(uint(l)%64) | (R|(S<<(uint(k)%64)|T<<(uint(l)%64)|U<<(uint(n)%64)))<<(uint(w)%64) | V<<(uint(n)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = 4337
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = c
	q = 63
	d = 1
	e = x<<(uint(q)%64) | int64(uint64(b)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = e
	y = int64(uint64(c) >> (uint(d) % 64))
	r = -2233785415175766016
	g = y ^ (i-v&d)&r
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = g
	h = y<<(uint(q)%64) | int64(uint64(e)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = h
	z = int64(uint64(g) >> (uint(d) % 64))
	j = z ^ (i-e&d)&r
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = j
	A = e ^ h
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = A ^ b
	*(*int64)(unsafe.Add(a, uint32(l0)+296)) = b ^ e
	*(*int64)(unsafe.Add(a, uint32(l0)+288)) = c ^ g
	*(*int64)(unsafe.Add(a, uint32(l0)+264)) = b ^ h
	*(*int64)(unsafe.Add(a, uint32(l0)+256)) = c ^ j
	o = z<<(uint(q)%64) | int64(uint64(h)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = o ^ b
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = A
	B = g ^ j
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = B
	C = e ^ o
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = C
	s = h ^ o
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = c ^ B
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = b ^ C
	*(*int64)(unsafe.Add(a, uint32(l0)+280)) = b ^ s
	D = e ^ s
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = D
	p = (i-h&d)&r ^ int64(uint64(j)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = b ^ D
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = p ^ c
	E = p ^ g
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = E
	t = p ^ j
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+304)) = c ^ E
	*(*int64)(unsafe.Add(a, uint32(l0)+272)) = t ^ c
	F = t ^ g
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+336)) = F ^ c
	m.StepsLeft = f
	return
}
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ax, c, g, j, o, ay, p, d, z, A, q, B, C, D, r int32
	var k, az, E, aA, F, aB, s, G, H, I, J, l, K, L, aC, aD int32
	var N, O, P, t, aE, aF, e, aG, Q, aH, R, S, T, U, aI, V int32
	var W, X, aJ, Y, Z, aa, aK, ab, ac, aL, ad, ae, aM, af, ag, aN int32
	var ah, ai, aO, aP, aj, u, v, n, aQ, w, ak, f, al, am, aR, an int32
	var aS, ao, ap, aq, aT, aU, x, aV, aW, ar, as, aX, aY, y, h, aZ int32
	var a0, at, au, a1, a2, a3, av, a4, aw int32
	var a5, a6, a7, a8 int64
	i = 0
	ax = m.G0
	c = ax - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o&64 == i {
		goto e
	}
f:
	p = o & 7
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	d = p ^ 15
	if p == 0 {
		t = i
		goto c
	}
	z = 14
	A = z - d
	if uint32(A) <= uint32(z) {
		goto g
	}
	q = 0
h:
	B = q + 1
	C = 3
	D = B & C
	if uint32(C) <= uint32(q) {
		goto i
	}
	I = i
	J = d
j:
	l = J + l0
	K = I
	L = D
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aD)
	N = 1
	O = (K | aC) << 8
	P = L - N
	if P != 0 {
		l = l + N
		K = O
		L = P
		goto k
	}
	t = O
c:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aF)
	if l3 == t|aE {
		goto l
	}
	aw = -1
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return aw
e:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, g)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	q = A
	goto h
i:
	r = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = r + (l0 + d)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	E = 0
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(E)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	F = k + 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(E)
	s = r + 4
	if B&-4 != s {
		r = s
		goto n
	}
	G = 8
	H = (az<<16 | aB<<(uint(G)%32) | aA) << (uint(G) % 32)
	if D == 0 {
		t = H
		goto c
	}
	I = H
	J = s + d
	goto j
l:
	e = int32(uint32(l3) >> 4)
	if e != 0 {
		goto o
	}
	if l3 == 0 {
		goto d
	}
	u = l1
	v = l2
	n = l3
p:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l0, c, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	w = l0 + 16
	ak = 0
	if n != 1 {
		goto q
	}
	h = ak
r:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+h))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	at = aZ ^ a0
	*(*uint8)(unsafe.Add(a, uint32(v+h))) = uint8(at)
	au = w + h
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	a2 = a1 ^ at
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(a2)
s:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, w, w, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
d:
	av = 16 - d
	if av != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l0, c, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a5 ^ a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a7 ^ a8
	aw = 0
	goto m
o:
	m.StepsLeft = b - 1
	m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l1, l2, e, g, l0, l0+16)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	Q = l3 & 15
	if Q == 0 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	R = aH + e&255
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(R)
	S = 8
	T = int32(uint32(e) >> (uint(S) % 32))
	U = int32(uint32(R) >> (uint(S) % 32))
	if T|U == 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	V = aI + (U + T&255)
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(V)
	W = int32(uint32(e) >> 16)
	X = int32(uint32(V) >> 8)
	if W|X == 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	Y = aJ + (X + W&255)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(Y)
	Z = int32(uint32(e) >> 24)
	aa = int32(uint32(Y) >> 8)
	if Z|aa == 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	ab = aK + (Z + aa)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ab)
	ac = int32(uint32(ab) >> 8)
	if ac == 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	ad = ac + aL
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ad)
	ae = int32(uint32(ad) >> 8)
	if ae == 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	af = ae + aM
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(af)
	ag = int32(uint32(af) >> 8)
	if ag == 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	ah = ag + aN
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ah)
	ai = int32(uint32(ah) >> 8)
	if ai == 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aP = aO + ai
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aP)
a:
	aj = l3 & -16
	u = l1 + aj
	v = l2 + aj
	n = Q
	goto p
q:
	f = ak
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = v + f
	am = u + f
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = f + c
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = aR ^ aS
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ao)
	ap = l0 + f
	aq = ap + 16
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	aU = aT ^ ao
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(aU)
	x = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(am+x))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(an+x))))
	ar = aV ^ aW
	*(*uint8)(unsafe.Add(a, uint32(al+x))) = uint8(ar)
	as = ap + 17
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	aY = aX ^ ar
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(aY)
	y = f + 2
	if n&14 != y {
		f = y
		goto v
	}
	if n&1 == 0 {
		goto s
	}
	h = y
	goto r
t:
	base.MemoryFill(m, l0+d, int32(0), av)
	goto u
}
func Fn9745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var J, d, k, K, L, N, O, g, P, h, Q, R, S, l, T, n int32
	var U, o, V, W, p, X, q, Y, Z, aa, r, ab, s, ac, ad, ae int32
	var t, af, u, ag, v, ah, ai, w, aj, x, ak, i, j, y, z, A int32
	var B, al, am, an, ao, C, ap, D, aq, E, F, ar, as, at, f, au int32
	var av, aw, ax, ay, G, az, aA, aB, aC, aD, H, aE, e, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, c int32
	var I, aN, aO int64
	_, _, _ = L, Q, aF
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	switch k - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		g = k
	}
j:
	if g != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	h = 0
	m.StepsLeft = a - 1
	Q = Fn9743(m, l0, P, h, h, h)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	l = S
l:
	switch l {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
h:
	if l2 == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if uint32(l3) < uint32(Z) {
		goto o
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if uint32(l3) <= uint32(ad) {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, t, 8744363)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11734(m, 36, 106, u, u)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = 2
	c = t
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
i:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	L = m.T0[K].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(b, uint32(l0)+136))
		g = O
		goto j
	}
a:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, p, 8744363)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 193, q, q)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = p
	goto b
n:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, n, 8744363)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 192, o, o)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = n
	goto b
k:
	l = g
	goto l
d:
	v = 0
	if l4 == v {
		i = v
		goto e
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if uint32(l5) <= uint32(ah) {
		i = l5
		goto e
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, w, 8744363)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 184, x, x)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = w
	goto b
o:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, r, 8744363)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11734(m, 36, 124, s, s)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = 2
	c = r
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = 2
	j = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	z = y + j
	if uint32(z) <= uint32(j) {
		goto p
	}
	A = z
q:
	if y != 0 {
		goto r
	}
	B = 0
s:
	*(*int32)(unsafe.Add(b, uint32(l0)+124)) = B
	if l2 == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, l3, l4, i)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		E = 0
		F = 0
		goto f
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, C, 8744363)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 204, D, D)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = C
	goto b
p:
	A = j
	goto q
r:
	B = A
	goto s
f:
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	as = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	at = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	f = Fn9749(m, l0, d+12, ar, as, at, l1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if uint32(av) <= uint32(f) {
		goto u
	}
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8744363)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 189, G, G)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	aK = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn9750(m, l0, aK, f)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	c = base.B2i32(aM == 1)
	goto b
t:
	E = l4
	F = i
	goto f
v:
	aA = *(*int32)(unsafe.Add(b, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aA, f, E, F)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto c
	}
	H = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = H
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = H
	aE = m.G0
	e = aE - 16
	m.G0 = e
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 0
	I = 1000000000
	m.StepsLeft = a - 1
	aF = Fn18408(m, 0, I, e+8)
	b = m.M
	a = m.StepsLeft
	aN = *(*int64)(unsafe.Add(b, uint32(e)+8))
	aO = base.I64_div_u_s(aN, I)
	m.G0 = e + 16
	*(*int64)(unsafe.Add(b, uint32(l0)+104)) = aO
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	*(*int32)(unsafe.Add(b, uint32(l0)+120)) = aG
	aH = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if aH == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	aI = Fn9744(m, l0)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+128)) = aI
	goto c
u:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if uint32(f) <= uint32(aw) {
		goto v
	}
	goto g
	goto g
}
func Fn10018(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var ah, b, ai, k, l, w, x, y, c, n, z, aj, d, i, A, B int32
	var e, o, f, C, g, h, D, E, p, F, G, H, I, q, J, K int32
	var L, N, r, O, P, Q, R, s, S, T, U, V, t, W, X, Y int32
	var Z, u, aa, ab, ac, ad, v, ae, af, ag int32
	ah = m.G0
	b = ah - 16
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = ai
	l = 0
a:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(k) < 4 {
		goto b
	}
	w = 4
	x = k - w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + w
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	n = c & -2004318072
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.B2i32((int32(uint32(n)>>1)|int32(uint32(n)>>2)|int32(uint32(n)>>3))&c != z)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aj != 0 {
		ag = z
		goto c
	}
	d = 4
	i = 15
	A = c & i
	B = d - A
	e = 31
	o = B >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	f = -1
	C = o ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	g = l0 + l
	h = 8380421
	*(*int32)(unsafe.Add(a, uint32(g))) = C&B | o&(h-A)
	D = int32(uint32(c)>>(uint(d)%32)) & i
	E = d - D
	p = E >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	F = p ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g+d))) = F&E | p&(h-D)
	G = 8
	H = int32(uint32(c)>>(uint(G)%32)) & i
	I = d - H
	q = I >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	J = q ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g+G))) = J&I | q&(h-H)
	K = 12
	L = int32(uint32(c)>>(uint(K)%32)) & i
	N = d - L
	r = N >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	O = r ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g+K))) = O&N | r&(h-L)
	P = 16
	Q = int32(uint32(c)>>(uint(P)%32)) & i
	R = d - Q
	s = R >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	S = s ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g+P))) = S&R | s&(h-Q)
	T = 20
	U = int32(uint32(c)>>(uint(T)%32)) & i
	V = d - U
	t = V >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	W = t ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g+T))) = W&V | t&(h-U)
	X = 24
	Y = int32(uint32(c)>>(uint(X)%32)) & i
	Z = d - Y
	u = Z >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	aa = u ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g+X))) = aa&Z | u&(h-Y)
	ab = 28
	ac = int32(uint32(c) >> (uint(ab) % 32))
	ad = d - ac
	v = ad >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	ae = v ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(g+ab))) = ae&ad | v&(h-ac)
	af = l + 32
	if af != 1024 {
		k = x
		l = af
		goto a
	}
	ag = 1
c:
	m.StepsLeft = j
	return ag
b:
	m.StepsLeft = j
	return 0
}
func Fn10019(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var ad, b, ae, k, l, w, x, n, af, y, ag, c, z, A, ah, d int32
	var i, B, C, e, o, f, D, g, h, E, F, p, G, H, I, q int32
	var J, K, L, r, N, O, P, Q, s, R, S, T, t, U, V, W int32
	var u, X, Y, Z, v, aa, ab, ac int32
	ad = m.G0
	b = ad - 16
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = ae
	l = 0
a:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(k) < 3 {
		goto b
	}
	w = 3
	x = k - w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + w
	af = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	y = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
	c = af | ag<<16
	z = c & 9586980
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.B2i32((int32(uint32(z)>>1)|int32(uint32(z)>>(uint(y)%32)))&c != A)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah != 0 {
		ac = A
		goto c
	}
	d = 2
	i = 7
	B = c & i
	C = d - B
	e = 31
	o = C >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	f = -1
	D = o ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	g = l0 + l
	h = 8380419
	*(*int32)(unsafe.Add(a, uint32(g))) = D&C | o&(h-B)
	E = int32(uint32(c)>>3) & i
	F = d - E
	p = F >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	G = p ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g+4))) = G&F | p&(h-E)
	H = int32(uint32(c)>>6) & i
	I = d - H
	q = I >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	J = q ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g+8))) = J&I | q&(h-H)
	K = int32(uint32(c)>>9) & i
	L = d - K
	r = L >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	N = r ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	O = 12
	*(*int32)(unsafe.Add(a, uint32(g+O))) = N&L | r&(h-K)
	P = int32(uint32(c)>>(uint(O)%32)) & i
	Q = d - P
	s = Q >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	R = s ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(g+16))) = R&Q | s&(h-P)
	S = int32(uint32(c)>>15) & i
	T = d - S
	t = T >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	U = t ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(g+20))) = U&T | t&(h-S)
	V = int32(uint32(c)>>18) & i
	W = d - V
	u = W >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	X = u ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g+24))) = X&W | u&(h-V)
	Y = int32(uint32(c) >> 21)
	Z = d - Y
	v = Z >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	aa = v ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g+28))) = aa&Z | v&(h-Y)
	ab = l + 32
	if ab != 1024 {
		k = x
		l = ab
		goto a
	}
	ac = 1
c:
	m.StepsLeft = j
	return ac
b:
	m.StepsLeft = j
	return 0
}
func Fn10149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, j, c, z, ai, A, aj, ak, al, B, k, C, am, D, E, l int32
	var an, ao, ap, aq, F, n, G, ar, H, I, o, as, at, au, av, J int32
	var p, K, aw, L, N, q, ax, ay, az, aA, aB, aC, r, aD, s, O int32
	var t, P, aE, Q, R, e, aF, u, S, aG, aH, T, aI, aJ, aK, g int32
	var U, aL, V, v, W, aM, X, Y, f, aN, w, Z, aO, aP, aa, aQ int32
	var aR, aS, ab, ac, ad, ae, x, aT, aU, af, aV, aW, aX, aY, ag, aZ int32
	var a0, a1, a2, a3, y, ah, a4, a5, a6, a7, a8, d int32
	var i int64
	h = 0
	j = m.G0
	c = j + -64
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(z)+12))
	al = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if base.B2i32(l1 == h)|0 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 0 {
		goto d
	}
	k = l1
	C = B
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	am = Fn18578(m, 8468295, C)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto p
	}
	D = k + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		k = D
		C = E
		goto o
	}
d:
	l = 0
q:
	if l == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+36))
	m.StepsLeft = b - 1
	ap = Fn6706(m, l, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto e
	}
	d = h
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F == 0 {
		goto f
	}
	n = l1
	G = F
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ar = Fn18578(m, 8468195, G)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto s
	}
	H = n + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		n = H
		G = I
		goto r
	}
f:
	o = 0
t:
	if o == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int32)(unsafe.Add(a, uint32(as)+52))
	m.StepsLeft = b - 1
	au = Fn6706(m, o, at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto g
	}
	d = h
	goto b
p:
	l = k
	goto q
a:
	m.StepsLeft = b
	return 0
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto h
	}
	p = l1
	K = J
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aw = Fn18578(m, 8636545, K)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto v
	}
	L = p + 20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		p = L
		K = N
		goto u
	}
h:
	q = 0
w:
	if q == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	m.StepsLeft = b - 1
	aB = Fn6706(m, q, ay+aA)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto i
	}
	d = h
	goto b
s:
	o = n
	goto t
i:
	r = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aD == 0 {
		d = r
		goto b
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	if base.B2i32(l1 == s)|0 != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O == 0 {
		goto j
	}
	t = l1
	P = O
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aE = Fn18578(m, 8402738, P)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto y
	}
	Q = t + 20
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		t = Q
		P = R
		goto x
	}
j:
	e = 0
z:
	if e == 0 {
		g = s
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF != 5 {
		goto A
	}
	u = ak + al
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aG) < uint32(u) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	g = e
k:
	U = 2
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aL) < uint32(U) {
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V == 0 {
		goto l
	}
	v = l1
	W = V
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aM = Fn18578(m, 8415747, W)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto E
	}
	X = v + 20
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		v = X
		W = Y
		goto D
	}
l:
	f = 0
F:
	if f == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aN != 5 {
		goto G
	}
	w = ai + aj
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Z == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aO) < uint32(w) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Z
	ab = 1
	if g != 0 {
		goto I
	}
	ac = ab
J:
	ae = ab
	x = ac
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU != 0 {
		goto L
	}
	af = x
M:
	m.StepsLeft = b - 1
	aV = Fn10150(m, j+-40, af, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto m
	}
	if g != 0 {
		goto N
	}
O:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ae&base.B2i32(aY != 2) == 0 {
		d = r
		goto b
	}
m:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ag != 0 {
		goto P
	}
n:
	y = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ah == y {
		d = y
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.StepsLeft = b - 1
	Fn6408(m, ah, a5+a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = y
	goto b
v:
	q = p
	goto w
y:
	e = t
	goto z
A:
	d = 0
	goto b
B:
	g = 0
	goto k
C:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	T = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, T, 8485318)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
	m.StepsLeft = b - 1
	Fn11734(m, 57, 106, 8416675, j+-48)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = T
	goto b
c:
	ad = 0
	if g == ad {
		d = r
		goto b
	}
	ae = ad
	x = U
	goto K
E:
	f = v
	goto F
G:
	d = 0
	goto b
H:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, aa, 8485318)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	m.StepsLeft = b - 1
	Fn11734(m, 57, 106, 8416628, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = aa
	goto b
I:
	ac = 3
	goto J
L:
	af = x | 4
	goto M
N:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aX != 2 {
		goto m
	}
	goto O
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	m.StepsLeft = b - 1
	Fn6408(m, ag, a0+a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn10205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, g, r, h, J, K, L, N, s, O, c, n, P, t, u int32
	var Q, e, v, R, S, o, T, U, V, W, X, Y, i, w, Z, x int32
	var aa, ab, ac, p, ad, y, ae, z, af, j, ag, ah, ai, aj, ak, al int32
	var k, am, A, an, ao, B, ap, C, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, f, aA, aB, aC, aD, D, E, F, G, H, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, q, aS, aT, I int32
	_ = aA
	d = 0
	l = m.G0
	g = l + -64
	m.G0 = g
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(r)+148))
	if l3 == d {
		goto d
	}
	E = 1
	F = l2 << (uint(E) % 32)
	G = l3 - E
	H = l + -32
	m.StepsLeft = a - 1
	aE = Fn10205(m, l0, l1, F, G, l4, l5, H, 32)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		q = d
		goto c
	}
	m.StepsLeft = a - 1
	aG = Fn10205(m, l0, l1, F|1, G, l4, l5, g, 32)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		q = d
		goto c
	}
	aI = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	m.T0[aI].(func(*base.Module, int32, int32))(m, l5, 2)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(b, uint32(h)+24))
	m.StepsLeft = a - 1
	m.T0[aK].(func(*base.Module, int32, int32))(m, l5, l3)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, uint32(h)+32))
	m.StepsLeft = a - 1
	m.T0[aM].(func(*base.Module, int32, int32))(m, l5, l2)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(b, uint32(r)+152))
	aP = *(*int32)(unsafe.Add(b, uint32(aO)+16))
	m.StepsLeft = a - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, H, g, l6, l7)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	q = aQ
c:
	m.StepsLeft = a - 1
	Fn6408(m, l+-32, 32)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, g, 32)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	I = q
e:
	m.G0 = g - -64
	m.StepsLeft = a
	return I
d:
	J = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, l5, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, l5, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	O = m.G0
	c = O - 2272
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	P = *(*int32)(unsafe.Add(b, uint32(n)+144))
	t = *(*int32)(unsafe.Add(b, uint32(P)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = s
	u = *(*int32)(unsafe.Add(b, uint32(n)+152))
	Q = *(*int32)(unsafe.Add(b, uint32(u)+4))
	e = *(*int32)(unsafe.Add(b, uint32(n)+148))
	v = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	R = Fn6692(m, c+68, c+96, 2144)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto f
	}
	D = d
g:
	m.G0 = c + 2272
	I = base.B2i32(D != 0)
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	o = c + 32
	T = *(*int32)(unsafe.Add(b, uint32(e)+40))
	m.StepsLeft = a - 1
	m.T0[T].(func(*base.Module, int32, int32))(m, o, l5)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	m.T0[V].(func(*base.Module, int32, int32))(m, o, 5)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	m.T0[X].(func(*base.Module, int32, int32))(m, o, l5)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = s
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = c + 32
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, w, i)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = c + 2240
	m.StepsLeft = a - 1
	aa = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l1, w, x, 32)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, l5, i)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	ad = *(*int32)(unsafe.Add(b, uint32(p)+148))
	y = *(*int32)(unsafe.Add(b, uint32(ad)+28))
	ae = *(*int32)(unsafe.Add(b, uint32(p)+152))
	z = *(*int32)(unsafe.Add(b, uint32(ae)+12))
	af = *(*int32)(unsafe.Add(b, uint32(p)+144))
	j = *(*int32)(unsafe.Add(b, uint32(af)+12))
	m.StepsLeft = a - 1
	ag = Fn6687(m, c+68, j, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, l5, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	ak = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, x, j, aj, j)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		f = d
		goto b
	}
	k = 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 15 {
		goto j
	}
	if i != t<<1+2 {
		i = i + 1
		goto h
	}
	B = c - -64
	if B == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c+68)+12))
	*(*int32)(unsafe.Add(b, uint32(B))) = ap
	C = 1
l:
	if C == 0 {
		f = d
		goto b
	}
	aq = *(*int32)(unsafe.Add(b, uint32(e)+40))
	m.StepsLeft = a - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, c, l5)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	m.T0[as].(func(*base.Module, int32, int32))(m, c, 1)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	m.T0[au].(func(*base.Module, int32, int32))(m, c, l5)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+64))
	ax = *(*int32)(unsafe.Add(b, uint32(u)+20))
	m.StepsLeft = a - 1
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, c, c+96, aw, l6, l7)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = ay
b:
	m.StepsLeft = a - 1
	aA = Fn6696(m, c+68)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c+96, 2144)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c+2240, t)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	D = f
	goto g
j:
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, l5, k)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	an = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, A, j, A, j)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		k = k + 1
		goto i
	}
	f = d
	goto b
k:
	C = 0
	goto l
}
func Fn10256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, ak, c, al, v, i, w, am, x, y, j, an, ao, ap, z, A int32
	var k, B, aq, C, D, l, E, F, G, ar, as, H, n, I, at, J int32
	var K, o, au, av, aw, ax, ay, h, az, aA, L, N, aB, aC, O, aD int32
	var P, p, Q, aE, R, S, q, aF, aG, aH, T, r, U, aI, V, W int32
	var f, X, aJ, aK, aL, aM, Y, aN, aO, aP, aQ, Z, s, aa, aR, ab int32
	var ac, t, aS, aT, aU, aV, aW, ad, u, ae, aX, af, ag, g, ah, aY int32
	var aZ, ai, a0, a1, a2, a3, aj, a4, d int32
	var a5, a6 int64
	e = 0
	ak = m.G0
	c = ak - 192
	m.G0 = c
	base.MemoryFill(m, c+112, e, int32(80))
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = e
	if l0 == e {
		d = e
		goto b
	}
	if l1 == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(b, uint32(l1)))
	if al == 0 {
		goto o
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto f
	}
	i = l1
	w = v
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	am = Fn18578(m, 8660724, w)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto q
	}
	x = i + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		i = x
		w = y
		goto p
	}
f:
	j = 0
r:
	if j != 0 {
		goto s
	}
t:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto g
	}
	k = l1
	B = A
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aq = Fn18578(m, 8426529, B)
	b = m.M
	a = m.StepsLeft
	if aq == 0 {
		goto v
	}
	C = k + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		k = C
		B = D
		goto u
	}
g:
	l = 0
w:
	if l == 0 {
		goto h
	}
	E = c + 16
	F = 80
	base.MemoryFill(m, E, int32(0), F)
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = c + 112
	G = c + 108
	m.StepsLeft = a - 1
	ar = Fn6722(m, l, G, F)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = E
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	if H == 0 {
		goto i
	}
	n = l1
	I = H
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	at = Fn18578(m, 8479110, I)
	b = m.M
	a = m.StepsLeft
	if at == 0 {
		goto y
	}
	J = n + 20
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	if K != 0 {
		n = J
		I = K
		goto x
	}
i:
	o = 0
z:
	if o != 0 {
		goto A
	}
B:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn8425(m, aw)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn8447(m, ay, c+112, c+16)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = h
	if h == 0 {
		d = e
		goto b
	}
	if h == 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(b, uint32(h)+12))
	L = 1
	N = int32(uint32(aA)>>(uint(L)%32)) & L
D:
	if N == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8483773)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 183, O, O)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 192
	m.StepsLeft = a
	return d
n:
	d = 1
	goto b
o:
	d = 1
	goto b
c:
	d = 0
	goto b
q:
	j = i
	goto r
s:
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = c + 112
	m.StepsLeft = a - 1
	an = Fn6722(m, j, c+108, 80)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		d = e
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(c)+112)))
	if ap != 0 {
		goto E
	}
	z = 0
F:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = z
	goto t
a:
	m.StepsLeft = a
	return 0
E:
	a5 = *(*int64)(unsafe.Add(b, uint32(c)+112))
	a6 = *(*int64)(unsafe.Add(b, uint32(c)+117))
	if a5^3262370069832022360|(a6^13878393341560388) != 0 {
		goto c
	}
	z = 1
	goto F
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)))
	if P == 0 {
		goto j
	}
	p = l1
	Q = P
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aE = Fn18578(m, 8585771, Q)
	b = m.M
	a = m.StepsLeft
	if aE == 0 {
		goto H
	}
	R = p + 20
	S = *(*int32)(unsafe.Add(b, uint32(R)))
	if S != 0 {
		p = R
		Q = S
		goto G
	}
j:
	q = 0
I:
	if q != 0 {
		goto J
	}
K:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(b, uint32(l1)))
	if T == 0 {
		goto k
	}
	r = l1
	U = T
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aI = Fn18578(m, 8591157, U)
	b = m.M
	a = m.StepsLeft
	if aI == 0 {
		goto M
	}
	V = r + 20
	W = *(*int32)(unsafe.Add(b, uint32(V)))
	if W != 0 {
		r = V
		U = W
		goto L
	}
k:
	f = 0
N:
	if f == 0 {
		goto d
	}
	X = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = X
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11740(m, aJ, 8993003, X)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 0
	aL = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if aL == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if aM == 0 {
		goto d
	}
	Y = 0
	m.StepsLeft = a - 1
	aN = Fn6724(m, f, c+16, Y, c+12)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		d = Y
		goto b
	}
	aP = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = aP
	aQ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = aQ
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Z == 0 {
		goto l
	}
	s = l1
	aa = Z
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aR = Fn18578(m, 8749597, aa)
	b = m.M
	a = m.StepsLeft
	if aR == 0 {
		goto P
	}
	ab = s + 20
	ac = *(*int32)(unsafe.Add(b, uint32(ab)))
	if ac != 0 {
		s = ab
		aa = ac
		goto O
	}
l:
	t = 0
Q:
	if t != 0 {
		goto R
	}
S:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ad == 0 {
		goto m
	}
	u = l1
	ae = ad
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aX = Fn18578(m, 8631624, ae)
	b = m.M
	a = m.StepsLeft
	if aX == 0 {
		goto U
	}
	af = u + 20
	ag = *(*int32)(unsafe.Add(b, uint32(af)))
	if ag != 0 {
		u = af
		ae = ag
		goto T
	}
m:
	g = 0
V:
	if g == 0 {
		goto e
	}
	ah = c + 112
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = ah
	aY = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn11740(m, aY, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ai = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = ai
	a0 = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if a0 == ai {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if a1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	a2 = Fn6722(m, g, c+108, 80)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	aj = Fn6295(m, ah)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = aj
	if aj == 0 {
		d = 0
		goto b
	}
e:
	d = 1
	goto b
v:
	l = k
	goto w
y:
	o = n
	goto z
A:
	m.StepsLeft = a - 1
	au = Fn6722(m, o, G, 80)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		d = e
		goto b
	}
	goto B
C:
	N = 0
	goto D
H:
	q = p
	goto I
J:
	m.StepsLeft = a - 1
	aF = Fn6709(m, q, c+16)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = aH
	goto K
M:
	f = r
	goto N
P:
	t = s
	goto Q
R:
	m.StepsLeft = a - 1
	aS = Fn6709(m, t, c+16)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		d = 0
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	aV = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aW = aU&254 | base.B2i32(aV != 0)
	*(*uint8)(unsafe.Add(b, uint32(l0)+12)) = uint8(aW)
	goto S
U:
	g = u
	goto V
}
func Fn11225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, D, b, E, i, t, F, G, H, h, u, I, v, J, K, L int32
	var N, O, P, j, Q, e, l, w, n, R, S, T, U, V, W, x int32
	var X, Y, o, Z, aa, y, ab, p, ac, ad, ae, af, g, q, k, ag int32
	var z, d, A, ah, ai, B, aj, ak, al, am, an, ao, ap, r, s, aq int32
	var ar, as, at, au, av, aw, ax, ay, C, az, aA int64
	f = 0
	D = m.G0
	b = D - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	E = m.G0
	i = E - 16
	m.G0 = i
	m.StepsLeft = c - 1
	t = Fn11737(m, 24, 8993003, f)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t != 0 {
		goto f
	}
	h = f
g:
	m.G0 = i + 16
	if h == 0 {
		goto h
	}
	u = b + 216
	if u != 0 {
		goto i
	}
j:
	v = b + 212
	J = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if v != 0 {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+212))
	m.StepsLeft = c - 1
	N = Fn6568(m, L)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 408 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+216))
	j = 0
	Q = m.G0
	e = Q - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	l = e + 12
	w = e + 8
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if n == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if w == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = S
b:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch T - 6 {
	case 0:
		goto n
	default:
		p = j
	case 10:
		goto o
	}
d:
	m.G0 = e + 16
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 3296595
p:
	m.StepsLeft = c - 1
	Fn7402(m, h)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = b + 32
	q = b + 160
	k = 0
	if base.B2i32(q == k)|k == k {
		goto q
	}
	z = k
r:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8660764
	d = b + 8
	A = 8803199
	m.StepsLeft = c - 1
	ah = Fn18585(m, A)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8660625
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = as
	B = 8553720
	m.StepsLeft = c - 1
	aj = Fn18585(m, B)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8656010
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	at = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8772219
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8665746
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	ax = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = an
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aA
	m.StepsLeft = c - 1
	ao = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, g, l3)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	r = ao
	s = f
e:
	m.StepsLeft = c - 1
	Fn7402(m, s)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		m.G0 = b + 224
		m.StepsLeft = c
		return r
	}
a:
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c - 1
	G = Fn6659(m, i+12, b+220, l1, 13231764, l4, l5)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto g
h:
	r = 1
	s = f
	goto e
i:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	goto j
s:
	r = 0
	s = h
	goto e
k:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	goto l
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+212))
	m.StepsLeft = c - 1
	ad = Fn6567(m, b+160, 50, ac, 0)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < ad {
		goto p
	}
	goto s
m:
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto b
o:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = c - 1
	o = Fn6998(m, 0, e+4, Y)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if o != 0 {
		goto t
	}
	y = j
u:
	m.StepsLeft = c - 1
	Fn8046(m, o)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = y
	goto d
n:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = c - 1
	V = Fn6568(m, U)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = base.B2i32(V == 1172)
	goto d
t:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = base.B2i32(aa == 1172)
	goto u
q:
	m.StepsLeft = c - 1
	ag = Fn18585(m, q)
	a = m.M
	c = m.StepsLeft
	z = ag
	goto r
}
func Fn11639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, J, K, L, s, t, u, f, g, p, v, i, N, O, P int32
	var w, Q, R, S, T, U, x, y, k, h, j, q, z, V, W, l int32
	var A, X, Y, Z, aa, ab, n, B, r, o, ac, C, D, E, ad, ae int32
	var af, ag, ah, ai, F, G, aj, ak, al, H, am, an, ao, ap, d, aq int32
	var ar, I, as int32
	e = -1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	J = *(*int32)(unsafe.Add(b, uint32(c)+500))
	if J == 0 {
		d = e
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+496))
	if K == 0 {
		d = e
		goto a
	}
	if l2 != 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+708))
	if ac <= 0 {
		goto g
	}
	C = c + 676
	D = c + 504
	E = *(*int32)(unsafe.Add(b, uint32(c)+708))
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ad != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	ag = Fn9018(m, D, C, l1, E)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		d = e
		goto a
	}
i:
	ai = *(*int32)(unsafe.Add(b, uint32(c)+708))
	*(*int32)(unsafe.Add(b, uint32(c)+708)) = 0
	F = ai
j:
	G = *(*int32)(unsafe.Add(b, uint32(c)+712))
	if 0 < G {
		goto k
	}
l:
	al = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if al == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	ao = Fn9020(m, c+504, c+660, 16)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != 1 {
		d = e
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c)+500)) = 0
	d = F
a:
	m.StepsLeft = a
	return d
n:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8535243)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	I = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 162, I, I)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
f:
	if l1 == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+708))
	s = l1 + L
	t = 0
	u = s - l2
	if base.B2i32(s != l2)&base.B2i32(t < l3)&(base.B2i32(uint32(u) < uint32(l3))|base.B2i32(uint32(t-l3) < uint32(u))) != 0 {
		goto n
	}
	f = c + 676
	g = c + 708
p:
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	if p <= 0 {
		goto q
	}
	v = p + f
	i = 16 - p
	if uint32(l3) < uint32(i) {
		goto r
	}
	if i != 0 {
		goto s
	}
t:
	if l1 == 0 {
		goto u
	}
	w = c + 504
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if Q != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	T = Fn9018(m, w, f, l1, 16)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		d = e
		goto a
	}
d:
	x = 0
	*(*int32)(unsafe.Add(b, uint32(g))) = x
	if l1 != 0 {
		goto w
	}
	y = x
x:
	k = y
	h = l2 + i
	j = l3 - i
	q = 16
y:
	if uint32(j) < 16 {
		goto z
	}
	if k == 0 {
		goto A
	}
	l = j & -16
	A = c + 504
	X = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if X != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	aa = Fn9018(m, A, h, k, l)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		d = e
		goto a
	}
	n = l
e:
	B = h + n
	r = q + n
C:
	o = j & 15
	if o == 0 {
		d = r
		goto a
	}
	if o != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(b, uint32(g))) = o
	m.StepsLeft = a
	return r
o:
	f = c + 692
	g = c + 712
	goto p
q:
	k = l1
	h = l2
	j = l3
	q = 0
	goto y
r:
	if l3 != 0 {
		goto F
	}
G:
	N = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = N + l3
	m.StepsLeft = a
	return 0
F:
	base.MemoryCopy(m, v, l2, l3)
	goto G
s:
	base.MemoryCopy(m, v, l2, i)
	goto t
u:
	m.StepsLeft = a - 1
	O = Fn9016(m, c+504, f, 16)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto d
	}
	d = e
	goto a
b:
	m.StepsLeft = a
	return 0
v:
	m.StepsLeft = a - 1
	R = Fn9017(m, w, f, l1, 16)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto d
	}
	d = e
	goto a
w:
	y = l1 + 16
	goto x
z:
	B = h
	r = q
	goto C
A:
	z = j & -16
	m.StepsLeft = a - 1
	V = Fn9016(m, c+504, h, z)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		n = z
		goto e
	}
	d = e
	goto a
B:
	m.StepsLeft = a - 1
	Y = Fn9017(m, A, h, k, l)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		n = l
		goto e
	}
	d = e
	goto a
D:
	base.MemoryCopy(m, f, B, o)
	goto E
g:
	F = 0
	goto j
h:
	m.StepsLeft = a - 1
	ae = Fn9017(m, D, C, l1, E)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		goto i
	}
	d = e
	goto a
k:
	m.StepsLeft = a - 1
	aj = Fn9016(m, c+504, c+692, G)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+712)) = 0
	goto l
m:
	H = *(*int32)(unsafe.Add(b, uint32(c)+720))
	if H < 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn9019(m, c+504, c+660, H)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am != 0 {
		d = e
		goto a
	}
	goto c
	goto c
}
func Fn11848(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var at, bx, o, f, by, R, au, bz, bA, av, bB, aw, ax, ay, L, c int32
	var d, N, e, w, g, v, n, az, bC, x, S, aA, bD, bE, p, aB int32
	var T, aC, aD, y, aE, bF, bG, aF, U, aG, aH, bH, V, aI, bI, z int32
	var W, aJ, bJ, bK, q, aK, X, aL, aM, A, aN, bL, bM, aO, Y, aP int32
	var aQ, bN, Z, O, bO, bP, bQ, aR, bR, B, aa, aS, bS, bT, r, aT int32
	var ab, aU, aV, C, aW, bU, bV, aX, ac, aY, aZ, bW, ad, bX, D, ae int32
	var a0, bY, bZ, s, a1, af, a2, a3, E, a4, b0, b1, a5, ag, a6, a7 int32
	var b2, ah, b3, a8, F, ai, a9, b4, b5, t, ba, aj, bb, bc, G, bd int32
	var b6, b7, be, ak, bf, bg, b8, al, P, b9, ca, cb, H, cc, cd, ce int32
	var cf, bh, cg, ch, ci, I, am, bi, cj, ck, u, bj, an, bk, bl, J int32
	var bm, cl, cm, bn, ao, bo, bp, cn, ap, co, aq, bq, br, h, i, j int32
	var k, l, bs, cp, cq, bt, K, ar, cr, cs, ct, Q, bu, cu, bv, cv int32
	var bw, as int32
	at = 0
	bx = m.G0
	o = bx - 1024
	m.G0 = o
	m.StepsLeft = a - 1
	f = Fn6253(m, 7636)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	R = at
	au = at
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bz = Fn6331(m, l0, o, 1024)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz <= 0 {
		goto J
	}
	if R != 0 {
		goto K
	}
L:
	ax = 1
M:
	ay = 0
	L = ax
	c = R
	d = o
	N = ay
	e = ay
	w = o
	g = au
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = N + o
	n = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if int32(1)<<(uint(n)%32)&9217 != 0 {
		goto O
	}
	az = 0
P:
	if az == 0 {
		goto Q
	}
	switch L - 2 {
	case 0:
		goto R
	default:
		aq = c
	case 2:
		goto S
	}
q:
	if N != 0 {
		R = aq
		au = g
		goto I
	}
J:
	m.StepsLeft = a - 1
	Fn6268(m, f)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if f == 0 {
		goto T
	}
	cq = *(*int32)(unsafe.Add(b, uint32(f)))
	bt = cq
U:
	if bt <= 0 {
		as = f
		goto r
	}
	K = 0
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 0
	if base.B2i32(f == ar)|base.B2i32(K < ar) != 0 {
		Q = ar
		goto s
	}
	cr = *(*int32)(unsafe.Add(b, uint32(f)))
	if cr <= K {
		Q = 0
		goto s
	}
	cs = *(*int32)(unsafe.Add(b, uint32(f)+4))
	ct = *(*int32)(unsafe.Add(b, uint32(cs+K<<2)))
	Q = ct
s:
	if Q == 0 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if bu == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn6268(m, bu)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
t:
	bv = K + 1
	if f == 0 {
		goto W
	}
	cv = *(*int32)(unsafe.Add(b, uint32(f)))
	bw = cv
X:
	if bv < bw {
		K = bv
		goto V
	}
	as = f
r:
	m.G0 = o + 1024
	m.StepsLeft = a
	return as
p:
	as = 0
	goto r
a:
	m.StepsLeft = a
	return 0
K:
	av = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	if uint32(av) <= 127 {
		goto Y
	}
	aw = 0
Z:
	if aw != 0 {
		ax = 3
		goto M
	}
	goto L
Y:
	bB = int32(*(*uint16)(unsafe.Add(b, uint32(av<<1)+uint32(_consts[74]))))
	aw = base.B2i32(8&bB != 0)
	goto Z
b:
	bs = 1
	L = h
	c = i
	d = j
	N = N + bs
	e = k
	w = w + bs
	g = l
	goto N
u:
	h = 3
	i = bq
	j = br
	k = 0
	l = g
	goto b
S:
	I = d
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if am == 0 {
		goto v
	}
	if am == 34 {
		goto ab
	}
	m.StepsLeft = a - 1
	ck = Fn6279(m, base.I32_extend8_s(am), 8)
	b = m.M
	a = m.StepsLeft
	if ck == 0 {
		u = I
		goto w
	}
	I = I + 1
	goto aa
i:
	m.StepsLeft = a - 1
	Fn6264(m, f, 7634)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto p
x:
	cc = *(*int32)(unsafe.Add(b, uint32(H)))
	m.StepsLeft = a - 1
	Fn11740(m, cc, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(b, uint32(H)+4))
	m.StepsLeft = a - 1
	Fn11740(m, ce, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if bh != 0 {
		goto ac
	}
ad:
	m.StepsLeft = a - 1
	Fn11740(m, H, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto i
O:
	az = base.B2i32(uint32(n) <= 13)
	goto P
Q:
	switch L - 1 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	default:
		h = L
		i = c
		j = d
		k = e
		l = g
		goto b
	}
ak:
	h = 4
	i = c
	j = d
	k = e
	l = g
	goto b
ai:
	if n == 34 {
		goto al
	}
	a8 = 5
am:
	h = a8
	i = c
	j = d
	k = e
	l = g
	goto b
ah:
	switch n - 34 {
	case 0:
		h = 5
		i = c
		j = d
		k = e
		l = g
		goto b
	default:
		goto ak
	case 6:
		goto an
	case 25:
		goto ao
	}
ag:
	if n != 61 {
		goto ap
	}
	bR = 0
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(bR)
	B = d
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aa == 0 {
		goto y
	}
	if aa == 34 {
		goto ar
	}
	m.StepsLeft = a - 1
	bT = Fn6279(m, base.I32_extend8_s(aa), 8)
	b = m.M
	a = m.StepsLeft
	if bT == 0 {
		r = B
		goto z
	}
	B = B + 1
	goto aq
aj:
	if n != 41 {
		goto as
	}
	aR = g
at:
	h = aR
	i = c
	j = d
	k = e
	l = g
	goto b
af:
	aI = n - 40
	if aI != 0 {
		goto au
	}
	h = 6
	i = c
	j = d
	k = e
	l = 2
	goto b
ae:
	if n != 58 {
		goto av
	}
	bC = 0
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(bC)
	x = d
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if S == 0 {
		goto A
	}
	if S == 34 {
		goto ax
	}
	m.StepsLeft = a - 1
	bE = Fn6279(m, base.I32_extend8_s(S), 8)
	b = m.M
	a = m.StepsLeft
	if bE == 0 {
		p = x
		goto B
	}
	x = x + 1
	goto aw
av:
	h = 1
	i = c
	j = d
	k = e
	l = g
	goto b
j:
	h = 2
	i = c
	j = w + 1
	k = V
	l = g
	goto b
c:
	V = 0
	goto j
B:
	m.StepsLeft = a - 1
	aB = Fn18585(m, p)
	b = m.M
	a = m.StepsLeft
	if aB <= 0 {
		goto c
	}
	T = p + aB
	aC = T - 1
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if aD != 34 {
		goto ay
	}
	aG = aC
	aH = T
az:
	if aH-2 == p {
		goto c
	}
	bH = 0
	*(*uint8)(unsafe.Add(b, uint32(aG))) = uint8(bH)
	V = p
	goto j
A:
	goto c
ax:
	aA = x + 1
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if bD == 0 {
		goto A
	}
	p = aA
	goto B
ay:
	y = T - 2
	aE = aD
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bF = Fn6279(m, base.I32_extend8_s(aE), 8)
	b = m.M
	a = m.StepsLeft
	if bF == 0 {
		goto aB
	}
	bG = 0
	*(*uint8)(unsafe.Add(b, uint32(y+1))) = uint8(bG)
	if uint32(y) < uint32(p) {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	U = y - 1
	if aF != 34 {
		y = U
		aE = aF
		goto aA
	}
	aG = U + 1
	aH = U + 2
	goto az
aB:
	V = p
	goto j
au:
	if aI != 19 {
		h = 2
		i = c
		j = d
		k = e
		l = g
		goto b
	}
	bI = 0
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(bI)
	z = d
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if W == 0 {
		goto C
	}
	if W == 34 {
		goto aD
	}
	m.StepsLeft = a - 1
	bK = Fn6279(m, base.I32_extend8_s(W), 8)
	b = m.M
	a = m.StepsLeft
	if bK == 0 {
		q = z
		goto D
	}
	z = z + 1
	goto aC
k:
	m.StepsLeft = a - 1
	O = Fn11853(m, e, Z)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if O == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	bP = Fn6261(m, f, O)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		H = O
		goto x
	}
	bq = O
	br = w + 1
	goto u
d:
	Z = 0
	goto k
D:
	m.StepsLeft = a - 1
	aK = Fn18585(m, q)
	b = m.M
	a = m.StepsLeft
	if aK <= 0 {
		goto d
	}
	X = q + aK
	aL = X - 1
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if aM != 34 {
		goto aE
	}
	aP = aL
	aQ = X
aF:
	if aQ-2 == q {
		goto d
	}
	bN = 0
	*(*uint8)(unsafe.Add(b, uint32(aP))) = uint8(bN)
	Z = q
	goto k
C:
	goto d
aD:
	aJ = z + 1
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if bJ == 0 {
		goto C
	}
	q = aJ
	goto D
aE:
	A = X - 2
	aN = aM
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bL = Fn6279(m, base.I32_extend8_s(aN), 8)
	b = m.M
	a = m.StepsLeft
	if bL == 0 {
		goto aH
	}
	bM = 0
	*(*uint8)(unsafe.Add(b, uint32(A+1))) = uint8(bM)
	if uint32(A) < uint32(q) {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	Y = A - 1
	if aO != 34 {
		A = Y
		aN = aO
		goto aG
	}
	aP = Y + 1
	aQ = Y + 2
	goto aF
aH:
	Z = q
	goto k
as:
	aR = 6
	goto at
ap:
	h = 3
	i = c
	j = d
	k = e
	l = g
	goto b
l:
	h = 4
	i = c
	j = w + 1
	k = ad
	l = g
	goto b
e:
	ad = 0
	goto l
z:
	m.StepsLeft = a - 1
	aT = Fn18585(m, r)
	b = m.M
	a = m.StepsLeft
	if aT <= 0 {
		goto e
	}
	ab = r + aT
	aU = ab - 1
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if aV != 34 {
		goto aI
	}
	aY = aU
	aZ = ab
aJ:
	if aZ-2 == r {
		goto e
	}
	bW = 0
	*(*uint8)(unsafe.Add(b, uint32(aY))) = uint8(bW)
	ad = r
	goto l
y:
	goto e
ar:
	aS = B + 1
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if bS == 0 {
		goto y
	}
	r = aS
	goto z
aI:
	C = ab - 2
	aW = aV
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bU = Fn6279(m, base.I32_extend8_s(aW), 8)
	b = m.M
	a = m.StepsLeft
	if bU == 0 {
		goto aL
	}
	bV = 0
	*(*uint8)(unsafe.Add(b, uint32(C+1))) = uint8(bV)
	if uint32(C) < uint32(r) {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ac = C - 1
	if aX != 34 {
		C = ac
		aW = aX
		goto aK
	}
	aY = ac + 1
	aZ = ac + 2
	goto aJ
aL:
	ad = r
	goto l
an:
	h = 6
	i = c
	j = d
	k = e
	l = 4
	goto b
ao:
	bX = 0
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(bX)
	D = d
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ae == 0 {
		goto E
	}
	if ae == 34 {
		goto aN
	}
	m.StepsLeft = a - 1
	bZ = Fn6279(m, base.I32_extend8_s(ae), 8)
	b = m.M
	a = m.StepsLeft
	if bZ == 0 {
		s = D
		goto F
	}
	D = D + 1
	goto aM
m:
	m.StepsLeft = a - 1
	Fn11854(m, c, e, ah)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bq = c
	br = v + 1
	goto u
f:
	ah = 0
	goto m
F:
	m.StepsLeft = a - 1
	a1 = Fn18585(m, s)
	b = m.M
	a = m.StepsLeft
	if a1 <= 0 {
		goto f
	}
	af = s + a1
	a2 = af - 1
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if a3 != 34 {
		goto aO
	}
	a6 = a2
	a7 = af
aP:
	if a7-2 == s {
		goto f
	}
	b2 = 0
	*(*uint8)(unsafe.Add(b, uint32(a6))) = uint8(b2)
	ah = s
	goto m
E:
	goto f
aN:
	a0 = D + 1
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if bY == 0 {
		goto E
	}
	s = a0
	goto F
aO:
	E = af - 2
	a4 = a3
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	b0 = Fn6279(m, base.I32_extend8_s(a4), 8)
	b = m.M
	a = m.StepsLeft
	if b0 == 0 {
		goto aR
	}
	b1 = 0
	*(*uint8)(unsafe.Add(b, uint32(E+1))) = uint8(b1)
	if uint32(E) < uint32(s) {
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	ag = E - 1
	if a5 != 34 {
		E = ag
		a4 = a5
		goto aQ
	}
	a6 = ag + 1
	a7 = ag + 2
	goto aP
aR:
	ah = s
	goto m
al:
	a8 = 4
	goto am
R:
	F = d
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ai == 0 {
		goto G
	}
	if ai == 34 {
		goto aT
	}
	m.StepsLeft = a - 1
	b5 = Fn6279(m, base.I32_extend8_s(ai), 8)
	b = m.M
	a = m.StepsLeft
	if b5 == 0 {
		t = F
		goto H
	}
	F = F + 1
	goto aS
n:
	m.StepsLeft = a - 1
	P = Fn11853(m, e, al)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	ca = Fn6261(m, f, P)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		aq = P
		goto q
	}
	H = P
	goto x
g:
	al = 0
	goto n
H:
	m.StepsLeft = a - 1
	ba = Fn18585(m, t)
	b = m.M
	a = m.StepsLeft
	if ba <= 0 {
		goto g
	}
	aj = t + ba
	bb = aj - 1
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(bb))))
	if bc != 34 {
		goto aU
	}
	bf = bb
	bg = aj
aV:
	if bg-2 == t {
		goto g
	}
	b8 = 0
	*(*uint8)(unsafe.Add(b, uint32(bf))) = uint8(b8)
	al = t
	goto n
G:
	goto g
aT:
	a9 = F + 1
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(a9))))
	if b4 == 0 {
		goto G
	}
	t = a9
	goto H
aU:
	G = aj - 2
	bd = bc
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	b6 = Fn6279(m, base.I32_extend8_s(bd), 8)
	b = m.M
	a = m.StepsLeft
	if b6 == 0 {
		goto aX
	}
	b7 = 0
	*(*uint8)(unsafe.Add(b, uint32(G+1))) = uint8(b7)
	if uint32(G) < uint32(t) {
		goto g
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	ak = G - 1
	if be != 34 {
		G = ak
		bd = be
		goto aW
	}
	bf = ak + 1
	bg = ak + 2
	goto aV
aX:
	al = t
	goto n
ac:
	m.StepsLeft = a - 1
	Fn6264(m, bh, 7637)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ad
o:
	m.StepsLeft = a - 1
	Fn11854(m, c, e, ap)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aq = c
	goto q
h:
	ap = 0
	goto o
w:
	m.StepsLeft = a - 1
	bj = Fn18585(m, u)
	b = m.M
	a = m.StepsLeft
	if bj <= 0 {
		goto h
	}
	an = u + bj
	bk = an - 1
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if bl != 34 {
		goto aY
	}
	bo = bk
	bp = an
aZ:
	if bp-2 == u {
		goto h
	}
	cn = 0
	*(*uint8)(unsafe.Add(b, uint32(bo))) = uint8(cn)
	ap = u
	goto o
v:
	goto h
ab:
	bi = I + 1
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if cj == 0 {
		goto v
	}
	u = bi
	goto w
aY:
	J = an - 2
	bm = bl
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cl = Fn6279(m, base.I32_extend8_s(bm), 8)
	b = m.M
	a = m.StepsLeft
	if cl == 0 {
		goto a1
	}
	cm = 0
	*(*uint8)(unsafe.Add(b, uint32(J+1))) = uint8(cm)
	if uint32(J) < uint32(u) {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	ao = J - 1
	if bn != 34 {
		J = ao
		bm = bn
		goto a0
	}
	bo = ao + 1
	bp = ao + 2
	goto aZ
a1:
	ap = u
	goto o
T:
	bt = -1
	goto U
W:
	bw = -1
	goto X
}
func Fn12067(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, c, y, z, A, B, o, n, C, D, p, E, q, f, F int32
	var G, H, I, J, K, L, r, N, O, P, Q, s, d, R, t, S int32
	var T, U, V, u, W, v, X, h, Y, Z, i, aa, ab, g, ac, w int32
	var ad, ae, j, af, ag, ah, k, ai, aj, ak, al, x, am, an, ao, ap int32
	l = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e+-48))) = e + -12
	*(*int32)(unsafe.Add(a, uint32(e+-44))) = e + -20
	*(*int32)(unsafe.Add(a, uint32(e+-40))) = e + -28
	*(*int32)(unsafe.Add(a, uint32(c))) = e + -16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + -24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + -4
	m.StepsLeft = b - 1
	z = Fn710(m, y, 8943665, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	o = 0
	m.StepsLeft = b - 1
	n = Fn11815(m, B, o, 8993003, o, 3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	m.StepsLeft = b - 1
	f = Fn8409(m, n, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn7949(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	K = Fn12068(m, f, I, J, e+-32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	r = e + -36
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	P = Fn7950(m, f, 0, r, N, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	d = Fn5014(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	t = d + 16
	S = *(*int32)(unsafe.Add(a, uint32(c)+48))
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	U = Fn7950(m, f, t, r, S, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn5019(m, d, 1, h, 24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab & -513
	j = i
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(j+af)+16)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ai != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4683(m, k+8)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
f:
	x = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn11968(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8405(m, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8226(m, n)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	D = *(*int32)(unsafe.Add(a, _consts[45]))
	if D == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	p = 0
	m.StepsLeft = b - 1
	Fn18325(m, p, 2, 8403651, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto l
b:
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = 2
	goto j
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&64 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto b
	}
	if u&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	m.StepsLeft = b - 1
	g = Fn5014(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	w = h + 1
	if w != 0 {
		goto n
	}
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		j = g
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae - 1
	j = g
	goto e
n:
	base.MemoryCopy(m, g+16, t, w)
	goto o
i:
	m.StepsLeft = b - 1
	Fn782(m, k, j)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn12298(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn12291(m, j, o)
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
func Fn12325(m *base.Module, l0 int32, l1 int32) int32 {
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
	aa = Fn12299(m, d, Z)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[75]))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	E = Fn12301(m, d, ad, ae, 1)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	G = 1
	m.StepsLeft = b - 1
	h = Fn12289(m, G, G, 0)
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
	u = *(*int32)(unsafe.Add(a, _consts[76]))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	m.StepsLeft = b - 1
	Fn12324(m, t, 10)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	v = c + 8
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12324(m, v, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	f = Fn12309(m, as, h, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, v)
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
	az = Fn12321(m, av, y, t, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, v)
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
	Fn12292(m, c+8)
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
	aF = Fn12314(m, aE, j, A, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	O = Fn12303(m, aH, aI, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, A)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	m.StepsLeft = b - 1
	P = Fn12309(m, O, h, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, A)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	k = Fn12308(m, P, aN, e+1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, c)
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
	Fn12292(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[76]))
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
	Fn12292(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[75]))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto b
f:
	r = l1
	goto g
h:
	s = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Fn12292(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	aV = Fn12314(m, aT, aU, l0, r)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, c+12)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, c+8)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, c+4)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, c)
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
func Fn12377(m *base.Module, l0 int32, l1 int32) {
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
	aj = Fn704(m, e, d+-8, d+-12, J)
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
	ao = Fn697(m, r, d+-16, O)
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
	Fn673(m, t, w, 0, v, u)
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
	aB = Fn12365(m, d+-20, d+-4, f, az, aA)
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
	Fn680(m, 2, 8759648, d+-48)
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
	Fn12292(m, d+-20)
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
	Fn672(m, z, 2)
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
	aq = *(*int32)(unsafe.Add(a, _consts[77]))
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
		S = 8599186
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
	aw = Fn668(m, s)
	a = m.M
	b = m.StepsLeft
	l = aw
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	m.StepsLeft = b - 1
	Fn679(m, 1, 8582400, d+-32)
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
	h = *(*int32)(unsafe.Add(a, _consts[77]))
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
	S = 8641412
	goto j
z:
	l = 8654103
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
	aK = Fn12301(m, V, ab, aa, 1)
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
	Fn680(m, 1, 8739764, 0)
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
	Fn680(m, 1, 8759648, c)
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
	Fn12292(m, d+-20)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn12888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn12943(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn12942(m, l0)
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
	Fn12943(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn12942(m, l0)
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
	Fn12943(m, l0)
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
	Fn12943(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn12942(m, l0)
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
	Fn12943(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn12942(m, l0)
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
	Fn12943(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn12942(m, l0)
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
	Fn12943(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	A = Fn12942(m, l0)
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
func Fn12955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aN = Fn12958(m, l0, l1, aj)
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
	aR = Fn12956(m, l0, 8388638, 3)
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
	Fn12620(m, aL, i, 1)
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
	aJ = Fn12956(m, l0, d, ai)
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
	aG = Fn12956(m, l0, 8388638, 3)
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
	ap = Fn12956(m, l0, d, I)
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
	as = Fn12956(m, l0, d, J)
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
	au = Fn12956(m, l0, d, K+1)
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
	az = Fn12956(m, l0, d, O+1)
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
	aE = Fn12956(m, l0, d, ah)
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
	aP = Fn12956(m, l0, d, ak)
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
func Fn13090(m *base.Module, l0 int32, l1 int32) {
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
	O = Fn690(m, n, N)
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
	Fn673(m, r, q, 0, p, o)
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
	T = Fn13529(m, e, P, c+12, c+8)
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
	aO = *(*int32)(unsafe.Add(a, _consts[78]))
	X = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if X == t {
		goto s
	}
	m.StepsLeft = b - 1
	aP = Fn12416(m, X, aO)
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
	v = 8598319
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
	ad = 8648804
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
	ag = 8648804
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
	Fn12437(m, 13, 8440358, 1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
b:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, bc)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn672(m, I, I)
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
	L = Fn690(m, l, 1)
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
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
q:
	m.StepsLeft = b - 1
	Fn12438(m, T, 1)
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
	ak = Fn18585(m, F)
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
	aZ = Fn12411(m, aY+8, F, an, e)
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
	at = Fn5542(m, a8, a9, -1)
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
	W = Fn5505(m, aJ, aK, V)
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
	Fn12437(m, 13, 8462344, 1)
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
	Fn12437(m, 13, 8471915, 1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
V:
	m.StepsLeft = b - 1
	Fn12437(m, 13, 8472037, 1)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[60]))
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
func Fn13318(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	U = Fn710(m, T, 8943673, e+-48)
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
	Z = Fn18593(m, Y, 8895004)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn680(m, 1, 8492015, 0)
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
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8621740, 0)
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
	d = Fn13281(m, 0, l2, ag, w, x, y)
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
	Fn680(m, 2, 8914199, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	u = Fn5277(m, t)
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
	Fn680(m, 3, 8629946, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn12438(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn12437(m, 12, 8739700, 1)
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
	al = Fn528(m, z, z, 8927016, c)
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
	B = 8858368
t:
	m.StepsLeft = b - 1
	ap = Fn5058(m, B)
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
	aA = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	R = Fn13516(m, l1, aA, d, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 11208940
	aC = 2
	*(*uint8)(unsafe.Add(a, uint32(S)+24)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = b - 1
	Fn13316(m, aD, d)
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
	E = 8897237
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
	r = Fn5058(m, 8898623)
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
	P = Fn5072(m, r, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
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
func Fn13784(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var j, b, k, g, aa, h, E, ab, ac, c, ad, l, ae, af, ag, F int32
	var n, G, ah, H, o, p, u, q, v, I, J, ai, i, aj, K, L int32
	var r, ak, s, al, am, an, N, t, O, ao, w, P, x, y, z, e int32
	var Q, R, ap, S, aq, T, ar, U, as, A, V, W, at, B, C, D int32
	var X, Y, au, Z, f int32
	_, _, _ = ad, aj, ak
	j = -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		f = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(b) < uint32(k) {
		f = j
		goto b
	}
	g = b + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = k + aa
	if uint32(h) < uint32(g) {
		f = j
		goto b
	}
	E = b + 2
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = ab | ac<<8
	switch c - 1 {
	case 0, 2:
		goto c
	default:
	}
	switch c - 2 {
	case 0, 2:
		goto d
	default:
		f = j
	}
b:
	m.StepsLeft = d
	return f
e:
	D = e + s<<1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if c == 2 {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	Z = au | (X<<8 | Y<<16)
g:
	f = Z + (l1 - A)
	goto b
a:
	m.StepsLeft = d
	return -1
c:
	ad = base.B2i32(c == 1)
	if c == 1 {
		goto h
	}
	l = 3
i:
	if uint32(h) < uint32(E+l) {
		goto a
	}
	if c == 1 {
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	F = g
	n = b + 5
	G = af<<8 | ag<<16
k:
	if uint32(n) < uint32(k) {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	H = G | ah
	if uint32(h) < uint32(n+H*l) {
		goto a
	}
	o = H
	p = 0
l:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(o) <= uint32(p) {
		goto a
	}
	u = 1
	q = int32(uint32(o+p) >> (uint(u) % 32))
	v = n + q*l
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if c == u {
		goto m
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	i = ai | (I<<8 | J<<16)
n:
	aj = base.B2i32(uint32(i) < uint32(l1))
	if uint32(i) < uint32(l1) {
		goto o
	}
	K = p
p:
	if uint32(i) < uint32(l1) {
		goto q
	}
	L = q
r:
	if l1 != i {
		o = L
		p = K
		goto l
	}
	f = q
	goto b
h:
	l = 2
	goto i
j:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	F = b + 3
	n = g
	G = ae << 8
	goto k
m:
	i = J<<8 | I
	goto n
o:
	K = q + u
	goto p
q:
	L = o
	goto r
d:
	r = 2
	ak = base.B2i32(c == r)
	if c == r {
		goto s
	}
	s = 3
t:
	if uint32(h) < uint32(E+s) {
		goto a
	}
	if c == r {
		goto u
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	N = g
	t = b + 5
	O = am<<8 | an<<16
v:
	if uint32(t) < uint32(k) {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	w = O | ao
	P = s * 3
	if base.B2i32(uint32(h) < uint32(t+w*P))|base.B2i32(w == 0) != 0 {
		goto a
	}
	x = 0
	y = w
w:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = int32(uint32(x+y) >> 1)
	e = t + z*P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(c != 2) == 0 {
		goto x
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	T = 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	U = 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	A = as | (Q<<(uint(T)%32) | R<<(uint(U)%32))
	V = aq<<(uint(T)%32) | ar<<(uint(U)%32)
	W = 5
y:
	if uint32(l1) < uint32(A) {
		goto z
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e+W))))
	if uint32(l1) <= uint32(V|at) {
		goto e
	}
	B = z + 1
	C = y
A:
	if uint32(B) < uint32(C) {
		x = B
		y = C
		goto w
	}
	goto a
s:
	s = r
	goto t
u:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	N = b + 3
	t = g
	O = al << 8
	goto v
x:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	S = 8
	A = R<<(uint(S)%32) | Q
	V = ap << (uint(S) % 32)
	W = 3
	goto y
z:
	B = x
	C = z
	goto A
f:
	Z = Y<<8 | X
	goto g
}
func Fn13828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ah, l, E, r, ai, aj, ak, f, F, s, n, d, t, G, H, c int32
	var e, I, J, K, o, p, L, N, O, u, P, Q, R, S, v, T int32
	var w, x, U, V, y, W, X, i, j, Y, al, k, z, am, an, ao int32
	var A, Z, aa, B, C, D, ab, ap, ac, ad, ae, g, h, af, ag, aq int32
	var q int32
	ah = m.G0
	l = ah - 16
	m.G0 = l
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l2 != 0 {
		goto e
	}
f:
	r = 0
	m.StepsLeft = a - 1
	ai = Fn13660(m, E, 4, r, l1, r, l+12)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if ak != 0 {
		q = r
		goto b
	}
	f = ai
g:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if l1 != 0 {
		goto h
	}
	af = F
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = af
	q = f
b:
	m.G0 = l + 16
	m.StepsLeft = a
	return q
e:
	if uint32(l1) <= uint32(l3) {
		f = l2
		goto g
	}
	goto f
d:
	m.StepsLeft = a
	return 0
c:
	ag = 0
	if l2 == f {
		q = ag
		goto b
	}
	m.StepsLeft = a - 1
	Fn13604(m, E, f)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	q = ag
	goto b
h:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	n = F
	d = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(s) <= uint32(n) {
		goto c
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	G = t & 63
	H = l1 - d
	if uint32(G) < uint32(H) {
		goto k
	}
	c = H
l:
	e = n + 1
	if t < 0 {
		goto m
	}
	if 64 <= uint32(t) {
		goto n
	}
	if uint32(s-e) < uint32(c) {
		goto c
	}
	if c == 0 {
		g = e
		h = d
		goto a
	}
	y = c & 3
	if uint32(c) < 4 {
		goto o
	}
	W = c & -4
	X = d + W
	i = e
	j = f + d<<2
	Y = W
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	k = 16
	*(*int32)(unsafe.Add(b, uint32(j))) = al << (uint(k) % 32)
	z = 4
	am = int32(*(*int8)(unsafe.Add(b, uint32(i+1))))
	*(*int32)(unsafe.Add(b, uint32(j+z))) = am << (uint(k) % 32)
	an = int32(*(*int8)(unsafe.Add(b, uint32(i+2))))
	*(*int32)(unsafe.Add(b, uint32(j+8))) = an << (uint(k) % 32)
	ao = int32(*(*int8)(unsafe.Add(b, uint32(i+3))))
	*(*int32)(unsafe.Add(b, uint32(j+12))) = ao << (uint(k) % 32)
	A = i + z
	Z = Y - z
	if Z != 0 {
		i = A
		j = j + k
		Y = Z
		goto p
	}
	if y == 0 {
		g = A
		h = X
		goto a
	}
	aa = A
	B = X
q:
	C = aa
	D = f + B<<2
	ab = y
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*int8)(unsafe.Add(b, uint32(C))))
	*(*int32)(unsafe.Add(b, uint32(D))) = ap << 16
	ac = 1
	ad = C + ac
	ae = ab - ac
	if ae != 0 {
		C = ad
		D = D + 4
		ab = ae
		goto r
	}
	g = ad
	h = B + y
a:
	if uint32(h) < uint32(l1) {
		n = g
		d = h
		goto j
	}
	af = g
	goto i
k:
	c = G + 1
	goto l
m:
	if c == 0 {
		g = e
		h = d
		goto a
	}
	I = c << 2
	if I != 0 {
		goto s
	}
t:
	g = e
	h = c + d
	goto a
s:
	base.MemoryFill(m, f+d<<2, int32(0), I)
	goto t
n:
	if uint32(s-e) < uint32(c<<1) {
		goto c
	}
	if c == 0 {
		g = e
		h = d
		goto a
	}
	if c == 1 {
		goto u
	}
	J = c & -2
	K = d + J
	o = e
	p = f + d<<2
	L = J
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	O = 24
	u = 8
	P = 16711680
	*(*int32)(unsafe.Add(b, uint32(p))) = N<<(uint(O)%32) | N<<(uint(u)%32)&P
	Q = 4
	R = 2
	S = int32(*(*uint16)(unsafe.Add(b, uint32(o+R))))
	*(*int32)(unsafe.Add(b, uint32(p+Q))) = S<<(uint(O)%32) | S<<(uint(u)%32)&P
	v = o + Q
	T = L - R
	if T != 0 {
		o = v
		p = p + u
		L = T
		goto v
	}
	if c&1 == 0 {
		g = v
		h = K
		goto a
	}
	w = v
	x = K
w:
	U = 2
	V = int32(*(*uint16)(unsafe.Add(b, uint32(w))))
	*(*int32)(unsafe.Add(b, uint32(f+x<<(uint(U)%32)))) = V<<24 | V<<8&16711680
	g = w + U
	h = x + 1
	goto a
u:
	w = e
	x = d
	goto w
o:
	aa = e
	B = d
	goto q
}
func Fn14402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var b5, d, aH, aq, b6, u, ar, aI, aJ, b7, aK, aL, b8, aM, as, aN int32
	var aO, U, aP, at, au, V, c, h, A, W, aQ, aR, b9, ca, cb, B int32
	var X, e, aS, aT, cc, aU, aV, cd, aW, aX, Y, aY, r, v, f, g int32
	var aZ, C, Z, s, a0, i, w, ce, cf, cg, ch, a1, a2, a3, a4, D int32
	var a5, aa, a6, a7, av, j, ci, cj, a8, aw, ck, E, ax, ab, cl, cm int32
	var ay, cn, co, cp, a9, ba, bb, bc, F, ac, bd, be, bf, az, k, cq int32
	var cr, x, bg, bh, bi, y, G, H, I, ad, bj, bk, cs, ct, ae, bl int32
	var cu, cv, bm, af, bn, bo, cw, cx, ag, cy, cz, bp, l, n, J, K int32
	var cA, cB, cC, bq, br, bs, bt, L, ah, bu, bv, bw, aA, o, cD, cE int32
	var N, cF, O, aB, bx, cG, cH, P, cI, cJ, cK, by, bz, bA, bB, Q int32
	var ai, bC, bD, bE, aC, p, cL, cM, z, t, aj, ak, bF, bG, cN, cO int32
	var bH, cP, R, S, al, bI, am, bJ, bK, bL, bM, bN, bO, bP, an, bQ int32
	var bR, bS, bT, bU, bV, ao, bW, cQ, cR, cS int32
	var bX, bY, cT, aD, bZ, cU, aE, aF, b0, q, T, b1, b2, b3, aG, b4 int64
	var ap int64
	b5 = m.G0
	d = b5 - 400
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aH
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aq
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = 2
	ar = b6 << (uint(u) % 32)
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = aI << (uint(u) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = b7 << (uint(u) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL << (uint(u) % 32)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b8 << (uint(u) % 32)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM << (uint(u) % 32)
	as = 6
	aN = aM >> (uint(as) % 32)
	aO = aI >> (uint(as) % 32)
	U = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aP = aL >> (uint(as) % 32)
	if base.B2i32(U <= aO)&base.B2i32(U <= aP) == 0 {
		goto k
	}
	at = aq >> 8
	if aN < U {
		au = at
		goto h
	}
	if U <= at {
		goto i
	}
	au = at
h:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.B2i32(base.B2i32(V <= aO)|base.B2i32(V <= aP)|base.B2i32(V <= aN) == 0)&base.B2i32(au < V) != 0 {
		goto i
	}
	c = d
	h = ar
	A = aH
	W = aK
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = W*-3 + A + h<<1
	aR = aQ >> 31
	if 129 <= uint32(aQ^aR-aR) {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = B + (X*-3 + e<<1)
	aT = aS >> 31
	if 128 < uint32(aS^aT-aT) {
		R = B
		S = X
		al = e
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = h + A<<1 + cc*-3
	aV = aU >> 31
	if 128 < uint32(aU^aV-aV) {
		R = B
		S = X
		al = e
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = B<<1 + e + cd*-3
	aX = aW >> 31
	if 128 < uint32(aW^aX-aX) {
		R = B
		S = X
		al = e
		goto b
	}
	bX = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aY = 8
	r = Y >> (uint(aY) % 32)
	v = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	f = e >> (uint(aY) % 32)
	if base.B2i32(v <= r)&base.B2i32(v <= f) != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.B2i32(r < g)&base.B2i32(f < g) != 0 {
		goto a
	}
	aZ = 255
	C = Y & aZ
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	s = Z & aZ
	a0 = 8
	i = Z >> (uint(a0) % 32)
	w = h >> (uint(a0) % 32)
	if base.B2i32(r != f)|base.B2i32(i != w) == 0 {
		goto n
	}
	if e == Y {
		goto o
	}
	aw = e - Y
	if h == Z {
		goto p
	}
	bh = h - Z
	bY = base.I64_extend_i32_s(bh)
	if i != w {
		goto q
	}
	aD = bX
r:
	bZ = base.I64_extend_i32_s(aw)
	if r != f {
		goto s
	}
	aE = bX
t:
	bi = 8
	aF = base.I64_extend_i32_s(aw << (uint(bi) % 32))
	b0 = base.I64_extend_i32_s(bh << (uint(bi) % 32))
	y = C
	G = r
	H = i
	I = s
	q = bY*base.I64_extend_i32_u(C) - base.I64_extend_i32_u(s)*bZ
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = q - b0
	b1 = 0
	if base.B2i32(T <= b1)|base.B2i32(b1 < q) == 0 {
		goto v
	}
	b2 = T + aF
	b3 = 0
	if base.B2i32(b2 <= b3)|base.B2i32(b3 < T) == 0 {
		goto w
	}
	aG = q + aF
	b4 = 0
	if base.B2i32(aG < b4)|base.B2i32(b4 < b2) == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cy - y
	cz = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bp = base.I32_wrap_i64(int64(uint64(0-q*aE) >> 32))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = cz - (I+bp)*y
	l = G - 1
	n = H
	J = bp
	ap = q + b0
	K = 256
c:
	if base.B2i32(l < g)|base.B2i32(v <= l) == 0 {
		goto y
	}
z:
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	N = cB
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = N
	if base.B2i32(n != w)|base.B2i32(l != f) != 0 {
		y = K
		G = l
		H = n
		I = J
		q = ap
		goto u
	}
	t = N
	aj = K
	ak = J
e:
	bF = 255
	bG = e&bF - aj
	cN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bG + cN
	cO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cO + (ak+h&bF)*bG
a:
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = h
	if c == d {
		goto j
	}
	bH = c - 24
	cP = *(*int32)(unsafe.Add(a, uint32(bH)))
	ao = bH
	bW = cP
A:
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	c = ao
	h = bW
	A = cQ
	W = cR
	goto l
j:
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.G0 = d + 400
	m.StepsLeft = b
	return cS
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = ar
	goto j
k:
	au = aq >> 8
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	bI = h + W
	am = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bI >> (uint(am) % 32)
	bJ = S + al
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ >> (uint(am) % 32)
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bL = A + bK
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bL >> (uint(am) % 32)
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bN = R + bM
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bN >> (uint(am) % 32)
	bO = W + bK
	bP = bI + bO
	an = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bP >> (uint(an) % 32)
	bQ = bL + bO
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bQ >> (uint(an) % 32)
	bR = S + bM
	bS = bR + bJ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bS >> (uint(an) % 32)
	bT = bN + bR
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bT >> (uint(an) % 32)
	bU = 3
	bV = (bP + bQ) >> (uint(bU) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = (bT + bS) >> (uint(bU) % 32)
	ao = c + 24
	bW = bV
	goto A
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	R = cb
	S = b9
	al = ca
	goto b
n:
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	t = ce
	aj = C
	ak = s
	goto e
o:
	if base.B2i32(f < g)|base.B2i32(v <= f) == 0 {
		goto B
	}
C:
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = cg
	goto a
D:
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	a1 = ch + (f-g)<<2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w < a4 {
		goto E
	}
	D = w
F:
	if a3 <= D {
		goto G
	}
	av = a1
H:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if j == ci {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = j + 16
	cj = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = j
	a8 = j
J:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = a8
	goto a
B:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < cf {
		goto D
	}
	goto C
E:
	D = a4 - 1
	goto F
G:
	a5 = a3
	aa = a2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 == D {
		a8 = aa
		goto J
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 <= D {
		a5 = a7
		aa = a6
		goto K
	}
	av = aa + 12
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 98
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = j
	goto a
L:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	O = cF
	aB = 256 - C
	bx = r
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cG + aB
	cH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cH + aB*(s<<1)
	P = bx + 1
	if base.B2i32(P < g)|base.B2i32(v <= P) == 0 {
		goto N
	}
O:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	z = cJ
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = z
	if P != f {
		O = z
		aB = 256
		bx = P
		goto M
	}
	t = z
	aj = 0
	ak = s
	goto e
p:
	if 0 < aw {
		goto L
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	E = ck
	ax = C
	ab = r
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cl - ax
	cm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cm + ax*(0-s<<1)
	ay = ab - 1
	if base.B2i32(ab <= g)|base.B2i32(v < ab) == 0 {
		goto Q
	}
R:
	co = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	x = co
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = x
	bg = 256
	if ay != f {
		E = x
		ax = bg
		ab = ay
		goto P
	}
	t = x
	aj = bg
	ak = s
	goto e
S:
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	a9 = cp + (ay-g)<<2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i < bc {
		goto T
	}
	F = i
U:
	if bb <= F {
		goto V
	}
	az = a9
W:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if k == cq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = k + 16
	cr = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = k
	x = k
	goto g
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < cn {
		goto S
	}
	goto R
T:
	F = bc - 1
	goto U
V:
	ac = ba
	bd = bb
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == bd {
		x = ac
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf <= F {
		ac = be
		bd = bf
		goto Y
	}
	az = ac + 12
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 98
	x = k
	goto g
q:
	cT = base.I64_div_s(int64(4294967295), bY)
	aD = cT
	goto r
s:
	cU = base.I64_div_s(int64(4294967295), bZ)
	aE = cU
	goto t
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bj = base.I32_wrap_i64(int64(uint64(q*aD) >> 32))
	bk = bj - y
	cs = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bk + cs
	ct = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ct + bk*I
	l = G
	n = H - 1
	J = 256
	ap = q - aF
	K = bj
	goto c
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bl = 256 - y
	cu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bl + cu
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bm = base.I32_wrap_i64(int64(uint64(0-T*aE) >> 32))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cv + (I+bm)*bl
	l = G + 1
	n = H
	J = bm
	ap = T
	K = 0
	goto c
x:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bn = base.I32_wrap_i64(int64(uint64(aG*aD) >> 32))
	bo = bn - y
	cw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bo + cw
	cx = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = cx + bo*(I+256)
	l = G
	n = H + 1
	J = 0
	ap = aG
	K = bn
	goto c
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	bq = cC + (l-g)<<2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n < bt {
		goto aa
	}
	L = n
ab:
	if bs <= L {
		goto ac
	}
	aA = bq
ad:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if o == cD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = o + 16
	cE = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = o
	N = o
	goto d
y:
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < cA {
		goto Z
	}
	goto z
aa:
	L = bt - 1
	goto ab
ac:
	ah = br
	bu = bs
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu == L {
		N = ah
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw <= L {
		ah = bv
		bu = bw
		goto af
	}
	aA = ah + 12
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 98
	N = o
	goto d
ag:
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	by = cK + (P-g)<<2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i < bB {
		goto ah
	}
	Q = i
ai:
	if bA <= Q {
		goto aj
	}
	aC = by
ak:
	p = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if p == cL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = p + 16
	cM = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = p
	z = p
	goto f
N:
	cI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < cI {
		goto ag
	}
	goto O
ah:
	Q = bB - 1
	goto ai
aj:
	ai = bz
	bC = bA
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == bC {
		z = ai
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE <= Q {
		ai = bD
		bC = bE
		goto am
	}
	aC = ai + 12
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 98
	z = p
	goto f
}
func Fn14557(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o&w)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>20)&w)+uint32(_consts[80]))))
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p&y)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>12)&y)+uint32(_consts[80]))))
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b&A)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(T)
	B = 4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>(uint(B)%32))&A)+uint32(_consts[80]))))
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>28))+uint32(_consts[80]))))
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
func Fn14633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Q = Fn14607(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14562(m, l0, 8683051)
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
	l = Fn14549(m, l0, h)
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
	Fn14600(m, l0, d, l2)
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
	aa = Fn2123(m, Z, d, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = aa
f:
	C = 0
	m.StepsLeft = a - 1
	ab = Fn14607(m, l0, C, C)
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
	D = 8708410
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
	F = 8551482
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
	Fn14562(m, l0, e)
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
	O = Fn14607(m, l0, l2, 0)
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
	ar = Fn14607(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14562(m, l0, 8395119)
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
	Fn14546(m, l0, t)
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
	Fn14562(m, l0, 8729839)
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
		e = 8729839
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = -1
	m.StepsLeft = a - 1
	ai = Fn14634(m, l0, l2, k, c+28)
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
	ao = Fn14571(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto w
	}
	e = 8395119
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
func Fn15053(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn15345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn15607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	if j != h {
		goto i
	}
j:
	E = 8520064
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	m.StepsLeft = b - 1
	Fn18325(m, 0, 8192, 8467381, i+-32)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[45]))
	if Z != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q == 13708476 {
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
	al = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	am = Fn528(m, al, 0, 8792970, i+-48)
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
	Fn4505(m, v, 8727024, v)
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
	Fn4682(m, i+-16)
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
	S = Fn4568(m, g)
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
		E = 8456421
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
	as = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	at = Fn528(m, as, 0, 8793027, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto c
o:
	az = *(*int32)(unsafe.Add(a, _consts[56]))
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
	aC = *(*int32)(unsafe.Add(a, _consts[55]))
	if aC-1 == f {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = -1
	goto p
B:
	m.StepsLeft = b - 1
	Fn4566(m, f)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	aD = *(*int32)(unsafe.Add(a, _consts[56]))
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
	*(*int32)(unsafe.Add(a, _consts[55])) = n
	goto E
f:
	goto G
}
func Fn15614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5014(m, (aA-int32(uint32(aB^-1)>>30)&1)<<4+104)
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
	Fn4391(m, v, l0)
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
	aF = *(*int32)(unsafe.Add(a, _consts[48]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aX = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
b:
	aZ = *(*int32)(unsafe.Add(a, _consts[83]))
	a0 = *(*int32)(unsafe.Add(a, _consts[84]))
	a1 = *(*int32)(unsafe.Add(a, _consts[81]))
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
	i = *(*int32)(unsafe.Add(a, _consts[83]))
	if i != l0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	aQ = Fn15588(m, l1-56)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn4568(m, aQ)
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
	aj = Fn4536(m, h, 8451778, 9)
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
	al = Fn4536(m, h, 8449182, 9)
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
	ao = Fn4536(m, h, 8461634, 12)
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
	aq = Fn4536(m, h, 8449331, 11)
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
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bh = Fn18572(m, t+16, e+16, aw)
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
	bc = Fn4520(m, e)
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
func Fn15624(m *base.Module, l0 int32, l1 int32) {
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
	R = Fn1922(m)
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
	U = Fn5047(m, b, w, 0)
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
	Fn1914(m, b, b+16, y)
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
	ak = Fn5047(m, b, r, 0)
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
	as = Fn4418(m, f)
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
	Fn1914(m, b, b+32, b+12)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1923(m, av)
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
	aH = *(*int32)(unsafe.Add(a, _consts[85]))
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
	Fn671(m)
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
	Fn1914(m, b, f-56, y)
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
	ae = Fn5047(m, b, n, 0)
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
	aq = Fn4416(m, f)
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
	h = Fn5019(m, d, 1, e, 24)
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
	g = Fn5014(m, e&-8+24)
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
func Fn16313(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, n, e, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, g, d, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, h, f, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, i, as int32
	var j, k, at, l, au int32
	_, _, _, _, _, _ = z, B, V, X, am, ao
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if n == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	o = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(o) <= uint32(e) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(p) <= uint32(e) {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(e) < uint32(r) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if g != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(ab) <= uint32(f) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ac) <= uint32(f) {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(f) < uint32(ae) {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if i != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+312))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j - k
	if j == k {
		goto n
	}
	l = 0
o:
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(l)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = au
	m.StepsLeft = c
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if t != 0 {
		goto p
	}
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[86]))
	if v != 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = c - 1
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e
	goto b
p:
	m.StepsLeft = c - 1
	Fn16238(m, b, e)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
q:
	w = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 13710252
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = A - x
	B = 13710288
	C = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = C - 1
	goto r
i:
	d = g
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, b, G)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(J) <= uint32(d) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(K) <= uint32(d) {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(d) < uint32(N) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if h != 0 {
		d = h
		goto s
	}
	goto j
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if P != 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	if R != 0 {
		goto v
	}
w:
	Z = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = c - 1
	m.T0[Z].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
t:
	L = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d
	goto d
u:
	m.StepsLeft = c - 1
	Fn16238(m, b, d)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
v:
	S = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 13710252
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = W - T
	X = 13710288
	Y = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = Y - 1
	goto w
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ag != 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, _consts[86]))
	if ai != 0 {
		goto y
	}
z:
	aq = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = c - 1
	m.T0[aq].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f
	goto c
x:
	m.StepsLeft = c - 1
	Fn16238(m, b, f)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
y:
	aj = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = c - 1
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 13710252
	an = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = an - ak
	ao = 13710288
	ap = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ap - 1
	goto z
l:
	m.StepsLeft = c - 1
	Fn16416(m, b, i)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto m
n:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b)+318)))
	l = at
	goto o
}
func Fn16348(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, t, u, v, j, k, l, w, e, n, x, y, z, o, p int32
	var A, f, B, C, D, E, F, G, H, I, J, K, q, d, L, N int32
	var O, P, Q, R, r, S, T, s, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, g, h, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	_, _, _, _, _, _, _, _, _, _, _, _ = F, H, O, Q, S, Y, ae, ag, ao, aq, ay, aA
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	m.StepsLeft = b - 1
	Fn16343(m, l0, i, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+68))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j - k
	if k < j {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	if c == l {
		goto f
	}
	e = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if n != c {
		e = n
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = x
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn16554(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if f != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if q != 0 {
		goto j
	}
k:
	ak = *(*int32)(unsafe.Add(a, _consts[86]))
	if ak != 0 {
		goto l
	}
m:
	as = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto n
	}
o:
	if g != 0 {
		goto p
	}
q:
	au = *(*int32)(unsafe.Add(a, _consts[86]))
	if au != 0 {
		goto r
	}
s:
	aC = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, _consts[91])) = w
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[86]))
	if B != 0 {
		goto t
	}
u:
	J = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
t:
	C = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 13710252
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = G - D
	H = 13710288
	I = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = I - 1
	goto u
j:
	d = q - 4
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(d) < uint32(L) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(N) <= uint32(d) {
		goto d
	}
	O = 13710616
	P = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	Q = 13710256
	R = *(*int32)(unsafe.Add(a, _consts[95]))
	r = 1
	*(*int32)(unsafe.Add(a, _consts[95])) = R - r
	S = 13710620
	T = *(*int32)(unsafe.Add(a, _consts[96]))
	s = T + r
	*(*int32)(unsafe.Add(a, _consts[96])) = s
	U = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[98])) = base.B2i32(s < U)
v:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	goto k
d:
	V = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 13710260
	Z = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = Z - W
	aa = *(*int32)(unsafe.Add(a, _consts[86]))
	if aa != 0 {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 13710252
	af = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = af - ac
	ag = 13710288
	ah = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ah - 1
	goto x
l:
	al = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 13710252
	ap = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = ap - am
	aq = 13710288
	ar = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ar - 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	goto q
r:
	av = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 13710252
	az = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = az - aw
	aA = 13710288
	aB = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = aB - 1
	goto s
}
func Fn16509(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, an, c, ao, ap, o, aq, ar, as, C, at, p, D, au, av, aw int32
	var i, ax, ay, E, az, F, aA, aB, G, aC, q, h, aD, H, j, aE int32
	var aF, I, aG, J, k, K, r, L, N, O, s, l, P, Q, R, S int32
	var T, t, n, u, v, U, V, W, X, Y, w, Z, aa, ab, ac, ad int32
	var ae, af, ag, e, aH, ah, f, ai, aI, aJ, aK, aL, aM, aj, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, ak, aZ, a0, d, x, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, y, z, g int32
	var al, A, am, bb, bc, bd, be int64
	_, _ = a5, a7
	B = 0
	an = m.G0
	c = an - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	m.StepsLeft = b - 1
	o = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if o != 0 {
		g = o
		goto c
	}
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if al < 16 {
		g = o
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	m.StepsLeft = b - 1
	C = m.T0[as].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, c, 4, al-16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if C != 0 {
		g = C
		goto c
	}
	p = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = D | (au<<16 | av<<24 | aw<<8)
	A = base.I64_extend_i32_u(i)
	if base.B2i32(uint64(l1) <= uint64(A))|base.B2i32(i == p) != 0 {
		g = p
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if am-16 < A {
		g = p
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	m.StepsLeft = b - 1
	E = m.T0[ay].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, c, 4, am-12)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if E != 0 {
		g = E
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	m.StepsLeft = b - 1
	G = m.T0[aB].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, c, 8, bb-8)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if G != 0 {
		g = G
		goto c
	}
	q = i + 6
	m.StepsLeft = b - 1
	h = Fn16244(m, base.I64_extend_i32_u(q))
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if h == 0 {
		goto f
	}
	if q != 0 {
		goto g
	}
h:
	j = h + 4
	bd = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	m.StepsLeft = b - 1
	I = m.T0[aF].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, j, i, bd-A-16)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if I != 0 {
		goto d
	}
	J = 16711935
	k = base.I32_rotr(F, int32(24))&J | base.I32_rotr(F&J, int32(8))
	K = 3
	r = D & K
	L = 0
	if uint32(i-1) < uint32(K) {
		goto i
	}
	N = k
	O = k
	s = L
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = s + h
	P = 4
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l+P))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(l+5))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(l+6))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(l+7))))
	t = N - (Q + R + S + T)
	n = 255
	u = O - (Q&n + R&n + S&n + T&n)
	v = s + P
	if i-r != v {
		N = t
		O = u
		s = v
		goto j
	}
	if r == 0 {
		af = t
		ag = u
		goto k
	}
	U = t
	V = u
	W = v
l:
	X = U
	Y = V
	w = W + h + 4
	Z = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	ab = X - aa
	ac = Y - aa&255
	ad = 1
	ae = Z - ad
	if ae != 0 {
		X = ab
		Y = ac
		w = w + ad
		Z = ae
		goto m
	}
	af = ab
	ag = ac
k:
	e = 0
	m.StepsLeft = b - 1
	aH = Fn18585(m, j)
	a = m.M
	b = m.StepsLeft
	ah = aH & 1073741823
	if uint32(ah) < 12 {
		d = e
		goto a
	}
	f = j + ah
	ai = f - 12
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	if aI^27949|(aJ^106) != 0 {
		d = e
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f-3))))
	if aK != 57 {
		d = e
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f-9))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[100]))))
	if aM&8 == 0 {
		d = e
		goto a
	}
	aj = 8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f-aj))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[100]))))
	if aO&aj == 0 {
		d = e
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f-7))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[100]))))
	if aQ&8 == 0 {
		d = e
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f-6))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[100]))))
	if aS&8 == 0 {
		d = e
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f-5))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[100]))))
	if aU&8 == 0 {
		d = e
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[100]))))
	if aW&8 == 0 {
		d = e
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f-2))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[100]))))
	if aY&8 == 0 {
		d = e
		goto a
	}
	ak = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f-ak))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[100]))))
	d = int32(uint32(a0)>>3) & ak
a:
	x = 0
	if base.B2i32(d == x)|base.B2i32(af != x)&base.B2i32(ag != x) != 0 {
		goto d
	}
	be = *(*int64)(unsafe.Add(a, uint32(c)))
	if be != -2926318169871755815 {
		goto d
	}
	y = 0
	z = j
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	g = y
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return 0
f:
	bc = *(*int64)(unsafe.Add(a, uint32(c)))
	if bc == -2926318169871755815 {
		goto n
	}
	H = 0
o:
	y = H
	z = B
	goto e
n:
	H = 7
	goto o
g:
	base.MemoryFill(m, h, int32(0), q)
	goto h
d:
	a1 = *(*int32)(unsafe.Add(a, _consts[86]))
	if a1 != 0 {
		goto p
	}
q:
	a9 = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	y = I
	z = 0
	goto e
i:
	U = k
	V = k
	W = L
	goto l
p:
	a2 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = 13710252
	a6 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = a6 - a3
	a7 = 13710288
	a8 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = a8 - 1
	goto q
}
func Fn16658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, X, c, h, Y, d, Z, aa, C, D, q, k, E, ab, F, ac int32
	var G, H, r, I, J, ad, s, l, t, K, u, v, L, N, O, n int32
	var w, x, y, z, ae, f, af, i, P, Q, ag, R, ah, S, j, o int32
	var T, ai, A, U, aj, p, V, ak, e, al, am, an, ao, ap, W, g int32
	B = l2
	X = m.G0
	c = X - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	d = h + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	C = Z<<8 | aa
	D = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	q = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if uint32(C) <= uint32(q) {
		goto d
	}
	k = 0
e:
	E = h + k
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(ab)+224))
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	G = q - k
	if G != 0 {
		goto f
	}
g:
	H = l0 + 40
	r = H
	I = -1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad <= l1 {
		r = r + 4
		I = J
		goto h
	}
	s = q + h
	l = l1
	t = ac
	K = s
	u = J
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 2
	L = u << (uint(v) % 32)
	N = *(*int32)(unsafe.Add(a, uint32(L+(l0+16))))
	O = l
	n = t
	w = K
	x = l << (uint(v) % 32)
	y = l << 1
	z = t + v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(ae+x)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(af+y))))
	P = f + i
	if base.B2i32(uint32(f) < uint32(E))|base.B2i32(uint32(s) <= uint32(f)) == 0 {
		goto k
	}
	if base.B2i32(uint32(P) <= uint32(N))|base.B2i32(uint32(N) <= uint32(f)) != 0 {
		S = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 81857
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8557890
	R = 11
	m.StepsLeft = b - 1
	Fn16233(m, R, 8777808, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	g = R
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return g
d:
	k = C
	goto e
f:
	base.MemoryCopy(m, k+F, E, G)
	goto g
l:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+12)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l3)+24)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(e)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(o)
	an = int32(uint32(o) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(am)
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+24)))
	if ap&12 == e {
		g = e
		goto a
	}
	W = w - i - z
	if W == 0 {
		g = e
		goto a
	}
	base.MemoryFill(m, n+2, int32(0), W)
	g = e
	goto a
m:
	l = p
	t = A
	K = j
	u = u + 1
	goto i
b:
	j = w - i
	o = j - h
	T = 8
	ai = o<<(uint(T)%32) | int32(uint32(o&65280)>>(uint(T)%32))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ai)
	A = n + 2
	if uint32(j) < uint32(A) {
		goto n
	}
	if i != 0 {
		goto o
	}
p:
	p = O + 1
	if l1+B <= p {
		goto l
	}
	V = 2
	ak = *(*int32)(unsafe.Add(a, uint32(H+L)))
	if p < ak {
		O = p
		n = A
		w = j
		x = x + 4
		y = y + V
		z = z + V
		goto j
	}
	goto m
q:
	S = F + (f - h)
	goto b
k:
	if uint32(P) <= uint32(s) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 81852
	*(*int32)(unsafe.Add(a, uint32(c))) = 8557890
	Q = 11
	m.StepsLeft = b - 1
	Fn16233(m, Q, 8777808, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		g = Q
		goto a
	}
c:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 81863
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8557890
	U = 11
	m.StepsLeft = b - 1
	Fn16233(m, U, 8777808, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	g = U
	goto a
o:
	base.MemoryCopy(m, j, S, i)
	goto p
}
func Fn16761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, i, C, j, D, c, E, d, F, p, G, H, I, J, K, q int32
	var L, N, O, r, s, P, Q, R, S, t, T, U, V, k, W, X int32
	var Y, Z, aa, l, ab, ac, ad, n, ae, af, ag, ah, o, e, h, u int32
	var ai, aj, v int32
	var g, w, x, y, z, f, A int64
	_ = ac
	B = m.G0
	i = B - 80
	m.G0 = i
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn16258(m, C, 68)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	c = i + 12
f:
	if l1 == 0 {
		goto g
	}
	q = l1
h:
	L = 139
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l7
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	r = O + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	if l2 != 0 {
		h = l2
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	if R != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = ag
k:
	if o != 0 {
		e = o
		goto c
	}
	h = 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l8
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u)+83)))
	if ai != 0 {
		goto l
	}
	v = j
m:
	m.G0 = i + 80
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return 0
e:
	c = j
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn16258(m, E, 53)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	J = Fn16770(m, I, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = J
	goto h
n:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(p)
	G = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(G)
	H = 180
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	goto o
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(e))) = f
	h = e
	goto b
i:
	m.StepsLeft = b - 1
	P = Fn16258(m, s, 56)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = P
	goto k
j:
	S = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	t = m.T0[S].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(U) <= 55 {
		goto p
	}
q:
	w = *(*int64)(unsafe.Add(a, _consts[104]))
	if w <= 0 {
		goto d
	}
	x = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	y = base.I64_extend_i32_s(t)
	if w-y <= x {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
d:
	V = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	k = m.T0[V].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k == 0 {
		h = 0
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[89]))
	l = Y + aa
	*(*int32)(unsafe.Add(a, _consts[89])) = l
	ab = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(ab) < uint32(l) {
		goto s
	}
t:
	ac = 13710288
	ad = *(*int32)(unsafe.Add(a, _consts[90]))
	n = ad + 1
	*(*int32)(unsafe.Add(a, _consts[90])) = n
	ae = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(ae) < uint32(n) {
		goto u
	}
v:
	e = k
	goto c
p:
	*(*int32)(unsafe.Add(a, _consts[103])) = 56
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[105])) = 1
	z = *(*int64)(unsafe.Add(a, _consts[108]))
	if base.B2i32(z == 0)|base.B2i32(x < z-y) != 0 {
		goto d
	}
	h = 0
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[106])) = l
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[107])) = n
	goto v
l:
	m.StepsLeft = b - 1
	Fn16640(m, u, c, base.B2i32(c != i+12))
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 0
	goto m
}
func Fn16853(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, L, q, e, r, N, ai, g, aj, ak, al, am, l, s, h int32
	var z, n, an, ao, ap, aq, ar, as, at, A, O, P, Q, au, av, B int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var C, t, aM, u, aN, aO, aP, aQ, aR, D, E, F, G, H, R, S int32
	var I, v, aS, c, T, w, o, U, V, W, aT, i, X, aU, Y, aV int32
	var Z, aa, aW, aX, aY, j, p, k, ab, x, ac, aZ, a0, a1, a2, a3 int32
	var a4, J, a5, ad, a6, a7, ae, a8, af, a9, ba, bb, bc, bd, f, be int32
	var bf, bg, bh, bi, bj, bk, K, ag int32
	var ah int64
	_, _, _, _, _ = ar, aC, aH, aQ, bi
	y = m.G0
	d = y + -64
	m.G0 = d
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	if L&32 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = l1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if N != 0 {
		r = N
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)+24))
	g = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aj = L | 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(aj)
	ah = *(*int64)(unsafe.Add(a, uint32(q)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn16944(m, e, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am <= 0 {
		goto d
	}
	l = g + 17
	s = 1
	h = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l-9)))
	n = *(*int32)(unsafe.Add(a, uint32(l-5)))
	if n == 0 {
		goto f
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if an&3 != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+83)))
	if ap != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+116))
	m.StepsLeft = b - 1
	ar = Fn16363(m, aq+h, n, -1, -1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if s < D {
		l = l + 16
		s = s + 1
		h = h + 40
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	if D <= F {
		goto d
	}
	G = g + 8
	H = F
	R = D
	S = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = y + -36
	v = *(*int32)(unsafe.Add(a, uint32(G)))
	aS = m.G0
	c = aS - 48
	m.G0 = c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if T != 139 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(af)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	m.StepsLeft = b - 1
	bd = Fn17032(m, c+12, bc)
	a = m.M
	b = m.StepsLeft
	f = bd
b:
	m.G0 = c + 48
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+83)))
	if bf == 0 {
		goto n
	}
	K = R
o:
	ag = S + 1
	if ag < K {
		G = G + 16
		H = H + 40
		R = K
		S = ag
		goto l
	}
d:
	m.G0 = d - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	if ah&68 == 0 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if at != 168 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+44))
	O = int32(*(*int16)(unsafe.Add(a, uint32(z)+32)))
	if 0 <= O {
		Q = O
		goto h
	}
	P = int32(*(*int16)(unsafe.Add(a, uint32(A)+32)))
	if 0 <= P {
		Q = P
		goto h
	}
	B = 8717463
p:
	if base.B2i32(ah&4 == 0) == 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+83)))
	if aF != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+116))
	m.StepsLeft = b - 1
	aH = Fn16363(m, aG+h, B, -1, -1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
g:
	if n == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aL = Fn18585(m, n)
	a = m.M
	b = m.StepsLeft
	C = aL + 1
	m.StepsLeft = b - 1
	t = Fn16258(m, q, base.I64_extend_i32_u(C))
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if t == 0 {
		goto s
	}
	if C == 0 {
		u = t
		goto e
	}
	base.MemoryCopy(m, t, n, C)
	u = t
e:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+83)))
	if aO != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+116))
	m.StepsLeft = b - 1
	aQ = Fn16363(m, aP+h, u, -1, 10717)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto c
h:
	au = *(*int32)(unsafe.Add(a, uint32(A)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au+Q*12)))
	B = av
	goto p
q:
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	m.StepsLeft = b - 1
	ax = Fn16394(m, q, 8506370, y+-48)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+83)))
	if aA != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+116))
	m.StepsLeft = b - 1
	aC = Fn16363(m, aB+h, ax, -1, 10717)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	aJ = Fn16394(m, q, 8756867, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = aJ
	goto e
s:
	u = 0
	goto e
m:
	if T != 168 {
		goto t
	}
	w = int32(*(*int16)(unsafe.Add(a, uint32(v)+32)))
	o = I
	U = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 0 < W {
		goto v
	}
w:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	j = aV
	p = 0
	k = U
i:
	if p != 0 {
		goto x
	}
	ab = j
y:
	if ab != 0 {
		o = j
		U = k
		goto u
	}
	x = 0
	if p == x {
		f = x
		goto b
	}
	if k != 0 {
		goto z
	}
	if w < 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = a4 + w*12
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+10)))
	if a5&4 != 0 {
		goto B
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	ae = int32(uint32(a7) >> 4)
	if ae == 0 {
		f = x
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[109])))
	f = a8
	goto b
t:
	f = 0
	goto b
C:
	Z = *(*int32)(unsafe.Add(a, uint32(i-36)))
	aa = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i-31))))
	if aW&4 == aa {
		j = o
		p = Z
		k = aa
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	j = o
	p = Z
	k = aY
	goto i
v:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+28))
	i = V + 52
	X = W
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i-28)))
	if aU == aT {
		goto C
	}
	Y = X - 1
	if Y != 0 {
		i = i + 48
		X = Y
		goto D
	}
	goto w
x:
	ab = 0
	goto y
z:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aZ <= w {
		f = x
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(ac+w<<4+8)))
	m.StepsLeft = b - 1
	a3 = Fn17032(m, c+12, a2)
	a = m.M
	b = m.StepsLeft
	f = a3
	goto b
A:
	f = 8803052
	goto b
B:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	a6 = Fn18585(m, ad)
	a = m.M
	b = m.StepsLeft
	f = a6 + ad + 1
	goto b
n:
	bg = *(*int32)(unsafe.Add(a, uint32(E)+116))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(E)+146)))
	m.StepsLeft = b - 1
	bi = Fn16363(m, bg+bh*40+H, f, -1, -1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	K = bk
	goto o
}
func Fn17304(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, R, c, s, g, S, h, T, U, t, u, V, f, v, W, X int32
	var w, x, y, z, i, Y, Z, A, aa, ab, j, ac, ad, B, ae, af int32
	var C, D, E, F, G, k, l, n, o, ag, ah, H, I, ai, aj, ak int32
	var al, p, d, am, an, ao, ap, J, aq, ar, as, at, au, K, av, L int32
	var N, q, aw, r, ax, ay, az, aA, aB, O int32
	var P, Q, aC int64
	e = 0
	P = 0
	R = m.G0
	c = R - 96
	m.G0 = c
	s = 48
	base.MemoryFill(m, c+s, e, s)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if uint32(g-5) <= 4294967292 {
		goto f
	}
	h = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto g
	}
	t = 1
	m.StepsLeft = b - 1
	u = Fn690(m, h, t)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u != 0 {
		f = u
		goto c
	}
	E = h
	F = t
	G = 4
h:
	k = 9
	l = E
	n = G
	o = F
d:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn673(m, k, o, ag, n, l)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn709(m, c+24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	m.G0 = c + 96
	m.StepsLeft = b
	return
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H-8)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+60))
	if ai == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	d = Fn5022(m, 1, 72)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = 0
	m.StepsLeft = b - 1
	aq = Fn16439(m, an, f+16, ao, ap|1, d, 11072, J, J)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	Fn672(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		k = 1
		l = 0
		n = e
		o = e
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	v = l0 - -64
	m.StepsLeft = b - 1
	W = Fn708(m, v, c+48, c+24, c+12)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto l
	}
	if g == 2 {
		goto b
	}
	i = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y == 4 {
		goto m
	}
	A = 3
	m.StepsLeft = b - 1
	aa = Fn697(m, i, c+20, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		C = i
		D = A
		goto n
	}
o:
	if g != 4 {
		goto b
	}
	j = l0 + 96
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ac == 4 {
		goto p
	}
	B = 4
	m.StepsLeft = b - 1
	ae = Fn697(m, j, c+16, B)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto b
	}
	C = j
	D = B
n:
	E = C
	F = D
	G = 0
	goto h
g:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	f = U
	goto c
l:
	w = 2
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto q
	}
	y = 9
r:
	if x != 0 {
		goto s
	}
	z = 12
t:
	k = y
	l = v
	n = z
	o = w
	goto d
q:
	y = w
	goto r
s:
	z = 0
	goto t
m:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	goto b
j:
	aj = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8719778, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
k:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if as&64 == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = Q
	aC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aC
	au = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = au
	if base.I32_wrap_i64(Q) == 13690272 {
		goto w
	}
x:
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q != 0 {
		goto y
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if r != 0 {
		goto A
	}
B:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = d
	O = 3
	goto i
u:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
	goto v
w:
	m.StepsLeft = b - 1
	K = Fn4999(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = d + 12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	base.MemoryCopy(m, K, N, int32(156))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	goto x
y:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aw + 1
	goto z
A:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ax + 1
	goto B
}
func Fn17430(m *base.Module, l0 int32, l1 int32) {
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
	F = Fn710(m, E, 8943621, b)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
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
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if ae != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, _consts[110]))
	w = 0
	m.StepsLeft = c - 1
	ag = Fn528(m, af, w, 8610536, w)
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
	J = *(*int32)(unsafe.Add(a, _consts[110]))
	p = 0
	m.StepsLeft = c - 1
	K = Fn528(m, J, p, 8455263, p)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	O = *(*int32)(unsafe.Add(a, _consts[113]))
	q = 0
	m.StepsLeft = c - 1
	P = Fn528(m, O, q, 8398981, q)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
j:
	at = *(*int32)(unsafe.Add(a, _consts[110]))
	C = 0
	m.StepsLeft = c - 1
	au = Fn528(m, at, C, 8804867, C)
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
	A = Fn17431(m, ao, f, ap, g)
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
	ai = *(*int32)(unsafe.Add(a, _consts[110]))
	x = 0
	m.StepsLeft = c - 1
	aj = Fn528(m, ai, x, 8879378, x)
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
	X = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if X != 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, _consts[110]))
	u = 0
	m.StepsLeft = c - 1
	Z = Fn528(m, Y, u, 8610394, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
t:
	U = *(*int32)(unsafe.Add(a, _consts[110]))
	t = 0
	m.StepsLeft = c - 1
	V = Fn528(m, U, t, 8573531, t)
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
	ab = *(*int32)(unsafe.Add(a, _consts[110]))
	v = 0
	m.StepsLeft = c - 1
	ac = Fn528(m, ab, v, 8573627, v)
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
func Fn17467(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn3195(m, au+16, 8766836, t, t, t)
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
	ax = Fn528(m, aw, F, 8765796, F)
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
	Fn671(m)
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
	R = *(*int32)(unsafe.Add(a, _consts[110]))
	w = 0
	m.StepsLeft = b - 1
	S = Fn528(m, R, w, 8455263, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	c = Fn5014(m, e&-8+24)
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
	aC = Fn3161(m, i, H, e)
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
	y = Fn4536(m, g+36, 8547071, 14)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		as = *(*int32)(unsafe.Add(a, _consts[85]))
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
	ap = Fn3174(m, k, ao, 0)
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
	j = Fn3195(m, W+16, 8766836, p, p, p)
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
	r = Fn1386(m, q, 0, ag&1)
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
	Fn1392(m, j+8, r)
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
	aa = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	ab = Fn528(m, aa, 0, 8940859, d)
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
	C = 8469523
	goto w
x:
	q = 8648872
	goto y
z:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	ak = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	al = Fn528(m, ak, 0, 8908240, d+16)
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
	az = Fn3174(m, u, G, G)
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
	aJ = Fn528(m, aI, I, 8765796, I)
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
A:
	m.StepsLeft = b - 1
	aG = Fn3155(m, i, 3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto B
m:
	m.StepsLeft = b - 1
	aO = Fn1393(m, l)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1394(m, l)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	aT = Fn3155(m, i, 3)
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
func Fn17483(m *base.Module, l0 int32, l1 int32) {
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
	S = Fn710(m, R, 8605104, c - -64)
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
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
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
	ah = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	ai = Fn528(m, ah, 0, 8727199, c)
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
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	u = 0
	m.StepsLeft = b - 1
	X = Fn528(m, W, u, 8455314, u)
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
	aa = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	ab = Fn528(m, aa, 0, 8709196, c+48)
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
	g = *(*int32)(unsafe.Add(a, _consts[117]))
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
	Fn4966(m, g)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, _consts[118]))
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
	Fn4966(m, h)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, _consts[118])) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	m.StepsLeft = b - 1
	aQ = Fn17527(m, aP, c+76)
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
	aS = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	aT = Fn528(m, aS, 0, 8515931, c+16)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn4966(m, aV)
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
	al = Fn17360(m, c+76)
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
	az = Fn18572(m, j+16, f+16, B)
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
	ap = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	aq = Fn528(m, ap, 0, 8646865, c+32)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	au = Fn4520(m, f)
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
	Fn18598(m, g)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	m.StepsLeft = b - 1
	Fn18598(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn17493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = Fn17501(m, l0, l5, l1, l2, l3)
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
	Fn3094(m, l0, l5, l3, 19, 8908636, c+32)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn841(m, d)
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
	Fn3094(m, l0, l5, l3, 61, 8555114, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = a - 1
	Fn17539(m)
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
	e = Fn17355(m, L+16, at, N, N, c+92)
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
	q = *(*int32)(unsafe.Add(b, _consts[119]))
	if g != q {
		goto r
	}
s:
	m.StepsLeft = a - 1
	Fn841(m, d)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aC = Fn17494(m, 8899711, 1, e+36)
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
	Fn841(m, d)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn3094(m, l0, l5, l3, 61, 8897025, c+16)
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
	Fn841(m, d)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = l1
	m.StepsLeft = a - 1
	Fn3094(m, l0, l5, l3, 44, 8937491, c+80)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
t:
	H = j + 16
	I = 8542061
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
	J = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[120]))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(ak)+uint32(_consts[120]))))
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
	Fn3094(m, l0, l5, l3, 16, 8555139, c+48)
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
	Fn3094(m, l0, l5, l3, 16, 8515931, c - -64)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+92))
	m.StepsLeft = a - 1
	Fn4966(m, aw)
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
	V = Fn4536(m, U, w, f)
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
	Fn841(m, d)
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
	aL = Fn17494(m, w, f, U)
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
	aG = Fn3193(m, aF, l3, l5)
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
func Fn17926(m *base.Module) int32 {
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
	Fn17923(m, c+36)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[121]))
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
	Fn4682(m, c+16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn1923(m, at)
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
	aE = *(*int32)(unsafe.Add(a, _consts[85]))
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
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ad != 10 {
		o = E
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[121]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if ae != 7 {
		o = E
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b - 1
	ag = Fn4538(m, af, e)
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
	aj = Fn5047(m, c+40, t, 0)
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
	Fn1914(m, c+40, o, c+36)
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
	Fn18325(m, 0, 2, 8757678, c)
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
	an = Fn5047(m, c+40, v, 0)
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
	l = Fn5019(m, d, 1, f, 24)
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
	i = Fn5014(m, f&-8+24)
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
func Fn18206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 4148
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 4140
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 4156
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 4144
	m.StepsLeft = b - 1
	z = Fn710(m, y, 8605067, c)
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
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	if D == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	m.StepsLeft = b - 1
	G = Fn18207(m, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	m.StepsLeft = b - 1
	g = Fn13280(m, J, c+32)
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
	Fn18325(m, w, 2, 8771556, w)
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
	Fn18187(m, p)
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
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8630137, 0)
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
	L = 13691280
	N = *(*int32)(unsafe.Add(a, _consts[128]))
	k = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = k
	O = 13691268
	P = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = k
	Q = 13691284
	R = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = k
	S = 13691288
	T = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = 0
	U = 13691276
	r = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	X = m.G0
	d = X - 32
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, _consts[133]))
	if Y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	s = Fn5305(m, g, 0, d+28)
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
	j = Fn5806(m, t, g)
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
	ak = Fn5839(m, f, 0, V, W)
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
	Fn5814(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 0
d:
	*(*int32)(unsafe.Add(a, _consts[128])) = N
	*(*int32)(unsafe.Add(a, _consts[129])) = P
	*(*int32)(unsafe.Add(a, _consts[130])) = R
	*(*int32)(unsafe.Add(a, _consts[131])) = T
	*(*int32)(unsafe.Add(a, _consts[132])) = r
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
	Fn5813(m, s, 8509363, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = e
	goto c
n:
	Z = *(*int32)(unsafe.Add(a, _consts[133]))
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
	Fn5813(m, 1524, 8509381, d+16)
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
	Fn5520(m, i, i, i, 1, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	Fn5301(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = i
	goto c
r:
	*(*int32)(unsafe.Add(a, _consts[134])) = 1
	goto s
k:
	v = 0
	m.StepsLeft = b - 1
	Fn4505(m, v, 8771556, v)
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
	ap = Fn720(m, l1, l2, n, n, n)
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
	Fn5814(m, h)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18317(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 31
	if H == 8 {
		goto h
	}
	s = 0
i:
	m.StepsLeft = b - 1
	J = Fn711(m, G, s, 8765742, c)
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
	P = Fn5304(m, x)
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
	Fn4505(m, u, 8455221, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	O = *(*int32)(unsafe.Add(a, _consts[85]))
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
	j = Fn5028(m, i, 1, 24)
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
	ac = *(*int32)(unsafe.Add(a, _consts[85]))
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
	k = Fn5019(m, d, 1, f, 24)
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
	h = Fn5014(m, f&-8+24)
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
	ag = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto a
n:
	base.MemoryCopy(m, D, g+16, i)
	goto o
}
func Fn18503(m *base.Module, l0 float64) float64 {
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
func Fn18730(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	F = Fn710(m, E, 8765717, c)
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
	d = Fn15121(m, H)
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
	Fn680(m, 1, 8592559, 0)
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
	Q = Fn18585(m, n)
	a = m.M
	b = m.StepsLeft
	if Q != y {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	z = Fn3195(m, n, 8766836, 8, 0, S)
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
	e = Fn15131(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	f = Fn5014(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	g = Fn5014(m, A&-8+24)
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
	Fn15135(m, f, d, e, I, J)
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
	Fn15136(m, g+16, d, e, f, n, y)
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
	Fn15136(m, j, d, e, f, j, as)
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
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15132(m, d, e)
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
	h = Fn5017(m, u, 2, 24)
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
	Fn4966(m, g)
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
	Fn680(m, 2, 8491310, 0)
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
	p = Fn3161(m, o, i, 1024)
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
	ah = Fn3155(m, o, 3)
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
	Fn15132(m, d, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, g)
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
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>4))+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aA)
	w = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB&15)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(k+w))) = uint8(aC)
	k = k + 2
	l = l + w
	v = v - w
	goto q
}
func Fn18784(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn673(m, W, Y, Z, aa, X)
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
	Fn672(m, ac, 2)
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
	bD = *(*int32)(unsafe.Add(a, _consts[138]))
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
	f = *(*int32)(unsafe.Add(a, _consts[138]))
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
	Fn4966(m, c)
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
	Fn4966(m, d)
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
	Fn2746(m, aJ)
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn2746(m, g)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
Z:
	m.StepsLeft = b - 1
	Fn18598(m, c)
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
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
U:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
