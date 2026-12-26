package p31

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p25"
	"unsafe"
)

func Fn799(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, g, d, h, al, am, u, v, F, G, H, w, I, J, an, K int32
	var j, ao, i, L, x, y, N, O, o, ap, P, aq, Q, z, ar, R int32
	var as, q, S, at, r, T, p, au, A, B, U, V, k, s, av, aw int32
	var W, l, ax, X, ay, e, az, aA, aB, f, aC, aD, Y, aE, aF, aG int32
	var Z, c, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, n, a5, a6, a7, aa, a8 int32
	var a9, C, ab, ba, ac, t, bb, bc, bd, D, be, ad, bf, ae, bg, af int32
	var bh, bi, bj, bk, bl, ag, ah, bm, bn, bo, bp, bq, E, ai, br, aj int32
	var bs, bt, bu, bv, bw, bx, by int64
	_, _, _, _ = aE, aS, bi, bl
	ak = m.G0
	g = ak - 80
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch h - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if 1 < uint32(h) {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	q = an
h:
	S = base.I32_extend8_s(q)
	if 57 < S {
		goto b
	}
	if S <= 47 {
		goto n
	}
o:
	r = d + 16
	T = g + 4
	p = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	A = base.B2i32(au == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(r+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		l = p
		goto d
	}
	U = h - A
	V = 10
	if base.B2i32(V < U)|base.B2i32(U == V)&base.B2i32(51 <= B) != 0 {
		l = p
		goto d
	}
	k = B - 48
	s = A + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	if h == s {
		goto q
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	W = (aw - 48) & 255
	if 9 < uint32(W) {
		l = p
		goto d
	}
	k = k*10 + W
	s = s + 1
	goto p
i:
	m.G0 = g + 80
	m.StepsLeft = b
	return aj
g:
	aj = -1
	goto i
c:
	aj = 0
	goto i
b:
	X = d + 16
	m.StepsLeft = b - 1
	ay = Fn10596(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4499(m, 8720721, 6, X, ay, 8664704, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = m.G0
	f = aB - 160
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = e
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aC&64 == 0 {
		goto r
	}
	Y = 6
s:
	aE = 12715493
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aG = 1
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = Y
	Z = 8
	c = f + Z
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	aN = 12622576
	bs = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bt
	m.StepsLeft = b - 1
	Fn414(m, aN, 4)
	a = m.M
	b = m.StepsLeft
	bu = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bu
	aO = 12622612
	bv = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bv
	m.StepsLeft = b - 1
	Fn414(m, aO, Z)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aP
	bw = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bx
	m.StepsLeft = b - 1
	Fn531(m)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aR
	aS = 12715468
	by = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(by, int64(32))
	aT = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aT
	aU = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aU
	aV = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aW
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aY
	aZ = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a2
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a3
	m.StepsLeft = b - 1
	Fn649(m, f+144, aA)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
	m.StepsLeft = b - 1
	n = Fn4970(m, 32768)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = n
	*(*int32)(unsafe.Add(a, _consts[15])) = 8
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 32768
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 16
	m.StepsLeft = b - 1
	a6 = Fn629(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[27]))
	if a6 != 0 {
		goto t
	}
	t = aa
u:
	bb = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(g+76))) = bb
	m.StepsLeft = b - 1
	Fn638(m, f+8)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(aF)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+153)))
	if bd == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+144))
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = be - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, D)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
j:
	m.G0 = f + 160
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae&64 != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	af = bg - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto f
	}
	if ae&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
f:
	if t == 0 {
		goto g
	}
	bi = 12715736
	bj = *(*int32)(unsafe.Add(a, _consts[28]))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, _consts[28])) = bk
	bl = 12715544
	ag = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ag | 320
	ah = g + 8
	m.StepsLeft = b - 1
	Fn4743(m, ah)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4784(m, l0, t+12, 1)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = ag
	*(*int32)(unsafe.Add(a, _consts[28])) = bj
	m.StepsLeft = b - 1
	Fn4744(m, ah)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn602(m, t)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+76))
	E = bq
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	Fn4930(m, E)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ai != 0 {
		E = ai
		goto w
	}
	goto c
e:
	K = d + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if base.B2i32(j != 39)&base.B2i32(j != 34) != 0 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+K-1))))
	if ao != j {
		goto k
	}
	i = h - 2
	if i != 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q == 0 {
		goto b
	}
	z = Q
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	ar = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ar&64 != 0 {
		goto z
	}
	R = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	goto c
m:
	u = d + 16
	v = 8542427
	F = 5
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if G == H {
		goto C
	}
	J = G - H
D:
	if J != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if al == 1819047278 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if am != 1702195828 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
C:
	w = 1
	I = F - w
	if I != 0 {
		u = u + w
		v = v + w
		F = I
		goto B
	}
	J = 0
	goto D
k:
	if h != 2 {
		q = j
		goto h
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if as != 23899 {
		q = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10397548
	goto c
x:
	L = d + 17
	x = i
	y = L
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	o = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	P = o + 16
	if i != 0 {
		goto H
	}
I:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(P+i))) = uint8(aq)
	z = o
	goto y
G:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if N == 92 {
		goto b
	}
	O = 1
	if j != N {
		x = x - O
		y = y + O
		goto F
	}
	goto b
a:
	m.StepsLeft = b
	return 0
H:
	base.MemoryCopy(m, P, L, i)
	goto I
z:
	R = 6
	goto A
n:
	if q != 45 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((at-58)&255) < 246 {
		goto b
	}
	goto o
J:
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	goto c
d:
	goto J
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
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
	*(*int32)(unsafe.Add(a, uint32(T))) = 0 - k
	goto L
r:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
	Y = 262
	goto s
t:
	m.StepsLeft = b - 1
	Fn602(m, aa)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	C = a9
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	Fn4930(m, C)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ab != 0 {
		C = ab
		goto M
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = ac
	t = ac
	goto u
v:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, l, c, t, n, o, ag, ah, ai, p, u, aj, f, v, q int32
	var w, ak, x, al, y, z, A, B, am, C, h, an, ao, i, ap, D int32
	var aq, E, ar, as, at, au, F, av, aw, ax, G, H, I, ay, az, J int32
	var K, L, aA, aB, aC, aD, aE, aF, aG, aH, r, N, aI, O, P, aJ int32
	var aK, aL, aM, Q, aN, aO, j, R, S, T, U, V, W, s, X, Y int32
	var aP, aQ, Z, aR, aS, k, aT, aU, aa, aV, ab, ac, ad, d int32
	var aW, aX, aY, aZ, ae, af, a0, a1, a2, a3 int64
	g = m.G0
	e = g + -64
	m.G0 = e
	l = -2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		d = l
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto i
	default:
		d = l
	case 3:
		goto j
	case 6:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	}
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return d
c:
	d = 0
	goto a
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch ax - 2 {
	case 0:
		goto n
	default:
		d = l
		goto a
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	}
l:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	m.StepsLeft = b - 1
	Fn723(m, l3, 8404408, 9, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b - 1
	Fn723(m, l3, 8594304, 7, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	F = 3
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	Fn723(m, l3, 8530665, F, int32(uint32(av&8)>>(uint(F)%32)))
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto c
j:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(E)
	d = E
	goto a
i:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 0
	an = base.B2i32(l2 != h)
	ao = m.G0
	i = ao - 16
	m.G0 = i
	m.StepsLeft = b - 1
	ap = Fn10411(m, C, 3, h)
	a = m.M
	b = m.StepsLeft
	if l2 != h {
		goto t
	}
	D = 4
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = ap&-5 | D
	m.StepsLeft = b - 1
	aq = Fn10411(m, C, 4, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 16
	if aq == -1 {
		d = -1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(an)
	d = am
	goto a
m:
	if l2 == -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(l2)
e:
	n = -1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == n {
		d = n
		goto a
	}
	if l2 != 0 {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if ag&4 != 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah != 1 {
		y = o
		goto w
	}
f:
	ai = 12801
	p = g + -48
	u = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	v = -1
	if p == u {
		q = v
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(p)))
	if 2147482 < uint64(ae) {
		q = v
		goto g
	}
	af = 1000
	a0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	a1 = base.I64_div_s(a0, af)
	q = base.I32_wrap_i64(ae*af + a1)
g:
	m.StepsLeft = b - 1
	w = Fn10412(m, f+8, 1, q)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*int16)(unsafe.Add(a, uint32(f)+14)))
	m.G0 = f + 16
	if 0 < w {
		goto x
	}
	x = w
y:
	if x <= 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	y = al
w:
	z = 1
	m.StepsLeft = b - 1
	A = Fn10458(m, y, g+-52, z, z)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		d = n
		goto a
	}
	if 0 <= A {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[30]))
	d = 0 - base.B2i32(B != 6)&base.B2i32(B != 35)
	goto a
v:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aW != -1 {
		t = c + 8
		aY = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = aY
		aZ = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = aZ
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	aX = int64(*(*int32)(unsafe.Add(a, _consts[31])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX
	goto e
x:
	x = ak
	goto y
t:
	D = h
	goto u
b:
	m.StepsLeft = b
	return 0
s:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>1)&12)+uint32(_consts[32])))
	if uint32(aa-4) < 4294967293 {
		ac = 28
		goto h
	}
	m.StepsLeft = b - 1
	aV = m.Wasi_snapshot_preview1.Sock_shutdown(m, aT, aa)
	a = m.M
	b = m.StepsLeft
	ab = aV & 65535
	if ab != 0 {
		ac = ab
		goto h
	}
	ad = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ad
	goto c
q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	Q = 3
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if j&Q != 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aS = Fn10458(m, aR, aO, aN, base.B2i32(aM&Q != 0))
	a = m.M
	b = m.StepsLeft
	k = aS
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = k
	goto c
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if aG != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aH = Fn10459(m, aD, aF, aE, aC&1)
	a = m.M
	b = m.StepsLeft
	r = aH
C:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = r
	N = 0
	if r != -1 {
		d = N
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[30]))
	O = 0
	m.StepsLeft = b - 1
	P = Fn824(m, aI, O, O)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	m.StepsLeft = b - 1
	Fn3058(m, l0, 0, 2, 1, 54, 8461360, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, P)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	d = N
	goto a
p:
	J = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	L = J - K&1
	m.StepsLeft = b - 1
	aA = Fn823(m, (l3+56)&(K<<30>>31), L&(l3+48), L&(l3+52))
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aA
	d = J
	goto a
o:
	G = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	I = G - H&1
	m.StepsLeft = b - 1
	ay = Fn823(m, (l3+56)&(H<<30>>31), I&(l3+48), I&(l3+52))
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ay
	d = G
	goto a
n:
	*(*int32)(unsafe.Add(a, _consts[30])) = 52
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = -1
	d = 0
	goto a
B:
	*(*int32)(unsafe.Add(a, _consts[30])) = 52
	r = -1
	goto C
A:
	R = 52
	S = l3 + R
	T = j & 1
	U = 48
	V = l3 + U
	W = l3 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, _consts[30])) = R
	s = -1
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != 0 {
		goto D
	}
	if j&2 != 0 {
		goto E
	}
F:
	if T == 0 {
		k = s
		goto d
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = Z
	*(*int32)(unsafe.Add(a, uint32(V))) = Z
	k = s
	goto d
D:
	Y = 0 - T
	m.StepsLeft = b - 1
	Fn822(m, g+-48, X, j<<30>>31&W, Y&V, Y&S)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	k = s
	goto d
E:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	goto F
h:
	*(*int32)(unsafe.Add(a, _consts[30])) = ac
	ad = -1
	goto z
}
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bk, c, at, h, v, bl, bm, au, av, J, K, L, N, bn, bo, aw int32
	var ax, O, ay, bp, bq, br, bs, az, bt, w, bu, aA, aB, P, Q, R int32
	var S, bv, bw, aC, aD, T, bx, x, aE, by, y, bz, i, j, bA, aF int32
	var bB, aG, d, aH, bC, bD, U, V, bE, aI, W, aJ, z, A, bF, aK int32
	var bG, bH, aL, X, aM, Y, B, bI, aN, bJ, bK, bL, bM, Z, k, C int32
	var aO, aa, bN, D, aP, l, bO, ab, ac, aQ, aR, f, E, bP, bQ, aS int32
	var g, bR, bS, bT, bU, bV, bW, bX, bY, F, G, bZ, n, o, b0, aT int32
	var b1, aU, e, H, aV, aW, aX, ad, p, ae, q, af, aY, b2, b3, ag int32
	var aZ, a0, a1, ah, ai, b4, b5, b6, a2, a3, a4, aj, r, ak, s, al int32
	var a5, b7, b8, am, a6, a7, a8, an, ao, b9, ca, cb, a9, ap, ba, t int32
	var cc, cd, bb, bc, u, bd, be, ce, bf, cf, cg, ch, ci, cj, I, aq int32
	var ar, bg, bh, bi, bj, ck, cl, cm, as, cn, co int32
	_ = bC
	bk = m.G0
	c = bk - 32
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, _consts[33]))
	if at != 0 {
		goto r
	}
	h = l4
s:
	switch l3 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
r:
	h = at
	goto s
g:
	I = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = bb + I
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bg = 0
	if base.B2i32(base.B2i32(ar == 9)|base.B2i32(ar == 61) == bg)&base.B2i32(ar != 32) == bg {
		goto x
	}
	bh = u - I - 4
	m.StepsLeft = b - 1
	bi = Fn4501(m, l4, aq, bh)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto y
	}
	as = bi
z:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	if cn != 7 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, _consts[33])) = co
	goto b
h:
	cj = 0
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(cj)
	goto b
A:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	m.StepsLeft = b - 1
	cg = Fn4988(m, bf+16, cf)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cg
	m.StepsLeft = b - 1
	Fn70(m, 12628552, c+8)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
u:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(H) < 4 {
		goto h
	}
	aV = e + 16
	aW = 8638291
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if aX != 0 {
		goto B
	}
	a1 = aW
C:
	ah = a1
	ai = 0
i:
	m.StepsLeft = b - 1
	b4 = Fn10497(m, ai)
	a = m.M
	b = m.StepsLeft
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	m.StepsLeft = b - 1
	b6 = Fn10497(m, b5)
	a = m.M
	b = m.StepsLeft
	if b4-b6 == 0 {
		goto D
	}
	a3 = 8616636
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if a4 != 0 {
		goto E
	}
	a8 = a3
F:
	an = a8
	ao = 0
j:
	m.StepsLeft = b - 1
	b9 = Fn10497(m, ao)
	a = m.M
	b = m.StepsLeft
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	m.StepsLeft = b - 1
	cb = Fn10497(m, ca)
	a = m.M
	b = m.StepsLeft
	if b9-cb != 0 {
		goto h
	}
	a9 = 1
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(a9)
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(a9)
	ap = e + 20
	ba = H - 4
	t = ap
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) < uint32(ap+ba) {
		goto H
	}
	bb = ap
	bc = ba
I:
	if bc == 0 {
		goto b
	}
	u = H
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 4 {
		goto g
	}
	bd = e + 15 + u
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if base.B2i32(be != 92)&base.B2i32(be != 47) != 0 {
		goto g
	}
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(ce)
	u = u - 1
	goto J
v:
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aH == 0 {
		goto K
	}
	U = aH
L:
	V = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(V+(bE|U)<<2)))
	if aI == -1 {
		goto k
	}
	W = aI + V
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aJ == d {
		Y = W
		goto l
	}
	z = W
	A = aJ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if base.B2i32(A == 0)|base.B2i32(bF != U) != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aK != bG {
		goto m
	}
	m.StepsLeft = b - 1
	bH = Fn10583(m, A+16, d+16, aK)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		Y = z
		goto l
	}
m:
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aL == -1 {
		goto k
	}
	X = aL + V
	aM = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aM != d {
		z = X
		A = aM
		goto M
	}
	Y = X
l:
	B = Y
N:
	if B != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	aN = Fn10607(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	m.StepsLeft = b - 1
	Fn4504(m, aN, 8, 510, 1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bL = Fn4537(m, h, bK, c+8)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Z = bL
Q:
	if l2 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if C == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < aa {
		goto d
	}
	if aa <= 47 {
		goto R
	}
S:
	D = k + 16
	aP = c + 28
	l = 0
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ab = base.B2i32(bO == 45)
	ac = int32(*(*int8)(unsafe.Add(a, uint32(D+ab))))
	if base.B2i32(ac == 48)&base.B2i32(2 <= uint32(C)) != 0 {
		g = l
		goto c
	}
	aQ = C - ab
	aR = 10
	if base.B2i32(aR < aQ)|base.B2i32(aQ == aR)&base.B2i32(51 <= ac) != 0 {
		g = l
		goto c
	}
	f = ac - 48
	E = ab + 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	if C == E {
		goto U
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(D+E))))
	aS = (bQ - 48) & 255
	if 9 < uint32(aS) {
		g = l
		goto c
	}
	f = f*10 + aS
	E = E + 1
	goto T
t:
	if l1 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if bl != 0 {
		x = v
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bm == 9 {
		goto V
	}
	w = v
W:
	bu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bu != 14 {
		x = w
		goto e
	}
	aA = w + 16
	aB = 8495196
	if aA == aB {
		goto X
	}
	P = aA
	Q = aB
	R = 14
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto Z
	}
	S = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[36]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[36]))))
	if aC == aD {
		P = P + S
		Q = Q + S
		R = R - S
		goto Y
	}
	T = aC - aD
o:
	if T == 0 {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = bx
e:
	m.StepsLeft = b - 1
	aE = Fn4537(m, h, x, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bz&64 != 0 {
		goto aa
	}
	i = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	j = Fn4928(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	aF = j + 16
	if i != 0 {
		goto ab
	}
ac:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aF))) = uint8(bB)
	aG = j
ad:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG
	goto b
V:
	au = v + 16
	av = 8495201
	if au == av {
		goto ae
	}
	J = au
	K = av
	L = 9
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto ag
	}
	N = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[36]))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[36]))))
	if aw == ax {
		J = J + N
		K = K + N
		L = L - N
		goto af
	}
	O = aw - ax
p:
	if O == 0 {
		goto ah
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if bt != 0 {
		x = az
		goto e
	}
	w = az
	goto W
ae:
	O = 0
	goto p
ag:
	O = 0
	goto p
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	m.StepsLeft = b - 1
	bq = Fn4988(m, ay+16, bp)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	m.StepsLeft = b - 1
	Fn70(m, 12628580, c+8)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
X:
	T = 0
	goto o
Z:
	T = 0
	goto o
aa:
	aG = y
	goto ad
ab:
	base.MemoryCopy(m, aF, y+16, i)
	goto ac
K:
	m.StepsLeft = b - 1
	bC = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = bD
	goto L
k:
	B = 0
	goto N
O:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if bI == 7 {
		Z = B
		goto Q
	}
	goto P
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if bZ&64 != 0 {
		goto ai
	}
	n = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.StepsLeft = b - 1
	o = Fn4928(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 644245094401
	aT = o + 16
	if n != 0 {
		goto aj
	}
ak:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(n+aT))) = uint8(b1)
	aU = o
	goto q
n:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	bX = Fn4551(m, bW, l1)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	F = bX
	goto f
d:
	m.StepsLeft = b - 1
	bU = Fn4537(m, aO, k, l1)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	F = bU
	goto f
R:
	if aa != 45 {
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((bN-58)&255) < 246 {
		goto d
	}
	goto S
al:
	if g == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bS = Fn4553(m, aO, bR, l1)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	F = bS
	goto f
c:
	goto al
U:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bP == 45 {
		goto am
	}
	if f < 0 {
		g = l
		goto c
	}
an:
	g = 1
	goto c
am:
	if f-1 < 0 {
		g = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0 - f
	goto an
ai:
	aU = G
	goto q
aj:
	base.MemoryCopy(m, aT, G+16, n)
	goto ak
B:
	ad = e + 17
	p = aW
	ae = 3
	q = aX
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aY = 0
	if base.B2i32(af == aY)|base.B2i32(ae == aY) != 0 {
		ah = p
		ai = q
		goto i
	}
	if q != af {
		goto ap
	}
aq:
	ag = 1
	aZ = p + ag
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a0 != 0 {
		ad = ad + ag
		p = aZ
		ae = ae - ag
		q = a0
		goto ao
	}
	a1 = aZ
	goto C
ap:
	m.StepsLeft = b - 1
	b2 = Fn10497(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b3 = Fn10497(m, af)
	a = m.M
	b = m.StepsLeft
	if b2 != b3 {
		ah = p
		ai = q
		goto i
	}
	goto aq
D:
	a2 = 1
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(a2)
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(a2)
	bb = e + 20
	bc = H - 4
	goto I
E:
	aj = e + 17
	r = a3
	ak = 3
	s = a4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	a5 = 0
	if base.B2i32(al == a5)|base.B2i32(ak == a5) != 0 {
		an = r
		ao = s
		goto j
	}
	if s != al {
		goto as
	}
at:
	am = 1
	a6 = r + am
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a7 != 0 {
		aj = aj + am
		r = a6
		ak = ak - am
		s = a7
		goto ar
	}
	a8 = a6
	goto F
as:
	m.StepsLeft = b - 1
	b7 = Fn10497(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b8 = Fn10497(m, al)
	a = m.M
	b = m.StepsLeft
	if b7 != b8 {
		an = r
		ao = s
		goto j
	}
	goto at
H:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cd)
	t = t + 1
	goto G
x:
	I = I + 1
	goto w
y:
	m.StepsLeft = b - 1
	bj = Fn10607(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj
	m.StepsLeft = b - 1
	Fn4504(m, bj, 8, 510, 1)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cl = Fn4544(m, l4, aq, bh, c+8)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	as = cl
	goto z
}
func Fn1785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, bI, c, af, bJ, bK, bL, bM, bN, i, bO, H, bP, aZ, a0, I int32
	var bQ, ag, J, bR, bS, ah, K, bT, bU, L, bV, g, bW, d, ai, aj int32
	var ak, l, al, bX, a1, N, am, bY, bZ, O, an, b0, b1, P, a2, n int32
	var b2, f, a3, o, p, ao, b3, a4, Q, ap, b4, b5, R, aq, b6, b7 int32
	var q, ar, as, a5, b8, b9, at, au, a6, ca, cb, av, cc, r, cd, s int32
	var aw, a7, ce, cf, a8, a9, cg, C, ch, ci, cj, ba, bb, ck, S, cl int32
	var cm, bc, bd, cn, co, T, ax, cp, be, cq, bf, bg, ay, az, cr, t int32
	var cs, ct, cu, e, cv, D, cw, cx, aA, aB, u, aC, cy, bh, bi, U int32
	var aD, cz, cA, bj, V, aE, cB, cC, W, bk, cD, bl, E, cE, cF, cG int32
	var v, w, x, aF, cH, bm, X, aG, cI, cJ, Y, aH, cK, cL, y, aI int32
	var aJ, bn, cM, cN, aK, aL, bo, cO, cP, aM, cQ, cR, aN, cS, cT, cU int32
	var cV, cW, z, A, cX, bp, cY, cZ, c0, c1, j, c2, bq, c3, br, c4 int32
	var c5, c6, bs, c7, c8, c9, da, bt, db, dc, dd, de, df, dg, Z, dh int32
	var bu, di, bv, dj, dk, dl, bw, dm, dn, h, do, bx, k, F, by, aO int32
	var aP, dp, bz, dq, bA, dr, ds, dt, aa, bB, du, bC, dv, B, bD, G int32
	var dw, ab, aQ, dx, dy, ac, aR, dz, dA, bE, aS, dB, dC, dD, dE, dF int32
	var aT, ad, dG, aU, dH, aV, aW, bF, dI, dJ, dK, dL, bG, ae, aX, dM int32
	var bH int32
	var dN, dO, dP, dQ int64
	aY = 0
	bI = m.G0
	c = bI - 144
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bJ != 7 {
		goto N
	}
	i = af
O:
	base.MemoryCopy(m, c+24, l0, int32(48))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bO != 0 {
		goto P
	}
	bH = aY
Q:
	m.G0 = c + 144
	m.StepsLeft = b
	return bH
N:
	bK = *(*int32)(unsafe.Add(a, uint32(af)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+56))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		i = bM
		goto O
	}
a:
	m.StepsLeft = b
	return 0
P:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	H = c + 112
	if l2 != 0 {
		goto R
	}
	aZ = 2
S:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 96
	a0 = 0
	I = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bQ&4 != 0 {
		goto T
	}
	ah = 8
	K = a0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == I {
		L = I
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+ah))))
	if bU != 0 {
		goto V
	}
	ah = ah + 24
	K = K + 1
	goto U
R:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bP
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = dN
	aZ = 3
	goto S
W:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	g = Fn4529(m, i, bV)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = i
	ai = aY
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = c + 76
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(l) < uint32(ak) {
		goto Y
	}
	al = l
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = bX & 4
	if a1 != 0 {
		goto aa
	}
	O = l
	an = l*24 + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == al {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+an))))
	if b1 != 0 {
		P = O
		goto o
	}
	O = O + 1
	an = an + 24
	goto ab
d:
	*(*int32)(unsafe.Add(a, uint32(c+76))) = L
	goto W
T:
	ag = 8
	J = a0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == I {
		L = I
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+ag))))
	if bS == 0 {
		ag = ag + 16
		J = J + 1
		goto ac
	}
	L = J
	goto d
V:
	L = K
	goto d
f:
	dH = *(*int32)(unsafe.Add(a, _consts[38]))
	aV = dH + g*12
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 4294967293 < uint32(aW-1) {
		goto p
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+10)))
	if bF == 255 {
		goto p
	}
	dI = bF - 1
	*(*uint8)(unsafe.Add(a, uint32(aW)+10)) = uint8(dI)
p:
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if g != dJ {
		goto ad
	}
ae:
	dK = *(*int32)(unsafe.Add(a, _consts[39]))
	if dK-1 == g {
		goto af
	}
ag:
	bH = aU
	goto Q
ah:
	aU = -1
	goto f
g:
	if n == 0 {
		aU = ai
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if b2 != 12 {
		e = n
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a3 == 10 {
		e = f
		goto b
	}
	if a3 == 0 {
		goto ai
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cc != 8 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
	if cd&64 != 0 {
		goto aj
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+184))
	bc = *(*int32)(unsafe.Add(a, uint32(cm+(f-r-32)>>2)))
	if bc != 0 {
		az = bc
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(bd)+108))
	co = *(*int32)(unsafe.Add(a, uint32(bd)+104))
	T = co
	ax = cn * 24
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 0 {
		goto al
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(T+8))))
	if cp != 0 {
		goto am
	}
an:
	bf = 24
	T = T + bf
	ax = ax - bf
	goto ak
Y:
	al = ak
	goto Z
e:
	n = 0
	goto g
o:
	if uint32(ak) <= uint32(P) {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a1 != 0 {
		goto ao
	}
	n = a2 + P*24
	goto g
aa:
	N = l
	am = l<<4 | 8
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == al {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+am))))
	if bZ != 0 {
		P = N
		goto o
	}
	N = N + 1
	am = am + 16
	goto ap
ao:
	n = a2 + P<<4
	goto g
h:
	goto ah
i:
	dG = *(*int32)(unsafe.Add(a, _consts[40]))
	if dG == 0 {
		d = aT
		ai = ad
		goto X
	}
	aU = ad
	goto f
b:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cv != 10 {
		goto aq
	}
ar:
	aA = c + 76
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(u) < uint32(aB) {
		goto as
	}
	aC = u
at:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = cy & 4
	if bh != 0 {
		goto au
	}
	bj = 1
	V = u
	aE = u*24 + 8
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == aC {
		v = bj
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+aE))))
	if cC != 0 {
		W = V
		bk = bj
		goto r
	}
	V = V + 1
	aE = aE + 24
	goto av
ai:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(p) < uint32(o) {
		goto aw
	}
	ao = p
ax:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = b3 & 4
	if a4 != 0 {
		goto ay
	}
	R = p
	aq = p*24 + 8
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == ao {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+aq))))
	if b7 != 0 {
		q = R
		goto s
	}
	R = R + 1
	aq = aq + 24
	goto az
t:
	aT = d
	ad = ai
	goto i
aw:
	ao = o
	goto ax
j:
	goto t
s:
	if uint32(o) <= uint32(q) {
		goto j
	}
	if a4 != 0 {
		goto aA
	}
	at = q
	au = q*24 + 32
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == o-1 {
		goto u
	}
	a6 = at + 1
	ca = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+au))))
	if cb == 0 {
		at = a6
		au = au + 24
		goto aB
	}
	av = a6
v:
	*(*int32)(unsafe.Add(a, uint32(aj))) = av
	goto t
ay:
	Q = p
	ap = p<<4 | 8
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == ao {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+ap))))
	if b5 != 0 {
		q = Q
		goto s
	}
	Q = Q + 1
	ap = ap + 16
	goto aC
u:
	av = o
	goto v
aA:
	ar = q
	as = q<<4 + 24
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == o-1 {
		goto u
	}
	a5 = ar + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+as))))
	if b9 == 0 {
		ar = a5
		as = as + 16
		goto aD
	}
	av = a5
	goto v
q:
	cr = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if cr&33554431 == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 111669149697
	dO = *(*int64)(unsafe.Add(a, uint32(f)))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ct
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	m.StepsLeft = b - 1
	Fn3271(m, t+24, az)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	e = f
	goto b
w:
	if ay == 0 {
		e = f
		goto b
	}
	az = ay
	goto q
aj:
	s = r
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = (f - s - 32) >> 4
	if aw < 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if ce <= aw {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a7)+184))
	a8 = *(*int32)(unsafe.Add(a, uint32(cf+aw<<2)))
	if a8 == 0 {
		bb = s
		goto y
	}
	S = a8
k:
	ay = S
	goto w
y:
	m.StepsLeft = b - 1
	ck = Fn4370(m, bb, f)
	a = m.M
	b = m.StepsLeft
	S = ck
	goto k
aF:
	ci = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+184))
	ba = *(*int32)(unsafe.Add(a, uint32(cj+(f-C-32)>>2)))
	if ba != 0 {
		S = ba
		goto k
	}
	bb = C
	goto y
x:
	a9 = 0
	cg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cg < a9 {
		S = a9
		goto k
	}
	m.StepsLeft = b - 1
	C = Fn4373(m, s)
	a = m.M
	b = m.StepsLeft
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(C)+15)))
	if ch&64 != 0 {
		s = C
		goto aE
	}
	goto aF
aG:
	ay = bg
	goto w
z:
	goto aG
al:
	bg = 0
	goto z
am:
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	if cq == f-r {
		bg = be
		goto z
	}
	goto an
aq:
	m.StepsLeft = b - 1
	D = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = 111669149697
	dP = *(*int64)(unsafe.Add(a, uint32(e)))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = cx
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	goto ar
aH:
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(x) < uint32(w) {
		goto aI
	}
	aF = x
aJ:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = cH & 4
	if bm != 0 {
		goto aK
	}
	Y = x
	aH = x*24 + 8
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == aF {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+aH))))
	if cL != 0 {
		y = Y
		goto A
	}
	Y = Y + 1
	aH = aH + 24
	goto aL
as:
	aC = aB
	goto at
c:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = v
	goto aH
r:
	if uint32(aB) <= uint32(W) {
		v = bk
		goto c
	}
	if bh != 0 {
		goto aM
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = cD + W*24
	E = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if E != 0 {
		goto aN
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
aO:
	v = 4
	goto c
au:
	bi = 1
	U = u
	aD = u<<4 | 8
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == aC {
		v = bi
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aD))))
	if cA != 0 {
		W = U
		bk = bi
		goto r
	}
	U = U + 1
	aD = aD + 16
	goto aP
aM:
	*(*int32)(unsafe.Add(a, uint32(H))) = W
	goto aO
aN:
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if cE&64 == 0 {
		cF = *(*int32)(unsafe.Add(a, uint32(E)))
		*(*int32)(unsafe.Add(a, uint32(E))) = cF + 1
		v = 262
		goto c
	}
	v = 6
	goto c
B:
	cQ = *(*int32)(unsafe.Add(a, _consts[38]))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(cQ+g*12)+4)) = cR
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3 == 0 {
		goto C
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	if cS != 7 {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cT
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cV == 10 {
		goto aQ
	}
	z = e
aR:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	cX = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(cX) < 2 {
		goto aS
	}
	m.StepsLeft = b - 1
	bp = Fn4533(m, A)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cZ&64 != 0 {
		j = bp
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c0 - 1
	c1 = *(*int32)(unsafe.Add(a, uint32(z)))
	j = c1
D:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if c2&32 == 0 {
		goto aT
	}
	bt = 0
	m.StepsLeft = b - 1
	Fn4470(m, bt, 8581762, bt)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto h
aI:
	aF = w
	goto aJ
l:
	goto B
A:
	if uint32(w) <= uint32(y) {
		goto l
	}
	if bm != 0 {
		goto aU
	}
	aK = y
	aL = y*24 + 32
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == w-1 {
		goto E
	}
	bo = aK + 1
	cO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+aL))))
	if cP == 0 {
		aK = bo
		aL = aL + 24
		goto aV
	}
	aM = bo
F:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aM
	goto B
aK:
	X = x
	aG = x<<4 | 8
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == aF {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+aG))))
	if cJ != 0 {
		y = X
		goto A
	}
	X = X + 1
	aG = aG + 16
	goto aW
E:
	aM = w
	goto F
aU:
	aI = y
	aJ = y<<4 + 24
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == w-1 {
		goto E
	}
	bn = aI + 1
	cM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+aJ))))
	if cN == 0 {
		aI = bn
		aJ = aJ + 16
		goto aX
	}
	aM = bn
	goto F
G:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+121)))
	if dh == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+112))
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = di - 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		goto H
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	Fn4930(m, dj)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
H:
	if Z == -1 {
		goto h
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch dl - 7 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	}
	m.StepsLeft = b - 1
	Fn4472(m, 8424731, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aN
	dc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = dc
	m.StepsLeft = b - 1
	de = Fn3203(m, c+24, l0+48)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+80)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Z = de
	goto G
aQ:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	z = cW + 8
	goto aR
aS:
	j = A
	goto D
aT:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = c3 + br
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c4 | 32
	m.StepsLeft = b - 1
	c5 = Fn1785(m, l0, z, l2, br)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+16)))
	if c7 != 7 {
		goto I
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if j != c8 {
		goto I
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c9 & -33
I:
	m.StepsLeft = b - 1
	Fn4647(m, c+8)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Z = c5
	goto G
aY:
	m.StepsLeft = b - 1
	dD = Fn4532(m, g, l1)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dD
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = dF
	ad = Z
	goto i
aZ:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+56))
	m.StepsLeft = b - 1
	h = m.T0[dn].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[38]))
	k = bx + g*12
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F == h {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if g != by {
		goto a0
	}
	aa = F
a1:
	if 4294967293 < uint32(aa-1) {
		goto J
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+10)))
	if bB == 255 {
		goto J
	}
	du = bB - 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+10)) = uint8(du)
J:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if bC != 255 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	B = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bD) < uint32(B) {
		goto a4
	}
	G = bD
a5:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dw&4 != 0 {
		goto a6
	}
	ac = B
	aR = B*24 + 8
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == G {
		aS = G
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz+aR))))
	if dA != 0 {
		bE = ac
		goto K
	}
	ac = ac + 1
	aR = aR + 24
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dB
	aT = h
	ad = Z
	goto i
m:
	dB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	goto a8
a0:
	aO = by
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == aO {
		m.StepsLeft = b - 1
		Fn4531(m, g)
		a = m.M
		b = m.StepsLeft
		dt = *(*int32)(unsafe.Add(a, uint32(k)))
		aa = dt
		goto a1
	}
	aP = bx + aO*12
	dp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if h != dp {
		ds = *(*int32)(unsafe.Add(a, uint32(aP)+8))
		aO = ds
		goto a9
	}
	if 4294967293 < uint32(F-1) {
		goto L
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F)+10)))
	if bz == 255 {
		goto L
	}
	dq = bz - 1
	*(*uint8)(unsafe.Add(a, uint32(F)+10)) = uint8(dq)
L:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if bA != 255 {
		goto ba
	}
bb:
	dQ = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dQ
	m.StepsLeft = b - 1
	Fn4531(m, g)
	a = m.M
	b = m.StepsLeft
	goto m
ba:
	dr = bA + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(dr)
	goto bb
a2:
	dv = bC + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(dv)
	goto a3
a4:
	G = B
	goto a5
n:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aS
	goto m
K:
	aS = bE
	goto n
a6:
	ab = B
	aQ = B<<4 | 8
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == G {
		aS = G
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+aQ))))
	if dy != 0 {
		bE = ab
		goto K
	}
	ab = ab + 1
	aQ = aQ + 16
	goto bc
ad:
	m.StepsLeft = b - 1
	Fn4531(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	dL = *(*int32)(unsafe.Add(a, _consts[38]))
	bG = 12
	ae = g
	aX = dL + g*bG - bG
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dM != 0 {
		goto M
	}
	ae = ae - 1
	aX = aX - 12
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[39])) = ae
	goto ag
M:
	goto be
}
func Fn1805(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, a7, aj, a8, ak, a9, ba, c, al, am, an, bb, l, bc, ao int32
	var bd, be, bf, bg, bh, g, bi, ap, bj, C, aq, ar, as, at, bk, au int32
	var av, aw, bl, bm, bn, t, bo, ax, u, h, i, D, bp, ay, n, bq int32
	var az, br, bs, E, bt, bu, aA, aB, aC, bv, bw, bx, j, v, F, by int32
	var G, aD, aE, aF, aG, aH, o, d, e, H, I, bz, aI, p, bA, aJ int32
	var bB, bC, J, bD, K, bE, bF, bG, w, L, bH, aK, bI, aL, bJ, N int32
	var bK, bL, bM, k, x, O, bN, P, aM, aN, aO, aP, Q, aQ, aR, aS int32
	var R, bO, S, aT, aU, aV, aW, bP, aX, aY, aZ, bQ, a0, bR, bS, a1 int32
	var T, f, q, U, V, bT, bU, W, bV, bW, a2, bX, a3, X, Y, bY int32
	var r, a4, y, bZ, Z, z, b0, b1, aa, A, b2, b3, B, b4, s, a5 int32
	var b5, b6, ab, ac, b7, a6, b8, ad, ae, af, ag, b9 int32
	var ca, cb, cc int64
	ah = 0
	ai = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a7 != ai {
		goto j
	}
	ak = l0 + 48
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a9 == 10 {
		goto k
	}
	c = ak
l:
	al = 1
	am = 6
	an = 9
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bb != 7 {
		ad = am
		ae = an
		af = al
		ag = c
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(bc) {
		goto m
	}
n:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	g = bh
o:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bi == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bj&4 != 0 {
		goto p
	}
	S = 8
	aT = ap + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aT - 1
	if aU == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = S + 24
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aV+S))))
	if bP == 0 {
		S = aW
		aT = aU
		goto q
	}
	aX = aW + aV
	aY = aX - 32
	cb = *(*int64)(unsafe.Add(a, uint32(aY)))
	aZ = aX - 24
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l1))) = cb
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4558(m, bR, aY)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	a1 = 0
	T = a1
	f = a0
	q = a1
	U = 20
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(T) < uint32(bT) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = f
	if q == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4519(m, bY)
	a = m.M
	b = m.StepsLeft
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = 0
	y = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bZ&4 != 0 {
		goto t
	}
	aa = 8
	A = a4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == y {
		B = y
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+aa))))
	if b3 != 0 {
		goto v
	}
	aa = aa + 24
	A = A + 1
	goto u
d:
	m.StepsLeft = b - 1
	Fn672(m, ae, af, 0, ad, ag)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	aj = 1
	m.StepsLeft = b - 1
	Fn671(m, aj, aj)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 == 0 {
		ad = 0
		ae = ai
		af = ah
		ag = ah
		goto d
	}
b:
	m.StepsLeft = b
	return
k:
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = ba + 8
	goto l
m:
	m.StepsLeft = b - 1
	ao = Fn4533(m, l)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if be&64 != 0 {
		g = ao
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bf - 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bg != 7 {
		ad = am
		ae = an
		af = al
		ag = c
		goto d
	}
	goto n
a:
	m.StepsLeft = b
	return
p:
	C = 8
	aq = ap + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq - 1
	if ar == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = C + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as+C))))
	if bk == 0 {
		C = at
		aq = ar
		goto w
	}
	au = at + as
	av = au - 24
	ca = *(*int64)(unsafe.Add(a, uint32(av)))
	aw = au - 16
	bl = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l1))) = ca
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4557(m, bm, av)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+10)))
	if bo == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, _consts[39]))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bx = *(*int32)(unsafe.Add(a, _consts[38]))
	j = bw
	v = bx
	F = bv * 12
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto z
	}
	aH = 0
	o = aH
	d = aH
	e = j
	H = 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(bz) <= uint32(o) {
		aS = I
		R = d
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I)+16))
	p = aI + H
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bA != 0 {
		goto B
	}
	aQ = d
	aR = e
C:
	o = o + 1
	d = aQ
	e = aR
	H = H + 16
	goto A
f:
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = R
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bO)+36)) = R
	goto e
x:
	ax = 0
	u = ax
	h = t
	i = ax
	D = 8
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bp) <= uint32(u) {
		aS = h
		R = i
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = ay + D
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bq != 0 {
		goto E
	}
	aB = h
	aC = i
F:
	u = u + 1
	h = aB
	i = aC
	D = D + 16
	goto D
E:
	if u != i {
		goto G
	}
	aA = h
H:
	aB = aA
	aC = i + 1
	goto F
G:
	az = 4
	br = *(*int32)(unsafe.Add(a, uint32(n-az)))
	bs = *(*int32)(unsafe.Add(a, uint32(n-8)))
	E = ay + i<<(uint(az)%32)
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bu
	goto H
z:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if t == by {
		goto I
	}
	aF = j
J:
	aG = 12
	j = aF
	v = v + aG
	F = F - aG
	goto y
I:
	G = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(G) < uint32(j) {
		goto K
	}
	aD = j
L:
	if uint32(G) < 0 {
		goto M
	}
	aE = aD
N:
	aF = aE
	goto J
K:
	aD = G
	goto L
M:
	aE = j
	goto N
B:
	if o == d {
		Q = e
		goto g
	}
	aJ = 4
	bB = *(*int32)(unsafe.Add(a, uint32(p-aJ)))
	bC = *(*int32)(unsafe.Add(a, uint32(p-8)))
	J = aI + d<<(uint(aJ)%32)
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if o != e {
		Q = e
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+10)))
	if bE != 0 {
		goto O
	}
	N = K
P:
	bK = *(*int32)(unsafe.Add(a, _consts[39]))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bM = *(*int32)(unsafe.Add(a, _consts[38]))
	k = bL
	x = bM
	O = bK * 12
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto R
	}
	Q = k
g:
	aQ = d + 1
	aR = Q
	goto C
O:
	bF = *(*int32)(unsafe.Add(a, _consts[39]))
	bG = *(*int32)(unsafe.Add(a, _consts[38]))
	w = bG
	L = bF * 12
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(c)))
		N = bJ
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if bH != K {
		goto h
	}
	aK = w + 4
	bI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bI != e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d
h:
	aL = 12
	w = w + aL
	L = L - aL
	goto S
R:
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if N == bN {
		goto T
	}
	aO = k
U:
	aP = 12
	k = aO
	x = x + aP
	O = O - aP
	goto Q
T:
	P = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if uint32(P) < uint32(k) {
		goto V
	}
	aM = k
W:
	if uint32(P) < uint32(e+1) {
		goto X
	}
	aN = aM
Y:
	aO = aN
	goto U
V:
	aM = P
	goto W
X:
	aN = k
	goto Y
s:
	bU = *(*int32)(unsafe.Add(a, uint32(V)+16))
	W = bU + U
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(W-12))))
	if bV == 0 {
		X = f
		Y = q
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if bW != 0 {
		X = f
		Y = q
		goto i
	}
	a2 = W - 4
	bX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if f != bX {
		goto Z
	}
	a3 = q
aa:
	X = f + 1
	Y = a3
i:
	T = T + 1
	f = X
	q = Y
	U = U + 24
	goto r
Z:
	*(*int32)(unsafe.Add(a, uint32(a2))) = f
	a3 = 1
	goto aa
ab:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if b4 != 10 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a5 == 1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a5 - 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	if a6&65280 == 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8 + 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = B
	goto ab
t:
	Z = 8
	z = a4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == y {
		B = y
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+Z))))
	if b1 == 0 {
		Z = Z + 16
		z = z + 1
		goto ad
	}
	B = z
	goto c
v:
	B = A
	goto c
ac:
	cc = *(*int64)(unsafe.Add(a, uint32(s)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(l1))) = cc
	m.StepsLeft = b - 1
	Fn4974(m, s)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, f, bB, q, r, R, S, T, s, U, V, W, X, Y, t, d int32
	var bC, Z, bD, aa, bE, ab, bF, ac, bG, ad, bH, ae, bI, af, bJ, ag int32
	var bK, ah, bL, ai, bM, aj, bN, ak, bO, al, bP, am, bQ, an, bR, u int32
	var ao, ap, aq, l, n, ar, v, g, as, at, au, av, c, aw, ax, ay int32
	var bS, az, bT, aA, bU, aB, bV, aC, bW, aD, bX, aE, bY, aF, bZ, aG int32
	var b0, aH, b1, aI, b2, aJ, b3, aK, b4, aL, b5, aM, b6, aN, aO, b7 int32
	var o, w, aP, aQ, p, x, j, y, z, aR, aS, aT, A, aU, aV, aW int32
	var B, aX, aY, b8, C, aZ, a0, a1, a2, D, E, a3, h, a4, a5, b9 int32
	var a6, ca, a7, cb, a8, cc, F, a9, ba, bb, k, G, bc, cd, bd, be int32
	var H, bf, bg, bh, I, bi, bj, ce, J, bk, bl, bm, bn, K, L, bo int32
	var i, bp, bq, cf, br, cg, bs, ch, bt, ci, N, bu, bv, bw, O, P int32
	var bx, cj, ck, by, bz, bA, Q int32
	e = l0 & 65535
	f = int32(uint32(l0) >> 16)
	if l2 == 1 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	bA = 1
h:
	Q = bA
b:
	m.StepsLeft = b
	return Q
f:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = e + bB
	if 65520 < uint32(q) {
		goto i
	}
	r = q
j:
	R = r + f
	S = R << 16
	if 65520 < uint32(R) {
		goto k
	}
	T = S
l:
	Q = T | r
	goto b
i:
	r = q - 65521
	goto j
k:
	T = S + 983040
	goto l
g:
	if 16 <= uint32(l2) {
		goto m
	}
	if l2 == 0 {
		k = e
		G = f
		goto c
	}
	aS = l2 & 3
	if aS == 0 {
		goto n
	}
	aT = l2
	A = l1
	aU = e
	aV = f
	aW = aS
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	aX = A + B
	aY = aT - B
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = aU + b8
	aZ = C + aV
	a0 = aW - B
	if a0 != 0 {
		aT = aY
		A = aX
		aU = C
		aV = aZ
		aW = a0
		goto o
	}
	a1 = aY
	a2 = aX
	D = C
	E = aZ
p:
	if uint32(l2) < 4 {
		k = D
		G = E
		goto c
	}
	a3 = a1
	h = a2
	a4 = D
	a5 = E
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a6 = a4 + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	a7 = a6 + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	a8 = a7 + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	F = a8 + cc
	a9 = F + (a8 + (a7 + (a6 + a5)))
	ba = 4
	bb = a3 - ba
	if bb != 0 {
		a3 = bb
		h = h + ba
		a4 = F
		a5 = a9
		goto q
	}
	k = F
	G = a9
c:
	bc = 65521
	cd = base.I32_rem_u_s(G, bc)
	if 65520 < uint32(k) {
		goto r
	}
	bd = k
s:
	Q = cd<<16 | bd
	goto b
d:
	bA = bz<<16 | by
	goto h
a:
	bx = 65521
	cj = base.I32_rem_u_s(P, bx)
	ck = base.I32_rem_u_s(O, bx)
	by = ck
	bz = cj
	goto d
e:
	if uint32(j) < 4 {
		O = K
		P = L
		goto a
	}
	bo = bm
	i = bn
	bp = K
	bq = L
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	br = bp + cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	bs = br + cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	bt = bs + ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	N = bt + ci
	bu = N + (bt + (bs + (br + bq)))
	bv = 4
	bw = bo - bv
	if bw != 0 {
		bo = bw
		i = i + bv
		bp = N
		bq = bu
		goto t
	}
	O = N
	P = bu
	goto a
u:
	be = j
	H = x
	bf = y
	bg = z
	bh = aR
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	bi = H + I
	bj = be - I
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = bf + ce
	bk = J + bg
	bl = bh - I
	if bl != 0 {
		be = bj
		H = bi
		bf = J
		bg = bk
		bh = bl
		goto v
	}
	bm = bj
	bn = bi
	K = J
	L = bk
	goto e
m:
	if 5552 <= uint32(l2) {
		goto w
	}
	as = l1
	at = l2
	au = e
	av = f
x:
	c = as
	aw = at
	ax = au
	ay = av
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	az = ax + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aA = az + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aB = aA + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aC = aB + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aD = aC + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aE = aD + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aF = aE + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aG = aF + bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	aH = aG + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	aI = aH + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aJ = aI + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aK = aJ + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aL = aK + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aM = aL + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aN = aM + b6
	aO = 15
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aO))))
	o = aN + b7
	w = az + ay + aA + aB + aC + aD + aE + aF + aG + aH + aI + aJ + aK + aL + aM + aN + o
	aP = 16
	aQ = c + aP
	p = aw - aP
	if uint32(aO) < uint32(p) {
		c = aQ
		aw = p
		ax = o
		ay = w
		goto y
	}
	if p == 0 {
		O = o
		P = w
		goto a
	}
	x = aQ
	j = p
	y = o
	z = w
z:
	aR = j & 3
	if aR != 0 {
		goto u
	}
	bm = j
	bn = x
	K = y
	L = z
	goto e
w:
	s = l1
	U = l2
	V = e
	W = f
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = V
	Y = W
	t = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = s + t
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = X + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	aa = Z + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	ab = aa + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	ac = ab + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ad = ac + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ae = ad + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	af = ae + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	ag = af + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	ah = ag + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	ai = ah + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	aj = ai + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	ak = aj + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	al = ak + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	am = al + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	an = am + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	u = an + bR
	ao = Z + Y + aa + ab + ac + ad + ae + af + ag + ah + ai + aj + ak + al + am + an + u
	ap = t + 16
	if ap != 5552 {
		X = u
		Y = ao
		t = ap
		goto B
	}
	aq = 65521
	l = base.I32_rem_u_s(ao, aq)
	n = base.I32_rem_u_s(u, aq)
	ar = 5552
	v = s + ar
	g = U - ar
	if 5551 < uint32(g) {
		s = v
		U = g
		V = n
		W = l
		goto A
	}
	if g == 0 {
		by = n
		bz = l
		goto d
	}
	if uint32(g) < 16 {
		x = v
		j = g
		y = n
		z = l
		goto z
	}
	as = v
	at = g
	au = n
	av = l
	goto x
n:
	a1 = l2
	a2 = l1
	D = e
	E = f
	goto p
r:
	bd = k - bc
	goto s
}
func Fn2150(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, a1, q, n, aq, a2, a3, ar, f, a4, j, h, c, d, r, k int32
	var X, as, at, au, av, aw, ax, a5, ay, Y, az, aA, aB, aC, a6, a7 int32
	var w, i, x, aD, aE, y, aF, z, s, g, a8, Z, aa, a9, e, aG int32
	var aH, H, l, I, ba, J, ab, K, bb, L, ac, N, bc, aI, O, ad int32
	var P, bd, aJ, o, p, A, aK, be, Q, ae, bf, aL, aM, aN, aO, af int32
	var aP, ag, t, u, R, aQ, bg, aR, aS, ah, aT, ai, aj, bh, S, bi int32
	var ak, al, bj, aU, bk, bl, bm, aV, bn, bo, bp, bq, B, br, bs, v int32
	var bt, aW, bu, bv, C, aX, aY, aZ, T, bw, bx, by, bz, am, an, bA int32
	var U, bB, V, ao, D, E, F, G, ap, a0 int32
	W = 0
	a1 = m.G0
	q = a1 - 32
	m.G0 = q
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(aq-3) < uint32(n) {
		goto w
	}
	ar = l0 + 16
	m.StepsLeft = b - 1
	f = Fn4981(m, 4, n, 24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n << 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	h = 0
	c = W
	d = W
	r = W
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(n) {
		goto y
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(bj)
	aU = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(aU+1) < uint32(c) {
		goto z
	}
	if uint64(base.I64_extend_i32_u(n)<<2|1-base.I64_extend_i32_u(c)) < 4097 {
		goto A
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bp&64 != 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if bq != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	B = Fn4983(m, f, 1, c, 24)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	bs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bs & -513
	C = B
g:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	ap = C
m:
	m.G0 = q + 32
	m.StepsLeft = b
	return ap
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	m.StepsLeft = b - 1
	Fn4474(m, 8447410, q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[0]))
		ap = a3
		goto m
	}
b:
	m.StepsLeft = b
	return 0
c:
	h = D + 1
	c = E
	d = F
	r = G
	goto x
h:
	*(*uint8)(unsafe.Add(a, uint32(V+j))) = uint8(g)
	D = h
	E = V + 1
	F = ao
	G = z
	goto c
i:
	aZ = 0
	if base.B2i32(d == aZ)|base.B2i32(uint32(z) <= uint32(h)) == aZ {
		goto B
	}
	if d != 0 {
		goto C
	}
	am = 39
D:
	if e == 0 {
		goto E
	}
	an = e + j
	bA = int32(*(*int8)(unsafe.Add(a, uint32(an-1))))
	if 0 <= bA {
		U = e
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(an+1))) = uint8(am)
	U = e + 2
n:
	bB = 92
	*(*uint8)(unsafe.Add(a, uint32(U+j))) = uint8(bB)
	V = U + 1
	ao = d
	goto h
o:
	aX = g - 96
	if int32(1)<<(uint(aX)%32)&2013265921 != 0 {
		goto F
	}
	aY = 0
G:
	if base.B2i32(g == 10)|base.B2i32(uint32(g-91) < 4)|aY != 0 {
		goto i
	}
	if g != 255 {
		V = e
		ao = d
		goto h
	}
	goto i
y:
	if uint32(h) < uint32(r) {
		z = r
		goto j
	}
	k = h + ar
	X = n - h
	as = 0
	if k == as {
		i = as
		goto p
	}
	if X == 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	au = base.I32_extend8_s(at)
	if 0 <= au {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, _consts[42]))
	if av != 0 {
		goto I
	}
	aw = 29503808
	*(*int32)(unsafe.Add(a, _consts[42])) = aw
	ax = aw
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if a5 == 0 {
		w = 1
		goto e
	}
	ay = at - 194
	if 50 < uint32(ay) {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[43])))
	az = 6
	if base.B2i32(Y<<(uint(X*az-az)%32) < 0)&base.B2i32(uint32(X) <= 3) != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	aB = int32(uint32(aA) >> 3)
	if 7 < uint32(aB-16|(aB+Y>>26)) {
		goto a
	}
	aC = aA - 128 | Y<<6
	if 0 <= aC {
		w = 2
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if 63 < uint32(a6-128) {
		goto a
	}
	if 0 <= aC<<6 {
		w = 3
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if 63 < uint32(a7-128) {
		goto a
	}
	w = 4
e:
	i = w
p:
	if i < 0 {
		goto K
	}
	if uint32(i) < 2 {
		z = r
		goto j
	}
	x = 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == x {
		goto q
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
	if uint32(aD) < 48 {
		goto q
	}
	if base.B2i32(uint32(i) < 3)|base.B2i32(base.I32_extend8_s(aD) < 58) != 0 {
		x = x + 1
		goto L
	}
q:
	if uint32(x) < uint32(i) {
		goto M
	}
	aE = h + i
	y = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != i {
		goto O
	}
P:
	if uint32(y) < uint32(i) {
		z = aE
		goto j
	}
	if i != 0 {
		goto Q
	}
R:
	D = h + i - 1
	E = c + i
	F = d
	G = aE
	goto c
j:
	s = h + ar
	g = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 9 < uint32((g-48)&255) {
		e = c
		goto k
	}
	if d != 0 {
		goto S
	}
	Z = 39
T:
	if c == 0 {
		goto U
	}
	aa = c + j
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(aa-1))))
	if 0 <= a9 {
		e = c
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(aa+1))) = uint8(Z)
	e = c + 2
k:
	aG = g - 34
	if 29 < uint32(aG) {
		goto o
	}
	aH = int32(1) << (uint(aG) % 32)
	if aH&905970134 != 0 {
		goto i
	}
	if aH&33 == 0 {
		goto o
	}
	if d == 0 {
		goto V
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aT != g {
		ai = aT
		goto r
	}
	ak = e
	al = 0
s:
	V = ak
	ao = al
	goto h
a:
	*(*int32)(unsafe.Add(a, _consts[30])) = 25
	w = -1
	goto e
H:
	i = base.B2i32(au != 0)
	goto p
I:
	ax = av
	goto J
K:
	D = h
	E = c
	F = d
	G = r
	goto c
M:
	D = h
	E = c
	F = d
	G = r
	goto c
O:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(k+y))))
	if base.B2i32(aF < 0)|base.B2i32(uint32((aF-48)&255) < 10) != 0 {
		y = y + 1
		goto N
	}
	goto P
Q:
	base.MemoryCopy(m, c+j, k, i)
	goto R
S:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = a8
	goto T
U:
	e = 0
	goto k
r:
	if e == 0 {
		goto W
	}
	aj = e + j
	bh = int32(*(*int8)(unsafe.Add(a, uint32(aj-1))))
	if 0 <= bh {
		S = e
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(aj+1))) = uint8(ai)
	S = e + 2
t:
	bi = 92
	*(*uint8)(unsafe.Add(a, uint32(S+j))) = uint8(bi)
	ak = S + 1
	al = d
	goto s
X:
	ai = 39
	goto r
V:
	H = s + 1
	l = n + (h ^ -1)
	I = 0
	if base.B2i32(H&3 == I)|base.B2i32(l == I) == I {
		goto Y
	}
	o = H
	p = l
	A = base.B2i32(l != I)
f:
	if A == 0 {
		goto u
	}
	aK = g & 255
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(aK == be)|base.B2i32(uint32(p) < 4) == 0 {
		goto Z
	}
	aP = o
	ag = p
aa:
	if ag == 0 {
		goto u
	}
	t = aP
	u = ag
d:
	R = t
	aQ = u
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if g&255 == bg {
		goto ac
	}
	aR = 1
	aS = aQ - aR
	if aS != 0 {
		R = R + aR
		aQ = aS
		goto ab
	}
u:
	ah = 0
ad:
	if ah == 0 {
		goto X
	}
	ak = e
	al = ah
	goto s
Y:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ba == g&255 {
		goto ae
	}
	J = l - 1
	ab = 0
	K = s + 2
	if base.B2i32(K&3 == ab)|base.B2i32(J == ab) != 0 {
		o = K
		p = J
		A = base.B2i32(J != ab)
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bb == g&255 {
		t = K
		u = J
		goto d
	}
	L = l - 2
	ac = 0
	a0 = 3
	N = s + a0
	if base.B2i32(N&a0 == ac)|base.B2i32(L == ac) != 0 {
		o = N
		p = L
		A = base.B2i32(L != ac)
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bc == g&255 {
		t = N
		u = L
		goto d
	}
	aI = 3
	O = l - aI
	ad = 0
	P = s + 4
	if base.B2i32(P&aI == ad)|base.B2i32(O == ad) != 0 {
		o = P
		p = O
		A = base.B2i32(O != ad)
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bd == g&255 {
		t = P
		u = O
		goto d
	}
	aJ = l - 4
	o = s + 5
	p = aJ
	A = base.B2i32(aJ != 0)
	goto f
ae:
	t = H
	u = l
	goto d
Z:
	Q = o
	ae = p
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	aL = bf ^ aK*16843009
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		t = Q
		u = ae
		goto d
	}
	aN = 4
	aO = Q + aN
	af = ae - aN
	if 3 < uint32(af) {
		Q = aO
		ae = af
		goto af
	}
	aP = aO
	ag = af
	goto aa
ac:
	ah = R
	goto ad
W:
	S = 0
	goto t
z:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aU
	m.StepsLeft = b - 1
	Fn4474(m, 8447354, q+16)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bl&64 != 0 {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = bm - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
v:
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = bo
	goto m
A:
	C = f
	goto g
l:
	m.StepsLeft = b - 1
	v = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	aW = c + 1
	if aW != 0 {
		goto ag
	}
ah:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bu&64 != 0 {
		C = v
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bv - 1
	C = v
	goto g
ag:
	base.MemoryCopy(m, v+16, j, aW)
	goto ah
F:
	aY = base.B2i32(uint32(aX) <= 30)
	goto G
B:
	T = e + j
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(g)
	bx = 92
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(T+3))) = uint8(by)
	D = h
	E = e + 4
	F = d
	G = z
	goto c
C:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	am = bz
	goto D
E:
	U = 0
	goto n
}
func Fn2773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, ap, c, t, I, aq, l, ar, u, v, w, J, as, x, at, K int32
	var L, N, au, y, O, av, aw, f, ax, ay, z, az, P, Q, A, B int32
	var C, D, aA, aB, R, S, E, n, T, U, V, aC, aD, aE, aF, o int32
	var d, aG, aH, aI, W, aJ, aK, i, aL, X, Y, aM, aN, Z, aO, aa int32
	var aP, aQ, ab, aR, aS, aT, aU, aV, aW, aX, F, aY, aZ, a0, a1, ac int32
	var a2, a3, a4, a5, a6, ad, a7, a8, a9, ba, bb, bc, ae, af, ag, g int32
	var bd, ah, j, be, bf, bg, bh, bi, bj, bk, bl, ai, bm, bn, aj, bo int32
	var p, bp, ak, h, bq, al, k, br, bs, bt, bu, bv, bw, am, bx, by int32
	var bz, an, G, bA, bB, ao, bC, bD, H, bE, q, bF, bG, bH, r, s int32
	_, _, _, _, _, _, _, _, _ = aP, aT, a3, a5, a7, a9, bk, by, bG
	e = 0
	ap = m.G0
	c = ap - 624
	m.G0 = c
	if l3 == e {
		l = e
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn3164(m, l3, 8478607, 8436357)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		l = e
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(t)+8)))
	if I == 1 {
		l = e
		goto d
	}
	if I != 6 {
		u = e
		goto q
	}
	aq = *(*int32)(unsafe.Add(b, uint32(t)))
	l = aq
d:
	m.StepsLeft = a - 1
	ar = Fn2669(m, l)
	b = m.M
	a = m.StepsLeft
	u = ar
q:
	if u == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	aw = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn2671(m, u, l1, aw)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if f == 0 {
		s = e
		goto e
	}
	ay = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if ay == 0 {
		r = e
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	if z == 0 {
		n = e
		goto g
	}
	az = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if az != 4 {
		n = e
		goto g
	}
	P = z + 16
	Q = 8441214
	if P == Q {
		goto s
	}
	A = P
	B = Q
	C = 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		goto u
	}
	D = 1
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[36]))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[36]))))
	if R == S {
		A = A + D
		B = B + D
		C = C - D
		goto t
	}
	E = R - S
h:
	n = base.B2i32(E == 0)
g:
	T = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if T == 0 {
		goto v
	}
	V = T
w:
	aC = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = V
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = aC
	m.StepsLeft = a - 1
	aD = Fn4445(m, c+108, 0, 8603175, c+96)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(c)+108))
	o = 0
	m.StepsLeft = a - 1
	d = Fn814(m, aF, aD, 8, 2, o, o, l3, o, o)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn4930(m, aH)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = 0
	if d == W {
		q = W
		goto i
	}
	m.StepsLeft = a - 1
	Fn3161(m, d, l3)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if l3 == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(b, uint32(l3)))
	if aK == 0 {
		goto j
	}
	i = 0
	m.StepsLeft = a - 1
	Fn3125(m, l3, 2, i, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
j:
	X = c + 112
	m.StepsLeft = a - 1
	Y = Fn2774(m, d, X)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if uint32(Y-300) <= 4294967195 {
		goto x
	}
	aa = 0
	if n != 0 {
		goto y
	}
	ae = aa
	af = e
z:
	ag = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if ag != 0 {
		goto A
	}
	m.StepsLeft = a - 1
	bk = Fn3130(m, d, 8761552, 16)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
B:
	ai = c + 112
	m.StepsLeft = a - 1
	bm = Fn2774(m, d, ai)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aj = bm - 300
	if uint32(aj) <= 99 {
		goto C
	}
	if 4294967196 <= uint32(aj) {
		goto c
	}
b:
	q = d
i:
	m.StepsLeft = a - 1
	Fn2672(m, f)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if q == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	bG = Fn3120(m, q, 3)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
k:
	s = 0
e:
	m.G0 = c + 624
	m.StepsLeft = a
	return s
f:
	if l5 == 0 {
		s = r
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = f
	s = r
	goto e
c:
	if l6 != 0 {
		goto D
	}
E:
	if l7 != 0 {
		goto F
	}
G:
	if l4 == 0 {
		r = d
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = ae
	r = d
	goto f
r:
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[44]))
	if w == v {
		y = v
		goto l
	}
	J = *(*int32)(unsafe.Add(b, uint32(w)+12))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if as == 1 {
		N = J
		goto m
	}
	m.StepsLeft = a - 1
	x = Fn3189(m, w)
	b = m.M
	a = m.StepsLeft
	at = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	switch at - 1 {
	case 0:
		N = x
		goto m
	case 1:
		goto H
	default:
		y = v
	}
l:
	O = y
I:
	*(*int32)(unsafe.Add(b, uint32(c))) = O
	m.StepsLeft = a - 1
	Fn4474(m, 8485265, c)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto k
m:
	au = *(*int32)(unsafe.Add(b, uint32(N)+8))
	y = au + 16
	goto l
H:
	K = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if K != 0 {
		goto J
	}
	L = 8496529
K:
	O = L
	goto I
J:
	L = K + 16
	goto K
a:
	m.StepsLeft = a
	return 0
s:
	E = 0
	goto h
u:
	E = 0
	goto h
v:
	U = 21
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = U
	V = U
	goto w
x:
	if l3 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l3)))
	if aN == 0 {
		goto b
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn3125(m, l3, 9, 2, X, Y, Z, Z)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = a - 1
	aP = Fn3130(m, d, 8761812, 10)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ab = c + 112
	m.StepsLeft = a - 1
	aR = Fn2774(m, d, ab)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 234 {
		F = aa
		goto n
	}
	m.StepsLeft = a - 1
	aT = Fn3130(m, d, 8761832, 10)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aV = Fn2774(m, d, ab)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 334 {
		F = d
		goto n
	}
	m.StepsLeft = a - 1
	Fn3059(m, l0, l3, l2, 56, 8686129, 0)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	aY = Fn815(m, d, 57, 0)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if 0 <= aY {
		goto L
	}
M:
	ac = 0
	m.StepsLeft = a - 1
	Fn3059(m, l0, l3, l2, 56, 8563501, ac)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a3 = Fn3120(m, d, 3)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	q = ac
	goto i
N:
	m.StepsLeft = a - 1
	a5 = Fn3130(m, d, 8761891, 8)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ad = c + 112
	m.StepsLeft = a - 1
	a7 = Fn2774(m, d, ad)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a9 = Fn3130(m, d, 8761823, 8)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bb = Fn2774(m, d, ad)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = F
	af = base.B2i32(F != 0) | base.B2i32(uint32(bb-200) < 100)
	goto z
L:
	m.StepsLeft = a - 1
	a0 = Fn816(m, d, 1)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if 0 <= a0 {
		goto N
	}
	goto M
A:
	m.StepsLeft = a - 1
	g = Fn2776(m, ag)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(g)+12))
	j = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != ah {
		goto P
	}
Q:
	if base.B2i32(uint32(j) < uint32(ah)) == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = g + 16
	m.StepsLeft = a - 1
	Fn3059(m, l0, l3, l2, 66, 8457218, c - -64)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
P:
	be = int32(*(*uint8)(unsafe.Add(b, uint32(j+(g+16)))))
	m.StepsLeft = a - 1
	bf = Fn10488(m, be)
	b = m.M
	a = m.StepsLeft
	if bf == 0 {
		j = j + 1
		goto O
	}
	goto Q
R:
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = g
	m.StepsLeft = a - 1
	Fn3138(m, d, 8761748, c+80)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto B
C:
	if l3 == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bo == 0 {
		goto o
	}
	p = 0
	m.StepsLeft = a - 1
	Fn3125(m, l3, 3, p, ai, p, p, p)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
o:
	ak = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if ak != 0 {
		goto S
	}
	am = *(*int32)(unsafe.Add(b, _consts[45]))
	if am != 0 {
		goto T
	}
	m.StepsLeft = a - 1
	by = Fn3130(m, d, 8761535, 16)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
p:
	an = c + 112
	m.StepsLeft = a - 1
	G = Fn2774(m, d, an)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if uint32(G-300) <= 4294967195 {
		goto U
	}
	if l3 == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bD == 0 {
		goto c
	}
	H = 0
	m.StepsLeft = a - 1
	Fn3125(m, l3, 10, H, c+112, G, H, H)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto c
S:
	m.StepsLeft = a - 1
	h = Fn2776(m, ak)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(b, uint32(h)+12))
	k = 0
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != al {
		goto W
	}
X:
	if base.B2i32(uint32(k) < uint32(al)) == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = h + 16
	m.StepsLeft = a - 1
	Fn3059(m, l0, l3, l2, 66, 8457658, c+32)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
W:
	br = int32(*(*uint8)(unsafe.Add(b, uint32(k+(h+16)))))
	m.StepsLeft = a - 1
	bs = Fn10488(m, br)
	b = m.M
	a = m.StepsLeft
	if bs == 0 {
		k = k + 1
		goto V
	}
	goto X
Y:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = h
	m.StepsLeft = a - 1
	Fn3138(m, d, 8761726, c+48)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto p
T:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = am
	m.StepsLeft = a - 1
	Fn3138(m, d, 8761726, c+16)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto p
U:
	if l3 == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bB == 0 {
		goto b
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn3125(m, l3, 10, 2, an, G, ao, ao)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(b, uint32(l6))) = n
	goto E
F:
	*(*int32)(unsafe.Add(b, uint32(l7))) = af
	goto G
}
func Fn2970(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aS, c, I, ak, aT, J, K, al, am, an, aU, aV, f, aW, ao int32
	var ap, aq, aX, L, N, O, P, aY, d, o, aZ, a0, ar, a1, a2, Q int32
	var R, a3, as, S, at, A, B, a4, au, a5, a6, av, T, aw, U, V int32
	var a7, a8, a9, W, ba, bb, ax, bc, bd, p, X, be, ay, e, bf, bg int32
	var bh, bi, q, bj, bk, bl, r, bm, bn, bo, bp, s, bq, br, bs, bt int32
	var az, aA, bu, bv, bw, bx, by, aB, t, Y, Z, bz, C, aC, u, bA int32
	var aa, ab, aD, aE, g, D, bB, bC, aF, h, bD, bE, bF, bG, bH, v int32
	var bI, bJ, aG, aH, w, ac, ad, bK, E, aI, x, bL, ae, af, aJ, aK int32
	var i, F, bM, bN, aL, j, bO, bP, bQ, bR, bS, aM, y, ag, ah, bT int32
	var G, aN, z, bU, ai, aj, aO, aP, k, H, bV, bW, aQ, l, bX, bY int32
	var bZ, b0, b1, aR int32
	_, _, _, _, _, _, _, _ = a0, a1, bE, bG, bP, bR, bY, b0
	n = 0
	aS = m.G0
	c = aS - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(I) {
		goto q
	}
	J = 1
	if I == 0 {
		d = n
		o = J
		goto f
	}
	K = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al != 6 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	f = aV
j:
	if I != 2 {
		d = f
		o = J
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aW - 2 {
	case 0:
		goto s
	case 1:
		d = f
		o = J
		goto f
	default:
	}
	ao = 2
	ap = l0 - -64
	m.StepsLeft = b - 1
	aq = Fn693(m, ap, ao)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aq != 2 {
		goto t
	}
	L = ao
	N = ap
	O = 2
	P = 9
k:
	m.StepsLeft = b - 1
	Fn672(m, P, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn313(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if d != 0 {
		goto u
	}
	W = n
v:
	m.StepsLeft = b - 1
	ba = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	ax = *(*int32)(unsafe.Add(a, _consts[46]))
	bc = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	p = bd
	X = bc * 24
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto l
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if be == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p+20)))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if W != 0 {
		goto x
	}
y:
	if ay != 0 {
		goto z
	}
A:
	if o != 0 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v != 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	if 57 < ag {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ag <= 47 {
		goto D
	}
E:
	G = y + 16
	aN = c + 8
	z = 0
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = base.B2i32(bU == 45)
	aj = int32(*(*int8)(unsafe.Add(a, uint32(G+ai))))
	if base.B2i32(aj == 48)&base.B2i32(2 <= uint32(ah)) != 0 {
		l = z
		goto c
	}
	aO = ah - ai
	aP = 10
	if base.B2i32(aP < aO)|base.B2i32(aO == aP)&base.B2i32(51 <= aj) != 0 {
		l = z
		goto c
	}
	k = aj - 48
	H = ai + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = k
	if ah == H {
		goto G
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G+H))))
	aQ = (bW - 48) & 255
	if 9 < uint32(aQ) {
		l = z
		goto c
	}
	k = k*10 + aQ
	H = H + 1
	goto F
t:
	d = f
	o = base.B2i32(aq != 0)
	goto f
s:
	d = f
	o = 0
	goto f
q:
	ak = 0
	m.StepsLeft = b - 1
	Fn671(m, ak, 2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		L = ak
		N = n
		O = n
		P = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
r:
	am = 1
	if al == am {
		f = n
		goto j
	}
	m.StepsLeft = b - 1
	an = Fn689(m, K, 1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if an != 0 {
		f = an
		goto j
	}
	L = 5
	N = K
	O = am
	P = 9
	goto k
u:
	a0 = 12622680
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ar == 0 {
		goto H
	}
	Q = ar
I:
	R = *(*int32)(unsafe.Add(a, _consts[47]))
	a3 = *(*int32)(unsafe.Add(a, _consts[48]))
	as = *(*int32)(unsafe.Add(a, uint32(R+(a3|Q)<<2)))
	if as == -1 {
		goto m
	}
	S = as + R
	at = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if at == d {
		U = S
		goto n
	}
	A = S
	B = at
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if base.B2i32(B == 0)|base.B2i32(a4 != Q) != 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != a5 {
		goto o
	}
	m.StepsLeft = b - 1
	a6 = Fn10583(m, B+16, d+16, au)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		U = A
		goto n
	}
o:
	av = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if av == -1 {
		goto m
	}
	T = av + R
	aw = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aw != d {
		A = T
		B = aw
		goto J
	}
	U = T
n:
	V = U
K:
	if V == 0 {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+84))
	W = a9
	goto v
H:
	m.StepsLeft = b - 1
	a1 = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = a2
	goto I
m:
	V = 0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8572630, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto l
b:
	aR = 24
	p = p + aR
	X = X - aR
	goto w
x:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bf != W {
		goto b
	}
	goto y
z:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	if bg == 0 {
		goto b
	}
	goto A
B:
	m.StepsLeft = b - 1
	bh = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q != 0 {
		goto M
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn722(m, c+8, 8535694, 12)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn722(m, c+8, 8535682, 11)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
P:
	az = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if aA != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn722(m, c+8, 8535623, 21)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
R:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	m.StepsLeft = b - 1
	Fn721(m, c+8, 8435976, 6, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if 57 < Y {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Y <= 47 {
		goto S
	}
T:
	C = t + 16
	aC = c + 28
	u = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aa = base.B2i32(bA == 45)
	ab = int32(*(*int8)(unsafe.Add(a, uint32(C+aa))))
	if base.B2i32(ab == 48)&base.B2i32(2 <= uint32(Z)) != 0 {
		h = u
		goto d
	}
	aD = Z - aa
	aE = 10
	if base.B2i32(aE < aD)|base.B2i32(aD == aE)&base.B2i32(51 <= ab) != 0 {
		h = u
		goto d
	}
	g = ab - 48
	D = aa + 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = g
	if Z == D {
		goto V
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C+D))))
	aF = (bC - 48) & 255
	if 9 < uint32(aF) {
		h = u
		goto d
	}
	g = g*10 + aF
	D = D + 1
	goto U
M:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bj&64 == 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn725(m, c+8, 8535694, 12, q)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto p
W:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bk + 1
	goto X
N:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bm&64 == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn725(m, c+8, 8535694, 12, r)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto p
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bn + 1
	goto Z
O:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bq&64 == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn725(m, c+8, 8535682, 11, s)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto P
aa:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = br + 1
	goto ab
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(az)+28))
	m.StepsLeft = b - 1
	Fn727(m, c+8, 8535623, 21, aA, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto R
h:
	m.StepsLeft = b - 1
	bG = Fn4537(m, aB, t, c+8)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
S:
	if Y != 45 {
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if uint32((bz-58)&255) < 246 {
		goto h
	}
	goto T
ac:
	if h == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bE = Fn4553(m, aB, bD, c+8)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
d:
	goto ac
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bB == 45 {
		goto ad
	}
	if g < 0 {
		h = u
		goto d
	}
ae:
	h = 1
	goto d
ad:
	if g-1 < 0 {
		h = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0 - g
	goto ae
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bI&64 != 0 {
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ + 1
	aG = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(w)+16)))
	if 57 < ac {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ac <= 47 {
		goto ah
	}
ai:
	E = w + 16
	aI = c + 28
	x = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ae = base.B2i32(bL == 45)
	af = int32(*(*int8)(unsafe.Add(a, uint32(E+ae))))
	if base.B2i32(af == 48)&base.B2i32(2 <= uint32(ad)) != 0 {
		j = x
		goto e
	}
	aJ = ad - ae
	aK = 10
	if base.B2i32(aK < aJ)|base.B2i32(aJ == aK)&base.B2i32(51 <= af) != 0 {
		j = x
		goto e
	}
	i = af - 48
	F = ae + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = i
	if ad == F {
		goto ak
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E+F))))
	aL = (bN - 48) & 255
	if 9 < uint32(aL) {
		j = x
		goto e
	}
	i = i*10 + aL
	F = F + 1
	goto aj
af:
	aG = 6
	goto ag
i:
	m.StepsLeft = b - 1
	bR = Fn4537(m, aH, w, c+8)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ah:
	if ac != 45 {
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if uint32((bK-58)&255) < 246 {
		goto i
	}
	goto ai
al:
	if j == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bP = Fn4553(m, aH, bO, c+8)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
e:
	goto al
ak:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bM == 45 {
		goto am
	}
	if i < 0 {
		j = x
		goto e
	}
an:
	j = 1
	goto e
am:
	if i-1 < 0 {
		j = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0 - i
	goto an
g:
	m.StepsLeft = b - 1
	b0 = Fn4537(m, aM, y, 12715888)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
D:
	if ag != 45 {
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if uint32((bT-58)&255) < 246 {
		goto g
	}
	goto E
ao:
	if l == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	bY = Fn4553(m, aM, bX, 12715888)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
c:
	goto ao
G:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bV == 45 {
		goto ap
	}
	if k < 0 {
		l = z
		goto c
	}
aq:
	l = 1
	goto c
ap:
	if k-1 < 0 {
		l = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0 - k
	goto aq
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, g, d9, d, ae, ea, eb, ec, ed, cn, N, bl, bm, co, cp, ee int32
	var af, bn, cq, bo, ef, bp, eg, eh, cr, ei, bq, cs, ct, cu, br, ej int32
	var bs, ek, bt, el, em, en, bu, cv, eo, ag, cw, ep, cx, eq, er, es int32
	var O, et, eu, cy, ev, ew, x, e, f, c, ah, ex, ai, bv, aj, ey int32
	var ak, bw, al, ez, cz, am, bx, an, eA, cA, i, j, P, cB, eB, ao int32
	var by, eC, cC, cD, cE, cF, bz, cG, bA, y, z, ap, cH, eD, cI, cJ int32
	var cK, aq, eE, ar, bB, as, eF, at, bC, au, eG, cL, av, bD, aw, eH int32
	var cM, k, l, Q, cN, eI, ax, bE, eJ, cO, cP, cQ, cR, bF, cS, bG int32
	var A, B, ay, cT, eK, cU, cV, cW, az, eL, aA, bH, aB, eM, aC, bI int32
	var aD, eN, cX, aE, bJ, aF, eO, cY, n, o, R, cZ, eP, aG, bK, eQ int32
	var c0, c1, c2, c3, bL, c4, bM, C, D, aH, c5, eR, c6, c7, c8, aI int32
	var eS, aJ, bN, aK, eT, aL, bO, aM, eU, c9, aN, bP, aO, eV, da, p int32
	var q, S, eW, aP, bQ, eX, db, dc, dd, de, bR, df, bS, E, F, aQ int32
	var dg, eY, dh, di, dj, aR, eZ, aS, bT, aT, e0, aU, bU, aV, e1, dk int32
	var aW, bV, aX, e2, dl, r, s, T, e3, aY, bW, e4, dm, dn, do, dp int32
	var bX, dq, bY, G, H, aZ, dr, e5, ds, dt, du, a0, e6, a1, bZ, a2 int32
	var e7, a3, b0, a4, e8, dv, a5, b1, a6, e9, dw, t, u, U, fa, a7 int32
	var b2, fb, dx, dy, dz, dA, b3, dB, b4, I, J, a8, dC, fc, dD, dE int32
	var dF, a9, fd, ba, b5, bb, fe, bc, b6, bd, ff, dG, be, b7, bf, fg int32
	var dH, v, w, V, fh, bg, b8, fi, dI, dJ, dK, dL, b9, dM, ca, K int32
	var L, bh, dN, fj, dO, dP, dQ, cb, fk, cc, fl, cd, fm, fn, fo, bi int32
	var dR, dS, W, X, Y, dT, bj, dU, Z, fp, fq, fr, fs, dV, dW, ft int32
	var ce, cf, cg, ch, aa, fu, fv, fw, fx, dX, dY, bk, fy, fz, fA, fB int32
	var dZ, ci, d0, cj, fC, ck, fD, fE, d1, fF, cl, d2, d3, ab, d4, ac int32
	var cm, fG, fH, fI, d5, fJ, d6, d7, fK, fL, fM, d8, fN, ad int32
	_, _, _, _, _, _, _, _ = eg, el, fm, fq, fv, fz, fD, fH
	h = l2
	g = l3
	d9 = m.G0
	d = d9 - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	cn = base.B2i32(l4 == -1)
	N = eb
	bl = ec
	bm = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl != 0 {
		goto E
	}
	if l5 != 0 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if br == 0 {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = ej + 1
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bs) < uint32(ek) {
		bu = bs
		cv = br
		goto H
	}
	bt = bs
I:
	m.StepsLeft = b - 1
	el = Fn5011(m, d+8, bt, 0)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = bt
	cv = en
H:
	eo = 10
	*(*uint8)(unsafe.Add(a, uint32(bu+cv+15))) = uint8(eo)
	ag = bu
t:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(cw+ag)+16)) = uint8(ep)
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = ag
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	m.StepsLeft = b - 1
	er = Fn3130(m, l0, cx+16, eq)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O == 0 {
		goto r
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if et&64 != 0 {
		goto r
	}
	eu = *(*int32)(unsafe.Add(a, uint32(O)))
	cy = eu - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	if cy != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, O)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
r:
	m.G0 = d + 16
	m.StepsLeft = b
	return er
c:
	N = N + (ea<<1&8 ^ 24)
	bl = bl - 1
	bm = ad
	goto D
s:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = ab
	ac = bm + 1
	if ed != ac {
		goto J
	}
K:
	if x == 0 {
		ad = ac
		goto c
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if fL&64 != 0 {
		ad = ac
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(x)))
	d8 = fM - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = d8
	if d8 != 0 {
		ad = ac
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, x)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	ad = ac
	goto c
L:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ci != 0 {
		goto M
	}
	ck = c
N:
	m.StepsLeft = b - 1
	fD = Fn5011(m, d+8, ck, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	cl = ck
	d2 = d1
	d3 = fF
O:
	if c == 0 {
		ab = cl
		goto s
	}
	base.MemoryCopy(m, d2+d3+16, f, c)
	ab = cl
	goto s
b:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb == 0 {
		goto P
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = fk + 1
	fl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cc) < uint32(fl) {
		bi = cc
		dR = cb
		goto Q
	}
	cd = cc
R:
	m.StepsLeft = b - 1
	fm = Fn5011(m, d+8, cd, 0)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = cd
	dR = fo
Q:
	*(*uint8)(unsafe.Add(a, uint32(bi+dR+15))) = uint8(g)
	dS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = bi
	W = bi
	X = f
	Y = dS
	dT = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) < uint32(f+c) {
		goto T
	}
	bk = W + 1
	fy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fy) <= uint32(bk) {
		goto U
	}
	dZ = Y
V:
	*(*uint8)(unsafe.Add(a, uint32(bk+dZ+15))) = uint8(g)
	ab = bk
	goto s
u:
	f = e + 16
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = 0
	if base.B2i32(f&3 == ah)|base.B2i32(c == ah) == ah {
		goto W
	}
	i = f
	j = c
	P = base.B2i32(c != ah)
k:
	if P == 0 {
		goto v
	}
	cB = h & 255
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(cB == eB)|base.B2i32(uint32(j) < 4) == 0 {
		goto X
	}
	cG = i
	bA = j
Y:
	if bA == 0 {
		goto v
	}
	y = cG
	z = bA
d:
	ap = y
	cH = z
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if h&255 == eD {
		goto aa
	}
	cI = 1
	cJ = cH - cI
	if cJ != 0 {
		ap = ap + cI
		cH = cJ
		goto Z
	}
v:
	cK = 0
ab:
	if cK != 0 {
		goto b
	}
	aq = 0
	if base.B2i32(f&3 == aq)|base.B2i32(c == aq) == aq {
		goto ac
	}
	k = f
	l = c
	Q = base.B2i32(c != aq)
l:
	if Q == 0 {
		goto w
	}
	cN = g & 255
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(cN == eI)|base.B2i32(uint32(l) < 4) == 0 {
		goto ad
	}
	cS = k
	bG = l
ae:
	if bG == 0 {
		goto w
	}
	A = cS
	B = bG
e:
	ay = A
	cT = B
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if g&255 == eK {
		goto ag
	}
	cU = 1
	cV = cT - cU
	if cV != 0 {
		ay = ay + cU
		cT = cV
		goto af
	}
w:
	cW = 0
ah:
	if cW != 0 {
		goto b
	}
	if cn == 0 {
		goto ai
	}
aj:
	aI = 0
	if base.B2i32(f&3 == aI)|base.B2i32(c == aI) == aI {
		goto ak
	}
	p = f
	q = c
	S = base.B2i32(c != aI)
m:
	if S == 0 {
		goto x
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(10 == eW)|base.B2i32(uint32(q) < 4) == 0 {
		goto al
	}
	df = p
	bS = q
am:
	if bS == 0 {
		goto x
	}
	E = df
	F = bS
f:
	aQ = E
	dg = F
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if 10 == eY {
		goto ao
	}
	dh = 1
	di = dg - dh
	if di != 0 {
		aQ = aQ + dh
		dg = di
		goto an
	}
x:
	dj = 0
ap:
	if dj != 0 {
		goto b
	}
	aR = 0
	if base.B2i32(f&3 == aR)|base.B2i32(c == aR) == aR {
		goto aq
	}
	r = f
	s = c
	T = base.B2i32(c != aR)
n:
	if T == 0 {
		goto y
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(13 == e3)|base.B2i32(uint32(s) < 4) == 0 {
		goto ar
	}
	dq = r
	bY = s
as:
	if bY == 0 {
		goto y
	}
	G = dq
	H = bY
g:
	aZ = G
	dr = H
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if 13 == e5 {
		goto au
	}
	ds = 1
	dt = dr - ds
	if dt != 0 {
		aZ = aZ + ds
		dr = dt
		goto at
	}
y:
	du = 0
av:
	if du != 0 {
		goto b
	}
	a0 = 0
	if base.B2i32(f&3 == a0)|base.B2i32(c == a0) == a0 {
		goto aw
	}
	t = f
	u = c
	U = base.B2i32(c != a0)
o:
	if U == 0 {
		goto z
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(9 == fa)|base.B2i32(uint32(u) < 4) == 0 {
		goto ax
	}
	dB = t
	b4 = u
ay:
	if b4 == 0 {
		goto z
	}
	I = dB
	J = b4
h:
	a8 = I
	dC = J
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if 9 == fc {
		goto aA
	}
	dD = 1
	dE = dC - dD
	if dE != 0 {
		a8 = a8 + dD
		dC = dE
		goto az
	}
z:
	dF = 0
aB:
	if dF != 0 {
		goto b
	}
	a9 = 0
	if base.B2i32(f&3 == a9)|base.B2i32(c == a9) == a9 {
		goto aC
	}
	v = f
	w = c
	V = base.B2i32(c != a9)
p:
	if V == 0 {
		goto A
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(32 == fh)|base.B2i32(uint32(w) < 4) == 0 {
		goto aD
	}
	dM = v
	ca = w
aE:
	if ca == 0 {
		goto A
	}
	K = dM
	L = ca
i:
	bh = K
	dN = L
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if 32 == fj {
		goto aG
	}
	dO = 1
	dP = dN - dO
	if dP != 0 {
		bh = bh + dO
		dN = dP
		goto aF
	}
A:
	dQ = 0
aH:
	if dQ == 0 {
		goto L
	}
	goto b
aI:
	ew = *(*int32)(unsafe.Add(a, uint32(N)))
	x = 0
	e = ew
	goto u
E:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if co == 6 {
		goto aI
	}
	if co == 0 {
		ad = bm
		goto c
	}
	m.StepsLeft = b - 1
	cp = Fn4671(m, N)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee == 0 {
		x = cp
		e = cp
		goto u
	}
a:
	m.StepsLeft = b
	return 0
F:
	af = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn != 0 {
		goto aJ
	}
	bp = af
aK:
	m.StepsLeft = b - 1
	eg = Fn5011(m, d+8, bp, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	bq = bp
	cs = cr
	ct = ei
aL:
	if af == 0 {
		ag = bq
		goto t
	}
	cu = 16
	base.MemoryCopy(m, cs+ct+cu, l5+cu, af)
	ag = bq
	goto t
aJ:
	cq = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = cq + af
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bo) < uint32(ef) {
		bq = bo
		cs = bn
		ct = cq
		goto aL
	}
	bp = bo
	goto aK
G:
	bt = 1
	goto I
W:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ex == h&255 {
		goto aM
	}
	ai = c - 1
	bv = 0
	aj = e + 17
	if base.B2i32(aj&3 == bv)|base.B2i32(ai == bv) != 0 {
		i = aj
		j = ai
		P = base.B2i32(ai != bv)
		goto k
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ey == h&255 {
		y = aj
		z = ai
		goto d
	}
	ak = c - 2
	bw = 0
	al = e + 18
	if base.B2i32(al&3 == bw)|base.B2i32(ak == bw) != 0 {
		i = al
		j = ak
		P = base.B2i32(ak != bw)
		goto k
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ez == h&255 {
		y = al
		z = ak
		goto d
	}
	cz = 3
	am = c - cz
	bx = 0
	an = e + 19
	if base.B2i32(an&cz == bx)|base.B2i32(am == bx) != 0 {
		i = an
		j = am
		P = base.B2i32(am != bx)
		goto k
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if eA == h&255 {
		y = an
		z = am
		goto d
	}
	cA = c - 4
	i = e + 20
	j = cA
	P = base.B2i32(cA != 0)
	goto k
aM:
	y = f
	z = c
	goto d
X:
	ao = i
	by = j
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ao)))
	cC = eC ^ cB*16843009
	cD = -2139062144
	if (16843008-cC|cC)&cD != cD {
		y = ao
		z = by
		goto d
	}
	cE = 4
	cF = ao + cE
	bz = by - cE
	if 3 < uint32(bz) {
		ao = cF
		by = bz
		goto aN
	}
	cG = cF
	bA = bz
	goto Y
aa:
	cK = ap
	goto ab
ac:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eE == g&255 {
		goto aO
	}
	ar = c - 1
	bB = 0
	as = e + 17
	if base.B2i32(as&3 == bB)|base.B2i32(ar == bB) != 0 {
		k = as
		l = ar
		Q = base.B2i32(ar != bB)
		goto l
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eF == g&255 {
		A = as
		B = ar
		goto e
	}
	at = c - 2
	bC = 0
	au = e + 18
	if base.B2i32(au&3 == bC)|base.B2i32(at == bC) != 0 {
		k = au
		l = at
		Q = base.B2i32(at != bC)
		goto l
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if eG == g&255 {
		A = au
		B = at
		goto e
	}
	cL = 3
	av = c - cL
	bD = 0
	aw = e + 19
	if base.B2i32(aw&cL == bD)|base.B2i32(av == bD) != 0 {
		k = aw
		l = av
		Q = base.B2i32(av != bD)
		goto l
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if eH == g&255 {
		A = aw
		B = av
		goto e
	}
	cM = c - 4
	k = e + 20
	l = cM
	Q = base.B2i32(cM != 0)
	goto l
aO:
	A = f
	B = c
	goto e
ad:
	ax = k
	bE = l
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	cO = eJ ^ cN*16843009
	cP = -2139062144
	if (16843008-cO|cO)&cP != cP {
		A = ax
		B = bE
		goto e
	}
	cQ = 4
	cR = ax + cQ
	bF = bE - cQ
	if 3 < uint32(bF) {
		ax = cR
		bE = bF
		goto aP
	}
	cS = cR
	bG = bF
	goto ae
ag:
	cW = ay
	goto ah
ai:
	az = 0
	if base.B2i32(f&3 == az)|base.B2i32(c == az) == az {
		goto aQ
	}
	n = f
	o = c
	R = base.B2i32(c != az)
q:
	if R == 0 {
		goto B
	}
	cZ = l4 & 255
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(cZ == eP)|base.B2i32(uint32(o) < 4) == 0 {
		goto aR
	}
	c4 = n
	bM = o
aS:
	if bM == 0 {
		goto B
	}
	C = c4
	D = bM
j:
	aH = C
	c5 = D
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if l4&255 == eR {
		goto aU
	}
	c6 = 1
	c7 = c5 - c6
	if c7 != 0 {
		aH = aH + c6
		c5 = c7
		goto aT
	}
B:
	c8 = 0
aV:
	if c8 != 0 {
		goto b
	}
	goto aj
aQ:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eL == l4&255 {
		goto aW
	}
	aA = c - 1
	bH = 0
	aB = e + 17
	if base.B2i32(aB&3 == bH)|base.B2i32(aA == bH) != 0 {
		n = aB
		o = aA
		R = base.B2i32(aA != bH)
		goto q
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eM == l4&255 {
		C = aB
		D = aA
		goto j
	}
	aC = c - 2
	bI = 0
	aD = e + 18
	if base.B2i32(aD&3 == bI)|base.B2i32(aC == bI) != 0 {
		n = aD
		o = aC
		R = base.B2i32(aC != bI)
		goto q
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if eN == l4&255 {
		C = aD
		D = aC
		goto j
	}
	cX = 3
	aE = c - cX
	bJ = 0
	aF = e + 19
	if base.B2i32(aF&cX == bJ)|base.B2i32(aE == bJ) != 0 {
		n = aF
		o = aE
		R = base.B2i32(aE != bJ)
		goto q
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eO == l4&255 {
		C = aF
		D = aE
		goto j
	}
	cY = c - 4
	n = e + 20
	o = cY
	R = base.B2i32(cY != 0)
	goto q
aW:
	C = f
	D = c
	goto j
aR:
	aG = n
	bK = o
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	c0 = eQ ^ cZ*16843009
	c1 = -2139062144
	if (16843008-c0|c0)&c1 != c1 {
		C = aG
		D = bK
		goto j
	}
	c2 = 4
	c3 = aG + c2
	bL = bK - c2
	if 3 < uint32(bL) {
		aG = c3
		bK = bL
		goto aX
	}
	c4 = c3
	bM = bL
	goto aS
aU:
	c8 = aH
	goto aV
ak:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eS == 10 {
		goto aY
	}
	aJ = c - 1
	bN = 0
	aK = e + 17
	if base.B2i32(aK&3 == bN)|base.B2i32(aJ == bN) != 0 {
		p = aK
		q = aJ
		S = base.B2i32(aJ != bN)
		goto m
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if eT == 10 {
		E = aK
		F = aJ
		goto f
	}
	aL = c - 2
	bO = 0
	aM = e + 18
	if base.B2i32(aM&3 == bO)|base.B2i32(aL == bO) != 0 {
		p = aM
		q = aL
		S = base.B2i32(aL != bO)
		goto m
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eU == 10 {
		E = aM
		F = aL
		goto f
	}
	c9 = 3
	aN = c - c9
	bP = 0
	aO = e + 19
	if base.B2i32(aO&c9 == bP)|base.B2i32(aN == bP) != 0 {
		p = aO
		q = aN
		S = base.B2i32(aN != bP)
		goto m
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if eV == 10 {
		E = aO
		F = aN
		goto f
	}
	da = c - 4
	p = e + 20
	q = da
	S = base.B2i32(da != 0)
	goto m
aY:
	E = f
	F = c
	goto f
al:
	aP = p
	bQ = q
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aP)))
	db = eX ^ 168430090
	dc = -2139062144
	if (16843008-db|db)&dc != dc {
		E = aP
		F = bQ
		goto f
	}
	dd = 4
	de = aP + dd
	bR = bQ - dd
	if 3 < uint32(bR) {
		aP = de
		bQ = bR
		goto aZ
	}
	df = de
	bS = bR
	goto am
ao:
	dj = aQ
	goto ap
aq:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eZ == 13 {
		goto a0
	}
	aS = c - 1
	bT = 0
	aT = e + 17
	if base.B2i32(aT&3 == bT)|base.B2i32(aS == bT) != 0 {
		r = aT
		s = aS
		T = base.B2i32(aS != bT)
		goto n
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if e0 == 13 {
		G = aT
		H = aS
		goto g
	}
	aU = c - 2
	bU = 0
	aV = e + 18
	if base.B2i32(aV&3 == bU)|base.B2i32(aU == bU) != 0 {
		r = aV
		s = aU
		T = base.B2i32(aU != bU)
		goto n
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if e1 == 13 {
		G = aV
		H = aU
		goto g
	}
	dk = 3
	aW = c - dk
	bV = 0
	aX = e + 19
	if base.B2i32(aX&dk == bV)|base.B2i32(aW == bV) != 0 {
		r = aX
		s = aW
		T = base.B2i32(aW != bV)
		goto n
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if e2 == 13 {
		G = aX
		H = aW
		goto g
	}
	dl = c - 4
	r = e + 20
	s = dl
	T = base.B2i32(dl != 0)
	goto n
a0:
	G = f
	H = c
	goto g
ar:
	aY = r
	bW = s
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	dm = e4 ^ 218959117
	dn = -2139062144
	if (16843008-dm|dm)&dn != dn {
		G = aY
		H = bW
		goto g
	}
	do = 4
	dp = aY + do
	bX = bW - do
	if 3 < uint32(bX) {
		aY = dp
		bW = bX
		goto a1
	}
	dq = dp
	bY = bX
	goto as
au:
	du = aZ
	goto av
aw:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e6 == 9 {
		goto a2
	}
	a1 = c - 1
	bZ = 0
	a2 = e + 17
	if base.B2i32(a2&3 == bZ)|base.B2i32(a1 == bZ) != 0 {
		t = a2
		u = a1
		U = base.B2i32(a1 != bZ)
		goto o
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if e7 == 9 {
		I = a2
		J = a1
		goto h
	}
	a3 = c - 2
	b0 = 0
	a4 = e + 18
	if base.B2i32(a4&3 == b0)|base.B2i32(a3 == b0) != 0 {
		t = a4
		u = a3
		U = base.B2i32(a3 != b0)
		goto o
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if e8 == 9 {
		I = a4
		J = a3
		goto h
	}
	dv = 3
	a5 = c - dv
	b1 = 0
	a6 = e + 19
	if base.B2i32(a6&dv == b1)|base.B2i32(a5 == b1) != 0 {
		t = a6
		u = a5
		U = base.B2i32(a5 != b1)
		goto o
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if e9 == 9 {
		I = a6
		J = a5
		goto h
	}
	dw = c - 4
	t = e + 20
	u = dw
	U = base.B2i32(dw != 0)
	goto o
a2:
	I = f
	J = c
	goto h
ax:
	a7 = t
	b2 = u
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a7)))
	dx = fb ^ 151587081
	dy = -2139062144
	if (16843008-dx|dx)&dy != dy {
		I = a7
		J = b2
		goto h
	}
	dz = 4
	dA = a7 + dz
	b3 = b2 - dz
	if 3 < uint32(b3) {
		a7 = dA
		b2 = b3
		goto a3
	}
	dB = dA
	b4 = b3
	goto ay
aA:
	dF = a8
	goto aB
aC:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fd == 32 {
		goto a4
	}
	ba = c - 1
	b5 = 0
	bb = e + 17
	if base.B2i32(bb&3 == b5)|base.B2i32(ba == b5) != 0 {
		v = bb
		w = ba
		V = base.B2i32(ba != b5)
		goto p
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if fe == 32 {
		K = bb
		L = ba
		goto i
	}
	bc = c - 2
	b6 = 0
	bd = e + 18
	if base.B2i32(bd&3 == b6)|base.B2i32(bc == b6) != 0 {
		v = bd
		w = bc
		V = base.B2i32(bc != b6)
		goto p
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ff == 32 {
		K = bd
		L = bc
		goto i
	}
	dG = 3
	be = c - dG
	b7 = 0
	bf = e + 19
	if base.B2i32(bf&dG == b7)|base.B2i32(be == b7) != 0 {
		v = bf
		w = be
		V = base.B2i32(be != b7)
		goto p
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if fg == 32 {
		K = bf
		L = be
		goto i
	}
	dH = c - 4
	v = e + 20
	w = dH
	V = base.B2i32(dH != 0)
	goto p
a4:
	K = f
	L = c
	goto i
aD:
	bg = v
	b8 = w
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bg)))
	dI = fi ^ 538976288
	dJ = -2139062144
	if (16843008-dI|dI)&dJ != dJ {
		K = bg
		L = b8
		goto i
	}
	dK = 4
	dL = bg + dK
	b9 = b8 - dK
	if 3 < uint32(b9) {
		bg = dL
		b8 = b9
		goto a5
	}
	dM = dL
	ca = b9
	goto aE
aG:
	dQ = bh
	goto aH
P:
	cd = 1
	goto R
T:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if cn == 0 {
		goto a6
	}
a7:
	dU = 0
	if dT|base.B2i32(g != bj) != 0 {
		ce = W
		cf = bj
		cg = Y
		ch = dU
		goto C
	}
	Z = W + 1
	fp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fp) <= uint32(Z) {
		goto a8
	}
	dV = Y
a9:
	*(*uint8)(unsafe.Add(a, uint32(Z+dV+15))) = uint8(g)
	dW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = Z
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ce = Z
	cf = ft
	cg = dW
	ch = dU
C:
	aa = ce + 1
	fu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fu) <= uint32(aa) {
		goto ba
	}
	dX = cg
bb:
	*(*uint8)(unsafe.Add(a, uint32(aa+dX+15))) = uint8(cf)
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = aa
	W = aa
	X = X + 1
	Y = dY
	dT = ch
	goto S
a6:
	if l4 == bj {
		ce = W
		cf = bj
		cg = Y
		ch = 1
		goto C
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	fq = Fn5011(m, d+8, Z, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dV = fs
	goto a9
ba:
	m.StepsLeft = b - 1
	fv = Fn5011(m, d+8, aa, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dX = fx
	goto bb
U:
	m.StepsLeft = b - 1
	fz = Fn5011(m, d+8, bk, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dZ = fB
	goto V
M:
	d0 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = d0 + c
	fC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cj) < uint32(fC) {
		cl = cj
		d2 = ci
		d3 = d0
		goto O
	}
	ck = cj
	goto N
J:
	cm = ab + 1
	fG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fG) <= uint32(cm) {
		goto bc
	}
	d6 = d4
	d7 = ab
bd:
	*(*uint8)(unsafe.Add(a, uint32(d7+d6)+16)) = uint8(h)
	fK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = cm
	goto K
bc:
	m.StepsLeft = b - 1
	fH = Fn5011(m, d+8, cm, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	d6 = d5
	d7 = fJ
	goto bd
}
func Fn3145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ad, u, ae, g, d, af, A, B, f, ag, ah, C, ai, aj, ak int32
	var al, p, am, an, i, ao, J, K, ap, aq, D, L, ar, N, as, at int32
	var v, O, P, q, j, au, w, c, r, x, E, av, s, h, aw, ax int32
	var F, Q, n, ay, az, o, aA, aB, k, aC, R, aD, S, T, aE, aF int32
	var G, U, t, aG, aH, l, aI, V, W, X, aJ, aK, y, aL, H, Y int32
	var Z, aM, aa, I, e int32
	var ab, aN, ac int64
	z = 0
	ad = m.G0
	u = ad - 144
	m.G0 = u
	if l1 == z {
		goto q
	}
	if l1 != -1 {
		goto r
	}
	g = 0
s:
	if uint32(g-1) <= 32766 {
		goto t
	}
	N = 8192
	m.StepsLeft = b - 1
	as = Fn3133(m, l0, u)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		q = N
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(u)+48))
	if ab <= 0 {
		q = N
		goto c
	}
	aN = int64(*(*int32)(unsafe.Add(a, uint32(l0)+104)))
	ac = ab - aN
	if ac <= 0 {
		goto u
	}
	v = base.I32_wrap_i64(ac) - -8192
v:
	if uint32(g) < uint32(v) {
		goto w
	}
	O = v
x:
	if l1 != -1 {
		goto y
	}
	P = v
z:
	q = P
c:
	m.StepsLeft = b - 1
	j = Fn4990(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 22
	w = j + 16
	c = j
	r = z
	x = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	E = Fn3126(m, l0, w, x-r)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < E {
		goto A
	}
	h = r
B:
	if h == 0 {
		goto C
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4983(m, c, 1, h, 24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aH & -513
	y = t
g:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(y+h)+16)) = uint8(aL)
	e = y
b:
	m.G0 = u + 144
	m.StepsLeft = b
	return e
q:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	e = ae
	goto b
d:
	e = 0
	goto b
r:
	g = l1
	goto s
t:
	m.StepsLeft = b - 1
	d = Fn4990(m, g&32760+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 22
	A = d + 16
	B = A
	f = z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(f) {
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn3128(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	C = Fn3126(m, l0, B, g-f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C <= 0 {
		goto i
	}
	B = B + C
	f = f + C
	goto D
a:
	m.StepsLeft = b
	return 0
E:
	D = 0
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L&64 != 0 {
		e = D
		goto b
	}
	if L&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = D
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(A+f))) = uint8(aj)
	if uint32(int32(uint32(g)>>1)) <= uint32(f) {
		goto G
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	p = Fn4983(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = an & -513
	e = p
	goto b
H:
	if f == 0 {
		goto E
	}
	goto h
i:
	goto H
G:
	e = d
	goto b
j:
	m.StepsLeft = b - 1
	i = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 22
	J = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	K = f + J
	if K != 0 {
		goto I
	}
J:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		e = i
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq - 1
	e = i
	goto b
I:
	base.MemoryCopy(m, i+16, A, K)
	goto J
F:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	e = D
	goto b
u:
	v = 8192
	goto v
w:
	O = l1
	goto x
y:
	P = O
	goto z
k:
	w = I + s + 16
	c = I
	r = s
	x = n
	goto e
l:
	I = k
	goto k
m:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	e = aa
	goto b
n:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = Z
	goto b
C:
	H = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y&64 != 0 {
		e = H
		goto b
	}
	if Y&128 != 0 {
		aa = H
		goto m
	}
	Z = H
	goto n
f:
	m.StepsLeft = b - 1
	l = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 22
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	W = h + V
	if W != 0 {
		goto K
	}
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&64 != 0 {
		y = l
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK - 1
	y = l
	goto g
M:
	w = w + E
	r = s
	goto e
N:
	F = x - -8192
	if uint32(g) < uint32(F) {
		goto O
	}
	Q = F
P:
	if l1 != -1 {
		goto Q
	}
	n = F
R:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 != 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	o = Fn4995(m, c, 1, n, 24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if o == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aB & -513
	I = o
	goto k
A:
	s = r + E
	if uint32(s+2048) < uint32(x) {
		goto M
	}
	if s != g {
		goto N
	}
	h = g
	goto B
O:
	Q = l1
	goto P
Q:
	n = Q
	goto R
p:
	G = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U&64 != 0 {
		e = G
		goto b
	}
	if U&128 == 0 {
		Z = G
		goto n
	}
	aa = G
	goto m
o:
	m.StepsLeft = b - 1
	k = Fn4990(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 22
	R = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = aD + R
	if S != 0 {
		goto S
	}
T:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE&64 != 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF - 1
	goto l
S:
	T = 16
	base.MemoryCopy(m, k+T, c+T, S)
	goto T
K:
	X = 16
	base.MemoryCopy(m, l+X, c+X, W)
	goto L
}
func Fn3272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ac, c, s, z, A, ad, B, C, g, o, d, l, p, D, ae int32
	var af, ag, ah, ai, E, aj, F, ak, al, am, G, an, t, ao, ap, aq int32
	var ar, as, H, at, u, au, av, I, aw, ax, ay, J, az, aA, aB, h int32
	var f, i, aC, j, aD, K, L, aE, N, v, aF, aG, aH, aI, O, q int32
	var aJ, aK, aL, P, Q, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, R int32
	var aW, S, aX, T, aY, U, aZ, a0, a1, e, k, a2, V, W, a3, X int32
	var w, a4, a5, a6, a7, Y, r, a8, a9, ba, bb, bc, bd, be, Z, bf int32
	var aa, bg, ab, bh, x, n int32
	var bi, bj, bk, bl, bm int64
	_, _, _ = aM, aS, bb
	y = 0
	ac = m.G0
	c = ac - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == y {
		goto q
	}
	if s&1 != 0 {
		goto r
	}
	B = l0 + 24
	C = l0 + 28
s:
	g = 0
	o = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(C) {
		goto u
	}
	F = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ak == 0 {
		n = F
		goto c
	}
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bj
	n = F
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return n
q:
	n = 1
	goto c
r:
	z = s & -2
	A = z + 8
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A
	C = A + ad<<2
	goto s
d:
	g = x
	o = o + 4
	goto t
b:
	a1 = m.G0
	e = a1 - 32
	m.G0 = e
	bm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bm
	m.StepsLeft = b - 1
	k = Fn4765(m, e+16)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V == 10 {
		goto v
	}
	X = l1
	w = V
w:
	switch w {
	case 0:
		Y = 8510066
		goto k
	default:
	case 2:
		goto x
	case 3:
		goto y
	case 8:
		goto z
	}
	m.StepsLeft = b - 1
	a7 = Fn667(m, w)
	a = m.M
	b = m.StepsLeft
	r = a7
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bb = Fn4767(m, ba, e+28, e+24, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	bd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd
	m.StepsLeft = b - 1
	Fn4472(m, 8624242, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Z&64 != 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = bf - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto f
	}
	if Z&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	ab = 32
	m.G0 = e + ab
	m.StepsLeft = b - 1
	Fn4647(m, c+ab)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	n = 0
	goto c
g:
	h = m.G0
	f = h + -64
	m.G0 = f
	bk = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bk
	m.StepsLeft = b - 1
	i = Fn4765(m, h+-16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bl
	m.StepsLeft = b - 1
	j = Fn4765(m, h+-24)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 10 {
		goto B
	}
	N = l1
	v = K
C:
	switch v {
	case 0:
		O = 8510066
		goto l
	default:
	case 2:
		goto D
	case 3:
		goto E
	case 8:
		goto F
	}
	m.StepsLeft = b - 1
	aI = Fn667(m, v)
	a = m.M
	b = m.StepsLeft
	q = aI
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = h + -4
	Q = h + -8
	m.StepsLeft = b - 1
	aM = Fn4767(m, aL, P, Q, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	aS = Fn4767(m, aR, P, Q, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+-48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(h+-40))) = j
	aU = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(h+-44))) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	m.StepsLeft = b - 1
	Fn4472(m, 8494452, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R&64 != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	S = aW - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto i
	}
	if R&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if T&64 != 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	U = aY - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto j
	}
	if T&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	m.G0 = f - -64
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	n = 0
	goto c
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if as == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = at
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	if H&65280 != 0 {
		goto J
	}
K:
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = c + 16
	m.StepsLeft = b - 1
	aw = Fn3230(m, av, I)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto L
	}
	J = c + 16
	m.StepsLeft = b - 1
	az = Fn4708(m, c+32, J)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, J)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if az != 0 {
		x = g
		goto d
	}
	goto g
m:
	x = d
	goto d
n:
	if g != 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = G
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if G&65280 != 0 {
		goto M
	}
N:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	aq = Fn3230(m, ap, c+32)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto m
o:
	if base.B2i32(l&32 == 0)|base.B2i32(p != 4) != 0 {
		goto b
	}
	goto n
u:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if int32(uint32(l)>>(uint(p)%32))&1 != 0 {
		goto p
	}
	D = 0
	if base.B2i32(l&29360128 == D)|base.B2i32(p != 8) == D {
		goto O
	}
	if l2 != 0 {
		goto o
	}
	if p == 1 {
		goto b
	}
P:
	E = 12
	if l&112|base.B2i32(l&E == E) != 0 {
		goto n
	}
	goto b
p:
	if g == 0 {
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aj == 0 {
		x = g
		goto d
	}
	goto g
O:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	bi = *(*int64)(unsafe.Add(a, uint32(d+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bi
	m.StepsLeft = b - 1
	ah = Fn3238(m, ae, c+8, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto p
	}
	if l2 == 0 {
		goto P
	}
	goto o
a:
	m.StepsLeft = b
	return 0
M:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	goto N
J:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	goto K
L:
	m.StepsLeft = b - 1
	Fn4647(m, I)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	v = aE
	goto C
l:
	q = O
	goto h
E:
	O = 8535465
	goto l
D:
	q = 8542427
	goto h
F:
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	q = aH + 16
	goto h
G:
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
H:
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
	goto j
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	X = W + 8
	w = a3
	goto w
k:
	r = Y
	goto e
y:
	Y = 8535465
	goto k
x:
	r = 8542427
	goto e
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	r = a6 + 16
	goto e
A:
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn3285(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, V, W, l, n, A, B, t, C, c, i, u, v, e, f, w int32
	var D, X, Y, E, F, Z, o, g, h, x, p, G, H, I, j, J int32
	var aa, K, ab, L, ac, ad, N, ae, k, af, O, ag, ah, ai, aj, ak int32
	var al, q, P, r, am, Q, an, ao, ap, s, aq, ar, R, as, at, au int32
	var av, aw, ax, d, y, ay, az, aA, S, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, T, U int32
	_, _, _, _, _ = ax, aC, aE, aI, aK
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	l = W + l1*28
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if uint32(n-68) < 2 {
		goto f
	}
	A = n - 112
	if int32(1)<<(uint(A)%32)&65603 != 0 {
		goto v
	}
	B = 0
w:
	if B != 0 {
		goto f
	}
	switch n - 59 {
	case 0, 2:
		goto f
	case 1:
		t = l
		goto p
	default:
	}
	if n != 209 {
		t = l
		goto p
	}
f:
	t = l - 28
p:
	C = t
	c = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	u = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u + 24
	e = u
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	switch f - 106 {
	case 0, 10, 11, 14:
		goto g
	case 1, 2, 3, 4, 5, 8, 9, 15, 16, 17, 18, 19, 20, 21:
		goto c
	case 6, 7, 12, 22:
		goto h
	case 13:
		goto i
	case 23, 24, 25:
		goto d
	default:
	}
	w = f - 50
	if uint32(w) <= 19 {
		goto A
	}
B:
	switch f - 199 {
	case 0:
		goto i
	case 1, 2:
		goto c
	case 3:
		goto d
	default:
	}
	if f == 165 {
		goto i
	}
	if f == 185 {
		goto g
	}
	switch f - 209 {
	case 0:
		goto h
	default:
	case 3:
		goto d
	}
c:
	F = 28
	v = v - F
	e = e - F
	goto z
o:
	m.StepsLeft = b
	return
v:
	B = base.B2i32(uint32(A) <= 16)
	goto w
q:
	i = U + i
	u = e - 28
	goto y
d:
	U = 1
	goto q
C:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Z != 0 {
		goto D
	}
	G = e
E:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if I != 0 {
		goto F
	}
G:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ae&32 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	O = af - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ah&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aj&8 != 0 {
		goto I
	}
J:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if P&4194304 != 0 {
		goto K
	}
	if P&262144 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aq&64 != 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	R = ar - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	if R != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
r:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4422(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aw&4 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = c
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 0 {
		C = G
		c = T
		goto x
	}
	goto o
l:
	goto C
i:
	if i == 0 {
		goto l
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	goto l
g:
	if i != 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+26))))
	if X == 1 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	E = Y
	goto s
h:
	if i != 0 {
		U = -1
		goto q
	}
	E = 0
	goto s
A:
	D = int32(1) << (uint(w) % 32)
	if D&229377 != 0 {
		goto g
	}
	if D&788992 != 0 {
		goto h
	}
	if w == 10 {
		goto d
	}
	goto B
D:
	o = v
	g = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = h - 59
	if uint32(x) <= 10 {
		goto N
	}
O:
	switch h - 128 {
	case 0:
		goto b
	case 1, 2, 3:
		goto m
	default:
	}
	if uint32(h-112) < 2 {
		goto b
	}
	switch h - 209 {
	case 0:
		goto b
	case 1, 2:
		p = g
		goto n
	case 3:
		goto m
	default:
	}
	if h == 118 {
		goto b
	}
	if h != 202 {
		p = g
		goto n
	}
m:
	p = g + 1
n:
	o = o - 28
	g = p
	goto M
P:
	G = o - 52
	goto E
b:
	if g == 0 {
		goto P
	}
	p = g - 1
	goto n
N:
	if int32(1)<<(uint(x)%32)&1541 != 0 {
		goto b
	}
	if x == 1 {
		goto m
	}
	goto O
F:
	j = H + 48
	J = I
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if aa == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ab - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
t:
	N = J - 1
	if N != 0 {
		j = j + 16
		J = N
		goto Q
	}
	goto G
a:
	m.StepsLeft = b
	return
H:
	m.StepsLeft = b - 1
	Fn4369(m, k)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3287(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto J
K:
	r = q - 48
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = am - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q == 0 {
		goto R
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q-44)))
	if ao&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4630(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
R:
	m.StepsLeft = b - 1
	Fn4369(m, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
L:
	ax = 12716200
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, _consts[49])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, _consts[51])) = az
	*(*int32)(unsafe.Add(a, _consts[50])) = y
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aA - d
	if S == 16384 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, _consts[52]))
	if 31 < uint32(aG) {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, _consts[53]))
	if S == aH {
		aI = 12717308
		aJ = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
		*(*int32)(unsafe.Add(a, _consts[54])) = d
		aK = 12717312
		aL = *(*int32)(unsafe.Add(a, _consts[52]))
		*(*int32)(unsafe.Add(a, _consts[52])) = aL + 1
		goto k
	}
u:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
S:
	aB = *(*int32)(unsafe.Add(a, _consts[55]))
	if 31 < uint32(aB) {
		goto u
	}
	aC = 12717316
	aD = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, _consts[56])) = d
	aE = 12717320
	aF = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = aF + 1
	goto k
}
func Fn3459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, o, p, O, P, i, g, Q, y, R, t, S, T, U, c, V int32
	var W, X, z, Y, Z, aa, A, ab, ac, ad, ae, af, ag, j, B, ah int32
	var ai, aj, ak, al, am, an, ao, d, ap, aq, C, ar, as, at, D, au int32
	var av, aw, ax, ay, u, v, az, aA, E, aB, F, aC, aD, k, q, G int32
	var aE, aF, aG, aH, aI, aJ, H, aK, aL, aM, aN, aO, aP, r, w, l int32
	var aQ, aR, n, aS, aT, h, aU, aV, I, J, aW, aX, s, K, aY, aZ int32
	var x, a0, a1, a2, a3, L, a4, e, f int32
	N = m.G0
	o = N - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if P != 1 {
		goto f
	}
	c = p
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V == 4 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X + z
	m.StepsLeft = b - 1
	Y = Fn4351(m, l1, z, l4)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[40]))
	if ae == 0 {
		j = Y
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if af == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ag
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	g = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	y = g + 16
	if i != 0 {
		goto n
	}
o:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(R)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	c = g
	goto k
a:
	m.StepsLeft = b
	return
n:
	base.MemoryCopy(m, y, p+16, i)
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = U - 1
	goto q
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j < 0-B {
		goto r
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ak != 6 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = aC
	q = aD
d:
	switch q {
	case 0:
		goto t
	case 1:
		goto h
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8422085, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	H = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, _consts[40]))
	if aN == 0 {
		goto h
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aO == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aP
	f = 0
	goto c
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = W
	goto g
m:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ad
	f = 1
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8603420, o)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aj
	f = 1
	goto c
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if am == 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	d = Fn4668(m, l2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	C = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		k = u
		q = v
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		k = u
		q = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = u
	q = v
	goto d
v:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	Fn3270(m, an, l4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	D = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aw
	f = 1
	goto c
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ax == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ay
	f = 0
	goto c
h:
	r = j>>31&B + j
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) <= uint32(r) {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a0 & -513
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(a1+r+16))) = uint8(k)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a2 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	L = l4 + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	e = L
	f = 6
	goto c
t:
	G = 0
	m.StepsLeft = b - 1
	Fn4470(m, G, 8422143, G)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aF == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aG
	f = 1
	goto c
u:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aM
	f = 1
	goto c
z:
	l = r + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aQ&64 != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	n = Fn4983(m, c, 1, l, 24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aT & -513
	s = n
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	K = r - w
	if K != 0 {
		goto B
	}
C:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+l+16))) = uint8(aZ)
	goto A
i:
	m.StepsLeft = b - 1
	h = Fn4978(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = aV + 1
	if I != 0 {
		goto D
	}
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aW&64 != 0 {
		s = h
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aX - 1
	s = h
	goto j
D:
	J = 16
	base.MemoryCopy(m, h+J, c+J, I)
	goto E
B:
	base.MemoryFill(m, s+w+16, int32(32), K)
	goto C
}
func Fn3462(m *base.Module, l0 int32, l1 int32) int32 {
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
	if B == 12 {
		goto m
	}
	k = p
	n = B
n:
	D = n & 255
	if D == 7 {
		goto o
	}
	if D == 10 {
		goto p
	}
	c = k
	H = n
q:
	I = H & 255
	switch I - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(I) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bi == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bj - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4646(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
f:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = 1
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bp == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4646(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bt + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	n = ag
	goto n
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aR) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn4533(m, i)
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
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aV
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3461(m, t, aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aZ == 0 {
		l = e
		goto i
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a0 == 10 {
		goto v
	}
	w = e
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	l = w
i:
	bu = *(*int64)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l))) = bu
	o = l
x:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto j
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
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = bd - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z == 0 {
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
o:
	d = k
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto q
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, as, l0+at, l1, l0)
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
	R = ax - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ai == J {
		goto z
	}
	L = 0
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, g, K+L, l0+aj, l1, l0)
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
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	O = an - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	P = aq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
z:
	L = 16
	goto A
a:
	m.StepsLeft = b
	return 0
t:
	if n&255 != 10 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if aA == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn3267(m, S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aE == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aF - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, aG)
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
d:
	m.StepsLeft = b - 1
	h = Fn4505(m)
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
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
u:
	t = i
	goto h
v:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a1 != 0 {
		goto B
	}
	X = v + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a6 == 0 {
		l = X
		goto i
	}
	w = X
	goto w
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3273(m, e, u, 2, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
	goto x
y:
	m.StepsLeft = b - 1
	Fn4646(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3466(m *base.Module, l0 int32, l1 int32) int32 {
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
	if C == 12 {
		goto n
	}
	k = p
	n = C
o:
	E = n & 255
	if E == 7 {
		goto p
	}
	if E == 10 {
		goto q
	}
	c = k
	I = n
r:
	J = I & 255
	switch J - 6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if uint32(J) <= 2 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bi == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bj - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4646(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
f:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = 1
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bp == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bq - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4646(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bu == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bv - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4646(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
h:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return by + 56
n:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	k = D
	n = ag
	goto o
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aR) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	U = Fn4533(m, i)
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
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aV
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3465(m, t, l0+aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aZ == 0 {
		l = e
		goto j
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a0 == 10 {
		goto w
	}
	w = e
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	l = w
j:
	bz = *(*int64)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l))) = bz
	o = l
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto k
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
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	X = bd - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X == 0 {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
p:
	d = k
	goto c
q:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		d = G
		goto c
	}
	c = G
	I = H
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, l0+as, l0+at, l1, l0)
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
	P = ax - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, g, l0+ai, l0+aj, l1, l0)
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
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
l:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	if n&255 != 10 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aA == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn3267(m, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aE == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aF - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, aG)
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
d:
	m.StepsLeft = b - 1
	h = Fn4505(m)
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
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	T = aO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
v:
	t = i
	goto i
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a1 != 0 {
		goto A
	}
	V = v + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a6 == 0 {
		l = V
		goto j
	}
	w = V
	goto x
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3273(m, e, u, 2, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
	goto y
z:
	m.StepsLeft = b - 1
	Fn4646(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3473(m *base.Module, l0 int32, l1 int32) int32 {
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
	if B == 12 {
		goto m
	}
	k = p
	n = B
n:
	D = n & 255
	if D == 7 {
		goto o
	}
	if D == 10 {
		goto p
	}
	c = k
	H = n
q:
	I = H & 255
	switch I - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(I) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+W)+8)))
	if aW != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, W, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
d:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bp == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4646(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
f:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bt == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bu)+8)) = 1
b:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bw == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4646(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bA + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	n = ah
	goto n
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aY) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	X = Fn4533(m, i)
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
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = a2
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3465(m, t, l0+a3, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a6 == 0 {
		l = e
		goto i
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a7 == 10 {
		goto v
	}
	w = e
w:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = be
	l = w
i:
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l))) = bB
	o = l
x:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bg == 0 {
		goto j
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
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bj + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = bk - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bm&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, j)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
o:
	d = k
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto q
r:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, l0+av, l0+aw, l1, l0)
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
	Q = aA - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ak != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 12715888
A:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, g, K, l0+am, l1, l0)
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
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
z:
	K = J
	goto A
a:
	m.StepsLeft = b
	return 0
t:
	if n&255 != 10 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if aD == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn3267(m, R)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+S)+8)))
	if aG == 0 {
		goto B
	}
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aJ == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aK - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, aL)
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
e:
	m.StepsLeft = b - 1
	h = Fn4505(m)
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
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
B:
	m.StepsLeft = b - 1
	Fn3270(m, S, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto C
u:
	t = i
	goto h
v:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a8 != 0 {
		goto D
	}
	Y = v + 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if bd == 0 {
		l = Y
		goto i
	}
	w = Y
	goto w
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	bb = Fn3273(m, e, u, 2, int32(uint32(ba)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = bb
	goto x
y:
	m.StepsLeft = b - 1
	Fn4646(m, j)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3474(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, g, ad, r, B, C, ae, p, l, D, E, F, G, c, H, I int32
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
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+R)+8)))
	if aB != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, R, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bb == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = 1
b:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if be == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bf - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4646(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bi + 56
l:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	p = ae
	l = C
	goto m
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aH) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	T = Fn4533(m, j)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = aK - 1
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aL
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3465(m, u, l0+aM, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	V = l0 + U
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aO == 0 {
		goto u
	}
	n = V
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		f = e
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR == 10 {
		goto w
	}
	w = e
x:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aY
	f = w
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aZ == 10 {
		goto y
	}
	q = n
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
	Z = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z == 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a9&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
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
e:
	m.StepsLeft = b - 1
	Fn3458(m, h, K, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	S = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn3270(m, L, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = 12715888
	goto e
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, l0+ak, l0+al, l1, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
r:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ah == 0 {
		goto C
	}
	K = J
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N == 0 {
		goto B
	}
	if N != 10 {
		t = s
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aj + 8
	goto e
C:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		K = 12715888
		goto D
	}
a:
	m.StepsLeft = b
	return 0
s:
	if p&255 != 10 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if an == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ao = Fn3267(m, O)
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
	if aq == 0 {
		goto E
	}
F:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto b
f:
	m.StepsLeft = b - 1
	i = Fn4505(m)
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
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = ay - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, i)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
E:
	m.StepsLeft = b - 1
	Fn3270(m, P, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto F
t:
	u = j
	goto h
u:
	m.StepsLeft = b - 1
	Fn3270(m, U, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = 12715888
	goto v
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS != 0 {
		goto G
	}
	W = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		f = W
		goto i
	}
	w = W
	goto x
G:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn3273(m, e, n, 8, int32(uint32(aU)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto j
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	q = a0 + 8
	goto z
A:
	m.StepsLeft = b - 1
	Fn4646(m, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, f, c, ay, v, R, S, az, p, T, U, aA, V, e, W, aB int32
	var aC, q, aD, r, aE, aF, j, aG, w, aH, aI, d, x, aJ, aK, aL int32
	var aM, k, X, aN, aO, Y, Z, aP, y, z, aa, aQ, ab, A, ac, s int32
	var t, aR, ad, aS, aT, ae, B, af, C, D, ag, aU, aV, aW, ah, aX int32
	var aY, aZ, a0, a1, E, a2, a3, F, ai, a4, G, a5, aj, a6, a7, a8 int32
	var ak, H, I, a9, ba, bb, g, bc, bd, J, be, bf, bg, bh, bi, al int32
	var bj, K, bk, h, L, bl, am, bm, o, bn, N, bo, bp, O, an, bq int32
	var l, br, bs, bt, bu, bv, bw, bx, by, i, bz, ao, ap, aq, ar, bA int32
	var P, as, bB, u, bC, at, bD, n, bE, au, bF, bG, bH, bI, Q, bJ int32
	var av, bK, aw, bL, bM, bN int32
	var bO int64
	_, _ = aL, aZ
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + ay
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if R == 12 {
		goto q
	}
	p = v
	T = R
r:
	switch T&255 - 8 {
	case 0:
		V = p
		goto e
	default:
	case 2:
		goto s
	}
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3488(m, p, a7, l1, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
u:
	i = 12715888
f:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	ao = 0
	if base.B2i32(bz == ao)|base.B2i32(i == ao) != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ap&65280 == 0 {
		u = i
		goto g
	}
	if ap&255 == 10 {
		goto v
	}
	P = i
w:
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bB + 1
	u = P
g:
	bO = *(*int64)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = l0 + bC
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(at))) = bO
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	au = bE - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bG&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, n)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
d:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = l0 + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if bJ == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bK - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn4646(m, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
h:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bN + 56
c:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bs, c, bt+bu)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	i = bx
	goto f
i:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bc == 0 {
		h = g
		goto j
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bd == 10 {
		goto y
	}
	K = g
z:
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bk
	h = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if am&65280 == 0 {
		o = h
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	o = h
k:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + bp
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	if an&65280 == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bq + 1
	goto b
l:
	I = ak + e
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if a9 == 0 {
		l = e
		goto c
	}
	if H == 0 {
		g = I
		goto i
	}
	m.StepsLeft = b - 1
	ba = Fn3489(m, H, I, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	i = ba
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aB + aC
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if W != aD {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto A
	}
	if r < 0 {
		goto B
	}
	if r&4 == 0 {
		l = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if a5&33554431 != 0 {
		goto C
	}
	aj = 0
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = a6
	H = aj
	goto l
s:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if aA != 8 {
		goto t
	}
	V = U + 8
	goto e
q:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	p = S
	T = az
	goto r
A:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = r
	H = aE
	goto l
B:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aG) {
		goto E
	}
	d = e
	x = W
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aJ != 0 {
		goto m
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aK&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aL = Fn4383(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto G
	}
H:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+204))
	if aU != 0 {
		l = d
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aV&128 == 0 {
		l = d
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aW != 0 {
		goto I
	}
J:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aZ = Fn4539(m, aY, j, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a1 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + a3
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ai&65280 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a4 + 1
	goto b
E:
	m.StepsLeft = b - 1
	w = Fn4378(m, e)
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
	goto F
a:
	m.StepsLeft = b
	return 0
G:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(X) {
		goto K
	}
	y = k
L:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(z+(aa|aQ)<<2)))
	if ab == -1 {
		goto n
	}
	A = ab + z
	ac = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ac == j {
		C = A
		goto o
	}
	s = A
	t = ac
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aR != aa) != 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ad != aS {
		goto p
	}
	m.StepsLeft = b - 1
	aT = Fn10583(m, t+16, j+16, ad)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		C = s
		goto o
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ae == -1 {
		goto n
	}
	B = ae + z
	af = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if af != j {
		s = B
		t = af
		goto M
	}
	C = B
o:
	D = C
N:
	if D != 0 {
		g = D
		goto i
	}
	goto H
K:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aN&64 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X - 1
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = aO
P:
	m.StepsLeft = b - 1
	Z = Fn4533(m, Y)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	y = Z
	goto L
O:
	Y = k
	goto P
n:
	D = 0
	goto N
I:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
	goto J
C:
	aj = G
	goto D
y:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if be != 0 {
		goto Q
	}
	al = J + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if bj == 0 {
		h = al
		goto j
	}
	K = al
	goto z
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	bh = Fn3273(m, g, c, 1, int32(uint32(bg)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = bh
	goto k
v:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = aq + 8
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+17)))
	if bA == 0 {
		u = ar
		goto g
	}
	P = ar
	goto w
x:
	m.StepsLeft = b - 1
	Fn4646(m, n)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, f, ay, az, v, S, T, aA, o, U, V, aB, W, c, e, X int32
	var aC, aD, p, aE, q, aF, aG, i, aH, w, aI, aJ, d, x, aK, aL int32
	var aM, aN, j, Y, aO, aP, Z, aa, aQ, y, z, ab, aR, ac, A, ad int32
	var r, s, aS, ae, aT, aU, af, B, ag, C, D, ah, aV, aW, aX, aY int32
	var aZ, a0, E, a1, a2, F, ai, a3, G, a4, aj, a5, a6, a7, ak, H int32
	var I, a8, a9, ba, g, bb, bc, J, bd, be, bf, bg, bh, al, bi, K int32
	var bj, n, bk, t, bl, L, bm, bn, N, am, bo, k, bp, bq, br, bs int32
	var bt, bu, bv, bw, h, bx, O, an, ao, ap, by, P, aq, bz, u, bA int32
	var ar, bB, bC, Q, bD, as, bE, at, bF, bG, l, bH, au, bI, bJ, bK int32
	var bL, R, bM, av, bN, aw, bO, bP, bQ int32
	var bR, bS int64
	_, _ = aM, aY
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + az
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if S == 12 {
		goto p
	}
	o = v
	U = S
q:
	switch U&255 - 8 {
	case 0:
		W = o
		goto e
	default:
	case 2:
		goto r
	}
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3488(m, o, a6, l1, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
t:
	h = 12715888
f:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	O = 0
	if base.B2i32(bx == O)|base.B2i32(h == O) == O {
		goto u
	}
v:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = l0 + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if bD == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bE - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn4646(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	au = bH - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bJ&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, l)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
d:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = l0 + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if bM == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bN - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn4646(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bQ + 56
c:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bq, c, br+bs)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	h = bv
	goto f
h:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bb == 0 {
		n = g
		goto i
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bc == 10 {
		goto x
	}
	K = g
y:
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bj
	n = K
i:
	bR = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(n))) = bR
	t = n
z:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bl == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + bn
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if am&65280 == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bo + 1
	goto b
j:
	I = ak + e
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if a8 == 0 {
		k = e
		goto c
	}
	if H == 0 {
		g = I
		goto h
	}
	m.StepsLeft = b - 1
	a9 = Fn3489(m, H, I, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = a9
	goto f
e:
	c = l0 + ay
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = aC + aD
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if X != aE {
		k = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 16 <= q {
		goto A
	}
	if q < 0 {
		goto B
	}
	if q&4 == 0 {
		k = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if a4&33554431 != 0 {
		goto C
	}
	aj = 0
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = a5
	H = aj
	goto j
r:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if aB != 8 {
		goto s
	}
	W = V + 8
	goto e
p:
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	o = T
	U = aA
	goto q
A:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ak = q
	H = aF
	goto j
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aH) {
		goto E
	}
	d = e
	x = X
F:
	aK = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aK != 0 {
		goto k
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aL&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aM = Fn4383(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto G
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)+204))
	if aV != 0 {
		k = d
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if aW&128 == 0 {
		k = d
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aY = Fn4539(m, aX, i, c)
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
E:
	m.StepsLeft = b - 1
	w = Fn4378(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if w == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aJ
	goto F
a:
	m.StepsLeft = b
	return 0
G:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(Y) {
		goto I
	}
	y = j
J:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(z+(ab|aR)<<2)))
	if ac == -1 {
		goto l
	}
	A = ac + z
	ad = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ad == i {
		C = A
		goto m
	}
	r = A
	s = ad
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if base.B2i32(s == 0)|base.B2i32(aS != ab) != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ae != aT {
		goto n
	}
	m.StepsLeft = b - 1
	aU = Fn10583(m, s+16, i+16, ae)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		C = r
		goto m
	}
n:
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if af == -1 {
		goto l
	}
	B = af + z
	ag = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ag != i {
		r = B
		s = ag
		goto K
	}
	C = B
m:
	D = C
L:
	if D != 0 {
		g = D
		goto h
	}
	goto H
I:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aO&64 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y - 1
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Z = aP
N:
	m.StepsLeft = b - 1
	aa = Fn4533(m, Z)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	y = aa
	goto J
M:
	Z = j
	goto N
l:
	D = 0
	goto L
C:
	aj = G
	goto D
x:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if bd != 0 {
		goto O
	}
	al = J + 8
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if bi == 0 {
		n = al
		goto i
	}
	K = al
	goto y
O:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	bg = Fn3273(m, g, c, 2, int32(uint32(bf)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	t = bg
	goto z
u:
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if an&65280 == 0 {
		u = h
		goto o
	}
	if an&255 == 10 {
		goto P
	}
	P = h
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bz + 1
	u = P
o:
	bS = *(*int64)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = l0 + bA
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(ar))) = bS
	goto v
P:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = ao + 8
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+17)))
	if by == 0 {
		u = ap
		goto o
	}
	P = ap
	goto Q
w:
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, ax, f, T, U, ay, az, c, e, V, aA, aB, q, aC, r, aD int32
	var aE, i, aF, w, aG, aH, d, x, aI, aJ, aK, aL, j, W, aM, aN int32
	var X, Y, aO, y, z, Z, aP, aa, A, ab, s, t, aQ, ac, aR, aS int32
	var ad, B, ae, C, D, af, aT, aU, aV, ag, ah, aW, aX, E, ai, aY int32
	var k, aZ, a0, a1, a2, F, a3, a4, G, aj, a5, H, a6, ak, a7, a8 int32
	var al, I, J, a9, ba, bb, g, bc, bd, K, be, bf, bg, bh, bi, am int32
	var bj, L, bk, h, bl, bm, u, N, bn, an, bo, o, bp, O, bq, br int32
	var P, ao, bs, l, bt, bu, bv, bw, ap, bx, by, bz, bA, bB, bC, Q int32
	var bD, aq, p, ar, as, at, bE, R, au, bF, v, bG, av, bH, n, bI int32
	var aw, bJ, bK, bL, bM int32
	var bN int64
	_, _ = aK, a0
	S = 0
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if ay == S {
		goto n
	}
	c = U
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aA + aB
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if V != aC {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto p
	}
	if r < 0 {
		goto q
	}
	if r&4 == 0 {
		l = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if a6&33554431 != 0 {
		goto r
	}
	ak = 0
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	al = a7
	I = ak
t:
	J = al + e
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if a9 == 0 {
		l = e
		goto c
	}
	if I == 0 {
		g = J
		goto e
	}
	m.StepsLeft = b - 1
	ba = Fn3489(m, I, J, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Q = ba
u:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	aq = 0
	if base.B2i32(bD == aq)|base.B2i32(Q == aq) != 0 {
		goto b
	}
	p = Q
v:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ar&65280 == 0 {
		v = p
		goto f
	}
	if ar&255 == 10 {
		goto w
	}
	R = p
x:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bF + 1
	v = R
f:
	bN = *(*int64)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = l0 + bG
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(av))) = bN
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = bI - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bK&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, n)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
d:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bM + 56
n:
	m.StepsLeft = b - 1
	Fn3270(m, T, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		c = 12715888
		goto o
	}
a:
	m.StepsLeft = b
	return 0
c:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv == 10 {
		goto z
	}
	ap = c
A:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	m.StepsLeft = b - 1
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bu, ap, bx+by)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Q = bB
	goto u
e:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bc == 0 {
		h = g
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bd == 10 {
		goto B
	}
	L = g
C:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bk
	h = L
g:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bl == 10 {
		goto D
	}
	u = c
E:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	an = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if an&65280 == 0 {
		o = h
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	o = h
h:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bp == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + br
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if ao&65280 == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bs + 1
	goto b
p:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = r
	I = aD
	goto t
F:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto b
	}
	p = 12715888
	goto v
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aF) {
		goto G
	}
	d = e
	x = V
H:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aI != 0 {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aJ&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aK = Fn4383(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto I
	}
J:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(af)+204))
	if aT != 0 {
		l = d
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aU&128 == 0 {
		l = d
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aV == 10 {
		goto K
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aX == 0 {
		k = c
		goto j
	}
	E = c
L:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
	k = E
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	a0 = Fn4539(m, aZ, i, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + a4
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if aj&65280 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
	goto b
G:
	m.StepsLeft = b - 1
	w = Fn4378(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if w == 0 {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aH
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(W) {
		goto M
	}
	y = j
N:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z+(Z|aP)<<2)))
	if aa == -1 {
		goto k
	}
	A = aa + z
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab == i {
		C = A
		goto l
	}
	s = A
	t = ab
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aQ != Z) != 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ac != aR {
		goto m
	}
	m.StepsLeft = b - 1
	aS = Fn10583(m, t+16, i+16, ac)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		C = s
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ad == -1 {
		goto k
	}
	B = ad + z
	ae = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ae != i {
		s = B
		t = ae
		goto O
	}
	C = B
l:
	D = C
P:
	if D != 0 {
		g = D
		goto e
	}
	goto J
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aM&64 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W - 1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = aN
R:
	m.StepsLeft = b - 1
	Y = Fn4533(m, X)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	y = Y
	goto N
Q:
	X = j
	goto R
k:
	D = 0
	goto P
K:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = ag + 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aW != 0 {
		E = ah
		goto L
	}
	k = ah
	goto j
r:
	ak = H
	goto s
B:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if be != 0 {
		goto S
	}
	am = K + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if bj == 0 {
		h = am
		goto g
	}
	L = am
	goto C
S:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	bh = Fn3273(m, g, c, 8, int32(uint32(bg)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = bh
	goto h
D:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	u = bm + 8
	goto E
z:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = bw + 8
	goto A
w:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = as + 8
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	if bE == 0 {
		v = at
		goto f
	}
	R = at
	goto x
y:
	m.StepsLeft = b - 1
	Fn4646(m, n)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, k, af, l, ag, ah, f, e, p, ai, v, aj, ak, w, al, am int32
	var x, q, an, y, ao, z, A, ap, B, aq, C, h, ar, as, D, at int32
	var E, F, au, G, H, i, av, I, r, aw, J, ax, K, ay, az, L int32
	var aA, n, aB, aC, aD, aE, c, N, aF, aG, aH, o, aI, aJ, d, O int32
	var aK, P, aL, Q, aM, aN, R, S, aO, T, aP, U, aQ, aR, V, W int32
	var j, aS, X, s, aT, Y, aU, aV, aW, Z, aX, aY, aa, aZ, a0, a1 int32
	var ab, t, a2, a3, u, a4, ac, a5, ad, a6, a7, a8, a9, g int32
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ag != 6 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ah != 6 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = A & ap & 512
	if A&64 != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != 1 {
		goto e
	}
	C = p + q
	m.StepsLeft = b - 1
	h = Fn4983(m, e, 1, C, 24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = as & -513
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = at + 1
	if E != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D | B
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + au
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	g = l1
b:
	m.StepsLeft = b
	return g + 28
f:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aA == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	aD = Fn4671(m, l)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N != 6 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aI&64 != 0 {
		d = o
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
	d = o
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S == 0 {
		goto s
	}
	W = S + O
	m.StepsLeft = b - 1
	j = Fn4978(m, W&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	X = j + 16
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		goto t
	}
u:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = aT + 1
	if Y != 0 {
		goto v
	}
w:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + aW
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aU&aV&512 | 22
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aX&64 != 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aY - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a0&64 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto c
	}
	t = d
j:
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a4 == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a8
	goto b
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + ai
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aj&64 != 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
	w = 262
y:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		g = l1
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	x = am - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		g = l1
		goto b
	}
	goto f
x:
	w = 6
	goto y
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + an
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao&64 != 0 {
		goto z
	}
	z = 262
A:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	g = l1
	goto b
z:
	z = 6
	goto A
e:
	H = p + q
	m.StepsLeft = b - 1
	i = Fn4978(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	I = i + 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r != 0 {
		goto B
	}
C:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = aw + 1
	if J != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B | 22
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + ax
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 262
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		g = l1
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	L = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		goto f
	}
	g = l1
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	F = 16
	base.MemoryCopy(m, p+h+F, f+F, E)
	goto o
B:
	base.MemoryCopy(m, I, e+16, r)
	goto C
D:
	base.MemoryCopy(m, I+r, f+16, J)
	goto E
p:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aB&64 != 0 {
		c = n
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aC + 1
	c = n
	goto g
q:
	if N == 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	aG = Fn4671(m, k)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
	goto h
F:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto G
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aK
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL&64 != 0 {
		goto H
	}
	Q = 262
I:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = Q
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&64 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aN - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		t = c
		goto j
	}
	goto c
H:
	Q = 6
	goto I
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aO
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP&64 != 0 {
		goto J
	}
	U = 262
K:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = U
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	V = aR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		t = d
		goto j
	}
	goto c
J:
	U = 6
	goto K
t:
	base.MemoryCopy(m, X, c+16, s)
	goto u
v:
	base.MemoryCopy(m, X+s, d+16, Y)
	goto w
}
func Fn3665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, l, e, aP, c, B, aQ, f, C, aR, aS, n, aT, aU, D, aV int32
	var X, aW, aX, aY, aZ, a0, a1, Y, Z, a2, aa, a3, a4, a5, a6, E int32
	var a7, a8, F, a9, ba, G, ab, o, ac, H, bb, d, I, ad, ae, af int32
	var J, ag, bc, j, bd, be, bf, bg, bh, bi, q, bj, bk, ah, bl, ai int32
	var aj, bm, ak, bn, g, bo, r, bp, al, am, K, L, an, ao, bq, br int32
	var ap, s, aq, t, ar, u, bs, bt, as, bu, at, au, bv, av, bw, h int32
	var bx, v, by, aw, ax, N, O, ay, az, bz, bA, aA, w, aB, x, aC int32
	var P, p, bB, bC, bD, bE, k, Q, bF, bG, R, bH, bI, bJ, S, i int32
	var bK, y, bL, aD, aE, T, U, aF, aG, bM, bN, aH, z, aI, A, aJ int32
	var bO, V, bP, aK, aL, bQ, W, bR, bS, bT, bU, bV, bW, bX, bY, aM int32
	var bZ, aN int32
	var b0, b1 int64
	aO = m.G0
	l = aO - 16
	m.G0 = l
	e = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = l0 + aP
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(B) <= uint32(aQ) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C&255 == 11 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if C&65280 == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
a:
	aM = e + 28
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if bZ == 64 {
		e = aM
		goto t
	}
	aN = aM
v:
	m.G0 = l + 16
	m.StepsLeft = b
	return aN
l:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = bY
	goto v
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	if a9&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	ba = *(*int32)(unsafe.Add(a, uint32(F)+28))
	G = ba + B*20
	ab = G - 12
	o = *(*int32)(unsafe.Add(a, uint32(ab)))
	if o&33554431 == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac == 10 {
		goto w
	}
	d = c
	I = 0
	ad = ac
x:
	ae = ad & 255
	if int32(uint32(o)>>(uint(ae)%32))&1 != 0 {
		goto a
	}
	if base.B2i32(o&29360128 == 0)|base.B2i32(ae != 8) != 0 {
		goto d
	}
	af = G - 16
	if o&4194304 != 0 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bs&32 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	av = Fn3216(m, u, 388)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if av == 0 {
		goto d
	}
	h = av
m:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if v == h {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if by&1 != 0 {
		goto A
	}
	aA = v
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = base.B2i32(w == h)
	if w == h {
		x = aB
		goto f
	}
	if w != 0 {
		aA = w
		goto B
	}
	x = aB
f:
	aC = x
C:
	if aC != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(ab)))
	if P&4096 != 0 {
		goto D
	}
E:
	if P&32768 == 0 {
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bD != 8 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, _consts[44]))
	k = bE
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bF == 8 {
		goto G
	}
	if Q != 0 {
		S = Q
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if R != 0 {
		goto H
	}
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k = bJ
	goto F
u:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = aR + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aT != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if X&65280 != 0 {
		goto K
	}
L:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	m.StepsLeft = b - 1
	a0 = Fn3200(m, c, aZ, l+15)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a0 != 0 {
		goto M
	}
	if Y != 0 {
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if a5&1 != 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(n))) = b1
	goto c
J:
	b0 = *(*int64)(unsafe.Add(a, uint32(n)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(c))) = b0
	goto c
K:
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aW + 1
	goto L
b:
	m.StepsLeft = b
	return 0
M:
	if Y == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto l
w:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	d = H + 8
	I = H
	ad = bb
	goto x
h:
	m.StepsLeft = b - 1
	Fn3227(m, F, G-20, B, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto l
N:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	m.StepsLeft = b - 1
	bV = Fn3241(m, J, bU)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if bV != 0 {
		goto a
	}
	goto h
y:
	J = *(*int32)(unsafe.Add(a, uint32(af)))
	if o&524288 != 0 {
		goto N
	}
	ag = J + 4
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	j = ag
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag+bc<<3) <= uint32(j) {
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if bd&8 != 0 {
		goto P
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bj&32 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	ak = Fn3216(m, q, 388)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if ak == 0 {
		goto i
	}
	g = ak
p:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if r == g {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bp&1 != 0 {
		goto R
	}
	ap = r
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(s == g)
	if s == g {
		t = aq
		goto j
	}
	if s != 0 {
		ap = s
		goto S
	}
	t = aq
j:
	ar = t
T:
	if ar != 0 {
		goto a
	}
i:
	j = j + 8
	goto O
P:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	m.StepsLeft = b - 1
	bh = Fn3241(m, be, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		goto a
	}
	goto i
Q:
	bk = *(*int32)(unsafe.Add(a, _consts[58]))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(int32(uint32(ah-1)>>2)) < uint32(bk) {
		goto U
	}
V:
	m.StepsLeft = b - 1
	aj = Fn3209(m, q, 0, 128)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if aj != 0 {
		g = aj
		goto p
	}
	goto i
U:
	bl = *(*int32)(unsafe.Add(a, _consts[59]))
	ai = *(*int32)(unsafe.Add(a, uint32(bl+ah)))
	if ai != 0 {
		g = ai
		goto p
	}
	goto V
R:
	al = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if al == 0 {
		goto W
	}
	am = al + 1
	K = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = am - 1
	an = 0
	ao = base.B2i32(L != an)
	if L == an {
		t = ao
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)+288))
	br = *(*int32)(unsafe.Add(a, uint32(bq+K)))
	if br != g {
		am = L
		K = K + 4
		goto X
	}
	t = ao
	goto j
W:
	ar = 0
	goto T
z:
	bt = *(*int32)(unsafe.Add(a, _consts[58]))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(int32(uint32(as-1)>>2)) < uint32(bt) {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	au = Fn3209(m, u, 0, 128)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if au != 0 {
		h = au
		goto m
	}
	goto d
Y:
	bu = *(*int32)(unsafe.Add(a, _consts[59]))
	at = *(*int32)(unsafe.Add(a, uint32(bu+as)))
	if at != 0 {
		h = at
		goto m
	}
	goto Z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if aw == 0 {
		goto aa
	}
	ax = aw + 1
	N = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ax - 1
	ay = 0
	az = base.B2i32(O != ay)
	if O == ay {
		x = az
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)+288))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+N)))
	if bA != h {
		ax = O
		N = N + 4
		goto ab
	}
	x = az
	goto f
aa:
	aC = 0
	goto C
D:
	p = 0
	m.StepsLeft = b - 1
	bB = Fn769(m, d, p, p, p, p, p)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB != 0 {
		goto a
	}
	goto E
e:
	if I != 0 {
		goto ac
	}
q:
	V = 0
	bP = *(*int32)(unsafe.Add(a, _consts[44]))
	aK = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	if aK == V {
		W = V
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if aL == 0 {
		W = V
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	W = int32(uint32(bQ) >> 31)
r:
	m.StepsLeft = b - 1
	bR = Fn3229(m, P, d, W, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if bR != 0 {
		goto a
	}
	goto h
s:
	if i == 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	if y == i {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bL&1 != 0 {
		goto ad
	}
	aH = y
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = base.B2i32(z == i)
	if z == i {
		A = aI
		goto k
	}
	if z != 0 {
		aH = z
		goto ae
	}
	A = aI
k:
	aJ = A
af:
	if aJ != 0 {
		goto a
	}
	goto e
n:
	i = 0
	goto s
ag:
	i = S
	goto s
g:
	goto ag
G:
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = bG
	goto g
H:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bH != 1 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bI != 0 {
		S = 0
		goto g
	}
	goto I
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if aD == 0 {
		goto ah
	}
	aE = aD + 1
	T = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = aE - 1
	aF = 0
	aG = base.B2i32(U != aF)
	if U == aF {
		A = aG
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)+288))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+T)))
	if bN != i {
		aE = U
		T = T + 4
		goto ai
	}
	A = aG
	goto k
ah:
	aJ = 0
	goto af
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if bO != 0 {
		goto h
	}
	goto q
	goto q
}
func Fn3719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, H, I, J, K, L, N, O, P, Q, R, S, h, T int32
	var U, V, W, i, j, X, Y, k, q, Z, aa, ab, ac, ad, ae, r int32
	var af, ag, ah, s, ai, t, aj, ak, al, u, l, am, n, an, ao, d int32
	var v, ap, aq, ar, as, w, at, au, av, x, aw, g, ax, y, f, ay int32
	var az, z, A, aA, aB, aC, aD, aE, e, o, aF, aG, aH, B, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, p, aY int32
	var C, D, aZ, a0, a1, E int32
	_, _, _, _, _ = aE, aJ, aL, aP, aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3720(m, F, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[40]))
	if I != 0 {
		goto j
	}
	switch c + 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if S != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+68))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if T != 62 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if U != 1 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[60]))
	if V != 1720 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + Y
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if q&65280 == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
f:
	m.StepsLeft = b - 1
	Fn159(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l1 + 28
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return E
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = a1
	goto g
j:
	if uint32(c-1) <= 4294967293 {
		goto m
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L&6 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
	goto d
m:
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 2
	goto b
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 3
	goto b
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad != 0 {
		goto o
	}
	r = 0
p:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	s = ah + 3
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = ai & 776
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != 1 {
		goto q
	}
	u = s
r:
	l = u << 4
	am = *(*int32)(unsafe.Add(a, _consts[51]))
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(am-n) < uint32(l) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = n + l
	d = n
	v = t | 1114112
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if ap&16 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	ar = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = ar
v:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	at = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if au != 0 {
		goto w
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x != 0 {
		f = x
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	g = Fn4978(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if y == 0 {
		f = g
		goto h
	}
	base.MemoryFill(m, g, int32(0), y)
	f = g
h:
	if f&1 != 0 {
		goto y
	}
	z = f
z:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int32)(unsafe.Add(a, _consts[44])) = d
	A = *(*int32)(unsafe.Add(a, _consts[60]))
	if A == 1720 {
		goto A
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB | 131072
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aD&4 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = d
e:
	m.StepsLeft = b - 1
	Fn159(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[40]))
	if aX == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if aY != 149 {
		goto C
	}
	D = p
D:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aZ&6 == 0 {
		E = D
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a0)+8)) = 0
	goto d
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + ae
	goto p
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = al + s
	goto r
s:
	m.StepsLeft = b - 1
	an = Fn3225(m, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
	v = t | 1376256
	goto t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = aq
	goto v
w:
	m.StepsLeft = b - 1
	Fn3222(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, _consts[59]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+f)))
	z = az
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b
	return aA | 1
B:
	aE = 12716200
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, _consts[49])) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, _consts[51])) = aG
	*(*int32)(unsafe.Add(a, _consts[50])) = o
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = aH - e
	if B == 16384 {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, _consts[52]))
	if 31 < uint32(aN) {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, _consts[53]))
	if B == aO {
		aP = 12717308
		aQ = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ
		*(*int32)(unsafe.Add(a, _consts[54])) = e
		aR = 12717312
		aS = *(*int32)(unsafe.Add(a, _consts[52]))
		*(*int32)(unsafe.Add(a, _consts[52])) = aS + 1
		goto e
	}
i:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto e
E:
	aI = *(*int32)(unsafe.Add(a, _consts[55]))
	if 31 < uint32(aI) {
		goto i
	}
	aJ = 12717316
	aK = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	*(*int32)(unsafe.Add(a, _consts[56])) = e
	aL = 12717320
	aM = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = aM + 1
	goto e
C:
	*(*int32)(unsafe.Add(a, _consts[61])) = p
	C = 12716576
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	D = C
	goto D
}
func Fn3724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, I, J, s, K, c, L, N, O, P, Q, R, S, T, U int32
	var V, W, h, X, Y, Z, aa, i, j, ab, ac, k, t, ad, ae, af int32
	var ag, ah, ai, u, aj, ak, al, v, am, w, an, ao, ap, x, l, aq int32
	var n, ar, as, d, y, at, au, av, aw, z, ax, ay, az, A, aA, g int32
	var aB, B, f, aC, aD, C, D, aE, aF, aG, aH, aI, e, o, aJ, aK int32
	var aL, E, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, p, a2, F, G, a3, a4, a5, a6, H int32
	_, _, _, _, _ = aI, aN, aP, aT, aV
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + q
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if I != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3270(m, q, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = 12715888
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3720(m, s, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[40]))
	if N != 0 {
		goto l
	}
	switch c + 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if W != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+68))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if X != 62 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if Y != 1 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[60]))
	if Z != 1720 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + ac
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if t&65280 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
f:
	m.StepsLeft = b - 1
	Fn159(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a5 + 28
j:
	s = r
	goto k
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return H
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = a6
	goto g
l:
	if uint32(c-1) <= 4294967293 {
		goto o
	}
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
	goto d
o:
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 2
	goto b
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	goto b
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah != 0 {
		goto q
	}
	u = 0
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = al + 3
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = am & 776
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ao != 1 {
		goto s
	}
	x = v
t:
	l = x << 4
	aq = *(*int32)(unsafe.Add(a, _consts[51]))
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(aq-n) < uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = n + l
	d = n
	y = w | 1114112
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if at&16 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	av = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	z = av
x:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	ax = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ay != 0 {
		goto y
	}
z:
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if A != 0 {
		f = A
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	g = Fn4978(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if B == 0 {
		f = g
		goto h
	}
	base.MemoryFill(m, g, int32(0), B)
	f = g
h:
	if f&1 != 0 {
		goto A
	}
	C = f
B:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int32)(unsafe.Add(a, _consts[44])) = d
	D = *(*int32)(unsafe.Add(a, _consts[60]))
	if D == 1720 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF | 131072
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aH&4 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = d
e:
	m.StepsLeft = b - 1
	Fn159(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn154(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4976(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a1 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if a2 != 149 {
		goto E
	}
	G = p
F:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a3&6 == 0 {
		H = G
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = 0
	goto d
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ai
	goto r
s:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	x = ap + v
	goto t
u:
	m.StepsLeft = b - 1
	ar = Fn3225(m, l)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = ar
	y = w | 1376256
	goto v
w:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = au
	goto x
y:
	m.StepsLeft = b - 1
	Fn3222(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto z
A:
	aC = *(*int32)(unsafe.Add(a, _consts[59]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+f)))
	C = aD
	goto B
C:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b
	return aE | 1
D:
	aI = 12716200
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, _consts[49])) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, _consts[51])) = aK
	*(*int32)(unsafe.Add(a, _consts[50])) = o
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = aL - e
	if E == 16384 {
		goto G
	}
	aR = *(*int32)(unsafe.Add(a, _consts[52]))
	if 31 < uint32(aR) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[53]))
	if E == aS {
		aT = 12717308
		aU = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
		*(*int32)(unsafe.Add(a, _consts[54])) = e
		aV = 12717312
		aW = *(*int32)(unsafe.Add(a, _consts[52]))
		*(*int32)(unsafe.Add(a, _consts[52])) = aW + 1
		goto e
	}
i:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
G:
	aM = *(*int32)(unsafe.Add(a, _consts[55]))
	if 31 < uint32(aM) {
		goto i
	}
	aN = 12717316
	aO = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	*(*int32)(unsafe.Add(a, _consts[56])) = e
	aP = 12717320
	aQ = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = aQ + 1
	goto e
E:
	*(*int32)(unsafe.Add(a, _consts[61])) = p
	F = 12716576
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	G = F
	goto F
}
func Fn3775(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, l, P, Q, R, S, T, U, V, aJ, aK, aL, aM, W, e, aN int32
	var aO, aP, j, aQ, g, X, aR, h, aS, Y, aT, Z, aU, aV, aa, v int32
	var aW, w, aX, aY, d, ab, ac, aZ, x, a0, a1, ad, ae, af, y, ag int32
	var ah, a2, n, a3, f, ai, a4, a5, o, p, a6, a7, z, a8, aj, A int32
	var B, C, ak, al, am, D, an, E, a9, F, G, ao, ba, ap, H, aq int32
	var q, r, bb, ar, bc, bd, as, I, at, J, s, be, bf, au, av, bg int32
	var i, aw, ax, ay, bh, K, az, bi, t, bj, aA, bk, bl, bm, bn, bo int32
	var bp, c, bq, br, aB, aC, aD, bs, L, aE, bt, u, bu, aF, bv, bw int32
	var k, aG, bx, by, N, O, bz, aH, bA, bB int32
	var bC, bD, bE int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aI
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch P - 8 {
	case 0:
		W = l
		goto f
	default:
		U = l
		V = P
	case 2:
		goto n
	}
o:
	if V == 0 {
		goto p
	}
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn665(m, U, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
a:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bB + 28
f:
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = aO + aP&-2
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN != aQ {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 16 <= g {
		au = g
		goto g
	}
	if 0 < g {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	if g != -1 {
		goto s
	}
	F = n
t:
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(G+(ao|ba)<<2)))
	if ap == -1 {
		goto h
	}
	H = ap + G
	aq = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aq == f {
		J = H
		goto i
	}
	q = H
	r = aq
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(bb != ao) != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ar != bc {
		goto j
	}
	m.StepsLeft = b - 1
	bd = Fn10583(m, r+16, f+16, ar)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		J = q
		goto i
	}
j:
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if as == -1 {
		goto h
	}
	I = as + G
	at = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if at != f {
		q = I
		r = at
		goto u
	}
	J = I
i:
	s = J
v:
	if s == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bf - s - 2
	i = s
e:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aw&65280 == 0 {
		t = i
		goto k
	}
	if aw&255 == 10 {
		goto w
	}
	K = i
x:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bi + 1
	t = K
k:
	bC = *(*int64)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = l0 + bj
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(aA))) = bC
	m.StepsLeft = b
	return l1 + 28
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	R = 8
	S = Q + R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if T == R {
		W = S
		goto f
	}
	U = S
	V = T
	goto o
p:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		goto q
	}
c:
	m.StepsLeft = b
	return 0
b:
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
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != l0+br {
		goto y
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bw != 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if aG == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG - 1
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if aH&65280 == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bA + 1
	goto a
g:
	av = au + e
	bg = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bg == 0 {
		goto b
	}
	i = av
	goto e
r:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g&2 != 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(X)))
		au = a2
		goto g
	}
	if g&8 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(X)+36))
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + Y
	aT = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Z = aT + 3
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aU != Y {
		goto A
	}
	aa = Z
B:
	v = aa << 4
	aW = *(*int32)(unsafe.Add(a, _consts[51]))
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(aW-w) < uint32(v) {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = w + v
	d = w
	ab = 2097928
D:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + aZ
	x = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if x&1 != 0 {
		goto E
	}
	ad = x
F:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ad
	*(*int32)(unsafe.Add(a, _consts[44])) = d
	ae = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if ae != 0 {
		goto G
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	m.StepsLeft = b
	return ah | 1
A:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+60))
	aa = aV + Z
	goto B
C:
	m.StepsLeft = b - 1
	aX = Fn3225(m, v)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	d = aX
	ab = 2360072
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, _consts[59]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+x)))
	ad = a1
	goto F
G:
	af = ae
	y = d + 56
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	ag = af - 1
	if ag != 0 {
		af = ag
		y = y + 16
		goto I
	}
	goto H
s:
	ai = -2 - g
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(a4*24) <= uint32(ai) {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = a5 + ai
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == f {
		i = o
		goto e
	}
	if p == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a6 != a7 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != a8 {
		goto d
	}
	aj = 16
	A = 0
	if z == A {
		E = A
		goto l
	}
	B = p + aj
	C = f + aj
	ak = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if al == am {
		goto K
	}
	E = al - am
l:
	if E == 0 {
		i = o
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	F = a9
	goto t
K:
	D = 1
	an = ak - D
	if an != 0 {
		B = B + D
		C = C + D
		ak = an
		goto J
	}
	E = A
	goto l
h:
	s = 0
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = ax + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+17)))
	if bh == 0 {
		t = ay
		goto k
	}
	K = ay
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB&65280 == 0 {
		u = c
		goto m
	}
	if aB&255 == 10 {
		goto L
	}
	L = c
M:
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	bt = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt + 1
	u = L
m:
	bD = *(*int64)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = l0 + bu
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(aF))) = bD
	goto a
L:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = aC + 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+17)))
	if bs == 0 {
		u = aD
		goto m
	}
	L = aD
	goto M
z:
	bE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(c))) = bE
	m.StepsLeft = b - 1
	Fn4974(m, k)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, ab, c, Q, k, A, B, ac, ad, ae, af, ag, h, C, ah int32
	var ai, aj, ak, f, al, am, an, ao, R, D, ap, aq, d, ar, as, at int32
	var au, E, F, av, G, aw, ax, v, H, ay, az, aA, w, aB, aC, aD int32
	var r, aE, S, aF, l, aG, aH, aI, aJ, aK, T, aL, aM, aN, aO, i int32
	var s, aP, aQ, aR, aS, aT, n, j, U, aU, aV, o, aW, aX, g, I int32
	var J, aY, x, V, t, aZ, K, L, W, X, p, y, a0, a1, Y, q int32
	var a2, a3, a4, a5, a6, u, a7, a8, a9, N, z, ba, bb, bc, Z, bd int32
	var be, bf, O, P int32
	var bg int64
	_ = ai
	aa = m.G0
	e = aa - 48
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + ab
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch Q - 7 {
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
	switch C - 6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if uint32(C) <= 2 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 == 0 {
		goto x
	}
	o = l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch aW - 4 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	m.StepsLeft = b - 1
	a4 = Fn3266(m, j, o, e+32, l4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	switch a4 - 4 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aP) < 2 {
		n = i
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn4533(m, s)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aS&64 != 0 {
		n = i
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aT - 1
	n = i
	goto c
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = k + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B == 7 {
		i = A
		goto i
	}
	if 2 < uint32(B) {
		h = A
		C = B
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ac == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	ad = Fn3267(m, k)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto b
	}
F:
	m.StepsLeft = b - 1
	af = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = 775
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
		n = A
		goto c
	}
a:
	m.StepsLeft = b
	return
v:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	if l1 == 0 {
		goto j
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 12715888
k:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	m.StepsLeft = b - 1
	d = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, D, 1, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if d == 12715888 {
		goto G
	}
	if d == 0 {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E != 10 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if aB != 1 {
		r = d
		goto f
	}
	bg = *(*int64)(unsafe.Add(a, uint32(w)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	m.StepsLeft = b - 1
	Fn4974(m, w)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = d
f:
	if r == c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = r
g:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = aE - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, f)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
u:
	if l1 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	ai = Fn4351(m, l1, 1, l4)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3246(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
I:
	m.StepsLeft = b - 1
	Fn3469(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto J
j:
	if l2 != 1 {
		D = l1
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ao == 1 {
		goto K
	}
	R = 0
L:
	D = l1 + R
	goto k
K:
	R = 16
	goto L
G:
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8426271, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto g
H:
	if E == 0 {
		goto l
	}
	if d == c {
		v = d
		H = E
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if G&65280 == 0 {
		v = c
		H = G
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v = c
	H = ax
m:
	if H&255 == 8 {
		r = v
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = az
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8426271, e+16)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = v
	goto f
w:
	m.StepsLeft = b - 1
	l = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	if aH != 2 {
		n = h
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	T = aK - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		n = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, l)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if l1 == 0 {
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aM != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto b
x:
	m.StepsLeft = b - 1
	U = Fn4551(m, j, 12715888)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if U != 0 {
		P = U
		goto h
	}
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
o:
	if O != 0 {
		P = O
		goto h
	}
	goto E
p:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ba&4 == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(bb) <= uint32(z) {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Z = bc + z<<4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if bd != 0 {
		P = Z
		goto h
	}
q:
	m.StepsLeft = b - 1
	be = Fn4555(m, j, z)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	O = be
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = N
	z = N
	goto p
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = a9
	goto r
e:
	m.StepsLeft = b - 1
	a7 = Fn4542(m, j, u)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	O = a7
	goto o
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	o = a3 + 8
	goto y
A:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < I {
		u = g
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I <= 47 {
		goto M
	}
N:
	x = g + 16
	V = e + 44
	t = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	K = base.B2i32(aZ == 45)
	L = int32(*(*int8)(unsafe.Add(a, uint32(x+K))))
	if base.B2i32(L == 48)&base.B2i32(2 <= uint32(J)) != 0 {
		q = t
		goto d
	}
	W = J - K
	X = 10
	if base.B2i32(X < W)|base.B2i32(W == X)&base.B2i32(51 <= L) != 0 {
		q = t
		goto d
	}
	p = L - 48
	y = K + 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	if J == y {
		goto P
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	Y = (a1 - 48) & 255
	if 9 < uint32(Y) {
		q = t
		goto d
	}
	p = p*10 + Y
	y = y + 1
	goto O
z:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	N = aX
	goto r
M:
	if I != 45 {
		u = g
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((aY-58)&255) < 246 {
		u = g
		goto e
	}
	goto N
Q:
	if q == 0 {
		u = g
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = a2
	goto p
d:
	goto Q
P:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a0 == 45 {
		goto R
	}
	if p < 0 {
		q = t
		goto d
	}
S:
	q = 1
	goto d
R:
	if p-1 < 0 {
		q = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0 - p
	goto S
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	u = a6
	goto e
}
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, g, h, i, s, G, H, I, c, J, K, d, t, u, L int32
	var e, j, v, k, l, n, o, w, N, O, P, Q, x, R, S, T int32
	var U, y, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, z, ag, ah int32
	var ai, A, p, q, r, B, aj, ak, al, am, f, an, C int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, D float64
	var aA, aB int64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	g = E | F<<4&240
	switch g - 68 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	switch g - 84 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if g != 119 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4673(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(D, base.F64_convert_i32_s(C))
	m.StepsLeft = b
	return 0
j:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = H
	D = ar
	goto e
i:
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = G
	D = aq
	goto e
k:
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ap, ao)
	m.StepsLeft = b
	return 0
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = i + h
	if base.B2i32(h < 0) == base.B2i32(s < i) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = s
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(i), base.F64_convert_i32_s(h))
	m.StepsLeft = b
	return 0
l:
	I = m.G0
	c = I - 32
	m.G0 = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 10 {
		goto m
	}
	d = l1
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if t == 10 {
		goto o
	}
	e = l2
	j = t
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	k = (v<<4 | j) & 255
	switch k - 68 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	switch k - 84 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if k != 119 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4673(m, l0, d, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	f = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = K + 8
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	e = u + 8
	j = L
	goto p
s:
	av = *(*float64)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(av, base.F64_convert_i32_s(O))
	goto b
r:
	au = *(*float64)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(au, base.F64_convert_i32_s(N))
	goto b
t:
	as = *(*float64)(unsafe.Add(a, uint32(e)))
	at = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(at, as)
	goto b
q:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	w = o + n
	if base.B2i32(n < l) == base.B2i32(w < o) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		f = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(o), base.F64_convert_i32_s(n))
	f = l
	goto c
u:
	if v != 8 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	if x == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	R = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, d, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X&254 == 4 {
		goto v
	}
	m.StepsLeft = b - 1
	Z = Fn4674(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto w
	}
x:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ab&254 == 4 {
		goto y
	}
	m.StepsLeft = b - 1
	ad = Fn4674(m, e, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != -1 {
		goto g
	}
w:
	m.StepsLeft = b - 1
	Fn4675(m, 8686492, d, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = -1
	if l0 == d {
		f = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = z
	goto c
f:
	if j&255 != 8 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	y = *(*int32)(unsafe.Add(a, uint32(U)+92))
	if y == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	V = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, d, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	if l0 == d {
		goto z
	}
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	A = ah | ai<<4&240
	switch A - 68 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	switch A - 84 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	m.StepsLeft = b - 1
	Fn4673(m, l0, c+16, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
v:
	aA = *(*int64)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA
	goto x
y:
	aB = *(*int64)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	goto g
z:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	az = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(az, base.F64_convert_i32_s(ak))
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	ay = *(*float64)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ay, base.F64_convert_i32_s(aj))
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	aw = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ax = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aw, ax)
	goto b
B:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = r + q
	if base.B2i32(q < p) == base.B2i32(B < r) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = B
		f = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(r), base.F64_convert_i32_s(q))
	f = p
	goto c
}
func Fn4891(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(uint32(b-512) < 4)|base.B2i32(uint32(b-768) < 3) != 0 {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
		d = c | 32768
		*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(d)
	} else {
	}
	return
}
func Fn5055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var t, j, D, c, n, P, ai, z, aj, Q, ak, R, u, o, E, A int32
	var S, F, al, am, an, T, ao, ap, aq, k, l, ar, as, U, V, p int32
	var at, W, au, q, e, G, X, v, H, av, I, Y, aw, ax, ay, az int32
	var aA, Z, aB, aC, aD, J, aE, aa, d, K, aF, r, i, L, f, ab int32
	var B, ac, aG, aH, aI, ad, aJ, aK, aL, ae, aM, af, aN, g, h, w int32
	var s, N, C, ag, O, aO, aP, aQ, ah, aR, aS, aT, x, y int32
	t = 0
	if base.B2i32(l0 == t)|base.B2i32(l2 == t)|(base.B2i32(l3 == t)|base.B2i32(l4 == t)) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j <= 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == D {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n == 0 {
		goto f
	}
	if l1 != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = ai
j:
	if l5 != 0 {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if R <= 0 {
		goto m
	}
	u = R
	o = 0
	E = 1
	A = t
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = u + 1
	F = *(*int32)(unsafe.Add(a, uint32(n+4+(A+z<<2*S))))
	if F <= 0 {
		k = u
		l = o
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if al < F {
		k = u
		l = o
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(n+(F-1)*S<<2)))
	if am == 4 {
		k = u
		l = o
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = an + T
	ao = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+A)))
	*(*int32)(unsafe.Add(a, uint32(l4+o<<2))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = aq
	l = o + T
d:
	if k <= E {
		goto o
	}
	if l < j {
		u = k
		o = l
		E = E + 1
		A = A + 4
		goto n
	}
o:
	if base.B2i32(k <= 0)|base.B2i32(j <= l) != 0 {
		goto a
	}
	w = k
	s = l
	N = 1
	C = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = w + 1
	O = *(*int32)(unsafe.Add(a, uint32(n+4+(C+z<<2*ag))))
	if O <= 0 {
		x = w
		y = s
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aO < O {
		x = w
		y = s
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+(O-1)*ag<<2)))
	if aP != 4 {
		x = w
		y = s
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ + ah
	aR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+C)))
	*(*int32)(unsafe.Add(a, uint32(l4+s<<2))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	x = aT
	y = s + ah
e:
	if x <= N {
		goto a
	}
	if y < j {
		w = x
		s = y
		N = N + 1
		C = C + 4
		goto p
	}
a:
	m.StepsLeft = b
	return
f:
	if l5 != 0 {
		goto q
	}
r:
	if l1 != 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if V == 0 {
		goto a
	}
	p = V
t:
	at = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if at <= 0 {
		goto u
	}
	if l1 != 0 {
		goto v
	}
	W = 44
w:
	au = *(*int32)(unsafe.Add(a, uint32(p)+28))
	q = au
	e = 0
	G = 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if X < 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if v == 0 {
		d = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if H == 0 {
		d = e
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if av&-2 == 1193046 {
		d = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if 0 <= I {
		goto y
	}
	if c == 0 {
		d = e
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(aA+X<<2)))
	if Z == 0 {
		d = e
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aB == 4 {
		d = e
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if aC == 0 {
		J = H
		goto g
	}
z:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+24))
	J = aD
g:
	*(*int32)(unsafe.Add(a, uint32(l4+e<<2))) = J
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE + aa
	d = e + aa
b:
	K = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if G < K {
		goto A
	}
B:
	if base.B2i32(K <= 0)|base.B2i32(j <= d) != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+28))
	r = aF
	i = K
	L = 1
	f = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ab < 0 {
		g = i
		h = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if B == 0 {
		g = i
		h = f
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ac == 0 {
		g = i
		h = f
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if aG&-2 == 1193046 {
		g = i
		h = f
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if 0 <= aH {
		g = i
		h = f
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(aI+ab<<2)))
	if ad == 0 {
		g = i
		h = f
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aJ != 4 {
		g = i
		h = f
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if aK != 0 {
		goto D
	}
	ae = ac
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aM + af
	*(*int32)(unsafe.Add(a, uint32(l4+f<<2))) = ae
	aN = *(*int32)(unsafe.Add(a, uint32(p)+24))
	g = aN
	h = f + af
c:
	if g <= L {
		goto a
	}
	if h < j {
		r = r + 20
		i = g
		L = L + 1
		f = h
		goto C
	}
	goto a
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if P != -1 {
		z = P
		goto j
	}
	goto a
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = 2
	ak = *(*int32)(unsafe.Add(a, uint32(n+(aj+1)*z<<(uint(Q)%32))))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.B2i32(ak == Q)
	goto l
m:
	m.StepsLeft = b
	return
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.B2i32(as == 2)
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if U == 0 {
		goto a
	}
	p = U
	goto t
u:
	m.StepsLeft = b
	return
v:
	W = 84
	goto w
y:
	if c == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Y == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+I<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y+I<<3)+4))
	if ay <= ax {
		d = e
		goto b
	}
h:
	az = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if az != 0 {
		goto z
	}
	J = H
	goto g
A:
	if d < j {
		q = q + 20
		e = d
		G = G + 1
		goto x
	}
	goto B
D:
	aL = *(*int32)(unsafe.Add(a, uint32(B)+24))
	ae = aL
	goto E
}
func Fn5258(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aV, b, X, Y, Z, w, aW, n, aX, aa, ab, ac, ad, ae, af, ag int32
	var ah, k, ai, o, x, l, e, r, y, aj, z, ak, al, aY, A, aZ int32
	var f, B, p, s, t, a0, a1, a2, am, a3, C, a4, an, a5, a6, ao int32
	var a7, ap, a8, D, h, a9, ba, aq, ar, bb, d, E, as, F, G, at int32
	var au, g, H, av, bc, aw, ax, I, ay, az, J, aA, aB, K, aC, aD int32
	var L, aE, aF, N, aG, aH, O, aI, P, aJ, i, j, bd, aK, aL, aM int32
	var q, aN, u, aO, Q, aP, aQ, be, aR, bf, R, bg, bh, bi, v, S int32
	var aS, aT, T, aU, U, V, bj, W int32
	_ = bb
	aV = m.G0
	b = aV - 16
	m.G0 = b
	X = l1 & 1
	if X != 0 {
		goto l
	}
	Y = 10464480
m:
	if l1&4 != 0 {
		w = Y
		goto g
	}
	if l1&8 != 0 {
		w = 10464608
		goto g
	}
	if X != 0 {
		goto n
	}
	Z = 10464864
o:
	w = Z
g:
	aW = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = c - 1
	n = m.T0[aW].(func(*base.Module, int32) int32)(m, 51)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if n == 0 {
		W = 0
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa == 0 {
		goto p
	}
	ab = b + 14
	ac = b + 13
	ad = b + 12
	ae = b + 11
	af = b + 10
	ag = b + 9
	ah = b + 8
	k = l0
	ai = aa
	o = n
	x = n
	l = 50
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = 0
	r = -1
	y = ai
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 <= base.I32_extend8_s(y) {
		goto s
	}
	if l1&2 != 0 {
		goto t
	}
	ak = r
u:
	al = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k+e+al))))
	e = e + al
	r = ak
	y = aY
	goto r
l:
	Y = 10464352
	goto m
n:
	Z = 10464736
	goto o
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return W
c:
	m.StepsLeft = c
	return 0
e:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bj)
	W = U
	goto d
p:
	U = n
	V = n
	goto e
v:
	U = v
	V = T
	goto e
h:
	Q = e + q
	aP = x - o
	if uint32(l-aP) < uint32(Q) {
		goto w
	}
	v = o
	S = x
	aS = l
x:
	if e != 0 {
		goto y
	}
z:
	aT = e + S
	if q != 0 {
		goto A
	}
B:
	T = aT + q
	if aO != 0 {
		U = v
		V = T
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU != 0 {
		k = u
		ai = aU
		o = v
		x = T
		l = aS
		goto q
	}
	goto v
i:
	q = aK
	aN = aM
	u = aL
	aO = 0
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	f = k + e
	B = 0
	if base.B2i32(f == B)|base.B2i32(b == B) == B {
		goto D
	}
	if b == 0 {
		goto E
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
E:
	D = -1
j:
	h = D
f:
	a9 = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(a9)
	ba = 8998
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ba)
	aq = 65533
	if h&2147483646 == 65534 {
		goto F
	}
	ar = h
G:
	bb = base.B2i32(h < 0)
	if h < 0 {
		goto H
	}
	d = ar
I:
	E = d & 65280
	if E != 0 {
		goto J
	}
	as = 0
K:
	F = d & 16711680
	if F != 0 {
		goto L
	}
	G = as
M:
	if E != 0 {
		goto N
	}
	at = d
O:
	if F != 0 {
		goto P
	}
	au = at
Q:
	if au&15790320 != 0 {
		goto R
	}
	g = G
S:
	H = int32(uint32(d)>>(uint(g)%32)) & 15
	if uint32(H) < 10 {
		goto T
	}
	av = H + 55
U:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(av)
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if h < 0 {
		goto V
	}
	aw = bc
W:
	if g == 0 {
		i = b + 7
		j = ah
		goto b
	}
	ax = g - 4
	I = int32(uint32(d)>>(uint(ax)%32)) & 15
	if uint32(I) < 10 {
		goto X
	}
	ay = I + 55
Y:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ay)
	if ax == 0 {
		i = ah
		j = ag
		goto b
	}
	az = g - 8
	J = int32(uint32(d)>>(uint(az)%32)) & 15
	if uint32(J) < 10 {
		goto Z
	}
	aA = J + 55
aa:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aA)
	if az == 0 {
		i = ag
		j = af
		goto b
	}
	aB = g - 12
	K = int32(uint32(d)>>(uint(aB)%32)) & 15
	if uint32(K) < 10 {
		goto ab
	}
	aC = K + 55
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aC)
	if aB == 0 {
		i = af
		j = ae
		goto b
	}
	aD = g - 16
	L = int32(uint32(d)>>(uint(aD)%32)) & 15
	if uint32(L) < 10 {
		goto ad
	}
	aE = L + 55
ae:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aE)
	if aD == 0 {
		i = ae
		j = ad
		goto b
	}
	aF = g - 20
	N = int32(uint32(d)>>(uint(aF)%32)) & 15
	if uint32(N) < 10 {
		goto af
	}
	aG = N + 55
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aG)
	if aF == 0 {
		i = ad
		j = ac
		goto b
	}
	aH = g - 24
	O = int32(uint32(d)>>(uint(aH)%32)) & 15
	if uint32(O) < 10 {
		goto ah
	}
	aI = O + 55
ai:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aI)
	if aH == 0 {
		i = ac
		j = ab
		goto b
	}
	P = int32(uint32(d)>>(uint(g-28)%32)) & 15
	if uint32(P) < 10 {
		goto aj
	}
	aJ = P + 55
ak:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aJ)
	i = ab
	j = b + 15
b:
	bd = 59
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bd)
	aK = i - b - 2
	aL = k + aw + e
	aM = b + 4
	goto i
k:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(A)+uint32(_consts[63]))))
	aK = aZ
	aL = k + e + 1
	aM = A + 10464993
	goto i
t:
	if r < 0 {
		goto C
	}
	A = r
	goto k
s:
	aj = y & 255
	z = int32(*(*int8)(unsafe.Add(a, uint32(w+aj))))
	if z < 0 {
		ak = z
		goto u
	}
	if aj != 0 {
		A = z
		goto k
	}
	q = 0
	aN = 8762000
	u = k + e
	aO = 1
	goto h
D:
	p = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	s = p & 255
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 <= p {
		goto al
	}
	if t < 2 {
		goto a
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -65 < a0 {
		goto a
	}
	if uint32(p) <= 4294967263 {
		goto am
	}
	if t == 2 {
		goto a
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if -65 < a2 {
		goto a
	}
	if uint32(p) <= 4294967279 {
		goto an
	}
	if uint32(t) < 4 {
		goto a
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < a5 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ao = s<<18&1835008 | a6&63<<12
	if uint32(ao-1114112) < 4293918720 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ap = 63
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	h = a7&ap | a8&ap<<6 | ao
	goto f
al:
	if t <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = s
	goto f
am:
	if uint32(p) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	h = s<<6&1984 | a1&63
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	am = s << 12 & 61440
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	C = am | a3&63<<6
	if uint32(C) < 2048 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	an = C | a4&63
	if uint32(C) < 55296 {
		D = an
		goto j
	}
	if uint32(am) < 57344 {
		goto a
	}
	D = an
	goto j
F:
	ar = aq
	goto G
H:
	d = aq
	goto I
J:
	as = 8
	goto K
L:
	G = 16
	goto M
N:
	at = E
	goto O
P:
	au = F
	goto Q
R:
	g = G | 4
	goto S
T:
	av = H | 48
	goto U
V:
	aw = 1
	goto W
X:
	ay = I | 48
	goto Y
Z:
	aA = J | 48
	goto aa
ab:
	aC = K | 48
	goto ac
ad:
	aE = L | 48
	goto ae
af:
	aG = N | 48
	goto ag
ah:
	aI = O | 48
	goto ai
aj:
	aJ = P | 48
	goto ak
w:
	aQ = 0
	if base.B2i32(l < aQ)|base.B2i32(uint32(l^2147483647) < uint32(Q)) == aQ {
		goto ao
	}
ap:
	bh = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = c - 1
	m.T0[bh].(func(*base.Module, int32))(m, o)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	W = 0
	goto d
aq:
	v = R
	S = R + aP
	aS = aR
	goto x
ao:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aR = (Q + l) << (uint(base.B2i32(be != 0)) % 32)
	bf = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = c - 1
	R = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, o, int32(int64(aR)+int64(int32(1))))
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	if R != 0 {
		goto aq
	}
	goto ap
y:
	base.MemoryCopy(m, S, k, e)
	goto z
A:
	base.MemoryCopy(m, aT, aN, q)
	goto B
}
func Fn5547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bi, bj, f, P, e, au, bk, bl, Q, bm, R, av, bn, aw, ax int32
	var ay, bo, p, bp, F, bq, br, bs, bt, bu, A, bv, bw, bx, az, by int32
	var bz, t, bA, bB, bC, bD, bE, bF, G, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, aA, bP, H, I, aB, bQ, B, g, bR, aC, aD, i, S, aE int32
	var T, aF, U, aG, aH, q, u, v, aI, V, J, aJ, j, C, W, bS int32
	var X, aK, Y, c, aL, aM, bT, Z, bU, aa, aN, r, aO, bV, bW, D int32
	var h, bX, aP, aQ, k, ab, aR, ac, aS, ad, aT, aU, s, w, x, aV int32
	var ae, K, aW, l, E, af, bY, ag, aX, ah, d, aY, aZ, bZ, L, a0 int32
	var b0, b1, b2, b3, a1, b4, N, b5, b6, b7, ai, a2, b8, b9, aj, ca int32
	var O, cb, cc, cd, ce, y, ak, al, am, a3, cf, a4, z, a5, cg, a6 int32
	var a7, a8, ch, an, ao, ap, a9, ba, bb, ci, cj, ck, aq, bc, ar, bd int32
	var be, as, bf, bg, cl, cm, cn, at, bh, co, cp, cq, cr, cs, ct, cu int32
	var cv, n, cw, cx int32
	o = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch bi - 1 {
	case 0, 8:
		goto u
	default:
		n = o
	}
d:
	m.StepsLeft = b
	return n
j:
	cw = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[cw].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch bj - 1 {
	case 0, 8:
	default:
		n = o
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		n = o
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P <= 0 {
		n = o
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e == 0 {
		n = o
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au <= 0 {
		n = o
		goto d
	}
	if l3 == 0 {
		goto v
	}
w:
	ay = 0
	bo = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	p = m.T0[bo].(func(*base.Module, int32) int32)(m, P<<2)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if p == 0 {
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	A = m.T0[bu].(func(*base.Module, int32) int32)(m, bt<<2)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if A == 0 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	az = bx << 2
	if az != 0 {
		goto z
	}
A:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	t = m.T0[bz].(func(*base.Module, int32) int32)(m, by<<2)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if t == 0 {
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	G = m.T0[bF].(func(*base.Module, int32) int32)(m, bE<<2)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if G == 0 {
		goto C
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = bO << 2
	if aA != 0 {
		goto D
	}
E:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if bP <= 0 {
		ar = ay
		goto k
	}
	H = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = H << 2
	aB = A + I
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(bQ+I)))
	g = 0
	if B == g {
		c = g
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bR != 9 {
		goto G
	}
	m.StepsLeft = b - 1
	aC = Fn5451(m, B)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		i = aC
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aD == 0 {
		c = g
		goto b
	}
	i = aD
l:
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 18 < uint32(S) {
		c = g
		goto b
	}
	aE = int32(1) << (uint(S) % 32)
	if aE&408 == 0 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if U == 0 {
		c = g
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aG == 0 {
		c = g
		goto b
	}
	aL = U
	aM = aG
I:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	Z = bT<<8 | aM
m:
	*(*int32)(unsafe.Add(a, uint32(aB))) = Z
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bU {
		goto J
	}
K:
	a6 = H + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6 < a7 {
		H = a6
		goto F
	}
	an = a7
	ao = 0
L:
	if an <= 0 {
		ar = ao
		goto k
	}
	ap = p
	a9 = 0
	ba = an
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bb != 0 {
		goto N
	}
	aq = ba
O:
	bc = a9 + 1
	if bc < aq {
		ap = ap + 4
		a9 = bc
		ba = aq
		goto M
	}
	ar = ao
k:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bd {
		goto P
	}
Q:
	co = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[co].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[cs].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	n = ar
	goto d
v:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = o
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl+Q<<2)))
	R = bk
	av = au
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if bn != bm {
		goto T
	}
	m.StepsLeft = b
	return 1
U:
	ax = Q + 1
	if ax != P {
		Q = ax
		goto R
	}
	goto w
T:
	aw = av - 1
	if aw != 0 {
		R = R + 4
		av = aw
		goto S
	}
	goto U
a:
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		n = ay
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)+132))
	br = *(*int32)(unsafe.Add(a, uint32(F)+128))
	m.StepsLeft = b - 1
	Fn5484(m, bq, 0, br, 12, F+136)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto j
z:
	base.MemoryFill(m, p, int32(0), az)
	goto A
B:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto j
C:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[bI].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[bM].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
D:
	base.MemoryFill(m, t, int32(0), aA)
	goto E
n:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	an = ch
	ao = a8
	goto L
V:
	a8 = z ^ l3
	goto n
b:
	Z = c
	goto m
G:
	i = B
	goto l
W:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aH == 0 {
		c = g
		goto b
	}
	q = aH
	u = g
	v = 2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 1 < uint32(aI-3) {
		j = u
		C = v
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if V == 0 {
		j = u
		C = v
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if J == 0 {
		j = u
		C = v
		goto f
	}
	if v == 1 {
		goto X
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if aJ != 0 {
		goto Y
	}
	j = J
	C = 1
f:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W == 0 {
		goto p
	}
	switch aI - 5 {
	case 0, 9:
		goto p
	default:
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bS != 17 {
		q = W
		u = j
		v = C
		goto o
	}
p:
	if q == i {
		c = j
		goto b
	}
	X = q
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if aK != 0 {
		q = aK
		u = j
		v = C
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if Y == 0 {
		c = j
		goto b
	}
	if Y != i {
		X = Y
		goto Z
	}
	c = j
	goto b
H:
	if aE&6 != 0 {
		goto W
	}
	if S != 18 {
		c = g
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if T == 0 {
		c = g
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aF == 0 {
		c = g
		goto b
	}
	aL = T
	aM = aF
	goto I
Y:
	c = aJ<<8 | J
	goto b
X:
	Z = J<<8 + u
	goto m
J:
	aa = I + p
	aN = 0
	r = aN
	aO = aN
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto ab
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(bW+r)))
	h = 0
	if D == h {
		d = h
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bX != 9 {
		goto ac
	}
	m.StepsLeft = b - 1
	aP = Fn5451(m, D)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		k = aP
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aQ == 0 {
		d = h
		goto c
	}
	k = aQ
q:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 18 < uint32(ab) {
		d = h
		goto c
	}
	aR = int32(1) << (uint(ab) % 32)
	if aR&408 == 0 {
		goto ad
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if ad == 0 {
		d = h
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aT == 0 {
		d = h
		goto c
	}
	aY = ad
	aZ = aT
ae:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	L = bZ<<8 | aZ
r:
	*(*int32)(unsafe.Add(a, uint32(r+G))) = L
	a0 = L
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if a0 != b0 {
		goto ag
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b1 != 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+I)))
	m.StepsLeft = b - 1
	a1 = Fn5441(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1
	if a1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+132))
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+128))
	m.StepsLeft = b - 1
	Fn5484(m, b5, 0, b6, 12, N+136)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
g:
	ai = r + t
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a2 != 0 {
		y = a2
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+r)))
	m.StepsLeft = b - 1
	aj = Fn5441(m, b9)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		y = aj
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto ah
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)+132))
	cc = *(*int32)(unsafe.Add(a, uint32(O)+128))
	m.StepsLeft = b - 1
	Fn5484(m, cb, 0, cc, 12, O+136)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	y = ce
h:
	ak = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ak == y {
		goto ai
	}
	if ak == 0 {
		goto aj
	}
	if y == 0 {
		goto ak
	}
	al = ak
	am = y
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a3 != cf {
		goto am
	}
	a4 = 1
	if a3 != 0 {
		al = al + a4
		am = am + a4
		goto al
	}
	z = 1
e:
	if z != l3 {
		goto V
	}
an:
	a5 = aO + 1
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 < cg {
		r = r + 4
		aO = a5
		goto aa
	}
	goto K
ab:
	bV = *(*int32)(unsafe.Add(a, uint32(r+G)))
	a0 = bV
	goto af
c:
	L = d
	goto r
ac:
	k = D
	goto q
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aU == 0 {
		d = h
		goto c
	}
	s = aU
	w = h
	x = 2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 1 < uint32(aV-3) {
		l = w
		E = x
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if ae == 0 {
		l = w
		E = x
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if K == 0 {
		l = w
		E = x
		goto i
	}
	if x == 1 {
		goto ap
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if aW != 0 {
		goto aq
	}
	l = K
	E = 1
i:
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if af == 0 {
		goto t
	}
	switch aV - 5 {
	case 0, 9:
		goto t
	default:
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bY != 17 {
		s = af
		w = l
		x = E
		goto s
	}
t:
	if s == k {
		d = l
		goto c
	}
	ag = s
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if aX != 0 {
		s = aX
		w = l
		x = E
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if ah == 0 {
		d = l
		goto c
	}
	if ah != k {
		ag = ah
		goto ar
	}
	d = l
	goto c
ad:
	if aR&6 != 0 {
		goto ao
	}
	if ab != 18 {
		d = h
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ac == 0 {
		d = h
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aS == 0 {
		d = h
		goto c
	}
	aY = ac
	aZ = aS
	goto ae
aq:
	d = aW<<8 | K
	goto c
ap:
	L = K<<8 + w
	goto r
ag:
	if l3 == 0 {
		goto an
	}
	a8 = 1
	goto n
ah:
	y = 0
	goto h
ai:
	z = 1
	goto e
aj:
	z = 0
	goto e
ak:
	z = 0
	goto e
am:
	z = 0
	goto e
N:
	ci = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[ci].(func(*base.Module, int32))(m, bb)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = ck
	goto O
P:
	be = bd
	as = t
	bf = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if bg != 0 {
		goto at
	}
	at = be
au:
	bh = bf + 1
	if bh < at {
		be = at
		as = as + 4
		bf = bh
		goto as
	}
	goto Q
at:
	cl = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[cl].(func(*base.Module, int32))(m, bg)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	at = cn
	goto au
}
func Fn6030(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var aj, e, ak, al, f, am, d, n, q, an, ao, D, ap, aq, ar, as int32
	var at, au, E, av, aw, ax, ay, az, aA, aB, aC, aD, F, aE, aF, G int32
	var aG, H, aH, aI, r, I, J, s, h, K, L, t, u, v, aJ, N int32
	var O, w, P, Q, aK, o, R, S, T, U, i, x, V, W, p, j int32
	var X, Y, aL, aM, aN, Z, aO, aP, aa, aQ, y, ab, aR, aS, aT, aU int32
	var ac, aV, aW, aX, g, ad, a, ae, af, ag, ah, z, aY, aZ, ai, a0 int32
	var a1, a2, A, B, C, k, l, a3 int32
	aj = m.G0
	e = aj - 240
	m.G0 = e
	m.StepsLeft = c - 1
	ak = Fn6020(m, l0)
	b = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	am = *(*int32)(unsafe.Add(b, uint32(f)+20))
	d = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if am-d < 4 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	q = *(*int32)(unsafe.Add(b, uint32(f)+52))
	if q&1 != 0 {
		goto k
	}
	switch n - 239 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto b
	case 15:
		goto m
	case 16:
		goto n
	default:
	}
	switch n - 60 {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto b
	case 16:
		goto p
	default:
	}
	if n != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if D|ap == 0 {
		goto q
	}
	if D != 60 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if at != 63 {
		goto b
	}
	k = 6
	l = 3
e:
	*(*int32)(unsafe.Add(b, uint32(f)+52)) = k | q
	m.StepsLeft = c - 1
	Fn6026(m, l0, l)
	b = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
b:
	m.G0 = e + 240
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
k:
	if n != 239 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if an != 187 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if ao != 191 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = d + 3
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = d + B
	k = A
	l = C
	goto e
l:
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if a1 != 187 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if a2 != 191 {
		goto b
	}
	A = 2
	B = 3
	C = 1
	goto f
m:
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if a0 != 255 {
		goto b
	}
	A = 6
	B = 2
	C = 3
	goto f
n:
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if aZ != 254 {
		goto b
	}
	ai = 2
	A = 4
	B = ai
	C = ai
	goto f
p:
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if ay != 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if az != 111 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if aA != 167 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if aB != 148 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(f)+52)) = q | 8
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+516))
	m.StepsLeft = c - 1
	F = Fn5239(m, 8667333, 1, aC, aD, e+28)
	b = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	if F != 0 {
		g = F
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = 199
	aF = *(*int32)(unsafe.Add(b, uint32(f)+20))
	G = *(*int32)(unsafe.Add(b, uint32(f)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = aF - G
	aG = *(*int32)(unsafe.Add(b, uint32(e)+28))
	H = e + 32
	m.StepsLeft = c - 1
	aH = Fn5242(m, aG, H, e+20, G, e+24, 0)
	b = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if aH < 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+20))
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(H+r))) = uint8(I)
	if r <= I {
		goto d
	}
	J = r
	s = 0
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = e + 32 + s
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if K != 101 {
		goto s
	}
	L = 8529183
	if base.B2i32(h == L)|0 != 0 {
		goto h
	}
	if h == 0 {
		goto t
	}
	t = h
	u = L
	v = 7
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	O = aJ - N
	if O != 0 {
		P = O
		goto v
	}
	if v == 0 {
		goto h
	}
	w = 1
	if N != 0 {
		t = t + w
		u = u + w
		v = v - w
		goto u
	}
h:
	P = 0
v:
	Q = P
w:
	if Q != 0 {
		goto x
	}
	o = h + 9
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = 1
	S = int32(*(*uint8)(unsafe.Add(b, uint32(o-R))))
	T = S - 9
	U = 0
	if base.B2i32(23 < uint32(T))|base.B2i32(R<<(uint(T)%32)&8388627 == U) == U {
		goto z
	}
	if S != 61 {
		goto d
	}
	i = o
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	V = x - 9
	W = 0
	if base.B2i32(23 < uint32(V))|base.B2i32(int32(1)<<(uint(V)%32)&8388627 == W) == W {
		goto B
	}
	switch x - 34 {
	case 0, 5:
		goto C
	default:
	}
d:
	aR = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = c - 1
	Fn5245(m, aR)
	b = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+516))
	m.StepsLeft = c - 1
	ac = Fn5239(m, 8667333, 1, aT, aU, e+28)
	b = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if ac != 0 {
		g = ac
		goto g
	}
D:
	aW = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = c - 1
	Fn6028(m, l0, aW)
	b = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	goto b
o:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if au != 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	av = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if E|av == 0 {
		goto E
	}
	if E != 63 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if ax != 0 {
		goto b
	}
	k = 4
	l = 2
	goto e
q:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if aq != 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if ar != 60 {
		goto b
	}
	k = 8
	l = 5
	goto e
E:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if aw != 0 {
		goto b
	}
	k = 8
	l = 4
	goto e
g:
	switch g - 1 {
	case 0:
		goto F
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		ad = 8536861
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8:
		goto M
	case 17:
		goto N
	case 18:
		goto O
	case 19:
		goto P
	case 20:
		goto Q
	case 22:
		goto R
	case 23:
		goto S
	case 24:
		goto T
	case 31:
		goto U
	case 32:
		goto V
	case 33:
		goto W
	case 35, 36:
		goto X
	case 37:
		goto Y
	case 38:
		goto Z
	case 42:
		goto aa
	case 43:
		goto ab
	case 45:
		goto ac
	case 47:
		goto ad
	case 48:
		goto ae
	case 49:
		goto af
	case 50:
		goto ag
	case 51:
		goto ah
	case 53:
		goto ai
	case 54:
		goto aj
	case 55:
		goto ak
	case 56:
		goto al
	case 58:
		goto am
	case 59:
		goto an
	case 60:
		goto ao
	case 61:
		goto ap
	case 63:
		goto aq
	case 66:
		goto ar
	case 68:
		goto as
	case 69:
		goto at
	case 70:
		goto au
	case 72:
		goto av
	case 73:
		goto aw
	case 74:
		goto ax
	case 77:
		goto ay
	case 78:
		goto az
	case 79:
		goto aA
	case 80:
		goto aB
	case 81:
		goto aC
	case 82:
		goto aD
	case 83:
		goto aE
	case 84:
		goto aF
	case 85:
		goto aG
	case 87:
		goto aH
	case 88:
		goto aI
	case 91:
		goto aJ
	case 94:
		goto aK
	case 95:
		goto aL
	case 109:
		goto aM
	case 113:
		goto aN
	case 114:
		goto i
	case 115:
		goto aO
	case 116:
		goto aP
	case 117:
		goto aQ
	default:
	}
	switch g - 1500 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	case 4:
		goto aV
	case 5:
		goto aW
	case 6:
		goto aX
	case 7:
		goto aY
	case 8:
		goto aZ
	case 9:
		goto a0
	case 10:
		goto a1
	case 11:
		goto a2
	case 12:
		goto a3
	case 13:
		goto a4
	case 14:
		goto a5
	case 15:
		goto i
	case 16:
		goto a6
	case 17:
		goto a7
	case 18:
		goto a8
	case 19:
		goto a9
	case 20:
		goto ba
	case 21:
		goto bb
	case 22:
		goto bc
	case 23:
		goto bd
	case 24:
		goto be
	case 25:
		goto bf
	case 26:
		goto bg
	case 27:
		goto bh
	case 28:
		goto bi
	case 29:
		goto bj
	case 30:
		goto bk
	case 31:
		goto bl
	case 32:
		goto bm
	case 33:
		goto bn
	case 34:
		goto bo
	case 35:
		goto bp
	case 36:
		goto bq
	case 37:
		goto br
	case 38:
		goto bs
	case 39:
		goto bt
	case 40:
		goto bu
	case 41:
		goto bv
	case 42:
		goto bw
	case 43:
		goto bx
	case 44:
		goto by
	case 45:
		goto bz
	case 46:
		goto bA
	case 47:
		goto bB
	case 48:
		goto bC
	case 49:
		goto bD
	case 50:
		goto bE
	case 51:
		goto bF
	case 52:
		goto bG
	case 53:
		goto bH
	case 54:
		goto bI
	case 55:
		goto bJ
	case 56:
		goto bK
	case 57:
		goto bL
	default:
	}
G:
	ad = 8561202
J:
	a = ad
a:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 8746919
	*(*int32)(unsafe.Add(b, uint32(e))) = a
	if ae != 0 {
		goto bM
	}
	af = 1
bN:
	if g == 32 {
		goto bO
	}
	ag = 3
bP:
	if ae != 0 {
		goto bQ
	}
	ah = 3
bR:
	z = 0
	m.StepsLeft = c - 1
	Fn6015(m, l0, af, g, ah, 8746919, z, z, z, 8735623, e)
	b = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	goto b
j:
	ab = s + 1
	if ab < y {
		J = y
		s = ab
		goto r
	}
	goto d
s:
	if K == 62 {
		goto d
	}
	y = J
	goto j
t:
	Q = -1
	goto w
x:
	aK = *(*int32)(unsafe.Add(b, uint32(e)+20))
	y = aK
	goto j
z:
	o = o + 1
	goto y
B:
	i = i + 1
	goto A
C:
	p = i + 1
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	X = 255
	Y = 0
	if base.B2i32(base.B2i32(uint32((j-48)&X) < 10)|base.B2i32(uint32((j&-33-65)&X) < 26)|base.B2i32(uint32(j-45) < 2) == Y)&base.B2i32(j != 95) == Y {
		goto bT
	}
	if j != x {
		goto d
	}
	aL = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = c - 1
	Fn5245(m, aM)
	b = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	Z = 1
	aO = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+516))
	m.StepsLeft = c - 1
	aa = Fn5239(m, i+Z, Z, aO, aP, e+28)
	b = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	if aa == 0 {
		goto D
	}
	g = aa
	goto g
bT:
	p = p + 1
	goto bS
bL:
	a = 8509094
	goto a
bK:
	a = 8395357
	goto a
bJ:
	a = 8541695
	goto a
bI:
	a = 8541710
	goto a
bH:
	a = 8513568
	goto a
bG:
	a = 8587074
	goto a
bF:
	a = 8582616
	goto a
bE:
	a = 8423195
	goto a
bD:
	a = 8466188
	goto a
bC:
	a = 8510071
	goto a
bB:
	a = 8404284
	goto a
bA:
	a = 8466202
	goto a
bz:
	a = 8466161
	goto a
by:
	a = 8465729
	goto a
bx:
	a = 8390632
	goto a
bw:
	a = 8514525
	goto a
bv:
	a = 8404418
	goto a
bu:
	a = 8435876
	goto a
bt:
	a = 8514844
	goto a
bs:
	a = 8506699
	goto a
br:
	a = 8560064
	goto a
bq:
	a = 8549817
	goto a
bp:
	a = 8578995
	goto a
bo:
	a = 8435398
	goto a
bn:
	a = 8491011
	goto a
bm:
	a = 8580056
	goto a
bl:
	a = 8389756
	goto a
bk:
	a = 8392452
	goto a
bj:
	a = 8581155
	goto a
bi:
	a = 8568055
	goto a
bh:
	a = 8569219
	goto a
bg:
	a = 8558029
	goto a
bf:
	a = 8465648
	goto a
be:
	a = 8392282
	goto a
bd:
	a = 8568079
	goto a
bc:
	a = 8506626
	goto a
bb:
	a = 8523187
	goto a
ba:
	a = 8518534
	goto a
a9:
	a = 8444569
	goto a
a8:
	a = 8450232
	goto a
a7:
	a = 8392578
	goto a
a6:
	a = 8465629
	goto a
a5:
	a = 8510521
	goto a
a4:
	a = 8435376
	goto a
a3:
	a = 8560187
	goto a
a2:
	a = 8435474
	goto a
a1:
	a = 8431040
	goto a
a0:
	a = 8465987
	goto a
aZ:
	a = 8596379
	goto a
aY:
	a = 8448591
	goto a
aX:
	a = 8593569
	goto a
aW:
	a = 8391779
	goto a
aV:
	a = 8561251
	goto a
aU:
	a = 8462345
	goto a
aT:
	a = 8557857
	goto a
aS:
	a = 8594437
	goto a
aR:
	a = 8466413
	goto a
M:
	a = 8470357
	goto a
U:
	a = 8529055
	goto a
aP:
	a = 8390663
	goto a
aO:
	a = 8451822
	goto a
i:
	a = 8415225
	goto a
aN:
	a = 8596455
	goto a
aB:
	a = 8528733
	goto a
aM:
	a = 8523205
	goto a
aL:
	a = 8494748
	goto a
aG:
	a = 8514176
	goto a
aF:
	a = 8596998
	goto a
I:
	a = 8415494
	goto a
H:
	a = 8389776
	goto a
ay:
	a = 8704950
	goto a
az:
	a = 8553600
	goto a
V:
	a = 8718239
	goto a
W:
	a = 8707803
	goto a
ax:
	a = 8707440
	goto a
aw:
	a = 8572085
	goto a
ao:
	a = 8582693
	goto a
R:
	a = 8707457
	goto a
aC:
	a = 8550141
	goto a
al:
	a = 8582332
	goto a
ak:
	a = 8589205
	goto a
am:
	a = 8588367
	goto a
aK:
	a = 8581964
	goto a
an:
	a = 8422340
	goto a
aQ:
	a = 8422480
	goto a
aD:
	a = 8582257
	goto a
av:
	a = 8707427
	goto a
Q:
	a = 8422419
	goto a
aj:
	a = 8582411
	goto a
ai:
	a = 8582449
	goto a
as:
	a = 8582294
	goto a
ah:
	a = 8582371
	goto a
ag:
	a = 8491178
	goto a
ar:
	a = 8491138
	goto a
af:
	a = 8491096
	goto a
aJ:
	a = 8577371
	goto a
aE:
	a = 8589123
	goto a
ae:
	a = 8491580
	goto a
ad:
	a = 8544582
	goto a
aq:
	a = 8553812
	goto a
ac:
	a = 8553188
	goto a
aA:
	a = 8690984
	goto a
au:
	a = 8524269
	goto a
at:
	a = 8524420
	goto a
ap:
	a = 8412874
	goto a
ab:
	a = 8582514
	goto a
aa:
	a = 8582484
	goto a
Y:
	a = 8447071
	goto a
Z:
	a = 8582590
	goto a
aH:
	a = 8422377
	goto a
X:
	a = 8582561
	goto a
aI:
	a = 8478844
	goto a
T:
	a = 8707482
	goto a
S:
	a = 8553465
	goto a
P:
	a = 8522376
	goto a
O:
	a = 8522346
	goto a
N:
	a = 8415439
	goto a
F:
	a = 8466106
	goto a
L:
	a = 8537388
	goto a
K:
	a = 8536896
	goto a
bM:
	af = 5
	goto bN
bO:
	ag = 2
	goto bP
bQ:
	ah = ag
	goto bR
}
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, O, P, Q, R, S, T, g, h, U, t, V, u, i, j int32
	var W, v, X, w, Y, Z, d, x, aa, ab, y, ac, ad, z, ae, af int32
	var A, ag, ah, B, ai, l, aj, ak, p, al, am, q, an, ao, C, ap int32
	var aq, ar, as, D, at, au, av, n, aw, E, ax, e, ay, f, az, F int32
	var aA, G, aB, H, aC, I, aD, J, aE, aF, K, aG, k, aH, aI, aJ int32
	var aK, aL, r, aM, aN, aO, aP, aQ, aR, aS, aT, L, aU, aV, o, aW int32
	var aX, aY, aZ, s int32
	_ = aI
	N = m.G0
	c = N - 128
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[66]))
	if O != 3024 {
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if P&1 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[69]))
	if Q == 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	u = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u
	if l0 != 0 {
		goto l
	}
	w = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = w
	m.StepsLeft = b - 1
	Y = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Y
	d = c + 96
	x = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if x == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn726(m, d, 8393018, 9, x)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	if y == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn726(m, d, 8554183, 10, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+224))
	if z == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn726(m, d, 8637308, 9, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
s:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+228))
	if A == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn726(m, d, 8506750, 12, A)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
u:
	B = *(*int32)(unsafe.Add(a, _consts[69]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if ai&4 == 0 {
		q = B
		goto g
	}
	m.StepsLeft = b - 1
	l = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[69]))
	base.MemoryCopy(m, l, ak, int32(156))
	p = *(*int32)(unsafe.Add(a, uint32(l)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if al&64 != 0 {
		q = l
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	q = l
g:
	an = *(*int32)(unsafe.Add(a, _consts[70]))
	ao = *(*int32)(unsafe.Add(a, _consts[71]))
	C = 0
	m.StepsLeft = b - 1
	Fn3205(m, q, an, ao, c+112, 3, c - -64, C, C)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch aq {
	case 0:
		goto v
	case 1:
		goto b
	default:
	case 6:
		goto w
	case 9:
		goto x
	}
	m.StepsLeft = b - 1
	aM = Fn4667(m, c+112)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto b
	}
w:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	aP = Fn6039(m, l2, aO+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = aP
c:
	m.StepsLeft = b - 1
	Fn4647(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+80)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+112)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	s = o
h:
	m.G0 = c + 128
	m.StepsLeft = b
	return s
b:
	if l1 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn6165(m, l2, 8759153, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = 0
	goto c
f:
	aR = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = aS
	goto h
i:
	R = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		s = S
		goto h
	}
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	g = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	t = h + 16
	if g != 0 {
		goto z
	}
A:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	u = 262
	goto k
z:
	base.MemoryCopy(m, t, l1, g)
	goto A
l:
	m.StepsLeft = b - 1
	i = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	v = j + 16
	if i != 0 {
		goto B
	}
C:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(i+v))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j
	w = 262
	goto m
B:
	base.MemoryCopy(m, v, l0, i)
	goto C
n:
	m.StepsLeft = b - 1
	Fn722(m, d, 8393018, 9)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn722(m, d, 8554183, 10)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn722(m, d, 8637308, 9)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn722(m, d, 8506750, 12)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
x:
	au = *(*int32)(unsafe.Add(a, _consts[72]))
	av = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	n = Fn86(m, c+112, 0, au, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if n == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aG + 1
	m.StepsLeft = b - 1
	k = Fn5264(m, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if k == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 3029
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 3028
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	m.StepsLeft = b - 1
	aK = Fn6036(m, k, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	r = aK
F:
	if r != 0 {
		o = r
		goto c
	}
	goto b
v:
	ar = *(*int32)(unsafe.Add(a, _consts[69]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	D = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as + D
	m.StepsLeft = b - 1
	Fn6165(m, l2, 8591903, c+D)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
D:
	E = c + 48
	m.StepsLeft = b - 1
	Fn770(m, 12718412, E)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn766(m, E, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	F = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + F
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f + F
	m.StepsLeft = b - 1
	Fn4472(m, 8508091, c+32)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G&64 != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	H = aB - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto d
	}
	if G&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I&64 != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aD - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto e
	}
	if I&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn4647(m, c+48)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
H:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
E:
	m.StepsLeft = b - 1
	aI = Fn6168(m, n)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = 0
	goto F
y:
	L = 0
	m.StepsLeft = b - 1
	Fn6165(m, l2, 8738646, L)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	o = L
	goto c
}
func Fn6337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, x, t, O, P, k, u, v, b, as, at, au, av, aw, Q, ax int32
	var ay, az, y, R, aA, aB, aC, aD, aE, aF, aG, aH, aI, z, d, g int32
	var h, A, l, aJ, aK, aL, aM, S, aN, aO, aP, aQ, aR, T, aS, aT int32
	var aU, aV, U, B, f, aW, V, W, X, aX, i, C, Y, aY, w, D int32
	var E, Z, aa, ab, ac, ad, aZ, a0, a1, a2, a3, a4, a5, e, n, F int32
	var q, G, r, ae, s, a6, o, af, a7, ag, a8, ah, ai, aj, ak, al int32
	var a9, ba, bb, bc, j, p, H, I, bd, be, J, bf, bg, bh, am, an int32
	var bi int32
	var bj, K, ao, L, ap, bk, aq, bl, ar, bm int64
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = l1
	t = l2
	O = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = 2147483647
	if uint32(P) <= uint32(t) {
		goto r
	}
	k = t
s:
	u = 0
	v = -1
	b = *(*int32)(unsafe.Add(a, uint32(N)))
	if b == u {
		j = v
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if as != 7247 {
		j = v
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch at + 5 {
	case 0, 5:
		goto g
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av == 0 {
		j = v
		goto b
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw != 0 {
		goto t
	}
u:
	if k < 0 {
		goto v
	}
	if k == 0 {
		o = u
		goto d
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if base.B2i32(bj == 0) == 0 {
		goto h
	}
w:
	d = k
	g = x
	h = u
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A != 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO != 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP != 2 {
		s = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aQ != 0 {
		s = h
		goto e
	}
	m.StepsLeft = c - 1
	Fn6326(m, b, -5, 8555747)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	s = h
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == 0 {
		o = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	o = s
d:
	if o != 0 {
		j = o
		goto b
	}
	af = -1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch a7 + 5 {
	case 0, 5:
		goto z
	default:
		j = af
	}
b:
	p = j
j:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(N)))
	if I == H {
		J = H
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bd != 7247 {
		J = H
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)+76))
	J = be
k:
	if J != 0 {
		goto A
	}
B:
	if p < 0 {
		goto C
	}
	am = p + O
	an = t - k
	if an != 0 {
		goto D
	}
l:
	m.StepsLeft = c
	return am
r:
	k = P
	goto s
t:
	Q = 0
	m.StepsLeft = c - 1
	Fn6326(m, b, Q, Q)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto u
	}
a:
	m.StepsLeft = c
	return 0
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch ay + 5 {
	case 0, 5:
	default:
		j = v
		goto b
	}
	m.StepsLeft = c - 1
	Fn6326(m, b, -2, 8412527)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = -1
	goto j
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC != 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD != 2 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn6326(m, b, -5, 8555747)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	z = 0
o:
	if z == -1 {
		o = u
		goto d
	}
	goto w
F:
	z = 0
	goto o
p:
	if ar != 0 {
		goto h
	}
	goto F
E:
	K = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ao = base.I64_extend_i32_u(y)
	if K < ao {
		goto G
	}
	L = ao
H:
	R = base.I32_wrap_i64(L)
	*(*int32)(unsafe.Add(a, uint32(b))) = y - R
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + R
	ap = L & 4294967295
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap + bk
	aq = K - ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = aq
	goto p
G:
	L = K
	goto H
m:
	m.StepsLeft = c - 1
	aG = Fn6331(m, b)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != -1 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aI == 0 {
		z = -1
		goto o
	}
I:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ar = bl
	goto p
J:
	if q == 0 {
		o = r
		goto d
	}
	s = r
	goto e
f:
	if F != 0 {
		goto K
	}
	ae = q
L:
	if ae != 0 {
		d = q
		g = G
		h = r
		goto x
	}
	goto J
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm + base.I64_extend_i32_u(e)
	F = n
	q = d - e
	G = e + g
	r = e + h
	goto f
y:
	if uint32(A) < uint32(d) {
		goto M
	}
	l = d
N:
	if l != 0 {
		goto O
	}
P:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK + l
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL - l
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM != 0 {
		goto Q
	}
	S = 0
R:
	e = l
	n = S
	goto c
M:
	l = A
	goto N
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, g, aJ, l)
	goto P
Q:
	S = -1
	goto R
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T != 0 {
		goto S
	}
T:
	m.StepsLeft = c - 1
	aT = Fn6331(m, b)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != -1 {
		F = 0
		q = d
		G = g
		r = h
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if aV != 0 {
		goto U
	}
	U = -1
V:
	F = U
	q = d
	G = g
	r = h
	goto f
W:
	if T == 1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	m.StepsLeft = c - 1
	a3 = Fn6332(m, b)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = a5
	n = a3
	goto c
S:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aS<<1) <= uint32(d) {
		goto W
	}
	goto T
U:
	U = 0
	goto V
X:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	f = B
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = 1073741824
	W = d - f
	if uint32(V) <= uint32(W) {
		goto Z
	}
	X = W
aa:
	aX = m.G0
	i = aX - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f + g
	m.StepsLeft = c - 1
	C = Fn10429(m, aW, i+8, 1, i+4)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto ab
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = aY
ac:
	m.G0 = i + 16
	if w <= 0 {
		goto ad
	}
	D = f + w
	if uint32(D) < uint32(d) {
		f = D
		goto Y
	}
	e = D
	n = 0
	goto c
ad:
	if w < 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	e = f
	n = 0
	goto c
Z:
	X = V
	goto aa
ab:
	if C == 76 {
		goto af
	}
	Y = C
ag:
	*(*int32)(unsafe.Add(a, _consts[30])) = Y
	w = -1
	goto ac
af:
	Y = 8
	goto ag
ae:
	E = *(*int32)(unsafe.Add(a, _consts[30]))
	if E != 6 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	if f != 0 {
		e = f
		n = 0
		goto c
	}
ah:
	Z = -1
	aa = *(*int32)(unsafe.Add(a, _consts[42]))
	if aa == 0 {
		goto ai
	}
	ac = aa
aj:
	if uint32(E) <= 76 {
		goto ak
	}
	ad = 0
al:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[74]))))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	m.StepsLeft = c - 1
	a1 = Fn10499(m, aZ+11740984, a0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6326(m, b, Z, a1)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = f
	n = Z
	goto c
ai:
	ab = 29503808
	*(*int32)(unsafe.Add(a, _consts[42])) = ab
	ac = ab
	goto aj
ak:
	ad = E
	goto al
K:
	ae = 0
	goto L
z:
	ag = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a8 == ag {
		p = ag
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, _consts[30]))
	ai = *(*int32)(unsafe.Add(a, _consts[42]))
	if ai == 0 {
		goto am
	}
	ak = ai
an:
	if uint32(ah) <= 76 {
		goto ao
	}
	al = 0
ap:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[74]))))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	m.StepsLeft = c - 1
	bb = Fn10499(m, a9+11740984, ba)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6326(m, b, -1, bb)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	j = af
	goto b
am:
	aj = 29503808
	*(*int32)(unsafe.Add(a, _consts[42])) = aj
	ak = aj
	goto an
ao:
	al = ah
	goto ap
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	bg = bf | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(bg)
	goto B
C:
	m.StepsLeft = c - 1
	Fn6336(m, l0, k, 8602618)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = c
	return p
D:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bi&8 == 0 {
		x = x + p
		t = an
		O = am
		goto q
	}
	goto l
	goto l
}
func Fn6430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ay, bD, c, bE, H, bF, I, az, J, aA, aB, f, bG, bH, aC, bI int32
	var K, bJ, L, aD, N, O, e, aE, q, aF, bK, aG, aH, r, i, P int32
	var aI, s, Q, R, S, T, U, V, W, X, aJ, bL, bM, aK, bN, t int32
	var n, Y, Z, aa, aL, aM, aN, aO, bO, aP, u, ab, aQ, aR, bP, ac int32
	var v, bQ, aS, aT, aU, aV, o, bR, aW, aX, w, j, ad, aY, x, ae int32
	var af, ag, ah, ai, aj, ak, al, aZ, bS, bT, a0, k, y, a1, bU, am int32
	var an, ao, bV, a2, z, A, l, ap, a3, B, bW, p, aq, a4, a5, C int32
	var D, a6, bX, bY, ar, a7, a8, a9, as, ba, bb, bZ, b0, h, b1, bc int32
	var bd, b2, at, be, E, bf, bg, bh, bi, au, F, av, bj, bk, bl, bm int32
	var bn, bo, bp, bq, b3, aw, G, br, bs, b4, b5, bt, b6, b7, d, b8 int32
	var ax, b9, bu, bv, bw, ca, cb, bx, cc, cd, ce, cf, by, bz, cg, bA int32
	var bB, bC, ch, ci, cj, g int32
	_ = b1
	ay = 0
	bD = m.G0
	c = bD - 16
	m.G0 = c
	if l1 == ay {
		goto h
	}
	if l1 < 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	az = I * l1
	if uint32(I) < uint32(l3) {
		goto j
	}
	J = I
k:
	if uint32(az) < uint32(J) {
		goto l
	}
	aA = J
m:
	aB = aA
	f = l1
n:
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	bH = Fn6408(m, l0, bG)
	b = m.M
	a = m.StepsLeft
	if bH != 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	aD = base.I32_div_u_s(int32(-1), f)
	if uint32(aD) < uint32(L) {
		goto p
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(aD) < uint32(N) {
		goto q
	}
	O = L * f
	e = N * f
	if uint32(e^-1) < uint32(O) {
		goto r
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = N + L
	aF = aE + q - 1
	bK = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if 4 < uint32(q) {
		goto c
	}
	aG = O + e
	if 9 <= uint32(aG) {
		goto c
	}
	aH = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aH
	r = aF
	i = q
	P = aH
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = f
	n = bN
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t&1 != 0 {
		goto v
	}
	t = int32(uint32(t) >> 1)
	n = n * n
	goto u
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
h:
	m.StepsLeft = a - 1
	Fn6401(m, l2)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE == 0 {
		H = *(*int32)(unsafe.Add(b, _consts[75]))
		bF = *(*int32)(unsafe.Add(b, uint32(H)+12))
		*(*int32)(unsafe.Add(b, uint32(H)+12)) = bF + 1
		*(*int32)(unsafe.Add(b, uint32(l2))) = H
		g = ay
		goto a
	}
b:
	m.StepsLeft = a
	return 0
i:
	aB = l3
	f = 0 - l1
	goto n
j:
	J = l3
	goto k
l:
	aA = az
	goto m
o:
	aC = 0
	if l1 < aC {
		goto w
	}
	m.StepsLeft = a - 1
	Fn6401(m, l2)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(b, _consts[76]))
	bJ = *(*int32)(unsafe.Add(b, uint32(K)+12))
	*(*int32)(unsafe.Add(b, uint32(K)+12)) = bJ + 1
	*(*int32)(unsafe.Add(b, uint32(l2))) = K
	g = aC
	goto a
w:
	g = 4
	goto a
p:
	g = 1
	goto a
q:
	g = 2
	goto a
r:
	g = 3
	goto a
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	b8 = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ax = b8
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if b9 != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(bu) < 2 {
		goto e
	}
	bv = 1
	*(*int32)(unsafe.Add(b, uint32(d))) = bu - bv
	bw = ax + bv
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bw
	ax = bw
	goto x
c:
	ac = aE
	v = q
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bQ == 0 {
		goto z
	}
	aT = v + 3
	aU = int32(uint32(aT) >> 2)
	aV = aU * f
	m.StepsLeft = a - 1
	o = Fn4981(m, aV, 12, 0)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	aW = aV << 2
	aX = o + aW
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aX
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aX + aW
	w = aF
	j = v
	ad = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto B
	}
	k = aU
	y = f
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y&1 != 0 {
		goto D
	}
	bt = c + 12
	b6 = *(*int32)(unsafe.Add(b, uint32(bt)))
	m.StepsLeft = a - 1
	b7 = Fn6432(m, bt, k, b6, k, c+4)
	b = m.M
	a = m.StepsLeft
	k = b7
	y = int32(uint32(y) >> 1)
	goto C
t:
	aI = 4
	if uint32(aI) <= uint32(i) {
		goto E
	}
	s = i
F:
	if uint32(i) <= 3 {
		goto G
	}
	m.StepsLeft = a - 1
	bM = Fn6414(m, r-3)
	b = m.M
	a = m.StepsLeft
	aK = bM
H:
	*(*int32)(unsafe.Add(b, uint32(c+12+P<<2))) = aK
	r = r - s
	i = i - s
	P = P + 1
	goto s
E:
	s = aI
	goto F
G:
	R = 0
	T = 1
	V = s
	X = r
	Q = R
	S = T
	U = V
	W = X
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U == 0 {
		aK = Q
		goto H
	}
	aJ = 1
	bL = int32(*(*int8)(unsafe.Add(b, uint32(W))))
	R = S*bL + Q
	T = S * 10
	V = U - aJ
	X = W - aJ
	Q = R
	S = T
	U = V
	W = X
	goto I
v:
	Y = t
	Z = n
	aa = n
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(uint32(Y) >> 1)
	if aL != 0 {
		goto K
	}
	m.StepsLeft = a - 1
	aO = Fn6400(m, O, e)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(b, uint32(aO)+8))
	u = aG + aP - 1
	ab = Z
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(u) < uint32(aP) {
		d = aO
		goto d
	}
	aQ = 10
	aR = base.I32_div_u_s(ab, aQ)
	bP = ab - aR*aQ
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(bP)
	u = u - 1
	ab = aR
	goto L
K:
	aM = aa * aa
	if Y&2 != 0 {
		goto M
	}
	aN = 1
N:
	Y = aL
	Z = aN * Z
	aa = aM
	goto J
M:
	aN = aM
	goto N
z:
	aS = 1
	ac = ac + aS
	v = v - aS
	goto y
B:
	aY = 4
	if uint32(aY) <= uint32(j) {
		goto O
	}
	x = j
P:
	if uint32(j) <= 3 {
		goto Q
	}
	m.StepsLeft = a - 1
	bT = Fn6414(m, w-3)
	b = m.M
	a = m.StepsLeft
	a0 = bT
R:
	*(*int32)(unsafe.Add(b, uint32(o+ad<<2))) = a0
	w = w - x
	j = j - x
	ad = ad + 1
	goto A
O:
	x = aY
	goto P
Q:
	af = 0
	ah = 1
	aj = x
	al = w
	ae = af
	ag = ah
	ai = aj
	ak = al
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ai == 0 {
		a0 = ae
		goto R
	}
	aZ = 1
	bS = int32(*(*int8)(unsafe.Add(b, uint32(ak))))
	af = ag*bS + ae
	ah = ag * 10
	aj = ai - aZ
	al = ak - aZ
	ae = af
	ag = ah
	ai = aj
	ak = al
	goto S
D:
	a1 = 2
	bU = *(*int32)(unsafe.Add(b, uint32(c)+12))
	am = k
	an = o + f*int32(uint32(aT)>>(uint(a1)%32))<<(uint(a1)%32)
	ao = bU
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am != 0 {
		goto U
	}
	z = k
	A = y
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(uint32(A) >> 1)
	if ap != 0 {
		goto V
	}
	h = l << 2
	b1 = base.B2i32(uint32(e) < uint32(h))
	if uint32(e) < uint32(h) {
		goto W
	}
	bc = 1
X:
	m.StepsLeft = a - 1
	bd = Fn6400(m, bc, e)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(bd)+8))
	be = e + 1
	if uint32(e) < uint32(h) {
		goto Y
	}
	E = be - h
Z:
	if E != 0 {
		goto aa
	}
ab:
	if uint32(e) < uint32(h) {
		goto ac
	}
	bf = be
ad:
	bg = 1
	bh = l - bg
	bi = *(*int32)(unsafe.Add(b, uint32(c)+8))
	au = bh
	F = at + bf - bg
	av = bi
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au != 0 {
		goto af
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(bi+bh<<2)))
	aw = b3
	G = F
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(E+at) <= uint32(G) {
		goto ah
	}
	m.StepsLeft = a - 1
	Fn4930(m, o)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	d = bd
	goto d
U:
	bV = *(*int32)(unsafe.Add(b, uint32(ao)))
	*(*int32)(unsafe.Add(b, uint32(an))) = bV
	a2 = 4
	am = am - 1
	an = an + a2
	ao = ao + a2
	goto T
V:
	a3 = c + 12
	B = c + 4
	bW = *(*int32)(unsafe.Add(b, uint32(a3)))
	m.StepsLeft = a - 1
	p = Fn6432(m, a3, z, bW, z, B)
	b = m.M
	a = m.StepsLeft
	if A&2 == 0 {
		z = p
		A = ap
		goto f
	}
	aq = c + 8
	a4 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(b, uint32(aq)))
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	D = l + p
	a6 = 1
	if base.B2i32(l != a6)|base.B2i32(p != a6) == 0 {
		goto ai
	}
	m.StepsLeft = a - 1
	Fn6421(m, a5, l, a4, p, C, D)
	b = m.M
	a = m.StepsLeft
g:
	a9 = *(*int32)(unsafe.Add(b, uint32(B)))
	as = a9 + D<<2 - 4
	ba = D + 1
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = ba - 1
	bZ = *(*int32)(unsafe.Add(b, uint32(as)))
	if bZ == 0 {
		as = as - 4
		ba = bb
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(aq)))
	*(*int32)(unsafe.Add(b, uint32(aq))) = a9
	*(*int32)(unsafe.Add(b, uint32(B))) = b0
	z = p
	A = ap
	l = bb
	goto f
ai:
	bX = *(*int32)(unsafe.Add(b, uint32(a4)))
	bY = *(*int32)(unsafe.Add(b, uint32(a5)))
	ar = bX * bY
	*(*int32)(unsafe.Add(b, uint32(C))) = ar
	if D != 2 {
		goto g
	}
	a7 = 10000
	a8 = base.I32_div_u_s(ar, a7)
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = a8
	*(*int32)(unsafe.Add(b, uint32(C))) = ar - a8*a7
	goto g
W:
	bc = h - e
	goto X
Y:
	E = 0
	goto Z
aa:
	base.MemoryFill(m, at, int32(0), E)
	goto ab
ac:
	bf = h
	goto ad
af:
	bj = *(*int32)(unsafe.Add(b, uint32(av)))
	bk = 100
	bl = base.I32_div_u_s(bj, bk)
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(bj-bl*bk)+uint32(_consts[77]))))
	bn = 4
	bo = 3855
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(bl)+uint32(_consts[77]))))
	*(*int32)(unsafe.Add(b, uint32(F-3))) = (bm<<(uint(bn)%32)|bm)&bo<<16 | (bp<<(uint(bn)%32)|bp)&bo
	bq = 4
	au = au - 1
	F = F - bq
	av = av + bq
	goto ae
ah:
	br = 10
	bs = base.I32_div_u_s(aw, br)
	b4 = aw - bs*br
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(b4)
	aw = bs
	G = G - 1
	goto ag
ak:
	ca = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	cb = Fn6408(m, d, ca)
	b = m.M
	a = m.StepsLeft
	if cb != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = base.B2i32(bK == 1) & f
am:
	if l1 < 0 {
		goto an
	}
	bz = 0
	m.StepsLeft = a - 1
	Fn6401(m, l2)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	bA = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(l3) < uint32(bA) {
		goto ao
	}
	bB = bA
ap:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bB
	bC = *(*int32)(unsafe.Add(b, uint32(l2)))
	ch = *(*int32)(unsafe.Add(b, uint32(bC)+4))
	m.StepsLeft = a - 1
	ci = Fn6408(m, bC, ch)
	b = m.M
	a = m.StepsLeft
	if ci == 0 {
		g = bz
		goto a
	}
	cj = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(cj)+16)) = 0
	g = bz
	goto a
e:
	goto ak
al:
	bx = 0
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bx
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = bx
	goto am
an:
	cc = *(*int32)(unsafe.Add(b, _consts[75]))
	m.StepsLeft = a - 1
	cd = Fn6423(m, cc, d, l2, aB)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6401(m, c+12)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	if cd != 0 {
		goto aq
	}
	by = 4
ar:
	g = by
	goto a
aq:
	by = 0
	goto ar
ao:
	bB = l3
	goto ap
}
func Fn7278(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, e, am, D, E, an, ao, w, F, G, ap, aq, ar, as, H, I int32
	var at, au, av, aw, J, K, ax, ay, az, c, d, f, x, L, N, O int32
	var k, P, aA, aB, aC, Q, R, aD, i, aE, aF, aG, l, aH, n, aI int32
	var aJ, aK, h, S, aL, y, aM, aN, aO, o, aP, aQ, T, aR, U, p int32
	var aS, V, q, aT, W, aU, r, aV, X, s, aW, aX, Y, aY, aZ, a0 int32
	var a1, Z, a2, a3, a4, a5, aa, t, a6, ab, ac, a7, ad, u, a8, a9 int32
	var ba, ae, bb, bc, bd, be, bf, z, A, bg, bh, g, af, bi, j, bj int32
	var bk, bl, bm, B, ag, v, bn, ah, bo, ai, aj, bp, bq, br, bs, bt int32
	var C, bu, ak, bv int32
	_, _ = bb, bp
	al = m.G0
	e = al - 80
	m.G0 = e
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto n
	}
	D = 12720360
o:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = e + 76
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = e + 72
	m.StepsLeft = b - 1
	an = Fn709(m, am, 8632732, e+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = w - 16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+76))
	H = *(*int32)(unsafe.Add(a, uint32(as)))
	I = *(*int32)(unsafe.Add(a, uint32(H-16)))
	if I == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+72))
	J = *(*int32)(unsafe.Add(a, uint32(aw)))
	K = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if K == 0 {
		goto r
	}
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	x = w - 12
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if L != 0 {
		goto s
	}
t:
	O = 10786296
u:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if P == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if P == aA {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6548(m, 4, k)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = e + 80
	m.StepsLeft = b
	return
n:
	D = 12720408
	goto o
a:
	m.StepsLeft = b
	return
p:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
q:
	at = *(*int32)(unsafe.Add(a, uint32(H)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = au
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, e+16)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
r:
	ax = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ay
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, e+32)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N != 0 {
		O = N
		goto u
	}
	goto t
g:
	if l2 != 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if (base.B2i32(14 < uint32(Y))|int32(base.Ui32(int32(10855))>>(uint(Y)%32)))&1 == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aZ = Fn7274(m, c, d, k, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = 2
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(a1 == Z)^base.B2i32(a2 != Z) == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a4 == c {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6548(m, 8, k)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ba != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ae == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bb = Fn5423(m, d, ae)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn7270(m, d, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
h:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf == 11 {
		goto A
	}
	if d == f {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if B == 0 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ag != 0 {
		goto C
	}
D:
	bo = *(*int32)(unsafe.Add(a, uint32(B)+44))
	ai = bo
E:
	aj = ai
F:
	m.StepsLeft = b - 1
	bp = Fn5435(m, f, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if l2 == 0 {
		goto G
	}
i:
	if aj != f {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bt)+44)) = d
d:
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if C == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ak = bu + 1
	if ak == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ak
j:
	m.StepsLeft = b - 1
	Fn7586(m, f, l1, F)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
H:
	if h != 1 {
		goto c
	}
	if c == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa == 0 {
		goto k
	}
	t = aa
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if a6 == 1 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if ab != 0 {
		t = ab
		goto I
	}
k:
	ac = 0
K:
	if ac != f {
		goto L
	}
	ad = f
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if u != 0 {
		goto N
	}
O:
	if base.B2i32(u != 0) == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6547(m, 3, 8415614, 1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
v:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = 1
	R = base.I32_rotl(aC-Q, int32(31))
	if (base.B2i32(6 < uint32(R))|int32(base.Ui32(int32(14))>>(uint(R)%32)))&Q != 0 {
		goto P
	}
	i = 0
	if base.B2i32(c == i)|base.B2i32(d == i) != 0 {
		n = i
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aE != aF {
		n = i
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aG == 9 {
		goto l
	}
	l = c
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		n = i
		goto e
	}
	if l == d {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	l = aH
	goto Q
P:
	m.StepsLeft = b - 1
	Fn6548(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
R:
	if n != 0 {
		goto S
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if c != aJ {
		goto T
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if int32(1)<<(uint(h)%32)&18842 != 0 {
		goto U
	}
	S = 0
V:
	if S == 0 {
		goto W
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch y - 9 {
	case 0, 4:
		goto X
	default:
	}
Y:
	if h == 14 {
		goto Z
	}
	if y != 13 {
		goto c
	}
aa:
	switch h - 11 {
	case 0:
		goto ab
	case 1, 2:
		goto c
	case 3:
		goto ac
	default:
		goto H
	}
e:
	goto R
l:
	n = -1
	goto e
S:
	m.StepsLeft = b - 1
	Fn6548(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
T:
	m.StepsLeft = b - 1
	Fn6548(m, 8, 1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
U:
	S = base.B2i32(uint32(h) <= 14)
	goto V
W:
	m.StepsLeft = b - 1
	Fn6548(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
X:
	if uint32(h-3) <= 1 {
		goto ad
	}
	switch y - 9 {
	case 0, 4:
		goto aa
	default:
		goto Y
	}
ad:
	m.StepsLeft = b - 1
	Fn6547(m, 3, 8415827, 1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
Z:
	m.StepsLeft = b - 1
	Fn6547(m, 3, 8415721, 1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if f == aV {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn6547(m, 3, 8415614, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
ab:
	aO = m.G0
	o = aO - 16
	m.G0 = o
	m.StepsLeft = b - 1
	aP = Fn7206(m, d, o+15)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		r = 0
		goto f
	}
	T = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	if aR != T {
		r = T
		goto f
	}
	U = c + 12
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	if p != 0 {
		goto ah
	}
	V = f
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if q != 0 {
		goto aj
	}
ak:
	if base.B2i32(q != 0) == 0 {
		r = 1
		goto f
	}
	W = 8415614
al:
	m.StepsLeft = b - 1
	Fn6547(m, 3, W, 1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	r = 0
f:
	m.G0 = o + 16
	if r != 0 {
		goto c
	}
	goto b
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if base.B2i32(p == f)|base.B2i32(aS != 1) != 0 {
		U = p + 24
		goto ag
	}
	W = 8415667
	goto al
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aT != 14 {
		V = q
		goto ai
	}
	goto ak
ae:
	X = f
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if s != 0 {
		goto an
	}
ao:
	if base.B2i32(s != 0) == 0 {
		goto c
	}
	goto af
an:
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aW != 1 {
		X = s
		goto am
	}
	goto ao
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	m.StepsLeft = b - 1
	Fn6548(m, 3, k)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	ac = t
	goto K
L:
	m.StepsLeft = b - 1
	Fn6547(m, 3, 8415667, 1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a8 != 14 {
		ad = u
		goto M
	}
	goto O
A:
	z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	Fn5434(m, f)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto ap
	}
aq:
	if l2|base.B2i32(g == 0) != 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn7637(m, bl, g, bh)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
ap:
	if A == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = g
as:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = z
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = bi
au:
	j = g
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == bj {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	j = bk
	goto av
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	goto au
aw:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto aq
m:
	goto aw
B:
	aj = 0
	goto F
C:
	v = ag
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bn == 14 {
		ai = v
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if ah != 0 {
		v = ah
		goto ax
	}
	goto D
G:
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn7635(m, br, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn7417(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, ah, ai, aj, ak, u, J, al, am, an, p, K, ao, ap, aq int32
	var v, L, N, O, ar, as, at, q, au, P, Q, R, av, aw, ax, g int32
	var ay, az, r, aA, aB, aC, aD, S, d, T, aE, w, l, aF, e, aG int32
	var U, aH, aI, V, x, aJ, aK, aL, aM, aN, aO, aP, y, aQ, i, n int32
	var aR, W, aS, X, Y, aT, z, aU, aV, aW, A, B, s, aX, j, aY int32
	var Z, C, aa, ab, aZ, a0, a1, f, a2, a3, a4, a5, a6, a7, a8, ac int32
	var a9, t, ad, D, ba, bb, E, F, G, bc, bd, H, be, bf, bg, bh int32
	var bi, k, I, ae, o, bj, af, bk, bl, ag, bm, bn int32
	_, _, _, _ = aN, aU, a6, bh
	h = m.G0
	c = h + -64
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	ai = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h + -4
	m.StepsLeft = b - 1
	aj = Fn709(m, ah, 8719292, h+-32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if J == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	K = u - 12
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	ap = Fn7576(m, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if L != 0 {
		goto j
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	B = h + -8
	s = h + -12
	aX = m.G0
	j = aX - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	m.StepsLeft = b - 1
	Fn6010(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Z = 0
	if base.B2i32(B == Z)|base.B2i32(s == Z) != 0 {
		goto c
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if p == C {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if aa != 0 {
		goto k
	}
	ab = 8635465
l:
	m.StepsLeft = b - 1
	aZ = Fn5240(m, ab, 1, j+12)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	f = Fn5266(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5147(m, f, p, 0, v)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a6 = Fn5268(m, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if a8 == 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	bh = Fn5267(m, f)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
c:
	m.G0 = j + 16
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if I != 0 {
		goto p
	}
	ae = 0
q:
	if ae == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	o = Fn4978(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	af = o + 16
	if k != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(k+af))) = uint8(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ag = bl
u:
	bm = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	al = *(*int32)(unsafe.Add(a, uint32(u)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N-16)))
	if O == 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	au = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if p != au {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	g = m.T0[ax].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if g != 0 {
		goto x
	}
	d = 0
y:
	if d == 0 {
		goto z
	}
	w = 0
	if d == w {
		e = w
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn5266(m, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if l == 0 {
		e = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 2878
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	e = l
d:
	if e == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aI == 11 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn5149(m, e, q, v)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aM == 0 {
		goto C
	}
	X = 2
	Y = 0
	m.StepsLeft = b - 1
	Fn10345(m, Y, X, 8562289, Y)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b - 1
	aU = Fn5267(m, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5140(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
v:
	ar = *(*int32)(unsafe.Add(a, uint32(N)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, h+-48)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
w:
	P = *(*int32)(unsafe.Add(a, uint32(K)))
	if P != 0 {
		goto D
	}
E:
	R = 10786296
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 4, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
D:
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q != 0 {
		R = Q
		goto F
	}
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 1099511627776
	az = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	r = m.T0[az].(func(*base.Module, int32) int32)(m, 256)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	if r == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aD)
	S = g
H:
	d = S
	goto y
G:
	aB = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = 0
	goto H
z:
	T = 0
	m.StepsLeft = b - 1
	Fn10345(m, T, 2, 8473401, T)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	m.StepsLeft = b - 1
	Fn5140(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = b - 1
	Fn10345(m, U, 2, 8473274, U)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	V = q + 12
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(V)))
	if x == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5149(m, e, x, v)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aK == 0 {
		V = x + 24
		goto I
	}
	goto e
C:
	m.StepsLeft = b - 1
	aN = Fn5268(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d == 0 {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	y = aP
K:
	if y == 0 {
		goto L
	}
	if d == 0 {
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aQ
N:
	m.StepsLeft = b - 1
	n = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	W = n + 16
	if i != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(i+W))) = uint8(aS)
	z = 262
	goto f
J:
	y = 0
	goto K
L:
	z = 2
	goto f
M:
	i = 0
	goto N
O:
	base.MemoryCopy(m, W, y, i)
	goto P
k:
	ab = aa
	goto l
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn5245(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
n:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ac != 0 {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = a9
	ad = f + 16
R:
	D = 0
	if t == D {
		E = D
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	if ba&3 != 0 {
		E = D
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	E = bb
g:
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	F = *(*int32)(unsafe.Add(a, uint32(ad)))
	G = 0
	if F == G {
		H = G
		goto h
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(F)+20)))
	if bc&3 != 0 {
		H = G
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	H = bd
h:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	bf = Fn5021(m, H, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	goto o
Q:
	t = ac
	ad = f + 20
	goto R
p:
	ae = k
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	ag = I
	goto u
s:
	base.MemoryCopy(m, af, I, k)
	goto t
}
func Fn7474(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cl, c, cm, cn, co, g, e, R, cp, bd, S, aC, T, cq, be, U int32
	var aD, V, cr, aE, W, aF, X, cs, bf, bg, k, l, G, ct, Y, aG int32
	var cu, bh, bi, bj, bk, aH, bl, aI, u, v, Z, bm, cv, bn, bo, bp int32
	var i, cw, cx, aJ, cy, cz, aa, cA, bq, ab, aK, ac, cB, br, ad, aL int32
	var ae, cC, aM, af, aN, ag, cD, bs, bt, n, o, H, cE, ah, aO, cF int32
	var bu, bv, bw, bx, aP, by, aQ, w, x, ai, bz, cG, bA, bB, bC, j int32
	var cH, cI, aR, cJ, cK, bD, cL, cM, bE, cN, bF, cO, cP, bG, bH, cQ int32
	var bI, d, aS, aT, f, aj, cR, bJ, ak, aU, al, cS, bK, am, aV, an int32
	var cT, aW, ao, aX, ap, cU, bL, bM, p, q, I, cV, aq, aY, cW, bN int32
	var bO, bP, bQ, aZ, bR, a0, y, z, ar, bS, cX, bT, bU, a1, J, as int32
	var cY, bV, at, a2, au, cZ, bW, av, a3, aw, c0, a4, ax, a5, ay, c1 int32
	var bX, bY, r, s, K, c2, az, a6, c3, bZ, b0, b1, b2, a7, b3, a8 int32
	var A, B, aA, b4, c4, b5, b6, a9, L, c5, ba, C, c6, c7, c8, c9 int32
	var b7, b8, N, O, da, db, dc, b9, dd, ca, cb, cc, aB, de, df, dg int32
	var dh, cd, ce, P, di, dj, dk, dl, cf, dm, D, dn, do, dp, cg, dq int32
	var dr, bb, bc, ds, h, t, dt, du, dv, Q, dw, dx, E, dy, ch, ci int32
	var cj, ck, dz, dA, dB, F int32
	_, _, _, _, _, _ = cL, c5, c7, db, df, dj
	cl = m.G0
	c = cl - 32
	m.G0 = c
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	cn = Fn709(m, cm, 8480821, c)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = 0
	if base.B2i32(g&3 == R)|base.B2i32(e == R) == R {
		goto q
	}
	k = g
	l = e
	G = base.B2i32(e != R)
h:
	if G == 0 {
		goto l
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(39 == ct)|base.B2i32(uint32(l) < 4) == 0 {
		goto r
	}
	bl = k
	aI = l
s:
	if aI == 0 {
		goto l
	}
	u = bl
	v = aI
c:
	Z = u
	bm = v
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if 39 == cv {
		goto u
	}
	bn = 1
	bo = bm - bn
	if bo != 0 {
		Z = Z + bn
		bm = bo
		goto t
	}
l:
	bp = 0
v:
	if bp == 0 {
		goto w
	}
	aa = 0
	if base.B2i32(g&3 == aa)|base.B2i32(e == aa) == aa {
		goto x
	}
	n = g
	o = e
	H = base.B2i32(e != aa)
i:
	if H == 0 {
		goto m
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(34 == cE)|base.B2i32(uint32(o) < 4) == 0 {
		goto y
	}
	by = n
	aQ = o
z:
	if aQ == 0 {
		goto m
	}
	w = by
	x = aQ
d:
	ai = w
	bz = x
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if 34 == cG {
		goto B
	}
	bA = 1
	bB = bz - bA
	if bB != 0 {
		ai = ai + bA
		bz = bB
		goto A
	}
m:
	bC = 0
C:
	if bC == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bD = 7
	m.StepsLeft = b - 1
	cL = Fn5011(m, c+16, bD, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = bE + cN
	cO = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(bF)+19)) = cO
	cP = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = cP
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = 7
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = bH + cQ
	d = bH
	aS = bD
	aT = bG
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bI) <= uint32(d) {
		goto F
	}
	f = bI - d
	aj = 0
	if base.B2i32(d&3 == aj)|base.B2i32(f == aj) == aj {
		goto G
	}
	p = d
	q = f
	I = base.B2i32(f != aj)
j:
	if I == 0 {
		goto n
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(39 == cV)|base.B2i32(uint32(q) < 4) == 0 {
		goto H
	}
	bR = p
	a0 = q
I:
	if a0 == 0 {
		goto n
	}
	y = bR
	z = a0
e:
	ar = y
	bS = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if 39 == cX {
		goto K
	}
	bT = 1
	bU = bS - bT
	if bU != 0 {
		ar = ar + bT
		bS = bU
		goto J
	}
n:
	a1 = 0
L:
	if a1 != 0 {
		goto M
	}
	J = f
N:
	as = 0
	if base.B2i32(d&3 == as)|base.B2i32(f == as) == as {
		goto O
	}
	r = d
	s = f
	K = base.B2i32(f != as)
k:
	if K == 0 {
		goto o
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(34 == c2)|base.B2i32(uint32(s) < 4) == 0 {
		goto P
	}
	b3 = r
	a8 = s
Q:
	if a8 == 0 {
		goto o
	}
	A = b3
	B = a8
f:
	aA = A
	b4 = B
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if 34 == c4 {
		goto S
	}
	b5 = 1
	b6 = b4 - b5
	if b6 != 0 {
		aA = aA + b5
		b4 = b6
		goto R
	}
o:
	a9 = 0
T:
	if a9 != 0 {
		goto U
	}
	L = f
V:
	c5 = base.B2i32(uint32(L) < uint32(J))
	if uint32(L) < uint32(J) {
		goto W
	}
	ba = 34
X:
	C = aS + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(c6) <= uint32(C) {
		goto Y
	}
	b7 = aT
Z:
	*(*uint8)(unsafe.Add(a, uint32(b7+C+15))) = uint8(ba)
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = C
	if uint32(L) < uint32(J) {
		goto aa
	}
	N = L
ab:
	O = N + C
	da = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(da) <= uint32(O) {
		goto ac
	}
	ca = C
	cb = b8
ad:
	if N != 0 {
		goto ae
	}
af:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = O
	aB = O + 1
	de = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(de) <= uint32(aB) {
		goto ag
	}
	cd = cc
ah:
	*(*uint8)(unsafe.Add(a, uint32(cd+aB+15))) = uint8(ba)
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = aB
	P = O + 2
	di = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(di) <= uint32(P) {
		goto ai
	}
	cf = ce
aj:
	dm = 44
	*(*uint8)(unsafe.Add(a, uint32(P+cf+15))) = uint8(dm)
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = P
	dn = *(*int32)(unsafe.Add(a, _consts[81]))
	if dn == 0 {
		d = d + N
		aS = P
		aT = D
		goto E
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if do&64 != 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(D)))
	cg = dp - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, D)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
q:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cp == 39 {
		goto ak
	}
	bd = 1
	S = e - bd
	aC = 0
	T = g + bd
	if base.B2i32(T&3 == aC)|base.B2i32(S == aC) != 0 {
		k = T
		l = S
		G = base.B2i32(S != aC)
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cq == 39 {
		u = T
		v = S
		goto c
	}
	be = 2
	U = e - be
	aD = 0
	V = g + be
	if base.B2i32(V&3 == aD)|base.B2i32(U == aD) != 0 {
		k = V
		l = U
		G = base.B2i32(U != aD)
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cr == 39 {
		u = V
		v = U
		goto c
	}
	aE = 3
	W = e - aE
	aF = 0
	X = g + aE
	if base.B2i32(X&aE == aF)|base.B2i32(W == aF) != 0 {
		k = X
		l = W
		G = base.B2i32(W != aF)
		goto h
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cs == 39 {
		u = X
		v = W
		goto c
	}
	bf = 4
	bg = e - bf
	k = g + bf
	l = bg
	G = base.B2i32(bg != 0)
	goto h
ak:
	u = g
	v = e
	goto c
r:
	Y = k
	aG = l
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)))
	bh = cu ^ 656877351
	bi = -2139062144
	if (16843008-bh|bh)&bi != bi {
		u = Y
		v = aG
		goto c
	}
	bj = 4
	bk = Y + bj
	aH = aG - bj
	if 3 < uint32(aH) {
		Y = bk
		aG = aH
		goto al
	}
	bl = bk
	aI = aH
	goto s
u:
	bp = Z
	goto v
w:
	m.StepsLeft = b - 1
	i = Fn4992(m, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	cx = 39
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e + 2
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aJ != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	cz = 39
	*(*uint16)(unsafe.Add(a, uint32(i+aJ+17))) = uint16(cz)
	goto b
am:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	base.MemoryCopy(m, i+17, cy, aJ)
	goto an
x:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cA == 34 {
		goto ao
	}
	bq = 1
	ab = e - bq
	aK = 0
	ac = g + bq
	if base.B2i32(ac&3 == aK)|base.B2i32(ab == aK) != 0 {
		n = ac
		o = ab
		H = base.B2i32(ab != aK)
		goto i
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cB == 34 {
		w = ac
		x = ab
		goto d
	}
	br = 2
	ad = e - br
	aL = 0
	ae = g + br
	if base.B2i32(ae&3 == aL)|base.B2i32(ad == aL) != 0 {
		n = ae
		o = ad
		H = base.B2i32(ad != aL)
		goto i
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cC == 34 {
		w = ae
		x = ad
		goto d
	}
	aM = 3
	af = e - aM
	aN = 0
	ag = g + aM
	if base.B2i32(ag&aM == aN)|base.B2i32(af == aN) != 0 {
		n = ag
		o = af
		H = base.B2i32(af != aN)
		goto i
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cD == 34 {
		w = ag
		x = af
		goto d
	}
	bs = 4
	bt = e - bs
	n = g + bs
	o = bt
	H = base.B2i32(bt != 0)
	goto i
ao:
	w = g
	x = e
	goto d
y:
	ah = n
	aO = o
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	bu = cF ^ 572662306
	bv = -2139062144
	if (16843008-bu|bu)&bv != bv {
		w = ah
		x = aO
		goto d
	}
	bw = 4
	bx = ah + bw
	aP = aO - bw
	if 3 < uint32(aP) {
		ah = bx
		aO = aP
		goto ap
	}
	by = bx
	aQ = aP
	goto z
B:
	bC = ai
	goto C
D:
	m.StepsLeft = b - 1
	j = Fn4992(m, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	cI = 34
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e + 2
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aR != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	cK = 34
	*(*uint16)(unsafe.Add(a, uint32(j+aR+17))) = uint16(cK)
	goto b
aq:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	base.MemoryCopy(m, j+17, cJ, aR)
	goto ar
F:
	dr = 41
	*(*uint8)(unsafe.Add(a, uint32(aS+aT+15))) = uint8(dr)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bb != 0 {
		goto as
	}
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	F = dB
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto b
G:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cR == 39 {
		goto at
	}
	bJ = 1
	ak = f - bJ
	aU = 0
	al = d + bJ
	if base.B2i32(al&3 == aU)|base.B2i32(ak == aU) != 0 {
		p = al
		q = ak
		I = base.B2i32(ak != aU)
		goto j
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cS == 39 {
		y = al
		z = ak
		goto e
	}
	bK = 2
	am = f - bK
	aV = 0
	an = d + bK
	if base.B2i32(an&3 == aV)|base.B2i32(am == aV) != 0 {
		p = an
		q = am
		I = base.B2i32(am != aV)
		goto j
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cT == 39 {
		y = an
		z = am
		goto e
	}
	aW = 3
	ao = f - aW
	aX = 0
	ap = d + aW
	if base.B2i32(ap&aW == aX)|base.B2i32(ao == aX) != 0 {
		p = ap
		q = ao
		I = base.B2i32(ao != aX)
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cU == 39 {
		y = ap
		z = ao
		goto e
	}
	bL = 4
	bM = f - bL
	p = d + bL
	q = bM
	I = base.B2i32(bM != 0)
	goto j
at:
	y = d
	z = f
	goto e
H:
	aq = p
	aY = q
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aq)))
	bN = cW ^ 656877351
	bO = -2139062144
	if (16843008-bN|bN)&bO != bO {
		y = aq
		z = aY
		goto e
	}
	bP = 4
	bQ = aq + bP
	aZ = aY - bP
	if 3 < uint32(aZ) {
		aq = bQ
		aY = aZ
		goto au
	}
	bR = bQ
	a0 = aZ
	goto I
K:
	a1 = ar
	goto L
M:
	J = a1 - d
	goto N
O:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cY == 34 {
		goto av
	}
	bV = 1
	at = f - bV
	a2 = 0
	au = d + bV
	if base.B2i32(au&3 == a2)|base.B2i32(at == a2) != 0 {
		r = au
		s = at
		K = base.B2i32(at != a2)
		goto k
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cZ == 34 {
		A = au
		B = at
		goto f
	}
	bW = 2
	av = f - bW
	a3 = 0
	aw = d + bW
	if base.B2i32(aw&3 == a3)|base.B2i32(av == a3) != 0 {
		r = aw
		s = av
		K = base.B2i32(av != a3)
		goto k
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if c0 == 34 {
		A = aw
		B = av
		goto f
	}
	a4 = 3
	ax = f - a4
	a5 = 0
	ay = d + a4
	if base.B2i32(ay&a4 == a5)|base.B2i32(ax == a5) != 0 {
		r = ay
		s = ax
		K = base.B2i32(ax != a5)
		goto k
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if c1 == 34 {
		A = ay
		B = ax
		goto f
	}
	bX = 4
	bY = f - bX
	r = d + bX
	s = bY
	K = base.B2i32(bY != 0)
	goto k
av:
	A = d
	B = f
	goto f
P:
	az = r
	a6 = s
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(az)))
	bZ = c3 ^ 572662306
	b0 = -2139062144
	if (16843008-bZ|bZ)&b0 != b0 {
		A = az
		B = a6
		goto f
	}
	b1 = 4
	b2 = az + b1
	a7 = a6 - b1
	if 3 < uint32(a7) {
		az = b2
		a6 = a7
		goto aw
	}
	b3 = b2
	a8 = a7
	goto Q
S:
	a9 = aA
	goto T
U:
	L = a9 - d
	goto V
W:
	ba = 39
	goto X
Y:
	m.StepsLeft = b - 1
	c7 = Fn5011(m, c+16, C, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = c9
	goto Z
aa:
	N = J
	goto ab
ac:
	m.StepsLeft = b - 1
	db = Fn5011(m, c+16, O, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = dd
	cb = b9
	goto ad
ae:
	base.MemoryCopy(m, ca+cb+16, d, N)
	goto af
ag:
	m.StepsLeft = b - 1
	df = Fn5011(m, c+16, aB, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = dh
	goto ah
ai:
	m.StepsLeft = b - 1
	dj = Fn5011(m, c+16, P, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cf = dl
	goto aj
as:
	bc = 0
	ds = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*uint8)(unsafe.Add(a, uint32(bb+ds)+16)) = uint8(bc)
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == bc {
		F = bc
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dt) <= uint32(t) {
		goto ax
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if du&64 != 0 {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if dv != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	Q = Fn4983(m, h, 1, t, 24)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = t
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dx & -513
	F = Q
	goto g
ax:
	F = h
	goto g
p:
	m.StepsLeft = b - 1
	E = Fn4978(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	ch = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(t) < uint32(ch) {
		goto ay
	}
	ci = ch
az:
	cj = ci + 1
	if cj != 0 {
		goto aA
	}
aB:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dz&64 != 0 {
		F = E
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dA - 1
	F = E
	goto g
ay:
	ci = t
	goto az
aA:
	ck = 16
	base.MemoryCopy(m, E+ck, h+ck, cj)
	goto aB
}
func Fn7567(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Z, c, aa, ab, ac, ad, B, C, D, E, F, ae, af, ag, r int32
	var ah, ai, aj, ak, k, g, G, al, s, am, t, an, H, ao, I, ap int32
	var J, aq, l, n, u, ar, as, K, at, au, av, v, e, aw, L, ax int32
	var ay, az, N, d, aA, w, aB, aC, aD, aE, aF, o, O, P, p, Q int32
	var R, S, T, q, x, h, aG, aH, aI, aJ, aK, aL, y, z, aM, aN int32
	var i, U, aO, V, W, X, A, Y, j, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2 int32
	_, _ = aR, aT
	f = 0
	Z = m.G0
	c = Z - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c+36))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c - -64
	m.StepsLeft = b - 1
	ac = Fn709(m, aa, 8719296, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if C == B {
		k = B
		g = f
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = D - 16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ah == 10 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aj == 0 {
		k = E
		g = r
		goto e
	}
	m.StepsLeft = b - 1
	Fn6548(m, 4, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if G == 0 {
		v = f
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	s = Fn7640(m, al, c+52, c+56, 1, G)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if s != 0 {
		l = t
		n = s
		u = f
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if an == 0 {
		l = t
		n = s
		u = f
		goto g
	}
	H = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	I = Fn5389(m, H, ao, t)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if I != 0 {
		goto l
	}
	J = 14
m:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l = aq
	n = J
	u = I
g:
	if l != 0 {
		goto n
	}
o:
	if n == 0 {
		v = u
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if K != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn6548(m, n, 1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
j:
	ae = *(*int32)(unsafe.Add(a, uint32(D)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8425493, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	e = Fn5401(m, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	if g != 0 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if N != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn7586(m, e, l1, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a1
	m.StepsLeft = b - 1
	Fn6185(m, k, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
l:
	J = H
	goto m
n:
	ar = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto o
p:
	at = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto q
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if L != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
w:
	ax = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto x
s:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	goto t
u:
	m.StepsLeft = b - 1
	d = Fn5414(m, e, v, N, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if d == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	o = 0
	if base.B2i32(e == o)|base.B2i32(d == o) != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O == 18 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P == 0 {
		goto z
	}
	p = P
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = 1
	S = base.B2i32(Q != R)
	if Q == R {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if T != 0 {
		p = T
		goto A
	}
	q = o
	x = S
h:
	if d != q {
		goto C
	}
b:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aW = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto v
y:
	if g != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn5402(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aD = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
D:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto E
z:
	q = o
	x = 1
	goto h
B:
	q = p
	x = S
	goto h
C:
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h != 0 {
		goto F
	}
G:
	y = *(*int32)(unsafe.Add(a, uint32(d)+28))
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if z != 0 {
		goto H
	}
I:
	if y != 0 {
		goto J
	}
K:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	m.StepsLeft = b - 1
	aM = Fn5423(m, d, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	if x != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	aT = Fn5435(m, q, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
F:
	if O == 2 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d == aI {
		goto N
	}
O:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aK != d {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aL
d:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto G
M:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if aG != d {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = aH
	goto d
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aJ
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = y
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = z
	goto K
L:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto P
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if base.B2i32(U == 18)|base.B2i32(d == i) != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aO == 18 {
		goto b
	}
	if U == 2 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if V == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if W != 0 {
		goto Q
	}
	X = i
R:
	j = X
S:
	if d == j {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	aR = Fn5428(m, aP, d, aQ, j, 0, 1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	goto b
i:
	A = i
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if Y != 0 {
		A = Y
		goto T
	}
	j = A
	goto S
Q:
	X = W
	goto R
}
func Fn7685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aj, c, F, G, ak, al, am, H, I, an, ao, ap, aq, ar, as int32
	var g, s, x, at, J, p, au, y, z, K, L, h, t, av, aw, N int32
	var i, u, ax, ay, az, O, aA, P, aB, Q, R, v, aC, aD, A, S int32
	var T, aE, aF, aG, U, V, aH, aI, aJ, aK, W, e, f, aL, j, aM int32
	var X, Y, aN, aO, aP, Z, B, k, C, D, aQ, l, aR, aa, aS, ab int32
	var ac, aT, aU, aV, aW, aX, aY, aZ, ad, a0, d, q, a1, a2, a3, ae int32
	var E, a4, a5, a6, r, a7, a8, af, a9, ag, ba, bb, bc, bd, ah, ai int32
	var be, n, bf, w int32
	o = 0
	aj = m.G0
	c = aj - 32
	m.G0 = c
	switch l0 {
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
	default:
		B = o
		k = o
		C = 1
		D = o
	}
j:
	if l3 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 6
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
k:
	if B != 0 {
		goto v
	}
w:
	if C != 0 {
		goto x
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aY == 6 {
		goto y
	}
	m.StepsLeft = b - 1
	ad = Fn4671(m, c+16)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = ad
	q = ad
z:
	if l4 != 0 {
		goto A
	}
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn4930(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ae != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	ba = Fn4987(m, 8762000)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ba
l:
	if d == 0 {
		goto m
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bc&64 != 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = bd - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		n = k
		goto d
	}
	ai = k
D:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	n = ai
d:
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	w = n
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return w
e:
	w = 0
	goto g
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	j = Fn4992(m, l3, 1, 24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	X = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	Y = j + 16
	if l3 != 0 {
		goto E
	}
F:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+Y))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn858(m, l1, c, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[81]))
	if aP != 0 {
		goto e
	}
	Z = 1
	B = Z
	k = X
	C = Z
	D = f
	goto j
n:
	e = 12721984
	f = W
	goto b
f:
	m.StepsLeft = b - 1
	aK = Fn4501(m, g, l1, s)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto e
	}
	W = 12725984
	goto n
G:
	W = 12725984
	goto n
r:
	B = o
	k = 1
	C = 0
	D = o
	goto j
s:
	U = 12726016
	V = 12722000
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aH != 0 {
		e = V
		f = U
		goto b
	}
	m.StepsLeft = b - 1
	aI = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 775
	*(*int32)(unsafe.Add(a, _consts[84])) = aI
	e = V
	f = U
	goto b
t:
	S = 12726000
	T = 12722016
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if aE != 0 {
		e = T
		f = S
		goto b
	}
	m.StepsLeft = b - 1
	aF = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 775
	*(*int32)(unsafe.Add(a, _consts[86])) = aF
	e = T
	f = S
	goto b
q:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if aq == 0 {
		goto H
	}
I:
	g = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	s = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < x {
		goto f
	}
	if x <= 47 {
		goto J
	}
K:
	J = c + 16
	p = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = base.B2i32(au == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(s)) != 0 {
		i = p
		goto c
	}
	K = s - y
	L = 10
	if base.B2i32(L < K)|base.B2i32(K == L)&base.B2i32(51 <= z) != 0 {
		i = p
		goto c
	}
	h = z - 48
	t = y + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	if s == t {
		goto M
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	N = (aw - 48) & 255
	if 9 < uint32(N) {
		i = p
		goto c
	}
	h = h*10 + N
	t = t + 1
	goto L
p:
	H = 12725968
	I = 12721968
	an = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if an != 0 {
		e = I
		f = H
		goto b
	}
	m.StepsLeft = b - 1
	ao = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 775
	*(*int32)(unsafe.Add(a, _consts[90])) = ao
	e = I
	f = H
	goto b
o:
	F = 12725952
	G = 12721952
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if ak != 0 {
		e = G
		f = F
		goto b
	}
	m.StepsLeft = b - 1
	al = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		*(*int32)(unsafe.Add(a, _consts[91])) = 775
		*(*int32)(unsafe.Add(a, _consts[92])) = al
		e = G
		f = F
		goto b
	}
a:
	m.StepsLeft = b
	return 0
H:
	m.StepsLeft = b - 1
	ar = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 775
	*(*int32)(unsafe.Add(a, _consts[93])) = ar
	goto I
J:
	if x != 45 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((at-58)&255) < 246 {
		goto f
	}
	goto K
N:
	if i == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ax&4 != 0 {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = P + (aB|u)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto h
	}
	v = R + P
	aC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if u == aC {
		goto Q
	}
R:
	Q = v + 12
	goto P
c:
	goto N
M:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if av == 45 {
		goto S
	}
	if h < 0 {
		i = p
		goto c
	}
T:
	i = 1
	goto c
S:
	if h-1 < 0 {
		i = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0 - h
	goto T
U:
	if A == 0 {
		goto G
	}
	goto e
i:
	goto U
h:
	A = 0
	goto i
O:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(ay) <= uint32(u) {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	O = az + u<<4
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aA != 0 {
		A = O
		goto i
	}
	goto h
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aD == 0 {
		A = v
		goto i
	}
	goto R
E:
	base.MemoryCopy(m, Y, aL, l3)
	goto F
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	l = Fn4992(m, l3, 1, 24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aa = l + 16
	if l3 != 0 {
		goto V
	}
W:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+aa))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	ab = *(*int32)(unsafe.Add(a, _consts[94]))
	if ab == 516 {
		goto k
	}
	ac = 0
	aT = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	Fn7689(m, c+16, ab, aT, ac)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[81]))
	if aV == 0 {
		goto k
	}
	w = ac
	goto g
V:
	base.MemoryCopy(m, aa, aQ, l3)
	goto W
v:
	m.StepsLeft = b - 1
	Fn858(m, l1, c+16, D)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto w
x:
	w = k
	goto g
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = 0
	q = aZ
	goto z
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a1
	goto B
m:
	n = k
	goto d
C:
	m.StepsLeft = b - 1
	E = Fn4990(m, ae+1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	if E == 0 {
		goto X
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ag = a9 + 1
	if ag == 0 {
		goto l
	}
	base.MemoryCopy(m, E, q+16, ag)
	goto l
X:
	m.StepsLeft = b - 1
	a5 = Fn4987(m, 8762000)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	if l4 != 0 {
		goto Y
	}
Z:
	r = 0
	if d == r {
		n = r
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a7&64 != 0 {
		n = r
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	af = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af == 0 {
		ai = r
		goto D
	}
	n = r
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto Z
}
func Fn7932(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var d, c, g, r, h, s, C, j, u, Z, D, E, aa, e, k, v int32
	var ab, F, G, ac, i, l, w, ad, H, I, ae, f, n, x, af, J int32
	var K, ag, t, o, y, ah, L, N, ai, p, q, z, aj, O, P, ak int32
	var Q, W, X, Y, R, A, S, B, al, T, U, V, am int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s <= C {
		goto a
	}
	j = C
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s < j {
		goto a
	}
	u = r
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u <= g {
		goto o
	}
	j = j + 1
	goto m
b:
	if s <= e {
		goto c
	}
	k = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k < e {
		goto c
	}
	v = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v <= g {
		goto r
	}
	k = k - 1
	goto p
a:
	e = C
	goto b
o:
	Z = *(*int32)(unsafe.Add(b, uint32(h+j<<2)))
	D = c
	E = Z + u<<6 + c<<1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(D <= d) {
		u = u + 1
		goto n
	}
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if aa == 0 {
		D = D + 1
		E = E + 2
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	e = j
	goto b
d:
	if g <= r {
		goto e
	}
	l = r
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < l {
		goto e
	}
	w = e
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w <= i {
		goto v
	}
	l = l + 1
	goto t
c:
	i = s
	goto d
r:
	ab = *(*int32)(unsafe.Add(b, uint32(h+k<<2)))
	F = c
	G = ab + v<<6 + c<<1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(F <= d) {
		v = v + 1
		goto q
	}
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	if ac == 0 {
		F = F + 1
		G = G + 2
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = k
	i = k
	goto d
f:
	if g <= f {
		goto g
	}
	n = g
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n < f {
		goto g
	}
	x = e
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x <= i {
		goto z
	}
	n = n - 1
	goto x
e:
	f = r
	goto f
v:
	ad = *(*int32)(unsafe.Add(b, uint32(h+w<<2)))
	H = c
	I = ad + l<<6 + c<<1
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(H <= d) {
		w = w + 1
		goto u
	}
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(I))))
	if ae == 0 {
		H = H + 1
		I = I + 2
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l
	f = l
	goto f
h:
	if d <= c {
		goto i
	}
	o = c
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d < o {
		goto i
	}
	y = e
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y <= i {
		goto D
	}
	o = o + 1
	goto B
g:
	t = g
	goto h
z:
	af = *(*int32)(unsafe.Add(b, uint32(h+x<<2)))
	J = c
	K = af + n<<6 + c<<1
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(J <= d) {
		x = x + 1
		goto y
	}
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	if ag == 0 {
		J = J + 1
		K = K + 2
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = n
	t = n
	goto h
j:
	if d <= p {
		goto k
	}
	q = d
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q < p {
		goto k
	}
	z = e
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z <= i {
		goto H
	}
	q = q - 1
	goto F
i:
	p = c
	goto j
D:
	ah = *(*int32)(unsafe.Add(b, uint32(h+y<<2)))
	L = f
	N = ah + f<<6 + o<<1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(L <= t) {
		y = y + 1
		goto C
	}
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(N))))
	if ai == 0 {
		L = L + 1
		N = N - -64
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = o
	p = o
	goto j
l:
	W = (t - f) * 12
	X = (i - e) << 4
	Y = (Q - p) << 3
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = W*W + X*X + Y*Y
	R = 0
	A = e
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A <= i {
		goto K
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+28)) = R
	m.StepsLeft = a
	return
k:
	Q = d
	goto l
H:
	aj = *(*int32)(unsafe.Add(b, uint32(h+z<<2)))
	O = f
	P = aj + f<<6 + q<<1
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(O <= t) {
		z = z + 1
		goto G
	}
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(P))))
	if ak == 0 {
		O = O + 1
		P = P - -64
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = q
	Q = q
	goto l
M:
	R = S
	A = A + 1
	goto J
K:
	S = R
	B = f
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t < B {
		goto M
	}
	al = *(*int32)(unsafe.Add(b, uint32(h+A<<2)))
	T = al + B<<6 + p<<1
	U = S
	V = p
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(V <= Q) {
		S = U
		B = B + 1
		goto N
	}
	am = int32(*(*uint16)(unsafe.Add(b, uint32(T))))
	T = T + 2
	U = U + base.B2i32(am != 0)
	V = V + 1
	goto O
}
func Fn7986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, s, g, t, B, ad, ae, C, h, D, E, i, j, k, l, u int32
	var F, af, ag, n, ah, ai, G, H, v, o, I, J, aj, c, ak, al int32
	var K, L, N, f, p, w, q, O, P, am, Q, x, an, ao, ap, aq int32
	var ar, r, y, as, at, au, R, e, av, z, S, aw, ax, T, U, V int32
	var W, ay, az, aA, X, A, Y, aB, Z, aa, aC, ab, aD, d int32
	_ = ad
	ac = m.G0
	s = ac - 272
	m.G0 = s
	if l2 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af != 0 {
		goto f
	}
	G = l1 + 65572
	H = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	v = l1 + 32804
	if uint32(H) <= uint32(v) {
		goto g
	}
	ab = H - 4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = ab
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	d = aD
a:
	m.G0 = s + 272
	m.StepsLeft = b
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l3
	g = 1
	t = g << (uint(l3) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l3 + g
	B = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = B << (uint(l3) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = int32(int64(t) + int64(g))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = int32(int64(t) + int64(B))
	m.StepsLeft = b - 1
	ad = Fn7989(m, l0, l1+65576, 0, g, l4)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	C = 4096
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h <= C {
		goto h
	}
	D = h
i:
	E = 0
	if E < h {
		goto j
	}
	i = E
k:
	j = 0
	k = l1 + 16420
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == j {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(k-16384))) = 0
	j = j + 1
	k = k + 4
	goto l
b:
	m.StepsLeft = b
	return 0
h:
	D = C
	goto i
j:
	i = h
	goto k
m:
	l = i<<2 + l1 + 16420
	u = D - i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = l1 + 32804
		d = 0
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l-16384))) = F
	l = l + 4
	u = u - 1
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	n = Fn7989(m, l0, l1+65576, ag, 0, l4)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = n
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if n == ai {
		goto o
	}
	d = n
	goto a
g:
	o = l1 + 16420
	I = l1 + 36
	J = l1 + 65576
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn7989(m, l0, J, aj, 0, l4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if c < 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if al == c {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ao == c {
		goto s
	}
	r = -1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	if y == G {
		d = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if as <= c {
		goto t
	}
	R = c
u:
	e = R
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if av <= e {
		goto w
	}
	if 4095 < e {
		d = r
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(o+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = U + 4
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 4095 < V {
		goto c
	}
	W = V << 2
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(I+W))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(W+o))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = aA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = X
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(X < A)|base.B2i32(4095 < A) != 0 {
		goto c
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = A << (uint(Y) % 32)
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB + Y
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	if uint32(Z) <= uint32(v) {
		goto p
	}
	aa = Z - 4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(aa)))
	d = aC
	goto a
q:
	d = c
	goto a
r:
	K = 4096
	L = K - c
	if uint32(L) <= uint32(K) {
		goto x
	}
	N = 0
y:
	f = 0
	p = o
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == c {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p-16384))) = 0
	f = f + 1
	p = p + 4
	goto z
x:
	N = L
	goto y
A:
	w = c
	q = l1 + c<<2 + 16420
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != N+f {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = v
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c << (uint(P) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 2
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = am + P
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	m.StepsLeft = b - 1
	x = Fn7989(m, l0, J, Q, 0, l4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = x
	d = x
	goto a
C:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	*(*int32)(unsafe.Add(a, uint32(q-16384))) = O
	w = w + 1
	q = q + 4
	goto B
s:
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ap == 0 {
		goto d
	}
D:
	d = -2
	goto a
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aq = Fn7985(m, l0, s, l4)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if 0 < aq {
		goto d
	}
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = y + 4
	at = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = au
	goto u
w:
	if 4095 < e {
		d = r
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	if z == G {
		d = r
		goto a
	}
	S = e << 2
	aw = *(*int32)(unsafe.Add(a, uint32(o+S)))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = z + 4
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(S+I)))
	e = ax
	goto v
}
func Fn8115(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, av, c, aw, U, ax, x, n, ay, az, y, aA, V, W, G, H int32
	var X, Y, aB, aC, Z, z, aa, A, ab, aD, I, ac, J, aE, aF, ad int32
	var aG, aH, aI, K, aJ, aK, ae, aL, aM, L, af, aN, aO, aP, aQ, N int32
	var aR, aS, ag, aT, aU, O, aV, ah, ai, aW, aX, h, i, j, k, l int32
	var aY, aZ, d, o, s, p, t, a0, e, q, g, r, u, v, w, aj int32
	var B, ak, al, P, am, C, an, Q, R, ao, D, ap, S, aq, E, T int32
	var ar, F, as, at, au int32
	f = 0
	av = m.G0
	c = av - 32
	m.G0 = c
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aw != 6 {
		goto k
	}
	x = l0 + 48
	n = *(*int32)(unsafe.Add(b, _consts[97]))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ay == 8 {
		goto l
	}
	I = n
m:
	ac = 1
	if I != 0 {
		goto n
	}
	h = 18
	i = f
	j = ac
	k = x
	l = 9
a:
	m.StepsLeft = a - 1
	Fn672(m, l, j, i, h, k)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
o:
	m.G0 = c + 32
	m.StepsLeft = a
	return
f:
	o = *(*int32)(unsafe.Add(b, uint32(c)+28))
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	p = *(*int32)(unsafe.Add(b, uint32(c)+24))
	t = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(b, uint32(x)))
	e = *(*int32)(unsafe.Add(b, uint32(a0-40)))
	q = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[98])))
	if base.B2i32(o != s)|base.B2i32(p != t)|base.B2i32(q != 1) == 0 {
		goto p
	}
	if s < o {
		goto q
	}
	g = o
r:
	if o < s {
		goto s
	}
	r = o
t:
	if t < p {
		goto u
	}
	u = p
v:
	if p < t {
		goto w
	}
	v = p
x:
	if 2 <= q {
		goto y
	}
	if base.B2i32(o != s)&base.B2i32(p != t) == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	Fn7730(m, e, g, u, r, u, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7730(m, e, g, v, r, v, d)
	b = m.M
	a = m.StepsLeft
	as = 1
	at = u + as
	au = v - as
	m.StepsLeft = a - 1
	Fn7730(m, e, g, at, g, au, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7730(m, e, r, at, r, au, d)
	b = m.M
	a = m.StepsLeft
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto o
A:
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = aZ
	goto f
k:
	U = 6
	m.StepsLeft = a - 1
	Fn671(m, U, U)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		h = 0
		i = f
		j = f
		k = f
		l = 1
		goto a
	}
b:
	m.StepsLeft = a
	return
g:
	K = l0 + 80
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if aJ == 4 {
		goto B
	}
	ae = 3
	m.StepsLeft = a - 1
	aL = Fn696(m, K, c+24, ae)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL != 0 {
		goto h
	}
	h = 0
	i = f
	j = ae
	k = K
	l = 9
	goto a
n:
	aI = *(*int32)(unsafe.Add(b, uint32(I)+4))
	h = 0
	i = aI + 16
	j = ac
	k = x
	l = 3
	goto a
d:
	J = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aE == 4 {
		goto C
	}
	ad = 2
	m.StepsLeft = a - 1
	aG = Fn696(m, J, c+28, ad)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto g
	}
	h = 0
	i = f
	j = ad
	k = J
	l = 9
	goto a
l:
	if n == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(b, uint32(x)))
	y = *(*int32)(unsafe.Add(b, uint32(az)+16))
	if y == n {
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(n)+16)))
	if aA&1 != 0 {
		goto D
	}
	Z = y
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	aa = base.B2i32(z == n)
	if z == n {
		A = aa
		goto e
	}
	if z != 0 {
		Z = z
		goto E
	}
	A = aa
e:
	ab = A
F:
	if ab != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(b, _consts[97]))
	I = aD
	goto m
D:
	V = *(*int32)(unsafe.Add(b, uint32(y)+272))
	if V == 0 {
		goto G
	}
	W = V + 1
	G = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = W - 1
	X = 0
	Y = base.B2i32(H != X)
	if H == X {
		A = Y
		goto e
	}
	aB = *(*int32)(unsafe.Add(b, uint32(y)+288))
	aC = *(*int32)(unsafe.Add(b, uint32(aB+G)))
	if aC != n {
		W = H
		G = G + 4
		goto H
	}
	A = Y
	goto e
G:
	ab = 0
	goto F
C:
	aF = *(*int32)(unsafe.Add(b, uint32(J)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = aF
	goto g
h:
	L = l0 + 96
	af = 4
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if aN == af {
		goto I
	}
	m.StepsLeft = a - 1
	aP = Fn696(m, L, c+20, 4)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP != 0 {
		goto i
	}
	h = 0
	i = f
	j = af
	k = L
	l = 9
	goto a
B:
	aK = *(*int32)(unsafe.Add(b, uint32(K)))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = aK
	goto h
i:
	N = l0 + 112
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if aR == 4 {
		goto J
	}
	ag = 5
	m.StepsLeft = a - 1
	aT = Fn696(m, N, c+16, ag)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT != 0 {
		goto j
	}
	h = 0
	i = f
	j = ag
	k = N
	l = 9
	goto a
I:
	aO = *(*int32)(unsafe.Add(b, uint32(L)))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = aO
	goto i
j:
	O = l0 + 128
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if aV == 4 {
		goto K
	}
	ai = 6
	m.StepsLeft = a - 1
	aW = Fn696(m, O, c+12, ai)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto A
	}
	h = 0
	i = f
	j = ai
	k = O
	l = 9
	goto a
J:
	aS = *(*int32)(unsafe.Add(b, uint32(N)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aS
	goto j
K:
	ah = *(*int32)(unsafe.Add(b, uint32(O)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = ah
	d = ah
	goto f
p:
	m.StepsLeft = a - 1
	Fn7725(m, e, o, p, d)
	b = m.M
	a = m.StepsLeft
	goto c
q:
	g = s
	goto r
s:
	r = s
	goto t
u:
	u = t
	goto v
w:
	v = t
	goto x
y:
	w = int32(uint32(q) >> 1)
	aj = g - w
	B = r + w
	ak = u - w
	al = ak + q
	P = al
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ak < P {
		goto M
	}
	an = w + v
	Q = an - q
	R = Q
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if R < an {
		goto O
	}
	ap = al - 1
	S = ap
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if S < Q {
		goto Q
	}
	T = ap
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q <= T {
		goto c
	}
	ar = T + 1
	F = B - q
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B <= F-1 {
		T = ar
		goto R
	}
	m.StepsLeft = a - 1
	Fn7725(m, e, F, ar, d)
	b = m.M
	a = m.StepsLeft
	F = F + 1
	goto S
M:
	am = P - 1
	C = aj
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B <= C-1 {
		P = am
		goto L
	}
	m.StepsLeft = a - 1
	Fn7725(m, e, C, am, d)
	b = m.M
	a = m.StepsLeft
	C = C + 1
	goto T
O:
	ao = R + 1
	D = g - w
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B <= D-1 {
		R = ao
		goto N
	}
	m.StepsLeft = a - 1
	Fn7725(m, e, D, ao, d)
	b = m.M
	a = m.StepsLeft
	D = D + 1
	goto U
Q:
	aq = S + 1
	E = g - w
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aj+q <= E-1 {
		S = aq
		goto P
	}
	m.StepsLeft = a - 1
	Fn7725(m, e, E, aq, d)
	b = m.M
	a = m.StepsLeft
	E = E + 1
	goto V
z:
	m.StepsLeft = a - 1
	Fn7730(m, e, g, u, r, v, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn8479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, b, H, I, w, J, K, l, n, f, d, x, y, L, i, e int32
	var z, N, O, P, Q, R, S, T, U, V, A, W, X, Y, Z, o int32
	var aa, ab, p, ac, ad, ae, af, q, ag, ah, r, ai, g, aj, ak, al int32
	var am, s, an, ao, B, j, C, ap, aq, ar, as, at, au, D, E, k int32
	var F, av, aw, ax, ay, t, az, aA, u, h, aB, aC, aD, v, aE, aF int32
	var aG, aH int32
	G = m.G0
	b = G - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	w = l1 << 1
	m.StepsLeft = c - 1
	J = Fn8421(m, l2, b+12, b+8, w)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	l = l0
	n = l1
	f = w + 2
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n != 0 {
		goto j
	}
	if l3 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	aC = Fn8421(m, l2, b+12, b+8, 3)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = 66
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(aE)
	aF = 10267
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 3
f:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aH
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(d) <= 1119 {
		goto k
	}
	if d == 8254 {
		z = 126
		goto l
	}
	x = d << 1
	if uint32(d+-8192) <= 4351 {
		i = x + 10905232
		goto e
	}
	if uint32(d-19968) <= 20991 {
		i = x + 10890384
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(d) < uint32(y) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(L) <= uint32(d) {
		goto g
	}
	i = (d-y)<<1 + 10972304
e:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if e != 0 {
		goto m
	}
g:
	switch d - 65504 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	if d == 0 {
		goto q
	}
	if d != 165 {
		goto r
	}
	z = 92
l:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N != 1 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = O
t:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(z)
	h = u + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
u:
	l = l + 4
	n = n - 1
	f = f - 2
	goto i
s:
	m.StepsLeft = c - 1
	ax = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = 74
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(az)
	aA = 10267
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	u = t + 3
	goto t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 4 {
		goto w
	}
	m.StepsLeft = c - 1
	at = Fn8421(m, l2, b+12, b+8, f+2)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(D))) = 1143481371
	E = 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = E
	k = D + E
x:
	F = 127
	av = e & F
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(av)
	aw = int32(uint32(e)>>8) & F
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aw)
	h = k + 2
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 3 {
		goto y
	}
	m.StepsLeft = c - 1
	al = Fn8421(m, l2, b+12, b+8, f+1)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = 66
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(an)
	ao = 9243
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ao)
	B = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B
	j = s + B
z:
	C = 127
	ap = g & C
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ap)
	aq = int32(uint32(g)>>8) & C
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aq)
	h = j + 2
	goto d
A:
	if uint32((e-161)&65535) <= 62 {
		goto B
	}
	if 32895 < uint32(e) {
		goto v
	}
	g = e
	goto c
h:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Y = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = 66
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(aa)
	ab = 10267
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	p = o + 3
D:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(A)
	h = p + 1
	goto d
m:
	if 127 < uint32(e) {
		goto A
	}
	A = e
	goto h
E:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Q
	m.StepsLeft = c - 1
	Fn8668(m, d, 4530, l2)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	m.StepsLeft = c - 1
	U = Fn8421(m, l2, b+12, b+8, f-4)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto u
	}
	goto b
p:
	g = 8780
	goto c
o:
	g = 8562
	goto c
n:
	g = 8561
	goto c
r:
	if d == 65340 {
		goto F
	}
	if d != 65293 {
		goto G
	}
	g = 8541
	goto c
k:
	i = d<<1 + 10919376
	goto e
q:
	A = 0
	goto h
F:
	g = 8512
	goto c
G:
	if d != 8741 {
		goto E
	}
	g = 8514
	goto c
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = X
	goto D
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 2 {
		goto H
	}
	m.StepsLeft = c - 1
	ae = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = 73
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(ag)
	ah = 10267
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	r = q + 3
I:
	ai = e & 127
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ai)
	h = r + 1
	goto d
H:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = ad
	goto I
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = ak
	goto z
w:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = as
	goto x
}
func Fn8480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b, D, E, u, F, G, l, n, e, d, v, w, H, h, f int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, x, X int32
	var Y, Z, aa, o, ab, ac, p, g, ad, ae, af, ag, q, ah, ai, y int32
	var i, z, aj, ak, al, am, an, ao, A, B, j, ap, aq, ar, as, at int32
	var au, r, av, aw, s, ax, k, ay, az, aA, t, aB, aC, aD, aE int32
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	u = l1 << 1
	m.StepsLeft = c - 1
	F = Fn8421(m, l2, b+12, b+8, u)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	l = l0
	n = l1
	e = u + 2
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n != 0 {
		goto k
	}
	if l3 == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	az = Fn8421(m, l2, b+12, b+8, 3)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = 66
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(aB)
	aC = 10267
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 3
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aE
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
k:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(d) <= 1119 {
		goto l
	}
	v = d << 1
	if uint32(d+-8192) <= 4351 {
		h = v + 10905232
		goto d
	}
	if uint32(d-19968) <= 20991 {
		h = v + 10890384
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(d) < uint32(w) {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(H) <= uint32(d) {
		goto g
	}
	h = (d-w)<<1 + 10972304
d:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if f != 0 {
		goto m
	}
g:
	switch d - 65504 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	if d == 0 {
		goto q
	}
	if d == 165 {
		goto r
	}
	if d == 65340 {
		goto s
	}
	if d != 65293 {
		goto t
	}
	g = 8541
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 3 {
		goto u
	}
	m.StepsLeft = c - 1
	af = Fn8421(m, l2, b+12, b+8, e+1)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = 66
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(ah)
	ai = 9243
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ai)
	y = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	i = q + y
v:
	z = 127
	aj = g & z
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aj)
	ak = int32(uint32(g)>>8) & z
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ak)
	k = i + 2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
h:
	l = l + 4
	n = n - 1
	e = e - 2
	goto j
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 1 {
		goto w
	}
	m.StepsLeft = c - 1
	at = Fn8421(m, l2, b+12, b+8, e)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = 74
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(av)
	aw = 10267
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	s = r + 3
x:
	ax = 92
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ax)
	k = s + 1
	goto e
y:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 4 {
		goto z
	}
	m.StepsLeft = c - 1
	an = Fn8421(m, l2, b+12, b+8, e+2)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(A))) = 1143481371
	B = 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B
	j = A + B
A:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ap)
	aq = f & 127
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(aq)
	k = j + 2
	goto e
B:
	if 32895 < uint32(f) {
		goto y
	}
	g = f
	goto c
i:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Z = Fn8421(m, l2, b+12, b+8, e)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = 66
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(ab)
	ac = 10267
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	p = o + 3
D:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(x)
	k = p + 1
	goto e
m:
	if base.B2i32(uint32(f) <= 32896)&base.B2i32(8352 < uint32((f-128)&65535)) == 0 {
		goto E
	}
	if 127 < uint32(f) {
		goto B
	}
	x = f
	goto i
l:
	h = d<<1 + 10919376
	goto d
F:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = J
	m.StepsLeft = c - 1
	Fn8668(m, d, 4530, l2)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	m.StepsLeft = c - 1
	O = Fn8421(m, l2, b+12, b+8, e-4)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto h
	}
	goto b
p:
	g = 8780
	goto c
o:
	g = 8562
	goto c
n:
	g = 8561
	goto c
q:
	x = 0
	goto i
s:
	g = 8512
	goto c
t:
	if d != 8741 {
		goto F
	}
	g = 8514
	goto c
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = R
	m.StepsLeft = c - 1
	Fn8668(m, d, 4530, l2)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	m.StepsLeft = c - 1
	V = Fn8421(m, l2, b+12, b+8, e-4)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto h
	}
	goto b
C:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = Y
	goto D
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = ae
	goto v
z:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = am
	goto A
w:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = as
	goto x
}
func Fn8519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, d, as, at, au, av, Q, R, f, g, w, c, S, aw, i, x int32
	var ax, T, U, V, y, ay, W, X, z, A, Y, Z, az, aA, j, k int32
	var l, n, aa, aB, aC, aD, B, h, C, ab, ac, D, ad, o, E, ae int32
	var F, aE, aF, p, aG, aH, q, af, G, ag, r, ah, H, ai, I, aI int32
	var J, aj, K, ak, s, al, L, am, N, aJ, e, an, aK, aL, aM, aN int32
	var aO, aP, aQ, ao, aR, aS, O, aT, t, aU, aV, P, ap, aW, aX, aY int32
	var aZ, a0, u, a1, aq, a2, a3, v int32
	ar = m.G0
	d = ar - 16
	m.G0 = d
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	m.StepsLeft = b - 1
	au = Fn8421(m, l2, d+12, d+8, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q != 0 {
		goto p
	}
	R = 0
q:
	f = l0
	g = l1
	w = R
	c = Q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto r
	}
	if base.B2i32(base.B2i32(c == 230)|base.B2i32(uint32(c-12363) < 9)|(base.B2i32(c == 12791)|base.B2i32(uint32(c-596) < 150)) == 0)&base.B2i32(29 < uint32(c-12459)) != 0 {
		j = f
		k = g
		goto e
	}
	i = 0
	x = 11243392
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == -25 {
		j = f
		k = g
		goto e
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if ax == c {
		goto t
	}
	i = i - 1
	x = x + 4
	goto s
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
u:
	R = 1
	goto q
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto u
f:
	ab = C & 65535
	if ab|base.B2i32(12287 < uint32(c-7680)) != 0 {
		q = ab
		goto g
	}
	ac = 0
	D = 409
	ad = ac
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = ad
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D <= o {
		goto x
	}
	E = o + (D - 1)
	ae = 1
	F = E >> (uint(ae) % 32)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(E&2147483646<<(uint(ae)%32))+uint32(_consts[101]))))
	if uint32(c) < uint32(aE) {
		goto y
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1|2)+uint32(_consts[101]))))
	if uint32(c&65535) <= uint32(aF) {
		p = F
		goto j
	}
	o = F + 1
	goto w
e:
	l = 11267408
	n = -20
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(c) < uint32(aa) {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(aB) < uint32(c) {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+(c-aa)<<1))))
	B = j
	h = k
	C = aD
	goto f
l:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aA
	goto b
r:
	if g == 0 {
		goto l
	}
	S = 1
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	f = f + 4
	g = g - S
	w = S
	c = aw
	goto i
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	goto l
t:
	if g == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = 2
	y = (base.B2i32(c == 596)|base.B2i32(c == 652)|base.B2i32(uint32(c-601) < uint32(V)))&base.B2i32(U == 769) - i
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(V)%32))+uint32(_consts[103]))))
	if U == ay {
		goto D
	}
	W = y
E:
	z = f
	A = g
	Y = W<<1 + 11267344
F:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if Z != 0 {
		B = z
		h = A
		C = Z
		goto f
	}
	j = z
	k = A
	goto e
D:
	X = 1
	z = f + 4
	A = g - X
	Y = y<<(uint(X)%32) + 11243328
	goto F
C:
	T = 0
	if l3 == T {
		goto B
	}
	W = T - i
	goto E
A:
	B = j
	h = k
	C = 0
	goto f
k:
	l = l + 8
	n = n + 4
	goto z
g:
	if base.B2i32(42663 < uint32(c-131083))|q == 0 {
		goto G
	}
	J = q
H:
	if J != 0 {
		e = J
		goto c
	}
I:
	switch c - 65093 {
	case 0:
		t = 9022
		goto h
	case 1:
		goto J
	default:
	}
	aj = 0
	if 191 < uint32(c-63773) {
		e = aj
		goto c
	}
	K = 7
	ak = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ak
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K <= s {
		goto M
	}
	al = s + (K - 1)
	L = int32(uint32(al) >> 1)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al&-2)+uint32(_consts[104]))))
	if c < am {
		goto N
	}
	if uint32(c) <= uint32(am) {
		N = L
		goto m
	}
	s = L + 1
	goto L
O:
	if p < 0 {
		q = ac
		goto g
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[105]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[101]))))
	q = c + aG - aH
	goto g
j:
	goto O
x:
	p = -1
	goto j
y:
	D = F
	ad = o
	goto v
n:
	f = B
	g = h
	w = 0
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	goto n
P:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>7)&510)+uint32(_consts[106]))))
	m.StepsLeft = b - 1
	aZ = Fn8421(m, l2, d+12, d+8, h+3)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = 143
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a1)
	aq = 128
	a2 = e | aq
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(a2)
	a3 = aY + 33 | aq
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(a3)
	v = u + 3
	goto d
h:
	m.StepsLeft = b - 1
	aU = Fn8421(m, l2, d+12, d+8, h+2)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = 128
	aW = t ^ ap
	*(*uint8)(unsafe.Add(a, uint32(P)+1)) = uint8(aW)
	aX = int32(uint32(t)>>8) | ap
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aX)
	v = P + 2
	goto d
c:
	an = 0
	if base.B2i32(c == an)|e == an {
		goto Q
	}
	if uint32(e) <= 127 {
		goto R
	}
	if uint32(e) <= 255 {
		goto S
	}
	if 32511 < uint32(e) {
		goto P
	}
	t = e
	goto h
G:
	af = c - 131072
	G = 303
	ag = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ag
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G <= r {
		goto V
	}
	ah = r + (G - 1)
	H = int32(uint32(ah) >> 1)
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah&-2)+uint32(_consts[107]))))
	if af < ai {
		goto W
	}
	if uint32(af) <= uint32(ai) {
		I = H
		goto o
	}
	r = H + 1
	goto U
X:
	if I < 0 {
		goto I
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[108]))))
	J = aI
	goto H
o:
	goto X
V:
	I = -1
	goto o
W:
	G = H
	ag = r
	goto T
J:
	t = 9021
	goto h
Y:
	if N < 0 {
		e = aj
		goto c
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[109]))))
	e = aJ
	goto c
m:
	goto Y
M:
	N = -1
	goto m
N:
	K = L
	ak = s
	goto K
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aL
	m.StepsLeft = b - 1
	Fn8668(m, c, 4545, l2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO
	m.StepsLeft = b - 1
	aP = Fn8421(m, l2, d+12, d+8, h)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto n
	}
	goto b
R:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(e)
	v = ao + 1
	goto d
S:
	m.StepsLeft = b - 1
	aR = Fn8421(m, l2, d+12, d+8, h+2)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(O)+1)) = uint8(e)
	aT = 142
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aT)
	v = O + 2
	goto d
}
func Fn8537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	c := m.M
	var y, R, o, k, g, t, h, l, j, e, z, A, d, B, C, i int32
	var D, r, u, E, s, v, F, w, S, T, G, U, H, I, J, K int32
	var L, p, n, V, W, N, X, q, a, b, O, P, Q, x int32
	y = *(*int32)(unsafe.Add(c, uint32(l0)))
	R = *(*int32)(unsafe.Add(c, uint32(l1)))
	o = y + R
	k = l2
	g = y
j:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(o) <= uint32(g))|base.B2i32(uint32(l2+l3<<2) <= uint32(k)) == 0 {
		goto k
	}
	Q = k
	x = g
l:
	*(*int32)(unsafe.Add(c, uint32(l1))) = o - x
	*(*int32)(unsafe.Add(c, uint32(l0))) = x
	m.StepsLeft = f
	return (Q - l2) >> 2
k:
	t = g + 1
	h = int32(*(*int8)(unsafe.Add(c, uint32(g))))
	l = h & 255
	if 0 <= h {
		a = t
		b = l
		goto a
	}
	if base.B2i32(l == 128)|base.B2i32(l == 255) != 0 {
		q = t
		goto b
	}
	if t == o {
		goto m
	}
	j = g + 2
	e = int32(*(*uint8)(unsafe.Add(c, uint32(g)+1)))
	if 4294967173 <= uint32(h) {
		goto n
	}
	if uint32(e) < 48 {
		goto f
	}
o:
	if 57 < uint32(e) {
		goto d
	}
	if uint32(o) <= uint32(j) {
		goto p
	}
	z = g + 3
	A = int32(*(*uint8)(unsafe.Add(c, uint32(g)+2)))
	if base.B2i32(uint32(o) <= uint32(z))|base.B2i32(125 < uint32((A+127)&255)) != 0 {
		q = z
		goto b
	}
	d = g + 4
	B = int32(*(*uint8)(unsafe.Add(c, uint32(g)+3)))
	if 9 < uint32((B-48)&255) {
		q = d
		goto b
	}
	C = 10
	i = ((l*C+e)*126+A)*C + B
	if uint32((h+112)&255) <= 83 {
		goto q
	}
	switch i - 1726294 {
	case 0:
		a = d
		b = 59277
		goto a
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if uint32(i-1726297) <= 6 {
		goto t
	}
	switch i - 1706275 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if i != 1694675 {
		goto w
	}
	a = d
	b = 59335
a:
	*(*int32)(unsafe.Add(c, uint32(k))) = b
	k = k + 4
	g = a
	goto j
g:
	Q = O
	x = P
	goto l
b:
	a = q
	b = -1
	goto a
m:
	*(*int32)(unsafe.Add(c, uint32(k))) = -1
	O = k + 4
	P = o
	goto g
e:
	I = 255
	J = e + -64
	if base.B2i32(e == 127)|base.B2i32(6 < uint32((h+95)&I))|base.B2i32(96 < uint32(J&I)) == 0 {
		goto x
	}
	if base.B2i32(e == 127)|base.B2i32(190 < uint32(J&255)) != 0 {
		q = j
		goto b
	}
	L = l*192 + e
	p = L - 24832
	if uint32(p) < 6443 {
		goto c
	}
	n = L - 24768
	if uint32(p) <= 7870 {
		goto y
	}
	if uint32(p) < 16698 {
		goto c
	}
	if uint32(p) <= 16702 {
		goto z
	}
	if 80 < uint32(n-24080) {
		goto c
	}
	N = int32(*(*uint16)(unsafe.Add(c, uint32(n<<1)+uint32(_consts[110]))))
	if N != 0 {
		a = j
		b = N
		goto a
	}
c:
	if base.B2i32(base.B2i32(uint32(h) < 4294967210)|base.B2i32(uint32((h+80)&255) < 72) == 0)&base.B2i32(160 < uint32(e)) != 0 {
		q = j
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(c, uint32(p<<1)+uint32(_consts[111]))))
	a = j
	b = X
	goto a
h:
	if 4294967287 < uint32(h) {
		goto A
	}
	H = -170
B:
	a = j
	b = (H+l)*94 + e + 57183
	goto a
C:
	if uint32((e+1)&255) < 162 {
		goto e
	}
	goto h
f:
	if uint32(h) < 4294967288 {
		goto e
	}
	if 162 <= uint32((e+1)&255) {
		goto h
	}
	goto e
d:
	if uint32((h+86)&255) < 6 {
		goto C
	}
	goto f
n:
	if 83 < uint32((h+112)&255) {
		goto d
	}
	if 47 < uint32(e) {
		goto o
	}
	goto d
p:
	*(*int32)(unsafe.Add(c, uint32(k))) = -1
	O = k + 4
	P = j
	goto g
q:
	if 2924793 < uint32(i) {
		goto D
	}
	D = i - 1810682
E:
	a = d
	b = D
	goto a
D:
	D = -1
	goto E
r:
	a = d
	b = 59279
	goto a
s:
	a = d
	b = 59278
	goto a
t:
	a = d
	b = i - 1667017
	goto a
w:
	if uint32(i-1706277) <= 1 {
		goto F
	}
	switch i - 1706279 {
	case 0:
		a = d
		b = 59442
		goto a
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
	}
	r = i - 1687218
	if 39419 < uint32(r) {
		q = d
		goto b
	}
	u = 206
	E = 0
J:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	s = E
K:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if u <= s {
		goto L
	}
	v = s + (u - 1)
	F = 1
	w = v >> (uint(F) % 32)
	S = int32(*(*uint16)(unsafe.Add(c, uint32(v&2147483646<<(uint(F)%32))+uint32(_consts[112]))))
	if uint32(r) < uint32(S) {
		goto M
	}
	T = int32(*(*uint16)(unsafe.Add(c, uint32(v<<1|2)+uint32(_consts[112]))))
	if uint32(r&65535) <= uint32(T) {
		G = w
		goto i
	}
	s = w + 1
	goto K
v:
	a = d
	b = 59430
	goto a
u:
	a = d
	b = 59422
	goto a
F:
	a = d
	b = i - 1646842
	goto a
I:
	a = d
	b = 59492
	goto a
H:
	a = d
	b = 59476
	goto a
G:
	a = d
	b = 59459
	goto a
N:
	U = int32(*(*uint16)(unsafe.Add(c, uint32(G<<1)+uint32(_consts[113]))))
	a = d
	b = r + U
	goto a
i:
	goto N
L:
	G = -1
	goto i
M:
	u = w
	E = s
	goto J
A:
	H = -242
	goto B
x:
	if base.I32_extend8_s(e) < 0 {
		goto O
	}
	K = -64
P:
	a = j
	b = l*96 + e + K + 43110
	goto a
O:
	K = -65
	goto P
y:
	if base.B2i32(n == 6563)|base.B2i32(n == 7679)|(base.B2i32(p == 7807)|base.B2i32(4294967282 < uint32(n-7830))) != 0 {
		goto c
	}
	V = int32(*(*uint16)(unsafe.Add(c, uint32(n<<1)+uint32(_consts[114]))))
	a = j
	b = V
	goto a
z:
	W = int32(*(*uint16)(unsafe.Add(c, uint32(n<<1)+uint32(_consts[115]))))
	a = j
	b = W
	goto a
}
func Fn8558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, c, C, D, E, F, G, H, I, J, k, K, L, N int32
	var O, r, P, s, h, f, Q, R, S, T, t, g, u, v, l, U int32
	var V, W, X, w, Y, Z, aa, ab, x, ac, ad, ae, af, n, ag, ah int32
	var ai, aj, ak, al, am, an, y, i, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, o, aA, aB, aC, aD, aE, aF, aG, aH, aI, z, e int32
	var aJ, aK, aL, aM, A, aN, aO, aP, B, aQ, aR, aS, d int32
	j = l0 - 66
	p = l0 & -3
	q = l0 + -64
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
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
	default:
	}
	switch l0 - 14 {
	case 0:
		e = 32
		goto c
	case 1:
		goto o
	default:
	}
	if l0 != 27 {
		goto p
	}
	e = c + 2
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
d:
	d = 0
b:
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b
	return -1
h:
	if uint32(l0) <= 127 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-161) <= 62 {
		goto r
	}
	B = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	aR = m.T0[A].(func(*base.Module, int32, int32) int32)(m, B, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR < 0 {
		d = B
		goto b
	}
	goto d
s:
	if p == 64 {
		goto t
	}
	z = 144
u:
	e = z
	goto c
v:
	aI = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[116])))
	e = aI
	goto c
n:
	if base.B2i32(uint32(j) < 9)&int32(base.Ui32(int32(449))>>(uint(j)%32)) == 0 {
		goto w
	}
	goto v
m:
	if int32(1)<<(uint(q)%32)&21 != 0 {
		goto x
	}
	y = 1
y:
	if y == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	i = -1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 0 {
		d = i
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, 36, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 0 {
		d = i
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, 40, aw)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 <= ay {
		goto f
	}
	d = i
	goto b
l:
	if p == 64 {
		goto z
	}
	if base.B2i32(l0 != 40) == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	n = -1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, ag)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 0 {
		d = n
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, 36, ak)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if 0 <= am {
		goto f
	}
	d = n
	goto b
k:
	switch l0 - 36 {
	case 0:
		goto B
	default:
	case 4:
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	x = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, x, ac)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 <= ae {
		goto f
	}
	d = x
	goto b
j:
	r = c & -16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = r
	if uint32(l0-33) <= 93 {
		goto D
	}
	w = -1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, w, Y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 <= aa {
		goto d
	}
	d = w
	goto b
p:
	if base.B2i32(l0 != 92)|base.B2i32(c != 16) == 0 {
		goto E
	}
	if base.B2i32(l0 != 126)|base.B2i32(c != 16) == 0 {
		goto F
	}
	k = l0 - 33
	if base.B2i32(c != 32)|base.B2i32(62 < uint32(k)) == 0 {
		goto G
	}
	if c != 128 {
		goto H
	}
	if 118 < uint32(k) {
		goto h
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	e = c + 1
	goto c
o:
	e = 0
	goto c
E:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, 165, C)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 <= E {
		goto d
	}
	goto e
a:
	m.StepsLeft = b
	return 0
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, 8254, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		goto e
	}
	goto d
G:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0+65344, K)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		goto e
	}
	goto d
H:
	if 118 < uint32(k) {
		goto h
	}
	if c == 144 {
		goto I
	}
	goto h
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + P*94
	h = s - 3135
	if r == 128 {
		goto J
	}
	if uint32(h) <= 7210 {
		goto K
	}
L:
	l = -1
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l, U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		goto e
	}
	goto d
J:
	f = s - 3102
	if uint32(f-1161) <= 93 {
		goto M
	}
	if uint32(h) <= 7807 {
		goto N
	}
	if uint32(f-8305) <= 375 {
		goto O
	}
	if uint32(f-10749) <= 387 {
		goto P
	}
	if uint32(f-8869) < 1880 {
		goto Q
	}
	t = 0
R:
	g = t
g:
	if g <= 0 {
		goto S
	}
	u = g
T:
	l = u
	goto i
M:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[117]))))
	g = Q
	goto g
N:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[118]))))
	g = R
	goto g
O:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[119]))))
	g = S
	goto g
P:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[120]))))
	g = T
	goto g
Q:
	t = f + 48475
	goto R
S:
	u = -1
	goto T
K:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[121]))))
	if v != 0 {
		l = v
		goto i
	}
	goto L
C:
	e = c + 3
	goto c
B:
	e = c + 1
	goto c
z:
	e = 128
	goto c
A:
	e = c + 1
	goto c
x:
	y = base.B2i32(4 < uint32(q))
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	o = -1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, o, aA)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 0 {
		d = o
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, 40, aE)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 0 <= aG {
		goto f
	}
	d = o
	goto b
t:
	z = 128
	goto u
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL < 0 {
		goto e
	}
	goto d
r:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	aO = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0+65216, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		goto e
	}
	goto d
	goto d
}
func Fn8560(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, D, g, v, i, E, j, w, k, h, l, F, f, n, G int32
	var x, y, z, A, H, I, e, J, o, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, d, ab, p, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, B, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, C, ay, q, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, r, aP, s, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, c int32
	if uint32(l0) <= 1119 {
		g = l0<<1 + 10919376
		goto f
	}
	if l0 == 8254 {
		goto p
	}
	t = l0 << 1
	if uint32(l0+-8192) <= 4351 {
		g = t + 10905232
		goto f
	}
	if uint32(l0-19968) <= 20991 {
		g = t + 10890384
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[99]))
	if l0 < u {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	if D <= l0 {
		goto h
	}
	g = (l0-u)<<1 + 10972304
f:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if v != 0 {
		j = v
		goto i
	}
q:
	switch l0 - 65504 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if l0 == 165 {
		goto u
	}
	if l0 == 65340 {
		goto v
	}
	if l0 != 65293 {
		goto w
	}
	d = 8541
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ab<<8 != 512 {
		goto x
	}
y:
	B = -1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8), ao)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 0 {
		c = B
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d&255, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 <= au {
		goto d
	}
	c = B
b:
	m.StepsLeft = b
	return c
d:
	c = 0
	goto b
e:
	m.StepsLeft = b
	return -1
g:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if aP<<8 != 1024 {
		goto z
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1024
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, r&127, a2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if 0 <= a4 {
		goto d
	}
	goto e
k:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ay != 0 {
		goto A
	}
B:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, C, aL)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if 0 <= aN {
		goto d
	}
	goto e
l:
	C = 0
	goto k
C:
	if 65535 < uint32(e) {
		r = e
		goto g
	}
	m.StepsLeft = b - 1
	aw = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 0 {
		goto e
	}
	goto d
m:
	if uint32(e-160) <= 63 {
		goto D
	}
	if 37502 < uint32(e) {
		goto C
	}
	d = e
	goto c
n:
	h = 11553
	l = 10972768
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 11647 {
		goto F
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if l0 == F {
		A = h
		goto o
	}
	h = h + 1
	l = l + 2
	goto E
i:
	w = 32896
	if j&w == w {
		goto n
	}
	k = j & 65535
	if 127 < uint32(k) {
		e = k
		goto m
	}
	C = k
	goto k
h:
	i = l0 - 57344
	if 1879 < uint32(i) {
		goto q
	}
	E = base.I32_div_u_s(i&65535, int32(94))
	j = E*162 + i + 32545
	goto i
p:
	r = 65662
	goto g
t:
	d = 8780
	goto c
s:
	d = 8562
	goto c
r:
	d = 8561
	goto c
u:
	r = 65628
	goto g
v:
	d = 8512
	goto c
w:
	if l0 != 8741 {
		goto n
	}
	d = 8514
	goto c
G:
	if l0 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	H = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		goto e
	}
	goto d
o:
	if l0 != 0 {
		e = A
		goto m
	}
	goto l
F:
	f = 0
	n = 10973296
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 376 {
		goto G
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if G == l0 {
		x = 65535
		y = 94
		z = base.I32_div_u_s(f&x, y)
		A = (f - z*y + z<<8 + 31009) & x
		goto o
	}
	f = f + 1
	n = n + 2
	goto H
a:
	m.StepsLeft = b
	return 0
D:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if J<<8 != 1280 {
		goto I
	}
J:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e-128, X)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		goto e
	}
	goto d
I:
	o = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, 27, K)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		c = o
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, 40, P)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		c = o
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, 73, T)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 0 {
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1280
	goto J
x:
	p = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, 27, ac)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae < 0 {
		c = p
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, 36, ag)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 0 {
		c = p
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, 66, ak)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am < 0 {
		c = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	goto y
A:
	q = -1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, 27, az)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB < 0 {
		c = q
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, 40, aD)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		c = q
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, 66, aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		c = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto B
z:
	s = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, 27, aQ)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS < 0 {
		c = s
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, 40, aU)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		c = s
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, 74, aY)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		c = s
		goto b
	}
	goto j
	goto j
}
func Fn8565(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, u, D, f, v, l, E, n, w, g, o, F, e, p, G, x int32
	var h, y, z, q, i, d, H, r, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, s, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, A, am, an, ao, ap, aq, ar, as, at, au int32
	var j, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, B, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, C, aV, t, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, c int32
	k = l0 << 1
	if uint32(l0) <= 1119 {
		f = k + 10919376
		goto e
	}
	if uint32(l0+-8192) <= 4351 {
		f = k + 10905232
		goto e
	}
	if uint32(l0-19968) <= 20991 {
		f = k + 10890384
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[99]))
	if l0 < u {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	if D <= l0 {
		goto g
	}
	f = (l0-u)<<1 + 10972304
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if v != 0 {
		n = v
		goto h
	}
q:
	switch l0 - 65504 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if l0 == 165 {
		goto u
	}
	if l0 == 8741 {
		goto v
	}
	if l0 != 65293 {
		goto w
	}
	d = 8541
c:
	if uint32(d-161) <= 62 {
		goto x
	}
	if uint32(d) <= 32382 {
		goto y
	}
	if 37502 < uint32(d) {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if au<<8 != 2048 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2048
	B = -1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8)-94, aL)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		c = B
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d&127, aP)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 <= aR {
		goto d
	}
	c = B
b:
	m.StepsLeft = b
	return c
d:
	c = 0
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto d
f:
	m.StepsLeft = b
	return -1
i:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if aV != 0 {
		goto C
	}
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, C, a8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if 0 <= ba {
		goto B
	}
	goto f
k:
	C = 0
	goto i
l:
	m.StepsLeft = b - 1
	aT = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT < 0 {
		goto f
	}
	goto d
v:
	d = 8514
	goto c
m:
	if 127 < uint32(i) {
		d = i
		goto c
	}
	C = i
	goto i
n:
	g = 11553
	o = 10972768
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 11647 {
		goto E
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if l0 == F {
		q = g
		goto o
	}
	g = g + 1
	o = o + 2
	goto D
h:
	w = 24159
	if uint32((n+w)&65535) <= uint32(w) {
		goto n
	}
	i = n & 65535
	goto m
g:
	l = l0 - 57344
	if 1879 < uint32(l) {
		goto q
	}
	E = base.I32_div_u_s(l&65535, int32(94))
	n = E*162 + l + 32545
	goto h
t:
	d = 8780
	goto c
s:
	d = 8562
	goto c
r:
	d = 8561
	goto c
u:
	d = 8559
	goto c
w:
	if l0 != 65340 {
		goto n
	}
	d = 8512
	goto c
F:
	if q < 0 {
		goto l
	}
	i = q
	goto m
G:
	if l0 == 0 {
		goto k
	}
	goto l
o:
	if l0 != 0 {
		goto F
	}
	goto k
E:
	e = 0
	p = 10974048
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 388 {
		goto G
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if G != l0 {
		goto I
	}
	if 28 <= e {
		h = e + 8244
		goto p
	}
	if 21 <= e {
		h = e + 8624
		goto p
	}
	if e < 0 {
		goto J
	}
	x = 8634
K:
	h = x + e
p:
	y = 94
	z = base.I32_div_s(h, y)
	q = z<<8 + 8448 | (h - z*y + 33)
	goto o
I:
	e = e + 1
	p = p + 2
	goto H
J:
	x = 10716
	goto K
x:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if H<<8 != 256 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 256
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d&127, V)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		goto f
	}
	goto d
L:
	r = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 27, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		c = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 40, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		c = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, 73, R)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		c = r
		goto b
	}
	goto M
a:
	m.StepsLeft = b
	return 0
y:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if Z<<8 != 512 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	A = -1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8), am)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 0 {
		c = A
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d&127, aq)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 <= as {
		goto d
	}
	c = A
	goto b
N:
	s = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, 27, aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		c = s
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, 36, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		c = s
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, 66, ai)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		c = s
		goto b
	}
	goto O
z:
	j = -1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, 27, av)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 0 {
		c = j
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, 36, az)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB < 0 {
		c = j
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, 40, aD)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		c = j
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, 63, aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		c = j
		goto b
	}
	goto A
C:
	t = -1
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, 27, aW)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY < 0 {
		c = t
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, 40, a0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 < 0 {
		c = t
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, 66, a4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 0 {
		c = t
		goto b
	}
	goto j
	goto j
}
func Fn8603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, b, T, U, V, W, p, f, d, i, j, k, l, g, h, e int32
	var X, Y, q, x, Z, r, aa, s, y, t, ab, ac, z, A, ad, ae int32
	var af, ag, ah, u, B, ai, aj, ak, al, C, D, am, o, an, ao, ap int32
	var E, aq, F, G, ar, as, at, au, av, H, aw, ax, I, v, J, K int32
	var ay, L, N, O, az, aA, aB, P, aC, Q, R, aD, aE int32
	var w, n int64
	S = m.G0
	b = S - 16
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	m.StepsLeft = c - 1
	V = Fn8421(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = l0
	d = l1
	i = p
	j = int32(uint32(p) >> 4)
	k = int32(uint32(p)>>1) & 7
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = i
	g = j
	h = k
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d != 0 {
		goto f
	}
	if l3 != 0 {
		goto g
	}
	Q = 1
	R = 255
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l&Q | h&R<<(uint(Q)%32) | g&R<<4
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aE
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if l&1 != 0 {
		goto h
	}
	if e == 38 {
		goto i
	}
	if uint32(e-32) <= 94 {
		goto j
	}
	if 1114112 <= uint32(e) {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = 38
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ay)
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + L
	l = L
	goto d
h:
	if uint32(e-32) <= 94 {
		goto l
	}
	y = f + 4
	t = d - 1
	if 1114112 <= uint32(e) {
		goto m
	}
	if 65536 <= uint32(e) {
		goto n
	}
	m.StepsLeft = c - 1
	ak = Fn8421(m, l2, b+12, b+8, 4)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto b
	}
	C = 16
	w = base.I64_extend_i32_u(e | g&255<<(uint(C)%32))
	D = C
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = am
	n = base.I64_extend_i32_u(D+h) & 255
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 6 <= uint64(n) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	f = y
	d = t
	i = 1
	j = base.I32_wrap_i64(w)
	k = base.I32_wrap_i64(n)
	goto c
l:
	m.StepsLeft = c - 1
	X = Fn8421(m, l2, b+12, b+8, d+2)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = h & 255
	if x != 0 {
		goto r
	}
	r = q
s:
	aa = 45
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 1
	s = 0
	l = s
	g = s
	h = s
	goto d
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g<<(uint(6-x)%32)&63)+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Z)
	r = q + 1
	goto s
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ac
	z = 255
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h&z<<(uint(A)%32) | g&z<<4 | A
	m.StepsLeft = c - 1
	Fn8668(m, e, 4644, l2)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	m.StepsLeft = c - 1
	ag = Fn8421(m, l2, b+12, b+8, t)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	B = 1
	f = y
	d = t
	i = u & B
	j = int32(uint32(u) >> 4)
	k = int32(uint32(u)>>(uint(B)%32)) & 7
	goto c
n:
	m.StepsLeft = c - 1
	ai = Fn8421(m, l2, b+12, b+8, 7)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	w = base.I64_extend_i32_u(e&1023) | (base.I64_extend_i32_u((e<<6+62914560)&67043328) | base.I64_extend_i32_u(g)&255<<32) | 3623934976
	D = 32
	goto o
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(n+4294967290)%64)))&63)+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(an)
	o = o + 1
	n = n - 6
	goto p
i:
	m.StepsLeft = c - 1
	ao = Fn8421(m, l2, b+12, b+8, d+1)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = 11558
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 2
	f = f + 4
	d = d - 1
	i = 0
	j = g
	k = h
	goto c
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(e)
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + G
	f = f + 4
	d = d - G
	i = 0
	j = g
	k = h
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = as
	m.StepsLeft = c - 1
	Fn8668(m, e, 4644, l2)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	H = d - 1
	m.StepsLeft = c - 1
	aw = Fn8421(m, l2, b+12, b+8, H)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto b
	}
	I = 4
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = 1
	f = f + I
	d = H
	i = v & J
	j = int32(uint32(v) >> (uint(I) % 32))
	k = int32(uint32(v)>>(uint(J)%32)) & 7
	goto c
g:
	N = h & 255
	if N != 0 {
		goto t
	}
u:
	if l&1 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	aA = Fn8421(m, l2, b+12, b+8, 1)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = 45
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 1
	goto e
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g<<(uint(6-N)%32)&63)+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 1
	goto u
}
func Fn8710(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ak, c, F, G, al, r, s, H, I, J, am, K, L, N, O int32
	var an, P, t, ao, ap, Q, n, aq, ar, as, at, u, v, au, av, aw int32
	var R, ax, S, e, o, w, x, ay, d, f, az, aA, aB, i, aC, aD int32
	var h, aE, T, U, V, W, aF, aG, y, aH, j, aI, X, aJ, z, aK int32
	var A, aL, aM, aN, Y, B, aO, Z, p, aP, aa, q, ab, C, aQ, D int32
	var aR, aS, ac, aT, ad, ae, af, ag, aU, g, ah, ai, k, l, aV, aj int32
	var aW int32
	_, _ = aL, aR
	E = 0
	ak = m.G0
	c = ak - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(F) {
		goto n
	}
	r = 12722476
	if F == 0 {
		g = r
		goto b
	}
	s = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto o
	}
	I = 1
	if H == I {
		g = r
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn689(m, s, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if J != 0 {
		t = J
		goto f
	}
	K = 9
	L = 5
	N = s
	O = I
p:
	m.StepsLeft = b - 1
	Fn672(m, K, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ao != 1 {
		goto r
	}
	Q = 12722480
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	switch n - 67 {
	case 0:
		goto g
	case 1, 2, 3, 5, 7, 8:
		goto d
	case 4:
		g = Q
		goto b
	case 6:
		goto h
	case 9:
		goto i
	default:
	}
	switch n - 99 {
	case 0:
		goto g
	case 1, 2, 3, 5, 7, 8:
		goto d
	case 4:
		g = Q
		goto b
	case 6:
		goto h
	case 9:
		goto i
	default:
	}
	switch n - 80 {
	case 0:
		goto j
	case 1, 2:
		goto d
	case 3:
		goto k
	default:
	}
	switch n - 112 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	}
d:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8715996, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
o:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		g = r
		goto b
	}
	t = P
	goto f
n:
	G = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, G)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		K = G
		L = E
		N = 0
		O = E
		goto p
	}
a:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8715996, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
i:
	R = *(*int32)(unsafe.Add(a, _consts[123]))
	if R == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	ax = *(*int32)(unsafe.Add(a, _consts[124]))
	S = 0
	e = S
	o = S
	w = ax
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == R {
		goto u
	}
	if o != 0 {
		goto v
	}
	p = e
w:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	m.StepsLeft = b - 1
	q = Fn10596(m, aa)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto x
	}
	D = q
y:
	m.StepsLeft = b - 1
	aR = Fn5011(m, c+8, D, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ac
	ae = D
	af = aT
z:
	if q != 0 {
		goto A
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	e = ag
	o = o + 1
	w = w + 4
	goto t
h:
	aq = *(*int32)(unsafe.Add(a, _consts[123]))
	ar = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	as = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	u = aq
	v = ar
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.StepsLeft = b - 1
	Fn735(m, l1, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = u - 1
	v = v + 4
	goto C
k:
	g = 12722492
	goto b
g:
	g = 12722488
	goto b
j:
	g = 12722484
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
u:
	if e != 0 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aH
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aI&64 != 0 {
		goto E
	}
	X = 262
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	goto c
D:
	x = 0
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(e+ay)+16)) = uint8(x)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == x {
		j = x
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(az) <= uint32(f) {
		goto G
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aA&64 != 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	i = Fn4983(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aD & -513
	y = i
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	j = y
	goto e
G:
	j = d
	goto e
l:
	m.StepsLeft = b - 1
	h = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(T) {
		goto H
	}
	U = T
I:
	V = U + 1
	if V != 0 {
		goto J
	}
K:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aF&64 != 0 {
		y = h
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aG - 1
	y = h
	goto m
H:
	U = f
	goto I
J:
	W = 16
	base.MemoryCopy(m, h+W, d+W, V)
	goto K
E:
	X = 6
	goto F
v:
	if e == 0 {
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = aJ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) < uint32(aK) {
		Y = e
		B = z
		goto M
	}
	A = z
N:
	m.StepsLeft = b - 1
	aL = Fn5011(m, c+8, A, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = aN
	B = A
M:
	aO = 44
	*(*uint8)(unsafe.Add(a, uint32(Y+B+15))) = uint8(aO)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = B
	p = Z
	goto w
L:
	A = 1
	goto N
x:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = ab + q
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(C) < uint32(aQ) {
		ad = p
		ae = C
		af = ab
		goto z
	}
	D = C
	goto y
A:
	base.MemoryCopy(m, ad+af+16, aa, q)
	goto B
q:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.StepsLeft = b - 1
	k = Fn10596(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn4978(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aj = l + 16
	if k != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(k+aj))) = uint8(aW)
	goto c
O:
	base.MemoryCopy(m, aj, ai, k)
	goto P
}
func Fn9346(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	g = *(*int32)(unsafe.Add(a, _consts[125]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn9343(m, c, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, _consts[126]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn9343(m, j, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, _consts[127]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	Fn9343(m, o, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, _consts[128]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	Fn9343(m, s, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, _consts[129]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	Fn9343(m, w, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, _consts[130]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	Fn9343(m, A, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, _consts[131]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	Fn9343(m, E, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, _consts[132]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	Fn9343(m, I, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, _consts[133]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	Fn9343(m, N, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, _consts[134]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	Fn9343(m, R, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, _consts[135]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.StepsLeft = b - 1
	Fn9343(m, V, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, _consts[136]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.StepsLeft = b - 1
	Fn9343(m, Z, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, _consts[137]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	Fn9343(m, ad, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, _consts[138]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	Fn9343(m, ah, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, _consts[139]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	Fn9343(m, al, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, _consts[140]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	Fn9343(m, ap, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, _consts[141]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.StepsLeft = b - 1
	Fn9343(m, at, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, _consts[142]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.StepsLeft = b - 1
	Fn9343(m, ax, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, _consts[143]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	Fn9343(m, aB, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, _consts[144]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.StepsLeft = b - 1
	Fn9343(m, aF, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, _consts[145]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.StepsLeft = b - 1
	Fn9343(m, aJ, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, _consts[146]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.StepsLeft = b - 1
	Fn9343(m, aN, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, _consts[147]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m.StepsLeft = b - 1
	Fn9343(m, aR, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, _consts[148]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.StepsLeft = b - 1
	Fn9343(m, aV, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, _consts[149]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	m.StepsLeft = b - 1
	Fn9343(m, aZ, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, _consts[150]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	m.StepsLeft = b - 1
	Fn9343(m, a3, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, _consts[151]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.StepsLeft = b - 1
	Fn9343(m, a7, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, _consts[152]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bb, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, _consts[153]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bf, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, _consts[154]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bj, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, _consts[155]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bn, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, _consts[156]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	m.StepsLeft = b - 1
	Fn9343(m, br, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, _consts[157]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bv, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, _consts[158]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bz, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, _consts[159]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bD, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, _consts[160]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bH, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, _consts[161]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bL, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, _consts[162]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bP, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, _consts[163]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bT, bV)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, _consts[164]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	m.StepsLeft = b - 1
	Fn9343(m, bX, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, _consts[165]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	m.StepsLeft = b - 1
	Fn9343(m, b1, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, _consts[166]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	m.StepsLeft = b - 1
	Fn9343(m, b5, b7)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, _consts[167]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	m.StepsLeft = b - 1
	Fn9343(m, b9, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, _consts[168]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	m.StepsLeft = b - 1
	Fn9343(m, cd, cf)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, _consts[169]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	m.StepsLeft = b - 1
	Fn9343(m, ch, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, _consts[170]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.StepsLeft = b - 1
	Fn9343(m, cl, cn)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, _consts[171]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	m.StepsLeft = b - 1
	Fn9343(m, cp, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, _consts[172]))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	m.StepsLeft = b - 1
	Fn9343(m, ct, cv)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, _consts[173]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	m.StepsLeft = b - 1
	Fn9343(m, cx, cz)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, _consts[174]))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	m.StepsLeft = b - 1
	Fn9343(m, cB, cD)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, _consts[175]))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	m.StepsLeft = b - 1
	Fn9343(m, cF, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, _consts[176]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	m.StepsLeft = b - 1
	Fn9343(m, cJ, cL)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, _consts[177]))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	m.StepsLeft = b - 1
	Fn9343(m, cN, cP)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, _consts[178]))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	m.StepsLeft = b - 1
	Fn9343(m, cR, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, _consts[179]))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	m.StepsLeft = b - 1
	Fn9343(m, cV, cX)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn9440(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ac, b, s, ad, ae, k, i, af, z, A, t, u, B, C, ag int32
	var ah, D, l, E, n, F, ai, aj, ak, al, am, an, o, f, ao, ap int32
	var G, aq, ar, H, I, as, e, at, au, J, av, aw, ax, ay, az, K int32
	var aA, j, aB, aC, L, aD, N, O, aE, aF, aG, aH, P, aI, aJ, h int32
	var g, Q, aK, R, p, S, aL, T, aM, aN, q, aO, aP, U, aQ, v int32
	var aR, V, W, X, w, aS, x, aT, r, aU, aV, Y, aW, aX, aY, d int32
	var aZ, a0, Z, a1, a2, a3, a4, a5, a6, aa, a7, a8, a9, ab, ba, bb int32
	var bc, bd, be, bf, bg int32
	_, _, _, _, _ = aq, aE, aI, aM, be
	y = 0
	ac = m.G0
	b = ac - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 12288
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = *(*int32)(unsafe.Add(a, uint32(s)+16))
	i = *(*int32)(unsafe.Add(a, _consts[180]))
	if k != i {
		goto k
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 108
	m.StepsLeft = c - 1
	aj = Fn709(m, ai, 8513343, b+16)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	o = 1
m:
	f = s - ae
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao != 0 {
		goto n
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	as = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = c - 1
	e = Fn9564(m, I+16, as, b+52, base.B2i32(o == H), 2)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if e == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	J = e
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	m.StepsLeft = c - 1
	aw = Fn9555(m, J, av, o, 8, b+88, b+100)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	K = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4930(m, e)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	if aw == -1 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(h)+236)))
	if o != 0 {
		goto r
	}
	if g&128 == 0 {
		v = g
		goto g
	}
	S = 8446794
s:
	aL = *(*int32)(unsafe.Add(a, _consts[179]))
	T = 0
	m.StepsLeft = c - 1
	aM = Fn527(m, aL, T, S, T)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aO&64 != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	U = aP - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4930(m, q)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	m.StepsLeft = c
	return
t:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	m.StepsLeft = c - 1
	am = Fn709(m, al, 8719267, b+32)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto b
	}
	o = 0
	goto m
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if af&1 != 0 {
		goto u
	}
	D = k
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(l == i)
	if l == i {
		n = E
		goto d
	}
	if l != 0 {
		D = l
		goto v
	}
	n = E
d:
	F = n
w:
	if F == 0 {
		goto t
	}
	goto l
u:
	z = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if z == 0 {
		goto x
	}
	A = z + 1
	t = 0
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = A - 1
	B = 0
	C = base.B2i32(u != B)
	if u == B {
		n = C
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+288))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+t)))
	if ah != i {
		A = u
		t = t + 4
		goto y
	}
	n = C
	goto d
x:
	F = 0
	goto w
a:
	m.StepsLeft = c
	return
n:
	ap = *(*int32)(unsafe.Add(a, _consts[129]))
	G = 0
	m.StepsLeft = c - 1
	aq = Fn527(m, ap, G, 8567953, G)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = au
	goto p
q:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if j == 0 {
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aB&64 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	L = aC - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4930(m, j)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	N = *(*int32)(unsafe.Add(a, _consts[179]))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O != 0 {
		goto z
	}
	P = 0
	m.StepsLeft = c - 1
	aI = Fn527(m, N, P, 8592581, P)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	m.StepsLeft = c - 1
	aE = Fn527(m, N, 0, 8461360, b)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.StepsLeft = c - 1
	Fn4930(m, aG)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
g:
	if v&256 == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 11693876
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = V + 16
	X = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	aX = Fn4498(m, 8682340, 7, W, X)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = aX
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	if a0&64 != 0 {
		goto D
	}
	Z = 262
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	a1 = *(*int32)(unsafe.Add(a, _consts[155]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+188))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	Fn3206(m, a2, a3, b+72, b+56)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a5&64 != 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn4930(m, d)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+237)))
	if a9&1 == 0 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, _consts[40]))
	if bc != 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	m.StepsLeft = c - 1
	be = Fn4543(m, 12724060, bd, 4, b+112)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
i:
	bg = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bg
	goto b
r:
	Q = 0
	if base.B2i32(g&64 == Q)|base.B2i32(g&8 == Q) != 0 {
		p = g
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aK != 3 {
		p = g
		goto j
	}
	R = g&-97 | 32
	*(*uint16)(unsafe.Add(a, uint32(h)+236)) = uint16(R)
	p = R
j:
	if p&128 != 0 {
		v = p
		goto g
	}
	S = 8446722
	goto s
A:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+176))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = aR + 1
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = c - 1
	x = Fn4499(m, 8682340, 7, W, X, w+16, aS)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aU&64 != 0 {
		d = x
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = aV - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		d = x
		goto f
	}
	m.StepsLeft = c - 1
	Fn4930(m, r)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = x
	goto f
D:
	Z = 6
	goto E
F:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+236)))
	bb = ba&65407 | v&128
	*(*uint16)(unsafe.Add(a, uint32(ab)+236)) = uint16(bb)
	goto i
}
func Fn9517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, as, c, at, Q, h, au, av, aw, k, R, ax, ay, az, S, aA int32
	var aB, aC, aD, j, d, aE, l, aF, aG, aH, aI, aJ, T, U, n, o int32
	var p, q, aK, aL, V, W, r, aM, aN, X, aO, Y, f, aP, s, aQ int32
	var aR, aS, aT, aU, aV, Z, e, g, aW, aX, aa, ab, ac, aY, aZ, a0 int32
	var a1, a2, t, a3, ad, u, v, w, a4, ae, a5, af, a6, x, y, z int32
	var ag, ah, ai, A, aj, B, a7, a8, ak, C, D, E, a9, al, ba, am int32
	var bb, F, G, H, an, ao, ap, I, aq, J, bc, K, L, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, ar, bm, bn, bo, bp, bq, br, bs, N, bt int32
	var bu, bv, bw, bx, O, by, i int32
	_, _ = be, bk
	P = 0
	as = m.G0
	c = as - 128
	m.G0 = c
	m.StepsLeft = b - 1
	at = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	Q = 2
	m.StepsLeft = b - 1
	h = Fn9564(m, l1, at, P, Q, Q)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if h == 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = 0
	m.StepsLeft = b - 1
	R = Fn9375(m, h+16, aw, k, k, k)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	S = az - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if aB != 1 {
		goto h
	}
	if R != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 37, 8593649, c+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
i:
	i = 0
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 16, 8405482, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	i = P
	goto b
e:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	i = O
	goto b
j:
	N = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 27, 8389744, N)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+106)))
	if bu&32 == 0 {
		O = N
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	Fn4930(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	O = N
	goto e
f:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	i = 1
	goto b
h:
	j = 0
	m.StepsLeft = b - 1
	d = Fn9521(m, l0, l3, l1, 8400948, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if d == 0 {
		i = j
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aG != 0 {
		goto s
	}
k:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 61, 8713001, c+32)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	i = j
	goto b
q:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(R)+236)))
	if aC&128 != 0 {
		goto h
	}
	goto r
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aJ == 4 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 44, 8712822, c+112)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = j
	goto b
v:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = 0
	m.StepsLeft = b - 1
	f = Fn9375(m, X+16, aO, Y, Y, c+124)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Z = 1
	e = aV - Z
	m.StepsLeft = b - 1
	g = Fn9378(m, f, s+17, e, 2, c+124, Z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g)+106)))
	if t&4 != 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = a3 * 24
	v = ad
	w = ad + 20
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+96))
	C = a8 * 24
	D = ak
	E = ak + 20
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto l
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if a9 == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if uint32(ba) < uint32(e) {
		goto c
	}
	am = al + 16
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = 0
	if e == F {
		J = F
		goto m
	}
	G = am
	H = bb + 17
	an = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ao == ap {
		goto C
	}
	J = ao - ap
m:
	if J != 0 {
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+am))))
	if bc != 47 {
		goto c
	}
	goto j
t:
	T = l + 16
	U = 8476768
	if T == U {
		goto D
	}
	n = T
	o = U
	p = 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto F
	}
	q = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[36]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[36]))))
	if V == W {
		n = n + q
		o = o + q
		p = p - q
		goto E
	}
	r = V - W
n:
	if r == 0 {
		goto v
	}
	goto u
D:
	r = 0
	goto n
F:
	r = 0
	goto n
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s + 17
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aR
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 27, 8458595, c+48)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4930(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	O = j
	goto e
x:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = aX + 17
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if ac != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 16, 8405333, c - -64)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
H:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aa
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 27, 8460900, c+80)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4930(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto H
l:
	if t&32 != 0 {
		goto I
	}
	bj = t | 6
	*(*uint16)(unsafe.Add(a, uint32(g)+106)) = uint16(bj)
	m.StepsLeft = b - 1
	bk = Fn9547(m, f, c+124)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if ar == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bm
	m.StepsLeft = b - 1
	Fn3059(m, l0, l3, l2, 27, 8461018, c+96)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4930(m, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto i
d:
	L = 24
	u = u - L
	v = v + L
	w = w + L
	goto y
z:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if a4 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if uint32(a5) < uint32(e) {
		goto d
	}
	af = ae + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = 0
	if e == x {
		B = x
		goto o
	}
	y = af
	z = a6 + 17
	ag = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ah == ai {
		goto K
	}
	B = ah - ai
o:
	if B != 0 {
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+af))))
	if a7 != 47 {
		goto d
	}
	goto j
K:
	A = 1
	aj = ag - A
	if aj != 0 {
		y = y + A
		z = z + A
		ag = aj
		goto J
	}
	B = x
	goto o
c:
	K = 24
	C = C - K
	D = D + K
	E = E + K
	goto A
C:
	I = 1
	aq = an - I
	if aq != 0 {
		G = G + I
		H = H + I
		an = aq
		goto B
	}
	J = F
	goto m
I:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	be = Fn4561(m, f+80, bd+17, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	Fn4930(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9805(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, t, k, A, ag, ah, B, ai, C, aj, ak, D, al, am, an int32
	var ao, ap, aq, E, g, ar, as, F, at, G, au, av, h, aw, ax, H int32
	var ay, I, az, aA, o, aB, d, aC, e, aD, aE, aF, aG, aH, f, aI int32
	var aJ, J, aK, K, aL, aM, L, aN, aO, aP, N, aQ, i, aR, aS, u int32
	var aT, aU, O, aV, p, aW, l, aX, P, aY, aZ, a0, v, a1, a2, Q int32
	var a3, w, a4, x, q, R, n, a5, S, T, y, z, U, V, a6, a7 int32
	var W, r, X, s, Y, j, a8, a9, Z, ba, aa, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, ab, ac, ad, ae, bl int32
	var bm, bn, bo int64
	_, _, _ = aG, bd, bj
	af = m.G0
	c = af - 80
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if k == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C == 0 {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if aj&16 == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = D
	m.StepsLeft = b - 1
	al = Fn704(m, ak, 8389199, c - -64)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	h = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8583882, c+48)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if H&64 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto d
	}
	if H&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	aA = *(*int32)(unsafe.Add(a, _consts[40]))
	if aA != 0 {
		goto b
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(t-12)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aC = m.G0
	e = aC - 32
	m.G0 = e
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if aD&16 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aE = Fn714(m, o)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto j
	}
c:
	m.G0 = e + 32
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
p:
	A = *(*int32)(unsafe.Add(a, _consts[40]))
	if A != 0 {
		goto s
	}
t:
	B = 0
	m.StepsLeft = b - 1
	Fn4470(m, B, 8425164, B)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	ag = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ah = *(*int32)(unsafe.Add(a, _consts[183]))
	if ag == ah {
		goto b
	}
	goto t
a:
	m.StepsLeft = b
	return
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a2 != 2 {
		goto u
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a4 != 8 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(x)+16))
	R = t - 12
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	if q == n {
		goto k
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if a5&1 != 0 {
		goto w
	}
	W = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(r == n)
	if r == n {
		s = X
		goto e
	}
	if r != 0 {
		W = r
		goto x
	}
	s = X
e:
	Y = s
y:
	if Y != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	j = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584899, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Z&64 != 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = ba - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto f
	}
	if Z&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
f:
	bc = *(*int32)(unsafe.Add(a, _consts[40]))
	if bc != 0 {
		goto b
	}
k:
	bd = 12716212
	be = *(*int32)(unsafe.Add(a, _consts[184]))
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, _consts[184])) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, bg, l0 - -64, k+8)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = be
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 72
	m.StepsLeft = b - 1
	ao = Fn709(m, an, 8389055, c+32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == -1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if base.B2i32(E == 1)|base.B2i32(E == 8) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	g = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8583933, c+16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F&64 != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	G = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto g
	}
	if F&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	av = *(*int32)(unsafe.Add(a, _consts[40]))
	if av == 0 {
		goto i
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
r:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
j:
	aG = 12716212
	aH = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = o
	m.StepsLeft = b - 1
	f = Fn4431(m, o, aB, 1, e+12)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = aH
	if f == 0 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aJ != 0 {
		goto B
	}
C:
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if aL&33554431 == 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aM
	bm = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bm
	L = e + 16
	m.StepsLeft = b - 1
	aN = Fn3237(m, K, L, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		i = L
		goto l
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aP == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ - 1
	goto c
B:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aK + 1
	goto C
l:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aR == 0 {
		v = f
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aS == 10 {
		goto E
	}
	p = f
F:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	bn = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = bn
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	P = aX - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P == 0 {
		goto G
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aZ&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, l)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
D:
	i = d
	goto l
n:
	goto c
m:
	bo = *(*int64)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(v))) = bo
	goto n
E:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aT != 0 {
		goto H
	}
	O = u + 8
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if aV == 0 {
		v = O
		goto m
	}
	p = O
	goto F
H:
	m.StepsLeft = b - 1
	Fn3274(m, f, i, 2, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
G:
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn672(m, ab, ae, 0, ac, ad)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
u:
	Q = 2
	m.StepsLeft = b - 1
	Fn671(m, Q, Q)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	w = 0
	ab = 1
	ac = w
	ad = w
	ae = w
	goto o
v:
	ab = 9
	ac = 18
	ad = l0 + 48
	ae = 1
	goto o
w:
	S = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if S == 0 {
		goto I
	}
	T = S + 1
	y = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = T - 1
	U = 0
	V = base.B2i32(z != U)
	if z == U {
		s = V
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+288))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+y)))
	if a7 != n {
		T = z
		y = y + 4
		goto J
	}
	s = V
	goto e
I:
	Y = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn10136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, j, D, E, F, k, h, G, l, n, H, I, o, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, p, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, q, aO, aP, r, aQ, s, d, aR, t int32
	var u, aS, v, aT, f, aU, i, aV, aW, aX, aY, aZ, w, a0, a1, x int32
	var a2, e, a3, y, z, a4, A, a5, g, a6, B, a7, a8 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, J, L, O, Q, S, U, W, Y, aa, ac, ae, ag, ai, ak, am
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ao, aq, as, au, aw, ay, aA, aC, aE, aG, aI, aK, aV
	C = m.G0
	c = C - 336
	m.G0 = c
	j = c + 4
	base.MemoryFill(m, j, int32(0), int32(332))
	D = *(*int32)(unsafe.Add(a, _consts[185]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, 8470554, 9, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	m.StepsLeft = b - 1
	h = Fn760(m, j, k, 536879136)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = 5832
	l = 12725188
	*(*int32)(unsafe.Add(a, uint32(h)+240)) = l
	base.MemoryCopy(m, l, int32(10388308), int32(104))
	*(*int32)(unsafe.Add(a, _consts[187])) = 5833
	*(*int32)(unsafe.Add(a, _consts[188])) = 5834
	*(*int32)(unsafe.Add(a, _consts[189])) = 280
	*(*int32)(unsafe.Add(a, _consts[190])) = 5835
	*(*int32)(unsafe.Add(a, _consts[191])) = 130
	n = 0
	*(*int32)(unsafe.Add(a, _consts[192])) = n
	m.StepsLeft = b - 1
	H = Fn400(m, 8642269, 14, n, 1, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 1
	m.StepsLeft = b - 1
	J = Fn400(m, 8614772, 19, o, o, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn400(m, 8615593, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn400(m, 8626103, 21, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn400(m, 8634172, 23, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn400(m, 8634196, 24, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn400(m, 8631312, 22, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn400(m, 8638635, 22, 7, 1, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn400(m, 8641247, 29, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn400(m, 8617436, 32, 9, 1, l1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn400(m, 8640388, 26, 10, 1, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn400(m, 8614575, 26, 11, 1, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn400(m, 8640455, 30, 12, 1, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn400(m, 8614602, 22, 13, 1, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn400(m, 8640486, 22, 14, 1, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	am = Fn400(m, 8640360, 27, 15, 1, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn400(m, 8640415, 39, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn400(m, 8637541, 26, 17, 1, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn400(m, 8639817, 26, 18, 1, l1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn400(m, 8639788, 28, 19, 1, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn400(m, 8633465, 32, 20, 1, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ay = Fn400(m, 8639682, 34, 21, 1, l1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 1
	m.StepsLeft = b - 1
	aA = Fn400(m, 8639891, 23, p, p, l1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn400(m, 8639761, 26, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn400(m, 8617060, 24, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn400(m, 8641418, 21, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn400(m, 8643873, 21, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn402(m, 8635221, 12, 8509226, 1, l1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	aN = Fn4501(m, aM, 8424558, 14)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, _consts[194]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+336))
	r = 2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	s = 0
	m.StepsLeft = b - 1
	d = Fn249(m, q+32, aP, r, base.B2i32(aQ != r), s, s)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[194]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+372))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = u
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aS&64 != 0 {
		goto b
	}
	v = 262
c:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	aT = *(*int32)(unsafe.Add(a, uint32(t)+340))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aT
	m.StepsLeft = b - 1
	f = Fn4928(m, 88)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	base.MemoryCopy(m, f+16, int32(8442054), int32(65))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+81)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = f
	aV = 12714052
	aW = *(*int32)(unsafe.Add(a, _consts[194]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	aZ = Fn4501(m, aY, 8561837, 15)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, _consts[194]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+336))
	x = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	m.StepsLeft = b - 1
	e = Fn249(m, w+32, a1, x, base.B2i32(a2 != x), i, i)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[194]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+376))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a4&64 != 0 {
		goto d
	}
	A = 262
e:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = A
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+340))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a5
	m.StepsLeft = b - 1
	g = Fn4928(m, 56)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 == 0 {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 141733920768
		*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
		base.MemoryCopy(m, g+16, int32(8679602), int32(33))
		B = 0
		*(*uint8)(unsafe.Add(a, uint32(g)+49)) = uint8(B)
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = 262
		*(*int32)(unsafe.Add(a, uint32(e)+64)) = g
		*(*int32)(unsafe.Add(a, _consts[195])) = 5836
		*(*int32)(unsafe.Add(a, _consts[196])) = 5837
		*(*int32)(unsafe.Add(a, _consts[197])) = 5838
		a7 = *(*int32)(unsafe.Add(a, _consts[194]))
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)+112))
		*(*int32)(unsafe.Add(a, uint32(e)+56)) = a8
		m.G0 = c + 336
		m.StepsLeft = b
		return B
	}
a:
	m.StepsLeft = b
	return 0
b:
	v = 6
	goto c
d:
	A = 6
	goto e
}
func Fn10146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, P, Q, R, d, S, T, U, p, V, W, q, X, Y, r int32
	var e, s, f, Z, t, aa, ab, u, ac, ad, v, ae, af, ag, ah, ai int32
	var w, aj, ak, al, am, x, an, ao, ap, y, aq, i, ar, as, j, at int32
	var au, k, av, aw, l, ax, ay, z, az, A, aA, aB, aC, aD, aE, B int32
	var aF, aG, aH, aI, aJ, C, aK, aL, n, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, g, o, D, h, aV, E, aW, aX, F, aY, aZ, G, a0, a1 int32
	var a2, a3, a4, H, a5, a6, a7, a8, I, a9, ba, bb, bc, bd, be, bf int32
	var J, bg, K, bh, bi, bj, bk, bl, L, bm, bn, bo, N, bp int32
	_, _, _ = af, a1, bd
	O = m.G0
	c = O - 80
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[40]))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = R + 1
	m.StepsLeft = b - 1
	d = Fn10147(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T != 0 {
		goto l
	}
m:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if aD == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[40]))
	if aE != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if B <= 255 {
		goto n
	}
	if B != 256 {
		goto c
	}
	L = 0
	m.StepsLeft = b - 1
	Fn10345(m, L, 2, 8583189, L)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
c:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bn&64 != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	N = bo - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 280
	U = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	m.StepsLeft = b - 1
	p = Fn10148(m, d, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if W&64 != 0 {
		goto o
	}
	q = 262
p:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	m.StepsLeft = b - 1
	X = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = X
	r = c - -64
	e = l2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn10147(m, l0, s)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b - 1
	aa = Fn10596(m, t)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	u = Fn10149(m, t, aa, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	ad = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ad&64 != 0 {
		goto r
	}
	v = 262
s:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	ae = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	af = Fn4537(m, ae, f, c+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ah&64 != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	w = ai - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	ak = *(*int32)(unsafe.Add(a, _consts[81]))
	if ak == 0 {
		goto t
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&64 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	x = am - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn4647(m, c+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
o:
	q = 6
	goto p
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	if aq&4 == 0 {
		k = y
		goto g
	}
	m.StepsLeft = b - 1
	i = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, i, as, int32(156))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		k = i
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	k = i
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = 0
	m.StepsLeft = b - 1
	Fn3205(m, k, av, aw, l, 3, c+32, l, l)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if ay == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	A = az - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4930(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4647(m, r)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto m
r:
	v = 6
	goto s
t:
	e = e + 8
	goto q
n:
	m.StepsLeft = b - 1
	aF = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	m.StepsLeft = b - 1
	aH = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	m.StepsLeft = b - 1
	C = Fn10148(m, d, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10150(m, l0, C)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = c + 32
	m.StepsLeft = b - 1
	Fn725(m, n, 8530062, 3, C)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn726(m, n, 8548588, 4, 8502116)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	m.StepsLeft = b - 1
	Fn721(m, n, 8511524, 5, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 == 0 {
		goto u
	}
v:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(aS+aT<<2-4))) = d
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(aU)
	g = l2
	o = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	h = Fn10147(m, l0, D)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.StepsLeft = b - 1
	aW = Fn10596(m, E)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	F = Fn10149(m, E, aW, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aZ&64 != 0 {
		goto x
	}
	G = 262
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	a1 = Fn4537(m, a0, h, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a3&64 != 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	H = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
j:
	a6 = *(*int32)(unsafe.Add(a, _consts[81]))
	if a6 == 0 {
		goto z
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a7&64 != 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	I = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
u:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aR + 1
	goto v
i:
	if o != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
B:
	m.StepsLeft = b - 1
	J = Fn10151(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if J != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
x:
	G = 6
	goto y
z:
	g = g + 8
	o = o - 1
	goto w
A:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	bd = Fn4543(m, bc, 8448466, 10, c+16)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto B
C:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	bh = Fn4551(m, K, c+32)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
D:
	bj = *(*int32)(unsafe.Add(a, uint32(K)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = bj - 1
	goto c
}
func Fn10169(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, C, b, i, j, k, D, E, F, G, H, I, h, J, l, K int32
	var L, N, O, P, Q, n, o, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, p, ad, ae, af, q, r, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, s, au, t, av, u, aw, ax, ay, v int32
	var w, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, x int32
	var y, f, aN, aO, z, aP, d, aQ, aR, aS, A, aT, aU, aV, B int32
	var g int64
	e = 0
	C = m.G0
	b = C - 288
	m.G0 = b
	i = b + 232
	j = 48
	base.MemoryFill(m, i, e, j)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	k = b + 160
	base.MemoryFill(m, k, e, j)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+116))) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b+112))) = k
	E = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 284
	m.StepsLeft = c - 1
	F = Fn704(m, D, 8719330, b+96)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	h = b + 208
	m.StepsLeft = c - 1
	Fn708(m, h)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = b + 136
	m.StepsLeft = c - 1
	Fn708(m, l)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b+80))) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	m.StepsLeft = c - 1
	O = Fn704(m, L, 8627872, b - -64)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ac = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	p = b + 136
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 160
	m.StepsLeft = c - 1
	ad = Fn704(m, ab, 8719324, b+32)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ar = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 128
	m.StepsLeft = c - 1
	as = Fn704(m, aq, 8627867, b+16)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn708(m, b+208)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn708(m, b+136)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aK = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 120
	m.StepsLeft = c - 1
	aL = Fn709(m, aJ, 8389054, b)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if base.B2i32(y == 1)|base.B2i32(y == 6) == 0 {
		goto h
	}
i:
	z = 3
j:
	m.StepsLeft = c - 1
	Fn678(m, z, 8509765, 0)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	m.G0 = b + 288
	m.StepsLeft = c
	return
c:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if aQ == 1 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn10170(m, d+12, b+208)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn10170(m, d+32, b+136)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(B)+20)) = 5840
		*(*int32)(unsafe.Add(a, uint32(B)+16)) = 5839
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
a:
	m.StepsLeft = c
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+284))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = I - 280
	goto c
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+284))
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = 0
	m.StepsLeft = c - 1
	Fn10345(m, o, 8192, 8670045, o)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[40]))
	if S != 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(n-272)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.StepsLeft = c - 1
	X = Fn10168(m, 3, V, W, b+136)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn708(m, b+208)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn708(m, b+136)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = c - 1
	Fn708(m, h)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn708(m, l)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
m:
	d = n - 280
	goto c
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+284))
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	r = 0
	m.StepsLeft = c - 1
	Fn10345(m, r, 8192, 8670045, r)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[40]))
	if ah != 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q-272)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	m.StepsLeft = c - 1
	am = Fn10168(m, 2, ak, al, b+208)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn708(m, b+208)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn708(m, b+136)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = c - 1
	Fn708(m, b+208)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn708(m, p)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	d = q - 280
	goto c
g:
	s = b + 208
	m.StepsLeft = c - 1
	Fn708(m, s)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = b + 136
	m.StepsLeft = c - 1
	Fn708(m, t)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = c - 1
	Fn10345(m, u, 8192, 8670045, u)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+284))
	v = *(*int32)(unsafe.Add(a, uint32(ay)))
	w = v - 272
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	m.StepsLeft = c - 1
	aB = Fn10168(m, 2, az, aA, s)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.StepsLeft = c - 1
	aF = Fn10168(m, 3, aD, aE, t)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
	d = v - 280
	goto c
h:
	f = 0
	m.StepsLeft = c - 1
	aN = Fn769(m, x, f, f, f, f, f)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		z = 2
		goto j
	}
	goto i
k:
	m.StepsLeft = c - 1
	Fn708(m, b+208)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn708(m, b+136)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = c - 1
	Fn4470(m, A, 8524668, A)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, cD, c, cE, cF, cG, cH, cI, cJ, bc, C, bd, D, be, bf, E int32
	var bg, j, ao, bh, ap, bi, bj, bk, aq, ar, bl, as, bm, F, bn, q int32
	var r, G, cK, cL, bo, d, at, bp, H, bq, I, br, bs, J, bt, k int32
	var au, bu, av, bv, bw, bx, aw, ax, by, ay, bz, K, bA, s, t, L int32
	var cM, cN, bB, e, az, bC, N, bD, O, bE, bF, P, bG, l, aA, bH int32
	var aB, bI, bJ, bK, aC, aD, bL, aE, bM, Q, bN, u, v, R, cO, cP int32
	var bO, f, aF, bP, S, bQ, T, bR, bS, U, bT, n, aG, bU, aH, bV int32
	var bW, bX, aI, aJ, bY, aK, bZ, V, b0, w, x, W, cQ, cR, b1, g int32
	var aL, b2, X, b3, Y, b4, b5, Z, b6, o, aM, b7, aN, b8, b9, ca int32
	var aO, aP, cb, aQ, cc, aa, cd, y, z, ab, cS, cT, ce, h, aR, cf int32
	var ac, cg, ad, ch, ci, ae, cj, p, aS, ck, aT, cl, cm, cn, aU, aV int32
	var co, aW, cp, af, cq, A, aX, ag, cU, aY, i, ah, ai, aj, ak, al int32
	var aZ, am, cV, cr, a0, a1, cs, cW, ct, a2, a3, cu, cX, cv, a4, a5 int32
	var cw, cY, cx, a6, a7, cy, cZ, cz, an, a8, c0, cA, cB, a9, c1, ba int32
	var cC, B int32
	var c2, c3, c4 int64
	bb = 0
	cD = m.G0
	c = cD - 32
	m.G0 = c
	if 6 < uint32(l0) {
		B = bb
		goto n
	}
	if l0 == 6 {
		goto A
	}
	if l1 != 0 {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[198])))
	ba = c1
C:
	if ba != 0 {
		goto D
	}
	cC = 8647525
E:
	B = cC
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
a:
	B = 0
	goto n
A:
	if l1 == 0 {
		goto F
	}
	c2 = *(*int64)(unsafe.Add(a, _consts[199]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[200]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, _consts[201]))
	*(*int64)(unsafe.Add(a, uint32(c))) = c4
	if l1&3 == 0 {
		j = l1
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bc == 0 {
		goto G
	}
	if bc != 59 {
		goto H
	}
	r = l1
o:
	G = r - l1
	if G <= 23 {
		goto I
	}
	d = l1
J:
	m.StepsLeft = b - 1
	at = Fn10502(m, 0, c)
	a = m.M
	b = m.StepsLeft
	if at == -1 {
		goto a
	}
	if d&3 == 0 {
		k = d
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bp == 0 {
		goto K
	}
	if bp != 59 {
		goto L
	}
	t = d
p:
	L = t - d
	if L <= 23 {
		goto M
	}
	e = d
N:
	m.StepsLeft = b - 1
	az = Fn10502(m, 1, c)
	a = m.M
	b = m.StepsLeft
	if az == -1 {
		goto a
	}
	if e&3 == 0 {
		l = e
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bC == 0 {
		goto O
	}
	if bC != 59 {
		goto P
	}
	v = e
q:
	R = v - e
	if R <= 23 {
		goto Q
	}
	f = e
R:
	m.StepsLeft = b - 1
	aF = Fn10502(m, 2, c)
	a = m.M
	b = m.StepsLeft
	if aF == -1 {
		goto a
	}
	if f&3 == 0 {
		n = f
		goto e
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bP == 0 {
		goto S
	}
	if bP != 59 {
		goto T
	}
	x = f
r:
	W = x - f
	if W <= 23 {
		goto U
	}
	g = f
V:
	m.StepsLeft = b - 1
	aL = Fn10502(m, 3, c)
	a = m.M
	b = m.StepsLeft
	if aL == -1 {
		goto a
	}
	if g&3 == 0 {
		o = g
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b2 == 0 {
		goto W
	}
	if b2 != 59 {
		goto X
	}
	z = g
s:
	ab = z - g
	if ab <= 23 {
		goto Y
	}
	h = g
Z:
	m.StepsLeft = b - 1
	aR = Fn10502(m, 4, c)
	a = m.M
	b = m.StepsLeft
	if aR == -1 {
		goto a
	}
	if h&3 == 0 {
		p = h
		goto g
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cf == 0 {
		goto aa
	}
	if cf != 59 {
		goto ab
	}
	aX = h
t:
	ag = aX - h
	if ag <= 23 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	aY = Fn10502(m, 5, c)
	a = m.M
	b = m.StepsLeft
	if aY == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[202])) = aY
	*(*int32)(unsafe.Add(a, _consts[203])) = aR
	*(*int32)(unsafe.Add(a, _consts[204])) = aL
	*(*int32)(unsafe.Add(a, _consts[205])) = aF
	*(*int32)(unsafe.Add(a, _consts[206])) = az
	*(*int32)(unsafe.Add(a, _consts[198])) = at
	i = at
	ah = aY
	ai = aR
	aj = az
	ak = aL
	al = aF
ae:
	if i != 0 {
		goto af
	}
	aZ = 8647525
ag:
	m.StepsLeft = b - 1
	am = Fn10596(m, aZ)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto ah
	}
ai:
	cV = 59
	*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[207]))) = uint8(cV)
	cr = am + 29503953
	if aj != 0 {
		goto aj
	}
	a0 = 8647525
ak:
	m.StepsLeft = b - 1
	a1 = Fn10596(m, a0)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto al
	}
am:
	cs = cr + a1
	cW = 59
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(cW)
	ct = cs + 1
	if al != 0 {
		goto an
	}
	a2 = 8647525
ao:
	m.StepsLeft = b - 1
	a3 = Fn10596(m, a2)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto ap
	}
aq:
	cu = ct + a3
	cX = 59
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(cX)
	cv = cu + 1
	if ak != 0 {
		goto ar
	}
	a4 = 8647525
as:
	m.StepsLeft = b - 1
	a5 = Fn10596(m, a4)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto at
	}
au:
	cw = cv + a5
	cY = 59
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(cY)
	cx = cw + 1
	if ai != 0 {
		goto av
	}
	a6 = 8647525
aw:
	m.StepsLeft = b - 1
	a7 = Fn10596(m, a6)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto ax
	}
ay:
	cy = cx + a7
	cZ = 59
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(cZ)
	cz = cy + 1
	if ah != 0 {
		goto az
	}
	an = 8647525
aA:
	m.StepsLeft = b - 1
	a8 = Fn10596(m, an)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto aB
	}
aC:
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cz+a8))) = uint8(c0)
	if i == aj {
		goto aD
	}
	cA = 1
aE:
	if base.B2i32(i == al)+cA+base.B2i32(i == ak)+base.B2i32(i == ai)+base.B2i32(i == ah) != 6 {
		goto aF
	}
	cB = an
aG:
	B = cB
	goto n
F:
	cE = *(*int32)(unsafe.Add(a, _consts[202]))
	cF = *(*int32)(unsafe.Add(a, _consts[203]))
	cG = *(*int32)(unsafe.Add(a, _consts[204]))
	cH = *(*int32)(unsafe.Add(a, _consts[205]))
	cI = *(*int32)(unsafe.Add(a, _consts[206]))
	cJ = *(*int32)(unsafe.Add(a, _consts[198]))
	i = cJ
	ah = cE
	ai = cF
	aj = cI
	ak = cG
	al = cH
	goto ae
h:
	r = q
	goto o
b:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = -2139062144
	if (16843008-ao|ao)&bh != bh {
		as = j
		goto u
	}
	ap = j
	bi = ao
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = bi ^ 993737531
	bk = -2139062144
	if (16843008-bj|bj)&bk != bk {
		as = ap
		goto u
	}
	aq = ap + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	bl = -2139062144
	if (16843008-ar|ar)&bl == bl {
		ap = aq
		bi = ar
		goto aH
	}
	as = aq
u:
	bm = as - 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = bm + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bn == 0 {
		q = F
		goto h
	}
	if bn != 59 {
		bm = F
		goto aI
	}
	q = F
	goto h
H:
	C = l1 + 1
	if C&3 == 0 {
		goto aJ
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(bd == 0)|base.B2i32(bd == 59) != 0 {
		q = C
		goto h
	}
	D = l1 + 2
	if D&3 == 0 {
		goto aK
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(be == 0)|base.B2i32(be == 59) != 0 {
		q = D
		goto h
	}
	bf = 3
	E = l1 + bf
	if E&bf == 0 {
		goto aL
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(bg == 0)|base.B2i32(bg == 59) != 0 {
		q = E
		goto h
	}
	j = l1 + 4
	goto b
G:
	r = l1
	goto o
aJ:
	j = C
	goto b
aK:
	j = D
	goto b
aL:
	j = E
	goto b
I:
	if G != 0 {
		goto aM
	}
aN:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(G+c))) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cL != 0 {
		goto aO
	}
	bo = l1
aP:
	d = bo
	goto J
aM:
	base.MemoryCopy(m, c, l1, G)
	goto aN
aO:
	bo = r + 1
	goto aP
i:
	t = s
	goto p
c:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	bu = -2139062144
	if (16843008-au|au)&bu != bu {
		ay = k
		goto v
	}
	av = k
	bv = au
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = bv ^ 993737531
	bx = -2139062144
	if (16843008-bw|bw)&bx != bx {
		ay = av
		goto v
	}
	aw = av + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	by = -2139062144
	if (16843008-ax|ax)&by == by {
		av = aw
		bv = ax
		goto aQ
	}
	ay = aw
v:
	bz = ay - 1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = bz + 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bA == 0 {
		s = K
		goto i
	}
	if bA != 59 {
		bz = K
		goto aR
	}
	s = K
	goto i
L:
	H = d + 1
	if H&3 == 0 {
		goto aS
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(bq == 0)|base.B2i32(bq == 59) != 0 {
		s = H
		goto i
	}
	I = d + 2
	if I&3 == 0 {
		goto aT
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if base.B2i32(br == 0)|base.B2i32(br == 59) != 0 {
		s = I
		goto i
	}
	bs = 3
	J = d + bs
	if J&bs == 0 {
		goto aU
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(bt == 0)|base.B2i32(bt == 59) != 0 {
		s = J
		goto i
	}
	k = d + 4
	goto c
K:
	t = d
	goto p
aS:
	k = H
	goto c
aT:
	k = I
	goto c
aU:
	k = J
	goto c
M:
	if L != 0 {
		goto aV
	}
aW:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(c+L))) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cN != 0 {
		goto aX
	}
	bB = d
aY:
	e = bB
	goto N
aV:
	base.MemoryCopy(m, c, d, L)
	goto aW
aX:
	bB = t + 1
	goto aY
j:
	v = u
	goto q
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	bH = -2139062144
	if (16843008-aA|aA)&bH != bH {
		aE = l
		goto w
	}
	aB = l
	bI = aA
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = bI ^ 993737531
	bK = -2139062144
	if (16843008-bJ|bJ)&bK != bK {
		aE = aB
		goto w
	}
	aC = aB + 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	bL = -2139062144
	if (16843008-aD|aD)&bL == bL {
		aB = aC
		bI = aD
		goto aZ
	}
	aE = aC
w:
	bM = aE - 1
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = bM + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bN == 0 {
		u = Q
		goto j
	}
	if bN != 59 {
		bM = Q
		goto a0
	}
	u = Q
	goto j
P:
	N = e + 1
	if N&3 == 0 {
		goto a1
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(bD == 0)|base.B2i32(bD == 59) != 0 {
		u = N
		goto j
	}
	O = e + 2
	if O&3 == 0 {
		goto a2
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(bE == 0)|base.B2i32(bE == 59) != 0 {
		u = O
		goto j
	}
	bF = 3
	P = e + bF
	if P&bF == 0 {
		goto a3
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(bG == 0)|base.B2i32(bG == 59) != 0 {
		u = P
		goto j
	}
	l = e + 4
	goto d
O:
	v = e
	goto q
a1:
	l = N
	goto d
a2:
	l = O
	goto d
a3:
	l = P
	goto d
Q:
	if R != 0 {
		goto a4
	}
a5:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cP != 0 {
		goto a6
	}
	bO = e
a7:
	f = bO
	goto R
a4:
	base.MemoryCopy(m, c, e, R)
	goto a5
a6:
	bO = v + 1
	goto a7
k:
	x = w
	goto r
e:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	bU = -2139062144
	if (16843008-aG|aG)&bU != bU {
		aK = n
		goto x
	}
	aH = n
	bV = aG
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = bV ^ 993737531
	bX = -2139062144
	if (16843008-bW|bW)&bX != bX {
		aK = aH
		goto x
	}
	aI = aH + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	bY = -2139062144
	if (16843008-aJ|aJ)&bY == bY {
		aH = aI
		bV = aJ
		goto a8
	}
	aK = aI
x:
	bZ = aK - 1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = bZ + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b0 == 0 {
		w = V
		goto k
	}
	if b0 != 59 {
		bZ = V
		goto a9
	}
	w = V
	goto k
T:
	S = f + 1
	if S&3 == 0 {
		goto ba
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(bQ == 0)|base.B2i32(bQ == 59) != 0 {
		w = S
		goto k
	}
	T = f + 2
	if T&3 == 0 {
		goto bb
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(bR == 0)|base.B2i32(bR == 59) != 0 {
		w = T
		goto k
	}
	bS = 3
	U = f + bS
	if U&bS == 0 {
		goto bc
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if base.B2i32(bT == 0)|base.B2i32(bT == 59) != 0 {
		w = U
		goto k
	}
	n = f + 4
	goto e
S:
	x = f
	goto r
ba:
	n = S
	goto e
bb:
	n = T
	goto e
bc:
	n = U
	goto e
U:
	if W != 0 {
		goto bd
	}
be:
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c+W))) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cR != 0 {
		goto bf
	}
	b1 = f
bg:
	g = b1
	goto V
bd:
	base.MemoryCopy(m, c, f, W)
	goto be
bf:
	b1 = x + 1
	goto bg
l:
	z = y
	goto s
f:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	b7 = -2139062144
	if (16843008-aM|aM)&b7 != b7 {
		aQ = o
		goto y
	}
	aN = o
	b8 = aM
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = b8 ^ 993737531
	ca = -2139062144
	if (16843008-b9|b9)&ca != ca {
		aQ = aN
		goto y
	}
	aO = aN + 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	cb = -2139062144
	if (16843008-aP|aP)&cb == cb {
		aN = aO
		b8 = aP
		goto bh
	}
	aQ = aO
y:
	cc = aQ - 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = cc + 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cd == 0 {
		y = aa
		goto l
	}
	if cd != 59 {
		cc = aa
		goto bi
	}
	y = aa
	goto l
X:
	X = g + 1
	if X&3 == 0 {
		goto bj
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(b3 == 0)|base.B2i32(b3 == 59) != 0 {
		y = X
		goto l
	}
	Y = g + 2
	if Y&3 == 0 {
		goto bk
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(b4 == 0)|base.B2i32(b4 == 59) != 0 {
		y = Y
		goto l
	}
	b5 = 3
	Z = g + b5
	if Z&b5 == 0 {
		goto bl
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(b6 == 0)|base.B2i32(b6 == 59) != 0 {
		y = Z
		goto l
	}
	o = g + 4
	goto f
W:
	z = g
	goto s
bj:
	o = X
	goto f
bk:
	o = Y
	goto f
bl:
	o = Z
	goto f
Y:
	if ab != 0 {
		goto bm
	}
bn:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ab))) = uint8(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cT != 0 {
		goto bo
	}
	ce = g
bp:
	h = ce
	goto Z
bm:
	base.MemoryCopy(m, c, g, ab)
	goto bn
bo:
	ce = z + 1
	goto bp
m:
	aX = A
	goto t
g:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	ck = -2139062144
	if (16843008-aS|aS)&ck != ck {
		aW = p
		goto z
	}
	aT = p
	cl = aS
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = cl ^ 993737531
	cn = -2139062144
	if (16843008-cm|cm)&cn != cn {
		aW = aT
		goto z
	}
	aU = aT + 4
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	co = -2139062144
	if (16843008-aV|aV)&co == co {
		aT = aU
		cl = aV
		goto bq
	}
	aW = aU
z:
	cp = aW - 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = cp + 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cq == 0 {
		A = af
		goto m
	}
	if cq != 59 {
		cp = af
		goto br
	}
	A = af
	goto m
ab:
	ac = h + 1
	if ac&3 == 0 {
		goto bs
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(cg == 0)|base.B2i32(cg == 59) != 0 {
		A = ac
		goto m
	}
	ad = h + 2
	if ad&3 == 0 {
		goto bt
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(ch == 0)|base.B2i32(ch == 59) != 0 {
		A = ad
		goto m
	}
	ci = 3
	ae = h + ci
	if ae&ci == 0 {
		goto bu
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if base.B2i32(cj == 0)|base.B2i32(cj == 59) != 0 {
		A = ae
		goto m
	}
	p = h + 4
	goto g
aa:
	aX = h
	goto t
bs:
	p = ac
	goto g
bt:
	p = ad
	goto g
bu:
	p = ae
	goto g
ac:
	if ag != 0 {
		goto bv
	}
bw:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+c))) = uint8(cU)
	goto ad
bv:
	base.MemoryCopy(m, c, h, ag)
	goto bw
af:
	aZ = i + 8
	goto ag
ah:
	base.MemoryCopy(m, int32(29503952), aZ, am)
	goto ai
aj:
	a0 = aj + 8
	goto ak
al:
	base.MemoryCopy(m, cr, a0, a1)
	goto am
an:
	a2 = al + 8
	goto ao
ap:
	base.MemoryCopy(m, ct, a2, a3)
	goto aq
ar:
	a4 = ak + 8
	goto as
at:
	base.MemoryCopy(m, cv, a4, a5)
	goto au
av:
	a6 = ai + 8
	goto aw
ax:
	base.MemoryCopy(m, cx, a6, a7)
	goto ay
az:
	an = ah + 8
	goto aA
aB:
	base.MemoryCopy(m, cz, an, a8)
	goto aC
aD:
	cA = 2
	goto aE
aF:
	cB = 29503952
	goto aG
B:
	m.StepsLeft = b - 1
	a9 = Fn10502(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if a9 == -1 {
		B = bb
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[198]))) = a9
	ba = a9
	goto C
D:
	cC = ba + 8
	goto E
}
func Fn10610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, cA, i, x, y, z, cB, u, j, R, au, N, cC, g, a3, ao int32
	var s, e, cD, A, av, cE, cF, S, a4, a5, a6, a7, a8, aw, T, B int32
	var U, a9, ba, bb, bc, n, bd, be, cG, cH, cI, cJ, ax, ay, c, k int32
	var V, cK, cL, cM, bf, cN, bg, bh, cO, cP, ap, W, C, az, cQ, cR int32
	var X, bi, bj, bk, bl, bm, aA, Y, D, Z, bn, bo, o, bp, bq, cS int32
	var cT, cU, cV, aB, aC, v, aD, br, bs, bt, cW, aE, bu, bv, O, aF int32
	var bw, bx, by, cX, E, aG, cY, bz, bA, bB, cZ, c0, bC, bD, bE, bF int32
	var c1, c2, aa, aq, bG, bH, aH, c3, bI, bJ, c4, bK, bL, ar, ab, ac int32
	var F, aI, c5, c6, ad, bM, bN, bO, bP, bQ, G, ae, aJ, af, bR, bS int32
	var p, bT, bU, c7, c8, c9, da, aK, aL, bV, bW, db, aM, P, bX, dc int32
	var h, bY, as, t, f, dd, H, aN, de, df, ag, bZ, b0, b1, b2, b3 int32
	var aO, ah, I, ai, b4, b5, b6, b7, q, b8, b9, dg, dh, di, dj, aP int32
	var aQ, d, l, aj, dk, dl, dm, ca, dn, cb, cc, do, dp, at, ak, J int32
	var aR, dq, dr, al, cd, ce, cf, cg, ch, aS, am, K, an, ci, cj, r int32
	var ck, cl, ds, dt, du, dv, aT, aU, w, aV, cm, cn, co, dw, aW, cp int32
	var cq, Q, aX, cr, cs, ct, dx, L, aY, dy, cu, cv, cw, aZ, cx, cy int32
	var cz, a0, a1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cE, cH, cL, cO, cQ, cT, c5, c8, de, dh, dl, do, dq, dt
	a2 = 0
	if l0 == a2 {
		goto v
	}
	if 4294967232 <= uint32(l1) {
		goto w
	}
	if uint32(l1) < 11 {
		goto x
	}
	i = (l1 + 19) & -16
y:
	x = l0 - 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = y & -8
	if y&3 == 0 {
		goto z
	}
	u = l0 - 8
	j = u + z
	if uint32(i) <= uint32(z) {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[208]))
	if cZ == j {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[209]))
	if c1 == j {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ar&2 != 0 {
		goto g
	}
	ab = ar&-8 + z
	if uint32(ab) < uint32(i) {
		goto g
	}
	ac = ab - i
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(ar) <= 255 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if F != j {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bN != 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bO == 0 {
		goto G
	}
	bP = bO
	bQ = j + 16
H:
	ae = bP
	af = bQ
	G = ae
	aJ = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bR != 0 {
		ae = bR
		af = G + 20
		G = ae
		aJ = af
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bS != 0 {
		ae = bS
		af = G + 16
		G = ae
		aJ = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	p = G
q:
	if ad == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bU = bT << 2
	c7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[210])))
	if c7 == j {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if j == da {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = p
K:
	if p == 0 {
		goto h
	}
L:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ad
	aK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aK != 0 {
		goto M
	}
N:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aL == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = p
h:
	if uint32(ac) <= 15 {
		goto O
	}
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&aM | 2
	P = i + u
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ac | 3
	bX = u + ab
	dc = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dc | aM
	h = P + ac
	bY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bY&aM != 0 {
		d = P
		l = ac
		goto a
	}
	if bY&2 == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	t = as + ac
	f = P - as
	dd = *(*int32)(unsafe.Add(a, _consts[209]))
	if f != dd {
		goto P
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b7 = 3
	if b6&b7 != b7 {
		d = f
		l = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b6 & -2
	*(*int32)(unsafe.Add(a, _consts[211])) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t | 1
c:
	m.StepsLeft = b
	return l0
v:
	m.StepsLeft = b - 1
	cA = Fn10607(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return cA
w:
	*(*int32)(unsafe.Add(a, _consts[30])) = 48
	m.StepsLeft = b
	return 0
x:
	i = 16
	goto y
j:
	m.StepsLeft = b
	return a1
g:
	m.StepsLeft = b - 1
	aZ = Fn10607(m, l1)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto Q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if cx&3 != 0 {
		goto R
	}
	cy = -8
S:
	cz = cy + cx&-8
	if uint32(cz) < uint32(l1) {
		goto T
	}
	a0 = l1
U:
	if a0 != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn10608(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = aZ
	goto j
z:
	if base.B2i32(uint32(i) < 256)|base.B2i32(uint32(z) <= uint32(i)) != 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, _consts[212]))
	if uint32(z-i) <= uint32(cB<<1) {
		a1 = l0
		goto j
	}
	goto g
A:
	R = z - i
	if uint32(R) < 16 {
		a1 = l0
		goto j
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&au | 2
	N = i + u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = R | 3
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cC | au
	g = N + R
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if a3&au != 0 {
		c = N
		k = R
		goto b
	}
	if a3&2 == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	s = ao + R
	e = N - ao
	cD = *(*int32)(unsafe.Add(a, _consts[209]))
	if e != cD {
		goto X
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = 3
	if bb&bc != bc {
		c = e
		k = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bb & -2
	*(*int32)(unsafe.Add(a, _consts[211])) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s | 1
d:
	m.StepsLeft = b
	return l0
k:
	goto d
b:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V&2 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V & -2
	*(*int32)(unsafe.Add(a, uint32(c+k))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k | 1
	v = k
Z:
	if uint32(v) <= 255 {
		goto aa
	}
	if uint32(v) <= 16777215 {
		goto ab
	}
	O = 31
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aF = O << 2
	bw = *(*int32)(unsafe.Add(a, _consts[213]))
	bx = int32(1) << (uint(O) % 32)
	if bw&bx == 0 {
		goto ad
	}
	if O != 31 {
		goto ae
	}
	by = 0
af:
	cX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[210])))
	E = cX
	aG = v << (uint(by) % 32)
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cY&-8 == v {
		goto ah
	}
	bz = E + int32(uint32(aG)>>29)&4
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bA != 0 {
		E = bA
		aG = aG << 1
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bz+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto d
l:
	if S == 0 {
		c = e
		k = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	be = bd << 2
	cG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[210])))
	if cG == e {
		goto ai
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e == cJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = n
ak:
	if n == 0 {
		c = e
		k = s
		goto b
	}
al:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ax != 0 {
		goto am
	}
an:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ay == 0 {
		c = e
		k = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = n
	c = e
	k = s
	goto b
ao:
	n = 0
	goto l
ap:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = A
	c = e
	k = s
	goto b
X:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ao) <= 255 {
		goto aq
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != A {
		goto ar
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a5 != 0 {
		goto as
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a6 == 0 {
		goto ao
	}
	a7 = a6
	a8 = e + 16
at:
	T = a8
	U = a7
	aw = T
	B = U
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a9 != 0 {
		T = B + 20
		U = a9
		aw = T
		B = U
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ba != 0 {
		T = B + 16
		U = ba
		aw = T
		B = U
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	n = B
	goto l
aq:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A != av {
		goto ap
	}
	cE = 29506204
	cF = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = cF & base.I32_rotl(int32(-2), int32(uint32(ao)>>3))
	c = e
	k = s
	goto b
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a4
	n = A
	goto l
as:
	a7 = a5
	a8 = e + 20
	goto at
ai:
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[210]))) = n
	if n != 0 {
		goto al
	}
	cH = 29506208
	cI = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = cI & base.I32_rotl(int32(-2), bd)
	c = e
	k = s
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = n
	goto an
e:
	*(*int32)(unsafe.Add(a, uint32(c+W))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W | 1
	if c != bh {
		v = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[211])) = W
	goto d
m:
	if X == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bq = bp << 2
	cS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[210])))
	if cS == g {
		goto au
	}
	cV = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if g == cV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = o
aw:
	if o == 0 {
		goto e
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = X
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aB != 0 {
		goto ay
	}
az:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aC == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = o
	goto e
aA:
	o = 0
	goto m
Y:
	cK = *(*int32)(unsafe.Add(a, _consts[208]))
	if cK == g {
		goto aB
	}
	bh = *(*int32)(unsafe.Add(a, _consts[209]))
	if bh == g {
		goto aC
	}
	W = V&-8 + k
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(V) <= 255 {
		goto aD
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if C != g {
		goto aE
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bj != 0 {
		goto aF
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bk == 0 {
		goto aA
	}
	bl = bk
	bm = g + 16
aG:
	Y = bm
	Z = bl
	aA = Y
	D = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bn != 0 {
		Y = D + 20
		Z = bn
		aA = Y
		D = Z
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bo != 0 {
		Y = D + 16
		Z = bo
		aA = Y
		D = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	o = D
	goto m
aB:
	*(*int32)(unsafe.Add(a, _consts[208])) = c
	cL = 29506216
	cM = *(*int32)(unsafe.Add(a, _consts[215]))
	bf = cM + k
	*(*int32)(unsafe.Add(a, _consts[215])) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bf | 1
	cN = *(*int32)(unsafe.Add(a, _consts[209]))
	if c != cN {
		goto k
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[211])) = bg
	*(*int32)(unsafe.Add(a, _consts[209])) = bg
	goto d
aC:
	*(*int32)(unsafe.Add(a, _consts[209])) = c
	cO = 29506212
	cP = *(*int32)(unsafe.Add(a, _consts[211]))
	ap = cP + k
	*(*int32)(unsafe.Add(a, _consts[211])) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap | 1
	*(*int32)(unsafe.Add(a, uint32(c+ap))) = ap
	goto d
aD:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if az != C {
		*(*int32)(unsafe.Add(a, uint32(C)+8)) = az
		*(*int32)(unsafe.Add(a, uint32(az)+12)) = C
		goto e
	}
	cQ = 29506204
	cR = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = cR & base.I32_rotl(int32(-2), int32(uint32(V)>>3))
	goto e
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bi
	o = C
	goto m
aF:
	bl = bj
	bm = g + 20
	goto aG
au:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[210]))) = o
	if o != 0 {
		goto ax
	}
	cT = 29506208
	cU = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = cU & base.I32_rotl(int32(-2), bp)
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = o
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = o
	goto az
aa:
	aD = v & 248
	br = aD + 29506244
	bs = *(*int32)(unsafe.Add(a, _consts[214]))
	bt = int32(1) << (uint(int32(uint32(v)>>3)) % 32)
	if bs&bt == 0 {
		goto aH
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[216])))
	aE = cW
aI:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[216]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	goto d
aH:
	*(*int32)(unsafe.Add(a, _consts[214])) = int32(int64(bt) | int64(bs))
	aE = br
	goto aI
ab:
	bu = base.I32_clz(int32(uint32(v) >> 8))
	bv = 1
	O = int32(uint32(v)>>(uint(38-bu)%32))&bv | bu<<(uint(bv)%32) ^ 62
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[210]))) = c
	*(*int32)(unsafe.Add(a, _consts[213])) = int32(int64(bw) | int64(bx))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF + 29506508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto d
ae:
	by = 25 - int32(uint32(O)>>1)
	goto af
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB
	goto k
B:
	c0 = *(*int32)(unsafe.Add(a, _consts[215]))
	bC = c0 + z
	if uint32(bC) <= uint32(i) {
		goto g
	}
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&bD | 2
	bE = i + u
	*(*int32)(unsafe.Add(a, _consts[208])) = bE
	bF = bC - i
	*(*int32)(unsafe.Add(a, _consts[215])) = bF
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bF | bD
	m.StepsLeft = b
	return l0
C:
	c2 = *(*int32)(unsafe.Add(a, _consts[211]))
	aa = c2 + z
	if uint32(aa) < uint32(i) {
		goto g
	}
	aq = aa - i
	if 16 <= uint32(aq) {
		goto aJ
	}
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y&bI | aa | 2
	bJ = aa + u
	c4 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = c4 | bI
	bK = 0
	bL = a2
aK:
	*(*int32)(unsafe.Add(a, _consts[209])) = bL
	*(*int32)(unsafe.Add(a, _consts[211])) = bK
	m.StepsLeft = b
	return l0
aJ:
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&bG | 2
	bH = i + u
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aq | bG
	aH = aa + u
	*(*int32)(unsafe.Add(a, uint32(aH))) = aq
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = c3 & -2
	bK = aq
	bL = bH
	goto aK
D:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aI != F {
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = aI
		*(*int32)(unsafe.Add(a, uint32(aI)+12)) = F
		goto h
	}
	c5 = 29506204
	c6 = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = c6 & base.I32_rotl(int32(-2), int32(uint32(ar)>>3))
	goto h
E:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bM
	p = F
	goto q
G:
	p = 0
	goto q
F:
	bP = bN
	bQ = j + 20
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[210]))) = p
	if p != 0 {
		goto L
	}
	c8 = 29506208
	c9 = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = c9 & base.I32_rotl(int32(-2), bT)
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = p
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = p
	goto N
O:
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y&bV | ab | 2
	bW = u + ab
	db = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = db | bV
	m.StepsLeft = b
	return l0
i:
	goto c
a:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aj&2 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aj & -2
	*(*int32)(unsafe.Add(a, uint32(d+l))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l | 1
	w = l
aM:
	if uint32(w) <= 255 {
		goto aN
	}
	if uint32(w) <= 16777215 {
		goto aO
	}
	Q = 31
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	aX = Q << 2
	cr = *(*int32)(unsafe.Add(a, _consts[213]))
	cs = int32(1) << (uint(Q) % 32)
	if cr&cs == 0 {
		goto aQ
	}
	if Q != 31 {
		goto aR
	}
	ct = 0
aS:
	dx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[210])))
	L = dx
	aY = w << (uint(ct) % 32)
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if dy&-8 == w {
		goto aU
	}
	cu = L + int32(uint32(aY)>>29)&4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if cv != 0 {
		L = cv
		aY = aY << 1
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cu+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto c
n:
	if ag == 0 {
		d = f
		l = t
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b9 = b8 << 2
	dg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[210])))
	if dg == f {
		goto aV
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if f == dj {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = q
aX:
	if q == 0 {
		d = f
		l = t
		goto a
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ag
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aP != 0 {
		goto aZ
	}
a0:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aQ == 0 {
		d = f
		l = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = q
	d = f
	l = t
	goto a
a1:
	q = 0
	goto n
a2:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = H
	d = f
	l = t
	goto a
P:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(as) <= 255 {
		goto a3
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != H {
		goto a4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if b0 != 0 {
		goto a5
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b1 == 0 {
		goto a1
	}
	b2 = b1
	b3 = f + 16
a6:
	ah = b3
	ai = b2
	aO = ah
	I = ai
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if b4 != 0 {
		ah = I + 20
		ai = b4
		aO = ah
		I = ai
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if b5 != 0 {
		ah = I + 16
		ai = b5
		aO = ah
		I = ai
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	q = I
	goto n
a3:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H != aN {
		goto a2
	}
	de = 29506204
	df = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = df & base.I32_rotl(int32(-2), int32(uint32(as)>>3))
	d = f
	l = t
	goto a
a4:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bZ
	q = H
	goto n
a5:
	b2 = b0
	b3 = f + 20
	goto a6
aV:
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[210]))) = q
	if q != 0 {
		goto aY
	}
	dh = 29506208
	di = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = di & base.I32_rotl(int32(-2), b8)
	d = f
	l = t
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = q
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = q
	goto a0
f:
	*(*int32)(unsafe.Add(a, uint32(d+ak))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak | 1
	if d != cc {
		w = ak
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[211])) = ak
	goto c
o:
	if al == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cl = ck << 2
	ds = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[210])))
	if ds == h {
		goto a7
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if h == dv {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = r
a9:
	if r == 0 {
		goto f
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = al
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aT != 0 {
		goto bb
	}
bc:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aU == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = r
	goto f
bd:
	r = 0
	goto o
aL:
	dk = *(*int32)(unsafe.Add(a, _consts[208]))
	if dk == h {
		goto be
	}
	cc = *(*int32)(unsafe.Add(a, _consts[209]))
	if cc == h {
		goto bf
	}
	ak = aj&-8 + l
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aj) <= 255 {
		goto bg
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if J != h {
		goto bh
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ce != 0 {
		goto bi
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cf == 0 {
		goto bd
	}
	cg = cf
	ch = h + 16
bj:
	am = ch
	an = cg
	aS = am
	K = an
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ci != 0 {
		am = K + 20
		an = ci
		aS = am
		K = an
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cj != 0 {
		am = K + 16
		an = cj
		aS = am
		K = an
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	r = K
	goto o
be:
	*(*int32)(unsafe.Add(a, _consts[208])) = d
	dl = 29506216
	dm = *(*int32)(unsafe.Add(a, _consts[215]))
	ca = dm + l
	*(*int32)(unsafe.Add(a, _consts[215])) = ca
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ca | 1
	dn = *(*int32)(unsafe.Add(a, _consts[209]))
	if d != dn {
		goto i
	}
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[211])) = cb
	*(*int32)(unsafe.Add(a, _consts[209])) = cb
	goto c
bf:
	*(*int32)(unsafe.Add(a, _consts[209])) = d
	do = 29506212
	dp = *(*int32)(unsafe.Add(a, _consts[211]))
	at = dp + l
	*(*int32)(unsafe.Add(a, _consts[211])) = at
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at | 1
	*(*int32)(unsafe.Add(a, uint32(d+at))) = at
	goto c
bg:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aR != J {
		*(*int32)(unsafe.Add(a, uint32(J)+8)) = aR
		*(*int32)(unsafe.Add(a, uint32(aR)+12)) = J
		goto f
	}
	dq = 29506204
	dr = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = dr & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
	goto f
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cd
	r = J
	goto o
bi:
	cg = ce
	ch = h + 20
	goto bj
a7:
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[210]))) = r
	if r != 0 {
		goto ba
	}
	dt = 29506208
	du = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = du & base.I32_rotl(int32(-2), ck)
	goto f
a8:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = r
	goto a9
bb:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = r
	goto bc
aN:
	aV = w & 248
	cm = aV + 29506244
	cn = *(*int32)(unsafe.Add(a, _consts[214]))
	co = int32(1) << (uint(int32(uint32(w)>>3)) % 32)
	if cn&co == 0 {
		goto bk
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[216])))
	aW = dw
bl:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[216]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW
	goto c
bk:
	*(*int32)(unsafe.Add(a, _consts[214])) = int32(int64(co) | int64(cn))
	aW = cm
	goto bl
aO:
	cp = base.I32_clz(int32(uint32(w) >> 8))
	cq = 1
	Q = int32(uint32(w)>>(uint(38-cp)%32))&cq | cp<<(uint(cq)%32) ^ 62
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[210]))) = d
	*(*int32)(unsafe.Add(a, _consts[213])) = int32(int64(cr) | int64(cs))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX + 29506508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto c
aR:
	ct = 25 - int32(uint32(Q)>>1)
	goto aS
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cw
	goto i
Q:
	m.StepsLeft = b
	return 0
R:
	cy = -4
	goto S
T:
	a0 = cz
	goto U
V:
	base.MemoryCopy(m, aZ, l0, a0)
	goto W
}
